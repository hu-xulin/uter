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
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"
	"time"
)

// OfficialPriceDimension 是官方价必须逐维记录证据的计费维度（方案 §3.3）。
// 一个模型不能只在模型级存一个 verified=true 就认为所有维度都验证了。
type OfficialPriceDimension string

const (
	DimensionInput         OfficialPriceDimension = "input"
	DimensionOutput        OfficialPriceDimension = "output"
	DimensionCacheRead     OfficialPriceDimension = "cache_read"
	DimensionCacheWrite    OfficialPriceDimension = "cache_write"
	DimensionCacheWrite5m  OfficialPriceDimension = "cache_write_5m"
	DimensionCacheWrite1h  OfficialPriceDimension = "cache_write_1h"
	DimensionCacheWrite12h OfficialPriceDimension = "cache_write_12h"
	DimensionAudioInput    OfficialPriceDimension = "audio_input"
	DimensionAudioOutput   OfficialPriceDimension = "audio_output"
	DimensionImageInput    OfficialPriceDimension = "image_input"
	DimensionImageOutput   OfficialPriceDimension = "image_output"
	DimensionPerSecond     OfficialPriceDimension = "per_second"
	DimensionPerImage      OfficialPriceDimension = "per_image"
	DimensionPerCall       OfficialPriceDimension = "per_call"
	DimensionLongContext   OfficialPriceDimension = "long_context"
	DimensionBatch         OfficialPriceDimension = "batch"
	DimensionPriority      OfficialPriceDimension = "priority"
	DimensionUnknown       OfficialPriceDimension = "unknown"
)

// OfficialPriceCondition 是一条官方价的完整计费条件（施工单 §10.2）。
// 只传维度不足以表达同一维度下的多个档位/地区/部署/服务等级/单位，
// 条件缺失保持空字符串，绝不自动解释成某个默认条件。
type OfficialPriceCondition struct {
	Region       string `json:"region,omitempty"`
	Deployment   string `json:"deployment,omitempty"`
	ServiceTier  string `json:"service_tier,omitempty"`
	BillingUnit  string `json:"billing_unit,omitempty"`
	TierMin      string `json:"tier_min,omitempty"`
	TierMax      string `json:"tier_max,omitempty"`
	CacheTTL     string `json:"cache_ttl,omitempty"`
	ContextMode  string `json:"context_mode,omitempty"`
	BatchMode    string `json:"batch_mode,omitempty"`
	PriorityMode string `json:"priority_mode,omitempty"`
	// TimeBand 是项目已有的档位时间段标识（ChannelPricingTier.TimeBand）。
	// 它属于「档位边界」的一部分，必须参与身份，不能折叠进普通价格。
	TimeBand string `json:"time_band,omitempty"`
}

// OfficialPriceEvidence 是一条可独立追溯的官方价证据。
// 价格金额与抓取时间不得参与 EvidenceKey：它们变化时证据身份必须保持稳定。
type OfficialPriceEvidence struct {
	// EvidenceKey 由模型、维度、档位边界、单位、地区、部署、服务等级与
	// 条件键规范化生成；旧数据没有该字段，读取时必须迁移并降级。
	EvidenceKey string `json:"evidence_key,omitempty"`
	// TierKey 是档位标识（如 default / 1k / 720P）；TierMin/TierMax 是
	// 来源明示的边界，空表示来源未声明，不得臆造为 0 或无穷。
	TierKey string `json:"tier_key,omitempty"`
	TierMin string `json:"tier_min,omitempty"`
	TierMax string `json:"tier_max,omitempty"`
	// BillingUnit 是这条价格的计费单位，同一模型不同单位不能互相比较。
	BillingUnit string `json:"billing_unit"`

	ModelKey           string                 `json:"model_key"`
	Dimension          OfficialPriceDimension `json:"dimension"`
	SourceType         string                 `json:"source_type"`
	SourceURL          string                 `json:"source_url,omitempty"`
	SourceRecordID     string                 `json:"source_record_id,omitempty"`
	FetchedAt          int64                  `json:"fetched_at"`
	EffectiveFrom      int64                  `json:"effective_from,omitempty"`
	EffectiveUntil     int64                  `json:"effective_until,omitempty"`
	SourceVersion      string                 `json:"source_version,omitempty"`
	RawHash            string                 `json:"raw_hash,omitempty"`
	SourceDocumentHash string                 `json:"source_document_hash,omitempty"`
	RawCurrency        string                 `json:"raw_currency"`
	RawUnit            string                 `json:"raw_unit"`
	RawValue           string                 `json:"raw_value"`
	// FX 元数据只在原始组件明确提供时记录；不得从当前汇率配置反推历史换算。
	FXRate           float64                 `json:"fx_rate,omitempty"`
	FXSource         string                  `json:"fx_source,omitempty"`
	FXTimestamp      int64                   `json:"fx_timestamp,omitempty"`
	CurrencyInferred bool                    `json:"currency_inferred,omitempty"`
	NormalizedUSD    string                  `json:"normalized_usd"`
	Status           PriceVerificationStatus `json:"status"`
	Region           string                  `json:"region,omitempty"`
	// Deployment 是来源明示的部署标识。与 Region/ServiceTier 一样，空表示
	// 未声明；不同部署的价格不得合并。
	Deployment  string `json:"deployment,omitempty"`
	ServiceTier string `json:"service_tier,omitempty"`
	// ConditionKey 是这条价格生效的完整条件键，由 OfficialPriceCondition
	// 规范化生成（缓存 TTL / 上下文 / 批处理 / 优先级 / 时间段）。
	ConditionKey   string `json:"condition_key,omitempty"`
	RawEvidenceRef string `json:"raw_evidence_ref,omitempty"`
}

