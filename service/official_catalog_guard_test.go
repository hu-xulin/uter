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
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOfficialCatalogSingleSourceGuards(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		require.NoError(t, err, "读取守卫文件失败: %s", path)
		return string(data)
	}

	catalog := read("official_catalog.go")
	require.Equal(t, 1, strings.Count(catalog, "func ResolveOfficialCatalogWithInputs("),
		"官方价成品只能有一个拼装实现")

	controllerPricing := read("../controller/pricing.go")
	assert.NotContains(t, controllerPricing, "var officialTokenDimensionKeys",
		"展示层不得保留第二套官方价维度合并清单")

	monitor := read("upstream_monitor_cost.go")
	assert.NotContains(t, monitor, "snapshotOfficialReferencesAllowStale(",
		"监测探针不得自行拼官方采集层")

	generic := read("generic_upstream_pricing.go")
	assert.NotContains(t, generic, "cache.snapshotProvenance(",
		"自动更新不得自行读官方缓存构造第二套权威价")
	assert.Contains(t, generic, `ResolveOfficialCatalog("", OfficialAuthoritative)`)

	batch := read("channel_batch_pricing.go")
	assert.Contains(t, batch, "authoritativeOfficialReferences()")

	assert.Equal(t, 1, strings.Count(read("../controller/official_price_usd.go"), "func expandOfficialPricesUSD("),
		"官方价 USD 展开只能有一个实现")
	assert.Equal(t, 1, strings.Count(read("../model/pricing.go"), "func channelPriceDisplayView("),
		"渠道价显示转换只能有一个实现")
	assert.Equal(t, 1, strings.Count(batch, "func ApplyChannelBatchPricingWithOptions("),
		"售价写入只能有一个入口")
}
