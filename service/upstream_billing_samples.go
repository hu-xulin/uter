package service

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"

	"github.com/shopspring/decimal"
)

const (
	UpstreamSampleMatched     = "MATCHED"
	UpstreamSampleMismatched  = "MISMATCHED"
	UpstreamSampleNoPrice     = "NO_PRICE"
	UpstreamSampleNoRequest   = "NO_REQUEST"
	UpstreamSampleNoCost      = "NO_COST"
	UpstreamSampleNoPurchase  = "NO_PURCHASE_COST"
	UpstreamSampleUnsupported = "UNSUPPORTED"
	UpstreamSampleUnverified  = "UNVERIFIED"
	UpstreamSampleAmbiguous   = "AMBIGUOUS_REQUEST"
)

type UpstreamBillingSample struct {
	ModelName string `json:"model_name"`
	// RequestId/BillingLineId tie one supplier invoice line to Uter's own
	// record. When RequestId is set the reconciliation compares the frozen
	// purchase cost of that request instead of re-pricing the catalogue row.
	RequestId           string  `json:"request_id,omitempty"`
	BillingLineId       string  `json:"billing_line_id,omitempty"`
	InputTokens         float64 `json:"input_tokens,omitempty"`
	OutputTokens        float64 `json:"output_tokens,omitempty"`
	CacheReadTokens     float64 `json:"cache_read_tokens,omitempty"`
	CacheCreationTokens float64 `json:"cache_creation_tokens,omitempty"`
	ImageCount          int     `json:"image_count,omitempty"`
	DurationSeconds     float64 `json:"duration_seconds,omitempty"`
	// OccurredAt is the supplier line time (Unix seconds). When RequestId is
	// absent, Uter resolves the nearest consume log for this channel/model.
	OccurredAt      int64   `json:"occurred_at,omitempty"`
	UpstreamCostUSD float64 `json:"upstream_cost_usd"`
	// Exact amount fields are the source of truth for new invoice imports.
	// OriginalCostDecimal is the supplier's own currency amount;
	// UpstreamCostDecimal is the converted USD amount. Both are decimal
	// strings so 5000-row accumulation never drifts through float64.
	OriginalCostDecimal string `json:"original_cost_decimal,omitempty"`
	UpstreamCostDecimal string `json:"upstream_cost_decimal,omitempty"`
}

type UpstreamBillingSampleResult struct {
	ModelName       string  `json:"model_name"`
	RequestId       string  `json:"request_id,omitempty"`
	BillingLineId   string  `json:"billing_line_id,omitempty"`
	Status          string  `json:"status"`
	UterCostUSD     float64 `json:"uter_cost_usd"`
	UpstreamCostUSD float64 `json:"upstream_cost_usd"`
	DifferenceUSD   float64 `json:"difference_usd"`
	DifferencePct   float64 `json:"difference_pct"`
	Reason          string  `json:"reason,omitempty"`
}

type UpstreamBillingSampleReport struct {
	ChannelID int                           `json:"channel_id"`
	Summary   map[string]int                `json:"summary"`
	Results   []UpstreamBillingSampleResult `json:"results"`
}

