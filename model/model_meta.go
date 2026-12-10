package model

import (
	"errors"
	"sort"
	"strconv"
	"strings"

	"github.com/uter-ai/uter/common"

	"gorm.io/gorm"
)

const (
	NameRuleExact = iota
	NameRulePrefix
	NameRuleContains
	NameRuleSuffix
)

type ModelSquareState string

const (
	ModelSquareVisible     ModelSquareState = "visible"
	ModelSquareUnavailable ModelSquareState = "unavailable"
	ModelSquareHidden      ModelSquareState = "hidden"
	ModelSquarePartial     ModelSquareState = "partial"
)

type BoundChannel struct {
	Name string `json:"name"`
	Type int    `json:"type"`
}

type Model struct {
	Id          int    `json:"id"`
	ModelName   string `json:"model_name" gorm:"size:128;not null;uniqueIndex:uk_model_name_delete_at,priority:1"`
	Description string `json:"description,omitempty" gorm:"type:text"`
	// Descriptions 持有同一段描述的多语副本（locale -> 文本），供定价页按访客
	// 语言渲染。上游目录只提供 zh/en/ja，其余语种由站内 LLM 从英文补译。
	//
	// Description 保留为「主语言」单字段，既向下兼容既有调用方，也作为
	// Descriptions 缺失时的回退来源；两者由 normalizeModelDescriptions 保持
	// 同步，不允许各自漂移。
	Descriptions       LocalizedDescription `json:"descriptions,omitempty" gorm:"type:text;serializer:jsonMap"`
	Icon               string               `json:"icon,omitempty" gorm:"type:varchar(128)"`
	Tags               string               `json:"tags,omitempty" gorm:"type:varchar(255)"`
	VendorID           int                  `json:"vendor_id,omitempty" gorm:"index"`
	Endpoints          string               `json:"endpoints,omitempty" gorm:"type:text"`
	SupportedEndpoints []string             `json:"supported_endpoints,omitempty" gorm:"-"`
	// 目录规格字段：来自 models.dev 的模型卡片事实，供定价页「上下文 / 最大输出 /
	// 模态 / 知识截止 / 发布于」五格展示。
	//
	// 0 与空串是「未知」而不是真实取值，因此前端按 >0 / 非空判断是否渲染该格；
	// 不要用 0 表达「不支持」，那会让一行表格在无数据时反而显示 0。
	// 模态存成逗号分隔字符串而非 JSON 数组：同步预览按字段逐值比较新旧值，
	// 切片无法用 == 比较，会在 common.Marshal 后出现顺序不稳定的假差异。
	ContextLength    int            `json:"context_length,omitempty" gorm:"default:0"`
	MaxOutputTokens  int            `json:"max_output_tokens,omitempty" gorm:"default:0"`
	KnowledgeCutoff  string         `json:"knowledge_cutoff,omitempty" gorm:"type:varchar(16)"`
	ReleaseDate      string         `json:"release_date,omitempty" gorm:"type:varchar(16)"`
	InputModalities  string         `json:"input_modalities,omitempty" gorm:"type:varchar(64)"`
	OutputModalities string         `json:"output_modalities,omitempty" gorm:"type:varchar(64)"`
	Status           int            `json:"status" gorm:"default:1"`
	SyncOfficial     int            `json:"sync_official" gorm:"default:1"`
	CreatedTime      int64          `json:"created_time" gorm:"bigint"`
	UpdatedTime      int64          `json:"updated_time" gorm:"bigint"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index;uniqueIndex:uk_model_name_delete_at,priority:2"`

	BoundChannels []BoundChannel `json:"bound_channels,omitempty" gorm:"-"`
	EnableGroups  []string       `json:"enable_groups,omitempty" gorm:"-"`
	QuotaTypes    []int          `json:"quota_types,omitempty" gorm:"-"`
	NameRule      int            `json:"name_rule" gorm:"default:0"`

	MatchedModels []string `json:"matched_models,omitempty" gorm:"-"`
	MatchedCount  int      `json:"matched_count,omitempty" gorm:"-"`

	HasMetadata            bool             `json:"has_metadata" gorm:"-"`
	ConfiguredChannelCount int              `json:"configured_channel_count" gorm:"-"`
	SquareState            ModelSquareState `json:"square_state" gorm:"-"`
}

