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

// TestResolveBillingVerificationStatus 覆盖第 17 章 17.2.5 要求的全部场景：
// all pass / cost mismatch / missing evidence / unknown state / 空状态 /
// 部分运行中 / 多异常并存 / 上游无法验证 / 价格版本缺失 / 归一化相等 /
// 未知态混入成功结果。
func TestResolveBillingVerificationStatus(t *testing.T) {
	tests := []struct {
		name     string
		cost     string
		bill     string
		usage    string
		evidence string
		want     BillingVerificationStatus
	}{
		{
			name: "all pass", cost: string(VerifyPass), bill: string(VerifyPass),
			usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyPass,
		},
		{
			name: "cost mismatch blocks", cost: string(VerifyCostMismatch), bill: string(VerifyPass),
			usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyCostMismatch,
		},
		{
			name: "missing evidence blocks", cost: string(VerifyPass), bill: string(VerifyPass),
			usage: string(VerifyPass), evidence: string(VerifyEvidenceMissing), want: VerifyEvidenceMissing,
		},
		{
			name: "unknown state cannot pass", cost: "UNKNOWN", bill: string(VerifyPass),
			usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyBlocked,
		},
		{
			name: "all empty states fail closed", cost: "", bill: "", usage: "", evidence: "", want: VerifyBlocked,
		},
		{
			name: "partially running stays pending", cost: string(VerifyPass), bill: string(VerifyRunning),
			usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyPending,
		},
		{
			name: "multiple anomalies precedence error over mismatch", cost: string(VerifyCostMismatch),
			bill: string(VerifyError), usage: string(VerifyUsageMismatch), evidence: string(VerifyEvidenceMissing), want: VerifyError,
		},
		{
			name: "multiple mismatches cost first", cost: string(VerifyCostMismatch), bill: string(VerifyBillMismatch),
			usage: string(VerifyUsageMismatch), evidence: string(VerifyPass), want: VerifyCostMismatch,
		},
		{
			name: "upstream unverified cannot pass", cost: string(VerifyUpstreamUnverified), bill: string(VerifyPass),
			usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyUpstreamUnverified,
		},
		{
			name: "missing price version blocks", cost: "PRICE_VERSION_MISSING", bill: string(VerifyPass),
			usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyEvidenceMissing,
		},
		{
			name: "normalized equal passes normalized", cost: string(VerifyPassNormalized), bill: string(VerifyPass),
			usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyPassNormalized,
		},
		{
			name: "unknown mixed into success blocks", cost: string(VerifyPass), bill: "NOT_SUPPORTED",
			usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyBlocked,
		},
		{
			name: "skipped cannot pass", cost: string(VerifyPass), bill: "SKIPPED",
			usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyBlocked,
		},
		// 既有状态机别名映射（复用现有定义，不另建平行状态机）。
		{
			name: "legacy verified maps to pass", cost: string(CostVerificationVerified), bill: "matched",
			usage: "PASS", evidence: string(DimensionVerdictPass), want: VerifyPass,
		},
		{
			name: "legacy cost mismatch maps by role", cost: "MISMATCH", bill: "MISMATCH",
			usage: "MISMATCH", evidence: "MISMATCH", want: VerifyCostMismatch,
		},
		{
			name: "legacy unverified maps to upstream unverified", cost: string(CostVerificationUnverified),
			bill: string(VerifyPass), usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyUpstreamUnverified,
		},
		{
			name: "authorization required blocks", cost: string(CostVerificationBlocked), bill: string(VerifyPass),
			usage: string(VerifyPass), evidence: string(VerifyPass), want: VerifyBlocked,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveBillingVerificationStatus(tt.cost, tt.bill, tt.usage, tt.evidence)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestBillingVerificationStatusHelpers 锁定 IsPass/IsTerminal 的严格口径。
func TestBillingVerificationStatusHelpers(t *testing.T) {
	for _, s := range []BillingVerificationStatus{VerifyPass, VerifyPassNormalized} {
		assert.True(t, s.IsPass(), "%s should be pass", s)
		assert.True(t, s.IsTerminal(), "%s should be terminal", s)
	}
	for _, s := range []BillingVerificationStatus{
		VerifyPending, VerifyRunning, VerifyCostMismatch, VerifyBlocked, VerifyError, "",
	} {
		assert.False(t, s.IsPass(), "%s must not be pass", s)
	}
	assert.False(t, VerifyPending.IsTerminal())
	assert.False(t, VerifyRunning.IsTerminal())
}
