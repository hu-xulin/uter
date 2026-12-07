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
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
)

// A supplier change and a credential rotation are deliberately different
// events. The review reason is persisted on the price row so an operator can
// see why automatic billing was suspended.
const (
	uterRouteIdentityChangeReason   = "UPTER_ROUTE_UPSTREAM_IDENTITY_CHANGED"
	uterRouteCredentialReviewReason = "UPTER_ROUTE_CREDENTIAL_REAUTHORIZED"
)

// setUterRouteEditPricingMode keeps the edit verification state observable on
// the channel row. Without this, an async failure only marked price rows and
// left the channel ACTIVE while disabled, so a waiting editor could not tell
// failure from a successful save.
func setUterRouteEditPricingMode(channelID int, mode string) {
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		return
	}
	settings := channel.GetOtherSettings()
	settings.PricingMode = mode
	raw, err := common.Marshal(settings)
	if err != nil {
		return
	}
	if err := model.DB.Model(&model.Channel{}).Where("id = ?", channelID).
		Update("settings", string(raw)).Error; err != nil {
		common.SysError(common.LogText("Uter Route edit pricing mode persist failed: channel_id=%d, error=%v", channelID, err))
	}
}

type uterRouteEditImpact int

const (
	uterRouteEditNone uterRouteEditImpact = iota
	uterRouteEditCredentialOnly
	uterRouteEditIdentityChanged
)

// classifyUterRouteEdit separates an upstream supplier change from a key
// rotation on the same supplier. A request that moves the channel away from
// the configured official endpoint changes the supplier identity even when
// the model names stay identical: names are request aliases and carry no
// cross-provider price authority.
func classifyUterRouteEdit(updated *PatchChannel, origin *model.Channel, requestData map[string]any) uterRouteEditImpact {
	if updated == nil || origin == nil {
		return uterRouteEditNone
	}
	if _, provided := requestData["base_url"]; provided &&
		!equalStringPtr(updated.BaseURL, origin.BaseURL) {
		return uterRouteEditIdentityChanged
	}
	if !service.IsUterRouteEndpoint(origin.GetBaseURL()) {
		return uterRouteEditIdentityChanged
	}
	if _, provided := requestData["key"]; provided &&
		channelKeyCredentialChanged(updated.Key, origin.Key) {
		return uterRouteEditCredentialOnly
	}
	return uterRouteEditNone
}

// applyUterRouteEditPriceGuard parks every price row of the channel and stops
// automatic billing. Manual prices are kept for audit but made non-billable;
// auto-derived values are cleared so a stale snapshot cannot revive them.
func applyUterRouteEditPriceGuard(channelID int, reason string) error {
	if channelID <= 0 {
		return errors.New("Uter Route pricing guard requires a channel")
	}
	if model.DB == nil {
		return errors.New("Uter Route pricing guard database is unavailable")
	}

	var failures []error
	// These are independent containment controls. A failure to disable the
	// channel row must not short-circuit the ability disable attempt, and a
	// pricing-row read failure must never prevent either routing control.
	if err := model.DB.Model(&model.Channel{}).Where("id = ?", channelID).
		Update("status", common.ChannelStatusUnknown).Error; err != nil {
		failures = append(failures, fmt.Errorf("disable Uter Route channel: %w", err))
	}
	if err := model.UpdateAbilityStatus(channelID, false); err != nil {
		failures = append(failures, fmt.Errorf("disable Uter Route abilities: %w", err))
	}
	model.InitChannelCache()

	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		failures = append(failures, fmt.Errorf("list Uter Route channel pricing: %w", err))
	} else {
		names := make([]string, 0, len(rows))
		for _, row := range rows {
			if name := strings.TrimSpace(row.ModelName); name != "" {
				names = append(names, name)
			}
		}
		if len(names) > 0 {
			if _, markErr := model.MarkChannelPricingNeedsReviewForModels(channelID, names, reason); markErr != nil {
				failures = append(failures, fmt.Errorf("mark Uter Route prices for review: %w", markErr))
			}
		}
	}
	return errors.Join(failures...)
}

// syncUterRoutePricingAfterEdit re-identifies the upstream after an address
// change and only restores automatic billing when a fresh catalogue confirms
// the endpoint, the discount group, model authorization and every billable
// price. Any failure leaves the channel parked and its prices in review.
func syncUterRoutePricingAfterEdit(parent context.Context, channelID, restoreStatus int, reason string) {
	_ = parent // the request context is cancelled when the handler returns
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fail := func(format string, args ...any) {
		common.SysError(common.LogText(format, args...))
		setUterRouteEditPricingMode(channelID, dto.ChannelPricingModeScopedPending)
		models := []string{}
		if channel, err := model.GetChannelById(channelID, true); err == nil && channel != nil {
			models = channel.GetModels()
		}
		if len(models) > 0 {
			if _, err := model.MarkChannelPricingNeedsReviewForModels(channelID, models, reason); err != nil {
				common.SysError(common.LogText(
					"Uter Route edit review marking failed: channel_id=%d, error=%v", channelID, err))
			}
		}
	}
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		return
	}
	// A channel that no longer points at the configured official endpoint has
	// no trusted catalogue to re-identify against. Fail closed.
	if !service.IsUterRouteEndpoint(channel.GetBaseURL()) {
		fail("Uter Route edit re-verification refused: unrecognized upstream endpoint, channel_id=%d", channelID)
		return
	}
	// A fresh catalogue re-verification must use the same isolated
	// snapshot/version writer as scheduled and manual Uter Route price updates.
	if _, err := service.RunUterRouteUpstreamSyncForChannel(ctx, channelID); err != nil {
		fail("Uter Route edit re-verification sync failed: channel_id=%d, error=%v", channelID, err)
		return
	}
	if _, unresolved, aliasErr := service.EnsureRedirectAliasPricing(channelID); aliasErr != nil || len(unresolved) > 0 {
		fail("Uter Route edit alias pricing unresolved: channel_id=%d, aliases=%v, error=%v", channelID, unresolved, aliasErr)
		return
	}
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		fail("Uter Route edit price listing failed: channel_id=%d, error=%v", channelID, err)
		return
	}
	priced := make(map[string]bool, len(rows))
	for _, row := range rows {
		if row.PricingStatus == model.ChannelPricingStatusConfigured &&
			strings.TrimSpace(row.InternalPricing) != "" {
			priced[strings.TrimSpace(row.ModelName)] = true
		}
	}
	for _, name := range channel.GetModels() {
		name = strings.TrimSpace(name)
		if name == "" || priced[name] {
			continue
		}
		fail("Uter Route edit re-verification incomplete: channel_id=%d, model=%s", channelID, name)
		return
	}
	if _, err := model.ClearChannelPricingReviewForReason(
		channelID, channel.GetModels(), reason); err != nil {
		fail("Uter Route edit review clearance failed: channel_id=%d, error=%v", channelID, err)
		return
	}
	setUterRouteEditPricingMode(channelID, dto.ChannelPricingModeScopedActive)
	if restoreStatus > 0 {
		if err := model.DB.Model(&model.Channel{}).Where("id = ?", channelID).
			Update("status", restoreStatus).Error; err != nil {
			fail("Uter Route edit billing restore failed: channel_id=%d, error=%v", channelID, err)
			return
		}
		if err := model.UpdateAbilityStatus(channelID, true); err != nil {
			fail("Uter Route edit ability restore failed: channel_id=%d, error=%v", channelID, err)
			return
		}
	}
	model.InitChannelCache()
}
