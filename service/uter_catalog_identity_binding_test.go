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
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// TestUterCatalogProviderIdentitiesArePairwiseIndependent locks the layered
// identity binding for channels 64/66/67: each dedicated type resolves to its
// own compile-time provider constant, and no two channels share a key.
func TestUterCatalogProviderIdentitiesArePairwiseIndependent(t *testing.T) {
	cases := []struct {
		channelType int
		want        string
	}{
		{constant.ChannelTypeUterAPI, "uterapi"},
		{constant.ChannelTypeUterClaude, UterClaudeProviderID},
		{constant.ChannelTypeUterGPT, UterGPTProviderID},
		{constant.ChannelTypeUterRoute, "uterroute"},
	}
	seen := make(map[string]int)
	for _, tc := range cases {
		ch := &model.Channel{Type: tc.channelType}
		require.Equal(t, tc.want, catalogProviderIDForChannel(ch))
		require.Equal(t, tc.want, ChannelPricingIdentityForRequest(tc.channelType, "", "", "m").Provider)
		require.NotContains(t, seen, tc.want, "provider %q is shared by two dedicated channels", tc.want)
		seen[tc.want] = tc.channelType
	}
}

// TestDedicatedWriterEntriesBindProviderAtCompileTime guards the core of the
// "compile-time binding" decision: channels 64/66/67 expose writer entries
// whose signatures carry NO provider-id parameter, so a caller cannot redirect
// the rows another channel writes. It also asserts those entries forward
// exactly the channel's fixed identity into the shared kernel.
func TestDedicatedWriterEntriesBindProviderAtCompileTime(t *testing.T) {
	assert.Equal(t, "uterapi", UterAPIProviderID)
	assert.Equal(t, "uterclaude", UterClaudeProviderID)
	assert.Equal(t, "utergpt", UterGPTProviderID)

	for _, tc := range []struct {
		file    string
		entries []string
	}{
		{"uterapi_catalog.go", []string{
			"func SyncUterAPIChannelPricing(ctx context.Context, channel *model.Channel, group string)",
			"func RefreshUterAPIChannelPricing(ctx context.Context, channel *model.Channel, group string)",
			"func ReverifyUterAPIChannelPricing(ctx context.Context, channel *model.Channel, group string)",
			"UterAPIProviderID)",
		}},
		{"uterclaude_pricing.go", []string{
			"func SyncUterClaudeChannelPricing(ctx context.Context, channel *model.Channel, group string)",
			"func RefreshUterClaudeChannelPricing(ctx context.Context, channel *model.Channel, group string)",
			"func ReverifyUterClaudeChannelPricing(ctx context.Context, channel *model.Channel, group string)",
			"UterClaudeProviderID)",
		}},
		{"utergpt_pricing.go", []string{
			"func SyncUterGPTChannelPricing(ctx context.Context, channel *model.Channel, group string)",
			"func RefreshUterGPTChannelPricing(ctx context.Context, channel *model.Channel, group string)",
			"func ReverifyUterGPTChannelPricing(ctx context.Context, channel *model.Channel, group string)",
			"UterGPTProviderID)",
		}},
	} {
		raw, err := os.ReadFile(tc.file)
		require.NoError(t, err)
		source := string(raw)
		for _, marker := range tc.entries {
			require.Contains(t, source, marker, "%s must keep compile-time-bound entry %q", tc.file, marker)
		}
		require.NotContains(t, source, "providerID ...string",
			"%s must not expose a runtime provider-id parameter", tc.file)
	}
}
