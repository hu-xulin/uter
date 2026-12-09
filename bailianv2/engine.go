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
package bailianv2

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/model"
)

// Fail-closed error codes from design §6.4.
const (
	ErrSpecUnavailable           = "SPEC_UNAVAILABLE"
	ErrDimensionInvalid          = "DIMENSION_INVALID"
	ErrPriceEntryNotFound        = "PRICE_ENTRY_NOT_FOUND"
	ErrPriceNotAvailable         = "PRICE_NOT_AVAILABLE"
	ErrReferenceResolveFailed    = "REFERENCE_RESOLVE_FAILED"
	ErrComponentConditionNoMatch = "COMPONENT_CONDITION_NO_MATCH"
	ErrRuleConflict              = "RULE_CONFLICT"
	ErrFreeQuotaExhausted        = "FREE_QUOTA_EXHAUSTED_REJECTED"
	ErrTierNoMatch               = "TIER_NO_MATCH"
	ErrCreditRuleMissing         = "CREDIT_RULE_MISSING"
	ErrAliasResolveFailed        = "ALIAS_RESOLVE_FAILED"
	ErrDurationRuleMissing       = "DURATION_RULE_MISSING"
)

// BailianV2UsageBreakdown is the normalised usage (design §6.2). Claude-native
// input_tokens is base only; OpenAI prompt_tokens = base + cache_read + cache_creation.
type BailianV2UsageBreakdown struct {
	BaseInput        int64
	CacheRead        int64
	CacheCreation    int64
	OutputTokens     int64
	InputTokensTotal int64 // normalised total used for tier selection
	ImageCount       int64
	VideoSeconds     int64
	AudioSeconds     int64
	Characters       int64
	Pages            int64
	Minutes          int64
	Credits          decimal.Decimal
}

// NormalizeBailianV2Usage converts a provider-shaped usage into the canonical
// breakdown. semantic selects the source convention:
//   - "bailian" / "claude": cache tokens are reported separately
//   - "openai": prompt_tokens includes cache tokens
func NormalizeBailianV2Usage(
	semantic string,
	promptTokens, cacheRead, cacheCreation, completionTokens int64,
) BailianV2UsageBreakdown {
	u := BailianV2UsageBreakdown{
		CacheRead: cacheRead, CacheCreation: cacheCreation,
		OutputTokens: completionTokens,
	}
	switch strings.ToLower(semantic) {
	case "openai":
		u.BaseInput = promptTokens - cacheRead - cacheCreation
		if u.BaseInput < 0 {
			u.BaseInput = 0
		}
	default: // bailian / claude
		u.BaseInput = promptTokens
	}
	u.InputTokensTotal = u.BaseInput + u.CacheRead + u.CacheCreation
	return u
}

// BailianV2QuoteContext is the request context from design §3.6.
type BailianV2QuoteContext struct {
	RequestID       string
	ModelID         string
	Region          string
	DeploymentScope string
	Mode            string
	InputTokens     int64
	InputModality   string
	OutputModality  string
	TranslationType string
	ChargeType      string
	InputAssetType  string
	OutputSpec      string
	RespondedAt     time.Time
	CallMode        string
	CacheMode       string
	PromptExtend    string
	Usage           BailianV2UsageBreakdown
	Failed          bool
	ActualModelID   string
}

// BailianV2ChargeLine is one component's contribution to the quote.
type BailianV2ChargeLine struct {
	ItemKey     string
	AmountCNY   decimal.Decimal
	ComponentID string
	Formula     string
}

// BailianV2PriceQuote is the result from design §3.6.
type BailianV2PriceQuote struct {
	AmountCNY        decimal.Decimal
	MatchedSpecID    string
	MatchedPath      model.BailianDimensionPath
	AppliedRules     []string
	ChargeLines      []BailianV2ChargeLine
	AuditFingerprint string
	ErrorCode        string
}

// BailianV2Engine consumes the L1 mirror to produce quotes. It never invents
// or converts a price; it only selects a cell and sums its components.
type BailianV2Engine struct {
	Specs      []model.BailianPriceSpec
	Entries    []model.BailianPriceEntry
	Components []model.BailianPriceComponent
	Quotas     []model.BailianFreeQuota
	Rules      []model.BailianRuleSet
}

