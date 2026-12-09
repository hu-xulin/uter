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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// 本文件实现《优特-Router 保真镜像价格体系设计（2026-12-09）》§2 / §9.3 的
// L0 规范化：指纹只由规范化后的完整响应计算，pricing_version 只作展示元数据。
// 禁止把原始字节直接当指纹输入（key 顺序、空白、data 数组重排都会造成伪变更）。

var uterRouteStableSetArrays = map[string]bool{
	"enable_groups":            true,
	"auto_groups":              true,
	"supported_endpoint_types": true,
}

// canonicalUterRouteValue 递归规范化一个已用 UseNumber 解码的上游文档。
func canonicalUterRouteValue(value any, key string) any {
	switch typed := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for name, item := range typed {
			out[name] = canonicalUterRouteValue(item, name)
		}
		return out
	case []any:
		items := make([]any, len(typed))
		for i, item := range typed {
			items[i] = canonicalUterRouteValue(item, key)
		}
		switch {
		case key == "data":
			sort.SliceStable(items, func(i, j int) bool {
				return canonicalUterRouteIdentity(items[i]) < canonicalUterRouteIdentity(items[j])
			})
		case uterRouteStableSetArrays[key]:
			stringsOnly := make([]string, 0, len(items))
			for _, item := range items {
				if text, ok := item.(string); ok {
					stringsOnly = append(stringsOnly, text)
				}
			}
			sort.Strings(stringsOnly)
			unique := stringsOnly[:0]
			for _, text := range stringsOnly {
				if len(unique) == 0 || unique[len(unique)-1] != text {
					unique = append(unique, text)
				}
			}
			out := make([]any, len(unique))
			for i, text := range unique {
				out[i] = text
			}
			return out
		}
		return items
	default:
		return value
	}
}

// canonicalUterRouteIdentity 以 model_name 为主键、内容摘要为次键稳定 data 数组。
func canonicalUterRouteIdentity(value any) string {
	object, ok := value.(map[string]any)
	if !ok {
		return canonicalUterRouteText(value)
	}
	name, _ := object["model_name"].(string)
	return name + "\x00" + canonicalUterRouteText(object)
}

func canonicalUterRouteText(value any) string {
	var buf bytes.Buffer
	if err := writeUterRouteCanonical(&buf, value); err != nil {
		return fmt.Sprint(value)
	}
	return buf.String()
}

// writeUterRouteCanonical 是显式 canonical encoder：递归排序 key、去无意义空白、
// json.Number 保留原始字面量。encoding/json 仅用于字符串/键的转义。
func writeUterRouteCanonical(buf *bytes.Buffer, value any) error {
	switch typed := value.(type) {
	case nil:
		buf.WriteString("null")
	case json.Number:
		buf.WriteString(typed.String())
	case bool:
		if typed {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case string:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return err
		}
		buf.Write(encoded)
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		buf.WriteByte('{')
		for i, key := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			encodedKey, err := json.Marshal(key)
			if err != nil {
				return err
			}
			buf.Write(encodedKey)
			buf.WriteByte(':')
			if err := writeUterRouteCanonical(buf, typed[key]); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	case []any:
		buf.WriteByte('[')
		for i, item := range typed {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := writeUterRouteCanonical(buf, item); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	default:
		return fmt.Errorf("unsupported canonical JSON value %T", value)
	}
	return nil
}

// canonicalUterRouteDocument 返回规范化后的完整响应字节；只用于指纹与结构 diff。
func canonicalUterRouteDocument(raw []byte) ([]byte, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("uterroute pricing document is empty")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var document any
	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf("decode uterroute pricing document: %w", err)
	}
	if _, err := decoder.Token(); err == nil {
		return nil, fmt.Errorf("uterroute pricing document has trailing content")
	}
	canonical := canonicalUterRouteValue(document, "")
	var buf bytes.Buffer
	if err := writeUterRouteCanonical(&buf, canonical); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// UterRouteDocumentFingerprint 是变更判同的唯一来源：sha256(规范化完整响应)。
func UterRouteDocumentFingerprint(raw []byte) (string, error) {
	canonical, err := canonicalUterRouteDocument(raw)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}

// flattenUterRouteDocument 把规范化文档展开为 path -> canonical value 的平面表，
// 供结构 diff 使用。data[] 按 model_name 对齐，集合数组已稳定化，未知字段自然出现。
func flattenUterRouteDocument(raw []byte) (map[string]string, error) {
	canonical, err := canonicalUterRouteDocument(raw)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(canonical))
	decoder.UseNumber()
	var document any
	if err := decoder.Decode(&document); err != nil {
		return nil, err
	}
	out := map[string]string{}
	flattenUterRouteValue(document, "", out)
	return out, nil
}

