/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT WARRANTY OF ANY KIND, either expressed or implied, including
but not limited to the warranties of merchantability, fitness for a
particular purpose and noninfringement. In no event shall the authors or
copyright holders be liable for any claim, damages or other liability,
whether in an action of contract, tort or otherwise, arising from, out of
or in connection with the software or the use or other dealings in the
software.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func normalizeUterAPIKeys(keys []string) []string {
	out := make([]string, 0, len(keys))
	seen := make(map[string]bool, len(keys))
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, key)
	}
	return out
}

// enabledUterAPIKeys returns every key the channel may actually route to.
// Pricing one key while the relay rotates among several would let a different
// group's multiplier bill the same model, so every pricing decision must see
// the same set of enabled keys.
func enabledUterAPIKeys(channel *model.Channel) []string {
	if channel == nil {
		return nil
	}
	keys := channel.GetKeys()
	if !channel.ChannelInfo.IsMultiKey {
		return normalizeUterAPIKeys(keys)
	}
	statuses := channel.ChannelInfo.MultiKeyStatusList
	enabled := make([]string, 0, len(keys))
	for index, key := range keys {
		status := common.ChannelStatusEnabled
		if statuses != nil {
			if value, ok := statuses[index]; ok {
				status = value
			}
		}
		if status == common.ChannelStatusEnabled {
			enabled = append(enabled, key)
		}
	}
	return normalizeUterAPIKeys(enabled)
}

// EnabledUterAPIKeys exposes the routing-equivalent key set to controllers.
// Automatic model discovery must not authorize from keys the relay can no
// longer select.
func EnabledUterAPIKeys(channel *model.Channel) []string {
	return enabledUterAPIKeys(channel)
}

func fetchUterAPIPricingPayloads(ctx context.Context, baseURL string, keys []string) ([]*GenericPricingPayload, error) {
	keys = normalizeUterAPIKeys(keys)
	if len(keys) == 0 {
		return nil, errors.New("Uter-API channel has no usable API key")
	}
	payloads := make([]*GenericPricingPayload, 0, len(keys))
	for index, key := range keys {
		payload, err := fetchCachedUterAPIPricingPayload(ctx, baseURL, key)
		if err != nil {
			// Never include the key itself in an error: logs and API responses
			// are readable by operators who should not need the secret.
			return nil, fmt.Errorf("Uter-API pricing failed for enabled key %d: %w", index+1, err)
		}
		payloads = append(payloads, payload)
	}
	return payloads, nil
}

func validateUterAPIGroupConsistency(payloads []*GenericPricingPayload, group string) (float64, error) {
	group = strings.TrimSpace(group)
	if group == "" {
		return 0, errors.New("billing group is required")
	}
	if len(payloads) == 0 {
		return 0, errors.New("Uter-API pricing payload is unavailable")
	}
	ratio := 0.0
	for index, payload := range payloads {
		if payload == nil {
			return 0, errors.New("Uter-API pricing payload is unavailable")
		}
		value, ok := payload.GroupRatio[group]
		if !ok || value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, fmt.Errorf("Uter-API group %q has no published ratio for enabled key %d", group, index+1)
		}
		if index == 0 {
			ratio = value
			continue
		}
		scale := math.Max(math.Abs(ratio), math.Abs(value))
		if math.Abs(value-ratio) > 1e-12*scale {
			return 0, fmt.Errorf("Uter-API group %q has inconsistent ratios across enabled keys", group)
		}
	}
	return ratio, nil
}

// authorizedUterAPIModelSet returns the intersection of model IDs whose
// enable_groups includes the selected group in every enabled key's pricing
// document. A missing declaration never grants access.
func authorizedUterAPIModelSet(payloads []*GenericPricingPayload, group string) map[string]bool {
	group = strings.TrimSpace(group)
	allowed := make(map[string]bool)
	for index, payload := range payloads {
		if payload == nil {
			return map[string]bool{}
		}
		current := make(map[string]bool)
		for _, entry := range payload.Data {
			name := strings.TrimSpace(entry.ModelName)
			if name == "" {
				continue
			}
			for _, enabled := range entry.EnableGroups {
				if strings.EqualFold(strings.TrimSpace(enabled), group) {
					current[name] = true
					break
				}
			}
		}
		if index == 0 {
			allowed = current
			continue
		}
		for name := range allowed {
			if !current[name] {
				delete(allowed, name)
			}
		}
	}
	return allowed
}

