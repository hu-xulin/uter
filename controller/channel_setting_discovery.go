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
	"errors"
	"fmt"
	"net/http"
	"slices"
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

// Handlers in this file are the Channel Settings page's own copies of model
// discovery and draft actions. Each resolves the channel row from
// channel_settings so discovery for one page cannot rewrite the other.

// DetectChannelSettingUpstreamModelUpdates is the Channel Settings twin of DetectChannelUpstreamModelUpdates. It resolves the
// channel row against channel_settings only.
func DetectChannelSettingUpstreamModelUpdates(c *gin.Context) {
	var req applyChannelUpstreamModelUpdatesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	if req.ID <= 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "invalid channel id",
		})
		return
	}

	channel, err := model.GetChannelSettingAsChannel(req.ID, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	settings := channel.GetOtherSettings()
	modelsChanged, autoAdded, err := checkAndPersistChannelUpstreamModelUpdatesWithContext(c.Request.Context(), channel, &settings, true, false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if modelsChanged {
		refreshChannelRuntimeCache()
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": detectChannelUpstreamModelUpdatesResult{
			ChannelID:       channel.Id,
			ChannelName:     channel.Name,
			AddModels:       normalizeModelNames(settings.UpstreamModelUpdateLastDetectedModels),
			RemoveModels:    normalizeModelNames(settings.UpstreamModelUpdateLastRemovedModels),
			LastCheckTime:   settings.UpstreamModelUpdateLastCheckTime,
			AutoAddedModels: autoAdded,
		},
	})
}

