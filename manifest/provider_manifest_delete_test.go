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
// runs against the manifest package manager.
func updateAndDelete(t *testing.T, source, name string) {
	t.Helper()
	ctx := context.Background()
	state := t.TempDir()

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
	packs, err := newManager().Catalog(ctx, packmanager.WithName(name))
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if len(packs) != 1 {
		t.Fatalf("expected 1 package, got %d", len(packs))
	}

	if err := newManager().Delete(ctx, packmanager.WithName(name)); err != nil {
		t.Fatalf("delete: %v", err)
	}

	packs, err = newManager().Catalog(ctx, packmanager.WithName(name))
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

	updateAndDelete(t, src, "mylib")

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

	updateAndDelete(t, srv.URL+"/nginx.yaml", "nginx")

	if _, err := os.Stat(filepath.Join(victim, "thesis.txt")); err != nil {
		t.Errorf("directory named by the remote manifest was deleted: %v", err)
	}
}
