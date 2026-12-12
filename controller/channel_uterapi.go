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
package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
)

// uterapiKeySlot binds one upstream billing group to the keys that unlock it.
type uterapiKeySlot struct {
	Name  string   `json:"name"`
	Group string   `json:"group"`
	Keys  []string `json:"keys"`
}

// uterapiCreateRequest carries one entry per upstream billing group. Each group
// has its own key(s) because uterapi binds a key to exactly one group.
type uterapiCreateRequest struct {
	Slots          []uterapiKeySlot     `json:"slots"`
	Group          string               `json:"group"`
	Status         int                  `json:"status"`
	Models         string               `json:"models"`
	ModelMapping   string               `json:"model_mapping"`
	IdempotencyKey string               `json:"idempotency_key"`
	Branding       *dto.ChannelBranding `json:"branding,omitempty"`
	// Type selects the branded channel. Empty keeps the legacy type 64 so every
	// existing wizard client is unchanged. Type 65 uses this same dedicated
	// create endpoint as Uter-Claude: one real channel, no draft/publish pair.
	Type int `json:"type,omitempty"`
	// Name is the operator-visible channel name. Uter-Router has no upstream
	// group slots to derive it from.
	Name    string `json:"name,omitempty"`
	BaseURL string `json:"base_url,omitempty"`
	// PricingRule is the wizard's already-validated Configure-prices rule. It
	// is applied before activation so a ratio-only Uter-Router catalogue can
	// produce a billable sale price without ever creating a draft row.
	PricingRule *uterapiCreatePricingRule `json:"pricing_rule,omitempty"`
	// BatchPricingConfig is the exact rule edited in the Configure-prices
	// panel. The create request owns its persistence so reopening the channel
	// shows what the operator submitted instead of a product default.
	BatchPricingConfig *ChannelBatchPricingConfig `json:"batch_pricing_config,omitempty"`
	// PricingSchedule is the deferred Automatic updates draft. It is committed
	// with the created channel id so settings-page channels get the same
	// cadence as relay channels.
	PricingSchedule *service.ChannelPricingSchedule `json:"pricing_schedule,omitempty"`
}

type uterapiCreatePricingRule struct {
	Basis           string             `json:"basis"`
	BasePriceKind   string             `json:"base_price_kind"`
	Mode            string             `json:"mode"`
	Value           float64            `json:"value"`
	Dimensions      []string           `json:"dimensions,omitempty"`
	DimensionValues map[string]float64 `json:"dimension_values,omitempty"`
}

// Each Uter channel has its own create-type validator. There is no family
// resolver and no default type: an omitted or unknown type must fail closed
// instead of silently creating another channel's provider identity.
func resolveUterAPICreateChannelType(channelType int) (int, bool) {
	if channelType == constant.ChannelTypeUterAPI {
		return constant.ChannelTypeUterAPI, true
	}
	return 0, false
}

func resolveUterClaudeCreateChannelType(channelType int) (int, bool) {
	if channelType == constant.ChannelTypeUterClaude {
		return constant.ChannelTypeUterClaude, true
	}
	return 0, false
}

func resolveUterGPTCreateChannelType(channelType int) (int, bool) {
	if channelType == constant.ChannelTypeUterGPT {
		return constant.ChannelTypeUterGPT, true
	}
	return 0, false
}

func resolveUterRouteCreateChannelType(channelType int) (int, bool) {
	if channelType == constant.ChannelTypeUterRoute {
		return constant.ChannelTypeUterRoute, true
	}
	return 0, false
}

func resolveRequestedUterCreateChannelType(channelType int) (int, bool) {
	// Legacy callers of the Uter-API endpoint omit `type`; they explicitly mean
	// 优特-API (1001), never another channel family.
	if channelType == 0 {
		return constant.ChannelTypeUterAPI, true
	}
	if _, ok := resolveUterAPICreateChannelType(channelType); ok {
		return channelType, true
	}
	if _, ok := resolveUterClaudeCreateChannelType(channelType); ok {
		return channelType, true
	}
	if _, ok := resolveUterGPTCreateChannelType(channelType); ok {
		return channelType, true
	}
	if _, ok := resolveUterRouteCreateChannelType(channelType); ok {
		return channelType, true
	}
	return 0, false
}

// uterapiBrandingForGroup resolves the built-in channel logo pair for a Uter-API
// billing group. Matching is deliberately narrow: only an unambiguous Claude or
// Codex family gets a default logo, every other group keeps the generic channel
// icon, and an ambiguous label never silently picks one family. These are
// initial values for a newly created channel; an operator can always replace
// them through the normal channel branding editor.
func uterapiBrandingForGroup(group string) *dto.ChannelBranding {
	normalized := strings.ToLower(strings.TrimSpace(group))
	if normalized == "" {
		return nil
	}
	isClaude := strings.Contains(normalized, "claude")
	// GPT and Codex groups both serve the OpenAI model family. Treat them as
	// the same family so a channel created with a GPT-named upstream group (for
	// example "GPT-Max") still gets the built-in OpenAI logo.
	isCodex := strings.Contains(normalized, "codex") || strings.Contains(normalized, "gpt")
	if isClaude == isCodex {
		return nil
	}
	if isClaude {
		return &dto.ChannelBranding{
			Logo:     dto.ChannelBrandingLogoClaudeLight,
			LogoDark: dto.ChannelBrandingLogoClaudeDark,
		}
	}
	return &dto.ChannelBranding{
		Logo:     dto.ChannelBrandingLogoOpenAILight,
		LogoDark: dto.ChannelBrandingLogoOpenAIDark,
	}
}

// builtinUterapiBrandingPair reports whether the two stored logo values are
// exactly one of the built-in group pairs. Only such values are considered
// "owned" by the group-to-logo automation: an operator-supplied custom logo is
// a different value and must never be replaced by a group change.
func builtinUterapiBrandingPair(branding *dto.ChannelBranding) bool {
	if branding == nil {
		return false
	}
	pairs := [][2]string{
		{dto.ChannelBrandingLogoClaudeLight, dto.ChannelBrandingLogoClaudeDark},
		{dto.ChannelBrandingLogoOpenAILight, dto.ChannelBrandingLogoOpenAIDark},
	}
	for _, pair := range pairs {
		if strings.TrimSpace(branding.Logo) == pair[0] &&
			strings.TrimSpace(branding.LogoDark) == pair[1] {
			return true
		}
	}
	return false
}

// applyUterapiGroupBrandingIfOwned fills the built-in logo pair for an upstream
// group when the channel has no branding yet, or when its current pair is a
// built-in one (i.e. still owned by this automation). A custom operator logo is
// left untouched. This is the backend safety net for the generic create/edit
// paths, which do not go through the dedicated Uter-API create endpoint.
func applyUterapiGroupBrandingIfOwned(settings *dto.ChannelOtherSettings, group string) bool {
	if settings == nil {
		return false
	}
	if settings.Branding != nil && !builtinUterapiBrandingPair(settings.Branding) {
		return false
	}
	branding := uterapiBrandingForGroup(group)
	if branding == nil {
		return false
	}
	settings.Branding = branding
	return true
}

// findUterAPIIdempotentChannels returns channels previously created by the same
// idempotency key, in stable id order. Only channels created by this dedicated
// endpoint carry CreateIdempotencyKey, so a key can never collide with a draft
// or an ordinary channel. Returns nil when the key is blank or nothing matches.
func findUterAPIIdempotentChannels(idempotencyKey string, channelType int, settingsMode bool) []model.Channel {
	key := strings.TrimSpace(idempotencyKey)
	if key == "" {
		return nil
	}
	channels, err := model.AllChannelsForUterIdempotency(settingsMode)
	if err != nil {
		return nil
	}
	matched := make([]model.Channel, 0)
	for _, channel := range channels {
		if channel.Type != channelType {
			continue
		}
		settings := channel.GetOtherSettings()
		if settings.CreateIdempotencyKey == key {
			matched = append(matched, *channel)
		}
	}
	if len(matched) == 0 {
		return nil
	}
	return matched
}

