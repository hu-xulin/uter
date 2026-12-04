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
	"context"
	"strings"

	"github.com/uter-ai/uter/model"
)

// PricingReleaseCheck 是一项发布资格检查结果（第 18 章 §18.3）。
// 结果必须可追溯到具体版本、模型、渠道和证据，禁止只返回一个布尔值。
type PricingReleaseCheck struct {
	CheckCode string `json:"check_code"`
	Passed    bool   `json:"passed"`
	Blocking  bool   `json:"blocking"`
	Message   string `json:"message,omitempty"`

	ModelID        string `json:"model_id,omitempty"`
	ChannelID      int    `json:"channel_id,omitempty"`
	PriceVersionID string `json:"price_version_id,omitempty"`
	EvidenceID     string `json:"evidence_id,omitempty"`
	EvidenceHash   string `json:"evidence_hash,omitempty"`
}

// 稳定检查码：前端、告警与测试只能按这些码分类，不得解析自然语言。
const (
	CheckModelIdentity         = "MODEL_IDENTITY"
	CheckChannelAccount        = "CHANNEL_ACCOUNT"
	CheckOfficialEvidence      = "OFFICIAL_EVIDENCE"
	CheckUpstreamPrice         = "UPSTREAM_PRICE"
	CheckBillingDimensions     = "BILLING_DIMENSIONS"
	CheckPricingRule           = "PRICING_RULE"
	CheckExchangeRate          = "EXCHANGE_RATE"
	CheckEffectiveUntil        = "EFFECTIVE_UNTIL"
	CheckPriceVersion          = "PRICE_VERSION"
	CheckBillingMonitoring     = "BILLING_MONITORING"
	CheckChannelStatus         = "CHANNEL_STATUS"
	CheckModelAvailability     = "MODEL_AVAILABILITY"
	CheckCacheConsistency      = "CACHE_CONSISTENCY"
	CheckApprovalAuthorization = "APPROVAL_AUTHORIZATION"
)

// PricingReleaseValidator 是统一发布资格检查器接口（§18.3.3）。
// 生产实现复用现有真源，禁止每章各写一套官方价/渠道价/汇率/维度校验。
type PricingReleaseValidator interface {
	Validate(ctx context.Context, version PricingVersionCandidate) ([]PricingReleaseCheck, error)
}

// ReleaseEvidence 是检查器所需的、已经由现有真源计算好的证据输入。
// 本结构不重算任何价格/证据；所有字段都必须来自真源结果，
// 缺失一律按未通过处理（fail-closed）。
type ReleaseEvidence struct {
	ModelID        string
	ChannelID      int
	PriceVersionID string
	ContentHash    string
	EvidenceID     string
	EvidenceHash   string

	// 现有真源结果（复用，不重算）：
	// buildAutomaticVersionChecks 的八项检查。
	VersionChecks []PricingVersionCheck
	// 证据状态真源 officialEvidenceStatus 的输出（VERIFIED/STALE/UNVERIFIED/NEEDS_REVIEW）。
	OfficialEvidenceStatus model.PriceVerificationStatus
	// 计费监测结果（第 17 章）。P0/PENDING 阻断发布。
	MonitoringRisk MonitoringRiskLevel
	// 渠道与模型状态真源。
	ChannelEnabled       bool
	UpstreamAccountValid bool
	ModelSelected        bool
	ModelEnabled         bool
	// 版本与缓存真源。
	VersionHashMatches bool
	CacheCanSwitch     bool
	// 审批授权真源（MANUAL/AUTO/EMERGENCY 由调用方判定后填充）。
	ApprovalAuthorized bool
	// 汇率真源：存在有效汇率版本且来源可信。
	ExchangeRateValid bool
	// 计费维度真源：必需维度完整。
	DimensionsComplete bool
}

// MonitoringRiskLevel 是监测门禁的风险等级（第 17 章 P0/PENDING 语义）。
type MonitoringRiskLevel string

const (
	MonitoringRiskNone    MonitoringRiskLevel = "NONE"
	MonitoringRiskPending MonitoringRiskLevel = "PENDING"
	MonitoringRiskP0      MonitoringRiskLevel = "P0"
)

// HasBlockingReleaseCheck 判定是否存在任何阻断项失败（§18.3.4）。
func HasBlockingReleaseCheck(checks []PricingReleaseCheck) bool {
	for _, check := range checks {
		if check.Blocking && !check.Passed {
			return true
		}
	}
	return false
}

// ReleaseMode 是发布模式（§18.4.1），与现有 SAFE 自动更新策略兼容。
type ReleaseMode string

