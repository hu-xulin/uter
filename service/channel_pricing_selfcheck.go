package service

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

// Uter-Router 六价链的自洽核验状态。状态只表达"同一行内价格字段是否自洽"，
// 不是与上游真实报价的真值比对；真值稳定性仍由 WriteVerify 的二次抓取保证。
const (
	ChannelPricingSelfCheckCorrect       = "CORRECT"
	ChannelPricingSelfCheckIncorrect     = "INCORRECT"
	ChannelPricingSelfCheckNotApplicable = "NOT_APPLICABLE"
)

// channelPricingUterRouteDiscountPlus 是 Uter-Router 固定折扣加点：
// 优特售价 = 渠道价 + 渠道原价 × 0.1 = 渠道原价 × (渠道折扣 + 0.1)。
// 该值属于 Uter-Router 专用六价契约，禁止套用到其他渠道。
const channelPricingUterRouteDiscountPlus = 0.1

var (
	discountPlusNotePattern = regexp.MustCompile(`discount_plus\s+([0-9]+(?:\.[0-9]+)?)`)
	multiplyNotePattern     = regexp.MustCompile(`multiply\s+([0-9]+(?:\.[0-9]+)?)`)
)

// ChannelPricingSelfCheck 是可复用的只读核验结果，可直接挂到展示视图，也可
// 被写门禁复用以阻断错误数据落库。Warnings 不阻断写入，只提示高风险形态。
type ChannelPricingSelfCheck struct {
	Status   string   `json:"status"`
	Checked  bool     `json:"checked"`
	Reasons  []string `json:"reasons,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

func pricingSelfCheckNotApplicable() ChannelPricingSelfCheck {
	return ChannelPricingSelfCheck{Status: ChannelPricingSelfCheckNotApplicable}
}

// VerifyChannelPricingRecordSelfConsistency 对单行价格做只读自洽核验。
//
// 适用范围严格限定 Uter-Router 六价行：provider=uterroute，且同时携带
// 渠道原价、卡片原价、渠道折扣、渠道售价。其他渠道有各自的价格计算逻辑，
// 本函数返回 NOT_APPLICABLE，避免把 Uter-Router 公式跨渠道套用。
//
// 核验规则：
//  1. 卡片原价②必须等于渠道原价；
//  2. 渠道折扣必须是有限正数；
//  3. 渠道售价④ = 当前生效档渠道原价 × 渠道折扣；
//  4. 优特售价⑥ = 当前生效档渠道原价 × (渠道折扣 + 0.1)；
//  5. 时间档位表达式用 now 求值当前生效档，不固定取第一档；
//  6. 渠道折扣 ≥ 1 记录高风险告警，但不直接判错：上游分组倍率 r 可以为 1/1.1/1.2，
//     此时 r+amount 是仓库规则允许的合法加价，不能用展示偏好覆盖业务契约。
func VerifyChannelPricingRecordSelfConsistency(
	record model.ChannelOfficialPricingRecord,
	now time.Time,
) ChannelPricingSelfCheck {
	if !strings.EqualFold(strings.TrimSpace(record.Provider), "uterroute") ||
		strings.TrimSpace(record.NormalizedPricing) == "" {
		return pricingSelfCheckNotApplicable()
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	var official model.ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(record.NormalizedPricing, &official); err != nil {
		return ChannelPricingSelfCheck{
			Status: ChannelPricingSelfCheckIncorrect, Checked: true,
			Reasons: []string{"malformed_normalized_pricing"},
		}
	}
	if official.ChannelOriginalPrice == nil || official.CardOriginalPrice == nil ||
		official.ChannelPrice == nil || official.DiscountRatio == nil {
		return pricingSelfCheckNotApplicable()
	}
	// 没有批量定价规则备注的行是历史/手工价格链，不能套用 discount_plus 公式；
	// 可读性由既有展示契约负责，本核验器只裁定能明确证明的批次公式。
	if strings.TrimSpace(record.InternalPricing) == "" {
		return pricingSelfCheckNotApplicable()
	}
	var internalForRule model.ChannelInternalPricing
	if err := common.UnmarshalJsonStr(record.InternalPricing, &internalForRule); err != nil {
		return ChannelPricingSelfCheck{
			Status: ChannelPricingSelfCheckIncorrect, Checked: true,
			Reasons: []string{"malformed_internal_pricing"},
		}
	}
	if strings.TrimSpace(internalForRule.Note) == "" {
		return pricingSelfCheckNotApplicable()
	}

	ratio := *official.DiscountRatio
	if math.IsNaN(ratio) || math.IsInf(ratio, 0) || ratio <= 0 {
		return ChannelPricingSelfCheck{
			Status: ChannelPricingSelfCheckIncorrect, Checked: true,
			Reasons: []string{"invalid_channel_discount_ratio"},
		}
	}

	verdict := ChannelPricingSelfCheck{
		Status:  ChannelPricingSelfCheckCorrect,
		Checked: true,
	}
	if ratio >= 1 {
		verdict.Warnings = append(verdict.Warnings, "high_channel_discount_ratio")
	}

	channelSale := pricingChannelSaleValues(&official)
	channelOriginal := pricingEnrichOriginalFromSale(
		pricingTierValues(official.ChannelOriginalPrice), channelSale, ratio,
	)
	cardOriginal := pricingEnrichOriginalFromSale(
		pricingTierValues(official.CardOriginalPrice), channelSale, ratio,
	)
	if !pricingValueMapsEqual(cardOriginal, channelOriginal) {
		verdict.Reasons = append(verdict.Reasons, "official_basis_mismatch")
	}

	// 当前生效档：表达式行按 now 求值，flat 行直接用渠道原价。
	saleBase := channelOriginal
	if expr := strings.TrimSpace(official.BillingExpr); expr != "" {
		evaluated, ok := pricingExpressionValues(expr, now)
		if !ok {
			verdict.Reasons = append(verdict.Reasons, "unsupported_official_expression")
		} else {
			saleBase = evaluated
		}
	}
	// 缺席维度（常见如 image/audio 只写在 channel_price_tiers）按同一折扣
	// 反推回原价，避免把"未重复写在顶层"误判成原价与售价错配。
	saleBase = pricingEnrichOriginalFromSale(saleBase, channelSale, ratio)

	// 渠道售价是上游分组折扣后的报价基线，不含表达式里的时段乘子；时段乘子
	// 同时作用于官方档和优特售价档，不能拿它去破坏渠道价卡片的自洽判定。
	if !pricingScaledValuesMatch(channelSale, channelOriginal, ratio) {
		verdict.Reasons = append(verdict.Reasons, "channel_sale_formula_mismatch")
	}

	internalValues, internalOK := pricingInternalValues(record.InternalPricing, now)
	if !internalOK {
		verdict.Reasons = append(verdict.Reasons, "unsupported_internal_pricing")
	} else if len(internalValues) == 0 {
		verdict.Reasons = append(verdict.Reasons, "missing_uter_sale_price")
	} else {
		expectedBase, expectedFactor, ruleOK := pricingUterSaleRule(
			record.InternalPricing, channelOriginal, channelSale, saleBase, ratio,
		)
		if !ruleOK {
			verdict.Reasons = append(verdict.Reasons, "unsupported_uter_pricing_rule")
		} else if !pricingScaledValuesMatch(internalValues, expectedBase, expectedFactor) {
			verdict.Reasons = append(verdict.Reasons, "uter_sale_formula_mismatch")
		}
	}

	if len(verdict.Reasons) > 0 {
		verdict.Status = ChannelPricingSelfCheckIncorrect
	}
	return verdict
}

// pricingTierValues 把价格档位展开为变量名→金额。缺席维度按零参与比较，
// 因此"单边缺失但非零"会被判为错配，"两边都零/缺席"是合法未参与维度。
func pricingTierValues(tier *model.ChannelPricingTier) map[string]decimal.Decimal {
	out := map[string]decimal.Decimal{}
	if tier == nil {
		return out
	}
	add := func(name string, value *model.Money) {
		if value == nil {
			return
		}
		out[name] = value.Decimal()
	}
	add("p", tier.InputPerMillionUSD)
	add("c", tier.OutputPerMillionUSD)
	add("cr", tier.CachePerMillionUSD)
	add("cc", tier.CreateCachePerMillionUSD)
	add("cc1h", tier.CreateCache1hPerMillionUSD)
	add("cc12h", tier.CreateCache12hPerMillionUSD)
	add("img", tier.ImageInputPerMillionUSD)
	add("img_o", tier.ImageOutputPerMillionUSD)
	add("img_cr", tier.ImageCachePerMillionUSD)
	add("ai", tier.AudioInputPerMillionUSD)
	add("ao", tier.AudioOutputPerMillionUSD)
	add("rt", tier.ThinkingOutputPerMillionUSD)
	switch strings.TrimSpace(tier.Unit) {
	case "per_call":
		add("per_call", tier.PerUnitUSD)
	case "per_second":
		add("duration", tier.PerUnitUSD)
	case "per_minute":
		add("per_minute", tier.PerUnitUSD)
	default:
		add("per_unit", tier.PerUnitUSD)
	}
	return out
}

// pricingChannelSaleValues 顶层 channel_price 是当前代表值；分档 price_tiers
// 只补齐顶层缺席的维度，不覆盖顶层金额，防止多档位模型被末档价格劫持。
func pricingChannelSaleValues(official *model.ChannelOfficialPricing) map[string]decimal.Decimal {
	out := pricingTierValues(official.ChannelPrice)
	for i := range official.ChannelPriceTiers {
		for key, value := range pricingTierValues(&official.ChannelPriceTiers[i]) {
			if _, exists := out[key]; !exists {
				out[key] = value
			}
		}
	}
	return out
}

// pricingEnrichOriginalFromSale 用售价维度和同一折扣反推缺席的原价维度。
func pricingEnrichOriginalFromSale(
	original map[string]decimal.Decimal,
	sale map[string]decimal.Decimal,
	ratio float64,
) map[string]decimal.Decimal {
	out := make(map[string]decimal.Decimal, len(original)+len(sale))
	for key, value := range original {
		out[key] = value
	}
	if ratio <= 0 || math.IsNaN(ratio) || math.IsInf(ratio, 0) {
		return out
	}
	decimalRatio := decimal.NewFromFloat(ratio)
	for key, value := range sale {
		if _, exists := out[key]; exists {
			continue
		}
		out[key] = value.Div(decimalRatio)
	}
	return out
}

func pricingInternalValues(raw string, now time.Time) (map[string]decimal.Decimal, bool) {
	if strings.TrimSpace(raw) == "" {
		return nil, true
	}
	var internal model.ChannelInternalPricing
	if err := common.UnmarshalJsonStr(raw, &internal); err != nil {
		return nil, false
	}
	if expr := strings.TrimSpace(internal.BillingExpr); expr != "" {
		return pricingExpressionValues(expr, now)
	}

	out := map[string]decimal.Decimal{}
	add := func(name string, value *model.Money) {
		if value == nil {
			return
		}
		out[name] = value.Decimal()
	}
	add("p", internal.InputUSDPerMillion)
	add("c", internal.OutputUSDPerMillion)
	add("cr", internal.CacheUSDPerMillion)
	add("cc", internal.CreateCacheUSDPerMillion)
	add("img", internal.ImageInputUSDPerMillion)
	add("rt", internal.ThinkingOutputUSDPerMillion)
	add("ai", internal.AudioInputUSDPerMillion)
	add("ao", internal.AudioOutputUSDPerMillion)
	add("per_call", internal.PerCallUSD)
	add("duration", internal.PerSecondUSD)
	add("per_minute", internal.PerMinuteUSD)
	return out, true
}

// pricingUterSaleRule 读取批量定价落下的 note，按当时实际使用的规则核验。
// 绝大多数 Uter-Router 行是 discount_plus 0.1；显式 multiply 规则按渠道售价
// 乘倍率核验，避免把运营手动倍率误判成加点公式错误。未识别规则 fail-closed。
func pricingUterSaleRule(
	raw string,
	channelOriginal map[string]decimal.Decimal,
	channelSale map[string]decimal.Decimal,
	saleBase map[string]decimal.Decimal,
	ratio float64,
) (map[string]decimal.Decimal, float64, bool) {
	note := ""
	if strings.TrimSpace(raw) != "" {
		var internal model.ChannelInternalPricing
		if err := common.UnmarshalJsonStr(raw, &internal); err != nil {
			return nil, 0, false
		}
		note = strings.TrimSpace(internal.Note)
	}
	if note == "" {
		return saleBase, ratio + channelPricingUterRouteDiscountPlus, true
	}
	if match := discountPlusNotePattern.FindStringSubmatch(note); match != nil {
		value, err := strconv.ParseFloat(match[1], 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			return nil, 0, false
		}
		return saleBase, ratio + value, true
	}
	if match := multiplyNotePattern.FindStringSubmatch(note); match != nil {
		value, err := strconv.ParseFloat(match[1], 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
			return nil, 0, false
		}
		return channelSale, value, true
	}
	return nil, 0, false
}

// pricingExpressionValues 通过真实计费引擎在指定时刻逐维求值，取单变量开启
// 与全零基线的差值作为该维度系数。这样时间档位、长上下文档位都由引擎自身
// 判定，不用脆弱的正则猜测表达式首档。
func pricingExpressionValues(expr string, at time.Time) (map[string]decimal.Decimal, bool) {
	baseline, _, err := billingexpr.RunExprWithRequestAt(
		expr, billingexpr.TokenParams{}, billingexpr.RequestInput{}, at,
	)
	if err != nil {
		return nil, false
	}
	variables := []string{
		"p", "c", "cr", "cc", "cc1h", "cc12h", "img", "img_o", "img_cr",
		"ai", "ao", "rt", "duration",
	}
	out := map[string]decimal.Decimal{}
	for _, variable := range variables {
		params := billingexpr.TokenParams{}
		request := billingexpr.RequestInput{}
		if variable == "duration" {
			oneSecond := 1.0
			request.Duration = &oneSecond
		}
		switch variable {
		case "p":
			params.P = 1
		case "c":
			params.C = 1
		case "cr":
			params.CR = 1
		case "cc":
			params.CC = 1
		case "cc1h":
			params.CC1h = 1
		case "cc12h":
			params.CC12h = 1
		case "img":
			params.Img = 1
		case "img_o":
			params.ImgO = 1
		case "img_cr":
			params.ImgCR = 1
		case "ai":
			params.AI = 1
		case "ao":
			params.AO = 1
		case "rt":
			params.RT = 1
		}
		value, _, err := billingexpr.RunExprWithRequestAt(
			expr, params, request, at,
		)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, false
		}
		coefficient := value - baseline
		if math.Abs(coefficient) > 0 {
			out[variable] = decimal.NewFromFloat(coefficient)
		}
	}
	return out, true
}

func pricingValueMapsEqual(left, right map[string]decimal.Decimal) bool {
	for _, variable := range pricingValueMapKeys(left, right) {
		if !pricingDecimalClose(pricingMapValue(left, variable), pricingMapValue(right, variable)) {
			return false
		}
	}
	return true
}

func pricingScaledValuesMatch(
	actual map[string]decimal.Decimal,
	base map[string]decimal.Decimal,
	factor float64,
) bool {
	if math.IsNaN(factor) || math.IsInf(factor, 0) || factor <= 0 {
		return false
	}
	decimalFactor := decimal.NewFromFloat(factor)
	for _, variable := range pricingValueMapKeys(actual, base) {
		expected := pricingMapValue(base, variable).Mul(decimalFactor)
		if !pricingDecimalClose(pricingMapValue(actual, variable), expected) {
			return false
		}
	}
	return true
}

func pricingValueMapKeys(maps ...map[string]decimal.Decimal) []string {
	seen := make(map[string]bool)
	keys := make([]string, 0)
	for _, values := range maps {
		for key := range values {
			if seen[key] {
				continue
			}
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys
}

func pricingMapValue(values map[string]decimal.Decimal, key string) decimal.Decimal {
	if value, ok := values[key]; ok {
		return value
	}
	return decimal.Zero
}

func pricingDecimalClose(actual, expected decimal.Decimal) bool {
	diff := actual.Sub(expected).Abs()
	tolerance := decimal.NewFromFloat(1e-14)
	if relative := expected.Abs().Mul(decimal.NewFromFloat(1e-8)); relative.GreaterThan(tolerance) {
		tolerance = relative
	}
	return diff.LessThanOrEqual(tolerance)
}
