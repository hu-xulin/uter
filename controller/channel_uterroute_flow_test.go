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
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// setupUterRouteFlowTestDB builds an isolated in-memory database with every
// table the create/edit flow touches. It never touches an operator database.
func setupUterRouteFlowTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	common.RedisEnabled = false
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	model.DB = db
	model.LOG_DB = db
	// The dedicated Uter Route chain owns its group option while the generic
	// option remains a legacy fallback. Clear both at test start so another
	// package's global option map cannot inject a group this fixture never
	// published (a missing group now fails closed by design).
	common.OptionMapRWMutex.Lock()
	previousGenericGroup, genericGroupExisted := common.OptionMap[service.GenericUpstreamBillingGroupKey]
	previousRouteGroup, routeGroupExisted := common.OptionMap[service.UterRouteDiscountGroupOptionKey]
	previousSnapshot, snapshotExisted := common.OptionMap[service.UterRouteUpstreamSnapshotKey]
	previousHistory, historyExisted := common.OptionMap[service.UterRouteUpstreamHistoryKey]
	delete(common.OptionMap, service.GenericUpstreamBillingGroupKey)
	delete(common.OptionMap, service.UterRouteDiscountGroupOptionKey)
	delete(common.OptionMap, service.UterRouteUpstreamSnapshotKey)
	delete(common.OptionMap, service.UterRouteUpstreamHistoryKey)
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		if genericGroupExisted {
			common.OptionMap[service.GenericUpstreamBillingGroupKey] = previousGenericGroup
		} else {
			delete(common.OptionMap, service.GenericUpstreamBillingGroupKey)
		}
		if routeGroupExisted {
			common.OptionMap[service.UterRouteDiscountGroupOptionKey] = previousRouteGroup
		} else {
			delete(common.OptionMap, service.UterRouteDiscountGroupOptionKey)
		}
		if snapshotExisted {
			common.OptionMap[service.UterRouteUpstreamSnapshotKey] = previousSnapshot
		} else {
			delete(common.OptionMap, service.UterRouteUpstreamSnapshotKey)
		}
		if historyExisted {
			common.OptionMap[service.UterRouteUpstreamHistoryKey] = previousHistory
		} else {
			delete(common.OptionMap, service.UterRouteUpstreamHistoryKey)
		}
		common.OptionMapRWMutex.Unlock()
	})
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelSetting{}, &model.Ability{},
		&model.Model{}, &model.Vendor{},
		&model.Option{}, &model.ChannelModelPricing{}, &model.ChannelPricingHistory{},
		&model.SystemTaskLock{}, &model.ChannelSyncState{}, &model.User{},
		&model.AuditLog{}, &model.SystemTask{}, &model.PricingRelease{},
	))
	t.Cleanup(func() {
		// Join any background re-verification started by an edit before this
		// isolated database is closed. Without the join, an async task can be
		// still writing while the next test swaps the global DB handle.
		controllerBackgroundTasks.wait()
		if sqlDB, e := db.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

// mockUterRouteUpstream serves a pricing catalogue with one executable-rule
// model and one ratio-only reference, mirroring a real Uter Route directory.
// A bare model_ratio is now review-only by design, so the billable fixture
// must publish an executable price rule.
//
// The ratio-only reference still carries a positive ratio: the upstream maps
// any ratio > 0 to a labelled reference official price plus a channel price
// tier. Keeping it positive lets the full catalogue sync satisfy the pricing
// version gates while DERIVED_FROM_RATIOS still forces needs_review and blocks
// automatic billing. A zero ratio would leave the row without either tier and
// make a legitimate draft sync fail as an incomplete price version.
const flowPricingFixture = `{
  "success": true,
  "pricing_version": "flow-v1",
  "data": [
    {
      "model_name": "billable-a", "vendor_id": 1, "quota_type": 0,
      "billing_mode": "tiered_expr", "billing_expr": "tier(\"base\", p * 5 + c * 10)",
      "model_ratio": 2.5, "model_price": 0, "completion_ratio": 5,
      "enable_groups": ["default"],
      "supported_endpoint_types": ["openai"],
      "pricing_version": "flow-v1"
    },
    {
      "model_name": "review-only-a", "vendor_id": 2, "quota_type": 0,
      "model_ratio": 0.5, "model_price": 0, "completion_ratio": 1,
      "enable_groups": ["default"],
      "supported_endpoint_types": ["openai"]
    }
  ],
  "vendors": [{"id":1,"name":"A"},{"id":2,"name":"B"}],
  "group_ratio": {"default": 1, "vip": 0.8},
  "auto_groups": ["default"],
  "usable_group": {"default": "", "vip": ""},
  "group_group_ratio": {"default": {"default": 1}, "vip": {"default": 0.8}}
}`

func newFlowUpstream(t *testing.T) string {
	t.Helper()
	return newFlowUpstreamWithFixture(t, flowPricingFixture)
}

func newFlowUpstreamWithFixture(t *testing.T, fixture string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/pricing" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(fixture))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

// setUterRouteFlowOption points UterRoute host detection at the mock
// catalogue and restores the exact prior value on cleanup. Restoring the map
// reference instead of the key would leak a 127.0.0.1 host into later tests
// (every httptest server shares that hostname), making unrelated localhost
// channels misdetect as UterRoute.
func setUterRouteFlowOption(t *testing.T, upstream string) {
	t.Helper()
	common.OptionMapRWMutex.Lock()
	previous, existed := common.OptionMap[service.UterRouteUpstreamURLOption]
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	common.OptionMap[service.UterRouteUpstreamURLOption] = upstream
	// The mock catalogue is a loopback self-hosted gateway. Authorize exactly
	// its address and port so the production SSRF policy can run unchanged.
	previousPolicy, policyExisted := common.OptionMap[service.UterRouteGatewayPolicyOption]
	parsed, parseErr := url.Parse(upstream)
	require.NoError(t, parseErr)
	port := parsed.Port()
	if port == "" {
		port = "80"
	}
	common.OptionMap[service.UterRouteGatewayPolicyOption] = fmt.Sprintf(
		`{"enabled":true,"allowed_cidrs":["127.0.0.1/32","::1/128"],"allowed_ports":[%s]}`, port)
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		if existed {
			common.OptionMap[service.UterRouteUpstreamURLOption] = previous
		} else {
			delete(common.OptionMap, service.UterRouteUpstreamURLOption)
		}
		if policyExisted {
			common.OptionMap[service.UterRouteGatewayPolicyOption] = previousPolicy
		} else {
			delete(common.OptionMap, service.UterRouteGatewayPolicyOption)
		}
		common.OptionMapRWMutex.Unlock()
	})
}

func postJSON(t *testing.T, handler gin.HandlerFunc, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	return postJSONWithParams(t, handler, path, body, nil)
}

func postJSONWithParams(t *testing.T, handler gin.HandlerFunc, path, body string, params gin.Params) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	if len(params) > 0 {
		ctx.Params = params
	}
	handler(ctx)
	return recorder
}

