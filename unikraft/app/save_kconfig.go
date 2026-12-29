// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package app

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"kraftkit.sh/kconfig"
	"kraftkit.sh/unikraft/target"
)

// SaveTargetKConfig writes only the given kconfig key-value pairs into the
// matched target's `kconfig` node in the project's existing Kraftfile.
//
// Unlike Application.Save (which re-marshals the full in-memory project and
// merges via yamlmerger), this preserves unrelated fields such as scalar
// `unikraft: stable`, avoids serializing generated CONFIG_ARCH_*/CONFIG_PLAT_*
// symbols or local output paths, and avoids duplicating shorthand targets.
func SaveTargetKConfig(project Application, tc target.Target, extra kconfig.KeyValueMap) error {
	if project == nil || project.Kraftfile() == nil || project.Kraftfile().path == "" {
		return fmt.Errorf("project has no Kraftfile path to save to")
	}
	if tc == nil || len(extra) == 0 {
		return nil
	}

	kraftfilePath := project.Kraftfile().path
	raw, err := os.ReadFile(kraftfilePath)
	if err != nil {
		return fmt.Errorf("reading Kraftfile: %w", err)
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("parsing Kraftfile YAML: %w", err)
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return fmt.Errorf("unexpected Kraftfile YAML root structure")
	}

	root := doc.Content[0]
	targetsNode := findMappingValue(root, "targets")
	if targetsNode == nil || targetsNode.Kind != yaml.SequenceNode {
		return fmt.Errorf("Kraftfile does not contain a targets sequence")
	}

	targetNode := findTargetNode(project, targetsNode, tc)
	if targetNode == nil {
		return fmt.Errorf("target %q not found in Kraftfile", tc.Name())
	}

	if targetNode.Kind == yaml.AliasNode || targetNode.Anchor != "" || findMappingValue(targetNode, "<<") != nil {
		return fmt.Errorf("cannot save kconfig for target %q: YAML anchors, aliases, and merge keys are not supported", tc.Name())
	}

	// If the matched target is in shorthand scalar form (e.g. "- qemu/x86_64"),
	// expand only this node in-place into a minimal mapping so it can carry kconfig.
	if targetNode.Kind == yaml.ScalarNode {
		*targetNode = yaml.Node{
			Kind:        yaml.MappingNode,
			Tag:         "!!map",
			HeadComment: targetNode.HeadComment,
			FootComment: targetNode.FootComment,
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Tag: "!!str", Value: "platform"},
				{Kind: yaml.ScalarNode, Tag: "!!str", Value: tc.Platform().Name(), LineComment: targetNode.LineComment},
				{Kind: yaml.ScalarNode, Tag: "!!str", Value: "architecture"},
				{Kind: yaml.ScalarNode, Tag: "!!str", Value: tc.Architecture().Name()},
			},
		}
	}

	keys := make([]string, 0, len(extra))
	for k := range extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	kconfigNode := findMappingValue(targetNode, "kconfig")
	if kconfigNode == nil {
		kconfigNode = &yaml.Node{
			Kind: yaml.SequenceNode,
			Tag:  "!!seq",
		}
		targetNode.Content = append(targetNode.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "kconfig"},
			kconfigNode,
		)
	} else if kconfigNode.Kind == yaml.AliasNode || kconfigNode.Anchor != "" {
		return fmt.Errorf("cannot save kconfig for target %q: YAML anchors and aliases on kconfig are not supported", tc.Name())
	} else if kconfigNode.Kind == yaml.ScalarNode && kconfigNode.Tag == "!!null" {
		*kconfigNode = yaml.Node{
			Kind:        yaml.SequenceNode,
			Tag:         "!!seq",
			HeadComment: kconfigNode.HeadComment,
			LineComment: kconfigNode.LineComment,
			FootComment: kconfigNode.FootComment,
		}
	}

	switch kconfigNode.Kind {
	case yaml.MappingNode:
		for _, k := range keys {
			val, ok := extra.Get(k)
			if !ok || val == nil {
				continue
			}
			setMappingScalar(kconfigNode, k, val.Value)
		}
	case yaml.SequenceNode:
		for _, k := range keys {
			val, ok := extra.Get(k)
			if !ok || val == nil {
				continue
			}
			setSequenceKConfig(kconfigNode, k, val.Value)
		}
	default:
		return fmt.Errorf("unsupported kconfig YAML node kind in target %q", tc.Name())
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		_ = enc.Close()
		return fmt.Errorf("encoding Kraftfile YAML: %w", err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("closing YAML encoder: %w", err)
	}

	if err := os.WriteFile(kraftfilePath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("writing Kraftfile: %w", err)
	}

	return nil
}

func findMappingValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func findTargetNode(project Application, targetsSeq *yaml.Node, tc target.Target) *yaml.Node {
	// project.Targets() preserves the exact order of the Kraftfile's targets
	// sequence, avoiding mismatches against aliases (kvm/fc), v0.7 plat/arch
	// keys, combined platform: plat/arch forms, or colliding target names.
	for i, t := range project.Targets() {
		if t == tc {
			if i < len(targetsSeq.Content) {
				return targetsSeq.Content[i]
			}
			return nil
		}
	}

	return nil
}

func setMappingScalar(m *yaml.Node, key, value string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1].Kind = yaml.ScalarNode
			m.Content[i+1].Tag = "!!str"
			m.Content[i+1].Value = value
			return
		}
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value},
	)
}

func setSequenceKConfig(seq *yaml.Node, key, value string) {
	prefix := key + "="
	entry := prefix + value
	for _, item := range seq.Content {
		if item.Kind == yaml.ScalarNode && strings.HasPrefix(item.Value, prefix) {
			item.Value = entry
			item.Tag = "!!str"
			return
		}
	}
	seq.Content = append(seq.Content, &yaml.Node{
		Kind:  yaml.ScalarNode,
		Tag:   "!!str",
		Value: entry,
	})
}
