// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
)

// outsideDigest resolves to <base>/outside when the store is at <base>/oci.
const outsideDigest = digest.Digest("sha256:../../../outside")

// newStore returns a handler for <base>/oci and the path of a file outside it.
func newStore(t *testing.T) (*DirectoryHandler, string) {
	t.Helper()
	base := t.TempDir()
	outside := filepath.Join(base, "outside")
	if err := os.WriteFile(outside, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	h, err := NewDirectoryHandler(filepath.Join(base, "oci"), nil)
	if err != nil {
		t.Fatal(err)
	}
	return h, outside
}

func marshalManifest(t *testing.T, config, layer digest.Digest) []byte {
	t.Helper()
	b, err := json.Marshal(ocispec.Manifest{
		MediaType: ocispec.MediaTypeImageManifest,
		Config:    ocispec.Descriptor{MediaType: ocispec.MediaTypeImageConfig, Digest: config},
		Layers:    []ocispec.Descriptor{{MediaType: ocispec.MediaTypeImageLayer, Digest: layer}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDirectoryHandlerDeleteIndex(t *testing.T) {
	const ref = "example.com/app:latest"

	for _, tt := range []struct {
		name          string
		config, layer digest.Digest
	}{
		{name: "blobs in the store"},
		{name: "config outside the store", config: outsideDigest},
		{name: "layer outside the store", layer: outsideDigest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			h, outside := newStore(t)

			if tt.config == "" {
				tt.config = putBlob(t, h.path, []byte("{}"))
			}
			if tt.layer == "" {
				tt.layer = putBlob(t, h.path, []byte("layer"))
			}

			index, err := json.Marshal(ocispec.Index{
				MediaType: ocispec.MediaTypeImageIndex,
				Manifests: []ocispec.Descriptor{{
					MediaType: ocispec.MediaTypeImageManifest,
					Digest:    putBlob(t, h.path, marshalManifest(t, tt.config, tt.layer)),
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := h.SaveDescriptor(ctx, ref, ocispec.Descriptor{
				MediaType: ocispec.MediaTypeImageIndex,
				Digest:    digest.FromBytes(index),
			}, bytes.NewReader(index), nil); err != nil {
				t.Fatal(err)
			}

			if err := h.DeleteIndex(ctx, ref, true); err != nil {
				t.Fatalf("DeleteIndex: %v", err)
			}

			if _, err := os.Stat(outside); err != nil {
				t.Errorf("file outside the store is gone: %v", err)
			}
			if left, err := h.ListDigests(ctx); err != nil || len(left) != 0 {
				t.Errorf("ListDigests = %v, %v, want an empty store", left, err)
			}
			if left, err := h.ListIndexes(ctx); err != nil || len(left) != 0 {
				t.Errorf("ListIndexes = %v, %v, want an empty store", left, err)
			}
		})
	}
}

func TestDirectoryHandlerPullDigestRejectsInvalidDigest(t *testing.T) {
	srv := httptest.NewServer(registry.New(registry.Logger(log.New(io.Discard, "", 0))))
	defer srv.Close()

	valid := digest.FromString("valid")

	for _, tt := range []struct {
		name          string
		config, layer digest.Digest
	}{
		{name: "config", config: outsideDigest, layer: valid},
		{name: "layer", config: valid, layer: outsideDigest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			h, _ := newStore(t)
			manifest := marshalManifest(t, tt.config, tt.layer)

			req, err := http.NewRequest(http.MethodPut, srv.URL+"/v2/app/manifests/latest", bytes.NewReader(manifest))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", ocispec.MediaTypeImageManifest)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusCreated {
				t.Fatalf("could not push manifest: %s", resp.Status)
			}

			err = h.PullDigest(ctx, ocispec.MediaTypeImageManifest,
				strings.TrimPrefix(srv.URL, "http://")+"/app:latest",
				digest.FromBytes(manifest), nil, func(float64) {})
			if err == nil || !strings.Contains(err.Error(), "invalid digest") {
				t.Errorf("PullDigest error = %v, want an invalid digest error", err)
			}
			if stored, err := h.ListDigests(ctx); err != nil || len(stored) != 0 {
				t.Errorf("ListDigests = %v, %v, want an empty store", stored, err)
			}
		})
	}
}
