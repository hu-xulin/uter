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
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func loadXXAPIMirrorFixture(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/xxapi-pricing-snapshot-20261125.json")
	require.NoError(t, err)
	return raw
}

// 方案 §11 类别一：文档无损。49 条快照全量解析，顶层 9 字段、行级 13 字段
// 必须都能在规范化文档与 payload 中找到；未知字段同样不得丢失。
func TestXXAPIMirrorFullFieldCoverage(t *testing.T) {
	raw := loadXXAPIMirrorFixture(t)
	parsed, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)
	require.NotNil(t, parsed)
	require.Len(t, parsed.Payload.Data, 49)

	var top map[string]any
	require.NoError(t, common.Unmarshal(parsed.DocumentRawCanonical, &top))
	for _, key := range []string{
		"auto_groups", "data", "group_display", "group_ratio",
		"pricing_version", "success", "supported_endpoint", "usable_group", "vendors",
	} {
		_, ok := top[key]
		require.True(t, ok, "顶层字段缺失: %s", key)
	}

	rowFields := []string{
		"billing_expr", "billing_mode", "completion_ratio", "description",
		"enable_groups", "model_name", "model_price", "model_ratio", "owner_by",
		"pricing_version", "quota_type", "supported_endpoint_types", "vendor_id",
	}
	// 三个稀疏字段（上游本就缺省）：description 47 条缺、行级 pricing_version
	// 48 条缺、vendor_id 2 条缺。方案 §11 要的是"出现过的字段都在快照中可回读"，
	// 不要求上游未写的字段凭空出现；专项用例逐字段锁定真实存在的值。
	sparse := map[string]bool{"description": true, "pricing_version": true, "vendor_id": true}
	covered := make(map[string]bool, len(rowFields))
	for _, entry := range parsed.Payload.Data {
		rowRaw, ok := parsed.RowRawCanonical[entry.ModelName]
		require.True(t, ok, "行级原文缺失: %s", entry.ModelName)
		var row map[string]any
		require.NoError(t, common.Unmarshal(rowRaw, &row))
		for _, field := range rowFields {
			if _, present := row[field]; present {
				covered[field] = true
			} else {
				require.True(t, sparse[field], "%s 出现非稀疏字段缺失: %s", entry.ModelName, field)
			}
		}
	}
	for _, field := range rowFields {
		require.True(t, covered[field], "行级字段从未出现: %s", field)
	}
}

// 方案 §11 类别二：行级原文。owner_by、gpt-6-astra 行级 pricing_version、
// gpt-image-2.5 双价格字段（model_price + billing_expr）必须逐字可回读。
func TestXXAPIMirrorRowRawPreservesAuditFields(t *testing.T) {
	raw := loadXXAPIMirrorFixture(t)
	parsed, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)

	astra, ok := parsed.RowRawCanonical["gpt-6-astra"]
	require.True(t, ok)
	require.Contains(t, string(astra), `"owner_by":""`)
	require.Contains(t, string(astra), `"pricing_version":"5a90f2b86c08bd983a9a2e6d66c255f4eaef9c4bc934386d2b6ae84ef0ff1f1f"`)

	image, ok := parsed.RowRawCanonical["gpt-image-2.5"]
	require.True(t, ok)
	require.Contains(t, string(image), `"model_price":0.02`)
	require.Contains(t, string(image), `"billing_expr":"tier(\"base\", fixed(0.05)) * image_count"`)
}

