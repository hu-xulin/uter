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
	"fmt"
	"strconv"
	"strings"
)

// PurchaseCostStatus 是采购成本的真实性分类（第 11 章 §11.1）。
//
// 只有 UPSTREAM_CONFIRMED 与 MANUAL_CONFIRMED 允许参与正式利润计算；
// 两类估算与 UNKNOWN 一律禁止。空值/未知值 fail-closed 到 UNKNOWN，
// 绝不因为历史记录缺失状态就默认为已确认。
type PurchaseCostStatus string

const (
	PurchaseCostUnknown            PurchaseCostStatus = "UNKNOWN"
	PurchaseCostUpstreamConfirmed  PurchaseCostStatus = "UPSTREAM_CONFIRMED"
	PurchaseCostManualConfirmed    PurchaseCostStatus = "MANUAL_CONFIRMED"
	PurchaseCostCalculatedEstimate PurchaseCostStatus = "CALCULATED_ESTIMATE"
	PurchaseCostInferredEstimate   PurchaseCostStatus = "INFERRED_ESTIMATE"
)

// ParsePurchaseCostStatus 解析采购成本状态。未知/空值 fail-closed 到 UNKNOWN。
func ParsePurchaseCostStatus(raw string) PurchaseCostStatus {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case string(PurchaseCostUpstreamConfirmed):
		return PurchaseCostUpstreamConfirmed
	case string(PurchaseCostManualConfirmed):
		return PurchaseCostManualConfirmed
	case string(PurchaseCostCalculatedEstimate):
		return PurchaseCostCalculatedEstimate
	case string(PurchaseCostInferredEstimate):
		return PurchaseCostInferredEstimate
	default:
		return PurchaseCostUnknown
	}
}

// IsConfirmed 回答该状态是否为可进入利润计算的真实确认成本。
func (s PurchaseCostStatus) IsConfirmed() bool {
	return s == PurchaseCostUpstreamConfirmed || s == PurchaseCostManualConfirmed
}

// IsEstimate 回答该状态是否为估算值。
func (s PurchaseCostStatus) IsEstimate() bool {
	return s == PurchaseCostCalculatedEstimate || s == PurchaseCostInferredEstimate
}

// 采购成本不可用原因（第 11 章 §11.5）。不可用不等于零成本，也不得静默
// 用官方价、历史成本或其他渠道成本替代。
type CostUnavailableStatus string

const (
	CostAvailable            CostUnavailableStatus = "COST_AVAILABLE"
	CostMissing              CostUnavailableStatus = "COST_MISSING"
	CostExpired              CostUnavailableStatus = "COST_EXPIRED"
	CostUnverified           CostUnavailableStatus = "COST_UNVERIFIED"
	CostEstimatedOnly        CostUnavailableStatus = "COST_ESTIMATED_ONLY"
	CostConflict             CostUnavailableStatus = "COST_CONFLICT"
	CostIdentityMismatch     CostUnavailableStatus = "COST_IDENTITY_MISMATCH"
	CostAuthorizationMissing CostUnavailableStatus = "COST_AUTHORIZATION_MISSING"
)

// IsAvailable 回答该状态是否代表一条可用于利润计算的真实成本。
func (s CostUnavailableStatus) IsAvailable() bool { return s == CostAvailable }

// PurchaseCostResult 是成本读取路径对外的统一结果（第 11 章 §11.5）。
// Available=false 时 Amount/Currency 必须视为无意义，调用方禁止按零成本处理。
type PurchaseCostResult struct {
	Available bool                  `json:"available"`
	Status    CostUnavailableStatus `json:"status"`
	Amount    string                `json:"amount,omitempty"`
	Currency  string                `json:"currency,omitempty"`
	Reason    string                `json:"reason,omitempty"`
}

// UnavailableCost 构造一条明确的不可用成本结果，禁止返回"零成本"。
func UnavailableCost(status CostUnavailableStatus, reason string) PurchaseCostResult {
	return PurchaseCostResult{Available: false, Status: status, Reason: reason}
}

