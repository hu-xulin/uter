package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

var (
	uterRouteFullTierCallRE = regexp.MustCompile(`tier\(`)
	uterRouteFullTimeRE     = regexp.MustCompile(`(weekday|hour|minute|month|day)\(`)
	uterRouteFullRequestRE  = regexp.MustCompile(`(param|has|lower)\(`)
	uterRouteFullLenRE      = regexp.MustCompile(`\blen\b`)
	uterRouteFullSecondRE   = regexp.MustCompile(`\bduration\b`)
)

func loadUterRouteFullSupportSnapshot(t *testing.T) *UpstreamSnapshot {
	t.Helper()
	payload, err := os.ReadFile("testdata/uterroute-pricing-20261211.json")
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

// TestUterRouteFullSupportLiveSnapshot20261211 锁定用户 2026-12-11 的硬性诉求：
// 上游有多少档位、多少分组、多少时段，镜像链路都必须全部支持，否则无法对齐上游计费。
// 本测试直接对 86 模型实时快照验证 L1/L2 与门禁，不允许只覆盖首档、单分组或首时段。
func TestUterRouteFullSupportLiveSnapshot20261211(t *testing.T) {
	snapshot := loadUterRouteFullSupportSnapshot(t)
	require.Len(t, snapshot.Models, 86)

	report := ValidateUterRouteMirror(snapshot)
	require.True(t, report.OK, "实时快照必须完整通过门禁: %s", UterRouteMirrorFailureText(report))
	require.Equal(t, 86, report.Models)
	require.Equal(t, 46, report.ModeCounts["E"])
	require.Equal(t, 32, report.ModeCounts["R"])
	require.Equal(t, 8, report.ModeCounts["P"])

	l1, err := BuildUterRouteMirrorL1(snapshot)
	require.NoError(t, err)

	modeCounts := map[UterRouteMirrorMode]int{}
	tierCalls := 0
	uniqueTiers := map[string]bool{}
	timeMultiplier, timeSelected, requestRules, lengthRules, perSecond := 0, 0, 0, 0, 0

	for _, item := range snapshot.Models {
		mode := UterRouteMirrorModeExpression
		switch {
		case item.BillingExpr != "" && item.BillingMode == "tiered_expr":
			mode = UterRouteMirrorModeExpression
		case item.QuotaType == 1:
			mode = UterRouteMirrorModePerCall
		default:
			mode = UterRouteMirrorModeRatio
		}
		modeCounts[mode]++

		spec, ok := l1.Spec(item.ModelName)
		require.True(t, ok, "每个上游模型都必须有 L1 规范: %s", item.ModelName)
		if mode != UterRouteMirrorModeExpression {
			continue
		}

		expr := item.BillingExpr
		validation := billingexpr.ValidatePricingExpression(expr)
		require.Equal(t, billingexpr.ExpressionExecutable, validation.Status,
			"表达式必须可执行: %s", item.ModelName)

		callCount := len(uterRouteFullTierCallRE.FindAllString(expr, -1))
		require.Positive(t, callCount, "E 模式必须含档位: %s", item.ModelName)
		tierCalls += callCount
		for _, label := range billingexpr.InspectExpression(expr).TierLabels {
			uniqueTiers[label] = true
		}
		require.Len(t, spec.TierLabels, callCount, "L1 必须保留全部档位标签: %s", item.ModelName)

		switch {
		case uterRouteFullTimeRE.MatchString(expr) && callCount == 1:
			timeMultiplier++
		case uterRouteFullTimeRE.MatchString(expr) && callCount > 1:
			timeSelected++
		case uterRouteFullRequestRE.MatchString(expr):
			requestRules++
		case uterRouteFullLenRE.MatchString(expr):
			lengthRules++
		}
		// 按秒是正交计价单位：4 个请求规则档同时是按秒档，必须单独计数。
		if uterRouteFullSecondRE.MatchString(expr) {
			perSecond++
		}
	}

	require.Equal(t, 46, modeCounts[UterRouteMirrorModeExpression])
	require.Equal(t, 32, modeCounts[UterRouteMirrorModeRatio])
	require.Equal(t, 8, modeCounts[UterRouteMirrorModePerCall])
	// 69 次 tier(...) 调用、13 个去重标签：每一个档位都必须进入镜像视图。
	require.Equal(t, 69, tierCalls)
	require.Len(t, uniqueTiers, 13)
	require.Equal(t, 2, timeMultiplier, "时间乘子单档必须全部支持")
	require.Equal(t, 2, timeSelected, "时间选档多档必须全部支持")
	require.Equal(t, 4, requestRules, "请求规则档必须全部支持")
	require.Equal(t, 14, lengthRules, "长度阈值档必须全部支持")
	require.Equal(t, 4, perSecond, "按秒档必须全部支持")

	// 46 个分组 × 6 个等级全部可解析，不能只支持当前单一折扣组。
	groupLevelResolved := 0
	for level := range snapshot.GroupGroupRatio {
		for group := range snapshot.GroupRatio {
			ratio, ok := l1.Policy.Resolve(level, group)
			require.True(t, ok, "分组等级必须可解析: %s/%s", level, group)
			require.Positive(t, ratio)
			groupLevelResolved++
		}
	}
	require.Equal(t, 46*6, groupLevelResolved)

	// 86 个模型 × 6 个等级全部可派生，且 E 模式每档都带逐维系数。
	modelLevelDerived := 0
	for _, item := range snapshot.Models {
		spec, ok := l1.Spec(item.ModelName)
		require.True(t, ok)
		for level := range snapshot.GroupGroupRatio {
			_, _, ok := UterRouteDiscountForModel(snapshot, item, level)
			require.True(t, ok, "模型分组必须可解析: %s/%s", item.ModelName, level)
			price := DeriveUterRouteMirrorPrice(snapshot, spec, level)
			require.Equal(t, UterRouteMirrorPriceOK, price.Status,
				"每个模型等级都必须可派生: %s/%s", item.ModelName, level)
			if spec.Mode == UterRouteMirrorModeExpression {
				wantTiers := len(billingexpr.InspectExpression(spec.Expression).TierLabels)
				require.Len(t, price.Tiers, wantTiers, "全部档位必须进入 L2: %s", item.ModelName)
				for _, tier := range price.Tiers {
					require.NotEmpty(t, tier.Dimensions, "每档必须保留逐维系数: %s/%s", item.ModelName, tier.Label)
				}
			}
			modelLevelDerived++
		}
	}
	require.Equal(t, 86*6, modelLevelDerived)

	// 时段不是展示标签：不同时刻必须真的改变计费表达式求值结果。
	timeEvaluated := 0
	for _, item := range snapshot.Models {
		if !uterRouteFullTimeRE.MatchString(item.BillingExpr) {
			continue
		}
		callCount := len(uterRouteFullTierCallRE.FindAllString(item.BillingExpr, -1))
		var lowAt, highAt time.Time
		if callCount == 1 {
			// 上海时间周六/周二 10:00，避开午间与夜间附加乘子。
			lowAt = time.Date(2026, 12, 12, 2, 0, 0, 0, time.UTC)
			highAt = time.Date(2026, 12, 8, 2, 0, 0, 0, time.UTC)
		} else {
			// month("UTC") 促销档与常态档。
			lowAt = time.Date(2026, 10, 20, 2, 0, 0, 0, time.UTC)
			highAt = time.Date(2026, 12, 11, 2, 0, 0, 0, time.UTC)
		}
		low, _, err := billingexpr.RunExprWithRequestAt(
			item.BillingExpr, billingexpr.TokenParams{P: 1, Len: 1}, billingexpr.RequestInput{}, lowAt,
		)
		require.NoError(t, err, "低谷时段必须可求值: %s", item.ModelName)
		high, _, err := billingexpr.RunExprWithRequestAt(
			item.BillingExpr, billingexpr.TokenParams{P: 1, Len: 1}, billingexpr.RequestInput{}, highAt,
		)
		require.NoError(t, err, "常规时段必须可求值: %s", item.ModelName)
		require.Less(t, low, high, "时段必须真实改变计费结果: %s", item.ModelName)
		timeEvaluated++
	}
	require.Equal(t, 4, timeEvaluated, "全部时段模型都必须参与真实求值")
}

func TestUterRouteMirrorPriceViewCompletenessOnLiveSnapshot(t *testing.T) {
	snapshot := loadUterRouteFullSupportSnapshot(t)
	l1, err := BuildUterRouteMirrorL1(snapshot)
	require.NoError(t, err)

	totalTiers, totalGroups := 0, 0
	for _, spec := range l1.Models {
		view := BuildUterRouteMirrorPriceView(snapshot, l1, spec)
		require.True(t, view.Completeness.OK(), "镜像视图必须完整: %s", spec.ModelName)
		require.Equal(t, "USD", view.Currency)
		require.False(t, view.FXApplied, "②/③/④镜像视图不得引入汇率换算")
		totalTiers += len(view.Tiers)
		totalGroups += len(view.GroupPrices)

		if spec.ModelName == "MiniMax-H3-Max" {
			labels := map[string]bool{}
			for _, tier := range view.Tiers {
				labels[tier.Label] = true
			}
			require.True(t, labels["480p"], "请求规则档 480p 必须进入视图")
			require.True(t, labels["768p"], "请求规则档 768p 必须进入视图")
			require.NotEmpty(t, view.Rules, "请求规则条件必须进入视图")
		}
	}
	require.Equal(t, 69, totalTiers, "全部档位必须进入 MirrorPriceView")
	require.GreaterOrEqual(t, totalGroups, 86*6, "每个模型的全部启用分组×等级都必须进入视图")
}

func TestUterRoutePricingRecordsWriteMirrorPriceView(t *testing.T) {
	snapshot := loadUterRouteFullSupportSnapshot(t)
	records, err := uterRouteChannelPricingRecordsWithMappingAndGroups(
		snapshot, 2000, []string{"MiniMax-H3-Max"}, "default", "", true,
	)
	require.NoError(t, err)
	require.Len(t, records, 1)

	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
	require.NotEmpty(t, official.MirrorPriceView, "价格行必须携带 L2 镜像视图")

	var view model.UterRouteMirrorPriceView
	require.NoError(t, common.UnmarshalJsonStr(string(official.MirrorPriceView), &view))
	require.True(t, view.Completeness.OK())
	require.NotEmpty(t, official.ChannelPriceTiers, "④渠道售价也必须写入多档真值")
	labels := map[string]bool{}
	for _, tier := range official.ChannelPriceTiers {
		labels[tier.RangeName] = true
	}
	require.True(t, labels["480p"] || labels["768p"])
}
