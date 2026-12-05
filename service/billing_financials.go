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
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	"github.com/uter-ai/uter/relaykit/relayconvert"
	hosttypes "github.com/uter-ai/uter/types"

	"github.com/shopspring/decimal"
)

// 采购成本维度单位。token 类维度按百万 token 计价，其余按单个计量单位计价。
const (
	purchaseUnitMillionTokens = "1m_tokens"
	purchaseUnitImage         = "image"
	purchaseUnitCall          = "call"
	purchaseUnitSecond        = "second"
	purchaseUnitMinute        = "minute"
)

// financialDecimal converts a float64 quota conversion constant into decimal.
// Monetary values are carried as model.Money after the exact-type migration.
func financialDecimal(value float64) decimal.Decimal {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return decimal.Zero
	}
	return decimal.NewFromFloat(value)
}

// purchasePriceBook is the purchase contract reduced to one price per metered
// dimension: either the selected tier or the contract's scalar values.
type purchasePriceBook struct {
	tier                         string
	input, output                *model.Money
	cacheRead, cacheWrite        *model.Money
	audioInput, audioOutput      *model.Money
	imageInput, thinkingIn       *model.Money
	thinkingOut                  *model.Money
	perImage, perSecond, perCall *model.Money
	perMinute                    *model.Money
}

type purchaseCostDimension struct {
	name     string
	quantity float64
	unit     string
	price    *model.Money
}

// usageQuantity reads the first matching key as a finite non-negative number.
// Billing usage arrives as JSON in production and as typed maps in tests, so
// both shapes are accepted.
func usageQuantity(usage map[string]any, keys ...string) float64 {
	for _, key := range keys {
		value, ok := usage[key]
		if !ok {
			continue
		}
		switch typed := value.(type) {
		case float64:
			return nonNegativeFinite(typed)
		case float32:
			return nonNegativeFinite(float64(typed))
		case int:
			return nonNegativeFinite(float64(typed))
		case int64:
			return nonNegativeFinite(float64(typed))
		case json.Number:
			parsed, err := typed.Float64()
			if err == nil {
				return nonNegativeFinite(parsed)
			}
		case string:
			if parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64); err == nil {
				return nonNegativeFinite(parsed)
			}
		}
	}
	return 0
}

func nonNegativeFinite(value float64) float64 {
	if value < 0 || value != value || value > 1e18 {
		return 0
	}
	return value
}

// selectPurchaseTier picks the cost tier that covers the request's input
// volume. Tiered contracts bill the whole request at the matched range.
func selectPurchaseTier(pricing model.ChannelInternalPricing, inputTokens float64) (model.ChannelInternalPricingTier, bool) {
	if len(pricing.Tiers) == 0 {
		return model.ChannelInternalPricingTier{}, false
	}
	for _, tier := range pricing.Tiers {
		if tier.MinInputTokens > 0 && inputTokens < float64(tier.MinInputTokens) {
			continue
		}
		if tier.MaxInputTokens > 0 && inputTokens > float64(tier.MaxInputTokens) {
			continue
		}
		return tier, true
	}
	return pricing.Tiers[0], true
}

