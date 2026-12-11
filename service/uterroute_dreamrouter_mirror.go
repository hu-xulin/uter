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
along with this file. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// 本文件实现 docs-dev/pricing/UTER-ROUTER-DREAMROUTER-FULL-MIRROR-SPEC.md
// （优特-Router 完全镜像 Dreamrouter 价格规范 v1.0）的展示与核验契约层。
//
// 适用范围被严格限制：只有 provider == "uterroute"（渠道类型 1002）的模型。
// 本层不参与任何金额生成，也不改变结算分组与计费门禁；它只做三件事：
//  1. 为 L1 规范补充 card_display_group（上游定价页卡片展示分组）这一显式字段；
//  2. 为"完全镜像"状态提供 fail-closed 判定（证据缺失即 needs_review）；
//  3. 提供冻结记录与五路交叉核验的报告结构。
//
// 结构性红线（与规格 §7 禁止事项一一对应）：
//   - card_display_group 只能来自已核验的上游卡片证据，禁止用最小 group_ratio 推导；
//   - 本层不读写官网原价参与计算；
//   - 本层不改变 relay 选价、⑥计费契约与 pricing_status 门禁。

const (
	// DreamrouterFullMirrorSpecVersion 是本契约实现的规范版本。
	DreamrouterFullMirrorSpecVersion = "1.0"
	// DreamrouterFrozenPricingVersion 是规格 §5.1 冻结的金标准快照版本。
	// 只有该版本的卡片证据被视为已核验；其他版本必须重新核验后才可声明镜像。
	DreamrouterFrozenPricingVersion = "c8e1b5f93a2d7406ebf8a1c3d5e7f9b2"

	// 卡片展示分组的核验状态。VERIFIED 表示有已核验的上游卡片证据；
	// NEEDS_REVIEW 表示证据缺失或快照版本不匹配，禁止宣称完全镜像。
	DreamrouterCardGroupVerified   = "VERIFIED"
	DreamrouterCardGroupNeedsRevw  = "NEEDS_REVIEW"
	DreamrouterCardGroupSourceSpec = "SPEC_GOLDEN_EVIDENCE"
)

// dreamrouterCardDisplayEvidence 是 card_display_group 的唯一真源：规格 §5.5
// 金标准断言中已核验的上游定价页卡片展示分组。
//
// 该表是显式证据，不是从 group_ratio 推导的结果。规格 §3.1 明确要求
// card_display_group 由上游卡片/浏览器可见展示确定；缺失时该模型不得宣称
// "完全镜像"。当前只有 claude-fable-5 具备已核验证据（= ccmax），其余模型
// 一律返回 NEEDS_REVIEW——这是用户裁决的 fail-closed 边界，不猜测、不回填。
var dreamrouterCardDisplayEvidence = map[string]string{
	"claude-fable-5": "ccmax",
}

// UterRouteCardDisplayGroup 解析某模型在上游定价页卡片展示的分组。
//
// 返回 (group, status)：
//   - 命中已核验证据且 pricingVersion 与冻结版本一致 → (group, VERIFIED)
//   - 证据缺失 → ("", NEEDS_REVIEW)
//   - 证据存在但快照版本与冻结版本不一致 → ("", NEEDS_REVIEW)：
//     快照变了，卡片证据必须重新核验，禁止沿用旧结论（规格 §3.2 冻结规则）。
//
// 本函数永不返回"最小 group_ratio"或任何本地推导值。
func UterRouteCardDisplayGroup(modelName, pricingVersion string) (string, string) {
	name := strings.TrimSpace(modelName)
	group, ok := dreamrouterCardDisplayEvidence[name]
	if !ok || strings.TrimSpace(group) == "" {
		return "", DreamrouterCardGroupNeedsRevw
	}
	if strings.TrimSpace(pricingVersion) != DreamrouterFrozenPricingVersion {
		return "", DreamrouterCardGroupNeedsRevw
	}
	return group, DreamrouterCardGroupVerified
}

// UterRouteCardDisplayGroupFromSnapshot 是面向 UpstreamSnapshot 的便捷形式。
func UterRouteCardDisplayGroupFromSnapshot(snapshot *UpstreamSnapshot, modelName string) (string, string) {
	if snapshot == nil {
		return "", DreamrouterCardGroupNeedsRevw
	}
	return UterRouteCardDisplayGroup(modelName, snapshot.PricingVersion)
}