// PurchaseCostAuditAction 是人工成本操作的审计动作集合。
const (
	PurchaseCostAuditManualConfirm  = "MANUAL_CONFIRM"
	PurchaseCostAuditManualUpdate   = "MANUAL_UPDATE"
	PurchaseCostAuditEvidenceRevoke = "EVIDENCE_REVOKE"
	PurchaseCostAuditUpgrade        = "ESTIMATE_UPGRADE"
)

// PurchaseCostRecord 是一条采购成本的真实性记录（第 11 章 §11.1.3）。
// 金额以十进制字符串传输，解析使用项目高精度 Money 类型，禁止 float 持久化。
type PurchaseCostRecord struct {
	ChannelID       int64
	ModelKey        string
	Dimension       string
	ConditionKey    string
	Amount          string
	Currency        string
	BillingUnit     string
	Status          PurchaseCostStatus
	SourceType      string
	SourceReference string
	EvidenceID      string
	EvidenceHash    string
	// Authorization 是人工确认的授权依据；MANUAL_CONFIRMED 必填。
	Authorization  string
	AccountID      string
	EffectiveFrom  int64
	EffectiveUntil int64
	VerifiedAt     int64
	UpdatedAt      int64
}

// IsPurchaseCostEligibleForProfit 是采购成本能否进入正式利润计算的统一资格判据
// （第 11 章 §11.1.4）。所有调用方必须复用本函数，禁止自行拼接条件绕过。
//
// 这是施工单 §11.1.4 定义的最低资格条件：
//  1. 状态必须是真实确认态；
//  2. 身份、金额、币种、计费单位、证据不得缺失，金额必须能按十进制解析；
//  3. 有效期必须覆盖 now，且 VerifiedAt 不得由调用方伪造成当前时间（必须 >0 且 <= now）。
//
// 来源授权（MANUAL 的授权依据、UPSTREAM 的账号与来源引用）属于写入/升级路径的
// 额外门禁，由 DecideIncomingPurchaseCost 与 §11.3 的授权函数强制执行；
// 金额解析、证据真实性、模型身份、维度完整性由本函数统一判定，避免两套口径。
func IsPurchaseCostEligibleForProfit(cost PurchaseCostRecord, now int64) bool {
	return purchaseCostEligibility(cost, now) == nil
}

// PurchaseCostEligibilityReason 返回不合格的具体原因码，供管理端展示与发布门禁记录。
// 合格返回空字符串。与 IsPurchaseCostEligibleForProfit 共用同一判据，不会出现两套结论。
func PurchaseCostEligibilityReason(cost PurchaseCostRecord, now int64) string {
	if err := purchaseCostEligibility(cost, now); err != nil {
		return err.Error()
	}
	return ""
}

var (
	errCostStatusNotConfirmed    = errors.New("cost_status_not_confirmed")
	errCostAmountMissing         = errors.New("cost_amount_missing")
	errCostAmountInvalid         = errors.New("cost_amount_invalid")
	errCostCurrencyMissing       = errors.New("cost_currency_missing")
	errCostUnitMissing           = errors.New("cost_billing_unit_missing")
	errCostModelMissing          = errors.New("cost_model_identity_missing")
	errCostEvidenceIDMissing     = errors.New("cost_evidence_id_missing")
	errCostEvidenceHashMissing   = errors.New("cost_evidence_hash_missing")
	errCostVerifiedAtMissing     = errors.New("cost_verified_at_missing")
	errCostVerifiedAtFuture      = errors.New("cost_verified_at_future")
	errCostEffectiveFromMissing  = errors.New("cost_effective_from_missing")
	errCostEffectiveUntilMissing = errors.New("cost_effective_until_missing")
	errCostNotYetEffective       = errors.New("cost_not_yet_effective")
	errCostExpired               = errors.New("cost_expired")
	// 来源授权校验属于写入/升级路径（§11.3），不是 IsPurchaseCostEligibleForProfit
	// 的最低资格条件；二者共用资格函数，授权在 DecideIncomingPurchaseCost 强制执行。
	errCostAuthorizationMissing = errors.New("cost_authorization_missing")
	errCostSourceRefMissing     = errors.New("cost_source_reference_missing")
	errCostAccountMissing       = errors.New("cost_account_identity_missing")
)

