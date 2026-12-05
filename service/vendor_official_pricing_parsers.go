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
	"time"

	xhtml "golang.org/x/net/html"

	"github.com/uter-ai/uter/model"
)

// ---------------- shared parsing helpers ----------------

var (
	officialSymbolMoneyPattern        = regexp.MustCompile(`(?i)(?:US\$|HK\$|C\$|A\$|S\$|€|£|₹|₩|₽|¥|￥|\\\$|\$)\s*([0-9]+(?:\.[0-9]+)?)`)
	officialCurrencyCodePrefix        = regexp.MustCompile(`(?i)\b(USD|CNY|RMB|JPY|EUR|GBP|KRW|INR|AUD|CAD|SGD|HKD|CHF|BRL|MXN|NZD|TWD|THB|IDR|MYR|PHP|RUB)\b\s*([0-9]+(?:\.[0-9]+)?)`)
	officialCurrencyCodeSuffix        = regexp.MustCompile(`(?i)([0-9]+(?:\.[0-9]+)?)\s*\b(USD|CNY|RMB|JPY|EUR|GBP|KRW|INR|AUD|CAD|SGD|HKD|CHF|BRL|MXN|NZD|TWD|THB|IDR|MYR|PHP|RUB)\b`)
	officialUnitMoneyPattern          = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*(?:元|美元)`)
	// Explicit localized currency words outrank a contradictory page default or
	// trailing ISO code. A cell such as `2.4日元/CNY` is JPY, not CNY.
	officialLocalizedUnitMoneyPattern = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*(日元|人民币|美元|元)`)
	officialPlainMoneyPattern         = regexp.MustCompile(`\b([0-9]+(?:\.[0-9]+)?)\b`)
	officialSeparatorPattern          = regexp.MustCompile(`^:?-{3,}:?$`)
	offiicalMarkupPattern             = regexp.MustCompile("[`*\\[\\]()]")
	officialGenericModelPattern       = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._\- ]{2,}`)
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
	// A localized currency word belongs to the amount itself and is more
	// authoritative than a conflicting page currency or stray ISO suffix.
	if matches := officialLocalizedUnitMoneyPattern.FindAllStringSubmatch(trimmed, -1); len(matches) > 0 {
		last := matches[len(matches)-1]
		value, err := strconv.ParseFloat(last[1], 64)
		if err != nil {
			return 0, "", false
		}
		currency := "CNY"
		if strings.Contains(last[2], "日元") {
			currency = "JPY"
		} else if strings.Contains(last[2], "美元") {
			currency = "USD"
		}
		return value, currency, true
	}
	if matches := officialCurrencyCodePrefix.FindAllStringSubmatch(trimmed, -1); len(matches) > 0 {
		last := matches[len(matches)-1]
		value, err := strconv.ParseFloat(last[2], 64)
		if err != nil {
			return 0, "", false
		}
		return value, normalizeOfficialCurrencyCode(last[1]), true
	}
	if matches := officialCurrencyCodeSuffix.FindAllStringSubmatch(trimmed, -1); len(matches) > 0 {
		last := matches[len(matches)-1]
		value, err := strconv.ParseFloat(last[1], 64)
		if err != nil {
			return 0, "", false
		}
		return value, normalizeOfficialCurrencyCode(last[2]), true
	}
	if matches := officialSymbolMoneyPattern.FindAllStringSubmatch(trimmed, -1); len(matches) > 0 {
		last := matches[len(matches)-1][0]
		value, err := strconv.ParseFloat(matches[len(matches)-1][1], 64)
		if err != nil {
			return 0, "", false
		}
		currency := ""
		switch {
		case strings.Contains(last, "US$"):
			currency = "USD"
		case strings.Contains(last, "HK$"):
			currency = "HKD"
		case strings.Contains(last, "C$"):
			currency = "CAD"
		case strings.Contains(last, "A$"):
			currency = "AUD"
		case strings.Contains(last, "S$"):
			currency = "SGD"
		case strings.Contains(last, "€"):
			currency = "EUR"
		case strings.Contains(last, "£"):
			currency = "GBP"
		case strings.Contains(last, "₹"):
			currency = "INR"
		case strings.Contains(last, "₩"):
			currency = "KRW"
		case strings.Contains(last, "₽"):
			currency = "RUB"
		case strings.Contains(last, "¥") || strings.Contains(last, "￥"):
			switch {
			case strings.Contains(trimmed, "日元") || strings.EqualFold(defaultCurrency, "JPY"):
				currency = "JPY"
			case strings.Contains(trimmed, "人民币") || strings.EqualFold(defaultCurrency, "CNY") || strings.EqualFold(defaultCurrency, "RMB"):
				currency = "CNY"
			default:
				return 0, "", false // ¥ is ambiguous without an explicit source currency.
			}
		default:
			currency = strings.ToUpper(strings.TrimSpace(defaultCurrency))
			switch currency {
			case "USD", "CAD", "AUD", "SGD", "HKD", "NZD":
				// The page currency disambiguates a bare dollar sign.
			default:
				currency = "USD"
			}
		}
		return value, currency, true
	}
	if matches := officialUnitMoneyPattern.FindAllStringSubmatch(trimmed, -1); len(matches) > 0 {
		value, err := strconv.ParseFloat(matches[len(matches)-1][1], 64)
		if err != nil {
			return 0, "", false
		}
		currency := strings.ToUpper(strings.TrimSpace(defaultCurrency))
		switch {
		case strings.Contains(trimmed, "美元"):
			currency = "USD"
		case strings.Contains(trimmed, "日元"):
			currency = "JPY"
		case strings.Contains(trimmed, "人民币"), strings.Contains(trimmed, "元"):
			currency = "CNY"
		case currency == "":
			currency = "CNY"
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

func normalizeOfficialCurrencyCode(currency string) string {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "RMB" {
		return "CNY"
	}
	return currency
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
	modelIdx, inputIdx, outputIdx, cacheIdx, createIdx, create1hIdx := -1, -1, -1, -1, -1, -1
	for _, row := range splitOfficialTableRows(doc) {
		joined := strings.ToLower(strings.Join(row, " "))
		if strings.Contains(joined, "model") || strings.Contains(joined, "模型") {
			modelIdx, inputIdx, outputIdx, cacheIdx, createIdx, create1hIdx = -1, -1, -1, -1, -1, -1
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
				// Anthropic publishes two cache-write columns (5m and 1h). They
				// both contain "cache write", so a single createIdx would let the
				// later 1h column overwrite the 5m one and silently publish the
				// 1h multiplier as create_cache_ratio (2x instead of 1.25x).
				// Classify the TTL explicitly and keep each column separate.
				if strings.Contains(lower, "1h cache write") ||
					strings.Contains(lower, "1 hour cache write") ||
					strings.Contains(lower, "cache write 1h") ||
					strings.Contains(lower, "1小时缓存写入") {
					create1hIdx = i
					continue
				}
				if strings.Contains(lower, "5m cache write") ||
					strings.Contains(lower, "5 minute cache write") ||
					strings.Contains(lower, "cache write 5m") ||
					strings.Contains(lower, "5分钟缓存写入") ||
					strings.Contains(cell, "缓存写入") {
					createIdx = i
					continue
				}
				if strings.Contains(lower, "cache write") || strings.Contains(cell, "写入缓存") {
					// Untyped cache-write column: treat as the standard 5m write.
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
				setOfficialTokenRatio(entry, "completion_ratio", officialOutputPer1MField, inputUSD, toUSDAmount(output, currency))
			}
		}
		if cacheIdx >= 0 && cacheIdx < len(row) {
			if cache, currency, ok := parseOfficialMoney(row[cacheIdx], spec.defaultCurrency); ok && cache > 0 {
				setOfficialTokenRatio(entry, "cache_ratio", officialCacheReadPer1MField, inputUSD, toUSDAmount(cache, currency))
			}
		}
		if createIdx >= 0 && createIdx < len(row) {
			if create, currency, ok := parseOfficialMoney(row[createIdx], spec.defaultCurrency); ok && create > 0 {
				setOfficialTokenRatio(entry, "create_cache_ratio", officialCacheWritePer1MField, inputUSD, toUSDAmount(create, currency))
			}
		}
		if create1hIdx >= 0 && create1hIdx < len(row) {
			if create, currency, ok := parseOfficialMoney(row[create1hIdx], spec.defaultCurrency); ok && create > 0 {
				setOfficialTokenRatio(entry, "create_cache_1h_ratio", officialCacheWrite1hPer1MField, inputUSD, toUSDAmount(create, currency))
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

// bailianPriceCurrency returns the currency to use for one official-page price.
// The page parser already reads the currency label (元/美元/CNY/USD/$) from the
// same cell as the number, so that explicit value is authoritative. Falling
// back to a region guess is only valid when the cell carried no currency at all.
// Using the region guess unconditionally was the root cause of a 34x official
// price inflation: Alibaba's Singapore/Europe/US tables still print CNY amounts,
// but bailianCurrencyForRegion classified those regions as USD, so 11.743 CNY
// was converted as if it were 11.743 USD (qwen-max model_ratio 5.8715 instead
// of 0.18) and the plaza rendered a fake -97% discount badge.
func bailianPriceCurrency(price BailianPrice, regionCurrency string) string {
	if currency := strings.TrimSpace(price.Currency); currency != "" {
		return currency
	}
	return regionCurrency
}

// bailianRegionOrder sorts regions so the deterministic primary listing wins
// when the same model is published in several regional tables. Go map iteration
// order is random; without an explicit order the last region visited silently
// overwrote the entry (e.g. ap-southeast-1's 11.743 CNY overwriting
// cn-beijing's 2.4 CNY for qwen-max). The Beijing table is the canonical
// Chinese-site price and must win; other regions only fill models absent there.
func bailianRegionOrder(region BailianRegion) int {
	switch region {
	case BailianRegionBeijing:
		return 0
	case BailianRegionHongKong:
		return 1
	default:
		return 2
	}
}

func fetchAlibabaOfficialReference(ctx context.Context, url string) (map[string]map[string]float64, error) {
	doc, err := fetchOfficialPricingDocument(ctx, url)
	if err != nil {
		return nil, err
	}
	page, err := parseBailianPricingMarkdown(doc)
	if err != nil {
		return nil, err
	}
	regionCurrency := func(region BailianRegion) (string, bool) {
		currency, known := bailianCurrencyForRegion(region)
		return currency, known && currency != ""
	}
	regions := make([]BailianRegion, 0, len(page))
	for region := range page {
		if currency, ok := regionCurrency(region); ok && currency != "" {
			regions = append(regions, region)
		}
	}
	sort.Slice(regions, func(i, j int) bool {
		oi, oj := bailianRegionOrder(regions[i]), bailianRegionOrder(regions[j])
		if oi != oj {
			return oi < oj
		}
		return string(regions[i]) < string(regions[j])
	})
	out := map[string]map[string]float64{}
	for _, region := range regions {
		regionCur, _ := regionCurrency(region)
		for model, ranges := range page[region] {
			// A model already resolved from a higher-priority region stays; the
			// remaining regions only fill gaps.
			normalizedModel := normalizeOfficialModelName(model)
			if existing, ok := out[normalizedModel]; ok && len(existing) > 0 {
				continue
			}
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
					currency := bailianPriceCurrency(price, regionCur)
					inputUSD = officialUnitUSD(value, price.PriceUnit, currency)
					if inputUSD > 0 {
						entry["model_ratio"] = inputUSD / 2
						entry[officialInputPer1MField] = inputUSD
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
					currency := bailianPriceCurrency(price, regionCur)
					unit, _ := normalizeBailianPriceUnit(price.PriceUnit)
					switch {
					case unit == "per_second":
						if _, exists := entry["official_price_per_second"]; !exists {
							entry["official_price_per_second"] = officialUnitUSD(value, price.PriceUnit, currency)
						}
					case unit == "per_image":
						// Image models publish two per-image rates: the input
						// (image prompt) price and the output (generated image)
						// price. Both normalise to `per_image`, and the input row
						// comes first in the help-center table. A first-match-
						// wins rule therefore let the ¥0.02 prompt price occupy
						// official_price_per_image forever and discarded the
						// real ¥0.18/¥0.25 generation price (qwen-image-3.0/pro),
						// making every official comparison ~11x too low.
						// Generation-type prices are authoritative and may
						// overwrite an input-price placeholder; input prices
						// only fill the field when no generation price exists.
						usd := officialUnitUSD(value, price.PriceUnit, currency)
						if usd <= 0 {
							break
						}
						isGeneration := strings.Contains(typeName, "output") ||
							strings.Contains(typeName, "generation") ||
							strings.Contains(typeName, "image_standard")
						if isGeneration {
							entry["official_price_per_image"] = usd
						} else if _, exists := entry["official_price_per_image"]; !exists {
							entry["official_price_per_image"] = usd
						}
					case strings.Contains(typeName, "output") && strings.Contains(typeName, "token"):
						if inputUSD > 0 {
							if _, exists := entry["completion_ratio"]; !exists {
								outputUSD := officialUnitUSD(value, price.PriceUnit, currency)
								setOfficialTokenRatio(entry, "completion_ratio", officialOutputPer1MField, inputUSD, outputUSD)
							}
						}
					case strings.Contains(typeName, "cache") && strings.Contains(typeName, "creation"):
						if inputUSD > 0 {
							if _, exists := entry["create_cache_ratio"]; !exists {
								creationUSD := officialUnitUSD(value, price.PriceUnit, currency)
								setOfficialTokenRatio(entry, "create_cache_ratio", officialCacheWritePer1MField, inputUSD, creationUSD)
							}
						}
					case strings.Contains(typeName, "cache") && strings.Contains(typeName, "token"):
						if inputUSD > 0 {
							if _, exists := entry["cache_ratio"]; !exists {
								cacheUSD := officialUnitUSD(value, price.PriceUnit, currency)
								setOfficialTokenRatio(entry, "cache_ratio", officialCacheReadPer1MField, inputUSD, cacheUSD)
							}
						}
					}
				}
			}
			if len(entry) > 0 {
				out[normalizedModel] = entry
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
	deepSeekCacheHitRowPattern = regexp.MustCompile(`(?i)1M INPUT TOKENS.*CACHE HIT`)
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
	cacheHits := map[int]float64{}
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
		// The cache-hit row is the authoritative cache read price. Parsing it
		// from the same table/row family keeps cache_ratio in the same source
		// and currency as input/output; without it a dimension fill would
		// otherwise splice a cache ratio from a lower-priority aggregate
		// (mixed-source price). Peak hit / peak miss is the ratio used by the
		// plaza, matching the peak input/output already parsed above.
		if deepSeekCacheHitRowPattern.MatchString(row[1]) {
			for col := range columns {
				if col >= len(row) {
					continue
				}
				if value, currency, ok := parseOfficialMoney(row[col], "USD"); ok {
					cacheHits[col] = toUSDAmount(value, currency)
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
		if inputs[col] > 0 && cacheHits[col] > 0 {
			setOfficialTokenRatio(entry, "cache_ratio", officialCacheReadPer1MField, inputs[col], cacheHits[col])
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
	// bigmodel.cn's mainland page quotes CNY (¥ per million) and is the only
	// GLM table that publishes the cache-hit column. The z.ai international
	// page quotes USD. Detect the currency from the document so both sources
	// normalize through the same exchange rate instead of misreading ¥8 as
	// $8 — the latter would fabricate a deep, nonexistent discount.
	currency := "USD"
	if strings.Contains(doc, "元/百万") || strings.Contains(doc, "元／百万") || strings.Contains(doc, "元 / 百万") {
		currency = "CNY"
	}
	out := parseOfficialTokenTables(doc, officialTokenTableSpec{modelPattern: zaiModelPattern, defaultCurrency: currency})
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
			setOfficialTokenRatio(entry, "cache_ratio", officialCacheReadPer1MField, input, cache)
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
		// LiteLLM ordering, record position and provider names are not proof of
		// manufacturer identity. Only a record that can be tied to the model's
		// own vendor (confirmed provider, or an official-domain source) enters
		// the official candidate pool; everything else is rejected outright.
		if !litellmOfficialSourceEligible(name, key, cost) {
			continue
		}
		current, exists := selected[name]
		if !exists {
			selected[name] = litellmCandidate{entry: entry, score: 100, price: price}
			continue
		}
		// Two confirmed official records for one model: keep the deterministic
		// first entry. Price must never decide which "official" price wins.
		_ = current
	}
	out := map[string]map[string]float64{}
	for name, candidate := range selected {
		out[name] = candidate.entry
	}
	if len(out) == 0 {
		return nil, ErrOfficialProviderNotFound
	}
	return out, nil
}

// litellmNonOfficialKeyPrefixes are upstream hosting/reselling namespaces that
// must never be treated as the model manufacturer's own API price, even when
// the record carries a vendor-looking model name.
var litellmNonOfficialKeyPrefixes = []string{
	"azure_ai/", "azure/", "databricks/", "fireworks_ai/", "nebius/",
	"together_ai/", "perplexity/", "sail/", "inferenceapis/",
	"vertex_ai/", "vertex/", "amazon_bedrock/", "bedrock/", "openrouter/",
}

// litellmOfficialSourceEligible applies source eligibility before priority.
// A LiteLLM record qualifies only when either its provider is confirmed in the
// official registry for this model family, or its source URL resolves to an
// official documentation host of that family AND its provider is a known
// direct-provider alias for the model.
func litellmOfficialSourceEligible(modelName, key string, cost litellmCostEntry) bool {
	lowerKey := strings.ToLower(strings.TrimSpace(key))
	for _, prefix := range litellmNonOfficialKeyPrefixes {
		if strings.HasPrefix(lowerKey, prefix) {
			return false
		}
	}
	provider := normalizeProviderID(cost.LiteLLMProvider)
	identity := ClassifyModelsDevProvider(provider, cost.Source)
	if identity == ProviderThirdPartyAggregator ||
		identity == ProviderThirdPartyHosted ||
		identity == ProviderThirdPartyReseller ||
		identity == ProviderCloudHosted {
		return false
	}
	if OfficialPriceEligible(provider, cost.Source, modelName) {
		return true
	}
	if strings.TrimSpace(cost.Source) == "" ||
		!docHostMatches(cost.Source, litellmOfficialDomains(modelName)) {
		return false
	}
	for _, direct := range litellmDirectProviders(modelName) {
		if normalizeProviderID(direct) == provider {
			return true
		}
	}
	return false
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
	return parseModelsDevAllOfficialReference(doc)
}

// parseModelsDevAllOfficialReference resolves one official reference per model
// from models.dev's provider-indexed catalogue.
//
// Root cause fixed here: models.dev publishes the same model under every
// reseller that lists it ($1 at anthropic vs $0.35 at teapot-router for
// claude-haiku-4-5). The old code allowed a reseller with score 0 to win the
// lowest-price comparison whenever no first-party record existed, so a
// discount quote silently became "official price". Source priority must never
// bypass source eligibility: only records whose provider is confirmed to be
// the model's own manufacturer may enter the official candidate pool. If none
// qualify, the caller gets ErrOfficialProviderNotFound and keeps the last
// valid price — it never falls back to a third-party quote.
func parseModelsDevAllOfficialReference(doc string) (map[string]map[string]float64, error) {
	out, _, err := parseModelsDevAllOfficialReferenceDetailed(doc)
	return out, err
}

// parseModelsDevAllOfficialReferenceDetailed also returns the per-model
// resolution status so tests and diagnostics can distinguish "no official
// provider" from "unknown provider" and "dimension mismatch".
func parseModelsDevAllOfficialReferenceDetailed(doc string) (
	map[string]map[string]float64,
	map[string]string,
	error,
) {
	var raw map[string]struct {
		Doc    string                       `json:"doc"`
		Models map[string]modelsDevAllModel `json:"models"`
	}
	if err := json.Unmarshal([]byte(doc), &raw); err != nil {
		return nil, nil, fmt.Errorf("decode models.dev all response: %w", err)
	}
	keys := make([]string, 0, len(raw))
	for provider := range raw {
		keys = append(keys, provider)
	}
	// Provider iteration is deterministic. When two confirmed first-party
	// records disagree, the first one wins and the disagreement is recorded —
	// price is never used as a tie-breaker.
	sort.Strings(keys)

	selected := map[string]litellmCandidate{}
	status := map[string]string{}
	for _, provider := range keys {
		providerDoc := raw[provider].Doc
		identity := ClassifyModelsDevProvider(provider, providerDoc)
		modelNames := make([]string, 0, len(raw[provider].Models))
		for name := range raw[provider].Models {
			modelNames = append(modelNames, name)
		}
		sort.Strings(modelNames)
		for _, name := range modelNames {
			canonical := normalizeOfficialModelName(name)
			if canonical == "" {
				continue
			}
			// Eligibility is checked BEFORE any price comparison. Identity,
			// provider-to-model-family match, price and freshness are separate
			// concerns and must not be folded into one score.
			if !OfficialPriceEligible(provider, providerDoc, name) {
				if _, recorded := status[canonical]; !recorded {
					if identity == ProviderUnknown {
						status[canonical] = OfficialSourceUnknownProvider
					} else {
						status[canonical] = OfficialSourceRejected
					}
				}
				continue
			}
			cost := raw[provider].Models[name].Cost
			if cost.Input == nil || !isFinitePositive(*cost.Input) {
				if _, recorded := status[canonical]; !recorded {
					status[canonical] = OfficialSourceDimensionMismatch
				}
				continue
			}
			input := *cost.Input
			output := 0.0
			if cost.Output != nil {
				output = *cost.Output
			}
			entry := tokenReference(input, output)
			if entry == nil {
				if _, recorded := status[canonical]; !recorded {
					status[canonical] = OfficialSourceDimensionMismatch
				}
				continue
			}
			if cost.CacheRead != nil && *cost.CacheRead > 0 && input > 0 {
				setOfficialTokenRatio(entry, "cache_ratio", officialCacheReadPer1MField, input, *cost.CacheRead)
			}
			if cost.CacheWrite != nil && *cost.CacheWrite > 0 && input > 0 {
				setOfficialTokenRatio(entry, "create_cache_ratio", officialCacheWritePer1MField, input, *cost.CacheWrite)
			}
			if _, exists := selected[canonical]; exists {
				// Multiple confirmed first-party records: keep the deterministic
				// first one. Never switch to the cheaper quote.
				continue
			}
			selected[canonical] = litellmCandidate{entry: entry, score: 100, price: input}
			status[canonical] = OfficialSourceVerified
		}
	}
	out := map[string]map[string]float64{}
	for name, candidate := range selected {
		out[name] = candidate.entry
	}
	if len(out) == 0 {
		return nil, status, ErrOfficialProviderNotFound
	}
	return out, status, nil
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

// ---------------------------------------------------------------------------
// Per-model detail pages.
//
// A vendor's aggregate pricing table deliberately keeps the page compact and
// frequently omits dimensions (cache writes, cache reads, audio). The same
// vendor publishes a dedicated page per model that carries the full price
// matrix. Discovery follows the structure actually used by the vendor docs:
// the models overview lists every model as a Markdown link to
// `<base>/<slug>/overview`, and each model page exposes a `### Pricing` table
// plus a canonical `Model ID`.
//
// Detail pages stay inside the SAME vendor source as the aggregate table — they
// are a richer representation of one first-hand source, not a second source.
// They are therefore merged inside the vendor layer and never used to splice a
// dimension onto a price resolved from Models.dev / LiteLLM / a channel.
// ---------------------------------------------------------------------------