// uterapiChannelResult reconstructs the per-channel create response from a
// reused channel row, so a retried request observes the same result as the
// first submit (same channel id, models, group and price state).
func uterapiChannelResult(channel model.Channel) gin.H {
	settings := channel.GetOtherSettings()
	pricingVerified := settings.PricingMode == dto.ChannelPricingModeScopedActive
	entry := gin.H{
		"channel_id":       channel.Id,
		"name":             channel.Name,
		"type":             channel.Type,
		"base_url":         channel.GetBaseURL(),
		"models":           channel.GetModels(),
		"group":            channel.Group,
		"keys":             len(channel.GetKeys()),
		"status":           channel.Status,
		"pricing_verified": pricingVerified,
	}
	if !pricingVerified {
		entry["pricing_error"] = "channel price verification incomplete on original create"
	}
	return entry
}

// resolvedUterapiSlot is the shared submission DTO only. Pricing, credentials
// and group resolution are never shared: each channel owns its resolver below.
type resolvedUterapiSlot struct {
	Name     string
	Group    string
	Keys     []string
	Mode     string
	Strategy constant.MultiKeyMode
}

func resolveUterAPICreateSlots(
	submitted []uterapiKeySlot,
	credentials service.ChannelProviderCredentials,
) []resolvedUterapiSlot {
	resolved, _ := resolveUterAPICreateSlotsWithSkipped(context.Background(), submitted, credentials)
	return resolved
}

func resolveUterAPICreateSlotsWithSkipped(
	ctx context.Context,
	submitted []uterapiKeySlot,
	credentials service.ChannelProviderCredentials,
) ([]resolvedUterapiSlot, []uterapiKeySlot) {
	resolved := make([]resolvedUterapiSlot, 0, len(submitted))
	skipped := make([]uterapiKeySlot, 0)
	for _, slot := range submitted {
		name, upstreamGroup := strings.TrimSpace(slot.Name), strings.TrimSpace(slot.Group)
		if name == "" {
			skipped = append(skipped, slot)
			continue
		}
		keys, mode, strategy := normalizeUterAPIKeys(slot.Keys), "multi_to_single", constant.MultiKeyModePolling
		if len(keys) == 0 {
			if saved, ok := service.ResolveUterAPISlotForGroup(ctx, credentials, upstreamGroup); ok {
				keys, mode, strategy = normalizeUterAPIKeys(saved.Keys), saved.Mode, constant.MultiKeyMode(saved.Strategy)
			} else {
				keys = normalizeUterAPIKeys(strings.Split(credentials.APIKey, "\n"))
			}
		}
		if len(keys) == 0 {
			skipped = append(skipped, slot)
			continue
		}
		if mode == "batch" {
			for index, key := range keys {
				slotName := name
				if len(keys) > 1 {
					slotName = fmt.Sprintf("%s %d", name, index+1)
				}
				resolved = append(resolved, resolvedUterapiSlot{Name: slotName, Group: upstreamGroup, Keys: []string{key}, Mode: "single"})
			}
			continue
		}
		if mode == "single" {
			resolved = append(resolved, resolvedUterapiSlot{Name: name, Group: upstreamGroup, Keys: keys[:1], Mode: "single"})
			continue
		}
		if strategy != constant.MultiKeyModeRandom && strategy != constant.MultiKeyModePolling {
			strategy = constant.MultiKeyModePolling
		}
		resolved = append(resolved, resolvedUterapiSlot{Name: name, Group: upstreamGroup, Keys: keys, Mode: "multi_to_single", Strategy: strategy})
	}
	return resolved, skipped
}

func resolveUterClaudeCreateSlotsWithSkipped(
	ctx context.Context,
	submitted []uterapiKeySlot,
	credentials service.ChannelProviderCredentials,
) ([]resolvedUterapiSlot, []uterapiKeySlot) {
	resolved := make([]resolvedUterapiSlot, 0, len(submitted))
	skipped := make([]uterapiKeySlot, 0)
	for _, slot := range submitted {
		name, upstreamGroup := strings.TrimSpace(slot.Name), strings.TrimSpace(slot.Group)
		if name == "" {
			skipped = append(skipped, slot)
			continue
		}
		keys, mode, strategy := normalizeUterAPIKeys(slot.Keys), "multi_to_single", constant.MultiKeyModePolling
		if len(keys) == 0 {
			if saved, ok := service.ResolveUterClaudeSlotForGroup(ctx, credentials, upstreamGroup); ok {
				keys, mode, strategy = normalizeUterAPIKeys(saved.Keys), saved.Mode, constant.MultiKeyMode(saved.Strategy)
			} else {
				keys = normalizeUterAPIKeys(strings.Split(credentials.APIKey, "\n"))
			}
		}
		if len(keys) == 0 {
			skipped = append(skipped, slot)
			continue
		}
		if mode == "batch" {
			for index, key := range keys {
				slotName := name
				if len(keys) > 1 {
					slotName = fmt.Sprintf("%s %d", name, index+1)
				}
				resolved = append(resolved, resolvedUterapiSlot{Name: slotName, Group: upstreamGroup, Keys: []string{key}, Mode: "single"})
			}
			continue
		}
		if mode == "single" {
			resolved = append(resolved, resolvedUterapiSlot{Name: name, Group: upstreamGroup, Keys: keys[:1], Mode: "single"})
			continue
		}
		if strategy != constant.MultiKeyModeRandom && strategy != constant.MultiKeyModePolling {
			strategy = constant.MultiKeyModePolling
		}
		resolved = append(resolved, resolvedUterapiSlot{Name: name, Group: upstreamGroup, Keys: keys, Mode: "multi_to_single", Strategy: strategy})
	}
	return resolved, skipped
}

func resolveUterGPTCreateSlotsWithSkipped(
	ctx context.Context,
	submitted []uterapiKeySlot,
	credentials service.ChannelProviderCredentials,
) ([]resolvedUterapiSlot, []uterapiKeySlot) {
	resolved := make([]resolvedUterapiSlot, 0, len(submitted))
	skipped := make([]uterapiKeySlot, 0)
	for _, slot := range submitted {
		name, upstreamGroup := strings.TrimSpace(slot.Name), strings.TrimSpace(slot.Group)
		if name == "" {
			skipped = append(skipped, slot)
			continue
		}
		keys, mode, strategy := normalizeUterAPIKeys(slot.Keys), "multi_to_single", constant.MultiKeyModePolling
		if len(keys) == 0 {
			if saved, ok := service.ResolveUterGPTSlotForGroup(ctx, credentials, upstreamGroup); ok {
				keys, mode, strategy = normalizeUterAPIKeys(saved.Keys), saved.Mode, constant.MultiKeyMode(saved.Strategy)
			} else {
				keys = normalizeUterAPIKeys(strings.Split(credentials.APIKey, "\n"))
			}
		}
		if len(keys) == 0 {
			skipped = append(skipped, slot)
			continue
		}
		if mode == "batch" {
			for index, key := range keys {
				slotName := name
				if len(keys) > 1 {
					slotName = fmt.Sprintf("%s %d", name, index+1)
				}
				resolved = append(resolved, resolvedUterapiSlot{Name: slotName, Group: upstreamGroup, Keys: []string{key}, Mode: "single"})
			}
			continue
		}
		if mode == "single" {
			resolved = append(resolved, resolvedUterapiSlot{Name: name, Group: upstreamGroup, Keys: keys[:1], Mode: "single"})
			continue
		}
		if strategy != constant.MultiKeyModeRandom && strategy != constant.MultiKeyModePolling {
			strategy = constant.MultiKeyModePolling
		}
		resolved = append(resolved, resolvedUterapiSlot{Name: name, Group: upstreamGroup, Keys: keys, Mode: "multi_to_single", Strategy: strategy})
	}
	return resolved, skipped
}

