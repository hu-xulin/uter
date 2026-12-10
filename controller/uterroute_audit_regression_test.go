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
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// auditUpsertChannel creates a channel row directly, bypassing the draft API,
// so the sync identity tests control the exact stored type and BaseURL.
func auditUpsertChannel(t *testing.T, name string, channelType int, baseURL, models string) *model.Channel {
	t.Helper()
	ch := model.Channel{
		Type: channelType, Name: name, BaseURL: ptrStr(baseURL),
		Key: "sk-audit", Models: models, Group: "default",
	}
	require.NoError(t, model.DB.Create(&ch).Error)
	return &ch
}

func auditSyncResponse(t *testing.T, body string) (int, bool, string) {
	t.Helper()
	rec := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync", body)
	var payload struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &payload), rec.Body.String())
	return rec.Code, payload.Success, payload.Message
}

// R-01: a non-65 channel must never be able to write UterRoute price rows,
// even when it is pointed at the configured operational endpoint.
func TestAuditSyncUterRouteRejectsNonUterRouteChannel(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)
	ch := auditUpsertChannel(t, "non route", constant.ChannelTypeOpenAI, upstream, "billable-a")

	code, success, message := auditSyncResponse(t, fmt.Sprintf(`{"channel_id":%d}`, ch.Id))

	assert.Equal(t, http.StatusOK, code)
	assert.False(t, success, "a non-UterRoute channel must be rejected: %s", message)
	assert.Contains(t, message, "Uter Route")
}

// R-01: the request URL must be a consistency check, never an OR override of
// the channel's own upstream identity.
func TestAuditSyncUterRouteRejectsMismatchedChannelBaseURL(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)
	ch := auditUpsertChannel(t, "wrong channel url", constant.ChannelTypeUterRoute, "http://127.0.0.1:9", "billable-a")

	_, success, message := auditSyncResponse(t,
		fmt.Sprintf(`{"channel_id":%d,"base_url":%q}`, ch.Id, upstream))

	assert.False(t, success, "a channel pointing elsewhere must be rejected: %s", message)
	assert.Contains(t, message, "Base URL")
}

// R-01: a request URL that shares the configured origin but adds a path must
// not redirect the fetch away from the channel's trusted endpoint.
func TestAuditSyncUterRouteRejectsRequestPathOverride(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	var requestedPaths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPaths = append(requestedPaths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(flowPricingFixture))
	}))
	t.Cleanup(server.Close)
	setUterRouteFlowOption(t, server.URL)
	ch := auditUpsertChannel(t, "path override", constant.ChannelTypeUterRoute, server.URL, "billable-a")

	_, success, message := auditSyncResponse(t,
		fmt.Sprintf(`{"channel_id":%d,"base_url":%q}`, ch.Id, server.URL+"/evil"))

	assert.False(t, success, "a request-side path override must be rejected: %s", message)
	for _, path := range requestedPaths {
		assert.NotEqual(t, "/evil/api/pricing", path, "the trusted endpoint must not be overridden")
	}
}

// R-01 positive control: the exact configured endpoint on a type-65 channel
// must remain syncable.
func TestAuditSyncUterRouteAcceptsExactConfiguredEndpoint(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)
	ch := auditUpsertChannel(t, "exact endpoint", constant.ChannelTypeUterRoute, upstream, "billable-a")

	_, success, message := auditSyncResponse(t,
		fmt.Sprintf(`{"channel_id":%d,"base_url":%q}`, ch.Id, upstream))

	assert.True(t, success, "the exact configured endpoint must sync: %s", message)
}

// R-02: a failed channel-price write must not leave the new discount group
// active while prices still use the previous group.
func TestAuditSyncUterRouteKeepsDiscountGroupOnPricingWriteFailure(t *testing.T) {
	db := setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)
	ch := auditUpsertChannel(t, "group atomicity", constant.ChannelTypeUterRoute, upstream, "billable-a")
	require.NoError(t, service.SetUterRouteDiscountGroup(ch.Id, "default"))
	require.Equal(t, "default", service.GetUterRouteDiscountGroup(ch.Id))
	require.NoError(t, db.Migrator().DropTable(&model.ChannelModelPricing{}))

	_, success, _ := auditSyncResponse(t, fmt.Sprintf(
		`{"channel_id":%d,"base_url":%q,"discount_group":"vip"}`, ch.Id, upstream))

	assert.False(t, success)
	assert.Equal(t, "default", service.GetUterRouteDiscountGroup(ch.Id),
		"a failed price write must retain the previous discount group")
}

