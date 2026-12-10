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
	"fmt"
	"math"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// applyUterAPICreditExchangeRate converts Uter-API / xxapi.ai channel-side
// amounts from "credit dollars" into real USD.
//
// The upstream sells ¥1 of credit as $1 of balance, so the dollar figures in
// its catalogue are really CNY amounts. Dividing by the market USD→CNY rate
// yields the actual dollar cost of that credit. Only channel prices are
// converted: the official reference tiers stay exactly as published, so the
// plaza still compares against the public list price.
//
// The channel price carries the real recharge cost: the operator pays ¥51.52
// for $50 of credit (¥1.0304 per credit dollar), so ChannelPrice is scaled by
// UterAPICreditPurchaseCostRate on top of the FX factor. The procurement
// contract must use the SAME channel factor so PurchaseUSD snapshots match
// the displayed channel price dimension by dimension; only the downstream
// InternalPricing/sale-price rule stays on its own configured basis. Invalid
// inputs fail closed — keeping the previous rows is safer than publishing
// prices divided by zero or a stale placeholder.
//
// The conversion runs on freshly generated records on every sync and preview,
// so repeating a sync never compounds it. Invalid inputs fail closed —
// keeping the previous rows is safer than publishing prices divided by zero
// or a stale placeholder.
func applyUterAPICreditExchangeRate(records []model.ChannelOfficialPricingRecord) error {
	return applyUterAPICreditExchangeRateForProvider(records, "uterapi")
}

// applyUterAPICreditExchangeRateForProvider is the shared FX+surcharge converter
// for every Uter-owned custom pricing channel. The cost basis is resolved by
// provider: Uter Route (优特精选, 6.886) and Uter-API (优特订阅, 1.0304) carry
// independent recharge rates, so the same engine produces different real-USD
// channel prices for each. Keeping one converter with a provider parameter
// prevents the two catalogues from drifting apart.
func applyUterAPICreditExchangeRateForProvider(records []model.ChannelOfficialPricingRecord, provider string) error {
	rate := operation_setting.USDExchangeRate
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
		return fmt.Errorf("invalid USD exchange rate %v; refuse to convert channel prices", rate)
	}
	costRate := operation_setting.GetCreditPurchaseCostRateForProvider(provider)
	if math.IsNaN(costRate) || math.IsInf(costRate, 0) || costRate <= 0 {
		return fmt.Errorf("invalid credit purchase cost rate %v for provider %q; refuse to convert channel prices", costRate, provider)
	}
	factor := decimal.NewFromInt(1).Div(decimal.NewFromFloat(rate))
	channelFactor := factor.Mul(decimal.NewFromFloat(costRate))
	// 2026-12-10 六价口径（三品牌渠道统一）：
	//   ②渠道原价 = billing_expr 首档系数原值（factor=1，不含分组倍率）
	//   ③优特原价 = ②（不计算充值成本率，也不计算汇率）
	//   ④渠道售价 = ② × group_ratio ÷ USD汇率（成本率移出到⑤）
	//   ⑤优特进价 = ④ × 充值成本率（见 attachGenericGroupPurchaseCost）
	//   ⑥优特售价 = 定价规则产物（本函数用纯汇率 factor 缩放，不引入成本率）
	// 充值成本率只允许出现在⑤，绝不能同时出现在③或④，否则同一笔采购成本
	// 会被重复计入两次。legacy 渠道（uterapi / newapi-compatible）不发布六价，
	// 保持旧口径 ④=②×group_ratio×成本率÷汇率，存量价格行不变。
	branded := isBrandedUterSixPriceProvider(provider)
	if branded {
		// ③ = ②：只复制首档系数原值，不乘任何成本率/汇率因子。
		if err := setBrandedChannelOriginalPricing(records, decimal.NewFromInt(1), provider); err != nil {
			return err
		}
	}
	for i := range records {
		// ④ 渠道售价：品牌渠道只除汇率；legacy 仍用成本率÷汇率。
		channelPriceFactor := channelFactor
		if branded {
			channelPriceFactor = factor
		}
		if err := applyUterAPICreditFXToRecordWithChannelFactor(&records[i], factor, channelPriceFactor); err != nil {
			return err
		}
	}
	return nil
}

