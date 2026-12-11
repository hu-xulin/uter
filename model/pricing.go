package model

import (
	"errors"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/pkg/billingexpr"
	"github.com/uter-ai/uter/pkg/jsplugin"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/setting/billing_setting"
	"github.com/uter-ai/uter/setting/ratio_setting"
	"github.com/uter-ai/uter/types"
)

type PricingPluginVariant struct {
	PluginKey            string                               `json:"plugin_key"`
	PluginName           string                               `json:"plugin_name"`
	Icon                 string                               `json:"icon,omitempty"`
	BillingExpr          string                               `json:"billing_expr"`
	BillingMode          string                               `json:"billing_mode"`
	BillingUsageSchema   map[string]jsplugin.UsageFieldSchema `json:"billing_usage_schema"`
	BillingUsageExamples []jsplugin.UsageExample              `json:"billing_usage_examples,omitempty"`
}

type Pricing struct {
	BillingPluginVariants []PricingPluginVariant `json:"billing_plugin_variants,omitempty"`
	ModelName             string                 `json:"model_name"`
	// ModelProvider is the upstream catalog's supplier identity (for example
	// qwen / wan / deepseek). It is the only trustworthy input to the Bailian
	// official-price identity gate; a model alias such as qwen-plus is not.
	ModelProvider string `json:"model_provider,omitempty"`
	Description   string `json:"description,omitempty"`
	// Descriptions 是该模型描述的全语种副本，供前端在切换语言时本地切换，
	// 无需为每种语言重新请求。Description 始终是按访客语言解析后的结果，
	// 因此只关心单一语言的既有调用方不受影响。
	Descriptions map[string]string `json:"descriptions,omitempty"`
	Icon         string            `json:"icon,omitempty"`
	Tags         string            `json:"tags,omitempty"`
	// Category is the model's capability class shown by the pricing page's
	// "Model Tags" filter. It follows the API reference's ten groups
	// (audio/chat/completions/embeddings/image/model/moderation/realtime/
	// rerank/video) and is kept separate from Tags so capability badges on the
	// cards stay intact.
	Category             string   `json:"category,omitempty"`
	VendorID             int      `json:"vendor_id,omitempty"`
	QuotaType            int      `json:"quota_type"`
	ModelRatio           float64  `json:"model_ratio"`
	ModelPrice           float64  `json:"model_price"`
	OwnerBy              string   `json:"owner_by"`
	CompletionRatio      float64  `json:"completion_ratio"`
	CacheRatio           *float64 `json:"cache_ratio,omitempty"`
	CreateCacheRatio     *float64 `json:"create_cache_ratio,omitempty"`
	ImageRatio           *float64 `json:"image_ratio,omitempty"`
	AudioRatio           *float64 `json:"audio_ratio,omitempty"`
	AudioCompletionRatio *float64 `json:"audio_completion_ratio,omitempty"`
	EnableGroup          []string `json:"enable_groups"`
	// Channels 是承载该模型的启用渠道展示名（管理-渠道的 name），定价页
	// 「渠道」筛选直接消费它；空名渠道不会出现在这里。
	Channels []string `json:"channels,omitempty"`
	// ChannelIDs is the stable counterpart of Channels. A display name is
	// mutable and non-unique, so the plaza's channel filter must bind to IDs.
	ChannelIDs []int `json:"channel_ids,omitempty"`
	// ChannelNamesByID is the internal ID-to-name index used when annotation
	// filtering prunes one channel from a shared model row. Channels and
	// ChannelIDs are independently sorted sets, so their positional order is
	// not a binding; without this index the filter either guesses through
	// price rows (which may not exist) or drops every display name. Never
	// serialize it: the public API keeps Channels as the display contract.
	ChannelNamesByID       map[int]string          `json:"-"`
	SupportedEndpointTypes []constant.EndpointType `json:"supported_endpoint_types"`
	BillingMode            string                  `json:"billing_mode,omitempty"`
	BillingExpr            string                  `json:"billing_expr,omitempty"`
	// CardBillingKind 是该模型的卡片计费种类（计费形态 + 计量单位）。
	// 它让定价页卡片能区分「按 token 计费的图像模型」与「按 token 计费的
	// 文本模型」等形态差异。纯展示元数据，由真实字段与 AST 结构事实判定，
	// 不参与任何金额计算。
	CardBillingKind string `json:"card_billing_kind,omitempty"`
	// ExpressionStatus is the compiled status of BillingExpr. The frontend
	// must not display a dynamic price when this is not EXECUTABLE, even if a
	// stale coefficient would be parseable on the client.
	ExpressionStatus     string                               `json:"expression_status,omitempty"`
	ExpressionSummary    *PricingExpressionSummary            `json:"expression_summary,omitempty"`
	BillingUsageSchema   map[string]jsplugin.UsageFieldSchema `json:"billing_usage_schema,omitempty"`
	BillingUsageExamples []jsplugin.UsageExample              `json:"billing_usage_examples,omitempty"`
	PricingVersion       string                               `json:"pricing_version,omitempty"`
	// ChannelPriceName is the enabled channel whose configured sale price is
	// shown on the plaza. Empty means the global price is displayed.
	ChannelPriceName string `json:"channel_price_name,omitempty"`
	// ChannelPriceProvider is that channel's provider identity (uterroute /
	// uterapi / ...). The plaza uses it only to pick a display rule, never to
	// compute a price.
	ChannelPriceProvider string `json:"channel_price_provider,omitempty"`
	// ChannelOfficial* describes the same channel's official list price. The
	// plaza compares Uter's channel-derived price against this basis, not
	// against an unrelated catalogue price.
	ChannelOfficialModelRatio       float64 `json:"channel_official_model_ratio,omitempty"`
	ChannelOfficialCompletionRatio  float64 `json:"channel_official_completion_ratio,omitempty"`
	ChannelOfficialCacheRatio       float64 `json:"channel_official_cache_ratio,omitempty"`
	ChannelOfficialCreateCacheRatio float64 `json:"channel_official_create_cache_ratio,omitempty"`
	ChannelOfficialModelPrice       float64 `json:"channel_official_model_price,omitempty"`
	ChannelOfficialPerSecondUSD     float64 `json:"channel_official_per_second_usd,omitempty"`
	ChannelOfficialUnit             string  `json:"channel_official_unit,omitempty"`
	ChannelOfficialVerified         bool    `json:"channel_official_verified,omitempty"`
	ChannelOfficialSource           string  `json:"channel_official_source,omitempty"`
	// 定价卡片 §13.3：官方价来源状态与生效时间，与 per-channel 契约同源。
	ChannelOfficialVerificationStatus string `json:"channel_official_verification_status,omitempty"`
	ChannelOfficialFreshnessState     string `json:"channel_official_freshness_state,omitempty"`
	ChannelOfficialEffectiveFrom      int64  `json:"channel_official_effective_from,omitempty"`
	ChannelOfficialSourceURL          string `json:"channel_official_source_url,omitempty"`
	// ChannelOfficial visual dimensions mirror PricingChannelPrice. They feed
	// the top-level "all channels" card and overlayChannelOfficialPrices so the
	// image-output/long-cache official price is never dropped at either scope.
	ChannelOfficialImageRatio           *float64 `json:"channel_official_image_ratio,omitempty"`
	ChannelOfficialImageOutputRatio     *float64 `json:"channel_official_image_output_ratio,omitempty"`
	ChannelOfficialImageCacheRatio      *float64 `json:"channel_official_image_cache_ratio,omitempty"`
	ChannelOfficialCreateCache1hRatio   *float64 `json:"channel_official_create_cache_1h_ratio,omitempty"`
	ChannelOfficialCreateCache12hRatio  *float64 `json:"channel_official_create_cache_12h_ratio,omitempty"`
	ChannelOfficialAudioRatio           *float64 `json:"channel_official_audio_ratio,omitempty"`
	ChannelOfficialAudioCompletionRatio *float64 `json:"channel_official_audio_completion_ratio,omitempty"`
	// ChannelOfficialTiers carries every official price tier of the selected
	// channel (e.g. 720P/1080P). The plaza card renders each tier with its own
	// amount and computes the markup against the matching tier, instead of
	// comparing a single sale tier against an unrelated single official value.
	ChannelOfficialTiers []PricingOfficialTier `json:"channel_official_tiers,omitempty"`
	// Uter-Claude / Uter-GPT / Uter-Router 六价字段：②渠道原价是 billing_expr
	// 首档系数原值，③优特原价恒等于②，不计算充值成本率与汇率。只由这三个
	// 品牌渠道写入，存量渠道保持空值，比较 API 与收费广场必须经同一显示契约读取。
	CardOriginalPrice    *ChannelPricingTier   `json:"card_original_price,omitempty"`
	ChannelOriginalPrice *ChannelPricingTier   `json:"channel_original_price,omitempty"`
	CardOriginalTiers    []PricingOfficialTier `json:"card_original_tiers,omitempty"`
	// ChannelInternalPerSecondUSD is the channel's configured sale price for a
	// per-second media model. The card shows it as the Uter price instead of
	// the global usage expression.
	ChannelInternalPerSecondUSD float64 `json:"channel_internal_per_second_usd,omitempty"`
	// ChannelPrices keeps every enabled channel's configured sale price, keyed
	// by channel display name. Retained for backward compatibility with older
	// clients; new clients must prefer ChannelPricesByID.
	ChannelPrices map[string]PricingChannelPrice `json:"channel_prices,omitempty"`
	// ChannelPricesByID keys the same rows by the stable channel ID. Display
	// names are mutable and non-unique (rename, delete-and-recreate), so the
	// name-keyed map can bind one channel's price to a different channel.
	ChannelPricesByID map[string]PricingChannelPrice `json:"channel_prices_by_id,omitempty"`
	// ChannelPricesByIdentity keys prices by the full upstream identity
	// (channel ID, provider, region, deployment). Two rows of one channel ID
	// that serve different regions/deployments must not be folded into one
	// display entry; the stable channel-ID map alone cannot express that.
	ChannelPricesByIdentity     map[string]PricingChannelPrice `json:"channel_prices_by_identity,omitempty"`
	ChannelInternalPerMinuteUSD float64                        `json:"channel_internal_per_minute_usd,omitempty"`
	ChannelPricingTiered        bool                           `json:"channel_pricing_tiered,omitempty"`
	ChannelPricingStatus        string                         `json:"channel_pricing_status,omitempty"`
	// PriceComparisonScope names the currency/unit/dimension/tier/region/
	// deployment of the displayed lowest comparable price.
	PriceComparisonScope string `json:"price_comparison_scope,omitempty"`
	// HiddenByRedirect marks an upstream name replaced by a channel's batch
	// redirect alias. The row stays in the pricing payload so billing and
	// schema consumers keep their original view; the plaza filters on this flag.
	HiddenByRedirect bool `json:"hidden_by_redirect,omitempty"`

	// 目录规格：定价页模型详情的「上下文 / 最大输出 / 知识截止 / 发布于 / 模态」
	// 五格直接消费这五个字段。
	//
	// 全部 omitempty：0 与空串代表「上游没有这条事实」，前端按存在性判断是否
	// 渲染该格。若不加 omitempty，未同步的模型会下发一堆 0，前端不得不为
	// 「0 是真值还是缺省」写额外判断。
	ContextLength    int      `json:"context_length,omitempty"`
	MaxOutputTokens  int      `json:"max_output_tokens,omitempty"`
	KnowledgeCutoff  string   `json:"knowledge_cutoff,omitempty"`
	ReleaseDate      string   `json:"release_date,omitempty"`
	InputModalities  []string `json:"input_modalities,omitempty"`
	OutputModalities []string `json:"output_modalities,omitempty"`
}

// PricingOfficialTier is one official price tier of a channel model, used by
// the plaza card to render every resolution/duration tier separately instead
// of a misleading single range or an unrelated preset.
type PricingOfficialTier struct {
	Label string  `json:"label"`
	USD   float64 `json:"usd"`
	// Dimension/Source carry the pricing semantics of this tier so the plaza
	// can distinguish a per-input-image charge from a generated-image price,
	// and a vendor-published USD amount from a CNY amount converted with the
	// system FX rate. They are optional: older per-second/resolution tiers
	// leave them empty and keep the existing contract unchanged.
	Dimension string `json:"dimension,omitempty"`
	Currency  string `json:"currency,omitempty"`
	Source    string `json:"source,omitempty"`
	Region    string `json:"region,omitempty"`
	// §10.7：逐条证据的身份与来源。字段只在能从证据按档位匹配到时填写，
	// 匹配不上保持空，禁止把别的档位的条件贴到当前档位上。
	EvidenceKey        string `json:"evidence_key,omitempty"`
	TierKey            string `json:"tier_key,omitempty"`
	Deployment         string `json:"deployment,omitempty"`
	ServiceTier        string `json:"service_tier,omitempty"`
	BillingUnit        string `json:"billing_unit,omitempty"`
	ConditionKey       string `json:"condition_key,omitempty"`
	SourceURL          string `json:"source_url,omitempty"`
	SourceType         string `json:"source_type,omitempty"`
	VerificationStatus string `json:"verification_status,omitempty"`
}

// PricingExpressionSummary is the complete, AST-derived description of a
// tiered billing expression. It replaces the old practice of showing the first
// `p * number` coefficient as if it were the whole price.
type PricingExpressionSummary struct {
	Status           string   `json:"status"`
	ExpressionHash   string   `json:"expression_hash,omitempty"`
	BillingUnit      string   `json:"billing_unit,omitempty"`
	TierLabels       []string `json:"tier_labels,omitempty"`
	Variables        []string `json:"variables,omitempty"`
	UsageKeys        []string `json:"usage_keys,omitempty"`
	HasRequestRules  bool     `json:"has_request_rules"`
	HasFixedPrice    bool     `json:"has_fixed_price"`
	HasTaskUsage     bool     `json:"has_task_usage"`
	Comparable       bool     `json:"comparable"`
	ComparisonReason string   `json:"comparison_reason,omitempty"`
}

