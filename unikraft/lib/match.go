// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2022, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package lib

import (
	"strings"

	"kraftkit.sh/utils"
)

const (
	EvalCallAddLib           = "$(eval $(call addlib,"
	EvalCallAddLibSwitch     = "$(eval $(call addlib_s,"
	EvalCallAddPlatLib       = "$(eval $(call addplatlib,"
	EvalCallAddPlatLibSwitch = "$(eval $(call addplatlib_s,"
	EvalCallClone            = "$(eval $(call clone,"
	EvalCallFetch            = "$(eval $(call fetch,"
	EvalCallFetch2           = "$(eval $(call fetch2,"
	EvalCallFetchAs          = "$(eval $(call fetchas,"
	EvalCallFetchAs2         = "$(eval $(call fetchas2,"
	EvalCallPatch            = "$(eval $(call patch,"
	EvalCallUnarchive        = "$(eval $(call unarchive,"

	ASFLAGS     = "ASFLAGS"
	ASINCLUDES  = "ASINCLUDES"
	CFLAGS      = "CFLAGS"
	CINCLUDES   = "CINCLUDES"
	CXXFLAGS    = "CXXFLAGS"
	CXXINCLUDES = "CXXINCLUDES"
	OBJS        = "OBJS"
	OBJCFLAGS   = "OBJCFLAGS"
	SRCS        = "SRCS"
)

var matchAppendTypes = []string{
	ASFLAGS,
	ASINCLUDES,
	CFLAGS,
	CINCLUDES,
	CXXFLAGS,
	CXXINCLUDES,
	OBJS,
	OBJCFLAGS,
	SRCS,
}

// MatchAddition is a general-purpose mechanism for matching a standard Unikraft
// `Makefile.uk` file line which consists of an append for an additional file or
// flag to a composite.  A composite is usually a library, e.g. `LIBKVMPLAT`.
//
// This method is EXPERIMENTAL since the format of `Makefile.uk` files may
// include non-standard and Make-specific language traits (so use with caution
// as it is incomplete in its parsing mechanism).  The method is helpful in
// gaining a picture of the source files and flags which are used within a
// specific Unikraft library.
func MatchAddition(line string) (match bool, composite, flag, condition string, matches []string) {
	line = strings.TrimSpace(line)

	if !strings.Contains(line, "+=") {
		return
	}

	left, right, match := strings.Cut(line, "+=")
	if !match {
		return
	}

	_matches := strings.Split(right, " ")
	for _, m := range _matches {
		n := strings.TrimSpace(m)
		if n == "" || n == "\\" {
			continue
		}

		matches = append(matches, n)
	}

	left, condition, _ = strings.Cut(left, "-")
	condition = strings.TrimSpace(condition)
	left = strings.TrimSpace(left)

	parts := strings.Split(left, "_")
	if len(parts) == 1 {
		if utils.Contains(matchAppendTypes, left) {
			flag = left
			return
		}

		composite = left
		return
	}

	_flag := parts[len(parts)-1]
	if utils.Contains(matchAppendTypes, _flag) {
		flag = _flag
		composite = strings.TrimSpace(strings.Join(parts[0:len(parts)-1], "_"))
	} else {
		composite = left
	}

	return
}

// MatchRegistrationLine detects if the line represents a library registration.
//
// The MatchRegistrationLine method should be used on a line-by-line basis when
// parsing a standard Unikraft `Makefile.uk` file.  The input line is checked
// against a number of Make-based methods which are used to register the library
// with the Unikraft core build system.
//
// The method returns `match` as `true` if the line consists of a registration
// along with additional information indicate how the library is registered.
// For example, the library could be platform-specific and so `plat` will return
// a non-nil value consisting of the platform's canonoical name.  The library's
// name `libname` will always return with a value and `condition` will return
// non-nil if a KConfig boolean "switch" can be used to enable the detected
// library.
func MatchRegistrationLine(line string) (match bool, plat *string, libname string, condition *string) {
	// Discard any trailing comment
	line, _, _ = strings.Cut(line, "#")

	// If the `Makefile.uk` file is corrupt and the `$(eval $(call ` is not
	// closed, do not match
	line, closed := strings.CutSuffix(strings.TrimSpace(line), "))")
	if !closed {
		return false, nil, "", nil
	}

	// Match `$(eval $(call addlib,`
	if args, ok := strings.CutPrefix(line, EvalCallAddLib); ok {
		libname = args

		// Match `$(eval $(call addlib_s,`
	} else if args, ok := strings.CutPrefix(line, EvalCallAddLibSwitch); ok {
		split := strings.Split(args, ",")

		// If the `Makefile.uk` file is corrupt, do not match
		if len(split) != 2 {
			return false, nil, "", nil
		}

		libname = split[0]
		if condition = parseSwitch(split[1]); condition == nil {
			return false, nil, "", nil
		}

		// Match `$(eval $(call addplatlib,`
	} else if args, ok := strings.CutPrefix(line, EvalCallAddPlatLib); ok {
		split := strings.Split(args, ",")

		// If the `Makefile.uk` file is corrupt, do not match
		if len(split) != 2 {
			return false, nil, "", nil
		}

		plat = &split[0]
		libname = split[1]

		// Match `$(eval $(call addplatlib_s,`
	} else if args, ok := strings.CutPrefix(line, EvalCallAddPlatLibSwitch); ok {
		split := strings.Split(args, ",")

		// If the `Makefile.uk` file is corrupt, do not match
		if len(split) != 3 {
			return false, nil, "", nil
		}

		plat = &split[0]
		libname = split[1]
		if condition = parseSwitch(split[2]); condition == nil {
			return false, nil, "", nil
		}
	}

	// A registration without a library name is corrupt, do not match
	if libname == "" {
		return false, nil, "", nil
	}

	return true, plat, libname, condition
}

// parseSwitch returns the name of the variable referenced by a registration's
// switch, e.g. `CONFIG_LIBFOO` for `$(CONFIG_LIBFOO)` or `${CONFIG_LIBFOO}`, or
// nil if the switch is not a complete variable reference.
func parseSwitch(s string) *string {
	s = strings.TrimSpace(s)
	for _, delim := range [][2]string{{"$(", ")"}, {"${", "}"}} {
		name, opened := strings.CutPrefix(s, delim[0])
		name, closed := strings.CutSuffix(name, delim[1])
		if opened && closed && name != "" {
			return &name
		}
	}

	return nil
}
