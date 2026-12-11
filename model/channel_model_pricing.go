package model

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/pkg/billingexpr"
	"github.com/uter-ai/uter/relaykit/dto"
	"gorm.io/gorm"
)

// Channel pricing status. Official data and the operator's internal sale price
// are deliberately separate: a synced official price alone never becomes a
// billable price.
const (
	ChannelPricingStatusOfficialOnly = "official_only"
	ChannelPricingStatusConfigured   = "configured"
	ChannelPricingStatusNeedsReview  = "needs_review"
)

// PricingOwner records who owns a sale price. Unlike the legacy Source string,
// these four values are the authoritative answer to "may a sync overwrite it".
const (
	ChannelPricingOwnerAuto     = "AUTO"
	ChannelPricingOwnerOperator = "OPERATOR"
	ChannelPricingOwnerBatch    = "BATCH"
	ChannelPricingOwnerApproved = "APPROVED"
)

// Upstream model lifecycle. Lifecycle is independent from the price status:
// a DISABLED model keeps its historical prices but can no longer bill.
const (
	ChannelModelLifecycleActive     = "ACTIVE"
	ChannelModelLifecycleUpdated    = "UPDATED"
	ChannelModelLifecycleDeprecated = "DEPRECATED"
	ChannelModelLifecycleDisabled   = "DISABLED"
	ChannelModelLifecycleNotFound   = "NOT_FOUND"
	ChannelModelLifecycleSyncFailed = "SYNC_FAILED"
)

const ChannelModelMissingDisableThreshold = 2

const (
	ChannelPricingModePerMillionTokens = "per_1m_token"
	ChannelPricingModePerCall          = "per_call"
	ChannelPricingModePerSecond        = "per_second"
	ChannelPricingModeTieredExpr       = "tiered_expr"
	ChannelPricingModePerMinute        = "per_minute"
	ChannelPricingModeTieredTable      = "tiered_table"
)

// ChannelModelPricing is one channel's independent price record for one model.
// The unique key is the full upstream identity (channel, provider, region,
// deployment, model): the same model served by another channel, region or
// deployment is a different row and cannot be overwritten by a sync.
type ChannelModelPricing struct {
	Id            int64  `gorm:"primaryKey;autoIncrement"`
	ChannelId     int    `gorm:"uniqueIndex:idx_channel_model_pricing_identity,priority:1;index:idx_channel_model_lookup,priority:1"`
	Provider      string `gorm:"size:64;uniqueIndex:idx_channel_model_pricing_identity,priority:2"`
	ModelProvider string `gorm:"size:64;index"`
	ModelName     string `gorm:"size:255;uniqueIndex:idx_channel_model_pricing_identity,priority:5;index:idx_channel_model_lookup,priority:2"`
	Region        string `gorm:"size:64;uniqueIndex:idx_channel_model_pricing_identity,priority:3"`
	DeploymentId  string `gorm:"size:128;uniqueIndex:idx_channel_model_pricing_identity,priority:4"`
	// P0 价格条件身份列。状态取值只允许 TRUE / FALSE / UNKNOWN；空值是迁移
	// 未回填的历史行，语义等同 UNKNOWN，绝不等同于 FALSE。索引升级见
	// channel_model_pricing_migration.go，禁止用 JSON 字段建跨库表达式索引。
	ServiceTier      string `gorm:"size:64"`
	ConditionKey     string `gorm:"size:255"`
	BatchState       string `gorm:"size:16"`
	LongContextState string `gorm:"size:16"`
	PricingUnit      string `gorm:"size:64"`
	PriceDimension   string `gorm:"size:64"`
	// PricingDimensionKey 是 ChannelPricingDimensionsKey 的 SHA-256 摘要，
	// 作为跨数据库的唯一索引成员：完整 11 列索引在 MySQL utf8mb4 下会超过
	// 3072 字节上限。上面的显式列保留供审计与查询，摘要才是稳定条件身份。
	PricingDimensionKey string `gorm:"size:64;uniqueIndex:idx_channel_model_pricing_identity,priority:6;index"`
	Currency            string `gorm:"size:16"`
	OfficialPricing     string `gorm:"type:text"`
	NormalizedPricing   string `gorm:"type:text"`
	InternalPricing     string `gorm:"type:text"`
	// PurchasePricing stores the operator-confirmed contract cost separately
	// from the upstream public quote, so a sync cannot overwrite it and margin
	// can distinguish verified cost from an estimate.
	PurchasePricing string `gorm:"type:text"`
	PricingSource   string `gorm:"size:64"`
	// PricingOwner 是价格所有权；空值表示尚未打标签的历史行，由 Source 兜底判定。
	PricingOwner   string `gorm:"size:16;index"`
	PricingStatus  string `gorm:"size:32;index"`
	PricingVersion string `gorm:"size:64"`
	// ReleaseID / SourceRunID / FXVersion / BillingRuleVersion 冻结本行价格
	// 来源的发布账本、自动更新 run、汇率版本与计费规则版本（第 16/17 章）。
	// 它们由版本化发布在写价格行的同一事务内写入；历史行与人工改价行留空，
	// 空值语义为「未记录」，绝不回退到「当前 active release」猜测——那会
	// 把逐行价格与另一个版本错配，写入无法复现的账单凭证。
	ReleaseID          string `gorm:"size:64;index"`
	SourceRunID        string `gorm:"size:64;index"`
	FXVersion          string `gorm:"size:64"`
	BillingRuleVersion string `gorm:"type:text"`
	FetchedAt          int64
	UpdatedAt          int64
	// LifecycleStatus is the upstream catalog state. Empty is treated as
	// ACTIVE for rows created before lifecycle tracking existed.
	LifecycleStatus    string `gorm:"size:32;index"`
	LifecycleReason    string `gorm:"size:255"`
	LastSeenAt         int64
	MissingSyncCount   int
	LifecycleUpdatedAt int64
}

func (ChannelModelPricing) TableName() string { return "channel_model_pricing" }

// BeforeSave derives the stable dimension identity from the explicit columns
// on every write path. This is the source-level fix that prevents any sync,
// operator edit or versioned commit from creating a row with an empty key
// (which would make the second condition collide on the unique index).
// Undeclared conditions stay UNKNOWN and are never inferred from a model name.
func (row *ChannelModelPricing) BeforeSave(_ *gorm.DB) error {
	row.ServiceTier = strings.TrimSpace(row.ServiceTier)
	row.ConditionKey = strings.TrimSpace(row.ConditionKey)
	row.BatchState = strings.ToUpper(strings.TrimSpace(row.BatchState))
	row.LongContextState = strings.ToUpper(strings.TrimSpace(row.LongContextState))
	row.PricingUnit = strings.TrimSpace(row.PricingUnit)
	row.PriceDimension = strings.TrimSpace(row.PriceDimension)
	if row.PriceDimension == "" {
		row.PriceDimension = "MULTI"
	}
	if row.BatchState == "" {
		row.BatchState = ChannelPricingStateUnknown
	}
	if row.LongContextState == "" {
		row.LongContextState = ChannelPricingStateUnknown
	}
	row.PricingDimensionKey = channelPricingDimensionsKeyDigest(channelPricingRowDimensions(*row))
	return nil
}

// ChannelPricingTier is one official price band. Amounts are USD per unit so
// comparisons never depend on the source currency or unit.
type ChannelPricingRawComponent struct {
	Type        string `json:"type"`
	Name        string `json:"name,omitempty"`
	RawAmount   Money  `json:"raw_amount"`
	RawCurrency string `json:"raw_currency"`
	RawUnit     string `json:"raw_unit"`
	// SourceCurrency 是上游原始币种；NormalizedCurrency 是换算后金额的币种。
	// RawCurrency 保留旧字段名以便历史记录继续可读。
	SourceCurrency     string  `json:"source_currency,omitempty"`
	NormalizedCurrency string  `json:"normalized_currency,omitempty"`
	NormalizedUSD      Money   `json:"normalized_usd"`
	FXRate             float64 `json:"fx_rate,omitempty"`
	FXSource           string  `json:"fx_source,omitempty"`
	FXTimestamp        int64   `json:"fx_timestamp,omitempty"`
	CurrencyInferred   bool    `json:"currency_inferred"`
	PriceSource        string  `json:"price_source"`
	EffectiveAt        int64   `json:"effective_at,omitempty"`
}

type ChannelPricingTier struct {
	RangeName                string `json:"range_name"`
	TimeBand                 string `json:"time_band,omitempty"`
	MinInputTokens           int64  `json:"min_input_tokens,omitempty"`
	MaxInputTokens           int64  `json:"max_input_tokens,omitempty"`
	InputPerMillionUSD       *Money `json:"input_per_million_usd,omitempty"`
	OutputPerMillionUSD      *Money `json:"output_per_million_usd,omitempty"`
	CachePerMillionUSD       *Money `json:"cache_per_million_usd,omitempty"`
	CreateCachePerMillionUSD *Money `json:"create_cache_per_million_usd,omitempty"`
	// Additional official dimensions published by tiered billing expressions.
	// Null means the upstream expression does not price this dimension; it is
	// never defaulted to another dimension's price.
	CreateCache1hPerMillionUSD            *Money                       `json:"create_cache_1h_per_million_usd,omitempty"`
	CreateCache12hPerMillionUSD           *Money                       `json:"create_cache_12h_per_million_usd,omitempty"`
	ImageInputPerMillionUSD               *Money                       `json:"image_input_per_million_usd,omitempty"`
	ImageOutputPerMillionUSD              *Money                       `json:"image_output_per_million_usd,omitempty"`
	ImageCachePerMillionUSD               *Money                       `json:"image_cache_per_million_usd,omitempty"`
	ThinkingInputPerMillionUSD            *Money                       `json:"thinking_input_per_million_usd,omitempty"`
	ThinkingOutputPerMillionUSD           *Money                       `json:"thinking_output_per_million_usd,omitempty"`
	ThinkingCachePerMillionUSD            *Money                       `json:"thinking_cache_per_million_usd,omitempty"`
	ThinkingCreateCachePerMillionUSD      *Money                       `json:"thinking_create_cache_per_million_usd,omitempty"`
	ThinkingImageInputPerMillionUSD       *Money                       `json:"thinking_image_input_per_million_usd,omitempty"`
	MultiInputOutputPerMillionUSD         *Money                       `json:"multi_input_output_per_million_usd,omitempty"`
	ThinkingMultiInputOutputPerMillionUSD *Money                       `json:"thinking_multi_input_output_per_million_usd,omitempty"`
	AudioInputPerMillionUSD               *Money                       `json:"audio_input_per_million_usd,omitempty"`
	AudioOutputPerMillionUSD              *Money                       `json:"audio_output_per_million_usd,omitempty"`
	PerUnitUSD                            *Money                       `json:"per_unit_usd,omitempty"`
	Unit                                  string                       `json:"unit"`
	RawPriceTypes                         []string                     `json:"raw_price_types,omitempty"`
	RawComponents                         []ChannelPricingRawComponent `json:"raw_components,omitempty"`
}

// ChannelPricingComponent is an additional billable service the catalog
// publishes for the same model, stored so both prices stay visible without
// forcing a second billing dimension.
type ChannelPricingComponent struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
	Unit string `json:"unit"`
	USD  Money  `json:"usd"`
}

// ChannelRatioBasis documents a ratio-to-absolute conversion. The basis is the
// USD value of one ratio unit per million tokens; Uter's New API convention is
// 2.0. FormulaVersion changes whenever that convention or the formula changes.
type ChannelRatioBasis struct {
	RawRatio           float64 `json:"raw_ratio"`
	RawCompletionRatio float64 `json:"raw_completion_ratio,omitempty"`
	BasisUSDPerMillion Money   `json:"basis_usd_per_million"`
	Formula            string  `json:"formula"`
	FormulaVersion     string  `json:"formula_version"`
	ResultInputUSD     Money   `json:"result_input_usd_per_million"`
	ResultOutputUSD    Money   `json:"result_output_usd_per_million,omitempty"`
}

// ChannelOfficialPricing is the normalized official view for one channel
// model. The untouched source payload is kept in ChannelModelPricing.
type ChannelOfficialPricing struct {
	// Currency 保留为原始币种以兼容历史记录；金额的标准化币种必须以
	// NormalizedCurrency 为准，不得从 Currency 推断。
	Currency string `json:"currency"`
	// SourceCurrency 是上游返回的原始币种；空值表示上游未提供且无法确认。
	SourceCurrency string `json:"source_currency,omitempty"`
	// NormalizedCurrency 是 NormalizedUSD / Tier USD 金额的币种，通常为 USD。
	NormalizedCurrency string               `json:"normalized_currency,omitempty"`
	CurrencyInferred   bool                 `json:"currency_inferred,omitempty"`
	FXRateToUSD        float64              `json:"fx_rate_to_usd,omitempty"`
	FXSource           string               `json:"fx_source,omitempty"`
	FXTimestamp        int64                `json:"fx_timestamp,omitempty"`
	Unit               string               `json:"unit"`
	Tiers              []ChannelPricingTier `json:"tiers"`
	// PriceKind classifies where the amounts came from. A ratio converted with
	// an assumed basis is not an official absolute price and must not be
	// presented as one.
	PriceKind string `json:"price_kind,omitempty"`
	// RatioBasis records how a ratio became an absolute amount: the raw ratio,
	// the USD-per-million-token basis, the formula and its version.
	RatioBasis *ChannelRatioBasis `json:"ratio_basis,omitempty"`
	// ChannelPrice is the upstream channel price after applying the provider's
	// discount for the selected billing group. It is separate from Tiers so the
	// official list price stays auditable.
	ChannelPrice      *ChannelPricingTier  `json:"channel_price,omitempty"`
	ChannelPriceTiers []ChannelPricingTier `json:"channel_price_tiers,omitempty"`
	// CardOriginalPrice 是③优特原价（卡片划线价口径）：恒等于②渠道原价
	// （不乘充值成本率/汇率）。ChannelOriginalPrice 是②渠道原价：
	// billing_expr 首档表达式系数原值，不含分组倍率、充值成本率与汇率换算。
	// 两者与④ ChannelPrice 分层保存，只由新品牌 provider 写入，
	// 存量渠道保持原样。
	CardOriginalPrice    *ChannelPricingTier `json:"card_original_price,omitempty"`
	ChannelOriginalPrice *ChannelPricingTier `json:"channel_original_price,omitempty"`
	// CardOriginalTiers 是③优特原价的完整分档真值：当上游 billing_expr 是
	// 多档视频/分辨率表达式时，逐档记录 label 与该档的真实系数（factor=1，
	// 不含分组倍率）。card_original_price 仍是首/末档标量，保留给只认单档的
	// 旧客户端；本字段让定价页划线行按档对齐显示，零推算（每档数值都来自
	// 上游表达式原文）。空表示上游不是分档表达式或无法解析，展示层回退单档。
	CardOriginalTiers []PricingOfficialTier `json:"card_original_tiers,omitempty"`
	// RawUpstream 保存 Dreamrouter /api/pricing 返回的该模型原始整行 JSON。
	// 它是审计镜像，不是价格来源：任何价格身份仍然只能由各自的唯一链路生成，
	// 禁止从这里二次推导金额。保留整行是为了上游新增字段时 Uter 不丢字段。
	RawUpstream common.RawMessage `json:"raw_upstream,omitempty"`
	// ComponentPrices lists additional billable services the catalog publishes
	// for the same model (for example voice cloning per call next to
	// per-character synthesis). The token tier stays the billable primary price.
	ComponentPrices    []ChannelPricingComponent `json:"component_prices,omitempty"`
	DiscountGroup      string                    `json:"discount_group,omitempty"`
	DiscountModelGroup string                    `json:"discount_model_group,omitempty"`
	DiscountRatio      *float64                  `json:"discount_ratio,omitempty"`
	// UpstreamGroupRatio 是 §4.3 上游分组/账户报价层的显式声明。旧记录只有
	// DiscountRatio 时由 RatioLayersFromPricing 回填，nil 表示历史未声明。
	UpstreamGroupRatio *float64 `json:"upstream_group_ratio,omitempty"`
	Source             string   `json:"source"`
	FetchedAt          int64    `json:"fetched_at"`
	// EffectiveFrom 是官方来源明确声明的生效时间（Unix 秒）。0 表示来源未声明；
	// 抓取时间只表示观察时间，不得冒充价格生效时间。
	EffectiveFrom int64 `json:"effective_from,omitempty"`
	// EffectiveUntil 是官方价来源明示的失效时间（Unix 秒）。0 表示来源未声明
	// 失效期（无限期），由证据层按 0 处理；有值时由 §3.3 证据链透传，不臆造。
	EffectiveUntil int64 `json:"effective_until,omitempty"`
	// BillingExpr is the upstream's complete executable rule, preserved
	// verbatim. ExpressionHash makes a rule change auditable without comparing
	// formatted text. Status is EXECUTABLE only after Uter's engine compiles it.
	BillingMode      string   `json:"billing_mode,omitempty"`
	BillingExpr      string   `json:"billing_expr,omitempty"`
	ExpressionHash   string   `json:"expression_hash,omitempty"`
	ExpressionStatus string   `json:"expression_status,omitempty"`
	ExpressionError  string   `json:"expression_error,omitempty"`
	NeedsReview      bool     `json:"needs_review,omitempty"`
	ReviewReasons    []string `json:"review_reasons,omitempty"`
	// Derivation records how a channel quote was derived when the upstream did
	// not publish a model-specific price (for example an alias borrowing another
	// model's expression). DERIVED_FROM_OFFICIAL marks a candidate derived from
	// the gated official reference; it is still a channel quote, never official.
	Derivation string `json:"derivation,omitempty"`
	// SourceURL 是该官方价的来源页面。方案 §13.3 要求定价卡片展示来源状态；
	// 逐维证据可能来自不同页面，顶层保留该模型主维度的来源以便展示与追溯。
	SourceURL string `json:"source_url,omitempty"`
	// VerificationStatus is the price verification state. A derived quote is
	// UNVERIFIED and must never be presented as a verified purchase cost or
	// official price. Both fields are omitempty so historical rows stay readable.
	VerificationStatus string `json:"verification_status,omitempty"`
	// FreshnessState 是方案 §9.2 的三分新鲜度：CURRENT_VERIFIED /
	// LAST_KNOWN_GOOD / STALE。它与 VerificationStatus 正交：验证过但已过期
	// 的数据只能是 LAST_KNOWN_GOOD 或 STALE，绝不能继续冒充当前有效价。
	FreshnessState string `json:"freshness_state,omitempty"`
	// Evidence 保存逐条官方价证据，键为 EvidenceKey。同一维度的多个档位
	// 必须独立保存，不能因共用 Dimension 键而互相覆盖（施工单 §10.1）。
	// 没有证据的价格不能被升级为已验证官方价；该字段随 NormalizedPricing
	// 一起持久化，避免只留一个模型级 verified 标记。
	Evidence map[string]OfficialPriceEvidence `json:"evidence,omitempty"`
	// FieldSemantics 记录每个参与解析的上游字段属于哪类价格语义，供审计复现
	// “字段名 → 价格身份”的判定，而不是让字段名本身充当身份证据。
	FieldSemantics map[string]string `json:"field_semantics,omitempty"`
	// ModelName / ModelProvider 标识价格所属模型与模型家族。方案 §5.3 要求
	// 只有阿里自有模型才允许百炼帮助中心价进入官方价证据；第三方模型必须
	// 保持渠道报价身份，因此官方价资格判定必须能读取模型身份。
	ModelName     string `json:"model_name,omitempty"`
	ModelProvider string `json:"model_provider,omitempty"`
	// DeclaredServingModel 只记录上游文档明确声明的「本模型当前由 X 提供，
	// 请求转给 X，按 X 的价格计费」。它是展示过滤事实，不是价格来源：官网
	// 官方价、优特官方价、渠道价与售价仍各走唯一链路，禁止从该字段推导金额。
	DeclaredServingModel string `json:"declared_serving_model,omitempty"`
	// Region 与 ServiceTier 是官方价发布的地域/服务等级条件。缺失表示上游
	// 未声明，不得由调用方猜测默认值（方案 §3.3 条件一致性）。
	Region      string `json:"region,omitempty"`
	ServiceTier string `json:"service_tier,omitempty"`
	// Reference 记录该行官方侧金额的实际出处（厂商页 / 第三方汇编）。
	// 资格判定使用写入期断言 record.OfficialReference，本字段只为审计与
	// 展示留痕，不能被反推成已验证身份。
	Reference *OfficialReferenceProvenance `json:"official_reference,omitempty"`
	// MirrorSpec 是保真镜像 L1 规范（provider=uterroute 专用）：模式、稀疏维度、
	// 档位与 JSONPath 来源。它是上游原语的结构化镜像，**不是派生价**：任何金额
	// 仍由各自唯一链路生成，禁止从这里二次推导或覆盖计费字段。
	// 设计依据：《优特-Router 保真镜像价格体系设计（2026-12-09）》§2 L1 规范层。
	MirrorSpec common.RawMessage `json:"mirror_spec,omitempty"`
	// MirrorPriceView 是 L2 展示契约：全档位、全分组、全等级、全时段的逐维镜像价。
	// 它是定价卡片、详情页与比较 API 的唯一消费源；MirrorSpec 仍是审计原语，
	// 二者同源于 L0，禁止互相生成或覆盖。
	MirrorPriceView common.RawMessage `json:"mirror_price_view,omitempty"`
}