func purchaseCostEligibility(cost PurchaseCostRecord, now int64) error {
	if !cost.Status.IsConfirmed() {
		return errCostStatusNotConfirmed
	}
	if strings.TrimSpace(cost.Amount) == "" {
		return errCostAmountMissing
	}
	if _, err := ParseMoneyStrict(cost.Amount); err != nil {
		return errCostAmountInvalid
	}
	if strings.TrimSpace(cost.Currency) == "" {
		return errCostCurrencyMissing
	}
	if strings.TrimSpace(cost.BillingUnit) == "" {
		return errCostUnitMissing
	}
	if strings.TrimSpace(cost.ModelKey) == "" {
		return errCostModelMissing
	}
	if strings.TrimSpace(cost.EvidenceID) == "" {
		return errCostEvidenceIDMissing
	}
	if strings.TrimSpace(cost.EvidenceHash) == "" {
		return errCostEvidenceHashMissing
	}
	if cost.VerifiedAt <= 0 {
		return errCostVerifiedAtMissing
	}
	if cost.VerifiedAt > now {
		return errCostVerifiedAtFuture
	}
	if cost.EffectiveFrom <= 0 {
		return errCostEffectiveFromMissing
	}
	if cost.EffectiveUntil <= 0 {
		return errCostEffectiveUntilMissing
	}
	if cost.EffectiveFrom > now {
		return errCostNotYetEffective
	}
	if cost.EffectiveUntil <= now {
		return errCostExpired
	}
	return nil
}

// ValidatePurchaseCostAuthorization 是写入/升级路径的来源授权校验（§11.3）。
// 它与最低资格函数分开：利润读取只判断"这条成本是否具备真实成本资格"，
// 而"谁有权把它写成确认成本"在写入时强制。MANUAL 需要授权依据，
// UPSTREAM 需要上游账号身份与来源引用。
func ValidatePurchaseCostAuthorization(cost PurchaseCostRecord) error {
	if !cost.Status.IsConfirmed() {
		return errCostStatusNotConfirmed
	}
	switch cost.Status {
	case PurchaseCostManualConfirmed:
		if strings.TrimSpace(cost.Authorization) == "" {
			return errCostAuthorizationMissing
		}
	case PurchaseCostUpstreamConfirmed:
		if strings.TrimSpace(cost.SourceReference) == "" {
			return errCostSourceRefMissing
		}
		if strings.TrimSpace(cost.AccountID) == "" {
			return errCostAccountMissing
		}
	}
	return nil
}

// EvaluatePurchaseCostResult 把一条成本记录转换成统一的读取结果。
// 任何不合格情形都返回明确的不可用原因，绝不返回零成本。
func EvaluatePurchaseCostResult(cost PurchaseCostRecord, now int64) PurchaseCostResult {
	if err := purchaseCostEligibility(cost, now); err != nil {
		status := costUnavailableStatusFor(cost, err, now)
		return UnavailableCost(status, err.Error())
	}
	return PurchaseCostResult{
		Available: true,
		Status:    CostAvailable,
		Amount:    cost.Amount,
		Currency:  cost.Currency,
	}
}

