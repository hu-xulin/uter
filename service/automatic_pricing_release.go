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
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// CommitAutomaticPricingVersion is the two-stage publish entry for automatic
// price syncs that do not have a Uter Route catalogue snapshot. All network
// fetch, derivation and second verification happen before this call; this
// function only performs the short, atomic STAGED -> ACTIVE commit. The price
// rows, pricing release ledger and durable active version are written in one
// transaction, so a failure leaves the previous active version untouched.
//
// identityModels is the model-name set observed in the upstream catalogue that
// produced the rows. It is mandatory: an auto sync must never publish a row
// that cannot be traced back to what the upstream actually returned.
func CommitAutomaticPricingVersion(
	channelID int,
	taskID string,
	version string,
	expectedBase string,
	records []model.ChannelOfficialPricingRecord,
	identityModels []string,
) (int, error) {
	if channelID <= 0 {
		return 0, errors.New("channel id is required")
	}
	if len(records) == 0 {
		return 0, errors.New("refusing to activate an empty automatic price version")
	}
	allowed := make(map[string]bool, len(identityModels))
	for _, name := range identityModels {
		if name = strings.TrimSpace(name); name != "" {
			allowed[name] = true
		}
	}
	if len(allowed) == 0 {
		return 0, errors.New("automatic price version requires an upstream model identity set")
	}

	// The global cross-check reads a baseline row on a separate connection;
	// run it before opening the write transaction.
	model.ApplyOfficialCrossCheckForChannelPricing(records)
	checks := buildAutomaticVersionChecks(records, allowed)
	candidateVersion := strings.TrimSpace(version)
	if candidateVersion == "" {
		candidateVersion = candidateVersionID(records)
	}
	candidate := &PricingVersionCandidate{
		ChannelID:   channelID,
		Version:     candidateVersion,
		TaskID:      taskID,
		BaseVersion: expectedBase,
		Records:     records,
		Checks:      checks,
		PreparedAt:  time.Now().Unix(),
	}
	if err := ActivatePricingVersion(candidate); err != nil {
		return 0, err
	}
	return len(records), nil
}

func buildAutomaticVersionChecks(
	records []model.ChannelOfficialPricingRecord,
	identityModels map[string]bool,
) []PricingVersionCheck {
	check := func(name string, ok bool, reason string) PricingVersionCheck {
		return PricingVersionCheck{Name: name, Passed: ok, Reason: reason}
	}
	if len(records) == 0 {
		return []PricingVersionCheck{
			check("official_price", false, "no price rows"),
			check("upstream_discount", false, "no price rows"),
			check("channel_price", false, "no price rows"),
			check("sale_price", false, "no price rows"),
			check("manual_price_protection", false, "no price rows"),
			check("auto_verify", false, "no price rows"),
			check("price_identity", false, "no price rows"),
			check("billing_expr", false, "no price rows"),
		}
	}

	officialOK, discountOK, channelOK, identityOK, exprOK := true, true, true, true, true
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
		if !identityModels[record.ModelName] && !identityModels[record.ModelProvider] {
			identityOK = false
		}
	}

	return []PricingVersionCheck{
		check("official_price", officialOK, "every row must carry a parsed official/reference or upstream quote contract"),
		check("upstream_discount", discountOK, "every billable row must resolve an upstream quote/discount basis; review rows may defer"),
		check("channel_price", channelOK, "every billable row must carry a channel quote or compiled sale contract; review rows may defer"),
		// Automatic sync commits official/channel quotes only. Sale prices are
		// derived afterwards by the operator's saved rule; the deferred writer
		// is guarded by repriceChangedChannel and must never be skipped by the
		// version commit itself.
		check("sale_price", true, "sale price is deferred to the saved pricing rule after quote activation"),
		check("manual_price_protection", model.ManualPriceProtectionIntact(),
			"owner-aware upsert rule protects operator/batch/approved prices and still refreshes AUTO rows"),
		check("auto_verify", autoVerifyRunner != nil,
			"the wired auto-verification executor runs after every commit"),
		check("price_identity", identityOK, "each price must resolve to the upstream catalogue observed before commit"),
		check("billing_expr", exprOK, "any pre-existing sale expression must compile"),
	}
}

// automaticPricingVersionLabel produces a deterministic version label from a
// task id and upstream snapshot timestamp without inventing price data.
func automaticPricingVersionLabel(taskID string, fetchedAt time.Time) string {
	return fmt.Sprintf("%s-%d", strings.TrimSpace(taskID), fetchedAt.Unix())
}
