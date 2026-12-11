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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// The create wizard has no channel row. Every provider must fail closed when
// the fields its fetcher needs are absent, instead of writing a draft or
// guessing a default endpoint.
func TestPreviewChannelPriceRowsFailsClosedWithoutCredentials(t *testing.T) {
	cases := []struct {
		name     string
		input    ChannelPricePreviewInput
		contains string
	}{
		{
			name: "uterapi without group",
			input: ChannelPricePreviewInput{
				Type: constant.ChannelTypeUterAPI,
				Keys: []string{"test-key"},
			},
			contains: "billing group is required",
		},
		{
			name: "generic without base url",
			input: ChannelPricePreviewInput{
				Type: 1,
				Keys: []string{"test-key"},
			},
			contains: "channel base URL is required",
		},
		{
			name: "generic without key",
			input: ChannelPricePreviewInput{
				Type:    1,
				BaseURL: "https://upstream.example",
			},
			contains: "upstream API key is empty",
		},
		{
			name: "bailian without key",
			input: ChannelPricePreviewInput{
				Type:    constant.ChannelTypeUterBailian,
				BaseURL: "https://dashscope.aliyuncs.com",
			},
			contains: "bailian API key is empty",
		},
		{
			name: "legacy Ali 17 without key uses generic path",
			input: ChannelPricePreviewInput{
				Type:    constant.ChannelTypeAli,
				BaseURL: "https://dashscope.aliyuncs.com",
			},
			contains: "upstream API key is empty",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := PreviewChannelPriceRows(context.Background(), tc.input)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.contains)
			assert.Empty(t, rows)
		})
	}
}

func TestNormalizePreviewModelNames(t *testing.T) {
	got := normalizePreviewModelNames([]string{
		" model-a ", "", "model-b", "model-a", "   ", "model-c",
	})
	assert.Equal(t, []string{"model-a", "model-b", "model-c"}, got)
}

func TestFilterPreviewRowsToModels(t *testing.T) {
	rows := []model.ChannelModelPricing{
		{ModelName: "model-a"},
		{ModelName: "model-b"},
		{ModelName: "model-a", Provider: "bailian"},
	}

	filtered := filterPreviewRowsToModels(rows, []string{"model-a"})
	require.Len(t, filtered, 2)
	assert.Equal(t, "model-a", filtered[0].ModelName)
	assert.Equal(t, "bailian", filtered[1].Provider)
	assert.Equal(t, 0, filtered[0].ChannelId)

	// An empty selection keeps the full preview: the fetcher already narrowed
	// the catalogue to the provider's advertised models.
	assert.Len(t, filterPreviewRowsToModels(rows, nil), 3)
}

func TestPreviewRecordToPricingRowProviderFollowsRecord(t *testing.T) {
	row := PreviewRecordToPricingRow(model.ChannelOfficialPricingRecord{
		Provider:        "bailian",
		ModelName:       "qwen-preview",
		Source:          "bailian:/pricing",
		FetchedAt:       42,
		InternalPricing: "not-a-price",
	})
	assert.Equal(t, "bailian", row.Provider)
	assert.Equal(t, 0, row.ChannelId)
	assert.Equal(t, "qwen-preview", row.ModelName)
	assert.Equal(t, int64(42), row.FetchedAt)
	assert.Equal(t, "not-a-price", row.InternalPricing)

	fallback := PreviewRecordToPricingRow(model.ChannelOfficialPricingRecord{
		ModelName: "uter-model",
	})
	assert.Equal(t, "uterapi", fallback.Provider)
	assert.Equal(t, "uterapi:/api/pricing", fallback.PricingSource)
}

