// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package target

import (
	"testing"

	"kraftkit.sh/unikraft/arch"
	"kraftkit.sh/unikraft/plat"
)

func makeTestTarget(name, platName, archName string) Target {
	return NewTargetFromOptions(
		WithName(name),
		WithPlatform(plat.NewPlatformFromOptions(plat.WithName(platName))),
		WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName(archName))),
	)
}

func TestSelect(t *testing.T) {
	t.Run("empty slice returns error", func(t *testing.T) {
		got, err := Select(nil)
		if err == nil {
			t.Fatalf("expected error for empty targets, got target %v", got)
		}
	})

	t.Run("single target returns without prompting", func(t *testing.T) {
		only := makeTestTarget("app", "qemu", "x86_64")
		got, err := Select([]Target{only})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != only {
			t.Fatalf("got %v, want %v", got, only)
		}
	})
}

func TestFilter(t *testing.T) {
	targets := []Target{
		makeTestTarget("app-qemu-x86", "qemu", "x86_64"),
		makeTestTarget("app-qemu-arm", "qemu", "arm64"),
		makeTestTarget("app-fc-x86", "fc", "x86_64"),
		makeTestTarget("shared", "qemu", "x86_64"),
		makeTestTarget("shared", "fc", "arm64"),
	}

	tests := []struct {
		name      string
		arch      string
		plat      string
		targ      string
		wantNames []string
	}{
		{
			name:      "no filters returns all",
			wantNames: []string{"app-qemu-x86", "app-qemu-arm", "app-fc-x86", "shared", "shared"},
		},
		{
			name:      "target name only",
			targ:      "app-fc-x86",
			wantNames: []string{"app-fc-x86"},
		},
		{
			name:      "target plat/arch shorthand",
			targ:      "qemu/arm64",
			wantNames: []string{"app-qemu-arm"},
		},
		{
			name:      "invalid shorthand with extra slash returns none",
			targ:      "qemu/arm64/extra",
			wantNames: nil,
		},
		{
			name:      "arch only",
			arch:      "arm64",
			wantNames: []string{"app-qemu-arm", "shared"},
		},
		{
			name:      "plat only",
			plat:      "fc",
			wantNames: []string{"app-fc-x86", "shared"},
		},
		{
			name:      "arch and plat",
			arch:      "x86_64",
			plat:      "fc",
			wantNames: []string{"app-fc-x86"},
		},
		{
			name:      "arch and target name",
			arch:      "arm64",
			targ:      "shared",
			wantNames: []string{"shared"},
		},
		{
			name:      "plat and target name",
			plat:      "qemu",
			targ:      "shared",
			wantNames: []string{"shared"},
		},
		{
			name:      "all three match",
			arch:      "x86_64",
			plat:      "qemu",
			targ:      "shared",
			wantNames: []string{"shared"},
		},
		{
			name:      "plat/arch shorthand and plat",
			targ:      "qemu/arm64",
			plat:      "qemu",
			wantNames: []string{"app-qemu-arm"},
		},
		{
			name:      "conflicting plat/arch shorthand and plat returns empty",
			targ:      "fc/x86_64",
			plat:      "qemu",
			wantNames: nil,
		},
		{
			name:      "conflicting arch and target name returns empty",
			arch:      "x86_64",
			targ:      "app-qemu-arm",
			wantNames: nil,
		},
		{
			name:      "no match returns empty",
			arch:      "riscv64",
			plat:      "qemu",
			targ:      "shared",
			wantNames: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Filter(targets, tc.arch, tc.plat, tc.targ)
			if len(got) != len(tc.wantNames) {
				t.Fatalf("Filter(%q, %q, %q) returned %d targets, want %d", tc.arch, tc.plat, tc.targ, len(got), len(tc.wantNames))
			}
			for i, want := range tc.wantNames {
				if got[i].Name() != want {
					t.Errorf("got[%d].Name() = %q, want %q", i, got[i].Name(), want)
				}
			}
		})
	}
}
