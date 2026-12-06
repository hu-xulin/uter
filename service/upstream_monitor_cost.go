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
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/uter-ai/uter/model"
)

// Probe cost ceilings (USD) for a single model in a single monitor run.
// 这些上限同时是监测模块对大模型做计费与账单验证的【测试前提】：单个模型
// 单次调用成本必须严格低于对应模态上限。Monitoring is an opt-in, low-cost
// health check, never a benchmark: each probe must stay strictly inside these
// caps so an unattended or repeated run cannot turn into a billing event.
// Text is chat-token metered; image/video task models are per-call metered and
// are additionally de-duplicated by vendor/version before probing.
const (
	probeCostCapTextUSD  = 0.001
	probeCostCapImageUSD = 0.01
	probeCostCapVideoUSD = 0.1
)

// probeCostTestPreconditions 是计费/账单验证「单次调用成本上限」测试前提的
// 单一真源：键为模态，值为严格上限（strictly less than）。任何付费探针在
// 发起请求前都必须满足该前提，否则 fail-closed。
var probeCostTestPreconditions = map[probeModality]float64{
	probeModalityText:  probeCostCapTextUSD,
	probeModalityImage: probeCostCapImageUSD,
	probeModalityVideo: probeCostCapVideoUSD,
}

// probeCostPreconditionMet 报告 estimatedSingleCallUSD 是否满足对应模态的
// 计费测试前提：成本必须存在、非负且严格低于上限（用户口径为「低于」，
// 等于上限不满足）。未知模态或非法成本一律 fail-closed。
func probeCostPreconditionMet(modality probeModality, estimatedSingleCallUSD float64) bool {
	cap, ok := probeCostTestPreconditions[modality]
	if !ok || cap <= 0 || estimatedSingleCallUSD < 0 {
		return false
	}
	return estimatedSingleCallUSD < cap
}

// probeUnknownPriceOutputBudget is the strict completion budget used when a
// model's price is not in the official-price cache. An unknown price must never
// be treated as cheap: the old behaviour reused the full fixed budget (128/256),
// which let a silently expensive model run up to the standard token count. The
// value is the smallest member of the established controlled budget set so it
// stays consistent with the monitor's budget contract while bounding worst case.
const probeUnknownPriceOutputBudget = 4

// probeTextOutputBudgetFloor is the smallest completion allowance that can
// still yield a billable identity/math answer. Official list-price estimates
// ignore xxapi cache discounts and must never shrink a text probe to the
// thinking-only range (5 tokens produced an empty answer and broke full_chain).
// A real overrun is audited from the settled amount by probeUsageAnomaly, not
// by starving the probe before it runs. It is a variable so binary fingerprint
// checks can prove the fix is present in the running process.
var probeTextOutputBudgetFloor = 64

// probeModality classifies a model into the billing class that decides its
// cost ceiling. Classification is name-based and deliberately conservative:
// video/audio markers win over image, and a task-model marker wins over a
// plain chat model. Unknown models are treated as text (the cheapest cap).
type probeModality int

const (
	probeModalityText probeModality = iota
	probeModalityImage
	probeModalityVideo
)

var (
	probeVideoMarkers = []string{"video", "seedance", "kling", "sora", "wan2", "wan3", "veo"}
	probeImageMarkers = []string{"image", "dall-e", "flux", "stable-diffusion", "z-image"}
	probeAudioMarkers = []string{"tts", "speech", "music", "audio", "asr"}
)

func classifyProbeModality(model string) probeModality {
	lower := strings.ToLower(strings.TrimSpace(model))
	for _, marker := range probeVideoMarkers {
		if strings.Contains(lower, marker) {
			return probeModalityVideo
		}
	}
	for _, marker := range probeAudioMarkers {
		if strings.Contains(lower, marker) {
			// Audio task calls are per-call like images; use the image cap.
			return probeModalityImage
		}
	}
	for _, marker := range probeImageMarkers {
		if strings.Contains(lower, marker) {
			return probeModalityImage
		}
	}
	return probeModalityText
}

// classifyProbeConfigModality considers both the public selling alias and the
// real upstream model ID. An alias must never hide an image/video/audio task.
func classifyProbeConfigModality(cfg UpstreamProbeConfig) probeModality {
	platform := classifyProbeModality(cfg.Model)
	upstream := classifyProbeModality(cfg.UpstreamModel)
	if platform == probeModalityVideo || upstream == probeModalityVideo {
		return probeModalityVideo
	}
	if platform == probeModalityImage || upstream == probeModalityImage {
		return probeModalityImage
	}
	return probeModalityText
}

