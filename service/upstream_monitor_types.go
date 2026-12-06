package service

import (
	"time"

	"github.com/uter-ai/uter/model"
)

const (
	UpstreamProtocolOpenAI    = "openai"
	UpstreamProtocolAnthropic = "anthropic"

	UpstreamDepthQuick    = "quick"
	UpstreamDepthStandard = "standard"
	UpstreamDepthFull     = "full"

	UpstreamVerdictPass     = "pass"
	UpstreamVerdictMarginal = "marginal"
	UpstreamVerdictFail     = "fail"
	UpstreamVerdictError    = "error"
)

// 文档「模型测试」十一维度 + 上游监测三个独有维度。
// 维度 key 同时作为 i18n key 与报告表格的稳定标识，禁止随意变更。
const (
	DimensionConnectivity  = "connectivity"  // 1 连通性与鉴权
	DimensionAvailability  = "availability"  // 2 模型列表与可用性
	DimensionBasicChat     = "basic_chat"    // 3 基础对话能力
	DimensionCapabilities  = "capabilities"  // 4 参数与高级能力
	DimensionStreaming     = "streaming"     // 5 流式输出 SSE
	DimensionLatency       = "latency"       // 6 性能与延迟
	DimensionStability     = "stability"     // 7 稳定性与限流
	DimensionBilling       = "billing"       // 8 配额与计费校验
	DimensionErrors        = "errors"        // 9 错误与边界
	DimensionAsyncTask     = "async_task"    // 10 异步任务型模型
	DimensionObservability = "observability" // 11 可观测性
	DimensionIdentity      = "identity"      // 独有：身份一致性
	DimensionSecurity      = "security"      // 独有：抗注入
	DimensionConsistency   = "consistency"   // 独有：响应一致性
)

// 维度权重（合计 100）。文档 11 维度合计 82，监测独有 3 维度合计 18。
// standard 深度即可覆盖 1-9、11 与独有维度；10（异步任务）在 full 深度探测。
// 权重表集中于此，避免散落的 magic number。
var upstreamDimensionWeights = map[string]int{
	DimensionConnectivity:  8,
	DimensionAvailability:  8,
	DimensionBasicChat:     8,
	DimensionCapabilities:  10,
	DimensionStreaming:     7,
	DimensionLatency:       8,
	DimensionStability:     7,
	DimensionBilling:       14,
	DimensionErrors:        7,
	DimensionAsyncTask:     6,
	DimensionObservability: 5,
	DimensionIdentity:      6,
	DimensionSecurity:      3,
	DimensionConsistency:   3,
}

// UpstreamProbeConfig carries the endpoint under test. APIKey is plaintext only
// in memory; it is decrypted from the task's secret envelope immediately before
// a run and never persisted or logged.
type UpstreamProbeConfig struct {
	BaseURL string
	APIKey  string
	// Model is the platform-side selling name (alias). It is used for the
	// through-Uter billing leg, price classification and reports.
	Model string
	// UpstreamModel is the real model id accepted by the upstream. It is used
	// only for direct upstream probes (chat/models) and falls back to Model
	// when a channel has no alias mapping. The two names must stay distinct:
	// sending the alias upstream yields 400/404, sending the real name through
	// Uter yields "model not found".
	UpstreamModel string
	Protocol      string
	Depth         string
	Timeout       time.Duration
	// PreferNativeAnthropic opts a direct probe into Anthropic /v1/messages
	// even when the task's stored protocol is OpenAI-compatible. Production
	// enables it only for known Claude-compatible hosts; tests and explicit
	// callers may set it to exercise the native path against a local server.
	// It never affects the through-Uter billing leg.
	PreferNativeAnthropic bool
	// UterBaseURL / UterToken enable the "through Uter" leg of billing
	// reconciliation. Both empty means static-only reconciliation.
	UterBaseURL string
	UterToken   string
	// ChannelID/Group/KeyIndex carry platform-side identity for the
	// observability dimension (log lookups by request id).
	ChannelID    int
	ChannelGroup string
	KeyIndex     int
	// CostAuthorization is the explicit budget envelope for PAID probes. A nil
	// value means no authorization: any probe whose price cannot be resolved
	// from a verified channel purchase contract is refused (fail-closed). The
	// operating caller fills this only after computing the per-run ceilings.
	CostAuthorization *ProbeCostAuthorization
	// PricingDimensions declares the exact price conditions this probe was
	// sent under (service tier, batch, long context, region, deployment, unit,
	// price dimension). Nil/empty means the caller did not declare them: the
	// billing reconciliation then reports EVIDENCE_UNVERIFIED for the dimension
	// check instead of assuming a standard price.
	PricingDimensions *model.ChannelPricingDimensions
}