func resolveUterRouteCreateSlotsWithSkipped(
	submitted []uterapiKeySlot,
	credentials service.ChannelProviderCredentials,
) ([]resolvedUterapiSlot, []uterapiKeySlot) {
	resolved := make([]resolvedUterapiSlot, 0, len(submitted))
	skipped := make([]uterapiKeySlot, 0)
	for _, slot := range submitted {
		name := strings.TrimSpace(slot.Name)
		if name == "" {
			skipped = append(skipped, slot)
			continue
		}
		keys := normalizeUterAPIKeys(slot.Keys)
		if len(keys) == 0 {
			if saved, ok := service.ResolveUterRouteSlotForGroup(credentials, strings.TrimSpace(slot.Group)); ok {
				keys = normalizeUterAPIKeys(saved.Keys)
			} else {
				keys = normalizeUterAPIKeys(strings.Split(credentials.APIKey, "\n"))
			}
		}
		if len(keys) == 0 {
			skipped = append(skipped, slot)
			continue
		}
		resolved = append(resolved, resolvedUterapiSlot{
			Name: name, Group: strings.TrimSpace(slot.Group), Keys: keys,
			Mode: "multi_to_single", Strategy: constant.MultiKeyModePolling,
		})
	}
	return resolved, skipped
}

// uterapiBaseURLForTest lets tests point the single-group creation at a mock.
var uterapiBaseURLForTest string

func uterapiBaseURL() string {
	return uterapiBaseURLForChannelType(constant.ChannelTypeUterAPI)
}

func uterapiBaseURLForChannelType(channelType int) string {
	if value := strings.TrimSpace(uterapiBaseURLForTest); value != "" {
		return value
	}
	// Each channel resolves its own endpoint. No family default and no console
	// login URL fallback.
	switch channelType {
	case constant.ChannelTypeUterAPI:
		return service.UterAPIUpstreamBaseURLForChannel()
	case constant.ChannelTypeUterClaude:
		return service.UterClaudeUpstreamBaseURLForChannel()
	case constant.ChannelTypeUterGPT:
		return service.UterGPTUpstreamBaseURLForChannel()
	default:
		return ""
	}
}

// CreateUterAPIChannels creates one NewAPI-compatible channel per supplied key and
// syncs its catalogue prices. Errors are reported per key so one bad key does
// not discard a working channel.
func CreateUterAPIChannels(c *gin.Context) {
	createUterChannelsCore(c, false)
}

