// Command fill-task-plugin-pricing fills plugin-scoped billing expressions for
// Alibaba Bailian and Doubao task plugins from confirmed vendor list prices.
// It never edits model-level prices. Dry-run is the default; -apply writes only
// plugin_billing_expr keys that are not already configured.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/glebarez/sqlite"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/jsplugin"
	_ "github.com/uter-ai/uter/plugins"
	"github.com/uter-ai/uter/setting/billing_setting"
	"github.com/uter-ai/uter/setting/config"
	"gorm.io/gorm"
)

const (
	alibabaPluginKey = "alibaba"
	doubaoPluginKey  = "doubao"
)

type result struct {
	Rate          float64  `json:"exchange_rate_usd_per_cny"`
	Mode          string   `json:"mode"`
	Added         []string `json:"added,omitempty"`
	Preserved     []string `json:"preserved,omitempty"`
	NoOfficial    []string `json:"declared_without_confirmed_official_price,omitempty"`
	Invalid       []string `json:"invalid,omitempty"`
	PluginEntries int      `json:"plugin_entries_after,omitempty"`
}

func main() {
	dbPath := flag.String("db", "one-api.db", "SQLite database path")
	apply := flag.Bool("apply", false, "write the merged plugin billing expressions")
	verify := flag.Bool("verify", false, "report remaining pricing issues for the two plugins without writing")
	rateFlag := flag.Float64("rate", 0, "CNY per USD exchange rate; defaults to the database option USDExchangeRate")
	flag.Parse()

	if _, err := os.Stat(*dbPath); err != nil {
		fmt.Fprintf(os.Stderr, "database %q is not accessible: %v\n", *dbPath, err)
		os.Exit(2)
	}
	common.SetMainDatabaseType(common.DatabaseTypeSQLite)
	common.SetLogDatabaseType(common.DatabaseTypeSQLite)
	common.SQLitePath = common.SQLiteForeignKeysEnabledDSN(*dbPath)
	model.InitColumnNames()
	db, err := gorm.Open(sqlite.Open(common.SQLitePath), &gorm.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "open database failed: %v\n", err)
		os.Exit(1)
	}
	model.DB = db

	if *verify {
		issues, err := pluginPricingIssues(db)
		if err != nil {
			fmt.Fprintf(os.Stderr, "verify plugin pricing failed: %v\n", err)
			os.Exit(1)
		}
		encoded, err := json.MarshalIndent(issues, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "encode pricing issues failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(encoded))
		return
	}

	rate := *rateFlag
	if rate <= 0 {
		rate, err = readRate(db)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read USDExchangeRate failed: %v\n", err)
			os.Exit(1)
		}
	}
	if rate <= 0 {
		fmt.Fprintln(os.Stderr, "USDExchangeRate must be positive")
		os.Exit(2)
	}

	official := make(map[string]string)
	for key, expr := range alibabaOfficialExprs(rate) {
		official[billing_setting.PluginBillingExprKey(alibabaPluginKey, key)] = expr
	}
	for key, expr := range doubaoOfficialExprs(rate) {
		official[billing_setting.PluginBillingExprKey(doubaoPluginKey, key)] = expr
	}

	current, err := readPluginExprs(db)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read plugin billing expressions failed: %v\n", err)
		os.Exit(1)
	}

	report := result{Rate: rate, Mode: "dry-run"}
	merged := make(map[string]string, len(current)+len(official))
	for key, expr := range current {
		merged[key] = expr
	}
	for key, expr := range official {
		if existing, exists := merged[key]; exists {
			if existing == expr {
				continue
			}
			report.Preserved = append(report.Preserved, key)
			continue
		}
		merged[key] = expr
		report.Added = append(report.Added, key)
	}
	sort.Strings(report.Added)
	sort.Strings(report.Preserved)

	for plugin, names := range map[string][]string{alibabaPluginKey: alibabaModels(), doubaoPluginKey: doubaoModels()} {
		loaded, ok := jsplugin.DefaultRegistry.Generation().Get(plugin)
		if !ok {
			report.Invalid = append(report.Invalid, plugin+": plugin is not registered")
			continue
		}
		for _, name := range names {
			key := billing_setting.PluginBillingExprKey(plugin, name)
			expr, configured := merged[key]
			if !configured {
				report.NoOfficial = append(report.NoOfficial, key)
				continue
			}
			if _, declared := findModel(loaded.Meta.Models, name); !declared {
				report.Invalid = append(report.Invalid, key+": model is not declared by the plugin")
				continue
			}
			schema, _ := loaded.Meta.UsageForModel(name)
			if err := billing_setting.SmokeTestTaskExpr(expr, schema); err != nil {
				report.Invalid = append(report.Invalid, key+": "+err.Error())
			}
		}
	}
	sort.Strings(report.NoOfficial)
	sort.Strings(report.Invalid)
	if len(report.Invalid) > 0 {
		encoded, _ := json.MarshalIndent(report, "", "  ")
		fmt.Println(string(encoded))
		fmt.Fprintln(os.Stderr, "expression validation failed; nothing was written")
		os.Exit(1)
	}

	if *apply {
		report.Mode = "applied"
		raw, err := json.Marshal(merged)
		if err != nil {
			fmt.Fprintf(os.Stderr, "encode plugin expressions failed: %v\n", err)
			os.Exit(1)
		}
		if err := model.UpdateModelPricingOptions(map[string]string{
			billing_setting.PluginBillingExprOption: string(raw),
		}); err != nil {
			fmt.Fprintf(os.Stderr, "write plugin billing expressions failed: %v\n", err)
			os.Exit(1)
		}
	}
	report.PluginEntries = len(merged)
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "encode report failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(encoded))
}

