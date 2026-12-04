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

import "strings"

// 第 6 章把账单核验拆成两个互补、不可互相替代的视角，并要求命名空间严格隔离：
//
//   - BILLING_STAGE_1..4：账单证据四阶段（Usage → 采购成本 → 供应商账单 → Uter 用户账单）。
//   - MONITOR_LAYER_1..5：请求到 Uter 账单的五层执行链。
//
// 原第 17 章的 L1/L2/L3 是上游价格证据等级，含义与上面两者都不同，禁止复用其
// 名称。本文件只新增「命名空间 + 状态机 + 聚合」，数据仍来自唯一真源
// BillingVerificationChain，不复制第二套核验结果。

// 四阶段账单证据命名空间（第 6 章 A「命名纠正（强制）」）。
// 这些字符串是数据库枚举、API、日志、监测报告和前端类型的共同契约。
const (
	BillingStage1Usage           = "BILLING_STAGE_1_USAGE"
	BillingStage2CostCalculation = "BILLING_STAGE_2_COST_CALCULATION"
	BillingStage3ProviderInvoice = "BILLING_STAGE_3_PROVIDER_INVOICE"
	BillingStage4UterUserBill    = "BILLING_STAGE_4_UTER_USER_BILL"
)

// 五层监测执行链命名空间（第 6 章「监测执行五层」）。
// 不得简写为 L1..L5，也不得与四阶段共用枚举。
const (
	MonitorLayer1UpstreamResponse = "MONITOR_LAYER_1"
	MonitorLayer2UsageParsing     = "MONITOR_LAYER_2"
	MonitorLayer3SellingPrice     = "MONITOR_LAYER_3"
	MonitorLayer4Settlement       = "MONITOR_LAYER_4"
	MonitorLayer5BillPersistence  = "MONITOR_LAYER_5"
)

// BillingStageStatus 是单个账单阶段的独立状态（第 6 章 §5）。
// 任何未知值一律 fail-closed 到 BLOCKED，绝不允许落到 PASS。
type BillingStageStatus string

const (
	BillingStageNotStarted  BillingStageStatus = "NOT_STARTED"
	BillingStageRunning     BillingStageStatus = "RUNNING"
	BillingStagePass        BillingStageStatus = "PASS"
	BillingStageFail        BillingStageStatus = "FAIL"
	BillingStageNotVerified BillingStageStatus = "NOT_VERIFIED"
	BillingStageBlocked     BillingStageStatus = "BLOCKED"
	BillingStageNeedsReview BillingStageStatus = "NEEDS_REVIEW"
	// BillingStageInvalidated 表示执行期间价格/规则/映射/汇率版本漂移，
	// 本次结果作废（第 6 章「任务、结果和异常状态」）。旧 PASS 不得继续生效。
	BillingStageInvalidated BillingStageStatus = "INVALIDATED"
)

// IsPass 回答该阶段是否真正通过。只有 PASS 算通过。
func (s BillingStageStatus) IsPass() bool { return s == BillingStagePass }

// IsTerminal 回答该阶段是否已结束。NOT_STARTED/RUNNING 不是终态。
func (s BillingStageStatus) IsTerminal() bool {
	return s != BillingStageNotStarted && s != BillingStageRunning
}

// IsKnownBillingStageStatus 回答该值是否为受支持的阶段状态。
// 聚合与状态机在采信前必须先用它校验，未知值一律按 BLOCKED 处理。
func IsKnownBillingStageStatus(s BillingStageStatus) bool {
	switch s {
	case BillingStageNotStarted, BillingStageRunning, BillingStagePass,
		BillingStageFail, BillingStageNotVerified, BillingStageBlocked,
		BillingStageNeedsReview, BillingStageInvalidated:
		return true
	default:
		return false
	}
}

// BillingStageResult 是一个阶段的结论与证据引用。
// Reason 必须说明未通过的具体原因，禁止只给一个布尔值。
type BillingStageResult struct {
	Stage      string             `json:"stage"`
	Status     BillingStageStatus `json:"status"`
	Reason     string             `json:"reason,omitempty"`
	EvidenceID string             `json:"evidence_id,omitempty"`
}

