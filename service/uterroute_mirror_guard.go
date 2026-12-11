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
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/parser"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

// 本文件实现设计 §9.2 / §11.1 的运行时门禁。所有校验都是纯函数，
// 接线点在 FetchUterRouteUpstream 之后、VerifyAndFilterPricingRecords 之前。
// 任一失败整批 fail-closed：保留旧版本，不写残缺行，不猜值补全。

var (
	// 快照实测维度标识符（设计 §4），扩展位仅预留、无证据不写入。
	uterRouteMirrorDimensions = map[string]bool{
		"p": true, "c": true, "cr": true, "cc": true, "cc1h": true,
		"duration": true, "img": true, "img_o": true,
		"len": true, "image_count": true,
		"weekday": true, "hour": true, "minute": true, "month": true, "day": true,
		"param": true, "header": true, "u": true,
	}
	// 设计 V6 函数白名单 + 引擎已支持且真实快照出现的函数。
	uterRouteMirrorFunctions = map[string]bool{
		"tier": true, "has": true, "lower": true, "fixed": true,
		"param": true, "month": true, "day": true, "weekday": true, "hour": true,
		"min": true, "max": true, "abs": true, "round": true, "int": true,
	}
	// 设计 §5：用户等级，折扣必须全部可解析。
	uterRouteMirrorLevels = []string{"default", "vip", "svip", "lvip", "duser", "claude-official"}
)

// UterRouteMirrorFailure 是一条可审计的门禁失败项。
type UterRouteMirrorFailure struct {
	Code   string `json:"code"`
	Model  string `json:"model,omitempty"`
	Field  string `json:"field,omitempty"`
	Reason string `json:"reason"`
}

// UterRouteMirrorReport 是门禁结果。OK=false 时禁止进入发布链路。
type UterRouteMirrorReport struct {
	OK             bool                     `json:"ok"`
	Fingerprint    string                   `json:"fingerprint,omitempty"`
	Models         int                      `json:"models"`
	ModeCounts     map[string]int           `json:"mode_counts,omitempty"`
	MultiUnitTiers []string                 `json:"multi_unit_tiers,omitempty"`
	Failures       []UterRouteMirrorFailure `json:"failures,omitempty"`
}

func (report *UterRouteMirrorReport) fail(code, model, field, reason string) {
	report.Failures = append(report.Failures, UterRouteMirrorFailure{
		Code: code, Model: model, Field: field, Reason: reason,
	})
}

// ValidateUterRouteMirror 对 L0 快照执行 V1~V28 运行时门禁。
func ValidateUterRouteMirror(snapshot *UpstreamSnapshot) UterRouteMirrorReport {
	report := UterRouteMirrorReport{
		OK:         true,
		ModeCounts: map[string]int{"E": 0, "R": 0, "P": 0},
	}
	if snapshot == nil {
		report.OK = false
		report.fail("SNAPSHOT_NIL", "", "", "上游快照为空")
		return report
	}
	if len(snapshot.Models) == 0 {
		report.OK = false
		report.fail("NO_MODELS", "", "", "上游快照没有可用模型")
		return report
	}
	report.Models = len(snapshot.Models)
	// 指纹直接从 L0 原文现算，不依赖任何额外落库字段；这样门禁与
	// UpstreamSnapshot 的结构演进解耦，也不会因历史快照缺字段而漏判。
	if len(snapshot.RawPayload) > 0 {
		if fingerprint, err := UterRouteDocumentFingerprint(snapshot.RawPayload); err == nil {
			report.Fingerprint = fingerprint
		}
	}
	if report.Fingerprint == "" {
		report.OK = false
		report.fail("FINGERPRINT_MISSING", "", "document_fingerprint", "全文档内容哈希缺失，禁止用版本串判同")
	}

	validateUterRouteGlobalTables(snapshot, &report)
	seenNames := make(map[string]bool, len(snapshot.Models))
	for _, item := range snapshot.Models {
		if seenNames[item.ModelName] {
			report.OK = false
			report.fail("DUPLICATE_MODEL", item.ModelName, "model_name", "上游模型名重复")
			continue
		}
		seenNames[item.ModelName] = true
		validateUterRouteModel(snapshot, item, &report)
	}
	sort.SliceStable(report.MultiUnitTiers, func(i, j int) bool {
		return report.MultiUnitTiers[i] < report.MultiUnitTiers[j]
	})
	validateUterRouteMirrorLayers(snapshot, &report)
	report.OK = len(report.Failures) == 0
	return report
}

