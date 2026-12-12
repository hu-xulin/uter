package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/i18n"
	"github.com/uter-ai/uter/model"
)

// ChannelPricingScheduleError carries an i18n key for a schedule validation
// failure. Returning a raw English string here showed English to every
// non-English dashboard (zh-CN/zh-TW/fr/ru/ja/vi), so the controller now
// translates the key before responding.
type ChannelPricingScheduleError struct {
	Key string
}

func (e *ChannelPricingScheduleError) Error() string { return e.Key }

// IsChannelPricingScheduleError reports whether err is a schedule validation
// failure that must be translated rather than echoed.
func IsChannelPricingScheduleError(err error) (*ChannelPricingScheduleError, bool) {
	var target *ChannelPricingScheduleError
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}

func scheduleValidationError(key string) error {
	return &ChannelPricingScheduleError{Key: key}
}

// scheduleRuleValidationError maps a validateBatchRule failure onto the i18n
// key the operator should see. The batch API keeps returning the machine-
// readable RULE_* form; only the schedule panel is translated.
func scheduleRuleValidationError(err error) error {
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), RuleReasonModeUnsupported) {
		return scheduleValidationError(i18n.MsgChannelPricingScheduleRuleModeUnsupported)
	}
	return scheduleValidationError(i18n.MsgChannelPricingScheduleRuleValueInvalid)
}

const (
	// BatchPricingBasisOfficial is ①官网官方价: the authoritative vendor
	// official price injected from the independent reference chain (Tiers).
	BatchPricingBasisOfficial = "official"
	// BatchPricingBasisUterOfficial is ②优特官方价: the raw first-tier
	// coefficient of billing_expr (CardOriginalPrice), without the group
	// multiplier, recharge cost rate or USD conversion. Only branded Uter
	// channels write this field; legacy rows fail closed.
	BatchPricingBasisUterOfficial = "uter_official"
	BatchPricingBasisChannel      = "channel"
	// BatchPricingBasisChannelOriginal uses ③渠道原价: the raw first-tier
	// coefficient converted by recharge cost rate and USD rate, without the
	// group multiplier used by ④渠道售价.
	BatchPricingBasisChannelOriginal = "channel_original"
	// BatchPricingBasisCurrent rebases on the channel's current sale price
	// (InternalPricing), not on any upstream quote.
	BatchPricingBasisCurrent = "current"
)

// isValidBatchPricingBasis is the single source of truth for the five
// user-visible price bases. Every validation site must call it so a new basis
// cannot be accepted by one path and rejected by another.
func isValidBatchPricingBasis(basis string) bool {
	switch basis {
	case BatchPricingBasisOfficial, BatchPricingBasisUterOfficial,
		BatchPricingBasisChannel, BatchPricingBasisChannelOriginal,
		BatchPricingBasisCurrent:
		return true
	default:
		return false
	}
}

const (
	BatchPricingModeDiscount = "discount" // value 0.6 -> base * 0.6
	BatchPricingModeMarkup   = "markup"   // value 0.1 -> base * (1 + 0.1)
	// BatchPricingModeDiscountPlus adds percentage points of the official price
	// on top of the channel price: value 0.1 with official 10 and channel 6
	// (a 0.6 quote) sells at 7, i.e. the 0.7 discount. It needs both prices, so
	// the selected basis only filters which models are reachable, never which
	// amount the rule starts from.
	BatchPricingModeDiscountPlus = "discount_plus" // value 0.1 -> channel + official * 0.1
	BatchPricingModeMultiply     = "multiply"      // value 0.8 -> base * 0.8
	BatchPricingModeAdd          = "add"           // value 0.5 -> base + 0.5
	BatchPricingModeFixed        = "fixed"         // value 2.5 -> 2.5
	BatchPricingModeNone         = "none"          // keep the base price

	BatchProtectionModeStrict   = "strict"   // any violation blocks the whole batch
	BatchProtectionModePartial  = "partial"  // skip the violating model, apply the rest
	BatchProtectionModeApproval = "approval" // apply with a recorded approval note
)

// 规则阻断原因码。预览响应、正式执行响应、自动同步日志与审核记录共用
// 同一组码，保证调用方不会把规则冲突误当成普通的价格缺失。
const (
	RuleReasonSelectorDuplicate     = "RULE_SELECTOR_DUPLICATE"
	RuleReasonSelectorAmbiguous     = "RULE_SELECTOR_AMBIGUOUS"
	RuleReasonValueInvalid          = "RULE_VALUE_INVALID"
	RuleReasonModeUnsupported       = "RULE_MODE_UNSUPPORTED"
	RuleReasonDimensionInvalid      = "RULE_DIMENSION_INVALID"
	RuleReasonSnapshotChanged       = "RULE_SNAPSHOT_CHANGED"
	RuleReasonScopeEmpty            = "RULE_SCOPE_EMPTY"
	RuleReasonScopeMismatch         = "RULE_SCOPE_MISMATCH"
	RuleReasonBasePriceMissing      = "RULE_BASE_PRICE_MISSING"
	RuleReasonPriceDimensionMissing = "RULE_PRICE_DIMENSION_MISSING"
	RuleReasonManualPriceProtected  = "RULE_MANUAL_PRICE_PROTECTED"
	RuleReasonVersionConflict       = "RULE_VERSION_CONFLICT"
)

func ruleReason(code, detail string) string {
	return code + ": " + detail
}

// BatchPricingItem is one previewed/written internal price.
type BatchPricingItem struct {
	ModelName                   string   `json:"model_name"`
	Provider                    string   `json:"provider,omitempty"`
	Region                      string   `json:"region,omitempty"`
	DeploymentId                string   `json:"deployment_id,omitempty"`
	ConditionKey                string   `json:"condition_key,omitempty"`
	UpstreamGroup               string   `json:"upstream_group,omitempty"`
	Mode                        string   `json:"mode"`
	InputUSD                    *float64 `json:"input_per_million_usd,omitempty"`
	OutputUSD                   *float64 `json:"output_per_million_usd,omitempty"`
	AudioInputUSD               *float64 `json:"audio_input_per_million_usd,omitempty"`
	AudioOutputUSD              *float64 `json:"audio_output_per_million_usd,omitempty"`
	CacheUSD                    *float64 `json:"cache_per_million_usd,omitempty"`
	CacheWriteUSD               *float64 `json:"create_cache_per_million_usd,omitempty"`
	ImageInputUSD               *float64 `json:"image_input_per_million_usd,omitempty"`
	ThinkingInputUSD            *float64 `json:"thinking_input_per_million_usd,omitempty"`
	ThinkingOutputUSD           *float64 `json:"thinking_output_per_million_usd,omitempty"`
	ThinkingCacheUSD            *float64 `json:"thinking_cache_per_million_usd,omitempty"`
	ThinkingCreateCacheUSD      *float64 `json:"thinking_create_cache_per_million_usd,omitempty"`
	ThinkingImageInputUSD       *float64 `json:"thinking_image_input_per_million_usd,omitempty"`
	MultiInputOutputUSD         *float64 `json:"multi_input_output_per_million_usd,omitempty"`
	ThinkingMultiInputOutputUSD *float64 `json:"thinking_multi_input_output_per_million_usd,omitempty"`
	PerCallUSD                  *float64 `json:"per_call_usd,omitempty"`
	PerSecondUSD                *float64 `json:"per_second_usd,omitempty"`
	PerMinuteUSD                *float64 `json:"per_minute_usd,omitempty"`
	// Version is the price row version the preview calculated from. Send it
	// back with the apply request so a changed row cannot be mixed into the
	// confirmed result.
	Version string `json:"version,omitempty"`

	// Margin fields compare the new sale price with the upstream purchase
	// price and with the sale price before this rule. They use the model's
	// primary unit: input per 1M tokens, per call, or per second. Nil means
	// the comparison input is unavailable (for example no purchase price on a
	// provider that only publishes list prices).
	PurchaseUSD   *float64 `json:"purchase_usd,omitempty"`
	PreviousUSD   *float64 `json:"previous_usd,omitempty"`
	ChangePercent *float64 `json:"change_percent,omitempty"`
	MarginUSD     *float64 `json:"margin_usd,omitempty"`
	MarginRate    *float64 `json:"margin_rate,omitempty"`
	// DimensionMargins checks every priced dimension, not just the primary
	// one, so an input margin cannot hide a cache loss.
	DimensionMargins []BatchDimensionMargin `json:"dimension_margins,omitempty"`
	// MarginVerified is false when a sold dimension has no purchase price to
	// compare against; the UI must not present that as verified.
	MarginVerified bool `json:"margin_verified"`
	// CostVerified is true only when the comparison used an operator-confirmed
	// contract cost. A public upstream quote is an estimate and leaves it false.
	CostVerified    bool   `json:"cost_verified"`
	CostSource      string `json:"cost_source,omitempty"`
	ProtectionState string `json:"protection_state,omitempty"`
	// Tiers echoes the tiered sale prices this rule produced.
	Tiers []BatchPricingTier `json:"tiers,omitempty"`
	// BillingExpr is the scaled rule produced for a model priced by an
	// executable upstream expression. The preview shows it instead of a flat
	// amount because the rule carries image/audio/cache dimensions that a
	// single number cannot represent.
	BillingExpr string `json:"billing_expr,omitempty"`
}

// BatchPricingTier is one tiered sale-price preview row.
type BatchPricingTier struct {
	RangeName                   string   `json:"range_name"`
	TimeBand                    string   `json:"time_band,omitempty"`
	MinInputTokens              int64    `json:"min_input_tokens,omitempty"`
	MaxInputTokens              int64    `json:"max_input_tokens,omitempty"`
	InputUSD                    *float64 `json:"input_per_million_usd,omitempty"`
	OutputUSD                   *float64 `json:"output_per_million_usd,omitempty"`
	CacheUSD                    *float64 `json:"cache_per_million_usd,omitempty"`
	CacheWriteUSD               *float64 `json:"create_cache_per_million_usd,omitempty"`
	AudioInputUSD               *float64 `json:"audio_input_per_million_usd,omitempty"`
	AudioOutputUSD              *float64 `json:"audio_output_per_million_usd,omitempty"`
	ImageInputUSD               *float64 `json:"image_input_per_million_usd,omitempty"`
	ThinkingInputUSD            *float64 `json:"thinking_input_per_million_usd,omitempty"`
	ThinkingOutputUSD           *float64 `json:"thinking_output_per_million_usd,omitempty"`
	ThinkingCacheUSD            *float64 `json:"thinking_cache_per_million_usd,omitempty"`
	ThinkingCreateCacheUSD      *float64 `json:"thinking_create_cache_per_million_usd,omitempty"`
	ThinkingImageInputUSD       *float64 `json:"thinking_image_input_per_million_usd,omitempty"`
	MultiInputOutputUSD         *float64 `json:"multi_input_output_per_million_usd,omitempty"`
	ThinkingMultiInputOutputUSD *float64 `json:"thinking_multi_input_output_per_million_usd,omitempty"`
	Unit                        string   `json:"unit"`
	// §8.10.2 档位规则可解释性：这一档命中了哪条规则、用什么模式与倍率。
	MatchedRuleSelector string             `json:"matched_rule_selector,omitempty"`
	RuleMode            string             `json:"rule_mode,omitempty"`
	RuleValue           *float64           `json:"rule_value,omitempty"`
	DimensionValues     map[string]float64 `json:"dimension_values,omitempty"`
}

// BatchDimensionMargin is the cost check for one billable dimension.
type BatchDimensionMargin struct {
	Dimension   string   `json:"dimension"`
	PurchaseUSD *float64 `json:"purchase_usd,omitempty"`
	SaleUSD     *float64 `json:"sale_usd,omitempty"`
	MarginUSD   *float64 `json:"margin_usd,omitempty"`
	MarginRate  *float64 `json:"margin_rate,omitempty"`
	Issue       string   `json:"issue,omitempty"`
}

// BatchPricingSkipped explains why a model was not priced.
type BatchPricingSkipped struct {
	ModelName string `json:"model_name"`
	// Identity is the full model|provider|region|deployment key when the skip
	// is about one specific identity, so a multi-identity model stays traceable.
	Identity string `json:"identity,omitempty"`
	Reason   string `json:"reason"`
	// Failure marks a row that should have been written but could not be
	// (version conflict or write error). Expected skips — hand-edited prices,
	// unsupported rules, absent reference prices — stay false so a normal
	// no-op is never mistaken for a failed sync.
	Failure bool `json:"failure,omitempty"`
}

// BatchPricingResult is the preview/apply outcome.
type BatchPricingResult struct {
	Basis   string                `json:"basis"`
	Mode    string                `json:"mode"`
	Value   float64               `json:"value"`
	DryRun  bool                  `json:"dry_run"`
	Updated int                   `json:"updated"`
	Items   []BatchPricingItem    `json:"items"`
	Skipped []BatchPricingSkipped `json:"skipped"`
	// Conflicts lists models whose row changed between preview and apply.
	Conflicts []string `json:"conflicts,omitempty"`
	// Dimensions echoes the rule's targeted dimensions; empty means all.
	Dimensions []string `json:"dimensions,omitempty"`
	// Blocked counts models held back by the margin protection.
	Blocked int `json:"blocked"`
	// Protection echoes strict/partial/approval.
	Protection string `json:"protection,omitempty"`
	// RuleHash identifies the exact rule configuration this result was
	// computed from. The apply request must echo it in ExpectedRuleHash.
	RuleHash string `json:"rule_hash,omitempty"`
	// Activated reports that a repaired PENDING Uter-API channel passed the
	// billable gate again and was atomically enabled by this apply. It is false
	// for previews, non-Uter-API channels and channels that are already active.
	Activated bool `json:"activated,omitempty"`
	// ActivationError keeps a failed activation audit-visible without rolling
	// back the already-committed price rows: the channel stays PENDING.
	ActivationError string `json:"activation_error,omitempty"`
}

// BatchPricingRuleSnapshot is the preview-to-apply rule identity.
type BatchPricingRuleSnapshot struct {
	ChannelID int    `json:"channel_id"`
	RuleHash  string `json:"rule_hash"`
}

type batchPendingWrite struct {
	row             model.ChannelModelPricing
	identity        model.ChannelPricingIdentity
	internal        model.ChannelInternalPricing
	oldPricing      *model.ChannelInternalPricing
	expectedVersion string
	item            BatchPricingItem
	approved        bool
}

type batchBaseTier struct {
	name                        string
	timeBand                    string
	minInput                    int64
	maxInput                    int64
	inputUSD                    *float64
	outputUSD                   *float64
	cacheUSD                    *float64
	cacheWriteUSD               *float64
	audioInputUSD               *float64
	audioOutputUSD              *float64
	imageInputUSD               *float64
	thinkingInputUSD            *float64
	thinkingOutputUSD           *float64
	thinkingCacheUSD            *float64
	thinkingCreateCacheUSD      *float64
	thinkingImageInputUSD       *float64
	multiInputOutputUSD         *float64
	thinkingMultiInputOutputUSD *float64
	unit                        string
}

type batchBasePrice struct {
	mode                        string
	tiers                       []batchBaseTier
	inputUSD                    *float64
	outputUSD                   *float64
	cacheUSD                    *float64
	cacheWriteUSD               *float64
	audioInputUSD               *float64
	audioOutputUSD              *float64
	imageInputUSD               *float64
	thinkingInputUSD            *float64
	thinkingOutputUSD           *float64
	thinkingCacheUSD            *float64
	thinkingCreateCacheUSD      *float64
	thinkingImageInputUSD       *float64
	multiInputOutputUSD         *float64
	thinkingMultiInputOutputUSD *float64
	perCallUSD                  *float64
	perSecondUSD                *float64
	perMinuteUSD                *float64
	// expr carries the complete upstream billing expression when a model is
	// priced by an executable rule rather than a flat amount. A multiplicative
	// rule scales its coefficients so every dimension (image, audio, cache)
	// stays priced exactly like the upstream instead of being flattened.
	expr string
}

// batchExpressionFactor maps a multiplicative rule onto a single factor that
// scales every coefficient of a billing expression. Additive and fixed rules
// change the total, not each coefficient, so they cannot be applied to an
// expression and report ok=false.
func batchExpressionFactor(mode string, value float64) (float64, bool) {
	switch mode {
	case BatchPricingModeDiscount, BatchPricingModeMultiply:
		if value <= 0 {
			return 0, false
		}
		return value, true
	case BatchPricingModeMarkup:
		if value < 0 {
			return 0, false
		}
		return 1 + value, true
	case BatchPricingModeNone:
		return 1, true
	default:
		return 0, false
	}
}

// discount_plus is NOT a shared formula. Every Uter channel owns one isolated
// implementation selected only by the price row's provider identity:
//
//	优特-Router   : Dreamrouter 口径，分母来自上游 DiscountRatio。
//	优特-API      : xxapi.ai 口径，分母来自本渠道真实渠道折扣。
//	优特-Claude   : xxapi.ai 口径，分母来自本渠道真实渠道折扣。
//	优特-GPT      : xxapi.ai 口径，分母来自本渠道真实渠道折扣。
//	优特-Bailian  : 独立计价体系，不走 discount_plus 表达式规则。
//
// 未知 provider 一律 fail-closed；不存在“通用兜底公式”。
func batchDiscountPlusExpressionFactor(row model.ChannelModelPricing, value float64) (float64, bool) {
	switch strings.ToLower(strings.TrimSpace(row.Provider)) {
	case "uterroute":
		return batchDiscountPlusExpressionFactorForUterRoute(row, value)
	case UterAPIProviderID:
		return batchDiscountPlusExpressionFactorForUterAPI(row, value)
	case UterClaudeProviderID:
		return batchDiscountPlusExpressionFactorForUterClaude(row, value)
	case UterGPTProviderID:
		return batchDiscountPlusExpressionFactorForUterGPT(row, value)
	case UterBailianProviderID:
		return 0, false
	default:
		return 0, false
	}
}

// batchDiscountPlusExpressionFactorForUterRoute is the isolated Dreamrouter
// rule for 优特-Router (1002). It must keep using the upstream group ratio and
// must never read another channel's converted quote.
func batchDiscountPlusExpressionFactorForUterRoute(row model.ChannelModelPricing, value float64) (float64, bool) {
	var official model.ChannelOfficialPricing
	if strings.TrimSpace(row.NormalizedPricing) == "" ||
		common.UnmarshalJsonStr(row.NormalizedPricing, &official) != nil {
		return 0, false
	}
	if official.DiscountRatio == nil || *official.DiscountRatio <= 0 ||
		math.IsNaN(*official.DiscountRatio) || math.IsInf(*official.DiscountRatio, 0) {
		return 0, false
	}
	factor := (*official.DiscountRatio + value) / *official.DiscountRatio
	if factor < 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return 0, false
	}
	return factor, true
}

// batchDiscountPlusExpressionFactorForUterAPI is the isolated 优特-API rule.
func batchDiscountPlusExpressionFactorForUterAPI(row model.ChannelModelPricing, value float64) (float64, bool) {
	var official model.ChannelOfficialPricing
	if strings.TrimSpace(row.NormalizedPricing) == "" ||
		common.UnmarshalJsonStr(row.NormalizedPricing, &official) != nil {
		return 0, false
	}
	discount, ok := realChannelExprFactorForUterAPI(official.BillingExpr, official)
	if !ok || discount <= 0 || math.IsNaN(discount) || math.IsInf(discount, 0) {
		return 0, false
	}
	factor := (discount + value) / discount
	if factor < 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return 0, false
	}
	return factor, true
}

// batchDiscountPlusExpressionFactorForUterClaude is the isolated 优特-Claude rule.
func batchDiscountPlusExpressionFactorForUterClaude(row model.ChannelModelPricing, value float64) (float64, bool) {
	var official model.ChannelOfficialPricing
	if strings.TrimSpace(row.NormalizedPricing) == "" ||
		common.UnmarshalJsonStr(row.NormalizedPricing, &official) != nil {
		return 0, false
	}
	discount, ok := realChannelExprFactorForUterClaude(official.BillingExpr, official)
	if !ok || discount <= 0 || math.IsNaN(discount) || math.IsInf(discount, 0) {
		return 0, false
	}
	factor := (discount + value) / discount
	if factor < 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return 0, false
	}
	return factor, true
}

// batchDiscountPlusExpressionFactorForUterGPT is the isolated 优特-GPT rule.
func batchDiscountPlusExpressionFactorForUterGPT(row model.ChannelModelPricing, value float64) (float64, bool) {
	var official model.ChannelOfficialPricing
	if strings.TrimSpace(row.NormalizedPricing) == "" ||
		common.UnmarshalJsonStr(row.NormalizedPricing, &official) != nil {
		return 0, false
	}
	discount, ok := realChannelExprFactorForUterGPT(official.BillingExpr, official)
	if !ok || discount <= 0 || math.IsNaN(discount) || math.IsInf(discount, 0) {
		return 0, false
	}
	factor := (discount + value) / discount
	if factor < 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return 0, false
	}
	return factor, true
}

