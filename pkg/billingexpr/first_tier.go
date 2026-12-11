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
package billingexpr

import (
	"regexp"
	"strconv"
	"strings"
)

// FirstTier 是表达式第一个 tier(...) 调用的结构化解析结果。
//
// 方案 §7.1 已授权"多档角标按第一档比价"，而第一档是表达式结构属性，
// 不是运行时求值结果（求值会按当前时刻/用量命中其他档）。此前比较引擎
// 自建正则解析表达式，形成第三套解析路径（§7.3 明令收敛）。现由本函数
// 作为唯一的结构化提取入口：调用方只消费 FirstTier，不再持有表达式正则。
type FirstTier struct {
	// Label 是第一个 tier 调用的标签，例如 "720p"。
	Label string
	// Body 是该档的分支体文本，用于审计复现。
	Body string
	// UnitAmount 是分支体内唯一的单价常量（USD per token / per second / per image）。
	// 出现两个及以上计价单位时保持 0，调用方必须判为不可比较。
	UnitAmount float64
	// UnitVar 是单价对应的计量变量（p/c/duration/image_count/...），可能为空。
	UnitVar string
	// OK 表示成功提取到第一档。
	OK bool
}

var (
	firstTierCallPattern = regexp.MustCompile(`tier\(\s*"([^"]+)"\s*,\s*((?:[^()]|\([^()]*\))*)\)`)
	firstTierUnitPattern = regexp.MustCompile(`(?:u\(\s*["']([^"']+)["']\s*\)|\bduration\b|\b([a-z_]+))\s*\*\s*([0-9]+(?:\.[0-9]+)?)`)
	firstTierCondPattern = regexp.MustCompile(`==\s*"([^"]+)"`)
	// allTiersDurationPattern 覆盖视频档位常见的 "duration * X" 与
	// "(duration > 0 ? duration : 5) * X" 两种写法。后者若交给通用 unit
	// 正则会把内层 `duration > 0` / `duration : 5` 误判为零系数。
	allTiersDurationPattern = regexp.MustCompile(`(?:\(([^()]*\bduration\b[^()]*)\)|\bduration\b)\s*\*\s*([0-9]+(?:\.[0-9]+)?)`)
)

// ParseFirstTier 提取表达式中第一个 tier 调用的标签、分支体与唯一单价。
func ParseFirstTier(expression string) FirstTier {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return FirstTier{}
	}
	match := firstTierCallPattern.FindStringSubmatchIndex(expression)
	if len(match) < 6 {
		return FirstTier{}
	}
	label := expression[match[2]:match[3]]
	body := expression[match[4]:match[5]]

	amount := 0.0
	unitVar := ""
	for _, unit := range firstTierUnitPattern.FindAllStringSubmatch(body, -1) {
		if len(unit) < 4 {
			continue
		}
		value, err := strconv.ParseFloat(unit[3], 64)
		if err != nil || value <= 0 {
			return FirstTier{}
		}
		if amount > 0 {
			// 一个档位有两个计价单位，无法独立归因到唯一售价。
			return FirstTier{Label: label, Body: body, OK: true, UnitAmount: 0}
		}
		amount = value
		switch {
		case unit[1] != "":
			unitVar = unit[1]
		case unit[2] != "":
			unitVar = unit[2]
		default:
			unitVar = "duration"
		}
	}
	if amount <= 0 {
		return FirstTier{Label: label, Body: body, OK: true}
	}
	return FirstTier{Label: label, Body: body, UnitAmount: amount, UnitVar: unitVar, OK: true}
}

