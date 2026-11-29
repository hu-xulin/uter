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
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	xhtml "golang.org/x/net/html"
)

// ---------------- shared parsing helpers ----------------

var (
	officialSymbolMoneyPattern  = regexp.MustCompile(`(?:US\$|\\\$|\$|¥|￥)\s*([0-9]+(?:\.[0-9]+)?)`)
	officialUnitMoneyPattern    = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*(?:元|美元)`)
	officialPlainMoneyPattern   = regexp.MustCompile(`\b([0-9]+(?:\.[0-9]+)?)\b`)
	officialSeparatorPattern    = regexp.MustCompile(`^:?-{3,}:?$`)
	offiicalMarkupPattern       = regexp.MustCompile("[`*\\[\\]()]")
	officialGenericModelPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._\- ]{2,}`)
)

func normalizeOfficialModelName(raw string) string {
	name := strings.TrimSpace(offiicalMarkupPattern.ReplaceAllString(raw, ""))
	name = strings.ToLower(name)
	if idx := strings.LastIndex(name, "/"); idx >= 0 {
		name = name[idx+1:]
	}
	name = strings.TrimPrefix(name, "fw-")
	name = strings.TrimPrefix(name, "system.ai.")
	name = strings.TrimSpace(strings.ReplaceAll(name, " ", "-"))
	for strings.Contains(name, "--") {
		name = strings.ReplaceAll(name, "--", "-")
	}
	return strings.Trim(name, "-")
}

func addOfficialAliases(out map[string]map[string]float64, canonical string, aliases ...string) {
	entry, ok := out[canonical]
	if !ok || len(entry) == 0 {
		return
	}
	for _, alias := range aliases {
		alias = normalizeOfficialModelName(alias)
		if alias == "" || alias == canonical {
			continue
		}
		if existing, ok := out[alias]; ok && len(existing) > 0 {
			continue
		}
		out[alias] = entry
	}
}

// parseOfficialMoney returns the effective amount and its currency. When a
// cell shows a struck-through old price followed by a current price, the last
// amount wins. An unlabelled number uses the caller's page currency.
func parseOfficialMoney(cell, defaultCurrency string) (float64, string, bool) {
	trimmed := strings.TrimSpace(cell)
	if trimmed == "" {
		return 0, "", false
	}
	if parts := strings.Split(trimmed, "~~"); len(parts) > 1 {
		for i := len(parts) - 1; i >= 0; i-- {
			if value, currency, ok := parseOfficialMoney(parts[i], defaultCurrency); ok {
				return value, currency, true
			}
		}
		return 0, "", false
	}
	if matches := officialSymbolMoneyPattern.FindAllStringSubmatch(trimmed, -1); len(matches) > 0 {
		last := matches[len(matches)-1][0]
		value, err := strconv.ParseFloat(matches[len(matches)-1][1], 64)
		if err != nil {
			return 0, "", false
		}
		currency := "USD"
		if strings.Contains(last, "¥") || strings.Contains(last, "￥") {
			currency = "CNY"
		}
		return value, currency, true
	}
	if matches := officialUnitMoneyPattern.FindAllStringSubmatch(trimmed, -1); len(matches) > 0 {
		value, err := strconv.ParseFloat(matches[len(matches)-1][1], 64)
		if err != nil {
			return 0, "", false
		}
		currency := "CNY"
		if strings.Contains(trimmed, "美元") {
			currency = "USD"
		}
		return value, currency, true
	}
	if matches := officialPlainMoneyPattern.FindAllStringSubmatch(trimmed, -1); len(matches) > 0 {
		value, err := strconv.ParseFloat(matches[len(matches)-1][1], 64)
		if err != nil {
			return 0, "", false
		}
		return value, defaultCurrency, true
	}
	return 0, "", false
}

func splitOfficialTableRows(doc string) [][]string {
	rows := make([][]string, 0)
	for _, line := range strings.Split(doc, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		parts := strings.Split(strings.Trim(line, "|"), "|")
		separator := true
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
			if !officialSeparatorPattern.MatchString(parts[i]) {
				separator = false
			}
		}
		if !separator {
			rows = append(rows, parts)
		}
	}
	return rows
}

type officialTokenTableSpec struct {
	modelPattern    *regexp.Regexp
	defaultCurrency string
	skipHeader      func(header string) bool
}

// parseOfficialTokenTables reads standard Markdown tables where the first
// column is a model name and later columns are input/output/cache prices.
func parseOfficialTokenTables(doc string, spec officialTokenTableSpec) map[string]map[string]float64 {
	out := map[string]map[string]float64{}
	modelIdx, inputIdx, outputIdx, cacheIdx, createIdx := -1, -1, -1, -1, -1
	for _, row := range splitOfficialTableRows(doc) {
		joined := strings.ToLower(strings.Join(row, " "))
		if strings.Contains(joined, "model") || strings.Contains(joined, "模型") {
			modelIdx, inputIdx, outputIdx, cacheIdx, createIdx = -1, -1, -1, -1, -1
			if spec.skipHeader != nil && spec.skipHeader(joined) {
				modelIdx = -2
				continue
			}
			for i, cell := range row {
				lower := strings.ToLower(cell)
				if modelIdx < 0 && (strings.Contains(lower, "model") || strings.Contains(cell, "模型")) {
					modelIdx = i
					continue
				}
				if cacheIdx < 0 && (strings.Contains(lower, "cache hit") || strings.Contains(lower, "cached input") || strings.Contains(cell, "缓存命中")) {
					cacheIdx = i
					continue
				}
				if strings.Contains(lower, "cache write") || strings.Contains(cell, "缓存写入") {
					createIdx = i
					continue
				}
				if inputIdx < 0 && (strings.Contains(lower, "input") || strings.Contains(cell, "输入")) && !strings.Contains(lower, "cache") {
					inputIdx = i
					continue
				}
				if outputIdx < 0 && (strings.Contains(lower, "output") || strings.Contains(cell, "输出")) {
					outputIdx = i
				}
			}
			continue
		}
		if modelIdx < 0 || modelIdx >= len(row) {
			continue
		}
		match := spec.modelPattern.FindString(row[modelIdx])
		if match == "" {
			continue
		}
		model := normalizeOfficialModelName(match)
		if model == "" || model == "model" || model == "模型" {
			continue
		}
		input, inputCurrency, inputOK := 0.0, spec.defaultCurrency, false
		if inputIdx >= 0 && inputIdx < len(row) {
			input, inputCurrency, inputOK = parseOfficialMoney(row[inputIdx], spec.defaultCurrency)
		}
		if !inputOK || input <= 0 {
			continue
		}
		inputUSD := toUSDAmount(input, inputCurrency)
		entry := tokenReference(inputUSD, 0)
		if entry == nil {
			continue
		}
		if outputIdx >= 0 && outputIdx < len(row) {
			if output, currency, ok := parseOfficialMoney(row[outputIdx], spec.defaultCurrency); ok && output > 0 {
				entry["completion_ratio"] = toUSDAmount(output, currency) / inputUSD
			}
		}
		if cacheIdx >= 0 && cacheIdx < len(row) {
			if cache, currency, ok := parseOfficialMoney(row[cacheIdx], spec.defaultCurrency); ok && cache > 0 {
				entry["cache_ratio"] = toUSDAmount(cache, currency) / inputUSD
			}
		}
		if createIdx >= 0 && createIdx < len(row) {
			if create, currency, ok := parseOfficialMoney(row[createIdx], spec.defaultCurrency); ok && create > 0 {
				entry["create_cache_ratio"] = toUSDAmount(create, currency) / inputUSD
			}
		}
		if _, exists := out[model]; !exists {
			out[model] = entry
		}
	}
	return out
}

func htmlTablesToMarkdown(doc string) string {
	root, err := xhtml.Parse(strings.NewReader(doc))
	if err != nil {
		return ""
	}
	var builder strings.Builder
	walkOfficialHTMLTables(root, &builder)
	return builder.String()
}

func walkOfficialHTMLTables(node *xhtml.Node, builder *strings.Builder) {
	if node.Type == xhtml.ElementNode && node.Data == "table" {
		for row := node.FirstChild; row != nil; row = row.NextSibling {
			collectOfficialHTMLTableRows(row, builder)
		}
		builder.WriteString("\n")
		return
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		walkOfficialHTMLTables(child, builder)
	}
}

func collectOfficialHTMLTableRows(node *xhtml.Node, builder *strings.Builder) {
	if node.Type == xhtml.ElementNode && node.Data == "tr" {
		cells := make([]string, 0, 4)
		for cell := node.FirstChild; cell != nil; cell = cell.NextSibling {
			if cell.Type != xhtml.ElementNode || (cell.Data != "td" && cell.Data != "th") {
				continue
			}
			cells = append(cells, strings.Join(strings.Fields(officialNodeText(cell)), " "))
		}
		if len(cells) > 0 {
			builder.WriteString("| " + strings.Join(cells, " | ") + " |\n")
		}
		return
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		collectOfficialHTMLTableRows(child, builder)
	}
}

func officialNodeText(node *xhtml.Node) string {
	if node.Type == xhtml.TextNode {
		return node.Data
	}
	var builder strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		builder.WriteString(officialNodeText(child))
	}
	return builder.String()
}

// ---------------- Alibaba ----------------

func fetchAlibabaOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	page, err := parseBailianPricingMarkdown(doc)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]float64{}
	for region, byModel := range page {
		currency, knownCurrency := bailianCurrencyForRegion(region)
		if !knownCurrency || currency == "" {
			continue
		}
		for model, ranges := range byModel {
			entry := map[string]float64{}
			var inputUSD float64
			// Inputs first so output/cache ratios can be derived from the same
			// tier. Peak/off-peak variants keep the first documented row.
			for _, priceRange := range ranges {
				for _, price := range priceRange.Prices {
					typeName := strings.ToLower(price.Type)
					if !strings.Contains(typeName, "input") || !strings.Contains(typeName, "token") || strings.Contains(typeName, "cache") {
						continue
					}
					value, err := strconv.ParseFloat(strings.TrimSpace(price.Price), 64)
					if err != nil || value <= 0 {
						continue
					}
					inputUSD = officialUnitUSD(value, price.PriceUnit, currency)
					if inputUSD > 0 {
						entry["model_ratio"] = inputUSD / 2
						break
					}
				}
				if inputUSD > 0 {
					break
				}
			}
			for _, priceRange := range ranges {
				for _, price := range priceRange.Prices {
					typeName := strings.ToLower(price.Type)
					value, err := strconv.ParseFloat(strings.TrimSpace(price.Price), 64)
					if err != nil || value <= 0 {
						continue
					}
					unit, _ := normalizeBailianPriceUnit(price.PriceUnit)
					switch {
					case unit == "per_second":
						if _, exists := entry["official_price_per_second"]; !exists {
							entry["official_price_per_second"] = officialUnitUSD(value, price.PriceUnit, currency)
						}
					case unit == "per_image":
						if _, exists := entry["official_price_per_image"]; !exists {
							entry["official_price_per_image"] = officialUnitUSD(value, price.PriceUnit, currency)
						}
					case strings.Contains(typeName, "output") && strings.Contains(typeName, "token"):
						if inputUSD > 0 {
							if _, exists := entry["completion_ratio"]; !exists {
								outputUSD := officialUnitUSD(value, price.PriceUnit, currency)
								if outputUSD > 0 {
									entry["completion_ratio"] = outputUSD / inputUSD
								}
							}
						}
					case strings.Contains(typeName, "cache") && strings.Contains(typeName, "creation"):
						if inputUSD > 0 {
							if _, exists := entry["create_cache_ratio"]; !exists {
								creationUSD := officialUnitUSD(value, price.PriceUnit, currency)
								if creationUSD > 0 {
									entry["create_cache_ratio"] = creationUSD / inputUSD
								}
							}
						}
					case strings.Contains(typeName, "cache") && strings.Contains(typeName, "token"):
						if inputUSD > 0 {
							if _, exists := entry["cache_ratio"]; !exists {
								cacheUSD := officialUnitUSD(value, price.PriceUnit, currency)
								if cacheUSD > 0 {
									entry["cache_ratio"] = cacheUSD / inputUSD
								}
							}
						}
					}
				}
			}
			if len(entry) > 0 {
				out[normalizeOfficialModelName(model)] = entry
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no Alibaba official prices parsed")
	}
	return out, nil
}

func officialUnitUSD(value float64, rawUnit, currency string) float64 {
	usd := toUSDAmount(value, currency)
	unit, _ := normalizeBailianPriceUnit(rawUnit)
	switch unit {
	case "per_1k_tokens":
		return usd * 1000
	default:
		return usd
	}
}

// ---------------- DeepSeek ----------------

var (
	deepSeekModelColumnPattern = regexp.MustCompile(`(?i)deepseek-[a-z0-9.\-]+`)
	deepSeekInputRowPattern    = regexp.MustCompile(`(?i)1M INPUT TOKENS.*CACHE MISS`)
	deepSeekOutputRowPattern   = regexp.MustCompile(`(?i)1M OUTPUT TOKENS`)
	deepSeekPeakPattern        = regexp.MustCompile(`(?i)peak`)
)

func fetchDeepSeekOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	out := parseDeepSeekOfficialPricing(doc)
	if len(out) == 0 {
		return nil, fmt.Errorf("no DeepSeek official prices parsed")
	}
	return out, nil
}

func parseDeepSeekOfficialPricing(doc string) map[string]map[string]float64 {
	rows := splitOfficialTableRows(doc)
	if len(rows) == 0 {
		return nil
	}
	// Keep the original column indexes: the first three cells are row labels.
	columns := map[int]string{}
	for i, cell := range rows[0] {
		if i < 3 {
			continue
		}
		if match := deepSeekModelColumnPattern.FindString(cell); match != "" {
			columns[i] = normalizeOfficialModelName(match)
		}
	}
	if len(columns) == 0 {
		return nil
	}
	inputs := map[int]float64{}
	outputs := map[int]float64{}
	for _, row := range rows {
		if len(row) < 4 || !deepSeekPeakPattern.MatchString(row[2]) {
			continue
		}
		if deepSeekInputRowPattern.MatchString(row[1]) {
			for col := range columns {
				if col >= len(row) {
					continue
				}
				if value, currency, ok := parseOfficialMoney(row[col], "USD"); ok {
					inputs[col] = toUSDAmount(value, currency)
				}
			}
		}
		if deepSeekOutputRowPattern.MatchString(row[1]) {
			for col := range columns {
				if col >= len(row) {
					continue
				}
				if value, currency, ok := parseOfficialMoney(row[col], "USD"); ok {
					outputs[col] = toUSDAmount(value, currency)
				}
			}
		}
	}
	out := map[string]map[string]float64{}
	for col, name := range columns {
		entry := tokenReference(inputs[col], outputs[col])
		if entry == nil {
			continue
		}
		out[name] = entry
	}
	// The official page documents these legacy aliases are billed at the
	// current Flash/Pro prices.
	addOfficialAliases(out, "deepseek-flash",
		"deepseek-v4-flash", "deepseek-v4-flash-0731",
		"deepseek-v4.1-flash", "deepseek-v4.1-flash-1017")
	addOfficialAliases(out, "deepseek-v4-pro", "deepseek-v4-pro-0813")
	return out
}

// ---------------- Markdown / HTML tables ----------------

func fetchMarkdownTableOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	if strings.Contains(doc, "<table") {
		doc = htmlTablesToMarkdown(doc)
	}
	currency := "USD"
	if strings.Contains(doc, "元／百万") || strings.Contains(doc, "元/百万") {
		currency = "CNY"
	}
	spec := officialTokenTableSpec{
		modelPattern:    officialGenericModelPattern,
		defaultCurrency: currency,
		skipHeader: func(header string) bool {
			return strings.Contains(header, "batch") || strings.Contains(header, "fast mode") || strings.Contains(header, "cache hit multiplier")
		},
	}
	out := parseOfficialTokenTables(doc, spec)
	if len(out) == 0 {
		return nil, fmt.Errorf("no table prices parsed from %s", url)
	}
	return out, nil
}

var zaiModelPattern = regexp.MustCompile(`(?i)GLM-[A-Za-z0-9.\-]+`)
var stepFunModelPattern = regexp.MustCompile("(?i)`step-[a-z0-9.\\-]+`")

func fetchZaiOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	out := parseOfficialTokenTables(doc, officialTokenTableSpec{modelPattern: zaiModelPattern, defaultCurrency: "USD"})
	if len(out) == 0 {
		return nil, fmt.Errorf("no Z.AI official prices parsed")
	}
	return out, nil
}

func fetchStepFunOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	out := parseOfficialTokenTables(doc, officialTokenTableSpec{modelPattern: stepFunModelPattern, defaultCurrency: "CNY"})
	if len(out) == 0 {
		return nil, fmt.Errorf("no StepFun official prices parsed")
	}
	return out, nil
}

// ---------------- Gemini ----------------

var (
	geminiSectionPattern     = regexp.MustCompile(`(?m)^##\s+.*$`)
	geminiModelIDPattern     = regexp.MustCompile("(?m)\\*\\[`([a-z0-9.\\-]+)`\\]")
	geminiInputPricePattern  = regexp.MustCompile(`(?i)\*\s*Input price[^\n]*\n(?:[^\n]*\n){0,5}?[^\n]*\$([0-9]+(?:\.[0-9]+)?)`)
	geminiOutputPricePattern = regexp.MustCompile(`(?i)\*\s*Output price[^\n]*\n(?:[^\n]*\n){0,5}?[^\n]*\$([0-9]+(?:\.[0-9]+)?)`)
	geminiCachePricePattern  = regexp.MustCompile(`(?i)\*\s*Context caching price[^\n]*\n(?:[^\n]*\n){0,5}?[^\n]*\$([0-9]+(?:\.[0-9]+)?)`)
)

func fetchGeminiOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	out := parseGeminiOfficialPricing(doc)
	if len(out) == 0 {
		return nil, fmt.Errorf("no Gemini official prices parsed")
	}
	return out, nil
}

func parseGeminiOfficialPricing(doc string) map[string]map[string]float64 {
	out := map[string]map[string]float64{}
	indexes := geminiSectionPattern.FindAllStringIndex(doc, -1)
	for i, bounds := range indexes {
		end := len(doc)
		if i+1 < len(indexes) {
			end = indexes[i+1][0]
		}
		section := doc[bounds[0]:end]
		match := geminiModelIDPattern.FindStringSubmatch(section)
		if len(match) < 2 {
			continue
		}
		input := geminiMoneyFromPattern(section, geminiInputPricePattern)
		entry := tokenReference(input, geminiMoneyFromPattern(section, geminiOutputPricePattern))
		if entry == nil {
			continue
		}
		if cache := geminiMoneyFromPattern(section, geminiCachePricePattern); cache > 0 && input > 0 {
			entry["cache_ratio"] = cache / input
		}
		out[normalizeOfficialModelName(match[1])] = entry
	}
	return out
}

func geminiMoneyFromPattern(section string, pattern *regexp.Regexp) float64 {
	match := pattern.FindStringSubmatch(section)
	if len(match) < 2 {
		return 0
	}
	value, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0
	}
	return value
}