var (
	declaredServingProviderPattern = regexp.MustCompile(`(?:目前|当前)由\s*([A-Za-z0-9][A-Za-z0-9._:/-]*)\s*提供`)
	declaredServingForwardPattern  = regexp.MustCompile(`请求(?:会)?转给\s*([A-Za-z0-9][A-Za-z0-9._:/-]*)`)
	declaredServingReturnPattern   = regexp.MustCompile(`返回的模型名(?:也是|为)\s*([A-Za-z0-9][A-Za-z0-9._:/-]*)`)
	declaredServingBillingPattern  = regexp.MustCompile(`按\s*([A-Za-z0-9][A-Za-z0-9._:/-]*)\s*(?:的)?价格计费`)
)

// ParseDeclaredServingModel extracts the target of an upstream-declared alias
// from a model description. It is deliberately strict: a billing declaration
// must exist, and every corroborating phrase must name the same model, so a
// generic prose mention of another model can never hide a billable card.
func ParseDeclaredServingModel(description string) string {
	text := strings.TrimSpace(description)
	if text == "" {
		return ""
	}
	billing := declaredServingBillingPattern.FindStringSubmatch(text)
	if len(billing) != 2 {
		return ""
	}
	target := strings.TrimSpace(billing[1])
	if target == "" {
		return ""
	}
	corroborated := false
	for _, pattern := range []*regexp.Regexp{
		declaredServingProviderPattern,
		declaredServingForwardPattern,
		declaredServingReturnPattern,
	} {
		match := pattern.FindStringSubmatch(text)
		if len(match) != 2 {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(match[1]), target) {
			return ""
		}
		corroborated = true
	}
	if !corroborated {
		return ""
	}
	return target
}

const (
	// PriceDerivationDerivedFromOfficial 标记渠道报价由官方参考价 × 倍率推导而来。
	PriceDerivationDerivedFromOfficial = "DERIVED_FROM_OFFICIAL"
	// 审计 P2-4/H8：PriceVerificationUnverified 双真源已消除——所有生产调用点
	// 统一使用 price_verification_status.go 的 PriceVerificationUnverifiedValue
	// 枚举（VerificationStatus 字段是历史 string，写入处显式 string(...) 转换）。
)

// ChannelInternalPricing is the operator's flat sale price for one channel
// model. Tiered official prices are never flattened into this structure.
// ChannelInternalPricingTier is one operator sale-price band. Ranges are
// context-length bands on input tokens; the billing expression selects the band
// at request time so tiered pricing is executable instead of display-only.
type ChannelInternalPricingTier struct {
	RangeName                string `json:"range_name"`
	TimeBand                 string `json:"time_band,omitempty"`
	MinInputTokens           int64  `json:"min_input_tokens,omitempty"`
	MaxInputTokens           int64  `json:"max_input_tokens,omitempty"`
	InputUSDPerMillion       *Money `json:"input_per_million_usd,omitempty"`
	OutputUSDPerMillion      *Money `json:"output_per_million_usd,omitempty"`
	CacheUSDPerMillion       *Money `json:"cache_per_million_usd,omitempty"`
	CreateCacheUSDPerMillion *Money `json:"create_cache_per_million_usd,omitempty"`
	AudioInputUSDPerMillion  *Money `json:"audio_input_per_million_usd,omitempty"`
	AudioOutputUSDPerMillion *Money `json:"audio_output_per_million_usd,omitempty"`
	// Modality and reasoning dimensions bill through the same expression
	// engine as the official tiers. Null means the model has no separate
	// price for that dimension; it is never defaulted to the text price.
	ImageInputUSDPerMillion               *Money `json:"image_input_per_million_usd,omitempty"`
	ThinkingInputUSDPerMillion            *Money `json:"thinking_input_per_million_usd,omitempty"`
	ThinkingOutputUSDPerMillion           *Money `json:"thinking_output_per_million_usd,omitempty"`
	ThinkingCacheUSDPerMillion            *Money `json:"thinking_cache_per_million_usd,omitempty"`
	ThinkingCreateCacheUSDPerMillion      *Money `json:"thinking_create_cache_per_million_usd,omitempty"`
	ThinkingImageInputUSDPerMillion       *Money `json:"thinking_image_input_per_million_usd,omitempty"`
	MultiInputOutputUSDPerMillion         *Money `json:"multi_input_output_per_million_usd,omitempty"`
	ThinkingMultiInputOutputUSDPerMillion *Money `json:"thinking_multi_input_output_per_million_usd,omitempty"`
	PerUnitUSD                            *Money `json:"per_unit_usd,omitempty"`
	Unit                                  string `json:"unit"`
}

type ChannelInternalPricing struct {
	Mode                string `json:"mode"`
	InputUSDPerMillion  *Money `json:"input_per_million_usd,omitempty"`
	OutputUSDPerMillion *Money `json:"output_per_million_usd,omitempty"`
	CacheUSDPerMillion  *Money `json:"cache_per_million_usd,omitempty"`
	// Audio absolute prices for token models. AudioRatio and
	// AudioCompletionRatio are derived from them when set, so billing keeps
	// using the ratio fields while the operator edits absolute prices.
	AudioInputUSDPerMillion  *Money   `json:"audio_input_per_million_usd,omitempty"`
	AudioOutputUSDPerMillion *Money   `json:"audio_output_per_million_usd,omitempty"`
	AudioRatio               *float64 `json:"audio_ratio,omitempty"`
	AudioCompletionRatio     *float64 `json:"audio_completion_ratio,omitempty"`
	// CreateCacheUSDPerMillion is the cache-write price. When omitted the
	// global create-cache ratio remains in force.
	CreateCacheUSDPerMillion *Money `json:"create_cache_per_million_usd,omitempty"`
	// Separate modality/reasoning sale prices. When any is set, the normalized
	// billing form is a per-token expression so image, thinking and multimodal
	// usage cannot be charged at the text price.
	ImageInputUSDPerMillion               *Money `json:"image_input_per_million_usd,omitempty"`
	ThinkingInputUSDPerMillion            *Money `json:"thinking_input_per_million_usd,omitempty"`
	ThinkingOutputUSDPerMillion           *Money `json:"thinking_output_per_million_usd,omitempty"`
	ThinkingCacheUSDPerMillion            *Money `json:"thinking_cache_per_million_usd,omitempty"`
	ThinkingCreateCacheUSDPerMillion      *Money `json:"thinking_create_cache_per_million_usd,omitempty"`
	ThinkingImageInputUSDPerMillion       *Money `json:"thinking_image_input_per_million_usd,omitempty"`
	MultiInputOutputUSDPerMillion         *Money `json:"multi_input_output_per_million_usd,omitempty"`
	ThinkingMultiInputOutputUSDPerMillion *Money `json:"thinking_multi_input_output_per_million_usd,omitempty"`
	PerCallUSD                            *Money `json:"per_call_usd,omitempty"`
	PerSecondUSD                          *Money `json:"per_second_usd,omitempty"`
	PerMinuteUSD                          *Money `json:"per_minute_usd,omitempty"`
	// Tiers holds per-range sale prices for tiered_table mode. The normalized
	// billing form is generated from them as a billing expression.
	Tiers       []ChannelInternalPricingTier `json:"tiers,omitempty"`
	BillingExpr string                       `json:"billing_expr,omitempty"`
	Note        string                       `json:"note,omitempty"`
	// Source records who last wrote the internal price. Automatic syncs tag
	// their writes so a later sync may refresh them, while an operator-saved
	// price is never overwritten.
	Source             string `json:"source,omitempty"`
	DiscountGroup      string `json:"discount_group,omitempty"`
	DiscountModelGroup string `json:"discount_model_group,omitempty"`
	// DiscountRatio 是历史裸倍率字段，继续兼容读写；四层声明使用下面的
	// 可空字段。NormalizePricingRatioLayers 会把旧值回填到对应层。
	DiscountRatio float64 `json:"discount_ratio,omitempty"`
	// UpstreamGroupRatio 是上游分组报价层，作用于渠道报价，不直接作用于销售价。
	UpstreamGroupRatio *float64 `json:"upstream_group_ratio,omitempty"`
	// UserGroupRatio 是面向用户的分组倍率，只作用于销售层。
	UserGroupRatio *float64 `json:"user_group_ratio,omitempty"`
	// AccountDiscountRatio 是真实账户折扣，只作用于采购成本与任务计费。
	AccountDiscountRatio *float64 `json:"account_discount_ratio,omitempty"`
	// UterSaleMultiplier 是运营保存的 Uter 销售倍率，只作用于销售规则。
	UterSaleMultiplier *float64 `json:"uter_sale_multiplier,omitempty"`
	UpdatedAt          int64    `json:"updated_at"`
}

// ChannelPurchaseCost is the operator-confirmed contract cost for one channel
// model. It uses the same price shape as the sale price so every dimension can
// be compared, but it is stored separately: upstream syncs never touch it and
// the public quote is not promoted into it.
type ChannelPurchaseCost struct {
	Pricing   ChannelInternalPricing `json:"pricing"`
	Verified  bool                   `json:"verified"`
	Source    string                 `json:"source,omitempty"`
	Note      string                 `json:"note,omitempty"`
	UpdatedAt int64                  `json:"updated_at,omitempty"`

	// 第 11 章 P0：采购成本真实性字段。全部 omitempty，旧记录不带这些字段时
	// 由 TruthStatus/LegacyUnconfirmed 显式降级，绝不伪造证据或验证时间。
	Status          PurchaseCostStatus `json:"status,omitempty"`
	EvidenceID      string             `json:"evidence_id,omitempty"`
	EvidenceHash    string             `json:"evidence_hash,omitempty"`
	SourceReference string             `json:"source_reference,omitempty"`
	AccountID       string             `json:"account_id,omitempty"`
	Authorization   string             `json:"authorization,omitempty"`
	VerifiedAt      int64              `json:"verified_at,omitempty"`
	EffectiveFrom   int64              `json:"effective_from,omitempty"`
	EffectiveUntil  int64              `json:"effective_until,omitempty"`
}

// TruthStatus 返回该成本的真实性状态。新记录使用显式 Status；
// 旧记录（只有 Verified 布尔位、无状态与证据）降级为 UNKNOWN 并标记待核验，
// 不冒充已确认成本（§11.8：历史数据不伪造来源/验证时间/证据）。
func (c ChannelPurchaseCost) TruthStatus() PurchaseCostStatus {
	if status := ParsePurchaseCostStatus(string(c.Status)); status != PurchaseCostUnknown {
		return status
	}
	return PurchaseCostUnknown
}

// HasTruthContract 回答该成本是否带第 11 章显式状态契约。
// 旧记录没有 Status 字段，解析后为空；显式写入 UNKNOWN 也算带契约。
// 门禁只对带契约的记录强制，legacy 记录保持既有行为（§11.8）。
func (c ChannelPurchaseCost) HasTruthContract() bool {
	return strings.TrimSpace(string(c.Status)) != ""
}

// IsLegacyUnverified 标记"历史上以 Verified=true 保存、但缺少第 11 章证据契约
// 的记录"。这类记录保留原值继续参与既有计费，但必须在管理端显示待核验，
// 且不得被新流程当作已验证真实成本升级或复制证据。
func (c ChannelPurchaseCost) IsLegacyUnverified() bool {
	return c.Verified && !c.HasTruthContract()
}

// EligibilityRecord 把存储结构投影为统一资格记录，供 IsPurchaseCostEligibleForProfit
// 与 EvaluatePurchaseCostResult 使用。ModelKey 由调用方按真实上游身份填入，
// 绝不从展示名称或渠道名推断。
func (c ChannelPurchaseCost) EligibilityRecord(modelKey string) PurchaseCostRecord {
	return PurchaseCostRecord{
		ModelKey:        strings.TrimSpace(modelKey),
		Amount:          c.Pricing.PrimaryAmountString(),
		Currency:        "USD",
		BillingUnit:     c.Pricing.Mode,
		Status:          c.TruthStatus(),
		SourceType:      c.Source,
		SourceReference: c.SourceReference,
		EvidenceID:      c.EvidenceID,
		EvidenceHash:    c.EvidenceHash,
		Authorization:   c.Authorization,
		AccountID:       c.AccountID,
		EffectiveFrom:   c.EffectiveFrom,
		EffectiveUntil:  c.EffectiveUntil,
		VerifiedAt:      c.VerifiedAt,
		UpdatedAt:       c.UpdatedAt,
	}
}

// PrimaryAmountString 返回该价格主计费维度的十进制金额字符串，用于采购成本
// 真实性资格校验。空值表示未配置，调用方（资格函数）必须以"缺失"拒绝，
// 不得回退到零或其他维度。金额始终来自 Money 的 decimal 表示，不经过 float。
func (p ChannelInternalPricing) PrimaryAmountString() string {
	var value *Money
	switch p.Mode {
	case ChannelPricingModePerMillionTokens:
		if len(p.Tiers) > 0 && p.Tiers[0].InputUSDPerMillion != nil {
			value = p.Tiers[0].InputUSDPerMillion
		} else {
			value = p.InputUSDPerMillion
		}
	case ChannelPricingModePerCall:
		value = p.PerCallUSD
	case ChannelPricingModePerSecond:
		value = p.PerSecondUSD
	case ChannelPricingModePerMinute:
		value = p.PerMinuteUSD
	case ChannelPricingModeTieredExpr:
		// 表达式采购合同没有单一金额字段，但人工确认的资格校验需要
		// 一个可比较的主维度金额。复用定价展示/比较已确认的首档
		// prompt 系数（USD / 1M input tokens），不另造第二套解析。
		// 无 token 系数的表达式（fixed/按秒/任务用量）仍返回空，保持
		// fail-closed，不能用占位金额通过确认。
		if amount, ok := tieredExprComparableInputUSD(p.BillingExpr); ok {
			return strconv.FormatFloat(amount, 'f', -1, 64)
		}
	}
	if value == nil {
		return ""
	}
	return value.Decimal().String()
}

// ParseChannelPurchaseCost decodes a stored contract cost. An empty or invalid
// record returns nil rather than falling back to the public quote.
func ParseChannelPurchaseCost(raw string) *ChannelPurchaseCost {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var cost ChannelPurchaseCost
	if err := common.UnmarshalJsonStr(raw, &cost); err != nil {
		return nil
	}
	return &cost
}

// CanReplacePurchaseCost 是采购成本字段的唯一覆盖判据。
//
// 未验证的上游分组报价只是待核估算，不是 PURCHASE_COST 真值；它可以给尚无
// 成本的行提供初值，也可以刷新 AUTO 产生的旧估算，但绝不能覆盖已验证成本
// 或 operator/batch/approved 持有的合同成本。已验证的新合同可以替换任何旧值。
func CanReplacePurchaseCost(existingRaw, incomingRaw string) bool {
	incoming := ParseChannelPurchaseCost(incomingRaw)
	if incoming == nil {
		return false
	}
	// 第 11 章 §11.2：带显式估算状态的记录只能进独立估算表，绝不能写入
	// 正式成本字段，也不能覆盖任何已确认成本。此门禁与来源/Verified 判据
	// 叠加，任何一条拒绝即拒绝。
	if incoming.TruthStatus().IsEstimate() {
		return false
	}
	existing := ParseChannelPurchaseCost(existingRaw)
	if existing == nil {
		return true
	}
	// 新的确认态成本必须证明资格；不合格的"确认态"不得覆盖已有成本。
	if incoming.TruthStatus().IsConfirmed() &&
		!IsPurchaseCostEligibleForProfit(incoming.EligibilityRecord(""), time.Now().Unix()) {
		return false
	}
	if incoming.Verified {
		return true
	}
	if existing.Verified || existing.TruthStatus().IsConfirmed() {
		return false
	}
	owner := PricingOwnerForSource(existing.Source)
	return owner == "" || owner == ChannelPricingOwnerAuto
}

// PurchaseCostPrimaryUSD returns the contract cost on the primary sale
// dimension, used for the consume-log snapshot and the preview comparison.
func PurchaseCostPrimaryUSD(raw string) *Money {
	cost := ParseChannelPurchaseCost(raw)
	if cost == nil {
		return nil
	}
	switch cost.Pricing.Mode {
	case ChannelPricingModePerMillionTokens:
		if len(cost.Pricing.Tiers) > 0 {
			return cost.Pricing.Tiers[0].InputUSDPerMillion
		}
		return cost.Pricing.InputUSDPerMillion
	case ChannelPricingModePerCall:
		return cost.Pricing.PerCallUSD
	case ChannelPricingModePerSecond:
		return cost.Pricing.PerSecondUSD
	case ChannelPricingModePerMinute:
		return cost.Pricing.PerMinuteUSD
	}
	return nil
}

// validatePurchaseCost checks the contract cost without requiring every sale
// dimension: an operator may know only the input cost.
func validatePurchaseCost(pricing *ChannelInternalPricing) error {
	if pricing == nil {
		return errors.New("purchase pricing is required")
	}
	for _, value := range []*Money{
		pricing.InputUSDPerMillion, pricing.OutputUSDPerMillion,
		pricing.CacheUSDPerMillion, pricing.CreateCacheUSDPerMillion,
		pricing.AudioInputUSDPerMillion, pricing.AudioOutputUSDPerMillion,
		pricing.ImageInputUSDPerMillion, pricing.ThinkingInputUSDPerMillion,
		pricing.ThinkingOutputUSDPerMillion, pricing.ThinkingCacheUSDPerMillion,
		pricing.ThinkingCreateCacheUSDPerMillion, pricing.ThinkingImageInputUSDPerMillion,
		pricing.MultiInputOutputUSDPerMillion, pricing.ThinkingMultiInputOutputUSDPerMillion,
		pricing.PerCallUSD, pricing.PerSecondUSD, pricing.PerMinuteUSD,
	} {
		if err := validPricePointer(value); err != nil {
			return err
		}
	}
	for _, tier := range pricing.Tiers {
		if err := validPricePointer(tier.InputUSDPerMillion); err != nil {
			return err
		}
		if err := validPricePointer(tier.OutputUSDPerMillion); err != nil {
			return err
		}
	}
	// Zero is a legitimate confirmed purchase cost: an operator-owned channel
	// may serve a genuinely free model. Requiring a positive price made it
	// impossible to record "free" anywhere, which in turn forced monitor probes
	// into the unknown-price 4-token path. Keep nil (unconfigured) and negative
	// values rejected; only an explicitly configured zero is accepted.
	switch pricing.Mode {
	case ChannelPricingModePerMillionTokens:
		if pricing.InputUSDPerMillion == nil {
			return errors.New("token contract cost requires a configured input price")
		}
	case ChannelPricingModePerCall:
		if pricing.PerCallUSD == nil {
			return errors.New("per-call contract cost is required")
		}
	case ChannelPricingModePerSecond:
		if pricing.PerSecondUSD == nil {
			return errors.New("per-second contract cost is required")
		}
	case ChannelPricingModePerMinute:
		if pricing.PerMinuteUSD == nil {
			return errors.New("per-minute contract cost is required")
		}
	case ChannelPricingModeTieredTable:
		if len(pricing.Tiers) == 0 {
			return errors.New("tiered contract cost requires at least one tier")
		}
	case ChannelPricingModeTieredExpr:
		if strings.TrimSpace(pricing.BillingExpr) == "" {
			return errors.New("expression contract cost requires a billing expression")
		}
	default:
		return errors.New("unsupported purchase pricing mode")
	}
	return nil
}

// ValidateChannelPurchaseCost exposes the purchase-contract validator so a
// versioned publish can prove a prepared cost before opening its write
// transaction. The rules stay identical to the standalone setter: no separate
// validation dialect is allowed to drift from the stored contract.
func ValidateChannelPurchaseCost(cost *ChannelPurchaseCost) error {
	if cost == nil {
		return errors.New("purchase cost is required")
	}
	if cost.Pricing.Mode == ChannelPricingModeTieredExpr {
		if _, err := NormalizeChannelInternalPricing(&cost.Pricing); err != nil {
			return err
		}
	}
	return validatePurchaseCost(&cost.Pricing)
}

// SetChannelPurchaseCostFor stores the contract cost on one identity. The
// purchase payload is validated with the same rules as the sale price.
func SetChannelPurchaseCostFor(identity ChannelPricingIdentity, cost ChannelPurchaseCost) error {
	identity = normalizePricingIdentity(identity)
	// §2.3/H1：写入主权守卫独立于 owner 判定——厂商官方标价源不得写采购成本。
	source := cost.Source
	if strings.TrimSpace(source) == "" {
		source = cost.Pricing.Source
	}
	if err := GuardPriceWriteBySource("purchase_pricing", source, ChannelPricingOwnerOperator); err != nil {
		return err
	}
	row, err := GetChannelModelPricingFor(identity)
	if err != nil {
		return err
	}
	if err := validatePurchaseCost(&cost.Pricing); err != nil {
		return fmt.Errorf("invalid purchase cost: %w", err)
	}
	cost.UpdatedAt = time.Now().Unix()
	encoded, err := common.Marshal(cost)
	if err != nil {
		return err
	}
	row.PurchasePricing = string(encoded)
	row.UpdatedAt = cost.UpdatedAt
	markUnversionedChannelPricingChange(row)
	if err := DB.Model(row).Updates(map[string]any{
		"purchase_pricing":     row.PurchasePricing,
		"pricing_version":      row.PricingVersion,
		"release_id":           "",
		"source_run_id":        "",
		"fx_version":           "",
		"billing_rule_version": "",
		"updated_at":           row.UpdatedAt,
	}).Error; err != nil {
		return err
	}
	invalidateChannelPricingCache(row.ChannelId, row.ModelName)
	InvalidateCacheDimension(CacheDimPurchaseCost)
	InvalidateSalePriceCaches()
	return nil
}

