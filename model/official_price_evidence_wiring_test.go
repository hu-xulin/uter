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
package model

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupOfficialEvidenceDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}, &Option{}, &PricingCacheEpochRow{}))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })
}

func officialEvidenceRecord(source, modelName, provider string, inputUSD float64) ChannelOfficialPricingRecord {
	now := time.Now().Unix()
	normalized := fmt.Sprintf(`{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":%q,"fetched_at":%d,"tiers":[{"range_name":"default","input_per_million_usd":%g,"output_per_million_usd":%g,"raw_components":[{"type":"input_token","raw_amount":%g,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":%g},{"type":"output_token","raw_amount":%g,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":%g}]}]}`,
		source, now, inputUSD, inputUSD*4, inputUSD, inputUSD, inputUSD*4, inputUSD*4)
	return ChannelOfficialPricingRecord{
		ChannelId:         911,
		Provider:          "test-provider",
		ModelProvider:     provider,
		ModelName:         modelName,
		Currency:          "USD",
		OfficialPricing:   fmt.Sprintf(`{"input":%g,"output":%g}`, inputUSD, inputUSD*4),
		NormalizedPricing: normalized,
		Source:            source,
		FetchedAt:         now,
	}
}

func readOfficialEvidenceView(t *testing.T, modelName string) ChannelOfficialPricing {
	t.Helper()
	var row ChannelModelPricing
	require.NoError(t, DB.Where("channel_id = ? AND model_name = ?", 911, modelName).First(&row).Error)
	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(row.NormalizedPricing), &view))
	return view
}

// 官方价证据必须保留原始响应与标准化值，且来源标识不得由近似字段伪造。
// 这里按项目真实 Money 精度处理构造 fixture：不假设任何汇率换算，
// 只用超过 6 位小数的金额验证 RawValue 与 NormalizedUSD 不被互相覆盖。
func TestOfficialEvidencePreservesRawAndNormalizedValues(t *testing.T) {
	const raw = `{"currency":"CNY","unit":"per_1m_token","source":"official","fetched_at":1730000000,"tiers":[{"range_name":"default","unit":"per_1m_token","input_per_million_usd":2.5}]}`
	const rawAmount = "0.3500001"
	const normalizedAmount = "0.3500001"
	normalized := fmt.Sprintf(`{"currency":"CNY","normalized_currency":"USD","unit":"per_1m_token","source":"vendor-official","fetched_at":1730000000,"tiers":[{"range_name":"default","unit":"per_1m_token","input_per_million_usd":%s,"raw_components":[{"type":"input_token","raw_amount":2.5,"raw_currency":"CNY","raw_unit":"每百万tokens","source_currency":"CNY","normalized_currency":"USD","normalized_usd":0.3500001,"fx_rate":7.142857142857143,"fx_source":"test-rate","fx_timestamp":1729999900}]}]}`, rawAmount)

	record := ChannelOfficialPricingRecord{
		ChannelId:          100,
		Provider:           "official",
		ModelProvider:      "deepseek",
		ModelName:          "deepseek-test",
		Currency:           "CNY",
		Source:             "vendor-official",
		SourceURL:          "https://vendor.example/pricing",
		SourceDocumentHash: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		FetchedAt:          1730000000,
		OfficialPricing:    raw,
		NormalizedPricing:  normalized,
	}

	applyOfficialPriceEvidence(&record, nil)

	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &view))
	evidence, ok := lookupEvidenceForDimension(view.Evidence, DimensionInput)
	require.True(t, ok)

	require.Equal(t, raw, record.OfficialPricing, "原始响应不得被标准化结果覆盖")
	require.Equal(t, "vendor-official", evidence.SourceType)
	require.Equal(t, "https://vendor.example/pricing", evidence.SourceURL)
	require.Equal(t, "CNY", evidence.RawCurrency)
	require.Equal(t, "2.5", evidence.RawValue, "RawValue must come from the original vendor component")
	require.Equal(t, normalizedAmount, evidence.NormalizedUSD)
	require.Equal(t, "每百万tokens", evidence.RawUnit)
	require.InDelta(t, 7.142857142857143, evidence.FXRate, 0.000000001)
	require.Equal(t, "test-rate", evidence.FXSource)
	require.Equal(t, int64(1729999900), evidence.FXTimestamp)
	require.NotEqual(t, evidence.RawValue, evidence.NormalizedUSD)
	require.Equal(t, ComputeRawHash(raw), evidence.RawHash)
	require.Equal(t, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", evidence.SourceDocumentHash)
	require.Equal(t, evidence.SourceDocumentHash, evidence.SourceVersion, "发布页版本必须使用文档哈希，而不是模型级记录哈希")
	require.NotEqual(t, evidence.RawHash, evidence.SourceDocumentHash, "模型级报价哈希与发布页哈希必须分离")
	require.Empty(t, evidence.SourceRecordID, "无上游真实记录 ID 时不得伪造")
	require.Zero(t, evidence.EffectiveUntil, "来源未声明失效期时不得伪造")
}

// 官方价同步入口必须把逐维证据随 NormalizedPricing 落库，不能只留一个模型级
// verified 标记。
func TestOfficialSyncPersistsPerDimensionEvidence(t *testing.T) {
	setupOfficialEvidenceDB(t)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		officialEvidenceRecord("official", "qwen-evidence", "qwen", 1.25),
	})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "qwen-evidence")
	require.NotEmpty(t, view.Evidence)
	for _, dimension := range []OfficialPriceDimension{DimensionInput, DimensionOutput} {
		evidence, ok := lookupEvidenceForDimension(view.Evidence, dimension)
		require.True(t, ok, "dimension %s must be persisted", dimension)
		assert.True(t, evidence.IsPublishable(), "evidence %s must be publishable", dimension)
		assert.Equal(t, PriceVerificationVerified, evidence.Status)
		assert.NotEmpty(t, evidence.RawHash)
		assert.NotEmpty(t, evidence.NormalizedUSD)
	}
	assert.Equal(t, string(PriceVerificationVerified), view.VerificationStatus)
}

// 两个官方来源对同一维度给出不同标准价时，第二个来源必须被降为 NEEDS_REVIEW，
// 不得按“后写覆盖”或“取平均”发布。
func TestOfficialSyncCrossSourceConflictNeedsReview(t *testing.T) {
	setupOfficialEvidenceDB(t)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		officialEvidenceRecord("official", "qwen-conflict", "qwen", 1.25),
	})
	require.NoError(t, err)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		officialEvidenceRecord("vendor-official", "qwen-conflict", "qwen", 2.5),
	})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "qwen-conflict")
	input, ok := lookupEvidenceForDimension(view.Evidence, DimensionInput)
	require.True(t, ok)
	assert.Equal(t, PriceVerificationNeedsReview, input.Status)
	assert.Contains(t, input.RawEvidenceRef, "consistency=DIFFERENCE")
	assert.Equal(t, string(PriceVerificationNeedsReview), view.VerificationStatus)
	assert.NotEmpty(t, view.ReviewReasons)
	// §3.4：冲突必须同时落到模型级 NeedsReview 位，否则写入路径仍会按
	// configured/official_only 放行，冲突只存在于 JSON 里而不影响发布门禁。
	assert.True(t, view.NeedsReview, "conflicting evidence must set the model-level review flag")
	var row ChannelModelPricing
	require.NoError(t, DB.Where("channel_id = ? AND model_name = ?", 911, "qwen-conflict").First(&row).Error)
	assert.Equal(t, ChannelPricingStatusNeedsReview, row.PricingStatus,
		"a conflicting official price must not stay billable")
	assert.Empty(t, row.InternalPricing, "a conflicting price must not keep an auto sale price")
}

