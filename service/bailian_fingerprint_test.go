package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestBailianChannelFingerprintNeverStoresPlaintextKey(t *testing.T) {
	const credential = "unit-test-credential-value"
	base := "https://example-workspace.cn-beijing.maas.aliyuncs.com"
	channel := &model.Channel{
		Key:     credential,
		BaseURL: &base,
		Models:  "model-a,model-b",
	}

	fingerprint := bailianChannelFingerprintOf(channel)
	raw, err := common.Marshal(fingerprint)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), credential, "sync state must never persist the plaintext credential")
	assert.Len(t, fingerprint.KeyFingerprint, 64, "full SHA-256 digest is required for config identity")

	changed := &model.Channel{Key: credential + "-rotated", BaseURL: &base, Models: "model-a,model-b"}
	assert.NotEqual(t, fingerprint.KeyFingerprint, bailianChannelFingerprintOf(changed).KeyFingerprint,
		"a rotated key must invalidate the saved sync identity")
}
