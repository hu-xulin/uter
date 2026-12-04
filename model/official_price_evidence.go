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

// OfficialPriceEvidence 是单个维度的官方价证据记录。
// 字段对应方案 §3.3 的 15 项要求：模型标识、来源类型/URL/记录ID、抓取时间、
// 生效/失效时间、来源版本/内容哈希、原始币种/单位/价格、标准化价格、
// 验证状态、地区、服务等级、原始响应引用。
type OfficialPriceEvidence struct {
	ModelKey       string                  `json:"model_key"`
	Dimension      OfficialPriceDimension  `json:"dimension"`
	SourceType     string                  `json:"source_type"`
	SourceURL      string                  `json:"source_url,omitempty"`
	SourceRecordID string                  `json:"source_record_id,omitempty"`
	FetchedAt      int64                   `json:"fetched_at"`
	EffectiveFrom  int64                   `json:"effective_from,omitempty"`
	EffectiveUntil int64                   `json:"effective_until,omitempty"`
	SourceVersion  string                  `json:"source_version,omitempty"`
	RawHash        string                  `json:"raw_hash,omitempty"`
	RawCurrency    string                  `json:"raw_currency"`
	RawUnit        string                  `json:"raw_unit"`
	RawValue       string                  `json:"raw_value"`
	NormalizedUSD  string                  `json:"normalized_usd"`
	Status         PriceVerificationStatus `json:"status"`
	Region         string                  `json:"region,omitempty"`
	ServiceTier    string                  `json:"service_tier,omitempty"`
	// ConditionKey 是这条价格生效的附加条件（缓存 TTL、长上下文阈值、
	// 批处理/优先级模式）。方案 §3.4 要求条件不同的价格不可直接比较。
	ConditionKey   string `json:"condition_key,omitempty"`
	RawEvidenceRef string `json:"raw_evidence_ref,omitempty"`
}

// IsPublishable 回答该维度证据能否作为已验证官方价发布。
// 必须同时满足：状态 VERIFIED、维度明确、有来源、有标准化值、有内容哈希。
func (e OfficialPriceEvidence) IsPublishable() bool {
	return e.Status.CanPublish() &&
		e.Dimension != DimensionUnknown && e.Dimension != "" &&
		strings.TrimSpace(e.SourceType) != "" &&
		strings.TrimSpace(e.NormalizedUSD) != "" &&
		strings.TrimSpace(e.RawHash) != ""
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

// EvidenceSet 是一个模型的全部维度证据集合。
type EvidenceSet struct {
	ModelKey  string                                           `json:"model_key"`
	Evidence  map[OfficialPriceDimension]OfficialPriceEvidence `json:"evidence"`
	UpdatedAt int64                                            `json:"updated_at"`
}

// PublishableDimensions 返回所有可以作为已验证官方价发布的维度。
func (s EvidenceSet) PublishableDimensions() []OfficialPriceDimension {
	out := make([]OfficialPriceDimension, 0, len(s.Evidence))
	for dim, ev := range s.Evidence {
		if ev.IsPublishable() {
			out = append(out, dim)
		}
	}
	return out
}

// NewEvidenceSet 构造一个空的证据集，避免调用方忘记初始化 map。
func NewEvidenceSet(modelKey string) EvidenceSet {
	return EvidenceSet{ModelKey: modelKey, Evidence: make(map[OfficialPriceDimension]OfficialPriceEvidence), UpdatedAt: time.Now().Unix()}
}
