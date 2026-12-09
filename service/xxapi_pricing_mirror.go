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
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// 本文件实现《优特-Claude / 优特-GPT 上游无损镜像价格体系设计方案》§4.1 /
// §7.2 / §7.3：规范化 JSON 作为唯一判定源，UseNumber 保留数字字面量，
// 递归排序 key，集合数组稳定化，data 按模型身份稳定化。所有 xxapi 抓取
// 入口必须经 parseGenericPricingPayload 一次读取同时产出 typed view、
// 行级规范化原文、文档级规范化原文与文档指纹。
//
// 禁止把原始字节直接当指纹输入（key 顺序、空白、数组重排会造成伪变更），
// 禁止 pricing_version 快路径，禁止抓取元数据进入规范化文档与指纹。

// xxapiStableSetArrays 是集合语义数组：顺序无业务含义，排序去重后稳定。
// 未列入的数组保持上游原顺序（如 vendors 可能有展示优先级）。
var xxapiStableSetArrays = map[string]bool{
	"enable_groups":            true,
	"auto_groups":              true,
	"supported_endpoint_types": true,
}

// xxapiCanonicalJSON 把上游原文转成规范化 JSON：
//  1. UseNumber 解码，数字保留原始字面量，禁止先转 float64；
//  2. 递归排序所有 object key；
//  3. 去无意义空白（紧凑输出）；
//  4. data 数组按 model_name + 内容摘要稳定排序；
//  5. 集合语义数组排序去重；有业务顺序的数组保持原顺序。
func xxapiCanonicalJSON(raw []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	// 拒绝尾随内容：指纹必须覆盖一份确定、完整的文档。
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("upstream pricing payload has trailing JSON content")
		}
		return nil, err
	}
	var buf bytes.Buffer
	if err := writeXXAPICanonical(&buf, doc, ""); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// xxapiCanonicalFingerprint 只由规范化原文计算 sha256。
func xxapiCanonicalFingerprint(raw []byte) (string, error) {
	canonical, err := xxapiCanonicalJSON(raw)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}

func writeXXAPICanonical(buf *bytes.Buffer, value any, key string) error {
	switch v := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			name, err := json.Marshal(k)
			if err != nil {
				return err
			}
			buf.Write(name)
			buf.WriteByte(':')
			if err := writeXXAPICanonical(buf, v[k], k); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
		return nil
	case []any:
		return writeXXAPICanonicalArray(buf, v, key)
	case json.Number:
		// json.Number 的 String() 保留原始字面量（含 1.0 / 1e30 / 大整数）。
		buf.WriteString(string(v))
		return nil
	case string:
		encoded, err := json.Marshal(v)
		if err != nil {
			return err
		}
		buf.Write(encoded)
		return nil
	case bool:
		if v {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
		return nil
	case nil:
		buf.WriteString("null")
		return nil
	default:
		return fmt.Errorf("unsupported canonical JSON value %T", value)
	}
}

func writeXXAPICanonicalArray(buf *bytes.Buffer, items []any, key string) error {
	encoded := make([]string, 0, len(items))
	for _, item := range items {
		var itemBuf bytes.Buffer
		if err := writeXXAPICanonical(&itemBuf, item, key); err != nil {
			return err
		}
		encoded = append(encoded, itemBuf.String())
	}
	switch {
	case key == "data":
		// 身份键 = model_name；同身份用内容摘要稳定兜底。
		sort.SliceStable(encoded, func(i, j int) bool {
			ni, nj := xxapiRowIdentity(encoded[i]), xxapiRowIdentity(encoded[j])
			if ni != nj {
				return ni < nj
			}
			return encoded[i] < encoded[j]
		})
	case xxapiStableSetArrays[key]:
		sort.Strings(encoded)
		deduped := encoded[:0]
		for _, item := range encoded {
			if len(deduped) == 0 || deduped[len(deduped)-1] != item {
				deduped = append(deduped, item)
			}
		}
		encoded = deduped
	}
	buf.WriteByte('[')
	for i, item := range encoded {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.WriteString(item)
	}
	buf.WriteByte(']')
	return nil
}

