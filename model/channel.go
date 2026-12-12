package model

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/logger"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/relaykit/types"

	"github.com/samber/lo"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Channel struct {
	Id                 int     `json:"id"`
	Type               int     `json:"type" gorm:"default:0"`
	Key                string  `json:"key" gorm:"not null"`
	OpenAIOrganization *string `json:"openai_organization"`
	TestModel          *string `json:"test_model"`
	Status             int     `json:"status" gorm:"default:1"`
	Name               string  `json:"name" gorm:"index"`
	Weight             *uint   `json:"weight" gorm:"default:0"`
	CreatedTime        int64   `json:"created_time" gorm:"bigint"`
	TestTime           int64   `json:"test_time" gorm:"bigint"`
	ResponseTime       int     `json:"response_time"` // in milliseconds
	BaseURL            *string `json:"base_url" gorm:"column:base_url;default:''"`
	Other              string  `json:"other"`
	Balance            float64 `json:"balance"` // in USD
	BalanceUpdatedTime int64   `json:"balance_updated_time" gorm:"bigint"`
	Models             string  `json:"models"`
	Group              string  `json:"group" gorm:"type:varchar(64);default:'default'"`
	UsedQuota          int64   `json:"used_quota" gorm:"bigint;default:0"`
	ModelMapping       *string `json:"model_mapping" gorm:"type:text"`
	//MaxInputTokens     *int    `json:"max_input_tokens" gorm:"default:0"`
	StatusCodeMapping *string `json:"status_code_mapping" gorm:"type:varchar(1024);default:''"`
	Priority          *int64  `json:"priority" gorm:"bigint;default:0"`
	AutoBan           *int    `json:"auto_ban" gorm:"default:1"`
	OtherInfo         string  `json:"other_info"`
	Tag               *string `json:"tag" gorm:"index"`
	Setting           *string `json:"setting" gorm:"type:text"` // 渠道额外设置
	ParamOverride     *string `json:"param_override" gorm:"type:text"`
	HeaderOverride    *string `json:"header_override" gorm:"type:text"`
	Remark            *string `json:"remark" gorm:"type:varchar(255)" validate:"max=255"`
	// add after v0.8.5
	ChannelInfo ChannelInfo `json:"channel_info" gorm:"type:json"`

	OtherSettings string `json:"settings" gorm:"column:settings"` // 其他设置，存储azure版本等不需要检索的信息，详见dto.ChannelOtherSettings

	// cache info
	Keys []string `json:"-" gorm:"-"`
	// BalanceDetail is the last balance query in channel responses; see
	// GetBalanceDetail.
	BalanceDetail *ChannelBalanceDetail `json:"balance_detail,omitempty" gorm:"-"`

	// MaskedKey is a display-only, redacted form of Key for the edit drawer.
	// It mirrors the API-key listing contract: the masked value is safe to send
	// to the browser so the UI can show a starred placeholder without a
	// verification step. The plaintext Key stays Omit-ted on read paths. One
	// line per stored credential, so multi-key channels show one masked row
	// each. Never accept this field from a write request.
	MaskedKey string `json:"masked_key,omitempty" gorm:"-"`
}

const ChannelStatusReasonAllKeysDisabled = "All keys are disabled"

type ChannelInfo struct {
	IsMultiKey             bool                  `json:"is_multi_key"`                        // 是否多Key模式
	MultiKeySize           int                   `json:"multi_key_size"`                      // 多Key模式下的Key数量
	MultiKeyStatusList     map[int]int           `json:"multi_key_status_list"`               // key状态列表，key index -> status
	MultiKeyDisabledReason map[int]string        `json:"multi_key_disabled_reason,omitempty"` // key禁用原因列表，key index -> reason
	MultiKeyDisabledTime   map[int]int64         `json:"multi_key_disabled_time,omitempty"`   // key禁用时间列表，key index -> time
	MultiKeyPollingIndex   int                   `json:"multi_key_polling_index"`             // 多Key模式下轮询的key索引
	MultiKeyMode           constant.MultiKeyMode `json:"multi_key_mode"`
}

type ChannelSortOptions struct {
	SortBy    string
	SortOrder string
	IDSort    bool
}

var channelSortColumns = map[string]string{
	"id":            "id",
	"name":          "name",
	"priority":      "priority",
	"balance":       "balance",
	"response_time": "response_time",
	"test_time":     "test_time",
}

func NewChannelSortOptions(sortBy string, sortOrder string, idSort bool) ChannelSortOptions {
	normalizedSortBy := strings.ToLower(strings.TrimSpace(sortBy))
	normalizedSortOrder := strings.ToLower(strings.TrimSpace(sortOrder))
	if _, ok := channelSortColumns[normalizedSortBy]; !ok {
		normalizedSortBy = ""
		normalizedSortOrder = ""
	} else if normalizedSortOrder != "asc" {
		normalizedSortOrder = "desc"
	}

	return ChannelSortOptions{
		SortBy:    normalizedSortBy,
		SortOrder: normalizedSortOrder,
		IDSort:    idSort,
	}
}

func (options ChannelSortOptions) Apply(query *gorm.DB) *gorm.DB {
	if columnName, ok := channelSortColumns[options.SortBy]; ok {
		column := clause.Column{Name: columnName}
		if columnName == "priority" {
			// Routing treats a missing priority as zero on every database.
			column = clause.Column{Name: "COALESCE(priority, 0)", Raw: true}
		}
		return query.Order(clause.OrderByColumn{
			Column: column,
			Desc:   options.SortOrder != "asc",
		}).Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true})
	}
	if options.IDSort {
		return query.Order(clause.OrderByColumn{
			Column: clause.Column{Name: "id"},
			Desc:   true,
		})
	}
	return query.Order(clause.OrderByColumn{
		Column: clause.Column{Name: "COALESCE(priority, 0)", Raw: true},
		Desc:   true,
	}).Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true})
}

func resolveChannelSortOptions(idSort bool, sortOptions []ChannelSortOptions) ChannelSortOptions {
	if len(sortOptions) == 0 {
		return NewChannelSortOptions("", "", idSort)
	}
	options := sortOptions[0]
	options.IDSort = options.IDSort || idSort
	return options
}

func NormalizeChannelGroupFilter(group string) string {
	group = strings.TrimSpace(group)
	if group == "" || strings.EqualFold(group, "all") || strings.EqualFold(group, "null") {
		return ""
	}
	return group
}

func channelGroupFilterCondition() string {
	if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
		return `CONCAT(',', ` + commonGroupCol + `, ',') LIKE ? ESCAPE '!'`
	}
	return `(',' || ` + commonGroupCol + ` || ',') LIKE ? ESCAPE '!'`
}

func channelGroupFilterPattern(group string) string {
	group = strings.NewReplacer(
		"!", "!!",
		"%", "!%",
		"_", "!_",
	).Replace(group)
	return "%," + group + ",%"
}

func ApplyChannelGroupFilter(query *gorm.DB, group string) *gorm.DB {
	group = NormalizeChannelGroupFilter(group)
	if group == "" {
		return query
	}
	return query.Where(channelGroupFilterCondition(), channelGroupFilterPattern(group))
}