func purchasePriceBookFor(pricing model.ChannelInternalPricing, inputTokens float64) purchasePriceBook {
	book := purchasePriceBook{
		input: pricing.InputUSDPerMillion, output: pricing.OutputUSDPerMillion,
		cacheRead: pricing.CacheUSDPerMillion, cacheWrite: pricing.CreateCacheUSDPerMillion,
		audioInput: pricing.AudioInputUSDPerMillion, audioOutput: pricing.AudioOutputUSDPerMillion,
		imageInput: pricing.ImageInputUSDPerMillion,
		thinkingIn: pricing.ThinkingInputUSDPerMillion, thinkingOut: pricing.ThinkingOutputUSDPerMillion,
		perSecond: pricing.PerSecondUSD, perCall: pricing.PerCallUSD, perMinute: pricing.PerMinuteUSD,
	}
	tier, ok := selectPurchaseTier(pricing, inputTokens)
	if !ok {
		return book
	}
	book.tier = tier.RangeName
	if tier.InputUSDPerMillion != nil {
		book.input = tier.InputUSDPerMillion
	}
	if tier.OutputUSDPerMillion != nil {
		book.output = tier.OutputUSDPerMillion
	}
	if tier.CacheUSDPerMillion != nil {
		book.cacheRead = tier.CacheUSDPerMillion
	}
	if tier.CreateCacheUSDPerMillion != nil {
		book.cacheWrite = tier.CreateCacheUSDPerMillion
	}
	if tier.AudioInputUSDPerMillion != nil {
		book.audioInput = tier.AudioInputUSDPerMillion
	}
	if tier.AudioOutputUSDPerMillion != nil {
		book.audioOutput = tier.AudioOutputUSDPerMillion
	}
	if tier.ImageInputUSDPerMillion != nil {
		book.imageInput = tier.ImageInputUSDPerMillion
	}
	if tier.ThinkingInputUSDPerMillion != nil {
		book.thinkingIn = tier.ThinkingInputUSDPerMillion
	}
	if tier.ThinkingOutputUSDPerMillion != nil {
		book.thinkingOut = tier.ThinkingOutputUSDPerMillion
	}
	book.perImage = tier.PerUnitUSD
	return book
}

// buildPurchaseCostRows prices every metered dimension of one request from the
// contract frozen at submit time. A dimension the contract does not price is
// reported as purchase_missing with a zero amount instead of being silently
// billed at the sale price.
func usageHasInvalidDimensionValues(usage map[string]any) bool {
	for key, value := range usage {
		if !strings.HasSuffix(key, "_tokens") &&
			key != "image_count" && key != "duration_seconds" && key != "duration_minutes" {
			continue
		}
		switch number := value.(type) {
		case float64:
			if math.IsNaN(number) || math.IsInf(number, 0) {
				return true
			}
		case float32:
			if math.IsNaN(float64(number)) || math.IsInf(float64(number), 0) {
				return true
			}
		}
		number, ok := independentNumberFromAny(value)
		if !ok || number.IsNegative() {
			return true
		}
	}
	return false
}