// xxapiFingerprintRawUpstream 返回应纳入变更指纹的规范化行级原文。
// 仅 xxapi 系 provider（newapi/uterapi/uterclaude/utergpt:/api/pricing）纳入；
// UterRoute 等 provider 返回 nil，避免把未规范化字节当判定源造成伪变更。
func xxapiFingerprintRawUpstream(view model.ChannelOfficialPricing) common.RawMessage {
	source := strings.TrimSpace(view.Source)
	if !strings.HasSuffix(source, ":/api/pricing") {
		return nil
	}
	provider := strings.TrimSuffix(source, ":/api/pricing")
	switch provider {
	case "newapi", "uterapi", "uterclaude", "utergpt":
		return view.RawUpstream
	default:
		return nil
	}
}

func xxapiRowIdentity(row string) string {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(row), &obj); err != nil {
		return row
	}
	raw, ok := obj["model_name"]
	if !ok {
		return ""
	}
	var name string
	if err := json.Unmarshal(raw, &name); err != nil {
		return ""
	}
	return strings.TrimSpace(name)
}

// GenericPricingParsedPayload 是一次读取同时产出的完整解析结果。
// typed view 保持上游文档顺序；行级/文档级原文来自规范化文档。
type GenericPricingParsedPayload struct {
	Payload              *GenericPricingPayload
	RowRawCanonical      map[string]common.RawMessage // model_name -> 行级规范化原文
	DocumentRawCanonical common.RawMessage            // 整份规范化文档（含顶层全部字段）
	DocumentFingerprint  string                       // 只由规范化原文计算的 sha256
}

// parseGenericPricingPayload 是所有 xxapi /api/pricing 读取入口的唯一解析器。
// 解析失败（非法 JSON / 无 data / 无模型名）一律 fail-closed。
func parseGenericPricingPayload(raw []byte) (*GenericPricingParsedPayload, error) {
	canonical, err := xxapiCanonicalJSON(raw)
	if err != nil {
		return nil, err
	}
	fingerprint, err := xxapiCanonicalFingerprint(raw)
	if err != nil {
		return nil, err
	}
	var payload GenericPricingPayload
	if err := common.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	if len(payload.Data) == 0 {
		return nil, errors.New("upstream pricing payload has no models")
	}
	// 补顶层 typed 字段（与原文同一份 raw，顺序与语义都不改写）。
	var top struct {
		PricingVersion    string                     `json:"pricing_version"`
		AutoGroups        []string                   `json:"auto_groups"`
		Vendors           []json.RawMessage          `json:"vendors"`
		SupportedEndpoint map[string]json.RawMessage `json:"supported_endpoint"`
		Success           *bool                      `json:"success"`
	}
	if err := common.Unmarshal(raw, &top); err != nil {
		return nil, err
	}
	payload.PricingVersion = top.PricingVersion
	payload.AutoGroups = top.AutoGroups
	payload.Vendors = top.Vendors
	payload.SupportedEndpoint = top.SupportedEndpoint
	payload.Success = top.Success

	// 行级规范化原文：从规范化文档按 model_name 索引，保留 owner_by 及未来字段。
	rows, err := xxapiExtractCanonicalRows(canonical)
	if err != nil {
		return nil, err
	}
	for i := range payload.Data {
		name := strings.TrimSpace(payload.Data[i].ModelName)
		if row, ok := rows[name]; ok {
			payload.Data[i].RawUpstream = row
		}
	}
	// 一次读取即挂载全部镜像字段；下游抓取入口无需再手工搬运。
	if err := attachGenericDocumentMirror(&payload, &GenericPricingParsedPayload{
		Payload:              &payload,
		DocumentRawCanonical: canonical,
		DocumentFingerprint:  fingerprint,
		RowRawCanonical:      rows,
	}); err != nil {
		return nil, err
	}
	return &GenericPricingParsedPayload{
		Payload:              &payload,
		RowRawCanonical:      rows,
		DocumentRawCanonical: canonical,
		DocumentFingerprint:  fingerprint,
	}, nil
}

