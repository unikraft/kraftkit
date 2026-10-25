// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2022, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package oci

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/types"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"

	"kraftkit.sh/oci/handler"
)

// failingHandler fails local manifest lookups to force remote resolution.
type failingHandler struct{ handler.Handler }

func (failingHandler) ResolveManifest(context.Context, string, digest.Digest) (*ocispec.Manifest, *ocispec.Image, error) {
	return nil, nil, fmt.Errorf("not available locally")
}

func pushRandomIndex(t *testing.T, platforms []v1.Platform) (string, []string) {
	t.Helper()

	reg := httptest.NewServer(registry.New())
	t.Cleanup(reg.Close)

	fullref := strings.TrimPrefix(reg.URL, "http://") + "/test/base:latest"
	ref, err := name.ParseReference(fullref)
	if err != nil {
		t.Fatalf("could not parse reference: %v", err)
	}

	index := mutate.IndexMediaType(empty.Index, types.OCIImageIndex)
	want := make([]string, 0, len(platforms))
	for i := range platforms {
		img, err := random.Image(32, 1)
		if err != nil {
			t.Fatalf("could not create random image: %v", err)
		}

		h, err := img.Digest()
		if err != nil {
			t.Fatalf("could not get image digest: %v", err)
		}

		want = append(want, h.String())
		index = mutate.AppendManifests(index, mutate.IndexAddendum{
			Add: img,
			Descriptor: v1.Descriptor{
				Platform: &platforms[i],
			},
		})
	}

	if err := remote.WriteIndex(ref, index); err != nil {
		t.Fatalf("could not write index: %v", err)
	}

	return fullref, want
}

func TestNewIndexAndManifestFromRemoteDigest(t *testing.T) {
	ctx := context.Background()

	platforms := []v1.Platform{
		{OS: "linux", Architecture: "amd64"},
		{OS: "linux", Architecture: "arm64"},
		{OS: "darwin", Architecture: "arm64"},
		{OS: "linux", Architecture: "riscv64"},
		{OS: "linux", Architecture: "s390x"},
	}
	ref, want := pushRandomIndex(t, platforms)

	// Iterate to increase the chance that concurrent accesses overlap;
	// the race detector is what flags unsynchronized access.
	for i := 0; i < 10; i++ {
		gotIndex, gotManifest, err := newIndexAndManifestFromRemoteDigest(ctx, failingHandler{}, ref, nil, digest.Digest(want[1]))
		if err != nil {
			t.Fatalf("could not resolve index and manifest: %v", err)
		}

		if len(gotIndex.manifests) != len(want) {
			t.Fatalf("expected %d manifests, got %d", len(want), len(gotIndex.manifests))
		}

		for j, manifest := range gotIndex.manifests {
			if got := manifest.desc.Digest.String(); got != want[j] {
				t.Fatalf("manifest %d: expected digest %s, got %s", j, want[j], got)
			}

			if manifest.desc.Platform == nil ||
				manifest.desc.Platform.OS != platforms[j].OS ||
				manifest.desc.Platform.Architecture != platforms[j].Architecture {
				t.Fatalf("manifest %d: expected platform %s/%s, got %+v", j, platforms[j].OS, platforms[j].Architecture, manifest.desc.Platform)
			}
		}

		if gotManifest == nil {
			t.Fatalf("expected manifest for digest %s, got nil", want[1])
		}

		if got := gotManifest.desc.Digest.String(); got != want[1] {
			t.Fatalf("expected manifest digest %s, got %s", want[1], got)
		}

		if gotManifest != gotIndex.manifests[1] {
			t.Fatalf("expected selected manifest to be index entry 1")
		}
	}
}

// mixedHandler resolves two digests locally and forces the rest through
// the remote registry, exercising both collection branches in one call.
type mixedHandler struct {
	failingHandler
	local map[digest.Digest]bool
}

func (h mixedHandler) ResolveManifest(_ context.Context, _ string, dgst digest.Digest) (*ocispec.Manifest, *ocispec.Image, error) {
	if !h.local[dgst] {
		return nil, nil, fmt.Errorf("not available locally")
	}

	return &ocispec.Manifest{}, &ocispec.Image{}, nil
}

func TestNewIndexAndManifestFromRemoteDigestMixedLocalRemote(t *testing.T) {
	ctx := context.Background()

	platforms := []v1.Platform{
		{OS: "linux", Architecture: "amd64"},
		{OS: "linux", Architecture: "arm64"},
		{OS: "darwin", Architecture: "arm64"},
	}

	ref, want := pushRandomIndex(t, platforms)

	// Entries 0 and 2 resolve locally; entry 1 (the selected one) is
	// fetched from the registry.
	handle := mixedHandler{local: map[digest.Digest]bool{
		digest.Digest(want[0]): true,
		digest.Digest(want[2]): true,
	}}

	for i := 0; i < 10; i++ {
		gotIndex, gotManifest, err := newIndexAndManifestFromRemoteDigest(ctx, handle, ref, nil, digest.Digest(want[1]))
		if err != nil {
			t.Fatalf("could not resolve index and manifest: %v", err)
		}

		if len(gotIndex.manifests) != len(want) {
			t.Fatalf("expected %d manifests, got %d", len(want), len(gotIndex.manifests))
		}

		for j, manifest := range gotIndex.manifests {
			if got := manifest.desc.Digest.String(); got != want[j] {
				t.Fatalf("manifest %d: expected digest %s, got %s", j, want[j], got)
			}

			if handle.local[digest.Digest(want[j])] {
				// Locally resolved manifests carry no layers and their
				// config platform is overwritten from the descriptor.
				if len(manifest.layers) != 0 {
					t.Fatalf("manifest %d: expected no layers on the local path, got %d", j, len(manifest.layers))
				}

				if manifest.config == nil ||
					manifest.config.Platform.OS != platforms[j].OS ||
					manifest.config.Platform.Architecture != platforms[j].Architecture {
					t.Fatalf("manifest %d: expected config platform %s/%s, got %+v", j, platforms[j].OS, platforms[j].Architecture, manifest.config)
				}
			} else if len(manifest.layers) == 0 {
				t.Fatalf("manifest %d: expected layers on the remote path, got none", j)
			}
		}

		if gotManifest == nil || gotManifest != gotIndex.manifests[1] {
			t.Fatalf("expected selected manifest to be index entry 1")
		}
	}
}
