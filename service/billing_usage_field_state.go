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
	"strconv"
	"strings"

	"github.com/uter-ai/uter/relaykit/dto"
)

// UsageFieldState 是上游 Usage 单个字段的存在性状态（第 17 章 17.4.2）。
//
// 生产 dto.Usage 用非指针 int，无法区分"明确返回 0"与"上游没返回该字段"。
// 监测必须区分二者：MISSING 不可静默补零，否则必需维度缺失会被当成合法的 0
// 参与计费并通过核验。本类型只用于监测观察层，不改动生产结算结构。
type UsageFieldState string

const (
	UsageFieldPresent       UsageFieldState = "PRESENT"
	UsageFieldMissing       UsageFieldState = "MISSING"
	UsageFieldInvalid       UsageFieldState = "INVALID"
	UsageFieldNotApplicable UsageFieldState = "NOT_APPLICABLE"
)

// usageFieldSpec 定义一个规范化计费字段在原始 Usage JSON 中的可接受路径。
// Applicable 为空表示对所有语义适用；Required 只对列出的语义为必需。
type usageFieldSpec struct {
	Name       string
	Paths      []string
	Applicable []string
	Required   []string
}

// usageFieldSpecs 覆盖 Uter 当前已支持的 token 计费维度，路径取自 relaykit/dto Usage
// 的真实 json tag。时长/图片/视频维度在当前 Usage 中没有独立字段，交由上层模型
// 规则处理；这里对它们保持 NOT_APPLICABLE，不臆造数值。
var usageFieldSpecs = []usageFieldSpec{
	{Name: "input_tokens", Paths: []string{"input_tokens", "prompt_tokens"}, Applicable: []string{dto.BillingUsageSemanticAnthropic, dto.BillingUsageSemanticOpenAI, dto.BillingUsageSemanticGemini}, Required: []string{dto.BillingUsageSemanticAnthropic, dto.BillingUsageSemanticOpenAI, dto.BillingUsageSemanticGemini}},
	{Name: "output_tokens", Paths: []string{"output_tokens", "completion_tokens"}, Applicable: []string{dto.BillingUsageSemanticAnthropic, dto.BillingUsageSemanticOpenAI, dto.BillingUsageSemanticGemini}, Required: []string{dto.BillingUsageSemanticAnthropic, dto.BillingUsageSemanticOpenAI, dto.BillingUsageSemanticGemini}},
	{Name: "cache_read_tokens", Paths: []string{"cache_read_input_tokens", "prompt_tokens_details.cached_tokens", "prompt_tokens_details.cache_read_input_tokens"}, Applicable: []string{dto.BillingUsageSemanticAnthropic, dto.BillingUsageSemanticOpenAI}},
	{Name: "cache_write_tokens", Paths: []string{"cache_creation_input_tokens", "prompt_tokens_details.cache_write_tokens", "prompt_tokens_details.cached_creation_tokens", "prompt_tokens_details.cache_creation_input_tokens"}, Applicable: []string{dto.BillingUsageSemanticAnthropic, dto.BillingUsageSemanticOpenAI}},
	{Name: "audio_input_tokens", Paths: []string{"prompt_tokens_details.audio_tokens"}, Applicable: []string{dto.BillingUsageSemanticOpenAI}},
	{Name: "audio_output_tokens", Paths: []string{"completion_tokens_details.audio_tokens"}, Applicable: []string{dto.BillingUsageSemanticOpenAI}},
	{Name: "image_input_tokens", Paths: []string{"prompt_tokens_details.image_tokens"}, Applicable: []string{dto.BillingUsageSemanticOpenAI}},
	{Name: "image_output_tokens", Paths: []string{"completion_tokens_details.image_tokens"}, Applicable: []string{dto.BillingUsageSemanticOpenAI}},
	{Name: "reasoning_tokens", Paths: []string{"completion_tokens_details.reasoning_tokens"}, Applicable: []string{dto.BillingUsageSemanticOpenAI}},
}

// UsageFieldObservation 是单字段的观察结果。Value 只在 PRESENT 时有意义，
// 其余状态恒为 0，禁止调用方把它当作合法计数。
type UsageFieldObservation struct {
	State  UsageFieldState `json:"state"`
	Value  int64           `json:"value"`
	Path   string          `json:"path,omitempty"`
	Reason string          `json:"reason,omitempty"`
}

// UsageFieldInspection 是一次原始 Usage 的完整存在性报告。
type UsageFieldInspection struct {
	Semantic        string                           `json:"semantic"`
	Fields          map[string]UsageFieldObservation `json:"fields"`
	RequiredMissing []string                         `json:"required_missing,omitempty"`
	InvalidFields   []string                         `json:"invalid_fields,omitempty"`
	UnknownFields   []string                         `json:"unknown_fields,omitempty"`
	RawHash         string                           `json:"raw_hash"`
}

// Billable 回答这份 Usage 是否可用于计费核验：必需字段齐全且无非法字段。
// 未知字段只记录不阻断（上游扩展字段无害），但绝不静默丢弃。
func (i UsageFieldInspection) Billable() bool {
	return len(i.RequiredMissing) == 0 && len(i.InvalidFields) == 0
}

// HasField 返回规范化字段的观察结果，未定义字段返回 NOT_APPLICABLE。
func (i UsageFieldInspection) HasField(name string) UsageFieldObservation {
	if f, ok := i.Fields[name]; ok {
		return f
	}
	return UsageFieldObservation{State: UsageFieldNotApplicable}
}

