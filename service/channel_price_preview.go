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
	"context"
	"errors"
	"strings"
	"time"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// ChannelPricePreviewInput describes an unsaved channel exactly as the create
// wizard holds it in the form. No channel row exists yet, so every field the
// provider fetchers need must be supplied explicitly.
type ChannelPricePreviewInput struct {
	Type          int
	BaseURL       string
	Keys          []string
	Group         string
	DiscountGroup string
	Models        []string
	ModelMapping  string
}

// PreviewChannelPriceRows fetches official and channel quotes for an unsaved
// channel and returns them in the same row shape the saved-channel pricing view
// consumes. It never writes a channel, a pricing row or a version: the create
// wizard must show real prices before the operator presses Create without
// leaving a draft behind.
func PreviewChannelPriceRows(
	ctx context.Context,
	input ChannelPricePreviewInput,
) ([]model.ChannelModelPricing, error) {
	baseURL := strings.TrimSpace(input.BaseURL)
	models := normalizePreviewModelNames(input.Models)
	keys := normalizeUterAPIKeys(input.Keys)
	channel := &model.Channel{Type: input.Type}
	if baseURL != "" {
		channel.BaseURL = &baseURL
	}
	if len(keys) > 0 {
		channel.Key = strings.Join(keys, "\n")
	}

	switch {
	case channel.Type == constant.ChannelTypeUterRoute:
		// UterRoute (65) owns an isolated catalogue snapshot and price-row
		// writer. The create wizard must preview through that same path; it
		// never touches the shared Uter catalog engine.
		group := strings.TrimSpace(input.Group)
		if group == "" {
			group = strings.TrimSpace(input.DiscountGroup)
		}
		if group == "" {
			group = UterRouteDiscountGroupDefault
		}
		// UterRoute's catalogue is an open operator feed; credentials live in
		// System Settings and are resolved inside FetchUterRouteUpstream, so
		// no browser-supplied key is threaded through this path.
		base := strings.TrimSpace(input.BaseURL)
		if base == "" {
			base = UterRouteUpstreamBaseURL()
		}
		ctx, _ = WithUterAPIUpstreamCache(ctx)
		snapshot, fetchErr := FetchUterRouteUpstream(ctx, base)
		if fetchErr != nil {
			return nil, fetchErr
		}
		rows, recordErr := UterRouteChannelPricingRecordsForAllGroupsWithMapping(
			snapshot, 0, models, group, input.ModelMapping,
		)
		if recordErr != nil {
			return nil, recordErr
		}
		return filterPreviewRowsToModels(
			previewRowsFromRecords(rows), models,
		), nil

	case usesUterCatalogPricingEngine(channel):
		providerID := catalogProviderIDForChannel(channel)
		group := strings.TrimSpace(input.Group)
		// UterRoute selects its upstream group through the discount-group field;
		// Uter-API uses the billing-group field. Both feed the same engine.
		if providerID == "uterroute" && group == "" {
			group = strings.TrimSpace(input.DiscountGroup)
		}
		// UterRoute's create wizard exposes a single fixed discount group
		// (default) that is disabled in the UI, so its preview request carries
		// no group at all. Fall back to the documented default exactly as
		// GetUterRouteDiscountGroup does; without this the read-only preview
		// fails with "billing group is required" and the wizard shows no prices.
		// Uter-API (64) is NOT defaulted: it has no published default group and
		// must keep failing closed until the operator picks one.
		if providerID == "uterroute" && group == "" {
			group = UterRouteDiscountGroupDefault
		}
		if group == "" {
			return nil, errors.New("billing group is required")
		}
		if len(keys) == 0 {
			// Keys live in System Settings, never in the browser. The two Uter
			// channels use DIFFERENT credential groups: Uter-API (64) reads the
			// Uter-API (subscription option group) slots, UterRoute (65) reads the 优特精选
			// (featured) slots. Using the wrong group here made UterRoute preview
			// fetch dreamrouter.ai with xxapi.ai keys and report "no model is
			// authorized", leaving the create wizard with an empty price table.
			credentials := SubscriptionChannelProviderCredentials()
			switch providerID {
			case "uterroute":
				credentials = FeaturedChannelProviderCredentials()
			case "uterclaude":
				credentials = UterClaudeChannelProviderCredentials()
			case "utergpt":
				credentials = UterGPTChannelProviderCredentials()
			}
			if slot, ok := credentials.SlotForGroup(group); ok {
				keys = append(keys, slot.Keys...)
			}
			if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
				keys = append(keys, credentials.APIKey)
			}
		}
		base := baseURL
		if base == "" {
			if providerID == "uterroute" {
				base = UterRouteUpstreamBaseURL()
			} else {
				base = UterAPIEffectiveBaseURLForProvider(providerID)
			}
		}
		ctx, _ = WithUterAPIUpstreamCache(ctx)
		preview, err := previewUterCatalogPriceCatalog(ctx, base, group, providerID, keys...)
		if err != nil {
			return nil, err
		}
		rows := previewRowsFromRecords(mapPreviewRecordsToSellingModels(
			preview.Records, models, input.ModelMapping,
		))
		return filterPreviewRowsToModels(rows, models), nil

	case constant.IsBailianCustomWizardChannelType(input.Type) && IsBailianBaseURL(baseURL):
		if len(keys) == 0 {
			return nil, errors.New("bailian API key is empty")
		}
		catalog, err := FetchBailianCatalog(ctx, baseURL, keys[0])
		if err != nil {
			return nil, err
		}
		// The help-center price page is the only official source. Applying it
		// here mirrors the create-time sync so the preview cannot show a
		// catalog supplier quote as an official list price.
		if err := ApplyBailianOfficialPricingPage(ctx, catalog); err != nil {
			return nil, err
		}
		targets := models
		if len(targets) == 0 {
			targets = bailianCatalogModelNames(catalog)
		}
		return previewRowsFromRecords(
			BailianPricingRecords(catalog, targets, input.ModelMapping),
		), nil

	default:
		if baseURL == "" {
			return nil, errors.New("channel base URL is required")
		}
		if len(keys) == 0 {
			return nil, errors.New("upstream API key is empty")
		}
		payload, err := FetchGenericUpstreamPricing(ctx, baseURL, keys)
		if err != nil {
			return nil, err
		}
		if payload == nil || len(payload.Data) == 0 {
			return nil, errors.New("upstream returned no pricing entries")
		}
		targets := models
		if len(targets) == 0 {
			targets = GenericModelNames(payload.Data)
		}
		records := GenericChannelPricingRecordsWithMapping(
			0,
			targets,
			payload.Data,
			time.Now().UTC(),
			genericQuotaPerUnit(GenericPricingEntry{}, payload),
			true,
			"newapi-compatible",
			input.ModelMapping,
		)
		if group := strings.TrimSpace(input.Group); group != "" {
			if ratio := payload.GroupRatio[group]; ratio > 0 && ratio != 1 {
				for index := range records {
					applyGroupRatioToRecord(&records[index], group, ratio)
				}
			}
		}
		return previewRowsFromRecords(records), nil
	}
}

