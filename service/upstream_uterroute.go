package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// UterRouteUpstreamSnapshotKey stores UterRoute's official catalog and
// billing ratios in an isolated snapshot. It is deliberately separate from
// ModelRatio/ModelPrice/billing_expr: reading or refreshing this snapshot never
// changes what Uter charges on any channel.
const UterRouteUpstreamSnapshotKey = "UterRouteUpstreamSnapshot"

// UterRouteUpstreamHistoryKey stores a bounded change log derived from
// consecutive isolated snapshots. It never stores secrets or absolute prices
// the provider did not publish.
const UterRouteUpstreamHistoryKey = "UterRouteUpstreamPriceHistory"

const upstreamHistoryLimit = 1000

// uterRoutePlaceholderModelRatio marks models whose public model_ratio is a
// placeholder because their real price lives in billing_expr (tiered/media).
const uterRoutePlaceholderModelRatio = 37.5

// Ratio-derived and historical catalog prices are display-only by default.
// Billing from either source requires a separate, explicitly audited product
// authorization; this production-readiness audit does not grant it. The reason
// code is persisted in normalized_pricing.review_reasons so the admin audit can
// prove why the row was parked instead of silently auto-configured.
const uterRouteReferenceBillingNotAuthorizedReason = "REFERENCE_PRICE_BILLING_NOT_AUTHORIZED"

var uterRouteFixedPriceDiscount = regexp.MustCompile(`fixed\(\s*([0-9]+(?:\.[0-9]+)?)\s*\)`)

type UpstreamCapabilityStatus string

const (
	CapabilitySupported          UpstreamCapabilityStatus = "SUPPORTED"
	CapabilityPartial            UpstreamCapabilityStatus = "PARTIAL"
	CapabilityUnsupported        UpstreamCapabilityStatus = "UNSUPPORTED"
	CapabilityManualOnly         UpstreamCapabilityStatus = "MANUAL_ONLY"
	CapabilityNeedsConfiguration UpstreamCapabilityStatus = "NEEDS_CONFIGURATION"
)

type UpstreamProviderCapability struct {
	Status UpstreamCapabilityStatus `json:"status"`
	Detail string                   `json:"detail,omitempty"`
}

type UpstreamProviderCapabilities struct {
	ModelDiscovery      UpstreamProviderCapability `json:"model_discovery"`
	ModelMetadata       UpstreamProviderCapability `json:"model_metadata"`
	OfficialPricing     UpstreamProviderCapability `json:"official_pricing"`
	ChannelPricing      UpstreamProviderCapability `json:"channel_pricing"`
	DiscountInformation UpstreamProviderCapability `json:"discount_information"`
	RegionPricing       UpstreamProviderCapability `json:"region_pricing"`
	TieredPricing       UpstreamProviderCapability `json:"tiered_pricing"`
	MediaPricing        UpstreamProviderCapability `json:"media_pricing"`
	ScheduledSync       UpstreamProviderCapability `json:"scheduled_sync"`

	// Per-dimension pricing coverage. A provider may publish token prices but
	// no per-second media price, so these stay separate from MediaPricing.
	TokenPricing      UpstreamProviderCapability `json:"token_pricing"`
	ImagePricing      UpstreamProviderCapability `json:"image_pricing"`
	VideoPricing      UpstreamProviderCapability `json:"video_pricing"`
	AudioPricing      UpstreamProviderCapability `json:"audio_pricing"`
	PerCallPricing    UpstreamProviderCapability `json:"per_call_pricing"`
	PerSecondPricing  UpstreamProviderCapability `json:"per_second_pricing"`
	PerMinutePricing  UpstreamProviderCapability `json:"per_minute_pricing"`
	DeploymentPricing UpstreamProviderCapability `json:"deployment_pricing"`
}

// floatMoneyPtr converts an upstream float64 price into the exact Money
// pointer used by stored pricing. Nil stays nil (meaning "no published price").
func floatMoneyPtr(value *float64) *model.Money {
	if value == nil {
		return nil
	}
	m := model.MoneyFromFloat(*value)
	return &m
}

func capability(status UpstreamCapabilityStatus, detail string) UpstreamProviderCapability {
	return UpstreamProviderCapability{Status: status, Detail: detail}
}

type UpstreamProvider struct {
	ID           string                       `json:"id"`
	Name         string                       `json:"name"`
	PricingURL   string                       `json:"pricing_url"`
	ModelsURL    string                       `json:"models_url"`
	AuthType     string                       `json:"auth_type"`
	Capabilities UpstreamProviderCapabilities `json:"capabilities"`
	// SourceDocumentation names the endpoint the prices actually come from.
	// Empty means the provider has no authorized price source.
	SourceDocumentation string `json:"source_documentation,omitempty"`
	// SyncFrequency summarizes the scheduler cadence, not a promise per model.
	SyncFrequency string `json:"sync_frequency,omitempty"`
	// LastVerifiedAt is a Unix timestamp set only by a real verification run.
	LastVerifiedAt int64 `json:"last_verified_at,omitempty"`
}

// UterRouteUpstreamURLOption stores the operational endpoint for Uter Route.
// It lives in deployment configuration, so the white-labelled codebase never
// names the supplier.
const UterRouteUpstreamURLOption = "UterRouteUpstreamBaseURL"

// UterRouteReferencePriceBillingOption records the operator's authorization to
// bill from reference prices: upstream rows that publish only billing ratios
// (`DERIVED_FROM_RATIOS`) or only a historical snapshot (`HISTORICAL_SNAPSHOT`).
// The provider's pricing page publishes no absolute price for those rows, but
// `model_ratio * 2` is the gateway's own charging basis
// (`common.QuotaPerUnit = 500000`, i.e. $2/1M at ratio 1), so the reconstructed
// price equals what the gateway actually charges, not a guess.
//
// Fail-closed by default (2026-11-28 operator decision, superseding the earlier
// 2026-11-25 default-authorized policy): ONLY an explicitly recognized truthy
// value authorizes reconstructed-price billing. Unset, an explicit falsy value,
// and any unrecognized value all keep the review gate in force, so a typo can
// never silently re-enable billing. The flag only affects reference rows — it
// never rewrites an operator-entered price, an expression price, or any other
// option, and `NO_UPSTREAM_DISCOUNT` and other hard gates remain in force.
const UterRouteReferencePriceBillingOption = "UterRouteReferencePriceBillingAuthorized"

// uterRouteReferencePriceBillingAuthorized reports whether billing from
// ratio-derived / historical reference prices is authorized. The default is
// fail-closed (2026-11-28 operator decision): only an explicitly recognized
// truthy value authorizes reconstructed price billing. Unset, false, and any
// unrecognized value all keep the review gate in force.
func uterRouteReferencePriceBillingAuthorized() bool {
	value := strings.ToLower(strings.TrimSpace(common.GetOption(UterRouteReferencePriceBillingOption)))
	switch value {
	case "1", "true", "yes", "on":
		return true
	default:
		// Includes "" (unset), false/0/no/off and any typo: fail closed.
		return false
	}
}

// UterRouteUpstreamBaseURL returns the configured endpoint or "" when the
// administrator has not configured it yet.
func UterRouteUpstreamBaseURL() string {
	value := strings.TrimSpace(common.GetOption(UterRouteUpstreamURLOption))
	if value == "" {
		return ""
	}
	if !strings.Contains(value, "://") {
		value = "https://" + value
	}
	return strings.TrimRight(value, "/")
}

// UterRouteUpstreamHost exposes only the host for provider detection.
func UterRouteUpstreamHost() string {
	base := UterRouteUpstreamBaseURL()
	if base == "" {
		return ""
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return ""
	}
	return parsed.Hostname()
}

func uterRoutePricingPageURL() string {
	base := UterRouteUpstreamBaseURL()
	if base == "" {
		return ""
	}
	return base + "/api/pricing"
}

func uterRouteModelsPageURL() string {
	base := UterRouteUpstreamBaseURL()
	if base == "" {
		return ""
	}
	return base + "/v1/models"
}

const (
	// UpstreamPriceBasisRatioOnly means the provider publishes billing ratios
	// (model_ratio / completion_ratio / group_ratio), not an absolute official
	// or discounted list price. No USD price may be inferred from them.
	UpstreamPriceBasisRatioOnly = "UPSTREAM_RATIO_ONLY"
)

// uterRouteLegacyReference indexes the full sync snapshot (when present).
// That snapshot already reconstructs absolute USD prices from billing_expr and
// per-call records, so it is preferred over ratio-derived estimates.
func uterRouteLegacyReference() map[string]UterRouteModelRow {
	snapshot := LoadUterRouteSnapshot()
	if snapshot == nil || len(snapshot.Models) == 0 {
		return nil
	}
	reference := make(map[string]UterRouteModelRow, len(snapshot.Models)*2)
	for _, row := range snapshot.Models {
		if row.Official.Input <= 0 {
			continue
		}
		reference[row.UpstreamName] = row
		if row.LocalName != "" && row.LocalName != row.UpstreamName {
			reference[row.LocalName] = row
		}
	}
	return reference
}

// uterRouteExprPriceLine derives the list price from the provider's tiered
// billing expression. It reuses the same coefficient parser as the full sync:
// coefficients are USD per million tokens (or per second for duration terms),
// not quota-space numbers, so they are taken as-is.
func uterRouteExprPriceLine(expr string) (*UpstreamPriceLine, string) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, ""
	}
	if prices, ok := uterRouteDurationUnitPrices(expr); ok {
		value := prices.Input
		return &UpstreamPriceLine{
			Input: &value, Currency: "USD", Unit: "per_second", PerSecond: true,
		}, "DERIVED_FROM_EXPR"
	}
	prices, ok := uterRouteOfficialUnitPrices(expr)
	if !ok {
		return nil, ""
	}
	line := &UpstreamPriceLine{
		Input:    &prices.Input,
		Currency: "USD",
		Unit:     "per_1m_token",
	}
	if prices.Output > 0 {
		output := prices.Output
		line.Output = &output
	}
	if prices.Cache > 0 {
		cache := prices.Cache
		line.CacheRead = &cache
	}
	if prices.CreateCache > 0 {
		createCache := prices.CreateCache
		line.CacheWrite = &createCache
	}
	uterRouteApplyUnitPriceDimensions(line, prices)
	return line, "DERIVED_FROM_EXPR"
}

// uterRouteApplyUnitPriceDimensions copies the media/reasoning and long cache
// dimensions resolved from a billing expression onto a price line. It is shared
// by the expression-derived official line and the ratio-derived line so the
// official price keeps every dimension the upstream actually prices.
func uterRouteApplyUnitPriceDimensions(line *UpstreamPriceLine, prices uterRouteUnitPrices) {
	if prices.CacheWrite1hPresent {
		value := prices.CacheWrite1h
		line.CacheWrite1h = &value
	}
	if prices.CacheWrite12hPresent {
		value := prices.CacheWrite12h
		line.CacheWrite12h = &value
	}
	if prices.ImagePresent {
		value := prices.Image
		line.ImageInput = &value
	}
	if prices.ImageOutputPresent {
		value := prices.ImageOutput
		line.ImageOutput = &value
	}
	if prices.ImageCachePresent {
		value := prices.ImageCache
		line.ImageCache = &value
	}
	if prices.AudioInputPresent {
		value := prices.AudioInput
		line.AudioInput = &value
	}
	if prices.AudioOutputPresent {
		value := prices.AudioOutput
		line.AudioOutput = &value
	}
}

// uterRouteOfficialLine returns the absolute official price line for a model.
// It prefers the full sync snapshot and only falls back to the documented
// ratio space (model_ratio 1 = $2 / 1M tokens, model_price = USD / call).
func uterRouteOfficialLine(
	item UpstreamModelRecord,
	legacy map[string]UterRouteModelRow,
) (*UpstreamPriceLine, string) {
	// The complete billing expression is the richest live source: it carries
	// context tiers, media duration terms and cache rules that a single ratio
	// cannot represent. It must win before any flat price field.
	if line, status := uterRouteExprPriceLine(item.BillingExpr); line != nil {
		return line, status
	}
	// An explicitly published per-call price is an absolute live price.
	if item.ModelPrice != nil && *item.ModelPrice > 0 {
		value := *item.ModelPrice
		return &UpstreamPriceLine{Input: &value, Currency: "USD", Unit: "per_call", PerCall: true}, "OFFICIAL_API"
	}
	// A ratio is a live multiplier, not an absolute purchase price. Convert it
	// into a clearly-labelled reference so it never masquerades as official or
	// contract cost. This is preferred over a historical snapshot because it is
	// live: media-endpoint models are included too — the upstream's ratio space
	// is $2/1M at ratio 1 for every model, and their historical snapshots are
	// exactly model_ratio * 2. Skipping them used to leave video models with
	// no official price whenever the snapshot was unavailable.
	if item.ModelRatio != nil && *item.ModelRatio > 0 &&
		*item.ModelRatio != uterRoutePlaceholderModelRatio {
		input := *item.ModelRatio * 2
		line := &UpstreamPriceLine{Input: &input, Currency: "USD", Unit: "per_1m_token"}
		if item.CompletionRatio != nil && *item.CompletionRatio > 0 {
			output := input * *item.CompletionRatio
			line.Output = &output
		}
		if item.CacheRatio != nil && *item.CacheRatio > 0 {
			cache := input * *item.CacheRatio
			line.CacheRead = &cache
		}
		if item.CreateCacheRatio != nil && *item.CreateCacheRatio > 0 {
			createCache := input * *item.CreateCacheRatio
			line.CacheWrite = &createCache
		}
		return line, "DERIVED_FROM_RATIOS"
	}
	// A historical snapshot is used only when no live source exists, and it is
	// explicitly labelled so callers can require review or treat it as stale.
	if row, ok := legacy[item.ModelName]; ok && row.Official.Input > 0 {
		value := row.Official.Input
		switch {
		case row.PerSecond:
			return &UpstreamPriceLine{Input: &value, Currency: "USD", Unit: "per_second", PerSecond: true}, "HISTORICAL_SNAPSHOT"
		case row.QuotaType == 1 || row.BillingClass == "per_call":
			return &UpstreamPriceLine{Input: &value, Currency: "USD", Unit: "per_call", PerCall: true}, "HISTORICAL_SNAPSHOT"
		default:
			output := row.Official.Output
			cache := row.Official.Cache
			createCache := row.Official.CreateCache
			return &UpstreamPriceLine{
				Input: &value, Output: &output, CacheRead: &cache, CacheWrite: &createCache,
				Currency: "USD", Unit: "per_1m_token",
			}, "HISTORICAL_SNAPSHOT"
		}
	}
	if strings.TrimSpace(item.BillingExpr) != "" {
		return nil, "UNSUPPORTED_BILLING_EXPR"
	}
	return nil, "RATIO_ONLY_NO_ABSOLUTE_PRICE"
}

