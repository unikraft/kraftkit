// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package list

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"kraftkit.sh/cmdfactory"
	"kraftkit.sh/config"
	"kraftkit.sh/internal/tableprinter"
	"kraftkit.sh/iostreams"
	"kraftkit.sh/pack"
	"kraftkit.sh/packmanager"
	"kraftkit.sh/unikraft"
)

// fakePackage implements the parts of pack.Package which are needed to list
// it.
type fakePackage struct {
	pack.Package
	format pack.PackageFormat
	name   string
	plat   string
	digest string
}

func (p fakePackage) Type() unikraft.ComponentType { return unikraft.ComponentTypeApp }
func (p fakePackage) Name() string                 { return p.name }
func (p fakePackage) Version() string              { return "latest" }
func (p fakePackage) String() string               { return p.name + " " + p.plat }
func (p fakePackage) Format() pack.PackageFormat   { return p.format }
func (p fakePackage) Columns() []tableprinter.Column {
	return []tableprinter.Column{{Name: "digest", Value: p.digest}, {Name: "plat", Value: p.plat}}
}

func (p fakePackage) CreatedAt(context.Context) (time.Time, error) { return time.Time{}, nil }
func (p fakePackage) UpdatedAt(context.Context) (time.Time, error) { return time.Time{}, nil }
func (p fakePackage) PulledAt(context.Context) (bool, time.Time, error) {
	return false, time.Time{}, nil
}

// fakeManager is a package manager with a fixed catalog.
type fakeManager struct {
	packmanager.PackageManager
	catalog []pack.Package
}

func (m fakeManager) Catalog(context.Context, ...packmanager.QueryOption) ([]pack.Package, error) {
	return slices.Clone(m.catalog), nil
}

// listPackages parses args as the flags of `kraft pkg list` and returns the
// format, name, platform and digest of the packages in the order in which they
// are printed.
func listPackages(t *testing.T, args []string, catalog []pack.Package) []string {
	t.Helper()

	opts := &ListOptions{}
	cmd, err := cmdfactory.New(opts, cobra.Command{Use: "list"})
	if err != nil {
		t.Fatalf("could not create command: %v", err)
	}
	// Use --all to not depend on the architecture and platform of the host.
	if err := cmd.ParseFlags(append([]string{"--all", "--output", "json"}, args...)); err != nil {
		t.Fatalf("could not parse flags %v: %v", args, err)
	}

	var out bytes.Buffer
	ios := iostreams.System()
	ios.Out = iostreams.NewNoTTYWriter(&out, 0)
	ios.SetStdoutTTY(false)

	cfg := &config.KraftKit{NoColor: true}
	cfg.Log.Type = "basic"

	ctx := iostreams.WithIOStreams(context.Background(), ios)
	ctx = config.WithConfigManager(ctx, &config.ConfigManager[config.KraftKit]{Config: cfg})
	ctx = packmanager.WithPackageManager(ctx, fakeManager{catalog: catalog})

	if err := opts.Run(ctx, nil); err != nil {
		t.Fatalf("Run returned unexpected error: %v", err)
	}

	// Each package format is printed as a separate JSON array.
	var printed []string
	for dec := json.NewDecoder(&out); ; {
		var rows []struct {
			Format string `json:"format"`
			Name   string `json:"name"`
			Plat   string `json:"plat"`
			Digest string `json:"digest"`
		}
		if err := dec.Decode(&rows); errors.Is(err, io.EOF) {
			return printed
		} else if err != nil {
			t.Fatalf("could not decode output: %v", err)
		}
		for _, row := range rows {
			printed = append(printed, strings.Join([]string{row.Format, row.Name, row.Plat, row.Digest}, " "))
		}
	}
}

func TestListLimit(t *testing.T) {
	// More packages than the limit of 50 which used to be documented as the
	// default, and not in the order in which they are listed.
	var catalog []pack.Package
	var all []string
	for _, format := range []string{"f0", "f1", "f2", "f3", "f4", "f5", "f6", "f7"} {
		for _, name := range []string{"nginx", "redis"} {
			for _, plat := range []string{"fc", "qemu"} {
				for _, digest := range []string{"1a", "2b"} {
					catalog = append(catalog, fakePackage{
						format: pack.PackageFormat(format),
						name:   name,
						plat:   plat,
						digest: digest,
					})
					all = append(all, strings.Join([]string{format, name, plat, digest}, " "))
				}
			}
		}
	}
	slices.Reverse(catalog)

	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{name: "not set", args: nil, want: all},
		{name: "within the first format", args: []string{"--limit", "3"}, want: all[:3]},
		{name: "short flag", args: []string{"-l", "3"}, want: all[:3]},
		{name: "across formats", args: []string{"--limit", "33"}, want: all[:33]},
		{name: "larger than the catalog", args: []string{"--limit", "100"}, want: all},
		{name: "zero", args: []string{"--limit", "0"}, want: all},
		{name: "no limit wins", args: []string{"--limit", "3", "--no-limit"}, want: all},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := listPackages(t, tc.args, catalog); !slices.Equal(got, tc.want) {
				t.Errorf("got %d packages %v, want %d packages %v", len(got), got, len(tc.want), tc.want)
			}
		})
	}
}
