// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package kconfig

import (
	"os"
	"path/filepath"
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

func TestParseDataHelp(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
		want map[string]option
	}{
		{
			name: "followed by config",
			data: `
config A
	bool "a"
	help
	  Help of A.

config B
	int "b"
`,
			want: map[string]option{
				"A": {TypeBool, "a", "Help of A."},
				"B": {TypeInt, "b", ""},
			},
		},
		{
			name: "followed by config without empty line",
			data: `
config A
	bool "a"
	help
	  Help of A.
config B
	int "b"
`,
			want: map[string]option{
				"A": {TypeBool, "a", "Help of A."},
				"B": {TypeInt, "b", ""},
			},
		},
		{
			name: "followed by option indented further",
			data: `
config A
  bool "a"
  help
    Help of A.
config B
	int "b"
`,
			want: map[string]option{
				"A": {TypeBool, "a", "Help of A."},
				"B": {TypeInt, "b", ""},
			},
		},
		{
			name: "followed by property",
			data: `
config A
	help
	  Help of A.
	bool "a"
`,
			want: map[string]option{
				"A": {TypeBool, "a", "Help of A."},
			},
		},
		{
			name: "followed by end of block",
			data: `
if X
config A
	bool "a"
	---help---
	  Help of A.
endif
config B
	int "b"
`,
			want: map[string]option{
				"A": {TypeBool, "a", "Help of A."},
				"B": {TypeInt, "b", ""},
			},
		},
		{
			name: "multiple lines which look like options",
			data: `
config A
	bool "a"
	help

	  Help of A.

	    config C
	  # not a comment
	  bool "c"

config B
	int "b"
`,
			want: map[string]option{
				"A": {TypeBool, "a", `Help of A. config C # not a comment bool "c"`},
				"B": {TypeInt, "b", ""},
			},
		},
		{
			name: "tabs and spaces",
			data: "config A\n\tbool \"a\"\n\thelp\n\t  Help\n          of A.\nconfig B\n\tint \"b\"\n",
			want: map[string]option{
				"A": {TypeBool, "a", "Help of A."},
				"B": {TypeInt, "b", ""},
			},
		},
		{
			name: "empty",
			data: `
config A
	bool "a"
	help

config B
	int "b"
`,
			want: map[string]option{
				"A": {TypeBool, "a", ""},
				"B": {TypeInt, "b", ""},
			},
		},
		{
			name: "ending with backslash",
			data: `
config A
	bool "a"
	help
	  Help of A. \
config \
	B
	int "b"
`,
			want: map[string]option{
				"A": {TypeBool, "a", `Help of A. \`},
				"B": {TypeInt, "b", ""},
			},
		},
		{
			name: "followed by continued lines",
			data: `
config A
	bool "a"
	help
	  Help of A.
\
	config B
\

	int "b" \
`,
			want: map[string]option{
				"A": {TypeBool, "a", "Help of A."},
				"B": {TypeInt, "b", ""},
			},
		},
		{
			name: "at end of file",
			data: `
config A
	bool "a"
	help
	  Help of A.`,
			want: map[string]option{
				"A": {TypeBool, "a", "Help of A."},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, err := ParseData([]byte("mainmenu \"test\"\n"+tc.data), "Config.uk")
			if err != nil {
				t.Fatalf("ParseData returned unexpected error: %v", err)
			}
			if got := options(file); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestParseHelpInInclude checks that a help text at the end of an included file
// does not continue in the including file, whose lines can be indented further.
func TestParseHelpInInclude(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{
		"Config.uk": "mainmenu \"test\"\nif X\n\t\tsource \"lib.uk\"\n\t\tconfig B\n\t\t\tint \"b\"\nendif\n",
		"lib.uk":    "config A\n\tbool \"a\"\n\thelp\n\t  Help of A.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	file, err := Parse(filepath.Join(dir, "Config.uk"))
	if err != nil {
		t.Fatalf("Parse returned unexpected error: %v", err)
	}

	want := map[string]option{
		"A": {TypeBool, "a", "Help of A."},
		"B": {TypeInt, "b", ""},
	}
	if got := options(file); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
