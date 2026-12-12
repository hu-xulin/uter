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
package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

func TestFetchGenericUpstreamPricingFallsBackToNextKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer exhausted" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"model_name":"gpt-a","quota_type":0,"model_ratio":2.5}]}`))
	}))
	defer server.Close()

	payload, err := FetchGenericUpstreamPricing(context.Background(), server.URL, []string{"exhausted", "usable"})
	require.NoError(t, err)
	require.Len(t, payload.Data, 1)
	require.Equal(t, "gpt-a", payload.Data[0].ModelName)
}

func TestGenericChannelPricingRecordsPreserveShapes(t *testing.T) {
	entries := []GenericPricingEntry{
		{ModelName: "token-a", QuotaType: 0, ModelRatio: 2.5, CompletionRatio: 5, CacheRatio: 0.1},
		{ModelName: "call-a", QuotaType: 1, ModelPrice: 0.04},
		{ModelName: "tiered-a", QuotaType: 0, BillingMode: "tiered_expr", BillingExpr: "tier(...)"},
		{ModelName: "parsed-tiered", QuotaType: 0, BillingMode: "tiered_expr", BillingExpr: `tier("standard", p * 2 + c * 8)`},
	}
	records := GenericChannelPricingRecordsWithQuota(7, []string{"token-a", "call-a", "tiered-a", "parsed-tiered"}, entries, time.Unix(100, 0), 500000)
	require.Len(t, records, 4)

	byName := map[string]model.ChannelOfficialPricing{}
	for _, record := range records {
		var normalized model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &normalized))
		byName[record.ModelName] = normalized
	}

	token := byName["token-a"]
	require.Empty(t, token.Tiers, "generic upstream ratios must not populate official tiers")
	require.NotNil(t, token.ChannelPrice)
	require.Equal(t, 5.0, token.ChannelPrice.InputPerMillionUSD.Float64())
	require.Equal(t, 25.0, token.ChannelPrice.OutputPerMillionUSD.Float64())
	require.Equal(t, 0.5, token.ChannelPrice.CachePerMillionUSD.Float64())

	call := byName["call-a"]
	require.Equal(t, "per_call", call.Unit)
	require.Empty(t, call.Tiers)
	require.NotNil(t, call.ChannelPrice)
	require.Equal(t, 0.04, call.ChannelPrice.PerUnitUSD.Float64())

	tiered := byName["tiered-a"]
	require.True(t, tiered.NeedsReview)
	require.Empty(t, tiered.Tiers)
	require.Equal(t, "expression", tiered.Unit)
	require.Equal(t, UpstreamExpressionUnsupported, tiered.ExpressionStatus)

	parsedTiered := byName["parsed-tiered"]
	require.False(t, parsedTiered.NeedsReview)
	// An upstream gateway expression is a channel quote; it must not occupy
	// the official reference tier.
	require.Empty(t, parsedTiered.Tiers)
	require.NotNil(t, parsedTiered.ChannelPrice)
	require.Equal(t, "per_1m_token", parsedTiered.ChannelPrice.Unit)
	require.Equal(t, 2.0, parsedTiered.ChannelPrice.InputPerMillionUSD.Float64())
}

func TestGenericChannelPricingRecordsClassifyPriceSources(t *testing.T) {
	officialRatio := 1.5
	officialPrice := 0.08
	entries := []GenericPricingEntry{
		{ModelName: "ratio", QuotaType: 0, ModelRatio: 2.5, CompletionRatio: 4},
		{ModelName: "official-ratio", QuotaType: 0, ModelRatio: 2.5, OfficialRatio: &officialRatio, CompletionRatio: 2},
		{ModelName: "official-token-price", QuotaType: 0, OfficialPrice: &officialPrice},
		{ModelName: "official-call", QuotaType: 1, ModelPrice: 0.04, OfficialPrice: &officialPrice},
	}
	records := GenericChannelPricingRecordsWithQuota(9, []string{"ratio", "official-ratio", "official-token-price", "official-call"}, entries, time.Unix(100, 0), 500000)
	require.Len(t, records, 4)

	byName := map[string]model.ChannelOfficialPricing{}
	for _, record := range records {
		var normalized model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &normalized))
		byName[record.ModelName] = normalized
	}

	ratio := byName["ratio"]
	require.Equal(t, "CHANNEL_RATIO", ratio.PriceKind)
	require.Empty(t, ratio.Tiers, "generic upstream ratios are never official tiers")
	require.NotNil(t, ratio.ChannelPrice)
	require.Equal(t, 5.0, ratio.ChannelPrice.InputPerMillionUSD.Float64())
	require.NotNil(t, ratio.RatioBasis)
	require.Equal(t, 2.5, ratio.RatioBasis.RawRatio)
	require.Equal(t, 2.0, ratio.RatioBasis.BasisUSDPerMillion.Float64())
	require.Equal(t, 5.0, ratio.RatioBasis.ResultInputUSD.Float64())
	require.Equal(t, 20.0, ratio.RatioBasis.ResultOutputUSD.Float64())

	official := byName["official-ratio"]
	require.Equal(t, "CHANNEL_RATIO", official.PriceKind,
		"the gateway's official_ratio field remains an upstream quote")
	require.Empty(t, official.Tiers)
	require.NotNil(t, official.ChannelPrice)
	require.InDelta(t, 3.0, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, official.RatioBasis)
	require.Equal(t, 3.0, official.RatioBasis.ResultInputUSD.Float64())

	unknown := byName["official-token-price"]
	require.Equal(t, "UNKNOWN", unknown.PriceKind)
	require.True(t, unknown.NeedsReview)
	require.Contains(t, unknown.ReviewReasons, "NO_USABLE_RATIO",
		"官网官方价只展示；无渠道倍率时按无可用倍率处理")
	require.NotContains(t, unknown.ReviewReasons, "OFFICIAL_PRICE_UNIT_UNKNOWN")
	require.Empty(t, unknown.Tiers)

	call := byName["official-call"]
	require.Equal(t, "CHANNEL_QUOTE", call.PriceKind)
	require.Empty(t, call.Tiers)
	require.NotNil(t, call.ChannelPrice)
	require.Equal(t, 0.04, call.ChannelPrice.PerUnitUSD.Float64(),
		"the actual upstream ModelPrice wins; an unverified OfficialPrice must not replace it")
}