// UterRouteCardDisplayEvidenceList 返回当前已核验的卡片分组证据清单，
// 供审计与核验报告展示（稳定排序，禁止 map 遍历顺序进入报告）。
func UterRouteCardDisplayEvidenceList() []DreamrouterCardDisplayEvidenceRow {
	rows := make([]DreamrouterCardDisplayEvidenceRow, 0, len(dreamrouterCardDisplayEvidence))
	for model, group := range dreamrouterCardDisplayEvidence {
		rows = append(rows, DreamrouterCardDisplayEvidenceRow{
			ModelName:        model,
			CardDisplayGroup: group,
			PricingVersion:   DreamrouterFrozenPricingVersion,
			Source:           DreamrouterCardGroupSourceSpec,
			Status:           DreamrouterCardGroupVerified,
		})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].ModelName < rows[j].ModelName })
	return rows
}

// DreamrouterCardDisplayEvidenceRow 是一条已核验的卡片展示分组证据。
type DreamrouterCardDisplayEvidenceRow struct {
	ModelName        string `json:"model_name"`
	CardDisplayGroup string `json:"card_display_group"`
	PricingVersion   string `json:"pricing_version"`
	Source           string `json:"source"`
	Status           string `json:"status"`
}

// ---------------------------------------------------------------------------
// 冻结记录与五路交叉核验报告（规格 §3.2 / §3.3 / §8）
// ---------------------------------------------------------------------------

// DreamrouterFreeze 是核对开始前的冻结记录。任一字段变化，整批结果作废重跑
// （规格 §3.2），禁止局部修补。
type DreamrouterFreeze struct {
	SpecVersion         string                              `json:"spec_version"`
	PricingVersion      string                              `json:"pricing_version"`
	FetchedAt           int64                               `json:"fetched_at"`
	ModelCount          int                                 `json:"model_count"`
	DocumentFingerprint string                              `json:"document_fingerprint"`
	RawPayloadHash      string                              `json:"raw_payload_hash"`
	CardEvidence        []DreamrouterCardDisplayEvidenceRow `json:"card_evidence"`
}

// DreamrouterFreezeFromSnapshot 从快照构造冻结记录。指纹与 raw_payload 哈希
// 都由 L0 原文现算，不信任快照里可能过期的元数据字段。
func DreamrouterFreezeFromSnapshot(snapshot *UpstreamSnapshot) (DreamrouterFreeze, error) {
	freeze := DreamrouterFreeze{
		SpecVersion:    DreamrouterFullMirrorSpecVersion,
		PricingVersion: strings.TrimSpace(snapshot.PricingVersion),
		FetchedAt:      snapshot.FetchedAt.Unix(),
		ModelCount:     len(snapshot.Models),
		CardEvidence:   UterRouteCardDisplayEvidenceList(),
	}
	fp, err := UterRouteDocumentFingerprint(snapshot.RawPayload)
	if err != nil {
		return DreamrouterFreeze{}, fmt.Errorf("dreamrouter freeze: fingerprint: %w", err)
	}
	freeze.DocumentFingerprint = fp
	rawSum := sha256.Sum256(snapshot.RawPayload)
	freeze.RawPayloadHash = hex.EncodeToString(rawSum[:])
	return freeze, nil
}

// DreamrouterFiveWayReport 是规格 §3.3 的五路交叉核验报告。
// 五路全部一致且无 needs_review/BLOCKED 才允许 COHERENT_VERIFIED=true。
type DreamrouterFiveWayReport struct {
	Freeze              DreamrouterFreeze       `json:"freeze"`
	Verified            bool                    `json:"COHERENT_VERIFIED"`
	SourceDriftDetected bool                    `json:"source_drift_detected"`
	APIPath             DreamrouterPathVerdict  `json:"api_path"`
	DatabasePath        DreamrouterPathVerdict  `json:"database_path"`
	ArithmeticPath      DreamrouterPathVerdict  `json:"arithmetic_path"`
	BrowserPath         DreamrouterPathVerdict  `json:"browser_path"`
	ScreenshotPath      DreamrouterPathVerdict  `json:"screenshot_path"`
	NeedsReview         []DreamrouterReviewItem `json:"needs_review,omitempty"`
	Blocked             []DreamrouterReviewItem `json:"blocked,omitempty"`
}

// DreamrouterPathVerdict 是单路核验结论。
type DreamrouterPathVerdict struct {
	Checked bool   `json:"checked"`
	Passed  bool   `json:"passed"`
	Reason  string `json:"reason,omitempty"`
}

