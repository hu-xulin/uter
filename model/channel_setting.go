package model

import (
	"database/sql/driver"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"

	"gorm.io/gorm"
)

// ChannelSettingIDBase is the FIRST id reserved for the Channel Settings page.
// Both channel tables feed the same per-channel tables (pricing, sync state,
// upstream invoices, tags) keyed by the bare channel id, so their id ranges
// must never overlap: relay channels stay strictly below this base and
// settings channels start at it. The UI shows a settings id with a "UD" prefix
// (id 2000 -> "UD2000") so the two pages are distinguishable when spoken.
//
// The value used to be 100000000; V6 compacted the settings range to 2000 and
// remapped every shared per-channel row with it. Relay channel creation is
// guarded to refuse an id at or above this base (fail closed), so the shared
// tables can never mix the two pages' configuration.
const ChannelSettingIDBase = 2000

// legacyChannelSettingIDBaseV5 is the base V5 used when it first rebased
// settings rows into an isolated range. It is FROZEN: V5 is already recorded
// in the schema_migrations ledger, so its Up/Down must keep the exact
// semantics the recorded checksum was computed against. V6 migrates rows from
// this legacy range into ChannelSettingIDBase.
const legacyChannelSettingIDBaseV5 = 100000000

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

// AsChannel projects a settings row onto the relay Channel shape so the shared
// pricing, discovery and credential helpers can run against the settings table
// without duplicating their logic. The projection is a copy: writes to the
// returned struct never reach the settings row.
func (s *ChannelSetting) AsChannel() *Channel {
	if s == nil {
		return nil
	}
	return &Channel{
		Id:                 s.Id,
		Type:               s.Type,
		Key:                s.Key,
		OpenAIOrganization: s.OpenAIOrganization,
		TestModel:          s.TestModel,
		Status:             s.Status,
		Name:               s.Name,
		Weight:             s.Weight,
		CreatedTime:        s.CreatedTime,
		TestTime:           s.TestTime,
		ResponseTime:       s.ResponseTime,
		BaseURL:            s.BaseURL,
		Other:              s.Other,
		Balance:            s.Balance,
		BalanceUpdatedTime: s.BalanceUpdatedTime,
		Models:             s.Models,
		Group:              s.Group,
		UsedQuota:          s.UsedQuota,
		ModelMapping:       s.ModelMapping,
		StatusCodeMapping:  s.StatusCodeMapping,
		Priority:           s.Priority,
		AutoBan:            s.AutoBan,
		OtherInfo:          s.OtherInfo,
		Tag:                s.Tag,
		Setting:            s.Setting,
		ParamOverride:      s.ParamOverride,
		HeaderOverride:     s.HeaderOverride,
		Remark:             s.Remark,
		ChannelInfo:        ChannelInfo(s.ChannelInfo),
		OtherSettings:      s.OtherSettings,
		MaskedKey:          s.MaskedKey,
	}
}

// GetChannelSettingAsChannel loads a settings row and exposes it through the
// relay Channel shape. Handlers serving the Channel Settings page call this
// instead of GetChannelById, so a settings channel can never read, test or
// price a relay channel that happens to share its id.
func GetChannelSettingAsChannel(id int, includeKey bool) (*Channel, error) {
	row, err := GetChannelSettingById(id, includeKey)
	if err != nil {
		return nil, err
	}
	return row.AsChannel(), nil
}

// GetAllChannelSettingsAsChannels returns every settings row projected into
// the relay Channel shape, including its key. It exists for background price
// and sync paths that must cover both administration pages; those paths are
// keyed by the bare channel id, so the settings rows participate with their
// isolated (high) ids and never read or write the relay channels table.
func GetAllChannelSettingsAsChannels() ([]*Channel, error) {
	rows := make([]*ChannelSetting, 0)
	if err := DB.Model(&ChannelSetting{}).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]*Channel, 0, len(rows))
	for _, row := range rows {
		if row != nil {
			out = append(out, row.AsChannel())
		}
	}
	return out, nil
}

// IsChannelSettingID reports whether an id belongs to the Channel Settings
// isolated id space. Per-channel pricing/sync rows are keyed by the bare id,
// so callers that serve both administration pages must resolve the channel
// from the matching table instead of assuming the relay channels table.
func IsChannelSettingID(id int) bool {
	return id >= ChannelSettingIDBase
}

