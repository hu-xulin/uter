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

import "strings"

// OfficialPriceConverterID 是方案 §3.5 要求独立声明的计费类型转换器。
// 八类转换器各自只识别自己的价格形状；任何一类都不得把倍率推导值包装成
// 厂商官网绝对价，也不得把 token 金额除以 2 伪装成按秒价。
type OfficialPriceConverterID string

const (
	OfficialConverterRatio       OfficialPriceConverterID = "ratio"
	OfficialConverterToken       OfficialPriceConverterID = "token"
	OfficialConverterCacheTTL    OfficialPriceConverterID = "cache_ttl"
	OfficialConverterAudio       OfficialPriceConverterID = "audio"
	OfficialConverterImage       OfficialPriceConverterID = "image"
	OfficialConverterLongContext OfficialPriceConverterID = "long_context"
	OfficialConverterPerSecond   OfficialPriceConverterID = "per_second"
	OfficialConverterPerMinute   OfficialPriceConverterID = "per_minute"
	OfficialConverterPerImage    OfficialPriceConverterID = "per_image"
	OfficialConverterPerCall     OfficialPriceConverterID = "per_call"
)

// OfficialPriceConverterMeta 是方案 §3.5 要求每个转换器显式声明的元数据。
// 调用方不需要靠转换器名字猜它的计费单位、是否按档、是否需要官方来源身份。
type OfficialPriceConverterMeta struct {
	// BillingUnit 是该转换器产出的计费单位（per_1m_token / per_second / ...）。
	BillingUnit string
	// TierAware 表示价格按档位（区间/时段）区分。
	TierAware bool
	// ConditionScoped 表示价格带附加生效条件（缓存 TTL、长上下文、批处理）。
	ConditionScoped bool
	// Repeatable 恒为 false：同一倍率/金额不得重复应用。
	Repeatable bool
	// RequiresOfficialSource 表示只有官方来源身份才能作为官方价候选。
	RequiresOfficialSource bool
	// SupportsMultiTier 表示允许一次声明多个档位。
	SupportsMultiTier bool
	// AbsoluteAmount 表示金额是绝对价而不是倍率换算值。
	AbsoluteAmount bool
	// CacheTTLDimension 标识缓存 TTL 档位（无则空）。
	CacheTTLDimension string
}

// OfficialPriceConversion 是转换器对一份标准化官方价的声明。
// OfficialEligible=false 时，该价格可以展示为线索/渠道报价，但绝不能进入
// 官方价证据的 VERIFIED 状态。
type OfficialPriceConversion struct {
	Converter           OfficialPriceConverterID
	Dimensions          []OfficialPriceDimension
	OfficialEligible    bool
	DerivedFromOfficial bool
	Basis               *ChannelRatioBasis
	Meta                OfficialPriceConverterMeta
}

// OfficialPriceConverter 是单一计费类型的识别与声明契约。
// Convert 只声明价格身份和可进入证据的维度，不写库、不改写价格金额。
type OfficialPriceConverter interface {
	ID() OfficialPriceConverterID
	Detect(view ChannelOfficialPricing) bool
	Convert(view ChannelOfficialPricing) OfficialPriceConversion
}

// officialPriceConverters 的顺序就是优先级：倍率推导必须先于所有绝对价形状，
// 避免一份同时带 RatioBasis 与 tier 金额的记录被误判为官网标价。
var officialPriceConverters = []OfficialPriceConverter{
	ratioOfficialPriceConverter{},
	longContextOfficialPriceConverter{},
	tokenOfficialPriceConverter{},
	cacheTTLOfficialPriceConverter{},
	audioOfficialPriceConverter{},
	imageOfficialPriceConverter{},
	perSecondOfficialPriceConverter{},
	perMinuteOfficialPriceConverter{},
	perImageOfficialPriceConverter{},
	perCallOfficialPriceConverter{},
}

// longContextOfficialPriceConverter 识别按输入长度分档的长上下文价格。
// 它必须先于 token 转换器命中：否则一份「>200k 输入」的档位会被当成普通
// token 价，让长上下文溢价消失。
type longContextOfficialPriceConverter struct{}

