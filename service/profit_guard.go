/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/logger"
	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relaykit/dto"
	relaytypes "github.com/uter-ai/uter/relaykit/types"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// Runtime profit guard action values. "observe" records the risk in dry_run
// mode; "block" is returned only when enforce mode is explicitly enabled.
const (
	RuntimeProfitGuardAllow   = "allow"
	RuntimeProfitGuardObserve = "observe"
	RuntimeProfitGuardBlock   = "block"
)

// RuntimeProfitGuardInput is the complete fact set needed to decide whether
// forwarding a request can lose money. It is intentionally a pure struct so
// the decision matrix can be tested without gin, database or Redis.
type RuntimeProfitGuardInput struct {
	Enabled           bool
	Mode              string
	MinMarginRate     float64
	UnverifiedAction  string
	MappedModelAction string
	MaxOutputTokens   int

	SaleQuota    int64
	QuotaPerUnit float64

	PurchaseContract   string
	PurchaseVerified   bool
	PurchasePrimaryUSD *float64
	PurchaseSource     string
	Currency           string
	FXRate             float64
	IsUterAPICredit    bool
	CreditCostRate     float64
	USDExchangeRate    float64

	Usage              map[string]any
	WalletQuotaClamped bool
	ModelMapped        bool
	FreeModel          bool
}

// RuntimeProfitGuardDecision is the audit-facing result of one pre-consume
// decision. Reasons are stable machine-readable codes, never localized text.
type RuntimeProfitGuardDecision struct {
	Action     string
	Reasons    []string
	RevenueUSD decimal.Decimal
	CostUSD    decimal.Decimal
	MarginRate float64
	Verified   bool
	Rows       []model.BillingCostBreakdown
}

// EvaluateRuntimeProfitGuard compares estimated sale revenue against the
// worst-case cost of the frozen purchase contract. It never changes prices:
// it only returns allow/observe/block.
func EvaluateRuntimeProfitGuard(input RuntimeProfitGuardInput) RuntimeProfitGuardDecision {
	decision := RuntimeProfitGuardDecision{
		Action:     RuntimeProfitGuardAllow,
		RevenueUSD: decimal.Zero,
		CostUSD:    decimal.Zero,
		MarginRate: 1,
		Verified:   false,
	}
	if !input.Enabled || input.FreeModel {
		return decision
	}

	blockReasons := make([]string, 0, 4)
	observeReasons := make([]string, 0, 4)

	quotaPerUnit := input.QuotaPerUnit
	if quotaPerUnit <= 0 || math.IsNaN(quotaPerUnit) || math.IsInf(quotaPerUnit, 0) {
		blockReasons = append(blockReasons, "invalid_quota_per_unit")
		quotaPerUnit = float64(common.QuotaPerUnit)
	}
	if input.SaleQuota > 0 {
		decision.RevenueUSD = decimal.NewFromInt(input.SaleQuota).Div(decimal.NewFromFloat(quotaPerUnit))
	}

	rows, verified := buildPurchaseCostRows(input.PurchaseContract, input.Usage)
	if len(rows) == 0 && input.PurchasePrimaryUSD != nil &&
		!math.IsNaN(*input.PurchasePrimaryUSD) && !math.IsInf(*input.PurchasePrimaryUSD, 0) &&
		*input.PurchasePrimaryUSD > 0 {
		rows = runtimeFallbackCostRows(input.Usage, *input.PurchasePrimaryUSD)
	}
	decision.Rows = rows
	decision.Verified = input.PurchaseVerified && verified

	costFactor := decimal.NewFromInt(1)
	if input.IsUterAPICredit {
		if input.CreditCostRate <= 0 || math.IsNaN(input.CreditCostRate) || math.IsInf(input.CreditCostRate, 0) ||
			input.USDExchangeRate <= 0 || math.IsNaN(input.USDExchangeRate) || math.IsInf(input.USDExchangeRate, 0) {
			blockReasons = append(blockReasons, "invalid_credit_cost_basis")
		} else {
			costFactor = costFactor.
				Mul(decimal.NewFromFloat(input.CreditCostRate)).
				Div(decimal.NewFromFloat(input.USDExchangeRate))
		}
	}
	for _, row := range rows {
		decision.CostUSD = decision.CostUSD.Add(row.AmountUSD.Decimal())
	}
	decision.CostUSD = decision.CostUSD.Mul(costFactor)

	if decision.RevenueUSD.IsPositive() {
		decision.MarginRate, _ = decision.RevenueUSD.Sub(decision.CostUSD).Div(decision.RevenueUSD).Float64()
	} else if decision.CostUSD.IsPositive() {
		decision.MarginRate = -1
	}
	if math.IsNaN(decision.MarginRate) || math.IsInf(decision.MarginRate, 0) {
		decision.MarginRate = -1
		blockReasons = append(blockReasons, "invalid_margin")
	}

	if decision.MarginRate <= input.MinMarginRate {
		blockReasons = append(blockReasons, "margin_below_minimum")
	}
	if !decision.Verified {
		if strings.EqualFold(input.UnverifiedAction, operation_setting.RuntimeProfitGuardUnverifiedBlock) {
			blockReasons = append(blockReasons, "purchase_unverified")
		} else {
			observeReasons = append(observeReasons, "purchase_unverified")
		}
	}
	if input.WalletQuotaClamped {
		blockReasons = append(blockReasons, "wallet_quota_clamp")
	}
	if input.ModelMapped {
		if strings.EqualFold(input.MappedModelAction, operation_setting.RuntimeProfitGuardMappedBlock) {
			blockReasons = append(blockReasons, "model_replaced")
		} else {
			observeReasons = append(observeReasons, "model_replaced")
		}
	}

	reasons := append(append([]string{}, blockReasons...), observeReasons...)
	if len(blockReasons) == 0 && len(observeReasons) == 0 {
		return decision
	}
	decision.Reasons = reasons
	if strings.EqualFold(input.Mode, operation_setting.RuntimeProfitGuardModeEnforce) && len(blockReasons) > 0 {
		decision.Action = RuntimeProfitGuardBlock
		return decision
	}
	decision.Action = RuntimeProfitGuardObserve
	return decision
}

