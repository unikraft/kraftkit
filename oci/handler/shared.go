// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package handler

import (
	"context"

	"github.com/opencontainers/go-digest"
)

// blobsUsedByOthers returns the configs and layers which are referenced by any
// stored manifest except the provided one.  Blobs are stored once by digest and
// can be shared, e.g. between a runtime and the applications packaged with it.
func blobsUsedByOthers(ctx context.Context, handle ManifestLister, dgst digest.Digest) (map[digest.Digest]struct{}, error) {
	manifests, err := handle.ListManifests(ctx)
	if err != nil {
		return nil, err
	}

	used := map[digest.Digest]struct{}{}
	for other, manifest := range manifests {
		if other == dgst.String() {
			continue
		}

		used[manifest.Config.Digest] = struct{}{}
		for _, layer := range manifest.Layers {
			used[layer.Digest] = struct{}{}
		}
	}

	return used, nil
}
