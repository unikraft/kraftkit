// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package fetch

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"kraftkit.sh/unikraft/app"
)

func TestMergeTemplateWithoutPull(t *testing.T) {
	ctx := context.Background()
	project, err := app.NewProjectFromOptions(ctx,
		app.WithProjectWorkdir(t.TempDir()),
		app.WithProjectKraftfileFromBytes([]byte("spec: v0.6\nname: example\ntemplate: {name: tpl}\ntargets:\n- qemu/x86_64\n")),
	)
	if err != nil {
		t.Fatal(err)
	}

	opts := FetchOptions{project: project, NoPull: true}
	if err := opts.mergeTemplate(ctx, true); err == nil {
		t.Fatal("expected an error for a missing template with --no-pull")
	}

	dir := project.Template().Path()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "spec: v0.6\nname: tpl\nunikraft: stable\ntargets:\n- qemu/x86_64\n"
	if err := os.WriteFile(filepath.Join(dir, "Kraftfile"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := opts.mergeTemplate(ctx, true); err != nil {
		t.Fatal(err)
	}
	if opts.project.Name() != "example" || opts.project.Unikraft(ctx) == nil {
		t.Fatal("expected the application to inherit the template's core")
	}
}
