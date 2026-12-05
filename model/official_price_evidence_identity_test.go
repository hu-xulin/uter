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
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// evidenceForDimension / hasEvidenceDimension 是测试辅助：生产主存储按
// EvidenceKey 索引，旧断言按维度表达意图时通过这两个函数查找，不更改断言。
func evidenceForDimension(t *testing.T, evidence map[string]OfficialPriceEvidence, dimension OfficialPriceDimension) OfficialPriceEvidence {
	t.Helper()
	item, ok := firstEvidenceForDimension(evidence, dimension)
	require.True(t, ok, "evidence for dimension %s must exist", dimension)
	return item
}

func hasEvidenceDimension(evidence map[string]OfficialPriceEvidence, dimension OfficialPriceDimension) bool {
	_, ok := firstEvidenceForDimension(evidence, dimension)
	return ok
}

func lookupEvidenceForDimension(evidence map[string]OfficialPriceEvidence, dimension OfficialPriceDimension) (OfficialPriceEvidence, bool) {
	return firstEvidenceForDimension(evidence, dimension)
}

// tiersWithRawComponents backfills per-dimension raw_components for fixture
// tiers that only carry normalized amounts. Production evidence status requires
// a matching raw component (currency/unit/amount) before a dimension can be
// VERIFIED; these fixtures predate that contract. Tests that intentionally
// exercise a missing/mismatched raw component pass tiers that already contain
// raw_components and are left untouched.
func tiersWithRawComponents(tiersJSON string) string {
	var tiers []map[string]any
	if err := json.Unmarshal([]byte(tiersJSON), &tiers); err != nil {
		return tiersJSON
	}
	// field -> raw component type; only the normalized USD amount is present in
	// the fixture, so the raw amount is the same USD figure.
	fields := []struct{ field, compType string }{
		{"input_per_million_usd", "input_token"},
		{"output_per_million_usd", "output_token"},
		{"cache_per_million_usd", "input_token_cache"},
		{"create_cache_per_million_usd", "input_token_cache_creation"},
	}
	for i := range tiers {
		tier := tiers[i]
		if _, exists := tier["raw_components"]; exists {
			continue
		}
		unit := "per_1m_token"
		if u, ok := tier["unit"].(string); ok && strings.TrimSpace(u) != "" {
			unit = u
		}
		components := make([]map[string]any, 0, len(fields))
		for _, f := range fields {
			amount, ok := tier[f.field]
			if !ok || amount == nil {
				continue
			}
			components = append(components, map[string]any{
				"type": f.compType, "raw_amount": amount,
				"raw_currency": "USD", "raw_unit": unit,
				"normalized_usd": amount,
			})
		}
		// Per-second/minute/image/call tiers carry a single per_unit_usd.
		if amount, ok := tier["per_unit_usd"]; ok && amount != nil {
			compType := "per_call"
			switch strings.ToLower(strings.TrimSpace(unit)) {
			case "per_second":
				compType = "per_second"
			case "per_minute":
				compType = "per_minute"
			case "per_image":
				compType = "per_image"
			}
			components = append(components, map[string]any{
				"type": compType, "raw_amount": amount,
				"raw_currency": "USD", "raw_unit": unit,
				"normalized_usd": amount,
			})
		}
		if len(components) == 0 {
			continue
		}
		tier["raw_components"] = components
	}
	out, err := json.Marshal(tiers)
	if err != nil {
		return tiersJSON
	}
	return string(out)
}

func officialIdentityRecord(modelName string, tiersJSON string, now int64) ChannelOfficialPricingRecord {
	return ChannelOfficialPricingRecord{
		ChannelId:         911,
		Provider:          "test-provider",
		ModelProvider:     "qwen",
		ModelName:         modelName,
		Currency:          "USD",
		OfficialPricing:   `{"source":"official"}`,
		NormalizedPricing: `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":` + fmt.Sprint(now) + `,"tiers":` + tiersWithRawComponents(tiersJSON) + `}`,
		Source:            "official",
		FetchedAt:         now,
	}
}