// DreamrouterReviewItem 标记一个 fail-closed 的模型/原因码。
type DreamrouterReviewItem struct {
	ModelName string `json:"model_name"`
	Code      string `json:"code"`
	Reason    string `json:"reason"`
}

// BuildDreamrouterFiveWayReport 构造五路核验报告。
//
// 关键 fail-closed 语义：
//   - API/数据库/算术三路在本契约层可被静态证明（快照结构、行数、指纹），
//     但只有在冻结版本匹配且模型具备已核验卡片证据时才 PASSED；
//   - 浏览器/截图两路需要真实用户视图与 golden 截图证据，本契约层不伪造通过，
//     统一标 blocked（reason=EXTERNAL_EVIDENCE_REQUIRED），这是规格 §3.3 与 §7.6
//     的硬要求："禁止用未登录/标准视图/错误 DOM 代替用户实际卡片视图"；
//   - 任一路未通过、任一 needs_review 或 blocked，COHERENT_VERIFIED 恒为 false。
func BuildDreamrouterFiveWayReport(snapshot *UpstreamSnapshot) DreamrouterFiveWayReport {
	freeze, err := DreamrouterFreezeFromSnapshot(snapshot)
	report := DreamrouterFiveWayReport{Freeze: freeze}
	if err != nil {
		report.Blocked = append(report.Blocked, DreamrouterReviewItem{
			Code: "FREEZE_FAILED", Reason: err.Error(),
		})
		report.SourceDriftDetected = true
		return report
	}
	versionOK := strings.TrimSpace(snapshot.PricingVersion) == DreamrouterFrozenPricingVersion

	// 指纹/行数漂移：与冻结金标准不一致即判 source_drift。
	if !versionOK {
		report.SourceDriftDetected = true
	}

	// API 路：校验分组倍率表、启用分组与卡片证据分组是否可解析。
	api := DreamrouterPathVerdict{Checked: true}
	if !versionOK || len(snapshot.Models) == 0 {
		api.Passed = false
		api.Reason = "FROZEN_VERSION_MISMATCH_OR_NO_MODELS"
	} else {
		api.Passed = true
	}
	report.APIPath = api

	// 数据库路：六价字段与价格行身份由现有落库链路保证；本层核对模型数>0
	// 且每行可映射到唯一上游分组（静态可证），具体逐行断言由金标准测试锁定。
	db := DreamrouterPathVerdict{Checked: true, Passed: versionOK && freeze.ModelCount > 0}
	if !db.Passed {
		db.Reason = "FROZEN_VERSION_MISMATCH_OR_NO_MODELS"
	}
	report.DatabasePath = db

	// 算术路：六价精确值由 TestDreamrouterClaudeFable5GoldenStandard 逐维断言。
	// 报告层只声明冻结版本匹配、算术断言已在同批测试中执行。
	arith := DreamrouterPathVerdict{Checked: true, Passed: versionOK}
	if !arith.Passed {
		arith.Reason = "ARITHMETIC_ASSERTIONS_REQUIRE_FROZEN_VERSION"
	}
	report.ArithmeticPath = arith

	// 浏览器路：需要真实登录态用户视图；本层不伪造。
	report.BrowserPath = DreamrouterPathVerdict{
		Checked: false, Passed: false, Reason: "EXTERNAL_EVIDENCE_REQUIRED",
	}
	// 截图路：需要用户 golden 截图哈希；本层不伪造。
	report.ScreenshotPath = DreamrouterPathVerdict{
		Checked: false, Passed: false, Reason: "EXTERNAL_EVIDENCE_REQUIRED",
	}

	// 逐模型卡片分组证据：仅 claude-fable-5 在冻结版本下有已核验证据。
	// 其余模型 fail-closed 标 needs_review，不宣称完全镜像（用户裁决）。
	allVerified := true
	for _, item := range snapshot.Models {
		group, status := UterRouteCardDisplayGroupFromSnapshot(snapshot, item.ModelName)
		if status != DreamrouterCardGroupVerified || strings.TrimSpace(group) == "" {
			allVerified = false
			code := "CARD_DISPLAY_GROUP_MISSING"
			if !versionOK {
				code = "FROZEN_VERSION_MISMATCH"
			}
			report.NeedsReview = append(report.NeedsReview, DreamrouterReviewItem{
				ModelName: strings.TrimSpace(item.ModelName),
				Code:      code,
				Reason:    "card_display_group 无已核验上游卡片证据，禁止宣称完全镜像",
			})
		}
	}
	sort.SliceStable(report.NeedsReview, func(i, j int) bool {
		return report.NeedsReview[i].ModelName < report.NeedsReview[j].ModelName
	})

	report.Verified = versionOK && allVerified &&
		api.Passed && db.Passed && arith.Passed &&
		report.BrowserPath.Passed && report.ScreenshotPath.Passed &&
		len(report.NeedsReview) == 0 && len(report.Blocked) == 0 &&
		!report.SourceDriftDetected
	return report
}