// matchesModelNameByRule 是模型名称规则的唯一实现。模型和模型设置两张元数据表
// 共用同一套精确/前缀/后缀/包含语义，避免拆表后两个页面的渠道归因口径漂移。
func matchesModelNameByRule(nameRule int, pattern, name string) bool {
	switch nameRule {
	case NameRulePrefix:
		return strings.HasPrefix(name, pattern)
	case NameRuleSuffix:
		return strings.HasSuffix(name, pattern)
	case NameRuleContains:
		return strings.Contains(name, pattern)
	default:
		return name == pattern
	}
}

// MatchesName applies a metadata rule to a concrete channel model name.
func (mi *Model) MatchesName(name string) bool {
	return matchesModelNameByRule(mi.NameRule, mi.ModelName, name)
}

// resolveModelMetadata preserves catalog precedence: exact, prefix, suffix,
// then contains. The first matching record within a rule type wins.
func resolveModelMetadata(records []Model, names []string) map[string]*Model {
	resolved := make(map[string]*Model)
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
				if _, exists := resolved[name]; !exists && metadata.MatchesName(name) {
					resolved[name] = metadata
				}
			}
		}
	}
	return resolved
}

// FillModelSquareStates applies the same metadata policy as the public catalog
// to live routes, then aggregates concrete models for metadata rule rows.
func FillModelSquareStates(rows []*Model, configured map[string][]int, connections []ModelConnection) error {
	var metadata []Model
	if err := DB.Find(&metadata).Error; err != nil {
		return err
	}
	nameSet := make(map[string]struct{}, len(configured))
	for name := range configured {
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
	resolved := resolveModelMetadata(metadata, names)
	available := make(map[string]bool)
	for _, connection := range connections {
		available[connection.Model] = true
	}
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
		if row.NameRule == NameRuleExact {
			row.SquareState = states[row.ModelName]
			continue
		}
		total, visible, hidden := 0, 0, 0
		for name := range configured {
			if !row.MatchesName(name) {
				continue
			}
			total++
			switch states[name] {
			case ModelSquareVisible:
				visible++
			case ModelSquareHidden:
				hidden++
			}
		}
		row.SquareState = ModelSquareUnavailable
		switch {
		case total == 0:
			if row.Status != 1 {
				row.SquareState = ModelSquareHidden
			}
		case hidden == total:
			row.SquareState = ModelSquareHidden
		case visible == total:
			row.SquareState = ModelSquareVisible
		case visible > 0:
			row.SquareState = ModelSquarePartial
		}
	}
	return nil
}

// GetSquareHiddenModelNames resolves catalog metadata for concrete model names
// and returns the subset hidden from the public square, i.e. names matched by a
// metadata record whose status is disabled. It mirrors the hidden branch of
// FillModelSquareStates so consumers that only need an exclusion list (for
// example the public rankings) get the same answer without building every row.
func GetSquareHiddenModelNames(names []string) (map[string]struct{}, error) {
	hidden := make(map[string]struct{})
	if len(names) == 0 {
		return hidden, nil
	}
	var metadata []Model
	if err := DB.Find(&metadata).Error; err != nil {
		return nil, err
	}
	resolved := resolveModelMetadata(metadata, names)
	for _, name := range names {
		if policy := resolved[name]; policy != nil && policy.Status != 1 {
			hidden[name] = struct{}{}
		}
	}
	return hidden, nil
}