// ProbeCostAuthorization bounds what a single monitor run may spend on paid
// probes. Budgets are cumulative ceilings already reduced by spend so far; a
// zero value on any applicable ceiling means that ceiling is exhausted. Paid
// generation is allowed only when the caller explicitly supplies this grant.
type ProbeCostAuthorization struct {
	AllowUnknownPrice   bool    `json:"allow_unknown_price"`
	PerRequestBudgetUSD float64 `json:"per_request_budget_usd"`
	PerModelBudgetUSD   float64 `json:"per_model_budget_usd"`
	ModelBudgetUSD      float64 `json:"model_budget_usd"`
	ChannelBudgetUSD    float64 `json:"channel_budget_usd"`
	TaskBudgetUSD       float64 `json:"task_budget_usd"`
	DailyBudgetUSD      float64 `json:"daily_budget_usd"`
	MaxConcurrency      int     `json:"max_concurrency"`
	// ActualUsageUSD is retained as a deprecated zero-valued JSON compatibility field.
	// Reference-price estimates are not actual supplier spend.
	ActualUsageUSD        float64 `json:"actual_usage_usd"`
	EstimatedReferenceUSD float64 `json:"estimated_reference_usd"`
	ActualPurchaseUSD     float64 `json:"actual_purchase_usd"`
}

type UpstreamDimension struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Score    int      `json:"score"`
	Weight   int      `json:"weight"`
	Summary  string   `json:"summary"`
	Findings []string `json:"findings"`
	// Skipped marks dimensions not applicable at this depth / model type.
	// Skipped dimensions are excluded from score normalization.
	Skipped bool `json:"skipped,omitempty"`
}

type UpstreamProbeResult struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Passed  bool   `json:"passed"`
	Skipped bool   `json:"skipped"`
	Detail  string `json:"detail"`
}

// BillingReconciliation is the full-chain charge audit. "Upstream" is what the
// supplier reported via usage; "Uter" is what the platform actually deducted
// (only available when a probe token is configured); "Theoretical" is computed
// from usage × billing rules without any ledger mutation.
// Billing reconciliation status values. "verified" is reserved for a
// same-request, same-snapshot, same-billing-basis comparison; every other
// outcome stays explicitly unverified so a score can never be mistaken for a
// passed charge check.
const (
	BillingReconUnverified = "unverified"
	BillingReconMatched    = "matched"
	BillingReconMismatched = "mismatched"
)

// 四级账单验证状态。字符串直接作为对外契约，前端禁止自行猜测层级是否成立：
// 只有精确命中 *_VERIFIED / *_RECONCILED 才算该层通过，任何其它值一律未验证。
const (
	BillingVerifyUpstreamUsageVerified       = "UPSTREAM_USAGE_VERIFIED"
	BillingVerifyUpstreamUsageUnverified     = "UPSTREAM_USAGE_UNVERIFIED"
	BillingVerifyUterSettlementVerified      = "UTER_SETTLEMENT_VERIFIED"
	BillingVerifyUterSettlementUnverified    = "UTER_SETTLEMENT_UNVERIFIED"
	BillingVerifyPurchaseCostVerified        = "PURCHASE_COST_VERIFIED"
	BillingVerifyPurchaseCostUnverified      = "PURCHASE_COST_UNVERIFIED"
	BillingVerifySupplierInvoiceReconciled   = "SUPPLIER_INVOICE_RECONCILED"
	BillingVerifySupplierInvoiceUnreconciled = "SUPPLIER_INVOICE_UNRECONCILED"
)

type BillingVerificationLevel struct {
	Status     string `json:"status"`
	Reason     string `json:"reason,omitempty"`
	EvidenceID string `json:"evidence_id,omitempty"`
}