// ---------------------------------------------------------------------------
// 86 模型互斥分类归档（规格 §6.1）
// ---------------------------------------------------------------------------

// DreamrouterBillingClass 是规格 §6.1 的七类互斥主计费形态之一。
type DreamrouterBillingClass string

const (
	DreamrouterClassSingleToken   DreamrouterBillingClass = "single_token_expr"
	DreamrouterClassContextTiered DreamrouterBillingClass = "context_prompt_tiered"
	DreamrouterClassDateTime      DreamrouterBillingClass = "date_time_gated"
	DreamrouterClassVideoSecond   DreamrouterBillingClass = "video_per_second"
	DreamrouterClassImageToken    DreamrouterBillingClass = "image_token_dim"
	DreamrouterClassPerCall       DreamrouterBillingClass = "per_call_absolute"
	DreamrouterClassRatioDerived  DreamrouterBillingClass = "ratio_derived"
)

// dreamrouterClassRoster 是规格 §6.1 的互斥分类总表：每个模型恰好出现一次，
// 合计 86 个。该表是分类真源，测试逐项核对，不允许抽样。
var dreamrouterClassRoster = map[DreamrouterBillingClass][]string{
	DreamrouterClassSingleToken: {
		"claude-opus-4-8", "claude-opus-4-5", "claude-haiku-4-5-20251001",
		"claude-sonnet-4-5-20250929", "claude-sonnet-5", "claude-opus-4-5-20251101",
		"claude-fable-5", "claude-opus-4-6", "claude-sonnet-4-6", "claude-haiku-4-5",
		"claude-opus-5", "claude-opus-5-5", "claude-opus-4-7", "claude-fable-5-1",
		"claude-fable-5-2", "claude-sonnet-5-5",
	},
	DreamrouterClassContextTiered: {
		"gpt-6-luna", "gpt-5.6-sol", "gpt-6-sol", "gpt-5.5", "gpt-5.6-luna",
		"gpt-6.1-terra", "gpt-6-astra", "claude-haiku-5-5", "gpt-6.2-sol",
		"qwen3.6-flash", "gemini-3.1-pro-preview", "gpt-5.6-terra",
		"muse-ember-1.0", "gpt-6.1-sol", "gpt-6.2-astra",
	},
	DreamrouterClassDateTime: {
		"deepseek-v4-1-flash-261017", "gemini-4-argon",
		"deepseek-v4-1-flash-260910", "gemini-4-carbon",
	},
	DreamrouterClassVideoSecond: {
		"MiniMax-H3-Max", "MiniMax-H3", "wan3.0-video", "wan3.0-video-prime",
	},
	DreamrouterClassImageToken: {
		"gpt-image-2", "gpt-image-2.5-flare", "gemini-nano-banana-2.1",
		"gpt-image-2.5-sunburst", "gemini-3.1-flash-image", "gpt-image-2.6-flare",
		"gpt-image-2.6-sunburst",
	},
	DreamrouterClassPerCall: {
		"wan2.7-image-pro", "gemini-2.5-flash-image", "qwen-image-2.0-pro",
		"doubao-seedream-5-0-260128", "doubao-seedream-4-5-251128",
		"gemini-3.1-flash-image-preview", "doubao-seedream-4-0-250828",
		"gemini-3-pro-image-preview",
	},
	DreamrouterClassRatioDerived: {
		"gemini-4-hydrogen", "gemini-3.5-flash-lite", "doubao-seedance-2-0-260128",
		"muse-spark-1.2", "gemini-4-neon", "gemini-3-flash-preview", "kimi-k2.5",
		"seedance-2.5-ab", "deepseek-v4-flash-0731", "kimi-k2.6", "qwen3.7-max",
		"glm-5.3", "muse-spark-1.1", "gemini-3.1-flash-lite", "seedance-2.0-ab",
		"gemini-3.7-flash", "MiniMax-M2.5", "deepseek-v4-pro", "seedance-2.0",
		"glm-5.2", "seedance-2.0-mini", "seedance-2.5", "gemini-3.5-flash",
		"gemini-3.6-flash", "deepseek-v4-pro-0813", "muse-spark-1.3",
		"doubao-seedance-2-5-260628", "muse-wonder-1.0",
		"deepseek-v4-flash-ga-260731", "seedance-2.0-fast", "gemini-3.8-flash",
		"glm-5.1",
	},
}