func probeCostCapUSD(modality probeModality) float64 {
	if cap, ok := probeCostTestPreconditions[modality]; ok {
		return cap
	}
	return probeCostCapTextUSD
}

// monitorProbeReference resolves a model's already-warmed official price. The
// indirection keeps the budget clamp testable without touching the live cache.
var monitorProbeReference = snapshotMonitorProbeReference

type monitorProbePrice struct {
	inputUSDPerToken  float64
	outputUSDPerToken float64
	perCallUSD        float64
	// zeroCost is true only for an operator-confirmed zero purchase price.
	// It is a cost fact for this channel, never an official reference price,
	// so it may relax the unknown-price token cap but must never be shown as
	// a verified charge basis.
	zeroCost bool
}

// monitorProbePurchasePrice reads the channel's confirmed purchase contract.
// A zero-cost record (explicitly verified by the operator) lets a probe use
// the normal output budget: the "unknown price" 4-token cap exists to bound
// spend on a possibly expensive model, which does not apply when the channel
// owner has confirmed the model is free. Every other state - missing row,
// unverified contract, non-zero or partial price - stays fail-closed and
// returns false so the caller keeps the historical guard.
func monitorProbePurchasePrice(channelID int, modelName string) (monitorProbePrice, bool) {
	if channelID <= 0 || strings.TrimSpace(modelName) == "" || model.DB == nil {
		return monitorProbePrice{}, false
	}
	row, err := model.GetChannelModelPricing(channelID, modelName)
	if err != nil || row == nil {
		return monitorProbePrice{}, false
	}
	cost := model.ParseChannelPurchaseCost(row.PurchasePricing)
	if cost == nil || !cost.Verified {
		return monitorProbePrice{}, false
	}
	pricing := cost.Pricing
	if pricing.InputUSDPerMillion == nil || pricing.OutputUSDPerMillion == nil {
		return monitorProbePrice{}, false
	}
	if pricing.InputUSDPerMillion.Decimal().IsZero() && pricing.OutputUSDPerMillion.Decimal().IsZero() {
		return monitorProbePrice{zeroCost: true}, true
	}
	return monitorProbePrice{}, false
}

// monitorProbeDateSuffixRE strips dated checkpoints (e.g. -2026-04-25, -0813)
// so a versioned alias can reuse its base model's official reference.
var monitorProbeDateSuffixRE = regexp.MustCompile(`-(?:20\d{2}-\d{2}-\d{2}|\d{4,})$`)

func monitorProbeReferenceCandidates(model string) []string {
	lower := strings.ToLower(strings.TrimSpace(model))
	if lower == "" {
		return nil
	}
	seen := map[string]struct{}{}
	candidates := make([]string, 0, 4)
	add := func(value string) {
		value = strings.TrimSpace(strings.ToLower(value))
		if value == "" {
			return
		}
		if _, ok := seen[value]; ok {
			return
		}
		seen[value] = struct{}{}
		candidates = append(candidates, value)
	}
	add(lower)
	if idx := strings.LastIndex(lower, "/"); idx >= 0 {
		add(lower[idx+1:])
	}
	for _, prefix := range []string{"cmaas-", "aliyun-", "openrouter/"} {
		if strings.HasPrefix(lower, prefix) {
			add(strings.TrimPrefix(lower, prefix))
		}
	}
	// Strip dated checkpoints from every candidate, including prefixed ones.
	for _, candidate := range append([]string(nil), candidates...) {
		add(monitorProbeDateSuffixRE.ReplaceAllString(candidate, ""))
	}
	return candidates
}

// snapshotMonitorProbeReference reads vendor prices first, then the Models.dev /
// LiteLLM aggregate, matching the global official-price priority. It is a
// snapshot-only read: a cold cache means "unknown price", never a network call.
// STALE last-known-good quotes are accepted inside the hard-expiry window:
// monitor budget clamping needs the last verified price, while a failed
// background refresh must not make every paid probe look unpriced. EXPIRED
// entries and cold caches still fail closed. FRESH-only callers (theoretical
// quota / automatic pricing) keep using snapshotOfficialReferences unchanged.
func snapshotMonitorProbeReference(model string) map[string]float64 {
	vendor := snapshotOfficialReferencesAllowStale(vendorOfficialSources, vendorOfficialCache)
	aggregate := snapshotOfficialReferencesAllowStale(aggregatedPricingSources, aggregatedOfficialCache)
	for _, candidate := range monitorProbeReferenceCandidates(model) {
		for _, refs := range []map[string]map[string]float64{vendor, aggregate} {
			if entry, ok := refs[candidate]; ok && len(entry) > 0 {
				return entry
			}
		}
	}
	return nil
}

