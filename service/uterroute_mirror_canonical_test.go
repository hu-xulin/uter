package service

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

// TestUterRouteDocumentFingerprintCanonicalMatrix 覆盖 key 顺序 / 空白 /
// data 数组重排 / 集合数组顺序 / 数字字面量五类输入形态。
func TestUterRouteDocumentFingerprintCanonicalMatrix(t *testing.T) {
	base := []byte(`{"success":true,"pricing_version":"v1","group_ratio":{"default":1,"vip":0.5},"auto_groups":["claude","openai"],"data":[{"model_name":"b","enable_groups":["x","y"]},{"model_name":"a","enable_groups":["y","x"]}]}`)
	baseFP, err := UterRouteDocumentFingerprint(base)
	require.NoError(t, err)
	require.Len(t, baseFP, 64)

	cases := []struct {
		name     string
		document string
		equal    bool
	}{
		{
			name:     "key 顺序与空白变化不触发",
			document: `{ "data" : [ {"enable_groups":["x","y"],"model_name":"a"}, {"enable_groups":["y","x"],"model_name":"b"} ], "auto_groups":["openai","claude"], "group_ratio":{"vip":0.5,"default":1}, "pricing_version":"v1", "success":true }`,
			equal:    true,
		},
		{
			name:     "pricing_version 变化只作元数据也必须被检出",
			document: strings.Replace(string(base), `"v1"`, `"v2"`, 1),
			equal:    false,
		},
		{
			name:     "顶层折扣值变化必须被检出",
			document: strings.Replace(string(base), `"vip":0.5`, `"vip":0.4`, 1),
			equal:    false,
		},
		{
			name:     "行级新增字段必须被检出",
			document: strings.Replace(string(base), `"model_name":"a"`, `"model_name":"a","future_dimension":1`, 1),
			equal:    false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := UterRouteDocumentFingerprint([]byte(tc.document))
			require.NoError(t, err)
			if tc.equal {
				require.Equal(t, baseFP, got)
			} else {
				require.NotEqual(t, baseFP, got)
			}
		})
	}
}

func TestUterRouteCanonicalJSONUsesNumberLiteral(t *testing.T) {
	raw := []byte(`{"big":123456789012345678901234567890,"small":0.1000000000000000001}`)
	canonical, err := canonicalUterRouteDocument(raw)
	require.NoError(t, err)
	require.Contains(t, string(canonical), "123456789012345678901234567890")
	require.Contains(t, string(canonical), "0.1000000000000000001")
}

// TestDiffUterRouteUpstreamRawFields 覆盖未知顶层字段、未知行级字段与
// typed 已分类字段不重复三条路径。
func TestDiffUterRouteUpstreamRawFields(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	prev := &UpstreamSnapshot{
		ProviderID: "uterroute",
		RawPayload: []byte(`{"success":true,"group_ratio":{"default":1},"data":[{"model_name":"a","model_ratio":2}]}`),
		Models:     []UpstreamModelRecord{{ModelName: "a", ModelRatio: ratio(2)}},
	}
	next := &UpstreamSnapshot{
		ProviderID: "uterroute",
		RawPayload: []byte(`{"success":true,"future_top":42,"group_ratio":{"default":1},"data":[{"model_name":"a","model_ratio":3,"future_dimension":"x"}]}`),
		Models:     []UpstreamModelRecord{{ModelName: "a", ModelRatio: ratio(3)}},
	}
	typedChanges := DiffUterRouteUpstream(prev, next)
	changes := append(typedChanges, diffUterRouteRawFields(prev, next, typedChanges)...)
	raw := map[string]UpstreamPriceChange{}
	for _, change := range changes {
		if change.Kind == "raw_field_changed" {
			raw[change.Field] = change
		}
	}
	require.Contains(t, raw, "future_top")
	require.Contains(t, raw, "data[a].future_dimension", "新维度必须进入 diff")
	require.NotContains(t, raw, "data[a].model_ratio", "typed 已分类字段不得重复产出 raw_field_changed")

	typedRatios := 0
	for _, change := range changes {
		if change.Kind == "price_changed" && change.Field == "model_ratio" {
			typedRatios++
		}
	}
	require.Equal(t, 1, typedRatios)
}

