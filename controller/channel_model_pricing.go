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
package controller

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
	"github.com/uter-ai/uter/service/authz"
)

type channelUpstreamQuoteTier struct {
	RangeName                             string       `json:"range_name"`
	TimeBand                              string       `json:"time_band,omitempty"`
	MinInputTokens                        int64        `json:"min_input_tokens,omitempty"`
	MaxInputTokens                        int64        `json:"max_input_tokens,omitempty"`
	Unit                                  string       `json:"unit"`
	InputPerMillionUSD                    *model.Money `json:"input_per_million_usd,omitempty"`
	OutputPerMillionUSD                   *model.Money `json:"output_per_million_usd,omitempty"`
	CachePerMillionUSD                    *model.Money `json:"cache_per_million_usd,omitempty"`
	CreateCachePerMillionUSD              *model.Money `json:"create_cache_per_million_usd,omitempty"`
	CreateCache1hPerMillionUSD            *model.Money `json:"create_cache_1h_per_million_usd,omitempty"`
	CreateCache12hPerMillionUSD           *model.Money `json:"create_cache_12h_per_million_usd,omitempty"`
	ImageInputPerMillionUSD               *model.Money `json:"image_input_per_million_usd,omitempty"`
	ImageOutputPerMillionUSD              *model.Money `json:"image_output_per_million_usd,omitempty"`
	ImageCachePerMillionUSD               *model.Money `json:"image_cache_per_million_usd,omitempty"`
	ThinkingInputPerMillionUSD            *model.Money `json:"thinking_input_per_million_usd,omitempty"`
	ThinkingOutputPerMillionUSD           *model.Money `json:"thinking_output_per_million_usd,omitempty"`
	ThinkingCachePerMillionUSD            *model.Money `json:"thinking_cache_per_million_usd,omitempty"`
	ThinkingCreateCachePerMillionUSD      *model.Money `json:"thinking_create_cache_per_million_usd,omitempty"`
	ThinkingImageInputPerMillionUSD       *model.Money `json:"thinking_image_input_per_million_usd,omitempty"`
	MultiInputOutputPerMillionUSD         *model.Money `json:"multi_input_output_per_million_usd,omitempty"`
	ThinkingMultiInputOutputPerMillionUSD *model.Money `json:"thinking_multi_input_output_per_million_usd,omitempty"`
	AudioInputPerMillionUSD               *model.Money `json:"audio_input_per_million_usd,omitempty"`
	AudioOutputPerMillionUSD              *model.Money `json:"audio_output_per_million_usd,omitempty"`
	// PerUnitUSD is the amount for the tier's own unit (call, second, minute,
	// image). It is the canonical value; PerCallUSD stays populated only for
	// older clients that read every per-unit price from that field.
	PerUnitUSD    *model.Money                       `json:"per_unit_usd,omitempty"`
	PerCallUSD    *model.Money                       `json:"per_call_usd,omitempty"`
	RawComponents []model.ChannelPricingRawComponent `json:"raw_components,omitempty"`
}

type channelUpstreamQuoteView struct {
	PriceBasis                            string                     `json:"price_basis"`
	Currency                              string                     `json:"currency"`
	Unit                                  string                     `json:"unit"`
	InputPerMillionUSD                    *model.Money               `json:"input_per_million_usd,omitempty"`
	OutputPerMillionUSD                   *model.Money               `json:"output_per_million_usd,omitempty"`
	CachePerMillionUSD                    *model.Money               `json:"cache_per_million_usd,omitempty"`
	CreateCachePerMillionUSD              *model.Money               `json:"create_cache_per_million_usd,omitempty"`
	CreateCache1hPerMillionUSD            *model.Money               `json:"create_cache_1h_per_million_usd,omitempty"`
	CreateCache12hPerMillionUSD           *model.Money               `json:"create_cache_12h_per_million_usd,omitempty"`
	ImageInputPerMillionUSD               *model.Money               `json:"image_input_per_million_usd,omitempty"`
	ImageOutputPerMillionUSD              *model.Money               `json:"image_output_per_million_usd,omitempty"`
	ImageCachePerMillionUSD               *model.Money               `json:"image_cache_per_million_usd,omitempty"`
	ThinkingInputPerMillionUSD            *model.Money               `json:"thinking_input_per_million_usd,omitempty"`
	ThinkingOutputPerMillionUSD           *model.Money               `json:"thinking_output_per_million_usd,omitempty"`
	ThinkingCachePerMillionUSD            *model.Money               `json:"thinking_cache_per_million_usd,omitempty"`
	ThinkingCreateCachePerMillionUSD      *model.Money               `json:"thinking_create_cache_per_million_usd,omitempty"`
	ThinkingImageInputPerMillionUSD       *model.Money               `json:"thinking_image_input_per_million_usd,omitempty"`
	MultiInputOutputPerMillionUSD         *model.Money               `json:"multi_input_output_per_million_usd,omitempty"`
	ThinkingMultiInputOutputPerMillionUSD *model.Money               `json:"thinking_multi_input_output_per_million_usd,omitempty"`
	AudioInputPerMillionUSD               *model.Money               `json:"audio_input_per_million_usd,omitempty"`
	AudioOutputPerMillionUSD              *model.Money               `json:"audio_output_per_million_usd,omitempty"`
	PerUnitUSD                            *model.Money               `json:"per_unit_usd,omitempty"`
	PerCallUSD                            *model.Money               `json:"per_call_usd,omitempty"`
	Source                                string                     `json:"source"`
	DiscountGroup                         string                     `json:"discount_group,omitempty"`
	DiscountRatio                         *float64                   `json:"discount_ratio,omitempty"`
	Tiers                                 []channelUpstreamQuoteTier `json:"tiers,omitempty"`
}

type channelModelPricingView struct {
	ChannelID      int    `json:"channel_id"`
	ModelName      string `json:"model_name"`
	Provider       string `json:"provider"`
	ModelProvider  string `json:"model_provider,omitempty"`
	Region         string `json:"region"`
	DeploymentID   string `json:"deployment_id"`
	ConditionKey   string `json:"condition_key,omitempty"`
	UpstreamGroup  string `json:"upstream_group,omitempty"`
	Currency       string `json:"currency"`
	PricingSource  string `json:"pricing_source"`
	PricingStatus  string `json:"pricing_status"`
	PricingVersion string `json:"pricing_version"`
	PriceShape     string `json:"price_shape,omitempty"`
	PriceSupported bool   `json:"price_supported"`
	FetchedAt      int64  `json:"fetched_at"`
	UpdatedAt      int64  `json:"updated_at"`
	// Stale marks an upstream price older than the official sync cadence, so
	// an operator does not treat yesterday's quote as current.
	Stale            bool                          `json:"stale"`
	FetchedAgeHours  int64                         `json:"fetched_age_hours"`
	LifecycleStatus  string                        `json:"lifecycle_status,omitempty"`
	LifecycleReason  string                        `json:"lifecycle_reason,omitempty"`
	LastSeenAt       int64                         `json:"last_seen_at,omitempty"`
	MissingSyncCount int                           `json:"missing_sync_count,omitempty"`
	Official         *model.ChannelOfficialPricing `json:"official,omitempty"`
	UpstreamQuote    *channelUpstreamQuoteView     `json:"upstream_quote,omitempty"`
	Internal         *model.ChannelInternalPricing `json:"internal,omitempty"`
	Purchase         *model.ChannelPurchaseCost    `json:"purchase,omitempty"`
	// PriceAnomalies contains only confirmed absences, never a failed lookup.
	PriceAnomalies []string `json:"price_anomalies,omitempty"`
	// VerificationState 是统一价格验证状态机对 official.verification_status 的
	// 归一化结果，供 UI 明确区分 VERIFIED / STALE / NEEDS_REVIEW / UNVERIFIED。
	// 纯增量标注，不参与 price_supported / 计费判定。
	VerificationState string `json:"verification_state,omitempty"`

	// PurchaseTruth 是第 11 章采购成本真实性的展示投影。它只表达状态、证据与
	// 使用限制，不副本化成本金额、也不参与计费；金额仍以 Purchase 字段为准。
	PurchaseTruth *purchaseCostTruthView `json:"purchase_truth,omitempty"`
	// SelfCheckState 是后端只读自洽核验的结果：CORRECT / INCORRECT /
	// NOT_APPLICABLE。价格预览列表和复核列表共用同一字段，禁止前端各自判定。
	SelfCheckState    string   `json:"self_check_state,omitempty"`
	SelfCheckReasons  []string `json:"self_check_reasons,omitempty"`
	SelfCheckWarnings []string `json:"self_check_warnings,omitempty"`
}