// enforceRuntimeProfitGuardRequest builds the guard input from the unified
// pre-consume entry point and rejects the request only in enforce mode.
// isUterOwnedCreditChannelType is the single, explicit map of which channel
// types settle through the Uter-owned credit ledger. Each channel owns one
// case so a change to UterRoute (65) can never reclassify Uter-Claude (66) or
// Uter-GPT (67), and vice versa. Callers must use this instead of a shared
// "family || route" boolean expression.
func isUterOwnedCreditChannelType(channelType int) bool {
	switch channelType {
	case constant.ChannelTypeUterRoute: // 优特-精选 / Uter-Router
		return true
	case constant.ChannelTypeUterAPI: // 优特订阅 / Uter-API
		return true
	case constant.ChannelTypeUterClaude:
		return true
	case constant.ChannelTypeUterGPT:
		return true
	default:
		return false
	}
}

// runtimeProfitGuardCreditCostRate resolves the recharge cost rate from the
// billing identity of the request. UterRoute (65) settles under "uterroute"
// and uses the Uter Select setting (6.886); Uter-API (64) and legacy credit
// rows keep the subscription setting (1.0304).
func runtimeProfitGuardCreditCostRate(relayInfo *relaycommon.RelayInfo) float64 {
	if relayInfo == nil {
		return operation_setting.GetUterAPICreditPurchaseCostRate()
	}
	provider := strings.TrimSpace(relayInfo.ChannelPricingProvider)
	if provider == "" {
		source := strings.ToLower(strings.TrimSpace(relayInfo.ChannelPricingPurchaseSource))
		if strings.Contains(source, "uterroute") {
			provider = "uterroute"
		}
	}
	return operation_setting.GetCreditPurchaseCostRateForProvider(provider)
}