func findModel(models []string, name string) (string, bool) {
	for _, modelName := range models {
		if modelName == name {
			return modelName, true
		}
	}
	return "", false
}

func readRate(db *gorm.DB) (float64, error) {
	var row model.Option
	if err := db.Where("key = ?", "USDExchangeRate").First(&row).Error; err != nil {
		return 0, err
	}
	rate, err := strconv.ParseFloat(strings.TrimSpace(row.Value), 64)
	if err != nil {
		return 0, err
	}
	return rate, nil
}

func readPluginExprs(db *gorm.DB) (map[string]string, error) {
	var row model.Option
	if err := db.Where("key = ?", billing_setting.PluginBillingExprOption).First(&row).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return map[string]string{}, nil
		}
		return nil, err
	}
	result := make(map[string]string)
	if err := json.Unmarshal([]byte(row.Value), &result); err != nil {
		return nil, err
	}
	if result == nil {
		return map[string]string{}, nil
	}
	return result, nil
}

type pricingIssueReport struct {
	Plugin        string   `json:"plugin"`
	Unconfigured  []string `json:"unconfigured,omitempty"`
	Incompatible  []string `json:"incompatible,omitempty"`
	Stale         []string `json:"stale,omitempty"`
	TotalDeclared int      `json:"total_declared"`
}

func pluginPricingIssues(db *gorm.DB) ([]pricingIssueReport, error) {
	var rows []model.Option
	if err := db.Find(&rows).Error; err != nil {
		return nil, err
	}
	values := make(map[string]string, len(rows))
	for _, row := range rows {
		values[row.Key] = row.Value
	}
	if err := config.GlobalConfig.LoadFromDB(values); err != nil {
		return nil, err
	}
	reports := make([]pricingIssueReport, 0, 2)
	for _, key := range []string{alibabaPluginKey, doubaoPluginKey} {
		issues, err := model.GetModelPricingIssues(key)
		if err != nil {
			return nil, err
		}
		report := pricingIssueReport{Plugin: key}
		generation := jsplugin.DefaultRegistry.Generation()
		if plugin, ok := generation.Get(key); ok {
			report.TotalDeclared = len(plugin.Meta.Models)
		}
		for _, issue := range issues {
			switch issue.Reason {
			case model.ModelPricingIssueUnconfigured:
				report.Unconfigured = append(report.Unconfigured, issue.ModelName)
			case model.ModelPricingIssueIncompatible:
				report.Incompatible = append(report.Incompatible, issue.ModelName)
			case model.ModelPricingIssueStale:
				report.Stale = append(report.Stale, issue.ModelName)
			}
		}
		reports = append(reports, report)
	}
	return reports, nil
}