func buildPurchaseCostRows(contract string, usage map[string]any) ([]model.BillingCostBreakdown, bool) {
	cost := model.ParseChannelPurchaseCost(contract)
	if cost == nil {
		return nil, false
	}
	if inconsistent, ok := usage["usage_inconsistent"].(bool); (ok && inconsistent) || usageHasInvalidDimensionValues(usage) {
		if strings.TrimSpace(cost.Pricing.BillingExpr) == "" && cost.Pricing.Mode != model.ChannelPricingModeTieredExpr {
			return []model.BillingCostBreakdown{{
				Dimension: "usage", Source: cost.Source,
				Issue: "purchase_usage_inconsistent", Verified: false,
			}}, false
		}
		row := expressionPurchaseCostRow(cost, usage)
		row.Issue = "purchase_usage_inconsistent"
		row.Verified = false
		return []model.BillingCostBreakdown{row}, false
	}
	if strings.TrimSpace(cost.Pricing.BillingExpr) != "" || cost.Pricing.Mode == model.ChannelPricingModeTieredExpr {
		row := expressionPurchaseCostRow(cost, usage)
		return []model.BillingCostBreakdown{row}, cost.Verified && row.Issue == ""
	}
	inputTokens := usageQuantity(usage, "prompt_tokens", "input_tokens")
	prices := purchasePriceBookFor(cost.Pricing, inputTokens)

	cacheReadTotal := usageQuantity(usage, "cache_read_tokens", "cached_tokens")
	cacheWriteTotal := usageQuantity(usage, "cache_creation_tokens", "cache_write_tokens")
	cacheWrite5m := usageQuantity(usage, "cache_creation_5m_tokens")
	cacheWrite1h := usageQuantity(usage, "cache_creation_1h_tokens", "cc1h")
	cacheWrite12h := usageQuantity(usage, "cache_creation_12h_tokens", "cc12h")
	imageTokens := usageQuantity(usage, "image_tokens", "input_image_tokens")
	imageOutputTokens := usageQuantity(usage, "image_output_tokens")
	imageCache := usageQuantity(usage, "image_cache_tokens", "img_cr")
	audioInputTokens := usageQuantity(usage, "audio_input_tokens")
	audioOutputTokens := usageQuantity(usage, "audio_output_tokens")
	thinkingInputTokens := usageQuantity(usage, "thinking_input_tokens", "reasoning_input_tokens")
	thinkingOutputTokens := usageQuantity(usage, "thinking_output_tokens", "reasoning_tokens", "reasoning_output_tokens")
	semantic, _ := usage["usage_semantic"].(string)
	semantic = strings.ToLower(strings.TrimSpace(semantic))
	if semantic == "anthropic" && imageCache > 0 {
		return []model.BillingCostBreakdown{{
			Dimension: "image_cache_tokens", Source: cost.Source,
			Issue: "purchase_usage_inconsistent", Verified: false,
		}}, false
	}
	if semantic == "anthropic" {
		imageCache = 0
	}
	if semantic == "" && cacheReadTotal+cacheWriteTotal+cacheWrite5m+cacheWrite1h+cacheWrite12h+imageCache > 0 {
		return []model.BillingCostBreakdown{{
			Dimension: "usage_semantic", Source: cost.Source,
			Issue: "purchase_usage_semantic_missing", Verified: false,
		}}, false
	}
	// TTL-specific cache writes remain separate unpriced dimensions until a
	// purchase contract explicitly covers them. Do not discard otherwise valid
	// input/output cost rows because one TTL dimension is unsupported.
	if imageCache > cacheReadTotal || imageCache > imageTokens {
		return []model.BillingCostBreakdown{{
			Dimension: "image_cache_tokens", Source: cost.Source,
			Issue: "purchase_usage_inconsistent", Verified: false,
		}}, false
	}
	cacheRead := cacheReadTotal - imageCache
	imageTokens -= imageCache
	splitCacheWrite := cacheWrite5m + cacheWrite1h + cacheWrite12h
	if cacheWriteTotal == 0 && splitCacheWrite > 0 {
		// Some upstream usage payloads expose TTL splits but omit the aggregate
		// cache_creation_tokens field. Reconstruct only when the aggregate is
		// absent; a contradictory non-zero aggregate must fail closed.
		cacheWriteTotal = splitCacheWrite
	} else if cacheWriteTotal > 0 && splitCacheWrite > cacheWriteTotal {
		return []model.BillingCostBreakdown{{
			Dimension: "cache_creation", Source: cost.Source,
			Issue: "purchase_usage_inconsistent", Verified: false,
		}}, false
	}
	cacheWrite := cacheWriteTotal - cacheWrite5m - cacheWrite1h - cacheWrite12h
	if cacheWrite < 0 {
		cacheWrite = 0
	}
	// Anthropic prompt_tokens is text-only; other providers include cache
	// dimensions in prompt_tokens and require one aggregate subtraction.
	rawInput := inputTokens
	if semantic != "anthropic" {
		rawInput -= cacheRead + cacheWriteTotal
	}
	// These modality/reasoning dimensions are subsets of prompt/completion
	// totals when the provider reports aggregate token counts. They are priced
	// separately below, so remove them from the base dimensions exactly once.
	rawInput -= imageTokens + imageCache + audioInputTokens + thinkingInputTokens
	if rawInput < 0 {
		rawInput = 0
	}
	rawOutput := usageQuantity(usage, "completion_tokens", "output_tokens") -
		audioOutputTokens - thinkingOutputTokens - imageOutputTokens
	if rawOutput < 0 {
		rawOutput = 0
	}

	dimensions := []purchaseCostDimension{
		{"input", rawInput, purchaseUnitMillionTokens, prices.input},
		{"output", rawOutput, purchaseUnitMillionTokens, prices.output},
		{"cache_read", cacheRead, purchaseUnitMillionTokens, prices.cacheRead},
		{"cache_write", cacheWrite, purchaseUnitMillionTokens, prices.cacheWrite},
		// ChannelInternalPricing has no TTL-specific purchase fields yet. Keep
		// every TTL quantity out of ordinary cache-write/input pricing and emit
		// explicit purchase_missing rows rather than silently reusing a base rate.
		{"cache_write_5m", cacheWrite5m, purchaseUnitMillionTokens, nil},
		{"cache_write_1h", cacheWrite1h, purchaseUnitMillionTokens, nil},
		{"cache_write_12h", cacheWrite12h, purchaseUnitMillionTokens, nil},
		{"image_cache_tokens", imageCache, purchaseUnitMillionTokens, nil},
		{"audio_input", audioInputTokens, purchaseUnitMillionTokens, prices.audioInput},
		{"audio_output", audioOutputTokens, purchaseUnitMillionTokens, prices.audioOutput},
		{"thinking_input", thinkingInputTokens, purchaseUnitMillionTokens, prices.thinkingIn},
		{"thinking_output", thinkingOutputTokens, purchaseUnitMillionTokens, prices.thinkingOut},
		// No separate image-output purchase field exists yet; never fold output
		// image tokens into ordinary text output or silently omit their cost.
		{"image_output", imageOutputTokens, purchaseUnitMillionTokens, nil},
	}
	if images := usageQuantity(usage, "image_count"); images > 0 {
		dimensions = append(dimensions, purchaseCostDimension{"image", images, purchaseUnitImage, prices.perImage})
	}
	dimensions = append(dimensions, purchaseCostDimension{"image_tokens", imageTokens, purchaseUnitMillionTokens, prices.imageInput})
	if seconds := usageQuantity(usage, "seconds", "duration_seconds", "duration"); seconds > 0 {
		dimensions = append(dimensions, purchaseCostDimension{"duration", seconds, purchaseUnitSecond, prices.perSecond})
	}
	if minutes := usageQuantity(usage, "duration_minutes"); minutes > 0 {
		dimensions = append(dimensions, purchaseCostDimension{"duration_minutes", minutes, purchaseUnitMinute, prices.perMinute})
	}
	if cost.Pricing.Mode == model.ChannelPricingModePerCall {
		dimensions = append(dimensions, purchaseCostDimension{"call", 1, purchaseUnitCall, prices.perCall})
	}

	rows := make([]model.BillingCostBreakdown, 0, len(dimensions))
	verified := cost.Verified
	for _, dimension := range dimensions {
		if dimension.quantity <= 0 {
			continue
		}
		row := model.BillingCostBreakdown{
			Dimension: dimension.name,
			Tier:      prices.tier,
			Quantity:  dimension.quantity,
			Unit:      dimension.unit,
			Currency:  "USD",
			FXRate:    1,
			Source:    cost.Source,
			Verified:  cost.Verified,
		}
		switch {
		case dimension.price == nil || !dimension.price.Decimal().IsPositive():
			row.Issue = "purchase_missing"
			verified = false
		default:
			row.UnitPriceUSD = *dimension.price
			amount := financialDecimal(dimension.quantity).Mul(dimension.price.Decimal())
			if dimension.unit == purchaseUnitMillionTokens {
				amount = amount.Div(decimal.NewFromInt(1_000_000))
			}
			row.AmountUSD = model.MoneyFromDecimal(amount)
		}
		if !cost.Verified && row.Issue == "" {
			row.Issue = "purchase_unverified"
		}
		row.Verified = cost.Verified && row.Issue == ""
		rows = append(rows, row)
	}
	return rows, verified && len(rows) > 0
}

