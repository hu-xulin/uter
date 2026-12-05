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
	case isUterAPIPricingChannel(channel):
		group := strings.TrimSpace(input.Group)
		if group == "" {
			return nil, errors.New("billing group is required")
		}
		if len(keys) == 0 {
			// Uter.api keys live in System Settings, never in the browser.
			credentials := SubscriptionChannelProviderCredentials()
			if slot, ok := credentials.SlotForGroup(group); ok {
				keys = append(keys, slot.Keys...)
			}
			if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
				keys = append(keys, credentials.APIKey)
			}
		}
		base := baseURL
		if base == "" {
			base = UterAPIEffectiveBaseURL()
		}
		ctx, _ = WithUterAPIUpstreamCache(ctx)
		preview, err := PreviewUterAPIPriceCatalogWithBaseURL(ctx, base, group, keys...)
		if err != nil {
			return nil, err
		}
		rows := previewRowsFromRecords(mapPreviewRecordsToSellingModels(
			preview.Records, models, input.ModelMapping,
		))
		return filterPreviewRowsToModels(rows, models), nil

	case input.Type == constant.ChannelTypeAli && IsBailianBaseURL(baseURL):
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

	case input.Type == constant.ChannelTypeUterRoute || IsUterRouteHost(baseURL):
		snapshot, err := FetchUterRouteUpstream(ctx, baseURL)
		if err != nil {
			return nil, err
		}
		group := strings.TrimSpace(input.DiscountGroup)
		if group == "" {
			group = UterRouteDiscountGroupDefault
		}
		targets := models
		if len(targets) == 0 {
			targets = uterRouteSnapshotModelNames(snapshot)
		}
		// Channel id 0 marks a preview: the record builder only uses it as the
		// row's channel_id, which the wizard never persists.
		records, err := UterRouteChannelPricingRecordsWithMapping(
			snapshot, 0, targets, group, input.ModelMapping,
		)
		if err != nil {
			return nil, err
		}
		return previewRowsFromRecords(records), nil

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