// Value implements driver.Valuer interface
// 必须返回 string 而非 []byte:PG simple protocol 下 []byte 参数按 bytea
// 编码,写 json 列会触发 SQLSTATE 22P02。
func (c ChannelInfo) Value() (driver.Value, error) {
	b, err := common.Marshal(&c)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan implements sql.Scanner interface
func (c *ChannelInfo) Scan(value any) error {
	return common.Unmarshal(jsonScanBytes(value), c)
}

func (channel *Channel) GetKeys() []string {
	if channel.Key == "" {
		return []string{}
	}
	if len(channel.Keys) > 0 {
		return channel.Keys
	}
	trimmed := strings.TrimSpace(channel.Key)
	// If the key starts with '[', try to parse it as a JSON array (e.g., for Vertex AI scenarios)
	if strings.HasPrefix(trimmed, "[") {
		var arr []json.RawMessage
		if err := common.Unmarshal([]byte(trimmed), &arr); err == nil {
			res := make([]string, len(arr))
			for i, v := range arr {
				res[i] = string(v)
			}
			return res
		}
	}
	// Otherwise, fall back to splitting by newline
	keys := strings.Split(strings.Trim(channel.Key, "\n"), "\n")
	return keys
}

func (channel *Channel) GetNextEnabledKey() (string, int, *types.NewAPIError) {
	// If not in multi-key mode, return the original key string directly.
	if !channel.ChannelInfo.IsMultiKey {
		return channel.Key, 0, nil
	}

	// Obtain all keys (split by \n)
	keys := channel.GetKeys()
	if len(keys) == 0 {
		// No keys available, return error, should disable the channel
		return "", 0, types.NewError(errors.New("no keys available"), types.ErrorCodeChannelNoAvailableKey)
	}

	lock := GetChannelPollingLock(channel.Id)
	lock.Lock()
	defer lock.Unlock()

	statusList := channel.ChannelInfo.MultiKeyStatusList
	// helper to get key status, default to enabled when missing
	getStatus := func(idx int) int {
		if statusList == nil {
			return common.ChannelStatusEnabled
		}
		if status, ok := statusList[idx]; ok {
			return status
		}
		return common.ChannelStatusEnabled
	}

	// Collect indexes of enabled keys
	enabledIdx := make([]int, 0, len(keys))
	for i := range keys {
		if getStatus(i) == common.ChannelStatusEnabled {
			enabledIdx = append(enabledIdx, i)
		}
	}
	// If no specific status list or none enabled, return an explicit error so caller can
	// properly handle a channel with no available keys (e.g. mark channel disabled).
	// Returning the first key here caused requests to keep using an already-disabled key.
	if len(enabledIdx) == 0 {
		return "", 0, types.NewError(errors.New("no enabled keys"), types.ErrorCodeChannelNoAvailableKey)
	}

	switch channel.ChannelInfo.MultiKeyMode {
	case constant.MultiKeyModeRandom:
		// Randomly pick one enabled key
		selectedIdx := enabledIdx[rand.Intn(len(enabledIdx))]
		return keys[selectedIdx], selectedIdx, nil
	case constant.MultiKeyModePolling:
		// Use channel-specific lock to ensure thread-safe polling

		channelInfo, err := CacheGetChannelInfo(channel.Id)
		if err != nil {
			return "", 0, types.NewError(err, types.ErrorCodeGetChannelFailed, types.ErrOptionWithSkipRetry())
		}
		defer func() {
			if common.DebugEnabled {
				logger.LogDebug(nil, "channel %d polling index: %d", channel.Id, channel.ChannelInfo.MultiKeyPollingIndex)
			}
			if !common.MemoryCacheEnabled {
				_ = channel.SaveChannelInfo()
			} else {
				// CacheUpdateChannel(channel)
			}
		}()
		// Start from the saved polling index and look for the next enabled key
		start := channelInfo.MultiKeyPollingIndex
		if start < 0 || start >= len(keys) {
			start = 0
		}
		for i := range keys {
			idx := (start + i) % len(keys)
			if getStatus(idx) == common.ChannelStatusEnabled {
				// update polling index for next call (point to the next position)
				channel.ChannelInfo.MultiKeyPollingIndex = (idx + 1) % len(keys)
				return keys[idx], idx, nil
			}
		}
		// Fallback – should not happen, but return first enabled key
		return keys[enabledIdx[0]], enabledIdx[0], nil
	default:
		// Unknown mode, default to first enabled key (or original key string)
		return keys[enabledIdx[0]], enabledIdx[0], nil
	}
}

func (channel *Channel) SaveChannelInfo() error {
	if channel == nil || channel.Id <= 0 {
		return nil
	}
	// Multi-key polling advances channel_info. A settings channel is projected
	// into the Channel shape, so Model(channel) would target the relay table and
	// silently update zero rows, leaving the polling cursor frozen.
	if IsChannelSettingID(channel.Id) {
		return UpdateChannelSettingColumns(channel.Id, map[string]any{"channel_info": channel.ChannelInfo})
	}
	return DB.Model(channel).Update("channel_info", channel.ChannelInfo).Error
}

func (channel *Channel) GetModels() []string {
	if channel.Models == "" {
		return []string{}
	}
	return strings.Split(strings.Trim(channel.Models, ","), ",")
}

func (channel *Channel) GetGroups() []string {
	if channel.Group == "" {
		return []string{}
	}
	groups := strings.Split(strings.Trim(channel.Group, ","), ",")
	for i, group := range groups {
		groups[i] = strings.TrimSpace(group)
	}
	return groups
}

func (channel *Channel) GetOtherInfo() map[string]any {
	otherInfo := make(map[string]any)
	if channel.OtherInfo != "" {
		err := common.Unmarshal([]byte(channel.OtherInfo), &otherInfo)
		if err != nil {
			common.SysLog(common.LogText("failed to unmarshal other info: channel_id=%d, tag=%s, name=%s, error=%v", channel.Id, channel.GetTag(), channel.Name, err))
		}
	}
	return otherInfo
}

func (channel *Channel) SetOtherInfo(otherInfo map[string]any) {
	otherInfoBytes, err := json.Marshal(otherInfo)
	if err != nil {
		common.SysLog(common.LogText("failed to marshal other info: channel_id=%d, tag=%s, name=%s, error=%v", channel.Id, channel.GetTag(), channel.Name, err))
		return
	}
	channel.OtherInfo = string(otherInfoBytes)
}

func (channel *Channel) GetTag() string {
	if channel.Tag == nil {
		return ""
	}
	return *channel.Tag
}

func (channel *Channel) SetTag(tag string) {
	channel.Tag = &tag
}

func (channel *Channel) GetAutoBan() bool {
	if channel.AutoBan == nil {
		return false
	}
	return *channel.AutoBan == 1
}

func (channel *Channel) Save() error {
	return DB.Save(channel).Error
}

// saveStatusState persists only the fields owned by the channel status flow.
// Keeping this allowlist here prevents a stale channel snapshot from
// overwriting credentials, accounting counters, or channel configuration.
func (channel *Channel) saveStatusState() error {
	if channel.Id == 0 {
		return errors.New("channel ID is 0")
	}
	updates := map[string]any{
		"status":     channel.Status,
		"other_info": channel.OtherInfo,
	}
	if channel.ChannelInfo.IsMultiKey {
		updates["channel_info"] = channel.ChannelInfo
	}
	return DB.Model(&Channel{}).Where("id = ?", channel.Id).Updates(updates).Error
}

func GetAllChannels(startIdx int, num int, selectAll bool, idSort bool, sortOptions ...ChannelSortOptions) ([]*Channel, error) {
	var channels []*Channel
	var err error
	order := resolveChannelSortOptions(idSort, sortOptions)
	if selectAll {
		err = order.Apply(DB).Find(&channels).Error
	} else {
		err = order.Apply(DB).Limit(num).Offset(startIdx).Omit("key").Find(&channels).Error
	}
	return channels, err
}

func GetChannelsByTag(tag string, idSort bool, selectAll bool, sortOptions ...ChannelSortOptions) ([]*Channel, error) {
	var channels []*Channel
	order := resolveChannelSortOptions(idSort, sortOptions)
	query := order.Apply(DB.Where("tag = ?", tag))
	if !selectAll {
		query = query.Omit("key")
	}
	err := query.Find(&channels).Error
	return channels, err
}

func SearchChannels(keyword string, group string, model string, idSort bool, sortOptions ...ChannelSortOptions) ([]*Channel, error) {
	var channels []*Channel
	modelsCol := "`models`"

	// 如果是 PostgreSQL，使用双引号
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		modelsCol = `"models"`
	}

	baseURLCol := "`base_url`"
	// 如果是 PostgreSQL，使用双引号
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		baseURLCol = `"base_url"`
	}

	order := resolveChannelSortOptions(idSort, sortOptions)

	// 构造基础查询
	baseQuery := DB.Model(&Channel{}).Omit("key")

	// 构造WHERE子句
	whereClause := "(id = ? OR name LIKE ? OR " + commonKeyCol + " = ? OR " + baseURLCol + " LIKE ?) AND " + modelsCol + " LIKE ?"
	args := []any{common.String2Int(keyword), "%" + keyword + "%", keyword, "%" + keyword + "%", "%" + model + "%"}
	baseQuery = ApplyChannelGroupFilter(baseQuery.Where(whereClause, args...), group)

	// 执行查询
	err := order.Apply(baseQuery).Find(&channels).Error
	if err != nil {
		return nil, err
	}
	return channels, nil
}

// GetChannelById loads a channel directly from the database, bypassing the
// in-memory channel cache.
//
// WARNING: do NOT call this on request hot paths (middleware, distribution,
// relay submit/retry, polling). Every call is a synchronous DB query and will
// not see cache-only state. Use CacheGetChannel instead: it serves from the
// in-memory cache and falls back to this function automatically when
// MemoryCacheEnabled is false. Direct use is appropriate only where fresh DB
// state is required, e.g. admin CRUD, channel testing, or cache (re)building.
func GetChannelById(id int, selectAll bool) (*Channel, error) {
	channel := &Channel{Id: id}
	var err error = nil
	if selectAll {
		err = DB.First(channel, "id = ?", id).Error
	} else {
		err = DB.Omit("key").First(channel, "id = ?", id).Error
	}
	if err != nil {
		return nil, err
	}
	return channel, nil
}

