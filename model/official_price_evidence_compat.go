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
	"sort"
	"strconv"
	"strings"
)

// UnmarshalJSON 让旧版 Dimension Map 的 NormalizedPricing 可以兼容读取。
// 旧键（裸维度名）在读取时转成 EvidenceKey 键并降级；新键保持原样。
// 该转换只发生在反序列化入口，任何重新写回都经过 applyOfficialPriceEvidence
// 的 fail-closed 门禁，不会把降级证据自动提升为 VERIFIED。
func (v *ChannelOfficialPricing) UnmarshalJSON(data []byte) error {
	type alias ChannelOfficialPricing
	var aux alias
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*v = ChannelOfficialPricing(aux)
	report := migrateOfficialEvidenceView(v)
	if report.Downgraded > 0 {
		v.NeedsReview = true
		v.ReviewReasons = append(v.ReviewReasons,
			"legacy official evidence identities migrated: "+officialMigrationReportSummary(report))
	}
	return nil
}

// migrateOfficialEvidenceView 只处理裸维度键；返回真实迁移对照。
func migrateOfficialEvidenceView(v *ChannelOfficialPricing) OfficialEvidenceMigrationReport {
	report := OfficialEvidenceMigrationReport{BeforeRecords: 1, AfterRecords: 1, BeforeEvidence: len(v.Evidence)}
	if len(v.Evidence) == 0 {
		return report
	}
	legacy := make(map[OfficialPriceDimension]OfficialPriceEvidence)
	preserved := make(map[string]OfficialPriceEvidence)
	for key, ev := range v.Evidence {
		if strings.HasPrefix(key, officialEvidenceKeyPrefix) {
			preserved[key] = ev
			continue
		}
		legacy[OfficialPriceDimension(key)] = ev
	}
	if len(legacy) == 0 {
		report.AfterEvidence = len(v.Evidence)
		return report
	}
	migrated, migrationReport := MigrateOfficialEvidenceMap(modelKeyFromEvidence(v), legacy)
	for key, ev := range preserved {
		migrated[key] = ev
	}
	v.Evidence = migrated
	migrationReport.AfterEvidence = len(migrated)
	for _, ev := range migrated {
		if ev.Status == PriceVerificationNeedsReview || ev.Status == PriceVerificationUnverifiedValue {
			report.Downgraded++
		}
	}
	report.AfterEvidence = migrationReport.AfterEvidence
	report.PerModel = migrationReport.PerModel
	report.Downgraded = migrationReport.Downgraded
	return report
}

func modelKeyFromEvidence(v *ChannelOfficialPricing) string {
	modelKey := strings.TrimSpace(v.ModelName)
	if provider := strings.TrimSpace(v.ModelProvider); provider != "" {
		modelKey = provider + "/" + modelKey
	}
	return modelKey
}

func officialMigrationReportSummary(report OfficialEvidenceMigrationReport) string {
	return "before=" + strconv.Itoa(report.BeforeEvidence) + " after=" + strconv.Itoa(report.AfterEvidence) +
		" downgraded=" + strconv.Itoa(report.Downgraded)
}

// MigrateOfficialEvidenceInRaw 解析一段历史 NormalizedPricing（绕过自动迁移
// 以取得原始快照），输出迁移后的视图与迁移前后证据数量对照。不删记录、
// 不覆盖新键证据。
func MigrateOfficialEvidenceInRaw(raw string) (ChannelOfficialPricing, OfficialEvidenceMigrationReport, error) {
	type alias ChannelOfficialPricing
	var view alias
	if err := json.Unmarshal([]byte(raw), &view); err != nil {
		return ChannelOfficialPricing{}, OfficialEvidenceMigrationReport{}, err
	}
	result := ChannelOfficialPricing(view)
	report := migrateOfficialEvidenceView(&result)
	return result, report, nil
}

// firstEvidenceForDimension 按 EvidenceKey 字典序取某维度的第一条证据。
// 排序保证展示与来源回退不依赖 map 遍历顺序；多档场景必须逐条展示，
// 该函数只用于「取主维度来源/生效时间」这类历史兼容点。
func firstEvidenceForDimension(
	evidence map[string]OfficialPriceEvidence,
	dimension OfficialPriceDimension,
) (OfficialPriceEvidence, bool) {
	keys := evidenceKeysForDimension(evidence, dimension)
	if len(keys) == 0 {
		return OfficialPriceEvidence{}, false
	}
	return evidence[keys[0]], true
}

func evidenceKeysForDimension(
	evidence map[string]OfficialPriceEvidence,
	dimension OfficialPriceDimension,
) []string {
	keys := make([]string, 0, len(evidence))
	for key, ev := range evidence {
		if ev.Dimension == dimension {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}