// SplitChannelIDsBySpace partitions a mixed id list into relay ids and settings
// ids, preserving order within each half. Batch handlers that accept ids from
// both administration pages use it so each write reaches the table that owns
// the id instead of silently skipping the other half.
func SplitChannelIDsBySpace(ids []int) (relay []int, settings []int) {
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if IsChannelSettingID(id) {
			settings = append(settings, id)
		} else {
			relay = append(relay, id)
		}
	}
	return relay, settings
}

// GetChannelByIDForPricing resolves a channel id from the table that owns it:
// Channel Settings ids (>= ChannelSettingIDBase) come from channel_settings
// projected into the relay Channel shape, everything else from channels. This
// is the single source of truth for price/sync paths that must work for both
// pages without ever crossing the id isolation boundary.
func GetChannelByIDForPricing(id int, includeKey bool) (*Channel, error) {
	if IsChannelSettingID(id) {
		return GetChannelSettingAsChannel(id, includeKey)
	}
	return GetChannelById(id, includeKey)
}

// GetChannelByIDForPricingInTx is the transaction-bound variant used by
// version commits: an identity check and the price rows it guards must observe
// the same database transaction. It resolves the id space exactly like
// GetChannelByIDForPricing, so settings channels are never looked up in the
// relay channels table.
func GetChannelByIDForPricingInTx(tx *gorm.DB, id int, includeKey bool) (*Channel, error) {
	if tx == nil {
		return GetChannelByIDForPricing(id, includeKey)
	}
	if IsChannelSettingID(id) {
		row := ChannelSetting{}
		query := tx.Model(&ChannelSetting{})
		if !includeKey {
			query = query.Omit("key")
		}
		if err := query.First(&row, "id = ?", id).Error; err != nil {
			return nil, err
		}
		return row.AsChannel(), nil
	}
	channel := Channel{}
	query := tx.Model(&Channel{})
	if !includeKey {
		query = query.Omit("key")
	}
	if err := query.First(&channel, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &channel, nil
}

// UpdateChannelColumnsForPricing writes the given columns to the table that
// owns the id. Handlers shared by the relay Channels page and the Channel
// Settings page must use it instead of a bare `DB.Model(&Channel{})` update:
// a settings id (>= ChannelSettingIDBase) never exists in the relay channels
// table, so a write there silently affects zero rows while the handler still
// reports success.
func UpdateChannelColumnsForPricing(id int, updates map[string]any) error {
	if id <= 0 || len(updates) == 0 {
		return nil
	}
	if IsChannelSettingID(id) {
		return UpdateChannelSettingColumns(id, updates)
	}
	return DB.Model(&Channel{}).Where("id = ?", id).Updates(updates).Error
}

// UpdateChannelColumnsForPricingTx is the transaction-bound twin of
// UpdateChannelColumnsForPricing: an identity check and the row it guards must
// observe the same transaction.
func UpdateChannelColumnsForPricingTx(tx *gorm.DB, id int, updates map[string]any) error {
	if id <= 0 || len(updates) == 0 {
		return nil
	}
	if tx == nil {
		return UpdateChannelColumnsForPricing(id, updates)
	}
	if IsChannelSettingID(id) {
		return tx.Model(&ChannelSetting{}).Where("id = ?", id).Updates(updates).Error
	}
	return tx.Model(&Channel{}).Where("id = ?", id).Updates(updates).Error
}

// channelSettingFromChannel is the inverse of AsChannel. It copies every
// persisted column so the shared Uter create flow can insert the same logical
// channel into either table without losing a field.
func channelSettingFromChannel(channel *Channel) *ChannelSetting {
	if channel == nil {
		return nil
	}
	row := NewChannelSetting()
	row.Id = channel.Id
	row.Type = channel.Type
	row.Key = channel.Key
	row.OpenAIOrganization = channel.OpenAIOrganization
	row.TestModel = channel.TestModel
	row.Status = channel.Status
	row.Name = channel.Name
	row.Weight = channel.Weight
	row.CreatedTime = channel.CreatedTime
	row.TestTime = channel.TestTime
	row.ResponseTime = channel.ResponseTime
	row.BaseURL = channel.BaseURL
	row.Other = channel.Other
	row.Balance = channel.Balance
	row.BalanceUpdatedTime = channel.BalanceUpdatedTime
	row.Models = channel.Models
	row.Group = channel.Group
	row.UsedQuota = channel.UsedQuota
	row.ModelMapping = channel.ModelMapping
	row.StatusCodeMapping = channel.StatusCodeMapping
	row.Priority = channel.Priority
	row.AutoBan = channel.AutoBan
	row.OtherInfo = channel.OtherInfo
	row.Tag = channel.Tag
	row.Setting = channel.Setting
	row.ParamOverride = channel.ParamOverride
	row.HeaderOverride = channel.HeaderOverride
	row.Remark = channel.Remark
	row.ChannelInfo = ChannelSettingInfo(channel.ChannelInfo)
	row.OtherSettings = channel.OtherSettings
	if row.Group == "" {
		row.Group = "default"
	}
	if row.OtherSettings == "" {
		row.OtherSettings = "{}"
	}
	return row
}

// InsertChannelsForUter persists freshly created Uter channels in a disabled
// state and resolves their final ids. settingsMode selects the isolated
// channel_settings table; otherwise the relay channels table is used. It is
// the single insert seam of the shared Uter create flow, so a channel created
// from either administration page carries the same defaults and id contract.
func InsertChannelsForUter(channels []Channel, settingsMode bool) error {
	if len(channels) == 0 {
		return nil
	}
	if !settingsMode {
		return BatchInsertChannelsAsDisabled(channels)
	}
	for i := range channels {
		row := channelSettingFromChannel(&channels[i])
		row.Id = 0 // force an isolated id; never inherit a relay id
		row.Status = common.ChannelStatusUnknown
		if err := CreateChannelSetting(row); err != nil {
			return err
		}
		channels[i].Id = row.Id
		channels[i].Status = common.ChannelStatusUnknown
	}
	return nil
}

// ActivateVerifiedUterChannel is the single activation boundary of the shared
// Uter create flow. It commits status=enabled and the pricing-mode settings to
// whichever table owns the channel, chosen by the id space.
func ActivateVerifiedUterChannel(channelID int, settings string) error {
	if IsChannelSettingID(channelID) {
		if err := UpdateChannelSettingColumns(channelID, map[string]any{
			"status": common.ChannelStatusEnabled, "settings": settings,
		}); err != nil {
			return err
		}
		BumpSyncTopic(SyncTopicChannels)
		return nil
	}
	return ActivateVerifiedUterAPIChannel(channelID, settings)
}

// AllChannelsForUterIdempotency lists channels for the create idempotency
// lookup on both pages. settingsMode selects the isolated table.
func AllChannelsForUterIdempotency(settingsMode bool) ([]*Channel, error) {
	if settingsMode {
		return GetAllChannelSettingsAsChannels()
	}
	return GetAllChannels(0, 0, true, true)
}

// AllChannelsForPricingBackground returns relay and settings channels in one
// authoritative list for scheduled pricing tasks. Per-channel pricing rows are
// keyed by bare id, so a settings channel omitted from this list would never
// refresh its official/channel prices even though the UI keeps showing stale
// rows. Callers must still filter by channel type and enabled status.
func AllChannelsForPricingBackground(limit int) ([]*Channel, error) {
	channels, err := GetAllChannels(0, limit, true, true)
	if err != nil {
		return nil, err
	}
	settingsChannels, err := GetAllChannelSettingsAsChannels()
	if err != nil {
		return nil, err
	}
	return append(channels, settingsChannels...), nil
}

// MaskedChannelSettingKeysByIds returns display-only redacted keys for the// given rows in one narrow query. Only the id/key columns are read and the
// plaintext never leaves this function, mirroring the relay channel listing's
// masked-key contract without exposing credentials to the browser.
func MaskedChannelSettingKeysByIds(ids []int) map[int]string {
	result := make(map[int]string, len(ids))
	if len(ids) == 0 {
		return result
	}
	rows := make([]struct {
		Id  int
		Key string
	}, 0, len(ids))
	if err := DB.Model(&ChannelSetting{}).Select("id, key").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return result
	}
	for _, row := range rows {
		result[row.Id] = MaskChannelSettingKey(row.Key)
	}
	return result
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
	if row.Id == 0 {
		// Never let the settings table hand out an id the relay channels table
		// could also own: every per-channel price and sync row is keyed by this
		// bare id.
		id, err := nextChannelSettingID()
		if err != nil {
			return err
		}
		row.Id = id
	}
	return DB.Create(row).Error
}