// InsertDraftChannel creates a disabled channel draft with its abilities in a
// single transaction. The previous three-step sequence (insert, force
// status=0, disable abilities) could leave an unmanageable channel row when a
// later step failed; here any failure rolls the whole draft back.
func InsertDraftChannel(channel *Channel) error {
	if channel == nil {
		return errors.New("draft channel is required")
	}
	err := DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(channel).Error; err != nil {
			return err
		}
		if channel.Id <= 0 {
			return errors.New("draft channel id was not assigned")
		}
		if err := tx.Model(&Channel{}).Where("id = ?", channel.Id).
			Update("status", 0).Error; err != nil {
			return err
		}
		if err := channel.AddAbilities(tx); err != nil {
			return err
		}
		// GORM applies channels.status=1 on insert; abilities created from that
		// value must be explicitly disabled inside the same transaction.
		return tx.Model(&Ability{}).Where("channel_id = ?", channel.Id).
			Update("enabled", false).Error
	})
	if err != nil {
		return err
	}
	BumpSyncTopic(SyncTopicChannels)
	return nil
}

// BatchInsertChannelsAsDisabled creates channels that are never observable as
// enabled, even for one transaction. GORM applies the schema default status=1
// on INSERT, so the status is rewritten inside the same transaction before
// abilities are created; the channel cache only sees the committed disabled
// row. This is mandatory for Uter-API price-gated creation paths.
// guardRelayChannelID keeps the relay channels id sequence strictly below the
// Channel Settings id range. Only an AUTO-INCREMENTED id is checked: callers
// that explicitly assign an id (imports, tests) own that choice and are left
// alone. An auto id that reaches ChannelSettingIDBase would let a relay channel
// collide with a settings channel in the shared per-channel tables, so it
// fails closed instead of silently mixing the two pages' configuration.
func guardRelayChannelID(id int, autoAssigned bool) error {
	if autoAssigned && IsChannelSettingID(id) {
		return fmt.Errorf("relay channel id %d reached the Channel Settings range (>= %d); refusing to create a channel that would share per-channel prices with the settings page", id, ChannelSettingIDBase)
	}
	return nil
}

func BatchInsertChannelsAsDisabled(channels []Channel) error {
	defer BumpSyncTopic(SyncTopicChannels)
	if len(channels) == 0 {
		return nil
	}
	tx := DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	for chunk := range slices.Chunk(channels, 50) {
		autoAssigned := make([]bool, len(chunk))
		for i := range chunk {
			autoAssigned[i] = chunk[i].Id == 0
		}
		if err := tx.Create(&chunk).Error; err != nil {
			tx.Rollback()
			return err
		}
		for i := range chunk {
			if chunk[i].Id <= 0 {
				tx.Rollback()
				return fmt.Errorf("inserted channel has no id")
			}
			if err := guardRelayChannelID(chunk[i].Id, autoAssigned[i]); err != nil {
				tx.Rollback()
				return err
			}
			if err := tx.Model(&Channel{}).Where("id = ?", chunk[i].Id).
				Update("status", common.ChannelStatusUnknown).Error; err != nil {
				tx.Rollback()
				return err
			}
			chunk[i].Status = common.ChannelStatusUnknown
			if err := chunk[i].AddAbilities(tx); err != nil {
				tx.Rollback()
				return err
			}
		}
	}
	return tx.Commit().Error
}

// ActivateVerifiedUterAPIChannel is the single atomic activation boundary for
// a Uter-API channel whose prices have already been verified. Status, pricing
// mode and abilities are committed together; a partial activation never reaches
// the cache or the request router.
func ActivateVerifiedUterAPIChannel(channelID int, settings string) error {
	return activateVerifiedChannel(channelID, settings, nil)
}

// ChannelActivationGuard binds an activation attempt to the exact
// configuration and price snapshot that was verified. All three fields are
// checked again inside the activation transaction, so a delayed task cannot
// activate a channel whose key, workspace, region, endpoint, models or prices
// changed after verification started.
type ChannelActivationGuard struct {
	Generation  int64
	Fingerprint string
	SnapshotID  string
}

type channelVerificationEnvelope struct {
	BailianVerification *dto.ChannelVerificationState `json:"bailian_verification,omitempty"`
}

func channelVerificationState(raw string) dto.ChannelVerificationState {
	var envelope channelVerificationEnvelope
	if strings.TrimSpace(raw) == "" || common.UnmarshalJsonStr(raw, &envelope) != nil || envelope.BailianVerification == nil {
		return dto.ChannelVerificationState{}
	}
	return *envelope.BailianVerification
}

// ChannelVerificationStateOf reads the durable verification guard of a
// channel. It is a pure parse: unlike GetOtherSettings it never writes back
// to the database, so it is safe to call from a read-only verification path.
func ChannelVerificationStateOf(channel *Channel) dto.ChannelVerificationState {
	if channel == nil {
		return dto.ChannelVerificationState{}
	}
	return channelVerificationState(channel.OtherSettings)
}

