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
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// PreviewPricingRule is the wizard's uncommitted pricing rule. It is applied in
// memory only: the preview must show the same Uter sale price the create path
// will persist, but it must never write a channel, price row or version.
type PreviewPricingRule struct {
	Basis           string             `json:"basis"`
	BasePriceKind   string             `json:"base_price_kind"`
	Mode            string             `json:"mode"`
	Value           float64            `json:"value"`
	Dimensions      []string           `json:"dimensions"`
	DimensionValues map[string]float64 `json:"dimension_values"`
}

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
	Rule          *PreviewPricingRule
}

// Preview rules are channel-specific entry points. Each Uter channel selects
// exactly one function; there is no family dispatcher and no shared fallback.
func applyUterRoutePreviewRule(rows []model.ChannelModelPricing, rule *PreviewPricingRule) error {
	return nil
}

func applyUterAPIPreviewRule(rows []model.ChannelModelPricing, rule *PreviewPricingRule) error {
	return applyPreviewPricingRule(rows, rule)
}

func applyUterClaudePreviewRule(rows []model.ChannelModelPricing, rule *PreviewPricingRule) error {
	return applyPreviewPricingRule(rows, rule)
}

func applyUterGPTPreviewRule(rows []model.ChannelModelPricing, rule *PreviewPricingRule) error {
	return applyPreviewPricingRule(rows, rule)
}

func applyUterBailianPreviewRule(rows []model.ChannelModelPricing, rule *PreviewPricingRule) error {
	return nil
}

func applyExternalPreviewRule(rows []model.ChannelModelPricing, rule *PreviewPricingRule) error {
	return nil
}

