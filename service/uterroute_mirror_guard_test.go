package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

func loadUterRouteFixtureSnapshot(t *testing.T) *UpstreamSnapshot {
	t.Helper()
	payload, err := os.ReadFile("testdata/uterroute-pricing-live.json")
	require.NoError(t, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	}))
	t.Cleanup(server.Close)
	snapshot, err := FetchUterRouteUpstream(context.Background(), server.URL)
	require.NoError(t, err)
	return snapshot
}

// TestValidateUterRouteMirrorLiveFixture 用 85 条真实快照验证门禁 V1~V28：
// E45 / R32 / P8、45 条表达式可执行、逐字回溯与折扣完备全部通过。
func TestValidateUterRouteMirrorLiveFixture(t *testing.T) {
	snapshot := loadUterRouteFixtureSnapshot(t)
	report := ValidateUterRouteMirror(snapshot)
	require.True(t, report.OK, "门禁失败: %s", UterRouteMirrorFailureText(report))
	require.Equal(t, 85, report.Models)
	require.Equal(t, 45, report.ModeCounts["E"])
	require.Equal(t, 32, report.ModeCounts["R"])
	require.Equal(t, 8, report.ModeCounts["P"])
	require.Len(t, report.Fingerprint, 64)
	// V27：多单位档位必须逐维度展示，不得拍成单一标量价。
	require.NotEmpty(t, report.MultiUnitTiers, "快照存在多单位档位，必须被标记")
}

// TestValidateUterRouteMirrorNegativeMatrix 覆盖表达式、模式、标识符、档位、
// 逐字回溯、折扣完备六类失败，全部必须 fail-closed。
func TestValidateUterRouteMirrorNegativeMatrix(t *testing.T) {
	rawRow := func(body string) common.RawMessage {
		return common.RawMessage(body)
	}
	base := func(expr, mode string, quota int) *UpstreamSnapshot {
		row := `{"model_name":"m","quota_type":0,"model_ratio":2,"billing_mode":"` + mode + `","billing_expr":"` + expr + `"}`
		return &UpstreamSnapshot{
			RawPayload:      common.RawMessage(`{"success":true,"data":[]}`),
			GroupRatio:      map[string]float64{"default": 1, "g": 0.6},
			GroupGroupRatio: map[string]map[string]float64{"default": {"g": 0.6}},
			AutoGroups:      []string{"g"},
			Models: []UpstreamModelRecord{{
				ModelName: "m", QuotaType: quota, BillingMode: mode, BillingExpr: expr,
				EnableGroups: []string{"g"},
				ModelRatio:   mirrorFloatPtr(2),
				RawUpstream:  rawRow(row),
			}},
		}
	}
	cases := []struct {
		name   string
		mutate func(*UpstreamSnapshot)
		code   string
	}{
		{"表达式不可执行", func(s *UpstreamSnapshot) {
			s.Models[0].BillingExpr = `tier("base", p * )`
			s.Models[0].RawUpstream = rawRow(`{"model_name":"m","quota_type":0,"billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * )"}`)
		}, "EXPR_NOT_EXECUTABLE"},
		{"模式无命中", func(s *UpstreamSnapshot) {
			s.Models[0].BillingMode = ""
			s.Models[0].RawUpstream = rawRow(`{"model_name":"m","quota_type":0,"billing_expr":"tier(\"base\", p * 1)"}`)
		}, "MODE_NO_HIT"},
		{"未识别标识符", func(s *UpstreamSnapshot) {
			s.Models[0].BillingExpr = `tier("base", mystery * 1)`
			s.Models[0].RawUpstream = rawRow(`{"model_name":"m","quota_type":0,"billing_mode":"tiered_expr","billing_expr":"tier(\"base\", mystery * 1)"}`)
		}, "UNKNOWN_IDENTIFIER"},
		{"未识别档位", func(s *UpstreamSnapshot) {
			s.Models[0].BillingExpr = `tier("unlisted", p * 1)`
			s.Models[0].RawUpstream = rawRow(`{"model_name":"m","quota_type":0,"billing_mode":"tiered_expr","billing_expr":"tier(\"unlisted\", p * 1)"}`)
		}, "UNKNOWN_TIER"},
		{"逐字回溯不一致", func(s *UpstreamSnapshot) {
			s.Models[0].RawUpstream = rawRow(`{"model_name":"m","quota_type":0,"billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 9)"}`)
		}, "VERBATIM_MISMATCH"},
		{"折扣无解", func(s *UpstreamSnapshot) {
			s.Models[0].EnableGroups = []string{"no-such-group"}
		}, "DISCOUNT_UNRESOLVED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := base(`tier("base", p * 1)`, "tiered_expr", 0)
			tc.mutate(snapshot)
			report := ValidateUterRouteMirror(snapshot)
			require.False(t, report.OK)
			found := false
			for _, failure := range report.Failures {
				if failure.Code == tc.code {
					found = true
				}
			}
			require.True(t, found, "期望失败码 %s，实际: %s", tc.code, UterRouteMirrorFailureText(report))
		})
	}
}

func TestValidateUterRouteMirrorFailsClosedWithoutFingerprint(t *testing.T) {
	report := ValidateUterRouteMirror(nil)
	require.False(t, report.OK)
	require.Contains(t, UterRouteMirrorFailureText(report), "SNAPSHOT_NIL")
}

func mirrorFloatPtr(v float64) *float64 { return &v }

func TestUterRouteMirrorFailureTextOks(t *testing.T) {
	require.True(t, strings.TrimSpace(UterRouteMirrorFailureText(UterRouteMirrorReport{OK: true})) == "")
}
