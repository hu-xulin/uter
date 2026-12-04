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
package controller

import (
	"net/http"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/model"
)

// TestReportPricingComparisonShadowPersists 覆盖阶段一影子比对的上报入口：
// 合法结论必须落库（阶段二判据依赖样本总量），未知结论/非法数值必须拒绝。
func TestReportPricingComparisonShadowPersists(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.PricingComparisonShadowDiff{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	rec := postJSON(t, ReportPricingComparisonShadow, "/api/pricing/comparison/shadow",
		`{"model":"gpt-shadow","channel_id":7,"group":"default","verdict":"MISMATCH","local_ratio":"1.6","backend_ratio":"1.2","reason":"BADGE_RATIO_DIFFERS","observed_at":123}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), `"success":true`)

	rows, err := model.ListPricingComparisonShadowDiffs(10)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "gpt-shadow", rows[0].ModelName)
	assert.Equal(t, "mismatch", rows[0].Verdict)
	assert.Equal(t, int64(123), rows[0].ObservedAt)
	assert.Equal(t, "1.6", rows[0].LocalRatio)
	assert.Equal(t, "1.2", rows[0].BackendRatio)

	unknown := postJSON(t, ReportPricingComparisonShadow, "/api/pricing/comparison/shadow",
		`{"model":"gpt-shadow","verdict":"MAYBE"}`)
	require.Equal(t, http.StatusBadRequest, unknown.Code, unknown.Body.String())

	badRatio := postJSON(t, ReportPricingComparisonShadow, "/api/pricing/comparison/shadow",
		`{"model":"gpt-shadow","verdict":"match","local_ratio":"NaN"}`)
	require.Equal(t, http.StatusBadRequest, badRatio.Code, badRatio.Body.String())

	rows, err = model.ListPricingComparisonShadowDiffs(10)
	require.NoError(t, err)
	assert.Len(t, rows, 1, "rejected reports must not be persisted")
}
