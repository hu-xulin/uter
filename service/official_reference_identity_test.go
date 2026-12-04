package service

import (
	"testing"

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
	applied := applyAuthoritativeOfficialReference(&view, "gpt-ratio", refs)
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
	require.True(t, applyAuthoritativeOfficialReference(&view, "video-ratio", refs))

	require.Len(t, view.Tiers, 1)
	assert.Equal(t, "per_second", view.Tiers[0].Unit)
	assert.Empty(t, view.PriceKind, "绝对金额保持空 PriceKind，沿用既有严格 cross-check")
	assert.Nil(t, view.RatioBasis)

	conversion, err := model.ConvertOfficialPriceView(view)
	require.NoError(t, err)
	assert.Equal(t, model.OfficialConverterPerSecond, conversion.Converter)
	assert.True(t, conversion.OfficialEligible)
}
