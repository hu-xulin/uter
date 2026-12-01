package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// LiteLLM 来源准入：LiteLLM 的记录顺序、provider 名称本身都不构成官方身份证明。
// 只有「原厂 provider + 官方域名证据」的记录才有资格进入官方价格候选池。
func TestLiteLLMOfficialSourceEligibility(t *testing.T) {
	cases := []struct {
		name    string
		model   string
		key     string
		cost    litellmCostEntry
		allowed bool
	}{
		{
			name:  "原厂 provider 与官方域名均匹配",
			model: "deepseek-v4-pro",
			key:   "deepseek/deepseek-v4-pro",
			cost: litellmCostEntry{
				LiteLLMProvider: "deepseek",
				Source:          "https://api-docs.deepseek.com/quick_start/pricing",
			},
			allowed: true,
		},
		{
			name:  "云托管命名空间不得冒充原厂 API",
			model: "deepseek-v4-pro",
			key:   "azure_ai/deepseek-v4-pro",
			cost: litellmCostEntry{
				LiteLLMProvider: "azure_ai",
				Source:          "https://api-docs.deepseek.com",
			},
			allowed: false,
		},
		{
			name:  "第三方聚合器名称相似也不得准入",
			model: "claude-sonnet-4-6",
			key:   "openrouter/claude-sonnet-4-6",
			cost: litellmCostEntry{
				LiteLLMProvider: "openrouter",
				Source:          "https://openrouter.ai/docs",
			},
			allowed: false,
		},
		{
			name:  "伪装官方域名的第三方来源不得准入",
			model: "claude-sonnet-4-6",
			key:   "evil-anthropic/claude-sonnet-4-6",
			cost: litellmCostEntry{
				LiteLLMProvider: "anthropic",
				Source:          "https://evil-anthropic.com.attacker.net/docs",
			},
			allowed: false,
		},
		{
			name:  "无官方证据的 provider 不得凭低价准入",
			model: "mystery-model",
			key:   "cheap-reseller/mystery-model",
			cost: litellmCostEntry{
				LiteLLMProvider: "cheap-reseller",
			},
			allowed: false,
		},
		{
			name:  "阿里云官方域名与 dashscope 别名匹配",
			model: "wan3.0-video",
			key:   "dashscope/wan3.0-video",
			cost: litellmCostEntry{
				LiteLLMProvider: "dashscope",
				Source:          "https://help.aliyun.com/zh/model-studio/model-pricing",
			},
			allowed: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.allowed, litellmOfficialSourceEligible(tc.model, tc.key, tc.cost))
		})
	}
}

func TestLiteLLMParserRejectsUnverifiedSources(t *testing.T) {
	doc := `{
	  "azure_ai/FW-DeepSeek-V4-Pro": {"input_cost_per_token": 4e-7, "output_cost_per_token": 1.32e-6, "litellm_provider": "azure_ai"},
	  "reseller/deepseek-v4-pro": {"input_cost_per_token": 1e-7, "output_cost_per_token": 4e-7, "litellm_provider": "reseller"}
	}`
	prices, err := parseLiteLLMOfficialReference(doc)
	require.ErrorIs(t, err, ErrOfficialProviderNotFound)
	require.Nil(t, prices)
}

func TestLiteLLMParserDoesNotLetCheaperThirdPartyWin(t *testing.T) {
	doc := `{
	  "deepseek/deepseek-v4-pro": {"input_cost_per_token": 1.32e-6, "output_cost_per_token": 3.96e-6, "litellm_provider": "deepseek", "source": "https://api-docs.deepseek.com"},
	  "reseller/deepseek-v4-pro": {"input_cost_per_token": 1e-8, "output_cost_per_token": 1e-8, "litellm_provider": "reseller"}
	}`
	prices, err := parseLiteLLMOfficialReference(doc)
	require.NoError(t, err)
	require.InDelta(t, 0.66, prices["deepseek-v4-pro"]["model_ratio"], 1e-9)
}