// ClearChannelPurchaseCostFor removes the stored contract cost. The public
// quote is not promoted in its place, so margin returns to "unverified".
func ClearChannelPurchaseCostFor(identity ChannelPricingIdentity) error {
	identity = normalizePricingIdentity(identity)
	row, err := GetChannelModelPricingFor(identity)
	if err != nil {
		return err
	}
	row.PurchasePricing = ""
	row.UpdatedAt = time.Now().Unix()
	markUnversionedChannelPricingChange(row)
	if err := DB.Model(row).Updates(map[string]any{
		"purchase_pricing":     "",
		"pricing_version":      row.PricingVersion,
		"release_id":           "",
		"source_run_id":        "",
		"fx_version":           "",
		"billing_rule_version": "",
		"updated_at":           row.UpdatedAt,
	}).Error; err != nil {
		return err
	}
	invalidateChannelPricingCache(row.ChannelId, row.ModelName)
	InvalidateCacheDimension(CacheDimPurchaseCost)
	InvalidateSalePriceCaches()
	return nil
}

// ChannelBillingPricing is the resolved multiplier form used by the relay.
// CompletionRatio/CacheRatio are nil when the operator did not set an output
// or cache price, in which case the global ratio remains in force.
type ChannelBillingPricing struct {
	Mode                 string
	ModelRatio           float64
	CompletionRatio      *float64
	CacheRatio           *float64
	CreateCacheRatio     *float64
	AudioRatio           *float64
	AudioCompletionRatio *float64
	ModelPrice           float64
	BillingExpr          string
	UsePrice             bool
	UsePerSecond         bool
	PerSecondPrice       float64
	Version              string
	Source               string
	// RatioLayers 是生成该售价结算形态时冻结的四层倍率声明。它只供审计和
	// 作用域校验，不参与二次乘法；渠道售价金额已经包含上游折扣。
	RatioLayers RatioLayers
	// PurchaseUSD is the upstream channel quote for the primary dimension at
	// resolution time, so the consume log can snapshot procurement next to the
	// sale price.
	PurchaseUSD *float64
	// PurchaseVerified is true only when the cost came from a stored contract
	// cost marked verified; an upstream public quote stays false.
	PurchaseVerified bool
	PurchaseSource   string
	// PurchaseVersion hashes the stored contract cost so a bill can be tied to
	// the exact cost record, not only the sale price version.
	PurchaseVersion string
	// PurchaseContract is the raw per-dimension contract cost. Billing freezes
	// it verbatim so settlement prices every dimension from the submitted
	// contract instead of whatever the channel row says later.
	PurchaseContract string
	// Currency and FXRate snapshot the official source currency and the rate
	// used to convert it, so a historical bill can be reproduced.
	Currency string
	FXRate   float64
	// Dimensions carries the full price-condition identity of the selected row
	// to the runtime. json:"-" keeps the legacy price-contract JSON byte-stable;
	// dimensions are frozen separately into the billing snapshot.
	Dimensions ChannelPricingDimensions `json:"-"`
	// ReleaseID / SourceRunID / FXVersion / BillingRuleVersion 是本行价格
	// 在版本化发布时冻结的账本身份。空值表示未记录，绝不回退到当前 release。
	ReleaseID          string
	SourceRunID        string
	FXVersion          string
	BillingRuleVersion string
}

// ChannelOfficialPricingRecord is one upsert input for an official sync.
type ChannelOfficialPricingRecord struct {
	ChannelId         int
	Provider          string
	ModelProvider     string
	Region            string
	DeploymentId      string
	ModelName         string
	Currency          string
	OfficialPricing   string
	NormalizedPricing string
	// InternalPricing is an optional automatically derived channel price. It is
	// only written when the row has no operator price, or when the existing
	// internal price was itself derived by a previous sync.
	InternalPricing string
	// PurchasePricing is the procurement contract derived from the same
	// verified upstream snapshot. When set, the versioned commit writes it in
	// the same transaction as the price row; a failed publish must never leave
	// a price row with a mismatched cost contract.
	PurchasePricing string
	Source          string
	FetchedAt       int64
	// SourceURL 是这条官方价的原始发布页，用于证据链复现。历史同步器不填，
	// 证据字段保持为空而不是伪造 URL。
	SourceURL string
	// SourceDocumentHash 是发布页/源文档的原始内容哈希；与每模型 OfficialPricing
	// 哈希分开保存，二者不可互相替代。
	SourceDocumentHash string `json:"-"`
	// ServiceTier 是官方发布的服务等级（standard/batch/priority/flex）。
	// 上游没有明确声明时留空，禁止猜测。
	ServiceTier string
	// ConditionKey 是本行价格生效的上游条件。Uter-Router 用它承载真实结算
	// 分组（UpstreamGroupConditionPrefix），同模型同等级的其他分组必须各写
	// 一行；空值只表示历史行未标注分组，不允许被解释成通配组。
	ConditionKey string
	// OfficialReference 是采集链在本次写入时给出的一手出处断言，仅由参考链
	// 填充。json:"-" 保证客户端与历史 JSON 无法自我申报官方来源身份。
	OfficialReference *OfficialReferenceProvenance `json:"-"`
	// 发布上下文只标识本行来自哪一次发布，不属于价格内容。json:"-" 保证
	// 它们不进入 PricingDataHash、发布快照或价格合同，避免自引用哈希。
	ReleaseID          string `json:"-"`
	SourceRunID        string `json:"-"`
	FXVersion          string `json:"-"`
	BillingRuleVersion string `json:"-"`
}

var (
	channelPricingCacheMu sync.RWMutex
	channelPricingCache   = map[string]channelPricingCacheEntry{}
)

type channelPricingCacheEntry struct {
	pricing        *ChannelBillingPricing
	status         string
	lifecycle      string
	reason         string
	billableReason string
	exists         bool
	expiresAt      time.Time
}

const channelPricingCacheTTL = PricingCacheTTL

// ---------------------------------------------------------------------------
// P0 统一价格维度契约（整改施工单第 4 章 P0-01）
//
// 空值一律表示 UNKNOWN，绝不是通配符：UNKNOWN 不匹配任何明确条件，两个
// UNKNOWN 也不得因为"都没有声明"就被认定相同。
// ---------------------------------------------------------------------------

// UpstreamGroupConditionPrefix 把上游真实结算组编码进既有的 ConditionKey
// 维度。分组是价格身份的一部分：同一模型在不同组下的④渠道售价、⑤优特进价
// 和⑥优特售价都可能不同，禁止用「只有一行」或「最便宜的一行」猜结算组。
//
// 复用 ConditionKey 而不是新增数据库列，可让 PricingDimensionKey 唯一索引、
// 运行时缓存键和比较器自动获得分组身份，无需跨 SQLite/MySQL/PostgreSQL 的
// 破坏性迁移。空 ConditionKey 仍表示历史行未标注分组。
const UpstreamGroupConditionPrefix = "upstream_group:"

// UpstreamGroupConditionUnresolved 是解析分组失败时写入请求身份的哨兵值。
// 它永不会与任何落库价格行匹配，因此分组无法证明时选价 fail-closed。
const UpstreamGroupConditionUnresolved = UpstreamGroupConditionPrefix + "UNRESOLVED"

// UpstreamGroupConditionKey 返回规范化后的上游分组条件键。空组名不生成
// 条件键，避免把「未知」伪装成名为空的真实分组。
func UpstreamGroupConditionKey(group string) string {
	group = strings.TrimSpace(group)
	if group == "" {
		return ""
	}
	return UpstreamGroupConditionPrefix + group
}

// UpstreamGroupFromConditionKey 从条件键中提取上游分组。只有带明确前缀且
// 组名非空的键才是分组身份；哨兵值解析出的组名不会被选行器接受。
func UpstreamGroupFromConditionKey(conditionKey string) (string, bool) {
	group, ok := strings.CutPrefix(strings.TrimSpace(conditionKey), UpstreamGroupConditionPrefix)
	if !ok {
		return "", false
	}
	group = strings.TrimSpace(group)
	if group == "" {
		return "", false
	}
	return group, true
}

// ChannelPricingDimensions describes the exact conditions under which one
// price is published, purchased, or sold. It is the single dimension contract
// shared by the database identity, the runtime cache key and the comparison
// API; those three layers must never maintain separate definitions.
type ChannelPricingDimensions struct {
	Region       string `json:"region,omitempty"`
	DeploymentID string `json:"deployment_id,omitempty"`

	ServiceTier  string `json:"service_tier,omitempty"`
	ConditionKey string `json:"condition_key,omitempty"`

	// nil = UNKNOWN / undeclared, false = explicitly not this price type.
	// Never coerce nil into false: that would merge a batch price with an
	// explicitly non-batch price.
	Batch       *bool `json:"batch,omitempty"`
	LongContext *bool `json:"long_context,omitempty"`

	Unit               string `json:"unit,omitempty"`
	Currency           string `json:"currency,omitempty"`
	NormalizedCurrency string `json:"normalized_currency,omitempty"`

	// PriceDimension separates input, output, cache_read, cache_write,
	// audio_input, audio_output, image and other independently billed axes.
	PriceDimension string `json:"price_dimension,omitempty"`

	MinInputTokens int64 `json:"min_input_tokens,omitempty"`
	MaxInputTokens int64 `json:"max_input_tokens,omitempty"`

	TimeBand string `json:"time_band,omitempty"`
}

// Explicit price-condition states persisted in the identity columns.
const (
	ChannelPricingStateTrue    = "TRUE"
	ChannelPricingStateFalse   = "FALSE"
	ChannelPricingStateUnknown = "UNKNOWN"
)

// pricingStateFromBool maps a tri-state boolean to its persisted form. A nil
// pointer stays UNKNOWN and must never be written as FALSE.
func pricingStateFromBool(value *bool) string {
	if value == nil {
		return ChannelPricingStateUnknown
	}
	if *value {
		return ChannelPricingStateTrue
	}
	return ChannelPricingStateFalse
}

// boolPtrForDimensions is a helper for callers that have an explicit value.
func boolPtrForDimensions(value bool) *bool { return &value }

func normalizeDimensionValue(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func pricingBoolIdentity(value *bool) string {
	if value == nil {
		return "unknown"
	}
	if *value {
		return "true"
	}
	return "false"
}

// ChannelPricingDimensionsKey is the stable identity of the price conditions.
// It uses a fixed field order, never map iteration, so the same dimensions
// always produce the same key across processes and databases.
func ChannelPricingDimensionsKey(d ChannelPricingDimensions) string {
	values := []string{
		normalizeDimensionValue(d.Region),
		normalizeDimensionValue(d.DeploymentID),
		normalizeDimensionValue(d.ServiceTier),
		normalizeDimensionValue(d.ConditionKey),
		pricingBoolIdentity(d.Batch),
		pricingBoolIdentity(d.LongContext),
		normalizeDimensionValue(d.Unit),
		strings.ToUpper(strings.TrimSpace(d.Currency)),
		strings.ToUpper(strings.TrimSpace(d.NormalizedCurrency)),
		normalizeDimensionValue(d.PriceDimension),
		strconv.FormatInt(d.MinInputTokens, 10),
		strconv.FormatInt(d.MaxInputTokens, 10),
		normalizeDimensionValue(d.TimeBand),
	}
	return strings.Join(values, "\x00")
}

// ValidateChannelPricingDimensions checks the structural completeness of one
// price dimension. It deliberately does NOT claim to validate the currency
// code or the FX evidence: full currency/FX verification belongs to the
// evidence layer, and a non-empty string here is not proof of either.
func ValidateChannelPricingDimensions(d ChannelPricingDimensions) error {
	if strings.TrimSpace(d.Unit) == "" {
		return errors.New("pricing unit is required")
	}
	if strings.TrimSpace(d.PriceDimension) == "" {
		return errors.New("price dimension is required")
	}
	if d.MinInputTokens < 0 || d.MaxInputTokens < 0 {
		return errors.New("token range cannot be negative")
	}
	if d.MaxInputTokens > 0 && d.MinInputTokens > d.MaxInputTokens {
		return errors.New("invalid input token range")
	}
	return nil
}

// channelPricingDimensionsKeyDigest is the stable digest stored in the
// database identity column. The database and the cache share the same source
// key, so a condition cannot be unique in one layer and collide in another.
func channelPricingDimensionsKeyDigest(d ChannelPricingDimensions) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(ChannelPricingDimensionsKey(d))))
}

// triStateFromColumn parses a persisted TRUE/FALSE/UNKNOWN state. Anything
// unrecognized (including an empty pre-P0 column) is UNKNOWN, never false.
func triStateFromColumn(state string) *bool {
	switch strings.ToUpper(strings.TrimSpace(state)) {
	case ChannelPricingStateTrue:
		return boolPtrForDimensions(true)
	case ChannelPricingStateFalse:
		return boolPtrForDimensions(false)
	default:
		return nil
	}
}

// channelPricingRowDimensions reconstructs the tri-state dimensions from the
// persisted identity columns. Unknown states stay nil; they are never
// converted into false and never matched against a declared condition.
func channelPricingRowDimensions(row ChannelModelPricing) ChannelPricingDimensions {
	return ChannelPricingDimensions{
		Region:         strings.TrimSpace(row.Region),
		DeploymentID:   strings.TrimSpace(row.DeploymentId),
		ServiceTier:    strings.TrimSpace(row.ServiceTier),
		ConditionKey:   strings.TrimSpace(row.ConditionKey),
		Batch:          triStateFromColumn(row.BatchState),
		LongContext:    triStateFromColumn(row.LongContextState),
		Unit:           strings.TrimSpace(row.PricingUnit),
		Currency:       strings.TrimSpace(row.Currency),
		PriceDimension: strings.TrimSpace(row.PriceDimension),
	}
}

// applyChannelPricingDimensions writes a full dimension identity to the row.
// Nothing is inferred from a model name or a price amount: undeclared
// conditions are written as UNKNOWN.
func applyChannelPricingDimensions(row *ChannelModelPricing, d ChannelPricingDimensions) {
	row.ServiceTier = strings.TrimSpace(d.ServiceTier)
	row.ConditionKey = strings.TrimSpace(d.ConditionKey)
	row.BatchState = pricingStateFromBool(d.Batch)
	row.LongContextState = pricingStateFromBool(d.LongContext)
	row.PricingUnit = strings.TrimSpace(d.Unit)
	row.PriceDimension = strings.TrimSpace(d.PriceDimension)
	// Derive the digest through the same row-reconstruction path the BeforeSave
	// hook uses. Computing it from the incoming `d` instead would diverge
	// whenever a caller supplies evidence-only fields (e.g. normalized
	// currency) that are not persisted as identity columns.
	row.PricingDimensionKey = channelPricingDimensionsKeyDigest(channelPricingRowDimensions(*row))
}

// ChannelPricingIdentity is the full upstream identity a request is billed
// under. Provider, Region and Deployment select the price row; a request that
// cannot be matched must not fall back to another identity's price. Dimensions
// carries the remaining P0 conditions (service tier, batch, long context,
// condition key, unit, currency and price dimension).
type ChannelPricingIdentity struct {
	ChannelId    int
	Provider     string
	Region       string
	DeploymentId string
	ModelName    string

	Dimensions ChannelPricingDimensions
}

// CanonicalPricingIdentityKey 返回用于排序、去重与发布指纹的规范化价格身份。
// 身份必须覆盖所有实际参与价格唯一性判定的维度：渠道、供应商、地区、部署、
// 模型、币种、服务层级、来源，以及规范化报价 JSON 中的 unit / pricing mode /
// condition key / price dimension 等语义字段。禁止退化为只用模型名。
func CanonicalPricingIdentityKey(record ChannelOfficialPricingRecord) string {
	return strings.Join([]string{
		strconv.Itoa(record.ChannelId),
		record.Provider,
		record.ModelProvider,
		record.Region,
		record.DeploymentId,
		record.ModelName,
		record.Currency,
		record.ServiceTier,
		strings.TrimSpace(record.ConditionKey),
		record.Source,
		strings.TrimSpace(record.NormalizedPricing),
	}, "\x1f")
}

// Identity resolution outcomes that are not a plain "row missing".
const (
	ChannelPricingReasonIdentityMissing   = "identity_missing"
	ChannelPricingReasonIdentityAmbiguous = "identity_ambiguous"
)

// channelPurchasePrimaryUSD returns the channel quote for the primary
// dimension (input per 1M, or the per-call/second/minute amount). Nil means the
// provider published no purchase quote.
func channelPurchasePrimaryUSD(raw string) *float64 {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var view ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(raw, &view); err != nil {
		return nil
	}
	quote := view.ChannelPrice
	if quote == nil && len(view.ChannelPriceTiers) > 0 {
		quote = &view.ChannelPriceTiers[0]
	}
	if quote == nil {
		return nil
	}
	if quote.InputPerMillionUSD != nil {
		value := quote.InputPerMillionUSD.Float64()
		return &value
	}
	if quote.PerUnitUSD != nil {
		value := quote.PerUnitUSD.Float64()
		return &value
	}
	// A per-image or per-second quote stores its amount in price components, so the
	// tier carries no scalar field. One component states the channel price
	// unambiguously; several different amounts stay unattributed rather than
	// silently picking a resolution.
	var primary *float64
	for _, component := range quote.RawComponents {
		if !component.NormalizedUSD.Decimal().IsPositive() {
			continue
		}
		value := component.NormalizedUSD.Float64()
		if primary != nil && *primary != value {
			return nil
		}
		primary = &value
	}
	return primary
}

// isTokenPricingUnit reports the two spellings a per-million-token quote uses:
// the billing mode and the unit label upstream catalogs publish.
func isTokenPricingUnit(unit string) bool {
	unit = strings.TrimSpace(unit)
	return unit == "" || unit == ChannelPricingModePerMillionTokens || unit == "per_1m_tokens"
}

// channelPurchaseEstimateCost reduces a token-model channel quote to a
// per-dimension cost estimate. Settlement needs every metered dimension: a
// snapshot that only carries the primary input number books no cost for the
// output tokens the same request consumed, so the recorded procurement cost is
// systematically understated. The estimate is never marked verified and an
// operator-confirmed contract (SetChannelPurchaseCostFor) always takes
// precedence — this only describes what the upstream published.
func channelPurchaseEstimateCost(raw string) *ChannelPurchaseCost {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var view ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(raw, &view); err != nil {
		return nil
	}
	// An expression quote can only be priced by re-running the upstream rule,
	// which is what a stored contract is for; it keeps the primary-quote
	// fallback instead of being guessed from display scalars.
	if view.BillingMode == ChannelPricingModeTieredExpr || strings.TrimSpace(view.BillingExpr) != "" {
		return nil
	}
	bands := view.ChannelPriceTiers
	if len(bands) == 0 && view.ChannelPrice != nil {
		bands = []ChannelPricingTier{*view.ChannelPrice}
	}
	// Only token-unit quotes reduce to the per-dimension cost shape. A per-image
	// or per-second quote publishes one amount for the whole request, which the
	// primary-quote fallback already prices exactly.
	if !isTokenPricingUnit(view.Unit) || len(bands) == 0 {
		return nil
	}
	for _, band := range bands {
		if !isTokenPricingUnit(band.Unit) {
			return nil
		}
	}
	if !moneyPositive(bands[0].InputPerMillionUSD) {
		return nil
	}
	pricing := ChannelInternalPricing{
		Mode:  ChannelPricingModePerMillionTokens,
		Tiers: make([]ChannelInternalPricingTier, 0, len(bands)),
		Note:  "estimated from the upstream channel quote, not a confirmed contract",
	}
	for _, band := range bands {
		pricing.Tiers = append(pricing.Tiers, ChannelInternalPricingTier{
			RangeName:                             band.RangeName,
			TimeBand:                              band.TimeBand,
			MinInputTokens:                        band.MinInputTokens,
			MaxInputTokens:                        band.MaxInputTokens,
			InputUSDPerMillion:                    band.InputPerMillionUSD,
			OutputUSDPerMillion:                   band.OutputPerMillionUSD,
			CacheUSDPerMillion:                    band.CachePerMillionUSD,
			CreateCacheUSDPerMillion:              band.CreateCachePerMillionUSD,
			AudioInputUSDPerMillion:               band.AudioInputPerMillionUSD,
			AudioOutputUSDPerMillion:              band.AudioOutputPerMillionUSD,
			ImageInputUSDPerMillion:               band.ImageInputPerMillionUSD,
			ThinkingInputUSDPerMillion:            band.ThinkingInputPerMillionUSD,
			ThinkingOutputUSDPerMillion:           band.ThinkingOutputPerMillionUSD,
			ThinkingCacheUSDPerMillion:            band.ThinkingCachePerMillionUSD,
			ThinkingCreateCacheUSDPerMillion:      band.ThinkingCreateCachePerMillionUSD,
			ThinkingImageInputUSDPerMillion:       band.ThinkingImageInputPerMillionUSD,
			MultiInputOutputUSDPerMillion:         band.MultiInputOutputPerMillionUSD,
			ThinkingMultiInputOutputUSDPerMillion: band.ThinkingMultiInputOutputPerMillionUSD,
			PerUnitUSD:                            band.PerUnitUSD,
			Unit:                                  band.Unit,
		})
	}
	first := pricing.Tiers[0]
	pricing.InputUSDPerMillion = first.InputUSDPerMillion
	pricing.OutputUSDPerMillion = first.OutputUSDPerMillion
	pricing.CacheUSDPerMillion = first.CacheUSDPerMillion
	pricing.CreateCacheUSDPerMillion = first.CreateCacheUSDPerMillion
	if err := validatePurchaseCost(&pricing); err != nil {
		return nil
	}
	return &ChannelPurchaseCost{
		Pricing:   pricing,
		Verified:  false,
		Source:    view.Source,
		UpdatedAt: view.FetchedAt,
	}
}

