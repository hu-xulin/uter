package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
)

// TestOfficialReferenceRatioTierIsNeverOfficial 锁定方案 §3.5/H1：
// 目录 model_ratio 换算出的金额只能作为渠道报价/销售价基准，绝不能带着
// 空的 PriceKind 被证据链当成厂商绝对标价。
func TestOfficialReferenceRatioTierIsNeverOfficial(t *testing.T) {
	refs := map[string]map[string]float64{
		"gpt-ratio": {"model_ratio": 2.5, "completion_ratio": 4, "cache_ratio": 0.1},
	}

	view := model.ChannelOfficialPricing{Currency: "USD"}
	applied := applyAuthoritativeOfficialReference(&view, "gpt-ratio", refs, nil)
	require.True(t, applied)

	require.Len(t, view.Tiers, 1)
	assert.InDelta(t, 5.0, view.Tiers[0].InputPerMillionUSD.Float64(), 1e-9,
		"ratio 2.5 对应 USD/1M = 5，换算本身必须保持既有数值")
	assert.Equal(t, "OFFICIAL_RATIO", view.PriceKind,
		"倍率换算价必须显式声明倍率身份，不能留空冒充绝对标价")
	require.NotNil(t, view.RatioBasis, "必须记录换算基准供审计复现")
	assert.InDelta(t, 2.5, view.RatioBasis.RawRatio, 1e-9)
	assert.Equal(t, "usd_per_1m = model_ratio * 2", view.RatioBasis.Formula)

	// 转换器必须先判为倍率类，官方证据资格必须为 false。
	conversion, err := model.ConvertOfficialPriceView(view)
	require.NoError(t, err)
	assert.Equal(t, model.OfficialConverterRatio, conversion.Converter)
	assert.False(t, conversion.OfficialEligible,
		"倍率换算价不得具备官方价 VERIFIED 资格")
}

// TestOfficialReferenceAbsoluteTierKeepsAbsoluteIdentity 证明按秒/按张/按次
// 这类上游直接发布的金额不被误标为倍率推导，保持既有绝对价身份。
func TestOfficialReferenceAbsoluteTierKeepsAbsoluteIdentity(t *testing.T) {
	refs := map[string]map[string]float64{
		"video-ratio": {"official_price_per_second": 0.02},
	}
	view := model.ChannelOfficialPricing{Currency: "USD"}
	require.True(t, applyAuthoritativeOfficialReference(&view, "video-ratio", refs, nil))

	require.Len(t, view.Tiers, 1)
	assert.Equal(t, "per_second", view.Tiers[0].Unit)
	assert.Empty(t, view.PriceKind, "绝对金额保持空 PriceKind，沿用既有严格 cross-check")
	assert.Nil(t, view.RatioBasis)

	conversion, err := model.ConvertOfficialPriceView(view)
	require.NoError(t, err)
	assert.Equal(t, model.OfficialConverterPerSecond, conversion.Converter)
	assert.True(t, conversion.OfficialEligible)
}

// Per-minute billing is a first-class absolute price shape, not an unknown unit.
func TestOfficialReferencePerMinuteConverter(t *testing.T) {
	amount := model.MoneyFromFloat(0.12)
	view := model.ChannelOfficialPricing{
		Currency: "USD",
		Tiers: []model.ChannelPricingTier{{
			RangeName: "Default", Unit: "per_minute", PerUnitUSD: &amount,
		}},
	}
	conversion, err := model.ConvertOfficialPriceView(view)
	require.NoError(t, err)
	assert.Equal(t, model.OfficialConverterPerMinute, conversion.Converter)
	assert.Equal(t, []model.OfficialPriceDimension{model.DimensionPerMinute}, conversion.Dimensions)
	assert.True(t, conversion.OfficialEligible)
	assert.Equal(t, "per_minute", conversion.Meta.BillingUnit)
}

// vendorPageAbsoluteRefs 是采集链在厂商页面解析出的同一组金额：倍率与绝对
// 标价同时落进参考条目，绝对键是缺陷 A 修复后新增的留痕。
func vendorPageAbsoluteRefs() map[string]map[string]float64 {
	return map[string]map[string]float64{
		"claude-basic": {
			"model_ratio": 1.5, "completion_ratio": 5, "cache_ratio": 0.1,
			officialInputPer1MField:     3,
			officialOutputPer1MField:    15,
			officialCacheReadPer1MField: 0.3,
		},
	}
}

func vendorPageProvenance(origin model.OfficialReferenceOrigin) *model.OfficialReferenceProvenance {
	return &model.OfficialReferenceProvenance{
		Origin:          origin,
		SourceID:        "anthropic",
		SourceURL:       "https://docs.anthropic.com/en/docs/about-claude/pricing",
		ContentHash:     "b7d3f0c1e2a34b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4",
		FetchedAt:       time.Now().Unix(),
		AbsoluteAmounts: true,
	}
}

