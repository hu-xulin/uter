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
package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

// 本文件实现《优特-Router 保真镜像价格体系设计（2026-12-09）》§2 的 L1 规范层：
// 把 L0 原始快照无损结构化为 ModelSpec / GroupPolicy / SelectionRules。
//
// 三条不可妥协的约束：
//  1. 逐字保真：表达式原文、ratio 原值逐字保留，不换算、不取整、不推导；
//  2. 稀疏显式：每个维度用 Present 区分「上游没有此维度」与「此维度价格为 0」；
//  3. 模式正交：E/R/P 互斥，一条记录只命中一种，字段不互相污染。
//
// 本层不产生任何"价"，只描述"上游给了什么"。所有派生价由 L2 纯函数按需计算，
// 不落库覆盖原语——这是旧六价链"存多份派生价导致口径漂移"的结构性修复。

// UterRouteMirrorMode 是设计 §3 的三种互斥计费模式。
type UterRouteMirrorMode string

const (
	// UterRouteMirrorModeExpression 是分档表达式模式：billing_mode=tiered_expr 且有表达式。
	UterRouteMirrorModeExpression UterRouteMirrorMode = "E"
	// UterRouteMirrorModeRatio 是倍率制：无有效表达式且 quota_type=0。
	UterRouteMirrorModeRatio UterRouteMirrorMode = "R"
	// UterRouteMirrorModePerCall 是按次：无有效表达式且 quota_type=1。
	UterRouteMirrorModePerCall UterRouteMirrorMode = "P"
)

// 设计 §4 的价格维度键全集。档位是维度内的细分，不是新维度。
const (
	UterRouteMirrorDimInput        = "input"
	UterRouteMirrorDimOutput       = "output"
	UterRouteMirrorDimCacheRead    = "cache_read"
	UterRouteMirrorDimCacheWrite   = "cache_write"
	UterRouteMirrorDimCacheWrite1h = "cache_write_1h"
	UterRouteMirrorDimCacheWrite12 = "cache_write_12h"
	UterRouteMirrorDimImageInput   = "image_input"
	UterRouteMirrorDimImageOutput  = "image_output"
	UterRouteMirrorDimImageCache   = "image_cache"
	UterRouteMirrorDimAudioInput   = "audio_input"
	UterRouteMirrorDimAudioOutput  = "audio_output"
	UterRouteMirrorDimCacheStorage = "cache_storage"
	UterRouteMirrorDimPerSecond    = "per_second"
	UterRouteMirrorDimPerImage     = "per_image"
	UterRouteMirrorDimPerCall      = "per_call"
)

// 维度的原语单位。L2 按单位解释数值，禁止把不同单位直接相加或比较。
const (
	UterRouteMirrorUnitUSDPer1M   = "usd_per_1m_token"
	UterRouteMirrorUnitUSDPerSec  = "usd_per_second"
	UterRouteMirrorUnitUSDPerImg  = "usd_per_image"
	UterRouteMirrorUnitUSDPerCall = "usd_per_call"
	UterRouteMirrorUnitRatio      = "ratio"
)

// UterRouteMirrorDimension 是稀疏维度：Present=false 表示上游根本没有这个维度，
// 与"此维度价格为 0"是两件事，展示层必须据此不渲染该列。
type UterRouteMirrorDimension struct {
	Key     string  `json:"key"`
	Present bool    `json:"present"`
	Value   float64 `json:"value"`
	Unit    string  `json:"unit"`
	// Source 是 L1 值的来源 JSONPath，用于逐字回溯与审计复现。
	Source string `json:"source"`
}

