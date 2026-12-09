package service

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

// 本文件用 85 条真实上游快照验证 L1/L2 的完整性。断言都是精确值，
// 不用"函数被调用过"代替结果校验。

func TestUterRouteMirrorL1FullReplay(t *testing.T) {
	snapshot := loadUterRouteFixtureSnapshot(t)
	l1, err := BuildUterRouteMirrorL1(snapshot)
	require.NoError(t, err)
	require.Len(t, l1.Models, 85)
	require.Len(t, l1.Fingerprint, 64)
	require.NotEmpty(t, l1.Policy.Levels)
	require.NotEmpty(t, l1.Policy.BaseTable)
	require.NotEmpty(t, l1.Selection.AutoGroups)

	counts := map[UterRouteMirrorMode]int{}
	for _, spec := range l1.Models {
		counts[spec.Mode]++
		// 模式互斥：一条记录只能命中一种。
		require.Contains(t,
			[]UterRouteMirrorMode{
				UterRouteMirrorModeExpression,
				UterRouteMirrorModeRatio,
				UterRouteMirrorModePerCall,
			}, spec.Mode, spec.ModelName)
		require.NotEmpty(t, spec.Dimensions, spec.ModelName)
	}
	require.Equal(t, 45, counts[UterRouteMirrorModeExpression])
	require.Equal(t, 32, counts[UterRouteMirrorModeRatio])
	require.Equal(t, 8, counts[UterRouteMirrorModePerCall])

	// 折扣表两级回退：等级表与基础表键集合不同，缺一不可。
	require.NotEmpty(t, l1.Policy.LevelTable)
	levelOnly := 0
	for group := range l1.Policy.LevelTable["default"] {
		if _, ok := l1.Policy.BaseTable[group]; !ok {
			levelOnly++
		}
	}
	require.Greater(t, levelOnly, 0, "等级表应存在基础表没有的键，证明不能只查一张表")
}

func TestUterRouteMirrorL1Verbatim(t *testing.T) {
	snapshot := loadUterRouteFixtureSnapshot(t)
	l1, err := BuildUterRouteMirrorL1(snapshot)
	require.NoError(t, err)
	failures := l1.VerifyVerbatim(snapshot)
	require.Empty(t, failures, "逐字回溯失败: %+v", failures)
}

// TestUterRouteMirrorL2DiscountCoverage 验证 85 模型 × 6 等级全部取到折扣，
// 且每个组合都能产出目录价与分组价。
func TestUterRouteMirrorL2DiscountCoverage(t *testing.T) {
	snapshot := loadUterRouteFixtureSnapshot(t)
	l1, err := BuildUterRouteMirrorL1(snapshot)
	require.NoError(t, err)

	levels := []string{"default", "vip", "svip", "lvip", "duser", "claude-official"}
	statusCount := map[string]int{}
	emptyCatalogue := make([]string, 0)
	for _, spec := range l1.Models {
		for _, level := range levels {
			price := DeriveUterRouteMirrorPrice(snapshot, spec, level)
			statusCount[price.Status]++
			if price.Status != UterRouteMirrorPriceOK {
				continue
			}
			require.Greater(t, price.DiscountRatio, 0.0, "%s/%s", spec.ModelName, level)
			require.NotEmpty(t, price.GroupPrice, "%s/%s", spec.ModelName, level)
			if len(price.Catalogue) == 0 {
				emptyCatalogue = append(emptyCatalogue, spec.ModelName+"/"+level)
			}
		}
	}
	require.Zero(t, statusCount[UterRouteMirrorPriceNoDiscount], "折扣必须 85×6 全覆盖")
	require.Empty(t, emptyCatalogue)
	sort.Strings(emptyCatalogue)
	t.Logf("状态分布: %+v", statusCount)
}