// vendorDetailProfile describes how one vendor publishes per-model detail
// pages. Keeping this as data lets new vendors be added without touching the
// discovery/collect machinery.
type vendorDetailProfile struct {
	id                string
	indexURL          string
	detailBase        string
	linkPattern       *regexp.Regexp
	detailURL         func(base, slug string) string
	detailURLFallback func(base, slug string) string
	parse             func(doc string) map[string]float64
	modelID           func(doc string) string
	// modelAliases returns every authoritative model id the detail page
	// publishes for this model. Vendors such as Anthropic list a short id
	// (claude-sonnet-5) and a dated snapshot (claude-haiku-4-5-20251001)
	// side by side in a "Model IDs" table; the channel catalogue uses either
	// form, so both must resolve to the same official price. When nil, only
	// the slug and the single modelID are registered.
	modelAliases func(doc string) []string
}

// The three link shapes actually published by the vendors we support:
//   - Anthropic: [Name](https://platform.claude.com/docs/en/models/<slug>/overview)
//   - OpenAI:    href="/api/docs/models/<slug>"
//   - Google:    href="/docs/models/<slug>"
var (
	anthropicDetailLinkPattern = regexp.MustCompile(`/docs/[^)\s"']*?/models/([a-z0-9][a-z0-9.\-]*)/overview`)
	openAIDetailLinkPattern    = regexp.MustCompile(`/api/docs/models/([a-z0-9][a-z0-9.\-]*)`)
	geminiDetailLinkPattern    = regexp.MustCompile(`/docs/models/([a-z0-9][a-z0-9.\-]*)`)
)

