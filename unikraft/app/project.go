// SPDX-License-Identifier: Apache-2.0
//
// Copyright 2020 The Compose Specification Authors.
// Copyright 2022 Unikraft GmbH. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at:
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"kraftkit.sh/kconfig"
	"kraftkit.sh/log"
	"kraftkit.sh/schema"
	"kraftkit.sh/unikraft"
	"kraftkit.sh/unikraft/target"
)

// ErrNoKraftfile is thrown when a project is instantiated at a directory
// without a recognizable Kraftfile.
var ErrNoKraftfile = fmt.Errorf("no Kraftfile specified")

// DefaultFileNames defines the kraft file names for auto-discovery (in order
// of preference)
var DefaultFileNames = []string{
	"kraft.yaml",
	"kraft.yml",
	"Kraftfile.yml",
	"Kraftfile.yaml",
	"Kraftfile",
}

// IsWorkdirInitialized provides a quick check to determine if whether one of
// the supported project files (Kraftfiles) is present within a provided working
// directory.
func IsWorkdirInitialized(dir string) bool {
	return len(findFiles(DefaultFileNames, dir)) > 0
}

func outDirFromProject(iface map[string]interface{}, popts *ProjectOptions) (string, error) {
	if popts.outDir != "" {
		return filepath.Abs(popts.outDir)
	}

	outdir := unikraft.BuildDir
	if n, ok := iface["outdir"]; ok {
		outdirStr, ok := n.(string)
		if !ok {
			return "", fmt.Errorf("malformed Kraftfile: 'outdir' field must be a string, got %T", n)
		}
		if outdirStr != "" {
			outdir = outdirStr
		}
	}

	return popts.RelativePath(outdir), nil
}

func newLegacyProjectFromOptions(ctx context.Context, popts *ProjectOptions) (Application, error) {
	specVersion, err := parseKraftfileSpecVersion(popts.kraftfile.content)
	if err != nil {
		return nil, err
	}

	iface := popts.kraftfile.config
	if iface == nil {
		dict, err := parseConfig(popts.kraftfile.content, popts)
		if err != nil {
			return nil, err
		}

		iface = dict
		popts.kraftfile.config = dict
	}

	if !popts.skipValidation {
		if err := schema.Validate(ctx, iface); err != nil {
			return nil, err
		}
	}

	iface = groupXFieldsIntoExtensions(iface)
	popts.kraftfile.config = iface

	outdir, err := outDirFromProject(iface, popts)
	if err != nil {
		return nil, err
	}

	projectName, _ := popts.GetProjectName()
	if n, ok := iface["name"]; ok {
		nameStr, ok := n.(string)
		if !ok {
			return nil, fmt.Errorf("malformed Kraftfile: 'name' field must be a string, got %T", n)
		}
		projectName = nameStr
	}

	if !popts.skipNormalization {
		projectName = normalizeProjectName(projectName)
	}

	uk := &unikraft.Context{
		UK_NAME:   projectName,
		UK_BASE:   popts.workdir,
		BUILD_DIR: outdir,
	}

	if _, err := os.Stat(uk.BUILD_DIR); err != nil && os.IsNotExist(err) {
		if err := os.MkdirAll(uk.BUILD_DIR, 0o755); err != nil {
			return nil, fmt.Errorf("creating build directory: %w", err)
		}
	}

	ctx = unikraft.WithContext(ctx, uk)

	appl, err := NewApplicationFromInterface(ctx, iface, popts)
	if err != nil {
		return nil, err
	}

	app := appl.(*application)

	if app.unikraft != nil {
		popts.kconfig.OverrideBy(app.unikraft.KConfig())
	}

	for _, library := range app.libraries {
		popts.kconfig.OverrideBy(library.KConfig())
	}

	project, err := NewApplicationFromOptions(
		WithName(projectName),
		WithWorkingDir(popts.workdir),
		WithFilename(app.filename),
		WithOutDir(outdir),
		WithUnikraft(app.unikraft),
		WithRuntime(app.runtime),
		WithRootfs(app.rootfs),
		WithFsType(app.fsType),
		WithRoms(app.roms...),
		WithTemplate(app.template),
		WithCommand(app.command...),
		WithLabels(app.labels),
		WithLibraries(app.libraries),
		WithTargets(app.targets),
		WithConfiguration(popts.kconfig.Slice()...),
		WithExtensions(app.extensions),
		WithKraftfile(popts.kraftfile),
		WithVolumes(app.volumes...),
		WithEnv(app.env),
		WithLoaderKind(ProjectLoaderV06),
		WithSpecVersion(specVersion),
	)
	if err != nil {
		return nil, err
	}

	// Post-process each target by parsing any available .config file
	for _, targ := range project.Targets() {
		applyDotConfig(ctx, popts.workdir, project.KConfig(), targ)
	}

	if !popts.skipNormalization {
		err = normalize(project.(*application))
		if err != nil {
			return nil, err
		}
	}

	return project, nil
}

// applyDotConfig merges the .config left behind by a previous build into the
// target's KConfig.  Options set in the Kraftfile take precedence, so that
// editing them takes effect on the next build.
func applyDotConfig(ctx context.Context, workdir string, declared kconfig.KeyValueMap, targ target.Target) {
	kvmap, err := kconfig.NewKeyValueMapFromFile(filepath.Join(workdir, targ.ConfigFilename()))
	if err != nil {
		log.G(ctx).Tracef("skipping uninitialized target config file: %v", err)
		return
	}

	for key := range kvmap {
		if kv, ok := declared[key]; ok {
			kvmap[key] = kv
		}
		if kv, ok := targ.KConfig()[key]; ok {
			kvmap[key] = kv
		}
	}

	targ.KConfig().OverrideBy(kvmap)
}