// costUnavailableStatusFor 把资格错误归类到稳定的不可用状态。
func costUnavailableStatusFor(cost PurchaseCostRecord, err error, now int64) CostUnavailableStatus {
	switch {
	case cost.Status.IsEstimate():
		return CostEstimatedOnly
	case err == errCostStatusNotConfirmed:
		return CostUnverified
	case err == errCostExpired:
		return CostExpired
	case err == errCostAuthorizationMissing:
		return CostAuthorizationMissing
	case err == errCostEvidenceIDMissing || err == errCostEvidenceHashMissing ||
		err == errCostVerifiedAtMissing || err == errCostVerifiedAtFuture:
		return CostUnverified
	case err == errCostModelMissing:
		return CostIdentityMismatch
	case err == errCostNotYetEffective:
		return CostUnverified
	default:
		return CostUnverified
	}
}

// PurchaseCostIdentity 是采购成本的唯一身份键（第 11 章 §11.4）。
// 金额、更新时间不得加入身份键；不同渠道、账号、模型、维度、条件不得串用。
type PurchaseCostIdentity struct {
	Provider     string
	ChannelID    int64
	AccountID    string
	ModelKey     string
	Dimension    string
	BillingUnit  string
	TierKey      string
	Region       string
	Deployment   string
	ServiceTier  string
	ConditionKey string
}

const purchaseCostIdentityEmpty = "\x01empty"

// normalizePurchaseCostIdentityPart 规范化身份字段：去空白、统一小写、把分隔符
// 替换成不会与 NUL 分隔冲突的字符。空值用显式哨兵保留位置，不折叠成默认值。
func normalizePurchaseCostIdentityPart(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return purchaseCostIdentityEmpty
	}
	return strings.NewReplacer("\x00", "!", "\n", " ", "\r", " ", "\t", " ").Replace(value)
}

// PurchaseCostIdentityKey 生成稳定身份键。字段顺序固定，绝不使用 map 迭代。
// ChannelID 与 Region/Deployment 等空值场景都能保持位置，不会互相折叠。
func PurchaseCostIdentityKey(id PurchaseCostIdentity) string {
	parts := []string{
		normalizePurchaseCostIdentityPart(id.Provider),
		strconv.FormatInt(id.ChannelID, 10),
		normalizePurchaseCostIdentityPart(id.AccountID),
		normalizePurchaseCostIdentityPart(id.ModelKey),
		normalizePurchaseCostIdentityPart(id.Dimension),
		normalizePurchaseCostIdentityPart(id.BillingUnit),
		normalizePurchaseCostIdentityPart(id.TierKey),
		normalizePurchaseCostIdentityPart(id.Region),
		normalizePurchaseCostIdentityPart(id.Deployment),
		normalizePurchaseCostIdentityPart(id.ServiceTier),
		normalizePurchaseCostIdentityPart(id.ConditionKey),
	}
	return strings.Join(parts, "\x00")
}

// PurchaseCostEstimate 是自动估算的独立记录（第 11 章 §11.2.3）。
// 估算记录不得与正式采购成本共用可互相覆盖的字段。
type PurchaseCostEstimate struct {
	EstimateID       string
	ChannelID        int64
	ModelKey         string
	Dimension        string
	ConditionKey     string
	EstimatedAmount  string
	Currency         string
	BillingUnit      string
	AlgorithmVersion string
	InputEvidenceIDs []string
	EstimatedAt      int64
	Confidence       string
	Reason           string
}

// PurchaseCostAudit 是人工成本操作的审计记录（第 11 章 §11.3.3）。
// 它存于成本主库，与成本变更在同一事务提交，且不允许普通成本编辑接口删除。
type PurchaseCostAudit struct {
	AuditID       string `gorm:"primaryKey;size:64"`
	OperatorID    int64  `gorm:"index:idx_purchase_cost_audit_channel"`
	ChannelID     int64  `gorm:"index:idx_purchase_cost_audit_channel"`
	ModelKey      string `gorm:"size:255;index:idx_purchase_cost_audit_model"`
	Dimension     string `gorm:"size:64"`
	ConditionKey  string `gorm:"size:255"`
	Action        string `gorm:"size:64"`
	BeforeValue   string `gorm:"type:text"`
	AfterValue    string `gorm:"type:text"`
	EvidenceID    string `gorm:"size:128"`
	Authorization string `gorm:"size:255"`
	CreatedAt     int64  `gorm:"index:idx_purchase_cost_audit_time"`
}