func (longContextOfficialPriceConverter) ID() OfficialPriceConverterID {
	return OfficialConverterLongContext
}
func (longContextOfficialPriceConverter) Detect(view ChannelOfficialPricing) bool {
	for _, tier := range view.Tiers {
		name := strings.ToLower(strings.TrimSpace(tier.RangeName))
		if strings.Contains(name, "long") || strings.Contains(name, "long_context") {
			return true
		}
		// 输入区间下限达到 200k 即视为长上下文档；这只是识别档位存在，
		// 不代表该档金额可以冒充普通 token 官方价。
		if tier.MinInputTokens >= 200000 {
			return true
		}
	}
	return false
}
func (longContextOfficialPriceConverter) Convert(view ChannelOfficialPricing) OfficialPriceConversion {
	return OfficialPriceConversion{
		Converter:        OfficialConverterLongContext,
		Dimensions:       []OfficialPriceDimension{DimensionLongContext, DimensionInput, DimensionOutput},
		OfficialEligible: true,
		Meta: OfficialPriceConverterMeta{
			BillingUnit:            "per_1m_token",
			TierAware:              true,
			ConditionScoped:        true,
			Repeatable:             false,
			RequiresOfficialSource: true,
			SupportsMultiTier:      true,
			AbsoluteAmount:         true,
		},
	}
}

type ratioOfficialPriceConverter struct{}

func (ratioOfficialPriceConverter) ID() OfficialPriceConverterID { return OfficialConverterRatio }
func (ratioOfficialPriceConverter) Detect(view ChannelOfficialPricing) bool {
	if view.RatioBasis != nil {
		return true
	}
	kind := strings.TrimSpace(view.PriceKind)
	return kind != "" && !ClassifyPriceKind(kind).OfficialEligible
}
func (ratioOfficialPriceConverter) Convert(view ChannelOfficialPricing) OfficialPriceConversion {
	return OfficialPriceConversion{
		Converter:           OfficialConverterRatio,
		OfficialEligible:    false,
		DerivedFromOfficial: view.RatioBasis != nil || ClassifyPriceKind(view.PriceKind).DerivedFromOfficial,
		Basis:               view.RatioBasis,
		Meta: OfficialPriceConverterMeta{
			BillingUnit:            "per_1m_token",
			TierAware:              true,
			ConditionScoped:        false,
			Repeatable:             false,
			RequiresOfficialSource: true,
			SupportsMultiTier:      true,
			AbsoluteAmount:         false,
		},
	}
}

type tokenOfficialPriceConverter struct{}

func (tokenOfficialPriceConverter) ID() OfficialPriceConverterID { return OfficialConverterToken }
func (tokenOfficialPriceConverter) Detect(view ChannelOfficialPricing) bool {
	for _, tier := range view.Tiers {
		if moneyPositive(tier.InputPerMillionUSD) || moneyPositive(tier.OutputPerMillionUSD) ||
			moneyPositive(tier.ThinkingInputPerMillionUSD) || moneyPositive(tier.ThinkingOutputPerMillionUSD) ||
			moneyPositive(tier.MultiInputOutputPerMillionUSD) ||
			moneyPositive(tier.ThinkingMultiInputOutputPerMillionUSD) {
			return true
		}
	}
	return false
}
func (tokenOfficialPriceConverter) Convert(view ChannelOfficialPricing) OfficialPriceConversion {
	return OfficialPriceConversion{
		Converter: OfficialConverterToken,
		Dimensions: []OfficialPriceDimension{
			DimensionInput, DimensionOutput, DimensionThinkingInput, DimensionThinkingOutput,
			DimensionMultiInputOutput, DimensionThinkingMultiOutput,
		},
		OfficialEligible: true,
		Meta: OfficialPriceConverterMeta{
			BillingUnit:            "per_1m_token",
			TierAware:              true,
			Repeatable:             false,
			RequiresOfficialSource: true,
			SupportsMultiTier:      true,
			AbsoluteAmount:         true,
		},
	}
}

type cacheTTLOfficialPriceConverter struct{}

