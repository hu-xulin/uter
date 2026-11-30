package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

// TestBailianAllSixRegionsRoundTrip verifies construction and parsing for all
// six official regions, including the US workspace host and legacy hosts.
func TestBailianAllSixRegionsRoundTrip(t *testing.T) {
	const ws = "ws-roundtrip"
	for _, tc := range []struct {
		region        BailianRegion
		workspaceHost string
		currency      string
	}{
		{BailianRegionBeijing, "cn-beijing.maas.aliyuncs.com", "CNY"},
		{BailianRegionSingapore, "ap-southeast-1.maas.aliyuncs.com", "USD"},
		{BailianRegionHongKong, "cn-hongkong.maas.aliyuncs.com", "CNY"},
		{BailianRegionGermany, "eu-central-1.maas.aliyuncs.com", "USD"},
		{BailianRegionJapan, "ap-northeast-1.maas.aliyuncs.com", "USD"},
		{BailianRegionUS, "us-east-1.maas.aliyuncs.com", "USD"},
	} {
		t.Run(string(tc.region), func(t *testing.T) {
			base, err := BailianWorkspaceBaseURL(tc.region, ws)
			require.NoError(t, err)
			assert.Equal(t, "https://"+ws+"."+tc.workspaceHost, base)
			workspace, region, ok := ParseBailianWorkspace(base)
			require.True(t, ok)
			assert.Equal(t, ws, workspace)
			assert.Equal(t, tc.region, region)
			assert.Equal(t, tc.region, BailianRegionOf(base))
			currency, inferred := bailianCurrencyForRegion(region)
			assert.Equal(t, tc.currency, currency)
			assert.True(t, inferred)
		})
	}
}

func TestBailianLegacyDashScopeHostsDoNotBecomeBeijing(t *testing.T) {
	assert.Equal(t, BailianRegionUS, BailianRegionOf("https://dashscope-us.aliyuncs.com"))
	assert.Equal(t, BailianRegionHongKong, BailianRegionOf("https://cn-hongkong.dashscope.aliyuncs.com"))
	assert.Equal(t, BailianRegionSingapore, BailianRegionOf("https://dashscope-intl.aliyuncs.com"))
	assert.Equal(t, BailianRegionBeijing, BailianRegionOf("https://dashscope.aliyuncs.com"))
	assert.Equal(t, BailianRegionUnspecified, BailianRegionOf("https://dashscope-unknown.aliyuncs.com"))
	assert.Equal(t, BailianRegionUnspecified, BailianRegionOf(""))
}

func TestBailianFallbackHostsStayWithinRegion(t *testing.T) {
	assert.Equal(t, []string{"https://dashscope-us.aliyuncs.com"},
		bailianFallbackHosts("https://dashscope-us.aliyuncs.com"))
	assert.Equal(t, []string{"https://" + bailianHKDashScopeHost},
		bailianFallbackHosts("https://"+bailianHKDashScopeHost))
	assert.Nil(t, bailianFallbackHosts("https://ws.eu-central-1.maas.aliyuncs.com"))
	assert.Nil(t, bailianFallbackHosts("https://ws.ap-northeast-1.maas.aliyuncs.com"))
	assert.Nil(t, bailianFallbackHosts("https://ws.cn-hongkong.maas.aliyuncs.com"))
}

func TestFetchBailianCatalogFailsClosedOnUnknownBase(t *testing.T) {
	_, err := FetchBailianCatalog(t.Context(), "", "key")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not a Model Studio endpoint")

	_, err = FetchBailianCatalog(t.Context(), "https://aliyuncs.com", "key")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not a Model Studio endpoint")
}

// TestValidateBailianCustomEndpointSecurity covers the three endpoint classes
// and the DNS-rebinding/metadata/port requirements.
func TestValidateBailianCustomEndpointSecurity(t *testing.T) {
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })

	// Official preset endpoints: HTTPS required, allowed regardless of opt-in.
	for _, raw := range []string{
		"https://dashscope.aliyuncs.com/api/v1/models",
		"https://dashscope-us.aliyuncs.com/api/v1/models",
		"https://cn-hongkong.dashscope.aliyuncs.com/api/v1/models",
		"https://ws.cn-beijing.maas.aliyuncs.com/api/v1/models",
	} {
		_, err := validateBailianCustomEndpoint(raw)
		require.NoError(t, err, raw)
	}

	// Ordinary custom endpoints must be public HTTPS on an allowed port.
	_, err := validateBailianCustomEndpoint("http://public.example.com/api/v1/models")
	require.Error(t, err, "plain HTTP custom endpoint must be rejected")
	assert.Contains(t, err.Error(), "https")

	_, err = validateBailianCustomEndpoint("https://public.example.com:9999/api/v1/models")
	require.Error(t, err, "arbitrary custom port must be rejected")
	assert.Contains(t, err.Error(), "port")

	_, err = validateBailianCustomEndpoint("https://10.0.0.5/api/v1/models")
	require.Error(t, err, "private custom endpoint must be rejected by default")
	assert.Contains(t, err.Error(), "private address")

	_, err = validateBailianCustomEndpoint("https://192.168.1.10/api/v1/models")
	require.Error(t, err)

	_, err = validateBailianCustomEndpoint("https://[fd00::1]/api/v1/models")
	require.Error(t, err, "IPv6 unique-local must be rejected")

	// Cloud metadata stays blocked even with the self-hosted opt-in.
	common.OptionMap = map[string]string{BailianAllowPrivateEndpoints: "true"}
	for _, raw := range []string{
		"http://169.254.169.254/latest/meta-data/",
		"http://100.100.100.200/latest/meta-data/",
		"http://metadata.google.internal/computeMetadata/v1/",
	} {
		_, err := validateBailianCustomEndpoint(raw)
		require.Error(t, err, raw)
	}

	// An explicitly authorised self-hosted endpoint may use a private IP and
	// non-standard port, while DNS rebinding checks remain in place.
	_, err = validateBailianCustomEndpoint("http://10.0.0.5:18080/api/v1/models")
	require.NoError(t, err)
	_, err = validateBailianCustomEndpoint("http://[::1]:18080/api/v1/models")
	require.NoError(t, err)
}
