// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2022, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package archive

import (
	"fmt"
	"path/filepath"
	"strings"
)

// SafeJoin joins an untrusted archive entry name onto dst and returns an error
// if the cleaned result is not dst itself or a path beneath it.  Absolute
// names (e.g. "/etc/passwd") and "./"-prefixed names are re-rooted under dst
// by filepath.Join and are therefore accepted.
func SafeJoin(dst, name string) (string, error) {
	dst = filepath.Clean(dst)
	path := filepath.Join(dst, name)

	rel, err := filepath.Rel(dst, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("archive entry %q escapes destination %q", name, dst)
	}

	return path, nil
}