// createUterChannelsCore is the single Uter-family create flow shared by the
// Channels page and the isolated Channel Settings page. Only persistence is
// branched: relay rows go to channels, settings rows to channel_settings.
// Model authorization, price sync, rule application, billability verification
// and activation are identical on both pages.
func createUterChannelsCore(c *gin.Context, settingsMode bool) {
	var req uterapiCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	group := strings.TrimSpace(req.Group)
	if group == "" {
		group = "default"
	}
	channelType, validType := resolveRequestedUterCreateChannelType(req.Type)
	if !validType {
		common.ApiErrorMsg(c, "unsupported Uter-API channel type")
		return
	}
	// Idempotency: a retried wizard submit with the same key must return the
	// channels created by the first attempt, never insert a second set. This is
	// checked before any upstream discovery so a retry is cheap and cannot
	// produce partial duplicates when the upstream is temporarily unavailable.
	if reused := findUterAPIIdempotentChannels(req.IdempotencyKey, channelType, settingsMode); len(reused) > 0 {
		results := make([]gin.H, 0, len(reused))
		for _, channel := range reused {
			results = append(results, uterapiChannelResult(channel))
		}
		recordManageAudit(c, "channel.create.uterapi.idempotent", map[string]any{
			"reused": len(reused),
		})
		common.ApiSuccess(c, gin.H{"channels": results, "created": len(reused), "reused": true})
		return
	}
	// req.Status is accepted for backwards compatibility but never allows a
	// freshly created channel to skip price verification. The channel is always
	// created disabled and is enabled only after every selected model has a
	// billable channel-scoped price.
	_ = req.Status

	// Uter-Router follows the exact Uter-Claude create contract: one real
	// channel is inserted by this endpoint, its prices are synced and the row
	// is activated after verification. No draft channel or publish call exists.
	if channelType == constant.ChannelTypeUterRoute {
		createUterRouteChannelFromWizard(c, req, group, settingsMode)
		return
	}

	base := uterapiBaseURLForChannelType(channelType)
	if base == "" {
		common.ApiErrorMsg(c, "Uter-API upstream endpoint is not configured")
		return
	}
	// One create request shares a single upstream snapshot across discovery,
	// authorization, price sync and auto verification. The cache lives only in
	// this request context, so the next operation still fetches fresh prices.
	ctx, _ := service.WithUterAPIUpstreamCache(c.Request.Context())
	// 每个渠道只读取自己的服务端凭据组；浏览器只拿到掩码，显式填写的 key 优先。
	var resolvedSlots []resolvedUterapiSlot
	var skippedSlots []uterapiKeySlot
	var consoleCredentials service.ChannelProviderCredentials
	switch channelType {
	case constant.ChannelTypeUterAPI:
		consoleCredentials = service.UterAPIChannelProviderCredentials()
		resolvedSlots, skippedSlots = resolveUterAPICreateSlotsWithSkipped(ctx, req.Slots, consoleCredentials)
	case constant.ChannelTypeUterClaude:
		consoleCredentials = service.UterClaudeChannelProviderCredentials()
		resolvedSlots, skippedSlots = resolveUterClaudeCreateSlotsWithSkipped(ctx, req.Slots, consoleCredentials)
	case constant.ChannelTypeUterGPT:
		consoleCredentials = service.UterGPTChannelProviderCredentials()
		resolvedSlots, skippedSlots = resolveUterGPTCreateSlotsWithSkipped(ctx, req.Slots, consoleCredentials)
	default:
		common.ApiErrorMsg(c, "unsupported Uter channel type")
		return
	}

	results := make([]gin.H, 0, len(resolvedSlots)+len(skippedSlots))
	created := 0
	lastErr := ""
	for _, slot := range skippedSlots {
		reason := "no API key available for this slot"
		if strings.TrimSpace(slot.Name) == "" {
			reason = "slot name is required"
		}
		results = append(results, gin.H{
			"name": slot.Name, "group": slot.Group, "error": reason,
		})
		lastErr = reason
	}
	for _, slot := range resolvedSlots {
		name := slot.Name
		keys := slot.Keys
		upstreamGroup := slot.Group
		discovered, usableKeys, discoveryErr := discoverUterAPIModels(ctx, keys, channelType)
		if len(usableKeys) == 0 {
			results = append(results, gin.H{"name": name, "group": upstreamGroup, "error": common.LogText("model discovery failed: %s", discoveryErr)})
			lastErr = discoveryErr
			continue
		}
		// 分组归属只依据上游 /api/pricing 的 enable_groups 和该 Key 实际可见的
		// 模型目录，不再用模型名称中的 claude/gpt 关键字推断。
		models, authErr := service.AuthorizedUterAPIModels(
			ctx, base, upstreamGroup, usableKeys, discovered,
		)
		if authErr != nil || len(models) == 0 {
			reason := "no model is authorized for the selected group"
			if authErr != nil {
				reason = authErr.Error()
			}
			results = append(results, gin.H{"name": name, "group": upstreamGroup, "error": reason})
			lastErr = reason
			continue
		}
		mappingJSON := strings.TrimSpace(req.ModelMapping)
		servedModels, modelErr := requestedUterAPIModels(req.Models, mappingJSON, models)
		if modelErr != nil {
			results = append(results, gin.H{"name": name, "group": upstreamGroup, "error": modelErr.Error()})
			lastErr = modelErr.Error()
			continue
		}
		channel := model.Channel{
			Type: channelType, Name: name, BaseURL: &base, Key: strings.Join(usableKeys, "\n"),
			Models: strings.Join(servedModels, ","), Group: group, Status: 0,
			CreatedTime: common.GetTimestamp(),
		}
		if mappingJSON != "" {
			mappingValue := mappingJSON
			channel.ModelMapping = &mappingValue
		}
		if len(usableKeys) > 1 {
			channel.ChannelInfo.IsMultiKey = true
			channel.ChannelInfo.MultiKeySize = len(usableKeys)
			channel.ChannelInfo.MultiKeyMode = slot.Strategy
			if channel.ChannelInfo.MultiKeyMode != constant.MultiKeyModeRandom &&
				channel.ChannelInfo.MultiKeyMode != constant.MultiKeyModePolling {
				channel.ChannelInfo.MultiKeyMode = constant.MultiKeyModePolling
			}
		}
		// 分组家族只提供新建初始值：向导里操作者手填（或清空）过的 logo 优先。
		// 手填值整体成对使用，避免把 A 组默认浅色与 B 组默认深色拼在一起。
		branding := uterapiBrandingForGroup(upstreamGroup)
		if req.Branding != nil {
			branding = &dto.ChannelBranding{
				Logo:     req.Branding.Logo,
				LogoDark: req.Branding.LogoDark,
			}
		}
		var batchPricingConfig json.RawMessage
		if req.BatchPricingConfig != nil {
			encoded, marshalErr := common.Marshal(req.BatchPricingConfig)
			if marshalErr != nil {
				reason := common.LogText("encode batch pricing config failed: %v", marshalErr)
				results = append(results, gin.H{"name": name, "group": upstreamGroup, "error": reason})
				lastErr = reason
				continue
			}
			batchPricingConfig = encoded
		}
		channelSettings := dto.ChannelOtherSettings{
			Branding:           branding,
			BatchPricingConfig: batchPricingConfig,
			// Persist the create idempotency key on every channel produced by this
			// request so a retry can reclaim the whole batch atomically by key.
			CreateIdempotencyKey: strings.TrimSpace(req.IdempotencyKey),
			// 新建渠道从落库第一刻起就声明为渠道独立定价待验证状态，
			// 即使价格表为空也绝不回退到旧版全局价格。
			PricingMode: dto.ChannelPricingModeScopedPending,
			// Model detection and auto-apply are opt-in per channel. New channels
			// start with both off so an operator must consciously enable them;
			// collectPendingUpstreamModelChanges still filters any later check
			// to this group's family, so the whole-account catalogue cannot leak in.
			UpstreamModelUpdateCheckEnabled:    false,
			UpstreamModelUpdateAutoSyncEnabled: false,
		}
		channel.SetOtherSettings(channelSettings)
		// Uter-API 专用创建端点必须和通用 AddChannel 一样继承系统设置
		// 「优特-API」里的控制台登录信息。这里只补 console 块：BaseURL 已由
		// 托管上游地址确定、Key 已由 slot 确定，凭据里的同名值不能覆盖它们。
		// 密码只在服务端以加密信封写入 OtherSettings，绝不回传浏览器。
		mergedSettings, credErr := mergeConsoleCredentialsIntoSettings(
			channel.OtherSettings, consoleCredentials.LoginURL, consoleCredentials.Username, consoleCredentials.Password,
		)
		if credErr != nil {
			results = append(results, gin.H{"name": name, "group": upstreamGroup, "error": credErr.Error()})
			lastErr = credErr.Error()
			continue
		}
		channel.OtherSettings = mergedSettings
		if err := validateChannel(&channel, true); err != nil {
			results = append(results, gin.H{"name": name, "group": upstreamGroup, "error": err.Error()})
			lastErr = err.Error()
			continue
		}
		batch := []model.Channel{channel}
		// Insert the channel, its disabled status and disabled abilities in one
		// transaction. There is no committed state in which this Uter-API channel
		// is enabled before price verification.
		if err := model.InsertChannelsForUter(batch, settingsMode); err != nil {
			results = append(results, gin.H{"name": name, "group": upstreamGroup, "error": err.Error()})
			lastErr = err.Error()
			continue
		}
		channel = batch[0]
		channel.Status = common.ChannelStatusUnknown
		created++
		createdChannel, _ := model.GetChannelByIDForPricing(channel.Id, false)
		if createdChannel == nil || createdChannel.Key == "" {
			createdChannel = &channel
		}
		written := 0
		pricingErr := ""
		priceRatio := 1.0
		groupName := ""
		// Dedicated wizard 创建同样必须按渠道类型分派 compile-time 身份写入器。
		// 历史实现无条件调用 channel 64 的 SyncUterAPIChannelPricing，导致
		// type 66/67 价格行 provider 被写成 "uterapi"，card_original_price 缺失，
		// 「优特官方价」基准取不到、批量定价全部被跳过、销售价算不出来。
		var syncCount int
		var syncRatio float64
		var syncGroup string
		var syncErr error
		switch createdChannel.Type {
		case constant.ChannelTypeUterClaude:
			syncCount, syncRatio, syncGroup, syncErr = service.SyncUterClaudeChannelPricing(ctx, createdChannel, upstreamGroup)
		case constant.ChannelTypeUterGPT:
			syncCount, syncRatio, syncGroup, syncErr = service.SyncUterGPTChannelPricing(ctx, createdChannel, upstreamGroup)
		default:
			syncCount, syncRatio, syncGroup, syncErr = service.SyncUterAPIChannelPricing(ctx, createdChannel, upstreamGroup)
		}
		if syncErr != nil {
			pricingErr = syncErr.Error()
			common.SysError(common.LogText("Uter-API price sync failed after create: channel_id=%d, error=%v", channel.Id, syncErr))
		} else {
			written = syncCount
			priceRatio = syncRatio
			groupName = syncGroup
		}
		if pricingErr == "" && req.PricingRule != nil {
			applied, applyErr := applyUterCreatePricingRule(
				channel.Id, servedModels, req.PricingRule,
			)
			if applyErr != nil {
				pricingErr = applyErr.Error()
			} else {
				written = applied
			}
		}
		entry := gin.H{
			"channel_id": channel.Id, "name": name, "type": channel.Type,
			"base_url": base, "models": servedModels, "pricing_written": written,
			"group": upstreamGroup, "group_name": groupName, "price_ratio": priceRatio,
			"keys": len(usableKeys), "status": 0, "pricing_verified": false,
		}
		// A multi-key slot may succeed with a healthy subset. The operator
		// still needs to know that some keys were dropped, otherwise the
		// channel looks fully configured while failover capacity is missing.
		if len(usableKeys) < len(keys) {
			reason := strings.TrimSpace(discoveryErr)
			if reason == "" {
				reason = "one or more keys failed model discovery"
			}
			entry["keys_total"] = len(keys)
			entry["keys_usable"] = len(usableKeys)
			entry["key_warning"] = common.LogText(
				"%d of %d keys were usable; %s", len(usableKeys), len(keys), reason,
			)
		}
		// 自动更新配置属于渠道自身的持久配置，与本次价格是否可计费无关。
		// 必须在计费门禁之前落库，避免待核模型把 schedule 一起吞掉（BUG#1）。
		if req.PricingSchedule != nil {
			if err := service.SetChannelPricingSchedule(channel.Id, *req.PricingSchedule); err != nil {
				pricingErr = common.LogText("persist pricing schedule failed: %v", err)
			}
		}
		// 价格同步成功也不等于可计费：逐个模型确认存在可计费的渠道级价格后，
		// 才允许把渠道从禁用切到启用，并把定价模式升级为 ACTIVE。
		if pricingErr == "" {
			if missing := unbillableChannelModels(channel.Id, servedModels); len(missing) > 0 {
				pricingErr = common.LogText("pricing verification failed for models: %s", strings.Join(missing, ","))
			}
		}
		if pricingErr == "" {
			// 基于落库后的 settings 升级定价模式：批量定价规则、控制台凭据和
			// 幂等键都已经在行内，重新读取可以避免旧的本地副本把它们抹掉。
			if err := activateUterCreatedChannel(channel.Id); err != nil {
				pricingErr = common.LogText("activate verified channel failed: %v", err)
			} else {
				entry["status"] = common.ChannelStatusEnabled
				entry["pricing_verified"] = true
			}
		}
		if pricingErr != "" {
			entry["pricing_error"] = pricingErr
			lastErr = pricingErr
			common.SysError(common.LogText(
				"Uter-API channel stays disabled: channel_id=%d, reason=%s", channel.Id, pricingErr,
			))
		}
		results = append(results, entry)
	}
	recordManageAudit(c, "channel.create.uterapi", map[string]any{
		"group": group, "created": created,
	})
	if created == 0 {
		if lastErr == "" {
			lastErr = "no Uter-API channel could be created"
		}
		common.ApiError(c, errors.New(lastErr))
		return
	}
	common.ApiSuccess(c, gin.H{"channels": results, "created": created})
}

