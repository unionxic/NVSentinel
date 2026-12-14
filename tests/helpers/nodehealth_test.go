// Copyright (c) 2026, NVIDIA CORPORATION.  All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nvidia/nvsentinel/store-client/api/v1alpha1"
)

// A leftover fault of an earlier test must not satisfy a wait for the fault of a new event, so each part of the
// identity must match.
func TestNodeHealthHasFault_Identity_MatchesOnlyTheFaultOfTheEvent(t *testing.T) {
	gpu0 := v1alpha1.Entity{Type: "GPU", Value: "0"}
	gpu1 := v1alpha1.Entity{Type: gpu0.Type, Value: "1"}
	pci := v1alpha1.Entity{Type: "PCI", Value: "0000:17:00"}

	nodeHealth := &v1alpha1.NodeHealth{Spec: v1alpha1.NodeHealthSpec{Checks: []v1alpha1.CheckEntry{{
		Agent: "gpu-health-monitor", Check: "GpuXidError", ComponentClass: "GPU", Version: 1,
		Devices: []v1alpha1.DeviceEntry{
			{Entities: []v1alpha1.Entity{gpu0, pci}, Faults: []v1alpha1.Fault{{ErrorCode: "79"}, {ErrorCode: "48"}}},
			{Entities: []v1alpha1.Entity{gpu1}, Faults: []v1alpha1.Fault{{}}},
		},
	}}}}

	// The event of the first device entry, with GPU 0 and the PCI entity.
	event := func() *HealthEventTemplate {
		return NewHealthEvent("node").WithEntity(pci.Type, pci.Value).WithErrorCode("79")
	}
	gpu1Event := func() *HealthEventTemplate {
		return NewHealthEvent("node").
			WithEntitiesImpacted([]EntityImpacted{{EntityType: gpu1.Type, EntityValue: gpu1.Value}})
	}

	tests := []struct {
		name  string
		event *HealthEventTemplate
		want  bool
	}{
		{name: "the same identity", event: event(), want: true},
		{name: "the entities in another order", event: event().WithEntitiesImpacted([]EntityImpacted{
			{EntityType: pci.Type, EntityValue: pci.Value},
			{EntityType: gpu0.Type, EntityValue: gpu0.Value},
		}), want: true},
		{name: "a fault for each error code", event: event().WithErrorCode("79", "48"), want: true},
		{name: "an error code with no fault", event: event().WithErrorCode("31")},
		{name: "one error code of two with no fault", event: event().WithErrorCode("79", "31")},
		{name: "no error code and a fault with no error code", event: gpu1Event(), want: true},
		{name: "no error code and faults with an error code", event: event().WithErrorCode()},
		{name: "another entity value", event: gpu1Event().WithEntity(pci.Type, pci.Value).WithErrorCode("79")},
		{name: "fewer entities", event: NewHealthEvent("node").WithErrorCode("79")},
		{name: "another check", event: event().WithCheckName("GpuNvlinkWatch")},
		{name: "another agent", event: event().WithAgent("syslog-health-monitor")},
		{name: "another component class", event: event().WithComponentClass("NIC")},
		{name: "another version", event: func() *HealthEventTemplate { e := event(); e.Version = 2; return e }()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, NodeHealthHasFault(nodeHealth, tc.event))
		})
	}
}