func enforceRuntimeProfitGuardRequest(c *gin.Context, saleQuota int, relayInfo *relaycommon.RelayInfo) *relaytypes.NewAPIError {
	if relayInfo == nil {
		return nil
	}
	settings := operation_setting.GetRuntimeProfitGuard()
	contract := strings.TrimSpace(relayInfo.ChannelPricingPurchaseContract)
	source := strings.TrimSpace(relayInfo.ChannelPricingPurchaseSource)
	lowerSource := strings.ToLower(source)
	// ISOLATION CONTRACT: each Uter-owned channel owns one explicit case.
	// Never collapse these into a shared family predicate — a change to one
	// channel must not silently reclassify another channel's credit path.
	isCreditChannelType := isUterOwnedCreditChannelType(relayInfo.GetChannelType())
	isCredit := isCreditChannelType ||
		strings.Contains(lowerSource, "uterapi") ||
		strings.Contains(lowerSource, "uterclaude") ||
		strings.Contains(lowerSource, "utergpt") ||
		strings.Contains(lowerSource, "uterroute") ||
		strings.Contains(lowerSource, "xxapi")

	input := RuntimeProfitGuardInput{
		Enabled:            settings.Enabled,
		Mode:               settings.Mode,
		MinMarginRate:      settings.MinMarginRate,
		UnverifiedAction:   settings.UnverifiedAction,
		MappedModelAction:  settings.MappedModelAction,
		MaxOutputTokens:    settings.MaxOutputTokens,
		SaleQuota:          int64(saleQuota),
		QuotaPerUnit:       float64(common.QuotaPerUnit),
		PurchaseContract:   contract,
		PurchaseVerified:   relayInfo.ChannelPricingPurchaseVerified,
		PurchasePrimaryUSD: relayInfo.ChannelPricingPurchaseUSD,
		PurchaseSource:     source,
		Currency:           relayInfo.ChannelPricingCurrency,
		FXRate:             relayInfo.ChannelPricingFXRate,
		IsUterAPICredit:    isCredit,
		CreditCostRate:     runtimeProfitGuardCreditCostRate(relayInfo),
		USDExchangeRate:    operation_setting.USDExchangeRate,
		Usage:              runtimeProfitGuardUsageForRequest(relayInfo, contract, settings.MaxOutputTokens),
		WalletQuotaClamped: relayInfo.QuotaClamp != nil,
		ModelMapped: relayInfo.ChannelMeta != nil && relayInfo.IsModelMapped &&
			strings.TrimSpace(relayInfo.UpstreamModelName) != "" &&
			relayInfo.UpstreamModelName != relayInfo.GetBillingModelName(),
		FreeModel: relayInfo.PriceData.FreeModel,
	}
	decision := EvaluateRuntimeProfitGuard(input)
	if decision.Action == RuntimeProfitGuardAllow {
		return nil
	}
	if c != nil {
		logger.LogWarn(c, common.LogText(
			"runtime profit guard: action=%s reasons=%s model=%s channel=%d revenueUSD=%s costUSD=%s margin=%.6f verified=%t",
			decision.Action,
			strings.Join(decision.Reasons, ","),
			relayInfo.GetBillingModelName(),
			relayInfo.GetChannelID(),
			decision.RevenueUSD.String(),
			decision.CostUSD.String(),
			decision.MarginRate,
			decision.Verified,
		))
	}
	if decision.Action != RuntimeProfitGuardBlock {
		return nil
	}
	return relaytypes.NewErrorWithStatusCode(
		fmt.Errorf("request blocked by runtime profit guard: %s", strings.Join(decision.Reasons, ",")),
		relaytypes.ErrorCodeModelPriceError,
		http.StatusBadRequest,
		relaytypes.ErrOptionWithSkipRetry(),
	)
}

// runtimeProfitGuardUsageForRequest converts the request's known upper bounds
// into the usage shape consumed by the existing purchase-cost engine. Cache
// reads/writes are allocated to whichever priced input dimension is most
// expensive, so an upstream cache hit can never make the guard underestimate.
func runtimeProfitGuardUsageForRequest(relayInfo *relaycommon.RelayInfo, contract string, outputLimit int) map[string]any {
	promptTokens := relayInfo.GetEstimatePromptTokens()
	if promptTokens <= 0 && relayInfo.TieredBillingSnapshot != nil {
		promptTokens = relayInfo.TieredBillingSnapshot.EstimatedPromptTokens
	}
	if promptTokens < 0 {
		promptTokens = 0
	}
	maxOutputTokens := runtimeRequestedMaxOutputTokens(relayInfo)
	if maxOutputTokens < 0 {
		maxOutputTokens = 0
	}
	if outputLimit > 0 && (maxOutputTokens == 0 || maxOutputTokens > outputLimit) {
		maxOutputTokens = outputLimit
	}

	usage := map[string]any{
		"prompt_tokens":     float64(promptTokens),
		"completion_tokens": float64(maxOutputTokens),
	}
	if _, isImage := relayInfo.Request.(*dto.ImageRequest); isImage {
		usage["image_count"] = float64(relayInfo.RequestedImageCount())
	}
	if strings.TrimSpace(contract) == "" {
		return usage
	}
	cost := model.ParseChannelPurchaseCost(contract)
	if cost == nil || strings.TrimSpace(cost.Pricing.BillingExpr) != "" ||
		cost.Pricing.Mode == model.ChannelPricingModeTieredExpr {
		return usage
	}
	prices := purchasePriceBookFor(cost.Pricing, float64(promptTokens))

	inputKey, _ := runtimeMostExpensiveDimension([]runtimePriceDimension{
		{key: "prompt_tokens", price: prices.input},
		{key: "cache_read_tokens", price: prices.cacheRead},
		{key: "cache_creation_tokens", price: prices.cacheWrite},
		{key: "audio_input_tokens", price: prices.audioInput},
		{key: "thinking_input_tokens", price: prices.thinkingIn},
		{key: "image_tokens", price: prices.imageInput},
	})
	if inputKey != "" && inputKey != "prompt_tokens" && promptTokens > 0 {
		usage["prompt_tokens"] = float64(0)
		usage[inputKey] = float64(promptTokens)
	}
	outputKey, _ := runtimeMostExpensiveDimension([]runtimePriceDimension{
		{key: "completion_tokens", price: prices.output},
		{key: "audio_output_tokens", price: prices.audioOutput},
		{key: "thinking_output_tokens", price: prices.thinkingOut},
	})
	if outputKey != "" && outputKey != "completion_tokens" && maxOutputTokens > 0 {
		usage["completion_tokens"] = float64(0)
		usage[outputKey] = float64(maxOutputTokens)
	}
	return usage
}

