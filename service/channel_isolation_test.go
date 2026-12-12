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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// Channel isolation contract (2026-12-07):
//   Uter-Router (65) / Uter.api (64) / Uter-Claude (66) / Uter-GPT (67) are four
//   independent channels. Editing one channel's code or settings must never
//   change another channel's provider identity, credential group, cost rate,
//   catalog-engine dispatch, profit-guard classification or model-list default.
//
// These tests are the guard: if a future refactor collapses the per-channel
// cases into a shared "family || route" predicate or lets one channel's host
// fall through into another's identity, at least one assertion below fails.

func TestChannelIsolationProviderIdentityIsOneToOne(t *testing.T) {
	cases := []struct {
		name        string
		channelType int
		want        string
	}{
		{"Uter-Router", constant.ChannelTypeUterRoute, "uterroute"},
		{"Uter-api", constant.ChannelTypeUterAPI, "uterapi"},
		{"Uter-Claude", constant.ChannelTypeUterClaude, "uterclaude"},
		{"Uter-GPT", constant.ChannelTypeUterGPT, "utergpt"},
	}
	seen := make(map[string]string)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch := &model.Channel{Type: tc.channelType}
			require.Equal(t, tc.want, catalogProviderIDForChannel(ch))
			require.Equal(t, tc.want, UpstreamCatalogProviderForChannel(tc.channelType, ""))
			require.Equal(t, tc.want, aliasPricingProviderForChannel(ch))
			require.Equal(t, tc.want, ChannelPricingIdentityForRequest(tc.channelType, "", "", "m").Provider)
			// Provider identities must be pairwise unique: no two channels may
			// share the key their price rows are persisted under.
			require.Empty(t, seen[tc.want], "provider %q already used by %s", tc.want, seen[tc.want])
			seen[tc.want] = tc.name
		})
	}
}

// Channel 68 (Uter-Bailian) is a fully independent channel: its provider
// identity is owned solely by 68 and shares nothing with legacy Ali channel 17
// (which resolves to newapi-compatible) or the Uter-API family. This guard
// prevents the removed "alibaba-bailian" label from being reintroduced.
func TestChannelIsolationUterBailianIdentityIsIndependent(t *testing.T) {
	const oldBailianLabel = "alibaba-bailian"
	require.NotEqual(t, oldBailianLabel, UterBailianProviderID,
		"channel 68 must not reuse the retired Bailian label")

	for _, baseURL := range []string{
		"", "https://dashscope.aliyuncs.com", "https://ws.cn-beijing.maas.aliyuncs.com",
	} {
		require.Equal(t, UterBailianProviderID,
			UpstreamProviderForChannel(constant.ChannelTypeUterBailian, baseURL).ID)
		require.Equal(t, UterBailianProviderID,
			UpstreamCatalogProviderForChannel(constant.ChannelTypeUterBailian, baseURL))
		require.Equal(t, UterBailianProviderID,
			ChannelPricingIdentityForRequest(constant.ChannelTypeUterBailian, baseURL, "", "m").Provider)
	}
	// Dedicated type wins over the host: 17 pointed at DashScope stays generic
	// and never borrows 68's identity.
	require.Equal(t, "newapi-compatible",
		UpstreamProviderForChannel(constant.ChannelTypeAli, "https://dashscope.aliyuncs.com").ID)
	require.NotEqual(t, UterBailianProviderID,
		UpstreamProviderForChannel(constant.ChannelTypeAli, "https://dashscope.aliyuncs.com").ID)
}

func TestChannelIsolationDedicatedTypeBeatsLookalikeHost(t *testing.T) {
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	previousAPI := common.OptionMap[UterAPIUpstreamURLOption]
	previousRoute := common.OptionMap[UterRouteUpstreamURLOption]
	t.Cleanup(func() {
		common.OptionMap[UterAPIUpstreamURLOption] = previousAPI
		common.OptionMap[UterRouteUpstreamURLOption] = previousRoute
	})
	common.OptionMap[UterAPIUpstreamURLOption] = "https://api.uterapi.test"
	common.OptionMap[UterRouteUpstreamURLOption] = "https://api.dreamrouter.test"

	// A Uter-Router channel pointed at the Uter.api host must NOT be pulled into
	// the Uter.api contract (credential-slot fallback / auto-verification).
	route := &model.Channel{Type: constant.ChannelTypeUterRoute, BaseURL: ptrStr("https://api.uterapi.test")}
	assert.False(t, isUterAPIPricingChannel(route), "Uter-Router must never use the Uter.api contract")
	assert.Equal(t, "uterroute", catalogProviderIDForChannel(route))

	// Uter-Claude / Uter-GPT pointed at the Dreamrouter host must keep their own
	// provider identity, never inherit Uter-Router's from the host fallback.
	claude := &model.Channel{Type: constant.ChannelTypeUterClaude, BaseURL: ptrStr("https://api.dreamrouter.test")}
	gpt := &model.Channel{Type: constant.ChannelTypeUterGPT, BaseURL: ptrStr("https://api.dreamrouter.test")}
	assert.Equal(t, "uterclaude", catalogProviderIDForChannel(claude))
	assert.Equal(t, "utergpt", catalogProviderIDForChannel(gpt))
	assert.True(t, isUterAPIPricingChannel(claude), "Uter-Claude still uses the Uter.api contract")
	assert.True(t, isUterAPIPricingChannel(gpt), "Uter-GPT still uses the Uter.api contract")
}