// TestUterRouteMirrorL2MultiUnitNotScalar 验证多单位档位逐维度展开，
// 绝不压成单一标量：这是设计 §4 / V27 的硬约束。
func TestUterRouteMirrorL2MultiUnitNotScalar(t *testing.T) {
	snapshot := loadUterRouteFixtureSnapshot(t)
	l1, err := BuildUterRouteMirrorL1(snapshot)
	require.NoError(t, err)

	multiUnit := 0
	for _, spec := range l1.Models {
		if spec.Mode != UterRouteMirrorModeExpression {
			continue
		}
		price := DeriveUterRouteMirrorPrice(snapshot, spec, "default")
		require.Equal(t, UterRouteMirrorPriceOK, price.Status, spec.ModelName)
		require.NotEmpty(t, price.Tiers, spec.ModelName)
		for _, tier := range price.Tiers {
			if len(tier.Dimensions) > 1 {
				multiUnit++
				require.False(t, tier.Comparable,
					"%s/%s 含 %d 个计价单位，不得判为可比价", spec.ModelName, tier.Label, len(tier.Dimensions))
			}
			for _, dimension := range tier.Dimensions {
				require.True(t, dimension.Present, spec.ModelName)
				require.Greater(t, dimension.Value, 0.0, "%s/%s/%s", spec.ModelName, tier.Label, dimension.Key)
				require.NotEmpty(t, dimension.Unit)
			}
		}
	}
	require.Greater(t, multiUnit, 0, "快照存在多单位档位，必须被逐维度保留")
}

// TestUterRouteMirrorL2RatioCatalogue 验证 R 模式口径：input = model_ratio × 2，
// 其余维度由 input 派生，cache_storage 独立不缩放。
func TestUterRouteMirrorL2RatioCatalogue(t *testing.T) {
	snapshot := loadUterRouteFixtureSnapshot(t)
	l1, err := BuildUterRouteMirrorL1(snapshot)
	require.NoError(t, err)

	checked := 0
	for _, spec := range l1.Models {
		if spec.Mode != UterRouteMirrorModeRatio {
			continue
		}
		item, ok := findUterRouteModel(snapshot, spec.ModelName)
		require.True(t, ok)
		if item.ModelRatio == nil {
			continue
		}
		price := DeriveUterRouteMirrorPrice(snapshot, spec, "default")
		require.Equal(t, UterRouteMirrorPriceOK, price.Status, spec.ModelName)
		input := dimensionValue(price.Catalogue, UterRouteMirrorDimInput)
		require.InDelta(t, *item.ModelRatio*2, input, 1e-9, spec.ModelName)
		if item.CompletionRatio != nil {
			output := dimensionValue(price.Catalogue, UterRouteMirrorDimOutput)
			require.InDelta(t, input**item.CompletionRatio, output, 1e-9, spec.ModelName)
		}
		checked++
	}
	require.Greater(t, checked, 0, "必须覆盖至少一个倍率模型")
}

// TestUterRouteMirrorL2PerCallCatalogue 验证 P 模式口径：model_price 为按次价。
func TestUterRouteMirrorL2PerCallCatalogue(t *testing.T) {
	snapshot := loadUterRouteFixtureSnapshot(t)
	l1, err := BuildUterRouteMirrorL1(snapshot)
	require.NoError(t, err)

	checked := 0
	for _, spec := range l1.Models {
		if spec.Mode != UterRouteMirrorModePerCall {
			continue
		}
		item, ok := findUterRouteModel(snapshot, spec.ModelName)
		require.True(t, ok)
		require.NotNil(t, item.ModelPrice)
		price := DeriveUterRouteMirrorPrice(snapshot, spec, "default")
		require.Equal(t, UterRouteMirrorPriceOK, price.Status, spec.ModelName)
		require.Len(t, price.Catalogue, 1, spec.ModelName)
		require.Equal(t, UterRouteMirrorDimPerCall, price.Catalogue[0].Key)
		require.InDelta(t, *item.ModelPrice, price.Catalogue[0].Value, 1e-12)
		require.InDelta(t, *item.ModelPrice*price.DiscountRatio, price.GroupPrice[0].Value, 1e-12)
		checked++
	}
	require.Greater(t, checked, 0)
}

func dimensionValue(dimensions []UterRouteMirrorDimension, key string) float64 {
	for _, dimension := range dimensions {
		if dimension.Key == key {
			return dimension.Value
		}
	}
	return 0
}