// §10.1：同一维度的多个档位必须全部保留，不能因共享 Dimension 键互相覆盖。
func TestOfficialEvidenceMultipleTiersAllPreserved(t *testing.T) {
	now := time.Now().Unix()
	record := officialIdentityRecord("qwen-multi-tier",
		`[{"range_name":"0-1k","min_input_tokens":0,"max_input_tokens":1000,"input_per_million_usd":1,"output_per_million_usd":2},`+
			`{"range_name":"1k+","min_input_tokens":1000,"max_input_tokens":0,"input_per_million_usd":3,"output_per_million_usd":6}]`, now)
	applyOfficialPriceEvidence(&record, nil)

	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &view))
	inputs := evidenceKeysForDimension(view.Evidence, DimensionInput)
	require.Len(t, inputs, 2, "同一维度的两个档位必须各自独立保存")
	assert.Len(t, evidenceKeysForDimension(view.Evidence, DimensionOutput), 2)

	byTier := map[string]string{}
	for _, key := range inputs {
		item := view.Evidence[key]
		assert.Equal(t, key, item.EvidenceKey)
		assert.NotEmpty(t, item.BillingUnit)
		byTier[item.TierKey] = item.NormalizedUSD
	}
	assert.Equal(t, "1", byTier["0-1k"])
	assert.Equal(t, "3", byTier["1k+"])
	assert.Equal(t, PriceVerificationVerified, officialEvidenceSetStatus(view.Evidence))
}

// §10.1：同一身份的价格更新不改变 EvidenceKey；金额与抓取时间不参与身份。
func TestOfficialEvidenceKeyStableAcrossPriceAndFetchTimeChange(t *testing.T) {
	now := time.Now().Unix()
	first := officialIdentityRecord("qwen-key-stable", `[{"range_name":"default","input_per_million_usd":1}]`, now)
	applyOfficialPriceEvidence(&first, nil)
	var before ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(first.NormalizedPricing), &before))
	oldKeys := evidenceKeysForDimension(before.Evidence, DimensionInput)
	require.Len(t, oldKeys, 1)

	second := officialIdentityRecord("qwen-key-stable", `[{"range_name":"default","input_per_million_usd":9.5}]`, now-120)
	applyOfficialPriceEvidence(&second, &ChannelModelPricing{NormalizedPricing: first.NormalizedPricing})
	var after ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(second.NormalizedPricing), &after))
	newKeys := evidenceKeysForDimension(after.Evidence, DimensionInput)
	assert.Equal(t, oldKeys, newKeys, "价格与抓取时间变化不得改变证据身份")
	assert.Equal(t, "9.5", after.Evidence[newKeys[0]].NormalizedUSD)
}

// §10.2/§10.3：不同档位边界、Region、Deployment、ServiceTier 与条件键
// 生成不同身份，不能互相覆盖，也不能互相证明。
func TestOfficialEvidenceIdentityFieldsNeverMerge(t *testing.T) {
	modelKey := "qwen/identity"
	dimension := DimensionInput

	key := func(tierKey, region, deployment, serviceTier, condition string) string {
		return OfficialEvidenceKey(modelKey, dimension, tierKey, "", "", "per_1m_token", region, deployment, serviceTier, condition)
	}
	baseline := key("default", "us", "prod", "standard", "")
	assert.NotEqual(t, baseline, key("1k", "us", "prod", "standard", ""))
	assert.NotEqual(t, baseline, key("default", "cn", "prod", "standard", ""))
	assert.NotEqual(t, baseline, key("default", "us", "staging", "standard", ""))
	assert.NotEqual(t, baseline, key("default", "us", "prod", "priority", ""))
	assert.NotEqual(t, baseline, key("default", "us", "prod", "standard", "cache_ttl=1h"))
	assert.NotEqual(t, baseline, key("default", "us", "prod", "standard", "time_band=peak"))
	// 金额与抓取时间不参与身份。
	assert.Equal(t, baseline, OfficialEvidenceKey(modelKey, dimension, "default", "", "", "per_1m_token", "us", "prod", "standard", ""))
}

