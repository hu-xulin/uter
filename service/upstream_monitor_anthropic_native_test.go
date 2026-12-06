package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDirectProbeProtocolMatrix(t *testing.T) {
	cases := []struct {
		name string
		cfg  UpstreamProbeConfig
		want []string
	}{
		{
			name: "xxapi claude uses native first",
			cfg: UpstreamProbeConfig{
				BaseURL: "https://xxapi.ai", Protocol: UpstreamProtocolOpenAI, Model: "claude-opus-5-5",
			},
			want: []string{UpstreamProtocolAnthropic, UpstreamProtocolOpenAI},
		},
		{
			name: "xxapi non-claude keeps stored protocol",
			cfg: UpstreamProbeConfig{
				BaseURL: "https://xxapi.ai", Protocol: UpstreamProtocolOpenAI, Model: "gpt-5.6-luna",
			},
			want: []string{UpstreamProtocolOpenAI},
		},
		{
			name: "other host claude keeps stored protocol",
			cfg: UpstreamProbeConfig{
				BaseURL: "https://gateway.example.com", Protocol: UpstreamProtocolOpenAI, Model: "claude-sonnet-5",
			},
			want: []string{UpstreamProtocolOpenAI},
		},
		{
			name: "explicit anthropic stays native only",
			cfg: UpstreamProbeConfig{
				BaseURL: "https://gateway.example.com", Protocol: UpstreamProtocolAnthropic, Model: "claude-sonnet-5",
			},
			want: []string{UpstreamProtocolAnthropic},
		},
		{
			name: "forced native on local server",
			cfg: UpstreamProbeConfig{
				BaseURL: "http://127.0.0.1:1", Protocol: UpstreamProtocolOpenAI,
				Model: "claude-sonnet-5", PreferNativeAnthropic: true,
			},
			want: []string{UpstreamProtocolAnthropic, UpstreamProtocolOpenAI},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, directProbeProtocols(tc.cfg))
		})
	}
}

func TestShouldFallbackChatProtocolMatrix(t *testing.T) {
	deadlineErr := context.DeadlineExceeded
	cases := []struct {
		name   string
		status int
		result *upstreamChatResponse
		err    error
		want   bool
	}{
		{name: "transport error", status: 0, result: nil, err: errors.New("dial failed"), want: true},
		{name: "unsupported endpoint", status: http.StatusNotFound, result: &upstreamChatResponse{HTTPStatus: http.StatusNotFound}, want: true},
		{name: "unsupported method", status: http.StatusMethodNotAllowed, result: &upstreamChatResponse{HTTPStatus: http.StatusMethodNotAllowed}, want: true},
		{name: "schema mismatch", status: http.StatusBadRequest, result: &upstreamChatResponse{HTTPStatus: http.StatusBadRequest}, want: true},
		{name: "unprocessable request", status: http.StatusUnprocessableEntity, result: &upstreamChatResponse{HTTPStatus: http.StatusUnprocessableEntity}, want: true},
		{name: "empty stream timeout falls back", status: http.StatusOK, result: &upstreamChatResponse{HTTPStatus: http.StatusOK}, err: deadlineErr, want: true},
		{name: "metadata frames without usage still fall back", status: http.StatusOK, result: &upstreamChatResponse{HTTPStatus: http.StatusOK, Chunks: 2, FinishReason: "error"}, err: deadlineErr, want: true},
		{name: "partial stream timeout never replays", status: http.StatusOK, result: &upstreamChatResponse{HTTPStatus: http.StatusOK, Content: "partial", Chunks: 1}, err: deadlineErr, want: false},
		{name: "auth failure is terminal", status: http.StatusUnauthorized, result: &upstreamChatResponse{HTTPStatus: http.StatusUnauthorized}, want: false},
		{name: "rate limit is terminal", status: http.StatusTooManyRequests, result: &upstreamChatResponse{HTTPStatus: http.StatusTooManyRequests}, want: false},
		{name: "server error is terminal", status: http.StatusInternalServerError, result: &upstreamChatResponse{HTTPStatus: http.StatusInternalServerError}, want: false},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, shouldFallbackChatProtocol(UpstreamProtocolAnthropic, tc.result, tc.err))
		})
	}
	assert.False(t, shouldFallbackChatProtocol(
		UpstreamProtocolOpenAI, &upstreamChatResponse{HTTPStatus: http.StatusNotFound}, nil,
	))
}