// purchaseCostTruthView 是采购成本真实性在管理端的展示契约（§11.7）。
// 状态使用醒目文字标识（status_label），不只依赖颜色。
type purchaseCostTruthView struct {
	Status            string `json:"status"`
	StatusLabel       string `json:"status_label"`
	EligibleForProfit bool   `json:"eligible_for_profit"`
	CanAutoUpdate     bool   `json:"can_auto_update"`
	LegacyUnverified  bool   `json:"legacy_unverified"`
	EvidenceID        string `json:"evidence_id,omitempty"`
	EvidenceHash      string `json:"evidence_hash,omitempty"`
	SourceReference   string `json:"source_reference,omitempty"`
	VerifiedAt        int64  `json:"verified_at,omitempty"`
	EffectiveFrom     int64  `json:"effective_from,omitempty"`
	EffectiveUntil    int64  `json:"effective_until,omitempty"`
	Reason            string `json:"reason,omitempty"`
}

// buildPurchaseCostTruthView 由存储成本构造真实性展示。空成本返回 nil；
// legacy Verified 记录标记 LEGACY_UNVERIFIED 提醒待核验，不伪造证据。
func buildPurchaseCostTruthView(cost *model.ChannelPurchaseCost, modelKey string, now int64) *purchaseCostTruthView {
	if cost == nil {
		return nil
	}
	status := cost.TruthStatus()
	result := model.EvaluatePurchaseCostResult(cost.EligibilityRecord(modelKey), now)
	view := &purchaseCostTruthView{
		Status:            string(status),
		StatusLabel:       purchaseCostStatusLabel(status, cost.IsLegacyUnverified()),
		EligibleForProfit: result.Available,
		CanAutoUpdate:     cost.IsLegacyUnverified() || result.Available,
		LegacyUnverified:  cost.IsLegacyUnverified(),
		EvidenceID:        cost.EvidenceID,
		EvidenceHash:      cost.EvidenceHash,
		SourceReference:   cost.SourceReference,
		VerifiedAt:        cost.VerifiedAt,
		EffectiveFrom:     cost.EffectiveFrom,
		EffectiveUntil:    cost.EffectiveUntil,
	}
	if !result.Available {
		view.Reason = result.Reason
	}
	return view
}

func purchaseCostStatusLabel(status model.PurchaseCostStatus, legacy bool) string {
	if legacy {
		return "待核验（历史成本，缺证据契约）"
	}
	switch status {
	case model.PurchaseCostUpstreamConfirmed:
		return "上游确认"
	case model.PurchaseCostManualConfirmed:
		return "人工确认"
	case model.PurchaseCostCalculatedEstimate:
		return "估算值（计算，禁止参与利润）"
	case model.PurchaseCostInferredEstimate:
		return "估算值（推断，禁止参与利润）"
	default:
		return "未知（禁止参与利润）"
	}
}

const (
	priceAnomalyOfficialUnavailable = "OFFICIAL_PRICE_UNAVAILABLE"
	priceAnomalyChannelUnavailable  = "CHANNEL_PRICE_UNAVAILABLE"
)

// channelPricingStaleAfter is a conservative fallback for preview views
// that do not have a persisted channel schedule. Saved channel views derive
// their stale threshold from twice the configured official-price cadence.
const channelPricingStaleAfter = 48 * time.Hour

// classifyOfficialPricingShape tells the UI whether the official price can be
// executed by the current billing engine. Multi-tier shapes have no single
// executable price and must stay visibly unsupported. Per-second prices are
// executable through quota_type=2 (per_second_usd), the same billing mode the
// display contract already uses for per-second models, so they are supported
// whenever the tier carries a per-unit amount.

// floatMoneyPtr converts a float64 price from an upstream record into the
// exact Money pointer carried by the pricing JSON view. Nil stays nil.
func floatMoneyPtr(value *float64) *model.Money {
	if value == nil {
		return nil
	}
	m := model.MoneyFromFloat(*value)
	return &m
}

func classifyOfficialPricingShape(official *model.ChannelOfficialPricing) (string, bool) {
	if official == nil {
		return "", false
	}
	tiers := official.Tiers
	if len(tiers) == 0 {
		return "", false
	}
	if len(tiers) > 1 {
		return "multi_tier", false
	}
	tier := tiers[0]
	switch tier.Unit {
	case "per_1m_token":
		return "per_1m_token", tier.InputPerMillionUSD != nil
	case "per_call":
		return "per_call", tier.PerUnitUSD != nil
	case "per_second":
		// quota_type=2 bills a stored per_second_usd directly; no flattening
		// into a token or per-call ratio is involved.
		return "per_second", tier.PerUnitUSD != nil
	case "per_image":
		// A per-image price is a fixed amount per request, which the per-call
		// billing mode can execute without flattening a duration-dependent price.
		return "per_image", tier.PerUnitUSD != nil
	default:
		if tier.InputPerMillionUSD != nil {
			return "per_1m_token", true
		}
		if tier.PerUnitUSD != nil {
			return "per_call", true
		}
		return tier.Unit, false
	}
}

// channelPricingAnomalies labels only absences that the upstream price sync
// positively confirmed. A missing row, an unparseable payload, a failed fetch,
// or a conversion/derivation error is deliberately left unlabelled so the UI
// never tells the operator "the channel has no price" when the real problem is
// that our own lookup failed.
func channelPricingAnomalies(row model.ChannelModelPricing, official *model.ChannelOfficialPricing) []string {
	if official == nil || official.FetchedAt <= 0 || row.FetchedAt <= 0 {
		return nil
	}
	if strings.TrimSpace(official.Source) == "" {
		return nil
	}
	reasons := make(map[string]bool, len(official.ReviewReasons))
	for _, reason := range official.ReviewReasons {
		reasons[strings.TrimSpace(reason)] = true
	}
	// 与定价卡片共用同一个显示契约判定：快照里已有可展示官方价时，
	// review_reasons 里的历史「无官方价」不得再把模型标注成缺官方价。
	officialAbsent := !model.ChannelPricingOfficialDisplayAvailable(row.NormalizedPricing) &&
		(reasons["catalog lists no price"] ||
			reasons["ABSENT_ABSOLUTE_PRICE"] || reasons["NO_USABLE_RATIO"])
	channelSource := strings.ToLower(strings.TrimSpace(row.PricingSource))
	channelAbsent := reasons["NO_UPSTREAM_DISCOUNT"] || reasons["NO_USABLE_RATIO"] ||
		(reasons["catalog lists no price"] && channelSource == "bailian-channel")
	anomalies := make([]string, 0, 2)
	if officialAbsent {
		anomalies = append(anomalies, priceAnomalyOfficialUnavailable)
	}
	if channelAbsent {
		anomalies = append(anomalies, priceAnomalyChannelUnavailable)
	}
	if len(anomalies) == 0 {
		return nil
	}
	return anomalies
}

func channelModelPricingToView(row model.ChannelModelPricing) channelModelPricingView {
	return channelModelPricingToViewWithStaleAfter(row, channelPricingStaleAfter)
}

