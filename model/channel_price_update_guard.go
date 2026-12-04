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
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// 第 13.8 节：渠道价格获取失败必须安全降级，禁止静默覆盖有效价格。
type ChannelPriceStatus string

const (
	ChannelPriceStatusVerified          ChannelPriceStatus = "VERIFIED"
	ChannelPriceStatusStale             ChannelPriceStatus = "STALE"
	ChannelPriceStatusUnavailable       ChannelPriceStatus = "UNAVAILABLE"
	ChannelPriceStatusInvalid           ChannelPriceStatus = "INVALID"
	ChannelPriceStatusIdentityMismatch  ChannelPriceStatus = "IDENTITY_MISMATCH"
	ChannelPriceStatusDimensionMismatch ChannelPriceStatus = "DIMENSION_MISMATCH"
	ChannelPriceStatusNeedsReview       ChannelPriceStatus = "NEEDS_REVIEW"
	ChannelPriceStatusNotConfigured     ChannelPriceStatus = "NOT_CONFIGURED"
)

// ToPriceVerificationStatus 建立第 13.8 状态与既有验证状态机的统一映射，
// 禁止制造第二套状态体系。UNAVAILABLE / INVALID / NOT_CONFIGURED 一律落到
// UNVERIFIED；大幅价格变化由调用方映射到 NEEDS_REVIEW。
func ToPriceVerificationStatus(status ChannelPriceStatus) PriceVerificationStatus {
	switch status {
	case ChannelPriceStatusVerified:
		return PriceVerificationVerified
	case ChannelPriceStatusStale:
		return PriceVerificationStale
	case ChannelPriceStatusNeedsReview:
		return PriceVerificationNeedsReview
	default:
		return PriceVerificationUnverifiedValue
	}
}

// 第 13.8.3 节：安全更新错误码。每个拒绝原因都有稳定机器码，供 UI 与审计展示。
var (
	ErrChannelAccountMismatch     = errors.New("channel account fingerprint mismatch")
	ErrChannelModelMismatch       = errors.New("channel model identity mismatch")
	ErrChannelDimensionMismatch   = errors.New("channel billing dimension mismatch")
	ErrChannelBillingUnitMismatch = errors.New("channel billing unit mismatch")
	ErrChannelPriceMissing        = errors.New("channel price amount is missing")
	ErrChannelPriceInvalid        = errors.New("channel price amount is invalid")
	ErrChannelPriceStale          = errors.New("incoming price is older than current version")
)

// ChannelPriceUpdateCandidate 是一次待写入的渠道价格（第 13.8.3 节）。
// 金额用十进制字符串，身份字段全部必填；EvidenceHash 由规范化响应生成。
type ChannelPriceUpdateCandidate struct {
	AccountFingerprint string
	UterModelKey       string
	UpstreamModelKey   string
	Dimension          string
	BillingUnit        string
	ConditionKey       string
	Amount             string
	Currency           string
	EvidenceHash       string
	RetrievedAt        int64
	PricingVersion     string
}

// CanApplyChannelPriceUpdate 判断 incoming 能否覆盖 current。
// nil current 表示首次写入。所有身份字段必须一致，金额必须可解析且非空，
// 旧任务（RetrievedAt 更早）不得覆盖新版本（第 13.10 节并发一致性）。
func CanApplyChannelPriceUpdate(current, incoming ChannelPriceUpdateCandidate) error {
	if strings.TrimSpace(incoming.Amount) == "" {
		return ErrChannelPriceMissing
	}
	if _, err := ParseMoneyStrict(incoming.Amount); err != nil {
		return ErrChannelPriceInvalid
	}
	if strings.TrimSpace(incoming.EvidenceHash) == "" {
		return ErrChannelPriceInvalid
	}
	if current.AccountFingerprint == "" {
		// 首次写入（无当前记录）。
		return nil
	}
	if current.AccountFingerprint != incoming.AccountFingerprint {
		return ErrChannelAccountMismatch
	}
	if current.UterModelKey != incoming.UterModelKey {
		return ErrChannelModelMismatch
	}
	if current.Dimension != incoming.Dimension {
		return ErrChannelDimensionMismatch
	}
	if current.BillingUnit != incoming.BillingUnit {
		return ErrChannelBillingUnitMismatch
	}
	if current.ConditionKey != incoming.ConditionKey {
		return ErrChannelDimensionMismatch
	}
	if incoming.RetrievedAt < current.RetrievedAt {
		return ErrChannelPriceStale
	}
	return nil
}

