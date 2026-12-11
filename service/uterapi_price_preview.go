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
	"sort"
	"strings"
	"time"

	"github.com/uter-ai/uter/model"
)

// UterAPIPricePreview is a read-only view of the official and channel prices a
// Uter-API billing group would receive at channel creation. It is derived from
// the public pricing catalogue; no channel is created and nothing is written.
type UterAPIPricePreview struct {
	Group     string  `json:"group"`
	GroupName string  `json:"group_name"`
	Ratio     float64 `json:"ratio"`
	Currency  string  `json:"currency"`
	FetchedAt int64   `json:"fetched_at"`
	// Authenticated is false when the preview had to fall back to the public
	// catalogue because no upstream credential was available. Such prices are
	// reference-only: model callability cannot be proven without a key.
	Authenticated bool                                 `json:"authenticated"`
	Records       []model.ChannelOfficialPricingRecord `json:"-"`
}

// PreviewUterAPIPriceCatalog computes the pricing rows the create path would
// write, using the same authorization, group-ratio and conversion helpers.
// When keys are supplied the authenticated per-key catalogue and key-visible
// model list are used, matching creation. Without keys the public catalogue is
// a clearly degraded fallback: it can price a group but cannot prove that a
// model is callable by a key.
func PreviewUterAPIPriceCatalog(ctx context.Context, group string, keys ...string) (*UterAPIPricePreview, error) {
	return PreviewUterAPIPriceCatalogWithBaseURL(ctx, UterAPIUpstreamBaseURL(), group, keys...)
}

// PreviewUterAPIPriceCatalogWithBaseURL pins the preview to the same endpoint
// the create wizard will use. System Settings can configure an API URL that
// differs from the legacy operational option, so passing it explicitly avoids
// a preview/落库 host mismatch.
func PreviewUterAPIPriceCatalogWithBaseURL(ctx context.Context, baseURL, group string, keys ...string) (*UterAPIPricePreview, error) {
	return previewUterCatalogPriceCatalog(ctx, baseURL, group, "uterapi", keys...)
}

// PreviewUterAPIPriceCatalogWithProvider pins the preview to the channel's own
// compile-time provider identity. Branded channels (66 Uter-Claude, 67
// Uter-GPT) must preview under "uterclaude"/"utergpt" so the six-price view
// carries card_original_price; previewing them under "uterapi" silently drops
// the 优特官方价 dimension and the create wizard shows an incomplete price card.
func PreviewUterAPIPriceCatalogWithProvider(ctx context.Context, baseURL, group, provider string, keys ...string) (*UterAPIPricePreview, error) {
	return previewUterCatalogPriceCatalog(ctx, baseURL, group, provider, keys...)
}

