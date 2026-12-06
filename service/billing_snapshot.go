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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relaykit/dto"
)

// billingSnapshotWriteAttempts bounds the synchronous retries for the
// immutable billing voucher. A missing voucher is an accounting incident, not
// a warning, so a transient database error must not silently leave a charged
// request without its contract.
const billingSnapshotWriteAttempts = 3

// RecordBillingPriceSnapshot persists the immutable price contract and, when
// settlement already happened, the amounts actually charged and refunded.
//
// The contract columns are written once and never updated. Only the
// settlement half may be filled later (async tasks record their contract at
// creation and their usage at settlement). A write failure is retried and,
// if it still fails, surfaced in the consume log's admin scope plus the system
// log so reconciliation can find the request instead of trusting a bill that
// has no voucher behind it.
func RecordBillingPriceSnapshot(info *relaycommon.RelayInfo, other *model.LogOther) {
	recordBillingPriceSnapshot(info, taskIDForLog(info), other)
}

// RecordBillingPriceSnapshotForTask records a task contract with the durable
// task id after insertion. Task retries re-price on every attempt, so the
// snapshot must be written by the successful attempt only.
func RecordBillingPriceSnapshotForTask(info *relaycommon.RelayInfo, taskID string, other *model.LogOther) {
	recordBillingPriceSnapshot(info, taskID, other)
}