func channelModelPricingToViewWithStaleAfter(row model.ChannelModelPricing, staleAfter time.Duration) channelModelPricingView {
	view := channelModelPricingView{
		ChannelID:        row.ChannelId,
		ModelName:        row.ModelName,
		Provider:         row.Provider,
		ModelProvider:    row.ModelProvider,
		Region:           row.Region,
		DeploymentID:     row.DeploymentId,
		ConditionKey:     strings.TrimSpace(row.ConditionKey),
		Currency:         row.Currency,
		PricingSource:    row.PricingSource,
		PricingStatus:    row.PricingStatus,
		PricingVersion:   row.PricingVersion,
		FetchedAt:        row.FetchedAt,
		UpdatedAt:        row.UpdatedAt,
		LifecycleStatus:  row.LifecycleStatus,
		LifecycleReason:  row.LifecycleReason,
		LastSeenAt:       row.LastSeenAt,
		MissingSyncCount: row.MissingSyncCount,
	}
	if group, ok := model.UpstreamGroupFromConditionKey(row.ConditionKey); ok {
		view.UpstreamGroup = group
	}
	freshnessAt := row.FetchedAt
	if strings.TrimSpace(row.NormalizedPricing) != "" {
		var official model.ChannelOfficialPricing
		if err := common.UnmarshalJsonStr(row.NormalizedPricing, &official); err == nil {
			// The row timestamp can be refreshed by a channel-quote sync while
			// the official page snapshot remains old. Aggregate freshness must use
			// the oldest known source timestamp so one fast leg cannot mask a stale
			// independent leg.
			if official.FetchedAt > 0 && (freshnessAt <= 0 || official.FetchedAt < freshnessAt) {
				freshnessAt = official.FetchedAt
			}
			view.Official = &official
			view.PriceShape, view.PriceSupported = classifyOfficialPricingShape(&official)
			view.PriceAnomalies = channelPricingAnomalies(row, &official)
			// §9.1：统一四状态机解析价格在展示层落地。legacy/空状态归一化为
			// UNVERIFIED，绝不因缺字段被当成 VERIFIED（H1 fail-closed）。
			// CanPublish 决定该状态能否作为已验证价格对外呈现。
			verification := model.ParsePriceVerificationStatus(official.VerificationStatus)
			view.VerificationState = string(verification)
			if verification.CanPublish() && model.ClassifyPriceKind(official.PriceKind).DerivedFromOfficial {
				// 派生价即使带 VERIFIED 标签也不得作为官方价发布（H1）。
				view.VerificationState = string(model.PriceVerificationNeedsReview)
			}
		}
	}
	if freshnessAt > 0 {
		age := time.Since(time.Unix(freshnessAt, 0))
		view.FetchedAgeHours = int64(age / time.Hour)
		view.Stale = age > staleAfter
	}
	view.UpstreamQuote = channelUpstreamQuote(row, view.Official)
	if strings.TrimSpace(row.InternalPricing) != "" {
		var internal model.ChannelInternalPricing
		if err := common.UnmarshalJsonStr(row.InternalPricing, &internal); err == nil {
			view.Internal = &internal
		}
	}
	view.Purchase = model.ParseChannelPurchaseCost(row.PurchasePricing)
	view.PurchaseTruth = buildPurchaseCostTruthView(view.Purchase, row.ModelName, time.Now().Unix())
	selfCheck := service.VerifyChannelPricingRecordSelfConsistency(model.ChannelOfficialPricingRecord{
		ChannelId:         row.ChannelId,
		Provider:          row.Provider,
		ModelName:         row.ModelName,
		ConditionKey:      row.ConditionKey,
		NormalizedPricing: row.NormalizedPricing,
		InternalPricing:   row.InternalPricing,
	}, time.Now().UTC())
	view.SelfCheckState = selfCheck.Status
	view.SelfCheckReasons = selfCheck.Reasons
	view.SelfCheckWarnings = selfCheck.Warnings
	return view
}

// channelUpstreamQuote 只返回真实上游渠道报价或明确标记的渠道推导报价。
// 官方参考价（official.Tiers）不属于 upstream_quote，绝不允许从它回退。
func channelUpstreamQuote(row model.ChannelModelPricing, official *model.ChannelOfficialPricing) *channelUpstreamQuoteView {
	if official != nil {
		if len(official.ChannelPriceTiers) > 0 {
			// 顶层代表值必须是当前生效档，不能固定取 tiers[0]。时间门控
			// 表达式（gemini-4-carbon / gemini-4-argon）的首档是 10-11 月
			// discount 促销档，而同行的 ChannelPrice 才是权威的当前档价；
			// 用促销首档当④渠道售价会与②渠道原价（peak 默认档）档位错配，
			// 折扣比例被算成 3折而非 6折。Tiers 数组仍完整保留全部档位，
			// 只替换顶层展示/比价代表值。缺 ChannelPrice 时维持旧回退。
			topTier := official.ChannelPriceTiers[0]
			if official.ChannelPrice != nil {
				topTier = *official.ChannelPrice
			}
			quote := quoteFromTier(topTier, "CHANNEL_CATALOG", official.Source, nil)
			quote.Tiers = make([]channelUpstreamQuoteTier, 0, len(official.ChannelPriceTiers))
			for _, tier := range official.ChannelPriceTiers {
				quote.Tiers = append(quote.Tiers, quoteTierFromTier(tier))
			}
			return quote
		}

		if official.ChannelPrice != nil {
			// 渠道价可能来自 Uter-API 目录、Uter Route 折扣或普通供应商，
			// 展示来源必须跟随该价格行自身，不能硬编码成 Uter Route。
			source := strings.TrimSpace(official.Source)
			if source == "" {
				source = "upstream-channel-quote"
			}
			quote := &channelUpstreamQuoteView{
				PriceBasis:    "CHANNEL_DISCOUNT",
				Currency:      official.Currency,
				Unit:          official.ChannelPrice.Unit,
				Source:        source,
				DiscountGroup: official.DiscountGroup,
				DiscountRatio: official.DiscountRatio,
			}
			tier := *official.ChannelPrice
			switch tier.Unit {
			case "per_call", "per_second", "per_image", "per_minute":
				quote.PerUnitUSD = tier.PerUnitUSD
				quote.PerCallUSD = tier.PerUnitUSD
			default:
				quote.InputPerMillionUSD = tier.InputPerMillionUSD
				quote.OutputPerMillionUSD = tier.OutputPerMillionUSD
				quote.CachePerMillionUSD = tier.CachePerMillionUSD
				quote.CreateCachePerMillionUSD = tier.CreateCachePerMillionUSD
				quote.CreateCache1hPerMillionUSD = tier.CreateCache1hPerMillionUSD
				quote.CreateCache12hPerMillionUSD = tier.CreateCache12hPerMillionUSD
				quote.ImageInputPerMillionUSD = tier.ImageInputPerMillionUSD
				quote.ImageOutputPerMillionUSD = tier.ImageOutputPerMillionUSD
				quote.ImageCachePerMillionUSD = tier.ImageCachePerMillionUSD
				quote.ThinkingInputPerMillionUSD = tier.ThinkingInputPerMillionUSD
				quote.ThinkingOutputPerMillionUSD = tier.ThinkingOutputPerMillionUSD
				quote.ThinkingCachePerMillionUSD = tier.ThinkingCachePerMillionUSD
				quote.ThinkingCreateCachePerMillionUSD = tier.ThinkingCreateCachePerMillionUSD
				quote.ThinkingImageInputPerMillionUSD = tier.ThinkingImageInputPerMillionUSD
				quote.MultiInputOutputPerMillionUSD = tier.MultiInputOutputPerMillionUSD
				quote.ThinkingMultiInputOutputPerMillionUSD = tier.ThinkingMultiInputOutputPerMillionUSD
				quote.AudioInputPerMillionUSD = tier.AudioInputPerMillionUSD
				quote.AudioOutputPerMillionUSD = tier.AudioOutputPerMillionUSD
			}
			quote.Tiers = []channelUpstreamQuoteTier{quoteTierFromTier(tier)}
			return quote
		}
	}

	// Uter Route 的 model_ratio / billing expression 推导报价，
	// 允许展示为渠道侧推导报价，但必须保留 DERIVED_FROM_RATIOS 身份。
	// 它不是厂商官方绝对价，也不是已验证采购成本。
	if (official == nil || len(official.Tiers) == 0) &&
		row.Provider == "uterroute" && strings.TrimSpace(row.OfficialPricing) != "" {
		var record service.UpstreamModelRecord
		if err := common.UnmarshalJsonStr(row.OfficialPricing, &record); err == nil {
			quote := &channelUpstreamQuoteView{
				PriceBasis: "DERIVED_FROM_RATIOS", Currency: "USD",
				Source: "uterroute-official",
			}
			if record.QuotaType == 1 && record.ModelPrice != nil && *record.ModelPrice > 0 {
				quote.Unit = "per_call"
				quote.PerUnitUSD = floatMoneyPtr(record.ModelPrice)
				quote.PerCallUSD = floatMoneyPtr(record.ModelPrice)
				quote.Tiers = []channelUpstreamQuoteTier{{
					Unit: "per_call", PerUnitUSD: floatMoneyPtr(record.ModelPrice), PerCallUSD: floatMoneyPtr(record.ModelPrice),
				}}
				return quote
			}
			if record.ModelRatio != nil && *record.ModelRatio > 0 {
				input := *record.ModelRatio * 2
				quote.Unit = "per_1m_token"
				quote.InputPerMillionUSD = floatMoneyPtr(&input)
				if record.CompletionRatio != nil && *record.CompletionRatio > 0 {
					output := input * *record.CompletionRatio
					quote.OutputPerMillionUSD = floatMoneyPtr(&output)
				}
				if record.CacheRatio != nil && *record.CacheRatio > 0 {
					cache := input * *record.CacheRatio
					quote.CachePerMillionUSD = floatMoneyPtr(&cache)
				}
				quote.Tiers = []channelUpstreamQuoteTier{quoteTierFromTier(model.ChannelPricingTier{
					Unit: "per_1m_token", InputPerMillionUSD: quote.InputPerMillionUSD,
					OutputPerMillionUSD: quote.OutputPerMillionUSD, CachePerMillionUSD: quote.CachePerMillionUSD,
				})}
				return quote
			}
		}
	}

	// 核心隔离规则：没有真实渠道报价时返回 nil。
	// 绝不能把 official.Tiers[0] 包装成 upstream_quote。
	return nil
}