func (PurchaseCostAudit) TableName() string { return "purchase_cost_audits" }

// PurchaseCostEvidenceStatus 是采购成本证据的生命周期状态（第 11 章 §11.6）。
type PurchaseCostEvidenceStatus string

const (
	PurchaseCostEvidencePending    PurchaseCostEvidenceStatus = "PENDING"
	PurchaseCostEvidenceValidating PurchaseCostEvidenceStatus = "VALIDATING"
	PurchaseCostEvidenceVerified   PurchaseCostEvidenceStatus = "VERIFIED"
	PurchaseCostEvidenceExpired    PurchaseCostEvidenceStatus = "EXPIRED"
	PurchaseCostEvidenceRejected   PurchaseCostEvidenceStatus = "REJECTED"
	PurchaseCostEvidenceConflicted PurchaseCostEvidenceStatus = "CONFLICTED"
	PurchaseCostEvidenceRevoked    PurchaseCostEvidenceStatus = "REVOKED"
)

// CanTransitionPurchaseCostEvidence 是证据状态转换的唯一判据，转换由服务端控制。
// REJECTED 不能直接转 VERIFIED；REVOKED 不可恢复；来源/哈希变化必须重新验证
// （调用方应把状态置回 PENDING 走完整链路）。
func CanTransitionPurchaseCostEvidence(from, to PurchaseCostEvidenceStatus) bool {
	switch from {
	case PurchaseCostEvidencePending:
		return to == PurchaseCostEvidenceValidating
	case PurchaseCostEvidenceValidating:
		return to == PurchaseCostEvidenceVerified ||
			to == PurchaseCostEvidenceRejected ||
			to == PurchaseCostEvidenceConflicted
	case PurchaseCostEvidenceVerified:
		return to == PurchaseCostEvidenceExpired ||
			to == PurchaseCostEvidenceRevoked ||
			to == PurchaseCostEvidenceConflicted
	case PurchaseCostEvidenceExpired:
		// 过期证据只能重新进入验证链路，不能直接复活。
		return to == PurchaseCostEvidencePending
	case PurchaseCostEvidenceConflicted:
		return to == PurchaseCostEvidencePending
	case PurchaseCostEvidenceRejected, PurchaseCostEvidenceRevoked:
		return false
	default:
		return false
	}
}

// PurchaseCostEvidence 是一条可追溯的采购成本证据（第 11 章 §11.6.2）。
// 禁止保存明文上游凭证：RawEvidenceRef 只存安全引用。
type PurchaseCostEvidence struct {
	EvidenceID       string
	SourceType       string
	SourceChannel    string
	AccountID        string
	ModelKey         string
	Dimension        string
	ConditionKey     string
	RawPrice         string
	RawCurrency      string
	BillingUnit      string
	FetchedAt        int64
	EffectiveFrom    int64
	EffectiveUntil   int64
	RawEvidenceRef   string
	RawHash          string
	ValidatorVersion string
	Status           PurchaseCostEvidenceStatus
	FailureReason    string
}

// IsUsableForProfit 回答证据是否当前可用于利润计算。
// 只有 VERIFIED 且在有效期内、证据引用与哈希齐全才可用。
func (e PurchaseCostEvidence) IsUsableForProfit(now int64) bool {
	if e.Status != PurchaseCostEvidenceVerified {
		return false
	}
	if strings.TrimSpace(e.RawEvidenceRef) == "" || strings.TrimSpace(e.RawHash) == "" {
		return false
	}
	if e.EffectiveFrom <= 0 || e.EffectiveUntil <= now || e.EffectiveFrom > now {
		return false
	}
	return true
}