// recordRequestFinancials books the money side of one settled or refunded
// voucher: sale revenue, any refund, the per-dimension purchase cost and the
// derived profit state. All entries are idempotent by identity, so retries and
// duplicate callbacks cannot book twice.
func recordRequestFinancials(snapshot *model.BillingPriceSnapshot, usageJSON string, saleQuota, refundQuota int64) {
	if snapshot == nil || model.DB == nil {
		return
	}
	usage := map[string]any{}
	if strings.TrimSpace(usageJSON) != "" {
		if err := common.UnmarshalJsonStr(usageJSON, &usage); err != nil {
			common.SysError(common.LogText(
				"billing financials: invalid usage breakdown (request=%s task=%s): %s",
				snapshot.RequestId, snapshot.TaskId, err.Error()))
			usage = map[string]any{}
		}
	}
	// UsageSemantic is frozen alongside the breakdown, not guaranteed to be
	// duplicated inside its JSON map. Inject it before expression normalization
	// so purchase-cost replay uses the same Claude/OpenAI token convention.
	if semantic := strings.ToLower(strings.TrimSpace(snapshot.UsageSemantic)); semantic != "" {
		usage["usage_semantic"] = semantic
	}

	keyPrefix := snapshot.RequestId + "|" + snapshot.TaskId + "|" + snapshot.ModelName
	now := time.Now().Unix()
	quotaPerUnit := snapshot.QuotaPerUnit
	if quotaPerUnit <= 0 {
		quotaPerUnit = common.QuotaPerUnit
	}
	quotaToUSD := func(quota int64) model.Money {
		if quota <= 0 || quotaPerUnit <= 0 || math.IsNaN(quotaPerUnit) || math.IsInf(quotaPerUnit, 0) {
			return model.MoneyFromDecimal(decimal.Zero)
		}
		return model.MoneyFromDecimal(decimal.NewFromInt(quota).Div(financialDecimal(quotaPerUnit)))
	}
	baseEntry := func(entryType string) model.BillingFinancialLedger {
		return model.BillingFinancialLedger{
			EntryKey:  entryType + "|" + keyPrefix,
			EntryType: entryType,
			RequestId: snapshot.RequestId, TaskId: snapshot.TaskId,
			ModelName: snapshot.ModelName, ChannelId: snapshot.ChannelId, UserId: snapshot.UserId,
			Currency: "USD", FXRate: 1, Source: snapshot.PriceSource, CreatedAt: now,
		}
	}

	if saleQuota > 0 {
		entry := baseEntry(model.BillingLedgerEntrySale)
		entry.Quota = saleQuota
		entry.AmountUSD = quotaToUSD(saleQuota)
		entry.Status = model.BillingLedgerStatusRecorded
		if err := model.SaveBillingLedgerEntry(entry); err != nil {
			common.SysError(common.LogText("billing financials: sale entry failed (request=%s task=%s): %s", snapshot.RequestId, snapshot.TaskId, err.Error()))
		}
	}
	if refundQuota > 0 {
		entry := baseEntry(model.BillingLedgerEntryRefund)
		entry.Quota = refundQuota
		entry.AmountUSD = model.MoneyFromDecimal(quotaToUSD(refundQuota).Decimal().Neg())
		entry.Status = model.BillingLedgerStatusRecorded
		if err := model.SaveBillingLedgerEntry(entry); err != nil {
			common.SysError(common.LogText("billing financials: refund entry failed (request=%s task=%s): %s", snapshot.RequestId, snapshot.TaskId, err.Error()))
		}
	}

	rows, verified := buildPurchaseCostRows(snapshot.PurchaseContract, usage)
	if len(rows) == 0 && snapshot.PurchaseUSD != nil && !snapshot.PurchaseUSD.IsZero() {
		// 没有合同成本时只能按上游公布的主维度报价估算，且永远不算已验证。
		// A token quote is per million tokens while an image or video quote is per
		// unit, so each dimension keeps its own unit and the divisor follows from it.
		purchase := *snapshot.PurchaseUSD
		dimensions := []purchaseCostDimension{
			{"input", usageQuantity(usage, "prompt_tokens", "input_tokens"), purchaseUnitMillionTokens, &purchase},
			{"image", usageQuantity(usage, "image_count"), purchaseUnitImage, &purchase},
			{"duration", usageQuantity(usage, "seconds", "duration_seconds", "duration"), purchaseUnitSecond, &purchase},
		}
		for _, dimension := range dimensions {
			if dimension.quantity <= 0 {
				continue
			}
			amount := financialDecimal(dimension.quantity).Mul(purchase.Decimal())
			if dimension.unit == purchaseUnitMillionTokens {
				amount = amount.Div(decimal.NewFromInt(1_000_000))
			}
			rows = append(rows, model.BillingCostBreakdown{
				Dimension: dimension.name, Quantity: dimension.quantity, Unit: dimension.unit,
				UnitPriceUSD: purchase, AmountUSD: model.MoneyFromDecimal(amount),
				Currency: "USD", FXRate: 1, Source: snapshot.PurchaseSource,
				Verified: false, Issue: "purchase_unverified",
			})
		}
		verified = false
	}
	if len(rows) == 0 {
		return
	}
	for i := range rows {
		rows[i].RequestId = snapshot.RequestId
		rows[i].TaskId = snapshot.TaskId
		rows[i].ModelName = snapshot.ModelName
		rows[i].ChannelId = snapshot.ChannelId
	}
	if err := model.SaveBillingCostBreakdowns(rows); err != nil {
		common.SysError(common.LogText("billing financials: cost breakdown failed (request=%s task=%s): %s", snapshot.RequestId, snapshot.TaskId, err.Error()))
		return
	}
	totalCost := decimal.Zero
	for _, row := range rows {
		totalCost = totalCost.Add(row.AmountUSD.Decimal())
	}
	entry := baseEntry(model.BillingLedgerEntryPurchaseCost)
	entry.AmountUSD = model.MoneyFromDecimal(totalCost)
	entry.Status = model.BillingLedgerStatusPendingPurchase
	if verified {
		entry.Status = model.BillingLedgerStatusVerified
	}
	if err := model.SaveBillingLedgerEntry(entry); err != nil {
		common.SysError(common.LogText("billing financials: purchase cost entry failed (request=%s task=%s): %s", snapshot.RequestId, snapshot.TaskId, err.Error()))
	}
}

