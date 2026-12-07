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

For commercial licensing, please contact support@uter.ai
*/

package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// 角标可见性 / 验证状态 / 新鲜度必须来自同一权威判定 resolvedComparisonState。
// 本文件锁定用户 A 方案契约表：任何 visible=true 都必须同时满足
// VERIFIED + CURRENT_VERIFIED，且状态字段缺失一律按未验证 fail-closed。
func TestBadgeVisibilityStateContract(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 6, 1, 0, 0, 0, time.UTC)
	verified := string(model.PriceVerificationVerified)
	fresh := string(model.PriceFreshnessCurrentVerified)

	newView := func(status, freshness string) model.Pricing {
		return model.Pricing{
			ModelName:                         "contract-model",
			ModelRatio:                        0.8,
			ChannelOfficialModelRatio:         1,
			ChannelOfficialVerificationStatus: status,
			ChannelOfficialFreshnessState:     freshness,
		}
	}
	call := func(view *model.Pricing, official map[string]float64) PricingComparisonResult {
		return engine.CompareFromPricingViewWithEvidence(
			view, official, 1, "", at,
			ComparisonEvidence{OfficialBasisVerified: len(official) > 0},
		)
	}

	t.Run("R1 VERIFIED+FRESH 显示折扣且状态同源", func(t *testing.T) {
		got := call(ptrView(newView(verified, fresh)), map[string]float64{"model_ratio": 1})
		require.True(t, got.Badge.Visible)
		assert.Equal(t, "0.8000", got.Badge.Ratio)
		assert.Equal(t, verified, got.VerificationStatus)
		assert.Equal(t, fresh, got.FreshnessStatus)
	})

	t.Run("R2 VERIFIED+FRESH 倍率为 1 显示中性 x1.0", func(t *testing.T) {
		view := newView(verified, fresh)
		view.ModelRatio = 1
		got := call(&view, map[string]float64{"model_ratio": 1})
		require.True(t, got.Badge.Visible)
		assert.Equal(t, "1.0000", got.Badge.Ratio)
	})

	t.Run("R3 visible 请求但 UNVERIFIED 必须被拒绝", func(t *testing.T) {
		// 即便调用方尝试用 HideReason 之外的字段暗示可展示，状态未验证即隐藏。
		got := call(ptrView(newView(string(model.PriceVerificationUnverifiedValue), fresh)),
			map[string]float64{"model_ratio": 1})
		assert.False(t, got.Badge.Visible)
		assert.Empty(t, got.Badge.Ratio)
		assert.Equal(t, string(model.PriceVerificationUnverifiedValue), got.VerificationStatus)
	})

	t.Run("R4 visible 请求但 STALE 必须被拒绝", func(t *testing.T) {
		got := call(ptrView(newView(verified, string(model.PriceFreshnessStale))),
			map[string]float64{"model_ratio": 1})
		assert.False(t, got.Badge.Visible)
		assert.Equal(t, string(model.PriceFreshnessStale), got.FreshnessStatus)
	})

	t.Run("R5 验证字段缺失按未验证处理且状态如实回报", func(t *testing.T) {
		got := call(ptrView(newView("", "")), map[string]float64{"model_ratio": 1})
		assert.False(t, got.Badge.Visible)
		assert.Equal(t, string(model.PriceVerificationUnverifiedValue), got.VerificationStatus)
		assert.Equal(t, string(model.PriceFreshnessStale), got.FreshnessStatus)
	})

	t.Run("R6 官方价缺失不显示数值角标", func(t *testing.T) {
		got := call(ptrView(newView(verified, fresh)), map[string]float64{})
		assert.False(t, got.Badge.Visible)
		assert.Empty(t, got.Badge.Ratio)
	})

	t.Run("R7 渠道售价缺失不显示数值角标", func(t *testing.T) {
		view := newView(verified, fresh)
		view.ModelRatio = 0
		view.BillingExpr = ""
		got := call(&view, map[string]float64{"model_ratio": 1})
		assert.False(t, got.Badge.Visible)
		assert.Empty(t, got.Badge.Ratio)
	})

	t.Run("R8 不同渠道 ID 不得串用验证状态或价格", func(t *testing.T) {
		a := newView(verified, fresh)
		a.ModelRatio = 0.5
		b := newView(string(model.PriceVerificationStale), string(model.PriceFreshnessStale))
		b.ModelRatio = 0.9
		gotA := call(&a, map[string]float64{"model_ratio": 1})
		gotB := call(&b, map[string]float64{"model_ratio": 1})
		require.True(t, gotA.Badge.Visible)
		assert.Equal(t, "0.5000", gotA.Badge.Ratio)
		assert.False(t, gotB.Badge.Visible)
		assert.Equal(t, string(model.PriceVerificationStale), gotB.VerificationStatus)
	})

	t.Run("R9 UNVERIFIED 不得伪造为 VERIFIED", func(t *testing.T) {
		for _, status := range []string{
			string(model.PriceVerificationUnverifiedValue),
			string(model.PriceVerificationNeedsReview),
			string(model.PriceVerificationStale),
			"SOMETHING",
		} {
			got := call(ptrView(newView(status, fresh)), map[string]float64{"model_ratio": 1})
			assert.False(t, got.Badge.Visible, "status=%s", status)
			assert.NotEqual(t, string(model.PriceVerificationVerified), got.VerificationStatus)
		}
	})

	t.Run("R10 结果状态与角标门禁同源：可见则必为 VERIFIED+FRESH", func(t *testing.T) {
		cases := []struct {
			status    string
			freshness string
		}{
			{verified, fresh},
			{verified, string(model.PriceFreshnessStale)},
			{string(model.PriceVerificationUnverifiedValue), fresh},
			{"", ""},
			{string(model.PriceVerificationStale), string(model.PriceFreshnessLastKnownGood)},
		}
		for _, tc := range cases {
			got := call(ptrView(newView(tc.status, tc.freshness)), map[string]float64{"model_ratio": 1})
			if got.Badge.Visible {
				assert.Equal(t, string(model.PriceVerificationVerified), got.VerificationStatus)
				assert.Equal(t, string(model.PriceFreshnessCurrentVerified), got.FreshnessStatus)
			}
		}
	})
}

