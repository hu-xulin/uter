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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// CatalogRegionCase pins the source of price identity: a fetched catalog must
// carry the region derived from the CONFIGURED endpoint, never a hardcoded
// default and never the fallback host used to download the catalog.
type CatalogRegionCase struct {
	name     string
	baseURL  func(serverURL string) string
	expected BailianRegion
}

// TestFetchBailianCatalogSetsRegionFromConfiguredEndpoint is the regression
// lock for the "bailian official pricing page has no unspecified prices"
// failure during channel creation: FetchBailianCatalog used to leave Region
// empty, so official-page matching and billing-record generation both failed
// (preview showed 0 official / 0 channel quotes for every selected model).
func TestFetchBailianCatalogSetsRegionFromConfiguredEndpoint(t *testing.T) {
	allowLocalBailianFixture(t)
	const key = "test-key"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"output":{"total":1,"models":[
			{"model":"qwen-plus","name":"Qwen Plus","prices":[{"range_name":"Default","prices":[
				{"type":"input_token","price":"2","price_unit":"每百万tokens"}
			]}]}
		]}}`))
	}))
	defer server.Close()

	cases := []CatalogRegionCase{
		{
			name:     "local fixture host stays unspecified (fail closed)",
			baseURL:  func(url string) string { return url },
			expected: BailianRegionUnspecified,
		},
		{
			name:     "compatible-mode suffix does not change region derivation",
			baseURL:  func(url string) string { return url + "/compatible-mode/v1" },
			expected: BailianRegionUnspecified,
		},
		{
			name:     "trailing slash does not change region derivation",
			baseURL:  func(url string) string { return url + "/" },
			expected: BailianRegionUnspecified,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := tc.baseURL(server.URL)
			catalog, err := FetchBailianCatalog(context.Background(), input, key)
			require.NoError(t, err)
			require.NotNil(t, catalog)
			assert.Equal(t, BailianRegionOf(input), catalog.Region,
				"Region must be derived from the configured endpoint")
			assert.Equal(t, tc.expected, catalog.Region)
			assert.NotEmpty(t, catalog.Models)
		})
	}
}

// TestBailianRegionDerivationForKnownEndpoints verifies region derivation on
// real Model Studio endpoints. A known region must never be left unspecified,
// because official-price matching and billing records both require it.
func TestBailianRegionDerivationForKnownEndpoints(t *testing.T) {
	cases := []struct {
		name     string
		baseURL  string
		expected BailianRegion
	}{
		{"beijing workspace", "https://ws-test.cn-beijing.maas.aliyuncs.com", BailianRegionBeijing},
		{"singapore workspace", "https://ws-test.ap-southeast-1.maas.aliyuncs.com", BailianRegionSingapore},
		{"hongkong workspace", "https://ws-test.cn-hongkong.maas.aliyuncs.com", BailianRegionHongKong},
		{"germany workspace", "https://ws-test.eu-central-1.maas.aliyuncs.com", BailianRegionGermany},
		{"japan workspace", "https://ws-test.ap-northeast-1.maas.aliyuncs.com", BailianRegionJapan},
		{"us workspace", "https://ws-test.us-east-1.maas.aliyuncs.com", BailianRegionUS},
		{"legacy dashscope beijing", "https://dashscope.aliyuncs.com", BailianRegionBeijing},
		{"legacy dashscope intl", "https://dashscope-intl.aliyuncs.com", BailianRegionSingapore},
		{"legacy dashscope hk", "https://cn-hongkong.dashscope.aliyuncs.com", BailianRegionHongKong},
		{"legacy dashscope us", "https://dashscope-us.aliyuncs.com", BailianRegionUS},
		{"unknown host stays unspecified", "https://ws-test.xx-fake.maas.aliyuncs.com", BailianRegionUnspecified},
		{"configured endpoint with compatible suffix", "https://ws-test.cn-beijing.maas.aliyuncs.com/compatible-mode/v1", BailianRegionBeijing},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, BailianRegionOf(tc.baseURL),
				"FetchBailianCatalog derives Region from BailianRegionOf(configuredBaseURL)")
		})
	}
}