// expressionPurchaseCostRow prices one request with a tiered expression
// contract. The expression runs on the same usage facts the request was billed
// with, so add-ons such as per-image pricing stay consistent with the sale side.
func expressionPurchaseCostRow(cost *model.ChannelPurchaseCost, usage map[string]any) model.BillingCostBreakdown {
	row := model.BillingCostBreakdown{
		Dimension: "expression", Unit: "expression", Quantity: 1,
		Currency: "USD", FXRate: 1, Source: cost.Source, Verified: cost.Verified,
	}
	// 采购表达式必须可编译且与冻结合同中的原文一致。编译失败时绝不能
	// 把 0 金额当作已验证成本，也不能用销售价补齐采购成本。
	validation := billingexpr.ValidatePricingExpression(cost.Pricing.BillingExpr)
	if validation.Status != billingexpr.ExpressionExecutable {
		row.Issue = "purchase_expression_failed"
		row.Verified = false
		return row
	}
	used := validation.UsedVars
	if inconsistent, ok := usage["usage_inconsistent"].(bool); (ok && inconsistent) || usageHasInvalidDimensionValues(usage) {
		row.Issue = "purchase_usage_inconsistent"
		row.Verified = false
		return row
	}
	semantic, _ := usage["usage_semantic"].(string)
	semantic = strings.ToLower(strings.TrimSpace(semantic))
	cc5m := usageQuantity(usage, "cache_creation_5m_tokens")
	cc1h := usageQuantity(usage, "cache_creation_1h_tokens", "cc1h")
	cc12h := usageQuantity(usage, "cache_creation_12h_tokens", "cc12h")
	cacheRead := usageQuantity(usage, "cache_read_tokens", "cached_tokens")
	cacheWrite := usageQuantity(usage, "cache_creation_tokens", "cache_write_tokens")
	imageCache := usageQuantity(usage, "image_cache_tokens", "img_cr")
	if (cc5m > 0 || cc1h > 0 || cc12h > 0 || cacheRead > 0 || cacheWrite > 0 || imageCache > 0) && semantic == "" {
		row.Issue = "purchase_usage_semantic_missing"
		row.Verified = false
		return row
	}
	if semantic == "anthropic" && imageCache > 0 {
		row.Issue = "purchase_usage_inconsistent"
		row.Verified = false
		return row
	}
	if used["img_cr"] && semantic != "anthropic" &&
		(imageCache > cacheRead || imageCache > usageQuantity(usage, "image_tokens", "input_image_tokens")) {
		row.Issue = "purchase_usage_inconsistent"
		row.Verified = false
		return row
	}
	if ((cc5m > 0 || cc1h > 0) && semantic != "anthropic") || (cc12h > 0 && semantic == "anthropic") {
		row.Issue = "purchase_usage_semantic_mismatch"
		row.Verified = false
		return row
	}
	input := billingexpr.RequestInputForUsage(usage)
	if images := usageQuantity(usage, "image_count"); images > 0 {
		count := int(images)
		input.ImageCount = &count
	}
	raw, trace, err := billingexpr.RunExprWithRequest(validation.Raw, tokenParamsFromUsageFacts(usage, used), input)
	if err != nil {
		row.Issue = "purchase_expression_failed"
		row.Verified = false
		return row
	}
	// fixed() 在引擎内已把请求费用乘到百万倍口径，这里统一除回一次；
	// token 单价本来就是每百万 token，同样除一次。不得按 BillingUnit
	// 猜测单位而重复换算。
	row.AmountUSD = model.MoneyFromDecimal(financialDecimal(raw).Div(decimal.NewFromInt(1_000_000)))
	row.Tier = trace.MatchedTier
	if !cost.Verified {
		row.Issue = "purchase_unverified"
		row.Verified = false
	}
	return row
}

