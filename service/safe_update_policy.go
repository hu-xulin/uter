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
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// 三种策略独立定义，禁止混用。
const (
	OfficialPriceStrategyStrict = "strict"
	ChannelPriceStrategyAccount = "account"
	AutoUpdateStrategySafe      = "safe"
	SafeUpdatePolicyOptionKey   = "SafeUpdatePolicy"
)

// SafeUpdatePolicy 是 §15.7 的自动发布门禁配置。
// 阈值以十进制字符串表达，禁止硬编码在判定代码里；策略本身持久化到 option 表，
// 修改走管理端审计，run 快照中的 RuleVersions 必须包含策略版本。
type SafeUpdatePolicy struct {
	Version                          string `json:"version"`
	OfficialPriceStrategy            string `json:"official_price_strategy"`
	ChannelPriceStrategy             string `json:"channel_price_strategy"`
	AutoUpdateStrategy               string `json:"auto_update_strategy"`
	MaxIncreaseRatio                 string `json:"max_increase_ratio"`
	MaxDecreaseRatio                 string `json:"max_decrease_ratio"`
	RequireApprovalOnDimensionChange bool   `json:"require_approval_on_dimension_change"`
	RequireApprovalOnCurrencyChange  bool   `json:"require_approval_on_currency_change"`
	RequireApprovalOnSourceChange    bool   `json:"require_approval_on_source_change"`
	BlockExpiredEvidence             bool   `json:"block_expired_evidence"`
	BlockIdentityMismatch            bool   `json:"block_identity_mismatch"`
}

// DefaultSafeUpdatePolicy 返回保守默认值：所有结构/证据变化都需审批，
// 阈值默认为 0（任何价格变化都需审批），绝不因默认值放宽自动发布。
func DefaultSafeUpdatePolicy() SafeUpdatePolicy {
	return SafeUpdatePolicy{
		Version:                          "safe-policy-v1",
		OfficialPriceStrategy:            OfficialPriceStrategyStrict,
		ChannelPriceStrategy:             ChannelPriceStrategyAccount,
		AutoUpdateStrategy:               AutoUpdateStrategySafe,
		MaxIncreaseRatio:                 "0",
		MaxDecreaseRatio:                 "0",
		RequireApprovalOnDimensionChange: true,
		RequireApprovalOnCurrencyChange:  true,
		RequireApprovalOnSourceChange:    true,
		BlockExpiredEvidence:             true,
		BlockIdentityMismatch:            true,
	}
}

// GetSafeUpdatePolicy 读取已配置策略；缺失或非法时 fail-closed 返回默认保守策略。
func GetSafeUpdatePolicy() SafeUpdatePolicy {
	fallback := DefaultSafeUpdatePolicy()
	raw := strings.TrimSpace(common.GetOption(SafeUpdatePolicyOptionKey))
	if raw == "" {
		return fallback
	}
	var policy SafeUpdatePolicy
	if err := common.Unmarshal([]byte(raw), &policy); err != nil {
		return fallback
	}
	if policy.Version == "" || policy.AutoUpdateStrategy != AutoUpdateStrategySafe ||
		policy.OfficialPriceStrategy != OfficialPriceStrategyStrict ||
		policy.ChannelPriceStrategy != ChannelPriceStrategyAccount {
		return fallback
	}
	if _, err := decimal.NewFromString(policy.MaxIncreaseRatio); err != nil {
		return fallback
	}
	if _, err := decimal.NewFromString(policy.MaxDecreaseRatio); err != nil {
		return fallback
	}
	return policy
}

// SetSafeUpdatePolicy 校验并持久化策略，禁止用空版本或非法阈值覆盖。
func SetSafeUpdatePolicy(policy SafeUpdatePolicy) error {
	if strings.TrimSpace(policy.Version) == "" {
		return errors.New("safe update policy version is required")
	}
	if policy.AutoUpdateStrategy != AutoUpdateStrategySafe ||
		policy.OfficialPriceStrategy != OfficialPriceStrategyStrict ||
		policy.ChannelPriceStrategy != ChannelPriceStrategyAccount {
		return errors.New("only strict/account/safe strategy combination is supported")
	}
	increase, err := decimal.NewFromString(policy.MaxIncreaseRatio)
	if err != nil || increase.IsNegative() {
		return errors.New("max increase ratio must be a non-negative decimal string")
	}
	decrease, err := decimal.NewFromString(policy.MaxDecreaseRatio)
	if err != nil || decrease.IsNegative() {
		return errors.New("max decrease ratio must be a non-negative decimal string")
	}
	raw, err := common.Marshal(policy)
	if err != nil {
		return err
	}
	return model.UpdateOption(SafeUpdatePolicyOptionKey, string(raw))
}

// SafePublishDecision 是对单个变更/一批变更的 SAFE 裁决。
type SafePublishDecision struct {
	Allowed     bool
	ReasonCodes []string
}