// R-06: malformed JSON must be a 400, not a silent default-parameter sync.
func TestAuditSyncUterRouteRejectsMalformedJSON(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)

	code, success, _ := auditSyncResponse(t, `{"channel_id":`)

	assert.Equal(t, http.StatusBadRequest, code)
	assert.False(t, success)
}

// R-04: unknown credential modes must be rejected like the direct-create
// endpoint does, instead of silently persisting a multi-line single key.
func TestAuditCreateChannelDraftRejectsUnknownCredentialMode(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	body := []byte(`{"type":1002,"name":"unknown mode","base_url":"https://dreamrouter.ai","key":"key-a\nkey-b","models":"m-a","mode":"unknown"}`)
	rec := postJSON(t, CreateChannelDraft, "/api/channel/draft", string(body))

	var payload struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &payload), rec.Body.String())
	assert.False(t, payload.Success, "unknown add mode must be rejected")
	assert.Contains(t, payload.Message, "Unsupported add mode")

	var count int64
	require.NoError(t, model.DB.Model(&model.Channel{}).Where("name = ?", "unknown mode").Count(&count).Error)
	assert.Zero(t, count, "a rejected draft must not leave a channel row")
}

// R-03: draft creation, status initialization and ability initialization must
// be one transaction. A failure after insertion must leave no channel row.
func TestAuditCreateChannelDraftRollsBackOnAbilityFailure(t *testing.T) {
	db := setupUterRouteFlowTestDB(t)
	const callbackName = "audit_fail_ability_update"
	db.Callback().Update().Before("gorm:update").Register(callbackName, func(tx *gorm.DB) {
		if tx.Statement.Table == "abilities" {
			_ = tx.AddError(errors.New("injected ability update failure"))
		}
	})
	t.Cleanup(func() { _ = db.Callback().Update().Remove(callbackName) })

	body := `{"type":1002,"name":"rollback draft","base_url":"https://dreamrouter.ai","key":"sk-audit","models":"m-a"}`
	rec := postJSON(t, CreateChannelDraft, "/api/channel/draft", body)
	var payload struct {
		Success bool `json:"success"`
	}
	require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &payload), rec.Body.String())
	assert.False(t, payload.Success, "injected ability failure must fail draft creation")

	var count int64
	require.NoError(t, model.DB.Model(&model.Channel{}).Where("name = ?", "rollback draft").Count(&count).Error)
	assert.Zero(t, count, "a failed draft must not leave a partial channel row")
}

// R-03: Uter Route product rule — an empty model selection has no billable
// identity and must never be published.
func TestAuditPublishChannelDraftRejectsUterRouteWithNoModels(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	created := postJSON(t, CreateChannelDraft, "/api/channel/draft",
		`{"type":1002,"name":"empty route draft","base_url":"https://dreamrouter.ai","key":"sk-audit","models":"","group":"default"}`)
	var draft struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(created.Body.Bytes(), &draft), created.Body.String())
	require.Positive(t, draft.Data.ID)

	rec := postJSONWithParams(t, PublishChannelDraft,
		fmt.Sprintf("/api/channel/draft/%d/publish", draft.Data.ID), `{}`,
		gin.Params{{Key: "id", Value: fmt.Sprintf("%d", draft.Data.ID)}})
	var payload struct {
		Success bool   `json:"success"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &payload), rec.Body.String())
	assert.False(t, payload.Success, "an empty Uter Route draft must not publish")
	assert.Equal(t, "CHANNEL_DRAFT_NO_MODELS_SELECTED", payload.Code)
	assert.True(t, strings.Contains(payload.Message, "model") || payload.Message != "")
}
