package model

import (
	"sort"
	"strings"
)

// ModelSettingChannel 是模型管理页「渠道」标签的只读投影。
//
// 数据源固定为渠道设置页的 channel_settings 表，与管理-渠道的网关渠道表
// channels 无关；只暴露表格所需字段，上游凭据（key、setting、
// param_override 等）一律不进入响应。
type ModelSettingChannel struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Type        int    `json:"type"`
	Group       string `json:"group"`
	Status      int    `json:"status"`
	Models      string `json:"models"`
	Remark      string `json:"remark"`
	ModelCount  int    `json:"model_count"`
	CreatedTime int64  `json:"created_time"`
}

// SearchModelSettingChannels 按与厂商标签相同的接口形态返回渠道设置页的
// 渠道：内存过滤/排序/分页，规避不同数据库的模糊匹配差异；关联模型数沿用
// 渠道设置表自身的 models 逗号清单，与渠道设置页口径一致；排序为关联模型数
// 降序、同数按名称升序，与 SearchVendorsCore 一致。
func SearchModelSettingChannels(keyword string, typeFilter int, offset, limit int) ([]*ModelSettingChannel, int64, error) {
	var rows []*ChannelSetting
	if err := DB.Model(&ChannelSetting{}).
		Select("id", "name", "type", modelSettingGroupColumn(), "status", "models", "remark", "created_time").
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	keywordLower := strings.ToLower(strings.TrimSpace(keyword))
	items := make([]*ModelSettingChannel, 0, len(rows))
	for _, row := range rows {
		if typeFilter > 0 && row.Type != typeFilter {
			continue
		}
		remark := ""
		if row.Remark != nil {
			remark = *row.Remark
		}
		if keywordLower != "" &&
			!strings.Contains(strings.ToLower(row.Name), keywordLower) &&
			!strings.Contains(strings.ToLower(row.Models), keywordLower) &&
			!strings.Contains(strings.ToLower(row.Group), keywordLower) &&
			!strings.Contains(strings.ToLower(remark), keywordLower) {
			continue
		}
		items = append(items, &ModelSettingChannel{
			ID:          row.Id,
			Name:        row.Name,
			Type:        row.Type,
			Group:       row.Group,
			Status:      row.Status,
			Models:      row.Models,
			Remark:      remark,
			ModelCount:  countCommaSeparatedNames(row.Models),
			CreatedTime: row.CreatedTime,
		})
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].ModelCount != items[j].ModelCount {
			return items[i].ModelCount > items[j].ModelCount
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	total := int64(len(items))
	if offset >= len(items) {
		return []*ModelSettingChannel{}, total, nil
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end], total, nil
}

func countCommaSeparatedNames(value string) int {
	if strings.TrimSpace(value) == "" {
		return 0
	}
	count := 0
	for _, name := range strings.Split(value, ",") {
		if strings.TrimSpace(name) != "" {
			count++
		}
	}
	return count
}
