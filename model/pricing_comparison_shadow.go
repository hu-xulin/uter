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
	"errors"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// PricingComparisonShadowDiff 是阶段一影子比对的可审计差异记录。
// 前端继续用本地算法渲染，只把逐模型比对结论上报到这里；任何展示切换
// 都必须先由 ShadowPhaseTwoEligible 判据确认，不能凭单次一致就切流量。
type PricingComparisonShadowDiff struct {
	ID           int64  `gorm:"primaryKey;autoIncrement"`
	ModelName    string `gorm:"size:255;index"`
	ChannelID    int    `gorm:"index"`
	Group        string `gorm:"size:64"`
	Verdict      string `gorm:"size:16;index"`
	LocalRatio   string `json:"local_ratio,omitempty"`
	BackendRatio string `json:"backend_ratio,omitempty"`
	Reason       string `gorm:"size:128"`
	ObservedAt   int64  `gorm:"index"`
}

func (PricingComparisonShadowDiff) TableName() string {
	return "pricing_comparison_shadow_diffs"
}

// ErrShadowVerdictInvalid 表示影子比对上报携带了无法归类的结论或缺模型身份。
var ErrShadowVerdictInvalid = errors.New("invalid pricing comparison shadow report")

// ShadowVerdict 只接受阶段一协议定义的三种结论，未知值 fail-closed 拒绝。
func ShadowVerdict(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "match", "mismatch", "skipped":
		return strings.ToLower(strings.TrimSpace(raw)), true
	default:
		return "", false
	}
}

// RecordPricingComparisonShadowDiff 持久化一条影子比对结论。
func RecordPricingComparisonShadowDiff(diff PricingComparisonShadowDiff) error {
	verdict, ok := ShadowVerdict(diff.Verdict)
	if !ok {
		return ErrShadowVerdictInvalid
	}
	diff.Verdict = verdict
	// §8.1：比例必须以十进制字符串序列化，禁止 float64 近似值进入
	// 审计记录（否则 0.1+0.2 类误差会让阶段二判据不可复现）。
	for _, raw := range []string{diff.LocalRatio, diff.BackendRatio} {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if _, err := decimal.NewFromString(strings.TrimSpace(raw)); err != nil {
			return ErrShadowVerdictInvalid
		}
	}
	diff.ModelName = strings.TrimSpace(diff.ModelName)
	if diff.ModelName == "" {
		return ErrShadowVerdictInvalid
	}
	if diff.ObservedAt <= 0 {
		diff.ObservedAt = time.Now().Unix()
	}
	if DB == nil {
		return ErrShadowVerdictInvalid
	}
	return DB.Create(&diff).Error
}

// ListPricingComparisonShadowDiffs 读取最近 limit 条结论，供阶段二判据与审计使用。
func ListPricingComparisonShadowDiffs(limit int) ([]PricingComparisonShadowDiff, error) {
	if limit <= 0 || limit > 10000 {
		limit = 1000
	}
	if DB == nil {
		return nil, ErrShadowVerdictInvalid
	}
	var rows []PricingComparisonShadowDiff
	err := DB.Order("observed_at desc, id desc").Limit(limit).Find(&rows).Error
	return rows, err
}

const (
	// ShadowPhaseTwoMinSamples 是切流量所需的最小可比样本数。
	ShadowPhaseTwoMinSamples = 100
	// ShadowPhaseTwoMaxMismatchPermille 是允许的最大差异率千分比（严格小于）。
	// 用整数比较避免 1/100 在二进制浮点下恰好略小于 0.01 而误放行。
	ShadowPhaseTwoMaxMismatchPermille = 10
)

// ShadowPhaseTwoEligible 计算阶段二切换判据。
//
// skipped 是「后端明确不可比」，既不算通过也不算失败，不进入分母；
// 只有可比样本达到最小量且差异率严格低于阈值才允许切换。样本不足、
// 出现未知结论、数值非法一律返回 false（fail-closed）。
func ShadowPhaseTwoEligible(diffs []PricingComparisonShadowDiff) bool {
	comparable, mismatch := 0, 0
	for _, diff := range diffs {
		verdict, ok := ShadowVerdict(diff.Verdict)
		if !ok {
			return false
		}
		switch verdict {
		case "skipped":
			continue
		case "mismatch":
			comparable++
			mismatch++
		case "match":
			comparable++
		}
	}
	if comparable < ShadowPhaseTwoMinSamples {
		return false
	}
	return mismatch*1000 < comparable*ShadowPhaseTwoMaxMismatchPermille
}
