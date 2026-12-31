// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2022, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package target

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"kraftkit.sh/kconfig"
	"kraftkit.sh/unikraft"
	"kraftkit.sh/unikraft/arch"
	"kraftkit.sh/unikraft/plat"
)

func TransformFromSchema(ctx context.Context, data interface{}) (interface{}, error) {
	var err error
	uk := unikraft.FromContext(ctx)
	t := TargetConfig{}
	if uk != nil && uk.UK_NAME != "" {
		t.name = uk.UK_NAME
	}

	switch value := data.(type) {
	case string:
		split := strings.SplitN(value, "/", 2)

		if len(split) != 2 {
			return nil, fmt.Errorf("invalid target format: %s", value)
		}

		platform, err := plat.TransformFromSchema(ctx, split[0])
		if err != nil {
			return nil, err
		}

		t.platform = platform.(plat.PlatformConfig)

		architecture, err := arch.TransformFromSchema(ctx, split[1])
		if err != nil {
			return nil, err
		}

		t.architecture = architecture.(arch.ArchitectureConfig)

	case map[string]interface{}:
		for key, prop := range value {
			switch key {
			case "name":
				name, ok := prop.(string)
				if !ok {
					return nil, fmt.Errorf("target 'name' must be a string, got %T", prop)
				}
				t.name = name

			case "architecture", "arch":
				architecture, err := arch.TransformFromSchema(ctx, prop)
				if err != nil {
					return nil, err
				}

				t.architecture = architecture.(arch.ArchitectureConfig)

			case "platform", "plat":
				p, ok := prop.(string)
				if !ok {
					return nil, fmt.Errorf("target 'platform' must be a string, got %T", prop)
				}
				if strings.Contains(p, "/") {
					split := strings.SplitN(p, "/", 2)
					p = split[0]

					architecture, err := arch.TransformFromSchema(ctx, split[1])
					if err != nil {
						return nil, err
					}

					t.architecture = architecture.(arch.ArchitectureConfig)
				}

				platform, err := plat.TransformFromSchema(ctx, p)
				if err != nil {
					return nil, err
				}

				t.platform = platform.(plat.PlatformConfig)

			case "kernel":
				kernel, ok := prop.(string)
				if !ok {
					return nil, fmt.Errorf("target 'kernel' must be a string, got %T", prop)
				}
				t.name = kernel

			case "kconfig":
				switch tprop := prop.(type) {
				case map[string]interface{}:
					t.kconfig, err = kconfig.NewKeyValueMapFromMap(tprop)
				case []interface{}:
					t.kconfig, err = kconfig.NewKeyValueMapFromSlice(tprop...)
				}
				if err != nil {
					return nil, err
				}

			case "output":
				output, ok := prop.(string)
				if !ok {
					return nil, fmt.Errorf("target 'output' must be a string, got %T", prop)
				}
				t.kernel = output
			}
		}
	default:
		return data, fmt.Errorf("invalid type %T for target", data)
	}

	if t.Architecture() == nil || t.Architecture().Name() == "" {
		return nil, fmt.Errorf("architecture must be specified for all targets")
	}

	if t.Platform() == nil || t.Platform().Name() == "" {
		return nil, fmt.Errorf("platform must be specified for all targets")
	}

	if uk != nil && uk.BUILD_DIR != "" {
		if t.kernel == "" {
			kernel, err := KernelName(t)
			if err != nil {
				return nil, err
			}

			t.kernel = filepath.Join(uk.BUILD_DIR, kernel)
		}

		if t.kernelDbg == "" {
			kernelDbg, err := KernelDbgName(t)
			if err != nil {
				return nil, err
			}

			t.kernelDbg = filepath.Join(uk.BUILD_DIR, kernelDbg)
		}
	}

	return t, nil
}