// Quote runs the 14-step pricing pipeline (design §6.1).
func (e *BailianV2Engine) Quote(ctx BailianV2QuoteContext) (*BailianV2PriceQuote, error) {
	// Step 1: alias resolution.
	resolvedModel, err := e.resolveAlias(ctx.ModelID)
	if err != nil {
		return failQuote(ErrAliasResolveFailed, err.Error()), nil
	}
	// Step 3: model downgrade -> re-resolve against actual serving model.
	if ctx.ActualModelID != "" && ctx.ActualModelID != resolvedModel {
		resolvedModel, err = e.resolveAlias(ctx.ActualModelID)
		if err != nil {
			return failQuote(ErrAliasResolveFailed, "downgraded model alias failed"), nil
		}
	}
	// Step 2: spec location.
	spec, err := e.locateSpec(resolvedModel, ctx.Region, ctx.DeploymentScope)
	if err != nil {
		return failQuote(ErrSpecUnavailable, err.Error()), nil
	}
	// Step 9 (early): rule arbitration. A BATCH×CACHE conflict is a request-level
	// defect independent of which cell matches, so detect it before lookup.
	rules := e.rulesForSpec(spec.SpecID)
	applied := make([]string, 0, len(rules))
	for _, r := range rules {
		applied = append(applied, r.RuleName)
	}
	if err := arbitrateRules(rules, ctx); err != nil {
		return failQuote(ErrRuleConflict, err.Error()), nil
	}
	// Step 4: usage normalisation (caller supplies normalised usage; we copy it).
	// Step 5: dimension path construction.
	path, err := e.buildQuotePath(ctx, spec)
	if err != nil {
		return failQuote(ErrDimensionInvalid, err.Error()), nil
	}
	// Step 6: exact match (no fuzzy fallback).
	entry, err := e.exactMatch(spec.SpecID, path)
	if err != nil {
		return failQuote(ErrPriceEntryNotFound, err.Error()), nil
	}
	// Step 7: cell state branch.
	switch entry.CellState {
	case model.BailianCellNotAvailable:
		return failQuote(ErrPriceNotAvailable, "official cell not available"), nil
	case model.BailianCellReference:
		return failQuote(ErrReferenceResolveFailed, "cross-table reference: "+entry.CellReference), nil
	}
	// Steps 8/10/11: components, conditions, quantities, pricing.
	comps := e.componentsForEntry(entry.EntryID)
	if len(comps) == 0 {
		return failQuote(ErrComponentConditionNoMatch, "no components for matched entry"), nil
	}
	// Step 13: failed requests are free and consume no quota.
	if ctx.Failed {
		return &BailianV2PriceQuote{
			AmountCNY: decimal.Zero, MatchedSpecID: spec.SpecID, MatchedPath: path,
			AppliedRules: applied, AuditFingerprint: e.fingerprint(spec, entry, ctx),
		}, nil
	}
	// FREE / NOT_CHARGED: amount 0 but usable.
	if entry.CellState == model.BailianCellFree || entry.CellState == model.BailianCellNotCharged {
		return &BailianV2PriceQuote{
			AmountCNY: decimal.Zero, MatchedSpecID: spec.SpecID, MatchedPath: path,
			AppliedRules: applied, AuditFingerprint: e.fingerprint(spec, entry, ctx),
		}, nil
	}
	// Credit entries require per-entry rate and rounding.
	if entry.BillingUnit == model.BailianUnitCredit || entry.BillingUnit == model.BailianUnitCreditRate {
		if strings.TrimSpace(entry.CreditRate) == "" || strings.TrimSpace(entry.Rounding) == "" {
			return failQuote(ErrCreditRuleMissing, "credit entry without rate/rounding"), nil
		}
	}
	// FREE_EXPERIENCE_ONLY quota exhausted -> reject (handled by caller with quota state).
	for _, r := range rules {
		if r.RuleName == "FREE_EXPERIENCE_ONLY" && ctx.InputTokens > 0 {
			// Without a quota ledger we cannot prove availability; fail closed.
			return failQuote(ErrFreeQuotaExhausted, "free-experience quota not verified"), nil
		}
	}

	total := decimal.Zero
	lines := make([]BailianV2ChargeLine, 0, len(comps))
	peakFactor := decimal.NewFromInt(1)
	if hasRule(rules, "PEAK_OFF_PEAK") {
		window := peakOffPeak(ctx.RespondedAt)
		if entry.PathWindow != model.BailianDimensionNotApplicable && entry.PathWindow != window {
			// The path already selects a specific window; no extra factor.
			window = entry.PathWindow
		}
		_ = window
	}
	if hasRule(rules, "BATCH_HALF") && ctx.CallMode == "batch" {
		peakFactor = peakFactor.Mul(decimal.NewFromFloat(0.5))
	}
	cacheFactor := e.cacheFactor(entry.PathCache, hasRule(rules, "CACHE_EXPLICIT_HIT"), hasRule(rules, "CACHE_IMPLICIT_HIT"))

	for _, c := range comps {
		amount, err := decimal.NewFromString(c.Amount)
		if err != nil {
			return failQuote(ErrComponentConditionNoMatch, "invalid component amount: "+c.Amount), nil
		}
		if !componentConditionMatches(c, ctx) {
			continue
		}
		qty := e.quantityForItem(c.ItemKey, *entry, ctx)
		lineTotal := amount.Mul(qty)
		// Cache factor applies only to cache input components.
		if strings.Contains(c.ItemKey, "cache") {
			lineTotal = lineTotal.Mul(cacheFactor)
		}
		lineTotal = lineTotal.Mul(peakFactor)
		total = total.Add(lineTotal)
		lines = append(lines, BailianV2ChargeLine{
			ItemKey: c.ItemKey, AmountCNY: lineTotal,
			ComponentID: c.ComponentID, Formula: fmt.Sprintf("%s×%s", c.Amount, qty.String()),
		})
	}
	if len(lines) == 0 {
		return failQuote(ErrComponentConditionNoMatch, "no component condition matched"), nil
	}
	// Step 12: credit conversion and rounding (per-entry, no code defaults).
	if entry.BillingUnit == model.BailianUnitCredit {
		rate, err := decimal.NewFromString(entry.CreditRate)
		if err != nil {
			return failQuote(ErrCreditRuleMissing, "invalid credit rate"), nil
		}
		total = total.Mul(rate)
		if entry.Rounding == "ROUND_UP" {
			total = total.Round(2)
		}
	}
	return &BailianV2PriceQuote{
		AmountCNY: total, MatchedSpecID: spec.SpecID, MatchedPath: path,
		AppliedRules: applied, ChargeLines: lines,
		AuditFingerprint: e.fingerprint(spec, entry, ctx),
	}, nil
}