// BillingStageSet 是一次监测的四阶段结论 + 聚合状态。
// 聚合状态由 AggregateBillingStageStatus 计算，不允许调用方手写。
type BillingStageSet struct {
	Usage           BillingStageResult `json:"usage"`
	CostCalculation BillingStageResult `json:"cost_calculation"`
	ProviderInvoice BillingStageResult `json:"provider_invoice"`
	UterUserBill    BillingStageResult `json:"uter_user_bill"`
	Aggregate       BillingStageStatus `json:"aggregate"`
}

// Stages 按固定顺序返回四个阶段，供聚合与报告遍历。
func (s BillingStageSet) Stages() []BillingStageResult {
	return []BillingStageResult{s.Usage, s.CostCalculation, s.ProviderInvoice, s.UterUserBill}
}

// stageStatusFromLevel 把既有 BillingVerificationLevel.Status 映射为阶段状态。
//
// 映射规则（fail-closed）：
//   - 空串 → NOT_STARTED（本次未执行该阶段，不等于通过）；
//   - 精确命中 *_VERIFIED / *_RECONCILED → PASS；
//   - 精确命中 *_UNVERIFIED / *_UNRECONCILED → NOT_VERIFIED（缺真实证据）；
//   - 其余未知值 → BLOCKED，绝不当作通过。
func stageStatusFromLevel(status, verifiedValue, unverifiedValue string) BillingStageStatus {
	switch status {
	case "":
		return BillingStageNotStarted
	case verifiedValue:
		return BillingStagePass
	case unverifiedValue:
		return BillingStageNotVerified
	default:
		return BillingStageBlocked
	}
}

// BillingStagesFromChain 从唯一真源 BillingVerificationChain 派生四阶段结论。
//
// 阶段与既有层级的对应关系（第 6 章「两套模型的映射」）：
//
//	BILLING_STAGE_1_USAGE            <- UpstreamUsage（同请求 Usage 证据）
//	BILLING_STAGE_2_COST_CALCULATION <- PurchaseCost（冻结采购成本）
//	BILLING_STAGE_3_PROVIDER_INVOICE <- SupplierInvoice（供应商账单行）
//	BILLING_STAGE_4_UTER_USER_BILL   <- UterSettlement（Uter 扣费凭证）
//
// 注意：Chain.FullyVerified 仍由既有 buildBillingVerificationChain 维护，
// 本函数不覆盖它；两者必须一致，由测试锁定。
func BillingStagesFromChain(chain BillingVerificationChain) BillingStageSet {
	set := BillingStageSet{
		Usage: BillingStageResult{
			Stage:      BillingStage1Usage,
			Status:     stageStatusFromLevel(chain.UpstreamUsage.Status, BillingVerifyUpstreamUsageVerified, BillingVerifyUpstreamUsageUnverified),
			Reason:     chain.UpstreamUsage.Reason,
			EvidenceID: chain.UpstreamUsage.EvidenceID,
		},
		CostCalculation: BillingStageResult{
			Stage:      BillingStage2CostCalculation,
			Status:     stageStatusFromLevel(chain.PurchaseCost.Status, BillingVerifyPurchaseCostVerified, BillingVerifyPurchaseCostUnverified),
			Reason:     chain.PurchaseCost.Reason,
			EvidenceID: chain.PurchaseCost.EvidenceID,
		},
		ProviderInvoice: BillingStageResult{
			Stage:      BillingStage3ProviderInvoice,
			Status:     stageStatusFromLevel(chain.SupplierInvoice.Status, BillingVerifySupplierInvoiceReconciled, BillingVerifySupplierInvoiceUnreconciled),
			Reason:     chain.SupplierInvoice.Reason,
			EvidenceID: chain.SupplierInvoice.EvidenceID,
		},
		UterUserBill: BillingStageResult{
			Stage:      BillingStage4UterUserBill,
			Status:     stageStatusFromLevel(chain.UterSettlement.Status, BillingVerifyUterSettlementVerified, BillingVerifyUterSettlementUnverified),
			Reason:     chain.UterSettlement.Reason,
			EvidenceID: chain.UterSettlement.EvidenceID,
		},
	}
	set.Aggregate = AggregateBillingStageStatus(set)
	return set
}

