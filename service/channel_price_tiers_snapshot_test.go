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
