package controller

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

func TestBindBailianCatalogToChannelStampsScopedIdentity(t *testing.T) {
	baseURL := "https://ws-a.cn-beijing.maas.aliyuncs.com"
	channel := &model.Channel{
		Id:      42,
		Type:    constant.ChannelTypeUterBailian,
		BaseURL: &baseURL,
		Models:  "qwen-plus",
	}
	catalog := &service.BailianCatalog{}

	fingerprint := bindBailianCatalogToChannel(catalog, channel)

	require.NotEmpty(t, fingerprint)
	assert.Equal(t, 42, catalog.ChannelID)
	assert.Equal(t, service.BailianRegionOf(baseURL), catalog.Region)
	assert.Equal(t, fingerprint, catalog.ChannelConfigFingerprint)
	assert.Equal(t, model.ChannelConfigFingerprint(channel), fingerprint)

	channel.Models = "qwen-max"
	assert.NotEqual(t, fingerprint, model.ChannelConfigFingerprint(channel))
}

func TestRefreshBailianCatalogBindsFingerprintBeforeSaving(t *testing.T) {
	raw, err := os.ReadFile("bailian_catalog.go")
	require.NoError(t, err)
	source := string(raw)
	start := strings.Index(source, "func RefreshBailianCatalog(")
	require.GreaterOrEqual(t, start, 0)
	remainder := source[start:]
	end := strings.Index(remainder, "\nfunc ")
	require.Greater(t, end, 0)
	body := remainder[:end]

	bindAt := strings.Index(body, "bindBailianCatalogToChannel(catalog, channel)")
	saveAt := strings.Index(body, "service.SaveBailianCatalogSnapshot(catalog)")
	guardAt := strings.Index(body, "bailianChannelConfigFingerprintStillCurrent(channelID, configFingerprint)")

	require.GreaterOrEqual(t, bindAt, 0, "manual refresh must stamp the channel identity")
	require.Greater(t, guardAt, bindAt, "fingerprint must be checked before persisting the snapshot")
	require.Greater(t, saveAt, guardAt, "snapshot must only be saved after the guard")
}
