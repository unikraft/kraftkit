// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package run

import (
	"context"
	"testing"

	"github.com/spf13/cobra"

	mplatform "kraftkit.sh/machine/platform"
	"kraftkit.sh/packmanager"
)

func TestRunOptionsStartOptions(t *testing.T) {
	opts := RunOptions{
		Detach:     true,
		Remove:     true,
		Prefix:     "app",
		PrefixName: true,
		platform:   mplatform.Platform("qemu"),
	}

	startOpts := opts.startOptions()

	if !startOpts.Detach {
		t.Error("startOptions() did not carry Detach")
	}
	if startOpts.Platform != "qemu" {
		t.Errorf("startOptions().Platform = %q, want %q", startOpts.Platform, "qemu")
	}
	if !startOpts.Remove {
		t.Error("startOptions() did not carry Remove")
	}
	if startOpts.Prefix != "app" {
		t.Errorf("startOptions().Prefix = %q, want %q", startOpts.Prefix, "app")
	}
	if !startOpts.PrefixName {
		t.Error("startOptions() did not carry PrefixName")
	}
}

func TestTargetFilters(t *testing.T) {
	tests := []struct {
		arch, plat         string
		wantArch, wantPlat string
	}{
		{},
		{arch: "auto", plat: "auto"},
		{arch: "x86_64", plat: "qemu", wantArch: "x86_64", wantPlat: "qemu"},
		{plat: "kvm", wantPlat: "qemu"},
		{plat: "firecracker", wantPlat: "fc"},
		{plat: "hl", wantPlat: "hyperlight"},
	}

	for _, tt := range tests {
		opts := &RunOptions{Architecture: tt.arch, Platform: tt.plat}

		arch, plat := opts.targetFilters()
		if arch != tt.wantArch || plat != tt.wantPlat {
			t.Errorf("targetFilters() with arch=%q plat=%q = (%q, %q), want (%q, %q)",
				tt.arch, tt.plat, arch, plat, tt.wantArch, tt.wantPlat)
		}
	}
}

func TestPreResolvesPlatformAlias(t *testing.T) {
	origUmbrella := packmanager.UmbrellaInstance
	packmanager.UmbrellaInstance = &packmanager.UmbrellaManager{}
	t.Cleanup(func() { packmanager.UmbrellaInstance = origUmbrella })

	tests := map[string]string{
		"":            "",
		"auto":        "auto",
		"qemu":        "qemu",
		"kvm":         "qemu",
		"fc":          "fc",
		"firecracker": "fc",
		"hl":          "hyperlight",
	}

	for flag, want := range tests {
		cmd := &cobra.Command{}
		cmd.SetContext(context.Background())
		cmd.Flags().String("plat", flag, "")
		cmd.Flags().String("rootfs-type", "", "")

		opts := &RunOptions{RunAs: "kernel"}
		if err := opts.Pre(cmd, nil); err != nil {
			t.Fatalf("Pre() with --plat=%q: %v", flag, err)
		}

		if opts.Platform != want {
			t.Errorf("Pre() with --plat=%q set Platform = %q, want %q", flag, opts.Platform, want)
		}
	}
}