// §10.7：不同 BillingUnit 不允许直接比较；同条件同价 MATCH，异价 DIFFERENCE；
// 不同条件不互相证明。
func TestPriceConsistencyGuardIdentityBeforeAmount(t *testing.T) {
	base := OfficialPriceEvidence{
		ModelKey: "qwen/plus", Dimension: DimensionInput,
		TierKey: "default", BillingUnit: "per_1m_token",
		SourceType: "official", RawCurrency: "USD", NormalizedUSD: "1",
		Region: "us", ServiceTier: "standard", ConditionKey: "",
		EffectiveFrom: 1000, EffectiveUntil: 2000,
	}
	guard := PriceConsistencyGuard{}

	same := base
	assert.Equal(t, ConsistencyMatch, guard.Compare(base, same).Outcome)

	differentAmount := base
	differentAmount.NormalizedUSD = "2"
	assert.Equal(t, ConsistencyDifference, guard.Compare(base, differentAmount).Outcome)

	differentUnit := base
	differentUnit.BillingUnit = "per_1k_token"
	assert.Equal(t, ConsistencyRejectUnit, guard.Compare(base, differentUnit).Outcome)

	differentTier := base
	differentTier.TierKey = "1k"
	assert.Equal(t, ConsistencyRejectTier, guard.Compare(base, differentTier).Outcome)

	differentCondition := base
	differentCondition.ConditionKey = "cache_ttl=1h"
	assert.Equal(t, ConsistencyRejectCondition, guard.Compare(base, differentCondition).Outcome)

	unknownCondition := base
	unknownCondition.ConditionKey = "unknown"
	assert.Equal(t, ConsistencyNeedsReview, guard.Compare(base, unknownCondition).Outcome)

	// 身份不一致时即使金额相同也不得互证。
	assert.True(t, IsBlocking(guard.Compare(base, differentUnit)))
	assert.True(t, IsBlocking(guard.Compare(base, differentTier)))
}

// §10.4：不完整批次保留未刷新档位并标 STALE，不能用已验证 Input 掩盖其他档位。
func TestOfficialEvidenceIncompleteBatchKeepsAllTiers(t *testing.T) {
	setupOfficialEvidenceDB(t)
	now := time.Now().Unix()
	complete := officialIdentityRecord("qwen-partial-tiers",
		`[{"range_name":"default","input_per_million_usd":1,"output_per_million_usd":2},`+
			`{"range_name":"long","input_per_million_usd":3,"output_per_million_usd":6}]`, now)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{complete})
	require.NoError(t, err)

	inputOnly := officialIdentityRecord("qwen-partial-tiers",
		`[{"range_name":"default","input_per_million_usd":1}]`, now)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{inputOnly})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "qwen-partial-tiers")
	outputs := evidenceKeysForDimension(view.Evidence, DimensionOutput)
	require.Len(t, outputs, 2, "未刷新的两个输出档位都必须保留")
	for _, key := range outputs {
		assert.Equal(t, PriceVerificationStale, view.Evidence[key].Status)
		assert.Contains(t, view.Evidence[key].RawEvidenceRef, "incomplete_batch")
	}
	assert.True(t, view.NeedsReview)
	assert.Equal(t, string(PriceVerificationNeedsReview), view.VerificationStatus)
}

// §10.4：来源切换若导致单位/条件键变化，同一条件的新旧证据都进 NEEDS_REVIEW，
// 不得把新证据误判成另一条独立价格，也不得自动选价。
func TestOfficialEvidenceSourceShiftWithIdentityChangeNeedsReview(t *testing.T) {
	setupOfficialEvidenceDB(t)
	now := time.Now().Unix()
	first := officialIdentityRecord("qwen-source-shift", `[{"range_name":"default","input_per_million_usd":1,"output_per_million_usd":2}]`, now)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{first})
	require.NoError(t, err)

	second := officialIdentityRecord("qwen-source-shift", `[{"range_name":"default","input_per_million_usd":1,"output_per_million_usd":2}]`, now)
	second.NormalizedPricing = `{"currency":"USD","unit":"per_1k_token","price_kind":"OFFICIAL_LIST","source":"official","fetched_at":` +
		fmt.Sprint(now) + `,"tiers":[{"range_name":"default","unit":"per_1k_token","input_per_million_usd":0.001,"output_per_million_usd":0.002}]}`
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{second})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "qwen-source-shift")
	inputs := evidenceKeysForDimension(view.Evidence, DimensionInput)
	require.Len(t, inputs, 2, "单位变化的新旧证据都要保留供仲裁")
	for _, key := range inputs {
		assert.Equal(t, PriceVerificationNeedsReview, view.Evidence[key].Status, key)
		assert.Contains(t, view.Evidence[key].RawEvidenceRef, "ambiguous_identity_candidate")
	}
	assert.True(t, view.NeedsReview)
}