// knownBailianInferenceProviders is the single registry of inference vendors
// that Alibaba Model Studio actually publishes prices for. Provider
// compatibility is proven by this registry, never by a model-name prefix or
// by the number of candidate rows. Keep this list in sync with the Bailian
// catalog vendor mapping in service/bailian_provider.go.
var knownBailianInferenceProviders = map[string]struct{}{
	"qwen": {}, "qwen-domain-model": {},
	"deepseek": {},
	"zhipu":    {}, "zhipu-ai": {}, "glm": {},
	"moonshot": {}, "moonshot-ai": {}, "kimi": {},
	"minimax": {}, "mini-max": {},
	"wan":        {},
	"happyhorse": {}, "happyoyster": {},
}

// IsKnownBailianInferenceProvider reports whether provider is a registered
// Bailian inference vendor. It is the only authority allowed to justify a
// Provider mismatch between a request identity and a stored price row.
func IsKnownBailianInferenceProvider(provider string) bool {
	_, ok := knownBailianInferenceProviders[strings.ToLower(strings.TrimSpace(provider))]
	return ok
}

// channelPricingProviderCompatible decides whether a stored row belongs to the
// requested Provider identity. The only accepted mismatch is the Bailian
// shape owned by channel 68 (Uter-Bailian): the row was persisted under the
// model's inference vendor and both Provider and ModelProvider independently
// prove that vendor. Channel 68 is independent of legacy Ali channel 17, so
// only its own "uterbailian" identity qualifies here — the old
// "alibaba-bailian" label is deliberately not recognised. An unknown provider,
// a missing ModelProvider, or a model name that merely looks like a Bailian
// model never qualifies.
func channelPricingProviderCompatible(requested ChannelPricingIdentity, row ChannelModelPricing) bool {
	requested = normalizePricingIdentity(requested)
	rowProvider := strings.TrimSpace(row.Provider)
	if requested.Provider == rowProvider {
		return true
	}
	if !strings.EqualFold(requested.Provider, "uterbailian") {
		return false
	}
	modelProvider := strings.TrimSpace(row.ModelProvider)
	if rowProvider == "" || modelProvider == "" {
		return false
	}
	if !strings.EqualFold(rowProvider, modelProvider) {
		return false
	}
	return IsKnownBailianInferenceProvider(rowProvider)
}

func normalizePricingIdentity(identity ChannelPricingIdentity) ChannelPricingIdentity {
	identity.Provider = strings.TrimSpace(identity.Provider)
	identity.Region = strings.TrimSpace(identity.Region)
	identity.DeploymentId = strings.TrimSpace(identity.DeploymentId)
	identity.ModelName = strings.TrimSpace(identity.ModelName)

	identity.Dimensions.Region = strings.TrimSpace(identity.Dimensions.Region)
	identity.Dimensions.DeploymentID = strings.TrimSpace(identity.Dimensions.DeploymentID)
	identity.Dimensions.ServiceTier = strings.TrimSpace(identity.Dimensions.ServiceTier)
	identity.Dimensions.ConditionKey = strings.TrimSpace(identity.Dimensions.ConditionKey)
	identity.Dimensions.Unit = strings.TrimSpace(identity.Dimensions.Unit)
	identity.Dimensions.Currency = strings.TrimSpace(identity.Dimensions.Currency)
	identity.Dimensions.NormalizedCurrency = strings.TrimSpace(identity.Dimensions.NormalizedCurrency)
	identity.Dimensions.PriceDimension = strings.TrimSpace(identity.Dimensions.PriceDimension)
	identity.Dimensions.TimeBand = strings.TrimSpace(identity.Dimensions.TimeBand)
	return identity
}

// validatePricingIdentityConsistency enforces the P0-02 compatibility rule:
// when a legacy field and its Dimensions counterpart are both declared they
// must agree. A conflict is identity_mismatch, never an excuse to pick one.
func validatePricingIdentityConsistency(identity ChannelPricingIdentity) error {
	identity = normalizePricingIdentity(identity)
	for _, pair := range [][2]string{
		{identity.Region, identity.Dimensions.Region},
		{identity.DeploymentId, identity.Dimensions.DeploymentID},
	} {
		if pair[0] != "" && pair[1] != "" &&
			normalizeDimensionValue(pair[0]) != normalizeDimensionValue(pair[1]) {
			return errors.New("identity_mismatch")
		}
	}
	return nil
}

// channelPricingCacheKey is the full identity cache key. It deliberately
// includes the same dimension key as the database identity and the comparison
// API: a batch price can no longer hit a standard price's cache entry.
func channelPricingCacheKey(identity ChannelPricingIdentity) string {
	identity = normalizePricingIdentity(identity)
	return strings.Join([]string{
		strconv.Itoa(identity.ChannelId),
		identity.Provider,
		identity.Region,
		identity.DeploymentId,
		identity.ModelName,
		ChannelPricingDimensionsKey(identity.Dimensions),
	}, "\x00")
}

// invalidateChannelPricingCache drops every cached identity for this model.
// The dimension key is appended after the model name and itself contains NUL
// separators, so a suffix match on the model name would silently miss every
// entry. Only the first five identity fields are compared here.
func invalidateChannelPricingCache(channelId int, modelName string) {
	prefix := strconv.Itoa(channelId) + "\x00"
	target := strings.TrimSpace(modelName)
	channelPricingCacheMu.Lock()
	for key := range channelPricingCache {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		parts := strings.SplitN(key, "\x00", 6)
		if len(parts) >= 5 && parts[4] == target {
			delete(channelPricingCache, key)
		}
	}
	channelPricingCacheMu.Unlock()
	// 定价行缓存与 /api/pricing 整表快照是两份缓存：只清前者会让定价页和
	// 折扣角标在最多 60 秒内继续用旧表达式渲染。所有 channel_model_pricing
	// 写入都经过这里，所以在这里统一清快照，避免每个调用点各自补一遍。
	dropPricingSnapshot()
}

// InvalidateChannelPricingCache clears every cached price after a bulk update.
func InvalidateChannelPricingCache() {
	channelPricingCacheMu.Lock()
	channelPricingCache = map[string]channelPricingCacheEntry{}
	channelPricingCacheMu.Unlock()
	dropPricingSnapshot()
}

// isDisplayOnlyOfficialPriceReviewReason 标记只描述官网官方价来源/展示状态的
// 原因。用户裁决：官网官方价仅用于展示，不参与任何对比、审核判断或计费门禁。
// 这些原因仍保留在 ReviewReasons 供审计回溯，但不能把价格行推入 needs_review。
func isDisplayOnlyOfficialPriceReviewReason(reason string) bool {
	normalized := strings.ToLower(strings.TrimSpace(reason))
	switch normalized {
	case "":
		return false
	case "derived_from_ratios", "historical_snapshot",
		"reference_price_billing_not_authorized",
		"official_price_and_ratio_conflict",
		"official_price_unit_unknown",
		"official_price_requires_independent_provider_identity":
		return true
	}
	if !strings.HasPrefix(normalized, "official ") {
		return false
	}
	return strings.Contains(normalized, "disagrees with") ||
		strings.Contains(normalized, "conflict") ||
		strings.Contains(normalized, "ambiguous") ||
		strings.Contains(normalized, "incomplete")
}

// hasBillableReviewReason 判断一组原因里是否存在真正阻断计费的审核原因。
// 空原因集合保持 fail-closed：历史行可能只写了 NeedsReview 而没有明细。
func hasBillableReviewReason(reasons []string) bool {
	if len(reasons) == 0 {
		return true
	}
	for _, reason := range reasons {
		if !isDisplayOnlyOfficialPriceReviewReason(reason) {
			return true
		}
	}
	return false
}

func officialPricingNeedsReview(raw string) bool {
	if strings.TrimSpace(raw) == "" {
		return false
	}
	var view ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(raw, &view); err != nil {
		return false
	}
	if !view.NeedsReview {
		return false
	}
	return hasBillableReviewReason(view.ReviewReasons)
}

func channelPricingVersion(row ChannelModelPricing) string {
	encoded, _ := common.Marshal([]any{
		row.ChannelId, row.Provider, row.Region, row.DeploymentId,
		row.ModelName, row.Currency, row.OfficialPricing,
		row.NormalizedPricing, row.InternalPricing, row.PurchasePricing, row.PricingSource,
	})
	return fmt.Sprintf("%x", sha256.Sum256(encoded))
}

// applyChannelPricingReleaseContext 把版本化发布的账本身份写入价格行。
// 只有 ActivatePricingVersion 同一事务内的写入才允许携带非空上下文；
// 普通同步或未走发布的改价必须传空记录，由本函数清空旧绑定。
func applyChannelPricingReleaseContext(row *ChannelModelPricing, record ChannelOfficialPricingRecord) {
	row.ReleaseID = strings.TrimSpace(record.ReleaseID)
	row.SourceRunID = strings.TrimSpace(record.SourceRunID)
	row.FXVersion = strings.TrimSpace(record.FXVersion)
	row.BillingRuleVersion = strings.TrimSpace(record.BillingRuleVersion)
}

// markUnversionedChannelPricingChange 是价格行所有非发布写路径的统一起点。
// 价格内容一旦脱离版本化发布被改动，旧 ReleaseID 就不再描述这行价格；
// 必须清空全部上下文字段并重算逐行内容版本，账单快照才能冻结到
// 「未记录」而不是伪造成属于上一次发布。
func markUnversionedChannelPricingChange(row *ChannelModelPricing) {
	row.ReleaseID = ""
	row.SourceRunID = ""
	row.FXVersion = ""
	row.BillingRuleVersion = ""
	row.PricingVersion = channelPricingVersion(*row)
}

func validPricePointer(value *Money) error {
	if value == nil {
		return nil
	}
	if value.Decimal().IsNegative() {
		return errors.New("price must be finite and non-negative")
	}
	return nil
}

func moneyPositive(value *Money) bool {
	return value != nil && value.Decimal().IsPositive()
}

// NormalizeChannelInternalPricing validates an operator-saved flat price and
// returns the multiplier form used by billing. The four ratio layers are
// normalized once and attached to the resolved contract; they are declarations
// for audit and scope gates, never a second multiplication of the sale price.
func NormalizeChannelInternalPricing(pricing *ChannelInternalPricing) (*ChannelBillingPricing, error) {
	if pricing == nil {
		return nil, errors.New("internal pricing is required")
	}
	layers := NormalizePricingRatioLayers(nil, pricing)
	if _, err := ResolveRatioLayers(layers); err != nil {
		return nil, err
	}
	result, err := normalizeChannelInternalPricingRaw(pricing)
	if result != nil {
		result.RatioLayers = layers
	}
	return result, err
}

func normalizeChannelInternalPricingRaw(pricing *ChannelInternalPricing) (*ChannelBillingPricing, error) {
	for _, value := range []*Money{
		pricing.InputUSDPerMillion, pricing.OutputUSDPerMillion,
		pricing.CacheUSDPerMillion, pricing.CreateCacheUSDPerMillion,
		pricing.AudioInputUSDPerMillion, pricing.AudioOutputUSDPerMillion,
		pricing.ImageInputUSDPerMillion, pricing.ThinkingInputUSDPerMillion,
		pricing.ThinkingOutputUSDPerMillion, pricing.ThinkingCacheUSDPerMillion,
		pricing.ThinkingCreateCacheUSDPerMillion, pricing.ThinkingImageInputUSDPerMillion,
		pricing.MultiInputOutputUSDPerMillion, pricing.ThinkingMultiInputOutputUSDPerMillion,
		pricing.PerCallUSD, pricing.PerSecondUSD, pricing.PerMinuteUSD,
	} {
		if err := validPricePointer(value); err != nil {
			return nil, err
		}
	}
	switch pricing.Mode {
	case ChannelPricingModePerMillionTokens:
		if !moneyPositive(pricing.InputUSDPerMillion) {
			return nil, errors.New("input price per 1M tokens is required")
		}
		if pricing.OutputUSDPerMillion == nil {
			return nil, errors.New("output price per 1M tokens is required")
		}
		inputDecimal := pricing.InputUSDPerMillion.Decimal()
		ratioToInput := func(value *Money) float64 {
			if value == nil {
				return 0
			}
			return value.Decimal().Div(inputDecimal).InexactFloat64()
		}
		result := &ChannelBillingPricing{
			Mode: ChannelPricingModePerMillionTokens,
			// USD/1M = ratio * (1_000_000 / QuotaPerUnit) = ratio * 2.
			ModelRatio: inputDecimal.Div(decimal.NewFromInt(2)).InexactFloat64(),
		}
		completion := ratioToInput(pricing.OutputUSDPerMillion)
		result.CompletionRatio = &completion
		if pricing.CacheUSDPerMillion != nil {
			cache := ratioToInput(pricing.CacheUSDPerMillion)
			result.CacheRatio = &cache
		}
		if pricing.CreateCacheUSDPerMillion != nil {
			createCache := ratioToInput(pricing.CreateCacheUSDPerMillion)
			result.CreateCacheRatio = &createCache
		}
		if moneyPositive(pricing.AudioInputUSDPerMillion) {
			ratio := ratioToInput(pricing.AudioInputUSDPerMillion)
			result.AudioRatio = &ratio
		} else {
			result.AudioRatio = pricing.AudioRatio
		}
		if moneyPositive(pricing.AudioOutputUSDPerMillion) && moneyPositive(pricing.OutputUSDPerMillion) {
			ratio := pricing.AudioOutputUSDPerMillion.Decimal().
				Div(pricing.OutputUSDPerMillion.Decimal()).InexactFloat64()
			result.AudioCompletionRatio = &ratio
		} else {
			result.AudioCompletionRatio = pricing.AudioCompletionRatio
		}
		if internalPricingHasModalityPrices(pricing) {
			expr, err := buildFlatInternalExpression(ChannelInternalPricingTier{
				InputUSDPerMillion: pricing.InputUSDPerMillion, OutputUSDPerMillion: pricing.OutputUSDPerMillion,
				CacheUSDPerMillion: pricing.CacheUSDPerMillion, CreateCacheUSDPerMillion: pricing.CreateCacheUSDPerMillion,
				AudioInputUSDPerMillion: pricing.AudioInputUSDPerMillion, AudioOutputUSDPerMillion: pricing.AudioOutputUSDPerMillion,
				ImageInputUSDPerMillion: pricing.ImageInputUSDPerMillion, ThinkingInputUSDPerMillion: pricing.ThinkingInputUSDPerMillion,
				ThinkingOutputUSDPerMillion: pricing.ThinkingOutputUSDPerMillion, ThinkingCacheUSDPerMillion: pricing.ThinkingCacheUSDPerMillion,
				ThinkingCreateCacheUSDPerMillion:      pricing.ThinkingCreateCacheUSDPerMillion,
				ThinkingImageInputUSDPerMillion:       pricing.ThinkingImageInputUSDPerMillion,
				MultiInputOutputUSDPerMillion:         pricing.MultiInputOutputUSDPerMillion,
				ThinkingMultiInputOutputUSDPerMillion: pricing.ThinkingMultiInputOutputUSDPerMillion,
				Unit:                                  ChannelPricingModePerMillionTokens,
			})
			if err != nil {
				return nil, err
			}
			result.BillingExpr = expr
		}
		return result, nil
	case ChannelPricingModePerCall:
		if pricing.PerCallUSD == nil || pricing.PerCallUSD.Decimal().IsNegative() {
			return nil, errors.New("per-call price is required")
		}
		return &ChannelBillingPricing{Mode: ChannelPricingModePerCall, UsePrice: true, ModelPrice: pricing.PerCallUSD.Float64()}, nil
	case ChannelPricingModeTieredExpr:
		if strings.TrimSpace(pricing.BillingExpr) == "" {
			return nil, errors.New("tiered billing expression is required")
		}
		if _, err := billingexpr.CompileFromCache(pricing.BillingExpr); err != nil {
			return nil, fmt.Errorf("invalid billing expression: %w", err)
		}
		return &ChannelBillingPricing{Mode: ChannelPricingModeTieredExpr, BillingExpr: pricing.BillingExpr}, nil
	case ChannelPricingModePerSecond:
		// Per-second prices bill through the task usage expression. A billing
		// form is still returned so the price can be stored; token/per-call
		// paths must reject UsePerSecond instead of treating it as free.
		if !moneyPositive(pricing.PerSecondUSD) {
			return nil, errors.New("per-second price is required")
		}
		return &ChannelBillingPricing{Mode: ChannelPricingModePerSecond, UsePerSecond: true, PerSecondPrice: pricing.PerSecondUSD.Float64()}, nil
	case ChannelPricingModeTieredTable:
		expr, err := buildInternalTierExpression(pricing.Tiers)
		if err != nil {
			return nil, err
		}
		return &ChannelBillingPricing{Mode: ChannelPricingModeTieredTable, BillingExpr: expr}, nil
	case ChannelPricingModePerMinute:
		// Seconds are the task usage unit. A per-minute quote is normalized to
		// its per-second equivalent so the same duration billing path applies.
		if !moneyPositive(pricing.PerMinuteUSD) {
			return nil, errors.New("per-minute price is required")
		}
		return &ChannelBillingPricing{
			Mode: ChannelPricingModePerMinute, UsePerSecond: true, PerSecondPrice: pricing.PerMinuteUSD.Decimal().Div(decimal.NewFromInt(60)).InexactFloat64(),
		}, nil
	default:
		return nil, errors.New("unsupported internal pricing mode")
	}
}

// internalPricingHasModalityPrices reports whether the operator set a price
// that the ratio form cannot express. Those prices require the expression
// engine so image, reasoning and multimodal tokens are not billed as text.
func internalPricingHasModalityPrices(pricing *ChannelInternalPricing) bool {
	return pricing.ImageInputUSDPerMillion != nil ||
		pricing.ThinkingInputUSDPerMillion != nil ||
		pricing.ThinkingOutputUSDPerMillion != nil ||
		pricing.ThinkingCacheUSDPerMillion != nil ||
		pricing.ThinkingCreateCacheUSDPerMillion != nil ||
		pricing.ThinkingImageInputUSDPerMillion != nil ||
		pricing.MultiInputOutputUSDPerMillion != nil ||
		pricing.ThinkingMultiInputOutputUSDPerMillion != nil
}

// buildFlatInternalExpression renders one per-token sale price set as a billing
// expression. Dimension terms appear only when the operator priced them; the
// engine then charges that usage at its own price instead of the text price.
func buildFlatInternalExpression(tier ChannelInternalPricingTier) (string, error) {
	terms := tierTokenExpressionTerms(tier)
	if len(terms) == 0 {
		return "", errors.New("token price expression has no billable term")
	}
	expr := strings.Join(terms, " + ")
	if _, err := billingexpr.CompileFromCache(expr); err != nil {
		return "", fmt.Errorf("token price expression is invalid: %w", err)
	}
	return expr, nil
}

// tierTokenExpressionTerms builds the priced terms for one token tier. The
// engine variables are p (text input), img (image input), c (output), cr
// (cache read), cc (cache write), ai/ao (audio), rt (reasoning tokens).
func tierTokenExpressionTerms(tier ChannelInternalPricingTier) []string {
	if !moneyPositive(tier.InputUSDPerMillion) {
		return nil
	}
	input := *tier.InputUSDPerMillion
	terms := []string{}
	if moneyPositive(tier.ThinkingInputUSDPerMillion) &&
		!tier.ThinkingInputUSDPerMillion.Decimal().Equal(input.Decimal()) {
		terms = append(terms, fmt.Sprintf("p * (rt > 0 ? %s : %s)",
			formatInternalPrice(*tier.ThinkingInputUSDPerMillion), formatInternalPrice(input)))
	} else {
		terms = append(terms, "p * "+formatInternalPrice(input))
	}
	if moneyPositive(tier.ImageInputUSDPerMillion) {
		image := *tier.ImageInputUSDPerMillion
		if moneyPositive(tier.ThinkingImageInputUSDPerMillion) &&
			!tier.ThinkingImageInputUSDPerMillion.Decimal().Equal(image.Decimal()) {
			terms = append(terms, fmt.Sprintf("img * (rt > 0 ? %s : %s)",
				formatInternalPrice(*tier.ThinkingImageInputUSDPerMillion), formatInternalPrice(image)))
		} else {
			terms = append(terms, "img * "+formatInternalPrice(image))
		}
	}
	if moneyPositive(tier.OutputUSDPerMillion) {
		output := *tier.OutputUSDPerMillion
		normalOutput := formatInternalPrice(output)
		if moneyPositive(tier.MultiInputOutputUSDPerMillion) &&
			!tier.MultiInputOutputUSDPerMillion.Decimal().Equal(output.Decimal()) {
			normalOutput = fmt.Sprintf("(img > 0 ? %s : %s)",
				formatInternalPrice(*tier.MultiInputOutputUSDPerMillion), normalOutput)
		}
		if moneyPositive(tier.ThinkingOutputUSDPerMillion) &&
			!tier.ThinkingOutputUSDPerMillion.Decimal().Equal(output.Decimal()) {
			thinkingOutput := formatInternalPrice(*tier.ThinkingOutputUSDPerMillion)
			if moneyPositive(tier.ThinkingMultiInputOutputUSDPerMillion) &&
				!tier.ThinkingMultiInputOutputUSDPerMillion.Decimal().Equal(tier.ThinkingOutputUSDPerMillion.Decimal()) {
				thinkingOutput = fmt.Sprintf("(img > 0 ? %s : %s)",
					formatInternalPrice(*tier.ThinkingMultiInputOutputUSDPerMillion), thinkingOutput)
			}
			terms = append(terms, fmt.Sprintf("c * (rt > 0 ? %s : %s)", thinkingOutput, normalOutput))
		} else {
			terms = append(terms, "c * "+normalOutput)
		}
	}
	if moneyPositive(tier.CacheUSDPerMillion) {
		cache := *tier.CacheUSDPerMillion
		if moneyPositive(tier.ThinkingCacheUSDPerMillion) &&
			!tier.ThinkingCacheUSDPerMillion.Decimal().Equal(cache.Decimal()) {
			terms = append(terms, fmt.Sprintf("cr * (rt > 0 ? %s : %s)",
				formatInternalPrice(*tier.ThinkingCacheUSDPerMillion), formatInternalPrice(cache)))
		} else {
			terms = append(terms, "cr * "+formatInternalPrice(cache))
		}
	}
	if moneyPositive(tier.CreateCacheUSDPerMillion) {
		createCache := *tier.CreateCacheUSDPerMillion
		if moneyPositive(tier.ThinkingCreateCacheUSDPerMillion) &&
			!tier.ThinkingCreateCacheUSDPerMillion.Decimal().Equal(createCache.Decimal()) {
			terms = append(terms, fmt.Sprintf("cc * (rt > 0 ? %s : %s)",
				formatInternalPrice(*tier.ThinkingCreateCacheUSDPerMillion), formatInternalPrice(createCache)))
		} else {
			terms = append(terms, "cc * "+formatInternalPrice(createCache))
		}
	}
	if moneyPositive(tier.AudioInputUSDPerMillion) {
		terms = append(terms, "ai * "+formatInternalPrice(*tier.AudioInputUSDPerMillion))
	}
	if moneyPositive(tier.AudioOutputUSDPerMillion) {
		terms = append(terms, "ao * "+formatInternalPrice(*tier.AudioOutputUSDPerMillion))
	}
	return terms
}

