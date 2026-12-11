package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// 自定义渠道可手动拉取 /api/pricing：价格与计费表达式写入渠道定价，
// 同步结果按渠道记录。
func TestSyncGenericChannelPricingHandler(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelSetting{},
		&model.ChannelModelPricing{}, &model.ChannelPricingHistory{},
	))

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":[
			{"model_name":"m-a","billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 1 + c * 2)"},
			{"model_name":"m-b","billing_mode":"tiered_expr","billing_expr":"tier(\"base\", fixed(0.02)) * image_count"}
		]}`))
	}))
	t.Cleanup(server.Close)

	base := server.URL
	channel := &model.Channel{
		Type: constant.ChannelTypeOpenAI, Name: "Uter-API", BaseURL: &base,
		Key: "sk-test", Models: "", Group: "default", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/channel/%d/upstream/prices/sync", channel.Id),
		strings.NewReader(`{"apply_models":true}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "id", Value: fmt.Sprintf("%d", channel.Id)}}

	SyncGenericChannelPricing(ctx)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	identity := model.ChannelPricingIdentity{ChannelId: channel.Id, ModelName: "m-a"}
	row, err := model.GetChannelModelPricingFor(identity)
	require.NoError(t, err)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
	assert.Equal(t, model.ChannelPricingModeTieredExpr, internal.Mode)
	assert.Contains(t, internal.BillingExpr, "tier(\"base\"")

	var stored model.Channel
	require.NoError(t, db.First(&stored, channel.Id).Error)
	assert.Equal(t, "m-a,m-b", stored.Models, "apply_models imports the catalogue ids")

	states, err := model.ListChannelSyncStates(channel.Id)
	require.NoError(t, err)
	require.Len(t, states, 1)
	assert.Equal(t, model.ChannelSyncTypePrices, states[0].SyncType)
	assert.Equal(t, 2, states[0].Written)
	assert.Equal(t, 2, states[0].Fetched)
	assert.Positive(t, states[0].LastSuccessAt)
}

// 立即更新按钮只刷新指定渠道，并沿用定时任务的定价写入路径。
func TestRunChannelPricingUpdateNowHandler(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelSetting{},
		&model.ChannelModelPricing{}, &model.ChannelPricingHistory{},
		&model.ChannelPricingReview{}, &model.Option{},
	))

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":[{"model_name":"m-now","billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 2)"}]}`))
	}))
	t.Cleanup(server.Close)

	base := server.URL
	channel := &model.Channel{
		Type: constant.ChannelTypeOpenAI, Name: "generic-now", BaseURL: &base,
		Key: "sk-test", Models: "m-now", Group: "default", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(
		http.MethodPost,
		fmt.Sprintf("/api/channel/%d/model_pricing/schedule/run", channel.Id),
		nil,
	)
	ctx.Params = gin.Params{{Key: "id", Value: fmt.Sprintf("%d", channel.Id)}}

	RunChannelPricingUpdateNow(ctx)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	row, err := model.GetChannelModelPricingFor(model.ChannelPricingIdentity{
		ChannelId: channel.Id, ModelName: "m-now",
	})
	require.NoError(t, err)
	assert.Equal(t, model.ChannelPricingStatusConfigured, row.PricingStatus)
}

// 创建/编辑渠道展示的 upstream_quote 必须直接复用保存后的真实渠道价，
// 不得退回官方价或纯汇率换算价。
func TestChannelUpstreamQuoteUsesTrueChannelPriceForUterAPI(t *testing.T) {
	value := 0.164864
	official := model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		Source:   "uterapi:/api/pricing",
		ChannelPrice: &model.ChannelPricingTier{
			Unit:               "per_1m_token",
			InputPerMillionUSD: model.MoneyFromFloatPtr(&value),
		},
	}
	encoded, err := common.Marshal(official)
	require.NoError(t, err)

	quote := channelUpstreamQuote(model.ChannelModelPricing{
		OfficialPricing: string(encoded),
	}, &official)
	require.NotNil(t, quote)
	assert.Equal(t, "CHANNEL_DISCOUNT", quote.PriceBasis)
	assert.Equal(t, "uterapi:/api/pricing", quote.Source)
	require.NotNil(t, quote.InputPerMillionUSD)
	assert.InDelta(t, value, quote.InputPerMillionUSD.Float64(), 1e-12)
}