// 批量重定向后，渠道模型列表是请求别名，上游目录仍是原名。同步必须用别名
// 查目录、用请求名落计费行；否则所有重定向模型都会得到零行并报不可计费。
func TestGenericChannelPricingRecordsWithMappingUsesRequestName(t *testing.T) {
	entries := []GenericPricingEntry{
		{ModelName: "claude-a", BillingMode: "tiered_expr", BillingExpr: `tier("base", p * 1 + c * 2)`},
		{ModelName: "gpt-b", BillingMode: "tiered_expr", BillingExpr: `tier("base", p * 3 + c * 6)`},
		{ModelName: "not-served", BillingMode: "tiered_expr", BillingExpr: `tier("base", p * 9 + c * 9)`},
	}
	mapping := `{"claude-a-dr":"claude-a","gpt-b-dr":"gpt-mid","gpt-mid":"gpt-b"}`
	records := GenericChannelPricingRecordsWithMapping(
		7, []string{"claude-a-dr", "gpt-b-dr"}, entries, time.Unix(100, 0),
		500000, true, "uterapi", mapping,
	)
	require.Len(t, records, 2)

	names := []string{records[0].ModelName, records[1].ModelName}
	assert.ElementsMatch(t, []string{"claude-a-dr", "gpt-b-dr"}, names)
	byName := map[string]model.ChannelOfficialPricing{}
	for _, record := range records {
		assert.Equal(t, "uterapi", record.Provider)
		assert.NotEmpty(t, record.InternalPricing)
		var official model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &official))
		byName[record.ModelName] = official
	}
	require.Empty(t, byName["claude-a-dr"].Tiers)
	require.NotNil(t, byName["claude-a-dr"].ChannelPrice)
	assert.Equal(t, 1.0, byName["claude-a-dr"].ChannelPrice.InputPerMillionUSD.Float64())
	require.Empty(t, byName["gpt-b-dr"].Tiers)
	require.NotNil(t, byName["gpt-b-dr"].ChannelPrice)
	assert.Equal(t, 3.0, byName["gpt-b-dr"].ChannelPrice.InputPerMillionUSD.Float64())
}

func TestGenericChannelPricingRecordsWithMappingBadJSONFallsBackToDirectNames(t *testing.T) {
	entries := []GenericPricingEntry{
		{ModelName: "direct", BillingMode: "tiered_expr", BillingExpr: `tier("base", p * 2)`},
	}
	records := GenericChannelPricingRecordsWithMapping(
		8, []string{"direct"}, entries, time.Unix(100, 0),
		0, true, "uterapi", "{bad json",
	)
	require.Len(t, records, 1)
	assert.Equal(t, "direct", records[0].ModelName)
}

// A dedicated provider must not inherit the generic New API audit label. The
// record source and the embedded normalized view are both shown in the pricing
// panel, so they have to agree with the provider that published the quote.
func TestGenericPricingRecordsUseProviderSourceLabels(t *testing.T) {
	entries := []GenericPricingEntry{
		{ModelName: "claude-a", BillingMode: "tiered_expr", BillingExpr: `tier("base", p * 1 + c * 2)`},
	}
	now := time.Unix(100, 0)

	mapped := GenericChannelPricingRecordsWithMapping(
		7, []string{"claude-a-dr"}, entries, now, 500000, true, "uterapi",
		`{"claude-a-dr":"claude-a"}`,
	)
	require.Len(t, mapped, 1)
	require.Equal(t, "uterapi:/api/pricing", mapped[0].Source)
	var mappedView model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(mapped[0].NormalizedPricing, &mappedView))
	require.Equal(t, "uterapi:/api/pricing", mappedView.Source)

	direct := GenericOfficialPricingRecords(8, []string{"claude-a"}, entries, now, 500000, "uterapi")
	require.Len(t, direct, 1)
	require.Equal(t, "uterapi:/api/pricing", direct[0].Source)
	var directView model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(direct[0].NormalizedPricing, &directView))
	require.Equal(t, "uterapi:/api/pricing", directView.Source)
}

func TestGenericChannelPricingRecordsFilterChannelModels(t *testing.T) {
	entries := []GenericPricingEntry{
		{ModelName: "served", QuotaType: 0, ModelRatio: 1, CompletionRatio: 2},
		{ModelName: "not-served", QuotaType: 0, ModelRatio: 1, CompletionRatio: 2},
	}
	records := GenericChannelPricingRecordsWithQuota(7, []string{"served"}, entries, time.Unix(100, 0), 500000)
	require.Len(t, records, 1)
	require.Equal(t, "served", records[0].ModelName)
}

func TestGenericPricingPreservesExecutableUpstreamExpression(t *testing.T) {
	entry := GenericPricingEntry{
		ModelName: "tiered-model", BillingMode: "tiered_expr",
		BillingExpr: `len <= 131072 ? tier("short", p * 1 + c * 2) : tier("long", p * 2 + c * 4)`,
	}
	records := GenericChannelPricingRecords(81, []string{"tiered-model"}, []GenericPricingEntry{entry}, time.Unix(1000, 0))
	require.Len(t, records, 1)
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &view))
	require.Equal(t, UpstreamExpressionExecutable, view.ExpressionStatus)
	require.NotEmpty(t, view.ExpressionHash)
	require.Equal(t, entry.BillingExpr, view.BillingExpr)
	require.Empty(t, view.Tiers, "an upstream gateway expression is a channel quote, not a vendor official list price")
	require.NotNil(t, view.ChannelPrice)
	require.Contains(t, records[0].InternalPricing, `"mode":"tiered_expr"`)
	require.Contains(t, records[0].InternalPricing, `"source":"newapi-compatible:/api/pricing#expression"`)
}