// PricingChannelPrice is one channel's configured sale price for a model. The
// plaza uses the selected channel's entry when a channel filter is active, so
// the same model can show a different price per channel.
type PricingChannelPrice struct {
	ChannelID int    `json:"channel_id,omitempty"`
	Name      string `json:"name"`
	// ModelProvider travels with the single canonical display contract so the
	// plaza and the comparison API can apply the same Bailian identity gate.
	ModelProvider string `json:"model_provider,omitempty"`
	// ChannelProvider 是承载该价格的渠道类型身份（如 uterroute）。定价卡片
	// 用它决定维度可见性规则：优特-Router 只看 Router销售价是否有值，
	// 其他渠道沿用「平台价或官方价」双侧判定。它只用于展示分支，不参与计价。
	ChannelProvider          string  `json:"channel_provider,omitempty"`
	ModelRatio               float64 `json:"model_ratio,omitempty"`
	CompletionRatio          float64 `json:"completion_ratio,omitempty"`
	ModelPrice               float64 `json:"model_price,omitempty"`
	PerSecondUSD             float64 `json:"per_second_usd,omitempty"`
	PerMinuteUSD             float64 `json:"per_minute_usd,omitempty"`
	OfficialModelRatio       float64 `json:"official_model_ratio,omitempty"`
	OfficialCompletionRatio  float64 `json:"official_completion_ratio,omitempty"`
	OfficialCacheRatio       float64 `json:"official_cache_ratio,omitempty"`
	OfficialCreateCacheRatio float64 `json:"official_create_cache_ratio,omitempty"`
	OfficialModelPrice       float64 `json:"official_model_price,omitempty"`
	OfficialPerSecondUSD     float64 `json:"official_per_second_usd,omitempty"`
	// OfficialUnit and OfficialVerified let the plaza distinguish a first-hand
	// vendor snapshot from an ordinary channel quote. Only a verified row may
	// seed a missing global official entry; both top-level and per-channel
	// views are written by channelPriceDisplayView so they cannot diverge.
	OfficialUnit     string `json:"official_unit,omitempty"`
	OfficialVerified bool   `json:"official_verified,omitempty"`
	// OfficialSource 保留第一手官方价证据来源，供 §5.3 区分百炼帮助中心对
	// 阿里自有模型与第三方模型的不同身份。
	OfficialSource string `json:"official_source,omitempty"`
	// 方案 §13.3：定价卡片展示的官方价来源状态与生效时间。
	OfficialVerificationStatus string `json:"official_verification_status,omitempty"`
	OfficialFreshnessState     string `json:"official_freshness_state,omitempty"`
	OfficialEffectiveFrom      int64  `json:"official_effective_from,omitempty"`
	OfficialSourceURL          string `json:"official_source_url,omitempty"`
	// Official*Ratio for the visual/long-cache dimensions priced by tiered
	// expressions (img / img_o / img_cr, cc1h / cc12h, ai / ao). They are the
	// per-1M-token amount divided by the tier's input amount, matching the
	// preset ratio vocabulary consumed by officialTierVariablePriceUSD. A
	// channel row only carries the dimensions its upstream actually prices.
	OfficialImageRatio           *float64 `json:"official_image_ratio,omitempty"`
	OfficialImageOutputRatio     *float64 `json:"official_image_output_ratio,omitempty"`
	OfficialImageCacheRatio      *float64 `json:"official_image_cache_ratio,omitempty"`
	OfficialCreateCache1hRatio   *float64 `json:"official_create_cache_1h_ratio,omitempty"`
	OfficialCreateCache12hRatio  *float64 `json:"official_create_cache_12h_ratio,omitempty"`
	OfficialAudioRatio           *float64 `json:"official_audio_ratio,omitempty"`
	OfficialAudioCompletionRatio *float64 `json:"official_audio_completion_ratio,omitempty"`
	// OfficialTiers carries every official price tier (e.g. 720P/1080P) so the
	// plaza card can show each tier with its own amount and markup.
	OfficialTiers []PricingOfficialTier `json:"official_tiers,omitempty"`
	// CardOriginalPrice / ChannelOriginalPrice are the new-brand six-price
	// fields: ② is the raw first-tier coefficient from billing_expr, and ③ is
	// ② converted by the recharge cost rate and USD exchange rate. They stay
	// separate from ChannelPrice (④) and InternalPricing (⑥) so the plaza can
	// show the correct original-price row and the batch engine can use ③ as a
	// declared base without changing existing channels.
	CardOriginalPrice    *ChannelPricingTier   `json:"card_original_price,omitempty"`
	ChannelOriginalPrice *ChannelPricingTier   `json:"channel_original_price,omitempty"`
	CardOriginalTiers    []PricingOfficialTier `json:"card_original_tiers,omitempty"`
	BillingMode          string                `json:"billing_mode,omitempty"`
	BillingExpr          string                `json:"billing_expr,omitempty"`
	// ExpressionSummary is the AST-derived description of a tiered expression.
	// The plaza must render an expression from this complete summary instead of
	// treating the first `p * number` coefficient as the whole price.
	ExpressionSummary    *PricingExpressionSummary `json:"expression_summary,omitempty"`
	CacheRatio           float64                   `json:"cache_ratio,omitempty"`
	CreateCacheRatio     float64                   `json:"create_cache_ratio,omitempty"`
	AudioRatio           float64                   `json:"audio_ratio,omitempty"`
	AudioCompletionRatio float64                   `json:"audio_completion_ratio,omitempty"`
	Status               string                    `json:"status,omitempty"`
	// Region / DeploymentID keep the full upstream identity on the wire so a
	// channel serving several regions cannot be mislabelled as one price.
	Region       string `json:"region,omitempty"`
	DeploymentID string `json:"deployment_id,omitempty"`
	// ComparisonScope names the currency/unit/dimension/tier/region/deployment
	// that the amount belongs to. "NOT_COMPARABLE" means the row must not take
	// part in a lowest-price competition.
	ComparisonScope string `json:"comparison_scope,omitempty"`
	QuotaType       int    `json:"quota_type"`
}

type PricingVendor struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Icon        string `json:"icon,omitempty"`
}

// PricingChannel is the pricing page's channel filter metadata. Type is the
// channel type number, so the console renders the same ChannelTypeLogo used by
// channel creation instead of guessing from the models that channel serves.
// The branding fields are a strict whitelist copied from channels.settings —
// never expose the raw settings (they carry upstream console credentials).
type PricingChannel struct {
	ID          int    `json:"id,omitempty"`
	Name        string `json:"name"`
	Type        int    `json:"type"`
	DisplayName string `json:"display_name,omitempty"`
	Logo        string `json:"logo,omitempty"`
	LogoDark    string `json:"logo_dark,omitempty"`
}

var (
	pricingMap           []Pricing
	pricingChannelsList  []PricingChannel
	vendorsList          []PricingVendor
	supportedEndpointMap map[string]common.EndpointInfo
	lastGetPricingTime   time.Time
	updatePricingLock    sync.Mutex

	// pricingCacheEpoch 在每次定价缓存失效时递增。跨包（controller）的派生
	// 缓存（例如定价广场的官方参考价）用它判断底层定价是否已变化，从而在
	// 自动更新写入新价格后立即刷新，而不是等到自己的短 TTL 过期。这样销售价
	// 与官方参考价不会在 TTL 窗口内错配，折扣角标也不会算出错误值。
	pricingCacheEpoch atomic.Uint64

	// 缓存映射：模型名 -> 启用分组 / 计费类型
	modelEnableGroups     = make(map[string][]string)
	modelQuotaTypeMap     = make(map[string]int)
	modelEnableGroupsLock = sync.RWMutex{}
)

// PricingCacheEpoch 返回当前定价缓存版本号。派生缓存应在读取时记录该值，
// 并在版本变化时重建，保证与官方价/销售价的写入保持同步。
func PricingCacheEpoch() uint64 {
	// 本进程刚刚失效时本地值更大，优先返回它，避免 DB 写入/读取竞态
	// 让本实例短暂回退到旧版本。否则用共享版本兜底多实例场景。
	SyncSharedPricingCacheEpoch()
	local := pricingCacheEpoch.Load()
	shared := sharedEpochValue.Load()
	if shared > local {
		return shared
	}
	return local
}

var (
	modelSupportEndpointTypes = make(map[string][]constant.EndpointType)
	modelSupportEndpointsLock = sync.RWMutex{}
)

func GetPricing() []Pricing {
	if time.Since(lastGetPricingTime) > time.Minute*1 || len(pricingMap) == 0 {
		updatePricingLock.Lock()
		defer updatePricingLock.Unlock()
		// Double check after acquiring the lock
		if time.Since(lastGetPricingTime) > time.Minute*1 || len(pricingMap) == 0 {
			modelSupportEndpointsLock.Lock()
			defer modelSupportEndpointsLock.Unlock()
			updatePricing()
		}
	}
	return pricingMap
}

// dropPricingSnapshot 清掉 /api/pricing 的整表快照，不做任何跨实例通知。
//
// GetPricing 的快照是独立的 60 秒 TTL 缓存，与 channelPricingCache、
// 八维失效版本号都不是同一份数据。channel_model_pricing 的任何写入如果只
// 清 channelPricingCache 而不清这里，就会出现一个长达一分钟的错误窗口：
// 数据库已经是新价，定价页与折扣角标却仍按旧表达式渲染（实测：批量定价
// 从 0.3 改到 0.7 再改回 0.3，数据库两次都对，comparison 接口却持续返回
// 上一轮的倍率，直到 TTL 到期）。
//
// 这里只清内存、零 I/O，因此可以挂在每次落库之后；跨实例通知由调用方已有的
// InvalidateSalePriceCaches / BumpAllCacheInvalidationDimensions 负责，
// 不在批量写入的循环里重复做数据库 epoch 写。
func dropPricingSnapshot() {
	// 只在锁内清内存缓存，不在持有 updatePricingLock 时访问数据库：
	// GetPricing 持同一把锁查询 DB，锁内做 DB 写入会与其形成互等环路。
	updatePricingLock.Lock()
	pricingMap = nil
	pricingChannelsList = nil
	vendorsList = nil
	lastGetPricingTime = time.Time{}
	updatePricingLock.Unlock()
}

// InvalidatePricingCacheWithError 全量清理定价缓存，并把跨实例通知失败
// 如实返回给发布方。生产发布路径必须用它，禁止把通知失败当成完整成功。
func InvalidatePricingCacheWithError() error {
	dropPricingSnapshot()

	// 通知跨包派生缓存（如定价广场官方参考价）底层定价已变化，必须重建。
	pricingCacheEpoch.Add(1)
	pricingCacheEpochBumpCounter.Add(1)
	// D5：全量失效时 8 个维度一次性递增；持久化 epoch 只发一次通知。
	return BumpAllCacheInvalidationDimensionsWithError()
}

// InvalidatePricingCache 是兼容包装：旧调用方保持无返回值签名，
// 但持久化失败会记录可观测日志。
func InvalidatePricingCache() {
	if err := InvalidatePricingCacheWithError(); err != nil {
		common.SysError(common.LogText("failed to invalidate pricing cache: %s", err.Error()))
	}
}

// GetVendors 返回当前定价接口使用到的供应商信息
func GetVendors() []PricingVendor {
	if time.Since(lastGetPricingTime) > time.Minute*1 || len(pricingMap) == 0 {
		// 保证先刷新一次
		GetPricing()
	}
	return vendorsList
}

// GetPricingChannels returns the channel filter metadata for the same cache
// generation as GetPricing.
func GetPricingChannels() []PricingChannel {
	if time.Since(lastGetPricingTime) > time.Minute*1 || len(pricingMap) == 0 {
		GetPricing()
	}
	return append([]PricingChannel(nil), pricingChannelsList...)
}

func GetModelSupportEndpointTypes(model string) []constant.EndpointType {
	if model == "" {
		return make([]constant.EndpointType, 0)
	}
	modelSupportEndpointsLock.RLock()
	defer modelSupportEndpointsLock.RUnlock()
	if endpoints, ok := modelSupportEndpointTypes[model]; ok {
		return endpoints
	}
	return make([]constant.EndpointType, 0)
}

func getPricingEndpointTypesForAbility(ability AbilityWithChannel, advancedCustomConfigs map[int]*dto.AdvancedCustomConfig) []constant.EndpointType {
	if ability.ChannelType != constant.ChannelTypeAdvancedCustom {
		return common.GetEndpointTypesByChannelType(ability.ChannelType, ability.Model)
	}
	if config := advancedCustomConfigs[ability.ChannelId]; config != nil {
		return config.SupportedEndpointTypesForModel(ability.Model)
	}
	return common.GetEndpointTypesByChannelType(ability.ChannelType, ability.Model)
}

// loadPricingAdvancedCustomConfigs runs inside updatePricing while
// updatePricingLock is held, and nests channelSyncLock.RLock. This defines the
// global lock order updatePricingLock -> channelSyncLock: any code path holding
// channelSyncLock must release it before touching the pricing cache (see
// InitChannelCache / CacheUpdateChannel), otherwise it deadlocks.
// The returned configs are pointers shared with the channel cache; they are
// replaced wholesale on update and never mutated in place, so reading them after
// RUnlock is safe.
func loadPricingAdvancedCustomConfigs(enableAbilities []AbilityWithChannel) map[int]*dto.AdvancedCustomConfig {
	channelIDs := make([]int, 0)
	seen := make(map[int]struct{})
	for _, ability := range enableAbilities {
		if ability.ChannelType != constant.ChannelTypeAdvancedCustom {
			continue
		}
		if _, exists := seen[ability.ChannelId]; exists {
			continue
		}
		seen[ability.ChannelId] = struct{}{}
		channelIDs = append(channelIDs, ability.ChannelId)
	}
	if len(channelIDs) == 0 {
		return nil
	}

	configs := make(map[int]*dto.AdvancedCustomConfig, len(channelIDs))
	if common.MemoryCacheEnabled {
		channelSyncLock.RLock()
		defer channelSyncLock.RUnlock()
		for _, channelID := range channelIDs {
			if config := channel2advancedCustomConfig[channelID]; config != nil {
				configs[channelID] = config
			}
		}
		return configs
	}

	for _, channelID := range channelIDs {
		channel, err := CacheGetChannel(channelID)
		if err != nil {
			common.SysLog(common.LogText("load advanced custom channel settings error: channel_id=%d, error=%v", channelID, err))
			continue
		}
		if channel.Type != constant.ChannelTypeAdvancedCustom {
			continue
		}
		if config := channel.GetOtherSettings().AdvancedCustom; config != nil {
			configs[channelID] = config
		}
	}
	return configs
}

// loadPricingChannelBrandings reads the branding whitelist for the channel IDs
// that back the pricing catalogue. Like loadPricingAdvancedCustomConfigs it
// runs inside updatePricing while updatePricingLock is held, and nests
// channelSyncLock.RLock (global lock order updatePricingLock -> channelSyncLock).
//
// It deliberately parses only the "branding" key via a dedicated struct and
// never calls Channel.GetOtherSettings(): that method mutates + saves the
// channel when JSON is malformed, which a read-only pricing build must not do.
// Only display_name / logo / logo_dark leave this function; the full settings
// blob (upstream console credentials, plugin config, etc.) never does.
func loadPricingChannelBrandings(needed map[int]struct{}) map[int]*dto.ChannelBranding {
	if len(needed) == 0 {
		return nil
	}

	parse := func(channel *Channel) *dto.ChannelBranding {
		if channel == nil || strings.TrimSpace(channel.OtherSettings) == "" {
			return nil
		}
		// Decode only the branding key; other settings keys are ignored.
		var wrapper struct {
			Branding *dto.ChannelBranding `json:"branding"`
		}
		if err := common.UnmarshalJsonStr(channel.OtherSettings, &wrapper); err != nil || wrapper.Branding == nil {
			return nil
		}
		branding := wrapper.Branding
		branding.DisplayName = strings.TrimSpace(branding.DisplayName)
		branding.Logo = strings.TrimSpace(branding.Logo)
		branding.LogoDark = strings.TrimSpace(branding.LogoDark)
		if branding.DisplayName == "" && branding.Logo == "" && branding.LogoDark == "" {
			return nil
		}
		return branding
	}

	brandings := make(map[int]*dto.ChannelBranding, len(needed))
	if common.MemoryCacheEnabled {
		channelSyncLock.RLock()
		defer channelSyncLock.RUnlock()
		for channelID := range needed {
			if branding := parse(channelsIDM[channelID]); branding != nil {
				brandings[channelID] = branding
			}
		}
		return brandings
	}

	// Cache disabled: fall back to a single batched query instead of N lookups.
	var channels []Channel
	if err := DB.Select("id", "settings").Where("id IN ?", func() []int {
		ids := make([]int, 0, len(needed))
		for channelID := range needed {
			ids = append(ids, channelID)
		}
		return ids
	}()).Find(&channels).Error; err != nil {
		common.SysLog(common.LogText("load pricing channel branding error: %v", err))
		return brandings
	}
	for i := range channels {
		if branding := parse(&channels[i]); branding != nil {
			brandings[channels[i].Id] = branding
		}
	}
	return brandings
}

