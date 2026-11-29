package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// TestPruneHiddenUterRouteModelsMarksReviewWithoutChangingSelection pins the
// operator-model-selection boundary. A hidden upstream model may be parked for
// review, but a sync may never shrink channel.Models or delete its price row.
func TestPruneHiddenUterRouteModelsMarksReviewWithoutChangingSelection(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.ChannelModelPricing{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	const channelID = 71
	const originalModels = "hidden-direct,hidden-alias,kept-direct"
	mapping := `{"hidden-alias":"hidden-upstream"}`
	channel := &model.Channel{
		Id:           channelID,
		Key:          "sk-test",
		Models:       originalModels,
		ModelMapping: &mapping,
	}
	require.NoError(t, db.Create(channel).Error)

	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		Source:   "uterroute-official",
	})
	require.NoError(t, err)
	autoPrice, err := common.Marshal(model.ChannelInternalPricing{
		Mode:   "multiply",
		Source: "uterroute-discount",
	})
	require.NoError(t, err)
	operatorPrice, err := common.Marshal(model.ChannelInternalPricing{
		Mode:   "multiply",
		Source: "operator",
	})
	require.NoError(t, err)

	rows := []model.ChannelModelPricing{
		{
			ChannelId:         channelID,
			Provider:          "uterroute",
			ModelName:         "hidden-direct",
			Currency:          "USD",
			OfficialPricing:   `{"raw":"direct"}`,
			NormalizedPricing: string(normalized),
			InternalPricing:   string(autoPrice),
			PricingSource:     "uterroute-official",
			PricingOwner:      model.ChannelPricingOwnerAuto,
			PricingStatus:     model.ChannelPricingStatusConfigured,
		},
		{
			ChannelId:         channelID,
			Provider:          "uterroute",
			ModelName:         "hidden-alias",
			Currency:          "USD",
			OfficialPricing:   `{"raw":"alias"}`,
			NormalizedPricing: string(normalized),
			InternalPricing:   string(operatorPrice),
			PricingSource:     "uterroute-official",
			PricingOwner:      model.ChannelPricingOwnerOperator,
			PricingStatus:     model.ChannelPricingStatusConfigured,
		},
		{
			ChannelId:         channelID,
			Provider:          "uterroute",
			ModelName:         "kept-direct",
			Currency:          "USD",
			OfficialPricing:   `{"raw":"kept"}`,
			NormalizedPricing: string(normalized),
			InternalPricing:   string(autoPrice),
			PricingSource:     "uterroute-official",
			PricingOwner:      model.ChannelPricingOwnerAuto,
			PricingStatus:     model.ChannelPricingStatusConfigured,
		},
	}
	require.NoError(t, db.Create(&rows).Error)

	PruneHiddenUterRouteModels(channel, []string{"hidden-upstream", "hidden-direct"})

	require.Equal(t, originalModels, channel.Models)
	require.Equal(t, []string{"hidden-direct", "hidden-alias", "kept-direct"}, channel.GetModels())

	var stored model.Channel
	require.NoError(t, db.First(&stored, channelID).Error)
	require.Equal(t, originalModels, stored.Models)

	var after []model.ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ?", channelID).Order("model_name").Find(&after).Error)
	require.Len(t, after, 3, "hidden models must keep their price rows")
	byName := map[string]model.ChannelModelPricing{}
	for _, row := range after {
		byName[row.ModelName] = row
	}

	hiddenDirect := byName["hidden-direct"]
	require.Equal(t, model.ChannelPricingStatusNeedsReview, hiddenDirect.PricingStatus)
	require.Empty(t, hiddenDirect.InternalPricing, "automatic sale price must be cleared")
	require.Empty(t, hiddenDirect.PricingOwner)
	require.NotEmpty(t, hiddenDirect.OfficialPricing, "official payload must survive review")
	var directView model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(hiddenDirect.NormalizedPricing, &directView))
	require.True(t, directView.NeedsReview)
	require.Contains(t, directView.ReviewReasons, "UPSTREAM_HIDDEN_MODEL")

	hiddenAlias := byName["hidden-alias"]
	require.Equal(t, model.ChannelPricingStatusNeedsReview, hiddenAlias.PricingStatus)
	require.Equal(t, string(operatorPrice), hiddenAlias.InternalPricing, "operator price is preserved but gated")
	require.Equal(t, model.ChannelPricingOwnerOperator, hiddenAlias.PricingOwner)
	var aliasView model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(hiddenAlias.NormalizedPricing, &aliasView))
	require.True(t, aliasView.NeedsReview)
	require.Contains(t, aliasView.ReviewReasons, "UPSTREAM_HIDDEN_MODEL")

	kept := byName["kept-direct"]
	require.Equal(t, model.ChannelPricingStatusConfigured, kept.PricingStatus)
	require.Equal(t, string(autoPrice), kept.InternalPricing)
	var keptView model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(kept.NormalizedPricing, &keptView))
	assert.False(t, keptView.NeedsReview)
	assert.NotContains(t, keptView.ReviewReasons, "UPSTREAM_HIDDEN_MODEL")
}
