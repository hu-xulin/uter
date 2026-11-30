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
package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// FA-01 (P0): a manual Uter Route sync must commit through the shared pricing
// version state machine. Without it, the ACTIVE/FAILED/STAGED record stays
// absent while price rows change, so manual and scheduled syncs can mix
// versions.
func TestFinalAuditManualSyncActivatesPricingVersion(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	// The distributed sync lock is mandatory in production; use the real
	// local Redis backend rather than weakening the lock for this test.
	enableFinalAuditRedis(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)

	db := model.DB
	require.NoError(t, db.Create(&model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "versioned", Status: 1,
		Key: "k", BaseURL: &upstream, Models: "billable-a",
	}).Error)
	var channel model.Channel
	require.NoError(t, db.First(&channel, "type = ?", constant.ChannelTypeUterRoute).Error)

	body, err := json.Marshal(map[string]any{
		"channel_id": channel.Id, "base_url": upstream,
	})
	require.NoError(t, err)
	rec := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync", string(body))
	require.Equal(t, 200, rec.Code, rec.Body.String())

	state := service.LoadPricingVersionState(channel.Id)
	require.NotNil(t, state, "manual sync must record a pricing version state")
	assert.Equal(t, service.PricingVersionStateActive, state.Status)
	assert.NotEmpty(t, state.ActiveVersion)
}

// FA-02 (P0): an ACTIVE version must be bound to the catalogue snapshot that
// produced it. A price row carrying a PricingVersion that belongs to an older
// catalogue is not evidence that the price is current.
func TestFinalAuditPublishRejectsStaleCatalogVersion(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)

	db := model.DB
	createBody := fmt.Sprintf(
		`{"type":%d,"name":"stale-version","base_url":%q,"key":"sk-test","models":"billable-a","idempotency_key":"fa-02"}`,
		constant.ChannelTypeUterRoute, upstream,
	)
	created := postJSON(t, CreateChannelDraft, "/api/channel/draft", createBody)
	require.Equal(t, 200, created.Code, created.Body.String())
	var parsed struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(created.Body.Bytes(), &parsed))
	require.Positive(t, parsed.Data.ID)
	channelID := parsed.Data.ID

	// Price row exists and is configured, but its version belongs to a
	// catalogue revision that is no longer current.
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId: channelID, Provider: "uterroute", ModelName: "billable-a",
		Currency: "USD", PricingStatus: model.ChannelPricingStatusConfigured,
		InternalPricing: `{"mode":"per_1m_token","input_usd_per_million":1}`,
		PricingVersion:  "stale-catalog-version",
	}).Error)

	rec := postJSONWithParams(t, PublishChannelDraft, "/api/channels/draft/publish", "",
		gin.Params{{Key: "id", Value: fmt.Sprintf("%d", channelID)}})
	assert.Equal(t, 200, rec.Code)
	assert.Contains(t, rec.Body.String(), "CHANNEL_DRAFT_",
		"stale version must block publish rather than return generic success")
	assert.NotContains(t, rec.Body.String(), `"success":true`,
		"a stale price version must not be published")
}

// FA-03 (P1): a malformed model_mapping must fail closed into NEEDS_REVIEW,
// never silently fall back to direct model-name matching.
func TestFinalAuditMalformedMappingFailsClosed(t *testing.T) {
	snapshot := &service.UpstreamSnapshot{
		ProviderID: "uterroute", SourceEndpoint: "https://example.test",
		Models: []service.UpstreamModelRecord{{
			ModelName: "alias-a", UpstreamModelID: "real-a",
			BillingExpr: "p * 1", EnableGroups: []string{"default"},
		}},
	}
	records, err := service.UterRouteChannelPricingRecordsWithMapping(
		snapshot, 7, []string{"alias-a"}, "default", `{not-json`,
	)
	require.Error(t, err, "malformed mapping must be rejected")
	require.Empty(t, records, "no price rows may be derived from a corrupted mapping")
}

// FA-04 (P1): re-publishing a manually-disabled channel must not re-enable it.
func TestFinalAuditRepublishCannotEnableManuallyDisabled(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	db := model.DB
	channel := model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "manual-off",
		Status: common.ChannelStatusManuallyDisabled, Key: "k",
		Models: "billable-a",
	}
	require.NoError(t, db.Create(&channel).Error)

	rec := postJSONWithParams(t, PublishChannelDraft, "/api/channels/draft/publish", "",
		gin.Params{{Key: "id", Value: fmt.Sprintf("%d", channel.Id)}})
	require.Equal(t, 200, rec.Code, rec.Body.String())
	var after model.Channel
	require.NoError(t, db.First(&after, channel.Id).Error)
	assert.Equal(t, common.ChannelStatusManuallyDisabled, after.Status,
		"republish must not override an operator's manual disable")
}

// ---- helpers local to this file ------------------------------------------------

func dtoChannelOtherSettingsDraft() string {
	return `{}`
}

func enableFinalAuditRedis(t *testing.T) {
	t.Helper()
	previousEnabled, previousClient := common.RedisEnabled, common.RDB
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379", MaxRetries: -1})
	if err := client.Ping(context.Background()).Err(); err != nil {
		_ = client.Close()
		t.Skipf("local Redis backend unavailable: %v", err)
	}
	common.RedisEnabled, common.RDB = true, client
	t.Cleanup(func() {
		_ = client.Close()
		common.RedisEnabled, common.RDB = previousEnabled, previousClient
	})
}