func num(value float64) string {
	text := strconv.FormatFloat(value, 'f', 12, 64)
	text = strings.TrimRight(text, "0")
	text = strings.TrimRight(text, ".")
	if text == "" || text == "-" {
		return "0"
	}
	return text
}

func usd(cny, rate float64) float64 {
	return cny / rate
}

func imageExpr(label string, cny, rate float64) string {
	return fmt.Sprintf(`tier("%s", u("image_count") * %s)`, label, num(usd(cny, rate)))
}

// secondsExpr builds u("seconds") tiers. The highest published tier is the
// fallback so an omitted resolution fact never undercharges.
func secondsExpr(label string, cnyPrices map[string]float64, rate float64, alreadyUSD bool) string {
	resolutions := make([]string, 0, len(cnyPrices))
	for resolution := range cnyPrices {
		resolutions = append(resolutions, resolution)
	}
	sort.Slice(resolutions, func(i, j int) bool {
		return resolutionRank(resolutions[i]) < resolutionRank(resolutions[j])
	})
	priceExpr := num(priceValue(cnyPrices[resolutions[len(resolutions)-1]], rate, alreadyUSD))
	for index := len(resolutions) - 2; index >= 0; index-- {
		resolution := resolutions[index]
		priceExpr = fmt.Sprintf(`(u("resolution") == "%s" ? %s : %s)`, resolution, num(priceValue(cnyPrices[resolution], rate, alreadyUSD)), priceExpr)
	}
	return fmt.Sprintf(`tier("%s", u("seconds") * %s)`, label, priceExpr)
}

func audioSecondsExpr(label string, cnyPrices map[string][2]float64, rate float64) string {
	resolutions := make([]string, 0, len(cnyPrices))
	for resolution := range cnyPrices {
		resolutions = append(resolutions, resolution)
	}
	sort.Slice(resolutions, func(i, j int) bool {
		return resolutionRank(resolutions[i]) < resolutionRank(resolutions[j])
	})
	price := func(resolution string) string {
		pair := cnyPrices[resolution]
		return fmt.Sprintf(`(u("audio") ? %s : %s)`, num(usd(pair[0], rate)), num(usd(pair[1], rate)))
	}
	priceExpr := price(resolutions[len(resolutions)-1])
	for index := len(resolutions) - 2; index >= 0; index-- {
		resolution := resolutions[index]
		priceExpr = fmt.Sprintf(`(u("resolution") == "%s" ? %s : %s)`, resolution, price(resolution), priceExpr)
	}
	return fmt.Sprintf(`tier("%s", u("seconds") * %s)`, label, priceExpr)
}

func resolutionRank(resolution string) int {
	rank, err := strconv.Atoi(strings.TrimSuffix(strings.ToUpper(resolution), "P"))
	if err != nil {
		return 0
	}
	return rank
}

func priceValue(price, rate float64, alreadyUSD bool) float64 {
	if alreadyUSD {
		return price
	}
	return usd(price, rate)
}

type doubaoTier struct {
	resolutions []string
	noVideoCNY  float64
	videoCNY    float64
}