// GetRankingExcludedModelNames 返回被明确排除出公开排行的模型名。
// 排行可见策略与定价广场可见策略刻意解耦：metadata status=0 只表示不在广场展示，
// 不代表真实调用流量不应进入排行；只有 status<0 的显式排除记录才从排行过滤。
func GetRankingExcludedModelNames(names []string) (map[string]struct{}, error) {
	excluded := make(map[string]struct{})
	if len(names) == 0 {
		return excluded, nil
	}
	var metadata []Model
	if err := DB.Find(&metadata).Error; err != nil {
		return nil, err
	}
	resolved := resolveModelMetadata(metadata, names)
	for _, name := range names {
		if policy := resolved[name]; policy != nil && policy.Status < 0 {
			excluded[name] = struct{}{}
		}
	}
	return excluded, nil
}

// GetConfiguredModelChannels includes disabled channels and reads no credentials.
func GetConfiguredModelChannels() (map[string][]int, error) {
	var channels []Channel
	if err := DB.Select("id", "models").Find(&channels).Error; err != nil {
		return nil, err
	}
	configured := make(map[string][]int)
	for _, channel := range channels {
		for _, name := range normalizeLookupValues(channel.GetModels()) {
			configured[name] = append(configured[name], channel.Id)
		}
	}
	return configured, nil
}

