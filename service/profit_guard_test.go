package service

import (
	"encoding/json"
	"math"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/setting/operation_setting"
)

func guardedContract(t *testing.T, input, output, cacheRead, cacheWrite float64, verified bool) string {
	t.Helper()
	cost := model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode:                     model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion:       model.MoneyFromFloatPtr(&input),
			OutputUSDPerMillion:      model.MoneyFromFloatPtr(&output),
			CacheUSDPerMillion:       model.MoneyFromFloatPtr(&cacheRead),
			CreateCacheUSDPerMillion: model.MoneyFromFloatPtr(&cacheWrite),
		},
		Verified: verified,
		Source:   "contract-test",
	}
	raw, err := json.Marshal(cost)
	require.NoError(t, err)
	return string(raw)
}

func guardBaseInput(contract string, usage map[string]any, saleQuota int64) RuntimeProfitGuardInput {
	return RuntimeProfitGuardInput{
		Enabled:           true,
		Mode:              operation_setting.RuntimeProfitGuardModeEnforce,
		MinMarginRate:     0.05,
		UnverifiedAction:  operation_setting.RuntimeProfitGuardUnverifiedBlock,
		MappedModelAction: operation_setting.RuntimeProfitGuardMappedBlock,
		MaxOutputTokens:   4096,
		SaleQuota:         saleQuota,
		QuotaPerUnit:      500000,
		PurchaseContract:  contract,
		PurchaseVerified:  true,
		Usage:             usage,
	}
}

func TestEvaluateRuntimeProfitGuardSafeAndLossMatrix(t *testing.T) {
	contract := guardedContract(t, 1, 2, 0.2, 0.5, true)
	tests := []struct {
		name        string
		usage       map[string]any
		saleQuota   int64
		want        string
		wantReasons []string
	}{
		{
			name: "profitable request is allowed",
			usage: map[string]any{
				"prompt_tokens": 100000, "completion_tokens": 50000,
			},
			saleQuota: 250000,
			want:      RuntimeProfitGuardAllow,
		},
		{
			name: "zero margin is blocked",
			usage: map[string]any{
				"prompt_tokens": 100000, "completion_tokens": 0,
			},
			saleQuota:   50000,
			want:        RuntimeProfitGuardBlock,
			wantReasons: []string{"margin_below_minimum"},
		},
		{
			name: "negative margin is blocked",
			usage: map[string]any{
				"prompt_tokens": 100000, "completion_tokens": 100000,
			},
			saleQuota:   50000,
			want:        RuntimeProfitGuardBlock,
			wantReasons: []string{"margin_below_minimum"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := EvaluateRuntimeProfitGuard(guardBaseInput(contract, test.usage, test.saleQuota))
			assert.Equal(t, test.want, decision.Action)
			for _, reason := range test.wantReasons {
				assert.Contains(t, decision.Reasons, reason)
			}
		})
	}
}

func TestEvaluateRuntimeProfitGuardCacheDimensions(t *testing.T) {
	contract := guardedContract(t, 1, 2, 8, 12, true)
	tests := []struct {
		name  string
		usage map[string]any
	}{
		{name: "cache read", usage: map[string]any{"cache_read_tokens": 100000, "prompt_tokens": 0, "usage_semantic": "openai"}},
		{name: "cache write", usage: map[string]any{"cache_creation_tokens": 100000, "prompt_tokens": 0, "usage_semantic": "openai"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := guardBaseInput(contract, test.usage, 50000)
			decision := EvaluateRuntimeProfitGuard(input)
			assert.Equal(t, RuntimeProfitGuardBlock, decision.Action)
			assert.True(t, decision.CostUSD.GreaterThan(decimal.NewFromFloat(0.7)), "cache cost must use the cached dimension price")
		})
	}
}

func TestRuntimeProfitGuardUsageAllocatesMostExpensiveCacheDimension(t *testing.T) {
	contract := guardedContract(t, 1, 2, 8, 12, true)
	info := &relaycommon.RelayInfo{}
	info.SetEstimatePromptTokens(100000)
	usage := runtimeProfitGuardUsageForRequest(info, contract, 4096)
	assert.Equal(t, float64(0), usage["prompt_tokens"])
	assert.Equal(t, float64(100000), usage["cache_creation_tokens"])
	assert.Equal(t, float64(4096), usage["completion_tokens"])
}

