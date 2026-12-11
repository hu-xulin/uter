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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dreamrouterKindFixture 是冻结快照中与计费种类判定相关的行级字段。
type dreamrouterKindFixture struct {
	ModelName   string  `json:"model_name"`
	QuotaType   int     `json:"quota_type"`
	ModelPrice  float64 `json:"model_price"`
	BillingExpr string  `json:"billing_expr"`
}

// loadDreamrouterKindFixtures 读取冻结快照的判定输入。

// TestCardBillingKindCatalogComplete 锁定计费种类真源表：
// 标识唯一、计量族合法、i18n 键非空，且覆盖规格七类所需的全部种类。

// loadDreamrouterKindFixtures 读取冻结快照的判定输入。

// TestCardBillingKindCatalogComplete 锁定计费种类真源表：
// 标识唯一、计量族合法、i18n 键非空，且覆盖规格七类所需的全部种类。
func TestCardBillingKindCatalogComplete(t *testing.T) {
	catalog := CardBillingKindCatalog()
	require.NotEmpty(t, catalog)

	seen := make(map[CardBillingKind]bool, len(catalog))
	for _, info := range catalog {
		assert.False(t, seen[info.Kind], "计费种类重复登记: %s", info.Kind)
		seen[info.Kind] = true
		assert.NotEmpty(t, info.LabelKey, "计费种类 %s 缺少展示文案键", info.Kind)
		switch info.Metering {
		case CardMeteringToken, CardMeteringRequest,
			CardMeteringImage, CardMeteringSecond:
		default:
			t.Fatalf("计费种类 %s 的计量族非法: %q", info.Kind, info.Metering)
		}
	}

	// 规格七类形态必须都有对应的计费种类可承载。
	required := []CardBillingKind{
		CardKindTokenSingle,
		CardKindTokenContext,
		CardKindTokenTimeGated,
		CardKindTokenRatio,
		CardKindImageToken,
		CardKindImageCall,
		CardKindVideoSecond,
	}
	for _, kind := range required {
		_, ok := CardBillingKindInfoOf(kind)
		assert.True(t, ok, "计费种类 %s 未登记", kind)
	}
}

// TestCardBillingKindSingleTokenNotContext 锁定「单档 vs 上下文多档」
// 的判据：引用 p 变量不足以判为上下文多档，必须存在多档分支与长度比较。
func TestCardBillingKindSingleTokenNotContext(t *testing.T) {
	single := `tier("base", p * 10 + c * 50 + cr * 1 + cc * 12.5 + cc1h * 20)`
	contextTiered := `len <= 272000 ? tier("standard", p * 0.1 + c * 0.5 + cr * 0.01 + cc * 0.125) : tier("long_context", p * 0.2 + c * 0.75 + cr * 0.02 + cc * 0.25)`
	pThreshold := `p <= 256000 ? tier("short", p * 0.3 + c * 1.8) : tier("long", p * 1.2 + c * 7.2)`

	assert.Equal(t, CardKindTokenSingle,
		ClassifyCardBillingKind(CardBillingInput{BillingExpr: single}))
	assert.Equal(t, CardKindTokenContext,
		ClassifyCardBillingKind(CardBillingInput{BillingExpr: contextTiered}))
	assert.Equal(t, CardKindTokenContext,
		ClassifyCardBillingKind(CardBillingInput{BillingExpr: pThreshold}))
}

// TestCardBillingKindTimeGated 锁定「时段门控」的判据：
// 引用时间函数即为时段门控，且必须早于上下文判据。
func TestCardBillingKindTimeGated(t *testing.T) {
	dateGated := `((month("UTC") == 10 && day("UTC") >= 14) || month("UTC") == 11) ? tier("discount", p * 2 + c * 10 + cr * 0.1) : tier("peak", p * 4 + c * 20 + cr * 0.2)`
	hourGated := `tier("base", p * 0.3 + c * 1.2 + cr * 0.01) * (hour("Asia/Shanghai") >= 19 ? 0.5 : 1)`

	assert.Equal(t, CardKindTokenTimeGated,
		ClassifyCardBillingKind(CardBillingInput{BillingExpr: dateGated}))
	assert.Equal(t, CardKindTokenTimeGated,
		ClassifyCardBillingKind(CardBillingInput{BillingExpr: hourGated}))
}