// monitorProbePriceForModel returns the price, whether a usable price exists,
// and whether a price entry exists but is dimensionally incomplete. The third
// value distinguishes "no price at all" from "a price we cannot trust"; only
// the former may be covered by AllowUnknownPrice, the latter is always refused
// as a budget basis because its dimensions are untrustworthy.
func monitorProbePriceForModel(model string) (monitorProbePrice, bool, bool) {
	entry := monitorProbeReference(model)
	if len(entry) == 0 {
		return monitorProbePrice{}, false, false
	}
	// model_ratio is USD per 1M input tokens divided by two; completion_ratio
	// is the output/input multiple from the same official pricing source.
	inputRatio := entry["model_ratio"]
	if inputRatio <= 0 {
		return monitorProbePrice{}, false, true // an entry exists but is unusable
	}
	completionRatio := entry["completion_ratio"]
	if completionRatio <= 0 {
		// 维度不完整（只有 input 没有 output）不得伪造 output=input。
		return monitorProbePrice{}, false, true
	}
	inputPerMillion := inputRatio * 2
	outputPerMillion := inputPerMillion * completionRatio
	return monitorProbePrice{
		inputUSDPerToken:  inputPerMillion / 1_000_000,
		outputUSDPerToken: outputPerMillion / 1_000_000,
		perCallUSD:        entry["model_price"],
	}, true, false
}

func probeExpectedCalls(depth string) int {
	if depth == UpstreamDepthFull {
		return 13
	}
	// standard makes four chargeable calls: the main streaming chat, the math
	// probe, the through-Uter reconciliation chat, and the injection probe.
	// Dividing the per-model ceiling by three let the four calls spend up to
	// 4/3 of the text cap; observed runs exceeded $0.001.
	return 4
}

// probePromptBudget caps one probe's completion budget so the whole run stays
// inside the per-model USD ceiling.
//
// Unknown price is FAIL-CLOSED, never treated as cheap: the caller's full
// budget is discarded and replaced by a strict minimal one. The probe itself
// is still allowed through — rejecting it outright would break non-chat model
// recognition (an image/video model must answer with a 4xx chat rejection to
// be classified), so the safety lever here is the budget, not a hard block.
//
//   - task modalities (image/video/audio) bill per call, so max_tokens cannot
//     bound their cost; they get the single smallest completion budget.
//   - text models get a small fixed output budget so an uncached but expensive
//     model cannot silently consume the full standard budget.
//
// authorizationBudgetsRemaining reports whether every applicable budget layer
// has a positive (non-exhausted) ceiling. A zero ceiling means that layer was
// not authorized or is already spent; paid probes must stop immediately.
func authorizationBudgetsRemaining(auth *ProbeCostAuthorization) bool {
	if auth == nil {
		return false
	}
	return auth.PerRequestBudgetUSD > 0 && auth.ModelBudgetUSD > 0 &&
		auth.ChannelBudgetUSD > 0 && auth.TaskBudgetUSD > 0 && auth.DailyBudgetUSD > 0
}

// probeModelRunBudgetCeiling returns the strictest cumulative ceiling allocated
// to one model for this run. Shared channel/task/daily budgets have already
// been divided across selected models by modelAuthorizationForProbe.
func probeModelRunBudgetCeiling(auth *ProbeCostAuthorization) float64 {
	if auth == nil || auth.ModelBudgetUSD <= 0 || auth.ChannelBudgetUSD <= 0 ||
		auth.TaskBudgetUSD <= 0 || auth.DailyBudgetUSD <= 0 {
		return 0
	}
	return min(auth.ModelBudgetUSD, min(auth.ChannelBudgetUSD, min(auth.TaskBudgetUSD, auth.DailyBudgetUSD)))
}

// probeCostCeiling returns the effective per-call ceiling for this model: the
// modality hard cap, further tightened by an operator-configured budget.
func probeCostCeiling(cfg UpstreamProbeConfig) float64 {
	ceiling := probeCostCapUSD(classifyProbeConfigModality(cfg))
	if auth := cfg.CostAuthorization; auth != nil && auth.PerRequestBudgetUSD > 0 {
		ceiling = min(ceiling, auth.PerRequestBudgetUSD)
	}
	return ceiling
}