// applyUterCreatePricingRule applies the wizard rule to every selected model
// after the authoritative upstream snapshot has been written. A rule that
// updates nothing is a failure: an enabled channel must never silently fall
// back to a global price.
func applyUterCreatePricingRule(
	channelID int,
	models []string,
	rule *uterapiCreatePricingRule,
) (int, error) {
	if rule == nil {
		return 0, nil
	}
	applied, err := service.ApplyChannelBatchPricingWithOptions(
		channelID,
		service.BatchPricingOptions{
			Models:          models,
			Basis:           rule.Basis,
			BasePriceKind:   rule.BasePriceKind,
			Mode:            rule.Mode,
			Value:           rule.Value,
			Dimensions:      rule.Dimensions,
			DimensionValues: rule.DimensionValues,
		},
	)
	if err != nil {
		return 0, err
	}
	// Zero updated rows is not by itself a failure: the snapshot sync may
	// already have derived the same sale price from this rule. The billability
	// gate below is the single authority for whether the channel may activate.
	if applied == nil {
		return 0, nil
	}
	return applied.Updated, nil
}

// activateUterCreatedChannel upgrades a verified channel from its persisted
// row, so arbitrary settings written earlier in the same flow survive the
// pricing-mode transition. The id-space-aware activation keeps relay and
// settings channels in their own tables.
func activateUterCreatedChannel(channelID int) error {
	channel, err := model.GetChannelByIDForPricing(channelID, false)
	if err != nil {
		return err
	}
	if channel == nil {
		return fmt.Errorf("channel %d not found after creation", channelID)
	}
	settings := channel.GetOtherSettings()
	settings.PricingMode = dto.ChannelPricingModeScopedActive
	raw, err := common.Marshal(settings)
	if err != nil {
		return err
	}
	return model.ActivateVerifiedUterChannel(channelID, string(raw))
}

// createUterRouteChannelFromWizard is the type-65 branch of the dedicated
// create endpoint. It deliberately mirrors Uter-Claude: insert one real
// channel, sync its catalogue prices, apply the operator's configured sale
// price rule, verify billability and activate. There is no draft row and no
// separate publish step, so a failed create never leaves a half-built channel
// behind for the next submit to clean up.
func createUterRouteChannelFromWizard(c *gin.Context, req uterapiCreateRequest, group string, settingsMode bool) {
	fail := func(err error) {
		common.ApiError(c, err)
	}

	base := strings.TrimSpace(req.BaseURL)
	if base == "" {
		base = service.UterRouteUpstreamBaseURL()
	}
	if !service.IsUterRouteEndpoint(base) {
		fail(errors.New("The selected Base URL is not the configured Uter-Router endpoint"))
		return
	}
	if err := service.ValidateUterRouteFetchEndpoint(base); err != nil {
		fail(err)
		return
	}
	snapshot, err := service.FetchUterRouteUpstream(c.Request.Context(), base)
	if err != nil {
		fail(err)
		return
	}

	// Uter-Router owns an independent credential resolver and one channel with
	// all keys attached. It must not use any Uter-API-family slot logic.
	resolved, _ := resolveUterRouteCreateSlotsWithSkipped(
		req.Slots, service.FeaturedChannelProviderCredentials(),
	)
	if len(resolved) == 0 || len(resolved[0].Keys) == 0 {
		fail(errors.New("no Uter-Router API key is available for this channel"))
		return
	}
	slot := resolved[0]
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = strings.TrimSpace(slot.Name)
	}
	if name == "" {
		fail(errors.New("channel name is required"))
		return
	}

	// The catalogue is the only authorised model source. Models from another
	// provider can never be smuggled in through the wizard's model list.
	models, err := requestedUterAPIModels(
		req.Models, req.ModelMapping, service.UterRouteCatalogModelNames(snapshot),
	)
	if err != nil {
		fail(err)
		return
	}
	if len(models) == 0 {
		fail(errors.New("no Uter-Router model was selected"))
		return
	}

	discountGroup := service.UterRouteDiscountGroupDefault
	if !service.IsUterRouteDiscountGroup(snapshot, discountGroup) {
		fail(fmt.Errorf("unknown Uter-Router discount group %q", discountGroup))
		return
	}
	mappingJSON := strings.TrimSpace(req.ModelMapping)
	channel := model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: name, BaseURL: &base,
		Key: strings.Join(slot.Keys, "\n"), Models: strings.Join(models, ","),
		Group: group, Status: 0, CreatedTime: common.GetTimestamp(),
	}
	if mappingJSON != "" {
		mappingValue := mappingJSON
		channel.ModelMapping = &mappingValue
	}
	if len(slot.Keys) > 1 {
		channel.ChannelInfo.IsMultiKey = true
		channel.ChannelInfo.MultiKeySize = len(slot.Keys)
		channel.ChannelInfo.MultiKeyMode = slot.Strategy
	}
	var batchPricingConfig json.RawMessage
	if req.BatchPricingConfig != nil {
		encoded, marshalErr := common.Marshal(req.BatchPricingConfig)
		if marshalErr != nil {
			fail(marshalErr)
			return
		}
		batchPricingConfig = encoded
	}
	channel.SetOtherSettings(dto.ChannelOtherSettings{
		BatchPricingConfig:                 batchPricingConfig,
		CreateIdempotencyKey:               strings.TrimSpace(req.IdempotencyKey),
		PricingMode:                        dto.ChannelPricingModeScopedPending,
		UpstreamModelUpdateCheckEnabled:    false,
		UpstreamModelUpdateAutoSyncEnabled: false,
	})
	if err := validateChannel(&channel, true); err != nil {
		fail(err)
		return
	}
	batch := []model.Channel{channel}
	if err := model.InsertChannelsForUter(batch, settingsMode); err != nil {
		fail(err)
		return
	}
	created := batch[0]

	if err := service.SetUterRouteDiscountGroup(created.Id, discountGroup); err != nil {
		fail(err)
		return
	}
	// 渠道刚以禁用状态插入，必须走创建态 bootstrap 同步入口；普通单渠道
	// 同步只接受已启用渠道，会把刚插入的 65 类型渠道误判为不存在。
	if _, err := service.RunUterRouteBootstrapSyncForChannelWithGroup(
		c.Request.Context(), created.Id, discountGroup,
	); err != nil {
		fail(err)
		return
	}
	if req.PricingRule == nil {
		fail(errors.New("the configured sale price rule is required before an Uter-Router channel can be created"))
		return
	}
	appliedCount, err := applyUterCreatePricingRule(created.Id, models, req.PricingRule)
	if err != nil {
		fail(err)
		return
	}
	// 自动更新配置先于计费门禁落库：即使本次存在待核模型，也不能丢失运营
	// 已提交的检测/官方/渠道同步节奏（BUG#1 根治）。
	if req.PricingSchedule != nil {
		if err := service.SetChannelPricingSchedule(created.Id, *req.PricingSchedule); err != nil {
			fail(fmt.Errorf("persist pricing schedule failed: %w", err))
			return
		}
	}
	if missing := unbillableChannelModels(created.Id, models); len(missing) > 0 {
		fail(fmt.Errorf("billable prices are missing for models: %s", strings.Join(missing, ",")))
		return
	}
	if err := activateUterCreatedChannel(created.Id); err != nil {
		fail(err)
		return
	}
	if !settingsMode {
		model.InitChannelCache()
		syncUpstreamMonitorForChannels([]int{created.Id})
	}
	recordManageAudit(c, "channel.create.uterroute", map[string]any{
		"id": created.Id, "models": len(models), "keys": len(slot.Keys),
	})
	common.ApiSuccess(c, gin.H{
		"channels": []gin.H{{
			"channel_id": created.Id, "name": name, "type": created.Type,
			"base_url": base, "models": channel.Models, "pricing_written": appliedCount,
			"keys": len(slot.Keys), "status": common.ChannelStatusEnabled,
			"pricing_verified": true,
		}},
		"created": 1,
	})
}