// ChannelConfigFingerprint hashes the channel identity that determines an
// upstream catalog and its price identity, including provider settings and
// authorization state. Secrets are hashed, never stored in the fingerprint.
func channelConfigString(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func ChannelConfigFingerprint(channel *Channel) string {
	if channel == nil {
		return ""
	}
	payload, err := common.Marshal(struct {
		Type           int    `json:"type"`
		Key            string `json:"key"`
		Base           string `json:"base"`
		Models         string `json:"models"`
		ModelMapping   string `json:"model_mapping"`
		Group          string `json:"group"`
		Setting        string `json:"setting"`
		ParamOverride  string `json:"param_override"`
		HeaderOverride string `json:"header_override"`
		MultiKey       struct {
			Enabled bool        `json:"enabled"`
			Size    int         `json:"size"`
			Status  map[int]int `json:"status"`
		} `json:"multi_key"`
	}{
		Type:           channel.Type,
		Key:            strings.TrimSpace(channel.Key),
		Base:           strings.TrimSpace(channel.GetBaseURL()),
		Models:         strings.TrimSpace(channel.Models),
		ModelMapping:   strings.TrimSpace(channel.GetModelMapping()),
		Group:          strings.TrimSpace(channel.Group),
		Setting:        channelConfigString(channel.Setting),
		ParamOverride:  channelConfigString(channel.ParamOverride),
		HeaderOverride: channelConfigString(channel.HeaderOverride),
		// Only authorization-relevant multi-key state belongs in this
		// fingerprint. PollingIndex and last-disabled timestamps can change
		// during ordinary traffic and must not invalidate an in-flight fetch.
		MultiKey: struct {
			Enabled bool        `json:"enabled"`
			Size    int         `json:"size"`
			Status  map[int]int `json:"status"`
		}{
			Enabled: channel.ChannelInfo.IsMultiKey,
			Size:    channel.ChannelInfo.MultiKeySize,
			Status:  channel.ChannelInfo.MultiKeyStatusList,
		},
	})
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

// ChannelBailianPriceSnapshotID hashes the exact channel-scoped prices that
// were verified for activation. A model without a configured internal price
// makes the snapshot invalid, so "no price" can never be mistaken for a
// verified zero-cost row.
func ChannelBailianPriceSnapshotID(channelID int, models []string) (string, error) {
	return channelBailianPriceSnapshotID(DB, channelID, models)
}

func channelBailianPriceSnapshotID(tx *gorm.DB, channelID int, models []string) (string, error) {
	if tx == nil || channelID <= 0 {
		return "", fmt.Errorf("channel id is required")
	}
	type priceRow struct {
		ModelName       string `gorm:"column:model_name"`
		PricingStatus   string `gorm:"column:pricing_status"`
		InternalPricing string `gorm:"column:internal_pricing"`
		UpdatedAt       int64  `gorm:"column:updated_at"`
	}
	var rows []priceRow
	if err := tx.Model(&ChannelModelPricing{}).
		Where("channel_id = ?", channelID).
		Select("model_name, pricing_status, internal_pricing, updated_at").
		Scan(&rows).Error; err != nil {
		return "", err
	}
	byModel := make(map[string]priceRow, len(rows))
	for _, row := range rows {
		byModel[row.ModelName] = row
	}
	parts := make([]string, 0, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == "" {
			continue
		}
		row, ok := byModel[model]
		if !ok || row.PricingStatus != ChannelPricingStatusConfigured || strings.TrimSpace(row.InternalPricing) == "" {
			return "", fmt.Errorf("model %s has no verified channel-scoped price", model)
		}
		parts = append(parts, fmt.Sprintf("%s|%s|%s|%d", model, row.PricingStatus, row.InternalPricing, row.UpdatedAt))
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("no models available for price verification")
	}
	slices.Sort(parts)
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(sum[:]), nil
}

// ActivateVerifiedBailianChannel is the single atomic activation boundary for
// a Bailian channel. The caller must have verified the endpoint, every enabled
// key, the regional catalogue, official and channel prices, the derived Uter
// sale price and per-model billing capability first. Status, pricing mode and
// abilities are committed in one transaction, so a partially activated channel
// can never be observed by the request router. The guard must match the
// persisted generation, configuration fingerprint and price snapshot; a stale
// task is rejected even if it carries an ACTIVE settings payload.
func ActivateVerifiedBailianChannel(channelID int, settings string, guard ChannelActivationGuard) error {
	return ActivateVerifiedBailianChannelWithStatus(channelID, settings, guard, common.ChannelStatusEnabled)
}

// ActivateVerifiedBailianChannelWithStatus activates verified pricing while
// preserving the operator's pre-edit channel status. A successful price
// re-verification must not silently re-enable a channel that was disabled
// before its key/workspace was changed.
func ActivateVerifiedBailianChannelWithStatus(
	channelID int,
	settings string,
	guard ChannelActivationGuard,
	targetStatus int,
) error {
	if targetStatus != common.ChannelStatusUnknown && targetStatus != common.ChannelStatusEnabled {
		return fmt.Errorf("bailian activation target status is invalid")
	}
	if !strings.Contains(strings.ToUpper(settings), dto.ChannelPricingModeScopedActive) {
		return fmt.Errorf("bailian activation requires active channel-scoped pricing mode")
	}
	if guard.Generation <= 0 || strings.TrimSpace(guard.Fingerprint) == "" || strings.TrimSpace(guard.SnapshotID) == "" {
		return fmt.Errorf("bailian activation requires a verification guard")
	}
	payload := channelVerificationState(settings)
	if payload.Generation != guard.Generation || payload.Fingerprint != guard.Fingerprint ||
		payload.SnapshotID != guard.SnapshotID || payload.Status != dto.ChannelVerificationActive {
		return fmt.Errorf("bailian activation settings do not match the verification guard")
	}
	return activateVerifiedChannelWithStatus(channelID, settings, &guard, targetStatus)
}

// activationSettingsKeys are the settings the verification pipeline owns: the
// pricing contract and the verification envelope it just produced. An activation
// payload is built from a channel snapshot taken before the operator's last
// save, so only these keys are applied onto the stored JSON. Replacing the whole
// column would roll back a concurrent publish (its draft marker and pricing
// mode) and would drop settings nobody here owns, such as the saved batch-pricing
// rule.
var activationSettingsKeys = []string{"pricing_mode", "bailian_verification"}

func mergeActivationSettings(stored string, incoming string) string {
	var base map[string]any
	if err := common.Unmarshal([]byte(stored), &base); err != nil || base == nil {
		return incoming
	}
	var patch map[string]any
	if err := common.Unmarshal([]byte(incoming), &patch); err != nil {
		return incoming
	}
	for _, key := range activationSettingsKeys {
		if value, ok := patch[key]; ok {
			base[key] = value
		}
	}
	merged, err := common.Marshal(base)
	if err != nil {
		return incoming
	}
	return string(merged)
}

func activateVerifiedChannel(channelID int, settings string, guard *ChannelActivationGuard) error {
	return activateVerifiedChannelWithStatus(channelID, settings, guard, common.ChannelStatusEnabled)
}

func activateVerifiedChannelWithStatus(channelID int, settings string, guard *ChannelActivationGuard, targetStatus int) error {
	if targetStatus != common.ChannelStatusUnknown && targetStatus != common.ChannelStatusEnabled {
		return fmt.Errorf("verified channel activation target status is invalid")
	}
	if channelID <= 0 {
		return fmt.Errorf("channel id is required")
	}
	defer BumpSyncTopic(SyncTopicChannels)
	tx := DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// A settings channel lives in channel_settings. Reading and writing the
	// relay table here would find no row, so the promotion loop that repairs a
	// pending Uter-API channel would report success while changing nothing.
	settingsOwned := IsChannelSettingID(channelID)
	var channel Channel
	query := tx.Where("id = ?", channelID)
	if common.UsingMainDatabase(common.DatabaseTypeMySQL) || common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if settingsOwned {
		var row ChannelSetting
		if err := query.First(&row).Error; err != nil {
			tx.Rollback()
			return err
		}
		channel = *row.AsChannel()
	} else if err := query.First(&channel).Error; err != nil {
		tx.Rollback()
		return err
	}
	if guard != nil {
		if !constant.IsBailianCustomWizardChannelType(channel.Type) {
			tx.Rollback()
			return fmt.Errorf("bailian activation rejected: channel type is not Bailian")
		}
		if channel.Status != common.ChannelStatusUnknown {
			tx.Rollback()
			return fmt.Errorf("bailian activation rejected: channel is no longer pending verification")
		}
		state := channelVerificationState(channel.OtherSettings)
		if state.Generation != guard.Generation || state.Fingerprint != guard.Fingerprint ||
			strings.TrimSpace(state.Fingerprint) == "" {
			tx.Rollback()
			return fmt.Errorf("bailian activation rejected: verification generation or fingerprint changed")
		}
		if state.Status != dto.ChannelVerificationPending && state.Status != dto.ChannelVerificationVerified {
			tx.Rollback()
			return fmt.Errorf("bailian activation rejected: verification snapshot is not valid")
		}
		snapshotID, err := channelBailianPriceSnapshotID(tx, channelID, channel.GetModels())
		if err != nil || snapshotID != guard.SnapshotID {
			tx.Rollback()
			return fmt.Errorf("bailian activation rejected: verified price snapshot changed")
		}
	}
	updates := map[string]any{"status": targetStatus}
	if strings.TrimSpace(settings) != "" {
		// The row was just read under a write lock, so it is authoritative for
		// everything except the two keys this activation owns. Writing the caller's
		// whole payload would roll back a concurrent publish or a rule saved while
		// verification was in flight.
		settings = mergeActivationSettings(channel.OtherSettings, settings)
		updates["settings"] = settings
	}
	writeQuery := tx.Model(&Channel{}).Where("id = ?", channelID)
	if settingsOwned {
		writeQuery = tx.Model(&ChannelSetting{}).Where("id = ?", channelID)
	}
	if err := writeQuery.Updates(updates).Error; err != nil {
		tx.Rollback()
		return err
	}
	abilitiesEnabled := targetStatus == common.ChannelStatusEnabled
	if err := tx.Model(&Ability{}).Where("channel_id = ?", channelID).
		Update("enabled", abilitiesEnabled).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	channel.Status = targetStatus
	if strings.TrimSpace(settings) != "" {
		channel.OtherSettings = settings
	}
	if common.MemoryCacheEnabled {
		CacheUpdateChannel(&channel)
	}
	return nil
}

func BatchInsertChannels(channels []Channel) error {
	// A write to the channels bumps its sync topic, so every node reloads
	// the channel cache within seconds.
	defer BumpSyncTopic(SyncTopicChannels)
	if len(channels) == 0 {
		return nil
	}
	tx := DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// Keep each chunk backed by channels so generated IDs reach the caller.
	for chunk := range slices.Chunk(channels, 50) {
		if err := tx.Create(&chunk).Error; err != nil {
			tx.Rollback()
			return err
		}
		for _, channel_ := range chunk {
			if err := channel_.AddAbilities(tx); err != nil {
				tx.Rollback()
				return err
			}
		}
	}
	return tx.Commit().Error
}

func BatchDeleteChannels(ids []int) (int64, error) {
	// A write to the channels bumps its sync topic, so every node reloads
	// the channel cache within seconds.
	defer BumpSyncTopic(SyncTopicChannels)
	if len(ids) == 0 {
		return 0, nil
	}
	// 使用事务 分批删除channel表和abilities表
	tx := DB.Begin()
	if tx.Error != nil {
		return 0, tx.Error
	}
	var deletedCount int64
	for _, chunk := range lo.Chunk(ids, 200) {
		result := tx.Where("id in (?)", chunk).Delete(&Channel{})
		if result.Error != nil {
			tx.Rollback()
			return 0, result.Error
		}
		deletedCount += result.RowsAffected
		if err := deleteChannelCascadeRows(tx, chunk); err != nil {
			tx.Rollback()
			return 0, err
		}
	}
	if err := tx.Commit().Error; err != nil {
		return 0, err
	}
	return deletedCount, nil
}

func (channel *Channel) GetPriority() int64 {
	if channel.Priority == nil {
		return 0
	}
	return *channel.Priority
}

func (channel *Channel) GetWeight() int {
	if channel.Weight == nil {
		return 0
	}
	return int(*channel.Weight)
}

func (channel *Channel) GetBaseURL() string {
	if channel.BaseURL == nil {
		return ""
	}
	url := *channel.BaseURL
	if url == "" {
		url = constant.GetChannelBaseURL(channel.Type)
	}
	return url
}

func (channel *Channel) GetModelMapping() string {
	if channel.ModelMapping == nil {
		return ""
	}
	return *channel.ModelMapping
}

func (channel *Channel) GetStatusCodeMapping() string {
	if channel.StatusCodeMapping == nil {
		return ""
	}
	return *channel.StatusCodeMapping
}

func (channel *Channel) Insert() error {
	defer BumpSyncTopic(SyncTopicChannels)
	autoAssigned := channel.Id == 0
	var err error
	err = DB.Create(channel).Error
	if err != nil {
		return err
	}
	if err := guardRelayChannelID(channel.Id, autoAssigned); err != nil {
		// The row was already written by Create; remove it so a rejected id
		// never leaves a relay channel stranded in the settings range.
		DB.Where("id = ?", channel.Id).Delete(&Channel{})
		channel.Id = 0
		return err
	}
	err = channel.AddAbilities(nil)
	return err
}

func (channel *Channel) Update() error {
	defer BumpSyncTopic(SyncTopicChannels)
	// If this is a multi-key channel, recalculate MultiKeySize based on the current key list to avoid inconsistency after editing keys
	if channel.ChannelInfo.IsMultiKey {
		var keyStr string
		if channel.Key != "" {
			keyStr = channel.Key
		} else {
			// If key is not provided, read the existing key from the database
			if existing, err := GetChannelByIDForPricing(channel.Id, true); err == nil && existing != nil {
				keyStr = existing.Key
			}
		}
		channel.normalizeMultiKeyInfo(keyStr)
	}
	// A settings channel is projected into the Channel shape, so a bare
	// Model(channel) write would target the relay table and update zero rows.
	// Persist it back to channel_settings and skip the materialised abilities
	// rebuild, which does not apply to synthesised abilities.
	if IsChannelSettingID(channel.Id) {
		if err := UpdateChannelSetting(channelSettingFromChannel(channel)); err != nil {
			return err
		}
		if got, err := GetChannelSettingAsChannel(channel.Id, true); err == nil && got != nil {
			*channel = *got
		}
		return nil
	}
	var err error
	err = DB.Model(channel).Updates(channel).Error
	if err != nil {
		return err
	}
	DB.Model(channel).First(channel, "id = ?", channel.Id)
	err = channel.UpdateAbilities(nil)
	return err
}

// normalizeMultiKeyInfo recomputes MultiKeySize from the key list and drops
// per-key status entries beyond the new size. Both persistence paths share it
// so a settings channel and a relay channel derive the same channel_info.
func (channel *Channel) normalizeMultiKeyInfo(keyStr string) {
	// Parse the key list (supports newline separation or JSON array)
	keys := []string{}
	if keyStr != "" {
		trimmed := strings.TrimSpace(keyStr)
		if strings.HasPrefix(trimmed, "[") {
			var arr []json.RawMessage
			if err := common.Unmarshal([]byte(trimmed), &arr); err == nil {
				keys = make([]string, len(arr))
				for i, v := range arr {
					keys[i] = string(v)
				}
			}
		}
		if len(keys) == 0 { // fallback to newline split
			keys = strings.Split(strings.Trim(keyStr, "\n"), "\n")
		}
	}
	channel.ChannelInfo.MultiKeySize = len(keys)
	// Clean up status data that exceeds the new key count to prevent index out of range
	if channel.ChannelInfo.MultiKeyStatusList != nil {
		for idx := range channel.ChannelInfo.MultiKeyStatusList {
			if idx >= channel.ChannelInfo.MultiKeySize {
				delete(channel.ChannelInfo.MultiKeyStatusList, idx)
			}
		}
	}
}

func (channel *Channel) UpdateResponseTime(responseTime int64) {
	err := DB.Model(channel).Select("response_time", "test_time").Updates(Channel{
		TestTime:     common.GetTimestamp(),
		ResponseTime: int(responseTime),
	}).Error
	if err != nil {
		common.SysLog(common.LogText("failed to update response time: channel_id=%d, error=%v", channel.Id, err))
	}
}

func (channel *Channel) UpdateBalance(balance float64) {
	err := DB.Model(channel).Select("balance_updated_time", "balance").Updates(Channel{
		BalanceUpdatedTime: common.GetTimestamp(),
		Balance:            balance,
	}).Error
	if err != nil {
		common.SysLog(common.LogText("failed to update balance: channel_id=%d, error=%v", channel.Id, err))
	}
}

func (channel *Channel) Delete() error {
	defer BumpSyncTopic(SyncTopicChannels)
	// Delete the channel row and every dependent row in ONE transaction. A
	// channel removed without its pricing/sync/quota/log rows left 10k+ orphan
	// records behind (see model/channel_cascade_delete.go).
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(channel).Error; err != nil {
			return err
		}
		return deleteChannelCascadeRows(tx, []int{channel.Id})
	})
}

