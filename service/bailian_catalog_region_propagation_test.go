package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestFetchBailianCatalogAssignsRegionFromConfiguredEndpoint 锁住创建/预览路径
// 的目录身份：FetchBailianCatalog 成功返回时必须按规范化后的配置端点设置
// Region。此前 Region 只在 coverage 路径(loadBailianCatalogForCoverage)赋值，
// 而创建/价格预览直接调用 FetchBailianCatalog，导致 catalog.Region 为空，
// ApplyBailianOfficialPricingPage 报 "bailian official pricing page has no
// unspecified prices"，官方价与渠道价同时为 0。
func TestFetchBailianCatalogAssignsRegionFromConfiguredEndpoint(t *testing.T) {
	allowLocalBailianFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"output":{"total":1,"page_no":1,"page_size":100,"models":[{"model":"qwen-plus","name":"Qwen Plus","capabilities":["T"],"prices":[{"range_name":"Default","prices":[{"type":"input_token","price":"0.5","price_unit":"每百万Token","price_name":"输入"}]}]}]}}`))
	}))
	defer server.Close()

	// 注入一个非空的 region resolver，验证 Resolve 结果被写进 catalog。
	original := resolveBailianCatalogRegion
	resolveBailianCatalogRegion = func(baseURL string) BailianRegion {
		require.Equal(t, normalizeBailianBaseURL(server.URL), baseURL, "resolver must receive the normalized configured endpoint")
		return BailianRegionBeijing
	}
	t.Cleanup(func() { resolveBailianCatalogRegion = original })

	catalog, err := FetchBailianCatalog(context.Background(), server.URL, "test-key")
	require.NoError(t, err)
	require.NotNil(t, catalog)
	require.Equal(t, BailianRegionBeijing, catalog.Region,
		"fetched catalog must carry the configured endpoint's region as its price identity")
}

// TestFetchBailianCatalogKeepsUnspecifiedRegionForUnknownHost 验证未知 host 仍
// fail-closed：不得猜北京、不得借用其他区域的官方价。
func TestFetchBailianCatalogKeepsUnspecifiedRegionForUnknownHost(t *testing.T) {
	allowLocalBailianFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"output":{"total":1,"page_no":1,"page_size":100,"models":[{"model":"qwen-plus","name":"Qwen Plus","capabilities":["T"]}]}}`))
	}))
	defer server.Close()

	original := resolveBailianCatalogRegion
	resolveBailianCatalogRegion = func(string) BailianRegion { return BailianRegionUnspecified }
	t.Cleanup(func() { resolveBailianCatalogRegion = original })

	catalog, err := FetchBailianCatalog(context.Background(), server.URL, "test-key")
	require.NoError(t, err)
	require.Equal(t, BailianRegionUnspecified, catalog.Region)
}