func TestChannelIsolationCatalogEngineDispatchIsIndependent(t *testing.T) {
	cases := []struct {
		name        string
		channelType int
		wantEngine  bool
		wantAPI     bool
	}{
		{"Uter-Router", constant.ChannelTypeUterRoute, false, false},
		{"Uter-api", constant.ChannelTypeUterAPI, true, true},
		{"Uter-Claude", constant.ChannelTypeUterClaude, true, true},
		{"Uter-GPT", constant.ChannelTypeUterGPT, true, true},
		{"third-party", constant.ChannelTypeOpenAI, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch := &model.Channel{Type: tc.channelType}
			require.Equal(t, tc.wantEngine, usesUterCatalogPricingEngine(ch))
			require.Equal(t, tc.wantAPI, isUterAPIPricingChannel(ch))
		})
	}
}

func TestChannelIsolationProfitGuardCreditTypeIsIndependent(t *testing.T) {
	// Each managed channel owns its case; a third-party channel is never credit.
	assert.True(t, isUterOwnedCreditChannelType(constant.ChannelTypeUterRoute))
	assert.True(t, isUterOwnedCreditChannelType(constant.ChannelTypeUterAPI))
	assert.True(t, isUterOwnedCreditChannelType(constant.ChannelTypeUterClaude))
	assert.True(t, isUterOwnedCreditChannelType(constant.ChannelTypeUterGPT))
	assert.False(t, isUterOwnedCreditChannelType(constant.ChannelTypeOpenAI))
	assert.False(t, isUterOwnedCreditChannelType(constant.ChannelTypeAli))
}

func TestChannelIsolationModelListModeDefaultIsIndependent(t *testing.T) {
	// Uter-Router changing its default must not alter the other three channels.
	for _, channelType := range []int{
		constant.ChannelTypeUterRoute,
		constant.ChannelTypeUterAPI,
		constant.ChannelTypeUterClaude,
		constant.ChannelTypeUterGPT,
	} {
		assert.Equal(t, ChannelModelListModeUpstream, DefaultModelListModeForChannelType(channelType), "type %d", channelType)
	}
	assert.Equal(t, ChannelModelListModeManual, DefaultModelListModeForChannelType(constant.ChannelTypeOpenAI))
	assert.Equal(t, ChannelModelListModeManual, DefaultModelListModeForChannelType(constant.ChannelTypeAli))
}

func TestChannelIsolationCredentialGroupsAreDistinct(t *testing.T) {
	// Write a unique API key sentinel into each provider group, then assert that
	// each channel's resolver reads its own key. A shared group would make two
	// resolvers return the same sentinel and this test fails.
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	sentinels := map[string]string{
		ChannelProviderFeaturedAPIKeyOption:     "key-featured",
		ChannelProviderSubscriptionAPIKeyOption: "key-subscription",
		ChannelProviderUterClaudeAPIKeyOption:   "key-claude",
		ChannelProviderUterGPTAPIKeyOption:      "key-gpt",
	}
	for key, sentinel := range sentinels {
		previous, existed := common.OptionMap[key]
		t.Cleanup(func() {
			if existed {
				common.OptionMap[key] = previous
			} else {
				delete(common.OptionMap, key)
			}
		})
		common.OptionMap[key] = sentinel
	}

	resolvers := []struct {
		name        string
		channelType int
		want        string
	}{
		{"Uter-Router", constant.ChannelTypeUterRoute, "key-featured"},
		{"Uter-api", constant.ChannelTypeUterAPI, "key-subscription"},
		{"Uter-Claude", constant.ChannelTypeUterClaude, "key-claude"},
		{"Uter-GPT", constant.ChannelTypeUterGPT, "key-gpt"},
	}
	seen := make(map[string]string)
	for _, tc := range resolvers {
		var creds ChannelProviderCredentials
		switch tc.channelType {
		case constant.ChannelTypeUterRoute:
			creds = FeaturedChannelProviderCredentials()
		case constant.ChannelTypeUterAPI:
			creds = UterAPIChannelProviderCredentials()
		case constant.ChannelTypeUterClaude:
			creds = UterClaudeChannelProviderCredentials()
		case constant.ChannelTypeUterGPT:
			creds = UterGPTChannelProviderCredentials()
		}
		require.Equal(t, tc.want, creds.APIKey, "%s must read its own credential group", tc.name)
		require.Empty(t, seen[tc.want], "%s shares credential group with %s", tc.name, seen[tc.want])
		seen[tc.want] = tc.name
	}
}

func ptrStr(s string) *string { return &s }
