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
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Activity,
  Calculator,
  RefreshCw,
} from '@/components/ui/hugeicon-adapter'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { useHydratedValue } from '@/hooks'
import { handleServerError } from '@/lib/handle-server-error'

import { useAutoSave } from '../../system-settings/hooks/use-auto-save'
import {
  batchChannelModelPricing,
  approveChannelPricingReviews,
  getChannelBatchPricingConfig,
  getChannelModelPricing,
  getChannelPricingAudit,
  getChannelPricingHistory,
  getChannelUpstreamInvoices,
  getChannelUpstreamParity,
  getChannelUpstreamReconciliation,
  getChannelPricingReviews,
  getChannelSyncCapabilities,
  getUterRouteEndpoint,
  importChannelUpstreamInvoice,
  rejectChannelPricingReviews,
  rollbackChannelPricingHistory,
  runChannelSyncDiagnostics,
  saveChannelBatchPricingConfig,
  syncUterRouteUpstream,
  type ChannelBatchPricingConfig,
  type ChannelBatchPricingResult,
  type SalePriceBaseKind,
  type UpstreamInvoiceImportResult,
} from '../api'
import { invalidateChannelDerivedQueries } from '../lib/channel-actions'
import { filterPricingRowsToPublishedModels } from '../lib/model-mapping-validation'
import { selectPreviewItemsForSelectedModels } from '../lib/pricing-readiness'
import { PRICING_MODES } from '../lib/pricing-schedule'
import { priceBasisI18nKey } from '../lib/router-price-labels'
import { parseTierRules } from '../lib/tier-rules'
import {
  isUterRouteBaseUrl,
  isUterRouteConfiguredBaseUrl,
} from '../lib/uterroute'
import { ChannelModelPricingSection } from './channel-model-pricing-section'
import { channelBatchPricingVersionKey } from './channel-model-pricing-utils'
import { ChannelPricingScheduleSection } from './channel-pricing-schedule-section'
import { PriceUpdateOverviewPanel } from './price-update-overview'
import { PriceUpdateRunDetailPanel } from './price-update-run-detail'

const SALE_PRICE_BASE_KINDS: SalePriceBaseKind[] = [
  'UNSPECIFIED',
  'OFFICIAL_PRICE',
  'UTER_OFFICIAL_PRICE',
  'UPSTREAM_QUOTE',
  'CHANNEL_ORIGINAL_PRICE',
  'PURCHASE_COST',
  'MANUAL_BASE_PRICE',
]

/**
 * 枚举值 → 可读标签的 i18n key，界面不直接展示大写枚举。
 * 这里必须是枚举名（语言包登记键），不能写英文句子：英文句子只有
 * "Official price" 恰好在别处登记过，其余会在中文环境下 fallback 成英文。
 */
const SALE_PRICE_BASE_KIND_LABELS: Record<SalePriceBaseKind, string> = {
  UNSPECIFIED: 'UNSPECIFIED',
  OFFICIAL_PRICE: 'OFFICIAL_PRICE',
  UTER_OFFICIAL_PRICE: 'UTER_OFFICIAL_PRICE',
  UPSTREAM_QUOTE: 'UPSTREAM_QUOTE',
  CHANNEL_ORIGINAL_PRICE: 'CHANNEL_ORIGINAL_PRICE',
  PURCHASE_COST: 'PURCHASE_COST',
  MANUAL_BASE_PRICE: 'MANUAL_BASE_PRICE',
}

/** basis → 基准类型的等价映射，用于历史配置与 basis 切换时的默认声明。 */
function baseKindFromBasis(
  basis: ChannelBatchPricingConfig['basis']
): SalePriceBaseKind {
  switch (basis) {
    case 'uter_official':
      return 'UTER_OFFICIAL_PRICE'
    case 'channel':
      return 'UPSTREAM_QUOTE'
    case 'channel_original':
      return 'CHANNEL_ORIGINAL_PRICE'
    case 'current':
      return 'MANUAL_BASE_PRICE'
    default:
      return 'OFFICIAL_PRICE'
  }
}

/** 基准声明只能来自显式值；历史配置缺字段必须落到 UNSPECIFIED，保存与发布都会 fail-closed。 */
function normalizeBasePriceKind(
  raw: string | null | undefined
): SalePriceBaseKind {
  const normalized = String(raw ?? '').toUpperCase()
  return (
    SALE_PRICE_BASE_KINDS.find((kind) => kind === normalized) ?? 'UNSPECIFIED'
  )
}

const DEFAULT_BATCH_CONFIG: ChannelBatchPricingConfig = {
  basis: 'official',
  base_price_kind: 'OFFICIAL_PRICE',
  mode: 'multiply',
  value: '0.6',
  scope: 'all',
  prefixes: '',
  category: 'text',
  selected_models: [],
  filter_providers: '',
  filter_regions: '',
  filter_deployments: '',
  filter_sources: '',
  filter_modes: '',
  dimensions: [],
  dimension_values: {},
  tier_rules_text: '',
  overwrite_manual: false,
  min_margin_percent: '',
  protection_mode: 'partial',
  approval_note: '',
}

function optionalRatio(value: unknown): number | undefined {
  return typeof value === 'number' && Number.isFinite(value) ? value : undefined
}

/** Normalize a saved (possibly partial/legacy) config into the full shape the
 * panel renders, so saved-value signatures match state-value signatures. */
function normalizeConfig(
  saved: Partial<ChannelBatchPricingConfig> | null | undefined
): ChannelBatchPricingConfig {
  if (!saved) return DEFAULT_BATCH_CONFIG
  // 六价基准必须原样保留：official（官网官方价）/ uter_official（优特官方价）/
  // channel（渠道销售价）/ channel_original（渠道原始价）/ current（优特销售价）。
  // 历史实现只认 channel/current，把 uter_official 与 channel_original 静默
  // 降级为 official，导致界面选「优特官方价」时落库 basis=official 而
  // base_price_kind=UTER_OFFICIAL_PRICE，两者不一致，批量定价按官网官方价
  // 取基准失败、全部模型 RULE_BASE_PRICE_MISSING 被跳过、销售价算不出来。
  const VALID_BASIS: ChannelBatchPricingConfig['basis'][] = [
    'official',
    'uter_official',
    'channel',
    'channel_original',
    'current',
  ]
  const basis: ChannelBatchPricingConfig['basis'] = VALID_BASIS.includes(
    saved.basis as ChannelBatchPricingConfig['basis']
  )
    ? (saved.basis as ChannelBatchPricingConfig['basis'])
    : 'official'
  return {
    basis,
    base_price_kind: normalizeBasePriceKind(saved.base_price_kind),
    mode: saved.mode || 'multiply',
    value: saved.value ?? '0.6',
    scope:
      saved.scope === 'prefix' ||
      saved.scope === 'category' ||
      saved.scope === 'models'
        ? saved.scope
        : 'all',
    prefixes: saved.prefixes ?? '',
    category: saved.category || 'text',
    selected_models: Array.isArray(saved.selected_models)
      ? saved.selected_models
      : [],
    filter_providers: saved.filter_providers ?? '',
    filter_regions: saved.filter_regions ?? '',
    filter_deployments: saved.filter_deployments ?? '',
    filter_sources: saved.filter_sources ?? '',
    filter_modes: saved.filter_modes ?? '',
    dimensions: Array.isArray(saved.dimensions) ? saved.dimensions : [],
    dimension_values:
      saved.dimension_values && typeof saved.dimension_values === 'object'
        ? Object.fromEntries(
            Object.entries(saved.dimension_values).filter(
              ([, item]) => typeof item === 'number' && Number.isFinite(item)
            )
          )
        : {},
    upstream_group_ratio: optionalRatio(saved.upstream_group_ratio),
    user_group_ratio: optionalRatio(saved.user_group_ratio),
    account_discount_ratio: optionalRatio(saved.account_discount_ratio),
    uter_sale_multiplier: optionalRatio(saved.uter_sale_multiplier),
    tier_rules_text: saved.tier_rules_text ?? '',
    overwrite_manual: saved.overwrite_manual === true,
    min_margin_percent: saved.min_margin_percent ?? '',
    protection_mode:
      saved.protection_mode === 'strict' || saved.protection_mode === 'approval'
        ? saved.protection_mode
        : 'partial',
    approval_note: saved.approval_note ?? '',
  }
}

/** Stable signature so a reload/hydration is not mistaken for a user edit. */
function configSignatureOf(config: ChannelBatchPricingConfig): string {
  return JSON.stringify(config)
}

type ChannelPricingPanelProps = {
  channelId: number | null
  baseUrl: string
  onCreateDraft?: () => Promise<number | null>
  /** Create wizard moves the schedule to the Automatic updates step. */
  showSchedule?: boolean
  /** Drives automatic-update defaults (Uter-owned channels mirror upstream models). */
  channelType?: number | null
  // Creation flow: only the price configuration controls, no audits/history.
  configureOnly?: boolean
  /** Current channel redirects; pricing rows are shown under published aliases only. */
  modelMapping?: string
  /** Models currently published by the channel, used to resolve active aliases. */
  publishedModels?: string[]
  /** 用户在获取模型步骤勾选的模型；批量定价预览只展示这些模型。 */
  selectedModels?: string[]
  /**
   * 面板把当前定价规则快照交给父级（渠道抽屉），供主保存一并落库。
   * 面板自身的 600ms 防抖自动保存仍然保留；这个回调解决的是"用户改完
   * 立刻点保存/关抽屉"时，防抖尚未触发、规则从未写入后端的缺口。
   */
  onConfigSnapshot?: (config: ChannelBatchPricingConfig) => void
  /**
   * Strict "write only on save" mode. The rule stays local: the debounced
   * auto-save is disabled and Apply is staged for the parent to run after the
   * channel is saved. Used by the edit drawer.
   */
  deferSave?: boolean
  /** Receives the staged Apply payload when `deferSave` is set. */
  onDeferApply?: (
    payload: Parameters<typeof batchChannelModelPricing>[1]
  ) => void
  /**
   * Fired when the operator changes any rule field after a staged Apply.
   * The parent must drop the staged payload: saving a different rule config
   * while executing the old staged Apply would persist one rule and apply
   * another (e.g. config=official but prices derived from channel).
   */
  onRuleInvalidated?: () => void
}

