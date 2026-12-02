package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTokenCacheMACBindsChannelLimits guards the routing allow-list carried in
// the token cache. ChannelLimits is json:"-" on Token, so the cache signature
// must add it explicitly the same way AutoGroups is added. Without this, a
// cached snapshot created before (or without) the allow-list keeps a valid MAC
// and is served with no channel restriction, which lets one token reach every
// channel in its group -- the exact cross-group routing failure operators see.
func TestTokenCacheMACBindsChannelLimits(t *testing.T) {
	base := Token{
		Id:    1224,
		Name:  "Claude-Basic测试专用",
		Group: "default",
		Key:   "sk-token-cache-mac-test",
	}
	require.NoError(t, base.SetChannelLimits([]string{"Claude-Basic"}))

	restricted := base
	unrestricted := base
	unrestricted.ChannelLimits = ""

	macRestricted, err := restricted.cacheMAC()
	require.NoError(t, err)
	macUnrestricted, err := unrestricted.cacheMAC()
	require.NoError(t, err)

	assert.NotEqual(t, macRestricted, macUnrestricted,
		"cache MAC must change with ChannelLimits so a stale/unsigned allow-list cannot be served")

	differentList := base
	require.NoError(t, differentList.SetChannelLimits([]string{"Claude-Pro"}))
	macDifferentList, err := differentList.cacheMAC()
	require.NoError(t, err)
	assert.NotEqual(t, macRestricted, macDifferentList,
		"cache MAC must distinguish different allow-lists")
}