// AggregateBillingStageStatus 实现第 6 章 §5 的总体状态规则。
//
// 失败优先级（越靠前越硬）：
//
//	INVALIDATED > FAIL > BLOCKED > NEEDS_REVIEW > NOT_VERIFIED
//	> RUNNING > NOT_STARTED > PASS
//
// 关键约束：
//   - 任一级 FAIL，总体不得 PASS；
//   - 任一级 BLOCKED，总体至少 BLOCKED；
//   - Stage3 无供应商真实账单、Stage4 无真实用户流水时该级为 NOT_VERIFIED，
//     总体也随之 NOT_VERIFIED，不能用其他阶段的 PASS 抵消；
//   - 只有四级全部 PASS 才返回 PASS。
func AggregateBillingStageStatus(set BillingStageSet) BillingStageStatus {
	stages := set.Stages()
	has := func(target BillingStageStatus) bool {
		for _, stage := range stages {
			status := stage.Status
			// 未知状态在聚合层就地 fail-closed 为 BLOCKED：即使其余三级全 PASS，
			// 也不允许因为一个无法解释的状态而得出总体 PASS。
			if !IsKnownBillingStageStatus(status) {
				status = BillingStageBlocked
			}
			if status == target {
				return true
			}
		}
		return false
	}
	for _, status := range []BillingStageStatus{
		BillingStageInvalidated,
		BillingStageFail,
		BillingStageBlocked,
		BillingStageNeedsReview,
		BillingStageNotVerified,
		BillingStageRunning,
		BillingStageNotStarted,
	} {
		if has(status) {
			return status
		}
	}
	// 走到这里只剩 PASS；任一未知值已在映射阶段 fail-closed 到 BLOCKED。
	return BillingStagePass
}

// CanTransitionBillingStage 是阶段状态转换的唯一判据（第 6 章 §5 + 异常闭环）。
//
// 语义：
//   - PASS 可以被证据漂移作废（→ INVALIDATED），也可以转人工复核，但不能静默保持；
//   - FAIL / BLOCKED 只能转人工复核或作废，不能直接跳回 PASS；
//   - INVALIDATED 必须重新执行（→ RUNNING）后才能得出新结论；
//   - 任何未知源状态拒绝转换。
func CanTransitionBillingStage(from, to BillingStageStatus) bool {
	switch from {
	case BillingStageNotStarted:
		return to == BillingStageRunning || to == BillingStageNotVerified ||
			to == BillingStageBlocked || to == BillingStageNeedsReview
	case BillingStageRunning:
		return to == BillingStagePass || to == BillingStageFail ||
			to == BillingStageNotVerified || to == BillingStageBlocked ||
			to == BillingStageNeedsReview || to == BillingStageInvalidated
	case BillingStagePass:
		return to == BillingStageNeedsReview || to == BillingStageInvalidated
	case BillingStageFail:
		return to == BillingStageNeedsReview || to == BillingStageInvalidated
	case BillingStageNotVerified:
		return to == BillingStageRunning || to == BillingStagePass ||
			to == BillingStageBlocked || to == BillingStageNeedsReview ||
			to == BillingStageInvalidated
	case BillingStageBlocked:
		return to == BillingStageRunning || to == BillingStageNeedsReview ||
			to == BillingStageInvalidated
	case BillingStageNeedsReview:
		return to == BillingStageRunning || to == BillingStagePass ||
			to == BillingStageFail || to == BillingStageBlocked ||
			to == BillingStageNotVerified || to == BillingStageInvalidated
	case BillingStageInvalidated:
		return to == BillingStageRunning
	default:
		return false
	}
}

// SettlementIsolationStatus 是监测结算资金隔离的证据等级（第 6 章「结算验证与
// 资金隔离」）。监测必须复用生产计费与结算规则，但扣费只能落在专用监测账户 /
// 隔离监测账本，普通客户余额与正式账单不得被污染。
type SettlementIsolationStatus string

const (
	// SettlementIsolationProven：已证明扣费落在专用监测账户与隔离账本。
	SettlementIsolationProven SettlementIsolationStatus = "ISOLATED"
	// SettlementIsolationNotProven：没有任何证据能证明账户/账本隔离。
	// 这不等于"已隔离"，因此 Stage 4 不得 PASS。
	SettlementIsolationNotProven SettlementIsolationStatus = "NOT_PROVEN"
	// SettlementIsolationViolated：证据显示扣费落在普通客户账户或产生了正式
	// 客户账单/营收记录，属于硬违规。
	SettlementIsolationViolated SettlementIsolationStatus = "VIOLATED"
)

