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
package helper

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/relaykit/types"
	"github.com/uter-ai/uter/setting/pricing_engine"
	"github.com/uter-ai/uter/setting/ratio_setting"
)

func setupBillingConsistencyDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ratio_setting.InitRatioSettings()
	previousGroupRatio := ratio_setting.GroupRatio2JSONString()
	require.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(`{"default":1,"vip":0.8}`))
	t.Cleanup(func() { _ = ratio_setting.UpdateGroupRatioByJSONString(previousGroupRatio) })

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.ChannelModelPricing{}))
	previousDB := model.DB
	model.DB = db
	model.InvalidateChannelPricingCache()
	t.Cleanup(func() {
		model.DB = previousDB
		model.InvalidateChannelPricingCache()
	})
	return db
}

func seedChannelModel(t *testing.T, channelID int, modelName string, pricing model.ChannelInternalPricing) {
	t.Helper()
	// A billing request from an unclassified channel resolves to the explicit
	// newapi-compatible provider identity; seed the row with that identity so
	// the exact identity match exercises the real billing path.
	identity := model.ChannelPricingIdentity{
		ChannelId: channelID, Provider: "newapi-compatible", ModelName: modelName,
	}
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: channelID, Provider: identity.Provider, ModelName: modelName, Currency: "USD", Source: "test",
	}})
	require.NoError(t, err)
	require.NoError(t, model.SetChannelInternalPricingFor(identity, pricing))
}

func consistencyContext() (*gin.Context, *relaycommon.RelayInfo) {
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	ctx.Set("group", "default")
	info := &relaycommon.RelayInfo{
		OriginModelName: "gpt-a", UserGroup: "default", UsingGroup: "default",
		ChannelMeta: &relaycommon.ChannelMeta{ChannelId: 7},
	}
	return ctx, info
}

func TestTokenAndImageBillingUseChannelPrices(t *testing.T) {
	setupBillingConsistencyDB(t)
	seedChannelModel(t, 7, "gpt-a", model.ChannelInternalPricing{
		Mode:                     model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:       floatPtr(2),
		OutputUSDPerMillion:      floatPtr(4),
		CacheUSDPerMillion:       floatPtr(1),
		CreateCacheUSDPerMillion: floatPtr(2.5),
	})
	seedChannelModel(t, 7, "image-a", model.ChannelInternalPricing{
		Mode: model.ChannelPricingModePerCall, PerCallUSD: floatPtr(0.04),
	})

	ctx, info := consistencyContext()
	tokenPrice, err := ModelPriceHelper(ctx, info, 1000, &types.TokenCountMeta{})
	require.NoError(t, err)
	assert.True(t, info.ChannelPricingApplied)
	assert.InDelta(t, 1.0, tokenPrice.ModelRatio, 1e-9)
	assert.InDelta(t, 2.0, tokenPrice.CompletionRatio, 1e-9)
	assert.InDelta(t, 0.5, tokenPrice.CacheRatio, 1e-9)
	assert.InDelta(t, 1.25, tokenPrice.CacheCreationRatio, 1e-9)
	assert.Positive(t, tokenPrice.QuotaToPreConsume)

	imageInfo := &relaycommon.RelayInfo{
		OriginModelName: "image-a", UserGroup: "default", UsingGroup: "default",
		ChannelMeta: &relaycommon.ChannelMeta{ChannelId: 7},
	}
	imagePrice, err := ModelPriceHelperPerCall(ctx, imageInfo)
	require.NoError(t, err)
	assert.True(t, imageInfo.ChannelPricingApplied)
	assert.True(t, imagePrice.UsePrice)
	assert.InDelta(t, 0.04, imagePrice.ModelPrice, 1e-9)
}

func TestChannelTieredExpressionPricesTheRequest(t *testing.T) {
	setupBillingConsistencyDB(t)
	seedChannelModel(t, 7, "gpt-a", model.ChannelInternalPricing{
		Mode:        model.ChannelPricingModeTieredExpr,
		BillingExpr: `len <= 1000 ? tier("short", p * 2) : tier("long", p * 1)`,
	})

	ctx, info := consistencyContext()
	priceData, err := ModelPriceHelper(ctx, info, 1000, &types.TokenCountMeta{})
	require.NoError(t, err)
	assert.True(t, info.ChannelPricingApplied)
	assert.Positive(t, priceData.QuotaToPreConsume)
	require.NotNil(t, info.TieredBillingSnapshot)
	assert.Equal(t, "short", info.TieredBillingSnapshot.EstimatedTier)
	assert.Equal(t, `len <= 1000 ? tier("short", p * 2) : tier("long", p * 1)`, info.TieredBillingSnapshot.ExprString)
	assert.NotEmpty(t, info.ChannelPricingVersion)
}

// TestChannelTieredExpressionUsesSelectedPricingEngine proves the channel
// expression dispatch follows pricing_engine.Resolve instead of always running
// Uter's path. Both engines must execute the same expression, freeze it into
// the settlement snapshot and produce a positive reservation.
func TestChannelTieredExpressionUsesSelectedPricingEngine(t *testing.T) {
	setupBillingConsistencyDB(t)
	const expression = `tier("base", p * 2)`
	seedChannelModel(t, 7, "gpt-a", model.ChannelInternalPricing{
		Mode:        model.ChannelPricingModeTieredExpr,
		BillingExpr: expression,
	})

	for _, tc := range []struct {
		name   string
		engine string
	}{
		{name: "uter engine", engine: pricing_engine.EngineUter},
		{name: "upstream engine", engine: pricing_engine.EngineUpstream},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, info := consistencyContext()
			info.ChannelSetting.PricingEngine = tc.engine

			price, err := ModelPriceHelper(ctx, info, 1000, &types.TokenCountMeta{})
			require.NoError(t, err)
			require.NotNil(t, info.TieredBillingSnapshot)
			assert.Equal(t, expression, info.TieredBillingSnapshot.ExprString)
			assert.Equal(t, billingexpr.ExprHashString(expression), info.TieredBillingSnapshot.ExprHash)
			assert.Positive(t, price.QuotaToPreConsume)
		})
	}
}

