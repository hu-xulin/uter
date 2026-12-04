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
package model

import (
	"errors"
	"strings"
)

// 仲裁错误。全部为显式失败原因，调用方不得吞错后继续沿用旧数值。
var (
	ErrNotDerivedOfficialSource              = errors.New("source is not a derived official candidate")
	ErrDerivedCandidateRawEvidenceMissing    = errors.New("derived candidate lacks raw amount/currency/unit evidence")
	ErrDerivedCandidateFormulaVersionMissing = errors.New("derived candidate lacks formula/parameter version")
	ErrDerivedCandidateSourceRefMissing      = errors.New("derived candidate lacks source evidence reference")
	ErrOfficialEvidenceSourceMissing         = errors.New("official evidence source type is empty")
	ErrOfficialEvidenceNotPublishable        = errors.New("official evidence is not publishable")
	ErrOfficialEvidenceLowerPriority         = errors.New("incoming source has lower priority than existing evidence")
	ErrOfficialEvidenceConflict              = errors.New("same-tier official evidence conflicts on the same effective window")
	ErrOfficialEvidenceAlreadyVerified       = errors.New("existing verified evidence must not be overwritten by same-tier refresh")
)

// OfficialSourceDerivedFromUpstream 是原 18 章第四级「上游获取或计算得出的
// 官方参考价候选」的来源标记（第 1 章兼容修订 A）。
//
// 它必须与「上游账号实际采购报价」严格区分：后者只能进入 PROCUREMENT_COST，
// 绝不能因为数值与官网相同就写成官方价或标记官方已验证。
const OfficialSourceDerivedFromUpstream = "DERIVED_FROM_UPSTREAM"

// OfficialSourceTier 是官方价证据的来源优先级（数字越小越可信）。
// 该顺序必须与 service 层的采集顺序一致：厂商站点 → Models.dev → LiteLLM，
// 第四级是上游推导候选，永远排在最后。
type OfficialSourceTier int

const (
	// OfficialSourceTierUnknown 表示来源无法归类。仲裁时按最低可信处理。
	OfficialSourceTierUnknown OfficialSourceTier = 0
	// OfficialSourceTierVendorSite：模型厂商官方定价页 / 官方文档 / 官方 API。
	OfficialSourceTierVendorSite OfficialSourceTier = 1
	// OfficialSourceTierModelsDev：Models.dev 中能证明归属官方 Provider 的记录。
	OfficialSourceTierModelsDev OfficialSourceTier = 2
	// OfficialSourceTierLiteLLM：LiteLLM 中可追溯 provider/model 的定价记录。
	OfficialSourceTierLiteLLM OfficialSourceTier = 3
	// OfficialSourceTierDerived：上游获取或计算得出的官方参考价候选。
	OfficialSourceTierDerived OfficialSourceTier = 4
)

// String 返回稳定的可审计标识。
func (t OfficialSourceTier) String() string {
	switch t {
	case OfficialSourceTierVendorSite:
		return "VENDOR_OFFICIAL"
	case OfficialSourceTierModelsDev:
		return "MODELS_DEV"
	case OfficialSourceTierLiteLLM:
		return "LITELLM"
	case OfficialSourceTierDerived:
		return "DERIVED_FROM_UPSTREAM"
	default:
		return "UNKNOWN"
	}
}

// ClassifyOfficialSource 把来源标识归入四个优先级。
//
// 识别规则保守且显式：只有明确的聚合源与推导源被降级；其余非空来源
// （厂商定价页、官方 API、百炼帮助中心等）按最高优先级处理。来源身份是否
// 真的属于官方 Provider，由 Models.dev 门禁与 IsPublishable 的 SourceType
// 完整性校验负责，本函数不重复判断，也不放宽任何既有门禁。
func ClassifyOfficialSource(source string) OfficialSourceTier {
	key := strings.ToLower(strings.TrimSpace(source))
	if key == "" {
		return OfficialSourceTierUnknown
	}
	switch {
	case key == strings.ToLower(OfficialSourceDerivedFromUpstream),
		strings.Contains(key, "derived"),
		strings.Contains(key, "inferred"):
		return OfficialSourceTierDerived
	case strings.Contains(key, "models.dev"), strings.Contains(key, "modelsdev"):
		return OfficialSourceTierModelsDev
	case strings.Contains(key, "litellm"):
		return OfficialSourceTierLiteLLM
	default:
		return OfficialSourceTierVendorSite
	}
}

// IsDerivedOfficialSource 回答该来源是否为第四级推导候选。
func IsDerivedOfficialSource(source string) bool {
	return ClassifyOfficialSource(source) == OfficialSourceTierDerived
}

// DerivedCandidateStatus 是第四级候选被允许进入的最高状态。
//
// 第四级只是「兜底候选」：即使被采纳，也只能是 NEEDS_REVIEW（待人工复核），
// 绝不因为「有值」自动变成 VERIFIED，更不得发布为有效官方价。
func DerivedCandidateStatus() PriceVerificationStatus {
	return PriceVerificationNeedsReview
}

