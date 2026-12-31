// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2022, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package target

import (
	"fmt"
	"sort"

	"github.com/erikgeiser/promptkit/selection"
	"kraftkit.sh/tui"
)

// Select is a utility method used in a CLI context to prompt the user
// for a specific application's
func Select(targets []Target) (Target, error) {
	if len(targets) == 0 {
		return nil, fmt.Errorf("no targets to select from")
	}

	if len(targets) == 1 {
		return targets[0], nil
	}

	names := make([]string, 0, len(targets))
	for _, t := range targets {
		names = append(names, fmt.Sprintf(
			"%s (%s)",
			t.Name(),
			TargetPlatArchName(t),
		))
	}

	sort.Strings(names)

	sp := selection.New(tui.TextWhiteBgBlue("[?]")+" select target:", names)
	sp.Filter = nil

	result, err := sp.RunPrompt()
	if err != nil {
		return nil, err
	}

	for _, t := range targets {
		if fmt.Sprintf("%s (%s)", t.Name(), TargetPlatArchName(t)) == result {
			return t, nil
		}
	}

	return nil, fmt.Errorf("could not select target")
}

// Filter returns a subset of `targets` based in input strings `arch`,
// `plat` and/or `targ`.  An empty string matches every target and a target must
// match all of the non-empty strings.  `targ` is either the name of the target
// or its `plat/arch` pair.
func Filter(targets []Target, arch, plat, targ string) []Target {
	var selected []Target

	for _, t := range targets {
		if arch != "" && t.Architecture().Name() != arch {
			continue
		}

		if plat != "" && t.Platform().Name() != plat {
			continue
		}

		if targ != "" && t.Name() != targ && t.Platform().Name()+"/"+t.Architecture().Name() != targ {
			continue
		}

		selected = append(selected, t)
	}

	return selected
}
