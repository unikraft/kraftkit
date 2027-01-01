// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2027, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package qemu

import (
	"context"
	"path/filepath"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	machinev1alpha1 "kraftkit.sh/api/machine/v1alpha1"
)

// The memory reported by Get is what the machine is next created with, so it
// has to be the same amount that was handed to QEMU.
func TestGetKeepsMemorySize(t *testing.T) {
	for want, memory := range map[string]QemuMemory{
		"128Mi": {Size: 128, Unit: QemuMemoryUnitMB},
		"2Gi":   {Size: 2, Unit: QemuMemoryUnitGB},
	} {
		t.Run(want, func(t *testing.T) {
			machine := &machinev1alpha1.Machine{
				Spec: machinev1alpha1.MachineSpec{
					Resources: corev1.ResourceRequirements{
						Requests: corev1.ResourceList{},
					},
				},
				Status: machinev1alpha1.MachineStatus{
					PlatformConfig: QemuConfig{
						Memory:  memory,
						PidFile: filepath.Join(t.TempDir(), "machine.pid"),
					},
				},
			}

			got, err := (&machineV1alpha1Service{}).Get(context.Background(), machine)
			if err != nil {
				t.Fatalf("getting machine: %v", err)
			}

			expected := resource.MustParse(want)
			if actual := got.Spec.Resources.Requests.Memory(); actual.Cmp(expected) != 0 {
				t.Errorf("expected %s of memory, got %s", want, actual)
			}
		})
	}
}