// TestChannelTieredExpressionUpstreamRejectsTaskUsage proves the upstream
// engine's capability guard runs on channel-scoped expressions: u() is not a
// valid ordinary upstream tiered expression and must not silently fall back to
// Uter's task-usage path.
func TestChannelTieredExpressionUpstreamRejectsTaskUsage(t *testing.T) {
	setupBillingConsistencyDB(t)
	seedChannelModel(t, 7, "gpt-a", model.ChannelInternalPricing{
		Mode:        model.ChannelPricingModeTieredExpr,
		BillingExpr: `tier("base", u("seconds") * 0.02)`,
	})

	ctx, info := consistencyContext()
	info.ChannelSetting.PricingEngine = pricing_engine.EngineUpstream
	_, err := ModelPriceHelper(ctx, info, 1000, &types.TokenCountMeta{})
	require.Error(t, err, "upstream engine must reject u() task usage expressions")
	assert.Nil(t, info.TieredBillingSnapshot, "a rejected expression must not freeze a settlement snapshot")
}

func TestBCustomerGroupsPayDifferentFinalQuota(t *testing.T) {
	setupBillingConsistencyDB(t)
	seedChannelModel(t, 7, "gpt-a", model.ChannelInternalPricing{
		Mode:                model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  floatPtr(2),
		OutputUSDPerMillion: floatPtr(4),
	})

	ctx, cInfo := consistencyContext()
	cPrice, err := ModelPriceHelper(ctx, cInfo, 1000, &types.TokenCountMeta{})
	require.NoError(t, err)

	ctxB, bInfo := consistencyContext()
	bInfo.UserGroup = "vip"
	bInfo.UsingGroup = "vip"
	bPrice, err := ModelPriceHelper(ctxB, bInfo, 1000, &types.TokenCountMeta{})
	require.NoError(t, err)

	assert.InDelta(t, 0.8, bPrice.GroupRatioInfo.GroupRatio, 1e-9)
	assert.Less(t, bPrice.QuotaToPreConsume, cPrice.QuotaToPreConsume,
		"B-side group ratio must lower the final quota without changing channel price")
	assert.InDelta(t, 1.0, bPrice.ModelRatio, 1e-9)
}

func TestScopedChannelMissingModelDoesNotFallBackToGlobalPrice(t *testing.T) {
	setupBillingConsistencyDB(t)
	seedChannelModel(t, 7, "gpt-a", model.ChannelInternalPricing{
		Mode:                model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  floatPtr(2),
		OutputUSDPerMillion: floatPtr(4),
	})

	ctx, info := consistencyContext()
	info.OriginModelName = "gpt-3.5-turbo"
	info.ChannelMeta.ChannelId = 7
	_, err := ModelPriceHelper(ctx, info, 1000, &types.TokenCountMeta{})
	require.Error(t, err, "a channel with scoped pricing must not borrow another channel's price")

	// A channel with no scoped rows keeps the legacy global pricing path.
	ctxLegacy, legacy := consistencyContext()
	legacy.OriginModelName = "gpt-3.5-turbo"
	legacy.ChannelMeta.ChannelId = 8
	_, err = ModelPriceHelper(ctxLegacy, legacy, 1000, &types.TokenCountMeta{})
	require.NoError(t, err)
}

// TestPreConsumeChannelTieredExprBeforeChannelMeta reproduces the Playground
// 400 "channel tiered expression has no channel metadata". Pre-consume runs in
// Relay() before the distributor selects a channel, so RelayInfo.ChannelMeta is
// nil even though the already-selected channel id is on the context and its
// channel-scoped tiered expression is resolvable. Pricing must not fail closed
// merely because ChannelMeta is not initialized yet.
func TestPreConsumeChannelTieredExprBeforeChannelMeta(t *testing.T) {
	setupBillingConsistencyDB(t)
	const expression = `tier("base", p * 2)`
	seedChannelModel(t, 7, "gpt-a", model.ChannelInternalPricing{
		Mode:        model.ChannelPricingModeTieredExpr,
		BillingExpr: expression,
	})

	for _, engine := range []string{pricing_engine.EngineUter, pricing_engine.EngineUpstream} {
		t.Run(engine, func(t *testing.T) {
			ctx, info := consistencyContext()
			// Pre-consume stage: the selected channel lives on the context, but the
			// relay attempt has not initialized ChannelMeta yet.
			info.ChannelMeta = nil
			ctx.Set("channel_id", 7)
			// The distributor stores the selected channel's settings on the context
			// before pre-consume; ChannelMeta is only built later, per attempt.
			ctx.Set(string(constant.ContextKeyChannelSetting), dto.ChannelSettings{PricingEngine: engine})

			price, err := ModelPriceHelper(ctx, info, 1000, &types.TokenCountMeta{})
			require.NoError(t, err, "channel tiered expr must be priced during pre-consume even before ChannelMeta is set")
			require.NotNil(t, info.TieredBillingSnapshot)
			assert.Equal(t, expression, info.TieredBillingSnapshot.ExprString)
			assert.Positive(t, price.QuotaToPreConsume)
		})
	}
}
