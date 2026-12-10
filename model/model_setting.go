package model

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"

	"gorm.io/gorm"
)

// ModelSetting is the data row owned exclusively by the "Model Settings"
// administration page. It lives in its own table so model metadata edited
// here never changes the relay-facing `models` rows managed on the
// upstream-aligned Models page.
type ModelSetting struct {
	Id               int                  `json:"id"`
	ModelName        string               `json:"model_name" gorm:"size:128;not null;uniqueIndex:uk_model_setting_name_delete_at,priority:1"`
	Description      string               `json:"description,omitempty" gorm:"type:text"`
	Descriptions     LocalizedDescription `json:"descriptions,omitempty" gorm:"type:text;serializer:jsonMap"`
	Icon             string               `json:"icon,omitempty" gorm:"type:varchar(128)"`
	Tags             string               `json:"tags,omitempty" gorm:"type:varchar(255)"`
	VendorID         int                  `json:"vendor_id,omitempty" gorm:"index"`
	Endpoints        string               `json:"endpoints,omitempty" gorm:"type:text"`
	ContextLength    int                  `json:"context_length,omitempty" gorm:"default:0"`
	MaxOutputTokens  int                  `json:"max_output_tokens,omitempty" gorm:"default:0"`
	KnowledgeCutoff  string               `json:"knowledge_cutoff,omitempty" gorm:"type:varchar(16)"`
	ReleaseDate      string               `json:"release_date,omitempty" gorm:"type:varchar(16)"`
	InputModalities  string               `json:"input_modalities,omitempty" gorm:"type:varchar(64)"`
	OutputModalities string               `json:"output_modalities,omitempty" gorm:"type:varchar(64)"`
	Status           int                  `json:"status" gorm:"default:1"`
	SyncOfficial     int                  `json:"sync_official" gorm:"default:1"`
	CreatedTime      int64                `json:"created_time" gorm:"bigint"`
	UpdatedTime      int64                `json:"updated_time" gorm:"bigint"`
	DeletedAt        gorm.DeletedAt       `json:"-" gorm:"index;uniqueIndex:uk_model_setting_name_delete_at,priority:2"`
	NameRule         int                  `json:"name_rule" gorm:"default:0"`

	SupportedEndpoints     []string         `json:"supported_endpoints,omitempty" gorm:"-"`
	BoundChannels          []BoundChannel   `json:"bound_channels,omitempty" gorm:"-"`
	EnableGroups           []string         `json:"enable_groups,omitempty" gorm:"-"`
	QuotaTypes             []int            `json:"quota_types,omitempty" gorm:"-"`
	MatchedModels          []string         `json:"matched_models,omitempty" gorm:"-"`
	MatchedCount           int              `json:"matched_count,omitempty" gorm:"-"`
	HasMetadata            bool             `json:"has_metadata" gorm:"-"`
	ConfiguredChannelCount int              `json:"configured_channel_count" gorm:"-"`
	SquareState            ModelSquareState `json:"square_state" gorm:"-"`
}

func (ModelSetting) TableName() string {
	return "model_settings"
}