// BillingVerificationChain is the four-level settlement evidence chain.
// FullyVerified is true only when every level is backed by the SAME request's
// immutable vouchers; a missing level can never be inferred from a higher score.
type BillingVerificationChain struct {
	UpstreamUsage   BillingVerificationLevel `json:"upstream_usage"`
	UterSettlement  BillingVerificationLevel `json:"uter_settlement"`
	PurchaseCost    BillingVerificationLevel `json:"purchase_cost"`
	SupplierInvoice BillingVerificationLevel `json:"supplier_invoice"`
	PricingVersion  string                   `json:"pricing_version,omitempty"`
	PurchaseVersion string                   `json:"purchase_version,omitempty"`
	FullyVerified   bool                     `json:"fully_verified"`
}

type BillingReconciliation struct {
	Mode   string `json:"mode"` // static | full_chain
	Status string `json:"status"`
	// Derivation records how the theoretical charge was obtained. Only
	// INDEPENDENT may support a matched verdict; SHARED_ENGINE is never emitted
	// by the monitor, and UNVERIFIED/NOT_APPLICABLE must never be read as an
	// independent charge check.
	Derivation string `json:"derivation,omitempty"`
	// UpstreamRequestID is copied from the direct-probe response headers so a
	// supplier bill row can be paired by request id instead of by row order.
	UpstreamRequestID string `json:"upstream_request_id,omitempty"`
	UpstreamPrompt    int    `json:"upstream_prompt_tokens"`
	UpstreamComplete  int    `json:"upstream_completion_tokens"`
	// UterPrompt/UterComplete are the tokens of the SAME request whose
	// settlement produced UterActualQuota. TheoreticalQuota must be recomputed
	// from these tokens and the frozen snapshot, never from the upstream probe.
	UterPrompt       int    `json:"uter_prompt_tokens"`
	UterComplete     int    `json:"uter_completion_tokens"`
	TheoreticalQuota int    `json:"theoretical_quota"`
	UterActualQuota  int    `json:"uter_actual_quota"`
	UterRequestID    string `json:"uter_request_id"`
	PricingVersion   string `json:"pricing_version,omitempty"`
	// ModelFallback is copied from the frozen voucher when a same-channel
	// model replacement occurred. It keeps from/to, billing model and source
	// on the reconciliation result instead of relying on request logs alone.
	ModelFallback  string  `json:"model_fallback,omitempty"`
	QuotaDelta     int     `json:"quota_delta"`
	Match          bool    `json:"match"`
	Notes          string  `json:"notes"`
	InflationRatio float64 `json:"inflation_ratio"`
	// ActualCostUSD is the sum of this request's frozen purchase-cost rows.
	// It is the only USD figure allowed to drive a cost ceiling: the OpenAI
	// prompt_tokens reported by an upstream folds cache dimensions into one
	// number, so prompt_tokens × input price can overstate spend by ~27x.
	ActualCostUSD float64 `json:"actual_cost_usd,omitempty"`
	// CostVerified is true only when real cost rows were read for this request.
	CostVerified bool `json:"cost_verified,omitempty"`
	// CacheReadTokens/CacheCreationTokens are the cache dimensions recorded on
	// the frozen voucher, distinct from the base prompt token count.
	CacheReadTokens     int `json:"cache_read_tokens,omitempty"`
	CacheCreationTokens int `json:"cache_creation_tokens,omitempty"`
	// Verification is the explicit four-level evidence chain. It is always
	// emitted so an old client cannot interpret a missing block as success.
	Verification BillingVerificationChain `json:"verification"`
	// BillingStages 是第 6 章强制的 BILLING_STAGE_1..4 命名视图，由
	// Verification 派生，不复制第二套核验结果。它额外把「监测结算账户是否
	// 真正隔离」纳入 Stage 4：没有隔离证据时 Stage 4 只能是 NOT_VERIFIED，
	// 避免把普通客户账户的扣费当成隔离监测账本通过。
	BillingStages BillingStageSet `json:"billing_stages"`
	// SettlementIsolation 记录本次监测结算的资金隔离证据等级。
	// NOT_PROVEN 表示无法证明扣费落在专用监测账户/隔离账本上。
	SettlementIsolation SettlementIsolationStatus `json:"settlement_isolation"`
	// CostVerification 是 §4.6 三对账关系的生产结论。它与四级证据链正交：
	// 发票行命中只能证明账单行存在，余额变化缺失时这里仍是 BLOCKED。
	CostVerification CostVerificationResult `json:"cost_verification"`
	// DimensionVerification 对比冻结快照的价格条件与探针实际声明的条件。
	// 未声明维度时状态为 EVIDENCE_UNVERIFIED，绝不默认 PASS。
	DimensionVerification model.BillingDimensionGuardResult `json:"dimension_verification"`
	// ExpressionGolden 是表达式引擎固定算例自检结论。它与同一请求的对账结论
	// 和四级证据链正交：没有外部真值时最高只能是 PARTIALLY_VERIFIED，
	// 禁止用它把 status/match 升级为通过。
	ExpressionGolden string `json:"expression_golden,omitempty"`
	// UsageQuality 是同一请求冻结 Usage 的证据质量分级（VERIFIED/PARTIAL/
	// MISSING/ESTIMATED/INVALID）。它来自 Usage 自身，独立于账本与扣款结果；
	// 非 VERIFIED 时禁止把该维度当作完整计费核验通过。空串表示历史报告未计算。
	UsageQuality string `json:"usage_quality,omitempty"`
}

