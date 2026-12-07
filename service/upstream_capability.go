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
	"strings"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// UpstreamProviderForChannel resolves a channel to a provider capability
// descriptor. Unknown channels still receive an explicit capability matrix
// instead of a blanket "supported" flag.
func UpstreamProviderForChannel(channelType int, baseURL string) UpstreamProvider {
	id := ""
	switch {
	// Uter-owned relay channels are Uter's own upstream contract even when a
	// dedicated channel points at a UterRoute-compatible relay. Their price
	// dimensions are fully supported by Uter's own pricing engine; this is
	// transport/capability classification only, not catalogue ownership.
	case constant.IsUterRelayProtocolChannelType(channelType):
		return uterProviderDescriptor()
	case IsUterRouteHost(baseURL):
		id = "uterroute"
	case constant.IsBailianCustomWizardChannelType(channelType):
		// Only the Uter-Bailian brand (68) uses the dedicated Bailian provider,
		// under its own isolated identity. Legacy Ali (17) was reverted to
		// upstream new-api semantics and no longer consumes Bailian data.
		id = UterBailianProviderID
	default:
		id = manualUpstreamProviderForHost(baseURL)
	}
	if id != "" {
		for _, provider := range UpstreamProviders() {
			if provider.ID == id {
				return provider
			}
		}
	}
	return UpstreamProvider{
		ID:       "newapi-compatible",
		Name:     "New API compatible",
		AuthType: "api_key",
		Capabilities: UpstreamProviderCapabilities{
			ModelDiscovery:      capability(CapabilitySupported, "GET /v1/models"),
			ModelMetadata:       capability(CapabilityPartial, "model IDs; metadata comes from the shared catalog"),
			OfficialPricing:     capability(CapabilityPartial, "only if /api/pricing exposes official_price or official_ratio"),
			ChannelPricing:      capability(CapabilityPartial, "only if /api/pricing exposes ratios or model_price"),
			DiscountInformation: capability(CapabilityPartial, "group ratios when published"),
			RegionPricing:       capability(CapabilityUnsupported, "no region dimension"),
			TieredPricing:       capability(CapabilityPartial, "billing_expr is preserved; unparsable tiers need review"),
			MediaPricing:        capability(CapabilityPartial, "per-call prices when published"),
			ScheduledSync:       capability(CapabilityNeedsConfiguration, "configure the channel sync schedule"),
			TokenPricing:        capability(CapabilityPartial, "ratios or absolute prices when published"),
			ImagePricing:        capability(CapabilityPartial, "per-call prices when published"),
			VideoPricing:        capability(CapabilityPartial, "only when the pricing document publishes it"),
			AudioPricing:        capability(CapabilityPartial, "only when the pricing document publishes it"),
			PerCallPricing:      capability(CapabilityPartial, "model_price"),
			PerSecondPricing:    capability(CapabilityPartial, "only through billing_expr"),
			PerMinutePricing:    capability(CapabilityUnsupported, "no per-minute unit"),
			DeploymentPricing:   capability(CapabilityUnsupported, "no deployment dimension"),
		},
	}
}

// uterProviderDescriptor describes Uter's own upstream. Unlike third-party
// gateways, every supported billing dimension has a native Uter price column,
// so the capability matrix must not fall back to the conservative generic
// relay "partial" wording.
func uterProviderDescriptor() UpstreamProvider {
	return UpstreamProvider{
		ID: "uter", Name: "Uter.ai", AuthType: "api_key",
		PricingURL: "/api/pricing", ModelsURL: "/v1/models",
		SourceDocumentation: "/api/pricing",
		SyncFrequency:       "scheduler 1m; channel cadence model 6h / official 24h / channel 1h",
		Capabilities: UpstreamProviderCapabilities{
			ModelDiscovery:      capability(CapabilitySupported, "GET /v1/models"),
			ModelMetadata:       capability(CapabilitySupported, "model catalog and capabilities"),
			OfficialPricing:     capability(CapabilitySupported, "Uter /api/pricing official prices"),
			ChannelPricing:      capability(CapabilitySupported, "per-channel quote or manual price"),
			DiscountInformation: capability(CapabilitySupported, "group and model discounts"),
			RegionPricing:       capability(CapabilitySupported, "regional channel endpoints"),
			TieredPricing:       capability(CapabilitySupported, "tiered price ranges are preserved"),
			MediaPricing:        capability(CapabilitySupported, "token, call, second and minute media prices"),
			ScheduledSync:       capability(CapabilitySupported, "background catalog sync"),
			TokenPricing:        capability(CapabilitySupported, "per-1M token input, output and cache prices"),
			ImagePricing:        capability(CapabilitySupported, "per-image or per-call image prices"),
			VideoPricing:        capability(CapabilitySupported, "per-second or per-call video prices"),
			AudioPricing:        capability(CapabilitySupported, "token, per-call or duration audio prices"),
			PerCallPricing:      capability(CapabilitySupported, "fixed price per request"),
			PerSecondPricing:    capability(CapabilitySupported, "duration-based task billing"),
			PerMinutePricing:    capability(CapabilitySupported, "stored per minute and normalized to seconds"),
			DeploymentPricing:   capability(CapabilitySupported, "deployment price estimation via /api/deployments/price-estimation"),
		},
	}
}