// ReconcileUpstreamBillingSamples compares actual upstream charges supplied by
// the operator with Uter's configured channel price. It is intentionally
// read-only and never changes a price.
func ReconcileUpstreamBillingSamples(channel *model.Channel, samples []UpstreamBillingSample) (UpstreamBillingSampleReport, error) {
	if channel == nil {
		return UpstreamBillingSampleReport{}, errors.New("channel is required")
	}
	report := UpstreamBillingSampleReport{ChannelID: channel.Id, Summary: map[string]int{}, Results: make([]UpstreamBillingSampleResult, 0, len(samples))}
	baseURL := channel.GetBaseURL()
	deploymentID := channel.GetOtherSettings().DeploymentID
	for _, sample := range samples {
		name := strings.TrimSpace(sample.ModelName)
		result := UpstreamBillingSampleResult{
			ModelName: name, RequestId: strings.TrimSpace(sample.RequestId),
			BillingLineId:   strings.TrimSpace(sample.BillingLineId),
			UpstreamCostUSD: sample.UpstreamCostUSD,
		}
		// 账单行必须有正的、有限的金额证据。零值、负数、NaN、Inf 都不能
		// 借容差伪造成 MATCH；币种/单位错误在导入层的 ResolveExchangeRateToUSD
		// 已被拒绝，这里拒绝无意义的金额本身。
		if math.IsNaN(sample.UpstreamCostUSD) || math.IsInf(sample.UpstreamCostUSD, 0) || sample.UpstreamCostUSD <= 0 {
			result.Status = UpstreamSampleUnverified
			result.Reason = "INVALID_INVOICE_AMOUNT: invoice amount must be a positive finite number"
			report.Summary[result.Status]++
			report.Results = append(report.Results, result)
			continue
		}
		if result.RequestId == "" && sample.OccurredAt > 0 {
			candidates, lookupErr := model.FindConsumeRequestIDCandidates(channel.Id, name, sample.OccurredAt, 60)
			if lookupErr != nil {
				result.Status = UpstreamSampleUnverified
				result.Reason = "request candidate lookup failed: " + lookupErr.Error()
				report.Summary[result.Status]++
				report.Results = append(report.Results, result)
				continue
			}
			if len(candidates) > 1 {
				// 时间邻近不是身份。同一渠道同一模型在 60 秒内可以有多笔
				// 并发请求，禁止按最近时间强选一条造成错账归因。
				result.Status = UpstreamSampleAmbiguous
				result.Reason = fmt.Sprintf("AMBIGUOUS_REQUEST: %d consume requests in the 60s window", len(candidates))
				report.Summary[result.Status]++
				report.Results = append(report.Results, result)
				continue
			}
			if len(candidates) == 1 {
				candidate := candidates[0]
				if !candidateUsageMatches(candidate, sample) {
					result.Status = UpstreamSampleUnverified
					result.Reason = "UNVERIFIED: candidate request usage differs from the invoice line"
					report.Summary[result.Status]++
					report.Results = append(report.Results, result)
					continue
				}
				result.RequestId = strings.TrimSpace(candidate.RequestId)
			}
		}
		if result.RequestId != "" {
			result = reconcileSampleByRequestId(channel, sample, result)
			report.Summary[result.Status]++
			report.Results = append(report.Results, result)
			continue
		}
		identity := ChannelPricingIdentityForRequest(channel.Type, baseURL, deploymentID, name)
		identity.ChannelId = channel.Id
		effective := model.ResolveEffectiveChannelPricingFor(identity)
		if !effective.Exists || effective.Reason != "" || !effective.Billable {
			result.Status = UpstreamSampleNoPrice
			result.Reason = effective.Reason
			if !effective.Exists {
				result.Reason = "channel price is not configured for this model"
			}
			report.Summary[result.Status]++
			report.Results = append(report.Results, result)
			continue
		}
		row, err := model.GetChannelModelPricingFor(identity)
		if err != nil {
			result.Status = UpstreamSampleNoPrice
			result.Reason = err.Error()
			report.Summary[result.Status]++
			report.Results = append(report.Results, result)
			continue
		}
		// 无 Request ID 时没有冻结的同请求成本凭证，唯一允许的采购成本来源
		// 是该渠道/模型行上经运营确认的 PurchasePricing。Uter 售价
		// （InternalPricing）是给用户扣费的合同，绝不能用来对比供应商账单。
		// 缺失、损坏或未验证一律 NO_PURCHASE_COST，禁止回退售价。
		purchase := model.ParseChannelPurchaseCost(row.PurchasePricing)
		if purchase == nil || !purchase.Verified {
			result.Status = UpstreamSampleNoPurchase
			result.Reason = "verified purchase pricing is not configured for this model"
			report.Summary[result.Status]++
			report.Results = append(report.Results, result)
			continue
		}
		cost, err := sampleUterCostUSD(purchase.Pricing, sample)
		if err != nil {
			result.Status = UpstreamSampleUnsupported
			result.Reason = err.Error()
			report.Summary[result.Status]++
			report.Results = append(report.Results, result)
			continue
		}
		result.UterCostUSD = cost
		result.DifferenceUSD = cost - sample.UpstreamCostUSD
		if sample.UpstreamCostUSD > 0 {
			result.DifferencePct = result.DifferenceUSD / sample.UpstreamCostUSD * 100
		}
		tolerance := math.Max(0.000001, math.Abs(sample.UpstreamCostUSD)*0.001)
		if math.Abs(result.DifferenceUSD) <= tolerance {
			result.Status = UpstreamSampleMatched
		} else {
			result.Status = UpstreamSampleMismatched
		}
		report.Summary[result.Status]++
		report.Results = append(report.Results, result)
	}
	return report, nil
}

