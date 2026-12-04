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
