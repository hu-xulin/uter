package service

import (
	"regexp"
	"sort"
	"strings"

	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

var (
	uterRouteViewTierRE     = regexp.MustCompile(`tier\s*\(`)
	uterRouteViewTimeRE     = regexp.MustCompile(`(weekday|hour|minute|month|day)\s*\(`)
	uterRouteViewRequestRE  = regexp.MustCompile(`(has|lower|param)\s*\(`)
	uterRouteViewLenRE      = regexp.MustCompile(`\blen\b`)
	uterRouteViewDurationRE = regexp.MustCompile(`\bduration\b`)
	uterRouteViewPerImageRE = regexp.MustCompile(`image_count|fixed\s*\(`)
)

// BuildUterRouteMirrorPriceView 从 L1 规范与 L2 派生生成唯一展示契约。
// 它只读 L0/L1 已通过门禁的原语，不写回 MirrorSpec，也不产生汇率换算。
func BuildUterRouteMirrorPriceView(
	snapshot *UpstreamSnapshot,
	l1 UterRouteMirrorL1,
	spec UterRouteMirrorModelSpec,
) model.UterRouteMirrorPriceView {
	view := model.UterRouteMirrorPriceView{
		ModelName:        spec.ModelName,
		Fingerprint:      l1.Fingerprint,
		PricingVersion:   l1.PricingVersion,
		SourcePath:       spec.RowPath,
		Mode:             string(spec.Mode),
		PriceTypes:       uterRouteMirrorPriceTypes(spec),
		Currency:         "USD",
		FXApplied:        false,
		RawExpression:    spec.Expression,
		ExpressionHash:   spec.ExpressionHash,
		ExpressionStatus: spec.ExpressionStatus,
		Rules:            uterRouteMirrorRules(spec),
		Catalogue:        toModelMirrorDims(spec.Dimensions),
		Metadata: model.UterRouteMirrorViewMetadata{
			VendorID:           spec.VendorID,
			OwnerBy:            spec.OwnerBy,
			EnableGroups:       append([]string(nil), spec.EnableGroups...),
			SupportedEndpoints: append([]string(nil), spec.SupportedEndpoints...),
		},
	}

	baseDims := spec.Dimensions
	if spec.Mode == UterRouteMirrorModeExpression {
		view.Tiers = make([]model.UterRouteMirrorViewTier, 0, len(spec.TierLabels))
		for _, tier := range parseUterRouteMirrorTiers(spec.Expression) {
			view.Tiers = append(view.Tiers, model.UterRouteMirrorViewTier{
				Label:      tier.Label,
				Body:       tier.Body,
				Dimensions: toModelMirrorDims(tier.Dimensions),
				Comparable: tier.Comparable,
			})
		}
	} else if spec.Mode == UterRouteMirrorModeRatio {
		baseDims = deriveUterRouteRatioCatalogue(spec)
		view.Catalogue = toModelMirrorDims(baseDims)
	}

	levels := make([]string, 0, len(snapshot.GroupGroupRatio))
	for level := range snapshot.GroupGroupRatio {
		levels = append(levels, level)
	}
	sort.Strings(levels)

	item, _ := findUterRouteModel(snapshot, spec.ModelName)
	for _, level := range levels {
		selectedGroup, selectedRatio, selectedOK := "", 0.0, false
		if okItem := item; okItem.ModelName != "" {
			selectedRatio, selectedGroup, selectedOK = UterRouteDiscountForModel(snapshot, okItem, level)
		}
		if selectedOK {
			view.SelectedGroups = append(view.SelectedGroups, model.UterRouteMirrorViewSelectedGroup{
				Level: level, Group: selectedGroup, Ratio: selectedRatio,
			})
		}
		for _, group := range spec.EnableGroups {
			ratio, ok := l1.Policy.Resolve(level, group)
			priced := model.UterRouteMirrorViewGroupPrice{
				Level: level, Group: group, Ratio: ratio, Billable: ok && ratio > 0,
			}
			if priced.Billable {
				priced.Dimensions = toModelMirrorDims(scaleUterRouteMirrorDimensions(baseDims, ratio))
			}
			view.GroupPrices = append(view.GroupPrices, priced)
		}
	}

	verbatimOK := true
	if spec.Mode == UterRouteMirrorModeExpression {
		verbatimOK = billingexpr.ValidatePricingExpression(spec.Expression).Status == billingexpr.ExpressionExecutable
	}
	view.Completeness = model.UterRouteMirrorViewCompleteness{
		ExpectedTierCalls: len(uterRouteViewTierRE.FindAllString(spec.Expression, -1)),
		ResolvedTierCalls: len(view.Tiers),
		ExpectedGroups:    len(spec.EnableGroups) * len(levels),
		ResolvedGroups:    len(view.GroupPrices),
		ExpectedLevels:    len(levels),
		SelectedGroups:    len(view.SelectedGroups),
		VerbatimOK:        verbatimOK,
	}
	return view
}

func toModelMirrorDims(dims []UterRouteMirrorDimension) []model.UterRouteMirrorViewDimension {
	if len(dims) == 0 {
		return nil
	}
	out := make([]model.UterRouteMirrorViewDimension, 0, len(dims))
	for _, dim := range dims {
		if !dim.Present {
			continue
		}
		out = append(out, model.UterRouteMirrorViewDimension{
			Key: dim.Key, Present: true, Value: dim.Value, Unit: dim.Unit, Source: dim.Source,
		})
	}
	return out
}

func uterRouteMirrorPriceTypes(spec UterRouteMirrorModelSpec) []string {
	switch spec.Mode {
	case UterRouteMirrorModeRatio:
		return []string{"倍率制"}
	case UterRouteMirrorModePerCall:
		return []string{"按次"}
	}
	expr := spec.Expression
	types := make([]string, 0, 4)
	if uterRouteViewTimeRE.MatchString(expr) {
		if len(uterRouteViewTierRE.FindAllString(expr, -1)) == 1 {
			types = append(types, "时间乘子")
		} else {
			types = append(types, "时间选档")
		}
	}
	if uterRouteViewRequestRE.MatchString(expr) {
		types = append(types, "请求规则")
	}
	if uterRouteViewLenRE.MatchString(expr) {
		types = append(types, "长度阈值")
	}
	if uterRouteViewDurationRE.MatchString(expr) {
		types = append(types, "按秒")
	}
	if uterRouteViewPerImageRE.MatchString(expr) {
		types = append(types, "按张")
	}
	if len(types) == 0 {
		types = append(types, "纯token")
	}
	return types
}

func uterRouteMirrorRules(spec UterRouteMirrorModelSpec) []model.UterRouteMirrorViewRule {
	if spec.Mode != UterRouteMirrorModeExpression {
		return nil
	}
	expr := spec.Expression
	checks := []struct {
		kind string
		re   *regexp.Regexp
	}{
		{kind: "时间", re: uterRouteViewTimeRE},
		{kind: "请求", re: uterRouteViewRequestRE},
		{kind: "长度", re: uterRouteViewLenRE},
		{kind: "按秒", re: uterRouteViewDurationRE},
		{kind: "按张", re: uterRouteViewPerImageRE},
	}
	rules := make([]model.UterRouteMirrorViewRule, 0, len(checks))
	for _, check := range checks {
		for _, condition := range check.re.FindAllString(expr, -1) {
			rules = append(rules, model.UterRouteMirrorViewRule{
				Kind: check.kind, Condition: strings.TrimSpace(condition),
				Source: spec.RowPath + ".billing_expr",
			})
		}
	}
	return rules
}
