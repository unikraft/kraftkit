// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package arch

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"kraftkit.sh/kconfig"
	"kraftkit.sh/unikraft"
)

func TestArchitectureLookupAndAliases(t *testing.T) {
	if got := ArchitectureX86_64.String(); got != "x86_64" {
		t.Errorf("ArchitectureX86_64.String() = %q, want %q", got, "x86_64")
	}

	tests := []struct {
		name string
		want ArchitectureName
	}{
		{name: "x86_64", want: ArchitectureX86_64},
		{name: "arm64", want: ArchitectureArm64},
		{name: "arm", want: ArchitectureArm},
		{name: "riscv64", want: ArchitectureRISCV64},
		{name: "unknown-arch", want: ArchitectureUnknown},
		{name: "", want: ArchitectureUnknown},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ArchitectureByName(tc.name); got != tc.want {
				t.Errorf("ArchitectureByName(%q) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}

	all := Architectures()
	if len(all) != 4 {
		t.Fatalf("Architectures() returned %d items, want 4", len(all))
	}

	byName := ArchitecturesByName()
	if len(byName) != 4 {
		t.Fatalf("ArchitecturesByName() returned %d entries, want 4", len(byName))
	}

	aliases := ArchitectureAliases()
	for _, archName := range all {
		gotAliases, ok := aliases[archName]
		if !ok || len(gotAliases) != 1 || gotAliases[0] != string(archName) {
			t.Errorf("ArchitectureAliases()[%q] = %v, want [%q]", archName, gotAliases, archName)
		}
	}
}

func TestNewArchitectureFromSchemaAndOptions(t *testing.T) {
	if _, err := NewArchitectureFromSchema(""); err == nil {
		t.Errorf("NewArchitectureFromSchema(\"\") expected error, got nil")
	}

	fromSchema, err := NewArchitectureFromSchema("arm64")
	if err != nil {
		t.Fatalf("NewArchitectureFromSchema(\"arm64\") unexpected error: %v", err)
	}
	if fromSchema.Name() != "arm64" || fromSchema.String() != "arm64" {
		t.Errorf("unexpected schema arch name: Name()=%q String()=%q", fromSchema.Name(), fromSchema.String())
	}

	tmpDir := t.TempDir()
	customKC := kconfig.KeyValueMap{
		"CONFIG_CUSTOM": &kconfig.KeyValue{Key: "CONFIG_CUSTOM", Value: "y"},
	}

	arch := NewArchitectureFromOptions(
		WithName("x86_64"),
		WithVersion("v0.16.0"),
		WithSource("https://github.com/unikraft/unikraft.git"),
		WithPath(tmpDir),
		WithKConfig(customKC),
	)

	if arch.Name() != "x86_64" {
		t.Errorf("Name() = %q, want %q", arch.Name(), "x86_64")
	}
	if arch.Version() != "v0.16.0" {
		t.Errorf("Version() = %q, want %q", arch.Version(), "v0.16.0")
	}
	if arch.Source() != "https://github.com/unikraft/unikraft.git" {
		t.Errorf("Source() = %q, want %q", arch.Source(), "https://github.com/unikraft/unikraft.git")
	}
	if arch.Path() != tmpDir {
		t.Errorf("Path() = %q, want %q", arch.Path(), tmpDir)
	}
	if arch.Type() != unikraft.ComponentTypeArch {
		t.Errorf("Type() = %v, want %v", arch.Type(), unikraft.ComponentTypeArch)
	}
	if !arch.(*ArchitectureConfig).IsUnpacked() {
		t.Errorf("IsUnpacked() for existing directory = false, want true")
	}

	filePath := filepath.Join(tmpDir, "not-a-dir")
	if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	fileArch := NewArchitectureFromOptions(WithPath(filePath))
	if fileArch.(*ArchitectureConfig).IsUnpacked() {
		t.Errorf("IsUnpacked() for regular file = true, want false")
	}

	missingArch := NewArchitectureFromOptions(WithPath(filepath.Join(tmpDir, "missing")))
	if missingArch.(*ArchitectureConfig).IsUnpacked() {
		t.Errorf("IsUnpacked() for missing path = true, want false")
	}

	tree, err := arch.KConfigTree(context.Background())
	if err != nil || tree != nil {
		t.Errorf("KConfigTree() = (%v, %v), want (nil, nil)", tree, err)
	}

	marshaled, err := arch.(*ArchitectureConfig).MarshalYAML()
	if err != nil || marshaled != nil {
		t.Errorf("MarshalYAML() = (%v, %v), want (nil, nil)", marshaled, err)
	}

	if info := arch.PrintInfo(context.Background()); !strings.Contains(info, "ArchitectureConfig.PrintInfo") {
		t.Errorf("PrintInfo() = %q, want placeholder message", info)
	}
}

func TestArchitectureConfig_KConfig(t *testing.T) {
	tests := []struct {
		name      string
		archName  string
		extra     kconfig.KeyValueMap
		wantKey   string
		wantExtra bool
	}{
		{
			name:     "x86_64 sets ARCH_X86_64",
			archName: "x86_64",
			wantKey:  kconfig.Prefix + "ARCH_X86_64",
		},
		{
			name:     "arm sets ARCH_ARM_32",
			archName: "arm",
			wantKey:  kconfig.Prefix + "ARCH_ARM_32",
		},
		{
			name:     "arm64 sets ARCH_ARM_64",
			archName: "arm64",
			wantKey:  kconfig.Prefix + "ARCH_ARM_64",
		},
		{
			name:     "riscv64 sets ARCH_RISCV_64",
			archName: "riscv64",
			wantKey:  kconfig.Prefix + "ARCH_RISCV_64",
		},
		{
			name:     "unknown arch skips ARCH_* entry",
			archName: "mips",
			extra: kconfig.KeyValueMap{
				"CONFIG_FOO": &kconfig.KeyValue{Key: "CONFIG_FOO", Value: "y"},
			},
			wantExtra: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := NewArchitectureFromOptions(
				WithName(tc.archName),
				WithKConfig(tc.extra),
			).(*ArchitectureConfig)

			got := cfg.KConfig()
			if tc.wantKey != "" {
				if _, ok := got[tc.wantKey]; !ok {
					t.Errorf("KConfig() missing key %q; map = %+v", tc.wantKey, got)
				}
			}
			if tc.wantExtra {
				if _, ok := got["CONFIG_FOO"]; !ok {
					t.Errorf("KConfig() missing custom key CONFIG_FOO")
				}
			}
		})
	}
}

func TestHostArchitecture(t *testing.T) {
	got, err := HostArchitecture()
	switch runtime.GOARCH {
	case "amd64":
		if err != nil || got != "x86_64" {
			t.Errorf("HostArchitecture() = (%q, %v), want (\"x86_64\", nil)", got, err)
		}
	case "arm", "arm64", "riscv64":
		if err != nil || got != runtime.GOARCH {
			t.Errorf("HostArchitecture() = (%q, %v), want (%q, nil)", got, err, runtime.GOARCH)
		}
	default:
		if err == nil {
			t.Errorf("HostArchitecture() on %s expected error, got %q", runtime.GOARCH, got)
		}
	}
}

func TestTransformFromSchema(t *testing.T) {
	if _, err := TransformFromSchema(context.Background(), 123); err == nil {
		t.Errorf("TransformFromSchema with int expected error, got nil")
	}

	baseDir := t.TempDir()
	ctx := unikraft.WithContext(context.Background(), &unikraft.Context{
		UK_BASE: baseDir,
	})

	got, err := TransformFromSchema(ctx, "x86_64")
	if err != nil {
		t.Fatalf("TransformFromSchema() unexpected error: %v", err)
	}

	cfg, ok := got.(ArchitectureConfig)
	if !ok {
		t.Fatalf("got %T, want ArchitectureConfig", got)
	}
	if cfg.Name() != "x86_64" {
		t.Errorf("cfg.Name() = %q, want %q", cfg.Name(), "x86_64")
	}
	wantPath, _ := unikraft.PlaceComponent(baseDir, unikraft.ComponentTypeArch, "x86_64")
	if cfg.Path() != wantPath {
		t.Errorf("cfg.Path() = %q, want %q", cfg.Path(), wantPath)
	}

	_ = reflect.DeepEqual(nil, nil)
}
