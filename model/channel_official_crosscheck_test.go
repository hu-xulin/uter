package model

import (
	"encoding/json"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/setting/operation_setting"
	"gorm.io/gorm"
)

func moneyFromFloat(v float64) *Money {
	encoded, _ := json.Marshal(v)
	var m Money
	_ = json.Unmarshal(encoded, &m)
	return &m
}

// withSynchronizedPricing installs an in-memory options table that mirrors the
// values written by Admin → Models → "同步定价". The baseline must come from
// these options, not from UterRouteSyncSnapshot.
func withSynchronizedPricing(t *testing.T, options map[string]map[string]any) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Option{}))
	InitColumnNames()
	previous := DB
	DB = db
	for key, values := range options {
		encoded, err := json.Marshal(values)
		require.NoError(t, err)
		require.NoError(t, db.Create(&Option{Key: key, Value: string(encoded)}).Error)
	}
	t.Cleanup(func() {
		DB = previous
	})
}

func TestCrossCheckOfficialPriceAgainstSynchronizedPricing(t *testing.T) {
	baseline := map[string]synchronizedOfficialPrice{
		"claude:fable:5:1": {Input: 10, Output: 50, Cache: 0.25, CreateCache: 12.5},
	}
	buildView := func(input, output float64) ChannelOfficialPricing {
		return ChannelOfficialPricing{Tiers: []ChannelPricingTier{{
			Unit:                "per_1m_token",
			InputPerMillionUSD:  moneyFromFloat(input),
			OutputPerMillionUSD: moneyFromFloat(output),
		}}}
	}

	// 名称分隔符不同（点 vs 横线）但价格一致 → 通过。
	reason, ok := crossCheckOfficialPrice(buildView(10, 50), "claude-fable-5.1", baseline)
	require.True(t, ok, "matching price with alternate separator must pass; got %q", reason)
	require.Empty(t, reason)

	// 上游/计算价与同步定价不一致 → 待核。
	reason, ok = crossCheckOfficialPrice(buildView(12, 50), "claude-fable-5-1", baseline)
	require.False(t, ok)
	require.Contains(t, reason, "input price")
	require.Contains(t, reason, "synchronized pricing")

	reason, ok = crossCheckOfficialPrice(buildView(10, 60), "claude-fable-5-1", baseline)
	require.False(t, ok)
	require.Contains(t, reason, "output price")

	// 同步定价没有该模型 → 不算不一致（避免大面积误标）。
	reason, ok = crossCheckOfficialPrice(buildView(10, 50), "unknown-model", baseline)
	require.True(t, ok)
	require.Empty(t, reason)
}

// UterRoute 已切换到 Uter-API 共享引擎，官方价必须走同一条严格交叉校验；
// 旧「不同度量口径」豁免不得再让 uterroute- 来源的官方价逃过核对。
func TestCrossCheckOfficialPriceDoesNotExemptUterRouteSource(t *testing.T) {
	baseline := map[string]synchronizedOfficialPrice{
		"claude:fable:5:1": {Input: 10, Output: 50},
	}
	view := ChannelOfficialPricing{
		Source: "uterroute:/api/pricing",
		Tiers: []ChannelPricingTier{{
			Unit:                "per_1m_token",
			InputPerMillionUSD:  moneyFromFloat(12),
			OutputPerMillionUSD: moneyFromFloat(50),
		}},
	}

	reason, ok := crossCheckOfficialPrice(view, "claude-fable-5-1", baseline)
	require.False(t, ok, "UterRoute rows must use the standard official cross-check")
	require.Contains(t, reason, "input price")
	require.Contains(t, reason, "synchronized pricing")
}

func TestSynchronizedBaselineDropsAmbiguousNormalizedNames(t *testing.T) {
	entry := func(name string, ratio float64) ModelPricingEntry {
		return ModelPricingEntry{
			ModelName: name,
			ModelPricingDescription: ModelPricingDescription{
				Effective: PricingValues{"ModelRatio": ratio},
			},
		}
	}
	baseline, conflicts := buildSynchronizedOfficialBaseline([]ModelPricingEntry{
		entry("DeepSeek-V4-1-Flash-fast", 0.125),
		entry("DeepSeek-V4-1-Flash-Fast", 0.3),
		entry("stable-model", 1),
		// 同一价格的不同写法不是冲突，仍可安全比较。
		entry("alias-one", 2),
		entry("alias-one-variant", 2),
	})
	require.Len(t, conflicts, 1, "the conflicting alias pair must be reported once")

	_, ambiguous := baseline[normalizeModelMatchName("DeepSeek-V4-1-Flash-fast")]
	require.False(t, ambiguous, "conflicting normalized names must not resolve to an arbitrary first row")
	stable, ok := baseline[normalizeModelMatchName("stable-model")]
	require.True(t, ok)
	require.InDelta(t, 2.0, stable.Input, 1e-9)
	alias, ok := baseline[normalizeModelMatchName("alias-one")]
	require.True(t, ok, "identical duplicate prices are not ambiguous")
	require.InDelta(t, 4.0, alias.Input, 1e-9)
}