const (
	vendorDetailAnthropic = "anthropic"
	vendorDetailOpenAI    = "openai"
	vendorDetailGemini    = "gemini"
)

var vendorDetailProfiles = map[string]vendorDetailProfile{
	vendorDetailAnthropic: {
		id:          vendorDetailAnthropic,
		indexURL:    "https://platform.claude.com/docs/en/models/overview.md",
		detailBase:  "https://platform.claude.com/docs/en/models/",
		linkPattern: anthropicDetailLinkPattern,
		detailURL: func(base, slug string) string {
			return strings.TrimSuffix(base, "/") + "/" + slug + ".md"
		},
		detailURLFallback: func(base, slug string) string {
			return strings.TrimSuffix(base, "/") + "/" + slug + "/overview.md"
		},
		parse:        parseAnthropicModelDetailPricing,
		modelID:      parseAnthropicModelID,
		modelAliases: anthropicModelIDAliases,
	},
	vendorDetailOpenAI: {
		id:          vendorDetailOpenAI,
		indexURL:    "https://developers.openai.com/api/docs/models",
		detailBase:  "https://developers.openai.com/api/docs/models/",
		linkPattern: openAIDetailLinkPattern,
		detailURL: func(base, slug string) string {
			return strings.TrimSuffix(base, "/") + "/" + slug + ".md"
		},
		detailURLFallback: func(base, slug string) string {
			return strings.TrimSuffix(base, "/") + "/" + slug + "/overview.md"
		},
		parse:   parseOpenAIModelDetailPricing,
		modelID: parseOpenAIModelID,
	},
	vendorDetailGemini: {
		id:          vendorDetailGemini,
		indexURL:    "https://ai.google.dev/gemini-api/docs/models",
		detailBase:  "https://ai.google.dev/gemini-api/docs/models/",
		linkPattern: geminiDetailLinkPattern,
		detailURL: func(base, slug string) string {
			return strings.TrimSuffix(base, "/") + "/" + slug + ".md"
		},
		detailURLFallback: func(base, slug string) string {
			return strings.TrimSuffix(base, "/") + "/" + slug + "/overview.md"
		},
		parse:   parseGeminiModelDetailPricing,
		modelID: parseGeminiModelID,
	},
}

