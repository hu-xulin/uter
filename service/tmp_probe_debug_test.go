package service

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTmpProbeDebug(t *testing.T) {
	key := os.Getenv("TMP_PROBE_KEY")
	if key == "" {
		t.Skip("TMP_PROBE_KEY missing")
	}
	if os.Getenv("TMP_PROBE_KNOWN") == "1" {
		monitorProbeReference = func(string) map[string]float64 {
			return map[string]float64{"model_ratio": 15, "completion_ratio": 4}
		}
	}
	cfg := UpstreamProbeConfig{
		BaseURL:   "https://xxapi.ai",
		APIKey:    key,
		Protocol:  UpstreamProtocolOpenAI,
		Depth:     UpstreamDepthStandard,
		Timeout:   60 * time.Second,
		Model:     "claude-opus-5-5",
		ChannelID: 1453,
	}
	prompt := upstreamProbePromptChatCombined
	budget, allowed := probePromptBudget(cfg, prompt, probeBudgetChatStandard)
	price, known, incomplete := monitorProbePriceForModel(cfg.Model)
	fmt.Printf("TMP_BUDGET=%d ALLOWED=%t KNOWN=%t INCOMPLETE=%t PRICE=%+v EXPECTED_CALLS=%d CEILING=%.8f\n",
		budget, allowed, known, incomplete, price, probeExpectedCalls(cfg.Depth), probeCostCeiling(cfg))
	if os.Getenv("TMP_PROBE_BUDGET_ONLY") == "1" {
		return
	}
	fmt.Printf("TMP_PROTOCOLS=%s\n", strings.Join(directProbeProtocols(cfg), ","))
	if os.Getenv("TMP_PROBE_ONLY_CHAT") != "1" {
		for _, protocol := range directProbeProtocols(cfg) {
			start := time.Now()
			res, err := upstreamChatOnce(context.Background(), cfg, http.DefaultClient, protocol, prompt, probeBudgetChatStandard, true)
			fmt.Printf("TMP_ONCE_PROTOCOL=%s DURATION=%s\n", protocol, time.Since(start))
			if err != nil {
				fmt.Printf("TMP_ONCE_ERROR=%s\n", err.Error())
				continue
			}
			fmt.Printf("TMP_ONCE_HTTP=%d CONTENT=%q REASONING=%q PROMPT=%d COMPLETION=%d TOTAL=%d CHUNKS=%d FINISH=%s ENDED=%t\n",
				res.HTTPStatus, res.Content, res.Reasoning, res.PromptTokens, res.CompletionTokens, res.TotalTokens, res.Chunks, res.FinishReason, res.SSEEnded)
		}
	}

	start := time.Now()
	res, err := upstreamChat(context.Background(), cfg, prompt, probeBudgetChatStandard, true)
	fmt.Printf("TMP_PROBE_DURATION=%s\n", time.Since(start))
	if err != nil {
		fmt.Printf("TMP_PROBE_ERROR=%s\n", err.Error())
		return
	}
	fmt.Printf("TMP_PROBE_HTTP=%d CONTENT=%q REASONING=%q PROMPT=%d COMPLETION=%d TOTAL=%d CHUNKS=%d FINISH=%s ENDED=%t\n",
		res.HTTPStatus, res.Content, res.Reasoning, res.PromptTokens, res.CompletionTokens, res.TotalTokens, res.Chunks, res.FinishReason, res.SSEEnded)
}