// TestUterRouteCreateFlow_StepByStep walks the full creation pipeline against
// the current source: draft creation -> catalogue sync -> model catalogue ->
// publish gate. Each step asserts its observable contract.
func TestSyncUterRouteUpstreamRejectsUnconfiguredBaseURL(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)

	rec := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync",
		`{"base_url":"http://127.0.0.1:9/api/pricing"}`)
	require.NotContains(t, rec.Body.String(), `"success":true`)
	require.Contains(t, rec.Body.String(), "configured Uter Route endpoint")
}

func TestSyncUterRouteUpstreamRejectsChannelOnWrongPort(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)

	// The configured catalogue and this channel share a hostname but not a
	// port. Host-only validation accepted this and let the sync hit an
	// arbitrary local service through a channel-scoped request.
	createBody := fmt.Sprintf(`{"type":%d,"name":"wrong port","base_url":%q,"key":"sk-test","models":"","group":"default"}`,
		constant.ChannelTypeUterRoute, "http://127.0.0.1:9")
	created := postJSON(t, CreateChannelDraft, "/api/channel/draft", createBody)
	require.Equal(t, http.StatusOK, created.Code, created.Body.String())
	var draft struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(created.Body.Bytes(), &draft))
	require.Positive(t, draft.Data.ID)

	syncRec := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync",
		fmt.Sprintf(`{"channel_id":%d}`, draft.Data.ID))
	require.NotContains(t, syncRec.Body.String(), `"success":true`)
	require.Contains(t, syncRec.Body.String(), "channel Base URL is not the configured Uter Route endpoint")
}