// validateUterRouteMirrorLayers 把 L1/L2 的完整性纳入同一道运行时门禁：
// L1 必须可构建且逐字可回溯，每个模型 × 每个用户等级都必须能派生出价格。
// 任一不满足即整批 fail-closed，保留上一版可用价格。
func validateUterRouteMirrorLayers(snapshot *UpstreamSnapshot, report *UterRouteMirrorReport) {
	l1, err := BuildUterRouteMirrorL1(snapshot)
	if err != nil {
		report.OK = false
		report.fail("L1_BUILD_FAILED", "", "l1", err.Error())
		return
	}
	for _, failure := range l1.VerifyVerbatim(snapshot) {
		report.OK = false
		report.fail(failure.Code, failure.Model, failure.Field, failure.Reason)
	}
	for _, spec := range l1.Models {
		view := BuildUterRouteMirrorPriceView(snapshot, l1, spec)
		if !view.Completeness.OK() {
			report.OK = false
			report.fail("L2_VIEW_INCOMPLETE", spec.ModelName, "mirror_price_view",
				"expected_tier="+strconv.Itoa(view.Completeness.ExpectedTierCalls)+
					" resolved_tier="+strconv.Itoa(view.Completeness.ResolvedTierCalls)+
					" expected_group="+strconv.Itoa(view.Completeness.ExpectedGroups)+
					" resolved_group="+strconv.Itoa(view.Completeness.ResolvedGroups))
		}
		for _, level := range uterRouteMirrorLevels {
			price := DeriveUterRouteMirrorPrice(snapshot, spec, level)
			if price.Status == UterRouteMirrorPriceOK {
				continue
			}
			report.OK = false
			report.fail("L2_DERIVE_FAILED", spec.ModelName, "level."+level, price.Status)
		}
	}
}

func validateUterRouteGlobalTables(snapshot *UpstreamSnapshot, report *UterRouteMirrorReport) {
	for group, ratio := range snapshot.GroupRatio {
		if !validUpstreamRatio(ratio) {
			report.OK = false
			report.fail("INVALID_GROUP_RATIO", "", "group_ratio."+group, "分组倍率非正/NaN/Inf")
		}
	}
	for level, groups := range snapshot.GroupGroupRatio {
		if !uterRouteMirrorLevelKnown(level) {
			// 上游新增等级不是错误：择组每次抓取重新识别，不把快照数字写死。
			continue
		}
		for group, ratio := range groups {
			if !validUpstreamRatio(ratio) {
				report.OK = false
				report.fail("INVALID_LEVEL_RATIO", "", "group_group_ratio."+level+"."+group, "等级倍率非正/NaN/Inf")
			}
		}
	}
	for _, group := range snapshot.AutoGroups {
		if strings.TrimSpace(group) == "" {
			report.OK = false
			report.fail("EMPTY_AUTO_GROUP", "", "auto_groups", "权威分组链含空组名")
		}
	}
}

func uterRouteMirrorLevelKnown(level string) bool {
	for _, known := range uterRouteMirrorLevels {
		if known == level {
			return true
		}
	}
	return false
}