func recordBillingPriceSnapshot(info *relaycommon.RelayInfo, taskID string, other *model.LogOther) {
	if info == nil || model.DB == nil {
		return
	}
	exprString, exprHash, mode := "", "", info.ChannelPricingMode
	if snapshot := info.TieredBillingSnapshot; snapshot != nil {
		exprString = snapshot.ExprString
		exprHash = snapshot.ExprHash
		if mode == "" {
			mode = snapshot.BillingMode
		}
	}
	modelName := info.GetBillingModelName()
	if modelName == "" {
		modelName = info.OriginModelName
	}
	if modelName == "" {
		return
	}
	// 纯倍率任务没有渠道合同或表达式，但仍需要一份可审计凭证：冻结当时
	// 的倍率组合，结算与退款才能对应到具体金额。同步请求保持原门槛；
	// 没有任何计价依据的任务（例如零价插件任务）不写无意义的凭证。
	if !info.ChannelPricingApplied && exprString == "" {
		if taskID == "" {
			return
		}
		if info.PriceData.ModelRatio <= 0 && info.PriceData.ModelPrice <= 0 && !info.PriceData.UsePrice {
			return
		}
	}
	usage := billingSnapshotUsage(info)
	contract := strings.TrimSpace(info.ChannelPricingContractJSON)
	if contract == "" && taskID != "" {
		mode = ratioBillingMode(info)
		if encoded, err := common.Marshal(ratioBillingContractFor(info)); err == nil {
			contract = string(encoded)
		}
	}
	// 倍率合同的缓存写入维度必须完整冻结：结算已经用 PriceData 里算好的
	// 5m/1h/12h 倍率计费，但渠道合同 JSON（ChannelInternalPricing）只带通用
	// cache_creation_ratio。若不补全，独立对账器遇到 cache_creation_5m_tokens
	// 会因缺倍率 fail-closed，无法复现结算口径。只补缺口、不覆盖已有值，也不动
	// 表达式合同与绝对价合同。
	contract = completeFrozenCacheWriteRatios(contract, info)
	contractHash := ""
	priceSource := ""
	if contract != "" {
		sum := sha256.Sum256([]byte(contract))
		contractHash = hex.EncodeToString(sum[:])
		var parsed model.ChannelInternalPricing
		if common.UnmarshalJsonStr(contract, &parsed) == nil {
			priceSource = parsed.Source
		}
	}
	preConsumed := int64(info.FinalPreConsumedQuota)
	settled := int64(0)
	refund := int64(0)
	status := model.BillingSnapshotStatusPending
	if info.SettlementRecorded {
		settled = info.SettledQuota
		if preConsumed > settled {
			refund = preConsumed - settled
		}
		status = model.BillingSnapshotStatusSettled
		if info.SettlementFailed {
			status = model.BillingSnapshotStatusSettleFailed
		}
	}
	purchaseContract := strings.TrimSpace(info.ChannelPricingPurchaseContract)
	purchaseContractHash := ""
	if purchaseContract != "" {
		sum := sha256.Sum256([]byte(purchaseContract))
		purchaseContractHash = hex.EncodeToString(sum[:])
	}
	modelFallback := ""
	if info.ModelFallbackApplied {
		if encoded, err := common.Marshal(map[string]any{
			"requested_model":   info.ModelFallbackFrom,
			"replacement_model": info.ModelFallbackTo,
			"billing_model":     info.GetBillingModelName(),
			"channel_id":        info.ModelFallbackChannelID,
			"price_source":      info.ModelFallbackPriceSource,
			"probe_source":      info.ModelFallbackProbeSource,
		}); err == nil {
			modelFallback = string(encoded)
		}
	}
	// 价格条件身份是冻结凭证的一部分：只接受运行时从实际选中价格行带来的
	// 声明；损坏的声明必须阻断凭证写入，不能静默留下「未声明」的假凭证。
	pricingDimensions := strings.TrimSpace(info.ChannelPricingDimensionsJSON)
	if pricingDimensions != "" {
		var dims model.ChannelPricingDimensions
		if err := common.UnmarshalJsonStr(pricingDimensions, &dims); err != nil {
			markBillingSnapshotError(other, info, fmt.Errorf("invalid frozen pricing dimensions: %w", err))
			return
		}
		if encoded, err := common.Marshal(dims); err == nil {
			pricingDimensions = string(encoded)
		}
	}
	row := model.BillingPriceSnapshot{
		RequestId:             info.RequestId,
		TaskId:                taskID,
		ModelName:             modelName,
		ModelFallback:         modelFallback,
		ChannelId:             info.GetChannelID(),
		UserId:                info.UserId,
		Provider:              info.ChannelPricingProvider,
		Region:                info.ChannelPricingRegion,
		DeploymentId:          info.ChannelPricingDeployment,
		PricingVersion:        info.ChannelPricingVersion,
		PurchaseVersion:       info.ChannelPricingPurchaseVersion,
		ReleaseID:             info.ChannelPricingReleaseID,
		SourceRunID:           info.ChannelPricingSourceRunID,
		FXVersion:             info.ChannelPricingFXVersion,
		BillingRuleVersion:    info.ChannelPricingBillingRuleVersion,
		BillingMode:           mode,
		BillingExpression:     exprString,
		BillingExpressionHash: exprHash,
		PriceContract:         contract,
		PriceContractHash:     contractHash,
		PurchaseContract:      purchaseContract,
		PurchaseContractHash:  purchaseContractHash,
		PriceSource:           priceSource,
		PurchaseUSD:           model.MoneyFromFloatPtr(info.ChannelPricingPurchaseUSD),
		PurchaseVerified:      info.ChannelPricingPurchaseVerified,
		PurchaseSource:        info.ChannelPricingPurchaseSource,
		GroupRatio:            info.PriceData.GroupRatioInfo.GroupRatio,
		UserPricingRatio:      info.UserPricingRatio,
		Currency:              info.ChannelPricingCurrency,
		FXRate:                info.ChannelPricingFXRate,
		QuotaPerUnit:          common.QuotaPerUnit,
		UsageSemantic:         billingUsageSemanticFromInfo(info, other),
		UsageBreakdown:        usage,
		PricingDimensions:     pricingDimensions,
		PreConsumedQuota:      preConsumed,
		SettledQuota:          settled,
		RefundQuota:           refund,
		SettleStatus:          status,
	}
	if err := validateBillingSnapshotExpressionContract(&row); err != nil {
		markBillingSnapshotError(other, info, err)
		return
	}
	if err := saveBillingPriceSnapshotWithRetry(row); err != nil {
		markBillingSnapshotError(other, info, err)
		return
	}
	if !info.SettlementRecorded {
		return
	}
	patch := model.SettlementPatch{
		UsageBreakdown: usage,
		PreConsumed:    preConsumed,
		Settled:        settled,
		Refund:         refund,
		Status:         status,
	}
	if err := model.UpdateBillingPriceSnapshotSettlement(info.RequestId, taskID, modelName, patch); err != nil {
		markBillingSnapshotError(other, info, err)
		return
	}
	recordRequestFinancials(&row, usage, settled, refund)
}