func (cacheTTLOfficialPriceConverter) ID() OfficialPriceConverterID { return OfficialConverterCacheTTL }
func (cacheTTLOfficialPriceConverter) Detect(view ChannelOfficialPricing) bool {
	for _, tier := range view.Tiers {
		if moneyPositive(tier.CachePerMillionUSD) || moneyPositive(tier.CreateCachePerMillionUSD) ||
			moneyPositive(tier.CreateCache1hPerMillionUSD) || moneyPositive(tier.CreateCache12hPerMillionUSD) ||
			moneyPositive(tier.ThinkingCachePerMillionUSD) || moneyPositive(tier.ThinkingCreateCachePerMillionUSD) {
			return true
		}
	}
	return false
}
func (cacheTTLOfficialPriceConverter) Convert(view ChannelOfficialPricing) OfficialPriceConversion {
	return OfficialPriceConversion{
		Converter: OfficialConverterCacheTTL,
		Dimensions: []OfficialPriceDimension{
			DimensionCacheRead, DimensionCacheWrite, DimensionCacheWrite5m,
			DimensionCacheWrite1h, DimensionCacheWrite12h,
			DimensionThinkingCacheRead, DimensionThinkingCacheWrite,
		},
		OfficialEligible: true,
		Meta: OfficialPriceConverterMeta{
			BillingUnit:            "per_1m_token",
			TierAware:              true,
			ConditionScoped:        true,
			Repeatable:             false,
			RequiresOfficialSource: true,
			SupportsMultiTier:      true,
			AbsoluteAmount:         true,
			CacheTTLDimension:      "cache_write_ttl",
		},
	}
}

type audioOfficialPriceConverter struct{}

func (audioOfficialPriceConverter) ID() OfficialPriceConverterID { return OfficialConverterAudio }
func (audioOfficialPriceConverter) Detect(view ChannelOfficialPricing) bool {
	for _, tier := range view.Tiers {
		if moneyPositive(tier.AudioInputPerMillionUSD) || moneyPositive(tier.AudioOutputPerMillionUSD) {
			return true
		}
	}
	return false
}
func (audioOfficialPriceConverter) Convert(view ChannelOfficialPricing) OfficialPriceConversion {
	return OfficialPriceConversion{
		Converter:        OfficialConverterAudio,
		Dimensions:       []OfficialPriceDimension{DimensionAudioInput, DimensionAudioOutput},
		OfficialEligible: true,
		Meta: OfficialPriceConverterMeta{
			BillingUnit:            "per_1m_token",
			TierAware:              true,
			Repeatable:             false,
			RequiresOfficialSource: true,
			SupportsMultiTier:      true,
			AbsoluteAmount:         true,
		},
	}
}

type imageOfficialPriceConverter struct{}

func (imageOfficialPriceConverter) ID() OfficialPriceConverterID { return OfficialConverterImage }
func (imageOfficialPriceConverter) Detect(view ChannelOfficialPricing) bool {
	for _, tier := range view.Tiers {
		if moneyPositive(tier.ImageInputPerMillionUSD) || moneyPositive(tier.ImageOutputPerMillionUSD) ||
			moneyPositive(tier.ImageCachePerMillionUSD) || moneyPositive(tier.ThinkingImageInputPerMillionUSD) {
			return true
		}
	}
	return false
}
func (imageOfficialPriceConverter) Convert(view ChannelOfficialPricing) OfficialPriceConversion {
	return OfficialPriceConversion{
		Converter: OfficialConverterImage,
		Dimensions: []OfficialPriceDimension{
			DimensionImageInput, DimensionImageOutput, DimensionImageCache, DimensionThinkingImageInput,
		},
		OfficialEligible: true,
		Meta: OfficialPriceConverterMeta{
			BillingUnit:            "per_1m_token",
			TierAware:              true,
			Repeatable:             false,
			RequiresOfficialSource: true,
			SupportsMultiTier:      true,
			AbsoluteAmount:         true,
		},
	}
}

type perSecondOfficialPriceConverter struct{}

func (perSecondOfficialPriceConverter) ID() OfficialPriceConverterID {
	return OfficialConverterPerSecond
}
func (perSecondOfficialPriceConverter) Detect(view ChannelOfficialPricing) bool {
	return hasComponentType(view, "per_second", "per-second") || hasTierUnit(view, "per_second", "per-second")
}
func (perSecondOfficialPriceConverter) Convert(view ChannelOfficialPricing) OfficialPriceConversion {
	return OfficialPriceConversion{
		Converter:        OfficialConverterPerSecond,
		Dimensions:       []OfficialPriceDimension{DimensionPerSecond},
		OfficialEligible: true,
		Meta: OfficialPriceConverterMeta{
			BillingUnit:            "per_second",
			TierAware:              false,
			Repeatable:             false,
			RequiresOfficialSource: true,
			SupportsMultiTier:      false,
			AbsoluteAmount:         true,
		},
	}
}

