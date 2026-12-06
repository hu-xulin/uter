package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	relaydto "github.com/uter-ai/uter/relaykit/dto"
	"gorm.io/gorm"
)

// 网关在 HTTP 响应写给客户端之后才同步落结算快照（compatible_handler.go
// DoResponse → PostTextConsumeQuota → RecordBillingPriceSnapshot）。因此监测
// 收到 200 立刻查券必然竞态：真实事故报告 5301 明明 4 秒后快照已 settled，
// 却记成 "no billing snapshot ... record not found" 的假阴性。这里对查询做
// 有界退避，直到查到已结算凭证或用尽预算；单次查询与等待都可注入以便测试。
var (
	billingSnapshotLookup = func(requestID, modelName string) (*model.BillingPriceSnapshot, error) {
		return model.GetBillingPriceSnapshotByRequest(requestID, modelName)
	}
	billingSnapshotLookupWait = func(d time.Duration) { time.Sleep(d) }
)

const (
	billingSnapshotLookupAttempts = 10
	billingSnapshotLookupInitial  = 100 * time.Millisecond
	billingSnapshotLookupMaxWait  = 2 * time.Second
)

// lookupSettledBillingSnapshot 有界重试地查找结算凭证。
//
// 竞态只发生在"凭证尚未落库"：网关响应后才写快照，立即查会 record not found。
// 而一旦凭证存在，其状态就是明确的终态判定——settled 直接采用，pending/failed
// 是真实的未结算事实，必须立刻返回交给调用方判 unverified，绝不能等待把它
// 伪装成成功。因此只在"未找到"时重试，查到任何行都立即返回。
//
// context 取消即停；数据库错误也立即返回（不把故障伪装成等待）。
func lookupSettledBillingSnapshot(ctx context.Context, requestID, modelName string) (*model.BillingPriceSnapshot, error) {
	var lastErr error
	wait := billingSnapshotLookupInitial
	for attempt := 0; attempt < billingSnapshotLookupAttempts; attempt++ {
		if ctx != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		snapshot, err := billingSnapshotLookup(requestID, modelName)
		if err == nil && snapshot != nil {
			// 行已存在：状态是终态判定，立即交给调用方，不重试。
			return snapshot, nil
		}
		if err != nil {
			// 区分"未找到"（竞态，重试）与其它数据库错误（立即返回）。
			if !isBillingSnapshotNotFound(err) {
				return nil, err
			}
			lastErr = err
		}
		if attempt == billingSnapshotLookupAttempts-1 {
			break
		}
		// 统一走可注入的等待函数（生产实现是 sleep，测试可瞬时完成）；
		// ctx 取消时缩短为 0 等待，下一轮循环开头会立即返回。
		waitFor := wait
		if ctx != nil && ctx.Err() != nil {
			waitFor = 0
		}
		billingSnapshotLookupWait(waitFor)
		wait *= 2
		if wait > billingSnapshotLookupMaxWait {
			wait = billingSnapshotLookupMaxWait
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("billing snapshot not found after %d attempts (request=%s model=%s)",
		billingSnapshotLookupAttempts, requestID, modelName)
}

// isBillingSnapshotNotFound 只把 gorm 的 record not found 判为可重试竞态。
func isBillingSnapshotNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

// reconcileBilling builds the charge audit for one probe.
//
// Static leg: the upstream-reported usage is checked against a conservative
// text estimate for inflation. No ledger mutation and no charge verdict: the
// status is always "unverified" until a real settlement voucher is observed.
//
// Full-chain leg (only when an operator configured a probe token): one request
// is sent through Uter itself, the immutable BillingPriceSnapshot written by
// that request's real settlement is loaded by request id, and the theoretical
// quota is recomputed from THAT SAME voucher — its frozen billing expression,
// group ratio, quota-per-unit and the request's own usage breakdown. The real
// settled quota from the voucher is then compared with that recomputation.
//
// The two numbers are from the same request, the same price snapshot and the
// same billing basis. Global model price rules are never used here: they may
// differ from the channel price actually in force when the probe settled.
// Any missing prerequisite keeps the status "unverified" and Match=false.
// 具名返回值是必需的：下方 defer 负责在任一 return 路径填充四级验证链。
// 若使用非具名返回值，defer 中的赋值发生在返回值拷贝之后，Verification
// 将永远为空对象，被旧客户端误读为“无异常即通过”（2026-12-03 真实监测发现）。
func reconcileBilling(ctx context.Context, cfg UpstreamProbeConfig, upstreamPrompt, upstreamComplete, estimate int) (recon BillingReconciliation) {
	recon = BillingReconciliation{
		Mode:             "static",
		Status:           BillingReconUnverified,
		Derivation:       BillingDerivationNotApplicable,
		UpstreamPrompt:   upstreamPrompt,
		UpstreamComplete: upstreamComplete,
		Notes:            "Uter deduction not verified: no probe token configured (static upstream usage check only)",
		// 默认 BLOCKED：没有真实账单与余额授权时，成本验证不能是空对象。
		CostVerification: (ChannelCostVerificationEngine{}).Verify(CostVerificationInput{}),
		// 引擎自检独立输出：固定算例没有外部真值，最高只能是 PARTIALLY_VERIFIED。
		// 它不改变本请求的 status/match 或四级证据链。
		ExpressionGolden: ExpressionGoldenVerdict(DefaultBillingExpressionGoldenCases(), false),
	}
	var (
		snapshot       *model.BillingPriceSnapshot
		costRows       []model.BillingCostBreakdown
		invoiceMatched bool
		invoiceID      int64
	)
	// 单一收口：无论对账在哪一步 fail-closed，四级状态都必须随结果返回，
	// 不能让早期 return 留下空对象被前端当成“无异常即通过”。
	defer func() {
		recon.Verification = buildBillingVerificationChain(recon, snapshot, costRows, invoiceMatched)
		if invoiceMatched {
			recon.Verification.SupplierInvoice.EvidenceID = fmt.Sprintf("invoice:%d", invoiceID)
		}
		// 第 6 章：BILLING_STAGE_1..4 视图必须随结果返回，且 Stage 4 受资金隔离
		// 门禁约束。当前系统没有任何「专用监测账户 / 隔离监测账本」证据，
		// 因此隔离等级 fail-closed 到 NOT_PROVEN，Stage 4 降为 NOT_VERIFIED；
		// 既有 Verification / FullyVerified 语义不变，避免破坏历史报告读取。
		isolation, isolationReason := EvaluateSettlementIsolation(SettlementIsolationEvidence{})
		recon.SettlementIsolation = isolation
		recon.BillingStages = ApplySettlementIsolationGate(
			BillingStagesFromChain(recon.Verification), isolation, isolationReason)
	}()
	if upstreamComplete > 0 && estimate > 0 {
		recon.InflationRatio = math.Round((float64(upstreamComplete)/float64(estimate))*100) / 100
	}

	// A real charge verdict requires an operator-provisioned probe token.
	if strings.TrimSpace(cfg.UterToken) == "" || strings.TrimSpace(cfg.UterBaseURL) == "" {
		return recon
	}

	status, body, requestID, err := throughUterChat(ctx, cfg, upstreamProbePromptMath)
	if err != nil || status < 200 || status >= 300 {
		// A transport failure (timeout/DNS) means this client never saw a
		// settlement voucher. It is NOT evidence that no charge happened: the
		// gateway may have completed the deduction asynchronously after the
		// client deadline. Keep the report honest so operators do not read a
		// static-only verdict as "not charged".
		recon.Notes = fmt.Sprintf("Uter leg failed: status=%d err=%v; no settlement observed by this client (an asynchronous gateway charge may still exist)", status, err)
		return recon
	}
	recon.Mode = "full_chain"
	recon.Derivation = BillingDerivationUnverified
	recon.UterRequestID = requestID
	prompt, completion := parseChatUsage(body)
	recon.UterPrompt, recon.UterComplete = prompt, completion

	// Load the immutable voucher written by THIS request's settlement. Without
	// it there is no real deduction to compare and no price basis to recompute.
	// The gateway writes the voucher only AFTER the HTTP response reaches us,
	// so a single immediate lookup races that write; retry with a bounded
	// backoff until the voucher is settled (or the budget is exhausted).
	snapshot, err = lookupSettledBillingSnapshot(ctx, requestID, cfg.Model)
	if err != nil || snapshot == nil {
		recon.Notes = fmt.Sprintf("no billing snapshot for request %s: %v", requestID, err)
		return recon
	}
	recon.PricingVersion = snapshot.PricingVersion
	recon.ModelFallback = snapshot.ModelFallback
	// §14.3：从同一请求冻结的 UsageBreakdown 派生证据质量分级。来源独立
	// 于账本与扣款，非 VERIFIED 时禁止把计费维度当作完整核验通过。
	recon.UsageQuality = string(usageQualityFromFrozenSnapshot(snapshot))
	// P0-11：账单维度必须与请求实际命中的价格条件一致。探针未声明完整
	// 维度时 VerifyBillingDimensions 返回 EVIDENCE_UNVERIFIED，不冒充通过。
	if cfg.PricingDimensions != nil {
		recon.DimensionVerification = model.VerifyBillingDimensions(*snapshot, *cfg.PricingDimensions)
	} else {
		recon.DimensionVerification = model.BillingDimensionGuardResult{
			Status: model.PricingCompareEvidenceUnverified,
			Reason: "probe did not declare price conditions",
		}
	}
	// Expose the cache dimensions that the upstream's OpenAI-compatible
	// prompt_tokens folds into one number. These come from the frozen voucher,
	// not from the probe response, so they describe this exact settlement.
	recon.CacheReadTokens, recon.CacheCreationTokens = cacheDimensionsFromUsage(snapshot.UsageBreakdown)
	if model.DB != nil {
		costRows, _ = model.ListBillingCostBreakdowns(requestID, "", cfg.Model)
		for _, row := range costRows {
			amount, _ := row.AmountUSD.Decimal().Float64()
			if amount > 0 {
				recon.ActualCostUSD += amount
			}
		}
		recon.CostVerified = len(costRows) > 0
		invoiceChannelID := snapshot.ChannelId
		if invoiceChannelID <= 0 {
			invoiceChannelID = cfg.ChannelID
		}
		invoiceRow, invoice, matched := supplierInvoiceEvidenceForRequest(invoiceChannelID, requestID)
		invoiceMatched = matched
		if matched {
			invoiceID = invoice.Id
			// 同一 request id 的真实发票行 → §4.6 三对账关系进入监测报告。
			recon.CostVerification = costVerificationFromMonitorEvidence(
				requestID, snapshot, costRows, invoiceRow, invoice,
			)
		}
	}
	// A pending / failed snapshot did not settle a real charge. Comparing it
	// would turn a non-event into a false MATCH.
	if snapshot.SettleStatus != model.BillingSnapshotStatusSettled {
		recon.Notes = fmt.Sprintf("billing snapshot for request %s is not settled (status=%q)", requestID, snapshot.SettleStatus)
		return recon
	}
	recon.UterActualQuota = int(snapshot.SettledQuota)

	// A frozen voucher explicitly marked inconsistent is not a valid billing
	// basis. Do not let an expression recomputation turn contradictory cache
	// totals/splits into a MATCH, even when the arithmetic happens to agree.
	if frozenUsageHasInconsistency(snapshot) {
		recon.Status = BillingReconUnverified
		recon.Match = false
		recon.Derivation = BillingDerivationUnverified
		recon.Notes = "USAGE_INCONSISTENT: frozen usage contains contradictory token dimensions"
		return recon
	}

	// The log marker is only a compatibility source for historical vouchers
	// written before UsageSemantic existed. A frozen field always wins.
	legacyUsageSemantic, _ := model.GetUsageSemanticByRequest(requestID)

	// Recompute the theoretical quota from the SAME voucher: its frozen
	// expression + group ratio + quota-per-unit + usage semantic, applied to
	// the usage recorded on that voucher. This is a genuine same-request
	// reconciliation.
	theoretical := theoreticalQuotaDetailedWithSemantic(snapshot, legacyUsageSemantic)
	recon.Derivation = theoretical.derivation
	if !theoretical.ok || theoretical.derivation != BillingDerivationIndependent {
		reason := theoretical.reason
		if reason == "" {
			reason = "theoretical quota is not independently recomputable"
		}
		recon.Notes = fmt.Sprintf("theoretical quota unavailable from frozen snapshot for request %s: %s", requestID, reason)
		return recon
	}
	recon.TheoreticalQuota = theoretical.quota
	// The voucher must describe a billable request. Zero usage or zero charge
	// cannot be reconciled into a meaningful MATCH (see withinTolerance).
	if prompt <= 0 && completion <= 0 {
		recon.Notes = fmt.Sprintf("Uter request %s reported no billable usage", requestID)
		return recon
	}
	// 同一请求的响应 usage 必须与冻结凭证的 usage 逐维一致。只比较金额会让
	// 两份不同 usage 碰巧算出同一个理论值时被误判为 MATCH。
	// 冻结凭证沿用结算时的 token 口径（Claude 语义下 prompt 只记非缓存基础
	// 输入，cache 另记两维），而探针响应始终上报聚合输入，因此必须先按日志
	// 记录的口径归一化再比较，否则带 cache 的请求会被永久误判为不一致。
	usageSemantic := frozenUsageSemantic(snapshot, legacyUsageSemantic)
	if mismatch := responseUsageMismatch(snapshot.UsageBreakdown, prompt, completion, usageSemantic); mismatch != "" {
		recon.Status = BillingReconMismatched
		recon.Match = false
		recon.Notes = "USAGE_MISMATCH: " + mismatch
		return recon
	}
	// A numerically matching total is not a full billing verification when the
	// frozen usage itself is missing, estimated, invalid or only partially
	// understood. Keep the amount comparison visible, but never emit MATCH/PASS
	// until the usage evidence quality is VERIFIED.
	if blockBillingMatchOnUsageQuality(&recon) {
		return recon
	}
	recon.QuotaDelta = recon.UterActualQuota - recon.TheoreticalQuota
	recon.Match = withinTolerance(recon.UterActualQuota, recon.TheoreticalQuota)
	if recon.Match {
		recon.Status = BillingReconMatched
		recon.Notes = "Uter deduction matches quota recomputed from the same request snapshot (5% tolerance)"
	} else {
		recon.Status = BillingReconMismatched
		recon.Notes = fmt.Sprintf("Uter deduction differs from same-request theoretical quota by %d (investigate)", recon.QuotaDelta)
	}
	// 最终否决闸门：金额对得上不等于卖对了模型。若本次真实请求的响应模型
	// 与请求/上游模型不一致，说明上游交付了替身模型，按原价对账会把替身当成
	// 用户购买的模型确认收款。这里 fail-closed 降级为 unverified，让运营在
	// 对账时看到真实差异，而不是拿到一个虚假的 MATCH。
	if fact, ok := model.GetResponseModelFactByRequest(requestID); ok {
		recon = rejectSubstitutedModel(recon, fact)
	}
	return recon
}

// blockBillingMatchOnUsageQuality prevents incomplete frozen usage from
// being promoted to a full billing PASS merely because the total quota happens
// to match. It leaves the computed amounts intact for operator review.
func blockBillingMatchOnUsageQuality(recon *BillingReconciliation) bool {
	if recon == nil {
		return true
	}
	quality := relaydto.UsageQuality(strings.TrimSpace(recon.UsageQuality))
	if !relaydto.UsageQualityBlocksPass(quality) {
		return false
	}
	recon.Status = BillingReconUnverified
	recon.Match = false
	recon.Derivation = BillingDerivationUnverified
	recon.Notes = fmt.Sprintf(
		"USAGE_QUALITY_BLOCKED: frozen usage quality %q is not sufficient for a full billing match",
		quality,
	)
	return true
}

// rejectSubstitutedModel is the pure final gate for upstream model substitution.
// It is intentionally side-effect free so every classification can be unit
// tested without a log database. A compatible observation is a no-op; only a
// proven substitution downgrades a would-be MATCH to unverified.
func rejectSubstitutedModel(recon BillingReconciliation, fact model.ResponseModelFact) BillingReconciliation {
	if !model.ResponseModelSubstituted(fact) {
		return recon
	}
	recon.Status = BillingReconUnverified
	recon.Match = false
	recon.Notes = fmt.Sprintf(
		"MODEL_SUBSTITUTED: upstream returned %q for requested %q (upstream target %q); charge cannot be reconciled as the sold model",
		fact.ReturnedModel, fact.RequestedModel, fact.UpstreamModel)
	return recon
}

// frozenUsageNumber reads the first present usage alias. A present zero is
// authoritative and must not be replaced by a later alias.
func frozenUsageNumber(usage map[string]any, keys ...string) float64 {
	for _, key := range keys {
		if _, ok := usage[key]; ok {
			return usageNumber(usage, key)
		}
	}
	return 0
}

// frozenUsageHasInconsistency reports a contradiction already detected by
// the settlement path. Such a voucher is evidence of a bad usage snapshot, not
// a valid basis for a successful monitor reconciliation.
func frozenUsageHasInconsistency(snapshot *model.BillingPriceSnapshot) bool {
	if snapshot == nil {
		return false
	}
	usage := map[string]any{}
	if strings.TrimSpace(snapshot.UsageBreakdown) == "" || common.UnmarshalJsonStr(snapshot.UsageBreakdown, &usage) != nil {
		return false
	}
	if inconsistent, ok := usage["usage_inconsistent"].(bool); (ok && inconsistent) || usageHasInvalidDimensionValues(usage) {
		return true
	}
	semantic := frozenUsageSemantic(snapshot, "")
	cacheWrite := frozenUsageNumber(usage, "cache_creation_tokens", "cache_write_tokens")
	cacheWriteSplit := frozenUsageNumber(usage, "cache_creation_5m_tokens") +
		frozenUsageNumber(usage, "cache_creation_1h_tokens", "cc1h") +
		frozenUsageNumber(usage, "cache_creation_12h_tokens", "cc12h")
	if cacheWrite > 0 && cacheWriteSplit > cacheWrite {
		return true
	}
	if (semantic == model.UsageSemanticAnthropic && frozenUsageNumber(usage, "cache_creation_12h_tokens", "cc12h") != 0) ||
		(semantic != "" && semantic != model.UsageSemanticAnthropic &&
			(frozenUsageNumber(usage, "cache_creation_1h_tokens", "cc1h") != 0 ||
				frozenUsageNumber(usage, "cache_creation_5m_tokens") != 0)) {
		return true
	}
	imageCache := frozenUsageNumber(usage, "image_cache_tokens", "img_cr")
	if imageCache > 0 && semantic == model.UsageSemanticAnthropic {
		return true
	}
	if semantic != model.UsageSemanticAnthropic &&
		(imageCache > frozenUsageNumber(usage, "cache_read_tokens", "cached_tokens") ||
			imageCache > frozenUsageNumber(usage, "image_tokens", "input_image_tokens")) {
		return true
	}
	return false
}

// cacheDimensionsFromUsage reads the cache dimensions from a frozen usage
// breakdown. Missing or unreadable dimensions yield zero; the caller must not
// treat zero as proof that no cache was used, only as "not recorded".
func cacheDimensionsFromUsage(usageBreakdown string) (read, creation int) {
	usage := map[string]any{}
	if common.UnmarshalJsonStr(usageBreakdown, &usage) != nil {
		return 0, 0
	}
	if value, ok := usageAmount(usage, "cache_read_tokens", "cache_read_input_tokens"); ok {
		read = int(value)
	}
	if value, ok := usageAmount(usage, "cache_creation_tokens", "cache_creation_input_tokens"); ok {
		creation = int(value)
	}
	return read, creation
}

// usageQualityFromFrozenSnapshot 把同一请求冻结的 UsageBreakdown 映射为
// BillingUsage 并分类。冻结凭证明示来自服务端结算，因此 Source 记为
// frozen_settlement_voucher；各维度沿用 tokenParamsFromUsage 的同一套键，
// 不引入第二套口径。Estimated 只在凭证显式标记时为 true，绝不猜测。
func usageQualityFromFrozenSnapshot(snapshot *model.BillingPriceSnapshot) relaydto.UsageQuality {
	if snapshot == nil || strings.TrimSpace(snapshot.UsageBreakdown) == "" {
		return relaydto.UsageQualityMissing
	}
	usage := map[string]any{}
	if common.UnmarshalJsonStr(snapshot.UsageBreakdown, &usage) != nil || len(usage) == 0 {
		return relaydto.UsageQualityMissing
	}
	num := func(keys ...string) int {
		value, ok := usageAmount(usage, keys...)
		if !ok || value < 0 {
			return 0
		}
		return int(value)
	}
	canonical := &relaydto.Usage{
		PromptTokens:     num("prompt_tokens", "input_tokens", "text_input_tokens"),
		CompletionTokens: num("completion_tokens", "output_tokens", "text_output_tokens"),
		TotalTokens:      num("total_tokens"),
		InputTokens:      num("input_tokens"),
		OutputTokens:     num("output_tokens"),
	}
	canonical.PromptTokensDetails = relaydto.InputTokenDetails{
		CachedTokens:         num("cached_tokens", "cache_read_tokens"),
		CachedCreationTokens: num("cache_creation_tokens", "cache_write_tokens", "cc"),
		TextTokens:           num("text_input_tokens"),
		ImageTokens:          num("image_tokens", "input_image_tokens"),
		AudioTokens:          num("audio_input_tokens"),
	}
	canonical.CompletionTokenDetails = relaydto.OutputTokenDetails{
		ReasoningTokens: num("reasoning_tokens", "reasoning_output_tokens"),
		TextTokens:      num("text_output_tokens"),
		ImageTokens:     num("image_output_tokens"),
		AudioTokens:     num("audio_output_tokens"),
	}
	// 负值必须原样落到分类器中判 INVALID，不能在 num() 里被清零掩盖。
	for _, keys := range [][]string{
		{"prompt_tokens"}, {"completion_tokens"}, {"total_tokens"},
		{"cached_tokens"}, {"cache_read_tokens"}, {"cache_creation_tokens"},
	} {
		if value, ok := usageAmount(usage, keys...); ok && value < 0 {
			// 构造一个最小的负 usage 方言，交给 ClassifyUsageQuality 判 INVALID。
			negative := &relaydto.Usage{}
			switch keys[0] {
			case "prompt_tokens":
				negative.PromptTokens = int(value)
			case "completion_tokens":
				negative.CompletionTokens = int(value)
			case "total_tokens":
				negative.TotalTokens = int(value)
			case "cached_tokens", "cache_read_tokens":
				negative.PromptTokens = 1
				negative.PromptTokensDetails.CachedTokens = int(value)
			case "cache_creation_tokens":
				negative.PromptTokens = 1
				negative.PromptTokensDetails.CachedCreationTokens = int(value)
			}
			return relaydto.ClassifyUsageQuality(relaydto.NewOpenAIChatBillingUsage(negative))
		}
	}
	estimated, _ := usage["estimated"].(bool)
	billingUsage := relaydto.NewOpenAIChatBillingUsage(canonical)
	if billingUsage == nil {
		// usage map 非空但没有任何可识别 token 维度：部分证据，绝不冒充完整。
		return relaydto.UsageQualityPartial
	}
	billingUsage.Source = "frozen_settlement_voucher"
	billingUsage.Estimated = estimated
	return relaydto.ClassifyUsageQuality(billingUsage)
}

// theoreticalQuotaFromSnapshot recomputes the charge using only the immutable
// voucher frozen at settlement time. It reconstructs TokenParams from the
// voucher's own UsageBreakdown (the same request) and applies the voucher's
// frozen pricing — either the executable billing expression (tiered_expr
// channels) or the frozen per-1M-token multiplier contract (Uter.api / Uter
// Route channels, whose BillingExpression is empty by construction) — plus the
// group ratio and quota-per-unit. Returns ok=false when any prerequisite is
// missing or the price cannot be evaluated — callers must treat that as
// "unverified", never as a zero-charge match.
func theoreticalQuotaFromSnapshot(snapshot *model.BillingPriceSnapshot) (int, bool) {
	result := theoreticalQuotaDetailed(snapshot)
	return result.quota, result.ok
}

// frozenUsageSemantic 返回凭证冻结的 token 语义。新凭证必须使用冻结字段；
// 只有历史空值才使用同请求日志记录或调用方传入的兼容值，绝不按渠道类型猜测。
func frozenUsageSemantic(snapshot *model.BillingPriceSnapshot, fallback string) string {
	if snapshot != nil {
		if semantic := strings.ToLower(strings.TrimSpace(snapshot.UsageSemantic)); semantic != "" {
			return semantic
		}
		if strings.TrimSpace(snapshot.UsageBreakdown) != "" {
			usage := map[string]any{}
			if err := common.UnmarshalJsonStr(snapshot.UsageBreakdown, &usage); err == nil {
				if raw, ok := usage["usage_semantic"].(string); ok {
					if semantic := strings.ToLower(strings.TrimSpace(raw)); semantic != "" {
						return semantic
					}
				}
			}
		}
	}
	return strings.ToLower(strings.TrimSpace(fallback))
}

// theoreticalQuotaFromRatioContract recomputes a multiplier-priced charge from
// the frozen PriceContract, replicating service/text_quota.go's non-UsePrice
// ratio branch exactly so the result is comparable to the settled quota:
//
//	quota = round((P + CR*cacheRatio + CW*createCacheRatio + C*completionRatio) * modelRatio * groupRatio)
//
// P must be in the same convention the settlement used. Claude (anthropic)
// semantics report prompt_tokens without cache, so P is the base directly;
// aggregate (OpenAI/Gemini) semantics fold cache into prompt_tokens, so the
// frozen cache dimensions are subtracted before applying their own ratios.
// The semantic comes from the frozen voucher; a missing semantic fails closed.
type frozenRatioPricingContract struct {
	ModelRatio            float64
	ModelPrice            float64
	UsePrice              bool
	CompletionRatio       *float64
	CacheRatio            *float64
	CreateCacheRatio      *float64
	CacheCreationRatio5m  *float64
	CacheCreationRatio1h  *float64
	CacheCreationRatio12h *float64
	ImageRatio            *float64
	AudioRatio            *float64
	AudioCompletionRatio  *float64
}

// decodeFrozenRatioPricingContract accepts the production snake_case contract
// and legacy CamelCase snapshots. ChannelBillingPricing has no JSON tags, so
// unmarshalling snake_case into it silently zeroes every multiplier.
func decodeFrozenRatioPricingContract(raw string) (frozenRatioPricingContract, error) {
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return frozenRatioPricingContract{}, err
	}
	readFloat := func(keys ...string) (*float64, error) {
		for _, key := range keys {
			value, ok := fields[key]
			if !ok || string(value) == "null" {
				continue
			}
			var number float64
			if err := json.Unmarshal(value, &number); err != nil {
				return nil, err
			}
			return &number, nil
		}
		return nil, nil
	}
	readBool := func(keys ...string) (bool, error) {
		for _, key := range keys {
			value, ok := fields[key]
			if !ok || string(value) == "null" {
				continue
			}
			var flag bool
			if err := json.Unmarshal(value, &flag); err != nil {
				return false, err
			}
			return flag, nil
		}
		return false, nil
	}
	var pricing frozenRatioPricingContract
	if value, err := readFloat("model_ratio", "ModelRatio"); err != nil {
		return pricing, err
	} else if value != nil {
		pricing.ModelRatio = *value
	}
	if value, err := readFloat("model_price", "ModelPrice"); err != nil {
		return pricing, err
	} else if value != nil {
		pricing.ModelPrice = *value
	}
	var err error
	if pricing.CompletionRatio, err = readFloat("completion_ratio", "CompletionRatio"); err != nil {
		return pricing, err
	}
	if pricing.CacheRatio, err = readFloat("cache_ratio", "CacheRatio"); err != nil {
		return pricing, err
	}
	if pricing.CreateCacheRatio, err = readFloat("cache_creation_ratio", "create_cache_ratio", "CreateCacheRatio"); err != nil {
		return pricing, err
	}
	if pricing.CacheCreationRatio5m, err = readFloat("cache_creation_ratio_5m", "CacheCreationRatio5m", "CacheCreation5mRatio"); err != nil {
		return pricing, err
	}
	if pricing.CacheCreationRatio1h, err = readFloat("cache_creation_ratio_1h", "CacheCreationRatio1h", "CacheCreation1hRatio"); err != nil {
		return pricing, err
	}
	if pricing.CacheCreationRatio12h, err = readFloat("cache_creation_ratio_12h", "CacheCreationRatio12h", "CacheCreation12hRatio"); err != nil {
		return pricing, err
	}
	if pricing.ImageRatio, err = readFloat("image_ratio", "ImageRatio"); err != nil {
		return pricing, err
	}
	if pricing.AudioRatio, err = readFloat("audio_ratio", "AudioRatio"); err != nil {
		return pricing, err
	}
	if pricing.AudioCompletionRatio, err = readFloat("audio_completion_ratio", "AudioCompletionRatio"); err != nil {
		return pricing, err
	}
	if pricing.UsePrice, err = readBool("use_price", "UsePrice"); err != nil {
		return pricing, err
	}
	return pricing, nil
}

// theoreticalQuotaFromRatioContract independently replays the frozen ratio
// contract, including provider-specific cache TTL prices. Split cache writes
// are subsets of the aggregate and must be weighted exactly once.
func theoreticalQuotaFromRatioContract(snapshot *model.BillingPriceSnapshot, params billingexpr.TokenParams, semantic string, usage map[string]any) (int, bool) {
	contract := strings.TrimSpace(snapshot.PriceContract)
	if contract == "" {
		return 0, false
	}
	pricing, err := decodeFrozenRatioPricingContract(contract)
	if err != nil {
		return 0, false
	}
	groupRatio := decimal.NewFromFloat(snapshot.GroupRatio)
	if snapshot.GroupRatio == 0 {
		groupRatio = decimal.NewFromInt(1)
	}
	if pricing.UsePrice {
		quotaPerUnit := decimal.NewFromFloat(snapshot.QuotaPerUnit)
		if snapshot.QuotaPerUnit <= 0 {
			quotaPerUnit = decimal.NewFromFloat(common.QuotaPerUnit)
		}
		value := decimal.NewFromFloat(pricing.ModelPrice).Mul(quotaPerUnit).Mul(groupRatio)
		return quotaFromDecimal(value)
	}
	if pricing.ModelRatio <= 0 {
		return 0, false
	}
	if params.P < 0 || params.C < 0 || params.CR < 0 ||
		params.CC < 0 || params.CC1h < 0 || params.CC12h < 0 ||
		params.Img < 0 || params.AI < 0 || params.AO < 0 {
		return 0, false
	}
	if params.P <= 0 && params.C <= 0 && params.CR <= 0 &&
		params.CC <= 0 && params.CC1h <= 0 && params.CC12h <= 0 {
		return 0, false
	}
	semantic = strings.ToLower(strings.TrimSpace(semantic))
	if semantic == "" {
		return 0, false
	}
	cacheWriteTotal := params.CC
	splitTotal := params.CC1h + params.CC12h
	if cacheWriteTotal == 0 && splitTotal > 0 {
		cacheWriteTotal = splitTotal
	}
	if cacheWriteTotal > 0 && splitTotal > cacheWriteTotal {
		return 0, false
	}
	if semantic == model.UsageSemanticAnthropic && params.CC12h != 0 {
		return 0, false
	}
	if semantic != model.UsageSemanticAnthropic && params.CC1h != 0 {
		return 0, false
	}

	modelRatio := decimal.NewFromFloat(pricing.ModelRatio)
	completionRatio := ratioOrDefault(pricing.CompletionRatio)
	cacheRatio := ratioOrDefault(pricing.CacheRatio)
	createCacheRatio := ratioOrDefault(pricing.CreateCacheRatio)

	baseTokens := params.P
	if semantic != model.UsageSemanticAnthropic {
		// Aggregate conventions include cache in prompt_tokens. The gateway
		// removes the aggregate cache total before applying the two write rates.
		includedCache := params.CR + cacheWriteTotal
		if includedCache > 0 {
			if baseTokens+1e-6 < includedCache {
				return 0, false
			}
			baseTokens -= includedCache
		}
	}
	// The ratio contract freezes ImageRatio, so input images can be
	// recomputed independently. Audio input is settled from an external
	// per-model price that is not frozen in PriceContract; fail closed instead
	// of silently pricing it as ordinary text.
	if params.AI > 0 || params.AO > 0 || usageNumber(usage, "image_output_tokens") > 0 {
		return 0, false
	}
	imageQuota := decimal.Zero
	if params.Img > 0 {
		if pricing.ImageRatio == nil {
			return 0, false
		}
		baseTokens -= params.Img
		if baseTokens < 0 {
			baseTokens = 0
		}
		imageQuota = decimal.NewFromFloat(params.Img).Mul(decimal.NewFromFloat(*pricing.ImageRatio))
	}
	cacheWrite := decimal.Zero
	if semantic == model.UsageSemanticAnthropic {
		cache5m := usageNumber(usage, "cache_creation_5m_tokens")
		cache1h := params.CC1h
		if cache5m < 0 || cache1h < 0 || cache5m+cache1h > cacheWriteTotal {
			return 0, false
		}
		remaining := cacheWriteTotal - cache5m - cache1h
		cacheWrite = decimal.NewFromFloat(remaining).Mul(createCacheRatio)
		if cache5m > 0 {
			if pricing.CacheCreationRatio5m == nil {
				return 0, false
			}
			cacheWrite = cacheWrite.Add(decimal.NewFromFloat(cache5m).Mul(decimal.NewFromFloat(*pricing.CacheCreationRatio5m)))
		}
		if cache1h > 0 {
			if pricing.CacheCreationRatio1h == nil {
				return 0, false
			}
			cacheWrite = cacheWrite.Add(decimal.NewFromFloat(cache1h).Mul(decimal.NewFromFloat(*pricing.CacheCreationRatio1h)))
		}
	} else {
		if usageNumber(usage, "cache_creation_5m_tokens") > 0 {
			return 0, false
		}
		cache12h := params.CC12h
		if cache12h > 0 && pricing.CacheCreationRatio12h == nil {
			return 0, false
		}
		remaining := cacheWriteTotal - cache12h
		if remaining < 0 {
			return 0, false
		}
		cacheWrite = decimal.NewFromFloat(remaining).Mul(createCacheRatio)
		if cache12h > 0 {
			cacheWrite = cacheWrite.Add(decimal.NewFromFloat(cache12h).Mul(decimal.NewFromFloat(*pricing.CacheCreationRatio12h)))
		}
	}
	base := decimal.NewFromFloat(baseTokens)
	cacheRead := decimal.NewFromFloat(params.CR).Mul(cacheRatio)
	completion := decimal.NewFromFloat(params.C).Mul(completionRatio)
	total := base.Add(cacheRead).Add(cacheWrite).Add(imageQuota).Add(completion).Mul(modelRatio).Mul(groupRatio)
	quota, _ := common.QuotaFromDecimalChecked(total)
	if quota <= 0 {
		quota = 1
	}
	return quota, true
}

// ratioOrDefault mirrors the gateway: a nil ratio means "use 1.0" at this
// layer (the effective ratio was already resolved into the frozen contract).
func ratioOrDefault(ratio *float64) decimal.Decimal {
	if ratio == nil {
		return decimal.NewFromInt(1)
	}
	return decimal.NewFromFloat(*ratio)
}

// quotaFromDecimal rounds to the nearest quota (matching
// common.QuotaFromDecimalChecked) and applies the gateway's "non-zero ratio
// never bills 0" floor of 1.
func quotaFromDecimal(value decimal.Decimal) (int, bool) {
	quota, _ := common.QuotaFromDecimalChecked(value)
	if quota <= 0 {
		return 0, false
	}
	return quota, true
}

// tokenParamsFromUsage maps a snapshot UsageBreakdown onto billing dimensions.
// Keys mirror what the relay records in BillingUsageBreakdown (quota.go) and
// the supplier-invoice reconciler (upstream_billing_samples.go).
func tokenParamsFromUsage(usage map[string]any) billingexpr.TokenParams {
	num := func(keys ...string) float64 {
		value, ok := usageAmount(usage, keys...)
		if !ok {
			return 0
		}
		return value
	}
	p := num("prompt_tokens", "input_tokens", "text_input_tokens")
	c := num("completion_tokens", "output_tokens", "text_output_tokens")
	cr := num("cached_tokens", "cache_read_tokens")
	cc := num("cache_creation_tokens", "cache_write_tokens", "cc")
	cc5m := num("cache_creation_5m_tokens")
	cc1h := num("cache_creation_1h_tokens", "cc1h")
	cc12h := num("cache_creation_12h_tokens", "cc12h")
	if split := cc5m + cc1h + cc12h; cc == 0 && split > 0 {
		cc = split
	}
	img := num("image_tokens", "input_image_tokens")
	ai := num("audio_input_tokens")
	ao := num("audio_output_tokens")
	rt := num("reasoning_tokens", "reasoning_output_tokens")
	// Len is the number of unique input tokens used for tier selection.
	// Aggregate (non-Claude) prompt_tokens already includes cache; Claude prompt_tokens
	// excludes cache, so add its cache-read and aggregate cache-creation totals once.
	// The 1h/12h fields are subsets of cache_creation_tokens, never extra tokens.
	length := p
	semantic, _ := usage["usage_semantic"].(string)
	if strings.EqualFold(strings.TrimSpace(semantic), model.UsageSemanticAnthropic) {
		length += cr + cc
	}
	if length <= 0 {
		length = num("total_tokens")
	}
	return billingexpr.TokenParams{
		P: p, C: c, Len: length, CR: cr, CC: cc, CC1h: cc1h, CC12h: cc12h,
		Img: img, AI: ai, AO: ao, RT: rt,
	}
}

// responseUsageMismatch compares the Uter response's prompt/completion with
// the same request's frozen UsageBreakdown. Applies to the token dimensions
// available on the probe response; a missing or invalid voucher dimension is
// a mismatch, never an assumed agreement.
//
// The two sides do not share a token convention by default: the frozen
// breakdown records the settlement convention (Claude semantic keeps the
// non-cached base input in prompt_tokens and reports cache read/creation
// separately), while the probe response always reports aggregate input with
// cache already folded in. Comparing them raw makes every cache-bearing request
// look inconsistent even when the charge is exactly right, so the frozen prompt
// count is normalised into the response convention first.
func responseUsageMismatch(usageBreakdown string, prompt, completion int, semantic string) string {
	usage := map[string]any{}
	if common.UnmarshalJsonStr(usageBreakdown, &usage) != nil || len(usage) == 0 {
		return "frozen usage is missing or unreadable"
	}
	frozenPrompt, okP := usageAmount(usage, "prompt_tokens", "input_tokens")
	frozenCompletion, okC := usageAmount(usage, "completion_tokens", "output_tokens")
	if !okP || !okC {
		return "frozen usage lacks prompt/completion dimensions"
	}
	if detail := promptUsageMismatch(usage, frozenPrompt, prompt, semantic); detail != "" {
		return detail
	}
	if math.Abs(frozenCompletion-float64(completion)) > 1 {
		return fmt.Sprintf("completion tokens: response %d, frozen %.0f", completion, frozenCompletion)
	}
	return ""
}

// promptUsageMismatch compares the response's aggregate input count against the
// frozen prompt count expressed in every convention the frozen voucher can
// legitimately mean. When the settlement log recorded the convention, only that
// convention is accepted. When the marker is unavailable the two readings are
// both accepted, because an unrecorded marker is missing observation rather than
// evidence of a wrong charge — the amount reconciliation stays independent.
func promptUsageMismatch(usage map[string]any, frozenPrompt float64, prompt int, semantic string) string {
	cacheRead, _ := usageAmount(usage, "cache_read_tokens", "cache_read_input_tokens")
	cacheCreation, _ := usageAmount(usage, "cache_creation_tokens", "cache_creation_input_tokens")
	aggregate := frozenPrompt + cacheRead + cacheCreation
	candidates := []float64{frozenPrompt}
	switch semantic {
	case model.UsageSemanticAnthropic:
		candidates = []float64{aggregate}
	case "":
		if aggregate != frozenPrompt {
			candidates = append(candidates, aggregate)
		}
	}
	for _, candidate := range candidates {
		if math.Abs(candidate-float64(prompt)) <= 1 {
			return ""
		}
	}
	return fmt.Sprintf("prompt tokens: response %d, frozen %s (semantic %q)",
		prompt, formatPromptCandidates(candidates), semantic)
}

// formatPromptCandidates renders the accepted frozen prompt readings so an
// operator can see which convention was expected without reading the voucher.
func formatPromptCandidates(candidates []float64) string {
	parts := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		parts = append(parts, strconv.FormatFloat(candidate, 'f', -1, 64))
	}
	return strings.Join(parts, " or ")
}