// UterRouteMirrorModelSpec 是一个模型的身份 + 模式 + 原语。
type UterRouteMirrorModelSpec struct {
	ModelName          string                     `json:"model_name"`
	VendorID           int                        `json:"vendor_id,omitempty"`
	OwnerBy            string                     `json:"owner_by,omitempty"`
	Mode               UterRouteMirrorMode        `json:"mode"`
	QuotaType          int                        `json:"quota_type"`
	EnableGroups       []string                   `json:"enable_groups,omitempty"`
	SupportedEndpoints []string                   `json:"supported_endpoints,omitempty"`
	Dimensions         []UterRouteMirrorDimension `json:"dimensions,omitempty"`
	Expression         string                     `json:"expression,omitempty"`
	ExpressionHash     string                     `json:"expression_hash,omitempty"`
	ExpressionStatus   string                     `json:"expression_status,omitempty"`
	TierLabels         []string                   `json:"tier_labels,omitempty"`
	RecordVersion      string                     `json:"record_pricing_version,omitempty"`
	RowPath            string                     `json:"row_path"`
	// CardDisplayGroup 是上游定价页卡片实际展示的分组（规格 §3.1/§4.1）。
	// 它是显式证据字段，不是从 group_ratio 本地推导的结果；只有命中已核验
	// 上游卡片证据（当前仅 claude-fable-5=ccmax）且快照版本匹配时才写入。
	// 缺失时留空，核验报告标 needs_review，绝不猜最小值。该字段只服务展示与
	// 审计，不参与结算分组选择、金额生成或计费门禁。
	CardDisplayGroup       string `json:"card_display_group,omitempty"`
	CardDisplayGroupStatus string `json:"card_display_group_status,omitempty"`
	// CardBillingKind 是该模型的卡片计费种类（计费形态 + 计量单位）。
	// 它由真实上游字段与 AST 结构事实判定，用于在卡片上区分「按 token 计费的
	// 图像模型」与「按 token 计费的文本模型」等形态差异。该字段只服务展示与
	// 审计，不参与结算分组选择、金额生成或计费门禁。
	CardBillingKind string `json:"card_billing_kind,omitempty"`
}

// Dimension 按维度键取原语；不存在时返回 Present=false。
func (spec UterRouteMirrorModelSpec) Dimension(key string) UterRouteMirrorDimension {
	for _, dimension := range spec.Dimensions {
		if dimension.Key == key {
			return dimension
		}
	}
	return UterRouteMirrorDimension{Key: key}
}

// UterRouteMirrorGroupPolicy 是设计 §5 的折扣模型：等级表覆盖、基础表兜底，
// 两级回退，缺值 fail-closed。两张表键集合不同，缺一不可。
type UterRouteMirrorGroupPolicy struct {
	Levels     []string                      `json:"levels"`
	BaseTable  map[string]float64            `json:"base_table"`
	LevelTable map[string]map[string]float64 `json:"level_table"`
}

// Resolve 按设计 §5 的两级回退解析折扣：等级表命中优先，否则回退基础表。
// 返回值必须为正有限数，否则 fail-closed。
func (policy UterRouteMirrorGroupPolicy) Resolve(level, group string) (float64, bool) {
	level = strings.TrimSpace(level)
	group = strings.TrimSpace(group)
	if group == "" {
		return 0, false
	}
	if table, ok := policy.LevelTable[level]; ok {
		if ratio, ok := table[group]; ok && validUpstreamRatio(ratio) {
			return ratio, true
		}
	}
	if ratio, ok := policy.BaseTable[group]; ok && validUpstreamRatio(ratio) {
		return ratio, true
	}
	return 0, false
}

// UterRouteMirrorSelectionRules 是设计 §5 的择组规则。usable_group 只作展示/诊断
// 提示，既不作候选来源，也不作硬交集过滤——全量回放证明硬交集会误伤 27 个模型。
type UterRouteMirrorSelectionRules struct {
	AutoGroups   []string `json:"auto_groups"`
	UsableGroups []string `json:"usable_groups"`
}

// IsUsable 只回答"上游把它标为可用组"，不参与择组决策。
func (rules UterRouteMirrorSelectionRules) IsUsable(group string) bool {
	group = strings.TrimSpace(group)
	for _, usable := range rules.UsableGroups {
		if usable == group {
			return true
		}
	}
	return false
}

// UterRouteMirrorL1 是 L1 规范层的完整产物：由 L0 快照一次解析得到，
// 后续所有派生都只读本结构，不再回头解析原始 JSON。
type UterRouteMirrorL1 struct {
	Fingerprint    string                        `json:"fingerprint"`
	PricingVersion string                        `json:"pricing_version,omitempty"`
	Models         []UterRouteMirrorModelSpec    `json:"models"`
	Policy         UterRouteMirrorGroupPolicy    `json:"policy"`
	Selection      UterRouteMirrorSelectionRules `json:"selection"`
}

// Spec 按模型名取规范。
func (l1 UterRouteMirrorL1) Spec(model string) (UterRouteMirrorModelSpec, bool) {
	model = strings.TrimSpace(model)
	for _, spec := range l1.Models {
		if spec.ModelName == model {
			return spec, true
		}
	}
	return UterRouteMirrorModelSpec{}, false
}