// validateBillingSnapshotExpressionContract enforces the chain:
//
//	BillingExpression non-empty → Hash == ExprHashString(Expression)
//	→ PriceContract.BillingExpr == BillingExpression
//	→ PriceContract.ExpressionHash == BillingExpressionHash
//
// A mismatch means the voucher describes a different price than the one that
// was reserved, so it must not be persisted as a verifiable contract. A row
// with no expression (ratio/per-call billing) is outside this gate.
func validateBillingSnapshotExpressionContract(snapshot *model.BillingPriceSnapshot) error {
	if snapshot == nil {
		return errors.New("billing snapshot is nil")
	}
	expression := strings.TrimSpace(snapshot.BillingExpression)
	if expression == "" {
		return nil // non-expression billing has its own contract
	}
	actualHash := billingexpr.ExprHashString(expression)
	if snapshot.BillingExpressionHash != actualHash {
		return fmt.Errorf("billing snapshot expression hash mismatch: want %s, got %s",
			actualHash, snapshot.BillingExpressionHash)
	}
	contract := strings.TrimSpace(snapshot.PriceContract)
	if contract == "" {
		return nil // expression is authoritative when no structured contract exists
	}
	var parsed struct {
		BillingExpr    string `json:"billing_expr"`
		ExpressionHash string `json:"expression_hash,omitempty"`
	}
	if err := common.UnmarshalJsonStr(contract, &parsed); err != nil {
		return fmt.Errorf("billing snapshot price contract unparsable: %w", err)
	}
	if strings.TrimSpace(parsed.BillingExpr) != "" && strings.TrimSpace(parsed.BillingExpr) != expression {
		return errors.New("billing snapshot price contract expression mismatch")
	}
	if parsed.ExpressionHash != "" && parsed.ExpressionHash != snapshot.BillingExpressionHash {
		return errors.New("billing snapshot price contract expression hash mismatch")
	}
	return nil
}