func failQuote(code, reason string) *BailianV2PriceQuote {
	return &BailianV2PriceQuote{AmountCNY: decimal.Zero, ErrorCode: code, AppliedRules: []string{"FAIL:" + reason}}
}

// Step 1: alias resolution with cycle guard.
func (e *BailianV2Engine) resolveAlias(modelID string) (string, error) {
	byID := make(map[string]model.BailianPriceSpec)
	for _, s := range e.Specs {
		if s.AliasOf == "" {
			byID[s.ModelID] = s
		}
	}
	cur := modelID
	seen := map[string]bool{}
	for {
		if seen[cur] {
			return "", errors.New("alias cycle")
		}
		seen[cur] = true
		spec, ok := byID[cur]
		if !ok {
			// Model may be a spec ID with alias; search alias-bearing specs.
			for _, s := range e.Specs {
				if s.ModelID == cur && s.AliasOf != "" {
					cur = s.AliasOf
					ok = true
					break
				}
			}
			if !ok {
				return cur, nil // no alias; use as-is
			}
			continue
		}
		if spec.AliasOf == "" {
			return cur, nil
		}
		cur = spec.AliasOf
	}
}

func (e *BailianV2Engine) locateSpec(modelID, region, scope string) (*model.BailianPriceSpec, error) {
	var matches []model.BailianPriceSpec
	for _, s := range e.Specs {
		if s.ModelID != modelID {
			continue
		}
		if region != "" && s.Region != region {
			continue
		}
		if scope != "" && s.DeploymentScope != scope {
			continue
		}
		matches = append(matches, s)
	}
	if len(matches) == 0 {
		// Alias model with no own spec: try spec ID directly.
		for i := range e.Specs {
			if e.Specs[i].SpecID == modelID {
				return &e.Specs[i], nil
			}
		}
		return nil, fmt.Errorf("no spec for model %s region %s scope %s", modelID, region, scope)
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("ambiguous spec for model %s (%d matches)", modelID, len(matches))
	}
	return &matches[0], nil
}