type perMinuteOfficialPriceConverter struct{}

func (perMinuteOfficialPriceConverter) ID() OfficialPriceConverterID {
	return OfficialConverterPerMinute
}
func (perMinuteOfficialPriceConverter) Detect(view ChannelOfficialPricing) bool {
	return hasComponentType(view, "per_minute", "per-minute") || hasTierUnit(view, "per_minute", "per-minute")
}
func (perMinuteOfficialPriceConverter) Convert(view ChannelOfficialPricing) OfficialPriceConversion {
	return OfficialPriceConversion{
		Converter:        OfficialConverterPerMinute,
		Dimensions:       []OfficialPriceDimension{DimensionPerMinute},
		OfficialEligible: true,
		Meta: OfficialPriceConverterMeta{
			BillingUnit:            "per_minute",
			TierAware:              true,
			Repeatable:             false,
			RequiresOfficialSource: true,
			SupportsMultiTier:      true,
			AbsoluteAmount:         true,
		},
	}
}

type perImageOfficialPriceConverter struct{}

func (perImageOfficialPriceConverter) ID() OfficialPriceConverterID { return OfficialConverterPerImage }
func (perImageOfficialPriceConverter) Detect(view ChannelOfficialPricing) bool {
	return hasComponentType(view, "per_image", "per-image") || hasTierUnit(view, "per_image", "per-image")
}
func (perImageOfficialPriceConverter) Convert(view ChannelOfficialPricing) OfficialPriceConversion {
	return OfficialPriceConversion{
		Converter:        OfficialConverterPerImage,
		Dimensions:       []OfficialPriceDimension{DimensionPerImage},
		OfficialEligible: true,
		Meta: OfficialPriceConverterMeta{
			BillingUnit:            "per_image",
			TierAware:              true,
			Repeatable:             false,
			RequiresOfficialSource: true,
			SupportsMultiTier:      true,
			AbsoluteAmount:         true,
		},
	}
}

type perCallOfficialPriceConverter struct{}

func (perCallOfficialPriceConverter) ID() OfficialPriceConverterID { return OfficialConverterPerCall }
func (perCallOfficialPriceConverter) Detect(view ChannelOfficialPricing) bool {
	return hasComponentType(view, "per_call", "per-call") || hasTierUnit(view, "per_call", "per-call")
}
func (perCallOfficialPriceConverter) Convert(view ChannelOfficialPricing) OfficialPriceConversion {
	return OfficialPriceConversion{
		Converter:        OfficialConverterPerCall,
		Dimensions:       []OfficialPriceDimension{DimensionPerCall},
		OfficialEligible: true,
		Meta: OfficialPriceConverterMeta{
			BillingUnit:            "per_call",
			TierAware:              false,
			Repeatable:             false,
			RequiresOfficialSource: true,
			SupportsMultiTier:      false,
			AbsoluteAmount:         true,
		},
	}
}

// ConvertOfficialPriceView 选择唯一主转换器。无匹配形状时 fail-closed 返回
// 错误，调用方必须保留原始价格但不能标 VERIFIED。
func ConvertOfficialPriceView(view ChannelOfficialPricing) (OfficialPriceConversion, error) {
	for _, converter := range officialPriceConverters {
		if converter.Detect(view) {
			return converter.Convert(view), nil
		}
	}
	return OfficialPriceConversion{}, ErrOfficialConverterNoMatch
}

// ErrOfficialConverterNoMatch 表示没有可安全声明的计费类型；它不删除价格，
// 只让上层证据判定 fail-closed。
var ErrOfficialConverterNoMatch = errOfficialConverter("official price shape has no registered converter")

type errOfficialConverter string

func (e errOfficialConverter) Error() string { return string(e) }

func hasComponentType(view ChannelOfficialPricing, types ...string) bool {
	for _, component := range view.ComponentPrices {
		componentType := strings.ToLower(strings.TrimSpace(component.Type))
		for _, want := range types {
			if componentType == want {
				return true
			}
		}
	}
	return false
}

func hasTierUnit(view ChannelOfficialPricing, units ...string) bool {
	for _, tier := range view.Tiers {
		tierUnit := strings.ToLower(strings.TrimSpace(tier.Unit))
		for _, want := range units {
			if tierUnit == want {
				return true
			}
		}
	}
	return false
}