func validateUterRouteModel(snapshot *UpstreamSnapshot, item UpstreamModelRecord, report *UterRouteMirrorReport) {
	name := item.ModelName
	if strings.TrimSpace(name) == "" {
		report.OK = false
		report.fail("EMPTY_MODEL_NAME", "", "model_name", "模型名为空")
		return
	}
	if item.QuotaType != 0 && item.QuotaType != 1 {
		report.OK = false
		report.fail("INVALID_QUOTA_TYPE", name, "quota_type", "quota_type 仅允许 0/1")
	}
	hasExpr := strings.TrimSpace(item.BillingExpr) != ""
	tieredMode := strings.EqualFold(strings.TrimSpace(item.BillingMode), "tiered_expr")
	if hasExpr && !tieredMode {
		report.OK = false
		report.fail("MODE_NO_HIT", name, "billing_mode", "存在表达式但 billing_mode 非 tiered_expr")
	}
	mode := "R"
	switch {
	case hasExpr && tieredMode:
		mode = "E"
	case item.QuotaType == 1:
		mode = "P"
	}
	report.ModeCounts[mode]++

	switch mode {
	case "E":
		validateUterRouteExpression(item, report)
	case "R":
		validateUterRouteRatios(item, report)
	case "P":
		if item.ModelPrice == nil || !finiteNonNegative(*item.ModelPrice) {
			report.OK = false
			report.fail("INVALID_MODEL_PRICE", name, "model_price", "按次价缺失或非法")
		}
	}

	// 逐字回溯：每个 L1 字段必须能反查到 L0 原始行的同一值。
	validateUterRouteVerbatim(item, report)

	// 折扣完备：每模型 × 6 等级经两级回退均能取值。
	for _, level := range uterRouteMirrorLevels {
		if _, _, ok := UterRouteDiscountForModel(snapshot, item, level); !ok {
			report.OK = false
			report.fail("DISCOUNT_UNRESOLVED", name, "group_ratio."+level, fmt.Sprintf("等级 %s 无可用分组倍率", level))
		}
	}
}

func validateUterRouteExpression(item UpstreamModelRecord, report *UterRouteMirrorReport) {
	validation := billingexpr.ValidatePricingExpression(item.BillingExpr)
	if validation.Status != billingexpr.ExpressionExecutable {
		report.OK = false
		report.fail("EXPR_NOT_EXECUTABLE", item.ModelName, "billing_expr", validation.Status+": "+validation.Error)
		return
	}
	for variable := range validation.UsedVars {
		if !uterRouteMirrorDimensions[variable] &&
			!uterRouteMirrorFunctions[variable] &&
			variable != "true" && variable != "false" {
			report.OK = false
			report.fail("UNKNOWN_IDENTIFIER", item.ModelName, "billing_expr", "未识别计价标识符 "+variable)
		}
	}
	metadata := billingexpr.InspectExpression(item.BillingExpr)
	for _, label := range metadata.TierLabels {
		if !uterRouteMirrorTierKnown(label) {
			report.OK = false
			report.fail("UNKNOWN_TIER", item.ModelName, "billing_expr", "未识别档位 "+label)
		}
	}
	for _, function := range collectUterRouteCallFunctions(item.BillingExpr) {
		if !uterRouteMirrorFunctions[function] {
			report.OK = false
			report.fail("UNKNOWN_FUNCTION", item.ModelName, "billing_expr", "未识别函数 "+function)
		}
	}
	// V27：多单位档位只允许逐维度派生，不生成单一标量价。
	first := billingexpr.ParseFirstTier(item.BillingExpr)
	if first.OK && first.UnitAmount <= 0 {
		report.MultiUnitTiers = append(report.MultiUnitTiers, item.ModelName)
	}
}

func uterRouteMirrorTierKnown(label string) bool {
	switch label {
	case "standard", "long_context", "base", "short", "long", "tier_2",
		"discount", "peak", "2k", "768p", "720p", "480p", "1080p":
		return true
	}
	return false
}

