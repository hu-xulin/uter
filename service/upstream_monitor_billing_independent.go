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
	"strings"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	hosttypes "github.com/uter-ai/uter/types"
)

// 推导来源必须随监测结果输出。共享结算引擎（SHARED_ENGINE）不能给监测提供
// 独立证据：如果结算侧倍率或单位错了，用同一套引擎重算会自证通过。本文件只
// 实现受限的独立重算；遇到不支持的语法或变量时返回 UNVERIFIED，绝不回退到
// billingexpr 的共享执行路径。
const (
	BillingDerivationIndependent     = "INDEPENDENT"
	BillingDerivationUnverified      = "UNVERIFIED"
	BillingDerivationNotApplicable   = "NOT_APPLICABLE"
	BillingDerivationSharedEngine    = "SHARED_ENGINE"
	billingIndependentCostPerMillion = 1_000_000
)

type theoreticalQuotaResult struct {
	quota      int
	derivation string
	reason     string
	ok         bool
}

func failedTheoreticalQuota(reason string) theoreticalQuotaResult {
	return theoreticalQuotaResult{derivation: BillingDerivationUnverified, reason: reason}
}

// theoreticalQuotaDetailed 是监测对账使用的唯一理论计费入口。
// ratio 契约与受限表达式都由本文件独立重算；任何路径都不调用结算引擎。
func theoreticalQuotaDetailed(snapshot *model.BillingPriceSnapshot) theoreticalQuotaResult {
	return theoreticalQuotaDetailedWithSemantic(snapshot, "")
}

// theoreticalQuotaDetailedWithSemantic 允许调用方为历史凭证传入日志中记录的
// 语义。新凭证必须自己冻结 UsageSemantic；只有冻结字段为空的历史行才使用
// 这个回退，且回退只来自同一请求的日志，不来自渠道类型猜测。
func theoreticalQuotaDetailedWithSemantic(snapshot *model.BillingPriceSnapshot, fallbackSemantic string) theoreticalQuotaResult {
	if snapshot == nil {
		return failedTheoreticalQuota("nil billing snapshot")
	}
	usage := map[string]any{}
	if strings.TrimSpace(snapshot.UsageBreakdown) == "" {
		return failedTheoreticalQuota("missing frozen usage breakdown")
	}
	if err := common.UnmarshalJsonStr(snapshot.UsageBreakdown, &usage); err != nil {
		return failedTheoreticalQuota("unreadable frozen usage breakdown")
	}
	semantic := frozenUsageSemantic(snapshot, fallbackSemantic)
	if expr := strings.TrimSpace(snapshot.BillingExpression); expr != "" {
		if semantic != "" {
			usage["usage_semantic"] = semantic
		}
		usedVars, err := independentExpressionUsedVars(expr)
		if err != nil {
			return failedTheoreticalQuota("independent expression variable scan failed: " + err.Error())
		}
		params, err := independentTokenParamsFromUsage(usage, usedVars, semantic)
		if err != nil {
			return failedTheoreticalQuota("independent usage normalization failed: " + err.Error())
		}
		return independentQuotaFromExpression(snapshot, expr, params, usage)
	}
	params := tokenParamsFromUsage(usage)
	if !snapshotPriceContractUsesFixedPrice(snapshot) &&
		(usageNumber(usage, "duration") > 0 || usageNumber(usage, "image_count") > 0) {
		return failedTheoreticalQuota("ratio contract cannot price duration or image_count usage")
	}
	quota, ok := theoreticalQuotaFromRatioContract(snapshot, params, semantic, usage)
	if !ok || quota <= 0 {
		return failedTheoreticalQuota("frozen ratio contract is unavailable or unreadable")
	}
	return theoreticalQuotaResult{quota: quota, derivation: BillingDerivationIndependent, ok: true}
}

func snapshotPriceContractUsesFixedPrice(snapshot *model.BillingPriceSnapshot) bool {
	if snapshot == nil || strings.TrimSpace(snapshot.PriceContract) == "" {
		return false
	}
	pricing, err := decodeFrozenRatioPricingContract(snapshot.PriceContract)
	if err != nil {
		return false
	}
	return pricing.UsePrice
}