// discoverVendorModelDetailPages extracts unique model slugs from a vendor's
// models index. `vendorID` selects the vendor's link shape; when it is unknown
// the generic Anthropic-style Markdown link is used as a conservative default.
func discoverVendorModelDetailPages(doc, vendorID string) map[string]bool {
	profile, ok := vendorDetailProfiles[vendorID]
	if !ok {
		profile = vendorDetailProfiles[vendorDetailAnthropic]
	}
	out := map[string]bool{}
	for _, match := range profile.linkPattern.FindAllStringSubmatch(doc, -1) {
		slug := strings.ToLower(strings.TrimSpace(match[1]))
		if slug == "" || slug == "overview" {
			continue
		}
		out[slug] = true
	}
	return out
}

// anthropicDetailPricingPattern splits the `### Pricing` section into its
// key/value rows. Only that section is considered, so the "How it compares"
// summary table and batch/availability notes cannot leak into the price.
func anthropicDetailPricingSection(doc string) string {
	lines := strings.Split(doc, "\n")
	capture := false
	var section []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "### ") {
			if capture {
				break
			}
			capture = strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(trimmed, "### ")), "pricing")
			continue
		}
		if capture && strings.HasPrefix(trimmed, "## ") {
			break
		}
		if capture {
			section = append(section, line)
		}
	}
	return strings.Join(section, "\n")
}