func doubaoVideoExpr(label string, tiers []doubaoTier, rate float64) string {
	branch := func(index int) string {
		tierData := tiers[index]
		return fmt.Sprintf(`(u("video_input") == "video" ? tier("%s-%d-video", u("tokens") * %s) : tier("%s-%d-none", u("tokens") * %s))`,
			label, index, num(usd(tierData.videoCNY, rate)/1_000_000), label, index, num(usd(tierData.noVideoCNY, rate)/1_000_000))
	}
	expr := branch(len(tiers) - 1)
	for index := len(tiers) - 2; index >= 0; index-- {
		conditions := make([]string, 0, len(tiers[index].resolutions))
		for _, resolution := range tiers[index].resolutions {
			conditions = append(conditions, fmt.Sprintf(`u("resolution") == "%s"`, resolution))
		}
		expr = fmt.Sprintf(`(%s ? %s : %s)`, strings.Join(conditions, " || "), branch(index), expr)
	}
	return expr
}

func alibabaModels() []string {
	return []string{
		"wan3.0-video", "wan3.0-video-prime",
		"wan2.7-t2v", "wan2.7-t2v-2026-04-25", "wan2.7-t2v-2026-06-12",
		"wan2.7-i2v", "wan2.7-i2v-2026-04-25",
		"wan2.6-t2v", "wan2.6-t2v-us", "wan2.6-i2v", "wan2.6-i2v-flash", "wan2.6-i2v-us",
		"wan2.5-t2v-preview", "wan2.5-i2v-preview",
		"wan2.2-t2v-plus", "wan2.2-i2v-flash", "wan2.2-i2v-plus", "wan2.2-kf2v-flash", "wan2.2-s2v",
		"wanx2.1-t2v-plus", "wanx2.1-t2v-turbo", "wanx2.1-i2v-plus", "wanx2.1-i2v-turbo",
		"happyhorse-1.0-t2v", "happyhorse-1.0-i2v", "happyhorse-1.0-r2v", "happyhorse-1.0-video-edit",
		"happyhorse-1.1-t2v", "happyhorse-1.1-i2v", "happyhorse-1.1-r2v",
		"wan2.7-image-pro", "wan2.7-image", "wan2.6-image", "wan2.6-t2i",
		"wan2.5-t2i-preview", "wan2.2-t2i-flash", "wan2.2-t2i-plus",
		"wanx2.1-t2i-turbo", "wanx2.1-t2i-plus", "wanx2.0-t2i-turbo",
		"wan2.5-i2i-preview", "wanx2.1-imageedit",
		"qwen-image", "qwen-image-plus", "qwen-image-max",
		"qwen-image-2.0", "qwen-image-2.0-pro", "qwen-image-3.0", "qwen-image-3.0-pro",
		"qwen-image-edit", "qwen-image-edit-plus", "qwen-image-edit-max", "z-image-turbo",
		"qwen-image-plus-2026-01-09", "qwen-image-max-2025-12-30",
		"qwen-image-2.0-2026-03-03", "qwen-image-2.0-pro-2026-03-03",
		"qwen-image-2.0-pro-2026-04-22", "qwen-image-2.0-pro-2026-06-22",
		"qwen-image-edit-plus-2025-10-30", "qwen-image-edit-plus-2025-12-15", "qwen-image-edit-max-2026-01-16",
	}
}

func doubaoModels() []string {
	return []string{
		"doubao-seedance-1-0-pro-250528", "doubao-seedance-1-0-lite-t2v", "doubao-seedance-1-0-lite-i2v",
		"doubao-seedance-1-5-pro-251215",
		"doubao-seedance-2-0-260128", "doubao-seedance-2-0-fast-260128",
		"doubao-seedance-2-0-mini-260615", "doubao-seedance-2-5-260628",
		"doubao-seedream-5-0-pro-260628", "doubao-seedream-5-0-flash-260915",
		"doubao-seedream-5-0-lite-260128", "doubao-seedream-5-0-260128",
		"doubao-seedream-4-5-251128", "doubao-seedream-4-0-250828",
	}
}

