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
import { zodResolver } from '@hookform/resolvers/zod'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import {
  type ComponentProps,
  type ReactNode,
  useEffect,
  useState,
  useMemo,
  useCallback,
  useRef,
} from 'react'
import {
  type Resolver,
  type SubmitErrorHandler,
  useForm,
  useWatch,
} from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import {
  sideDrawerContentClassName,
  sideDrawerFooterClassName,
  sideDrawerFormClassName,
  sideDrawerHeaderClassName,
  sideDrawerSwitchItemClassName,
} from '@/components/drawer-layout'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { JsonCodeEditor } from '@/components/json-code-editor'
import { JsonEditor } from '@/components/json-editor'
import { LearnMore } from '@/components/learn-more'
import { LoadingState } from '@/components/loading-state'
import { MultiSelect } from '@/components/multi-select'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import {
  ArrowRight,
  ArrowLeft,
  ArrowRightLeft,
  PanelLeftOpen,
  AlertCircle,
  CheckCheck,
  ClipboardPaste,
  LoaderCircle,
  Server,
  Sparkles,
  Trash2,
  Copy,
  FileText,
  Eraser,
  Eye,
  RefreshCw,
  Code,
  Route,
  SlidersHorizontal,
  Wand2,
  Workflow,
} from '@/components/ui/hugeicon-adapter'
import { IconBadge, type IconBadgeTone } from '@/components/ui/icon-badge'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { PopoverDescription, PopoverTitle } from '@/components/ui/popover'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import {
  Sheet,
  SheetClose,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { useTheme } from '@/context/theme-provider'
import { SecureVerificationDialog } from '@/features/auth/secure-verification'
import { ChannelEditChangeSummary } from '@/features/channel-settings/components/channel-edit-change-summary'
import { ChannelKeyDisplay } from '@/features/channel-settings/components/channel-key-display'
import { useSystemOptions } from '@/features/system-settings/hooks/use-system-options'
import { useOptionalNumberField } from '@/features/system-settings/utils/numeric-field'
import { PluginIcon } from '@/features/task-plugins/components/plugin-icon'
import { useCopyToClipboard } from '@/hooks/use-copy-to-clipboard'
import { useHiddenClickUnlock } from '@/hooks/use-hidden-click-unlock'
import {
  ADMIN_PERMISSION_ACTIONS,
  ADMIN_PERMISSION_RESOURCES,
  hasPermission,
} from '@/lib/admin-permissions'
import {
  parseChannelConnectionInfo,
  type ChannelConnectionInfo,
} from '@/lib/channel-connection-info'
import { handleServerError } from '@/lib/handle-server-error'
import { randomUUID } from '@/lib/random-id'
import { ROLE } from '@/lib/roles'
import {
  requireServerSuccess,
  createServerError,
  getServerErrorMessage,
} from '@/lib/server-error-message'
import { cn } from '@/lib/utils'
import { useAuthStore } from '@/stores/auth-store'

import {
  setUterMirrorMode,
  setUterRouteMirrorMode,
} from '../../../system-settings/models/lib/bailian-v2-config-api'
import {
  applyBailianCatalog,
  batchChannelModelPricing,
  createChannel,
  createChannelDraft,
  createUterAPIChannels,
  deleteChannel,
  fetchModels,
  getAllModels,
  getChannel,
  getChannelDefaultBaseURLs,
  getChannelModelPricing,
  getChannelUpstreamBillingGroup,
  getGroups,
  getPrefillGroups,
  probeChannelModelSubstitutions,
  type ModelSubstitution,
  getUterAPIPricePreview,
  getUterAPIPricingGroups,
  getTaskPluginOptions,
  getUterRouteEndpoint,
  previewChannelPrices,
  previewSavedChannelPrices,
  syncUterRouteUpstream,
  refreshBailianCatalog,
  refreshCodexCredential,
  saveChannelBatchPricingConfig,
  type ChannelBatchPricingConfig,
  type ChannelPricingSchedule,
  saveChannelUpstreamConsoleCredentials,
  setChannelPricingSchedule,
  syncChannelUpstreamPrices,
  updateChannel,
} from '../../api'
import {
  ADD_MODE_OPTIONS,
  CLAUDE_FIELD_PASSTHROUGH_TYPES,
  CHANNEL_STATUS_LABELS,
  CHANNEL_TYPES,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_OLLAMA,
  CHANNEL_TYPE_OPTIONS,
  CHANNEL_TYPE_TASK_PLUGIN,
  CHANNEL_TYPE_UTER,
  CHANNEL_TYPE_VLLM,
  CHANNEL_TYPE_SGLANG,
  usesBailianCustomWizard,
  CHANNEL_TYPE_WARNINGS,
  ERROR_MESSAGES,
  FIELD_PASSTHROUGH_TYPES,
  FIELD_DESCRIPTIONS,
  FIELD_PLACEHOLDERS,
  MODEL_FETCHABLE_TYPES,
  UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES,
  OPENAI_FIELD_PASSTHROUGH_TYPES,
  isUterCustomWizardChannel,
  usesSixPricePreview,
} from '../../constants'
import { useChannelKeyDisclosure } from '../../hooks/use-channel-key-disclosure'
import {
  useChannelModelDiscovery,
  type ChannelModelDiscoveryRequest,
} from '../../hooks/use-channel-model-discovery'
import { useChannelModelSubstitutions } from '../../hooks/use-channel-model-substitutions'
import { useChannelMutateForm } from '../../hooks/use-channel-mutate-form'
import {
  REDIRECT_PANEL_MIN_VIEWPORT,
  useRedirectPanelPlacement,
} from '../../hooks/use-redirect-panel-placement'
import {
  CHANNEL_FORM_DEFAULT_VALUES,
  isAdvancedCustomLikeChannelType,
  channelFormSchema,
  channelsQueryKeys,
  getAdvancedCustomStats,
  transformChannelToFormDefaults,
  type ChannelFormValues,
  deduplicateKeys,
  getKeyPromptForType,
  parseModelsString,
  formatModelsArray,
  mergeUpstreamModelsWithRedirects,
  normalizeSelectedModelsForRedirect,
  normalizeModelName,
  sortUterapiGroupSlots,
  filterUterapiGroupSlotsForChannelType,
  resolveUterapiPreviewGroup,
  mergeModelMappingPairs,
  type ModelMappingPair,
  extractRedirectModels,
  extractMappingSourceModels,
  hasModelConfigChanged,
  findMissingModelsInMapping,
  validateModelMappingJson,
} from '../../lib'
import { invalidateChannelDerivedQueries } from '../../lib/channel-actions'
import { fetchModelsWithCurrentAddress } from '../../lib/channel-address-refresh'
import {
  channelTypeForProviderTarget as providerTargetChannelType,
  getChannelConfigurationSection,
  getChannelConfigurationState,
  providerTargetFromChannelType,
  shouldFetchCreatePricePreview,
  shouldFetchSavedPricePreview,
  toWizardStep,
  WIZARD_STEP_IDS,
  type ChannelConfigurationStatus,
  type ChannelConfigurationSection,
  type ChannelProviderTarget,
} from '../../lib/channel-configuration'
import { transformFormDataToCreatePayload } from '../../lib/channel-form'
import {
  getChannelPluginExtensions,
  supportsChannelPluginExtensions,
  supportsNewAPIUpstream,
} from '../../lib/channel-plugin-extensions'
import {
  computeProviderDefaults,
  fillIfEmpty,
} from '../../lib/channel-provider-defaults'
import {
  channelProviderGroupForTarget,
  channelProviderSecretOptionKey,
  findSavedKeySourceForGroupWithFallback,
  readChannelProviderConnection,
  resolveProviderAPIKeySources,
  shouldUseProviderLoginURLAsBaseURL,
} from '../../lib/channel-provider-prefill'
import {
  channelPricingIdentityChangedForEdit,
  shouldBlockSubmitForPricing,
} from '../../lib/channel-submit-guard'
import { getChannelTypeConfig } from '../../lib/channel-type-config'
import {
  buildCredentialSlots,
  createCredentialSlot,
  type CredentialKeyMode,
  type CredentialSlot,
} from '../../lib/credential-slots'
import { buildChannelModelOptions } from '../../lib/model-options'
import {
  modelPriceAnomalies,
  selectPricingRowsForReadiness,
  summarizeSelectedPricingReadiness,
} from '../../lib/pricing-readiness'
import {
  collectInvalidStatusCodeEntries,
  collectNewDisallowedStatusCodeRedirects,
} from '../../lib/status-code-risk-guard'
import { readChannelProviderKeyMask } from '../../lib/subscription-credential-mask'
import {
  assessBaseUrlTrust,
  nextTaskPluginBaseUrl,
} from '../../lib/task-plugin-base-url'
import {
  builtinBrandingPairFor,
  getUterapiGroupBranding,
} from '../../lib/uterapi-branding'
import {
  isUterRouteBaseUrl,
  isUterRouteConfiguredBaseUrl,
} from '../../lib/uterroute'
import type { Channel, ChannelModelPricingRecord } from '../../types'
import { BailianChannelPanel } from '../bailian-channel-panel'
import { ChannelBrandingEditor } from '../channel-branding-editor'
import { ChannelConsoleCredentialsSection } from '../channel-console-credentials-section'
import { ChannelPluginExtensions } from '../channel-plugin-extensions'
import { ChannelPricingPanel } from '../channel-pricing-panel'
import { ChannelPricingScheduleSection } from '../channel-pricing-schedule-section'
import { ChannelQuickOptions } from '../channel-quick-options'
import { ChannelTypeLogo } from '../channel-type-badge'
import { useChannels } from '../channels-provider'
import { AdvancedCustomEditorDialog } from '../dialogs/advanced-custom-editor-dialog'
import { ChannelPluginConfigDialog } from '../dialogs/channel-plugin-config-dialog'
import { ConfigureModelsDialog } from '../dialogs/configure-models-dialog'
import { ParamOverrideEditorDialog } from '../dialogs/param-override-editor-dialog'
import {
  PassthroughWarningDialog,
  type PassthroughKind,
} from '../dialogs/passthrough-warning-dialog'
import { StatusCodeRiskDialog } from '../dialogs/status-code-risk-dialog'
import {
  FetchedPricePreview,
  PricePreviewTable,
  SixPricePreviewTable,
} from '../fetched-price-preview'
import {
  ModelMappingBatchDialog,
  type ModelMappingBatchResult,
  type ModelMappingBatchSource,
} from '../model-mapping-batch-dialog'
import {
  ModelMappingEditor,
  type ModelMappingDraftRequest,
} from '../model-mapping-editor'
import { ModelRedirectPanel } from '../model-redirect-panel'
import { PricingReadinessSummary } from '../pricing-readiness-summary'
import { ResponsesWebSocketSetting } from '../responses-websocket-setting'
import { ReviewPriceTable } from '../review-price-table'
import { UpstreamModelSelection } from '../upstream-model-selection'
import {
  UterMirrorModeToggle,
  type UterMirrorBrand,
} from '../uter-mirror-mode-toggle'
import { UterApiPricePreview } from '../uterapi-price-preview'
import { UterRouteChannelPanel } from '../uterroute-channel-panel'
import { UterRouteMirrorModeToggle } from '../uterroute-mirror-mode-toggle'
import {
  ChannelConfiguration,
  ChannelConfigurationStatusIndicator,
} from './channel-configuration'
import { ChannelProviderPicker } from './channel-provider-picker'
import {
  ChannelApiAccessSection,
  ChannelAuthSection,
  ChannelBasicSection,
  ChannelEditorLoadingState,
  ChannelModelsSection,
} from './sections'
import { ChannelModelWeightInline } from './sections/channel-model-weight-inline'

type ChannelMutateDrawerProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  currentRow?: Channel | null
  /**
   * 渠道设置页开启：确认供应商后自动从渠道管理对应分区回显默认值。
   * 其他复用方保持关闭，避免改变既有表单行为。
   */
  autoFillFromProviderSettings?: boolean
}

type ModelMappingGuardrail = {
  invalidJson: boolean
  entries: Array<{ source: string; target: string }>
  missingSourceModels: string[]
  exposedTargetModels: string[]
}

// Helper functions
const createEmptyModelMappingGuardrail = (): ModelMappingGuardrail => ({
  invalidJson: false,
  entries: [],
  missingSourceModels: [],
  exposedTargetModels: [],
})

const formatModelNames = (models: string[]): string =>
  models.map((model) => `"${model}"`).join(', ')

/** 创建向导按实际渠道类型分支；头部/名称/凭据与价格数据均不跨渠道共享。 */
function channelTypeI18nKey(type: number): string {
  return CHANNEL_TYPES[type as keyof typeof CHANNEL_TYPES] || 'Uter-API'
}

// The form type a confirmed provider selection will write. Uter-API / Uter-Router
// are rejected while editing, so they keep the current type here.
function channelTypeForProviderTarget(
  target: ChannelProviderTarget,
  currentType: number
): number {
  if (target.kind === 'builtin') return target.type
  if (target.kind === 'plugin') return CHANNEL_TYPE_TASK_PLUGIN
  return currentType
}

const MODEL_MAPPING_PREVIEW_FALLBACK: Array<{
  source: string
  target: string
}> = [{ source: 'client-model', target: 'upstream-model' }]

const ADVANCED_CUSTOM_ROUTE_TYPE_PREVIEW_LIMIT = 3

// Fallback for create paths that submit before ChannelPricingPanel mounts.
// Uter-owned channels still require a pricing_rule at create time; apply the
// same product default (official × 0.6) inline to keep creation working.
const DEFAULT_WIZARD_PRICING_CONFIG: ChannelBatchPricingConfig = {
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
const SENSITIVE_FORM_FIELDS = [
  'type',
  'base_url',
  'key',
  'openai_organization',
  'other',
  'key_mode',
  'param_override',
  'header_override',
  'settings',
  'setting',
  'advanced_custom',
  'is_enterprise_account',
  'vertex_key_type',
  'vertex_project_id',
  'vertex_api_version',
  'aws_key_type',
  'aws_api_type',
  'azure_responses_version',
  'force_format',
  'thinking_to_content',
  'proxy',
  'http_protocol',
  'http2_connection_shards',
  'tls_insecure_skip_verify',
  'pass_through_body_enabled',
  'responses_websocket_enabled',
  'system_prompt',
  'system_prompt_override',
  'allow_service_tier',
  'disable_store',
  'allow_safety_identifier',
  'allow_include_obfuscation',
  'allow_inference_geo',
  'allow_speed',
  'claude_beta_query',
  'ollama_openai_chat',
  'disable_task_polling_sleep',
  'upstream_model_update_check_enabled',
  'upstream_model_update_auto_sync_enabled',
  'upstream_model_update_ignored_models',
  'console_login_url',
  'console_username',
  'console_password',
] satisfies (keyof ChannelFormValues)[]

const baseChannelFormResolver = zodResolver(channelFormSchema)

function parseSettingsRecord(
  settings: string | undefined
): Record<string, unknown> {
  if (!settings?.trim()) return {}
  try {
    const parsed = JSON.parse(settings)
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return parsed as Record<string, unknown>
    }
  } catch {
    return {}
  }
  return {}
}

function channelConfigurationBlockClassName(
  status: ChannelConfigurationStatus,
  className?: string
) {
  return cn(
    'border-border/60 rounded-lg border p-4 transition-colors',
    status === 'configured' && 'border-primary/35 ring-primary/20 ring-1',
    status === 'error' && 'border-destructive/50 ring-destructive/20 ring-1',
    className
  )
}

function CardHeading(props: {
  title: string
  icon?: ReactNode
  iconTone?: IconBadgeTone
  status?: ChannelConfigurationStatus
}) {
  return (
    <div className='flex items-center gap-3'>
      {props.icon && (
        <IconBadge tone={props.iconTone} size='md'>
          {props.icon}
        </IconBadge>
      )}
      <h3 className='min-w-0 flex-1 text-lg font-semibold'>{props.title}</h3>
      {props.status && (
        <ChannelConfigurationStatusIndicator status={props.status} />
      )}
    </div>
  )
}

function SubHeading(props: {
  title: string
  icon?: ReactNode
  iconTone?: IconBadgeTone
  status?: ChannelConfigurationStatus
}) {
  return (
    <div className='flex items-center gap-2'>
      {props.icon && (
        <IconBadge tone={props.iconTone} size='xs'>
          {props.icon}
        </IconBadge>
      )}
      <h4 className='text-muted-foreground text-sm font-medium uppercase'>
        {props.title}
      </h4>
      {props.status && (
        <ChannelConfigurationStatusIndicator status={props.status} />
      )}
    </div>
  )
}

/** Stable empty list so memoized consumers do not re-run on every render. */
const NO_UPSTREAM_MODELS: string[] = []

// One API key per line; blank lines and duplicates are ignored.
function splitKeyLines(raw: string): string[] {
  return [
    ...new Set(
      raw
        .split('\n')
        .map((value) => value.trim())
        .filter(Boolean)
    ),
  ]
}

function credentialModeDescriptionKey(mode: CredentialKeyMode): string {
  if (mode === 'batch') {
    return 'One key per line, each key creates one channel'
  }
  if (mode === 'multi_to_single') {
    return 'All keys on separate lines share one channel'
  }
  return 'Only the first key is used for a single-key channel'
}

