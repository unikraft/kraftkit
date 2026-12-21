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
}

func TestArchitectureConfig_KConfig(t *testing.T) {
	tests := []struct {
		name     string
		archName string
		extra    kconfig.KeyValueMap
		want     kconfig.KeyValueMap
	}{
		{
			name:     "x86_64 sets ARCH_X86_64",
			archName: "x86_64",
			want: kconfig.KeyValueMap{
				"CONFIG_ARCH_X86_64": {Key: "CONFIG_ARCH_X86_64", Value: kconfig.Yes},
			},
		},
		{
			name:     "arm sets ARCH_ARM_32",
			archName: "arm",
			want: kconfig.KeyValueMap{
				"CONFIG_ARCH_ARM_32": {Key: "CONFIG_ARCH_ARM_32", Value: kconfig.Yes},
			},
		},
		{
			name:     "arm64 sets ARCH_ARM_64",
			archName: "arm64",
			want: kconfig.KeyValueMap{
				"CONFIG_ARCH_ARM_64": {Key: "CONFIG_ARCH_ARM_64", Value: kconfig.Yes},
			},
		},
		{
			name:     "riscv64 sets ARCH_RISCV_64",
			archName: "riscv64",
			want: kconfig.KeyValueMap{
				"CONFIG_ARCH_RISCV_64": {Key: "CONFIG_ARCH_RISCV_64", Value: kconfig.Yes},
			},
		},
		{
			name:     "unknown arch skips ARCH_* entry",
			archName: "mips",
			extra: kconfig.KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: kconfig.Yes},
			},
			want: kconfig.KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: kconfig.Yes},
			},
		},
		{
			name:     "unknown arch without extra returns empty map",
			archName: "mips",
			want:     kconfig.KeyValueMap{},
		},
		{
			name:     "known arch merges extra kconfig",
			archName: "x86_64",
			extra: kconfig.KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: kconfig.Yes},
			},
			want: kconfig.KeyValueMap{
				"CONFIG_ARCH_X86_64": {Key: "CONFIG_ARCH_X86_64", Value: kconfig.Yes},
				"CONFIG_FOO":         {Key: "CONFIG_FOO", Value: kconfig.Yes},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := NewArchitectureFromOptions(
				WithName(tc.archName),
				WithKConfig(tc.extra),
			).(*ArchitectureConfig)

			got := cfg.KConfig()
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("KConfig() = %+v, want %+v", got, tc.want)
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
			name:     "sets name and places arch under UK_BASE",
			ctx:      ctxWithBase,
			in:       "x86_64",
			wantName: "x86_64",
			wantPath: filepath.Join(baseDir, unikraft.VendorDir, "archs", "x86_64"),
		},
		{
			name:     "missing unikraft context leaves Path empty",
			ctx:      context.Background(),
			in:       "arm64",
			wantName: "arm64",
			wantPath: "",
		},
		{
			name:     "empty UK_BASE leaves Path empty",
			ctx:      unikraft.WithContext(context.Background(), &unikraft.Context{}),
			in:       "riscv64",
			wantName: "riscv64",
			wantPath: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := TransformFromSchema(tc.ctx, tc.in)
			if err != nil {
				t.Fatalf("TransformFromSchema(%q) unexpected error: %v", tc.in, err)
			}

			cfg, ok := got.(ArchitectureConfig)
			if !ok {
				t.Fatalf("got %T, want ArchitectureConfig", got)
			}
			if cfg.Name() != tc.wantName {
				t.Errorf("cfg.Name() = %q, want %q", cfg.Name(), tc.wantName)
			}
			if cfg.Path() != tc.wantPath {
				t.Errorf("cfg.Path() = %q, want %q", cfg.Path(), tc.wantPath)
			}
		})
	}
}
