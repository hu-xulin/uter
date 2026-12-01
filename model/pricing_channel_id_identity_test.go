/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
Licensed work, or (at your option) any later version.
*/
package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regression: the pricing payload keyed per-channel prices by display name.
// Two channels sharing a name (rename / delete-and-recreate) collapsed into a
// single map entry, so the plaza could show one channel's configured price for
// a different channel. The ID-keyed view must keep them distinct, while the
// legacy name-keyed map stays for backward compatibility.
func TestChannelPricesByIDKeepsSameNameChannelsDistinct(t *testing.T) {
	byID := map[int]channelInternalPrice{
		101: {channelID: 101, channelName: "共享渠道名", quotaType: 0, modelRatio: 1.0, inputUSD: 2.0},
		202: {channelID: 202, channelName: "共享渠道名", quotaType: 0, modelRatio: 2.0, inputUSD: 4.0},
	}

	entries := buildChannelPricesByID(byID)
	require.Len(t, entries, 2, "two channels sharing a name must yield two ID-keyed entries")

	first, ok := entries["101"]
	require.True(t, ok, "ID-keyed entry must exist")
	assert.Equal(t, 101, first.ChannelID)
	assert.Equal(t, "共享渠道名", first.Name)
	assert.InDelta(t, 1.0, first.ModelRatio, 0.0001)

	second, ok := entries["202"]
	require.True(t, ok)
	assert.Equal(t, 202, second.ChannelID)
	assert.InDelta(t, 2.0, second.ModelRatio, 0.0001, "each channel keeps its own configured price")
}

// A renamed channel keeps its ID; the ID-keyed view must surface the current
// name instead of the stale one, so the plaza never binds a price to a name
// that no longer exists.
func TestChannelPricesByIDTracksRename(t *testing.T) {
	byID := map[int]channelInternalPrice{
		7: {channelID: 7, channelName: "旧名称", quotaType: 0, modelRatio: 3.0, inputUSD: 6.0},
	}

	entries := buildChannelPricesByID(byID)
	entry, ok := entries["7"]
	require.True(t, ok)
	assert.Equal(t, "旧名称", entry.Name)

	// Same ID, new display name: ID key unchanged, name follows the channel.
	byID[7] = channelInternalPrice{channelID: 7, channelName: "新名称", quotaType: 0, modelRatio: 3.0, inputUSD: 6.0}
	entries = buildChannelPricesByID(byID)
	entry, ok = entries["7"]
	require.True(t, ok)
	assert.Equal(t, "新名称", entry.Name, "rename must not orphan the ID-keyed price")
}
