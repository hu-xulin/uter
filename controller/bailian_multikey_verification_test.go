package controller

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
)

func bailianCatalogFixtureJSON(models ...string) string {
	items := make([]string, 0, len(models))
	for _, name := range models {
		items = append(items, fmt.Sprintf(`{"model":%q,"name":%q,"provider":"aliyun-bailian"}`, name, name))
	}
	return fmt.Sprintf(`{"success":true,"output":{"total":%d,"models":[%s]}}`, len(models), strings.Join(items, ","))
}

func newBailianVerificationStatus() *service.BailianSyncStatus {
	return &service.BailianSyncStatus{Steps: map[string]service.BailianSyncStep{}}
}

func TestEnabledBailianKeysEnumeratesEveryEnabledCredentialSafely(t *testing.T) {
	const credentialA = "unit-test-key-a"
	const credentialB = "unit-test-key-b"
	const credentialC = "unit-test-key-c"
	channel := &model.Channel{
		Key: credentialA + "\n" + credentialB + "\n" + credentialC,
		ChannelInfo: model.ChannelInfo{
			IsMultiKey: true,
			MultiKeyStatusList: map[int]int{
				0: common.ChannelStatusEnabled,
				1: common.ChannelStatusUnknown, // revoked/disabled key
				2: common.ChannelStatusEnabled,
			},
		},
	}

	keys := enabledBailianKeys(channel)
	require.Len(t, keys, 2, "only enabled keys may enter verification")
	assert.Equal(t, []int{0, 2}, []int{keys[0].Index, keys[1].Index})
	assert.Equal(t, credentialA, keys[0].Key)
	assert.Equal(t, credentialC, keys[1].Key)
	for _, key := range keys {
		assert.Len(t, key.Fingerprint, 12)
		assert.NotContains(t, key.Fingerprint, "unit-test-key")
	}
}

func TestBailianCatalogSignatureDetectsPermissionDifferences(t *testing.T) {
	first := &service.BailianCatalog{Total: 2, Models: []service.BailianModel{{Model: "qwen-plus"}, {Model: "wan2.6-t2i"}}}
	identical := &service.BailianCatalog{Total: 2, Models: []service.BailianModel{{Model: "wan2.6-t2i"}, {Model: "qwen-plus"}}}
	// FetchBailianCatalog sorts models, so compare the canonicalised form.
	identical.Models = append([]service.BailianModel{}, first.Models...)
	partial := &service.BailianCatalog{Total: 1, Models: []service.BailianModel{{Model: "qwen-plus"}}}

	baseline := bailianCatalogSignature(first)
	assert.NotEmpty(t, baseline)
	assert.Equal(t, baseline, bailianCatalogSignature(identical))
	assert.NotEqual(t, baseline, bailianCatalogSignature(partial),
		"a key with fewer models must not be merged into one equivalent catalogue")
}

func TestVerifyBailianKeysRejectsUnauthorizedCredentialWithoutLeakingKey(t *testing.T) {
	allowLocalBailianControllerFixture(t)
	const rejectedKey = "unit-test-rejected-key"
	for _, statusCode := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		t.Run(fmt.Sprintf("HTTP_%d", statusCode), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Header.Get("Authorization") == "Bearer "+rejectedKey {
					w.WriteHeader(statusCode)
					_, _ = w.Write([]byte(`{"message":"denied ` + rejectedKey + `"}`))
					return
				}
				_, _ = w.Write([]byte(bailianCatalogFixtureJSON("qwen-plus")))
			}))
			defer server.Close()

			baseURL := server.URL
			channel := &model.Channel{
				Key:     "unit-test-accepted-key\n" + rejectedKey,
				BaseURL: &baseURL,
			}
			status := newBailianVerificationStatus()
			catalog, ok := verifyBailianKeys(context.Background(), channel, status, model.ChannelActivationGuard{
				Generation: 1, Fingerprint: "unit-test-fingerprint",
			})
			assert.False(t, ok)
			assert.Nil(t, catalog)
			assert.Equal(t, "verify_keys", status.FailureStep)
			require.Len(t, status.KeyVerifications, 2)
			assert.Equal(t, "ok", status.KeyVerifications[0].Status)
			assert.Equal(t, "failed", status.KeyVerifications[1].Status)
			assert.Contains(t, status.KeyVerifications[1].Reason, fmt.Sprintf("HTTP %d", statusCode))
			assert.NotContains(t, status.KeyVerifications[1].Reason, rejectedKey,
				"authorization failures must never echo the credential")
		})
	}
}