func TestSynchronizedPricingBaselineUsesRatioOptions(t *testing.T) {
	withSynchronizedPricing(t, map[string]map[string]any{
		"ModelRatio":       {"claude-fable-5-1": 5.0},
		"CompletionRatio":  {"claude-fable-5-1": 5.0},
		"CacheRatio":       {"claude-fable-5-1": 0.025},
		"CreateCacheRatio": {"claude-fable-5-1": 1.25},
	})

	baseline := synchronizedOfficialBaseline()
	row, ok := baseline["claude:fable:5:1"]
	require.True(t, ok, "synchronized options must build the baseline")
	require.InDelta(t, 10, row.Input, 1e-9)
	require.InDelta(t, 50, row.Output, 1e-9)
	require.InDelta(t, 0.25, row.Cache, 1e-9)
	require.InDelta(t, 12.5, row.CreateCache, 1e-9)
}

func TestApplyOfficialCrossCheckDisplayOnlyKeepsAutoPrice(t *testing.T) {
	withSynchronizedPricing(t, map[string]map[string]any{
		"ModelRatio":      {"claude-fable-5-1": 5.0},
		"CompletionRatio": {"claude-fable-5-1": 5.0},
	})

	mismatch := ChannelOfficialPricing{Tiers: []ChannelPricingTier{{
		Unit: "per_1m_token", InputPerMillionUSD: moneyFromFloat(99), OutputPerMillionUSD: moneyFromFloat(50),
	}}}
	normalized, err := json.Marshal(mismatch)
	require.NoError(t, err)
	const internalJSON = `{"mode":4,"billing_expr":"x"}`
	records := []ChannelOfficialPricingRecord{{
		ModelName:         "claude-fable-5-1",
		NormalizedPricing: string(normalized),
		InternalPricing:   internalJSON,
	}}

	before := records[0].NormalizedPricing
	applyOfficialCrossCheck(records)

	require.Equal(t, internalJSON, records[0].InternalPricing,
		"官网官方价只展示，不再清空渠道计费契约")
	require.Equal(t, before, records[0].NormalizedPricing,
		"官网官方价不再写回审核原因")
	var final ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(records[0].NormalizedPricing), &final))
	require.False(t, final.NeedsReview)
	require.Empty(t, final.ReviewReasons)
}

func TestApplyOfficialCrossCheckKeepsMatchingPrice(t *testing.T) {
	withSynchronizedPricing(t, map[string]map[string]any{
		"ModelRatio":      {"claude-fable-5-1": 5.0},
		"CompletionRatio": {"claude-fable-5-1": 5.0},
	})

	matching := ChannelOfficialPricing{Tiers: []ChannelPricingTier{{
		Unit: "per_1m_token", InputPerMillionUSD: moneyFromFloat(10), OutputPerMillionUSD: moneyFromFloat(50),
	}}}
	normalized, err := json.Marshal(matching)
	require.NoError(t, err)
	internal := `{"mode":4,"billing_expr":"x"}`
	records := []ChannelOfficialPricingRecord{{
		ModelName: "claude-fable-5-1", NormalizedPricing: string(normalized), InternalPricing: internal,
	}}

	applyOfficialCrossCheck(records)

	require.Equal(t, internal, records[0].InternalPricing, "matching price must keep its auto-billing price")
	var final ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(records[0].NormalizedPricing), &final))
	require.False(t, final.NeedsReview)
}