// previewUterCatalogPriceCatalog is the shared preview kernel. Both Uter-API
// (64) and UterRoute (65) use it; the provider identity selects the recharge
// cost rate and the label written on each preview row.
func previewUterCatalogPriceCatalog(ctx context.Context, baseURL, group, provider string, keys ...string) (*UterAPIPricePreview, error) {
	provider = resolveUterCatalogProviderID(provider)
	group = strings.TrimSpace(group)
	if group == "" {
		return nil, errors.New("billing group is required")
	}
	base := strings.TrimSpace(baseURL)
	if base == "" {
		return nil, errors.New("Uter-API upstream endpoint is not configured")
	}
	keys = normalizeUterAPIKeys(keys)

	var payload *GenericPricingPayload
	var ratio float64
	var allowed map[string]bool
	models := make([]string, 0)
	if len(keys) > 0 {
		payloads, resolvedRatio, resolvedAllowed, err := fetchUterAPIAuthorizedCatalog(ctx, base, group, keys, provider)
		if err != nil {
			return nil, err
		}
		payload, ratio, allowed = payloads[0], resolvedRatio, resolvedAllowed
		visible, err := discoverUterAPIModelIDsForProvider(ctx, base, keys, payloads, provider)
		if err != nil {
			return nil, err
		}
		for _, name := range visible {
			if allowed[name] {
				models = append(models, name)
			}
		}
	} else {
		publicPayload, err := fetchUterAPIPricingPayload(ctx, base, "")
		if err != nil {
			return nil, err
		}
		published, ok := publicPayload.GroupRatio[group]
		if !ok || published <= 0 {
			return nil, fmt.Errorf("Uter-API group %q has no published ratio", group)
		}
		payload, ratio = publicPayload, published
		allowed = authorizedUterAPIModelSet([]*GenericPricingPayload{publicPayload}, group)
		for name := range allowed {
			models = append(models, name)
		}
		sort.Strings(models)
	}
	if len(models) == 0 {
		return nil, errors.New("no model is authorized for the selected Uter-API group")
	}

	groupName := group
	if display, ok := payload.GroupDisplay[group]; ok && strings.TrimSpace(display.Name) != "" {
		groupName = strings.TrimSpace(display.Name)
	}
	now := time.Now().UTC()
	records := GenericChannelPricingRecordsWithQuota(
		0, models, payload.Data, now,
		uterCatalogQuotaPerUnitForProvider(provider, genericQuotaPerUnit(GenericPricingEntry{}, payload)), provider,
	)
	if ratio != 1 {
		for i := range records {
			applyGroupRatioToRecord(&records[i], group, ratio)
		}
	}
	// Mirror the saved-channel path: credit-dollar quotes become real USD in
	// the preview too, so the wizard and the plaza show the same number.
	if err := applyUterAPICreditExchangeRateForProvider(records, provider); err != nil {
		return nil, err
	}
	return &UterAPIPricePreview{
		Group: group, GroupName: groupName, Ratio: ratio,
		Currency: "USD", FetchedAt: now.Unix(), Authenticated: len(keys) > 0,
		Records: records,
	}, nil
}

// PreviewRecordToPricingRow turns an in-memory preview record into the same
// row shape the saved-channel pricing view consumes, so both paths render
// with one formatter.
func PreviewRecordToPricingRow(record model.ChannelOfficialPricingRecord) model.ChannelModelPricing {
	pricingSource := record.Source
	if pricingSource == "" {
		pricingSource = "uterapi:/api/pricing"
	}
	pricingStatus := model.IncomingChannelPricingStatus(record)
	internalPricing := record.InternalPricing
	if pricingStatus == model.ChannelPricingStatusNeedsReview {
		internalPricing = ""
	}
	// Provider follows the record: the same preview path now serves Bailian,
	// Uter Route and generic upstreams. Uter-API records keep the historical
	// "uterapi" fallback so its existing view output does not change.
	provider := strings.TrimSpace(record.Provider)
	if provider == "" {
		provider = "uterapi"
	}
	return model.ChannelModelPricing{
		ChannelId: 0, Provider: provider, ModelName: record.ModelName,
		Currency: "USD", OfficialPricing: record.OfficialPricing,
		NormalizedPricing: record.NormalizedPricing,
		InternalPricing:   internalPricing,
		// ⑤优特进价与④/⑥一样来自权威快照的同一个 record。此处只做
		// 只读投影，禁止预览链路重新推导采购成本；漏拷会让创建态和
		// 编辑态的六价表恒显示「未配置」，与已落库价格不一致。
		PurchasePricing: record.PurchasePricing,
		PricingSource:   pricingSource, PricingStatus: pricingStatus,
		FetchedAt: record.FetchedAt,
	}
}