func usageNumber(usage map[string]any, key string) float64 {
	value, ok := independentNumberFromAny(usage[key])
	if !ok {
		return 0
	}
	number, _ := value.Float64()
	return number
}

func independentExpressionUsedVars(expr string) (map[string]bool, error) {
	body := strings.TrimSpace(expr)
	if strings.HasPrefix(body, "v1:") {
		body = strings.TrimSpace(body[3:])
	}
	tokens, err := tokenizeIndependentExpr(body)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{
		"p": true, "c": true, "len": true, "cr": true, "cc": true,
		"cc1h": true, "cc12h": true, "img": true, "img_cr": true,
		"img_o": true, "ai": true, "ao": true, "rt": true,
	}
	used := make(map[string]bool)
	for _, token := range tokens {
		if token.kind != independentTokenIdentifier {
			continue
		}
		name := strings.ToLower(token.text)
		if known[name] {
			used[name] = true
		}
	}
	return used, nil
}

func independentTokenParamsFromUsage(usage map[string]any, used map[string]bool, semantic string) (billingexpr.TokenParams, error) {
	read := func(keys ...string) (float64, error) {
		for _, key := range keys {
			raw, ok := usage[key]
			if !ok {
				continue
			}
			number, ok := independentNumberFromAny(raw)
			if !ok || number.IsNegative() {
				return 0, fmt.Errorf("frozen usage dimension %q is not a non-negative number", key)
			}
			value, _ := number.Float64()
			return value, nil
		}
		return 0, nil
	}
	p, err := read("prompt_tokens", "input_tokens", "text_input_tokens")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	totalTokens, err := read("total_tokens")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	c, err := read("completion_tokens", "output_tokens", "text_output_tokens")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	cr, err := read("cache_read_tokens", "cached_tokens")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	ccTotal, err := read("cache_creation_tokens", "cache_write_tokens", "cc")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	cc5m, err := read("cache_creation_5m_tokens")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	cc1hRaw, err := read("cache_creation_1h_tokens", "cc1h")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	cc12hRaw, err := read("cache_creation_12h_tokens", "cc12h")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	img, err := read("image_tokens", "input_image_tokens")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	imgCacheRaw, err := read("image_cache_tokens", "img_cr")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	imgO, err := read("image_output_tokens")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	ai, err := read("audio_input_tokens")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	ao, err := read("audio_output_tokens")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}
	rt, err := read("thinking_output_tokens", "reasoning_tokens", "reasoning_output_tokens")
	if err != nil {
		return billingexpr.TokenParams{}, err
	}

	// Some providers omit prompt_tokens while still returning total_tokens.
	// An explicitly reported zero is a real value, not a missing field: only
	// infer input from total_tokens when every supported prompt key is absent.
	promptPresent := false
	for _, key := range []string{"prompt_tokens", "input_tokens", "text_input_tokens"} {
		if _, ok := usage[key]; ok {
			promptPresent = true
			break
		}
	}
	if !promptPresent && p == 0 && totalTokens > 0 {
		if totalTokens < c {
			return billingexpr.TokenParams{}, fmt.Errorf("total_tokens is smaller than completion_tokens")
		}
		p = totalTokens - c
	}
	semantic = strings.ToLower(strings.TrimSpace(semantic))
	isClaude := semantic == model.UsageSemanticAnthropic
	if semantic == "" && cr+ccTotal+cc1hRaw+cc12hRaw+imgCacheRaw > 0 {
		return billingexpr.TokenParams{}, fmt.Errorf("cache usage has no frozen usage semantic")
	}
	if ((cc5m > 0 || cc1hRaw > 0) && !isClaude) || (cc12hRaw > 0 && isClaude) {
		return billingexpr.TokenParams{}, fmt.Errorf("cache TTL dimensions conflict with frozen usage semantic")
	}
	if inconsistent, ok := usage["usage_inconsistent"].(bool); ok && inconsistent {
		return billingexpr.TokenParams{}, fmt.Errorf("frozen cache usage dimensions are inconsistent")
	}

	cc, cc1h, cc12h := ccTotal, float64(0), float64(0)
	if isClaude {
		if ccTotal > 0 && cc5m+cc1hRaw > ccTotal {
			return billingexpr.TokenParams{}, fmt.Errorf("Claude cache TTL splits exceed aggregate cache creation")
		}
		remainder := ccTotal - cc5m - cc1hRaw
		if remainder < 0 {
			remainder = 0
		}
		cc = cc5m + remainder
		cc1h = cc1hRaw
	} else {
		if ccTotal > 0 && cc12hRaw > ccTotal {
			return billingexpr.TokenParams{}, fmt.Errorf("12h cache writes exceed aggregate cache creation")
		}
		if ccTotal == 0 {
			ccTotal = cc12hRaw
		}
		cc = ccTotal - cc12hRaw
		cc12h = cc12hRaw
	}

	imgCR := float64(0)
	if used["img_cr"] && !isClaude {
		if imgCacheRaw > cr || imgCacheRaw > img {
			return billingexpr.TokenParams{}, fmt.Errorf("image-cache tokens exceed cached or image tokens")
		}
		imgCR = imgCacheRaw
		cr -= imgCR
		img -= imgCR
	}

	inputLen := p
	if isClaude {
		inputLen = p + cr + cc + cc1h
		if !used["cr"] {
			p += cr
		}
		if !used["cc1h"] {
			cc += cc1h * hosttypes.ClaudeCacheCreation1hMultiplier
			cc1h = 0
		}
		if !used["cc"] {
			p += cc
			cc = 0
		}
	} else {
		if used["cr"] {
			p -= cr
		}
		ccTokens := cc
		if used["cc12h"] {
			p -= cc12h
		} else {
			ccTokens += cc12h
			cc += cc12h * hosttypes.OpenAICacheCreation12hMultiplier
			cc12h = 0
		}
		if used["cc"] {
			p -= ccTokens
		} else {
			p += cc - ccTokens
			cc = 0
		}
		if used["img"] {
			p -= img
		}
		if used["img_cr"] {
			p -= imgCR
		}
		if used["ai"] {
			p -= ai
		}
		if used["img_o"] {
			c -= imgO
		}
		if used["ao"] {
			c -= ao
		}
	}
	if p < 0 {
		p = 0
	}
	if c < 0 {
		c = 0
	}
	return billingexpr.TokenParams{
		P: p, C: c, Len: inputLen, CR: cr, CC: cc, CC1h: cc1h, CC12h: cc12h,
		Img: img, ImgCR: imgCR, ImgO: imgO, AI: ai, AO: ao, RT: rt,
	}, nil
}