const MODEL_CATEGORY_LABELS: Record<string, string> = {
  text: 'Text model',
  image: 'Image model',
  video: 'Video model',
  audio: 'Audio model',
  embedding: 'Embedding model',
}

const PRICE_COVERAGE = [
  { key: 'token_pricing', label: 'Token' },
  { key: 'image_pricing', label: 'Image' },
  { key: 'video_pricing', label: 'Video' },
  { key: 'audio_pricing', label: 'Audio' },
  { key: 'per_call_pricing', label: 'Per call' },
  { key: 'per_second_pricing', label: 'Per second' },
  { key: 'per_minute_pricing', label: 'Per minute' },
  { key: 'deployment_pricing', label: 'Deployment' },
] as const

const BILLING_UNIT_LABELS: Record<string, string> = {
  per_1m_token: 'Per 1M tokens',
  per_call: 'Per call',
  per_second: 'Per second',
  per_minute: 'Per minute',
  tiered_expr: 'Expression',
}

const PRICE_DIMENSIONS = [
  { value: 'input', label: 'Input' },
  { value: 'output', label: 'Output' },
  { value: 'cache_read', label: 'Cache read' },
  { value: 'cache_write', label: 'Cache write' },
  { value: 'audio_input', label: 'Audio input' },
  { value: 'audio_output', label: 'Audio output' },
  { value: 'image_input', label: 'Image input' },
  { value: 'thinking_input', label: 'Thinking input' },
  { value: 'thinking_output', label: 'Thinking output' },
  { value: 'thinking_cache', label: 'Thinking cache read' },
  { value: 'thinking_create_cache', label: 'Thinking cache write' },
  { value: 'thinking_image_input', label: 'Thinking image input' },
  { value: 'multi_input_output', label: 'Multimodal output' },
  { value: 'thinking_multi_input_output', label: 'Thinking multimodal output' },
  { value: 'per_call', label: 'Per call' },
  { value: 'per_second', label: 'Per second' },
  { value: 'per_minute', label: 'Per minute' },
] as const

function diagnosticMessage(
  check: {
    code?: string
    status?: string
    count: number
    message?: string
    error?: string
    details?: Record<string, unknown>
  },
  kind: 'models' | 'official' | 'resolution' | 'channel',
  t: (key: string, options?: Record<string, unknown>) => string
) {
  if (check.error) return check.error
  const details = check.details ?? {}
  const number = (key: string) => Number(details[key] ?? 0)
  switch (check.code) {
    case 'discovered':
      return t('Discovered {{count}} upstream model(s)', { count: check.count })
    case 'official_prices':
      return t('{{count}} of {{total}} models expose an official price', {
        count: check.count,
        total: number('total') || check.count,
      })
    case 'catalog':
      return t('Catalog contains {{count}} model(s)', { count: check.count })
    case 'vendor_page':
      return t('{{count}} of {{total}} rows use the vendor list price', {
        count: check.count,
        total: number('total') || check.count,
      })
    case 'upstream':
      return t('{{count}} of {{total}} rows use the upstream price document', {
        count: check.count,
        total: number('total') || check.count,
      })
    case 'aggregate':
      return t('{{count}} of {{total}} rows use a third-party compilation', {
        count: check.count,
        total: number('total') || check.count,
      })
    case 'ratio_only':
      return t('{{count}} of {{total}} rows are converted from ratios', {
        count: check.count,
        total: number('total') || check.count,
      })
    case 'none':
      return t('No row carries an official price tier yet')
    case 'records':
      return t(
        '{{total}} records: {{configured}} configured, {{officialOnly}} official-only, {{needsReview}} needs review',
        {
          total: number('total'),
          configured: number('configured'),
          officialOnly: number('official_only'),
          needsReview: number('needs_review'),
        }
      )
    case 'not_configured':
      return kind === 'resolution'
        ? t('No pricing rows synced yet.')
        : t('No catalog synced yet.')
    default:
      break
  }
  if (kind === 'models' && check.status === 'FETCHED') {
    return t('Discovered {{count}} upstream model(s)', { count: check.count })
  }
  return check.message || ''
}

function diagnosticWarning(
  code: string | undefined,
  fallback: string,
  t: (key: string) => string
) {
  switch (code) {
    case 'model_discovery_failed':
      return t('Model discovery failed; check Base URL, key and channel type.')
    case 'official_pricing_unavailable':
      return t('Official pricing is unavailable; do not treat it as verified.')
    case 'official_pricing_derived':
      return t(
        'Official amounts are converted from ratios, not published as a vendor list price; they stay UNVERIFIED.'
      )
    case 'official_pricing_third_party':
      return t(
        "Official amounts come from a third-party compilation, not the model vendor's own page."
      )
    case 'channel_pricing_failed':
      return t('Channel pricing failed; existing prices were not changed.')
    default:
      return fallback
  }
}

function splitFilterList(raw: string): string[] | undefined {
  const values = raw
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean)
  return values.length > 0 ? values : undefined
}