// buildInternalTierExpression compiles operator tier prices into the billing
// expression language. Only token tiers in one time band are executable: a
// time-of-day price cannot be selected from the request body, so it is rejected
// instead of being charged at the wrong band.
func buildInternalTierExpression(tiers []ChannelInternalPricingTier) (string, error) {
	if len(tiers) == 0 {
		return "", errors.New("tiered pricing requires at least one tier")
	}
	sorted := append([]ChannelInternalPricingTier(nil), tiers...)
	bands := make(map[string]bool)
	hasEmptyBand := false
	for i := range sorted {
		tier := &sorted[i]
		band := strings.TrimSpace(tier.TimeBand)
		if band == "" {
			hasEmptyBand = true
		} else {
			bands[band] = true
		}
		if tier.Unit != "" && tier.Unit != ChannelPricingModePerMillionTokens && tier.Unit != "per_1m_tokens" {
			return "", fmt.Errorf("tier %q unit %q is not executable", tier.RangeName, tier.Unit)
		}
		if !moneyPositive(tier.InputUSDPerMillion) {
			return "", fmt.Errorf("tier %q requires a positive input price", tier.RangeName)
		}
		if tier.OutputUSDPerMillion != nil && tier.OutputUSDPerMillion.Decimal().IsNegative() {
			return "", fmt.Errorf("tier %q output price must be non-negative", tier.RangeName)
		}
		if tier.CacheUSDPerMillion != nil && tier.CacheUSDPerMillion.Decimal().IsNegative() {
			return "", fmt.Errorf("tier %q cache price must be non-negative", tier.RangeName)
		}
		if tier.CreateCacheUSDPerMillion != nil && tier.CreateCacheUSDPerMillion.Decimal().IsNegative() {
			return "", fmt.Errorf("tier %q cache write price must be non-negative", tier.RangeName)
		}
		for _, value := range []*Money{
			tier.ImageInputUSDPerMillion, tier.ThinkingInputUSDPerMillion,
			tier.ThinkingOutputUSDPerMillion, tier.ThinkingCacheUSDPerMillion,
			tier.ThinkingCreateCacheUSDPerMillion, tier.ThinkingImageInputUSDPerMillion,
			tier.MultiInputOutputUSDPerMillion, tier.ThinkingMultiInputOutputUSDPerMillion,
			tier.AudioInputUSDPerMillion, tier.AudioOutputUSDPerMillion,
		} {
			if value != nil && value.Decimal().IsNegative() {
				return "", fmt.Errorf("tier %q has a negative dimension price", tier.RangeName)
			}
		}
	}
	if len(bands) > 1 || (len(bands) == 1 && hasEmptyBand) {
		return "", errors.New("tiered sale prices cannot mix time bands")
	}
	sort.SliceStable(sorted, func(i, j int) bool {
		mi, mj := sorted[i].MaxInputTokens, sorted[j].MaxInputTokens
		if mi == 0 {
			return false
		}
		if mj == 0 {
			return true
		}
		return mi < mj
	})
	names := make(map[string]int, len(sorted))
	parts := make([]string, 0, len(sorted))
	for i, tier := range sorted {
		name := strings.TrimSpace(tier.RangeName)
		name = strings.ReplaceAll(name, `"`, "")
		if name == "" {
			name = fmt.Sprintf("tier-%d", i+1)
		}
		names[name]++
		if names[name] > 1 {
			name = fmt.Sprintf("%s-%d", name, names[name])
		}
		terms := tierTokenExpressionTerms(ChannelInternalPricingTier{
			InputUSDPerMillion: tier.InputUSDPerMillion, OutputUSDPerMillion: tier.OutputUSDPerMillion,
			CacheUSDPerMillion: tier.CacheUSDPerMillion, CreateCacheUSDPerMillion: tier.CreateCacheUSDPerMillion,
			AudioInputUSDPerMillion: tier.AudioInputUSDPerMillion, AudioOutputUSDPerMillion: tier.AudioOutputUSDPerMillion,
			ImageInputUSDPerMillion: tier.ImageInputUSDPerMillion, ThinkingInputUSDPerMillion: tier.ThinkingInputUSDPerMillion,
			ThinkingOutputUSDPerMillion: tier.ThinkingOutputUSDPerMillion, ThinkingCacheUSDPerMillion: tier.ThinkingCacheUSDPerMillion,
			ThinkingCreateCacheUSDPerMillion:      tier.ThinkingCreateCacheUSDPerMillion,
			ThinkingImageInputUSDPerMillion:       tier.ThinkingImageInputUSDPerMillion,
			MultiInputOutputUSDPerMillion:         tier.MultiInputOutputUSDPerMillion,
			ThinkingMultiInputOutputUSDPerMillion: tier.ThinkingMultiInputOutputUSDPerMillion,
		})
		if len(terms) == 0 {
			return "", fmt.Errorf("tier %q has no billable term", tier.RangeName)
		}
		parts = append(parts, fmt.Sprintf(`tier("%s", %s)`, name, strings.Join(terms, " + ")))
	}
	expr := parts[len(parts)-1]
	for i := len(parts) - 2; i >= 0; i-- {
		limit := sorted[i].MaxInputTokens
		condition := "true"
		if limit > 0 {
			condition = fmt.Sprintf("len <= %d", limit)
		}
		expr = fmt.Sprintf("%s ? %s : %s", condition, parts[i], expr)
	}
	if _, err := billingexpr.CompileFromCache(expr); err != nil {
		return "", fmt.Errorf("tiered sale expression is invalid: %w", err)
	}
	return expr, nil
}

func formatInternalPrice(value Money) string {
	return value.String()
}

// IsAutoDerivedPricingSource reports whether a sale price was written by an
// upstream sync or another automatic rule. Only these may be replaced or
// cleared automatically; operator, batch and approved prices are never touched.
// Every subsystem that decides "is this price automatic?" must use this list,
// otherwise one of them treats a synced price as manual and silently refuses to
// act on it.
func IsAutoDerivedPricingSource(source string) bool {
	source = strings.ToLower(strings.TrimSpace(source))
	for _, prefix := range []string{
		"uterroute-", "bailian-", "newapi-", "newapi:",
		"generic-", "generic:", "uterapi-", "uterapi:", "apiko-",
		// 品牌渠道（66 Uter-Claude / 67 Uter-GPT）的自动售价来源是
		// "uterclaude:/api/pricing#group=..." 与 "utergpt:..."。缺这两条时
		// PricingOwnerForSource 会把这些自动生成的售价判成 OPERATOR，
		// PricingOwnerBlocksBatchRule 随即永久阻断批量规则，运营配好的
		// 倍率一次也应用不上（RULE_MANUAL_PRICE_PROTECTED），售价一直停在
		// 上游表达式换算值。凡是为某个 provider 新增来源标签，必须同时
		// 在本白名单登记，否则「自动」会被当成「人工」。
		"uterclaude-", "uterclaude:", "utergpt-", "utergpt:",
	} {
		if strings.HasPrefix(source, prefix) {
			return true
		}
	}
	return false
}

func autoDerivedInternalSource(source string) bool {
	return IsAutoDerivedPricingSource(source)
}

// internalPricingReplaceable reports whether a sync may rewrite the stored
// internal price. An empty row and a previously sync-derived price are
// replaceable; anything an operator saved is preserved.
func internalPricingSource(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	var pricing ChannelInternalPricing
	if err := common.UnmarshalJsonStr(raw, &pricing); err != nil {
		return ""
	}
	return pricing.Source
}

func internalPricingReplaceable(raw string) bool {
	if strings.TrimSpace(raw) == "" {
		return true
	}
	var pricing ChannelInternalPricing
	if err := common.UnmarshalJsonStr(raw, &pricing); err != nil {
		return false
	}
	return autoDerivedInternalSource(pricing.Source)
}

// IncomingChannelPricingStatus classifies a freshly fetched price row exactly
// as the persistence layer does. Read-only previews use the same helper so the
// creation wizard can never report a model as billable when the authoritative
// sync would keep it in review.
func IncomingChannelPricingStatus(record ChannelOfficialPricingRecord) string {
	reviewOnly := officialPricingNeedsReview(record.NormalizedPricing)
	autoInternal := record.InternalPricing != "" &&
		autoDerivedInternalSource(internalPricingSource(record.InternalPricing))
	if reviewOnly && (record.InternalPricing == "" || autoInternal) {
		return ChannelPricingStatusNeedsReview
	}
	if record.InternalPricing != "" {
		return ChannelPricingStatusConfigured
	}
	return ChannelPricingStatusOfficialOnly
}

// PricingOwnerForSource maps the historical Source label onto the explicit
// ownership contract. Unknown sources are treated as operator-entered so a
// sync can never guess that a price is replaceable.
func PricingOwnerForSource(source string) string {
	source = strings.ToLower(strings.TrimSpace(source))
	switch {
	case source == "":
		return ""
	case IsAutoDerivedPricingSource(source):
		return ChannelPricingOwnerAuto
	case source == "review-approved", source == "batch-approved":
		return ChannelPricingOwnerApproved
	case source == "batch":
		return ChannelPricingOwnerBatch
	default:
		return ChannelPricingOwnerOperator
	}
}

// PricingOwnerBlocksBatchRule 判断一条销售价是否由人工或审批设定，因而不
// 应被批量规则或自动同步覆盖。批量规则自己写入的价格（BATCH）与自动来源
// 价格（AUTO）允许被下一次规则刷新；OPERATOR、APPROVED 以及来源未知的
// 历史行一律阻断。
//
// 判据只依赖持久化的 owner / Source，绝不读取可编辑的 Note 字符串。AUTO
// owner 仍要求销售价自身的 Source 是自动来源，防止残留 owner 标签把人工
// 售价误标为可刷新。这里与 pricingReplaceableByOwner 的上游同步保护语义
// 有意不同：后者连 BATCH 也保护，而批量引擎必须能重算自己写过的价格。
func PricingOwnerBlocksBatchRule(owner, source string) bool {
	effectiveOwner := strings.TrimSpace(owner)
	if effectiveOwner == "" {
		effectiveOwner = PricingOwnerForSource(source)
	}
	switch effectiveOwner {
	case ChannelPricingOwnerBatch:
		return false
	case ChannelPricingOwnerAuto:
		return !IsAutoDerivedPricingSource(source)
	default:
		// OPERATOR / APPROVED / 空来源（未知历史行）都受保护。
		return true
	}
}

// pricingReplaceableByOwner is the single authority for sync overwrite rules.
// Legacy rows without an owner fall back to their Source label.
func pricingReplaceableByOwner(owner, raw string) bool {
	bySource := internalPricingReplaceable(raw)
	if strings.TrimSpace(owner) == "" {
		return bySource
	}
	// An explicit non-AUTO owner is authoritative. An AUTO owner still needs
	// the stored source to look automatic: a raw/import write can leave a stale
	// owner behind, and that must never make an operator price replaceable.
	if owner != ChannelPricingOwnerAuto || !bySource {
		return false
	}
	// D2/§2.3：自动同步把官方价派生为销售价（internal_pricing）是一次明确的
	// 跨类写入，必须由统一守卫放行。这里委托 guardPriceWriteToSalePrice，
	// 同时覆盖旧的 owner 兼容例外与新增的来源主权否决，避免两条判定链漂移。
	return guardPriceWriteToSalePrice(owner, raw) == nil
}

// guardPriceWriteToSalePrice 是销售价字段写入的唯一前置守卫封装。
//
// 它同时执行两条独立判定：
//  1. PriceWriteGuard 校验写入价格身份与字段身份一致。这里的 InternalPricing
//     是销售价规则引擎生成后的产物，身份为 UTER_SALE_PRICE，不再是官方价，
//     因此不再依赖任何 AUTO 跨类例外（施工单 §3.7.2）；
//  2. GuardPriceWriteBySource 对厂商官方标价源写销售价一律 fail-closed。
//
// owner 为空时按价格自身的来源推导，兼容历史行；空来源不被来源守卫误判为
// 官方标价源。
func guardPriceWriteToSalePrice(owner, raw string) error {
	source := internalPricingSource(raw)
	effectiveOwner := strings.TrimSpace(owner)
	if effectiveOwner == "" {
		effectiveOwner = PricingOwnerForSource(source)
	}
	if source != "" {
		intent := PriceWriteIntent{
			Field:  "internal_pricing",
			Class:  PriceKindClassUterSalePrice,
			Owner:  effectiveOwner,
			Source: source,
		}
		if cross, reason := (PriceWriteGuard{}).DetectCrossClassWrite(intent); cross {
			return fmt.Errorf("cross-class price write rejected: %s", reason)
		}
	}
	return GuardPriceWriteBySource("internal_pricing", source, effectiveOwner)
}

// guardOfficialSyncSalePriceWrite 是官方价同步链写销售价的前置守卫。
// 拒绝只影响销售价字段，官方价字段仍须正常写入，不能让治理守卫反过来
// 破坏官方价同步。
func guardOfficialSyncSalePriceWrite(record ChannelOfficialPricingRecord) error {
	if strings.TrimSpace(record.InternalPricing) == "" {
		return nil
	}
	if err := guardPriceWriteToSalePrice("", record.InternalPricing); err != nil {
		return fmt.Errorf(
			"official sync sale price write rejected for channel %d model %s: %w",
			record.ChannelId, record.ModelName, err,
		)
	}
	return nil
}

// PricingOwnerProtectionIntact probes the owner-aware overwrite contract with
// representative inputs. It is the evidence behind the manual_price_protection
// activation gate: the gate passes only if an explicit non-AUTO owner survives
// an automatic sync AND an AUTO owner with an auto-derived source remains
// refreshable. A broken replaceable rule makes this return false, so the gate
// is falsifiable instead of a hardcoded true. The rule is injectable so tests
// can prove the probe fails when protection regresses.
func PricingOwnerProtectionIntact(replaceable func(owner, raw string) bool) bool {
	if replaceable == nil {
		return false
	}
	manualRaw := `{"source":"manual","input_per_million_usd":1}`
	batchRaw := `{"source":"batch","input_per_million_usd":1}`
	approvedRaw := `{"source":"review-approved","input_per_million_usd":1}`
	autoRaw := `{"source":"newapi-expression","input_per_million_usd":1}`
	// Explicit operators must never be replaceable by an automatic sync.
	for _, owner := range []string{
		ChannelPricingOwnerOperator, ChannelPricingOwnerBatch, ChannelPricingOwnerApproved,
	} {
		if replaceable(owner, manualRaw) || replaceable(owner, batchRaw) || replaceable(owner, approvedRaw) {
			return false
		}
	}
	// The automatic path must still be able to refresh its own rows; a rule
	// that freezes everything would silently strand stale prices.
	if !replaceable(ChannelPricingOwnerAuto, autoRaw) || !replaceable("", autoRaw) {
		return false
	}
	return true
}

// ManualPriceProtectionIntact probes the production owner rule. It is the
// real signal consumed by the Uter Route version activation gate.
func ManualPriceProtectionIntact() bool {
	return PricingOwnerProtectionIntact(pricingReplaceableByOwner)
}

// IsAutoDerivedPricingRowFor is the owner-aware variant used when changing a
// row's provider identity; manual, batch and approved rows are never removed.
func IsAutoDerivedPricingRowFor(owner, source, internalPricing string) bool {
	bySource := IsAutoDerivedPricingRow(source, internalPricing)
	if strings.TrimSpace(owner) == "" {
		return bySource
	}
	return owner == ChannelPricingOwnerAuto && bySource
}

// IsAutoDerivedPricingRow reports whether a whole pricing row was produced by an
// upstream sync, judged by the record source or the sale-price source. Used when
// a channel has to drop rows written under a provider identity it no longer
// speaks; operator and batch rows must survive that cleanup.
func IsAutoDerivedPricingRow(source, internalPricing string) bool {
	return IsAutoDerivedPricingSource(source) ||
		IsAutoDerivedPricingSource(internalPricingSource(internalPricing))
}

// DeleteAutoDerivedPricingForOtherProvider removes the pricing rows of one
// channel that belong to a different provider identity and were written
// automatically. Operator and batch rows are never removed; kept reports how
// many such rows were left for manual review.
func DeleteAutoDerivedPricingForOtherProvider(channelID int, keepProvider string) (removed int, kept int, err error) {
	if channelID <= 0 {
		return 0, 0, nil
	}
	var rows []ChannelModelPricing
	if err := DB.Where("channel_id = ? AND provider <> ?", channelID, keepProvider).Find(&rows).Error; err != nil {
		return 0, 0, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if !IsAutoDerivedPricingRowFor(row.PricingOwner, row.PricingSource, row.InternalPricing) {
			kept++
			continue
		}
		ids = append(ids, row.Id)
	}
	if len(ids) == 0 {
		return 0, kept, nil
	}
	if err := DB.Where("id IN ?", ids).Delete(&ChannelModelPricing{}).Error; err != nil {
		return 0, kept, err
	}
	InvalidateChannelPricingCache()
	return len(ids), kept, nil
}

// UpsertChannelOfficialPricing writes official data without touching the
// operator's internal price or status. Existing configured prices survive a
// re-sync; a model that has only official data stays official_only.
func UpsertChannelOfficialPricing(records []ChannelOfficialPricingRecord) (int, error) {
	if len(records) == 0 {
		return 0, nil
	}
	// Cross-check before opening the write transaction: the baseline lookup
	// queries the global DB on another connection and would deadlock a SQLite
	// writer that already holds the write lock.
	applyOfficialCrossCheck(records)
	written := 0
	err := DB.Transaction(func(tx *gorm.DB) error {
		n, err := UpsertChannelOfficialPricingInTx(tx, records)
		written = n
		return err
	})
	if err != nil {
		return 0, err
	}
	InvalidateChannelPricingWriteCaches(records, 0)
	return written, nil
}

var (
	// ErrReviewPricingWriteRejected 表示 review 行携带了不应存在的销售价或
	// 不是明确的 needs_review 快照，禁止按发布语义落库。
	ErrReviewPricingWriteRejected = errors.New("review pricing write must stay non-billable")
	// ErrDraftPricingSeedRejected 表示草稿种子夹带了采购成本或缺失来源身份，
	// 不能把未发布草稿伪装成已核验的采购凭证。
	ErrDraftPricingSeedRejected = errors.New("draft pricing seed must be provenance-only")
)

// UpsertChannelOfficialPricingForReview is the explicit non-publishing writer
// for upstream rows that still need operator review. It refuses a sale price,
// so a review-only row can never become a billable price by accident.
func UpsertChannelOfficialPricingForReview(records []ChannelOfficialPricingRecord) (int, error) {
	if len(records) == 0 {
		return 0, nil
	}
	for _, record := range records {
		if strings.TrimSpace(record.InternalPricing) != "" {
			return 0, fmt.Errorf("%w: model %s carries a sale price", ErrReviewPricingWriteRejected, record.ModelName)
		}
		var view ChannelOfficialPricing
		if common.UnmarshalJsonStr(record.NormalizedPricing, &view) != nil || !view.NeedsReview {
			return 0, fmt.Errorf("%w: model %s is not marked needs_review", ErrReviewPricingWriteRejected, record.ModelName)
		}
	}
	return UpsertChannelOfficialPricing(records)
}

// UpsertChannelOfficialPricingForDraftSeed is the explicit non-publishing
// writer for a channel wizard draft. It seeds provenance only: purchase cost
// must come from a verified contract/account path, never from a catalogue
// preview, and every row must carry a traceable source.
func UpsertChannelOfficialPricingForDraftSeed(records []ChannelOfficialPricingRecord) (int, error) {
	if len(records) == 0 {
		return 0, nil
	}
	for _, record := range records {
		if record.ChannelId <= 0 || strings.TrimSpace(record.ModelName) == "" ||
			strings.TrimSpace(record.Source) == "" {
			return 0, fmt.Errorf("%w: model %s lacks channel/model/source identity", ErrDraftPricingSeedRejected, record.ModelName)
		}
		if strings.TrimSpace(record.PurchasePricing) != "" {
			return 0, fmt.Errorf("%w: model %s carries a purchase cost", ErrDraftPricingSeedRejected, record.ModelName)
		}
	}
	return UpsertChannelOfficialPricing(records)
}

