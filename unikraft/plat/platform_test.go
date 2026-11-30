// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package plat

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kraftkit.sh/kconfig"
	mplatform "kraftkit.sh/machine/platform"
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

	tree, err := p.KConfigTree(context.Background())
	if err != nil || tree != nil {
		t.Errorf("KConfigTree() = (%v, %v), want (nil, nil)", tree, err)
	}

	marshaled, err := p.(*PlatformConfig).MarshalYAML()
	if err != nil || marshaled != nil {
		t.Errorf("MarshalYAML() = (%v, %v), want (nil, nil)", marshaled, err)
	}

	if info := p.PrintInfo(context.Background()); !strings.Contains(info, "PlatformConfig.PrintInfo") {
		t.Errorf("PrintInfo() = %q, want placeholder message", info)
	}
}

func TestPlatformConfig_KConfig(t *testing.T) {
	tests := []struct {
		name      string
		platName  string
		extra     kconfig.KeyValueMap
		wantKeys  []string
		wantExtra bool
	}{
		{
			name:     "firecracker sets KVM and FIRECRACKER",
			platName: "firecracker",
			wantKeys: []string{"CONFIG_PLAT_KVM", "CONFIG_KVM_VMM_FIRECRACKER"},
		},
		{
			name:     "fc alias sets KVM and FIRECRACKER",
			platName: "fc",
			wantKeys: []string{"CONFIG_PLAT_KVM", "CONFIG_KVM_VMM_FIRECRACKER"},
		},
		{
			name:     "kraftcloud sets KVM and FIRECRACKER",
			platName: "kraftcloud",
			wantKeys: []string{"CONFIG_PLAT_KVM", "CONFIG_KVM_VMM_FIRECRACKER"},
		},
		{
			name:     "kvm sets KVM and QEMU",
			platName: "kvm",
			wantKeys: []string{"CONFIG_PLAT_KVM", "CONFIG_KVM_VMM_QEMU"},
		},
		{
			name:     "qemu sets KVM and QEMU",
			platName: "qemu",
			wantKeys: []string{"CONFIG_PLAT_KVM", "CONFIG_KVM_VMM_QEMU"},
		},
		{
			name:     "xen sets PLAT_XEN",
			platName: "xen",
			wantKeys: []string{"CONFIG_PLAT_XEN"},
		},
		{
			name:     "hyperlight sets PLAT_HYPERLIGHT",
			platName: "hyperlight",
			wantKeys: []string{"CONFIG_PLAT_HYPERLIGHT"},
		},
		{
			name:     "hl alias sets PLAT_HYPERLIGHT",
			platName: "hl",
			wantKeys: []string{"CONFIG_PLAT_HYPERLIGHT"},
		},
		{
			name:     "linuxu sets PLAT_LINUXU",
			platName: "linuxu",
			wantKeys: []string{"CONFIG_PLAT_LINUXU"},
		},
		{
			name:     "custom platform preserves extra kconfig",
			platName: "custom-plat",
			extra: kconfig.KeyValueMap{
				"CONFIG_CUSTOM": &kconfig.KeyValue{Key: "CONFIG_CUSTOM", Value: "y"},
			},
			wantExtra: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := NewPlatformFromOptions(
				WithName(tc.platName),
				WithKConfig(tc.extra),
			).(*PlatformConfig)

			got := cfg.KConfig()
			for _, key := range tc.wantKeys {
				if _, ok := got[key]; !ok {
					t.Errorf("KConfig() missing key %q; map = %+v", key, got)
				}
			}
			if tc.wantExtra {
				if _, ok := got["CONFIG_CUSTOM"]; !ok {
					t.Errorf("KConfig() missing custom key CONFIG_CUSTOM")
				}
			}
		})
	}
}

func TestTransformFromSchema(t *testing.T) {
	if _, err := TransformFromSchema(context.Background(), 42); err == nil {
		t.Errorf("TransformFromSchema with non-string expected error, got nil")
	}

	baseDir := t.TempDir()
	ctx := unikraft.WithContext(context.Background(), &unikraft.Context{
		UK_BASE: baseDir,
	})

	var inputName string
	var expectedName string
	for alias, plat := range mplatform.PlatformsByName() {
		inputName = alias
		expectedName = plat.String()
		break
	}
	if inputName == "" {
		inputName = "qemu"
		expectedName = "qemu"
	}

	got, err := TransformFromSchema(ctx, inputName)
	if err != nil {
		t.Fatalf("TransformFromSchema(%q) unexpected error: %v", inputName, err)
	}

	cfg, ok := got.(PlatformConfig)
	if !ok {
		t.Fatalf("got %T, want PlatformConfig", got)
	}
	if cfg.Name() != expectedName {
		t.Errorf("cfg.Name() = %q, want %q", cfg.Name(), expectedName)
	}
	wantPath, _ := unikraft.PlaceComponent(baseDir, unikraft.ComponentTypePlat, expectedName)
	if cfg.Path() != wantPath {
		t.Errorf("cfg.Path() = %q, want %q", cfg.Path(), wantPath)
	}
}
