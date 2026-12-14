// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package plat

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"kraftkit.sh/kconfig"
	"kraftkit.sh/unikraft"
)

func TestNewPlatformFromOptionsAndMethods(t *testing.T) {
	tmpDir := t.TempDir()
	customKC := kconfig.KeyValueMap{
		"CONFIG_CUSTOM_PLAT": &kconfig.KeyValue{Key: "CONFIG_CUSTOM_PLAT", Value: "y"},
	}

	p := NewPlatformFromOptions(
		WithName("qemu"),
		WithVersion("v0.16.0"),
		WithSource("https://github.com/unikraft/unikraft.git"),
		WithPath(tmpDir),
		WithInternal(true),
		WithKConfig(customKC),
	)

	if p.Name() != "qemu" {
		t.Errorf("Name() = %q, want %q", p.Name(), "qemu")
	}
	if p.String() != "qemu" {
		t.Errorf("String() = %q, want %q", p.String(), "qemu")
	}
	if p.Version() != "v0.16.0" {
		t.Errorf("Version() = %q, want %q", p.Version(), "v0.16.0")
	}
	if p.Source() != "https://github.com/unikraft/unikraft.git" {
		t.Errorf("Source() = %q, want %q", p.Source(), "https://github.com/unikraft/unikraft.git")
	}
	if p.Path() != tmpDir {
		t.Errorf("Path() = %q, want %q", p.Path(), tmpDir)
	}
	if p.Type() != unikraft.ComponentTypePlat {
		t.Errorf("Type() = %v, want %v", p.Type(), unikraft.ComponentTypePlat)
	}
	if !p.(*PlatformConfig).internal {
		t.Errorf("internal = false, want true")
	}
	if !p.(*PlatformConfig).IsUnpacked() {
		t.Errorf("IsUnpacked() for directory = false, want true")
	}

	filePath := filepath.Join(tmpDir, "not-a-dir")
	if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	filePlat := NewPlatformFromOptions(WithPath(filePath))
	if filePlat.(*PlatformConfig).IsUnpacked() {
		t.Errorf("IsUnpacked() for regular file = true, want false")
	}

	missingPlat := NewPlatformFromOptions(WithPath(filepath.Join(tmpDir, "missing")))
	if missingPlat.(*PlatformConfig).IsUnpacked() {
		t.Errorf("IsUnpacked() for missing path = true, want false")
	}
}