// Prices come from the Bailian official pricing page and from Alibaba Cloud's
// published USD HappyHorse quote. CNY list prices are converted with the
// system USDExchangeRate; no promotional or inferred price is used.
func alibabaOfficialExprs(rate float64) map[string]string {
	result := map[string]string{
		"wan3.0-video":       secondsExpr("wan3-video", map[string]float64{"480P": 0.3, "720P": 0.6, "1080P": 1.2}, rate, false),
		"wan3.0-video-prime": secondsExpr("wan3-video-prime", map[string]float64{"480P": 0.45, "720P": 0.9, "1080P": 1.8}, rate, false),
		"wan2.6-i2v-flash":   audioSecondsExpr("wan26-i2v-flash", map[string][2]float64{"720P": {0.3, 0.15}, "1080P": {0.5, 0.25}}, rate),
		"wan2.2-s2v":         secondsExpr("wan22-s2v", map[string]float64{"480P": 0.5, "720P": 0.9}, rate, false),
	}
	for _, name := range []string{
		"wan2.7-t2v", "wan2.7-t2v-2026-04-25", "wan2.7-t2v-2026-06-12",
		"wan2.7-i2v", "wan2.7-i2v-2026-04-25",
		"wan2.6-t2v", "wan2.6-t2v-us", "wan2.6-i2v", "wan2.6-i2v-us",
	} {
		result[name] = secondsExpr("wan27-26-video", map[string]float64{"720P": 0.6, "1080P": 1}, rate, false)
	}
	for _, name := range []string{"wan2.5-t2v-preview", "wan2.5-i2v-preview"} {
		result[name] = secondsExpr("wan25-preview", map[string]float64{"480P": 0.3, "720P": 0.6, "1080P": 1}, rate, false)
	}
	for _, name := range []string{"wan2.2-t2v-plus", "wan2.2-i2v-plus"} {
		result[name] = secondsExpr("wan22-plus", map[string]float64{"480P": 0.14, "1080P": 0.70}, rate, false)
	}
	for _, name := range []string{"wan2.2-i2v-flash", "wan2.2-kf2v-flash"} {
		result[name] = secondsExpr("wan22-flash", map[string]float64{"480P": 0.10, "720P": 0.20, "1080P": 0.48}, rate, false)
	}
	for _, name := range []string{"wanx2.1-t2v-plus", "wanx2.1-i2v-plus"} {
		result[name] = secondsExpr("wanx21-plus", map[string]float64{"720P": 0.70}, rate, false)
	}
	for _, name := range []string{"wanx2.1-t2v-turbo", "wanx2.1-i2v-turbo"} {
		result[name] = secondsExpr("wanx21-turbo", map[string]float64{"480P": 0.24, "720P": 0.24}, rate, false)
	}
	happyHorseUSD := map[string]float64{"480P": 0.0618845, "720P": 0.123769, "1080P": 0.165026}
	for _, name := range []string{"happyhorse-1.1-t2v", "happyhorse-1.1-i2v", "happyhorse-1.1-r2v"} {
		result[name] = secondsExpr("happyhorse-1.1", happyHorseUSD, rate, true)
	}
	happyHorse10 := map[string]float64{"720P": 0.9, "1080P": 1.6}
	for _, name := range []string{"happyhorse-1.0-t2v", "happyhorse-1.0-i2v", "happyhorse-1.0-r2v", "happyhorse-1.0-video-edit"} {
		result[name] = secondsExpr("happyhorse-1.0", happyHorse10, rate, false)
	}

	imagePrices := map[string]float64{
		"wan2.7-image-pro": 0.50, "wan2.7-image": 0.20, "wan2.6-image": 0.20, "wan2.6-t2i": 0.20,
		"wan2.5-t2i-preview": 0.20, "wan2.2-t2i-plus": 0.20, "wan2.2-t2i-flash": 0.14,
		"wanx2.1-t2i-turbo": 0.14, "wanx2.1-t2i-plus": 0.20, "wanx2.0-t2i-turbo": 0.04,
		"wan2.5-i2i-preview": 0.20, "wanx2.1-imageedit": 0.14,
		"qwen-image-2.0": 0.20, "qwen-image-2.0-2026-03-03": 0.20,
		"qwen-image-2.0-pro": 0.50, "qwen-image-2.0-pro-2026-03-03": 0.50,
		"qwen-image-2.0-pro-2026-04-22": 0.50, "qwen-image-2.0-pro-2026-06-22": 0.50,
	}
	for name, price := range imagePrices {
		result[name] = imageExpr("official-image", price, rate)
	}
	result["z-image-turbo"] = fmt.Sprintf(`tier("z-image", u("image_count") * (u("prompt_extend") ? %s : %s))`, num(usd(0.2, rate)), num(usd(0.1, rate)))
	result["qwen-image-3.0"] = fmt.Sprintf(`tier("qwen-image-3", u("image_count") * %s + u("input_image_count") * %s)`, num(usd(0.18, rate)), num(usd(0.02, rate)))
	result["qwen-image-3.0-pro"] = fmt.Sprintf(`tier("qwen-image-3-pro", u("image_count") * (u("output_image_type") == "qima_output_2k" ? %s : %s) + u("input_image_count") * %s)`, num(usd(0.5, rate)), num(usd(0.25, rate)), num(usd(0.02, rate)))
	return result
}