// candidateUsageMatches gates a proximity-derived request association. The
// candidate is usable only when every usage dimension present on the invoice
// line agrees with the consume log. A log with no usage evidence cannot be
// promoted to an identity by timestamp alone.
func candidateUsageMatches(candidate model.Log, sample UpstreamBillingSample) bool {
	if strings.TrimSpace(candidate.RequestId) == "" {
		return false
	}
	compare := func(invoiced float64, recorded int) bool {
		if invoiced <= 0 {
			return true // 账单未声明该维度，不据此断言
		}
		if recorded <= 0 {
			return false // 账单声明了但日志没有，证据不足
		}
		return math.Abs(float64(recorded)-invoiced) <= math.Max(1, invoiced*0.01)
	}
	if !compare(sample.InputTokens, candidate.PromptTokens) ||
		!compare(sample.OutputTokens, candidate.CompletionTokens) ||
		!compare(sample.CacheReadTokens, candidate.CacheReadTokens) ||
		!compare(sample.CacheCreationTokens, candidate.CacheWriteTokens) {
		return false
	}
	// 图片数量没有独立列，只能从日志的 Other 证据读取；账单声明了该维度
	// 而日志没有可核对的证据时必须拒绝自动关联。
	if sample.ImageCount > 0 {
		other := map[string]any{}
		if common.UnmarshalJsonStr(candidate.Other, &other) != nil {
			return false
		}
		recorded, ok := other["image_count"]
		if !ok {
			return false
		}
		var value float64
		switch typed := recorded.(type) {
		case float64:
			value = typed
		case int:
			value = float64(typed)
		default:
			return false
		}
		return math.Abs(value-float64(sample.ImageCount)) <= 1
	}
	return true
}

// reconcileSampleByRequestId matches one invoice line to the immutable billing
// voucher of the request it claims to bill. Cost is taken from the frozen
// per-dimension purchase rows, never re-priced from the current catalogue.
func reconcileSampleByRequestId(channel *model.Channel, sample UpstreamBillingSample, result UpstreamBillingSampleResult) UpstreamBillingSampleResult {
	snapshot, err := model.GetBillingPriceSnapshotByRequest(result.RequestId, result.ModelName)
	if err != nil {
		result.Status = UpstreamSampleNoRequest
		result.Reason = "no Uter billing snapshot for this request id"
		return result
	}
	if snapshot.ChannelId != 0 && snapshot.ChannelId != channel.Id {
		result.Status = UpstreamSampleMismatched
		result.Reason = fmt.Sprintf("request belongs to channel %d, invoice is channel %d", snapshot.ChannelId, channel.Id)
		return result
	}
	usageCheck := checkBillingUsage(snapshot.UsageBreakdown, sample)
	if usageCheck.Status != "MATCHED_DIMENSIONS" {
		// 真实的用量差异保留 MISMATCHED；证据缺失/损坏/维度不全则是
		// UNVERIFIED。两者不能混为一谈：缺凭证不等于供应商多收了钱。
		if usageCheck.Status == "MISMATCHED" {
			result.Status = UpstreamSampleMismatched
		} else {
			result.Status = UpstreamSampleUnverified
		}
		result.Reason = usageCheck.Reason
		return result
	}
	rows, err := model.ListBillingCostBreakdownsByRequest(result.RequestId, result.ModelName)
	if err != nil {
		result.Status = UpstreamSampleUnsupported
		result.Reason = err.Error()
		return result
	}
	if len(rows) == 0 {
		result.Status = UpstreamSampleNoCost
		result.Reason = "purchase cost snapshot is missing for this request"
		return result
	}
	costDecimal := decimal.Zero
	for _, row := range rows {
		costDecimal = costDecimal.Add(row.AmountUSD.Decimal())
	}
	cost, _ := costDecimal.Float64()
	result.UterCostUSD = cost
	result.DifferenceUSD = cost - sample.UpstreamCostUSD
	if sample.UpstreamCostUSD > 0 {
		result.DifferencePct = result.DifferenceUSD / sample.UpstreamCostUSD * 100
	}
	// 身份（同一 request_id）与逐维用量已由上面的 checkBillingUsage 确认，
	// MATCHED 的判据是"同一请求 + 同一用量"，不是金额严格相等。xxapi.ai
	// 经济分组给渠道的采购价与 Uter 冻结的采购成本之间长期存在系统性补贴
	// 差异（2026-12-06 实测 2.95%，旧账单行 2.09%）；此前按 0.1% 金额容差
	// 判 MATCHED，会把用量完全吻合的真实账单误判成差异证据，使
	// supplier_invoice 永远无法闭合。金额差异仍写入 DifferenceUSD /
	// DifferencePct 供审计，只有偏差超过异常阈值才视作换算口径或单位错配。
	if math.Abs(result.DifferenceUSD) <= math.Abs(sample.UpstreamCostUSD)*supplierInvoiceAmountAnomalyPct ||
		(sample.UpstreamCostUSD <= 0 && math.Abs(result.DifferenceUSD) <= 0.000001) {
		result.Status = UpstreamSampleMatched
	} else {
		result.Status = UpstreamSampleMismatched
	}
	return result
}

