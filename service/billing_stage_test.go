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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// 第 6 章 A：四阶段与五层的命名空间必须严格隔离，且不得简写为 L1..L5。
func TestBillingStageNamespacesAreDistinct(t *testing.T) {
	stages := []string{
		BillingStage1Usage,
		BillingStage2CostCalculation,
		BillingStage3ProviderInvoice,
		BillingStage4UterUserBill,
	}
	assert.Equal(t, "BILLING_STAGE_1_USAGE", BillingStage1Usage)
	assert.Equal(t, "BILLING_STAGE_2_COST_CALCULATION", BillingStage2CostCalculation)
	assert.Equal(t, "BILLING_STAGE_3_PROVIDER_INVOICE", BillingStage3ProviderInvoice)
	assert.Equal(t, "BILLING_STAGE_4_UTER_USER_BILL", BillingStage4UterUserBill)

	layers := []string{
		MonitorLayer1UpstreamResponse,
		MonitorLayer2UsageParsing,
		MonitorLayer3SellingPrice,
		MonitorLayer4Settlement,
		MonitorLayer5BillPersistence,
	}
	seen := map[string]struct{}{}
	for _, name := range append(append([]string{}, stages...), layers...) {
		if _, dup := seen[name]; dup {
			t.Fatalf("命名空间重复：%s", name)
		}
		seen[name] = struct{}{}
		if strings.HasPrefix(name, "L1") || strings.HasPrefix(name, "L2") || strings.HasPrefix(name, "L3") {
			t.Fatalf("不得使用裸 L1/L2/L3 命名：%s", name)
		}
	}
	for _, name := range stages {
		assert.True(t, strings.HasPrefix(name, "BILLING_STAGE_"), name)
		assert.False(t, strings.HasPrefix(name, "MONITOR_LAYER_"), name)
	}
	for _, name := range layers {
		assert.True(t, strings.HasPrefix(name, "MONITOR_LAYER_"), name)
		assert.False(t, strings.HasPrefix(name, "BILLING_STAGE_"), name)
	}
}

// 第 6 章 §3：每级状态必须从既有 BillingVerificationLevel 精确映射；
// 未知值 fail-closed 到 BLOCKED，绝不落到 PASS。
func TestBillingStagesFromChainMapsEveryLevel(t *testing.T) {
	cases := []struct {
		name      string
		level     string
		verified  string
		unverifed string
		want      BillingStageStatus
	}{
		{"空串未执行", "", "V", "U", BillingStageNotStarted},
		{"精确验证", "V", "V", "U", BillingStagePass},
		{"精确未验证", "U", "V", "U", BillingStageNotVerified},
		{"大小写不同不采信", "v", "V", "U", BillingStageBlocked},
		{"未知值阻断", "SOMETHING_ELSE", "V", "U", BillingStageBlocked},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, stageStatusFromLevel(tc.level, tc.verified, tc.unverifed))
		})
	}
}

func fullChain() BillingVerificationChain {
	return BillingVerificationChain{
		UpstreamUsage: BillingVerificationLevel{Status: BillingVerifyUpstreamUsageVerified, EvidenceID: "req-1"},
		PurchaseCost:  BillingVerificationLevel{Status: BillingVerifyPurchaseCostVerified, EvidenceID: "pv-1"},
		SupplierInvoice: BillingVerificationLevel{
			Status: BillingVerifySupplierInvoiceReconciled, EvidenceID: "inv-1",
		},
		UterSettlement: BillingVerificationLevel{Status: BillingVerifyUterSettlementVerified, EvidenceID: "req-1"},
		FullyVerified:  true,
	}
}

// 第 6 章 §8 明确场景：Stage1/2 PASS 但 Stage3 无真实供应商账单时，
// 总体不得 PASS。这是"理论成本冒充实际扣费"的核心防复发点。
func TestAggregateStage1And2PassButStage3UnverifiedIsNotPass(t *testing.T) {
	chain := fullChain()
	chain.SupplierInvoice = BillingVerificationLevel{
		Status: BillingVerifySupplierInvoiceUnreconciled,
		Reason: "no supplier invoice row for this request",
	}
	chain.FullyVerified = false

	set := BillingStagesFromChain(chain)
	assert.Equal(t, BillingStagePass, set.Usage.Status)
	assert.Equal(t, BillingStagePass, set.CostCalculation.Status)
	assert.Equal(t, BillingStageNotVerified, set.ProviderInvoice.Status)
	assert.Equal(t, BillingStagePass, set.UterUserBill.Status)
	assert.Equal(t, BillingStageNotVerified, set.Aggregate)
	assert.False(t, set.Aggregate.IsPass())
}