// dimensionValue returns the amount this base carries for one rule dimension.
func (b batchBasePrice) dimensionValue(dimension string) *float64 {
	switch dimension {
	case "input":
		return b.inputUSD
	case "output":
		return b.outputUSD
	case "cache_read":
		return b.cacheUSD
	case "cache_write":
		return b.cacheWriteUSD
	case "audio_input":
		return b.audioInputUSD
	case "audio_output":
		return b.audioOutputUSD
	case "image_input":
		return b.imageInputUSD
	case "thinking_input":
		return b.thinkingInputUSD
	case "thinking_output":
		return b.thinkingOutputUSD
	case "thinking_cache":
		return b.thinkingCacheUSD
	case "thinking_create_cache":
		return b.thinkingCreateCacheUSD
	case "thinking_image_input":
		return b.thinkingImageInputUSD
	case "multi_input_output":
		return b.multiInputOutputUSD
	case "thinking_multi_input_output":
		return b.thinkingMultiInputOutputUSD
	case "per_call":
		return b.perCallUSD
	case "per_second":
		return b.perSecondUSD
	case "per_minute":
		return b.perMinuteUSD
	}
	return nil
}

// ApplyChannelBatchPricing applies one multiplier to a channel's model prices.
// The official basis uses absolute official prices only. The channel basis may
// use UterRoute's ratio-only quote, converted with Uter's ratio convention
// (ratio 1 = 2 USD / 1M tokens); it is never labelled as an official price.
// BatchTierRule overrides the batch rule for a matching price tier. An empty
// RangeName and TimeBand match every tier. Rules are selected by selector
// specificity (both conditions > one condition > none), never by array order;
// two rules with equal specificity matching the same tier are a conflict and
// block the batch instead of silently picking one.
type BatchTierRule struct {
	RangeName string  `json:"range_name,omitempty"`
	TimeBand  string  `json:"time_band,omitempty"`
	Mode      string  `json:"mode"`
	Value     float64 `json:"value"`
	// DimensionValues 是方案 §6.4 要求的逐维度倍率覆盖。缺省时该档位沿用
	// Value；显式声明的维度使用自己的倍率，禁止把 Input 倍率套用到
	// Output/Cache。历史配置没有该字段，行为与改动前完全一致。
	DimensionValues map[string]float64 `json:"dimension_values,omitempty"`
}

// batchTierRuleSpecificity 返回选择器具体度：双条件 2、单条件 1、通用 0。
// 具体度决定优先级，不受规则在 JSON 数组中的排列顺序影响。
func batchTierRuleSpecificity(rule BatchTierRule) int {
	specificity := 0
	if strings.TrimSpace(rule.RangeName) != "" {
		specificity++
	}
	if strings.TrimSpace(rule.TimeBand) != "" {
		specificity++
	}
	return specificity
}

// selectBatchTierRule 为指定档位选出唯一生效的档位规则。
// 双条件精确规则优先于单条件规则，单条件规则优先于空条件通用规则；
// 同一具体度出现多条命中规则时返回冲突错误，绝不用数组顺序猜测。
func selectBatchTierRule(
	rules []BatchTierRule,
	rangeName string,
	timeBand string,
) (*BatchTierRule, error) {
	rangeName = strings.TrimSpace(rangeName)
	timeBand = strings.TrimSpace(timeBand)

	bestSpecificity := -1
	var selected *BatchTierRule

	for i := range rules {
		rule := rules[i]
		rule.RangeName = strings.TrimSpace(rule.RangeName)
		rule.TimeBand = strings.TrimSpace(rule.TimeBand)

		if rule.RangeName != "" && !strings.EqualFold(rule.RangeName, rangeName) {
			continue
		}
		if rule.TimeBand != "" && !strings.EqualFold(rule.TimeBand, timeBand) {
			continue
		}

		specificity := batchTierRuleSpecificity(rule)
		if specificity > bestSpecificity {
			selected = &rules[i]
			bestSpecificity = specificity
			continue
		}
		if specificity == bestSpecificity {
			return nil, fmt.Errorf(
				"%s: ambiguous tier pricing rules for range %q and time band %q",
				RuleReasonSelectorAmbiguous,
				rangeName,
				timeBand,
			)
		}
	}

	return selected, nil
}

// matchedRuleSelector 生成可读的档位规则选择器说明，供预览展示"为什么这个
// 档位得到这个价格"。未命中规则时明确标记为 base。
func matchedRuleSelector(rule *BatchTierRule) string {
	if rule == nil {
		return "base"
	}
	parts := make([]string, 0, 2)
	if rangeName := strings.TrimSpace(rule.RangeName); rangeName != "" {
		parts = append(parts, "range="+rangeName)
	}
	if timeBand := strings.TrimSpace(rule.TimeBand); timeBand != "" {
		parts = append(parts, "time_band="+timeBand)
	}
	if len(parts) == 0 {
		return "global"
	}
	return strings.Join(parts, " ")
}

// validateBatchTierRuleSelectors 在任何价格写入之前拒绝规范化后重复的
// 选择器。大小写和前后空格差异不得形成两条实际指向同一档位的规则。
func validateBatchTierRuleSelectors(rules []BatchTierRule) error {
	seen := make(map[string]struct{}, len(rules))

	for i, rule := range rules {
		rangeName := strings.ToLower(strings.TrimSpace(rule.RangeName))
		timeBand := strings.ToLower(strings.TrimSpace(rule.TimeBand))
		key := rangeName + "\x00" + timeBand

		if _, exists := seen[key]; exists {
			return fmt.Errorf(
				"%s: duplicate tier rule selector at index %d: range=%q time_band=%q",
				RuleReasonSelectorDuplicate,
				i,
				rangeName,
				timeBand,
			)
		}
		seen[key] = struct{}{}
	}

	return nil
}

// sortedUniqueStrings 规范化配置列表：去空白、去重、排序，使规则指纹不依赖
// 数组顺序或重复项。
func sortedUniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	slices.Sort(out)
	return out
}

// canonicalBatchTierRules 按规范化 Selector 排序档位规则，使同一规则集合
// 的指纹不随 JSON 数组顺序变化。
func canonicalBatchTierRules(rules []BatchTierRule) []BatchTierRule {
	if len(rules) == 0 {
		return nil
	}
	out := make([]BatchTierRule, 0, len(rules))
	for _, rule := range rules {
		out = append(out, BatchTierRule{
			RangeName:       strings.ToLower(strings.TrimSpace(rule.RangeName)),
			TimeBand:        strings.ToLower(strings.TrimSpace(rule.TimeBand)),
			Mode:            strings.TrimSpace(rule.Mode),
			Value:           rule.Value,
			DimensionValues: rule.DimensionValues,
		})
	}
	slices.SortFunc(out, func(a, b BatchTierRule) int {
		if c := strings.Compare(a.RangeName, b.RangeName); c != 0 {
			return c
		}
		return strings.Compare(a.TimeBand, b.TimeBand)
	})
	return out
}