func quoteTierFromTier(tier model.ChannelPricingTier) channelUpstreamQuoteTier {
	item := channelUpstreamQuoteTier{
		RangeName: tier.RangeName, TimeBand: tier.TimeBand,
		MinInputTokens: tier.MinInputTokens, MaxInputTokens: tier.MaxInputTokens,
		Unit: tier.Unit, RawComponents: tier.RawComponents,
	}
	switch tier.Unit {
	case "per_call", "per_second", "per_image", "per_minute":
		item.PerUnitUSD = tier.PerUnitUSD
		item.PerCallUSD = tier.PerUnitUSD
	default:
		item.InputPerMillionUSD = tier.InputPerMillionUSD
		item.OutputPerMillionUSD = tier.OutputPerMillionUSD
		item.CachePerMillionUSD = tier.CachePerMillionUSD
		item.CreateCachePerMillionUSD = tier.CreateCachePerMillionUSD
		item.CreateCache1hPerMillionUSD = tier.CreateCache1hPerMillionUSD
		item.CreateCache12hPerMillionUSD = tier.CreateCache12hPerMillionUSD
		item.ImageInputPerMillionUSD = tier.ImageInputPerMillionUSD
		item.ImageOutputPerMillionUSD = tier.ImageOutputPerMillionUSD
		item.ImageCachePerMillionUSD = tier.ImageCachePerMillionUSD
		item.ThinkingInputPerMillionUSD = tier.ThinkingInputPerMillionUSD
		item.ThinkingOutputPerMillionUSD = tier.ThinkingOutputPerMillionUSD
		item.ThinkingCachePerMillionUSD = tier.ThinkingCachePerMillionUSD
		item.ThinkingCreateCachePerMillionUSD = tier.ThinkingCreateCachePerMillionUSD
		item.ThinkingImageInputPerMillionUSD = tier.ThinkingImageInputPerMillionUSD
		item.MultiInputOutputPerMillionUSD = tier.MultiInputOutputPerMillionUSD
		item.ThinkingMultiInputOutputPerMillionUSD = tier.ThinkingMultiInputOutputPerMillionUSD
		item.AudioInputPerMillionUSD = tier.AudioInputPerMillionUSD
		item.AudioOutputPerMillionUSD = tier.AudioOutputPerMillionUSD
	}
	return item
}

func quoteFromTier(tier model.ChannelPricingTier, basis, source string, discount *float64) *channelUpstreamQuoteView {
	quote := &channelUpstreamQuoteView{
		PriceBasis: basis, Currency: "USD",
		Unit: tier.Unit, Source: source, DiscountRatio: discount,
		Tiers: []channelUpstreamQuoteTier{quoteTierFromTier(tier)},
	}
	switch tier.Unit {
	case "per_call", "per_second", "per_image", "per_minute":
		quote.PerUnitUSD = tier.PerUnitUSD
		quote.PerCallUSD = tier.PerUnitUSD
	default:
		quote.InputPerMillionUSD = tier.InputPerMillionUSD
		quote.OutputPerMillionUSD = tier.OutputPerMillionUSD
		quote.CachePerMillionUSD = tier.CachePerMillionUSD
		quote.CreateCachePerMillionUSD = tier.CreateCachePerMillionUSD
		quote.CreateCache1hPerMillionUSD = tier.CreateCache1hPerMillionUSD
		quote.CreateCache12hPerMillionUSD = tier.CreateCache12hPerMillionUSD
		quote.ImageInputPerMillionUSD = tier.ImageInputPerMillionUSD
		quote.ImageOutputPerMillionUSD = tier.ImageOutputPerMillionUSD
		quote.ImageCachePerMillionUSD = tier.ImageCachePerMillionUSD
		quote.ThinkingInputPerMillionUSD = tier.ThinkingInputPerMillionUSD
		quote.ThinkingOutputPerMillionUSD = tier.ThinkingOutputPerMillionUSD
		quote.ThinkingCachePerMillionUSD = tier.ThinkingCachePerMillionUSD
		quote.ThinkingCreateCachePerMillionUSD = tier.ThinkingCreateCachePerMillionUSD
		quote.ThinkingImageInputPerMillionUSD = tier.ThinkingImageInputPerMillionUSD
		quote.MultiInputOutputPerMillionUSD = tier.MultiInputOutputPerMillionUSD
		quote.ThinkingMultiInputOutputPerMillionUSD = tier.ThinkingMultiInputOutputPerMillionUSD
		quote.AudioInputPerMillionUSD = tier.AudioInputPerMillionUSD
		quote.AudioOutputPerMillionUSD = tier.AudioOutputPerMillionUSD
	}
	return quote
}

// GetChannelModelPricing lists one channel's isolated price records.
type channelPricingImportRow struct {
	ModelName     string                       `json:"model_name"`
	Provider      string                       `json:"provider"`
	Region        string                       `json:"region"`
	DeploymentID  string                       `json:"deployment_id"`
	ConditionKey  string                       `json:"condition_key,omitempty"`
	UpstreamGroup string                       `json:"upstream_group,omitempty"`
	Pricing       model.ChannelInternalPricing `json:"pricing"`
}

// channelPricingRequestConditionKey keeps one identity contract for manual
// edit/import requests. An explicit upstream group wins so the UI can send the
// human-readable group; a raw condition key remains accepted for round-trips.
func channelPricingRequestConditionKey(conditionKey, upstreamGroup string) string {
	if group := strings.TrimSpace(upstreamGroup); group != "" {
		return model.UpstreamGroupConditionKey(group)
	}
	return strings.TrimSpace(conditionKey)
}