// 超过有效期的官方价只能保留 last-known-good 并标 STALE，不得继续标 VERIFIED。
func TestOfficialSyncMarksExpiredEvidenceStale(t *testing.T) {
	setupOfficialEvidenceDB(t)
	record := officialEvidenceRecord("official", "qwen-expired", "qwen", 1.25)
	record.FetchedAt = time.Now().Add(-officialEvidenceFreshnessTTL - time.Hour).Unix()
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "qwen-expired")
	input, ok := lookupEvidenceForDimension(view.Evidence, DimensionInput)
	require.True(t, ok)
	assert.Equal(t, PriceVerificationStale, input.Status)
	assert.False(t, input.IsPublishable(), "STALE 不得作为已验证官方价发布")
	assert.Equal(t, string(PriceVerificationStale), view.VerificationStatus)
}

// 来源明示的失效时间必须进入完整同步链路：JSON 解析 → 逐维证据 →
// 状态判定 → 模型级状态 → 持久化。不能只改局部判定函数，却让落库数据继续 VERIFIED。
func TestOfficialSyncMarksEffectiveUntilExpiredEvidenceStale(t *testing.T) {
	setupOfficialEvidenceDB(t)

	now := time.Now().Unix()
	effectiveUntil := now - 1

	normalized := fmt.Sprintf(
		`{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":%d,"effective_until":%d,"tiers":[{"range_name":"default","input_per_million_usd":1.25,"output_per_million_usd":5,"raw_components":[{"type":"input_token","raw_amount":1.25,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":1.25},{"type":"output_token","raw_amount":5,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":5}]}]}`,
		now,
		effectiveUntil,
	)

	record := ChannelOfficialPricingRecord{
		ChannelId:          911,
		Provider:           "test-provider",
		ModelProvider:      "qwen",
		ModelName:          "qwen-effective-until-expired",
		Currency:           "USD",
		OfficialPricing:    `{"input":1.25,"output":5}`,
		NormalizedPricing:  normalized,
		Source:             "official",
		FetchedAt:          now,
		SourceURL:          "https://example.com/pricing",
		SourceDocumentHash: "d1e2f3a4b5c6d7e8f90123456789abcd0123456789abcdef0123456789abcdef",
		// 完整的证据链要求来源文档哈希；缺失时新门禁会把状态压成 UNVERIFIED，
		// 掩盖本用例要验证的 effective_until 过期语义。
	}

	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "qwen-effective-until-expired")

	input, ok := lookupEvidenceForDimension(view.Evidence, DimensionInput)
	require.True(t, ok)

	assert.Equal(t, effectiveUntil, input.EffectiveUntil)
	assert.Equal(t, PriceVerificationStale, input.Status)
	assert.False(t, input.IsPublishable())

	assert.Equal(
		t,
		string(PriceVerificationStale),
		view.VerificationStatus,
	)

	assert.Equal(
		t,
		string(PriceFreshnessStale),
		view.FreshnessState,
	)

	output, ok := lookupEvidenceForDimension(view.Evidence, DimensionOutput)
	require.True(t, ok)

	assert.Equal(t, PriceVerificationStale, output.Status)
	assert.False(t, output.IsPublishable())
}

// 来源失效时间到达后，历史已验证版本只能保留为 LAST_KNOWN_GOOD 兜底，
// 不得借历史状态冒充 CURRENT_VERIFIED；逐维证据仍必须是 STALE。
func TestOfficialSyncMarksEffectiveUntilExpiredEvidenceLastKnownGood(t *testing.T) {
	setupOfficialEvidenceDB(t)

	now := time.Now().Unix()
	fetchedAt := now - 120
	buildRecord := func(effectiveUntil int64) ChannelOfficialPricingRecord {
		return ChannelOfficialPricingRecord{
			ChannelId:       911,
			Provider:        "test-provider",
			ModelProvider:   "qwen",
			ModelName:       "qwen-effective-until-lkg",
			Currency:        "USD",
			OfficialPricing: `{"input":1.25,"output":5}`,
			NormalizedPricing: fmt.Sprintf(
				`{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":%d,"effective_until":%d,"tiers":[{"range_name":"default","input_per_million_usd":1.25,"output_per_million_usd":5,"raw_components":[{"type":"input_token","raw_amount":1.25,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":1.25},{"type":"output_token","raw_amount":5,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":5}]}]}`,
				fetchedAt, effectiveUntil),
			Source:    "official",
			FetchedAt: fetchedAt,
		}
	}

	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{buildRecord(now + 3600)})
	require.NoError(t, err)
	fresh := readOfficialEvidenceView(t, "qwen-effective-until-lkg")
	require.Equal(t, string(PriceVerificationVerified), fresh.VerificationStatus)
	require.Equal(t, string(PriceFreshnessCurrentVerified), fresh.FreshnessState)

	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{buildRecord(now - 1)})
	require.NoError(t, err)

	stale := readOfficialEvidenceView(t, "qwen-effective-until-lkg")
	assert.Equal(t, string(PriceVerificationStale), stale.VerificationStatus)
	assert.Equal(t, string(PriceFreshnessLastKnownGood), stale.FreshnessState,
		"来源失效时间到达后，历史可信版本只能作为 LAST_KNOWN_GOOD 兜底")
	assert.NotEqual(t, string(PriceFreshnessCurrentVerified), stale.FreshnessState,
		"来源失效时间到达后不得继续冒充 CURRENT_VERIFIED")
	for _, dimension := range []OfficialPriceDimension{DimensionInput, DimensionOutput} {
		item, ok := lookupEvidenceForDimension(stale.Evidence, dimension)
		require.True(t, ok)
		assert.Equal(t, PriceVerificationStale, item.Status)
		assert.False(t, item.IsPublishable())
	}
}