// TestOfficialReferenceVendorPageAttestationRestoresListPriceIdentity 复现并锁定
// 缺陷 A 的修复：厂商官网的 $3/$15 过去在采集期被压成 model_ratio=1.5，行身份
// 降级成 OFFICIAL_RATIO 后再也回不到 OFFICIAL_LIST。写入期出处断言成立时，
// 同一组金额必须还原成厂商列表价身份，并保留原始美元金额与来源页面。
func TestOfficialReferenceVendorPageAttestationRestoresListPriceIdentity(t *testing.T) {
	prov := vendorPageProvenance(model.OfficialReferenceVendorPage)
	view := model.ChannelOfficialPricing{Currency: "USD"}
	require.True(t, applyAuthoritativeOfficialReference(&view, "claude-basic", vendorPageAbsoluteRefs(), prov))

	require.Len(t, view.Tiers, 1)
	tier := view.Tiers[0]
	assert.InDelta(t, 3.0, tier.InputPerMillionUSD.Float64(), 1e-9, "绝对标价直接落档，不再经倍率换算")
	assert.InDelta(t, 15.0, tier.OutputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 0.3, tier.CachePerMillionUSD.Float64(), 1e-9)
	assert.Equal(t, "OFFICIAL_LIST", view.PriceKind)
	assert.Equal(t, officialReferencePricingSource, view.Source,
		"Source 沿用采集器标签：批次内核与展示层都以它为参考链判据，换成 URL 会让白名单静默失效")
	assert.Equal(t, prov.SourceURL, view.SourceURL, "厂商页面落在 SourceURL")
	assert.Nil(t, view.RatioBasis, "绝对标价不是倍率换算，不得留下换算基准")
	require.Len(t, tier.RawComponents, 3)
	assert.Equal(t, "USD", tier.RawComponents[0].RawCurrency)
	assert.InDelta(t, 3.0, tier.RawComponents[0].RawAmount.Float64(), 1e-9)
	assert.Zero(t, tier.RawComponents[0].FXTimestamp, "抓取时刻戳不得进入可审计金额指纹")

	conversion, err := model.ConvertOfficialPriceView(view)
	require.NoError(t, err)
	assert.True(t, conversion.OfficialEligible)
	assert.True(t, model.IsOfficialListingSource("vendor-official"),
		"证据来源标签必须通过官方来源词表，厂商 URL 只落在 SourceURL")
}

// TestOfficialReferenceAggregateKeepsRatioIdentity 锁定 H1 的反向条件：出处是
// models.dev / LiteLLM 这类第三方汇编时，即使条目携带同样的绝对金额，也只能
// 保持倍率派生身份，绝不能晋升成厂商列表价。
func TestOfficialReferenceAggregateKeepsRatioIdentity(t *testing.T) {
	prov := vendorPageProvenance(model.OfficialReferenceAggregate)
	view := model.ChannelOfficialPricing{Currency: "USD"}
	require.True(t, applyAuthoritativeOfficialReference(&view, "claude-basic", vendorPageAbsoluteRefs(), prov))

	require.Len(t, view.Tiers, 1)
	assert.InDelta(t, 3.0, view.Tiers[0].InputPerMillionUSD.Float64(), 1e-9, "数值不变，只有身份不同")
	assert.Equal(t, "OFFICIAL_RATIO", view.PriceKind)
	assert.Equal(t, officialReferencePricingSource, view.Source)
	assert.Empty(t, view.SourceURL)
	assert.Nil(t, view.Tiers[0].RawComponents, "汇编价没有厂商原始标价留痕")
	require.NotNil(t, view.Reference, "出处仍需随行落库供审计与展示")
	assert.Equal(t, model.OfficialReferenceAggregate, view.Reference.Origin)
}

// TestOfficialReferenceSnapshotProvenanceIsCopyAndFallbackKey 证明出处读取沿用
// 与价格一致的「规范化名 + 原始小写名」双键查找，且返回副本，调用方无法
// 反向污染缓存真源。
func TestOfficialReferenceSnapshotProvenanceIsCopyAndFallbackKey(t *testing.T) {
	snapshot := officialReferenceSnapshot{
		prices: map[string]map[string]float64{},
		refs: map[string]model.OfficialReferenceProvenance{
			"qwen3.7-max": {
				Origin: model.OfficialReferenceVendorPage, SourceID: "qwen",
				SourceURL:   "https://help.aliyun.com/zh/model-studio/model-pricing",
				ContentHash: "c9e1d2b3a4f5061728394a5b6c7d8e9f0a1b2c3d4e5f60718293a4b5c6d7e8f9",
				FetchedAt:   time.Now().Unix(), AbsoluteAmounts: true,
			},
		},
	}
	prov := snapshot.provenance("Qwen3.7-Max")
	require.NotNil(t, prov)
	assert.True(t, prov.IsVendorPage())
	// 返回值必须是副本：调用方改写断言不能污染快照真源。
	prov.Origin = model.OfficialReferenceAggregate
	assert.Equal(t, model.OfficialReferenceVendorPage, snapshot.provenance("qwen3.7-max").Origin)
	assert.Nil(t, snapshot.provenance("glm-5.3-prime"))
}
