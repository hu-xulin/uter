package controller

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func seedChannelWithAbility(t *testing.T, name string, group string, status int) {
	t.Helper()
	channel := model.Channel{Name: name, Type: 1, Status: status, Group: group, BaseURL: new(string)}
	require.NoError(t, model.DB.Create(&channel).Error)
	ability := model.Ability{ChannelId: channel.Id, Group: group, Model: "test-model", Enabled: true}
	require.NoError(t, model.DB.Create(&ability).Error)
}

func setupChannelLimitsTest(t *testing.T, userGroup string) *gin.Context {
	t.Helper()
	db := setupTokenControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.Channel{}, &model.Ability{}, &model.Option{}))

	user := model.User{Id: 42, Username: "channel-bind-user", Group: userGroup, Role: common.RoleCommonUser}
	require.NoError(t, db.Create(&user).Error)

	ctx, _ := newAuthenticatedContext(t, "PUT", "/api/token/", nil, 42)
	return ctx
}

func TestSetTokenChannelLimitsAcceptsVisibleChannel(t *testing.T) {
	ctx := setupChannelLimitsTest(t, "default")
	seedChannelWithAbility(t, "Claude-Max", "default", common.ChannelStatusEnabled)

	token := model.Token{UserId: 42, Key: "bind-key"}
	ok := setTokenChannelLimits(ctx, &token, []string{"Claude-Max"})
	require.True(t, ok, "a channel in the user's usable group must be bindable")
	assert.Equal(t, []string{"Claude-Max"}, token.GetChannelLimits())
}

func TestSetTokenChannelLimitsRejectsOtherGroupChannel(t *testing.T) {
	ctx := setupChannelLimitsTest(t, "default")
	seedChannelWithAbility(t, "Secret-VIP-Channel", "vip", common.ChannelStatusEnabled)

	token := model.Token{UserId: 42, Key: "bind-key"}
	ok := setTokenChannelLimits(ctx, &token, []string{"Secret-VIP-Channel"})
	assert.False(t, ok, "a channel outside the user's group must be rejected")
	assert.Empty(t, token.GetChannelLimits())
}

func TestSetTokenChannelLimitsRejectsDisabledChannel(t *testing.T) {
	ctx := setupChannelLimitsTest(t, "default")
	seedChannelWithAbility(t, "Disabled-Channel", "default", common.ChannelStatusManuallyDisabled)

	token := model.Token{UserId: 42, Key: "bind-key"}
	ok := setTokenChannelLimits(ctx, &token, []string{"Disabled-Channel"})
	assert.False(t, ok, "a disabled channel must not be bindable")
}

func TestSetTokenChannelLimitsRejectsEmptyBinding(t *testing.T) {
	ctx := setupChannelLimitsTest(t, "default")
	token := model.Token{UserId: 42, Key: "bind-key"}
	require.NoError(t, token.SetChannelLimits([]string{"Old-Channel"}))

	ok := setTokenChannelLimits(ctx, &token, []string{})
	require.False(t, ok, "channel binding is mandatory and must not be cleared")
	assert.Equal(t, []string{"Old-Channel"}, token.GetChannelLimits())
}
