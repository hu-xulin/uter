package controller

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// Round-two defect #4 / case CE06: the Uter.api dedicated create endpoint must
// honour an idempotency key. A retried submit must return the SAME channels and
// must not create a second set of channels. Before the fix the key was ignored
// (the request struct had no such field) so every retry duplicated channels.
func TestCreateUterAPIChannelsIdempotent(t *testing.T) {
	setupUterAPIRecipeDB(t)
	newUterAPISlotServer(t)

	const body = `{"idempotency_key":"wizard-idem-12345","slots":[
		{"name":"Uter.api-claude-idem","group":"Claude-max","keys":["claude-key"]}
	]}`

	first := runUterAPICreate(t, body)
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	assert.Contains(t, first.Body.String(), `"created":1`)

	allAfterFirst, err := model.GetAllChannels(0, 100, true, true)
	require.NoError(t, err)
	countUterAPI := func(channels []*model.Channel) int {
		n := 0
		for _, ch := range channels {
			if ch.Type == constant.ChannelTypeUterAPI {
				n++
			}
		}
		return n
	}
	require.Equal(t, 1, countUterAPI(allAfterFirst))

	// Retry with the same key: no new channel, and the same channel id returned.
	second := runUterAPICreate(t, body)
	require.Equal(t, http.StatusOK, second.Code, second.Body.String())
	allAfterSecond, err := model.GetAllChannels(0, 100, true, true)
	require.NoError(t, err)
	assert.Equal(t, 1, countUterAPI(allAfterSecond),
		"a retried create must not duplicate channels")
	assert.Contains(t, second.Body.String(), `"reused":true`)
}