func appendPricingEndpoint(endpoints []string, endpoint string) []string {
	if endpoint == "" || common.StringsContains(endpoints, endpoint) {
		return endpoints
	}
	return append(endpoints, endpoint)
}

// channelInternalPrice is one enabled channel's configured sale price, used
// only to display the model square's price and discount. Billing resolves the
// same row per request, so the plaza and the invoice agree.
type channelInternalPrice struct {
	channelID            int
	channelName          string
	provider             string
	modelProvider        string
	currency             string
	tier                 string
	region               string
	deploymentID         string
	pricing              ChannelInternalPricing
	quotaType            int
	modelRatio           float64
	completionRatio      float64
	modelPrice           float64
	inputUSD             float64
	officialTier         *ChannelPricingTier
	officialUnit         string
	officialTiers        []PricingOfficialTier
	cardOriginalPrice    *ChannelPricingTier
	cardOriginalTiers    []PricingOfficialTier
	channelOriginalPrice *ChannelPricingTier
	officialVerified     bool
	officialSource       string
	officialFreshness    string
	officialStatus       string
	officialEffective    int64
	officialSourceURL    string
	perSecondUSD         float64
	perMinuteUSD         float64
	billingExpr          string
	// exprComparable marks that inputUSD holds a real first-tier token price
	// (not the inputUSD=1 placeholder) and can take part in a price comparison.
	exprComparable   bool
	audioRatio       float64
	audioCompletion  float64
	cacheRatio       float64
	createCacheRatio float64
	status           string
}

// officialTierLabel extracts the human-facing tier name from a range name
// such as "Default|720P" or "Default|1080P". Returns the whole name when no
// '|' separator is present.
func officialTierLabel(rangeName string) string {
	if i := strings.LastIndex(rangeName, "|"); i >= 0 && i+1 < len(rangeName) {
		return strings.TrimSpace(rangeName[i+1:])
	}
	return strings.TrimSpace(rangeName)
}

// officialExprTier matches one per-second `tier("label", <duration> * <usd>)`
// branch of an upstream tiered_expr. Uter Route and Bailian video models carry
// only a single `base` row in tiers[] while the real per-resolution official
// prices live in billing_expr; lifting every branch keeps each video tier's
// own official price instead of collapsing to one.
//
// Two upstream duration spellings are accepted because both occur in the
// live channel_model_pricing table:
//   - MiniMax-H3-Max: `duration * 0.0492537313`
//   - wan3.0-video:   `(duration > 0 ? duration : 5) * 0.1791045`
//
// The duration side must be either a bare identifier or one parenthesised
// expression containing it; the coefficient must be the last token before the
// closing paren. That keeps token/request tiers and arithmetic such as
// `duration * 0.1 + tip` out of the official-price list (fail-closed).
var officialExprTier = regexp.MustCompile(
	`tier\s*\(\s*"([^"]+)"\s*,\s*(?:\([^()]*\bduration\b[^()]*\)|\bduration\b)\s*\*\s*([0-9]+(?:\.[0-9]+)?)\s*\)`,
)

// officialTiersFromExpr extracts every labelled per-second price from an
// upstream official billing_expr. Only positive finite literals are accepted
// and duplicate labels keep the first occurrence, so a malformed or repeated
// branch can never advertise a wrong official price (fail-closed).
func officialTiersFromExpr(expr string) []PricingOfficialTier {
	matches := officialExprTier.FindAllStringSubmatch(expr, -1)
	if len(matches) == 0 {
		return nil
	}
	tiers := make([]PricingOfficialTier, 0, len(matches))
	seen := make(map[string]bool, len(matches))
	for _, match := range matches {
		label := strings.TrimSpace(match[1])
		if label == "" || seen[label] {
			continue
		}
		usd, err := strconv.ParseFloat(match[2], 64)
		if err != nil || math.IsInf(usd, 0) || math.IsNaN(usd) || usd <= 0 {
			continue
		}
		seen[label] = true
		tiers = append(tiers, PricingOfficialTier{Label: label, USD: usd})
	}
	return tiers
}

type channelOfficialView struct {
	tier            *ChannelPricingTier
	unit            string
	official        []PricingOfficialTier
	authoritative   bool
	bailianEvidence bool
	source          string
	// 方案 §13.3：定价卡片必须展示官方价来源状态与生效时间。这些事实来自
	// 同一条官方价记录的证据链，不允许前端按展示需要自行推导。
	verificationStatus string
	freshnessState     string
	effectiveFrom      int64
	sourceURL          string
}

// officialPriceEvidenceCurrent 判断官方价证据是否具备当前展示和比较资格。
// 来源身份由 channelOfficialReferenceAvailable 独立判定。
func officialPriceEvidenceCurrent(
	view ChannelOfficialPricing,
) bool {
	now := time.Now().Unix()
	if view.EffectiveFrom < 0 || view.EffectiveUntil < 0 ||
		(view.EffectiveFrom > 0 && view.EffectiveUntil > 0 && view.EffectiveFrom >= view.EffectiveUntil) ||
		(view.EffectiveFrom > 0 && now < view.EffectiveFrom) ||
		(view.EffectiveUntil > 0 && now >= view.EffectiveUntil) {
		return false
	}
	return OfficialPriceCurrentVerified(
		channelOfficialReferenceAvailable(view),
		view.VerificationStatus,
		view.FreshnessState,
	)
}

// channelEvidenceState 是一条官方价记录自身携带的证据状态元数据。
//
// 它与「该记录能否作为当前官方基准」是两个独立事实：状态必须如实回报，
// 即使来源身份或档位不足以参与比较，也不能把真实状态抹成空值。下游
// resolvedComparisonState 对空状态按 UNVERIFIED fail-closed，因此「未回报
// 状态」会被当成「未验证」，让本应可见的角标永久消失。
type channelEvidenceState struct {
	verificationStatus string
	freshnessState     string
	effectiveFrom      int64
	sourceURL          string
}

// channelEvidenceStateFrom 只提取状态元数据，不判断来源身份或档位可用性。
func channelEvidenceStateFrom(view ChannelOfficialPricing) channelEvidenceState {
	state := channelEvidenceState{
		verificationStatus: strings.TrimSpace(view.VerificationStatus),
		freshnessState:     strings.TrimSpace(view.FreshnessState),
		sourceURL:          strings.TrimSpace(view.SourceURL),
	}
	// 生效时间只能来自来源明确声明的逐维证据；FetchedAt 是观察时间，
	// 不能作为生效时间的回退值。来源未声明时保持 0，不显示伪造日期。
	if evidence, ok := firstEvidenceForDimension(view.Evidence, DimensionInput); ok {
		if evidence.EffectiveFrom > 0 {
			state.effectiveFrom = evidence.EffectiveFrom
		}
		if url := strings.TrimSpace(evidence.SourceURL); url != "" {
			state.sourceURL = url
		}
	}
	return state
}

// channelPricingEvidenceState 只读取状态元数据，不经过档位提升与来源身份
// 门禁。BILLING_EXPRESSION / RATIO_ONLY 等没有 tiers 的行同样能回报真实
// 状态，而不是被当成「状态缺失」。
func channelPricingEvidenceState(raw string) (channelEvidenceState, error) {
	if strings.TrimSpace(raw) == "" {
		return channelEvidenceState{}, errors.New("normalized pricing is empty")
	}
	var view ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(raw, &view); err != nil {
		return channelEvidenceState{}, err
	}
	return channelEvidenceStateFrom(view), nil
}

// applyChannelEvidenceState 把状态元数据写入显示契约载体。
//
// 状态与来源 URL 无条件回报（它们是事实，不是可见性开关）；officialSource
// 仍只在已验证时由调用方写入，防止渠道报价冒充官方来源。这与
// controller/pricing_comparison.go#applyComparisonChannelPrice 的赋值语义
// 保持同构，避免主列表与比较 API 对同一行给出不同状态。
func applyChannelEvidenceState(entry *channelInternalPrice, raw string) {
	state, err := channelPricingEvidenceState(raw)
	if err != nil {
		return
	}
	entry.officialStatus = state.verificationStatus
	entry.officialFreshness = state.freshnessState
	entry.officialEffective = state.effectiveFrom
	entry.officialSourceURL = state.sourceURL
}

// channelPricingSixPriceView reads ②/③ without applying the official-price
// evidence gate. They are upstream quote facts stored on the normalized row,
// not vendor list prices, so a missing official tier must not hide them.
func channelPricingSixPriceView(raw string) (card, channelOriginal *ChannelPricingTier) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var view ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(raw, &view); err != nil {
		return nil, nil
	}
	return view.CardOriginalPrice, view.ChannelOriginalPrice
}

// channelSixPriceDisplayViews is the single producer of ②/③ display amounts.
// It reads the stored six-price fields without mutating normalized_pricing.
//
// 2026-12-11 权威口径：Dreamrouter 的 billing_expr 系数本身就是真实美元，
// Uter-Router 的 ②/③/④/⑤/⑥ 全部落在同一真实美元币种，显示层不得再做
// ÷USDExchangeRate；此前对 ② 的二次换算会把 $4 显示成 $0.598，和 ④=$2.4、
// ⑥=$2.8 再次跨币种错比。存储值即显示值适用于所有 provider；旧行缺少
// 多档字段时由 channelPricingCardOriginalTiers 从保留的 billing_expr 只读展开，
// 不产生第二套可落库价格。
func channelSixPriceDisplayViews(row ChannelModelPricing) (card, channelOriginal *ChannelPricingTier, tiers []PricingOfficialTier) {
	// Uter-Router 的权威来源是 L2 MirrorPriceView；只有镜像视图缺失或非法时
	// 才回退旧字段，避免多档/多分组/多时段在展示层被重新拍平成标量。
	if strings.EqualFold(strings.TrimSpace(row.Provider), "uterroute") {
		if view := channelPricingMirrorView(row.NormalizedPricing); view != nil {
			if mirrorCard := view.CardTier(); mirrorCard != nil {
				mirrorTiers := view.CardOriginalTiers()
				return mirrorCard, view.CardTier(), mirrorTiers
			}
		}
	}
	card, channelOriginal = channelPricingSixPriceView(row.NormalizedPricing)
	tiers = channelPricingCardOriginalTiers(row.NormalizedPricing)
	return card, channelOriginal, tiers
}

// channelPricingMirrorView 读取 L2 镜像视图。币种不一致或 fx_applied=true
// 的视图禁止消费，防止把⑤采购成本的汇率换算误回流到②/③角标分母。
func channelPricingMirrorView(raw string) *UterRouteMirrorPriceView {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var stored ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(raw, &stored); err != nil || len(stored.MirrorPriceView) == 0 {
		return nil
	}
	var view UterRouteMirrorPriceView
	if err := common.UnmarshalJsonStr(string(stored.MirrorPriceView), &view); err != nil {
		return nil
	}
	if !strings.EqualFold(strings.TrimSpace(view.Currency), "USD") || view.FXApplied {
		return nil
	}
	if !view.Completeness.OK() {
		return nil
	}
	return &view
}

