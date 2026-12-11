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
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// dreamrouterKindFixture 是冻结快照中与计费种类判定相关的行级字段。
type dreamrouterKindFixture struct {
	ModelName   string  `json:"model_name"`
	QuotaType   int     `json:"quota_type"`
	ModelPrice  float64 `json:"model_price"`
	BillingExpr string  `json:"billing_expr"`
}

// loadDreamrouterKindFixtures 读取冻结快照的判定输入。
func loadDreamrouterKindFixtures(t *testing.T) map[string]dreamrouterKindFixture {
	t.Helper()
	raw, err := os.ReadFile("testdata/uterroute-pricing-20261211.json")
	require.NoError(t, err)
	var doc struct {
		Data []dreamrouterKindFixture `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &doc))
	out := make(map[string]dreamrouterKindFixture, len(doc.Data))
	for _, item := range doc.Data {
		out[item.ModelName] = item
	}
	return out
}

// TestUterRouteCardBillingKindMatchesSpecClasses 锁定核心契约：
// 规格 §6.1 的七类形态与卡片计费种类必须严格一一对应，不得有形态被压成
// 别的计费种类（例如图像 token 维度被压成「按量计费」）。
func TestUterRouteCardBillingKindMatchesSpecClasses(t *testing.T) {
	fixtures := loadDreamrouterKindFixtures(t)

	want := map[DreamrouterBillingClass]model.CardBillingKind{
		DreamrouterClassSingleToken:   model.CardKindTokenSingle,
		DreamrouterClassContextTiered: model.CardKindTokenContext,
		DreamrouterClassDateTime:      model.CardKindTokenTimeGated,
		DreamrouterClassVideoSecond:   model.CardKindVideoSecond,
		DreamrouterClassImageToken:    model.CardKindImageToken,
		DreamrouterClassPerCall:       model.CardKindTokenCall,
		DreamrouterClassRatioDerived:  model.CardKindTokenRatio,
	}

	for class, models := range DreamrouterClassRosterSnapshot() {
		expected, ok := want[class]
		require.True(t, ok, "规格形态 %s 缺少期望的计费种类声明", class)
		for _, modelName := range models {
			fixture, ok := fixtures[modelName]
			require.True(t, ok, "冻结快照缺少模型 %s", modelName)
			got := model.ClassifyCardBillingKind(model.CardBillingInput{
				ModelName:   fixture.ModelName,
				QuotaType:   fixture.QuotaType,
				ModelPrice:  fixture.ModelPrice,
				BillingExpr: fixture.BillingExpr,
			})
			assert.Equal(t, expected, got,
				"模型 %s（形态 %s）的计费种类应为 %s", modelName, class, expected)
		}
	}
}

// TestUterRouteCardBillingKindDistinguishesImageToken 锁定本次改造的核心目标：
// 图像 token 维度必须与文本 token 模型区分，不能再被压成同一种计费种类。
func TestUterRouteCardBillingKindDistinguishesImageToken(t *testing.T) {
	fixtures := loadDreamrouterKindFixtures(t)

	for _, modelName := range DreamrouterClassRosterSnapshot()[DreamrouterClassImageToken] {
		fixture := fixtures[modelName]
		got := model.ClassifyCardBillingKind(model.CardBillingInput{
			ModelName:   fixture.ModelName,
			QuotaType:   fixture.QuotaType,
			ModelPrice:  fixture.ModelPrice,
			BillingExpr: fixture.BillingExpr,
		})
		assert.Equal(t, model.CardKindImageToken, got,
			"图像 token 模型 %s 必须判定为 image_token", modelName)
	}

	for _, modelName := range DreamrouterClassRosterSnapshot()[DreamrouterClassSingleToken] {
		fixture := fixtures[modelName]
		got := model.ClassifyCardBillingKind(model.CardBillingInput{
			ModelName:   fixture.ModelName,
			QuotaType:   fixture.QuotaType,
			ModelPrice:  fixture.ModelPrice,
			BillingExpr: fixture.BillingExpr,
		})
		assert.NotEqual(t, model.CardKindImageToken, got,
			"文本 token 模型 %s 不得判定为 image_token", modelName)
	}
}

// TestUterRouteCardBillingKindWiredIntoL1 锁定「已生效、非死代码」：
// L1 规范层必须为每个模型写入 card_billing_kind，且取值全部已登记。
func TestUterRouteCardBillingKindWiredIntoL1(t *testing.T) {
	snapshot := fetchMultiGroupSnapshot(t)
	require.NotNil(t, snapshot)
	require.Len(t, snapshot.Models, 86)

	l1, err := BuildUterRouteMirrorL1(snapshot)
	require.NoError(t, err)
	require.Len(t, l1.Models, 86)

	for _, spec := range l1.Models {
		require.NotEmpty(t, spec.CardBillingKind,
			"模型 %s 未写入 card_billing_kind", spec.ModelName)
		_, ok := model.CardBillingKindInfoOf(model.CardBillingKind(spec.CardBillingKind))
		assert.True(t, ok,
			"模型 %s 的 card_billing_kind 未登记: %s", spec.ModelName, spec.CardBillingKind)
	}
}