// SAFE 阻断原因码，全部机器可读，禁止只用自由文本。
const (
	SafeBlockIdentityMismatch     = "BLOCK_IDENTITY_MISMATCH"
	SafeBlockDimensionChange      = "BLOCK_DIMENSION_CHANGE"
	SafeBlockCurrencyChange       = "BLOCK_CURRENCY_CHANGE"
	SafeBlockSourceChange         = "BLOCK_SOURCE_CHANGE"
	SafeBlockExpiredEvidence      = "BLOCK_EXPIRED_EVIDENCE"
	SafeBlockRuleConflict         = "BLOCK_PRICING_RULE_CONFLICT"
	SafeBlockExchangeRateMissing  = "BLOCK_EXCHANGE_RATE_MISSING"
	SafeBlockChangeAboveThreshold = "BLOCK_CHANGE_ABOVE_THRESHOLD"
	SafeBlockReviewRequired       = "BLOCK_NEEDS_REVIEW"
	SafeBlockConfigDrift          = "BLOCK_CONFIG_SNAPSHOT_CHANGED"
	SafeBlockChannelAccount       = "BLOCK_CHANNEL_ACCOUNT_MISMATCH"
)

// EvaluateSafePublish 按 §15.7.2 综合裁决一组逐维变化是否允许自动发布。
// 任何阻断码存在即禁止发布；调用方必须把裁决写入 run 审计记录。
func EvaluateSafePublish(policy SafeUpdatePolicy, changes []model.PriceChange, context SafeGateContext) SafePublishDecision {
	decision := SafePublishDecision{Allowed: true}
	add := func(code string) {
		decision.Allowed = false
		decision.ReasonCodes = append(decision.ReasonCodes, code)
	}

	if context.IdentityMismatch && policy.BlockIdentityMismatch {
		add(SafeBlockIdentityMismatch)
	}
	if context.ChannelAccountMismatch {
		add(SafeBlockChannelAccount)
	}
	if context.ConfigDrift {
		add(SafeBlockConfigDrift)
	}
	if context.ExchangeRateMissing || context.ExchangeRateExpired {
		add(SafeBlockExchangeRateMissing)
	}
	if context.PricingRuleConflict || context.PricingRuleInvalid || context.PricingInputMissing || context.PricingDimensionMismatch {
		add(SafeBlockRuleConflict)
	}
	if context.HasPendingReview {
		add(SafeBlockReviewRequired)
	}

	increaseLimit := decimal.RequireFromString(policy.MaxIncreaseRatio)
	decreaseLimit := decimal.RequireFromString(policy.MaxDecreaseRatio)
	for _, change := range changes {
		switch change.ChangeType {
		case model.ChangeDimensionAdded, model.ChangeDimensionRemoved,
			model.ChangeUnitChanged, model.ChangeTierChanged:
			if policy.RequireApprovalOnDimensionChange {
				add(SafeBlockDimensionChange)
			}
		case model.ChangeCurrencyChanged:
			if policy.RequireApprovalOnCurrencyChange {
				add(SafeBlockCurrencyChange)
			}
		case model.ChangeSourceChanged:
			if policy.RequireApprovalOnSourceChange {
				add(SafeBlockSourceChange)
			}
		case model.ChangeEvidenceExpired:
			if policy.BlockExpiredEvidence {
				add(SafeBlockExpiredEvidence)
			}
		case model.ChangePriceIncreased, model.ChangePriceDecreased:
			if strings.TrimSpace(change.ChangeRatio) == "" {
				add(SafeBlockChangeAboveThreshold)
				continue
			}
			// 变化率是十进制字符串；涨幅取正值，跌幅取绝对值。
			ratio, err := decimal.NewFromString(change.ChangeRatio)
			if err != nil {
				add(SafeBlockChangeAboveThreshold)
				continue
			}
			if change.ChangeType == model.ChangePriceIncreased && ratio.GreaterThan(increaseLimit) {
				add(SafeBlockChangeAboveThreshold)
			}
			if change.ChangeType == model.ChangePriceDecreased && ratio.Abs().GreaterThan(decreaseLimit) {
				add(SafeBlockChangeAboveThreshold)
			}
		}
	}

	// 去重，保证同一原因码只出现一次，避免审批页重复展示。
	sort.Strings(decision.ReasonCodes)
	unique := decision.ReasonCodes[:0]
	for i, code := range decision.ReasonCodes {
		if i == 0 || code != decision.ReasonCodes[i-1] {
			unique = append(unique, code)
		}
	}
	decision.ReasonCodes = unique
	return decision
}

// SafeGateContext 是发布门禁需要但逐维差异本身无法表达的事实。
type SafeGateContext struct {
	IdentityMismatch         bool
	ChannelAccountMismatch   bool
	ConfigDrift              bool
	ExchangeRateMissing      bool
	ExchangeRateExpired      bool
	PricingRuleConflict      bool
	PricingRuleInvalid       bool
	PricingInputMissing      bool
	PricingDimensionMismatch bool
	HasPendingReview         bool
}

func (d SafePublishDecision) String() string {
	if d.Allowed {
		return "SAFE_ALLOW"
	}
	return fmt.Sprintf("SAFE_BLOCK:%s", strings.Join(d.ReasonCodes, ","))
}
