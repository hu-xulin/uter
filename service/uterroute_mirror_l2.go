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
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/uter-ai/uter/pkg/billingexpr"
)

// 本文件实现设计 §6 的 L2 派生层：目录价 / 分档价 / 分组价 / 生效价。
//
// 四条硬约束：
//  1. 纯函数：只读 L1 原语，不落库、不覆盖原语，同一输入必得同一输出；
//  2. 逐维度：多单位档位绝不压成单一标量，每个维度保留自己的单价与单位；
//  3. 折扣与时间乘子解耦：折扣是等级×分组的外部因子，时间乘子在表达式内部求值，
//     两者不得互相吸收；
//  4. 缺证据 fail-closed：折扣取不到、表达式无系数、单位不可比价时返回明确状态，
//     不猜值、不用其他档位补位。

// L2 派生状态。任何非 OK 状态都禁止进入展示与计费。
const (
	UterRouteMirrorPriceOK              = "OK"
	UterRouteMirrorPriceNoDiscount      = "NO_DISCOUNT"
	UterRouteMirrorPriceNoCatalogue     = "NO_CATALOGUE"
	UterRouteMirrorPriceUnsupportedMode = "UNSUPPORTED_MODE"
	UterRouteMirrorPriceModelMissing    = "MODEL_MISSING"
)

// UterRouteMirrorTier 是表达式的一个档位：档位名 + 该档逐维度单价。
// 档位是维度内的细分，不是新维度；多单位档位在这里保持多维度。
type UterRouteMirrorTier struct {
	Label      string                      `json:"label"`
	Body       string                      `json:"body"`
	Dimensions []UterRouteMirrorDimension  `json:"dimensions,omitempty"`
	// Comparable 为 false 表示该档含多个计价单位，不可压成单一标量比价。
	Comparable bool `json:"comparable"`
}

// UterRouteMirrorPrice 是一个 (模型, 等级) 组合的派生结果。
type UterRouteMirrorPrice struct {
	ModelName string              `json:"model_name"`
	Level     string              `json:"level"`
	Group     string              `json:"group"`
	Mode      UterRouteMirrorMode `json:"mode"`
	Status    string              `json:"status"`
	// DiscountRatio 是设计 §5 两级回退后的分组倍率。
	DiscountRatio float64 `json:"discount_ratio,omitempty"`
	// Catalogue 是上游目录价（未折扣），逐维度。
	Catalogue []UterRouteMirrorDimension `json:"catalogue,omitempty"`
	// GroupPrice 是目录价 × 分组倍率，逐维度。
	GroupPrice []UterRouteMirrorDimension `json:"group_price,omitempty"`
	// Tiers 是表达式全部档位（仅 E 模式），逐档逐维度。
	Tiers []UterRouteMirrorTier `json:"tiers,omitempty"`
	// Comparable 表示该模型能否压成单一主价；多单位模型恒为 false。
	Comparable bool `json:"comparable"`
}

// DeriveUterRouteMirrorPrice 按等级派生一个模型的价格。折扣解析委托
// UterRouteDiscountForModel（唯一真源），本函数只负责把原语换算成金额。
func DeriveUterRouteMirrorPrice(
	snapshot *UpstreamSnapshot,
	spec UterRouteMirrorModelSpec,
	level string,
) UterRouteMirrorPrice {
	price := UterRouteMirrorPrice{
		ModelName: spec.ModelName,
		Level:     strings.TrimSpace(level),
		Mode:      spec.Mode,
	}
	item, ok := findUterRouteModel(snapshot, spec.ModelName)
	if !ok {
		price.Status = UterRouteMirrorPriceModelMissing
		return price
	}
	ratio, group, ok := UterRouteDiscountForModel(snapshot, item, level)
	if !ok {
		price.Status = UterRouteMirrorPriceNoDiscount
		return price
	}
	price.Group = group
	price.DiscountRatio = ratio

	switch spec.Mode {
	case UterRouteMirrorModeExpression:
		price.Catalogue = append([]UterRouteMirrorDimension(nil), spec.Dimensions...)
		price.GroupPrice = scaleUterRouteMirrorDimensions(price.Catalogue, ratio)
		price.Tiers = parseUterRouteMirrorTiers(spec.Expression)
	case UterRouteMirrorModeRatio:
		price.Catalogue = deriveUterRouteRatioCatalogue(spec)
		price.GroupPrice = scaleUterRouteMirrorDimensions(price.Catalogue, ratio)
	case UterRouteMirrorModePerCall:
		price.Catalogue = append([]UterRouteMirrorDimension(nil), spec.Dimensions...)
		price.GroupPrice = scaleUterRouteMirrorDimensions(price.Catalogue, ratio)
	default:
		price.Status = UterRouteMirrorPriceUnsupportedMode
		return price
	}
	if len(price.Catalogue) == 0 {
		price.Status = UterRouteMirrorPriceNoCatalogue
		return price
	}
	price.Status = UterRouteMirrorPriceOK
	price.Comparable = len(price.Catalogue) == 1
	return price
}

