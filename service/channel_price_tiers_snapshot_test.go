package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// TestChannelOfficialPriceSnapshotCapturesChannelPriceTiers 固定自动更新的
// 变更检测完整性：上游渠道价常见于多档 ChannelPriceTiers，而不仅是单档
// ChannelPrice。若快照只序列化 ChannelPrice，上游改动多档渠道价时前后
// 快照指纹相同，repriceChangedChannel 不会执行，销售价与折扣停留在旧值。
func TestChannelOfficialPriceSnapshotCapturesChannelPriceTiers(t *testing.T) {
	setupBatchPricingDB(t)

	const channelID = 1
	const modelName = "multitier-channel-price-model"

	write := func(channelTier *model.ChannelPricingTier, tierList []model.ChannelPricingTier) {
		input, output := 3.0, 6.0
		normalized := model.ChannelOfficialPricing{
			Currency: "USD",
			Unit:     "per_1m_token",
			Tiers: []model.ChannelPricingTier{{
				RangeName:           "Default",
				InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
				OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
				Unit:                "per_1m_token",
			}},
			ChannelPrice:      channelTier,
			ChannelPriceTiers: tierList,
		}
		encoded, err := common.Marshal(normalized)
		require.NoError(t, err)
		_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
			ChannelId:         channelID,
			Provider:          "test",
			ModelName:         modelName,
			Currency:          "USD",
			OfficialPricing:   `{}`,
			NormalizedPricing: string(encoded),
			Source:            "test",
			FetchedAt:         100,
		}})
		require.NoError(t, err)
	}

	tier := func(input, output float64) *model.ChannelPricingTier {
		return &model.ChannelPricingTier{
			RangeName:           "Default",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
			Unit:                "per_1m_token",
		}
	}

	// 第一次快照：渠道价只在单档 ChannelPrice。
	write(tier(2, 4), nil)
	before := channelOfficialPriceSnapshot(channelID)
	require.Contains(t, before, modelName)

	// 第二次快照：单档 ChannelPrice 不变，只新增/改动多档 ChannelPriceTiers。
	// 这代表真实上游把渠道价改成阶梯计价的场景。
	write(tier(2, 4), []model.ChannelPricingTier{*tier(1.5, 3)})
	after := channelOfficialPriceSnapshot(channelID)
	require.Contains(t, after, modelName)

	require.NotEqual(t, before[modelName].fingerprint, after[modelName].fingerprint,
		"channel price tier changes must alter the snapshot fingerprint so repricing triggers")
	require.Equal(t, []string{modelName},
		channelOfficialPriceChanged(before, after, []string{modelName}),
		"a ChannelPriceTiers-only upstream change must be detected as a price change")
}


// The shared sync fingerprint must include non-token billable components and
// effective/FX/source contract fields, not only input/output tier headlines.
func TestChannelOfficialPriceFingerprintIncludesComponentsAndSourceContract(t *testing.T) {
	input, output := model.MoneyFromFloat(1), model.MoneyFromFloat(2)
	componentBefore := model.ChannelOfficialPricing{
		Currency: "CNY", SourceCurrency: "CNY", NormalizedCurrency: "USD",
		FXRateToUSD: 0.14, FXSource: "official-fx", FXTimestamp: 100,
		Unit: "per_1m_token", Source: "vendor-a",
		Tiers: []model.ChannelPricingTier{{
			RangeName: "default", InputPerMillionUSD: &input,
			OutputPerMillionUSD: &output, Unit: "per_1m_token",
		}},
		ComponentPrices: []model.ChannelPricingComponent{{
			Type: "audio_generation", Unit: "per_call", USD: model.MoneyFromFloat(0.1),
		}},
		EffectiveFrom: 1000, EffectiveUntil: 2000,
	}
	componentAfter := componentBefore
	componentAfter.ComponentPrices = []model.ChannelPricingComponent{{
		Type: "audio_generation", Unit: "per_call", USD: model.MoneyFromFloat(0.2),
	}}
	require.NotEqual(t, channelOfficialPriceFingerprintFull(componentBefore),
		channelOfficialPriceFingerprintFull(componentAfter),
		"per-call component price changes must be visible to automatic repricing")

	fxAfter := componentBefore
	fxAfter.FXRateToUSD = 0.15
	fxAfter.FXTimestamp = 101
	require.NotEqual(t, channelOfficialPriceFingerprintFull(componentBefore),
		channelOfficialPriceFingerprintFull(fxAfter),
		"source FX changes must be part of the pricing fingerprint")

	effectiveAfter := componentBefore
	effectiveAfter.EffectiveFrom = 1100
	require.NotEqual(t, channelOfficialPriceFingerprintFull(componentBefore),
		channelOfficialPriceFingerprintFull(effectiveAfter),
		"effective-date changes must be part of the pricing fingerprint")
}


// Expression-only and channel-quote-only rows must participate in Uter Route
// change detection even when no absolute official tier is published.
func TestChannelOfficialPriceSnapshotTracksExpressionOnlyRows(t *testing.T) {
	setupBatchPricingDB(t)

	const channelID = 1
	const modelName = "expression-only-model"
	write := func(expression string) {
		view := model.ChannelOfficialPricing{
			Unit: "tiered_expr", BillingMode: "tiered_expr",
			BillingExpr: expression, ExpressionStatus: "EXECUTABLE",
			ChannelPrice: &model.ChannelPricingTier{
				RangeName: "default", Unit: "tiered_expr",
			},
		}
		encoded, err := common.Marshal(view)
		require.NoError(t, err)
		_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
			ChannelId: channelID, Provider: "uterroute", ModelName: modelName,
			Currency: "USD", OfficialPricing: `{}`,
			NormalizedPricing: string(encoded), Source: "uterroute", FetchedAt: 100,
		}})
		require.NoError(t, err)
	}

	write(`tier("base", p * 0.000001)`)
	before := channelOfficialPriceSnapshot(channelID)
	require.Contains(t, before, modelName)
	write(`tier("base", p * 0.000002)`)
	after := channelOfficialPriceSnapshot(channelID)
	require.Contains(t, after, modelName)
	require.NotEqual(t, before[modelName].fingerprint, after[modelName].fingerprint)
	require.Equal(t, []string{modelName},
		channelOfficialPriceChanged(before, after, []string{modelName}),
		"an expression-only quote change must trigger sale-price recalculation")
}
