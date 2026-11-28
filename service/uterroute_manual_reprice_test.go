package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// The manual panel sync must flow a newly written official price into the
// configured sale-price rule. Writing the row alone leaves the sale price
// stale and also hides the change from the next scheduled sync.
func TestUpsertUterRouteChannelPricingAndRepriceAppliesRule(t *testing.T) {
	setupBatchPricingDB(t)

	setting := ChannelPricingScheduleSetting{
		Channels: map[string]ChannelPricingSchedule{
			"1": {
				Enabled: true, ApplyOnSync: true,
				Basis: BatchPricingBasisOfficial,
				Mode:  BatchPricingModeDiscount, Value: 0.5,
			},
		},
	}
	raw, err := common.Marshal(setting)
	require.NoError(t, err)
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{ChannelPricingScheduleKey: string(raw)}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	written, repriced, err := UpsertUterRouteChannelPricingAndReprice(
		1, []string{"model-a"}, []model.ChannelOfficialPricingRecord{batchOfficialRecord(1, "model-a")},
	)
	require.NoError(t, err)
	require.Equal(t, 1, written)
	require.Equal(t, 1, repriced, "a configured rule must reprice on the manual sync path")

	rows, err := model.ListChannelModelPricing(1)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	var pricing model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(rows[0].InternalPricing, &pricing))
	require.Equal(t, 1.5, pricing.InputUSDPerMillion.Float64(), "official 3 * 0.5")
}

// Without a configured rule the helper is a no-op for repricing but still
// persists the official pricing rows.
func TestUpsertUterRouteChannelPricingAndRepriceNoRule(t *testing.T) {
	setupBatchPricingDB(t)
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	written, repriced, err := UpsertUterRouteChannelPricingAndReprice(
		1, []string{"model-a"}, []model.ChannelOfficialPricingRecord{batchOfficialRecord(1, "model-a")},
	)
	require.NoError(t, err)
	require.Equal(t, 1, written)
	require.Equal(t, 0, repriced)
}
