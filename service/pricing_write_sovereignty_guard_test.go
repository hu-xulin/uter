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
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// 静态守卫：监测模块是独立验证器，只读价格表，绝不写价格。
// 一旦有人在监测路径里加回写，就会污染被验证对象，形成同源自证（方案 §12.2）。
func TestMonitorModuleNeverWritesPricingTables(t *testing.T) {
	// 审计 §3.2：原守卫只 glob upstream_monitor*.go，监测逻辑拆分或改名即
	// 失护。改为扫描 service/ 全目录，凡包含监测符号的文件都受同一守卫，
	// 与文件命名解耦。
	entries, err := filepath.Glob("*.go")
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	forbidden := []string{
		"SetChannelInternalPricingFor(",
		"SetChannelInternalPricingWithAudit(",
		"UpsertChannelOfficialPricing(",
		"UpsertChannelOfficialPricingInTx(",
		"UpdateChannelOfficialPricingView(",
		"SetChannelPurchasePricing(",
	}
	monitorMarkers := []string{"UpstreamMonitor", "upstream_monitor", "MonitorReport", "monitorPrice"}
	checked := 0
	for _, path := range entries {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		source, err := os.ReadFile(path)
		require.NoError(t, err)
		text := string(source)
		isMonitor := false
		for _, marker := range monitorMarkers {
			if strings.Contains(text, marker) {
				isMonitor = true
				break
			}
		}
		if !isMonitor {
			continue
		}
		checked++
		for _, token := range forbidden {
			assert.NotContains(t, text, token, "%s 不得写价格表（监测必须独立于被验证对象）", path)
		}
	}
	require.NotZero(t, checked, "监测模块文件未被扫描到，守卫退化为空")
}

// 静态守卫：三处历史直连写入必须改成显式语义入口。review/草稿不得冒充发布，
// 别名继承会写销售价，必须进入版本账本，不能直连普通 upsert。
func TestNoUnclassifiedDirectOfficialPricingWrites(t *testing.T) {
	expected := map[string]string{
		"upstream_uterroute.go":    "model.UpsertChannelOfficialPricingForReview(",
		"uterapi_price_preview.go": "model.UpsertChannelOfficialPricingForDraftSeed(",
		"channel_pricing_alias.go": "commitRedirectAliasPricing(",
	}
	for path, want := range expected {
		source, err := os.ReadFile(path)
		require.NoError(t, err)
		text := string(source)
		assert.NotContains(t, text, "model.UpsertChannelOfficialPricing(",
			"%s 不得直连无语义 upsert", path)
		assert.Contains(t, text, want, "%s 必须调用显式写入口", path)
	}
}

// 静态守卫：priceWriteGuard 分类契约必须在 model 包中保持为新增层，
// 不得修改 ChannelOfficialPricing.PriceKind 的现有字符串取值类型。
func TestPriceKindContractStaysStringCompatible(t *testing.T) {
	source, err := os.ReadFile("../model/channel_model_pricing.go")
	require.NoError(t, err)
	text := string(source)
	assert.Contains(t, text, `PriceKind string `+"`"+`json:"price_kind,omitempty"`,
		"PriceKind 必须保持为 string，兼容历史数据；禁止改为枚举类型")
}

// 行为守卫：自动派生销售价路径必须保留人工价格保护。
// 该测试锁定 SeedBailianInternalPricing 的 overwrite=false 语义：
// 人工/批次价格不得被自动派生覆盖（硬约束 H5）。
func TestBailianSeedPreservesManualPriceWithoutOverwrite(t *testing.T) {
	// 直接锁定判定函数，不依赖数据库：人工 owner 的 source 必须不可替换。
	manualSources := []string{
		`{"source":"manual","input_per_million_usd":1}`,
		`{"source":"batch","input_per_million_usd":1}`,
		`{"source":"review-approved","input_per_million_usd":1}`,
	}
	for _, raw := range manualSources {
		var decoded struct {
			Source string `json:"source"`
		}
		require.NoError(t, json.Unmarshal([]byte(raw), &decoded))
		source := decoded.Source
		assert.False(t, model.PricingOwnerForSource(source) == model.ChannelPricingOwnerAuto,
			"人工来源不得被判为 AUTO：%s", raw)
		assert.False(t, model.ChannelInternalPricingIsAutoDerived(raw), "人工来源不得被判为自动派生：%s", raw)
	}
	// owner 覆盖探针：直接锁定生产真值函数，破坏规则时返回 false（可证伪）。
	assert.True(t, model.ManualPriceProtectionIntact(),
		"owner 覆盖契约探针必须通过（人工价保护可证伪）")
}