// UterAPICreditUSDToRealUSDFactor returns the single conversion factor from
// xxapi.ai "credit dollars" to real USD. 充值成本率 comes from System Settings
// → Channels → Uter订阅 (UterAPICreditPurchaseCostRate, ¥1.0304 per credit
// dollar实测); USDExchangeRate (A) is the market rate. Both must be finite and
// positive, otherwise fail-closed — an invalid rate must never turn a real
// bill into zero, infinity or a guessed number.
func UterAPICreditUSDToRealUSDFactor(rate float64, costRate float64) (decimal.Decimal, error) {
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
		return decimal.Zero, fmt.Errorf("invalid USD exchange rate %v; refuse to convert Uter-API credit USD", rate)
	}
	if math.IsNaN(costRate) || math.IsInf(costRate, 0) || costRate <= 0 {
		return decimal.Zero, fmt.Errorf("invalid Uter-API credit purchase cost rate %v; refuse to convert credit USD", costRate)
	}
	return decimal.NewFromFloat(costRate).Div(decimal.NewFromFloat(rate)), nil
}

func currentUterAPICreditUSDToRealUSDFactor() (decimal.Decimal, error) {
	return currentUterAPICreditUSDToRealUSDFactorForProvider("uterapi")
}

// currentUterAPICreditUSDToRealUSDFactorForProvider returns the credit-dollar →
// real-USD factor using the given provider's recharge cost rate. Uter Route and
// Uter-API share the FX rate but not the cost basis; callers that write or
// reconcile a provider's prices must use this function with that provider.
func currentUterAPICreditUSDToRealUSDFactorForProvider(provider string) (decimal.Decimal, error) {
	return UterAPICreditUSDToRealUSDFactor(
		operation_setting.USDExchangeRate,
		operation_setting.GetCreditPurchaseCostRateForProvider(provider),
	)
}

// currentUterAPICreditChannelFactor returns the credit-dollar → real-USD factor
// that combines the operator's 充值成本率 with the USD exchange rate. For the
// three branded six-price providers, ④渠道售价 uses FX only and this factor is
// reserved for ⑤优特进价 (④ × 充值成本率); legacy Uter-API still applies it to
// its ④ channel price. The procurement contract MUST use this same factor so
// its pricing rule matches the displayed sale price dimension by dimension —
// splitting into FX-only and FX+surcharge paths silently understated the
// purchase cost by the recharge rate. Fail closed on an invalid rate.
func currentUterAPICreditChannelFactor() (decimal.Decimal, error) {
	return currentUterAPICreditChannelFactorForProvider("uterapi")
}

// currentUterAPICreditChannelFactorForProvider resolves the credit-dollar →
// real-USD factor from the named provider's recharge cost rate. UterRoute
// ("uterroute") uses the Uter Select setting (6.886); Uter-API ("uterapi")
// keeps the subscription setting (1.0304).
func currentUterAPICreditChannelFactorForProvider(provider string) (decimal.Decimal, error) {
	return currentUterAPICreditUSDToRealUSDFactorForProvider(provider)
}

// attachUterAPICreditGroupPurchaseCost is the ONLY purchase-cost writer on the
// Uter-API sync path. It resolves the credit→USD factor from the same settings
// that scale the channel price, so a later refactor cannot silently fall back
// to an FX-only factor. For branded six-price providers this factor belongs to
// ⑤优特进价 only; invalid settings fail closed before any contract is written.
func attachUterAPICreditGroupPurchaseCost(
	channelID int,
	group string,
	payload *GenericPricingPayload,
	records []model.ChannelOfficialPricingRecord,
	modelMapping string,
) error {
	return attachUterAPICreditGroupPurchaseCostForProvider(channelID, group, payload, records, modelMapping, "uterapi")
}

// attachUterAPICreditGroupPurchaseCostForProvider is the per-provider purchase
// cost writer. The factor is 充值成本率 ÷ USD汇率, so the resulting ⑤优特进价 is
// exactly ④渠道售价 × 充值成本率 and never drops the recharge surcharge.
func attachUterAPICreditGroupPurchaseCostForProvider(
	channelID int,
	group string,
	payload *GenericPricingPayload,
	records []model.ChannelOfficialPricingRecord,
	modelMapping string,
	provider string,
) error {
	factor, err := currentUterAPICreditChannelFactorForProvider(provider)
	if err != nil {
		return err
	}
	// ③优特原价 = ②渠道原价，不能带成本率/汇率；必须先于采购价写入，
	// 保证同步后的两行来自同一冻结口径。factor 在本调用中被忽略，仅为
	// 兼容既有签名。
	if err := setBrandedChannelOriginalPricing(records, factor, provider); err != nil {
		return err
	}
	attachGenericGroupPurchaseCost(channelID, group, payload, records, modelMapping, factor.InexactFloat64())
	return nil
}

