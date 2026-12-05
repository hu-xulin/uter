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

// Models.dev 官方价准入 gated 解析器。
//
// 这是 parseModelsDevAllOfficialReference（legacy，按品牌名子串排序并回退最低价）
// 的准入版替代，接入真实生产调用链 aggregatedPricingSources。
//
// 与 legacy 版本的关键差异（对应任务第二章/第三章硬性要求）：
//   - 来源身份与价格排序彻底分离：只有 ClassifyModelsDevProvider 判定为
//     OFFICIAL_PROVIDER、且 OfficialPriceEligible 确认是该模型家族原厂的记录
//     才有资格进入候选；身份/资格不参与价格高低比较。
//   - 禁止用品牌名子串匹配冒充官方（legacy 的 HasPrefix/HasSuffix/Contains）。
//   - 官方 Provider 缺失时绝不回退第三方最低价，而是返回 ErrOfficialProviderNotFound
//     （对应 OFFICIAL_PROVIDER_NOT_FOUND 状态）。
//   - 同一模型多个合格官方来源时取确定性第一个（provider 名排序），价格从不作为
//     tie-breaker；缺维度只保留该官方来源自身的维度，绝不用第三方来源拼接
//     （保持整行 first-wins 契约，见 mergeOfficialReferences）。
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// ErrOfficialProviderNotFound（定义在 official_provider_identity.go）表示某来源
// 下没有任何通过官方身份准入的记录。该错误不得被降级为「取最低价回填」。
// modelsDevGatedProvider 是 models.dev api.json 中单个 provider 的节点。
// doc 为官方文档 URL，是来源身份证据；models 为该 provider 发布的模型价格。
type modelsDevGatedProvider struct {
	Doc    string                         `json:"doc"`
	Models map[string]modelsDevGatedModel `json:"models"`
}

type modelsDevGatedModel struct {
	Cost struct {
		Input      *float64 `json:"input"`
		Output     *float64 `json:"output"`
		CacheRead  *float64 `json:"cache_read"`
		CacheWrite *float64 `json:"cache_write"`
	} `json:"cost"`
}

// parseModelsDevOfficialGated 只接受通过官方身份准入的提供者记录。
// 返回的错误为 ErrOfficialProviderNotFound 时，调用方必须让该来源保持空结果，
// 不得回退到通用最低价解析器。
func parseModelsDevOfficialGated(doc string) (map[string]map[string]float64, error) {
	var raw map[string]modelsDevGatedProvider
	if err := json.Unmarshal([]byte(doc), &raw); err != nil {
		return nil, fmt.Errorf("decode models.dev all response: %w", err)
	}

	providers := make([]string, 0, len(raw))
	for provider := range raw {
		providers = append(providers, provider)
	}
	sort.Strings(providers)

	type candidate struct {
		entry map[string]float64
		price float64
	}
	selected := map[string]candidate{}

	for _, provider := range providers {
		node := raw[provider]
		// UNKNOWN_PROVIDER / 第三方 / 云托管在此被直接排除，不进入候选池。
		// docURL 缺省时 docHostMatches 不否定注册表精确命中，兼容 models.dev
		// 部分 provider 不填 doc 的真实数据。
		if ClassifyModelsDevProvider(provider, node.Doc) != ProviderOfficial {
			continue
		}

		names := make([]string, 0, len(node.Models))
		for name := range node.Models {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			cost := node.Models[name].Cost
			if cost.Input == nil || !isFinitePositive(*cost.Input) {
				continue
			}
			canonical := normalizeOfficialModelName(name)
			if canonical == "" {
				continue
			}
			// 模型家族原厂校验：防止 A 厂 provider 下的 B 厂同名模型被当官方。
			if !OfficialPriceEligible(provider, node.Doc, name) {
				continue
			}

			input := *cost.Input
			output := 0.0
			if cost.Output != nil {
				output = *cost.Output
			}
			entry := tokenReference(input, output)
			if entry == nil {
				continue
			}
			// 维度只来自该官方来源自身，禁止跨来源拼接。
			if cost.CacheRead != nil && *cost.CacheRead > 0 && input > 0 {
				setOfficialTokenRatio(entry, "cache_ratio", officialCacheReadPer1MField, input, *cost.CacheRead)
			}
			if cost.CacheWrite != nil && *cost.CacheWrite > 0 && input > 0 {
				setOfficialTokenRatio(entry, "create_cache_ratio", officialCacheWritePer1MField, input, *cost.CacheWrite)
			}

			// Multiple confirmed official records: keep the deterministic first
			// one. Price is never a tie-breaker (task forbids "take the lowest").
			if _, exists := selected[canonical]; !exists {
				selected[canonical] = candidate{entry: entry, price: input}
			}
		}
	}

	if len(selected) == 0 {
		return nil, ErrOfficialProviderNotFound
	}
	out := make(map[string]map[string]float64, len(selected))
	for name, candidate := range selected {
		out[name] = candidate.entry
	}
	return out, nil
}

// fetchModelsDevAllOfficialReferenceGated 是接入 aggregatedPricingSources 的
// fetch 实现。models.json 仅用于别名保留，不产出价格（与 legacy 行为一致）。
func fetchModelsDevAllOfficialReferenceGated(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	if strings.Contains(url, "models.json") {
		return nil, nil
	}
	return parseModelsDevOfficialGated(doc)
}
