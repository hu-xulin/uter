package service

import (
	"context"

	"github.com/uter-ai/uter/model"
)

// UterClaudeProviderID is the compile-time provider identity for channel 66
// (Uter-Claude). It is fixed here rather than passed as a runtime parameter so
// the channel's write path cannot be redirected to another channel's identity.
const UterClaudeProviderID = "uterclaude"

// SyncUterClaudeChannelPricing is channel 66's creation-time price writer. The
// provider identity is bound in this function, not resolved from callers.
func SyncUterClaudeChannelPricing(ctx context.Context, channel *model.Channel, group string) (int, float64, string, error) {
	written, _, ratio, groupName, err := syncUterAPIChannelPricing(ctx, channel, group, true, true, UterClaudeProviderID)
	return written, ratio, groupName, err
}

// RefreshUterClaudeChannelPricing is channel 66's recurring/manual refresh.
func RefreshUterClaudeChannelPricing(ctx context.Context, channel *model.Channel, group string) (int, []string, float64, string, error) {
	return syncUterAPIChannelPricing(ctx, channel, group, false, false, UterClaudeProviderID)
}

// ReverifyUterClaudeChannelPricing is channel 66's post-edit re-verification.
func ReverifyUterClaudeChannelPricing(ctx context.Context, channel *model.Channel, group string) (int, error) {
	written, _, _, _, err := syncUterAPIChannelPricing(ctx, channel, group, true, false, UterClaudeProviderID)
	return written, err
}
