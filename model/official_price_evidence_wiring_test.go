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
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })
}

func officialEvidenceRecord(source, modelName, provider string, inputUSD float64) ChannelOfficialPricingRecord {
	now := time.Now().Unix()
	normalized := fmt.Sprintf(`{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":%q,"fetched_at":%d,"tiers":[{"range_name":"default","input_per_million_usd":%g,"output_per_million_usd":%g}]}`,
		source, now, inputUSD, inputUSD*4)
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
		evidence, ok := view.Evidence[dimension]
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
	input, ok := view.Evidence[DimensionInput]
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
	input, ok := view.Evidence[DimensionInput]
	require.True(t, ok)
	assert.Equal(t, PriceVerificationStale, input.Status)
	assert.False(t, input.IsPublishable(), "STALE 不得作为已验证官方价发布")
	assert.Equal(t, string(PriceVerificationStale), view.VerificationStatus)
}

// VERIFIED 必须在证据完整且在有效期内才授予；缺口 fail-closed，旧快照 STALE。
func TestOfficialEvidenceStatusMatrix(t *testing.T) {
	now := time.Now().Unix()
	cases := []struct {
		name       string
		eligible   bool
		fetchedAt  int64
		modelKey   string
		source     string
		currency   string
		unit       string
		rawHash    string
		normalized string
		want       PriceVerificationStatus
	}{
		{"完整新鲜证据", true, now, "qwen/qwen-plus", "official", "USD", "per_1m_token", "abc123", "1.25", PriceVerificationVerified},
		{"来源不合格", false, now, "qwen/qwen-plus", "official", "USD", "per_1m_token", "abc123", "1.25", PriceVerificationUnverifiedValue},
		{"无抓取时间", true, 0, "qwen/qwen-plus", "official", "USD", "per_1m_token", "abc123", "1.25", PriceVerificationUnverifiedValue},
		{"无模型身份", true, now, "", "official", "USD", "per_1m_token", "abc123", "1.25", PriceVerificationUnverifiedValue},
		{"无来源", true, now, "qwen/qwen-plus", "", "USD", "per_1m_token", "abc123", "1.25", PriceVerificationUnverifiedValue},
		{"无币种", true, now, "qwen/qwen-plus", "official", "", "per_1m_token", "abc123", "1.25", PriceVerificationUnverifiedValue},
		{"无单位", true, now, "qwen/qwen-plus", "official", "USD", "", "abc123", "1.25", PriceVerificationUnverifiedValue},
		{"无原文哈希", true, now, "qwen/qwen-plus", "official", "USD", "per_1m_token", "", "1.25", PriceVerificationUnverifiedValue},
		{"无标准化价", true, now, "qwen/qwen-plus", "official", "USD", "per_1m_token", "abc123", "", PriceVerificationUnverifiedValue},
		{"未来时间", true, now + int64(officialEvidenceClockSkew/time.Second) + 60, "qwen/qwen-plus", "official", "USD", "per_1m_token", "abc123", "1.25", PriceVerificationUnverifiedValue},
		{"超过TTL", true, now - int64(officialEvidenceFreshnessTTL/time.Second) - 60, "qwen/qwen-plus", "official", "USD", "per_1m_token", "abc123", "1.25", PriceVerificationStale},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := officialEvidenceStatus(
				tc.eligible, tc.fetchedAt, tc.modelKey, tc.source,
				tc.currency, tc.unit, tc.rawHash, tc.normalized,
			)
			assert.Equal(t, tc.want, got)
		})
	}
}