func TestVerifyBailianKeysRejectsDifferentModelSetsBetweenEnabledKeys(t *testing.T) {
	allowLocalBailianControllerFixture(t)
	const keyA = "unit-test-key-a"
	const keyB = "unit-test-key-b"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") == "Bearer "+keyB {
			_, _ = w.Write([]byte(bailianCatalogFixtureJSON("qwen-plus", "qwen-image-3.0")))
			return
		}
		_, _ = w.Write([]byte(bailianCatalogFixtureJSON("qwen-plus")))
	}))
	defer server.Close()

	baseURL := server.URL
	channel := &model.Channel{Key: keyA + "\n" + keyB, BaseURL: &baseURL}
	status := newBailianVerificationStatus()
	catalog, ok := verifyBailianKeys(context.Background(), channel, status, model.ChannelActivationGuard{
		Generation: 2, Fingerprint: "unit-test-fingerprint",
	})
	assert.False(t, ok)
	assert.Nil(t, catalog)
	assert.Contains(t, status.FailureReason, "different catalogue")
	require.Len(t, status.KeyVerifications, 2)
	assert.Equal(t, "ok", status.KeyVerifications[0].Status)
	assert.Equal(t, "ok", status.KeyVerifications[1].Status)
	assert.NotEqual(t, status.KeyVerifications[0].ModelSetHash, status.KeyVerifications[1].ModelSetHash)
}

func TestBailianConfigStillCurrentRejectsChangedGenerationOrFingerprint(t *testing.T) {
	previousDB := model.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.Ability{}))
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })

	channel := model.Channel{
		Name:   "bailian-config-guard",
		Type:   constant.ChannelTypeUterBailian,
		Key:    "unit-test-key",
		Models: "qwen-plus",
		Status: common.ChannelStatusUnknown,
	}
	settings := channel.GetOtherSettings()
	settings.BailianVerification = &dto.ChannelVerificationState{
		Generation:  7,
		Fingerprint: "unit-test-fingerprint",
		Status:      dto.ChannelVerificationPending,
	}
	channel.SetOtherSettings(settings)
	require.NoError(t, db.Create(&channel).Error)

	status := newBailianVerificationStatus()
	guard := model.ChannelActivationGuard{Generation: 7, Fingerprint: "unit-test-fingerprint"}
	assert.True(t, bailianConfigStillCurrent(channel.Id, guard, status, "verify_keys"))

	var current model.Channel
	require.NoError(t, db.First(&current, "id = ?", channel.Id).Error)
	settings = current.GetOtherSettings()
	settings.BailianVerification.Generation = 8
	current.SetOtherSettings(settings)
	require.NoError(t, db.Save(&current).Error)
	assert.False(t, bailianConfigStillCurrent(channel.Id, guard, status, "discover_models"),
		"an operator edit must invalidate an in-flight task")
	assert.Equal(t, "discover_models", status.FailureStep)
	assert.Contains(t, status.FailureReason, "configuration changed")

	status = newBailianVerificationStatus()
	require.NoError(t, db.First(&current, "id = ?", channel.Id).Error)
	settings = current.GetOtherSettings()
	settings.BailianVerification.Generation = 7
	settings.BailianVerification.Fingerprint = "rotated-fingerprint"
	current.SetOtherSettings(settings)
	require.NoError(t, db.Save(&current).Error)
	assert.False(t, bailianConfigStillCurrent(channel.Id, guard, status, "apply_prices"),
		"a rotated key or changed endpoint must invalidate an in-flight task")
}