// Stage4 无真实用户扣费流水时同样不得 PASS。
func TestAggregateStage4UnverifiedIsNotPass(t *testing.T) {
	chain := fullChain()
	chain.UterSettlement = BillingVerificationLevel{
		Status: BillingVerifyUterSettlementUnverified,
		Reason: "no settled deduction voucher",
	}
	set := BillingStagesFromChain(chain)
	assert.Equal(t, BillingStageNotVerified, set.Aggregate)
}

// 只有四级全部 PASS 才是 PASS。
func TestAggregateAllFourPassIsPass(t *testing.T) {
	set := BillingStagesFromChain(fullChain())
	assert.Equal(t, BillingStagePass, set.Aggregate)
	assert.True(t, set.Aggregate.IsPass())
}

// 任一级 FAIL 阻断总体 PASS。
func TestAggregateStageFailBlocksPass(t *testing.T) {
	set := BillingStagesFromChain(fullChain())
	set.ProviderInvoice.Status = BillingStageFail
	assert.Equal(t, BillingStageFail, AggregateBillingStageStatus(set))
}

// 任一级 BLOCKED 时总体至少 BLOCKED，且 BLOCKED 高于 NOT_VERIFIED。
func TestAggregateAnyBlockedAtLeastBlocked(t *testing.T) {
	set := BillingStagesFromChain(fullChain())
	set.CostCalculation.Status = BillingStageBlocked
	set.ProviderInvoice.Status = BillingStageNotVerified
	assert.Equal(t, BillingStageBlocked, AggregateBillingStageStatus(set))
}

// 版本漂移 INVALIDATED 优先于一切，旧 PASS 不得继续生效。
func TestAggregateInvalidatedDominates(t *testing.T) {
	set := BillingStagesFromChain(fullChain())
	set.UterUserBill.Status = BillingStageInvalidated
	assert.Equal(t, BillingStageInvalidated, AggregateBillingStageStatus(set))
}

// 未知状态值必须 fail-closed，不得因"其他都 PASS"而聚合出 PASS。
func TestAggregateUnknownStageStatusFailsClosed(t *testing.T) {
	set := BillingStagesFromChain(fullChain())
	set.Usage.Status = BillingStageStatus("WHATEVER")
	assert.False(t, IsKnownBillingStageStatus(set.Usage.Status))
	assert.Equal(t, BillingStageBlocked, AggregateBillingStageStatus(set),
		"未知阶段状态必须聚合为 BLOCKED，绝不能因为其余三级 PASS 而 PASS")
}

// 状态机：非法转换必须拒绝，防止 FAIL/BLOCKED 直接跳回 PASS。
func TestCanTransitionBillingStageMatrix(t *testing.T) {
	assert.True(t, CanTransitionBillingStage(BillingStageNotStarted, BillingStageRunning))
	assert.True(t, CanTransitionBillingStage(BillingStageRunning, BillingStagePass))
	assert.True(t, CanTransitionBillingStage(BillingStageRunning, BillingStageFail))
	assert.True(t, CanTransitionBillingStage(BillingStagePass, BillingStageInvalidated))
	assert.True(t, CanTransitionBillingStage(BillingStageInvalidated, BillingStageRunning))

	assert.False(t, CanTransitionBillingStage(BillingStageFail, BillingStagePass))
	assert.False(t, CanTransitionBillingStage(BillingStageBlocked, BillingStagePass))
	assert.False(t, CanTransitionBillingStage(BillingStageNotStarted, BillingStagePass))
	assert.False(t, CanTransitionBillingStage(BillingStagePass, BillingStageRunning))
	assert.False(t, CanTransitionBillingStage(BillingStageStatus("X"), BillingStagePass))
}

// 两套模型的映射表必须完整且不串味：Stage3 是外部账单证据，不对应执行层。
func TestMonitorLayerForStageMapping(t *testing.T) {
	assert.Equal(t, []string{MonitorLayer1UpstreamResponse, MonitorLayer2UsageParsing},
		MonitorLayerForStage(BillingStage1Usage))
	assert.Equal(t, []string{MonitorLayer3SellingPrice}, MonitorLayerForStage(BillingStage2CostCalculation))
	assert.Nil(t, MonitorLayerForStage(BillingStage3ProviderInvoice))
	assert.Equal(t, []string{MonitorLayer4Settlement, MonitorLayer5BillPersistence},
		MonitorLayerForStage(BillingStage4UterUserBill))
	assert.Nil(t, MonitorLayerForStage("UNKNOWN"))
}

