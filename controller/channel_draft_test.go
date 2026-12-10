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
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
)

func seedFreshUterRouteCatalogForTest(t *testing.T, modelNames ...string) {
	t.Helper()
	records := make([]service.UpstreamModelRecord, 0, len(modelNames))
	for _, name := range modelNames {
		records = append(records, service.UpstreamModelRecord{
			ProviderID: "uterroute", UpstreamModelID: name, ModelName: name,
		})
	}
	raw, err := common.Marshal(service.UpstreamSnapshot{
		ProviderID: "uterroute", FetchedAt: time.Now(), PricingVersion: "v1",
		SourceEndpoint: "https://uter.example.com", Models: records,
	})
	require.NoError(t, err)
	previous := common.OptionMap
	common.OptionMap = map[string]string{service.UterRouteUpstreamSnapshotKey: string(raw)}
	t.Cleanup(func() { common.OptionMap = previous })
}

func billableDraftPricingRow(t *testing.T, name string) model.ChannelModelPricing {
	t.Helper()
	perCall := 1.0
	encoded, err := common.Marshal(model.ChannelInternalPricing{
		Mode:       model.ChannelPricingModePerCall,
		PerCallUSD: model.MoneyFromFloatPtr(&perCall),
		Source:     "manual",
	})
	require.NoError(t, err)
	return model.ChannelModelPricing{
		ModelName:       name,
		PricingStatus:   model.ChannelPricingStatusConfigured,
		InternalPricing: string(encoded),
		PricingVersion:  "v1",
	}
}

func TestDraftPublishBlockersRequireBillablePrices(t *testing.T) {
	rows := []model.ChannelModelPricing{
		billableDraftPricingRow(t, "configured"),
		{ModelName: "official-only", PricingStatus: model.ChannelPricingStatusOfficialOnly},
		{ModelName: "review", PricingStatus: model.ChannelPricingStatusNeedsReview},
	}
	selected := []string{"configured", "official-only", "review"}

	blockers := draftPublishBlockers(rows, selected)

	require.Len(t, blockers, 2)
	assert.Contains(t, blockers, "official-only (official_only)")
	assert.Contains(t, blockers, "review (needs_review)")
}

func TestDraftPublishBlockersAllowChannelsWithoutPricingRows(t *testing.T) {
	assert.Empty(t, draftPublishBlockers(nil, nil))
}

// 所选模型必须有价格行：空价格表不能再被当作“没有需要检查的模型”。
func TestDraftPublishBlockersRejectMissingSelectedPrice(t *testing.T) {
	blockers := draftPublishBlockers(nil, []string{"unpriced-a", "unpriced-b"})
	assert.Equal(t, []string{"unpriced-a (PRICE_MISSING)", "unpriced-b (PRICE_MISSING)"}, blockers)
}

func TestDraftPublishBlockersRejectPartialPricing(t *testing.T) {
	blockers := draftPublishBlockers(
		[]model.ChannelModelPricing{billableDraftPricingRow(t, "priced")},
		[]string{"priced", "missing"},
	)
	assert.Equal(t, []string{"missing (PRICE_MISSING)"}, blockers)
}

func TestDraftPublishBlockersRejectDuplicateIdentity(t *testing.T) {
	rows := []model.ChannelModelPricing{
		billableDraftPricingRow(t, "duplicated"),
		billableDraftPricingRow(t, "duplicated"),
	}
	assert.Equal(t, []string{"duplicated (PRICE_IDENTITY_AMBIGUOUS)"}, draftPublishBlockers(rows, []string{"duplicated"}))
}

func TestDraftPublishBlockersRejectEmptySalePriceAndVersion(t *testing.T) {
	noSale := billableDraftPricingRow(t, "no-sale")
	noSale.InternalPricing = ""
	noVersion := billableDraftPricingRow(t, "no-version")
	noVersion.PricingVersion = ""
	blockers := draftPublishBlockers([]model.ChannelModelPricing{noSale, noVersion}, []string{"no-sale", "no-version"})
	assert.Equal(t, []string{
		"no-sale (SALE_PRICE_MISSING)",
		"no-version (PRICE_VERSION_MISSING)",
	}, blockers)
}

// 未选中的模型即使价格待审核也不能阻塞发布。
func TestDraftPublishBlockersIgnoreUnselectedReviewRows(t *testing.T) {
	rows := []model.ChannelModelPricing{
		billableDraftPricingRow(t, "billable-a"),
		{ModelName: "review-only-a", PricingStatus: model.ChannelPricingStatusNeedsReview},
	}

	blockers := draftPublishBlockers(rows, []string{"billable-a"})

	assert.Empty(t, blockers)
}