// buildQuotePath maps the 14-segment path from the quote context. Inapplicable
// axes use the explicit sentinel (design §6.3).
func (e *BailianV2Engine) buildQuotePath(ctx BailianV2QuoteContext, spec *model.BailianPriceSpec) (model.BailianDimensionPath, error) {
	na := model.BailianDimensionNotApplicable
	path := model.BailianDimensionPath{
		Region: spec.Region, DeploymentScope: spec.DeploymentScope,
		Mode: orSentinel(ctx.Mode, na), Tier: na,
		InputModality:   orSentinel(ctx.InputModality, na),
		OutputModality:  orSentinel(ctx.OutputModality, na),
		OutputSpec:      orSentinel(ctx.OutputSpec, na),
		TranslationType: orSentinel(ctx.TranslationType, na),
		ChargeType:      orSentinel(ctx.ChargeType, na),
		InputAssetType:  orSentinel(ctx.InputAssetType, na),
		TimeWindow:      na, CallMode: orSentinel(ctx.CallMode, na),
		CacheMode:    orSentinel(ctx.CacheMode, "none"),
		PromptExtend: orSentinel(ctx.PromptExtend, na),
	}
	// Time window is only a pricing axis when the spec has PEAK_OFF_PEAK.
	if hasRule(e.rulesForSpec(spec.SpecID), "PEAK_OFF_PEAK") && !ctx.RespondedAt.IsZero() {
		path.TimeWindow = peakOffPeak(ctx.RespondedAt)
	}
	// Tier selection is whole-request by normalised input tokens.
	if err := e.selectTier(spec.SpecID, ctx.Usage.InputTokensTotal, &path); err != nil {
		return path, err
	}
	if err := path.Validate(); err != nil {
		return path, err
	}
	return path, nil
}