// resolveGenericUterAPIUpstreamGroup refuses to reinterpret the downstream
// user group as an upstream billing group. A key that did not come from a
// configured slot has no authoritative upstream group and must fail closed.
func resolveGenericUterAPIUpstreamGroup(fill channelProviderCredentialFill, downstreamGroup string) (string, error) {
	if group := strings.TrimSpace(fill.UpstreamBillingGroup); group != "" {
		return group, nil
	}
	return "", errors.New("Uter-API upstream billing group is unavailable for the supplied key")
}

// syncUterAPIPricingAfterGenericCreate applies the dedicated wizard's price
// gate to a type-64 channel created through the generic POST /api/channel.
// Previously that path inserted an enabled channel with no channel-scoped
// price and no recorded billing group, so every request fell back to the
// global price and scheduled refreshes silently skipped the channel.
func syncUterAPIPricingAfterGenericCreate(parent context.Context, channelIDs []int, group string) {
	_ = parent // request contexts are cancelled when the handler returns
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	group = strings.TrimSpace(group)
	if group == "" {
		group = "default"
	}
	for _, channelID := range channelIDs {
		channel, err := model.GetChannelById(channelID, true)
		if err != nil || channel == nil {
			continue
		}
		if err := service.SetGenericUpstreamBillingGroup(channelID, group); err != nil {
			common.SysError(common.LogText("Uter-API generic create group failed: channel_id=%d, error=%v", channelID, err))
			continue
		}
		models := channel.GetModels()
		// 创建路径必须按渠道类型分派到各自的 compile-time 身份写入器，
		// 与定时/刷新路径 (uterapi_upstream_task.go) 保持一致。历史实现无条件
		// 调用 channel 64 的 SyncUterAPIChannelPricing，导致 type 66/67 的价格行
		// provider 被写成 "uterapi"：isBrandedUterSixPriceProvider 判定为假，
		// setBrandedCardOriginalPrice 跳过，normalized_pricing 缺失
		// card_original_price，最终「优特官方价」基准取不到、批量定价全部
		// RULE_BASE_PRICE_MISSING 被跳过、销售价算不出来。
		var written int
		var syncErr error
		switch channel.Type {
		case constant.ChannelTypeUterClaude:
			written, _, _, syncErr = service.SyncUterClaudeChannelPricing(ctx, channel, group)
		case constant.ChannelTypeUterGPT:
			written, _, _, syncErr = service.SyncUterGPTChannelPricing(ctx, channel, group)
		default:
			written, _, _, syncErr = service.SyncUterAPIChannelPricing(ctx, channel, group)
		}
		reason := ""
		switch {
		case syncErr != nil:
			reason = syncErr.Error()
		case written == 0:
			reason = "no billable channel price was derived"
		default:
			if missing := unbillableChannelModels(channelID, models); len(missing) > 0 {
				reason = common.LogText("pricing verification failed for models: %s", strings.Join(missing, ","))
			}
		}
		if reason != "" {
			common.SysError(common.LogText("Uter-API channel stays disabled after generic create: channel_id=%d, reason=%s", channelID, reason))
			continue
		}
		settings := channel.GetOtherSettings()
		// Generic create bypasses the dedicated Uter-API endpoint, so no logo
		// was derived from the upstream group. Fill it here before activation;
		// a custom operator logo is preserved by the ownership guard.
		applyUterapiGroupBrandingIfOwned(&settings, group)
		settings.PricingMode = dto.ChannelPricingModeScopedActive
		raw, marshalErr := common.Marshal(settings)
		if marshalErr != nil {
			common.SysError(common.LogText("encode active pricing mode failed: channel_id=%d, error=%v", channelID, marshalErr))
			continue
		}
		if err := model.ActivateVerifiedUterAPIChannel(channelID, string(raw)); err != nil {
			common.SysError(common.LogText("activate verified Uter-API channel failed: channel_id=%d, error=%v", channelID, err))
		}
	}
}

// uterAPIPricingInputsChanged reports whether an edit invalidates the channel's
// verified Uter-API price: credentials and upstream endpoint decide which key
// and catalogue quote was authorized; served models and redirect aliases decide
// which request names need price rows. Masked keys mean "unchanged" and must
// not trigger a needless re-verification.
func uterAPIPricingInputsChanged(updated *PatchChannel, origin *model.Channel, requestData map[string]any) bool {
	if updated == nil || origin == nil {
		return false
	}
	if _, ok := requestData["key"]; ok && channelKeyCredentialChanged(updated.Key, origin.Key) {
		return true
	}
	if _, ok := requestData["base_url"]; ok && !equalStringPtr(updated.BaseURL, origin.BaseURL) {
		return true
	}
	if _, ok := requestData["models"]; ok && updated.Models != origin.Models {
		return true
	}
	if _, ok := requestData["model_mapping"]; ok && updated.GetModelMapping() != origin.GetModelMapping() {
		return true
	}
	return false
}

