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
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// TestResolveDimensionVerdictMatrix 覆盖六态的输入来源 × 状态流 × fail-closed。
func TestResolveDimensionVerdictMatrix(t *testing.T) {
	cases := []struct {
		name string
		in   DimensionVerdictInput
		want DimensionVerdict
	}{
		{"通过", DimensionVerdictInput{true, false, true, model.PriceVerificationVerified, true}, DimensionVerdictPass},
		{"明确不一致", DimensionVerdictInput{false, true, true, model.PriceVerificationVerified, true}, DimensionVerdictMismatch},
		{"无凭据", DimensionVerdictInput{true, false, false, model.PriceVerificationVerified, true}, DimensionVerdictBlocked},
		{"STALE价格", DimensionVerdictInput{false, false, true, model.PriceVerificationStale, false}, DimensionVerdictStale},
		{"待复核价格", DimensionVerdictInput{false, false, true, model.PriceVerificationNeedsReview, false}, DimensionVerdictNeedsReview},
		{"已验证但无证据", DimensionVerdictInput{false, false, true, model.PriceVerificationVerified, false}, DimensionVerdictUnverified},
		{"默认fail-closed", DimensionVerdictInput{false, false, true, model.PriceVerificationUnverifiedValue, false}, DimensionVerdictUnverified},
		{"一致但无证据", DimensionVerdictInput{true, false, true, model.PriceVerificationVerified, false}, DimensionVerdictUnverified},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ResolveDimensionVerdict(tc.in))
		})
	}
}

// TestDimensionVerdictIsPass 锁定只有 PASS 算真正通过，防止模型级 PASS 掩盖维度失败。
func TestDimensionVerdictIsPass(t *testing.T) {
	for _, v := range []DimensionVerdict{
		DimensionVerdictMismatch, DimensionVerdictBlocked, DimensionVerdictUnverified,
		DimensionVerdictStale, DimensionVerdictNeedsReview, "",
	} {
		assert.False(t, (DimensionVerdictDetail{Verdict: v}).IsPass(), "%s 不得算通过", v)
	}
	assert.True(t, (DimensionVerdictDetail{Verdict: DimensionVerdictPass}).IsPass())
}

// TestParseDimensionVerdict 覆盖六态解析与未知 fail-closed。
func TestParseDimensionVerdict(t *testing.T) {
	cases := map[string]DimensionVerdict{
		"PASS": DimensionVerdictPass, "MISMATCH": DimensionVerdictMismatch,
		"BLOCKED": DimensionVerdictBlocked, "UNVERIFIED": DimensionVerdictUnverified,
		"STALE": DimensionVerdictStale, "NEEDS_REVIEW": DimensionVerdictNeedsReview,
		"mystery": DimensionVerdictUnverified, "": DimensionVerdictUnverified,
		"  pass  ": DimensionVerdictPass,
	}
	for raw, want := range cases {
		assert.Equal(t, want, ParseDimensionVerdict(raw), raw)
	}
}

// 六态必须随每个监测维度输出；计费维度即使分数为 100，也只有在独立重算与
// 同请求凭证同时成立时才算 PASS。
func TestBuildRuntimeDimensionVerdicts(t *testing.T) {
	result := &UpstreamMonitorResult{
		Dimensions: []UpstreamDimension{
			{Key: DimensionConnectivity, Score: 100, Findings: []string{"HTTP 200"}},
			{Key: DimensionBilling, Score: 100, Findings: []string{"charge reconciled"}},
			{Key: DimensionErrors, Skipped: true, Summary: "not applicable"},
		},
		Billing: BillingReconciliation{
			Mode: "full_chain", Status: BillingReconMatched,
			Derivation: BillingDerivationIndependent, UterRequestID: "req-1",
			TheoreticalQuota: 350, UterActualQuota: 350, PricingVersion: "v9",
		},
	}
	got := buildRuntimeDimensionVerdicts(result)
	require.Len(t, got, 3)
	assert.Equal(t, DimensionVerdictPass, got[0].Verdict)
	assert.Equal(t, DimensionVerdictPass, got[1].Verdict)
	assert.Equal(t, "req-1", got[1].RequestID)
	assert.Equal(t, "v9", got[1].PriceVersion)
	assert.Equal(t, DimensionVerdictUnverified, got[2].Verdict)

	result.Billing.Mode = "static"
	result.Billing.Derivation = BillingDerivationNotApplicable
	blocked := buildRuntimeDimensionVerdicts(result)
	assert.Equal(t, DimensionVerdictBlocked, blocked[1].Verdict)

	result.Billing.Mode = "full_chain"
	result.Billing.Derivation = BillingDerivationUnverified
	review := buildRuntimeDimensionVerdicts(result)
	assert.Equal(t, DimensionVerdictNeedsReview, review[1].Verdict)
}