// TestGenericBillingExpressionNeverBecomesOfficialPrice is the regression for
// the audit finding that a generic upstream BillingExpr was written into both
// Tiers (the official reference column) and ChannelPrice. A New API compatible
// gateway publishes a channel quote, not the model vendor's list price; with
// no trusted official absolute price the official side must stay empty so the
// display layer can fall back to the cross-validated official reference chain
// instead of promoting a discounted upstream quote to an official price.
func TestGenericBillingExpressionNeverBecomesOfficialPrice(t *testing.T) {
	entry := GenericPricingEntry{
		ModelName: "gateway-quote", BillingMode: "tiered_expr",
		BillingExpr: `tier("standard", p * 2 + c * 8)`,
		// No OfficialPrice/OfficialRatio: only the upstream gateway quote exists.
	}
	official, needsReview, reasons := genericOfficialPricing(entry, time.Unix(1000, 0).Unix(), 500000)
	assert.False(t, needsReview, "an executable expression is a usable channel quote")
	assert.Empty(t, reasons)
	assert.Empty(t, official.Tiers, "gateway expression must not be promoted to an official list price")
	assert.Equal(t, "BILLING_EXPRESSION", official.PriceKind,
		"the expression kind is retained so consumers can identify a channel-quote row")
	require.NotNil(t, official.ChannelPrice, "the quote belongs on the channel-price side")
	require.NotNil(t, official.ChannelPrice.InputPerMillionUSD)
	assert.InDelta(t, 2.0, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, official.ChannelPrice.OutputPerMillionUSD)
	assert.InDelta(t, 8.0, official.ChannelPrice.OutputPerMillionUSD.Float64(), 1e-9)
}

// A gateway cannot prove vendor identity by naming a field official_price.
// The account's ModelPrice remains a channel quote; only the independent
// official-reference collectors may populate the official Tiers collection.
func TestGenericUpstreamOfficialPriceCannotSelfDeclareOfficialTier(t *testing.T) {
	officialPrice := 0.08
	entry := GenericPricingEntry{
		ModelName: "gateway-model", QuotaType: 1, ModelPrice: 0.11,
		OfficialPrice: &officialPrice,
	}
	view, needsReview, _ := genericOfficialPricing(entry, time.Unix(1000, 0).Unix(), 500000)
	assert.False(t, needsReview, "a valid account quote remains usable")
	assert.Equal(t, "CHANNEL_QUOTE", view.PriceKind)
	require.Empty(t, view.Tiers)
	require.NotNil(t, view.ChannelPrice)
	assert.InDelta(t, 0.11, view.ChannelPrice.PerUnitUSD.Float64(), 1e-9)
}

func TestGenericOfficialPriceWithoutAccountQuoteFailsClosed(t *testing.T) {
	officialPrice := 0.08
	view, needsReview, reasons := genericOfficialPricing(GenericPricingEntry{
		ModelName: "unverified-official", QuotaType: 1, OfficialPrice: &officialPrice,
	}, time.Unix(1000, 0).Unix(), 500000)
	assert.True(t, needsReview)
	assert.Equal(t, "UNKNOWN", view.PriceKind)
	assert.Empty(t, view.Tiers)
	assert.Nil(t, view.ChannelPrice)
	assert.Contains(t, reasons, "NO_USABLE_CHANNEL_PRICE",
		"官网官方价只展示；没有渠道侧报价时按无可用渠道价处理")
}

// 通用转换器不得固定写死供应商身份；专用适配器必须传入自己的 Provider ID。
func TestGenericPricingProviderIdentityComesFromCaller(t *testing.T) {
	entry := GenericPricingEntry{
		ModelName: "identity-model", BillingMode: "tiered_expr", BillingExpr: "p",
	}
	defaultRecords := GenericChannelPricingRecords(
		83, []string{"identity-model"}, []GenericPricingEntry{entry}, time.Unix(1000, 0),
	)
	require.Len(t, defaultRecords, 1)
	assert.Equal(t, "newapi-compatible", defaultRecords[0].Provider)

	uterapiRecords := GenericChannelPricingRecords(
		84, []string{"identity-model"}, []GenericPricingEntry{entry}, time.Unix(1000, 0), "uterapi",
	)
	require.Len(t, uterapiRecords, 1)
	assert.Equal(t, "uterapi", uterapiRecords[0].Provider)
}

func TestGenericPricingBlocksUnsupportedExpression(t *testing.T) {
	entry := GenericPricingEntry{
		ModelName: "bad-model", BillingExpr: `not a valid expression (`,
	}
	records := GenericChannelPricingRecords(82, []string{"bad-model"}, []GenericPricingEntry{entry}, time.Unix(1000, 0))
	require.Len(t, records, 1)
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &view))
	require.Equal(t, UpstreamExpressionUnsupported, view.ExpressionStatus)
	require.True(t, view.NeedsReview)
	require.Empty(t, records[0].InternalPricing)
}