// UpsertChannelOfficialPricingInTx performs the same write as
// UpsertChannelOfficialPricing inside the caller's transaction. It lets a
// caller commit a discount-group option and its derived price rows together:
// either both become visible or neither does.
//
// The caller MUST run ApplyOfficialCrossCheckForChannelPricing before starting
// that transaction. The cross-check reads the global pricing snapshot on a
// separate connection, which cannot complete while this transaction holds the
// SQLite write lock.
// resolveDeclaredPricingCandidate narrows rows sharing the 5-column upstream
// identity by the conditions the incoming record actually declares. Group is
// part of the billing identity: a sync for one upstream group must never
// overwrite another group's row, and an ungrouped sync must never overwrite a
// grouped row. A caller with no declared condition may only adopt a row when
// exactly one candidate exists.
func resolveDeclaredPricingCandidate(
	candidates []ChannelModelPricing,
	serviceTier string,
	conditionKey string,
	channelId int,
	modelName string,
) (ChannelModelPricing, error) {
	declaredTier := strings.TrimSpace(serviceTier)
	declaredCondition := strings.TrimSpace(conditionKey)
	_, declaresGroup := UpstreamGroupFromConditionKey(declaredCondition)

	grouped := make([]ChannelModelPricing, 0, len(candidates))
	for _, candidate := range candidates {
		if _, ok := UpstreamGroupFromConditionKey(candidate.ConditionKey); ok {
			grouped = append(grouped, candidate)
		}
	}
	// An ungrouped writer must not silently adopt or overwrite a grouped row.
	// Returning record-not-found would create a second identity; return an
	// explicit ambiguity instead so the caller stops.
	if !declaresGroup && len(grouped) > 0 {
		return ChannelModelPricing{}, fmt.Errorf(
			"ambiguous channel pricing identity: identity_ambiguous for channel %d model %s: %d grouped price rows and no declared upstream group",
			channelId, modelName, len(grouped))
	}

	matched := make([]ChannelModelPricing, 0, 1)
	for _, candidate := range candidates {
		if declaresGroup {
			candidateGroup, ok := UpstreamGroupFromConditionKey(candidate.ConditionKey)
			if !ok || !strings.EqualFold(candidateGroup,
				mustUpstreamGroupFromConditionKey(declaredCondition)) {
				continue
			}
		} else if len(grouped) > 0 {
			continue
		}
		if declaredTier != "" &&
			!strings.EqualFold(strings.TrimSpace(candidate.ServiceTier), declaredTier) {
			continue
		}
		matched = append(matched, candidate)
	}

	switch len(matched) {
	case 0:
		return ChannelModelPricing{}, gorm.ErrRecordNotFound
	case 1:
		return matched[0], nil
	default:
		return ChannelModelPricing{}, fmt.Errorf(
			"ambiguous channel pricing identity: identity_ambiguous for channel %d model %s: %d rows for tier %q condition %q",
			channelId, modelName, len(matched), declaredTier, declaredCondition)
	}
}

func mustUpstreamGroupFromConditionKey(conditionKey string) string {
	group, ok := UpstreamGroupFromConditionKey(conditionKey)
	if !ok {
		return ""
	}
	return group
}

