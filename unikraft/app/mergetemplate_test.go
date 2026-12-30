// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const mergeTemplateKraftfile = "spec: v0.6\nname: a\nunikraft: stable\ntargets:\n- qemu/x86_64\n"

func loadMergeTemplateKraftfile(t *testing.T, content string) Application {
	t.Helper()

	p, err := NewProjectFromOptions(context.Background(),
		WithProjectWorkdir(t.TempDir()),
		WithProjectKraftfileFromBytes([]byte(content)),
		WithProjectNormalization(false))
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func TestApplicationMergeTemplate(t *testing.T) {
	t.Run("template libraries are merged into the application", func(t *testing.T) {
		a := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile)
		tmpl := loadMergeTemplateKraftfile(t,
			mergeTemplateKraftfile+"libraries:\n  musl: stable\n")

		merged, err := a.MergeTemplate(context.Background(), tmpl)
		if err != nil {
			t.Fatal(err)
		}

		libs, err := merged.Libraries(context.Background())
		if err != nil {
			t.Fatal(err)
		}

		if libs["musl"] == nil {
			t.Fatal("template library musl was dropped")
		}
		want := filepath.Join(a.WorkingDir(), ".unikraft", "libs", "musl")
		if got := libs["musl"].Path(); got != want {
			t.Errorf("musl path = %q, want %q", got, want)
		}
		if tmpl.(*application).libraries["musl"].Path() == want {
			t.Error("merge changed the template's library path")
		}
	})

	t.Run("application library takes precedence", func(t *testing.T) {
		a := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile+`libraries:
  musl:
    version: 0.16.0
    kconfig:
      CONFIG_LIBMUSL_X: "y"
`)
		tmpl := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile+"libraries:\n  musl: stable\n")
		merged, err := a.MergeTemplate(context.Background(), tmpl)
		if err != nil {
			t.Fatal(err)
		}
		if got := merged.(*application).libraries["musl"]; got == nil || got.Version() != "0.16.0" {
			t.Errorf("application library was replaced: %v", got)
		}
		if value := merged.KConfig()["CONFIG_LIBMUSL_X"]; value == nil || value.Value != "y" {
			t.Error("application library configuration was lost")
		}
	})

	t.Run("core libraries stay internal", func(t *testing.T) {
		ctx := context.Background()
		a := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile)
		tmpl := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile)
		core := tmpl.Unikraft(ctx).Path()
		dir := filepath.Join(core, "lib", "ubsan")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(core, "plat"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "Makefile.uk"), []byte("$(eval $(call addlib,libubsan))\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		libs, err := tmpl.Libraries(ctx)
		if err != nil || libs["ubsan"] == nil {
			t.Fatalf("expected core library ubsan, got %v, %v", libs, err)
		}
		merged, err := a.MergeTemplate(ctx, tmpl)
		if err != nil {
			t.Fatal(err)
		}
		if merged.(*application).libraries["ubsan"] != nil || merged.KConfig()["CONFIG_LIBUBSAN"] != nil {
			t.Error("internal library ubsan was enabled")
		}
	})

	t.Run("template library errors are returned", func(t *testing.T) {
		ctx := context.Background()
		a := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile)
		tmpl := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile)
		if err := os.MkdirAll(filepath.Join(tmpl.Unikraft(ctx).Path(), "lib", "stray"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := a.MergeTemplate(ctx, tmpl); err == nil || !strings.Contains(err.Error(), "without Makefile.uk") {
			t.Fatalf("expected missing Makefile.uk error, got %v", err)
		}
	})

	t.Run("relative source stays in the template directory", func(t *testing.T) {
		ctx := context.Background()
		dir := t.TempDir()
		want := filepath.Join(dir, "libs", "foo")
		if err := os.MkdirAll(want, 0o755); err != nil {
			t.Fatal(err)
		}
		tmpl, err := NewProjectFromOptions(ctx, WithProjectWorkdir(dir),
			WithProjectKraftfileFromBytes([]byte(mergeTemplateKraftfile+"libraries:\n  foo: {source: ./libs/foo}\n")))
		if err != nil {
			t.Fatal(err)
		}
		a := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile)
		merged, err := a.MergeTemplate(ctx, tmpl)
		if err != nil {
			t.Fatal(err)
		}
		if got := merged.(*application).libraries["foo"]; got == nil || got.Source() != want || got.Path() != want {
			t.Errorf("expected local library at %q, got %#v", want, got)
		}
	})

	t.Run("build without a core returns an error", func(t *testing.T) {
		ctx := context.Background()
		const noCore = "spec: v0.6\nname: a\ntargets:\n- qemu/x86_64\n"
		a := loadMergeTemplateKraftfile(t, noCore)
		merged, err := a.MergeTemplate(ctx, loadMergeTemplateKraftfile(t, noCore))
		if err != nil {
			t.Fatal(err)
		}
		if err := merged.Build(ctx, merged.Targets()[0]); err == nil || err.Error() != "application has no unikraft configuration" {
			t.Errorf("unexpected build error: %v", err)
		}
	})

	t.Run("template extensions do not panic", func(t *testing.T) {
		a := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile)
		tmpl := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile+"x-foo: bar\n")

		merged, err := a.MergeTemplate(context.Background(), tmpl)
		if err != nil {
			t.Fatal(err)
		}

		if merged.Extensions()["x-foo"] != "bar" {
			t.Errorf("template extension x-foo was dropped: %v", merged.Extensions())
		}
	})

	t.Run("template without a unikraft section does not panic", func(t *testing.T) {
		a := loadMergeTemplateKraftfile(t, mergeTemplateKraftfile)
		tmpl := loadMergeTemplateKraftfile(t,
			"spec: v0.6\nname: a\ntargets:\n- qemu/x86_64\n")

		if _, err := a.MergeTemplate(context.Background(), tmpl); err != nil {
			t.Fatal(err)
		}
	})
}