func TestSyncUterRouteUpstreamRejectsUnknownDiscountGroup(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)

	body := fmt.Sprintf(`{"base_url":%q,"discount_group":"typo"}`, upstream)
	rec := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync", body)
	require.NotContains(t, rec.Body.String(), `"success":true`)
	require.Contains(t, rec.Body.String(), "discount group")
}

// Manual sync must park hidden models for review without changing the
// operator's manually selected model list. A model explicitly hidden by
// upstream vendor_id:0 must not keep a billable sale price.
func TestSyncUterRouteUpstreamParksHiddenModels(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	const fixture = `{
	  "success": true,
	  "pricing_version": "hidden-v1",
	  "data": [
	    {"model_name":"billable-a","vendor_id":1,"quota_type":0,"billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 5)","model_ratio":2.5,"enable_groups":["default"],"supported_endpoint_types":["openai"],"pricing_version":"hidden-v1"},
	    {"model_name":"hidden-a","vendor_id":0,"quota_type":0,"model_ratio":3,"enable_groups":["default"],"supported_endpoint_types":["openai"]}
	  ],
	  "vendors": [{"id":1,"name":"A"}],
	  "group_ratio": {"default":1},
	  "auto_groups": ["default"],
	  "usable_group": {"default":""},
	  "group_group_ratio": {"default":{"default":1}}
	}`
	upstream := newFlowUpstreamWithFixture(t, fixture)
	setUterRouteFlowOption(t, upstream)

	createBody := fmt.Sprintf(`{"type":%d,"name":"hidden prune","base_url":%q,"key":"sk-test","models":"billable-a,hidden-a","group":"default"}`,
		constant.ChannelTypeUterRoute, upstream)
	created := postJSON(t, CreateChannelDraft, "/api/channel/draft", createBody)
	require.Equal(t, http.StatusOK, created.Code, created.Body.String())
	var draft struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(created.Body.Bytes(), &draft))
	require.Positive(t, draft.Data.ID)

	syncRec := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync",
		fmt.Sprintf(`{"channel_id":%d}`, draft.Data.ID))
	require.Equal(t, http.StatusOK, syncRec.Code, syncRec.Body.String())
	require.Contains(t, syncRec.Body.String(), `"success":true`)

	channel, err := model.GetChannelById(draft.Data.ID, true)
	require.NoError(t, err)
	require.NotNil(t, channel)
	assert.Contains(t, channel.GetModels(), "hidden-a", "manual model selection is an absolute boundary")
	assert.Contains(t, channel.GetModels(), "billable-a")
	// The dedicated Uter Route writer marks an unauthorized model as lost
	// authorization. It must never leave a configured/billable row, whether it
	// parks a review row or writes no row at all for a model that was never priced.
	rows, err := model.ListChannelModelPricing(channel.Id)
	require.NoError(t, err)
	for _, row := range rows {
		if row.ModelName != "hidden-a" {
			continue
		}
		assert.NotEqual(t, model.ChannelPricingStatusConfigured, row.PricingStatus)
		assert.Empty(t, row.InternalPricing, "hidden model must not keep an auto-derived sale price")
	}
}

