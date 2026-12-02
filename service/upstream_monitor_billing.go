package service

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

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
	snapshot, err := model.GetBillingPriceSnapshotByRequest(requestID, cfg.Model)
	if err != nil || snapshot == nil {
		recon.Notes = fmt.Sprintf("no billing snapshot for request %s: %v", requestID, err)
		return recon
	}
	recon.PricingVersion = snapshot.PricingVersion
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