// 方案 §11 类别三：规范化稳定性。key 顺序、空白、data 数组重排不得触发变更；
// 新增未知字段必须触发变更。指纹断言精确相等/不等，不用"调用过"代替。
func TestXXAPICanonicalJSONStableAgainstCosmeticChanges(t *testing.T) {
	base, err := xxapiCanonicalJSON([]byte(`{"data":[{"model_name":"b","model_ratio":1},{"model_name":"a","model_ratio":2}],"group_ratio":{"g":0.5},"enable_groups":["x","y"]}`))
	require.NoError(t, err)
	baseFP, err := xxapiCanonicalFingerprint([]byte(`{"data":[{"model_name":"b","model_ratio":1},{"model_name":"a","model_ratio":2}],"group_ratio":{"g":0.5},"enable_groups":["x","y"]}`))
	require.NoError(t, err)

	cases := []struct {
		name string
		raw  string
		same bool
	}{
		{
			name: "key 顺序变化",
			raw:  `{"enable_groups":["x","y"],"group_ratio":{"g":0.5},"data":[{"model_name":"b","model_ratio":1},{"model_name":"a","model_ratio":2}]}`,
			same: true,
		},
		{
			name: "无意义空白变化",
			raw:  `{"data": [ {"model_name":"b","model_ratio":1}, {"model_name":"a","model_ratio":2} ], "group_ratio": {"g":0.5}, "enable_groups": ["x","y"]}`,
			same: true,
		},
		{
			name: "data 数组重排",
			raw:  `{"data":[{"model_name":"a","model_ratio":2},{"model_name":"b","model_ratio":1}],"group_ratio":{"g":0.5},"enable_groups":["x","y"]}`,
			same: true,
		},
		{
			name: "集合数组顺序变化",
			raw:  `{"data":[{"model_name":"b","model_ratio":1},{"model_name":"a","model_ratio":2}],"group_ratio":{"g":0.5},"enable_groups":["y","x"]}`,
			same: true,
		},
		{
			name: "新增未知字段",
			raw:  `{"data":[{"model_name":"b","model_ratio":1},{"model_name":"a","model_ratio":2}],"group_ratio":{"g":0.5},"enable_groups":["x","y"],"future_field":42}`,
			same: false,
		},
		{
			name: "行级字段语义变化",
			raw:  `{"data":[{"model_name":"b","model_ratio":9},{"model_name":"a","model_ratio":2}],"group_ratio":{"g":0.5},"enable_groups":["x","y"]}`,
			same: false,
		},
		{
			name: "顶层分组倍率变化",
			raw:  `{"data":[{"model_name":"b","model_ratio":1},{"model_name":"a","model_ratio":2}],"group_ratio":{"g":0.9},"enable_groups":["x","y"]}`,
			same: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := xxapiCanonicalJSON([]byte(tc.raw))
			require.NoError(t, err)
			gotFP, err := xxapiCanonicalFingerprint([]byte(tc.raw))
			require.NoError(t, err)
			if tc.same {
				require.Equal(t, string(base), string(got))
				require.Equal(t, baseFP, gotFP)
			} else {
				require.NotEqual(t, string(base), string(got))
				require.NotEqual(t, baseFP, gotFP)
			}
		})
	}
}

// 方案 §11 类别四：数字稳定。UseNumber 保留原始字面量，大整数与小数写法
// 不得因 float64 改写产生伪变更或精度丢失。
func TestXXAPICanonicalJSONPreservesNumberLiterals(t *testing.T) {
	raw := []byte(`{"data":[{"model_name":"m","model_price":9007199254740993,"model_ratio":1.0}],"big":1e30}`)
	canonical, err := xxapiCanonicalJSON(raw)
	require.NoError(t, err)
	text := string(canonical)
	require.Contains(t, text, `9007199254740993`, "大整数不得被 float64 改写")
	require.Contains(t, text, `"model_ratio":1.0`, "小数写法必须保留字面量")
	require.Contains(t, text, `"big":1e30`, "科学计数法必须保留字面量")

	// 语义相同的数字写法仍是两个不同字面量，必须产出不同指纹（精确口径）。
	other, err := xxapiCanonicalFingerprint([]byte(`{"data":[{"model_name":"m","model_price":9007199254740993,"model_ratio":1}],"big":1e30}`))
	require.NoError(t, err)
	first, err := xxapiCanonicalFingerprint(raw)
	require.NoError(t, err)
	require.NotEqual(t, first, other)
}

// 方案 §11 类别五：文档指纹不纳入 FetchedAt / 凭据 / 请求头，只由规范化文档决定。
func TestXXAPIDocumentFingerprintExcludesFetchMetadata(t *testing.T) {
	raw := loadXXAPIMirrorFixture(t)
	parsed, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)
	fp, err := xxapiCanonicalFingerprint(raw)
	require.NoError(t, err)
	require.Equal(t, fp, parsed.DocumentFingerprint, "文档指纹必须等于规范化原文指纹")
	require.NotEmpty(t, parsed.DocumentRawCanonical)
	require.False(t, strings.Contains(string(parsed.DocumentRawCanonical), "fetched_at"))
}

// 方案 §11 类别六：多密钥分组倍率一致 + 授权交集；不一致 fail-closed。
func TestXXAPIMirrorMultiKeyGroupConsistency(t *testing.T) {
	raw := loadXXAPIMirrorFixture(t)
	first, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)
	second, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)
	first.Payload.DocumentKeyFingerprint = "key-a"
	second.Payload.DocumentKeyFingerprint = "key-b"

	ratio, err := validateUterAPIGroupConsistency([]*GenericPricingPayload{first.Payload, second.Payload}, "Claude-kiro")
	require.NoError(t, err)
	require.InDelta(t, 0.9, ratio, 1e-12)
	allowed := authorizedUterAPIModelSet([]*GenericPricingPayload{first.Payload, second.Payload}, "Claude-kiro")
	require.NotEmpty(t, allowed)

	// 倍率不一致必须 fail-closed。
	mutated := *second.Payload
	mutated.GroupRatio = map[string]float64{"Claude-kiro": 1.6}
	_, err = validateUterAPIGroupConsistency([]*GenericPricingPayload{first.Payload, &mutated}, "Claude-kiro")
	require.Error(t, err)
}