// ValidatePurchaseCostBeforePublish 是售价发布前的采购成本二次校验（§11.5.3）。
//
// 规则：
//   - 没有采购成本记录：不阻断发布（发布的是官方价/渠道报价，成本可作为参考）。
//   - legacy 记录（只有 Verified 布尔位、无第 11 章证据契约）：保留既有兼容性，
//     不阻断发布，但返回 legacyUnverified=true 供管理端标记待核验（§11.8）。
//   - 带显式新状态的记录：只有满足统一资格门禁且证据可用才允许发布；
//     估算态、过期、缺证据、身份不匹配一律阻断。
//
// 返回 (legacyUnverified, error)：error 非 nil 表示必须阻断发布。
func ValidatePurchaseCostBeforePublish(raw string, modelKey string, now int64) (legacyUnverified bool, err error) {
	cost := ParseChannelPurchaseCost(raw)
	if cost == nil {
		return false, nil
	}
	// legacy 记录（无显式状态契约）保持既有发布行为：
	// Verified=true 的标记待核验（返回 legacyUnverified=true），
	// 未验证的历史估算作为参考，均不阻断发布。
	if !cost.HasTruthContract() {
		return cost.IsLegacyUnverified(), nil
	}
	result := EvaluatePurchaseCostResult(cost.EligibilityRecord(modelKey), now)
	if !result.Available {
		return false, fmt.Errorf("purchase cost not eligible for publish: %s (%s)", result.Status, result.Reason)
	}
	return false, nil
}

// ErrInvalidPurchaseCostStatus 是来源分流遇到未知状态时的错误。
var ErrInvalidPurchaseCostStatus = errors.New("invalid purchase cost status")

// ApplyIncomingPurchaseCostDecision 是来源分流决策的纯函数（第 11 章 §11.2.1）。
// 它只返回应当采取的动作，不执行存储；存储由调用方在真实事务中完成。
// 关键约束：估算只能走独立估算记录；人工确认成本遇到任何自动数据都必须冲突审核。
type PurchaseCostApplyAction string

const (
	PurchaseCostActionSaveEstimate     PurchaseCostApplyAction = "SAVE_ESTIMATE"
	PurchaseCostActionSaveConfirmed    PurchaseCostApplyAction = "SAVE_CONFIRMED"
	PurchaseCostActionConflictReview   PurchaseCostApplyAction = "CONFLICT_REVIEW"
	PurchaseCostActionCompareAndUpdate PurchaseCostApplyAction = "COMPARE_AND_UPDATE"
	PurchaseCostActionReject           PurchaseCostApplyAction = "REJECT"
)

func DecideIncomingPurchaseCost(current *PurchaseCostRecord, incoming PurchaseCostRecord) (PurchaseCostApplyAction, error) {
	switch incoming.Status {
	case PurchaseCostCalculatedEstimate, PurchaseCostInferredEstimate:
		// 估算永远只写独立估算记录，绝不触碰任何已确认成本。
		return PurchaseCostActionSaveEstimate, nil
	case PurchaseCostUpstreamConfirmed, PurchaseCostManualConfirmed:
		if !IsPurchaseCostEligibleForProfit(incoming, incoming.VerifiedAt) {
			return PurchaseCostActionReject, fmt.Errorf("incoming confirmed cost is not eligible: %s",
				PurchaseCostEligibilityReason(incoming, incoming.VerifiedAt))
		}
		if err := ValidatePurchaseCostAuthorization(incoming); err != nil {
			return PurchaseCostActionReject, fmt.Errorf("incoming confirmed cost authorization failed: %w", err)
		}
	default:
		return PurchaseCostActionReject, ErrInvalidPurchaseCostStatus
	}
	if current == nil || !current.Status.IsConfirmed() {
		return PurchaseCostActionSaveConfirmed, nil
	}
	if current.Status == PurchaseCostManualConfirmed {
		return PurchaseCostActionConflictReview, nil
	}
	return PurchaseCostActionCompareAndUpdate, nil
}
