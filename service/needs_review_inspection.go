package service

import (
	"fmt"
	"sort"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// NeedsReviewRow is one historical needs_review price row, classified for a
// remediation tool. It is read-only: the tool never rewrites a row that needs
// a human decision (tiered prices, missing channel price, unknown reasons).
type NeedsReviewRow struct {
	ModelName         string   `json:"model_name"`
	Provider          string   `json:"provider"`
	Reasons           []string `json:"reasons"`
	ReasonCategories  []string `json:"reason_categories"`
	RawPriceTypes     []string `json:"raw_price_types,omitempty"`
	TierCount         int      `json:"tier_count"`
	HasChannelPrice   bool     `json:"has_channel_price"`
	Executable        bool     `json:"executable"`
	Remediable        bool     `json:"remediable"`
	Classification    string   `json:"classification"`
	RecommendedAction string   `json:"recommended_action"`
	PricingSource     string   `json:"pricing_source"`
	PricingOwner      string   `json:"pricing_owner"`
}

// NeedsReviewInspection is the exported, read-only result for one channel.
type NeedsReviewInspection struct {
	ChannelID   int              `json:"channel_id"`
	Scanned     int              `json:"scanned"`
	NeedsReview int              `json:"needs_review"`
	Summary     map[string]int   `json:"summary"`
	Remediable  []NeedsReviewRow `json:"remediable"`
	Manual      []NeedsReviewRow `json:"needs_human_decision"`
}

// needsReviewClassifications explains why a row is safe or unsafe to auto-fix.
const (
	needsReviewClassRemediable   = "remediable_known_false_positive"
	needsReviewClassNoOfficial   = "manual_no_official_price"
	needsReviewClassNoExecutable = "manual_no_executable_price"
	needsReviewClassTaskBilling  = "manual_task_billing"
	needsReviewClassUnsupported  = "manual_unsupported_price_shape"
	needsReviewClassAmbiguous    = "manual_ambiguous_price_dimensions"
	needsReviewClassTiered       = "manual_tiered_price"
	needsReviewClassNoChannel    = "manual_missing_channel_price"
	needsReviewClassUnknown      = "manual_unknown_reason"
)

// InspectNeedsReviewPricing builds a read-only classification of a channel's
// historical needs_review rows. Rows with multiple/tiered prices or no channel
// quote are explicitly parked for a human; only the single known cross-check
// false-positive reason on an authoritative list price is remediable, and even
// then this function never writes — it only reports what a confirmed apply
// would be allowed to touch.
func InspectNeedsReviewPricing(channelID int) (NeedsReviewInspection, error) {
	result := NeedsReviewInspection{ChannelID: channelID, Summary: map[string]int{}}
	if channelID <= 0 {
		return result, fmt.Errorf("channel id is required")
	}
	if model.DB == nil {
		return result, fmt.Errorf("pricing database is not initialized")
	}
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return result, err
	}
	result.Scanned = len(rows)
	for _, row := range rows {
		if row.PricingStatus != model.ChannelPricingStatusNeedsReview {
			continue
		}
		result.NeedsReview++
		item := NeedsReviewRow{
			ModelName: row.ModelName, Provider: row.Provider,
			PricingSource: row.PricingSource, PricingOwner: row.PricingOwner,
			Classification:    needsReviewClassUnknown,
			RecommendedAction: needsReviewAction(needsReviewClassUnknown),
		}
		var view model.ChannelOfficialPricing
		if err := common.UnmarshalJsonStr(row.NormalizedPricing, &view); err == nil {
			item.Reasons = append([]string(nil), view.ReviewReasons...)
			item.ReasonCategories = needsReviewReasonCategories(view.ReviewReasons)
			item.RawPriceTypes = needsReviewRawPriceTypes(view.Tiers)
			item.TierCount = len(view.Tiers)
			item.HasChannelPrice = view.ChannelPrice != nil && len(view.Tiers) > 0
			item.Classification, item.Remediable = classifyNeedsReviewRow(view, item.HasChannelPrice)
			item.Executable = item.Remediable
			item.RecommendedAction = needsReviewAction(item.Classification)
		}
		result.Summary[item.Classification]++
		if item.Remediable {
			result.Remediable = append(result.Remediable, item)
		} else {
			result.Manual = append(result.Manual, item)
		}
	}
	return result, nil
}

// authoritativeBailianFalsePositive mirrors the narrow rejudge constraint:
// one exact known reason, an authoritative vendor list price, no other reason.
func authoritativeBailianFalsePositive(view model.ChannelOfficialPricing) bool {
	if !model.IsAuthoritativeOfficialList(view) {
		return false
	}
	found := false
	for _, reason := range view.ReviewReasons {
		trimmed := strings.TrimSpace(reason)
		if trimmed == bailianCrossCheckInputDisagreementReason {
			found = true
			continue
		}
		if trimmed != "" {
			return false
		}
	}
	return found
}

