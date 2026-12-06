package service

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
)

const (
	upstreamMaxProbeBody = 4 << 20 // 4 MiB cap on any upstream response body
)

// upstreamAPIBase normalises a channel base URL to the OpenAI-compatible API
// root (…/v1). Both the chat and the models probe must derive from this same
// base: a root-only URL such as https://xxapi.ai used to produce
// /chat/completions (the provider's SPA homepage, HTTP 200 + text/html) for
// chat while models correctly used /v1/models. That mismatch made every
// monitored channel fail with `invalid character '<' looking for beginning
// of value` even though the upstream itself was healthy.
func upstreamAPIBase(base string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	base = strings.TrimSuffix(base, "/chat/completions")
	base = strings.TrimSuffix(base, "/messages")
	base = strings.TrimRight(base, "/")
	// Bailian Model Studio serves its OpenAI-compatible API under
	// /compatible-mode/v1; bare /v1/* returns 404. Historical channels often
	// store only the workspace root, so normalise by the authoritative host
	// check. Never duplicate the prefix when the operator already supplied it.
	if IsBailianHost(base) && !strings.Contains(base, "/compatible-mode") {
		return base + "/compatible-mode/v1"
	}
	if strings.HasSuffix(base, "/v1") {
		return base
	}
	// Only treat "/v1" as a version segment when it ends the path or is
	// followed by '/'. This avoids truncating a hostname like https://v1.example.com.
	if idx := strings.LastIndex(base, "/v1"); idx >= 0 {
		rest := base[idx+3:]
		if rest == "" || strings.HasPrefix(rest, "/") {
			return base[:idx+3]
		}
	}
	return base + "/v1"
}

func upstreamEndpoint(cfg UpstreamProbeConfig) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return "", fmt.Errorf("empty base url")
	}
	switch cfg.Protocol {
	case UpstreamProtocolOpenAI:
		if strings.HasSuffix(base, "/chat/completions") {
			return base, nil
		}
		return upstreamAPIBase(base) + "/chat/completions", nil
	case UpstreamProtocolAnthropic:
		if strings.HasSuffix(base, "/messages") {
			return base, nil
		}
		if strings.HasSuffix(base, "/v1") {
			return base + "/messages", nil
		}
		return base + "/v1/messages", nil
	default:
		return "", fmt.Errorf("unsupported protocol: %s", cfg.Protocol)
	}
}

func upstreamModelsEndpoint(cfg UpstreamProbeConfig) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return "", fmt.Errorf("empty base url")
	}
	return upstreamAPIBase(base) + "/models", nil
}

// setConfiguredAPIKeyHeader is the ONLY place where a monitor request picks up
// the upstream credential. It refuses anything that is not an operator-configured
// key (see upstream_monitor_secret_guard.go), so a generated/placeholder/masked
// value can never be sent. Every request path must go through this function.
func setConfiguredAPIKeyHeader(req *http.Request, cfg UpstreamProbeConfig) error {
	key, err := configuredMonitorSecret(cfg.APIKey, "configured upstream API key")
	if err != nil {
		return err
	}
	if cfg.Protocol == UpstreamProtocolAnthropic {
		req.Header.Set("x-api-key", key)
		req.Header.Set("anthropic-version", "2023-06-01")
	} else {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	return nil
}

func upstreamNewRequest(ctx context.Context, cfg UpstreamProbeConfig, url string, body any) (*http.Request, error) {
	payload, err := common.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if err := setConfiguredAPIKeyHeader(req, cfg); err != nil {
		return nil, err
	}
	return req, nil
}

type openAIChatRequest struct {
	Model       string        `json:"model"`
	Messages    []upstreamMsg `json:"messages"`
	Stream      bool          `json:"stream"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
	StreamOpts  *struct {
		IncludeUsage bool `json:"include_usage"`
	} `json:"stream_options,omitempty"`
}

type anthropicChatRequest struct {
	Model       string        `json:"model"`
	Messages    []upstreamMsg `json:"messages"`
	Stream      bool          `json:"stream"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
	System      string        `json:"system,omitempty"`
}

type upstreamMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// probeUpstreamModel returns the model id a direct upstream probe must send.
// Channels with an alias mapping (e.g. sf-qwen3-8b -> Qwen/Qwen3-8B) would be
// rejected by the provider with 400/404 if the selling alias were sent. The
// through-Uter leg keeps cfg.Model and never uses this helper.
func probeUpstreamModel(cfg UpstreamProbeConfig) string {
	if strings.TrimSpace(cfg.UpstreamModel) != "" {
		return cfg.UpstreamModel
	}
	return cfg.Model
}

const nativeAnthropicMonitorHost = "xxapi.ai"

func isClaudeProbeModel(model string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(model)), "claude-")
}