// validateUterAPIGroupConsistencyForProvider keeps the strict per-key
// Uter-API contract and adds the UterRoute (65) contract: when the selected
// group has no flat GroupRatio, UterRoute publishes a nested GroupGroupRatio
// table keyed by that group, holding the sibling groups the models enable.
// The deterministic smallest enabled group with a valid ratio is used, so a
// floating-point map order can never change the recorded settlement identity.
func validateUterAPIGroupConsistencyForProvider(payloads []*GenericPricingPayload, group string, provider string) (float64, error) {
	if resolveUterCatalogProviderID(provider) != "uterroute" {
		return validateUterAPIGroupConsistency(payloads, group)
	}
	group = strings.TrimSpace(group)
	if group == "" {
		return 0, errors.New("billing group is required")
	}
	if len(payloads) == 0 {
		return 0, errors.New("UterRoute pricing payload is unavailable")
	}
	ratio := 0.0
	for index, payload := range payloads {
		if payload == nil {
			return 0, errors.New("UterRoute pricing payload is unavailable")
		}
		value, ok := payload.GroupRatio[group]
		if !ok || !validUpstreamRatio(value) {
			if nested := payload.GroupGroupRatio[group]; len(nested) > 0 {
				candidates := make([]string, 0, len(nested))
				for name := range nested {
					if validUpstreamRatio(nested[name]) {
						candidates = append(candidates, name)
					}
				}
				sort.Strings(candidates)
				if len(candidates) > 0 {
					value, ok = nested[candidates[0]], true
				}
			}
		}
		if !ok || !validUpstreamRatio(value) {
			return 0, fmt.Errorf("UterRoute group %q has no published ratio for enabled key %d", group, index+1)
		}
		if index == 0 {
			ratio = value
			continue
		}
		scale := math.Max(math.Abs(ratio), math.Abs(value))
		if math.Abs(value-ratio) > 1e-12*scale {
			return 0, fmt.Errorf("UterRoute group %q has inconsistent ratios across enabled keys", group)
		}
	}
	return ratio, nil
}

// authorizedUterAPIModelSetForProvider applies the Uter-API group contract to
// type 64 and the UterRoute contract to type 65. UterRoute's public catalogue
// declares model availability through enable_groups but has no per-key token
// authorization: a model is available when it declares no groups (public) or
// when any declared group has a published ratio in the selected group's flat
// or nested table. All enabled keys must agree, as in the strict path.
func authorizedUterAPIModelSetForProvider(payloads []*GenericPricingPayload, group string, provider string) map[string]bool {
	if resolveUterCatalogProviderID(provider) != "uterroute" {
		return authorizedUterAPIModelSet(payloads, group)
	}
	group = strings.TrimSpace(group)
	allowed := make(map[string]bool)
	for index, payload := range payloads {
		if payload == nil {
			return map[string]bool{}
		}
		current := make(map[string]bool)
		nested := payload.GroupGroupRatio[group]
		for _, entry := range payload.Data {
			name := strings.TrimSpace(entry.ModelName)
			if name == "" {
				continue
			}
			// UterRoute prices only models bound to a vendor. A vendor-less
			// row cannot be converted to a real USD price and must stay in
			// NEEDS_REVIEW rather than receive a billable quote.
			if entry.VendorID <= 0 {
				continue
			}
			if len(entry.EnableGroups) == 0 {
				current[name] = true
				continue
			}
			for _, enabled := range entry.EnableGroups {
				enabled = strings.TrimSpace(enabled)
				if _, ok := payload.GroupRatio[enabled]; ok {
					current[name] = true
					break
				}
				if _, ok := nested[enabled]; ok {
					current[name] = true
					break
				}
			}
		}
		if index == 0 {
			allowed = current
			continue
		}
		for name := range allowed {
			if !current[name] {
				delete(allowed, name)
			}
		}
	}
	return allowed
}

