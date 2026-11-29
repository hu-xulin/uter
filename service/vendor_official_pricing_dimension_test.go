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

	"github.com/stretchr/testify/require"
)

// 官方价必须来源唯一：一个模型的参考价整体由优先级最高的来源决定。
// 缺失的维度宁可为空，也不能从次优来源拼接——跨来源拼出来的价格不属于任何
// 单一来源，会让"官网 > Models.dev > LiteLLM > 上游"的优先级与准确性语义失效。
func TestMergeOfficialReferencesKeepsSingleSourcePerModel(t *testing.T) {
	vendor := map[string]map[string]float64{
		"shared-model": {"model_ratio": 1.5, "completion_ratio": 3},
	}
	modelsDev := map[string]map[string]float64{
		"shared-model": {
			"model_ratio": 9, "completion_ratio": 18,
			"cache_ratio": 0.1, "create_cache_ratio": 1.25,
		},
		"dev-only": {"model_ratio": 2},
	}
	litellm := map[string]map[string]float64{
		"shared-model": {"model_ratio": 7, "audio_ratio": 0.5},
	}

	out := map[string]map[string]float64{}
	mergeOfficialReferences(out, vendor)
	mergeOfficialReferences(out, modelsDev)
	mergeOfficialReferences(out, litellm)

	// 官网来源整体胜出，其值不被覆盖。
	require.Equal(t, 1.5, out["shared-model"]["model_ratio"])
	require.Equal(t, 3.0, out["shared-model"]["completion_ratio"])
	// 官网缺失的维度不得由 Models.dev / LiteLLM 拼接进来。
	require.NotContains(t, out["shared-model"], "cache_ratio")
	require.NotContains(t, out["shared-model"], "create_cache_ratio")
	require.NotContains(t, out["shared-model"], "audio_ratio")
	// 仅低优先级来源承载的模型仍然保留。
	require.Equal(t, 2.0, out["dev-only"]["model_ratio"])
}

// 同一模型在一整条优先级链上都应有唯一来源：服务层合并与 controller 层合并
// 必须保持同一语义，否则低优先级来源会在 controller 层把维度重新拼回来。
func TestSingleSourceRuleAcrossFullOfficialPriceChain(t *testing.T) {
	vendor := map[string]map[string]float64{"m": {"model_ratio": 1, "completion_ratio": 2}}
	aggregated := map[string]map[string]float64{"m": {"model_ratio": 9, "cache_ratio": 0.3}}
	channel := map[string]map[string]float64{"m": {"model_ratio": 7, "audio_ratio": 0.4}}

	catalogue := map[string]map[string]float64{}
	mergeOfficialReferences(catalogue, vendor)
	mergeOfficialReferences(catalogue, aggregated)

	// 复刻 controller.mergeOfficialPriceSources 的整行 first-wins 语义。
	out := map[string]map[string]float64{}
	for model, entry := range catalogue {
		out[model] = entry
	}
	for model, entry := range channel {
		if _, ok := out[model]; !ok {
			out[model] = entry
		}
	}

	require.Equal(t, float64(1), out["m"]["model_ratio"])
	require.Equal(t, float64(2), out["m"]["completion_ratio"])
	require.NotContains(t, out["m"], "cache_ratio")
	require.NotContains(t, out["m"], "audio_ratio")
}
