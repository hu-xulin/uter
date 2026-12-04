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
	"encoding/json"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// MigrateOfficialEvidenceKeys 把历史 NormalizedPricing 里的 Dimension Map
// 一次性迁成 EvidenceKey Map。只处理确有旧键的记录，不删除历史证据；
// 身份不明的旧证据降级为 NEEDS_REVIEW，模型级状态同步降级，避免下游
// 把待复核价格当成可发布的已验证官方价。
func MigrateOfficialEvidenceKeys(db *gorm.DB) (OfficialEvidenceMigrationReport, error) {
	report := OfficialEvidenceMigrationReport{}
	type legacyRow struct {
		Id                int64
		NormalizedPricing string
	}
	var rows []legacyRow
	if err := db.Model(&ChannelModelPricing{}).
		Select("id", "normalized_pricing").
		Where("normalized_pricing IS NOT NULL AND normalized_pricing <> ''").
		Find(&rows).Error; err != nil {
		return report, fmt.Errorf("read official evidence rows: %w", err)
	}
	for _, row := range rows {
		view, rowReport, err := MigrateOfficialEvidenceInRaw(row.NormalizedPricing)
		if err != nil {
			// 无法解析的历史 JSON 保持原样，由写入门禁继续 fail-closed，
			// 不得在这里臆造字段或删除原始内容。
			continue
		}
		if rowReport.Downgraded == 0 {
			continue
		}
		view.VerificationStatus = string(PriceVerificationNeedsReview)
		view.FreshnessState = string(PriceFreshnessStale)
		view.NeedsReview = true
		encoded, err := json.Marshal(&view)
		if err != nil {
			return report, fmt.Errorf("encode migrated evidence row %d: %w", row.Id, err)
		}
		if err := db.Model(&ChannelModelPricing{}).Where("id = ?", row.Id).Updates(map[string]interface{}{
			"normalized_pricing": string(encoded),
			"pricing_status":     ChannelPricingStatusNeedsReview,
		}).Error; err != nil {
			return report, fmt.Errorf("write migrated evidence row %d: %w", row.Id, err)
		}
		report.BeforeRecords++
		report.AfterRecords++
		report.BeforeEvidence += rowReport.BeforeEvidence
		report.AfterEvidence += rowReport.AfterEvidence
		report.Downgraded += rowReport.Downgraded
		report.PerModel = append(report.PerModel, rowReport.PerModel...)
	}
	return report, nil
}

// OfficialEvidenceMigrationSummary 输出可直接写入报告的迁移对照文本。
func OfficialEvidenceMigrationSummary(report OfficialEvidenceMigrationReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "records %d->%d, evidence %d->%d, downgraded %d",
		report.BeforeRecords, report.AfterRecords,
		report.BeforeEvidence, report.AfterEvidence, report.Downgraded)
	for _, model := range report.PerModel {
		fmt.Fprintf(&b, "; %s %d->%d (downgraded %d)",
			model.ModelKey, model.BeforeEvidence, model.AfterEvidence, model.Downgraded)
	}
	return b.String()
}
