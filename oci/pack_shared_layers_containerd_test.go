//go:build !openbsd && !netbsd

// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package oci

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/containerd/containerd/v2/client"
	"github.com/containerd/containerd/v2/core/images"
	"github.com/containerd/containerd/v2/core/leases"
	"github.com/containerd/containerd/v2/plugins/content/local"
	"github.com/containerd/errdefs"
	"github.com/opencontainers/go-digest"

	"kraftkit.sh/oci/handler"
	"kraftkit.sh/packmanager"
)

// Run the tests against a containerd client without a daemon: the content store
// is the one of containerd, images and labels are kept in memory.
func init() {
	testStores["containerd"] = func(t *testing.T) handler.Handler {
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, "blobs"), 0o755); err != nil {
			t.Fatal(err)
		}

		labels := &memoryLabels{labels: map[digest.Digest]map[string]string{}}
		cs, err := local.NewLabeledStore(root, labels)
		if err != nil {
			t.Fatal(err)
		}

		is := &memoryImages{images: map[string]images.Image{}}
		c, err := client.New("", client.WithServices(
			client.WithContentStore(cs),
			client.WithImageStore(is),
			client.WithLeasesService(noLeases{}),
		))
		if err != nil {
			t.Fatal(err)
		}

		_, handle, err := handler.NewContainerdWithClient(context.Background(), c)
		if err != nil {
			t.Fatal(err)
		}

		return containerdStore{handle, is, labels}
	}
}

type containerdStore struct {
	*handler.ContainerdHandler
	images *memoryImages
	labels *memoryLabels
}

// tag creates another image with the same target, like `ctr image tag` does.
func (s containerdStore) tag(from, to string) {
	image := s.images.images[from]
	image.Name = to
	s.images.images[to] = image
}

// Images which were pulled by containerd do not have the labels of KraftKit.
func TestContainerdKeepsLayersOfPulledImage(t *testing.T) {
	store := testStores["containerd"](t).(containerdStore)

	runtime := packRuntime(t, store, "localhost/base:latest", packmanager.StrategyMerge)
	app := packApp(t, store, "localhost/app:latest", runtime, "/one")

	index := store.images.images["localhost/base:latest"].Target.Digest
	for _, dgst := range []digest.Digest{index, runtime.(*ociPackage).manifest.desc.Digest} {
		if err := store.labels.Set(dgst, nil); err != nil {
			t.Fatal(err)
		}
	}

	remove(t, app)
	assertRunnable(t, store, runtime)
}

type memoryLabels struct {
	mu     sync.Mutex
	labels map[digest.Digest]map[string]string
}

func (s *memoryLabels) Get(dgst digest.Digest) (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.labels[dgst]), nil
}

func (s *memoryLabels) Set(dgst digest.Digest, labels map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.labels[dgst] = maps.Clone(labels)
	return nil
}

func (s *memoryLabels) Update(dgst digest.Digest, update map[string]string) (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.labels[dgst] == nil {
		s.labels[dgst] = map[string]string{}
	}
	for k, v := range update {
		if v == "" {
			delete(s.labels[dgst], k)
		} else {
			s.labels[dgst][k] = v
		}
	}
	return maps.Clone(s.labels[dgst]), nil
}

type memoryImages struct {
	mu     sync.Mutex
	images map[string]images.Image
}

func (s *memoryImages) Get(_ context.Context, name string) (images.Image, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	image, ok := s.images[name]
	if !ok {
		return images.Image{}, errdefs.ErrNotFound
	}
	return image, nil
}

func (s *memoryImages) List(context.Context, ...string) ([]images.Image, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Sorted by name, like containerd does.
	var list []images.Image
	for _, name := range slices.Sorted(maps.Keys(s.images)) {
		list = append(list, s.images[name])
	}
	return list, nil
}

func (s *memoryImages) Create(_ context.Context, image images.Image) (images.Image, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.images[image.Name]; ok {
		return images.Image{}, errdefs.ErrAlreadyExists
	}
	s.images[image.Name] = image
	return image, nil
}

func (s *memoryImages) Update(_ context.Context, image images.Image, _ ...string) (images.Image, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.images[image.Name]; !ok {
		return images.Image{}, errdefs.ErrNotFound
	}
	s.images[image.Name] = image
	return image, nil
}

func (s *memoryImages) Delete(_ context.Context, name string, _ ...images.DeleteOpt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.images[name]; !ok {
		return errdefs.ErrNotFound
	}
	delete(s.images, name)
	return nil
}

// noLeases is enough since nothing collects garbage in these tests.
type noLeases struct{ leases.Manager }

func (noLeases) Create(context.Context, ...leases.Opt) (leases.Lease, error) {
	return leases.Lease{ID: "test"}, nil
}

func (noLeases) Delete(context.Context, leases.Lease, ...leases.DeleteOpt) error {
	return nil
}
