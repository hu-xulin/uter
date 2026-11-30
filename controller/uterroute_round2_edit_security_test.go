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

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// postJSONAsRoot sends an edit request with the sensitive-write permission a
// real administrator must have. Without it the handler rejects the request
// before any pricing logic runs, which would make the assertions vacuously
// green.
func postJSONAsRoot(t *testing.T, handler gin.HandlerFunc, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Set("id", 1)
	ctx.Set("role", int(common.RoleRootUser))
	ctx.Request = httptest.NewRequest(http.MethodPut, path, bytes.NewBufferString(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	handler(ctx)
	return recorder
}

// round2SeedUterRouteChannel creates a published type-65 channel with one
// configured operator price, which is the state an operator edits in the UI.
func round2SeedUterRouteChannel(t *testing.T, upstream, provider string) *model.Channel {
	t.Helper()
	ch := model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "round2 edit",
		Status: common.ChannelStatusEnabled, BaseURL: ptrStr(upstream),
		Key: "sk-test", Models: "billable-a", Group: "default",
	}
	require.NoError(t, model.DB.Create(&ch).Error)
	require.NoError(t, model.DB.Create(&model.ChannelModelPricing{
		ChannelId:         ch.Id,
		Provider:          provider,
		ModelProvider:     provider,
		ModelName:         "billable-a",
		Currency:          "USD",
		NormalizedPricing: `{"currency":"USD","unit":"per_1m_token","source":"uterroute"}`,
		InternalPricing:   `{"source":"manual","mode":"per_1m_token","input_usd_per_million":1,"output_usd_per_million":2}`,
		PricingStatus:     model.ChannelPricingStatusConfigured,
		PricingOwner:      model.ChannelPricingOwnerOperator,
	}).Error)
	return &ch
}

func round2NormalizedView(t *testing.T, row model.ChannelModelPricing) model.ChannelOfficialPricing {
	t.Helper()
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(row.NormalizedPricing, &view))
	return view
}

// R2-01a: changing the upstream address changes the supplier identity. Old
// purchase prices must not stay billable under the new supplier.
func TestRound2UterRouteBaseURLChangeInvalidatesOldPricing(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)
	ch := round2SeedUterRouteChannel(t, upstream, "uterroute")

	body := fmt.Sprintf(
		`{"id":%d,"type":%d,"name":"round2 edit","key":"sk-test","base_url":"https://other-upstream.example.com","models":"billable-a","group":"default"}`,
		ch.Id, constant.ChannelTypeUterRoute,
	)
	rec := postJSONAsRoot(t, UpdateChannel, "/api/channel", body)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	updated, err := model.GetChannelById(ch.Id, true)
	require.NoError(t, err)
	assert.NotEqual(t, common.ChannelStatusEnabled, updated.Status,
		"a changed upstream identity must suspend automatic billing until re-verified")

	rows, err := model.ListChannelModelPricing(ch.Id)
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	view := round2NormalizedView(t, rows[0])
	assert.True(t, view.NeedsReview,
		"the previous supplier's purchase price must enter review, not remain billable")
	assert.Contains(t, view.ReviewReasons, "UPTER_ROUTE_UPSTREAM_IDENTITY_CHANGED")
}

// R2-01b: replacing only the key of the same upstream must keep the existing
// price and must not disable the channel; it only re-verifies authorization.
func TestRound2UterRouteKeyOnlyChangeKeepsPricing(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)
	ch := round2SeedUterRouteChannel(t, upstream, "uterroute")

	body := fmt.Sprintf(
		`{"id":%d,"type":%d,"name":"round2 edit","key":"sk-rotated","base_url":%q,"models":"billable-a","group":"default"}`,
		ch.Id, constant.ChannelTypeUterRoute, upstream,
	)
	rec := postJSONAsRoot(t, UpdateChannel, "/api/channel", body)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	updated, err := model.GetChannelById(ch.Id, true)
	require.NoError(t, err)
	assert.Equal(t, common.ChannelStatusEnabled, updated.Status,
		"a key rotation on the same upstream must not suspend billing")

	rows, err := model.ListChannelModelPricing(ch.Id)
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	view := round2NormalizedView(t, rows[0])
	assert.False(t, view.NeedsReview,
		"credential rotation is not a supplier change and must not invalidate price")
	assert.Contains(t, rows[0].InternalPricing, `"source":"manual"`,
		"the operator price must survive a key rotation")
}

// R2-01c: a row from a different provider must never be inherited just because
// the model name matches a redirect alias target.
func TestRound2UterRouteAliasInheritanceRejectsForeignProvider(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)
	ch := model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "cross provider",
		Status: common.ChannelStatusEnabled, BaseURL: ptrStr(upstream),
		Key: "sk-test", Models: "alias-a",
		ModelMapping: ptrStr(`{"alias-a":"shared-model"}`), Group: "default",
	}
	require.NoError(t, model.DB.Create(&ch).Error)
	require.NoError(t, model.DB.Create(&model.ChannelModelPricing{
		ChannelId:         ch.Id,
		Provider:          "openai",
		ModelProvider:     "openai",
		ModelName:         "shared-model",
		Currency:          "USD",
		NormalizedPricing: `{"currency":"USD","unit":"per_1m_token","source":"openai"}`,
		InternalPricing:   `{"source":"manual","mode":"per_1m_token","input_usd_per_million":9,"output_usd_per_million":10}`,
		PricingStatus:     model.ChannelPricingStatusConfigured,
		PricingOwner:      model.ChannelPricingOwnerOperator,
	}).Error)

	created, unresolved, err := service.EnsureRedirectAliasPricing(ch.Id)
	require.NoError(t, err)
	assert.Zero(t, created,
		"same model name from another provider must not be inherited as a Uter Route price")
	assert.Contains(t, unresolved, "alias-a",
		"the unpriced alias must stay unresolved so the publish gate fails closed")
}