// billingSnapshotUsage prefers the settled metered quantities (which cover
// token, cache, image, audio and thinking dimensions) over the pre-consume
// estimate stored on the tiered snapshot.
// billingUsageBreakdownFromUsage freezes every billable dimension used by
// settlement. Snapshot replay must not reconstruct TTL or modality splits from
// prompt_tokens after the original provider details have been discarded.
func billingUsageBreakdownFromUsage(usage *dto.Usage) map[string]any {
	if usage == nil {
		return nil
	}
	canonical := *usage
	if usage.BillingUsage != nil {
		if canonicalUsage, ok := usage.BillingUsage.CanonicalUsage(); ok && canonicalUsage != nil {
			canonical = *canonicalUsage
		}
	}
	canonical.PromptTokensDetails = canonical.PromptTokensDetails.Clone()
	if canonical.InputTokensDetails != nil {
		inputDetails := canonical.InputTokensDetails.Clone()
		canonical.InputTokensDetails = &inputDetails
		details := &canonical.PromptTokensDetails
		if details.CachedTokens == 0 {
			details.CachedTokens = inputDetails.CachedTokens
		}
		if details.CachedCreationTokens == 0 {
			details.CachedCreationTokens = inputDetails.CachedCreationTokens
		}
		if details.CacheWriteTokens == 0 {
			details.CacheWriteTokens = inputDetails.CacheWriteTokens
		}
		if details.CacheWriteTokensDetails == nil {
			details.CacheWriteTokensDetails = inputDetails.CacheWriteTokensDetails
		}
		if details.CachedTokensDetails == nil {
			details.CachedTokensDetails = inputDetails.CachedTokensDetails
		} else if inputDetails.CachedTokensDetails != nil {
			if details.CachedTokensDetails.TextTokens == nil {
				details.CachedTokensDetails.TextTokens = inputDetails.CachedTokensDetails.TextTokens
			}
			if details.CachedTokensDetails.ImageTokens == nil {
				details.CachedTokensDetails.ImageTokens = inputDetails.CachedTokensDetails.ImageTokens
			}
			if details.CachedTokensDetails.AudioTokens == nil {
				details.CachedTokensDetails.AudioTokens = inputDetails.CachedTokensDetails.AudioTokens
			}
		}
		if details.CacheWriteTokensDetails != nil && inputDetails.CacheWriteTokensDetails != nil &&
			details.CacheWriteTokensDetails.TTL12hTokens == 0 {
			details.CacheWriteTokensDetails.TTL12hTokens = inputDetails.CacheWriteTokensDetails.TTL12hTokens
		}
		if details.TextTokens == 0 {
			details.TextTokens = inputDetails.TextTokens
		}
		if details.AudioTokens == 0 {
			details.AudioTokens = inputDetails.AudioTokens
		}
		if details.ImageTokens == 0 {
			details.ImageTokens = inputDetails.ImageTokens
		}
	}
	canonical.NormalizeCacheTokens()

	promptTokens := canonical.PromptTokens
	if promptTokens == 0 {
		promptTokens = canonical.InputTokens
	}
	completionTokens := canonical.CompletionTokens
	if completionTokens == 0 {
		completionTokens = canonical.OutputTokens
	}
	totalTokens := canonical.TotalTokens
	if totalTokens == 0 {
		totalTokens = promptTokens + completionTokens
	}

	details := canonical.PromptTokensDetails
	cache5m := canonical.ClaudeCacheCreation5mTokens
	cache1h := canonical.ClaudeCacheCreation1hTokens
	cache12h := 0
	if details.CacheWriteTokensDetails != nil {
		cache12h = details.CacheWriteTokensDetails.TTL12hTokens
	}
	cacheCreationTotal := details.CacheCreationTokensTotal()
	splitTotal := cache5m + cache1h + cache12h
	usageInconsistent := cache5m < 0 || cache1h < 0 || cache12h < 0 || cacheCreationTotal < 0
	if cacheCreationTotal == 0 && splitTotal > 0 {
		cacheCreationTotal = splitTotal
	} else if splitTotal > cacheCreationTotal {
		usageInconsistent = true
	}
	if cacheCreationTotal < 0 {
		cacheCreationTotal = 0
	}

	imageCacheTokens := 0
	if details.CachedTokensDetails != nil && details.CachedTokensDetails.ImageTokens != nil {
		imageCacheTokens = *details.CachedTokensDetails.ImageTokens
	}
	semantic := strings.ToLower(strings.TrimSpace(canonical.UsageSemantic))
	if semantic == "" && canonical.BillingUsage != nil {
		semantic = strings.ToLower(strings.TrimSpace(canonical.BillingUsage.Semantic))
	}

	breakdown := map[string]any{
		"prompt_tokens":         promptTokens,
		"completion_tokens":     completionTokens,
		"total_tokens":          totalTokens,
		"text_input_tokens":     details.TextTokens,
		"text_output_tokens":    canonical.CompletionTokenDetails.TextTokens,
		"audio_input_tokens":    details.AudioTokens,
		"audio_output_tokens":   canonical.CompletionTokenDetails.AudioTokens,
		"image_tokens":          details.ImageTokens,
		"image_output_tokens":   canonical.CompletionTokenDetails.ImageTokens,
		"reasoning_tokens":      canonical.CompletionTokenDetails.ReasoningTokens,
		"cached_tokens":         details.CachedTokens,
		"cache_read_tokens":     details.CachedTokens,
		"cache_creation_tokens": cacheCreationTotal,
	}
	if cache5m > 0 {
		breakdown["cache_creation_5m_tokens"] = cache5m
	}
	if cache1h > 0 {
		breakdown["cache_creation_1h_tokens"] = cache1h
	}
	if cache12h > 0 {
		breakdown["cache_creation_12h_tokens"] = cache12h
	}
	if imageCacheTokens > 0 {
		breakdown["image_cache_tokens"] = imageCacheTokens
	}
	if semantic != "" {
		breakdown["usage_semantic"] = semantic
	}
	if usageInconsistent {
		breakdown["usage_inconsistent"] = true
	}
	if source := strings.TrimSpace(canonical.UsageSource); source != "" {
		breakdown["usage_source"] = source
	}
	return breakdown
}