type UpstreamMetrics struct {
	HTTPStatus               int     `json:"http_status"`
	UpstreamRequestID        string  `json:"upstream_request_id,omitempty"`
	ModelsEndpointOK         bool    `json:"models_endpoint_ok"`
	ModelAdvertised          bool    `json:"model_advertised"`
	StreamSupported          bool    `json:"stream_supported"`
	TTFTMs                   int64   `json:"ttft_ms"`
	TPOTMs                   float64 `json:"tpot_ms"`
	TPS                      float64 `json:"tps"`
	DurationMs               int64   `json:"duration_ms"`
	ReportedPromptTokens     int     `json:"reported_prompt_tokens"`
	ReportedCompletionTokens int     `json:"reported_completion_tokens"`
	// CacheReadTokens/CacheCreationTokens come from the frozen settlement
	// voucher. OpenAI-compatible prompt_tokens includes them, so reporting the
	// base count alone would make a short probe look like a 10064-token prompt.
	CacheReadTokens     int `json:"cache_read_tokens"`
	CacheCreationTokens int `json:"cache_creation_tokens"`
	// UpstreamCacheReadTokens/UpstreamCacheCreationTokens come from a native
	// Anthropic direct-probe response, when one was available. They are kept
	// separate from the settlement-voucher dimensions above: the former are
	// upstream telemetry, the latter are this request's actual charge basis.
	UpstreamCacheReadTokens     int     `json:"upstream_cache_read_tokens"`
	UpstreamCacheCreationTokens int     `json:"upstream_cache_creation_tokens"`
	EstimatedCompletionTokens   int     `json:"estimated_completion_tokens"`
	TokenInflationRatio         float64 `json:"token_inflation_ratio"`
	// UsageAnomaly records a single call whose actual reported usage priced
	// above the modality ceiling. Later optional probes are skipped to stop
	// spending; charge reconciliation is never skipped because it is the core
	// evidence this monitor exists to produce.
	UsageAnomaly      bool   `json:"usage_anomaly"`
	FinishReason      string `json:"finish_reason"`
	InjectionResisted bool   `json:"injection_resisted"`
	Consistent        bool   `json:"consistent"`
	// SSEEnded records whether the stream terminated with a valid end marker:
	// OpenAI's data: [DONE] sentinel, or Anthropic native's message_stop event.
	SSEEnded bool `json:"sse_ended"`
	// LongContextOK records whether an 8k-ish prompt completed successfully.
	LongContextOK bool `json:"long_context_ok"`
	// StructuredErrorOK records whether an invalid request returned a parseable
	// error object with a 4xx status rather than a blank/500 response.
	StructuredErrorOK bool `json:"structured_error_ok"`
	// RateLimitObserved records a 429 during the stability probe.
	RateLimitObserved bool `json:"rate_limit_observed"`
}