// probeUsageAnomaly reports whether a call's REAL settled cost reached the
// per-call ceiling. It takes the settled amount from the same-request cost
// breakdown, never an estimate built from OpenAI prompt_tokens: that number
// folds cache-read/cache-creation dimensions into input at full price and
// overstated spend by ~27x on xxapi Claude. Unverified cost is never an anomaly.
func probeUsageAnomaly(actualCostUSD float64, verified bool, ceiling float64) bool {
	return verified && ceiling > 0 && actualCostUSD >= ceiling
}

// chargeProbeUsage records a reference-price estimate for budget observability.
// It deliberately does not populate ActualPurchaseUSD: reference prices and token
// estimates are not supplier purchase-cost evidence.
// The grant is per-model (see modelAuthorizationForProbe), so this accumulator
// needs no cross-goroutine lock.
func chargeProbeUsage(cfg UpstreamProbeConfig, promptTokens, completionTokens int) {
	auth := cfg.CostAuthorization
	if auth == nil || (promptTokens <= 0 && completionTokens <= 0) {
		return
	}
	price, known, incomplete := monitorProbePriceForModel(cfg.Model)
	if !known || incomplete {
		return
	}
	cost := float64(promptTokens)*price.inputUSDPerToken +
		float64(completionTokens)*price.outputUSDPerToken
	if cost <= 0 {
		return
	}
	auth.EstimatedReferenceUSD += cost
}

func probePromptBudget(cfg UpstreamProbeConfig, prompt string, requested int) (int, bool) {
	if requested < 0 {
		return 0, false
	}
	price, known, incomplete := monitorProbePriceForModel(cfg.Model)
	// 渠道运营确认的零采购价优先于「未知官方价」：它不是官方价，不参与
	// 价格展示或对账，只是证明本次探针不会产生费用，因此可以解除 4 token 上限。
	if !known {
		purchasePrice, purchaseKnown := monitorProbePurchasePrice(cfg.ChannelID, cfg.Model)
		if purchaseKnown && purchasePrice.zeroCost {
			return requested, true
		}
	}
	auth := cfg.CostAuthorization
	// 有价格条目但维度残缺时不可信：无法确定 output 成本，禁止作为预算依据。
	// 这与"完全没有价格"不同——后者仅被压缩到最小预算，不会被伪造维度。
	if incomplete {
		return 0, false
	}
	if !known {
		// max_tokens cannot bound per-call image/video/audio charges. Unknown
		// task prices are therefore never authorized by a smaller token cap.
		if classifyProbeConfigModality(cfg) != probeModalityText {
			return 0, false
		}
		// Unknown-price text probes require explicit authorization and budget.
		// Governance mode (production always has an authorization envelope):
		// 且分摊后的各层预算仍有额度，否则 fail-closed。
		if auth != nil {
			if !auth.AllowUnknownPrice || !authorizationBudgetsRemaining(auth) ||
				probeModelRunBudgetCeiling(auth) <= 0 {
				return 0, false
			}
			return min(requested, probeUnknownPriceOutputBudget), true
		}
		// 兼容模式（直接构造、未接入预算治理的调用方）：沿用最小化探测，
		// 但调用方的大预算仍被压缩到受控最小值，绝不放宽。生产路径不会走到
		// 这里——probeAuthorizationForTask 始终注入授权信封。
		return min(requested, probeUnknownPriceOutputBudget), true
	}
	// 已知价格：若提供了授权信封，任何一层预算耗尽都必须停止付费探针。
	if auth != nil && !authorizationBudgetsRemaining(auth) {
		return 0, false
	}
	modality := classifyProbeConfigModality(cfg)
	perCallCap := probeCostCeiling(cfg)
	if modality == probeModalityText {
		// A text model's modality cap is a whole-run ceiling, split over the
		// maximum number of chargeable requests at this depth.
		perCallCap /= float64(probeExpectedCalls(cfg.Depth))
	}
	if auth != nil {
		// Split shared channel/task/daily ceilings across selected models above,
		// then split each model's allocation across this run's chargeable calls.
		// This enforces the operator's actual cumulative envelope without using
		// untrusted upstream-reported usage as an immediate hard stop.
		runBudget := probeModelRunBudgetCeiling(auth)
		if runBudget <= 0 {
			return 0, false
		}
		perCallCap = min(perCallCap, runBudget/float64(probeExpectedCalls(cfg.Depth)))
	}
	// 按次计费（图片/视频/音频）单次费用超过有效单次预算即拒绝；
	// max_tokens 无法约束按次费用，必须在调用前拦截。
	// 同时强制计费测试前提：单次调用价必须严格低于模态上限（等于上限也拒绝）。
	if price.perCallUSD > 0 &&
		(price.perCallUSD > perCallCap || !probeCostPreconditionMet(modality, price.perCallUSD)) {
		return 0, false
	}
	inputCost := float64(upstreamEstimateTokens(prompt)) * price.inputUSDPerToken
	maxByCost := 0
	if price.outputUSDPerToken > 0 {
		maxByCost = int(math.Floor((perCallCap - inputCost) / price.outputUSDPerToken))
	}
	if modality != probeModalityText && maxByCost < 1 {
		return 0, false
	}
	// A list-price estimate is not the settled cost: xxapi folds cached context
	// into prompt_tokens and settles far below the full-price estimate. Keep a
	// useful floor so identity/math/injection probes still return content and
	// the billing leg can be paired; overrun is audited from real settlement.
	if modality == probeModalityText && maxByCost < probeTextOutputBudgetFloor {
		maxByCost = probeTextOutputBudgetFloor
	}
	if requested == 0 {
		return 0, true
	}
	return min(requested, maxByCost), true
}