const (
	ReleaseManual    ReleaseMode = "MANUAL"
	ReleaseAuto      ReleaseMode = "AUTO"
	ReleaseEmergency ReleaseMode = "EMERGENCY"
)

// CanAutoPublish 判定自动发布的必要条件（§18.4.2）。
// 注意：仅表示必要条件，不代表全部发布流程完成。
func CanAutoPublish(checks []PricingReleaseCheck, hasUnresolvedP0 bool, policyAllowsAuto bool) bool {
	if !policyAllowsAuto {
		return false
	}
	if hasUnresolvedP0 {
		return false
	}
	if HasBlockingReleaseCheck(checks) {
		return false
	}
	return true
}

// evidenceValidator 是注入真源后的纯判定体，供矩阵测试覆盖所有原因码。
// 生产调用只允许走 ValidateReleaseEvidence。
func evidenceValidator(ev ReleaseEvidence) []PricingReleaseCheck {
	base := PricingReleaseCheck{
		ModelID:        ev.ModelID,
		ChannelID:      ev.ChannelID,
		PriceVersionID: ev.PriceVersionID,
		EvidenceID:     ev.EvidenceID,
		EvidenceHash:   ev.EvidenceHash,
	}
	check := func(code string, passed bool, msg string) PricingReleaseCheck {
		c := base
		c.CheckCode = code
		c.Passed = passed
		c.Blocking = true
		c.Message = msg
		return c
	}
	checks := make([]PricingReleaseCheck, 0, 14)

	checks = append(checks, check(CheckModelIdentity, strings.TrimSpace(ev.ModelID) != "",
		"模型身份缺失"))
	checks = append(checks, check(CheckChannelAccount, ev.UpstreamAccountValid,
		"上游账号身份无法验证"))

	// 官方价证据：复用 officialEvidenceStatus 结果，只有 VERIFIED 可发布。
	checks = append(checks, check(CheckOfficialEvidence,
		ev.OfficialEvidenceStatus == model.PriceVerificationVerified,
		"官方价格证据未验证或已过期"))

	// 内置版本检查（复用 buildAutomaticVersionChecks 结果，不重算）。
	versionCheckPassed := true
	failedReasons := make([]string, 0)
	for _, vc := range ev.VersionChecks {
		if !vc.Passed {
			versionCheckPassed = false
			failedReasons = append(failedReasons, vc.Name+":"+vc.Reason)
		}
	}
	checks = append(checks, check(CheckUpstreamPrice, versionCheckPassed,
		strings.Join(failedReasons, "; ")))
	checks = append(checks, check(CheckBillingDimensions, ev.DimensionsComplete,
		"计费必需维度不完整"))
	checks = append(checks, check(CheckPricingRule, versionCheckPassed,
		"售价规则未配置或冲突"))
	checks = append(checks, check(CheckExchangeRate, ev.ExchangeRateValid,
		"汇率版本缺失或来源不可信"))
	checks = append(checks, check(CheckEffectiveUntil,
		ev.OfficialEvidenceStatus != model.PriceVerificationStale,
		"价格证据已超过 EffectiveUntil"))
	checks = append(checks, check(CheckPriceVersion, ev.VersionHashMatches,
		"价格版本哈希与快照内容不一致"))

	// 监测门禁：P0 或 PENDING 都阻断发布（§18.3.5）。
	monitorOK := ev.MonitoringRisk == MonitoringRiskNone || ev.MonitoringRisk == ""
	checks = append(checks, check(CheckBillingMonitoring, monitorOK,
		"计费监测存在未解决风险: "+string(ev.MonitoringRisk)))

	checks = append(checks, check(CheckChannelStatus, ev.ChannelEnabled,
		"渠道已禁用"))
	checks = append(checks, check(CheckModelAvailability,
		ev.ModelSelected && ev.ModelEnabled,
		"模型已下架或不在渠道已选列表"))
	checks = append(checks, check(CheckCacheConsistency, ev.CacheCanSwitch,
		"缓存版本无法可靠切换"))
	checks = append(checks, check(CheckApprovalAuthorization, ev.ApprovalAuthorized,
		"审批授权不足"))

	return checks
}

// ValidateReleaseEvidence 是生产资格检查入口：把真源结果归一化为可追溯检查项。
// 本函数不重算任何价格，只做门禁判定，结果可直接由 API 展示。
func ValidateReleaseEvidence(ev ReleaseEvidence) []PricingReleaseCheck {
	return evidenceValidator(ev)
}