func UpdateChannelSetting(row *ChannelSetting) error {
	return DB.Save(row).Error
}

// UpdateChannelSettingMultiKey writes the columns ManageMultiKeys mutates back
// to the settings row. It is the settings-page twin of Channel.Update() for
// key rotation and per-key status, and never writes the relay channels table.
func UpdateChannelSettingMultiKey(channel *Channel) error {
	if channel == nil || channel.Id <= 0 {
		return nil
	}
	return DB.Model(&ChannelSetting{}).Where("id = ?", channel.Id).
		Updates(map[string]any{
			"key":          channel.Key,
			"channel_info": channel.ChannelInfo,
		}).Error
}

// UpdateChannelSettingColumns writes only the given columns of a settings row,
// mirroring the relay table's partial-update contract. Handlers serving the
// Channel Settings page use it so a settings write can never reach the relay
// channels table through a shared helper.
func UpdateChannelSettingColumns(id int, updates map[string]any) error {
	if id <= 0 || len(updates) == 0 {
		return nil
	}
	return DB.Model(&ChannelSetting{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteChannelSettingById removes a settings channel and every row that still
// points at its bare id in ONE transaction. Settings channels share the same
// per-channel tables as relay channels (pricing, sync, invoices, quotas, …),
// and the same option keys; deleting only the channel_settings row would leave
// orphans that later pollute a channel created with a recycled id. The cascade
// list is the single authority shared with relay channel deletion.
func DeleteChannelSettingById(id int) error {
	if id <= 0 {
		return nil
	}
	_, err := DeleteChannelSettings([]int{id})
	return err
}

// DeleteChannelSettings deletes a batch of settings channels and their
// dependent rows atomically, returning the number of channel rows removed.
func DeleteChannelSettings(ids []int) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	valid := make([]int, 0, len(ids))
	for _, id := range ids {
		if id > 0 {
			valid = append(valid, id)
		}
	}
	if len(valid) == 0 {
		return 0, nil
	}
	var deleted int64
	err := DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id IN ?", valid).Delete(&ChannelSetting{})
		if result.Error != nil {
			return result.Error
		}
		deleted = result.RowsAffected
		return deleteChannelCascadeRows(tx, valid)
	})
	return deleted, err
}

