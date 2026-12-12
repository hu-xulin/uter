package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// dreamrouterPricingChainFixture 锁定从上游公开价格接口到 Uter 落库行的第一段链路：
// 上游原始 billing_expr / billing_mode 必须与归一化后落库值逐字一致，且落库六价行
// 必须通过生产自洽核验器。下游比较 API 与展示层分别由独立的测试继续交叉验证。
type dreamrouterPricingChainFixture struct {
	Models []struct {
		ModelName string `json:"model_name"`
		Upstream  struct {
			BillingMode string `json:"billing_mode"`
			BillingExpr string `json:"billing_expr"`
		} `json:"upstream"`
		Record struct {
			ChannelID         int    `json:"channel_id"`
			Provider          string `json:"provider"`
			ModelName         string `json:"model_name"`
			ConditionKey      string `json:"condition_key"`
			NormalizedPricing string `json:"normalized_pricing"`
			InternalPricing   string `json:"internal_pricing"`
		} `json:"record"`
	} `json:"models"`
}

func TestDreamrouterPricingChainFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "dreamrouter-pricing-chain.json"))
	require.NoError(t, err)

	var fixture dreamrouterPricingChainFixture
	require.NoError(t, json.Unmarshal(raw, &fixture))
	require.NotEmpty(t, fixture.Models)

	seen := make(map[string]bool)
	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	for _, item := range fixture.Models {
		t.Run(item.ModelName+"/"+item.Record.ConditionKey, func(t *testing.T) {
			seen[item.ModelName] = true
			require.Equal(t, item.ModelName, item.Record.ModelName)

			var normalized model.ChannelOfficialPricing
			require.NoError(t, json.Unmarshal([]byte(item.Record.NormalizedPricing), &normalized))
			require.Equal(t, item.Upstream.BillingMode, normalized.BillingMode)
			require.Equal(t, item.Upstream.BillingExpr, normalized.BillingExpr)

			verdict := VerifyChannelPricingRecordSelfConsistency(model.ChannelOfficialPricingRecord{
				ChannelId:         item.Record.ChannelID,
				Provider:          item.Record.Provider,
				ModelName:         item.Record.ModelName,
				ConditionKey:      item.Record.ConditionKey,
				NormalizedPricing: item.Record.NormalizedPricing,
				InternalPricing:   item.Record.InternalPricing,
			}, now)
			require.Equal(t, ChannelPricingSelfCheckCorrect, verdict.Status,
				"reasons=%v warnings=%v", verdict.Reasons, verdict.Warnings)
		})
	}

	require.True(t, seen["gemini-3.1-flash-image"])
	require.True(t, seen["MiniMax-H3-Max"])
	require.True(t, seen["MiniMax-H3"])
}
