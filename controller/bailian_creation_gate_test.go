/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/service"
)

// TestBailianCreationGateIdentifiesOnlyRealEndpoints guards the first priority
// of the creation remediation: the pending/disabled lifecycle must apply only
// to accurately recognised Bailian endpoints on the dedicated Uter-Bailian
// channel, never to legacy type 17 channels that share the host family.
func TestBailianCreationGateIdentifiesOnlyRealEndpoints(t *testing.T) {
	cases := []struct {
		name     string
		baseURL  string
		expected bool
	}{
		{"beijing workspace", "https://ws-a.cn-beijing.maas.aliyuncs.com/compatible-mode/v1", true},
		{"singapore workspace", "https://ws-b.ap-southeast-1.maas.aliyuncs.com/api/v1", true},
		{"us workspace", "https://ws-c.us-east-1.maas.aliyuncs.com/api/v1", true},
		{"legacy dashscope us", "https://dashscope-us.aliyuncs.com", true},
		{"legacy dashscope cn", "https://dashscope.aliyuncs.com", true},
		// A console URL normalises to the catalog host; it is rejected by
		// validateChannel at creation rather than by the endpoint gate.
		{"unrelated ali endpoint", "https://example.com/v1", false},
		{"unknown maas region", "https://ws.xx-fake.maas.aliyuncs.com/api/v1", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, service.IsBailianBaseURL(tc.baseURL))
		})
	}
}

// TestBailianPendingGateAppliesOnlyToUterBailianType documents the type
// precondition used in AddChannel: legacy type 17 is a generic newapi channel
// and must not be pulled into the Uter-Bailian pending lifecycle even when its
// host is recognised.
func TestBailianPendingGateAppliesOnlyToUterBailianType(t *testing.T) {
	base := "https://ws-a.cn-beijing.maas.aliyuncs.com/api/v1"
	assert.False(t, constant.IsBailianCustomWizardChannelType(constant.ChannelTypeAli))
	assert.True(t, constant.IsBailianCustomWizardChannelType(constant.ChannelTypeUterBailian))
	assert.True(t, service.IsBailianBaseURL(base))
	assert.False(t, service.IsBailianBaseURL(""))
}