// FirstTierDimensionPrices 返回第一个 tier(...) 分支体内各计价变量的静态单价。
//
// 它只解析表达式结构中的首档系数，不注入 hour/weekday 等当前时刻乘子。
// 供卡片首档展示与角标比较共用，避免 Uter-Router 这类
// `(tier("base", ...)) * (weekday(...) ? 0.5 : 1)` 表达式在比较时被外部
// 时段乘子二次折价。同一变量出现冲突系数或解析失败时返回 nil，调用方必须
// fail-closed 回退，不能猜一个价格继续比较。
func FirstTierDimensionPrices(expression string) map[string]float64 {
	first := ParseFirstTier(expression)
	if !first.OK || strings.TrimSpace(first.Body) == "" {
		return nil
	}
	prices := make(map[string]float64)
	for _, unit := range firstTierUnitPattern.FindAllStringSubmatch(first.Body, -1) {
		if len(unit) < 4 {
			return nil
		}
		key := strings.ToLower(strings.TrimSpace(unit[1]))
		if key == "" {
			key = strings.ToLower(strings.TrimSpace(unit[2]))
		}
		if key == "" && strings.HasPrefix(strings.ToLower(strings.TrimSpace(unit[0])), "duration") {
			key = "duration"
		}
		if key == "" {
			return nil
		}
		value, err := strconv.ParseFloat(unit[3], 64)
		if err != nil || value <= 0 {
			return nil
		}
		if existing, ok := prices[key]; ok && existing != value {
			return nil
		}
		prices[key] = value
	}
	if len(prices) == 0 {
		return nil
	}
	return prices
}

// FirstTierConditions 返回表达式在第一个 tier 调用之前出现的条件字面量。
// 它们用于把销售档位匹配到同条件的官方档，而不是按数组下标对齐。
func FirstTierConditions(expression string) []string {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return nil
	}
	match := firstTierCallPattern.FindStringSubmatchIndex(expression)
	if len(match) < 2 {
		return nil
	}
	prefix := expression[:match[0]]
	values := make([]string, 0, 2)
	for _, cond := range firstTierCondPattern.FindAllStringSubmatch(prefix, -1) {
		if len(cond) > 1 {
			values = append(values, cond[1])
		}
	}
	return values
}

// TierPrice 是表达式中一个 tier(...) 调用的结构化单价。
// 它是 ParseAllTiers 的输出，沿用 ParseFirstTier 的同一套正则与判定，
// 保证多档比价与首档比价不会出现两套解析口径。
type TierPrice struct {
	Label      string
	UnitAmount float64
	UnitVar    string
	OK         bool
}

// ParseAllTiers 按出现顺序提取表达式中每一个 tier(...) 调用的单价。
// 供"优特原价多档"这类需要逐档真值的展示路径使用：每档金额都来自表达式
// 原文，不做跨档推导。多计价单位的档位 UnitAmount 置 0（不可独立比价）。
// 少于两档时返回已解析的档位，调用方自行决定是否回退单档路径。
func ParseAllTiers(expression string) []TierPrice {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return nil
	}
	matches := firstTierCallPattern.FindAllStringSubmatch(expression, -1)
	if len(matches) == 0 {
		return nil
	}
	out := make([]TierPrice, 0, len(matches))
	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		label, body := match[1], match[2]
		amount := 0.0
		unitVar := ""
		conflict := false
		// Video/resolution tiers are priced per duration, often with a clamped
		// `(duration > 0 ? duration : 5) * X` body. Try the dedicated duration
		// pattern first; if it prices the whole tier, use it and skip the
		// generic pattern so inner `duration > 0` tokens cannot zero it out.
		if d := allTiersDurationPattern.FindStringSubmatch(body); len(d) >= 3 {
			if value, err := strconv.ParseFloat(d[2], 64); err == nil && value > 0 {
				amount = value
				unitVar = "duration"
			}
		}
		if amount == 0 {
			for _, unit := range firstTierUnitPattern.FindAllStringSubmatch(body, -1) {
				if len(unit) < 4 {
					continue
				}
				value, err := strconv.ParseFloat(unit[3], 64)
				if err != nil || value <= 0 {
					continue
				}
				if amount > 0 {
					conflict = true
					break
				}
				amount = value
				switch {
				case unit[1] != "":
					unitVar = unit[1]
				case unit[2] != "":
					unitVar = unit[2]
				default:
					unitVar = "duration"
				}
			}
		}
		if conflict {
			amount = 0
		}
		out = append(out, TierPrice{Label: label, UnitAmount: amount, UnitVar: unitVar, OK: amount > 0})
	}
	return out
}