// independentQuotaFromExpression 独立解析冻结表达式的 v1 语义。
// 支持的语法刻意受限：数值四则、维度变量、比较/逻辑条件、三元分支、
// tier(name, value)、fixed(amount)、u("key") 及少量确定性函数。
// 只要出现请求头、当前时间、未知函数或未知变量，就返回 UNVERIFIED。
func independentQuotaFromExpression(
	snapshot *model.BillingPriceSnapshot,
	expr string,
	params billingexpr.TokenParams,
	usage map[string]any,
) theoreticalQuotaResult {
	body := strings.TrimSpace(expr)
	if strings.HasPrefix(body, "v1:") {
		body = strings.TrimSpace(body[3:])
	}
	if body == "" {
		return failedTheoreticalQuota("empty billing expression")
	}

	tokens, err := tokenizeIndependentExpr(body)
	if err != nil {
		return failedTheoreticalQuota("independent tokenizer rejected expression: " + err.Error())
	}
	ctx, err := newIndependentEvalContext(params, usage)
	if err != nil {
		return failedTheoreticalQuota(err.Error())
	}
	parser := &independentExprParser{tokens: tokens, ctx: ctx}
	value, err := parser.parseValueExpression()
	if err != nil {
		return failedTheoreticalQuota("independent parser rejected expression: " + err.Error())
	}
	if parser.peek().kind != independentTokenEOF {
		return failedTheoreticalQuota("independent parser found trailing expression tokens")
	}
	if value.isBool || value.isString {
		return failedTheoreticalQuota("billing expression did not evaluate to a numeric cost")
	}
	if parser.trace.tierCount > 1 {
		return failedTheoreticalQuota("multiple tier() calls cannot be independently attributed")
	}
	cost := value.number
	if cost.IsNegative() {
		return failedTheoreticalQuota("negative billing expression cost")
	}

	quotaPerUnit := decimal.NewFromFloat(snapshot.QuotaPerUnit)
	if snapshot.QuotaPerUnit <= 0 {
		quotaPerUnit = decimal.NewFromFloat(common.QuotaPerUnit)
	}
	groupRatio := decimal.NewFromFloat(snapshot.GroupRatio)
	if groupRatio.LessThanOrEqual(decimal.Zero) {
		return failedTheoreticalQuota("non-positive frozen group ratio")
	}
	quotaBeforeGroup := cost
	if parser.trace.fixedSeen {
		// shared 引擎的 fixed(amount) 先展开为 amount*1e6，v1 转换再除回 1e6；
		// 独立重算直接保留 amount，因此这里只乘 quotaPerUnit。
		quotaBeforeGroup = cost.Mul(quotaPerUnit)
	} else {
		quotaBeforeGroup = cost.Div(decimal.NewFromInt(billingIndependentCostPerMillion)).Mul(quotaPerUnit)
	}
	quotaBeforeGroupFloat, _ := quotaBeforeGroup.Mul(groupRatio).Float64()
	quota, _ := common.QuotaRoundChecked(quotaBeforeGroupFloat)
	if quota <= 0 {
		return failedTheoreticalQuota("independently recomputed quota is non-positive")
	}
	return theoreticalQuotaResult{quota: quota, derivation: BillingDerivationIndependent, ok: true}
}