// tokenParamsFromUsageFacts mirrors BuildTieredTokenParams for stored usage
// maps: a priced sub-category is removed from the base text token count.
func tokenParamsFromUsageFacts(usage map[string]any, used map[string]bool) billingexpr.TokenParams {
	p := usageQuantity(usage, "prompt_tokens", "input_tokens")
	c := usageQuantity(usage, "completion_tokens", "output_tokens")
	cr := usageQuantity(usage, "cache_read_tokens", "cached_tokens")
	cc := usageQuantity(usage, "cache_creation_tokens", "cache_write_tokens")
	usageSemantic, _ := usage["usage_semantic"].(string)
	isClaude := strings.EqualFold(strings.TrimSpace(usageSemantic), "anthropic")
	cc1h := float64(0)
	cc12h := float64(0)
	if isClaude {
		total := int(cc)
		fiveMinute := int(usageQuantity(usage, "cache_creation_5m_tokens"))
		oneHour := int(usageQuantity(usage, "cache_creation_1h_tokens", "cc1h"))
		split5m, split1h := relayconvert.NormalizeCacheCreationSplit(total, fiveMinute, oneHour)
		cc = float64(split5m)
		cc1h = float64(split1h)
	}

	img := usageQuantity(usage, "image_tokens", "input_image_tokens")
	imgCR := float64(0)
	imgO := usageQuantity(usage, "image_output_tokens")
	ai := usageQuantity(usage, "audio_input_tokens")
	ao := usageQuantity(usage, "audio_output_tokens")
	rt := usageQuantity(usage, "thinking_output_tokens", "reasoning_tokens", "reasoning_output_tokens")

	if used["img_cr"] && !isClaude {
		imgCR = usageQuantity(usage, "image_cache_tokens", "img_cr")
		if imgCR < 0 {
			imgCR = 0
		}
		if imgCR > cr {
			imgCR = cr
		}
		if imgCR > img {
			imgCR = img
		}
		cr -= imgCR
		img -= imgCR
	}

	inputLen := p
	if isClaude {
		inputLen = p + cr + cc + cc1h
		if !used["cr"] {
			p += cr
		}
		if !used["cc1h"] {
			cc += cc1h * hosttypes.ClaudeCacheCreation1hMultiplier
			cc1h = 0
		}
		if !used["cc"] {
			p += cc
			cc = 0
		}
	} else {
		if used["cr"] {
			p -= cr
		}
		cc12h = usageQuantity(usage, "cache_creation_12h_tokens", "cc12h")
		cc -= cc12h
		if cc < 0 {
			cc = 0
		}
		ccTokens := cc
		if used["cc12h"] {
			p -= cc12h
		} else {
			ccTokens += cc12h
			cc += cc12h * hosttypes.OpenAICacheCreation12hMultiplier
			cc12h = 0
		}
		if used["cc"] {
			p -= ccTokens
		} else {
			p += cc - ccTokens
			cc = 0
		}
		if used["cc1h"] {
			p -= cc1h
		}
		if used["img"] {
			p -= img
		}
		if used["img_cr"] {
			p -= imgCR
		}
		if used["ai"] {
			p -= ai
		}
		if used["img_o"] {
			c -= imgO
		}
		if used["ao"] {
			c -= ao
		}
	}
	if p < 0 {
		p = 0
	}
	if c < 0 {
		c = 0
	}
	return billingexpr.TokenParams{
		P: p, C: c, Len: inputLen, CR: cr, CC: cc, CC1h: cc1h, CC12h: cc12h,
		Img: img, ImgCR: imgCR, ImgO: imgO, AI: ai, AO: ao, RT: rt,
	}
}