// Prices come from the official Volcengine Ark price summary and model price
// tables. Doubao Seedance meters output tokens, so per-million-token CNY list
// prices are converted to USD per token.
func doubaoOfficialExprs(rate float64) map[string]string {
	result := map[string]string{
		"doubao-seedance-2-0-260128": doubaoVideoExpr("seedance-2-0", []doubaoTier{
			{resolutions: []string{"480p", "720p"}, noVideoCNY: 46, videoCNY: 28},
			{resolutions: []string{"4k"}, noVideoCNY: 26, videoCNY: 16},
			{resolutions: []string{"1080p"}, noVideoCNY: 51, videoCNY: 31},
		}, rate),
		"doubao-seedance-2-0-fast-260128": doubaoVideoExpr("seedance-2-0-fast", []doubaoTier{
			{resolutions: []string{"480p", "720p"}, noVideoCNY: 37, videoCNY: 22},
		}, rate),
		"doubao-seedance-2-0-mini-260615": doubaoVideoExpr("seedance-2-0-mini", []doubaoTier{
			{resolutions: []string{"480p", "720p"}, noVideoCNY: 23, videoCNY: 14},
		}, rate),
		"doubao-seedance-2-5-260628": doubaoVideoExpr("seedance-2-5", []doubaoTier{
			{resolutions: []string{"480p", "720p"}, noVideoCNY: 70, videoCNY: 42},
			{resolutions: []string{"4k"}, noVideoCNY: 31, videoCNY: 19},
			{resolutions: []string{"1080p"}, noVideoCNY: 77, videoCNY: 46},
		}, rate),
		"doubao-seedream-5-0-pro-260628": fmt.Sprintf(`tier("seedream-5-pro", max(u("input_images") - 1, 0) * %s + (u("layer_decomposition") ? u("images_up_to_1_5k") * %s + u("images_above_1_5k") * %s : u("images_up_to_1_5k") * %s + u("images_above_1_5k") * %s))`,
			num(usd(0.02, rate)), num(usd(0.15, rate)), num(usd(0.30, rate)), num(usd(0.30, rate)), num(usd(0.60, rate))),
		"doubao-seedream-5-0-flash-260915": fmt.Sprintf(`tier("seedream-5-flash", u("images_up_to_1_5k") * %s + u("images_above_1_5k") * %s)`,
			num(usd(0.12, rate)), num(usd(0.12, rate))),
		"doubao-seedream-5-0-lite-260128": fmt.Sprintf(`tier("seedream-5-lite", u("images_above_1_5k") * %s)`, num(usd(0.22, rate))),
		"doubao-seedream-4-0-250828": fmt.Sprintf(`tier("seedream-4", u("images_up_to_1_5k") * %s + u("images_above_1_5k") * %s)`,
			num(usd(0.20, rate)), num(usd(0.20, rate))),
	}
	return result
}