type independentEvalContext struct {
	vars  map[string]decimal.Decimal
	usage map[string]any
}

func newIndependentEvalContext(params billingexpr.TokenParams, usage map[string]any) (independentEvalContext, error) {
	ctx := independentEvalContext{
		vars: map[string]decimal.Decimal{
			"p":      decimal.NewFromFloat(params.P),
			"c":      decimal.NewFromFloat(params.C),
			"len":    decimal.NewFromFloat(params.Len),
			"cr":     decimal.NewFromFloat(params.CR),
			"cc":     decimal.NewFromFloat(params.CC),
			"cc1h":   decimal.NewFromFloat(params.CC1h),
			"cc12h":  decimal.NewFromFloat(params.CC12h),
			"img":    decimal.NewFromFloat(params.Img),
			"img_cr": decimal.NewFromFloat(params.ImgCR),
			"img_o":  decimal.NewFromFloat(params.ImgO),
			"ai":     decimal.NewFromFloat(params.AI),
			"rt":     decimal.NewFromFloat(params.RT),
			"ao":     decimal.NewFromFloat(params.AO),
		},
		usage: usage,
	}
	// duration / image_count 不是聊天请求的冻结 token 维度；只有冻结 usage
	// 明确记录时才允许独立重算，否则按证据缺失处理。
	for _, key := range []string{"duration", "image_count"} {
		if raw, ok := usage[key]; ok {
			number, ok := independentNumberFromAny(raw)
			if !ok {
				return ctx, fmt.Errorf("frozen usage dimension %q is not numeric", key)
			}
			ctx.vars[key] = number
		}
	}
	return ctx, nil
}

func independentNumberFromAny(raw any) (decimal.Decimal, bool) {
	switch value := raw.(type) {
	case float64:
		return decimal.NewFromFloat(value), true
	case float32:
		return decimal.NewFromFloat(float64(value)), true
	case int:
		return decimal.NewFromInt(int64(value)), true
	case int64:
		return decimal.NewFromInt(value), true
	case jsonNumber:
		number, err := decimal.NewFromString(string(value))
		return number, err == nil
	case string:
		number, err := decimal.NewFromString(strings.TrimSpace(value))
		return number, err == nil
	default:
		return decimal.Zero, false
	}
}

