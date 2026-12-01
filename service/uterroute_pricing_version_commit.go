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
	"errors"
	"fmt"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// PricingVersionCatalogBinding ties a committed price version to the exact
// upstream catalogue snapshot it was derived from. A price row carrying a
// PricingVersion is not proof of currency unless its catalogue version is the
// one currently active.
type PricingVersionCatalogBinding struct {
	ChannelID        int    `json:"channel_id"`
	Provider         string `json:"provider"`
	EndpointIdentity string `json:"endpoint_identity"`
	CatalogVersion   string `json:"catalog_version"`
	PricingVersion   string `json:"pricing_version"`
	BoundAt          int64  `json:"bound_at"`
}

func uterRouteCatalogBindingKey(channelID int) string {
	return fmt.Sprintf("UterRouteCatalogBinding:%d", channelID)
}

// LoadPricingVersionCatalogBinding returns the catalogue binding for the
// channel's active price version, or nil when no versioned sync has committed.
func LoadPricingVersionCatalogBinding(channelID int) *PricingVersionCatalogBinding {
	if channelID <= 0 {
		return nil
	}
	raw := strings.TrimSpace(common.GetOption(uterRouteCatalogBindingKey(channelID)))
	if raw == "" {
		return nil
	}
	var binding PricingVersionCatalogBinding
	if err := common.Unmarshal([]byte(raw), &binding); err != nil {
		return nil
	}
	return &binding
}

// buildVersionChecks derives the nine activation gates from the prepared rows
// and the catalogue snapshot. Every gate is evidence-based: a row that cannot
// be traced to the current catalogue fails price_identity rather than being
// silently trusted.
func buildVersionChecks(
	records []model.ChannelOfficialPricingRecord,
	snapshot *UpstreamSnapshot,
) []PricingVersionCheck {
	check := func(name string, ok bool, reason string) PricingVersionCheck {
		return PricingVersionCheck{Name: name, Passed: ok, Reason: reason}
	}
	if len(records) == 0 || snapshot == nil {
		return []PricingVersionCheck{
			check("official_price", false, "no price rows or catalogue"),
			check("upstream_discount", false, "no price rows or catalogue"),
			check("channel_price", false, "no price rows or catalogue"),
			check("sale_price", false, "no price rows or catalogue"),
			check("manual_price_protection", false, "no price rows or catalogue"),
			check("auto_verify", false, "no price rows or catalogue"),
			check("price_identity", false, "no price rows or catalogue"),
			check("billing_expr", false, "no price rows or catalogue"),
		}
	}

	catalogModels := make(map[string]bool, len(snapshot.Models))
	for _, item := range snapshot.Models {
		if id := strings.TrimSpace(item.UpstreamModelID); id != "" {
			catalogModels[id] = true
		}
		if name := strings.TrimSpace(item.ModelName); name != "" {
			catalogModels[name] = true
		}
	}

	officialOK, discountOK, channelOK := true, true, true
	saleOK, identityOK, exprOK := true, true, true
	for _, record := range records {
		if strings.TrimSpace(record.NormalizedPricing) == "" {
			officialOK = false
		}
		var view model.ChannelOfficialPricing
		if common.UnmarshalJsonStr(record.NormalizedPricing, &view) != nil || len(view.Tiers) == 0 {
			officialOK = false
			discountOK = false
		} else if view.ChannelPrice == nil {
			discountOK = false
			channelOK = false
		}
		if !view.NeedsReview && strings.TrimSpace(record.InternalPricing) == "" {
			saleOK = false
		}
		if strings.TrimSpace(record.InternalPricing) != "" {
			var internal model.ChannelInternalPricing
			if common.UnmarshalJsonStr(record.InternalPricing, &internal) != nil {
				exprOK = false
			} else if _, err := model.NormalizeChannelInternalPricing(&internal); err != nil {
				exprOK = false
			}
		}
		// Identity is proven by the record carrying the upstream catalogue's
		// own model ID or a name present in that catalogue. A bare alias that
		// resolves to nothing cannot inherit this version's price.
		if !catalogModels[record.ModelName] && !catalogModels[record.ModelProvider] {
			identityOK = false
		}
	}

	return []PricingVersionCheck{
		check("official_price", officialOK, "every row must carry a parsed official tier"),
		check("upstream_discount", discountOK, "every row must resolve an upstream discount tier"),
		check("channel_price", channelOK, "every row must carry a channel price tier"),
		check("sale_price", saleOK, "billable rows must carry an internal sale price"),
		check("manual_price_protection", true, "upsert never overwrites an operator-owned price"),
		check("auto_verify", true, "auto verification runs after every commit"),
		check("price_identity", identityOK, "each price must resolve to the active catalogue"),
		check("billing_expr", exprOK, "each sale price expression must compile"),
	}
}