var channelStatusLock sync.Mutex

// channelPollingLocks stores locks for each channel.id to ensure thread-safe polling
var channelPollingLocks sync.Map

// GetChannelPollingLock returns or creates a mutex for the given channel ID
func GetChannelPollingLock(channelId int) *sync.Mutex {
	if lock, exists := channelPollingLocks.Load(channelId); exists {
		return lock.(*sync.Mutex)
	}
	// Create new lock for this channel
	newLock := &sync.Mutex{}
	actual, _ := channelPollingLocks.LoadOrStore(channelId, newLock)
	return actual.(*sync.Mutex)
}

// CleanupChannelPollingLocks removes locks for channels that no longer exist
// This is optional and can be called periodically to prevent memory leaks
func CleanupChannelPollingLocks() {
	var activeChannelIds []int
	DB.Model(&Channel{}).Pluck("id", &activeChannelIds)

	activeChannelSet := make(map[int]bool)
	for _, id := range activeChannelIds {
		activeChannelSet[id] = true
	}

	channelPollingLocks.Range(func(key, value any) bool {
		channelId := key.(int)
		if !activeChannelSet[channelId] {
			channelPollingLocks.Delete(channelId)
		}
		return true
	})
}

// handlerMultiKeyUpdate mutates channel in-memory state for a multi-key channel.
// It returns an explicit error when a non-empty usingKey is supplied but does not
// match any of the channel's configured keys: in that case the caller must abort
// the subsequent persistence, because silently dropping the update would leave
// the database inconsistent with the caller's intent. The empty usingKey path
// still targets the whole channel (manual operations) and returns nil.
func handlerMultiKeyUpdate(channel *Channel, usingKey string, status int, reason string) error {
	keys := channel.GetKeys()
	if len(keys) == 0 {
		channel.Status = status
	} else {
		keyIndex := -1
		for i, key := range keys {
			if key == usingKey {
				keyIndex = i
				break
			}
		}
		if keyIndex < 0 {
			if usingKey != "" {
				common.SysLog(common.LogText("failed to update multi-key status: channel_id=%d, using key not found", channel.Id))
				return fmt.Errorf("multi-key channel #%d: using key %q not found among configured keys", channel.Id, usingKey)
			}
			channel.Status = status
			info := channel.GetOtherInfo()
			info["status_reason"] = reason
			info["status_time"] = common.GetTimestamp()
			channel.SetOtherInfo(info)
			return nil
		}
		if channel.ChannelInfo.MultiKeyStatusList == nil {
			channel.ChannelInfo.MultiKeyStatusList = make(map[int]int)
		}
		if status == common.ChannelStatusEnabled {
			delete(channel.ChannelInfo.MultiKeyStatusList, keyIndex)
		} else {
			channel.ChannelInfo.MultiKeyStatusList[keyIndex] = status
			if channel.ChannelInfo.MultiKeyDisabledReason == nil {
				channel.ChannelInfo.MultiKeyDisabledReason = make(map[int]string)
			}
			if channel.ChannelInfo.MultiKeyDisabledTime == nil {
				channel.ChannelInfo.MultiKeyDisabledTime = make(map[int]int64)
			}
			channel.ChannelInfo.MultiKeyDisabledReason[keyIndex] = reason
			channel.ChannelInfo.MultiKeyDisabledTime[keyIndex] = common.GetTimestamp()
		}
		if !hasEnabledMultiKey(keys, channel.ChannelInfo.MultiKeyStatusList) {
			channel.Status = common.ChannelStatusAutoDisabled
			info := channel.GetOtherInfo()
			info["status_reason"] = ChannelStatusReasonAllKeysDisabled
			info["status_time"] = common.GetTimestamp()
			channel.SetOtherInfo(info)
		} else if status == common.ChannelStatusEnabled {
			channel.Status = common.ChannelStatusEnabled
		}
	}
	return nil
}

