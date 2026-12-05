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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/pkg/billingexpr"
)

// 默认 1.10 加价已全局移除。优特价不再由 internal ×1.10 派生，而是完全由
// 价格配置规则（批量倍率、渠道规则）生成。保留以下表达式缩放测试，因为
// scaleBillingExprByFactor 是批量倍率的通用工具，仍需验证它能逐档缩放。

// TestScaleBillingExprByFactorSecondsResolutionBranches 验证按秒三元计价
// 表达式的每一档价格字面量都能被缩放（百炼视频 720P/1080P）。
func TestScaleBillingExprByFactorSecondsResolutionBranches(t *testing.T) {
	const expr = `tier("bailian-video", u("seconds") * (u("resolution") == "1080P" ? 0.165026 : u("resolution") == "720P" ? 0.123769 : 0.0618845))`
	scaled, ok := scaleBillingExprByFactor(expr, 0.5)
	require.True(t, ok, "seconds-resolution price expression must be scalable")
	require.NotEqual(t, expr, scaled)

	in1080 := billingexpr.RequestInput{Usage: map[string]any{"seconds": 3.0, "resolution": "1080P"}}
	in720 := billingexpr.RequestInput{Usage: map[string]any{"seconds": 3.0, "resolution": "720P"}}
	for _, in := range []billingexpr.RequestInput{in1080, in720} {
		base, _, baseErr := billingexpr.RunExprWithRequest(expr, billingexpr.TokenParams{}, in)
		got, _, gotErr := billingexpr.RunExprWithRequest(scaled, billingexpr.TokenParams{}, in)
		require.NoError(t, baseErr)
		require.NoError(t, gotErr)
		assert.InDelta(t, base*0.5, got, 1e-6, "scaled=%s", scaled)
	}
}

// 图片任务价格同样是用量事实三元分支里的美元字面量。仅识别 seconds
// 会让 qwen-image / z-image 行 fail-closed 并保持零计费。
func TestBailianImageExpressionScaleByFactor(t *testing.T) {
	const expr = `tier("qwen-image", u("image_count") * (u("output_image_type") == "qima_output_2k" ? 0.5 : 0.2) + u("input_image_count") * (u("output_image_type") == "qima_output_2k" ? 0.3 : 0.1))`
	scaled, ok := scaleBillingExprByFactor(expr, 0.5)
	require.True(t, ok, "image task price expression must be scalable")
	require.NotEqual(t, expr, scaled)

	in := billingexpr.RequestInput{Usage: map[string]any{
		"image_count": 2.0, "input_image_count": 1.0, "output_image_type": "qima_output_1k",
	}}
	base, _, err := billingexpr.RunExprWithRequest(expr, billingexpr.TokenParams{}, in)
	require.NoError(t, err)
	got, _, err := billingexpr.RunExprWithRequest(scaled, billingexpr.TokenParams{}, in)
	require.NoError(t, err)
	assert.InDelta(t, base*0.5, got, 1e-6, "scaled=%s", scaled)
}

func TestScaleBillingExprFlatImageUsagePrice(t *testing.T) {
	expr := `tier("official-image", u("image_count") * 0.029985007496251877)`
	scaled, ok := scaleBillingExprByFactor(expr, 0.5)
	require.True(t, ok, "flat per-image usage price must be scalable")
	assert.Equal(t, `tier("official-image", u("image_count") * 0.0149925037)`, scaled)

	// 三元图片价格的所有分支都要被缩放，且不能被 flat pass 重复缩放。
	ternary := `tier("official-image-2tier", u("image_count") * (u("output_image_type") == "qima_output_2k" ? 0.07496251874062969 : 0.037481259370314844))`
	scaled, ok = scaleBillingExprByFactor(ternary, 0.5)
	require.True(t, ok)
	assert.Equal(t, `tier("official-image-2tier", u("image_count") * (u("output_image_type") == "qima_output_2k" ? 0.0374812594 : 0.0187406297))`, scaled)
}


// FX conversion must preserve the decimal factor through expression rewriting;
// no intermediate Float64 conversion is permitted on this path.
func TestScaleBillingExprByDecimalPreservesFXPrecision(t *testing.T) {
	factor, err := decimal.NewFromString("0.123456789012345678")
	require.NoError(t, err)

	scaled, ok := scaleBillingExprByDecimal(`tier("fx", fixed(0.123456789012345678))`, factor)
	require.True(t, ok)
	require.Equal(t, `tier("fx", fixed(0.0152415788))`, scaled)
	require.True(t, NormalizeUpstreamExpression(scaled).Executable)
}