func billingSnapshotUsage(info *relaycommon.RelayInfo) string {
	if len(info.BillingUsageBreakdown) > 0 {
		if encoded, err := common.Marshal(info.BillingUsageBreakdown); err == nil {
			return string(encoded)
		}
	}
	if snapshot := info.TieredBillingSnapshot; snapshot != nil && len(snapshot.UsageFacts) > 0 {
		if encoded, err := common.Marshal(snapshot.UsageFacts); err == nil {
			return string(encoded)
		}
	}
	return ""
}

// billingUsageSemanticFromInfo freezes the token convention next to the
// metered breakdown. RelayInfo is the authoritative source because it is set
// by the same settlement that produced BillingUsageBreakdown; LogOther is only
// a compatibility source for callers that still carry the old log marker.
// A missing marker stays empty so reconciliation can fail closed instead of
// inventing a semantic from the channel type.
func billingUsageSemanticFromInfo(info *relaycommon.RelayInfo, other *model.LogOther) string {
	normalize := func(value any) string {
		text, ok := value.(string)
		if !ok {
			return ""
		}
		return strings.ToLower(strings.TrimSpace(text))
	}
	if info != nil {
		if semantic := normalize(info.BillingUsageSemantic); semantic != "" {
			return semantic
		}
		if semantic := normalize(info.BillingUsageBreakdown["usage_semantic"]); semantic != "" {
			return semantic
		}
	}
	if other != nil {
		if semantic := normalize(other.Snapshot()["usage_semantic"]); semantic != "" {
			return semantic
		}
	}
	return ""
}

func saveBillingPriceSnapshotWithRetry(row model.BillingPriceSnapshot) error {
	var err error
	for attempt := range billingSnapshotWriteAttempts {
		if err = model.SaveBillingPriceSnapshotForCharge(row); err == nil {
			return nil
		}
		if attempt < billingSnapshotWriteAttempts-1 {
			time.Sleep(time.Duration(50<<attempt) * time.Millisecond)
		}
	}
	return err
}

// markBillingSnapshotError makes a missing voucher visible on the bill itself
// and in the system log. The request already moved money, so the marker tells
// reconciliation exactly which consume log has no supporting contract.
func markBillingSnapshotError(other *model.LogOther, info *relaycommon.RelayInfo, err error) {
	common.SysError(common.LogText(
		"billing price snapshot missing: request=%s task=%s channel=%d model=%s: %s",
		info.RequestId, taskIDForLog(info), info.GetChannelID(), info.GetBillingModelName(), err.Error()))
	if other != nil {
		other.SetAdmin("billing_snapshot_error", err.Error())
		other.SetAdmin("billing_snapshot_request_id", info.RequestId)
	}
	// The bill-level marker helps a support agent; the anomaly table is the
	// queryable accounting incident used by reconciliation. A log line alone
	// is not a durable voucher and must never be the only evidence.
	anomalyErr := model.SaveBillingSnapshotAnomaly(model.BillingSnapshotAnomaly{
		RequestId: info.RequestId,
		TaskId:    taskIDForLog(info),
		ModelName: info.GetBillingModelName(),
		ChannelId: info.GetChannelID(),
		Reason:    model.BillingSnapshotAnomalyWriteFailed,
		Detail:    err.Error(),
	})
	if anomalyErr != nil {
		common.SysError(common.LogText("persist billing snapshot anomaly failed: request=%s: %s", info.RequestId, anomalyErr.Error()))
	}
}

func taskIDForLog(info *relaycommon.RelayInfo) string {
	if info == nil || info.TaskRelayInfo == nil {
		return ""
	}
	if info.TaskRelayInfo.PublicTaskID != "" {
		return info.TaskRelayInfo.PublicTaskID
	}
	return info.TaskRelayInfo.OriginTaskID
}