// jsonNumber 保持 decimal 可以无损读取 JSON 数字文本；encoding/json 默认解成
// float64，这里只为兼容自定义反序列化器保留一种实现分支。
type jsonNumber string

type independentExprTokenKind int

const (
	independentTokenEOF independentExprTokenKind = iota
	independentTokenNumber
	independentTokenIdentifier
	independentTokenString
	independentTokenOperator
)

type independentExprToken struct {
	kind   independentExprTokenKind
	text   string
	number decimal.Decimal
}

func tokenizeIndependentExpr(input string) ([]independentExprToken, error) {
	tokens := make([]independentExprToken, 0, len(input)/2)
	for i := 0; i < len(input); {
		c := input[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			i++
			continue
		}
		if isIndependentIdentStart(c) {
			start := i
			i++
			for i < len(input) && isIndependentIdentPart(input[i]) {
				i++
			}
			tokens = append(tokens, independentExprToken{kind: independentTokenIdentifier, text: input[start:i]})
			continue
		}
		if isIndependentDigit(c) || (c == '.' && i+1 < len(input) && isIndependentDigit(input[i+1])) {
			start := i
			for i < len(input) && (isIndependentDigit(input[i]) || input[i] == '.' || input[i] == 'e' || input[i] == 'E' ||
				((input[i] == '+' || input[i] == '-') && i > start && (input[i-1] == 'e' || input[i-1] == 'E'))) {
				i++
			}
			text := input[start:i]
			number, err := decimal.NewFromString(text)
			if err != nil {
				return nil, fmt.Errorf("invalid number %q", text)
			}
			tokens = append(tokens, independentExprToken{kind: independentTokenNumber, text: text, number: number})
			continue
		}
		if c == '"' {
			i++
			var builder strings.Builder
			closed := false
			for i < len(input) {
				if input[i] == '\\' && i+1 < len(input) {
					i++
					switch input[i] {
					case 'n':
						builder.WriteByte('\n')
					case 't':
						builder.WriteByte('\t')
					default:
						builder.WriteByte(input[i])
					}
					i++
					continue
				}
				if input[i] == '"' {
					i++
					closed = true
					break
				}
				builder.WriteByte(input[i])
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated string literal")
			}
			tokens = append(tokens, independentExprToken{kind: independentTokenString, text: builder.String()})
			continue
		}
		matched := false
		for _, op := range []string{"||", "&&", "==", "!=", "<=", ">=", "?", ":", "+", "-", "*", "/", "(", ")", ",", ">", "<", "!"} {
			if strings.HasPrefix(input[i:], op) {
				tokens = append(tokens, independentExprToken{kind: independentTokenOperator, text: op})
				i += len(op)
				matched = true
				break
			}
		}
		if !matched {
			return nil, fmt.Errorf("unsupported character %q", c)
		}
	}
	tokens = append(tokens, independentExprToken{kind: independentTokenEOF})
	return tokens, nil
}

func isIndependentDigit(c byte) bool { return c >= '0' && c <= '9' }

func isIndependentIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIndependentIdentPart(c byte) bool {
	return isIndependentIdentStart(c) || isIndependentDigit(c)
}

type independentEvalValue struct {
	number   decimal.Decimal
	text     string
	boolean  bool
	isString bool
	isBool   bool
}

type independentExprTrace struct {
	tierCount int
	tierName  string
	fixedSeen bool
}

type independentExprParser struct {
	tokens []independentExprToken
	pos    int
	ctx    independentEvalContext
	trace  independentExprTrace
}

func (p *independentExprParser) peek() independentExprToken {
	if p.pos >= len(p.tokens) {
		return independentExprToken{kind: independentTokenEOF}
	}
	return p.tokens[p.pos]
}

func (p *independentExprParser) next() independentExprToken {
	token := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return token
}

func (p *independentExprParser) match(op string) bool {
	if p.peek().kind == independentTokenOperator && p.peek().text == op {
		p.pos++
		return true
	}
	return false
}

func (p *independentExprParser) expect(op string) error {
	if !p.match(op) {
		return fmt.Errorf("expected %q, got %q", op, p.peek().text)
	}
	return nil
}

