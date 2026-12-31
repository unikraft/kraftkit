// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

//go:build linux || darwin

package qemu

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	machinev1alpha1 "kraftkit.sh/api/machine/v1alpha1"
	volumev1alpha1 "kraftkit.sh/api/volume/v1alpha1"
	"kraftkit.sh/config"
)

// fakeQemu writes a stand-in QEMU binary which answers the version and
// accelerator probes and otherwise exits successfully, so that Create can be
// exercised without a real hypervisor.
func fakeQemu(t *testing.T) string {
	t.Helper()

	bin := filepath.Join(t.TempDir(), "qemu-system-x86_64")
	script := `#!/bin/sh
case "$*" in
*-version*)
	echo "QEMU emulator version 8.2.0"
	;;
*"-accel help"*)
	printf "Accelerators supported in QEMU binary:\ntcg\nkvm\n"
	;;
esac
exit 0
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	return bin
}

func TestCreateVolumeReadOnly(t *testing.T) {
	for _, tc := range []struct {
		name     string
		readOnly bool
	}{
		{name: "read-only", readOnly: true},
		{name: "read-write", readOnly: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := config.WithConfigManager(context.Background(), &config.ConfigManager[config.KraftKit]{
				Config: &config.KraftKit{
					RuntimeDir: t.TempDir(),
					Qemu:       fakeQemu(t),
				},
			})

			workdir := t.TempDir()
			kernel := filepath.Join(workdir, "kernel")
			if err := os.WriteFile(kernel, []byte("kernel"), 0o644); err != nil {
				t.Fatal(err)
			}

			machine := &machinev1alpha1.Machine{
				Spec: machinev1alpha1.MachineSpec{
					Architecture: "x86_64",
					Emulation:    true,
					Volumes: []volumev1alpha1.Volume{{
						Spec: volumev1alpha1.VolumeSpec{
							Driver:      "9pfs",
							Source:      workdir,
							Destination: "/data",
							ReadOnly:    tc.readOnly,
						},
					}},
				},
				Status: machinev1alpha1.MachineStatus{
					KernelPath: kernel,
				},
			}

			service, err := NewMachineV1alpha1Service(ctx)
			if err != nil {
				t.Fatal(err)
			}

			machine, err = service.Create(ctx, machine)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			qcfg, ok := machine.Status.PlatformConfig.(QemuConfig)
			if !ok {
				t.Fatalf("unexpected platform config type %T", machine.Status.PlatformConfig)
			}

			if len(qcfg.FsDevs) != 1 {
				t.Fatalf("expected 1 fsdev, got %d", len(qcfg.FsDevs))
			}

			fsdev := qcfg.FsDevs[0].String()
			if got := strings.Contains(fsdev, ",readonly=on"); got != tc.readOnly {
				t.Errorf("fsdev %q: readonly = %v, want %v", fsdev, got, tc.readOnly)
			}
		})
	}
}