export function ChannelPricingPanel(props: ChannelPricingPanelProps) {
  const { t } = useTranslation()
  const pricingModeLabel = (value: string) => {
    const mode = PRICING_MODES.find((item) => item.value === value)
    return mode ? t(mode.label) : value
  }
  const priceBasisLabel = (value: string) => {
    const basis = (
      value === 'official' ||
      value === 'uter_official' ||
      value === 'channel_original' ||
      value === 'channel' ||
      value === 'current'
        ? value
        : 'official'
    ) as Parameters<typeof priceBasisI18nKey>[0]
    return t(priceBasisI18nKey(basis, props.channelType))
  }
  const billingUnitLabel = (value: string) =>
    BILLING_UNIT_LABELS[value] ? t(BILLING_UNIT_LABELS[value]) : value
  const queryClient = useQueryClient()
  // 会被持久化的规则字段统一交给 RHF；useWatch 订阅整张表单，保持原先
  // useState 草稿"改一处即重渲染"的行为。
  const form = useForm<ChannelBatchPricingConfig>({
    defaultValues: DEFAULT_BATCH_CONFIG,
  })
  const watchedConfig = useWatch({
    control: form.control,
    compute: (values) => values,
  })
  const {
    basis,
    base_price_kind: basePriceKind,
    mode,
    value,
    scope,
    prefixes,
    category,
    selected_models: selectedModels,
    filter_providers: filterProviders,
    filter_regions: filterRegions,
    filter_deployments: filterDeployments,
    filter_sources: filterSources,
    filter_modes: filterModes,
    dimensions,
    dimension_values: dimensionValues,
    tier_rules_text: tierRulesText,
    overwrite_manual: overwriteManual,
    min_margin_percent: minMarginPercent,
    protection_mode: protectionMode,
    approval_note: approvalNote,
  } = watchedConfig
  // 下列均为不落库的 UI 临时状态。
  const [modelSearch, setModelSearch] = useState('')
  const [priceFilter, setPriceFilter] = useState<
    'all' | 'missing' | 'needs_review'
  >('all')
  const [confirmZeroFixed, setConfirmZeroFixed] = useState(false)
  const [preview, setPreview] = useState<ChannelBatchPricingResult | null>(null)
  // 预览表格只看当前渠道勾选的模型；草稿目录里的其余模型不应在这里刷屏。
  // 待配置价格（毛利异常/缺采购价）排最前，避免阻断项藏在长列表里。
  const previewItems = useMemo(
    () =>
      selectPreviewItemsForSelectedModels(
        preview?.items ?? [],
        props.selectedModels ?? props.publishedModels,
        props.modelMapping
      ),
    [preview, props.selectedModels, props.publishedModels, props.modelMapping]
  )
  const previewSkipped = useMemo(() => {
    const selected = (props.selectedModels ?? props.publishedModels ?? [])
      .map((name) => name.trim())
      .filter(Boolean)
    if (selected.length === 0) return preview?.skipped ?? []
    const selectedSet = new Set(selected)
    return (preview?.skipped ?? []).filter((item) =>
      selectedSet.has(item.model_name.trim())
    )
  }, [preview, props.selectedModels, props.publishedModels])
  const [invoiceText, setInvoiceText] = useState('')
  const [invoiceResult, setInvoiceResult] =
    useState<UpstreamInvoiceImportResult | null>(null)
  const [creatingDraft, setCreatingDraft] = useState(false)
  // Apply 与自动保存共用同一个 PUT，inFlight 签名用于避免重复回写。
  const inFlightSignatureRef = useRef<string | null>(null)

  // Restore the operator's last manual batch-pricing rule when the channel is
  // reopened. Hydrate once per channel id so typing in the form is never
  // overwritten by a refetch of the saved config.
  const savedConfigQuery = useQuery({
    queryKey: ['channel-setting-channel-batch-pricing-config', props.channelId],
    queryFn: () => getChannelBatchPricingConfig(props.channelId ?? 0),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const saved = savedConfigQuery.data
  // 已保存基线直接由查询缓存派生：PUT 成功后 saveConfig 会写回同一份缓存，
  // 因此不需要再维护一份容易漂移的 lastSavedSignature state。
  const savedSignature = useMemo(() => {
    if (saved) return configSignatureOf(normalizeConfig(saved))
    if (savedConfigQuery.isSuccess) {
      return configSignatureOf(DEFAULT_BATCH_CONFIG)
    }
    return null
  }, [saved, savedConfigQuery.isSuccess])
  // 统一回显仲裁：每渠道只 hydrate 一次，refetch 不覆盖；查询晚于用户编辑
  // 到达时置位锁定但不采纳（dirty 优先），避免把 basis/mode/value 打回旧值。
  // dirty 语义与替换前的手写 lastHydratedChannelRef 守卫严格等价。
  useHydratedValue({
    entityKey: props.channelId,
    data: saved,
    normalize: normalizeConfig,
    onAdopt: (value) => form.reset(value),
    dirty: form.formState.isDirty,
    querySucceeded: savedConfigQuery.isSuccess,
  })

  // Persist every manual rule edit, not only an explicit Apply: the operator
  // expects each configured control to survive a reload. Debounced so typing
  // in the value field does not issue one request per keystroke.
  // 规则快照直接由 useWatch 的表单值归一化得到，字段与旧的对象字面量一致。
  const configFromState = useMemo<ChannelBatchPricingConfig>(
    () => normalizeConfig(watchedConfig),
    [watchedConfig]
  )
  const configSignature = configSignatureOf(configFromState)

  // 把当前规则快照上报给父级，渠道主保存时据此兜底落库。仅在配置真正
  // 变化时才上报，避免每次渲染都触发父级 state/ref 更新。
  const onConfigSnapshotRef = useRef(props.onConfigSnapshot)
  const configFromStateRef = useRef(configFromState)
  useEffect(() => {
    onConfigSnapshotRef.current = props.onConfigSnapshot
    configFromStateRef.current = configFromState
  }, [props.onConfigSnapshot, configFromState])
  useEffect(() => {
    onConfigSnapshotRef.current?.(configFromStateRef.current)
  }, [configSignature])

  const historyQuery = useQuery({
    queryKey: ['channel-setting-channel-pricing-history', props.channelId],
    queryFn: () => getChannelPricingHistory(props.channelId ?? 0),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const reviewsQuery = useQuery({
    queryKey: ['channel-setting-channel-pricing-reviews', props.channelId],
    queryFn: () => getChannelPricingReviews(props.channelId ?? 0),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const parityQuery = useQuery({
    queryKey: ['channel-setting-channel-upstream-parity', props.channelId],
    queryFn: () => getChannelUpstreamParity(props.channelId ?? 0),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const reconciliationQuery = useQuery({
    queryKey: [
      'channel-setting-channel-upstream-reconciliation',
      props.channelId,
    ],
    queryFn: () => getChannelUpstreamReconciliation(props.channelId ?? 0),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const auditQuery = useQuery({
    queryKey: ['channel-setting-channel-pricing-audit', props.channelId],
    queryFn: () => getChannelPricingAudit(props.channelId ?? 0),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const invoiceQuery = useQuery({
    queryKey: ['channel-setting-channel-upstream-invoices', props.channelId],
    queryFn: () => getChannelUpstreamInvoices(props.channelId ?? 0, 10),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const capabilityQuery = useQuery({
    queryKey: ['channel-setting-channel-sync-capabilities', props.channelId],
    queryFn: () => getChannelSyncCapabilities(props.channelId ?? 0),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const uterRouteEndpointQuery = useQuery({
    queryKey: ['channel-setting-uterroute-endpoint'],
    queryFn: getUterRouteEndpoint,
    staleTime: Infinity,
    retry: false,
    meta: { errorToast: false },
  })
  const modelsQuery = useQuery({
    queryKey: ['channel-setting-channel-model-pricing', props.channelId],
    queryFn: () => getChannelModelPricing(props.channelId ?? 0),
    enabled: props.channelId != null && scope === 'models',
    retry: false,
    meta: { errorToast: false },
  })
  const pricingRows = modelsQuery.data?.data?.items ?? []
  // 候选池只列当前渠道发布的模型。价格表里保留的历史行属于取消勾选的
  // 模型，不应出现在批量定价列表里；publishedModels 未传时维持原行为。
  const publishedPricingRows = filterPricingRowsToPublishedModels(
    pricingRows,
    props.publishedModels
  )
  const filteredModels = publishedPricingRows
    .filter((item) => {
      if (!item.model_name.toLowerCase().includes(modelSearch.toLowerCase())) {
        return false
      }
      if (priceFilter === 'missing') {
        return item.pricing_status !== 'configured'
      }
      if (priceFilter === 'needs_review') {
        return item.pricing_status === 'needs_review'
      }
      return true
    })
    .map((item) => item.model_name)
  const diagnostics = useMutation({
    mutationFn: () => runChannelSyncDiagnostics(props.channelId ?? 0),
    onError: (error) =>
      handleServerError(error, t('Failed to run sync diagnostics')),
  })
  // A preview only describes the rule that produced it. Editing ANY rule field
  // (including dimension_values) invalidates those row versions, so apply must
  // preview again first. 复用配置真源的签名，避免手工枚举漏字段。
  const ruleSignature = configSignature
  const [lastRuleSignature, setLastRuleSignature] = useState(ruleSignature)
  if (ruleSignature !== lastRuleSignature) {
    setLastRuleSignature(ruleSignature)
    setPreview(null)
  }
  // Drop any staged Apply whenever the rule changes. The drawer stages Apply
  // on "Apply" and executes it on channel save; without this invalidation a
  // later rule edit would still execute the OLD staged payload at save time,
  // persisting one config while applying another.
  const onRuleInvalidatedRef = useRef(props.onRuleInvalidated)
  useEffect(() => {
    onRuleInvalidatedRef.current = props.onRuleInvalidated
  }, [props.onRuleInvalidated])
  useEffect(() => {
    onRuleInvalidatedRef.current?.()
  }, [ruleSignature])

  const parsedValue = Number(value)
  const valueEmpty = value.trim() === ''
  const valueValid =
    !valueEmpty && Number.isFinite(parsedValue) && parsedValue >= 0
  // A fixed price of zero hands the model out for free; require an explicit
  // acknowledgement instead of silently accepting an empty-looking input.
  const zeroFixedNeedsConfirm = mode === 'fixed' && parsedValue === 0
  const selectionValid = scope !== 'models' || selectedModels.length > 0
  const minMarginText = minMarginPercent.trim()
  const minMarginValue =
    minMarginText === '' ? undefined : Number(minMarginText)
  const minMarginValid =
    minMarginValue === undefined ||
    (Number.isFinite(minMarginValue) &&
      minMarginValue >= 0 &&
      minMarginValue <= 100)
  const approvalValid =
    protectionMode !== 'approval' || approvalNote.trim().length > 0
  const canRun =
    valueValid &&
    selectionValid &&
    minMarginValid &&
    approvalValid &&
    (!zeroFixedNeedsConfirm || confirmZeroFixed)

  const importInvoice = useMutation({
    mutationFn: async () => {
      let parsed: unknown
      try {
        parsed = JSON.parse(invoiceText)
      } catch {
        throw new Error(t('Invoice JSON is invalid.'))
      }
      if (
        typeof parsed !== 'object' ||
        parsed === null ||
        !Array.isArray((parsed as { rows?: unknown }).rows)
      ) {
        throw new Error(t('Invoice JSON must contain a rows array.'))
      }
      return importChannelUpstreamInvoice(
        props.channelId ?? 0,
        parsed as Parameters<typeof importChannelUpstreamInvoice>[1]
      )
    },
    onSuccess: (result) => {
      setInvoiceResult(result)
      toast.success(t('Upstream invoice imported'))
      void queryClient.invalidateQueries({
        queryKey: [
          'channel-setting-channel-upstream-invoices',
          props.channelId,
        ],
      })
    },
    onError: (error) =>
      handleServerError(error, t('Failed to import upstream invoice')),
  })
  const saveConfig = useMutation({
    mutationFn: (config: ChannelBatchPricingConfig) =>
      saveChannelBatchPricingConfig(props.channelId ?? 0, config),
    onSuccess: (_data, config) => {
      const signature = configSignatureOf(config)
      if (inFlightSignatureRef.current === signature) {
        inFlightSignatureRef.current = null
      }
      // The panel hydrates from this query only once per channel. Without
      // updating the cache here, a successful PUT is followed by a reopen that
      // hydrates the previous value and ignores the fresh refetch.
      queryClient.setQueryData(
        ['channel-setting-channel-batch-pricing-config', props.channelId],
        config
      )
      void queryClient.invalidateQueries({
        queryKey: [
          'channel-setting-channel-batch-pricing-config',
          props.channelId,
        ],
      })
    },
    onError: (error, config) => {
      if (inFlightSignatureRef.current === configSignatureOf(config)) {
        inFlightSignatureRef.current = null
      }
      handleServerError(error, t('Failed to save batch pricing rule'))
    },
  })

  // Persist every manual rule edit, not only an explicit Apply. 防抖、去重、
  // 卸载 flush 与静默提示统一由 useAutoSave 提供；这里只负责提供规则快照和
  // 落库回调，避免面板再维护一套 timer/签名状态。
  useAutoSave({
    enabled:
      props.channelId != null &&
      // Strict save mode: the rule is committed by the channel save, never by
      // a debounce behind the operator's back.
      !props.deferSave &&
      // 查询成功即代表已拿到该渠道的保存基线；hydrate effect 在本 hook 之前
      // 先执行，历史缺声明配置会先归一成 UNSPECIFIED，不会被默认值抢先回写。
      savedConfigQuery.isSuccess &&
      configSignature !== savedSignature,
    revision: configSignature,
    save: async () => {
      await saveConfig.mutateAsync(
        configFromStateRef.current ?? configFromState
      )
    },
  })

  const updateDimensions = (nextDimensions: string[]) => {
    form.setValue('dimensions', nextDimensions, { shouldDirty: true })
    // 取消勾选的维度不能继续携带隐藏倍率，否则预览与落库会按不可见值计价。
    const nextValues = { ...form.getValues('dimension_values') }
    for (const dimension of Object.keys(nextValues)) {
      if (!nextDimensions.includes(dimension)) delete nextValues[dimension]
    }
    form.setValue('dimension_values', nextValues, { shouldDirty: true })
  }

  const updateDimensionValue = (dimension: string, raw: string) => {
    const nextValues = { ...form.getValues('dimension_values') }
    if (raw.trim() === '') {
      delete nextValues[dimension]
    } else {
      const parsed = Number(raw)
      if (!Number.isFinite(parsed)) return
      nextValues[dimension] = parsed
    }
    form.setValue('dimension_values', nextValues, { shouldDirty: true })
  }

  const buildBatchPricingPayload = (dryRun: boolean) => {
    let tierRules: ReturnType<typeof parseTierRules>
    try {
      tierRules = parseTierRules(tierRulesText)
    } catch {
      throw new Error(t('Tier rules must be a JSON array.'))
    }
    return {
      basis,
      base_price_kind: basePriceKind,
      mode,
      value: parsedValue,
      models:
        scope === 'models' && selectedModels.length > 0
          ? selectedModels
          : undefined,
      model_prefixes:
        scope === 'prefix'
          ? prefixes
              .split(',')
              .map((item) => item.trim())
              .filter(Boolean)
          : undefined,
      model_categories: scope === 'category' ? [category] : undefined,
      providers: splitFilterList(filterProviders),
      regions: splitFilterList(filterRegions),
      deployments: splitFilterList(filterDeployments),
      pricing_sources: splitFilterList(filterSources),
      modes: splitFilterList(filterModes),
      overwrite_manual: overwriteManual,
      dimensions: dimensions.length > 0 ? dimensions : undefined,
      dimension_values:
        Object.keys(dimensionValues).length > 0 ? dimensionValues : undefined,
      min_margin_rate:
        minMarginValue === undefined ? undefined : minMarginValue / 100,
      protection_mode: protectionMode,
      approval_note:
        protectionMode === 'approval' ? approvalNote.trim() : undefined,
      dry_run: dryRun,
      expected_rule_hash:
        !dryRun && preview && preview.dry_run ? preview.rule_hash : undefined,
      versions:
        !dryRun && preview && preview.dry_run
          ? Object.fromEntries(
              preview.items
                .filter((item) => item.version)
                .map((item) => [
                  channelBatchPricingVersionKey(item),
                  item.version as string,
                ])
            )
          : undefined,
      tier_rules: tierRules,
    }
  }

  const batch = useMutation({
    mutationFn: (dryRun: boolean) =>
      batchChannelModelPricing(
        props.channelId ?? 0,
        buildBatchPricingPayload(dryRun)
      ),
    onSuccess: (result, dryRun) => {
      setPreview(result)
      if (!dryRun) {
        toast.success(
          t('Batch pricing applied to {{count}} models', {
            count: result.updated,
          })
        )
        if (result.conflicts && result.conflicts.length > 0) {
          toast.warning(
            t('{{count}} models changed since the preview; preview again', {
              count: result.conflicts.length,
            })
          )
        }
        void queryClient.invalidateQueries({
          queryKey: ['channel-setting-channel-model-pricing', props.channelId],
        })
        // Persist immediately on Apply as well (the debounced auto-save would
        // otherwise wait). A failed save must not undo applied prices. Strict
        // save mode stages Apply instead, so it must not write here.
        if (props.channelId != null && !props.deferSave) {
          inFlightSignatureRef.current = configSignature
          saveConfig.mutate(configFromState)
        }
      }
    },
    onError: (error) =>
      handleServerError(error, t('Failed to apply batch pricing')),
  })

  const approveReviews = useMutation({
    mutationFn: () => approveChannelPricingReviews(props.channelId ?? 0),
    onSuccess: () => {
      toast.success(t('Pending prices approved'))
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-pricing-reviews', props.channelId],
      })
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-model-pricing', props.channelId],
      })
    },
    onError: (error) =>
      handleServerError(error, t('Failed to approve pending prices')),
  })

  const rejectReviews = useMutation({
    mutationFn: () => rejectChannelPricingReviews(props.channelId ?? 0),
    onSuccess: () => {
      toast.success(t('Pending prices rejected'))
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-pricing-reviews', props.channelId],
      })
    },
    onError: (error) =>
      handleServerError(error, t('Failed to reject pending prices')),
  })

  const rollback = useMutation({
    mutationFn: (historyId: number) =>
      rollbackChannelPricingHistory(props.channelId ?? 0, historyId),
    onSuccess: () => {
      toast.success(t('Price rolled back'))
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-pricing-history', props.channelId],
      })
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-model-pricing', props.channelId],
      })
    },
    onError: (error) =>
      handleServerError(error, t('Failed to roll back price')),
  })

  const syncUpstream = useMutation({
    mutationFn: () =>
      syncUterRouteUpstream(props.channelId ?? 0, props.baseUrl),
    onSuccess: () => {
      toast.success(t('Upstream catalog synchronized'))
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-model-pricing', props.channelId],
      })
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-uterroute-upstream-snapshot'],
      })
      invalidateChannelDerivedQueries(queryClient)
    },
    onError: (error) =>
      handleServerError(error, t('Failed to sync upstream catalog')),
  })

  const normalizedBaseUrl = props.baseUrl.toLowerCase()
  const isUterRoute = uterRouteEndpointQuery.data?.base_url
    ? isUterRouteConfiguredBaseUrl(
        props.baseUrl,
        uterRouteEndpointQuery.data.base_url
      )
    : isUterRouteBaseUrl(props.baseUrl, uterRouteEndpointQuery.data?.host)
  const isBailian =
    normalizedBaseUrl.includes('.maas.aliyuncs.com') ||
    normalizedBaseUrl.includes('dashscope')
  let capabilityLabel = 'Manual pricing required'
  if (isUterRoute) capabilityLabel = 'Ratio-only upstream prices'
  else if (isBailian) capabilityLabel = 'Automatic official prices'

  const disabled = props.channelId == null
  // With no channel row, Apply is still meaningful when the parent stages it:
  // the rule is applied to the prices synced right after the channel is saved.
  // Preview needs a real row and stays disabled in the create wizard.
  const applyDisabled = disabled && !(props.deferSave && props.onDeferApply)
  const authorityText = (value: string) => {
    if (value === 'channel_model_pricing') {
      return t('Channel pricing table')
    }
    if (value === 'global') {
      return t('Global model pricing')
    }
    return value
  }
  const capabilityStatusText = (value?: string) => {
    switch (value) {
      case 'SUPPORTED':
        return t('Supported')
      case 'PARTIAL':
        return t('Partial')
      case 'UNSUPPORTED':
        return t('Unsupported')
      case 'MANUAL_ONLY':
        return t('Manual only')
      case 'NEEDS_CONFIGURATION':
        return t('Needs configuration')
      default:
        return value || t('Unknown')
    }
  }

  return (
    <div className='space-y-6'>
      <div>
        <p className='font-medium'>{t('Model pricing')}</p>
        <p className='text-muted-foreground text-sm'>
          {t(
            'Sync upstream prices, set the batch rule, and keep the Uter sale price separate from the upstream quote.'
          )}
        </p>
        <div className='flex flex-wrap items-center gap-2 pt-1 text-sm'>
          <span className='text-muted-foreground'>{t('Official price')}:</span>
          <Badge
            variant={
              capabilityQuery.data?.provider.capabilities.official_pricing
                .status === 'SUPPORTED'
                ? 'secondary'
                : 'warning'
            }
          >
            {capabilityQuery.data
              ? capabilityStatusText(
                  capabilityQuery.data.provider.capabilities.official_pricing
                    .status
                )
              : t(capabilityLabel)}
          </Badge>
          <span className='text-muted-foreground'>{t('Channel price')}:</span>
          <Badge
            variant={
              capabilityQuery.data?.provider.capabilities.channel_pricing
                .status === 'SUPPORTED' ||
              capabilityQuery.data?.provider.capabilities.channel_pricing
                .status === 'PARTIAL'
                ? 'secondary'
                : 'warning'
            }
          >
            {capabilityQuery.data
              ? capabilityStatusText(
                  capabilityQuery.data.provider.capabilities.channel_pricing
                    .status
                )
              : t(capabilityLabel)}
          </Badge>
        </div>
        {capabilityQuery.data ? (
          <div className='flex flex-wrap items-center gap-2 pt-1 text-sm'>
            <span className='text-muted-foreground'>
              {t('Price coverage')}:
            </span>
            {PRICE_COVERAGE.map(({ key, label }) => {
              const coverage = capabilityQuery.data.provider.capabilities[key]
              const usable =
                coverage.status === 'SUPPORTED' || coverage.status === 'PARTIAL'
              return (
                <Badge
                  key={key}
                  variant={usable ? 'secondary' : 'warning'}
                  title={coverage.detail}
                >
                  {t(label)}: {capabilityStatusText(coverage.status)}
                </Badge>
              )
            })}
          </div>
        ) : null}
        {capabilityQuery.data?.provider.sync_frequency ? (
          <p className='text-muted-foreground text-sm'>
            {t('Sync cadence')}: {capabilityQuery.data.provider.sync_frequency}
          </p>
        ) : null}
      </div>

      {disabled ? (
        <div className='bg-muted/20 flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3 py-2 text-sm'>
          <span className='text-muted-foreground'>
            {t(
              'A saved channel is required to apply pricing. The rule you configure here is saved together with the channel.'
            )}
          </span>
          {props.onCreateDraft ? (
            <Button
              type='button'
              size='sm'
              variant='outline'
              disabled={creatingDraft}
              onClick={async () => {
                setCreatingDraft(true)
                try {
                  const id = await props.onCreateDraft?.()
                  if (id) {
                    toast.success(t('Draft channel ID generated'))
                  }
                } catch (error) {
                  handleServerError(error, t('Failed to create draft channel'))
                } finally {
                  setCreatingDraft(false)
                }
              }}
            >
              {creatingDraft ? t('Creating...') : t('Create draft channel')}
            </Button>
          ) : null}
        </div>
      ) : null}

      {isUterRoute && !disabled && !props.configureOnly ? (
        <section className='space-y-2 rounded-lg border p-3'>
          <div className='flex flex-wrap items-center justify-between gap-2'>
            <div>
              <Label>{t('Upstream catalog')}</Label>
              <p className='text-muted-foreground text-sm'>
                {t(
                  'Official prices are reconstructed from Uter-Router ratios; channel prices stay independent.'
                )}
              </p>
            </div>
            <Button
              type='button'
              size='sm'
              variant='outline'
              onClick={() => syncUpstream.mutate()}
              disabled={syncUpstream.isPending}
            >
              <RefreshCw
                className={`size-4 ${syncUpstream.isPending ? 'animate-spin' : ''}`}
              />
              {t('Sync now')}
            </Button>
          </div>
        </section>
      ) : null}

      <section className='space-y-3 rounded-lg border p-3'>
        <div>
          <Label>{t('Batch pricing')}</Label>
          <p className='text-muted-foreground text-sm'>
            {t(
              'Apply one multiplier to every selected model price. Platform prices remain independent from the upstream quote.'
            )}
          </p>
        </div>
        {/* 与更新节奏同款防线：规则加载失败若静默停在默认值，渠道保存会把
            运营配置覆盖回出厂值，必须可见并可重试。 */}
        {props.channelId != null && savedConfigQuery.isError && (
          <div className='border-destructive/40 bg-destructive-subtle text-destructive flex items-center justify-between gap-3 rounded-lg border px-3 py-2 text-sm'>
            <span>
              {t(
                'Could not load the saved pricing rule. The form shows defaults; saving the channel would overwrite them.'
              )}
            </span>
            <Button
              type='button'
              variant='outline'
              size='sm'
              onClick={() => void savedConfigQuery.refetch()}
            >
              {t('Retry')}
            </Button>
          </div>
        )}
        <div className='grid gap-3 sm:grid-cols-3'>
          <div className='text-sm font-medium sm:col-span-3'>
            {`1. ${t('Price basis')} · ${t('Pricing rule')}`}
          </div>
          <div className='space-y-1.5'>
            <Label htmlFor='batch-pricing-basis'>{t('Price basis')}</Label>
            <Select
              items={[
                {
                  value: 'official',
                  label: t(priceBasisI18nKey('official', props.channelType)),
                },
                {
                  value: 'uter_official',
                  label: t(
                    priceBasisI18nKey('uter_official', props.channelType)
                  ),
                },
                {
                  value: 'channel',
                  label: t(priceBasisI18nKey('channel', props.channelType)),
                },
                {
                  value: 'channel_original',
                  label: t(
                    priceBasisI18nKey('channel_original', props.channelType)
                  ),
                },
                {
                  value: 'current',
                  label: t(priceBasisI18nKey('current', props.channelType)),
                },
              ]}
              value={basis}
              onValueChange={(next) => {
                const nextBasis: ChannelBatchPricingConfig['basis'] =
                  next === 'channel' ||
                  next === 'current' ||
                  next === 'uter_official' ||
                  next === 'channel_original'
                    ? next
                    : 'official'
                form.setValue('basis', nextBasis, { shouldDirty: true })
                // §6.2：基准类型必须与基准价一致。basis 切换时同步默认声明，
                // 运营仍可在下面的「基准类型」里显式改成其他值。
                form.setValue('base_price_kind', baseKindFromBasis(nextBasis), {
                  shouldDirty: true,
                })
              }}
            >
              <SelectTrigger id='batch-pricing-basis' className='w-full'>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value='official'>
                  {t(priceBasisI18nKey('official', props.channelType))}
                </SelectItem>
                <SelectItem value='uter_official'>
                  {t(priceBasisI18nKey('uter_official', props.channelType))}
                </SelectItem>
                <SelectItem value='channel'>
                  {t(priceBasisI18nKey('channel', props.channelType))}
                </SelectItem>
                <SelectItem value='channel_original'>
                  {t(priceBasisI18nKey('channel_original', props.channelType))}
                </SelectItem>
                <SelectItem value='current'>
                  {t(priceBasisI18nKey('current', props.channelType))}
                </SelectItem>
              </SelectContent>
            </Select>
            <p className='text-muted-foreground text-sm'>
              {t('Price basis role hint')}
            </p>
          </div>
          <div className='space-y-1.5'>
            <Label htmlFor='batch-pricing-base-kind'>
              {t('Base price kind')}
            </Label>
            <Select
              items={SALE_PRICE_BASE_KINDS.map((kind) => ({
                value: kind,
                label: t(SALE_PRICE_BASE_KIND_LABELS[kind]),
              }))}
              value={basePriceKind}
              onValueChange={(next) =>
                form.setValue('base_price_kind', normalizeBasePriceKind(next), {
                  shouldDirty: true,
                })
              }
            >
              <SelectTrigger id='batch-pricing-base-kind' className='w-full'>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {SALE_PRICE_BASE_KINDS.map((kind) => (
                  <SelectItem key={kind} value={kind}>
                    {t(SALE_PRICE_BASE_KIND_LABELS[kind])}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <p className='text-muted-foreground text-sm'>
              {t('Base price kind role hint')}
            </p>
          </div>
          <div className='space-y-1.5'>
            <Label htmlFor='batch-pricing-mode'>{t('Pricing rule')}</Label>
            <Select
              items={PRICING_MODES.map((item) => ({
                value: item.value,
                label: t(item.label),
              }))}
              value={mode}
              onValueChange={(next) => {
                if (!next) return
                form.setValue('mode', next, { shouldDirty: true })
                // 折扣加点 = 渠道价 + 官方价 × value，后端强制 ruleBasis=channel，
                // 且 fail-closed 校验要求声明的 base_price_kind 与规则基准一致。
                // 因此选它时基准必须联动到 channel / UPSTREAM_QUOTE，否则
                // OFFICIAL_PRICE 声明会与 channel 规则冲突而全量跳过（零结果）。
                if (next === 'discount_plus') {
                  form.setValue('basis', 'channel', { shouldDirty: true })
                  form.setValue('base_price_kind', 'UPSTREAM_QUOTE', {
                    shouldDirty: true,
                  })
                }
              }}
            >
              <SelectTrigger id='batch-pricing-mode' className='w-full'>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {PRICING_MODES.map((item) => (
                  <SelectItem key={item.value} value={item.value}>
                    {t(item.label)}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <p className='text-muted-foreground text-sm'>
              {t('Pricing rule hint')}
            </p>
          </div>
          <div className='space-y-1.5'>
            <Label htmlFor='batch-pricing-value'>{t('Value')}</Label>
            <Input
              id='batch-pricing-value'
              inputMode='decimal'
              value={value}
              onChange={(event) =>
                form.setValue('value', event.target.value, {
                  shouldDirty: true,
                })
              }
              placeholder='0.6'
              disabled={mode === 'none'}
            />
            <p className='text-muted-foreground text-sm'>
              {t('Rule value hint')}
            </p>
          </div>
          <div className='space-y-1.5 sm:col-span-3'>
            <Label>{`2. ${t('Price dimensions')}`}</Label>
            <div className='flex flex-wrap gap-x-4 gap-y-1'>
              {PRICE_DIMENSIONS.map((dimension) => {
                const checked = dimensions.includes(dimension.value)
                return (
                  <label
                    key={dimension.value}
                    className='flex items-center gap-2 text-sm'
                  >
                    <Checkbox
                      checked={checked}
                      onCheckedChange={(next) =>
                        updateDimensions(
                          next === true
                            ? [...form.getValues('dimensions'), dimension.value]
                            : form
                                .getValues('dimensions')
                                .filter((item) => item !== dimension.value)
                        )
                      }
                    />
                    <span>{t(dimension.label)}</span>
                  </label>
                )
              })}
            </div>
            <p className='text-muted-foreground text-sm'>
              {t('Leave all unchecked to apply to every dimension.')}
            </p>
            {dimensions.length > 0 && (
              <div className='bg-muted/30 mt-2 space-y-2 rounded-md border p-3'>
                <Label>{t('Dimension-specific ratios')}</Label>
                <div className='grid gap-2 sm:grid-cols-2'>
                  {dimensions.map((dimension) => {
                    const meta = PRICE_DIMENSIONS.find(
                      (item) => item.value === dimension
                    )
                    return (
                      <div key={dimension} className='space-y-1'>
                        <Label htmlFor={`batch-pricing-dimension-${dimension}`}>
                          {t('{{dimension}} ratio', {
                            dimension: t(meta?.label ?? dimension),
                          })}
                        </Label>
                        <Input
                          id={`batch-pricing-dimension-${dimension}`}
                          type='number'
                          inputMode='decimal'
                          step='any'
                          value={dimensionValues[dimension] ?? ''}
                          onChange={(event) =>
                            updateDimensionValue(dimension, event.target.value)
                          }
                          placeholder={value || '0.6'}
                        />
                      </div>
                    )
                  })}
                </div>
                <p className='text-muted-foreground text-sm'>
                  {t('Dimension ratio hint')}
                </p>
              </div>
            )}
          </div>
          <details className='space-y-1.5 sm:col-span-3'>
            <summary className='cursor-pointer text-sm'>
              {t('Per-tier rules (optional)')}
            </summary>
            <Textarea
              value={tierRulesText}
              onChange={(event) =>
                form.setValue('tier_rules_text', event.target.value, {
                  shouldDirty: true,
                })
              }
              placeholder='[{"range_name":"long","mode":"multiply","value":0.5}]'
              className='mt-1 min-h-20 font-mono'
            />
            <p className='text-muted-foreground text-sm'>
              {t(
                'A JSON array of range_name/time_band overrides. A rule matching both conditions beats a single-condition rule, which beats an empty-condition global rule. Same-level conflicts block the preview; rule array order never changes the result.'
              )}
            </p>
            <p className='text-muted-foreground text-sm'>
              {t(
                'Tier dimension_values override the tier value and never inherit batch dimension values. discount_plus is not allowed as a tier override. Invalid JSON or duplicate selectors block the preview.'
              )}
            </p>
          </details>
          <div className='space-y-1.5'>
            <Label htmlFor='batch-pricing-scope'>{`3. ${t('Scope')}`}</Label>
            <Select
              items={[
                { value: 'all', label: t('All models') },
                { value: 'models', label: t('Specific models') },
                { value: 'prefix', label: t('Model name prefix') },
                { value: 'category', label: t('Model type') },
              ]}
              value={scope}
              onValueChange={(next) => {
                if (
                  next === 'prefix' ||
                  next === 'category' ||
                  next === 'models'
                ) {
                  form.setValue('scope', next, { shouldDirty: true })
                  return
                }
                form.setValue('scope', 'all', { shouldDirty: true })
              }}
            >
              <SelectTrigger id='batch-pricing-scope' className='w-full'>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value='all'>{t('All models')}</SelectItem>
                <SelectItem value='models'>{t('Specific models')}</SelectItem>
                <SelectItem value='prefix'>{t('Model name prefix')}</SelectItem>
                <SelectItem value='category'>{t('Model type')}</SelectItem>
              </SelectContent>
            </Select>
            <p className='text-muted-foreground text-sm'>{t('Scope hint')}</p>
          </div>
          <div className='space-y-1.5 sm:col-span-3'>
            <Label>{`4. ${t('Price identity filters')}`}</Label>
            <div className='grid gap-2 sm:grid-cols-2 lg:grid-cols-5'>
              <Input
                aria-label={t('Provider')}
                value={filterProviders}
                onChange={(event) =>
                  form.setValue('filter_providers', event.target.value, {
                    shouldDirty: true,
                  })
                }
                placeholder={t('Provider')}
              />
              <Input
                aria-label={t('Region')}
                value={filterRegions}
                onChange={(event) =>
                  form.setValue('filter_regions', event.target.value, {
                    shouldDirty: true,
                  })
                }
                placeholder={t('Region')}
              />
              <Input
                aria-label={t('Deployment')}
                value={filterDeployments}
                onChange={(event) =>
                  form.setValue('filter_deployments', event.target.value, {
                    shouldDirty: true,
                  })
                }
                placeholder={t('Deployment')}
              />
              <Input
                aria-label={t('Price source')}
                value={filterSources}
                onChange={(event) =>
                  form.setValue('filter_sources', event.target.value, {
                    shouldDirty: true,
                  })
                }
                placeholder={t('Price source')}
              />
              <Input
                aria-label={t('Billing mode')}
                value={filterModes}
                onChange={(event) =>
                  form.setValue('filter_modes', event.target.value, {
                    shouldDirty: true,
                  })
                }
                placeholder={t('Billing mode')}
              />
            </div>
            <p className='text-muted-foreground text-sm'>
              {t('Comma separated; leave empty to match every value.')}
            </p>
          </div>
          {scope === 'prefix' ? (
            <div className='space-y-1.5 sm:col-span-2'>
              <Label htmlFor='batch-pricing-prefixes'>
                {t('Prefixes (comma separated)')}
              </Label>
              <Input
                id='batch-pricing-prefixes'
                value={prefixes}
                onChange={(event) =>
                  form.setValue('prefixes', event.target.value, {
                    shouldDirty: true,
                  })
                }
                placeholder='gpt-, claude-'
              />
            </div>
          ) : null}
          {scope === 'category' ? (
            <div className='space-y-1.5 sm:col-span-2'>
              <Label htmlFor='batch-pricing-category'>{t('Model type')}</Label>
              <Select
                items={Object.entries(MODEL_CATEGORY_LABELS).map(
                  ([value, label]) => ({ value, label: t(label) })
                )}
                value={category}
                onValueChange={(next) =>
                  next && form.setValue('category', next, { shouldDirty: true })
                }
              >
                <SelectTrigger id='batch-pricing-category' className='w-full'>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Object.entries(MODEL_CATEGORY_LABELS).map(
                    ([value, label]) => (
                      <SelectItem key={value} value={value}>
                        {t(label)}
                      </SelectItem>
                    )
                  )}
                </SelectContent>
              </Select>
            </div>
          ) : null}
          {scope === 'models' ? (
            <div className='space-y-2 sm:col-span-3'>
              <div className='flex flex-wrap items-end gap-2'>
                <div className='min-w-56 flex-1 space-y-1.5'>
                  <Label htmlFor='batch-pricing-model-search'>
                    {t('Search models')}
                  </Label>
                  <Input
                    id='batch-pricing-model-search'
                    value={modelSearch}
                    onChange={(event) => setModelSearch(event.target.value)}
                    placeholder='gpt-4o, qwen-plus'
                  />
                </div>
                <div className='w-40 space-y-1.5'>
                  <Label htmlFor='batch-pricing-price-filter'>
                    {t('Price status')}
                  </Label>
                  <Select
                    items={[
                      { value: 'all', label: t('All price states') },
                      { value: 'missing', label: t('Missing sale price') },
                      { value: 'needs_review', label: t('Needs review') },
                    ]}
                    value={priceFilter}
                    onValueChange={(next) =>
                      setPriceFilter(
                        next === 'missing' || next === 'needs_review'
                          ? next
                          : 'all'
                      )
                    }
                  >
                    <SelectTrigger
                      id='batch-pricing-price-filter'
                      className='w-full'
                    >
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value='all'>
                        {t('All price states')}
                      </SelectItem>
                      <SelectItem value='missing'>
                        {t('Missing sale price')}
                      </SelectItem>
                      <SelectItem value='needs_review'>
                        {t('Needs review')}
                      </SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <Badge variant='secondary'>
                  {t('{{count}} selected', { count: selectedModels.length })}
                </Badge>
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  onClick={() =>
                    form.setValue(
                      'selected_models',
                      [
                        ...new Set([
                          ...form.getValues('selected_models'),
                          ...filteredModels,
                        ]),
                      ],
                      { shouldDirty: true }
                    )
                  }
                >
                  {t('Select all filtered')}
                </Button>
                <Button
                  type='button'
                  variant='ghost'
                  size='sm'
                  onClick={() =>
                    form.setValue('selected_models', [], { shouldDirty: true })
                  }
                >
                  {t('Clear selection')}
                </Button>
              </div>
              <div className='max-h-56 space-y-1 overflow-y-auto rounded border p-2'>
                {modelsQuery.isFetching ? (
                  <p className='text-muted-foreground text-sm'>
                    {t('Loading')}
                  </p>
                ) : null}
                {!modelsQuery.isFetching && filteredModels.length === 0 ? (
                  <p className='text-muted-foreground text-sm'>
                    {t('No models priced on this channel yet')}
                  </p>
                ) : null}
                {filteredModels.map((name) => {
                  const checked = selectedModels.includes(name)
                  return (
                    <label
                      key={name}
                      className='flex items-center gap-2 text-sm'
                    >
                      <Checkbox
                        checked={checked}
                        onCheckedChange={(next) =>
                          form.setValue(
                            'selected_models',
                            next === true
                              ? [...form.getValues('selected_models'), name]
                              : form
                                  .getValues('selected_models')
                                  .filter((item) => item !== name),
                            { shouldDirty: true }
                          )
                        }
                      />
                      <span>{name}</span>
                    </label>
                  )
                })}
              </div>
            </div>
          ) : null}
          {zeroFixedNeedsConfirm ? (
            <label className='flex items-center gap-2 text-sm sm:col-span-3'>
              <Checkbox
                checked={confirmZeroFixed}
                onCheckedChange={(checked) =>
                  setConfirmZeroFixed(checked === true)
                }
              />
              <span>
                {t('Confirm zero sale price')}
                <span className='text-muted-foreground block text-xs'>
                  {t(
                    'A fixed price of 0 makes every selected model free. Check to continue.'
                  )}
                </span>
              </span>
            </label>
          ) : null}
          <label className='flex items-center gap-2 text-sm sm:col-span-3'>
            <Checkbox
              checked={overwriteManual}
              onCheckedChange={(checked) =>
                form.setValue('overwrite_manual', checked === true, {
                  shouldDirty: true,
                })
              }
            />
            <span>
              {t('Also overwrite manually edited model prices')}
              <span className='text-muted-foreground block text-xs'>
                {t(
                  'Off by default: a single-model price always outranks a batch rule.'
                )}
              </span>
            </span>
          </label>
          <div className='space-y-1.5'>
            <Label htmlFor='batch-min-margin'>{t('Minimum margin')}</Label>
            <Input
              id='batch-min-margin'
              inputMode='decimal'
              placeholder='10'
              value={minMarginPercent}
              onChange={(event) =>
                form.setValue('min_margin_percent', event.target.value, {
                  shouldDirty: true,
                })
              }
              aria-invalid={!minMarginValid}
            />
            <p className='text-muted-foreground text-sm'>
              {t(
                'Percent per dimension. Leave empty to disable the margin floor.'
              )}
            </p>
            {!minMarginValid ? (
              <p className='text-destructive text-sm'>
                {t('Enter a margin between 0 and 100.')}
              </p>
            ) : null}
          </div>
          <div className='space-y-1.5'>
            <Label htmlFor='batch-protection-mode'>
              {t('Protection mode')}
            </Label>
            <Select
              items={[
                { value: 'partial', label: t('Skip violating models') },
                { value: 'strict', label: t('Block the whole batch') },
                { value: 'approval', label: t('Allow with approval') },
              ]}
              value={protectionMode}
              onValueChange={(next) =>
                next &&
                form.setValue(
                  'protection_mode',
                  next as 'strict' | 'partial' | 'approval',
                  { shouldDirty: true }
                )
              }
            >
              <SelectTrigger id='batch-protection-mode' className='w-full'>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value='partial'>
                  {t('Skip violating models')}
                </SelectItem>
                <SelectItem value='strict'>
                  {t('Block the whole batch')}
                </SelectItem>
                <SelectItem value='approval'>
                  {t('Allow with approval')}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          {protectionMode === 'approval' ? (
            <div className='space-y-1.5 sm:col-span-2'>
              <Label htmlFor='batch-approval-note'>{t('Approval note')}</Label>
              <Input
                id='batch-approval-note'
                value={approvalNote}
                onChange={(event) =>
                  form.setValue('approval_note', event.target.value, {
                    shouldDirty: true,
                  })
                }
                placeholder={t('Recorded with the price history')}
                aria-invalid={!approvalValid}
              />
              {!approvalValid ? (
                <p className='text-destructive text-sm'>
                  {t('An approval note is required in this mode.')}
                </p>
              ) : null}
            </div>
          ) : null}
          <div className='space-y-1.5'>
            {/* 同排字段都有 Label + 6px 间距；这里放一个不可见的同款占位，
                让按钮与「保护策略」下拉框真正顶部、底部都对齐。 */}
            <Label aria-hidden='true' className='invisible'>
              {t('Actions')}
            </Label>
            <div className='flex items-end gap-2'>
              {/* 与同排的 Input / Select 共用 md 高度档。 */}
              <Button
                type='button'
                variant='outline'
                disabled={disabled || !canRun || batch.isPending}
                onClick={() => batch.mutate(true)}
              >
                <Calculator className='size-4' />
                {t('Preview')}
              </Button>
              <Button
                type='button'
                disabled={applyDisabled || !canRun || batch.isPending}
                onClick={() => {
                  if (props.deferSave) {
                    try {
                      props.onDeferApply?.(buildBatchPricingPayload(false))
                      toast.success(
                        t(
                          'Pricing rule staged; it is applied when you save the channel'
                        )
                      )
                    } catch (error) {
                      handleServerError(
                        error,
                        t('Failed to apply batch pricing')
                      )
                    }
                    return
                  }
                  batch.mutate(false)
                }}
              >
                {t('Apply')}
              </Button>
            </div>
          </div>
        </div>
        {preview ? (
          <div
            data-testid='batch-pricing-preview'
            className='bg-muted/20 space-y-2 rounded-md border px-3 py-2 text-sm'
          >
            <div className='flex flex-wrap items-center gap-2'>
              <Badge variant='secondary'>
                {t('{{count}} models', { count: previewItems.length })}
              </Badge>
              {previewSkipped.length > 0 ? (
                <Badge variant='warning'>
                  {t('{{count}} skipped', { count: previewSkipped.length })}
                </Badge>
              ) : null}
              {preview.blocked != null && preview.blocked > 0 ? (
                <Badge variant='destructive'>
                  {t('{{count}} blocked', { count: preview.blocked })}
                </Badge>
              ) : null}
              {preview.conflicts && preview.conflicts.length > 0 ? (
                <Badge variant='destructive'>
                  {t('{{count}} conflicts', {
                    count: preview.conflicts.length,
                  })}
                </Badge>
              ) : null}
              <span className='text-muted-foreground'>
                {priceBasisLabel(preview.basis)} ·{' '}
                {pricingModeLabel(preview.mode)} {preview.value}
              </span>
              {preview.rule_hash ? (
                <span className='text-muted-foreground font-mono text-xs'>
                  {t('Rule hash')}: {preview.rule_hash.slice(0, 12)}
                </span>
              ) : null}
            </div>
            {previewItems.length > 0 ? (
              <div className='max-h-72 overflow-auto rounded border'>
                <table className='w-full text-left text-xs'>
                  <thead>
                    <tr>
                      <th className='bg-muted sticky top-0 z-10 px-2 py-1 font-medium'>
                        {t('Model')}
                      </th>
                      <th className='bg-muted sticky top-0 z-10 px-2 py-1 font-medium'>
                        {t('Billing unit')}
                      </th>
                      <th className='bg-muted sticky top-0 z-10 px-2 py-1 font-medium'>
                        {t('New sale price')}
                      </th>
                      <th className='bg-muted sticky top-0 z-10 px-2 py-1 font-medium'>
                        {t('Matched rule')}
                      </th>
                      <th className='bg-muted sticky top-0 z-10 px-2 py-1 font-medium'>
                        {t('Purchase price')}
                      </th>
                      <th className='bg-muted sticky top-0 z-10 px-2 py-1 font-medium'>
                        {t('Change')}
                      </th>
                      <th className='bg-muted sticky top-0 z-10 px-2 py-1 font-medium'>
                        {t('Gross margin')}
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {previewItems.map((item) => {
                      const parts: string[] = []
                      if (item.input_per_million_usd != null) {
                        parts.push(
                          `${t('Input')} $${item.input_per_million_usd}/1M`
                        )
                      }
                      if (item.output_per_million_usd != null) {
                        parts.push(
                          `${t('Output')} $${item.output_per_million_usd}/1M`
                        )
                      }
                      if (item.cache_per_million_usd != null) {
                        parts.push(
                          `${t('Cache read')} $${item.cache_per_million_usd}/1M`
                        )
                      }
                      if (item.create_cache_per_million_usd != null) {
                        parts.push(
                          `${t('Cache write')} $${item.create_cache_per_million_usd}/1M`
                        )
                      }
                      const extraDimensions: Array<
                        [number | undefined, string]
                      > = [
                        [item.image_input_per_million_usd, 'Image input'],
                        [item.thinking_input_per_million_usd, 'Thinking input'],
                        [
                          item.thinking_output_per_million_usd,
                          'Thinking output',
                        ],
                        [
                          item.thinking_cache_per_million_usd,
                          'Thinking cache read',
                        ],
                        [
                          item.thinking_create_cache_per_million_usd,
                          'Thinking cache write',
                        ],
                        [
                          item.thinking_image_input_per_million_usd,
                          'Thinking image input',
                        ],
                        [
                          item.multi_input_output_per_million_usd,
                          'Multimodal output',
                        ],
                        [
                          item.thinking_multi_input_output_per_million_usd,
                          'Thinking multimodal output',
                        ],
                      ]
                      for (const [amount, label] of extraDimensions) {
                        if (amount != null) {
                          parts.push(`${t(label)} $${amount}/1M`)
                        }
                      }
                      if (item.per_call_usd != null) {
                        parts.push(`${t('Per call')} $${item.per_call_usd}`)
                      }
                      if (item.per_second_usd != null) {
                        parts.push(`${t('Per second')} $${item.per_second_usd}`)
                      }
                      if (item.per_minute_usd != null) {
                        parts.push(`${t('Per minute')} $${item.per_minute_usd}`)
                      }
                      const salePriceText =
                        parts.length > 0
                          ? parts.join(' · ')
                          : item.billing_expr || '—'
                      const matchedRules = [
                        ...new Set(
                          (item.tiers ?? [])
                            .map((tier) => tier.matched_rule_selector)
                            .filter((value): value is string => Boolean(value))
                        ),
                      ]
                      const ruleDetail = (item.tiers ?? [])
                        .map((tier) =>
                          [
                            tier.range_name,
                            tier.matched_rule_selector,
                            tier.rule_mode,
                            tier.rule_value != null
                              ? String(tier.rule_value)
                              : '',
                          ]
                            .filter(Boolean)
                            .join(' · ')
                        )
                        .join('\n')
                      return (
                        <tr
                          key={`${item.model_name}|${item.provider ?? ''}|${item.region ?? ''}|${item.deployment_id ?? ''}`}
                          className='border-t align-top'
                        >
                          <td className='px-2 py-1'>
                            {item.model_name}
                            {[item.provider, item.region, item.deployment_id]
                              .filter(Boolean)
                              .join(' · ') ? (
                              <span className='text-muted-foreground block text-xs'>
                                {[
                                  item.provider,
                                  item.region,
                                  item.deployment_id,
                                ]
                                  .filter(Boolean)
                                  .join(' · ')}
                              </span>
                            ) : null}
                          </td>
                          <td className='px-2 py-1'>
                            {billingUnitLabel(item.mode)}
                          </td>
                          <td className='px-2 py-1'>{salePriceText}</td>
                          <td
                            className='px-2 py-1'
                            title={ruleDetail || undefined}
                          >
                            {matchedRules.length > 0
                              ? matchedRules.join(', ')
                              : t('base')}
                          </td>
                          <td className='px-2 py-1'>
                            {item.purchase_usd != null
                              ? `$${item.purchase_usd}`
                              : '—'}
                          </td>
                          <td className='px-2 py-1'>
                            {item.change_percent != null
                              ? `${item.change_percent > 0 ? '+' : ''}${item.change_percent.toFixed(1)}%`
                              : '—'}
                          </td>
                          <td
                            className='px-2 py-1'
                            title={
                              item.dimension_margins
                                ?.map(
                                  (margin) =>
                                    `${margin.dimension}: ${
                                      margin.margin_rate != null
                                        ? `${(margin.margin_rate * 100).toFixed(1)}%`
                                        : '—'
                                    }${margin.issue ? ` (${margin.issue})` : ''}`
                                )
                                .join(' · ') || undefined
                            }
                          >
                            {(() => {
                              const issue = item.dimension_margins?.find(
                                (margin) => margin.issue
                              )
                              if (issue) {
                                const labels: Record<string, string> = {
                                  below_min_margin: t('Below minimum margin'),
                                  zero_sale_price: t('Zero sale price'),
                                  purchase_missing: t('Purchase price missing'),
                                }
                                return labels[issue.issue ?? ''] ?? issue.issue
                              }
                              if (
                                item.margin_usd != null &&
                                item.margin_rate != null
                              ) {
                                return `$${item.margin_usd.toFixed(4)} (${(item.margin_rate * 100).toFixed(1)}%)`
                              }
                              return '—'
                            })()}
                          </td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
            ) : null}
            {previewSkipped.length > 0 ? (
              <ul className='text-muted-foreground max-h-48 space-y-0.5 overflow-y-auto'>
                {previewSkipped.map((item) => (
                  <li key={item.model_name}>
                    {item.model_name}: {item.reason}
                  </li>
                ))}
              </ul>
            ) : null}
          </div>
        ) : null}
      </section>

      {!disabled && props.channelId != null ? (
        <ChannelModelPricingSection
          channelId={props.channelId}
          modelMapping={props.modelMapping}
          publishedModels={props.publishedModels}
          channelType={props.channelType}
        />
      ) : null}

      {!props.configureOnly ? (
        <>
          <ChannelPricingScheduleSection
            channelId={props.channelId}
            baseUrl={props.baseUrl}
            show={props.showSchedule !== false}
            channelType={props.channelType}
          />

          <PriceUpdateOverviewPanel />

          {props.channelId != null ? (
            <PriceUpdateRunDetailPanel channelId={props.channelId} />
          ) : null}

          {!disabled && props.channelId != null ? (
            <section className='space-y-2 rounded-lg border p-3'>
              <div className='flex flex-wrap items-center justify-between gap-2'>
                <Label>{t('Pending price reviews')}</Label>
                <span className='text-muted-foreground text-sm'>
                  {reviewsQuery.data?.items?.length ?? 0}
                </span>
              </div>
              {reviewsQuery.data?.items?.length ? (
                <>
                  <ul className='text-muted-foreground space-y-1 text-sm'>
                    {reviewsQuery.data.items.slice(0, 5).map((entry) => (
                      <li
                        key={`${entry.model_name}-${entry.field}-${entry.created_at}`}
                      >
                        {entry.model_name} · {t(entry.field)} ·{' '}
                        {entry.percent.toFixed(1)}%
                      </li>
                    ))}
                  </ul>
                  <div className='flex gap-2'>
                    <Button
                      type='button'
                      size='sm'
                      onClick={() => approveReviews.mutate()}
                      disabled={approveReviews.isPending}
                    >
                      {t('Approve')}
                    </Button>
                    <Button
                      type='button'
                      size='sm'
                      variant='outline'
                      onClick={() => rejectReviews.mutate()}
                      disabled={rejectReviews.isPending}
                    >
                      {t('Reject')}
                    </Button>
                  </div>
                </>
              ) : (
                <p className='text-muted-foreground text-sm'>
                  {t('No pending price reviews.')}
                </p>
              )}
            </section>
          ) : null}

          {!disabled && props.channelId != null ? (
            <section className='space-y-2 rounded-lg border p-3'>
              <div className='flex flex-wrap items-center justify-between gap-2'>
                <div>
                  <Label>{t('Sync diagnostics')}</Label>
                  <p className='text-muted-foreground text-sm'>
                    {t(
                      'Check model discovery, official prices and channel prices independently.'
                    )}
                  </p>
                </div>
                <Button
                  type='button'
                  size='sm'
                  variant='outline'
                  onClick={() => diagnostics.mutate()}
                  disabled={diagnostics.isPending}
                >
                  <Activity className='size-4' />
                  {diagnostics.isPending
                    ? t('Running...')
                    : t('Run diagnostics')}
                </Button>
              </div>
              {diagnostics.data ? (
                <div className='space-y-2'>
                  {[
                    {
                      label: t('Models'),
                      check: diagnostics.data.models,
                      kind: 'models' as const,
                    },
                    {
                      label: t('Official price'),
                      check: diagnostics.data.official_pricing,
                      kind: 'official' as const,
                    },
                    ...(diagnostics.data.official_resolution
                      ? [
                          {
                            label: t('Official source'),
                            check: diagnostics.data.official_resolution,
                            kind: 'resolution' as const,
                          },
                        ]
                      : []),
                    {
                      label: t('Channel price'),
                      check: diagnostics.data.channel_pricing,
                      kind: 'channel' as const,
                    },
                  ].map((item) => (
                    <div
                      key={item.label}
                      className='flex flex-wrap items-center gap-2 text-sm'
                    >
                      <span className='text-muted-foreground w-28 shrink-0'>
                        {item.label}
                      </span>
                      <Badge
                        variant={
                          item.check.status === 'FAILED'
                            ? 'warning'
                            : 'secondary'
                        }
                      >
                        {item.check.status
                          ? t(item.check.status)
                          : t('Unknown')}
                      </Badge>
                      <span className='text-muted-foreground'>
                        {diagnosticMessage(item.check, item.kind, t)}
                      </span>
                    </div>
                  ))}
                  {diagnostics.data.warnings?.map((warning, index) => (
                    <p
                      key={warning}
                      className='text-warning-soft-foreground text-sm'
                    >
                      {diagnosticWarning(
                        diagnostics.data?.warning_codes?.[index],
                        warning,
                        t
                      )}
                    </p>
                  ))}
                </div>
              ) : null}
            </section>
          ) : null}

          {!disabled && parityQuery.data ? (
            <section className='space-y-2 rounded-lg border p-3'>
              <div className='flex flex-wrap items-center justify-between gap-2'>
                <Label>{t('Upstream parity')}</Label>
                <Badge
                  variant={
                    (parityQuery.data.summary?.FULLY_MATCHED ?? 0) ===
                    (parityQuery.data.models?.length ?? 0)
                      ? 'secondary'
                      : 'warning'
                  }
                >
                  {t('{{matched}} / {{total}} fully matched', {
                    matched: parityQuery.data.summary?.FULLY_MATCHED ?? 0,
                    total: parityQuery.data.models?.length ?? 0,
                  })}
                </Badge>
              </div>
              <div className='flex flex-wrap gap-1.5'>
                {Object.entries(parityQuery.data.summary ?? {}).map(
                  ([status, count]) => (
                    <Badge
                      key={status}
                      variant={
                        status === 'FULLY_MATCHED' ? 'secondary' : 'warning'
                      }
                    >
                      {t(status)}: {count}
                    </Badge>
                  )
                )}
              </div>
              {(parityQuery.data.models ?? []).filter(
                (item) => item.status !== 'FULLY_MATCHED'
              ).length ? (
                <ul className='text-muted-foreground space-y-1 text-sm'>
                  {(parityQuery.data.models ?? [])
                    .filter((item) => item.status !== 'FULLY_MATCHED')
                    .slice(0, 8)
                    .map((item) => (
                      <li key={item.model_name}>
                        <span className='text-foreground font-medium'>
                          {item.model_name}
                        </span>{' '}
                        · {t(item.status)}
                        {item.reasons?.[0] ? ` · ${item.reasons[0]}` : ''}
                      </li>
                    ))}
                </ul>
              ) : null}
            </section>
          ) : null}

          {!disabled && reconciliationQuery.data ? (
            <section className='space-y-2 rounded-lg border p-3'>
              <div className='flex flex-wrap items-center justify-between gap-2'>
                <Label>{t('Upstream reconciliation')}</Label>
                <Badge
                  variant={
                    reconciliationQuery.data.status === 'RULES_PASSED'
                      ? 'secondary'
                      : 'warning'
                  }
                >
                  {t(reconciliationQuery.data.status)}
                </Badge>
              </div>
              <div className='text-muted-foreground flex flex-wrap gap-x-4 gap-y-1 text-sm'>
                <span>
                  {t('Rules passed')}:{' '}
                  {reconciliationQuery.data.summary?.RULES_PASSED ?? 0}
                </span>
                <span>
                  {t('Rule failed')}:{' '}
                  {reconciliationQuery.data.summary?.RULE_FAILED ?? 0}
                </span>
                <span>
                  {t('Price changes')}:{' '}
                  {reconciliationQuery.data.price_change_count}
                </span>
                <span>
                  {t('Upstream invoice')}:{' '}
                  {reconciliationQuery.data.upstream_invoice}
                </span>
              </div>
              {reconciliationQuery.data.blocked_reason ? (
                <p className='text-muted-foreground text-sm'>
                  {reconciliationQuery.data.blocked_reason}
                </p>
              ) : null}
              <div className='space-y-2 border-t pt-2'>
                <Label>{t('Import upstream invoice')}</Label>
                <Textarea
                  value={invoiceText}
                  onChange={(event) => setInvoiceText(event.target.value)}
                  placeholder='{"period":"2026-11","rows":[{"model_name":"gpt-4.1","input_tokens":1000,"output_tokens":500,"upstream_cost_usd":0.012}]}'
                  className='min-h-24 font-mono'
                />
                <div className='flex flex-wrap items-center gap-2'>
                  <Button
                    type='button'
                    size='sm'
                    disabled={!invoiceText.trim() || importInvoice.isPending}
                    onClick={() => importInvoice.mutate()}
                  >
                    {t('Import invoice')}
                  </Button>
                  {invoiceResult ? (
                    <span className='text-muted-foreground text-sm'>
                      {t(
                        'Matched {{matched}} · mismatched {{mismatched}} · unmatched {{unmatched}}',
                        {
                          matched: invoiceResult.invoice.matched,
                          mismatched: invoiceResult.invoice.mismatched,
                          unmatched: invoiceResult.invoice.unmatched,
                        }
                      )}{' '}
                      · ${invoiceResult.invoice.total_upstream_usd.toFixed(4)} →
                      ${invoiceResult.invoice.total_uter_usd.toFixed(4)}
                    </span>
                  ) : null}
                </div>
                {(invoiceQuery.data?.length ?? 0) > 0 ? (
                  <ul className='text-muted-foreground space-y-1 text-xs'>
                    {invoiceQuery.data?.map((invoice) => (
                      <li key={invoice.id}>
                        #{invoice.id} · {invoice.period || '—'} ·{' '}
                        {invoice.provider || '—'} · $
                        {invoice.total_upstream_usd.toFixed(4)} → $
                        {invoice.total_uter_usd.toFixed(4)} · {t('Matched')}{' '}
                        {invoice.matched}/{invoice.unmatched}
                      </li>
                    ))}
                  </ul>
                ) : null}
              </div>
              {(reconciliationQuery.data.models ?? []).filter(
                (item) => item.status === 'RULE_FAILED'
              ).length ? (
                <ul className='text-destructive space-y-1 text-sm'>
                  {(reconciliationQuery.data.models ?? [])
                    .filter((item) => item.status === 'RULE_FAILED')
                    .slice(0, 5)
                    .map((item) => (
                      <li key={item.model_name}>
                        {item.model_name}: {item.error}
                      </li>
                    ))}
                </ul>
              ) : null}
            </section>
          ) : null}
          {!disabled && props.channelId != null && auditQuery.data ? (
            <section className='space-y-2 rounded-lg border p-3'>
              <div className='flex flex-wrap items-center justify-between gap-2'>
                <Label>{t('Price source audit')}</Label>
                <Badge
                  variant={
                    auditQuery.data.conflicts.length > 0
                      ? 'warning'
                      : 'secondary'
                  }
                >
                  {authorityText(auditQuery.data.authority)}
                </Badge>
              </div>
              <p className='text-muted-foreground text-sm'>
                {t('{{models}} models · {{conflicts}} conflicts', {
                  models: auditQuery.data.models.length,
                  conflicts: auditQuery.data.conflicts.length,
                })}
              </p>
              {auditQuery.data.conflicts.length > 0 ? (
                <ul className='text-muted-foreground space-y-1 text-sm'>
                  {auditQuery.data.conflicts.slice(0, 5).map((conflict) => (
                    <li key={conflict.model_name}>
                      <span className='text-foreground font-medium'>
                        {conflict.model_name}
                      </span>{' '}
                      · {conflict.channel_status} · {t('takes precedence')}
                    </li>
                  ))}
                </ul>
              ) : (
                <p className='text-muted-foreground text-sm'>
                  {t('No conflicting price sources.')}
                </p>
              )}
            </section>
          ) : null}

          {!disabled && props.channelId != null ? (
            <section className='space-y-2 rounded-lg border p-3'>
              <Label>{t('Recent price changes')}</Label>
              {historyQuery.data?.items?.length ? (
                <ul className='text-muted-foreground space-y-1 text-sm'>
                  {historyQuery.data.items.slice(0, 5).map((entry) => (
                    <li
                      key={`${entry.model_name}-${entry.source}-${entry.changed_at}`}
                      className='flex flex-wrap items-center gap-2'
                    >
                      <span className='min-w-0 flex-1 truncate'>
                        {entry.model_name} · {entry.source} · {entry.changed_at}
                      </span>
                      {entry.id ? (
                        <Button
                          type='button'
                          size='sm'
                          variant='outline'
                          disabled={rollback.isPending}
                          onClick={() => rollback.mutate(entry.id as number)}
                        >
                          {t('Rollback')}
                        </Button>
                      ) : null}
                    </li>
                  ))}
                </ul>
              ) : (
                <p className='text-muted-foreground text-sm'>
                  {t('No price changes yet.')}
                </p>
              )}
            </section>
          ) : null}
        </>
      ) : null}
    </div>
  )
}