// 选择上游分组后，同步必须把该分组倍率冻结进表达式采购合同；成本按真实用量
// 求值，未验证合同不进入已验证毛利。
func TestGenericSyncFreezesGroupPurchaseCost(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelModelPricing{}, &model.ChannelPricingHistory{}, &model.ChannelSyncState{},
		&model.Option{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}, &model.BillingFinancialLedger{},
		&model.SystemTask{}, &model.SystemTaskLock{}, &model.PricingRelease{},
	))
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"group_ratio":{"Claude-稳定":3.5},"data":[
			{"model_name":"m-a","billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 2)"}
		]}`))
	}))
	t.Cleanup(server.Close)

	base := server.URL
	channel := &model.Channel{Type: constant.ChannelTypeOpenAI, Name: "uterapi", BaseURL: &base, Key: "sk-test", Models: "m-a", Group: "default", Status: 1}
	require.NoError(t, db.Create(channel).Error)
	common.OptionMap[GenericUpstreamBillingGroupKey] = fmt.Sprintf(`{"%d":"Claude-稳定"}`, channel.Id)

	written, models, err := SyncGenericChannelPricingWithModels(context.Background(), channel)
	require.NoError(t, err)
	require.Equal(t, 1, written)
	require.Equal(t, []string{"m-a"}, models)

	row, err := model.GetChannelModelPricingFor(model.ChannelPricingIdentity{ChannelId: channel.Id, ModelName: "m-a"})
	require.NoError(t, err)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
	assert.Contains(t, internal.BillingExpr, "* 3.5", "periodic sync must keep the group multiplier on the sale price")
	cost := model.ParseChannelPurchaseCost(row.PurchasePricing)
	require.NotNil(t, cost, "group selection must freeze a purchase contract")
	assert.Contains(t, cost.Pricing.BillingExpr, "* 3.5")
	assert.False(t, cost.Verified)
	assert.Contains(t, cost.Source, "newapi-compatible:/api/pricing#group=")
	assert.Contains(t, cost.Source, "Claude-稳定")

	snapshot := &model.BillingPriceSnapshot{
		RequestId: "req-group-cost", ModelName: "m-a", PurchaseContract: row.PurchasePricing,
	}
	recordRequestFinancials(snapshot, `{"prompt_tokens":1000}`, 1_000, 0)
	costs, err := model.ListBillingCostBreakdowns("req-group-cost", "", "m-a")
	require.NoError(t, err)
	require.Len(t, costs, 1)
	// 1000 tokens * $2/1M * 3.5 = $0.007
	assert.InDelta(t, 0.007, costs[0].AmountUSD.Float64(), 1e-9)
	assert.Equal(t, "purchase_unverified", costs[0].Issue)
	summary, err := model.SummarizeBillingFinancials("req-group-cost", "", "m-a")
	require.NoError(t, err)
	assert.False(t, summary.CostVerified)
	assert.Equal(t, model.BillingLedgerStatusPendingPurchase, summary.GrossProfitState)
}

// 未验证的上游分组报价只能作为待核成本；自动同步不得用它覆盖 operator
// 已人工确认的合同成本，否则每次定时同步都会抹掉资金真值。
func TestGenericSyncNeverOverwritesOperatorVerifiedPurchaseCost(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelModelPricing{}, &model.ChannelPricingHistory{}, &model.ChannelSyncState{},
		&model.Option{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}, &model.BillingFinancialLedger{},
		&model.SystemTask{}, &model.SystemTaskLock{}, &model.PricingRelease{},
	))
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	verifiedCost := model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode:        model.ChannelPricingModeTieredExpr,
			BillingExpr: `tier("contract", p * 1.25)`,
			Source:      "contract-2026",
			UpdatedAt:   1,
		},
		Verified:  true,
		Source:    "contract-2026",
		UpdatedAt: 1,
	}
	encodedCost, err := common.Marshal(verifiedCost)
	require.NoError(t, err)
	row := model.ChannelModelPricing{
		ChannelId:         91,
		Provider:          "newapi-compatible",
		ModelName:         "m-contract",
		LifecycleStatus:   model.ChannelModelLifecycleActive,
		PricingStatus:     model.ChannelPricingStatusConfigured,
		OfficialPricing:   `{}`,
		NormalizedPricing: `{}`,
		PurchasePricing:   string(encodedCost),
	}
	require.NoError(t, db.Create(&row).Error)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"group_ratio":{"Claude-稳定":3.5},"data":[
			{"model_name":"m-contract","billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 2)"}
		]}`))
	}))
	t.Cleanup(server.Close)

	base := server.URL
	channel := &model.Channel{Type: constant.ChannelTypeOpenAI, Name: "uterapi", BaseURL: &base, Key: "sk-test", Models: "m-contract", Group: "default", Status: 1}
	channel.Id = row.ChannelId
	require.NoError(t, db.Save(channel).Error)
	common.OptionMap[GenericUpstreamBillingGroupKey] = fmt.Sprintf(`{"%d":"Claude-稳定"}`, channel.Id)

	written, models, err := SyncGenericChannelPricingWithModels(context.Background(), channel)
	require.NoError(t, err)
	require.Equal(t, 1, written)
	require.Equal(t, []string{"m-contract"}, models)

	updated, err := model.GetChannelModelPricingFor(model.ChannelPricingIdentity{ChannelId: channel.Id, ModelName: "m-contract"})
	require.NoError(t, err)
	assert.Equal(t, string(encodedCost), updated.PurchasePricing,
		"unverified group quote must not erase an operator-confirmed purchase contract")
	kept := model.ParseChannelPurchaseCost(updated.PurchasePricing)
	require.NotNil(t, kept)
	assert.True(t, kept.Verified)
	assert.Equal(t, "contract-2026", kept.Source)
}

// 分组绑定的渠道只服务一个模型家族：上游偶发返回整账号目录时按家族过滤。
func TestFilterModelNamesByUpstreamGroup(t *testing.T) {
	models := []string{"claude-sonnet-5", "gpt-6.2-sol", "gemini-4"}

	assert.Equal(t, []string{"claude-sonnet-5"}, FilterModelNamesByUpstreamGroup("Claude-max", models))
	assert.Equal(t, []string{"gpt-6.2-sol"}, FilterModelNamesByUpstreamGroup("Codex Pro", models))
	assert.Equal(t, models, FilterModelNamesByUpstreamGroup("", models))
	assert.Equal(t, models, FilterModelNamesByUpstreamGroup("default", models))
	assert.Equal(t, []string{"unknown-model"}, FilterModelNamesByUpstreamGroup("Claude-max", []string{"unknown-model"}))
}