// VERIFIED 必须在证据完整、时间合法且未过期时才授予；来源有效期与系统 TTL
// 是两个独立门禁，缺口 fail-closed，旧快照 STALE。
func TestOfficialEvidenceStatusMatrix(t *testing.T) {
	now := time.Now().Unix()
	cases := []struct {
		name           string
		eligible       bool
		fetchedAt      int64
		effectiveFrom  int64
		effectiveUntil int64
		modelKey       string
		source         string
		currency       string
		unit           string
		rawHash        string
		normalized     string
		want           PriceVerificationStatus
	}{
		{
			name:           "完整新鲜证据且无来源失效时间",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: 0,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationVerified,
		},
		{
			name:           "完整新鲜证据且来源尚未失效",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: now + 3600,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationVerified,
		},
		{
			name:           "来源未来生效，当前不得发布",
			eligible:       true,
			fetchedAt:      now,
			effectiveFrom:  now + 3600,
			effectiveUntil: 0,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationStale,
		},
		{
			name:           "来源生效时间为负数",
			eligible:       true,
			fetchedAt:      now,
			effectiveFrom:  -1,
			effectiveUntil: 0,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "来源失效时间已经过去",
			eligible:       true,
			fetchedAt:      now - 60,
			effectiveUntil: now - 1,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationStale,
		},
		{
			name:           "来源失效时间恰好等于当前秒",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: now,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationStale,
		},
		{
			name:           "来源失效时间早于抓取时间",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: now - 60,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationStale,
		},
		{
			name:           "来源失效时间为负数",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: -1,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "来源不合格",
			eligible:       false,
			fetchedAt:      now,
			effectiveUntil: now + 3600,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "无抓取时间",
			eligible:       true,
			fetchedAt:      0,
			effectiveUntil: now + 3600,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "无模型身份",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: now + 3600,
			modelKey:       "",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "无来源",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: now + 3600,
			modelKey:       "qwen/qwen-plus",
			source:         "",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "无币种",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: now + 3600,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "无单位",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: now + 3600,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "无原文哈希",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: now + 3600,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "",
			normalized:     "1.25",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "无标准化价",
			eligible:       true,
			fetchedAt:      now,
			effectiveUntil: now + 3600,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "未来时间超过时钟容差",
			eligible:       true,
			fetchedAt:      now + int64(officialEvidenceClockSkew/time.Second) + 60,
			effectiveUntil: 0,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationUnverifiedValue,
		},
		{
			name:           "超过24小时TTL",
			eligible:       true,
			fetchedAt:      now - int64(officialEvidenceFreshnessTTL/time.Second) - 60,
			effectiveUntil: 0,
			modelKey:       "qwen/qwen-plus",
			source:         "official",
			currency:       "USD",
			unit:           "per_1m_token",
			rawHash:        "abc123",
			normalized:     "1.25",
			want:           PriceVerificationStale,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := officialEvidenceStatus(
				tc.eligible,
				tc.fetchedAt,
				tc.effectiveFrom,
				tc.effectiveUntil,
				tc.modelKey,
				tc.source,
				tc.currency,
				tc.unit,
				tc.rawHash,
				tc.normalized,
			)
			assert.Equal(t, tc.want, got)
		})
	}
}

// 模型级状态必须按固定优先级收敛，不能由 map 遍历顺序决定。
func TestOfficialEvidenceSetStatusPriority(t *testing.T) {
	base := publishableEvidence()
	base.EvidenceKey = OfficialEvidenceKeyFromEvidence(base)
	output := base
	output.Dimension = DimensionOutput
	output.EvidenceKey = OfficialEvidenceKeyFromEvidence(output)
	needsReview := output
	needsReview.Status = PriceVerificationNeedsReview
	stale := output
	stale.Status = PriceVerificationStale
	unverified := output
	unverified.Status = PriceVerificationUnverifiedValue
	withOutput := func(item OfficialPriceEvidence) map[string]OfficialPriceEvidence {
		return map[string]OfficialPriceEvidence{base.EvidenceKey: base, item.EvidenceKey: item}
	}

	assert.Equal(t, PriceVerificationVerified, officialEvidenceSetStatus(withOutput(output)))
	assert.Equal(t, PriceVerificationStale, officialEvidenceSetStatus(withOutput(stale)))
	assert.Equal(t, PriceVerificationUnverifiedValue, officialEvidenceSetStatus(withOutput(unverified)))
	for i := 0; i < 20; i++ {
		got := officialEvidenceSetStatus(map[string]OfficialPriceEvidence{
			stale.EvidenceKey: stale, needsReview.EvidenceKey: needsReview,
		})
		assert.Equal(t, PriceVerificationNeedsReview, got)
	}
}

// §5.3：百炼帮助中心价不能把第三方模型提升为官方价证据。
func TestOfficialSyncRejectsBailianThirdPartyEvidence(t *testing.T) {
	setupOfficialEvidenceDB(t)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		officialEvidenceRecord("bailian-channel", "glm-5.3-prime", "aliyun-bailian", 1.25),
	})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "glm-5.3-prime")
	input, ok := lookupEvidenceForDimension(view.Evidence, DimensionInput)
	require.True(t, ok)
	assert.Equal(t, PriceVerificationUnverifiedValue, input.Status)
	assert.False(t, input.IsPublishable())
	assert.Equal(t, string(PriceVerificationUnverifiedValue), view.VerificationStatus)
}

// TestOfficialEvidenceFillsProvenanceFields 锁定 §3.3 的来源可复现字段：
// SourceURL/EffectiveFrom 必须来自同步记录，RawValue 必须保留来源精度；
// USD 原价已经标准化，金额应保持精确，不得为了展示而四舍五入。
func TestOfficialEvidenceFillsProvenanceFields(t *testing.T) {
	setupOfficialEvidenceDB(t)
	now := time.Now().Unix()
	until := now + 86400
	normalized := `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":` +
		fmt.Sprint(now) + `,"effective_until":` + fmt.Sprint(until) + `,"tiers":[{"range_name":"default","input_per_million_usd":0.123456789,"output_per_million_usd":0.5,"raw_components":[{"type":"input_token","raw_amount":0.123456789,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":0.123456789},{"type":"output_token","raw_amount":0.5,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":0.5}]}]}`
	record := ChannelOfficialPricingRecord{
		ChannelId: 911, Provider: "test-provider", ModelProvider: "qwen", ModelName: "qwen-provenance",
		Currency: "USD", OfficialPricing: `{"input":0.123456789,"output":0.5}`,
		NormalizedPricing: normalized, Source: "official", FetchedAt: now,
		SourceURL: "https://example.com/pricing", ServiceTier: "standard",
		SourceDocumentHash: "a1e2f3a4b5c6d7e8f90123456789abcd0123456789abcdef0123456789abcdef",
	}
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "qwen-provenance")
	input := evidenceForDimension(t, view.Evidence, DimensionInput)
	require.NotEmpty(t, input.RawValue)
	assert.Equal(t, "https://example.com/pricing", input.SourceURL, "来源 URL 必须随证据落库")
	assert.Equal(t, int64(0), input.EffectiveFrom,
		"来源未声明 effective_from 时保持 0，抓取时间不得冒充生效时间")
	assert.Equal(t, until, input.EffectiveUntil, "来源明示的失效期必须透传到证据链（§3.3）")
	assert.Equal(t, "standard", input.ServiceTier)
	assert.Equal(t, "0.123456789", input.RawValue)
	assert.Equal(t, "0.123456789", input.NormalizedUSD,
		"USD source amounts are already normalized and must retain exact decimal precision")
}

