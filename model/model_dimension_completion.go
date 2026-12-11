package model

import (
	"strings"

	"github.com/uter-ai/uter/common"

	"gorm.io/gorm"
)

// 维度补全来源。价格字段刻意不在本文件出现：价格真值走 B1 的上游表达式
// 解析链路（card_original_tiers / channel prices），本链路只补模型资料维度。
const (
	DimensionSourceInternal = "internal_catalog"
	DimensionSourceBuiltin  = "builtin_catalog"
	DimensionSourceUpstream = "upstream_raw"
	DimensionSourceOfficial = "official_catalog"
	DimensionSourceLLM      = "llm_text"
)

// DimensionCompletableFields 是允许自动补全的元数据字段白名单。
//
// 它与 MetadataSyncFields 刻意不同：不包含 vendor / name_rule / status，
// 因为这些是运营的归属与可见性决策；也不包含任何价格字段，因为价格只能
// 从渠道真值表达式与官方价证据链路读取，禁止由模型资料推导。
var DimensionCompletableFields = []string{
	"description", "icon", "tags", "endpoints",
	"context_length", "max_output_tokens", "knowledge_cutoff", "release_date",
	"input_modalities", "output_modalities",
}

// DimensionCandidate 是一条带有来源与 URL 的维度候选值。
type DimensionCandidate struct {
	ModelName string         `json:"model_name"`
	Source    string         `json:"source"`
	URL       string         `json:"url,omitempty"`
	Values    MetadataValues `json:"values"`
}

// DimensionCompletionResult 报告本轮真正写入的补全。
type DimensionCompletionResult struct {
	Considered []string            `json:"considered"`
	Updated    []string            `json:"updated"`
	Sources    map[string][]string `json:"sources,omitempty"`
}

// ModelDimensionFillAudit 持久化每条自动补全的来源，便于事后审计。
type ModelDimensionFillAudit struct {
	ID          int    `json:"id" gorm:"primaryKey"`
	ModelName   string `json:"model_name" gorm:"size:128;index"`
	Source      string `json:"source" gorm:"size:64"`
	URL         string `json:"url" gorm:"type:text"`
	Fields      string `json:"fields" gorm:"type:text"`
	Description string `json:"description,omitempty" gorm:"type:text"`
	CreatedTime int64  `json:"created_time" gorm:"bigint;index"`
}

func (ModelDimensionFillAudit) TableName() string {
	return "model_dimension_fill_audit"
}

// MergeDimensionCandidates 按候选顺序把非空字段并入一份结果；先到先得，
// 后到的候选不得覆盖先前来源给出的值。
//
// LLM 候选只允许写 description，杜绝「模型顺手写了一个规格数字」进入库。
func MergeDimensionCandidates(local *Model, candidates []DimensionCandidate) (MetadataValues, map[string]string) {
	merged := MetadataValues{}
	sources := make(map[string]string)
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate.ModelName) == "" || local == nil || candidate.ModelName != local.ModelName {
			continue
		}
		fill := func(field string, target *string, value string) {
			if *target != "" || strings.TrimSpace(value) == "" {
				return
			}
			*target = strings.TrimSpace(value)
			sources[field] = candidate.Source
		}
		fillInt := func(field string, target *int, value int) {
			if *target != 0 || value == 0 {
				return
			}
			*target = value
			sources[field] = candidate.Source
		}

		fill("description", &merged.Description, candidate.Values.Description)
		if candidate.Source == DimensionSourceLLM {
			// LLM 只允许补描述文本。规格、图标、端点一律忽略。
			continue
		}
		fill("icon", &merged.Icon, candidate.Values.Icon)
		fill("tags", &merged.Tags, candidate.Values.Tags)
		fill("endpoints", &merged.Endpoints, candidate.Values.Endpoints)
		fillInt("context_length", &merged.ContextLength, candidate.Values.ContextLength)
		fillInt("max_output_tokens", &merged.MaxOutputTokens, candidate.Values.MaxOutputTokens)
		fill("knowledge_cutoff", &merged.KnowledgeCutoff, candidate.Values.KnowledgeCutoff)
		fill("release_date", &merged.ReleaseDate, candidate.Values.ReleaseDate)
		fill("input_modalities", &merged.InputModalities, candidate.Values.InputModalities)
		fill("output_modalities", &merged.OutputModalities, candidate.Values.OutputModalities)
	}
	return merged, sources
}

