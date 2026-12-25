// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package ukargparse

import (
	"reflect"
	"testing"
)

type testStringer struct {
	s string
}

func (t testStringer) String() string { return t.s }

func TestParamStr(t *testing.T) {
	initial := "172.44.0.2"
	var nilStr *string

	tests := []struct {
		name    string
		lib     string
		param   string
		initial any
		wantVal string
		wantStr string
	}{
		{
			name:    "pointer to string",
			lib:     "netdev",
			param:   "ip",
			initial: &initial,
			wantVal: "172.44.0.2",
			wantStr: "netdev.ip=172.44.0.2",
		},
		{
			name:    "nil pointer",
			lib:     "netdev",
			param:   "ip",
			initial: nilStr,
			wantVal: "",
			wantStr: "netdev.ip=",
		},
		{
			name:    "untyped nil",
			lib:     "random",
			param:   "seed",
			initial: nil,
			wantVal: "",
			wantStr: "random.seed=",
		},
		{
			name:    "unexpected type ignored",
			lib:     "netdev",
			param:   "ip",
			initial: 42,
			wantVal: "",
			wantStr: "netdev.ip=",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := ParamStr(tc.lib, tc.param, tc.initial)
			if got := p.Name(); got != tc.lib+"."+tc.param {
				t.Fatalf("Name() = %q, want %q", got, tc.lib+"."+tc.param)
			}
			if got := p.Value(); got != tc.wantVal {
				t.Fatalf("Value() = %#v, want %#v", got, tc.wantVal)
			}
			if got := p.String(); got != tc.wantStr {
				t.Fatalf("String() = %q, want %q", got, tc.wantStr)
			}
		})
	}
}

func TestParamStrSetAndWithValue(t *testing.T) {
	p := ParamStr("netdev", "ip", nil)

	if got := p.WithValue("10.0.0.2").Value(); got != "10.0.0.2" {
		t.Fatalf("WithValue(string) = %#v, want %q", got, "10.0.0.2")
	}

	p.Set(testStringer{s: "10.0.0.3"})
	if got := p.Value(); got != "10.0.0.3" {
		t.Fatalf("Set(fmt.Stringer) = %#v, want %q", got, "10.0.0.3")
	}

	p.Set(12345)
	if got := p.Value(); got != "10.0.0.3" {
		t.Fatalf("Set(int) should leave value unchanged, got %#v", got)
	}
}

func TestParamStrMap(t *testing.T) {
	tests := []struct {
		name    string
		initial any
		wantVal map[string]string
		wantStr string
	}{
		{
			name:    "nil input does not panic",
			initial: nil,
			wantVal: nil,
			wantStr: "app.env=[ ]",
		},
		{
			name:    "wrong type input does not panic",
			initial: "not-a-map",
			wantVal: nil,
			wantStr: "app.env=[ ]",
		},
		{
			name:    "single entry",
			initial: map[string]string{"FOO": "bar"},
			wantVal: map[string]string{"FOO": "bar"},
			wantStr: `app.env=[ "FOO=bar" ]`,
		},
		{
			name:    "multiple entries sorted deterministically",
			initial: map[string]string{"B": "2", "A": "1"},
			wantVal: map[string]string{"B": "2", "A": "1"},
			wantStr: `app.env=[ "A=1" "B=2" ]`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := ParamStrMap("app", "env", tc.initial)
			if got := p.Name(); got != "app.env" {
				t.Fatalf("Name() = %q, want %q", got, "app.env")
			}
			if !reflect.DeepEqual(p.Value(), tc.wantVal) {
				t.Fatalf("Value() = %#v, want %#v", p.Value(), tc.wantVal)
			}
			if got := p.String(); got != tc.wantStr {
				t.Fatalf("String() = %q, want %q", got, tc.wantStr)
			}
			if _, err := Parse(p.String()); err != nil {
				t.Fatalf("Parse(%q) returned unexpected error: %v", p.String(), err)
			}
		})
	}

	initial := map[string]string{"FOO": "bar"}
	p := ParamStrMap("app", "env", initial)
	p.Set("ignored")
	if got := p.Value(); !reflect.DeepEqual(got, initial) {
		t.Fatalf("Set(string) should leave value unchanged, got %#v", got)
	}
	next := map[string]string{"K": "V"}
	if got := p.WithValue(next).String(); got != `app.env=[ "K=V" ]` {
		t.Fatalf("WithValue(map) String() = %q, want %q", got, `app.env=[ "K=V" ]`)
	}
}

func TestParamStrSlice(t *testing.T) {
	p := NewParamStrSlice("env", "vars", nil)
	if got := p.Name(); got != "env.vars" {
		t.Fatalf("Name() = %q, want %q", got, "env.vars")
	}
	if got := p.String(); got != "env.vars=[ ]" {
		t.Fatalf("String() = %q, want %q", got, "env.vars=[ ]")
	}

	initial := []string{"FOO=1"}
	p.Set(initial)
	p.Set("ignored")
	if got := p.Value(); !reflect.DeepEqual(got, initial) {
		t.Fatalf("Set(string) should leave value unchanged, got %#v", got)
	}

	vals := []string{"FOO=1", "BAR=2"}
	if got := p.WithValue(vals).String(); got != `env.vars=[ "FOO=1" "BAR=2" ]` {
		t.Fatalf("String() = %q, want %q", got, `env.vars=[ "FOO=1" "BAR=2" ]`)
	}
	if !reflect.DeepEqual(p.Value(), vals) {
		t.Fatalf("Value() = %#v, want %#v", p.Value(), vals)
	}
}