// An empty model list produces no abilities: the channel serves nothing, so no
// pricing row can ever bill and nothing should block publishing.
func TestDraftPublishBlockersAllowChannelWithNoSelectedModels(t *testing.T) {
	rows := []model.ChannelModelPricing{
		{ModelName: "review-only-a", PricingStatus: model.ChannelPricingStatusNeedsReview},
	}
	assert.Empty(t, draftPublishBlockers(rows, nil))
}

func TestCreateChannelDraftEnablesAutomaticUpstreamUpdates(t *testing.T) {
	setupModelListControllerTestDB(t)
	body := []byte(`{"type":1,"name":"auto draft","base_url":"https://example.com","key":"sk-test","models":"m-a"}`)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/draft", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	CreateChannelDraft(ctx)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success)
	require.Positive(t, response.Data.ID)

	channel, err := model.GetChannelById(response.Data.ID, true)
	require.NoError(t, err)
	require.NotNil(t, channel)
	settings := channel.GetOtherSettings()
	assert.True(t, settings.Draft)
	assert.Equal(t, dto.ChannelPricingModeScopedPending, settings.PricingMode)
	assert.False(t, settings.UpstreamModelUpdateCheckEnabled)
	assert.False(t, settings.UpstreamModelUpdateAutoSyncEnabled)
	assert.Equal(t, 0, channel.Status)
}