func flattenUterRouteValue(value any, path string, out map[string]string) {
	switch typed := value.(type) {
	case map[string]any:
		if len(typed) == 0 {
			if path != "" {
				out[path] = "{}"
			}
			return
		}
		for key, item := range typed {
			child := key
			if path != "" {
				child = path + "." + key
			}
			flattenUterRouteValue(item, child, out)
		}
	case []any:
		if len(typed) == 0 {
			if path != "" {
				out[path] = "[]"
			}
			return
		}
		for i, item := range typed {
			child := fmt.Sprintf("%s[%d]", path, i)
			if path == "data" {
				if object, ok := item.(map[string]any); ok {
					if name, ok := object["model_name"].(string); ok && strings.TrimSpace(name) != "" {
						child = "data[" + name + "]"
					}
				}
			}
			flattenUterRouteValue(item, child, out)
		}
	default:
		if path != "" {
			out[path] = canonicalUterRouteText(value)
		}
	}
}

// diffUterRouteRawFields 产出 typed diff 未覆盖的原始字段变化。
func diffUterRouteRawFields(prev, next *UpstreamSnapshot, typed []UpstreamPriceChange) []UpstreamPriceChange {
	if prev == nil || len(prev.RawPayload) == 0 || len(next.RawPayload) == 0 {
		return nil
	}
	before, err := flattenUterRouteDocument(prev.RawPayload)
	if err != nil {
		return nil
	}
	after, err := flattenUterRouteDocument(next.RawPayload)
	if err != nil {
		return nil
	}
	covered := coveredUterRouteRawPaths(typed)
	now := time.Now().UTC()
	out := make([]UpstreamPriceChange, 0)
	appendChange := func(path, oldText, newText string) {
		if covered[path] || oldText == newText {
			return
		}
		out = append(out, UpstreamPriceChange{
			ProviderID:     next.ProviderID,
			ModelID:        rawPathUterRouteModel(path),
			Kind:           "raw_field_changed",
			Field:          path,
			OldText:        oldText,
			NewText:        newText,
			DetectedAt:     now,
			PricingVersion: next.PricingVersion,
		})
	}
	for path, oldText := range before {
		if _, exists := after[path]; !exists {
			appendChange(path, oldText, "")
		}
	}
	for path, newText := range after {
		if _, exists := before[path]; !exists {
			appendChange(path, "", newText)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ModelID != out[j].ModelID {
			return out[i].ModelID < out[j].ModelID
		}
		return out[i].Field < out[j].Field
	})
	return out
}

// coveredUterRouteRawPaths 把 typed 差异映射回 L0 路径，避免同一变更重复审计。
func coveredUterRouteRawPaths(changes []UpstreamPriceChange) map[string]bool {
	covered := make(map[string]bool, len(changes))
	for _, change := range changes {
		if change.ModelID == "" {
			if change.Field != "" {
				covered[change.Field] = true
			}
			continue
		}
		prefix := "data[" + change.ModelID + "]."
		switch change.Field {
		case "":
			covered["data["+change.ModelID+"]"] = true
		case "billing_expr":
			covered[prefix+"billing_expr"] = true
			covered[prefix+"billing_mode"] = true
		default:
			covered[prefix+change.Field] = true
		}
	}
	return covered
}

func rawPathUterRouteModel(path string) string {
	if !strings.HasPrefix(path, "data[") {
		return ""
	}
	rest := strings.TrimPrefix(path, "data[")
	end := strings.IndexByte(rest, ']')
	if end <= 0 {
		return ""
	}
	return rest[:end]
}
