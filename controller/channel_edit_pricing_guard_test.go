package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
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

type preservePricingModeCase struct {
	name                  string
	originMode            string
	originDraft           bool
	nextMode              string
	settingsProvided      bool
	pricingIdentityChange bool
	reVerificationPending bool
	wantPreserved         bool
	wantMode              string
}

func TestPreserveVerifiedPricingModeOnEdit(t *testing.T) {
	cases := []preservePricingModeCase{
		{
			name:             "stale pending editor snapshot",
			originMode:       dto.ChannelPricingModeScopedActive,
			nextMode:         dto.ChannelPricingModeScopedPending,
			settingsProvided: true,
			wantPreserved:    true,
			wantMode:         dto.ChannelPricingModeScopedActive,
		},
		{
			name:             "settings omitted",
			originMode:       dto.ChannelPricingModeScopedActive,
			nextMode:         dto.ChannelPricingModeScopedPending,
			settingsProvided: false,
			wantPreserved:    false,
			wantMode:         dto.ChannelPricingModeScopedPending,
		},
		{
			name:                  "pricing identity changed",
			originMode:            dto.ChannelPricingModeScopedActive,
			nextMode:              dto.ChannelPricingModeScopedPending,
			settingsProvided:      true,
			pricingIdentityChange: true,
			wantPreserved:         false,
			wantMode:              dto.ChannelPricingModeScopedPending,
		},
		{
			name:                  "re-verification pending",
			originMode:            dto.ChannelPricingModeScopedActive,
			nextMode:              dto.ChannelPricingModeScopedPending,
			settingsProvided:      true,
			reVerificationPending: true,
			wantPreserved:         false,
			wantMode:              dto.ChannelPricingModeScopedPending,
		},
		{
			name:             "origin already pending",
			originMode:       dto.ChannelPricingModeScopedPending,
			nextMode:         dto.ChannelPricingModeScopedPending,
			settingsProvided: true,
			wantPreserved:    false,
			wantMode:         dto.ChannelPricingModeScopedPending,
		},
		{
			name:             "next already active",
			originMode:       dto.ChannelPricingModeScopedActive,
			nextMode:         dto.ChannelPricingModeScopedActive,
			settingsProvided: true,
			wantPreserved:    false,
			wantMode:         dto.ChannelPricingModeScopedActive,
		},
		{
			name:             "draft origin",
			originMode:       dto.ChannelPricingModeScopedActive,
			originDraft:      true,
			nextMode:         dto.ChannelPricingModeScopedPending,
			settingsProvided: true,
			wantPreserved:    false,
			wantMode:         dto.ChannelPricingModeScopedPending,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			originRaw, err := common.Marshal(dto.ChannelOtherSettings{
				Draft:       tc.originDraft,
				PricingMode: tc.originMode,
			})
			require.NoError(t, err)
			origin := &model.Channel{OtherSettings: string(originRaw)}
			next := &PatchChannel{}
			next.SetOtherSettings(dto.ChannelOtherSettings{PricingMode: tc.nextMode})

			got := preserveVerifiedPricingModeOnEdit(
				next,
				origin,
				tc.settingsProvided,
				tc.pricingIdentityChange,
				tc.reVerificationPending,
			)

			assert.Equal(t, tc.wantPreserved, got)
			assert.Equal(t, tc.wantMode, next.GetOtherSettings().PricingMode)
		})
	}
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