var anthropicDetailModelIDPattern = regexp.MustCompile("(?i)Model ID:\\s*`([^`]+)`")

// parseAnthropicModelDetailPricing converts a per-model detail page into the
// unified ratio shape. It reads the canonical Model ID and the full Pricing
// table, so every published dimension (input, output, cache read, 5m/1h cache
// write) is captured from the one authoritative page.
func parseAnthropicModelID(doc string) string {
	if m := anthropicDetailModelIDPattern.FindStringSubmatch(doc); len(m) > 1 {
		return normalizeOfficialModelName(m[1])
	}
	return ""
}

// anthropicModelIDAliases 从详情页的 `### Model IDs` 表格提取 Anthropic 自己
// 发布的权威模型 ID。表格同时给出不带日期的短名（claude-sonnet-5）和带日期的
// 快照（claude-haiku-4-5-20251001）；渠道定价页两种名字都在用，必须都登记到
// 同一份官网详情价上，否则短名在官网源为空、回退到 models.dev 的陈旧错误价。
//
// 只认 "Claude API" / "Claude API alias" 行：Bedrock、Vertex、Foundry 等平台
// 的 ID 是第三方转售标识，价格口径不同，不得当作 Anthropic 官网权威名。
func anthropicModelIDAliases(doc string) []string {
	section := pricingSectionByHeading(doc, "###", "Model IDs")
	out := make([]string, 0, 2)
	seen := map[string]bool{}
	for _, row := range splitOfficialTableRows(section) {
		if len(row) < 2 {
			continue
		}
		platform := strings.ToLower(strings.TrimSpace(offiicalMarkupPattern.ReplaceAllString(row[0], "")))
		if platform != "claude api" && platform != "claude api alias" {
			continue
		}
		id := normalizeOfficialModelName(row[1])
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// anthropicDetailBasePriceCell keeps only the first tier of a cell that
// publishes several prompt-length tiers. Anthropic writes cells such as
// "$0.10 / MTok for prompts up to 100,000 tokens; $0.50 / MTok for prompts
// over 100,000 tokens"; parseOfficialMoney intentionally takes the last
// amount in a cell, which would publish the long-context tier as the list
// price (claude-haiku-5-5 showed $0.50/$2.50 instead of $0.10/$0.50).
// The plaza's ratio contract is the base tier advertised as "From $X", so
// only that tier belongs in one reference entry. Scoped to Anthropic detail
// pages so other vendors' struck-through/tier conventions stay unchanged.
func anthropicDetailBasePriceCell(cell string) string {
	if i := strings.Index(cell, ";"); i > 0 {
		return cell[:i]
	}
	return cell
}

func parseAnthropicModelDetailPricing(doc string) map[string]float64 {
	modelID := parseAnthropicModelID(doc)
	if modelID == "" {
		return nil
	}

	inputUSD, outputUSD := 0.0, 0.0
	cacheUSD, write5mUSD, write1hUSD := 0.0, 0.0, 0.0
	for _, row := range splitOfficialTableRows(anthropicDetailPricingSection(doc)) {
		if len(row) < 2 {
			continue
		}
		feature := strings.ToLower(strings.TrimSpace(offiicalMarkupPattern.ReplaceAllString(row[0], "")))
		value, currency, ok := parseOfficialMoney(anthropicDetailBasePriceCell(row[1]), "USD")
		if !ok || value <= 0 {
			continue
		}
		usd := toUSDAmount(value, currency)
		switch {
		case feature == "input":
			inputUSD = usd
		case feature == "output":
			outputUSD = usd
		case strings.Contains(feature, "cache read"):
			cacheUSD = usd
		case strings.Contains(feature, "1h cache write") || strings.Contains(feature, "cache write 1h"):
			write1hUSD = usd
		case strings.Contains(feature, "cache write"):
			write5mUSD = usd
		}
	}
	entry := tokenReference(inputUSD, outputUSD)
	if entry == nil {
		return nil
	}
	if cacheUSD > 0 {
		setOfficialTokenRatio(entry, "cache_ratio", officialCacheReadPer1MField, inputUSD, cacheUSD)
	}
	if write5mUSD > 0 {
		setOfficialTokenRatio(entry, "create_cache_ratio", officialCacheWritePer1MField, inputUSD, write5mUSD)
	}
	if write1hUSD > 0 {
		setOfficialTokenRatio(entry, "create_cache_1h_ratio", officialCacheWrite1hPer1MField, inputUSD, write1hUSD)
	}
	return entry
}

// collectVendorModelDetailReferences discovers every model detail page from a
// vendor's overview and fetches each one, returning model-id -> full price
// together with the per-model document provenance (the detail page the price
// was actually read from).
// `modelsBase` must be a trusted, vendor-owned URL; callers derive it from the
// configured official source so an operator-controlled docs URL cannot be used
// to reach arbitrary hosts.
func collectVendorModelDetailReferences(
	ctx context.Context,
	vendorID string,
) (map[string]map[string]float64, map[string]*model.OfficialReferenceProvenance, error) {
	profile, ok := vendorDetailProfiles[vendorID]
	if !ok {
		return nil, nil, fmt.Errorf("no model-detail profile for vendor %q", vendorID)
	}
	return collectVendorModelDetailsWithProfile(ctx, profile)
}

// collectVendorModelDetailsWithProfile is the profile-driven core, kept
// separate so tests can point a real vendor profile at a local fixture server.
func collectVendorModelDetailsWithProfile(
	ctx context.Context,
	profile vendorDetailProfile,
) (map[string]map[string]float64, map[string]*model.OfficialReferenceProvenance, error) {
	doc, err := fetchOfficialPricingDocument(ctx, profile.indexURL)
	if err != nil {
		return nil, nil, err
	}
	slugs := discoverVendorModelDetailPages(doc, profile.id)
	if len(slugs) == 0 {
		return nil, nil, fmt.Errorf("no model detail links on %s", profile.indexURL)
	}
	out := map[string]map[string]float64{}
	refs := map[string]*model.OfficialReferenceProvenance{}
	for slug := range slugs {
		select {
		case <-ctx.Done():
			return out, refs, ctx.Err()
		default:
		}
		detailURLs := []string{profile.detailURL(profile.detailBase, slug)}
		if profile.detailURLFallback != nil {
			detailURLs = append(detailURLs, profile.detailURLFallback(profile.detailBase, slug))
		}
		var detail string
		var page OfficialFetchEvidence
		var pageOK bool
		var fetchErr error
		for _, candidate := range detailURLs {
			mark := officialFetchEvidenceMark()
			detail, fetchErr = fetchOfficialPricingDocument(ctx, candidate)
			if fetchErr == nil {
				// 详情页就是这个模型真正的一手出处：URL 与文档哈希必须指向这一页，
				// 而不是汇总价表，否则管理端点开的链接与官方价证据不同源。
				page, pageOK = latestOfficialFetchEvidenceSince(mark, candidate)
				break
			}
		}
		if fetchErr != nil {
			continue
		}
		entry := profile.parse(detail)
		if entry == nil {
			continue
		}
		// The detail page's own Model ID is authoritative; slug and billed model
		// id often differ (fable-5-2 vs claude-fable-5-2). Keep both keys so the
		// pricing catalogue matches whichever form it carries.
		normalizedSlug := normalizeOfficialModelName(slug)
		out[normalizedSlug] = entry
		refs[normalizedSlug] = officialReferenceProvenance(
			model.OfficialReferenceVendorPage, profile.id, normalizedSlug, entry, page, pageOK)
		if profile.modelID != nil {
			if canonical := profile.modelID(detail); canonical != "" && canonical != normalizedSlug {
				out[canonical] = entry
				refs[canonical] = refs[normalizedSlug]
			}
		}
		// Register every authoritative id the page publishes (short name and
		// dated snapshot) against this SAME detail-page price. They are one
		// first-hand source, not spliced dimensions. A channel serving the
		// short name must not fall back to an unrelated public catalogue.
		if profile.modelAliases != nil {
			for _, alias := range profile.modelAliases(detail) {
				if alias == "" || alias == normalizedSlug {
					continue
				}
				out[alias] = entry
				refs[alias] = refs[normalizedSlug]
			}
		}
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("no model detail prices parsed from %s", profile.indexURL)
	}
	return out, refs, nil
}

// parseOpenAIModelID reads the canonical `Model ID: `...\“ line used by the
// OpenAI model detail pages.
func parseOpenAIModelID(doc string) string {
	if m := anthropicDetailModelIDPattern.FindStringSubmatch(doc); len(m) > 1 {
		return normalizeOfficialModelName(m[1])
	}
	return ""
}

// parseOpenAIModelDetailPricing reads the `## Pricing` section of an OpenAI
// model page. Rows are three-column `| Feature | $amount | 1M tokens |` tables;
// the cache-write row is a 30-minute retention price (create_cache_ratio).
func parseOpenAIModelDetailPricing(doc string) map[string]float64 {
	pricing := pricingSectionByHeading(doc, "##", "Pricing")
	inputUSD, outputUSD, cacheUSD, writeUSD := 0.0, 0.0, 0.0, 0.0
	for _, row := range splitOfficialTableRows(pricing) {
		if len(row) < 2 {
			continue
		}
		feature := strings.ToLower(strings.TrimSpace(offiicalMarkupPattern.ReplaceAllString(row[0], "")))
		value, currency, ok := parseOfficialMoney(row[1], "USD")
		if !ok || value <= 0 {
			continue
		}
		usd := toUSDAmount(value, currency)
		switch {
		case feature == "input":
			inputUSD = usd
		case feature == "output":
			outputUSD = usd
		case strings.Contains(feature, "cached input") || strings.Contains(feature, "cache read"):
			cacheUSD = usd
		case strings.Contains(feature, "cache write"):
			writeUSD = usd
		}
	}
	entry := tokenReference(inputUSD, outputUSD)
	if entry == nil {
		return nil
	}
	if cacheUSD > 0 {
		setOfficialTokenRatio(entry, "cache_ratio", officialCacheReadPer1MField, inputUSD, cacheUSD)
	}
	if writeUSD > 0 {
		setOfficialTokenRatio(entry, "create_cache_ratio", officialCacheWritePer1MField, inputUSD, writeUSD)
	}
	return entry
}

// parseGeminiModelID derives the canonical id from the page heading when the
// Gemini docs omit an explicit Model ID line.
func parseGeminiModelID(doc string) string {
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "# ") {
			return normalizeOfficialModelName(strings.TrimPrefix(strings.TrimSpace(line), "# "))
		}
	}
	return ""
}