func TestApplyOfficialCrossCheckTieredExprIsDisplayOnly(t *testing.T) {
	withSynchronizedPricing(t, map[string]map[string]any{
		"billing_setting.billing_mode": {"gpt-6-astra": "tiered_expr"},
		"billing_setting.billing_expr": {
			"gpt-6-astra": `len <= 272000 ? tier("standard", p * 10 + c * 50 + cr * 1 + cc * 12.5 + cc12h * 25) : tier("long_context", p * 20 + c * 75 + cr * 2 + cc * 25 + cc12h * 50)`,
		},
	})

	baseline := synchronizedOfficialBaseline()
	row, ok := baseline[normalizeModelMatchName("gpt-6-astra")]
	require.True(t, ok)
	require.InDelta(t, 10, row.Input, 1e-9)
	require.InDelta(t, 50, row.Output, 1e-9)
	require.InDelta(t, 1, row.Cache, 1e-9)
	require.InDelta(t, 12.5, row.CreateCache, 1e-9)

	matching := ChannelOfficialPricing{Tiers: []ChannelPricingTier{{
		Unit:                     "per_1m_token",
		InputPerMillionUSD:       moneyFromFloat(10),
		OutputPerMillionUSD:      moneyFromFloat(50),
		CachePerMillionUSD:       moneyFromFloat(1),
		CreateCachePerMillionUSD: moneyFromFloat(12.5),
	}}}
	encoded, err := json.Marshal(matching)
	require.NoError(t, err)
	records := []ChannelOfficialPricingRecord{{
		ModelName: "gpt-6-astra", NormalizedPricing: string(encoded), InternalPricing: "keep-me",
	}}
	applyOfficialCrossCheck(records)
	require.Equal(t, "keep-me", records[0].InternalPricing)

	mismatch := ChannelOfficialPricing{Tiers: []ChannelPricingTier{{
		Unit:                "per_1m_token",
		InputPerMillionUSD:  moneyFromFloat(12),
		OutputPerMillionUSD: moneyFromFloat(50),
	}}}
	encoded, err = json.Marshal(mismatch)
	require.NoError(t, err)
	records = []ChannelOfficialPricingRecord{{
		ModelName: "gpt-6-astra", NormalizedPricing: string(encoded), InternalPricing: "drop-me",
	}}
	applyOfficialCrossCheck(records)
	require.Equal(t, "drop-me", records[0].InternalPricing,
		"官网官方价差异不再清空渠道计费契约")
	var final ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(records[0].NormalizedPricing), &final))
	require.False(t, final.NeedsReview)
	require.Empty(t, final.ReviewReasons)
}

func TestApplyOfficialCrossCheckWithFixedRequestPrice(t *testing.T) {
	withSynchronizedPricing(t, map[string]map[string]any{
		"billing_setting.billing_mode": {"deepseek-search": "tiered_expr"},
		"billing_setting.billing_expr": {
			"deepseek-search": `tier("request", fixed(0.00075))`,
		},
	})

	baseline := synchronizedOfficialBaseline()
	row, ok := baseline[normalizeModelMatchName("deepseek-search")]
	require.True(t, ok)
	require.InDelta(t, 0.00075, row.PerCall, 1e-12)

	matching := ChannelOfficialPricing{Tiers: []ChannelPricingTier{{
		Unit: "per_call", PerUnitUSD: moneyFromFloat(0.00075),
	}}}
	encoded, err := json.Marshal(matching)
	require.NoError(t, err)
	records := []ChannelOfficialPricingRecord{{
		ModelName: "deepseek-search", NormalizedPricing: string(encoded), InternalPricing: "keep-me",
	}}
	applyOfficialCrossCheck(records)
	require.Equal(t, "keep-me", records[0].InternalPricing)
}

func TestCrossCheckOfficialPriceConvertsCNYWithExchangeRate(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7.25
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	baseline := map[string]synchronizedOfficialPrice{
		"cny:model": {Input: 10, Output: 50},
	}
	// 上游以人民币发布：72.5 CNY/M = 10 USD/M @ 7.25。
	view := ChannelOfficialPricing{
		Unit:               "per_1m_token",
		SourceCurrency:     "CNY",
		NormalizedCurrency: "CNY",
		Tiers: []ChannelPricingTier{{
			InputPerMillionUSD:  moneyFromFloat(72.5),
			OutputPerMillionUSD: moneyFromFloat(362.5),
		}},
	}
	reason, ok := crossCheckOfficialPrice(view, "cny-model", baseline)
	require.True(t, ok, "CNY price equal after conversion must pass; got %q", reason)

	// 自动汇率刷新后，下一次交叉核验必须立即使用新汇率，不读启动缓存。
	operation_setting.USDExchangeRate = 8
	reason, ok = crossCheckOfficialPrice(view, "cny-model", baseline)
	require.False(t, ok, "freshly synced rate must be used on the next check")
	require.Contains(t, reason, "input price")
	operation_setting.USDExchangeRate = 7.25

	// 换算后仍不一致 → 待核。
	view.Tiers[0].InputPerMillionUSD = moneyFromFloat(80)
	reason, ok = crossCheckOfficialPrice(view, "cny-model", baseline)
	require.False(t, ok)
	require.Contains(t, reason, "input price")
}