// 方案 §11 类别七：行级规范化原文必须同时进入 official_pricing 与
// normalized_pricing 两份 JSON，且指纹纳入原文后语义变化可检出。
func TestXXAPIMirrorRowRawLandsInBothJSONCopies(t *testing.T) {
	raw := loadXXAPIMirrorFixture(t)
	parsed, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)

	records := GenericChannelPricingRecords(
		0, []string{"gpt-6-astra"}, parsed.Payload.Data,
		time.Unix(1_763_900_000, 0), "uterclaude",
	)
	require.Len(t, records, 1)
	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
	require.NotEmpty(t, official.RawUpstream, "normalized_pricing 必须携带行级原文")
	require.Contains(t, string(official.RawUpstream), `"owner_by":""`)

	var entry GenericPricingEntry
	require.NoError(t, common.UnmarshalJsonStr(records[0].OfficialPricing, &entry))
	require.NotEmpty(t, entry.RawUpstream, "official_pricing 必须携带行级原文")

	// 规范化原文进入指纹：原文变化必须触发变更检测。
	before := channelOfficialPriceFingerprintFull(official)
	official.RawUpstream = common.RawMessage(`{"model_name":"gpt-6-astra","owner_by":"changed"}`)
	after := channelOfficialPriceFingerprintFull(official)
	require.NotEqual(t, before, after)
}

// 方案 §11 类别六补充：任一密钥文档语义变化都必须触发重算；
// FetchedAt / 抓取耗时变化不得触发。
func TestXXAPIMirrorAnyKeyDocumentChangeTriggers(t *testing.T) {
	db := setupUterAPIFixDB(t)
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })

	raw := loadXXAPIMirrorFixture(t)
	first, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)
	first.Payload.DocumentKeyFingerprint = "fp-key-a"

	// 首次无快照：按变更处理（fail-closed）。
	require.True(t, xxapiDocumentFingerprintChanged("uterclaude", []*GenericPricingPayload{first.Payload}))

	// 发布一份快照后，相同文档不再触发。
	options, err := xxapiBuildDocumentSnapshotOptions("uterclaude", []*GenericPricingPayload{first.Payload}, 1000)
	require.NoError(t, err)
	for key, value := range options {
		require.NoError(t, model.UpdateOption(key, value))
	}
	require.False(t, xxapiDocumentFingerprintChanged("uterclaude", []*GenericPricingPayload{first.Payload}))

	// 第二把密钥的文档倍率变化：该密钥槽位无快照 → 必须触发。
	second, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)
	second.Payload.DocumentKeyFingerprint = "fp-key-b"
	second.Payload.GroupRatio["Claude-kiro"] = 1.6
	require.True(t, xxapiDocumentFingerprintChanged("uterclaude",
		[]*GenericPricingPayload{first.Payload, second.Payload}))
}

// TestXXAPIDocumentDigestKeyCoversTopLevelOnlyChange 锁定方案 §7.6 的单一判定源：
// 顶层 group_ratio 单独变化、行级价格完全不变时，文档指纹必须变，从而让
// recordDigest 组合键变化并触发重算。
func TestXXAPIDocumentDigestKeyCoversTopLevelOnlyChange(t *testing.T) {
	raw, err := os.ReadFile("testdata/xxapi-pricing-snapshot-20261125.json")
	require.NoError(t, err)

	first, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)
	again, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)
	require.Equal(t,
		xxapiDocumentDigestKey([]*GenericPricingPayload{first.Payload}),
		xxapiDocumentDigestKey([]*GenericPricingPayload{again.Payload}),
		"同一份文档两次解析必须得到同一判定键")

	var document map[string]any
	require.NoError(t, common.UnmarshalJsonStr(string(raw), &document))
	ratios, ok := document["group_ratio"].(map[string]any)
	require.True(t, ok)
	require.NotEmpty(t, ratios)
	for group := range ratios {
		ratios[group] = 0.5
		break
	}
	mutatedRaw, err := common.Marshal(document)
	require.NoError(t, err)
	changed, err := parseGenericPricingPayload(mutatedRaw)
	require.NoError(t, err)
	require.NotEqual(t,
		xxapiDocumentDigestKey([]*GenericPricingPayload{first.Payload}),
		xxapiDocumentDigestKey([]*GenericPricingPayload{changed.Payload}),
		"顶层 group_ratio 变化必须改变文档判定键")

	// 多密钥顺序不影响判定键：排序后拼接。
	a := &GenericPricingPayload{DocumentFingerprint: "aaa"}
	b := &GenericPricingPayload{DocumentFingerprint: "bbb"}
	require.Equal(t,
		xxapiDocumentDigestKey([]*GenericPricingPayload{a, b}),
		xxapiDocumentDigestKey([]*GenericPricingPayload{b, a}))
}
