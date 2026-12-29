// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package app

import (
	"context"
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
			t.Error("template library musl was dropped")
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