type channelPricingImportSkipped struct {
	ModelName string `json:"model_name"`
	Reason    string `json:"reason"`
}

// ImportChannelModelPricing imports operator-provided sale prices. The dry-run
// mode validates every row without writing so a CSV/JSON import can be checked
// before it changes billing.
// POST /api/channel/:id/model_pricing/import
func ImportChannelModelPricing(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var req struct {
		DryRun bool                      `json:"dry_run"`
		Rows   []channelPricingImportRow `json:"rows"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	imported := make([]string, 0, len(req.Rows))
	skipped := make([]channelPricingImportSkipped, 0)
	for _, row := range req.Rows {
		name := strings.TrimSpace(row.ModelName)
		if name == "" {
			skipped = append(skipped, channelPricingImportSkipped{Reason: "model name is required"})
			continue
		}
		row.Pricing.UpdatedAt = time.Now().Unix()
		if _, err := model.NormalizeChannelInternalPricing(&row.Pricing); err != nil {
			skipped = append(skipped, channelPricingImportSkipped{ModelName: name, Reason: err.Error()})
			continue
		}
		if req.DryRun {
			imported = append(imported, name)
			continue
		}
		identity := model.ChannelPricingIdentity{
			ChannelId: channelID, Provider: row.Provider, Region: row.Region,
			DeploymentId: row.DeploymentID, ModelName: name,
			Dimensions: model.ChannelPricingDimensions{
				ConditionKey: channelPricingRequestConditionKey(row.ConditionKey, row.UpstreamGroup),
			},
		}
		var oldPricing *model.ChannelInternalPricing
		if previous, err := model.GetChannelModelPricingFor(identity); err == nil && strings.TrimSpace(previous.InternalPricing) != "" {
			var parsed model.ChannelInternalPricing
			if err := common.UnmarshalJsonStr(previous.InternalPricing, &parsed); err == nil {
				oldPricing = &parsed
			}
		}
		if err := service.SetChannelPricingWithHistory(identity, row.Pricing, "import", "", oldPricing); err != nil {
			skipped = append(skipped, channelPricingImportSkipped{ModelName: name, Reason: err.Error()})
			continue
		}
		imported = append(imported, name)
	}
	common.ApiSuccess(c, gin.H{
		"channel_id": channelID,
		"dry_run":    req.DryRun,
		"imported":   imported,
		"skipped":    skipped,
	})
}

func GetChannelModelPricing(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	schedule, _ := service.ResolveChannelPricingSchedule(channelID)
	_, officialInterval, _ := schedule.EffectiveIntervals()
	staleAfter := time.Duration(officialInterval*2) * time.Minute
	if staleAfter <= 0 {
		staleAfter = channelPricingStaleAfter
	}
	views := make([]channelModelPricingView, 0, len(rows))
	for _, row := range rows {
		views = append(views, channelModelPricingToViewWithStaleAfter(row, staleAfter))
	}
	// Display-only enrichment: fill the official-price column from the
	// cross-validated reference chain and expose the Bailian help-center catalog
	// price as the channel quote (Bailian is both official seller and channel).
	// Neither path touches billing or the needs_review gate.
	pricingSource := normalizePricingSource(common.OptionMap["PricingSource"])
	enrichChannelPricingOfficial(views, resolveOfficialPrices(pricingSource))
	enrichBailianCatalogChannelQuote(views)
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "items": views})
}

// SetChannelModelPricing saves the operator's internal sale price for one
// channel model. Official data is never modified by this endpoint.
func SetChannelModelPricing(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var req struct {
		ModelName     string                       `json:"model_name"`
		Provider      string                       `json:"provider"`
		Region        string                       `json:"region"`
		DeploymentID  string                       `json:"deployment_id"`
		ConditionKey  string                       `json:"condition_key,omitempty"`
		UpstreamGroup string                       `json:"upstream_group,omitempty"`
		Pricing       model.ChannelInternalPricing `json:"pricing"`
		// Purchase replaces the stored contract cost when present. It is kept
		// apart from the sale price and never derived from the public quote.
		Purchase *model.ChannelPurchaseCost `json:"purchase,omitempty"`
		// ClearPurchase removes a stored contract cost when the operator
		// explicitly deletes it.
		ClearPurchase bool `json:"purchase_clear,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	identity := model.ChannelPricingIdentity{
		ChannelId: channelID, Provider: req.Provider, Region: req.Region,
		DeploymentId: req.DeploymentID, ModelName: req.ModelName,
		Dimensions: model.ChannelPricingDimensions{
			ConditionKey: channelPricingRequestConditionKey(req.ConditionKey, req.UpstreamGroup),
		},
	}
	var oldPricing *model.ChannelInternalPricing
	if previous, err := model.GetChannelModelPricingFor(identity); err == nil && strings.TrimSpace(previous.InternalPricing) != "" {
		var parsed model.ChannelInternalPricing
		if err := common.UnmarshalJsonStr(previous.InternalPricing, &parsed); err == nil {
			oldPricing = &parsed
		}
	}
	if err := service.SetChannelPricingWithHistory(identity, req.Pricing, "manual", "", oldPricing); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	if req.Purchase != nil {
		// 第 11 章 §11.2/§11.3：显式估算状态禁止写入正式成本字段。
		if req.Purchase.TruthStatus().IsEstimate() {
			common.ApiErrorMsg(c, "估算成本不得写入正式采购成本字段，需走独立估算记录")
			return
		}
		if req.Purchase.TruthStatus() == model.PurchaseCostManualConfirmed {
			// 人工确认：服务端强制权限 + 渠道范围 + 证据 + 同事务审计。
			// operator 身份来自服务端会话，禁止信任前端传入的 operator ID。
			operatorID := c.GetInt("id")
			role := c.GetInt("role")
			if operatorID <= 0 || !authz.Can(operatorID, role, authz.ChannelSensitiveWrite) {
				common.ApiErrorMsg(c, model.ErrPurchaseCostPermissionDenied.Error())
				return
			}
			confirm := model.ManualPurchaseCostConfirm{
				Identity:   identity,
				Cost:       *req.Purchase,
				OperatorID: int64(operatorID),
				Authorize: func(id int) bool {
					return authz.Can(id, role, authz.ChannelSensitiveWrite)
				},
				ChannelScope: func(operatorID, channelID int) bool {
					// 复用现有权限体系判断渠道管理范围：具备渠道写权限的管理者
					// 才能确认该渠道的人工采购成本，禁止自建第二套权限系统。
					return channelID > 0 && authz.Can(operatorID, role, authz.ChannelWrite)
				},
				BeforeValue:   "",
				EvidenceID:    req.Purchase.EvidenceID,
				Authorization: req.Purchase.Authorization, // git-sec-allow: struct_field_reference_not_literal_secret,owner=lincolnhu,expires=2026-12-31
			}
			if err := model.ConfirmManualPurchaseCostWithAudit(confirm); err != nil {
				common.ApiErrorMsg(c, err.Error())
				return
			}
		} else if err := model.SetChannelPurchaseCostFor(identity, *req.Purchase); err != nil {
			common.ApiErrorMsg(c, err.Error())
			return
		}
	} else if req.ClearPurchase {
		if err := model.ClearChannelPurchaseCostFor(identity); err != nil {
			common.ApiErrorMsg(c, err.Error())
			return
		}
	}
	row, err := model.GetChannelModelPricingFor(identity)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, channelModelPricingToView(*row))
}