// 档位渠道绑定 default group、没有显式 upstream group，渠道名是唯一能判断
// 模型族的线索。共享 key 的 /v1/models 或内置目录回退返回整账号目录时，
// 必须按渠道名过滤，避免 claude-* 混入 GPT 档位、gpt-* 混入 Claude 档位。
func TestFilterModelNamesByChannelName(t *testing.T) {
	models := []string{
		"claude-sonnet-5", "claude-opus-5", "gpt-6.2-sol", "gpt-image-2", "gemini-4",
	}

	assert.Equal(t,
		[]string{"claude-sonnet-5", "claude-opus-5"},
		FilterModelNamesByChannelName("Claude-Basic", models))
	assert.Equal(t,
		[]string{"claude-sonnet-5", "claude-opus-5"},
		FilterModelNamesByChannelName("Claude-Ultra", models))
	assert.Equal(t,
		[]string{"gpt-6.2-sol", "gpt-image-2"},
		FilterModelNamesByChannelName("GPT-Pro", models))
	assert.Equal(t,
		[]string{"gpt-6.2-sol", "gpt-image-2"},
		FilterModelNamesByChannelName("GPT-Max", models))

	// 无族名或族内无匹配时保持原样，避免误清空渠道。
	assert.Equal(t, models, FilterModelNamesByChannelName("优特-精选", models))
	assert.Equal(t, models, FilterModelNamesByChannelName("default", models))
	assert.Equal(t,
		[]string{"unknown-model"},
		FilterModelNamesByChannelName("Claude-Pro", []string{"unknown-model"}))
}