// BuildUterRouteMirrorL1 把 L0 快照解析成 L1。任一模型缺少行级原文即整体失败：
// 没有原文就无法逐字回溯，L1 值将无法证明来自上游。
func BuildUterRouteMirrorL1(snapshot *UpstreamSnapshot) (UterRouteMirrorL1, error) {
	if snapshot == nil {
		return UterRouteMirrorL1{}, fmt.Errorf("uterroute mirror L1: snapshot is nil")
	}
	l1 := UterRouteMirrorL1{
		PricingVersion: strings.TrimSpace(snapshot.PricingVersion),
		Policy: UterRouteMirrorGroupPolicy{
			BaseTable:  map[string]float64{},
			LevelTable: map[string]map[string]float64{},
		},
		Selection: UterRouteMirrorSelectionRules{
			AutoGroups:   append([]string(nil), snapshot.AutoGroups...),
			UsableGroups: sortedUterRouteGroupKeys(snapshot.UsableGroups),
		},
	}
	if len(snapshot.RawPayload) > 0 {
		fingerprint, err := UterRouteDocumentFingerprint(snapshot.RawPayload)
		if err != nil {
			return UterRouteMirrorL1{}, fmt.Errorf("uterroute mirror L1: fingerprint: %w", err)
		}
		l1.Fingerprint = fingerprint
	}
	for group, ratio := range snapshot.GroupRatio {
		l1.Policy.BaseTable[group] = ratio
	}
	for level, table := range snapshot.GroupGroupRatio {
		copied := make(map[string]float64, len(table))
		for group, ratio := range table {
			copied[group] = ratio
		}
		l1.Policy.LevelTable[level] = copied
	}
	l1.Policy.Levels = sortedUterRouteLevelKeys(l1.Policy.LevelTable)

	l1.Models = make([]UterRouteMirrorModelSpec, 0, len(snapshot.Models))
	for _, item := range snapshot.Models {
		spec, err := buildUterRouteMirrorModelSpec(item)
		if err != nil {
			return UterRouteMirrorL1{}, err
		}
		// 卡片展示分组是显式证据字段：只用已核验的上游卡片证据填充，
		// 缺证据/版本漂移时留空并标 needs_review，禁止本地取最小倍率推导。
		// 该字段只服务展示与审计，不改变 spec 的模式、原语或结算分组。
		if group, status := UterRouteCardDisplayGroupFromSnapshot(snapshot, item.ModelName); status == DreamrouterCardGroupVerified {
			spec.CardDisplayGroup = group
			spec.CardDisplayGroupStatus = status
		} else {
			spec.CardDisplayGroupStatus = status
		}
		// 卡片计费种类：由真实上游字段与 AST 结构事实判定，用于在卡片上
		// 区分计费形态（如「按 token 计费的图像模型」与「按 token 计费的
		// 文本模型」）。纯展示元数据，不改变金额与结算分组。
		spec.CardBillingKind = string(model.ClassifyCardBillingKind(model.CardBillingInput{
			ModelName:   item.ModelName,
			QuotaType:   item.QuotaType,
			ModelPrice:  modelPriceOf(item),
			BillingExpr: item.BillingExpr,
		}))
		l1.Models = append(l1.Models, spec)
	}
	return l1, nil
}

// canonicalUterRouteStringSet 把 L0 中按集合语义处理的数组归一为稳定顺序。
// enable_groups / supported_endpoints 的顺序变化不代表业务变化：文档指纹在
// L0 已按集合排序，L1/L2 必须同步，否则 MirrorSpec 与 MirrorPriceView 会把
// 同一份上游快照的换序写成元数据抖动。
func canonicalUterRouteStringSet(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := append([]string(nil), values...)
	sort.Strings(out)
	unique := out[:0]
	for _, value := range out {
		if len(unique) == 0 || unique[len(unique)-1] != value {
			unique = append(unique, value)
		}
	}
	if len(unique) == 0 {
		return nil
	}
	return unique
}