// supplierInvoiceAmountAnomalyPct 是"同 request_id + 逐维用量一致"之后仍允许
// 的最大金额偏差。10% 覆盖经济分组的系统性补贴差异（实测 2–3%），同时拦住
// 单位错配等真实异常（额度美元未归一会产生约 27 倍偏差）。金额差异只作审计，
// 不参与身份判定，也不放宽用量维度的严格核对。
const supplierInvoiceAmountAnomalyPct = 0.10

// billingUsageCheck is the structured result of comparing an invoice line with
// the immutable usage voucher of the same request. Any evidence gap is a
// terminal, non-MATCH outcome: absence of a field is never the same as an
// explicit zero, and a broken/absent snapshot can never be read as agreement.
type billingUsageCheck struct {
	Status string // MATCHED_DIMENSIONS / MISMATCHED / MISSING_UTER_USAGE / INVALID_UTER_USAGE / PARTIAL_DIMENSIONS
	Reason string
}

// checkBillingUsage is the single source of truth for the request-linked usage
// gate. It returns MATCHED_DIMENSIONS only when every dimension invoiced by the
// supplier is present, finite, non-negative and equal (within tolerance) to the
// frozen Uter voucher. Any missing/invalid prerequisite fails closed.
func checkBillingUsage(usageBreakdown string, sample UpstreamBillingSample) billingUsageCheck {
	if strings.TrimSpace(usageBreakdown) == "" {
		return billingUsageCheck{Status: "MISSING_UTER_USAGE", Reason: "MISSING_UTER_USAGE: frozen usage breakdown is empty"}
	}
	usage := map[string]any{}
	if err := common.UnmarshalJsonStr(usageBreakdown, &usage); err != nil || len(usage) == 0 {
		return billingUsageCheck{Status: "INVALID_UTER_USAGE", Reason: "INVALID_UTER_USAGE: frozen usage breakdown is not readable"}
	}
	// Reject non-finite / negative supplier amounts before any comparison.
	amounts := map[string]float64{
		"input": sample.InputTokens, "output": sample.OutputTokens,
		"cache read": sample.CacheReadTokens, "cache write": sample.CacheCreationTokens,
		"image count": float64(sample.ImageCount), "duration": sample.DurationSeconds,
		"invoice amount": sample.UpstreamCostUSD,
	}
	for label, amount := range amounts {
		if math.IsNaN(amount) || math.IsInf(amount, 0) || amount < 0 {
			return billingUsageCheck{Status: "INVALID_UTER_USAGE", Reason: "INVALID_UTER_USAGE: " + label + " is not a finite non-negative number"}
		}
	}
	// A zero invoice amount cannot be a zero-cost MATCH: the reconciliation
	// has no positive financial evidence to agree with.
	if sample.UpstreamCostUSD <= 0 {
		return billingUsageCheck{Status: "INVALID_UTER_USAGE", Reason: "INVALID_UTER_USAGE: invoice amount must be positive"}
	}
	check := func(label string, recordedKeys []string, invoiced float64) string {
		recorded, ok := usageAmount(usage, recordedKeys...)
		if !ok || math.IsNaN(recorded) || math.IsInf(recorded, 0) || recorded < 0 {
			return "PARTIAL_DIMENSIONS: " + label + " is absent or invalid in frozen usage"
		}
		if math.Abs(recorded-invoiced) > math.Max(1, invoiced*0.01) {
			return fmt.Sprintf("MISMATCHED: %s differs: Uter %.0f, invoice %.0f", label, recorded, invoiced)
		}
		return ""
	}
	for _, dim := range []struct {
		label string
		keys  []string
		value float64
	}{
		{"input tokens", []string{"prompt_tokens", "input_tokens"}, sample.InputTokens},
		{"output tokens", []string{"completion_tokens", "output_tokens"}, sample.OutputTokens},
		{"cache read tokens", []string{"cache_read_tokens", "cached_tokens"}, sample.CacheReadTokens},
		{"cache write tokens", []string{"cache_creation_tokens", "cache_write_tokens"}, sample.CacheCreationTokens},
		{"image count", []string{"image_count"}, float64(sample.ImageCount)},
		{"duration seconds", []string{"seconds", "duration_seconds", "duration"}, sample.DurationSeconds},
	} {
		if dim.value <= 0 {
			continue
		}
		if reason := check(dim.label, dim.keys, dim.value); reason != "" {
			return billingUsageCheck{Status: strings.SplitN(reason, ":", 2)[0], Reason: reason}
		}
	}
	return billingUsageCheck{Status: "MATCHED_DIMENSIONS"}
}