// InspectUsageFields 基于上游原始 Usage JSON 判定每个计费字段的存在性。
//
// raw 为空/null/非对象时所有字段为 MISSING（而非 NOT_APPLICABLE），
// 因为这是"上游没有返回可用 Usage"，是必需维度缺失的硬阻断。
// 数字字符串一律判 INVALID：静默接受会让类型错误的上游数据混入计费。
func InspectUsageFields(raw json.RawMessage, semantic string) UsageFieldInspection {
	trimmed := bytes.TrimSpace(raw)
	semantic = strings.ToLower(strings.TrimSpace(semantic))
	if semantic == "" {
		semantic = dto.BillingUsageSemanticOpenAI
	}
	result := UsageFieldInspection{
		Semantic: semantic,
		Fields:   make(map[string]UsageFieldObservation),
		RawHash:  usageRawHash(trimmed),
	}

	var root map[string]any
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || dec.Decode(&root) != nil || root == nil {
		for _, spec := range usageFieldSpecs {
			if semanticApplies(spec, semantic) {
				result.Fields[spec.Name] = UsageFieldObservation{State: UsageFieldMissing, Reason: "usage missing or not an object"}
				if isRequired(spec, semantic) {
					result.RequiredMissing = append(result.RequiredMissing, spec.Name)
				}
			} else {
				result.Fields[spec.Name] = UsageFieldObservation{State: UsageFieldNotApplicable}
			}
		}
		return result
	}

	for _, spec := range usageFieldSpecs {
		if !semanticApplies(spec, semantic) {
			result.Fields[spec.Name] = UsageFieldObservation{State: UsageFieldNotApplicable}
			continue
		}
		obs := observeField(root, spec.Paths)
		result.Fields[spec.Name] = obs
		switch obs.State {
		case UsageFieldMissing:
			if isRequired(spec, semantic) {
				result.RequiredMissing = append(result.RequiredMissing, spec.Name)
			}
		case UsageFieldInvalid:
			result.InvalidFields = append(result.InvalidFields, spec.Name)
		}
	}

	result.UnknownFields = collectUnknownUsageFields(root)
	return result
}

func semanticApplies(spec usageFieldSpec, semantic string) bool {
	if len(spec.Applicable) == 0 {
		return true
	}
	for _, s := range spec.Applicable {
		if strings.EqualFold(s, semantic) {
			return true
		}
	}
	return false
}

func isRequired(spec usageFieldSpec, semantic string) bool {
	for _, s := range spec.Required {
		if strings.EqualFold(s, semantic) {
			return true
		}
	}
	return false
}

// observeField 按候选路径查找字段。第一条命中的路径决定结果；
// null、非数字类型、负数、超出 int64 范围一律 INVALID。
func observeField(root map[string]any, paths []string) UsageFieldObservation {
	for _, path := range paths {
		value, found := lookupJSONPath(root, path)
		if !found {
			continue
		}
		if value == nil {
			return UsageFieldObservation{State: UsageFieldInvalid, Path: path, Reason: "field is null"}
		}
		num, ok := value.(json.Number)
		if !ok {
			return UsageFieldObservation{State: UsageFieldInvalid, Path: path, Reason: fmt.Sprintf("field type %T is not a number", value)}
		}
		// 拒绝数字字符串：json.Number 只在原始 JSON 真是数字时产生；
		// 类型断言失败已覆盖字符串数字场景。
		n, err := strconv.ParseInt(num.String(), 10, 64)
		if err != nil {
			return UsageFieldObservation{State: UsageFieldInvalid, Path: path, Reason: "integer out of range or not an integer"}
		}
		if n < 0 {
			return UsageFieldObservation{State: UsageFieldInvalid, Path: path, Reason: "negative token count"}
		}
		return UsageFieldObservation{State: UsageFieldPresent, Value: n, Path: path}
	}
	return UsageFieldObservation{State: UsageFieldMissing}
}

func lookupJSONPath(root map[string]any, path string) (any, bool) {
	parts := strings.Split(path, ".")
	var current any = root
	for _, part := range parts {
		obj, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = obj[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

// collectUnknownUsageFields 记录原始 Usage 中未被规范识别的字段，避免静默吞掉。
// 只扫描根层与两个 details 子对象，覆盖当前上游实际形态。
func collectUnknownUsageFields(root map[string]any) []string {
	known := buildKnownUsagePaths()
	var unknown []string
	collect := func(obj map[string]any, prefix string) {
		for key := range obj {
			full := key
			if prefix != "" {
				full = prefix + "." + key
			}
			if !known[full] {
				unknown = append(unknown, full)
			}
		}
	}
	collect(root, "")
	for _, objKey := range []string{"prompt_tokens_details", "completion_tokens_details", "input_tokens_details", "output_tokens_details"} {
		if nested, ok := root[objKey].(map[string]any); ok {
			collect(nested, objKey)
		}
	}
	sortStrings(unknown)
	return unknown
}

func buildKnownUsagePaths() map[string]bool {
	known := map[string]bool{
		"usage_semantic": true, "usage_source": true, "billing_usage": true,
		"total_tokens": true, "prompt_cache_hit_tokens": true, "cost": true,
		"claude_cache_creation_5_m_tokens": true, "claude_cache_creation_1_h_tokens": true,
	}
	for _, spec := range usageFieldSpecs {
		for _, p := range spec.Paths {
			known[p] = true
		}
	}
	return known
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

func usageRawHash(raw []byte) string {
	// 空 Usage 也是一份需要完整性校验的原始证据：必须给出稳定摘要，
	// 不能返回空串让"没有证据"与"证据摘要缺失"混为一谈。空输入的 FNV-1a
	// 初值即为空字节串摘要，直接参与计算即可。
	// 使用轻量 FNV-1a：这是证据关联摘要而非安全摘要，密钥不在此数据中。
	var hash uint64 = 14695981039346656037
	for _, b := range raw {
		hash ^= uint64(b)
		hash *= 1099511628211
	}
	return fmt.Sprintf("%016x", hash)
}