// batchPricingRuleFingerprint 计算规则配置的规范化 SHA-256 指纹。它只用于
// 证明预览与正式执行使用的是同一份规则快照，不建立平行规则存储。
func batchPricingRuleFingerprint(channelID int, options BatchPricingOptions) (string, error) {
	canonical := struct {
		ChannelID       int
		Basis           string
		BasePriceKind   string
		Mode            string
		Value           float64
		Models          []string
		ModelPrefixes   []string
		ModelCategories []string
		Providers       []string
		Regions         []string
		Deployments     []string
		PricingSources  []string
		Modes           []string
		Dimensions      []string
		DimensionValues map[string]float64
		RatioLayers     model.RatioLayers
		TierRules       []BatchTierRule
		OverwriteManual bool
		MinMarginRate   *float64
		ProtectionMode  string
		ApprovalNote    string
	}{
		ChannelID:       channelID,
		Basis:           strings.TrimSpace(options.Basis),
		BasePriceKind:   strings.TrimSpace(options.BasePriceKind),
		Mode:            strings.TrimSpace(options.Mode),
		Value:           options.Value,
		Models:          sortedUniqueStrings(options.Models),
		ModelPrefixes:   sortedUniqueStrings(options.ModelPrefixes),
		ModelCategories: sortedUniqueStrings(options.ModelCategories),
		Providers:       sortedUniqueStrings(options.Providers),
		Regions:         sortedUniqueStrings(options.Regions),
		Deployments:     sortedUniqueStrings(options.Deployments),
		PricingSources:  sortedUniqueStrings(options.PricingSources),
		Modes:           sortedUniqueStrings(options.Modes),
		Dimensions:      sortedUniqueStrings(options.Dimensions),
		DimensionValues: options.DimensionValues,
		RatioLayers:     options.RatioLayers,
		TierRules:       canonicalBatchTierRules(options.TierRules),
		OverwriteManual: options.OverwriteManual,
		MinMarginRate:   options.MinMarginRate,
		ProtectionMode:  strings.TrimSpace(options.ProtectionMode),
		ApprovalNote:    strings.TrimSpace(options.ApprovalNote),
	}
	encoded, err := common.Marshal(canonical)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

// BatchPricingOptions selects the models and rule for one batch operation.
// ModelPrefixes supports series-level rules such as "gpt-" or "claude-".
type BatchPricingOptions struct {
	Models          []string
	ModelPrefixes   []string
	ModelCategories []string
	// Identity filters narrow the batch to exact price records. A model can
	// have several rows in one channel (region / deployment), so a name alone
	// cannot express "only cn-beijing / deploy-1"; these filters can.
	Providers      []string
	Regions        []string
	Deployments    []string
	PricingSources []string
	Modes          []string
	Basis          string
	// BasePriceKind 是方案 §6.2 的显式基准声明。历史/前端配置为空，此时
	// 由 resolveDeclaredBasePriceKind 从 Basis 走 LegacyBasisToBaseKind 等价
	// 映射；运营显式填写后按 ValidateBaseDeclaration fail-closed 校验。
	BasePriceKind string
	Mode          string
	Value         float64
	// RatioLayers 是方案 §4.3 四层倍率的已解析声明。它不替代 Value 参与金额
	// 计算，而是让自动同步和审计能证明每一层来自哪个字段、没有跨层复用。
	RatioLayers model.RatioLayers
	// DimensionValues 是方案 §6.4 要求的逐维度倍率覆盖。缺省时该维度沿用
	// Value；显式声明的维度使用自己的倍率，禁止把 Input 倍率套用到
	// Output/Cache。历史配置没有该字段，行为与改动前完全一致。
	DimensionValues map[string]float64
	DryRun          bool
	// OverwriteManual lets a batch rule replace a hand-edited model price.
	// The default keeps the single-model rule as the highest priority.
	OverwriteManual bool
	// ExpectedVersions maps model name to the PricingVersion returned by the
	// preview. An apply whose row version differs is reported as a conflict
	// instead of writing a price computed from stale inputs.
	ExpectedVersions map[string]string
	// ExpectedRuleHash is the rule fingerprint returned by the preview. An
	// apply carrying a different fingerprint is rejected before any price is
	// written: a changed rule needs a fresh preview.
	ExpectedRuleHash string
	// ScopeReason carries the fail-closed reason when a scheduled rule has no
	// eligible models or an invalid scope, so automatic sync logs can name the
	// exact reason instead of a generic no-op.
	ScopeReason string
	// Dimensions limits the rule to the named price dimensions: input, output,
	// cache_read, cache_write, per_call, per_second, per_minute. Empty means
	// every dimension the model actually has.
	Dimensions []string
	// MinMarginRate is the lowest allowed (sale - purchase) / sale per
	// dimension. Nil disables the check.
	MinMarginRate *float64
	// TierRules override the batch rule for individual price tiers, matched by
	// range name and/or time band. A long-context band can therefore receive a
	// different multiplier from the base band in the same batch.
	TierRules []BatchTierRule
	// ProtectionMode selects strict (no writes), partial (skip the model) or
	// approval (write with ApprovalNote). Empty means partial.
	ProtectionMode string
	// ApprovalNote is required when ProtectionMode is approval and a rule
	// violates the margin floor.
	ApprovalNote string
}

// BatchPricingDimensions lists the dimensions a rule may target.
var BatchPricingDimensions = []string{
	"input", "output", "cache_read", "cache_write", "audio_input", "audio_output",
	"image_input", "thinking_input", "thinking_output", "thinking_cache",
	"thinking_create_cache", "thinking_image_input", "multi_input_output",
	"thinking_multi_input_output",
	"per_call", "per_second", "per_minute",
}

func ApplyChannelBatchPricing(
	channelID int,
	modelNames []string,
	basis string,
	mode string,
	value float64,
	dryRun bool,
) (*BatchPricingResult, error) {
	return ApplyChannelBatchPricingWithOptions(channelID, BatchPricingOptions{
		Models: modelNames, Basis: basis, Mode: mode, Value: value, DryRun: dryRun,
	})
}

func ApplyChannelBatchPricingWithOptions(
	channelID int,
	options BatchPricingOptions,
) (*BatchPricingResult, error) {
	basis := options.Basis
	mode := options.Mode
	value := options.Value
	dryRun := options.DryRun
	modelNames := options.Models
	if channelID <= 0 {
		return nil, errors.New("channel id is required")
	}
	basis = strings.TrimSpace(basis)
	if !isValidBatchPricingBasis(basis) {
		return nil, errors.New("basis must be official, uter_official, channel, channel_original or current")
	}
	if err := validateBatchRule(mode, value); err != nil {
		return nil, err
	}
	// §6.4：逐维度倍率必须独立声明且独立校验。未知维度名或非法数值一律
	// fail-closed，绝不静默退回全局倍率，否则「Input 倍率套用到 Output」
	// 会以缺省值的形式重新出现。
	if err := validateBatchDimensionValues(mode, options.DimensionValues); err != nil {
		return nil, err
	}
	if mode == BatchPricingModeDiscountPlus && basis == BatchPricingBasisCurrent {
		return nil, errors.New("discount plus rebases the channel price on the official price; choose the official or channel basis")
	}
	// §8.3：重复选择器必须在任何价格写入之前被拒绝；大小写/空白差异
	// 不得让两条规则指向同一档位。
	if err := validateBatchTierRuleSelectors(options.TierRules); err != nil {
		return nil, err
	}
	for _, rule := range options.TierRules {
		if rule.Mode == BatchPricingModeDiscountPlus {
			return nil, fmt.Errorf("tier rule %s/%s: discount plus is only supported as the channel rule", rule.RangeName, rule.TimeBand)
		}
		if err := validateBatchRule(rule.Mode, rule.Value); err != nil {
			return nil, fmt.Errorf("tier rule %s/%s: %w", rule.RangeName, rule.TimeBand, err)
		}
		if err := validateBatchDimensionValues(rule.Mode, rule.DimensionValues); err != nil {
			return nil, fmt.Errorf("tier rule %s/%s: %w", rule.RangeName, rule.TimeBand, err)
		}
	}
	dimensions := make(map[string]bool, len(options.Dimensions))
	for _, dimension := range options.Dimensions {
		dimension = strings.TrimSpace(dimension)
		if dimension == "" {
			continue
		}
		if !slices.Contains(BatchPricingDimensions, dimension) {
			return nil, fmt.Errorf("unknown price dimension %q", dimension)
		}
		dimensions[dimension] = true
	}
	dimensionSelected := func(dimension string) bool {
		return len(dimensions) == 0 || dimensions[dimension]
	}
	protection := strings.TrimSpace(options.ProtectionMode)
	if protection == "" {
		protection = BatchProtectionModePartial
	}
	switch protection {
	case BatchProtectionModeStrict, BatchProtectionModePartial, BatchProtectionModeApproval:
	default:
		return nil, errors.New("protection mode must be strict, partial or approval")
	}
	if options.MinMarginRate != nil && (math.IsNaN(*options.MinMarginRate) || math.IsInf(*options.MinMarginRate, 0) || *options.MinMarginRate < 0) {
		return nil, errors.New("minimum margin rate must be a finite non-negative number")
	}
	// §8.7：预览与正式执行必须落在同一份规则快照上。指纹在读取价格行之前
	// 计算；执行请求携带的指纹与当前规则不一致时整批拒绝，绝不写入。
	ruleHash, hashErr := batchPricingRuleFingerprint(channelID, options)
	if hashErr != nil {
		return nil, fmt.Errorf("%s: pricing rules cannot be fingerprinted: %w", RuleReasonSnapshotChanged, hashErr)
	}
	if !dryRun && strings.TrimSpace(options.ExpectedRuleHash) != "" &&
		!strings.EqualFold(strings.TrimSpace(options.ExpectedRuleHash), ruleHash) {
		return nil, fmt.Errorf(
			"%s: pricing rules changed since preview; re-run the preview",
			RuleReasonSnapshotChanged,
		)
	}

	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return nil, err
	}
	// A model may exist under several provider/region/deployment identities.
	// The legacy model-name version key is only safe when the name is unique.
	identitiesByModel := make(map[string]map[string]struct{}, len(rows))
	for _, row := range rows {
		if row.ModelName == "" {
			continue
		}
		if identitiesByModel[row.ModelName] == nil {
			identitiesByModel[row.ModelName] = make(map[string]struct{})
		}
		identitiesByModel[row.ModelName][batchPricingIdentityKey(row)] = struct{}{}
	}
	selected := make(map[string]bool, len(modelNames))
	for _, name := range modelNames {
		name = strings.TrimSpace(name)
		if name != "" {
			selected[name] = true
		}
	}
	categories := make(map[string]bool, len(options.ModelCategories))
	for _, category := range options.ModelCategories {
		category = strings.ToLower(strings.TrimSpace(category))
		if category != "" {
			categories[category] = true
		}
	}
	prefixes := make([]string, 0, len(options.ModelPrefixes))
	for _, prefix := range options.ModelPrefixes {
		prefix = strings.ToLower(strings.TrimSpace(prefix))
		if prefix != "" {
			prefixes = append(prefixes, prefix)
		}
	}
	result := &BatchPricingResult{
		Basis: basis, Mode: mode, Value: value, DryRun: dryRun,
		Items: []BatchPricingItem{}, Skipped: []BatchPricingSkipped{},
		Dimensions: options.Dimensions, Protection: protection,
		RuleHash: ruleHash,
	}
	pending := make([]batchPendingWrite, 0, len(rows))
	strictBlocked := false
	strictBlockedModels := []string{}
	for _, row := range rows {
		if len(selected) > 0 && !selected[row.ModelName] {
			continue
		}
		if len(prefixes) > 0 && !matchesModelPrefixes(row.ModelName, prefixes) {
			continue
		}
		if len(categories) > 0 && !categories[ClassifyModelCategory(row.ModelName)] {
			continue
		}
		if !matchesAnyFilter(row.Provider, options.Providers) {
			continue
		}
		if !matchesAnyFilter(row.Region, options.Regions) {
			continue
		}
		if !matchesAnyFilter(row.DeploymentId, options.Deployments) {
			continue
		}
		if !matchesAnyFilter(row.PricingSource, options.PricingSources) {
			continue
		}
		if !matchesAnyFilter(internalPricingMode(row.InternalPricing), options.Modes) {
			continue
		}
		if !options.OverwriteManual && manualModelPrice(row) {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{
				ModelName: row.ModelName,
				Reason:    ruleReason(RuleReasonManualPriceProtected, "manual model price preserved"),
			})
			continue
		}
		ruleBasis := basis
		if mode == BatchPricingModeDiscountPlus {
			ruleBasis = BatchPricingBasisChannel
		}
		// §6.2：销售价基准声明 fail-closed 校验。历史配置 BasePriceKind 为空，
		// 走 LegacyBasisToBaseKind 等价映射，不改变任何现有行为；运营显式声明
		// 且与 basis 冲突时拒绝，防止价格类型被偷换。
		if reason := validateDeclaredBasePriceKind(options.BasePriceKind, ruleBasis); reason != "" {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{
				ModelName: row.ModelName, Reason: reason,
			})
			continue
		}
		base, reason := resolveBatchBasePrice(row, ruleBasis)
		if reason != "" {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{
				ModelName: row.ModelName,
				Reason:    ruleReason(RuleReasonBasePriceMissing, reason),
			})
			continue
		}
		// Input-only models (embedding, rerank, TTS, ASR) have no output
		// dimension on the help-center quote. The stored per-1M price still
		// requires an explicit output amount; keep the atom written as zero
		// instead of leaving the row on the default markup.
		if base.mode == model.ChannelPricingModePerMillionTokens && base.inputUSD != nil && base.outputUSD == nil {
			zero := 0.0
			base.outputUSD = &zero
		}
		// An executable upstream rule carries dimensions (image, audio, cache,
		// thinking, tier) that a flat per-1M amount cannot represent. Scale the
		// whole expression instead of flattening it, so the sale price stays
		// identical to the upstream for every dimension. Additive and fixed
		// rules change the total, not the coefficients, so they are refused.
		if base.mode == model.ChannelPricingModeTieredExpr && strings.TrimSpace(base.expr) != "" {
			factor, factorOK := batchExpressionFactor(mode, value)
			factorReason := "additive and fixed rules cannot be applied to a billing expression; edit the expression directly"
			if mode == BatchPricingModeDiscountPlus {
				factor, factorOK = batchDiscountPlusExpressionFactor(row, value)
				factorReason = "discount plus needs a channel discount ratio on the executable billing expression"
			}
			if !factorOK {
				result.Skipped = append(result.Skipped, BatchPricingSkipped{
					ModelName: row.ModelName,
					Reason:    factorReason,
				})
				continue
			}
			scaled := base.expr
			if factor != 1 {
				scaledResult, scaleOK := scaleBatchExpression(base.expr, factor)
				if !scaleOK {
					result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: "billing expression could not be scaled"})
					continue
				}
				scaled = scaledResult
			}
			if !NormalizeUpstreamExpression(scaled).Executable {
				result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: "scaled billing expression is not executable"})
				continue
			}
			exprInternal := model.ChannelInternalPricing{
				Mode:        model.ChannelPricingModeTieredExpr,
				BillingExpr: scaled,
				Note:        fmt.Sprintf("batch: %s %s %.4f (expression)", ruleBasis, mode, value),
				Source:      "batch",
			}
			exprItem := BatchPricingItem{
				ModelName:    row.ModelName,
				Provider:     row.Provider,
				Region:       row.Region,
				DeploymentId: row.DeploymentId,
				Mode:         model.ChannelPricingModeTieredExpr,
				BillingExpr:  scaled,
				Version:      row.PricingVersion,
				PurchaseUSD:  resolvePurchasePrimaryPrice(row),
				PreviousUSD:  resolveCurrentPrimaryPrice(row),
			}
			exprItem.ConditionKey, exprItem.UpstreamGroup = batchPricingItemIdentityFields(row)
			result.Items = append(result.Items, exprItem)
			if !dryRun {
				identityKey := batchPricingIdentityKey(row)
				expectedVersion := options.ExpectedVersions[identityKey]
				var oldPricing *model.ChannelInternalPricing
				if strings.TrimSpace(row.InternalPricing) != "" {
					var parsed model.ChannelInternalPricing
					if common.UnmarshalJsonStr(row.InternalPricing, &parsed) == nil {
						oldPricing = &parsed
					}
				}
				pending = append(pending, batchPendingWrite{
					row: row,
					identity: model.ChannelPricingIdentity{
						ChannelId: channelID, Provider: row.Provider, Region: row.Region,
						DeploymentId: row.DeploymentId, ModelName: row.ModelName,
						Dimensions: model.ChannelPricingDimensions{
							ConditionKey: strings.TrimSpace(row.ConditionKey),
						},
					},
					internal: exprInternal, oldPricing: oldPricing,
					expectedVersion: expectedVersion, item: exprItem,
				})
			}
			continue
		}
		var officialBase batchBasePrice
		if mode == BatchPricingModeDiscountPlus {
			var officialReason string
			officialBase, officialReason = resolveBatchDiscountPlusOfficialBase(row)
			if officialReason != "" {
				result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: officialReason})
				continue
			}
		}
		item := BatchPricingItem{
			ModelName:    row.ModelName,
			Provider:     row.Provider,
			Region:       row.Region,
			DeploymentId: row.DeploymentId,
			Mode:         base.mode,
			Version:      row.PricingVersion,
			PurchaseUSD:  resolvePurchasePrimaryPrice(row),
			PreviousUSD:  resolveCurrentPrimaryPrice(row),
		}
		item.ConditionKey, item.UpstreamGroup = batchPricingItemIdentityFields(row)
		internal := model.ChannelInternalPricing{
			Mode:      base.mode,
			Note:      fmt.Sprintf("batch: %s %s %.4f", ruleBasis, mode, value),
			Source:    "batch",
			UpdatedAt: 0,
		}
		ruleFailure := "rule produced a negative price"
		dimensionValues := options.DimensionValues
		apply := func(raw *float64, dimension string) (*float64, bool) {
			if raw == nil {
				return nil, true
			}
			if !dimensionSelected(dimension) {
				// Excluded dimensions keep their base amount. The stored price
				// is a complete record, so it must still carry every field the
				// model is priced on.
				unchanged := *raw
				return &unchanged, true
			}
			// §6.4：该维度自己的倍率优先，缺省才回落到全局倍率。
			effectiveValue := batchDimensionValue(dimensionValues, dimension, value)
			if mode == BatchPricingModeDiscountPlus {
				official := officialBase.dimensionValue(dimension)
				if official == nil || *official <= 0 {
					// A dimension priced at zero on both sides stays zero:
					// there are no official points to add. A non-zero channel
					// price without an official reference still goes to review
					// instead of silently keeping an unadjusted amount.
					if *raw == 0 {
						return raw, true
					}
					ruleFailure = "discount plus needs the official price for dimension " + dimension
					return nil, false
				}
				out := *raw + *official*effectiveValue
				if math.IsNaN(out) || math.IsInf(out, 0) || out < 0 {
					return nil, false
				}
				rounded := roundPrice(out)
				return &rounded, true
			}
			out, ok := applyBatchRule(*raw, mode, effectiveValue)
			if !ok {
				return nil, false
			}
			rounded := roundPrice(out)
			return &rounded, true
		}
		if next, ok := apply(base.inputUSD, "input"); ok && next != nil {
			item.InputUSD = next
			internal.InputUSDPerMillion = model.MoneyFromFloatPtr(next)
		} else if !ok {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: ruleFailure})
			continue
		}
		if next, ok := apply(base.outputUSD, "output"); ok && next != nil {
			item.OutputUSD = next
			internal.OutputUSDPerMillion = model.MoneyFromFloatPtr(next)
		} else if !ok {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: ruleFailure})
			continue
		}
		if next, ok := apply(base.cacheUSD, "cache_read"); ok && next != nil {
			item.CacheUSD = next
			internal.CacheUSDPerMillion = model.MoneyFromFloatPtr(next)
		} else if !ok {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: ruleFailure})
			continue
		}
		if next, ok := apply(base.cacheWriteUSD, "cache_write"); ok && next != nil {
			item.CacheWriteUSD = next
			internal.CreateCacheUSDPerMillion = model.MoneyFromFloatPtr(next)
		} else if !ok {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: ruleFailure})
			continue
		}
		if next, ok := apply(base.audioInputUSD, "audio_input"); ok && next != nil {
			item.AudioInputUSD = next
			internal.AudioInputUSDPerMillion = model.MoneyFromFloatPtr(next)
			internal.AudioRatio = nil
		} else if !ok {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: ruleFailure})
			continue
		}
		if next, ok := apply(base.audioOutputUSD, "audio_output"); ok && next != nil {
			item.AudioOutputUSD = next
			internal.AudioOutputUSDPerMillion = model.MoneyFromFloatPtr(next)
			internal.AudioCompletionRatio = nil
		} else if !ok {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: ruleFailure})
			continue
		}
		applyDimension := func(raw *float64, dimension string, internalTarget **model.Money, itemTarget **float64) bool {
			next, ok := apply(raw, dimension)
			if !ok {
				result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: ruleFailure})
				return false
			}
			*internalTarget = model.MoneyFromFloatPtr(next)
			*itemTarget = next
			return true
		}
		if !applyDimension(base.imageInputUSD, "image_input", &internal.ImageInputUSDPerMillion, &item.ImageInputUSD) ||
			!applyDimension(base.thinkingInputUSD, "thinking_input", &internal.ThinkingInputUSDPerMillion, &item.ThinkingInputUSD) ||
			!applyDimension(base.thinkingOutputUSD, "thinking_output", &internal.ThinkingOutputUSDPerMillion, &item.ThinkingOutputUSD) ||
			!applyDimension(base.thinkingCacheUSD, "thinking_cache", &internal.ThinkingCacheUSDPerMillion, &item.ThinkingCacheUSD) ||
			!applyDimension(base.thinkingCreateCacheUSD, "thinking_create_cache", &internal.ThinkingCreateCacheUSDPerMillion, &item.ThinkingCreateCacheUSD) ||
			!applyDimension(base.thinkingImageInputUSD, "thinking_image_input", &internal.ThinkingImageInputUSDPerMillion, &item.ThinkingImageInputUSD) ||
			!applyDimension(base.multiInputOutputUSD, "multi_input_output", &internal.MultiInputOutputUSDPerMillion, &item.MultiInputOutputUSD) ||
			!applyDimension(base.thinkingMultiInputOutputUSD, "thinking_multi_input_output", &internal.ThinkingMultiInputOutputUSDPerMillion, &item.ThinkingMultiInputOutputUSD) {
			continue
		}
		if next, ok := apply(base.perCallUSD, "per_call"); ok && next != nil {
			item.PerCallUSD = next
			internal.PerCallUSD = model.MoneyFromFloatPtr(next)
		} else if !ok {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: ruleFailure})
			continue
		}
		if next, ok := apply(base.perSecondUSD, "per_second"); ok && next != nil {
			item.PerSecondUSD = next
			internal.PerSecondUSD = model.MoneyFromFloatPtr(next)
		} else if !ok {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: ruleFailure})
			continue
		}
		if next, ok := apply(base.perMinuteUSD, "per_minute"); ok && next != nil {
			item.PerMinuteUSD = next
			internal.PerMinuteUSD = model.MoneyFromFloatPtr(next)
		} else if !ok {
			result.Skipped = append(result.Skipped, BatchPricingSkipped{ModelName: row.ModelName, Reason: ruleFailure})
			continue
		}
		if len(base.tiers) > 0 {
			saleTiers := make([]model.ChannelInternalPricingTier, 0, len(base.tiers))
			previewTiers := make([]BatchPricingTier, 0, len(base.tiers))
			failed := false
			// 明确的规则冲突已经带原因码写入 Skipped，循环后不再追加一条
			// 模糊的通用失败原因，避免同一身份出现两条互相矛盾的跳过记录。
			ruleFailureReported := false
			for _, tier := range base.tiers {
				nextTier := model.ChannelInternalPricingTier{
					RangeName: tier.name, TimeBand: tier.timeBand,
					MinInputTokens: tier.minInput, MaxInputTokens: tier.maxInput,
					Unit: model.ChannelPricingModePerMillionTokens,
				}
				tierMode := mode
				tierRuleValue := value
				var tierDimensionDeclaration map[string]float64
				matchedRule, matchErr := selectBatchTierRule(
					options.TierRules,
					tier.name,
					tier.timeBand,
				)
				if matchErr != nil {
					failed = true
					ruleFailureReported = true
					result.Skipped = append(result.Skipped, BatchPricingSkipped{
						ModelName: row.ModelName,
						Identity:  batchPricingIdentityKey(row),
						Reason:    matchErr.Error(),
						Failure:   true,
					})
					break
				}
				if matchedRule != nil {
					tierMode = matchedRule.Mode
					tierRuleValue = matchedRule.Value
					tierDimensionDeclaration = matchedRule.DimensionValues
				}
				applyTier := func(raw *float64, dimension string) (*float64, bool) {
					if raw == nil {
						return nil, true
					}
					if !dimensionSelected(dimension) {
						unchanged := *raw
						return &unchanged, true
					}
					// §8.4：档位命中后使用独立倍率声明，不继承批量逐维倍率。
					effectiveValue := resolveBatchTierDimensionValue(
						matchedRule,
						dimensionValues,
						value,
						dimension,
					)
					out, ok := applyBatchRule(*raw, tierMode, effectiveValue)
					if !ok {
						return nil, false
					}
					rounded := roundPrice(out)
					return &rounded, true
				}
				input, ok := applyTier(tier.inputUSD, "input")
				if !ok || input == nil {
					failed = true
					ruleFailure = ruleReason(
						RuleReasonPriceDimensionMissing,
						"tier input dimension is missing or invalid",
					)
					break
				}
				nextTier.InputUSDPerMillion = model.MoneyFromFloatPtr(input)
				output, ok := applyTier(tier.outputUSD, "output")
				if !ok {
					failed = true
					break
				}
				nextTier.OutputUSDPerMillion = model.MoneyFromFloatPtr(output)
				cache, ok := applyTier(tier.cacheUSD, "cache_read")
				if !ok {
					failed = true
					break
				}
				nextTier.CacheUSDPerMillion = model.MoneyFromFloatPtr(cache)
				cacheWrite, ok := applyTier(tier.cacheWriteUSD, "cache_write")
				if !ok {
					failed = true
					break
				}
				nextTier.CreateCacheUSDPerMillion = model.MoneyFromFloatPtr(cacheWrite)
				audioInput, ok := applyTier(tier.audioInputUSD, "audio_input")
				if !ok {
					failed = true
					break
				}
				nextTier.AudioInputUSDPerMillion = model.MoneyFromFloatPtr(audioInput)
				audioOutput, ok := applyTier(tier.audioOutputUSD, "audio_output")
				if !ok {
					failed = true
					break
				}
				nextTier.AudioOutputUSDPerMillion = model.MoneyFromFloatPtr(audioOutput)
				var okDim bool
				var tierMoney *float64
				if tierMoney, okDim = applyTier(tier.imageInputUSD, "image_input"); !okDim {
					failed = true
					break
				} else {
					nextTier.ImageInputUSDPerMillion = model.MoneyFromFloatPtr(tierMoney)
				}
				if tierMoney, okDim = applyTier(tier.thinkingInputUSD, "thinking_input"); !okDim {
					failed = true
					break
				} else {
					nextTier.ThinkingInputUSDPerMillion = model.MoneyFromFloatPtr(tierMoney)
				}
				if tierMoney, okDim = applyTier(tier.thinkingOutputUSD, "thinking_output"); !okDim {
					failed = true
					break
				} else {
					nextTier.ThinkingOutputUSDPerMillion = model.MoneyFromFloatPtr(tierMoney)
				}
				if tierMoney, okDim = applyTier(tier.thinkingCacheUSD, "thinking_cache"); !okDim {
					failed = true
					break
				} else {
					nextTier.ThinkingCacheUSDPerMillion = model.MoneyFromFloatPtr(tierMoney)
				}
				if tierMoney, okDim = applyTier(tier.thinkingCreateCacheUSD, "thinking_create_cache"); !okDim {
					failed = true
					break
				} else {
					nextTier.ThinkingCreateCacheUSDPerMillion = model.MoneyFromFloatPtr(tierMoney)
				}
				if tierMoney, okDim = applyTier(tier.thinkingImageInputUSD, "thinking_image_input"); !okDim {
					failed = true
					break
				} else {
					nextTier.ThinkingImageInputUSDPerMillion = model.MoneyFromFloatPtr(tierMoney)
				}
				if tierMoney, okDim = applyTier(tier.multiInputOutputUSD, "multi_input_output"); !okDim {
					failed = true
					break
				} else {
					nextTier.MultiInputOutputUSDPerMillion = model.MoneyFromFloatPtr(tierMoney)
				}
				if tierMoney, okDim = applyTier(tier.thinkingMultiInputOutputUSD, "thinking_multi_input_output"); !okDim {
					failed = true
					break
				} else {
					nextTier.ThinkingMultiInputOutputUSDPerMillion = model.MoneyFromFloatPtr(tierMoney)
				}
				saleTiers = append(saleTiers, nextTier)
				previewTiers = append(previewTiers, BatchPricingTier{
					RangeName: nextTier.RangeName, TimeBand: nextTier.TimeBand,
					MinInputTokens: nextTier.MinInputTokens, MaxInputTokens: nextTier.MaxInputTokens,
					InputUSD: moneyFloatPtr(nextTier.InputUSDPerMillion), OutputUSD: moneyFloatPtr(nextTier.OutputUSDPerMillion),
					AudioInputUSD: moneyFloatPtr(nextTier.AudioInputUSDPerMillion), AudioOutputUSD: moneyFloatPtr(nextTier.AudioOutputUSDPerMillion),
					CacheUSD: moneyFloatPtr(nextTier.CacheUSDPerMillion), CacheWriteUSD: moneyFloatPtr(nextTier.CreateCacheUSDPerMillion),
					ImageInputUSD:               moneyFloatPtr(nextTier.ImageInputUSDPerMillion),
					ThinkingInputUSD:            moneyFloatPtr(nextTier.ThinkingInputUSDPerMillion),
					ThinkingOutputUSD:           moneyFloatPtr(nextTier.ThinkingOutputUSDPerMillion),
					ThinkingCacheUSD:            moneyFloatPtr(nextTier.ThinkingCacheUSDPerMillion),
					ThinkingCreateCacheUSD:      moneyFloatPtr(nextTier.ThinkingCreateCacheUSDPerMillion),
					ThinkingImageInputUSD:       moneyFloatPtr(nextTier.ThinkingImageInputUSDPerMillion),
					MultiInputOutputUSD:         moneyFloatPtr(nextTier.MultiInputOutputUSDPerMillion),
					ThinkingMultiInputOutputUSD: moneyFloatPtr(nextTier.ThinkingMultiInputOutputUSDPerMillion),
					Unit:                        "per_1m_token",
					MatchedRuleSelector:         matchedRuleSelector(matchedRule),
					RuleMode:                    tierMode,
					RuleValue:                   &tierRuleValue,
					DimensionValues:             tierDimensionDeclaration,
				})
			}
			if failed {
				if !ruleFailureReported {
					result.Skipped = append(result.Skipped, BatchPricingSkipped{
						ModelName: row.ModelName, Reason: ruleFailure,
					})
				}
				continue
			}
			internal.Mode = model.ChannelPricingModeTieredTable
			internal.Tiers = saleTiers
			internal.Note = fmt.Sprintf("batch: %s %s %.4f (%d tiers)", basis, mode, value, len(saleTiers))
			internal.InputUSDPerMillion = nil
			internal.OutputUSDPerMillion = nil
			internal.CacheUSDPerMillion = nil
			internal.CreateCacheUSDPerMillion = nil
			item.Tiers = previewTiers
		}
		annotateBatchMargin(&item)
		// Record the amount the rule was actually applied to. A channel basis
		// follows the selected discount group, so "base -> sale" is the only
		// way to tell later why a sale price differs from the current quote.
		if baseAmount := primaryBatchPrice(base.mode, base.inputUSD, base.perCallUSD, base.perSecondUSD, base.perMinuteUSD); baseAmount != nil {
			if saleAmount := primaryBatchPrice(item.Mode, item.InputUSD, item.PerCallUSD, item.PerSecondUSD, item.PerMinuteUSD); saleAmount != nil {
				internal.Note = fmt.Sprintf(
					"batch: %s %s %.4f (base %.4f -> %.4f)", basis, mode, value, *baseAmount, *saleAmount,
				)
			}
		}
		purchaseDimensions := resolveBatchPurchaseDimensions(row)
		margins, verified, violated := evaluateBatchMarginDimensions(purchaseDimensions, item, options.MinMarginRate)
		item.DimensionMargins = margins
		item.MarginVerified = verified
		if cost := model.ParseChannelPurchaseCost(row.PurchasePricing); cost != nil {
			item.CostSource = cost.Source
			item.CostVerified = cost.Verified && verified
			if !cost.Verified {
				item.MarginVerified = false
			}
		}
		if len(item.Tiers) > 0 {
			annotateBatchTierMargin(&item)
		}
		approved := false
		if violated {
			item.ProtectionState = "blocked"
			switch protection {
			case BatchProtectionModeStrict:
				strictBlocked = true
				strictBlockedModels = append(strictBlockedModels, row.ModelName)
				result.Blocked++
			case BatchProtectionModeApproval:
				if strings.TrimSpace(options.ApprovalNote) == "" {
					result.Blocked++
					result.Skipped = append(result.Skipped, BatchPricingSkipped{
						ModelName: row.ModelName, Reason: "minimum margin violated; an approval note is required",
					})
				} else {
					approved = true
					item.ProtectionState = "approved"
					internal.Note += " | approved: " + strings.TrimSpace(options.ApprovalNote)
				}
			default:
				result.Blocked++
				result.Skipped = append(result.Skipped, BatchPricingSkipped{
					ModelName: row.ModelName, Reason: marginViolationReason(margins),
				})
			}
		}
		identityKey := batchPricingIdentityKey(row)
		expectedVersion := options.ExpectedVersions[identityKey]
		versionAmbiguous := false
		if expectedVersion == "" {
			if nameVersion, hasNameVersion := options.ExpectedVersions[row.ModelName]; hasNameVersion {
				// 只有调用方确实提交了模型名版本时才回退；同名模型存在多个
				// 身份时模型名无法唯一定位，宁可拒绝也不能校验到错误身份。
				if len(identitiesByModel[row.ModelName]) > 1 {
					versionAmbiguous = true
					result.Skipped = append(result.Skipped, BatchPricingSkipped{
						ModelName: row.ModelName, Identity: identityKey,
						Reason: "model has multiple channel identities; provide the full identity version key",
					})
				} else {
					expectedVersion = nameVersion
				}
			}
		}
		if !versionAmbiguous && !dryRun && (!violated || approved) {
			var oldPricing *model.ChannelInternalPricing
			if strings.TrimSpace(row.InternalPricing) != "" {
				var parsed model.ChannelInternalPricing
				if err := common.UnmarshalJsonStr(row.InternalPricing, &parsed); err == nil {
					oldPricing = &parsed
				}
			}
			pending = append(pending, batchPendingWrite{
				row: row,
				identity: model.ChannelPricingIdentity{
					ChannelId: channelID, Provider: row.Provider, Region: row.Region,
					DeploymentId: row.DeploymentId, ModelName: row.ModelName,
					Dimensions: model.ChannelPricingDimensions{
						ConditionKey: strings.TrimSpace(row.ConditionKey),
					},
				},
				internal: internal, oldPricing: oldPricing,
				expectedVersion: expectedVersion, item: item, approved: approved,
			})
		}
		result.Items = append(result.Items, item)
	}
	written := 0
	if !dryRun && (len(pending) > 0 || strictBlocked) {
		if strictBlocked {
			blockedNames := make(map[string]bool, len(strictBlockedModels))
			for _, name := range strictBlockedModels {
				blockedNames[name] = true
			}
			for _, write := range pending {
				blockedNames[write.row.ModelName] = true
			}
			for name := range blockedNames {
				result.Skipped = append(result.Skipped, BatchPricingSkipped{
					ModelName: name,
					Reason:    "strict margin protection blocked the batch; no price was written",
				})
			}
		} else {
			for _, write := range pending {
				source := "batch"
				if write.approved {
					source = "batch-approved"
				}
				err := SetChannelPricingWithHistory(write.identity, write.internal, source, write.expectedVersion, write.oldPricing)
				if errors.Is(err, model.ErrChannelPricingVersionConflict) {
					identityKey := batchPricingIdentityKey(write.row)
					result.Conflicts = append(result.Conflicts, identityKey)
					result.Skipped = append(result.Skipped, BatchPricingSkipped{
						ModelName: write.row.ModelName, Identity: identityKey,
						Reason:  ruleReason(RuleReasonVersionConflict, "price changed after preview; re-run the preview"),
						Failure: true,
					})
					continue
				}
				if err != nil {
					result.Skipped = append(result.Skipped, BatchPricingSkipped{
						ModelName: write.row.ModelName, Reason: err.Error(), Failure: true,
					})
					continue
				}
				written++
			}
		}
	}
	if dryRun {
		result.Updated = len(result.Items)
	} else {
		result.Updated = written
	}
	return result, nil
}