// Evaluate 用真实引擎按当前时刻求值，返回本次请求的计费金额（未乘分组倍率）。
// 这是"生效价"的唯一实现：时间乘子（weekday/hour/month）由引擎在表达式内部
// 求值，调用方不得再对结果叠加任何时间缩放。
func (price UterRouteMirrorPrice) Evaluate(
	expression string,
	params billingexpr.TokenParams,
	request billingexpr.RequestInput,
	at time.Time,
) (float64, error) {
	if strings.TrimSpace(expression) == "" {
		return 0, fmt.Errorf("uterroute mirror: empty expression")
	}
	amount, _, err := billingexpr.RunExprWithRequestAt(expression, params, request, at)
	if err != nil {
		return 0, err
	}
	if amount < 0 {
		return 0, fmt.Errorf("uterroute mirror: negative expression result")
	}
	return amount, nil
}

// deriveUterRouteRatioCatalogue 实现设计 §6 的 R 模式口径：
// input = model_ratio × 2，其余维度由 input 派生，cache_storage 独立累加。
func deriveUterRouteRatioCatalogue(spec UterRouteMirrorModelSpec) []UterRouteMirrorDimension {
	input := spec.Dimension(UterRouteMirrorDimInput)
	if !input.Present {
		return nil
	}
	base := input.Value * 2
	out := []UterRouteMirrorDimension{{
		Key: UterRouteMirrorDimInput, Present: true, Value: base,
		Unit: UterRouteMirrorUnitUSDPer1M, Source: input.Source,
	}}
	multiply := func(key, ratioKey string) {
		ratio := spec.Dimension(ratioKey)
		if !ratio.Present {
			return
		}
		value := base * ratio.Value
		if !validUpstreamRatio(value) {
			return
		}
		out = append(out, UterRouteMirrorDimension{
			Key: key, Present: true, Value: value,
			Unit: UterRouteMirrorUnitUSDPer1M, Source: ratio.Source,
		})
	}
	multiply(UterRouteMirrorDimOutput, UterRouteMirrorDimOutput)
	multiply(UterRouteMirrorDimCacheRead, UterRouteMirrorDimCacheRead)
	multiply(UterRouteMirrorDimCacheWrite, UterRouteMirrorDimCacheWrite)
	multiply(UterRouteMirrorDimImageInput, UterRouteMirrorDimImageInput)
	multiply(UterRouteMirrorDimAudioInput, UterRouteMirrorDimAudioInput)
	// cache_storage 是绝对 USD 单价，不随 input 缩放。
	if storage := spec.Dimension(UterRouteMirrorDimCacheStorage); storage.Present {
		out = append(out, storage)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// scaleUterRouteMirrorDimensions 对每个维度独立乘分组倍率。多单位维度各自
// 缩放，不存在"先把档位压成标量再缩放"的路径。
func scaleUterRouteMirrorDimensions(
	dimensions []UterRouteMirrorDimension,
	ratio float64,
) []UterRouteMirrorDimension {
	if !validUpstreamRatio(ratio) {
		return nil
	}
	out := make([]UterRouteMirrorDimension, 0, len(dimensions))
	for _, dimension := range dimensions {
		if !dimension.Present {
			continue
		}
		scaled := dimension
		scaled.Value = dimension.Value * ratio
		out = append(out, scaled)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// uterRouteMirrorTierPattern 匹配所有 tier("label", body)。body 允许一层括号，
// 覆盖 `(duration>0?duration:5) * 0.08` 与 `fixed(0.05) * image_count` 两种形态。
var uterRouteMirrorTierPattern = regexp.MustCompile(`tier\(\s*"([^"]+)"\s*,\s*((?:[^()]|\([^()]*\))*)\)`)

// uterRouteMirrorExprIdentifiers 把表达式标识符映射到设计 §4 的维度键。
var uterRouteMirrorExprIdentifiers = map[string]string{
	"p":      UterRouteMirrorDimInput,
	"c":      UterRouteMirrorDimOutput,
	"cr":     UterRouteMirrorDimCacheRead,
	"cc":     UterRouteMirrorDimCacheWrite,
	"cc1h":   UterRouteMirrorDimCacheWrite1h,
	"cc12h":  UterRouteMirrorDimCacheWrite12,
	"img":    UterRouteMirrorDimImageInput,
	"img_o":  UterRouteMirrorDimImageOutput,
	"img_cr": UterRouteMirrorDimImageCache,
	"ai":     UterRouteMirrorDimAudioInput,
	"ao":     UterRouteMirrorDimAudioOutput,
}

// parseUterRouteMirrorTiers 解析表达式全部档位，逐档逐维度。任何一档含两个
// 以上计价单位时 Comparable=false——这是设计 §7 的 V27 约束。
func parseUterRouteMirrorTiers(expression string) []UterRouteMirrorTier {
	matches := uterRouteMirrorTierPattern.FindAllStringSubmatch(expression, -1)
	if len(matches) == 0 {
		return nil
	}
	tiers := make([]UterRouteMirrorTier, 0, len(matches))
	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		tier := UterRouteMirrorTier{Label: match[1], Body: strings.TrimSpace(match[2])}
		tier.Dimensions = uterRouteMirrorTierDimensions(tier.Body)
		tier.Comparable = len(tier.Dimensions) == 1
		tiers = append(tiers, tier)
	}
	return tiers
}

// uterRouteMirrorTierDimensions 逐维度提取一个档位的单价。
func uterRouteMirrorTierDimensions(body string) []UterRouteMirrorDimension {
	seen := make(map[string]bool, 6)
	out := make([]UterRouteMirrorDimension, 0, 6)
	for _, term := range uterRouteExprTerm.FindAllStringSubmatch(body, -1) {
		if len(term) < 3 {
			continue
		}
		identifier := term[1]
		if identifier == "duration" || identifier == "image_count" {
			continue // 由下方专用形态处理
		}
		key, ok := uterRouteMirrorExprIdentifiers[identifier]
		if !ok || seen[key] {
			continue
		}
		value, err := strconv.ParseFloat(term[2], 64)
		if err != nil || !validUpstreamRatio(value) {
			continue
		}
		seen[key] = true
		out = append(out, UterRouteMirrorDimension{
			Key: key, Present: true, Value: value,
			Unit: UterRouteMirrorUnitUSDPer1M, Source: "tier." + key,
		})
	}
	if seconds, ok := uterRouteDurationUnitPrices(body); ok {
		out = append(out, UterRouteMirrorDimension{
			Key: UterRouteMirrorDimPerSecond, Present: true, Value: seconds.Input,
			Unit: UterRouteMirrorUnitUSDPerSec, Source: "tier.per_second",
		})
	}
	if perImage, ok := uterRoutePerImagePrice(body); ok {
		out = append(out, UterRouteMirrorDimension{
			Key: UterRouteMirrorDimPerImage, Present: true, Value: perImage,
			Unit: UterRouteMirrorUnitUSDPerImg, Source: "tier.per_image",
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func findUterRouteModel(snapshot *UpstreamSnapshot, name string) (UpstreamModelRecord, bool) {
	if snapshot == nil {
		return UpstreamModelRecord{}, false
	}
	name = strings.TrimSpace(name)
	for _, item := range snapshot.Models {
		if strings.TrimSpace(item.ModelName) == name {
			return item, true
		}
	}
	return UpstreamModelRecord{}, false
}
