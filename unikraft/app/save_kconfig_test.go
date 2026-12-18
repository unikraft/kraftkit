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

	"kraftkit.sh/kconfig"
)

func TestSaveTargetKConfigLongFormWithScalarUnikraft(t *testing.T) {
	tmpDir := t.TempDir()
	kraftfilePath := filepath.Join(tmpDir, "Kraftfile")
	initial := `spec: v0.6
name: test-app
unikraft: stable
targets:
  - name: my-target
    architecture: x86_64
    platform: qemu
  - name: other-target
    architecture: arm64
    platform: qemu
`
	if err := os.WriteFile(kraftfilePath, []byte(initial), 0o644); err != nil {
		t.Fatalf("failed to write Kraftfile: %v", err)
	}

	proj, err := NewProjectFromOptions(
		context.Background(),
		WithProjectWorkdir(tmpDir),
		WithProjectKraftfile(kraftfilePath),
	)
	if err != nil {
		t.Fatalf("NewProjectFromOptions: %v", err)
	}

	extra := kconfig.KeyValueMap{}
	extra.Set("CONFIG_LIBUKDEBUG", "y")

	if err := SaveTargetKConfig(proj, proj.Targets()[0], extra); err != nil {
		t.Fatalf("SaveTargetKConfig(set): %v", err)
	}

	updated, err := os.ReadFile(kraftfilePath)
	if err != nil {
		t.Fatalf("reading updated Kraftfile: %v", err)
	}
	content := string(updated)
	if !strings.Contains(content, "unikraft: stable") {
		t.Errorf("expected scalar 'unikraft: stable' to be preserved, got:\n%s", content)
	}
	if !strings.Contains(content, "CONFIG_LIBUKDEBUG=y") {
		t.Errorf("expected CONFIG_LIBUKDEBUG=y to be saved, got:\n%s", content)
	}
	if strings.Contains(content, "CONFIG_ARCH_") || strings.Contains(content, "CONFIG_PLAT_") {
		t.Errorf("unexpected generated arch/plat symbols written to Kraftfile:\n%s", content)
	}
	if strings.Contains(content, "output:") {
		t.Errorf("unexpected local output path written to Kraftfile:\n%s", content)
	}

	// Unsetting the same key updates it in-place to "n".
	unsetExtra := kconfig.KeyValueMap{}
	unsetExtra.Set("CONFIG_LIBUKDEBUG", "n")
	if err := SaveTargetKConfig(proj, proj.Targets()[0], unsetExtra); err != nil {
		t.Fatalf("SaveTargetKConfig(unset): %v", err)
	}

	updated, err = os.ReadFile(kraftfilePath)
	if err != nil {
		t.Fatalf("reading Kraftfile after unset: %v", err)
	}
	content = string(updated)
	if !strings.Contains(content, "CONFIG_LIBUKDEBUG=n") || strings.Contains(content, "CONFIG_LIBUKDEBUG=y") {
		t.Errorf("expected CONFIG_LIBUKDEBUG=n in-place replacement, got:\n%s", content)
	}
}

func TestSaveTargetKConfigShorthandTarget(t *testing.T) {
	tmpDir := t.TempDir()
	kraftfilePath := filepath.Join(tmpDir, "Kraftfile")
	initial := `spec: v0.6
name: test-app
unikraft: stable
targets:
  - qemu/x86_64
`
	if err := os.WriteFile(kraftfilePath, []byte(initial), 0o644); err != nil {
		t.Fatalf("failed to write Kraftfile: %v", err)
	}

	proj, err := NewProjectFromOptions(
		context.Background(),
		WithProjectWorkdir(tmpDir),
		WithProjectKraftfile(kraftfilePath),
	)
	if err != nil {
		t.Fatalf("NewProjectFromOptions: %v", err)
	}

	extra := kconfig.KeyValueMap{}
	extra.Set("CONFIG_LIBUKDEBUG", "y")

	if err := SaveTargetKConfig(proj, proj.Targets()[0], extra); err != nil {
		t.Fatalf("SaveTargetKConfig: %v", err)
	}

	updated, err := os.ReadFile(kraftfilePath)
	if err != nil {
		t.Fatalf("reading updated Kraftfile: %v", err)
	}
	content := string(updated)
	if strings.Contains(content, "- qemu/x86_64") {
		t.Errorf("expected shorthand target to be converted in-place rather than duplicated:\n%s", content)
	}
	if !strings.Contains(content, "CONFIG_LIBUKDEBUG=y") {
		t.Errorf("expected CONFIG_LIBUKDEBUG=y in Kraftfile:\n%s", content)
	}
	if strings.Contains(content, "CONFIG_ARCH_") || strings.Contains(content, "CONFIG_PLAT_") || strings.Contains(content, "output:") {
		t.Errorf("unexpected generated symbols or output path in Kraftfile:\n%s", content)
	}

	// Reload the saved Kraftfile to verify it remains a valid single-target project.
	reloaded, err := NewProjectFromOptions(
		context.Background(),
		WithProjectWorkdir(tmpDir),
		WithProjectKraftfile(kraftfilePath),
	)
	if err != nil {
		t.Fatalf("reloading saved Kraftfile: %v", err)
	}
	if len(reloaded.Targets()) != 1 {
		t.Fatalf("expected 1 target after reload, got %d", len(reloaded.Targets()))
	}
	if got, ok := reloaded.Targets()[0].KConfig().Get("CONFIG_LIBUKDEBUG"); !ok || got == nil || got.Value != "y" {
		t.Errorf("expected reloaded target to have CONFIG_LIBUKDEBUG=y, got %v (ok=%v)", got, ok)
	}
}

func TestSaveTargetKConfigPreservesMappingFormat(t *testing.T) {
	tmpDir := t.TempDir()
	kraftfilePath := filepath.Join(tmpDir, "Kraftfile")
	initial := `spec: v0.6
name: test-app
targets:
  - name: my-target
    architecture: x86_64
    platform: qemu
    kconfig:
      CONFIG_EXISTING: "y"
`
	if err := os.WriteFile(kraftfilePath, []byte(initial), 0o644); err != nil {
		t.Fatalf("failed to write Kraftfile: %v", err)
	}

	proj, err := NewProjectFromOptions(
		context.Background(),
		WithProjectWorkdir(tmpDir),
		WithProjectKraftfile(kraftfilePath),
	)
	if err != nil {
		t.Fatalf("NewProjectFromOptions: %v", err)
	}

	extra := kconfig.KeyValueMap{}
	extra.Set("CONFIG_EXISTING", "n")
	extra.Set("CONFIG_NEW", "y")

	if err := SaveTargetKConfig(proj, proj.Targets()[0], extra); err != nil {
		t.Fatalf("SaveTargetKConfig: %v", err)
	}

	updated, err := os.ReadFile(kraftfilePath)
	if err != nil {
		t.Fatalf("reading updated Kraftfile: %v", err)
	}
	content := string(updated)
	if !strings.Contains(content, "CONFIG_EXISTING: \"n\"") && !strings.Contains(content, "CONFIG_EXISTING: n") {
		t.Errorf("expected CONFIG_EXISTING updated to n in mapping format, got:\n%s", content)
	}
	if !strings.Contains(content, "CONFIG_NEW: \"y\"") && !strings.Contains(content, "CONFIG_NEW: y") {
		t.Errorf("expected CONFIG_NEW added as y in mapping format, got:\n%s", content)
	}
}