// TestOfficialEvidenceSeparatesCacheTTLDimensions 证明按 TTL 分档的缓存写入
// 会单独产出 5m/1h/12h 维度；只有默认缓存价时不制造重复维度。
func TestOfficialEvidenceSeparatesCacheTTLDimensions(t *testing.T) {
	setupOfficialEvidenceDB(t)
	now := time.Now().Unix()
	normalized := `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":` +
		fmt.Sprint(now) + `,"tiers":[{"range_name":"default","input_per_million_usd":1,` +
		`"create_cache_per_million_usd":1.25,"create_cache_1h_per_million_usd":2,"create_cache_12h_per_million_usd":3,` +
		`"raw_components":[{"type":"input_token","raw_amount":1,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":1},` +
		`{"type":"cache_creation_5m","raw_amount":1.25,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":1.25},` +
		`{"type":"cache_creation_1h","raw_amount":2,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":2},` +
		`{"type":"cache_creation_12h","raw_amount":3,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":3}]}]}`
	record := ChannelOfficialPricingRecord{
		ChannelId: 911, Provider: "test-provider", ModelProvider: "qwen", ModelName: "qwen-cache-ttl",
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: normalized,
		Source: "official", FetchedAt: now,
	}
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "qwen-cache-ttl")
	assert.True(t, hasEvidenceDimension(view.Evidence, DimensionCacheWrite5m), "有 TTL 分档时默认缓存写入即 5m 档")
	assert.True(t, hasEvidenceDimension(view.Evidence, DimensionCacheWrite1h))
	assert.True(t, hasEvidenceDimension(view.Evidence, DimensionCacheWrite12h))
	assert.Equal(t, "1.25", evidenceForDimension(t, view.Evidence, DimensionCacheWrite5m).NormalizedUSD)
	assert.Equal(t, "2", evidenceForDimension(t, view.Evidence, DimensionCacheWrite1h).NormalizedUSD)
	assert.Equal(t, "3", evidenceForDimension(t, view.Evidence, DimensionCacheWrite12h).NormalizedUSD)

	// 只有默认缓存价时不额外产出 5m，避免同一金额被算作两个维度。
	setupOfficialEvidenceDB(t)
	plain := `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":` +
		fmt.Sprint(now) + `,"tiers":[{"range_name":"default","input_per_million_usd":1,"create_cache_per_million_usd":1.25}]}`
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 911, Provider: "test-provider", ModelProvider: "qwen", ModelName: "qwen-cache-plain",
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: plain, Source: "official", FetchedAt: now,
	}})
	require.NoError(t, err)
	plainView := readOfficialEvidenceView(t, "qwen-cache-plain")
	assert.True(t, hasEvidenceDimension(plainView.Evidence, DimensionCacheWrite))
	assert.False(t, hasEvidenceDimension(plainView.Evidence, DimensionCacheWrite5m),
		"没有 TTL 分档时不得凭空拆出 5m 维度")
}

// TestPartialInputOnlySyncDoesNotPublishIncompleteBatch 覆盖方案 §14「仅 Input
// 更新不发不完整批次」。第二次同步只给出 Input 时，历史 Output 证据不得被
// 静默抹掉并继续按完整官方价发布：保留历史维度但降 STALE，整条记录标
// NEEDS_REVIEW，写入路径据此拒绝自动计费。
func TestPartialInputOnlySyncDoesNotPublishIncompleteBatch(t *testing.T) {
	setupOfficialEvidenceDB(t)

	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		officialEvidenceRecord("official", "qwen-partial", "qwen", 1.25),
	})
	require.NoError(t, err)

	complete := readOfficialEvidenceView(t, "qwen-partial")
	assert.Equal(t, string(PriceVerificationVerified), complete.VerificationStatus)
	require.True(t, hasEvidenceDimension(complete.Evidence, DimensionInput))
	require.True(t, hasEvidenceDimension(complete.Evidence, DimensionOutput))

	now := time.Now().Unix()
	inputOnly := ChannelOfficialPricingRecord{
		ChannelId:         911,
		Provider:          "test-provider",
		ModelProvider:     "qwen",
		ModelName:         "qwen-partial",
		Currency:          "USD",
		OfficialPricing:   `{"input":1.25}`,
		NormalizedPricing: fmt.Sprintf(`{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":%d,"tiers":[{"range_name":"default","input_per_million_usd":1.25,"raw_components":[{"type":"input_token","raw_amount":1.25,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":1.25}]}]}`, now),
		Source:            "official",
		FetchedAt:         now,
	}
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{inputOnly})
	require.NoError(t, err)

	partial := readOfficialEvidenceView(t, "qwen-partial")
	require.True(t, hasEvidenceDimension(partial.Evidence, DimensionOutput),
		"an input-only sync must not erase the previously verified output dimension")
	assert.Equal(t, PriceVerificationStale, evidenceForDimension(t, partial.Evidence, DimensionOutput).Status)
	assert.Contains(t, evidenceForDimension(t, partial.Evidence, DimensionOutput).RawEvidenceRef, "incomplete_batch")
	assert.True(t, partial.NeedsReview, "an incomplete batch must be flagged for review")
	assert.Equal(t, string(PriceVerificationNeedsReview), partial.VerificationStatus)

	var row ChannelModelPricing
	require.NoError(t, DB.Where("channel_id = ? AND model_name = ?", 911, "qwen-partial").First(&row).Error)
	assert.Equal(t, ChannelPricingStatusNeedsReview, row.PricingStatus,
		"an incomplete price batch must not stay billable")
}

// 官方生效时间只能来自来源明确声明的字段；抓取时间只代表观察时间。
func TestOfficialEvidenceUsesOnlySourceDeclaredEffectiveFrom(t *testing.T) {
	now := time.Now().Unix()
	effectiveFrom := now - 3600
	normalized := fmt.Sprintf(
		`{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":%d,"effective_from":%d,"tiers":[{"range_name":"default","input_per_million_usd":1.25,"output_per_million_usd":5}]}`,
		now, effectiveFrom,
	)
	record := ChannelOfficialPricingRecord{
		ChannelId: 911, Provider: "test-provider", ModelProvider: "qwen",
		ModelName: "qwen-effective-from", Currency: "USD",
		OfficialPricing:   `{"input":1.25,"output":5}`,
		NormalizedPricing: normalized, Source: "official",
		FetchedAt: now, SourceURL: "https://vendor.example/pricing",
		SourceDocumentHash: "b1e2f3a4b5c6d7e8f90123456789abcd0123456789abcdef0123456789abcdef",
	}

	applyOfficialPriceEvidence(&record, nil)

	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &view))
	input, ok := lookupEvidenceForDimension(view.Evidence, DimensionInput)
	require.True(t, ok)
	require.Equal(t, effectiveFrom, input.EffectiveFrom)
}

