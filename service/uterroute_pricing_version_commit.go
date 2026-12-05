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
	"strconv"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"gorm.io/gorm"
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
	return model.UterRouteCatalogBindingOptionPrefix + strconv.Itoa(channelID)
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
			discountOK = false
			channelOK = false
		} else {
			var view model.ChannelOfficialPricing
			if common.UnmarshalJsonStr(record.NormalizedPricing, &view) != nil {
				officialOK = false
				discountOK = false
				channelOK = false
			} else {
				evidence := pricingVersionRowContract(view, record.InternalPricing)
				officialOK = officialOK && evidence.official
				discountOK = discountOK && evidence.upstream
				channelOK = channelOK && evidence.channel
				if !view.NeedsReview && strings.TrimSpace(record.InternalPricing) == "" {
					saleOK = false
				}
				if strings.TrimSpace(record.InternalPricing) != "" && !evidence.saleContract {
					exprOK = false
				}
			}
		}
		if strings.TrimSpace(record.PurchasePricing) != "" {
			var cost model.ChannelPurchaseCost
			if common.UnmarshalJsonStr(record.PurchasePricing, &cost) != nil ||
				model.ValidateChannelPurchaseCost(&cost) != nil {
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
		check("official_price", officialOK, "every row must carry a parsed official/reference or upstream quote contract"),
		check("upstream_discount", discountOK, "every billable row must resolve an upstream quote/discount basis; review rows may defer"),
		check("channel_price", channelOK, "every billable row must carry a channel quote or compiled sale contract; review rows may defer"),
		check("sale_price", saleOK, "billable rows must carry an internal sale price"),
		// These two gates are evidence-based, not hardcoded true. The owner
		// rule is probed with representative operator/batch/approved/AUTO rows
		// (a broken overwrite rule fails it), and auto_verify reflects the
		// real post-commit executor the production path runs through. A binary
		// that cannot verify, or that lost operator protection, can no longer
		// activate a price version on a false guarantee.
		check("manual_price_protection", model.ManualPriceProtectionIntact(),
			"owner-aware upsert rule protects operator/batch/approved prices and still refreshes AUTO rows"),
		check("auto_verify", autoVerifyRunner != nil,
			"the wired auto-verification executor runs after every commit"),
		check("price_identity", identityOK, "each price must resolve to the active catalogue"),
		check("billing_expr", exprOK, "each sale price expression must compile"),
	}
}

// CaptureUterRoutePricingBase reads the durable active price version at the
// START of a sync task, before any network fetch or price derivation. The value
// is the base a candidate is prepared against and MUST be captured here rather
// than re-read at commit time: a slow task that fetches an old catalogue but
// commits after a fast task would otherwise read the fast task's new version as
// its base and pass the CAS with an old snapshot. The durable option row is the
// only source of truth — the in-memory OptionMap can be stale across database
// swaps. A missing state means a fresh channel (base="").
func CaptureUterRoutePricingBase(channelID int) (string, error) {
	base, err := durableActiveVersion(model.DB, channelID)
	if err != nil {
		return "", fmt.Errorf("capture durable pricing version: %w", err)
	}
	return base, nil
}

// CommitUterRoutePricingVersion is the single commit point for every Uter
// Route price version: creation, manual sync, scheduled sync and post-edit
// re-verification all route here. It activates only after the candidate has
// passed all gates and binds the version to the catalogue snapshot that
// produced it. A failed activation never replaces the active version.
//
// expectedBase MUST be captured by the caller at task start via
// CaptureUterRoutePricingBase, before the network fetch. Passing a base read at
// commit time defeats the stale-task guard this function exists to enforce.
func CommitUterRoutePricingVersion(
	channelID int,
	snapshot *UpstreamSnapshot,
	records []model.ChannelOfficialPricingRecord,
	expectedBase string,
) error {
	return CommitUterRoutePricingVersionWithOptions(channelID, snapshot, records, expectedBase, nil)
}

