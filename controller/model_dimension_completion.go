package controller

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// completeMissingDimensions 是方案 C 的补全入口。
//
// 顺序严格固定：
//  1. 内部目录：仓库内随版本发布的中文模型文档，只取第一段说明文本；
//  2. 上游渠道：channel.model_mapping 把站点短名解析成上游真名，作为下一层的
//     精确查证键，本身不产出任何值；
//  3. 官方网站：basellm + models.dev 目录，只取描述/图标/标签/规格真值；
//  4. LLM：仅在前三层都没有描述时生成一句文本，且只能写 description。
//
// 价格不在本链路里：金额分档仍由 B1 从上游 billing_expr 原文解析，禁止推导。
func completeMissingDimensions(ctx context.Context, names []string) {
	// 渠道设置里的全部模型都与本轮同步模型取并集：其他未同步渠道同样享有
	// 补全能力，且结果不依赖渠道顺序。
	names = mergeDimensionModelNames(names, model.GetAllChannelSettingModelNames())
	if len(names) == 0 {
		return
	}
	aliases := model.ResolveModelAliasTargets(names)
	catalog, _, err := officialCatalogForFill(ctx)
	if err != nil {
		common.SysLog(fmt.Sprintf("dimension completion: official catalog unavailable: %v", err))
		catalog = nil
	}
	modelsURL, _ := getUpstreamURLs(officialDataFillLocale)

	candidates := make(map[string][]model.DimensionCandidate, len(names))
	for _, rawName := range names {
		name := strings.TrimSpace(rawName)
		if name == "" {
			continue
		}
		// 内置描述优先：渠道私有短名（seedance-* 等）官方目录与内部文档都
		// 无法精确覆盖，内部文档只能给出整条系列的通用说明，且子串匹配曾把
		// seedance-2.0-mini 误配到 Gemini 音频文档。内置表按真实模型名给出
		// 一一对应的确定性描述，且自带七语副本，放在候选首位保证最贴近的
		// 描述先落库（MergeDimensionCandidates 先到先得）。
		addBuiltinDescriptionCandidate(candidates, name)
		addInternalDocCandidate(candidates, name, name)
		for _, target := range aliases[name] {
			if values, ok := catalog[target]; ok {
				candidates[name] = append(candidates[name], model.DimensionCandidate{
					ModelName: name,
					Source:    model.DimensionSourceOfficial,
					URL:       modelsURL + "#" + target,
					Values:    values,
				})
			}
			addInternalDocCandidate(candidates, name, target)
		}
		if !candidateHasDescription(candidates[name]) {
			facts := dimensionFacts(candidates[name])
			if text, ok := generatedDescriptionFromFacts(ctx, name, facts); ok {
				candidates[name] = append(candidates[name], model.DimensionCandidate{
					ModelName: name,
					Source:    model.DimensionSourceLLM,
					URL:       "llm:description-generation",
					Values:    model.MetadataValues{Description: text},
				})
			}
		}
	}

	result, err := model.ApplyDimensionCompletions(candidates)
	if err != nil {
		common.SysLog(fmt.Sprintf("dimension completion failed: %v", err))
		return
	}
	if len(result.Updated) > 0 {
		common.SysLog(fmt.Sprintf("dimension completion filled %d models: %v", len(result.Updated), result.Updated))
	}
}

// addBuiltinDescriptionCandidate 把模型的内置确定性描述作为最高优先级候选。
//
// 内置描述自带七语副本，这里在候选之外直接写入多语列：ApplyDimensionCompletions
// 的描述落库只会检测单字段语种、写进一个语种位，若只走候选，其余六语仍要等
// LLM 补译——而这些私有模型往往没有配置翻译模型，界面就会回退到单一语种。
// 写入复用 FillLocalizedDescriptions 的「只补空白」语义，绝不覆盖已有译文。
func addBuiltinDescriptionCandidate(candidates map[string][]model.DimensionCandidate, modelName string) {
	builtin := model.BuiltinDescriptionForModel(modelName)
	if len(builtin) == 0 {
		return
	}

	candidates[modelName] = append(candidates[modelName], model.DimensionCandidate{
		ModelName: modelName,
		Source:    model.DimensionSourceBuiltin,
		URL:       "builtin:seedance-descriptions",
		Values: model.MetadataValues{
			Description: strings.TrimSpace(builtin.Resolve("zh")),
		},
	})

	if model.DB == nil {
		return
	}
	if _, err := model.FillLocalizedDescriptions(map[string]map[string]string{
		modelName: map[string]string(builtin),
	}); err != nil {
		common.SysLog(fmt.Sprintf("builtin description fill failed for %s: %v", modelName, err))
	}
}

func addInternalDocCandidate(candidates map[string][]model.DimensionCandidate, modelName, lookupName string) {
	description, path := model.InternalModelDocDescription(lookupName)
	if description == "" {
		return
	}
	candidates[modelName] = append(candidates[modelName], model.DimensionCandidate{
		ModelName: modelName,
		Source:    model.DimensionSourceInternal,
		URL:       path,
		Values:    model.MetadataValues{Description: description},
	})
}

func candidateHasDescription(candidates []model.DimensionCandidate) bool {
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate.Values.Description) != "" {
			return true
		}
	}
	return false
}

// dimensionFacts 只汇总非价格文本/规格，作为 LLM 补描述的依据。
func mergeDimensionModelNames(groups ...[]string) []string {
	seen := make(map[string]struct{})
	for _, group := range groups {
		for _, raw := range group {
			if name := strings.TrimSpace(raw); name != "" {
				seen[name] = struct{}{}
			}
		}
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func dimensionFacts(candidates []model.DimensionCandidate) string {
	parts := make([]string, 0, 4)
	for _, candidate := range candidates {
		values := candidate.Values
		if values.Vendor != "" {
			parts = append(parts, "vendor="+values.Vendor)
		}
		if values.Tags != "" {
			parts = append(parts, "tags="+values.Tags)
		}
		if values.InputModalities != "" {
			parts = append(parts, "input="+values.InputModalities)
		}
		if values.OutputModalities != "" {
			parts = append(parts, "output="+values.OutputModalities)
		}
		if values.ReleaseDate != "" {
			parts = append(parts, "release="+values.ReleaseDate)
		}
	}
	return strings.Join(parts, "; ")
}
