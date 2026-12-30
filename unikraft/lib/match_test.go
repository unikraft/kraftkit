// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2022, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package lib

import (
	"testing"
)

func TestMatchRegistrationLineMalformed(t *testing.T) {
	ptr := func(s string) *string { return &s }

	tests := []struct {
		name      string
		line      string
		match     bool
		plat      *string
		libname   string
		condition *string
	}{
		// Malformed lines must not match (and must not panic).
		{name: "addlib truncated", line: "$(eval $(call addlib,"},
		{name: "addlib without closing parens", line: "$(eval $(call addlib,libfoo"},
		{name: "addlib closed only in comment", line: "$(eval $(call addlib,libfoo # ))"},
		{name: "addlib empty name", line: "$(eval $(call addlib,))"},
		{name: "addlib_s truncated", line: "$(eval $(call addlib_s,libfoo,"},
		{name: "addlib_s non-variable condition", line: "$(eval $(call addlib_s,libfoo,y))"},
		{name: "addlib_s missing closing paren", line: "$(eval $(call addlib_s,libfoo,$(CONFIG_LIBFOO))"},
		{name: "addplatlib truncated", line: "$(eval $(call addplatlib,kvm,"},
		{name: "addplatlib_s truncated", line: "$(eval $(call addplatlib_s,kvm,libfoo,"},
		{name: "addplatlib_s non-variable condition", line: "$(eval $(call addplatlib_s,kvm,libfoo,y))"},

		// Trailing comments must not end up in the extracted values.
		{
			name:    "addlib trailing comment",
			line:    "$(eval $(call addlib,libfoo)) # comment",
			match:   true,
			libname: "libfoo",
		},
		{
			name:      "addlib_s trailing comment",
			line:      "$(eval $(call addlib_s,libfoo,$(CONFIG_LIBFOO))) # a, b (c))",
			match:     true,
			libname:   "libfoo",
			condition: ptr("CONFIG_LIBFOO"),
		},
		{
			name:    "addplatlib trailing comment",
			line:    "$(eval $(call addplatlib,kvm,libfoo)) # a, b (c))",
			match:   true,
			plat:    ptr("kvm"),
			libname: "libfoo",
		},
		{
			name:      "addplatlib_s trailing comment",
			line:      "$(eval $(call addplatlib_s,kvm,libfoo,$(CONFIG_LIBFOO))) # a, b (c))",
			match:     true,
			plat:      ptr("kvm"),
			libname:   "libfoo",
			condition: ptr("CONFIG_LIBFOO"),
		},

		// Well-formed lines keep matching.
		{
			name:    "addlib",
			line:    "$(eval $(call addlib,libfoo))",
			match:   true,
			libname: "libfoo",
		},
		{
			name:      "addplatlib_s",
			line:      "$(eval $(call addplatlib_s,kvm,libfoo,$(CONFIG_LIBFOO)))",
			match:     true,
			plat:      ptr("kvm"),
			libname:   "libfoo",
			condition: ptr("CONFIG_LIBFOO"),
		},
		{
			name:      "addlib_s curly brace condition",
			line:      "$(eval $(call addlib_s,libfoo,${CONFIG_LIBFOO}))",
			match:     true,
			libname:   "libfoo",
			condition: ptr("CONFIG_LIBFOO"),
		},
		{
			name:      "addplatlib_s curly brace condition",
			line:      "$(eval $(call addplatlib_s,kvm,libfoo,${CONFIG_LIBFOO}))",
			match:     true,
			plat:      ptr("kvm"),
			libname:   "libfoo",
			condition: ptr("CONFIG_LIBFOO"),
		},
	}

	equal := func(a, b *string) bool {
		if a == nil || b == nil {
			return a == b
		}
		return *a == *b
	}
	str := func(s *string) string {
		if s == nil {
			return "<nil>"
		}
		return *s
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, plat, libname, condition := MatchRegistrationLine(tt.line)
			if match != tt.match {
				t.Errorf("match = %v, want %v", match, tt.match)
			}
			if !equal(plat, tt.plat) {
				t.Errorf("plat = %q, want %q", str(plat), str(tt.plat))
			}
			if libname != tt.libname {
				t.Errorf("libname = %q, want %q", libname, tt.libname)
			}
			if !equal(condition, tt.condition) {
				t.Errorf("condition = %q, want %q", str(condition), str(tt.condition))
			}
		})
	}
}
