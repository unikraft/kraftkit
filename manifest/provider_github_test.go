// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package manifest

import (
	"context"
	"strings"
	"testing"

	gitplumbing "github.com/go-git/go-git/v5/plumbing"

	"kraftkit.sh/packmanager"
	"kraftkit.sh/unikraft"
)

func TestNewGitHubProviderURLParsing(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		name         string
		path         string
		expectRepo   string
		expectOwner  string
		expectBranch string
		expectErr    bool
	}{
		{
			name:         "schemeless url with git extension",
			path:         "github.com/unikraft/lib-nginx.git",
			expectOwner:  "unikraft",
			expectRepo:   "lib-nginx",
			expectBranch: "",
			expectErr:    false,
		},
		{
			name:         "schemeless url with branch suffix",
			path:         "github.com/unikraft/lib-nginx.git@staging",
			expectOwner:  "unikraft",
			expectRepo:   "lib-nginx",
			expectBranch: "staging",
			expectErr:    false,
		},
		{
			name:         "https url with git extension",
			path:         "https://github.com/unikraft/app-sqlite.git",
			expectOwner:  "unikraft",
			expectRepo:   "app-sqlite",
			expectBranch: "",
			expectErr:    false,
		},
		{
			name:         "git ssh scp format",
			path:         "git@github.com:unikraft/kraftkit.git",
			expectOwner:  "unikraft",
			expectRepo:   "kraftkit",
			expectBranch: "",
			expectErr:    false,
		},
		{
			name:         "git ssh scp format with branch",
			path:         "git@github.com:unikraft/kraftkit.git@staging",
			expectOwner:  "unikraft",
			expectRepo:   "kraftkit",
			expectBranch: "staging",
			expectErr:    false,
		},
		{
			name:         "ssh url with userinfo",
			path:         "ssh://git@github.com/unikraft/lib-nginx.git",
			expectOwner:  "unikraft",
			expectRepo:   "lib-nginx",
			expectBranch: "",
			expectErr:    false,
		},
		{
			name:         "ssh url with userinfo and branch",
			path:         "ssh://git@github.com/unikraft/lib-nginx.git@staging",
			expectOwner:  "unikraft",
			expectRepo:   "lib-nginx",
			expectBranch: "staging",
			expectErr:    false,
		},
		{
			name:         "https url with token userinfo",
			path:         "https://tok@github.com/unikraft/lib-nginx.git",
			expectOwner:  "unikraft",
			expectRepo:   "lib-nginx",
			expectBranch: "",
			expectErr:    false,
		},
		{
			name:         "schemeless url with slash in branch suffix",
			path:         "github.com/unikraft/lib-nginx.git@feature/foo",
			expectOwner:  "unikraft",
			expectRepo:   "lib-nginx",
			expectBranch: "feature/foo",
			expectErr:    false,
		},
		{
			name:         "https url with user and token userinfo",
			path:         "https://x-access-token:tok@github.com/unikraft/lib-nginx.git",
			expectOwner:  "unikraft",
			expectRepo:   "lib-nginx",
			expectBranch: "",
			expectErr:    false,
		},
		{
			name:      "non-github host",
			path:      "https://gitlab.com/unikraft/lib-nginx.git",
			expectErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := NewGitHubProvider(ctx, tc.path)
			if tc.expectErr {
				if err == nil {
					t.Fatalf("expected error for path %q, got nil", tc.path)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error for path %q: %v", tc.path, err)
			}

			ghp, ok := p.(GitHubProvider)
			if !ok {
				t.Fatalf("expected GitHubProvider instance, got %T", p)
			}

			if ghp.repo.RepoOwner() != tc.expectOwner {
				t.Errorf("expected owner %q, got %q", tc.expectOwner, ghp.repo.RepoOwner())
			}

			if ghp.repo.RepoName() != tc.expectRepo {
				t.Errorf("expected repo %q, got %q", tc.expectRepo, ghp.repo.RepoName())
			}

			if ghp.branch != tc.expectBranch {
				t.Errorf("expected branch %q, got %q", tc.expectBranch, ghp.branch)
			}
		})
	}
}