// 只有官方标价而没有真实渠道报价时，upstream_quote 必须为空。
// 官方参考价不属于渠道报价字段，不能以任何 basis 回填。
func TestChannelUpstreamQuoteNeverFallsBackToOfficialPrice(t *testing.T) {
	officialInput := model.MoneyFromFloat(10)
	officialOutput := model.MoneyFromFloat(50)

	official := &model.ChannelOfficialPricing{
		Currency: "USD",
		Source:   "https://vendor.example/pricing",
		Tiers: []model.ChannelPricingTier{
			{
				RangeName:           "default",
				Unit:                "per_1m_token",
				InputPerMillionUSD:  &officialInput,
				OutputPerMillionUSD: &officialOutput,
			},
		},
	}

	row := model.ChannelModelPricing{
		ChannelId:     100,
		Provider:      "generic",
		ModelName:     "test-model",
		PricingSource: "vendor-official",
	}

	quote := channelUpstreamQuote(row, official)

	require.Nil(t, quote, "official price must never be returned as upstream channel quote")
}

// 真实渠道报价仍必须从渠道专用字段返回，且保留其来源身份。
func TestChannelUpstreamQuotePreservesRealChannelPrice(t *testing.T) {
	channelInput := model.MoneyFromFloat(0.12)
	channelOutput := model.MoneyFromFloat(0.48)

	official := &model.ChannelOfficialPricing{
		Currency: "USD",
		Source:   "uterapi:/api/pricing",
		ChannelPriceTiers: []model.ChannelPricingTier{
			{
				RangeName:           "default",
				Unit:                "per_1m_token",
				InputPerMillionUSD:  &channelInput,
				OutputPerMillionUSD: &channelOutput,
			},
		},
	}

	row := model.ChannelModelPricing{
		ChannelId: 100,
		Provider:  "uterapi",
		ModelName: "test-model",
	}

	quote := channelUpstreamQuote(row, official)

	require.NotNil(t, quote)
	require.Equal(t, "CHANNEL_CATALOG", quote.PriceBasis)
	require.Equal(t, "uterapi:/api/pricing", quote.Source)
	require.NotNil(t, quote.InputPerMillionUSD)
	require.InDelta(t, 0.12, quote.InputPerMillionUSD.Float64(), 1e-9)
}

// 官方价与真实渠道价同时存在时，渠道报价只能来自渠道专用字段。
func TestChannelUpstreamQuoteUsesChannelFieldWhenBothPricesExist(t *testing.T) {
	officialInput := model.MoneyFromFloat(10)
	channelInput := model.MoneyFromFloat(0.12)

	official := &model.ChannelOfficialPricing{
		Currency: "USD",
		Source:   "uterapi:/api/pricing",
		Tiers: []model.ChannelPricingTier{{
			Unit: "per_1m_token", InputPerMillionUSD: &officialInput,
		}},
		ChannelPrice: &model.ChannelPricingTier{
			Unit: "per_1m_token", InputPerMillionUSD: &channelInput,
		},
	}

	quote := channelUpstreamQuote(model.ChannelModelPricing{
		Provider: "uterapi",
	}, official)

	require.NotNil(t, quote)
	require.Equal(t, "CHANNEL_DISCOUNT", quote.PriceBasis)
	require.NotNil(t, quote.InputPerMillionUSD)
	require.InDelta(t, 0.12, quote.InputPerMillionUSD.Float64(), 1e-9)
	require.NotEqual(t, 10.0, quote.InputPerMillionUSD.Float64())
}

// Uter Route 无 ratio、无解析价时不得由官方价生成渠道报价。
func TestChannelUpstreamQuoteUterRouteWithoutRatioReturnsNil(t *testing.T) {
	officialInput := model.MoneyFromFloat(10)
	official := &model.ChannelOfficialPricing{
		Currency: "USD",
		Tiers:    []model.ChannelPricingTier{{Unit: "per_1m_token", InputPerMillionUSD: &officialInput}},
	}

	quote := channelUpstreamQuote(model.ChannelModelPricing{
		Provider:        "uterroute",
		OfficialPricing: `{"model_name":"no-ratio"}`,
	}, official)

	require.Nil(t, quote)
}

