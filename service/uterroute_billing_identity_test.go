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

// A generic Uter relay channel keeps the "uter" identity. Uter-API (type 64)
// is a dedicated custom channel whose price rows are stored under "uterapi"
// by UpstreamCatalogProviderForChannel, so billing must use that same key.
func TestUterBillingIdentityKeepsUterProvider(t *testing.T) {
	identity := ChannelPricingIdentityForRequest(constant.ChannelTypeUter, "https://api.example.com", "", "gpt-5")
	require.Equal(t, "uter", identity.Provider)
	uterAPI := ChannelPricingIdentityForRequest(constant.ChannelTypeUterAPI, "https://api.example.com", "", "gpt-5")
	require.Equal(t, "uterapi", uterAPI.Provider)
}

// 第 7.3 节：请求身份必须与实际渠道配置一致，不能通过模型名或中继类型
// 猜测 Provider，也不能把自定义渠道归入 New API Compatible。
func TestChannelPricingIdentityForRequestKeepsProviderIsolation(t *testing.T) {
	cases := []struct {
		name        string
		channelType int
		baseURL     string
		want        string
	}{
		{"UterRoute", constant.ChannelTypeUterRoute, "https://example.invalid", "uterroute"},
		{"UterAPI", constant.ChannelTypeUterAPI, "https://example.invalid", "uterapi"},
		{"Bailian", constant.ChannelTypeUterBailian, "https://dashscope.aliyuncs.com", UterBailianProviderID},
		{"LegacyAli17NewAPI", constant.ChannelTypeAli, "https://dashscope.aliyuncs.com", "newapi-compatible"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ChannelPricingIdentityForRequest(tc.channelType, tc.baseURL, "", "test-model")
			require.Equal(t, tc.want, got.Provider)
			require.Equal(t, "test-model", got.ModelName)
		})
	}

	// 未识别的 DashScope host 必须保持空 Region 并阻断，不得默认北京。
	unknownRegion := ChannelPricingIdentityForRequest(
		constant.ChannelTypeUterBailian, "https://dashscope.unknown.invalid", "", "test-model")
	require.Equal(t, UterBailianProviderID, unknownRegion.Provider)
	require.Empty(t, unknownRegion.Region)

	// Deployment 只来自实际路由选中的部署，不能由模型名推断。
	withDeployment := ChannelPricingIdentityForRequest(
		constant.ChannelTypeUterAPI, "https://example.invalid", " deploy-42 ", "test-model")
	require.Equal(t, "deploy-42", withDeployment.DeploymentId)
}