func hasEnabledMultiKey(keys []string, statusList map[int]int) bool {
	for i := range keys {
		if statusList == nil {
			return true
		}
		status, ok := statusList[i]
		if !ok || status == common.ChannelStatusEnabled {
			return true
		}
	}
	return false
}

// healAbilityStatusDrift repairs the case where a channel's status column is
// already at the target but its abilities still carry the old enabled flag
// (draft import, async model add, or an id reused after a delete). The pricing
// page and channel selection both read abilities.enabled, so leaving the drift
// makes an "enabled" channel invisible. Returns true when a repair was made.
func healAbilityStatusDrift(channelId int, status int) bool {
	want := status == common.ChannelStatusEnabled
	var drifts int64
	if err := DB.Model(&Ability{}).
		Where("channel_id = ? AND enabled = ?", channelId, !want).
		Count(&drifts).Error; err != nil {
		common.SysLog(common.LogText("check ability drift failed: channel_id=%d, error=%v", channelId, err))
		return false
	}
	if drifts == 0 {
		return false
	}
	if err := UpdateAbilityStatus(channelId, want); err != nil {
		common.SysLog(common.LogText("heal ability drift failed: channel_id=%d, error=%v", channelId, err))
		return false
	}
	BumpSyncTopic(SyncTopicChannels)
	common.SysLog(common.LogText("healed %d drifted abilities: channel_id=%d enabled=%v", drifts, channelId, want))
	return true
}

func UpdateChannelStatus(channelId int, usingKey string, status int, reason string) bool {
	if common.MemoryCacheEnabled {
		channelStatusLock.Lock()
		defer channelStatusLock.Unlock()
	}

	// ChannelInfo stores both multi-key status and the polling cursor. Hold the
	// same per-channel lock from the first read through persistence so neither
	// writer can save a stale JSON snapshot over the other.
	pollingLock := GetChannelPollingLock(channelId)
	pollingLock.Lock()
	defer pollingLock.Unlock()

	// CH-001: do NOT mutate the in-memory cache before the database write
	// succeeds. We only read the cache here for the trivial "already at target
	// status" short-circuit; the real cache sync happens after saveStatusState.
	if common.MemoryCacheEnabled {
		if channelCache, _ := CacheGetChannel(channelId); channelCache != nil {
			// A request failure must not replace an admin's manual disable;
			// otherwise automatic recovery could re-enable the channel later.
			if status == common.ChannelStatusAutoDisabled && channelCache.Status == common.ChannelStatusManuallyDisabled {
				return false
			}
			if !channelCache.ChannelInfo.IsMultiKey && channelCache.Status == status {
				// Status already matches: still heal any ability drift before
				// returning, otherwise an admin pressing "Enable" is a no-op.
				healAbilityStatusDrift(channelId, status)
				return false
			}
		}
	}

	shouldUpdateAbilities := false
	// The status change bumps the channel topic only when the status really
	// changed, so an automatic probe that keeps the status does not make every
	// node reload. It runs after the ability update deferred below.
	defer func() {
		if shouldUpdateAbilities {
			BumpSyncTopic(SyncTopicChannels)
		}
	}()
	defer func() {
		if shouldUpdateAbilities {
			err := UpdateAbilityStatus(channelId, status == common.ChannelStatusEnabled)
			if err != nil {
				common.SysLog(common.LogText("failed to update ability status: channel_id=%d, error=%v", channelId, err))
			}
		}
	}()
	channel, err := GetChannelById(channelId, true)
	if err != nil {
		return false
	} else {
		// Check the stored row too, since this node's cache may be stale.
		if status == common.ChannelStatusAutoDisabled && channel.Status == common.ChannelStatusManuallyDisabled {
			return false
		}
		// A manual channel operation must replace the exhaustion reason even
		// when the status value is already manually disabled.
		overridesKeyExhaustion := channel.ChannelInfo.IsMultiKey && usingKey == "" &&
			status == common.ChannelStatusManuallyDisabled && reason != ChannelStatusReasonAllKeysDisabled &&
			channel.GetOtherInfo()["status_reason"] == ChannelStatusReasonAllKeysDisabled
		if channel.Status == status && !overridesKeyExhaustion {
			// The status column already matches, but abilities may be stale
			// from a draft import or a reused channel id. Heal them so the
			// channel becomes visible to pricing/selection again.
			healAbilityStatusDrift(channelId, status)
			return false
		}

		if channel.ChannelInfo.IsMultiKey {
			beforeStatus := channel.Status
			if err := handlerMultiKeyUpdate(channel, usingKey, status, reason); err != nil {
				// F-05: an unknown usingKey must not silently drop the update.
				// Abort before persisting so the database keeps its prior,
				// still-consistent state instead of a partial one.
				common.SysLog(common.LogText("aborted channel status update: channel_id=%d, using_key=%q, error=%v", channel.Id, usingKey, err))
				return false
			}
			if beforeStatus != channel.Status {
				shouldUpdateAbilities = true
			}
		} else {
			info := channel.GetOtherInfo()
			info["status_reason"] = reason
			info["status_time"] = common.GetTimestamp()
			channel.SetOtherInfo(info)
			channel.Status = status
			shouldUpdateAbilities = true
		}
		err = channel.saveStatusState()
		if err != nil {
			common.SysLog(common.LogText("failed to update channel status: channel_id=%d, status=%d, error=%v", channel.Id, status, err))
			return false
		}
		// CH-001: only after the DB write committed, mirror it into the in-memory
		// cache. A failed persistence now leaves the cache reflecting the old,
		// still-correct state instead of a status the database never stored.
		if common.MemoryCacheEnabled {
			CacheUpdateChannel(channel)
		}
	}
	return true
}

func EnableChannelByTag(tag string) error {
	// A write to the channels bumps its sync topic, so every node reloads
	// the channel cache within seconds.
	defer BumpSyncTopic(SyncTopicChannels)
	err := DB.Model(&Channel{}).Where("tag = ?", tag).Update("status", common.ChannelStatusEnabled).Error
	if err != nil {
		return err
	}
	// The settings page can carry the same tag; update it too, otherwise a
	// tag-level enable silently skips every settings channel.
	if DB.Migrator().HasTable(&ChannelSetting{}) {
		if err := DB.Model(&ChannelSetting{}).Where("tag = ?", tag).Update("status", common.ChannelStatusEnabled).Error; err != nil {
			return err
		}
	}
	err = UpdateAbilityStatusByTag(tag, true)
	return err
}

func DisableChannelByTag(tag string) error {
	// A write to the channels bumps its sync topic, so every node reloads
	// the channel cache within seconds.
	defer BumpSyncTopic(SyncTopicChannels)
	// Explicit tag-level disable also cancels automatic restoration for
	// channels that were already disabled because all keys were unavailable.
	var channels []Channel
	if err := DB.Where("tag = ?", tag).Find(&channels).Error; err != nil {
		return err
	}
	for _, channel := range channels {
		if channel.ChannelInfo.IsMultiKey && channel.GetOtherInfo()["status_reason"] == ChannelStatusReasonAllKeysDisabled {
			if !UpdateChannelStatus(channel.Id, "", common.ChannelStatusManuallyDisabled, "manual tag operation") {
				return fmt.Errorf("failed to disable channel #%d by tag", channel.Id)
			}
		}
	}
	err := DB.Model(&Channel{}).Where("tag = ?", tag).Update("status", common.ChannelStatusManuallyDisabled).Error
	if err != nil {
		return err
	}
	// Mirror the disable onto the settings table for the same reason as
	// EnableChannelByTag: the tag can span both tables.
	if DB.Migrator().HasTable(&ChannelSetting{}) {
		if err := DB.Model(&ChannelSetting{}).Where("tag = ?", tag).Update("status", common.ChannelStatusManuallyDisabled).Error; err != nil {
			return err
		}
	}
	err = UpdateAbilityStatusByTag(tag, false)
	return err
}