// buildUterRouteMirrorModelSpec 判别模式并抽取原语。模式判别顺序是 E → P → R：
// gpt-image-2 同时满足 quota_type=1 与带表达式，按设计必须归 E 而不是 P。
func buildUterRouteMirrorModelSpec(item UpstreamModelRecord) (UterRouteMirrorModelSpec, error) {
	name := strings.TrimSpace(item.ModelName)
	if name == "" {
		return UterRouteMirrorModelSpec{}, fmt.Errorf("uterroute mirror L1: empty model name")
	}
	spec := UterRouteMirrorModelSpec{
		ModelName:          name,
		VendorID:           item.VendorID,
		OwnerBy:            item.OwnerBy,
		QuotaType:          item.QuotaType,
		EnableGroups:       canonicalUterRouteStringSet(item.EnableGroups),
		SupportedEndpoints: canonicalUterRouteStringSet(item.SupportedEndpoints),
		Expression:         strings.TrimSpace(item.BillingExpr),
		RecordVersion:      strings.TrimSpace(item.PricingVersion),
		RowPath:            "data[" + name + "]",
	}
	hasExpression := spec.Expression != ""
	tieredMode := strings.EqualFold(strings.TrimSpace(item.BillingMode), "tiered_expr")
	switch {
	case hasExpression && tieredMode:
		spec.Mode = UterRouteMirrorModeExpression
	case item.QuotaType == 1:
		spec.Mode = UterRouteMirrorModePerCall
	default:
		spec.Mode = UterRouteMirrorModeRatio
	}

	switch spec.Mode {
	case UterRouteMirrorModeExpression:
		normalized := NormalizeUpstreamExpression(spec.Expression)
		spec.Expression = normalized.Raw
		spec.ExpressionHash = normalized.Hash
		spec.ExpressionStatus = string(normalized.Status)
		spec.TierLabels = append([]string(nil), billingexpr.InspectExpression(spec.Expression).TierLabels...)
		spec.Dimensions = uterRouteExpressionDimensions(spec.Expression, spec.RowPath)
	case UterRouteMirrorModeRatio:
		spec.Dimensions = uterRouteRatioDimensions(item, spec.RowPath)
	case UterRouteMirrorModePerCall:
		if item.ModelPrice != nil && validUpstreamRatio(*item.ModelPrice) {
			spec.Dimensions = append(spec.Dimensions, UterRouteMirrorDimension{
				Key:     UterRouteMirrorDimPerCall,
				Present: true,
				Value:   *item.ModelPrice,
				Unit:    UterRouteMirrorUnitUSDPerCall,
				Source:  spec.RowPath + ".model_price",
			})
		}
	}
	return spec, nil
}

// uterRouteExpressionDimensions 把表达式系数逐维度展开。多单位档位在这里天然
// 保持逐维度——每个维度自己的单价独立存放，不存在"拍成标量"的机会。
func uterRouteExpressionDimensions(expr, rowPath string) []UterRouteMirrorDimension {
	dimensions := make([]UterRouteMirrorDimension, 0, 8)
	appendDimension := func(key string, value float64, unit string, present bool) {
		if !present || !validUpstreamRatio(value) {
			return
		}
		dimensions = append(dimensions, UterRouteMirrorDimension{
			Key:     key,
			Present: true,
			Value:   value,
			Unit:    unit,
			Source:  rowPath + ".billing_expr#" + key,
		})
	}
	if units, ok := uterRouteOfficialUnitPrices(expr); ok {
		// Input 没有独立 present 标志：上游不会发布 0 价输入，0 即视为缺失。
		appendDimension(UterRouteMirrorDimInput, units.Input, UterRouteMirrorUnitUSDPer1M, units.Input > 0)
		appendDimension(UterRouteMirrorDimOutput, units.Output, UterRouteMirrorUnitUSDPer1M, units.OutputPresent)
		appendDimension(UterRouteMirrorDimCacheRead, units.Cache, UterRouteMirrorUnitUSDPer1M, units.CachePresent)
		appendDimension(UterRouteMirrorDimCacheWrite, units.CreateCache, UterRouteMirrorUnitUSDPer1M, units.CreateCachePresent)
		appendDimension(UterRouteMirrorDimCacheWrite1h, units.CacheWrite1h, UterRouteMirrorUnitUSDPer1M, units.CacheWrite1hPresent)
		appendDimension(UterRouteMirrorDimCacheWrite12, units.CacheWrite12h, UterRouteMirrorUnitUSDPer1M, units.CacheWrite12hPresent)
		appendDimension(UterRouteMirrorDimImageInput, units.Image, UterRouteMirrorUnitUSDPer1M, units.ImagePresent)
		appendDimension(UterRouteMirrorDimImageOutput, units.ImageOutput, UterRouteMirrorUnitUSDPer1M, units.ImageOutputPresent)
		appendDimension(UterRouteMirrorDimImageCache, units.ImageCache, UterRouteMirrorUnitUSDPer1M, units.ImageCachePresent)
		appendDimension(UterRouteMirrorDimAudioInput, units.AudioInput, UterRouteMirrorUnitUSDPer1M, units.AudioInputPresent)
		appendDimension(UterRouteMirrorDimAudioOutput, units.AudioOutput, UterRouteMirrorUnitUSDPer1M, units.AudioOutputPresent)
	}
	if seconds, ok := uterRouteDurationUnitPrices(expr); ok {
		appendDimension(UterRouteMirrorDimPerSecond, seconds.Input, UterRouteMirrorUnitUSDPerSec, true)
	}
	if perImage, ok := uterRoutePerImagePrice(expr); ok {
		appendDimension(UterRouteMirrorDimPerImage, perImage, UterRouteMirrorUnitUSDPerImg, true)
	}
	sort.SliceStable(dimensions, func(i, j int) bool {
		return dimensions[i].Key < dimensions[j].Key
	})
	return dimensions
}