// batchPricingIdentityKey is the stable version-key for one pricing identity.
// ConditionKey is part of the identity: Uter-Router publishes one billable row
// per upstream group, and two groups for the same model must never share a
// preview version or overwrite each other.
func batchPricingIdentityKey(row model.ChannelModelPricing) string {
	return row.ModelName + "|" + row.Provider + "|" + row.Region + "|" + row.DeploymentId + "|" + strings.TrimSpace(row.ConditionKey)
}

func batchPricingUpstreamGroup(row model.ChannelModelPricing) string {
	group, _ := model.UpstreamGroupFromConditionKey(row.ConditionKey)
	return group
}

func batchPricingItemIdentityFields(row model.ChannelModelPricing) (string, string) {
	return strings.TrimSpace(row.ConditionKey), batchPricingUpstreamGroup(row)
}

// batchBaseFromContractCost converts the operator's contract cost into the
// same dimension set used for margins. It is deliberately independent of the
// upstream quote so the two never get mixed.
func batchBaseFromContractCost(pricing model.ChannelInternalPricing) (batchBasePrice, string) {
	if len(pricing.Tiers) > 0 {
		tiers := make([]batchBaseTier, 0, len(pricing.Tiers))
		for _, tier := range pricing.Tiers {
			tiers = append(tiers, batchBaseTier{
				name: tier.RangeName, timeBand: tier.TimeBand,
				minInput: tier.MinInputTokens, maxInput: tier.MaxInputTokens,
				inputUSD: moneyFloatPtr(tier.InputUSDPerMillion), outputUSD: moneyFloatPtr(tier.OutputUSDPerMillion),
				cacheUSD: moneyFloatPtr(tier.CacheUSDPerMillion), cacheWriteUSD: moneyFloatPtr(tier.CreateCacheUSDPerMillion),
				audioInputUSD: moneyFloatPtr(tier.AudioInputUSDPerMillion), audioOutputUSD: moneyFloatPtr(tier.AudioOutputUSDPerMillion),
				imageInputUSD:               moneyFloatPtr(tier.ImageInputUSDPerMillion),
				thinkingInputUSD:            moneyFloatPtr(tier.ThinkingInputUSDPerMillion),
				thinkingOutputUSD:           moneyFloatPtr(tier.ThinkingOutputUSDPerMillion),
				thinkingCacheUSD:            moneyFloatPtr(tier.ThinkingCacheUSDPerMillion),
				thinkingCreateCacheUSD:      moneyFloatPtr(tier.ThinkingCreateCacheUSDPerMillion),
				thinkingImageInputUSD:       moneyFloatPtr(tier.ThinkingImageInputUSDPerMillion),
				multiInputOutputUSD:         moneyFloatPtr(tier.MultiInputOutputUSDPerMillion),
				thinkingMultiInputOutputUSD: moneyFloatPtr(tier.ThinkingMultiInputOutputUSDPerMillion),
				unit:                        tier.Unit,
			})
		}
		return batchBasePrice{mode: model.ChannelPricingModeTieredTable, tiers: tiers}, ""
	}
	switch pricing.Mode {
	case model.ChannelPricingModePerMillionTokens:
		if pricing.InputUSDPerMillion == nil || !pricing.InputUSDPerMillion.Decimal().IsPositive() {
			return batchBasePrice{}, "contract cost has no token input price"
		}
		return batchBasePrice{
			mode:     model.ChannelPricingModePerMillionTokens,
			inputUSD: moneyFloatPtr(pricing.InputUSDPerMillion), outputUSD: moneyFloatPtr(pricing.OutputUSDPerMillion),
			cacheUSD: moneyFloatPtr(pricing.CacheUSDPerMillion), cacheWriteUSD: moneyFloatPtr(pricing.CreateCacheUSDPerMillion),
			audioInputUSD: moneyFloatPtr(pricing.AudioInputUSDPerMillion), audioOutputUSD: moneyFloatPtr(pricing.AudioOutputUSDPerMillion),
			imageInputUSD:               moneyFloatPtr(pricing.ImageInputUSDPerMillion),
			thinkingInputUSD:            moneyFloatPtr(pricing.ThinkingInputUSDPerMillion),
			thinkingOutputUSD:           moneyFloatPtr(pricing.ThinkingOutputUSDPerMillion),
			thinkingCacheUSD:            moneyFloatPtr(pricing.ThinkingCacheUSDPerMillion),
			thinkingCreateCacheUSD:      moneyFloatPtr(pricing.ThinkingCreateCacheUSDPerMillion),
			thinkingImageInputUSD:       moneyFloatPtr(pricing.ThinkingImageInputUSDPerMillion),
			multiInputOutputUSD:         moneyFloatPtr(pricing.MultiInputOutputUSDPerMillion),
			thinkingMultiInputOutputUSD: moneyFloatPtr(pricing.ThinkingMultiInputOutputUSDPerMillion),
		}, ""
	case model.ChannelPricingModePerCall:
		return batchBasePrice{mode: model.ChannelPricingModePerCall, perCallUSD: moneyFloatPtr(pricing.PerCallUSD)}, ""
	case model.ChannelPricingModePerSecond:
		return batchBasePrice{mode: model.ChannelPricingModePerSecond, perSecondUSD: moneyFloatPtr(pricing.PerSecondUSD)}, ""
	case model.ChannelPricingModePerMinute:
		return batchBasePrice{mode: model.ChannelPricingModePerMinute, perMinuteUSD: moneyFloatPtr(pricing.PerMinuteUSD)}, ""
	}
	return batchBasePrice{}, "unsupported contract cost mode"
}

// resolveBatchPurchaseDimensions reads the channel quote separately from the
// batch basis. When the basis is "current", the base amount is the sale price
// and must never be used as the purchase cost.
func resolveBatchPurchaseDimensions(row model.ChannelModelPricing) batchBasePrice {
	if cost := model.ParseChannelPurchaseCost(row.PurchasePricing); cost != nil {
		if base, reason := batchBaseFromContractCost(cost.Pricing); reason == "" {
			return base
		}
	}
	if strings.TrimSpace(row.NormalizedPricing) == "" {
		return batchBasePrice{}
	}
	var official model.ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(row.NormalizedPricing, &official); err != nil {
		return batchBasePrice{}
	}
	if len(official.ChannelPriceTiers) > 1 {
		tiers := make([]batchBaseTier, 0, len(official.ChannelPriceTiers))
		for _, item := range official.ChannelPriceTiers {
			tiers = append(tiers, batchBaseTier{
				name: item.RangeName, timeBand: item.TimeBand,
				minInput: item.MinInputTokens, maxInput: item.MaxInputTokens,
				inputUSD: moneyFloatPtr(item.InputPerMillionUSD), outputUSD: moneyFloatPtr(item.OutputPerMillionUSD),
				cacheUSD: moneyFloatPtr(item.CachePerMillionUSD), cacheWriteUSD: moneyFloatPtr(item.CreateCachePerMillionUSD),
				audioInputUSD: moneyFloatPtr(item.AudioInputPerMillionUSD), audioOutputUSD: moneyFloatPtr(item.AudioOutputPerMillionUSD),
				imageInputUSD:               moneyFloatPtr(item.ImageInputPerMillionUSD),
				thinkingInputUSD:            moneyFloatPtr(item.ThinkingInputPerMillionUSD),
				thinkingOutputUSD:           moneyFloatPtr(item.ThinkingOutputPerMillionUSD),
				thinkingCacheUSD:            moneyFloatPtr(item.ThinkingCachePerMillionUSD),
				thinkingCreateCacheUSD:      moneyFloatPtr(item.ThinkingCreateCachePerMillionUSD),
				thinkingImageInputUSD:       moneyFloatPtr(item.ThinkingImageInputPerMillionUSD),
				multiInputOutputUSD:         moneyFloatPtr(item.MultiInputOutputPerMillionUSD),
				thinkingMultiInputOutputUSD: moneyFloatPtr(item.ThinkingMultiInputOutputPerMillionUSD),
				unit:                        item.Unit,
			})
		}
		return batchBasePrice{mode: model.ChannelPricingModePerMillionTokens, tiers: tiers}
	}
	var tier *model.ChannelPricingTier
	if len(official.ChannelPriceTiers) == 1 {
		tier = &official.ChannelPriceTiers[0]
	} else if official.ChannelPrice != nil {
		tier = official.ChannelPrice
	}
	if tier == nil {
		return batchBasePrice{}
	}
	base, reason := batchBaseFromTier(*tier)
	if reason != "" {
		return batchBasePrice{}
	}
	return base
}

type batchMarginDimension struct {
	dimension string
	purchase  *float64
	sale      *float64
}

// evaluateBatchMarginDimensions checks every dimension the rule priced. It
// returns the per-dimension comparison, whether every sold dimension had a
// purchase price (verified), and whether any dimension violates the floor.
func evaluateBatchMarginDimensions(base batchBasePrice, item BatchPricingItem, min *float64) ([]BatchDimensionMargin, bool, bool) {
	pairs := []batchMarginDimension{
		{"input", base.inputUSD, item.InputUSD},
		{"output", base.outputUSD, item.OutputUSD},
		{"cache_read", base.cacheUSD, item.CacheUSD},
		{"cache_write", base.cacheWriteUSD, item.CacheWriteUSD},
		{"audio_input", base.audioInputUSD, item.AudioInputUSD},
		{"audio_output", base.audioOutputUSD, item.AudioOutputUSD},
		{"image_input", base.imageInputUSD, item.ImageInputUSD},
		{"thinking_input", base.thinkingInputUSD, item.ThinkingInputUSD},
		{"thinking_output", base.thinkingOutputUSD, item.ThinkingOutputUSD},
		{"thinking_cache", base.thinkingCacheUSD, item.ThinkingCacheUSD},
		{"thinking_create_cache", base.thinkingCreateCacheUSD, item.ThinkingCreateCacheUSD},
		{"thinking_image_input", base.thinkingImageInputUSD, item.ThinkingImageInputUSD},
		{"multi_input_output", base.multiInputOutputUSD, item.MultiInputOutputUSD},
		{"thinking_multi_input_output", base.thinkingMultiInputOutputUSD, item.ThinkingMultiInputOutputUSD},
		{"per_call", base.perCallUSD, item.PerCallUSD},
		{"per_second", base.perSecondUSD, item.PerSecondUSD},
		{"per_minute", base.perMinuteUSD, item.PerMinuteUSD},
	}
	for i, sale := range item.Tiers {
		var purchase *batchBaseTier
		for j := range base.tiers {
			if base.tiers[j].name == sale.RangeName && base.tiers[j].timeBand == sale.TimeBand {
				purchase = &base.tiers[j]
				break
			}
		}
		if purchase == nil && i < len(base.tiers) {
			purchase = &base.tiers[i]
		}
		name := sale.RangeName
		if strings.TrimSpace(name) == "" {
			name = fmt.Sprintf("tier-%d", i+1)
		}
		var inputPurchase, outputPurchase, cachePurchase, cacheWritePurchase *float64
		var audioInputPurchase, audioOutputPurchase *float64
		var imagePurchase, thinkingInputPurchase, thinkingOutputPurchase *float64
		var thinkingCachePurchase, thinkingCreateCachePurchase, thinkingImagePurchase *float64
		var multiOutputPurchase, thinkingMultiOutputPurchase *float64
		if purchase != nil {
			inputPurchase = purchase.inputUSD
			outputPurchase = purchase.outputUSD
			cachePurchase = purchase.cacheUSD
			cacheWritePurchase = purchase.cacheWriteUSD
			audioInputPurchase = purchase.audioInputUSD
			audioOutputPurchase = purchase.audioOutputUSD
			imagePurchase = purchase.imageInputUSD
			thinkingInputPurchase = purchase.thinkingInputUSD
			thinkingOutputPurchase = purchase.thinkingOutputUSD
			thinkingCachePurchase = purchase.thinkingCacheUSD
			thinkingCreateCachePurchase = purchase.thinkingCreateCacheUSD
			thinkingImagePurchase = purchase.thinkingImageInputUSD
			multiOutputPurchase = purchase.multiInputOutputUSD
			thinkingMultiOutputPurchase = purchase.thinkingMultiInputOutputUSD
		}
		pairs = append(pairs,
			batchMarginDimension{name + "/input", inputPurchase, sale.InputUSD},
			batchMarginDimension{name + "/output", outputPurchase, sale.OutputUSD},
			batchMarginDimension{name + "/cache_read", cachePurchase, sale.CacheUSD},
			batchMarginDimension{name + "/cache_write", cacheWritePurchase, sale.CacheWriteUSD},
			batchMarginDimension{name + "/audio_input", audioInputPurchase, sale.AudioInputUSD},
			batchMarginDimension{name + "/audio_output", audioOutputPurchase, sale.AudioOutputUSD},
			batchMarginDimension{name + "/image_input", imagePurchase, sale.ImageInputUSD},
			batchMarginDimension{name + "/thinking_input", thinkingInputPurchase, sale.ThinkingInputUSD},
			batchMarginDimension{name + "/thinking_output", thinkingOutputPurchase, sale.ThinkingOutputUSD},
			batchMarginDimension{name + "/thinking_cache", thinkingCachePurchase, sale.ThinkingCacheUSD},
			batchMarginDimension{name + "/thinking_create_cache", thinkingCreateCachePurchase, sale.ThinkingCreateCacheUSD},
			batchMarginDimension{name + "/thinking_image_input", thinkingImagePurchase, sale.ThinkingImageInputUSD},
			batchMarginDimension{name + "/multi_input_output", multiOutputPurchase, sale.MultiInputOutputUSD},
			batchMarginDimension{name + "/thinking_multi_input_output", thinkingMultiOutputPurchase, sale.ThinkingMultiInputOutputUSD},
		)
	}
	margins := make([]BatchDimensionMargin, 0, len(pairs))
	verified := true
	violated := false
	for _, pair := range pairs {
		if pair.sale == nil {
			continue
		}
		margin := BatchDimensionMargin{Dimension: pair.dimension, SaleUSD: pair.sale, PurchaseUSD: pair.purchase}
		if pair.purchase == nil || *pair.purchase <= 0 {
			verified = false
			margin.Issue = "purchase_missing"
			margins = append(margins, margin)
			continue
		}
		amount := *pair.sale - *pair.purchase
		rate := 0.0
		if *pair.sale != 0 {
			rate = amount / *pair.sale
		}
		margin.MarginUSD = &amount
		margin.MarginRate = &rate
		switch {
		case *pair.sale <= 0:
			margin.Issue = "zero_sale_price"
			violated = true
		case min != nil && rate < *min:
			margin.Issue = "below_min_margin"
			violated = true
		}
		margins = append(margins, margin)
	}
	return margins, verified, violated
}

// annotateBatchTierMargin reports the weakest tier dimension as the item's
// primary margin, so the summary row is not silent for tiered models.
func annotateBatchTierMargin(item *BatchPricingItem) {
	var worst *BatchDimensionMargin
	for i := range item.DimensionMargins {
		margin := &item.DimensionMargins[i]
		if margin.MarginRate == nil {
			continue
		}
		if worst == nil || *margin.MarginRate < *worst.MarginRate {
			worst = margin
		}
	}
	if worst == nil {
		return
	}
	item.MarginUSD = worst.MarginUSD
	item.MarginRate = worst.MarginRate
}

func marginViolationReason(margins []BatchDimensionMargin) string {
	lowest := ""
	lowestRate := 0.0
	for _, margin := range margins {
		if margin.Issue != "below_min_margin" && margin.Issue != "zero_sale_price" {
			continue
		}
		if lowest == "" || margin.MarginRate == nil || (lowestRate != 0 && *margin.MarginRate < lowestRate) {
			lowest = margin.Dimension
			if margin.MarginRate != nil {
				lowestRate = *margin.MarginRate
			}
		}
	}
	if lowest == "" {
		return "minimum margin violated"
	}
	return "minimum margin violated on " + lowest
}

// scaleBatchExpression scales every price coefficient of an executable billing
// expression. uterRouteScaleExpr handles identifier/duration terms; the
// generic scaleBillingExprByFactor additionally scales literals inside usage
// branches such as Bailian's `u("resolution") == "720P" ? a : b`, so a batch
// multiplier reaches every tier. Both paths are validated as executable by
// the caller.
func scaleBatchExpression(expr string, factor float64) (string, bool) {
	if scaled, ok := uterRouteScaleExpr(expr, factor); ok {
		return scaled, true
	}
	return scaleBillingExprByFactor(expr, factor)
}

// officialTaskExprFromComponents rebuilds the executable expression of a
// per-second (video) or per-image (image) quote from the raw official price
// components. Deriving it from the official amounts instead of scaling the
// current sale expression keeps the basis exact and idempotent, and it keeps the
// usage dimensions (seconds/resolution, image_count) that a flat amount loses.
func officialTaskExprFromComponents(official model.ChannelOfficialPricing) (string, bool) {
	if len(official.ComponentPrices) == 0 {
		return "", false
	}
	expr := bailianVideoTaskExpression(official.ComponentPrices)
	if expr == "" {
		expr = bailianImageTaskExpression(official.ComponentPrices)
	}
	if expr == "" || !NormalizeUpstreamExpression(expr).Executable {
		return "", false
	}
	return expr, true
}

// officialBasisExprFromAutoDerivedSale rebuilds a multi-tier official price as
// an executable expression from the authoritative official component prices.
// It is only used when the current sale price is an auto-derived tiered_expr:
// an operator/batch written price must never be silently rebased onto the
// official quote. Using ComponentPrices (the raw official amounts) rather than
// scaling back the current sale expression keeps the official basis exact and
// avoids compounding rounding error.
func officialBasisExprFromAutoDerivedSale(row model.ChannelModelPricing) (string, bool) {
	if !model.ChannelInternalPricingIsAutoDerived(row.InternalPricing) {
		return "", false
	}
	var internal model.ChannelInternalPricing
	if err := common.UnmarshalJsonStr(row.InternalPricing, &internal); err != nil ||
		internal.Mode != model.ChannelPricingModeTieredExpr ||
		strings.TrimSpace(internal.BillingExpr) == "" {
		return "", false
	}
	var official model.ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(row.NormalizedPricing, &official); err != nil {
		return "", false
	}
	return officialTaskExprFromComponents(official)
}

