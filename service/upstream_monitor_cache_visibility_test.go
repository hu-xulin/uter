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
package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCacheDimensionsFromUsageMatrix covers the real xxapi cache shapes. The
// 8051/1812 row is the 10064-token prompt that used to be read as a 10064-token
// plain input; cache visibility keeps base and injected cache distinguishable.
func TestCacheDimensionsFromUsageMatrix(t *testing.T) {
	cases := []struct {
		name      string
		breakdown string
		read      int
		creation  int
	}{
		{
			name:      "real xxapi injected cache",
			breakdown: `{"prompt_tokens":201,"completion_tokens":5,"cache_read_tokens":8051,"cache_creation_tokens":1812,"total_tokens":206}`,
			read:      8051,
			creation:  1812,
		},
		{
			name:      "cache read only",
			breakdown: `{"prompt_tokens":5,"completion_tokens":3,"cache_read_tokens":35,"cache_creation_tokens":0}`,
			read:      35,
			creation:  0,
		},
		{
			name:      "no cache",
			breakdown: `{"prompt_tokens":36,"completion_tokens":5,"cache_read_tokens":0,"cache_creation_tokens":0}`,
			read:      0,
			creation:  0,
		},
		{
			name:      "anthropic aliases",
			breakdown: `{"input_tokens":201,"cache_read_input_tokens":7000,"cache_creation_input_tokens":900}`,
			read:      7000,
			creation:  900,
		},
		{
			name:      "empty",
			breakdown: ``,
			read:      0,
			creation:  0,
		},
		{
			name:      "malformed",
			breakdown: `{`,
			read:      0,
			creation:  0,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			read, creation := cacheDimensionsFromUsage(tc.breakdown)
			assert.Equal(t, tc.read, read)
			assert.Equal(t, tc.creation, creation)
		})
	}
}

// TestCostCeilingUsesCumulativeBudget pins the ceiling used by the
// real-settlement anomaly check. 方案 B 不再按模态设置单次美元上限。
func TestCostCeilingUsesModalityAndOperatorBudget(t *testing.T) {
	defaultCeiling := probeQuotaToUSD(probeDefaultRunBudgetQuota)
	assert.Equal(t, defaultCeiling, probeCostCeiling(UpstreamProbeConfig{Model: "claude-opus-5-5"}))
	assert.Equal(t, defaultCeiling, probeCostCeiling(UpstreamProbeConfig{Model: "qwen-image-3.0"}))
	assert.Equal(t, defaultCeiling, probeCostCeiling(UpstreamProbeConfig{Model: "wan2.2-s2v"}))
	assert.Equal(t, 0.0005, probeCostCeiling(UpstreamProbeConfig{
		Model:             "claude-opus-5-5",
		CostAuthorization: &ProbeCostAuthorization{PerRequestBudgetUSD: 0.0005}, // git-sec-allow: cost_authorization_struct_not_secret,owner=lincolnhu,expires=2026-12-31
	}))
}
