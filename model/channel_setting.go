package model

import (
	"database/sql/driver"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"

	"gorm.io/gorm"
)

// ChannelSetting is the data row owned exclusively by the "Channel Settings"
// administration page. It is stored in its own table so that channels managed
// here never share state with the channels managed on the upstream-aligned
// "Channels" page. Do not replace this type with Channel: the two pages are
// deliberately isolated at the data layer.
type ChannelSetting struct {
	Id                 int                `json:"id"`
	Type               int                `json:"type" gorm:"default:0"`
	Key                string             `json:"key" gorm:"not null"`
	OpenAIOrganization *string            `json:"openai_organization"`
	TestModel          *string            `json:"test_model"`
	Status             int                `json:"status" gorm:"default:1"`
	Name               string             `json:"name" gorm:"index"`
	Weight             *uint              `json:"weight" gorm:"default:0"`
	CreatedTime        int64              `json:"created_time" gorm:"bigint"`
	TestTime           int64              `json:"test_time" gorm:"bigint"`
	ResponseTime       int                `json:"response_time"`
	BaseURL            *string            `json:"base_url" gorm:"column:base_url;default:''"`
	Other              string             `json:"other"`
	Balance            float64            `json:"balance"`
	BalanceUpdatedTime int64              `json:"balance_updated_time" gorm:"bigint"`
	Models             string             `json:"models"`
	Group              string             `json:"group" gorm:"type:varchar(64);default:'default'"`
	UsedQuota          int64              `json:"used_quota" gorm:"bigint;default:0"`
	ModelMapping       *string            `json:"model_mapping" gorm:"type:text"`
	StatusCodeMapping  *string            `json:"status_code_mapping" gorm:"type:varchar(1024);default:''"`
	Priority           *int64             `json:"priority" gorm:"bigint;default:0"`
	AutoBan            *int               `json:"auto_ban" gorm:"default:1"`
	OtherInfo          string             `json:"other_info"`
	Tag                *string            `json:"tag" gorm:"index"`
	Setting            *string            `json:"setting" gorm:"type:text"`
	ParamOverride      *string            `json:"param_override" gorm:"type:text"`
	HeaderOverride     *string            `json:"header_override" gorm:"type:text"`
	Remark             *string            `json:"remark" gorm:"type:varchar(255)"`
	ChannelInfo        ChannelSettingInfo `json:"channel_info" gorm:"type:json"`
	OtherSettings      string             `json:"settings" gorm:"column:settings"`

	MaskedKey string `json:"masked_key,omitempty" gorm:"-"`
}

// ChannelSettingInfo mirrors ChannelInfo so the settings page can present the
// same multi-key controls without depending on the Channel data model.
type ChannelSettingInfo struct {
	IsMultiKey             bool                  `json:"is_multi_key"`
	MultiKeySize           int                   `json:"multi_key_size"`
	MultiKeyStatusList     map[int]int           `json:"multi_key_status_list"`
	MultiKeyDisabledReason map[int]string        `json:"multi_key_disabled_reason,omitempty"`
	MultiKeyDisabledTime   map[int]int64         `json:"multi_key_disabled_time,omitempty"`
	MultiKeyPollingIndex   int                   `json:"multi_key_polling_index"`
	MultiKeyMode           constant.MultiKeyMode `json:"multi_key_mode"`
}

// Value implements driver.Valuer. ChannelInfo on the relay table already
// serialises this payload as a JSON string; ChannelSettingInfo must mirror it
// or every insert through CreateChannelSetting fails on SQLite/MySQL/Postgres
// with "unsupported type model.ChannelSettingInfo, a struct".
func (info ChannelSettingInfo) Value() (driver.Value, error) {
	b, err := common.Marshal(&info)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan implements sql.Scanner for the same JSON column.
func (info *ChannelSettingInfo) Scan(value any) error {
	return common.Unmarshal(jsonScanBytes(value), info)
}

func (ChannelSetting) TableName() string {
	return "channel_settings"
}

func NewChannelSetting() *ChannelSetting {
	return &ChannelSetting{
		CreatedTime:   time.Now().Unix(),
		Group:         "default",
		ChannelInfo:   ChannelSettingInfo{MultiKeyMode: constant.MultiKeyModeRandom},
		OtherSettings: "{}",
	}
}

func GetAllChannelSettings(pageInfo *common.PageInfo, groupFilter string, statusFilter int, typeFilter int) ([]*ChannelSetting, int64, map[int64]int64, error) {
	query := buildChannelSettingListQuery(groupFilter, statusFilter, typeFilter)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, nil, err
	}

	items := make([]*ChannelSetting, 0)
	sortOptions := NewChannelSortOptions("id", "desc", true)
	if err := sortOptions.Apply(query).Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Omit("key").Find(&items).Error; err != nil {
		return nil, 0, nil, err
	}

	var counts []struct {
		Type  int64
		Count int64
	}
	if err := buildChannelSettingListQuery(groupFilter, statusFilter, -1).Select("type, count(*) as count").Group("type").Find(&counts).Error; err != nil {
		return nil, 0, nil, err
	}
	typeCounts := make(map[int64]int64, len(counts))
	for _, row := range counts {
		typeCounts[row.Type] = row.Count
	}
	return items, total, typeCounts, nil
}

func buildChannelSettingListQuery(groupFilter string, statusFilter int, typeFilter int) *gorm.DB {
	query := DB.Model(&ChannelSetting{})
	if groupFilter != "" {
		query = query.Where("`group` = ?", groupFilter)
	}
	switch statusFilter {
	case 0:
		query = query.Where("status = ?", 0)
	case 1:
		query = query.Where("status = ?", 1)
	}
	if typeFilter >= 0 {
		query = query.Where("type = ?", typeFilter)
	}
	return query
}

func GetChannelSettingById(id int, includeKey bool) (*ChannelSetting, error) {
	row := &ChannelSetting{}
	query := DB.Where("id = ?", id)
	if !includeKey {
		query = query.Omit("key")
	}
	if err := query.First(row).Error; err != nil {
		return nil, err
	}
	return row, nil
}

func CreateChannelSetting(row *ChannelSetting) error {
	if row.CreatedTime == 0 {
		row.CreatedTime = time.Now().Unix()
	}
	if row.Group == "" {
		row.Group = "default"
	}
	if row.OtherSettings == "" {
		row.OtherSettings = "{}"
	}
	return DB.Create(row).Error
}

func UpdateChannelSetting(row *ChannelSetting) error {
	return DB.Save(row).Error
}

func DeleteChannelSettingById(id int) error {
	return DB.Where("id = ?", id).Delete(&ChannelSetting{}).Error
}

func MaskChannelSettingKey(key string) string {
	if key == "" {
		return ""
	}
	return common.MaskSecretValue(key)
}