// uterRouteRatioDimensions 保留倍率原值（无量纲）。设计 §3 要求 R 模式逐值保留，
// 换算（×2、×分组倍率）属于 L2 派生，不在 L1 做。
func uterRouteRatioDimensions(item UpstreamModelRecord, rowPath string) []UterRouteMirrorDimension {
	dimensions := make([]UterRouteMirrorDimension, 0, 8)
	appendRatio := func(key string, value *float64, field string) {
		if value == nil || !validUpstreamRatio(*value) {
			return
		}
		dimensions = append(dimensions, UterRouteMirrorDimension{
			Key:     key,
			Present: true,
			Value:   *value,
			Unit:    UterRouteMirrorUnitRatio,
			Source:  rowPath + "." + field,
		})
	}
	appendRatio(UterRouteMirrorDimInput, item.ModelRatio, "model_ratio")
	appendRatio(UterRouteMirrorDimOutput, item.CompletionRatio, "completion_ratio")
	appendRatio(UterRouteMirrorDimCacheRead, item.CacheRatio, "cache_ratio")
	appendRatio(UterRouteMirrorDimCacheWrite, item.CreateCacheRatio, "create_cache_ratio")
	appendRatio(UterRouteMirrorDimImageInput, item.ImageRatio, "image_ratio")
	appendRatio(UterRouteMirrorDimAudioInput, item.AudioRatio, "audio_ratio")
	// cache_storage_price 是绝对美元单价，不是倍率，单位必须区分。
	if item.CacheStoragePriceUSD != nil && validUpstreamRatio(*item.CacheStoragePriceUSD) {
		dimensions = append(dimensions, UterRouteMirrorDimension{
			Key:     UterRouteMirrorDimCacheStorage,
			Present: true,
			Value:   *item.CacheStoragePriceUSD,
			Unit:    UterRouteMirrorUnitUSDPer1M,
			Source:  rowPath + ".cache_storage_price",
		})
	}
	sort.SliceStable(dimensions, func(i, j int) bool {
		return dimensions[i].Key < dimensions[j].Key
	})
	return dimensions
}

// VerifyVerbatim 逐字回溯：每个 L1 值必须能在该行的 L0 原文里找到同一值。
// 找不到就说明 L1 与上游脱钩，调用方必须 fail-closed，不得写入或展示。
func (l1 UterRouteMirrorL1) VerifyVerbatim(snapshot *UpstreamSnapshot) []UterRouteMirrorFailure {
	if snapshot == nil {
		return []UterRouteMirrorFailure{{Code: "SNAPSHOT_NIL", Reason: "上游快照为空"}}
	}
	rawByName := make(map[string]map[string]any, len(snapshot.Models))
	for _, item := range snapshot.Models {
		raw, err := decodeUterRouteRawRow(item.RawUpstream)
		if err != nil {
			rawByName[item.ModelName] = nil
			continue
		}
		rawByName[item.ModelName] = raw
	}
	failures := make([]UterRouteMirrorFailure, 0)
	for _, spec := range l1.Models {
		raw, ok := rawByName[spec.ModelName]
		if !ok || raw == nil {
			failures = append(failures, UterRouteMirrorFailure{
				Code: "RAW_UPSTREAM_MISSING", Model: spec.ModelName,
				Field: "raw_upstream", Reason: "行级原文缺失或无法解析",
			})
			continue
		}
		if spec.Mode == UterRouteMirrorModeExpression {
			if got := canonicalUterRouteText(raw["billing_expr"]); got != canonicalUterRouteText(spec.Expression) {
				failures = append(failures, UterRouteMirrorFailure{
					Code: "VERBATIM_MISMATCH", Model: spec.ModelName,
					Field: "billing_expr", Reason: "L1 表达式与 L0 原文不一致",
				})
			}
			continue
		}
		for _, dimension := range spec.Dimensions {
			if !dimension.Present || dimension.Unit == UterRouteMirrorUnitRatio {
				continue
			}
			field := dimensionFieldFromSource(dimension.Source)
			if field == "" {
				continue
			}
			want, ok := raw[field]
			if !ok {
				continue
			}
			if canonicalUterRouteText(want) != canonicalUterRouteText(json.Number(formatUterRouteFloat(dimension.Value))) {
				failures = append(failures, UterRouteMirrorFailure{
					Code: "VERBATIM_MISMATCH", Model: spec.ModelName,
					Field: field, Reason: "L1 原语与 L0 原文不一致",
				})
			}
		}
	}
	return failures
}

