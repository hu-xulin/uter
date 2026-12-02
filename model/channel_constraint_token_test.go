package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uter-ai/uter/dto"
)

func TestChannelSatisfiesTokenChannelFilter(t *testing.T) {
	claude := &Channel{Id: 11, Name: "Claude-Max"}
	gpt := &Channel{Id: 12, Name: "GPT-Pro"}
	filter := dto.ChannelFilter{
		Kind:                dto.FilterTokenChannel,
		AllowedChannelNames: []string{"Claude-Max"},
	}

	ok, kind := ChannelSatisfiesFilters(claude, "claude-3", []dto.ChannelFilter{filter})
	assert.True(t, ok, "bound channel must pass")
	assert.Empty(t, kind)

	ok, kind = ChannelSatisfiesFilters(gpt, "gpt-4", []dto.ChannelFilter{filter})
	assert.False(t, ok, "unbound channel must be rejected")
	assert.Equal(t, dto.FilterTokenChannel, kind)
}

func TestChannelSatisfiesTokenChannelFilterEmptyFailsClosed(t *testing.T) {
	any := &Channel{Id: 9, Name: "Any-Channel"}
	ok, kind := ChannelSatisfiesFilters(any, "any-model", []dto.ChannelFilter{
		{Kind: dto.FilterTokenChannel},
	})
	assert.False(t, ok, "empty allow-list must not widen the token to any channel")
	assert.Equal(t, dto.FilterTokenChannel, kind)
}

func TestFilterCandidateIDsHonourTokenChannelBinding(t *testing.T) {
	previous := channelsIDM
	channelsIDM = map[int]*Channel{
		11: {Id: 11, Name: "Claude-Max"},
		12: {Id: 12, Name: "GPT-Pro"},
	}
	t.Cleanup(func() { channelsIDM = previous })

	kept, emptied := filterCandidateIDs(
		[]int{11, 12}, "claude-3", []dto.ChannelFilter{
			{Kind: dto.FilterTokenChannel, AllowedChannelNames: []string{"Claude-Max"}},
		})
	assert.Equal(t, []int{11}, kept)
	assert.Empty(t, emptied)
}