// attestedVendorRecord 复现 2026-12 缺陷 A/B 的真实形态：uterapi 目录行的
// record.Source 是 "uterapi:/api/pricing"（不在官方来源词表里），但同一模型的
// 官方侧金额来自采集链解析的 Anthropic 官网页面，出处断言随本次写入传递。
func attestedVendorRecord(modelName string, origin OfficialReferenceOrigin) ChannelOfficialPricingRecord {
	now := time.Now().Unix()
	normalized := fmt.Sprintf(`{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"https://docs.anthropic.com/en/docs/about-claude/pricing","source_url":"https://docs.anthropic.com/en/docs/about-claude/pricing","fetched_at":%d,"tiers":[{"range_name":"Default","unit":"per_1m_token","input_per_million_usd":3,"output_per_million_usd":15,"raw_components":[{"type":"input_token","raw_amount":3,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":3,"price_source":"uter-official-reference"},{"type":"output_token","raw_amount":15,"raw_currency":"USD","raw_unit":"per_1m_token","normalized_usd":15,"price_source":"uter-official-reference"}]}]}`, now)
	record := ChannelOfficialPricingRecord{
		ChannelId:         1438,
		Provider:          "uterapi",
		ModelProvider:     "anthropic",
		ModelName:         modelName,
		Currency:          "USD",
		OfficialPricing:   `{"model_ratio":1.5,"completion_ratio":5}`,
		NormalizedPricing: normalized,
		Source:            "uterapi:/api/pricing",
		FetchedAt:         now,
		SourceURL:         "https://docs.anthropic.com/en/docs/about-claude/pricing",
	}
	if origin != "" {
		record.OfficialReference = &OfficialReferenceProvenance{
			Origin: origin, SourceID: "anthropic",
			SourceURL:       "https://docs.anthropic.com/en/docs/about-claude/pricing",
			ContentHash:     "e6b3a1c4d2f50718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90",
			FetchedAt:       now - 60,
			AbsoluteAmounts: true,
		}
	}
	return record
}

// 缺陷 B 修复：资格判定必须由写入期出处断言给出，而不是从落库 JSON 的来源名
// 反推。断言成立 ⇒ VERIFIED，且内容版本用厂商文档哈希，上游响应哈希另留痕。
func TestOfficialEvidenceUsesWriteTimeVendorAttestation(t *testing.T) {
	record := attestedVendorRecord("Claude-Basic", OfficialReferenceVendorPage)
	applyOfficialPriceEvidence(&record, nil)

	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &view))
	input := evidenceForDimension(t, view.Evidence, DimensionInput)
	assert.Equal(t, PriceVerificationVerified, input.Status,
		"厂商页面出处断言成立时不得再因 record.Source 不是官方词表而永久 UNVERIFIED")
	assert.Equal(t, officialVendorPageEvidenceSourceType, input.SourceType)
	assert.Equal(t, "https://docs.anthropic.com/en/docs/about-claude/pricing", input.SourceURL)
	assert.Equal(t, record.OfficialReference.ContentHash, input.SourceDocumentHash,
		"厂商文档哈希写入 SourceDocumentHash，而不是网关响应体哈希")
	assert.Equal(t, input.SourceDocumentHash, input.SourceVersion,
		"来源内容版本必须取自厂商文档哈希")
	assert.Equal(t, ComputeRawHash(record.OfficialPricing), input.RawHash,
		"RawHash 仍标识上游报价记录，两种哈希语义不得互相冒充")
	assert.Equal(t, record.OfficialReference.FetchedAt, input.FetchedAt)
	assert.Contains(t, input.RawEvidenceRef, officialVendorPageEvidenceSourceType)
	assert.Contains(t, input.RawEvidenceRef, "upstream:"+ComputeRawHash(record.OfficialPricing)[:12])
	assert.Equal(t, string(PriceVerificationVerified), view.VerificationStatus)
	assert.Equal(t, string(PriceFreshnessCurrentVerified), view.FreshnessState)
	assert.False(t, view.NeedsReview)
}

// 出处断言缺失时行为必须与今天完全一致（fail-closed）：落库 JSON 里已经写着
// OFFICIAL_LIST 和厂商 URL 也不作数，客户端与历史行都不能自我申报官方身份。
func TestOfficialEvidenceWithoutAttestationStaysUnverified(t *testing.T) {
	record := attestedVendorRecord("Claude-Basic", "")
	applyOfficialPriceEvidence(&record, nil)

	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &view))
	input := evidenceForDimension(t, view.Evidence, DimensionInput)
	assert.Equal(t, PriceVerificationUnverifiedValue, input.Status)
	assert.Equal(t, "uterapi:/api/pricing", input.SourceType, "无断言时沿用既有来源标签")
	assert.Equal(t, ComputeRawHash(record.OfficialPricing), input.RawHash)
	assert.Equal(t, string(PriceVerificationUnverifiedValue), view.VerificationStatus)
}

// 第三方汇编（models.dev / LiteLLM）的出处断言不能授予厂商身份。
func TestOfficialEvidenceAggregateAttestationStaysUnverified(t *testing.T) {
	record := attestedVendorRecord("Claude-Basic", OfficialReferenceAggregate)
	applyOfficialPriceEvidence(&record, nil)

	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &view))
	input := evidenceForDimension(t, view.Evidence, DimensionInput)
	assert.Equal(t, PriceVerificationUnverifiedValue, input.Status,
		"H1：汇编来源即使带绝对金额也不是一手厂商标价")
	assert.Equal(t, "uterapi:/api/pricing", input.SourceType)
}

// §9.2 冷缓存保护：参考链过期导致本次没有出处断言时，已验证且金额未变的档位
// 降为 STALE（last-known-good），不得退回 UNVERIFIED；金额变化则必须退回。
func TestOfficialEvidenceColdWriteKeepsLastKnownGood(t *testing.T) {
	fresh := attestedVendorRecord("Claude-Basic", OfficialReferenceVendorPage)
	applyOfficialPriceEvidence(&fresh, nil)
	var verifiedView ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(fresh.NormalizedPricing), &verifiedView))
	require.Equal(t, string(PriceVerificationVerified), verifiedView.VerificationStatus)

	existing := &ChannelModelPricing{ChannelId: 1438, ModelName: "Claude-Basic", NormalizedPricing: fresh.NormalizedPricing}

	cold := attestedVendorRecord("Claude-Basic", "")
	cold.NormalizedPricing = fresh.NormalizedPricing
	applyOfficialPriceEvidence(&cold, existing)
	var coldView ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(cold.NormalizedPricing), &coldView))
	input := evidenceForDimension(t, coldView.Evidence, DimensionInput)
	assert.Equal(t, PriceVerificationStale, input.Status, "无新证据但金额一致时保留 last-known-good")
	assert.Contains(t, input.RawEvidenceRef, "cold_reference_last_known_good")
	assert.False(t, coldView.NeedsReview, "冷缓存不是冲突，不应触发人工复核")
	assert.Equal(t, string(PriceFreshnessLastKnownGood), coldView.FreshnessState)

	changed := attestedVendorRecord("Claude-Basic", "")
	changed.NormalizedPricing = strings.Replace(fresh.NormalizedPricing,
		`"input_per_million_usd":3`, `"input_per_million_usd":9`, 1)
	applyOfficialPriceEvidence(&changed, existing)
	var changedView ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(changed.NormalizedPricing), &changedView))
	changedInput := evidenceForDimension(t, changedView.Evidence, DimensionInput)
	assert.Equal(t, PriceVerificationNeedsReview, changedInput.Status,
		"金额变化且本次没有出处：既不能沿用历史 VERIFIED，也不能静默换成新数，必须进人工仲裁")
}

