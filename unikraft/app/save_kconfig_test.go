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

func TestSaveTargetKConfigNormalizedAndCollidingTargets(t *testing.T) {
	cases := []struct {
		name      string
		kraftfile string
		targetIdx int
	}{
		{
			name: "plat-arch-keys",
			kraftfile: `spec: v0.6
name: app
targets:
  - plat: qemu
    arch: x86_64
`,
			targetIdx: 0,
		},
		{
			name: "kvm-alias-shorthand",
			kraftfile: `spec: v0.6
name: app
targets:
  - kvm/x86_64
`,
			targetIdx: 0,
		},
		{
			name: "combined-platform-form",
			kraftfile: `spec: v0.6
name: app
targets:
  - platform: qemu/x86_64
`,
			targetIdx: 0,
		},
		{
			name: "colliding-project-name",
			kraftfile: `spec: v0.6
name: app
targets:
  - qemu/x86_64
  - name: app
    platform: fc
    architecture: x86_64
`,
			targetIdx: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			kraftfilePath := filepath.Join(tmpDir, "Kraftfile")
			if err := os.WriteFile(kraftfilePath, []byte(tc.kraftfile), 0o644); err != nil {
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
			if err := SaveTargetKConfig(proj, proj.Targets()[tc.targetIdx], extra); err != nil {
				t.Fatalf("SaveTargetKConfig: %v", err)
			}

			reloaded, err := NewProjectFromOptions(
				context.Background(),
				WithProjectWorkdir(tmpDir),
				WithProjectKraftfile(kraftfilePath),
			)
			if err != nil {
				t.Fatalf("reloading Kraftfile: %v", err)
			}

			got, ok := reloaded.Targets()[tc.targetIdx].KConfig().Get("CONFIG_LIBUKDEBUG")
			if !ok || got == nil || got.Value != "y" {
				t.Fatalf("expected target %d to have CONFIG_LIBUKDEBUG=y, got %v (ok=%v)", tc.targetIdx, got, ok)
			}
			if tc.name == "colliding-project-name" {
				if other, ok := reloaded.Targets()[1].KConfig().Get("CONFIG_LIBUKDEBUG"); ok && other != nil {
					t.Fatalf("expected second target NOT to receive CONFIG_LIBUKDEBUG, got %v", other)
				}
			}
		})
	}
}

func TestSaveTargetKConfigEmptyNullKConfig(t *testing.T) {
	tmpDir := t.TempDir()
	kraftfilePath := filepath.Join(tmpDir, "Kraftfile")
	initial := `spec: v0.6
name: app
targets:
  - name: app
    platform: qemu
    architecture: x86_64
    kconfig:
      # CONFIG_FOO: y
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
		t.Fatalf("SaveTargetKConfig on null kconfig: %v", err)
	}

	updated, err := os.ReadFile(kraftfilePath)
	if err != nil {
		t.Fatalf("reading Kraftfile: %v", err)
	}
	if !strings.Contains(string(updated), "CONFIG_LIBUKDEBUG=y") {
		t.Fatalf("expected CONFIG_LIBUKDEBUG=y in saved Kraftfile:\n%s", string(updated))
	}
}

func TestSaveTargetKConfigPreservesShorthandComments(t *testing.T) {
	tmpDir := t.TempDir()
	kraftfilePath := filepath.Join(tmpDir, "Kraftfile")
	initial := `spec: v0.6
name: app
targets:
  # primary
  - qemu/x86_64 # main target
  - fc/x86_64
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
		t.Fatalf("reading Kraftfile: %v", err)
	}
	content := string(updated)
	if !strings.Contains(content, "# primary") {
		t.Errorf("expected head comment '# primary' to be preserved:\n%s", content)
	}
	if !strings.Contains(content, "platform: qemu # main target") {
		t.Errorf("expected line comment '# main target' on platform line:\n%s", content)
	}
}

func TestSaveTargetKConfigRejectsAnchorsAliasesAndMergeKeys(t *testing.T) {
	tmpDir := t.TempDir()
	kraftfilePath := filepath.Join(tmpDir, "Kraftfile")
	initial := `spec: v0.6
name: app
targets:
  - &base
    name: a
    platform: qemu
    architecture: x86_64
    kconfig:
      - CONFIG_A=y
  - <<: *base
    name: b
    platform: fc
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
	extra.Set("CONFIG_X", "y")

	if err := SaveTargetKConfig(proj, proj.Targets()[0], extra); err == nil {
		t.Errorf("expected error saving anchored target a, got nil")
	}
	if err := SaveTargetKConfig(proj, proj.Targets()[1], extra); err == nil {
		t.Errorf("expected error saving merged target b, got nil")
	}

	// File must remain completely unchanged on error.
	after, err := os.ReadFile(kraftfilePath)
	if err != nil {
		t.Fatalf("reading Kraftfile: %v", err)
	}
	if string(after) != initial {
		t.Errorf("Kraftfile was modified despite anchor/merge rejection:\n%s", string(after))
	}
}