// SearchModelsWithChannels augments metadata with concrete configured names.
// Synthetic rows never persist and never affect the public pricing catalog.
func SearchModelsWithChannels(keyword, vendor, status, syncOfficial string, offset, limit int) ([]*Model, int64, error) {
	records, _, err := SearchModels(keyword, vendor, status, syncOfficial, 0, -1)
	if err != nil {
		return nil, 0, err
	}
	_, filterStatus := parseModelStatusFilter(status)
	_, filterSync := parseModelSyncFilter(syncOfficial)
	if !filterStatus && !filterSync && (vendor == "" || vendor == "0") {
		configured, err := GetConfiguredModelChannels()
		if err != nil {
			return nil, 0, err
		}
		var exactNames []string
		if err := DB.Model(&Model{}).Where("name_rule = ?", NameRuleExact).Pluck("model_name", &exactNames).Error; err != nil {
			return nil, 0, err
		}
		for _, name := range exactNames {
			delete(configured, name)
		}
		names := make([]string, 0, len(configured))
		for name := range configured {
			if keyword == "" || strings.Contains(strings.ToLower(name), strings.ToLower(keyword)) {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		for _, name := range names {
			records = append(records, &Model{ModelName: name, NameRule: NameRuleExact})
		}
	}
	total := len(records)
	if offset < 0 {
		offset = 0
	}
	if offset >= total {
		return []*Model{}, int64(total), nil
	}
	end := total
	if limit >= 0 && limit < total-offset {
		end = offset + limit
	}
	return records[offset:end], int64(total), nil
}

func (mi *Model) Insert() error {
	return metadataTransaction(func(tx *gorm.DB) error {
		if err := validateModelVendor(tx, mi.VendorID); err != nil {
			return err
		}
		mi.Description, mi.Descriptions = normalizeModelDescriptions(mi.Description, mi.Descriptions)
		now := common.GetTimestamp()
		mi.CreatedTime, mi.UpdatedTime = now, now
		status, syncOfficial := mi.Status, mi.SyncOfficial
		if err := tx.Create(mi).Error; err != nil {
			return err
		}
		mi.Status, mi.SyncOfficial = status, syncOfficial
		return tx.Model(&Model{}).Where("id = ?", mi.Id).Updates(map[string]any{"status": status, "sync_official": syncOfficial}).Error
	})
}

func IsModelNameDuplicated(id int, name string) (bool, error) {
	if name == "" {
		return false, nil
	}
	var cnt int64
	err := DB.Model(&Model{}).Where("model_name = ? AND id <> ?", name, id).Count(&cnt).Error
	return cnt > 0, err
}

func (mi *Model) Update() error {
	return metadataTransaction(func(tx *gorm.DB) error {
		if err := validateModelVendor(tx, mi.VendorID); err != nil {
			return err
		}
		mi.UpdatedTime = common.GetTimestamp()
		mi.Description, mi.Descriptions = normalizeModelDescriptions(mi.Description, mi.Descriptions)
		return tx.Model(&Model{}).Where("id = ?", mi.Id).
			Select("model_name", "description", "descriptions", "icon", "tags", "vendor_id", "endpoints", "status", "sync_official", "name_rule", "updated_time").Updates(mi).Error
	})
}

func (mi *Model) Delete() error {
	_, err := DeleteModelMetadata([]int{mi.Id}, false, false)
	return err
}

type ModelDeleteResult struct {
	DeletedCount    int `json:"deleted_count"`
	UpdatedChannels int `json:"updated_channels"`
}

// DeleteModelMetadata optionally removes exact model names from every channel.
// Channel removal requires exact-match metadata records. Pricing removal
// clears the selected names without expanding metadata matching rules.
func DeleteModelMetadata(ids []int, removeFromChannels, removePricing bool) (ModelDeleteResult, error) {
	result := ModelDeleteResult{}
	if len(ids) == 0 || len(ids) > 1000 {
		return result, errors.New("select between 1 and 1000 models")
	}
	selected := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return result, errors.New("invalid model ID")
		}
		selected[id] = struct{}{}
	}
	modelIDs := make([]int, 0, len(selected))
	for id := range selected {
		modelIDs = append(modelIDs, id)
	}
	sort.Ints(modelIDs)
	names := make(map[string]struct{}, len(modelIDs))
	deleteRecords := func(tx *gorm.DB) error {
		var records []Model
		if err := lockForUpdate(tx).Where("id IN ?", modelIDs).Order("id").Find(&records).Error; err != nil {
			return err
		}
		if len(records) != len(modelIDs) {
			return errors.New("selected models changed; reload before deleting")
		}
		for _, record := range records {
			if removeFromChannels && record.NameRule != NameRuleExact {
				return errors.New("only exact-match models can be removed from channels")
			}
			names[record.ModelName] = struct{}{}
		}
		if removeFromChannels {
			var channels []Channel
			// Read only routing fields. Lock channels in a consistent order, then
			// update models and abilities in the same transaction as metadata.
			if err := lockForUpdate(tx).Select("id", "models", "status", "group", "priority", "weight", "tag").Order("id").Find(&channels).Error; err != nil {
				return err
			}
			for _, channel := range channels {
				models := channel.GetModels()
				remaining := make([]string, 0, len(models))
				for _, name := range models {
					if _, remove := names[strings.TrimSpace(name)]; !remove {
						remaining = append(remaining, name)
					}
				}
				if len(remaining) == len(models) {
					continue
				}
				channel.Models = strings.Join(remaining, ",")
				if err := tx.Model(&Channel{}).Where("id = ?", channel.Id).Update("models", channel.Models).Error; err != nil {
					return err
				}
				if err := channel.UpdateAbilities(tx); err != nil {
					return err
				}
				result.UpdatedChannels++
			}
		}
		if err := tx.Where("id IN ?", modelIDs).Delete(&Model{}).Error; err != nil {
			return err
		}
		result.DeletedCount = len(records)
		return nil
	}
	var err error
	if removePricing {
		// Use the pricing mutation path so both option persistence and runtime
		// publication stay serialized with ordinary pricing saves. All database
		// writes share one transaction; runtime prices publish only after commit.
		metadataMutationMu.Lock()
		defer metadataMutationMu.Unlock()
		err = mutateModelPricingOptions(func(tx *gorm.DB, values map[string]map[string]any) error {
			if err := lockMetadataMutation(tx); err != nil {
				return err
			}
			if err := deleteRecords(tx); err != nil {
				return err
			}
			for _, entries := range values {
				for name := range names {
					delete(entries, name)
				}
			}
			return nil
		})
	} else {
		err = metadataTransaction(deleteRecords)
	}
	if err != nil {
		return ModelDeleteResult{}, err
	}
	if result.UpdatedChannels > 0 {
		InitChannelCache()
	}
	RefreshPricing()
	return result, nil
}

