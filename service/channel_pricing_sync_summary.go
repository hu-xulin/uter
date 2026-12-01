package service

import (
	"sort"
	"time"

	"github.com/uter-ai/uter/model"
)

// ChannelPricingSyncPriceChange is one durable internal-sale-price change
// shown in the "Update settings" panel. Numbers are taken from the persisted
// channel pricing history; nothing is reconstructed from cached presets.
type ChannelPricingSyncPriceChange struct {
	ModelName    string   `json:"model_name"`
	OldInputUSD  *float64 `json:"old_input_usd,omitempty"`
	NewInputUSD  *float64 `json:"new_input_usd,omitempty"`
	OldOutputUSD *float64 `json:"old_output_usd,omitempty"`
	NewOutputUSD *float64 `json:"new_output_usd,omitempty"`
	ChangedAt    int64    `json:"changed_at"`
	Source       string   `json:"source,omitempty"`
}

// ChannelPricingSyncSummary is the operator-facing result of the last
// completed pricing sync for one channel.
type ChannelPricingSyncSummary struct {
	ChannelID      int                             `json:"channel_id"`
	LastSyncAt     int64                           `json:"last_sync_at"`
	PricingVersion string                          `json:"pricing_version,omitempty"`
	ModelAdded     []string                        `json:"model_added"`
	ModelRemoved   []string                        `json:"model_removed"`
	PriceChanges   []ChannelPricingSyncPriceChange `json:"price_changes"`
}

const channelPricingSyncSummaryChangeLimit = 20

func moneyValue(value *model.Money) *float64 {
	if value == nil {
		return nil
	}
	out := value.Float64()
	return &out
}

// GetChannelPricingSyncSummary reads only persisted evidence:
//   - last sync time and price version come from the sync identity;
//   - price changes come from the durable channel pricing history;
//   - model additions/removals come from recorded upstream review entries.
//
// Empty collections are returned as empty arrays (never null) so the UI can
// honestly state that no record exists instead of inventing one.
func GetChannelPricingSyncSummary(channelID int) ChannelPricingSyncSummary {
	out := ChannelPricingSyncSummary{
		ChannelID:    channelID,
		ModelAdded:   []string{},
		ModelRemoved: []string{},
		PriceChanges: []ChannelPricingSyncPriceChange{},
	}
	if channelID <= 0 {
		return out
	}

	if identity := LoadChannelPricingIdentity(channelID); identity != nil {
		out.LastSyncAt = identity.VerifiedAt
		out.PricingVersion = identity.PricingVersion
	}

	history := ListChannelPricingHistory(channelID)
	limit := len(history)
	if limit > channelPricingSyncSummaryChangeLimit {
		limit = channelPricingSyncSummaryChangeLimit
	}
	for _, entry := range history[:limit] {
		change := ChannelPricingSyncPriceChange{
			ModelName: entry.ModelName,
			ChangedAt: entry.ChangedAt.UTC().Unix(),
			Source:    entry.Source,
		}
		if entry.OldPricing != nil {
			change.OldInputUSD = moneyValue(entry.OldPricing.InputUSDPerMillion)
			change.OldOutputUSD = moneyValue(entry.OldPricing.OutputUSDPerMillion)
		}
		if entry.NewPricing != nil {
			change.NewInputUSD = moneyValue(entry.NewPricing.InputUSDPerMillion)
			change.NewOutputUSD = moneyValue(entry.NewPricing.OutputUSDPerMillion)
		}
		out.PriceChanges = append(out.PriceChanges, change)
	}

	addedSet := map[string]bool{}
	removedSet := map[string]bool{}
	for _, status := range []string{
		model.ChannelPricingReviewStatusPending,
		model.ChannelPricingReviewStatusApproved,
	} {
		for _, entry := range ListChannelPricingReviewsByStatus(channelID, status) {
			switch entry.Field {
			case "model_added":
				addedSet[entry.ModelName] = true
			case "model_removed":
				removedSet[entry.ModelName] = true
			}
		}
	}
	for name := range addedSet {
		out.ModelAdded = append(out.ModelAdded, name)
	}
	for name := range removedSet {
		out.ModelRemoved = append(out.ModelRemoved, name)
	}
	sort.Strings(out.ModelAdded)
	sort.Strings(out.ModelRemoved)

	// A history write can share the same second; keep the newest row first.
	sort.SliceStable(out.PriceChanges, func(i, j int) bool {
		if out.PriceChanges[i].ChangedAt != out.PriceChanges[j].ChangedAt {
			return out.PriceChanges[i].ChangedAt > out.PriceChanges[j].ChangedAt
		}
		return out.PriceChanges[i].ModelName < out.PriceChanges[j].ModelName
	})

	// Guard against a clock skew producing a future timestamp in the UI.
	if out.LastSyncAt > time.Now().Unix() {
		out.LastSyncAt = 0
	}
	return out
}