// UterRoute owns a dedicated isolated snapshot/version writer. The manual
// endpoint persists the catalogue as an auditable snapshot before attempting
// the version commit, and a failed price commit must not activate a new
// version. This is the restore of the dedicated path, not the retired
// shared-engine behavior.
func TestSyncUterRouteUpstreamPersistsDedicatedSnapshot(t *testing.T) {
	db := setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)

	createBody := fmt.Sprintf(`{"type":%d,"name":"no snapshot guard","base_url":%q,"key":"sk-test","models":"billable-a","group":"default"}`,
		constant.ChannelTypeUterRoute, upstream)
	created := postJSON(t, CreateChannelDraft, "/api/channel/draft", createBody)
	require.Equal(t, http.StatusOK, created.Code, created.Body.String())
	var draft struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(created.Body.Bytes(), &draft))
	require.Positive(t, draft.Data.ID)

	first := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync",
		fmt.Sprintf(`{"channel_id":%d}`, draft.Data.ID))
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	require.Contains(t, first.Body.String(), `"success":true`)
	snapshot := service.LoadUterRouteUpstreamSnapshot()
	require.NotNil(t, snapshot, "dedicated sync must persist its isolated snapshot")
	require.Equal(t, "uterroute", snapshot.ProviderID)
	require.Equal(t, "flow-v1", snapshot.PricingVersion)
	activeVersion, err := service.CaptureUterRoutePricingBase(draft.Data.ID)
	require.NoError(t, err)
	require.Equal(t, "flow-v1", activeVersion)

	// A failed price version commit must not activate the later catalogue
	// version, even though the snapshot is still retained for audit.
	secondURL := newFlowUpstreamWithFixture(t, strings.ReplaceAll(flowPricingFixture, "flow-v1", "flow-v2"))
	setUterRouteFlowOption(t, secondURL)
	require.NoError(t, db.Model(&model.Channel{}).Where("id = ?", draft.Data.ID).Update("base_url", secondURL).Error)
	model.WaitCacheSyncForTest()
	require.NoError(t, db.Migrator().DropTable(&model.ChannelModelPricing{}))

	second := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync",
		fmt.Sprintf(`{"channel_id":%d}`, draft.Data.ID))
	require.NotContains(t, second.Body.String(), `"success":true`)
	failedSnapshot := service.LoadUterRouteUpstreamSnapshot()
	require.NotNil(t, failedSnapshot)
	require.Equal(t, "flow-v2", failedSnapshot.PricingVersion)
	activeVersion, err = service.CaptureUterRoutePricingBase(draft.Data.ID)
	require.NoError(t, err)
	require.NotEqual(t, "flow-v2", activeVersion, "failed version commit must not activate the new catalogue version")
}