// ConfirmChannelPurchaseCost confirms the purchase contract for every pricing
// row of one channel in a single transaction.
//
// 采购合同按渠道统一：同一上游渠道（如整个 uter.api / xxapi.ai 渠道）的采购
// 口径相同——按渠道价采购、按上游渠道规则计价，因此运营不需要逐个模型确认。
// 但每个模型的金额仍取它自己的渠道价镜像，证据、授权与生效窗口是渠道级参数。
// 逐行仍独立通过资格校验，不合格行以原因码返回，不会被渠道级确认带过去。
func ConfirmChannelPurchaseCost(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var req struct {
		EvidenceID     string   `json:"evidence_id"`
		EvidenceHash   string   `json:"evidence_hash"`
		Authorization  string   `json:"authorization"`
		EffectiveFrom  int64    `json:"effective_from"`
		EffectiveUntil int64    `json:"effective_until"`
		ModelNames     []string `json:"model_names"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	// operator 身份来自服务端会话，禁止信任前端传入的 operator ID。
	operatorID := c.GetInt("id")
	role := c.GetInt("role")
	if operatorID <= 0 || !authz.Can(operatorID, role, authz.ChannelSensitiveWrite) {
		common.ApiErrorMsg(c, model.ErrPurchaseCostPermissionDenied.Error())
		return
	}
	result, err := model.ConfirmChannelPurchaseCostWithAudit(model.ChannelPurchaseCostConfirm{
		ChannelId:      channelID,
		OperatorID:     int64(operatorID),
		EvidenceID:     req.EvidenceID,
		EvidenceHash:   req.EvidenceHash,
		Authorization:  req.Authorization,
		EffectiveFrom:  req.EffectiveFrom,
		EffectiveUntil: req.EffectiveUntil,
		ModelNames:     req.ModelNames,
		Authorize: func(id int) bool {
			return authz.Can(id, role, authz.ChannelSensitiveWrite)
		},
		ChannelScope: func(operatorID, channelID int) bool {
			return channelID > 0 && authz.Can(operatorID, role, authz.ChannelWrite)
		},
	})
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, result)
}

// GetChannelBillingSnapshots lists the immutable price contracts recent
// requests and tasks were billed with, for reconciliation and support.
func GetChannelBillingSnapshots(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	rows, err := model.ListBillingPriceSnapshots(channelID, limit)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "items": rows})
}

// GetChannelPricingHistory lists recent internal price changes for one channel.
func GetChannelPricingHistory(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "items": service.ListChannelPricingHistory(channelID)})
}

// BatchChannelModelPricing previews or applies one multiplier to a channel's
// model prices. Official and channel bases stay separate; ratio-only upstreams
// are not presented as official USD prices.
func BatchChannelModelPricing(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var req struct {
		Models          []string `json:"models"`
		ModelPrefixes   []string `json:"model_prefixes"`
		ModelCategories []string `json:"model_categories"`
		Providers       []string `json:"providers"`
		Regions         []string `json:"regions"`
		Deployments     []string `json:"deployments"`
		PricingSources  []string `json:"pricing_sources"`
		Modes           []string `json:"modes"`
		TierRules       []struct {
			RangeName       string             `json:"range_name"`
			TimeBand        string             `json:"time_band"`
			Mode            string             `json:"mode"`
			Value           float64            `json:"value"`
			DimensionValues map[string]float64 `json:"dimension_values"`
		} `json:"tier_rules"`
		Basis         string  `json:"basis"`
		BasePriceKind string  `json:"base_price_kind"`
		Mode          string  `json:"mode"`
		Value         float64 `json:"value"`
		Factor        float64 `json:"factor"`
		DryRun        bool    `json:"dry_run"`
		// ExpectedRuleHash is the rule fingerprint returned by a preview. An
		// apply that carries a changed rule set is rejected before writing.
		ExpectedRuleHash string `json:"expected_rule_hash"`
		OverwriteManual  bool   `json:"overwrite_manual"`
		// Versions carries the per-model PricingVersion returned by a preview
		// so an apply cannot mix in rows that changed since then.
		Versions map[string]string `json:"versions"`
		// Dimensions restricts the rule to specific price dimensions.
		Dimensions      []string           `json:"dimensions"`
		DimensionValues map[string]float64 `json:"dimension_values"`
		MinMarginRate   *float64           `json:"min_margin_rate"`
		ProtectionMode  string             `json:"protection_mode"`
		ApprovalNote    string             `json:"approval_note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	if req.Mode == "" && req.Factor > 0 {
		req.Mode = service.BatchPricingModeMultiply
		req.Value = req.Factor
	}
	result, err := service.ApplyChannelBatchPricingWithOptions(channelID, service.BatchPricingOptions{
		Models: req.Models, ModelPrefixes: req.ModelPrefixes,
		ModelCategories: req.ModelCategories, OverwriteManual: req.OverwriteManual,
		Providers: req.Providers, Regions: req.Regions, Deployments: req.Deployments,
		PricingSources: req.PricingSources, Modes: req.Modes,
		TierRules:        batchTierRulesFromRequest(req.TierRules),
		ExpectedVersions: req.Versions,
		ExpectedRuleHash: req.ExpectedRuleHash,
		Dimensions:       req.Dimensions,
		DimensionValues:  req.DimensionValues,
		MinMarginRate:    req.MinMarginRate, ProtectionMode: req.ProtectionMode,
		ApprovalNote: req.ApprovalNote,
		Basis:        req.Basis, BasePriceKind: req.BasePriceKind,
		Mode: req.Mode, Value: req.Value, DryRun: req.DryRun,
	})
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	if !req.DryRun {
		activated, activationErr := maybeActivatePendingUterAPIAfterBatchPricing(c, channelID)
		result.Activated = activated
		if activationErr != nil {
			result.ActivationError = activationErr.Error()
		}
	}
	common.ApiSuccess(c, result)
}

// maybeActivatePendingUterAPIAfterBatchPricing closes the repair loop that used
// to leave a freshly priced Uter-API channel permanently disabled. Creation and
// edit paths activate a channel only when all selected models are billable at
// that moment. If upstream pricing was incomplete at creation, an operator can
// repair the sale prices with this batch endpoint; once the billable gate and
// the deterministic verification both pass, that same boundary must promote
// the PENDING channel atomically. Other channel types, drafts and channels an
// operator disabled explicitly are never touched here.
func maybeActivatePendingUterAPIAfterBatchPricing(c *gin.Context, channelID int) (bool, error) {
	// Id-space aware read: a settings channel never has a relay channels row,
	// so the promotion loop used to give up silently for those channels.
	channel, err := model.GetChannelByIDForPricing(channelID, true)
	if err != nil || channel == nil {
		return false, nil
	}
	settings := channel.GetOtherSettings()
	if !constant.IsUterAPIChannelType(channel.Type) &&
		!constant.IsUterClaudeChannelType(channel.Type) &&
		!constant.IsUterGPTChannelType(channel.Type) ||
		channel.Status != common.ChannelStatusUnknown ||
		settings.Draft ||
		settings.PricingMode != dto.ChannelPricingModeScopedPending {
		return false, nil
	}
	if missing := unbillableChannelModels(channelID, channel.GetModels()); len(missing) > 0 {
		return false, nil
	}
	verifyResult, verifyErr := service.AutoVerifyChannelPricingWithContext(c.Request.Context(), channelID)
	if failure := service.ChannelPricingVerificationFailure(verifyResult, verifyErr); failure != nil {
		return false, failure
	}
	settings.PricingMode = dto.ChannelPricingModeScopedActive
	raw, marshalErr := common.Marshal(settings)
	if marshalErr != nil {
		return false, marshalErr
	}
	if err := model.ActivateVerifiedUterAPIChannel(channelID, string(raw)); err != nil {
		return false, err
	}
	model.InitChannelCache()
	recordManageAudit(c, "channel.batch_pricing.activate", map[string]any{"id": channelID})
	return true, nil
}

// batchTierRulesFromRequest converts the wire shape into the service rule type.
func batchTierRulesFromRequest(rules []struct {
	RangeName       string             `json:"range_name"`
	TimeBand        string             `json:"time_band"`
	Mode            string             `json:"mode"`
	Value           float64            `json:"value"`
	DimensionValues map[string]float64 `json:"dimension_values"`
}) []service.BatchTierRule {
	if len(rules) == 0 {
		return nil
	}
	out := make([]service.BatchTierRule, 0, len(rules))
	for _, rule := range rules {
		out = append(out, service.BatchTierRule{
			RangeName: rule.RangeName, TimeBand: rule.TimeBand,
			Mode: rule.Mode, Value: rule.Value,
			DimensionValues: rule.DimensionValues,
		})
	}
	return out
}

