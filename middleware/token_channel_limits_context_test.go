package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

func TestSetupContextForTokenInjectsChannelLimits(t *testing.T) {
	ctx := newTokenAutoGroupsContext()
	token := &model.Token{Id: 1, UserId: 2}
	require.NoError(t, token.SetChannelLimits([]string{"Claude-Max", "GPT-Pro"}))

	require.NoError(t, SetupContextForToken(ctx, token))
	value, ok := common.GetContextKey(ctx, constant.ContextKeyTokenChannelLimits)
	require.True(t, ok)
	assert.Equal(t, []string{"Claude-Max", "GPT-Pro"}, value)
}

func TestSetupContextForTokenOmitsChannelLimitsWhenUnbound(t *testing.T) {
	ctx := newTokenAutoGroupsContext()
	token := &model.Token{Id: 1, UserId: 2}

	require.NoError(t, SetupContextForToken(ctx, token))
	_, ok := common.GetContextKey(ctx, constant.ContextKeyTokenChannelLimits)
	assert.False(t, ok, "unbound token must not create a channel filter")
}

func TestSetupContextForTokenMalformedChannelLimitsFailsClosed(t *testing.T) {
	ctx := newTokenAutoGroupsContext()
	token := &model.Token{Id: 1, UserId: 2, ChannelLimits: `not-json`}

	require.NoError(t, SetupContextForToken(ctx, token))
	value, ok := common.GetContextKey(ctx, constant.ContextKeyTokenChannelLimits)
	require.True(t, ok, "malformed binding must inject a restrictive filter")
	assert.Equal(t, []string{}, value)
}