// CardOriginalTiersFromExpression is the single source of truth for expanding
// an upstream multi-tier billing expression into original-price tiers. Both
// the sync write path (service) and the pricing read path (model) call it, so
// newly synced and already-stored rows produce identical tiers. Every amount
// is read verbatim from the expression via billingexpr.ParseAllTiers; nothing
// is derived. Fewer than two usable tiers returns nil (legacy single path).
func CardOriginalTiersFromExpression(expr string) []PricingOfficialTier {
	parsed := billingexpr.ParseAllTiers(expr)
	if len(parsed) < 2 {
		return nil
	}
	out := make([]PricingOfficialTier, 0, len(parsed))
	for _, tier := range parsed {
		if !tier.OK || tier.UnitAmount <= 0 {
			continue
		}
		out = append(out, PricingOfficialTier{
			Label: tier.Label, USD: tier.UnitAmount,
			Dimension: cardOriginalTierUnit(tier.UnitVar),
			Currency:  "USD", Source: "billing_expr",
		})
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// cardOriginalTierUnit maps the expression's priced variable to the display
// unit vocabulary. Unknown variables keep the raw name rather than a guessed
// unit; the amount itself is never changed.
func cardOriginalTierUnit(unitVar string) string {
	switch unitVar {
	case "duration":
		return "per_second"
	case "image_count":
		return "per_image"
	case "p", "input", "":
		return "per_1m_token"
	default:
		return unitVar
	}
}

// channelPricingCardOriginalTiers reads the full multi-tier original price.
// Newly synced rows carry CardOriginalTiers directly. Legacy rows (written
// before this field existed) fall back to parsing the preserved billing_expr,
// so existing data self-heals on read without a migration or re-sync. The
// stored field always wins when present, so a curated value is never replaced.
func channelPricingCardOriginalTiers(raw string) []PricingOfficialTier {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var view ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(raw, &view); err != nil {
		return nil
	}
	if len(view.CardOriginalTiers) > 0 {
		return view.CardOriginalTiers
	}
	return CardOriginalTiersFromExpression(view.BillingExpr)
}

func channelPricingOfficialView(raw string) (channelOfficialView, error) {
	if strings.TrimSpace(raw) == "" {
		return channelOfficialView{}, errors.New("normalized pricing is empty")
	}
	var view ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(raw, &view); err != nil {
		return channelOfficialView{}, err
	}
	// ChannelPrice / ChannelPriceTiers are normally the upstream channel quote,
	// not the vendor list price. 百炼 token 行会把帮助中心价写在这里；只有
	// 来源身份与 VERIFIED + CURRENT_VERIFIED 状态同时成立时才允许提升为
	// 当前有效官方参考，否则普通渠道报价或过期证据仍不得冒充官方价。
	authoritative := officialPriceEvidenceCurrent(view)
	tiers := view.Tiers
	if len(tiers) == 0 {
		// 百炼 token 行（如 glm-5.3-prime）把帮助中心价写在 channel_price，
		// tiers 为空。只有共用判定确认它是第一手官方快照时才提升为单一 tier，
		// 这样卡片与标注门禁对同一行给出同一个结论；其余行继续 fail-closed。
		if !authoritative || view.ChannelPrice == nil {
			return channelOfficialView{}, errors.New("normalized pricing has no tier")
		}
		tiers = []ChannelPricingTier{*view.ChannelPrice}
	}
	tier := tiers[0]
	unit := tier.Unit
	if unit == "" {
		unit = view.Unit
	}
	// Multi-tier per-second/per-image rows (e.g. Bailian happyhorse video)
	// store the converted official amount in raw_components[].normalized_usd
	// instead of per_unit_usd. Lift the first positive normalized amount so
	// the plaza shows the real official unit price rather than falling back
	// to an unrelated global preset (raw CNY 0.9 shown as $0.9/s). Billing
	// data is untouched — this only feeds the display view.
	if tier.PerUnitUSD == nil || tier.PerUnitUSD.IsZero() {
		for _, component := range tier.RawComponents {
			if component.NormalizedUSD.IsZero() {
				continue
			}
			amount := component.NormalizedUSD
			tier.PerUnitUSD = &amount
			break
		}
	}
	// Build the full multi-tier official list (e.g. 720P/1080P/2K) from every
	// tier's converted USD amount. Used by the plaza card to show each tier
	// with its own official price and its own Uter/official markup.
	official := make([]PricingOfficialTier, 0, len(tiers))
	for _, t := range tiers {
		usd := 0.0
		dimension := ""
		currency := ""
		source := ""
		if t.Unit == "per_image" {
			// Image tiers publish a raw `input_token` (per-input-image) charge
			// first and the actual `image_standard` generation price second.
			// per_unit_usd is written from the first component, so trusting it
			// advertises ~$0.003 instead of the real ~$0.037/0.075 generation
			// price. For per_image tiers the generation component is the
			// authoritative official amount; fall back to per_unit_usd only
			// when no generation component exists (e.g. input-only models).
			var inputUSD, generationUSD float64
			for _, component := range t.RawComponents {
				amount := component.NormalizedUSD.Float64()
				if amount <= 0 {
					continue
				}
				typeName := strings.ToLower(component.Type)
				if strings.Contains(typeName, "image_standard") ||
					strings.Contains(typeName, "image_thinking") ||
					strings.Contains(typeName, "generation") ||
					strings.Contains(typeName, "output") {
					if generationUSD <= 0 {
						generationUSD = amount
						dimension = "output_image"
						currency = component.NormalizedCurrency
						source = component.PriceSource
					}
				} else if inputUSD <= 0 {
					inputUSD = amount
				}
			}
			if generationUSD > 0 {
				usd = generationUSD
			} else {
				usd = inputUSD
				dimension = "input_image"
			}
			if usd <= 0 && t.PerUnitUSD != nil {
				usd = t.PerUnitUSD.Float64()
			}
		} else if t.PerUnitUSD != nil && !t.PerUnitUSD.IsZero() {
			usd = t.PerUnitUSD.Float64()
		} else {
			for _, component := range t.RawComponents {
				if !component.NormalizedUSD.IsZero() {
					usd = component.NormalizedUSD.Float64()
					break
				}
			}
		}
		if usd <= 0 {
			continue
		}
		official = append(official, PricingOfficialTier{
			Label:     officialTierLabel(t.RangeName),
			USD:       usd,
			Dimension: dimension,
			Currency:  currency,
			Source:    source,
		})
	}
	// Some upstream rows (Uter Route tiered_expr video models) publish only a
	// single `base` row in tiers[] while the authoritative per-resolution
	// official prices live in billing_expr. When the expression exposes more
	// tiers than the row list, prefer the expression's complete list so the
	// plaza shows every tier with its own official price and markup. The single
	// base row is the default (last) tier and would otherwise drop the others.
	if exprTiers := officialTiersFromExpr(view.BillingExpr); len(exprTiers) > len(official) {
		official = exprTiers
	}
	// §10.7：定价页每个档位必须能展示自己的条件，管理端必须能追溯到
	// 每条证据的来源。只按档位键严格匹配证据；匹配不到就留空，不能
	// 把其他档位的单位/条件/来源冒充当前档位。
	for i := range official {
		for _, ev := range view.Evidence {
			if !strings.EqualFold(strings.TrimSpace(ev.TierKey), strings.TrimSpace(official[i].Label)) {
				continue
			}
			official[i].EvidenceKey = ev.EvidenceKey
			official[i].TierKey = ev.TierKey
			official[i].Region = ev.Region
			official[i].Deployment = ev.Deployment
			official[i].ServiceTier = ev.ServiceTier
			official[i].BillingUnit = ev.BillingUnit
			official[i].ConditionKey = ev.ConditionKey
			official[i].SourceURL = ev.SourceURL
			official[i].SourceType = ev.SourceType
			official[i].VerificationStatus = string(ev.Status)
			break
		}
	}
	state := channelEvidenceStateFrom(view)
	result := channelOfficialView{
		tier:               &tier,
		unit:               unit,
		official:           official,
		authoritative:      authoritative,
		bailianEvidence:    hasBailianHelpCenterEvidence(view),
		source:             view.Source,
		verificationStatus: state.verificationStatus,
		freshnessState:     state.freshnessState,
		effectiveFrom:      state.effectiveFrom,
		sourceURL:          state.sourceURL,
	}
	return result, nil
}

// ChannelPricingOfficialDisplayAvailable 是标注门禁与定价卡片共用的最终判定。
// 只有当前有效、已验证且来源身份正确的官方价格，才能作为当前官方价。
//
// 历史 LAST_KNOWN_GOOD 可以保留在证据记录和冻结合同中，
// 但不能让模型标注逻辑把它当作当前有效官方价。
func ChannelPricingOfficialDisplayAvailable(raw string) bool {
	view, err := channelPricingOfficialView(raw)
	if err != nil || view.tier == nil {
		return false
	}

	if !view.authoritative {
		return false
	}

	entry := channelPriceDisplayView("", channelInternalPrice{
		officialTier:      view.tier,
		officialUnit:      view.unit,
		officialTiers:     view.official,
		officialVerified:  view.authoritative,
		officialSource:    view.source,
		officialFreshness: view.freshnessState,
		officialStatus:    view.verificationStatus,
		officialEffective: view.effectiveFrom,
		officialSourceURL: view.sourceURL,
	})
	positive := func(value float64) bool {
		return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
	}
	return positive(entry.OfficialModelRatio) ||
		positive(entry.OfficialCompletionRatio) ||
		positive(entry.OfficialCacheRatio) ||
		positive(entry.OfficialCreateCacheRatio) ||
		positive(entry.OfficialModelPrice) ||
		positive(entry.OfficialPerSecondUSD) ||
		len(entry.OfficialTiers) > 0
}

// loadChannelInternalPrices returns the configured channel price per model in
// four views: the plaza's lowest comparable price, the legacy name view, the
// stable channel-ID view, and a full-upstream-identity view that keeps two
// regions/deployments of one channel distinct. Disabled or unnamed channels
// are ignored.
func loadChannelInternalPrices(abilities []AbilityWithChannel) (map[string]channelInternalPrice, map[string]map[string]channelInternalPrice, map[string]map[int]channelInternalPrice, map[string]map[string]channelInternalPrice) {
	channelNames := make(map[int]string)
	for _, ability := range abilities {
		name := strings.TrimSpace(ability.ChannelName)
		if name == "" || ability.ChannelStatus != common.ChannelStatusEnabled {
			continue
		}
		if _, exists := channelNames[ability.ChannelId]; !exists {
			channelNames[ability.ChannelId] = name
		}
	}
	if len(channelNames) == 0 {
		return nil, nil, nil, nil
	}
	var rows []ChannelModelPricing
	if err := DB.Find(&rows).Error; err != nil {
		common.SysLog(common.LogText("load channel internal prices failed: %v", err))
		return nil, nil, nil, nil
	}
	return buildChannelInternalPriceViews(channelNames, rows)
}

// buildChannelInternalPriceViews 是装载逻辑的纯函数部分：调用方负责取数，
// 这里只做转换。测试可以注入行数据，不必替换全局 DB——替换全局库会让
// 其它模块的后台缓存刷新读到一张不存在的表，产生与本次改动无关的偶发红。
func buildChannelInternalPriceViews(channelNames map[int]string, rows []ChannelModelPricing) (map[string]channelInternalPrice, map[string]map[string]channelInternalPrice, map[string]map[int]channelInternalPrice, map[string]map[string]channelInternalPrice) {
	best := make(map[string]channelInternalPrice)
	byChannel := make(map[string]map[string]channelInternalPrice)
	// byChannelID is the stable identity view. Display names are mutable and
	// non-unique; the legacy byChannel map can collapse two channels into one
	// entry. Keep an ID-indexed view so the plaza can bind a price to the exact
	// channel even after a rename or delete-and-recreate.
	byChannelID := make(map[string]map[int]channelInternalPrice)
	// byIdentity is the full upstream identity view. Region/deployment are part
	// of the database unique key, so collapsing them here would make one
	// channel ID advertise a price that billing will not use for that region.
	byIdentity := make(map[string]map[string]channelInternalPrice)
	for _, row := range rows {
		channelName, enabled := channelNames[row.ChannelId]
		if !enabled {
			continue
		}
		// A needs_review row is not billable even when an older sync left an
		// internal price behind (batch/operator-owned rows are preserved in the
		// database). The shared billing gate already rejects it; the pricing
		// display must apply the same rule or the card would advertise a price
		// that billing will refuse.
		if strings.TrimSpace(row.InternalPricing) == "" ||
			row.PricingStatus == ChannelPricingStatusNeedsReview {
			if row.PricingStatus == ChannelPricingStatusConfigured {
				continue
			}
			entry := channelInternalPrice{
				channelID: row.ChannelId, channelName: channelName, provider: row.Provider, modelProvider: row.ModelProvider,
				currency: row.Currency, region: row.Region, deploymentID: row.DeploymentId,
				quotaType: -1, status: row.PricingStatus,
			}
			if view, viewErr := channelPricingOfficialView(row.NormalizedPricing); viewErr == nil {
				entry.officialTier = view.tier
				entry.officialUnit = view.unit
				entry.officialTiers = view.official
				entry.officialVerified = view.authoritative
				if view.authoritative {
					entry.officialSource = view.source
				}
				if view.tier != nil {
					entry.tier = officialTierLabel(view.tier.RangeName)
				}
			}
			entry.cardOriginalPrice, entry.channelOriginalPrice, entry.cardOriginalTiers = channelSixPriceDisplayViews(row)
			// 状态元数据与档位可用性解耦：没有 tiers 的行同样要回报真实状态，
			// 否则下游会把「未回报」当成「未验证」而永久隐藏角标。
			applyChannelEvidenceState(&entry, row.NormalizedPricing)
			setChannelPriceViews(byChannel, byChannelID, byIdentity, row.ModelName, channelName, entry)
			continue
		}
		var internal ChannelInternalPricing
		if err := common.UnmarshalJsonStr(row.InternalPricing, &internal); err != nil {
			continue
		}
		candidate := channelInternalPrice{
			channelID: row.ChannelId, channelName: channelName, provider: row.Provider, modelProvider: row.ModelProvider,
			currency: row.Currency, region: row.Region, deploymentID: row.DeploymentId,
			pricing: internal, status: row.PricingStatus,
		}
		if view, err := channelPricingOfficialView(row.NormalizedPricing); err == nil {
			candidate.officialTier = view.tier
			candidate.officialUnit = view.unit
			candidate.officialTiers = view.official
			candidate.officialVerified = view.authoritative
			if view.authoritative {
				candidate.officialSource = view.source
			}
			if view.tier != nil {
				candidate.tier = officialTierLabel(view.tier.RangeName)
			}
		}
		candidate.cardOriginalPrice, candidate.channelOriginalPrice, candidate.cardOriginalTiers = channelSixPriceDisplayViews(row)
		// 状态元数据与档位可用性解耦：没有 tiers 的行同样要回报真实状态，
		// 否则下游会把「未回报」当成「未验证」而永久隐藏角标。
		applyChannelEvidenceState(&candidate, row.NormalizedPricing)
		switch internal.Mode {
		case ChannelPricingModeTieredTable:
			// A tiered_table row stores one sale price per context range. The
			// plaza card shows a single amount next to the official first-tier
			// amount, so use the first (lowest) range as the comparable display
			// basis. Billing still uses the complete table; only this view
			// collapses it. Without this case the whole row was dropped by the
			// default branch and the card fell back to the placeholder 37.5
			// ratio (advertising $75/M and a bogus x400+ markup badge).
			if len(internal.Tiers) == 0 {
				continue
			}
			base := internal.Tiers[0]
			if !moneyPositive(base.InputUSDPerMillion) || base.OutputUSDPerMillion == nil {
				continue
			}
			candidate.quotaType = 0
			candidate.inputUSD = base.InputUSDPerMillion.Float64()
			candidate.modelRatio = candidate.inputUSD / 2
			candidate.completionRatio = base.OutputUSDPerMillion.Float64() / candidate.inputUSD
			if moneyPositive(base.CacheUSDPerMillion) && candidate.inputUSD > 0 {
				candidate.cacheRatio = base.CacheUSDPerMillion.Float64() / candidate.inputUSD
			}
			if moneyPositive(base.CreateCacheUSDPerMillion) && candidate.inputUSD > 0 {
				candidate.createCacheRatio = base.CreateCacheUSDPerMillion.Float64() / candidate.inputUSD
			}
		case ChannelPricingModePerMillionTokens:
			if !moneyPositive(internal.InputUSDPerMillion) || internal.OutputUSDPerMillion == nil {
				continue
			}
			candidate.quotaType = 0
			candidate.inputUSD = internal.InputUSDPerMillion.Float64()
			candidate.modelRatio = candidate.inputUSD / 2
			candidate.completionRatio = internal.OutputUSDPerMillion.Float64() / candidate.inputUSD
			if moneyPositive(internal.CacheUSDPerMillion) && candidate.inputUSD > 0 {
				candidate.cacheRatio = internal.CacheUSDPerMillion.Float64() / candidate.inputUSD
			}
			if moneyPositive(internal.CreateCacheUSDPerMillion) && candidate.inputUSD > 0 {
				candidate.createCacheRatio = internal.CreateCacheUSDPerMillion.Float64() / candidate.inputUSD
			}
			if internal.AudioRatio != nil {
				candidate.audioRatio = *internal.AudioRatio
			}
			if internal.AudioCompletionRatio != nil {
				candidate.audioCompletion = *internal.AudioCompletionRatio
			}
		case ChannelPricingModePerCall:
			if internal.PerCallUSD == nil || internal.PerCallUSD.Decimal().IsNegative() {
				continue
			}
			candidate.quotaType = 1
			candidate.modelPrice = internal.PerCallUSD.Float64()
			candidate.inputUSD = candidate.modelPrice
		case ChannelPricingModePerSecond:
			if !moneyPositive(internal.PerSecondUSD) {
				continue
			}
			candidate.quotaType = 2
			candidate.perSecondUSD = internal.PerSecondUSD.Float64()
			candidate.inputUSD = candidate.perSecondUSD
		case ChannelPricingModeTieredExpr:
			if strings.TrimSpace(internal.BillingExpr) == "" {
				continue
			}
			candidate.quotaType = 4
			candidate.billingExpr = internal.BillingExpr
			candidate.inputUSD = 1
			// An expression row has no single amount, so every such row used the
			// inputUSD=1 placeholder and channelPricePreferred kept whichever row
			// it saw first. The plaza then showed an expensive channel's price and
			// derived bogus x10/x8 markup badges. Compare the real first-tier
			// prompt-token coefficient instead so the cheapest configured channel
			// wins. Rows without a token input term (per-second / per-request
			// expressions) keep the placeholder and still defer to absolute rows.
			summary := expressionSummaryForPricing(internal.BillingExpr)
			if comparable, ok := tieredExprComparableInputUSD(internal.BillingExpr); ok && summary != nil && summary.Comparable {
				candidate.inputUSD = comparable
				candidate.exprComparable = true
			}
		case ChannelPricingModePerMinute:
			if !moneyPositive(internal.PerMinuteUSD) {
				continue
			}
			candidate.quotaType = 3
			candidate.perMinuteUSD = internal.PerMinuteUSD.Float64()
			candidate.inputUSD = candidate.perMinuteUSD
		default:
			// Per-second media prices are billed through usage expressions and
			// have no single card price.
			continue
		}
		setChannelPriceViews(byChannel, byChannelID, byIdentity, row.ModelName, channelName, candidate)
		current, exists := best[row.ModelName]
		if !exists || bestChannelPreferred(candidate, current) {
			best[row.ModelName] = candidate
		}
	}
	return best, byChannel, byChannelID, byIdentity
}

// bestChannelPreferred picks the row that represents a model when no channel is
// selected. Channels are fully isolated: each one carries its own purchase
// price, its own rule and its own sale price, and those prices are NOT
// comparable with each other (2026-12-02 product rule). So the representative
// is chosen deterministically by channel ID and never by "which channel is
// cheaper"; the plaza renders one card per channel anyway, so this value is
// only the compatibility default for callers that still read the top-level
// fields. Inside one channel the usual per-row preference still applies, since
// those rows describe the same channel's tiers.
func bestChannelPreferred(candidate, previous channelInternalPrice) bool {
	if candidate.channelID != previous.channelID {
		return candidate.channelID < previous.channelID
	}
	return channelPricePreferred(candidate, previous)
}

// setChannelPriceViews writes one candidate into all three lookup views. Each
// view uses the same preference function so the card, the filtered card and
// the plaza's lowest comparable price can never disagree about which row
// represents a price identity.
func setChannelPriceViews(
	byChannel map[string]map[string]channelInternalPrice,
	byChannelID map[string]map[int]channelInternalPrice,
	byIdentity map[string]map[string]channelInternalPrice,
	model, channelName string,
	candidate channelInternalPrice,
) {
	if byChannel[model] == nil {
		byChannel[model] = map[string]channelInternalPrice{}
	}
	if previous, exists := byChannel[model][channelName]; !exists || channelPricePreferred(candidate, previous) {
		byChannel[model][channelName] = candidate
	}
	if byChannelID[model] == nil {
		byChannelID[model] = map[int]channelInternalPrice{}
	}
	if previous, exists := byChannelID[model][candidate.channelID]; !exists || channelPricePreferred(candidate, previous) {
		byChannelID[model][candidate.channelID] = candidate
	}
	if byIdentity[model] == nil {
		byIdentity[model] = map[string]channelInternalPrice{}
	}
	key := channelPriceIdentityKey(candidate)
	if previous, exists := byIdentity[model][key]; !exists || channelPricePreferred(candidate, previous) {
		byIdentity[model][key] = candidate
	}
}

// channelPriceIdentityKey is the wire key of the full upstream identity. It is
// deliberately provider-aware: the database unique index includes provider,
// region and deployment, so channel ID alone is not a price identity.
func channelPriceIdentityKey(price channelInternalPrice) string {
	return strconv.Itoa(price.channelID) + "|" + price.provider + "|" + price.region + "|" + price.deploymentID
}

// buildChannelPricesByID converts one model's ID-indexed channel prices into
// the display DTO keyed by stable channel ID (stringified for JSON objects).
// The ID is authoritative; the name is carried for display only, so a rename
// or a second channel with the same name cannot cross-bind a price.
func buildChannelPricesByID(byID map[int]channelInternalPrice) map[string]PricingChannelPrice {
	if len(byID) == 0 {
		return nil
	}
	entries := make(map[string]PricingChannelPrice, len(byID))
	for id, candidate := range byID {
		entries[strconv.Itoa(id)] = channelPriceDisplayView(candidate.channelName, candidate)
	}
	return entries
}

// buildChannelPricesByIdentity exposes the full upstream identity view. The
// key stays the composite identity string so two regions of one channel can be
// selected independently; the channel ID is also carried inside the value.
func buildChannelPricesByIdentity(byIdentity map[string]channelInternalPrice) map[string]PricingChannelPrice {
	if len(byIdentity) == 0 {
		return nil
	}
	entries := make(map[string]PricingChannelPrice, len(byIdentity))
	for key, candidate := range byIdentity {
		entries[key] = channelPriceDisplayView(candidate.channelName, candidate)
	}
	return entries
}

// tieredExprInputCoefficient matches a prompt-token price coefficient in a
// tiered billing expression, e.g. `p * 0.132`, `p*1.5`, `p *(0.07)`. Only a
// positive finite literal is accepted, so a zero/negative/absent coefficient
// is never treated as a comparable price (fail-closed: keep the placeholder).
var tieredExprInputCoefficient = regexp.MustCompile(
	`\bp\s*\*\s*\(?([0-9]+(?:\.[0-9]+)?)\)?`,
)

// tieredExprComparableInputUSD extracts the first prompt-token coefficient of
// a tiered expression as a comparable "USD per 1M input tokens" value. The
// first tier is the short-context branch that the plaza's badge and price row
// both use, so it is the only sound basis for choosing between two expression
// rows. Returns ok=false when no usable token coefficient exists (per-second,
// per-request or task-usage expressions), leaving the caller's placeholder in
// place — such a row must not win a comparison it cannot be priced for.
func tieredExprComparableInputUSD(expr string) (float64, bool) {
	match := tieredExprInputCoefficient.FindStringSubmatch(expr)
	if len(match) < 2 {
		return 0, false
	}
	value, err := strconv.ParseFloat(match[1], 64)
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) || value <= 0 {
		return 0, false
	}
	return value, true
}

// pricingUnitForQuotaType maps the internal billing mode to the unit its
// inputUSD amount is denominated in. A bare amount from two different units is
// never a valid price comparison.
func pricingUnitForQuotaType(quotaType int) string {
	switch quotaType {
	case 0:
		return "per_1m_token"
	case 1:
		return "per_call"
	case 2:
		return "per_second"
	case 3:
		return "per_minute"
	case 4:
		return "per_1m_token_expr"
	default:
		return "unpriced"
	}
}

func normalizedComparisonCurrency(currency string) string {
	value := strings.ToUpper(strings.TrimSpace(currency))
	if value == "" {
		return "USD"
	}
	return value
}

// ---------------------------------------------------------------------------
// P0 价格维度严格比较契约（整改施工单第 4 章 P0-05）
// ---------------------------------------------------------------------------

const (
	PricingCompareVerified           = "VERIFIED"
	PricingCompareNotComparable      = "NOT_COMPARABLE"
	PricingCompareDimensionMismatch  = "DIMENSION_MISMATCH"
	PricingCompareIdentityAmbiguous  = "IDENTITY_AMBIGUOUS"
	PricingCompareCurrencyUnverified = "CURRENCY_UNVERIFIED"
	PricingCompareUnitMismatch       = "UNIT_MISMATCH"
	PricingCompareEvidenceUnverified = "EVIDENCE_UNVERIFIED"
)

// PricingDimensionComparison is the machine-readable result of comparing the
// conditions of two prices. Comparable=false must never produce a discount, a
// markup, or a "lowest price" claim.
type PricingDimensionComparison struct {
	Status               string   `json:"status"`
	Reason               string   `json:"reason,omitempty"`
	LeftIdentity         string   `json:"left_identity,omitempty"`
	RightIdentity        string   `json:"right_identity,omitempty"`
	MatchedDimensions    []string `json:"matched_dimensions,omitempty"`
	MismatchedDimensions []string `json:"mismatched_dimensions,omitempty"`
	Comparable           bool     `json:"comparable"`
}

// ComparePricingDimensions is the strict condition comparison primitive. An
// unknown value never matches a declared value, and two unknowns never match
// each other. This is a foundation only: it does not verify FX evidence, the
// authority of a ConditionKey, region/deployment resolution, time bands, tier
// matching against a real request, or verification freshness. Those checks
// belong to the full comparison pipeline and remain mandatory.
func ComparePricingDimensions(
	left ChannelPricingDimensions,
	right ChannelPricingDimensions,
) PricingDimensionComparison {
	result := PricingDimensionComparison{
		Status:        PricingCompareVerified,
		Comparable:    true,
		LeftIdentity:  ChannelPricingDimensionsKey(left),
		RightIdentity: ChannelPricingDimensionsKey(right),
	}

	compareString := func(name, a, b string) {
		a, b = normalizeDimensionValue(a), normalizeDimensionValue(b)
		if a == "" || b == "" {
			result.Comparable = false
			result.MismatchedDimensions = append(result.MismatchedDimensions, name+":unknown")
			return
		}
		if a != b {
			result.Comparable = false
			result.MismatchedDimensions = append(result.MismatchedDimensions, name)
			return
		}
		result.MatchedDimensions = append(result.MatchedDimensions, name)
	}

	compareBool := func(name string, a, b *bool) {
		if a == nil || b == nil {
			result.Comparable = false
			result.MismatchedDimensions = append(result.MismatchedDimensions, name+":unknown")
			return
		}
		if *a != *b {
			result.Comparable = false
			result.MismatchedDimensions = append(result.MismatchedDimensions, name)
			return
		}
		result.MatchedDimensions = append(result.MatchedDimensions, name)
	}

	compareString("region", left.Region, right.Region)
	compareString("deployment", left.DeploymentID, right.DeploymentID)
	compareString("service_tier", left.ServiceTier, right.ServiceTier)
	compareString("condition_key", left.ConditionKey, right.ConditionKey)
	compareString("unit", left.Unit, right.Unit)
	compareString("price_dimension", left.PriceDimension, right.PriceDimension)
	// TimeBand is separated by ChannelPricingDimensionsKey. Full time-band
	// eligibility (whether a stored band applies to the actual request) is
	// part of the production comparison pipeline, not this primitive.
	compareBool("batch", left.Batch, right.Batch)
	compareBool("long_context", left.LongContext, right.LongContext)

	if left.MinInputTokens != right.MinInputTokens || left.MaxInputTokens != right.MaxInputTokens {
		result.Comparable = false
		result.MismatchedDimensions = append(result.MismatchedDimensions, "token_range")
	}

	if !result.Comparable {
		result.Status = PricingCompareDimensionMismatch
		result.Reason = "pricing dimensions are not identical"
	}
	return result
}

// channelPriceComparable reports whether inputUSD is a real amount in a known
// unit. `channel_model_pricing.internal_pricing` stores every amount in USD
// (`input_per_million_usd`, `per_call_usd`, …) after the FX conversion has
// already been applied; `currency` only records the SOURCE currency of the
// upstream quote. Rejecting a row because its source currency is CNY therefore
// compared nothing but bookkeeping metadata and made every Alibaba Bailian
// channel permanently unable to win the lowest-price comparison, so the plaza
// advertised the more expensive Uter Route quote for kimi-k2.6, MiniMax-M2.5,
// kimi-k2.5, qwen3.7-max and glm-5.1 (2026-12-02 audit). Comparability is a
// unit question, not a provenance question. Expression rows still need a real
// token probe; the inputUSD=1 placeholder is not a price.
func channelPriceComparable(price channelInternalPrice) bool {
	if math.IsNaN(price.inputUSD) || math.IsInf(price.inputUSD, 0) || price.inputUSD <= 0 {
		return false
	}
	if price.quotaType == 4 {
		return price.exprComparable
	}
	return price.quotaType >= 0 && price.quotaType <= 3
}

// comparisonIdentity is the dimension tuple the amount belongs to. Comparing
// amounts across different identities would compare USD/token against
// USD/second. Region, deployment and tier stay OUT of the identity on purpose:
// every candidate here already collapsed to ONE representative amount per
// channel (tiered tables contribute their first range), so those fields only
// describe where the quote came from. Keeping them in the identity forced the
// deterministic channel-ID tie-breaker instead of the real amount comparison
// whenever two channels used different tier labels for the same single price
// ("base" on Uter Route vs "Default" on Bailian) or quoted from different
// regions — the same defect class as the currency check above.
func (price channelInternalPrice) comparisonIdentity() string {
	return pricingUnitForQuotaType(price.quotaType)
}

// identityLess is an order-independent tie-breaker. It replaces "first row in
// the database wins" when two rows are not comparable, so shuffling rows
// cannot change the price shown on the plaza.
func identityLess(candidate, previous channelInternalPrice) bool {
	if candidate.channelID != previous.channelID {
		return candidate.channelID < previous.channelID
	}
	for _, pair := range [][2]string{
		{candidate.provider, previous.provider},
		{candidate.region, previous.region},
		{candidate.deploymentID, previous.deploymentID},
		{candidate.tier, previous.tier},
		{candidate.comparisonIdentity(), previous.comparisonIdentity()},
	} {
		if pair[0] != pair[1] {
			return pair[0] < pair[1]
		}
	}
	return false
}

// quotaTypeDisplayRank orders billing units for the single price a card can
// show. Token prices come first because they are the plaza's primary unit;
// per-call/per-second/per-minute rows describe media and task models that
// normally have no token quote at all. The rank exists only to make the
// cross-unit decision a TOTAL order: the previous channel-ID fallback was
// deterministic per pair but not transitive, so the selected channel depended
// on row order (0,1,2,3 → 14; 3,2,1,0 → 11; 2,0,3,1 → 12 on the same rows).
func quotaTypeDisplayRank(quotaType int) int {
	switch quotaType {
	case 0, 4:
		return 0
	case 1:
		return 1
	case 2:
		return 2
	case 3:
		return 3
	default:
		return 4
	}
}

// channelPricePreferred decides which configured row represents a model on the
// pricing page. Absolute rows always outrank expression placeholders: an
// expression has no single billable amount. Within one unit, only comparable
// rows may be compared by amount; a different unit falls back to a fixed unit
// rank so database order never decides the "lowest price".
func channelPricePreferred(candidate, previous channelInternalPrice) bool {
	candidateExpr := candidate.quotaType == 4
	previousExpr := previous.quotaType == 4
	if candidateExpr != previousExpr {
		return !candidateExpr
	}
	candidateComparable := channelPriceComparable(candidate)
	previousComparable := channelPriceComparable(previous)
	if candidateComparable != previousComparable {
		return candidateComparable
	}
	if !candidateComparable {
		return identityLess(candidate, previous)
	}
	if candidate.comparisonIdentity() != previous.comparisonIdentity() {
		candidateRank := quotaTypeDisplayRank(candidate.quotaType)
		previousRank := quotaTypeDisplayRank(previous.quotaType)
		if candidateRank != previousRank {
			return candidateRank < previousRank
		}
		return identityLess(candidate, previous)
	}
	if candidate.inputUSD != previous.inputUSD {
		return candidate.inputUSD < previous.inputUSD
	}
	return identityLess(candidate, previous)
}

// channelPriceComparisonScope is the human-readable boundary of the amount.
// The plaza shows it next to "lowest comparable price" so the number is never
// presented as a universal minimum across unrelated billing units.
func channelPriceComparisonScope(price channelInternalPrice) string {
	scope := normalizedComparisonCurrency(price.currency) + " " + pricingUnitForQuotaType(price.quotaType)
	if price.tier != "" {
		scope += " tier=" + price.tier
	}
	if price.region != "" {
		scope += " region=" + price.region
	}
	if price.deploymentID != "" {
		scope += " deployment=" + price.deploymentID
	}
	if !channelPriceComparable(price) {
		scope += " NOT_COMPARABLE"
	}
	return scope
}

// officialRatioPtr converts one tier dimension's absolute USD amount into the
// preset-style ratio (dimension USD / input USD) used by the plaza's
// officialTierVariablePriceUSD. nil means the upstream never priced that
// dimension, so the field is omitted rather than defaulted to another value.
func officialRatioPtr(amount *Money, input float64) *float64 {
	if !moneyPositive(amount) || input <= 0 {
		return nil
	}
	ratio := amount.Float64() / input
	return &ratio
}

// expressionSummaryForPricing builds the complete AST-derived summary used by
// the pricing page. It deliberately does not collapse an expression to the
// first `p * number` coefficient: conditions, task dimensions and fixed fees
// all change the price and must be visible to the renderer.
func expressionSummaryForPricing(expression string) *PricingExpressionSummary {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return nil
	}
	validation := billingexpr.ValidatePricingExpression(expression)
	summary := &PricingExpressionSummary{
		Status:         validation.Status,
		ExpressionHash: validation.Hash,
	}
	if validation.Status != billingexpr.ExpressionExecutable {
		summary.Comparable = false
		summary.ComparisonReason = "expression_not_executable"
		return summary
	}
	meta := billingexpr.InspectExpression(expression)
	summary.TierLabels = meta.TierLabels
	summary.Variables = meta.Variables
	summary.UsageKeys = meta.UsageKeys
	summary.HasRequestRules = meta.HasRequestRules
	summary.HasFixedPrice = meta.HasFixedPrice
	summary.HasTaskUsage = meta.HasTaskUsage
	summary.BillingUnit = string(meta.BillingUnit)

	// A request-conditioned, fixed, duration or task-usage expression cannot
	// be reduced to one input coefficient and is excluded. Plain multi-tier
	// token expressions keep the established first-tier comparison (the short
	// context tier is the plaza's default comparison scenario); every tier must
	// still be a pure token tier, which the coefficient extraction enforces.
	if meta.HasRequestRules || meta.HasFixedPrice || meta.HasTaskUsage || meta.HasDuration {
		summary.Comparable = false
		summary.ComparisonReason = "expression_requires_full_scenario"
		return summary
	}
	if _, ok := tieredExprComparableInputUSD(expression); !ok {
		summary.Comparable = false
		summary.ComparisonReason = "no_comparable_input_coefficient"
		return summary
	}
	summary.Comparable = true
	return summary
}