// 价格文档是账号级目录，可能包含该密钥无法服务的模型：已有模型列表的渠道
// 不能被每次价格同步扩张，只有完全没有模型列表的渠道才从文档导入。
func TestGenericSyncDoesNotExpandExistingChannelModels(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelModelPricing{}, &model.ChannelPricingHistory{}, &model.ChannelSyncState{},
		&model.Option{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}, &model.BillingFinancialLedger{},
		&model.SystemTask{}, &model.SystemTaskLock{}, &model.PricingRelease{},
	))
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[
			{"model_name":"served","billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 2)"},
			{"model_name":"not-served","billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 3)"}
		]}`))
	}))
	t.Cleanup(server.Close)

	base := server.URL
	channel := &model.Channel{Type: constant.ChannelTypeOpenAI, Name: "group-channel", BaseURL: &base, Key: "sk-test", Models: "served", Group: "default", Status: 1}
	require.NoError(t, db.Create(channel).Error)

	written, models, err := SyncGenericChannelPricingWithModels(context.Background(), channel)
	require.NoError(t, err)
	require.Equal(t, 1, written)
	assert.ElementsMatch(t, []string{"served", "not-served"}, models)

	var stored model.Channel
	require.NoError(t, db.First(&stored, channel.Id).Error)
	assert.Equal(t, "served", stored.Models)
}

func TestGenericRatioWithoutQuotaStaysReviewOnly(t *testing.T) {
	records := GenericChannelPricingRecords(11, []string{"ratio"}, []GenericPricingEntry{
		{ModelName: "ratio", ModelRatio: 1, CompletionRatio: 2},
	}, time.Unix(100, 0))
	require.Len(t, records, 1)
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &view))
	require.True(t, view.NeedsReview)
	require.Equal(t, "RATIO_ONLY", view.PriceKind)
	require.Contains(t, view.ReviewReasons, "RATIO_BASIS_UNKNOWN")
	require.Empty(t, view.Tiers)
	require.NotNil(t, view.RatioBasis)
	require.Equal(t, 1.0, view.RatioBasis.RawRatio)
	require.Empty(t, records[0].InternalPricing)
}

func TestGenericRatioUsesUpstreamQuotaPerUnit(t *testing.T) {
	cases := []struct {
		quota float64
		want  float64
	}{{250000, 4}, {500000, 2}, {1000000, 1}}
	for _, tc := range cases {
		records := GenericChannelPricingRecordsWithQuota(12, []string{"m"}, []GenericPricingEntry{
			{ModelName: "m", ModelRatio: 1, CompletionRatio: 2},
		}, time.Unix(100, 0), tc.quota)
		require.Len(t, records, 1)
		var view model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &view))
		require.False(t, view.NeedsReview)
		require.Empty(t, view.Tiers)
		require.NotNil(t, view.ChannelPrice)
		assert.InDelta(t, tc.want, view.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
		assert.InDelta(t, tc.quota, 1000000/view.RatioBasis.BasisUSDPerMillion.Float64(), 1e-6)
	}
}

// TestGenericPrimaryPriceUSDRejectsOfficialTiersAsChannelQuote 锁定生成侧根因：
// Tiers 是厂商官方标价，不能在上游报价变更检测中冒充渠道价。没有
// ChannelPrice/ChannelPriceTiers 时必须返回无主价，让快照只发布契约变更。
func TestGenericPrimaryPriceUSDRejectsOfficialTiersAsChannelQuote(t *testing.T) {
	input := 0.1
	view := model.ChannelOfficialPricing{
		PriceKind: "OFFICIAL_LIST",
		Tiers: []model.ChannelPricingTier{{
			RangeName:          "Default",
			Unit:               "per_1m_token",
			InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
		}},
	}
	price, ok := genericPrimaryPriceUSD(view)
	assert.False(t, ok)
	assert.Zero(t, price)
}

// TestGenericPriceChangesNeverReportsCrossSourcePrimaryMovement 锁定跨口径
// 假涨幅：官方标价与渠道报价之间差异再大也只能记为 pricing_contract 变更，
// 不得生成 primary_price_usd 数值变化进入人工审批。
func TestGenericPriceChangesNeverReportsCrossSourcePrimaryMovement(t *testing.T) {
	now := time.Unix(1000, 0)
	changes := genericPriceChanges(7,
		map[string]genericPricePoint{
			"m": {price: 0.00616, hasPrice: true, primarySource: genericPrimaryChannelQuote, fingerprint: "old", version: "v1"},
		},
		map[string]genericPricePoint{
			"m": {price: 0.1232, hasPrice: true, primarySource: genericPrimaryOfficialList, fingerprint: "new", version: "v2"},
		}, now)
	require.Len(t, changes, 1)
	assert.Equal(t, "pricing_contract", changes[0].Field)
	assert.Nil(t, changes[0].Old)
	assert.Nil(t, changes[0].New)
	assert.NotEmpty(t, changes[0].OldText)
	assert.NotEmpty(t, changes[0].NewText)
}

func TestGenericPriceChangesDetectsOnlyRealMovements(t *testing.T) {
	now := time.Unix(1000, 0)
	changes := genericPriceChanges(7,
		map[string]genericPricePoint{
			"same":  {price: 1, hasPrice: true, primarySource: genericPrimaryChannelQuote, version: "v1"},
			"moved": {price: 1, hasPrice: true, primarySource: genericPrimaryChannelQuote, version: "v1"},
			"gone":  {price: 1, hasPrice: true, primarySource: genericPrimaryChannelQuote, version: "v1"},
		},
		map[string]genericPricePoint{
			"same":  {price: 1, hasPrice: true, primarySource: genericPrimaryChannelQuote, version: "v1"},
			"moved": {price: 1.2, hasPrice: true, primarySource: genericPrimaryChannelQuote, version: "v2"},
			"new":   {price: 2, hasPrice: true, primarySource: genericPrimaryChannelQuote, version: "v1"},
		}, now)
	require.Len(t, changes, 2)
	byModel := make(map[string]UpstreamPriceChange, len(changes))
	for _, change := range changes {
		byModel[change.ModelID] = change
	}
	moved := byModel["moved"]
	assert.Equal(t, "price_changed", moved.Kind)
	require.NotNil(t, moved.Old)
	require.NotNil(t, moved.New)
	assert.InDelta(t, 1, *moved.Old, 1e-9)
	assert.InDelta(t, 1.2, *moved.New, 1e-9)
	assert.Equal(t, "v2", moved.PricingVersion)
	added := byModel["new"]
	assert.Equal(t, "model_added", added.Kind)
	assert.Nil(t, added.Old)
	require.NotNil(t, added.New)
	assert.NotContains(t, byModel, "same", "unchanged price and contract must not produce an event")
	assert.NotContains(t, byModel, "gone", "catalog removals are handled by model-list lifecycle, not price history")
	assert.InDelta(t, 2, *added.New, 1e-9)
}

// A primary input price can stay unchanged while output/cache/component
// dimensions move. The sync must still reprice the model from the complete
// normalized quote fingerprint; zero is a valid published price, not absence.
func TestGenericPriceChangesDetectsNonPrimaryDimensionsAndZeroPriceTransitions(t *testing.T) {
	now := time.Unix(2000, 0)
	before := map[string]genericPricePoint{
		"output-only":  {price: 1, hasPrice: true, primarySource: genericPrimaryChannelQuote, fingerprint: "input=1;output=2", version: "v1"},
		"free-to-paid": {price: 0, hasPrice: true, primarySource: genericPrimaryChannelQuote, fingerprint: "input=0;output=2", version: "v1"},
	}
	after := map[string]genericPricePoint{
		"output-only":  {price: 1, hasPrice: true, primarySource: genericPrimaryChannelQuote, fingerprint: "input=1;output=3", version: "v2"},
		"free-to-paid": {price: 1, hasPrice: true, primarySource: genericPrimaryChannelQuote, fingerprint: "input=1;output=2", version: "v2"},
	}
	changes := genericPriceChanges(7, before, after, now)
	require.Len(t, changes, 2)
	byModel := make(map[string]UpstreamPriceChange, len(changes))
	for _, change := range changes {
		byModel[change.ModelID] = change
	}
	output := byModel["output-only"]
	require.Equal(t, "pricing_contract", output.Field)
	require.Nil(t, output.Old, "unchanged primary input must not be presented as a numeric movement")
	require.Nil(t, output.New)
	require.NotEmpty(t, output.OldText)
	require.NotEmpty(t, output.NewText)
	free := byModel["free-to-paid"]
	require.Equal(t, "primary_price_usd", free.Field)
	require.NotNil(t, free.Old)
	require.NotNil(t, free.New)
	assert.InDelta(t, 0, *free.Old, 1e-9)
	assert.InDelta(t, 1, *free.New, 1e-9)
}

func TestMergeUpstreamHistoryKeepsNewestEntries(t *testing.T) {
	old := &UpstreamPriceHistory{ProviderID: "newapi-compatible", Entries: []UpstreamPriceChange{
		{ModelID: "a"}, {ModelID: "b"},
	}}
	merged := mergeUpstreamHistory(old, "newapi-compatible", []UpstreamPriceChange{
		{ModelID: "c"}, {ModelID: "d"},
	}, 3)
	require.Len(t, merged.Entries, 3)
	assert.Equal(t, []string{"b", "c", "d"}, []string{
		merged.Entries[0].ModelID, merged.Entries[1].ModelID, merged.Entries[2].ModelID,
	})
}

// 65 拥有独立快照/版本链路，共享引擎必须 fail-closed 拒绝它，不得写出
// newapi-compatible 行或改动渠道模型列表。隐藏模型的 needs_review 裁剪由
// upstream_uterroute_test.go 的专用用例覆盖。
func TestGenericSyncRefusesUterRouteChannel(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelModelPricing{}, &model.ChannelPricingHistory{}, &model.ChannelSyncState{},
		&model.Option{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}, &model.BillingFinancialLedger{},
		&model.SystemTask{}, &model.SystemTaskLock{}, &model.PricingRelease{},
	))
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,
			"group_ratio":{"claude":0.6},
			"group_group_ratio":{"default":{"claude":0.6}},
			"vendors":[{"id":3,"name":"Vendor"}],
			"data":[
			{"model_name":"visible-a","vendor_id":3,"quota_type":0,"model_ratio":1,"completion_ratio":2,"enable_groups":["claude"]},
			{"model_name":"hidden-a","vendor_id":0,"quota_type":0,"model_ratio":37.5,"completion_ratio":1}
		]}`))
	}))
	t.Cleanup(server.Close)
	common.OptionMap[UterRouteUpstreamURLOption] = server.URL

	base := server.URL
	channel := &model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "Uter Route", BaseURL: &base,
		Key: "sk-test", Models: "visible-a,hidden-a", Group: "default", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId: channel.Id, ModelName: "hidden-a", Provider: "uterroute", PricingStatus: model.ChannelPricingStatusConfigured,
	}).Error)
	// The sync captures a pre-fetch channel fingerprint and compares it with
	// the persisted row. Use the persisted row so gorm's normalization of empty
	// settings is identical on both sides of the guard.
	require.NoError(t, db.First(channel, channel.Id).Error)

	written, _, err := SyncGenericChannelPricingWithModels(context.Background(), channel)
	require.Error(t, err, "shared engine must refuse Uter Route channels")
	require.Equal(t, 0, written, "shared engine must not write any row for Uter Route")

	var stored model.Channel
	require.NoError(t, db.First(&stored, channel.Id).Error)
	assert.Equal(t, "visible-a,hidden-a", stored.Models, "manual model selection is an absolute boundary")

	var rows []model.ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ?", channel.Id).Find(&rows).Error)
	for _, row := range rows {
		assert.NotEqual(t, "newapi-compatible", row.Provider,
			"shared engine must never leave newapi-compatible rows on Uter Route")
	}
}