// frozenUsageVoucherConsistent 判断同一请求的冻结用量凭证是否自洽：Uter 网关
// 响应体的 usage 必须能按冻结语义归一化回快照的 UsageBreakdown。
//
// 这里刻意不再把「直连探针」与「经 Uter 计费腿」当成同一次请求比较：它们是两条
// 独立付费调用，提示词、max_tokens 和模型随机性都不同（2026-12-06 实测 direct
// completion=8、gateway completion=3）。把它们逐维相等作为门禁会把正确扣费误判
// 成 UNVERIFIED。直连 usage 只用于膨胀审计；收入与成本配对只认 Uter 同请求
// 快照与真实结算，响应 usage 与冻结凭证的一致性已在 reconcileBilling 中强制。
func frozenUsageVoucherConsistent(recon BillingReconciliation, snapshot *model.BillingPriceSnapshot) bool {
	if recon.UpstreamPrompt <= 0 || recon.UpstreamComplete <= 0 {
		return false
	}
	if snapshot == nil || strings.TrimSpace(snapshot.UsageBreakdown) == "" {
		return false
	}
	return responseUsageMismatch(
		snapshot.UsageBreakdown,
		recon.UterPrompt,
		recon.UterComplete,
		frozenUsageSemantic(snapshot, ""),
	) == ""
}

