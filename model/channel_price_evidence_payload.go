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
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
)

// 第 13.4 节：渠道价格必须保留原始响应证据。
//
// NormalizeJSONForEvidence 对原始响应做确定性规范化，用于生成可复现的
// ResponseHash。规则：
//   - JSON 对象字段按 key 排序；
//   - 数组顺序按原始语义保留（不得排序，数组顺序往往有业务含义）；
//   - 数字用 json.Number 保留原始字面量，绝不当 float64 处理（金额精度）；
//   - 字段名精确匹配敏感字段集合时脱敏；usage 的 prompt_tokens 等是价格
//     语义字段，不在脱敏集合内，禁止误伤。
//
// 规范化后的字节只用于哈希；持久化 Evidence 时必须保存脱敏后的副本与哈希，
// 禁止保存完整原始响应中的明文凭证。
var ErrInvalidEvidencePayload = errors.New("evidence payload is not a valid JSON document")

// evidenceSensitiveFields 是需要脱敏的字段名（小写精确匹配）。
// 这里刻意用精确匹配而非子串匹配：prompt_tokens / completion_tokens /
// cache_read_tokens 等是用量维度，具有价格含义，禁止被 "token" 子串误脱敏。
var evidenceSensitiveFields = map[string]struct{}{
	"api_key": {}, "apikey": {}, "api-key": {},
	"authorization": {}, "x-api-key": {}, "x-auth-token": {},
	"cookie": {}, "set-cookie": {},
	"password": {}, "passwd": {},
	"secret": {}, "client_secret": {}, "client-secret": {},
	"access_token": {}, "refresh_token": {}, "id_token": {},
	"token": {}, "private_key": {},
}

const evidenceRedacted = "[REDACTED]"

func isEvidenceSensitiveField(key string) bool {
	_, ok := evidenceSensitiveFields[strings.ToLower(strings.TrimSpace(key))]
	return ok
}

// normalizeEvidenceValue 递归规范化一个 JSON 值。返回的树可直接 json.Marshal。
func normalizeEvidenceValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, child := range typed {
			if isEvidenceSensitiveField(key) {
				out[key] = evidenceRedacted
				continue
			}
			out[key] = normalizeEvidenceValue(child)
		}
		return out
	case []any:
		// 数组顺序保留；只规范化每个元素。
		out := make([]any, len(typed))
		for i, child := range typed {
			out[i] = normalizeEvidenceValue(child)
		}
		return out
	default:
		// json.Number / string / bool / nil 原样保留。
		return value
	}
}

// NormalizeJSONForEvidence 返回脱敏且字段顺序稳定的 JSON 字节。
// 解析失败返回 ErrInvalidEvidencePayload；调用方必须保留失败证据及原因，
// 不得伪造原始证据（第 13.4.5 节第 8、9 项）。
func NormalizeJSONForEvidence(payload []byte) ([]byte, error) {
	if len(bytes.TrimSpace(payload)) == 0 {
		return nil, ErrInvalidEvidencePayload
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber() // 关键：金额字符串/数字不转 float64。
	var root any
	if err := decoder.Decode(&root); err != nil {
		return nil, ErrInvalidEvidencePayload
	}
	// 拒绝带有尾随内容的文档，避免两个不同响应得到同一规范化结果。
	if decoder.More() {
		return nil, ErrInvalidEvidencePayload
	}
	normalized, err := json.Marshal(normalizeEvidenceValue(root))
	if err != nil {
		return nil, ErrInvalidEvidencePayload
	}
	return normalized, nil
}

// HashNormalizedPayload 对规范化后的原始响应生成 SHA-256，返回十六进制字符串。
// 敏感字段在规范化阶段已脱敏，绝不进入哈希材料。
func HashNormalizedPayload(payload []byte) (string, error) {
	normalized, err := NormalizeJSONForEvidence(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(normalized)
	return hex.EncodeToString(sum[:]), nil
}

// VerifyNormalizedPayloadHash 校验规范化响应是否与证据哈希一致，用于检测
// 证据内容被篡改（第 13.4.5 节第 10 项）。哈希格式非法或内容不匹配均返回 false。
func VerifyNormalizedPayloadHash(payload []byte, expectedHash string) bool {
	expectedHash = strings.ToLower(strings.TrimSpace(expectedHash))
	if len(expectedHash) != sha256.Size*2 {
		return false
	}
	if _, err := hex.DecodeString(expectedHash); err != nil {
		return false
	}
	actual, err := HashNormalizedPayload(payload)
	if err != nil {
		return false
	}
	return subtleConstantTimeEqual(actual, expectedHash)
}

// subtleConstantTimeEqual 使用固定的异或累积比较，避免按字节提前返回泄露哈希前缀。
// 单独封装是为了让证据校验与密钥/令牌比较共用同一安全习惯。
func subtleConstantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}
