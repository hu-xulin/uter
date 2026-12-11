package billingexpr

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestParseFirstTierMatrix 覆盖表达式形态 × 计价单位 × 可归因性，
// 锁定「第一档」的结构化提取语义（方案 §7.1 已授权的首档比价）。
func TestParseFirstTierMatrix(t *testing.T) {
	cases := []struct {
		name       string
		expression string
		wantOK     bool
		wantLabel  string
		wantAmount float64
		wantVar    string
		wantNoAmt  bool
	}{
		{
			name:       "条件分支取第一档",
			expression: `u("resolution") == "720P" ? tier("720p", u("seconds") * 0.07) : tier("480p", u("seconds") * 0.05)`,
			wantOK:     true, wantLabel: "720p", wantAmount: 0.07, wantVar: "seconds",
		},
		{
			name:       "按秒单价",
			expression: `tier("base", duration * 0.5)`,
			wantOK:     true, wantLabel: "base", wantAmount: 0.5, wantVar: "duration",
		},
		{
			name:       "按张单价",
			expression: `tier("image", u("image_count") * 0.04)`,
			wantOK:     true, wantLabel: "image", wantAmount: 0.04, wantVar: "image_count",
		},
		{
			name:       "两个计价单位不可归因",
			expression: `tier("mix", p * 0.000002 + c * 0.000008)`,
			wantOK:     true, wantLabel: "mix", wantNoAmt: true,
		},
		{
			name:       "无 tier 调用",
			expression: `p * 0.000002`,
			wantOK:     false,
		},
		{
			name:       "空表达式",
			expression: ``,
			wantOK:     false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseFirstTier(tc.expression)
			require.Equal(t, tc.wantOK, got.OK)
			if !tc.wantOK {
				return
			}
			assert.Equal(t, tc.wantLabel, got.Label)
			if tc.wantNoAmt {
				assert.Zero(t, got.UnitAmount, "多计价单位必须判为不可归因")
				return
			}
			assert.InDelta(t, tc.wantAmount, got.UnitAmount, 1e-12)
			assert.Equal(t, tc.wantVar, got.UnitVar)
		})
	}
}

func TestFirstTierConditions(t *testing.T) {
	expression := `u("resolution") == "720P" ? tier("720p", u("seconds") * 0.07) : tier("480p", u("seconds") * 0.05)`
	assert.Equal(t, []string{"720P"}, FirstTierConditions(expression))

	assert.Empty(t, FirstTierConditions(`tier("base", duration * 0.5)`))
	assert.Empty(t, FirstTierConditions(""))
}

// TestFirstTierDimensionPrices 覆盖首档静态单价提取：外部时段乘子不得混入
// 首档系数；同一变量多系数、无 tier、无计价项一律 fail-closed。
func TestFirstTierDimensionPrices(t *testing.T) {
	cases := []struct {
		name       string
		expression string
		want       map[string]float64
	}{
		{
			name:       "多维度首档",
			expression: `(tier("base", p * 0.035874 + c * 0.17937 + cr * 0.0035874)) * (weekday("Asia/Shanghai") == 0 ? 0.5 : 1)`,
			want:       map[string]float64{"p": 0.035874, "c": 0.17937, "cr": 0.0035874},
		},
		{
			name:       "时间条件选择首档",
			expression: `month("UTC") == 11 ? tier("discount", p * 1.4 + c * 7) : tier("peak", p * 2.8 + c * 14)`,
			want:       map[string]float64{"p": 1.4, "c": 7},
		},
		{
			name:       "按秒单价",
			expression: `tier("base", duration * 0.07)`,
			want:       map[string]float64{"duration": 0.07},
		},
		{
			name:       "同一变量冲突系数",
			expression: `tier("base", p * 0.3 + p * 0.5)`,
			want:       nil,
		},
		{
			name:       "无 tier 调用",
			expression: `p * 0.3`,
			want:       nil,
		},
		{
			name:       "无计价项",
			expression: `tier("base", fixed(0.02))`,
			want:       nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FirstTierDimensionPrices(tc.expression)
			if tc.want == nil {
				assert.Nil(t, got)
				return
			}
			require.Len(t, got, len(tc.want))
			for key, value := range tc.want {
				assert.InDelta(t, value, got[key], 1e-12, "变量 %s", key)
			}
		})
	}
}