func GetVendorModelCounts() (map[int64]int64, error) {
	var stats []struct {
		VendorID int64
		Count    int64
	}
	if err := DB.Model(&Model{}).
		Select("vendor_id as vendor_id, count(*) as count").
		Group("vendor_id").
		Scan(&stats).Error; err != nil {
		return nil, err
	}
	m := make(map[int64]int64, len(stats))
	for _, s := range stats {
		m[s.VendorID] = s.Count
	}
	return m, nil
}

// GetEffectiveVendorModelCounts 按"定价广场如何归因模型"统计每个供应商名下的模型数，
// 保证管理页的「关联模型数」与定价页显示的是同一批模型：
//  1. 已落库的 models 记录（含前缀/后缀/包含规则命中的记录）按其 vendor_id 计数；
//  2. 渠道里可用、但没有模型元数据的模型，updatePricing 会按名称规则归因到某个默认品牌，
//     若已存在同名真实供应商则归到该真实记录 —— 只统计 models 表会把这部分全部漏掉，
//     于是出现"定价页该品牌下有一堆模型、管理页却显示 0"。
//
// 只读：不会创建或复活任何供应商记录。
func GetEffectiveVendorModelCounts() (map[int64]int64, error) {
	counts, err := GetVendorModelCounts()
	if err != nil {
		return nil, err
	}
	synthetic, err := countDefaultBrandOwnedModels()
	if err != nil {
		return nil, err
	}
	for id, n := range synthetic {
		counts[id] += n
	}
	return counts, nil
}

// countDefaultBrandOwnedModels 统计"没有模型元数据、靠名称规则归因到默认品牌"的可用模型
// 数量，按最终归属的供应商 ID 分组（真实记录优先，没有则落到保留的负 ID）。
func countDefaultBrandOwnedModels() (map[int64]int64, error) {
	abilities, err := GetAllEnableAbilityWithChannels()
	if err != nil {
		return nil, err
	}
	counts := make(map[int64]int64)
	if len(abilities) == 0 {
		return counts, nil
	}
	names := make([]string, 0, len(abilities))
	deduped := make(map[string]struct{}, len(abilities))
	for _, ability := range abilities {
		if _, ok := deduped[ability.Model]; ok {
			continue
		}
		deduped[ability.Model] = struct{}{}
		names = append(names, ability.Model)
	}
	var allMeta []Model
	if err := DB.Find(&allMeta).Error; err != nil {
		return nil, err
	}
	resolved := resolveModelMetadata(allMeta, names)
	var vendors []Vendor
	if err := DB.Find(&vendors).Error; err != nil {
		return nil, err
	}
	vendorMap := make(map[int]*Vendor, len(vendors))
	for i := range vendors {
		vendorMap[vendors[i].Id] = &vendors[i]
	}
	for _, name := range names {
		if _, ok := resolved[name]; ok {
			// 已落库的元数据已按它的 vendor_id 计过一次，不能重复计。
			continue
		}
		brand := defaultVendorNameForModel(name)
		if brand == "" {
			continue
		}
		vendorID := getDisplayVendor(brand, vendorMap)
		if vendorID == 0 {
			continue
		}
		counts[int64(vendorID)]++
	}
	return counts, nil
}

// ModelConnection describes an enabled route independently of catalog visibility or price.
type ModelConnection struct {
	AbilityWithChannel
	ChannelName string `json:"channel_name"`
}

func GetModelConnections() ([]ModelConnection, error) {
	var connections []ModelConnection
	err := DB.Table("abilities").
		Select("abilities.*, channels.type as channel_type, channels.name as channel_name").
		Joins("JOIN channels ON abilities.channel_id = channels.id").
		Where("abilities.enabled = ? AND channels.status = ?", true, common.ChannelStatusEnabled).
		Order("abilities.model, abilities.channel_id").
		Scan(&connections).Error
	return connections, err
}

func normalizeLookupValues(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}
	return normalized
}

