// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package oci

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/content"

	"kraftkit.sh/oci/handler"
	"kraftkit.sh/pack"
	"kraftkit.sh/packmanager"
	"kraftkit.sh/unikraft/arch"
	"kraftkit.sh/unikraft/plat"
	"kraftkit.sh/unikraft/target"
)

// testStores are the stores which every test in this file runs against.
var testStores = map[string]func(*testing.T) handler.Handler{
	"directory": func(t *testing.T) handler.Handler {
		handle, err := handler.NewDirectoryHandler(t.TempDir(), nil)
		if err != nil {
			t.Fatal(err)
		}

		return handle
	},
}

func forEachStore(t *testing.T, test func(*testing.T, handler.Handler)) {
	t.Helper()

	for name, newStore := range testStores {
		t.Run(name, func(t *testing.T) {
			test(t, newStore(t))
		})
	}
}

// load reads a package from the store, like each new `kraft` command does.
func load(t *testing.T, handle handler.Handler, p pack.Package) pack.Package {
	t.Helper()

	stored, err := NewPackageFromOCIManifestDigest(context.Background(), handle,
		p.(*ociPackage).imageRef(), nil, p.(*ociPackage).manifest.desc.Digest,
	)
	if err != nil {
		t.Fatal(err)
	}

	return stored
}

// packRuntime packages a kernel, like `kraft pkg` does for a built project.
func packRuntime(t *testing.T, handle handler.Handler, name string, strategy packmanager.MergeStrategy, args ...string) pack.Package {
	t.Helper()

	kernel := filepath.Join(t.TempDir(), "kernel")
	if err := os.WriteFile(kernel, []byte("KERNEL"), 0o644); err != nil {
		t.Fatal(err)
	}

	runtime, err := NewPackage(context.Background(), handle,
		packmanager.PackName(name),
		packmanager.PackKernel(kernel),
		packmanager.PackArchitecture(arch.NewArchitectureFromOptions(arch.WithName("x86_64"))),
		packmanager.PackPlatform(plat.NewPlatformFromOptions(plat.WithName("qemu"))),
		packmanager.PackArgs(args...),
		packmanager.PackMergeStrategy(strategy),
	)
	if err != nil {
		t.Fatal(err)
	}

	return runtime
}

// packApp packages an application on top of a runtime, like `kraft pkg` does
// for a Kraftfile with a `runtime:`. The runtime's kernel layer is re-used.
func packApp(t *testing.T, handle handler.Handler, name string, runtime pack.Package, args ...string) pack.Package {
	t.Helper()

	app, err := NewPackageFromTarget(context.Background(), handle, load(t, handle, runtime).(target.Target),
		packmanager.PackName(name),
		packmanager.PackArgs(args...),
		packmanager.PackMergeStrategy(packmanager.StrategyMerge),
	)
	if err != nil {
		t.Fatal(err)
	}

	return app
}

// tag makes another tag point to the index of a stored package, like pulling
// two tags of the same image does.
func tag(t *testing.T, handle handler.Handler, from, to string) {
	t.Helper()
	ctx := context.Background()

	if store, ok := handle.(interface{ tag(from, to string) }); ok {
		store.tag(from, to)
		return
	}

	index, _, err := handle.ResolveIndex(ctx, from)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')

	desc := content.NewDescriptorFromBytes(ocispec.MediaTypeImageIndex, raw)
	if info, _ := handle.DigestInfo(ctx, desc.Digest); info == nil {
		t.Fatal("the new tag would not share the index")
	}

	if err := handle.SaveDescriptor(ctx, to, desc, bytes.NewReader(raw), nil); err != nil {
		t.Fatal(err)
	}
}