// validateDeclaredBasePriceKind 校验 §6.2 的显式基准声明与实际使用的 basis 是否
// 一致。返回空串表示放行，非空为 fail-closed 跳过原因。
//
// 行为等价性：前端创建/编辑规则时已经提交 base_price_kind 并持久化到渠道配置，
// 预览、正式执行与定时同步统一走本校验。历史规则（未显式声明）才走
// LegacyBasisToBaseKind(basis) 兼容映射；显式声明与 basis 不一致时 fail-closed，
// 这正是 §6.2 的治理效力。UNSPECIFIED 不能借 legacy 映射伪装成已声明。
func validateDeclaredBasePriceKind(declared, basis string) string {
	resolved := ResolveSalePriceBaseKind(declared)
	legacy := LegacyBasisToBaseKind(basis)
	if resolved == SalePriceBaseUnspecified {
		// 未显式声明：沿用 basis 的 legacy 语义（历史行为等价）。
		if legacy == SalePriceBaseUnspecified {
			return "base price kind unspecified and basis is unrecognized: " + basis
		}
		return ""
	}
	if resolved != legacy {
		return "declared base_price_kind " + string(resolved) +
			" conflicts with rule basis " + basis + "; fail-closed"
	}
	// 声明与 basis 一致时再做一次契约校验。basePriceStatus 用 UNVERIFIED：
	// 现网 basis 为 official/uter_official/channel/channel_original/current，
	// 映射不到 PURCHASE_COST，故当前不会误拒任何合法规则；若出现采购成本
	// 基准声明，在未拿到真实验证状态前必须 fail-closed（禁止假 VERIFIED）。
	decl := SalePriceRuleDeclaration{
		BaseKind: resolved, ModelScope: "batch", GroupScope: "", Dimension: "",
		RuleVersion: "declared-base-v1",
	}
	result := ValidateBaseDeclaration(decl, true, model.PriceVerificationUnverifiedValue)
	if !result.Valid {
		return result.Reason
	}
	return ""
}

func resolveBatchBasePrice(row model.ChannelModelPricing, basis string) (batchBasePrice, string) {
	return resolveBatchBasePriceWithReferences(row, basis, authoritativeOfficialReferences())
}

// officialBillingExpressionSourceEligible distinguishes a genuine authorized
// official reference expression from a gateway/channel quote. A New API
// compatible gateway publishes executable billing rules for the price it
// sells; those rules are not the model vendor's list price and must never be
// consumed through an "official" batch basis.
func officialBillingExpressionSourceEligible(row model.ChannelModelPricing, official model.ChannelOfficialPricing) bool {
	sources := []string{row.PricingSource, official.Source}
	for _, source := range sources {
		lower := strings.ToLower(strings.TrimSpace(source))
		if lower == officialReferencePricingSource {
			return true
		}
		if strings.HasPrefix(lower, "uterroute-official") ||
			strings.HasPrefix(lower, "uter-official-reference") {
			return true
		}
	}
	return false
}

func batchBaseFromOfficialReference(modelName string, refs map[string]map[string]float64) (batchBasePrice, bool) {
	entry, ok := authoritativeOfficialReference(modelName, refs)
	if !ok {
		return batchBasePrice{}, false
	}
	tier, _, ok := officialReferenceTier(entry)
	if !ok {
		return batchBasePrice{}, false
	}
	base, reason := batchBaseFromTier(tier)
	if reason != "" {
		return batchBasePrice{}, false
	}
	return base, true
}

// realChannelExprFactorForUterAPI is the isolated 优特-API converted-quote
// factor. Missing or invalid channel quotes fail closed.
func realChannelExprFactorForUterAPI(expr string, official model.ChannelOfficialPricing) (float64, bool) {
	var channelInput float64
	switch {
	case official.ChannelPrice != nil && official.ChannelPrice.InputPerMillionUSD != nil &&
		official.ChannelPrice.InputPerMillionUSD.Decimal().IsPositive():
		channelInput = official.ChannelPrice.InputPerMillionUSD.Float64()
	case len(official.ChannelPriceTiers) > 0 &&
		official.ChannelPriceTiers[0].InputPerMillionUSD != nil &&
		official.ChannelPriceTiers[0].InputPerMillionUSD.Decimal().IsPositive():
		channelInput = official.ChannelPriceTiers[0].InputPerMillionUSD.Float64()
	default:
		return 0, false
	}
	officialTier, ok := upstreamExpressionTier(expr, 1, "base")
	if !ok || officialTier.InputPerMillionUSD == nil ||
		!officialTier.InputPerMillionUSD.Decimal().IsPositive() {
		return 0, false
	}
	officialInput := officialTier.InputPerMillionUSD.Float64()
	if officialInput <= 0 || math.IsNaN(channelInput) || math.IsInf(channelInput, 0) ||
		math.IsNaN(officialInput) || math.IsInf(officialInput, 0) {
		return 0, false
	}
	factor := channelInput / officialInput
	if factor <= 0 || factor >= 1 {
		return 0, false
	}
	return factor, true
}

// realChannelExprFactorForUterClaude is the isolated 优特-Claude converted-quote
// factor. It duplicates the conversion contract on purpose: no shared family
// helper is allowed to drift into Router or Bailian pricing.
func realChannelExprFactorForUterClaude(expr string, official model.ChannelOfficialPricing) (float64, bool) {
	var channelInput float64
	switch {
	case official.ChannelPrice != nil && official.ChannelPrice.InputPerMillionUSD != nil &&
		official.ChannelPrice.InputPerMillionUSD.Decimal().IsPositive():
		channelInput = official.ChannelPrice.InputPerMillionUSD.Float64()
	case len(official.ChannelPriceTiers) > 0 &&
		official.ChannelPriceTiers[0].InputPerMillionUSD != nil &&
		official.ChannelPriceTiers[0].InputPerMillionUSD.Decimal().IsPositive():
		channelInput = official.ChannelPriceTiers[0].InputPerMillionUSD.Float64()
	default:
		return 0, false
	}
	officialTier, ok := upstreamExpressionTier(expr, 1, "base")
	if !ok || officialTier.InputPerMillionUSD == nil ||
		!officialTier.InputPerMillionUSD.Decimal().IsPositive() {
		return 0, false
	}
	officialInput := officialTier.InputPerMillionUSD.Float64()
	if officialInput <= 0 || math.IsNaN(channelInput) || math.IsInf(channelInput, 0) ||
		math.IsNaN(officialInput) || math.IsInf(officialInput, 0) {
		return 0, false
	}
	factor := channelInput / officialInput
	if factor <= 0 || factor >= 1 {
		return 0, false
	}
	return factor, true
}

// realChannelExprFactorForUterGPT is the isolated 优特-GPT converted-quote factor.
func realChannelExprFactorForUterGPT(expr string, official model.ChannelOfficialPricing) (float64, bool) {
	var channelInput float64
	switch {
	case official.ChannelPrice != nil && official.ChannelPrice.InputPerMillionUSD != nil &&
		official.ChannelPrice.InputPerMillionUSD.Decimal().IsPositive():
		channelInput = official.ChannelPrice.InputPerMillionUSD.Float64()
	case len(official.ChannelPriceTiers) > 0 &&
		official.ChannelPriceTiers[0].InputPerMillionUSD != nil &&
		official.ChannelPriceTiers[0].InputPerMillionUSD.Decimal().IsPositive():
		channelInput = official.ChannelPriceTiers[0].InputPerMillionUSD.Float64()
	default:
		return 0, false
	}
	officialTier, ok := upstreamExpressionTier(expr, 1, "base")
	if !ok || officialTier.InputPerMillionUSD == nil ||
		!officialTier.InputPerMillionUSD.Decimal().IsPositive() {
		return 0, false
	}
	officialInput := officialTier.InputPerMillionUSD.Float64()
	if officialInput <= 0 || math.IsNaN(channelInput) || math.IsInf(channelInput, 0) ||
		math.IsNaN(officialInput) || math.IsInf(officialInput, 0) {
		return 0, false
	}
	factor := channelInput / officialInput
	if factor <= 0 || factor >= 1 {
		return 0, false
	}
	return factor, true
}

func resolveBatchBasePriceWithReferences(
	row model.ChannelModelPricing,
	basis string,
	refs map[string]map[string]float64,
) (batchBasePrice, string) {
	if basis == BatchPricingBasisCurrent {
		return resolveCurrentBatchBasePrice(row)
	}
	var official model.ChannelOfficialPricing
	parsedOfficial := false
	if strings.TrimSpace(row.NormalizedPricing) != "" {
		parsedOfficial = common.UnmarshalJsonStr(row.NormalizedPricing, &official) == nil
	}
	// ②优特官方价是 billing_expr 首档系数原值（CardOriginalPrice），与
	// ①官网官方价（权威参考链注入的 Tiers）严格分离。只有品牌渠道写入该
	// 字段；缺失时 fail-closed，绝不回退到官网官方价或上游系数。
	if basis == BatchPricingBasisUterOfficial {
		if !parsedOfficial || official.CardOriginalPrice == nil {
			return batchBasePrice{}, "uter official price unavailable"
		}
		// ②优特官方价是从 billing_expr 首档系数提取出来的，而表达式本身还
		// 带着 cache / 1h 缓存 / 图片 / 音频等全部维度。平面 tier 只有
		// input/output/cache 三档，拿它当基准会把 tiered_expr 降级成
		// per_1m_token，1h 缓存等维度当场消失（价格维度不齐全）。因此当同一
		// 行仍带可执行表达式时，用表达式做基准，让倍率缩放每一个系数：
		// p*2 + cc1h*4 在 0.3 倍率下得到 p*0.6 + cc1h*1.2，维度与比例都不变。
		if expr := strings.TrimSpace(official.BillingExpr); expr != "" &&
			official.ExpressionStatus == "EXECUTABLE" {
			return batchBasePrice{mode: model.ChannelPricingModeTieredExpr, expr: expr}, ""
		}
		// 任务型官方价(card_original_price 为 per_image / per_second 标量)的
		// 真实费用在 component_prices 里按分辨率/图像尺寸分档; 标量 per_unit_usd
		// 往往只是 input_token 价. 直接用 batchBaseFromTier 会把图像/视频主费
		// 降级成文本 per_call 价(实测 qwen-image-3.0-pro 0.0374/0.0749 的图像费
		// 被写成 0.0024 的 per_call). 与 ①官网官方价多档分支同构: 组件价能重建
		// 可执行表达式时优先用它做基准, 让规则缩放每一个分辨率系数; 无法重建时
		// fail-closed, 不静默退回文本标量.
		card := *official.CardOriginalPrice
		cardUnit := strings.ToLower(strings.TrimSpace(card.Unit))
		isTaskUnit := cardUnit == "per_image" || cardUnit == "per_second"
		if isTaskUnit && len(official.ComponentPrices) > 0 {
			if expr, ok := officialTaskExprFromComponents(official); ok {
				return batchBasePrice{mode: model.ChannelPricingModeTieredExpr, expr: expr}, ""
			}
			return batchBasePrice{}, "task price components cannot form an executable expression"
		}
		// ②卡片原价 tier 可能携带平面 ChannelInternalPricing 无法承载的维度
		// （缓存写 1h/12h、图片输出/图片缓存）。若这些维度有正数而本行又没有
		// 可执行表达式，直接 batchBaseFromTier 会把它们静默丢弃，写出一条
		// 维度残缺的销售价。此时从 card tier 现场组装一条等价可执行表达式，
		// 让批量倍率逐系数缩放，维度与比例都不变；无法组装则 fail-closed，
		// 绝不退回平面容器伪造"看起来齐全"的价格。
		if cardNeedsExpression(card) {
			expr := cardTierBillingExpr(card)
			normalized := NormalizeUpstreamExpression(expr)
			if expr == "" || !normalized.Executable {
				return batchBasePrice{}, "uter official price has dimensions a flat price cannot carry"
			}
			return batchBasePrice{mode: model.ChannelPricingModeTieredExpr, expr: normalized.Raw}, ""
		}
		return batchBaseFromTier(card)
	}
	// ③渠道原价是独立字段，绝不能从官方价或④渠道售价反推；缺失时
	// fail-closed，防止批量规则把未换算的上游系数当成真实基准。
	if basis == BatchPricingBasisChannelOriginal {
		if !parsedOfficial || official.ChannelOriginalPrice == nil {
			return batchBasePrice{}, "channel original price unavailable"
		}
		return batchBaseFromTier(*official.ChannelOriginalPrice)
	}
	// A genuine official tier beats an executable upstream expression. Without
	// this ordering a channel-quote expression stored beside an authoritative
	// reference would silently become the "official" basis again.
	if basis == BatchPricingBasisOfficial && parsedOfficial && len(official.Tiers) > 0 {
		switch official.PriceKind {
		case "", "OFFICIAL_ABSOLUTE", "OFFICIAL_RATIO", "OFFICIAL_LIST":
		default:
			return batchBasePrice{}, "official basis unavailable: " + strings.ToLower(strings.ReplaceAll(official.PriceKind, "_", " "))
		}
		if len(official.Tiers) > 1 {
			if expr, ok := officialBasisExprFromAutoDerivedSale(row); ok {
				return batchBasePrice{mode: model.ChannelPricingModeTieredExpr, expr: expr}, ""
			}
			// A multi-tier task price is not automatically ambiguous: Bailian
			// publishes image/audio/video quotes as one tier per resolution or
			// image-size range, and the official component prices already carry
			// every dimension needed to build an executable rule. Reuse the
			// same component-backed expression the single-tier branch uses so
			// an unscaled official_only row can be priced by the batch rule.
			// Rows whose components cannot form an executable expression still
			// fall through to review — never guess a flat price here.
			if expr, ok := officialTaskExprFromComponents(official); ok {
				return batchBasePrice{mode: model.ChannelPricingModeTieredExpr, expr: expr}, ""
			}
			return batchBasePrice{}, "multiple official price tiers require review"
		}
		base, reason := batchBaseFromTier(official.Tiers[0])
		if reason == "" {
			return base, ""
		}
		// A per-image quote keeps its amount in price components instead of a
		// scalar tier field, so the tier looks empty here and the model has no
		// sale price yet. Rebuild that quote as an expression rather than leaving
		// the model on an unscaled official price.
		if expr, ok := officialTaskExprFromComponents(official); ok {
			return batchBasePrice{mode: model.ChannelPricingModeTieredExpr, expr: expr}, ""
		}
		return batchBasePrice{}, reason
	}
	// A model priced by an executable upstream rule (image/audio/cache
	// dimensions) cannot be flattened to a single amount without losing those
	// dimensions. Hand the expression to the caller so a multiplicative rule
	// scales every coefficient and the price stays identical to the upstream.
	if parsedOfficial && strings.TrimSpace(official.BillingExpr) != "" &&
		official.ExpressionStatus == "EXECUTABLE" {
		if basis == BatchPricingBasisOfficial && !officialBillingExpressionSourceEligible(row, official) {
			// The row may be an older record written before the reference-tier
			// enrichment existed. Rebase it on the same gated P0/P1/P2 source
			// the pricing page uses instead of pricing against a gateway quote.
			if base, ok := batchBaseFromOfficialReference(row.ModelName, refs); ok {
				return base, ""
			}
			return batchBasePrice{}, "official basis unavailable: upstream channel expression is not a vendor official price"
		}
		expr := strings.TrimSpace(official.BillingExpr)
		if basis == BatchPricingBasisChannel {
			// Channel-basis expression scaling is channel-specific:
			// 优特-API / 优特-Claude / 优特-GPT use their own converted quotes;
			// 优特-Router uses only the upstream group ratio; 优特-Bailian and
			// unknown providers fail closed. No generic fallback exists.
			provider := strings.ToLower(strings.TrimSpace(row.Provider))
			var factor float64
			var factorOK bool
			switch provider {
			case UterAPIProviderID:
				factor, factorOK = realChannelExprFactorForUterAPI(expr, official)
			case UterClaudeProviderID:
				factor, factorOK = realChannelExprFactorForUterClaude(expr, official)
			case UterGPTProviderID:
				factor, factorOK = realChannelExprFactorForUterGPT(expr, official)
			}
			if factorOK {
				scaled, scaledOK := scaleBatchExpression(expr, factor)
				if !scaledOK {
					return batchBasePrice{}, "channel price could not be applied to the billing expression"
				}
				expr = scaled
			} else if provider == "uterroute" && official.DiscountRatio != nil &&
				*official.DiscountRatio > 0 && *official.DiscountRatio != 1 {
				scaled, ok := scaleBatchExpression(expr, *official.DiscountRatio)
				if !ok {
					return batchBasePrice{}, "channel discount could not be applied to the billing expression"
				}
				expr = scaled
			}
		}
		return batchBasePrice{mode: model.ChannelPricingModeTieredExpr, expr: expr}, ""
	}
	if basis == BatchPricingBasisChannel {
		// The purchase price is deliberately separate from the list price. A
		// row without one must not silently fall back to the official price.
		if parsedOfficial {
			switch {
			case len(official.ChannelPriceTiers) > 1:
				return batchBasePrice{}, "multiple channel price tiers require review"
			case len(official.ChannelPriceTiers) == 1:
				return batchBaseFromTier(official.ChannelPriceTiers[0])
			case official.ChannelPrice != nil:
				return batchBaseFromTier(*official.ChannelPrice)
			}
		}
	} else if base, ok := batchBaseFromOfficialReference(row.ModelName, refs); ok {
		return base, ""
	}

	var uterRoute UterRouteNormalizedPricing
	if strings.TrimSpace(row.NormalizedPricing) != "" {
		if err := common.UnmarshalJsonStr(row.NormalizedPricing, &uterRoute); err == nil {
			if uterRoute.Unit == "per_second" && uterRoute.ModelPrice != nil && *uterRoute.ModelPrice > 0 {
				return batchBasePrice{mode: model.ChannelPricingModePerSecond, perSecondUSD: uterRoute.ModelPrice}, ""
			}
			if uterRoute.Unit == "per_minute" && uterRoute.ModelPrice != nil && *uterRoute.ModelPrice > 0 {
				return batchBasePrice{mode: model.ChannelPricingModePerMinute, perMinuteUSD: uterRoute.ModelPrice}, ""
			}
			if basis == BatchPricingBasisOfficial {
				return batchBasePrice{}, "absolute official price unavailable (ratio-only upstream)"
			}
			if uterRoute.ModelRatio != nil && *uterRoute.ModelRatio > 0 {
				// A ratio is defined against the instance's quota-per-unit, not a
				// hard-coded 500000. Deriving it with a fixed multiplier silently
				// produced a wrong sale price on deployments with a different
				// quota basis. Refuse to guess when the basis is invalid.
				if common.QuotaPerUnit <= 0 {
					return batchBasePrice{}, "quota-per-unit basis is invalid; cannot derive price from ratio"
				}
				input := *uterRoute.ModelRatio * 1e6 / common.QuotaPerUnit
				base := batchBasePrice{mode: model.ChannelPricingModePerMillionTokens, inputUSD: &input}
				if uterRoute.CompletionRatio != nil && *uterRoute.CompletionRatio > 0 {
					output := input * *uterRoute.CompletionRatio
					base.outputUSD = &output
				}
				if uterRoute.CacheRatio != nil && *uterRoute.CacheRatio > 0 {
					cache := input * *uterRoute.CacheRatio
					base.cacheUSD = &cache
				}
				if uterRoute.CreateCacheRatio != nil && *uterRoute.CreateCacheRatio > 0 {
					cacheWrite := input * *uterRoute.CreateCacheRatio
					base.cacheWriteUSD = &cacheWrite
				}
				return base, ""
			}
			if uterRoute.ModelPrice != nil && *uterRoute.ModelPrice > 0 {
				return batchBasePrice{mode: model.ChannelPricingModePerCall, perCallUSD: uterRoute.ModelPrice}, ""
			}
		}
	}
	if basis == BatchPricingBasisChannel {
		return batchBasePrice{}, "no upstream purchase price for this model"
	}
	return batchBasePrice{}, "no absolute official price and no usable upstream ratio"
}