// ValidateDerivedCandidate 校验一条第四级候选是否具备可审计的最小证据。
//
// 必须保留：原始金额/币种/单位、推导公式或参数说明、来源定位、计算版本。
// 缺任何一项都不得进入候选流程（第 1 章兼容修订 D.4）。
func ValidateDerivedCandidate(e OfficialPriceEvidence) error {
	if !IsDerivedOfficialSource(e.SourceType) {
		return ErrNotDerivedOfficialSource
	}
	if strings.TrimSpace(e.RawValue) == "" || strings.TrimSpace(e.RawCurrency) == "" ||
		strings.TrimSpace(e.RawUnit) == "" {
		return ErrDerivedCandidateRawEvidenceMissing
	}
	if strings.TrimSpace(e.SourceVersion) == "" {
		return ErrDerivedCandidateFormulaVersionMissing
	}
	if strings.TrimSpace(e.RawEvidenceRef) == "" {
		return ErrDerivedCandidateSourceRefMissing
	}
	return nil
}

// OfficialEvidenceDecision 是仲裁结论，供调用方记录与审计。
type OfficialEvidenceDecision string

const (
	OfficialEvidenceAccept        OfficialEvidenceDecision = "ACCEPT"
	OfficialEvidenceAcceptDerived OfficialEvidenceDecision = "ACCEPT_DERIVED_CANDIDATE"
	OfficialEvidenceRejectLower   OfficialEvidenceDecision = "REJECT_LOWER_PRIORITY"
	OfficialEvidenceRejectInvalid OfficialEvidenceDecision = "REJECT_INVALID"
	OfficialEvidenceConflict      OfficialEvidenceDecision = "CONFLICT"
)

// ArbitrateOfficialEvidence 判定新证据能否替换已有证据（第 1 章 §4 仲裁规则）。
//
// 核心约束：
//   - 不可发布的 incoming 一律拒绝，低优先级永远不得覆盖高优先级；
//   - 第四级候选即使被采纳，也只能作为候选（ACCEPT_DERIVED_CANDIDATE），
//     且不得覆盖仍有效的高优先级证据；
//   - 同优先级、同有效区间且数值不同 → CONFLICT，阻断自动发布；
//   - 已有证据已过期时，允许被同或更高优先级替换，但绝不延长旧证据的有效期。
//
// existing 传 nil 表示当前没有有效证据。
func ArbitrateOfficialEvidence(incoming OfficialPriceEvidence, existing *OfficialPriceEvidence, now int64) (OfficialEvidenceDecision, error) {
	if strings.TrimSpace(incoming.SourceType) == "" {
		return OfficialEvidenceRejectInvalid, ErrOfficialEvidenceSourceMissing
	}
	incomingTier := ClassifyOfficialSource(incoming.SourceType)
	if incomingTier == OfficialSourceTierDerived {
		if err := ValidateDerivedCandidate(incoming); err != nil {
			return OfficialEvidenceRejectInvalid, err
		}
	}
	if !incoming.IsPublishable() && incomingTier != OfficialSourceTierDerived {
		return OfficialEvidenceRejectInvalid, ErrOfficialEvidenceNotPublishable
	}

	if existing == nil {
		if incomingTier == OfficialSourceTierDerived {
			return OfficialEvidenceAcceptDerived, nil
		}
		return OfficialEvidenceAccept, nil
	}

	existingTier := ClassifyOfficialSource(existing.SourceType)
	if incomingTier > existingTier {
		// 低优先级不得覆盖高优先级，哪怕对方已过期：过期应由门禁阻断使用，
		// 而不是用低优先级数值悄悄替换身份。
		return OfficialEvidenceRejectLower, ErrOfficialEvidenceLowerPriority
	}
	if incomingTier < existingTier {
		return OfficialEvidenceAccept, nil
	}
	// 同优先级：已有证据仍有效时，数值不同即冲突，不得静默覆盖。
	if existing.IsPublishable() && existing.EffectiveUntil > now {
		if strings.TrimSpace(existing.NormalizedUSD) != strings.TrimSpace(incoming.NormalizedUSD) {
			return OfficialEvidenceConflict, ErrOfficialEvidenceConflict
		}
		return OfficialEvidenceRejectLower, ErrOfficialEvidenceAlreadyVerified
	}
	if incomingTier == OfficialSourceTierDerived {
		return OfficialEvidenceAcceptDerived, nil
	}
	return OfficialEvidenceAccept, nil
}

// RefreshMustNotExtendExpiry 校验一次「同步成功」不得伪造新鲜度。
//
// 返回 true 表示调用方试图在证据内容未变化时延长 EffectiveUntil，必须拒绝。
// 只有拿到新的、可复核的证据（RawHash 变化）才允许设置新的有效期。
func RefreshMustNotExtendExpiry(previous, incoming OfficialPriceEvidence) bool {
	if strings.TrimSpace(incoming.RawHash) == "" {
		return true
	}
	if previous.RawHash == incoming.RawHash && incoming.EffectiveUntil > previous.EffectiveUntil {
		return true
	}
	return false
}