// UpstreamPriceLine is an absolute price line. Providers that only publish
// ratios leave this nil instead of guessing a currency or unit.
type UpstreamPriceLine struct {
	Input         *float64 `json:"input,omitempty"`
	Output        *float64 `json:"output,omitempty"`
	CacheRead     *float64 `json:"cache_read,omitempty"`
	CacheWrite    *float64 `json:"cache_write,omitempty"`
	CacheWrite1h  *float64 `json:"cache_write_1h,omitempty"`
	CacheWrite12h *float64 `json:"cache_write_12h,omitempty"`
	ImageInput    *float64 `json:"image_input,omitempty"`
	ImageOutput   *float64 `json:"image_output,omitempty"`
	ImageCache    *float64 `json:"image_cache,omitempty"`
	AudioInput    *float64 `json:"audio_input,omitempty"`
	AudioOutput   *float64 `json:"audio_output,omitempty"`
	Currency      string   `json:"currency,omitempty"`
	Unit          string   `json:"unit,omitempty"`
	PerSecond     bool     `json:"per_second,omitempty"`
	PerImage      bool     `json:"per_image,omitempty"`
	PerCall       bool     `json:"per_call,omitempty"`
}

// LoadUterRouteUpstreamOfficialReference exposes the current isolated
// snapshot's list prices in the ratio-shaped map the plaza consumes. It is the
// authoritative reference for strike-through prices and discount badges.
func LoadUterRouteUpstreamOfficialReference() map[string]map[string]float64 {
	snapshot := LoadUterRouteUpstreamSnapshot()
	if snapshot == nil || len(snapshot.Models) == 0 {
		return nil
	}
	reference := make(map[string]map[string]float64, len(snapshot.Models))
	for _, item := range snapshot.Models {
		line := item.OfficialPrice
		if line == nil || line.Input == nil || *line.Input <= 0 {
			continue
		}
		name := strings.TrimSpace(item.ModelName)
		if name == "" {
			continue
		}
		if line.PerSecond {
			reference[name] = map[string]float64{officialPerSecondField: *line.Input}
			continue
		}
		if line.PerCall {
			reference[name] = map[string]float64{"model_price": *line.Input}
			continue
		}
		entry := map[string]float64{"model_ratio": *line.Input / 2}
		if line.Output != nil && *line.Output > 0 {
			entry["completion_ratio"] = *line.Output / *line.Input
		}
		if line.CacheRead != nil {
			entry["cache_ratio"] = *line.CacheRead / *line.Input
		}
		if line.CacheWrite != nil {
			entry["create_cache_ratio"] = *line.CacheWrite / *line.Input
		}
		// Every dimension priced by the upstream expression must appear in the
		// official reference map. Otherwise the plaza shows a complete Uter
		// price but a partial official price for image/long-cache models.
		uterRouteAddLineRatios(entry, line)
		reference[name] = entry
	}
	return reference
}

// Official-ratio keys for dimensions beyond the four token dimensions. The
// plaza consumes these through officialTierVariablePriceUSD; the names match
// the frontend preset vocabulary (create_cache_1h_ratio, image_ratio, ...).
// img_o / img_cr / image cache and 12h write are published under dedicated
// keys so a complete official price can be reconstructed from one source.
func uterRouteAddLineRatios(entry map[string]float64, line *UpstreamPriceLine) {
	input := *line.Input
	if line.CacheWrite1h != nil {
		entry["create_cache_1h_ratio"] = *line.CacheWrite1h / input
	}
	if line.CacheWrite12h != nil {
		entry["create_cache_12h_ratio"] = *line.CacheWrite12h / input
	}
	if line.ImageInput != nil {
		entry["image_ratio"] = *line.ImageInput / input
	}
	if line.ImageOutput != nil {
		entry["image_output_ratio"] = *line.ImageOutput / input
	}
	if line.ImageCache != nil {
		entry["image_cache_ratio"] = *line.ImageCache / input
	}
	if line.AudioInput != nil {
		entry["audio_ratio"] = *line.AudioInput / input
	}
	if line.AudioOutput != nil {
		entry["audio_completion_ratio"] = *line.AudioOutput / input
	}
}

// UterRouteDiscountGroupDefault is the public billing group used when a
// channel has not selected its Uter Route account group.
const UterRouteDiscountGroupDefault = "default"

// UterRouteDiscountGroupOptionKey 保存每个渠道选定的上游计费组
// （{"<渠道 id>": "<组>"}），只影响该渠道。
// 字面值归 model 所有，便于渠道级联删除原子清理已删渠道的键；
// 此处以别名引用，保证单一定义来源。
const UterRouteDiscountGroupOptionKey = model.UterRouteDiscountGroupOptionKey

// The option stores one JSON object for every channel. A read-modify-write
// without serialization loses another channel's group when two operators save
// at the same time, so all writes share this process lock.
var uterRouteDiscountGroupMu sync.Mutex

// UterRouteDiscountGroups lists the billing groups the provider publishes.
func UterRouteDiscountGroups(snapshot *UpstreamSnapshot) []string {
	if snapshot == nil {
		return nil
	}
	groups := make([]string, 0, len(snapshot.GroupGroupRatio))
	for group := range snapshot.GroupGroupRatio {
		groups = append(groups, group)
	}
	sort.Strings(groups)
	return groups
}

// IsUterRouteDiscountGroup reports whether a group is published by the current
// upstream snapshot. Validation must consider both the flat ratio table and the
// per-group override table; a group present only in one of them is still a
// valid settlement identity.
func IsUterRouteDiscountGroup(snapshot *UpstreamSnapshot, group string) bool {
	if snapshot == nil {
		return false
	}
	group = strings.TrimSpace(group)
	if group == "" {
		return false
	}
	if _, ok := snapshot.GroupRatio[group]; ok {
		return true
	}
	_, ok := snapshot.GroupGroupRatio[group]
	return ok
}

// GetUterRouteDiscountGroup returns the selected upstream billing group for
// one channel.
func GetUterRouteDiscountGroup(channelID int) string {
	if channelID <= 0 {
		return UterRouteDiscountGroupDefault
	}
	raw := strings.TrimSpace(common.GetOption(UterRouteDiscountGroupOptionKey))
	if raw == "" {
		return UterRouteDiscountGroupDefault
	}
	groups := map[string]string{}
	if err := common.UnmarshalJsonStr(raw, &groups); err != nil {
		return UterRouteDiscountGroupDefault
	}
	group := strings.TrimSpace(groups[fmt.Sprintf("%d", channelID)])
	if group == "" {
		return UterRouteDiscountGroupDefault
	}
	return group
}

// UterRouteDiscountGroupOptionValue builds the discount-group option value for
// one channel WITHOUT writing it. The returned map is intended for
// CommitUterRoutePricingVersionWithOptions so a group switch is committed in
// the same transaction as the price rows and ACTIVE version it produced.
func UterRouteDiscountGroupOptionValue(channelID int, group string) (map[string]string, error) {
	if channelID <= 0 {
		return nil, errors.New("channel id is required")
	}
	group = strings.TrimSpace(group)
	if group == "" {
		return nil, errors.New("discount group is required")
	}
	groups := map[string]string{}
	raw := strings.TrimSpace(common.GetOption(UterRouteDiscountGroupOptionKey))
	if raw != "" {
		_ = common.UnmarshalJsonStr(raw, &groups)
	}
	groups[fmt.Sprintf("%d", channelID)] = group
	encoded, err := common.Marshal(groups)
	if err != nil {
		return nil, err
	}
	return map[string]string{UterRouteDiscountGroupOptionKey: string(encoded)}, nil
}

// SetUterRouteDiscountGroup stores the upstream billing group for one
// channel.
func SetUterRouteDiscountGroup(channelID int, group string) error {
	if channelID <= 0 {
		return errors.New("channel id is required")
	}
	group = strings.TrimSpace(group)
	if group == "" {
		return errors.New("discount group is required")
	}
	uterRouteDiscountGroupMu.Lock()
	defer uterRouteDiscountGroupMu.Unlock()
	groups := map[string]string{}
	raw := strings.TrimSpace(common.GetOption(UterRouteDiscountGroupOptionKey))
	if raw != "" {
		_ = common.UnmarshalJsonStr(raw, &groups)
	}
	groups[fmt.Sprintf("%d", channelID)] = group
	encoded, err := common.Marshal(groups)
	if err != nil {
		return err
	}
	return model.UpdateOption(UterRouteDiscountGroupOptionKey, string(encoded))
}

// UterRouteDiscountForModel resolves the upstream discount multiplier for a
// model under the selected billing group. The authoritative rule is the
// pricing card's automatic group chain: the first group in AutoGroups that the
// model enables, with that group's ratio from the group-group table (or the
// flat table as an explicit fallback). A chain hit with an unusable ratio
// fails closed instead of falling through to a lower-priority group.
//
// When the provider publishes no AutoGroups, legacy deterministic resolution
// still applies: equal ratios are unambiguous, differing ratios require
// review. This keeps older snapshots and isolated tests fail-closed.
func UterRouteDiscountForModel(
	snapshot *UpstreamSnapshot,
	item UpstreamModelRecord,
	group string,
) (float64, string, bool) {
	if snapshot == nil {
		return 0, "", false
	}
	group = strings.TrimSpace(group)
	if group == "" {
		group = UterRouteDiscountGroupDefault
	}
	autoGroup, ratio, chainHit, chainOK := resolveUterRouteAutoGroupChain(snapshot, item, group)
	if chainOK {
		return ratio, autoGroup, true
	}
	if chainHit {
		// The pricing card points at a specific auto group, but that group
		// publishes no usable ratio. This is a broken authoritative chain,
		// not an absent one: falling through to another enabled group would
		// guess a settlement identity and misstate the discount.
		return 0, "", false
	}
	// Collect every positive, finite ratio among the model's enable_groups
	// for this channel's group. Upstream serializes enable_groups in unstable
	// order, so ordering can never decide the billing identity.
	//
	// Business rule (production safety): the selected modelGroup must be the
	// one this channel actually settles under. If two enabled groups carry
	// DIFFERENT ratios there is no evidence in the catalog about which one is
	// the real settlement group — picking the lowest would silently misstate
	// both purchase cost and margin. Return false so the caller parks the row
	// in NEEDS_REVIEW instead of guessing. Equal ratios are unambiguous: every
	// candidate resolves to the same price.
	groupResolution := resolveUterRouteGroupRatio(item.EnableGroups, snapshot.GroupGroupRatio[group])
	if groupResolution.ok {
		return groupResolution.ratio, groupResolution.group, true
	}
	if groupResolution.ambiguous {
		// The authoritative group-group table contains candidates for this
		// model but cannot prove which one settles. A clean flat fallback is a
		// different table and must not be used to launder that ambiguity.
		return 0, "", false
	}
	if resolve := resolveUterRouteGroupRatio(item.EnableGroups, snapshot.GroupRatio); resolve.ok {
		return resolve.ratio, resolve.group, true
	}
	return 0, "", false
}

// resolveUterRouteAutoGroupChain implements the pricing card's "automatic
// group chain" contract. Uter settles under the default user group, and the
// card shows the first AutoGroups entry that the model enables. That entry's
// published ratio is the channel discount; no cheaper enabled group may be
// substituted. An enabled first hit with a missing/invalid ratio is a broken
// authoritative chain and must fail closed.
func resolveUterRouteAutoGroupChain(
	snapshot *UpstreamSnapshot,
	item UpstreamModelRecord,
	group string,
) (autoGroup string, ratio float64, hit bool, ok bool) {
	if snapshot == nil || len(snapshot.AutoGroups) == 0 || len(item.EnableGroups) == 0 {
		return "", 0, false, false
	}
	enabled := make(map[string]bool, len(item.EnableGroups))
	for _, modelGroup := range item.EnableGroups {
		modelGroup = strings.TrimSpace(modelGroup)
		if modelGroup != "" {
			enabled[modelGroup] = true
		}
	}
	groupTable := snapshot.GroupGroupRatio[group]
	for _, candidate := range snapshot.AutoGroups {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" || !enabled[candidate] {
			continue
		}
		// A hit makes this group authoritative. hit=true with ok=false is an
		// explicit fail-closed signal; it must not be confused with "no chain
		// hit at all", which may fall back to legacy deterministic resolution.
		hit = true
		if value, exists := groupTable[candidate]; exists {
			if !validUpstreamRatio(value) {
				return "", 0, true, false
			}
			return candidate, value, true, true
		}
		if value, exists := snapshot.GroupRatio[candidate]; exists {
			if !validUpstreamRatio(value) {
				return "", 0, true, false
			}
			return candidate, value, true, true
		}
		return "", 0, true, false
	}
	return "", 0, false, false
}