// IsPublishable 回答该证据能否作为已验证官方价发布。
// 除原有完整性门禁外，§10 要求身份完整：EvidenceKey、BillingUnit 必须存在
// 且与证据字段一致，缺身份的历史证据不能冒充可发布价格。
func (e OfficialPriceEvidence) IsPublishable() bool {
	if !e.Status.CanPublish() ||
		e.Dimension == DimensionUnknown || e.Dimension == "" ||
		strings.TrimSpace(e.SourceType) == "" ||
		strings.TrimSpace(e.NormalizedUSD) == "" ||
		strings.TrimSpace(e.RawHash) == "" ||
		strings.TrimSpace(e.EvidenceKey) == "" ||
		strings.TrimSpace(e.BillingUnit) == "" ||
		strings.TrimSpace(e.RawCurrency) == "" ||
		strings.TrimSpace(e.RawUnit) == "" ||
		strings.TrimSpace(e.RawValue) == "" ||
		(strings.TrimSpace(e.SourceURL) != "" && strings.TrimSpace(e.SourceDocumentHash) == "") ||
		(strings.TrimSpace(e.SourceURL) == "" && strings.TrimSpace(e.RawEvidenceRef) == "") {
		return false
	}
	return e.EvidenceKey == OfficialEvidenceKeyFromEvidence(e)
}