func TestUpstreamChatNativeAnthropicJSONKeepsCacheDimensions(t *testing.T) {
	var path, apiKey, version, authorization string
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/messages", r.URL.Path)
		path = r.URL.Path
		apiKey = r.Header.Get("x-api-key")
		version = r.Header.Get("anthropic-version")
		authorization = r.Header.Get("Authorization")
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"我是 Claude。"}],"stop_reason":"end_turn","usage":{"input_tokens":201,"output_tokens":5,"cache_read_input_tokens":8051,"cache_creation_input_tokens":1812}}`))
	}))
	defer server.Close()

	cfg := UpstreamProbeConfig{
		BaseURL: server.URL, APIKey: "sk-test", Model: "claude-opus-5-5",
		Protocol: UpstreamProtocolOpenAI, PreferNativeAnthropic: true, Timeout: 5 * time.Second,
	}
	result, err := upstreamChat(context.Background(), cfg, "hi", 16, false)
	require.NoError(t, err)
	assert.Equal(t, "/v1/messages", path)
	assert.Equal(t, "sk-test", apiKey)
	assert.NotEmpty(t, version)
	assert.Empty(t, authorization, "native path must not send the OpenAI bearer header")
	assert.Equal(t, "claude-opus-5-5", body["model"])
	assert.Equal(t, "我是 Claude。", result.Content)
	assert.Equal(t, 201, result.PromptTokens)
	assert.Equal(t, 5, result.CompletionTokens)
	assert.Equal(t, 8051, result.CacheReadTokens)
	assert.Equal(t, 1812, result.CacheCreationTokens)
}

func TestUpstreamChatNativeAnthropicSSEKeepsCacheDimensions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/messages", r.URL.Path)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":201,\"output_tokens\":0,\"cache_read_input_tokens\":8051,\"cache_creation_input_tokens\":1812}}}\n\n"))
		_, _ = w.Write([]byte("data: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"391\"}}\n\n"))
		_, _ = w.Write([]byte("data: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"}}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer server.Close()

	cfg := UpstreamProbeConfig{
		BaseURL: server.URL, APIKey: "sk-test", Model: "claude-opus-5-5",
		Protocol: UpstreamProtocolOpenAI, PreferNativeAnthropic: true, Timeout: 5 * time.Second,
	}
	result, err := upstreamChat(context.Background(), cfg, "17×23?", 16, true)
	require.NoError(t, err)
	assert.Equal(t, "391", result.Content)
	assert.Equal(t, 201, result.PromptTokens)
	assert.Equal(t, 8051, result.CacheReadTokens)
	assert.Equal(t, 1812, result.CacheCreationTokens)
	assert.True(t, result.SSEEnded)
}

func TestUpstreamChatFallsBackToOpenAIOnlyAfterNativeRejection(t *testing.T) {
	nativeCalls, fallbackCalls := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/messages":
			nativeCalls++
			http.Error(w, `{"type":"error","error":{"message":"not found"}}`, http.StatusNotFound)
		case "/v1/chat/completions":
			fallbackCalls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"391"},"finish_reason":"stop"}],"usage":{"prompt_tokens":201,"completion_tokens":5,"total_tokens":206}}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := UpstreamProbeConfig{
		BaseURL: server.URL, APIKey: "sk-test", Model: "claude-opus-5-5",
		Protocol: UpstreamProtocolOpenAI, PreferNativeAnthropic: true, Timeout: 5 * time.Second,
	}
	result, err := upstreamChat(context.Background(), cfg, "17×23?", 16, false)
	require.NoError(t, err)
	assert.Equal(t, 1, nativeCalls)
	assert.Equal(t, 1, fallbackCalls)
	assert.Equal(t, "391", result.Content)
	assert.Equal(t, 201, result.PromptTokens)
	assert.Zero(t, result.CacheReadTokens, "OpenAI fallback cannot split cache dimensions")
}

func TestUpstreamChatDoesNotRetryNativeAuthFailure(t *testing.T) {
	nativeCalls, fallbackCalls := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/messages":
			nativeCalls++
			http.Error(w, `{"type":"error","error":{"message":"invalid api key"}}`, http.StatusUnauthorized)
		case "/v1/chat/completions":
			fallbackCalls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"must not happen"}}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := UpstreamProbeConfig{
		BaseURL: server.URL, APIKey: "sk-test", Model: "claude-opus-5-5",
		Protocol: UpstreamProtocolOpenAI, PreferNativeAnthropic: true, Timeout: 5 * time.Second,
	}
	_, err := upstreamChat(context.Background(), cfg, "hi", 16, false)
	require.Error(t, err)
	assert.Equal(t, 1, nativeCalls)
	assert.Zero(t, fallbackCalls, "auth failure must not be retried through another protocol")
}

func TestDirectProbeAttemptTimeoutMatrix(t *testing.T) {
	cases := []struct {
		name      string
		timeout   time.Duration
		protocols int
		want      time.Duration
	}{
		{name: "single protocol keeps configured timeout", timeout: 2 * time.Second, protocols: 1, want: 2 * time.Second},
		{name: "single protocol default timeout", timeout: 0, protocols: 1, want: 60 * time.Second},
		{name: "fallback splits short timeout", timeout: 2 * time.Second, protocols: 2, want: time.Second},
		{name: "fallback caps long timeout", timeout: 80 * time.Second, protocols: 2, want: defaultDirectProbeAttemptTimeout},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, directProbeAttemptTimeout(UpstreamProbeConfig{Timeout: tc.timeout}, tc.protocols))
		})
	}
}

func TestUpstreamRequestIDFromHeaderMatrix(t *testing.T) {
	cases := []struct {
		name   string
		header http.Header
		want   string
	}{
		{name: "x request id", header: http.Header{"X-Request-Id": []string{"req-1"}}, want: "req-1"},
		{name: "openai request id", header: http.Header{"Openai-Request-Id": []string{"req-2"}}, want: "req-2"},
		{name: "ignores authorization", header: http.Header{"Authorization": []string{"Bearer secret"}}, want: ""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, upstreamRequestIDFromHeader(tc.header))
		})
	}
}

func TestUpstreamChatFallsBackAfterNativeMetadataOnlyStream(t *testing.T) {
	nativeCalls, fallbackCalls := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/messages":
			nativeCalls++
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: {\"type\":\"message_start\",\"message\":{}}\n\n"))
			_, _ = w.Write([]byte("data: [DONE]\n\n"))
		case "/v1/chat/completions":
			fallbackCalls++
			w.Header().Set("X-Request-Id", "req-openai-fallback")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"391"},"finish_reason":"stop"}],"usage":{"prompt_tokens":201,"completion_tokens":5,"total_tokens":206}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := UpstreamProbeConfig{
		BaseURL: server.URL, APIKey: "sk-test", Model: "claude-sonnet-5-5",
		Protocol: UpstreamProtocolOpenAI, PreferNativeAnthropic: true, Timeout: 5 * time.Second,
	}
	result, err := upstreamChat(context.Background(), cfg, "17×23?", 16, true)
	require.NoError(t, err)
	assert.Equal(t, 1, nativeCalls)
	assert.Equal(t, 1, fallbackCalls)
	assert.Equal(t, "391", result.Content)
	assert.Equal(t, "req-openai-fallback", result.RequestID)
}

func TestUpstreamChatNativeTimeoutLeavesBudgetForFallback(t *testing.T) {
	var nativeCalls, fallbackCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/messages":
			nativeCalls.Add(1)
			select {
			case <-r.Context().Done():
			case <-time.After(1500 * time.Millisecond):
			}
		case "/v1/chat/completions":
			fallbackCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"391"},"finish_reason":"stop"}],"usage":{"prompt_tokens":201,"completion_tokens":5,"total_tokens":206}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := UpstreamProbeConfig{
		BaseURL: server.URL, APIKey: "sk-test", Model: "claude-sonnet-5-5",
		Protocol: UpstreamProtocolOpenAI, PreferNativeAnthropic: true, Timeout: 2 * time.Second,
	}
	start := time.Now()
	result, err := upstreamChat(context.Background(), cfg, "17×23?", 16, false)
	elapsed := time.Since(start)
	require.NoError(t, err)
	assert.Equal(t, int32(1), nativeCalls.Load())
	assert.Equal(t, int32(1), fallbackCalls.Load())
	assert.Equal(t, "391", result.Content)
	assert.Less(t, elapsed, 1900*time.Millisecond, "native timeout must leave budget for fallback")
}

// TestNativeAnthropicSSEMessageStopMarksStreamEnded locks the real-wire
// behaviour: Anthropic's /v1/messages stream terminates with
// event: message_stop (data: {"type":"message_stop"}) and does NOT emit the
// OpenAI-style `data: [DONE]` sentinel. A healthy native stream must still be
// recognised as correctly terminated, otherwise the streaming dimension loses
// 50 points for a protocol difference rather than a real defect.
func TestNativeAnthropicSSEMessageStopMarksStreamEnded(t *testing.T) {
	cases := []struct {
		name       string
		protocol   string
		body       string
		wantEnded  bool
		wantChunks int
	}{
		{
			name:     "native message_stop without DONE",
			protocol: UpstreamProtocolAnthropic,
			body: "event: message_start\n" +
				"data: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":5,\"output_tokens\":0}}}\n\n" +
				"event: content_block_delta\n" +
				"data: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"391\"}}\n\n" +
				"event: message_delta\n" +
				"data: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"}}\n\n" +
				"event: message_stop\n" +
				"data: {\"type\":\"message_stop\"}\n\n",
			wantEnded:  true,
			wantChunks: 4,
		},
		{
			name:       "native message_stop only",
			protocol:   UpstreamProtocolAnthropic,
			body:       "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n",
			wantEnded:  true,
			wantChunks: 1,
		},
		{
			name:       "openai DONE sentinel still works",
			protocol:   UpstreamProtocolOpenAI,
			body:       "data: {\"choices\":[{\"delta\":{\"content\":\"x\"},\"finish_reason\":null}]}\n\ndata: [DONE]\n\n",
			wantEnded:  true,
			wantChunks: 1,
		},
		{
			name:       "native stream cut off without stop stays false",
			protocol:   UpstreamProtocolAnthropic,
			body:       "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"391\"}}\n\n",
			wantEnded:  false,
			wantChunks: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := &upstreamChatResponse{}
			err := parseUpstreamSSE(strings.NewReader(tc.body), tc.protocol, time.Now(), result)
			require.NoError(t, err)
			assert.Equal(t, tc.wantEnded, result.SSEEnded, "SSEEnded must reflect a real terminator")
			assert.Equal(t, tc.wantChunks, result.Chunks, "every data frame is still counted")
		})
	}
}