func collectUterRouteCallFunctions(expression string) []string {
	if strings.TrimSpace(expression) == "" {
		return nil
	}
	tree, err := parser.Parse(expression)
	if err != nil {
		return nil
	}
	found := make(map[string]bool)
	ast.Find(tree.Node, func(node ast.Node) bool {
		call, ok := node.(*ast.CallNode)
		if !ok {
			return false
		}
		if callee, ok := call.Callee.(*ast.IdentifierNode); ok {
			found[callee.Value] = true
		}
		return false
	})
	out := make([]string, 0, len(found))
	for name := range found {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func validateUterRouteRatios(item UpstreamModelRecord, report *UterRouteMirrorReport) {
	ratioFields := map[string]*float64{
		"model_ratio": item.ModelRatio, "completion_ratio": item.CompletionRatio,
		"cache_ratio": item.CacheRatio, "create_cache_ratio": item.CreateCacheRatio,
		"image_ratio": item.ImageRatio, "audio_ratio": item.AudioRatio,
		"cache_storage_price": item.CacheStoragePriceUSD,
	}
	for field, value := range ratioFields {
		if value != nil && !finiteNonNegative(*value) {
			report.OK = false
			report.fail("INVALID_RATIO", item.ModelName, field, "倍率/单价非有限值或为负")
		}
	}
}

func finiteNonNegative(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0
}

func validateUterRouteVerbatim(item UpstreamModelRecord, report *UterRouteMirrorReport) {
	if len(item.RawUpstream) == 0 {
		report.OK = false
		report.fail("RAW_UPSTREAM_MISSING", item.ModelName, "raw_upstream", "行级原文缺失，无法逐字回溯")
		return
	}
	decoder := json.NewDecoder(bytes.NewReader(item.RawUpstream))
	decoder.UseNumber()
	var raw map[string]any
	if err := decoder.Decode(&raw); err != nil {
		report.OK = false
		report.fail("RAW_UPSTREAM_INVALID", item.ModelName, "raw_upstream", err.Error())
		return
	}
	checks := []struct {
		field string
		want  any
	}{
		{"model_name", item.ModelName},
		{"quota_type", item.QuotaType},
		{"billing_mode", item.BillingMode},
		{"billing_expr", item.BillingExpr},
		{"model_ratio", item.ModelRatio},
		{"model_price", item.ModelPrice},
		{"completion_ratio", item.CompletionRatio},
		{"cache_ratio", item.CacheRatio},
		{"create_cache_ratio", item.CreateCacheRatio},
		{"cache_storage_price", item.CacheStoragePriceUSD},
		{"image_ratio", item.ImageRatio},
		{"audio_ratio", item.AudioRatio},
		{"pricing_version", item.PricingVersion},
	}
	for _, check := range checks {
		rawValue, exists := raw[check.field]
		if !exists {
			continue // 上游缺省维度：稀疏显式，不是错误
		}
		wantText, ok := canonicalUterRouteTyped(check.want)
		if !ok {
			continue
		}
		if canonicalUterRouteText(rawValue) != wantText {
			report.OK = false
			report.fail("VERBATIM_MISMATCH", item.ModelName, check.field, "L1 值与 L0 原文不一致")
		}
	}
}

// canonicalUterRouteTyped 把 Go 侧 L1 值转成与 L0 相同的 canonical 文本。
func canonicalUterRouteTyped(value any) (string, bool) {
	switch typed := value.(type) {
	case nil:
		return "null", true
	case string:
		if typed == "" {
			return "", false // 空字符串是 L1 的“未设置”，不参与缺省字段比对
		}
		return canonicalUterRouteText(typed), true
	case int:
		return canonicalUterRouteText(json.Number(strconv.Itoa(typed))), true
	case *float64:
		if typed == nil {
			return "", false
		}
		return canonicalUterRouteText(json.Number(strconv.FormatFloat(*typed, 'g', -1, 64))), true
	default:
		return "", false
	}
}

// UterRouteMirrorFailureText 生成一条可直接写进告警/状态的可读原因。
func UterRouteMirrorFailureText(report UterRouteMirrorReport) string {
	if report.OK {
		return ""
	}
	parts := make([]string, 0, len(report.Failures))
	for _, failure := range report.Failures {
		parts = append(parts, fmt.Sprintf("%s(%s/%s): %s", failure.Code, failure.Model, failure.Field, failure.Reason))
	}
	return strings.Join(parts, "; ")
}
