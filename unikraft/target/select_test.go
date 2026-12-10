// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package target

import (
	"slices"
	"testing"

	"kraftkit.sh/unikraft/arch"
	"kraftkit.sh/unikraft/plat"
)

func TestFilter(t *testing.T) {
	newTarget := func(name, p, a string) Target {
		return NewTargetFromOptions(
			WithName(name),
			WithPlatform(plat.NewPlatformFromOptions(plat.WithName(p))),
			WithArchitecture(arch.NewArchitectureFromOptions(arch.WithName(a))),
		)
	}

	targets := []Target{
		newTarget("one", "qemu", "x86_64"),
		newTarget("two", "qemu", "arm64"),
		newTarget("three", "fc", "x86_64"),
	}

	tests := []struct {
		name             string
		arch, plat, targ string
		want             []string
	}{
		{name: "no filters", want: []string{"one", "two", "three"}},
		{name: "arch", arch: "x86_64", want: []string{"one", "three"}},
		{name: "plat", plat: "qemu", want: []string{"one", "two"}},
		{name: "plat and arch", plat: "qemu", arch: "x86_64", want: []string{"one"}},
		{name: "target name", targ: "two", want: []string{"two"}},
		{name: "target plat/arch", targ: "fc/x86_64", want: []string{"three"}},
		{name: "target name and arch", targ: "one", arch: "x86_64", want: []string{"one"}},
		{name: "target name and plat", targ: "one", plat: "qemu", want: []string{"one"}},
		{name: "target plat/arch and plat", targ: "qemu/x86_64", plat: "qemu", want: []string{"one"}},
		{name: "target name, plat and arch", targ: "two", plat: "qemu", arch: "arm64", want: []string{"two"}},
		{name: "conflicting arch", targ: "two", arch: "x86_64"},
		{name: "conflicting plat", targ: "fc/x86_64", plat: "qemu"},
		{name: "unknown target", targ: "four"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, target := range Filter(targets, tt.arch, tt.plat, tt.targ) {
				got = append(got, target.Name())
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("Filter(%q, %q, %q) = %v, want %v", tt.arch, tt.plat, tt.targ, got, tt.want)
			}
		})
	}
}
