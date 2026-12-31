// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package target

import (
	"context"
	"reflect"
	"testing"

	"kraftkit.sh/kconfig"
	"kraftkit.sh/unikraft"
	"kraftkit.sh/unikraft/arch"
	"kraftkit.sh/unikraft/plat"
)

func TestNewTargetFromOptions(t *testing.T) {
	a := arch.NewArchitectureFromOptions(arch.WithName("x86_64"))
	p := plat.NewPlatformFromOptions(plat.WithName("qemu"))
	kc := kconfig.KeyValueMap{
		"CONFIG_FOO": &kconfig.KeyValue{Key: "CONFIG_FOO", Value: "y"},
	}

	tgt := NewTargetFromOptions(
		WithName("my-app"),
		WithArchitecture(a),
		WithPlatform(p),
		WithRoms([]string{"/tmp/rom1.img", "/tmp/rom2.img"}),
		WithKConfig(kc),
		WithKernel("/build/my-app_qemu-x86_64"),
		WithKernelDbg("/build/my-app_qemu-x86_64.dbg"),
		WithCommand([]string{"/bin/app", "--port", "8080"}),
	)

	if tgt.Name() != "my-app" {
		t.Errorf("Name() = %q, want %q", tgt.Name(), "my-app")
	}
	if tgt.Architecture().Name() != "x86_64" {
		t.Errorf("Architecture().Name() = %q, want %q", tgt.Architecture().Name(), "x86_64")
	}
	if tgt.Platform().Name() != "qemu" {
		t.Errorf("Platform().Name() = %q, want %q", tgt.Platform().Name(), "qemu")
	}
	if tgt.Kernel() != "/build/my-app_qemu-x86_64" {
		t.Errorf("Kernel() = %q, want %q", tgt.Kernel(), "/build/my-app_qemu-x86_64")
	}
	if tgt.KernelDbg() != "/build/my-app_qemu-x86_64.dbg" {
		t.Errorf("KernelDbg() = %q, want %q", tgt.KernelDbg(), "/build/my-app_qemu-x86_64.dbg")
	}
	if len(tgt.Roms()) != 2 || tgt.Roms()[0].Source.Path != "/tmp/rom1.img" {
		t.Errorf("Roms() = %+v, want 2 roms starting with /tmp/rom1.img", tgt.Roms())
	}
	if !reflect.DeepEqual(tgt.Command(), []string{"/bin/app", "--port", "8080"}) {
		t.Errorf("Command() = %v, want [/bin/app --port 8080]", tgt.Command())
	}
	if tgt.Type() != unikraft.ComponentTypeUnknown {
		t.Errorf("Type() = %v, want %v", tgt.Type(), unikraft.ComponentTypeUnknown)
	}
	if tgt.(*TargetConfig).IsUnpacked() {
		t.Errorf("IsUnpacked() = true, want false")
	}
	if _, err := tgt.KConfigTree(context.Background()); err == nil {
		t.Errorf("KConfigTree() expected error, got nil")
	}

	tgt.SetKernelPath("/build/custom-kernel")
	if tgt.Kernel() != "/build/custom-kernel" {
		t.Errorf("after SetKernelPath, Kernel() = %q, want %q", tgt.Kernel(), "/build/custom-kernel")
	}
}

func TestKernelNamesAndConfigFilename(t *testing.T) {
	tc := NewTargetFromOptions(
		WithName("hello"),
		WithPlatform(plat.NewPlatformFromOptions(plat.WithName("qemu"))),
		WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName("x86_64"))),
	).(*TargetConfig)

	if got := TargetPlatArchName(tc); got != "qemu/x86_64" {
		t.Errorf("TargetPlatArchName() = %q, want %q", got, "qemu/x86_64")
	}

	name, err := KernelName(*tc)
	if err != nil {
		t.Fatalf("KernelName() error = %v", err)
	}
	if name != "hello_qemu-x86_64" {
		t.Errorf("KernelName() = %q, want %q", name, "hello_qemu-x86_64")
	}

	dbgName, err := KernelDbgName(*tc)
	if err != nil {
		t.Fatalf("KernelDbgName() error = %v", err)
	}
	if dbgName != "hello_qemu-x86_64.dbg" {
		t.Errorf("KernelDbgName() = %q, want %q", dbgName, "hello_qemu-x86_64.dbg")
	}

	if got := tc.ConfigFilename(); got != ".config.hello_qemu-x86_64" {
		t.Errorf("ConfigFilename() without kernel = %q, want %q", got, ".config.hello_qemu-x86_64")
	}

	tc.SetKernelPath("/some/dir/custom_kernel")
	if got := tc.ConfigFilename(); got != ".config.custom_kernel" {
		t.Errorf("ConfigFilename() with kernel = %q, want %q", got, ".config.custom_kernel")
	}

	empty := TargetConfig{
		platform:     plat.NewPlatformFromOptions(plat.WithName("qemu")),
		architecture: arch.NewArchitectureFromOptions(arch.WithName("x86_64")),
	}
	if _, err := KernelName(empty); err == nil {
		t.Errorf("KernelName() with empty name expected error, got nil")
	}
	if _, err := KernelDbgName(empty); err == nil {
		t.Errorf("KernelDbgName() with empty name expected error, got nil")
	}
}

func TestTargetConfig_MarshalYAML(t *testing.T) {
	tc := NewTargetFromOptions(
		WithName("demo"),
		WithPlatform(plat.NewPlatformFromOptions(plat.WithName("qemu"))),
		WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName("arm64"))),
		WithKernel("build/demo"),
	).(*TargetConfig)

	raw, err := tc.MarshalYAML()
	if err != nil {
		t.Fatalf("MarshalYAML() error = %v", err)
	}

	m, ok := raw.(map[string]interface{})
	if !ok {
		t.Fatalf("MarshalYAML() returned %T, want map[string]interface{}", raw)
	}
	if m["name"] != "demo" || m["platform"] != "qemu" || m["architecture"] != "arm64" || m["output"] != "build/demo" {
		t.Errorf("unexpected YAML map: %+v", m)
	}
}