func GetPreferredModelOwnerChannelTypes(modelNames []string, groups []string) (map[string]int, error) {
	result := make(map[string]int)
	modelNames = normalizeLookupValues(modelNames)
	if len(modelNames) == 0 {
		return result, nil
	}

	type row struct {
		Model       string
		ChannelType int
	}
	var rows []row

	query := DB.Table("abilities").
		Select("abilities.model as model, channels.type as channel_type").
		Joins("JOIN channels ON abilities.channel_id = channels.id").
		Where("abilities.model IN ? AND abilities.enabled = ? AND channels.status = ?", modelNames, true, common.ChannelStatusEnabled).
		Order("COALESCE(abilities.priority, 0) DESC").
		Order("abilities.weight DESC").
		Order("abilities.channel_id ASC")

	groups = normalizeLookupValues(groups)
	if len(groups) > 0 {
		query = query.Where("abilities."+commonGroupCol+" IN ?", groups)
	}

	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}

	for _, r := range rows {
		if _, ok := result[r.Model]; ok {
			continue
		}
		result[r.Model] = r.ChannelType
	}
	return result, nil
}

func SearchModels(keyword string, vendor string, status string, syncOfficial string, offset int, limit int) ([]*Model, int64, error) {
	var models []*Model
	db := DB.Model(&Model{})
	if keyword != "" {
		like, patternErr := likeContains(keyword)
		if patternErr != nil {
			return nil, 0, patternErr
		}
		db = db.Where("model_name LIKE ? ESCAPE '!' OR description LIKE ? ESCAPE '!' OR tags LIKE ? ESCAPE '!'", like, like, like)
	}
	if vendor != "" {
		if vid, err := strconv.Atoi(vendor); err == nil {
			db = db.Where("models.vendor_id = ?", vid)
		} else {
			vendorPattern, patternErr := likeContains(vendor)
			if patternErr != nil {
				return nil, 0, patternErr
			}
			db = db.Joins("JOIN vendors ON vendors.id = models.vendor_id").Where("vendors.name LIKE ? ESCAPE '!'", vendorPattern)
		}
	}
	if statusValue, ok := parseModelStatusFilter(status); ok {
		db = db.Where("models.status = ?", statusValue)
	}
	if syncValue, ok := parseModelSyncFilter(syncOfficial); ok {
		db = db.Where("models.sync_official = ?", syncValue)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Order("models.id DESC").Offset(offset).Limit(limit).Find(&models).Error; err != nil {
		return nil, 0, err
	}
	return models, total, nil
}

// parseModelStatusFilter maps UI/API status values to the models.status column.
// Returns ok=false when no status filter should be applied.
func parseModelStatusFilter(status string) (value int, ok bool) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "", "all":
		return 0, false
	case "enabled", "1":
		return 1, true
	case "disabled", "0":
		return 0, true
	default:
		n, err := strconv.Atoi(status)
		if err != nil {
			return 0, false
		}
		return n, true
	}
}

// parseModelSyncFilter maps UI/API sync values to the models.sync_official column.
// Returns ok=false when no sync filter should be applied.
func parseModelSyncFilter(syncOfficial string) (value int, ok bool) {
	switch strings.ToLower(strings.TrimSpace(syncOfficial)) {
	case "", "all":
		return 0, false
	case "yes", "1":
		return 1, true
	case "no", "0":
		return 0, true
	default:
		n, err := strconv.Atoi(syncOfficial)
		if err != nil {
			return 0, false
		}
		return n, true
	}
}

// BuiltinCatalogModelNames returns model names from Uter's built-in catalog
// (the `models` table populated by the metadata sync from models.dev and
// basellm). It is the channel-agnostic fallback used when an upstream cannot
// return its model list during channel creation, so operators can still see
// and select the models Uter already knows. Disabled and soft-deleted rows are
// excluded, matching the pricing catalog's visibility rule.
func BuiltinCatalogModelNames() []string {
	if DB == nil {
		return nil
	}
	var names []string
	if err := DB.Model(&Model{}).
		Where("status = ?", common.ChannelStatusEnabled).
		Pluck("model_name", &names).Error; err != nil {
		return nil
	}
	return names
}
