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
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uter-ai/uter/model"
)

// 第 3 章：成本缺失时，声明 NONE 的官方价规则仍可独立计算。
func TestCostGateOfficialRuleWithoutCostIsAllowed(t *testing.T) {
	gate := EvaluateSalePriceCostGate(CostDependencyNone, model.UnavailableCost(model.CostMissing, "no cost row"))
	assert.True(t, gate.Allowed)
	assert.Empty(t, gate.Code)
}

// 第 3 章：成本缺失时，声明 REQUIRED 的成本加价规则必须阻断，禁止按 0 成本继续。
func TestCostGateCostDependentRuleBlockedWhenCostUnavailable(t *testing.T) {
	cases := []struct {
		name string
		cost model.PurchaseCostResult
	}{
		{"缺失", model.UnavailableCost(model.CostMissing, "no row")},
		{"过期", model.UnavailableCost(model.CostExpired, "expired")},
		{"冲突", model.UnavailableCost(model.CostConflict, "conflict")},
		{"估算", model.UnavailableCost(model.CostEstimatedOnly, "estimate only")},
		{"未授权", model.UnavailableCost(model.CostAuthorizationMissing, "no auth")},
		{"身份不匹配", model.UnavailableCost(model.CostIdentityMismatch, "identity")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gate := EvaluateSalePriceCostGate(CostDependencyRequired, tc.cost)
			assert.False(t, gate.Allowed)
			assert.Equal(t, SalePriceCostBlockedUnavailable, gate.Code)
			assert.Contains(t, gate.Reason, string(tc.cost.Status))
		})
	}
}

// 成本可用时，REQUIRED 规则放行。
func TestCostGateCostDependentRuleAllowedWithConfirmedCost(t *testing.T) {
	cost := model.PurchaseCostResult{Available: true, Status: model.CostAvailable, Amount: "0.5", Currency: "USD"}
	gate := EvaluateSalePriceCostGate(CostDependencyRequired, cost)
	assert.True(t, gate.Allowed)
}

// 未声明依赖必须阻断，不得默认成 NONE 或 REQUIRED。
func TestCostGateUndeclaredBlocks(t *testing.T) {
	gate := EvaluateSalePriceCostGate(CostDependencyUnset, model.PurchaseCostResult{Available: true})
	assert.False(t, gate.Allowed)
	assert.Equal(t, SalePriceCostBlockedUndeclared, gate.Code)
}

// 估算成本只能预览（ESTIMATE_ONLY），不得发布；若估算被当作可用成本传入则阻断。
func TestEstimatePreviewGate(t *testing.T) {
	preview := EvaluateEstimatePreviewGate(CostDependencyRequired,
		model.UnavailableCost(model.CostEstimatedOnly, "calculated estimate"))
	assert.True(t, preview.Allowed)
	assert.True(t, preview.EstimateOnly)
	assert.Equal(t, "ESTIMATE_ONLY", preview.Code)

	leaked := EvaluateEstimatePreviewGate(CostDependencyRequired,
		model.PurchaseCostResult{Available: true, Status: model.CostAvailable})
	assert.False(t, leaked.Allowed, "估算不得被当作可用确认成本")

	notEstimate := EvaluateEstimatePreviewGate(CostDependencyRequired,
		model.UnavailableCost(model.CostExpired, "expired"))
	assert.False(t, notEstimate.Allowed)
}

// 声明自身矛盾必须阻断：用成本做基准却声明 NONE，或官方价基准声明 REQUIRED。
func TestValidateCostDependencyDeclarationContradictions(t *testing.T) {
	assert.NoError(t, ValidateCostDependencyDeclaration(SalePriceBaseOfficial, CostDependencyNone))
	assert.NoError(t, ValidateCostDependencyDeclaration(SalePriceBasePurchaseCost, CostDependencyRequired))
	assert.NoError(t, ValidateCostDependencyDeclaration(SalePriceBaseUpstreamQuote, CostDependencyRequired))

	assert.Error(t, ValidateCostDependencyDeclaration(SalePriceBasePurchaseCost, CostDependencyNone))
	assert.Error(t, ValidateCostDependencyDeclaration(SalePriceBaseOfficial, CostDependencyRequired))
	assert.Error(t, ValidateCostDependencyDeclaration(SalePriceBaseOfficial, CostDependencyUnset))
	assert.Error(t, ValidateCostDependencyDeclaration(SalePriceBaseUnspecified, CostDependencyNone))
}

// 依赖从 NONE 改为 REQUIRED 必须产生新规则版本，禁止原地改写语义。
func TestCostDependencyChangeRequiresNewVersion(t *testing.T) {
	assert.False(t, CostDependencyChangeRequiresNewVersion(CostDependencyNone, CostDependencyNone))
	assert.True(t, CostDependencyChangeRequiresNewVersion(CostDependencyNone, CostDependencyRequired))
	assert.True(t, CostDependencyChangeRequiresNewVersion(CostDependencyRequired, CostDependencyNone))

	assert.NoError(t, ValidateCostDependencyVersionChange(CostDependencyNone, CostDependencyRequired, "v1", "v2"))
	assert.Error(t, ValidateCostDependencyVersionChange(CostDependencyNone, CostDependencyRequired, "v1", "v1"))
	assert.Error(t, ValidateCostDependencyVersionChange(CostDependencyNone, CostDependencyRequired, "v1", ""))
	assert.NoError(t, ValidateCostDependencyVersionChange(CostDependencyNone, CostDependencyNone, "v1", "v1"))
}

// 解析：未知值必须是 Unset，不得猜测成 NONE。
func TestParseCostDependencyFailClosed(t *testing.T) {
	assert.Equal(t, CostDependencyNone, ParseCostDependency("none"))
	assert.Equal(t, CostDependencyRequired, ParseCostDependency(" Required "))
	assert.Equal(t, CostDependencyUnset, ParseCostDependency(""))
	assert.Equal(t, CostDependencyUnset, ParseCostDependency("OPTIONAL"))
}
