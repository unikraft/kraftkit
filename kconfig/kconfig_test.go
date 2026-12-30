// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package kconfig

import (
	"reflect"
	"testing"
)

// option is the part of a parsed config entry which the tests compare.
type option struct {
	typ    ConfigType
	prompt string
	help   string
}

func options(file *KConfigFile) map[string]option {
	got := map[string]option{}
	for name, menu := range file.Configs {
		got[name] = option{menu.Type, menu.Prompt.Text, menu.Help}
	}
	return got
}

func TestParseDataWindowsLineEndings(t *testing.T) {
	file, err := ParseData([]byte("mainmenu \"test\"\r\n\r\nconfig A\r\n\tbool \\\r\n\t\t\"a\"\r\n"), "Config.uk")
	if err != nil {
		t.Fatalf("ParseData returned unexpected error: %v", err)
	}

	want := map[string]option{"A": {TypeBool, "a", ""}}
	if got := options(file); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