func TestRuntimeProfitGuardUsageRespectsMaxTokensAndOutputLimit(t *testing.T) {
	contract := guardedContract(t, 1, 2, 0, 0, true)
	maxTokens := uint(9000)
	info := &relaycommon.RelayInfo{Request: &dto.GeneralOpenAIRequest{MaxTokens: &maxTokens}}
	info.SetEstimatePromptTokens(1000)

	usage := runtimeProfitGuardUsageForRequest(info, contract, 4096)
	assert.Equal(t, float64(4096), usage["completion_tokens"], "configured ceiling must cap the estimated output")
	assert.Equal(t, float64(1000), usage["prompt_tokens"])

	usage = runtimeProfitGuardUsageForRequest(info, contract, 0)
	assert.Equal(t, float64(9000), usage["completion_tokens"], "zero ceiling means use the request bound")
}

func TestEvaluateRuntimeProfitGuardCreditCostRateAndFX(t *testing.T) {
	contract := guardedContract(t, 10, 0, 0, 0, true)
	usage := map[string]any{"prompt_tokens": 100000, "completion_tokens": 0}
	base := guardBaseInput(contract, usage, 50000)
	base.IsUterAPICredit = true
	base.CreditCostRate = 1.0304
	base.USDExchangeRate = 6.68

	credit := EvaluateRuntimeProfitGuard(base)
	base.IsUterAPICredit = false
	plain := EvaluateRuntimeProfitGuard(base)
	wantFactor := decimal.NewFromFloat(1.0304).Div(decimal.NewFromFloat(6.68))
	require.True(t, plain.CostUSD.IsPositive())
	assert.True(t, credit.CostUSD.Equal(plain.CostUSD.Mul(wantFactor)),
		"credit cost must be scaled by purchase cost rate / live USD rate, got %s vs %s",
		credit.CostUSD, plain.CostUSD)

	base.IsUterAPICredit = true
	base.USDExchangeRate = 0
	invalid := EvaluateRuntimeProfitGuard(base)
	base.USDExchangeRate = 6.68
	assert.Equal(t, RuntimeProfitGuardBlock, invalid.Action)
	assert.Contains(t, invalid.Reasons, "invalid_credit_cost_basis")
}

func TestEnforceRuntimeProfitGuardRequestBeforePreConsume(t *testing.T) {
	previousGuard := operation_setting.GetRuntimeProfitGuard()
	previousRate := operation_setting.USDExchangeRate
	previousCreditRate := operation_setting.GetUterAPICreditPurchaseCostRate()
	t.Cleanup(func() {
		operation_setting.SetRuntimeProfitGuard(previousGuard)
		operation_setting.USDExchangeRate = previousRate
		operation_setting.SetUterAPICreditPurchaseCostRate(previousCreditRate)
	})
	operation_setting.SetRuntimeProfitGuard(operation_setting.RuntimeProfitGuardSettings{
		Enabled:           true,
		Mode:              operation_setting.RuntimeProfitGuardModeEnforce,
		MinMarginRate:     0.05,
		UnverifiedAction:  operation_setting.RuntimeProfitGuardUnverifiedBlock,
		MappedModelAction: operation_setting.RuntimeProfitGuardMappedBlock,
		MaxOutputTokens:   4096,
	})
	operation_setting.USDExchangeRate = 6.68
	operation_setting.SetUterAPICreditPurchaseCostRate(1.0304)

	contract := guardedContract(t, 1000, 0, 0, 0, true)
	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeUterAPI},
	}
	info.SetEstimatePromptTokens(100000)
	info.ChannelPricingPurchaseContract = contract
	info.ChannelPricingPurchaseVerified = true
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	require.NotNil(t, enforceRuntimeProfitGuardRequest(c, 1000, info), "enforce must block a loss-making request")
	dryRun := operation_setting.GetRuntimeProfitGuard()
	dryRun.Mode = operation_setting.RuntimeProfitGuardModeDryRun
	operation_setting.SetRuntimeProfitGuard(dryRun)
	assert.Nil(t, enforceRuntimeProfitGuardRequest(c, 1000, info), "dry_run must not reject traffic")
}