// applyPreviewPricingRule applies the wizard rule to read-only preview rows.
// It is intentionally in-memory: the create wizard must show the same Uter sale
// price the authoritative create pipeline will persist, without creating a
// draft channel or touching a price row/version.
func applyPreviewPricingRule(rows []model.ChannelModelPricing, rule *PreviewPricingRule) error {
	if rule == nil || strings.TrimSpace(rule.Mode) == "" {
		return nil
	}
	basis := strings.TrimSpace(rule.Basis)
	if !isValidBatchPricingBasis(basis) {
		return fmt.Errorf("preview pricing basis %q is invalid", rule.Basis)
	}
	if reason := validateDeclaredBasePriceKind(rule.BasePriceKind, basis); reason != "" {
		return fmt.Errorf("preview pricing rule: %s", reason)
	}
	if err := validateBatchRule(rule.Mode, rule.Value); err != nil {
		return err
	}
	if rule.Mode == BatchPricingModeDiscountPlus && basis == BatchPricingBasisCurrent {
		return errors.New("discount plus rebases the channel price on the official price; choose the official or channel basis")
	}
	dimensionSelected := func(dimension string) bool {
		if len(rule.Dimensions) == 0 {
			return true
		}
		for _, candidate := range rule.Dimensions {
			if strings.TrimSpace(candidate) == dimension {
				return true
			}
		}
		return false
	}
	for _, dimension := range rule.Dimensions {
		dimension = strings.TrimSpace(dimension)
		known := false
		for _, allowed := range BatchPricingDimensions {
			if dimension == allowed {
				known = true
				break
			}
		}
		if !known {
			return fmt.Errorf("preview pricing dimension %q is invalid", dimension)
		}
	}

	for index := range rows {
		row := rows[index]
		base, reason := resolveBatchBasePrice(row, basis)
		if reason != "" {
			return fmt.Errorf("preview pricing for %s: %s", row.ModelName, reason)
		}
		note := fmt.Sprintf("preview batch: %s %s %.4f", basis, rule.Mode, rule.Value)
		if base.mode == model.ChannelPricingModeTieredExpr && strings.TrimSpace(base.expr) != "" {
			factor, ok := batchExpressionFactor(rule.Mode, rule.Value)
			if rule.Mode == BatchPricingModeDiscountPlus {
				factor, ok = batchDiscountPlusExpressionFactor(row, rule.Value)
			}
			if !ok {
				return fmt.Errorf("preview pricing for %s: rule cannot be applied to the billing expression", row.ModelName)
			}
			scaled := base.expr
			if factor != 1 {
				scaled, ok = scaleBatchExpression(base.expr, factor)
				if !ok {
					return fmt.Errorf("preview pricing for %s: billing expression could not be scaled", row.ModelName)
				}
			}
			if !NormalizeUpstreamExpression(scaled).Executable {
				return fmt.Errorf("preview pricing for %s: scaled expression is not executable", row.ModelName)
			}
			internal := model.ChannelInternalPricing{
				Mode:        model.ChannelPricingModeTieredExpr,
				BillingExpr: scaled, Note: note, Source: "batch-preview",
				UpdatedAt: row.UpdatedAt,
			}
			encoded, err := common.Marshal(internal)
			if err != nil {
				return err
			}
			rows[index].InternalPricing = string(encoded)
			continue
		}

		var officialBase batchBasePrice
		if rule.Mode == BatchPricingModeDiscountPlus {
			officialBase, reason = resolveBatchDiscountPlusOfficialBase(row)
			if reason != "" {
				return fmt.Errorf("preview pricing for %s: %s", row.ModelName, reason)
			}
		}
		applyAmount := func(raw *float64, dimension string) (*float64, error) {
			if raw == nil {
				return nil, nil
			}
			if !dimensionSelected(dimension) {
				unchanged := *raw
				return &unchanged, nil
			}
			effective := batchDimensionValue(rule.DimensionValues, dimension, rule.Value)
			if rule.Mode == BatchPricingModeDiscountPlus {
				official := officialBase.dimensionValue(dimension)
				if official == nil || *official <= 0 || math.IsNaN(*official) || math.IsInf(*official, 0) {
					if *raw == 0 {
						return raw, nil
					}
					return nil, fmt.Errorf("discount plus needs the official price for %s", dimension)
				}
				out := *raw + *official*effective
				if math.IsNaN(out) || math.IsInf(out, 0) || out < 0 {
					return nil, fmt.Errorf("rule produced an invalid price for %s", dimension)
				}
				rounded := roundPrice(out)
				return &rounded, nil
			}
			out, ok := applyBatchRule(*raw, rule.Mode, effective)
			if !ok || math.IsNaN(out) || math.IsInf(out, 0) || out < 0 {
				return nil, fmt.Errorf("rule produced an invalid price for %s", dimension)
			}
			rounded := roundPrice(out)
			return &rounded, nil
		}
		internal := model.ChannelInternalPricing{
			Mode: base.mode, Note: note, Source: "batch-preview", UpdatedAt: row.UpdatedAt,
		}
		set := func(raw *float64, dimension string, target **model.Money) error {
			next, err := applyAmount(raw, dimension)
			if err != nil {
				return fmt.Errorf("preview pricing for %s: %w", row.ModelName, err)
			}
			*target = model.MoneyFromFloatPtr(next)
			return nil
		}
		if err := set(base.inputUSD, "input", &internal.InputUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.outputUSD, "output", &internal.OutputUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.cacheUSD, "cache_read", &internal.CacheUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.cacheWriteUSD, "cache_write", &internal.CreateCacheUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.audioInputUSD, "audio_input", &internal.AudioInputUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.audioOutputUSD, "audio_output", &internal.AudioOutputUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.imageInputUSD, "image_input", &internal.ImageInputUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.thinkingInputUSD, "thinking_input", &internal.ThinkingInputUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.thinkingOutputUSD, "thinking_output", &internal.ThinkingOutputUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.thinkingCacheUSD, "thinking_cache", &internal.ThinkingCacheUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.thinkingCreateCacheUSD, "thinking_create_cache", &internal.ThinkingCreateCacheUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.thinkingImageInputUSD, "thinking_image_input", &internal.ThinkingImageInputUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.multiInputOutputUSD, "multi_input_output", &internal.MultiInputOutputUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.thinkingMultiInputOutputUSD, "thinking_multi_input_output", &internal.ThinkingMultiInputOutputUSDPerMillion); err != nil {
			return err
		}
		if err := set(base.perCallUSD, "per_call", &internal.PerCallUSD); err != nil {
			return err
		}
		if err := set(base.perSecondUSD, "per_second", &internal.PerSecondUSD); err != nil {
			return err
		}
		if err := set(base.perMinuteUSD, "per_minute", &internal.PerMinuteUSD); err != nil {
			return err
		}
		encoded, err := common.Marshal(internal)
		if err != nil {
			return err
		}
		rows[index].InternalPricing = string(encoded)
	}
	return nil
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
		previewRows := filterPreviewRowsToModels(
			previewRowsFromRecords(rows), models,
		)
		if err := applyUterRoutePreviewRule(previewRows, input.Rule); err != nil {
			return nil, err
		}
		return previewRows, nil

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
			// Each channel owns its credential source. No family fallback and no
			// host-based borrowing: a wrong key source previously made Router
			// preview call xxapi.ai and report "no model is authorized".
			switch providerID {
			case UterAPIProviderID:
				credentials := UterAPIChannelProviderCredentials()
				if slot, ok := ResolveUterAPISlotForGroup(ctx, credentials, group); ok {
					keys = append(keys, slot.Keys...)
				}
				if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
					keys = append(keys, credentials.APIKey)
				}
			case UterClaudeProviderID:
				credentials := UterClaudeChannelProviderCredentials()
				if slot, ok := ResolveUterClaudeSlotForGroup(ctx, credentials, group); ok {
					keys = append(keys, slot.Keys...)
				}
				if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
					keys = append(keys, credentials.APIKey)
				}
			case UterGPTProviderID:
				credentials := UterGPTChannelProviderCredentials()
				if slot, ok := ResolveUterGPTSlotForGroup(ctx, credentials, group); ok {
					keys = append(keys, slot.Keys...)
				}
				if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
					keys = append(keys, credentials.APIKey)
				}
			case "uterroute":
				credentials := FeaturedChannelProviderCredentials()
				if slot, ok := ResolveUterRouteSlotForGroup(credentials, group); ok {
					keys = append(keys, slot.Keys...)
				}
				if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
					keys = append(keys, credentials.APIKey)
				}
			default:
				return nil, fmt.Errorf("unsupported Uter catalog provider %q", providerID)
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
		previewRows := filterPreviewRowsToModels(rows, models)
		switch providerID {
		case UterAPIProviderID:
			err = applyUterAPIPreviewRule(previewRows, input.Rule)
		case UterClaudeProviderID:
			err = applyUterClaudePreviewRule(previewRows, input.Rule)
		case UterGPTProviderID:
			err = applyUterGPTPreviewRule(previewRows, input.Rule)
		case "uterroute":
			err = applyUterRoutePreviewRule(previewRows, input.Rule)
		default:
			return nil, fmt.Errorf("unsupported Uter catalog provider %q", providerID)
		}
		if err != nil {
			return nil, err
		}
		return previewRows, nil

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
		previewRows := previewRowsFromRecords(
			BailianPricingRecords(catalog, targets, input.ModelMapping),
		)
		if err := applyUterBailianPreviewRule(previewRows, input.Rule); err != nil {
			return nil, err
		}
		return previewRows, nil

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
		previewRows := previewRowsFromRecords(records)
		if err := applyExternalPreviewRule(previewRows, input.Rule); err != nil {
			return nil, err
		}
		return previewRows, nil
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