// ComputeRawHash 用原始响应内容计算 sha256 哈希，作为来源版本/可复现证据。
// 返回 hex 编码；空内容返回空串（不得伪造哈希）。
func ComputeRawHash(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// EvidenceSet 是一个模型的全部证据集合。主存储按 EvidenceKey 索引，
// 同一维度的多个档位因此不会互相覆盖（施工单 §10.1）。
type EvidenceSet struct {
	ModelKey  string                           `json:"model_key"`
	Evidence  map[string]OfficialPriceEvidence `json:"evidence"`
	UpdatedAt int64                            `json:"updated_at"`
}

// PublishableEvidenceKeys 返回所有可发布证据的稳定键。
func (s EvidenceSet) PublishableEvidenceKeys() []string {
	out := make([]string, 0, len(s.Evidence))
	for key, ev := range s.Evidence {
		if ev.IsPublishable() {
			out = append(out, key)
		}
	}
	return out
}

// PublishableDimensions 返回所有可发布维度（去重），用于兼容按维度展示的
// 旧调用方；它不替代 PublishableEvidenceKeys，不能用于判断档位是否齐全。
func (s EvidenceSet) PublishableDimensions() []OfficialPriceDimension {
	seen := make(map[OfficialPriceDimension]struct{})
	out := make([]OfficialPriceDimension, 0, len(s.Evidence))
	for _, ev := range s.Evidence {
		if !ev.IsPublishable() {
			continue
		}
		if _, ok := seen[ev.Dimension]; ok {
			continue
		}
		seen[ev.Dimension] = struct{}{}
		out = append(out, ev.Dimension)
	}
	return out
}

// NewEvidenceSet 构造一个空的证据集，避免调用方忘记初始化 map。
func NewEvidenceSet(modelKey string) EvidenceSet {
	return EvidenceSet{ModelKey: modelKey, Evidence: make(map[string]OfficialPriceEvidence), UpdatedAt: time.Now().Unix()}
}

// officialEvidenceKeyPrefix 用于区分新版身份键与旧版 Dimension 键。
// 旧键是裸维度名，绝不会带该前缀；迁移只读一次即可判定。
const officialEvidenceKeyPrefix = "ev1|"

// normalizeEvidenceKeyPart 规范化身份字段：去空白、统一大小写、把分隔符
// 替换成不会与结构分隔符冲突的字符。空字段保留位置，不填默认值。
func normalizeEvidenceKeyPart(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	v = strings.NewReplacer("|", "!", "\n", " ", "\r", " ", "\t", " ").Replace(v)
	return v
}

// OfficialEvidenceKey 生成稳定身份。字段集合固定且顺序固定；价格金额、
// 币种金额、抓取时间与来源均不参与，更新价格或切换来源不会改变身份。
func OfficialEvidenceKey(
	modelKey string,
	dimension OfficialPriceDimension,
	tierKey, tierMin, tierMax, billingUnit,
	region, deployment, serviceTier, conditionKey string,
) string {
	parts := []string{
		modelKey, string(dimension), tierKey, tierMin, tierMax,
		billingUnit, region, deployment, serviceTier, conditionKey,
	}
	for i := range parts {
		parts[i] = normalizeEvidenceKeyPart(parts[i])
	}
	return officialEvidenceKeyPrefix + strings.Join(parts, "|")
}

// OfficialEvidenceKeyFromEvidence 从证据自身字段重算身份，用于校验落库
// 证据是否被篡改、以及旧数据迁移后能否自洽。
func OfficialEvidenceKeyFromEvidence(e OfficialPriceEvidence) string {
	return OfficialEvidenceKey(e.ModelKey, e.Dimension, e.TierKey, e.TierMin, e.TierMax,
		e.BillingUnit, e.Region, e.Deployment, e.ServiceTier, e.ConditionKey)
}

// officialConditionKey 把完整条件规范化为稳定字符串。字段按固定顺序输出，
// 未声明字段不输出；未知条件值保持原样并参与身份，禁止降级为普通价格。
func officialConditionKey(c OfficialPriceCondition) string {
	parts := make([]string, 0, 8)
	if v := strings.TrimSpace(c.CacheTTL); v != "" {
		parts = append(parts, "cache_ttl="+normalizeEvidenceKeyPart(v))
	}
	if v := strings.TrimSpace(c.ContextMode); v != "" {
		parts = append(parts, "context="+normalizeEvidenceKeyPart(v))
	}
	if v := strings.TrimSpace(c.BatchMode); v != "" {
		parts = append(parts, "mode="+normalizeEvidenceKeyPart(v))
	}
	if v := strings.TrimSpace(c.PriorityMode); v != "" {
		parts = append(parts, "mode="+normalizeEvidenceKeyPart(v))
	}
	if v := strings.TrimSpace(c.TimeBand); v != "" {
		parts = append(parts, "time_band="+normalizeEvidenceKeyPart(v))
	}
	return strings.Join(parts, ",")
}

// OfficialEvidenceConditionFromEvidence 把证据还原成完整条件，供身份比对
// 与管理端追溯；未声明字段保持空，不补默认值。
func OfficialEvidenceConditionFromEvidence(e OfficialPriceEvidence) OfficialPriceCondition {
	return OfficialPriceCondition{
		Region:       e.Region,
		Deployment:   e.Deployment,
		ServiceTier:  e.ServiceTier,
		BillingUnit:  e.BillingUnit,
		TierMin:      e.TierMin,
		TierMax:      e.TierMax,
		CacheTTL:     conditionValue(e.ConditionKey, "cache_ttl="),
		ContextMode:  conditionValue(e.ConditionKey, "context="),
		BatchMode:    conditionValue(e.ConditionKey, "mode="),
		PriorityMode: "",
		TimeBand:     conditionValue(e.ConditionKey, "time_band="),
	}
}

// conditionValue 从规范化条件键中读取一个值；不存在返回空串。
func conditionValue(conditionKey, prefix string) string {
	for _, part := range strings.Split(conditionKey, ",") {
		if strings.HasPrefix(strings.TrimSpace(part), prefix) {
			return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(part), prefix))
		}
	}
	return ""
}

// OfficialEvidenceMigrationModel 是逐模型迁移对照的一行。
type OfficialEvidenceMigrationModel struct {
	ModelKey       string `json:"model_key"`
	BeforeEvidence int    `json:"before_evidence"`
	AfterEvidence  int    `json:"after_evidence"`
	Downgraded     int    `json:"downgraded"`
}