// Uter Route 的 model_ratio 仍保留 DERIVED_FROM_RATIOS 数值语义。
func TestChannelUpstreamQuoteKeepsUterRouteDerivedIdentity(t *testing.T) {
	ratio := 2.5
	raw, err := common.Marshal(service.UpstreamModelRecord{
		ProviderID: "uterroute", ModelName: "ratio-only", ModelRatio: &ratio,
	})
	require.NoError(t, err)

	quote := channelUpstreamQuote(model.ChannelModelPricing{
		Provider: "uterroute", OfficialPricing: string(raw),
	}, nil)

	require.NotNil(t, quote)
	require.Equal(t, "DERIVED_FROM_RATIOS", quote.PriceBasis)
	require.NotNil(t, quote.InputPerMillionUSD)
	require.InDelta(t, 5.0, quote.InputPerMillionUSD.Float64(), 1e-9)
}

// 时间门控促销表达式（gemini-4-carbon / gemini-4-argon）的首档是过期的
// discount 促销档，权威的 ChannelPrice 才是当前生效档。upstream_quote 的
// 顶层展示值必须取 ChannelPrice，否则②渠道原价（peak 默认档）与④渠道售价
// （discount 促销档）档位错配，折扣比例被算成 3折而非 6折。
// Tiers 数组仍须保留全部档位供详情页展示，只换顶层代表值。
func TestChannelUpstreamQuoteTimeGatedUsesChannelPriceAsTopTier(t *testing.T) {
	cases := []struct {
		name         string
		channelPrice float64
		firstTier    float64
		original     float64
	}{
		{name: "gemini-4-carbon", channelPrice: 2.4, firstTier: 1.2, original: 4},
		{name: "gemini-4-argon-gemini", channelPrice: 2.4, firstTier: 1.2, original: 4},
		{name: "gemini-4-argon-gemini-uc", channelPrice: 3.0, firstTier: 1.5, original: 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			official := &model.ChannelOfficialPricing{
				Currency: "USD", Unit: "expression", Source: "uterroute-expression",
				// ④渠道售价：当前生效档（peak），权威值。
				ChannelPrice: &model.ChannelPricingTier{
					Unit: "per_1m_token", RangeName: "channel",
					InputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(tc.channelPrice)),
				},
				// 多档真值：首档是 10-11 月 discount 促销档，当前已过期。
				ChannelPriceTiers: []model.ChannelPricingTier{
					{
						Unit: "per_1m_token", RangeName: "discount",
						InputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(tc.firstTier)),
					},
					{
						Unit: "per_1m_token", RangeName: "peak",
						InputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(tc.channelPrice)),
					},
				},
				// ②渠道原价 / ③优特原价：官方默认档 peak=4，不随促销档缩放。
				CardOriginalPrice: &model.ChannelPricingTier{
					Unit: "per_1m_token", RangeName: "card_original",
					InputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(tc.original)),
				},
				ChannelOriginalPrice: &model.ChannelPricingTier{
					Unit: "per_1m_token", RangeName: "card_original",
					InputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(tc.original)),
				},
			}
			quote := channelUpstreamQuote(model.ChannelModelPricing{
				Provider: "uterroute", ModelName: tc.name,
			}, official)
			require.NotNil(t, quote)
			require.NotNil(t, quote.InputPerMillionUSD)
			assert.InDelta(t, tc.channelPrice, quote.InputPerMillionUSD.Float64(), 1e-9,
				"顶层渠道售价须为当前生效档 ChannelPrice，不能取过期促销首档")
			// tiers 数组仍保留全部档位供详情页展示。
			require.Len(t, quote.Tiers, 2)
			assert.InDelta(t, tc.firstTier, quote.Tiers[0].InputPerMillionUSD.Float64(), 1e-9)
			assert.InDelta(t, tc.channelPrice, quote.Tiers[1].InputPerMillionUSD.Float64(), 1e-9)
		})
	}
}