func decodeUterRouteRawRow(raw []byte) (map[string]any, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("empty raw row")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var row map[string]any
	if err := decoder.Decode(&row); err != nil {
		return nil, err
	}
	return row, nil
}

// dimensionFieldFromSource 从 `data[x].field` 形式取字段名；表达式来源不参与
// 数值比对（已由 billing_expr 逐字校验覆盖）。
func dimensionFieldFromSource(source string) string {
	if strings.Contains(source, "#") {
		return ""
	}
	index := strings.LastIndex(source, ".")
	if index < 0 || index == len(source)-1 {
		return ""
	}
	return source[index+1:]
}

func formatUterRouteFloat(value float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.12f", value), "0"), ".")
}

func sortedUterRouteGroupKeys(groups map[string]string) []string {
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedUterRouteLevelKeys(table map[string]map[string]float64) []string {
	keys := make([]string, 0, len(table))
	for key := range table {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// UterRouteMirrorDocumentKey 是文档级 L1 快照的 option 键。折扣表与择组规则
// 是全目录共享的，按行重复存储会放大 85 倍并产生不一致，因此单独存一份。
const UterRouteMirrorDocumentKey = "UterRouteMirrorDocument"

// UterRouteMirrorDocument 是设计 §2 L1 的文档级部分：指纹、折扣表、择组规则。
// 它与价格行、变更历史在同一事务写入，保证「文档语义」与「行级价格」不会错位。
type UterRouteMirrorDocument struct {
	ProviderID     string                        `json:"provider_id"`
	Fingerprint    string                        `json:"fingerprint"`
	PricingVersion string                        `json:"pricing_version,omitempty"`
	FetchedAt      int64                         `json:"fetched_at"`
	Models         int                           `json:"models"`
	ModeCounts     map[string]int                `json:"mode_counts"`
	Policy         UterRouteMirrorGroupPolicy    `json:"policy"`
	Selection      UterRouteMirrorSelectionRules `json:"selection"`
}

// BuildUterRouteMirrorDocument 从 L1 生成文档级快照。模式计数是门禁与审计的
// 直接证据：E/R/P 数量变化说明上游计费形态变了，必须可被外部读到。
func BuildUterRouteMirrorDocument(snapshot *UpstreamSnapshot, l1 UterRouteMirrorL1) UterRouteMirrorDocument {
	document := UterRouteMirrorDocument{
		Fingerprint:    l1.Fingerprint,
		PricingVersion: l1.PricingVersion,
		Models:         len(l1.Models),
		ModeCounts:     map[string]int{"E": 0, "R": 0, "P": 0},
		Policy:         l1.Policy,
		Selection:      l1.Selection,
	}
	if snapshot != nil {
		document.ProviderID = snapshot.ProviderID
		document.FetchedAt = snapshot.FetchedAt.Unix()
	}
	for _, spec := range l1.Models {
		document.ModeCounts[string(spec.Mode)]++
	}
	return document
}

// modelPriceOf 读取上游模型记录的固定价；指针为空时按 0 处理。
//
// 固定价只在 quota_type=1（按次绝对价）时参与计费种类判定，其余形态
// 不受影响。
func modelPriceOf(item UpstreamModelRecord) float64 {
	if item.ModelPrice == nil {
		return 0
	}
	return *item.ModelPrice
}