func TestPlatformConfig_KConfig(t *testing.T) {
	tests := []struct {
		name     string
		platName string
		extra    kconfig.KeyValueMap
		want     kconfig.KeyValueMap
	}{
		{
			name:     "firecracker sets KVM and FIRECRACKER",
			platName: "firecracker",
			want: kconfig.KeyValueMap{
				"CONFIG_PLAT_KVM":            {Key: "CONFIG_PLAT_KVM", Value: kconfig.Yes},
				"CONFIG_KVM_VMM_FIRECRACKER": {Key: "CONFIG_KVM_VMM_FIRECRACKER", Value: kconfig.Yes},
			},
		},
		{
			name:     "fc alias sets KVM and FIRECRACKER",
			platName: "fc",
			want: kconfig.KeyValueMap{
				"CONFIG_PLAT_KVM":            {Key: "CONFIG_PLAT_KVM", Value: kconfig.Yes},
				"CONFIG_KVM_VMM_FIRECRACKER": {Key: "CONFIG_KVM_VMM_FIRECRACKER", Value: kconfig.Yes},
			},
		},
		{
			name:     "kraftcloud sets KVM and FIRECRACKER",
			platName: "kraftcloud",
			want: kconfig.KeyValueMap{
				"CONFIG_PLAT_KVM":            {Key: "CONFIG_PLAT_KVM", Value: kconfig.Yes},
				"CONFIG_KVM_VMM_FIRECRACKER": {Key: "CONFIG_KVM_VMM_FIRECRACKER", Value: kconfig.Yes},
			},
		},
		{
			name:     "kvm sets KVM and QEMU",
			platName: "kvm",
			want: kconfig.KeyValueMap{
				"CONFIG_PLAT_KVM":     {Key: "CONFIG_PLAT_KVM", Value: kconfig.Yes},
				"CONFIG_KVM_VMM_QEMU": {Key: "CONFIG_KVM_VMM_QEMU", Value: kconfig.Yes},
			},
		},
		{
			name:     "qemu sets KVM and QEMU",
			platName: "qemu",
			want: kconfig.KeyValueMap{
				"CONFIG_PLAT_KVM":     {Key: "CONFIG_PLAT_KVM", Value: kconfig.Yes},
				"CONFIG_KVM_VMM_QEMU": {Key: "CONFIG_KVM_VMM_QEMU", Value: kconfig.Yes},
			},
		},
		{
			name:     "xen sets PLAT_XEN",
			platName: "xen",
			want: kconfig.KeyValueMap{
				"CONFIG_PLAT_XEN": {Key: "CONFIG_PLAT_XEN", Value: kconfig.Yes},
			},
		},
		{
			name:     "hyperlight sets PLAT_HYPERLIGHT",
			platName: "hyperlight",
			want: kconfig.KeyValueMap{
				"CONFIG_PLAT_HYPERLIGHT": {Key: "CONFIG_PLAT_HYPERLIGHT", Value: kconfig.Yes},
			},
		},
		{
			name:     "hl alias sets PLAT_HYPERLIGHT",
			platName: "hl",
			want: kconfig.KeyValueMap{
				"CONFIG_PLAT_HYPERLIGHT": {Key: "CONFIG_PLAT_HYPERLIGHT", Value: kconfig.Yes},
			},
		},
		{
			name:     "linuxu sets PLAT_LINUXU",
			platName: "linuxu",
			want: kconfig.KeyValueMap{
				"CONFIG_PLAT_LINUXU": {Key: "CONFIG_PLAT_LINUXU", Value: kconfig.Yes},
			},
		},
		{
			name:     "custom platform preserves extra kconfig",
			platName: "custom-plat",
			extra: kconfig.KeyValueMap{
				"CONFIG_CUSTOM": {Key: "CONFIG_CUSTOM", Value: kconfig.Yes},
			},
			want: kconfig.KeyValueMap{
				"CONFIG_CUSTOM": {Key: "CONFIG_CUSTOM", Value: kconfig.Yes},
			},
		},
		{
			name:     "custom platform without extra returns empty map",
			platName: "custom-plat",
			want:     kconfig.KeyValueMap{},
		},
		{
			name:     "known platform merges extra kconfig",
			platName: "qemu",
			extra: kconfig.KeyValueMap{
				"CONFIG_CUSTOM": {Key: "CONFIG_CUSTOM", Value: kconfig.Yes},
			},
			want: kconfig.KeyValueMap{
				"CONFIG_PLAT_KVM":     {Key: "CONFIG_PLAT_KVM", Value: kconfig.Yes},
				"CONFIG_KVM_VMM_QEMU": {Key: "CONFIG_KVM_VMM_QEMU", Value: kconfig.Yes},
				"CONFIG_CUSTOM":       {Key: "CONFIG_CUSTOM", Value: kconfig.Yes},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := NewPlatformFromOptions(
				WithName(tc.platName),
				WithKConfig(tc.extra),
			).(*PlatformConfig)

			got := cfg.KConfig()
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("KConfig() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestTransformFromSchema(t *testing.T) {
	if _, err := TransformFromSchema(context.Background(), 42); err == nil {
		t.Errorf("TransformFromSchema with non-string expected error, got nil")
	}

	baseDir := t.TempDir()
	ctxWithBase := unikraft.WithContext(context.Background(), &unikraft.Context{
		UK_BASE: baseDir,
	})

	tests := []struct {
		name     string
		ctx      context.Context
		in       string
		wantName string
		wantPath string
	}{
		{
			name:     "firecracker alias resolves to fc",
			ctx:      ctxWithBase,
			in:       "firecracker",
			wantName: "fc",
			wantPath: filepath.Join(baseDir, unikraft.VendorDir, "plats", "fc"),
		},
		{
			name:     "fc stays fc",
			ctx:      ctxWithBase,
			in:       "fc",
			wantName: "fc",
			wantPath: filepath.Join(baseDir, unikraft.VendorDir, "plats", "fc"),
		},
		{
			name:     "kvm alias resolves to qemu",
			ctx:      ctxWithBase,
			in:       "kvm",
			wantName: "qemu",
			wantPath: filepath.Join(baseDir, unikraft.VendorDir, "plats", "qemu"),
		},
		{
			name:     "hl alias resolves to hyperlight",
			ctx:      ctxWithBase,
			in:       "hl",
			wantName: "hyperlight",
			wantPath: filepath.Join(baseDir, unikraft.VendorDir, "plats", "hyperlight"),
		},
		{
			name:     "unknown platform stays unchanged",
			ctx:      ctxWithBase,
			in:       "custom-plat",
			wantName: "custom-plat",
			wantPath: filepath.Join(baseDir, unikraft.VendorDir, "plats", "custom-plat"),
		},
		{
			name:     "missing unikraft context leaves Path empty",
			ctx:      context.Background(),
			in:       "kvm",
			wantName: "qemu",
			wantPath: "",
		},
		{
			name:     "empty UK_BASE leaves Path empty",
			ctx:      unikraft.WithContext(context.Background(), &unikraft.Context{}),
			in:       "firecracker",
			wantName: "fc",
			wantPath: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := TransformFromSchema(tc.ctx, tc.in)
			if err != nil {
				t.Fatalf("TransformFromSchema(%q) unexpected error: %v", tc.in, err)
			}

			cfg, ok := got.(PlatformConfig)
			if !ok {
				t.Fatalf("got %T, want PlatformConfig", got)
			}
			if cfg.Name() != tc.wantName {
				t.Errorf("Name() = %q, want %q", cfg.Name(), tc.wantName)
			}
			if cfg.Path() != tc.wantPath {
				t.Errorf("Path() = %q, want %q", cfg.Path(), tc.wantPath)
			}
		})
	}
}
