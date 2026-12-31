// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package target

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"kraftkit.sh/unikraft"
)

func TestTransformFromSchema(t *testing.T) {
	buildCtx := unikraft.WithContext(context.Background(), &unikraft.Context{
		UK_NAME:   "app",
		BUILD_DIR: "/build",
	})

	tests := []struct {
		name          string
		ctx           context.Context
		input         interface{}
		wantName      string
		wantPlat      string
		wantArch      string
		wantKernel    string
		wantKernelDbg string
		wantErrPart   string
	}{
		{
			name:     "string shorthand plat/arch",
			input:    "qemu/x86_64",
			wantPlat: "qemu",
			wantArch: "x86_64",
		},
		{
			name:        "string missing slash returns error",
			input:       "qemu",
			wantErrPart: "invalid target format",
		},
		{
			name: "map with full fields",
			input: map[string]interface{}{
				"name":         "web",
				"platform":     "qemu",
				"architecture": "arm64",
				"output":       "build/web",
				"kconfig":      map[string]interface{}{"CONFIG_FOO": "y"},
			},
			wantName:   "web",
			wantPlat:   "qemu",
			wantArch:   "arm64",
			wantKernel: "build/web",
		},
		{
			name: "map with plat/arch combined in platform field",
			input: map[string]interface{}{
				"plat": "fc/x86_64",
			},
			wantPlat: "fc",
			wantArch: "x86_64",
		},
		{
			name: "map missing architecture returns error without panic",
			input: map[string]interface{}{
				"platform": "qemu",
			},
			wantErrPart: "architecture must be specified",
		},
		{
			name: "map missing platform returns error without panic",
			input: map[string]interface{}{
				"architecture": "x86_64",
			},
			wantErrPart: "platform must be specified",
		},
		{
			name: "BUILD_DIR with missing architecture returns error without panic",
			ctx:  buildCtx,
			input: map[string]interface{}{
				"platform": "qemu",
			},
			wantErrPart: "architecture must be specified",
		},
		{
			name: "BUILD_DIR with missing platform returns error without panic",
			ctx:  buildCtx,
			input: map[string]interface{}{
				"architecture": "x86_64",
			},
			wantErrPart: "platform must be specified",
		},
		{
			name:          "BUILD_DIR sets Kernel and KernelDbg for qemu/x86_64",
			ctx:           buildCtx,
			input:         "qemu/x86_64",
			wantName:      "app",
			wantPlat:      "qemu",
			wantArch:      "x86_64",
			wantKernel:    filepath.Join("/build", "app_qemu-x86_64"),
			wantKernelDbg: filepath.Join("/build", "app_qemu-x86_64.dbg"),
		},
		{
			name: "map with non-string name returns error",
			input: map[string]interface{}{
				"name": 123,
			},
			wantErrPart: "target 'name' must be a string",
		},
		{
			name:        "unsupported input type returns error",
			input:       42,
			wantErrPart: "invalid type",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := tc.ctx
			if ctx == nil {
				ctx = context.Background()
			}

			got, err := TransformFromSchema(ctx, tc.input)
			if tc.wantErrPart != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil (val=%+v)", tc.wantErrPart, got)
				}
				if !strings.Contains(err.Error(), tc.wantErrPart) {
					t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErrPart)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			cfg, ok := got.(TargetConfig)
			if !ok {
				t.Fatalf("got %T, want TargetConfig", got)
			}
			if cfg.Name() != tc.wantName {
				t.Errorf("Name() = %q, want %q", cfg.Name(), tc.wantName)
			}
			if cfg.Platform().Name() != tc.wantPlat {
				t.Errorf("Platform().Name() = %q, want %q", cfg.Platform().Name(), tc.wantPlat)
			}
			if cfg.Architecture().Name() != tc.wantArch {
				t.Errorf("Architecture().Name() = %q, want %q", cfg.Architecture().Name(), tc.wantArch)
			}
			if cfg.Kernel() != tc.wantKernel {
				t.Errorf("Kernel() = %q, want %q", cfg.Kernel(), tc.wantKernel)
			}
			if cfg.KernelDbg() != tc.wantKernelDbg {
				t.Errorf("KernelDbg() = %q, want %q", cfg.KernelDbg(), tc.wantKernelDbg)
			}
		})
	}
}