// TestCatalogOfficialBasisIgnoresSelectedChannelEvidence 锁定本次角标缺失根因：
// 当官方分母来自全局 official catalog 时，所选渠道行只是售价载体，它的证据状态
// 不能再否决角标；只有官方分母由该渠道行建基时才检查行级证据。
func TestCatalogOfficialBasisIgnoresSelectedChannelEvidence(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	view := model.Pricing{
		ModelName:                         "gpt-6.1-terra",
		ModelRatio:                        0.2,
		CompletionRatio:                   5,
		ChannelOfficialVerificationStatus: string(model.PriceVerificationNeedsReview),
		ChannelOfficialFreshnessState:     string(model.PriceFreshnessStale),
	}
	got := engine.CompareFromPricingViewWithEvidence(
		&view,
		map[string]float64{"model_ratio": 0.5, "completion_ratio": 5},
		1,
		"",
		at,
		ComparisonEvidence{
			OfficialBasisVerified:    true,
			OfficialBasisFromCatalog: true,
		},
	)
	require.True(t, got.Badge.Visible)
	assert.Equal(t, "0.4000", got.Badge.Ratio)
	assert.Equal(t, string(model.PriceVerificationVerified), got.VerificationStatus)
	assert.Equal(t, string(model.PriceFreshnessCurrentVerified), got.FreshnessStatus)

	input := got.Dimensions["input"]
	assert.Equal(t, string(model.PriceVerificationVerified), input.Status)
	assert.Equal(t, "0.4000", input.Ratio)
}

// ptrView 返回视图副本的指针，避免表驱动用例共享可变状态。
func ptrView(v model.Pricing) *model.Pricing {
	return &v
}