// GetAllModelSettings 保留既有调用签名；模型配置页的列表与搜索统一走
// SearchModelSettings，由 controller 传入 include_channel_models 与全部筛选条件。
func GetAllModelSettings(pageInfo *common.PageInfo, keyword string) ([]*ModelSetting, int64, error) {
	return SearchModelSettings(keyword, "", "", "", false, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
}

// SearchModelSettings 是模型配置页模型的唯一读取入口。
//
// 已落库元数据只读 model_settings；include_channel_models=true 时，再把渠道设置
// 表 channel_settings.models 中尚未建立精确元数据行的模型投影为只读展示行。
// 绝不读取管理-渠道的 channels 表，也不把渠道模型写入任何元数据表。
func SearchModelSettings(keyword, vendor, status, syncOfficial string, includeChannelModels bool, offset, limit int) ([]*ModelSetting, int64, error) {
	if !includeChannelModels || !shouldAppendChannelSettingsModels(vendor, status, syncOfficial) {
		return searchModelSettingMetadata(keyword, vendor, status, syncOfficial, offset, limit)
	}

	records, _, err := searchModelSettingMetadata(keyword, vendor, status, syncOfficial, 0, -1)
	if err != nil {
		return nil, 0, err
	}
	bindings, err := listModelSettingChannelBindings()
	if err != nil {
		return nil, 0, err
	}

	exactNames := make(map[string]struct{}, len(records))
	for _, record := range records {
		if record.NameRule == NameRuleExact {
			exactNames[record.ModelName] = struct{}{}
		}
	}
	configured := make(map[string]struct{})
	for _, binding := range bindings {
		for _, name := range binding.Models {
			configured[name] = struct{}{}
		}
	}
	for name := range exactNames {
		delete(configured, name)
	}

	names := make([]string, 0, len(configured))
	for name := range configured {
		names = append(names, name)
	}
	sort.Strings(names)
	needle := strings.ToLower(strings.TrimSpace(keyword))
	for _, name := range names {
		if needle != "" && !strings.Contains(strings.ToLower(name), needle) {
			continue
		}
		records = append(records, &ModelSetting{
			ModelName: name,
			// 渠道投影行没有落库元数据，但列表仍要显示模型自己的产品 logo。
			// 与管理-模型页同源：按模型名推导产品图标，绝不回退供应商公司 logo；
			// 推不出来时留空，由前端渲染首字母占位。
			Icon:         defaultProductIconForModel(name),
			NameRule:     NameRuleExact,
			Status:       1,
			SyncOfficial: 0,
			HasMetadata:  false,
		})
	}

	total := int64(len(records))
	return paginateModelSettings(records, offset, limit), total, nil
}

func searchModelSettingMetadata(keyword, vendor, status, syncOfficial string, offset, limit int) ([]*ModelSetting, int64, error) {
	query := DB.Model(&ModelSetting{})
	if keyword != "" {
		like, err := likeContains(keyword)
		if err != nil {
			return nil, 0, err
		}
		query = query.Where(
			"model_settings.model_name LIKE ? ESCAPE '!' OR model_settings.description LIKE ? ESCAPE '!' OR model_settings.tags LIKE ? ESCAPE '!'",
			like, like, like,
		)
	}
	if vendor != "" {
		if vendorID, err := strconv.Atoi(vendor); err == nil {
			query = query.Where("model_settings.vendor_id = ?", vendorID)
		} else {
			like, err := likeContains(vendor)
			if err != nil {
				return nil, 0, err
			}
			query = query.
				Joins("JOIN model_setting_vendors ON model_setting_vendors.id = model_settings.vendor_id").
				Where("model_setting_vendors.deleted_at IS NULL").
				Where("model_setting_vendors.name LIKE ? ESCAPE '!'", like)
		}
	}
	if statusValue, ok := parseModelStatusFilter(status); ok {
		query = query.Where("model_settings.status = ?", statusValue)
	}
	if syncValue, ok := parseModelSyncFilter(syncOfficial); ok {
		query = query.Where("model_settings.sync_official = ?", syncValue)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	items := make([]*ModelSetting, 0)
	ordered := query.Order("model_settings.id DESC")
	if offset > 0 {
		ordered = ordered.Offset(offset)
	}
	if limit >= 0 {
		ordered = ordered.Limit(limit)
	}
	if err := ordered.Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// shouldAppendChannelSettingsModels 与管理-模型页保持同一语义：一旦用户指定
// 状态、同步策略或厂商，就没有理由再追加没有这些字段的渠道投影行。
func shouldAppendChannelSettingsModels(vendor, status, syncOfficial string) bool {
	if value := strings.TrimSpace(vendor); value != "" && value != "0" {
		return false
	}
	if _, ok := parseModelStatusFilter(status); ok {
		return false
	}
	if _, ok := parseModelSyncFilter(syncOfficial); ok {
		return false
	}
	return true
}

func paginateModelSettings(items []*ModelSetting, offset, limit int) []*ModelSetting {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return []*ModelSetting{}
	}
	end := len(items)
	if limit >= 0 && limit < end-offset {
		end = offset + limit
	}
	return items[offset:end]
}

type modelSettingChannelBinding struct {
	ID     int
	Name   string
	Type   int
	Group  string
	Status int
	Models []string
}

// modelSettingGroupColumn 保证不依赖 InitDB 是否已调用：单测与请求路径都要
// 能正确引用保留字 group，PostgreSQL 使用双引号，其余方言使用反引号。
func modelSettingGroupColumn() string {
	if commonGroupCol != "" {
		return commonGroupCol
	}
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		return `"group"`
	}
	return "`group`"
}

// listModelSettingChannelBindings 只取渠道设置页命名所需的列，不读取任何凭据字段。
func listModelSettingChannelBindings() ([]modelSettingChannelBinding, error) {
	var rows []*ChannelSetting
	if err := DB.Model(&ChannelSetting{}).
		Select("id", "name", "type", modelSettingGroupColumn(), "status", "models").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	bindings := make([]modelSettingChannelBinding, 0, len(rows))
	for _, row := range rows {
		bindings = append(bindings, modelSettingChannelBinding{
			ID:     row.Id,
			Name:   row.Name,
			Type:   row.Type,
			Group:  row.Group,
			Status: row.Status,
			Models: normalizeLookupValues(strings.Split(row.Models, ",")),
		})
	}
	return bindings, nil
}

// MatchesName 与模型页使用同一套名称规则，但数据来自独立的 model_settings 表。
func (mi *ModelSetting) MatchesName(name string) bool {
	return matchesModelNameByRule(mi.NameRule, mi.ModelName, name)
}

// EnrichModelSettings 填充模型配置页展示所需的运行时字段。
// 渠道绑定来自 channel_settings；可见性策略来自 model_settings，两张表互不写入。
func EnrichModelSettings(rows []*ModelSetting) error {
	if len(rows) == 0 {
		return nil
	}
	bindings, err := listModelSettingChannelBindings()
	if err != nil {
		return err
	}
	configured := make(map[string][]int)
	available := make(map[string]bool)
	configuredNames := make(map[string]struct{})
	for _, binding := range bindings {
		for _, name := range binding.Models {
			configured[name] = append(configured[name], binding.ID)
			configuredNames[name] = struct{}{}
			if binding.Status == 1 {
				available[name] = true
			}
		}
	}

	var metadata []ModelSetting
	if err := DB.Find(&metadata).Error; err != nil {
		return err
	}
	nameSet := make(map[string]struct{}, len(configuredNames)+len(rows))
	for name := range configuredNames {
		nameSet[name] = struct{}{}
	}
	for _, row := range rows {
		if row != nil && row.NameRule == NameRuleExact {
			nameSet[row.ModelName] = struct{}{}
		}
	}
	names := make([]string, 0, len(nameSet))
	for name := range nameSet {
		names = append(names, name)
	}
	resolved := resolveModelSettingMetadata(metadata, names)
	states := make(map[string]ModelSquareState, len(names))
	for _, name := range names {
		state := ModelSquareUnavailable
		if policy := resolved[name]; policy != nil && policy.Status != 1 {
			state = ModelSquareHidden
		} else if available[name] {
			state = ModelSquareVisible
		}
		states[name] = state
	}

	for _, row := range rows {
		if row == nil {
			continue
		}
		row.HasMetadata = row.Id > 0
		channelByID := make(map[int]BoundChannel)
		groups := make(map[string]struct{})
		matchedNames := make(map[string]struct{})
		for _, binding := range bindings {
			for _, name := range binding.Models {
				if !row.MatchesName(name) {
					continue
				}
				matchedNames[name] = struct{}{}
				channelByID[binding.ID] = BoundChannel{Name: binding.Name, Type: binding.Type}
				for _, group := range strings.Split(binding.Group, ",") {
					if group = strings.TrimSpace(group); group != "" {
						groups[group] = struct{}{}
					}
				}
			}
		}

		row.BoundChannels = nil
		row.EnableGroups = nil
		row.SupportedEndpoints = nil
		row.QuotaTypes = nil
		row.MatchedModels = nil
		row.MatchedCount = 0
		for _, channel := range channelByID {
			row.BoundChannels = append(row.BoundChannels, channel)
		}
		sort.Slice(row.BoundChannels, func(i, j int) bool {
			if row.BoundChannels[i].Name == row.BoundChannels[j].Name {
				return row.BoundChannels[i].Type < row.BoundChannels[j].Type
			}
			return row.BoundChannels[i].Name < row.BoundChannels[j].Name
		})
		for group := range groups {
			row.EnableGroups = append(row.EnableGroups, group)
		}
		sort.Strings(row.EnableGroups)
		row.ConfiguredChannelCount = len(channelByID)

		if row.NameRule == NameRuleExact {
			if state, ok := states[row.ModelName]; ok {
				row.SquareState = state
			} else if row.Status != 1 {
				row.SquareState = ModelSquareHidden
			} else {
				row.SquareState = ModelSquareUnavailable
			}
			continue
		}

		for name := range matchedNames {
			row.MatchedModels = append(row.MatchedModels, name)
		}
		sort.Strings(row.MatchedModels)
		row.MatchedCount = len(row.MatchedModels)
		total, visible, hidden := len(matchedNames), 0, 0
		for name := range matchedNames {
			switch states[name] {
			case ModelSquareVisible:
				visible++
			case ModelSquareHidden:
				hidden++
			}
		}
		row.SquareState = ModelSquareUnavailable
		switch {
		case total == 0 && row.Status != 1:
			row.SquareState = ModelSquareHidden
		case total > 0 && hidden == total:
			row.SquareState = ModelSquareHidden
		case total > 0 && visible == total:
			row.SquareState = ModelSquareVisible
		case visible > 0:
			row.SquareState = ModelSquarePartial
		}
	}
	return nil
}

// resolveModelSettingMetadata 保持与模型页相同的元数据优先级：
// 精确 > 前缀 > 后缀 > 包含，同类规则第一条命中生效。
func resolveModelSettingMetadata(records []ModelSetting, names []string) map[string]*ModelSetting {
	resolved := make(map[string]*ModelSetting, len(names))
	for i := range records {
		if records[i].NameRule == NameRuleExact {
			resolved[records[i].ModelName] = &records[i]
		}
	}
	for _, rule := range []int{NameRulePrefix, NameRuleSuffix, NameRuleContains} {
		for i := range records {
			metadata := &records[i]
			if metadata.NameRule != rule {
				continue
			}
			for _, name := range names {
				if _, exists := resolved[name]; !exists && matchesModelNameByRule(rule, metadata.ModelName, name) {
					resolved[name] = metadata
				}
			}
		}
	}
	return resolved
}

func GetModelSettingById(id int) (*ModelSetting, error) {
	row := &ModelSetting{}
	if err := DB.Where("id = ?", id).First(row).Error; err != nil {
		return nil, err
	}
	return row, nil
}

func CreateModelSetting(row *ModelSetting) error {
	now := time.Now().Unix()
	if row.CreatedTime == 0 {
		row.CreatedTime = now
	}
	if row.UpdatedTime == 0 {
		row.UpdatedTime = now
	}
	return DB.Create(row).Error
}

func UpdateModelSetting(row *ModelSetting) error {
	row.UpdatedTime = time.Now().Unix()
	return DB.Save(row).Error
}

func DeleteModelSettingById(id int) error {
	return DB.Where("id = ?", id).Delete(&ModelSetting{}).Error
}