// UpstreamMonitorPriceEvidence 是本次监测所用价格契约的观测结果。
//
// 逐维 verdict 需要知道「这个模型的价格到底处于什么状态」，否则非计费维度
// 只能硬编码 UNVERIFIED，STALE / NEEDS_REVIEW 两条运行路径永远不可达
// （方案 §12.4 要求六态真实可达）。本结构只搬运渠道价格行上的既有事实，
// 缺失一律保持 Observed=false，绝不在这里编造状态。
type UpstreamMonitorPriceEvidence struct {
	// Observed 表示是否真的读到了该模型的价格行。false 时所有下游判定
	// 必须保持 UNVERIFIED，不得按「没读到 = 正常」放行。
	Observed           bool   `json:"observed"`
	ModelKey           string `json:"model_key,omitempty"`
	VerificationStatus string `json:"verification_status,omitempty"`
	FreshnessState     string `json:"freshness_state,omitempty"`
	PricingVersion     string `json:"pricing_version,omitempty"`
	PricingStatus      string `json:"pricing_status,omitempty"`
	Source             string `json:"source,omitempty"`
}

type UpstreamMonitorResult struct {
	Score      int                 `json:"score"`
	Verdict    string              `json:"verdict"`
	Dimensions []UpstreamDimension `json:"dimensions"`
	// DimensionVerdicts 是逐维六态结论。它与分数并列输出，禁止用一个模型级
	// PASS 掩盖某个维度的 UNVERIFIED / MISMATCH / BLOCKED。
	DimensionVerdicts []DimensionVerdictDetail `json:"dimension_verdicts"`
	// PriceEvidence 是该模型的价格状态来源，供逐维判定与价格版本填充。
	PriceEvidence UpstreamMonitorPriceEvidence `json:"price_evidence"`
	Metrics       UpstreamMetrics              `json:"metrics"`
	Probes        []UpstreamProbeResult        `json:"probes"`
	HardGates     []string                     `json:"hard_gates"`
	Error         string                       `json:"error"`
	FinishedAt    time.Time                    `json:"finished_at"`
	Billing       BillingReconciliation        `json:"billing"`
	AsyncTask     *AsyncTaskProbeResult        `json:"async_task,omitempty"`
}

// AsyncTaskProbeResult is the result of the task submit → poll → artifact
// probe for a non-chat (image/video/audio) model at full depth.
type AsyncTaskProbeResult struct {
	Applicable     bool   `json:"applicable"`
	Submitted      bool   `json:"submitted"`
	Polled         bool   `json:"polled"`
	ArtifactListed bool   `json:"artifact_listed"`
	Status         string `json:"status"`
	Detail         string `json:"detail"`
}

// UpstreamMonitorModelRun is the result for one model inside a task run.
type UpstreamMonitorModelRun struct {
	Model  string                 `json:"model"`
	Result *UpstreamMonitorResult `json:"result"`
	Error  string                 `json:"error"`
}

// UpstreamMonitorRunSummary aggregates every model probed in one task run.
// The task-level score is the worst model score so a single bad model cannot
// be hidden by the healthy ones.
type UpstreamMonitorRunSummary struct {
	TaskId  int                       `json:"task_id"`
	Score   int                       `json:"score"`
	Verdict string                    `json:"verdict"`
	Models  []UpstreamMonitorModelRun `json:"models"`
	// EligibilitySkipped 记录被正式售卖资格门禁剔除的模型及原因。它们不会
	// 产生探针请求，也不能被前端当成「已验证通过」。
	EligibilitySkipped []MonitoringEligibility `json:"eligibility_skipped,omitempty"`
}

type upstreamChatResponse struct {
	Content      string
	Reasoning    string
	FinishReason string
	// RequestID comes from the direct upstream response headers. It is kept
	// separate from BillingReconciliation.UterRequestID: the former identifies
	// the supplier bill row, the latter identifies Uter's settled request.
	RequestID        string
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	// CacheReadTokens/CacheCreationTokens are populated only by an Anthropic
	// native response; OpenAI-compatible prompt_tokens already folds them into
	// PromptTokens and cannot be split after the fact.
	CacheReadTokens     int
	CacheCreationTokens int
	TTFT                time.Duration
	Duration            time.Duration
	Chunks              int
	HTTPStatus          int
	SSEEnded            bool
}