func TestUterRouteCreateFlow_StepByStep(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)

	// Configure the Uter Route endpoint so host detection and sync both accept
	// the mock server as the authoritative directory.
	setUterRouteFlowOption(t, upstream)

	// Step 1: create the disabled draft channel (type 65 = Uter Route).
	baseURL := upstream
	createBody := fmt.Sprintf(`{"type":%d,"name":"uterroute flow","base_url":%q,"key":"sk-test","models":"","group":"default"}`,
		constant.ChannelTypeUterRoute, baseURL)
	rec := postJSON(t, CreateChannelDraft, "/api/channel/draft", createBody)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var created struct {
		Success bool `json:"success"`
		Data    struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &created))
	require.True(t, created.Success, rec.Body.String())
	require.Positive(t, created.Data.ID)
	channelID := created.Data.ID

	channel, err := model.GetChannelById(channelID, true)
	require.NoError(t, err)
	require.NotNil(t, channel)
	assert.Equal(t, 0, channel.Status, "draft must start disabled")
	assert.True(t, channel.GetOtherSettings().Draft, "draft flag must be set")

	// Step 2: sync the catalogue into this channel. Note channelModels is empty
	// (models not chosen yet) so UterRouteChannelPricingRecords writes the full
	// directory -- this is the exact condition that can poison the publish gate.
	syncBody := fmt.Sprintf(`{"channel_id":%d,"base_url":%q}`, channelID, baseURL)
	syncRec := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync", syncBody)
	require.Equal(t, http.StatusOK, syncRec.Code, syncRec.Body.String())
	var synced struct {
		Success bool `json:"success"`
		Data    struct {
			ChannelPricingWritten int `json:"channel_pricing_written"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(syncRec.Body.Bytes(), &synced))
	require.True(t, synced.Success, syncRec.Body.String())
	t.Logf("create step 2: wrote %d channel pricing rows for draft %d", synced.Data.ChannelPricingWritten, channelID)

	rows, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.NotEmpty(t, rows, "catalogue sync must write channel pricing rows")
	statuses := map[string]int{}
	for _, row := range rows {
		statuses[row.PricingStatus]++
	}
	t.Logf("create step 2 statuses: %#v", statuses)

	// Step 3: fetch the model list -- must come from the pricing catalogue and
	// contain both models (hidden/vendor-less filtering aside).
	ch, err := model.GetChannelById(channelID, true)
	require.NoError(t, err)
	modelIDs, err := fetchChannelUpstreamModelIDs(ch)
	require.NoError(t, err)
	assert.Contains(t, modelIDs, "billable-a")
	assert.Contains(t, modelIDs, "review-only-a")

	// Step 4: the operator picks only the billable model and saves the draft,
	// then publishes. The publish gate currently inspects ALL pricing rows of
	// the channel, including the review-only row that was never selected.
	updateField := model.Channel{}
	require.NoError(t, model.DB.Model(&model.Channel{}).Where("id = ?", channelID).Update("models", "billable-a").Error)
	_ = updateField

	pubRec := postJSONWithParams(t, PublishChannelDraft,
		fmt.Sprintf("/api/channel/draft/%d/publish", channelID), `{}`,
		gin.Params{{Key: "id", Value: fmt.Sprintf("%d", channelID)}})
	require.Equal(t, http.StatusOK, pubRec.Code, pubRec.Body.String())
	var published struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(pubRec.Body.Bytes(), &published))
	t.Logf("create step 4 publish: success=%v message=%q", published.Success, published.Message)
	// This assertion documents the intended contract: a channel configured with
	// a billable model must be publishable.
	assert.True(t, published.Success, "publishing a channel whose selected model is billable must succeed; got: %s", pubRec.Body.String())

	// 发布幂等：带同一个 Idempotency-Key 的重复最终保存必须返回同一个结果，
	// 不得重复触发发布副作用（abilities 重建 / 监控 enrolment / 告警）。
	publishWithKey := func(key string) string {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost,
			fmt.Sprintf("/api/channel/draft/%d/publish", channelID), strings.NewReader(`{}`))
		ctx.Request.Header.Set("Content-Type", "application/json")
		ctx.Request.Header.Set("Idempotency-Key", key)
		ctx.Params = gin.Params{{Key: "id", Value: fmt.Sprintf("%d", channelID)}}
		PublishChannelDraft(ctx)
		return recorder.Body.String()
	}
	firstReplay := publishWithKey("flow-publish-key")
	assert.Contains(t, firstReplay, `"already_published":true`)
	secondReplay := publishWithKey("flow-publish-key")
	assert.Contains(t, secondReplay, `"idempotent_replay":true`,
		"a repeated final save must return the cached publish result")
}

// TestUterRouteEditFlow_StepByStep walks the edit pipeline: load an existing
// channel, switch discount group, re-sync the catalogue and verify that a
// manually configured sale price survives the re-sync.
func TestUterRouteEditFlow_MappingChangeMaterializesAliasPricing(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)

	ch := model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "mapping edit",
		Status: common.ChannelStatusEnabled, BaseURL: ptrStr(upstream),
		Key: "sk-test", Models: "billable-a", Group: "default",
	}
	require.NoError(t, model.DB.Create(&ch).Error)

	f64 := func(v float64) *float64 { return &v }
	encoded, err := common.Marshal(model.ChannelInternalPricing{
		Mode:                model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  model.MoneyFromFloatPtr(f64(1)),
		OutputUSDPerMillion: model.MoneyFromFloatPtr(f64(2)),
		Source:              "manual",
	})
	require.NoError(t, err)
	require.NoError(t, model.DB.Create(&model.ChannelModelPricing{
		ChannelId: ch.Id, Provider: "uterroute", ModelName: "billable-a",
		NormalizedPricing: `{"currency":"USD","unit":"per_1m_token","discount_ratio":0.8}`,
		InternalPricing:   string(encoded),
		PricingStatus:     model.ChannelPricingStatusConfigured,
		PricingOwner:      model.ChannelPricingOwnerOperator,
	}).Error)

	body := fmt.Sprintf(
		`{"id":%d,"type":%d,"name":"mapping edit","key":"sk-test","base_url":%q,"models":"alias-a","model_mapping":"{\"alias-a\":\"billable-a\"}","group":"default"}`,
		ch.Id, constant.ChannelTypeUterRoute, upstream,
	)
	rec := postJSON(t, UpdateChannel, "/api/channel", body)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rows, err := model.ListChannelModelPricing(ch.Id)
	require.NoError(t, err)
	var aliasPriced bool
	for _, row := range rows {
		if row.ModelName == "alias-a" {
			aliasPriced = true
		}
	}
	require.True(t, aliasPriced, "editing model_mapping must materialize a price for the new request alias")
}

func TestUterRouteEditFlow_StepByStep(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)

	setUterRouteFlowOption(t, upstream)

	// Step 1: an already-published channel with a selected billable model.
	ch := model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "edit flow",
		Status: common.ChannelStatusEnabled, BaseURL: ptrStr(upstream),
		Key: "sk-test", Models: "billable-a", Group: "default",
	}
	require.NoError(t, model.DB.Create(&ch).Error)
	channelID := ch.Id

	// Step 2: switch the discount group through the sync endpoint.
	syncBody := fmt.Sprintf(`{"channel_id":%d,"base_url":%q,"discount_group":"vip"}`, channelID, upstream)
	syncRec := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync", syncBody)
	require.Equal(t, http.StatusOK, syncRec.Code, syncRec.Body.String())
	var synced struct {
		Success bool `json:"success"`
		Data    struct {
			DiscountGroup string `json:"discount_group"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(syncRec.Body.Bytes(), &synced))
	require.True(t, synced.Success, syncRec.Body.String())
	assert.Equal(t, "vip", synced.Data.DiscountGroup, "edit discount-group switch must persist")
	assert.Equal(t, "vip", service.GetGenericUpstreamBillingGroup(channelID),
		"the dedicated Uter Route writer commits the group with the price rows")

	// Step 3: set an operator (manual) sale price, then re-sync. The manual
	// price must survive because only auto-derived prices are replaceable.
	rows, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	require.NoError(t, model.DB.Model(&model.ChannelModelPricing{}).
		Where("id = ?", rows[0].Id).
		Updates(map[string]any{
			"internal_pricing": `{"source":"manual","mode":"per_1m_token","input_usd_per_million":9,"updated_at":1}`,
			"pricing_status":   model.ChannelPricingStatusConfigured,
		}).Error)

	syncRec2 := postJSON(t, SyncUterRouteUpstream, "/api/upstream/uterroute/sync", syncBody)
	require.Equal(t, http.StatusOK, syncRec2.Code, syncRec2.Body.String())

	rowsAfter, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	var preserved bool
	for _, row := range rowsAfter {
		if row.ModelName == rows[0].ModelName {
			preserved = strings.Contains(row.InternalPricing, `"source":"manual"`)
			t.Logf("edit step 3 %s internal pricing after re-sync: %s", row.ModelName, row.InternalPricing)
		}
	}
	assert.True(t, preserved, "operator sale price must survive a catalogue re-sync")
}