func hasUterRoutePrefix(values map[string]string, prefix string) bool {
	for key := range values {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

// TestUterRouteMirrorMetadataIsOrderInvariant 锁定 mirror 元数据抖动根因：
// enable_groups / supported_endpoints 是集合语义，换序不得改变文档指纹、L1
// MirrorSpec 或 L2 MirrorPriceView；价格金额更不能被元数据顺序带动。
func TestUterRouteMirrorMetadataIsOrderInvariant(t *testing.T) {
	build := func(groups, endpoints []string) *UpstreamSnapshot {
		ratio := 1.0
		completion := 2.0
		model := UpstreamModelRecord{
			ModelName:          "mirror-model",
			VendorID:           1,
			EnableGroups:       groups,
			SupportedEndpoints: endpoints,
			ModelRatio:         &ratio,
			CompletionRatio:    &completion,
			PriceStatus:        "DERIVED_FROM_RATIOS",
			RawUpstream: common.RawMessage(`{"model_name":"mirror-model","vendor_id":1,` +
				`"model_ratio":1,"enable_groups":["claude","openai"],` +
				`"supported_endpoint_types":["openai","gemini"]}`),
		}
		return &UpstreamSnapshot{
			ProviderID:      "uterroute",
			PricingVersion:  "mirror-v1",
			GroupRatio:      map[string]float64{"default": 1, "vip": 0.8},
			GroupGroupRatio: map[string]map[string]float64{"default": {"openai": 1, "claude": 1}},
			AutoGroups:      []string{"default"},
			Models:          []UpstreamModelRecord{model},
			RawPayload: []byte(`{"success":true,"pricing_version":"mirror-v1",` +
				`"group_ratio":{"default":1,"vip":0.8},` +
				`"auto_groups":["default"],"data":[{"model_name":"mirror-model",` +
				`"vendor_id":1,"model_ratio":1,"enable_groups":["claude","openai"],` +
				`"supported_endpoint_types":["openai","gemini"]}]}`),
		}
	}

	first := build([]string{"claude", "openai"}, []string{"openai", "gemini"})
	second := build([]string{"openai", "claude"}, []string{"gemini", "openai"})

	firstFP, err := UterRouteDocumentFingerprint(first.RawPayload)
	require.NoError(t, err)
	secondFP, err := UterRouteDocumentFingerprint(second.RawPayload)
	require.NoError(t, err)
	require.Equal(t, firstFP, secondFP, "集合数组换序不得改变 L0 文档指纹")

	firstL1, err := BuildUterRouteMirrorL1(first)
	require.NoError(t, err)
	secondL1, err := BuildUterRouteMirrorL1(second)
	require.NoError(t, err)
	require.Equal(t, firstL1.Fingerprint, secondL1.Fingerprint)
	require.Equal(t, firstL1.Models[0].EnableGroups, secondL1.Models[0].EnableGroups)
	require.Equal(t, firstL1.Models[0].SupportedEndpoints, secondL1.Models[0].SupportedEndpoints)

	firstView := BuildUterRouteMirrorPriceView(first, firstL1, firstL1.Models[0])
	secondView := BuildUterRouteMirrorPriceView(second, secondL1, secondL1.Models[0])
	firstJSON, err := common.Marshal(firstView)
	require.NoError(t, err)
	secondJSON, err := common.Marshal(secondView)
	require.NoError(t, err)
	require.Equal(t, string(firstJSON), string(secondJSON),
		"MirrorPriceView 全文必须逐字节稳定，禁止换序触发伪变更")
}

func TestUterRouteLiveSnapshotFingerprint(t *testing.T) {
	raw, err := os.ReadFile("testdata/uterroute-pricing-live.json")
	require.NoError(t, err)
	fp, err := UterRouteDocumentFingerprint(raw)
	require.NoError(t, err)
	require.Len(t, fp, 64)

	var publicPricing uterRoutePublicPricing
	require.NoError(t, common.Unmarshal(raw, &publicPricing))
	require.Len(t, publicPricing.Data, 85, "实时快照必须覆盖全部 85 个模型")

	before, err := flattenUterRouteDocument(raw)
	require.NoError(t, err)
	require.True(t, hasUterRoutePrefix(before, "group_ratio."), "顶层折扣表必须进入全字段 diff")
	require.Contains(t, before, "data[gpt-6.2-sol].billing_expr")
	require.Contains(t, before, "auto_groups[0]", "分组链必须进入全字段 diff")
}
