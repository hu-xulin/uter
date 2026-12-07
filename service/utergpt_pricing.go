package service

import (
	"context"

	"github.com/uter-ai/uter/model"
)

// UterGPTProviderID is the compile-time provider identity for channel 67
// (Uter-GPT). It is fixed here rather than passed as a runtime parameter so
// the channel's write path cannot be redirected to another channel's identity.
const UterGPTProviderID = "utergpt"

// SyncUterGPTChannelPricing is channel 67's creation-time price writer. The
// provider identity is bound in this function, not resolved from callers.
func SyncUterGPTChannelPricing(ctx context.Context, channel *model.Channel, group string) (int, float64, string, error) {
	written, _, ratio, groupName, err := syncUterAPIChannelPricing(ctx, channel, group, true, true, UterGPTProviderID)
	return written, ratio, groupName, err
}

// RefreshUterGPTChannelPricing is channel 67's recurring/manual refresh.
func RefreshUterGPTChannelPricing(ctx context.Context, channel *model.Channel, group string) (int, []string, float64, string, error) {
	return syncUterAPIChannelPricing(ctx, channel, group, false, false, UterGPTProviderID)
}

// ReverifyUterGPTChannelPricing is channel 67's post-edit re-verification.
func ReverifyUterGPTChannelPricing(ctx context.Context, channel *model.Channel, group string) (int, error) {
	written, _, _, _, err := syncUterAPIChannelPricing(ctx, channel, group, true, false, UterGPTProviderID)
	return written, err
}