func TestEnforceRuntimeProfitGuardRequestHandlesNilChannelMeta(t *testing.T) {
	previous := operation_setting.GetRuntimeProfitGuard()
	t.Cleanup(func() { operation_setting.SetRuntimeProfitGuard(previous) })
	settings := previous
	settings.Mode = operation_setting.RuntimeProfitGuardModeEnforce
	operation_setting.SetRuntimeProfitGuard(settings)

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	info := &relaycommon.RelayInfo{QuotaClamp: nil}
	info.SetEstimatePromptTokens(10)
	assert.NotPanics(t, func() {
		_ = enforceRuntimeProfitGuardRequest(c, 1000, info)
	})
}

func TestEvaluateRuntimeProfitGuardFailClosedMatrix(t *testing.T) {
	contract := guardedContract(t, 1, 2, 0, 0, false)
	usage := map[string]any{"prompt_tokens": 1000, "completion_tokens": 0}

	t.Run("unverified purchase blocked in enforce", func(t *testing.T) {
		input := guardBaseInput(contract, usage, 500000)
		decision := EvaluateRuntimeProfitGuard(input)
		assert.Equal(t, RuntimeProfitGuardBlock, decision.Action)
		assert.Contains(t, decision.Reasons, "purchase_unverified")
	})

	t.Run("unverified purchase observed when configured", func(t *testing.T) {
		input := guardBaseInput(contract, usage, 500000)
		input.UnverifiedAction = operation_setting.RuntimeProfitGuardUnverifiedObserve
		decision := EvaluateRuntimeProfitGuard(input)
		assert.Equal(t, RuntimeProfitGuardObserve, decision.Action)
		assert.NotContains(t, decision.Reasons, "purchase_unverified_blocked")
	})

	t.Run("dry run never rejects", func(t *testing.T) {
		input := guardBaseInput(contract, map[string]any{"prompt_tokens": 100000}, 1)
		input.Mode = operation_setting.RuntimeProfitGuardModeDryRun
		decision := EvaluateRuntimeProfitGuard(input)
		assert.Equal(t, RuntimeProfitGuardObserve, decision.Action)
		assert.Contains(t, decision.Reasons, "margin_below_minimum")
	})

	t.Run("wallet clamp fails closed", func(t *testing.T) {
		input := guardBaseInput(contract, usage, 500000)
		input.PurchaseVerified = true
		input.WalletQuotaClamped = true
		decision := EvaluateRuntimeProfitGuard(input)
		assert.Equal(t, RuntimeProfitGuardBlock, decision.Action)
		assert.Contains(t, decision.Reasons, "wallet_quota_clamp")
	})

	t.Run("model replacement fails closed", func(t *testing.T) {
		input := guardBaseInput(contract, usage, 500000)
		input.PurchaseVerified = true
		input.ModelMapped = true
		decision := EvaluateRuntimeProfitGuard(input)
		assert.Equal(t, RuntimeProfitGuardBlock, decision.Action)
		assert.Contains(t, decision.Reasons, "model_replaced")
	})

	t.Run("free model bypasses the guard", func(t *testing.T) {
		input := guardBaseInput(contract, usage, 0)
		input.FreeModel = true
		assert.Equal(t, RuntimeProfitGuardAllow, EvaluateRuntimeProfitGuard(input).Action)
	})

	t.Run("invalid quota per unit fails closed", func(t *testing.T) {
		input := guardBaseInput(contract, usage, 500000)
		input.QuotaPerUnit = math.NaN()
		input.PurchaseVerified = true
		decision := EvaluateRuntimeProfitGuard(input)
		assert.Equal(t, RuntimeProfitGuardBlock, decision.Action)
		assert.Contains(t, decision.Reasons, "invalid_quota_per_unit")
	})
}