// MaskChannelSettingKey builds a display-only redacted view of a stored
// channel-settings key, one masked line per credential. It mirrors the relay
// channel's maskedChannelKey contract so multi-key channels show one starred
// row each, and the edit drawer never receives a plaintext key. The plaintext
// is only ever fetched by a separate narrow query dedicated to masking.
func MaskChannelSettingKey(key string) string {
	if key == "" {
		return ""
	}
	lines := strings.Split(strings.Trim(key, "\n"), "\n")
	masked := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		masked = append(masked, common.MaskSecretValue(line))
	}
	return strings.Join(masked, "\n")
}

// DeleteDisabledChannelSetting purges disabled channels owned by the Channel
// Settings page. The cascade rows are keyed by the isolated settings id, so
// the shared cascade helper can be reused without touching a relay channel.
func DeleteDisabledChannelSetting() (int64, error) {
	defer BumpSyncTopic(SyncTopicChannels)
	var ids []int
	if err := DB.Model(&ChannelSetting{}).
		Where("status = ? or status = ?", common.ChannelStatusAutoDisabled, common.ChannelStatusManuallyDisabled).
		Pluck("id", &ids).Error; err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}
	var deletedCount int64
	err := DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id IN (?)", ids).Delete(&ChannelSetting{})
		if result.Error != nil {
			return result.Error
		}
		deletedCount = result.RowsAffected
		return deleteChannelCascadeRows(tx, ids)
	})
	return deletedCount, err
}