// ---------------- Kimi ----------------

var kimiPriceRowPattern = regexp.MustCompile(
	"children:\\s*[`'\"]kimi-([a-z0-9][a-z0-9.\\-]*)[`'\"]\\}\\)?\\s*,\\s*[`'\"]¥\\s*([0-9]+(?:\\.[0-9]+)?)\\s*/\\s*MTok[`'\"]\\s*,\\s*[`'\"]¥\\s*([0-9]+(?:\\.[0-9]+)?)\\s*/\\s*MTok[`'\"]",
)

func fetchKimiOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]float64{}
	for _, match := range kimiPriceRowPattern.FindAllStringSubmatch(doc, -1) {
		input, err1 := strconv.ParseFloat(match[2], 64)
		output, err2 := strconv.ParseFloat(match[3], 64)
		if err1 != nil || err2 != nil {
			continue
		}
		entry := tokenReference(toUSDAmount(input, "CNY"), toUSDAmount(output, "CNY"))
		if entry == nil {
			continue
		}
		out["kimi-"+match[1]] = entry
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no Kimi official prices parsed")
	}
	return out, nil
}

// ---------------- MiniMax ----------------

var (
	minimaxTableRowPattern = regexp.MustCompile(
		"\\|\\s*\\*\\*MiniMax-([A-Za-z0-9][A-Za-z0-9.\\-]*)\\*\\*(?:[^|]*)\\|\\s*([^|]+)\\|\\s*([^|]+)\\|",
	)
	minimaxMoneyPattern = regexp.MustCompile(`(?:\\\$|\$)\s*([0-9]+(?:\.[0-9]+)?)`)
)

func fetchMinimaxOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]float64{}
	for _, match := range minimaxTableRowPattern.FindAllStringSubmatch(doc, -1) {
		entry := tokenReference(lastMinimaxMoney(match[2]), lastMinimaxMoney(match[3]))
		if entry == nil {
			continue
		}
		name := "minimax-" + strings.ToLower(match[1])
		if _, exists := out[name]; exists {
			continue
		}
		out[name] = entry
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no MiniMax official prices parsed")
	}
	return out, nil
}

func lastMinimaxMoney(cell string) float64 {
	values := minimaxMoneyPattern.FindAllStringSubmatch(cell, -1)
	if len(values) == 0 {
		return 0
	}
	value, err := strconv.ParseFloat(values[len(values)-1][1], 64)
	if err != nil {
		return 0
	}
	return value
}

// ---------------- LiteLLM ----------------

type litellmCostEntry struct {
	InputCostPerToken   *float64 `json:"input_cost_per_token"`
	OutputCostPerToken  *float64 `json:"output_cost_per_token"`
	InputCostPerSecond  *float64 `json:"input_cost_per_second"`
	OutputCostPerSecond *float64 `json:"output_cost_per_second"`
	InputCostPerImage   *float64 `json:"input_cost_per_image"`
	OutputCostPerImage  *float64 `json:"output_cost_per_image"`
	LiteLLMProvider     string   `json:"litellm_provider"`
	Source              string   `json:"source"`
}