// setBrandedChannelOriginalPricing writes ③ out of ② verbatim. Only the three
// Uter-owned brand providers are touched; legacy channels keep their normalized
// pricing bytes unchanged.
//
// 2026-12-10 三品牌统一口径：③优特原价 = ②渠道原价 = billing_expr 首档系数原值，
// 不计算充值成本率，也不计算 USD 汇率。充值成本率只允许出现在⑤优特进价，汇率
// 出现在④渠道售价与⑤优特进价；若③也乘成本率/汇率，同一笔采购成本会被计两次。
// 入参 factor 保留仅为兼容既有调用点（含保存/同步路径与测试），实现中一律忽略，
// 确保创建预览、定时同步、保存后复核三条路径写出的③恒等于②。
func setBrandedChannelOriginalPricing(
	records []model.ChannelOfficialPricingRecord,
	_ decimal.Decimal,
	provider string,
) error {
	if !isBrandedUterSixPriceProvider(provider) {
		return nil
	}
	for i := range records {
		raw := strings.TrimSpace(records[i].NormalizedPricing)
		if raw == "" {
			continue
		}
		var official model.ChannelOfficialPricing
		if err := common.UnmarshalJsonStr(raw, &official); err != nil {
			return fmt.Errorf("%s: decode normalized pricing for channel original: %w", records[i].ModelName, err)
		}
		if official.CardOriginalPrice == nil {
			continue
		}
		// 逐维原值复制，不缩放任何维度。
		tier := *official.CardOriginalPrice
		official.ChannelOriginalPrice = &tier
		encoded, err := common.Marshal(official)
		if err != nil {
			return fmt.Errorf("%s: encode normalized pricing for channel original: %w", records[i].ModelName, err)
		}
		records[i].NormalizedPricing = string(encoded)
	}
	return nil
}

// applyUterAPICreditFXToRecord keeps the original FX-only behavior for callers
// (and tests) that need the pure currency conversion without the recharge
// surcharge.
func applyUterAPICreditFXToRecord(
	record *model.ChannelOfficialPricingRecord,
	factor decimal.Decimal,
) error {
	return applyUterAPICreditFXToRecordWithChannelFactor(record, factor, factor)
}

func applyUterAPICreditFXToRecordWithChannelFactor(
	record *model.ChannelOfficialPricingRecord,
	factor decimal.Decimal,
	channelFactor decimal.Decimal,
) error {
	if record == nil {
		return nil
	}
	if raw := strings.TrimSpace(record.InternalPricing); raw != "" {
		var internal model.ChannelInternalPricing
		if err := common.UnmarshalJsonStr(raw, &internal); err != nil {
			return fmt.Errorf("%s: decode internal pricing: %w", record.ModelName, err)
		}
		if expr := strings.TrimSpace(internal.BillingExpr); expr != "" {
			// Scale each coefficient in place. A "(expr) * factor" wrap is not
			// valid for fixed() charges and would leave mixed branches
			// unconverted; the shared helper handles both token and fixed
			// leaves and verifies the result is executable.
			converted, ok := scaleBillingExprByDecimal(expr, factor)
			if !ok {
				return fmt.Errorf("%s: FX-converted billing expression is not executable", record.ModelName)
			}
			internal.BillingExpr = converted
		}
		scaleChannelInternalPricing(&internal, factor)
		encoded, err := common.Marshal(internal)
		if err != nil {
			return fmt.Errorf("%s: encode internal pricing: %w", record.ModelName, err)
		}
		record.InternalPricing = string(encoded)
	}

	if raw := strings.TrimSpace(record.NormalizedPricing); raw != "" {
		var official model.ChannelOfficialPricing
		if err := common.UnmarshalJsonStr(raw, &official); err != nil {
			return fmt.Errorf("%s: decode normalized pricing: %w", record.ModelName, err)
		}
		// official.Tiers is ①官网原价 and must stay untouched.
		// ④渠道售价 = ②渠道原价 × group_ratio ÷ USD汇率，不含充值成本率：
		// 品牌渠道传入的 channelFactor 是纯汇率因子 factor；legacy 渠道
		// 仍传旧的「成本率÷汇率」因子以保持存量行不变。充值成本率只允许在
		// ⑤优特进价出现一次（attachGenericGroupPurchaseCost）。
		scaleChannelPricingTier(official.ChannelPrice, channelFactor)
		for i := range official.ChannelPriceTiers {
			scaleChannelPricingTier(&official.ChannelPriceTiers[i], channelFactor)
		}
		encoded, err := common.Marshal(official)
		if err != nil {
			return fmt.Errorf("%s: encode normalized pricing: %w", record.ModelName, err)
		}
		record.NormalizedPricing = string(encoded)
	}
	return nil
}