// parseValueExpression handles ternary branches. Conditions are evaluated
// before choosing a branch, so a request-dependent branch that is not selected
// still has to be parseable; unsupported identifiers therefore fail closed.
func (p *independentExprParser) parseValueExpression() (independentEvalValue, error) {
	condition, err := p.parseLogicalExpression()
	if err != nil {
		return independentEvalValue{}, err
	}
	if !p.match("?") {
		return condition, nil
	}
	if !condition.isBool {
		return independentEvalValue{}, fmt.Errorf("ternary condition is not boolean")
	}
	traceBeforeBranches := p.trace
	trueValue, err := p.parseValueExpression()
	if err != nil {
		return independentEvalValue{}, err
	}
	trueTrace := p.trace
	p.trace = traceBeforeBranches
	if err := p.expect(":"); err != nil {
		return independentEvalValue{}, err
	}
	falseValue, err := p.parseValueExpression()
	if err != nil {
		return independentEvalValue{}, err
	}
	falseTrace := p.trace
	if trueValue.isBool != falseValue.isBool || trueValue.isString != falseValue.isString {
		return independentEvalValue{}, fmt.Errorf("ternary branches have different value types")
	}
	// 两个分支都会被解析以证明语法完整，但只有被选中的分支可以贡献
	// tier()/fixed() 副作用；否则条件表达式会被误判为多档位计费。
	if condition.boolean {
		p.trace = trueTrace
		return trueValue, nil
	}
	p.trace = falseTrace
	return falseValue, nil
}

func (p *independentExprParser) parseLogicalExpression() (independentEvalValue, error) {
	left, err := p.parseComparisonExpression()
	if err != nil {
		return independentEvalValue{}, err
	}
	for p.peek().kind == independentTokenOperator && (p.peek().text == "||" || p.peek().text == "&&") {
		op := p.next().text
		right, err := p.parseComparisonExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if !left.isBool || !right.isBool {
			return independentEvalValue{}, fmt.Errorf("logical operator %q requires boolean operands", op)
		}
		if op == "&&" {
			left = independentEvalValue{isBool: true, boolean: left.boolean && right.boolean}
		} else {
			left = independentEvalValue{isBool: true, boolean: left.boolean || right.boolean}
		}
	}
	return left, nil
}

func (p *independentExprParser) parseComparisonExpression() (independentEvalValue, error) {
	left, err := p.parseAdditiveExpression()
	if err != nil {
		return independentEvalValue{}, err
	}
	operator := p.peek()
	if operator.kind != independentTokenOperator {
		return left, nil
	}
	switch operator.text {
	case "==", "!=", "<", "<=", ">", ">=":
	default:
		return left, nil
	}
	p.next()
	right, err := p.parseAdditiveExpression()
	if err != nil {
		return independentEvalValue{}, err
	}
	result, err := compareIndependentValues(left, right, operator.text)
	if err != nil {
		return independentEvalValue{}, err
	}
	return independentEvalValue{isBool: true, boolean: result}, nil
}

func compareIndependentValues(left, right independentEvalValue, op string) (bool, error) {
	if left.isString || right.isString {
		if !left.isString || !right.isString {
			return false, fmt.Errorf("cannot compare string with numeric value")
		}
		switch op {
		case "==":
			return left.text == right.text, nil
		case "!=":
			return left.text != right.text, nil
		default:
			return false, fmt.Errorf("unsupported string comparison %q", op)
		}
	}
	if left.isBool || right.isBool {
		if !left.isBool || !right.isBool {
			return false, fmt.Errorf("cannot compare boolean with numeric value")
		}
		switch op {
		case "==":
			return left.boolean == right.boolean, nil
		case "!=":
			return left.boolean != right.boolean, nil
		default:
			return false, fmt.Errorf("unsupported boolean comparison %q", op)
		}
	}
	cmp := left.number.Cmp(right.number)
	switch op {
	case "==":
		return cmp == 0, nil
	case "!=":
		return cmp != 0, nil
	case "<":
		return cmp < 0, nil
	case "<=":
		return cmp <= 0, nil
	case ">":
		return cmp > 0, nil
	case ">=":
		return cmp >= 0, nil
	default:
		return false, fmt.Errorf("unsupported comparison %q", op)
	}
}