// resolveBatchDiscountPlusOfficialBase resolves the official half of a
// discount-plus rule from the same normalized row as the channel price.
// UterRoute stores absolute reference tiers for ratio-derived and historical
// prices together with a channel discount; the pricing page already shows
// those tiers as the model's official reference, so discount plus must use the
// same amounts instead of skipping the model. Rows from other providers keep
// the strict official-only guard: a bare quote or estimated ratio is not a
// vendor list price and must stay in review.
// batchUterRouteChannelOriginalBase reconstructs UterRoute's channel original
// price (detail-page base price, the undiscounted upstream directory price)
// from the stored channel sale price and the upstream group discount. It is
// the discount-plus add-on basis under the 2026-12-07 five-price contract:
// sale = channel_sale + channel_original × points = original × (group + points).
//
// Strictly UterRoute-only; other providers keep the official-reference basis.
// Fails closed when the discount, channel price, or its dimensions are absent
// or invalid — never guess an original price from a bare quote.
func batchUterRouteChannelOriginalBase(row model.ChannelModelPricing) (batchBasePrice, string) {
	if strings.TrimSpace(row.NormalizedPricing) == "" {
		return batchBasePrice{}, "UterRoute channel original unavailable: no normalized pricing"
	}
	var view model.ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(row.NormalizedPricing, &view); err != nil {
		return batchBasePrice{}, "UterRoute channel original unavailable: malformed pricing"
	}
	if view.ChannelPrice == nil {
		return batchBasePrice{}, "UterRoute channel original unavailable: no channel price"
	}
	// 六价唯一来源：②渠道原价已随 NormalizedPricing 落库时直接消费，
	// 禁止用 ④÷折扣二次反算（上游 price line 与 expr 系数漂移时会产生两套②）。
	// 仅当单位与渠道售价一致才采纳，避免把 token 形状基准用到 per-unit 模型；
	// 历史行没有落库②时仍按原路径反算，保持 fail-closed。
	for _, stored := range []*model.ChannelPricingTier{
		view.ChannelOriginalPrice,
		view.CardOriginalPrice,
	} {
		if stored == nil || !strings.EqualFold(strings.TrimSpace(stored.Unit), strings.TrimSpace(view.ChannelPrice.Unit)) {
			continue
		}
		if base, reason := batchBaseFromTier(*stored); reason == "" {
			return base, ""
		}
	}
	discount := 0.0
	if view.DiscountRatio != nil {
		discount = *view.DiscountRatio
	}
	if discount <= 0 || math.IsNaN(discount) || math.IsInf(discount, 0) {
		return batchBasePrice{}, "UterRoute channel original unavailable: no upstream group discount"
	}
	// Divide every stored sale dimension by the group discount to recover the
	// undiscounted channel original. Reuse batchBaseFromTier so all dimensions
	// (cache, image, audio, thinking, tiers) keep their exact upstream shape.
	original := *view.ChannelPrice
	unscale := func(m *model.Money) *model.Money {
		if m == nil {
			return nil
		}
		v := m.Float64() / discount
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return nil
		}
		out := model.MoneyFromFloat(v)
		return &out
	}
	original.InputPerMillionUSD = unscale(original.InputPerMillionUSD)
	original.OutputPerMillionUSD = unscale(original.OutputPerMillionUSD)
	original.CachePerMillionUSD = unscale(original.CachePerMillionUSD)
	original.CreateCachePerMillionUSD = unscale(original.CreateCachePerMillionUSD)
	original.CreateCache1hPerMillionUSD = unscale(original.CreateCache1hPerMillionUSD)
	original.CreateCache12hPerMillionUSD = unscale(original.CreateCache12hPerMillionUSD)
	original.PerUnitUSD = unscale(original.PerUnitUSD)
	if original.InputPerMillionUSD == nil && original.PerUnitUSD == nil {
		return batchBasePrice{}, "UterRoute channel original unavailable: no usable amount"
	}
	return batchBaseFromTier(original)
}

func resolveBatchDiscountPlusOfficialBase(row model.ChannelModelPricing) (batchBasePrice, string) {
	// 2026-12-07 五价口径（UterRoute 专用，Uter-API 不受影响）：discount_plus
	// 的加点基准是渠道原价②，不是官网原价①。上游只发布 ratio/分档价，没有
	// 独立的官网绝对价；UterRoute 的渠道原价 = 渠道售价③ / 上游分组折扣。
	// 这批 CHANNEL_RATIO/CHANNEL_QUOTE 行此前因拿不到官网价被整行跳过，导致
	// 优特价算不出、渠道无法发布。此处仅对 provider=uterroute 生效，从本行
	// NormalizedPricing 的 ChannelPrice + DiscountRatio 反算出渠道原价作为基准。
	if strings.TrimSpace(row.Provider) == "uterroute" {
		if base, reason := batchUterRouteChannelOriginalBase(row); reason == "" {
			return base, ""
		}
	}
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	if reason == "" {
		return base, ""
	}
	var official model.ChannelOfficialPricing
	if strings.TrimSpace(row.NormalizedPricing) == "" ||
		common.UnmarshalJsonStr(row.NormalizedPricing, &official) != nil {
		return batchBasePrice{}, reason
	}
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(row.PricingSource)), "uterroute-") {
		return batchBasePrice{}, reason
	}
	switch official.PriceKind {
	case "RATIO_ONLY", "HISTORICAL_SNAPSHOT", "DERIVED_FROM_RATIOS":
	default:
		return batchBasePrice{}, reason
	}
	if len(official.Tiers) == 0 {
		return batchBasePrice{}, reason
	}
	if len(official.Tiers) > 1 {
		return batchBasePrice{}, "multiple official price tiers require review"
	}
	if official.ChannelPrice == nil && len(official.ChannelPriceTiers) == 0 {
		return batchBasePrice{}, "discount plus needs a channel price on this reference row"
	}
	if official.DiscountRatio == nil || *official.DiscountRatio <= 0 {
		return batchBasePrice{}, "discount plus needs a channel discount ratio on this reference row"
	}
	return batchBaseFromTier(official.Tiers[0])
}

// batchBaseFromTier converts one normalized price tier without flattening or
// guessing: a shape it cannot express exactly is reported for review.
// cardNeedsExpression 判断一张②卡片原价 tier 是否携带平面 ChannelInternalPricing
// 结构无法承载的计费维度。这四项在平面结构里没有对应字段，若直接退回
// batchBaseFromTier 会被静默丢弃，造成销售价维度残缺。
func cardNeedsExpression(tier model.ChannelPricingTier) bool {
	return batchMoneyPositive(tier.CreateCache1hPerMillionUSD) ||
		batchMoneyPositive(tier.CreateCache12hPerMillionUSD) ||
		batchMoneyPositive(tier.ImageOutputPerMillionUSD) ||
		batchMoneyPositive(tier.ImageCachePerMillionUSD)
}

// cardTierBillingExpr 把一张②卡片原价 tier 组装成等价的可执行表达式，供
// cardNeedsExpression 命中时做批量定价基准。只覆盖平面结构能承载的维度之外
// 的补丁场景：input 必填，其余维度按正数写出，零价维度不写（等价缺省）。
// thinking/multi 等条件分支维度不由本函数处理——它们本就有对应的平面字段，
// 不会触发 cardNeedsExpression；若同时出现，这里写出的表达式不含它们，
// 调用方的 NormalizeUpstreamExpression 仍可执行，但会丢这些维度，因此
// 这类混合 tier 由 fail-closed 分支拒绝（见下方 thinking 检测）。
func cardTierBillingExpr(tier model.ChannelPricingTier) string {
	if tier.Unit != "per_1m_token" && tier.Unit != "per_1m_tokens" {
		return ""
	}
	if !batchMoneyPositive(tier.InputPerMillionUSD) {
		return ""
	}
	// 含条件分支维度的混合 tier 无法用无条件系数表达，交给调用方 fail-closed。
	if tier.ThinkingInputPerMillionUSD != nil || tier.ThinkingOutputPerMillionUSD != nil ||
		tier.ThinkingCachePerMillionUSD != nil || tier.ThinkingCreateCachePerMillionUSD != nil ||
		tier.MultiInputOutputPerMillionUSD != nil || tier.ThinkingMultiInputOutputPerMillionUSD != nil ||
		tier.ThinkingImageInputPerMillionUSD != nil {
		return ""
	}
	terms := []string{fmt.Sprintf("p * %s", formatMoneyExpr(tier.InputPerMillionUSD))}
	add := func(variable string, amount *model.Money) {
		if batchMoneyPositive(amount) {
			terms = append(terms, fmt.Sprintf("%s * %s", variable, formatMoneyExpr(amount)))
		}
	}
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
	return fmt.Sprintf(`tier("card_original", %s)`, strings.Join(terms, " + "))
}

func batchMoneyPositive(value *model.Money) bool {
	return value != nil && value.Decimal().IsPositive()
}

func formatMoneyExpr(value *model.Money) string {
	d := value.Decimal()
	places := int32(0)
	if d.Exponent() < 0 {
		places = -d.Exponent()
	}
	return d.StringFixed(places)
}

func batchBaseFromTier(tier model.ChannelPricingTier) (batchBasePrice, string) {
	switch tier.Unit {
	case "per_second":
		if tier.PerUnitUSD != nil && tier.PerUnitUSD.Decimal().IsPositive() {
			return batchBasePrice{mode: model.ChannelPricingModePerSecond, perSecondUSD: moneyFloatPtr(tier.PerUnitUSD)}, ""
		}
		return batchBasePrice{}, "per-second price is missing"
	case "per_minute":
		if tier.PerUnitUSD != nil && tier.PerUnitUSD.Decimal().IsPositive() {
			return batchBasePrice{mode: model.ChannelPricingModePerMinute, perMinuteUSD: moneyFloatPtr(tier.PerUnitUSD)}, ""
		}
		return batchBasePrice{}, "per-minute price is missing"
	}
	if tier.InputPerMillionUSD != nil && tier.PerUnitUSD != nil {
		return batchBasePrice{}, "ambiguous price shape requires review"
	}
	if tier.InputPerMillionUSD != nil && tier.InputPerMillionUSD.Decimal().IsPositive() {
		base := batchBasePrice{mode: model.ChannelPricingModePerMillionTokens, inputUSD: moneyFloatPtr(tier.InputPerMillionUSD)}
		base.outputUSD = moneyFloatPtr(tier.OutputPerMillionUSD)
		base.cacheUSD = moneyFloatPtr(tier.CachePerMillionUSD)
		base.cacheWriteUSD = moneyFloatPtr(tier.CreateCachePerMillionUSD)
		base.audioInputUSD = moneyFloatPtr(tier.AudioInputPerMillionUSD)
		base.audioOutputUSD = moneyFloatPtr(tier.AudioOutputPerMillionUSD)
		base.imageInputUSD = moneyFloatPtr(tier.ImageInputPerMillionUSD)
		base.thinkingInputUSD = moneyFloatPtr(tier.ThinkingInputPerMillionUSD)
		base.thinkingOutputUSD = moneyFloatPtr(tier.ThinkingOutputPerMillionUSD)
		base.thinkingCacheUSD = moneyFloatPtr(tier.ThinkingCachePerMillionUSD)
		base.thinkingCreateCacheUSD = moneyFloatPtr(tier.ThinkingCreateCachePerMillionUSD)
		base.thinkingImageInputUSD = moneyFloatPtr(tier.ThinkingImageInputPerMillionUSD)
		base.multiInputOutputUSD = moneyFloatPtr(tier.MultiInputOutputPerMillionUSD)
		base.thinkingMultiInputOutputUSD = moneyFloatPtr(tier.ThinkingMultiInputOutputPerMillionUSD)
		return base, ""
	}
	if tier.PerUnitUSD != nil && tier.PerUnitUSD.Decimal().IsPositive() {
		return batchBasePrice{mode: model.ChannelPricingModePerCall, perCallUSD: moneyFloatPtr(tier.PerUnitUSD)}, ""
	}
	return batchBasePrice{}, "price tier has no usable amount"
}

// resolveCurrentBatchBasePrice rebases on the channel's current sale price, so
// an operator can adjust what customers pay today without touching upstream
// quotes.
func resolveCurrentBatchBasePrice(row model.ChannelModelPricing) (batchBasePrice, string) {
	if strings.TrimSpace(row.InternalPricing) == "" {
		return batchBasePrice{}, "no current channel price"
	}
	var internal model.ChannelInternalPricing
	if err := common.UnmarshalJsonStr(row.InternalPricing, &internal); err != nil {
		return batchBasePrice{}, "current channel price cannot be parsed"
	}
	if len(internal.Tiers) > 0 {
		tiers := make([]batchBaseTier, 0, len(internal.Tiers))
		for _, tier := range internal.Tiers {
			tiers = append(tiers, batchBaseTier{
				name: tier.RangeName, timeBand: tier.TimeBand,
				minInput: tier.MinInputTokens, maxInput: tier.MaxInputTokens,
				inputUSD: moneyFloatPtr(tier.InputUSDPerMillion), outputUSD: moneyFloatPtr(tier.OutputUSDPerMillion),
				cacheUSD: moneyFloatPtr(tier.CacheUSDPerMillion), cacheWriteUSD: moneyFloatPtr(tier.CreateCacheUSDPerMillion),
				audioInputUSD: moneyFloatPtr(tier.AudioInputUSDPerMillion), audioOutputUSD: moneyFloatPtr(tier.AudioOutputUSDPerMillion),
				imageInputUSD:               moneyFloatPtr(tier.ImageInputUSDPerMillion),
				thinkingInputUSD:            moneyFloatPtr(tier.ThinkingInputUSDPerMillion),
				thinkingOutputUSD:           moneyFloatPtr(tier.ThinkingOutputUSDPerMillion),
				thinkingCacheUSD:            moneyFloatPtr(tier.ThinkingCacheUSDPerMillion),
				thinkingCreateCacheUSD:      moneyFloatPtr(tier.ThinkingCreateCacheUSDPerMillion),
				thinkingImageInputUSD:       moneyFloatPtr(tier.ThinkingImageInputUSDPerMillion),
				multiInputOutputUSD:         moneyFloatPtr(tier.MultiInputOutputUSDPerMillion),
				thinkingMultiInputOutputUSD: moneyFloatPtr(tier.ThinkingMultiInputOutputUSDPerMillion),
				unit:                        tier.Unit,
			})
		}
		return batchBasePrice{mode: model.ChannelPricingModeTieredTable, tiers: tiers}, ""
	}
	switch internal.Mode {
	case model.ChannelPricingModePerMillionTokens:
		if internal.InputUSDPerMillion == nil || !internal.InputUSDPerMillion.Decimal().IsPositive() {
			return batchBasePrice{}, "current channel price has no token input price"
		}
		audioInput := moneyFloatPtr(internal.AudioInputUSDPerMillion)
		if audioInput == nil && internal.AudioRatio != nil && *internal.AudioRatio > 0 &&
			internal.InputUSDPerMillion != nil {
			derived := *internal.AudioRatio * internal.InputUSDPerMillion.Float64()
			audioInput = &derived
		}
		audioOutput := moneyFloatPtr(internal.AudioOutputUSDPerMillion)
		if audioOutput == nil && internal.AudioCompletionRatio != nil && *internal.AudioCompletionRatio > 0 &&
			internal.OutputUSDPerMillion != nil {
			derived := *internal.AudioCompletionRatio * internal.OutputUSDPerMillion.Float64()
			audioOutput = &derived
		}
		return batchBasePrice{
			mode:          model.ChannelPricingModePerMillionTokens,
			inputUSD:      moneyFloatPtr(internal.InputUSDPerMillion),
			outputUSD:     moneyFloatPtr(internal.OutputUSDPerMillion),
			cacheUSD:      moneyFloatPtr(internal.CacheUSDPerMillion),
			cacheWriteUSD: moneyFloatPtr(internal.CreateCacheUSDPerMillion),
			audioInputUSD: audioInput, audioOutputUSD: audioOutput,
			imageInputUSD:               moneyFloatPtr(internal.ImageInputUSDPerMillion),
			thinkingInputUSD:            moneyFloatPtr(internal.ThinkingInputUSDPerMillion),
			thinkingOutputUSD:           moneyFloatPtr(internal.ThinkingOutputUSDPerMillion),
			thinkingCacheUSD:            moneyFloatPtr(internal.ThinkingCacheUSDPerMillion),
			thinkingCreateCacheUSD:      moneyFloatPtr(internal.ThinkingCreateCacheUSDPerMillion),
			thinkingImageInputUSD:       moneyFloatPtr(internal.ThinkingImageInputUSDPerMillion),
			multiInputOutputUSD:         moneyFloatPtr(internal.MultiInputOutputUSDPerMillion),
			thinkingMultiInputOutputUSD: moneyFloatPtr(internal.ThinkingMultiInputOutputUSDPerMillion),
		}, ""
	case model.ChannelPricingModePerCall:
		if internal.PerCallUSD == nil {
			return batchBasePrice{}, "current channel price has no per-call price"
		}
		return batchBasePrice{mode: model.ChannelPricingModePerCall, perCallUSD: moneyFloatPtr(internal.PerCallUSD)}, ""
	case model.ChannelPricingModePerSecond:
		if internal.PerSecondUSD == nil {
			return batchBasePrice{}, "current channel price has no per-second price"
		}
		return batchBasePrice{mode: model.ChannelPricingModePerSecond, perSecondUSD: moneyFloatPtr(internal.PerSecondUSD)}, ""
	case model.ChannelPricingModePerMinute:
		if internal.PerMinuteUSD == nil {
			return batchBasePrice{}, "current channel price has no per-minute price"
		}
		return batchBasePrice{mode: model.ChannelPricingModePerMinute, perMinuteUSD: moneyFloatPtr(internal.PerMinuteUSD)}, ""
	case model.ChannelPricingModeTieredExpr:
		if strings.TrimSpace(internal.BillingExpr) == "" {
			return batchBasePrice{}, "current channel price has no billing expression"
		}
		return batchBasePrice{mode: model.ChannelPricingModeTieredExpr, expr: strings.TrimSpace(internal.BillingExpr)}, ""
	default:
		return batchBasePrice{}, "current channel price has an unsupported mode"
	}
}

// primaryBatchPrice is the single amount used for margin and change
// comparisons: token input per 1M, per call, or per second.
func primaryBatchPrice(mode string, input, perCall, perSecond, perMinute *float64) *float64 {
	switch mode {
	case model.ChannelPricingModePerMillionTokens:
		return input
	case model.ChannelPricingModePerCall:
		return perCall
	case model.ChannelPricingModePerSecond:
		return perSecond
	case model.ChannelPricingModePerMinute:
		return perMinute
	}
	return nil
}

func pricingModeForUnit(unit string) string {
	switch unit {
	case "per_second":
		return model.ChannelPricingModePerSecond
	case "per_minute":
		return model.ChannelPricingModePerMinute
	case "", "per_1m_token":
		return model.ChannelPricingModePerMillionTokens
	default:
		return model.ChannelPricingModePerCall
	}
}

// resolvePurchasePrimaryPrice reads the upstream purchase price kept beside
// the official tiers. It never substitutes the list price for a missing
// purchase price.
func resolvePurchasePrimaryPrice(row model.ChannelModelPricing) *float64 {
	if primary := model.PurchaseCostPrimaryUSD(row.PurchasePricing); primary != nil {
		return moneyFloatPtr(primary)
	}
	raw := strings.TrimSpace(row.NormalizedPricing)
	if raw == "" {
		return nil
	}
	var official model.ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(raw, &official); err == nil && official.ChannelPrice != nil {
		tier := *official.ChannelPrice
		mode := pricingModeForUnit(tier.Unit)
		if mode == model.ChannelPricingModePerMillionTokens {
			return primaryBatchPrice(mode, moneyFloatPtr(tier.InputPerMillionUSD), nil, nil, nil)
		}
		if mode == model.ChannelPricingModePerSecond {
			return primaryBatchPrice(mode, nil, nil, moneyFloatPtr(tier.PerUnitUSD), nil)
		}
		if mode == model.ChannelPricingModePerMinute {
			return primaryBatchPrice(mode, nil, nil, nil, moneyFloatPtr(tier.PerUnitUSD))
		}
		return primaryBatchPrice(mode, nil, moneyFloatPtr(tier.PerUnitUSD), nil, nil)
	}
	var uterRoute UterRouteNormalizedPricing
	if err := common.UnmarshalJsonStr(raw, &uterRoute); err != nil {
		return nil
	}
	if uterRoute.Unit == "per_second" || uterRoute.Unit == "per_minute" {
		return uterRoute.ModelPrice
	}
	if uterRoute.ModelRatio != nil && *uterRoute.ModelRatio > 0 && common.QuotaPerUnit > 0 {
		input := *uterRoute.ModelRatio * 1e6 / common.QuotaPerUnit
		return &input
	}
	return uterRoute.ModelPrice
}

func resolveCurrentPrimaryPrice(row model.ChannelModelPricing) *float64 {
	raw := strings.TrimSpace(row.InternalPricing)
	if raw == "" {
		return nil
	}
	var internal model.ChannelInternalPricing
	if err := common.UnmarshalJsonStr(raw, &internal); err != nil {
		return nil
	}
	return primaryBatchPrice(internal.Mode, moneyFloatPtr(internal.InputUSDPerMillion), moneyFloatPtr(internal.PerCallUSD), moneyFloatPtr(internal.PerSecondUSD), moneyFloatPtr(internal.PerMinuteUSD))
}

func annotateBatchMargin(item *BatchPricingItem) {
	sale := primaryBatchPrice(item.Mode, item.InputUSD, item.PerCallUSD, item.PerSecondUSD, item.PerMinuteUSD)
	if sale == nil {
		return
	}
	if item.PreviousUSD != nil && *item.PreviousUSD > 0 {
		change := (*sale - *item.PreviousUSD) / *item.PreviousUSD * 100
		item.ChangePercent = &change
	}
	if item.PurchaseUSD != nil && *sale > 0 {
		margin := *sale - *item.PurchaseUSD
		rate := margin / *sale
		item.MarginUSD = &margin
		item.MarginRate = &rate
	}
}

// batchPriceScale is the canonical precision of a stored sale price. Both
// Dry Run and Apply round at this single point, after the decimal rule has
// been evaluated, so the preview and the written contract cannot diverge.
const batchPriceScale int32 = 10

// applyBatchRuleDecimal is the single arithmetic kernel for batch pricing.
// Money is decimal-backed; keeping the rule evaluation in decimal avoids
// float64 drift on tiny prices and on repeated syncs (e.g. ten 10% markups).
func applyBatchRuleDecimal(base decimal.Decimal, mode string, value decimal.Decimal) (decimal.Decimal, bool) {
	var out decimal.Decimal
	switch mode {
	case BatchPricingModeDiscount, BatchPricingModeMultiply:
		out = base.Mul(value)
	case BatchPricingModeMarkup:
		out = base.Mul(decimal.NewFromInt(1).Add(value))
	case BatchPricingModeAdd:
		out = base.Add(value)
	case BatchPricingModeFixed:
		out = value
	case BatchPricingModeNone:
		out = base
	default:
		return decimal.Zero, false
	}
	if out.IsNegative() {
		return decimal.Zero, false
	}
	return out, true
}