// channelPriceDisplayView is the single display contract for one configured
// channel price. Both the top-level "all channels" card and the channel-filtered
// card are built from this function, so they can never disagree about the
// expression, official basis, cache/audio ratios or review status.
//
// A tiered expression stays QuotaType 0 on the wire (the plaza's token bucket)
// and carries BillingMode/BillingExpr explicitly. The raw internal mode 4 is an
// implementation detail and must not leak into the display contract.
func channelPriceDisplayView(name string, price channelInternalPrice) PricingChannelPrice {
	entry := PricingChannelPrice{
		ChannelID:                  price.channelID,
		Name:                       name,
		ModelProvider:              price.modelProvider,
		ChannelProvider:            price.provider,
		Status:                     price.status,
		Region:                     price.region,
		DeploymentID:               price.deploymentID,
		ComparisonScope:            channelPriceComparisonScope(price),
		OfficialSource:             price.officialSource,
		OfficialVerificationStatus: price.officialStatus,
		OfficialFreshnessState:     price.officialFreshness,
		OfficialEffectiveFrom:      price.officialEffective,
		OfficialSourceURL:          price.officialSourceURL,
	}
	switch price.quotaType {
	case 0:
		entry.QuotaType = 0
		entry.ModelRatio = price.modelRatio
		entry.CompletionRatio = price.completionRatio
		entry.CacheRatio = price.cacheRatio
		entry.CreateCacheRatio = price.createCacheRatio
		entry.AudioRatio = price.audioRatio
		entry.AudioCompletionRatio = price.audioCompletion
	case 1:
		entry.QuotaType = 1
		entry.ModelPrice = price.modelPrice
	case 2:
		entry.QuotaType = 2
		entry.PerSecondUSD = price.perSecondUSD
	case 3:
		entry.QuotaType = 3
		entry.PerMinuteUSD = price.perMinuteUSD
	case 4:
		entry.QuotaType = 0
		entry.BillingMode = billing_setting.BillingModeTieredExpr
		entry.BillingExpr = price.billingExpr
		entry.ExpressionSummary = expressionSummaryForPricing(price.billingExpr)
	default:
		// official_only / needs_review rows carry no billable price.
		entry.QuotaType = -1
	}
	if tier := price.officialTier; tier != nil {
		// Older Bailian rows stored a per-image/per-second amount in
		// InputPerMillionUSD while the tier unit already named the real
		// dimension. Reading only PerUnitUSD made the channel-filtered plaza
		// drop that basis and fall back to an unrelated global price. The
		// stored raw components prove this is a single absolute amount, so it
		// can be shown as a per-unit price without changing billing data.
		perUnit := tier.PerUnitUSD
		if perUnit == nil && moneyPositive(tier.InputPerMillionUSD) {
			perUnit = tier.InputPerMillionUSD
		}
		switch price.officialUnit {
		case "per_call", "per_image", "per_minute":
			if perUnit != nil {
				entry.OfficialModelPrice = perUnit.Float64()
			}
		case "per_second":
			if perUnit != nil {
				entry.OfficialPerSecondUSD = perUnit.Float64()
			}
		default:
			if moneyPositive(tier.InputPerMillionUSD) {
				input := tier.InputPerMillionUSD.Float64()
				entry.OfficialModelRatio = input / 2
				if tier.OutputPerMillionUSD != nil {
					entry.OfficialCompletionRatio = tier.OutputPerMillionUSD.Float64() / input
				}
				if tier.CachePerMillionUSD != nil {
					entry.OfficialCacheRatio = tier.CachePerMillionUSD.Float64() / input
				}
				if tier.CreateCachePerMillionUSD != nil {
					entry.OfficialCreateCacheRatio = tier.CreateCachePerMillionUSD.Float64() / input
				}
				// Visual/long-cache dimensions of a tiered expression must travel
				// with the same channel basis as the token dimensions. Without
				// these, the plaza shows a full Uter price but a "-" official
				// price (and no discount badge) for img_o/cc1h/audio models.
				entry.OfficialImageRatio = officialRatioPtr(tier.ImageInputPerMillionUSD, input)
				entry.OfficialImageOutputRatio = officialRatioPtr(tier.ImageOutputPerMillionUSD, input)
				entry.OfficialImageCacheRatio = officialRatioPtr(tier.ImageCachePerMillionUSD, input)
				entry.OfficialCreateCache1hRatio = officialRatioPtr(tier.CreateCache1hPerMillionUSD, input)
				entry.OfficialCreateCache12hRatio = officialRatioPtr(tier.CreateCache12hPerMillionUSD, input)
				entry.OfficialAudioRatio = officialRatioPtr(tier.AudioInputPerMillionUSD, input)
				entry.OfficialAudioCompletionRatio = officialRatioPtr(tier.AudioOutputPerMillionUSD, input)
			}
		}
	}
	// Every official tier travels with the display contract so the plaza card
	// can render 720P/1080P/2K side by side and compute markup per tier.
	entry.OfficialTiers = price.officialTiers
	entry.OfficialUnit = price.officialUnit
	entry.OfficialVerified = price.officialVerified
	entry.CardOriginalPrice = price.cardOriginalPrice
	entry.ChannelOriginalPrice = price.channelOriginalPrice
	entry.CardOriginalTiers = price.cardOriginalTiers
	return entry
}