func (p *independentExprParser) parseAdditiveExpression() (independentEvalValue, error) {
	left, err := p.parseMultiplicativeExpression()
	if err != nil {
		return independentEvalValue{}, err
	}
	for p.peek().kind == independentTokenOperator && (p.peek().text == "+" || p.peek().text == "-") {
		op := p.next().text
		right, err := p.parseMultiplicativeExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if err := requireIndependentNumber(left, right, op); err != nil {
			return independentEvalValue{}, err
		}
		if op == "+" {
			left = independentEvalValue{number: left.number.Add(right.number)}
		} else {
			left = independentEvalValue{number: left.number.Sub(right.number)}
		}
	}
	return left, nil
}

func (p *independentExprParser) parseMultiplicativeExpression() (independentEvalValue, error) {
	left, err := p.parseUnaryExpression()
	if err != nil {
		return independentEvalValue{}, err
	}
	for p.peek().kind == independentTokenOperator && (p.peek().text == "*" || p.peek().text == "/") {
		op := p.next().text
		right, err := p.parseUnaryExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if err := requireIndependentNumber(left, right, op); err != nil {
			return independentEvalValue{}, err
		}
		if op == "*" {
			left = independentEvalValue{number: left.number.Mul(right.number)}
		} else {
			if right.number.IsZero() {
				return independentEvalValue{}, fmt.Errorf("division by zero")
			}
			left = independentEvalValue{number: left.number.Div(right.number)}
		}
	}
	return left, nil
}

func requireIndependentNumber(left, right independentEvalValue, op string) error {
	if left.isBool || right.isBool || left.isString || right.isString {
		return fmt.Errorf("operator %q requires numeric operands", op)
	}
	return nil
}

func (p *independentExprParser) parseUnaryExpression() (independentEvalValue, error) {
	if p.peek().kind == independentTokenOperator && p.peek().text == "!" {
		p.next()
		value, err := p.parseUnaryExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if !value.isBool {
			return independentEvalValue{}, fmt.Errorf("operator ! requires boolean operand")
		}
		return independentEvalValue{isBool: true, boolean: !value.boolean}, nil
	}
	if p.peek().kind == independentTokenOperator && (p.peek().text == "-" || p.peek().text == "+") {
		op := p.next().text
		value, err := p.parseUnaryExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if value.isBool || value.isString {
			return independentEvalValue{}, fmt.Errorf("unary %q requires numeric operand", op)
		}
		if op == "-" {
			value.number = value.number.Neg()
		}
		return value, nil
	}
	return p.parsePrimaryExpression()
}

func (p *independentExprParser) parsePrimaryExpression() (independentEvalValue, error) {
	token := p.next()
	switch token.kind {
	case independentTokenNumber:
		return independentEvalValue{number: token.number}, nil
	case independentTokenString:
		return independentEvalValue{text: token.text, isString: true}, nil
	case independentTokenIdentifier:
		switch token.text {
		case "true":
			return independentEvalValue{isBool: true, boolean: true}, nil
		case "false":
			return independentEvalValue{isBool: true, boolean: false}, nil
		}
		if p.peek().kind == independentTokenOperator && p.peek().text == "(" {
			return p.parseFunction(token.text)
		}
		number, ok := p.ctx.vars[token.text]
		if !ok {
			return independentEvalValue{}, fmt.Errorf("unsupported identifier %q", token.text)
		}
		return independentEvalValue{number: number}, nil
	case independentTokenOperator:
		if token.text != "(" {
			return independentEvalValue{}, fmt.Errorf("unexpected operator %q", token.text)
		}
		value, err := p.parseValueExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if err := p.expect(")"); err != nil {
			return independentEvalValue{}, err
		}
		return value, nil
	default:
		return independentEvalValue{}, fmt.Errorf("unexpected token %q", token.text)
	}
}