func TestCrossCheckOfficialPriceRateSnapshotDriftIsNotDisagreement(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 6.67
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	// 同步定价系数是旧汇率(约 6.975)冻结的 USD 值：54 CNY / 6.975 = 7.742 USD。
	// 百炼官网价以当前汇率 6.67 折算：54 CNY / 6.67 = 8.096 USD。两者同源，
	// 仅汇率快照不同，不应判为价格分歧。
	baseline := map[string]synchronizedOfficialPrice{
		"qwen:deep:research": {Input: 7.742, Output: 23.367},
	}
	officialList := ChannelOfficialPricing{
		Unit: "per_1m_token", SourceCurrency: "CNY", NormalizedCurrency: "USD", FXRateToUSD: 6.67,
		PriceKind: "OFFICIAL_LIST", Source: "https://help.aliyun.com/zh/model-studio/model-pricing",
		Tiers: []ChannelPricingTier{{
			InputPerMillionUSD: moneyFromFloat(54 / 6.67), OutputPerMillionUSD: moneyFromFloat(163 / 6.67),
			RawComponents: []ChannelPricingRawComponent{{
				Type: "input_token", RawAmount: *moneyFromFloat(54), RawCurrency: "CNY",
				SourceCurrency: "CNY", NormalizedUSD: *moneyFromFloat(54 / 6.67), FXRate: 6.67,
			}},
		}},
	}
	reason, ok := crossCheckOfficialPrice(officialList, "qwen-deep-research", baseline)
	require.True(t, ok, "authoritative official list price must not be flagged; got %q", reason)
	require.Empty(t, reason)

	// 缺少官方来源 URL 的派生价仍必须严格比对、fail-closed。
	noURL := officialList
	noURL.Source = "bailian-channel"
	reason, ok = crossCheckOfficialPrice(noURL, "qwen-deep-research", baseline)
	require.False(t, ok, "derived price without official URL keeps strict comparison")
	require.Contains(t, reason, "input price")

	// UterRoute 参考价（BILLING_EXPRESSION）即使数值相同也不得借豁免绕过门禁。
	billingExpr := officialList
	billingExpr.PriceKind = "BILLING_EXPRESSION"
	reason, ok = crossCheckOfficialPrice(billingExpr, "qwen-deep-research", baseline)
	require.False(t, ok, "billing-expression price keeps strict comparison")
}

// 参考链厂商页面行：Source 是采集器标签（批次内核与展示层据此识别参考链产出），
// 厂商 URL 只落在 SourceURL + 写期出处断言。此类 OFFICIAL_LIST 行必须同样被认定
// 为厂商列表价，否则 2026-12 修复的 Claude-Basic 行会继续被当作派生价严格比对。
func TestCrossCheckOfficialPriceVendorPageReferenceIsAuthoritative(t *testing.T) {
	const vendorURL = "https://docs.anthropic.com/en/docs/about-claude/pricing"
	view := ChannelOfficialPricing{
		Unit: "per_1m_token", Currency: "USD", NormalizedCurrency: "USD",
		PriceKind: "OFFICIAL_LIST", Source: "uter-official-reference", SourceURL: vendorURL,
		Reference: &OfficialReferenceProvenance{
			Origin: OfficialReferenceVendorPage, SourceID: "anthropic", SourceURL: vendorURL,
			ContentHash: "9f2c1b0a8d7e6f5041322314a5b6c7d8e9f0a1b2c3d4e5f60718293a4b5c6d7",
			FetchedAt:   1730000000, AbsoluteAmounts: true,
		},
		Tiers: []ChannelPricingTier{{
			RangeName: "Default", Unit: "per_1m_token",
			InputPerMillionUSD: moneyFromFloat(3), OutputPerMillionUSD: moneyFromFloat(15),
			RawComponents: []ChannelPricingRawComponent{{
				Type: "input_token", RawAmount: *moneyFromFloat(3), RawCurrency: "USD",
				RawUnit: "per_1m_token", NormalizedUSD: *moneyFromFloat(3), NormalizedCurrency: "USD",
			}},
		}},
	}
	require.True(t, authoritativeOfficialList(view))
	require.True(t, channelOfficialReferenceAvailable(view))

	// 出处断言缺失（冷缓存 / 人工把 URL 抹掉）时必须退回严格 fail-closed。
	noRef := view
	noRef.Reference = nil
	require.False(t, authoritativeOfficialList(noRef))

	// 断言与 SourceURL 不一致不得认定为一手厂商页面，防止拼接留痕。
	mismatch := view
	mismatch.SourceURL = "https://example.com/copy-of-pricing"
	require.False(t, authoritativeOfficialList(mismatch))
}

