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
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func openShadowTestDB(t *testing.T) (*gorm.DB, error) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&PricingComparisonShadowDiff{}); err != nil {
		return nil, err
	}
	return db, nil
}

func shadowDiffs(match, mismatch, skipped int) []PricingComparisonShadowDiff {
	rows := make([]PricingComparisonShadowDiff, 0, match+mismatch+skipped)
	for i := 0; i < match; i++ {
		rows = append(rows, PricingComparisonShadowDiff{Verdict: "match"})
	}
	for i := 0; i < mismatch; i++ {
		rows = append(rows, PricingComparisonShadowDiff{Verdict: "mismatch"})
	}
	for i := 0; i < skipped; i++ {
		rows = append(rows, PricingComparisonShadowDiff{Verdict: "skipped"})
	}
	return rows
}

// TestShadowPhaseTwoEligibleMatrix 锁定阶段二切换判据：可比样本量下限、
// 差异率阈值、skipped 不进分母、未知结论 fail-closed。禁止凭单次一致就
// 把展示切到后端引擎。
func TestShadowPhaseTwoEligibleMatrix(t *testing.T) {
	cases := []struct {
		name string
		rows []PricingComparisonShadowDiff
		want bool
	}{
		{"样本不足", shadowDiffs(10, 0, 500), false},
		{"恰好下限且零差异", shadowDiffs(ShadowPhaseTwoMinSamples, 0, 0), true},
		{"零差异但可比样本不足", shadowDiffs(ShadowPhaseTwoMinSamples-1, 0, 1000), false},
		{"差异率低于阈值", shadowDiffs(200, 1, 0), true},
		{"差异率等于阈值不得切换", shadowDiffs(ShadowPhaseTwoMinSamples-1, 1, 0), false},
		{"高差异率", shadowDiffs(80, 20, 0), false},
		{"skipped 不进分母", shadowDiffs(ShadowPhaseTwoMinSamples, 0, 10000), true},
		{"未知结论 fail-closed", append(shadowDiffs(ShadowPhaseTwoMinSamples, 0, 0),
			PricingComparisonShadowDiff{Verdict: "MAYBE"}), false},
		{"空样本", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ShadowPhaseTwoEligible(tc.rows))
		})
	}
}

// TestShadowVerdictNormalizesAndRejects 覆盖结论枚举的形态与 fail-closed。
func TestShadowVerdictNormalizesAndRejects(t *testing.T) {
	for _, raw := range []string{"match", " MATCH ", "Mismatch", "SKIPPED"} {
		verdict, ok := ShadowVerdict(raw)
		require.True(t, ok, raw)
		assert.Equal(t, strings.ToLower(strings.TrimSpace(raw)), verdict)
	}
	for _, raw := range []string{"", "pass", "unverified", "matched"} {
		_, ok := ShadowVerdict(raw)
		assert.False(t, ok, raw)
	}
}

// TestRecordShadowDiffRejectsUnknownVerdict 保证上报入口不会把未知结论写库，
// 否则阶段二判据会被脏数据污染。
func TestRecordShadowDiffRejectsUnknownVerdict(t *testing.T) {
	db, err := openShadowTestDB(t)
	require.NoError(t, err)
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })

	err = RecordPricingComparisonShadowDiff(PricingComparisonShadowDiff{
		ModelName: "gpt-a", Verdict: "MAYBE",
	})
	require.ErrorIs(t, err, ErrShadowVerdictInvalid)

	err = RecordPricingComparisonShadowDiff(PricingComparisonShadowDiff{
		Verdict: "match",
	})
	require.ErrorIs(t, err, ErrShadowVerdictInvalid, "缺少模型身份必须拒绝")

	require.NoError(t, RecordPricingComparisonShadowDiff(PricingComparisonShadowDiff{
		ModelName: "gpt-a", Verdict: " MISMATCH ", ObservedAt: 123,
	}))
	rows, err := ListPricingComparisonShadowDiffs(10)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "mismatch", rows[0].Verdict)
	assert.Equal(t, int64(123), rows[0].ObservedAt)

	got, err := ListPricingComparisonShadowDiffs(1)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, rows[0].ID, got[0].ID)
}

// TestShadowDiffSchemaIsFresh 防止迁移漏建字段：判据与审计都依赖 verdict /
// observed_at 的索引列，字段缺失会直接让上报失败。
func TestShadowDiffSchemaIsFresh(t *testing.T) {
	db, err := openShadowTestDB(t)
	require.NoError(t, err)
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })

	for i := 0; i < 3; i++ {
		require.NoError(t, RecordPricingComparisonShadowDiff(PricingComparisonShadowDiff{
			ModelName: fmt.Sprintf("gpt-%d", i), Verdict: "match",
		}))
	}
	rows, err := ListPricingComparisonShadowDiffs(2)
	require.NoError(t, err)
	assert.Len(t, rows, 2)
}
