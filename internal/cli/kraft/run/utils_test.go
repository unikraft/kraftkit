// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package run

import (
	"context"
	"strings"
	"testing"

	machineapi "kraftkit.sh/api/machine/v1alpha1"
)

func TestParseNetworksMacAddress(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mac       string
		networks  []string
		expectErr string
	}{
		{
			name:      "no network",
			mac:       "02:00:00:00:00:01",
			networks:  nil,
			expectErr: "the --mac flag only works when providing exactly one network",
		},
		{
			name:      "two networks",
			mac:       "02:00:00:00:00:01",
			networks:  []string{"kraft0", "kraft1"},
			expectErr: "the --mac flag only works when providing exactly one network",
		},
		{
			name:      "invalid mac",
			mac:       "not-a-mac",
			networks:  []string{"kraft0"},
			expectErr: "could not parse MAC address",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := RunOptions{
				MacAddress: tc.mac,
				Networks:   tc.networks,
			}

			err := opts.parseNetworks(context.Background(), &machineapi.Machine{})
			if err == nil || !strings.Contains(err.Error(), tc.expectErr) {
				t.Fatalf("expected error containing %q, got: %v", tc.expectErr, err)
			}
		})
	}
}

func TestApplyIPFlag(t *testing.T) {
	for _, tc := range []struct {
		name      string
		network   string
		ip        string
		expect    string
		expectErr string
	}{
		{
			name:    "no ip",
			network: "kraft0",
			expect:  "",
		},
		{
			name:    "ip without mask",
			network: "kraft0",
			ip:      "172.45.0.10",
			expect:  "172.45.0.10",
		},
		{
			name:    "ip with mask",
			network: "kraft0",
			ip:      "172.45.0.10/24",
			expect:  "172.45.0.10/24",
		},
		{
			name:    "address already in network",
			network: "kraft0:172.45.0.10/24",
			expect:  "172.45.0.10/24",
		},
		{
			name:      "ip and address in network",
			network:   "kraft0:172.45.0.10/24",
			ip:        "172.45.0.11",
			expectErr: "cannot use --ip together with an address in --network",
		},
		{
			name:      "invalid ip",
			network:   "kraft0",
			ip:        "not-an-ip",
			expectErr: "could not parse IP address",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := machineapi.ParseNetwork(tc.network)
			if err != nil {
				t.Fatalf("ParseNetwork(%q): %v", tc.network, err)
			}

			err = applyIPFlag(parsed, tc.ip)
			if tc.expectErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.expectErr) {
					t.Fatalf("expected error containing %q, got: %v", tc.expectErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if parsed.CIDR != tc.expect {
				t.Fatalf("expected CIDR %q, got %q", tc.expect, parsed.CIDR)
			}
		})
	}
}

func TestParseNetworksInvalidIP(t *testing.T) {
	opts := RunOptions{
		IP:       "not-an-ip",
		Networks: []string{"kraft0"},
	}

	err := opts.parseNetworks(context.Background(), &machineapi.Machine{})
	if err == nil || !strings.Contains(err.Error(), "could not parse IP address") {
		t.Fatalf("expected IP parse error, got: %v", err)
	}
}
