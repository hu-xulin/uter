package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// Regression: Bailian image models publish two per-image rates — an input
// (image prompt) price and an output (generated image) price. Both normalise
// to unit `per_image`, and the input row appears first in the help-center
// table. `fetchAlibabaOfficialReference` used `if _, exists` on
// `official_price_per_image`, so the ¥0.02 input price won permanently and the
// real ¥0.18/¥0.25 generation price was discarded. The plaza then compared
// sale prices against an ~11x-too-low official basis (qwen-image-3.0/pro).
//
// The fixture mirrors the real two-column table for qwen-image-3.0-pro:
// Beijing region, input ¥0.02/image, output ¥0.25/image.
func TestFetchAlibabaOfficialReferencePerImagePrefersGenerationPrice(t *testing.T) {
	markdown := `
<Tabs>
  <Tab title="华北2（北京）">
    <table>
      <thead><tr><th>模型 ID（Model ID）</th><th>输入单价（每张）</th><th>输出单价（每张）</th></tr></thead>
      <tbody>
        <tr><td>qwen-image-3.0-pro</td><td>0.02元</td><td>0.25元</td></tr>
      </tbody>
    </table>
  </Tab>
</Tabs>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(markdown))
	}))
	defer server.Close()

	prices, err := fetchAlibabaOfficialReference(context.Background(), server.URL)
	require.NoError(t, err)
	entry, ok := prices["qwen-image-3.0-pro"]
	require.True(t, ok, "image model must be present in official reference")
	// ¥0.25 ÷ 6.68 = $0.037425 — the GENERATION price, not ¥0.02 ($0.002994).
	ratio := operation_setting.USDExchangeRate
	require.InDelta(t, 0.25/ratio, entry["official_price_per_image"], 1e-9,
		"official per-image basis must be the output/generation price")
}

// Same class: a model that only documents an input per-image price (no
// generation row) must still resolve to that input price — the fix must not
// drop legitimate single-dimension models while preferring output.
func TestFetchAlibabaOfficialReferencePerImageFallsBackToInputPrice(t *testing.T) {
	markdown := `
<Tabs>
  <Tab title="华北2（北京）">
    <table>
      <thead><tr><th>模型 ID（Model ID）</th><th>输入单价（每张）</th></tr></thead>
      <tbody>
        <tr><td>image-input-only</td><td>0.02元</td></tr>
      </tbody>
    </table>
  </Tab>
</Tabs>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(markdown))
	}))
	defer server.Close()

	prices, err := fetchAlibabaOfficialReference(context.Background(), server.URL)
	require.NoError(t, err)
	entry, ok := prices["image-input-only"]
	require.True(t, ok)
	ratio := operation_setting.USDExchangeRate
	require.InDelta(t, 0.02/ratio, entry["official_price_per_image"], 1e-9)
}