// gemini-3.1-flash-lite 的存量行里 channel_price_tiers[0].cache 被旧的
// cache_storage 覆盖 bug 污染成 0.375，而权威 ChannelPrice.cache 是正确的
// 0.01875（= 官网 0.025 × 分组 0.75）。upstream_quote 顶层必须取 ChannelPrice，
// 使④渠道售价与 cache 维度折扣正确，不被存量脏 tiers 拖累。
func TestChannelUpstreamQuoteGemini31FlashLiteIgnoresStaleDirtyTier(t *testing.T) {
	official := &model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token", Source: "uterroute-expression",
		ChannelPrice: &model.ChannelPricingTier{
			Unit: "per_1m_token", RangeName: "base",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(floatPtr(0.1875)),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(1.125)),
			CachePerMillionUSD:  model.MoneyFromFloatPtr(floatPtr(0.01875)),
		},
		ChannelPriceTiers: []model.ChannelPricingTier{
			{
				Unit: "per_1m_token", RangeName: "mirror_group",
				InputPerMillionUSD:  model.MoneyFromFloatPtr(floatPtr(0.1875)),
				OutputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(1.125)),
				// 存量脏数据：cache_storage 0.5×0.75 覆盖了 cache_read。
				CachePerMillionUSD: model.MoneyFromFloatPtr(floatPtr(0.375)),
			},
		},
		CardOriginalPrice: &model.ChannelPricingTier{
			Unit: "per_1m_token", RangeName: "card_original",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(floatPtr(0.25)),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(1.5)),
			CachePerMillionUSD:  model.MoneyFromFloatPtr(floatPtr(0.025)),
		},
	}
	quote := channelUpstreamQuote(model.ChannelModelPricing{
		Provider: "uterroute", ModelName: "gemini-3.1-flash-lite",
	}, official)
	require.NotNil(t, quote)
	require.NotNil(t, quote.CachePerMillionUSD)
	assert.InDelta(t, 0.01875, quote.CachePerMillionUSD.Float64(), 1e-9,
		"④渠道售价 cache 必须取权威 ChannelPrice，不能被存量脏 tiers[0] 的 0.375 污染")
	assert.InDelta(t, 0.1875, quote.InputPerMillionUSD.Float64(), 1e-9)
}

// 上游分组可设置/清除，用于把供应商分组倍率折算成采购成本。
func TestGenericUpstreamBillingGroupHandlers(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Option{}))

	base := "https://api.uter.ai"
	channel := &model.Channel{
		Type: constant.ChannelTypeOpenAI, Name: "Uter-API", BaseURL: &base,
		Key: "sk-test", Models: "m-a", Group: "default", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/channel/%d/upstream_billing_group", channel.Id),
		strings.NewReader(`{"group":"Claude-稳定"}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "id", Value: fmt.Sprintf("%d", channel.Id)}}
	SetGenericUpstreamBillingGroup(ctx)
	assert.Equal(t, "Claude-稳定", service.GetGenericUpstreamBillingGroup(channel.Id))

	recorder := httptest.NewRecorder()
	getCtx, _ := gin.CreateTestContext(recorder)
	getCtx.Request = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/channel/%d/upstream_billing_group", channel.Id), nil)
	getCtx.Params = gin.Params{{Key: "id", Value: fmt.Sprintf("%d", channel.Id)}}
	GetGenericUpstreamBillingGroup(getCtx)
	assert.Contains(t, recorder.Body.String(), "Claude-稳定")

	clearCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	clearCtx.Request = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/channel/%d/upstream_billing_group", channel.Id),
		strings.NewReader(`{"group":""}`))
	clearCtx.Request.Header.Set("Content-Type", "application/json")
	clearCtx.Params = gin.Params{{Key: "id", Value: fmt.Sprintf("%d", channel.Id)}}
	SetGenericUpstreamBillingGroup(clearCtx)
	assert.Empty(t, service.GetGenericUpstreamBillingGroup(channel.Id))
}
