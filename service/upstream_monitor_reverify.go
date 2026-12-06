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
	"errors"
	"fmt"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// ReverifyReportBillingChain rebuilds the four-level verification chain of an
// existing report from immutable vouchers, without issuing another probe.
//
// 监测报告的四级链是生成时的快照：同请求的真实供应商账单行往往在报告生成
// 之后才导入，旧快照不会自动更新。而 force=true 每次都会产生新的 request id，
// 新请求又没有自己的账单行，靠重跑永远补不上这一层。本函数用报告里已经冻结
// 的同一 request id 重新读取快照、成本行与账单行，只重算验证链与 Stage 视图；
// score/verdict/dimensions/metrics 等探测结论一概不改。
//
// fail-closed：请求 id 缺失、快照或成本行不存在、账单行不是同请求 MATCHED 时
// 返回错误，绝不把旧链照抄成通过。
func ReverifyReportBillingChain(reportID int) (*BillingVerificationChain, error) {
	if model.DB == nil {
		return nil, errors.New("database is not available")
	}
	if reportID <= 0 {
		return nil, errors.New("invalid report id")
	}
	report, err := model.GetUpstreamMonitorReport(reportID)
	if err != nil || report == nil {
		return nil, fmt.Errorf("monitor report %d not found", reportID)
	}
	var recon BillingReconciliation
	if err := common.UnmarshalJsonStr(report.Billing, &recon); err != nil || recon.Mode != "full_chain" {
		return nil, fmt.Errorf("report %d has no full_chain billing voucher to reverify", reportID)
	}
	requestID := recon.UterRequestID
	if requestID == "" {
		return nil, fmt.Errorf("report %d has no settled request id", reportID)
	}
	snapshot, err := model.GetBillingPriceSnapshotByRequest(requestID, report.Model)
	if err != nil || snapshot == nil {
		return nil, fmt.Errorf("no frozen snapshot for request %s", requestID)
	}
	if snapshot.SettleStatus != model.BillingSnapshotStatusSettled {
		return nil, fmt.Errorf("request %s snapshot is %s, not settled", requestID, snapshot.SettleStatus)
	}
	costRows, err := model.ListBillingCostBreakdowns(requestID, "", report.Model)
	if err != nil || len(costRows) == 0 {
		return nil, fmt.Errorf("no purchase cost rows for request %s", requestID)
	}
	channelID := snapshot.ChannelId
	if channelID <= 0 {
		return nil, fmt.Errorf("snapshot for request %s has no channel id", requestID)
	}
	invoiceRow, invoice, invoiceMatched := supplierInvoiceEvidenceForRequest(channelID, requestID)
	if !invoiceMatched {
		return nil, fmt.Errorf("no matched supplier invoice line for request %s", requestID)
	}

	chain := buildBillingVerificationChain(recon, snapshot, costRows, invoiceMatched)
	// Stage 视图仍受资金隔离门禁约束：没有隔离证据时 Stage 4 只能 NOT_VERIFIED，
	// 这与 Verification/FullyVerified 的正交语义保持一致，不借此提升账户隔离结论。
	isolation, isolationReason := EvaluateSettlementIsolation(SettlementIsolationEvidence{})
	stages := ApplySettlementIsolationGate(BillingStagesFromChain(chain), isolation, isolationReason)

	var stored map[string]any
	if err := common.UnmarshalJsonStr(report.Billing, &stored); err != nil {
		return nil, fmt.Errorf("report %d billing payload is unreadable: %w", reportID, err)
	}
	stored["verification"] = chain
	// 成本验证也必须随同一冻结凭证重算：报告生成时服务端账户校验可能尚未
	// 接入或未授权，旧快照里的 BLOCKED 不能因为四级链闭合而被永久固化。
	stored["cost_verification"] = costVerificationFromMonitorEvidence(
		requestID, snapshot, costRows, invoiceRow, invoice,
	)
	stored["billing_stages"] = stages
	stored["settlement_isolation"] = isolation
	stored["reverified_at"] = time.Now().Unix()
	stored["reverify_reason"] = "four-level chain rebuilt from the same frozen request after its supplier invoice line was imported"
	encoded, err := common.Marshal(stored)
	if err != nil {
		return nil, err
	}
	if err := model.DB.Model(&model.UpstreamMonitorReport{}).
		Where("id = ?", reportID).
		Update("billing", string(encoded)).Error; err != nil {
		return nil, err
	}
	return &chain, nil
}