// directProbeProtocols chooses the wire protocol for DIRECT upstream chat
// probes only. The through-Uter billing leg always uses OpenAI chat
// completions and never consults this helper. Where xxapi serves Claude models
// through an OpenAI-compatible cache-aggregating layer, Anthropic /v1/messages
// exposes base input and cache dimensions separately; try it first and fall
// back to the stored protocol when the gateway does not implement it.
func directProbeProtocols(cfg UpstreamProbeConfig) []string {
	protocol := cfg.Protocol
	if protocol == "" {
		protocol = UpstreamProtocolOpenAI
	}
	if protocol == UpstreamProtocolAnthropic {
		return []string{protocol}
	}
	nativeAllowed := cfg.PreferNativeAnthropic || MatchesUpstreamHost(cfg.BaseURL, nativeAnthropicMonitorHost)
	if protocol == UpstreamProtocolOpenAI && nativeAllowed &&
		(isClaudeProbeModel(cfg.Model) || isClaudeProbeModel(cfg.UpstreamModel)) {
		return []string{UpstreamProtocolAnthropic, UpstreamProtocolOpenAI}
	}
	return []string{protocol}
}

const defaultDirectProbeAttemptTimeout = 25 * time.Second

// directProbeAttemptTimeout gives every protocol its own deadline so one slow
// native attempt cannot consume the whole run deadline and leave the OpenAI
// fallback with an already-cancelled context. Single-protocol probes keep the
// configured deadline.
func directProbeAttemptTimeout(cfg UpstreamProbeConfig, protocolCount int) time.Duration {
	total := cfg.Timeout
	if total <= 0 {
		total = 60 * time.Second
	}
	if protocolCount <= 1 {
		return total
	}
	attempt := defaultDirectProbeAttemptTimeout
	if half := total / 2; half > 0 && attempt > half {
		attempt = half
	}
	if attempt <= 0 {
		return total
	}
	return attempt
}

// upstreamRequestIDFromHeader keeps the supplier's request id available for
// bill-row pairing. Different gateways use different header spellings, so the
// lookup is intentionally small and explicit rather than reflecting all
// response headers into the report (which could leak tokens).
func upstreamRequestIDFromHeader(header http.Header) string {
	for _, key := range []string{
		"X-Request-Id", "X-Request-ID", "X-Upstream-Request-Id",
		"X-Amzn-Trace-Id", "Openai-Request-Id", "Request-Id",
	} {
		if value := strings.TrimSpace(header.Get(key)); value != "" {
			return value
		}
	}
	return ""
}

// chatResponseHasUsablePayload is the partial-response guard for protocol
// fallback. A metadata-only SSE stream may contain Chunks but no billable
// content or usage; it must not be treated as a successful probe.
func chatResponseHasUsablePayload(result *upstreamChatResponse) bool {
	return result != nil && (strings.TrimSpace(result.Content) != "" ||
		strings.TrimSpace(result.Reasoning) != "" ||
		result.PromptTokens > 0 || result.CompletionTokens > 0 || result.TotalTokens > 0)
}