// 跨币种记录缺少逐维原始组件时，不能把标准化 USD 金额冒充原始币种金额。
func TestCrossCurrencyOfficialEvidenceRequiresRawComponent(t *testing.T) {
	now := time.Now().Unix()
	normalized := fmt.Sprintf(`{"currency":"CNY","normalized_currency":"USD","unit":"per_1m_token","source":"official","fetched_at":%d,"tiers":[{"range_name":"default","input_per_million_usd":0.35}]}`, now)
	record := ChannelOfficialPricingRecord{
		ChannelId: 912, Provider: "test-provider", ModelProvider: "qwen",
		ModelName: "qwen-missing-raw-component", Currency: "CNY",
		OfficialPricing:   `{"input":2.5,"currency":"CNY"}`,
		NormalizedPricing: normalized, Source: "official", FetchedAt: now,
	}
	applyOfficialPriceEvidence(&record, nil)
	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &view))
	ev, ok := lookupEvidenceForDimension(view.Evidence, DimensionInput)
	// A cross-currency normalized price with no raw component is kept as an
	// UNVERIFIED evidence row for cold-write conflict detection, but it must
	// never become publishable or acquire a fabricated raw amount.
	require.True(t, ok, "the unverified row must be retained for conflict detection")
	assert.Equal(t, PriceVerificationUnverifiedValue, ev.Status)
	assert.Empty(t, ev.RawValue, "no raw amount may be fabricated from a normalized cross-currency price")
	assert.False(t, ev.IsPublishable())
}

func TestOfficialEvidenceWithSourceURLRequiresDocumentHash(t *testing.T) {
	setupOfficialEvidenceDB(t)
	record := officialEvidenceRecord("official", "qwen-source-hash-missing", "qwen", 1.25)
	record.SourceURL = "https://vendor.example/pricing"
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	view := readOfficialEvidenceView(t, "qwen-source-hash-missing")
	ev, ok := lookupEvidenceForDimension(view.Evidence, DimensionInput)
	// The row is retained UNVERIFIED for conflict detection, but a source URL
	// with no document hash must never be publishable as raw-price evidence.
	require.True(t, ok, "the unverified row must be retained for conflict detection")
	assert.Equal(t, PriceVerificationUnverifiedValue, ev.Status)
	assert.False(t, ev.IsPublishable())
	assert.Equal(t, string(PriceVerificationUnverifiedValue), view.VerificationStatus,
		"a source URL without the source document hash must remain unverified")
}

// Vendor per-unit dimensions must use their matching raw source component.
// Falling back to the normalized amount would lose the published unit (e.g.
// 每张) and falsely claim it was the original quote.
func TestOfficialEvidencePerUnitUsesRawComponent(t *testing.T) {
	now := time.Now().Unix()
	docHash := strings.Repeat("a", 64)
	amount := MoneyFromFloat(0.2)
	rawComponent := ChannelPricingRawComponent{
		Type: "image_output", Name: "image output",
		RawAmount: amount, RawCurrency: "USD", RawUnit: "每张",
		SourceCurrency: "USD", NormalizedCurrency: "USD",
		NormalizedUSD: amount, PriceSource: "bailian-channel",
	}
	record := &ChannelOfficialPricingRecord{
		ModelProvider: "qwen", ModelName: "qwen-image",
		Currency: "USD", Source: "bailian-channel",
		SourceURL:          "https://vendor.example/pricing",
		SourceDocumentHash: docHash, FetchedAt: now,
		OfficialPricing: `{"image_output":"0.2"}`,
		OfficialReference: &OfficialReferenceProvenance{
			Origin: OfficialReferenceVendorPage, SourceID: "qwen",
			SourceURL: "https://vendor.example/pricing", ContentHash: docHash,
			FetchedAt: now, AbsoluteAmounts: true,
		},
	}
	view := ChannelOfficialPricing{
		Currency: "USD", NormalizedCurrency: "USD",
		PriceKind: "OFFICIAL_LIST", Source: "bailian-channel",
		Tiers: []ChannelPricingTier{{
			RangeName: "default", Unit: "per_image",
			PerUnitUSD: &amount, RawComponents: []ChannelPricingRawComponent{rawComponent},
		}},
	}
	evidence := buildOfficialPriceEvidence(record, view, true)
	perImage, ok := lookupEvidenceForDimension(evidence, DimensionPerImage)
	require.True(t, ok, "per-image tier must create dimension evidence")
	require.Equal(t, "0.2", perImage.RawValue)
	require.Equal(t, "USD", perImage.RawCurrency)
	require.Equal(t, "每张", perImage.RawUnit)
	require.True(t, perImage.IsPublishable())
}

// If a row has raw components but none matches a normalized dimension, the
// builder must omit that dimension rather than reverse-engineer a fake raw
// amount/unit from the already-normalized tier.
func TestOfficialEvidenceDoesNotFallbackWhenRawComponentDoesNotMatchDimension(t *testing.T) {
	now := time.Now().Unix()
	docHash := strings.Repeat("b", 64)
	input := MoneyFromFloat(1)
	cache := MoneyFromFloat(0.5)
	record := &ChannelOfficialPricingRecord{
		ModelProvider: "qwen", ModelName: "qwen-cache-test",
		Currency: "USD", Source: "bailian-channel",
		SourceURL:          "https://vendor.example/pricing",
		SourceDocumentHash: docHash, FetchedAt: now,
		OfficialPricing: `{"input":"1","cache":"0.5"}`,
		OfficialReference: &OfficialReferenceProvenance{
			Origin: OfficialReferenceVendorPage, SourceID: "qwen",
			SourceURL: "https://vendor.example/pricing", ContentHash: docHash,
			FetchedAt: now, AbsoluteAmounts: true,
		},
	}
	view := ChannelOfficialPricing{
		Currency: "USD", NormalizedCurrency: "USD",
		PriceKind: "OFFICIAL_LIST", Source: "bailian-channel",
		Tiers: []ChannelPricingTier{{
			RangeName: "default", Unit: "per_1m_tokens",
			InputPerMillionUSD: &input, CachePerMillionUSD: &cache,
			RawComponents: []ChannelPricingRawComponent{{
				Type: "input_token_cache_read", RawAmount: cache,
				RawCurrency: "USD", RawUnit: "每百万tokens",
				SourceCurrency: "USD", NormalizedCurrency: "USD",
				NormalizedUSD: cache, PriceSource: "bailian-channel",
			}},
		}},
	}
	evidence := buildOfficialPriceEvidence(record, view, true)
	inputEvidence, inputOK := lookupEvidenceForDimension(evidence, DimensionInput)
	// A raw-component-less input dimension may be retained as an UNVERIFIED row
	// for conflict detection, but the normalized input amount must never be
	// promoted into its raw value.
	if inputOK {
		assert.Equal(t, PriceVerificationUnverifiedValue, inputEvidence.Status)
		assert.Empty(t, inputEvidence.RawValue,
			"normalized input price cannot be used as a substitute for missing raw input evidence")
		assert.False(t, inputEvidence.IsPublishable())
	}
	cacheEvidence, cacheOK := lookupEvidenceForDimension(evidence, DimensionCacheRead)
	require.True(t, cacheOK)
	require.Equal(t, "0.5", cacheEvidence.RawValue)
}

