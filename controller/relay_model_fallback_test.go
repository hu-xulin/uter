package controller

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relaykit/types"
	"github.com/uter-ai/uter/service"
)

func TestRelayFormatSupportsModelFallbackOnlyTextChatFormats(t *testing.T) {
	for _, format := range []types.RelayFormat{
		types.RelayFormatOpenAI,
		types.RelayFormatClaude,
		types.RelayFormatOpenAIResponses,
	} {
		assert.True(t, relayFormatSupportsModelFallback(format), string(format))
	}
	for _, format := range []types.RelayFormat{
		types.RelayFormatGemini,
		types.RelayFormatOpenAIImage,
		types.RelayFormatOpenAIAudio,
		types.RelayFormatOpenAIRealtime,
		types.RelayFormatEmbedding,
		types.RelayFormatTask,
	} {
		assert.False(t, relayFormatSupportsModelFallback(format), string(format))
	}
}

func TestReplaceRequestBodyModelRewritesStorageAndModelField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"requested","messages":[{"role":"user","content":"hi"}]}`))
	c.Request.Header.Set("Content-Type", "application/json")

	require.NoError(t, replaceRequestBodyModel(c, "cheapest"))
	storage, err := common.GetBodyStorage(c)
	require.NoError(t, err)
	body, err := storage.Bytes()
	require.NoError(t, err)
	assert.JSONEq(t, `{"model":"cheapest","messages":[{"role":"user","content":"hi"}]}`, string(body))

	reader, err := storage.NewReader()
	require.NoError(t, err)
	defer reader.Close()
	streamed, err := io.ReadAll(reader)
	require.NoError(t, err)
	assert.Contains(t, string(streamed), `"model":"cheapest"`)
}

func TestSelectedChannelKeyIndexUsesMultiKeyIndexOnlyWhenPresent(t *testing.T) {
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	assert.Zero(t, selectedChannelKeyIndex(c))

	common.SetContextKey(c, constant.ContextKeyChannelIsMultiKey, true)
	common.SetContextKey(c, constant.ContextKeyChannelMultiKeyIndex, 3)
	assert.Equal(t, 3, selectedChannelKeyIndex(c))
}

func TestMaybeApplyModelFallbackGateMatrix(t *testing.T) {
	gin.SetMode(gin.TestMode)
	originalResolve := resolveFallbackModelForRelay
	originalApply := applyModelFallbackForAttempt
	originalRecord := recordPolicyFailureForFallback
	t.Cleanup(func() {
		resolveFallbackModelForRelay = originalResolve
		applyModelFallbackForAttempt = originalApply
		recordPolicyFailureForFallback = originalRecord
	})

	decision := service.ModelFallbackDecision{
		ChannelID:        42,
		ChannelName:      "Claude-Basic",
		RequestedModel:   "requested-model",
		ReplacementModel: "replacement-model",
		PriceSource:      "channel_model_price",
		ProbeSource:      "models_endpoint",
	}
	modelUnavailable := types.NewError(fmt.Errorf("model not found"), types.ErrorCodeModelNotFound)
	authError := types.NewErrorWithStatusCode(
		fmt.Errorf("invalid api key"),
		types.ErrorCodeBadResponseStatusCode,
		http.StatusUnauthorized,
	)

	cases := []struct {
		name            string
		format          types.RelayFormat
		alreadyApplied  bool
		responseStarted bool
		relayErr        *types.NewAPIError
		wantApplied     bool
	}{
		{name: "nil error", format: types.RelayFormatOpenAI, relayErr: nil},
		{name: "already replaced once", format: types.RelayFormatOpenAI, alreadyApplied: true, relayErr: modelUnavailable},
		{name: "unsupported relay format", format: types.RelayFormatGemini, relayErr: modelUnavailable},
		{name: "response already started", format: types.RelayFormatOpenAI, responseStarted: true, relayErr: modelUnavailable},
		{name: "auth error is not model unavailable", format: types.RelayFormatOpenAI, relayErr: authError},
		{name: "model unavailable on supported chat format", format: types.RelayFormatClaude, relayErr: modelUnavailable, wantApplied: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var resolveCalls, applyCalls, recordCalls int
			resolveFallbackModelForRelay = func(_ context.Context, channel *model.Channel, keyIndex int, requested string) (service.ModelFallbackDecision, bool) {
				resolveCalls++
				assert.Equal(t, 42, channel.Id)
				assert.Equal(t, "Claude-Basic", channel.Name)
				assert.Zero(t, keyIndex)
				assert.Equal(t, "requested-model", requested)
				return decision, true
			}
			applyModelFallbackForAttempt = func(_ *gin.Context, info *relaycommon.RelayInfo, got service.ModelFallbackDecision) *types.NewAPIError {
				applyCalls++
				assert.Equal(t, decision, got)
				service.RecordModelFallbackState(info, got)
				return nil
			}
			recordPolicyFailureForFallback = func(_ *gin.Context, channelID int, _ *types.NewAPIError, policy service.PolicyDecision) {
				recordCalls++
				assert.Equal(t, 42, channelID)
				assert.Equal(t, "retry", policy.Action)
				assert.Equal(t, "model_fallback", policy.Reason)
				assert.Equal(t, "channel", policy.Source)
			}

			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"requested-model"}`))
			if tc.responseStarted {
				_, err := c.Writer.WriteString("partial")
				require.NoError(t, err)
			}
			info := &relaycommon.RelayInfo{
				RelayFormat:          tc.format,
				OriginModelName:      "requested-model",
				ModelFallbackApplied: tc.alreadyApplied,
			}
			channel := &model.Channel{Id: 42, Name: "Claude-Basic"}

			got, applied, apiErr := maybeApplyModelFallback(c, info, channel, tc.relayErr)
			require.Nil(t, apiErr)
			assert.Equal(t, tc.wantApplied, applied)
			wantCalls := 0
			if tc.wantApplied {
				wantCalls = 1
			}
			assert.Equal(t, wantCalls, resolveCalls)
			assert.Equal(t, wantCalls, applyCalls)
			assert.Equal(t, wantCalls, recordCalls)
			if wantCalls == 0 {
				assert.Empty(t, got.ReplacementModel)
				return
			}
			assert.Equal(t, decision, got)
			assert.True(t, info.ModelFallbackApplied)
			assert.Equal(t, "requested-model", info.ClientModelName)
			assert.Equal(t, "replacement-model", info.OriginModelName)
			assert.Equal(t, "replacement-model", info.BillingModelName)
		})
	}
}
