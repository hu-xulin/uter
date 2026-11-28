package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/constant"
)

// The isolated UterRoute sync persists channel pricing rows with the provider
// key "uterroute" (see UterRouteChannelPricingRecordsWithMapping). A type-65
// channel must therefore bill under the same provider, otherwise the exact
// identity match in selectChannelPricingRow fails whenever the channel has more
// than one pricing row and only the ambiguous/single-row fallbacks remain.
func TestUterRouteBillingIdentityUsesUterrouteProvider(t *testing.T) {
	identity := ChannelPricingIdentityForRequest(constant.ChannelTypeUterRoute, "https://api.uterroute.example", "", "gpt-5")
	require.Equal(t, "uterroute", identity.Provider)
	require.Equal(t, "gpt-5", identity.ModelName)
}

// Non-UterRoute New API compatible channels keep the "uter" identity. This
// guards against broadening the normalization to every New API relay type.
func TestUterBillingIdentityKeepsUterProvider(t *testing.T) {
	for _, channelType := range []int{constant.ChannelTypeUter, constant.ChannelTypeUterAPI} {
		identity := ChannelPricingIdentityForRequest(channelType, "https://api.example.com", "", "gpt-5")
		require.Equal(t, "uter", identity.Provider, "channel type %d", channelType)
	}
}
