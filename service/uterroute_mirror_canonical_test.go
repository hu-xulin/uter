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