func (p *independentExprParser) parseFunction(name string) (independentEvalValue, error) {
	if err := p.expect("("); err != nil {
		return independentEvalValue{}, err
	}
	switch name {
	case "tier":
		nameToken := p.next()
		if nameToken.kind != independentTokenString {
			return independentEvalValue{}, fmt.Errorf("tier() name must be a string literal")
		}
		if err := p.expect(","); err != nil {
			return independentEvalValue{}, err
		}
		value, err := p.parseValueExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if err := p.expect(")"); err != nil {
			return independentEvalValue{}, err
		}
		if value.isBool || value.isString {
			return independentEvalValue{}, fmt.Errorf("tier() value must be numeric")
		}
		p.trace.tierCount++
		p.trace.tierName = nameToken.text
		return value, nil
	case "fixed":
		value, err := p.parseValueExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if err := p.expect(")"); err != nil {
			return independentEvalValue{}, err
		}
		if value.isBool || value.isString {
			return independentEvalValue{}, fmt.Errorf("fixed() value must be numeric")
		}
		p.trace.fixedSeen = true
		return value, nil
	case "u":
		keyToken := p.next()
		if keyToken.kind != independentTokenString {
			return independentEvalValue{}, fmt.Errorf("u() key must be a string literal")
		}
		if err := p.expect(")"); err != nil {
			return independentEvalValue{}, err
		}
		return independentUsageValue(p.ctx.usage, keyToken.text)
	case "max", "min", "abs", "ceil", "floor":
		values := make([]decimal.Decimal, 0, 2)
		for {
			value, err := p.parseValueExpression()
			if err != nil {
				return independentEvalValue{}, err
			}
			if value.isBool || value.isString {
				return independentEvalValue{}, fmt.Errorf("%s() requires numeric operands", name)
			}
			values = append(values, value.number)
			if !p.match(",") {
				break
			}
		}
		if err := p.expect(")"); err != nil {
			return independentEvalValue{}, err
		}
		if len(values) == 0 {
			return independentEvalValue{}, fmt.Errorf("%s() requires at least one operand", name)
		}
		result := values[0]
		switch name {
		case "max", "min":
			for _, value := range values[1:] {
				if (name == "max" && value.GreaterThan(result)) || (name == "min" && value.LessThan(result)) {
					result = value
				}
			}
		case "abs":
			result = result.Abs()
		case "ceil":
			result = result.Ceil()
		case "floor":
			result = result.Floor()
		}
		return independentEvalValue{number: result}, nil
	case "lower":
		value, err := p.parseValueExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if err := p.expect(")"); err != nil {
			return independentEvalValue{}, err
		}
		if !value.isString {
			return independentEvalValue{}, fmt.Errorf("lower() requires a string operand")
		}
		return independentEvalValue{text: strings.ToLower(value.text), isString: true}, nil
	case "has":
		source, err := p.parseValueExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if err := p.expect(","); err != nil {
			return independentEvalValue{}, err
		}
		substring, err := p.parseValueExpression()
		if err != nil {
			return independentEvalValue{}, err
		}
		if err := p.expect(")"); err != nil {
			return independentEvalValue{}, err
		}
		if !source.isString || !substring.isString {
			return independentEvalValue{}, fmt.Errorf("has() requires string operands")
		}
		return independentEvalValue{isBool: true, boolean: strings.Contains(source.text, substring.text)}, nil
	default:
		return independentEvalValue{}, fmt.Errorf("unsupported function %q", name)
	}
}

func independentUsageValue(usage map[string]any, key string) (independentEvalValue, error) {
	raw, ok := usage[strings.TrimSpace(key)]
	if !ok || raw == nil {
		return independentEvalValue{}, fmt.Errorf("frozen usage has no %q dimension", key)
	}
	switch value := raw.(type) {
	case string:
		return independentEvalValue{text: value, isString: true}, nil
	case bool:
		return independentEvalValue{isBool: true, boolean: value}, nil
	default:
		number, ok := independentNumberFromAny(raw)
		if !ok {
			return independentEvalValue{}, fmt.Errorf("frozen usage dimension %q is not independently readable", key)
		}
		return independentEvalValue{number: number}, nil
	}
}