// attachGenericDocumentMirror 把一次读取产出的文档级原文/指纹/行级原文
// 挂到 typed payload，供所有 xxapi 同步入口共享同一份判定源。
func attachGenericDocumentMirror(payload *GenericPricingPayload, parsed *GenericPricingParsedPayload) error {
	if payload == nil || parsed == nil || parsed.Payload == nil {
		return errors.New("upstream pricing mirror payload is nil")
	}
	payload.DocumentRawCanonical = append(common.RawMessage(nil), parsed.DocumentRawCanonical...)
	payload.DocumentFingerprint = parsed.DocumentFingerprint
	payload.RowRawCanonical = parsed.RowRawCanonical
	return nil
}

// UterAPIPricingDocumentSnapshotKey 是 xxapi 完全镜像的文档快照 option 前缀。
// 与 UterRoute 的 UpstreamSnapshot 物理隔离：结构独立、规范化原文、按
// provider + 不可逆凭据摘要分槽，任一密钥的文档语义变化都能触发重算。
const UterAPIPricingDocumentSnapshotKey = "UterAPIPricingDocumentSnapshot"

// UterAPIPricingDocumentSnapshot 保存整份规范化文档、顶层 typed 字段与文档
// 指纹；FetchedAt / 凭据 / 请求头不进入指纹，也不作为变更判定依据。
type UterAPIPricingDocumentSnapshot struct {
	ProviderID            string                `json:"provider_id"`
	CredentialFingerprint string                `json:"credential_fingerprint"`
	FetchedAt             int64                 `json:"fetched_at"`
	PricingVersion        string                `json:"pricing_version,omitempty"`
	DocumentRawCanonical  common.RawMessage     `json:"document_raw_canonical"`
	DocumentFingerprint   string                `json:"document_fingerprint"`
	TopLevel              GenericPricingPayload `json:"top_level"`
	ModelNames            []string              `json:"model_names"`
}

// xxapiDocumentSnapshotOptionKey 按 provider + 不可逆凭据摘要隔离快照槽位。
// credentialFingerprint 只能是已摘要值（如 sortedKeyFingerprints 的结果），
// 禁止把明文密钥拼进 option key。
func xxapiDocumentSnapshotOptionKey(providerID, credentialFingerprint string) string {
	provider := strings.TrimSpace(providerID)
	if provider == "" {
		provider = "uterapi"
	}
	fp := strings.TrimSpace(credentialFingerprint)
	if fp == "" {
		fp = "none"
	}
	return UterAPIPricingDocumentSnapshotKey + ":" + provider + ":" + fp
}

