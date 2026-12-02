package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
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
func reconcileBilling(ctx context.Context, cfg UpstreamProbeConfig, upstreamPrompt, upstreamComplete, estimate int) BillingReconciliation {
	recon := BillingReconciliation{
		Mode:             "static",
		Status:           BillingReconUnverified,
		UpstreamPrompt:   upstreamPrompt,
		UpstreamComplete: upstreamComplete,
		Notes:            "Uter deduction not verified: no probe token configured (static upstream usage check only)",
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
		recon.Notes = fmt.Sprintf("Uter leg failed: status=%d err=%v", status, err)
		return recon
	}
	recon.Mode = "full_chain"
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
	if model.DB != nil {
		costRows, _ = model.ListBillingCostBreakdowns(requestID, "", cfg.Model)
		invoiceChannelID := snapshot.ChannelId
		if invoiceChannelID <= 0 {
			invoiceChannelID = cfg.ChannelID
		}
		invoiceMatched, invoiceID = supplierInvoiceReconciledForRequest(invoiceChannelID, requestID)
	}
	// A pending / failed snapshot did not settle a real charge. Comparing it
	// would turn a non-event into a false MATCH.
	if snapshot.SettleStatus != model.BillingSnapshotStatusSettled {
		recon.Notes = fmt.Sprintf("billing snapshot for request %s is not settled (status=%q)", requestID, snapshot.SettleStatus)
		return recon
	}
	recon.UterActualQuota = int(snapshot.SettledQuota)

	// Recompute the theoretical quota from the SAME voucher: its frozen
	// expression + group ratio + quota-per-unit, applied to the usage recorded
	// on that voucher. This is a genuine same-request reconciliation.
	theoretical, ok := theoreticalQuotaFromSnapshot(snapshot)
	if !ok {
		recon.Notes = fmt.Sprintf("theoretical quota unavailable from frozen snapshot for request %s", requestID)
		return recon
	}
	recon.TheoreticalQuota = theoretical
	// The voucher must describe a billable request. Zero usage or zero charge
	// cannot be reconciled into a meaningful MATCH (see withinTolerance).
	if prompt <= 0 && completion <= 0 {
		recon.Notes = fmt.Sprintf("Uter request %s reported no billable usage", requestID)
		return recon
	}
	// 同一请求的响应 usage 必须与冻结凭证的 usage 逐维一致。只比较金额会让
	// 两份不同 usage 碰巧算出同一个理论值时被误判为 MATCH。
	if mismatch := responseUsageMismatch(snapshot.UsageBreakdown, prompt, completion); mismatch != "" {
		recon.Status = BillingReconMismatched
		recon.Match = false
		recon.Notes = "USAGE_MISMATCH: " + mismatch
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

// theoreticalQuotaFromSnapshot recomputes the charge using only the immutable
// voucher frozen at settlement time. It reconstructs TokenParams from the
// voucher's own UsageBreakdown (the same request) and applies the voucher's
// frozen expression, group ratio and quota-per-unit. Returns ok=false when any
// prerequisite is missing or the expression cannot be evaluated — callers must
// treat that as "unverified", never as a zero-charge match.
func theoreticalQuotaFromSnapshot(snapshot *model.BillingPriceSnapshot) (int, bool) {
	if snapshot == nil {
		return 0, false
	}
	expr := strings.TrimSpace(snapshot.BillingExpression)
	if expr == "" {
		return 0, false
	}
	usage := map[string]any{}
	if strings.TrimSpace(snapshot.UsageBreakdown) == "" {
		return 0, false
	}
	if err := common.UnmarshalJsonStr(snapshot.UsageBreakdown, &usage); err != nil {
		return 0, false
	}
	params := tokenParamsFromUsage(usage)
	if params.P <= 0 && params.C <= 0 {
		return 0, false
	}
	snap := &billingexpr.BillingSnapshot{
		BillingMode:  snapshot.BillingMode,
		ExprString:   expr,
		ExprHash:     billingexpr.ExprHashString(expr),
		GroupRatio:   snapshot.GroupRatio,
		QuotaPerUnit: snapshot.QuotaPerUnit,
		ExprVersion:  billingexpr.ExprVersion(expr),
	}
	if snap.QuotaPerUnit <= 0 {
		snap.QuotaPerUnit = common.QuotaPerUnit
	}
	result, err := billingexpr.ComputeTieredQuotaWithRequest(snap, params, billingexpr.RequestInputForUsage(usage))
	if err != nil || result.ActualQuotaAfterGroup <= 0 {
		return 0, false
	}
	return result.ActualQuotaAfterGroup, true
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
	cc1h := num("cache_creation_1h_tokens", "cc1h")
	cc12h := num("cache_creation_12h_tokens", "cc12h")
	img := num("image_tokens", "input_image_tokens")
	ai := num("audio_input_tokens")
	ao := num("audio_output_tokens")
	rt := num("reasoning_tokens", "reasoning_output_tokens")
	// Len is the total input context length for tier selection. Non-Claude
	// usage already folds everything into prompt_tokens; adding the separately
	// recorded cache dimensions keeps Claude tier thresholds correct.
	length := p + cr + cc + cc1h + cc12h + img + ai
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
func responseUsageMismatch(usageBreakdown string, prompt, completion int) string {
	usage := map[string]any{}
	if common.UnmarshalJsonStr(usageBreakdown, &usage) != nil || len(usage) == 0 {
		return "frozen usage is missing or unreadable"
	}
	frozenPrompt, okP := usageAmount(usage, "prompt_tokens", "input_tokens")
	frozenCompletion, okC := usageAmount(usage, "completion_tokens", "output_tokens")
	if !okP || !okC {
		return "frozen usage lacks prompt/completion dimensions"
	}
	if math.Abs(frozenPrompt-float64(prompt)) > 1 {
		return fmt.Sprintf("prompt tokens: response %d, frozen %.0f", prompt, frozenPrompt)
	}
	if math.Abs(frozenCompletion-float64(completion)) > 1 {
		return fmt.Sprintf("completion tokens: response %d, frozen %.0f", completion, frozenCompletion)
	}
	return ""
}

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
	return diff <= theoretical/20+1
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
	} else if math.Abs(float64(recon.UpstreamPrompt-recon.UterPrompt)) > 1 ||
		math.Abs(float64(recon.UpstreamComplete-recon.UterComplete)) > 1 {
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
	if model.DB == nil || channelID <= 0 || strings.TrimSpace(requestID) == "" {
		return false, 0
	}
	invoices, err := model.ListUpstreamBillingInvoices(channelID, 100)
	if err != nil {
		return false, 0
	}
	for _, invoice := range invoices {
		for _, row := range rowsFromStoredInvoice(&invoice) {
			if row.RequestId == requestID && row.Status == UpstreamSampleMatched {
				return true, invoice.Id
			}
		}
	}
	return false, 0
}
