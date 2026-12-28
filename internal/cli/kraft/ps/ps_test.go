// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package ps

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	machineapi "kraftkit.sh/api/machine/v1alpha1"
	"kraftkit.sh/cmdfactory"
	"kraftkit.sh/config"
	"kraftkit.sh/iostreams"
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