func TestCrossCheckOfficialPriceUterRouteUsesStrictCheck(t *testing.T) {
	// UterRoute 已并入 Uter-API 共享引擎：官方侧只由同一参考链写入，
	// 因此其来源前缀不再享有「不同度量口径」豁免，必须走标准严格校验。
	baseline := map[string]synchronizedOfficialPrice{
		"deepseek:v4:flash:0731": {Input: 0.44},
	}
	cases := []struct {
		name      string
		priceKind string
		source    string
	}{
		{"expression", "BILLING_EXPRESSION", "uterroute-expression"},
		{"ratio reference", "RATIO_ONLY", "uterroute-ratio-reference"},
		{"historical snapshot", "HISTORICAL_SNAPSHOT", "uterroute-historical-snapshot"},
		{"official api", "OFFICIAL_ABSOLUTE", "uterroute-official-api"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view := ChannelOfficialPricing{
				PriceKind: tc.priceKind,
				Source:    tc.source,
				Tiers: []ChannelPricingTier{{
					Unit:               "per_1m_token",
					InputPerMillionUSD: moneyFromFloat(0.445),
				}},
			}
			reason, ok := crossCheckOfficialPrice(view, "deepseek-v4-flash-0731", baseline)
			require.False(t, ok, "UterRoute %s must use the standard cross-check", tc.priceKind)
			require.Contains(t, reason, "synchronized pricing")
		})
	}

	// 没有一手厂商页面证明的派生价一律与同步定价严格比对。
	derived := ChannelOfficialPricing{
		PriceKind: "BILLING_EXPRESSION",
		Source:    "generic-channel",
		Tiers: []ChannelPricingTier{{
			Unit:               "per_1m_token",
			InputPerMillionUSD: moneyFromFloat(0.445),
		}},
	}
	reason, ok := crossCheckOfficialPrice(derived, "deepseek-v4-flash-0731", baseline)
	require.False(t, ok, "derived non-UterRoute price keeps strict comparison")
	require.Contains(t, reason, "input price")
}

func TestCrossCheckOfficialPriceSkipsUnknownCurrency(t *testing.T) {
	baseline := map[string]synchronizedOfficialPrice{
		"weird:model": {Input: 10},
	}
	view := ChannelOfficialPricing{
		Unit:               "per_1m_token",
		NormalizedCurrency: "JPY",
		Tiers: []ChannelPricingTier{{
			InputPerMillionUSD: moneyFromFloat(1500),
		}},
	}
	reason, ok := crossCheckOfficialPrice(view, "weird-model", baseline)
	require.True(t, ok, "unconvertible currency must skip, not flag; got %q", reason)
	require.Empty(t, reason)
}

