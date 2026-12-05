package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

func TestParkChannelForPricingReverificationDisablesChannelAndAbilities(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	channel := &model.Channel{
		Name:   "edit-pricing-guard",
		Type:   constant.ChannelTypeUterRoute,
		Key:    "old-key",
		Models: "qwen-plus",
		Status: common.ChannelStatusEnabled,
	}
	require.NoError(t, db.Create(channel).Error)
	require.NoError(t, db.Create(&model.Ability{
		Group: "default", Model: "qwen-plus", ChannelId: channel.Id, Enabled: true,
	}).Error)

	require.NoError(t, parkChannelForPricingReverification(channel.Id))

	var stored model.Channel
	require.NoError(t, db.First(&stored, "id = ?", channel.Id).Error)
	assert.Equal(t, common.ChannelStatusUnknown, stored.Status)
	var abilities []model.Ability
	require.NoError(t, db.Where("channel_id = ?", channel.Id).Find(&abilities).Error)
	require.Len(t, abilities, 1)
	assert.False(t, abilities[0].Enabled)
}

func TestUterRouteEditGuardParksChannelBeforePriceReadFailure(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	channel := &model.Channel{
		Name:   "uterroute-edit-guard",
		Type:   constant.ChannelTypeUterRoute,
		Key:    "old-key",
		Models: "qwen-plus",
		Status: common.ChannelStatusEnabled,
	}
	require.NoError(t, db.Create(channel).Error)
	require.NoError(t, db.Create(&model.Ability{
		Group: "default", Model: "qwen-plus", ChannelId: channel.Id, Enabled: true,
	}).Error)
	require.NoError(t, db.Migrator().DropTable(&model.ChannelModelPricing{}))

	err := applyUterRouteEditPriceGuard(channel.Id, uterRouteCredentialReviewReason)
	require.Error(t, err, "missing pricing storage must abort edit verification")
	var stored model.Channel
	require.NoError(t, db.First(&stored, "id = ?", channel.Id).Error)
	assert.Equal(t, common.ChannelStatusUnknown, stored.Status,
		"the channel must be disabled before the guard attempts price reads")
	var abilities []model.Ability
	require.NoError(t, db.Where("channel_id = ?", channel.Id).Find(&abilities).Error)
	require.Len(t, abilities, 1)
	assert.False(t, abilities[0].Enabled)
}
