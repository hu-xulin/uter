package controller

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// helper: insert one channel with keys and a model list, return its id.
func newMonitorScopeChannel(t *testing.T, models string) int {
	t.Helper()
	baseURL := "https://channel.example.invalid/v1"
	channel := model.Channel{
		Type: constant.ChannelTypeOpenAI, Name: "scope-test-channel",
		BaseURL: &baseURL, Key: "sk-scope-key", Models: models, Group: "default",
		Status: common.ChannelStatusEnabled,
	}
	require.NoError(t, channel.Insert())
	return channel.Id
}

// Round-two defect #5 / cases M07/M08: a channel-backed monitor request must
// not trust client-supplied Models. The server re-reads the channel and rejects
// any model outside the channel's current selling set.
func TestNormalizeUpstreamMonitorRequestRejectsForeignModels(t *testing.T) {
	setupModelListControllerTestDB(t)
	channelID := newMonitorScopeChannel(t, "sold-a,sold-b")

	req := upstreamMonitorTaskRequest{
		Name:                "scope-check",
		ChannelID:           channelID,
		Models:              []string{"sold-a", "not-sold-elsewhere"},
		Protocol:            "openai",
		CheckIntervalMinute: 30,
	}
	err := normalizeUpstreamMonitorRequest(&req)
	require.Error(t, err, "a model outside the channel must be rejected")
	assert.Contains(t, err.Error(), "not-sold-elsewhere")
}

// When the client omits models, the server fills the full current channel set.
func TestNormalizeUpstreamMonitorRequestUsesChannelModelsWhenEmpty(t *testing.T) {
	setupModelListControllerTestDB(t)
	channelID := newMonitorScopeChannel(t, "sold-a,sold-b")

	req := upstreamMonitorTaskRequest{
		Name:                "all-models",
		ChannelID:           channelID,
		Protocol:            "openai",
		CheckIntervalMinute: 30,
	}
	require.NoError(t, normalizeUpstreamMonitorRequest(&req))
	assert.ElementsMatch(t, []string{"sold-a", "sold-b"}, req.Models,
		"empty models means: monitor the channel's current selling set")
}

// Legacy (non-channel) tasks keep their explicit models; no channel to validate against.
func TestNormalizeUpstreamMonitorRequestLegacyKeepsModels(t *testing.T) {
	req := upstreamMonitorTaskRequest{
		Name:                "legacy",
		BaseURL:             "https://legacy.example.invalid/v1",
		Models:              []string{"any-model"},
		Protocol:            "openai",
		CheckIntervalMinute: 30,
	}
	require.NoError(t, normalizeUpstreamMonitorRequest(&req))
	assert.Equal(t, []string{"any-model"}, req.Models)
}

// Guard: a whitespace-only foreign model string must be trimmed before compare.
func TestNormalizeUpstreamMonitorRequestTrimsBeforeScopeCheck(t *testing.T) {
	setupModelListControllerTestDB(t)
	channelID := newMonitorScopeChannel(t, "sold-a")

	req := upstreamMonitorTaskRequest{
		Name:                "trim-check",
		ChannelID:           channelID,
		Models:              []string{"  sold-a  "},
		Protocol:            "openai",
		CheckIntervalMinute: 30,
	}
	require.NoError(t, normalizeUpstreamMonitorRequest(&req))
	require.Len(t, req.Models, 1)
	assert.True(t, strings.TrimSpace(req.Models[0]) == "sold-a")
}


// Explicit false keeps a fixed selection even when it currently contains all
// models; later channel additions must not silently expand that selection.
func TestNormalizeUpstreamMonitorRequestPreservesExplicitFollowFalse(t *testing.T) {
	setupModelListControllerTestDB(t)
	channelID := newMonitorScopeChannel(t, "sold-a,sold-b")
	follow := false
	req := upstreamMonitorTaskRequest{
		Name: "fixed-all-current", ChannelID: channelID,
		Models: []string{"sold-a", "sold-b"}, FollowChannelModels: &follow,
		Protocol: "openai", CheckIntervalMinute: 30,
	}
	require.NoError(t, normalizeUpstreamMonitorRequest(&req))
	require.NotNil(t, req.FollowChannelModels)
	assert.False(t, *req.FollowChannelModels)
	assert.ElementsMatch(t, []string{"sold-a", "sold-b"}, req.Models)
}

func TestNormalizeUpstreamMonitorRequestExplicitFollowTrueUsesAllChannelModels(t *testing.T) {
	setupModelListControllerTestDB(t)
	channelID := newMonitorScopeChannel(t, "sold-a,sold-b")
	follow := true
	req := upstreamMonitorTaskRequest{
		Name: "follow-all", ChannelID: channelID,
		Models: []string{"sold-a"}, FollowChannelModels: &follow,
		Protocol: "openai", CheckIntervalMinute: 30,
	}
	require.NoError(t, normalizeUpstreamMonitorRequest(&req))
	require.NotNil(t, req.FollowChannelModels)
	assert.True(t, *req.FollowChannelModels)
	assert.ElementsMatch(t, []string{"sold-a", "sold-b"}, req.Models)
}
