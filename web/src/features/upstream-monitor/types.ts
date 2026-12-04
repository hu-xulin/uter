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
export type UpstreamProtocol = 'openai' | 'anthropic'
export type UpstreamDepth = 'quick' | 'standard' | 'full'
export type UpstreamVerdict = 'pass' | 'marginal' | 'fail' | 'error' | 'unknown'

export type UpstreamMonitorTask = {
  id: number
  name: string
  channel_id: number
  channel_name: string
  channel_group: string
  channel_key_index: number
  base_url: string
  api_key_fingerprint: string
  model: string
  models: string[]
  protocol: UpstreamProtocol
  check_interval_minute: number
  probe_depth: UpstreamDepth
  enabled: boolean
  status: UpstreamVerdict
  last_score: number
  last_verdict: UpstreamVerdict
  last_run_at: number
  created_at: number
  updated_at: number
}

export type UpstreamDimension = {
  key: string
  label: string
  score: number
  weight: number
  summary: string
  findings: string[]
  skipped?: boolean
}

export type BillingVerificationLevel = {
  status: string
  reason?: string
  evidence_id?: string
}

/**
 * 四级账单证据链。status 字符串是唯一真值；fully_verified 只作为后端提示，
 * 前端必须逐层核对精确状态，避免旧报告或错误布尔值显示完整验证成功。
 */
export type BillingVerificationChain = {
  upstream_usage: BillingVerificationLevel
  uter_settlement: BillingVerificationLevel
  purchase_cost: BillingVerificationLevel
  supplier_invoice: BillingVerificationLevel
  pricing_version?: string
  purchase_version?: string
  fully_verified?: boolean
}

/** 第 6 章：单个账单阶段的独立状态。未知值前端按 BLOCKED 展示，绝不显示为通过。 */
export type BillingStageStatus =
  | 'NOT_STARTED'
  | 'RUNNING'
  | 'PASS'
  | 'FAIL'
  | 'NOT_VERIFIED'
  | 'BLOCKED'
  | 'NEEDS_REVIEW'
  | 'INVALIDATED'

export type BillingStageResult = {
  /** BILLING_STAGE_1_USAGE 等完整命名，前端只展示不推断。 */
  stage: string
  status: BillingStageStatus
  reason?: string
  evidence_id?: string
}

/**
 * 第 6 章：BILLING_STAGE_1..4 四阶段视图。由后端从四级证据链派生并施加资金
 * 隔离门禁，前端只消费，不得本地重算聚合状态。
 */
export type BillingStageSet = {
  usage: BillingStageResult
  cost_calculation: BillingStageResult
  provider_invoice: BillingStageResult
  uter_user_bill: BillingStageResult
  aggregate: BillingStageStatus
}

/** 监测结算的资金隔离证据等级：未证明时 Stage 4 不得 PASS。 */
export type SettlementIsolationStatus = 'ISOLATED' | 'NOT_PROVEN' | 'VIOLATED'

export type CostVerificationResult = {
  /** VERIFIED | UNVERIFIED | BLOCKED | FAILED */
  outcome: string
  reason?: string
  /** 与价格验证态正交的执行态：BLOCKED / PARTIALLY_COMPLETED 等 */
  task_status: string
  theoretical_vs_bill: boolean
  bill_vs_balance: boolean
  usage_vs_bill: boolean
}

export type BillingReconciliation = {
  mode: 'static' | 'full_chain'
  /** unverified | matched | mismatched — only matched is a validated charge check. */
  status: 'unverified' | 'matched' | 'mismatched'
  /** INDEPENDENT | UNVERIFIED | NOT_APPLICABLE | SHARED_ENGINE（后端永不应输出后者） */
  derivation?: string
  upstream_prompt_tokens: number
  upstream_completion_tokens: number
  /** Tokens of the same Uter request whose settlement produced the deduction. */
  uter_prompt_tokens?: number
  uter_completion_tokens?: number
  theoretical_quota: number
  uter_actual_quota: number
  uter_request_id: string
  pricing_version?: string
  /** 冻结凭证中的同渠道模型替换证据（JSON 字符串），仅授权渠道会出现。 */
  model_fallback?: string
  quota_delta: number
  match: boolean
  notes: string
  inflation_ratio: number
  verification?: BillingVerificationChain
  /** 第 6 章四阶段视图；旧报告没有该字段时前端不得据此显示任何 PASS。 */
  billing_stages?: BillingStageSet
  /** 资金隔离等级；缺失或 NOT_PROVEN 时 Stage 4 不可视为通过。 */
  settlement_isolation?: SettlementIsolationStatus
  /** §4.6 三对账结论；缺失时不得被旧客户端解释为 VERIFIED。 */
  cost_verification?: CostVerificationResult
  /** 表达式引擎固定算例自检；无外部真值时最高 PARTIALLY_VERIFIED，不能升级对账结论。 */
  expression_golden?: string
  /** §14.3 冻结 Usage 的证据质量：VERIFIED/PARTIAL/MISSING/ESTIMATED/INVALID。
   *  非 VERIFIED 不得当作完整计费核验通过；空串表示历史报告未计算。 */
  usage_quality?: string
}