// §10.6：旧版 Dimension JSON 可以兼容读取，旧证据不删且降级待复核。
func TestMigrateOfficialEvidenceLegacyJSON(t *testing.T) {
	legacy := `{"model_key":"qwen/legacy","unit":"per_1m_token",` +
		`"evidence":{"input":{"model_key":"qwen/legacy","dimension":"input","source_type":"official",` +
		`"raw_currency":"USD","raw_unit":"per_1m_token","raw_value":"1","normalized_usd":"1",` +
		`"status":"VERIFIED","fetched_at":1000}}}`
	view, report, err := MigrateOfficialEvidenceInRaw(legacy)
	require.NoError(t, err)
	assert.Equal(t, 1, report.BeforeRecords)
	assert.Equal(t, 1, report.AfterRecords)
	assert.Equal(t, 1, report.BeforeEvidence)
	assert.Equal(t, 1, report.AfterEvidence)
	assert.Equal(t, 1, report.Downgraded)
	require.Len(t, report.PerModel, 1)
	assert.Equal(t, "qwen/legacy", report.PerModel[0].ModelKey)
	require.Len(t, view.Evidence, 1)
	for key, item := range view.Evidence {
		assert.True(t, stringsHasPrefix(key, officialEvidenceKeyPrefix))
		assert.Equal(t, key, item.EvidenceKey)
		assert.Equal(t, PriceVerificationNeedsReview, item.Status)
		assert.Equal(t, "UNKNOWN", item.BillingUnit, "旧证据单位不可伪造")
		assert.Contains(t, item.RawEvidenceRef, "legacy_evidence_identity_unknown")
	}
}

func stringsHasPrefix(value, prefix string) bool {
	return len(value) >= len(prefix) && value[:len(prefix)] == prefix
}

// §10.7：并发同步不同档位不得丢失证据。共享现有记录模拟上层并发读取-合并-
// 写回，合并函数必须按 EvidenceKey 保留全部档位。
func TestOfficialEvidenceConcurrentSyncKeepsAllTiers(t *testing.T) {
	now := time.Now().Unix()
	base := officialIdentityRecord("qwen-concurrent", `[{"range_name":"default","input_per_million_usd":1}]`, now)
	applyOfficialPriceEvidence(&base, nil)

	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			tiers := fmt.Sprintf(`[{"range_name":"tier-%d","input_per_million_usd":%d}]`, index, index+1)
			record := officialIdentityRecord("qwen-concurrent", tiers, now)
			mu.Lock()
			defer mu.Unlock()
			current := ChannelModelPricing{NormalizedPricing: base.NormalizedPricing}
			applyOfficialPriceEvidence(&record, &current)
			base.NormalizedPricing = record.NormalizedPricing
		}(i)
	}
	wg.Wait()

	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(base.NormalizedPricing), &view))
	inputs := evidenceKeysForDimension(view.Evidence, DimensionInput)
	assert.Len(t, inputs, 9, "8 个并发档位 + 1 个初始档位都必须保留")
}