// billableUterRouteGroups enumerates every upstream group that has a valid
// ratio for this model under the requested user level. A complete mirror must
// write one billable price identity per group: the catalogue publishes all of
// them, and the request's actual settlement group is not known until runtime.
func billableUterRouteGroups(
	snapshot *UpstreamSnapshot,
	item UpstreamModelRecord,
	billingGroup string,
) []string {
	if snapshot == nil {
		return nil
	}
	level := strings.TrimSpace(billingGroup)
	if level == "" {
		level = UterRouteDiscountGroupDefault
	}
	levelTable := snapshot.GroupGroupRatio[level]
	groups := make([]string, 0, len(item.EnableGroups))
	seen := make(map[string]bool, len(item.EnableGroups))
	for _, candidate := range item.EnableGroups {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		if ratio, ok := levelTable[candidate]; ok && validUpstreamRatio(ratio) {
			groups = append(groups, candidate)
			continue
		}
		if ratio, ok := snapshot.GroupRatio[candidate]; ok && validUpstreamRatio(ratio) {
			groups = append(groups, candidate)
		}
	}
	sort.Strings(groups)
	return groups
}

// resolveUterRouteDiscountForRecord resolves the ratio for one explicitly
// requested upstream group. An empty preferredGroup keeps the historical
// automatic-chain resolution used by legacy previews and tests.
func resolveUterRouteDiscountForRecord(
	snapshot *UpstreamSnapshot,
	item UpstreamModelRecord,
	billingGroup string,
	preferredGroup string,
) (float64, string, bool) {
	preferredGroup = strings.TrimSpace(preferredGroup)
	if preferredGroup == "" {
		return UterRouteDiscountForModel(snapshot, item, billingGroup)
	}
	if snapshot == nil {
		return 0, "", false
	}
	enabled := false
	for _, candidate := range item.EnableGroups {
		if strings.TrimSpace(candidate) == preferredGroup {
			enabled = true
			break
		}
	}
	if !enabled || preferredGroup == UterRouteUnresolvedGroup {
		return 0, "", false
	}
	level := strings.TrimSpace(billingGroup)
	if level == "" {
		level = UterRouteDiscountGroupDefault
	}
	if ratio, ok := snapshot.GroupGroupRatio[level][preferredGroup]; ok {
		if !validUpstreamRatio(ratio) {
			return 0, "", false
		}
		return ratio, preferredGroup, true
	}
	if ratio, ok := snapshot.GroupRatio[preferredGroup]; ok {
		if !validUpstreamRatio(ratio) {
			return 0, "", false
		}
		return ratio, preferredGroup, true
	}
	return 0, "", false
}

// UterRouteUnresolvedGroup is never a real upstream group. It is only used
// as a guard so a malformed sentinel cannot be mistaken for a billable group.
const UterRouteUnresolvedGroup = "UNRESOLVED"

type uterRouteGroupResolution struct {
	ratio     float64
	group     string
	ok        bool
	ambiguous bool
}

// resolveUterRouteGroupRatio resolves one ratio table deterministically.
// It returns ok=false when two enabled groups produce different ratios (the
// real settlement group cannot be proven) or when no valid ratio exists.
// When equal ratios make the price unambiguous, the group name is still
// chosen deterministically (lexicographic minimum) so the recorded billing
// identity is independent of the upstream's unstable array order.
func resolveUterRouteGroupRatio(enableGroups []string, table map[string]float64) uterRouteGroupResolution {
	var ratio float64
	groups := make([]string, 0, len(enableGroups))
	seen := make(map[string]bool, len(enableGroups))
	for _, modelGroup := range enableGroups {
		value, exists := table[modelGroup]
		if !exists || seen[modelGroup] {
			continue
		}
		seen[modelGroup] = true
		if !validUpstreamRatio(value) {
			// An enabled group present in the authoritative table with an
			// unusable ratio makes the settlement identity unprovable.
			return uterRouteGroupResolution{ambiguous: true}
		}
		if ratio == 0 {
			ratio = value
		} else if !ratiosEqual(value, ratio) {
			// Different settlement ratios cannot be resolved from the catalog.
			return uterRouteGroupResolution{ambiguous: true}
		}
		groups = append(groups, modelGroup)
	}
	if ratio == 0 || len(groups) == 0 {
		return uterRouteGroupResolution{}
	}
	sort.Strings(groups)
	return uterRouteGroupResolution{ratio: ratio, group: groups[0], ok: true}
}

// validUpstreamRatio rejects zero, negative, NaN and infinite group ratios so
// a malformed upstream document cannot enter the pricing path.
func validUpstreamRatio(ratio float64) bool {
	return ratio > 0 && !math.IsNaN(ratio) && !math.IsInf(ratio, 0)
}