// SeedUterAPIPreviewPricing materializes the read-only catalogue preview into
// the draft channel's pricing rows. The create wizard shows official and
// channel prices before the authoritative create-time sync, while batch
// pricing can only update rows that already exist. Without this bridge the
// wizard reports "0 models" even though the operator selected a full
// catalogue. Only selected models are written; the create-time sync keeps
// operator, batch and approved sale prices untouched.
// mapPreviewRecordsToSellingModels re-keys upstream catalogue rows to the
// aliases this channel actually serves. A declared mapping is authoritative:
// missing/cyclic targets are omitted rather than assigned an unrelated price.
func mapPreviewRecordsToSellingModels(
	records []model.ChannelOfficialPricingRecord,
	servedModels []string,
	modelMapping string,
) []model.ChannelOfficialPricingRecord {
	if len(servedModels) == 0 {
		return records
	}
	mapping := parseChannelModelMapping(modelMapping)
	byUpstream := make(map[string]model.ChannelOfficialPricingRecord, len(records))
	for _, record := range records {
		name := strings.TrimSpace(record.ModelName)
		if name != "" {
			byUpstream[name] = record
		}
	}
	mapped := make([]model.ChannelOfficialPricingRecord, 0, len(servedModels))
	for _, served := range normalizePreviewModelNames(servedModels) {
		upstream, cyclic := followUterRouteModelMapping(mapping, served)
		if cyclic || strings.TrimSpace(upstream) == "" {
			continue
		}
		record, ok := byUpstream[strings.TrimSpace(upstream)]
		if !ok {
			continue
		}
		record.ModelName = served
		mapped = append(mapped, record)
	}
	return mapped
}

// Compatibility wrapper for callers without model aliases.
func SeedUterAPIPreviewPricing(
	ctx context.Context,
	channelID int,
	baseURL, group string,
	models []string,
	keys ...string,
) (int, error) {
	return SeedUterAPIPreviewPricingWithMapping(ctx, channelID, baseURL, group, models, "", keys...)
}

// SeedUterAPIPreviewPricingWithMapping preserves the request-name identity
// used by relay billing even when the upstream catalogue exposes another ID.
func SeedUterAPIPreviewPricingWithMapping(
	ctx context.Context,
	channelID int,
	baseURL, group string,
	models []string,
	modelMapping string,
	keys ...string,
) (int, error) {
	if channelID <= 0 {
		return 0, errors.New("channel id is required")
	}
	group = strings.TrimSpace(group)
	if group == "" {
		return 0, errors.New("billing group is required")
	}
	// 草稿种子同样按渠道自己的 compile-time 身份预览：type 66/67 若按
	// "uterapi" 预览，写入草稿的价格行会缺 card_original_price，草稿上的
	// 批量定价（优特官方价基准）会全量被跳过。
	providerID := UterAPIProviderID
	if ch, chErr := model.GetChannelById(channelID, true); chErr == nil && ch != nil {
		providerID = catalogProviderIDForChannel(ch)
	}
	preview, err := PreviewUterAPIPriceCatalogWithProvider(ctx, baseURL, group, providerID, keys...)
	if err != nil {
		return 0, err
	}
	wanted := make(map[string]bool, len(models))
	for _, name := range models {
		if name = strings.TrimSpace(name); name != "" {
			wanted[name] = true
		}
	}
	// The wizard only seeds after models are selected. An empty selection must
	// never seed the whole public catalogue into a draft channel.
	if len(wanted) == 0 {
		return 0, nil
	}
	previewRecords := mapPreviewRecordsToSellingModels(preview.Records, models, modelMapping)
	records := make([]model.ChannelOfficialPricingRecord, 0, len(previewRecords))
	for _, record := range previewRecords {
		record.ModelName = strings.TrimSpace(record.ModelName)
		if len(wanted) > 0 && !wanted[record.ModelName] {
			continue
		}
		record.ChannelId = channelID
		records = append(records, record)
	}
	// 草稿种子只写来源与官方/渠道报价，不写采购成本；发布仍由后续
	// commit/reverify 链路负责，不能把草稿 seed 当发布。
	return model.UpsertChannelOfficialPricingForDraftSeed(records)
}
