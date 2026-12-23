// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package fsutils

import (
	"archive/tar"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/tarball"
)

// isolateTempDir points the temporary directory at a new empty directory and
// returns it, so that leftovers of a call can be counted.
func isolateTempDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	for _, env := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(env, dir)
	}

	return dir
}

func writeTar(t *testing.T, path string, files map[string]string) {
	t.Helper()

	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	tw := tar.NewWriter(f)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestIsOciArchive(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "hello"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	rootfs := filepath.Join(src, "rootfs.tar")
	writeTar(t, rootfs, map[string]string{"bin/app": "binary", "etc/hosts": "localhost"})

	image := filepath.Join(src, "image.tar")
	if err := tarball.WriteToFile(image, name.MustParseReference("kraftkit/test:latest"), empty.Image); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "missing path", path: filepath.Join(src, "missing"), want: false},
		{name: "regular file", path: filepath.Join(src, "hello"), want: false},
		{name: "directory", path: src, want: false},
		{name: "rootfs tarball", path: rootfs, want: false},
		{name: "image tarball", path: image, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmp := isolateTempDir(t)

			if got := IsOciArchive(tt.path); got != tt.want {
				t.Errorf("IsOciArchive(%s) = %v, want %v", tt.path, got, tt.want)
			}

			left, err := os.ReadDir(tmp)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range left {
				t.Errorf("IsOciArchive(%s) left %s in the temporary directory", tt.path, entry.Name())
			}
		})
	}
}

func TestLooksLikeImage(t *testing.T) {
	tests := []struct {
		entry string
		want  bool
	}{
		{entry: "manifest.json", want: true},
		{entry: "oci-layout", want: true},
		{entry: "./manifest.json", want: true},
		{entry: "././manifest.json", want: true},
		{entry: ".//oci-layout", want: true},
		{entry: "bin/manifest.json", want: false},
		{entry: "etc/hosts", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.entry, func(t *testing.T) {
			archive := filepath.Join(t.TempDir(), "archive.tar")
			writeTar(t, archive, map[string]string{tt.entry: "{}"})

			if got := looksLikeImage(archive); got != tt.want {
				t.Errorf("looksLikeImage() = %v, want %v", got, tt.want)
			}
		})
	}
}