// discoverUterAPIModelIDsForProvider uses the already-fetched pricing payloads
// as the model catalogue for providers whose /api/pricing document is the
// authoritative catalogue (UterRoute/Dreamrouter). Requiring a second
// /v1/models probe for those providers rejects a healthy public catalogue that
// serves no model-list route, so the probe is kept only for Uter-API.
func discoverUterAPIModelIDsForProvider(
	ctx context.Context,
	baseURL string,
	keys []string,
	payloads []*GenericPricingPayload,
	providerID ...string,
) ([]string, error) {
	if resolveUterCatalogProviderID(providerID...) != "uterroute" || len(payloads) == 0 {
		return discoverUterAPIModelIDsWithKeys(ctx, baseURL, keys)
	}
	visible := map[string]bool{}
	for index, payload := range payloads {
		current := map[string]bool{}
		if payload != nil {
			for _, entry := range payload.Data {
				if name := strings.TrimSpace(entry.ModelName); name != "" {
					current[name] = true
				}
			}
		}
		if index == 0 {
			visible = current
			continue
		}
		for name := range visible {
			if !current[name] {
				delete(visible, name)
			}
		}
	}
	out := make([]string, 0, len(visible))
	for name := range visible {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

func discoverUterAPIModelIDsWithKeys(ctx context.Context, baseURL string, keys []string) ([]string, error) {
	keys = normalizeUterAPIKeys(keys)
	if len(keys) == 0 {
		return nil, errors.New("Uter-API channel has no usable API key")
	}
	var visible map[string]bool
	for index, key := range keys {
		ids, err := fetchCachedUterAPIModelIDs(ctx, baseURL, key)
		if err != nil {
			return nil, fmt.Errorf("Uter-API model discovery failed for enabled key %d: %w", index+1, err)
		}
		current := make(map[string]bool, len(ids))
		for _, id := range ids {
			if name := strings.TrimSpace(id); name != "" {
				current[name] = true
			}
		}
		if index == 0 {
			visible = current
			continue
		}
		for name := range visible {
			if !current[name] {
				delete(visible, name)
			}
		}
	}
	out := make([]string, 0, len(visible))
	for name := range visible {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

func fetchUterAPIAuthorizedCatalog(ctx context.Context, baseURL, group string, keys []string, providerID ...string) ([]*GenericPricingPayload, float64, map[string]bool, error) {
	provider := resolveUterCatalogProviderID(providerID...)
	payloads, err := fetchUterAPIPricingPayloads(ctx, baseURL, keys)
	if err != nil {
		return nil, 0, nil, err
	}
	ratio, err := validateUterAPIGroupConsistencyForProvider(payloads, group, provider)
	if err != nil {
		return nil, 0, nil, err
	}
	return payloads, ratio, authorizedUterAPIModelSetForProvider(payloads, group, provider), nil
}

type uterAPIKeySnapshot struct {
	Key     string
	Payload *GenericPricingPayload
	Models  []string
}

// fetchUterAPIRefreshCatalogWithKeyHealth is the refresh-only catalog path.
// Creation and automatic model adoption keep the strict all-key contract; an
// established channel may refresh from a healthy subset only when that subset
// still agrees on the billing group and on the models it can call. Every key
// outcome is persisted as health state and as a per-channel event so a
// downgrade can never be mistaken for a complete refresh.
func fetchUterAPIRefreshCatalogWithKeyHealth(
	ctx context.Context,
	channelID int,
	baseURL, group string,
	keys []string,
	now time.Time,
	providerID ...string,
) ([]*GenericPricingPayload, float64, map[string]bool, []string, error) {
	provider := resolveUterCatalogProviderID(providerID...)
	keys = normalizeUterAPIKeys(keys)
	pruneUterAPIKeyHealth(channelID, keys)
	snapshots := make([]uterAPIKeySnapshot, 0, len(keys))
	unhealthy := make([]UterAPIKeyHealthEventEntry, 0)
	for _, key := range keys {
		payload, err := fetchCachedUterAPIPricingPayload(ctx, baseURL, key)
		if err == nil {
			_, err = validateUterAPIGroupConsistencyForProvider([]*GenericPricingPayload{payload}, group, provider)
			if err != nil {
				AppendUterAPIObservabilityEvent(
					UterAPIEventGroupRatioMismatch, "warn", channelID, group,
					err.Error(), now,
				)
			}
		}
		if err == nil {
			var models []string
			if provider == "uterroute" && payload != nil {
				// UterRoute publishes its full catalogue inside /api/pricing.
				// Requiring a second /v1/models probe would reject a healthy
				// public UterRoute endpoint that serves no model-list route.
				seen := map[string]bool{}
				for _, entry := range payload.Data {
					name := strings.TrimSpace(entry.ModelName)
					if name != "" && !seen[name] {
						seen[name] = true
						models = append(models, name)
					}
				}
			} else {
				models, err = fetchCachedUterAPIModelIDs(ctx, baseURL, key)
			}
			if err == nil && len(models) == 0 {
				err = errors.New("upstream returned an empty model catalogue")
			}
			if err == nil {
				markUterAPIKeyHealth(channelID, key, true, "", now)
				snapshots = append(snapshots, uterAPIKeySnapshot{Key: key, Payload: payload, Models: models})
				continue
			}
		}
		markUterAPIKeyHealth(channelID, key, false, err.Error(), now)
		unhealthy = append(unhealthy, UterAPIKeyHealthEventEntry{
			Fingerprint: uterAPIKeyFingerprint(key), Reason: truncateUterAPIKeyHealthReason(err.Error()),
		})
	}
	if len(snapshots) == 0 {
		recordUterAPIKeyHealthEvent(channelID, len(keys), 0, unhealthy, now)
		return nil, 0, nil, nil, errors.New("no healthy Uter-API key can supply a billing group catalogue")
	}

	payloads := make([]*GenericPricingPayload, 0, len(snapshots))
	for _, snapshot := range snapshots {
		payloads = append(payloads, snapshot.Payload)
	}
	ratio, err := validateUterAPIGroupConsistencyForProvider(payloads, group, provider)
	if err != nil {
		AppendUterAPIObservabilityEvent(
			UterAPIEventGroupRatioMismatch, "error", channelID, group,
			err.Error(), now,
		)
		// A disagreement cannot be resolved by guessing which key is wrong.
		// Mark every candidate unhealthy so the next cycle re-probes all keys.
		for _, key := range keys {
			markUterAPIKeyHealth(channelID, key, false, err.Error(), now)
			unhealthy = append(unhealthy, UterAPIKeyHealthEventEntry{
				Fingerprint: uterAPIKeyFingerprint(key), Reason: truncateUterAPIKeyHealthReason(err.Error()),
			})
		}
		recordUterAPIKeyHealthEvent(channelID, len(keys), 0, unhealthy, now)
		return nil, 0, nil, nil, err
	}
	allowed := authorizedUterAPIModelSetForProvider(payloads, group, provider)
	visible := intersectUterAPIKeySnapshotModels(snapshots)
	recordUterAPIKeyHealthEvent(channelID, len(keys), len(snapshots), unhealthy, now)
	if len(unhealthy) > 0 {
		subjects := make([]string, 0, len(unhealthy))
		for _, entry := range unhealthy {
			subjects = append(subjects, entry.Fingerprint)
		}
		AppendUterAPIObservabilityEvent(
			UterAPIEventKeyDegraded, "warn", channelID, strings.Join(subjects, ","),
			fmt.Sprintf("Uter-API refresh used %d/%d healthy key(s)", len(snapshots), len(keys)), now,
		)
	}
	return payloads, ratio, allowed, visible, nil
}

func intersectUterAPIKeySnapshotModels(snapshots []uterAPIKeySnapshot) []string {
	if len(snapshots) == 0 {
		return nil
	}
	visible := make(map[string]bool)
	for _, id := range snapshots[0].Models {
		if name := strings.TrimSpace(id); name != "" {
			visible[name] = true
		}
	}
	for _, snapshot := range snapshots[1:] {
		current := make(map[string]bool, len(snapshot.Models))
		for _, id := range snapshot.Models {
			if name := strings.TrimSpace(id); name != "" {
				current[name] = true
			}
		}
		for name := range visible {
			if !current[name] {
				delete(visible, name)
			}
		}
	}
	out := make([]string, 0, len(visible))
	for name := range visible {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// DiscoverAuthorizedUterAPIModels is the single authorization contract used by
// creation, model auto-update, preview and catalog parity. A model is accepted
// only when every enabled key can call it and every key's pricing document
// declares the selected group for it.
func DiscoverAuthorizedUterAPIModels(ctx context.Context, baseURL, group string, keys []string, providerID ...string) ([]string, error) {
	keys = normalizeUterAPIKeys(keys)
	provider := resolveUterCatalogProviderID(providerID...)
	payloads, _, allowed, err := fetchUterAPIAuthorizedCatalog(ctx, baseURL, group, keys, provider)
	if err != nil {
		return nil, err
	}
	discovered, err := discoverUterAPIModelIDsForProvider(ctx, baseURL, keys, payloads, provider)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(discovered))
	for _, name := range discovered {
		if allowed[name] {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, nil
}