// When implicit and explicit cache-read rows normalize to the same amount,
// evidence must still follow the executable implicit row, not response order.
func TestOfficialEvidenceCacheReadPrefersImplicitRawComponent(t *testing.T) {
	amount := MoneyFromFloat(0.5)
	tier := ChannelPricingTier{
		RawComponents: []ChannelPricingRawComponent{
			{
				Type: "input_token_cache_read", RawAmount: MoneyFromFloat(3.6),
				RawCurrency: "CNY", RawUnit: "元/百万",
				NormalizedCurrency: "USD", NormalizedUSD: amount,
			},
			{
				Type: "input_token_cache", RawAmount: amount,
				RawCurrency: "USD", RawUnit: "每百万tokens",
				NormalizedCurrency: "USD", NormalizedUSD: amount,
			},
		},
	}
	selected := rawComponentForOfficialDimension(tier, DimensionCacheRead, &amount)
	require.NotNil(t, selected)
	require.Equal(t, "input_token_cache", selected.Type)
	require.Equal(t, "0.5", selected.RawAmount.String())
}

// Two raw rows that normalize to the same amount but disagree on original
// currency/amount are ambiguous provenance; response order must not choose one.
func TestOfficialEvidenceRejectsAmbiguousRawComponentMatch(t *testing.T) {
	amount := MoneyFromFloat(0.5)
	tier := ChannelPricingTier{
		RawComponents: []ChannelPricingRawComponent{
			{
				Type: "input_token", RawAmount: MoneyFromFloat(0.5),
				RawCurrency: "USD", RawUnit: "每百万tokens",
				NormalizedCurrency: "USD", NormalizedUSD: amount,
			},
			{
				Type: "input_token", RawAmount: MoneyFromFloat(3.6),
				RawCurrency: "CNY", RawUnit: "每百万tokens",
				SourceCurrency: "CNY", NormalizedCurrency: "USD",
				NormalizedUSD: amount, FXRate: 7.2,
				FXSource: "system:USDExchangeRate", FXTimestamp: 1730000000,
			},
		},
	}
	require.Nil(t, rawComponentForOfficialDimension(tier, DimensionInput, &amount),
		"conflicting raw evidence must not be selected by response order")
}

// Cache creation/write component names contain "input_token_cache" but are
// not cache-read evidence. Dimension matching must be semantic, not substring-only.
func TestOfficialEvidenceCacheWriteComponentCannotMatchCacheRead(t *testing.T) {
	write := ChannelPricingRawComponent{
		Type:        "input_token_cache_creation",
		RawAmount:   MoneyFromFloat(2.5),
		RawCurrency: "CNY",
		RawUnit:     "元/百万tokens",
	}
	require.False(t, officialRawComponentMatchesDimension(write, DimensionCacheRead))
	require.True(t, officialRawComponentMatchesDimension(write, DimensionCacheWrite))
}

func TestOfficialPriceEvidenceCurrentHonorsEffectiveWindow(t *testing.T) {
	now := time.Now().Unix()
	record := attestedVendorRecord("effective-window", OfficialReferenceVendorPage)
	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &view))
	view.Reference = record.OfficialReference
	view.PriceKind = "OFFICIAL_LIST"
	view.VerificationStatus = "VERIFIED"
	view.FreshnessState = "CURRENT_VERIFIED"

	view.EffectiveFrom = now + 3600
	require.False(t, officialPriceEvidenceCurrent(view), "future effective prices must not be current")
	view.EffectiveFrom = 0
	view.EffectiveUntil = now - 1
	require.False(t, officialPriceEvidenceCurrent(view), "expired effective prices must not be current")
	view.EffectiveUntil = 0
	require.True(t, officialPriceEvidenceCurrent(view), "a currently effective verified vendor page remains eligible")
}

func TestOfficialEvidenceDoesNotSynthesizeRawQuoteFromNormalizedValue(t *testing.T) {
	now := time.Now().Unix()
	record := &ChannelOfficialPricingRecord{
		ChannelId: 99, ModelName: "legacy-no-raw-quote",
		Source: "official", FetchedAt: now,
		OfficialPricing:   `{"input":1.25}`,
		NormalizedPricing: `{"price_kind":"OFFICIAL_LIST","currency":"USD","unit":"per_1m_token","source":"official","fetched_at":` + strconv.FormatInt(now, 10) + `,"tiers":[{"range_name":"default","input_per_million_usd":1.25}]}`,
	}
	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &view))
	evidence := buildOfficialPriceEvidence(record, view, officialEvidenceSourceEligible(record, view))
	var input *OfficialPriceEvidence
	for _, item := range evidence {
		if item.Dimension == DimensionInput {
			copy := item
			input = &copy
			break
		}
	}
	require.NotNil(t, input)
	assert.Empty(t, input.RawValue, "normalized USD must never be copied into raw quote evidence")
	assert.Empty(t, input.RawCurrency)
	assert.Empty(t, input.RawUnit)
	assert.Equal(t, PriceVerificationUnverifiedValue, input.Status)
	assert.False(t, input.IsPublishable())
}

// Thinking-cache TTL rows must never be attached to normal cache-write evidence.
func TestOfficialEvidenceDoesNotMixThinkingCacheTTL(t *testing.T) {
	for _, tc := range []struct {
		rawType   string
		dimension OfficialPriceDimension
	}{
		{"thinking_input_token_cache_creation_1h", DimensionCacheWrite1h},
		{"thinking_input_token_cache_creation_12h", DimensionCacheWrite12h},
	} {
		t.Run(tc.rawType, func(t *testing.T) {
			component := ChannelPricingRawComponent{
				Type: tc.rawType, RawAmount: MoneyFromFloat(4),
				RawCurrency: "USD", RawUnit: "每百万tokens",
				NormalizedCurrency: "USD", NormalizedUSD: MoneyFromFloat(4),
			}
			assert.False(t, officialRawComponentMatchesDimension(component, tc.dimension),
				"thinking cache price must not be presented as a normal cache TTL price")
		})
	}
}