func channelKeyCredentialChanged(next, previous string) bool {
	if next == previous {
		return false
	}
	previousKeys := make(map[string]struct{})
	for _, line := range strings.Split(strings.Trim(previous, "\n"), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			previousKeys[line] = struct{}{}
		}
	}
	for _, line := range strings.Split(strings.Trim(next, "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || common.IsMaskedSecret(line) {
			continue
		}
		if _, unchanged := previousKeys[line]; !unchanged {
			return true
		}
	}
	return false
}

// syncUterAPIPricingAfterEdit re-verifies an existing channel after its
// credential, endpoint, served models or redirect aliases changed. The channel
// is disabled before this runs, and is restored only when every served model
// still has a configured channel-scoped price. No refresh re-derives a sale
// price from the upstream document, so operator-edited prices are preserved.
func syncUterAPIPricingAfterEdit(parent context.Context, channelID, restoreStatus int, group string) {
	_ = parent // request contexts are cancelled when the handler returns
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		return
	}
	// The caller passes the group committed with this edit. Reading the shared
	// option here would make a concurrent group change silently swap the
	// authorization scope after the channel row was already saved.
	group = strings.TrimSpace(group)
	if group == "" {
		group = strings.TrimSpace(service.GetGenericUpstreamBillingGroup(channelID))
	}
	if group == "" {
		common.SysError(common.LogText("Uter-API edit re-verification aborted: channel_id=%d, no recorded billing group", channelID))
		return
	}
	created, unresolved, aliasErr := service.EnsureRedirectAliasPricing(channelID)
	if aliasErr != nil {
		common.SysError(common.LogText("Uter-API alias pricing after edit failed: channel_id=%d, error=%v", channelID, aliasErr))
	} else if len(unresolved) > 0 {
		common.SysError(common.LogText("Uter-API alias pricing after edit unresolved: channel_id=%d, aliases=%s", channelID, strings.Join(unresolved, ",")))
	} else if created > 0 {
		model.InitChannelCache()
	}

	// A post-edit re-verification must re-derive the AUTO sale price under the
	// new credentials/endpoint/models: the old price was authorized under the
	// previous inputs. A periodic Refresh would write an empty sale price and
	// clear the AUTO row, leaving the channel permanently disabled. Re-derive
	// keeps operator/batch prices intact via the Upsert owner gate.
	// 编辑重验证同样按渠道类型分派 compile-time 身份，避免 type 66/67 价格行
	// 被写成 channel 64 的 "uterapi" 身份而丢失 card_original_price。
	var written int
	var syncErr error
	switch channel.Type {
	case constant.ChannelTypeUterClaude:
		written, syncErr = service.ReverifyUterClaudeChannelPricing(ctx, channel, group)
	case constant.ChannelTypeUterGPT:
		written, syncErr = service.ReverifyUterGPTChannelPricing(ctx, channel, group)
	default:
		written, syncErr = service.ReverifyUterAPIChannelPricing(ctx, channel, group)
	}
	reason := ""
	switch {
	case syncErr != nil:
		reason = syncErr.Error()
	case written == 0:
		reason = "no billable channel price was derived"
	default:
		if missing := unbillableChannelModels(channelID, channel.GetModels()); len(missing) > 0 {
			reason = common.LogText("pricing verification failed for models: %s", strings.Join(missing, ","))
		}
	}
	if reason == "" {
		verifyResult, verifyErr := service.AutoVerifyChannelPricingWithContext(ctx, channelID)
		if verifyFailure := service.ChannelPricingVerificationFailure(verifyResult, verifyErr); verifyFailure != nil {
			reason = verifyFailure.Error()
		}
	}
	settings := channel.GetOtherSettings()
	if reason != "" {
		settings.PricingMode = dto.ChannelPricingModeScopedPending
		common.SysError(common.LogText("Uter-API channel stays disabled after edit: channel_id=%d, reason=%s", channelID, reason))
	} else {
		settings.PricingMode = dto.ChannelPricingModeScopedActive
		if restoreStatus == common.ChannelStatusEnabled {
			model.UpdateChannelStatus(channelID, "", common.ChannelStatusEnabled, "pricing_reverified")
		}
	}
	if raw, marshalErr := common.Marshal(settings); marshalErr == nil {
		if err := model.DB.Model(&model.Channel{}).Where("id = ?", channelID).
			Update("settings", string(raw)).Error; err != nil {
			common.SysError(common.LogText("persist Uter-API pricing mode after edit failed: channel_id=%d, error=%v", channelID, err))
		}
	}
	model.InitChannelCache()
}

// rollbackUterAPIChannel removes a draft that failed to enter its disabled
// state. Leaving such a row behind is unsafe: it was inserted with the enabled
// default and has no verified channel price.
func rollbackUterAPIChannel(channelID int) error {
	if channelID <= 0 {
		return nil
	}
	_, err := model.BatchDeleteChannels([]int{channelID})
	return err
}

// unbillableChannelModels returns every selected model without a uniquely
// resolvable, configured channel-scoped price. An official-only row, a review
// row or a missing row all count as unbillable, so no request can fall back to
// the global price while any of these models remains selected.
//
// Uter-Router publishes one price identity per upstream group. Those rows carry
// a condition key and therefore cannot be resolved by the legacy identity-free
// lookup. For such a model every published group identity must be billable;
// one group's price must never vouch for another group's charge.
func unbillableChannelModels(channelID int, models []string) []string {
	rowsByModel := make(map[string][]model.ChannelModelPricing)
	rows, err := model.ListChannelModelPricing(channelID)
	if err == nil {
		for _, row := range rows {
			name := strings.TrimSpace(row.ModelName)
			if name != "" {
				rowsByModel[name] = append(rowsByModel[name], row)
			}
		}
	}
	missing := make([]string, 0)
	for _, name := range models {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !channelModelBillableAcrossIdentities(channelID, name, rowsByModel[name], err == nil) {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	return missing
}

func channelModelBillableAcrossIdentities(
	channelID int,
	modelName string,
	rows []model.ChannelModelPricing,
	listOK bool,
) bool {
	if model.ResolveEffectiveChannelPricing(channelID, modelName).Billable {
		return true
	}
	// A failed row listing must fail closed. A successful listing with no
	// group-aware rows also fails closed here: the legacy lookup above was the
	// only authority for those rows and it already said "not billable".
	if !listOK {
		return false
	}
	grouped := 0
	for _, row := range rows {
		group, ok := model.UpstreamGroupFromConditionKey(row.ConditionKey)
		if !ok || strings.TrimSpace(group) == "" {
			continue
		}
		grouped++
		identity := model.ChannelPricingIdentity{
			ChannelId:    channelID,
			ModelName:    modelName,
			Provider:     row.Provider,
			Region:       row.Region,
			DeploymentId: row.DeploymentId,
			Dimensions: model.ChannelPricingDimensions{
				ServiceTier:    row.ServiceTier,
				ConditionKey:   row.ConditionKey,
				Unit:           row.PricingUnit,
				Currency:       row.Currency,
				PriceDimension: row.PriceDimension,
			},
		}
		if !model.ResolveEffectiveChannelPricingFor(identity).Billable {
			return false
		}
	}
	return grouped > 0
}

func normalizeUterAPIKeys(list []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(list))
	for _, raw := range list {
		key := strings.TrimSpace(raw)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, key)
	}
	return out
}

// resolveUterAPIRequestTail walks a redirect mapping to the upstream model a
// request name actually calls. A cycle is rejected rather than guessed.
func resolveUterAPIRequestTail(mapping map[string]string, start string) (string, bool) {
	current := start
	visited := map[string]bool{current: true}
	for {
		mapped, exists := mapping[current]
		if !exists || strings.TrimSpace(mapped) == "" {
			return current, false
		}
		mapped = strings.TrimSpace(mapped)
		if visited[mapped] {
			if mapped == current {
				return current, false
			}
			return "", true
		}
		visited[mapped] = true
		current = mapped
	}
}