// 审计 F16 观察项：金额对账容差此前内联在 withinTolerance 中，方案 §12 未登记
// 该数值。提取为具名治理常量，便于集中审阅；数值与语义完全不变。
const (
	billingToleranceDivisor  = 20 // 5% 相对容差：theoretical / 20
	billingToleranceAbsQuota = 1  // 绝对兜底 1 quota，避免小额理论值被四舍五入误判
)

// withinTolerance allows a 5% rounding/buffer variance between the real
// settled quota and a theoretical value recomputed from the same request.
// A missing or non-positive theoretical value is NOT a free charge — it means
// there was no valid billing basis, so it can never produce a MATCH. This is
// the fail-closed rule that prevents "no price ⇒ matched at zero".
func withinTolerance(actual, theoretical int) bool {
	if theoretical <= 0 {
		return false
	}
	if actual <= 0 {
		return false
	}
	diff := actual - theoretical
	if diff < 0 {
		diff = -diff
	}
	return diff <= theoretical/billingToleranceDivisor+billingToleranceAbsQuota
}

// newBillingVerificationChain returns the explicit fail-closed four-level state.
// Every level starts unverified with a reason; there is no implicit success.
func newBillingVerificationChain() BillingVerificationChain {
	return BillingVerificationChain{
		UpstreamUsage: BillingVerificationLevel{
			Status: BillingVerifyUpstreamUsageUnverified,
			Reason: "no same-request Uter settlement voucher",
		},
		UterSettlement: BillingVerificationLevel{
			Status: BillingVerifyUterSettlementUnverified,
			Reason: "no settled Uter deduction voucher",
		},
		PurchaseCost: BillingVerificationLevel{
			Status: BillingVerifyPurchaseCostUnverified,
			Reason: "no verified frozen purchase cost for this request",
		},
		SupplierInvoice: BillingVerificationLevel{
			Status: BillingVerifySupplierInvoiceUnreconciled,
			Reason: "no matched supplier invoice line for this request",
		},
	}
}