// 派生层必须与既有真源 FullyVerified 完全一致，防止两套结论漂移。
func TestBillingStagesAgreeWithFullyVerified(t *testing.T) {
	chain := fullChain()
	assert.True(t, chain.FullyVerified)
	assert.True(t, BillingStagesFromChain(chain).Aggregate.IsPass())

	chain.SupplierInvoice = BillingVerificationLevel{Status: BillingVerifySupplierInvoiceUnreconciled}
	chain.FullyVerified = false
	assert.False(t, chain.FullyVerified)
	assert.False(t, BillingStagesFromChain(chain).Aggregate.IsPass())
}

// 第 6 章资金隔离：没有隔离证据时，Stage 4 不得 PASS。
func TestSettlementIsolationGateDowngradesUnprovenStage4(t *testing.T) {
	set := BillingStagesFromChain(fullChain())
	assert.Equal(t, BillingStagePass, set.Aggregate)

	gated := ApplySettlementIsolationGate(set, SettlementIsolationNotProven,
		"monitor settlement account isolation not proven")
	assert.Equal(t, BillingStageNotVerified, gated.UterUserBill.Status)
	assert.Contains(t, gated.UterUserBill.Reason, "isolation")
	assert.Equal(t, BillingStageNotVerified, gated.Aggregate)
	assert.False(t, gated.Aggregate.IsPass())
}

// 污染客户账务属于硬违规，Stage 4 必须 BLOCKED。
func TestSettlementIsolationViolationBlocksStage4(t *testing.T) {
	set := BillingStagesFromChain(fullChain())
	gated := ApplySettlementIsolationGate(set, SettlementIsolationViolated, "customer ledger polluted")
	assert.Equal(t, BillingStageBlocked, gated.UterUserBill.Status)
	assert.Equal(t, BillingStageBlocked, gated.Aggregate)
}

// 隔离已证明时不得无端降级。
func TestSettlementIsolationProvenKeepsStage4(t *testing.T) {
	set := BillingStagesFromChain(fullChain())
	gated := ApplySettlementIsolationGate(set, SettlementIsolationProven, "")
	assert.Equal(t, BillingStagePass, gated.UterUserBill.Status)
	assert.Equal(t, BillingStagePass, gated.Aggregate)
}

// 隔离判定本身必须 fail-closed：字段缺失不等于已隔离。
func TestEvaluateSettlementIsolationFailClosed(t *testing.T) {
	cases := []struct {
		name string
		ev   SettlementIsolationEvidence
		want SettlementIsolationStatus
	}{
		{"空证据", SettlementIsolationEvidence{}, SettlementIsolationNotProven},
		{"无账户", SettlementIsolationEvidence{LedgerKind: "MONITOR"}, SettlementIsolationNotProven},
		{"账本非监测", SettlementIsolationEvidence{MonitorAccountID: "monitor-1", LedgerKind: "CUSTOMER"}, SettlementIsolationNotProven},
		{"账本缺失", SettlementIsolationEvidence{MonitorAccountID: "monitor-1"}, SettlementIsolationNotProven},
		{"触及客户账户", SettlementIsolationEvidence{
			MonitorAccountID: "monitor-1", LedgerKind: "MONITOR",
			TouchedCustomerAccountIDs: []string{"customer-9", "monitor-1"},
		}, SettlementIsolationViolated},
		{"产生正式账单", SettlementIsolationEvidence{
			MonitorAccountID: "monitor-1", LedgerKind: "MONITOR", FormalInvoiceEmitted: true,
		}, SettlementIsolationViolated},
		{"完整隔离", SettlementIsolationEvidence{
			MonitorAccountID: "monitor-1", LedgerKind: "MONITOR",
			TouchedCustomerAccountIDs: []string{"customer-9"},
		}, SettlementIsolationProven},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, reason := EvaluateSettlementIsolation(tc.ev)
			assert.Equal(t, tc.want, got)
			if tc.want != SettlementIsolationProven {
				assert.NotEmpty(t, reason, "非隔离结论必须给出原因")
			}
		})
	}
}

// 接线验证：真实 reconcileBilling 入口在无探针令牌时也必须返回四阶段视图，
// 且隔离未证明时聚合不得 PASS。
func TestReconcileBillingEmitsStagesWithIsolationGate(t *testing.T) {
	recon := reconcileBilling(t.Context(), UpstreamProbeConfig{}, 10, 5, 5)
	assert.NotEmpty(t, recon.BillingStages.Usage.Stage)
	assert.Equal(t, BillingStage1Usage, recon.BillingStages.Usage.Stage)
	assert.Equal(t, BillingStage4UterUserBill, recon.BillingStages.UterUserBill.Stage)
	assert.Equal(t, SettlementIsolationNotProven, recon.SettlementIsolation)
	assert.False(t, recon.BillingStages.Aggregate.IsPass(),
		"没有真实账单与隔离证据时不得聚合为 PASS")
}
