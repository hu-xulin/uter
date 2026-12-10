package service

import (
	"context"
	"fmt"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// ChannelPricingUpdateNowResult is the bounded outcome of one manual automatic
// update. It intentionally reports only counters and provider identity; no
// quote, key or credential is returned to the dashboard.
type ChannelPricingUpdateNowResult struct {
	ChannelID int      `json:"channel_id"`
	Provider  string   `json:"provider"`
	Written   int      `json:"written"`
	Repriced  int      `json:"repriced"`
	Reviews   int      `json:"reviews"`
	Changes   int      `json:"changes"`
	Errors    []string `json:"errors,omitempty"`
}

// RunChannelPricingUpdateNow performs exactly one provider-appropriate
// automatic update for the requested channel. It follows the same
// channel-scoped sync path as the scheduled task, so the operator's saved
// panel rule remains the only automatic sale-price writer and the explicitly
// selected model list remains the hard boundary.
func RunChannelPricingUpdateNow(ctx context.Context, channelID int) (*ChannelPricingUpdateNowResult, error) {
	if channelID <= 0 {
		return nil, fmt.Errorf("channel id is required")
	}
	channel, err := model.GetChannelByIDForPricing(channelID, true)
	if err != nil || channel == nil {
		return nil, fmt.Errorf("channel not found")
	}
	result := &ChannelPricingUpdateNowResult{ChannelID: channelID}

	switch {
	case IsBailianChannelContext(channel.Type, channel.GetBaseURL()):
		result.Provider = UterBailianProviderID
		status, syncErr := RunBailianUpstreamSyncForChannel(ctx, channelID)
		if status != nil {
			result.Written = status.Written
			result.Repriced = status.Repriced
			result.Reviews = status.Reviews
			result.Changes = status.Changes
			result.Errors = append(result.Errors, status.Errors...)
		}
		if syncErr != nil {
			return result, syncErr
		}
		if len(result.Errors) > 0 {
			return result, fmt.Errorf("bailian update completed with %d error(s)", len(result.Errors))
		}
		return result, nil

	// UterRoute (65) uses its own isolated snapshot/version sync path. It must
	// never enter the shared Uter catalog engine, so it is dispatched here,
	// before the shared-engine case, with its dedicated provider identity.
	case channel.Type == constant.ChannelTypeUterRoute:
		result.Provider = "uterroute"
		status, syncErr := RunUterRouteUpstreamSyncForChannel(ctx, channelID)
		if status != nil {
			result.Written = status.Written
			result.Repriced = status.Repriced
			result.Reviews = status.Reviews
			result.Changes = status.Changes
			result.Errors = append(result.Errors, status.Errors...)
		}
		if syncErr != nil {
			return result, syncErr
		}
		if len(result.Errors) > 0 {
			return result, fmt.Errorf("uterroute update completed with %d error(s)", len(result.Errors))
		}
		return result, nil

	// Legacy channels pointing at the configured Uter endpoints use the shared
	// Uter catalog engine. Provider identity is resolved from the channel so
	// each keeps its own recharge cost rate and billing-time identity.
	case usesUterCatalogPricingEngine(channel):
		result.Provider = catalogProviderIDForChannel(channel)
		applied, syncErr := RunUterAPIUpstreamSyncForChannelWithResult(ctx, channelID)
		result.Repriced = applied
		if syncErr != nil {
			return result, syncErr
		}
		return result, nil

	default:
		result.Provider = "newapi-compatible"
		if syncErr := RunGenericUpstreamSyncForChannel(ctx, channelID); syncErr != nil {
			return result, syncErr
		}
		return result, nil
	}
}
