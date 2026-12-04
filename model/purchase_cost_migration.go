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
package model

import (
	"fmt"
	"strings"
)

// PurchaseCostMigrationReport 是第 11 章 §11.8.3 要求的历史成本分类统计。
// 它只读分类，不修改任何历史金额、来源、验证时间或证据，绝不伪造确认态。
type PurchaseCostMigrationReport struct {
	TotalRecords            int `json:"total_records"`
	WithPurchaseCost        int `json:"with_purchase_cost"`
	UpstreamConfirmed       int `json:"upstream_confirmed"`
	ManualConfirmed         int `json:"manual_confirmed"`
	CalculatedEstimate      int `json:"calculated_estimate"`
	InferredEstimate        int `json:"inferred_estimate"`
	LegacyUnverified        int `json:"legacy_unverified"`
	UnknownSource           int `json:"unknown_source"`
	Expired                 int `json:"expired"`
	EvidenceAssociationFail int `json:"evidence_association_fail"`
	ModelIdentityFail       int `json:"model_identity_fail"`
	DimensionIncomplete     int `json:"dimension_incomplete"`
}

// ClassifyPurchaseCostForMigration 对单条成本做历史分类，只读且 fail-closed。
// modelKey 是价格行的真实模型身份；缺失时计 ModelIdentityFail。
func ClassifyPurchaseCostForMigration(raw string, modelKey string, now int64) (state string) {
	cost := ParseChannelPurchaseCost(raw)
	if cost == nil {
		return ""
	}
	if strings.TrimSpace(modelKey) == "" {
		return "MODEL_IDENTITY_FAIL"
	}
	status := cost.TruthStatus()
	if status.IsEstimate() {
		return string(status)
	}
	if status.IsConfirmed() {
		if cost.EvidenceID == "" || cost.EvidenceHash == "" {
			return "EVIDENCE_ASSOCIATION_FAIL"
		}
		if cost.EffectiveUntil > 0 && cost.EffectiveUntil <= now {
			return "EXPIRED"
		}
		return string(status)
	}
	if cost.IsLegacyUnverified() {
		return "LEGACY_UNVERIFIED"
	}
	return "UNKNOWN_SOURCE"
}

// BuildPurchaseCostMigrationReport 汇总全部价格行的采购成本历史分类。
// 纯只读：不写库、不删记录、不升级任何估算为确认成本。
func BuildPurchaseCostMigrationReport(rows []ChannelModelPricing, now int64) PurchaseCostMigrationReport {
	report := PurchaseCostMigrationReport{TotalRecords: len(rows)}
	for _, row := range rows {
		if strings.TrimSpace(row.PurchasePricing) == "" {
			continue
		}
		report.WithPurchaseCost++
		if strings.TrimSpace(row.PricingDimensionKey) == "" || strings.TrimSpace(row.PricingUnit) == "" {
			report.DimensionIncomplete++
		}
		state := ClassifyPurchaseCostForMigration(row.PurchasePricing, row.ModelName, now)
		switch state {
		case string(PurchaseCostUpstreamConfirmed):
			report.UpstreamConfirmed++
		case string(PurchaseCostManualConfirmed):
			report.ManualConfirmed++
		case string(PurchaseCostCalculatedEstimate):
			report.CalculatedEstimate++
		case string(PurchaseCostInferredEstimate):
			report.InferredEstimate++
		case "LEGACY_UNVERIFIED":
			report.LegacyUnverified++
		case "EXPIRED":
			report.Expired++
		case "EVIDENCE_ASSOCIATION_FAIL":
			report.EvidenceAssociationFail++
		case "MODEL_IDENTITY_FAIL":
			report.ModelIdentityFail++
		case "UNKNOWN_SOURCE", "":
			report.UnknownSource++
		}
	}
	return report
}

// ValidatePurchaseCostMigrationIntegrity 校验迁移前后金额可追溯：要求每个
// 非空 PurchasePricing 都能被解析，否则返回失败原因（fail-closed）。
func ValidatePurchaseCostMigrationIntegrity(rows []ChannelModelPricing) error {
	for i, row := range rows {
		if strings.TrimSpace(row.PurchasePricing) == "" {
			continue
		}
		cost := ParseChannelPurchaseCost(row.PurchasePricing)
		if cost == nil {
			return fmt.Errorf("row %d (channel=%d model=%s) has unparseable purchase cost",
				i, row.ChannelId, row.ModelName)
		}
	}
	return nil
}