func TestGitProviderBranchChannelFiltering(t *testing.T) {
	gp := &GitProvider{
		repo:   "https://github.com/unikraft/lib-nginx.git",
		branch: "staging",
		mopts:  NewManifestOptions(),
		refs: []*gitplumbing.Reference{
			gitplumbing.NewHashReference(gitplumbing.NewBranchReferenceName("staging"), gitplumbing.ZeroHash),
			gitplumbing.NewHashReference(gitplumbing.NewBranchReferenceName("stable"), gitplumbing.ZeroHash),
		},
	}

	channels := gp.probeChannels()
	if len(channels) != 1 {
		t.Fatalf("expected 1 channel for branch filter %q, got %d (%+v)", gp.branch, len(channels), channels)
	}
	if channels[0].Name != "staging" {
		t.Errorf("expected channel name %q, got %q", "staging", channels[0].Name)
	}
	if !channels[0].Default {
		t.Errorf("expected explicitly filtered branch channel %q to be marked default", channels[0].Name)
	}
	if channels[0].Resource != "https://github.com/unikraft/lib-nginx.git" {
		t.Errorf("expected clean resource URL without @branch, got %q", channels[0].Resource)
	}

	m := &Manifest{
		Type:     unikraft.ComponentTypeLib,
		Name:     "nginx",
		Provider: gp,
		Origin:   gp.repo,
		Channels: channels,
	}
	if _, err := NewPackageFromManifest(m); err != nil {
		t.Fatalf("expected NewPackageFromManifest to succeed for filtered non-default branch, got: %v", err)
	}
}

func TestGitProviderSCPShorthandURLParsing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := NewGitProvider(ctx, "git@github.com:unikraft/lib-nginx.git")
	if err != nil && strings.Contains(err.Error(), "repository host 'ssh' not supported") {
		t.Fatalf("SCP-style git@ URL was not normalized to ssh://git@host/path: %v", err)
	}
}

func TestCatalogUnparseableGitHubSourceReturnsError(t *testing.T) {
	ctx := context.Background()
	mm := &ManifestManager{
		defaultChannelName: DefaultChannelName,
		cacheDir:           t.TempDir(),
	}

	src := "https://github.com/unikraft"
	pkgs, err := mm.Catalog(
		ctx,
		packmanager.WithName(src),
		packmanager.WithSource(src),
		packmanager.WithRemote(true),
	)
	if err == nil {
		t.Fatalf("expected error for unparseable GitHub source %q, got %d packages and nil error", src, len(pkgs))
	}
}

func TestCatalogGlobDoesNotMatchIndexOrigin(t *testing.T) {
	ctx := context.Background()
	origin := "https://manifests.kraftkit.sh/index.yaml"
	makeManifest := func(name string) *Manifest {
		return &Manifest{
			Type:   unikraft.ComponentTypeLib,
			Name:   name,
			Origin: origin,
			Channels: []ManifestChannel{
				{Name: "stable", Default: true, Resource: "https://example.com/" + name + ".tar.gz"},
			},
		}
	}

	mm := &ManifestManager{
		defaultChannelName: DefaultChannelName,
		cacheDir:           t.TempDir(),
		indexCache: &ManifestIndex{
			Origin: origin,
			Manifests: []*Manifest{
				makeManifest("axtls"),
				makeManifest("libyaml"),
				makeManifest("musl"),
				makeManifest("nginx"),
			},
		},
	}

	pkgs, err := mm.Catalog(
		ctx,
		packmanager.WithName("*yaml*"),
		packmanager.WithRemote(true),
	)
	if err != nil {
		t.Fatalf("unexpected Catalog error: %v", err)
	}
	if len(pkgs) != 1 || pkgs[0].Name() != "libyaml" {
		names := make([]string, 0, len(pkgs))
		for _, p := range pkgs {
			names = append(names, p.Name())
		}
		t.Fatalf("expected only [libyaml] for glob *yaml*, got %v", names)
	}
}

func TestCatalogBranchSourceReturnsSinglePackage(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}

	ctx := context.Background()
	mm := &ManifestManager{
		defaultChannelName: DefaultChannelName,
		cacheDir:           t.TempDir(),
	}

	for _, src := range []string{
		"github.com/unikraft/lib-nginx.git@stable",
		"github.com/unikraft/lib-nginx.git@staging",
	} {
		t.Run(src, func(t *testing.T) {
			pkgs, err := mm.Catalog(
				ctx,
				packmanager.WithName(src),
				packmanager.WithSource(src),
				packmanager.WithRemote(true),
			)
			if err != nil {
				t.Fatalf("unexpected Catalog error for %q: %v", src, err)
			}
			if len(pkgs) != 1 {
				t.Fatalf("expected 1 package for %q, got %d", src, len(pkgs))
			}
		})
	}
}