// assertRunnable checks that everything which `kraft run` needs is stored.
func assertRunnable(t *testing.T, handle handler.Handler, p pack.Package) {
	t.Helper()
	ctx := context.Background()
	ref := p.(*ociPackage).imageRef()

	index, _, err := handle.ResolveIndex(ctx, ref)
	if err != nil {
		t.Errorf("%s is broken: %v", ref, err)
		return
	}

	dgst := p.(*ociPackage).manifest.desc.Digest
	if !slices.ContainsFunc(index.Manifests, func(m ocispec.Descriptor) bool { return m.Digest == dgst }) {
		t.Errorf("%s is broken: its index does not list %s", ref, dgst)
	}

	manifest, _, err := handle.ResolveManifest(ctx, ref, dgst)
	if err != nil {
		t.Errorf("%s is broken: %v", ref, err)
		return
	}

	if len(manifest.Layers) == 0 {
		t.Errorf("%s has no layers", ref)
	}

	for _, layer := range manifest.Layers {
		if info, err := handle.DigestInfo(ctx, layer.Digest); info == nil {
			t.Errorf("%s has lost a layer: %v", ref, err)
		}
	}

	// Unpacking from containerd needs a snapshotter.
	if _, ok := handle.(*handler.DirectoryHandler); !ok || t.Failed() {
		return
	}

	dir := t.TempDir()
	if err := load(t, handle, p).Unpack(ctx, dir); err != nil {
		t.Errorf("%s is broken: %v", ref, err)
		return
	}

	if kernel, err := os.ReadFile(filepath.Join(dir, WellKnownKernelPath)); err != nil {
		t.Errorf("%s has no kernel: %v", ref, err)
	} else if string(kernel) != "KERNEL" {
		t.Errorf("%s has a wrong kernel: %q", ref, kernel)
	}
}

// assertDeleted checks that nothing of the package is stored anymore.
func assertDeleted(t *testing.T, handle handler.Handler, p pack.Package) {
	t.Helper()
	manifest := p.(*ociPackage).manifest

	dgsts := []digest.Digest{manifest.desc.Digest, manifest.manifest.Config.Digest}
	for _, layer := range manifest.manifest.Layers {
		dgsts = append(dgsts, layer.Digest)
	}

	for _, dgst := range dgsts {
		if info, _ := handle.DigestInfo(context.Background(), dgst); info != nil {
			t.Errorf("%s is unused but still stored", dgst)
		}
	}
}