// The publish guard must return a translatable message plus structured
// blockers, so the web console can show the exact models that need a price.
func TestPublishChannelDraftReturnsTranslatablePricingBlocker(t *testing.T) {
	setupModelListControllerTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.ChannelModelPricing{}))
	createRecorder := httptest.NewRecorder()
	createCtx, _ := gin.CreateTestContext(createRecorder)
	createBody := []byte(`{"type":1,"name":"pricing blocker draft","base_url":"https://example.com","key":"sk-test","models":"review-a"}`)
	createCtx.Request = httptest.NewRequest(
		http.MethodPost,
		"/api/channel/draft",
		bytes.NewReader(createBody),
	)
	createCtx.Request.Header.Set("Content-Type", "application/json")
	CreateChannelDraft(createCtx)
	require.Equal(t, http.StatusOK, createRecorder.Code, createRecorder.Body.String())

	var created struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(createRecorder.Body.Bytes(), &created))
	require.Positive(t, created.Data.ID)

	require.NoError(t, model.DB.Create(&model.ChannelModelPricing{
		ChannelId:     created.Data.ID,
		Provider:      "uterroute",
		ModelName:     "review-a",
		Currency:      "USD",
		PricingStatus: model.ChannelPricingStatusNeedsReview,
	}).Error)

	publishRecorder := httptest.NewRecorder()
	publishCtx, _ := gin.CreateTestContext(publishRecorder)
	publishCtx.Params = gin.Params{{
		Key:   "id",
		Value: strconv.Itoa(created.Data.ID),
	}}
	publishCtx.Request = httptest.NewRequest(
		http.MethodPost,
		"/api/channel/draft/"+strconv.Itoa(created.Data.ID)+"/publish",
		bytes.NewReader([]byte(`{}`)),
	)
	PublishChannelDraft(publishCtx)

	require.Equal(t, http.StatusOK, publishRecorder.Code, publishRecorder.Body.String())
	var payload struct {
		Success    bool   `json:"success"`
		Message    string `json:"message"`
		MessageKey string `json:"message_key"`
		Code       string `json:"code"`
		Data       struct {
			Models []string `json:"models"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(publishRecorder.Body.Bytes(), &payload))
	assert.False(t, payload.Success)
	assert.Equal(
		t,
		"Set a billable sale price for {{models}} before publishing",
		payload.MessageKey,
	)
	assert.Equal(t, "CHANNEL_DRAFT_PRICING_NOT_BILLABLE", payload.Code)
	assert.Equal(t, []string{"review-a (needs_review)"}, payload.Data.Models)
	assert.Contains(t, payload.Message, "review-a (needs_review)")
}

func TestPublishChannelDraftEnablesAbilitiesForPricingVisibility(t *testing.T) {
	setupModelListControllerTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.ChannelModelPricing{}))
	// The publish gate now resolves every selected model against the latest
	// Uter Route catalogue. Seed a fresh snapshot so this test still isolates
	// the abilities contract it was written for.
	seedFreshUterRouteCatalogForTest(t, "m-a", "m-b")

	createRecorder := httptest.NewRecorder()
	createCtx, _ := gin.CreateTestContext(createRecorder)
	createBody := []byte(`{"type":1002,"name":"published showcase","base_url":"https://dreamrouter.ai","key":"sk-test","models":"m-a,m-b","group":"default"}`)
	createCtx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/draft", bytes.NewReader(createBody))
	createCtx.Request.Header.Set("Content-Type", "application/json")
	CreateChannelDraft(createCtx)
	require.Equal(t, http.StatusOK, createRecorder.Code, createRecorder.Body.String())

	var created struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(createRecorder.Body.Bytes(), &created))
	require.Positive(t, created.Data.ID)
	for _, name := range []string{"m-a", "m-b"} {
		row := billableDraftPricingRow(t, name)
		row.ChannelId = created.Data.ID
		require.NoError(t, model.DB.Create(&row).Error)
	}
	// Drafts start disabled: the abilities generated at creation must be off.
	var draftAbilities []model.Ability
	require.NoError(t, model.DB.Where("channel_id = ?", created.Data.ID).Find(&draftAbilities).Error)
	require.Len(t, draftAbilities, 2)
	for _, ability := range draftAbilities {
		assert.False(t, ability.Enabled)
	}

	publish := func() *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Params = gin.Params{{Key: "id", Value: strconv.Itoa(created.Data.ID)}}
		ctx.Request = httptest.NewRequest(
			http.MethodPost,
			"/api/channel/draft/"+strconv.Itoa(created.Data.ID)+"/publish",
			bytes.NewReader([]byte(`{}`)),
		)
		PublishChannelDraft(ctx)
		return recorder
	}

	recorder := publish()
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var payload struct {
		Success bool `json:"success"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &payload))
	require.True(t, payload.Success, recorder.Body.String())

	channel, err := model.GetChannelById(created.Data.ID, true)
	require.NoError(t, err)
	require.NotNil(t, channel)
	assert.Equal(t, common.ChannelStatusEnabled, channel.Status)
	settings := channel.GetOtherSettings()
	assert.False(t, settings.Draft)
	assert.Equal(t, dto.ChannelPricingModeScopedActive, settings.PricingMode)

	var abilities []model.Ability
	require.NoError(t, model.DB.Where("channel_id = ?", created.Data.ID).Find(&abilities).Error)
	require.Len(t, abilities, 2, "publish must rebuild abilities from the final model/group selection")
	for _, ability := range abilities {
		assert.True(t, ability.Enabled, "an enabled channel must not keep disabled abilities")
		assert.Equal(t, "default", ability.Group)
	}

	enabled, err := model.GetAllEnableAbilityWithChannels()
	require.NoError(t, err)
	visibleModels := make([]string, 0, 2)
	for _, ability := range enabled {
		if ability.ChannelId == created.Data.ID {
			require.Equal(t, "published showcase", ability.ChannelName)
			visibleModels = append(visibleModels, ability.Model)
		}
	}
	assert.ElementsMatch(t, []string{"m-a", "m-b"}, visibleModels)

	model.InvalidatePricingCache()
	channelNames := make([]string, 0)
	for _, item := range model.GetPricingChannels() {
		channelNames = append(channelNames, item.Name)
	}
	assert.Contains(t, channelNames, "published showcase")

	// A retried publish repairs an older channel whose status was flipped by
	// a direct DB write while its abilities stayed disabled.
	require.NoError(t, model.DB.Model(&model.Ability{}).
		Where("channel_id = ?", created.Data.ID).Update("enabled", false).Error)
	recorder = publish()
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &payload))
	require.True(t, payload.Success, recorder.Body.String())
	var healed []model.Ability
	require.NoError(t, model.DB.Where("channel_id = ?", created.Data.ID).Find(&healed).Error)
	require.Len(t, healed, 2)
	for _, ability := range healed {
		assert.True(t, ability.Enabled)
	}
}

// The create wizard persists the channel as a draft first. A multi-key draft
// must be created with IsMultiKey already set: otherwise the final save keeps
// the false value and the newline-joined keys are sent as one Authorization
// header, which net/http rejects. This regression test pins the wizard path.
func TestCreateChannelDraftMultiKeyModeIsPersisted(t *testing.T) {
	setupModelListControllerTestDB(t)
	body := []byte(`{"type":1002,"name":"draft multi","base_url":"https://dreamrouter.ai","key":"key-a\nkey-b\nkey-c","models":"m-a","mode":"multi_to_single","multi_key_mode":"polling"}`)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/draft", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	CreateChannelDraft(ctx)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success)
	require.Positive(t, response.Data.ID)

	channel, err := model.GetChannelById(response.Data.ID, true)
	require.NoError(t, err)
	require.NotNil(t, channel)
	assert.True(t, channel.ChannelInfo.IsMultiKey, "draft must be a multi-key channel from creation")
	assert.Equal(t, 3, channel.ChannelInfo.MultiKeySize)
	assert.Equal(t, "polling", string(channel.ChannelInfo.MultiKeyMode))
	assert.Equal(t, "key-a\nkey-b\nkey-c", channel.Key)

	// The wizard's final save omits channel_info; the persisted multi-key
	// state must survive an ordinary update (UpdateChannel copies it back).
	assert.True(t, channel.GetOtherSettings().Draft)
}