// OfficialEvidenceMigrationReport 记录迁移前后证据数量，禁止删除历史证据。
type OfficialEvidenceMigrationReport struct {
	BeforeRecords  int                              `json:"before_records"`
	AfterRecords   int                              `json:"after_records"`
	BeforeEvidence int                              `json:"before_evidence"`
	AfterEvidence  int                              `json:"after_evidence"`
	Downgraded     int                              `json:"downgraded"`
	PerModel       []OfficialEvidenceMigrationModel `json:"per_model"`
}

// MigrateOfficialEvidenceMap 把旧版 Dimension Map 转成 EvidenceKey Map。
// 旧证据的档位、单位、地区或条件无法确定时，用显式 UNKNOWN 标记参与身份，
// 并把状态降级为 NEEDS_REVIEW（维度明确）或 UNVERIFIED（维度不明）；
// 不伪造边界值、不删除任何历史记录。
func MigrateOfficialEvidenceMap(
	modelKey string,
	old map[OfficialPriceDimension]OfficialPriceEvidence,
) (map[string]OfficialPriceEvidence, OfficialEvidenceMigrationReport) {
	out := make(map[string]OfficialPriceEvidence, len(old))
	report := OfficialEvidenceMigrationReport{BeforeRecords: 1, AfterRecords: 1, BeforeEvidence: len(old), AfterEvidence: len(old)}
	byModel := make(map[string]*OfficialEvidenceMigrationModel)

	for dimension, ev := range old {
		downgraded := false
		key := string(dimension)
		if strings.HasPrefix(key, officialEvidenceKeyPrefix) {
			// 已经是新键：保持证据原样，不重复降级。
			out[key] = ev
		} else {
			if strings.TrimSpace(ev.ModelKey) == "" {
				ev.ModelKey = strings.TrimSpace(modelKey)
			}
			if strings.TrimSpace(string(ev.Dimension)) == "" && strings.TrimSpace(key) != "" {
				ev.Dimension = dimension
			}
			if strings.TrimSpace(ev.EvidenceKey) == "" {
				if strings.TrimSpace(ev.TierKey) == "" {
					ev.TierKey = "UNKNOWN"
				}
				if strings.TrimSpace(ev.BillingUnit) == "" {
					ev.BillingUnit = "UNKNOWN"
				}
				if strings.TrimSpace(ev.Region) == "" {
					ev.Region = "UNKNOWN"
				}
				if strings.TrimSpace(ev.Deployment) == "" {
					ev.Deployment = "UNKNOWN"
				}
				if strings.TrimSpace(ev.ServiceTier) == "" {
					ev.ServiceTier = "UNKNOWN"
				}
				if strings.TrimSpace(ev.ConditionKey) == "" {
					ev.ConditionKey = "unknown"
				}
				ev.EvidenceKey = OfficialEvidenceKeyFromEvidence(ev)
				if ev.Dimension == DimensionUnknown || ev.Dimension == "" {
					ev.Status = PriceVerificationUnverifiedValue
				} else {
					ev.Status = PriceVerificationNeedsReview
				}
				ev.RawEvidenceRef = strings.TrimSpace(ev.RawEvidenceRef + " legacy_evidence_identity_unknown")
				downgraded = true
			}
			newKey := ev.EvidenceKey
			if _, exists := out[newKey]; exists {
				// 历史 Map 中对同一身份的多条记录不得互相覆盖：追加可区分后缀，
				// 并强制 NEEDS_REVIEW 等待人工仲裁。
				for suffix := 2; ; suffix++ {
					candidate := newKey + "#legacy" + strconv.Itoa(suffix)
					if _, exists := out[candidate]; !exists {
						newKey = candidate
						break
					}
				}
				ev.EvidenceKey = newKey
				ev.Status = PriceVerificationNeedsReview
				ev.RawEvidenceRef = strings.TrimSpace(ev.RawEvidenceRef + " legacy_identity_ambiguous")
				downgraded = true
			}
			out[newKey] = ev
		}

		mk := strings.TrimSpace(ev.ModelKey)
		if mk == "" {
			mk = "(unknown)"
		}
		m, ok := byModel[mk]
		if !ok {
			m = &OfficialEvidenceMigrationModel{ModelKey: mk}
			byModel[mk] = m
		}
		m.BeforeEvidence++
		m.AfterEvidence++
		if downgraded {
			m.Downgraded++
			report.Downgraded++
		}
	}
	modelKeys := make([]string, 0, len(byModel))
	for key := range byModel {
		modelKeys = append(modelKeys, key)
	}
	sort.Strings(modelKeys)
	for _, key := range modelKeys {
		report.PerModel = append(report.PerModel, *byModel[key])
	}
	report.AfterEvidence = len(out)
	return out, report
}
