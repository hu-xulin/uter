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
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

type batchComparisonResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Results []PricingComparisonBatchResult `json:"results"`
	} `json:"data"`
}

func comparisonBatchContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/pricing/comparison/batch", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c, w
}

func installComparisonBatchFixtures(t *testing.T) {
	t.Helper()
	previousPricing := comparisonPricingProvider
	previousOfficial := comparisonOfficialPricesProvider
	comparisonPricingProvider = func() []model.Pricing {
		return []model.Pricing{
			{
				ModelName:      "claude-sonnet-5",
				ModelRatio:     0.5,
				EnableGroup:    []string{"default"},
				ChannelIDs:     []int{42},
				PricingVersion: "v1",
			},
			{
				ModelName:      "claude-opus-5",
				ModelRatio:     1.2,
				EnableGroup:    []string{"default"},
				ChannelIDs:     []int{42},
				PricingVersion: "v1",
			},
		}
	}
	comparisonOfficialPricesProvider = func(string) (map[string]map[string]float64, error) {
		return map[string]map[string]float64{
			"claude-sonnet-5": {"model_ratio": 1.0},
			"claude-opus-5":   {"model_ratio": 2.0},
		}, nil
	}
	t.Cleanup(func() {
		comparisonPricingProvider = previousPricing
		comparisonOfficialPricesProvider = previousOfficial
	})
}

// 输入来源 × 值形态：非法 JSON、空数组、空白模型名、超上限都必须 fail-closed。
func TestGetPricingComparisonBatchRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{name: "malformed json", body: `{`},
		{name: "empty models", body: `{"models":[]}`},
		{name: "missing models", body: `{}`},
		{name: "invalid at", body: `{"models":[{"model_name":"claude-sonnet-5"}],"at":"not-a-time"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, w := comparisonBatchContext(tc.body)
			GetPricingComparisonBatch(c)
			assert.Equal(t, 400, w.Code)
		})
	}
}

// 空白模型名被忽略而非伪造一个空模型结果，但仍保持 200 与空结果数组。
func TestGetPricingComparisonBatchIgnoresBlankModelNames(t *testing.T) {
	installComparisonBatchFixtures(t)
	c, w := comparisonBatchContext(`{"models":[{"model_name":"  "},{"model_name":""}]}`)
	GetPricingComparisonBatch(c)
	require.Equal(t, 200, w.Code)
	var response batchComparisonResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.True(t, response.Success)
	assert.Empty(t, response.Data.Results)
}

func TestGetPricingComparisonBatchRejectsOversizedRequest(t *testing.T) {
	body := `{"models":[` + strings.TrimSuffix(strings.Repeat(`{"model_name":"m"},`, maxPricingComparisonBatchSize+1), ",") + `]}`
	c, w := comparisonBatchContext(body)
	GetPricingComparisonBatch(c)
	assert.Equal(t, 400, w.Code)
}

// 字段联动：批量结果顺序对应请求顺序，未知模型保持 NOT_COMPARABLE，
// 不因为某一项缺失而错位到相邻模型。
func TestGetPricingComparisonBatchPreservesOrderAndUnknownModels(t *testing.T) {
	installComparisonBatchFixtures(t)
	at := time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC)
	body := `{"models":[` +
		`{"model_name":"unknown-model","channel_id":42},` +
		`{"model_name":"claude-opus-5","channel_id":42},` +
		`{"model_name":"claude-sonnet-5","channel_id":42}` +
		`],"group":"all","dimension":"input","at":"` + at.Format(time.RFC3339) + `"}`

	c, w := comparisonBatchContext(body)
	GetPricingComparisonBatch(c)
	require.Equal(t, 200, w.Code)

	var response batchComparisonResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	require.True(t, response.Success)
	require.Len(t, response.Data.Results, 3)

	assert.Equal(t, "unknown-model", response.Data.Results[0].ModelName)
	assert.Equal(t, "NOT_COMPARABLE", response.Data.Results[0].Result.Badge.Basis)
	assert.Equal(t, "claude-opus-5", response.Data.Results[1].ModelName)
	assert.Equal(t, "claude-sonnet-5", response.Data.Results[2].ModelName)
	for _, item := range response.Data.Results {
		assert.Equal(t, 42, item.ChannelID)
		assert.Equal(t, "all", item.Result.Group)
		assert.Equal(t, "input", item.Result.Dimension)
		assert.Equal(t, at.UTC().Format(time.RFC3339), item.Result.At)
	}
}

// 状态流：批量接口与单模型接口共用 computePricingComparison，逐字段一致。
func TestGetPricingComparisonBatchMatchesSingleModel(t *testing.T) {
	installComparisonBatchFixtures(t)
	at := time.Date(2026, 12, 5, 11, 0, 0, 0, time.UTC)

	singleContext, singleWriter := comparisonContext("model=claude-sonnet-5&channel_id=42&group=all&dimension=input&at=" + at.Format(time.RFC3339))
	GetPricingComparison(singleContext)
	require.Equal(t, 200, singleWriter.Code)
	var single struct {
		Data service.PricingComparisonResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(singleWriter.Body.Bytes(), &single))

	body := `{"models":[{"model_name":"claude-sonnet-5","channel_id":42}],"group":"all","dimension":"input","at":"` + at.Format(time.RFC3339) + `"}`
	batchContext, batchWriter := comparisonBatchContext(body)
	GetPricingComparisonBatch(batchContext)
	require.Equal(t, 200, batchWriter.Code)
	var batch batchComparisonResponse
	require.NoError(t, json.Unmarshal(batchWriter.Body.Bytes(), &batch))
	require.Len(t, batch.Data.Results, 1)

	assert.Equal(t, single.Data, batch.Data.Results[0].Result)
}

// 端到端：官方价版本冲突时整批 fail-closed，不返回任何局部结果。
func TestGetPricingComparisonBatchFailsClosedOnStalePrices(t *testing.T) {
	previousPricing := comparisonPricingProvider
	previousOfficial := comparisonOfficialPricesProvider
	comparisonPricingProvider = func() []model.Pricing { return nil }
	comparisonOfficialPricesProvider = func(string) (map[string]map[string]float64, error) {
		return nil, assert.AnError
	}
	t.Cleanup(func() {
		comparisonPricingProvider = previousPricing
		comparisonOfficialPricesProvider = previousOfficial
	})

	c, w := comparisonBatchContext(`{"models":[{"model_name":"claude-sonnet-5"}]}`)
	GetPricingComparisonBatch(c)
	assert.Equal(t, 503, w.Code)
	assert.Contains(t, w.Body.String(), "PRICING_VERSION_CONFLICT")
	assert.NotContains(t, w.Body.String(), `"results"`)
}