func TestCrossCheckOfficialPricePartialDimensionsPassWhenSharedPricesMatch(t *testing.T) {
	baseline := map[string]synchronizedOfficialPrice{
		"partial:dims": {Input: 10, Output: 50, Cache: 2.5, CreateCache: 12.5},
	}
	// 一个来源有 input/output/cache/cache-write，另一个只有 input/output：
	// 只要 input/output 相同即算通过，缺失的维度不参与比对。
	view := ChannelOfficialPricing{Unit: "per_1m_token", Tiers: []ChannelPricingTier{{
		InputPerMillionUSD:  moneyFromFloat(10),
		OutputPerMillionUSD: moneyFromFloat(50),
	}}}
	reason, ok := crossCheckOfficialPrice(view, "partial-dims", baseline)
	require.True(t, ok, "shared input/output match must pass when one side lacks cache; got %q", reason)
	require.Empty(t, reason)

	// 反向：基准侧缺缓存，渠道侧有缓存，同样只比 input/output。
	baselineSlim := map[string]synchronizedOfficialPrice{
		"partial:dims": {Input: 10, Output: 50},
	}
	fullView := ChannelOfficialPricing{Unit: "per_1m_token", Tiers: []ChannelPricingTier{{
		InputPerMillionUSD:       moneyFromFloat(10),
		OutputPerMillionUSD:      moneyFromFloat(50),
		CachePerMillionUSD:       moneyFromFloat(2.5),
		CreateCachePerMillionUSD: moneyFromFloat(12.5),
	}}}
	reason, ok = crossCheckOfficialPrice(fullView, "partial-dims", baselineSlim)
	require.True(t, ok, "shared input/output match must pass when baseline lacks cache; got %q", reason)
	require.Empty(t, reason)

	// 共享维度不一致仍然必须拦截。
	fullView.Tiers[0].OutputPerMillionUSD = moneyFromFloat(60)
	reason, ok = crossCheckOfficialPrice(fullView, "partial-dims", baselineSlim)
	require.False(t, ok, "mismatched shared output must fail")
	require.Contains(t, reason, "output price")
}

// 2026-12-07 五价口径：官方原价①仅用于展示对比，不参与定价门控。
// UterRoute 行即使官方原价与同步 baseline 不一致，也不得标 needs_review、
// 更不得清空优特价（InternalPricing）。其它 provider 规则不变。
func TestApplyOfficialCrossCheckUterRouteDoesNotGate(t *testing.T) {
	withSynchronizedPricing(t, map[string]map[string]any{
		"ModelRatio":      {"MiniMax-M2.5": 0.11},
		"CompletionRatio": {"MiniMax-M2.5": 4.0},
	})
	view := ChannelOfficialPricing{
		PriceKind: "OFFICIAL_RATIO",
		Unit:      "per_1m_token",
		Source:    "uter-official-reference",
		Tiers: []ChannelPricingTier{{
			Unit:                "per_1m_token",
			InputPerMillionUSD:  moneyFromFloat(12), // 与 baseline 0.22 明显不等
			OutputPerMillionUSD: moneyFromFloat(48),
		}},
	}
	normalized, err := json.Marshal(view)
	require.NoError(t, err)
	internal := `{"mode":"per_1m_token","input_per_million_usd":1.4,"source":"batch"}`
	records := []ChannelOfficialPricingRecord{{
		Provider:          "uterroute",
		ModelName:         "MiniMax-M2.5",
		NormalizedPricing: string(normalized),
		InternalPricing:   internal,
	}}

	applyOfficialCrossCheck(records)

	require.Equal(t, internal, records[0].InternalPricing, "UterRoute sale price must survive official-price disagreement")
	var after ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(records[0].NormalizedPricing), &after))
	require.False(t, after.NeedsReview, "official-price mismatch is display-only for UterRoute")
	require.Empty(t, after.ReviewReasons)
}

// 其余四个优特渠道与 UterRoute 统一：官网官方价只展示，不再标待核或清价。
func TestApplyOfficialCrossCheckUterAPIIsDisplayOnly(t *testing.T) {
	withSynchronizedPricing(t, map[string]map[string]any{
		"ModelRatio":      {"claude-sonnet-5": 1.0},
		"CompletionRatio": {"claude-sonnet-5": 5.0},
	})
	view := ChannelOfficialPricing{
		PriceKind: "OFFICIAL_RATIO", Unit: "per_1m_token",
		Source: "uter-official-reference",
		Tiers: []ChannelPricingTier{{
			Unit:                "per_1m_token",
			InputPerMillionUSD:  moneyFromFloat(12), // 与 baseline 1×2=2 不等
			OutputPerMillionUSD: moneyFromFloat(60),
		}},
	}
	normalized, err := json.Marshal(view)
	require.NoError(t, err)
	internal := `{"mode":"per_1m_token","input_per_million_usd":1.4,"source":"batch"}`
	records := []ChannelOfficialPricingRecord{{
		Provider:          "uterapi",
		ModelName:         "claude-sonnet-5",
		NormalizedPricing: string(normalized),
		InternalPricing:   internal,
	}}
	applyOfficialCrossCheck(records)
	require.Equal(t, internal, records[0].InternalPricing,
		"Uter-API must use the same display-only rule")
	var after ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(records[0].NormalizedPricing), &after))
	require.False(t, after.NeedsReview)
	require.Empty(t, after.ReviewReasons)
}