// applyChannelPriceDisplay writes one canonical channel price into the
// top-level Pricing view. It returns true only when the row is billable; global
// ratio/billing-expression settings must not override a billable channel price.
func applyChannelPriceDisplay(pricing *Pricing, entry PricingChannelPrice) bool {
	pricing.ChannelPriceName = entry.Name
	pricing.ChannelPriceProvider = entry.ChannelProvider
	pricing.ModelProvider = entry.ModelProvider
	pricing.ChannelPricingStatus = entry.Status
	pricing.PriceComparisonScope = entry.ComparisonScope
	pricing.ChannelPricingTiered = entry.BillingMode == billing_setting.BillingModeTieredExpr
	pricing.ChannelOfficialModelRatio = entry.OfficialModelRatio
	pricing.ChannelOfficialCompletionRatio = entry.OfficialCompletionRatio
	pricing.ChannelOfficialCacheRatio = entry.OfficialCacheRatio
	pricing.ChannelOfficialCreateCacheRatio = entry.OfficialCreateCacheRatio
	pricing.ChannelOfficialModelPrice = entry.OfficialModelPrice
	pricing.ChannelOfficialPerSecondUSD = entry.OfficialPerSecondUSD
	pricing.ChannelOfficialUnit = entry.OfficialUnit
	pricing.ChannelOfficialVerified = entry.OfficialVerified
	pricing.ChannelOfficialSource = entry.OfficialSource
	pricing.ChannelOfficialVerificationStatus = entry.OfficialVerificationStatus
	pricing.ChannelOfficialFreshnessState = entry.OfficialFreshnessState
	pricing.ChannelOfficialEffectiveFrom = entry.OfficialEffectiveFrom
	pricing.ChannelOfficialSourceURL = entry.OfficialSourceURL
	pricing.ChannelOfficialImageRatio = entry.OfficialImageRatio
	pricing.ChannelOfficialImageOutputRatio = entry.OfficialImageOutputRatio
	pricing.ChannelOfficialImageCacheRatio = entry.OfficialImageCacheRatio
	pricing.ChannelOfficialCreateCache1hRatio = entry.OfficialCreateCache1hRatio
	pricing.ChannelOfficialCreateCache12hRatio = entry.OfficialCreateCache12hRatio
	pricing.ChannelOfficialAudioRatio = entry.OfficialAudioRatio
	pricing.ChannelOfficialAudioCompletionRatio = entry.OfficialAudioCompletionRatio
	pricing.ChannelOfficialTiers = entry.OfficialTiers
	pricing.CardOriginalPrice = entry.CardOriginalPrice
	pricing.ChannelOriginalPrice = entry.ChannelOriginalPrice
	pricing.CardOriginalTiers = entry.CardOriginalTiers

	if entry.QuotaType < 0 {
		return false
	}
	if entry.BillingMode == billing_setting.BillingModeTieredExpr {
		pricing.BillingMode = entry.BillingMode
		pricing.BillingExpr = entry.BillingExpr
		pricing.ExpressionSummary = entry.ExpressionSummary
		if entry.ExpressionSummary != nil {
			pricing.ExpressionStatus = entry.ExpressionSummary.Status
		} else if summary := expressionSummaryForPricing(entry.BillingExpr); summary != nil {
			pricing.ExpressionStatus = summary.Status
		}
		pricing.QuotaType = 0
		pricing.ModelRatio = 0
		pricing.CompletionRatio = 0
		pricing.ModelPrice = 0
		pricing.ChannelInternalPerSecondUSD = 0
		pricing.ChannelInternalPerMinuteUSD = 0
		return true
	}
	switch entry.QuotaType {
	case 0:
		pricing.QuotaType = 0
		pricing.ModelRatio = entry.ModelRatio
		pricing.CompletionRatio = entry.CompletionRatio
		pricing.ModelPrice = 0
		if entry.CacheRatio > 0 {
			cacheRatio := entry.CacheRatio
			pricing.CacheRatio = &cacheRatio
		}
		if entry.CreateCacheRatio > 0 {
			createCacheRatio := entry.CreateCacheRatio
			pricing.CreateCacheRatio = &createCacheRatio
		}
		if entry.AudioRatio > 0 {
			audioRatio := entry.AudioRatio
			pricing.AudioRatio = &audioRatio
		}
		if entry.AudioCompletionRatio > 0 {
			audioCompletionRatio := entry.AudioCompletionRatio
			pricing.AudioCompletionRatio = &audioCompletionRatio
		}
		pricing.BillingMode = ""
		pricing.BillingExpr = ""
	case 1:
		pricing.QuotaType = 1
		pricing.ModelPrice = entry.ModelPrice
		pricing.ModelRatio = 0
		pricing.CompletionRatio = 0
		pricing.BillingMode = ""
		pricing.BillingExpr = ""
	case 2:
		pricing.QuotaType = 2
		pricing.ChannelInternalPerSecondUSD = entry.PerSecondUSD
		pricing.ModelRatio = 0
		pricing.ModelPrice = 0
		pricing.BillingMode = ""
		pricing.BillingExpr = ""
	case 3:
		pricing.QuotaType = 3
		pricing.ChannelInternalPerMinuteUSD = entry.PerMinuteUSD
		pricing.ModelRatio = 0
		pricing.ModelPrice = 0
		pricing.BillingMode = ""
		pricing.BillingExpr = ""
	}
	return true
}

// modelCatalogSignals is the shared, structured view of a model used by both
// classification functions below. It follows models.dev's model schema: the
// authoritative capability signal is the modality pair (what a model accepts
// and what it produces), with the model name, tags and endpoints as fallback
// signals for catalog entries that have not been synced yet.
//
// The old classifiers concatenated every signal into one lowercase haystack
// and tested substrings. That produced systematic mislabels: a text-output
// vision model such as gpt-4o (input=text,image / output=text) was tagged
// "Image" merely because it *accepts* images. models.dev distinguishes these
// cases with modalities.input vs modalities.output, and so do we now.
type modelCatalogSignals struct {
	inputModalities  map[string]struct{}
	outputModalities map[string]struct{}
	// legacyHaystack holds only name/tag/endpoint signals. It is used when the
	// modality pair is absent, and deliberately excludes modality strings:
	// an unsynced vision model must not be labelled Image just because its
	// name or tags mention image capabilities.
	legacyHaystack string
}

func splitModalitySet(raw string) map[string]struct{} {
	set := make(map[string]struct{})
	for _, part := range strings.Split(strings.ToLower(raw), ",") {
		if modality := strings.TrimSpace(part); modality != "" {
			set[modality] = struct{}{}
		}
	}
	return set
}

func (s modelCatalogSignals) hasInput(modality string) bool {
	_, ok := s.inputModalities[modality]
	return ok
}

func (s modelCatalogSignals) hasOutput(modality string) bool {
	_, ok := s.outputModalities[modality]
	return ok
}

func (s modelCatalogSignals) hasAnyOutput(modalities ...string) bool {
	for _, modality := range modalities {
		if s.hasOutput(modality) {
			return true
		}
	}
	return false
}

func (s modelCatalogSignals) hasLegacy(words ...string) bool {
	for _, word := range words {
		if strings.Contains(s.legacyHaystack, word) {
			return true
		}
	}
	return false
}

// hasModalityData reports whether models.dev supplied a usable modality pair.
// When it did not, callers fall back to the legacy name/tag/endpoint heuristics
// so unsynced catalog entries keep their previous classification.
func (s modelCatalogSignals) hasModalityData() bool {
	return len(s.inputModalities) > 0 || len(s.outputModalities) > 0
}

func readModelCatalogSignals(name string, meta *Model, endpoints []constant.EndpointType) modelCatalogSignals {
	signals := modelCatalogSignals{}
	parts := []string{strings.ToLower(strings.TrimSpace(name))}
	for _, endpoint := range endpoints {
		parts = append(parts, strings.ToLower(string(endpoint)))
	}
	if meta != nil {
		signals.inputModalities = splitModalitySet(meta.InputModalities)
		signals.outputModalities = splitModalitySet(meta.OutputModalities)
		// Tags are name-like capability hints (e.g. "coding", "reasoning"),
		// not a modality declaration, so they belong in the legacy signal.
		parts = append(parts, strings.ToLower(meta.Tags))
	}
	signals.legacyHaystack = strings.ToLower(strings.TrimSpace(strings.Join(parts, " ")))
	return signals
}