// CommitUterRoutePricingVersionWithOptions is the group-switch form. The
// discount-group option map (and any other coupled option) is committed inside
// the SAME activation transaction as the price rows, ACTIVE version and catalogue
// binding. A group switch can therefore never be active against old prices.
func CommitUterRoutePricingVersionWithOptions(
	channelID int,
	snapshot *UpstreamSnapshot,
	records []model.ChannelOfficialPricingRecord,
	expectedBase string,
	extraOptions map[string]string,
) error {
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		return errors.New("Uter Route channel identity is unavailable for pricing commit")
	}
	return CommitUterRoutePricingVersionWithIdentity(
		channelID, snapshot, records, expectedBase, extraOptions,
		model.ChannelConfigFingerprint(channel),
	)
}

// CommitUterRoutePricingVersionWithIdentity adds an in-transaction CAS for the
// channel identity captured before the upstream fetch. The run snapshot guard
// catches drift before publish; this hook closes the final race between that
// guard and the price-row activation transaction.
func CommitUterRoutePricingVersionWithIdentity(
	channelID int,
	snapshot *UpstreamSnapshot,
	records []model.ChannelOfficialPricingRecord,
	expectedBase string,
	extraOptions map[string]string,
	expectedIdentity string,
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

	// UpsertChannelOfficialPricingInTx requires its caller to run the global
	// cross-check BEFORE opening the write transaction (the baseline lookup
	// uses a separate connection and would deadlock a held SQLite writer).
	// Since the version transaction is now the single price-row writer, the
	// cross-check belongs here — otherwise re-priced rows could silently lose
	// their official-price cross-reference.
	model.ApplyOfficialCrossCheckForChannelPricing(records)
	checks := buildVersionChecks(records, snapshot)
	candidate := &PricingVersionCandidate{
		ChannelID:    channelID,
		Version:      snapshot.PricingVersion,
		BaseVersion:  expectedBase,
		Records:      records,
		Checks:       checks,
		PreparedAt:   common.GetTimestamp(),
		ExtraOptions: extraOptions,
	}
	if strings.TrimSpace(expectedIdentity) == "" {
		return errors.New("Uter Route pricing commit requires a pre-fetch channel identity")
	}
	candidate.IdentityCommit = func(tx *gorm.DB) (map[string]string, error) {
		var live model.Channel
		if err := tx.First(&live, "id = ?", channelID).Error; err != nil {
			return nil, err
		}
		if live.Type != constant.ChannelTypeUterRoute ||
			model.ChannelConfigFingerprint(&live) != expectedIdentity {
			return nil, errors.New("Uter Route channel identity changed during pricing fetch")
		}
		return nil, nil
	}
	if strings.TrimSpace(candidate.Version) == "" {
		candidate.Version = candidateVersionID(records)
	}
	// The catalogue binding is committed INSIDE the activation transaction,
	// together with the price rows and the ACTIVE version. A binding write
	// failure now rolls the price rows and ACTIVE state back, and a successful
	// activation always leaves a binding — no half-committed version/binding.
	candidate.CatalogBinding = &PricingVersionCatalogBinding{
		ChannelID:        channelID,
		Provider:         snapshot.ProviderID,
		EndpointIdentity: snapshot.SourceEndpoint,
		CatalogVersion:   snapshot.PricingVersion,
		PricingVersion:   candidateVersionID(records),
		BoundAt:          common.GetTimestamp(),
	}
	// Uter Route uses a provider-specific version transaction rather than
	// CommitAutomaticPricingVersion. It must still enforce the frozen run
	// snapshot (channel identity, model scope, rule and FX versions) at the
	// publish boundary; otherwise an edit during the network fetch could let
	// an old supplier snapshot overwrite the new channel configuration.
	if err := GuardActiveRunBeforeAutomaticPublish(channelID); err != nil {
		markPricingVersionFailed(candidate, err)
		return err
	}
	return ActivatePricingVersion(candidate)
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