type runtimePriceDimension struct {
	key   string
	price *model.Money
}

func runtimeMostExpensiveDimension(candidates []runtimePriceDimension) (string, *model.Money) {
	bestKey := ""
	var best *model.Money
	for _, candidate := range candidates {
		if candidate.price == nil || !candidate.price.Decimal().IsPositive() {
			continue
		}
		if best == nil || candidate.price.Decimal().GreaterThan(best.Decimal()) {
			bestKey = candidate.key
			best = candidate.price
		}
	}
	return bestKey, best
}

func runtimeRequestedMaxOutputTokens(relayInfo *relaycommon.RelayInfo) int {
	if relayInfo == nil || relayInfo.Request == nil {
		return 0
	}
	switch request := relayInfo.Request.(type) {
	case *dto.GeneralOpenAIRequest:
		return max(positiveIntPtr(request.MaxTokens), positiveIntPtr(request.MaxCompletionTokens))
	case *dto.OpenAIResponsesRequest:
		return positiveIntPtr(request.MaxOutputTokens)
	case *dto.ClaudeRequest:
		return positiveIntPtr(request.MaxTokens)
	default:
		return 0
	}
}

func positiveIntPtr[T ~int | ~int32 | ~int64 | ~uint | ~uint32 | ~uint64](value *T) int {
	if value == nil || *value <= 0 {
		return 0
	}
	if uint64(*value) > uint64(math.MaxInt) {
		return math.MaxInt
	}
	return int(*value)
}

// runtimeFallbackCostRows mirrors the settlement fallback for a channel quote
// without a verified contract. The resulting rows are always treated as
// unverified by EvaluateRuntimeProfitGuard.
func runtimeFallbackCostRows(usage map[string]any, primaryUSD float64) []model.BillingCostBreakdown {
	price := model.MoneyFromFloat(primaryUSD)
	dimensions := []purchaseCostDimension{
		{"input", usageQuantity(usage, "prompt_tokens", "input_tokens"), purchaseUnitMillionTokens, &price},
		{"cache_read", usageQuantity(usage, "cache_read_tokens", "cached_tokens"), purchaseUnitMillionTokens, &price},
		{"cache_write", usageQuantity(usage, "cache_creation_tokens", "cache_write_tokens"), purchaseUnitMillionTokens, &price},
		{"output", usageQuantity(usage, "completion_tokens", "output_tokens"), purchaseUnitMillionTokens, &price},
		{"image", usageQuantity(usage, "image_count"), purchaseUnitImage, &price},
		{"duration", usageQuantity(usage, "seconds", "duration_seconds", "duration"), purchaseUnitSecond, &price},
	}
	rows := make([]model.BillingCostBreakdown, 0, len(dimensions))
	for _, dimension := range dimensions {
		if dimension.quantity <= 0 {
			continue
		}
		amount := financialDecimal(dimension.quantity).Mul(price.Decimal())
		if dimension.unit == purchaseUnitMillionTokens {
			amount = amount.Div(decimal.NewFromInt(1_000_000))
		}
		rows = append(rows, model.BillingCostBreakdown{
			Dimension:    dimension.name,
			Quantity:     dimension.quantity,
			Unit:         dimension.unit,
			UnitPriceUSD: *dimension.price,
			AmountUSD:    model.MoneyFromDecimal(amount),
			Currency:     "USD",
			FXRate:       1,
			Issue:        "purchase_unverified",
			Verified:     false,
		})
	}
	return rows
}
