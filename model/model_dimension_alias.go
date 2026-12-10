package model

import (
	"sort"
	"strings"

	"github.com/uter-ai/uter/common"
)

// ResolveModelAliasTargets 把「定价页站内模型名」解析到渠道 model_mapping
// 声明的上游真名。它是方案 C 的第一段真实来源：站内短名（seedance-2.5）
// 在官网目录里查不到时，映射目标（doubao-seedance-2-5-260628）才是有意义的
// 二次查证键。
//
// 只读、确定、fail-soft：任一渠道表不可用就跳过该表，另一张表继续工作；
// 映射环与歧义一律丢弃，绝不猜名字。
// GetAllChannelSettingModelNames 返回所有「渠道设置」行声明的模型名（去重排序）。
//
// 方案 C 不能只依赖本轮价格同步带回来的模型：渠道设置里可能存在本轮未同步的
// 渠道（例如 Uter-API / Uter-Claude / Uter-GPT / 百炼），它们同样需要补齐资料。
func GetAllChannelSettingModelNames() []string {
	if DB == nil {
		return nil
	}
	channels, err := GetAllChannelSettingsAsChannels()
	if err != nil {
		common.SysLog(common.LogText("collect channel setting model names failed: %v", err))
		return nil
	}
	seen := make(map[string]struct{})
	names := make([]string, 0)
	for _, channel := range channels {
		if channel == nil {
			continue
		}
		for _, name := range channel.GetModels() {
			trimmed := strings.TrimSpace(name)
			if trimmed == "" {
				continue
			}
			if _, dup := seen[trimmed]; dup {
				continue
			}
			seen[trimmed] = struct{}{}
			names = append(names, trimmed)
		}
	}
	sort.Strings(names)
	return names
}

// InferVendorNameForModel 复用定价页的名称归因规则，为还没有元数据行的模型
// 提供最小供应商归属；名称无法归因时返回空串，绝不新建供应商。
func InferVendorNameForModel(modelName string) string {
	return defaultVendorNameForModel(modelName)
}

func ResolveModelAliasTargets(names []string) map[string][]string {
	result := make(map[string][]string)
	if len(names) == 0 || DB == nil {
		return result
	}
	wanted := make(map[string]struct{}, len(names))
	for _, name := range names {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			wanted[trimmed] = struct{}{}
		}
	}
	if len(wanted) == 0 {
		return result
	}

	channels := make([]*Channel, 0)
	if err := DB.Model(&Channel{}).Find(&channels).Error; err != nil {
		common.SysLog(common.LogText("resolve model alias targets: relay channels unavailable: %v", err))
	}
	settings, err := GetAllChannelSettingsAsChannels()
	if err != nil {
		// channel_settings 在部分测试/旧库里不存在；不能因此阻断 relay 渠道。
		common.SysLog(common.LogText("resolve model alias targets: channel settings unavailable: %v", err))
	} else {
		channels = append(channels, settings...)
	}

	targets := make(map[string]map[string]struct{})
	for _, channel := range channels {
		if channel == nil {
			continue
		}
		mappingJSON := channel.GetModelMapping()
		if mappingJSON == "" || mappingJSON == "{}" {
			continue
		}
		mapping := make(map[string]string)
		if err := common.UnmarshalJsonStr(mappingJSON, &mapping); err != nil {
			continue
		}
		exposed := make(map[string]struct{})
		for _, name := range channel.GetModels() {
			if trimmed := strings.TrimSpace(name); trimmed != "" {
				exposed[trimmed] = struct{}{}
			}
		}
		for local := range mapping {
			if _, ok := wanted[local]; !ok {
				continue
			}
			if _, ok := exposed[local]; !ok {
				continue
			}
			tail, cyclic := followChannelModelMapping(mapping, local)
			if cyclic || tail == "" || tail == local {
				continue
			}
			if targets[local] == nil {
				targets[local] = make(map[string]struct{})
			}
			targets[local][tail] = struct{}{}
		}
	}
	for local, set := range targets {
		values := make([]string, 0, len(set))
		for value := range set {
			values = append(values, value)
		}
		sort.Strings(values)
		result[local] = values
	}
	return result
}