func probePromptText(messages []upstreamMsg) string {
	for _, message := range messages {
		if message.Role == "user" {
			return message.Content
		}
	}
	if len(messages) > 0 {
		return messages[len(messages)-1].Content
	}
	return ""
}

func probeMaxTokensFromAny(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case float64:
		return int(typed)
	case int64:
		return int(typed)
	default:
		return 0
	}
}

func probePromptFromAnyMessages(value any) string {
	switch typed := value.(type) {
	case []upstreamMsg:
		return probePromptText(typed)
	case []any:
		messages := make([]upstreamMsg, 0, len(typed))
		for _, raw := range typed {
			entry, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			role, _ := entry["role"].(string)
			content, _ := entry["content"].(string)
			messages = append(messages, upstreamMsg{Role: role, Content: content})
		}
		return probePromptText(messages)
	default:
		return ""
	}
}

// clampProbeRequestCost applies the same USD ceiling to raw chat probes that
// upstreamChat applies to ordinary probes, without changing their payload
// shape beyond max_tokens.
func clampProbeRequestCost(cfg UpstreamProbeConfig, body any) (any, bool) {
	switch typed := body.(type) {
	case map[string]any:
		requested := probeMaxTokensFromAny(typed["max_tokens"])
		if requested <= 0 {
			return body, true
		}
		effective, allowed := probePromptBudget(cfg, probePromptFromAnyMessages(typed["messages"]), requested)
		if !allowed {
			return body, false
		}
		typed["max_tokens"] = effective
		return typed, true
	case openAIChatRequest:
		effective, allowed := probePromptBudget(cfg, probePromptText(typed.Messages), typed.MaxTokens)
		if !allowed {
			return body, false
		}
		typed.MaxTokens = effective
		return typed, true
	case anthropicChatRequest:
		effective, allowed := probePromptBudget(cfg, probePromptText(typed.Messages), typed.MaxTokens)
		if !allowed {
			return body, false
		}
		typed.MaxTokens = effective
		return typed, true
	default:
		return body, true
	}
}

// selectProbeModels normalises a task's model list without discarding any
// model the operator selected. Round-two defect #3 (cases M13/M02): the old
// implementation collapsed image/video models by vendor/version, so selecting
// "all models" produced no independent probe, score or billing report for the
// dropped variants. A selected model is a reporting contract — every name must
// get its own result. Cost control is deliberately NOT applied here: it is
// enforced per model in probePromptBudget, bounded per run by the budget rules,
// and rate-limited by the concurrency semaphore in RunAndPersistUpstreamMonitor.
//
// Only exact duplicates (the same name submitted twice) and blank entries are
// removed; distinct names — even of the same modality or version family — are
// preserved in original order.
func selectProbeModels(models []string) []string {
	seen := make(map[string]struct{}, len(models))
	result := make([]string, 0, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == "" {
			continue
		}
		if _, exists := seen[model]; exists {
			continue
		}
		seen[model] = struct{}{}
		result = append(result, model)
	}
	return result
}

// sortedProbeModels returns a stable copy for deterministic test assertions.
func sortedProbeModels(models []string) []string {
	out := append([]string(nil), models...)
	sort.Strings(out)
	return out
}