// UpstreamCatalogProviderForChannel resolves the registered catalog adapter ID
// for a channel. It is deliberately distinct from UpstreamProviderForChannel:
// dedicated Uter-API / Uter Route channels share the Uter relay transport and
// therefore advertise the "uter" capability descriptor, but their price
// catalogs are fetched and persisted under the adapter-specific "uterapi" /
// "uterroute" keys. Audit and completeness checks must use the adapter key or
// FetchUpstreamModelNames fails with "unknown upstream provider" even though
// the upstream catalog is reachable.
func UpstreamCatalogProviderForChannel(channelType int, baseURL string) string {
	switch {
	case channelType == constant.ChannelTypeUterRoute:
		return "uterroute"
	case channelType == constant.ChannelTypeUterClaude:
		return "uterclaude"
	case channelType == constant.ChannelTypeUterGPT:
		return "utergpt"
	case channelType == constant.ChannelTypeUterAPI:
		return "uterapi"
	case IsUterRouteHost(baseURL):
		// Legacy Uter channels may carry a Uter Route base URL; their price
		// source is the Uter Route snapshot even when the capability matrix
		// intentionally stays "uter".
		return "uterroute"
	}
	return UpstreamProviderForChannel(channelType, baseURL).ID
}

// ChannelPricingIdentityForRequest builds the full identity a request is billed
// under. The provider comes from the channel capability (host-aware), and the
// region from the Bailian workspace endpoint; the caller passes the deployment
// selected by routing (or an explicit empty value when the channel has none).
func ChannelPricingIdentityForRequest(channelType int, baseURL, deploymentID, modelName string) model.ChannelPricingIdentity {
	provider := UpstreamProviderForChannel(channelType, baseURL).ID
	// UterRoute (type 65) uses the Uter relay transport, so the capability
	// matrix above intentionally reports the "uter" descriptor. Its channel pricing
	// rows, however, are persisted by the isolated UterRoute sync under the
	// "uterroute" provider key. Bill the request under the same key as the
	// stored rows so selectChannelPricingRow can resolve an exact identity
	// even when the channel has more than one pricing row.
	if channelType == constant.ChannelTypeUterRoute {
		provider = "uterroute"
	}
	// Uter-API (type 64) is a dedicated custom channel whose price rows are
	// persisted under the "uterapi" catalog key. The capability matrix reports
	// the shared "uter" relay descriptor; billing must use the catalog key so
	// requests never borrow a generic Uter channel's price.
	if channelType == constant.ChannelTypeUterAPI {
		provider = "uterapi"
	}
	if channelType == constant.ChannelTypeUterClaude {
		provider = "uterclaude"
	}
	if channelType == constant.ChannelTypeUterGPT {
		provider = "utergpt"
	}
	region := ""
	if provider == UterBailianProviderID {
		// Channel 68 owns this identity exclusively; no legacy alias is
		// shared with channel 17. Only a recognised workspace/intl/generic
		// Beijing host yields a
		// region; an unknown DashScope host must not default to Beijing and
		// silently select that region's price.
		if _, parsed, ok := ParseBailianWorkspace(baseURL); ok {
			region = string(parsed)
		}
	}
	return model.ChannelPricingIdentity{
		ChannelId:    0,
		Provider:     provider,
		Region:       region,
		DeploymentId: strings.TrimSpace(deploymentID),
		ModelName:    strings.TrimSpace(modelName),
	}
}