// completeFrozenCacheWriteRatios backfills cache-write multiplier dimensions
// that the gateway used at settlement but that the channel contract JSON did
// not carry. ChannelInternalPricing serializes only the generic
// cache_creation_ratio; the 5m/1h/12h variants are derived at request time into
// PriceData and consumed by text quota. Without freezing them, the independent
// reconciliation contract cannot replay settlement when usage has split cache
// writes and fails closed. Only missing keys are filled: an operator-provided
// value, an expression contract, and already-persisted snapshots are untouched.
func completeFrozenCacheWriteRatios(contract string, info *relaycommon.RelayInfo) string {
	if strings.TrimSpace(contract) == "" || info == nil {
		return contract
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(contract), &fields); err != nil {
		return contract
	}
	// Expression and fixed-price contracts do not use ratio dimensions.
	if _, ok := fields["billing_expr"]; ok {
		return contract
	}
	price := info.PriceData
	backfill := []struct {
		key   string
		value float64
	}{
		{"cache_creation_ratio_5m", price.CacheCreation5mRatio},
		{"cache_creation_ratio_1h", price.CacheCreation1hRatio},
		{"cache_creation_ratio_12h", price.CacheCreation12hRatio},
	}
	changed := false
	for _, item := range backfill {
		if _, exists := fields[item.key]; exists {
			continue
		}
		if item.value <= 0 {
			continue
		}
		encoded, err := json.Marshal(item.value)
		if err != nil {
			continue
		}
		fields[item.key] = encoded
		changed = true
	}
	if !changed {
		return contract
	}
	encoded, err := json.Marshal(fields)
	if err != nil {
		return contract
	}
	return string(encoded)
}

// ratioBillingMode names a task voucher that bills by global model ratios.
func ratioBillingMode(info *relaycommon.RelayInfo) string {
	if info != nil && info.PriceData.UsePrice {
		return "fixed_price"
	}
	return "ratio"
}

// ratioBillingContract freezes the multiplier set a ratio-mode task was priced
// with. Sold per-token prices are derivable from it; no purchase contract
// exists for global models, so the ledger marks their profit as pending.
func ratioBillingContractFor(info *relaycommon.RelayInfo) any {
	price := info.PriceData
	return struct {
		Mode                  string  `json:"mode"`
		ModelRatio            float64 `json:"model_ratio"`
		ModelPrice            float64 `json:"model_price,omitempty"`
		CompletionRatio       float64 `json:"completion_ratio"`
		CacheRatio            float64 `json:"cache_ratio"`
		CacheCreationRatio    float64 `json:"cache_creation_ratio"`
		CacheCreationRatio5m  float64 `json:"cache_creation_ratio_5m"`
		CacheCreationRatio1h  float64 `json:"cache_creation_ratio_1h"`
		CacheCreationRatio12h float64 `json:"cache_creation_ratio_12h"`
		ImageRatio            float64 `json:"image_ratio"`
		AudioRatio            float64 `json:"audio_ratio"`
		AudioCompletionRatio  float64 `json:"audio_completion_ratio"`
		GroupRatio            float64 `json:"group_ratio"`
		UserPricingRatio      float64 `json:"user_pricing_ratio,omitempty"`
		UsePrice              bool    `json:"use_price,omitempty"`
	}{
		Mode:                  ratioBillingMode(info),
		ModelRatio:            price.ModelRatio,
		ModelPrice:            price.ModelPrice,
		CompletionRatio:       price.CompletionRatio,
		CacheRatio:            price.CacheRatio,
		CacheCreationRatio:    price.CacheCreationRatio,
		CacheCreationRatio5m:  price.CacheCreation5mRatio,
		CacheCreationRatio1h:  price.CacheCreation1hRatio,
		CacheCreationRatio12h: price.CacheCreation12hRatio,
		ImageRatio:            price.ImageRatio,
		AudioRatio:            price.AudioRatio,
		AudioCompletionRatio:  price.AudioCompletionRatio,
		GroupRatio:            price.GroupRatioInfo.GroupRatio,
		UserPricingRatio:      info.UserPricingRatio,
		UsePrice:              price.UsePrice,
	}
}