// ProbeChannelSettingModelSubstitutions is the Channel Settings twin of ProbeChannelModelSubstitutions. It resolves the
// channel row against channel_settings only.
func ProbeChannelSettingModelSubstitutions(c *gin.Context) {
	var req modelSubstitutionProbeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	models := make([]string, 0, len(req.Models))
	seen := map[string]struct{}{}
	for _, name := range req.Models {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		models = append(models, name)
	}
	if len(models) == 0 || len(models) > service.MaxModelSubstitutionProbeModels() {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}

	baseURL := strings.TrimSpace(req.BaseURL)
	apiKey := strings.TrimSpace(req.Key)
	protocol := strings.TrimSpace(req.Protocol)
	mapping := service.ParseModelMapping(req.ModelMapping)
	if req.ChannelID <= 0 && apiKey == "" {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if req.ChannelID > 0 {
		endpoint, err := service.ChannelEndpoint(req.ChannelID, req.KeyIndex)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		baseURL = endpoint.BaseURL
		apiKey = endpoint.APIKey
		mapping = endpoint.ModelMapping
		channel, err := model.GetChannelSettingAsChannel(req.ChannelID, false)
		if err != nil || channel == nil {
			common.ApiErrorT(c, "Channel not found")
			return
		}
		// A saved channel's protocol is authoritative; a browser-supplied
		// value is ignored so a wrong form value cannot send OpenAI JSON to an
		// Anthropic endpoint.
		protocol = service.UpstreamProtocolForChannel(channel.Type)
	} else if protocol == "" {
		protocol = service.UpstreamProtocolForChannel(req.ChannelType)
	}
	if protocol != service.UpstreamProtocolOpenAI && protocol != service.UpstreamProtocolAnthropic {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if err := service.ValidateProbeBaseURL(baseURL); err != nil {
		common.ApiError(c, err)
		return
	}

	results := service.ProbeModelSubstitutions(
		c.Request.Context(), baseURL, apiKey, protocol, mapping, models,
	)
	substitutions := make([]model.ModelSubstitution, 0)
	for _, row := range results {
		if !row.Substituted {
			continue
		}
		substitutions = append(substitutions, model.ModelSubstitution{
			ChannelID:      req.ChannelID,
			RequestedModel: row.RequestedModel,
			ReturnedModel:  row.ReturnedModel,
		})
	}
	common.ApiSuccess(c, gin.H{
		"checked":       len(results),
		"substitutions": substitutions,
		"results":       results,
	})
}

// CreateChannelSettingDraft is the Channel Settings twin of CreateChannelDraft. It resolves the
// channel row against channel_settings only.
func CreateChannelSettingDraft(c *gin.Context) {
	var req channelDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	if req.Type <= 0 {
		common.ApiErrorMsg(c, "Channel type is required")
		return
	}
	if reused := findReusableDraft(req.IdempotencyKey); reused != nil {
		common.ApiSuccess(c, gin.H{"id": reused.Id, "reused": true})
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = fmt.Sprintf("Draft channel %d", time.Now().Unix())
	}
	if err := validateChannelNameLength(name); err != nil {
		common.ApiError(c, err)
		return
	}
	group := strings.TrimSpace(req.Group)
	if group == "" {
		group = "default"
	}
	baseURL := strings.TrimSpace(req.BaseURL)

	// The create wizard creates its channel before the final AddChannel call,
	// so system-settings credentials must be filled here as well. Otherwise the
	// draft has no key and the final save cannot know the saved key's Add Mode.
	if strings.TrimSpace(req.Key) == "" || baseURL == "" {
		providerChannel := &model.Channel{
			Type:    req.Type,
			Key:     req.Key,
			Group:   group,
			BaseURL: &baseURL,
		}
		credentialFill, err := applyChannelProviderCredentialsDetailed(providerChannel)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		req.Key = providerChannel.Key
		if providerChannel.BaseURL != nil {
			baseURL = strings.TrimSpace(*providerChannel.BaseURL)
		}
		if credentialFill.UsedSavedKey && credentialFill.Mode != "" {
			req.Mode = credentialFill.Mode
			req.MultiKeyMode = credentialFill.MultiKeyMode
		}
	}

	// The create wizard persists the channel as a draft first, then finishes
	// configuration through UpdateChannel. The direct-create path (AddChannel)
	// derives multi-key state from mode; the draft path must do the same,
	// otherwise a wizard-created multi-key channel keeps IsMultiKey=false and
	// sends the newline-joined keys as one Authorization header, which net/http
	// rejects. Normalise the key here so the draft is correct from creation.
	channelInfo := model.ChannelInfo{}
	key := strings.TrimSpace(req.Key)
	if err := normalizeDraftCredentialMode(
		&channelInfo,
		&key,
		req.Mode,
		req.MultiKeyMode,
	); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}

	now := time.Now().Unix()
	other := dto.ChannelOtherSettings{
		Draft:               true,
		DraftIdempotencyKey: strings.TrimSpace(req.IdempotencyKey),
		DraftLastActiveAt:   now,
		// A new channel is scoped-pending from the first write onward. It must
		// never reach the global legacy price path, even while its price rows
		// are empty.
		PricingMode: dto.ChannelPricingModeScopedPending,
		// Upstream model detection and auto-apply are explicit per-channel
		// opt-ins. New drafts start with both off; enabling them is a separate
		// operator decision made in the configuration panel.
		UpstreamModelUpdateCheckEnabled:    false,
		UpstreamModelUpdateAutoSyncEnabled: false,
	}
	if constant.IsBailianCustomWizardChannelType(req.Type) && service.IsBailianBaseURL(baseURL) {
		probe := model.Channel{
			Type:    req.Type,
			Key:     key,
			BaseURL: &baseURL,
			Models:  strings.TrimSpace(req.Models),
		}
		other.BailianVerification = &dto.ChannelVerificationState{
			Generation:  1,
			Fingerprint: model.ChannelConfigFingerprint(&probe),
			Status:      dto.ChannelVerificationPending,
		}
	}
	raw, err := common.Marshal(other)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	channel := model.Channel{
		Type:          req.Type,
		Name:          name,
		Key:           key,
		Status:        0,
		BaseURL:       &baseURL,
		Models:        strings.TrimSpace(req.Models),
		Group:         group,
		OtherSettings: string(raw),
		ChannelInfo:   channelInfo,
		CreatedTime:   common.GetTimestamp(),
	}
	// Insert, forced-disabled status and disabled abilities share one
	// transaction: a partial draft can never survive a failed step.
	if err := model.InsertDraftChannel(&channel); err != nil {
		common.ApiError(c, err)
		return
	}
	channelID := channel.Id
	if channelID <= 0 {
		common.ApiErrorMsg(c, "Failed to create draft channel")
		return
	}
	model.InitChannelCache()
	recordManageAudit(c, "channel.draft.create", map[string]any{
		"name": name,
		"type": req.Type,
	})
	common.ApiSuccess(c, gin.H{"id": channelID})
}

// PublishChannelSettingDraft is the Channel Settings twin of PublishChannelDraft. It resolves the
// channel row against channel_settings only.
func PublishChannelSettingDraft(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	// 幂等键让「最终保存」的重试返回同一个结果，不会重复触发发布副作用。
	idempotencyKey := service.PublishIdempotencyKey(id, c.GetHeader("Idempotency-Key"))
	if previous, ok := service.GetPublishIdempotencyResult(idempotencyKey); ok {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{
			"id": previous.ChannelID, "already_published": true, "idempotent_replay": true,
		}})
		return
	}
	// 同一渠道的并发发布必须串行失败而不是互相覆盖；跨实例最终一致性由
	// 渠道 status 的已发布判断兜底。
	releaseLock, acquired := service.TryAcquireChannelPublishLock(id)
	if !acquired {
		c.JSON(http.StatusConflict, gin.H{
			"success": false, "error": "channel publish is already in progress",
		})
		return
	}
	defer releaseLock()

	channel, err := model.GetChannelSettingAsChannel(id, true)
	if err != nil || channel == nil {
		service.ReportChannelPublishFailure(id, "load_channel", err)
		common.ApiErrorMsg(c, "Draft channel not found")
		return
	}
	if channel.Status != 0 {
		// Already enabled: publishing is idempotent so a retried final save
		// does not fail after the first publish succeeded. Rebuild abilities
		// anyway: an older publish only flipped channels.status and left the
		// draft's disabled abilities behind, hiding the channel from pricing.
		if err := model.RebuildChannelAbilities(id); err != nil {
			common.ApiError(c, err)
			return
		}
		model.InitChannelCache()
		service.SetPublishIdempotencyResult(idempotencyKey, service.ChannelPublishResult{
			ChannelID: id, AlreadyPublished: true, At: time.Now().Unix(),
		})
		common.ApiSuccess(c, gin.H{"id": id, "already_published": true})
		return
	}
	other := channel.GetOtherSettings()
	if !other.Draft {
		common.ApiErrorMsg(c, "Only draft channels can be published")
		return
	}
	// Uter Route is a catalogue-backed channel: an empty selection serves no
	// model and has no billable identity. The generic gate intentionally allows
	// empty lists for other channel types, so keep this rule scoped to type 65.
	if channel.Type == constant.ChannelTypeUterRoute {
		selected := 0
		for _, name := range channel.GetModels() {
			if strings.TrimSpace(name) != "" {
				selected++
			}
		}
		if selected == 0 {
			common.ApiErrorStatus(
				c,
				http.StatusOK,
				common.NewMessage("Select at least one model before publishing an Uter Route channel"),
				gin.H{"code": "CHANNEL_DRAFT_NO_MODELS_SELECTED"},
			)
			return
		}
	}
	// A batch redirect publishes request aliases into the model list while the
	// configured sale price still lives under the upstream name. Relay bills
	// against the alias, so materialize its channel-scoped price by inheriting
	// the already-approved upstream price before the publish gate runs. This
	// never rewrites an existing row and never enables a non-billable price.
	if _, _, aliasErr := service.EnsureRedirectAliasPricing(id); aliasErr != nil {
		common.ApiError(c, aliasErr)
		return
	}
	// UterRoute owns a dedicated snapshot/version write path: group
	// authorization, second verification, identity CAS and version commit
	// already decide which rows are billable. The generic draft blockers below
	// still reject any selected model that has no configured sale price.
	rows, err := model.ListChannelModelPricing(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	// Only models this channel actually serves can be routed to it: abilities
	// are generated one-for-one from channel.Models. A draft catalogue sync
	// writes the whole upstream directory (including review-only rows for
	// models the operator never selected); those rows can never bill a request
	// on this channel, so they must not block publishing.
	if blockers := draftPublishBlockers(rows, channel.GetModels()); len(blockers) > 0 {
		common.ApiErrorStatus(
			c,
			http.StatusOK,
			common.NewMessage(
				"Set a billable sale price for {{models}} before publishing",
				map[string]any{"models": strings.Join(blockers, "; ")},
			),
			gin.H{
				"code": "CHANNEL_DRAFT_PRICING_NOT_BILLABLE",
				"data": gin.H{"models": blockers},
			},
		)
		return
	}
	other.Draft = false
	// Only a fully verified draft becomes a channel-scoped billable channel.
	// Leaving it pending would block every request; promoting it here keeps the
	// DRAFT -> ... -> ACTIVE transition atomic with status=1.
	other.PricingMode = dto.ChannelPricingModeScopedActive
	raw, err := publishSettingsPayload(channel.OtherSettings, other)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	// Draft abilities were created with enabled=false while the channel was
	// disabled. A bare channels.status update leaves them disabled: the pricing
	// page reads abilities.enabled, so the channel and all its models vanish.
	// Promote the channel and rewrite abilities from the final model/group
	// selection in one transaction.
	if err := model.ActivateChannelDraftWithAbilities(id, map[string]any{
		"settings":  string(raw),
		"test_time": time.Now().Unix(),
	}); err != nil {
		if errors.Is(err, model.ErrChannelPublishCASFailed) {
			// 另一个实例已经先发布：这是版本冲突，不是失败，也不能再写库。
			c.JSON(http.StatusConflict, gin.H{
				"success": false, "error": "channel was published concurrently",
			})
			return
		}
		service.ReportChannelPublishFailure(id, "activate_with_abilities", err)
		recordManageAudit(c, "channel.draft.publish.failed", map[string]any{"id": id, "stage": "activate_with_abilities"})
		common.ApiError(c, err)
		return
	}
	model.InitChannelCache()
	recordManageAudit(c, "channel.draft.publish", map[string]any{"id": id})
	// A published draft is now a real channel; enrol it into monitoring unless
	// it is an internal channel.
	syncUpstreamMonitorForChannels([]int{id})
	service.SetPublishIdempotencyResult(idempotencyKey, service.ChannelPublishResult{
		ChannelID: id, At: time.Now().Unix(),
	})
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"id": id}})
}

