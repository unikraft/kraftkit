// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package kconfig

import (
	"strings"
	"testing"
)

func TestNewKeyValueMapFromSlice(t *testing.T) {
	tests := []struct {
		name    string
		args    []interface{}
		want    KeyValueMap
		wantErr bool
	}{
		{
			name: "empty input",
			args: nil,
			want: KeyValueMap{},
		},
		{
			name: "single string",
			args: []interface{}{"CONFIG_FOO=y"},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "y"},
			},
		},
		{
			name: "multiple variadic strings",
			args: []interface{}{"CONFIG_FOO=y", "CONFIG_BAR=n", "CONFIG_BAZ=42"},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "y"},
				"CONFIG_BAR": {Key: "CONFIG_BAR", Value: "n"},
				"CONFIG_BAZ": {Key: "CONFIG_BAZ", Value: "42"},
			},
		},
		{
			name: "value with equals sign",
			args: []interface{}{"CONFIG_STR=hello=world"},
			want: KeyValueMap{
				"CONFIG_STR": {Key: "CONFIG_STR", Value: "hello=world"},
			},
		},
		{
			// core regression: []string with multiple elements used to fail
			name: "[]string with multiple elements",
			args: []interface{}{[]string{"CONFIG_FOO=y", "CONFIG_BAR=m"}},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "y"},
				"CONFIG_BAR": {Key: "CONFIG_BAR", Value: "m"},
			},
		},
		{
			name: "[]string with single element",
			args: []interface{}{[]string{"CONFIG_FOO=y"}},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "y"},
			},
		},
		{
			name: "empty []string",
			args: []interface{}{[]string{}},
			want: KeyValueMap{},
		},
		{
			name: "mixed variadic strings and []string",
			args: []interface{}{"CONFIG_FOO=y", []string{"CONFIG_BAR=m", "CONFIG_BAZ=n"}},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "y"},
				"CONFIG_BAR": {Key: "CONFIG_BAR", Value: "m"},
				"CONFIG_BAZ": {Key: "CONFIG_BAZ", Value: "n"},
			},
		},
		{
			name:    "[]int8 slice",
			args:    []interface{}{[]int8{1, 2}},
			wantErr: true,
		},
		{
			name:    "[]int16 slice",
			args:    []interface{}{[]int16{1, 2}},
			wantErr: true,
		},
		{
			name:    "[]int32 slice",
			args:    []interface{}{[]int32{1, 2}},
			wantErr: true,
		},
		{
			name:    "[]int64 slice",
			args:    []interface{}{[]int64{1, 2}},
			wantErr: true,
		},
		{
			name:    "[]uint slice",
			args:    []interface{}{[]uint{1, 2}},
			wantErr: true,
		},
		{
			name:    "[]uint8 slice",
			args:    []interface{}{[]uint8{1, 2}},
			wantErr: true,
		},
		{
			name:    "[]uint16 slice",
			args:    []interface{}{[]uint16{1, 2}},
			wantErr: true,
		},
		{
			name:    "[]uint32 slice",
			args:    []interface{}{[]uint32{1, 2}},
			wantErr: true,
		},
		{
			name:    "[]uint64 slice",
			args:    []interface{}{[]uint64{1, 2}},
			wantErr: true,
		},
		{
			name:    "string missing equals",
			args:    []interface{}{"CONFIG_FOO"},
			wantErr: true,
		},
		{
			name:    "string with empty value",
			args:    []interface{}{"CONFIG_FOO="},
			wantErr: true,
		},
		{
			name:    "[]string element with empty value",
			args:    []interface{}{[]string{"CONFIG_FOO=y", "CONFIG_BAR="}},
			wantErr: true,
		},
		{
			name:    "[]string element missing equals",
			args:    []interface{}{[]string{"CONFIG_FOO=y", "CONFIG_BAR"}},
			wantErr: true,
		},
		{
			name:    "unsupported type",
			args:    []interface{}{3.14},
			wantErr: true,
		},
		{
			name:    "unsupported type in []interface{}",
			args:    []interface{}{[]interface{}{true}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewKeyValueMapFromSlice(tt.args...)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewKeyValueMapFromSlice() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if len(got) != len(tt.want) {
				t.Errorf("NewKeyValueMapFromSlice() returned %d entries, want %d", len(got), len(tt.want))
				return
			}
			for key, wantKV := range tt.want {
				gotKV, ok := got[key]
				if !ok {
					t.Errorf("NewKeyValueMapFromSlice() missing key %q", key)
					continue
				}
				if gotKV.Key != wantKV.Key || gotKV.Value != wantKV.Value {
					t.Errorf("NewKeyValueMapFromSlice()[%q] = {Key:%q Value:%q}, want {Key:%q Value:%q}",
						key, gotKV.Key, gotKV.Value, wantKV.Key, wantKV.Value)
				}
			}
		})
	}
}