// buildBillingVerificationChain derives the four public verification levels from
// immutable vouchers only. It is intentionally pure so every failure mode can be
// tested without network or database fixtures.
func buildBillingVerificationChain(
	recon BillingReconciliation,
	snapshot *model.BillingPriceSnapshot,
	costRows []model.BillingCostBreakdown,
	invoiceMatched bool,
) BillingVerificationChain {
	chain := newBillingVerificationChain()
	if snapshot != nil {
		chain.PricingVersion = snapshot.PricingVersion
		chain.PurchaseVersion = snapshot.PurchaseVersion
	}
	if recon.Mode != "full_chain" || snapshot == nil {
		return chain
	}

	if recon.UpstreamPrompt <= 0 || recon.UpstreamComplete <= 0 {
		chain.UpstreamUsage.Reason = "upstream usage lacks positive prompt/completion evidence"
	} else if !recon.Match || recon.Status != BillingReconMatched {
		chain.UpstreamUsage.Reason = "upstream usage was not reconciled with the settled Uter request"
	} else if !frozenUsageVoucherConsistent(recon, snapshot) {
		chain.UpstreamUsage.Reason = "upstream usage differs from the settled Uter request usage"
	} else {
		chain.UpstreamUsage = BillingVerificationLevel{
			Status:     BillingVerifyUpstreamUsageVerified,
			EvidenceID: recon.UterRequestID,
		}
	}

	if snapshot.SettleStatus == model.BillingSnapshotStatusSettled &&
		recon.Match && recon.Status == BillingReconMatched {
		chain.UterSettlement = BillingVerificationLevel{
			Status:     BillingVerifyUterSettlementVerified,
			EvidenceID: recon.UterRequestID,
		}
	}

	if snapshot.PurchaseVerified && len(costRows) > 0 {
		total := 0.0
		usable := true
		for _, row := range costRows {
			amount, _ := row.AmountUSD.Decimal().Float64()
			if !row.Verified || row.Issue != "" || math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
				usable = false
				break
			}
			total += amount
		}
		if usable && total > 0 {
			chain.PurchaseCost = BillingVerificationLevel{
				Status:     BillingVerifyPurchaseCostVerified,
				EvidenceID: snapshot.PurchaseVersion,
			}
		}
	}

	if invoiceMatched {
		chain.SupplierInvoice = BillingVerificationLevel{
			Status: BillingVerifySupplierInvoiceReconciled,
		}
	}

	chain.FullyVerified =
		chain.UpstreamUsage.Status == BillingVerifyUpstreamUsageVerified &&
			chain.UterSettlement.Status == BillingVerifyUterSettlementVerified &&
			chain.PurchaseCost.Status == BillingVerifyPurchaseCostVerified &&
			chain.SupplierInvoice.Status == BillingVerifySupplierInvoiceReconciled
	return chain
}

// supplierInvoiceReconciledForRequest looks up an imported supplier invoice row
// tied to the SAME request id. A MISMATCHED / UNVERIFIED row is not evidence.
func supplierInvoiceReconciledForRequest(channelID int, requestID string) (bool, int64) {
	_, invoice, matched := supplierInvoiceEvidenceForRequest(channelID, requestID)
	if !matched {
		return false, 0
	}
	return true, invoice.Id
}