func scaleChannelInternalPricing(internal *model.ChannelInternalPricing, factor decimal.Decimal) {
	if internal == nil {
		return
	}
	scaleMoney(&internal.InputUSDPerMillion, factor)
	scaleMoney(&internal.OutputUSDPerMillion, factor)
	scaleMoney(&internal.CacheUSDPerMillion, factor)
	scaleMoney(&internal.CreateCacheUSDPerMillion, factor)
	scaleMoney(&internal.AudioInputUSDPerMillion, factor)
	scaleMoney(&internal.AudioOutputUSDPerMillion, factor)
	scaleMoney(&internal.ImageInputUSDPerMillion, factor)
	scaleMoney(&internal.ThinkingInputUSDPerMillion, factor)
	scaleMoney(&internal.ThinkingOutputUSDPerMillion, factor)
	scaleMoney(&internal.ThinkingCacheUSDPerMillion, factor)
	scaleMoney(&internal.ThinkingCreateCacheUSDPerMillion, factor)
	scaleMoney(&internal.ThinkingImageInputUSDPerMillion, factor)
	scaleMoney(&internal.MultiInputOutputUSDPerMillion, factor)
	scaleMoney(&internal.ThinkingMultiInputOutputUSDPerMillion, factor)
	scaleMoney(&internal.PerCallUSD, factor)
	scaleMoney(&internal.PerSecondUSD, factor)
	scaleMoney(&internal.PerMinuteUSD, factor)
	for i := range internal.Tiers {
		scaleChannelInternalTier(&internal.Tiers[i], factor)
	}
}

func scaleChannelInternalTier(tier *model.ChannelInternalPricingTier, factor decimal.Decimal) {
	if tier == nil {
		return
	}
	scaleMoney(&tier.InputUSDPerMillion, factor)
	scaleMoney(&tier.OutputUSDPerMillion, factor)
	scaleMoney(&tier.CacheUSDPerMillion, factor)
	scaleMoney(&tier.CreateCacheUSDPerMillion, factor)
	scaleMoney(&tier.AudioInputUSDPerMillion, factor)
	scaleMoney(&tier.AudioOutputUSDPerMillion, factor)
	scaleMoney(&tier.ImageInputUSDPerMillion, factor)
	scaleMoney(&tier.ThinkingInputUSDPerMillion, factor)
	scaleMoney(&tier.ThinkingOutputUSDPerMillion, factor)
	scaleMoney(&tier.ThinkingCacheUSDPerMillion, factor)
	scaleMoney(&tier.ThinkingCreateCacheUSDPerMillion, factor)
	scaleMoney(&tier.ThinkingImageInputUSDPerMillion, factor)
	scaleMoney(&tier.MultiInputOutputUSDPerMillion, factor)
	scaleMoney(&tier.ThinkingMultiInputOutputUSDPerMillion, factor)
	scaleMoney(&tier.PerUnitUSD, factor)
}

func scaleChannelPricingTier(tier *model.ChannelPricingTier, factor decimal.Decimal) {
	if tier == nil {
		return
	}
	scaleMoney(&tier.InputPerMillionUSD, factor)
	scaleMoney(&tier.OutputPerMillionUSD, factor)
	scaleMoney(&tier.CachePerMillionUSD, factor)
	scaleMoney(&tier.CreateCachePerMillionUSD, factor)
	scaleMoney(&tier.CreateCache1hPerMillionUSD, factor)
	scaleMoney(&tier.CreateCache12hPerMillionUSD, factor)
	scaleMoney(&tier.ImageInputPerMillionUSD, factor)
	scaleMoney(&tier.ImageOutputPerMillionUSD, factor)
	scaleMoney(&tier.ImageCachePerMillionUSD, factor)
	scaleMoney(&tier.ThinkingInputPerMillionUSD, factor)
	scaleMoney(&tier.ThinkingOutputPerMillionUSD, factor)
	scaleMoney(&tier.ThinkingCachePerMillionUSD, factor)
	scaleMoney(&tier.ThinkingCreateCachePerMillionUSD, factor)
	scaleMoney(&tier.ThinkingImageInputPerMillionUSD, factor)
	scaleMoney(&tier.MultiInputOutputPerMillionUSD, factor)
	scaleMoney(&tier.ThinkingMultiInputOutputPerMillionUSD, factor)
	scaleMoney(&tier.AudioInputPerMillionUSD, factor)
	scaleMoney(&tier.AudioOutputPerMillionUSD, factor)
	scaleMoney(&tier.PerUnitUSD, factor)
}

func scaleMoney(target **model.Money, factor decimal.Decimal) {
	if target == nil || *target == nil {
		return
	}
	scaled := (*target).MulDecimal(factor)
	*target = &scaled
}