var geminiPricePattern = regexp.MustCompile(`\$\s*([0-9]+(?:\.[0-9]+)?)`)

// Gemini 官网会在同一个价格单元格里同时公布「截至某日」和「自某日起」两个
// 金额。必须按当前日期选择生效价，不能永远取第一个金额，否则生效日一过就会
// 把过期价当成官网价。
var geminiDatedPricePattern = regexp.MustCompile(`(?i)\b(through|until|starting|from)\s+([A-Za-z]+)\s+(\d{1,2}),\s*(\d{4})`)

var geminiMonthNames = map[string]time.Month{
	"january": time.January, "february": time.February, "march": time.March,
	"april": time.April, "may": time.May, "june": time.June,
	"july": time.July, "august": time.August, "september": time.September,
	"october": time.October, "november": time.November, "december": time.December,
}

type geminiDatedAmount struct {
	value    float64
	start    time.Time
	end      time.Time
	hasStart bool
	hasEnd   bool
}

func geminiMonth(raw string) (time.Month, bool) {
	key := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(raw), "."))
	if month, ok := geminiMonthNames[key]; ok {
		return month, true
	}
	if len(key) < 3 {
		return 0, false
	}
	for name, month := range geminiMonthNames {
		if strings.HasPrefix(name, key) {
			return month, true
		}
	}
	return 0, false
}