// ApplyDimensionCompletions 把补全候选落到 models 表：只写空白字段、不改
// 运营已有资料、不碰价格，并为每条写入留下来源审计记录。
func ApplyDimensionCompletions(candidates map[string][]DimensionCandidate) (*DimensionCompletionResult, error) {
	result := &DimensionCompletionResult{
		Considered: make([]string, 0, len(candidates)),
		Updated:    []string{},
		Sources:    make(map[string][]string),
	}
	if len(candidates) == 0 {
		return result, nil
	}
	locals, vendorPtrs, err := GetMetadataSyncState(DB)
	if err != nil {
		return nil, err
	}
	vendors := make(map[string]Vendor, len(vendorPtrs))
	for name, vendor := range vendorPtrs {
		if vendor != nil {
			vendors[name] = *vendor
		}
	}

	updates := make([]MetadataSyncUpdate, 0, len(candidates))
	localized := make(map[string]map[string]string)
	audits := make([]ModelDimensionFillAudit, 0, len(candidates))

	for name, list := range candidates {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		result.Considered = append(result.Considered, name)
		local := locals[name]
		if local == nil || local.SyncOfficial == 0 {
			continue
		}
		merged, sources := MergeDimensionCandidates(local, list)
		fields := metadataFieldsToFill(local, nil, merged, vendors)
		fields = filterDimensionFields(fields)
		if len(fields) == 0 {
			continue
		}
		updates = append(updates, MetadataSyncUpdate{
			MetadataSyncSelection: MetadataSyncSelection{
				ModelName:     name,
				RecordVersion: MetadataRecordVersion(local, nil, nil),
				Create:        false,
				Fields:        fields,
			},
			Values: merged,
		})

		if text := strings.TrimSpace(merged.Description); text != "" {
			locale := detectDescriptionLocale(text)
			if local.Descriptions.Resolve(locale) == "" {
				localized[name] = map[string]string{locale: text}
			}
		}

		encoded, _ := common.Marshal(fields)
		primary := sources[fields[0]]
		if primary == "" {
			primary = DimensionSourceInternal
		}
		sourceURL := ""
		for _, candidate := range list {
			if candidate.Source != primary {
				continue
			}
			sourceURL = candidate.URL
			break
		}
		audits = append(audits, ModelDimensionFillAudit{
			ModelName:   name,
			Source:      primary,
			URL:         sourceURL,
			Fields:      string(encoded),
			Description: strings.TrimSpace(merged.Description),
			CreatedTime: common.GetTimestamp(),
		})
		for _, field := range fields {
			result.Sources[name] = append(result.Sources[name], field+"="+sources[field])
		}
	}

	if len(updates) == 0 {
		return result, nil
	}
	if _, err := ApplyMetadataSync(updates, vendors); err != nil {
		return nil, err
	}
	if len(localized) > 0 {
		if _, err := FillLocalizedDescriptions(localized); err != nil {
			return nil, err
		}
		// ApplyMetadataSync 已刷新过一次缓存，但那次发生在多语副本写入之前；
		// 不刷新会让定价页在下一分钟仍拿到旧描述。
		RefreshPricing()
	}
	// 审计写入失败不应回滚已经成功补全的资料，但必须向调用方暴露，避免
	// 「资料补了、来源丢了」被误认为完全成功。
	if err := metadataTransaction(func(tx *gorm.DB) error {
		for i := range audits {
			if err := tx.Create(&audits[i]).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return result, err
	}
	for _, update := range updates {
		result.Updated = append(result.Updated, update.ModelName)
	}
	return result, nil
}

func filterDimensionFields(fields []string) []string {
	allowed := make(map[string]struct{}, len(DimensionCompletableFields))
	for _, field := range DimensionCompletableFields {
		allowed[field] = struct{}{}
	}
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if _, ok := allowed[field]; ok {
			out = append(out, field)
		}
	}
	return out
}