func UpsertChannelOfficialPricingInTx(tx *gorm.DB, records []ChannelOfficialPricingRecord) (int, error) {
	if len(records) == 0 {
		return 0, nil
	}
	written := 0
	err := tx.Transaction(func(tx *gorm.DB) error {
		for _, record := range records {
			record.ModelName = strings.TrimSpace(record.ModelName)
			if record.ChannelId <= 0 || record.ModelName == "" {
				continue
			}
			// P0-1：官方价同步链同样必须销售价写入主权守卫。拒绝时只剥离本次
			// 传入的销售价，官方价仍照常写入；更新分支用 salePriceRejected 区分
			// "本次没有销售价"与"本次销售价被拒绝"，避免误清既有价格。
			incomingSaleRaw := record.InternalPricing
			salePriceRejected := false
			if err := guardOfficialSyncSalePriceWrite(record); err != nil {
				salePriceRejected = true
				incomingSaleRaw = ""
				common.SysError(common.LogText("%v", err))
			}
			now := time.Now().Unix()
			// P0-02/4.10: enumerate candidates under the 5-column upstream
			// identity, then narrow by the declared service tier. First() here
			// would silently pick one of several price conditions and let a
			// standard sync overwrite a batch price.
			var candidates []ChannelModelPricing
			err := tx.Where(
				"channel_id = ? AND provider = ? AND region = ? AND deployment_id = ? AND model_name = ?",
				record.ChannelId, record.Provider, record.Region, record.DeploymentId, record.ModelName,
			).Find(&candidates).Error
			var existing ChannelModelPricing
			if err == nil {
				existing, err = resolveDeclaredPricingCandidate(candidates, record.ServiceTier, record.ConditionKey, record.ChannelId, record.ModelName)
			}
			// A legacy migration needs proof, not just a free slot: the incoming
			// row must be channel 68's Bailian vendor identity and ModelProvider
			// must be a registered Bailian inference vendor. A stale provider
			// label on any other channel is a different identity and must never
			// be rewritten. Channel 68 is independent of legacy Ali 17, so the
			// old "alibaba-bailian" label is deliberately not adopted.
			if errors.Is(err, gorm.ErrRecordNotFound) && record.ModelProvider != "" &&
				strings.EqualFold(strings.TrimSpace(record.Provider), "uterbailian") &&
				IsKnownBailianInferenceProvider(record.ModelProvider) {
				// Bailian rows may store the model vendor (qwen, ...) in
				// Provider. Match that identity once and rewrite it.
				var legacyCandidates []ChannelModelPricing
				if findErr := tx.Where(
					"channel_id = ? AND provider = ? AND region = ? AND deployment_id = ? AND model_name = ?",
					record.ChannelId, record.ModelProvider, record.Region, record.DeploymentId, record.ModelName,
				).Find(&legacyCandidates).Error; findErr != nil {
					return findErr
				}
				existing, err = resolveDeclaredPricingCandidate(
					legacyCandidates, record.ServiceTier, record.ConditionKey, record.ChannelId, record.ModelName)
			}
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Rows written before identity scoping have an empty provider,
				// region and deployment. Adopt that row instead of creating a
				// duplicate for the same model.
				var legacyCandidates []ChannelModelPricing
				if findErr := tx.Where(
					"channel_id = ? AND provider = ? AND region = ? AND deployment_id = ? AND model_name = ?",
					record.ChannelId, "", "", "", record.ModelName,
				).Find(&legacyCandidates).Error; findErr != nil {
					return findErr
				}
				existing, err = resolveDeclaredPricingCandidate(
					legacyCandidates, record.ServiceTier, record.ConditionKey, record.ChannelId, record.ModelName)
			}
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Last-resort legacy match: ONLY a row whose Provider is empty
				// qualifies as pre-identity-scoping history. An explicit provider
				// that merely shares region/deployment is a different price
				// identity; adopting it would overwrite that channel's cost and
				// sale price. Ambiguous candidates still fail closed.
				var candidates []ChannelModelPricing
				if findErr := tx.Where(
					"channel_id = ? AND provider = ? AND region = ? AND deployment_id = ? AND model_name = ?",
					record.ChannelId, "", record.Region, record.DeploymentId, record.ModelName,
				).Find(&candidates).Error; findErr != nil {
					return findErr
				}
				// Apply the declared service tier even on this legacy path:
				// adopting a standard row for a batch sync would overwrite a
				// different price condition.
				existing, err = resolveDeclaredPricingCandidate(
					candidates, record.ServiceTier, record.ConditionKey, record.ChannelId, record.ModelName)
			}
			if errors.Is(err, gorm.ErrRecordNotFound) {
				applyOfficialPriceEvidence(&record, nil)
				incoming := record
				incoming.InternalPricing = incomingSaleRaw
				row := ChannelModelPricing{
					ChannelId:          record.ChannelId,
					Provider:           record.Provider,
					ModelProvider:      record.ModelProvider,
					ModelName:          record.ModelName,
					Region:             record.Region,
					DeploymentId:       record.DeploymentId,
					ServiceTier:        strings.TrimSpace(record.ServiceTier),
					ConditionKey:       strings.TrimSpace(record.ConditionKey),
					Currency:           record.Currency,
					OfficialPricing:    record.OfficialPricing,
					NormalizedPricing:  record.NormalizedPricing,
					InternalPricing:    incomingSaleRaw,
					PurchasePricing:    record.PurchasePricing,
					PricingSource:      record.Source,
					PricingOwner:       PricingOwnerForSource(internalPricingSource(incomingSaleRaw)),
					PricingStatus:      ChannelPricingStatusOfficialOnly,
					FetchedAt:          record.FetchedAt,
					UpdatedAt:          now,
					LifecycleStatus:    ChannelModelLifecycleActive,
					LastSeenAt:         record.FetchedAt,
					LifecycleUpdatedAt: now,
				}
				// Review-only rows keep the generated ⑥ pricing contract; the
				// shared pricing_status gate is the only billing blocker.
				// An operator/batch price is an explicit decision and stays too.
				row.PricingStatus = IncomingChannelPricingStatus(incoming)
				applyChannelPricingReleaseContext(&row, record)
				row.PricingVersion = channelPricingVersion(row)
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
				written++
				continue
			}
			if err != nil {
				return err
			}
			applyOfficialPriceEvidence(&record, &existing)
			existing.Provider = record.Provider
			existing.ModelProvider = record.ModelProvider
			existing.Region = record.Region
			existing.DeploymentId = record.DeploymentId
			existing.ServiceTier = strings.TrimSpace(record.ServiceTier)
			existing.ConditionKey = strings.TrimSpace(record.ConditionKey)
			existing.Currency = record.Currency
			existing.OfficialPricing = record.OfficialPricing
			existing.NormalizedPricing = record.NormalizedPricing
			// A sync without a verified procurement contract must not erase an
			// operator-confirmed cost; only a prepared contract replaces it.
			// The decision is ownership-aware (§4.1/§4.6), not merely non-empty.
			if CanReplacePurchaseCost(existing.PurchasePricing, record.PurchasePricing) {
				existing.PurchasePricing = record.PurchasePricing
			}
			existing.PricingSource = record.Source
			existing.FetchedAt = record.FetchedAt
			existing.UpdatedAt = now
			reviewOnly := officialPricingNeedsReview(record.NormalizedPricing)
			incomingOwner := PricingOwnerForSource(internalPricingSource(incomingSaleRaw))
			replaceable := pricingReplaceableByOwner(existing.PricingOwner, existing.InternalPricing)
			if !salePriceRejected && incomingSaleRaw != "" && replaceable {
				existing.InternalPricing = incomingSaleRaw
				existing.PricingOwner = incomingOwner
				incoming := record
				incoming.InternalPricing = incomingSaleRaw
				if IncomingChannelPricingStatus(incoming) == ChannelPricingStatusNeedsReview {
					existing.PricingStatus = ChannelPricingStatusNeedsReview
				} else {
					existing.PricingStatus = ChannelPricingStatusConfigured
				}
			}
			// Official catalog syncs no longer derive a sale price. A row whose
			// previous internal price was auto-derived by the same provider
			// returns to official_only instead of silently staying billable.
			// A rejected incoming sale price is not an empty sync: never clear
			// the existing operator/auto price on that path.
			if !salePriceRejected && incomingSaleRaw == "" && replaceable {
				existing.InternalPricing = ""
				existing.PricingOwner = ""
				existing.PricingStatus = ChannelPricingStatusOfficialOnly
			}
			if reviewOnly && pricingReplaceableByOwner(existing.PricingOwner, existing.InternalPricing) {
				// A stale automatic sale price stays as the ⑥ contract but cannot
				// bill while the review flag is set. Operator, batch and approved
				// prices are explicit decisions and remain unaffected.
				existing.PricingStatus = ChannelPricingStatusNeedsReview
			} else if reviewOnly && existing.InternalPricing == "" {
				existing.PricingStatus = ChannelPricingStatusNeedsReview
			} else if existing.InternalPricing == "" && existing.PricingStatus != ChannelPricingStatusConfigured {
				existing.PricingStatus = ChannelPricingStatusOfficialOnly
			}
			if existing.PricingStatus == "" {
				existing.PricingStatus = ChannelPricingStatusOfficialOnly
			}
			applyChannelPricingReleaseContext(&existing, record)
			existing.PricingVersion = channelPricingVersion(existing)
			if err := tx.Save(&existing).Error; err != nil {
				return err
			}
			written++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return written, nil
}

// ApplyOfficialCrossCheckForChannelPricing is the cross-check entry point for
// callers that own their write transaction. It must be invoked before the
// transaction begins so its baseline lookup uses an independent connection.
func ApplyOfficialCrossCheckForChannelPricing(records []ChannelOfficialPricingRecord) {
	applyOfficialCrossCheck(records)
}

// InvalidateChannelPricingWriteCaches clears price presence and pricing caches
// after a committed channel-price write. It is shared by the standalone and
// transactional commit paths so neither can serve stale price rows.
func InvalidateChannelPricingWriteCaches(records []ChannelOfficialPricingRecord, channelID int) {
	for _, record := range records {
		InvalidateChannelPricingPresence(record.ChannelId)
	}
	if channelID > 0 {
		InvalidateChannelPricingPresence(channelID)
	}
	// 官方同步链是官方源、上游报价和表达式的共同生产者。只有实际携带对应
	// 字段的批次才递增该维度，避免无关批次的 comparison 缓存被误伤。
	if len(records) > 0 {
		InvalidateCacheDimension(CacheDimOfficialSource)
		if recordsCarryUpstreamQuote(records) {
			InvalidateCacheDimension(CacheDimUpstreamQuote)
		}
		if recordsCarryExpression(records) {
			InvalidateCacheDimension(CacheDimExpression)
		}
	}
	InvalidateChannelPricingCache()
	// 售价写入只失效售价派生缓存；官方价三维只在 records 确实携带官方
	// 同步数据时由上面的 CacheDimOfficialSource 失效，避免无关写价冲掉
	// `/api/pricing` 官方价快照。
	InvalidateSalePriceCaches()
}

func recordsCarryUpstreamQuote(records []ChannelOfficialPricingRecord) bool {
	for _, record := range records {
		raw := strings.TrimSpace(record.NormalizedPricing)
		if raw == "" {
			continue
		}
		var view ChannelOfficialPricing
		if common.UnmarshalJsonStr(raw, &view) == nil &&
			(view.ChannelPrice != nil || len(view.ChannelPriceTiers) > 0) {
			return true
		}
	}
	return false
}

func recordsCarryExpression(records []ChannelOfficialPricingRecord) bool {
	for _, record := range records {
		if raw := strings.TrimSpace(record.InternalPricing); raw != "" {
			var pricing ChannelInternalPricing
			if common.UnmarshalJsonStr(raw, &pricing) == nil && strings.TrimSpace(pricing.BillingExpr) != "" {
				return true
			}
		}
		raw := strings.TrimSpace(record.NormalizedPricing)
		if raw == "" {
			continue
		}
		var view ChannelOfficialPricing
		if common.UnmarshalJsonStr(raw, &view) == nil && strings.TrimSpace(view.BillingExpr) != "" {
			return true
		}
	}
	return false
}

// ClearAutoDerivedChannelPricing removes internal prices that a previous
// provider sync derived automatically. Operator, batch and scheduled prices are
// preserved. Returns the number of rows returned to official_only.
func ClearAutoDerivedChannelPricing(channelId int, sourcePrefix string) (int, error) {
	if DB == nil || channelId <= 0 || strings.TrimSpace(sourcePrefix) == "" {
		return 0, nil
	}
	var rows []ChannelModelPricing
	if err := DB.Where("channel_id = ? AND pricing_status = ?", channelId, ChannelPricingStatusConfigured).
		Find(&rows).Error; err != nil {
		return 0, err
	}
	cleared := 0
	for i := range rows {
		row := &rows[i]
		if !pricingReplaceableByOwner(row.PricingOwner, row.InternalPricing) ||
			!strings.HasPrefix(internalPricingSource(row.InternalPricing), sourcePrefix) {
			continue
		}
		row.InternalPricing = ""
		row.PricingOwner = ""
		row.PricingStatus = ChannelPricingStatusOfficialOnly
		row.UpdatedAt = time.Now().Unix()
		markUnversionedChannelPricingChange(row)
		if err := DB.Save(row).Error; err != nil {
			return cleared, err
		}
		cleared++
	}
	if cleared > 0 {
		InvalidateChannelPricingCache()
		InvalidateSalePriceCaches()
	}
	return cleared, nil
}

// MarkChannelPricingNeedsReviewForModels parks channel-scoped rows whose
// upstream group authorization has been withdrawn. Explicit operator/batch
// prices are preserved for audit but made non-billable by the status change;
// auto-derived prices are cleared so a later stale sync cannot revive them.
func MarkChannelPricingNeedsReviewForModels(channelId int, modelNames []string, reason string) (int, error) {
	if DB == nil || channelId <= 0 || len(modelNames) == 0 {
		return 0, nil
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "UPSTREAM_GROUP_AUTHORIZATION_REMOVED"
	}
	var rows []ChannelModelPricing
	if err := DB.Where("channel_id = ? AND model_name IN ?", channelId, modelNames).Find(&rows).Error; err != nil {
		return 0, err
	}
	updatedAt := time.Now().Unix()
	updated := 0
	for i := range rows {
		row := &rows[i]
		view := ChannelOfficialPricing{Currency: row.Currency, Source: row.PricingSource}
		if strings.TrimSpace(row.NormalizedPricing) != "" {
			if err := common.UnmarshalJsonStr(row.NormalizedPricing, &view); err != nil {
				view = ChannelOfficialPricing{Currency: row.Currency, Source: row.PricingSource}
			}
		}
		view.NeedsReview = true
		found := false
		for _, existing := range view.ReviewReasons {
			if existing == reason {
				found = true
				break
			}
		}
		if !found {
			view.ReviewReasons = append(view.ReviewReasons, reason)
		}
		if encoded, err := common.Marshal(view); err == nil {
			row.NormalizedPricing = string(encoded)
		}
		if pricingReplaceableByOwner(row.PricingOwner, row.InternalPricing) {
			row.InternalPricing = ""
			row.PricingOwner = ""
		}
		row.PricingStatus = ChannelPricingStatusNeedsReview
		row.UpdatedAt = updatedAt
		markUnversionedChannelPricingChange(row)
		if err := DB.Save(row).Error; err != nil {
			return updated, err
		}
		updated++
	}
	if updated > 0 {
		InvalidateChannelPricingCache()
		InvalidateSalePriceCaches()
	}
	return updated, nil
}

// ClearChannelPricingReviewForReason removes one specific review marker after
// the condition that raised it has been re-verified. Rows carrying other
// reasons keep their review state, so an unrelated authorization problem is
// never silently cleared by a successful sync for a different cause.
func ClearChannelPricingReviewForReason(channelID int, modelNames []string, reason string) (int, error) {
	if DB == nil || channelID <= 0 || len(modelNames) == 0 {
		return 0, nil
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return 0, nil
	}
	var rows []ChannelModelPricing
	if err := DB.Where("channel_id = ? AND model_name IN ?", channelID, modelNames).Find(&rows).Error; err != nil {
		return 0, err
	}
	updated := 0
	for i := range rows {
		row := &rows[i]
		view := ChannelOfficialPricing{Currency: row.Currency, Source: row.PricingSource}
		if strings.TrimSpace(row.NormalizedPricing) != "" {
			if err := common.UnmarshalJsonStr(row.NormalizedPricing, &view); err != nil {
				continue
			}
		}
		if !view.NeedsReview {
			continue
		}
		kept := view.ReviewReasons[:0]
		for _, existing := range view.ReviewReasons {
			if existing != reason {
				kept = append(kept, existing)
			}
		}
		view.ReviewReasons = kept
		view.NeedsReview = len(kept) > 0
		encoded, err := common.Marshal(view)
		if err != nil {
			continue
		}
		row.NormalizedPricing = string(encoded)
		if !view.NeedsReview && row.PricingStatus == ChannelPricingStatusNeedsReview {
			row.PricingStatus = ChannelPricingStatusConfigured
		}
		row.UpdatedAt = time.Now().Unix()
		markUnversionedChannelPricingChange(row)
		if err := DB.Save(row).Error; err != nil {
			return updated, err
		}
		updated++
	}
	if updated > 0 {
		InvalidateChannelPricingCache()
		InvalidateSalePriceCaches()
	}
	return updated, nil
}

// ErrChannelPricingIdentityRequired marks a write whose channel/model has more
// than one region or deployment identity. The caller must state which identity
// it edits instead of letting "configured first" pick one.
var ErrChannelPricingIdentityRequired = errors.New("channel has multiple region or deployment prices; specify the pricing identity")

// SetChannelInternalPricingFor stores an operator price on the exact identity
// row. It never edits another region's or deployment's price.
func SetChannelInternalPricingFor(identity ChannelPricingIdentity, pricing ChannelInternalPricing) error {
	identity = normalizePricingIdentity(identity)
	if identity.ChannelId <= 0 || identity.ModelName == "" {
		return errors.New("channel and model are required")
	}
	// §2.3/H2：厂商官方标价源不得绕过 batch_pricing_config 直接写销售价。
	if err := GuardPriceWriteBySource("internal_pricing", pricing.Source, PricingOwnerForSource(pricing.Source)); err != nil {
		return err
	}
	if _, err := NormalizeChannelInternalPricing(&pricing); err != nil {
		return err
	}
	pricing.UpdatedAt = time.Now().Unix()
	encoded, err := common.Marshal(pricing)
	if err != nil {
		return err
	}
	rows, err := loadChannelPricingRows(identity.ChannelId, identity.ModelName)
	if err != nil {
		return err
	}
	identity = completeUnspecifiedAdminIdentity(identity, rows)
	row, reason := selectChannelPricingRow(rows, identity)
	if row == nil {
		if reason != "" {
			return ErrChannelPricingIdentityRequired
		}
		return fmt.Errorf("channel pricing record not found: %w", gorm.ErrRecordNotFound)
	}
	row.InternalPricing = string(encoded)
	row.PricingOwner = PricingOwnerForSource(pricing.Source)
	row.PricingStatus = ChannelPricingStatusConfigured
	reactivateManualLifecycle(row, pricing)
	row.UpdatedAt = pricing.UpdatedAt
	markUnversionedChannelPricingChange(row)
	if err := DB.Save(row).Error; err != nil {
		return err
	}
	invalidateChannelPricingCache(identity.ChannelId, identity.ModelName)
	InvalidateChannelPricingPresence(identity.ChannelId)
	if strings.TrimSpace(pricing.BillingExpr) != "" {
		InvalidateCacheDimension(CacheDimExpression)
	}
	InvalidateSalePriceCaches()
	return nil
}

// SetChannelInternalPricing is the legacy identity-free variant.
func SetChannelInternalPricing(channelId int, modelName string, pricing ChannelInternalPricing) error {
	return SetChannelInternalPricingFor(ChannelPricingIdentity{ChannelId: channelId, ModelName: modelName}, pricing)
}

// SetChannelInternalPricingWithAudit updates one identity row and appends its
// audit history in one transaction: if the audit write fails, the price change
// is rolled back. expectedVersion "" skips the version check; otherwise a
// changed row returns ErrChannelPricingVersionConflict without a history row.
func SetChannelInternalPricingWithAudit(
	identity ChannelPricingIdentity,
	pricing ChannelInternalPricing,
	expectedVersion string,
	history ChannelPricingHistory,
) error {
	identity = normalizePricingIdentity(identity)
	if identity.ChannelId <= 0 || identity.ModelName == "" {
		return errors.New("channel and model are required")
	}
	// §2.3/H2：与 SetChannelInternalPricingFor 同构的写入主权守卫。
	if err := GuardPriceWriteBySource("internal_pricing", pricing.Source, PricingOwnerForSource(pricing.Source)); err != nil {
		return err
	}
	if _, err := NormalizeChannelInternalPricing(&pricing); err != nil {
		return err
	}
	pricing.UpdatedAt = time.Now().Unix()
	encoded, err := common.Marshal(pricing)
	if err != nil {
		return err
	}
	err = DB.Transaction(func(tx *gorm.DB) error {
		var rows []ChannelModelPricing
		if err := lockForUpdate(tx).
			Where("channel_id = ? AND model_name = ?", identity.ChannelId, identity.ModelName).
			Order("id").Find(&rows).Error; err != nil {
			return err
		}
		identity = completeUnspecifiedAdminIdentity(identity, rows)
		row, reason := selectChannelPricingRow(rows, identity)
		if row == nil {
			if reason != "" {
				return ErrChannelPricingIdentityRequired
			}
			return fmt.Errorf("channel pricing record not found: %w", gorm.ErrRecordNotFound)
		}
		if expectedVersion != "" && row.PricingVersion != expectedVersion {
			return ErrChannelPricingVersionConflict
		}
		row.InternalPricing = string(encoded)
		row.PricingOwner = PricingOwnerForSource(pricing.Source)
		row.PricingStatus = ChannelPricingStatusConfigured
		reactivateManualLifecycle(row, pricing)
		row.UpdatedAt = pricing.UpdatedAt
		markUnversionedChannelPricingChange(row)
		if err := tx.Save(row).Error; err != nil {
			return err
		}
		history.ChannelID = identity.ChannelId
		history.ModelName = identity.ModelName
		history.Provider = row.Provider
		history.Region = row.Region
		history.DeploymentId = row.DeploymentId
		history.ConditionKey = row.ConditionKey
		if history.ChangedAt == 0 {
			history.ChangedAt = pricing.UpdatedAt
		}
		return tx.Create(&history).Error
	})
	if err != nil {
		return err
	}
	invalidateChannelPricingCache(identity.ChannelId, identity.ModelName)
	if strings.TrimSpace(pricing.BillingExpr) != "" {
		// 表达式变更会改变可执行计费口径，必须单独失效 comparison 缓存。
		InvalidateCacheDimension(CacheDimExpression)
	}
	InvalidateSalePriceCaches()
	return nil
}

// ErrChannelPricingVersionConflict marks a batch apply whose price inputs
// changed after the preview that produced them.
var ErrChannelPricingVersionConflict = errors.New("channel pricing changed since preview")

// SetChannelInternalPricingIfVersionFor stores an operator price on the exact
// identity row only while it still carries expectedVersion.
func SetChannelInternalPricingIfVersionFor(
	identity ChannelPricingIdentity,
	pricing ChannelInternalPricing,
	expectedVersion string,
) error {
	if expectedVersion == "" {
		return SetChannelInternalPricingFor(identity, pricing)
	}
	identity = normalizePricingIdentity(identity)
	if identity.ChannelId <= 0 || identity.ModelName == "" {
		return errors.New("channel and model are required")
	}
	// §2.3/H2：与 SetChannelInternalPricingFor 同构的写入主权守卫。
	if err := GuardPriceWriteBySource("internal_pricing", pricing.Source, PricingOwnerForSource(pricing.Source)); err != nil {
		return err
	}
	if _, err := NormalizeChannelInternalPricing(&pricing); err != nil {
		return err
	}
	pricing.UpdatedAt = time.Now().Unix()
	encoded, err := common.Marshal(pricing)
	if err != nil {
		return err
	}
	err = DB.Transaction(func(tx *gorm.DB) error {
		var rows []ChannelModelPricing
		if err := lockForUpdate(tx).
			Where("channel_id = ? AND model_name = ?", identity.ChannelId, identity.ModelName).
			Order("id").Find(&rows).Error; err != nil {
			return err
		}
		identity = completeUnspecifiedAdminIdentity(identity, rows)
		row, reason := selectChannelPricingRow(rows, identity)
		if row == nil {
			if reason != "" {
				return ErrChannelPricingIdentityRequired
			}
			return fmt.Errorf("channel pricing record not found: %w", gorm.ErrRecordNotFound)
		}
		if row.PricingVersion != expectedVersion {
			return ErrChannelPricingVersionConflict
		}
		row.InternalPricing = string(encoded)
		row.PricingOwner = PricingOwnerForSource(pricing.Source)
		row.PricingStatus = ChannelPricingStatusConfigured
		row.UpdatedAt = pricing.UpdatedAt
		markUnversionedChannelPricingChange(row)
		return tx.Save(row).Error
	})
	if err != nil {
		return err
	}
	invalidateChannelPricingCache(identity.ChannelId, identity.ModelName)
	if strings.TrimSpace(pricing.BillingExpr) != "" {
		// 表达式变更会改变可执行计费口径，必须单独失效 comparison 缓存。
		InvalidateCacheDimension(CacheDimExpression)
	}
	InvalidateSalePriceCaches()
	return nil
}

// SetChannelInternalPricingIfVersion is the legacy identity-free variant.
func SetChannelInternalPricingIfVersion(
	channelId int,
	modelName string,
	pricing ChannelInternalPricing,
	expectedVersion string,
) error {
	return SetChannelInternalPricingIfVersionFor(
		ChannelPricingIdentity{ChannelId: channelId, ModelName: modelName}, pricing, expectedVersion,
	)
}

// GetChannelModelPricing returns one channel's price record. Several upstream
// identities may share (channel, model), for example after the channel moved
// to another region; a configured internal price wins, then the most recently
// synced identity.
func GetChannelModelPricing(channelId int, modelName string) (*ChannelModelPricing, error) {
	var row ChannelModelPricing
	err := DB.Where("channel_id = ? AND model_name = ?", channelId, strings.TrimSpace(modelName)).
		Order("CASE WHEN pricing_status = 'configured' THEN 0 ELSE 1 END").
		Order("fetched_at DESC").Order("updated_at DESC").Order("id DESC").
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// GetChannelModelPricingFor returns the row for an exact identity. When several
// identities exist and this one cannot be matched, it returns
// ErrChannelPricingIdentityRequired instead of another region's row.
func GetChannelModelPricingFor(identity ChannelPricingIdentity) (*ChannelModelPricing, error) {
	identity = normalizePricingIdentity(identity)
	rows, err := loadChannelPricingRows(identity.ChannelId, identity.ModelName)
	if err != nil {
		return nil, err
	}
	identity = completeUnspecifiedAdminIdentity(identity, rows)
	row, reason := selectChannelPricingRow(rows, identity)
	if row == nil {
		if reason != "" {
			return nil, ErrChannelPricingIdentityRequired
		}
		return nil, gorm.ErrRecordNotFound
	}
	return row, nil
}

// ListChannelModelPricing returns a channel's records ordered by model name.
func ListChannelModelPricing(channelId int) ([]ChannelModelPricing, error) {
	var rows []ChannelModelPricing
	err := DB.Where("channel_id = ?", channelId).Order("model_name").Find(&rows).Error
	return rows, err
}

// ClearAutoDerivedInternalForModels clears a provider's automatic sale price
// for the named models, leaving operator/batch prices untouched. Used when the
// upstream catalogue no longer publishes a price for a model.
func ClearAutoDerivedInternalForModels(channelId int, provider string, modelNames []string, sourcePrefix string) (int, error) {
	if DB == nil || channelId <= 0 || len(modelNames) == 0 || strings.TrimSpace(sourcePrefix) == "" {
		return 0, nil
	}
	var rows []ChannelModelPricing
	err := DB.Where("channel_id = ? AND provider = ? AND model_name IN ?", channelId, provider, modelNames).
		Find(&rows).Error
	if err != nil {
		return 0, err
	}
	cleared := 0
	for i := range rows {
		row := &rows[i]
		if !pricingReplaceableByOwner(row.PricingOwner, row.InternalPricing) ||
			!strings.HasPrefix(internalPricingSource(row.InternalPricing), sourcePrefix) {
			continue
		}
		row.InternalPricing = ""
		row.PricingOwner = ""
		row.PricingStatus = ChannelPricingStatusOfficialOnly
		row.UpdatedAt = time.Now().Unix()
		markUnversionedChannelPricingChange(row)
		if err := DB.Model(row).Updates(map[string]any{
			"internal_pricing":     "",
			"pricing_owner":        "",
			"pricing_status":       row.PricingStatus,
			"pricing_version":      row.PricingVersion,
			"release_id":           "",
			"source_run_id":        "",
			"fx_version":           "",
			"billing_rule_version": "",
			"updated_at":           row.UpdatedAt,
		}).Error; err != nil {
			return cleared, err
		}
		cleared++
	}
	if cleared > 0 {
		invalidateChannelPricingCache(channelId, "")
		InvalidateSalePriceCaches()
	}
	return cleared, nil
}

// EnforcePricingReviewGate parks automatic sale prices whose official record
// is marked for review: the ⑥ pricing contract is kept, but pricing_status
// becomes needs_review so the shared billing gate refuses the charge. Operator,
// batch and approved prices are explicit decisions and are left billable.
func EnforcePricingReviewGate() (parked int, err error) {
	if DB == nil {
		return 0, nil
	}
	var rows []ChannelModelPricing
	if err := DB.Where("pricing_status = ?", ChannelPricingStatusConfigured).Find(&rows).Error; err != nil {
		return 0, err
	}
	for i := range rows {
		row := &rows[i]
		if !officialPricingNeedsReview(row.NormalizedPricing) {
			continue
		}
		if !pricingReplaceableByOwner(row.PricingOwner, row.InternalPricing) {
			continue
		}
		row.PricingStatus = ChannelPricingStatusNeedsReview
		row.UpdatedAt = time.Now().Unix()
		markUnversionedChannelPricingChange(row)
		if err := DB.Model(row).Updates(map[string]any{
			"pricing_status":       row.PricingStatus,
			"pricing_version":      row.PricingVersion,
			"release_id":           "",
			"source_run_id":        "",
			"fx_version":           "",
			"billing_rule_version": "",
			"updated_at":           row.UpdatedAt,
		}).Error; err != nil {
			return parked, err
		}
		parked++
	}
	if parked > 0 {
		InvalidateChannelPricingCache()
		InvalidateSalePriceCaches()
	}
	return parked, nil
}

// ClearAutoDerivedInternalExcept clears a provider's automatic sale prices for
// channel models that are no longer in the current catalogue, leaving operator
// and batch prices untouched. Historical official rows and prices stay.
func ClearAutoDerivedInternalExcept(channelId int, provider string, keepModels []string, sourcePrefix string) (int, error) {
	if DB == nil || channelId <= 0 || strings.TrimSpace(sourcePrefix) == "" {
		return 0, nil
	}
	keep := make(map[string]bool, len(keepModels))
	for _, name := range keepModels {
		keep[strings.TrimSpace(name)] = true
	}
	var rows []ChannelModelPricing
	if err := DB.Where("channel_id = ? AND provider = ?", channelId, provider).Find(&rows).Error; err != nil {
		return 0, err
	}
	cleared := 0
	for i := range rows {
		row := &rows[i]
		if keep[row.ModelName] || !pricingReplaceableByOwner(row.PricingOwner, row.InternalPricing) ||
			!strings.HasPrefix(internalPricingSource(row.InternalPricing), sourcePrefix) {
			continue
		}
		row.InternalPricing = ""
		row.PricingOwner = ""
		row.PricingStatus = ChannelPricingStatusOfficialOnly
		row.UpdatedAt = time.Now().Unix()
		markUnversionedChannelPricingChange(row)
		if err := DB.Model(row).Updates(map[string]any{
			"internal_pricing":     "",
			"pricing_owner":        "",
			"pricing_status":       row.PricingStatus,
			"pricing_version":      row.PricingVersion,
			"release_id":           "",
			"source_run_id":        "",
			"fx_version":           "",
			"billing_rule_version": "",
			"updated_at":           row.UpdatedAt,
		}).Error; err != nil {
			return cleared, err
		}
		cleared++
	}
	if cleared > 0 {
		invalidateChannelPricingCache(channelId, "")
		InvalidateSalePriceCaches()
	}
	return cleared, nil
}

// DeleteUnpricedChannelModelPricing removes review-only rows for models the
// upstream no longer prices. Rows that carry an operator price or contract cost
// are never touched, so price history survives catalogue churn.
func DeleteUnpricedChannelModelPricing(channelId int, modelNames []string) error {
	if channelId <= 0 || len(modelNames) == 0 {
		return nil
	}
	return DB.Where(
		"channel_id = ? AND model_name IN ? AND (internal_pricing IS NULL OR internal_pricing = '')",
		channelId, modelNames,
	).Delete(&ChannelModelPricing{}).Error
}

// DeleteChannelModelPricingForModels removes pricing rows for models an
// upstream explicitly hides from its own pricing page, so Uter matches that
// visible catalogue instead of keeping orphan rows.
func DeleteChannelModelPricingForModels(channelId int, modelNames []string) error {
	if channelId <= 0 || len(modelNames) == 0 {
		return nil
	}
	return DB.Where("channel_id = ? AND model_name IN ?", channelId, modelNames).
		Delete(&ChannelModelPricing{}).Error
}

// selectChannelPricingRow picks the row for one request identity. Provider,
// Region and Deployment must all match; an incomplete request identity is
// identity_missing and is never repaired by "the only row we have". The sole
// Provider exception is the proven Bailian inference-vendor mapping.
//
// Once a model carries upstream-group price rows, the group is part of the
// identity: the request must declare the exact group, and no ungrouped legacy
// row may act as a fallback. Before the first group-aware sync, all rows are
// ungrouped and the historical resolution stays intact so a deployment is not
// disabled before its backfill runs. Ambiguity is never resolved by
// "configured first" or "newest": the caller must fail the charge instead of
// borrowing another identity's price.
func selectChannelPricingRow(rows []ChannelModelPricing, identity ChannelPricingIdentity) (*ChannelModelPricing, string) {
	if len(rows) == 0 {
		return nil, ""
	}
	identity = normalizePricingIdentity(identity)
	requestedGroup, declaresGroup := UpstreamGroupFromConditionKey(identity.Dimensions.ConditionKey)
	groupAwareRows := false
	for i := range rows {
		if _, ok := UpstreamGroupFromConditionKey(rows[i].ConditionKey); ok {
			groupAwareRows = true
			break
		}
	}
	// The unresolved sentinel is an explicit proof failure, never a wildcard.
	effectiveGroupDeclared := declaresGroup && requestedGroup != "UNRESOLVED"

	var exact []ChannelModelPricing
	for i := range rows {
		row := normalizeChannelPricingRowForMatch(rows[i])
		if !channelPricingProviderCompatible(identity, row) {
			continue
		}
		if row.Region != identity.Region || row.DeploymentId != identity.DeploymentId {
			continue
		}
		if groupAwareRows {
			candidateGroup, ok := UpstreamGroupFromConditionKey(row.ConditionKey)
			if !ok || !effectiveGroupDeclared ||
				!strings.EqualFold(candidateGroup, requestedGroup) {
				continue
			}
		}
		exact = append(exact, rows[i])
	}
	switch len(exact) {
	case 1:
		return &exact[0], ""
	case 0:
		return nil, ChannelPricingReasonIdentityMissing
	default:
		return nil, ChannelPricingReasonIdentityAmbiguous
	}
}

// normalizeChannelPricingRowForMatch trims the identity columns of a stored row
// before comparison. It never fills an empty Region or Deployment with a
// default: empty stays empty and only matches an equally empty request.
func normalizeChannelPricingRowForMatch(row ChannelModelPricing) ChannelModelPricing {
	row.Provider = strings.TrimSpace(row.Provider)
	row.ModelProvider = strings.TrimSpace(row.ModelProvider)
	row.Region = strings.TrimSpace(row.Region)
	row.DeploymentId = strings.TrimSpace(row.DeploymentId)
	row.ModelName = strings.TrimSpace(row.ModelName)
	row.ConditionKey = strings.TrimSpace(row.ConditionKey)
	return row
}

// completeUnspecifiedAdminIdentity serves legacy admin/edit helpers that pass
// only ChannelId and ModelName. It is deliberately NOT used by the billing
// path: it fills the record-level identity from a sole, fully identified row.
// Any declared field, more than one candidate, or a row with an unknown
// Provider leaves the identity incomplete so selectChannelPricingRow fails
// closed. This is not a "single row is always correct" fallback.
func completeUnspecifiedAdminIdentity(
	identity ChannelPricingIdentity, rows []ChannelModelPricing,
) ChannelPricingIdentity {
	if identity.Provider != "" || identity.Region != "" || identity.DeploymentId != "" || len(rows) != 1 {
		return identity
	}
	row := normalizeChannelPricingRowForMatch(rows[0])
	if row.Provider == "" {
		return identity
	}
	identity.Provider = row.Provider
	identity.Region = row.Region
	identity.DeploymentId = row.DeploymentId
	return identity
}

func loadChannelPricingRows(channelId int, modelName string) ([]ChannelModelPricing, error) {
	var rows []ChannelModelPricing
	err := DB.Where("channel_id = ? AND model_name = ?", channelId, strings.TrimSpace(modelName)).
		Order("id").Find(&rows).Error
	return rows, err
}

// loadChannelPricingFor resolves one identity and caches the decision. A
// missing row and an unmatched identity are cached too, so hot billing paths
// do not query the database repeatedly while the configuration stays broken.
func loadChannelPricingFor(identity ChannelPricingIdentity) (*ChannelBillingPricing, string, string, bool, string, string) {
	identity = normalizePricingIdentity(identity)
	if DB == nil || identity.ChannelId <= 0 || identity.ModelName == "" {
		return nil, "", "", false, "", ""
	}
	key := channelPricingCacheKey(identity)
	channelPricingCacheMu.RLock()
	if entry, ok := channelPricingCache[key]; ok && time.Now().Before(entry.expiresAt) {
		channelPricingCacheMu.RUnlock()
		return entry.pricing, entry.status, entry.lifecycle, entry.exists, entry.reason, entry.billableReason
	}
	channelPricingCacheMu.RUnlock()

	rows, err := loadChannelPricingRows(identity.ChannelId, identity.ModelName)
	if err != nil {
		return nil, "", "", false, "", ""
	}
	if len(rows) == 0 {
		channelPricingCacheMu.Lock()
		channelPricingCache[key] = channelPricingCacheEntry{expiresAt: time.Now().Add(channelPricingCacheTTL)}
		channelPricingCacheMu.Unlock()
		return nil, "", "", false, "", ""
	}
	// Identity-free convenience callers (legacy ChannelId+ModelName helpers)
	// get the sole explicitly identified row. Real Relay callers supply the
	// full identity and skip this branch entirely.
	identity = completeUnspecifiedAdminIdentity(identity, rows)
	row, reason := selectChannelPricingRow(rows, identity)
	entry := channelPricingCacheEntry{
		exists:    true,
		reason:    reason,
		expiresAt: time.Now().Add(channelPricingCacheTTL),
	}
	if row == nil {
		channelPricingCacheMu.Lock()
		channelPricingCache[key] = entry
		channelPricingCacheMu.Unlock()
		return nil, "", "", true, reason, ""
	}
	// Compute eligibility through the same shared gate the audit page uses,
	// from the raw row. The channel's explicit pricing mode is enforced at the
	// call boundary (ChannelScopedPricingRequired); here the row-level gate
	// covers status, lifecycle, parseability and freshness.
	entry.billableReason = ChannelPricingBillableReason(*row, "", time.Now())
	entry.status = row.PricingStatus
	entry.lifecycle = row.LifecycleStatus
	if row.PricingStatus == ChannelPricingStatusConfigured && row.InternalPricing != "" {
		var internal ChannelInternalPricing
		if err := common.UnmarshalJsonStr(row.InternalPricing, &internal); err != nil {
			common.SysError("invalid channel internal pricing: " + err.Error())
		} else if pricing, err := NormalizeChannelInternalPricing(&internal); err != nil {
			common.SysError("invalid channel internal pricing: " + err.Error())
		} else {
			pricing.Version = row.PricingVersion
			pricing.Source = row.PricingSource
			pricing.ReleaseID = row.ReleaseID
			pricing.SourceRunID = row.SourceRunID
			pricing.FXVersion = row.FXVersion
			pricing.BillingRuleVersion = row.BillingRuleVersion
			// 价格条件身份必须跟随实际选中的价格行一路冻结。缺字段保持
			// UNKNOWN，禁止从模型名或金额推断；unit/dimension 缺口径由后续
			// 比较器 fail-closed，不能在这里伪装成标准价。
			pricing.Dimensions = channelPricingRowDimensions(*row)
			if strings.TrimSpace(pricing.Dimensions.PriceDimension) == "" {
				pricing.Dimensions.PriceDimension = "MULTI"
			}
			pricing.PurchaseUSD = channelPurchasePrimaryUSD(row.NormalizedPricing)
			if cost := ParseChannelPurchaseCost(row.PurchasePricing); cost != nil {
				if primary := PurchaseCostPrimaryUSD(row.PurchasePricing); primary != nil {
					primaryFloat := primary.Float64()
					pricing.PurchaseUSD = &primaryFloat
				}
				pricing.PurchaseVerified = cost.Verified
				pricing.PurchaseSource = cost.Source
				pricing.PurchaseVersion = fmt.Sprintf("%x", sha256.Sum256([]byte(strings.TrimSpace(row.PurchasePricing))))
				pricing.PurchaseContract = strings.TrimSpace(row.PurchasePricing)
			} else if estimate := channelPurchaseEstimateCost(row.NormalizedPricing); estimate != nil {
				// Without a contract the channel quote is the only cost evidence
				// there is. Freeze it per dimension so settlement prices output and
				// cache usage too; PurchaseVersion and PurchaseVerified stay empty
				// and false, which is what marks this row as an estimate.
				if encoded, err := common.Marshal(estimate); err == nil {
					pricing.PurchaseContract = string(encoded)
				}
			}
			if strings.TrimSpace(row.NormalizedPricing) != "" {
				var view ChannelOfficialPricing
				if err := common.UnmarshalJsonStr(row.NormalizedPricing, &view); err == nil {
					pricing.Currency = view.Currency
					pricing.FXRate = view.FXRateToUSD
					if strings.TrimSpace(pricing.Dimensions.Currency) == "" {
						pricing.Dimensions.Currency = strings.TrimSpace(view.SourceCurrency)
						if pricing.Dimensions.Currency == "" {
							pricing.Dimensions.Currency = strings.TrimSpace(view.Currency)
						}
					}
					if strings.TrimSpace(pricing.Dimensions.NormalizedCurrency) == "" {
						pricing.Dimensions.NormalizedCurrency = strings.TrimSpace(view.NormalizedCurrency)
					}
					if strings.TrimSpace(pricing.Dimensions.Unit) == "" {
						pricing.Dimensions.Unit = strings.TrimSpace(view.Unit)
					}
				}
			}
			if strings.TrimSpace(pricing.Dimensions.Unit) == "" {
				pricing.Dimensions.Unit = pricing.Mode
			}
			entry.pricing = pricing
		}
	}
	channelPricingCacheMu.Lock()
	channelPricingCache[key] = entry
	channelPricingCacheMu.Unlock()
	return entry.pricing, entry.status, entry.lifecycle, entry.exists, entry.reason, entry.billableReason
}

// ApplyChannelLifecycleSnapshot marks the models visible in a complete upstream
// catalog snapshot as ACTIVE and ages the rest toward DISABLED. Missing rows
// keep their prices and history; only billing eligibility changes.
func ApplyChannelLifecycleSnapshot(channelId int, seenModels []string, now int64, threshold int) (active int, missing int, disabled int, err error) {
	if channelId <= 0 || len(seenModels) == 0 {
		return 0, 0, 0, errors.New("complete catalog snapshot is required")
	}
	if threshold <= 0 {
		threshold = ChannelModelMissingDisableThreshold
	}
	seen := make(map[string]bool, len(seenModels))
	for _, name := range seenModels {
		name = strings.TrimSpace(name)
		if name != "" {
			seen[name] = true
		}
	}
	if len(seen) == 0 {
		return 0, 0, 0, errors.New("complete catalog snapshot is empty")
	}
	err = DB.Transaction(func(tx *gorm.DB) error {
		var rows []ChannelModelPricing
		if err := tx.Where("channel_id = ?", channelId).Find(&rows).Error; err != nil {
			return err
		}
		for i := range rows {
			row := &rows[i]
			lifecycle := row.LifecycleStatus
			reason := row.LifecycleReason
			lastSeen := row.LastSeenAt
			if seen[row.ModelName] {
				lifecycle = ChannelModelLifecycleActive
				reason = ""
				lastSeen = now
				row.MissingSyncCount = 0
				active++
			} else if manualPricingRetained(*row) {
				// A private/contract model may legitimately be absent from the
				// public catalog. An operator-entered price must not be disabled
				// by catalog discovery alone.
				lifecycle = ChannelModelLifecycleActive
				reason = "manual or contract price retained; model is absent from the public catalog"
				row.MissingSyncCount = 0
				active++
			} else {
				row.MissingSyncCount++
				missing++
				reason = "not returned by the latest complete upstream catalog snapshot"
				if row.MissingSyncCount >= threshold {
					lifecycle = ChannelModelLifecycleDisabled
					disabled++
				} else {
					lifecycle = ChannelModelLifecycleNotFound
				}
			}
			if lifecycle == row.LifecycleStatus && reason == row.LifecycleReason && lastSeen == row.LastSeenAt {
				continue
			}
			row.LifecycleStatus = lifecycle
			row.LifecycleReason = reason
			row.LastSeenAt = lastSeen
			row.LifecycleUpdatedAt = now
			if err := tx.Model(row).Updates(map[string]any{
				"lifecycle_status":     row.LifecycleStatus,
				"lifecycle_reason":     row.LifecycleReason,
				"last_seen_at":         row.LastSeenAt,
				"missing_sync_count":   row.MissingSyncCount,
				"lifecycle_updated_at": row.LifecycleUpdatedAt,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, 0, 0, err
	}
	InvalidateChannelPricingCache()
	InvalidateSalePriceCaches()
	return active, missing, disabled, nil
}

func reactivateManualLifecycle(row *ChannelModelPricing, pricing ChannelInternalPricing) {
	switch strings.TrimSpace(pricing.Source) {
	case "manual", "import", "review-approved":
		row.LifecycleStatus = ChannelModelLifecycleActive
		row.LifecycleReason = "operator price configured; model reactivated"
		row.MissingSyncCount = 0
		row.LastSeenAt = time.Now().Unix()
		row.LifecycleUpdatedAt = row.LastSeenAt
	}
}

func manualPricingRetained(row ChannelModelPricing) bool {
	if row.PricingStatus != ChannelPricingStatusConfigured || strings.TrimSpace(row.InternalPricing) == "" {
		return false
	}
	owner := strings.TrimSpace(row.PricingOwner)
	if owner == "" {
		source := internalPricingSource(row.InternalPricing)
		switch source {
		case "", "manual", "batch", "review-approved":
			return true
		default:
			return false
		}
	}
	return owner != ChannelPricingOwnerAuto
}

func channelLifecycleBillable(lifecycle string) bool {
	switch strings.ToUpper(strings.TrimSpace(lifecycle)) {
	case "", ChannelModelLifecycleActive, ChannelModelLifecycleUpdated, ChannelModelLifecycleDeprecated:
		return true
	default:
		return false
	}
}

// ChannelPricingBillableReason is the shared, DB-free billing-eligibility gate.
// It mirrors ResolveEffectiveChannelPricingFor's decision for one stored row so
// the admin audit page and the Relay billing path cannot disagree: both call
// this function. It returns "" only when the row would actually be charged.
//
// The reason codes are stable and auditable:
//   - PENDING_MODE / GLOBAL_LEGACY_MODE: explicit channel pricing mode
//   - STATUS_NOT_CONFIGURED: official-only / needs-review rows never bill
//   - LIFECYCLE_NOT_BILLABLE: disabled / not-found / sync-failed models
//   - INTERNAL_PRICING_INVALID: JSON or expression cannot be normalized
//   - PRICE_EXPIRED: an auto-derived price's fetched_at is older than the
//     freshness window. Operator, batch and approved prices are explicit
//     decisions and do not expire when the upstream catalog goes stale.
func ChannelPricingBillableReason(row ChannelModelPricing, pricingMode string, now time.Time) string {
	switch strings.ToUpper(strings.TrimSpace(pricingMode)) {
	case dto.ChannelPricingModeScopedPending:
		return "PENDING_MODE"
	case dto.ChannelPricingModeGlobalLegacy:
		return "GLOBAL_LEGACY_MODE"
	}
	if row.PricingStatus != ChannelPricingStatusConfigured {
		return "STATUS_NOT_CONFIGURED"
	}
	if !channelLifecycleBillable(row.LifecycleStatus) {
		return "LIFECYCLE_NOT_BILLABLE"
	}
	if strings.TrimSpace(row.InternalPricing) == "" {
		return "INTERNAL_PRICING_INVALID"
	}
	var internal ChannelInternalPricing
	if err := common.UnmarshalJsonStr(row.InternalPricing, &internal); err != nil {
		return "INTERNAL_PRICING_INVALID"
	}
	if _, err := NormalizeChannelInternalPricing(&internal); err != nil {
		return "INTERNAL_PRICING_INVALID"
	}
	autoDerived := IsAutoDerivedPricingRowFor(row.PricingOwner, row.PricingSource, row.InternalPricing)
	if autoDerived && row.FetchedAt > 0 && now.Sub(time.Unix(row.FetchedAt, 0)) > upstreamPricingFreshnessWindow {
		return "PRICE_EXPIRED"
	}
	return ""
}

// upstreamPricingFreshnessWindow matches the parity audit's freshness window,
// keeping "stale" semantics identical between the audit page and billing.
const upstreamPricingFreshnessWindow = 48 * time.Hour

// EffectiveChannelPricing is the single authoritative resolution of one
// (channel, model) billing price. It collapses the two lookups that billing
// used to perform separately (ResolveChannelBillingPricing + ChannelPricingState)
// into one cache-consistent decision, so every billing path reads the same
// source with the same semantics.
//
// Billable is true only when a durable row exists, its status is configured,
// and the normalized internal price is present. An official_only or
// needs_review row sets Exists=true but Billable=false; callers must treat that
// as "not configured" and must not fall back to a free price.
type EffectiveChannelPricing struct {
	Pricing  *ChannelBillingPricing
	Status   string
	Exists   bool
	Billable bool
	// Reason is set when rows exist but this request identity cannot select one
	// (identity_missing / identity_ambiguous). Callers must block the charge.
	Reason string
}

// ResolveEffectiveChannelPricing is the one authoritative entry point for
// channel-scoped pricing. All billing paths (token, per-call, task settlement)
// must read through it. requestContext/region/deployment dimensions will be
// threaded in when the multimodal price schema lands (P2); today the durable
// key is exactly (channel_id, model_name).
func ResolveEffectiveChannelPricingFor(identity ChannelPricingIdentity) EffectiveChannelPricing {
	pricing, status, _, exists, reason, billableReason := loadChannelPricingFor(identity)
	// Billing eligibility is decided by the same shared gate the audit page
	// uses (ChannelPricingBillableReason), computed inside loadChannelPricingFor
	// from the raw row. Identity ambiguity (reason) remains an additional
	// runtime-only hard block.
	billable := exists && reason == "" && billableReason == "" && pricing != nil
	return EffectiveChannelPricing{
		Pricing:  pricing,
		Status:   status,
		Exists:   exists,
		Reason:   reason,
		Billable: billable,
	}
}

// ResolveEffectiveChannelPricing is the legacy identity-free entry point. It is
// only safe when the channel has a single identity; multiple identities make it
// return Exists=true, Billable=false with a Reason instead of guessing.
func ResolveEffectiveChannelPricing(channelId int, modelName string) EffectiveChannelPricing {
	return ResolveEffectiveChannelPricingFor(ChannelPricingIdentity{ChannelId: channelId, ModelName: modelName})
}

// ResolveChannelUsageDiscount returns the channel-vs-official ratio for task
// usage billing (per-second, per-image or per-call tasks). Token prices are
// handled by ResolveChannelBillingPricing and always return 1 here so a task
// discount is never applied twice.
func ResolveChannelUsageDiscountFor(identity ChannelPricingIdentity) float64 {
	identity = normalizePricingIdentity(identity)
	if DB == nil || identity.ChannelId <= 0 || identity.ModelName == "" {
		return 1
	}
	rows, err := loadChannelPricingRows(identity.ChannelId, identity.ModelName)
	if err != nil {
		return 1
	}
	identity = completeUnspecifiedAdminIdentity(identity, rows)
	row, reason := selectChannelPricingRow(rows, identity)
	if row == nil || reason != "" {
		return 1
	}
	var view ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(row.NormalizedPricing, &view); err != nil {
		return 1
	}
	if view.ChannelPrice == nil || len(view.Tiers) != 1 {
		return 1
	}
	official := view.Tiers[0]
	channel := *view.ChannelPrice
	if official.Unit != channel.Unit || !moneyPositive(official.PerUnitUSD) ||
		!moneyPositive(channel.PerUnitUSD) {
		return 1
	}
	switch official.Unit {
	case "per_second", "per_image", "per_call", "per_minute":
	default:
		return 1
	}
	ratio := channel.PerUnitUSD.Decimal().Div(official.PerUnitUSD.Decimal()).InexactFloat64()
	if math.IsNaN(ratio) || math.IsInf(ratio, 0) || ratio <= 0 || ratio > 100 {
		common.SysError(fmt.Sprintf(
			"ignored invalid channel usage discount %.4f for channel %d model %s",
			ratio, identity.ChannelId, identity.ModelName,
		))
		return 1
	}
	return ratio
}

// ResolveChannelUsageDiscount is the legacy identity-free variant.
func ResolveChannelUsageDiscount(channelId int, modelName string) float64 {
	return ResolveChannelUsageDiscountFor(ChannelPricingIdentity{ChannelId: channelId, ModelName: modelName})
}

// ResolveChannelBillingPricing returns the configured internal price for the
// actual channel that will serve the request. Official-only rows are not
// billable and return ok=false. It delegates to ResolveEffectiveChannelPricing
// so there is a single decision function.
func ResolveChannelBillingPricing(channelId int, modelName string) (*ChannelBillingPricing, bool) {
	effective := ResolveEffectiveChannelPricing(channelId, modelName)
	if effective.Pricing != nil && effective.Pricing.UsePerSecond {
		// The token/per-call accessor must not expose a per-second price.
		return nil, false
	}
	return effective.Pricing, effective.Billable
}

// ChannelPricingState reports whether a channel has an isolated record and its
// current status. Callers use it to stop an official-only row from silently
// falling back to the global price. It delegates to ResolveEffectiveChannelPricing.
func ChannelPricingState(channelId int, modelName string) (string, bool) {
	effective := ResolveEffectiveChannelPricing(channelId, modelName)
	return effective.Status, effective.Exists
}

type channelPricingPresence struct {
	has       bool
	expiresAt time.Time
}

var channelPricingPresenceCache sync.Map

// ChannelUsesScopedPricing reports whether a channel has any channel-scoped
// pricing rows. Such a channel is managed by ChannelModelPricing, so a missing
// row means "not synced / not priced" and must not fall back to another
// channel's or the global price. Channels with no rows keep the legacy global
// pricing path.
func ChannelUsesScopedPricing(channelId int) bool {
	if DB == nil || channelId <= 0 {
		return false
	}
	if cached, ok := channelPricingPresenceCache.Load(channelId); ok {
		entry := cached.(channelPricingPresence)
		if time.Now().Before(entry.expiresAt) {
			return entry.has
		}
	}
	var count int64
	err := DB.Model(&ChannelModelPricing{}).
		Where("channel_id = ?", channelId).
		Limit(1).
		Count(&count).Error
	has := err == nil && count > 0
	channelPricingPresenceCache.Store(channelId, channelPricingPresence{
		has: has, expiresAt: time.Now().Add(channelPricingCacheTTL),
	})
	return has
}

// ChannelScopedPricingRequired is the authoritative pricing-mode gate. An
// explicit mode on the channel always wins: PENDING blocks every charge while
// prices are being configured, ACTIVE requires a billable row on this channel,
// and GLOBAL_LEGACY deliberately keeps the pre-isolation behaviour. Only an
// untagged legacy channel falls back to the row-presence heuristic.
func ChannelScopedPricingRequired(channelId int, mode string) bool {
	switch strings.ToUpper(strings.TrimSpace(mode)) {
	case dto.ChannelPricingModeScopedPending, dto.ChannelPricingModeScopedActive:
		return true
	case dto.ChannelPricingModeGlobalLegacy:
		return false
	default:
		return ChannelUsesScopedPricing(channelId)
	}
}

// InvalidateChannelPricingPresence clears the scoped-pricing presence cache so
// the first row written by a sync takes effect immediately.
func InvalidateChannelPricingPresence(channelId int) {
	channelPricingPresenceCache.Delete(channelId)
}

// ChannelPricedModelNames returns every model that has a channel-scoped
// official price. Global preset autofill must skip these names so one
// channel's official quote never becomes another channel's price.
func ChannelPricedModelNames() (map[string]bool, error) {
	if DB == nil || !DB.Migrator().HasTable(&ChannelModelPricing{}) {
		return map[string]bool{}, nil
	}
	var names []string
	if err := DB.Model(&ChannelModelPricing{}).Distinct("model_name").Pluck("model_name", &names).Error; err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(names))
	for _, name := range names {
		out[name] = true
	}
	return out, nil
}

// UpdateChannelOfficialPricingView rewrites only the normalized official view
// (including the separate upstream channel-price block). Internal sale price,
// status and official raw payload are preserved.
func UpdateChannelOfficialPricingView(channelId int, modelName string, view ChannelOfficialPricing) error {
	modelName = strings.TrimSpace(modelName)
	if channelId <= 0 || modelName == "" {
		return errors.New("channel id and model name are required")
	}
	// §2.3：官方字段写入必须携带可归类的价格身份，无法归类的金额不得
	// 借这条路径进入官方价视图。
	if err := GuardOfficialFieldWrite(view); err != nil {
		return err
	}
	normalized, err := common.Marshal(view)
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	row, err := GetChannelModelPricing(channelId, modelName)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		legacy := ChannelModelPricing{
			ChannelId: channelId, Provider: "legacy", ModelName: modelName,
			Currency: view.Currency, OfficialPricing: "{}",
			NormalizedPricing: string(normalized),
			PricingSource:     "legacy:ChannelPriceSetting",
			PricingStatus:     ChannelPricingStatusOfficialOnly,
			FetchedAt:         now, UpdatedAt: now,
		}
		legacy.PricingVersion = channelPricingVersion(legacy)
		if err := DB.Create(&legacy).Error; err != nil {
			return err
		}
		invalidateChannelPricingCache(channelId, modelName)
		return nil
	}
	if err != nil {
		return err
	}
	row.NormalizedPricing = string(normalized)
	row.UpdatedAt = now
	markUnversionedChannelPricingChange(row)
	if err := DB.Save(row).Error; err != nil {
		return err
	}
	invalidateChannelPricingCache(channelId, modelName)
	return nil
}

// ChannelPricingOrphan groups pricing rows whose channel no longer exists.
// Orphans are audit-visible but never billable and must not be deleted
// automatically during a production audit.
type ChannelPricingOrphan struct {
	ChannelId int   `json:"channel_id"`
	Count     int64 `json:"count"`
}

// ListOrphanChannelPricing returns pricing rows left behind by deleted
// channels, grouped by channel id.
func ListOrphanChannelPricing() ([]ChannelPricingOrphan, error) {
	if DB == nil || !DB.Migrator().HasTable(&ChannelModelPricing{}) {
		return nil, nil
	}
	var rows []ChannelPricingOrphan
	err := DB.Table("channel_model_pricing AS cmp").
		Joins("LEFT JOIN channels AS c ON c.id = cmp.channel_id").
		Where("c.id IS NULL").
		Select("cmp.channel_id AS channel_id, COUNT(*) AS count").
		Group("cmp.channel_id").
		Order("cmp.channel_id").
		Scan(&rows).Error
	return rows, err
}

// ListOrphanChannelPricingRows returns the full orphan rows for backup and
// migration preview. It is read-only.
func ListOrphanChannelPricingRows() ([]ChannelModelPricing, error) {
	if DB == nil || !DB.Migrator().HasTable(&ChannelModelPricing{}) {
		return nil, nil
	}
	var rows []ChannelModelPricing
	err := DB.Table("channel_model_pricing AS cmp").
		Joins("LEFT JOIN channels AS c ON c.id = cmp.channel_id").
		Where("c.id IS NULL").
		Order("cmp.channel_id, cmp.model_name").
		Select("cmp.*").
		Scan(&rows).Error
	return rows, err
}

// ChannelInternalPricingIsAutoDerived reports whether a stored sale price was
// written by an upstream sync and may therefore be refreshed.
func ChannelInternalPricingIsAutoDerived(raw string) bool {
	return autoDerivedInternalSource(internalPricingSource(raw))
}