func newGeminiDatedAmount(value float64, line string) geminiDatedAmount {
	entry := geminiDatedAmount{value: value}
	match := geminiDatedPricePattern.FindStringSubmatch(line)
	if len(match) != 5 {
		return entry
	}
	month, ok := geminiMonth(match[2])
	if !ok {
		return entry
	}
	day, err := strconv.Atoi(match[3])
	if err != nil || day < 1 || day > 31 {
		return entry
	}
	year, err := strconv.Atoi(match[4])
	if err != nil {
		return entry
	}
	start := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	switch strings.ToLower(match[1]) {
	case "through", "until":
		entry.end = start.Add(24*time.Hour - time.Nanosecond)
		entry.hasEnd = true
	case "starting", "from":
		entry.start = start
		entry.hasStart = true
	}
	return entry
}

func effectiveGeminiAmount(candidates []geminiDatedAmount, now time.Time) float64 {
	for _, candidate := range candidates {
		if candidate.hasStart && now.Before(candidate.start) {
			continue
		}
		if candidate.hasEnd && now.After(candidate.end) {
			continue
		}
		return candidate.value
	}
	// 没有日期标注或所有日期都已过期时，保留旧的“第一个金额”行为，避免
	// 官网格式变化导致官方价直接消失。
	if len(candidates) > 0 {
		return candidates[0].value
	}
	return 0
}