// updateChannelSettingUpstreamModelSettings is the settings-table twin of
// updateChannelUpstreamModelSettings. A settings channel's staged model list
// must never be persisted on the relay channels row.
func updateChannelSettingUpstreamModelSettings(channel *model.Channel, settings dto.ChannelOtherSettings, updateModels bool) error {
	channel.SetOtherSettings(settings)
	updates := map[string]any{"settings": channel.OtherSettings}
	if updateModels {
		updates["models"] = channel.Models
	}
	return model.UpdateChannelSettingColumns(channel.Id, updates)
}

// applyChannelSettingUpstreamModelUpdates and ApplyChannelSettingUpstreamModelUpdates
// are the Channel Settings twins of the relay model-apply path. Every write
// stays on channel_settings; the pricing gate and abilities remain
// id-scoped and safe thanks to ChannelSettingIDBase.
func applyChannelSettingUpstreamModelUpdates(
	channel *model.Channel,
	addModelsInput []string,
	ignoreModelsInput []string,
	removeModelsInput []string,
) (
	addedModels []string,
	removedModels []string,
	remainingModels []string,
	remainingRemoveModels []string,
	modelsChanged bool,
	err error,
) {
	settings := channel.GetOtherSettings()
	pendingAddModels := normalizeModelNames(settings.UpstreamModelUpdateLastDetectedModels)
	pendingRemoveModels := normalizeModelNames(settings.UpstreamModelUpdateLastRemovedModels)
	requestedAddModels := intersectModelNames(addModelsInput, pendingAddModels)
	// A channel already using isolated pricing must never start selling a newly
	// discovered model before that exact channel has a billable sale-price row.
	// Keep blocked names in the pending list so the operator can configure their
	// prices and retry; legacy GLOBAL pricing channels retain their old flow.
	addModels := requestedAddModels
	if model.ChannelScopedPricingRequired(channel.Id, settings.PricingMode) {
		addModels = subtractModelNames(requestedAddModels, unbillableChannelModels(channel.Id, requestedAddModels))
	}
	ignoreModels := intersectModelNames(ignoreModelsInput, pendingAddModels)
	removeModels := intersectModelNames(removeModelsInput, pendingRemoveModels)
	removeModels = subtractModelNames(removeModels, addModels)

	originModels := normalizeModelNames(channel.GetModels())
	nextModels := applySelectedModelChanges(originModels, addModels, removeModels)
	modelsChanged = !slices.Equal(originModels, nextModels)
	if modelsChanged {
		channel.Models = strings.Join(nextModels, ",")
	}

	settings.UpstreamModelUpdateIgnoredModels = mergeModelNames(settings.UpstreamModelUpdateIgnoredModels, ignoreModels)
	if len(addModels) > 0 {
		settings.UpstreamModelUpdateIgnoredModels = subtractModelNames(settings.UpstreamModelUpdateIgnoredModels, addModels)
	}
	remainingModels = subtractModelNames(pendingAddModels, append(addModels, ignoreModels...))
	remainingRemoveModels = subtractModelNames(pendingRemoveModels, removeModels)
	settings.UpstreamModelUpdateLastDetectedModels = remainingModels
	settings.UpstreamModelUpdateLastRemovedModels = remainingRemoveModels
	settings.UpstreamModelUpdateLastCheckTime = common.GetTimestamp()

	if err := updateChannelSettingUpstreamModelSettings(channel, settings, modelsChanged); err != nil {
		return nil, nil, nil, nil, false, err
	}

	if modelsChanged {
		// A settings channel's abilities are synthesised from channel_settings
		// at read time. Materialising them here would leave rows the relay inner
		// join can never reach, so the write is skipped on purpose.
		if !model.IsChannelSettingID(channel.Id) {
			if err := channel.UpdateAbilities(nil); err != nil {
				return addModels, removeModels, remainingModels, remainingRemoveModels, true, err
			}
		}
	}
	return addModels, removeModels, remainingModels, remainingRemoveModels, modelsChanged, nil
}
func ApplyChannelSettingUpstreamModelUpdates(c *gin.Context) {
	var req applyChannelUpstreamModelUpdatesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	if req.ID <= 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "invalid channel id",
		})
		return
	}

	channel, err := model.GetChannelSettingAsChannel(req.ID, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	beforeSettings := channel.GetOtherSettings()
	ignoredModels := intersectModelNames(req.IgnoreModels, beforeSettings.UpstreamModelUpdateLastDetectedModels)

	addedModels, removedModels, remainingModels, remainingRemoveModels, modelsChanged, err := applyChannelSettingUpstreamModelUpdates(
		channel,
		req.AddModels,
		req.IgnoreModels,
		req.RemoveModels,
	)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	if modelsChanged {
		refreshChannelRuntimeCache()
		// The applied channel models bump the channel topic, so every node
		// reloads the channel cache within seconds.
		model.BumpSyncTopic(model.SyncTopicChannels)
	}

	recordManageAudit(c, "channel.upstream_apply", map[string]any{
		"id": channel.Id,
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"id":                      channel.Id,
			"added_models":            addedModels,
			"removed_models":          removedModels,
			"ignored_models":          ignoredModels,
			"remaining_models":        remainingModels,
			"remaining_remove_models": remainingRemoveModels,
			"models":                  channel.Models,
			"settings":                channel.OtherSettings,
		},
	})
}