// 第 13.10.2 节：任务幂等键必须基于完整价格身份，不能只用模型名。
type ChannelPriceSyncIdentity struct {
	ChannelID       int64
	AccountIdentity string
	UpstreamModel   string
	Dimension       string
	ConditionKey    string
	BillingUnit     string
}

// Key 生成稳定幂等键。字段顺序固定，空值用显式哨兵保留位置，避免折叠。
func (id ChannelPriceSyncIdentity) Key() string {
	parts := []string{
		strconv.FormatInt(id.ChannelID, 10),
		normalizePurchaseCostIdentityPart(id.AccountIdentity),
		normalizePurchaseCostIdentityPart(id.UpstreamModel),
		normalizePurchaseCostIdentityPart(id.Dimension),
		normalizePurchaseCostIdentityPart(id.ConditionKey),
		normalizePurchaseCostIdentityPart(id.BillingUnit),
	}
	return strings.Join(parts, "\x00")
}

// 第 13.11 节：价格类型隔离。官方价证据与渠道价证据不得共用身份或缓存键。
type ChannelPriceKind string

const (
	PriceKindOfficial ChannelPriceKind = "OFFICIAL_PRICE"
	PriceKindChannel  ChannelPriceKind = "CHANNEL_PRICE"
	PriceKindUterB2B  ChannelPriceKind = "UTER_B2B_PRICE"
	PriceKindUterB2C  ChannelPriceKind = "UTER_B2C_PRICE"
)

// EvidenceCacheKey 生成带价格类型的缓存键，杜绝不同价格类型共用键导致串价。
func EvidenceCacheKey(kind ChannelPriceKind, identity string) string {
	return string(kind) + "\x00" + identity
}

// IsOfficialSourceForChannelPrice 拒绝把官方价来源用于证明渠道采购价。
// Models.dev / LiteLLM / 模型官网属于公开来源，不能作为当前账号采购价证据。
func IsOfficialSourceForChannelPrice(source string) bool {
	key := strings.ToLower(strings.TrimSpace(source))
	switch key {
	case "models.dev", "modelsdev", "litellm", "official_website", "vendor_site", "provider_site":
		return true
	default:
		return false
	}
}

// 第 13.8.2 节：安全更新动作决策。获取失败时不得生成虚假价格。
type ChannelPriceUpdateAction string

const (
	ChannelPriceActionPublish   ChannelPriceUpdateAction = "PUBLISH"
	ChannelPriceActionKeepStale ChannelPriceUpdateAction = "KEEP_STALE"
	ChannelPriceActionReject    ChannelPriceUpdateAction = "REJECT"
	ChannelPriceActionReview    ChannelPriceUpdateAction = "REVIEW"
)

// DecideChannelPriceUpdate 结合接口结论与验证状态给出安全动作。
// 接口失败时只保留历史价格并降级，绝不发布新价格。
func DecideChannelPriceUpdate(outcome UpstreamFetchOutcome, verification UpstreamAccountVerificationResult,
	hasHistoricalPrice bool, priceDeltaRatio string) ChannelPriceUpdateAction {
	if !FetchOutcomeAllowsPublish(outcome) {
		if hasHistoricalPrice {
			return ChannelPriceActionKeepStale
		}
		return ChannelPriceActionReject
	}
	if err := RequireConfirmedPrice(verification); err != nil {
		if hasHistoricalPrice {
			return ChannelPriceActionKeepStale
		}
		return ChannelPriceActionReject
	}
	// 大幅价格变化进入复核，由调用方按阈值传入 ratio（如 "2.5" 表示涨 2.5 倍）。
	if ratio, err := decimalFromStringSafe(priceDeltaRatio); err == nil && (ratio.GreaterThan(decimalTwo()) || ratio.LessThan(decimalHalf())) {
		return ChannelPriceActionReview
	}
	return ChannelPriceActionPublish
}

// decimalFromStringSafe 解析十进制价格比例；空值返回错误，由调用方跳过复核判定。
func decimalFromStringSafe(raw string) (decimal.Decimal, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return decimal.Zero, errors.New("empty decimal")
	}
	return decimal.NewFromString(raw)
}

func decimalTwo() decimal.Decimal  { return decimal.NewFromInt(2) }
func decimalHalf() decimal.Decimal { return decimal.RequireFromString("0.5") }