func xxapiDocumentSnapshotOptionValue(snapshot UterAPIPricingDocumentSnapshot) (string, error) {
	raw, err := common.Marshal(snapshot)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// xxapiBuildDocumentSnapshotOptions 为每份实际抓取的密钥构建独立文档快照。
// 密钥摘要取自 payload 自身（抓取入口按实际使用的 key 写入），因此刷新路径
// 降级到健康密钥子集时仍与实际抓取集合一一对应，不会误用完整 key 列表。
// 任一 payload 缺少指纹/密钥摘要时 fail-closed，禁止用第一份覆盖其他密钥。
func xxapiBuildDocumentSnapshotOptions(
	providerID string,
	payloads []*GenericPricingPayload,
	fetchedAt int64,
) (map[string]string, error) {
	if len(payloads) == 0 {
		return nil, errors.New("no upstream pricing payload for document snapshot")
	}
	out := make(map[string]string, len(payloads))
	for i, payload := range payloads {
		if payload == nil || strings.TrimSpace(payload.DocumentFingerprint) == "" {
			return nil, fmt.Errorf("enabled key %d has no canonical document fingerprint", i+1)
		}
		fp := strings.TrimSpace(payload.DocumentKeyFingerprint)
		if fp == "" {
			return nil, fmt.Errorf("enabled key %d has no credential fingerprint", i+1)
		}
		topLevel := *payload
		topLevel.DocumentRawCanonical = nil
		topLevel.DocumentFingerprint = ""
		topLevel.RowRawCanonical = nil
		snapshot := UterAPIPricingDocumentSnapshot{
			ProviderID:            strings.TrimSpace(providerID),
			CredentialFingerprint: fp,
			FetchedAt:             fetchedAt,
			PricingVersion:        payload.PricingVersion,
			DocumentRawCanonical:  append(common.RawMessage(nil), payload.DocumentRawCanonical...),
			DocumentFingerprint:   payload.DocumentFingerprint,
			TopLevel:              topLevel,
			ModelNames:            GenericModelNames(payload.Data),
		}
		value, err := xxapiDocumentSnapshotOptionValue(snapshot)
		if err != nil {
			return nil, err
		}
		out[xxapiDocumentSnapshotOptionKey(providerID, fp)] = value
	}
	return out, nil
}

// xxapiDocumentFingerprintChanged 比较任一启用密钥的文档语义是否变化。
// 单一判定源：只比规范化文档指纹，不看 pricing_version、FetchedAt 或凭据。
func xxapiDocumentFingerprintChanged(providerID string, payloads []*GenericPricingPayload) bool {
	for _, payload := range payloads {
		if payload == nil || strings.TrimSpace(payload.DocumentFingerprint) == "" {
			return true // 缺指纹 fail-closed，按变更处理
		}
		// 快照按 provider + key 指纹隔离；比较时逐个 key 槽位对照。
		// 这里用 payload 上附加的 key 指纹（由抓取链路写入）定位槽位；
		// 未附加时保守判为变更。
		fp := strings.TrimSpace(payload.DocumentKeyFingerprint)
		if fp == "" {
			return true
		}
		stored := loadXXAPIDocumentSnapshot(providerID, fp)
		if stored == nil || stored.DocumentFingerprint != payload.DocumentFingerprint {
			return true
		}
	}
	return false
}

// xxapiDocumentDigestKey 把本次抓取所有启用密钥的文档指纹压成一个稳定键。
// 方案 §7.6 要求变更判定源同时覆盖「规范化行级原文 + 文档指纹」：行级原文
// 已由 recordDigest 承担，顶层 group_ratio / vendors / supported_endpoint 等
// 只有文档指纹能反映。排序后拼接，保证多密钥顺序变化不产生伪变更。
func xxapiDocumentDigestKey(payloads []*GenericPricingPayload) string {
	fingerprints := make([]string, 0, len(payloads))
	for _, payload := range payloads {
		if payload == nil {
			continue
		}
		fingerprints = append(fingerprints, strings.TrimSpace(payload.DocumentFingerprint))
	}
	sort.Strings(fingerprints)
	return strings.Join(fingerprints, ",")
}

func loadXXAPIDocumentSnapshot(providerID, credentialFingerprint string) *UterAPIPricingDocumentSnapshot {
	raw := strings.TrimSpace(common.GetOption(xxapiDocumentSnapshotOptionKey(providerID, credentialFingerprint)))
	if raw == "" {
		return nil
	}
	var snapshot UterAPIPricingDocumentSnapshot
	if err := common.UnmarshalJsonStr(raw, &snapshot); err != nil {
		return nil
	}
	return &snapshot
}

func xxapiExtractCanonicalRows(canonical []byte) (map[string]common.RawMessage, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(canonical, &top); err != nil {
		return nil, err
	}
	rawRows, ok := top["data"]
	if !ok {
		return nil, errors.New("canonical pricing payload has no data")
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(rawRows, &rows); err != nil {
		return nil, err
	}
	out := make(map[string]common.RawMessage, len(rows))
	for _, row := range rows {
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(row, &obj); err != nil {
			return nil, err
		}
		nameRaw, ok := obj["model_name"]
		if !ok {
			continue
		}
		var name string
		if err := json.Unmarshal(nameRaw, &name); err != nil {
			return nil, err
		}
		name = strings.TrimSpace(name)
		if name != "" {
			out[name] = common.RawMessage(append([]byte(nil), row...))
		}
	}
	if len(out) == 0 {
		return nil, errors.New("canonical pricing payload has no named models")
	}
	return out, nil
}