export function ChannelMutateDrawer({
  open,
  onOpenChange,
  currentRow,
  autoFillFromProviderSettings = false,
}: ChannelMutateDrawerProps) {
  // 该向导含大量条件分支、命令式副作用与表单联动，RHF 订阅已统一为 useWatch。
  // 显式声明退出 React Compiler 自动优化：既避免 Compiler 对这类复杂组件
  // 误判（refs/effect/memo 规则），也保持与既有运行时行为完全一致。
  'use no memo'
  const { t } = useTranslation()
  const { resolvedTheme } = useTheme()
  const queryClient = useQueryClient()
  const { setOpen } = useChannels()
  const currentUser = useAuthStore((s) => s.auth.user)
  const canEditSensitive = hasPermission(
    currentUser,
    ADMIN_PERMISSION_RESOURCES.CHANNEL,
    ADMIN_PERMISSION_ACTIONS.SENSITIVE_WRITE
  )
  const canOperateChannel = hasPermission(
    currentUser,
    ADMIN_PERMISSION_RESOURCES.CHANNEL,
    ADMIN_PERMISSION_ACTIONS.OPERATE
  )
  const canBindTaskPlugin = hasPermission(
    currentUser,
    ADMIN_PERMISSION_RESOURCES.TASK_PLUGIN,
    ADMIN_PERMISSION_ACTIONS.BIND
  )
  const canRevealChannelKey = currentUser?.role === ROLE.SUPER_ADMIN
  const [isCodexCredentialRefreshing, setIsCodexCredentialRefreshing] =
    useState(false)
  // 编辑态初始模型列表在 render 期用于展示「原有模型」，必须用 state：
  // ref 在 render 期读取会触发 react(refs)，且 ref 更新不会重渲染。
  const [initialModels, setInitialModels] = useState<string[]>([])
  const initialModelMappingRef = useRef<string>('')
  const initialStatusCodeMappingRef = useRef<string>('')
  const [statusCodeRiskOpen, setStatusCodeRiskOpen] = useState(false)
  const [statusCodeRiskDetailItems, setStatusCodeRiskDetailItems] = useState<
    string[]
  >([])
  const statusCodeRiskResolveRef = useRef<
    ((confirmed: boolean) => void) | null
  >(null)
  const [passthroughWarningKind, setPassthroughWarningKind] =
    useState<PassthroughKind | null>(null)
  const passthroughWarningResolveRef = useRef<
    ((confirmed: boolean) => void) | null
  >(null)
  const channelFormRef = useRef<HTMLFormElement>(null)
  const [modelConfiguration, setModelConfiguration] = useState<{
    pluginKey?: string
  } | null>(null)
  const [paramOverrideEditorOpen, setParamOverrideEditorOpen] = useState(false)
  const [advancedCustomEditorOpen, setAdvancedCustomEditorOpen] =
    useState(false)
  const [clipboardConnectionInfo, setClipboardConnectionInfo] =
    useState<ChannelConnectionInfo | null>(null)
  // 编辑态默认展示后端下发的掩码；点击 Edit 才切换到可输入密钥的文本框。
  // 掩码绝不进入表单值，避免用户直接保存时把星号写成真实密钥。
  const [keyEditorOpen, setKeyEditorOpen] = useState(false)

  const isEditing = Boolean(currentRow)
  // 创建与编辑共用同一套向导，抽屉也必须从同一侧滑入。
  const requestedSide = 'right'
  const [drawerSide, setDrawerSide] = useState<'left' | 'right'>(requestedSide)
  // The parent clears currentRow as soon as closing starts. Keep the last
  // open direction until the next opening, including the entire exit animation.
  if (open && drawerSide !== requestedSide) {
    setDrawerSide(requestedSide)
  }
  const channelId = currentRow?.id ?? null
  const [draftChannelId, setDraftChannelId] = useState<number | null>(null)
  const draftChannelIdRef = useRef<number | null>(null)
  const draftPromiseRef = useRef<Promise<number> | null>(null)
  // One stable key per draft session. The backend reuses an existing draft
  // carrying the same key, so a remount/retry cannot produce duplicate drafts.
  const draftIdempotencyKeyRef = useRef<string | null>(null)
  if (draftIdempotencyKeyRef.current === null) {
    draftIdempotencyKeyRef.current = randomUUID()
  }
  // Draft creation only happens inside the submit pipeline now, so its
  // progress and failure are surfaced there instead of being pre-created while
  // the operator fills the form.
  const effectiveChannelId = channelId ?? draftChannelId
  // Uter-Router 纯镜像模式：默认开启，运营可手工关闭。创建态没有渠道 id，
  // 开关只暂存意图，提交成功拿到新渠道 id 后再写入；编辑态由 Toggle 读写后端。
  const [uterRouteMirrorMode, setUterRouteMirrorModeState] = useState(true)
  const sensitiveLocked = isEditing && !canEditSensitive
  // 自动发现「只触发一次」守卫用 state：effect 内读写 ref 会触发
  // react(immutability)，state 守卫语义等价且能被 Compiler 正确追踪。
  // 声明必须早于下方 reset effect，否则初始化期访问会形成 TDZ。
  const [autoDiscoveryDone, setAutoDiscoveryDone] = useState(false)
  useEffect(() => {
    if (open && !isEditing) {
      // oxlint-disable-next-line react/set-state-in-effect -- wizard state-machine reset on open/provider change; React Compiler lint advisory only, no runtime behavior change
      setDraftChannelId(null)
      draftChannelIdRef.current = null
      draftPromiseRef.current = null
      draftIdempotencyKeyRef.current = randomUUID()
      setAutoDiscoveryDone(false)
      setUterRouteMirrorModeState(true)
    }
  }, [open, isEditing])
  const [providerTarget, setProviderTarget] =
    useState<ChannelProviderTarget | null>(null)
  // 派生值直接用 const；event callback 捕获当前渲染的值，语义与旧 ref 一致
  // （旧实现每次渲染都覆盖 ref，回调读到的就是最近一次渲染的值）。
  const managedCredentials = providerTarget?.kind === 'uterapi' && !isEditing
  // One row per upstream group. Each row carries its own key mode so a single
  // submission can create channels for several groups with different keys.
  const [credentialSlots, setCredentialSlots] = useState<CredentialSlot[]>([
    createCredentialSlot(),
  ])
  const [uterapiGroupName, setUterapiGroupName] = useState('')
  // Uter-API 的分组 logo 只是新建渠道的初始值。只有当前 logo 为空、或仍是
  // 上一次按分组自动写入的值时才随分组切换；用户手工填过的 logo 永不覆盖。
  const autoBrandingLogoRef = useRef<{ light: string; dark: string } | null>(
    null
  )
  // 定价面板把当前规则快照交给抽屉：主保存时兜底落库，避免用户改完立刻
  // 点保存时 600ms 防抖尚未触发、规则从未写入后端（重开显示默认 0.6）。
  // The pricing panel stages its rule here on mount so a fast save still
  // persists it. Create paths fall back to DEFAULT_WIZARD_PRICING_CONFIG when
  // the panel never mounted.
  const pricingConfigSnapshotRef = useRef<ChannelBatchPricingConfig | null>(
    null
  )
  // 定价面板把规则快照交给抽屉，保存路径用 ref 读取；确认页已不再展示
  // 定价摘要，因此这里只保留 setter 以维持面板回调契约。
  const [pricingConfigForReview, setPricingConfigForReview] =
    useState<ChannelBatchPricingConfig | null>(null)
  const handlePricingConfigSnapshot = useCallback(
    (config: ChannelBatchPricingConfig) => {
      pricingConfigSnapshotRef.current = config
      setPricingConfigForReview(config)
    },
    []
  )
  // Automatic-update cadence is staged locally and committed with the channel
  // save. Editing must not write it earlier, and creation has no row yet.
  const scheduleDraftRef = useRef<ChannelPricingSchedule | null>(null)
  const handleScheduleSnapshot = useCallback(
    (schedule: ChannelPricingSchedule) => {
      scheduleDraftRef.current = schedule
    },
    []
  )
  // Strict save mode stages Apply instead of rewriting price rows. The parent
  // runs it right after the channel update succeeds.
  const pendingPricingApplyRef = useRef<
    Parameters<typeof batchChannelModelPricing>[1] | null
  >(null)
  const handleDeferPricingApply = useCallback(
    (payload: Parameters<typeof batchChannelModelPricing>[1]) => {
      pendingPricingApplyRef.current = payload
    },
    []
  )
  // The operator may change the rule after pressing Apply but before saving
  // the channel. Drop the stale staged payload so the save executes exactly
  // the rule that is persisted, not an earlier one.
  const handlePricingRuleInvalidated = useCallback(() => {
    pendingPricingApplyRef.current = null
  }, [])
  // Console login credentials are encrypted by their dedicated endpoint, so
  // they cannot ride on the generic channel PUT. Editing stages them here and
  // writes only when the operator saves the channel.
  const consoleCredentialsDraftRef = useRef<{
    login_url: string
    username: string
    password: string
  } | null>(null)
  const isBailianTarget =
    providerTarget?.kind === 'builtin' &&
    usesBailianCustomWizard(providerTarget.type)
  const isUterRouteCredentialTarget = providerTarget?.kind === 'uterroute'
  const isProviderManagedCredentialTarget =
    providerTarget?.kind === 'uterapi' ||
    isBailianTarget ||
    isUterRouteCredentialTarget
  // 五个品牌渠道映射到渠道管理五个独立分区；必须在系统设置查询和密钥来源
  // 解析之前确定，否则 1003/1004 仍会误用订阅分区的密钥。
  const providerGroup = useMemo(
    () => channelProviderGroupForTarget(providerTarget),
    [providerTarget]
  )
  // 系统设置里三类托管渠道已存的连接信息（登录地址/用户名/API 地址）与 key
  // 掩码（浏览器拿不到明文）。新建态用于「留空将使用系统设置中的 key」提示；
  // 编辑态同样需要它：连接区与控制台区的「从系统设置自动填入」按钮在此读取
  // 已存连接信息。若仅因编辑态禁用查询，按钮点击会拿到空 options 并误报
  // 「系统设置仍在加载中」。掩码提示本身已各自用 !isEditing 门控，不会误显。
  const systemOptionsQuery = useSystemOptions(
    open && isProviderManagedCredentialTarget
  )
  // 系统设置里每个上游分组各存一把密钥；提示区、自动回显与提交兜底都必须
  // 按当前渠道所属分区和分组取对应来源，不能汇总所有分组后猜测。
  const providerKeySources = useMemo(
    () =>
      providerGroup
        ? resolveProviderAPIKeySources(
            systemOptionsQuery.data?.data,
            providerGroup
          )
        : [],
    [providerGroup, systemOptionsQuery.data]
  )
  // 渠道管理（System Settings → Channels）里该分区保存的槽位模式。创建向导的
  // 「添加模式」必须跟随它：运营把优特-Router 配成多密钥，创建渠道时就要默认
  // 多密钥，而不是永远落回单密钥。顶层旧密钥没有槽位元数据，mode 为空串，此时
  // 保持单密钥，避免凭空把一条密钥当成多密钥渠道。
  const providerSavedCredentialMode = useMemo<CredentialKeyMode | null>(() => {
    const source = providerKeySources[0]
    if (!source) return null
    if (source.mode === 'batch' || source.mode === 'multi_to_single') {
      return source.mode
    }
    return 'single'
  }, [providerKeySources])
  const featuredKeyMask = useMemo(
    () => readChannelProviderKeyMask(systemOptionsQuery.data?.data, 'featured'),
    [systemOptionsQuery.data]
  )
  // The Uter-Bailian brand (1005) reads its own credential group. Legacy Ali (17)
  // reverted to new-api logic and no longer has a managed credential group.
  const bailianCredentialPrefix = 'uterbailian'
  const bailianKeyMask = useMemo(
    () =>
      readChannelProviderKeyMask(
        systemOptionsQuery.data?.data,
        bailianCredentialPrefix
      ),
    [systemOptionsQuery.data, bailianCredentialPrefix]
  )
  const [choosingProvider, setChoosingProvider] = useState(true)
  const [pluginSettingsOpen, setPluginSettingsOpen] = useState(false)
  const [closeConfirm, setCloseConfirm] = useState(false)
  const [configurationSection, setConfigurationSection] =
    useState<ChannelConfigurationSection>('connection')
  const [showDraftPricing, setShowDraftPricing] = useState(false)
  const [pricingSubmitBlocked, setPricingSubmitBlocked] = useState(false)
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect -- wizard state-machine reset on open/provider change; React Compiler lint advisory only, no runtime behavior change
    if (open) setPricingSubmitBlocked(false)
  }, [open])
  // Editing keeps the saved-settings discovery path until the operator
  // confirms a different provider on the picker. Remember the type loaded from
  // the channel so merely opening/closing the drawer never changes that path.
  const initialLoadedTypeRef = useRef<number | null>(null)
  const [editedProviderTypeChanged, setEditedProviderTypeChanged] =
    useState(false)
  const editedTypeDiscoveryRef = useRef<number | null>(null)
  const [pendingErrorFocus, setPendingErrorFocus] = useState<string | null>(
    null
  )
  const [mappingDraftRequest, setMappingDraftRequest] =
    useState<ModelMappingDraftRequest | null>(null)
  const mappingDraftTokenRef = useRef(0)
  const [batchMapping, setBatchMapping] = useState<{
    source: ModelMappingBatchSource
  } | null>(null)
  const [redirectPanelOpen, setRedirectPanelOpen] = useState(false)
  const [redirectSyncModels, setRedirectSyncModels] = useState(true)
  const syncedAliasesRef = useRef(new Set<string>())
  const syncedTargetsRef = useRef(new Set<string>())
  const [viewportWide, setViewportWide] = useState(
    () => window.innerWidth >= REDIRECT_PANEL_MIN_VIEWPORT
  )
  useEffect(() => {
    const update = () =>
      setViewportWide(window.innerWidth >= REDIRECT_PANEL_MIN_VIEWPORT)
    update()
    window.addEventListener('resize', update)
    return () => window.removeEventListener('resize', update)
  }, [])
  const redirectPanelPlacement = useRedirectPanelPlacement(
    channelFormRef,
    redirectPanelOpen && viewportWide,
    drawerSide
  )
  const redirectPanelActive =
    redirectPanelOpen && viewportWide && redirectPanelPlacement !== null
  // 编辑与创建走完全相同的流程：先确认供应商，再进入六步骤向导。
  // 无敏感字段写入权限的编辑者直接进入只读配置，避免被禁用选项卡住。
  const showProviderPicker =
    choosingProvider &&
    (!isEditing || Boolean(providerTarget)) &&
    (canEditSensitive || !isEditing)
  const providerDisplayRef = useRef<HTMLDivElement>(null)
  const previousProviderPicker = useRef(false)
  useEffect(() => {
    if (open && previousProviderPicker.current && !showProviderPicker) {
      providerDisplayRef.current?.focus({ preventScroll: true })
    }
    previousProviderPicker.current = showProviderPicker
  }, [open, showProviderPicker])
  const loadedForm = useRef<{ channelId: number; snapshot: string } | null>(
    null
  )
  // 创建态表单只在本会话首次打开时初始化一次。切步骤、草稿 channelId 变化、
  // channelData 引用变化都不得 reset —— 否则运营填好的 Base URL / 名称 / 密钥
  // 会在切换向导步骤后被清空（SOP 里"切 tab 会清空 API 地址"的根因）。
  const createInitOpenRef = useRef(false)

  const { data: defaultBaseURLs } = useQuery({
    queryKey: channelsQueryKeys.defaultBaseURLs(),
    // Optional hints must not trigger the global error-page redirect.
    queryFn: () => getChannelDefaultBaseURLs().catch(() => null),
    enabled: open,
    staleTime: 5 * 60 * 1000,
  })

  // Fetch channel details if editing
  const {
    data: channelData,
    isLoading: isChannelLoading,
    isError: isChannelError,
    error: channelError,
    refetch: refetchChannel,
  } = useQuery({
    queryKey: channelsQueryKeys.detail(channelId || 0),
    queryFn: async () => requireServerSuccess(await getChannel(channelId || 0)),
    enabled: open && isEditing && Boolean(channelId),
    meta: { errorToast: false },
  })

  // Fetch available groups
  const { data: groupsData, isLoading: isLoadingGroups } = useQuery({
    queryKey: ['groups'],
    queryFn: async () => requireServerSuccess(await getGroups()),
    enabled: open && !showProviderPicker,
  })

  // Fetch all available models
  const { data: allModelsData } = useQuery({
    queryKey: ['channel-setting-channel_models'],
    queryFn: async () => requireServerSuccess(await getAllModels()),
    enabled: open && !showProviderPicker,
  })

  // Fetch prefill model groups
  const { data: prefillGroupsData } = useQuery({
    queryKey: ['prefill_groups', 'model'],
    queryFn: async () => requireServerSuccess(await getPrefillGroups('model')),
    enabled: open && !showProviderPicker,
  })

  const { copyToClipboard } = useCopyToClipboard()

  const {
    channelKey,
    isChannelKeyLoading,
    handleRevealKey,
    handleRevealProviderCredential,
    verification,
  } = useChannelKeyDisclosure(open, channelId)

  // 后端下发的逐行脱敏密钥：默认即可展示星号，无需二次验证（与 API 密钥列表一致）。
  const maskedKey = channelData?.data?.masked_key ?? null
  const maskedKeyLines = maskedKey
    ? maskedKey
        .split('\n')
        .map((line) => line.trim())
        .filter(Boolean)
    : []
  // 后端脱敏后只在 settings 里保留 has_password 标记，用它显示"已存密码"星号。
  const consoleHasPassword = (() => {
    const raw = channelData?.data?.settings
    if (!raw) return false
    try {
      const parsed = JSON.parse(raw) as {
        upstream_console?: { has_password?: boolean }
      }
      return parsed.upstream_console?.has_password === true
    } catch {
      return false
    }
  })()

  // Check if this is a multi-key channel
  const isMultiKeyChannel =
    isEditing && channelData?.data?.channel_info?.is_multi_key === true

  // Uter-API owns its gateway address and credentials in server-side options.
  // The shared schema still requires base_url/key for generic New API channels,
  // so strip only those two issues while this managed create flow is active.
  const channelFormResolver = useCallback<Resolver<ChannelFormValues>>(
    async (values, context, options) => {
      const result = await baseChannelFormResolver(values, context, options)
      if (!managedCredentials || !result.errors) {
        return result
      }
      const errors = { ...result.errors }
      delete errors.key
      delete errors.base_url
      if (Object.keys(errors).length === 0) {
        return { values, errors: {} }
      }
      return { values: {}, errors }
    },
    [managedCredentials]
  )

  // Form setup
  const form = useForm<ChannelFormValues>({
    resolver: channelFormResolver,
    defaultValues: CHANNEL_FORM_DEFAULT_VALUES,
  })

  // 按上游分组家族更新渠道 logo，创建态与编辑态共用。
  // 仅在 logo 为空、或仍是本渠道按分组自动写入的值时才更新；用户手填的
  // 自定义 logo 永不覆盖（autoBrandingLogoRef 为 null 且值非空即判定手填）。
  const applyUterapiGroupBranding = useCallback(
    (groupKey: string) => {
      const branding = groupKey ? getUterapiGroupBranding(groupKey) : null
      const light = form.getValues('branding_logo')?.trim() ?? ''
      const dark = form.getValues('branding_logo_dark')?.trim() ?? ''
      const auto = autoBrandingLogoRef.current
      const stillAutoOwned = auto
        ? light === auto.light && dark === auto.dark
        : !light && !dark
      if (!stillAutoOwned) return
      const nextLight = branding?.logo ?? ''
      const nextDark = branding?.logoDark ?? ''
      form.setValue('branding_logo', nextLight, {
        shouldDirty: true,
        shouldValidate: true,
      })
      form.setValue('branding_logo_dark', nextDark, {
        shouldDirty: true,
        shouldValidate: true,
      })
      autoBrandingLogoRef.current = branding
        ? { light: nextLight, dark: nextDark }
        : null
    },
    [form]
  )

  // Read formState during render so React Hook Form subscribes the drawer to
  // dirty-state updates. Reading it only inside a callback yields a stale value.
  const formIsDirty = form.formState.isDirty

  // Optional numeric fields: blank must stay blank instead of collapsing to 0.
  const priorityField = useOptionalNumberField(form, 'priority')
  const weightField = useOptionalNumberField(form, 'weight')

  // Watch values once for conditional fields and configuration indicators.
  // 无参 form.watch() 会返回不可安全 memoize 的函数（react(incompatible-library)）；
  // useWatch 订阅全量字段是等价替代。它返回 DeepPartial，但订阅的是整个表单，
  // 运行时字段与 form.watch() 一致，断言回完整类型以保持下游既有类型契约。
  const formValues = useWatch({
    control: form.control,
  }) as ChannelFormValues
  const multiKeyMode = formValues.multi_key_mode
  const multiKeyType = formValues.multi_key_type
  const keyMode = formValues.key_mode
  const currentGroups = formValues.group
  const currentType = formValues.type
  // Only channel types 1001-1005 keep Uter's six-step pricing wizard. Every other
  // type must render the upstream new-api four-step configuration, including
  // every slot injected into it by this shared drawer.
  const isUterWizardChannel = isUterCustomWizardChannel(currentType)
  const baseUrlPlaceholder = [CHANNEL_TYPE_VLLM, CHANNEL_TYPE_SGLANG].includes(
    currentType
  )
    ? t(
        getChannelTypeConfig(currentType).hints?.baseUrl ||
          FIELD_PLACEHOLDERS.BASE_URL
      )
    : defaultBaseURLs?.[currentType] || t(FIELD_PLACEHOLDERS.BASE_URL)
  const currentStatus = formValues.status
  const currentBaseUrl = formValues.base_url
  const currentTaskPluginKey = formValues.task_plugin_key
  const currentTaskExtendPluginKeys = formValues.task_extend_plugin_keys
  const currentKey = formValues.key
  const isUterApiTarget = providerTarget?.kind === 'uterapi'
  const activeUterAPIType = providerTargetChannelType(providerTarget)
  // Uter-API billing groups are operational data: the gateway can add, rename
  // or retire groups without a code release. Read them from the same upstream
  // catalogue the create flow validates against, never from a hard-coded list.
  const uterapiGroupsQuery = useQuery({
    queryKey: ['channel-setting-uterapi-pricing-groups', activeUterAPIType],
    queryFn: async () => {
      const response = requireServerSuccess(
        await getUterAPIPricingGroups(activeUterAPIType ?? undefined)
      )
      return response.data?.groups ?? []
    },
    // Editing an existing Uter-API channel also needs the group list: the
    // edit view renders the group selector so the operator can see/change the
    // upstream billing group bound to the channel.
    enabled: open && isUterApiTarget,
    staleTime: 5 * 60 * 1000,
    retry: false,
    meta: { errorToast: false },
  })
  // Upstream billing group bound to the channel being edited. The backend
  // stores it per channel (GenericUpstreamBillingGroups), not on the channel
  // row itself, so the edit view must read it through its dedicated endpoint.
  const editingBillingGroupQuery = useQuery({
    queryKey: ['channel-setting-channel-upstream-billing-group', channelId],
    queryFn: async () => {
      if (channelId == null) return ''
      const response = await getChannelUpstreamBillingGroup(channelId)
      return response.data?.group ?? ''
    },
    enabled: open && isEditing && isUterApiTarget && channelId != null,
    staleTime: 0,
    retry: false,
    meta: { errorToast: false },
  })
  const allUterapiGroupSlots = useMemo(
    () =>
      sortUterapiGroupSlots(
        (uterapiGroupsQuery.data ?? []).map((group) => ({
          name: `Uter-API-${group.key}`,
          label: group.name || group.key,
          group: group.key,
        }))
      ),
    [uterapiGroupsQuery.data]
  )
  // 品牌渠道只经营自己的模型家族：Uter-GPT → Codex，Uter-Claude → Claude Code。
  // 上游目录对三个品牌是同一份全量清单，必须在这里收窄，否则下拉混入其他
  // 家族、默认值也会落到排序最靠前的 Claude Code 档。Uter-API(1001) 不过滤。
  const brandFilteredGroupSlots = useMemo(
    () =>
      filterUterapiGroupSlotsForChannelType(
        allUterapiGroupSlots,
        activeUterAPIType ?? undefined
      ),
    [allUterapiGroupSlots, activeUterAPIType]
  )
  // 仅编辑态：存量渠道可能绑定了已不在本品牌家族内的历史分组。把凭证槽位
  // 当前选中的分组补回选项，保证回显可读名称而不是裸 value。创建态切换品牌
  // 时必须严格只显示本品牌家族，绝不能把上一品牌残留的分组补回下拉。
  const uterapiGroupSlots = useMemo(() => {
    if (!isEditing) return brandFilteredGroupSlots
    const selectedNames = new Set(
      credentialSlots.map((slot) => slot.groupName).filter(Boolean)
    )
    const missing = allUterapiGroupSlots.filter(
      (slot) =>
        selectedNames.has(slot.name) && !brandFilteredGroupSlots.includes(slot)
    )
    return missing.length
      ? [...brandFilteredGroupSlots, ...missing]
      : brandFilteredGroupSlots
  }, [
    allUterapiGroupSlots,
    brandFilteredGroupSlots,
    credentialSlots,
    isEditing,
  ])
  const selectedUterapiGroupKey = resolveUterapiPreviewGroup(
    uterapiGroupName,
    credentialSlots,
    uterapiGroupSlots
  )
  // 编辑态的上游分组独立存储：创建态用 slot.name（Uter-API-<key>），编辑态
  // 直接保存 group key，二者互斥。用户改过之后不再被异步读取结果覆盖。
  const [editingBillingGroup, setEditingBillingGroup] = useState('')
  const [editingBillingGroupTouched, setEditingBillingGroupTouched] =
    useState(false)
  useEffect(() => {
    if (!open) {
      // oxlint-disable-next-line react/set-state-in-effect -- wizard state-machine reset on open/provider change; React Compiler lint advisory only, no runtime behavior change
      setEditingBillingGroupTouched(false)
      setEditingBillingGroup('')
    }
  }, [open, channelId])
  useEffect(() => {
    if (editingBillingGroupTouched) return
    // oxlint-disable-next-line react/set-state-in-effect -- wizard state-machine reset on open/provider change; React Compiler lint advisory only, no runtime behavior change
    setEditingBillingGroup(editingBillingGroupQuery.data ?? '')
  }, [editingBillingGroupQuery.data, editingBillingGroupTouched])
  // 编辑态已绑定的上游分组可能已从当前 upstream 目录移除。若它不在选项列表
  // 里，Base UI 会直接显示原始 value（Uter-API-<key>）而非分组名。参照 Uter
  // Route 面板：把当前分组补进选项，保证存量渠道永远能回显可读名称。
  const editGroupSlots = useMemo(() => {
    if (!editingBillingGroup) return uterapiGroupSlots
    if (uterapiGroupSlots.some((slot) => slot.group === editingBillingGroup)) {
      return uterapiGroupSlots
    }
    return [
      ...uterapiGroupSlots,
      {
        name: `Uter-API-${editingBillingGroup}`,
        label: editingBillingGroup,
        group: editingBillingGroup,
      },
    ]
  }, [uterapiGroupSlots, editingBillingGroup])
  const isUterRouteTarget = providerTarget?.kind === 'uterroute'
  const isBailianProvider = usesBailianCustomWizard(currentType)
  const uterRouteEndpointQuery = useQuery({
    queryKey: ['channel-setting-uterroute-endpoint'],
    queryFn: getUterRouteEndpoint,
    staleTime: Infinity,
    retry: false,
    meta: { errorToast: false },
  })
  const isUterRouteProvider =
    isUterRouteTarget ||
    currentType === CHANNEL_TYPE_UTER_ROUTE ||
    (isAdvancedCustomLikeChannelType(currentType) &&
      (uterRouteEndpointQuery.data?.base_url
        ? isUterRouteConfiguredBaseUrl(
            currentBaseUrl,
            uterRouteEndpointQuery.data.base_url
          )
        : isUterRouteBaseUrl(
            currentBaseUrl,
            uterRouteEndpointQuery.data?.host
          )))
  // 纯镜像模式适用的品牌：Uter-Claude / Uter-GPT 与 Uter-Router 共用开关语义
  // 与同一份 option。三个品牌互斥显示，共用同一份暂存 state。
  const mirrorBrand: UterMirrorBrand | null = (() => {
    if (isUterRouteProvider) return 'router'
    if (!isUterApiTarget) return null
    if (activeUterAPIType === CHANNEL_TYPE_UTER_CLAUDE) return 'claude'
    if (activeUterAPIType === CHANNEL_TYPE_UTER_GPT) return 'gpt'
    return null
  })()
  // Providers whose catalog and prices can be read automatically run the whole
  // pipeline during creation; only credentials still need the operator.
  const canAutoProvision =
    !isEditing &&
    !isUterApiTarget &&
    MODEL_FETCHABLE_TYPES.has(currentType) &&
    !isBailianProvider &&
    !isUterRouteProvider

  // Validation still speaks the internal section names; map them onto the
  // six wizard tabs so a focused field is never hidden in an unreachable tab.
  // Price fields resolve to the Prices & Pricing step and upstream model
  // detection to Detection & Updates, each now a first-class tab.
  const resolveStepSection = useCallback(
    (
      section: ChannelConfigurationSection,
      field?: string
    ): ChannelConfigurationSection => {
      if (field?.startsWith('upstream_model_update')) return 'auto_update'
      return toWizardStep(section)
    },
    []
  )
  // Routing & Mapping and Request & Response are first-class tabs in the
  // six-step wizard; there is no collapse coordination required.
  const [expandedAdvancedBlocks, setExpandedAdvancedBlocks] = useState<
    Partial<Record<'routing' | 'request', boolean>>
  >({})
  const openAdvancedBlock = useCallback(
    (block: 'routing' | 'request') => {
      setConfigurationSection(block)
      setExpandedAdvancedBlocks((previous) =>
        previous[block] ? previous : { ...previous, [block]: true }
      )
    },
    [setConfigurationSection, setExpandedAdvancedBlocks]
  )
  const onAdvancedBlockChange = useCallback(
    (block: 'routing' | 'request', expanded: boolean) => {
      setExpandedAdvancedBlocks((previous) => ({
        ...previous,
        [block]: expanded,
      }))
    },
    [setExpandedAdvancedBlocks]
  )
  const currentModels = formValues.models
  const currentModelMapping = formValues.model_mapping
  const awsKeyType = formValues.aws_key_type
  const vertexKeyType = formValues.vertex_key_type
  const currentSettings = formValues.settings
  const currentAdvancedCustom = formValues.advanced_custom
  const currentHeaderOverride = formValues.header_override
  const currentProxy = formValues.proxy
  const currentPricingEngine = formValues.pricing_engine || 'inherit'
  const currentHttpProtocol = formValues.http_protocol
  const {
    unlocked: doubaoApiEditUnlocked,
    handleClick: handleApiConfigSecretClick,
    reset: resetDoubaoApiUnlock,
  } = useHiddenClickUnlock({
    requiredClicks: 10,
    disabled: currentType !== 45 || sensitiveLocked,
    onUnlock: () => {
      toast.info(t('Doubao custom API address editing unlocked'))
    },
  })

  useEffect(() => {
    if (!open) {
      resetDoubaoApiUnlock()
    }
  }, [open, resetDoubaoApiUnlock])

  const applyConnectionInfo = useCallback(
    (connectionInfo: ChannelConnectionInfo) => {
      form.setValue('key', connectionInfo.key, {
        shouldDirty: true,
        shouldValidate: true,
      })
      form.setValue('base_url', connectionInfo.url, {
        shouldDirty: true,
        shouldValidate: true,
      })
      setClipboardConnectionInfo(null)
      toast.success(t('Connection info filled in'))
    },
    [form, t]
  )

  const pasteConnectionInfoFromClipboard = useCallback(async () => {
    if (typeof navigator === 'undefined' || !navigator.clipboard?.readText) {
      toast.error(t('Unable to read clipboard'))
      return
    }

    try {
      const text = await navigator.clipboard.readText()
      const parsed = parseChannelConnectionInfo(text)
      if (parsed) {
        applyConnectionInfo(parsed)
        return
      }
      toast.info(t('No connection info found in clipboard'))
    } catch {
      toast.error(t('Unable to read clipboard'))
    }
  }, [applyConnectionInfo, t])

  useEffect(() => {
    if (!open || showProviderPicker || (isEditing && !canEditSensitive)) {
      // oxlint-disable-next-line react/set-state-in-effect -- wizard state-machine reset on open/provider change; React Compiler lint advisory only, no runtime behavior change
      setClipboardConnectionInfo(null)
      return
    }

    if (typeof navigator === 'undefined' || !navigator.clipboard?.readText) {
      return
    }

    let cancelled = false
    void navigator.clipboard
      .readText()
      .then((text) => {
        if (cancelled) return
        setClipboardConnectionInfo(parseChannelConnectionInfo(text))
      })
      .catch(() => {
        /* Clipboard detection is best-effort on drawer open. */
      })

    return () => {
      cancelled = true
    }
  }, [canEditSensitive, isEditing, open, showProviderPicker])

  // Helper computed values
  const isBatchMode =
    multiKeyMode === 'batch' || multiKeyMode === 'multi_to_single'
  const isChannelDetailLoading = isEditing && isChannelLoading
  const supportsMultiKeyAddMode =
    currentType !== 57 && !(currentType === 41 && vertexKeyType === 'api_key')
  const addModeOptions = useMemo(
    () =>
      supportsMultiKeyAddMode
        ? ADD_MODE_OPTIONS
        : ADD_MODE_OPTIONS.filter((option) => option.value === 'single'),
    [supportsMultiKeyAddMode]
  )

  const advancedCustomStats = useMemo(
    () => getAdvancedCustomStats(currentAdvancedCustom),
    [currentAdvancedCustom]
  )
  const advancedCustomRouteTypeLabels =
    advancedCustomStats.routeTypeLabels.slice(
      0,
      ADVANCED_CUSTOM_ROUTE_TYPE_PREVIEW_LIMIT
    )
  const hiddenAdvancedCustomRouteTypeCount =
    advancedCustomStats.routeTypeLabels.length -
    advancedCustomRouteTypeLabels.length
  const advancedCustomRouteTypeTitle =
    hiddenAdvancedCustomRouteTypeCount > 0
      ? advancedCustomStats.routeTypeLabels.join(', ')
      : undefined

  // Get all models list. Fail closed to an empty candidate list when the API
  // payload is not an array: a non-array `data` used to crash the whole drawer
  // on open with "?.data?.map is not a function" (double-wrapped `data.data`).
  const allModelsList = useMemo(
    () =>
      Array.isArray(allModelsData?.data)
        ? allModelsData.data.map((model) => model.id).filter(Boolean)
        : [],
    [allModelsData]
  )

  // Get basic models for the current channel type
  const basicModels = useMemo(() => {
    if (!allModelsList.length) return []
    // Filter models based on common patterns for specific types
    if (currentType === 1) {
      return allModelsList.filter(
        (model) => model.startsWith('gpt-') || model.startsWith('text-')
      )
    }
    return allModelsList
  }, [allModelsList, currentType])

  // Get prefill groups
  const prefillGroups = useMemo(
    () => prefillGroupsData?.data || [],
    [prefillGroupsData]
  )

  // Transform groups to multi-select options
  const groupOptions = useMemo(() => {
    if (!groupsData?.data) return []
    const allGroups = new Set([...groupsData.data, ...(currentGroups || [])])
    return [...allGroups].map((group) => ({
      value: group,
      label: group,
    }))
  }, [groupsData, currentGroups])

  // Parse current models as array
  const currentModelsArray = useMemo(
    () => parseModelsString(currentModels),
    [currentModels]
  )

  // 模型替换证据有两条来源：已保存渠道读取真实计费日志（零额外 token），
  // 草稿或需要复核时由操作员显式点击探测（每次都会产生极小上游调用）。
  const [probedSubstitutions, setProbedSubstitutions] = useState<
    ModelSubstitution[]
  >([])
  const [isProbingSubstitutions, setIsProbingSubstitutions] = useState(false)
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect -- wizard state-machine reset on open/provider change; React Compiler lint advisory only, no runtime behavior change
    setProbedSubstitutions([])
  }, [open, effectiveChannelId])
  const { substitutionMap: loggedSubstitutionMap } =
    useChannelModelSubstitutions(effectiveChannelId, open)
  const substitutionMap = useMemo(() => {
    const map: Record<string, string> = { ...loggedSubstitutionMap }
    for (const item of probedSubstitutions) {
      const key = normalizeModelName(item.requested_model)
      if (key && item.returned_model) map[key] = item.returned_model
    }
    return map
  }, [loggedSubstitutionMap, probedSubstitutions])

  // Shares the panel's cache key so the readiness summary and the inline
  // preview table see the same rows the operator just fetched.
  const pricingReadinessQuery = useQuery({
    queryKey: ['channel-setting-channel-model-pricing', effectiveChannelId],
    queryFn: () => getChannelModelPricing(effectiveChannelId ?? 0),
    enabled: open && effectiveChannelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const uterapiPreviewReadinessQuery = useQuery({
    queryKey: [
      'uterapi-price-preview',
      activeUterAPIType,
      selectedUterapiGroupKey,
    ],
    queryFn: () =>
      getUterAPIPricePreview(
        selectedUterapiGroupKey,
        activeUterAPIType ?? undefined
      ),
    // The draft channel is auto-provisioned during creation, so readiness must
    // keep the preview query alive even after effectiveChannelId appears.
    enabled:
      open &&
      isUterApiTarget &&
      !isEditing &&
      selectedUterapiGroupKey.trim() !== '',
    retry: false,
    meta: { errorToast: false },
  })
  const savedPricingRows = pricingReadinessQuery.data?.data?.items
  const previewPricingRows = uterapiPreviewReadinessQuery.data?.data?.items
  const pricingRows = useMemo(
    () =>
      selectPricingRowsForReadiness(
        previewPricingRows ?? [],
        savedPricingRows ?? [],
        isUterApiTarget && !isEditing
      ),
    [previewPricingRows, savedPricingRows, isUterApiTarget, isEditing]
  )
  // The pricing catalogue carries the upstream model family from the official
  // provider. Pass it to the picker so Qwen-domain, Wan and HappyHorse models
  // are grouped by their real family instead of a name-only guess.
  const modelProviderByModel = useMemo(() => {
    const map: Record<string, string> = {}
    for (const row of pricingRows) {
      const name = normalizeModelName(row.model_name)
      const provider = (row.model_provider || row.provider || '').trim()
      if (name && provider) map[name] = provider
    }
    return map
  }, [pricingRows])
  const pricingReadiness = useMemo(
    () =>
      summarizeSelectedPricingReadiness(
        pricingRows,
        currentModelsArray,
        currentModelMapping
      ),
    [pricingRows, currentModelsArray, currentModelMapping]
  )

  const currentTypeLabel = useMemo(
    () =>
      CHANNEL_TYPE_OPTIONS.find((option) => option.value === currentType)
        ?.label || `#${currentType}`,
    [currentType]
  )
  const taskPluginOptionsQuery = useQuery({
    queryKey: ['task-plugin-options'],
    queryFn: async () => requireServerSuccess(await getTaskPluginOptions()),
    enabled: open && canBindTaskPlugin,
    meta: { errorToast: false },
  })
  const canHavePluginExtensions = supportsChannelPluginExtensions(currentType)
  const pluginExtensions = useMemo(() => {
    if (!canBindTaskPlugin || !taskPluginOptionsQuery.isSuccess) return []
    return getChannelPluginExtensions(
      currentType,
      taskPluginOptionsQuery.data,
      currentTaskExtendPluginKeys
    )
  }, [
    canBindTaskPlugin,
    currentType,
    currentTaskExtendPluginKeys,
    taskPluginOptionsQuery.isSuccess,
    taskPluginOptionsQuery.data,
  ])
  const boundTaskPlugin =
    currentType === CHANNEL_TYPE_TASK_PLUGIN
      ? taskPluginOptionsQuery.data?.find(
          (item) => item.key === currentTaskPluginKey
        )
      : undefined
  const providerLabel =
    boundTaskPlugin?.name ||
    (currentType === CHANNEL_TYPE_TASK_PLUGIN && currentTaskPluginKey) ||
    t(currentTypeLabel)
  const brandingDisplayName = (formValues.branding_display_name || '').trim()
  const brandingLogo = (
    resolvedTheme === 'dark'
      ? formValues.branding_logo_dark || formValues.branding_logo
      : formValues.branding_logo
  )?.trim()
  const channelHeaderLabel = brandingDisplayName || providerLabel
  let channelHeaderIcon = (
    <ChannelTypeLogo type={currentType} plugin={boundTaskPlugin} size={18} />
  )
  if (brandingLogo) {
    channelHeaderIcon = (
      <img
        src={brandingLogo}
        alt=''
        aria-hidden='true'
        className='size-4.5 shrink-0 rounded-full object-cover'
      />
    )
  }

  const selectProvider = useCallback(
    (target: ChannelProviderTarget) => {
      if (!canEditSensitive) return
      // Two providers are "the same" only when their builtin type (or plugin
      // key / uterapi identity) matches.
      const sameBuiltinProvider =
        target.kind === 'builtin' &&
        providerTarget?.kind === 'builtin' &&
        target.type === providerTarget.type
      const samePluginProvider =
        target.kind === 'plugin' &&
        providerTarget?.kind === 'plugin' &&
        target.key === providerTarget.key
      const sameUterAPIProvider =
        target.kind === 'uterapi' &&
        providerTarget?.kind === 'uterapi' &&
        (target.type ?? CHANNEL_TYPE_UTER_API) ===
          (providerTarget.type ?? CHANNEL_TYPE_UTER_API)
      const sameUterRouteProvider =
        target.kind === 'uterroute' && providerTarget?.kind === 'uterroute'
      if (
        sameBuiltinProvider ||
        samePluginProvider ||
        sameUterAPIProvider ||
        sameUterRouteProvider
      ) {
        setChoosingProvider(false)
        return
      }
      // 从 Uter-API 改选其他供应商时，撤掉上次按分组写入的初始 logo；
      // 用户手工填的 logo 仍由下面的 untouched 判断保留。
      if (providerTarget?.kind === 'uterapi' && target.kind !== 'uterapi') {
        const auto = autoBrandingLogoRef.current
        if (
          auto &&
          (form.getValues('branding_logo')?.trim() ?? '') === auto.light &&
          (form.getValues('branding_logo_dark')?.trim() ?? '') === auto.dark
        ) {
          form.setValue('branding_logo', '', { shouldDirty: true })
          form.setValue('branding_logo_dark', '', { shouldDirty: true })
        }
        autoBrandingLogoRef.current = null
      }
      if (target.kind === 'uterapi') {
        if (isEditing) return
        const targetType =
          providerTargetChannelType(target) ?? CHANNEL_TYPE_UTER_API
        const targetLabel = t(channelTypeI18nKey(targetType))
        form.setValue('type', targetType, { shouldDirty: true })
        // Uter-API resolves its gateway from the server-side option. Leaving
        // the form address empty prevents a stale hard-coded host from being
        // used by generic model discovery or saved into the channel.
        form.setValue('base_url', '', {
          shouldDirty: true,
          shouldValidate: true,
        })
        // Default name follows the selected brand and active locale:
        // zh 优特-Claude / 优特-GPT, en Uter-Claude / Uter-GPT.
        form.setValue('name', targetLabel)
        form.setValue('branding_display_name', targetLabel)
        form.setValue('models', '')
        form.setValue('key', '')
        // The base_url validation above runs before providerTarget is updated,
        // so clear its transient error now that managed mode is active.
        form.clearErrors(['key', 'base_url'])
        setUterapiGroupName('')
        // 切换品牌时重置凭证槽位：上一品牌自动回显写入的分组（如 GPT 的
        // Codex·标准）不能残留到新品牌（Claude），否则下拉已按家族过滤，
        // 槽位却仍指向不可见的旧分组，Select 会显示裸 value 且默认值错位。
        setCredentialSlots([createCredentialSlot()])
        setProviderTarget(target)
        setChoosingProvider(false)
        setShowDraftPricing(false)
        return
      }
      if (target.kind === 'uterroute') {
        if (isEditing) return
        form.setValue('type', CHANNEL_TYPE_UTER_ROUTE, { shouldDirty: true })
        // Default name follows the active locale: zh 优特-Router, en Uter-Router.
        form.setValue('name', t('Uter-Router'))
        form.setValue('branding_display_name', t('Uter-Router'))
        form.setValue('models', '')
        form.setValue('key', '')
        const endpoint = uterRouteEndpointQuery.data
        if (endpoint?.base_url) {
          form.setValue('base_url', endpoint.base_url, {
            shouldDirty: true,
            shouldValidate: true,
          })
        } else {
          form.setValue('base_url', '')
          void getUterRouteEndpoint()
            .then((data) => {
              if (data.base_url) {
                form.setValue('base_url', data.base_url, {
                  shouldDirty: true,
                  shouldValidate: true,
                })
              }
            })
            .catch(() => undefined)
        }
        setProviderTarget(target)
        setChoosingProvider(false)
        setShowDraftPricing(false)
        return
      }
      if (target.kind === 'plugin') {
        if (!canBindTaskPlugin) return
        const plugin = taskPluginOptionsQuery.data?.find(
          (item) => item.key === target.key
        )
        if (!plugin) return
        const previousPlugin = taskPluginOptionsQuery.data?.find(
          (item) => item.key === form.getValues('task_plugin_key')
        )
        form.setValue('type', CHANNEL_TYPE_TASK_PLUGIN, { shouldDirty: true })
        form.setValue('task_plugin_key', plugin.key, { shouldDirty: true })
        if (!isEditing && !providerTarget && !form.getValues('name').trim()) {
          form.setValue('name', plugin.name)
        }
        if (plugin.models.length) {
          form.setValue('models', formatModelsArray(plugin.models), {
            shouldDirty: true,
          })
        }
        const baseUrl = nextTaskPluginBaseUrl(
          form.getValues('base_url'),
          previousPlugin?.baseUrl,
          plugin.baseUrl
        )
        if (baseUrl !== null) {
          form.setValue('base_url', baseUrl, {
            shouldDirty: true,
            shouldValidate: true,
          })
        }
      } else if (target.kind === 'builtin') {
        if (
          !Number.isSafeInteger(target.type) ||
          target.type <= 0 ||
          target.type === CHANNEL_TYPE_TASK_PLUGIN
        ) {
          return
        }
        form.setValue('type', target.type, { shouldDirty: true })
        if (!isEditing && !providerTarget && !form.getValues('name').trim()) {
          const label = CHANNEL_TYPE_OPTIONS.find(
            (option) => option.value === target.type
          )?.label
          form.setValue('name', label ? t(label) : `#${target.type}`)
        }
      }
      if (isEditing) {
        const nextType = channelTypeForProviderTarget(
          target,
          form.getValues('type')
        )
        const typeChanged =
          initialLoadedTypeRef.current !== null &&
          nextType !== initialLoadedTypeRef.current
        setEditedProviderTypeChanged(typeChanged)
        if (typeChanged) editedTypeDiscoveryRef.current = null
      }
      setProviderTarget(target)
      setChoosingProvider(false)
      setShowDraftPricing(false)
    },
    [
      canBindTaskPlugin,
      canEditSensitive,
      providerTarget,
      isEditing,
      form,
      t,
      taskPluginOptionsQuery.data,
      uterRouteEndpointQuery.data,
    ]
  )
  // The plugin author proposes the destination host once a default is
  // prefilled, so the admin is told when the key would travel over plain HTTP
  // or to a private network before the channel is saved.
  const taskPluginBaseUrlTrust =
    currentType === CHANNEL_TYPE_TASK_PLUGIN
      ? assessBaseUrlTrust(currentBaseUrl)
      : null

  const formErrors = form.formState.errors
  const configuration = getChannelConfigurationState(
    formValues,
    formErrors,
    isEditing,
    { managedCredentials: isUterApiTarget && !isEditing }
  )

  // Extract redirect models from model_mapping (target values)
  const redirectModelList = useMemo(
    () => extractRedirectModels(currentModelMapping || ''),
    [currentModelMapping]
  )

  // Extract source keys from model_mapping (models being remapped FROM)
  const redirectModelKeyList = useMemo(
    () => extractMappingSourceModels(currentModelMapping || ''),
    [currentModelMapping]
  )

  const modelMappingGuardrail = useMemo<ModelMappingGuardrail>(() => {
    if (!currentModelMapping?.trim()) {
      return createEmptyModelMappingGuardrail()
    }

    try {
      const parsed = JSON.parse(currentModelMapping)
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
        return { ...createEmptyModelMappingGuardrail(), invalidJson: true }
      }

      const entries = Object.entries(parsed).reduce<
        Array<{ source: string; target: string }>
      >((acc, [rawSource, rawTarget]) => {
        const source = String(rawSource).trim()
        const target = String(rawTarget ?? '').trim()

        if (!source || !target) {
          return acc
        }

        acc.push({ source, target })
        return acc
      }, [])

      const missingSourceModels = [
        ...new Set(
          entries
            .filter(
              (entry) =>
                Boolean(entry.source) &&
                !currentModelsArray.includes(entry.source)
            )
            .map((entry) => entry.source)
        ),
      ]

      const exposedTargetModels = [
        ...new Set(
          entries
            .filter(
              (entry) =>
                Boolean(entry.target) &&
                currentModelsArray.includes(entry.target)
            )
            .map((entry) => entry.target)
        ),
      ]

      return {
        invalidJson: false,
        entries,
        missingSourceModels,
        exposedTargetModels,
      }
    } catch {
      return { ...createEmptyModelMappingGuardrail(), invalidJson: true }
    }
  }, [currentModelMapping, currentModelsArray])

  const mappingPreviewPairs =
    modelMappingGuardrail.entries.length > 0
      ? modelMappingGuardrail.entries.slice(0, 3)
      : MODEL_MAPPING_PREVIEW_FALLBACK
  const remainingMappingCount =
    modelMappingGuardrail.entries.length > 3
      ? modelMappingGuardrail.entries.length - 3
      : 0
  const mappingCount = modelMappingGuardrail.entries.length
  const upstreamAliases = useMemo(() => {
    const aliases: Record<string, string> = {}
    for (const entry of modelMappingGuardrail.entries) {
      aliases[entry.target] ??= entry.source
    }
    return aliases
  }, [modelMappingGuardrail.entries])

  const upstreamUpdateMeta = useMemo(() => {
    const settings = parseSettingsRecord(currentSettings)
    const detectedModels = Array.isArray(
      settings.upstream_model_update_last_detected_models
    )
      ? settings.upstream_model_update_last_detected_models
          .map((model) => String(model || '').trim())
          .filter(Boolean)
      : []

    const rawLastCheckTime = settings.upstream_model_update_last_check_time
    return {
      lastCheckTime:
        typeof rawLastCheckTime === 'number' &&
        Number.isFinite(rawLastCheckTime)
          ? rawLastCheckTime
          : 0,
      detectedModels: [...new Set(detectedModels)],
    }
  }, [currentSettings])

  // Load channel data into form when editing
  useEffect(() => {
    if (!open) {
      // oxlint-disable-next-line react/set-state-in-effect -- wizard state-machine reset on open/provider change; React Compiler lint advisory only, no runtime behavior change
      setModelConfiguration(null)
      form.reset(CHANNEL_FORM_DEFAULT_VALUES)
      autoBrandingLogoRef.current = null
      loadedForm.current = null
      createInitOpenRef.current = false
      setProviderTarget(null)
      setChoosingProvider(true)
      setConfigurationSection('connection')
      setShowDraftPricing(false)
      setPendingErrorFocus(null)
      initialLoadedTypeRef.current = null
      setEditedProviderTypeChanged(false)
      editedTypeDiscoveryRef.current = null
      setKeyEditorOpen(false)
      return
    }
    if (isEditing && channelData?.data) {
      const isNewChannel = loadedForm.current?.channelId !== channelId
      // Model selectors also change values without setting RHF's dirty flag.
      // Refresh untouched forms, while retaining every kind of unsaved input.
      if (
        !isNewChannel &&
        loadedForm.current?.snapshot !== JSON.stringify(form.getValues())
      ) {
        return
      }
      const defaults = transformChannelToFormDefaults(channelData.data)
      form.reset(defaults)
      // 编辑态初始化 logo 归属：落库 logo 若正好是某个分组的内置 pair，
      // 视为自动写入，改分组时可随家族更新；手填的自定义 logo 保持 null，
      // 从而不会被随后的分组切换覆盖。
      autoBrandingLogoRef.current =
        defaults.type === CHANNEL_TYPE_UTER_API
          ? builtinBrandingPairFor(
              defaults.branding_logo,
              defaults.branding_logo_dark
            )
          : null
      loadedForm.current = {
        channelId: channelData.data.id,
        snapshot: JSON.stringify(form.getValues()),
      }
      // 编辑态与创建态共用同一映射：创建时 target 由供应商选择器给出，
      // 编辑时按落库类型还原。否则 1001/1002 等类型会被当成普通 builtin，
      // 使编辑态走与创建态不同的界面分支（1256 即是 Uter-Router type 1002）。
      setProviderTarget(
        providerTargetFromChannelType(
          defaults.type,
          defaults.task_plugin_key || ''
        )
      )
      if (isNewChannel) {
        setModelConfiguration(null)
        // 与创建渠道一致：加载完已有配置后先停在供应商确认页，
        // 用户确认当前供应商（或改选）后才进入六步骤向导。
        setChoosingProvider(true)
        setConfigurationSection('connection')
        setShowDraftPricing(false)
        setPendingErrorFocus(null)
        initialLoadedTypeRef.current = defaults.type
        setEditedProviderTypeChanged(false)
        editedTypeDiscoveryRef.current = null
        setKeyEditorOpen(false)
      }
      // Store initial values for comparison
      setInitialModels(parseModelsString(channelData.data.models || ''))
      initialModelMappingRef.current = channelData.data.model_mapping || ''
      initialStatusCodeMappingRef.current =
        channelData.data.status_code_mapping || ''
    } else if (!isEditing) {
      // 只在本次抽屉打开后首次进入创建态时重置表单。后续 channelId（草稿）
      // 生成、channelData 引用变化、向导步骤切换都不得清空用户已填的字段。
      if (!createInitOpenRef.current) {
        createInitOpenRef.current = true
        form.reset(CHANNEL_FORM_DEFAULT_VALUES)
        setInitialModels([])
        initialModelMappingRef.current = ''
        initialStatusCodeMappingRef.current = ''
      }
    }
  }, [isEditing, channelId, channelData, form, open])

  // Handle type change - set default values for specific types
  useEffect(() => {
    if (isEditing) return // Don't auto-set defaults when editing

    // Type 45 (VolcEngine) - set default base_url
    if (currentType === 45) {
      const currentBaseUrlValue = form.getValues('base_url')
      if (!currentBaseUrlValue || currentBaseUrlValue === '') {
        form.setValue('base_url', 'https://ark.cn-beijing.volces.com')
      }
    }

    // Type 18 (Xunfei) - set default other (version)
    if (currentType === 18) {
      const currentOther = form.getValues('other')
      if (!currentOther || currentOther === '') {
        form.setValue('other', 'v2.1')
      }
    }
  }, [currentType, isEditing, form])

  useEffect(() => {
    if (currentType !== 45 || currentBaseUrl !== 'doubao-coding-plan') return

    form.setValue('base_url', 'https://ark.cn-beijing.volces.com', {
      shouldDirty: false,
      shouldValidate: true,
    })
  }, [currentBaseUrl, currentType, form])

  useEffect(() => {
    if (isEditing || supportsMultiKeyAddMode) return
    if (multiKeyMode && multiKeyMode !== 'single') {
      form.setValue('multi_key_mode', 'single', {
        shouldDirty: true,
        shouldValidate: true,
      })
    }
  }, [form, isEditing, multiKeyMode, supportsMultiKeyAddMode])

  // 创建态「添加模式」的默认值：跟随渠道管理里该 provider 分区保存的模式。
  // 只在表单仍是初始值 single 时写入，运营手动改过就绝不覆盖；同一 provider
  // 只应用一次，切换供应商后再按新分区的配置重新决定。
  const autoCredentialModeRef = useRef<string | null>(null)
  useEffect(() => {
    if (isEditing || isUterApiTarget) return
    if (!providerSavedCredentialMode) return
    const providerKey = `${providerGroup ?? ''}:${currentType}`
    if (autoCredentialModeRef.current === providerKey) return
    autoCredentialModeRef.current = providerKey
    if (form.getValues('multi_key_mode') !== 'single') return
    form.setValue('multi_key_mode', providerSavedCredentialMode, {
      shouldDirty: false,
      shouldValidate: true,
    })
  }, [
    form,
    isEditing,
    isUterApiTarget,
    providerSavedCredentialMode,
    providerGroup,
    currentType,
  ])

  // Validate base_url - warn if it ends with /v1
  useEffect(() => {
    if (!currentBaseUrl || !currentBaseUrl.endsWith('/v1')) return

    // Show warning toast
    const timer = setTimeout(() => {
      toast.warning(
        t(
          'Warning: Base URL should not end with /v1. Uter will handle it automatically. This may cause request failures.'
        ),
        { duration: 5000 }
      )
    }, 500)

    return () => clearTimeout(timer)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [currentBaseUrl])

  // Handle key deduplication
  const handleDeduplicateKeys = () => {
    const currentKey = form.getValues('key')
    if (!currentKey || currentKey.trim() === '') {
      toast.info(t('Please enter keys first'))
      return
    }

    const result = deduplicateKeys(currentKey)

    if (result.removedCount === 0) {
      toast.info(t('No duplicate keys found'))
    } else {
      form.setValue('key', result.deduplicatedText)
      toast.success(
        t(
          'Removed {{removed}} duplicate key(s). Before: {{before}}, After: {{after}}',
          {
            removed: result.removedCount,
            before: result.beforeCount,
            after: result.afterCount,
          }
        )
      )
    }
  }

  const handleRefreshCodexCredential = useCallback(async () => {
    if (!channelId) return
    setIsCodexCredentialRefreshing(true)
    try {
      const res = await refreshCodexCredential(channelId)
      if (!res.success) {
        throw createServerError(res, t('Failed to refresh credential'))
      }
      toast.success(t('Credential refreshed'))
      queryClient.invalidateQueries({
        queryKey: channelsQueryKeys.detail(channelId),
      })
    } catch (error) {
      handleServerError(error, t('Refresh failed'))
    } finally {
      setIsCodexCredentialRefreshing(false)
    }
  }, [channelId, queryClient, t])

  // Unified function to update models
  const updateModels = useCallback(
    (newModels: string[], merge: boolean = false) => {
      const finalModels = merge
        ? formatModelsArray([...currentModelsArray, ...newModels])
        : formatModelsArray(newModels)
      form.setValue('models', finalModels)
      return newModels.length
    },
    [currentModelsArray, form]
  )

  // The draft channel is an internal prerequisite for pricing. Creating it (or
  // refreshing the fields it was created with) is idempotent so every entry point
  // can call it freely without producing duplicate drafts or stale credentials.
  const createDraftChannel = useCallback(() => {
    if (draftPromiseRef.current) return draftPromiseRef.current
    const run = (async (): Promise<number> => {
      const values = form.getValues()
      const payload = {
        name: values.name,
        type: values.type,
        base_url: values.base_url,
        key: values.key,
        models: Array.isArray(values.models)
          ? values.models.join(',')
          : values.models,
        group: Array.isArray(values.group)
          ? values.group.join(',')
          : values.group,
        // The draft is the real channel row the wizard keeps editing. Its
        // multi-key state must be decided at creation time, otherwise the
        // final save inherits IsMultiKey=false and sends newline-joined keys
        // as a single Authorization header (net/http rejects it).
        mode: values.multi_key_mode,
        multi_key_mode:
          values.multi_key_mode === 'multi_to_single'
            ? values.multi_key_type
            : undefined,
        idempotency_key: draftIdempotencyKeyRef.current ?? undefined,
      }
      const existing = draftChannelIdRef.current
      if (existing) {
        const updated = await updateChannel(existing, payload)
        if (updated.success === false) {
          throw new Error(updated.message || 'Failed to update draft channel')
        }
        return existing
      }
      const response = await createChannelDraft(payload)
      if (!response.success || !response.data?.id) {
        throw new Error(response.message || 'Failed to create draft channel')
      }
      draftChannelIdRef.current = response.data.id
      setDraftChannelId(response.data.id)
      return response.data.id
    })()
    draftPromiseRef.current = run
    void run
      .catch(() => undefined)
      .finally(() => {
        if (draftPromiseRef.current === run) draftPromiseRef.current = null
      })
    return run
  }, [form])

  const [savingConsoleCredentials, setSavingConsoleCredentials] =
    useState(false)

  // Create-wizard "save credentials" step: persist the console login triple so
  // the following cross-check / upstream-login steps can use them before the
  // whole channel is submitted. In edit mode nothing may be written before the
  // operator presses Update, so the triple is staged instead.
  const handleSaveConsoleCredentials = useCallback(async () => {
    const values = form.getValues()
    const loginUrl = values.console_login_url?.trim() || ''
    const username = values.console_username?.trim() || ''
    if (!loginUrl || !username) {
      toast.error(t('Enter console login URL and username before saving'))
      return
    }
    const credentials = {
      login_url: loginUrl,
      username,
      password: values.console_password || '',
    }
    if (isEditing) {
      consoleCredentialsDraftRef.current = credentials
      toast.success(
        t('Console credentials staged; they are saved with the channel')
      )
      return
    }
    setSavingConsoleCredentials(true)
    try {
      // The draft row only exists after the operator presses Create; before
      // that there is nothing to write, so the form value is the source of
      // truth and the submit pipeline persists it with the channel.
      const channelId = effectiveChannelId
      if (!channelId) {
        consoleCredentialsDraftRef.current = credentials
        toast.success(
          t('Console credentials staged; they are saved with the channel')
        )
        return
      }
      await saveChannelUpstreamConsoleCredentials(channelId, credentials)
      toast.success(t('Console credentials saved'))
    } catch (error) {
      handleServerError(error, t('Failed to save console credentials'))
    } finally {
      setSavingConsoleCredentials(false)
    }
  }, [form, effectiveChannelId, isEditing, t])

  // 托管渠道在 System Settings → Channels 里的密码掩码：自动回显只揭示 API
  // Key；控制台密码仍由按钮触发 step-up，避免打开抽屉连续弹两次验证框。
  const providerPasswordMask = useMemo(
    () =>
      providerGroup
        ? readChannelProviderKeyMask(
            systemOptionsQuery.data?.data,
            providerGroup,
            'password'
          )
        : [],
    [providerGroup, systemOptionsQuery.data]
  )
  const [autoFillingCredentials, setAutoFillingCredentials] = useState(false)
  const [autoFillingConsole, setAutoFillingConsole] = useState(false)

  // 「自动填入信息」只写系统设置里的明文连接信息（独立的 API 地址），绝不
  // 揭示密钥：运营点这个按钮时并没有要查看密钥，弹二次验证属于多余拦截。
  // 密钥留空即由后端按「留空使用系统设置」的既有契约生效；要看明文必须点
  // 密钥字段的眼睛（走 step-up 揭示）。
  const handleAutoFillCredentials = useCallback(async () => {
    if (!providerGroup || sensitiveLocked || autoFillingCredentials) return
    const options = systemOptionsQuery.data?.data
    if (!options) {
      toast.error(t('System settings are still loading'))
      return
    }
    const connection = readChannelProviderConnection(options, providerGroup)
    // 只有独立的 API 地址能填进 base_url（用于获取模型/价格）；控制台登录
    // 地址绝不当作 API 地址。保留 shouldUseProviderLoginURLAsBaseURL 调用以
    // 兼容既有契约，但它对三类托管渠道恒为 false。
    if (
      !connection.apiUrl ||
      shouldUseProviderLoginURLAsBaseURL(providerGroup)
    ) {
      toast.error(
        t('No saved API address for this provider in System Settings')
      )
      return
    }
    setAutoFillingCredentials(true)
    try {
      form.setValue('base_url', connection.apiUrl, {
        shouldDirty: true,
        shouldValidate: true,
      })
      toast.success(t('API address filled from System Settings'))
    } finally {
      setAutoFillingCredentials(false)
    }
  }, [
    providerGroup,
    sensitiveLocked,
    autoFillingCredentials,
    systemOptionsQuery.data,
    form,
    t,
  ])

  // 「自动填入信息」同样只写明文：登录地址与用户名。控制台密码保持留空，
  // 由「留空以保留已存密码」的既有契约沿用系统设置里的密码；要看明文必须点
  // 密码字段的眼睛（走 step-up 揭示），不再在点按钮时弹二次验证。
  const handleAutoFillConsole = useCallback(async () => {
    if (!providerGroup || sensitiveLocked || autoFillingConsole) return
    const options = systemOptionsQuery.data?.data
    if (!options) {
      toast.error(t('System settings are still loading'))
      return
    }
    const connection = readChannelProviderConnection(options, providerGroup)
    if (!connection.loginUrl && !connection.username) {
      toast.error(
        t('No saved credentials for this provider in System Settings')
      )
      return
    }
    setAutoFillingConsole(true)
    try {
      if (connection.loginUrl) {
        form.setValue('console_login_url', connection.loginUrl, {
          shouldDirty: true,
        })
      }
      if (connection.username) {
        form.setValue('console_username', connection.username, {
          shouldDirty: true,
        })
      }

      // 严格保存契约：编辑态只把凭据暂存到表单，随「更新渠道」一并加密落库，
      // 填入动作本身绝不改写正在运行的渠道。创建态在提交时才生成渠道行，
      // 同样由提交管线落库。密码留空时沿用已存密码，不写空值覆盖。
      const values = form.getValues()
      const staged = {
        login_url: values.console_login_url?.trim() || '',
        username: values.console_username?.trim() || '',
        password: values.console_password || '',
      }
      if (channelId) {
        consoleCredentialsDraftRef.current = staged
        toast.success(
          t('Console credentials staged; they are saved with the channel')
        )
      } else {
        consoleCredentialsDraftRef.current = staged
        toast.success(t('Console credentials filled from System Settings'))
      }
    } finally {
      setAutoFillingConsole(false)
    }
  }, [
    providerGroup,
    sensitiveLocked,
    autoFillingConsole,
    systemOptionsQuery.data,
    form,
    channelId,
    t,
  ])

  // 选择 Uter-API 分组只做切换：更新槽位分组、镜像首行到计费分组、同步品牌。
  // 这里绝不揭示密钥——运营此刻并没有查看密钥，弹二次验证属于多余拦截；
  // 已存密钥仍由后端按「留空使用系统设置」的既有契约生效，要看明文必须点
  // 密钥字段的眼睛（走 step-up 揭示）。用户手工输入的密钥也不会被覆盖。
  const handleCredentialGroupChange = useCallback(
    (slotId: string, groupName: string, index: number) => {
      setCredentialSlots((current) =>
        current.map((row) => (row.id === slotId ? { ...row, groupName } : row))
      )
      if (index !== 0) return
      setUterapiGroupName(groupName)
      const selectedGroupKey = uterapiGroupSlots.find(
        (slot) => slot.name === groupName
      )?.group
      applyUterapiGroupBranding(selectedGroupKey ?? '')
    },
    [applyUterapiGroupBranding, uterapiGroupSlots]
  )

  // 渠道设置页专用：确认供应商后自动回显渠道管理对应分区的默认值。
  //
  // 连接信息（API 地址 / 控制台登录地址 / 用户名）与上游计费分组目录互不
  // 依赖，必须各自独立回显：分组目录接口慢或失败时绝不能连带把连接信息一起
  // 吞掉，否则打开创建引导会看到整片空白，运营只能逐个点「自动填入信息」。
  // 密钥明文一律不在这里揭示——运营此刻并没有查看密钥，弹二次验证属于多余
  // 拦截；已存密钥由「留空使用系统设置」的既有契约生效，要看明文必须点密钥
  // 字段的眼睛（走 step-up 揭示）。其他复用方未开启 prop，行为保持不变。
  const autoProviderConnectionRef = useRef<string | null>(null)
  const autoProviderGroupRef = useRef<string | null>(null)
  useEffect(() => {
    if (!open) {
      autoProviderConnectionRef.current = null
      autoProviderGroupRef.current = null
      return
    }
    if (
      !autoFillFromProviderSettings ||
      !providerGroup ||
      sensitiveLocked ||
      showProviderPicker
    ) {
      return
    }
    const options = systemOptionsQuery.data?.data
    if (!options) return
    if (isEditing && loadedForm.current?.channelId !== channelId) return
    if (!isEditing && !createInitOpenRef.current) return

    const targetType =
      providerTarget?.kind === 'uterapi'
        ? (providerTarget.type ?? CHANNEL_TYPE_UTER_API)
        : 0
    const autoFillKey = `${isEditing ? `edit:${channelId}` : 'create'}:${providerGroup}:${targetType}`

    if (autoProviderConnectionRef.current !== autoFillKey) {
      autoProviderConnectionRef.current = autoFillKey
      const connection = readChannelProviderConnection(options, providerGroup)
      const current = form.getValues()
      const nextBaseUrl = isEditing
        ? fillIfEmpty(current.base_url ?? '', connection.apiUrl)
        : connection.apiUrl || current.base_url || ''
      if (nextBaseUrl && nextBaseUrl !== current.base_url) {
        form.setValue('base_url', nextBaseUrl, {
          shouldDirty: true,
          shouldValidate: true,
        })
      }

      const nextLoginUrl = fillIfEmpty(
        current.console_login_url ?? '',
        connection.loginUrl
      )
      const nextUsername = fillIfEmpty(
        current.console_username ?? '',
        connection.username
      )
      let consoleChanged = false
      if (nextLoginUrl && nextLoginUrl !== current.console_login_url) {
        form.setValue('console_login_url', nextLoginUrl, { shouldDirty: true })
        consoleChanged = true
      }
      if (nextUsername && nextUsername !== current.console_username) {
        form.setValue('console_username', nextUsername, { shouldDirty: true })
        consoleChanged = true
      }
      if (isEditing && consoleChanged) {
        const staged = form.getValues()
        consoleCredentialsDraftRef.current = {
          login_url: staged.console_login_url?.trim() || '',
          username: staged.console_username?.trim() || '',
          password: staged.console_password || '',
        }
      }
    }

    // 分组默认值依赖上游计费分组目录。目录未就绪时只保留已回显的连接信息，
    // 待目录到达后 effect 再次运行只补分组，不重复写连接字段。
    if (isUterApiTarget && !uterapiGroupsQuery.data) return
    if (autoProviderGroupRef.current === autoFillKey) return
    autoProviderGroupRef.current = autoFillKey

    const defaults = computeProviderDefaults(
      options,
      providerGroup,
      isUterApiTarget ? uterapiGroupSlots : []
    )
    const firstDefault = defaults.groups[0]
    if (!firstDefault) return
    const firstGroupKey = isUterApiTarget
      ? (uterapiGroupSlots.find((slot) => slot.name === firstDefault.groupName)
          ?.group ?? '')
      : ''

    if (isUterApiTarget && firstDefault.groupName) {
      const initialSlot = credentialSlots[0] ?? createCredentialSlot()
      // 品牌家族是分组选择的硬约束：槽位里残留的上一品牌分组（或关闭抽屉
      // 重开时未清理的旧值）必须归位到本品牌过滤列表的第一项，否则 Select
      // 的 value 指向下拉里不可见的分组，显示裸 value 且默认值错位。
      const allowedGroupNames = new Set(uterapiGroupSlots.map((s) => s.name))
      // oxlint-disable-next-line react/set-state-in-effect -- provider defaults are applied once per open/provider key
      setCredentialSlots((current) => {
        if (current.length === 0) {
          return [{ ...initialSlot, groupName: firstDefault.groupName }]
        }
        return current.map((row, index) =>
          index === 0 &&
          (!row.groupName.trim() || !allowedGroupNames.has(row.groupName))
            ? { ...row, groupName: firstDefault.groupName }
            : row
        )
      })
      // 用户分组（values.group）与上游计费分组（uterapiGroupName）是两个完全
      // 独立的字段；旧条件用前者是否为空来决定是否同步后者，导致默认分组只写
      // 进凭证槽位、预览仍拿到空 group。只要当前选择为空或已不在本品牌列表，
      // 就必须同步到第一个合法默认分组。
      if (
        !uterapiGroupName.trim() ||
        !allowedGroupNames.has(uterapiGroupName)
      ) {
        // oxlint-disable-next-line react/set-state-in-effect -- provider defaults are applied once per open/provider key
        setUterapiGroupName(firstDefault.groupName)
      }
      if (isEditing && !editingBillingGroup.trim() && firstGroupKey) {
        // oxlint-disable-next-line react/set-state-in-effect -- provider defaults are applied once per open/provider key
        setEditingBillingGroup(firstGroupKey)
        // oxlint-disable-next-line react/set-state-in-effect -- provider defaults are applied once per open/provider key
        setEditingBillingGroupTouched(true)
      }
      applyUterapiGroupBranding(firstGroupKey)
    }
  }, [
    autoFillFromProviderSettings,
    open,
    providerGroup,
    providerTarget,
    sensitiveLocked,
    showProviderPicker,
    systemOptionsQuery.data,
    isEditing,
    channelId,
    isUterApiTarget,
    uterapiGroupsQuery.data,
    uterapiGroupSlots,
    form,
    credentialSlots,
    uterapiGroupName,
    editingBillingGroup,
    applyUterapiGroupBranding,
  ])

  // Ordinary edits use the saved channel. Advanced Custom retains its existing
  // preview path, and a provider reselected on the picker switches to preview
  // as well: the form now carries a new type that the saved channel cannot
  // discover. Both preview paths reuse the saved credential via channel_id.
  const previewModels =
    !isEditing ||
    (canEditSensitive &&
      (isAdvancedCustomLikeChannelType(currentType) ||
        editedProviderTypeChanged))
  const canDiscoverModels = previewModels ? canEditSensitive : canOperateChannel
  const previewKey = isEditing ? undefined : currentKey
  const previewRequest = useMemo<ChannelModelDiscoveryRequest>(
    () => ({
      kind: 'preview',
      data: {
        type: currentType,
        // 品牌/档位渠道按展示名过滤模型族；缺少它会把上游整账号目录带进本渠道。
        name: formValues.name,
        // 创建态发现必须与最终创建按同一计费分组授权，否则「全部选择」会
        // 包含当前分组无权计费的模型并在提交时被后端逐项拒绝。
        upstream_group:
          !isEditing && isUterApiTarget
            ? selectedUterapiGroupKey || undefined
            : undefined,
        key: previewKey,
        channel_id: isEditing ? channelId || undefined : undefined,
        base_url: currentBaseUrl || '',
        advanced_custom: currentAdvancedCustom,
        header_override: currentHeaderOverride,
        proxy: currentProxy,
      },
    }),
    [
      currentType,
      formValues.name,
      isUterApiTarget,
      selectedUterapiGroupKey,
      previewKey,
      isEditing,
      channelId,
      currentBaseUrl,
      currentAdvancedCustom,
      currentHeaderOverride,
      currentProxy,
    ]
  )
  const savedRequest = useMemo<ChannelModelDiscoveryRequest>(
    () => ({ kind: 'saved', channelId: channelId || 0 }),
    [channelId]
  )
  const canDiscoverWithCurrentRequest =
    open &&
    canDiscoverModels &&
    MODEL_FETCHABLE_TYPES.has(currentType) &&
    (!isEditing || Boolean(channelData?.data))
  const discovery = useChannelModelDiscovery({
    enabled: canDiscoverWithCurrentRequest,
    request: previewModels ? previewRequest : savedRequest,
  })
  // "Fetch from Upstream" must report the complete upstream catalogue. A
  // missing or non-billable price is a publishing concern, not a discovery
  // filter: hiding those models made a 191-model upstream appear as 77 and
  // prevented the operator from even seeing what the channel can call.
  // Pricing readiness and draftPublishBlockers still warn/block an unpriced
  // model at submit time, so exposing the full list does not bypass billing.
  const upstreamModelList = useMemo(() => {
    if (discovery.status !== 'success') return NO_UPSTREAM_MODELS
    return discovery.models
  }, [discovery.status, discovery.models])

  // Transform models to multi-select options. Redirected models carry their
  // upstream target as a hint so the picker shows which names are aliases.
  // Uter 六步向导渠道（1001-1005）必须只看到本渠道上游/已选/插件/重定向模型，
  // 不得从全局 /api/models 跨渠道挑走别的渠道模型（见 buildChannelModelOptions）。
  const modelOptions = useMemo(() => {
    const targetBySource = new Map(
      modelMappingGuardrail.entries.map((entry) => [entry.source, entry.target])
    )
    const models = buildChannelModelOptions({
      channelType: currentType,
      allModels: allModelsList,
      upstreamModels: upstreamModelList,
      detectedModels: upstreamUpdateMeta.detectedModels,
      selectedModels: currentModelsArray,
      pluginModels: pluginExtensions.flatMap((plugin) => plugin.models),
      mappingTargets: modelMappingGuardrail.entries.map(
        (entry) => entry.target
      ),
    })
    return models.map((model) => {
      const target = targetBySource.get(model)
      return {
        value: model,
        label: model,
        hint: target
          ? t('Redirects to {{model}}', { model: target })
          : undefined,
      }
    })
  }, [
    currentType,
    allModelsList,
    upstreamModelList,
    upstreamUpdateMeta.detectedModels,
    currentModelsArray,
    pluginExtensions,
    modelMappingGuardrail.entries,
    t,
  ])

  const upstreamPriceAnomalies = useMemo(
    () => modelPriceAnomalies(pricingRows, currentModelMapping),
    [pricingRows, currentModelMapping]
  )
  // 与「全部复制」保持同一语义：没有可执行的动作就禁用。
  // 上游模型已全部选中时，「全部选择」不再产生任何变化。
  const allUpstreamModelsSelected =
    upstreamModelList.length > 0 &&
    [
      ...new Set(upstreamModelList.map(normalizeModelName).filter(Boolean)),
    ].every((model) => currentModelsArray.includes(model))
  let selectAllTitle: string | undefined
  if (upstreamModelList.length === 0) {
    selectAllTitle = t('Fetch upstream models first')
  } else if (allUpstreamModelsSelected) {
    selectAllTitle = t('All upstream models are already selected')
  }
  const batchMappingSource: ModelMappingBatchSource =
    upstreamModelList.length > 0 ? 'upstream' : 'channel'
  const canBatchMap =
    currentModelsArray.length > 0 || upstreamModelList.length > 0
  const fetchDiscoveredModels = discovery.fetch
  const handleFetchModels = useCallback(async () => {
    const type = form.getValues('type')
    if (!MODEL_FETCHABLE_TYPES.has(type)) {
      toast.error(t('This channel type does not support fetching models'))
      return
    }
    if (!canDiscoverModels) {
      toast.error(t("You don't have necessary permission"))
      return
    }
    // 托管渠道（Uter-API / Uter-Router / 百炼）的密钥来自系统设置里已保存的
    // 凭据，创建态可以留空（提交时用兜底密钥）。过去这里无条件要求 form.key
    // 非空，导致 Uter-API 创建时在「获取模型」步骤点「同步模型信息」被跳回
    // 连接步骤，模型无法全选。与 onSubmit 的托管豁免保持一致。
    const managedKeyTarget =
      providerTarget?.kind === 'uterapi' ||
      isUterRouteCredentialTarget ||
      isBailianProvider
    if (
      !isEditing &&
      !isAdvancedCustomLikeChannelType(type) &&
      !managedKeyTarget &&
      !form.getValues('key')?.trim()
    ) {
      form.setError('key', {
        type: 'manual',
        message: ERROR_MESSAGES.REQUIRED_KEY,
      })
      setConfigurationSection('connection')
      setPendingErrorFocus('key')
      return
    }
    const fetched = await fetchDiscoveredModels()
    // Editing a Bailian channel used to keep the catalog coverage computed
    // from the snapshot saved before discovery. The newly discovered models
    // were then reported as unmatched/REVIEW_REQUIRED until the operator
    // manually synced the catalog. Refresh the coverage query after a
    // successful discovery so the counts follow what the operator just saw.
    if (fetched && isEditing && isBailianProvider && channelId != null) {
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-bailian-catalog-coverage', channelId],
      })
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-bailian-sync-status'],
      })
    }
  }, [
    isEditing,
    isBailianProvider,
    isUterRouteCredentialTarget,
    providerTarget,
    channelId,
    queryClient,
    canDiscoverModels,
    form,
    t,
    fetchDiscoveredModels,
  ])

  const handleProbeSubstitutions = useCallback(async () => {
    const models = upstreamModelList.slice(0, 200)
    if (!models.length) {
      toast.error(t('Fetch upstream models first'))
      return
    }
    const values = form.getValues()
    setIsProbingSubstitutions(true)
    try {
      const report = await probeChannelModelSubstitutions({
        channel_id: effectiveChannelId ?? undefined,
        key_index: 0,
        base_url: values.base_url,
        key: values.key,
        channel_type: values.type,
        model_mapping: values.model_mapping || '',
        models,
      })
      setProbedSubstitutions(report.substitutions)
      toast.success(
        t(
          'Substitution probe complete: {{substitutions}} of {{checked}} models replaced',
          {
            substitutions: report.substitutions.length,
            checked: report.checked,
          }
        )
      )
    } catch (error) {
      toast.error(
        getServerErrorMessage(error, t('Failed to probe substitutions'))
      )
    } finally {
      setIsProbingSubstitutions(false)
    }
  }, [
    effectiveChannelId,
    form,
    t,
    upstreamModelList,
    setIsProbingSubstitutions,
    setProbedSubstitutions,
  ])

  // Editing a Uter-Router channel used to keep reading the saved Base URL, so a
  // changed gateway address never refreshed the model list. Offer an explicit
  // refresh that sends the form's current address with the saved channel id
  // (the server reuses the stored credential).
  const normalizeAddress = (value: string) =>
    String(value || '')
      .trim()
      .replace(/\/+$/, '')
  const savedBaseUrl = isEditing ? currentRow?.base_url || '' : ''
  const baseUrlChanged =
    isEditing &&
    isUterRouteProvider &&
    normalizeAddress(currentBaseUrl || '') !== normalizeAddress(savedBaseUrl)
  const [isRefreshingAddress, setIsRefreshingAddress] = useState(false)
  const refreshModelsFromNewAddress = useCallback(async () => {
    if (!channelId) return
    setIsRefreshingAddress(true)
    try {
      const models = await fetchModelsWithCurrentAddress(
        async (data) => fetchModels(data),
        {
          channelId,
          baseUrl: currentBaseUrl || '',
          type: currentType,
          advancedCustom: currentAdvancedCustom,
          headerOverride: currentHeaderOverride,
          proxy: currentProxy,
        }
      )
      updateModels(models)
      toast.success(t('Models refreshed from the new address'))
    } catch (error) {
      handleServerError(
        error,
        t('Failed to refresh models from the new address')
      )
    } finally {
      setIsRefreshingAddress(false)
    }
  }, [
    channelId,
    currentBaseUrl,
    currentType,
    currentAdvancedCustom,
    currentHeaderOverride,
    currentProxy,
    updateModels,
    t,
  ])

  const discoveryFetchModels = discovery.fetch
  // Editing used to discover models only on an explicit click. Once the
  // operator confirms a different provider, the model step must refetch once
  // with the new type so the list reflects the newly selected model.
  useEffect(() => {
    if (!isEditing || !editedProviderTypeChanged) return
    // 所有渠道现在统一走六步向导，模型列表位于 Connection & Models 标签页。
    // 改选供应商后必须在当前可见的模型区域重新发现。
    if (toWizardStep(configurationSection) !== 'connection') return
    if (!canDiscoverWithCurrentRequest) return
    if (editedTypeDiscoveryRef.current === currentType) return
    editedTypeDiscoveryRef.current = currentType
    void discoveryFetchModels()
  }, [
    isEditing,
    editedProviderTypeChanged,
    configurationSection,
    canDiscoverWithCurrentRequest,
    currentType,
    discoveryFetchModels,
  ])

  // Editing must show the operator's previously selected models as checked as
  // soon as the model step opens. The candidate list only renders after a
  // successful discovery, so fetch once on the first visit to this step.
  // Guarded by a ref so revisiting the step or a refetch never re-runs it, and
  // skipped in tests where discovery is driven explicitly.
  const editedDiscoveryRef = useRef<number | null>(null)
  useEffect(() => {
    if (process.env.NODE_ENV === 'test') return
    if (!isEditing || effectiveChannelId == null) return
    if (editedDiscoveryRef.current === effectiveChannelId) return
    if (toWizardStep(configurationSection) !== 'connection') return
    if (!canDiscoverWithCurrentRequest || discovery.status !== 'idle') return
    editedDiscoveryRef.current = effectiveChannelId
    void discoveryFetchModels()
  }, [
    isEditing,
    effectiveChannelId,
    configurationSection,
    canDiscoverWithCurrentRequest,
    discovery.status,
    discoveryFetchModels,
  ])

  // The create wizard never persists a channel before the operator presses
  // Create. Prices are read through the read-only preview endpoint, so this
  // effect only discovers the catalogue (a preview request, no channel row).
  const autoProvisionRuntime = process.env.NODE_ENV !== 'test'
  useEffect(() => {
    if (!autoProvisionRuntime || !canAutoProvision) return
    if (toWizardStep(configurationSection) !== 'connection') return
    if (!currentKey.trim()) return
    if (discovery.status !== 'idle') return
    if (autoDiscoveryDone) return
    // oxlint-disable-next-line react/set-state-in-effect -- wizard state-machine reset on open/provider change; React Compiler lint advisory only, no runtime behavior change
    setAutoDiscoveryDone(true)
    void discoveryFetchModels()
  }, [
    autoProvisionRuntime,
    canAutoProvision,
    configurationSection,
    currentKey,
    currentType,
    currentBaseUrl,
    discovery.status,
    discoveryFetchModels,
    autoDiscoveryDone,
  ])

  // The create wizard has no draft channel before the final Create action.
  // Pricing and automatic-update controls therefore stay local: their rules are
  // snapshotted and written only when the operator submits.
  const requiresDraftForPricing =
    !isEditing &&
    (isUterApiTarget ||
      isBailianProvider ||
      canAutoProvision ||
      isUterRouteProvider)

  // Provider catalogues and prices are no longer fetched while creating: there
  // is no channel row to write them to, and the wizard must not create one.
  // The read-only preview endpoint renders the same numbers, and the
  // authoritative sync runs inside the submit pipeline right after the draft
  // is created.
  const [pricePreview, setPricePreview] = useState<{
    status: 'idle' | 'loading' | 'done' | 'error'
    items: ChannelModelPricingRecord[]
    error?: string
  }>({ status: 'idle', items: [] })
  const pricePreviewSignatureRef = useRef('')
  useEffect(() => {
    if (isEditing || !providerTarget) return
    if (!requiresDraftForPricing) return
    const models = currentModelsArray
    // 六步向导切换 section 写入的是 WIZARD_STEP_IDS 里的 'connection'/'pricing'
    // （内部 pricing_fetch / pricing_config 只是 discovery 用的旧名，向导不再产生）。
    // 旧门槛 configurationSection === 'pricing_fetch' 让 price-preview 从未被调用，
    // 创建态六价表恒只有表头。在「连接与模型」选完模型即后台加载六价，切到
    // 价格步骤立即看到数据；signature 去重保证同一组参数只请求一次。
    if (
      !shouldFetchCreatePricePreview(configurationSection, models.length > 0)
    ) {
      return
    }
    if (models.length === 0) {
      // oxlint-disable-next-line react/set-state-in-effect -- wizard state-machine reset on open/provider change; React Compiler lint advisory only, no runtime behavior change
      setPricePreview({ status: 'idle', items: [] })
      return
    }
    const key = currentKey.trim()
    const needsKey = !isUterApiTarget && !isUterRouteProvider
    if (needsKey && !key) {
      setPricePreview({ status: 'idle', items: [] })
      return
    }
    const previewConfig =
      pricingConfigForReview ?? DEFAULT_WIZARD_PRICING_CONFIG
    const previewRuleValue = Number(previewConfig?.value)
    const previewRule =
      previewConfig && Number.isFinite(previewRuleValue)
        ? {
            basis: previewConfig.basis,
            base_price_kind: previewConfig.base_price_kind,
            mode: previewConfig.mode,
            value: previewRuleValue,
            dimensions: previewConfig.dimensions,
            dimension_values: previewConfig.dimension_values,
          }
        : undefined
    const signature = [
      currentType,
      currentBaseUrl,
      isUterApiTarget ? selectedUterapiGroupKey : '',
      isUterApiTarget ? '' : key,
      models.join(','),
      currentModelMapping,
      JSON.stringify(previewRule ?? null),
    ].join('|')
    if (pricePreviewSignatureRef.current === signature) return
    pricePreviewSignatureRef.current = signature
    setPricePreview({ status: 'loading', items: [] })
    void previewChannelPrices({
      type: currentType,
      base_url: currentBaseUrl,
      key: isUterApiTarget || isUterRouteProvider ? undefined : key,
      group: isUterApiTarget ? selectedUterapiGroupKey : undefined,
      models,
      model_mapping: currentModelMapping,
      pricing_rule: previewRule,
    })
      .then((items) => {
        if (pricePreviewSignatureRef.current !== signature) return
        setPricePreview({ status: 'done', items })
      })
      .catch((error) => {
        if (pricePreviewSignatureRef.current !== signature) return
        setPricePreview({
          status: 'error',
          items: [],
          error: getServerErrorMessage(error, t('Failed to fetch prices')),
        })
      })
  }, [
    isEditing,
    providerTarget,
    configurationSection,
    requiresDraftForPricing,
    currentModelsArray,
    currentKey,
    currentType,
    currentBaseUrl,
    currentModelMapping,
    isUterApiTarget,
    isUterRouteProvider,
    selectedUterapiGroupKey,
    pricingConfigForReview,
    t,
  ])

  // 编辑态只读官方价预览：与创建态的 pricePreview 完全对称，但走服务端按
  // channelId 解析已存密钥的只读端点，浏览器只持有掩码密钥、绝不回传凭据。
  // 它只用于展示当前官方价/渠道价，不写任何价格行或版本，也不触碰表单的
  // 未提交状态；Uter-API 已有独立的目录预览组件，这里不重复拉取。
  const [savedPricePreview, setSavedPricePreview] = useState<{
    status: 'idle' | 'loading' | 'done' | 'error'
    items: ChannelModelPricingRecord[]
    error?: string
  }>({ status: 'idle', items: [] })
  const savedPricePreviewSignatureRef = useRef('')
  useEffect(() => {
    if (!isEditing || effectiveChannelId == null) return
    if (isUterApiTarget) return
    // 同一个根因：六步向导不再产生 'pricing_fetch'，进入价格步骤时 section 实为
    // 'pricing'。旧门槛让编辑态 Uter-Router/Claude/GPT 的只读六价预览也从不触发。
    if (!shouldFetchSavedPricePreview(configurationSection)) return
    const signature = [effectiveChannelId, currentModelsArray.join(',')].join(
      '|'
    )
    if (savedPricePreviewSignatureRef.current === signature) return
    savedPricePreviewSignatureRef.current = signature
    setSavedPricePreview({ status: 'loading', items: [] })
    void previewSavedChannelPrices(effectiveChannelId, currentModelsArray)
      .then((items) => {
        if (savedPricePreviewSignatureRef.current !== signature) return
        setSavedPricePreview({ status: 'done', items })
      })
      .catch((error) => {
        if (savedPricePreviewSignatureRef.current !== signature) return
        setSavedPricePreview({
          status: 'error',
          items: [],
          error: getServerErrorMessage(error, t('Failed to fetch prices')),
        })
      })
  }, [
    isEditing,
    effectiveChannelId,
    isUterApiTarget,
    configurationSection,
    currentModelsArray,
    t,
  ])

  // Edit-mode Uter-API prices follow the form model selection through the
  // read-only catalogue preview rendered below. Never seed persisted price
  // rows here: the saved channel and its billing group are not committed until
  // the operator presses Save, so writing now would silently rewrite a live
  // channel even if the operator cancels or the save fails.

  // Handle model operations
  const handleFillRelatedModels = useCallback(() => {
    // Uter 六步向导渠道（1001-1005）：「填入相关模型」只允许本渠道上游/已选/
    // 插件/重定向模型，绝不把全局 /api/models 的其他渠道模型灌进来。
    const candidates = isUterCustomWizardChannel(currentType)
      ? buildChannelModelOptions({
          channelType: currentType,
          allModels: [],
          upstreamModels: upstreamModelList,
          detectedModels: upstreamUpdateMeta.detectedModels,
          selectedModels: currentModelsArray,
          pluginModels: pluginExtensions.flatMap((plugin) => plugin.models),
          mappingTargets: modelMappingGuardrail.entries.map(
            (entry) => entry.target
          ),
        })
      : basicModels
    if (!candidates.length) {
      toast.info(t('No related models available for this channel type'))
      return
    }
    updateModels(candidates)
    toast.success(
      t('Filled {{count}} related model(s)', { count: candidates.length })
    )
  }, [
    currentType,
    upstreamModelList,
    upstreamUpdateMeta.detectedModels,
    currentModelsArray,
    pluginExtensions,
    modelMappingGuardrail.entries,
    basicModels,
    updateModels,
    t,
  ])

  const handleClearModels = useCallback(() => {
    form.setValue('models', '')
    toast.success(t('Cleared all models'))
  }, [form, t])

  const handleCopyModels = useCallback(async () => {
    const models = form.getValues('models')
    if (!models?.trim()) {
      toast.info(t('No models to copy'))
      return
    }
    await copyToClipboard(models)
  }, [form, copyToClipboard, t])

  // Select every model returned by upstream discovery without dropping
  // manually added or previously saved models.
  const handleSelectAllUpstreamModels = useCallback(() => {
    // 已被批量重定向的上游原名由请求别名代表，不能再追加回列表，
    // 否则同一模型会以原名和别名各占一格，把 82 个模型翻倍成 164。
    const models = mergeUpstreamModelsWithRedirects(
      parseModelsString(form.getValues('models') || ''),
      upstreamModelList.map(normalizeModelName).filter(Boolean),
      form.getValues('model_mapping') || ''
    )
    const additions = models.filter(
      (model) => !currentModelsArray.includes(model)
    )
    if (!additions.length) return
    const count = updateModels(additions, true)
    toast.success(t('Selected {{count}} upstream model(s)', { count }))
  }, [upstreamModelList, updateModels, t, form, currentModelsArray])

  // Handle adding prefill group models
  const handleAddPrefillGroup = useCallback(
    (group: { id: number; name: string; items: string | string[] }) => {
      try {
        const items = Array.isArray(group.items)
          ? group.items
          : JSON.parse(group.items)

        if (!Array.isArray(items)) {
          throw new Error('Invalid items format')
        }

        const count = updateModels(items, true)
        toast.success(
          t('Added {{count}} models from "{{name}}"', {
            count,
            name: group.name,
          })
        )
      } catch {
        toast.error(t('Failed to parse group items'))
      }
    },
    [updateModels, t]
  )

  // Handle model selection change from MultiSelect. Applying a fresh selection
  // must not re-expose upstream names that a redirect already publishes as an
  // alias; normalize them to the request name the channel actually serves.
  const handleModelsChange = useCallback(
    (selected: string[]) => {
      const normalized = normalizeSelectedModelsForRedirect(
        selected,
        form.getValues('model_mapping') || ''
      )
      form.setValue('models', formatModelsArray(normalized))
    },
    [form]
  )

  const taskPluginExtensionOptions = useMemo(
    () =>
      (taskPluginOptionsQuery.data ?? [])
        .filter(supportsNewAPIUpstream)
        .map((plugin) => ({
          value: plugin.key,
          label: plugin.name,
          hint: plugin.key,
          icon: <PluginIcon plugin={plugin} size={16} />,
        })),
    [taskPluginOptionsQuery.data]
  )

  // Binding an upstream plugin publishes its models like the type-61 prefill;
  // unbinding removes the models that no remaining bound plugin declares.
  const handleTaskExtendPluginKeysChange = useCallback(
    (keys: string[]) => {
      const plugins = taskPluginOptionsQuery.data ?? []
      const declaredBy = (bound: readonly string[]) =>
        new Set(
          plugins
            .filter((plugin) => bound.includes(plugin.key))
            .flatMap((plugin) => plugin.models)
        )
      const previous = form.getValues('task_extend_plugin_keys') ?? []
      const added = declaredBy(keys.filter((key) => !previous.includes(key)))
      const kept = declaredBy(keys)
      const dropped = declaredBy(previous.filter((key) => !keys.includes(key)))
      const models = parseModelsString(form.getValues('models') || '').filter(
        (model) => kept.has(model) || !dropped.has(model)
      )
      for (const model of added) {
        if (!models.includes(model)) models.push(model)
      }
      form.setValue('task_extend_plugin_keys', keys, { shouldDirty: true })
      form.setValue('models', models.join(','), { shouldDirty: true })
    },
    [form, taskPluginOptionsQuery.data]
  )

  const raiseMappingDraft = useCallback(
    (from: string, to: string, focus?: 'from' | 'to') => {
      mappingDraftTokenRef.current += 1
      setMappingDraftRequest({
        from,
        to,
        focus,
        token: mappingDraftTokenRef.current, // git-sec-allow: React ref counter not credential, owner=uter-ai, expires=2027-12-03
      })
    },
    []
  )

  // Open a mapping row for a model the user picked elsewhere and hand focus to
  // the editor in the routing block. Drafts are saved once both names are set.
  const requestMappingDraft = useCallback(
    (from: string, to: string) => {
      openAdvancedBlock('routing')
      raiseMappingDraft(from, to)
    },
    [raiseMappingDraft, openAdvancedBlock]
  )

  // Keep the model list in step with mappings edited from the redirect panel:
  // complete pairs publish the request name and hide the raw upstream name,
  // deleting a pair reverses that. The refs remember what this sync changed so
  // only its own additions and removals are undone.
  const syncModelsWithMapping = useCallback(
    (mapping: string) => {
      const aliasSet = new Set<string>()
      const targetSet = new Set<string>()
      let parsed: unknown
      try {
        parsed = JSON.parse(mapping.trim() || '{}')
      } catch {
        return
      }
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return
      for (const [from, to] of Object.entries(parsed)) {
        if (typeof to !== 'string' || !from.trim() || !to.trim()) continue
        aliasSet.add(from.trim())
        targetSet.add(to.trim())
      }
      let models = parseModelsString(form.getValues('models') || '')
      models = models.filter(
        (model) =>
          !(syncedAliasesRef.current.has(model) && !aliasSet.has(model))
      )
      for (const target of syncedTargetsRef.current) {
        if (!targetSet.has(target) && !models.includes(target)) {
          models.push(target)
        }
      }
      models = models.filter((model) => !targetSet.has(model))
      for (const alias of aliasSet) {
        if (!models.includes(alias)) models.push(alias)
      }
      syncedAliasesRef.current = aliasSet
      syncedTargetsRef.current = targetSet
      form.setValue('models', formatModelsArray(models))
    },
    [form]
  )

  const applyMappingPairs = useCallback(
    (pairs: ModelMappingPair[], sync: boolean) => {
      const merged = mergeModelMappingPairs(
        form.getValues('model_mapping') || '',
        pairs
      )
      if (merged === null) return
      form.setValue('model_mapping', merged, { shouldDirty: true })
      if (sync) syncModelsWithMapping(merged)
    },
    [form, syncModelsWithMapping]
  )

  const handleBatchMappingApply = useCallback(
    (result: ModelMappingBatchResult) =>
      applyMappingPairs(result.pairs, result.syncModels),
    [applyMappingPairs]
  )

  const handlePanelMappingChange = useCallback(
    (value: string) => {
      form.setValue('model_mapping', value, { shouldDirty: true })
    },
    [form]
  )

  const handlePanelMappingCommit = useCallback(
    (value: string) => {
      if (redirectSyncModels) syncModelsWithMapping(value)
    },
    [redirectSyncModels, syncModelsWithMapping]
  )

  const openRedirectPanel = useCallback(() => {
    // Pre-existing mappings count as already synced, so opening the panel
    // never rewrites the model list on its own.
    const models = new Set(parseModelsString(form.getValues('models') || ''))
    syncedAliasesRef.current = new Set(
      modelMappingGuardrail.entries
        .filter((entry) => models.has(entry.source))
        .map((entry) => entry.source)
    )
    syncedTargetsRef.current = new Set(
      modelMappingGuardrail.entries
        .filter((entry) => !models.has(entry.target))
        .map((entry) => entry.target)
    )
    setRedirectPanelOpen(true)
  }, [form, modelMappingGuardrail.entries])

  const closeRedirectPanel = useCallback(() => {
    setRedirectPanelOpen(false)
  }, [])

  // Open a draft without guessing or publishing a request name.
  const handleFetchedRedirect = useCallback(
    (model: string) => {
      if (window.innerWidth < REDIRECT_PANEL_MIN_VIEWPORT) {
        requestMappingDraft('', model)
        return
      }
      openRedirectPanel()
      raiseMappingDraft('', model, 'from')
    },
    [requestMappingDraft, openRedirectPanel, raiseMappingDraft]
  )

  // A create needs a row to hang pricing on before the real channel exists, so
  // the wizard opens a draft and the final step either promotes it (publish) or
  // writes new rows through a dedicated endpoint (Uter-API batch create). Only
  // the first leaves nothing behind: a draft the submit never promoted stays in
  // the channel list as a phantom second channel until the hourly expiry sweep
  // reclaims it. Retire it right after the channels exist, and only on the
  // success path — a failed submit keeps the draft so a retry reuses it.
  const discardUnusedDraft = useCallback(
    async (promotedDraftId?: number) => {
      const draftId = draftChannelIdRef.current
      if (draftId == null || draftId === promotedDraftId) return
      draftChannelIdRef.current = null
      setDraftChannelId(null)
      try {
        await deleteChannel(draftId)
        queryClient.invalidateQueries({ queryKey: channelsQueryKeys.lists() })
      } catch {
        // The expiry sweep is the backstop; a failed cleanup must not turn a
        // successful creation into an error.
      }
    },
    [queryClient]
  )

  // Cancelling the create wizard must retire the auto-created draft as well.
  // Otherwise every abandoned configuration leaves a disabled "ghost" channel
  // in the operator's list until the 24h expiry sweep. Editing has no draft id
  // (it works on the persisted row), so this is create-only by construction.
  // The delete is fire-and-forget: closing must stay responsive, and the
  // ref is cleared before awaiting so a concurrent retry cannot reuse the id.
  const discardDraftOnCancel = useCallback(() => {
    if (isEditing) return
    draftPromiseRef.current = null
    void discardUnusedDraft()
  }, [isEditing, discardUnusedDraft])

  // Handle successful submission
  const handleSuccess = useCallback(
    async (promotedDraftId?: number) => {
      await discardUnusedDraft(promotedDraftId)
      setDraftChannelId(null)
      queryClient.invalidateQueries({ queryKey: channelsQueryKeys.lists() })
      if (channelId) {
        queryClient.invalidateQueries({
          queryKey: channelsQueryKeys.detail(channelId),
        })
      }
      // Creation returns before the async price gate writes rows. Drop both the
      // aggregate pricing cache and every channel-model-pricing entry so an
      // edit immediately reflects the re-verification result instead of a
      // stale snapshot from before the save.
      invalidateChannelDerivedQueries(queryClient)
      queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-model-pricing'],
      })
      onOpenChange(false)
      setOpen(null)
    },
    [channelId, discardUnusedDraft, queryClient, onOpenChange, setOpen]
  )

  const confirmStatusCodeRisk = useCallback(
    (detailItems: string[]): Promise<boolean> =>
      new Promise((resolve) => {
        statusCodeRiskResolveRef.current = resolve
        setStatusCodeRiskDetailItems(detailItems)
        setStatusCodeRiskOpen(true)
      }),
    []
  )

  const handleStatusCodeRiskAction = useCallback((confirmed: boolean) => {
    setStatusCodeRiskOpen(false)
    setStatusCodeRiskDetailItems([])
    if (statusCodeRiskResolveRef.current) {
      statusCodeRiskResolveRef.current(confirmed)
      statusCodeRiskResolveRef.current = null
    }
  }, [])

  // Passthrough bypasses model redirect, overrides and conversion, so every
  // control that enables it (quick options, request section, header template)
  // routes through this single confirmation before the value changes.
  const confirmEnablePassthrough = useCallback(
    (kind: PassthroughKind): Promise<boolean> =>
      new Promise((resolve) => {
        passthroughWarningResolveRef.current?.(false)
        passthroughWarningResolveRef.current = resolve
        setPassthroughWarningKind(kind)
      }),
    []
  )

  const handlePassthroughWarningAction = useCallback((confirmed: boolean) => {
    setPassthroughWarningKind(null)
    if (passthroughWarningResolveRef.current) {
      passthroughWarningResolveRef.current(confirmed)
      passthroughWarningResolveRef.current = null
    }
  }, [])

  useEffect(() => {
    return () => {
      passthroughWarningResolveRef.current?.(false)
      passthroughWarningResolveRef.current = null
    }
  }, [])

  useEffect(() => {
    return () => {
      if (statusCodeRiskResolveRef.current) {
        statusCodeRiskResolveRef.current(false)
        statusCodeRiskResolveRef.current = null
      }
    }
  }, [])

  // The create wizard persists nothing until the operator presses Create. The
  // draft is created at that moment, and this pipeline writes the catalogue
  // prices the publish gate requires before the row is enabled. A failure keeps
  // the draft (visible in the list) so the operator can retry instead of losing
  // the whole configuration.
  const provisionCreatedChannel = useCallback(
    async (draftId: number) => {
      if (isBailianProvider) {
        const refreshed = await refreshBailianCatalog(draftId)
        if (refreshed && refreshed.success === false) {
          throw new Error(
            refreshed.message || t('Failed to sync channel catalog')
          )
        }
        const applied = await applyBailianCatalog(draftId)
        if (applied && applied.success === false) {
          throw new Error(
            applied.message || t('Failed to apply catalog metadata')
          )
        }
        return
      }
      if (isUterRouteProvider) {
        await syncUterRouteUpstream(draftId, currentBaseUrl || undefined)
        return
      }
      if (canAutoProvision) {
        await syncChannelUpstreamPrices(draftId)
      }
    },
    [
      isBailianProvider,
      isUterRouteProvider,
      canAutoProvision,
      currentBaseUrl,
      t,
    ]
  )

  const channelMutation = useChannelMutateForm({
    currentRow,
    isEditing,
    isMultiKeyChannel,
    isUterApiChannel: isUterApiTarget,
    draftChannelId,
    upstreamBillingGroup: editingBillingGroup,
    upstreamBillingGroupTouched: editingBillingGroupTouched,
    onSuccess: handleSuccess,
  })

  const isSubmitting = channelMutation.isPending || form.formState.isSubmitting

  // 六步向导的上一步/下一步。步骤顺序与 ChannelConfiguration 的 Tabs 完全
  // 一致，切换复用同一个 configurationSection 状态机，不新增第二套步骤状态，
  // 避免发现/校验跳转与可见步骤错位。第一步禁用上一步，最后一步禁用下一步。
  const wizardStepIndex = WIZARD_STEP_IDS.indexOf(
    toWizardStep(configurationSection)
  )
  const isFirstWizardStep = wizardStepIndex <= 0
  const isLastWizardStep = wizardStepIndex >= WIZARD_STEP_IDS.length - 1
  const goToWizardStep = useCallback(
    (offset: number) => {
      const next = WIZARD_STEP_IDS[wizardStepIndex + offset]
      if (next) setConfigurationSection(next)
    },
    [wizardStepIndex]
  )

  // Submit handler
  const onSubmit = useCallback(
    async (data: ChannelFormValues) => {
      if (isEditing && !channelData?.data) return
      if (!isEditing && (!providerTarget || !canEditSensitive)) return

      // Uter-Bailian also has no draft: the generic create endpoint inserts
      // the real channel and the backend runs the Bailian catalogue sync.
      if (!isEditing && isBailianProvider) {
        try {
          const response = await createChannel(
            transformFormDataToCreatePayload(data)
          )
          if (!response.success) {
            toast.error(response.message || t('Failed to create channel'))
            return
          }
          const createdId = response.data?.id ?? response.data?.ids?.[0]
          if (!createdId) {
            toast.error(t('Failed to create channel'))
            return
          }
          await handleSuccess()
        } catch (error) {
          handleServerError(error, t('Failed to create channel'))
        }
        return
      }

      // Uter-Router uses the same dedicated create endpoint as Uter-Claude:
      // one real channel is created, priced and activated in one request.
      // No draft row and no publish call exist for this provider.
      if (!isEditing && isUterRouteProvider) {
        // Apply the staged pricing rule (or the product default when the
        // panel never mounted) together with the create request.
        const pricingConfig =
          pricingConfigSnapshotRef.current ?? DEFAULT_WIZARD_PRICING_CONFIG
        const pricingValue = Number(pricingConfig?.value)
        if (!pricingConfig || !Number.isFinite(pricingValue)) {
          toast.error(t('Failed to create channel'))
          setConfigurationSection('pricing_config')
          return
        }
        const keys = String(data.key ?? '')
          .split(/\r?\n/)
          .map((key) => key.trim())
          .filter(Boolean)
        try {
          const response = await createUterAPIChannels({
            type: CHANNEL_TYPE_UTER_ROUTE,
            name: data.name?.trim() || t('Uter-Router'),
            slots: [
              {
                name: data.name?.trim() || t('Uter-Router'),
                group: 'default',
                keys,
              },
            ],
            group: (data.group ?? []).join(',') || 'default',
            base_url: data.base_url,
            pricing_rule: {
              basis: pricingConfig.basis,
              base_price_kind: pricingConfig.base_price_kind,
              mode: pricingConfig.mode,
              value: pricingValue,
              dimensions: pricingConfig.dimensions,
              dimension_values: pricingConfig.dimension_values,
            },
            batch_pricing_config: pricingConfig,
            pricing_schedule: scheduleDraftRef.current ?? undefined,
            models: data.models,
            model_mapping: data.model_mapping,
            idempotency_key: draftIdempotencyKeyRef.current ?? undefined,
          })
          if (
            response.success === false ||
            (response.data?.created ?? 0) === 0
          ) {
            toast.error(response.message || t('Failed to create channel'))
            return
          }
          // 创建态没有渠道 id，开关只暂存了意图；渠道建成后拿新 id 写入运营
          // 选择的值。默认开启，所以运营手工关闭也必须显式落库 false，否则
          // 缺省分支会把渠道重新视为开启。这是运营显式决定，禁止 AI 自动改写。
          // 写入失败不能吞掉「渠道已创建」这个既成事实，也不能回滚已成功的
          // 创建，故用 allSettled 并给可见 warning。
          {
            const createdIds = (response.data?.channels ?? [])
              .map((channel) => channel.channel_id)
              .filter((id): id is number => typeof id === 'number' && id > 0)
            if (createdIds.length > 0) {
              const results = await Promise.allSettled(
                createdIds.map((id) =>
                  setUterRouteMirrorMode(id, uterRouteMirrorMode)
                )
              )
              const allApplied = results.every(
                (result) =>
                  result.status === 'fulfilled' && result.value.success
              )
              if (!allApplied) {
                toast.warning(
                  t(
                    'Uter-Router channel created, but mirror mode setting could not be saved'
                  )
                )
              }
            }
          }
          await handleSuccess()
        } catch (error) {
          handleServerError(error, t('Failed to create channel'))
        }
        return
      }

      if (!isEditing && providerTarget?.kind === 'uterapi') {
        // A name the operator typed (or picked from the browser's history)
        // must survive creation. Selecting the Uter-API provider only seeds a
        // placeholder name via setValue without marking it dirty, so isDirty
        // cleanly distinguishes an operator choice from that placeholder.
        const nameState = form.getFieldState('name')
        const targetType =
          providerTargetChannelType(providerTarget) ?? CHANNEL_TYPE_UTER_API
        // 创建结果提示的品牌必须跟随实际创建的渠道类型，不能写死 Uter-API。
        // Uter-API / Uter-Router / Uter-Claude / Uter-GPT 共用这段创建分支。
        const createdBrand = t(channelTypeI18nKey(targetType))
        // 1001 保留历史上按上游分组生成的名称；1003/1004 是新品牌，默认名必须
        // 跟随所选渠道，否则会创建出「Uter-API-…」的 Claude/GPT 渠道。
        const defaultName =
          targetType === CHANNEL_TYPE_UTER_API
            ? undefined
            : t(channelTypeI18nKey(targetType))
        const operatorName =
          nameState.isDirty && data.name?.trim()
            ? data.name.trim()
            : defaultName
        const built = buildCredentialSlots(
          credentialSlots,
          (groupName) =>
            uterapiGroupSlots.find(
              (candidate) => candidate.name === groupName
            ) ?? null,
          // 与后端已存密钥回退契约一致：优先按分组 key 或显示名精确匹配；
          // 若系统设置只存了顶层旧密钥，则允许留空由后端按当前分组回退。
          // 存在其他分组槽位但未命中当前分组时 fail-closed。
          (group) => {
            // buildCredentialSlots 传入的是上游计费分组 key；系统设置槽位可能
            // 保存 key 或运营显示名，两种身份都必须能匹配到同一条已存密钥。
            const groupSlot =
              uterapiGroupSlots.find(
                (candidate) => candidate.group === group
              ) ??
              uterapiGroupSlots.find((candidate) => candidate.name === group) ??
              null
            if (!groupSlot) return false
            return (
              findSavedKeySourceForGroupWithFallback(
                providerKeySources,
                groupSlot.group,
                groupSlot.label
              ) !== null
            )
          },
          operatorName
        )
        // A row with no key may still fall back to the saved server key. Only
        // block when no group was chosen at all, or a row has neither a key nor
        // a saved fallback.
        if (built.empty || built.hasMissingKey) {
          toast.error(
            built.empty
              ? t('Choose a group and enter at least one API key')
              : t(
                  'Enter an API key for every group, or leave it empty to use the saved key'
                )
          )
          setConfigurationSection('connection')
          return
        }
        // Only an operator-edited branding is sent: otherwise each slot keeps
        // its own group's built-in logo on the backend (a batch can mix Claude
        // and Codex groups). Explicit empty strings are kept so clearing a logo
        // in the editor also survives creation.
        const operatorBranding = (() => {
          const light = data.branding_logo?.trim() ?? ''
          const dark = data.branding_logo_dark?.trim() ?? ''
          const auto = autoBrandingLogoRef.current
          const untouched = auto
            ? light === auto.light && dark === auto.dark
            : !light && !dark
          return untouched ? undefined : { logo: light, logo_dark: dark }
        })()
        const batchPricingConfig =
          pricingConfigSnapshotRef.current ?? DEFAULT_WIZARD_PRICING_CONFIG
        const batchPricingValue = Number(batchPricingConfig.value)
        if (!Number.isFinite(batchPricingValue)) {
          toast.error(
            t('Failed to create the {{channel}} channel', {
              channel: createdBrand,
            })
          )
          setConfigurationSection('pricing_config')
          return
        }
        try {
          const response = await createUterAPIChannels({
            type:
              providerTargetChannelType(providerTarget) ??
              CHANNEL_TYPE_UTER_API,
            slots: built.slots,
            group: (data.group ?? []).join(',') || 'default',
            pricing_rule: {
              basis: batchPricingConfig.basis,
              base_price_kind: batchPricingConfig.base_price_kind,
              mode: batchPricingConfig.mode,
              value: batchPricingValue,
              dimensions: batchPricingConfig.dimensions,
              dimension_values: batchPricingConfig.dimension_values,
            },
            batch_pricing_config: batchPricingConfig,
            pricing_schedule: scheduleDraftRef.current ?? undefined,
            models: data.models ?? '',
            model_mapping: data.model_mapping ?? '',
            // Same stable key the draft flow uses: a retried submit must reuse
            // the channels created by the first attempt, never duplicate them.
            idempotency_key: draftIdempotencyKeyRef.current ?? undefined,
            branding: operatorBranding,
          })
          const created = response.data?.created ?? 0
          // The create endpoint answers with a business-level ApiError
          // (success:false) when no channel could be created, and the action
          // config opts out of the global business-error toast. Surface it here
          // so a zero-create result is never reported as success.
          if (response.success === false || created === 0) {
            toast.error(
              response.message ||
                t('Failed to create the {{channel}} channel', {
                  channel: createdBrand,
                })
            )
            return
          }
          const pricingIssues = (response.data?.channels ?? []).filter(
            (channel) => channel.pricing_error
          ).length
          if (pricingIssues > 0) {
            toast.warning(
              t('{{channel}} channel created, but pricing sync failed', {
                channel: createdBrand,
              })
            )
          } else {
            toast.success(
              t('{{channel}} channel created', { channel: createdBrand })
            )
            const keyWarning = (response.data?.channels ?? []).find(
              (channel) => channel.key_warning
            )?.key_warning
            if (keyWarning) toast.warning(keyWarning)
          }
          // Claude/GPT 创建态没有渠道 id，镜像开关只暂存了意图；建成后拿新 id
          // 写入运营选择的值。默认开启，手工关闭也必须显式落库 false。写入失败
          // 不吞掉「渠道已创建」的事实，用 allSettled 并给可见 warning。
          if (created > 0 && mirrorBrand !== null) {
            const createdIds = (response.data?.channels ?? [])
              .map((channel) => channel.channel_id)
              .filter((id): id is number => typeof id === 'number' && id > 0)
            if (createdIds.length > 0) {
              const results = await Promise.allSettled(
                createdIds.map((id) =>
                  setUterMirrorMode(id, uterRouteMirrorMode)
                )
              )
              const allApplied = results.every(
                (result) =>
                  result.status === 'fulfilled' && result.value.success
              )
              if (!allApplied) {
                toast.warning(
                  t(
                    'Uter channel created, but mirror mode setting could not be saved'
                  )
                )
              }
            }
          }
          if (created > 0) {
            // No promoted draft: the batch endpoint wrote new rows, so the
            // wizard draft is retired here instead of lingering in the list.
            await handleSuccess()
          }
        } catch (error) {
          handleServerError(
            error,
            t('Failed to create the {{channel}} channel', {
              channel: createdBrand,
            })
          )
        }
        return
      }

      if (providerTarget?.kind !== 'uterapi' && !data.models?.trim()) {
        form.setError('models', {
          type: 'manual',
          message: ERROR_MESSAGES.REQUIRED_MODELS,
        })
        setConfigurationSection('models')
        setPendingErrorFocus('models')
        return
      }

      // Validate key is required when creating.
      // 托管渠道（Uter-API / Uter-Router / 百炼）的密钥取自系统设置里已保存
      // 的凭据，创建态允许留空（提交时由后端兜底）。必须与「获取模型」步骤
      // 的托管豁免（见 fetchDiscoveredModels 中的 managedKeyTarget）保持
      // 一致；否则 Uter-Router 留空 key 会在最终提交时被误判为缺少密钥。
      const submitManagedKeyTarget =
        providerTarget?.kind === 'uterapi' ||
        isUterRouteCredentialTarget ||
        isBailianProvider
      if (!isEditing && !submitManagedKeyTarget && !data.key?.trim()) {
        form.setError('key', {
          type: 'manual',
          message: ERROR_MESSAGES.REQUIRED_KEY,
        })
        setConfigurationSection('connection')
        setPendingErrorFocus('key')
        return
      }

      if (sensitiveLocked) {
        const dirtyFields = form.formState.dirtyFields as Partial<
          Record<keyof ChannelFormValues, unknown>
        >
        const hasSensitiveChanges = SENSITIVE_FORM_FIELDS.some((field) =>
          Boolean(dirtyFields[field])
        )
        if (hasSensitiveChanges) {
          toast.error(
            t('You do not have permission to edit sensitive channel settings.')
          )
          return
        }
      }

      // Validate status_code_mapping entries
      if (data.status_code_mapping?.trim()) {
        const invalidEntries = collectInvalidStatusCodeEntries(
          data.status_code_mapping
        )
        if (invalidEntries.length > 0) {
          const message = t(
            'Invalid status code mapping entries: {{entries}}',
            {
              entries: invalidEntries.join(', '),
            }
          )
          form.setError('status_code_mapping', { type: 'manual', message })
          openAdvancedBlock('request')
          setPendingErrorFocus('status_code_mapping')
          toast.error(message)
          return
        }

        const riskyRedirects = collectNewDisallowedStatusCodeRedirects(
          initialStatusCodeMappingRef.current,
          data.status_code_mapping
        )
        if (riskyRedirects.length > 0) {
          const confirmed = await confirmStatusCodeRisk(riskyRedirects)
          if (!confirmed) return
        }
      }

      // Validate model_mapping JSON format
      const hasModelMapping =
        typeof data.model_mapping === 'string' &&
        data.model_mapping.trim() !== ''
      const modelMappingValue = data.model_mapping || ''

      if (hasModelMapping) {
        const validation = validateModelMappingJson(modelMappingValue)
        if (!validation.valid) {
          form.setError('model_mapping', {
            type: 'manual',
            message: t(validation.error || 'Invalid model mapping'),
          })
          openAdvancedBlock('routing')
          setPendingErrorFocus('model_mapping')
          handleServerError(
            validation,
            t(validation.error || 'Invalid model mapping')
          )
          return
        }
      }

      // Normalize models array
      const normalizedModels = parseModelsString(data.models || '')

      // 重定向涉及的别名必须同时出现在渠道模型列表里，否则调用时选不到
      // 可用渠道。设置（含批量）重定向后自动补齐，不再要求手动添加。
      if (hasModelMapping) {
        const missingModels = findMissingModelsInMapping(
          modelMappingValue,
          normalizedModels
        )

        const shouldSyncMissing =
          missingModels.length > 0 &&
          hasModelConfigChanged(
            normalizedModels,
            data.model_mapping || '',
            initialModels,
            initialModelMappingRef.current
          )

        if (shouldSyncMissing) {
          const updatedModels = [
            ...new Set([...normalizedModels, ...missingModels]),
          ]
          data.models = formatModelsArray(updatedModels)
          form.setValue('models', data.models)
          toast.success(
            t('Filled {{count}} related model(s)', {
              count: missingModels.length,
            })
          )
        }
      }

      // Preflight the server's publish guard in place, but only on the same
      // condition the server uses: UpdateChannel reuses draftPublishBlockers
      // exclusively when the edit changes the served model identity
      // (controller/channel.go#channelEditPricingIdentityChanged). Editing a
      // name, a group or base_url never touches pricing on the server, so
      // blocking it here would strand the operator on a step that cannot be
      // fixed without inventing a price for a model the channel does not bill.
      // Missing rows stay informational — the server does not block on them.
      setPricingSubmitBlocked(false)
      // 凭据保存与价格计费正交：携带新控制台密码时跳过价格 preflight，
      // 避免"价格未定不能保存凭据 → 没凭据无法确定价格"的死锁。
      // 判定收敛在 channel-submit-guard，发布的服务端门禁不受影响。
      if (effectiveChannelId != null && pricingReadinessQuery.data) {
        const readiness = summarizeSelectedPricingReadiness(
          pricingRows,
          parseModelsString(data.models || ''),
          data.model_mapping || ''
        )
        // 新建渠道必然引入新的服务模型身份；编辑时与后端同构地比较身份。
        const pricingIdentityChanged = isEditing
          ? channelPricingIdentityChangedForEdit({
              currentModels: parseModelsString(data.models || ''),
              currentModelMapping: data.model_mapping || '',
              initialModels,
              initialModelMapping: initialModelMappingRef.current,
            })
          : true
        if (
          shouldBlockSubmitForPricing({
            hasPricingData: true,
            blockingCount: readiness.blocking.length,
            pricingIdentityChanged,
            formData: data,
          })
        ) {
          setPricingSubmitBlocked(true)
          setConfigurationSection('pricing_config')
          // 拦截必须有可见原因：此前静默 return 让用户以为"点了没反应"。
          toast.error(
            t('Set a billable sale price for {{models}} before saving', {
              models: readiness.blocking.join(', '),
            })
          )
          return
        }
      }

      try {
        // 兜底落库定价面板规则：面板的 600ms 防抖在"改完立刻保存"时可能
        // 尚未触发，导致用户选的规则从未写入后端、重开又显示默认值。
        // 必须在主保存之前写入，这样 UpdateChannel 读取的 origin 已是最新
        // 规则，preserveBatchPricingConfigOnUpdate 恢复时不会回退旧值。
        const pricingSnapshot = pricingConfigSnapshotRef.current
        const scheduleSnapshot = scheduleDraftRef.current

        if (isEditing) {
          // Strict save: every deferred write lands on the persisted channel
          // only now, immediately before the channel update itself.
          if (channelId != null) {
            if (pricingSnapshot) {
              await saveChannelBatchPricingConfig(channelId, pricingSnapshot)
            }
            if (scheduleSnapshot) {
              await setChannelPricingSchedule(channelId, scheduleSnapshot)
            }
            const pendingApply = pendingPricingApplyRef.current
            if (pendingApply) {
              await batchChannelModelPricing(channelId, {
                ...pendingApply,
                dry_run: false,
              })
              pendingPricingApplyRef.current = null
            }
            const stagedConsole = consoleCredentialsDraftRef.current
            if (stagedConsole) {
              await saveChannelUpstreamConsoleCredentials(
                channelId,
                stagedConsole
              )
              consoleCredentialsDraftRef.current = null
            }
          }
          await channelMutation.mutateAsync({ data })
          return
        }

        // Create: the draft channel is generated here, not while the operator
        // fills the wizard. A failed sync keeps the draft for a retry.
        let draftId: number
        try {
          draftId = draftChannelIdRef.current ?? (await createDraftChannel())
          await provisionCreatedChannel(draftId)
          // Persist the staged rule (or the product default when the panel
          // never mounted) so the new channel is billable from the first call.
          await saveChannelBatchPricingConfig(
            draftId,
            pricingSnapshot ?? DEFAULT_WIZARD_PRICING_CONFIG
          )
          const pendingApply = pendingPricingApplyRef.current
          if (pendingApply) {
            await batchChannelModelPricing(draftId, {
              ...pendingApply,
              dry_run: false,
            })
            pendingPricingApplyRef.current = null
          }
          if (scheduleSnapshot) {
            await setChannelPricingSchedule(draftId, scheduleSnapshot)
          }
          const stagedConsole = consoleCredentialsDraftRef.current
          if (stagedConsole) {
            await saveChannelUpstreamConsoleCredentials(draftId, stagedConsole)
            consoleCredentialsDraftRef.current = null
          }
        } catch (error) {
          // The draft row stays in the list so the operator can retry; the
          // wizard keeps its idempotency key and reuses it on the next submit.
          handleServerError(
            error,
            t('Failed to sync prices; the draft channel was kept for retry')
          )
          return
        }
        await channelMutation.mutateAsync({ data, draftChannelId: draftId })
      } catch {
        // The mutation reports the server error; keep the draft open for correction.
      }
    },
    [
      isEditing,
      providerTarget,
      canEditSensitive,
      sensitiveLocked,
      channelData,
      form,
      confirmStatusCodeRisk,
      channelMutation,
      createDraftChannel,
      provisionCreatedChannel,
      handleSuccess,
      effectiveChannelId,
      channelId,
      pricingReadinessQuery.data,
      pricingRows,
      credentialSlots,
      providerKeySources,
      uterapiGroupSlots,
      openAdvancedBlock,
      isUterRouteCredentialTarget,
      isUterRouteProvider,
      isBailianProvider,
      t,
      initialModels,
      uterRouteMirrorMode,
      mirrorBrand,
    ]
  )

  const onInvalid: SubmitErrorHandler<ChannelFormValues> = useCallback(
    (errors) => {
      const field = Object.keys(errors)[0]
      if (field) {
        const section = resolveStepSection(
          getChannelConfigurationSection(field),
          field
        )
        setConfigurationSection(section)
        if (section === 'other') {
          setExpandedAdvancedBlocks({ routing: true, request: true })
        }
        setPendingErrorFocus(field)
      }
      toast.error(t('Please fix the highlighted fields before saving'))
    },
    [
      t,
      resolveStepSection,
      setConfigurationSection,
      setExpandedAdvancedBlocks,
      setPendingErrorFocus,
    ]
  )

  useEffect(() => {
    if (!pendingErrorFocus || showProviderPicker) return
    const frame = window.requestAnimationFrame(() => {
      const panel = channelFormRef.current?.querySelector(
        '[role="tabpanel"]:not([hidden])'
      )
      const invalid = panel?.querySelector<HTMLElement>('[aria-invalid="true"]')
      const item = invalid?.closest<HTMLElement>('[data-slot="form-item"]')
      const controls =
        'input:not([type="hidden"]), textarea, button, [contenteditable="true"], [tabindex]:not([tabindex="-1"])'
      const focusTarget = invalid?.matches(controls)
        ? invalid
        : item?.querySelector<HTMLElement>(controls)
      item?.scrollIntoView({ block: 'center', behavior: 'smooth' })
      focusTarget?.focus({ preventScroll: true })
      setPendingErrorFocus(null)
    })
    return () => window.cancelAnimationFrame(frame)
  }, [pendingErrorFocus, configurationSection, showProviderPicker])

  // Handle drawer close
  const handleOpenChange = useCallback<
    NonNullable<ComponentProps<typeof Sheet>['onOpenChange']>
  >(
    (v, details) => {
      if (!v && isSubmitting) return
      if (
        !v &&
        showProviderPicker &&
        providerTarget &&
        details.reason === 'escape-key'
      ) {
        details.cancel()
        setChoosingProvider(false)
        return
      }
      // Phase 5 §2.5: editing with unsaved changes requires confirmation
      // before the form is reset. Creation drafts are intentionally exempt.
      if (!v && isEditing && formIsDirty) {
        details.cancel()
        setCloseConfirm(true)
        return
      }
      onOpenChange(v)
      if (!v) {
        discardDraftOnCancel()
        form.reset(CHANNEL_FORM_DEFAULT_VALUES)
        setClipboardConnectionInfo(null)
      }
    },
    [
      onOpenChange,
      form,
      isSubmitting,
      isEditing,
      formIsDirty,
      showProviderPicker,
      providerTarget,
      discardDraftOnCancel,
    ]
  )

  const proxyFields = (
    <FormField
      control={form.control}
      name='proxy'
      render={({ field }) => (
        <FormItem>
          <FormLabel>{t('Proxy Address')}</FormLabel>
          <FormControl>
            <Input placeholder={t('socks5://user:pass@host:port')} {...field} />
          </FormControl>
          <FormDescription>
            {t(
              'Network proxy for this channel (supports HTTP, HTTPS, SOCKS5, and SOCKS5H)'
            )}
          </FormDescription>
          <FormMessage />
        </FormItem>
      )}
    />
  )

  const systemPromptFields = (
    <FormField
      control={form.control}
      name='system_prompt'
      render={({ field }) => (
        <FormItem>
          <FormLabel>{t('System Prompt')}</FormLabel>
          <FormControl>
            <Textarea
              placeholder={t(
                'Enter system prompt (user prompt takes priority)'
              )}
              rows={3}
              {...field}
            />
          </FormControl>
          <FormDescription>
            {t('Default system prompt for this channel')}
          </FormDescription>
          <FormMessage />
        </FormItem>
      )}
    />
  )

  const systemPromptOverrideFields = (
    <FormField
      control={form.control}
      name='system_prompt_override'
      render={({ field }) => (
        <FormItem className='flex items-center justify-between'>
          <div className='space-y-0.5'>
            <FormLabel>{t('System Prompt Concatenation')}</FormLabel>
            <FormDescription>
              {t("Concatenate channel system prompt with user's prompt")}
            </FormDescription>
          </div>
          <FormControl>
            <Switch
              disabled={sensitiveLocked}
              checked={field.value}
              onCheckedChange={field.onChange}
            />
          </FormControl>
        </FormItem>
      )}
    />
  )

  const passthroughFields = (
    <FormField
      control={form.control}
      name='pass_through_body_enabled'
      render={({ field }) => (
        <FormItem className='flex items-center justify-between px-4 py-3'>
          <div className='space-y-0.5'>
            <FormLabel>{t('Pass Through Body')}</FormLabel>
            <FormDescription>
              {t(
                'Preserve upstream-specific fields when API formats match; bypasses model redirect, parameter override and format conversion'
              )}
            </FormDescription>
          </div>
          <FormControl>
            <Switch
              disabled={sensitiveLocked}
              checked={field.value}
              onCheckedChange={(value) => {
                if (!value) {
                  field.onChange(false)
                  return
                }
                void confirmEnablePassthrough('body').then((confirmed) => {
                  if (confirmed) field.onChange(true)
                })
              }}
            />
          </FormControl>
        </FormItem>
      )}
    />
  )

  const thinkingFields = (
    <FormField
      control={form.control}
      name='thinking_to_content'
      render={({ field }) => (
        <FormItem className='flex items-center justify-between px-4 py-3'>
          <div className='space-y-0.5'>
            <FormLabel>{t('Thinking to Content')}</FormLabel>
            <FormDescription>
              {t('Convert reasoning_content to <think> tag in content')}
            </FormDescription>
          </div>
          <FormControl>
            <Switch
              disabled={sensitiveLocked}
              checked={field.value}
              onCheckedChange={field.onChange}
            />
          </FormControl>
        </FormItem>
      )}
    />
  )

  const taskPollingFields = (
    <FormField
      control={form.control}
      name='disable_task_polling_sleep'
      render={({ field }) => (
        <FormItem className='flex items-center justify-between px-4 py-3'>
          <div className='space-y-0.5'>
            <FormLabel>{t('Skip async task polling delay')}</FormLabel>
            <FormDescription>
              {t(
                'Do not wait one second between polling async tasks for this channel'
              )}
            </FormDescription>
          </div>
          <FormControl>
            <Switch
              disabled={sensitiveLocked}
              checked={field.value}
              onCheckedChange={field.onChange}
            />
          </FormControl>
        </FormItem>
      )}
    />
  )

  const formatFields = currentType === 1 && (
    <FormField
      control={form.control}
      name='force_format'
      render={({ field }) => (
        <FormItem className='flex items-center justify-between px-4 py-3'>
          <div className='space-y-0.5'>
            <FormLabel>{t('Force Format')}</FormLabel>
            <FormDescription>
              {t(
                'Force format response to OpenAI standard (OpenAI channel only)'
              )}
            </FormDescription>
          </div>
          <FormControl>
            <Switch
              disabled={sensitiveLocked}
              checked={field.value}
              onCheckedChange={field.onChange}
            />
          </FormControl>
        </FormItem>
      )}
    />
  )

  const ollamaOpenAIChatFields = currentType === CHANNEL_TYPE_OLLAMA && (
    <FormField
      control={form.control}
      name='ollama_openai_chat'
      render={({ field }) => (
        <FormItem className='flex items-center justify-between px-4 py-3'>
          <div className='space-y-0.5'>
            <FormLabel>{t('Use OpenAI-compatible Ollama chat API')}</FormLabel>
            <FormDescription>
              {t(
                'Send chat completions to the OpenAI-compatible /v1/chat/completions instead of the native Ollama /api/chat'
              )}
            </FormDescription>
          </div>
          <FormControl>
            <Switch
              disabled={sensitiveLocked}
              checked={field.value === true}
              onCheckedChange={field.onChange}
            />
          </FormControl>
        </FormItem>
      )}
    />
  )

  const notesFields = (
    <div
      role='group'
      aria-label={t('Internal Notes')}
      className={channelConfigurationBlockClassName(
        configuration.blocks.internalNotes,
        'flex flex-col gap-4'
      )}
    >
      <SubHeading
        title={t('Internal Notes')}
        status={configuration.blocks.internalNotes}
        icon={<FileText className='h-4 w-4' />}
        iconTone='chart-3'
      />
      <div className='grid gap-4 sm:grid-cols-2'>
        <FormField
          control={form.control}
          name='tag'
          render={({ field }) => (
            <FormItem>
              <FormLabel>{t('Tag')}</FormLabel>
              <FormControl>
                <Input placeholder={t(FIELD_PLACEHOLDERS.TAG)} {...field} />
              </FormControl>
              <FormDescription>{t(FIELD_DESCRIPTIONS.TAG)}</FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name='remark'
          render={({ field }) => (
            <FormItem>
              <FormLabel>{t('Remark')}</FormLabel>
              <FormControl>
                <Textarea
                  placeholder={t(FIELD_PLACEHOLDERS.REMARK)}
                  rows={2}
                  {...field}
                />
              </FormControl>
              <FormDescription>{t(FIELD_DESCRIPTIONS.REMARK)}</FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>
    </div>
  )

  const httpProtocolFields = (
    <FormField
      control={form.control}
      name='http_protocol'
      render={({ field }) => (
        <FormItem>
          <FormLabel>{t('HTTP Protocol')}</FormLabel>
          <Select
            disabled={sensitiveLocked}
            items={[
              {
                value: 'auto',
                label: t('Auto'),
              },
              {
                value: 'http1',
                label: t('HTTP/1.1'),
              },
            ]}
            value={field.value || 'auto'}
            onValueChange={(value) => {
              const nextProtocol = value === 'http1' ? 'http1' : 'auto'
              field.onChange(nextProtocol)
              if (nextProtocol === 'http1') {
                form.setValue('http2_connection_shards', 1, {
                  shouldDirty: true,
                  shouldValidate: true,
                })
              }
            }}
          >
            <FormControl>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
            </FormControl>
            <SelectContent alignItemWithTrigger={false}>
              <SelectGroup>
                <SelectItem value='auto'>{t('Auto')}</SelectItem>
                <SelectItem value='http1'>{t('HTTP/1.1')}</SelectItem>
              </SelectGroup>
            </SelectContent>
          </Select>
          <FormDescription>
            {t(
              'Auto negotiates HTTP/2 when available. HTTP/1.1 forces multiple keep-alive connections under concurrency.'
            )}
          </FormDescription>
          <FormMessage />
        </FormItem>
      )}
    />
  )

  const httpShardsFields = (
    <FormField
      control={form.control}
      name='http2_connection_shards'
      render={({ field }) => {
        const http1Selected = currentHttpProtocol === 'http1'
        const shardItems = Array.from({ length: 8 }, (_, index) => {
          const value = String(index + 1)
          return { value, label: value }
        })
        return (
          <FormItem>
            <FormLabel>{t('HTTP/2 Connection Shards')}</FormLabel>
            <Select
              items={shardItems}
              value={String(field.value || 1)}
              disabled={sensitiveLocked || http1Selected}
              onValueChange={(value) => {
                field.onChange(Number(value))
              }}
            >
              <FormControl>
                <SelectTrigger disabled={sensitiveLocked || http1Selected}>
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent alignItemWithTrigger={false}>
                <SelectGroup>
                  {shardItems.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>
            <FormDescription>
              {http1Selected
                ? t(
                    'HTTP/2 connection shards are unavailable when HTTP/1.1 is selected.'
                  )
                : t(
                    'Spread HTTP/2 traffic across multiple reusable connections to the same upstream origin (1-8).'
                  )}
            </FormDescription>
            <FormMessage />
          </FormItem>
        )
      }}
    />
  )

  const tlsInsecureSkipVerifyFields = (
    <FormField
      control={form.control}
      name='tls_insecure_skip_verify'
      render={({ field }) => (
        <FormItem className='flex items-center justify-between px-4 py-3'>
          <div className='space-y-0.5'>
            <FormLabel>{t('Skip Upstream TLS Verification')}</FormLabel>
            <FormDescription>
              {t(
                'Accept upstream certificates that fail validation, such as self-signed ones. Only enable for trusted internal upstreams.'
              )}
            </FormDescription>
          </div>
          <FormControl>
            <Switch
              disabled={sensitiveLocked}
              checked={field.value}
              onCheckedChange={field.onChange}
            />
          </FormControl>
        </FormItem>
      )}
    />
  )

  const routingFields = (
    <div
      role='group'
      aria-label={t('Routing Strategy')}
      className={channelConfigurationBlockClassName(
        configuration.blocks.routingStrategy,
        'flex flex-col gap-4'
      )}
    >
      <SubHeading
        title={t('Routing Strategy')}
        status={configuration.blocks.routingStrategy}
        icon={<Route className='h-4 w-4' />}
        iconTone='info'
      />
      <div className='grid gap-4 sm:grid-cols-2'>
        <FormField
          control={form.control}
          name='priority'
          render={() => (
            <FormItem>
              <FormLabel>{t('Priority')}</FormLabel>
              <FormControl>
                <Input type='number' placeholder='0' {...priorityField} />
              </FormControl>
              <FormDescription>
                {t(FIELD_DESCRIPTIONS.PRIORITY)}
              </FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name='weight'
          render={() => (
            <FormItem>
              <FormLabel>{t('Weight')}</FormLabel>
              <FormControl>
                <Input type='number' placeholder='0' {...weightField} />
              </FormControl>
              <FormDescription>{t(FIELD_DESCRIPTIONS.WEIGHT)}</FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>

      <FormField
        control={form.control}
        name='test_model'
        render={({ field }) => (
          <FormItem>
            <FormLabel>{t('Test Model')}</FormLabel>
            <FormControl>
              <Input
                mono
                placeholder={t(FIELD_PLACEHOLDERS.TEST_MODEL)}
                {...field}
              />
            </FormControl>
            <FormDescription>
              {t(FIELD_DESCRIPTIONS.TEST_MODEL)}
            </FormDescription>
            <FormMessage />
          </FormItem>
        )}
      />

      <FormField
        control={form.control}
        name='auto_ban'
        render={({ field }) => (
          <FormItem className='flex items-center justify-between'>
            <div className='space-y-0.5'>
              <FormLabel>{t('Auto Ban')}</FormLabel>
              <FormDescription>
                {t(FIELD_DESCRIPTIONS.AUTO_BAN)}
              </FormDescription>
            </div>
            <FormControl>
              <Switch
                checked={field.value === 1}
                onCheckedChange={(checked) => field.onChange(checked ? 1 : 0)}
              />
            </FormControl>
          </FormItem>
        )}
      />
    </div>
  )

  const modelMappingFields = (
    <div
      role='group'
      aria-label={t('Model Mapping')}
      className={channelConfigurationBlockClassName(
        configuration.blocks.modelMapping
      )}
    >
      <FormField
        control={form.control}
        name='model_mapping'
        render={({ field }) => (
          <FormItem className='gap-2'>
            <div className='flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between'>
              <div className='space-y-1'>
                <div className='flex items-center gap-2'>
                  <FormLabel className='mb-0'>{t('Model Mapping')}</FormLabel>
                  <ChannelConfigurationStatusIndicator
                    status={configuration.blocks.modelMapping}
                  />
                  <LearnMore
                    triggerProps={{
                      type: 'button',
                      'aria-label': t('How model mapping works'),
                      className: 'size-4 rounded-full',
                    }}
                    contentProps={{
                      collisionPadding: 16,
                      className:
                        'w-96 max-w-[calc(100vw-2rem)] gap-3 p-4 text-sm',
                    }}
                  >
                    <PopoverTitle className='text-foreground'>
                      {t('Request flow')}
                    </PopoverTitle>
                    <div className='text-mono space-y-2 font-mono'>
                      {mappingPreviewPairs.map((pair) => (
                        <div
                          key={`${pair.source}-${pair.target}`}
                          className='grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-start gap-3'
                        >
                          <span className='min-w-0 wrap-anywhere'>
                            {pair.source}
                          </span>
                          <ArrowRight
                            className='mt-1 size-4 shrink-0'
                            aria-hidden='true'
                          />
                          <span className='min-w-0 wrap-anywhere'>
                            {pair.target}
                          </span>
                        </div>
                      ))}
                      {remainingMappingCount > 0 && (
                        <div>
                          +{remainingMappingCount} {t('more mapping')}
                          {remainingMappingCount > 1 ? 's' : ''}
                        </div>
                      )}
                    </div>
                    <PopoverDescription>
                      {t(
                        'Users call the model on the left. The platform forwards the request to the upstream model on the right.'
                      )}
                    </PopoverDescription>
                  </LearnMore>
                </div>
                <FormDescription>
                  {t(FIELD_DESCRIPTIONS.MODEL_MAPPING)}
                </FormDescription>
              </div>
            </div>
            <FormControl>
              <ModelMappingEditor
                value={field.value || ''}
                onChange={field.onChange}
                disabled={isSubmitting}
                sourceModelOptions={currentModelsArray}
                targetModelOptions={modelOptions.map((option) => option.value)}
                onBatchAdd={
                  canBatchMap
                    ? () =>
                        setBatchMapping({
                          source: batchMappingSource,
                        })
                    : undefined
                }
                draftRequest={redirectPanelActive ? null : mappingDraftRequest}
                onDraftRequestHandled={() => setMappingDraftRequest(null)}
              />
            </FormControl>
            {modelMappingGuardrail.invalidJson && (
              <Alert variant='destructive'>
                <AlertDescription>
                  {t('Model Mapping must be a JSON object like')}{' '}
                  <code className='text-mono-base font-mono'>
                    {'{"gpt-4":"Azure-GPT4"}'}
                  </code>
                  {t('. Please fix the JSON before saving.')}
                </AlertDescription>
              </Alert>
            )}
            {modelMappingGuardrail.missingSourceModels.length > 0 && (
              <Alert className='border-warning-soft bg-warning-soft text-warning-soft-foreground dark:border-warning/40 dark:text-warning-soft-foreground'>
                <AlertDescription className='flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between'>
                  <span>
                    {t('Add')}{' '}
                    {formatModelNames(
                      modelMappingGuardrail.missingSourceModels
                    )}{' '}
                    {t(
                      'to the Models list so users can use them before the mapping sends traffic upstream.'
                    )}
                  </span>
                  <div className='flex shrink-0 flex-wrap gap-2'>
                    <Button
                      type='button'
                      variant='outline'
                      size='sm'
                      onClick={() => {
                        updateModels([
                          ...currentModelsArray,
                          ...modelMappingGuardrail.missingSourceModels,
                        ])
                      }}
                    >
                      {t('Add missing models')}
                    </Button>
                    <Button
                      type='button'
                      variant='ghost'
                      size='sm'
                      onClick={() => setConfigurationSection('connection')}
                    >
                      {t('View models')}
                    </Button>
                  </div>
                </AlertDescription>
              </Alert>
            )}
            <FormMessage />
          </FormItem>
        )}
      />
    </div>
  )

  const redirectPanelNotice = (
    <Alert>
      <AlertDescription className='flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between'>
        <span>
          {t('Model mappings are being edited in the floating panel.')}
        </span>
        <Button
          type='button'
          variant='outline'
          size='sm'
          onClick={closeRedirectPanel}
        >
          {t('Close the panel to edit here')}
        </Button>
      </AlertDescription>
    </Alert>
  )

  const brandingEditor = !isAdvancedCustomLikeChannelType(currentType) ? (
    <ChannelBrandingEditor
      displayName={formValues.branding_display_name ?? ''}
      logo={formValues.branding_logo ?? ''}
      logoDark={formValues.branding_logo_dark ?? ''}
      fallbackLabel={t(
        CHANNEL_TYPES[currentType as keyof typeof CHANNEL_TYPES] ?? 'Channel'
      )}
      disabled={sensitiveLocked || isSubmitting}
      onDisplayNameChange={(value) =>
        form.setValue('branding_display_name', value, {
          shouldDirty: true,
          shouldValidate: true,
        })
      }
      onLogoChange={(value) =>
        form.setValue('branding_logo', value, {
          shouldDirty: true,
          shouldValidate: true,
        })
      }
      onLogoDarkChange={(value) =>
        form.setValue('branding_logo_dark', value, {
          shouldDirty: true,
          shouldValidate: true,
        })
      }
    />
  ) : null

  const basicSection = (
    <div className='scroll-mt-4'>
      <ChannelBasicSection>
        <div className='grid gap-6'>
          <FormField
            control={form.control}
            name='name'
            render={({ field }) => (
              <FormItem required>
                <FormLabel>{t('Name')}</FormLabel>
                <FormControl>
                  <Input placeholder={t(FIELD_PLACEHOLDERS.NAME)} {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        </div>

        {!isEditing && (
          <FormField
            control={form.control}
            name='status'
            render={({ field }) => (
              <FormItem className={sideDrawerSwitchItemClassName()}>
                <div className='flex flex-col gap-0.5'>
                  <FormLabel>{t('Enabled')}</FormLabel>
                  <FormDescription className='text-sm'>
                    {t('Enable or disable this channel')}
                  </FormDescription>
                </div>
                <FormControl>
                  <Switch
                    checked={field.value === 1}
                    onCheckedChange={(checked) =>
                      field.onChange(checked ? 1 : 2)
                    }
                  />
                </FormControl>
              </FormItem>
            )}
          />
        )}

        {currentType === 1 && (
          <fieldset disabled={sensitiveLocked} className='disabled:opacity-60'>
            <FormField
              control={form.control}
              name='openai_organization'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('OpenAI Organization')}</FormLabel>
                  <FormControl>
                    <Input placeholder={t('org-...')} {...field} />
                  </FormControl>
                  <FormDescription>
                    {sensitiveLocked
                      ? t('No permission to perform this action')
                      : t(FIELD_DESCRIPTIONS.OPENAI_ORG)}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />
          </fieldset>
        )}
      </ChannelBasicSection>
    </div>
  )

  const overrideFields = (
    <div
      role='group'
      aria-label={t('Override Rules')}
      className={channelConfigurationBlockClassName(
        configuration.blocks.overrideRules,
        'flex flex-col gap-4'
      )}
    >
      <SubHeading
        title={t('Override Rules')}
        status={configuration.blocks.overrideRules}
        icon={<Code className='h-4 w-4' />}
        iconTone='chart-4'
      />

      <FormField
        control={form.control}
        name='status_code_mapping'
        render={({ field }) => (
          <FormItem className='gap-2'>
            <div className='space-y-1'>
              <FormLabel>{t('Status Code Mapping')}</FormLabel>
              <FormDescription>
                {t('Map upstream status codes to different codes')}
              </FormDescription>
            </div>
            <FormControl>
              <JsonEditor
                value={field.value || ''}
                onChange={field.onChange}
                disabled={isSubmitting}
                keyPlaceholder='400'
                valuePlaceholder='500'
                keyLabel='Original Code'
                valueLabel='Mapped Code'
                emptyMessage={t('No status code mappings configured.')}
                template={{ '400': '500', '429': '503' }}
                valueType='string'
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        )}
      />

      {sensitiveLocked && (
        <p className='text-muted-foreground text-sm'>
          {t('No permission to perform this action')}
        </p>
      )}
      <fieldset
        disabled={sensitiveLocked}
        className='space-y-4 disabled:opacity-60'
      >
        <FormField
          control={form.control}
          name='param_override'
          render={({ field }) => (
            <FormItem className='gap-2 border-t pt-4'>
              <div className='flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between'>
                <div className='space-y-1'>
                  <FormLabel>{t('Parameter Override')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Override request parameters. Cannot override stream parameter.'
                    )}
                  </FormDescription>
                </div>
                <div className='flex flex-wrap gap-2'>
                  <Button
                    type='button'
                    variant='outline'
                    size='sm'
                    onClick={() => setParamOverrideEditorOpen(true)}
                  >
                    <Wand2 className='h-4.5 w-4.5' />
                    {t('Visual edit')}
                  </Button>
                  <Button
                    type='button'
                    variant='outline'
                    size='sm'
                    onClick={() => {
                      field.onChange(
                        JSON.stringify(
                          {
                            operations: [
                              {
                                path: 'temperature',
                                mode: 'set',
                                value: 0.7,
                                conditions: [
                                  {
                                    path: 'model',
                                    mode: 'prefix',
                                    value: 'gpt',
                                  },
                                ],
                                logic: 'AND',
                              },
                            ],
                          },
                          null,
                          2
                        )
                      )
                    }}
                  >
                    <Code className='h-4.5 w-4.5' />
                    {t('New Format Template')}
                  </Button>
                  <Button
                    type='button'
                    variant='ghost'
                    size='sm'
                    onClick={() => field.onChange('')}
                  >
                    {t('Clear')}
                  </Button>
                </div>
              </div>
              <FormControl>
                <JsonCodeEditor
                  value={field.value || ''}
                  onChange={field.onChange}
                  name={field.name}
                  onBlur={field.onBlur}
                  textareaRef={field.ref}
                  disabled={sensitiveLocked || isSubmitting}
                  placeholder={t(
                    'Override request parameters. Cannot override stream parameter.'
                  )}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name='header_override'
          render={({ field }) => (
            <FormItem className='gap-2 border-t pt-4'>
              <div className='flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between'>
                <div className='space-y-1'>
                  <FormLabel>{t('Request Header Override')}</FormLabel>
                  <FormDescription>
                    {t('Override request headers')}
                  </FormDescription>
                </div>
                <div className='flex flex-wrap gap-2'>
                  <Button
                    type='button'
                    variant='outline'
                    size='sm'
                    onClick={() =>
                      field.onChange(
                        JSON.stringify(
                          {
                            '*': true,
                            're:^X-Trace-.*$': true,
                            'X-Foo': '{client_header:X-Foo}',
                            Authorization: 'Bearer {api_key}',
                          },
                          null,
                          2
                        )
                      )
                    }
                  >
                    {t('Fill Template')}
                  </Button>
                  <Button
                    type='button'
                    variant='outline'
                    size='sm'
                    onClick={() => {
                      void confirmEnablePassthrough('headers').then(
                        (confirmed) => {
                          if (!confirmed) return
                          field.onChange(JSON.stringify({ '*': true }, null, 2))
                        }
                      )
                    }}
                  >
                    {t('Passthrough Template')}
                  </Button>
                  <Button
                    type='button'
                    variant='ghost'
                    size='sm'
                    onClick={() => field.onChange('')}
                  >
                    {t('Clear')}
                  </Button>
                </div>
              </div>
              <FormControl>
                <JsonCodeEditor
                  value={field.value || ''}
                  onChange={field.onChange}
                  name={field.name}
                  onBlur={field.onBlur}
                  textareaRef={field.ref}
                  disabled={sensitiveLocked || isSubmitting}
                  placeholder={t('Enter JSON to override request headers')}
                  heightClassName='h-40 min-h-40 max-h-40'
                />
              </FormControl>
              <FormDescription className='text-sm'>
                {t('Supported variables')}:{' '}
                <code className='bg-muted rounded px-1 py-0.5'>
                  {'{api_key}'}
                </code>{' '}
                — {t('Channel key')},{' '}
                <code className='bg-muted rounded px-1 py-0.5'>
                  {'{client_header:NAME}'}
                </code>{' '}
                — {t('Client header value')}
              </FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />
      </fieldset>
    </div>
  )

  const fieldPassthroughFields = FIELD_PASSTHROUGH_TYPES.has(currentType) && (
    <div
      role='group'
      aria-label={t('Field passthrough controls')}
      className={channelConfigurationBlockClassName(
        configuration.blocks.fieldPassthrough,
        'flex flex-col gap-4'
      )}
    >
      <CardHeading
        title={t('Field passthrough controls')}
        status={configuration.blocks.fieldPassthrough}
        icon={<SlidersHorizontal className='h-4 w-4' />}
        iconTone='chart-4'
      />
      <fieldset disabled={sensitiveLocked} className='disabled:opacity-60'>
        <div className='divide-border space-y-0 divide-y border-y'>
          <FormField
            control={form.control}
            name='allow_service_tier'
            render={({ field }) => (
              <FormItem className='flex items-center justify-between gap-3 px-4 py-3'>
                <div className='space-y-0.5'>
                  <FormLabel className='text-sm'>
                    {t('Allow service_tier passthrough')}
                  </FormLabel>
                  <FormDescription>
                    {t('Pass through the service_tier field')}
                  </FormDescription>
                </div>
                <FormControl>
                  <Switch
                    disabled={sensitiveLocked}
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </FormItem>
            )}
          />

          {OPENAI_FIELD_PASSTHROUGH_TYPES.has(currentType) && (
            <>
              <FormField
                control={form.control}
                name='disable_store'
                render={({ field }) => (
                  <FormItem className='flex items-center justify-between gap-3 px-4 py-3'>
                    <div className='space-y-0.5'>
                      <FormLabel className='text-sm'>
                        {t('Disable store passthrough')}
                      </FormLabel>
                      <FormDescription>
                        {t('When enabled, the store field will be blocked')}
                      </FormDescription>
                    </div>
                    <FormControl>
                      <Switch
                        disabled={sensitiveLocked}
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name='allow_safety_identifier'
                render={({ field }) => (
                  <FormItem className='flex items-center justify-between gap-3 px-4 py-3'>
                    <div className='space-y-0.5'>
                      <FormLabel className='text-sm'>
                        {t('Allow safety_identifier passthrough')}
                      </FormLabel>
                      <FormDescription>
                        {t('Pass through the safety_identifier field')}
                      </FormDescription>
                    </div>
                    <FormControl>
                      <Switch
                        disabled={sensitiveLocked}
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name='allow_include_obfuscation'
                render={({ field }) => (
                  <FormItem className='flex items-center justify-between gap-3 px-4 py-3'>
                    <div className='space-y-0.5'>
                      <FormLabel className='text-sm'>
                        {t('Allow include usage obfuscation passthrough')}
                      </FormLabel>
                      <FormDescription>
                        {t(
                          'Pass through the include field for usage obfuscation'
                        )}
                      </FormDescription>
                    </div>
                    <FormControl>
                      <Switch
                        disabled={sensitiveLocked}
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name='allow_inference_geo'
                render={({ field }) => (
                  <FormItem className='flex items-center justify-between gap-3 px-4 py-3'>
                    <div className='space-y-0.5'>
                      <FormLabel className='text-sm'>
                        {t('Allow inference geography passthrough')}
                      </FormLabel>
                      <FormDescription>
                        {t(
                          'Pass through the inference_geo field for geographic routing'
                        )}
                      </FormDescription>
                    </div>
                    <FormControl>
                      <Switch
                        disabled={sensitiveLocked}
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </FormControl>
                  </FormItem>
                )}
              />
            </>
          )}

          {CLAUDE_FIELD_PASSTHROUGH_TYPES.has(currentType) && (
            <>
              {currentType === 14 && (
                <FormField
                  control={form.control}
                  name='allow_inference_geo'
                  render={({ field }) => (
                    <FormItem className='flex items-center justify-between gap-3 px-4 py-3'>
                      <div className='space-y-0.5'>
                        <FormLabel className='text-sm'>
                          {t('Allow inference_geo passthrough')}
                        </FormLabel>
                        <FormDescription>
                          {t(
                            'Pass through the inference_geo field for Claude data residency region control'
                          )}
                        </FormDescription>
                      </div>
                      <FormControl>
                        <Switch
                          disabled={sensitiveLocked}
                          checked={field.value}
                          onCheckedChange={field.onChange}
                        />
                      </FormControl>
                    </FormItem>
                  )}
                />
              )}

              <FormField
                control={form.control}
                name='allow_speed'
                render={({ field }) => (
                  <FormItem className='flex items-center justify-between gap-3 px-4 py-3'>
                    <div className='space-y-0.5'>
                      <FormLabel className='text-sm'>
                        {t('Allow speed passthrough')}
                      </FormLabel>
                      <FormDescription>
                        {t(
                          'Pass through the speed field for Claude inference speed mode control'
                        )}
                      </FormDescription>
                    </div>
                    <FormControl>
                      <Switch
                        disabled={sensitiveLocked}
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </FormControl>
                  </FormItem>
                )}
              />

              {currentType === 14 && (
                <FormField
                  control={form.control}
                  name='claude_beta_query'
                  render={({ field }) => (
                    <FormItem className='flex items-center justify-between gap-3 px-4 py-3'>
                      <div className='space-y-0.5'>
                        <FormLabel className='text-sm'>
                          {t('Allow Claude beta query passthrough')}
                        </FormLabel>
                        <FormDescription>
                          {t(
                            'Pass through the anthropic-beta header for beta features'
                          )}
                        </FormDescription>
                      </div>
                      <FormControl>
                        <Switch
                          disabled={sensitiveLocked}
                          checked={field.value}
                          onCheckedChange={field.onChange}
                        />
                      </FormControl>
                    </FormItem>
                  )}
                />
              )}
            </>
          )}
        </div>
      </fieldset>
    </div>
  )

  let modelSyncStatusText = t('Not synced yet')
  let modelSyncBadgeVariant: 'secondary' | 'warning' | 'default' = 'secondary'
  if (discovery.status === 'loading') {
    modelSyncStatusText = t('Syncing...')
  } else if (discovery.status === 'success') {
    modelSyncStatusText = t('{{count}} models fetched', {
      count: discovery.models.length,
    })
    modelSyncBadgeVariant = 'default'
  } else if (discovery.status === 'error') {
    modelSyncStatusText = t('Sync failed')
    modelSyncBadgeVariant = 'warning'
  } else if (discovery.status === 'stale') {
    modelSyncStatusText = t('Needs refresh')
    modelSyncBadgeVariant = 'warning'
  }

  // Nothing is fetched, written or verified before the operator presses
  // Create. This panel states the pipeline that will run at submit time
  // instead of showing live progress for a draft that no longer exists.
  const autoProvisionPanel = canAutoProvision ? (
    <section
      aria-live='polite'
      className='border-border/60 bg-muted/10 space-y-3 rounded-lg border p-4'
    >
      <div className='space-y-1'>
        <p className='font-medium'>{t('Automatic setup on create')}</p>
        <p className='text-muted-foreground text-sm'>
          {t(
            'Model catalogue, upstream prices, price reconciliation and billing rules are fetched, applied and verified when you press Create Channel. Nothing is written before that.'
          )}
        </p>
      </div>
    </section>
  ) : null

  const modelsSection = (
    <div className='scroll-mt-4'>
      <ChannelModelsSection
        description={
          isEditing || !isUterWizardChannel
            ? undefined
            : t('Models and groups to publish with this channel.')
        }
      >
        <div className='space-y-6' data-channel-form-stack='models'>
          {isUterWizardChannel &&
          MODEL_FETCHABLE_TYPES.has(currentType) &&
          !isBailianProvider &&
          !isUterRouteProvider ? (
            <section
              aria-live='polite'
              className='border-border/60 bg-muted/10 space-y-3 rounded-lg border p-4'
            >
              <div className='flex flex-wrap items-start justify-between gap-3'>
                <div className='space-y-1'>
                  <p className='font-medium'>{t('Model information sync')}</p>
                  <p className='text-muted-foreground text-sm'>
                    {t(
                      'Sync the upstream model catalog and metadata before choosing models.'
                    )}
                  </p>
                </div>
                <Button
                  type='button'
                  size='sm'
                  variant='outline'
                  onClick={() => void handleFetchModels()}
                  disabled={
                    !canDiscoverModels || discovery.status === 'loading'
                  }
                >
                  <RefreshCw
                    className={cn(
                      'size-4',
                      discovery.status === 'loading' && 'animate-spin'
                    )}
                    aria-hidden='true'
                  />
                  {t('Sync model information')}
                </Button>
              </div>
              <div className='flex flex-wrap items-center gap-2 text-sm'>
                <span className='text-muted-foreground'>
                  {t('Sync status')}:
                </span>
                <Badge variant={modelSyncBadgeVariant}>
                  {modelSyncStatusText}
                </Badge>
                {!canDiscoverModels ? (
                  <span className='text-muted-foreground text-xs'>
                    {t('No permission to perform this action')}
                  </span>
                ) : null}
              </div>
              <div className='flex flex-wrap items-center gap-1.5'>
                <span className='text-muted-foreground text-xs'>
                  {t('Synced fields')}:
                </span>
                {[
                  'Model ID',
                  'Model name',
                  'Vendor',
                  'Model type',
                  'Capabilities',
                  'Context window',
                  'Max output',
                  'Input modalities',
                  'Output modalities',
                ].map((field) => (
                  <Badge key={field} variant='outline' className='font-normal'>
                    {t(field)}
                  </Badge>
                ))}
              </div>
            </section>
          ) : null}
          {(isBailianProvider || isUterRouteProvider) && (
            <section className='space-y-3'>
              <div>
                <p className='font-medium'>{t('Model information sync')}</p>
                <p className='text-muted-foreground text-sm'>
                  {t(
                    isUterRouteProvider
                      ? 'Sync the official model catalog and billing ratios before choosing models.'
                      : 'Sync the upstream catalog, model metadata and reference prices before choosing models.'
                  )}
                </p>
              </div>
              {baseUrlChanged ? (
                <div className='border-warning/40 bg-warning-soft flex flex-wrap items-center justify-between gap-3 rounded-lg border p-3'>
                  <div className='space-y-1'>
                    <p className='font-medium'>
                      {t('Gateway address changed')}
                    </p>
                    <p className='text-muted-foreground text-sm'>
                      {t(
                        'Models and prices still come from the saved address. Refresh with the new address before saving, then sync prices.'
                      )}
                    </p>
                  </div>
                  <Button
                    type='button'
                    size='sm'
                    variant='outline'
                    onClick={() => void refreshModelsFromNewAddress()}
                    disabled={isRefreshingAddress}
                  >
                    <RefreshCw
                      className={cn(
                        'size-4',
                        isRefreshingAddress && 'animate-spin'
                      )}
                      aria-hidden='true'
                    />
                    {t('Refresh models from new address')}
                  </Button>
                </div>
              ) : null}
              {isBailianProvider && (
                <BailianChannelPanel
                  channelId={effectiveChannelId}
                  baseUrl={formValues.base_url ?? ''}
                  onChangeBaseUrl={(value) =>
                    form.setValue('base_url', value, {
                      shouldDirty: true,
                      shouldValidate: true,
                    })
                  }
                />
              )}
              {isUterRouteProvider && (
                <UterRouteChannelPanel
                  channelId={effectiveChannelId}
                  baseUrl={formValues.base_url ?? ''}
                  onChangeBaseUrl={(value) =>
                    form.setValue('base_url', value, {
                      shouldDirty: true,
                      shouldValidate: true,
                    })
                  }
                />
              )}
            </section>
          )}
          <div className='border-border/60 bg-muted/10 rounded-lg border p-4'>
            {(currentType === CHANNEL_TYPE_UTER ||
              (isUterWizardChannel &&
                UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES.has(currentType))) &&
              canBindTaskPlugin &&
              taskPluginOptionsQuery.isSuccess &&
              !showProviderPicker && (
                <FormField
                  control={form.control}
                  name='task_extend_plugin_keys'
                  render={({ field }) => (
                    <FormItem className='mb-4'>
                      <FormLabel>{t('Upstream task plugins')}</FormLabel>
                      <FormControl>
                        <MultiSelect
                          options={taskPluginExtensionOptions}
                          selected={field.value ?? []}
                          onChange={handleTaskExtendPluginKeysChange}
                          placeholder={t(
                            'Select the task plugins installed on the upstream gateway'
                          )}
                          maxVisibleChips={8}
                          disabled={!canEditSensitive}
                        />
                      </FormControl>
                      <FormDescription>
                        {t(
                          'This channel serves the models of every selected plugin. The upstream Uter gateway must have the same plugins installed.'
                        )}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}
            <Separator className='my-4' />

            <div className='space-y-3'>
              <div>
                <p className='text-sm font-medium'>{t('Quick actions')}</p>
                <p className='text-muted-foreground text-sm'>
                  {t(
                    'Use presets or upstream discovery to populate the model list faster.'
                  )}
                </p>
              </div>
              <div className='flex flex-wrap gap-2'>
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  onClick={handleFillRelatedModels}
                  disabled={!basicModels.length}
                >
                  <FileText className='h-4.5 w-4.5' aria-hidden='true' />
                  {t('Fill Related Models')}
                </Button>
                {MODEL_FETCHABLE_TYPES.has(currentType) && (
                  <>
                    <Button
                      type='button'
                      variant='outline'
                      size='sm'
                      onClick={handleFetchModels}
                      disabled={
                        !canDiscoverModels || discovery.status === 'loading'
                      }
                    >
                      <Sparkles className='h-4.5 w-4.5' aria-hidden='true' />
                      {t('Fetch from Upstream')}
                    </Button>
                    {!canDiscoverModels && (
                      <span className='text-muted-foreground basis-full text-xs'>
                        {t('No permission to perform this action')}
                      </span>
                    )}
                  </>
                )}
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  onClick={handleCopyModels}
                  disabled={currentModelsArray.length === 0}
                  title={
                    currentModelsArray.length === 0
                      ? t('No models selected')
                      : undefined
                  }
                >
                  <Copy className='h-4.5 w-4.5' aria-hidden='true' />
                  {t('Copy All')}
                </Button>
                {isUterWizardChannel && (
                  <Button
                    type='button'
                    variant='outline'
                    size='sm'
                    onClick={handleSelectAllUpstreamModels}
                    disabled={
                      upstreamModelList.length === 0 ||
                      allUpstreamModelsSelected
                    }
                    title={selectAllTitle}
                  >
                    <CheckCheck className='h-4.5 w-4.5' aria-hidden='true' />
                    {t('Select All')}
                  </Button>
                )}
                <Button
                  type='button'
                  variant='ghost'
                  size='sm'
                  onClick={handleClearModels}
                  disabled={currentModelsArray.length === 0}
                >
                  <Eraser className='h-4.5 w-4.5' aria-hidden='true' />
                  {t('Clear All')}
                </Button>
              </div>
              {prefillGroups.length > 0 && (
                <div className='flex flex-wrap items-center gap-2'>
                  <span className='text-muted-foreground text-xs'>
                    {t('Preset groups')}:
                  </span>
                  {prefillGroups.map((group) => (
                    <Button
                      key={group.id}
                      type='button'
                      variant='secondary'
                      size='sm'
                      onClick={() => handleAddPrefillGroup(group)}
                    >
                      {group.name}
                    </Button>
                  ))}
                </div>
              )}
            </div>

            <FormField
              control={form.control}
              name='models'
              render={() => (
                <FormItem
                  required
                  role='group'
                  aria-label={t('Models')}
                  data-channel-form-field='models'
                  className='mt-6 gap-2'
                >
                  <div className='flex items-start justify-between gap-3'>
                    <div className='min-w-0 space-y-1'>
                      <FormLabel>{t('Models')}</FormLabel>
                      <FormDescription>
                        {t(FIELD_DESCRIPTIONS.MODELS)}
                      </FormDescription>
                    </div>
                    <Button
                      type='button'
                      variant='outline'
                      size='sm'
                      onClick={() => setModelConfiguration({})}
                      disabled={
                        currentModelsArray.length === 0 &&
                        !pluginExtensions.some(
                          (plugin) => plugin.models.length > 0
                        )
                      }
                    >
                      <SlidersHorizontal
                        className='h-4.5 w-4.5'
                        aria-hidden='true'
                      />
                      {t('Configure Models')}
                    </Button>
                  </div>
                  <FormControl>
                    <MultiSelect
                      options={modelOptions}
                      selected={currentModelsArray}
                      onChange={handleModelsChange}
                      placeholder={t('Select models or add custom ones')}
                      allowCreate
                      createLabel='Add custom model "{{value}}"'
                      maxVisibleChips={8}
                      copyChipOnClick
                    />
                  </FormControl>
                  <div className='text-muted-foreground flex flex-wrap items-center gap-x-2 gap-y-1 text-xs'>
                    <Route className='size-4 shrink-0' aria-hidden='true' />
                    {mappingCount > 0 && (
                      <span>
                        {t('{{count}} model(s) redirected', {
                          count: mappingCount,
                        })}
                      </span>
                    )}
                    <Button
                      type='button'
                      variant='link'
                      size='inline'
                      className='text-sm'
                      onClick={() => openAdvancedBlock('routing')}
                    >
                      {mappingCount > 0
                        ? t('Edit mapping')
                        : t('Set up model redirects')}
                    </Button>
                  </div>
                  {canBindTaskPlugin &&
                    canHavePluginExtensions &&
                    !showProviderPicker && (
                      <>
                        {taskPluginOptionsQuery.isLoading && (
                          <LoadingState
                            inline
                            message={t('Loading plugins...')}
                          />
                        )}
                        {taskPluginOptionsQuery.isError && (
                          <ErrorState
                            className='min-h-0 p-3'
                            title={t('Failed to load plugins')}
                            onRetry={() => {
                              void taskPluginOptionsQuery.refetch()
                            }}
                          />
                        )}
                        <ChannelPluginExtensions
                          plugins={pluginExtensions}
                          selected={currentModelsArray}
                          onConfigure={(pluginKey) =>
                            setModelConfiguration({ pluginKey })
                          }
                        />
                      </>
                    )}
                  {modelMappingGuardrail.exposedTargetModels.length > 0 && (
                    <Alert className='border-warning-soft bg-warning-soft text-warning-soft-foreground dark:border-warning/40 dark:text-warning-soft-foreground'>
                      <AlertDescription className='flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between'>
                        <span>
                          {t('The mapped upstream model(s)')}{' '}
                          {formatModelNames(
                            modelMappingGuardrail.exposedTargetModels
                          )}{' '}
                          {t(
                            'are also listed here. Remove them from Models to keep the `/v1/models` response user-friendly and hide vendor-specific names.'
                          )}
                        </span>
                        <div className='flex shrink-0 flex-wrap gap-2'>
                          <Button
                            type='button'
                            variant='outline'
                            size='sm'
                            onClick={() => {
                              const hiddenTargets = new Set(
                                modelMappingGuardrail.exposedTargetModels
                              )
                              updateModels(
                                currentModelsArray.filter(
                                  (model) => !hiddenTargets.has(model)
                                )
                              )
                            }}
                          >
                            {t('Remove mapped targets')}
                          </Button>
                          <Button
                            type='button'
                            variant='ghost'
                            size='sm'
                            onClick={() => openAdvancedBlock('routing')}
                          >
                            {t('View mapping')}
                          </Button>
                        </div>
                      </AlertDescription>
                    </Alert>
                  )}
                  <FormMessage />
                </FormItem>
              )}
            />

            {MODEL_FETCHABLE_TYPES.has(currentType) && (
              <div aria-live='polite' className='mt-6 space-y-3'>
                {discovery.status === 'loading' && (
                  <LoadingState
                    className='min-h-0 py-4'
                    message={t('Fetching models...')}
                  />
                )}
                {discovery.status === 'error' && (
                  <ErrorState
                    className='min-h-0 p-3'
                    title={t('Failed to fetch models')}
                    description={getServerErrorMessage(
                      discovery.error,
                      t('Failed to fetch models')
                    )}
                    onRetry={() => {
                      void handleFetchModels()
                    }}
                  />
                )}
                {discovery.status === 'stale' && (
                  <Alert>
                    <AlertDescription>
                      {t(
                        'Connection settings changed. Fetch models again to refresh the list.'
                      )}
                      <Button
                        type='button'
                        variant='outline'
                        size='sm'
                        onClick={handleFetchModels}
                      >
                        {t('Fetch Models')}
                      </Button>
                    </AlertDescription>
                  </Alert>
                )}
                {discovery.status === 'success' &&
                  upstreamModelList.length === 0 && (
                    <EmptyState
                      className='min-h-0 p-3'
                      title={t('No models returned by the upstream')}
                      action={
                        <Button
                          type='button'
                          variant='outline'
                          size='sm'
                          onClick={handleFetchModels}
                        >
                          {t('Retry')}
                        </Button>
                      }
                    />
                  )}
                {discovery.status === 'success' &&
                  upstreamModelList.length > 0 && (
                    <div className='space-y-3'>
                      <div className='flex flex-wrap items-center justify-between gap-2'>
                        <p className='text-muted-foreground min-w-0 text-sm'>
                          {t(
                            'Probe substitutes only when clicked; each model makes one minimal upstream call.'
                          )}
                        </p>
                        <Button
                          type='button'
                          variant='outline'
                          size='sm'
                          disabled={
                            isProbingSubstitutions ||
                            upstreamModelList.length > 200
                          }
                          onClick={() => void handleProbeSubstitutions()}
                        >
                          {isProbingSubstitutions
                            ? t('Probing...')
                            : t('Probe model substitutions')}
                        </Button>
                      </div>
                      <UpstreamModelSelection
                        models={upstreamModelList}
                        selected={currentModelsArray}
                        existingModels={
                          isEditing ? initialModels : currentModelsArray
                        }
                        onChange={handleModelsChange}
                        showChanges={isEditing}
                        redirectModels={redirectModelList}
                        redirectSourceModels={redirectModelKeyList}
                        onRedirectModel={handleFetchedRedirect}
                        aliases={upstreamAliases}
                        priceAnomalies={upstreamPriceAnomalies}
                        providerByModel={modelProviderByModel}
                        substitutedModels={substitutionMap}
                      />
                      <div className='flex flex-wrap items-center justify-between gap-2'>
                        <p className='text-muted-foreground text-sm'>
                          {t(
                            'Redirect fetched upstream names to the names your users call.'
                          )}
                        </p>
                        <div className='flex flex-wrap gap-2'>
                          {viewportWide && (
                            <Button
                              type='button'
                              variant='outline'
                              size='sm'
                              onClick={
                                redirectPanelOpen
                                  ? closeRedirectPanel
                                  : openRedirectPanel
                              }
                            >
                              <PanelLeftOpen aria-hidden='true' />
                              {redirectPanelOpen
                                ? t('Hide redirect panel')
                                : t('Redirect panel')}
                            </Button>
                          )}
                          <Button
                            type='button'
                            variant='outline'
                            size='sm'
                            onClick={() =>
                              setBatchMapping({
                                source: 'upstream',
                              })
                            }
                          >
                            <ArrowRightLeft aria-hidden='true' />
                            {t('Batch redirect')}
                          </Button>
                        </div>
                      </div>
                    </div>
                  )}
                {isEditing && !previewModels && (
                  <p className='text-muted-foreground text-sm'>
                    {t(
                      'Model discovery uses the saved channel connection settings.'
                    )}
                  </p>
                )}
                {!isEditing && isBatchMode && (
                  <p className='text-muted-foreground text-sm'>
                    {t(
                      'Model discovery uses the first key; other keys are not tested.'
                    )}
                  </p>
                )}
              </div>
            )}
          </div>

          {isUterRouteProvider && (
            <UterRouteMirrorModeToggle
              channelId={channelId}
              checked={uterRouteMirrorMode}
              onCheckedChange={setUterRouteMirrorModeState}
              disabled={sensitiveLocked}
            />
          )}

          {mirrorBrand === 'claude' || mirrorBrand === 'gpt' ? (
            <UterMirrorModeToggle
              brand={mirrorBrand}
              channelId={channelId}
              checked={uterRouteMirrorMode}
              onCheckedChange={setUterRouteMirrorModeState}
              disabled={sensitiveLocked}
            />
          ) : null}

          <div className='border-border/60 rounded-lg border p-4'>
            <FormField
              control={form.control}
              name='group'
              render={({ field }) => (
                <FormItem required className='gap-2'>
                  <div className='space-y-1'>
                    <FormLabel>{t('Groups')}</FormLabel>
                    <FormDescription>
                      {t(FIELD_DESCRIPTIONS.GROUP)}
                    </FormDescription>
                  </div>
                  <FormControl>
                    {isLoadingGroups ? (
                      <Skeleton className='h-10 w-full' />
                    ) : (
                      <MultiSelect
                        options={groupOptions}
                        selected={field.value}
                        onChange={field.onChange}
                        placeholder={t(FIELD_PLACEHOLDERS.GROUP)}
                      />
                    )}
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </div>

          {isUterWizardChannel && (
            <div className='border-border/60 rounded-lg border p-4'>
              <ChannelModelWeightInline
                channelId={channelId}
                models={currentModelsArray}
              />
            </div>
          )}
        </div>
      </ChannelModelsSection>
    </div>
  )

  const connectionSection = (
    <div className='scroll-mt-4'>
      <ChannelApiAccessSection>
        {CHANNEL_TYPE_WARNINGS[currentType] && (
          <Alert>
            <AlertDescription>
              {t(CHANNEL_TYPE_WARNINGS[currentType])}
            </AlertDescription>
          </Alert>
        )}

        {sensitiveLocked && (
          <Alert className='border-warning-soft bg-warning-soft text-warning-soft-foreground dark:border-warning/40 dark:text-warning-soft-foreground'>
            <AlertDescription>
              {t('No permission to perform this action')}
            </AlertDescription>
          </Alert>
        )}

        {/* Secondary console-login cross-check is Uter-owned (1001-1005) only.
            Upstream new-api channels keep the API Key + Base URL contract. */}
        {isUterWizardChannel && (
          <ChannelConsoleCredentialsSection
            form={form}
            channelId={effectiveChannelId}
            sensitiveLocked={sensitiveLocked}
            primaryModels={upstreamModelList}
            // 创建态没有渠道行，已存密码来自系统设置里该分组的掩码。只要
            // 任一处有已存密码，就必须显示「留空以保留已存密码」，否则运营
            // 会误以为留空等于没配密码。
            hasStoredPassword={
              consoleHasPassword || providerPasswordMask.length > 0
            }
            onSaveCredentials={handleSaveConsoleCredentials}
            savingCredentials={savingConsoleCredentials}
            // 创建态没有渠道行，控制台密码只能来自系统设置；点眼睛时才
            // 走一次 step-up 揭示。编辑态渠道密码只写不读，后端没有揭示
            // 入口，因此不传该回调，眼睛只切换掩码显示。
            onRevealPassword={
              !isEditing && providerGroup
                ? async () =>
                    handleRevealProviderCredential(
                      channelProviderSecretOptionKey(providerGroup, 'password')
                    )
                : undefined
            }
            showAutoFill={Boolean(providerGroup)}
            onAutoFill={handleAutoFillConsole}
            autoFilling={autoFillingConsole}
          />
        )}

        <div className='border-border/60 bg-muted/10 rounded-lg border p-4'>
          <fieldset
            disabled={sensitiveLocked}
            className='space-y-4 disabled:opacity-60'
          >
            {/* Azure (type 3) */}
            {currentType === 3 && (
              <>
                <FormField
                  control={form.control}
                  name='base_url'
                  render={({ field }) => (
                    <FormItem required>
                      <FormLabel>{t('AZURE_OPENAI_ENDPOINT')}</FormLabel>
                      <FormControl>
                        <Input
                          mono
                          placeholder={t(
                            'e.g., https://docs-test-001.openai.azure.com'
                          )}
                          {...field}
                        />
                      </FormControl>
                      <FormDescription>
                        {t('Your Azure OpenAI endpoint URL')}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name='other'
                  render={({ field }) => (
                    <FormItem required>
                      <FormLabel>{t('Default API Version')}</FormLabel>
                      <FormControl>
                        <Input
                          placeholder={t('e.g., 2025-04-01-preview')}
                          {...field}
                        />
                      </FormControl>
                      <FormDescription>
                        {t('Default API version for this channel')}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name='azure_responses_version'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Responses API Version')}</FormLabel>
                      <FormControl>
                        <Input placeholder={t('e.g., preview')} {...field} />
                      </FormControl>
                      <FormDescription>
                        {t(
                          'Default Responses API version, if empty, will use the API version above'
                        )}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </>
            )}

            {/* Xunfei/Spark (type 18) */}
            {currentType === 18 && (
              <FormField
                control={form.control}
                name='other'
                render={({ field }) => (
                  <FormItem required>
                    <FormLabel>{t('Model Version')}</FormLabel>
                    <FormControl>
                      <Input placeholder={t('e.g., v2.1')} {...field} />
                    </FormControl>
                    <FormDescription>
                      {t(
                        'Spark model version, e.g., v2.1 (version number in API URL)'
                      )}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* OpenRouter (type 20) */}
            {currentType === 20 && (
              <FormField
                control={form.control}
                name='is_enterprise_account'
                render={({ field }) => (
                  <FormItem className='flex items-center justify-between'>
                    <div className='space-y-0.5'>
                      <FormLabel>{t('Enterprise Account')}</FormLabel>
                      <FormDescription>
                        {t(
                          'Enable if this is an OpenRouter enterprise account with special response format'
                        )}
                      </FormDescription>
                    </div>
                    <FormControl>
                      <Switch
                        disabled={sensitiveLocked}
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </FormControl>
                  </FormItem>
                )}
              />
            )}

            {/* AWS (type 33) */}
            {currentType === 33 && (
              <FormField
                control={form.control}
                name='aws_api_type'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('AWS API')}</FormLabel>
                    <Select
                      disabled={sensitiveLocked}
                      items={[
                        {
                          value: 'invoke_model',
                          label: t('InvokeModel (legacy)'),
                        },
                        {
                          value: 'mantle',
                          label: t('Mantle (Messages API)'),
                        },
                      ]}
                      onValueChange={field.onChange}
                      value={field.value ?? 'invoke_model'}
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent alignItemWithTrigger={false}>
                        <SelectGroup>
                          <SelectItem value='invoke_model'>
                            {t('InvokeModel (legacy)')}
                          </SelectItem>
                          <SelectItem value='mantle'>
                            {t('Mantle (Messages API)')}
                          </SelectItem>
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                    <FormDescription>
                      {t(
                        'Use Mantle for supported Claude models and automatic prompt caching. Keep InvokeModel for older models and Amazon Nova.'
                      )}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}
            {currentType === 33 && (
              <FormField
                control={form.control}
                name='aws_key_type'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('AWS Key Format')}</FormLabel>
                    <Select
                      disabled={sensitiveLocked}
                      items={[
                        {
                          value: 'ak_sk',
                          label: t('AccessKey / SecretAccessKey'),
                        },
                        {
                          value: 'api_key',
                          label: t('API Key'),
                        },
                      ]}
                      onValueChange={field.onChange}
                      value={field.value}
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder={t('Select key format')} />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent alignItemWithTrigger={false}>
                        <SelectGroup>
                          <SelectItem value='ak_sk'>
                            {t('AccessKey / SecretAccessKey')}
                          </SelectItem>
                          <SelectItem value='api_key'>
                            {t('API Key')}
                          </SelectItem>
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                    <FormDescription>
                      {field.value === 'api_key'
                        ? t('API Key mode: use APIKey|Region')
                        : t('AK/SK mode: use AccessKey|SecretAccessKey|Region')}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* AI Proxy Library (type 21) */}
            {currentType === 21 && (
              <FormField
                control={form.control}
                name='other'
                render={({ field }) => (
                  <FormItem required>
                    <FormLabel>{t('Knowledge Base ID')}</FormLabel>
                    <FormControl>
                      <Input placeholder={t('e.g., 123456')} {...field} />
                    </FormControl>
                    <FormDescription>
                      {t('Enter the knowledge base ID')}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* FastGPT (type 22) */}
            {currentType === 22 && (
              <FormField
                control={form.control}
                name='base_url'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Private Deployment URL')}</FormLabel>
                    <FormControl>
                      <Input placeholder={baseUrlPlaceholder} {...field} />
                    </FormControl>
                    <FormDescription>
                      {t(
                        'For private deployments, format: https://fastgpt.run/api/openapi'
                      )}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* SunoAPI (type 36) */}
            {currentType === 36 && (
              <FormField
                control={form.control}
                name='base_url'
                render={({ field }) => (
                  <FormItem required>
                    <FormLabel>
                      {t('API Base URL (Important: Not Chat API)')}
                    </FormLabel>
                    <FormControl>
                      <Input
                        mono
                        placeholder={t(
                          'e.g., https://api.example.com (path before /suno)'
                        )}
                        {...field}
                      />
                    </FormControl>
                    <FormDescription>
                      {t(
                        'Enter the path before /suno, usually just the domain'
                      )}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* Cloudflare Workers AI (type 39) */}
            {currentType === 39 && (
              <FormField
                control={form.control}
                name='other'
                render={({ field }) => (
                  <FormItem required>
                    <FormLabel>{t('Account ID')}</FormLabel>
                    <FormControl>
                      <Input
                        placeholder={t('e.g., d6b5da8hk1awo8nap34ube6gh')}
                        {...field}
                      />
                    </FormControl>
                    <FormDescription>
                      {t('Your Cloudflare Account ID')}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* SiliconFlow (type 40) */}
            {currentType === 40 && (
              <Alert>
                <AlertDescription>
                  {t('Referral link:')}{' '}
                  <a
                    href='https://cloud.siliconflow.cn/i/hij0YNTZ'
                    target='_blank'
                    rel='noopener noreferrer'
                    // 地址按规范用正文色 + 等宽；链接可识别性靠下划线，
                    // 不再把品牌色用在信息正文上（C-04）。
                    className='text-foreground text-mono hover:text-fg-link font-mono underline underline-offset-2'
                  >
                    {t('https://cloud.siliconflow.cn/i/hij0YNTZ')}
                  </a>
                </AlertDescription>
              </Alert>
            )}

            {/* Vertex AI (type 41) */}
            {currentType === 41 && (
              <>
                <FormField
                  control={form.control}
                  name='vertex_key_type'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Vertex AI Key Format')}</FormLabel>
                      <Select
                        disabled={sensitiveLocked}
                        items={[
                          { value: 'json', label: t('JSON') },
                          {
                            value: 'api_key',
                            label: t('API Key'),
                          },
                        ]}
                        onValueChange={field.onChange}
                        value={field.value}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent alignItemWithTrigger={false}>
                          <SelectGroup>
                            <SelectItem value='json'>{t('JSON')}</SelectItem>
                            <SelectItem value='api_key'>
                              {t('API Key')}
                            </SelectItem>
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                      <FormDescription>
                        {field.value === 'json'
                          ? t('JSON format supports service account JSON files')
                          : t('API Key mode (does not support batch creation)')}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name='vertex_api_version'
                  render={({ field }) => (
                    <FormItem className='flex items-center justify-between'>
                      <div className='space-y-0.5'>
                        <FormLabel>
                          {t('Use Vertex AI v1beta1 endpoint')}
                        </FormLabel>
                        <FormDescription>
                          {t(
                            'Switches Gemini and Imagen requests on this Vertex channel from v1 to v1beta1. Some features require v1beta1.'
                          )}
                        </FormDescription>
                      </div>
                      <FormControl>
                        <Switch
                          disabled={sensitiveLocked}
                          checked={field.value === 'v1beta1'}
                          onCheckedChange={(checked) =>
                            field.onChange(checked ? 'v1beta1' : 'v1')
                          }
                        />
                      </FormControl>
                    </FormItem>
                  )}
                />
                {vertexKeyType === 'api_key' && (
                  <FormField
                    control={form.control}
                    name='vertex_project_id'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Vertex AI Project ID')}</FormLabel>
                        <FormControl>
                          <Input
                            placeholder={t('e.g., my-project-123')}
                            {...field}
                          />
                        </FormControl>
                        <FormDescription>
                          {t(
                            'Optional. Without it, Google picks the region; with it, requests go to the deployment region below.'
                          )}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                )}
                {vertexKeyType === 'json' && (
                  <FormItem>
                    <FormLabel>{t('Service account JSON file(s)')}</FormLabel>
                    <FormControl>
                      <Input
                        type='file'
                        accept='.json,application/json'
                        multiple={isBatchMode}
                        onChange={async (e) => {
                          const fileList = e.target.files
                          const files = fileList ? [...fileList] : []
                          // allow re-selecting the same file
                          e.target.value = ''

                          if (files.length === 0) {
                            toast.info(t('Please upload key file(s)'))
                            return
                          }

                          const keys: unknown[] = []
                          for (const file of files) {
                            try {
                              const txt = await file.text()
                              keys.push(JSON.parse(txt))
                            } catch {
                              toast.error(
                                t('Failed to parse JSON file: {{name}}', {
                                  name: file.name,
                                })
                              )
                              return
                            }
                          }

                          if (keys.length === 0) {
                            toast.info(t('Please upload key file(s)'))
                            return
                          }

                          const keyValue = isBatchMode
                            ? JSON.stringify(keys)
                            : JSON.stringify(keys[0])

                          form.setValue('key', keyValue, {
                            shouldDirty: true,
                            shouldValidate: true,
                          })

                          toast.success(
                            t('Parsed {{count}} service account file(s)', {
                              count: keys.length,
                            })
                          )
                        }}
                      />
                    </FormControl>
                    <FormDescription>
                      {isBatchMode
                        ? t('Upload multiple JSON files in batch modes')
                        : t('Upload a single service account JSON file')}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
                <FormField
                  control={form.control}
                  name='other'
                  render={({ field }) => (
                    <FormItem required>
                      <FormLabel>{t('Deployment Region')}</FormLabel>
                      <FormControl>
                        <Textarea
                          placeholder={t(
                            'e.g., us-central1 or JSON format for model-specific regions'
                          )}
                          rows={3}
                          {...field}
                        />
                      </FormControl>
                      <FormDescription>
                        {t('Enter deployment region or JSON mapping:')} {'{'}
                        {t(
                          '"default": "us-central1", "claude-3-5-sonnet-20240620": "europe-west1"'
                        )}
                        {'}'}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </>
            )}

            {/* VolcEngine (type 45) */}
            {currentType === 45 && !doubaoApiEditUnlocked && (
              <FormField
                control={form.control}
                name='base_url'
                render={({ field }) => (
                  <FormItem required>
                    <FormLabel
                      className='cursor-pointer select-none'
                      onClick={handleApiConfigSecretClick}
                    >
                      {t('API Base URL')}
                    </FormLabel>
                    <Select
                      disabled={sensitiveLocked}
                      items={[
                        {
                          value: 'https://ark.cn-beijing.volces.com',
                          label: t('https://ark.cn-beijing.volces.com'),
                        },
                        {
                          value: 'https://ark.ap-southeast.bytepluses.com',
                          label: t('https://ark.ap-southeast.bytepluses.com'),
                        },
                      ]}
                      onValueChange={field.onChange}
                      value={
                        field.value === 'doubao-coding-plan'
                          ? 'https://ark.cn-beijing.volces.com'
                          : field.value || 'https://ark.cn-beijing.volces.com'
                      }
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent alignItemWithTrigger={false}>
                        <SelectGroup>
                          <SelectItem value='https://ark.cn-beijing.volces.com'>
                            {t('https://ark.cn-beijing.volces.com')}
                          </SelectItem>
                          <SelectItem value='https://ark.ap-southeast.bytepluses.com'>
                            {t('https://ark.ap-southeast.bytepluses.com')}
                          </SelectItem>
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                    <FormDescription>
                      {t('Select the API endpoint region')}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* VolcEngine (type 45) - Custom API URL (unlocked) */}
            {currentType === 45 && doubaoApiEditUnlocked && (
              <FormField
                control={form.control}
                name='base_url'
                render={({ field }) => (
                  <FormItem required>
                    <FormLabel>{t('API Base URL')}</FormLabel>
                    <FormControl>
                      <Input placeholder={baseUrlPlaceholder} {...field} />
                    </FormControl>
                    <FormDescription>
                      {t('Enter custom API endpoint URL')}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* Coze (type 49) */}
            {currentType === 49 && (
              <FormField
                control={form.control}
                name='other'
                render={({ field }) => (
                  <FormItem required>
                    <FormLabel>{t('Agent ID')}</FormLabel>
                    <FormControl>
                      <Input
                        mono
                        placeholder={t('e.g., 7342866812345')}
                        {...field}
                      />
                    </FormControl>
                    <FormDescription>
                      {t('Enter the Coze agent ID')}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* General base_url for other types */}
            {![3, 8, 22, 36, 45].includes(currentType) &&
              !((isUterApiTarget || isUterRouteTarget) && !isEditing) && (
                <FormField
                  control={form.control}
                  name='base_url'
                  render={({ field }) => (
                    <FormItem
                      required={
                        currentType === CHANNEL_TYPE_TASK_PLUGIN ||
                        currentType === CHANNEL_TYPE_VLLM ||
                        currentType === CHANNEL_TYPE_SGLANG
                      }
                    >
                      <FormLabel>{t('Base URL')}</FormLabel>
                      <FormControl>
                        <Input placeholder={baseUrlPlaceholder} {...field} />
                      </FormControl>
                      {currentType !== CHANNEL_TYPE_TASK_PLUGIN && (
                        <FormDescription>
                          {t(
                            'Custom API base URL. For official channels, Uter has built-in addresses. Only fill this for third-party proxy sites or special endpoints. Do not add /v1 or trailing slash.'
                          )}
                        </FormDescription>
                      )}
                      {currentType === CHANNEL_TYPE_TASK_PLUGIN &&
                        !boundTaskPlugin?.baseUrl && (
                          <FormDescription>
                            {t(
                              'The upstream address this plugin sends requests to. The plugin declares no default, so it must be filled in.'
                            )}
                          </FormDescription>
                        )}
                      {currentType === CHANNEL_TYPE_TASK_PLUGIN &&
                        boundTaskPlugin?.baseUrl && (
                          <FormDescription className='flex flex-wrap items-center gap-x-1'>
                            <span>{t('Plugin default')}:</span>
                            <span className='text-mono font-mono break-all'>
                              {boundTaskPlugin.baseUrl}
                            </span>
                            {(field.value ?? '').trim().replace(/\/+$/, '') !==
                              boundTaskPlugin.baseUrl && (
                              <Button
                                type='button'
                                variant='link'
                                size='inline'
                                onClick={() =>
                                  form.setValue(
                                    'base_url',
                                    boundTaskPlugin.baseUrl ?? '',
                                    {
                                      shouldDirty: true,
                                      shouldValidate: true,
                                    }
                                  )
                                }
                              >
                                {t('Use default')}
                              </Button>
                            )}
                          </FormDescription>
                        )}
                      <FormMessage />
                      {(taskPluginBaseUrlTrust?.plainHttp ||
                        taskPluginBaseUrlTrust?.privateHost) && (
                        <Alert>
                          <AlertCircle />
                          <AlertDescription>
                            {taskPluginBaseUrlTrust?.plainHttp &&
                              t(
                                'This base URL uses plain HTTP, so the channel key is sent unencrypted.'
                              )}
                            {taskPluginBaseUrlTrust?.plainHttp &&
                              taskPluginBaseUrlTrust?.privateHost &&
                              ' '}
                            {taskPluginBaseUrlTrust?.privateHost &&
                              t(
                                'This base URL points at a private or local network host. Make sure it is an upstream you control.'
                              )}
                          </AlertDescription>
                        </Alert>
                      )}
                    </FormItem>
                  )}
                />
              )}

            {isAdvancedCustomLikeChannelType(currentType) && (
              <FormField
                control={form.control}
                name='advanced_custom'
                render={({ field }) => (
                  <FormItem className='gap-2 border-y py-4'>
                    <div className='flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between'>
                      <div className='space-y-2'>
                        <FormLabel>{t('Advanced Custom Routes')}</FormLabel>
                        <div className='flex flex-wrap gap-2'>
                          <Badge variant='secondary'>
                            {t('Routes')}: {advancedCustomStats.routeCount}
                          </Badge>
                          {advancedCustomRouteTypeLabels.map((label) => (
                            <Badge
                              key={label}
                              variant='outline'
                              className='max-w-[12rem]'
                              title={label}
                            >
                              <span className='truncate'>{label}</span>
                            </Badge>
                          ))}
                          {hiddenAdvancedCustomRouteTypeCount > 0 && (
                            <Badge
                              variant='outline'
                              title={advancedCustomRouteTypeTitle}
                            >
                              +{hiddenAdvancedCustomRouteTypeCount}
                            </Badge>
                          )}
                          {!advancedCustomStats.valid && (
                            <Badge variant='destructive'>
                              {t('Incomplete')}
                            </Badge>
                          )}
                        </div>
                      </div>
                      <Button
                        type='button'
                        variant='outline'
                        size='sm'
                        onClick={() => setAdvancedCustomEditorOpen(true)}
                      >
                        <Route className='h-4.5 w-4.5' />
                        {t('Configure routes')}
                      </Button>
                    </div>
                    <FormControl>
                      <input type='hidden' {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            <ChannelAuthSection>
              {providerGroup && (
                // 说明置于按钮下方；按 UDS 4px 网格取 8px 上下间距。
                <div className='flex flex-col items-start gap-2'>
                  <Button
                    type='button'
                    variant='outline'
                    size='sm'
                    disabled={
                      sensitiveLocked || autoFillingCredentials === true
                    }
                    data-testid='credentials-autofill-button'
                    onClick={() => void handleAutoFillCredentials()}
                  >
                    <Sparkles className='h-4 w-4' aria-hidden='true' />
                    {autoFillingCredentials === true
                      ? t('Fetching...')
                      : t('Auto fill information')}
                  </Button>
                  <p className='text-muted-foreground text-sm'>
                    {t('Auto fill API credentials from settings')}
                  </p>
                </div>
              )}
              {!isEditing && providerTarget?.kind !== 'uterapi' && (
                <FormField
                  control={form.control}
                  name='multi_key_mode'
                  render={({ field }) => (
                    <FormItem className='flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between'>
                      <FormLabel className='text-muted-foreground text-sm font-medium'>
                        {t('Add Mode')}
                      </FormLabel>
                      <Select
                        disabled={sensitiveLocked}
                        items={addModeOptions.map((option) => ({
                          value: option.value,
                          label: t(option.label),
                        }))}
                        onValueChange={field.onChange}
                        value={field.value}
                      >
                        <FormControl>
                          <SelectTrigger
                            size='sm'
                            className='w-full sm:w-fit sm:min-w-56'
                          >
                            <SelectValue />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent alignItemWithTrigger={false}>
                          <SelectGroup>
                            {addModeOptions.map((option) => (
                              <SelectItem
                                key={option.value}
                                value={option.value}
                              >
                                {t(option.label)}
                              </SelectItem>
                            ))}
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}

              {!isEditing &&
                providerTarget?.kind === 'uterapi' &&
                uterapiGroupsQuery.isError && (
                  <ErrorState
                    className='min-h-0 p-4'
                    title={t('Unable to load Uter-API billing groups')}
                    description={t(
                      'Check that the Uter-API upstream URL is configured and reachable, then retry. An administrator may need to set it in system settings.'
                    )}
                    onRetry={() => {
                      void uterapiGroupsQuery.refetch()
                    }}
                  />
                )}
              {!isEditing &&
                providerTarget?.kind === 'uterapi' &&
                !uterapiGroupsQuery.isError && (
                  <div className='space-y-4'>
                    <p className='text-muted-foreground text-sm'>
                      {t(
                        'Add one row per group. Each group can use a different key mode; every key is entered on its own line below.'
                      )}
                    </p>
                    <FormField
                      control={form.control}
                      name='base_url'
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>{t('API address')}</FormLabel>
                          <FormControl>
                            <Input
                              mono
                              placeholder={t('Enter API address')}
                              {...field}
                            />
                          </FormControl>
                          <FormDescription>
                            {t(
                              'Save the address in System Settings and use Auto fill from settings above, or enter it manually.'
                            )}
                          </FormDescription>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    {credentialSlots.map((slot, index) => {
                      const groupSlot = uterapiGroupSlots.find(
                        (candidate) => candidate.name === slot.groupName
                      )
                      const groupLabel = groupSlot?.label ?? t('Choose a group')
                      // 该分组在系统设置里保存的密钥掩码。逐行掩码直接作为输入框
                      // placeholder 回显，不再在框下另起带序号的列表。
                      const savedKeyMaskLines =
                        findSavedKeySourceForGroupWithFallback(
                          providerKeySources,
                          groupSlot?.group ?? '',
                          groupSlot?.label ?? ''
                        )?.maskLines ?? []
                      return (
                        <section
                          key={slot.id}
                          className='space-y-3 rounded-lg border p-4'
                          aria-label={t('Group {{index}}', {
                            index: index + 1,
                          })}
                        >
                          <div className='space-y-2'>
                            <Label>{t('Group')}</Label>
                            <Select
                              value={slot.groupName}
                              onValueChange={(value) =>
                                handleCredentialGroupChange(
                                  slot.id,
                                  value ?? '',
                                  index
                                )
                              }
                              items={uterapiGroupSlots.map((candidate) => ({
                                value: candidate.name,
                                label: candidate.label,
                              }))}
                            >
                              <SelectTrigger aria-label={t('Group')}>
                                <SelectValue
                                  placeholder={t('Choose a group')}
                                />
                              </SelectTrigger>
                              <SelectContent alignItemWithTrigger={false}>
                                <SelectGroup>
                                  {uterapiGroupSlots.map((candidate) => (
                                    <SelectItem
                                      key={candidate.name}
                                      value={candidate.name}
                                    >
                                      {candidate.label}
                                    </SelectItem>
                                  ))}
                                </SelectGroup>
                              </SelectContent>
                            </Select>
                          </div>
                          <div className='space-y-2'>
                            <Label>{t('Add Mode')}</Label>
                            <Select
                              value={slot.mode}
                              onValueChange={(value) =>
                                setCredentialSlots((current) =>
                                  current.map((row) =>
                                    row.id === slot.id
                                      ? {
                                          ...row,
                                          mode: value as CredentialKeyMode,
                                        }
                                      : row
                                  )
                                )
                              }
                              items={ADD_MODE_OPTIONS.map((option) => ({
                                value: option.value,
                                label: t(option.label),
                              }))}
                            >
                              <SelectTrigger
                                aria-label={
                                  index === 0
                                    ? t('Add Mode')
                                    : t('Add Mode {{index}}', {
                                        index: index + 1,
                                      })
                                }
                              >
                                <SelectValue />
                              </SelectTrigger>
                              <SelectContent alignItemWithTrigger={false}>
                                <SelectGroup>
                                  {ADD_MODE_OPTIONS.map((option) => (
                                    <SelectItem
                                      key={option.value}
                                      value={option.value}
                                    >
                                      {t(option.label)}
                                    </SelectItem>
                                  ))}
                                </SelectGroup>
                              </SelectContent>
                            </Select>
                          </div>
                          <div className='space-y-2'>
                            <Label>{t('API keys')}</Label>
                            <p className='text-muted-foreground text-sm'>
                              {t(credentialModeDescriptionKey(slot.mode))}
                            </p>
                            <Textarea
                              aria-label={
                                index === 0
                                  ? t('API keys')
                                  : t('API keys {{index}}', {
                                      index: index + 1,
                                    })
                              }
                              rows={3}
                              value={slot.keysText}
                              onChange={(event) => {
                                const value = event.target.value
                                setCredentialSlots((current) =>
                                  current.map((row) =>
                                    row.id === slot.id
                                      ? { ...row, keysText: value }
                                      : row
                                  )
                                )
                                // 用户手工改过密钥后，切换分组不再覆盖它。
                                if (index === 0) {
                                  // Model fetch / connection validation read
                                  // form.key, so mirror the first key of row 1.
                                  form.setValue(
                                    'key',
                                    splitKeyLines(value)[0] ?? '',
                                    {
                                      shouldValidate: true,
                                      shouldDirty: true,
                                    }
                                  )
                                }
                              }}
                              placeholder={
                                savedKeyMaskLines.length
                                  ? savedKeyMaskLines.join('\n')
                                  : t('One key per line')
                              }
                            />
                            {index === 0 && savedKeyMaskLines.length > 0 && (
                              <span
                                className='text-muted-foreground block text-sm'
                                data-testid='uterapi-subscription-key-hint'
                              >
                                {t(
                                  'Selected group: {{group}}. Leave empty to use the saved Uter-API subscription keys.',
                                  { group: groupLabel }
                                )}
                              </span>
                            )}
                          </div>
                        </section>
                      )
                    })}
                  </div>
                )}
              {/* 编辑 Uter-API 渠道时也要能看到/修改上游分组。后端把分组存在
                  GenericUpstreamBillingGroups（非渠道行字段），通过专用端点
                  读写；这里用同一份分组列表下拉，改动在提交时单独 PUT 保存。 */}
              {isEditing && isUterApiTarget && (
                <div className='space-y-2'>
                  <Label>{t('Group')}</Label>
                  {/* 等分组列表就绪再挂载受控 Select：Base UI 在 items 为空时
                      挂载、随后异步补 items 的外部 value 不会回显 label。
                      key 必须同时包含「列表数量」与「当前选中的分组」：保存后
                      重新打开时列表数量不变但选中值变了，Base UI 不会重新派生
                      SelectValue 的 label，会停留在旧分组名。 */}
                  <Select
                    key={`edit-group-${editGroupSlots.length}-${editingBillingGroup}`}
                    value={
                      editingBillingGroup
                        ? `Uter-API-${editingBillingGroup}`
                        : undefined
                    }
                    onValueChange={(value) => {
                      const name = String(value ?? '')
                      const slot = editGroupSlots.find(
                        (candidate) => candidate.name === name
                      )
                      // 未知分组绝不能静默清空 state：保存逻辑只看 touched，
                      // 置空会把已绑定的上游分组覆盖成空串。
                      if (!slot) return
                      setEditingBillingGroupTouched(true)
                      setEditingBillingGroup(slot.group)
                      // 编辑态改分组同样按家族同步内置 logo，与创建态一致。
                      // 手填的自定义 logo 由 applyUterapiGroupBranding 自动保护。
                      applyUterapiGroupBranding(slot.group)
                    }}
                    items={editGroupSlots.map((candidate) => ({
                      value: candidate.name,
                      label: candidate.label,
                    }))}
                    disabled={editGroupSlots.length === 0}
                  >
                    <SelectTrigger aria-label={t('Group')}>
                      <SelectValue placeholder={t('Choose a group')} />
                    </SelectTrigger>
                    <SelectContent alignItemWithTrigger={false}>
                      <SelectGroup>
                        {editGroupSlots.map((candidate) => (
                          <SelectItem
                            key={candidate.name}
                            value={candidate.name}
                          >
                            {candidate.label}
                          </SelectItem>
                        ))}
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <p className='text-muted-foreground text-sm'>
                    {t(
                      'Changing the group rebinds this channel to that upstream billing group on save.'
                    )}
                  </p>
                </div>
              )}
              {/* 编辑态走 PUT 更新，凭据按普通渠道字段保存；只有新建托管渠道
                  才用分组 + 密钥槽输入，所以这里必须用 !isEditing 保护。 */}
              {(isEditing || providerTarget?.kind !== 'uterapi') && (
                <FormField
                  control={form.control}
                  name='key'
                  render={({ field }) => {
                    // 编辑态且后端已下发掩码：默认用只读区块展示已存密钥，
                    // 视觉上与截图一致；掩码不进入 field.value，保存时留空
                    // 即保留原密钥。只有点击 Edit 才切换到可编辑文本框。
                    if (
                      isEditing &&
                      maskedKeyLines.length > 0 &&
                      !keyEditorOpen
                    ) {
                      return (
                        <FormItem>
                          <FormLabel>{t('API Key')}</FormLabel>
                          <div
                            aria-label={t('Current key')}
                            className='border-border/60 bg-muted/10 rounded-lg border p-3 font-mono text-sm whitespace-pre-line'
                          >
                            {maskedKeyLines.join('\n')}
                          </div>
                          <div className='flex flex-wrap items-center gap-2'>
                            <Button
                              type='button'
                              variant='outline'
                              size='sm'
                              onClick={() => setKeyEditorOpen(true)}
                            >
                              {t('Edit')}
                            </Button>
                            {canRevealChannelKey && (
                              <Button
                                type='button'
                                variant='outline'
                                size='sm'
                                disabled={
                                  isChannelKeyLoading || verification.isActive
                                }
                                onClick={handleRevealKey}
                              >
                                {isChannelKeyLoading ||
                                verification.isActive ? (
                                  <LoaderCircle className='h-4.5 w-4.5 animate-spin' />
                                ) : (
                                  <Eye className='h-4.5 w-4.5' />
                                )}
                                {t('Reveal key')}
                              </Button>
                            )}
                          </div>
                          {channelKey && (
                            <Input
                              readOnly
                              mono
                              aria-label={t('Full API Key')}
                              value={channelKey}
                              onFocus={(event) => event.target.select()}
                            />
                          )}
                          <FormDescription>
                            {t(
                              'Enter new key to update, or leave empty to keep current key'
                            )}
                          </FormDescription>
                          <FormMessage />
                        </FormItem>
                      )
                    }
                    // 已存密钥的逐行掩码直接作为输入框自身的 placeholder 回显：
                    // 回显属于输入框内容，不再在输入框下方另起一段带序号的列表。
                    let managedKeyMaskLines: string[] = []
                    if (isUterRouteCredentialTarget) {
                      managedKeyMaskLines = featuredKeyMask
                    } else if (isBailianTarget) {
                      managedKeyMaskLines = bailianKeyMask
                    }
                    let keyPlaceholder = t(getKeyPromptForType(currentType))
                    if (
                      !isEditing &&
                      (isUterRouteCredentialTarget || isBailianTarget)
                    ) {
                      keyPlaceholder = managedKeyMaskLines.length
                        ? managedKeyMaskLines.join('\n')
                        : t(
                            'Enter API key, one per line, or leave empty to use the saved key'
                          )
                    }
                    if (isEditing) {
                      // 输入框只承载密钥本身：有已存密钥时显示逐行掩码，
                      // 没有时显示正常的密钥格式提示。「留空以保留现有密钥」
                      // 属于说明文案，统一只在输入框下方展示，避免与字段
                      // 说明重复，也避免看起来像可填写内容。
                      keyPlaceholder = maskedKeyLines.length
                        ? maskedKeyLines.join('\n')
                        : t(getKeyPromptForType(currentType))
                    } else if (
                      currentType === 33 &&
                      awsKeyType === 'api_key' &&
                      isBatchMode
                    ) {
                      keyPlaceholder = t(
                        'Enter API Key, one per line, format: APIKey|Region'
                      )
                    } else if (currentType === 33 && awsKeyType === 'api_key') {
                      keyPlaceholder = t('Enter API Key, format: APIKey|Region')
                    } else if (currentType === 33 && isBatchMode) {
                      keyPlaceholder = t(
                        'Enter key, one per line, format: AccessKey|SecretAccessKey|Region'
                      )
                    } else if (currentType === 33) {
                      keyPlaceholder = t(
                        'Enter key, format: AccessKey|SecretAccessKey|Region'
                      )
                    } else if (isBatchMode) {
                      keyPlaceholder = t(
                        'Enter one key per line for batch creation'
                      )
                    }
                    // 已存密钥的逐行掩码优先级最高：它必须留在输入框里回显，
                    // 不能被批量模式或类型提示覆盖掉。
                    if (!isEditing && managedKeyMaskLines.length > 0) {
                      keyPlaceholder = managedKeyMaskLines.join('\n')
                    }

                    let keyDescription: ReactNode = t(FIELD_DESCRIPTIONS.KEY)
                    if (isEditing) {
                      let keyModeDescription = t(
                        'Append mode: New keys will be added to the end of the existing key list'
                      )
                      if (keyMode === 'replace') {
                        keyModeDescription = t(
                          'Replace mode: Will completely replace all existing keys'
                        )
                      }
                      keyDescription = (
                        <>
                          {t(
                            'Enter new key to update, or leave empty to keep current key'
                          )}
                          {isMultiKeyChannel && (
                            <span className='text-warning mt-1 block'>
                              {keyModeDescription}
                            </span>
                          )}
                        </>
                      )
                    } else if (isBatchMode) {
                      keyDescription = t(
                        'Enter one API key per line for batch creation'
                      )
                    }
                    return (
                      <FormItem required>
                        <FormLabel>{t('API Key')}</FormLabel>
                        <FormControl>
                          <Textarea
                            placeholder={keyPlaceholder}
                            rows={isBatchMode ? 8 : 4}
                            {...field}
                          />
                        </FormControl>
                        <FormDescription>
                          <span className='flex flex-col gap-2'>
                            <span>{keyDescription}</span>
                            {!isEditing && isUterRouteCredentialTarget && (
                              <span className='text-muted-foreground block text-sm'>
                                {t(
                                  'Credential group: {{group}}. Key format: multi-line, one key per line; a single key occupies one line.',
                                  { group: t('Uter Select') }
                                )}
                              </span>
                            )}
                            {!isEditing && isBailianTarget && (
                              <span className='text-muted-foreground block text-sm'>
                                {t(
                                  'Credential group: {{group}}. Key format: multi-line, one key per line; a single key occupies one line.',
                                  { group: t('Uter-Bailian') }
                                )}
                              </span>
                            )}
                            {!isEditing &&
                              isUterRouteCredentialTarget &&
                              managedKeyMaskLines.length > 0 && (
                                <span
                                  className='text-muted-foreground block text-sm'
                                  data-testid='uterroute-saved-key-hint'
                                >
                                  {t(
                                    'Leave empty to use the Uter-Router key saved in System Settings'
                                  )}
                                </span>
                              )}
                            {!isEditing &&
                              isBailianTarget &&
                              managedKeyMaskLines.length > 0 && (
                                <span
                                  className='text-muted-foreground block text-sm'
                                  data-testid='bailian-saved-key-hint'
                                >
                                  {t(
                                    'Leave empty to use the Alibaba Bailian key saved in System Settings'
                                  )}
                                </span>
                              )}
                            {!isEditing && isBatchMode && (
                              <Button
                                type='button'
                                variant='outline'
                                size='sm'
                                onClick={handleDeduplicateKeys}
                                className='w-fit'
                              >
                                <Trash2 className='h-4.5 w-4.5' />
                                {t('Remove Duplicates')}
                              </Button>
                            )}
                          </span>
                        </FormDescription>
                        {isEditing && maskedKeyLines.length > 0 && (
                          <div className='border-border/60 mt-4 flex flex-col gap-3 border-y border-dashed py-4'>
                            <div className='flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between'>
                              <div>
                                <p className='text-sm font-medium'>
                                  {t('Current key')}
                                </p>
                                <p className='text-muted-foreground text-sm'>
                                  {canRevealChannelKey
                                    ? t(
                                        'Click a key to verify and reveal its full value.'
                                      )
                                    : t(
                                        'Verification required to reveal the saved key.'
                                      )}
                                </p>
                              </div>
                              {canRevealChannelKey && (
                                <Button
                                  type='button'
                                  variant='outline'
                                  size='sm'
                                  onClick={handleRevealKey}
                                  disabled={
                                    isChannelKeyLoading || verification.isActive
                                  }
                                >
                                  {isChannelKeyLoading ||
                                  verification.isActive ? (
                                    <LoaderCircle className='h-4.5 w-4.5 animate-spin' />
                                  ) : (
                                    <Eye className='h-4.5 w-4.5' />
                                  )}
                                  {t('Reveal key')}
                                </Button>
                              )}
                            </div>
                            <ChannelKeyDisplay
                              maskedValue={maskedKey}
                              fullValue={channelKey}
                              onReveal={handleRevealKey}
                              isLoading={
                                isChannelKeyLoading || verification.isActive
                              }
                            />
                          </div>
                        )}
                        <FormMessage />
                      </FormItem>
                    )
                  }}
                />
              )}

              {currentType === 57 && (
                <div className='border-border/60 flex flex-col gap-3 border-y py-4'>
                  <div className='flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between'>
                    <div className='text-muted-foreground text-xs'>
                      {t(
                        'Codex channels use an OAuth JSON credential as the key.'
                      )}
                    </div>
                    <div className='flex flex-wrap items-center gap-2'>
                      {isEditing && channelId && (
                        <Button
                          type='button'
                          variant='outline'
                          size='sm'
                          onClick={handleRefreshCodexCredential}
                          disabled={
                            sensitiveLocked || isCodexCredentialRefreshing
                          }
                        >
                          {isCodexCredentialRefreshing ? (
                            <LoaderCircle className='h-4.5 w-4.5 animate-spin' />
                          ) : (
                            <RefreshCw className='h-4.5 w-4.5' />
                          )}
                          {isCodexCredentialRefreshing
                            ? t('Refreshing...')
                            : t('Refresh credential')}
                        </Button>
                      )}
                    </div>
                  </div>
                  <Alert className='border-warning-soft bg-warning-soft text-warning-soft-foreground dark:border-warning/40 dark:text-warning-soft-foreground'>
                    <AlertDescription>
                      {t(
                        "Disclaimer: Personal use only. Do not distribute or share any credentials. This channel has prerequisites and requires prior setup; use it only if you understand the flow and risks, and comply with OpenAI's terms and policies. Credentials and configuration are for Codex CLI integration only, and are not intended for any other client, platform, or channel."
                      )}
                    </AlertDescription>
                  </Alert>
                </div>
              )}

              {isEditing && isMultiKeyChannel && (
                <FormField
                  control={form.control}
                  name='key_mode'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Key Update Mode')}</FormLabel>
                      <Select
                        disabled={sensitiveLocked}
                        items={[
                          {
                            value: 'append',
                            label: t('Append to existing keys'),
                          },
                          {
                            value: 'replace',
                            label: t('Replace all existing keys'),
                          },
                        ]}
                        onValueChange={field.onChange}
                        value={field.value}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent alignItemWithTrigger={false}>
                          <SelectGroup>
                            <SelectItem value='append'>
                              {t('Append to existing keys')}
                            </SelectItem>
                            <SelectItem value='replace'>
                              {t('Replace all existing keys')}
                            </SelectItem>
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                      <FormDescription>
                        {field.value === 'replace'
                          ? t(
                              'Replace mode: Will completely replace all existing keys'
                            )
                          : t(
                              'Append mode: New keys will be added to the end of the existing key list'
                            )}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}

              {(isMultiKeyChannel ||
                (!isEditing && multiKeyMode === 'multi_to_single')) && (
                <FormField
                  control={form.control}
                  name='multi_key_type'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Multi-Key Strategy')}</FormLabel>
                      <Select
                        disabled={sensitiveLocked}
                        items={[
                          {
                            value: 'random',
                            label: t('Random'),
                          },
                          {
                            value: 'polling',
                            label: t('Polling'),
                          },
                        ]}
                        onValueChange={field.onChange}
                        value={field.value}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent alignItemWithTrigger={false}>
                          <SelectGroup>
                            <SelectItem value='random'>
                              {t('Random')}
                            </SelectItem>
                            <SelectItem value='polling'>
                              {t('Polling')}
                            </SelectItem>
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                      <FormDescription>
                        {multiKeyType === 'polling' ? (
                          <span className='text-warning'>
                            {t(
                              'Polling mode requires Redis and memory cache, otherwise performance will be significantly degraded'
                            )}
                          </span>
                        ) : (
                          t(
                            'Randomly select a key from the pool for each request'
                          )
                        )}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}
            </ChannelAuthSection>
          </fieldset>
        </div>
      </ChannelApiAccessSection>
    </div>
  )

  let pricingFetchBase: ReactNode
  if (isUterApiTarget) {
    pricingFetchBase = (
      <div className='space-y-2 rounded-lg border p-4'>
        <p className='font-medium'>
          {isEditing
            ? t('Prices are fetched from the Uter API catalog')
            : t('Models and prices are fetched on create')}
        </p>
        <p className='text-muted-foreground text-sm'>
          {isEditing
            ? t(
                'This channel exposes machine-readable upstream prices. Fetch the catalog and compare official and channel prices here.'
              )
            : t(
                'Each filled key group fetches its own models and upstream prices when the channel is created; price checks and billing rules are verified in the same step.'
              )}
        </p>
      </div>
    )
  } else if (isUterRouteProvider) {
    pricingFetchBase = (
      <div className='space-y-2 rounded-lg border p-4'>
        <p className='font-medium'>
          {t('Prices are fetched from the Uter-Router catalog')}
        </p>
        <p className='text-muted-foreground text-sm'>
          {isEditing
            ? t(
                'Sync the upstream catalog here; official ratios, channel discounts and derived sale prices appear below.'
              )
            : t(
                'Official ratios, channel discounts and derived sale prices are read from the Uter-Router catalog before the real channel is created.'
              )}
        </p>
      </div>
    )
  } else if (isBailianProvider) {
    pricingFetchBase = (
      <div className='space-y-2 rounded-lg border p-4'>
        <p className='font-medium'>
          {t('Prices are fetched from the official catalog')}
        </p>
        <p className='text-muted-foreground text-sm'>
          {t(
            'Prices are read from the official catalog before the real channel is created.'
          )}
        </p>
      </div>
    )
  } else if (canAutoProvision) {
    pricingFetchBase = autoProvisionPanel
  } else {
    pricingFetchBase = (
      <div className='space-y-2 rounded-lg border p-4'>
        <p className='font-medium'>
          {t('Automatic price fetch is unavailable')}
        </p>
        <p className='text-muted-foreground text-sm'>
          {t(
            'This channel type does not publish machine-readable prices. Configure official and sale prices manually after creation.'
          )}
        </p>
      </div>
    )
  }
  // Editing must never sync prices before the operator presses Update: the
  // form selection and billing group are not committed yet, so an immediate
  // sync would rewrite the live channel behind an unsaved draft. The create
  // wizard has no channel row at all; its prices come from the read-only
  // preview endpoint above and are written by the submit pipeline.
  const retryPriceFetch = () => undefined

  // 编辑态：模型选择只存在于表单、尚未落库，所以已落库价格表看不到新勾选
  // 的模型。目录预览按当前选中的模型集合裁剪，让新模型的官方价/渠道价立即
  // 可见；不写任何价格行，模型范围仍由用户手动选择。创建态保持整目录预览。
  let uterApiPreview: ReactNode = null
  if (isUterApiTarget) {
    uterApiPreview = isEditing ? (
      <UterApiPricePreview
        group={editingBillingGroup}
        channelType={activeUterAPIType ?? undefined}
        models={currentModelsArray}
        enabled={open}
      />
    ) : (
      <UterApiPricePreview
        group={selectedUterapiGroupKey}
        channelType={activeUterAPIType ?? undefined}
        enabled={open}
      />
    )
  }

  const renderPricePreviewBody = (
    state: {
      status: 'idle' | 'loading' | 'done' | 'error'
      items: ChannelModelPricingRecord[]
      error?: string
    },
    emptyMessage: string,
    previewChannelType?: number
  ) => {
    // 表头不随数据状态消失：五个优特渠道在「价格与定价」里默认就要看到
    // 包含官网原价的完整列口径，加载 / 失败 / 空数据只作为表格上方提示。
    let notice: ReactNode
    if (state.status === 'loading') {
      notice = (
        <p className='text-muted-foreground text-sm'>{t('Fetching...')}</p>
      )
    } else if (state.status === 'error') {
      notice = (
        <p className='text-destructive text-sm'>
          {state.error || t('Failed to fetch prices')}
        </p>
      )
    } else if (state.items.length === 0) {
      notice = (
        <p className='text-muted-foreground rounded-lg border border-dashed p-4 text-sm'>
          {emptyMessage}
        </p>
      )
    } else {
      notice = null
    }
    // 品牌渠道（1002/1003/1004/1005）用六价表，与优特-Claude 的获取价格页一致；
    // 其余渠道保持原四列表契约。判定走共享函数，避免多处硬编码漂移。
    const table = usesSixPricePreview(previewChannelType) ? (
      <SixPricePreviewTable
        items={state.items}
        channelType={previewChannelType}
      />
    ) : (
      <PricePreviewTable items={state.items} />
    )
    return (
      <>
        {notice}
        {table}
      </>
    )
  }
  const effectivePreviewChannelType = activeUterAPIType ?? currentType
  const createPricePreviewBody = renderPricePreviewBody(
    pricePreview,
    t(
      'Fill the connection step and select models to preview official and channel prices. Nothing is saved until you create the channel.'
    ),
    effectivePreviewChannelType
  )

  const pricingFetchSection = (
    <div className='space-y-6' data-channel-form-stack='pricing-fetch'>
      {pricingFetchBase}
      {uterApiPreview}
      {isEditing &&
        effectiveChannelId != null &&
        !isUterApiTarget &&
        (() => {
          const body = renderPricePreviewBody(
            savedPricePreview,
            t('No prices fetched yet. Sync the channel catalog first.'),
            effectivePreviewChannelType
          )
          return (
            <section className='space-y-2' aria-live='polite'>
              <div>
                <Label>{t('Fetched prices')}</Label>
                <p className='text-muted-foreground text-sm'>
                  {t(
                    'Official and channel prices fetched live from the upstream catalogue. Nothing is saved until you update the channel.'
                  )}
                </p>
              </div>
              {body}
            </section>
          )
        })()}
      {isEditing && effectiveChannelId != null && (
        <FetchedPricePreview
          channelId={effectiveChannelId}
          channelType={activeUterAPIType ?? currentType}
          modelMapping={formValues.model_mapping || ''}
          models={currentModelsArray}
          fetchState='idle'
          onRetryFetch={retryPriceFetch()}
        />
      )}
      {!isEditing && requiresDraftForPricing && (
        <section className='space-y-2' aria-live='polite'>
          <div>
            <Label>{t('Fetched prices')}</Label>
            <p className='text-muted-foreground text-sm'>
              {t(
                'Official and channel prices fetched live from the upstream catalogue. Nothing is written until you create the channel.'
              )}
            </p>
          </div>
          {createPricePreviewBody}
        </section>
      )}
    </div>
  )

  const autoUpdateSection = (
    <div className='space-y-4' data-channel-form-stack='auto-update'>
      <ChannelPricingScheduleSection
        channelId={effectiveChannelId}
        baseUrl={formValues.base_url ?? ''}
        channelType={currentType}
        deferSave
        onScheduleSnapshot={handleScheduleSnapshot}
        control={form.control}
        sensitiveLocked={sensitiveLocked}
        lastCheckTime={upstreamUpdateMeta.lastCheckTime}
        detectedModels={upstreamUpdateMeta.detectedModels}
      />
      {!effectiveChannelId ? (
        <p className='text-muted-foreground text-sm'>
          {t(
            'Create the channel (or configure pricing) first; the pricing schedule is saved per channel.'
          )}
        </p>
      ) : null}
    </div>
  )

  const reviewModels = formValues.models
  const reviewModelCount = Array.isArray(reviewModels)
    ? reviewModels.length
    : parseModelsString(reviewModels || '').length
  let reviewMappingCount = 0
  const reviewMapping = formValues.model_mapping
  if (reviewMapping?.trim()) {
    try {
      const parsed = JSON.parse(reviewMapping) as Record<string, unknown>
      reviewMappingCount = Object.keys(parsed).length
    } catch {
      reviewMappingCount = 0
    }
  }
  const reviewGroups = formValues.group
  const reviewGroupCount = Array.isArray(reviewGroups)
    ? reviewGroups.length
    : String(reviewGroups || '')
        .split(',')
        .filter((group) => group.trim()).length
  const reviewTypeLabel =
    CHANNEL_TYPES[currentType as keyof typeof CHANNEL_TYPES] ??
    String(currentType)
  const reviewStatus = formValues.status
  const reviewRows = [
    {
      label: t('Channel name'),
      value: formValues.name || '—',
    },
    {
      label: t('Channel type'),
      value: t(reviewTypeLabel),
    },
    {
      label: t('Status'),
      value: t(
        CHANNEL_STATUS_LABELS[
          reviewStatus as keyof typeof CHANNEL_STATUS_LABELS
        ] ?? 'Unknown'
      ),
    },
    {
      label: t('Base URL'),
      value: formValues.base_url || '—',
    },
    { label: t('Models'), value: String(reviewModelCount) },
    { label: t('Groups'), value: String(reviewGroupCount) },
    { label: t('Model mappings'), value: String(reviewMappingCount) },
  ]

  // Uter-Router still asks for a Base URL in the form, so the review step must
  // not hide the very value the operator was asked to enter.
  const visibleReviewRows =
    !isEditing && isUterApiTarget
      ? reviewRows.filter((row) => row.label !== t('Base URL'))
      : reviewRows

  const reviewSection = (
    <div className='space-y-6' data-channel-form-stack='review'>
      <ChannelEditChangeSummary
        dirtyFields={form.formState.dirtyFields}
        isEditing={isEditing}
      />
      <div>
        <p className='font-medium'>{t('Review')}</p>
        <p className='text-muted-foreground text-sm'>
          {isEditing
            ? t('Review the configuration before saving the channel.')
            : t('Review the configuration before creating the channel.')}
        </p>
      </div>
      {!isEditing && isUterApiTarget ? (
        <section className='space-y-3 rounded-lg border p-4'>
          <div className='space-y-1'>
            <p className='font-medium'>{t('Channels to create')}</p>
            <p className='text-muted-foreground text-sm'>
              {t('Every group below becomes a channel using its own key mode.')}
            </p>
          </div>
          {credentialSlots.map((slot, index) => {
            const label =
              uterapiGroupSlots.find(
                (candidate) => candidate.name === slot.groupName
              )?.label ?? t('No group chosen')
            const count = splitKeyLines(slot.keysText).length
            return (
              <div
                key={slot.id}
                className='flex items-center justify-between gap-2 text-sm'
              >
                <span className='font-medium'>
                  {t('Group {{index}}', { index: index + 1 })}: {label}
                </span>
                <span className='flex items-center gap-2'>
                  <span className='text-muted-foreground text-xs'>
                    {t(credentialModeDescriptionKey(slot.mode))}
                  </span>
                  {count > 0 ? (
                    <Badge variant='secondary'>
                      {t('{{count}} keys', { count })}
                    </Badge>
                  ) : (
                    <span className='text-muted-foreground text-xs'>
                      {t('No key yet')}
                    </span>
                  )}
                </span>
              </div>
            )
          })}
          <p className='text-muted-foreground text-sm'>
            {t(
              'Models, prices and billing rules are fetched automatically when you create.'
            )}
          </p>
        </section>
      ) : null}
      {/* 摘要改成两列紧凑网格：8 条单列 key-value 会占掉整屏高度，
          而这里只需要「一眼核对」。 */}
      <dl className='grid gap-x-6 gap-y-2 rounded-lg border p-4 sm:grid-cols-2'>
        {visibleReviewRows.map((row) => (
          <div
            key={row.label}
            className='flex items-baseline justify-between gap-3 text-sm'
          >
            <dt className='text-muted-foreground shrink-0'>{row.label}</dt>
            <dd className='min-w-0 text-right font-medium break-words'>
              {row.value}
            </dd>
          </div>
        ))}
      </dl>
      {isUterWizardChannel ? (
        <ReviewPriceTable
          channelId={effectiveChannelId ?? 0}
          models={
            Array.isArray(reviewModels)
              ? reviewModels
              : parseModelsString(reviewModels || '')
          }
          modelMapping={reviewMapping}
          previewItems={pricePreview.items}
        />
      ) : null}
    </div>
  )

  let pricingSection: ReactNode
  if (effectiveChannelId || showDraftPricing || requiresDraftForPricing) {
    pricingSection = (
      <div className='space-y-6' data-channel-form-stack='pricing'>
        <PricingReadinessSummary
          readiness={pricingReadiness}
          blocked={pricingSubmitBlocked}
        />
        {!effectiveChannelId ? (
          <div className='space-y-2 rounded-lg border p-4'>
            <p className='font-medium'>
              {t('Pricing is saved with the channel')}
            </p>
            <p className='text-muted-foreground text-sm'>
              {t(
                'Configure the rule now. It is written together with the channel when you press Create and applied to the prices synced at creation. No channel row is created before that.'
              )}
            </p>
          </div>
        ) : null}
        <ChannelPricingPanel
          channelId={effectiveChannelId}
          baseUrl={formValues.base_url ?? ''}
          configureOnly
          deferSave
          onDeferApply={handleDeferPricingApply}
          onRuleInvalidated={handlePricingRuleInvalidated}
          channelType={currentType}
          modelMapping={reviewMapping}
          onConfigSnapshot={handlePricingConfigSnapshot}
          publishedModels={
            Array.isArray(reviewModels)
              ? reviewModels
              : parseModelsString(reviewModels || '')
          }
          selectedModels={
            Array.isArray(reviewModels)
              ? reviewModels
              : parseModelsString(reviewModels || '')
          }
        />
      </div>
    )
  } else {
    pricingSection = (
      <div className='space-y-3 rounded-lg border p-4'>
        <p className='font-medium'>{t('Pricing is optional')}</p>
        <p className='text-muted-foreground text-sm'>
          {t(
            'Create the channel first, then configure official and internal sale prices in the channel pricing tab.'
          )}
        </p>
        <Button
          type='button'
          variant='outline'
          size='sm'
          onClick={() => setShowDraftPricing(true)}
        >
          {t('Configure pricing now')}
        </Button>
      </div>
    )
  }

  let formContent: ReactNode
  if (!isEditing && !providerTarget) {
    formContent = null
  } else if (isEditing && isChannelError && !channelData?.data) {
    formContent = (
      <ErrorState
        title={t('Failed to load channel')}
        description={getServerErrorMessage(
          channelError,
          t('Failed to load channel')
        )}
        onRetry={() => {
          void refetchChannel()
        }}
      />
    )
  } else if (isChannelDetailLoading) {
    formContent = <ChannelEditorLoadingState />
  } else {
    // Every channel type now renders the same six-step wizard. The internal
    // section state machine is unchanged (discovery, validation jumps and
    // submit still speak models / pricing_* / auto_update); only the visible
    // tab is mapped onto the six steps.
    const effectiveSection = toWizardStep(configurationSection)
    formContent = (
      <ChannelConfiguration
        variant='upstream'
        section={effectiveSection}
        onSectionChange={setConfigurationSection}
        statuses={configuration.sections}
        missingFields={configuration.missing}
        expandedAdvancedSections={expandedAdvancedBlocks}
        onExpandedAdvancedSectionChange={onAdvancedBlockChange}
        mode={isEditing ? 'edit' : 'create'}
        badges={
          mappingCount > 0
            ? {
                routing: {
                  count: mappingCount,
                  label: t('{{count}} model mapping(s)', {
                    count: mappingCount,
                  }),
                },
              }
            : undefined
        }
        connection={
          <>
            {basicSection}
            {connectionSection}
          </>
        }
        models={modelsSection}
        quickOptions={
          viewportWide ? null : (
            <ChannelQuickOptions
              channelType={currentType}
              sensitiveLocked={sensitiveLocked}
              disabled={isSubmitting}
              hideModelUpdateCheck={!isEditing && isUterWizardChannel}
              confirmEnablePassthrough={confirmEnablePassthrough}
            />
          )
        }
        routing={
          <>
            {redirectPanelActive ? redirectPanelNotice : modelMappingFields}
            {routingFields}
          </>
        }
        request={
          <>
            {overrideFields}
            <div
              role='group'
              aria-label={t('Request processing')}
              className={channelConfigurationBlockClassName(
                configuration.blocks.requestProcessing,
                'space-y-4'
              )}
            >
              <CardHeading
                status={configuration.blocks.requestProcessing}
                title={t('Request processing')}
                icon={<Workflow className='size-4' />}
              />
              <fieldset
                disabled={sensitiveLocked}
                className='space-y-4 disabled:opacity-60'
              >
                <ResponsesWebSocketSetting
                  channelType={currentType}
                  disabled={sensitiveLocked || isSubmitting}
                />
                {formatFields}
                {ollamaOpenAIChatFields}
                {thinkingFields}
                {!isAdvancedCustomLikeChannelType(currentType) &&
                  passthroughFields}
                {systemPromptFields}
                {systemPromptOverrideFields}
              </fieldset>
            </div>
            {fieldPassthroughFields}
          </>
        }
        pricing={
          <>
            {/* Channel-scoped price orchestration lives with the channel:
                fetch preview and sale-price rules write
                channel_model_pricing / batch config by id. */}
            <div
              role='group'
              aria-label={t('Channel pricing')}
              className='space-y-6'
            >
              <p className='font-medium'>{t('Channel pricing')}</p>
              {pricingFetchSection}
              {pricingSection}
            </div>
          </>
        }
        autoUpdate={autoUpdateSection}
        review={reviewSection}
        other={
          <>
            {isUterWizardChannel && brandingEditor}
            <div
              role='group'
              aria-label={t('Channel Extra Settings')}
              className={channelConfigurationBlockClassName(
                configuration.blocks.extraSettings,
                'space-y-4'
              )}
            >
              <CardHeading
                status={configuration.blocks.extraSettings}
                title={t('Channel Extra Settings')}
                icon={<SlidersHorizontal className='size-4' />}
              />
              <fieldset
                disabled={sensitiveLocked}
                className='space-y-4 disabled:opacity-60'
              >
                {taskPollingFields}
                {isUterWizardChannel && (
                  <div className='flex flex-col gap-1.5'>
                    <Label>{t('Pricing stack')}</Label>
                    <Select
                      value={currentPricingEngine}
                      onValueChange={(value) =>
                        form.setValue(
                          'pricing_engine',
                          value === 'inherit'
                            ? ''
                            : (value as 'uter' | 'upstream'),
                          { shouldDirty: true }
                        )
                      }
                    >
                      <SelectTrigger aria-label={t('Pricing stack')}>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectGroup>
                          <SelectItem value='inherit'>
                            {t('Follow instance default')}
                          </SelectItem>
                          <SelectItem value='uter'>
                            {t('Uter (default)')}
                          </SelectItem>
                          <SelectItem value='upstream'>
                            {t('Upstream new-api')}
                          </SelectItem>
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                    <p className='text-muted-foreground text-sm'>
                      {t(
                        'Overrides the instance pricing stack for this channel only.'
                      )}
                    </p>
                  </div>
                )}
                {proxyFields}
                {httpProtocolFields}
                {httpShardsFields}
                {tlsInsecureSkipVerifyFields}
              </fieldset>
            </div>
            {notesFields}
          </>
        }
      />
    )
  }
  let description = t(
    'Configure the connection and models, then create the channel.'
  )
  if (showProviderPicker && providerTarget) {
    description = `${t('Current:')} ${providerLabel}`
  } else if (isEditing) {
    description = t(
      "Update channel configuration and click save when you're done."
    )
  } else if (showProviderPicker) {
    description = t('Choose a provider or plugin to configure your channel.')
  }

  return (
    <>
      <Sheet open={open} onOpenChange={handleOpenChange}>
        <SheetContent
          side={drawerSide}
          className={sideDrawerContentClassName('sm:max-w-7xl')}
        >
          <SheetHeader className={sideDrawerHeaderClassName('pr-12 sm:pr-14')}>
            <div className='flex flex-col gap-2'>
              <div className='flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between'>
                <div className='flex min-w-0 items-center gap-2 sm:gap-3'>
                  <SheetTitle className='flex shrink-0 items-center gap-2 sm:gap-3'>
                    <IconBadge tone='info' size='title'>
                      <Server className='size-4' />
                    </IconBadge>
                    <span>
                      {isEditing ? t('Edit Channel') : t('Create Channel')}
                    </span>
                  </SheetTitle>
                  {(!showProviderPicker || providerTarget) &&
                    (showProviderPicker ? (
                      <Button
                        type='button'
                        variant='outline'
                        aria-label={t('Back to configuration')}
                        aria-description={channelHeaderLabel}
                        title={channelHeaderLabel}
                        className='min-w-0 shrink gap-2 sm:max-w-md'
                        disabled={isSubmitting}
                        onClick={() => setChoosingProvider(false)}
                      >
                        <ArrowLeft className='size-4.5' aria-hidden='true' />
                        <span className='shrink-0 sm:hidden'>{t('Back')}</span>
                        <span className='hidden shrink-0 sm:inline'>
                          {t('Back to configuration')}
                        </span>
                        <span className='min-w-0 truncate'>
                          {channelHeaderLabel}
                        </span>
                      </Button>
                    ) : (
                      <div
                        ref={providerDisplayRef}
                        data-slot='channel-provider-display'
                        tabIndex={-1}
                        className={cn(
                          buttonVariants({ variant: 'outline' }),
                          'pointer-events-none min-w-0 shrink gap-2 sm:max-w-md focus:outline-none'
                        )}
                      >
                        {channelHeaderIcon}
                        <span className='min-w-0 truncate'>
                          {channelHeaderLabel}
                        </span>
                      </div>
                    ))}
                  {currentType === CHANNEL_TYPE_TASK_PLUGIN &&
                    currentTaskPluginKey && (
                      <Button
                        type='button'
                        variant='outline'
                        size='sm'
                        className='h-(--ds-control-height-md) shrink-0'
                        onClick={() => setPluginSettingsOpen(true)}
                      >
                        {t('Plugin settings')}
                      </Button>
                    )}
                </div>
                {!showProviderPicker && canEditSensitive && (
                  <Button
                    type='button'
                    variant='outline'
                    size='sm'
                    className='shrink-0'
                    onClick={pasteConnectionInfoFromClipboard}
                  >
                    <ClipboardPaste className='size-4.5' />
                    <span>{t('Paste Connection Info')}</span>
                  </Button>
                )}
              </div>
              <div className='flex flex-col gap-2.5'>
                <div className='flex min-w-0 flex-wrap items-center gap-2'>
                  {isEditing && channelData?.data && (
                    <Badge variant='secondary' className='shrink-0'>
                      {t(
                        CHANNEL_STATUS_LABELS[
                          currentStatus as keyof typeof CHANNEL_STATUS_LABELS
                        ] || 'Unknown'
                      )}
                    </Badge>
                  )}
                  <SheetDescription
                    className={cn(
                      'max-w-3xl',
                      showProviderPicker && providerTarget && 'truncate'
                    )}
                    title={
                      showProviderPicker && providerTarget
                        ? description
                        : undefined
                    }
                  >
                    {description}
                  </SheetDescription>
                </div>
              </div>
            </div>
          </SheetHeader>

          {showProviderPicker && (
            <ChannelProviderPicker
              isCreating={!isEditing}
              plugins={taskPluginOptionsQuery.data ?? []}
              currentProvider={providerTarget}
              canBindPlugin={canBindTaskPlugin}
              loading={taskPluginOptionsQuery.isLoading}
              failed={taskPluginOptionsQuery.isError}
              disabled={isSubmitting || !canEditSensitive}
              onRetry={() => {
                void taskPluginOptionsQuery.refetch()
              }}
              onSelect={selectProvider}
            />
          )}

          {sensitiveLocked && (
            <Alert className='border-warning-soft bg-warning-soft text-warning-soft-foreground dark:border-warning/40 dark:text-warning-soft-foreground'>
              <AlertDescription>
                {t(
                  'Sensitive channel settings are read-only for your account.'
                )}{' '}
                {t(
                  'You can still edit non-sensitive operations fields such as models, groups, priority, and weight.'
                )}
              </AlertDescription>
            </Alert>
          )}

          {!showProviderPicker && clipboardConnectionInfo && (
            <Alert>
              <AlertDescription className='flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between'>
                <span>{t('Connection info detected in clipboard')}</span>
                <span className='flex shrink-0 gap-2'>
                  <Button
                    type='button'
                    size='sm'
                    onClick={() => applyConnectionInfo(clipboardConnectionInfo)}
                  >
                    {t('Fill in')}
                  </Button>
                  <Button
                    type='button'
                    variant='ghost'
                    size='sm'
                    onClick={() => setClipboardConnectionInfo(null)}
                  >
                    {t('Ignore')}
                  </Button>
                </span>
              </AlertDescription>
            </Alert>
          )}

          <Form {...form}>
            <form
              id='channel-form'
              ref={channelFormRef}
              // oxlint-disable-next-line react/refs -- RHF handleSubmit callback reads refs at submit time, standard RHF pattern
              onSubmit={form.handleSubmit(onSubmit, onInvalid)}
              className={sideDrawerFormClassName(
                cn(
                  'gap-6',
                  (!isEditing ||
                    (!isChannelDetailLoading && channelData?.data)) &&
                    'overflow-hidden',
                  showProviderPicker && 'hidden'
                )
              )}
              hidden={showProviderPicker}
            >
              {formContent}
            </form>
          </Form>

          <SheetFooter className={sideDrawerFooterClassName()}>
            {!showProviderPicker ? (
              <div className='col-span-2 flex items-center gap-2 sm:col-span-1 sm:mr-auto'>
                <Button
                  type='button'
                  variant='outline'
                  disabled={isFirstWizardStep || isSubmitting}
                  onClick={() => goToWizardStep(-1)}
                >
                  <ArrowLeft className='size-4' aria-hidden='true' />
                  {t('Previous')}
                </Button>
                <Button
                  type='button'
                  variant='outline'
                  disabled={isLastWizardStep || isSubmitting}
                  onClick={() => goToWizardStep(1)}
                >
                  {t('Next')}
                  <ArrowRight className='size-4' aria-hidden='true' />
                </Button>
              </div>
            ) : null}
            {showProviderPicker && providerTarget ? (
              <Button
                type='button'
                variant='outline'
                disabled={isSubmitting}
                onClick={() => setChoosingProvider(false)}
              >
                {t('Cancel')}
              </Button>
            ) : (
              <SheetClose
                render={<Button variant='outline' disabled={isSubmitting} />}
              >
                {t('Cancel')}
              </SheetClose>
            )}
            {!showProviderPicker && (
              <Button
                form='channel-form'
                type='submit'
                disabled={
                  isSubmitting ||
                  (!isEditing && !canEditSensitive) ||
                  (isEditing && !channelData?.data)
                }
              >
                {isSubmitting && (
                  <LoaderCircle className='h-4.5 w-4.5 animate-spin' />
                )}
                {isEditing ? t('Update Channel') : t('Create Channel')}
              </Button>
            )}
          </SheetFooter>
          {redirectPanelActive && redirectPanelPlacement && (
            <ModelRedirectPanel
              defaultPosition={{
                x: redirectPanelPlacement.x,
                y: redirectPanelPlacement.y,
              }}
              width={redirectPanelPlacement.width}
              onClose={closeRedirectPanel}
              mappingCount={mappingCount}
              mappingValue={formValues.model_mapping || ''}
              onMappingChange={handlePanelMappingChange}
              onMappingCommit={handlePanelMappingCommit}
              onBatchAdd={() =>
                setBatchMapping({
                  source: batchMappingSource,
                })
              }
              syncModels={redirectSyncModels}
              onSyncModelsChange={setRedirectSyncModels}
              sourceModelOptions={modelOptions.map((option) => option.value)}
              targetModelOptions={[
                ...new Set([
                  ...upstreamModelList,
                  ...modelOptions.map((option) => option.value),
                ]),
              ]}
              draftRequest={mappingDraftRequest}
              onDraftRequestHandled={() => setMappingDraftRequest(null)}
              disabled={isSubmitting}
            />
          )}
        </SheetContent>
      </Sheet>

      <ConfirmDialog
        open={closeConfirm}
        onOpenChange={setCloseConfirm}
        title={t('Discard unsaved changes?')}
        desc={t('Your changes have not been saved.')}
        confirmText={t('Discard changes')}
        destructive
        handleConfirm={() => {
          setCloseConfirm(false)
          onOpenChange(false)
          form.reset(CHANNEL_FORM_DEFAULT_VALUES)
          setClipboardConnectionInfo(null)
        }}
      />

      {currentType === CHANNEL_TYPE_TASK_PLUGIN && currentTaskPluginKey && (
        <ChannelPluginConfigDialog
          open={pluginSettingsOpen}
          onOpenChange={setPluginSettingsOpen}
          channelId={isEditing ? channelData?.data?.id : undefined}
          pluginName={boundTaskPlugin?.name || currentTaskPluginKey}
          keyHint={boundTaskPlugin?.keyHint}
          schema={boundTaskPlugin?.channelConfig}
          config={formValues.plugin_config || ''}
          onConfigChange={(config) =>
            form.setValue('plugin_config', config, {
              shouldDirty: true,
              shouldValidate: true,
            })
          }
        />
      )}

      {open && modelConfiguration && (
        <ConfigureModelsDialog
          open
          models={currentModelsArray}
          plugins={pluginExtensions}
          initialPluginKey={modelConfiguration.pluginKey}
          substitutedModels={substitutionMap}
          priceAnomalies={upstreamPriceAnomalies}
          onOpenChange={(nextOpen) => {
            if (!nextOpen) setModelConfiguration(null)
          }}
          onApply={handleModelsChange}
          onRedirect={(model) => requestMappingDraft(model, '')}
        />
      )}

      {open && batchMapping && (
        <ModelMappingBatchDialog
          open
          upstreamModels={upstreamModelList}
          channelModels={currentModelsArray}
          initialSource={batchMapping.source}
          substitutedModels={substitutionMap}
          onOpenChange={(nextOpen) => {
            if (!nextOpen) setBatchMapping(null)
          }}
          onApply={handleBatchMappingApply}
        />
      )}

      {paramOverrideEditorOpen && !sensitiveLocked && (
        <ParamOverrideEditorDialog
          open={paramOverrideEditorOpen}
          value={formValues.param_override || ''}
          onOpenChange={setParamOverrideEditorOpen}
          onSave={(nextValue) => {
            form.setValue('param_override', nextValue, {
              shouldDirty: true,
              shouldValidate: true,
            })
          }}
        />
      )}

      {advancedCustomEditorOpen && !sensitiveLocked && (
        <AdvancedCustomEditorDialog
          open={advancedCustomEditorOpen}
          value={formValues.advanced_custom || ''}
          onOpenChange={setAdvancedCustomEditorOpen}
          onSave={(nextValue) => {
            form.setValue('advanced_custom', nextValue, {
              shouldDirty: true,
              shouldValidate: true,
            })
          }}
        />
      )}

      <SecureVerificationDialog {...verification.dialogProps} />

      <StatusCodeRiskDialog
        open={statusCodeRiskOpen}
        onOpenChange={(v) => {
          if (!v) handleStatusCodeRiskAction(false)
        }}
        detailItems={statusCodeRiskDetailItems}
        onConfirm={() => handleStatusCodeRiskAction(true)}
      />
      <PassthroughWarningDialog
        open={passthroughWarningKind !== null}
        kind={passthroughWarningKind}
        onOpenChange={(v) => {
          if (!v) handlePassthroughWarningAction(false)
        }}
        handleConfirm={() => handlePassthroughWarningAction(true)}
      />
    </>
  )
}