// GetChannelPricingSchedule returns the effective post-sync pricing behavior.
// Cadence/review fields come from the stored schedule; basis/mode/value come
// only from the operator's panel pricing rule.
func GetChannelPricingSchedule(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	schedule, ok := service.ResolveChannelPricingSchedule(channelID)
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "enabled": ok, "schedule": schedule})
}

// GetChannelPricingSyncSummary exposes the persisted result of the last
// completed pricing sync for the "Update settings" panel.
func GetChannelPricingSyncSummary(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	common.ApiSuccess(c, service.GetChannelPricingSyncSummary(channelID))
}

// SetChannelPricingSchedule stores a channel's post-sync pricing rule.
func SetChannelPricingSchedule(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var schedule service.ChannelPricingSchedule
	if err := c.ShouldBindJSON(&schedule); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	if err := service.SetChannelPricingSchedule(channelID, schedule); err != nil {
		// 校验失败必须按当前界面语言回显。直接 err.Error() 会把英文校验串
		// 甩给中文/日文/俄文运营。
		if coded, ok := service.IsChannelPricingScheduleError(err); ok {
			common.ApiErrorI18n(c, coded.Key)
			return
		}
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "schedule": schedule})
}

// RunChannelPricingUpdateNow performs one automatic update immediately for a
// single channel. It reuses the scheduled provider sync path so the saved
// pricing rule and the operator-selected model list stay authoritative. When
// the operator explicitly chose to mirror the upstream model list, the same
// update also applies detected model additions/removals before prices refresh.
func RunChannelPricingUpdateNow(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if service.ChannelAutoModelListSyncEnabled(channelID) {
		channel, channelErr := model.GetChannelById(channelID, true)
		if channelErr != nil || channel == nil {
			common.ApiErrorMsg(c, "channel not found")
			return
		}
		settings := channel.GetOtherSettings()
		if _, _, modelErr := checkAndPersistChannelUpstreamModelUpdatesWithContext(
			c.Request.Context(), channel, &settings, true, true,
		); modelErr != nil {
			common.ApiErrorMsg(c, modelErr.Error())
			return
		}
	}
	result, err := service.RunChannelPricingUpdateNow(c.Request.Context(), channelID)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, result)
}

// GetChannelSyncStates reports the last model and price sync for one channel,
// so a catalogue success with a price failure is visible separately.
func GetChannelSyncStates(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	states, err := model.ListChannelSyncStates(channelID)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "items": states})
}

// GetChannelPricingReviews lists pending manual-review entries.
func GetChannelPricingReviews(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	status := strings.TrimSpace(c.Query("status"))
	common.ApiSuccess(c, gin.H{
		"channel_id": channelID,
		"status":     status,
		"items":      service.ListChannelPricingReviewsByStatus(channelID, status),
	})
}

// SyncGenericChannelPricing pulls a New API compatible /api/pricing document
// on demand. Without this, a custom channel could only be refreshed by enabling
// a background schedule.
func SyncGenericChannelPricing(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	// Bailian prices come from the operator-authorized help-center page and
	// the channel catalog. The generic newapi path has no official-list context
	// and writes supplier quotes plus a placeholder tiered expression, which
	// poisons the pricing page. Reject it explicitly so a manual sync cannot
	// recreate the double-identity rows.
	if constant.IsBailianCustomWizardChannelType(channel.Type) {
		common.ApiErrorMsg(c, "Bailian channels must use the dedicated catalog price sync")
		return
	}
	if strings.TrimSpace(channel.GetBaseURL()) == "" {
		common.ApiErrorMsg(c, "Channel base URL is required")
		return
	}
	var req struct {
		// ApplyModels imports the catalogue model ids into the channel. It is
		// opt-in so a price refresh never silently enables new models.
		ApplyModels bool `json:"apply_models"`
	}
	_ = c.ShouldBindJSON(&req)

	startedAt := time.Now().Unix()
	written, discovered, syncErr := service.SyncGenericChannelPricingWithModels(c.Request.Context(), channel)
	provider := service.UpstreamProviderForChannel(channel.Type, channel.GetBaseURL()).ID
	summary := ""
	if syncErr == nil {
		summary = fmt.Sprintf(`{"written":%d,"models":%d}`, written, len(discovered))
	}
	service.RecordChannelSyncOutcome(channel.Id, provider, startedAt, len(discovered), written, 0, 0, summary, syncErr, model.ChannelSyncTypePrices)
	if syncErr != nil {
		common.ApiErrorMsg(c, syncErr.Error())
		return
	}

	applied := 0
	if req.ApplyModels && len(discovered) > 0 {
		added, addErr := service.AppendChannelModelNames(channel, discovered)
		if addErr != nil {
			common.ApiError(c, addErr)
			return
		}
		applied = added
	}
	common.ApiSuccess(c, gin.H{
		"channel_id": channelID, "written": written,
		"models": discovered, "models_added": applied,
	})
}

// GetGenericUpstreamBillingGroup reports the upstream group used for
// procurement cost. An empty group means cost is not derived.
func GetGenericUpstreamBillingGroup(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "group": service.GetGenericUpstreamBillingGroup(channelID)})
}

