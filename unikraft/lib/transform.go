// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2022, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package lib

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"kraftkit.sh/kconfig"
	"kraftkit.sh/unikraft"
	"kraftkit.sh/unikraft/component"
	"kraftkit.sh/utils"
)

// TransformFromSchema parses an input schema and returns an instantiated
// LibraryConfig
func TransformFromSchema(ctx context.Context, name string, props interface{}) (LibraryConfig, error) {
	uk := unikraft.FromContext(ctx)
	lib := LibraryConfig{}

	if len(name) > 0 {
		lib.name = name
	}

	if uk != nil && uk.UK_BASE != "" {
		lib.path, _ = unikraft.PlaceComponent(
			uk.UK_BASE,
			unikraft.ComponentTypeLib,
			lib.name,
		)

		// TranslateFromSchema treats a source it cannot find as a version.
		entry, _ := props.(map[string]interface{})
		source, _ := entry["source"].(string)
		if source != "" && !filepath.IsAbs(source) {
			path := utils.RelativePath(uk.UK_BASE, source)
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				entry = maps.Clone(entry)
				entry["source"] = path
				props = entry
			}
		}
	}

	c, err := component.TranslateFromSchema(props)
	if err != nil {
		return lib, err
	}

	if source, ok := c["source"]; ok {
		lib.source, ok = source.(string)
		if !ok {
			return lib, fmt.Errorf("library 'source' must be a string, got %T", source)
		}

		// If the provided source is a directory on the host, set the "path" to this
		// value.  The "path" is the location on disk where the microlibrary will
		// eventually saved by the relevant package manager.  For completeness, use
		// absolute paths for both the path and the source.
		if f, err := os.Stat(lib.source); err == nil && f.IsDir() {
			if uk != nil && uk.UK_BASE != "" {
				lib.path = utils.RelativePath(uk.UK_BASE, lib.source)
				lib.source = lib.path
			} else {
				lib.path = lib.source
			}
		}
	}

	// If the library path doesn't exist but the library name starts with "app-",
	// check if it was pulled as an application (e.g., app-elfloader is pulled to
	// .unikraft/apps/elfloader). This handles the case where a component that is
	// structurally a library is hosted in an "app-*" repository.
	if uk != nil && uk.UK_BASE != "" {
		if _, err := os.Stat(lib.path); os.IsNotExist(err) {
			if strings.HasPrefix(lib.name, "app-") {
				// Try finding it in apps directory without the "app-" prefix
				altPath, _ := unikraft.PlaceComponent(
					uk.UK_BASE,
					unikraft.ComponentTypeApp,
					strings.TrimPrefix(lib.name, "app-"),
				)
				if f, err := os.Stat(altPath); err == nil && f.IsDir() {
					lib.path = altPath
				}
			}
		}
	}

	if version, ok := c["version"]; ok {
		lib.version, ok = version.(string)
		if !ok {
			return lib, fmt.Errorf("library 'version' must be a string, got %T", version)
		}
	}

	if kconf, ok := c["kconfig"]; ok {
		lib.kconfig, ok = kconf.(kconfig.KeyValueMap)
		if !ok {
			return lib, fmt.Errorf("library 'kconfig' must be a mapping, got %T", kconf)
		}
	}

	return lib, nil
}

// TransformMapFromSchema
func TransformMapFromSchema(ctx context.Context, data interface{}) (interface{}, error) {
	switch value := data.(type) {
	case map[string]interface{}:
		libraries := make(map[string]interface{})
		for name, props := range value {
			switch props.(type) {
			case string, map[string]interface{}:
				comp, err := TransformFromSchema(ctx, name, props)
				if err != nil {
					return nil, err
				}
				libraries[name] = comp

			default:
				return data, fmt.Errorf("invalid type %T for component", props)
			}
		}

		return libraries, nil
	}

	return data, fmt.Errorf("invalid type %T for library", data)
}