// TestCardBillingKindImageDimensionPriority 锁定图像维度优先于固定价：
// gpt-image-2 的 quota_type=1，但真实计费是图像 token 维度，不得判成按次。
func TestCardBillingKindImageDimensionPriority(t *testing.T) {
	expr := `tier("base", p * 5 + c * 0 + cr * 1.25 + img * 8 + img_o * 30)`
	got := ClassifyCardBillingKind(CardBillingInput{
		ModelName:   "gpt-image-2",
		QuotaType:   1,
		ModelPrice:  0.211,
		BillingExpr: expr,
	})
	assert.Equal(t, CardKindImageToken, got)
}

// TestCardBillingKindFailsClosedOnBrokenExpression 锁定 fail-closed：
// 表达式无法编译时不得臆测形态，退回纯倍率推导。
func TestCardBillingKindFailsClosedOnBrokenExpression(t *testing.T) {
	assert.Equal(t, CardKindTokenRatio,
		ClassifyCardBillingKind(CardBillingInput{BillingExpr: "tier(\"base\", p * 10 +"}))
	assert.Equal(t, CardKindTokenRatio,
		ClassifyCardBillingKind(CardBillingInput{BillingExpr: ""}))
}

// TestCardBillingKindFixedPriceFamilies 锁定按次绝对价按媒体族分流。
func TestCardBillingKindFixedPriceFamilies(t *testing.T) {
	assert.Equal(t, CardKindImageCall,
		ClassifyCardBillingKind(CardBillingInput{QuotaType: 1, Category: "image"}))
	assert.Equal(t, CardKindVideoCall,
		ClassifyCardBillingKind(CardBillingInput{QuotaType: 1, Category: "video"}))
	assert.Equal(t, CardKindAudioCall,
		ClassifyCardBillingKind(CardBillingInput{QuotaType: 1, Category: "audio"}))
	assert.Equal(t, CardKindTokenCall,
		ClassifyCardBillingKind(CardBillingInput{QuotaType: 1, Category: "chat"}))
}

// TestCardBillingKindPerSecondFamilies 锁定按秒价按媒体族分流。
func TestCardBillingKindPerSecondFamilies(t *testing.T) {
	assert.Equal(t, CardKindVideoSecond,
		ClassifyCardBillingKind(CardBillingInput{PerSecondUSD: 0.02, Category: "video"}))
	assert.Equal(t, CardKindAudioSecond,
		ClassifyCardBillingKind(CardBillingInput{PerSecondUSD: 0.01, Category: "audio"}))
	assert.Equal(t, CardKindImageSecond,
		ClassifyCardBillingKind(CardBillingInput{PerSecondUSD: 0.03, Category: "image"}))
}

// TestCardBillingKindAudioModelUnderChatCategory 锁定按秒语音模型的判定：
// 部分语音识别模型挂在 chat 类别下（fun-asr、paraformer-v2、qwen3-asr-flash），
// 只看 category 会把它们误判成视频按秒，卡片单位会显示成「视频」。
func TestCardBillingKindAudioModelUnderChatCategory(t *testing.T) {
	for _, name := range []string{
		"fun-asr",
		"fun-asr-flash-2026-06-15",
		"paraformer-v2",
		"paraformer-8k-v2",
		"qwen3-asr-flash",
		"qwen-audio-3.0-asr-flash",
	} {
		assert.Equal(t, CardKindAudioSecond, ClassifyCardBillingKind(CardBillingInput{
			ModelName:    name,
			Category:     "chat",
			PerSecondUSD: 0.0000263868,
		}), "按秒语音模型 %s 应判为音频按秒", name)
	}
}

// TestCardBillingKindImageCountUnitIsPerImage 锁定「按张收费」的判据：
// 图像族 + schema 按件计量（count/image/credit）即按张计费。
//
// 上游「图片生成单价」的单位正是 count（张）：qwen-image-3.0 的真实计价
// 是 `tier("qwen-image-3", u("image_count") * …)`，顶层 billing_expr 为空。
// 不读 schema 计量单位，这些模型只能退回纯倍率推导，与上游显示的
// 「/ 张」矛盾。
func TestCardBillingKindImageCountUnitIsPerImage(t *testing.T) {
	assert.Equal(t, CardKindImageCall, ClassifyCardBillingKind(CardBillingInput{
		ModelName:    "qwen-image-3.0",
		Category:     "image",
		QuotaType:    0,
		MeteredUnits: map[string]bool{"count": true},
	}))
	assert.Equal(t, CardKindImageCall, ClassifyCardBillingKind(CardBillingInput{
		ModelName:    "z-image-turbo",
		Category:     "image",
		MeteredUnits: map[string]bool{"count": true},
	}))
	// 非图像族不受按张判据影响。
	assert.Equal(t, CardKindTokenRatio, ClassifyCardBillingKind(CardBillingInput{
		ModelName:    "text-model",
		Category:     "chat",
		MeteredUnits: map[string]bool{"count": true},
	}))
}