// SettlementIsolationEvidence 是判定隔离所需的账户与账本证据。
// 只保存受控引用与标识，禁止放入密钥或完整账单正文。
type SettlementIsolationEvidence struct {
	// MonitorAccountID 是被明确标记为监测专用的账户/令牌归属。
	MonitorAccountID string
	// TouchedCustomerAccountIDs 是本次结算实际触及的普通客户账户集合。
	TouchedCustomerAccountIDs []string
	// LedgerKind 是本次扣费落库的账本类型：MONITOR / CUSTOMER / 空。
	LedgerKind string
	// FormalInvoiceEmitted 表示是否生成了正式客户账单或营收流水。
	FormalInvoiceEmitted bool
}

// EvaluateSettlementIsolation 判定本次监测的资金隔离等级。
// 任何字段缺失都 fail-closed 到 NOT_PROVEN，绝不默认成 ISOLATED。
func EvaluateSettlementIsolation(ev SettlementIsolationEvidence) (SettlementIsolationStatus, string) {
	if ev.FormalInvoiceEmitted {
		return SettlementIsolationViolated, "formal customer invoice/revenue was emitted by a monitor run"
	}
	monitorAccount := strings.TrimSpace(ev.MonitorAccountID)
	if monitorAccount == "" {
		return SettlementIsolationNotProven, "monitor settlement account identity is unknown"
	}
	for _, account := range ev.TouchedCustomerAccountIDs {
		if strings.TrimSpace(account) == monitorAccount {
			return SettlementIsolationViolated, "monitor settlement touched a customer account"
		}
	}
	if !strings.EqualFold(strings.TrimSpace(ev.LedgerKind), "MONITOR") {
		return SettlementIsolationNotProven, "settlement ledger is not an isolated monitor ledger"
	}
	return SettlementIsolationProven, ""
}

// ApplySettlementIsolationGate 把隔离证据施加到四阶段结论上。
//
// 语义（第 6 章「资金隔离」）：
//   - ISOLATED：Stage 4 保持原结论；
//   - NOT_PROVEN：Stage 4 降为 NOT_VERIFIED 并写明原因（没有隔离证据不能 PASS）；
//   - VIOLATED：Stage 4 降为 BLOCKED（污染客户账务属于硬错误）。
//
// 降级后重新计算聚合状态，绝不保留旧的 PASS。
func ApplySettlementIsolationGate(set BillingStageSet, status SettlementIsolationStatus, reason string) BillingStageSet {
	switch status {
	case SettlementIsolationProven:
		// 隔离已证明，不改变阶段结论。
	case SettlementIsolationViolated:
		set.UterUserBill.Status = BillingStageBlocked
		set.UterUserBill.Reason = reason
	case SettlementIsolationNotProven, "":
		if set.UterUserBill.Status.IsPass() {
			set.UterUserBill.Status = BillingStageNotVerified
			set.UterUserBill.Reason = reason
			if strings.TrimSpace(reason) == "" {
				set.UterUserBill.Reason = "monitor settlement account isolation not proven"
			}
		}
	}
	set.Aggregate = AggregateBillingStageStatus(set)
	return set
}

// MonitorLayerForStage 回答某个账单阶段由哪几层监测执行链提供证据。
// 它是两套模型的唯一映射表，禁止调用方各自推断（第 6 章「两套模型的映射」）。
//
//	Stage1 <- LAYER_1（上游响应）+ LAYER_2（Usage 解析）
//	Stage2 <- LAYER_3（售价/成本计算中的采购成本部分）
//	Stage3 <- 外部供应商账单，不对应任何执行层
//	Stage4 <- LAYER_4（结算）+ LAYER_5（账单持久化）
func MonitorLayerForStage(stage string) []string {
	switch stage {
	case BillingStage1Usage:
		return []string{MonitorLayer1UpstreamResponse, MonitorLayer2UsageParsing}
	case BillingStage2CostCalculation:
		return []string{MonitorLayer3SellingPrice}
	case BillingStage3ProviderInvoice:
		return nil
	case BillingStage4UterUserBill:
		return []string{MonitorLayer4Settlement, MonitorLayer5BillPersistence}
	default:
		return nil
	}
}