// canonicalModelTag classifies a model into the catalog's model categories.
// The catalog shows one primary category per model so the tag filter stays
// stable instead of exposing arbitrary provider tags.
//
// Classification order follows models.dev semantics:
//  1. what the model PRODUCES (output modalities) decides image/video/audio
//     generation labels — a model that merely accepts images is not an image
//     model;
//  2. non-modality capabilities (embedding, rerank, realtime/omni, code) use
//     name/tag/endpoint signals, which models.dev expresses as family and
//     description rather than a modality;
//  3. unsynced entries fall back to the legacy keyword heuristics.
func canonicalModelTag(name string, meta *Model, endpoints []constant.EndpointType) string {
	s := readModelCatalogSignals(name, meta, endpoints)

	// Capabilities that modalities cannot express come first, so an
	// "omni embedding" or "code chat" name cannot be hidden by output=text.
	if s.hasLegacy("embedding", "embeddings", "rerank", "re-rank", "vector") ||
		s.hasLegacy(string(constant.EndpointTypeEmbeddings)) {
		return "Embedding"
	}
	if s.hasLegacy("realtime", "omni", "s2s", "speech-to-speech") {
		return "Omni"
	}

	if s.hasModalityData() {
		// Output modality is authoritative for generation classes. A model
		// with output=text,image is an image generator; output=text with
		// image in the input is a text model with vision understanding.
		switch {
		case s.hasOutput("video"):
			return "Video"
		case s.hasOutput("image"):
			return "Image"
		case s.hasOutput("audio"):
			return "Audio"
		case s.hasLegacy("code", "coding", "coder", "codestral", "starcoder", "copilot"):
			return "Code"
		case len(s.outputModalities) == 0 && s.hasInput("audio"):
			// Partially synced entry (input only): an audio-only model is a
			// speech model, preserving the pre-migration behaviour.
			return "Audio"
		default:
			return "Text"
		}
	}

	// Legacy fallback for entries without models.dev modality data.
	switch {
	case s.hasLegacy("video", "sora", "veo", "kling", "seedance"):
		return "Video"
	case s.hasLegacy("dall-e", "dalle", "flux", "stable-diffusion", "seedream", "wanx"):
		return "Image"
	case s.hasLegacy("tts", "asr", "audio", "speech", "transcription", "voice"):
		return "Audio"
	case s.hasLegacy("code", "coding", "coder", "codestral", "starcoder", "copilot"):
		return "Code"
	case s.hasLegacy("image"):
		return "Image"
	default:
		return "Text"
	}
}

// Model categories shown by the pricing page's "Model Tags" filter. They mirror
// the API reference's ten groups so a model classified here lands in the same
// bucket a reader finds under API reference.
const (
	ModelCategoryAudio       = "audio"
	ModelCategoryChat        = "chat"
	ModelCategoryCode        = "code"
	ModelCategoryCompletions = "completions"
	ModelCategoryEmbeddings  = "embeddings"
	ModelCategoryImage       = "image"
	ModelCategoryModel       = "model"
	ModelCategoryModeration  = "moderation"
	ModelCategoryRealtime    = "realtime"
	ModelCategoryRerank      = "rerank"
	ModelCategoryVideo       = "video"
)

// canonicalModelCategory classifies a model into exactly one of the sidebar's
// capability groups. It is deliberately distinct from canonicalModelTag: tags
// drive capability badges on cards, while this category drives the sidebar's
// "Model Tags" filter.
//
// As with canonicalModelTag, models.dev's output modality is authoritative for
// generation classes: output=image is an image model whether or not its name
// contains "chat", and a vision model with output=text stays in chat/text.
// Capabilities modalities cannot express (realtime, moderation, rerank,
// embeddings, code, completions) keep their name/tag/endpoint signals.
func canonicalModelCategory(name string, meta *Model, endpoints []constant.EndpointType) string {
	s := readModelCatalogSignals(name, meta, endpoints)

	// Non-modality capabilities first: a "re-rank" or "embedding" model must
	// not be pulled into chat just because it also outputs text.
	switch {
	case s.hasLegacy("realtime", "omni", "s2s", "speech-to-speech"):
		return ModelCategoryRealtime
	case s.hasLegacy("moderation", "censor", "content-filter"):
		return ModelCategoryModeration
	case s.hasLegacy("rerank", "re-rank", "jina-rerank"):
		return ModelCategoryRerank
	case s.hasLegacy("embedding", "embeddings", "vector") ||
		s.hasLegacy(string(constant.EndpointTypeEmbeddings)):
		return ModelCategoryEmbeddings
	}

	if s.hasModalityData() {
		switch {
		case s.hasOutput("video"):
			return ModelCategoryVideo
		case s.hasOutput("image"):
			return ModelCategoryImage
		case s.hasOutput("audio"):
			return ModelCategoryAudio
		case s.hasLegacy("code", "coding", "coder", "codestral", "starcoder", "copilot"):
			return ModelCategoryCode
		case s.hasLegacy("completion", "completions", "instruct"):
			return ModelCategoryCompletions
		case len(s.outputModalities) == 0 && s.hasInput("audio"):
			// Partially synced entry (input only): an audio-only model is a
			// speech model, preserving the pre-migration behaviour.
			return ModelCategoryAudio
		default:
			// Text output (possibly with multimodal input) is a chat model.
			return ModelCategoryChat
		}
	}

	// Legacy fallback for entries without models.dev modality data.
	switch {
	case s.hasLegacy("tts", "asr", "audio", "speech", "transcription", "voice"):
		return ModelCategoryAudio
	case s.hasLegacy("dall-e", "dalle", "flux", "stable-diffusion", "seedream", "wanx-image"):
		return ModelCategoryImage
	case s.hasLegacy("video", "sora", "veo", "kling", "seedance", "jimeng", "pixverse", "happyhorse"):
		return ModelCategoryVideo
	case s.hasLegacy("image"):
		// Generic image token, kept before the chat-name fallback so an
		// unsynced "gpt-image-1" is not swallowed by the "gpt" chat hint.
		return ModelCategoryImage
	case s.hasLegacy("code", "coding", "coder", "codestral", "starcoder", "copilot"):
		return ModelCategoryCode
	case s.hasLegacy("completion", "completions", "instruct"):
		return ModelCategoryCompletions
	case s.hasLegacy("chat", "gpt", "claude", "gemini", "llama", "qwen", "deepseek", "chatgpt"):
		return ModelCategoryChat
	case s.hasLegacy("text"):
		return ModelCategoryChat
	default:
		return ModelCategoryModel
	}
}

// redirectChannelSource is the minimal channel data needed to decide which
// upstream names a batch redirect replaces on the pricing plaza. Only these
// two columns are loaded, so channel credentials never enter the pricing path.
type redirectChannelSource struct {
	Models       string
	ModelMapping string
}

// redirectAliasView is the plaza-facing result of all operator-declared
// redirects. hiddenTargets are upstream model names replaced by a published
// request alias; targetByAlias lets that alias borrow the upstream model's
// product logo.
type redirectAliasView struct {
	hiddenTargets map[string]struct{}
	targetByAlias map[string]string
}

func (v redirectAliasView) hides(name string) bool {
	_, ok := v.hiddenTargets[name]
	return ok
}

// resolveRedirectAliasView derives the redirect view from channel mappings.
//
// A mapping entry counts only when the channel actually serves its alias and
// that alias is a pricing candidate. The upstream name may still linger in the
// channel's model list and in abilities (a batch redirect followed by a fresh
// "select all upstream models" re-adds it); that stale row must not surface on
// the plaza as a duplicate of the alias. Chains are followed to their tail
// exactly like the relay rewrites a request, and an alias resolving to two
// different tails is ignored: the view never guesses which product logo to
// copy or which upstream name to hide.
func resolveRedirectAliasView(
	channels []redirectChannelSource,
	candidates map[string]struct{},
) redirectAliasView {
	view := redirectAliasView{
		hiddenTargets: make(map[string]struct{}),
		targetByAlias: make(map[string]string),
	}
	if len(channels) == 0 || len(candidates) == 0 {
		return view
	}

	tailsByAlias := make(map[string]map[string]struct{})
	for _, ch := range channels {
		mappingJSON := strings.TrimSpace(ch.ModelMapping)
		if mappingJSON == "" || mappingJSON == "{}" {
			continue
		}
		var mapping map[string]string
		if err := common.UnmarshalJsonStr(mappingJSON, &mapping); err != nil || len(mapping) == 0 {
			continue
		}
		// Normalize once so chain walking uses the same trimmed names the
		// relay and the channel model list use.
		normalized := make(map[string]string, len(mapping))
		for from, to := range mapping {
			from, to = strings.TrimSpace(from), strings.TrimSpace(to)
			if from != "" && to != "" {
				normalized[from] = to
			}
		}
		exposed := make(map[string]struct{})
		for _, name := range strings.Split(ch.Models, ",") {
			if name = strings.TrimSpace(name); name != "" {
				exposed[name] = struct{}{}
			}
		}
		for alias := range normalized {
			if _, ok := exposed[alias]; !ok {
				continue
			}
			if _, ok := candidates[alias]; !ok {
				continue
			}
			tail, cyclic := followChannelModelMapping(normalized, alias)
			if cyclic || tail == "" || tail == alias {
				continue
			}
			tails := tailsByAlias[alias]
			if tails == nil {
				tails = make(map[string]struct{})
				tailsByAlias[alias] = tails
			}
			tails[tail] = struct{}{}
		}
	}
	for alias, tails := range tailsByAlias {
		if len(tails) != 1 {
			continue
		}
		for target := range tails {
			view.targetByAlias[alias] = target
			view.hiddenTargets[target] = struct{}{}
		}
	}
	// A tail that is itself a published alias stays visible: hiding it would
	// delete a model callers still address by that name.
	for alias := range view.targetByAlias {
		delete(view.hiddenTargets, alias)
	}
	return view
}

// resolvePricingIcon keeps the plaza's single logo rule: only a model's own
// product logo, never a vendor/company icon. A redirect alias has no catalogue
// entry of its own, so it borrows the upstream model's product logo when the
// alias itself has none.
func resolvePricingIcon(
	name string,
	meta *Model,
	metaMap map[string]*Model,
	aliasView redirectAliasView,
) string {
	// GLM models must expose the GLM product logo (ChatGLM / glm.svg) on every
	// model surface, never the Z.AI company mark or a stray wrong-brand icon.
	// Upstream metadata persists `ZAI.Avatar` on glm-5.1/5.2/5.3 and even
	// `Hunyuan.Color` on cmaas-glm-5.3; a stored icon is not authoritative here.
	// This mirrors the frontend's model-name override so the API payload and
	// every consumer agree, without rewriting persisted rows.
	if isGlmModelName(name) {
		return "ChatGLM"
	}
	// 历史同步把短品牌词 "yi" 当作子串，导致阿里百炼的通义/语音模型
	// （tongyi-*、sambert-zhiying）被错写成零一万物 Yi.* 图标并落库。
	// 前端 model-provider 已把这些名字归到 Qwen 家族；这里做同口径纠正，
	// 只改「名字明确属阿里系且存量图标恰为 Yi 变体」的记录，真正的 yi-*
	// 模型与人工设置的其它图标一律不动（与 GLM 按名覆盖同样的显示层纠正，
	// 不改写持久化的 models.icon）。
	if isAlibabaQwenFamilyModelName(name) && meta != nil && isYiIconKey(meta.Icon) {
		return "Qwen"
	}
	if meta != nil && meta.Icon != "" {
		return meta.Icon
	}
	if target, redirected := aliasView.targetByAlias[name]; redirected {
		if targetMeta := metaMap[target]; targetMeta != nil && targetMeta.Icon != "" {
			return targetMeta.Icon
		}
		if icon := defaultProductIconForModel(target); icon != "" {
			return icon
		}
	}
	if icon := defaultProductIconForModel(name); icon != "" {
		return icon
	}
	return ""
}