// 模型级状态必须按固定优先级收敛，不能由 map 遍历顺序决定。
func TestOfficialEvidenceSetStatusPriority(t *testing.T) {
	base := OfficialPriceEvidence{Status: PriceVerificationVerified}
	needsReview := base
	needsReview.Status = PriceVerificationNeedsReview
	stale := base
	stale.Status = PriceVerificationStale
	unverified := base
	unverified.Status = PriceVerificationUnverifiedValue

	assert.Equal(t, PriceVerificationVerified, officialEvidenceSetStatus(map[OfficialPriceDimension]OfficialPriceEvidence{
		DimensionInput: base, DimensionOutput: base,
	}))
	assert.Equal(t, PriceVerificationStale, officialEvidenceSetStatus(map[OfficialPriceDimension]OfficialPriceEvidence{
		DimensionInput: base, DimensionOutput: stale,
	}))
	assert.Equal(t, PriceVerificationUnverifiedValue, officialEvidenceSetStatus(map[OfficialPriceDimension]OfficialPriceEvidence{
		DimensionInput: base, DimensionOutput: unverified,
	}))
	for i := 0; i < 20; i++ {
		got := officialEvidenceSetStatus(map[OfficialPriceDimension]OfficialPriceEvidence{
			DimensionInput: stale, DimensionOutput: needsReview,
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
	input, ok := view.Evidence[DimensionInput]
	require.True(t, ok)
	assert.Equal(t, PriceVerificationUnverifiedValue, input.Status)
	assert.False(t, input.IsPublishable())
	assert.Equal(t, string(PriceVerificationUnverifiedValue), view.VerificationStatus)
}

// TestOfficialEvidenceFillsProvenanceFields 锁定 §3.3 的来源可复现字段：
// SourceURL/EffectiveFrom 必须来自同步记录，RawValue 必须保留来源精度，
// 不能与标准化值写成同一个字符串。
func TestOfficialEvidenceFillsProvenanceFields(t *testing.T) {
	setupOfficialEvidenceDB(t)
	now := time.Now().Unix()
	until := now + 86400
	normalized := `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":` +
		fmt.Sprint(now) + `,"effective_until":` + fmt.Sprint(until) + `,"tiers":[{"range_name":"default","input_per_million_usd":0.123456789,"output_per_million_usd":0.5}]}`
	record := ChannelOfficialPricingRecord{
		ChannelId: 911, Provider: "test-provider", ModelProvider: "qwen", ModelName: "qwen-provenance",
		Currency: "USD", OfficialPricing: `{"input":0.123456789,"output":0.5}`,
		NormalizedPricing: normalized, Source: "official", FetchedAt: now,
		SourceURL: "https://example.com/pricing", ServiceTier: "standard",
	}
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "qwen-provenance")
	input := view.Evidence[DimensionInput]
	require.NotEmpty(t, input.RawValue)
	assert.Equal(t, "https://example.com/pricing", input.SourceURL, "来源 URL 必须随证据落库")
	assert.Equal(t, now, input.EffectiveFrom, "抓取时间是唯一可证实的生效起点")
	assert.Equal(t, until, input.EffectiveUntil, "来源明示的失效期必须透传到证据链（§3.3）")
	assert.Equal(t, "standard", input.ServiceTier)
	assert.NotEqual(t, input.RawValue, input.NormalizedUSD,
		"RawValue 保留来源精度，NormalizedUSD 是标准化展示值，两者不能相同")
	assert.Equal(t, "0.123456789", input.RawValue)
	assert.Equal(t, "0.123457", input.NormalizedUSD)
}

// TestOfficialEvidenceSeparatesCacheTTLDimensions 证明按 TTL 分档的缓存写入
// 会单独产出 5m/1h/12h 维度；只有默认缓存价时不制造重复维度。
func TestOfficialEvidenceSeparatesCacheTTLDimensions(t *testing.T) {
	setupOfficialEvidenceDB(t)
	now := time.Now().Unix()
	normalized := `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":` +
		fmt.Sprint(now) + `,"tiers":[{"range_name":"default","input_per_million_usd":1,` +
		`"create_cache_per_million_usd":1.25,"create_cache_1h_per_million_usd":2,"create_cache_12h_per_million_usd":3}]}`
	record := ChannelOfficialPricingRecord{
		ChannelId: 911, Provider: "test-provider", ModelProvider: "qwen", ModelName: "qwen-cache-ttl",
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: normalized,
		Source: "official", FetchedAt: now,
	}
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "qwen-cache-ttl")
	assert.Contains(t, view.Evidence, DimensionCacheWrite5m, "有 TTL 分档时默认缓存写入即 5m 档")
	assert.Contains(t, view.Evidence, DimensionCacheWrite1h)
	assert.Contains(t, view.Evidence, DimensionCacheWrite12h)
	assert.Equal(t, "1.25", view.Evidence[DimensionCacheWrite5m].NormalizedUSD)
	assert.Equal(t, "2", view.Evidence[DimensionCacheWrite1h].NormalizedUSD)
	assert.Equal(t, "3", view.Evidence[DimensionCacheWrite12h].NormalizedUSD)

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
	assert.Contains(t, plainView.Evidence, DimensionCacheWrite)
	assert.NotContains(t, plainView.Evidence, DimensionCacheWrite5m,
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
	require.Contains(t, complete.Evidence, DimensionInput)
	require.Contains(t, complete.Evidence, DimensionOutput)

	now := time.Now().Unix()
	inputOnly := ChannelOfficialPricingRecord{
		ChannelId:         911,
		Provider:          "test-provider",
		ModelProvider:     "qwen",
		ModelName:         "qwen-partial",
		Currency:          "USD",
		OfficialPricing:   `{"input":1.25}`,
		NormalizedPricing: fmt.Sprintf(`{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":%d,"tiers":[{"range_name":"default","input_per_million_usd":1.25}]}`, now),
		Source:            "official",
		FetchedAt:         now,
	}
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{inputOnly})
	require.NoError(t, err)

	partial := readOfficialEvidenceView(t, "qwen-partial")
	require.Contains(t, partial.Evidence, DimensionOutput,
		"an input-only sync must not erase the previously verified output dimension")
	assert.Equal(t, PriceVerificationStale, partial.Evidence[DimensionOutput].Status)
	assert.Contains(t, partial.Evidence[DimensionOutput].RawEvidenceRef, "incomplete_batch")
	assert.True(t, partial.NeedsReview, "an incomplete batch must be flagged for review")
	assert.Equal(t, string(PriceVerificationNeedsReview), partial.VerificationStatus)

	var row ChannelModelPricing
	require.NoError(t, DB.Where("channel_id = ? AND model_name = ?", 911, "qwen-partial").First(&row).Error)
	assert.Equal(t, ChannelPricingStatusNeedsReview, row.PricingStatus,
		"an incomplete price batch must not stay billable")
}