// An upstream that publishes only 1h cache creation must not create a
// fabricated 5m evidence dimension from the executable fallback field.
func TestOfficialEvidenceDoesNotInventFiveMinuteCacheFromOneHourFallback(t *testing.T) {
	now := time.Now().Unix()
	docHash := strings.Repeat("c", 64)
	amount := MoneyFromFloat(20)
	raw := ChannelPricingRawComponent{
		Type: "input_token_cache_creation_1h", RawAmount: amount,
		RawCurrency: "USD", RawUnit: "每百万tokens",
		SourceCurrency: "USD", NormalizedCurrency: "USD",
		NormalizedUSD: amount, PriceSource: "bailian-channel",
	}
	record := &ChannelOfficialPricingRecord{
		ModelProvider: "qwen", ModelName: "qwen-cache-1h-only",
		Currency: "USD", Source: "bailian-channel",
		SourceURL:          "https://vendor.example/pricing",
		SourceDocumentHash: docHash, FetchedAt: now,
		OfficialPricing: `{"cache_creation_1h":"20"}`,
		OfficialReference: &OfficialReferenceProvenance{
			Origin: OfficialReferenceVendorPage, SourceID: "qwen",
			SourceURL: "https://vendor.example/pricing", ContentHash: docHash,
			FetchedAt: now, AbsoluteAmounts: true,
		},
	}
	view := ChannelOfficialPricing{
		Currency: "USD", NormalizedCurrency: "USD",
		PriceKind: "OFFICIAL_LIST", Source: "bailian-channel",
		Tiers: []ChannelPricingTier{{
			RangeName: "default", Unit: "per_1m_tokens",
			CreateCachePerMillionUSD:   &amount,
			CreateCache1hPerMillionUSD: &amount,
			RawComponents:              []ChannelPricingRawComponent{raw},
		}},
	}
	evidence := buildOfficialPriceEvidence(record, view, true)
	defaultWrite, ok := lookupEvidenceForDimension(evidence, DimensionCacheWrite)
	require.True(t, ok)
	require.Equal(t, "20", defaultWrite.RawValue)
	require.Equal(t, "input_token_cache_creation_1h", raw.Type)
	oneHour, ok := lookupEvidenceForDimension(evidence, DimensionCacheWrite1h)
	require.True(t, ok)
	require.Equal(t, "20", oneHour.RawValue)
	_, fiveMinuteExists := lookupEvidenceForDimension(evidence, DimensionCacheWrite5m)
	require.False(t, fiveMinuteExists, "a 1h-only quote must never be relabeled as 5m")
}

// The evidence layer must cover every distinct billable tier field. These raw
// type names are emitted by the upstream parsers and must not disappear merely
// because the model also has ordinary input/output prices.
func TestOfficialEvidenceRawDimensionCoverage(t *testing.T) {
	cases := []struct {
		name      string
		rawType   string
		rawUnit   string
		dimension OfficialPriceDimension
	}{
		{"vision input", "vision_input_token", "每百万tokens", DimensionImageInput},
		{"image cache", "image_token_cache", "每百万tokens", DimensionImageCache},
		{"thinking input", "thinking_input_token", "每百万tokens", DimensionThinkingInput},
		{"thinking output", "thinking_output_token", "每百万tokens", DimensionThinkingOutput},
		{"thinking cache read", "thinking_input_token_cache_read", "每百万tokens", DimensionThinkingCacheRead},
		{"thinking cache write", "thinking_input_token_cache_creation_5m", "每百万tokens", DimensionThinkingCacheWrite},
		{"thinking vision input", "thinking_vision_input_token", "每百万tokens", DimensionThinkingImageInput},
		{"multi input output", "multiin_text_output_token", "每百万tokens", DimensionMultiInputOutput},
		{"thinking multi input output", "thinking_multiin_text_output_token", "每百万tokens", DimensionThinkingMultiOutput},
		{"per minute", "per_minute", "每分钟", DimensionPerMinute},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			component := ChannelPricingRawComponent{
				Type: tc.rawType, RawAmount: MoneyFromFloat(1),
				RawCurrency: "USD", RawUnit: tc.rawUnit,
				NormalizedCurrency: "USD", NormalizedUSD: MoneyFromFloat(1),
			}
			assert.True(t, officialRawComponentMatchesDimension(component, tc.dimension),
				"raw component %q must map to %s", tc.rawType, tc.dimension)
		})
	}

	// Thinking-specific price rows must not be selected as ordinary input/output
	// or image-input evidence when their normalized amounts happen to be equal.
	assert.False(t, officialRawComponentMatchesDimension(ChannelPricingRawComponent{Type: "thinking_input_token"}, DimensionInput))
	assert.False(t, officialRawComponentMatchesDimension(ChannelPricingRawComponent{Type: "thinking_output_token"}, DimensionOutput))
	assert.False(t, officialRawComponentMatchesDimension(ChannelPricingRawComponent{Type: "thinking_vision_input_token"}, DimensionImageInput))
}

// A source that publishes only 5m cache creation still has an explicit TTL
// dimension. It must not disappear merely because no 1h/12h sibling exists.
func TestOfficialEvidencePreservesSoleFiveMinuteCacheWrite(t *testing.T) {
	now := time.Now().Unix()
	docHash := strings.Repeat("c", 64)
	amount := MoneyFromFloat(0.5)
	record := &ChannelOfficialPricingRecord{
		ModelProvider: "qwen", ModelName: "qwen-cache-5m-only",
		Currency: "USD", Source: "bailian-channel",
		SourceURL:          "https://vendor.example/pricing",
		SourceDocumentHash: docHash, FetchedAt: now,
		OfficialPricing: `{"cache_creation_5m":"0.5"}`,
		OfficialReference: &OfficialReferenceProvenance{
			Origin: OfficialReferenceVendorPage, SourceID: "qwen",
			SourceURL: "https://vendor.example/pricing", ContentHash: docHash,
			FetchedAt: now, AbsoluteAmounts: true,
		},
	}
	view := ChannelOfficialPricing{
		Currency: "USD", NormalizedCurrency: "USD",
		Unit: "per_1m_token", PriceKind: "OFFICIAL_LIST",
		Source: "bailian-channel",
		Tiers: []ChannelPricingTier{{
			RangeName: "default", Unit: "per_1m_token",
			CreateCachePerMillionUSD: &amount,
			RawComponents: []ChannelPricingRawComponent{{
				Type:      "input_token_cache_creation_5m",
				RawAmount: amount, RawCurrency: "USD",
				RawUnit: "每百万tokens", SourceCurrency: "USD",
				NormalizedCurrency: "USD", NormalizedUSD: amount,
			}},
		}},
	}
	evidence := buildOfficialPriceEvidence(record, view, true)
	cache5m, ok := lookupEvidenceForDimension(evidence, DimensionCacheWrite5m)
	require.True(t, ok, "a sole 5m quote must produce the explicit 5m dimension")
	require.Equal(t, "0.5", cache5m.RawValue)
	require.Equal(t, "USD", cache5m.RawCurrency)
	require.Equal(t, "每百万tokens", cache5m.RawUnit)
	require.True(t, cache5m.IsPublishable())
}