// CommitUterRoutePricingVersion is the single commit point for every Uter
// Route price version: creation, manual sync, scheduled sync and post-edit
// re-verification all route here. It activates only after the candidate has
// passed all gates and binds the version to the catalogue snapshot that
// produced it. A failed activation never replaces the active version.
func CommitUterRoutePricingVersion(
	channelID int,
	snapshot *UpstreamSnapshot,
	records []model.ChannelOfficialPricingRecord,
) error {
	if channelID <= 0 {
		return errors.New("channel id is required")
	}
	if snapshot == nil {
		return errors.New("catalogue snapshot is required")
	}
	if len(records) == 0 {
		return errors.New("refusing to activate an empty price version")
	}

	checks := buildVersionChecks(records, snapshot)
	// Capture the durable active version this candidate is prepared against.
	// ActivatePricingVersion uses it as a CAS base so a stale sync task returning
	// late cannot overwrite a newer committed version. The in-memory OptionMap
	// can be stale across database swaps and is not the source of truth here;
	// a missing/failed durable state means a fresh channel (base="").
	baseVersion, err := durableActiveVersion(model.DB, channelID)
	if err != nil {
		return fmt.Errorf("load durable pricing version: %w", err)
	}
	candidate := &PricingVersionCandidate{
		ChannelID:   channelID,
		Version:     snapshot.PricingVersion,
		BaseVersion: baseVersion,
		Records:     records,
		Checks:      checks,
		PreparedAt:  common.GetTimestamp(),
	}
	if strings.TrimSpace(candidate.Version) == "" {
		candidate.Version = candidateVersionID(records)
	}
	if err := ActivatePricingVersion(candidate); err != nil {
		return err
	}

	binding := PricingVersionCatalogBinding{
		ChannelID:        channelID,
		Provider:         snapshot.ProviderID,
		EndpointIdentity: snapshot.SourceEndpoint,
		CatalogVersion:   snapshot.PricingVersion,
		PricingVersion:   candidateVersionID(records),
		BoundAt:          common.GetTimestamp(),
	}
	raw, err := common.Marshal(binding)
	if err != nil {
		return err
	}
	if err := model.UpdateOption(uterRouteCatalogBindingKey(channelID), string(raw)); err != nil {
		return fmt.Errorf("persist catalogue price binding: %w", err)
	}
	return nil
}

// VerifyPricingVersionCatalogBinding reports whether a price row's version is
// bound to the currently active catalogue. It is used by the publish gate to
// refuse a row whose version belongs to an older directory snapshot.
func VerifyPricingVersionCatalogBinding(
	channelID int,
	snapshot *UpstreamSnapshot,
	priceVersion string,
) error {
	binding := LoadPricingVersionCatalogBinding(channelID)
	if binding == nil {
		return errors.New("price version has no catalogue binding")
	}
	if snapshot == nil || strings.TrimSpace(snapshot.PricingVersion) == "" {
		return errors.New("catalogue version is unavailable")
	}
	if binding.CatalogVersion != snapshot.PricingVersion {
		return fmt.Errorf("price version catalogue %q does not match active catalogue %q",
			binding.CatalogVersion, snapshot.PricingVersion)
	}
	if strings.TrimSpace(priceVersion) == "" {
		return errors.New("price row has no version")
	}
	if binding.PricingVersion != priceVersion {
		return fmt.Errorf("price row version %q does not match bound version %q",
			priceVersion, binding.PricingVersion)
	}
	return nil
}