type litellmCandidate struct {
	entry map[string]float64
	score int
	price float64
}

func fetchLiteLLMOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	out, err := parseLiteLLMOfficialReference(doc)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func parseLiteLLMOfficialReference(doc string) (map[string]map[string]float64, error) {
	var costs map[string]litellmCostEntry
	if err := json.Unmarshal([]byte(doc), &costs); err != nil {
		return nil, fmt.Errorf("decode LiteLLM price map: %w", err)
	}
	keys := make([]string, 0, len(costs))
	for key := range costs {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	selected := map[string]litellmCandidate{}
	for _, key := range keys {
		cost := costs[key]
		entry, price := litellmReferenceEntry(cost)
		if entry == nil {
			continue
		}
		name := normalizeOfficialModelName(key)
		if name == "" {
			continue
		}
		score := litellmCandidateScore(name, key, cost)
		current, exists := selected[name]
		if !exists || score > current.score || (score == current.score && price < current.price) {
			selected[name] = litellmCandidate{entry: entry, score: score, price: price}
		}
	}
	out := map[string]map[string]float64{}
	for name, candidate := range selected {
		out[name] = candidate.entry
	}
	return out, nil
}

func litellmReferenceEntry(cost litellmCostEntry) (map[string]float64, float64) {
	if cost.InputCostPerToken != nil && *cost.InputCostPerToken > 0 {
		input := *cost.InputCostPerToken * 1e6
		output := 0.0
		if cost.OutputCostPerToken != nil {
			output = *cost.OutputCostPerToken * 1e6
		}
		return tokenReference(input, output), input
	}
	if cost.OutputCostPerSecond != nil && *cost.OutputCostPerSecond > 0 {
		return map[string]float64{"official_price_per_second": *cost.OutputCostPerSecond}, *cost.OutputCostPerSecond
	}
	if cost.InputCostPerSecond != nil && *cost.InputCostPerSecond > 0 {
		return map[string]float64{"official_price_per_second": *cost.InputCostPerSecond}, *cost.InputCostPerSecond
	}
	if cost.OutputCostPerImage != nil && *cost.OutputCostPerImage > 0 {
		return map[string]float64{"official_price_per_image": *cost.OutputCostPerImage}, *cost.OutputCostPerImage
	}
	if cost.InputCostPerImage != nil && *cost.InputCostPerImage > 0 {
		return map[string]float64{"official_price_per_image": *cost.InputCostPerImage}, *cost.InputCostPerImage
	}
	return nil, 0
}

func litellmCandidateScore(modelName, key string, cost litellmCostEntry) int {
	score := 0
	for _, provider := range litellmDirectProviders(modelName) {
		if strings.EqualFold(cost.LiteLLMProvider, provider) {
			score += 100
			break
		}
	}
	source := strings.ToLower(cost.Source)
	for _, domain := range litellmOfficialDomains(modelName) {
		if strings.Contains(source, domain) {
			score += 20
			break
		}
	}
	lowerKey := strings.ToLower(key)
	for _, reseller := range []string{"azure_ai/", "databricks/", "fireworks_ai/", "nebius/", "together_ai/", "perplexity/", "sail/", "inferenceapis/"} {
		if strings.HasPrefix(lowerKey, reseller) {
			score -= 40
			break
		}
	}
	return score
}

func litellmDirectProviders(modelName string) []string {
	switch {
	case strings.HasPrefix(modelName, "deepseek"):
		return []string{"deepseek"}
	case strings.HasPrefix(modelName, "kimi"):
		return []string{"moonshot", "kimi"}
	case strings.HasPrefix(modelName, "minimax"):
		return []string{"minimax"}
	case strings.HasPrefix(modelName, "glm"):
		return []string{"zai", "bigmodel", "zhipu"}
	case strings.HasPrefix(modelName, "qwen"), strings.HasPrefix(modelName, "wan"), strings.HasPrefix(modelName, "happyhorse"):
		return []string{"dashscope", "qwencloud", "qwen_ai_platform"}
	case strings.Contains(modelName, "claude"):
		return []string{"anthropic"}
	case strings.HasPrefix(modelName, "gemini"):
		return []string{"google", "gemini"}
	case strings.HasPrefix(modelName, "gpt"), strings.HasPrefix(modelName, "o"):
		return []string{"openai"}
	case strings.HasPrefix(modelName, "step"):
		return []string{"stepfun"}
	case strings.Contains(modelName, "llama"):
		return []string{"meta", "llama"}
	case strings.HasPrefix(modelName, "seed"):
		return []string{"volcengine", "byteplus"}
	default:
		return nil
	}
}

func litellmOfficialDomains(modelName string) []string {
	switch {
	case strings.HasPrefix(modelName, "deepseek"):
		return []string{"api-docs.deepseek.com", "deepseek.com"}
	case strings.HasPrefix(modelName, "kimi"):
		return []string{"platform.kimi.com", "platform.moonshot.cn"}
	case strings.HasPrefix(modelName, "minimax"):
		return []string{"platform.minimax.io", "platform.minimaxi.com"}
	case strings.HasPrefix(modelName, "glm"):
		return []string{"docs.z.ai", "bigmodel.cn"}
	case strings.HasPrefix(modelName, "qwen"), strings.HasPrefix(modelName, "wan"), strings.HasPrefix(modelName, "happyhorse"):
		return []string{"help.aliyun.com", "alibabacloud.com", "modelstudio.console.alibabacloud.com"}
	case strings.Contains(modelName, "claude"):
		return []string{"docs.anthropic.com", "platform.claude.com"}
	case strings.HasPrefix(modelName, "gemini"):
		return []string{"ai.google.dev", "cloud.google.com"}
	default:
		return nil
	}
}

// ---------------- Models.dev all ----------------

type modelsDevAllModel struct {
	Cost struct {
		Input      *float64 `json:"input"`
		Output     *float64 `json:"output"`
		CacheRead  *float64 `json:"cache_read"`
		CacheWrite *float64 `json:"cache_write"`
	} `json:"cost"`
}

type modelsDevModelListEntry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func fetchModelsDevAllOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	if strings.Contains(url, "models.json") {
		return nil, nil
	}
	var raw map[string]struct {
		Models map[string]modelsDevAllModel `json:"models"`
	}
	if err := json.Unmarshal([]byte(doc), &raw); err != nil {
		return nil, fmt.Errorf("decode models.dev all response: %w", err)
	}
	keys := make([]string, 0, len(raw))
	for provider := range raw {
		keys = append(keys, provider)
	}
	sort.Strings(keys)

	selected := map[string]litellmCandidate{}
	for _, provider := range keys {
		modelNames := make([]string, 0, len(raw[provider].Models))
		for name := range raw[provider].Models {
			modelNames = append(modelNames, name)
		}
		sort.Strings(modelNames)
		for _, name := range modelNames {
			cost := raw[provider].Models[name].Cost
			if cost.Input == nil || !isFinitePositive(*cost.Input) {
				continue
			}
			input := *cost.Input
			output := 0.0
			if cost.Output != nil {
				output = *cost.Output
			}
			entry := tokenReference(input, output)
			if entry == nil {
				continue
			}
			if cost.CacheRead != nil && *cost.CacheRead > 0 && input > 0 {
				entry["cache_ratio"] = *cost.CacheRead / input
			}
			if cost.CacheWrite != nil && *cost.CacheWrite > 0 && input > 0 {
				entry["create_cache_ratio"] = *cost.CacheWrite / input
			}
			canonical := normalizeOfficialModelName(name)
			if canonical == "" {
				continue
			}
			current, exists := selected[canonical]
			if !exists || input < current.price {
				selected[canonical] = litellmCandidate{entry: entry, price: input}
			}
		}
	}
	out := map[string]map[string]float64{}
	for name, candidate := range selected {
		out[name] = candidate.entry
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no models.dev all prices parsed")
	}
	return out, nil
}

func isFinitePositive(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

// applyModelsDevAliases reserves normalized display names from models.json so
// a price entry fetched from api.json can be found under either key.
func applyModelsDevAliases(ctx context.Context, out map[string]map[string]float64) error {
	doc, err := fetchOfficialPricingDocument(ctx, modelsDevModelsURL)
	if err != nil {
		return err
	}
	parseModelsDevModelAliases(doc, out)
	return nil
}

func parseModelsDevModelAliases(doc string, out map[string]map[string]float64) {
	var models map[string]modelsDevModelListEntry
	if err := json.Unmarshal([]byte(doc), &models); err != nil {
		return
	}
	for _, model := range models {
		for _, candidate := range []string{model.ID, model.Name} {
			alias := normalizeOfficialModelName(candidate)
			if alias == "" {
				continue
			}
			if entry, ok := out[normalizeOfficialModelName(model.ID)]; ok && len(entry) > 0 {
				if _, exists := out[alias]; !exists {
					out[alias] = entry
				}
			}
		}
	}
}