// Uter Route 渠道（type 65）即使 Base URL 指向白标中继主机，通用引擎也必须
// 拒绝它；此前的按主机判断让通用同步双写 provider=newapi-compatible 行，导致
// 编辑渠道「已获取价格」每个模型出现两行（第二行官方价不可用）。
func TestUterRouteChannelTypeIsRefusedByGenericSync(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelModelPricing{}, &model.ChannelPricingHistory{}, &model.ChannelSyncState{},
		&model.Option{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}, &model.BillingFinancialLedger{},
		&model.SystemTask{}, &model.SystemTaskLock{}, &model.PricingRelease{},
	))
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/pricing", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"pricing_version":"t1","data":[
			{"model_name":"m-a","vendor_id":1,"quota_type":0,"model_ratio":2.5,"completion_ratio":5}
		],"vendors":[{"id":1,"name":"V"}],"group_ratio":{"VIP0":1},"usable_group":{"VIP0":""}}`))
	}))
	t.Cleanup(server.Close)

	base := server.URL
	channel := &model.Channel{Type: constant.ChannelTypeUterRoute, Name: "route", BaseURL: &base, Key: "sk-route", Models: "m-a", Group: "VIP0", Status: 1}
	require.NoError(t, db.Create(channel).Error)
	// A stale row left behind by the old host-blind generic sync.
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId: channel.Id, Provider: "newapi-compatible", ModelName: "m-a", Currency: "USD",
		OfficialPricing: `{"model_name":"m-a"}`, PricingSource: "newapi:/api/pricing", PricingStatus: "configured",
	}).Error)

	written, _, err := SyncGenericChannelPricingWithModels(context.Background(), channel)
	require.Error(t, err, "generic sync must refuse dedicated Uter Route channels")
	require.Equal(t, 0, written, "generic sync must not write rows for Uter Route")

	var rows []model.ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ?", channel.Id).Find(&rows).Error)
	require.Len(t, rows, 1, "shared engine must leave the pre-existing row untouched")
	assert.Equal(t, "newapi-compatible", rows[0].Provider,
		"shared engine must not mutate rows; stale-row cleanup belongs to the dedicated Uter Route sync")
}

// 收口：三类 Uter 自有渠道必须由同一判定识别，禁止 newapi 通用文档同步落行。
func TestIsUterOwnedPricingChannelCoversAllDedicatedTypes(t *testing.T) {
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{
		UterRouteUpstreamURLOption: "https://dreamrouter.test",
		UterAPIUpstreamURLOption:   "https://api.uterapi.test",
	}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	// Dedicated types are authoritative regardless of host.
	for _, channelType := range []int{
		constant.ChannelTypeUter,
		constant.ChannelTypeUterAPI,
		constant.ChannelTypeUterRoute,
	} {
		assert.True(t, IsUterOwnedPricingChannel(channelType, "https://unrelated.example"),
			"channel type %d must always be Uter-owned", channelType)
	}
	// Legacy channels are still caught by host.
	assert.True(t, IsUterOwnedPricingChannel(constant.ChannelTypeOpenAI, "https://api.dreamrouter.test"))
	assert.True(t, IsUterOwnedPricingChannel(constant.ChannelTypeNewAPI, "https://x.api.uterapi.test"))
	// A genuine third-party channel stays on the generic sync.
	assert.False(t, IsUterOwnedPricingChannel(constant.ChannelTypeOpenAI, "https://api.openai.com"))
}

// 收口：Uter Route(type 65) 即使指向非标准主机，通用同步也必须拒绝它，
// 绝不能写出 provider=newapi-compatible / source=newapi 的行。
func TestUterRouteTypeNeverWritesGenericPricingRows(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelModelPricing{}, &model.ChannelPricingHistory{}, &model.ChannelSyncState{},
		&model.Option{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}, &model.BillingFinancialLedger{},
		&model.SystemTask{}, &model.SystemTaskLock{}, &model.PricingRelease{},
	))
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"pricing_version":"uter-1",
			"group_ratio":{"default":1},"group_group_ratio":{"default":{"claude":0.6}},
			"vendors":[{"id":3,"name":"Vendor"}],
			"data":[{"model_name":"m-a","vendor_id":3,"quota_type":0,"model_ratio":1,"completion_ratio":2,"enable_groups":["claude"]}]}`))
	}))
	t.Cleanup(server.Close)
	common.OptionMap[UterRouteUpstreamURLOption] = server.URL

	base := server.URL
	channel := &model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "uter-ai", BaseURL: &base,
		Key: "sk-test", Models: "m-a", Group: "default", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)
	// A stale generic row from before the ownership gate must be pruned.
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId: channel.Id, Provider: "newapi-compatible", ModelName: "m-a", Currency: "USD",
		OfficialPricing: `{"model_name":"m-a"}`, PricingSource: "newapi:/api/pricing", PricingStatus: "configured",
	}).Error)
	// Compare the pre-fetch identity against the same persisted representation
	// the sync reads back; gorm may normalize empty settings on insert.
	require.NoError(t, db.First(channel, channel.Id).Error)

	written, _, err := SyncGenericChannelPricingWithModels(context.Background(), channel)
	require.Error(t, err, "Uter Route must be refused by the generic engine")
	require.Equal(t, 0, written, "Uter Route must never get generic pricing rows")

	var rows []model.ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ?", channel.Id).Find(&rows).Error)
	require.Len(t, rows, 1, "shared engine must leave the pre-existing row untouched")
	assert.Equal(t, "newapi-compatible", rows[0].Provider,
		"shared engine must not mutate rows; stale-row cleanup belongs to the dedicated Uter Route sync")
}