func TestNewKeyValueMapFromMap(t *testing.T) {
	tests := []struct {
		name    string
		args    map[string]interface{}
		want    KeyValueMap
		wantErr bool
	}{
		{
			name: "empty input",
			args: map[string]interface{}{},
			want: KeyValueMap{},
		},
		{
			name: "string",
			args: map[string]interface{}{"CONFIG_FOO": "initrd"},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "initrd"},
			},
		},
		{
			name: "bool",
			args: map[string]interface{}{"CONFIG_FOO": true, "CONFIG_BAR": false},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "y"},
				"CONFIG_BAR": {Key: "CONFIG_BAR", Value: "n"},
			},
		},
		{
			name: "int",
			args: map[string]interface{}{"CONFIG_FOO": 42},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "42"},
			},
		},
		{
			name: "float32",
			args: map[string]interface{}{"CONFIG_FOO": float32(128)},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "128"},
			},
		},
		{
			// JSON and sigs.k8s.io/yaml decode numbers as float64
			name: "float64",
			args: map[string]interface{}{"CONFIG_FOO": float64(128)},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "128"},
			},
		},
		{
			name: "large float64 without exponent",
			args: map[string]interface{}{"CONFIG_FOO": float64(1000000)},
			want: KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: "1000000"},
			},
		},
		{
			name:    "nil value",
			args:    map[string]interface{}{"CONFIG_FOO": nil},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewKeyValueMapFromMap(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewKeyValueMapFromMap() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if len(got) != len(tt.want) {
				t.Errorf("NewKeyValueMapFromMap() returned %d entries, want %d", len(got), len(tt.want))
				return
			}
			for key, wantKV := range tt.want {
				gotKV, ok := got[key]
				if !ok {
					t.Errorf("NewKeyValueMapFromMap() missing key %q", key)
					continue
				}
				if gotKV.Key != wantKV.Key || gotKV.Value != wantKV.Value {
					t.Errorf("NewKeyValueMapFromMap()[%q] = {Key:%q Value:%q}, want {Key:%q Value:%q}",
						key, gotKV.Key, gotKV.Value, wantKV.Key, wantKV.Value)
				}
			}
		})
	}
}

func TestKeyValueMapString(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "yes", value: "y", want: "CONFIG_FOO=y\n"},
		{name: "no", value: "n", want: "# CONFIG_FOO is not set\n"},
		{name: "decimal", value: "42", want: "CONFIG_FOO=42\n"},
		{name: "negative decimal", value: "-1", want: "CONFIG_FOO=-1\n"},
		{name: "hex lowercase", value: "0x400000000", want: "CONFIG_FOO=0x400000000\n"},
		{name: "hex mixed case digits", value: "0x00aAbB", want: "CONFIG_FOO=0x00aAbB\n"},
		{name: "hex uppercase prefix", value: "0XFF", want: "CONFIG_FOO=0XFF\n"},
		{name: "string", value: "root", want: "CONFIG_FOO=\"root\"\n"},
		{name: "string with quotes", value: `a"b`, want: "CONFIG_FOO=\"a\\\"b\"\n"},
		{name: "empty string", value: "", want: "CONFIG_FOO=\"\"\n"},
		{name: "hex prefix only", value: "0x", want: "CONFIG_FOO=\"0x\"\n"},
		{name: "invalid hex digits", value: "0xZZ", want: "CONFIG_FOO=\"0xZZ\"\n"},
		{name: "hex without prefix", value: "ff", want: "CONFIG_FOO=\"ff\"\n"},
		{name: "string with backslash", value: `C:\tmp`, want: "CONFIG_FOO=\"C:\\\\tmp\"\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kvm := KeyValueMap{
				"CONFIG_FOO": {Key: "CONFIG_FOO", Value: tt.value},
			}

			if got := kvm.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestKeyValueMapStringRoundTrip(t *testing.T) {
	for _, value := range []string{"initrd", `say "hi"`, `C:\tmp`, `ends with \`, `\"`} {
		t.Run(value, func(t *testing.T) {
			kvm := KeyValueMap{}
			kvm.Set("CONFIG_FOO", value)
			written := kvm.String()

			// Read the line back the way a .config file is read, then write
			// it again. The value must not change on either step.
			_, kv := NewKeyValue(strings.TrimSuffix(written, "\n"))
			if kv == nil {
				t.Fatalf("NewKeyValue(%q) returned nil", written)
			}
			if kv.Value != value {
				t.Errorf("read back %q, want %q", kv.Value, value)
			}

			again := KeyValueMap{}
			again.Set("CONFIG_FOO", kv.Value)
			if got := again.String(); got != written {
				t.Errorf("written again as %q, want %q", got, written)
			}
		})
	}
}

func TestNewKeyValueQuoted(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{name: "backslash before other character", line: `CONFIG_FOO="C:\tmp"`, want: "C:tmp"},
		{name: "empty string", line: `CONFIG_FOO=""`, want: ""},
		{name: "lone quote", line: `CONFIG_FOO="`, want: `"`},
		{name: "trailing backslash", line: `CONFIG_FOO="foo\"`, want: `foo\`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, kv := NewKeyValue(tt.line)
			if kv == nil {
				t.Fatalf("NewKeyValue(%q) returned nil", tt.line)
			}
			if kv.Value != tt.want {
				t.Errorf("NewKeyValue(%q) = %q, want %q", tt.line, kv.Value, tt.want)
			}
		})
	}
}