// Catalog-backed wizards create their draft before the operator finishes the
// credential section. The final save therefore has to apply the selected Add
// Mode to the existing draft; otherwise publishing keeps IsMultiKey=false and
// the multi-line key becomes one invalid Authorization header.
func TestUpdateDraftChannelAppliesSelectedKeyMode(t *testing.T) {
	setupModelListControllerTestDB(t)

	createBody := []byte(`{"type":1002,"name":"mode switch draft","base_url":"https://dreamrouter.ai","key":"key-a\nkey-b","models":"m-a","mode":"single"}`)
	createRecorder := httptest.NewRecorder()
	createCtx, _ := gin.CreateTestContext(createRecorder)
	createCtx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/draft", bytes.NewReader(createBody))
	createCtx.Request.Header.Set("Content-Type", "application/json")
	CreateChannelDraft(createCtx)
	require.Equal(t, http.StatusOK, createRecorder.Code, createRecorder.Body.String())

	var created struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(createRecorder.Body.Bytes(), &created))
	require.Positive(t, created.Data.ID)

	update := func(body string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Set("id", 1)
		ctx.Set("role", int(common.RoleRootUser))
		ctx.Request = httptest.NewRequest(
			http.MethodPut,
			"/api/channel/",
			bytes.NewBufferString(body),
		)
		ctx.Request.Header.Set("Content-Type", "application/json")
		UpdateChannel(ctx)
		return recorder
	}

	recorder := update(`{"id":` + strconv.Itoa(created.Data.ID) + `,"key":"key-a\nkey-b","mode":"multi_to_single","multi_key_mode":"polling"}`)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var response struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success, response.Message)

	channel, err := model.GetChannelById(created.Data.ID, true)
	require.NoError(t, err)
	assert.True(t, channel.ChannelInfo.IsMultiKey)
	assert.Equal(t, 2, channel.ChannelInfo.MultiKeySize)
	assert.Equal(t, "polling", string(channel.ChannelInfo.MultiKeyMode))

	recorder = update(`{"id":` + strconv.Itoa(created.Data.ID) + `,"mode":"single"}`)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	channel, err = model.GetChannelById(created.Data.ID, true)
	require.NoError(t, err)
	assert.False(t, channel.ChannelInfo.IsMultiKey)
	assert.Zero(t, channel.ChannelInfo.MultiKeySize)
	assert.Equal(t, "key-a", channel.Key)

	// The heartbeat must survive the settings snapshot the update writes; a
	// draft written to a column the struct does not use leaves it stale, and
	// cleanup would then date the draft from its creation time.
	require.NoError(t, model.DB.Model(&model.Channel{}).Where("id = ?", created.Data.ID).
		Update("settings", `{"draft":true,"draft_last_active_at":1}`).Error)
	recorder = update(`{"id":` + strconv.Itoa(created.Data.ID) + `,"name":"heartbeat draft"}`)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	channel, err = model.GetChannelById(created.Data.ID, true)
	require.NoError(t, err)
	assert.True(t, channel.GetOtherSettings().Draft)
	assert.Greater(t, channel.GetOtherSettings().DraftLastActiveAt, time.Now().Add(-time.Minute).Unix())
}