func TestGenericExpressionInternalPricingUsesDedicatedProviderSource(t *testing.T) {
	encoded := genericExpressionInternalPricing(GenericPricingEntry{
		ModelName: "claude-haiku-4-5", BillingMode: "tiered_expr",
		BillingExpr: `tier("base", p * 1 + c * 5)`,
	}, 100, "uterapi")
	require.NotEmpty(t, encoded)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(encoded, &internal))
	require.Equal(t, "uterapi:/api/pricing#expression", internal.Source)
}

// 待审核价格落库失败时不得推进同步水位，否则该变更既未入审核表、
// 又因水位推进不会被重试，永久丢失（根因#6）。
func TestShouldAdvanceSyncStateAfterReview(t *testing.T) {
	require.True(t, shouldAdvanceSyncStateAfterReview(nil),
		"审核条目成功落库后应推进水位")
	require.False(t, shouldAdvanceSyncStateAfterReview(errors.New("db write failed")),
		"审核条目落库失败时不得推进水位，须留给下次同步重试")
}

// UterRoute(65) 与 Uter-API(64) 共享 catalog 引擎后，网关自称的官方价必须
// 用同一个 rewriteGatewayOfficialPrice 口径清理：金额落到 ChannelPrice，
// Tiers 留给独立权威参考链注入，不能因为 provider 身份不同而跳过。
func TestRewriteGatewayOfficialPriceForUterCatalogProviders(t *testing.T) {
	for _, provider := range []string{"uterapi", "uterroute"} {
		t.Run(provider, func(t *testing.T) {
			input := 3.0
			view := model.ChannelOfficialPricing{
				PriceKind: "OFFICIAL_ABSOLUTE",
				Unit:      "per_1m_token",
				Tiers: []model.ChannelPricingTier{{
					RangeName:          "base",
					Unit:               "per_1m_token",
					InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
				}},
			}

			rewriteGatewayOfficialPriceForProvider(&view, provider)

			require.Empty(t, view.Tiers, "%s gateway amount must not occupy official Tiers", provider)
			require.NotNil(t, view.ChannelPrice, "%s gateway amount must stay as channel quote", provider)
			require.InDelta(t, 3.0, view.ChannelPrice.InputPerMillionUSD.Float64(), 1e-12)
			require.Equal(t, "CHANNEL_QUOTE", view.PriceKind)
		})
	}
}

// UterRoute 的比率/历史/表达式行已有独立 ChannelPrice/InternalPricing；
// 标准清理只清官方侧，不能把 PriceKind 改写成 CHANNEL_QUOTE。
func TestRewriteGatewayOfficialPriceForUterRouteKeepsProvenanceKind(t *testing.T) {
	input := 5.0
	view := model.ChannelOfficialPricing{
		PriceKind: "RATIO_ONLY",
		Unit:      "per_1m_token",
		Tiers: []model.ChannelPricingTier{{
			RangeName:          "base",
			Unit:               "per_1m_token",
			InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
		}},
	}

	rewriteGatewayOfficialPriceForProvider(&view, "uterroute")

	require.Empty(t, view.Tiers)
	require.Equal(t, "RATIO_ONLY", view.PriceKind)
}

// TestSyncPathEmitsCardOriginalPriceForBrandedRows locks the save/sync writer
// to the same ② contract the create-wizard preview already honoured.
//
// The preview kernel (genericChannelPricingRecords) always called
// setBrandedCardOriginalPrice; this mapping-aware writer did not, so a branded
// channel produced card_original_price in the wizard and NULL in the database.
// The 优特官方价 batch basis then resolved to nothing and every model was
// skipped with RULE_BASE_PRICE_MISSING. Two writers must never disagree about
// whether ② exists — it is the single source for that price dimension.
func TestSyncPathEmitsCardOriginalPriceForBrandedRows(t *testing.T) {
	entries := []GenericPricingEntry{
		{
			ModelName:   "claude-haiku-4-5",
			BillingMode: "tiered_expr",
			BillingExpr: `tier("standard", p * 1 + cr * 0.1 + cc * 1.25 + cc1h * 2 + c * 5)`,
		},
	}
	// 用户 2026-12-12 口径：三品牌渠道（含 Uter-API）统一发布六价，均写②面值原价。
	cases := []struct {
		provider string
		wantCard bool
	}{
		{UterClaudeProviderID, true},
		{UterGPTProviderID, true},
		{UterAPIProviderID, true},
	}
	for _, tc := range cases {
		records := GenericChannelPricingRecordsWithMapping(
			11, []string{"claude-haiku-4-5"}, entries, time.Unix(100, 0),
			500000, true, tc.provider, "",
		)
		require.Len(t, records, 1, tc.provider)
		var official model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
		if !tc.wantCard {
			assert.Nil(t, official.CardOriginalPrice,
				"%s must not invent ② for legacy channels", tc.provider)
			continue
		}
		require.NotNil(t, official.CardOriginalPrice,
			"%s must emit ② on the sync path, not only in the preview", tc.provider)
		require.NotNil(t, official.CardOriginalPrice.InputPerMillionUSD)
		assert.InDelta(t, 1, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
		require.NotNil(t, official.CardOriginalPrice.OutputPerMillionUSD)
		assert.InDelta(t, 5, official.CardOriginalPrice.OutputPerMillionUSD.Float64(), 1e-9)
	}
}