// classifyNeedsReviewRow chooses a single primary class while preserving every
// reason category for the operator. It never turns a fail-closed row into a
// remediable one: only the exact cross-check false positive is repairable.
func classifyNeedsReviewRow(view model.ChannelOfficialPricing, hasChannelPrice bool) (string, bool) {
	if authoritativeBailianFalsePositive(view) {
		return needsReviewClassRemediable, true
	}
	joined := strings.ToLower(strings.Join(view.ReviewReasons, " | "))
	switch {
	case len(view.Tiers) == 0 && strings.Contains(joined, "catalog lists no price"):
		return needsReviewClassNoOfficial, false
	case strings.Contains(joined, "no executable price"):
		return needsReviewClassNoExecutable, false
	case strings.Contains(joined, "task billing") || strings.Contains(joined, "duration-based"):
		return needsReviewClassTaskBilling, false
	case strings.Contains(joined, "unsupported price unit") ||
		strings.Contains(joined, "unsupported price type") ||
		strings.Contains(joined, "mixed price units"):
		return needsReviewClassUnsupported, false
	case strings.Contains(joined, "multiple input token prices") ||
		strings.Contains(joined, "multiple output token prices") ||
		strings.Contains(joined, "multiple price ranges") ||
		strings.Contains(joined, "unsupported time band"):
		return needsReviewClassAmbiguous, false
	case len(view.Tiers) > 1:
		return needsReviewClassTiered, false
	case !hasChannelPrice:
		return needsReviewClassNoChannel, false
	default:
		return needsReviewClassUnknown, false
	}
}

func needsReviewReasonCategories(reasons []string) []string {
	categories := map[string]bool{}
	for _, reason := range reasons {
		lower := strings.ToLower(strings.TrimSpace(reason))
		switch {
		case lower == "":
			continue
		case strings.Contains(lower, "catalog lists no price"):
			categories["no_official_price"] = true
		case strings.Contains(lower, "no executable price"):
			categories["no_executable_price"] = true
		case strings.Contains(lower, "task billing") || strings.Contains(lower, "duration-based"):
			categories["task_billing"] = true
		case strings.Contains(lower, "unsupported price unit") || strings.Contains(lower, "unsupported price type"):
			categories["unsupported_price_shape"] = true
		case strings.Contains(lower, "mixed price units"):
			categories["mixed_units"] = true
		case strings.Contains(lower, "multiple input token prices") || strings.Contains(lower, "multiple output token prices"):
			categories["ambiguous_token_dimension"] = true
		case strings.Contains(lower, "multiple price ranges"):
			categories["multi_range"] = true
		case strings.Contains(lower, "unsupported time band"):
			categories["unsupported_time_band"] = true
		case strings.Contains(lower, "multiple tiers"):
			categories["multi_tier"] = true
		default:
			categories["other"] = true
		}
	}
	result := make([]string, 0, len(categories))
	for category := range categories {
		result = append(result, category)
	}
	sort.Strings(result)
	return result
}

func needsReviewRawPriceTypes(tiers []model.ChannelPricingTier) []string {
	seen := map[string]bool{}
	for _, tier := range tiers {
		for _, priceType := range tier.RawPriceTypes {
			trimmed := strings.TrimSpace(priceType)
			if trimmed != "" {
				seen[trimmed] = true
			}
		}
	}
	result := make([]string, 0, len(seen))
	for priceType := range seen {
		result = append(result, priceType)
	}
	sort.Strings(result)
	return result
}

func needsReviewAction(classification string) string {
	switch classification {
	case needsReviewClassRemediable:
		return "apply only after explicit confirmation; rejudge keeps audit fields"
	case needsReviewClassNoOfficial:
		return "upstream catalog has no price; do not fabricate a channel price"
	case needsReviewClassNoExecutable:
		return "no executable upstream price; obtain a manual quote"
	case needsReviewClassTaskBilling:
		return "duration/task-based billing required; do not flatten to tokens"
	case needsReviewClassUnsupported:
		return "unsupported unit or price type; manual quote or parser fix required"
	case needsReviewClassAmbiguous:
		return "map duplicate token dimensions manually; do not pick one silently"
	case needsReviewClassTiered:
		return "keep the tiered shape; decide tier rules manually"
	case needsReviewClassNoChannel:
		return "no channel quote; cannot derive a channel price from the official list"
	default:
		return "unclassified; a human must decide"
	}
}