func applyBatchRule(base float64, mode string, value float64) (float64, bool) {
	if math.IsNaN(base) || math.IsInf(base, 0) || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	out, ok := applyBatchRuleDecimal(decimal.NewFromFloat(base), mode, decimal.NewFromFloat(value))
	if !ok {
		return 0, false
	}
	result, _ := roundPriceDecimal(out).Float64()
	if math.IsNaN(result) || math.IsInf(result, 0) || result < 0 {
		return 0, false
	}
	return result, true
}

// validateBatchRule enforces the finite/non-negative contract shared by the
// base batch rule and per-tier overrides.
func validateBatchRule(mode string, value float64) error {
	switch mode {
	case BatchPricingModeDiscount, BatchPricingModeMultiply, BatchPricingModeFixed:
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("%s: value must be a finite number", RuleReasonValueInvalid)
		}
		// Zero would price every selected model as free; that is never a
		// plausible operator-intended automatic sale price.
		if value <= 0 {
			return fmt.Errorf("%s: value must be greater than zero", RuleReasonValueInvalid)
		}
	case BatchPricingModeMarkup, BatchPricingModeAdd, BatchPricingModeDiscountPlus:
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("%s: value must be a finite number", RuleReasonValueInvalid)
		}
	case BatchPricingModeNone:
		return nil
	default:
		return fmt.Errorf("%s: mode must be discount, markup, discount plus, multiply, add, fixed or none", RuleReasonModeUnsupported)
	}
	if math.Abs(value) > maxBatchPricingRuleValue {
		return fmt.Errorf("%s: value is outside the supported pricing range", RuleReasonValueInvalid)
	}
	return nil
}

// validateBatchDimensionValues 校验方案 §6.4 的逐维度倍率声明。
// 未知维度名、非法数值一律拒绝；空 map 表示「沿用全局倍率」，是历史配置
// 的合法形态。
func validateBatchDimensionValues(mode string, values map[string]float64) error {
	for dimension, value := range values {
		name := strings.TrimSpace(dimension)
		if name == "" {
			return fmt.Errorf("%s: dimension name must not be empty", RuleReasonDimensionInvalid)
		}
		if !slices.Contains(BatchPricingDimensions, name) {
			return fmt.Errorf("%s: unknown price dimension %q", RuleReasonDimensionInvalid, name)
		}
		if err := validateBatchRule(mode, value); err != nil {
			return fmt.Errorf("dimension %s: %w", name, err)
		}
	}
	return nil
}

// batchDimensionValue 返回某维度实际生效的倍率：显式声明优先，缺省沿用
// 全局值。这是「Input 倍率不得套用到 Output/Cache」的唯一取值入口。
func batchDimensionValue(values map[string]float64, dimension string, fallback float64) float64 {
	if len(values) == 0 {
		return fallback
	}
	if value, ok := values[dimension]; ok {
		return value
	}
	return fallback
}

// resolveBatchTierDimensionValue 是档位倍率的唯一取值入口。
// 档位规则一旦命中，其 DimensionValues 就是一套独立声明：声明过的维度用
// 档位逐维倍率，未声明的维度用档位全局倍率；绝不继承批量逐维倍率，否则
// 档位规则无法完整表达自己的覆盖意图。只有档位规则未命中时才回落到批量
// 逐维倍率 / 批量全局倍率。
func resolveBatchTierDimensionValue(
	matchedTierRule *BatchTierRule,
	batchDimensionValues map[string]float64,
	batchValue float64,
	dimension string,
) float64 {
	if matchedTierRule != nil {
		return batchDimensionValue(
			matchedTierRule.DimensionValues,
			dimension,
			matchedTierRule.Value,
		)
	}

	return batchDimensionValue(
		batchDimensionValues,
		dimension,
		batchValue,
	)
}

// ClassifyModelCategory is a name-based fallback for model-type scopes. It is
// deliberately labelled heuristic: the authoritative type still comes from
// model metadata and the task plugin schema.
func ClassifyModelCategory(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "embedding"), strings.Contains(lower, "embed"):
		return "embedding"
	case strings.Contains(lower, "tts"), strings.Contains(lower, "asr"),
		strings.Contains(lower, "whisper"), strings.Contains(lower, "speech"),
		strings.Contains(lower, "cosyvoice"), strings.Contains(lower, "sensevoice"),
		strings.Contains(lower, "paraformer"), strings.Contains(lower, "audio"):
		return "audio"
	case strings.Contains(lower, "video"), strings.Contains(lower, "t2v"),
		strings.Contains(lower, "i2v"), strings.Contains(lower, "kf2v"),
		strings.Contains(lower, "s2v"), strings.Contains(lower, "sora"),
		strings.Contains(lower, "veo"), strings.Contains(lower, "kling"):
		return "video"
	case strings.Contains(lower, "image"), strings.Contains(lower, "dall-e"),
		strings.Contains(lower, "flux"), strings.Contains(lower, "seedream"),
		strings.Contains(lower, "wanx"), strings.Contains(lower, "z-image"):
		return "image"
	default:
		return "text"
	}
}

func manualModelPrice(row model.ChannelModelPricing) bool {
	if row.PricingStatus != model.ChannelPricingStatusConfigured || strings.TrimSpace(row.InternalPricing) == "" {
		return false
	}
	var internal model.ChannelInternalPricing
	if err := common.UnmarshalJsonStr(row.InternalPricing, &internal); err != nil {
		// 无法解析的人工价格 JSON 必须 fail-closed，不能被自动覆盖。
		return true
	}
	// 所有权只由持久化的 owner / Source 决定。Note 是用户可编辑的备注，
	// 不能作为价格所有权证据；此前"Note 以 batch: 开头即视为可覆盖"的
	// 判据让人工售价可以通过改备注被自动更新绕过，现已统一到权威判据。
	// 人工、审批、批量以及来源未知的历史售价一律受保护。
	return model.PricingOwnerBlocksBatchRule(row.PricingOwner, internal.Source)
}

// matchesAnyFilter treats an empty filter list as "no restriction" and
// compares case-insensitively, because providers and regions are typed by hand
// in the UI while the database stores the normalized value.
func matchesAnyFilter(value string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, candidate := range allowed {
		if strings.EqualFold(strings.TrimSpace(candidate), strings.TrimSpace(value)) {
			return true
		}
	}
	return false
}

func internalPricingMode(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	var pricing model.ChannelInternalPricing
	if err := common.UnmarshalJsonStr(raw, &pricing); err != nil {
		return ""
	}
	return pricing.Mode
}

func matchesModelPrefixes(name string, prefixes []string) bool {
	lowerName := strings.ToLower(name)
	for _, prefix := range prefixes {
		if strings.HasPrefix(lowerName, prefix) {
			return true
		}
	}
	return false
}

// roundPriceDecimal rounds at the one canonical scale. Half values round away
// from zero (shopspring decimal's default), matching the previous math.Round
// contract without a float multiply/divide round trip.
func roundPriceDecimal(value decimal.Decimal) decimal.Decimal {
	return value.Round(batchPriceScale)
}

func roundPrice(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return value
	}
	rounded, ok := roundPriceDecimal(decimal.NewFromFloat(value)).Float64()
	if !ok || math.IsNaN(rounded) || math.IsInf(rounded, 0) {
		return value
	}
	return rounded
}

// ChannelPricingSchedule is the per-channel "apply this rule after each
// official catalog sync" setting.
type ChannelPricingSchedule struct {
	Enabled          bool    `json:"enabled"`
	Basis            string  `json:"basis"`
	Mode             string  `json:"mode"`
	Value            float64 `json:"value"`
	ApplyOnSync      bool    `json:"apply_on_sync"`
	IntervalMinutes  int     `json:"interval_minutes"`
	ReviewMode       string  `json:"review_mode"`       // auto | manual
	ThresholdPercent float64 `json:"threshold_percent"` // manual review above this absolute change

	// ModelListMode decides whether automatic updates may add or remove models
	// on the channel. It is an explicit opt-in: manual keeps the operator's
	// selection as an absolute boundary, upstream mirrors the upstream model
	// list. An absent or unknown value always fails closed to manual.
	ModelListMode string `json:"model_list_mode"`

	// DetectionIntervalMinutes is the per-channel cadence for upstream model
	// detection. Zero keeps the legacy global task interval.
	DetectionIntervalMinutes int `json:"detection_interval_minutes"`

	// Independent price sync cadences in minutes. Zero uses the defaults below.
	// ModelSyncIntervalMinutes is accepted for backward compatibility but no
	// longer schedules model additions: the upstream model detection task is
	// the single owner of the channel model list.
	ModelSyncIntervalMinutes    int `json:"model_sync_interval_minutes"`
	OfficialSyncIntervalMinutes int `json:"official_sync_interval_minutes"`
	ChannelSyncIntervalMinutes  int `json:"channel_sync_interval_minutes"`
}

const (
	// Channel create/edit automatic updates only refresh the upstream catalogue
	// and price tables — they do NOT call a metered upstream API key. They must
	// stay fast so a changed upstream price is reflected quickly. The 30-day
	// default belongs exclusively to 管理-监测, whose probe calls consume tokens
	// (upstream-monitor-form.ts / upstream_monitor_sync.go); it is a different
	// feature and must never be applied here.
	DefaultModelSyncIntervalMinutes    = 10 // 10 minutes
	DefaultOfficialSyncIntervalMinutes = 10 // 10 minutes
	DefaultChannelSyncIntervalMinutes  = 10 // 10 minutes

	// maxBatchPricingRuleValue caps operator-entered rule values. A larger
	// finite value can still overflow downstream price arithmetic, and has no
	// plausible pricing meaning for per-million-token amounts.
	maxBatchPricingRuleValue = 1e9
	// maxChannelPricingIntervalMinutes caps every cadence at one year so an
	// accidental huge integer cannot overflow scheduler durations.
	maxChannelPricingIntervalMinutes = 365 * 24 * 60
)

const (
	ChannelModelListModeManual   = "manual"
	ChannelModelListModeUpstream = "upstream"
	// ChannelModelListModeReview detects upstream changes but applies none of
	// them automatically: every add and remove stays staged for operator review.
	ChannelModelListModeReview = "review"
)

// normalizeChannelModelListMode fails closed: only explicit upstream/review
// values opt a channel out of the manual boundary; unknown values stay manual.
func normalizeChannelModelListMode(mode string) string {
	trimmed := strings.ToLower(strings.TrimSpace(mode))
	if trimmed == ChannelModelListModeUpstream {
		return ChannelModelListModeUpstream
	}
	if trimmed == ChannelModelListModeReview {
		return ChannelModelListModeReview
	}
	return ChannelModelListModeManual
}

// UpstreamSyncPolicy is the single decision contract for the channel wizard's
// "Detection & updates" panel. Every path that changes a channel's model list
// must resolve its decision here instead of reading the legacy
// upstream_model_update_* switches directly.
//
// The 2026-12-10 user ruling defines the two reporting modes:
//   - manual: never add upstream models outside the operator's selection, but
//     do remove selected models that the upstream catalogue no longer offers;
//   - upstream: mirror the catalogue in both directions (additions and
//     removals share one condition);
//   - review: detect and stage everything, apply nothing automatically.
type UpstreamSyncPolicy struct {
	Enabled                  bool
	Mode                     string
	DetectionIntervalMinutes int
}

// ResolveUpstreamSyncPolicy is the only authority that decides whether a
// channel's model list may change. Missing schedule, disabled updates and
// unknown modes fail closed to a disabled manual policy.
func ResolveUpstreamSyncPolicy(channelID int) UpstreamSyncPolicy {
	if channelID <= 0 {
		return UpstreamSyncPolicy{Mode: ChannelModelListModeManual}
	}
	schedule, explicit := GetChannelPricingSchedule(channelID)
	if !explicit || !schedule.Enabled {
		return UpstreamSyncPolicy{Mode: ChannelModelListModeManual}
	}
	return UpstreamSyncPolicy{
		Enabled:                  true,
		Mode:                     normalizeChannelModelListMode(schedule.ModelListMode),
		DetectionIntervalMinutes: schedule.DetectionIntervalMinutes,
	}
}

// RemoveStaleSelectedModels reports whether selections missing from a
// successful upstream catalogue fetch must be removed. It deliberately holds
// for manual as well as upstream: a dead model must not remain routable just
// because the operator picked it earlier.
func (p UpstreamSyncPolicy) RemoveStaleSelectedModels() bool {
	return p.Enabled && p.Mode != ChannelModelListModeReview
}

// AddNewUpstreamModels reports whether newly discovered upstream models may
// be added. This is the explicit upstream opt-in only.
func (p UpstreamSyncPolicy) AddNewUpstreamModels() bool {
	return p.Enabled && p.Mode == ChannelModelListModeUpstream
}

// ChannelAutoModelListSyncEnabled reports whether the operator explicitly
// chose to mirror the upstream model list for this channel.
func ChannelAutoModelListSyncEnabled(channelID int) bool {
	return ResolveUpstreamSyncPolicy(channelID).AddNewUpstreamModels()
}

// EffectiveIntervals fills zero values with the documented defaults.
func (s ChannelPricingSchedule) EffectiveIntervals() (model, official, channel int) {
	model, official, channel = s.ModelSyncIntervalMinutes, s.OfficialSyncIntervalMinutes, s.ChannelSyncIntervalMinutes
	if model <= 0 {
		model = DefaultModelSyncIntervalMinutes
	}
	if official <= 0 {
		official = DefaultOfficialSyncIntervalMinutes
	}
	if channel <= 0 {
		channel = DefaultChannelSyncIntervalMinutes
	}
	return model, official, channel
}

// normalizeChannelPricingSchedule fills zero-value or legacy fields with the
// same defaults the UI uses. A channel that never saved a cadence used to be
// read back as {"basis":"","mode":""}; the UI merged those empty strings over
// its defaults, and enabling the schedule then failed with
// "basis must be official, channel or current".
func normalizeChannelPricingSchedule(schedule ChannelPricingSchedule) ChannelPricingSchedule {
	schedule.Basis = strings.TrimSpace(schedule.Basis)
	if schedule.Basis == "" {
		schedule.Basis = BatchPricingBasisOfficial
	}
	schedule.Mode = strings.TrimSpace(schedule.Mode)
	if schedule.Mode == "" {
		schedule.Mode = BatchPricingModeMultiply
		if schedule.Value == 0 {
			schedule.Value = 0.6
		}
	}
	schedule.ReviewMode = strings.TrimSpace(schedule.ReviewMode)
	if schedule.ReviewMode == "" {
		schedule.ReviewMode = "auto"
	}
	schedule.ModelListMode = normalizeChannelModelListMode(schedule.ModelListMode)
	return schedule
}

// ChannelPricingScheduleSetting persists schedules by channel ID.
type ChannelPricingScheduleSetting struct {
	Channels map[string]ChannelPricingSchedule `json:"channels"`
}

const ChannelPricingScheduleKey = model.ChannelPricingScheduleOptionKey

// GetChannelPricingSchedule returns one channel's schedule.
// channelPricingScheduleMutex serializes the read-modify-write of the shared
// schedule option so concurrent API writes cannot drop each other's entries.
var channelPricingScheduleMutex sync.Mutex

func GetChannelPricingSchedule(channelID int) (ChannelPricingSchedule, bool) {
	channelPricingScheduleMutex.Lock()
	defer channelPricingScheduleMutex.Unlock()
	raw := strings.TrimSpace(common.GetOption(ChannelPricingScheduleKey))
	if raw == "" || channelID <= 0 {
		return ChannelPricingSchedule{}, false
	}
	var setting ChannelPricingScheduleSetting
	if err := common.UnmarshalJsonStr(raw, &setting); err != nil {
		return ChannelPricingSchedule{}, false
	}
	schedule, ok := setting.Channels[fmt.Sprintf("%d", channelID)]
	return normalizeChannelPricingSchedule(schedule), ok
}

// DefaultChannelPricingSchedule is the cadence/review fallback for a channel
// with no stored schedule. It deliberately carries no price rule: the rule
// saved by the operator in the channel create/edit pricing panel
// (batch_pricing_config) is the only automatic sale-price authority. Hidden
// schedule entries may only provide cadence, enablement and review behavior.
func DefaultChannelPricingSchedule() ChannelPricingSchedule {
	return ChannelPricingSchedule{
		Enabled:       true,
		ApplyOnSync:   false,
		Mode:          BatchPricingModeNone,
		ReviewMode:    "auto",
		ModelListMode: ChannelModelListModeManual,
	}
}

// DefaultModelListModeForChannelType mirrors the frontend default: Uter-owned
// relay channels follow the upstream model list, every other channel
// (including Alibaba Bailian) keeps the operator's manual selection. Unknown
// types fail closed to manual.
//
// ISOLATION CONTRACT: each channel owns one explicit case. Do not replace this
// switch with a shared family predicate — a change to UterRoute (65) must not
// alter the default for Uter-Claude (66) or Uter-GPT (67), and vice versa.
func DefaultModelListModeForChannelType(channelType int) string {
	switch channelType {
	case constant.ChannelTypeUterRoute:
		return ChannelModelListModeUpstream
	case constant.ChannelTypeUterAPI:
		return ChannelModelListModeUpstream
	case constant.ChannelTypeUterClaude:
		return ChannelModelListModeUpstream
	case constant.ChannelTypeUterGPT:
		return ChannelModelListModeUpstream
	default:
		return ChannelModelListModeManual
	}
}

// DefaultScheduleForChannelType returns the full automatic-update default for
// a channel type: 10-minute price cadences and the type-aware model-list mode.
// It is used by creation and by the startup migration that normalizes existing
// channels, so new and pre-existing channels share one authoritative default.
func DefaultScheduleForChannelType(channelType int) ChannelPricingSchedule {
	schedule := DefaultChannelPricingSchedule()
	schedule.ModelListMode = DefaultModelListModeForChannelType(channelType)
	schedule.OfficialSyncIntervalMinutes = DefaultOfficialSyncIntervalMinutes
	schedule.ChannelSyncIntervalMinutes = DefaultChannelSyncIntervalMinutes
	return schedule
}

const channelManualBatchPricingConfigKey = "batch_pricing_config"

// channelManualBatchPricingConfig mirrors the settings block saved by the
// Configure prices panel. It is deliberately kept in the service layer so the
// automatic sync tasks can apply exactly the rule the operator saved instead
// of the hidden basis/mode/value carried by ChannelPricingSchedule.
type channelManualBatchPricingConfig struct {
	Basis string `json:"basis"`
	// BasePriceKind 是方案 §6.2 要求的显式基准声明（OFFICIAL_PRICE/UPSTREAM_QUOTE/
	// PURCHASE_COST/MANUAL_BASE_PRICE）。omitempty 保证历史配置继续可读。
	BasePriceKind     string   `json:"base_price_kind,omitempty"`
	Mode              string   `json:"mode"`
	Value             any      `json:"value"`
	Scope             string   `json:"scope"`
	Prefixes          string   `json:"prefixes"`
	Category          string   `json:"category"`
	SelectedModels    []string `json:"selected_models"`
	FilterProviders   string   `json:"filter_providers"`
	FilterRegions     string   `json:"filter_regions"`
	FilterDeployments string   `json:"filter_deployments"`
	FilterSources     string   `json:"filter_sources"`
	FilterModes       string   `json:"filter_modes"`
	Dimensions        []string `json:"dimensions"`
	// DimensionValues 是方案 §6.4 的逐维度倍率声明；缺省时各维度沿用 Value。
	DimensionValues map[string]float64 `json:"dimension_values,omitempty"`
	// 方案 §4.3 四层倍率声明。历史配置无这些键时按 1 处理；显式非法值拒绝，
	// 不能因为 omitempty 或默认值被洗成合法倍率。
	UpstreamGroupRatio   *float64 `json:"upstream_group_ratio,omitempty"`
	UserGroupRatio       *float64 `json:"user_group_ratio,omitempty"`
	AccountDiscountRatio *float64 `json:"account_discount_ratio,omitempty"`
	UterSaleMultiplier   *float64 `json:"uter_sale_multiplier,omitempty"`
	TierRulesText        string   `json:"tier_rules_text"`
	OverwriteManual      bool     `json:"overwrite_manual"`
	MinMarginPercent     any      `json:"min_margin_percent"`
	ProtectionMode       string   `json:"protection_mode"`
	ApprovalNote         string   `json:"approval_note"`
}

type channelManualBatchPricingRule struct {
	basis       string
	mode        string
	value       float64
	valid       bool
	ratioLayers model.RatioLayers
}