func EditChannelByTag(tag string, newTag *string, modelMapping *string, models *string, group *string, priority *int64, weight *uint, paramOverride *string, headerOverride *string) error {
	// A write to the channels bumps its sync topic, so every node reloads
	// the channel cache within seconds.
	defer BumpSyncTopic(SyncTopicChannels)
	if modelMapping != nil {
		// 模型映射是方案 §11 的独立缓存维度：别名变更必须让 comparison
		// 缓存立即失效，不能等 20 秒 TTL 自然过期。
		InvalidateCacheDimension(CacheDimModelMapping)
	}
	updateData := Channel{}
	shouldReCreateAbilities := false
	updatedTag := tag
	// 如果 newTag 不为空且不等于 tag，则更新 tag
	if newTag != nil && *newTag != tag {
		updateData.Tag = newTag
		updatedTag = *newTag
	}
	if modelMapping != nil {
		updateData.ModelMapping = modelMapping
	}
	if models != nil && *models != "" {
		shouldReCreateAbilities = true
		updateData.Models = *models
	}
	if group != nil && *group != "" {
		shouldReCreateAbilities = true
		updateData.Group = *group
	}
	if priority != nil {
		updateData.Priority = priority
	}
	if weight != nil {
		updateData.Weight = weight
	}
	if paramOverride != nil {
		updateData.ParamOverride = paramOverride
	}
	if headerOverride != nil {
		updateData.HeaderOverride = headerOverride
	}

	err := DB.Model(&Channel{}).Where("tag = ?", tag).Updates(updateData).Error
	if err != nil {
		return err
	}
	// Mirror the tag-scoped edit onto channel_settings. Without this a tag
	// rename / model / priority edit reports success while every settings
	// channel carrying that tag stays unchanged.
	if DB.Migrator().HasTable(&ChannelSetting{}) {
		settingsUpdate := ChannelSetting{
			Tag:            updateData.Tag,
			ModelMapping:   updateData.ModelMapping,
			Priority:       updateData.Priority,
			Weight:         updateData.Weight,
			ParamOverride:  updateData.ParamOverride,
			HeaderOverride: updateData.HeaderOverride,
		}
		if updateData.Models != "" {
			settingsUpdate.Models = updateData.Models
		}
		if updateData.Group != "" {
			settingsUpdate.Group = updateData.Group
		}
		if err := DB.Model(&ChannelSetting{}).Where("tag = ?", tag).Updates(settingsUpdate).Error; err != nil {
			return err
		}
	}
	if shouldReCreateAbilities {
		channels, err := GetChannelsByTag(updatedTag, false, false)
		if err == nil {
			for _, channel := range channels {
				err = channel.UpdateAbilities(nil)
				if err != nil {
					common.SysLog(common.LogText("failed to update abilities: channel_id=%d, tag=%s, error=%v", channel.Id, channel.GetTag(), err))
				}
			}
		}
	} else {
		err := UpdateAbilityByTag(tag, newTag, priority, weight)
		if err != nil {
			return err
		}
	}
	return nil
}

func UpdateChannelUsedQuotaWithError(id int, quota int) error {
	if id <= 0 {
		return fmt.Errorf("channel ID must be positive")
	}
	if common.BatchUpdateEnabled {
		addNewRecord(BatchUpdateTypeChannelUsedQuota, id, quota)
		return nil
	}
	return updateChannelUsedQuota(id, quota)
}

// UpdateChannelUsedQuota preserves the legacy best-effort API for non-accounting callers.
func UpdateChannelUsedQuota(id int, quota int) {
	if err := UpdateChannelUsedQuotaWithError(id, quota); err != nil {
		common.SysLog(common.LogText("failed to update channel used quota: %s", err.Error()))
	}
}

// updateChannelUsedQuota 返回错误而不是吞掉：批量写路径（model/utils.go 的
// batchUpdate）依赖它把失败的增量重新入队，吞掉会让缓存已前进而数据库永久落后。
func updateChannelUsedQuota(id int, quota int) error {
	result := DB.Model(&Channel{}).Where("id = ?", id).Update("used_quota", gorm.Expr("used_quota + ?", quota))
	if result.Error != nil {
		common.SysLog(common.LogText("failed to update channel used quota: channel_id=%d, delta_quota=%d, error=%v", id, quota, result.Error))
		return result.Error
	}
	if result.RowsAffected != 1 {
		err := fmt.Errorf("channel %d usage row was not updated", id)
		common.SysLog(common.LogText("failed to update channel used quota: channel_id=%d, delta_quota=%d, error=%v", id, quota, err))
		return err
	}
	return nil
}

func DeleteDisabledChannel() (int64, error) {
	// A write to the channels bumps its sync topic, so every node reloads
	// the channel cache within seconds.
	defer BumpSyncTopic(SyncTopicChannels)
	// Collect the ids first so their dependent rows can be purged in the same
	// transaction as the channel deletion.
	var ids []int
	if err := DB.Model(&Channel{}).
		Where("status = ? or status = ?", common.ChannelStatusAutoDisabled, common.ChannelStatusManuallyDisabled).
		Pluck("id", &ids).Error; err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}
	var deletedCount int64
	err := DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id IN (?)", ids).Delete(&Channel{})
		if result.Error != nil {
			return result.Error
		}
		deletedCount = result.RowsAffected
		return deleteChannelCascadeRows(tx, ids)
	})
	return deletedCount, err
}

func GetPaginatedChannelTags(query *gorm.DB, offset int, limit int) ([]*string, error) {
	var tags []*string
	err := query.
		Select("DISTINCT tag").
		Where("tag is not null AND tag != ''").
		Order(clause.OrderByColumn{Column: clause.Column{Name: "tag"}}).
		Offset(offset).
		Limit(limit).
		Find(&tags).Error
	return tags, err
}

func SearchTags(keyword string, group string, model string, idSort bool) ([]*string, error) {
	var tags []*string
	modelsCol := "`models`"

	// 如果是 PostgreSQL，使用双引号
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		modelsCol = `"models"`
	}

	baseURLCol := "`base_url`"
	// 如果是 PostgreSQL，使用双引号
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		baseURLCol = `"base_url"`
	}

	order := "priority desc"
	if idSort {
		order = "id desc"
	}

	// 构造基础查询
	baseQuery := DB.Model(&Channel{}).Omit("key")

	// 构造WHERE子句
	whereClause := "(id = ? OR name LIKE ? OR " + commonKeyCol + " = ? OR " + baseURLCol + " LIKE ?) AND " + modelsCol + " LIKE ?"
	args := []any{common.String2Int(keyword), "%" + keyword + "%", keyword, "%" + keyword + "%", "%" + model + "%"}
	baseQuery = ApplyChannelGroupFilter(baseQuery.Where(whereClause, args...), group)

	subQuery := baseQuery.
		Select("tag").
		Where("tag != ''").
		Order(order)

	err := DB.Table("(?) as sub", subQuery).
		Select("DISTINCT tag").
		Find(&tags).Error

	if err != nil {
		return nil, err
	}

	return tags, nil
}

func (channel *Channel) ValidateSettings() error {
	channelParams := &dto.ChannelSettings{}
	if channel.Setting != nil && *channel.Setting != "" {
		err := common.Unmarshal([]byte(*channel.Setting), channelParams)
		if err != nil {
			return err
		}
	}
	if _, err := common.ParseProxyURLStrict(channelParams.Proxy); err != nil {
		return fmt.Errorf("invalid channel proxy: %w", err)
	}
	if err := channelParams.ValidateHTTPTransport(); err != nil {
		return err
	}
	channelOtherSettings := &dto.ChannelOtherSettings{}
	if channel.OtherSettings != "" {
		err := common.UnmarshalJsonStr(channel.OtherSettings, channelOtherSettings)
		if err != nil {
			return err
		}
	}
	if err := channelOtherSettings.ValidateToolLossPolicy(); err != nil {
		return err
	}
	if err := channelOtherSettings.Branding.Validate(); err != nil {
		return err
	}
	if preset := common.GetAdvancedCustomPreset(channel.Type); preset != nil {
		channelOtherSettings.AdvancedCustom = preset
	}
	if constant.IsAdvancedCustomChannel(channel.Type) {
		if channelOtherSettings.AdvancedCustom == nil {
			return fmt.Errorf("advanced_custom is required")
		}
	}
	if channelOtherSettings.AdvancedCustom != nil {
		if err := channelOtherSettings.AdvancedCustom.Validate(); err != nil {
			return err
		}
	}
	if constant.IsAdvancedCustomChannel(channel.Type) && channelOtherSettings.UpstreamModelUpdateCheckEnabled {
		if _, ok := channelOtherSettings.AdvancedCustom.ModelListRoute(); !ok {
			return fmt.Errorf("advanced custom channels require a %s route when upstream model update checks are enabled", dto.AdvancedCustomModelListPath)
		}
	}
	return nil
}

