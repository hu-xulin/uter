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

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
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
				Type:    constant.ChannelTypeAli,
				BaseURL: "https://dashscope.aliyuncs.com",
			},
			contains: "bailian API key is empty",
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