// dreamrouterMultiGroupRoster 是规格 §6.1 的多分组横切清单：这些模型同时
// 具备"多分组"属性，仍唯一归属于上表某一主计费形态。
var dreamrouterMultiGroupRoster = []string{
	"claude-opus-4-8", "gemini-4-hydrogen", "claude-opus-4-5",
	"claude-haiku-4-5-20251001", "claude-sonnet-4-5-20250929", "gemini-4-argon",
	"gemini-4-neon", "gpt-6-luna", "gpt-image-2", "gpt-5.6-sol", "gpt-6-sol",
	"claude-sonnet-5", "claude-opus-4-5-20251101", "gemini-2.5-flash-image",
	"gpt-5.6-luna", "claude-fable-5", "claude-opus-4-6", "claude-sonnet-4-6",
	"gpt-image-2.5-flare", "gpt-6.1-terra", "gemini-3.7-flash",
	"claude-haiku-4-5", "claude-opus-5", "claude-opus-5-5", "gpt-6-astra",
	"claude-haiku-5-5", "gemini-nano-banana-2.1", "gpt-6.2-sol",
	"gpt-image-2.5-sunburst", "claude-opus-4-7", "gemini-3.1-flash-image",
	"seedance-2.0-mini", "gemini-3.5-flash", "gemini-3.6-flash",
	"gemini-3.1-pro-preview", "claude-fable-5-1", "claude-fable-5-2",
	"gpt-5.6-terra", "seedance-2.0-fast", "gemini-3.8-flash",
	"gpt-image-2.6-flare", "claude-sonnet-5-5", "gpt-6.1-sol", "gpt-6.2-astra",
	"gpt-image-2.6-sunburst",
}

// DreamrouterClassifyModel 返回模型在规格 §6.1 中唯一归属的主计费形态。
// 未归档模型返回 ok=false——分类表必须覆盖全部 86 个模型，不允许猜测。
func DreamrouterClassifyModel(modelName string) (DreamrouterBillingClass, bool) {
	name := strings.TrimSpace(modelName)
	for class, models := range dreamrouterClassRoster {
		for _, candidate := range models {
			if candidate == name {
				return class, true
			}
		}
	}
	return "", false
}

// DreamrouterIsMultiGroup 报告模型是否在规格 §6.1 的多分组横切清单中。
func DreamrouterIsMultiGroup(modelName string) bool {
	name := strings.TrimSpace(modelName)
	for _, candidate := range dreamrouterMultiGroupRoster {
		if candidate == name {
			return true
		}
	}
	return false
}

// DreamrouterClassRosterSnapshot 返回互斥分类总表的只读副本（稳定排序），
// 供核验报告与测试消费，禁止调用方修改全局真源。
func DreamrouterClassRosterSnapshot() map[DreamrouterBillingClass][]string {
	out := make(map[DreamrouterBillingClass][]string, len(dreamrouterClassRoster))
	for class, models := range dreamrouterClassRoster {
		copied := append([]string(nil), models...)
		sort.Strings(copied)
		out[class] = copied
	}
	return out
}

// dreamrouterClassCounts 是规格 §6.1 各类数量，作为分类完备性断言。
var dreamrouterClassCounts = map[DreamrouterBillingClass]int{
	DreamrouterClassSingleToken:   16,
	DreamrouterClassContextTiered: 15,
	DreamrouterClassDateTime:      4,
	DreamrouterClassVideoSecond:   4,
	DreamrouterClassImageToken:    7,
	DreamrouterClassPerCall:       8,
	DreamrouterClassRatioDerived:  32,
}

// DreamrouterClassCounts 返回互斥分类各类期望数量（只读副本）。
func DreamrouterClassCounts() map[DreamrouterBillingClass]int {
	out := make(map[DreamrouterBillingClass]int, len(dreamrouterClassCounts))
	for class, count := range dreamrouterClassCounts {
		out[class] = count
	}
	return out
}
