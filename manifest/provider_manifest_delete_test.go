// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package manifest

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"kraftkit.sh/packmanager"
)

// updateAndDelete runs what `kraft pkg update` followed by `kraft pkg rm NAME`
// (or NAME:VERSION) runs against the manifest package manager. The package is
// pulled in between if pull is set.
func updateAndDelete(t *testing.T, state, source, name, version string, pull bool) {
	t.Helper()
	ctx := context.Background()
	query := []packmanager.QueryOption{
		packmanager.WithName(name),
		packmanager.WithVersion(version),
	}

	newManager := func() *ManifestManager {
		return &ManifestManager{
			manifests:          []string{source},
			localManifestDir:   filepath.Join(state, "manifests"),
			cacheDir:           filepath.Join(state, "sources"),
			defaultChannelName: DefaultChannelName,
		}
	}

	if err := newManager().Update(ctx); err != nil {
		t.Fatalf("update: %v", err)
	}

	// The package must be known locally, otherwise there is nothing to delete.
	packs, err := newManager().Catalog(ctx, query...)
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if len(packs) != 1 {
		t.Fatalf("expected 1 package, got %d", len(packs))
	}

	if pull {
		if err := packs[0].Pull(ctx); err != nil {
			t.Fatalf("pull: %v", err)
		}
	}

	if err := newManager().Delete(ctx, query...); err != nil {
		t.Fatalf("delete: %v", err)
	}

	packs, err = newManager().Catalog(ctx, query...)
	if err != nil {
		t.Fatalf("catalog after delete: %v", err)
	}
	if len(packs) != 0 {
		t.Errorf("package still listed after delete")
	}
}

func TestDeleteKeepsSourcedDirectory(t *testing.T) {
	src := filepath.Join(t.TempDir(), "lib-mylib")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Config.uk", "main.c"} {
		if err := os.WriteFile(filepath.Join(src, name), []byte("content\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	updateAndDelete(t, t.TempDir(), src, "mylib", "", false)

	if _, err := os.Stat(filepath.Join(src, "main.c")); err != nil {
		t.Errorf("source directory was deleted: %v", err)
	}
}

func TestDeleteKeepsPathNamedByRemoteManifest(t *testing.T) {
	victim := filepath.Join(t.TempDir(), "documents")
	if err := os.MkdirAll(victim, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(victim, "thesis.txt"), []byte("content\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `name: nginx
type: lib
channels:
- name: stable
  default: true
  resource: %s
`, victim)
	}))
	defer srv.Close()

	updateAndDelete(t, t.TempDir(), srv.URL+"/nginx.yaml", "nginx", "", false)

	if _, err := os.Stat(filepath.Join(victim, "thesis.txt")); err != nil {
		t.Errorf("directory named by the remote manifest was deleted: %v", err)
	}
}

func TestDeleteRemovesCachedArchives(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/nginx.yaml" {
			w.Header().Set("ETag", `"v1"`)
			fmt.Fprint(w, "archive")
			return
		}
		fmt.Fprintf(w, `name: nginx
type: lib
channels:
- name: stable
  default: true
  resource: %[1]s/dl/nginx.tar.gz
versions:
- version: 1.0.0
  resource: %[1]s/dl/nginx-1.tar.gz
`, "http://"+r.Host)
	}))
	defer srv.Close()

	for _, version := range []string{"stable", "1.0.0"} {
		t.Run(version, func(t *testing.T) {
			state := t.TempDir()
			updateAndDelete(t, state, srv.URL+"/nginx.yaml", "nginx", version, true)

			// Pulling creates this directory.
			files, err := os.ReadDir(filepath.Join(state, "sources", "libs", "nginx"))
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range files {
				t.Errorf("still in the cache after delete: %s", file.Name())
			}
		})
	}
}

func TestDeleteKeepsFilesOutsideCache(t *testing.T) {
	// Every manifest points at <state>/documents/thesis.txt, next to the cache
	// directory.
	for name, tt := range map[string]struct{ name, version, manifest string }{
		"channel name": {"nginx", "", `name: nginx
type: lib
channels:
- name: x/../../documents/thesis
  default: true
  resource: http://example.com/thesis.txt
`},
		"version name": {"nginx", "x/../../documents/thesis", `name: nginx
type: lib
channels:
- name: stable
  default: true
  resource: http://example.com/nginx.tar.gz
versions:
- version: x/../../documents/thesis
  resource: http://example.com/thesis.txt
`},
		"manifest name": {"../../documents", "", `name: ../../documents
type: lib
channels:
- name: stable
  default: true
  resource: http://example.com/thesis.txt
`},
	} {
		t.Run(name, func(t *testing.T) {
			state := t.TempDir()
			victim := filepath.Join(state, "documents", "thesis.txt")
			if err := os.MkdirAll(filepath.Dir(victim), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(victim, []byte("content\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, tt.manifest)
			}))
			defer srv.Close()

			updateAndDelete(t, state, srv.URL+"/index.yaml", tt.name, tt.version, false)

			if _, err := os.Stat(victim); err != nil {
				t.Errorf("file outside of the cache was deleted: %v", err)
			}
		})
	}
}