func previewRowsFromRecords(
	records []model.ChannelOfficialPricingRecord,
) []model.ChannelModelPricing {
	rows := make([]model.ChannelModelPricing, 0, len(records))
	for _, record := range records {
		rows = append(rows, PreviewRecordToPricingRow(record))
	}
	return rows
}

func filterPreviewRowsToModels(
	rows []model.ChannelModelPricing,
	models []string,
) []model.ChannelModelPricing {
	if len(models) == 0 {
		return rows
	}
	wanted := make(map[string]bool, len(models))
	for _, name := range models {
		wanted[name] = true
	}
	filtered := make([]model.ChannelModelPricing, 0, len(rows))
	for _, row := range rows {
		if wanted[strings.TrimSpace(row.ModelName)] {
			filtered = append(filtered, row)
		}
	}
	return filtered
}

func normalizePreviewModelNames(models []string) []string {
	seen := make(map[string]bool, len(models))
	result := make([]string, 0, len(models))
	for _, raw := range models {
		name := strings.TrimSpace(raw)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		result = append(result, name)
	}
	return result
}

func bailianCatalogModelNames(catalog *BailianCatalog) []string {
	if catalog == nil {
		return nil
	}
	names := make([]string, 0, len(catalog.Models))
	for _, item := range catalog.Models {
		if name := strings.TrimSpace(item.Model); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func uterRouteSnapshotModelNames(snapshot *UpstreamSnapshot) []string {
	if snapshot == nil {
		return nil
	}
	names := make([]string, 0, len(snapshot.Models))
	for _, item := range snapshot.Models {
		if name := strings.TrimSpace(item.ModelName); name != "" {
			names = append(names, name)
		}
	}
	return names
}