// 只读预览必须原样投影权威 record 的⑤采购成本契约，不能在转换行形状时
// 丢字段；needs_review 只阻断⑥计费，不得让⑤在六价表里显示「未配置」。
func TestPreviewRecordToPricingRowKeepsPurchaseContract(t *testing.T) {
	purchase := `{"verified":false,"pricing":{"mode":"per_1m_token","input":0.5}}`
	row := PreviewRecordToPricingRow(model.ChannelOfficialPricingRecord{
		ModelName:         "review-model",
		NormalizedPricing: `{"needs_review":true}`,
		InternalPricing:   "",
		PurchasePricing:   purchase,
	})
	assert.Equal(t, model.ChannelPricingStatusNeedsReview, row.PricingStatus)
	assert.Equal(t, purchase, row.PurchasePricing)
}

// Generic create preview must resolve channel aliases to upstream catalogue
// names, then return rows keyed by the alias the relay will bill against.
func TestPreviewChannelPriceRowsResolvesGenericModelMapping(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/pricing", r.URL.Path)
		require.Equal(t, "Bearer preview-key", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(GenericPricingPayload{
			Data: []GenericPricingEntry{{
				ModelName:  "upstream-model",
				ModelRatio: 1, CompletionRatio: 2,
				BillingMode: "per_token",
			}},
			QuotaPerUnit: func() *float64 { v := 500000.0; return &v }(),
		})
	}))
	defer server.Close()

	rows, err := PreviewChannelPriceRows(context.Background(), ChannelPricePreviewInput{
		Type: 1, BaseURL: server.URL, Keys: []string{"preview-key"},
		Models:       []string{"selling-alias"},
		ModelMapping: `{"selling-alias":"upstream-model"}`,
	})
	require.NoError(t, err)
	require.Len(t, rows, 1, "a mapped selling model must not disappear from the create preview")
	assert.Equal(t, "selling-alias", rows[0].ModelName)
	assert.Equal(t, 0, rows[0].ChannelId)
}

// UterRoute 的创建向导只暴露固定的 default 折扣组，前端预览调用不传 group。
// 服务端必须像 GetUterRouteDiscountGroup 一样用 default 兜底，否则 Step3
// 报 "billing group is required"，价格表为空、无法创建渠道。
func TestPreviewChannelPriceRowsUterRouteDefaultsGroup(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/pricing" {
			http.NotFound(writer, request)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"pricing_version":"v1","data":[
			{"model_name":"m-a","vendor_id":1,"quota_type":0,"model_ratio":0.5,
			 "completion_ratio":2,"enable_groups":["claude"]}
		],"group_ratio":{"default":1,"claude":0.6},
		 "group_group_ratio":{"default":{"claude":0.6}},
		 "auto_groups":["claude","default"]}`))
	}))
	t.Cleanup(server.Close)

	previous := common.OptionMap
	common.OptionMap = map[string]string{UterRouteUpstreamURLOption: server.URL}
	t.Cleanup(func() { common.OptionMap = previous })

	withFXRate(t, 7)
	withCreditCostRate(t, 1.0304)
	previousRoute := operation_setting.GetUterRouteCreditPurchaseCostRate()
	operation_setting.SetUterRouteCreditPurchaseCostRate(6.886)
	t.Cleanup(func() { operation_setting.SetUterRouteCreditPurchaseCostRate(previousRoute) })

	// UterRoute 的 key 来自优特精选（featured）凭证，不是 Uter-API。
	// 只写入 featured 的单个 slot；若误用 subscription（无 key），会走公开
	// 目录路径并以严格 enable_groups 判定授权，导致 no model is authorized。
	common.OptionMap[ChannelProviderCredentialSlotsOptionKey(ChannelProviderFeaturedPrefix)] =
		`[{"id":"slot-test01","group":"","mode":"single"}]`
	slotKeyOption, slotOK := ChannelProviderSlotAPIKeyOption(ChannelProviderFeaturedPrefix, "slot-test01")
	require.True(t, slotOK)
	common.OptionMap[slotKeyOption] = "saved-key"

	// 前端不传 key / group / discount_group：必须分别用 featured 凭证 + default 兜底。
	rows, err := PreviewChannelPriceRows(context.Background(), ChannelPricePreviewInput{
		Type:    constant.ChannelTypeUterRoute,
		BaseURL: server.URL,
		Models:  []string{"m-a"},
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "m-a", rows[0].ModelName)
}