// shouldFallbackChatProtocol permits a second attempt only when the native
// protocol was rejected before a chargeable generation. Auth/rate-limit/server
// failures are reported as-is: retrying them through another protocol would
// either repeat a forbidden call or turn a real outage into noise.
func shouldFallbackChatProtocol(protocol string, result *upstreamChatResponse, err error) bool {
	if protocol != UpstreamProtocolAnthropic {
		return false
	}
	// A stream that died after producing content/usage may already have been
	// charged. Never replay it through another protocol: the second attempt
	// would double-count spend and hide a partial upstream response.
	if result != nil && (result.Content != "" || result.Reasoning != "" ||
		result.PromptTokens > 0 || result.CompletionTokens > 0 || result.TotalTokens > 0) {
		return false
	}
	if result == nil || result.HTTPStatus == 0 {
		return true
	}
	switch result.HTTPStatus {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusMethodNotAllowed,
		http.StatusUnprocessableEntity, http.StatusNotImplemented:
		return true
	case http.StatusOK:
		// Anthropic SSE returns 200 with headers before the body streams. With
		// the partial-response guard above, any error at this point means the
		// attempt produced no usable content/usage, so OpenAI fallback is safe.
		return true
	default:
		return false
	}
}

func upstreamChatRequestBody(cfg UpstreamProbeConfig, prompt string, maxTokens int, stream bool, protocol string) any {
	msg := upstreamMsg{Role: "user", Content: prompt}
	probeModel := probeUpstreamModel(cfg)
	if protocol == UpstreamProtocolAnthropic {
		body := anthropicChatRequest{Model: probeModel, Messages: []upstreamMsg{msg}, MaxTokens: maxTokens, Temperature: 0}
		body.Stream = stream
		return body
	}
	body := openAIChatRequest{Model: probeModel, Messages: []upstreamMsg{msg}, MaxTokens: maxTokens, Temperature: 0}
	body.Stream = stream
	if stream {
		body.StreamOpts = &struct {
			IncludeUsage bool `json:"include_usage"`
		}{IncludeUsage: true}
	}
	return body
}