// requestedUterAPIModels validates wizard-selected request names against the
// models the key can actually call. Redirect aliases stay in the channel model
// list so price rows are keyed by the name relay bills against, but every
// alias must resolve to an authorized upstream model.
func requestedUterAPIModels(raw string, mappingJSON string, authorized []string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return authorized, nil
	}
	mapping := map[string]string{}
	if strings.TrimSpace(mappingJSON) != "" {
		if err := common.UnmarshalJsonStr(mappingJSON, &mapping); err != nil {
			return nil, fmt.Errorf("invalid model mapping: %w", err)
		}
		for source, target := range mapping {
			if strings.TrimSpace(target) == "" {
				return nil, fmt.Errorf("model mapping target for %q is empty", source)
			}
		}
	}
	authorizedSet := make(map[string]bool, len(authorized))
	for _, name := range authorized {
		authorizedSet[strings.TrimSpace(name)] = true
	}
	seen := make(map[string]bool)
	models := make([]string, 0)
	for _, name := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == '\t' || r == ' '
	}) {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		tail, cyclic := resolveUterAPIRequestTail(mapping, name)
		if cyclic || tail == "" {
			return nil, fmt.Errorf("model mapping cycle for %q", name)
		}
		if !authorizedSet[tail] {
			return nil, fmt.Errorf("model %q is not authorized for this group", name)
		}
		models = append(models, name)
	}
	if len(models) == 0 {
		return nil, errors.New("no selected model is authorized for this group")
	}
	return models, nil
}

// discoverUterAPIModels returns the models every usable key can call. A failing
// key is dropped; a model visible to only one key is excluded so polling can
// never route a request to a key that cannot serve it. The box fails only when
// no key works.
func discoverUterAPIModels(ctx context.Context, keys []string, channelType int) ([]string, []string, string) {
	usable := make([]string, 0, len(keys))
	lastErr := ""
	perKey := make([][]string, 0, len(keys))
	base := uterapiBaseURLForChannelType(channelType)
	for _, key := range keys {
		found, err := service.OpenAIModelIDsWithUterAPICache(ctx, base, key)
		if err != nil {
			lastErr = err.Error()
			continue
		}
		if len(found) == 0 {
			lastErr = "upstream returned an empty model catalogue"
			continue
		}
		usable = append(usable, key)
		perKey = append(perKey, found)
	}
	if len(perKey) == 0 {
		return []string{}, usable, lastErr
	}
	commonToAll := make(map[string]bool)
	for _, name := range perKey[0] {
		commonToAll[name] = true
	}
	for _, list := range perKey[1:] {
		current := make(map[string]bool, len(list))
		for _, name := range list {
			current[name] = true
		}
		for name := range commonToAll {
			if !current[name] {
				delete(commonToAll, name)
			}
		}
	}
	models := make([]string, 0, len(commonToAll))
	for name := range commonToAll {
		models = append(models, name)
	}
	sort.Strings(models)
	return models, usable, lastErr
}

// Create-preview discovery for each managed Uter channel resolves that
// channel's own saved credentials, then asks that channel's own upstream
// catalogue which models the selected billing group authorizes. The picker and
// the final create gate therefore consume the same set. No cross-channel key,
// group catalogue or provider identity is consulted.
func fetchUterAPISettingsGroupAuthorizedModels(ctx context.Context, group, submittedKey string) ([]string, error) {
	group = strings.TrimSpace(group)
	if group == "" {
		return nil, errors.New("upstream billing group is required")
	}
	submitted := []uterapiKeySlot{{Name: "create-preview", Group: group}}
	if key := strings.TrimSpace(submittedKey); key != "" {
		submitted[0].Keys = strings.Split(key, "\n")
	}
	resolved, skipped := resolveUterAPICreateSlotsWithSkipped(ctx, submitted, service.UterAPIChannelProviderCredentials())
	if len(skipped) > 0 || len(resolved) == 0 {
		return nil, errors.New("no API key available for this slot")
	}
	keys := make([]string, 0)
	for _, slot := range resolved {
		keys = append(keys, slot.Keys...)
	}
	models, err := service.DiscoverAuthorizedUterAPIModels(
		ctx, service.UterAPIUpstreamBaseURLForChannel(), group, keys, service.UterAPIProviderID,
	)
	if err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, errors.New("no model is authorized for the selected group")
	}
	return models, nil
}

func fetchUterClaudeSettingsGroupAuthorizedModels(ctx context.Context, group, submittedKey string) ([]string, error) {
	group = strings.TrimSpace(group)
	if group == "" {
		return nil, errors.New("upstream billing group is required")
	}
	submitted := []uterapiKeySlot{{Name: "create-preview", Group: group}}
	if key := strings.TrimSpace(submittedKey); key != "" {
		submitted[0].Keys = strings.Split(key, "\n")
	}
	resolved, skipped := resolveUterClaudeCreateSlotsWithSkipped(ctx, submitted, service.UterClaudeChannelProviderCredentials())
	if len(skipped) > 0 || len(resolved) == 0 {
		return nil, errors.New("no API key available for this slot")
	}
	keys := make([]string, 0)
	for _, slot := range resolved {
		keys = append(keys, slot.Keys...)
	}
	models, err := service.DiscoverAuthorizedUterAPIModels(
		ctx, service.UterClaudeUpstreamBaseURLForChannel(), group, keys, service.UterClaudeProviderID,
	)
	if err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, errors.New("no model is authorized for the selected group")
	}
	return models, nil
}

func fetchUterGPTSettingsGroupAuthorizedModels(ctx context.Context, group, submittedKey string) ([]string, error) {
	group = strings.TrimSpace(group)
	if group == "" {
		return nil, errors.New("upstream billing group is required")
	}
	submitted := []uterapiKeySlot{{Name: "create-preview", Group: group}}
	if key := strings.TrimSpace(submittedKey); key != "" {
		submitted[0].Keys = strings.Split(key, "\n")
	}
	resolved, skipped := resolveUterGPTCreateSlotsWithSkipped(ctx, submitted, service.UterGPTChannelProviderCredentials())
	if len(skipped) > 0 || len(resolved) == 0 {
		return nil, errors.New("no API key available for this slot")
	}
	keys := make([]string, 0)
	for _, slot := range resolved {
		keys = append(keys, slot.Keys...)
	}
	models, err := service.DiscoverAuthorizedUterAPIModels(
		ctx, service.UterGPTUpstreamBaseURLForChannel(), group, keys, service.UterGPTProviderID,
	)
	if err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, errors.New("no model is authorized for the selected group")
	}
	return models, nil
}

// GetUterAPIPricingGroups lists the upstream billing groups and their price
// multipliers so the create flow can bind a key to the group it was issued for.
func GetUterAPIPricingGroups(c *gin.Context) {
	requestedType, _ := strconv.Atoi(c.Query("type"))
	ctx, _ := service.WithUterAPIUpstreamCache(c.Request.Context())
	var groups []service.UterAPIGroup
	var err error
	switch requestedType {
	case constant.ChannelTypeUterAPI:
		groups, err = service.FetchUterAPIGroups(ctx)
	case constant.ChannelTypeUterClaude:
		groups, err = service.FetchUterClaudeGroups(ctx)
	case constant.ChannelTypeUterGPT:
		groups, err = service.FetchUterGPTGroups(ctx)
	default:
		common.ApiErrorMsg(c, "unsupported Uter channel type")
		return
	}
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, gin.H{"groups": groups})
}
