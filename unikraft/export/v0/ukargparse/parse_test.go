// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package ukargparse

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []string
		wantErr bool
	}{
		{
			name: "no args",
			args: nil,
			want: []string{},
		},
		{
			name: "valid args including equals in value",
			args: []string{"netdev.ip=172.44.0.2/24", "env.vars=A=1"},
			want: []string{"netdev.ip=172.44.0.2/24", "env.vars=A=1"},
		},
		{
			name: "empty value allowed",
			args: []string{"random.seed="},
			want: []string{"random.seed="},
		},
		{
			name:    "missing equals",
			args:    []string{"netdev.ip"},
			wantErr: true,
		},
		{
			name:    "missing dot",
			args:    []string{"netdevip=1.2.3.4"},
			wantErr: true,
		},
		{
			name:    "too many dots",
			args:    []string{"a.b.c=1"},
			wantErr: true,
		},
		{
			name:    "empty library name",
			args:    []string{".param=val"},
			wantErr: true,
		},
		{
			name:    "empty parameter name",
			args:    []string{"lib.=val"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			params, err := Parse(tc.args...)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Parse(%v) error = %v, wantErr %v", tc.args, err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if got := params.Strings(); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Strings() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestParamsContains(t *testing.T) {
	ip := ParamStr("netdev", "ip", nil)
	seed := ParamStr("random", "seed", nil)

	params := Params{nil, ip}

	if !params.Contains(ParamStr("netdev", "ip", nil)) {
		t.Fatal("Contains() = false, want true for matching name")
	}
	if params.Contains(seed) {
		t.Fatal("Contains() = true, want false for missing name")
	}
	if params.Contains(nil) {
		t.Fatal("Contains(nil) = true, want false")
	}
}