// §10.6：数据库迁移保留历史证据、输出逐模型对照并可重复执行。
func TestMigrateOfficialEvidenceKeysDatabase(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))

	legacy := `{"currency":"USD","unit":"per_1m_token","source":"official","fetched_at":1000,` +
		`"verification_status":"VERIFIED","evidence":{` +
		`"input":{"model_key":"vendor/legacy-model","dimension":"input","source_type":"official",` +
		`"raw_currency":"USD","raw_unit":"per_1m_token","raw_value":"1","normalized_usd":"1","status":"VERIFIED","fetched_at":1000},` +
		`"output":{"model_key":"vendor/legacy-model","dimension":"output","source_type":"official",` +
		`"raw_currency":"USD","raw_unit":"per_1m_token","raw_value":"4","normalized_usd":"4","status":"VERIFIED","fetched_at":1000}}}`
	row := ChannelModelPricing{
		ChannelId: 911, Provider: "official", ModelName: "legacy-model",
		NormalizedPricing: legacy,
	}
	require.NoError(t, db.Create(&row).Error)

	report, err := MigrateOfficialEvidenceKeys(db)
	require.NoError(t, err)
	assert.Equal(t, 1, report.BeforeRecords)
	assert.Equal(t, 1, report.AfterRecords)
	assert.Equal(t, 2, report.BeforeEvidence)
	assert.Equal(t, 2, report.AfterEvidence)
	assert.Equal(t, 2, report.Downgraded)
	require.Len(t, report.PerModel, 1)
	assert.Equal(t, "vendor/legacy-model", report.PerModel[0].ModelKey)
	assert.Equal(t, 2, report.PerModel[0].BeforeEvidence)
	assert.Equal(t, 2, report.PerModel[0].AfterEvidence)
	assert.Contains(t, OfficialEvidenceMigrationSummary(report), "evidence 2->2")

	var stored ChannelModelPricing
	require.NoError(t, db.First(&stored, row.Id).Error)
	assert.Equal(t, ChannelPricingStatusNeedsReview, stored.PricingStatus)
	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(stored.NormalizedPricing), &view))
	assert.Len(t, view.Evidence, 2, "历史证据不得删除")
	assert.Equal(t, string(PriceVerificationNeedsReview), view.VerificationStatus)
	for key, item := range view.Evidence {
		assert.True(t, stringsHasPrefix(key, officialEvidenceKeyPrefix))
		assert.Equal(t, PriceVerificationNeedsReview, item.Status)
	}

	second, err := MigrateOfficialEvidenceKeys(db)
	require.NoError(t, err)
	assert.Zero(t, second.Downgraded, "迁移必须幂等")
	assert.Zero(t, second.BeforeRecords)
}

// §10.7：逐条证据身份必须经唯一显示契约到达定价卡片，不同档位携带不同条件。
func TestOfficialEvidenceIdentityReachesDisplayTier(t *testing.T) {
	now := time.Now().Unix()
	record := officialIdentityRecord("qwen-display-tier",
		`[{"range_name":"480p","unit":"per_second","per_unit_usd":0.1,"input_per_million_usd":0.1},`+
			`{"range_name":"720p","unit":"per_second","per_unit_usd":0.15,"input_per_million_usd":0.15}]`, now)
	applyOfficialPriceEvidence(&record, nil)

	view, err := channelPricingOfficialView(record.NormalizedPricing)
	require.NoError(t, err)
	require.Len(t, view.official, 2)
	for _, item := range view.official {
		fmt.Printf("DEBUG label=%q evidenceKey=%q tierKey=%q\n", item.Label, item.EvidenceKey, item.TierKey)
	}
	var rawView ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &rawView))
	for key, ev := range rawView.Evidence {
		fmt.Printf("DEBUG evKey=%q tier=%q source=%q unit=%q\n", key, ev.TierKey, ev.SourceType, ev.BillingUnit)
	}
	identities := map[string]PricingOfficialTier{}
	for _, tier := range view.official {
		assert.NotEmpty(t, tier.EvidenceKey, "档位 %s 必须携带证据身份", tier.Label)
		assert.NotEmpty(t, tier.BillingUnit)
		assert.NotEmpty(t, tier.SourceType)
		identities[tier.Label] = tier
	}
	require.Len(t, identities, 2)
	assert.NotEqual(t, identities["480p"].EvidenceKey, identities["720p"].EvidenceKey)
	assert.Equal(t, "per_second", identities["480p"].BillingUnit)
	assert.Equal(t, "VERIFIED", identities["480p"].VerificationStatus)
}