func TestApplyUterRouteEditPriceGuardDisablesWhenPricingLookupFails(t *testing.T) {
	db := setupUterRouteFlowTestDB(t)
	channel := model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "guard failure",
		Status: common.ChannelStatusEnabled, BaseURL: ptrStr("https://route.example"),
		Key: "sk-test", Models: "billable-a", Group: "default",
	}
	require.NoError(t, db.Create(&channel).Error)
	ability := model.Ability{
		Group: "default", Model: "billable-a", ChannelId: channel.Id, Enabled: true,
	}
	require.NoError(t, db.Create(&ability).Error)

	// Force the pricing-row lookup to fail. Both independent routing controls
	// must still be attempted before the error is returned to the edit handler.
	require.NoError(t, db.Migrator().DropTable(&model.ChannelModelPricing{}))
	err := applyUterRouteEditPriceGuard(channel.Id, uterRouteIdentityChangeReason)
	require.Error(t, err, "the failed pricing lookup must remain visible to the caller")

	var saved model.Channel
	require.NoError(t, db.First(&saved, channel.Id).Error)
	assert.Equal(t, common.ChannelStatusUnknown, saved.Status,
		"channel must be parked even when pricing lookup fails")

	var savedAbility model.Ability
	require.NoError(t, db.Where("channel_id = ? AND model = ?", channel.Id, "billable-a").First(&savedAbility).Error)
	assert.False(t, savedAbility.Enabled,
		"ability must be disabled even when pricing lookup fails")
}

func ptrStr(s string) *string { return &s }
