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
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func setupMonitorPriceEvidenceDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.ChannelModelPricing{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
}

// TestMonitorPriceStatusMatrix 覆盖价格行事实 → 维度价格状态的映射。
// 核心约束：未观测到价格行不得按「正常」放行；LAST_KNOWN_GOOD 对监测而言
// 仍然是「不是当前价」，必须报 STALE。
func TestMonitorPriceStatusMatrix(t *testing.T) {
	cases := []struct {
		name     string
		evidence UpstreamMonitorPriceEvidence
		want     model.PriceVerificationStatus
	}{
		{
			name:     "未观测到价格行",
			evidence: UpstreamMonitorPriceEvidence{},
			want:     model.PriceVerificationUnverifiedValue,
		},
		{
			name: "当前已验证",
			evidence: UpstreamMonitorPriceEvidence{
				Observed: true, VerificationStatus: "VERIFIED", FreshnessState: "CURRENT_VERIFIED",
			},
			want: model.PriceVerificationVerified,
		},
		{
			name: "过期快照",
			evidence: UpstreamMonitorPriceEvidence{
				Observed: true, VerificationStatus: "VERIFIED", FreshnessState: "STALE",
			},
			want: model.PriceVerificationStale,
		},
		{
			name: "last-known-good 仍然不是当前价",
			evidence: UpstreamMonitorPriceEvidence{
				Observed: true, VerificationStatus: "STALE", FreshnessState: "LAST_KNOWN_GOOD",
			},
			want: model.PriceVerificationStale,
		},
		{
			name: "待复核",
			evidence: UpstreamMonitorPriceEvidence{
				Observed: true, VerificationStatus: "NEEDS_REVIEW",
			},
			want: model.PriceVerificationNeedsReview,
		},
		{
			name: "历史行无新鲜度字段按验证状态判定",
			evidence: UpstreamMonitorPriceEvidence{
				Observed: true, VerificationStatus: "VERIFIED",
			},
			want: model.PriceVerificationVerified,
		},
		{
			name: "未知验证状态 fail-closed",
			evidence: UpstreamMonitorPriceEvidence{
				Observed: true, VerificationStatus: "SOMETHING_ELSE",
			},
			want: model.PriceVerificationUnverifiedValue,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, monitorPriceStatus(tc.evidence))
		})
	}
}

// TestDimensionVerdictsHonourStalePrice 锁定 P1-10：STALE / NEEDS_REVIEW 必须
// 在运行路径上真实可达。此前非计费维度的 PriceStatus 被硬编码为 UNVERIFIED，
// 这两条状态永远不可能出现，六态退化成三态。
func TestDimensionVerdictsHonourStalePrice(t *testing.T) {
	base := func(evidence UpstreamMonitorPriceEvidence) *UpstreamMonitorResult {
		return &UpstreamMonitorResult{
			Dimensions: []UpstreamDimension{
				{Key: DimensionConnectivity, Score: 100, Findings: []string{"HTTP 200"}},
			},
			PriceEvidence: evidence,
		}
	}

	// 分数 100 + 有证据，但价格已过期 → 不能报 PASS。
	stale := buildRuntimeDimensionVerdicts(base(UpstreamMonitorPriceEvidence{
		Observed: true, VerificationStatus: "VERIFIED", FreshnessState: "STALE",
	}))
	require.Len(t, stale, 1)
	assert.Equal(t, DimensionVerdictStale, stale[0].Verdict)
	assert.Equal(t, string(model.PriceVerificationStale), stale[0].PriceStatus)
	assert.Contains(t, stale[0].Reason, "stale")

	review := buildRuntimeDimensionVerdicts(base(UpstreamMonitorPriceEvidence{
		Observed: true, VerificationStatus: "NEEDS_REVIEW",
	}))
	require.Len(t, review, 1)
	assert.Equal(t, DimensionVerdictNeedsReview, review[0].Verdict)

	// 价格新鲜且已验证 → 仍按原有覆盖度判定，不得误杀健康维度。
	healthy := buildRuntimeDimensionVerdicts(base(UpstreamMonitorPriceEvidence{
		Observed: true, VerificationStatus: "VERIFIED", FreshnessState: "CURRENT_VERIFIED",
	}))
	require.Len(t, healthy, 1)
	assert.Equal(t, DimensionVerdictPass, healthy[0].Verdict)

	// 没有价格证据（未观测）→ 保持原有判定，不因为缺价格证据误杀。
	unknown := buildRuntimeDimensionVerdicts(base(UpstreamMonitorPriceEvidence{}))
	require.Len(t, unknown, 1)
	assert.Equal(t, DimensionVerdictPass, unknown[0].Verdict)
}