// 百炼销售价必须先过写入主权裁决，再交给 batch_pricing_config 规则引擎；
// 源码中不得再出现官方目录直写销售价的调用，否则 H2 旁路会复发。
func TestBailianSalePriceWritesUseConfiguredRule(t *testing.T) {
	source, err := os.ReadFile("bailian_provider.go")
	require.NoError(t, err)
	text := string(source)
	assert.Equal(t, 3, strings.Count(text, "recordBailianSalePriceGuardVerdict("),
		"一处定义 + 两处候选筛选必须都询问守卫")
	assert.Contains(t, text, "price write guard rejected derived sale price")
	assert.NotContains(t, text, "SetChannelInternalPricingFor(",
		"百炼目录路径不得绕过 batch_pricing_config 直写销售价")
	assert.Contains(t, text, "ScheduledBatchPricingOptions(")
	assert.Contains(t, text, "ApplyChannelBatchPricingWithOptions(")
}

func TestPriceWriteGuardVerdictRejectsOfficialListingSource(t *testing.T) {
	verdict, reason := model.PriceWriteGuardVerdict(
		"internal_pricing", "official-list", model.ChannelPricingOwnerOperator,
	)
	assert.Equal(t, "REJECT", verdict)
	assert.NotEmpty(t, reason)
	allow, allowReason := model.PriceWriteGuardVerdict(
		"internal_pricing", "bailian-catalog", model.ChannelPricingOwnerAuto,
	)
	assert.Equal(t, "ALLOW", allow)
	assert.Empty(t, allowReason)
}

// 写入主权行为矩阵：四类价格字段的跨类写入必须被守卫拒绝。
func TestPriceWriteSovereigntyMatrix(t *testing.T) {
	guard := model.PriceWriteGuard{}
	cases := []struct {
		name string
		i    model.PriceWriteIntent
		want bool
	}{
		{"官方价写官方字段", model.PriceWriteIntent{Field: "tiers", Class: model.PriceKindClassOfficialPrice, Owner: model.ChannelPricingOwnerAuto, Source: "vendor"}, true},
		{"渠道报价写渠道字段", model.PriceWriteIntent{Field: "channel_price", Class: model.PriceKindClassUpstreamQuote, Owner: model.ChannelPricingOwnerAuto, Source: "newapi"}, true},
		{"采购成本写成本字段", model.PriceWriteIntent{Field: "purchase_pricing", Class: model.PriceKindClassPurchaseCost, Owner: model.ChannelPricingOwnerApproved, Source: "contract"}, true},
		{"销售价写销售字段", model.PriceWriteIntent{Field: "internal_pricing", Class: model.PriceKindClassUterSalePrice, Owner: model.ChannelPricingOwnerOperator, Source: "manual"}, true},
		{"官方价写成本字段-拒绝", model.PriceWriteIntent{Field: "purchase_pricing", Class: model.PriceKindClassOfficialPrice, Owner: model.ChannelPricingOwnerAuto, Source: "vendor"}, false},
		{"渠道报价写官方字段-拒绝", model.PriceWriteIntent{Field: "tiers", Class: model.PriceKindClassUpstreamQuote, Owner: model.ChannelPricingOwnerAuto, Source: "newapi"}, false},
		{"销售价写成本字段-拒绝", model.PriceWriteIntent{Field: "purchase_pricing", Class: model.PriceKindClassUterSalePrice, Owner: model.ChannelPricingOwnerOperator, Source: "manual"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, guard.StrictAllows(tc.i))
		})
	}
}
