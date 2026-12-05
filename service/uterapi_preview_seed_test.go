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

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// 创建渠道向导中 Uter.api 的价格来自只读预览；如果预览从未落库，草稿渠道的
// channel_model_pricing 为空，批量定价会返回 updated=0（用户看到「已对 0 个
// 模型应用批量定价」）。本用例锁定「预览落库后批量定价可用」的回归路径。
func TestSeedUterAPIPreviewPricingMakesDraftBatchApplicable(t *testing.T) {
	setupBatchPricingDB(t)
	raw, _ := loadXXAPIPricingFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	defer server.Close()

	ctx := context.Background()
	preview, err := PreviewUterAPIPriceCatalogWithBaseURL(ctx, server.URL, "Codex Pro")
	require.NoError(t, err)
	require.Greater(t, len(preview.Records), 1)
	models := []string{preview.Records[0].ModelName, preview.Records[1].ModelName}

	// 修复前：没有把预览写入渠道，下面这条断言会因为函数不存在而编译失败。
	written, err := SeedUterAPIPreviewPricing(ctx, 77, server.URL, "Codex Pro", models)
	require.NoError(t, err)
	require.Equal(t, 2, written)

	rows, err := model.ListChannelModelPricing(77)
	require.NoError(t, err)
	require.Len(t, rows, 2)

	// 预览行只有 Uter.api 渠道报价、没有 P0/P1/P2 官方参考价时不具备
	// official 基准资格；本用例验证草稿落库后可按真实渠道基准批量定价。
	applied, err := ApplyChannelBatchPricingWithOptions(77, BatchPricingOptions{
		Basis:  BatchPricingBasisChannel,
		Mode:   BatchPricingModeMultiply,
		Value:  0.6,
		DryRun: true,
	})
	require.NoError(t, err)
	require.Equal(t, 2, applied.Updated, "seeded draft rows must be configurable by batch pricing")
}

// 未选模型时不得把公开目录整体塞进草稿渠道（端点被误用时也要 fail-closed）。
func TestSeedUterAPIPreviewPricingSkipsEmptySelection(t *testing.T) {
	setupBatchPricingDB(t)
	raw, _ := loadXXAPIPricingFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	defer server.Close()

	written, err := SeedUterAPIPreviewPricing(
		context.Background(), 79, server.URL, "Codex Pro", nil,
	)
	require.NoError(t, err)
	require.Zero(t, written)

	rows, err := model.ListChannelModelPricing(79)
	require.NoError(t, err)
	require.Empty(t, rows)
}

// 只落库操作者选择的模型，避免把公开目录里的全部模型塞进草稿渠道。
func TestSeedUterAPIPreviewPricingLimitsRowsToSelectedModels(t *testing.T) {
	setupBatchPricingDB(t)
	raw, _ := loadXXAPIPricingFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	defer server.Close()

	ctx := context.Background()
	preview, err := PreviewUterAPIPriceCatalogWithBaseURL(ctx, server.URL, "Codex Pro")
	require.NoError(t, err)
	require.Greater(t, len(preview.Records), 2)

	selected := preview.Records[0].ModelName
	written, err := SeedUterAPIPreviewPricing(ctx, 78, server.URL, "Codex Pro", []string{selected})
	require.NoError(t, err)
	require.Equal(t, 1, written)

	rows, err := model.ListChannelModelPricing(78)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, selected, rows[0].ModelName)
}


// Uter.api preview rows are keyed by upstream catalogue IDs. A channel alias
// must receive a copied row under the served name, including mapping chains;
// cyclic or missing targets must not be assigned an arbitrary quote.
func TestMapPreviewRecordsToSellingModels(t *testing.T) {
	records := []model.ChannelOfficialPricingRecord{
		{ModelName: "upstream-model", OfficialPricing: `{"input":1}`},
		{ModelName: "other-model", OfficialPricing: `{"input":2}`},
	}
	mapped := mapPreviewRecordsToSellingModels(
		records,
		[]string{"selling-alias", "missing-alias", "cycle-a"},
		`{"selling-alias":"middle-alias","middle-alias":"upstream-model","cycle-a":"cycle-b","cycle-b":"cycle-a","missing-alias":"not-in-catalog"}`,
	)
	require.Len(t, mapped, 1)
	require.Equal(t, "selling-alias", mapped[0].ModelName)
	require.Equal(t, records[0].OfficialPricing, mapped[0].OfficialPricing)
}