// TestCardBillingKindVariantExpressionImageDimension 锁定插件变体表达式
// 纳入图像维度判定：任务模型的真实计价常只存在于变体里。
func TestCardBillingKindVariantExpressionImageDimension(t *testing.T) {
	got := ClassifyCardBillingKind(CardBillingInput{
		ModelName:    "gpt-image-2",
		Category:     "image",
		QuotaType:    1,
		ModelPrice:   0.211,
		VariantExprs: []string{`tier("base", p * 5 + img * 8 + img_o * 30)`},
	})
	assert.Equal(t, CardKindImageToken, got)
}

// TestCardBillingKindImageCountUsageExpr 锁定「按张计费」的表达式判据：
// 表达式按图片张数计价（u("image_count")）即按张收费。
//
// wan2.2-s2v-detect 挂在 chat 类别下且无 schema，只有表达式里的
// u("image_count") 能证明它按张计费（上游卡片显示「图片生成单价 / 张」）。
func TestCardBillingKindImageCountUsageExpr(t *testing.T) {
	assert.Equal(t, CardKindImageCall, ClassifyCardBillingKind(CardBillingInput{
		ModelName:   "wan2.2-s2v-detect",
		Category:    "chat",
		BillingExpr: `tier("official-image", u("image_count") * 0.0004804805)`,
	}))
	// 插件变体里的同一形态同样按张计费。
	assert.Equal(t, CardKindImageCall, ClassifyCardBillingKind(CardBillingInput{
		ModelName:    "qwen-image-3.0",
		Category:     "image",
		VariantExprs: []string{`tier("qwen-image-3", u("image_count") * 0.026986506747)`},
	}))
}

// TestCardBillingKindTokenUsageNotPerSecond 锁定任务分支的用量键分流：
// 按 token 维度计价的任务表达式属单档 token 计价，不得因引用了 u() 就
// 被当成按秒的任务模型。
func TestCardBillingKindTokenUsageNotPerSecond(t *testing.T) {
	assert.Equal(t, CardKindTokenSingle, ClassifyCardBillingKind(CardBillingInput{
		ModelName:   "token-metered-task-model",
		BillingExpr: `tier("base", u("tokens") * 9.8 / 1000000)`,
	}))
	// 按秒维度仍是视频按秒。
	assert.Equal(t, CardKindVideoSecond, ClassifyCardBillingKind(CardBillingInput{
		ModelName:   "second-metered-task-model",
		Category:    "video",
		BillingExpr: `tier("base", u("seconds") * 0.4)`,
	}))
}

// TestCardBillingKindCatalogLabels 锁定 12 种计费种类的展示文案键。
// 2026-12-11 用户决策：改名后「同名的合在一起」，12 种标识映射到 9 个唯一文案键。
func TestCardBillingKindCatalogLabels(t *testing.T) {
	expected := map[CardBillingKind]string{
		CardKindTokenSingle:    "Token metering",
		CardKindTokenContext:   "Tiered metering",
		CardKindTokenTimeGated: "Time-tiered",
		CardKindTokenRatio:     "Group metering",
		CardKindImageToken:     "Image billing",
		CardKindImageCall:      "Image metering",
		CardKindImageSecond:    "Second metering",
		CardKindVideoSecond:    "Second metering",
		CardKindVideoCall:      "Request metering",
		CardKindAudioSecond:    "Second metering",
		CardKindAudioCall:      "Request metering",
		CardKindTokenCall:      "Task metering",
	}
	catalog := CardBillingKindCatalog()
	require.Len(t, catalog, len(expected))
	labels := make(map[string]int)
	for _, info := range catalog {
		want, ok := expected[info.Kind]
		require.True(t, ok, "计费种类 %s 不在期望集合中", info.Kind)
		assert.Equal(t, want, info.LabelKey, "计费种类 %s 的展示文案键不匹配", info.Kind)
		labels[info.LabelKey]++
	}
	// 同名合并：12 种标识只对应 9 个唯一文案键。
	assert.Len(t, labels, 9, "同名计费种类应共享展示文案键")
	assert.Equal(t, 3, labels["Second metering"], "按秒收费应合并图像/视频/音频三种")
	assert.Equal(t, 2, labels["Request metering"], "按次收费应合并视频/音频两种")
}