// SetGenericUpstreamBillingGroup selects (or clears) the upstream group whose
// published ratio becomes the channel's expression purchase cost.
func SetGenericUpstreamBillingGroup(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var req struct {
		Group string `json:"group"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	if err := service.SetGenericUpstreamBillingGroup(channelID, req.Group); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "group": service.GetGenericUpstreamBillingGroup(channelID)})
}

// ApproveChannelPricingReviews clears pending entries and applies the rule the
// operator saved in the channel pricing panel to the channel's selected models.
func ApproveChannelPricingReviews(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		common.ApiErrorMsg(c, "Channel not found")
		return
	}
	schedule, ok := service.ResolveChannelPricingSchedule(channelID)
	if !ok || !schedule.Enabled {
		common.ApiErrorMsg(c, "No enabled pricing schedule for this channel")
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	_ = c.ShouldBindJSON(&req)
	if err := service.ValidateChannelPricingReviewsCurrent(channelID); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	options := service.ScheduledBatchPricingOptions(channelID, channel.GetModels(), schedule)
	mode := strings.TrimSpace(options.Mode)
	if mode == "" || mode == service.BatchPricingModeNone {
		common.ApiErrorMsg(c, "No valid pricing rule configured in the channel pricing panel")
		return
	}
	result, err := service.ApplyChannelBatchPricingWithOptions(channelID, options)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	decided, err := service.DecideChannelPricingReviews(
		channelID, model.ChannelPricingReviewStatusApproved,
		c.GetInt("id"), c.GetString("username"), strings.TrimSpace(req.Note),
	)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "updated": result.Updated, "reviewed": decided})
}

// RejectChannelPricingReviews clears pending entries without changing prices.
func RejectChannelPricingReviews(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	_ = c.ShouldBindJSON(&req)
	decided, err := service.DecideChannelPricingReviews(
		channelID, model.ChannelPricingReviewStatusRejected,
		c.GetInt("id"), c.GetString("username"), strings.TrimSpace(req.Note),
	)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "reviewed": decided})
}

// RollbackChannelPricingHistory restores the previous internal sale price
// recorded by one history entry. The rollback itself creates a new history row
// instead of rewriting the past.
func RollbackChannelPricingHistory(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	historyID, err := service.ParseHistoryID(c.Param("history_id"))
	if err != nil || historyID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	entry, err := service.GetChannelPricingHistoryEntry(historyID)
	if err != nil || entry == nil || entry.ChannelID != channelID {
		common.ApiErrorMsg(c, "History entry not found for this channel")
		return
	}
	if entry.OldPricing == nil {
		common.ApiErrorMsg(c, "History entry has no previous price to restore")
		return
	}

	identity := model.ChannelPricingIdentity{
		ChannelId: channelID, Provider: entry.Provider, Region: entry.Region,
		DeploymentId: entry.DeploymentId, ModelName: entry.ModelName,
		Dimensions: model.ChannelPricingDimensions{ConditionKey: entry.ConditionKey},
	}
	var currentPricing *model.ChannelInternalPricing
	expectedVersion := ""
	if current, err := model.GetChannelModelPricingFor(identity); err == nil {
		expectedVersion = current.PricingVersion
		if strings.TrimSpace(current.InternalPricing) != "" {
			var parsed model.ChannelInternalPricing
			if err := common.UnmarshalJsonStr(current.InternalPricing, &parsed); err == nil {
				currentPricing = &parsed
			}
		}
	}
	restored := *entry.OldPricing
	if err := service.SetChannelPricingWithHistory(identity, restored, "rollback", expectedVersion, currentPricing); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	row, err := model.GetChannelModelPricingFor(identity)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, channelModelPricingToView(*row))
}

// SeedChannelModelPricing adopts synced official prices as internal sale prices.
// This is explicit: catalog sync itself never creates a billable price.
func SeedChannelModelPricing(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var req struct {
		Models    []string `json:"models"`
		Overwrite bool     `json:"overwrite"`
	}
	_ = c.ShouldBindJSON(&req)
	seeded, skipped, err := service.SeedBailianInternalPricing(channelID, req.Models, req.Overwrite)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, gin.H{
		"channel_id": channelID,
		"seeded":     seeded,
		"skipped":    skipped,
	})
}

// GetChannelPricingReleases returns the versioned release history of a
// channel: every STAGED/ACTIVE/SUPERSEDED/ROLLED_BACK/FAILED publish with its
// publish result and failure reason. Newest first.
func GetChannelPricingReleases(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	items, listErr := service.ListAutomaticPricingReleases(channelID, limit)
	if listErr != nil {
		common.ApiError(c, listErr)
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "items": items})
}

// DiffChannelPricingReleases compares two release ledger rows by their stored
// model-set and price-data hashes. Query params: from, to (release ids).
func DiffChannelPricingReleases(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	fromID, toID := strings.TrimSpace(c.Query("from")), strings.TrimSpace(c.Query("to"))
	if fromID == "" || toID == "" {
		common.ApiErrorT(c, "Both from and to release ids are required")
		return
	}
	from, fromErr := model.GetPricingRelease(channelID, fromID)
	to, toErr := model.GetPricingRelease(channelID, toID)
	if fromErr != nil || toErr != nil {
		common.ApiError(c, errors.Join(fromErr, toErr))
		return
	}
	if from == nil || to == nil {
		common.ApiErrorMsg(c, "Release not found for this channel")
		return
	}
	common.ApiSuccess(c, service.DiffAutomaticPricingReleases(from, to))
}

// RollbackChannelPricingRelease restores the price rows of a historical
// release and activates a new release pointing back to it. The rollback is
// compare-and-swapped against the durable active version captured at request
// time, so a concurrent publish cannot be overwritten.
func RollbackChannelPricingRelease(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	releaseID := strings.TrimSpace(c.Param("release_id"))
	if releaseID == "" {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}

	// 16.7：回滚必须留下可追溯的操作审计事件（谁/为何/基于哪份证据/哪个前序版本）。
	// 目标 release 的内容哈希与汇率版本在回滚前读取；缺失哈希说明该版本不是
	// 可复现的发布产物，禁止回滚。审批号来自可选请求体；路由已强制
	// ChannelSensitiveWrite 权限，无审批号时如实记录权限授权来源，不伪装已审批。
	target, targetErr := model.GetPricingRelease(channelID, releaseID)
	if targetErr != nil || target == nil || strings.TrimSpace(target.PricingDataHash) == "" {
		common.ApiErrorMsg(c, "rollback target has no reproducible content hash")
		return
	}
	var rollbackBody struct {
		ApprovalID string `json:"approval_id"`
		Reason     string `json:"reason"`
	}
	// 请求体可选：无 body 时保持空值（审计仍记录权限授权来源）。
	_ = c.ShouldBindJSON(&rollbackBody)
	reason := strings.TrimSpace(rollbackBody.Reason)
	if reason == "" {
		reason = "rollback via API"
	}
	operatorID := strconv.Itoa(c.GetInt("id"))
	rollbackAudit := service.PricingRollbackAudit{
		RollbackID:        fmt.Sprintf("rb-%s-%d", releaseID, time.Now().Unix()),
		ChannelID:         channelID,
		TargetVersionID:   releaseID,
		OperatorID:        operatorID,
		Reason:            reason,
		ApprovalID:        strings.TrimSpace(rollbackBody.ApprovalID),
		Result:            service.PricingRollbackResultFailed,
		TargetContentHash: target.PricingDataHash,
		TargetFXVersion:   target.FXVersion,
		CreatedAt:         time.Now().Unix(),
	}
	base, baseErr := service.CaptureUterRoutePricingBase(channelID)
	if baseErr != nil {
		common.ApiError(c, baseErr)
		return
	}
	rollbackAudit.PreviousVersionID = base
	if auditErr := service.ValidatePricingRollbackAudit(rollbackAudit); auditErr != nil {
		common.ApiErrorMsg(c, auditErr.Error())
		return
	}

	if rbErr := service.RollbackAutomaticPricingVersion(channelID, releaseID, base); rbErr != nil {
		common.ApiErrorMsg(c, rbErr.Error())
		return
	}
	// Re-verify after rollback so a restored version is proven consistent.
	result, verifyErr := service.AutoVerifyChannelPricingWithContext(c.Request.Context(), channelID)
	if verifyFailure := service.ChannelPricingVerificationFailure(result, verifyErr); verifyFailure != nil {
		common.ApiErrorMsg(c, "rollback committed but re-verification failed: "+verifyFailure.Error())
		return
	}

	// 回滚成功：写操作审计（复用既有审计体系，不另造表）。
	rollbackAudit.Result = service.PricingRollbackResultSuccess
	auditParams := service.PricingRollbackAuditParams(rollbackAudit)
	auditParams["authorization"] = "ChannelSensitiveWrite"
	if rollbackAudit.ApprovalID == "" {
		auditParams["approval_note"] = "no approval id supplied; authorized by ChannelSensitiveWrite route permission"
	}
	content := "回滚价格版本 " + releaseID + "（渠道 " + strconv.Itoa(channelID) + "）"
	model.RecordOperationAuditLog(
		c.GetInt("id"), c.GetInt("role"), content, c.ClientIP(),
		"channel.pricing_release_rollback", auditParams, auditOperatorInfo(c),
		&model.AuditRequestInfo{
			Method: c.Request.Method, Route: c.FullPath(), Path: c.FullPath(),
			Status: c.Writer.Status(), Success: true,
		}, c,
	)
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "rolled_back_to": releaseID, "verified": true})
}

// GetPriceUpdateOverview returns the global automatic-update overview required
// by chapter 15 §15.13.A. All counters come from real price_update_runs rows.
func GetPriceUpdateOverview(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	overview, err := service.GetPriceUpdateOverview(limit)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, overview)
}

// ListPriceUpdateRuns returns the run history of one channel, newest first.
func ListPriceUpdateRuns(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	runs, listErr := service.ListPriceUpdateRuns(channelID)
	if listErr != nil {
		common.ApiError(c, listErr)
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "items": runs})
}

// GetPriceUpdateRunDetail returns the explainable diff/evidence/calculation
// bundle for one automatic-update run (chapter 15 §15.13.B/C).
func GetPriceUpdateRunDetail(c *gin.Context) {
	runID := strings.TrimSpace(c.Param("run_id"))
	if runID == "" {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	detail, err := service.GetPriceUpdateRunDetail(runID)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, detail)
}