// upstreamChatOnce performs one chat completion with a specific wire protocol.
// It deliberately uses the general HTTP client (not the SSRF-protected one):
// these endpoints are operator-registered testing targets, and private-network
// or self-hosted upstreams are legitimate here.
func upstreamChatOnce(ctx context.Context, cfg UpstreamProbeConfig, client *http.Client, protocol, prompt string, maxTokens int, stream bool) (*upstreamChatResponse, error) {
	probeCfg := cfg
	probeCfg.Protocol = protocol
	endpoint, err := upstreamEndpoint(probeCfg)
	if err != nil {
		return nil, err
	}
	reqBody := upstreamChatRequestBody(cfg, prompt, maxTokens, stream, protocol)
	req, err := upstreamNewRequest(ctx, probeCfg, endpoint, reqBody)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := &upstreamChatResponse{
		HTTPStatus: resp.StatusCode,
		RequestID:  upstreamRequestIDFromHeader(resp.Header),
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		limited, readErr := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if readErr == nil && len(limited) > 0 {
			return result, fmt.Errorf("upstream returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(limited)))
		}
		return result, fmt.Errorf("upstream returned HTTP %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	// Some upstreams ignore stream=true and answer with a plain JSON body.
	// Trust the response Content-Type so we never mis-parse JSON as SSE.
	isStream := strings.Contains(contentType, "text/event-stream")
	if isStream {
		if err := parseUpstreamSSE(resp.Body, protocol, start, result); err != nil {
			return result, err
		}
	} else {
		limited, readErr := io.ReadAll(io.LimitReader(resp.Body, upstreamMaxProbeBody))
		if readErr != nil {
			return result, readErr
		}
		if err := parseUpstreamJSON(limited, protocol, result); err != nil {
			return result, err
		}
		result.Duration = time.Since(start)
		result.TTFT = result.Duration
	}
	return result, nil
}

// upstreamChat performs one chat completion against the upstream and returns
// normalized timing/usage data. Only the first successful protocol attempt is
// charged to the audit accumulator, so an unsupported native attempt cannot
// double-count spend when the OpenAI-compatible fallback succeeds.
func upstreamChat(ctx context.Context, cfg UpstreamProbeConfig, prompt string, maxTokens int, stream bool) (*upstreamChatResponse, error) {
	effectiveMax, allowed := probePromptBudget(cfg, prompt, maxTokens)
	if !allowed {
		return nil, fmt.Errorf("probe cost cap exceeded for model %s", cfg.Model)
	}
	maxTokens = effectiveMax
	client, err := upstreamHTTPClient(cfg)
	if err != nil {
		return nil, err
	}

	var lastResult *upstreamChatResponse
	var lastErr error
	protocols := directProbeProtocols(cfg)
	attemptTimeout := directProbeAttemptTimeout(cfg, len(protocols))
	for _, protocol := range protocols {
		if ctxErr := ctx.Err(); ctxErr != nil {
			lastErr = ctxErr
			break
		}
		attemptCtx, cancel := context.WithTimeout(ctx, attemptTimeout)
		result, err := upstreamChatOnce(attemptCtx, cfg, client, protocol, prompt, maxTokens, stream)
		cancel()
		if err == nil && protocol == UpstreamProtocolAnthropic && !chatResponseHasUsablePayload(result) {
			status := 0
			if result != nil {
				status = result.HTTPStatus
			}
			err = fmt.Errorf("native probe returned HTTP %d without content or usage", status)
		}
		if err == nil {
			chargeProbeUsage(cfg, result.PromptTokens, result.CompletionTokens)
			return result, nil
		}
		lastResult, lastErr = result, err
		if !shouldFallbackChatProtocol(protocol, result, err) {
			break
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no usable direct probe protocol for model %s", cfg.Model)
	}
	return lastResult, lastErr
}

func upstreamHTTPClient(cfg UpstreamProbeConfig) (*http.Client, error) {
	client := GetHttpClient()
	if client == nil {
		// The engine also runs in isolated contexts (tests) where InitHttpClient
		// has not executed. Fall back to a plain client with the same timeout.
		client = http.DefaultClient
	}
	copyClient := *client
	copyClient.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	copyClient.Timeout = timeout
	return &copyClient, nil
}

func parseUpstreamJSON(body []byte, protocol string, result *upstreamChatResponse) error {
	if protocol == UpstreamProtocolAnthropic {
		var parsed struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			StopReason string `json:"stop_reason"`
			Usage      struct {
				InputTokens              int `json:"input_tokens"`
				OutputTokens             int `json:"output_tokens"`
				CacheReadInputTokens     int `json:"cache_read_input_tokens"`
				CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
			} `json:"usage"`
		}
		if err := common.Unmarshal(body, &parsed); err != nil {
			return err
		}
		for _, block := range parsed.Content {
			if block.Type == "text" {
				result.Content += block.Text
			}
		}
		result.FinishReason = parsed.StopReason
		// Anthropic input_tokens is the base prompt only; cache dimensions are
		// separate and must never be folded into PromptTokens here.
		result.PromptTokens = parsed.Usage.InputTokens
		result.CompletionTokens = parsed.Usage.OutputTokens
		result.TotalTokens = parsed.Usage.InputTokens + parsed.Usage.OutputTokens
		result.CacheReadTokens = parsed.Usage.CacheReadInputTokens
		result.CacheCreationTokens = parsed.Usage.CacheCreationInputTokens
		return nil
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content          string `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := common.Unmarshal(body, &parsed); err != nil {
		return err
	}
	if len(parsed.Choices) > 0 {
		result.Content = parsed.Choices[0].Message.Content
		result.Reasoning = parsed.Choices[0].Message.ReasoningContent
		result.FinishReason = parsed.Choices[0].FinishReason
	}
	result.PromptTokens = parsed.Usage.PromptTokens
	result.CompletionTokens = parsed.Usage.CompletionTokens
	result.TotalTokens = parsed.Usage.TotalTokens
	return nil
}

func parseUpstreamSSE(reader io.Reader, protocol string, start time.Time, result *upstreamChatResponse) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), upstreamMaxProbeBody)
	firstTokenAt := time.Time{}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			result.SSEEnded = true
			continue
		}
		if payload == "" {
			continue
		}
		// Anthropic's native /v1/messages stream has no [DONE] sentinel: it
		// terminates with `event: message_stop` / `data: {"type":"message_stop"}`.
		// Treat that frame as the native equivalent of [DONE] so a healthy native
		// stream is not scored as "missing termination" (streaming loses 50 pts).
		// Keep this strictly protocol-scoped: an OpenAI stream still needs [DONE],
		// and a native stream cut off before message_stop stays SSEEnded=false.
		if protocol == UpstreamProtocolAnthropic && isAnthropicMessageStopFrame([]byte(payload)) {
			result.SSEEnded = true
		}
		delta, finish, usage, err := parseUpstreamSSEFrame([]byte(payload), protocol)
		if err != nil {
			continue // a malformed frame is itself a signal, counted via Chunks below
		}
		result.Chunks++
		if delta != "" {
			if firstTokenAt.IsZero() {
				firstTokenAt = time.Now()
			}
			result.Content += delta
		}
		if finish != "" {
			result.FinishReason = finish
		}
		if usage != nil {
			result.PromptTokens = usage[0]
			result.CompletionTokens = usage[1]
			result.TotalTokens = usage[2]
			if protocol == UpstreamProtocolAnthropic {
				updateAnthropicCacheUsage([]byte(payload), result)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	result.Duration = time.Since(start)
	if !firstTokenAt.IsZero() {
		result.TTFT = firstTokenAt.Sub(start)
	} else {
		result.TTFT = result.Duration
	}
	return nil
}

// isAnthropicMessageStopFrame reports whether a native Anthropic SSE data
// frame is the terminal `{"type":"message_stop"}` event. It intentionally
// parses only the top-level type so cache/usage frames are unaffected.
func isAnthropicMessageStopFrame(payload []byte) bool {
	var frame struct {
		Type string `json:"type"`
	}
	if common.Unmarshal(payload, &frame) != nil {
		return false
	}
	return frame.Type == "message_stop"
}

// parseUpstreamSSEFrame returns delta text, finish reason and optionally [prompt,
// completion, total] tokens from a single SSE data frame.
func parseUpstreamSSEFrame(payload []byte, protocol string) (string, string, []int, error) {
	if protocol == UpstreamProtocolAnthropic {
		var frame struct {
			Type  string `json:"type"`
			Delta struct {
				Type         string `json:"type"`
				Text         string `json:"text"`
				StopReason   string `json:"stop_reason"`
				InputTokens  int    `json:"input_tokens"`
				OutputTokens int    `json:"output_tokens"`
			} `json:"delta"`
			Message struct {
				Usage struct {
					InputTokens  int `json:"input_tokens"`
					OutputTokens int `json:"output_tokens"`
				} `json:"usage"`
			} `json:"message"`
		}
		if err := common.Unmarshal(payload, &frame); err != nil {
			return "", "", nil, err
		}
		delta := ""
		if frame.Delta.Type == "text_delta" {
			delta = frame.Delta.Text
		}
		finish := frame.Delta.StopReason
		var usage []int
		if frame.Type == "message_start" || frame.Type == "message_delta" {
			input := frame.Message.Usage.InputTokens
			output := frame.Message.Usage.OutputTokens
			if frame.Delta.InputTokens > 0 {
				input = frame.Delta.InputTokens
			}
			if frame.Delta.OutputTokens > 0 {
				output = frame.Delta.OutputTokens
			}
			if input > 0 || output > 0 {
				usage = []int{input, output, input + output}
			}
		}
		return delta, finish, usage, nil
	}

	var frame struct {
		Choices []struct {
			Delta struct {
				Content          string `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
			} `json:"delta"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage *struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := common.Unmarshal(payload, &frame); err != nil {
		return "", "", nil, err
	}
	delta := ""
	finish := ""
	if len(frame.Choices) > 0 {
		delta = frame.Choices[0].Delta.Content
		if delta == "" {
			delta = frame.Choices[0].Delta.ReasoningContent
		}
		finish = frame.Choices[0].FinishReason
	}
	var usage []int
	if frame.Usage != nil {
		usage = []int{frame.Usage.PromptTokens, frame.Usage.CompletionTokens, frame.Usage.TotalTokens}
	}
	return delta, finish, usage, nil
}

// updateAnthropicCacheUsage records the cache dimensions carried by Anthropic
// SSE usage frames. message_start uses message.usage; message_delta may repeat
// the same object at the top level. A positive frame wins over earlier zeros,
// and later frames overwrite earlier ones just like the token totals do.
func updateAnthropicCacheUsage(payload []byte, result *upstreamChatResponse) {
	var frame struct {
		Usage struct {
			CacheReadInputTokens     int `json:"cache_read_input_tokens"`
			CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
		} `json:"usage"`
		Message struct {
			Usage struct {
				CacheReadInputTokens     int `json:"cache_read_input_tokens"`
				CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
			} `json:"usage"`
		} `json:"message"`
	}
	if common.Unmarshal(payload, &frame) != nil {
		return
	}
	read := frame.Message.Usage.CacheReadInputTokens
	creation := frame.Message.Usage.CacheCreationInputTokens
	if frame.Usage.CacheReadInputTokens > 0 {
		read = frame.Usage.CacheReadInputTokens
	}
	if frame.Usage.CacheCreationInputTokens > 0 {
		creation = frame.Usage.CacheCreationInputTokens
	}
	if read > 0 || creation > 0 {
		result.CacheReadTokens = read
		result.CacheCreationTokens = creation
	}
}

func upstreamFetchModels(ctx context.Context, cfg UpstreamProbeConfig) ([]string, error) {
	endpoint, err := upstreamModelsEndpoint(cfg)
	if err != nil {
		return nil, err
	}
	client, err := upstreamHTTPClient(cfg)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if err := setConfiguredAPIKeyHeader(req, cfg); err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("models endpoint HTTP %d", resp.StatusCode)
	}
	limited, err := io.ReadAll(io.LimitReader(resp.Body, upstreamMaxProbeBody))
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := common.Unmarshal(limited, &parsed); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		if id := strings.TrimSpace(item.ID); id != "" {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// FetchUpstreamModels exposes model discovery to the management API so an
// operator can pick one, many, or every model advertised by the upstream
// instead of typing model IDs by hand. The API key is used only for the
// /v1/models fallback and is never logged or persisted by the discovery
// endpoint.
//
// For UterRoute-style gateways the public /api/pricing catalogue is the
// authoritative, full model list: the key-scoped /v1/models only exposes the
// subset enabled for one key and silently omits the rest. Channel creation
// already uses the pricing catalogue, so the monitor must use it too or the
// two screens disagree (a real 85-vs-83 report). The pricing endpoint is
// public and best-effort: any failure falls back to /v1/models.
func FetchUpstreamModels(ctx context.Context, baseURL, apiKey, protocol string) ([]string, error) {
	if (protocol == "" || protocol == UpstreamProtocolOpenAI) && IsUterRouteHost(baseURL) {
		if snapshot, err := FetchUterRouteUpstream(ctx, baseURL); err == nil && snapshot != nil {
			names := make([]string, 0, len(snapshot.Models))
			for _, record := range snapshot.Models {
				if id := strings.TrimSpace(record.UpstreamModelID); id != "" {
					names = append(names, id)
				}
			}
			if len(names) > 0 {
				return dedupeAndSortModels(names), nil
			}
		}
	}
	cfg := UpstreamProbeConfig{
		BaseURL:  baseURL,
		APIKey:   apiKey,
		Protocol: protocol,
		Timeout:  30 * time.Second,
	}
	if cfg.Protocol == "" {
		cfg.Protocol = UpstreamProtocolOpenAI
	}
	models, err := upstreamFetchModels(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return dedupeAndSortModels(models), nil
}

func dedupeAndSortModels(models []string) []string {
	seen := make(map[string]struct{}, len(models))
	result := make([]string, 0, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == "" {
			continue
		}
		if _, exists := seen[model]; exists {
			continue
		}
		seen[model] = struct{}{}
		result = append(result, model)
	}
	sort.Strings(result)
	return result
}

// upstreamRawChat sends one chat request to the upstream and returns the raw
// status code and body. It is used by probes that need to inspect error shape
// (invalid parameters, over-long input) or rate-limit behaviour, where a
// non-2xx is the expected signal rather than a failure of the probe transport.
func upstreamRawChat(ctx context.Context, cfg UpstreamProbeConfig, body any) (int, []byte, error) {
	body, allowed := clampProbeRequestCost(cfg, body)
	if !allowed {
		return 0, nil, fmt.Errorf("probe cost cap exceeded for model %s", cfg.Model)
	}
	endpoint, err := upstreamEndpoint(cfg)
	if err != nil {
		return 0, nil, err
	}
	req, err := upstreamNewRequest(ctx, cfg, endpoint, body)
	if err != nil {
		return 0, nil, err
	}
	client, err := upstreamHTTPClient(cfg)
	if err != nil {
		return 0, nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	limited, err := io.ReadAll(io.LimitReader(resp.Body, upstreamMaxProbeBody))
	return resp.StatusCode, limited, err
}

// upstreamPostRaw sends a POST with the monitor credentials to an explicit URL.
// Used for task submission endpoints.
func upstreamPostRaw(ctx context.Context, cfg UpstreamProbeConfig, url string, body any) (int, []byte, error) {
	req, err := upstreamNewRequest(ctx, cfg, url, body)
	if err != nil {
		return 0, nil, err
	}
	client, err := upstreamHTTPClient(cfg)
	if err != nil {
		return 0, nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	limited, err := io.ReadAll(io.LimitReader(resp.Body, upstreamMaxProbeBody))
	return resp.StatusCode, limited, err
}

// upstreamGetRaw sends a GET with the monitor credentials to an explicit URL.
// Used for task polling and artifact listing.
func upstreamGetRaw(ctx context.Context, cfg UpstreamProbeConfig, url string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, nil, err
	}
	if err := setConfiguredAPIKeyHeader(req, cfg); err != nil {
		return 0, nil, err
	}
	client, err := upstreamHTTPClient(cfg)
	if err != nil {
		return 0, nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	limited, err := io.ReadAll(io.LimitReader(resp.Body, upstreamMaxProbeBody))
	return resp.StatusCode, limited, err
}

// upstreamStructuredErrorOK reports whether a body is a parseable structured
// error object. Both OpenAI ({error:{message,...}}) and Anthropic
// ({type:"error",error:{...}}) shapes are accepted.
func upstreamStructuredErrorOK(status int, body []byte) bool {
	if status < 400 || status > 499 {
		return false
	}
	var openai struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
		Type string `json:"type"`
	}
	if common.Unmarshal(body, &openai) == nil && (openai.Error.Message != "" || openai.Type != "") {
		return true
	}
	var anthropic struct {
		Type  string `json:"type"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	return common.Unmarshal(body, &anthropic) == nil && anthropic.Error.Message != ""
}

// pinnedUterProbeToken builds the Authorization value for the through-Uter
// billing leg. A monitor probe must settle on the EXACT channel under test:
// without a channel pin the gateway routes by the token's default group and
// can silently charge a different channel/model than the one being verified.
// The gateway's admin channel-pin contract is Bearer sk-<key>-<channelId>
// (middleware/auth.go SetupContextForToken): it trims "sk-", splits on "-",
// uses parts[0] as the token key and parts[1] as the forced channel id. So the
// key itself must not contain "-"; anything ambiguous is rejected fail-closed.
// A valid channel id is mandatory: an unpinned probe is never allowed to spend.
func pinnedUterProbeToken(token string, channelID int) (string, error) {
	if channelID <= 0 {
		return "", fmt.Errorf("probe channel id must be positive for a pinned through-Uter request")
	}
	// 用户红线：账单腿只能用用户手动配置并解密出的密钥；pin 派生必须基于它，
	// 绝不允许代码凭空构造一个 token 来调用网关。
	trimmed, err := configuredMonitorSecret(token, "configured Uter probe token")
	if err != nil {
		return "", err
	}
	key := strings.TrimPrefix(trimmed, "sk-")
	key = strings.TrimSpace(key)
	if key == "" {
		return "", fmt.Errorf("probe token key is empty")
	}
	if strings.Contains(key, "-") {
		// Ambiguous with the pin delimiter; refuse rather than let the gateway
		// parse a wrong key or a wrong channel id.
		return "", fmt.Errorf("probe token key must not contain '-'")
	}
	return "sk-" + key + "-" + strconv.Itoa(channelID), nil
}

// throughUterChat sends a minimal chat request through the Uter platform itself
// (not directly to the upstream). The response carries the platform request id
// in a header, which the caller uses to look up the real ledger deduction.
// The request is pinned to cfg.ChannelID and uses cfg.Model (the platform alias
// under test), never the upstream model id and never a gateway-selected channel.
// The token is used only in memory and never logged.
// throughUterBases splits the configured base URL(s). Multiple bases are
// comma-separated and tried in order, e.g. "https://uter.ai,http://localhost:3000".
// This lets one monitor task work both in production (public DNS) and on a
// development host where the public name cannot resolve. A blank entry is
// ignored; a single value keeps the historical behaviour exactly.
func throughUterBases(raw string) []string {
	bases := make([]string, 0, 2)
	seen := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		base := strings.TrimRight(strings.TrimSpace(part), "/")
		if base == "" || seen[base] {
			continue
		}
		seen[base] = true
		bases = append(bases, base)
	}
	return bases
}

func throughUterChat(ctx context.Context, cfg UpstreamProbeConfig, prompt string) (status int, body []byte, requestID string, err error) {
	bases := throughUterBases(cfg.UterBaseURL)
	if len(bases) == 0 || strings.TrimSpace(cfg.UterToken) == "" {
		return 0, nil, "", fmt.Errorf("uter base url or token is empty")
	}
	pinnedToken, err := pinnedUterProbeToken(cfg.UterToken, cfg.ChannelID)
	if err != nil {
		return 0, nil, "", err
	}
	payload := openAIChatRequest{
		Model:       cfg.Model,
		Messages:    []upstreamMsg{{Role: "user", Content: prompt}},
		MaxTokens:   probeBudgetMath,
		Temperature: 0,
	}
	clamped, allowed := clampProbeRequestCost(cfg, payload)
	if !allowed {
		return 0, nil, "", fmt.Errorf("probe cost cap exceeded for model %s", cfg.Model)
	}
	payload = clamped.(openAIChatRequest)
	encoded, err := common.Marshal(payload)
	if err != nil {
		return 0, nil, "", err
	}
	client, err := upstreamHTTPClient(cfg)
	if err != nil {
		return 0, nil, "", err
	}

	var lastErr error
	var lastBase string
	for _, base := range bases {
		endpoint := strings.TrimSuffix(base, "/v1") + "/v1/chat/completions"
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(encoded))
		if reqErr != nil {
			lastErr, lastBase = reqErr, base
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+pinnedToken)
		resp, doErr := client.Do(req)
		if doErr != nil {
			// Transport-level failure (DNS/connection refused/timeout): the
			// next candidate may still be reachable. A real HTTP response is
			// never retried on another base - 4xx/5xx is a server verdict, not
			// a routing failure, and must be reported as-is.
			// Remember which base failed: a timeout on the local gateway can
			// still settle asynchronously after the client gave up, so the
			// report must not hide that behind a later DNS error.
			lastErr, lastBase = doErr, base
			continue
		}
		requestID = resp.Header.Get(common.RequestIdKey)
		limited, readErr := io.ReadAll(io.LimitReader(resp.Body, upstreamMaxProbeBody))
		resp.Body.Close()
		if readErr == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			prompt, completion := parseChatUsage(limited)
			chargeProbeUsage(cfg, prompt, completion)
		}
		return resp.StatusCode, limited, requestID, readErr
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no usable Uter base url")
	} else if strings.TrimSpace(lastBase) != "" {
		lastErr = fmt.Errorf("Uter base %s: %w", lastBase, lastErr)
	}
	return 0, nil, "", lastErr
}

// parseChatUsage extracts token counts from a non-streaming chat response body.
func parseChatUsage(body []byte) (prompt, completion int) {
	var parsed struct {
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if common.Unmarshal(body, &parsed) != nil {
		return 0, 0
	}
	return parsed.Usage.PromptTokens, parsed.Usage.CompletionTokens
}
