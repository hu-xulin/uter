package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestTokenChannelLimitsRoundTrip(t *testing.T) {
	var token Token
	require.NoError(t, token.SetChannelLimits([]string{"Claude-Max", "GPT-Pro"}))
	assert.JSONEq(t, `["Claude-Max","GPT-Pro"]`, token.ChannelLimits)
	assert.Equal(t, []string{"Claude-Max", "GPT-Pro"}, token.GetChannelLimits())
}

func TestTokenChannelLimitsEmptyIsNoRestriction(t *testing.T) {
	var token Token
	require.NoError(t, token.SetChannelLimits(nil))
	assert.Equal(t, "", token.ChannelLimits)
	assert.Empty(t, token.GetChannelLimits())
}

func TestTokenChannelLimitsMalformedJSONFailsClosed(t *testing.T) {
	token := Token{ChannelLimits: `not-json`}
	names, restricted := token.GetChannelLimitsFilter()
	assert.Empty(t, names)
	assert.True(t, restricted, "malformed binding must restrict, not widen")

	token.ChannelLimits = `[]`
	names, restricted = token.GetChannelLimitsFilter()
	assert.Empty(t, names)
	assert.True(t, restricted, "explicit empty binding must restrict to zero channels")

	token.ChannelLimits = ``
	_, restricted = token.GetChannelLimitsFilter()
	assert.False(t, restricted, "unbound token has no channel filter")
}

func TestTokenUpdatePersistsChannelLimits(t *testing.T) {
	// Token.Update() writes an explicit Select() whitelist. channel_limits must
	// be in that whitelist or a saved restriction silently disappears.
	previous := DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Token{}))
	DB = db
	t.Cleanup(func() { DB = previous })

	token := Token{UserId: 7, Name: "bind", Key: "channel-bind-key"}
	require.NoError(t, token.SetChannelLimits([]string{"Claude-Max", "GPT-Pro"}))
	require.NoError(t, token.Insert())

	token.Name = "bind-renamed"
	require.NoError(t, token.SetChannelLimits([]string{"GPT-Pro"}))
	require.NoError(t, token.Update())

	reloaded, err := GetTokenById(token.Id)
	require.NoError(t, err)
	assert.Equal(t, "bind-renamed", reloaded.Name)
	assert.Equal(t, []string{"GPT-Pro"}, reloaded.GetChannelLimits())
}