export type AsyncTaskProbeResult = {
  applicable: boolean
  submitted: boolean
  polled: boolean
  artifact_listed: boolean
  status: string
  detail: string
}

export type UpstreamProbe = {
  key: string
  label: string
  passed: boolean
  skipped: boolean
  detail: string
}

export type DimensionVerdict =
  | 'PASS'
  | 'MISMATCH'
  | 'BLOCKED'
  | 'UNVERIFIED'
  | 'STALE'
  | 'NEEDS_REVIEW'

export type DimensionVerdictDetail = {
  dimension: string
  verdict: DimensionVerdict
  expected?: string
  actual?: string
  expected_charge?: string
  actual_charge?: string
  difference_usd?: string
  difference_ratio?: string
  source?: string
  bill_record?: string
  request_id?: string
  price_version?: string
  reason?: string
}

export type UpstreamMetrics = {
  http_status: number
  models_endpoint_ok: boolean
  model_advertised: boolean
  stream_supported: boolean
  ttft_ms: number
  tpot_ms: number
  tps: number
  duration_ms: number
  reported_prompt_tokens: number
  reported_completion_tokens: number
  estimated_completion_tokens: number
  token_inflation_ratio: number
  finish_reason: string
  injection_resisted: boolean
  consistent: boolean
  sse_ended: boolean
  long_context_ok: boolean
  structured_error_ok: boolean
  rate_limit_observed: boolean
}

export type UpstreamMonitorReport = {
  id: number
  task_id: number
  model: string
  run_id: string
  score: number
  verdict: UpstreamVerdict
  dimensions: UpstreamDimension[]
  dimension_verdicts?: DimensionVerdictDetail[]
  metrics: UpstreamMetrics
  probes: UpstreamProbe[]
  billing?: BillingReconciliation
  async_task?: AsyncTaskProbeResult
  error: string
  created_at: number
}

export type UpstreamMonitorRunResult = {
  score: number
  verdict: UpstreamVerdict
  dimensions: UpstreamDimension[]
  dimension_verdicts?: DimensionVerdictDetail[]
  metrics: UpstreamMetrics
  probes: UpstreamProbe[]
  billing?: BillingReconciliation
  async_task?: AsyncTaskProbeResult
  hard_gates: string[]
  error: string
}

export type UpstreamMonitorModelRun = {
  model: string
  result: UpstreamMonitorRunResult | null
  error: string
}

export type UpstreamMonitorRunSummary = {
  task_id: number
  score: number
  verdict: UpstreamVerdict
  models: UpstreamMonitorModelRun[]
}

export type UpstreamModelDiscovery = {
  models: string[]
}

export type UpstreamModelsRequest = {
  base_url?: string
  api_key?: string
  protocol: UpstreamProtocol
  task_id?: number
  channel_id?: number
  channel_key_index?: number
}

// A channel exposed by channel management for monitor selection. Keys are
// masked only; the plaintext key stays server-side.
export type UpstreamMonitorChannelOption = {
  id: number
  name: string
  group: string
  type: number
  base_url: string
  models: string[]
  protocol: UpstreamProtocol
  masked_keys: string[]
  is_multi_key: boolean
}

export type UpstreamMonitorFormValues = {
  name: string
  channel_id: number | null
  channel_group: string
  channel_key_index: number
  base_url: string
  api_key: string
  models: string[]
  protocol: UpstreamProtocol
  check_interval_minute: number
  probe_depth: UpstreamDepth
  enabled: boolean
}

export type UpstreamMonitorTaskPayload = Omit<
  UpstreamMonitorFormValues,
  'api_key' | 'channel_id' | 'base_url'
> & {
  channel_id?: number
  channel_group?: string
  channel_key_index?: number
  base_url?: string
  api_key?: string
  model?: string
}

export type ApiResponse<T> = {
  success: boolean
  message?: string
  data: T
}
