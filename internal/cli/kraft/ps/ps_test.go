// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package ps

import (
	"bytes"
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	machineapi "kraftkit.sh/api/machine/v1alpha1"
	"kraftkit.sh/cmdfactory"
	"kraftkit.sh/config"
	"kraftkit.sh/iostreams"
	"kraftkit.sh/machine/qemu"
	"kraftkit.sh/store"
)

// printPsTable parses args as the flags of `kraft ps` and returns what is
// printed for items.
func printPsTable(t *testing.T, args []string, items []PsEntry) string {
	t.Helper()

	opts := &PsOptions{}
	cmd, err := cmdfactory.New(opts, cobra.Command{Use: "ps"})
	if err != nil {
		t.Fatalf("could not create command: %v", err)
	}
	if err := cmd.ParseFlags(args); err != nil {
		t.Fatalf("could not parse flags %v: %v", args, err)
	}

	var out bytes.Buffer
	ios := iostreams.System()
	ios.Out = iostreams.NewNoTTYWriter(&out, 0)
	ios.SetStdoutTTY(false)

	ctx := iostreams.WithIOStreams(context.Background(), ios)
	ctx = config.WithConfigManager(ctx, &config.ConfigManager[config.KraftKit]{
		Config: &config.KraftKit{NoColor: true},
	})

	if err := opts.PrintPsTable(ctx, items); err != nil {
		t.Fatalf("PrintPsTable returned unexpected error: %v", err)
	}

	return out.String()
}

func TestPrintPsTableQuiet(t *testing.T) {
	items := []PsEntry{
		{ID: "0f3c", Name: "nginx", State: machineapi.MachineStateRunning},
		{ID: "a91b", Name: "redis", State: machineapi.MachineStateExited},
	}

	for _, tc := range []struct {
		name  string
		args  []string
		items []PsEntry
		want  string
	}{
		{name: "long flag", args: []string{"--quiet"}, items: items, want: "0f3c\na91b\n"},
		{name: "short flag", args: []string{"-q"}, items: items, want: "0f3c\na91b\n"},
		{name: "wins over --long", args: []string{"-q", "--long"}, items: items, want: "0f3c\na91b\n"},
		{name: "wins over --output", args: []string{"-q", "-o", "json"}, items: items, want: "0f3c\na91b\n"},
		{name: "no machines", args: []string{"-q"}, items: nil, want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := printPsTable(t, tc.args, tc.items); got != tc.want {
				t.Errorf("got output %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("not set", func(t *testing.T) {
		got := printPsTable(t, nil, items)
		for _, want := range []string{"NAME", "nginx", "redis"} {
			if !strings.Contains(got, want) {
				t.Errorf("expected table to contain %q, got %q", want, got)
			}
		}
	})
}

func TestPsArchitecture(t *testing.T) {
	runtimeDir := t.TempDir()
	ctx := config.WithConfigManager(context.Background(), &config.ConfigManager[config.KraftKit]{
		Config: &config.KraftKit{RuntimeDir: runtimeDir, NoColor: true},
	})

	machines, err := store.NewEmbeddedStore[machineapi.MachineSpec, machineapi.MachineStatus](
		filepath.Join(runtimeDir, "machinev1alpha1"),
	)
	if err != nil {
		t.Fatalf("could not create machine store: %v", err)
	}

	for id, arch := range map[string]string{"0f3c": "x86_64", "a91b": "arm64", "c27d": "amd64"} {
		if err := machines.Create(ctx, id, nil, &machineapi.Machine{
			ObjectMeta: metav1.ObjectMeta{Name: id, UID: types.UID(id)},
			Spec: machineapi.MachineSpec{
				Architecture: arch,
				Platform:     "qemu",
				Resources:    corev1.ResourceRequirements{Requests: corev1.ResourceList{}},
			},
			Status: machineapi.MachineStatus{
				State:          machineapi.MachineStateExited,
				PlatformConfig: qemu.QemuConfig{},
			},
		}, 0); err != nil {
			t.Fatalf("could not store machine: %v", err)
		}
	}

	for _, tc := range []struct {
		name    string
		args    []string
		want    []string
		wantErr string
	}{
		{name: "not set", want: []string{"0f3c", "a91b", "c27d"}},
		{name: "x86_64", args: []string{"--arch", "x86_64"}, want: []string{"0f3c", "c27d"}},
		{name: "amd64", args: []string{"--arch", "amd64"}, want: []string{"0f3c", "c27d"}},
		{name: "arm64", args: []string{"-m", "arm64"}, want: []string{"a91b"}},
		{name: "no match", args: []string{"--arch", "riscv64"}, want: nil},
		{name: "unknown", args: []string{"--arch", "aarch64"}, wantErr: "unknown architecture: aarch64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			ios := iostreams.System()
			ios.Out = iostreams.NewNoTTYWriter(&out, 0)

			cmd := NewCmd()
			cmd.SilenceErrors = true
			cmd.SilenceUsage = true
			cmd.SetArgs(append([]string{"--all", "--quiet", "--plat", "qemu"}, tc.args...))

			err := cmd.ExecuteContext(iostreams.WithIOStreams(ctx, ios))
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("got error %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("command returned unexpected error: %v", err)
			}

			got := strings.Fields(out.String())
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Errorf("got machines %v, want %v", got, tc.want)
			}
		})
	}
}