func remove(t *testing.T, p pack.Package) {
	t.Helper()

	if err := p.Delete(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRepackageKeepsSharedLayers(t *testing.T) {
	forEachStore(t, func(t *testing.T, handle handler.Handler) {
		runtime := packRuntime(t, handle, "localhost/base:latest", packmanager.StrategyMerge)
		assertRunnable(t, handle, runtime)
		assertRunnable(t, handle, packApp(t, handle, "localhost/app:latest", runtime, "/one"))

		// Package the same application again with a change.
		app := packApp(t, handle, "localhost/app:latest", runtime, "/two")

		assertRunnable(t, handle, app)
		assertRunnable(t, handle, runtime)
	})
}

func TestDeleteKeepsSharedLayers(t *testing.T) {
	forEachStore(t, func(t *testing.T, handle handler.Handler) {
		runtime := packRuntime(t, handle, "localhost/base:latest", packmanager.StrategyMerge)
		app := packApp(t, handle, "localhost/app:latest", runtime, "/one")

		remove(t, app)
		assertRunnable(t, handle, runtime)

		// Nothing uses the layers once the last package is gone.
		remove(t, runtime)
		assertDeleted(t, handle, app)
		assertDeleted(t, handle, runtime)
	})
}

func TestDeleteKeepsOtherTag(t *testing.T) {
	forEachStore(t, func(t *testing.T, handle handler.Handler) {
		// The port makes sure that references are compared correctly.
		latest := packRuntime(t, handle, "localhost:5000/base:latest", packmanager.StrategyMerge)
		tag(t, handle, "localhost:5000/base:latest", "localhost:5000/base:1.0")

		pinned := *latest.(*ociPackage)
		ref, err := name.ParseReference("localhost:5000/base:1.0")
		if err != nil {
			t.Fatal(err)
		}
		pinned.ref = ref

		assertRunnable(t, handle, &pinned)
		remove(t, &pinned)
		assertRunnable(t, handle, latest)

		if indexes, err := handle.ListIndexes(context.Background()); err != nil {
			t.Error(err)
		} else if len(indexes) != 1 {
			t.Errorf("expected only one tag to be left, got %d", len(indexes))
		}

		remove(t, latest)
		assertDeleted(t, handle, latest)
	})
}

func TestRepackageKeepsOtherTag(t *testing.T) {
	for _, strategy := range []packmanager.MergeStrategy{packmanager.StrategyMerge, packmanager.StrategyOverwrite} {
		t.Run(strategy.String(), func(t *testing.T) {
			forEachStore(t, func(t *testing.T, handle handler.Handler) {
				old := packRuntime(t, handle, "localhost/base:latest", packmanager.StrategyMerge, "/one")
				tag(t, handle, "localhost/base:latest", "localhost/base:1.0")

				pinned := *old.(*ociPackage)
				ref, err := name.ParseReference("localhost/base:1.0")
				if err != nil {
					t.Fatal(err)
				}
				pinned.ref = ref

				assertRunnable(t, handle, packRuntime(t, handle, "localhost/base:latest", strategy, "/two"))
				assertRunnable(t, handle, &pinned)
			})
		})
	}
}

func TestRepackageDeletesReplacedManifest(t *testing.T) {
	for _, strategy := range []packmanager.MergeStrategy{packmanager.StrategyMerge, packmanager.StrategyOverwrite} {
		t.Run(strategy.String(), func(t *testing.T) {
			forEachStore(t, func(t *testing.T, handle handler.Handler) {
				first := packRuntime(t, handle, "localhost/app:latest", strategy, "/one")
				second := packRuntime(t, handle, "localhost/app:latest", strategy, "/two")
				assertRunnable(t, handle, second)

				// The same content again, which can give the same manifest.
				third := packRuntime(t, handle, "localhost/app:latest", strategy, "/two")
				assertRunnable(t, handle, third)

				remove(t, third)
				assertDeleted(t, handle, first)
				assertDeleted(t, handle, second)
				assertDeleted(t, handle, third)
			})
		})
	}
}

func TestPackageOnTopOfItself(t *testing.T) {
	forEachStore(t, func(t *testing.T, handle handler.Handler) {
		runtime := packRuntime(t, handle, "localhost/app:latest", packmanager.StrategyMerge)
		assertRunnable(t, handle, packApp(t, handle, "localhost/app:latest", runtime, "/one"))
	})
}

func TestDeletedRuntimeIsNotPulled(t *testing.T) {
	forEachStore(t, func(t *testing.T, handle handler.Handler) {
		ctx := context.Background()
		runtime := packRuntime(t, handle, "localhost/base:latest", packmanager.StrategyMerge)
		packApp(t, handle, "localhost/app:latest", runtime, "/one")

		if pulled, _, err := runtime.PulledAt(ctx); err != nil || !pulled {
			t.Fatalf("expected the runtime to be pulled: %v, %v", pulled, err)
		}

		// The application still uses the layers of the runtime.
		remove(t, runtime)

		if pulled, _, err := runtime.PulledAt(ctx); err != nil || pulled {
			t.Fatalf("expected the runtime not to be pulled: %v, %v", pulled, err)
		}
	})
}

// Pulling a runtime must not return an application which was packaged with it.
func TestPullKeepsOwnManifest(t *testing.T) {
	ctx := context.Background()

	srv := httptest.NewServer(registry.New(registry.Logger(log.New(io.Discard, "", 0))))
	defer srv.Close()
	ref := strings.TrimPrefix(srv.URL, "http://") + "/base:latest"

	handle := testStores["directory"](t)
	runtime := packRuntime(t, handle, ref, packmanager.StrategyMerge)
	if err := runtime.Push(ctx); err != nil {
		t.Fatal(err)
	}

	for i := range 5 {
		packApp(t, handle, fmt.Sprintf("localhost/app%d:latest", i), runtime, "/one")
	}

	want := runtime.(*ociPackage).manifest.desc.Digest
	remove(t, runtime)

	if err := runtime.Pull(ctx); err != nil {
		t.Fatal(err)
	}
	if got := runtime.(*ociPackage).manifest.desc.Digest; got != want {
		t.Errorf("pulled %s instead of %s", got, want)
	}
	assertRunnable(t, handle, runtime)
}
