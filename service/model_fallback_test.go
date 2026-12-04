package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relaykit/types"
)

func TestChannelModelFallbackAllowedIsExactNameWhitelist(t *testing.T) {
	for _, name := range []string{"Claude-Basic", "Claude-Pro", " Claude-Basic "} {
		assert.True(t, ChannelModelFallbackAllowed(name), name)
	}
	for _, name := range []string{"", "claude-basic", "Claude-Basic-2", "GPT-Pro", "Claude"} {
		assert.False(t, ChannelModelFallbackAllowed(name), name)
	}
}

func TestIsModelUnavailableErrorOnlyMatchesModelMissing(t *testing.T) {
	cases := []struct {
		name string
		err  *types.NewAPIError
		want bool
	}{
		{"nil", nil, false},
		{"model_not_found code", types.NewError(fmt.Errorf("upstream failed"), types.ErrorCodeModelNotFound), true},
		{"404 model does not exist", types.NewErrorWithStatusCode(fmt.Errorf(`upstream returned 404: {"error":{"message":"The model does not exist"}}`), types.ErrorCodeBadResponseStatusCode, http.StatusNotFound), true},
		{"400 invalid model", types.NewErrorWithStatusCode(fmt.Errorf("invalid model parameter"), types.ErrorCodeBadResponseStatusCode, http.StatusBadRequest), true},
		{"401 auth", types.NewErrorWithStatusCode(fmt.Errorf("invalid api key"), types.ErrorCodeBadResponseStatusCode, http.StatusUnauthorized), false},
		{"429 rate limit", types.NewErrorWithStatusCode(fmt.Errorf("model overloaded"), types.ErrorCodeBadResponseStatusCode, http.StatusTooManyRequests), false},
		{"404 route missing", types.NewErrorWithStatusCode(fmt.Errorf("not found"), types.ErrorCodeBadResponseStatusCode, http.StatusNotFound), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsModelUnavailableError(tc.err))
		})
	}
}

func TestResolveFallbackModelChoosesCheapestAdvertisedSameChannelModel(t *testing.T) {
	ResetModelFallbackCacheForTest()
	defer ResetModelFallbackCacheForTest()
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		assert.Equal(t, "/v1/models", r.URL.Path)
		_, _ = w.Write([]byte(`{"data":[{"id":"upstream-sonnet"},{"id":"upstream-haiku"},{"id":"upstream-opus"}]}`))
	}))
	defer server.Close()

	previous := fallbackModelPriceResolver
	t.Cleanup(func() { fallbackModelPriceResolver = previous })
	prices := map[string]float64{
		"alias-sonnet": 3,
		"alias-haiku":  1,
		"alias-opus":   2,
	}
	fallbackModelPriceResolver = func(_ int, modelName string) fallbackModelPrice {
		if price, ok := prices[modelName]; ok {
			return fallbackModelPrice{value: price, source: "test_price", rank: 1}
		}
		return fallbackModelPrice{}
	}

	channel := &model.Channel{Id: 42, Name: "Claude-Basic", Type: constant.ChannelTypeOpenAI}
	endpoint := &ResolvedUpstreamEndpoint{
		BaseURL: server.URL,
		APIKey:  "sk-live-abc123",
		Models:  []string{"requested-model", "alias-sonnet", "alias-haiku", "alias-opus"},
		ModelMapping: map[string]string{
			"alias-sonnet": "upstream-sonnet",
			"alias-haiku":  "upstream-haiku",
			"alias-opus":   "upstream-opus",
		},
	}

	decision, ok := resolveFallbackModelWithEndpoint(context.Background(), channel, 0, endpoint, "requested-model")
	require.True(t, ok)
	assert.Equal(t, "alias-haiku", decision.ReplacementModel)
	assert.Equal(t, "models_endpoint", decision.ProbeSource)
	assert.Equal(t, []string{"alias-haiku", "alias-opus", "alias-sonnet"}, decision.AvailableModels)
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls))

	cached, ok := resolveFallbackModelWithEndpoint(context.Background(), channel, 0, endpoint, "requested-model")
	require.True(t, ok)
	assert.Equal(t, "alias-haiku", cached.ReplacementModel)
	assert.Equal(t, "cache", cached.ProbeSource)
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls), "second decision must reuse the availability cache")
}

func TestResolveFallbackModelFailsClosedWhenModelsEndpointFails(t *testing.T) {
	ResetModelFallbackCacheForTest()
	defer ResetModelFallbackCacheForTest()
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	channel := &model.Channel{Id: 43, Name: "Claude-Pro", Type: constant.ChannelTypeOpenAI}
	endpoint := &ResolvedUpstreamEndpoint{
		BaseURL: server.URL,
		APIKey:  "sk-live-abc123",
		Models:  []string{"requested", "candidate"},
	}
	decision, ok := resolveFallbackModelWithEndpoint(context.Background(), channel, 0, endpoint, "requested")
	assert.False(t, ok)
	assert.Empty(t, decision.ReplacementModel)

	_, ok = resolveFallbackModelWithEndpoint(context.Background(), channel, 0, endpoint, "requested")
	assert.False(t, ok)
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls), "negative result must be cached briefly")
}

func TestResolveFallbackModelSkipsUnpricedCandidates(t *testing.T) {
	ResetModelFallbackCacheForTest()
	defer ResetModelFallbackCacheForTest()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"candidate"}]}`))
	}))
	defer server.Close()

	previous := fallbackModelPriceResolver
	t.Cleanup(func() { fallbackModelPriceResolver = previous })
	fallbackModelPriceResolver = func(int, string) fallbackModelPrice { return fallbackModelPrice{} }

	channel := &model.Channel{Id: 44, Name: "Claude-Basic", Type: constant.ChannelTypeOpenAI}
	endpoint := &ResolvedUpstreamEndpoint{BaseURL: server.URL, APIKey: "sk-live-abc123", Models: []string{"requested", "candidate"}}
	_, ok := resolveFallbackModelWithEndpoint(context.Background(), channel, 0, endpoint, "requested")
	assert.False(t, ok, "an unpriced replacement must never be chosen")
}

func TestRecordModelFallbackStateMovesRoutingAndBillingIdentity(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "claude-basic-requested",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "mapped-requested",
			IsModelMapped:     true,
		},
	}
	RecordModelFallbackState(info, ModelFallbackDecision{
		ChannelID:        42,
		RequestedModel:   "claude-basic-requested",
		ReplacementModel: "claude-basic-cheapest",
		PriceSource:      "channel_model_ratio",
		ProbeSource:      "cache",
	})
	assert.Equal(t, "claude-basic-requested", info.ClientModelName)
	assert.Equal(t, "claude-basic-cheapest", info.OriginModelName)
	assert.Equal(t, "claude-basic-cheapest", info.BillingModelName)
	require.NotNil(t, info.ChannelMeta)
	assert.Empty(t, info.ChannelMeta.UpstreamModelName)
	assert.False(t, info.ChannelMeta.IsModelMapped)
	assert.True(t, info.ModelFallbackApplied)
	assert.Equal(t, "claude-basic-requested", info.ModelFallbackFrom)
	assert.Equal(t, "claude-basic-cheapest", info.ModelFallbackTo)
	assert.Equal(t, 42, info.ModelFallbackChannelID)
}