func ratiosEqual(a, b float64) bool {
	return math.Abs(a-b) <= 1e-12*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

// scaleUpstreamPriceLine applies an upstream discount to an absolute price.
func scaleUpstreamPriceLine(line *UpstreamPriceLine, factor float64) *UpstreamPriceLine {
	if line == nil || factor <= 0 {
		return nil
	}
	scale := func(value *float64) *float64 {
		if value == nil {
			return nil
		}
		scaled := *value * factor
		return &scaled
	}
	return &UpstreamPriceLine{
		Input:         scale(line.Input),
		Output:        scale(line.Output),
		CacheRead:     scale(line.CacheRead),
		CacheWrite:    scale(line.CacheWrite),
		CacheWrite1h:  scale(line.CacheWrite1h),
		CacheWrite12h: scale(line.CacheWrite12h),
		ImageInput:    scale(line.ImageInput),
		ImageOutput:   scale(line.ImageOutput),
		ImageCache:    scale(line.ImageCache),
		AudioInput:    scale(line.AudioInput),
		AudioOutput:   scale(line.AudioOutput),
		Currency:      line.Currency,
		Unit:          line.Unit,
		PerSecond:     line.PerSecond,
		PerImage:      line.PerImage,
		PerCall:       line.PerCall,
	}
}

// uterRouteChannelInternalPricing turns a discounted absolute line into the
// channel's default sale price. Tiered or per-second prices cannot be expressed
// in the flat internal form and stay official-only for manual review.
func uterRouteChannelInternalPricing(
	line *UpstreamPriceLine,
	group string,
	modelGroup string,
	factor float64,
) (string, bool) {
	if line == nil || line.Input == nil || *line.Input <= 0 {
		return "", false
	}
	now := time.Now().Unix()
	pricing := model.ChannelInternalPricing{
		Source:             "uterroute-discount",
		DiscountGroup:      group,
		DiscountModelGroup: modelGroup,
		DiscountRatio:      factor,
		UpdatedAt:          now,
	}
	switch {
	case line.PerSecond:
		pricing.Mode = model.ChannelPricingModePerSecond
		pricing.PerSecondUSD = floatMoneyPtr(line.Input)
	case line.PerCall:
		pricing.Mode = model.ChannelPricingModePerCall
		pricing.PerCallUSD = floatMoneyPtr(line.Input)
	case line.PerImage:
		pricing.Mode = model.ChannelPricingModePerCall
		pricing.PerCallUSD = floatMoneyPtr(line.Input)
	default:
		pricing.Mode = model.ChannelPricingModePerMillionTokens
		pricing.InputUSDPerMillion = floatMoneyPtr(line.Input)
		pricing.OutputUSDPerMillion = floatMoneyPtr(line.Output)
		pricing.CacheUSDPerMillion = floatMoneyPtr(line.CacheRead)
		pricing.CreateCacheUSDPerMillion = floatMoneyPtr(line.CacheWrite)
	}
	encoded, err := common.Marshal(pricing)
	if err != nil {
		return "", false
	}
	return string(encoded), true
}

func uterRouteRatioValue(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

// uterRouteChannelExpressionPricing applies the channel discount to the
// complete upstream rule by wrapping it, so every tier and condition keeps its
// own coefficients. Flattening the expression to the first tier would charge
// long-context requests at the short-context price.
func uterRouteChannelExpressionPricing(
	expr string,
	modelName string,
	group string,
	modelGroup string,
	factor float64,
) (string, bool) {
	raw := strings.TrimSpace(expr)
	if raw == "" || factor <= 0 {
		return "", false
	}
	// Scale every price coefficient in place so all tiers/branches receive the
	// discount. A string-level "(expr) * factor" wrap leaves fixed() branches
	// unscaled and is rejected by the billing engine for fixed expressions.
	scaled, ok := scaleBillingExprByFactor(raw, factor)
	if !ok {
		return "", false
	}
	// A task plugin model settles from usage facts only: param()/header() probes
	// are nil there and would silently select the fallback tier. Adapt them to
	// usage conditions, and fail closed when the probe cannot be rewritten.
	scaled, ok = uterRouteAdaptTaskExpr(scaled, modelName)
	if !ok {
		return "", false
	}
	pricing := model.ChannelInternalPricing{
		Mode:               model.ChannelPricingModeTieredExpr,
		BillingExpr:        scaled,
		Source:             "uterroute-discount",
		DiscountGroup:      group,
		DiscountModelGroup: modelGroup,
		DiscountRatio:      factor,
		UpdatedAt:          time.Now().Unix(),
	}
	encoded, err := common.Marshal(pricing)
	if err != nil {
		return "", false
	}
	return string(encoded), true
}

// uterRoutePurchasePricing 是优特-Router ⑤优特进价的唯一构造点。
//
// 输入是 ④渠道售价的 internalPricing（已含上游分组折扣），输出是同一份契约
// 再乘「充值成本率 ÷ USD 汇率」的采购成本。这样 ⑤ 与 ④ 天然逐维同构：同一
// 档位、同一维度集合，只是金额整体放大成本率汇率倍。绝不另取 group_ratio
// 重算，否则同一模型的进价会与售价脱钩。
//
// 任一维度缩放失败、表达式不可执行或契约校验不通过时返回 false，让该模型
// 保持「未配置」，绝不用 ③渠道原价或 ④渠道售价冒充进价。
func uterRoutePurchasePricing(
	channelPricing string,
	channelPriceTier *model.ChannelPricingTier,
	factor decimal.Decimal,
) (string, bool) {
	raw := strings.TrimSpace(channelPricing)
	if raw == "" || !factor.IsPositive() {
		return "", false
	}
	var pricing model.ChannelInternalPricing
	if err := common.UnmarshalJsonStr(raw, &pricing); err != nil {
		return "", false
	}
	if pricing.Mode == model.ChannelPricingModeTieredExpr {
		// 表达式必须逐系数缩放：整体包一层 "(expr) * factor" 会让 fixed()
		// 分支漏乘，计费引擎会直接判为不可执行。
		converted, ok := scaleBillingExprByDecimal(pricing.BillingExpr, factor)
		if !ok {
			return "", false
		}
		pricing.BillingExpr = converted
	}
	scaleChannelInternalPricing(&pricing, factor)
	// tiered_expr 契约只带规则不带金额，运营在「优特进价」列需要看到钱。
	// 用 ④渠道售价的首档（已含上游分组折扣）乘同一因子得到 ⑤ 首档，保证
	// 两列金额同源；完整维度仍由 BillingExpr 承载，缺失维度保持 nil，
	// 绝不用文本价补齐。必须在 scaleChannelInternalPricing 之后写入，
	// 否则会被二次缩放。
	if pricing.Mode == model.ChannelPricingModeTieredExpr && channelPriceTier != nil {
		tier := channelPricingTierAsInternalTier(channelPriceTier)
		scaleChannelInternalTier(&tier, factor)
		pricing.Tiers = []model.ChannelInternalPricingTier{tier}
	}
	// 采购价不是「上游折扣价」：折扣身份只属于 ④，保留原值会让人误读成
	// 进价里还带一层折扣。来源改写为采购专用标识，供写入守卫与审计识别。
	pricing.DiscountGroup = ""
	pricing.DiscountModelGroup = ""
	pricing.DiscountRatio = 0
	pricing.Source = genericPricingRecordSource("uterroute") + "#purchase"
	pricing.UpdatedAt = time.Now().Unix()

	cost := model.ChannelPurchaseCost{
		Pricing:   pricing,
		Verified:  false,
		Source:    pricing.Source,
		UpdatedAt: pricing.UpdatedAt,
	}
	if err := model.GuardPriceWriteBySource("purchase_pricing", cost.Source, model.ChannelPricingOwnerOperator); err != nil {
		return "", false
	}
	if err := model.ValidateChannelPurchaseCost(&cost); err != nil {
		return "", false
	}
	encoded, err := common.Marshal(cost)
	if err != nil {
		return "", false
	}
	return string(encoded), true
}

// channelPricingTierAsInternalTier 把 ④渠道售价的首档 tier 转成采购价的档位
// 形状。两者是同一组维度的两种命名（ChannelPricingTier 用 PerMillionUSD 后缀，
// ChannelInternalPricingTier 用 USDPerMillion 中缀），逐字段搬运即可。任何缺失
// 维度保持 nil，绝不用文本价补齐，否则采购价会凭空多出上游没报的维度。
func channelPricingTierAsInternalTier(tier *model.ChannelPricingTier) model.ChannelInternalPricingTier {
	if tier == nil {
		return model.ChannelInternalPricingTier{}
	}
	return model.ChannelInternalPricingTier{
		RangeName:                             tier.RangeName,
		TimeBand:                              tier.TimeBand,
		MinInputTokens:                        tier.MinInputTokens,
		MaxInputTokens:                        tier.MaxInputTokens,
		InputUSDPerMillion:                    tier.InputPerMillionUSD,
		OutputUSDPerMillion:                   tier.OutputPerMillionUSD,
		CacheUSDPerMillion:                    tier.CachePerMillionUSD,
		CreateCacheUSDPerMillion:              tier.CreateCachePerMillionUSD,
		AudioInputUSDPerMillion:               tier.AudioInputPerMillionUSD,
		AudioOutputUSDPerMillion:              tier.AudioOutputPerMillionUSD,
		ImageInputUSDPerMillion:               tier.ImageInputPerMillionUSD,
		ThinkingInputUSDPerMillion:            tier.ThinkingInputPerMillionUSD,
		ThinkingOutputUSDPerMillion:           tier.ThinkingOutputPerMillionUSD,
		ThinkingCacheUSDPerMillion:            tier.ThinkingCachePerMillionUSD,
		ThinkingCreateCacheUSDPerMillion:      tier.ThinkingCreateCachePerMillionUSD,
		ThinkingImageInputUSDPerMillion:       tier.ThinkingImageInputPerMillionUSD,
		MultiInputOutputUSDPerMillion:         tier.MultiInputOutputPerMillionUSD,
		ThinkingMultiInputOutputUSDPerMillion: tier.ThinkingMultiInputOutputPerMillionUSD,
		PerUnitUSD:                            tier.PerUnitUSD,
		Unit:                                  tier.Unit,
	}
}

// UpstreamModelRecord is one normalized model in the isolated catalog.
type UpstreamModelRecord struct {
	ProviderID         string   `json:"provider_id"`
	UpstreamModelID    string   `json:"upstream_model_id"`
	ModelName          string   `json:"model_name"`
	VendorID           int      `json:"vendor_id,omitempty"`
	VendorName         string   `json:"vendor_name,omitempty"`
	OwnerBy            string   `json:"owner_by,omitempty"`
	QuotaType          int      `json:"quota_type"`
	EnableGroups       []string `json:"enable_groups,omitempty"`
	SupportedEndpoints []string `json:"supported_endpoints,omitempty"`

	// Raw upstream billing inputs. These are ratios, not USD prices.
	ModelRatio       *float64 `json:"model_ratio,omitempty"`
	ModelPrice       *float64 `json:"model_price,omitempty"`
	BillingMode      string   `json:"billing_mode,omitempty"`
	BillingExpr      string   `json:"billing_expr,omitempty"`
	CompletionRatio  *float64 `json:"completion_ratio,omitempty"`
	CacheRatio       *float64 `json:"cache_ratio,omitempty"`
	CreateCacheRatio *float64 `json:"create_cache_ratio,omitempty"`
	// Auxiliary modality/cache dimensions published by the upstream pricing
	// page. Kept verbatim so the catalog is complete and auditable even when
	// the primary billing expression already prices those dimensions.
	// CacheStoragePriceUSD is an absolute USD amount (not a ratio).
	CacheStoragePriceUSD *float64 `json:"cache_storage_price_usd,omitempty"`
	ImageRatio           *float64 `json:"image_ratio,omitempty"`
	AudioRatio           *float64 `json:"audio_ratio,omitempty"`
	Icon                 string   `json:"icon,omitempty"`
	// RawUpstream is the verbatim model row from the provider pricing API.
	// It is an audit mirror only: the pricing identities are still produced by
	// their own authoritative builders and must never be derived from here.
	RawUpstream common.RawMessage `json:"raw_upstream,omitempty"`

	PriceBasis      string             `json:"price_basis"`
	OfficialPrice   *UpstreamPriceLine `json:"official_price"`
	DiscountedPrice *UpstreamPriceLine `json:"discounted_price"`
	Source          string             `json:"source"`
	SourceEndpoint  string             `json:"source_endpoint"`
	PricingVersion  string             `json:"pricing_version,omitempty"`
	PriceStatus     string             `json:"price_status"`
	VerifiedAt      time.Time          `json:"verified_at"`
}

// UpstreamSupportedEndpoint mirrors one endpoint declaration published by the
// provider pricing API. It is display/audit metadata, never a price source.
type UpstreamSupportedEndpoint struct {
	Path   string `json:"path"`
	Method string `json:"method"`
}

// UpstreamSnapshot is the isolated, versioned view of one provider.
type UpstreamSnapshot struct {
	ProviderID         string                               `json:"provider_id"`
	FetchedAt          time.Time                            `json:"fetched_at"`
	PricingVersion     string                               `json:"pricing_version,omitempty"`
	SourceEndpoint     string                               `json:"source_endpoint"`
	PriceBasis         string                               `json:"price_basis"`
	GroupRatio         map[string]float64                   `json:"group_ratio,omitempty"`
	GroupGroupRatio    map[string]map[string]float64        `json:"group_group_ratio,omitempty"`
	AutoGroups         []string                             `json:"auto_groups,omitempty"`
	UsableGroups       map[string]string                    `json:"usable_group,omitempty"`
	SupportedEndpoints map[string]UpstreamSupportedEndpoint `json:"supported_endpoints,omitempty"`
	Models             []UpstreamModelRecord                `json:"models"`
	// RawPayload is the verbatim provider response. It preserves future
	// top-level fields that the typed mirror does not know yet; it is audit
	// data only and never participates in price construction.
	RawPayload common.RawMessage `json:"raw_payload,omitempty"`
	// ExcludedModels lists upstream entries hidden from its own pricing page
	// (no vendor). They are pruned from channels so both counts agree.
	ExcludedModels []string `json:"excluded_models,omitempty"`
}

type uterRoutePublicModel struct {
	ModelName string `json:"model_name"`
	// VendorID is a pointer on purpose: the upstream omits the key entirely
	// for models whose vendor is not in its vendors catalogue (e.g. MiniMax).
	// A missing key means "vendor unlabelled" — a fully priced, servable model
	// — and must NOT be confused with an explicit vendor_id: 0, which the
	// upstream uses to mark models hidden from its own pricing page.
	VendorID               *int     `json:"vendor_id"`
	QuotaType              int      `json:"quota_type"`
	OwnerBy                string   `json:"owner_by"`
	ModelRatio             *float64 `json:"model_ratio"`
	ModelPrice             *float64 `json:"model_price"`
	BillingMode            string   `json:"billing_mode"`
	BillingExpr            string   `json:"billing_expr"`
	CompletionRatio        *float64 `json:"completion_ratio"`
	CacheRatio             *float64 `json:"cache_ratio"`
	CreateCacheRatio       *float64 `json:"create_cache_ratio"`
	CacheStoragePrice      *float64 `json:"cache_storage_price"`
	ImageRatio             *float64 `json:"image_ratio"`
	AudioRatio             *float64 `json:"audio_ratio"`
	Icon                   string   `json:"icon"`
	EnableGroups           []string `json:"enable_groups"`
	SupportedEndpointTypes []string `json:"supported_endpoint_types"`
	PricingVersion         string   `json:"pricing_version"`
}

type uterRoutePublicEndpoint struct {
	Path   string `json:"path"`
	Method string `json:"method"`
}

type uterRoutePublicPricing struct {
	Success           bool                               `json:"success"`
	PricingVersion    string                             `json:"pricing_version"`
	Data              []uterRoutePublicModel             `json:"data"`
	SupportedEndpoint map[string]uterRoutePublicEndpoint `json:"supported_endpoint"`
	Vendors           []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"vendors"`
	GroupRatio      map[string]float64            `json:"group_ratio"`
	GroupGroupRatio map[string]map[string]float64 `json:"group_group_ratio"`
	AutoGroups      []string                      `json:"auto_groups"`
	UsableGroup     map[string]string             `json:"usable_group"`
}

// uterRouteRawPricing keeps the untouched provider rows next to the typed
// parse. Unknown provider fields are exactly what a complete mirror must
// preserve; decoding only into the typed struct would silently drop them.
type uterRouteRawPricing struct {
	Data []common.RawMessage `json:"data"`
}

// PruneHiddenUterRouteModels marks models the upstream hides from its pricing
// page as needing review. The operator's manually selected model list is an
// absolute boundary: a sync may change a selected model's price/status but may
// never remove it from the channel.
func PruneHiddenUterRouteModels(channel *model.Channel, hidden []string) {
	pruneHiddenUterRouteModels(channel, hidden)
}

func pruneHiddenUterRouteModels(channel *model.Channel, hidden []string) {
	if channel == nil || len(hidden) == 0 {
		return
	}
	// Only names the operator actually selected may be touched. dropped already
	// contains both raw hidden names and request aliases that resolve to them.
	_, dropped := pruneHiddenUterRouteModelNames(channel.GetModels(), hidden, channel.GetModelMapping())
	reviewNames := make([]string, 0, len(dropped))
	seen := make(map[string]struct{}, len(dropped))
	for _, name := range dropped {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		reviewNames = append(reviewNames, name)
	}
	if len(reviewNames) == 0 {
		return
	}
	const reason = "UPSTREAM_HIDDEN_MODEL"
	if _, err := model.MarkChannelPricingNeedsReviewForModels(channel.Id, reviewNames, reason); err != nil {
		common.SysError(common.LogText("mark hidden uterroute pricing for review failed: channel_id=%d, error=%v", channel.Id, err))
	}
	// A hidden model may never appear in the generated fetch rows, so its
	// review-only row has to be created here. Preserve any official payload the
	// channel already has; only the review gate and billable price are changed.
	existing := make(map[string]model.ChannelModelPricing)
	if rows, err := model.ListChannelModelPricing(channel.Id); err == nil {
		for _, row := range rows {
			existing[row.ModelName] = row
		}
	}
	now := time.Now().Unix()
	records := make([]model.ChannelOfficialPricingRecord, 0, len(reviewNames))
	for _, name := range reviewNames {
		view := model.ChannelOfficialPricing{
			Currency: "USD", Source: "uterroute-official",
			NeedsReview: true, ReviewReasons: []string{reason}, FetchedAt: now,
		}
		officialRaw := ""
		if row, ok := existing[name]; ok {
			officialRaw = row.OfficialPricing
			if row.Currency != "" {
				view.Currency = row.Currency
			}
			if row.NormalizedPricing != "" &&
				common.UnmarshalJsonStr(row.NormalizedPricing, &view) == nil {
				view.NeedsReview = true
				found := false
				for _, item := range view.ReviewReasons {
					if item == reason {
						found = true
						break
					}
				}
				if !found {
					view.ReviewReasons = append(view.ReviewReasons, reason)
				}
			}
		}
		encoded, err := common.Marshal(view)
		if err != nil {
			continue
		}
		records = append(records, model.ChannelOfficialPricingRecord{
			ChannelId: channel.Id, Provider: "uterroute", ModelName: name,
			Currency: view.Currency, OfficialPricing: officialRaw,
			NormalizedPricing: string(encoded), Source: "uterroute-official",
			FetchedAt: now,
		})
	}
	if len(records) == 0 {
		return
	}
	// review-only 行必须走显式非发布写入口；带销售价的快照应在此处失败，
	// 不能借普通 upsert 变成可计费价格。
	if _, err := model.UpsertChannelOfficialPricingForReview(records); err != nil {
		common.SysError(common.LogText("persist hidden uterroute review rows failed: channel_id=%d, error=%v", channel.Id, err))
	}
}

// pruneHiddenUterRouteModelNames resolves each configured request name through
// model_mapping before comparing it with the upstream hidden list. A batch
// redirect stores aliases in channel.Models, so comparing raw names used to
// leave hidden upstream models enabled under their aliases.
func pruneHiddenUterRouteModelNames(current, hidden []string, modelMapping string) ([]string, []string) {
	hiddenSet := make(map[string]struct{}, len(hidden))
	for _, name := range hidden {
		if key := normalizeUterRouteModelKey(name); key != "" {
			hiddenSet[key] = struct{}{}
		}
	}
	var mapping map[string]string
	if strings.TrimSpace(modelMapping) != "" {
		_ = common.UnmarshalJsonStr(modelMapping, &mapping)
	}
	kept := make([]string, 0, len(current))
	dropped := make([]string, 0, len(current))
	for _, name := range current {
		upstream, cyclic := followUterRouteModelMapping(mapping, name)
		if cyclic || upstream == "" {
			upstream = name
		}
		if _, drop := hiddenSet[normalizeUterRouteModelKey(upstream)]; drop {
			dropped = append(dropped, name)
			continue
		}
		kept = append(kept, name)
	}
	return kept, dropped
}

// FetchUterRouteUpstream fetches the public pricing document and normalizes
// it without writing any Uter model price. baseURL is injectable for tests;
// production callers pass the empty string.
func FetchUterRouteUpstream(ctx context.Context, baseURL string) (*UpstreamSnapshot, error) {
	baseURL = uterRoutePricingOrigin(baseURL)
	endpoint := baseURL + "/api/pricing"
	if _, err := validateUpstreamEndpoint(endpoint); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	client := newUpstreamHTTPClient(30 * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch uterroute pricing: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("uterroute pricing returned HTTP %d: %s", resp.StatusCode, truncateBailianBody(body))
	}

	var payload uterRoutePublicPricing
	if err := common.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode uterroute pricing: %w", err)
	}
	var rawPayload uterRouteRawPricing
	if err := common.Unmarshal(body, &rawPayload); err != nil {
		return nil, fmt.Errorf("decode raw uterroute pricing: %w", err)
	}
	if len(rawPayload.Data) != len(payload.Data) {
		return nil, errors.New("uterroute pricing raw row count mismatch")
	}
	if !payload.Success {
		return nil, errors.New("uterroute pricing returned success=false")
	}
	if len(payload.Data) == 0 {
		return nil, errors.New("uterroute pricing returned no models")
	}

	vendorNames := make(map[int]string, len(payload.Vendors))
	for _, vendor := range payload.Vendors {
		vendorNames[vendor.ID] = vendor.Name
	}
	supportedEndpoints := make(map[string]UpstreamSupportedEndpoint, len(payload.SupportedEndpoint))
	for name, endpoint := range payload.SupportedEndpoint {
		supportedEndpoints[name] = UpstreamSupportedEndpoint{
			Path:   endpoint.Path,
			Method: endpoint.Method,
		}
	}

	now := time.Now().UTC()
	legacy := uterRouteLegacyReference()
	snapshot := &UpstreamSnapshot{
		ProviderID:         "uterroute",
		FetchedAt:          now,
		PricingVersion:     payload.PricingVersion,
		SourceEndpoint:     endpoint,
		PriceBasis:         UpstreamPriceBasisRatioOnly,
		GroupRatio:         payload.GroupRatio,
		GroupGroupRatio:    payload.GroupGroupRatio,
		AutoGroups:         payload.AutoGroups,
		UsableGroups:       payload.UsableGroup,
		SupportedEndpoints: supportedEndpoints,
		RawPayload:         append(common.RawMessage(nil), body...),
		Models:             make([]UpstreamModelRecord, 0, len(payload.Data)),
	}
	for i, item := range payload.Data {
		rawUpstream := append(common.RawMessage(nil), rawPayload.Data[i]...)
		if len(strings.TrimSpace(string(rawUpstream))) == 0 {
			return nil, fmt.Errorf("uterroute pricing row %d has no raw payload", i)
		}
		name := strings.TrimSpace(item.ModelName)
		if name == "" {
			continue
		}
		// Only an EXPLICIT vendor_id <= 0 marks a model hidden from the
		// upstream pricing page. A missing key (nil) means the vendor is simply
		// not in the upstream's vendors catalogue — those models still carry
		// complete pricing and must be kept. Treating nil as hidden used to
		// drop MiniMax models and delete their channel rows on sync.
		if item.VendorID != nil && *item.VendorID <= 0 {
			snapshot.ExcludedModels = append(snapshot.ExcludedModels, name)
			continue
		}
		vendorID := 0
		if item.VendorID != nil {
			vendorID = *item.VendorID
		}
		record := UpstreamModelRecord{
			ProviderID:           snapshot.ProviderID,
			UpstreamModelID:      name,
			ModelName:            name,
			VendorID:             vendorID,
			VendorName:           vendorNames[vendorID],
			OwnerBy:              item.OwnerBy,
			QuotaType:            item.QuotaType,
			EnableGroups:         item.EnableGroups,
			SupportedEndpoints:   item.SupportedEndpointTypes,
			ModelRatio:           item.ModelRatio,
			ModelPrice:           item.ModelPrice,
			BillingMode:          item.BillingMode,
			BillingExpr:          item.BillingExpr,
			CompletionRatio:      item.CompletionRatio,
			CacheRatio:           item.CacheRatio,
			CreateCacheRatio:     item.CreateCacheRatio,
			CacheStoragePriceUSD: item.CacheStoragePrice,
			ImageRatio:           item.ImageRatio,
			AudioRatio:           item.AudioRatio,
			Icon:                 item.Icon,
			RawUpstream:          rawUpstream,
			PriceBasis:           UpstreamPriceBasisRatioOnly,
			Source:               "official_api",
			SourceEndpoint:       endpoint,
			PricingVersion:       item.PricingVersion,
			VerifiedAt:           now,
		}
		record.OfficialPrice, record.PriceStatus = uterRouteOfficialLine(record, legacy)
		snapshot.Models = append(snapshot.Models, record)
	}
	if len(snapshot.Models) == 0 {
		return nil, errors.New("uterroute pricing contained no usable model names")
	}
	sort.Slice(snapshot.Models, func(i, j int) bool {
		return snapshot.Models[i].UpstreamModelID < snapshot.Models[j].UpstreamModelID
	})
	return snapshot, nil
}

// uterRoutePricingOrigin strips the OpenAI-compatible path operators often
// paste into Base URL (for example a pasted /v1 address) so the public
// pricing endpoint is always requested at the site root.
func uterRoutePricingOrigin(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return UterRouteUpstreamBaseURL()
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return strings.TrimRight(raw, "/")
	}
	return parsed.Scheme + "://" + parsed.Host
}

// SaveUterRouteUpstreamSnapshot persists the isolated snapshot.
func SaveUterRouteUpstreamSnapshot(snapshot *UpstreamSnapshot) error {
	if snapshot == nil {
		return errors.New("uterroute upstream snapshot is nil")
	}
	raw, err := common.Marshal(snapshot)
	if err != nil {
		return err
	}
	return model.UpdateOption(UterRouteUpstreamSnapshotKey, string(raw))
}

// LoadUterRouteUpstreamSnapshot returns the last isolated snapshot.
func LoadUterRouteUpstreamSnapshot() *UpstreamSnapshot {
	raw := strings.TrimSpace(common.GetOption(UterRouteUpstreamSnapshotKey))
	if raw == "" {
		return nil
	}
	var snapshot UpstreamSnapshot
	if err := common.Unmarshal([]byte(raw), &snapshot); err != nil {
		return nil
	}
	return &snapshot
}

// UterRouteSettlementUpstreamGroup resolves the exact upstream group a request
// settles under. It is the runtime counterpart of the group-aware price rows:
// if the authoritative snapshot or group chain cannot prove a group, callers
// must write a non-matching condition and let pricing fail closed instead of
// borrowing the default group's price.
func UterRouteSettlementUpstreamGroup(
	upstreamModelName string,
	billingGroup string,
	modelMapping string,
) (string, bool) {
	snapshot := LoadUterRouteUpstreamSnapshot()
	if snapshot == nil {
		return "", false
	}
	upstreamModelName = strings.TrimSpace(upstreamModelName)
	if upstreamModelName == "" {
		return "", false
	}
	if strings.TrimSpace(modelMapping) != "" {
		var mapping map[string]string
		if err := common.UnmarshalJsonStr(modelMapping, &mapping); err != nil {
			return "", false
		}
		resolved, cyclic := followUterRouteModelMapping(mapping, upstreamModelName)
		if cyclic || resolved == "" {
			return "", false
		}
		upstreamModelName = resolved
	}
	item, ok := findUterRouteModel(snapshot, upstreamModelName)
	if !ok {
		return "", false
	}
	_, group, ok := UterRouteDiscountForModel(snapshot, item, billingGroup)
	if !ok || strings.TrimSpace(group) == "" {
		return "", false
	}
	return strings.TrimSpace(group), true
}

// NormalizeCatalogModelNames de-duplicates model names after separator
// normalization, keeping the first spelling of each model. It is the shared
// helper for catalog fallbacks across all channel types: "claude-fable-5.1"
// and "claude-fable-5-1" are one model, not two look-alike choices.
func NormalizeCatalogModelNames(names []string) []string {
	seen := make(map[string]struct{}, len(names))
	out := make([]string, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		key := normalizeUterRouteModelKey(name)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, name)
	}
	return out
}

// UterRouteCatalogModelNames returns the model IDs from an isolated snapshot.
// It is the built-in fallback catalogue used when the live upstream catalogue
// cannot be reached (or returns nothing) during channel model discovery, so an
// operator can still see and select the models Uter already knows about.
//
// Excluded models (hidden on the upstream pricing page) are kept out, matching
// the live branch which prunes vendor-less entries before they reach the
// selection step. The result is de-duplicated after separator normalization:
// "claude-fable-5.1" and "claude-fable-5-1" are the same model to Uter, so a
// single canonical spelling is emitted instead of two look-alike rows.
func UterRouteCatalogModelNames(snapshot *UpstreamSnapshot) []string {
	if snapshot == nil {
		return nil
	}
	excluded := make(map[string]struct{}, len(snapshot.ExcludedModels))
	for _, name := range snapshot.ExcludedModels {
		excluded[normalizeUterRouteModelKey(name)] = struct{}{}
	}
	seen := make(map[string]struct{}, len(snapshot.Models))
	names := make([]string, 0, len(snapshot.Models))
	for _, record := range snapshot.Models {
		name := strings.TrimSpace(record.UpstreamModelID)
		if name == "" {
			continue
		}
		key := normalizeUterRouteModelKey(name)
		if _, drop := excluded[key]; drop {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		names = append(names, name)
	}
	return names
}

// normalizeUterRouteModelKey folds every common model-name separator into one
// boundary so version spellings such as "claude-fable-5.1" and
// "claude-fable-5-1" compare equal. Case is ignored.
func normalizeUterRouteModelKey(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	prevSep := false
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'A' && c <= 'Z':
			b.WriteByte(c + ('a' - 'A'))
			prevSep = false
		case c == '-' || c == '_' || c == '.' || c == '/' || c == '|' || c == ' ' || c == '\\':
			if !prevSep {
				b.WriteByte(':')
				prevSep = true
			}
		default:
			b.WriteByte(c)
			prevSep = false
		}
	}
	return strings.Trim(b.String(), ":")
}

// UpstreamPriceChange records one detected change between two snapshots.
// Kind is price_changed, model_added, or model_removed.
type UpstreamPriceChange struct {
	ProviderID string `json:"provider_id"`
	ModelID    string `json:"model_id"`
	// Region/DeploymentId identify the exact pricing row when a model is
	// published under several identities.
	Region         string    `json:"region,omitempty"`
	DeploymentId   string    `json:"deployment_id,omitempty"`
	ConditionKey   string    `json:"condition_key,omitempty"`
	Kind           string    `json:"kind"`
	Field          string    `json:"field,omitempty"`
	Old            *float64  `json:"old,omitempty"`
	New            *float64  `json:"new,omitempty"`
	OldText        string    `json:"old_text,omitempty"`
	NewText        string    `json:"new_text,omitempty"`
	DetectedAt     time.Time `json:"detected_at"`
	PricingVersion string    `json:"pricing_version,omitempty"`
}

// UpstreamPriceHistory is the persisted, bounded change log.
type UpstreamPriceHistory struct {
	ProviderID string                `json:"provider_id"`
	Entries    []UpstreamPriceChange `json:"entries"`
}

func upstreamCanonicalFloatMap(input map[string]float64) map[string]float64 {
	if len(input) == 0 {
		return map[string]float64{}
	}
	out := make(map[string]float64, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func upstreamCanonicalNestedFloatMap(input map[string]map[string]float64) map[string]map[string]float64 {
	if len(input) == 0 {
		return map[string]map[string]float64{}
	}
	out := make(map[string]map[string]float64, len(input))
	for key, value := range input {
		out[key] = upstreamCanonicalFloatMap(value)
	}
	return out
}

func upstreamCanonicalStringSlice(input []string) []string {
	if len(input) == 0 {
		return []string{}
	}
	out := make([]string, len(input))
	copy(out, input)
	return out
}

func upstreamConfigText(value any) string {
	encoded, err := common.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(encoded)
}

// DiffUterRouteUpstream compares two isolated snapshots. Only raw upstream
// configuration and ratio fields are compared; an absolute price is never
// derived or stored.
func DiffUterRouteUpstream(prev, next *UpstreamSnapshot) []UpstreamPriceChange {
	if next == nil {
		return nil
	}
	now := time.Now().UTC()
	changes := make([]UpstreamPriceChange, 0)
	appendConfigChange := func(modelID, field, oldText, newText string) {
		if oldText == newText {
			return
		}
		changes = append(changes, UpstreamPriceChange{
			ProviderID: next.ProviderID, ModelID: modelID,
			Kind: "config_changed", Field: field,
			OldText: oldText, NewText: newText,
			DetectedAt: now, PricingVersion: next.PricingVersion,
		})
	}

	var prevGroupRatio map[string]float64
	var prevGroupGroupRatio map[string]map[string]float64
	var prevAutoGroups []string
	var prevExcludedModels []string
	if prev != nil {
		prevGroupRatio = prev.GroupRatio
		prevGroupGroupRatio = prev.GroupGroupRatio
		prevAutoGroups = prev.AutoGroups
		prevExcludedModels = prev.ExcludedModels
	}
	appendConfigChange("", "group_ratio",
		upstreamConfigText(upstreamCanonicalFloatMap(prevGroupRatio)),
		upstreamConfigText(upstreamCanonicalFloatMap(next.GroupRatio)))
	appendConfigChange("", "group_group_ratio",
		upstreamConfigText(upstreamCanonicalNestedFloatMap(prevGroupGroupRatio)),
		upstreamConfigText(upstreamCanonicalNestedFloatMap(next.GroupGroupRatio)))
	appendConfigChange("", "auto_groups",
		upstreamConfigText(upstreamCanonicalStringSlice(prevAutoGroups)),
		upstreamConfigText(upstreamCanonicalStringSlice(next.AutoGroups)))
	appendConfigChange("", "excluded_models",
		upstreamConfigText(upstreamCanonicalStringSlice(prevExcludedModels)),
		upstreamConfigText(upstreamCanonicalStringSlice(next.ExcludedModels)))

	prevByName := make(map[string]UpstreamModelRecord)
	if prev != nil {
		for _, item := range prev.Models {
			prevByName[item.ModelName] = item
		}
	}
	nextNames := make(map[string]struct{}, len(next.Models))
	for _, item := range next.Models {
		nextNames[item.ModelName] = struct{}{}
		before, existed := prevByName[item.ModelName]
		if !existed {
			changes = append(changes, UpstreamPriceChange{
				ProviderID: next.ProviderID, ModelID: item.ModelName,
				Kind: "model_added", DetectedAt: now, PricingVersion: next.PricingVersion,
			})
			continue
		}
		appendConfigChange(item.ModelName, "enable_groups",
			upstreamConfigText(upstreamCanonicalStringSlice(before.EnableGroups)),
			upstreamConfigText(upstreamCanonicalStringSlice(item.EnableGroups)))
		if strings.TrimSpace(before.BillingExpr) != strings.TrimSpace(item.BillingExpr) ||
			strings.TrimSpace(before.BillingMode) != strings.TrimSpace(item.BillingMode) {
			changes = append(changes, UpstreamPriceChange{
				ProviderID: next.ProviderID, ModelID: item.ModelName,
				Kind: "rule_changed", Field: "billing_expr",
				OldText: before.BillingExpr, NewText: item.BillingExpr,
				DetectedAt: now, PricingVersion: next.PricingVersion,
			})
		}
		for _, field := range []struct {
			name string
			old  *float64
			new  *float64
		}{
			{"model_ratio", before.ModelRatio, item.ModelRatio},
			{"model_price", before.ModelPrice, item.ModelPrice},
			{"completion_ratio", before.CompletionRatio, item.CompletionRatio},
			{"cache_ratio", before.CacheRatio, item.CacheRatio},
			{"create_cache_ratio", before.CreateCacheRatio, item.CreateCacheRatio},
		} {
			if upstreamRatioEqual(field.old, field.new) {
				continue
			}
			changes = append(changes, UpstreamPriceChange{
				ProviderID: next.ProviderID, ModelID: item.ModelName,
				Kind: "price_changed", Field: field.name,
				Old: field.old, New: field.new,
				DetectedAt: now, PricingVersion: next.PricingVersion,
			})
		}
	}
	for _, item := range prevByName {
		if _, exists := nextNames[item.ModelName]; exists {
			continue
		}
		changes = append(changes, UpstreamPriceChange{
			ProviderID: next.ProviderID, ModelID: item.ModelName,
			Kind: "model_removed", DetectedAt: now, PricingVersion: next.PricingVersion,
		})
	}
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].ModelID != changes[j].ModelID {
			return changes[i].ModelID < changes[j].ModelID
		}
		if changes[i].Kind != changes[j].Kind {
			return changes[i].Kind < changes[j].Kind
		}
		return changes[i].Field < changes[j].Field
	})
	return changes
}

func upstreamRatioEqual(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return math.Abs(*a-*b) < 1e-12
}

// AppendUterRouteUpstreamHistory merges new changes into the bounded log.
// upstreamPriceChangeDedupeKey identifies one logical change across retries.
// DetectedAt is intentionally excluded: a sync that appends history before the
// snapshot write fails must not create a second entry with a newer timestamp.
func upstreamPriceChangeDedupeKey(change UpstreamPriceChange) string {
	encoded, err := common.Marshal([]any{
		change.ProviderID, change.ModelID, change.Region, change.DeploymentId, change.ConditionKey,
		change.Kind, change.Field, change.Old, change.New,
		change.OldText, change.NewText, change.PricingVersion,
	})
	if err != nil {
		return fmt.Sprintf("%s|%s|%s", change.ProviderID, change.ModelID, change.Kind)
	}
	return string(encoded)
}

func AppendUterRouteUpstreamHistory(providerID string, changes []UpstreamPriceChange) error {
	history := LoadUterRouteUpstreamHistory()
	if history == nil {
		history = &UpstreamPriceHistory{ProviderID: providerID}
	}
	seen := make(map[string]bool, len(history.Entries))
	for _, entry := range history.Entries {
		seen[upstreamPriceChangeDedupeKey(entry)] = true
	}
	for _, change := range changes {
		key := upstreamPriceChangeDedupeKey(change)
		if seen[key] {
			continue
		}
		seen[key] = true
		history.Entries = append(history.Entries, change)
	}
	if len(history.Entries) > upstreamHistoryLimit {
		history.Entries = history.Entries[len(history.Entries)-upstreamHistoryLimit:]
	}
	raw, err := common.Marshal(history)
	if err != nil {
		return err
	}
	return model.UpdateOption(UterRouteUpstreamHistoryKey, string(raw))
}

// LoadUterRouteUpstreamHistory returns the persisted change log.
func LoadUterRouteUpstreamHistory() *UpstreamPriceHistory {
	raw := strings.TrimSpace(common.GetOption(UterRouteUpstreamHistoryKey))
	if raw == "" {
		return nil
	}
	var history UpstreamPriceHistory
	if err := common.Unmarshal([]byte(raw), &history); err != nil {
		return nil
	}
	return &history
}

// UterRouteNormalizedPricing is stored in the per-channel pricing row.
// It intentionally has no absolute price: the provider publishes ratios only.
type UterRouteNormalizedPricing struct {
	PriceBasis         string                        `json:"price_basis"`
	Currency           string                        `json:"currency"`
	Unit               string                        `json:"unit"`
	QuotaType          int                           `json:"quota_type"`
	ModelRatio         *float64                      `json:"model_ratio,omitempty"`
	ModelPrice         *float64                      `json:"model_price,omitempty"`
	CompletionRatio    *float64                      `json:"completion_ratio,omitempty"`
	CacheRatio         *float64                      `json:"cache_ratio,omitempty"`
	CreateCacheRatio   *float64                      `json:"create_cache_ratio,omitempty"`
	EnableGroups       []string                      `json:"enable_groups,omitempty"`
	GroupRatio         map[string]float64            `json:"group_ratio,omitempty"`
	GroupGroupRatio    map[string]map[string]float64 `json:"group_group_ratio,omitempty"`
	OfficialPrice      *UpstreamPriceLine            `json:"official_price"`
	DiscountedPrice    *UpstreamPriceLine            `json:"discounted_price"`
	ChannelPrice       *UpstreamPriceLine            `json:"channel_price"`
	DiscountGroup      string                        `json:"discount_group,omitempty"`
	DiscountModelGroup string                        `json:"discount_model_group,omitempty"`
	DiscountRatio      *float64                      `json:"discount_ratio,omitempty"`
	PriceStatus        string                        `json:"price_status"`
	NeedsReview        bool                          `json:"needs_review"`
	ReviewReasons      []string                      `json:"review_reasons,omitempty"`
}

// UterRouteChannelPricingRecords builds channel-scoped official records.
// Only models the channel actually serves are written, and the provider's
// ratios are preserved as ratios rather than converted into a fake USD price.
func UterRouteChannelPricingRecords(
	snapshot *UpstreamSnapshot,
	channelID int,
	channelModels []string,
	billingGroup string,
) ([]model.ChannelOfficialPricingRecord, error) {
	return UterRouteChannelPricingRecordsWithMapping(
		snapshot, channelID, channelModels, billingGroup, "",
	)
}

// UterRouteChannelPricingRecordsForAllGroupsWithMapping writes one billable
// price identity per upstream group published for each model. Preview, sync
// and backfill must use this form once multi-group mirroring is enabled; the
// legacy single-group builder remains only for focused compatibility tests.
func UterRouteChannelPricingRecordsForAllGroupsWithMapping(
	snapshot *UpstreamSnapshot,
	channelID int,
	channelModels []string,
	billingGroup string,
	modelMapping string,
) ([]model.ChannelOfficialPricingRecord, error) {
	return uterRouteChannelPricingRecordsWithMappingAndGroups(
		snapshot, channelID, channelModels, billingGroup, modelMapping, true,
	)
}

// UterRouteChannelPricingRecordsWithMapping is the mapping-aware form. After a
// (batch) redirect the channel's model list holds request names while the
// upstream catalogue holds raw model names. Matching the two directly drops
// every redirected model from the pricing table, so the billing readiness panel
// reports them as "(missing)" even though the upstream publishes a price.
//
// Resolve each requested name through model_mapping first, look the catalogue
// up by the resolved upstream name, and key the stored row by the request name
// the channel actually serves — that is the name callers bill against.
func UterRouteChannelPricingRecordsWithMapping(
	snapshot *UpstreamSnapshot,
	channelID int,
	channelModels []string,
	billingGroup string,
	modelMapping string,
) ([]model.ChannelOfficialPricingRecord, error) {
	return uterRouteChannelPricingRecordsWithMappingAndGroups(
		snapshot, channelID, channelModels, billingGroup, modelMapping, false,
	)
}

func uterRouteChannelPricingRecordsWithMappingAndGroups(
	snapshot *UpstreamSnapshot,
	channelID int,
	channelModels []string,
	billingGroup string,
	modelMapping string,
	allGroups bool,
) ([]model.ChannelOfficialPricingRecord, error) {
	// Channel id 0 is the read-only preview used by the create wizard, which
	// must show real official/channel prices before any channel row exists.
	// The id is only written into the row and never used as a lookup here, so
	// a negative id stays invalid while 0 is safe.
	if snapshot == nil || channelID < 0 {
		return nil, errors.New("uterroute snapshot and channel id are required")
	}

	var mapping map[string]string
	if strings.TrimSpace(modelMapping) != "" {
		if err := common.UnmarshalJsonStr(modelMapping, &mapping); err != nil {
			// A malformed mapping is not evidence of model identity: falling
			// back to the request name would let an alias inherit an unrelated
			// supplier's price. Fail closed so the channel enters review.
			return nil, fmt.Errorf("invalid Uter Route model_mapping: %w", err)
		}
	}

	// raw upstream name -> request names this channel exposes for it.
	requestNamesByUpstream := make(map[string][]string, len(channelModels))
	seenRequest := make(map[string]bool, len(channelModels))
	for _, name := range channelModels {
		name = strings.TrimSpace(name)
		if name == "" || seenRequest[name] {
			continue
		}
		seenRequest[name] = true
		upstream, cyclic := followUterRouteModelMapping(mapping, name)
		if cyclic || upstream == "" {
			upstream = name
		}
		requestNamesByUpstream[upstream] = append(requestNamesByUpstream[upstream], name)
	}

	records := make([]model.ChannelOfficialPricingRecord, 0, len(snapshot.Models))
	// ⑤优特进价因子只解析一次：没有任何模型命中时不得因为设置非法而让预览
	// 报错，所以这里提前解析一次 + fail-closed。
	//
	// 2026-12-11 用户裁决的优特-Router 六价口径：
	//   ④渠道售价 = ② × group_ratio（Dreamrouter 上游即真实美元，不除汇率）
	//   ⑤优特进价 = ④ × 充值成本率 ÷ USD汇率（采购成本以人民币付出，须换回真实美元）
	// 因此 ⑤ 的 factor 是「充值成本率 ÷ USD汇率」，由 provider 专属成本率解析；
	// 只有 ④ 去掉了汇率除法，⑤ 的汇率换算必须保留，两者互不干扰。
	channelFactor, err := currentUterAPICreditChannelFactorForProvider("uterroute")
	if err != nil {
		return nil, fmt.Errorf("Uter Route purchase cost factor: %w", err)
	}
	// 保真镜像 L1 规范只解析一次：每个价格行携带自己模型的 ModelSpec，
	// 供展示与审计按维度回溯；文档级折扣表与择组规则另行落库。
	mirrorL1, err := BuildUterRouteMirrorL1(snapshot)
	if err != nil {
		return nil, fmt.Errorf("Uter Route mirror L1: %w", err)
	}
	for _, item := range snapshot.Models {
		servedNames := requestNamesByUpstream[item.ModelName]
		if len(channelModels) > 0 && len(servedNames) == 0 {
			continue
		}
		if len(servedNames) == 0 {
			servedNames = []string{item.ModelName}
		}
		for _, servedName := range servedNames {
			groups := []string{""}
			if allGroups {
				groups = billableUterRouteGroups(snapshot, item, billingGroup)
				if len(groups) == 0 {
					groups = []string{""}
				}
			}
			for _, upstreamGroup := range groups {
				officialView, internalPricing, channelSalePricing := uterRouteChannelOfficialPricingWithSaleContract(
					snapshot, item, snapshot.FetchedAt.Unix(), billingGroup, upstreamGroup,
				)
				// L1 规范按上游模型名落库：同一上游模型被映射成多个请求名时，
				// 每行都携带同一份原语镜像，禁止按请求名重新解析。
				if spec, ok := mirrorL1.Spec(item.ModelName); ok {
					if encoded, marshalErr := common.Marshal(spec); marshalErr == nil {
						officialView.MirrorSpec = encoded
					} else {
						return nil, fmt.Errorf("%s: encode mirror spec: %w", item.ModelName, marshalErr)
					}
					// L2 展示契约与 L1 原语同事务写入同一行：定价卡片、详情页与比较 API
					// 只消费该视图，禁止再从旧标量或原始表达式复算第二套价格。
					view := BuildUterRouteMirrorPriceView(snapshot, mirrorL1, spec)
					if encoded, marshalErr := common.Marshal(view); marshalErr == nil {
						officialView.MirrorPriceView = encoded
					} else {
						return nil, fmt.Errorf("%s: encode mirror price view: %w", item.ModelName, marshalErr)
					}
					// ④渠道售价的多档真值同样只能来自镜像视图；旧链路的
					// channel_price_tiers 为空会让详情页丢失 480p/768p 等档位。
					tiers := view.GroupTiers("default")
					if upstreamGroup != "" {
						tiers = view.GroupTiersFor(billingGroup, upstreamGroup)
					}
					if len(tiers) > 0 {
						officialView.ChannelPriceTiers = tiers
					}
				}
				// ②优特官方价与优特-Claude 共用同一构造点：billing_expr 首档系数
				// 原值，不乘上游分组折扣。优特-Router 的渠道销售价由分组折扣单独
				// 生成，因此这里必须写未折扣的系数，否则批量定价选「优特官方价」
				// 作基准时会拿到折后价，角标分母与真实官方价错位。
				// NeedsReview 只阻断自动计费，不隐藏官方价，所以不受它约束。
				setBrandedCardOriginalPrice(&officialView, item.BillingExpr, "uterroute")
				// 上游没有 billing_expr 的模型（MiniMax-M2.5 的倍率参考价、
				// 图片/视频模型的 model_price 绝对价）仍会在同一行给出合法的
				// official_price 首档。②优特官方价与③渠道原价必须从这一同源档位
				// 建立，否则同一模型会出现②缺失、③连锁缺失的字段不一致。
				// 这里只补品牌展示身份，不能写回 Tiers：Tiers 是①官网官方价，
				// 必须由全局权威参考链独占；needs_review 仍由 internalPricing 门控。
				if officialView.CardOriginalPrice == nil &&
					strings.TrimSpace(item.BillingExpr) == "" &&
					item.OfficialPrice != nil && item.OfficialPrice.Input != nil {
					tier := uterRoutePricingTier(item.OfficialPrice)
					tier.RangeName = "card_original"
					officialView.CardOriginalPrice = &tier
				}
				// 完全镜像上游：原始整行随 normalized_pricing 一起落库，供审计与
				// 未来新增上游字段时消费；它不参与任何金额生成或覆盖。
				officialView.RawUpstream = item.RawUpstream
				// 定价函数同时返回门控后的 ⑥计费契约与未门控的 ④售价契约。
				// needs_review 只清空 internalPricing，不能一起删掉 ④：⑤优特进价
				// 的唯一来源是 ④ × 充值成本率 ÷ USD汇率，RATIO_ONLY / DERIVED_FROM_RATIOS
				// 模型即使待核，也必须有与④逐维同构的采购价字段。
				if officialView.NeedsReview {
					internalPricing = ""
				}
				officialRaw, err := common.Marshal(item)
				if err != nil {
					return nil, err
				}
				normalizedRaw, err := common.Marshal(officialView)
				if err != nil {
					return nil, err
				}
				record := model.ChannelOfficialPricingRecord{
					ChannelId:         channelID,
					Provider:          "uterroute",
					ModelName:         servedName,
					Currency:          "USD",
					OfficialPricing:   string(officialRaw),
					NormalizedPricing: string(normalizedRaw),
					InternalPricing:   internalPricing,
					Source:            "uterroute-official",
					FetchedAt:         snapshot.FetchedAt.Unix(),
				}
				// 分组是价格身份，不是展示备注。全量镜像必须为同一模型写出互不
				// 覆盖的多行；relay 再按本次请求命中的真实上游组精确选行。
				if upstreamGroup != "" {
					resolvedGroup := strings.TrimSpace(officialView.DiscountModelGroup)
					if resolvedGroup == "" {
						resolvedGroup = upstreamGroup
					}
					record.ConditionKey = model.UpstreamGroupConditionKey(resolvedGroup)
				}
				// 2026-12-11 用户裁决的优特-Router 六价口径：
				//   ②渠道原价 = 系数原值；③优特原价 = ②（不乘成本率/汇率）
				//   ④渠道售价 = ② × 上游分组折扣（Dreamrouter 上游即真实美元，不除汇率）
				//   ⑤优特进价 = ④ × 充值成本率 ÷ USD汇率
				//   ⑥优特售价 = 定价规则产物（internalPricing 计费表达式）
				// ④的 channelSalePricing 已经含上游分组折扣（discount），⑤对同一份
				// 契约乘「成本率÷汇率」即可保证与展示的④逐维同构；不再另取
				// group_ratio 重算，也不在④上二次除汇率。
				// ④ 契约为空（无上游分组折扣 / 无价）时不写采购价，前端按
				// 「未配置」展示，绝不用 ③ 优特原价冒充进价。needs_review 只清空
				// ⑥计费字段，不清空这里的 ④契约，待核模型也必须字段齐全。
				if strings.TrimSpace(channelSalePricing) != "" {
					if purchasePricing, ok := uterRoutePurchasePricing(
						channelSalePricing, officialView.ChannelPrice, channelFactor,
					); ok {
						record.PurchasePricing = purchasePricing
					}
				}
				// 2026-12-11 用户裁决：Dreamrouter 上游本身就是真实美元标价
				// （billing_expr 系数 $10/$50 即真实美元，不是 credit dollars 面值），
				// 因此 ④渠道售价绝不能再除 USD 汇率。此前这里套用了 Uter-API/xxapi
				// 的「credit dollars ÷ 汇率 → 真实美元」公式，把 $6 缩成 $0.89686，
				// 再经批量定价反算原价（$0.89686/0.6=$1.49477）与 discount_plus 0.1
				// 生成 ⑥=$1.046 —— relay 按此扣款导致每笔少收约 6.69 倍。
				// 现在 ②=首档原值（$10）、④=②×group_ratio（$6）、⑥=定价规则产物
				// （discount_plus: $6+$10×0.1=$7）全部保持上游真实美元语义，不再
				// 做汇率缩放。⑤优特进价由 channelFactor（充值成本率 ÷ USD汇率）
				// 生成，保留用户最新定义的汇率换算，与④的修正互不干扰。
				// officialView 已由上面的构造函数写入 ChannelPrice，NormalizedPricing
				// 在 record 构造时一次性编码，不再二次改写。
				records = append(records, record)
			}
		}
	}
	// ③优特原价 = ②渠道原价，由唯一写入器产出，且与保存/定时同步共用同一入口：
	// 本函数同时服务创建前预览（channelID=0）和上游同步落库，若只在一侧补写
	// 会出现同一模型在「获取价格」页与定价页显示不同价格。setBrandedChannelOriginalPricing
	// 已忽略入参因子，恒等复制②，成本率/汇率都不进入③。
	if len(records) > 0 {
		if err := setBrandedChannelOriginalPricing(records, channelFactor, "uterroute"); err != nil {
			return nil, err
		}
	}
	return records, nil
}

// followUterRouteModelMapping mirrors the relay's model_mapping walk: visited
// set cycle detection, self-map stops at the current hop, a non-self cycle is
// reported so the caller can fall back to the request name.
func followUterRouteModelMapping(mapping map[string]string, start string) (string, bool) {
	current := start
	visited := map[string]bool{current: true}
	for {
		mapped, exists := mapping[current]
		if !exists || mapped == "" {
			return current, false
		}
		if visited[mapped] {
			if mapped == current {
				return current, false
			}
			return "", true
		}
		visited[mapped] = true
		current = mapped
	}
}

// uterRoutePricingTier converts one absolute price line into the stored tier
// shape shared by official and channel prices.
func uterRoutePricingTier(line *UpstreamPriceLine) model.ChannelPricingTier {
	tier := model.ChannelPricingTier{RangeName: "base", Unit: line.Unit}
	switch line.Unit {
	case "per_second":
		tier.PerUnitUSD = floatMoneyPtr(line.Input)
		tier.Unit = "per_second"
	case "per_call":
		tier.PerUnitUSD = floatMoneyPtr(line.Input)
		tier.Unit = "per_call"
	default:
		tier.InputPerMillionUSD = floatMoneyPtr(line.Input)
		tier.OutputPerMillionUSD = floatMoneyPtr(line.Output)
		tier.CachePerMillionUSD = floatMoneyPtr(line.CacheRead)
		tier.CreateCachePerMillionUSD = floatMoneyPtr(line.CacheWrite)
		tier.CreateCache1hPerMillionUSD = floatMoneyPtr(line.CacheWrite1h)
		tier.CreateCache12hPerMillionUSD = floatMoneyPtr(line.CacheWrite12h)
		tier.ImageInputPerMillionUSD = floatMoneyPtr(line.ImageInput)
		tier.ImageOutputPerMillionUSD = floatMoneyPtr(line.ImageOutput)
		tier.ImageCachePerMillionUSD = floatMoneyPtr(line.ImageCache)
		tier.AudioInputPerMillionUSD = floatMoneyPtr(line.AudioInput)
		tier.AudioOutputPerMillionUSD = floatMoneyPtr(line.AudioOutput)
		tier.Unit = "per_1m_token"
	}
	return tier
}

// uterRouteOfficialTierFromUnits builds the undiscounted official reference
// tier from unit prices resolved out of an upstream expression. This is the
// single construction point shared by the normal path and the review-only
// fallback, so the two can never drift into different official prices again.
// Per-second models keep the dedicated per_second field (raw USD/second) and
// never write a token ratio.
func uterRouteOfficialTierFromUnits(units uterRouteUnitPrices, perSecond bool) model.ChannelPricingTier {
	if perSecond {
		return model.ChannelPricingTier{
			RangeName: "base", Unit: "per_second", PerUnitUSD: floatMoneyPtr(&units.Input),
		}
	}
	tier := model.ChannelPricingTier{RangeName: "base", Unit: "per_1m_token"}
	tier.InputPerMillionUSD = floatMoneyPtr(&units.Input)
	if units.OutputPresent {
		tier.OutputPerMillionUSD = floatMoneyPtr(&units.Output)
	}
	if units.CachePresent {
		tier.CachePerMillionUSD = floatMoneyPtr(&units.Cache)
	}
	if units.CreateCachePresent {
		tier.CreateCachePerMillionUSD = floatMoneyPtr(&units.CreateCache)
	}
	uterRouteApplyUnitPriceDimensionsToTier(&tier, units)
	return tier
}

// uterRouteApplyUnitPriceDimensionsToTier copies the media/reasoning and long
// cache dimensions onto a normalized tier. The *_Present flags matter: an
// explicit `c * 0` or `img_o * 0` is a priced-at-zero dimension that must still
// appear, so presence is tracked separately from the value.
func uterRouteApplyUnitPriceDimensionsToTier(tier *model.ChannelPricingTier, units uterRouteUnitPrices) {
	uterRouteApplyUnitPriceDimensionsToTierScaled(tier, units, 1)
}

// uterRouteApplyUnitPriceDimensionsToTierScaled is the single implementation
// behind every expression→tier conversion. The token dimensions (p/c/cr/cc) are
// scaled by the caller before this runs, so the remaining dimensions must take
// the same factor; otherwise ②卡片原价 / ④渠道销售价 keep 5m cache-write but
// silently drop cc1h/cc12h/img/audio, and the plaza card shows a full Uter
// price next to an incomplete official price.
func uterRouteApplyUnitPriceDimensionsToTierScaled(tier *model.ChannelPricingTier, units uterRouteUnitPrices, factor float64) {
	if tier == nil || factor <= 0 {
		return
	}
	set := func(target **model.Money, present bool, value float64) {
		if !present {
			return
		}
		scaled := value * factor
		*target = floatMoneyPtr(&scaled)
	}
	set(&tier.CreateCache1hPerMillionUSD, units.CacheWrite1hPresent, units.CacheWrite1h)
	set(&tier.CreateCache12hPerMillionUSD, units.CacheWrite12hPresent, units.CacheWrite12h)
	set(&tier.ImageInputPerMillionUSD, units.ImagePresent, units.Image)
	set(&tier.ImageOutputPerMillionUSD, units.ImageOutputPresent, units.ImageOutput)
	set(&tier.ImageCachePerMillionUSD, units.ImageCachePresent, units.ImageCache)
	set(&tier.AudioInputPerMillionUSD, units.AudioInputPresent, units.AudioInput)
	set(&tier.AudioOutputPerMillionUSD, units.AudioOutputPresent, units.AudioOutput)
}

// ensureUterRouteOfficialTiers restores the official reference tier on any
// review-only early-return path. The official price is the upstream-published
// absolute catalogue price: it is independent of whether this channel's
// discount group can be resolved, and independent of whether automatic billing
// is authorised. Parking a row in NEEDS_REVIEW must stop automatic charging,
// NOT hide the official price from operators — otherwise the channel wizard's
// "Official price" column wrongly reads "Not available" even though the
// snapshot carries a complete official price. This defer covers every return
// path, including branches added in the future.
func ensureUterRouteOfficialTiers(view *model.ChannelOfficialPricing, item UpstreamModelRecord) {
	if len(view.Tiers) > 0 {
		return
	}
	if raw := strings.TrimSpace(item.BillingExpr); raw != "" && item.PriceStatus != "HISTORICAL_SNAPSHOT" {
		normalized := NormalizeUpstreamExpression(raw)
		if units, ok := uterRouteOfficialUnitPrices(normalized.Raw); ok {
			view.Tiers = []model.ChannelPricingTier{uterRouteOfficialTierFromUnits(units, false)}
			view.Unit = "per_1m_token"
			return
		}
		if units, ok := uterRouteDurationUnitPrices(normalized.Raw); ok {
			view.Tiers = []model.ChannelPricingTier{uterRouteOfficialTierFromUnits(units, true)}
			view.Unit = "per_second"
			return
		}
	}
	if line := item.OfficialPrice; line != nil && line.Input != nil {
		view.Tiers = []model.ChannelPricingTier{uterRoutePricingTier(line)}
		view.Unit = line.Unit
	}
}

// uterRouteChannelOfficialPricing is the billing-facing form used by audits
// and tests: it returns the normalized view and the contract that may enable
// billing. Purchase-cost generation must use
// uterRouteChannelOfficialPricingWithSaleContract so the review gate cannot
// hide the ④ sales contract that ⑤ must mirror.
func uterRouteChannelOfficialPricing(
	snapshot *UpstreamSnapshot,
	item UpstreamModelRecord,
	fetchedAt int64,
	billingGroup string,
) (model.ChannelOfficialPricing, string) {
	view, billingPricing, _ := uterRouteChannelOfficialPricingWithSaleContract(
		snapshot, item, fetchedAt, billingGroup, "",
	)
	return view, billingPricing
}

// uterRouteChannelOfficialPricingWithSaleContract converts the upstream price
// line into the channel pricing table's normalized view. Derived prices stay
// reviewable so an operator can audit the ratio-to-price conversion before
// billing. The second return is the gated ⑥ billing contract; the third is the
// ungated ④ sales contract used only to mirror ⑤ purchase cost. ④ is never
// written as a billable price by this function.
func uterRouteChannelOfficialPricingWithSaleContract(
	snapshot *UpstreamSnapshot,
	item UpstreamModelRecord,
	fetchedAt int64,
	billingGroup string,
	preferredGroup string,
) (view model.ChannelOfficialPricing, billingPricing string, channelSalePricing string) {
	view = model.ChannelOfficialPricing{
		Currency:  "USD",
		Unit:      "unknown",
		Source:    uterRoutePriceSource(item.PriceStatus),
		FetchedAt: fetchedAt,
	}
	// 官方价全局唯一：与 Uter-API / 阿里百炼同一条规则——上游网关
	// （/api/pricing）发布的任何金额，包括 official_price、表达式系数和
	// model_ratio 推导值，都只是渠道报价，不是厂商官方列表价。官方价字段
	// 必须留给全局官方参考链（厂商官网 > models.dev > LiteLLM），否则渠道
	// 倍率会长期冒充官方价，官方价富化也会因为「已有 tiers」跳过真源。
	// 渠道价仍由本函数按分组倍率单独计算并保留。
	// 与 Uter-API 共用同一价格身份清理入口：网关金额只留 ChannelPrice，
	// Tiers 由独立权威参考链注入。provider 身份仍保持 "uterroute"。
	defer func() { rewriteGatewayOfficialPriceForProvider(&view, "uterroute") }()
	switch item.PriceStatus {
	case "BILLING_EXPR", "DERIVED_FROM_EXPR":
		view.PriceKind = "BILLING_EXPRESSION"
	case "DERIVED_FROM_RATIOS":
		view.PriceKind = "RATIO_ONLY"
		if item.ModelRatio != nil && *item.ModelRatio > 0 {
			view.RatioBasis = &model.ChannelRatioBasis{
				RawRatio:           *item.ModelRatio,
				RawCompletionRatio: uterRouteRatioValue(item.CompletionRatio),
				BasisUSDPerMillion: model.MoneyFromFloat(2),
				Formula:            "reference_only: usd_per_1m = model_ratio * 2",
				FormulaVersion:     "uterroute-ratio-v1",
			}
		}
	case "HISTORICAL_SNAPSHOT":
		view.PriceKind = "HISTORICAL_SNAPSHOT"
	default:
		view.PriceKind = "OFFICIAL_ABSOLUTE"
	}
	line := item.OfficialPrice
	expressionRule := strings.TrimSpace(item.BillingExpr) != "" &&
		item.PriceStatus != "HISTORICAL_SNAPSHOT"
	if expressionRule {
		// The complete executable rule is the price contract even when the
		// provider publishes no flattened absolute line for it.
		normalized := NormalizeUpstreamExpression(item.BillingExpr)
		view.Unit = "expression"
		view.BillingMode = "tiered_expr"
		view.BillingExpr = normalized.Raw
		view.ExpressionHash = normalized.Hash
		view.ExpressionStatus = normalized.Status
		view.ExpressionError = normalized.Error
		if !normalized.Executable {
			view.NeedsReview = true
			view.ReviewReasons = []string{"UNSUPPORTED_UPSTREAM_EXPRESSION"}
			return view, "", ""
		}
		group := strings.TrimSpace(billingGroup)
		if group == "" {
			group = UterRouteDiscountGroupDefault
		}
		discount, modelGroup, ok := resolveUterRouteDiscountForRecord(snapshot, item, group, preferredGroup)
		if !ok {
			view.NeedsReview = true
			view.ReviewReasons = append(view.ReviewReasons, "NO_UPSTREAM_DISCOUNT")
			return view, "", ""
		}
		view.DiscountGroup = group
		view.DiscountModelGroup = modelGroup
		view.DiscountRatio = &discount
		// The expression carries official unit coefficients. Expose the
		// discounted absolute reference so the pricing page can show the
		// channel price separately from the official expression.
		if units, ok := uterRouteOfficialUnitPrices(normalized.Raw); ok {
			// The expression coefficients are the upstream official unit
			// prices. Keep the undiscounted tier as the official reference and
			// store the group-discounted tier separately as the channel price.
			view.Tiers = []model.ChannelPricingTier{uterRouteOfficialTierFromUnits(units, false)}

			tier := model.ChannelPricingTier{RangeName: "channel", Unit: "per_1m_token"}
			input := units.Input * discount
			tier.InputPerMillionUSD = floatMoneyPtr(&input)
			if units.OutputPresent {
				output := units.Output * discount
				tier.OutputPerMillionUSD = floatMoneyPtr(&output)
			}
			if units.CachePresent {
				cache := units.Cache * discount
				tier.CachePerMillionUSD = floatMoneyPtr(&cache)
			}
			if units.CreateCachePresent {
				createCache := units.CreateCache * discount
				tier.CreateCachePerMillionUSD = floatMoneyPtr(&createCache)
			}
			// Keep every media/reasoning and long-cache dimension on the
			// channel tier too, scaled by the same group discount, so the
			// Uter price is as complete as the official expression.
			scaledUnits := units
			scaledUnits.Input *= discount
			scaledUnits.Output *= discount
			scaledUnits.Cache *= discount
			scaledUnits.CreateCache *= discount
			scaledUnits.Image *= discount
			scaledUnits.ImageOutput *= discount
			scaledUnits.ImageCache *= discount
			scaledUnits.AudioInput *= discount
			scaledUnits.AudioOutput *= discount
			scaledUnits.CacheWrite1h *= discount
			scaledUnits.CacheWrite12h *= discount
			uterRouteApplyUnitPriceDimensionsToTier(&tier, scaledUnits)
			view.ChannelPrice = &tier
		} else if units, ok := uterRouteDurationUnitPrices(normalized.Raw); ok {
			view.Tiers = []model.ChannelPricingTier{uterRouteOfficialTierFromUnits(units, true)}
			perSecond := units.Input * discount
			view.ChannelPrice = &model.ChannelPricingTier{
				RangeName: "channel", Unit: "per_second", PerUnitUSD: floatMoneyPtr(&perSecond),
			}
		}
		internalPricing, priced := uterRouteChannelExpressionPricing(
			item.BillingExpr, item.ModelName, group, modelGroup, discount,
		)
		if !priced {
			view.NeedsReview = true
			view.ReviewReasons = append(view.ReviewReasons, "EXPRESSION_DISCOUNT_UNVERIFIED")
			return view, "", ""
		}
		if isUterRouteReferencePriceStatus(item.PriceStatus) {
			markUterRouteReferencePriceReview(&view, item.PriceStatus)
			if view.NeedsReview {
				// ④契约已经生成；只把⑥计费契约按门控清空，⑤仍可镜像④。
				return view, "", internalPricing
			}
		}
		return view, internalPricing, internalPricing
	}
	if line == nil || line.Input == nil {
		view.NeedsReview = true
		reason := "ABSENT_ABSOLUTE_PRICE"
		if item.PriceStatus == "UNSUPPORTED_BILLING_EXPR" {
			reason = "UNSUPPORTED_BILLING_EXPR"
		}
		view.ReviewReasons = []string{reason}
		return view, "", ""
	}
	view.Unit = line.Unit
	expressionRule = false
	switch item.PriceStatus {
	case "BILLING_EXPR", "DERIVED_FROM_EXPR":
		// Keep the complete rule. A flattened coefficient view is a reference
		// only and must never become the billing price.
		normalized := NormalizeUpstreamExpression(item.BillingExpr)
		view.Unit = "expression"
		view.BillingMode = "tiered_expr"
		view.BillingExpr = normalized.Raw
		view.ExpressionHash = normalized.Hash
		view.ExpressionStatus = normalized.Status
		view.ExpressionError = normalized.Error
		if !normalized.Executable {
			view.NeedsReview = true
			view.ReviewReasons = []string{"UNSUPPORTED_UPSTREAM_EXPRESSION"}
			return view, "", ""
		}
		expressionRule = true
	case "DERIVED_FROM_RATIOS":
		// The upstream supplies an official_price derived from its ratios.
		// Expose it as a reference tier so the page is not blank; whether it
		// may auto-enable billing follows the operator's authorization (see
		// markUterRouteReferencePriceReview below).
		view.ReviewReasons = []string{"DERIVED_FROM_RATIOS"}
		if line != nil && line.Input != nil {
			view.Tiers = []model.ChannelPricingTier{uterRoutePricingTier(line)}
		}
	case "HISTORICAL_SNAPSHOT":
		view.ReviewReasons = []string{"HISTORICAL_SNAPSHOT"}
		if line != nil && line.Input != nil {
			view.Tiers = []model.ChannelPricingTier{uterRoutePricingTier(line)}
		}
	default:
		view.Tiers = []model.ChannelPricingTier{uterRoutePricingTier(line)}
	}
	group := strings.TrimSpace(billingGroup)
	if group == "" {
		group = UterRouteDiscountGroupDefault
	}
	discount, modelGroup, ok := resolveUterRouteDiscountForRecord(snapshot, item, group, preferredGroup)
	if !ok {
		view.NeedsReview = true
		view.ReviewReasons = append(view.ReviewReasons, "NO_UPSTREAM_DISCOUNT")
		return view, "", ""
	}
	channelLine := scaleUpstreamPriceLine(line, discount)
	var internalPricing string
	priced := false
	if expressionRule {
		internalPricing, priced = uterRouteChannelExpressionPricing(
			item.BillingExpr, item.ModelName, group, modelGroup, discount,
		)
		if priced && !isUterRouteReferencePriceStatus(item.PriceStatus) {
			// The complete, executable rule carries every tier, so the
			// expression itself is the validated price contract.
			view.NeedsReview = false
			view.ReviewReasons = nil
		} else if !priced {
			view.NeedsReview = true
			view.ReviewReasons = append(view.ReviewReasons, "EXPRESSION_DISCOUNT_UNVERIFIED")
		}
		if isUterRouteReferencePriceStatus(item.PriceStatus) {
			markUterRouteReferencePriceReview(&view, item.PriceStatus)
		}
	} else {
		internalPricing, priced = uterRouteChannelInternalPricing(channelLine, group, modelGroup, discount)
		if !priced {
			view.NeedsReview = true
			view.ReviewReasons = append(view.ReviewReasons, "UNSUPPORTED_CHANNEL_PRICE_SHAPE")
		}
		if isUterRouteReferencePriceStatus(item.PriceStatus) {
			// The upstream reference is useful for display and for an explicit
			// operator pricing decision, but it is not a verified purchase cost
			// and must never enable automatic billing by itself.
			markUterRouteReferencePriceReview(&view, item.PriceStatus)
		}
	}
	channelSalePricing = internalPricing
	if view.NeedsReview {
		// Hard gate: a review-only record may never auto-enable billing.
		// ④ sales contract stays available for ⑤ purchase-cost mirroring.
		internalPricing = ""
	}
	channelTier := uterRoutePricingTier(channelLine)
	view.ChannelPrice = &channelTier
	view.DiscountGroup = group
	view.DiscountModelGroup = modelGroup
	view.DiscountRatio = &discount
	return view, internalPricing, channelSalePricing
}

// isUterRouteReferencePriceStatus identifies upstream rows whose absolute
// amount is reconstructed from ratios or copied from a historical snapshot.
// Both are references for humans, not verified purchase costs.
func isUterRouteReferencePriceStatus(status string) bool {
	return status == "DERIVED_FROM_RATIOS" || status == "HISTORICAL_SNAPSHOT"
}

func markUterRouteReferencePriceReview(view *model.ChannelOfficialPricing, status string) {
	// The provenance is always recorded so the pricing page can show that the
	// number was reconstructed, not published. Only the billing gate follows
	// the operator's authorization flag.
	view.ReviewReasons = appendUterRouteReviewReason(view.ReviewReasons, status)
	if !uterRouteReferencePriceBillingAuthorized() {
		view.NeedsReview = true
		view.ReviewReasons = appendUterRouteReviewReason(
			view.ReviewReasons, uterRouteReferenceBillingNotAuthorizedReason,
		)
	}
}

func appendUterRouteReviewReason(reasons []string, reason string) []string {
	for _, existing := range reasons {
		if existing == reason {
			return reasons
		}
	}
	return append(reasons, reason)
}

func uterRoutePriceSource(status string) string {
	switch status {
	case "BILLING_EXPR", "DERIVED_FROM_EXPR":
		return "uterroute-expression"
	case "OFFICIAL_API":
		return "uterroute-official-api"
	case "HISTORICAL_SNAPSHOT":
		return "uterroute-historical-snapshot"
	case "DERIVED_FROM_RATIOS":
		return "uterroute-ratio-reference"
	default:
		return "uterroute-ratio-only"
	}
}