// parseGeminiModelDetailPricing reads the `## Pricing` section of a Gemini
// model page at the current UTC date. A dimension may publish both an expiring
// and an effective-dated amount; the amount effective at `now` wins.
func parseGeminiModelDetailPricing(doc string) map[string]float64 {
	return parseGeminiModelDetailPricingAt(doc, time.Now().UTC())
}

// parseGeminiModelDetailPricingAt is the deterministic core kept separate so
// the effective-date boundary can be tested without waiting for a real date.
func parseGeminiModelDetailPricingAt(doc string, now time.Time) map[string]float64 {
	pricing := geminiStandardPricingTable(pricingSectionByHeading(doc, "##", "Pricing"))
	amounts := map[string]float64{}
	// Collect every dated amount under one dimension label, then choose the one
	// effective at `now` when the next label (or end of section) is reached.
	current := ""
	var candidates []geminiDatedAmount
	flush := func() {
		if current != "" {
			if value := effectiveGeminiAmount(candidates, now); value > 0 {
				amounts[current] = value
			}
		}
		candidates = nil
		current = ""
	}
	for _, line := range strings.Split(pricing, "\n") {
		lower := strings.ToLower(strings.TrimSpace(line))
		switch {
		case strings.Contains(lower, "input price"):
			flush()
			current = "input"
			continue
		case strings.Contains(lower, "output price"):
			flush()
			current = "output"
			continue
		case strings.Contains(lower, "caching price"):
			flush()
			current = "cache"
			continue
		case strings.Contains(lower, "paid tier") || strings.Contains(lower, "free tier") || strings.Contains(lower, "feature"):
			flush()
			continue
		}
		if current == "" {
			continue
		}
		match := geminiPricePattern.FindStringSubmatch(line)
		if len(match) < 2 {
			continue
		}
		value, err := strconv.ParseFloat(match[1], 64)
		if err != nil || value <= 0 {
			continue
		}
		candidates = append(candidates, newGeminiDatedAmount(value, line))
	}
	flush()

	entry := tokenReference(amounts["input"], amounts["output"])
	if entry == nil {
		return nil
	}
	if amounts["cache"] > 0 {
		setOfficialTokenRatio(entry, "cache_ratio", officialCacheReadPer1MField, amounts["input"], amounts["cache"])
	}
	return entry
}

// pricingSectionByHeading extracts the text between a heading that starts with
// `marker` and the next heading of the same or higher level.
func pricingSectionByHeading(doc, marker, title string) string {
	lines := strings.Split(doc, "\n")
	capture := false
	var section []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, marker+" ") {
			if capture {
				break
			}
			heading := strings.TrimSpace(strings.TrimPrefix(trimmed, marker+" "))
			heading = strings.ToLower(strings.TrimSpace(strings.Split(heading, "{%")[0]))
			capture = strings.HasPrefix(heading, strings.ToLower(title))
			continue
		}
		if capture && strings.HasPrefix(trimmed, "# ") {
			break
		}
		if capture {
			section = append(section, line)
		}
	}
	return strings.Join(section, "\n")
}

// geminiStandardPricingTable keeps the first `Standard` tab only. Vendor model
// pages also publish Batch / Flex / Priority / Contributor tiers in the same
// `## Pricing` section; collecting all tabs used to let the last tab overwrite
// the standard price (Priority $7.20 → model_ratio 3.6, Contributor $2 → 1).
// The plaza official price is the standard paid tier, so later tabs must never
// replace it. Pages without tab markup keep the legacy whole-section behavior.
func geminiStandardPricingTable(pricing string) string {
	lines := strings.Split(pricing, "\n")
	capture := false
	var section []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if !capture {
			if strings.HasPrefix(lower, "{% tab title=\"standard\"") {
				capture = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "{% /tab %}") {
			return strings.Join(section, "\n")
		}
		section = append(section, line)
	}
	if !capture || len(section) == 0 {
		return pricing
	}
	return strings.Join(section, "\n")
}