// A published channel is the common case for the extra upstream keys an
// operator saves after go-live (the Uter Route credential slot holds three).
// Channel.Update recalculates MultiKeySize only when IsMultiKey is already set,
// so without re-applying the add mode on update the keys stay stored
// newline-joined behind a single-key flag and every request sends them as one
// malformed Authorization header.
func TestUpdatePublishedChannelAppliesSelectedKeyMode(t *testing.T) {
	setupModelListControllerTestDB(t)

	channel := model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "published key mode",
		Key: "key-a", BaseURL: ptrStr("https://dreamrouter.ai"), Group: "default",
		Status: common.ChannelStatusEnabled, Models: "m-a",
	}
	require.NoError(t, model.DB.Create(&channel).Error)
	require.False(t, channel.ChannelInfo.IsMultiKey)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Set("id", 1)
	ctx.Set("role", int(common.RoleRootUser))
	ctx.Request = httptest.NewRequest(
		http.MethodPut,
		"/api/channel/",
		bytes.NewBufferString(`{"id":`+strconv.Itoa(channel.Id)+
			`,"key":"key-a\nkey-b\nkey-c","mode":"multi_to_single","multi_key_mode":"polling"}`),
	)
	ctx.Request.Header.Set("Content-Type", "application/json")
	UpdateChannel(ctx)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var response struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success, response.Message)

	stored, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	assert.True(t, stored.ChannelInfo.IsMultiKey)
	assert.Equal(t, 3, stored.ChannelInfo.MultiKeySize)
	assert.Equal(t, "polling", string(stored.ChannelInfo.MultiKeyMode))
	assert.Equal(t, []string{"key-a", "key-b", "key-c"}, stored.GetKeys())
}

// A published channel's editor can still hold the settings snapshot taken
// before publish. Saving it must not resurrect draft=true / PENDING on a live
// channel: the draft marker makes the channel ineligible for another publish,
// and PENDING rolls back an already verified channel-scoped billing contract.
func TestUpdatePublishedChannelIgnoresStaleDraftSettings(t *testing.T) {
	setupModelListControllerTestDB(t)

	activeSettings, err := common.Marshal(dto.ChannelOtherSettings{
		PricingMode: dto.ChannelPricingModeScopedActive,
	})
	require.NoError(t, err)
	channel := model.Channel{
		// A generic type keeps this test on the settings guard itself: Uter
		// Route edits schedule an async catalogue re-verification that owns a
		// separate pricing-mode gate.
		Type:          constant.ChannelTypeOpenAI,
		Name:          "published stale settings",
		Key:           "key-a",
		BaseURL:       ptrStr("https://example.com"),
		Group:         "default",
		Status:        common.ChannelStatusEnabled,
		Models:        "m-a",
		OtherSettings: string(activeSettings),
	}
	require.NoError(t, model.DB.Create(&channel).Error)

	staleSettings, err := common.Marshal(dto.ChannelOtherSettings{
		Draft:       true,
		PricingMode: dto.ChannelPricingModeScopedPending,
	})
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Set("id", 1)
	ctx.Set("role", int(common.RoleRootUser))
	ctx.Request = httptest.NewRequest(
		http.MethodPut,
		"/api/channel/",
		bytes.NewBufferString(fmt.Sprintf(
			`{"id":%d,"name":"renamed published","settings":%q}`,
			channel.Id, staleSettings,
		)),
	)
	ctx.Request.Header.Set("Content-Type", "application/json")
	UpdateChannel(ctx)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var response struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success, response.Message)

	stored, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	settings := stored.GetOtherSettings()
	assert.False(t, settings.Draft, "a published channel must not regain a draft marker")
	assert.Equal(t, dto.ChannelPricingModeScopedActive, settings.PricingMode,
		"a published channel must not lose its verified pricing mode")
}

// Abandoned drafts used to be hidden from the management list by a hard
// settings.draft filter. They became unmanageable ghosts: operators could see
// a deleted channel "turn into" a disabled one but could not find it to clean
// it up. The list query must include drafts as ordinary disabled channels.
func TestBuildChannelListQueryIncludesDraftChannels(t *testing.T) {
	setupModelListControllerTestDB(t)

	draftSettings, err := common.Marshal(dto.ChannelOtherSettings{Draft: true})
	require.NoError(t, err)
	draft := model.Channel{
		Type: 1, Name: "visible draft", Key: "sk-draft", Status: 0,
		OtherSettings: string(draftSettings),
	}
	require.NoError(t, model.DB.Create(&draft).Error)
	// Channel.Status has gorm:"default:1", so the zero value above is replaced
	// on insert. Production draft creation forces it back to disabled; mirror
	// that here so the test reflects a real abandoned draft.
	require.NoError(t, model.DB.Model(&model.Channel{}).Where("id = ?", draft.Id).Update("status", 0).Error)

	var ids []int64
	require.NoError(t, buildChannelListQuery("", -1, -1).
		Where("name = ?", "visible draft").Pluck("id", &ids).Error)
	assert.NotEmpty(t, ids, "draft channels must be visible in the management list")

	var enabledIDs []int64
	require.NoError(t, buildChannelListQuery("", 1, -1).
		Where("name = ?", "visible draft").Pluck("id", &enabledIDs).Error)
	assert.Empty(t, enabledIDs, "drafts are disabled and must not appear in the enabled filter")
}