// ratioLayers returns the operator's explicit §4.3 declarations. A missing key
// stays nil so the model layer can distinguish "not configured" from an
// explicit 1; legacy configs therefore keep exactly the old numeric behavior.
func (c channelManualBatchPricingConfig) ratioLayers() model.RatioLayers {
	return model.RatioLayers{
		UpstreamGroupRatio:   c.UpstreamGroupRatio,
		UserGroupRatio:       c.UserGroupRatio,
		AccountDiscountRatio: c.AccountDiscountRatio,
		UterSaleMultiplier:   c.UterSaleMultiplier,
	}
}

// resolvedSaleMultiplier mirrors the batch rule's effective sale multiplier
// into the declaration set without changing the amount the engine applies.
// Add/fixed/discount_plus/none are not pure multipliers and stay at 1.
func resolvedSaleMultiplier(mode string, value float64) float64 {
	switch mode {
	case BatchPricingModeDiscount, BatchPricingModeMultiply:
		return value
	case BatchPricingModeMarkup:
		return 1 + value
	default:
		return 1
	}
}

func loadChannelManualBatchPricingConfig(channelID int) (channelManualBatchPricingConfig, bool) {
	var config channelManualBatchPricingConfig
	if channelID <= 0 || model.DB == nil {
		return config, false
	}
	channel, err := model.GetChannelByIDForPricing(channelID, true)
	if err != nil || channel == nil {
		return config, false
	}
	var settings map[string]any
	if err := common.UnmarshalJsonStr(channel.OtherSettings, &settings); err != nil || settings == nil {
		return config, false
	}
	raw, ok := settings[channelManualBatchPricingConfigKey]
	if !ok || raw == nil {
		return config, false
	}
	switch typed := raw.(type) {
	case map[string]any:
		data, err := common.Marshal(typed)
		if err != nil {
			return channelManualBatchPricingConfig{}, true
		}
		if err := common.UnmarshalJsonStr(string(data), &config); err != nil {
			return channelManualBatchPricingConfig{}, true
		}
		return config, true
	case string:
		if err := common.UnmarshalJsonStr(typed, &config); err != nil {
			return channelManualBatchPricingConfig{}, true
		}
		return config, true
	default:
		return channelManualBatchPricingConfig{}, true
	}
}

func manualPricingFloat(value any) (float64, bool) {
	finite := func(parsed float64) (float64, bool) {
		if math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			return 0, false
		}
		return parsed, true
	}
	switch typed := value.(type) {
	case float64:
		return finite(typed)
	case float32:
		return finite(float64(typed))
	case int:
		return finite(float64(typed))
	case int64:
		return finite(float64(typed))
	case uint64:
		return finite(float64(typed))
	case string:
		trimmed := strings.TrimSpace(typed)
		if trimmed == "" {
			return 0, false
		}
		// strconv.ParseFloat accepts the literal "NaN"/"Inf" with a nil error;
		// those values must never reach the pricing engine or a margin floor.
		parsed, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return 0, false
		}
		return finite(parsed)
	default:
		return 0, false
	}
}

// copyDimensionValues 复制逐维倍率声明，避免调用方修改共享 map。
func copyDimensionValues(values map[string]float64) map[string]float64 {
	if len(values) == 0 {
		return nil
	}
	out := make(map[string]float64, len(values))
	for dimension, value := range values {
		out[dimension] = value
	}
	return out
}

func normalizeManualBatchPricingRule(config channelManualBatchPricingConfig) channelManualBatchPricingRule {
	basis := strings.ToLower(strings.TrimSpace(config.Basis))
	mode := strings.ToLower(strings.TrimSpace(config.Mode))
	value, ok := manualPricingFloat(config.Value)
	rule := channelManualBatchPricingRule{basis: basis, mode: mode, value: value, valid: ok}
	if !ok || !isValidBatchPricingBasis(basis) {
		rule.valid = false
		return rule
	}
	if validateBatchRule(mode, value) != nil {
		rule.valid = false
		return rule
	}
	if mode == BatchPricingModeDiscountPlus && basis == BatchPricingBasisCurrent {
		rule.valid = false
	}
	layers := config.ratioLayers()
	if layers.UterSaleMultiplier == nil {
		resolved := resolvedSaleMultiplier(mode, value)
		layers.UterSaleMultiplier = &resolved
	}
	if _, err := model.ResolveRatioLayers(layers); err != nil {
		rule.valid = false
	}
	rule.ratioLayers = layers
	return rule
}

func splitManualBatchPricingList(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	parts := strings.FieldsFunc(trimmed, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r'
	})
	result := make([]string, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		result = append(result, item)
	}
	return result
}

func uniqueBatchPricingModels(models []string) []string {
	out := make([]string, 0, len(models))
	seen := make(map[string]bool, len(models))
	for _, name := range models {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out
}

// manualBatchPricingOptions converts the operator's saved rule into the exact
// batch engine options. Automatic sync always keeps OverwriteManual false and
// limits Models to what actually changed, while respecting the saved scope,
// filters, dimensions, margin floor and tier rules.
func manualBatchPricingOptions(config channelManualBatchPricingConfig, models []string, rule channelManualBatchPricingRule) (BatchPricingOptions, bool) {
	if !rule.valid {
		return BatchPricingOptions{}, false
	}
	models = uniqueBatchPricingModels(models)
	// The batch engine treats an empty Models list as "every priced row".
	// Automatic syncs must never use that interpretation: they may only touch
	// the models the operator selected and that actually changed.
	if len(models) == 0 {
		return BatchPricingOptions{
			Mode:        BatchPricingModeNone,
			ScopeReason: ruleReason(RuleReasonScopeEmpty, "no changed models"),
		}, false
	}
	options := BatchPricingOptions{
		Models:          append([]string(nil), models...),
		Basis:           rule.basis,
		BasePriceKind:   strings.TrimSpace(config.BasePriceKind),
		Mode:            rule.mode,
		Value:           rule.value,
		RatioLayers:     rule.ratioLayers,
		DimensionValues: copyDimensionValues(config.DimensionValues),
		Providers:       splitManualBatchPricingList(config.FilterProviders),
		Regions:         splitManualBatchPricingList(config.FilterRegions),
		Deployments:     splitManualBatchPricingList(config.FilterDeployments),
		PricingSources:  splitManualBatchPricingList(config.FilterSources),
		Modes:           splitManualBatchPricingList(config.FilterModes),
		Dimensions:      append([]string(nil), config.Dimensions...),
		ProtectionMode:  strings.TrimSpace(config.ProtectionMode),
	}
	switch strings.ToLower(strings.TrimSpace(config.Scope)) {
	case "", "all":
	case "models":
		selected := make(map[string]bool, len(config.SelectedModels))
		for _, name := range config.SelectedModels {
			if name = strings.TrimSpace(name); name != "" {
				selected[name] = true
			}
		}
		if len(selected) == 0 {
			return BatchPricingOptions{}, false
		}
		limited := make([]string, 0, len(models))
		for _, name := range models {
			if selected[name] {
				limited = append(limited, name)
			}
		}
		// The batch engine treats an empty Models list as "all models". An
		// explicit selected-model scope with no overlap must therefore be a
		// no-op, never an implicit reprice of the whole channel.
		if len(limited) == 0 {
			return BatchPricingOptions{
				Mode: BatchPricingModeNone,
				ScopeReason: ruleReason(
					RuleReasonScopeMismatch,
					"no changed model matches the selected model scope",
				),
			}, false
		}
		options.Models = limited
	case "prefix":
		prefixes := splitManualBatchPricingList(config.Prefixes)
		if len(prefixes) == 0 {
			return BatchPricingOptions{}, false
		}
		options.ModelPrefixes = prefixes
	case "category":
		category := strings.TrimSpace(config.Category)
		if category == "" {
			return BatchPricingOptions{}, false
		}
		options.ModelCategories = []string{category}
	default:
		return BatchPricingOptions{}, false
	}
	if options.ProtectionMode == "" {
		options.ProtectionMode = BatchProtectionModePartial
	}
	if options.ProtectionMode != BatchProtectionModeStrict &&
		options.ProtectionMode != BatchProtectionModePartial &&
		options.ProtectionMode != BatchProtectionModeApproval {
		return BatchPricingOptions{}, false
	}
	if options.ProtectionMode == BatchProtectionModeApproval {
		options.ApprovalNote = strings.TrimSpace(config.ApprovalNote)
	}
	if text := strings.TrimSpace(config.TierRulesText); text != "" {
		var tierRules []BatchTierRule
		if err := common.UnmarshalJsonStr(text, &tierRules); err != nil || tierRules == nil {
			return BatchPricingOptions{}, false
		}
		options.TierRules = tierRules
	}
	if marginValueConfigured(config.MinMarginPercent) {
		raw, ok := manualPricingFloat(config.MinMarginPercent)
		if !ok {
			// A malformed margin floor must fail closed instead of being
			// silently dropped and letting automatic repricing proceed.
			return BatchPricingOptions{}, false
		}
		if raw != 0 {
			if raw < 0 || raw > 100 {
				return BatchPricingOptions{}, false
			}
			margin := raw / 100
			options.MinMarginRate = &margin
		}
	}
	return options, true
}

// marginValueConfigured 判断最低毛利率是否真的填了值。
//
// 前端把未填写的数字输入框提交为空字符串 ""。历史实现把 "" 直接交给
// manualPricingFloat，解析失败即判整条规则无效，于是 manualBatchPricingOptions
// 返回 false、ScheduledBatchPricingOptions 退回 Mode=none，自动同步永远不应用
// 运营配好的定价规则 —— 而空毛利率正是默认状态，等于默认关闭了所有渠道的
// 自动定价。空值必须表示「未设置」，只有非空且无法解析的文本才是非法值。
func marginValueConfigured(value any) bool {
	if value == nil {
		return false
	}
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text) != ""
	}
	return true
}

// ValidateMinMarginPercent 是保存接口的前置校验：非空的最低毛利率必须能解析
// 成 0..100 的数值。不在保存时拒绝，运营会得到一个「保存成功但自动更新永不
// 生效」的静默失效，且没有任何错误提示可循。
func ValidateMinMarginPercent(value any) error {
	if !marginValueConfigured(value) {
		return nil
	}
	raw, ok := manualPricingFloat(value)
	if !ok {
		return scheduleValidationError(i18n.MsgChannelPricingScheduleMinMarginInvalid)
	}
	if raw != 0 && (raw < 0 || raw > 100) {
		return scheduleValidationError(i18n.MsgChannelPricingScheduleMinMarginInvalid)
	}
	return nil
}

// ScheduledBatchPricingOptions returns the only rule an automatic sync may
// use: the one the operator saved in the channel create/edit pricing panel.
// The hidden schedule is deliberately ignored for basis/mode/value; without a
// valid panel rule the sync must not derive a sale price at all.
func ScheduledBatchPricingOptions(channelID int, models []string, _ ChannelPricingSchedule) BatchPricingOptions {
	copiedModels := uniqueBatchPricingModels(models)
	config, ok := loadChannelManualBatchPricingConfig(channelID)
	if !ok {
		return BatchPricingOptions{Models: copiedModels, Mode: BatchPricingModeNone}
	}
	rule := normalizeManualBatchPricingRule(config)
	options, ok := manualBatchPricingOptions(config, copiedModels, rule)
	if ok {
		return options
	}
	// A malformed, absent or non-overlapping panel rule fails closed. It must
	// never fall back to a hidden rule the operator did not configure. Keep the
	// scope reason so the sync log can name the exact rule conflict.
	return BatchPricingOptions{
		Models:      copiedModels,
		Mode:        BatchPricingModeNone,
		ScopeReason: options.ScopeReason,
	}
}

// automaticChannelSyncAllowed is the shared enablement gate for every timed
// upstream sync. A single-channel forced refresh is an explicit operator
// action and may bypass the cadence, but it still uses the panel pricing rule.
// All unforced syncs must honor a stored disabled schedule.
func automaticChannelSyncAllowed(schedule ChannelPricingSchedule, explicit, force bool, channelID int) bool {
	if force && channelID > 0 {
		return true
	}
	return !explicit || schedule.Enabled
}

// ChannelPricingAppliedRuleKey 记录每个渠道「上一次成功应用过的面板定价规则
// 指纹」。自动同步用它判断规则是否发生变化：只看上游报价差异会漏掉「运营改
// 了规则、上游价格没变」这一整类场景，导致新规则永远不生效、渠道一直按旧
// 规则卖。
const ChannelPricingAppliedRuleKey = "ChannelPricingAppliedRule"

type channelPricingAppliedRuleSetting struct {
	Channels map[string]string `json:"channels"`
}

var channelPricingAppliedRuleMutex sync.Mutex

func loadAppliedBatchPricingRule(channelID int) string {
	if channelID <= 0 {
		return ""
	}
	channelPricingAppliedRuleMutex.Lock()
	defer channelPricingAppliedRuleMutex.Unlock()
	raw := strings.TrimSpace(common.GetOption(ChannelPricingAppliedRuleKey))
	if raw == "" {
		return ""
	}
	var setting channelPricingAppliedRuleSetting
	if err := common.UnmarshalJsonStr(raw, &setting); err != nil {
		return ""
	}
	return strings.TrimSpace(setting.Channels[fmt.Sprintf("%d", channelID)])
}

func saveAppliedBatchPricingRule(channelID int, fingerprint string) error {
	if channelID <= 0 || strings.TrimSpace(fingerprint) == "" {
		return nil
	}
	channelPricingAppliedRuleMutex.Lock()
	defer channelPricingAppliedRuleMutex.Unlock()
	setting := channelPricingAppliedRuleSetting{Channels: map[string]string{}}
	if raw := strings.TrimSpace(common.GetOption(ChannelPricingAppliedRuleKey)); raw != "" {
		_ = common.UnmarshalJsonStr(raw, &setting)
		if setting.Channels == nil {
			setting.Channels = map[string]string{}
		}
	}
	setting.Channels[fmt.Sprintf("%d", channelID)] = strings.TrimSpace(fingerprint)
	raw, err := common.Marshal(setting)
	if err != nil {
		return err
	}
	return model.UpdateOption(ChannelPricingAppliedRuleKey, string(raw))
}

// scheduledRepriceTargets 决定一次自动同步后需要重定价的模型集合，并返回
// 本次生效的规则指纹（空表示没有可应用的规则）。
//
// 历史实现只把「上游报价发生变化」的模型交给重定价，于是运营改了面板定价
// 规则而上游报价没变时，新规则一次也不会被应用 —— 渠道继续按旧规则出售，
// 定价页卡片与角标也一直显示旧倍率。规则指纹与上次成功应用的指纹不一致时
// 必须全量重定价，这是「调整设置后自动更新仍然准确」的唯一保证。
func scheduledRepriceTargets(channelID int, changedModels, channelModels []string) ([]string, string) {
	options := ScheduledBatchPricingOptions(channelID, channelModels, ChannelPricingSchedule{})
	mode := strings.TrimSpace(options.Mode)
	if mode == "" || mode == BatchPricingModeNone {
		return changedModels, ""
	}
	fingerprint, err := batchPricingRuleFingerprint(channelID, options)
	if err != nil || strings.TrimSpace(fingerprint) == "" {
		return changedModels, ""
	}
	if loadAppliedBatchPricingRule(channelID) == fingerprint {
		return changedModels, fingerprint
	}
	all := uniqueBatchPricingModels(options.Models)
	if len(all) == 0 {
		all = uniqueBatchPricingModels(channelModels)
	}
	if len(all) == 0 {
		return changedModels, fingerprint
	}
	return all, fingerprint
}

// ResolveChannelPricingSchedule returns the effective schedule for a channel.
// Cadence, enablement and review behavior still come from the stored schedule;
// basis/mode/value come exclusively from the operator's panel pricing rule.
// The bool mirrors the "explicit" semantics of GetChannelPricingSchedule so
// callers can still distinguish a stored cadence from the fallback.
func ResolveChannelPricingSchedule(channelID int) (ChannelPricingSchedule, bool) {
	schedule, explicit := GetChannelPricingSchedule(channelID)
	if !explicit {
		schedule = DefaultChannelPricingSchedule()
	}
	config, hasManual := loadChannelManualBatchPricingConfig(channelID)
	if !hasManual {
		schedule.Basis = ""
		schedule.Mode = BatchPricingModeNone
		schedule.Value = 0
		schedule.ApplyOnSync = false
		return schedule, explicit
	}
	rule := normalizeManualBatchPricingRule(config)
	if !rule.valid {
		schedule.Basis = ""
		schedule.Mode = BatchPricingModeNone
		schedule.Value = 0
		schedule.ApplyOnSync = false
		return schedule, true
	}
	schedule.Basis = rule.basis
	schedule.Mode = rule.mode
	schedule.Value = rule.value
	// A valid panel rule is authoritative for automatic repricing regardless
	// of whether a legacy schedule row happens to exist.
	schedule.ApplyOnSync = true
	return schedule, true
}

// SetChannelPricingSchedule validates and persists one channel's schedule.
func SetChannelPricingSchedule(channelID int, schedule ChannelPricingSchedule) error {
	if channelID <= 0 {
		return scheduleValidationError(i18n.MsgChannelPricingScheduleChannelIdRequired)
	}
	// Validate the raw value before normalization: an unknown mode must be
	// rejected instead of silently collapsing to the manual default.
	rawModelListMode := strings.ToLower(strings.TrimSpace(schedule.ModelListMode))
	if rawModelListMode != "" &&
		rawModelListMode != ChannelModelListModeManual &&
		rawModelListMode != ChannelModelListModeUpstream &&
		rawModelListMode != ChannelModelListModeReview {
		return scheduleValidationError(i18n.MsgChannelPricingScheduleModelListModeInvalid)
	}
	channelPricingScheduleMutex.Lock()
	defer channelPricingScheduleMutex.Unlock()
	schedule = normalizeChannelPricingSchedule(schedule)
	// Cadence and review fields are validated even for a disabled schedule:
	// a later enablement or a panel rule must never inherit stored garbage.
	if schedule.ReviewMode != "auto" && schedule.ReviewMode != "manual" {
		return scheduleValidationError(i18n.MsgChannelPricingScheduleReviewModeInvalid)
	}
	if math.IsNaN(schedule.ThresholdPercent) || math.IsInf(schedule.ThresholdPercent, 0) ||
		schedule.ThresholdPercent < 0 || schedule.ThresholdPercent > 100 {
		return scheduleValidationError(i18n.MsgChannelPricingScheduleThresholdInvalid)
	}
	if schedule.IntervalMinutes < 0 || schedule.IntervalMinutes > maxChannelPricingIntervalMinutes {
		return scheduleValidationError(i18n.MsgChannelPricingScheduleIntervalInvalid)
	}
	if schedule.ModelSyncIntervalMinutes < 0 || schedule.ModelSyncIntervalMinutes > maxChannelPricingIntervalMinutes ||
		schedule.OfficialSyncIntervalMinutes < 0 || schedule.OfficialSyncIntervalMinutes > maxChannelPricingIntervalMinutes ||
		schedule.ChannelSyncIntervalMinutes < 0 || schedule.ChannelSyncIntervalMinutes > maxChannelPricingIntervalMinutes ||
		schedule.DetectionIntervalMinutes < 0 || schedule.DetectionIntervalMinutes > maxChannelPricingIntervalMinutes {
		return scheduleValidationError(i18n.MsgChannelPricingScheduleSyncIntervalInvalid)
	}
	if schedule.Enabled {
		if !isValidBatchPricingBasis(schedule.Basis) {
			return scheduleValidationError(i18n.MsgChannelPricingScheduleBasisInvalid)
		}
		if err := validateBatchRule(schedule.Mode, schedule.Value); err != nil {
			// 批量定价接口需要机器可读的 RULE_* 前缀，schedule 接口需要给运营
			// 看本地化提示。两处共用同一个校验函数，只在返回给面板时换成
			// i18n 键，不改变校验本身。
			return scheduleRuleValidationError(err)
		}
		// discount_plus rebases the channel quote on the official price, so a
		// current-price basis is meaningless — mirror the batch engine gate.
		if schedule.Mode == BatchPricingModeDiscountPlus && schedule.Basis == BatchPricingBasisCurrent {
			return scheduleValidationError(i18n.MsgChannelPricingScheduleDiscountPlusBasisWrong)
		}
	}
	setting := ChannelPricingScheduleSetting{Channels: map[string]ChannelPricingSchedule{}}
	// Merge into the persisted value, not the in-memory OptionMap: another
	// process may have written entries this process never loaded, and merging
	// into a stale cache would drop them on save.
	persistedRaw, persisted := model.GetOptionValueFromDB(ChannelPricingScheduleKey)
	if !persisted || strings.TrimSpace(persistedRaw) == "" {
		persistedRaw = common.GetOption(ChannelPricingScheduleKey)
	}
	if persistedRaw = strings.TrimSpace(persistedRaw); persistedRaw != "" {
		_ = common.UnmarshalJsonStr(persistedRaw, &setting)
		if setting.Channels == nil {
			setting.Channels = map[string]ChannelPricingSchedule{}
		}
	}
	setting.Channels[fmt.Sprintf("%d", channelID)] = schedule
	raw, err := common.Marshal(setting)
	if err != nil {
		return err
	}
	return model.UpdateOption(ChannelPricingScheduleKey, string(raw))
}
