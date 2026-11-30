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

func round2SetCatalogSnapshot(t *testing.T, fetchedAt time.Time, models []service.UpstreamModelRecord, excluded []string) {
	t.Helper()
	raw, err := common.Marshal(service.UpstreamSnapshot{
		ProviderID:     "uterroute",
		FetchedAt:      fetchedAt,
		PricingVersion: "v1",
		SourceEndpoint: "https://uter.example.com",
		Models:         models,
		ExcludedModels: excluded,
	})
	require.NoError(t, err)
	common.OptionMapRWMutex.Lock()
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	previous, existed := common.OptionMap[service.UterRouteUpstreamSnapshotKey]
	common.OptionMap[service.UterRouteUpstreamSnapshotKey] = string(raw)
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		if existed {
			common.OptionMap[service.UterRouteUpstreamSnapshotKey] = previous
		} else {
			delete(common.OptionMap, service.UterRouteUpstreamSnapshotKey)
		}
		common.OptionMapRWMutex.Unlock()
	})
}

func round2SeedCatalogDraft(t *testing.T, served, upstreamID string) *model.Channel {
	t.Helper()
	settings, err := common.Marshal(dto.ChannelOtherSettings{
		Draft: true, PricingMode: dto.ChannelPricingModeScopedPending,
	})
	require.NoError(t, err)
	mapping, err := common.Marshal(map[string]string{served: upstreamID})
	require.NoError(t, err)
	ch := model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "catalog gate draft", Status: 0,
		BaseURL: ptrStr("https://uter.example.com"), Key: "sk-audit",
		Models: served, ModelMapping: ptrStr(string(mapping)), Group: "default",
		OtherSettings: string(settings),
	}
	require.NoError(t, model.InsertDraftChannel(&ch))
	require.NoError(t, model.DB.Model(&model.Channel{}).Where("id = ?", ch.Id).
		Update("status", 0).Error)
	perCall := 1.0
	encoded, err := common.Marshal(model.ChannelInternalPricing{
		Mode: model.ChannelPricingModePerCall, PerCallUSD: model.MoneyFromFloatPtr(&perCall),
		Source: "manual",
	})
	require.NoError(t, err)
	require.NoError(t, model.DB.Create(&model.ChannelModelPricing{
		ChannelId: ch.Id, Provider: "uterroute", ModelProvider: "uterroute",
		ModelName: served, InternalPricing: string(encoded),
		PricingStatus: model.ChannelPricingStatusConfigured, PricingVersion: "v1",
	}).Error)
	return &ch
}

func round2PublishDraft(id int) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost,
		fmt.Sprintf("/api/channel/draft/%d/publish", id), bytes.NewBufferString(`{}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "id", Value: fmt.Sprintf("%d", id)}}
	PublishChannelDraft(ctx)
	return recorder
}

type round2PublishPayload struct {
	Success bool   `json:"success"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func round2DecodePublish(t *testing.T, rec *httptest.ResponseRecorder) round2PublishPayload {
	t.Helper()
	var payload round2PublishPayload
	require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &payload), rec.Body.String())
	return payload
}

// R2-02a: an upstream model explicitly hidden from its pricing page is a real
// delist. Publishing must refuse instead of serving an unpriced alias.
func TestRound2PublishDraftRejectsDelistedUpstreamModel(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	ch := round2SeedCatalogDraft(t, "alias-a", "upstream-a")
	round2SetCatalogSnapshot(t, time.Now(),
		[]service.UpstreamModelRecord{{UpstreamModelID: "upstream-a", ModelName: "upstream-a"}},
		[]string{"upstream-a"})

	payload := round2DecodePublish(t, round2PublishDraft(ch.Id))

	assert.False(t, payload.Success, "an explicitly delisted model must block publishing")
	assert.Equal(t, "CHANNEL_DRAFT_UPSTREAM_MODEL_DELISTED", payload.Code)
	stored, err := model.GetChannelById(ch.Id, true)
	require.NoError(t, err)
	assert.Zero(t, stored.Status, "a rejected draft must stay disabled")
}

// R2-02b positive control: a request alias is safe when its chain tail is a
// live catalogue member. Publishing must not require the alias itself to be
// listed upstream.
func TestRound2PublishDraftAllowsMappedRequestAlias(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	ch := round2SeedCatalogDraft(t, "alias-a", "upstream-a")
	round2SetCatalogSnapshot(t, time.Now(),
		[]service.UpstreamModelRecord{{UpstreamModelID: "upstream-a", ModelName: "upstream-a"}}, nil)

	payload := round2DecodePublish(t, round2PublishDraft(ch.Id))

	assert.True(t, payload.Success, "a mapped alias to a live upstream model must publish: %s", payload.Message)
}

// R2-02c: an expired catalogue is not proof of a delist. The model stays
// selectable but its price must be parked in review and publishing blocked.
func TestRound2PublishDraftParksStaleCatalogInReview(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	ch := round2SeedCatalogDraft(t, "alias-a", "upstream-a")
	round2SetCatalogSnapshot(t, time.Now().Add(-72*time.Hour),
		[]service.UpstreamModelRecord{{UpstreamModelID: "upstream-a", ModelName: "upstream-a"}}, nil)

	payload := round2DecodePublish(t, round2PublishDraft(ch.Id))

	assert.False(t, payload.Success, "a stale catalogue must block publishing")
	assert.Equal(t, "CHANNEL_DRAFT_CATALOG_UNCONFIRMED", payload.Code)
	rows, err := model.ListChannelModelPricing(ch.Id)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, model.ChannelPricingStatusNeedsReview, rows[0].PricingStatus,
		"an unconfirmed model must enter needs_review, not be treated as delisted")
}