// TestDimensionVerdictsFillNumericBillingFields 锁定计费维度的数值口径：
// quota 是内部积分、USD 是金额，两者必须分开输出；差额比例必须真实计算，
// 不能留空，也不能把 quota 差额当成美元。
func TestDimensionVerdictsFillNumericBillingFields(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	result := &UpstreamMonitorResult{
		Dimensions: []UpstreamDimension{
			{Key: DimensionBilling, Score: 100, Findings: []string{"charge reconciled"}},
		},
		PriceEvidence: UpstreamMonitorPriceEvidence{
			Observed: true, VerificationStatus: "VERIFIED",
			FreshnessState: "CURRENT_VERIFIED", PricingVersion: "channel-v7",
		},
		Billing: BillingReconciliation{
			Mode: "full_chain", Status: BillingReconMatched,
			Derivation: BillingDerivationIndependent, UterRequestID: "req-9",
			TheoreticalQuota: 500, UterActualQuota: 400, QuotaDelta: -100,
			PricingVersion: "frozen-v3",
		},
	}
	got := buildRuntimeDimensionVerdicts(result)
	require.Len(t, got, 1)
	detail := got[0]

	// 计费维度优先使用同请求快照版本（比渠道行版本更强）。
	assert.Equal(t, "frozen-v3", detail.PriceVersion)
	assert.Equal(t, "500", detail.ExpectedCharge)
	assert.Equal(t, "400", detail.ActualCharge)
	// 500 quota / 500000 = $0.001；400 quota = $0.0008；差额 -$0.0002。
	assert.Equal(t, "0.001000", detail.ExpectedUSD)
	assert.Equal(t, "0.000800", detail.ActualUSD)
	assert.Equal(t, "-0.000200", detail.DifferenceUSD)
	// |−100| / 500 = 0.2000
	assert.Equal(t, "0.2000", detail.DifferenceRatio)

	// 非计费维度用渠道价格行版本填充，且带价格状态供审计。
	result.Dimensions = []UpstreamDimension{{Key: DimensionConnectivity, Score: 100, Findings: []string{"HTTP 200"}}}
	nonBilling := buildRuntimeDimensionVerdicts(result)
	require.Len(t, nonBilling, 1)
	assert.Equal(t, "channel-v7", nonBilling[0].PriceVersion)
	assert.Equal(t, string(model.PriceVerificationVerified), nonBilling[0].PriceStatus)
}

// TestLoadUpstreamMonitorPriceEvidenceReadsPriceRow 覆盖真实价格行读取：
// 版本/状态/来源来自落库事实，读不到行时 Observed=false。
func TestLoadUpstreamMonitorPriceEvidenceReadsPriceRow(t *testing.T) {
	setupMonitorPriceEvidenceDB(t)

	empty := loadUpstreamMonitorPriceEvidence(0, "gpt-a")
	assert.False(t, empty.Observed, "缺少渠道身份时不得伪造价格证据")

	missing := loadUpstreamMonitorPriceEvidence(77, "gpt-a")
	assert.False(t, missing.Observed, "价格行不存在时必须保持未观测")

	row := model.ChannelModelPricing{
		ChannelId: 77, Provider: "test", ModelName: "gpt-a",
		PricingVersion: "v-row-1", PricingStatus: "configured", PricingSource: "manual",
		NormalizedPricing: fmt.Sprintf(`{"currency":"USD","unit":"per_1m_token","verification_status":"NEEDS_REVIEW","freshness_state":"CURRENT_VERIFIED","source":"official"}`),
	}
	require.NoError(t, model.DB.Create(&row).Error)

	evidence := loadUpstreamMonitorPriceEvidence(77, "gpt-a")
	assert.True(t, evidence.Observed)
	assert.Equal(t, "gpt-a", evidence.ModelKey)
	assert.Equal(t, "v-row-1", evidence.PricingVersion)
	assert.Equal(t, "configured", evidence.PricingStatus)
	assert.Equal(t, "manual", evidence.Source)
	assert.Equal(t, "NEEDS_REVIEW", evidence.VerificationStatus)
	assert.Equal(t, "CURRENT_VERIFIED", evidence.FreshnessState)
	assert.Equal(t, model.PriceVerificationNeedsReview, monitorPriceStatus(evidence))
}