func (channel *Channel) GetSetting() dto.ChannelSettings {
	setting := dto.ChannelSettings{}
	if channel.Setting != nil && *channel.Setting != "" {
		err := common.Unmarshal([]byte(*channel.Setting), &setting)
		if err != nil {
			common.SysLog(common.LogText("failed to unmarshal setting: channel_id=%d, error=%v", channel.Id, err))
			channel.Setting = nil // 清空设置以避免后续错误
			_ = channel.Save()    // 保存修改
		}
	}
	return setting
}

func (channel *Channel) SetSetting(setting dto.ChannelSettings) {
	settingBytes, err := common.Marshal(setting)
	if err != nil {
		common.SysLog(common.LogText("failed to marshal setting: channel_id=%d, error=%v", channel.Id, err))
		return
	}
	channel.Setting = common.GetPointer[string](string(settingBytes))
}

func (channel *Channel) GetOtherSettings() dto.ChannelOtherSettings {
	setting := dto.ChannelOtherSettings{}
	if channel.OtherSettings != "" {
		err := common.UnmarshalJsonStr(channel.OtherSettings, &setting)
		if err != nil {
			common.SysLog(common.LogText("failed to unmarshal setting: channel_id=%d, error=%v", channel.Id, err))
			channel.OtherSettings = "{}" // 清空设置以避免后续错误
			_ = channel.Save()           // 保存修改
		}
	}
	if preset := common.GetAdvancedCustomPreset(channel.Type); preset != nil {
		setting.AdvancedCustom = preset
	}
	if deployment, ok := channel.GetOtherInfo()["deployment_id"].(string); ok {
		setting.DeploymentID = strings.TrimSpace(deployment)
	}
	return setting
}

func (channel *Channel) SetOtherSettings(setting dto.ChannelOtherSettings) {
	settingBytes, err := common.Marshal(setting)
	if err != nil {
		common.SysLog(common.LogText("failed to marshal setting: channel_id=%d, error=%v", channel.Id, err))
		return
	}
	channel.OtherSettings = string(settingBytes)
}

// PreserveDraftSetting keeps the create-wizard draft marker when a partial
// update sends its own settings payload. Only PublishChannelDraft clears the
// marker; otherwise the final save would make the following publish fail with
// "Only draft channels can be published".
//
// The inverse is equally important: an editor opened before publish can save a
// stale settings snapshot carrying draft=true. A live channel must strip that
// marker, otherwise it becomes permanently unpublishable and the accompanying
// PENDING mode can roll back an already verified channel-scoped price contract.
func (channel *Channel) PreserveDraftSetting(origin *Channel, settingsProvided bool) {
	if origin == nil || !settingsProvided {
		return
	}
	// An enabled channel is not a draft, even when the editor snapshot was
	// taken before publish. Clear the stale marker instead of merely ignoring
	// the origin: the incoming payload is what gets persisted.
	if origin.Status != common.ChannelStatusUnknown {
		settings := channel.GetOtherSettings()
		if !settings.Draft {
			return
		}
		settings.Draft = false
		channel.SetOtherSettings(settings)
		return
	}
	if !origin.GetOtherSettings().Draft {
		return
	}
	settings := channel.GetOtherSettings()
	if settings.Draft {
		return
	}
	settings.Draft = true
	channel.SetOtherSettings(settings)
}

func (channel *Channel) GetParamOverride() map[string]any {
	paramOverride := make(map[string]any)
	if channel.ParamOverride != nil && *channel.ParamOverride != "" {
		err := common.Unmarshal([]byte(*channel.ParamOverride), &paramOverride)
		if err != nil {
			common.SysLog(common.LogText("failed to unmarshal param override: channel_id=%d, error=%v", channel.Id, err))
		}
	}
	return paramOverride
}

func (channel *Channel) GetHeaderOverride() map[string]any {
	headerOverride := make(map[string]any)
	if channel.HeaderOverride != nil && *channel.HeaderOverride != "" {
		err := common.Unmarshal([]byte(*channel.HeaderOverride), &headerOverride)
		if err != nil {
			common.SysLog(common.LogText("failed to unmarshal header override: channel_id=%d, error=%v", channel.Id, err))
		}
	}
	return headerOverride
}

func GetChannelsByIds(ids []int) ([]*Channel, error) {
	var channels []*Channel
	err := DB.Where("id in (?)", ids).Find(&channels).Error
	return channels, err
}

func BatchSetChannelTag(ids []int, tag *string) error {
	// A write to the channels bumps its sync topic, so every node reloads
	// the channel cache within seconds.
	defer BumpSyncTopic(SyncTopicChannels)
	if len(ids) == 0 {
		return nil
	}
	// The settings page shows its own channels in the same table UI, so a batch
	// tag edit can carry ids from both tables. Split them: a single
	// `UPDATE channels` would silently skip every settings channel.
	relayIDs, settingIDs := SplitChannelIDsBySpace(ids)
	// 开启事务
	tx := DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// 更新标签
	if len(relayIDs) > 0 {
		if err := tx.Model(&Channel{}).Where("id in (?)", relayIDs).Update("tag", tag).Error; err != nil {
			tx.Rollback()
			return err
		}
	}
	if len(settingIDs) > 0 {
		if err := tx.Model(&ChannelSetting{}).Where("id in (?)", settingIDs).Update("tag", tag).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	// update ability status. Settings channels have no materialised ability row:
	// their abilities are synthesised from channel_settings, so only the relay
	// half needs rebuilding.
	if len(relayIDs) > 0 {
		channels, err := GetChannelsByIds(relayIDs)
		if err != nil {
			tx.Rollback()
			return err
		}

		for _, channel := range channels {
			err = channel.UpdateAbilities(tx)
			if err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	// 提交事务
	return tx.Commit().Error
}

// CountAllChannels returns total channels in DB
func CountAllChannels() (int64, error) {
	var total int64
	err := DB.Model(&Channel{}).Count(&total).Error
	return total, err
}

// CountAllTags returns number of non-empty distinct tags
func CountAllTags() (int64, error) {
	return CountChannelTags(DB.Model(&Channel{}))
}

func CountChannelTags(query *gorm.DB) (int64, error) {
	var total int64
	err := query.Where("tag is not null AND tag != ''").Distinct("tag").Count(&total).Error
	return total, err
}

const pluginRefreshLockSpace = 0x6e617069

var sqlitePluginRefreshLocks sync.Map

// WithPluginCredentialRefreshLock runs refresh while no other node or
// goroutine refreshes a credential of the channel, so a refresh token goes out
// once even when several nodes need a fresh credential at the same time. MySQL
// holds a named lock and PostgreSQL a transaction advisory lock, each on a
// connection of its own, and SQLite, which serves one node, a process lock.
// None of them locks the channel row: no writer of the channel waits for the
// network call refresh makes. ctx bounds the wait for the lock only.
func WithPluginCredentialRefreshLock(ctx context.Context, channelID int, refresh func() error) error {
	switch {
	case common.UsingMainDatabase(common.DatabaseTypeMySQL):
		name := fmt.Sprintf("new-api:plugin-refresh:%d", channelID)
		wait := 0
		if deadline, ok := ctx.Deadline(); ok {
			wait = max(int(time.Until(deadline)/time.Second), 0)
		}
		return DB.WithContext(ctx).Connection(func(conn *gorm.DB) error {
			var acquired sql.NullInt64
			if err := conn.Raw("SELECT GET_LOCK(?, ?)", name, wait).Row().Scan(&acquired); err != nil {
				return err
			}
			if acquired.Int64 != 1 {
				return ErrPluginRefreshLockTimeout
			}
			defer conn.WithContext(context.Background()).Exec("DO RELEASE_LOCK(?)", name)
			return refresh()
		})
	case common.UsingMainDatabase(common.DatabaseTypePostgreSQL):
		return DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.WithContext(ctx).Exec("SELECT pg_advisory_xact_lock(?, ?)", pluginRefreshLockSpace, channelID).Error; err != nil {
				return err
			}
			return refresh()
		})
	default:
		value, _ := sqlitePluginRefreshLocks.LoadOrStore(channelID, make(chan struct{}, 1))
		lock := value.(chan struct{})
		select {
		case lock <- struct{}{}:
		case <-ctx.Done():
			return ErrPluginRefreshLockTimeout
		}
		defer func() { <-lock }()
		return refresh()
	}
}

// ErrPluginRefreshLockTimeout reports a credential refresh that waited for
// another refresh of the channel longer than it may.
var ErrPluginRefreshLockTimeout = errors.New("timed out waiting for another credential refresh of the channel")