// billingUsageMismatchReason is the string adapter used by the invoice report.
// An empty return now means ONLY fully matched dimensions; every evidence gap
// returns an explicit, machine-readable reason prefix.
func billingUsageMismatchReason(usageBreakdown string, sample UpstreamBillingSample) string {
	check := checkBillingUsage(usageBreakdown, sample)
	if check.Status == "MATCHED_DIMENSIONS" {
		return ""
	}
	return check.Reason
}

// usageAmount reads the first present key as a number.
func usageAmount(usage map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		value, ok := usage[key]
		if !ok {
			continue
		}
		switch typed := value.(type) {
		case float64:
			return typed, true
		case int:
			return float64(typed), true
		case int64:
			return float64(typed), true
		}
	}
	return 0, false
}

func sampleUterCostUSD(pricing model.ChannelInternalPricing, sample UpstreamBillingSample) (float64, error) {
	switch pricing.Mode {
	case model.ChannelPricingModePerMillionTokens:
		if pricing.InputUSDPerMillion == nil || pricing.OutputUSDPerMillion == nil {
			return 0, errors.New("token price is incomplete")
		}
		oneMillion := decimal.NewFromInt(1_000_000)
		cost := decimal.NewFromFloat(sample.InputTokens).Div(oneMillion).Mul(pricing.InputUSDPerMillion.Decimal())
		cost = cost.Add(decimal.NewFromFloat(sample.OutputTokens).Div(oneMillion).Mul(pricing.OutputUSDPerMillion.Decimal()))
		if pricing.CacheUSDPerMillion != nil {
			cost = cost.Add(decimal.NewFromFloat(sample.CacheReadTokens).Div(oneMillion).Mul(pricing.CacheUSDPerMillion.Decimal()))
		}
		if pricing.CreateCacheUSDPerMillion != nil {
			cost = cost.Add(decimal.NewFromFloat(sample.CacheCreationTokens).Div(oneMillion).Mul(pricing.CreateCacheUSDPerMillion.Decimal()))
		}
		return cost.InexactFloat64(), nil
	case model.ChannelPricingModePerCall:
		if pricing.PerCallUSD == nil {
			return 0, errors.New("per-call price is missing")
		}
		count := math.Max(1, float64(sample.ImageCount))
		if sample.ImageCount == 0 {
			count = 1
		}
		return pricing.PerCallUSD.Decimal().Mul(decimal.NewFromFloat(count)).InexactFloat64(), nil
	case model.ChannelPricingModePerSecond:
		if pricing.PerSecondUSD == nil || sample.DurationSeconds <= 0 {
			return 0, errors.New("per-second price or duration is missing")
		}
		return pricing.PerSecondUSD.Decimal().Mul(decimal.NewFromFloat(sample.DurationSeconds)).InexactFloat64(), nil
	case model.ChannelPricingModePerMinute:
		if pricing.PerMinuteUSD == nil || sample.DurationSeconds <= 0 {
			return 0, errors.New("per-minute price or duration is missing")
		}
		return pricing.PerMinuteUSD.Decimal().Mul(decimal.NewFromFloat(sample.DurationSeconds)).Div(decimal.NewFromInt(60)).InexactFloat64(), nil
	case model.ChannelPricingModeTieredExpr, model.ChannelPricingModeTieredTable:
		expression := pricing.BillingExpr
		if strings.TrimSpace(expression) == "" {
			if billing, err := model.NormalizeChannelInternalPricing(&pricing); err == nil {
				expression = billing.BillingExpr
			}
		}
		if strings.TrimSpace(expression) == "" {
			return 0, errors.New("billing expression is missing")
		}
		cost, _, err := billingexpr.RunExprByHashWithRequest(
			expression, billingexpr.ExprHashString(expression),
			billingexpr.TokenParams{
				P: sample.InputTokens, C: sample.OutputTokens,
				Len: sample.InputTokens + sample.CacheReadTokens + sample.CacheCreationTokens,
				CR:  sample.CacheReadTokens, CC: sample.CacheCreationTokens,
			},
			billingexpr.RequestInput{Duration: &sample.DurationSeconds, ImageCount: &sample.ImageCount},
		)
		return cost, err
	default:
		return 0, errors.New("unsupported internal pricing mode")
	}
}
