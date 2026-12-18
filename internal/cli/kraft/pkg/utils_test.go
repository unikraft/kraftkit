// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package pkg

import (
	"context"
	"maps"
	"slices"
	"testing"

	"kraftkit.sh/unikraft/app"
)

func newTestProject(t *testing.T, opts ...app.ApplicationOption) app.Application {
	t.Helper()

	project, err := app.NewApplicationFromOptions(opts...)
	if err != nil {
		t.Fatalf("could not create application: %v", err)
	}

	return project
}

func newV07Project(t *testing.T, kraftfile string) app.Application {
	t.Helper()

	project, err := app.NewProjectFromOptions(
		context.Background(),
		app.WithProjectWorkdir(t.TempDir()),
		app.WithProjectKraftfileFromBytes([]byte(kraftfile)),
	)
	if err != nil {
		t.Fatalf("could not load v0.7 project: %v", err)
	}

	return project
}

func TestAggregateEnvs(t *testing.T) {
	t.Setenv("HOST_PACKAGER", "from-host-packager")
	t.Setenv("HOST_CLI", "from-host-cli")
	t.Setenv("EXPLICIT_EMPTY", "should-not-leak")

	tests := []struct {
		name    string
		project func(t *testing.T) app.Application
		penvs   []string
		cliEnvs []string
		want    []string
	}{
		{
			name: "precedence packager < kraftfile < cli",
			project: func(t *testing.T) app.Application {
				return newTestProject(t, app.WithEnv(map[string]string{
					"SHARED_ALL": "from-kraftfile",
					"SHARED_PK":  "from-kraftfile",
					"ONLY_KRAFT": "kraftfile-val",
					"SHARED_KC":  "from-kraftfile",
				}))
			},
			penvs: []string{
				"ONLY_DOCKER=docker-val",
				"SHARED_ALL=from-docker",
				"SHARED_PK=from-docker",
				"SHARED_PC=from-docker",
			},
			cliEnvs: []string{
				"ONLY_CLI=cli-val",
				"SHARED_ALL=from-cli",
				"SHARED_PC=from-cli",
				"SHARED_KC=from-cli",
			},
			want: []string{
				"ONLY_CLI=cli-val",
				"ONLY_DOCKER=docker-val",
				"ONLY_KRAFT=kraftfile-val",
				"SHARED_ALL=from-cli",
				"SHARED_KC=from-cli",
				"SHARED_PC=from-cli",
				"SHARED_PK=from-kraftfile",
			},
		},
		{
			name: "v0.7 Kraftfile without env preserves packager env",
			project: func(t *testing.T) app.Application {
				return newV07Project(t, "spec: v0.7\nruntime: base:latest\n")
			},
			penvs: []string{
				"PATH=/usr/local/bin:/usr/bin",
				"APP_PORT=8080",
			},
			want: []string{
				"APP_PORT=8080",
				"PATH=/usr/local/bin:/usr/bin",
			},
		},
		{
			name: "v0.7 Kraftfile with env merges over packager env",
			project: func(t *testing.T) app.Application {
				return newV07Project(t, "spec: v0.7\nruntime: base:latest\nenv:\n  APP_PORT: \"9090\"\n  KRAFT_VAR: set\n")
			},
			penvs: []string{
				"PATH=/usr/bin",
				"APP_PORT=8080",
			},
			cliEnvs: []string{
				"CLI_VAR=override",
			},
			want: []string{
				"APP_PORT=9090",
				"CLI_VAR=override",
				"KRAFT_VAR=set",
				"PATH=/usr/bin",
			},
		},
		{
			name: "nil project preserves packager and cli env",
			penvs: []string{
				"DOCKER_ONLY=1",
				"OVERRIDE=docker",
			},
			cliEnvs: []string{
				"OVERRIDE=cli",
				"CLI_ONLY=2",
			},
			want: []string{
				"CLI_ONLY=2",
				"DOCKER_ONLY=1",
				"OVERRIDE=cli",
			},
		},
		{
			name: "project with nil env map preserves packager and cli env",
			project: func(t *testing.T) app.Application {
				return newTestProject(t)
			},
			penvs:   []string{"DOCKER_VAR=abc"},
			cliEnvs: []string{"CLI_VAR=def"},
			want: []string{
				"CLI_VAR=def",
				"DOCKER_VAR=abc",
			},
		},
		{
			name: "empty penvs keeps project and cli env",
			project: func(t *testing.T) app.Application {
				return newTestProject(t, app.WithEnv(map[string]string{
					"KRAFT_VAR": "from-kraftfile",
				}))
			},
			cliEnvs: []string{"CLI_VAR=from-cli"},
			want: []string{
				"CLI_VAR=from-cli",
				"KRAFT_VAR=from-kraftfile",
			},
		},
		{
			name: "values with equals, explicit empty, and host lookups",
			project: func(t *testing.T) app.Application {
				return newTestProject(t, app.WithEnv(map[string]string{
					"EXPLICIT_EMPTY": "from-kraftfile",
				}))
			},
			penvs: []string{
				"CONN=host=localhost;port=5432",
				"HOST_PACKAGER",
			},
			cliEnvs: []string{
				"FLAGS=a=b=c",
				"EXPLICIT_EMPTY=",
				"HOST_CLI",
			},
			want: []string{
				"CONN=host=localhost;port=5432",
				"EXPLICIT_EMPTY=",
				"FLAGS=a=b=c",
				"HOST_CLI=from-host-cli",
				"HOST_PACKAGER=from-host-packager",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var project app.Application
			if tt.project != nil {
				project = tt.project(t)
			}

			opts := &PkgOptions{
				Project: project,
				Env:     tt.cliEnvs,
			}

			got := opts.aggregateEnvs(tt.penvs)
			slices.Sort(got)

			if !slices.Equal(got, tt.want) {
				t.Fatalf("aggregateEnvs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAggregateEnvsDoesNotMutateProjectEnv(t *testing.T) {
	orig := map[string]string{
		"KEEP":     "kraftfile",
		"OVERRIDE": "kraftfile",
	}
	project := newTestProject(t, app.WithEnv(maps.Clone(orig)))

	opts := &PkgOptions{
		Project: project,
		Env:     []string{"OVERRIDE=cli", "ADDED_CLI=1"},
	}

	got := opts.aggregateEnvs([]string{"ADDED_DOCKER=2", "KEEP=docker"})
	slices.Sort(got)

	want := []string{
		"ADDED_CLI=1",
		"ADDED_DOCKER=2",
		"KEEP=kraftfile",
		"OVERRIDE=cli",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("aggregateEnvs() = %v, want %v", got, want)
	}

	if !maps.Equal(project.Env(), orig) {
		t.Fatalf("project.Env() was mutated: got %v, want %v", project.Env(), orig)
	}
}
