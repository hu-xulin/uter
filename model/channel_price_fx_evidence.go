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

	"github.com/shopspring/decimal"
)

// 第 13.7 节：汇率转换必须有独立、可信的证据。
//
// ChannelPriceFXEvidence 复用 BillingExchangeRate 的币种与精度语义，
// 但增加"原始币种 / 原始金额 / 转换版本"的可追溯链条。禁止只保存换算后
// 金额而丢失原始金额与汇率证据。
type ChannelPriceFXEvidence struct {
	ChannelID      int64  `json:"channel_id"`
	SourceCurrency string `json:"source_currency"`
	TargetCurrency string `json:"target_currency"`
	// OriginalAmount 是上游原始币种金额（十进制字符串）。
	OriginalAmount string `json:"original_amount"`
	// Rate 是 source→target 的汇率（十进制字符串），必须为正。
	Rate          string `json:"rate"`
	RateSource    string `json:"rate_source"`
	RateVersion   string `json:"rate_version"`
	EffectiveAt   int64  `json:"effective_at"`
	RetrievedAt   int64  `json:"retrieved_at"`
	ExpiresAt     int64  `json:"expires_at,omitempty"`
	IsSpecialRule bool   `json:"is_special_rule"`
	SpecialRuleID string `json:"special_rule_id,omitempty"`
}

var (
	ErrFXRateMissing       = errors.New("FX rate is missing")
	ErrFXRateNonPositive   = errors.New("FX rate must be positive")
	ErrFXRateExpired       = errors.New("FX rate is expired")
	ErrFXRateSourceMissing = errors.New("FX rate source is missing")
	ErrFXCurrencyMissing   = errors.New("FX currency pair is missing")
	ErrFXAmountInvalid     = errors.New("FX original amount is invalid")
)

// ValidateChannelPriceFXEvidence 校验汇率证据的可用性。
// now <= 0 时只做静态校验（不判过期），供离线单元测试使用。
func ValidateChannelPriceFXEvidence(ev ChannelPriceFXEvidence, now int64) error {
	source, target := strings.ToUpper(strings.TrimSpace(ev.SourceCurrency)), strings.ToUpper(strings.TrimSpace(ev.TargetCurrency))
	if source == "" || target == "" {
		return ErrFXCurrencyMissing
	}
	if _, err := ParseMoneyStrict(ev.OriginalAmount); err != nil {
		return ErrFXAmountInvalid
	}
	rateRaw := strings.TrimSpace(ev.Rate)
	if rateRaw == "" {
		return ErrFXRateMissing
	}
	rate, err := decimal.NewFromString(rateRaw)
	if err != nil || !rate.IsPositive() {
		return ErrFXRateNonPositive
	}
	if strings.TrimSpace(ev.RateSource) == "" {
		return ErrFXRateSourceMissing
	}
	if ev.EffectiveAt <= 0 || ev.RetrievedAt <= 0 {
		return ErrFXRateExpired
	}
	if now > 0 {
		if ev.EffectiveAt > now {
			return ErrFXRateExpired
		}
		if ev.ExpiresAt > 0 && ev.ExpiresAt <= now {
			return ErrFXRateExpired
		}
	}
	return nil
}

// ApplyChannelPriceFX 把原始金额按汇率换算为目标币种金额，使用十进制精确计算。
// 调用方必须先通过 ValidateChannelPriceFXEvidence，禁止用零/负汇率换算。
func ApplyChannelPriceFX(ev ChannelPriceFXEvidence) (decimal.Decimal, error) {
	if err := ValidateChannelPriceFXEvidence(ev, 0); err != nil {
		return decimal.Zero, err
	}
	amount, _ := decimal.NewFromString(strings.TrimSpace(ev.OriginalAmount))
	rate, _ := decimal.NewFromString(strings.TrimSpace(ev.Rate))
	return amount.Mul(rate), nil
}

// 第 13.7.2 节：Uter.api 的 1 RMB = 1 USD 是渠道专用规则，不得扩展到其他渠道。
// 规则必须有独立 ID、来源、版本与生效期；不能仅凭历史代码或注释认定永久有效。
const (
	UterAPIParityRuleID  = "UTERAPI_RMB_USD_PARITY"
	UterAPIParitySource  = "CHANNEL_CONTRACT"
	UterAPIParityVersion = "2026-12-04"
)

// UterAPIParityRuleValid 判断 Uter.api 的特殊汇率规则是否仍然有效。
// 只有显式启用、绑定渠道与配置一致、且当前时间在生效期内才返回 true。
// configuredChannelID 是运营配置的 Uter.api 专用渠道 ID；调用方传入的当前
// channelID 必须与之一致，其他渠道、其他 provider 一律返回 false。
func UterAPIParityRuleValid(channelID int64, configuredChannelID int64, provider string, enabled bool,
	effectiveFrom, effectiveUntil, now int64) bool {
	if !enabled || channelID <= 0 || configuredChannelID <= 0 || channelID != configuredChannelID {
		return false
	}
	if strings.ToLower(strings.TrimSpace(provider)) != "uterapi" {
		return false
	}
	if effectiveFrom <= 0 || effectiveUntil <= effectiveFrom {
		return false
	}
	return now > 0 && now >= effectiveFrom && now < effectiveUntil
}

// SpecialRateForChannel 返回指定渠道可用的特殊汇率证据；不存在或不适用时
// 返回 ok=false，调用方必须回退到常规汇率链路，禁止把特殊规则套到别的渠道。
func SpecialRateForChannel(ev ChannelPriceFXEvidence, allowedChannelID int64) (ChannelPriceFXEvidence, bool) {
	if !ev.IsSpecialRule || ev.ChannelID != allowedChannelID {
		return ChannelPriceFXEvidence{}, false
	}
	if strings.TrimSpace(ev.SpecialRuleID) == "" {
		return ChannelPriceFXEvidence{}, false
	}
	return ev, true
}

// FXRateStale 判断汇率证据是否已过期，供状态降级使用。
func FXRateStale(ev ChannelPriceFXEvidence, now int64) bool {
	if now <= 0 {
		return false
	}
	return ev.EffectiveAt > now || (ev.ExpiresAt > 0 && ev.ExpiresAt <= now)
}

// fxRateWithinWindow 供测试与监控使用：汇率是否在 [effective, expires) 窗口内。
func fxRateWithinWindow(ev ChannelPriceFXEvidence, now int64) bool {
	return now > 0 && ev.EffectiveAt <= now && (ev.ExpiresAt == 0 || ev.ExpiresAt > now) && !FXRateStale(ev, now)
}