func orSentinel(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

// selectTier picks the tier whose interval contains the input token total.
func (e *BailianV2Engine) selectTier(specID string, tokens int64, path *model.BailianDimensionPath) error {
	type tier struct {
		label  string
		lo, hi int64
	}
	tiers := make([]tier, 0)
	seenLabels := make(map[string]struct{})
	for _, en := range e.Entries {
		if en.SpecID != specID || en.PathTier == model.BailianDimensionNotApplicable {
			continue
		}
		label := en.PathTier
		if _, exists := seenLabels[label]; exists {
			continue
		}
		seenLabels[label] = struct{}{}
		lo, hi, err := parseTierInterval(label)
		if err != nil {
			continue
		}
		tiers = append(tiers, tier{label: label, lo: lo, hi: hi})
	}
	if len(tiers) == 0 {
		return nil // no tiered pricing; sentinel stays
	}
	sort.Slice(tiers, func(i, j int) bool { return tiers[i].lo < tiers[j].lo })
	for _, t := range tiers {
		if tokens > t.lo && tokens <= t.hi {
			path.Tier = t.label
			return nil
		}
	}
	return fmt.Errorf("%s: %d", ErrTierNoMatch, tokens)
}

func parseTierInterval(label string) (int64, int64, error) {
	// Supported: 0<Token≤128K, 128K<Token≤256K, 0<Token≤1M, 无阶梯计价.
	re := regexpTier.FindStringSubmatch(strings.ReplaceAll(label, " ", ""))
	if len(re) != 3 {
		return 0, 0, errors.New("invalid tier label")
	}
	lo, err := parseBailianV2ThresholdValue(re[1])
	if err != nil {
		return 0, 0, err
	}
	hi, err := parseBailianV2ThresholdValue(re[2])
	if err != nil {
		return 0, 0, err
	}
	return lo, hi, nil
}

var regexpTier = regexp.MustCompile(`(?i)(\d+[kKmM]?)<token(?:≤|<=)(\d+[kKmM]?)`)

// exactMatch requires a unique entry with an identical 14-segment path.
func (e *BailianV2Engine) exactMatch(specID string, path model.BailianDimensionPath) (*model.BailianPriceEntry, error) {
	key := path.DimensionKey()
	var matches []model.BailianPriceEntry
	for _, en := range e.Entries {
		if en.SpecID == specID && en.DimensionKey == key {
			matches = append(matches, en)
		}
	}
	if len(matches) == 0 {
		// Fall back to a less specific path where only sentinel-valued axes
		// are relaxed. This is still exact on all axes with a concrete request
		// value, and is what allows a non-tiered row to match a tierless quote.
		for _, en := range e.Entries {
			if en.SpecID != specID {
				continue
			}
			if pathMatchesWithSentinels(en, path) {
				matches = append(matches, en)
			}
		}
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no entry for path %s", key)
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("ambiguous entry for path %s (%d matches)", key, len(matches))
	}
	return &matches[0], nil
}

func pathMatchesWithSentinels(en model.BailianPriceEntry, path model.BailianDimensionPath) bool {
	candidate := []string{
		en.PathRegion, en.PathScope, en.PathMode, en.PathTier,
		en.PathModality, en.PathOutputMod, en.PathOutputSpec, en.PathTranslation,
		en.PathChargeType, en.PathAssetType, en.PathWindow, en.PathCall,
		en.PathCache, en.PathPromptExt,
	}
	request := path.Segments()
	for i := range request {
		if request[i] == model.BailianDimensionNotApplicable || request[i] == "none" {
			continue // request does not constrain this axis
		}
		if candidate[i] != request[i] {
			return false
		}
	}
	return true
}

func (e *BailianV2Engine) componentsForEntry(entryID string) []model.BailianPriceComponent {
	var out []model.BailianPriceComponent
	for _, c := range e.Components {
		if c.EntryID == entryID {
			out = append(out, c)
		}
	}
	return out
}

func (e *BailianV2Engine) rulesForSpec(specID string) []model.BailianRuleSet {
	var out []model.BailianRuleSet
	for _, r := range e.Rules {
		if r.SpecID == specID {
			out = append(out, r)
		}
	}
	return out
}

func hasRule(rules []model.BailianRuleSet, name string) bool {
	for _, r := range rules {
		if r.RuleName == name {
			return true
		}
	}
	return false
}

func arbitrateRules(rules []model.BailianRuleSet, ctx BailianV2QuoteContext) error {
	hasBatch := false
	hasCache := false
	for _, r := range rules {
		if r.RuleName == "BATCH_HALF" {
			hasBatch = true
		}
		if strings.HasPrefix(r.RuleName, "CACHE_") || r.RuleName == "SESSION_CACHE" || r.RuleName == "PROMPT_CACHE" {
			hasCache = true
		}
	}
	if hasBatch && ctx.CallMode == "batch" && hasCache && ctx.CacheMode != "" && ctx.CacheMode != "none" {
		return errors.New("BATCH_HALF and cache mode are mutually exclusive")
	}
	return nil
}

func (e *BailianV2Engine) cacheFactor(cacheMode string, explicitHit, implicitHit bool) decimal.Decimal {
	switch cacheMode {
	case "explicit_create":
		return decimal.NewFromFloat(1.25)
	case "explicit_hit":
		return decimal.NewFromFloat(0.10)
	case "implicit_create":
		return decimal.NewFromFloat(1.00)
	case "implicit_hit":
		return decimal.NewFromFloat(0.20)
	default:
		return decimal.NewFromInt(1)
	}
}

// quantityForItem computes the billable quantity for a component (design §10).
func (e *BailianV2Engine) quantityForItem(item string, entry model.BailianPriceEntry, ctx BailianV2QuoteContext) decimal.Decimal {
	perMillion := decimal.NewFromInt(1000000)
	switch item {
	case model.BailianItemInput, model.BailianItemOutput,
		model.BailianItemCacheHitInput, model.BailianItemCacheCreationInput,
		model.BailianItemOutputText, model.BailianItemOutputAudio:
		switch {
		case entry.BillingUnit == model.BailianUnitAudioTokenPerMillion:
			// 1 second audio = 25 tokens, minimum 25 tokens per second.
			tokens := ctx.Usage.BaseInput + ctx.Usage.OutputTokens
			if tokens == 0 && ctx.Usage.AudioSeconds > 0 {
				tokens = ctx.Usage.AudioSeconds * 25
			}
			return decimal.NewFromInt(tokens).Div(perMillion)
		case strings.Contains(item, "cache_hit"):
			return decimal.NewFromInt(ctx.Usage.CacheRead).Div(perMillion)
		case strings.Contains(item, "cache_creation"):
			return decimal.NewFromInt(ctx.Usage.CacheCreation).Div(perMillion)
		case item == model.BailianItemOutput || item == model.BailianItemOutputText || item == model.BailianItemOutputAudio:
			return decimal.NewFromInt(ctx.Usage.OutputTokens).Div(perMillion)
		default:
			return decimal.NewFromInt(ctx.Usage.BaseInput).Div(perMillion)
		}
	case model.BailianItemImageInput, model.BailianItemImageOutput:
		return decimal.NewFromInt(ctx.Usage.ImageCount)
	case model.BailianItemVideoInput, model.BailianItemVideoOutput:
		return decimal.NewFromInt(ctx.Usage.VideoSeconds)
	case model.BailianItemAudioOutputSecond:
		return decimal.NewFromInt(ctx.Usage.AudioSeconds)
	case model.BailianItemPage:
		return decimal.NewFromInt(ctx.Usage.Pages)
	case model.BailianItemMinute:
		return decimal.NewFromInt(ctx.Usage.Minutes)
	case model.BailianItemCreditInput, model.BailianItemCreditOutput:
		// CREDIT unit: the published cell amount IS the credit count, so the
		// quantity multiplier is 1 and the per-entry credit_rate converts it.
		return decimal.NewFromInt(1)
	case model.BailianItemInvocation:
		return decimal.NewFromInt(1)
	default:
		return decimal.Zero
	}
}

func componentConditionMatches(c model.BailianPriceComponent, ctx BailianV2QuoteContext) bool {
	if c.CondKind == "" {
		return true
	}
	switch strings.ToUpper(c.CondKind) {
	case "THRESHOLD":
		fieldValue := componentConditionField(c.CondField, ctx)
		threshold, err := parseBailianV2ThresholdValue(c.CondValue)
		if err != nil {
			return false
		}
		switch c.CondOp {
		case "le":
			return fieldValue <= threshold
		case "gt":
			return fieldValue > threshold
		case "eq":
			return fieldValue == threshold
		}
	case "ENUM":
		return componentConditionFieldString(c.CondField, ctx) == c.CondValue
	case "TOGGLE":
		return componentConditionFieldString(c.CondField, ctx) == c.CondValue
	}
	return false
}

func componentConditionField(field string, ctx BailianV2QuoteContext) int64 {
	switch field {
	case "input_tokens":
		return ctx.Usage.InputTokensTotal
	case "output_tokens":
		return ctx.Usage.OutputTokens
	case "image_count":
		return ctx.Usage.ImageCount
	case "video_seconds":
		return ctx.Usage.VideoSeconds
	}
	return 0
}

func componentConditionFieldString(field string, ctx BailianV2QuoteContext) string {
	switch field {
	case "output_spec":
		return ctx.OutputSpec
	case "prompt_extend":
		if ctx.PromptExtend == "" {
			return "false"
		}
		return ctx.PromptExtend
	case "input_modality":
		return ctx.InputModality
	}
	return ""
}

// peakOffPeak uses the response END time (design §4.6): 08:00-22:00 peak.
func peakOffPeak(t time.Time) string {
	h := t.Hour()
	if h >= 8 && h < 22 {
		return "peak"
	}
	return "off_peak"
}

func (e *BailianV2Engine) fingerprint(spec *model.BailianPriceSpec, entry *model.BailianPriceEntry, ctx BailianV2QuoteContext) string {
	parts := []string{
		spec.SpecID, entry.EntryID, entry.DimensionKey,
		ctx.ModelID, ctx.Region, fmt.Sprintf("%d", ctx.Usage.InputTokensTotal),
		fmt.Sprintf("%d", ctx.Usage.OutputTokens), ctx.CacheMode,
	}
	return stableHash(parts...)
}
