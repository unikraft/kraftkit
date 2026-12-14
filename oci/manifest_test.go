// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package oci

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"

	"kraftkit.sh/oci/handler"
)

func assertEmptyDir(t *testing.T, dir string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		t.Errorf("unexpected file left in %s: %s", dir, entry.Name())
	}
}

func TestManifestSaveLeavesNoTempFiles(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	t.Setenv("TMPDIR", tmpDir)

	handle, err := handler.NewDirectoryHandler(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}

	kernel := filepath.Join(t.TempDir(), "kernel")
	if err := os.WriteFile(kernel, []byte("kernel"), 0o644); err != nil {
		t.Fatal(err)
	}

	// The second save finds the kernel layer already in the store.
	for range 2 {
		manifest, err := NewManifest(ctx, handle)
		if err != nil {
			t.Fatal(err)
		}

		if err := manifest.SetKernel(ctx, kernel); err != nil {
			t.Fatal(err)
		}

		if _, err := manifest.Save(ctx, "localhost/test:latest", nil); err != nil {
			t.Fatal(err)
		}

		assertEmptyDir(t, tmpDir)
	}
}

func TestNewLayerFromFileLeavesNoTempFilesOnError(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("TMPDIR", tmpDir)

	if _, err := NewLayerFromFile(context.Background(),
		ocispec.MediaTypeImageLayer,
		filepath.Join(t.TempDir(), "missing"),
		WellKnownKernelPath,
	); err == nil {
		t.Fatal("expected an error for a missing source file")
	}

	assertEmptyDir(t, tmpDir)
}