func updatePricing() {
	//modelRatios := common.GetModelRatios()
	enableAbilities, err := GetPricingAbilitiesWithChannels()
	if err != nil {
		common.SysLog(common.LogText("GetPricingAbilitiesWithChannels error: %v", err))
		return
	}
	// 预加载模型元数据与供应商一次，避免循环查询
	var allMeta []Model
	_ = DB.Find(&allMeta).Error
	names := make([]string, 0, len(enableAbilities))
	for _, ability := range enableAbilities {
		names = append(names, ability.Model)
	}
	metaMap := resolveModelMetadata(allMeta, names)

	// 预加载供应商
	var vendors []Vendor
	_ = DB.Find(&vendors).Error
	vendorMap := make(map[int]*Vendor)
	for i := range vendors {
		vendorMap[vendors[i].Id] = &vendors[i]
	}

	// 初始化默认供应商映射
	initDefaultVendorMapping(metaMap, vendorMap, enableAbilities)

	// 构建对前端友好的供应商列表
	vendorsList = make([]PricingVendor, 0, len(vendorMap))
	for _, v := range vendorMap {
		vendorsList = append(vendorsList, PricingVendor{
			ID:          v.Id,
			Name:        v.Name,
			Description: v.Description,
			Icon:        v.Icon,
		})
	}

	modelGroupsMap := make(map[string]*types.Set[string])
	modelChannelsMap := make(map[string]*types.Set[string])
	modelChannelIDsMap := make(map[string]*types.Set[int])
	channelTypeByName := make(map[string]int)
	// channelIDByName keeps the ID of the winning ability for each channel name
	// (same "smallest type wins" rule) so its branding can be attached below.
	channelIDByName := make(map[string]int)
	// 渠道筛选必须按 ID 暴露：同名渠道可以各自有独立的价格规则，按名称折叠
	// 会让最早的（可能是 needs_review / official_only）渠道遮蔽真正计费的渠道。
	type channelIdentity struct {
		name string
		typ  int
	}
	channelByID := make(map[int]channelIdentity)
	neededBrandingIDs := make(map[int]struct{})

	for _, ability := range enableAbilities {
		groups, ok := modelGroupsMap[ability.Model]
		if !ok {
			groups = types.NewSet[string]()
			modelGroupsMap[ability.Model] = groups
		}
		groups.Add(ability.Group)

		channelName := strings.TrimSpace(ability.ChannelName)
		if channelName == "" || ability.ChannelStatus != common.ChannelStatusEnabled {
			continue
		}
		channels, ok := modelChannelsMap[ability.Model]
		if !ok {
			channels = types.NewSet[string]()
			modelChannelsMap[ability.Model] = channels
		}
		channels.Add(channelName)
		channelIDs, ok := modelChannelIDsMap[ability.Model]
		if !ok {
			channelIDs = types.NewSet[int]()
			modelChannelIDsMap[ability.Model] = channelIDs
		}
		channelIDs.Add(ability.ChannelId)
		if existing, ok := channelTypeByName[channelName]; !ok || ability.ChannelType < existing {
			channelTypeByName[channelName] = ability.ChannelType
			channelIDByName[channelName] = ability.ChannelId
		}
		if existing, ok := channelByID[ability.ChannelId]; !ok || ability.ChannelType < existing.typ {
			channelByID[ability.ChannelId] = channelIdentity{
				name: channelName,
				typ:  ability.ChannelType,
			}
		}
		neededBrandingIDs[ability.ChannelId] = struct{}{}
	}
	// Annotation filtering must be able to resolve a surviving channel ID back
	// to its exact display name. Channels / ChannelIDs are independent sorted
	// sets, and a model may have no price row at all, so neither positional
	// matching nor the price maps can serve as the authoritative binding.
	channelNamesByID := make(map[int]string, len(channelByID))
	for id, identity := range channelByID {
		channelNamesByID[id] = identity.name
	}
	// Only an explicit branding whitelist reaches the public pricing API;
	// the raw channel settings (credentials, plugin config) are never exposed.
	channelBrandings := loadPricingChannelBrandings(neededBrandingIDs)

	pricingChannelsList = make([]PricingChannel, 0, len(channelByID))
	channelIDs := make([]int, 0, len(channelByID))
	for id := range channelByID {
		channelIDs = append(channelIDs, id)
	}
	// Stable order: display name first, then ID so same-named channels never
	// swap positions between cache rebuilds.
	slices.SortFunc(channelIDs, func(a, b int) int {
		if channelByID[a].name != channelByID[b].name {
			return strings.Compare(channelByID[a].name, channelByID[b].name)
		}
		return a - b
	})
	for _, id := range channelIDs {
		identity := channelByID[id]
		item := PricingChannel{ID: id, Name: identity.name, Type: identity.typ}
		// Branding keeps the historical "smallest type wins" rule for a shared
		// display name; a losing same-name channel must not borrow its logo.
		if id == channelIDByName[identity.name] {
			if branding := channelBrandings[id]; branding != nil {
				item.DisplayName = branding.DisplayName
				item.Logo = branding.Logo
				item.LogoDark = branding.LogoDark
			}
		}
		pricingChannelsList = append(pricingChannelsList, item)
	}

	// A batch redirect publishes request aliases instead of the raw upstream
	// names. Resolve that view once against the same candidate set the plaza is
	// built from, so the upstream names disappear and their product logos move
	// to the aliases that replaced them.
	candidates := make(map[string]struct{}, len(modelGroupsMap))
	for name := range modelGroupsMap {
		candidates[name] = struct{}{}
	}
	var redirectChannels []redirectChannelSource
	if err := DB.Table("channels").
		Select("models", "model_mapping").
		Where("status = ?", common.ChannelStatusEnabled).
		Find(&redirectChannels).Error; err != nil {
		common.SysLog(common.LogText("load redirect channels for pricing error: %v", err))
	}
	aliasView := resolveRedirectAliasView(redirectChannels, candidates)

	//这里使用切片而不是Set，因为一个模型可能支持多个端点类型，并且第一个端点是优先使用端点
	modelSupportEndpointsStr := make(map[string][]string)
	advancedCustomConfigs := loadPricingAdvancedCustomConfigs(enableAbilities)

	// 先根据已有能力填充原生端点
	for _, ability := range enableAbilities {
		endpoints := modelSupportEndpointsStr[ability.Model]
		channelTypes := getPricingEndpointTypesForAbility(ability, advancedCustomConfigs)
		for _, channelType := range channelTypes {
			if !common.StringsContains(endpoints, string(channelType)) {
				endpoints = append(endpoints, string(channelType))
			}
		}
		modelSupportEndpointsStr[ability.Model] = endpoints
	}

	// 再补充模型自定义端点：若配置有效则追加到已有推断，不再裁剪渠道真实能力
	for modelName, meta := range metaMap {
		if strings.TrimSpace(meta.Endpoints) == "" {
			continue
		}
		var raw map[string]any
		if err := common.Unmarshal([]byte(meta.Endpoints), &raw); err == nil {
			endpoints := modelSupportEndpointsStr[modelName]
			for k, v := range raw {
				switch v.(type) {
				case string, map[string]any:
					endpoints = appendPricingEndpoint(endpoints, k)
				}
			}
			if len(endpoints) > 0 {
				modelSupportEndpointsStr[modelName] = endpoints
			}
		}
	}

	modelSupportEndpointTypes = make(map[string][]constant.EndpointType)
	for model, endpoints := range modelSupportEndpointsStr {
		supportedEndpoints := make([]constant.EndpointType, 0)
		for _, endpointStr := range endpoints {
			endpointType := constant.EndpointType(endpointStr)
			supportedEndpoints = append(supportedEndpoints, endpointType)
		}
		modelSupportEndpointTypes[model] = supportedEndpoints
	}

	// 构建全局 supportedEndpointMap（默认 + 自定义覆盖）
	supportedEndpointMap = make(map[string]common.EndpointInfo)
	// 1. 默认端点
	for _, endpoints := range modelSupportEndpointTypes {
		for _, et := range endpoints {
			if info, ok := common.GetDefaultEndpointInfo(et); ok {
				if _, exists := supportedEndpointMap[string(et)]; !exists {
					supportedEndpointMap[string(et)] = info
				}
			}
		}
	}
	// 2. 自定义端点（models 表）覆盖默认
	for _, meta := range metaMap {
		if strings.TrimSpace(meta.Endpoints) == "" {
			continue
		}
		var raw map[string]any
		if err := common.Unmarshal([]byte(meta.Endpoints), &raw); err == nil {
			for k, v := range raw {
				switch val := v.(type) {
				case string:
					supportedEndpointMap[k] = common.EndpointInfo{Path: val, Method: "POST"}
				case map[string]any:
					ep := common.EndpointInfo{Method: "POST"}
					if p, ok := val["path"].(string); ok {
						ep.Path = p
					}
					if m, ok := val["method"].(string); ok {
						ep.Method = strings.ToUpper(m)
					}
					supportedEndpointMap[k] = ep
				default:
					// ignore unsupported types
				}
			}
		}
	}

	channelPrices, channelPricesByChannel, channelPricesByChannelID, channelPricesByIdentity := loadChannelInternalPrices(enableAbilities)
	pricingMap = make([]Pricing, 0)
	pluginGeneration := jsplugin.DefaultRegistry.Generation()
	for model, groups := range modelGroupsMap {
		pricing := Pricing{
			ModelName:              model,
			EnableGroup:            groups.Items(),
			SupportedEndpointTypes: modelSupportEndpointTypes[model],
			HiddenByRedirect:       aliasView.hides(model),
			ChannelNamesByID:       channelNamesByID,
		}
		if channelSet, ok := modelChannelsMap[model]; ok {
			channels := channelSet.Items()
			slices.Sort(channels)
			pricing.Channels = channels
		}
		if channelIDSet, ok := modelChannelIDsMap[model]; ok {
			ids := channelIDSet.Items()
			slices.Sort(ids)
			pricing.ChannelIDs = ids
		}

		// 补充模型元数据（描述、标签、供应商、状态）
		if meta, ok := metaMap[model]; ok {
			// 若模型被禁用(status!=1)，则直接跳过，不返回给前端
			if meta.Status != 1 {
				continue
			}
			pricing.Description = meta.Description
			// 多语副本必须随定价一起下发：前端靠它在切换界面语言时本地重绘，
			// 拿不到就只能一直显示 Description 这一种语言。
			//
			// 这里刻意复制一份而不是直接引用：pricingMap 是跨请求共享的缓存，
			// 共享 meta.Descriptions 会让任何下游（如 controller 的按语言解析）
			// 的原地修改污染缓存里的其他语种。
			if len(meta.Descriptions) > 0 {
				pricing.Descriptions = make(map[string]string, len(meta.Descriptions))
				maps.Copy(pricing.Descriptions, meta.Descriptions)
			}
			pricing.Tags = canonicalModelTag(model, meta, modelSupportEndpointTypes[model])
			pricing.Category = canonicalModelCategory(model, meta, modelSupportEndpointTypes[model])
			pricing.VendorID = meta.VendorID
			// 目录规格直接下发给定价页。这些字段由「同步资料」从 models.dev 与
			// basellm 双源合并写入 models 表，未同步时为 0 / 空，前端据此隐藏对应格子。
			//
			// 模态在库里是逗号分隔串，这里拆成数组再下发：前端要做成标签列表，
			// 让它对字符串再 split 一次等于把解析责任推给两端，格式一改就两边不同步。
			pricing.ContextLength = meta.ContextLength
			pricing.MaxOutputTokens = meta.MaxOutputTokens
			pricing.KnowledgeCutoff = meta.KnowledgeCutoff
			pricing.ReleaseDate = meta.ReleaseDate
			pricing.InputModalities = splitCatalogModalities(meta.InputModalities)
			pricing.OutputModalities = splitCatalogModalities(meta.OutputModalities)
			// logo 只取产品图：自己的优先，重定向别名没有自己的图标时
			// 继承上游原名的产品 logo，最后才按名字归因；绝不用公司 logo。
			pricing.Icon = resolvePricingIcon(model, meta, metaMap, aliasView)
		} else {
			pricing.Tags = canonicalModelTag(model, nil, modelSupportEndpointTypes[model])
			pricing.Category = canonicalModelCategory(model, nil, modelSupportEndpointTypes[model])
			pricing.Icon = resolvePricingIcon(model, nil, metaMap, aliasView)
		}
		modelPrice, findPrice := ratio_setting.GetModelPrice(model, false)
		if findPrice {
			pricing.ModelPrice = modelPrice
			pricing.QuotaType = 1
		} else {
			modelRatio, _, _ := ratio_setting.GetModelRatio(model)
			pricing.ModelRatio = modelRatio
			pricing.CompletionRatio = ratio_setting.GetCompletionRatio(model)
			pricing.QuotaType = 0
		}
		if cacheRatio, ok := ratio_setting.GetCacheRatio(model); ok {
			pricing.CacheRatio = &cacheRatio
		}
		if createCacheRatio, ok := ratio_setting.GetCreateCacheRatio(model); ok {
			pricing.CreateCacheRatio = &createCacheRatio
		}
		if imageRatio, ok := ratio_setting.GetImageRatio(model); ok {
			pricing.ImageRatio = &imageRatio
		}
		channelPriceApplied := false
		if channelPrice, ok := channelPrices[model]; ok {
			channelPriceApplied = applyChannelPriceDisplay(&pricing, channelPriceDisplayView(channelPrice.channelName, channelPrice))
		}
		if perChannel := channelPricesByChannel[model]; len(perChannel) > 0 {
			entries := make(map[string]PricingChannelPrice, len(perChannel))
			for name, candidate := range perChannel {
				entries[name] = channelPriceDisplayView(name, candidate)
			}
			pricing.ChannelPrices = entries
		}
		// Stable-identity view: prefer this in the plaza. The name-keyed map above
		// stays on the wire only for clients that have not migrated yet.
		if perChannelID := channelPricesByChannelID[model]; len(perChannelID) > 0 {
			pricing.ChannelPricesByID = buildChannelPricesByID(perChannelID)
		}
		if perIdentity := channelPricesByIdentity[model]; len(perIdentity) > 0 {
			pricing.ChannelPricesByIdentity = buildChannelPricesByIdentity(perIdentity)
		}
		if ratio_setting.ContainsAudioRatio(model) {
			audioRatio := ratio_setting.GetAudioRatio(model)
			pricing.AudioRatio = &audioRatio
		}
		if ratio_setting.ContainsAudioCompletionRatio(model) {
			audioCompletionRatio := ratio_setting.GetAudioCompletionRatio(model)
			pricing.AudioCompletionRatio = &audioCompletionRatio
		}
		if channelPrice, ok := channelPrices[model]; ok {
			if channelPrice.audioRatio > 0 {
				audioRatio := channelPrice.audioRatio
				pricing.AudioRatio = &audioRatio
			}
			if channelPrice.audioCompletion > 0 {
				audioCompletion := channelPrice.audioCompletion
				pricing.AudioCompletionRatio = &audioCompletion
			}
		}
		if !channelPriceApplied {
			if billingMode := billing_setting.GetBillingMode(model); billingMode == "tiered_expr" {
				if expr, ok := billing_setting.GetBillingExpr(model); ok && strings.TrimSpace(expr) != "" {
					pricing.BillingMode = billingMode
					pricing.BillingExpr = expr
				}
			} else if target, resolved := ResolveTaskModelAlias(pluginGeneration, model); resolved && target.Declared != "" {
				if tailMode := billing_setting.GetBillingMode(target.Declared); tailMode == "tiered_expr" {
					if expr, ok := billing_setting.GetBillingExpr(target.Declared); ok && strings.TrimSpace(expr) != "" {
						pricing.BillingMode = tailMode
						pricing.BillingExpr = expr
					}
				}
			}
		}
		usageModel := model
		plugin, ok := pluginGeneration.GetByModel(model)
		if !ok {
			if target, resolved := ResolveTaskModelAlias(pluginGeneration, model); resolved {
				plugin, ok = pluginGeneration.Get(target.PluginKey)
				usageModel = target.Declared
			}
		}
		if ok && plugin != nil {
			usageSchema, usageExamples := plugin.Meta.UsageForModel(usageModel)
			pricing.BillingUsageSchema = jsplugin.CloneUsageSchema(usageSchema)
			pricing.BillingUsageExamples = jsplugin.CloneUsageExamples(usageExamples)
		}
		providers := pluginGeneration.PluginsByModel(model)
		hasProviderOverride := false
		for _, provider := range providers {
			if _, configured := billing_setting.GetPluginBillingExpr(provider.Meta.Key, model); configured {
				hasProviderOverride = true
				break
			}
		}
		if !channelPriceApplied && (hasProviderOverride || (len(providers) >= 2 && pricing.BillingMode == billing_setting.BillingModeTieredExpr)) {
			for _, provider := range providers {
				schema, examples := provider.Meta.UsageForModel(model)
				if schema == nil {
					schema = map[string]jsplugin.UsageFieldSchema{}
				}
				expression, hasExpression := billing_setting.ResolveTaskBillingExpr(provider.Meta.Key, model, "")
				mode := billing_setting.BillingModeRatio
				if hasExpression || billing_setting.GetBillingMode(model) == billing_setting.BillingModeTieredExpr {
					mode = billing_setting.BillingModeTieredExpr
				}
				if mode == billing_setting.BillingModeTieredExpr && !billing_setting.TaskExprCompatible(expression, schema) {
					expression = ""
				}
				pricing.BillingPluginVariants = append(pricing.BillingPluginVariants, PricingPluginVariant{
					PluginKey: provider.Meta.Key, PluginName: provider.Meta.Name, Icon: provider.Meta.Icon,
					BillingExpr: expression, BillingMode: mode,
					BillingUsageSchema: jsplugin.CloneUsageSchema(schema), BillingUsageExamples: jsplugin.CloneUsageExamples(examples),
				})
			}
		}
		// 卡片计费种类：供定价页卡片区分计费形态（如「按 token 计费的图像
		// 模型」与「按 token 计费的文本模型」）。纯展示元数据，由真实字段与
		// AST 结构事实判定，不参与任何金额计算。
		pricing.CardBillingKind = string(ClassifyCardBillingKindOfPricing(pricing))
		pricingMap = append(pricingMap, pricing)
	}

	// 防止大更新后数据不通用
	if len(pricingMap) > 0 {
		pricingMap[0].PricingVersion = "5a90f2b86c08bd983a9a2e6d66c255f4eaef9c4bc934386d2b6ae84ef0ff1f1f"
	}

	// 刷新缓存映射，供高并发快速查询
	modelEnableGroupsLock.Lock()
	modelEnableGroups = make(map[string][]string)
	modelQuotaTypeMap = make(map[string]int)
	for _, p := range pricingMap {
		modelEnableGroups[p.ModelName] = p.EnableGroup
		modelQuotaTypeMap[p.ModelName] = p.QuotaType
	}
	modelEnableGroupsLock.Unlock()

	lastGetPricingTime = time.Now()
}

// GetSupportedEndpointMap 返回全局端点到路径的映射
func GetSupportedEndpointMap() map[string]common.EndpointInfo {
	return supportedEndpointMap
}
