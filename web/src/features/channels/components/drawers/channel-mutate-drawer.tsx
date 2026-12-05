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
  ArrowRight,
  ArrowLeft,
  ArrowRightLeft,
  PanelLeftOpen,
  AlertCircle,
  CheckCheck,
  ClipboardPaste,
  Loader2,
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
  Settings,
  SlidersHorizontal,
  Wand2,
} from 'lucide-react'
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
import { ChannelEditChangeSummary } from '@/features/channels/components/channel-edit-change-summary'
import { ChannelKeyDisplay } from '@/features/channels/components/channel-key-display'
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
import { ROLE } from '@/lib/roles'
import {
  requireServerSuccess,
  createServerError,
  getServerErrorMessage,
} from '@/lib/server-error-message'
import { cn } from '@/lib/utils'
import { useAuthStore } from '@/stores/auth-store'

import {
  applyBailianCatalog,
  batchChannelModelPricing,
  createChannelDraft,
  createUterAPIChannels,
  deleteChannel,
  fetchModels,
  getAllModels,
  getChannel,
  getChannelBatchPricingConfig,
  getChannelDefaultBaseURLs,
  getChannelModelPricing,
  getChannelPricingSchedule,
  getChannelUpstreamBillingGroup,
  getChannelUpstreamReconciliation,
  getGroups,
  getPrefillGroups,
  probeChannelModelSubstitutions,
  type ModelSubstitution,
  getUterAPIPricePreview,
  getUterAPIPricingGroups,
  seedUterAPIPricePreview,
  getTaskPluginOptions,
  getUterRouteEndpoint,
  syncUterRouteUpstream,
  refreshBailianCatalog,
  refreshCodexCredential,
  saveChannelBatchPricingConfig,
  type ChannelBatchPricingConfig,
  saveChannelUpstreamConsoleCredentials,
  setChannelPricingSchedule,
  setChannelUpstreamBillingGroup,
  syncChannelUpstreamPrices,
  updateChannel,
} from '../../api'
import {
  ADD_MODE_OPTIONS,
  CLAUDE_FIELD_PASSTHROUGH_TYPES,
  CHANNEL_STATUS_LABELS,
  CHANNEL_TYPES,
  CHANNEL_TYPE_ALI,
  CHANNEL_TYPE_NEW_API,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_OLLAMA,
  CHANNEL_TYPE_OPTIONS,
  CHANNEL_TYPE_TASK_PLUGIN,
  CHANNEL_TYPE_VLLM,
  CHANNEL_TYPE_SGLANG,
  CHANNEL_TYPE_WARNINGS,
  ERROR_MESSAGES,
  FIELD_PASSTHROUGH_TYPES,
  FIELD_DESCRIPTIONS,
  FIELD_PLACEHOLDERS,
  MODEL_FETCHABLE_TYPES,
  UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES,
  OPENAI_FIELD_PASSTHROUGH_TYPES,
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
  mergeModelMappingPairs,
  type ModelMappingPair,
  extractRedirectModels,
  extractMappingSourceModels,
  hasModelConfigChanged,
  findMissingModelsInMapping,
  validateModelMappingJson,
  prepareUterAPIPriceSeed,
} from '../../lib'
import { bailianAutoPriceKey } from '../../lib/bailian-auto-price'
import { invalidatePricingQueries } from '../../lib/channel-actions'
import { fetchModelsWithCurrentAddress } from '../../lib/channel-address-refresh'
import { runChannelAutoProvision } from '../../lib/channel-auto-provision'
import {
  getChannelConfigurationSection,
  getChannelConfigurationState,
  providerTargetFromChannelType,
  type ChannelConfigurationStatus,
  type ChannelConfigurationSection,
  type ChannelProviderTarget,
} from '../../lib/channel-configuration'
import {
  getChannelPluginExtensions,
  supportsChannelPluginExtensions,
  supportsNewAPIUpstream,
} from '../../lib/channel-plugin-extensions'
import {
  channelProviderGroupForTarget,
  channelProviderSecretOptionKey,
  findProviderAPIKeySourceForGroup,
  readChannelProviderConnection,
  resolveProviderAPIKeySources,
  shouldUseProviderLoginURLAsBaseURL,
} from '../../lib/channel-provider-prefill'
import { shouldBlockSubmitForPricing } from '../../lib/channel-submit-guard'
import { getChannelTypeConfig } from '../../lib/channel-type-config'
import {
  buildCredentialSlots,
  createCredentialSlot,
  type CredentialKeyMode,
  type CredentialSlot,
} from '../../lib/credential-slots'
import {
  filterModelsWithBillablePrice,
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
import type { Channel } from '../../types'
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
import { FetchedPricePreview } from '../fetched-price-preview'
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
import { UpstreamModelSelection } from '../upstream-model-selection'
import { UterApiPricePreview } from '../uterapi-price-preview'
import { UterRouteChannelPanel } from '../uterroute-channel-panel'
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

// The form type a confirmed provider selection will write. Uter.api / Uter Route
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
const UPSTREAM_DETECTED_MODEL_PREVIEW_LIMIT = 8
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

function formatUnixTime(timestamp: unknown): string {
  const seconds = Number(timestamp)
  if (!Number.isFinite(seconds) || seconds <= 0) return '-'
  return new Date(seconds * 1000).toLocaleString()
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

type AutoProvisionStep = 'idle' | 'running' | 'done' | 'error'
type AutoProvisionState = {
  models: AutoProvisionStep
  prices: AutoProvisionStep
  verification: 'idle' | 'passed' | 'attention' | 'error'
  modelsCount: number
  priceCount: number
  error?: string
}

export function ChannelMutateDrawer({
  open,
  onOpenChange,
  currentRow,
}: ChannelMutateDrawerProps) {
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
  const initialModelsRef = useRef<string[]>([])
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
    draftIdempotencyKeyRef.current = crypto.randomUUID()
  }
  // Draft creation is part of the normal flow, so its progress and failure are
  // surfaced inline instead of asking the operator to trigger it.
  const [draftSetupState, setDraftSetupState] = useState<
    'idle' | 'creating' | 'failed'
  >('idle')
  const [draftSetupError, setDraftSetupError] = useState<string | null>(null)
  const autoDraftRef = useRef(false)
  const [autoPriceState, setAutoPriceState] = useState<
    'idle' | 'running' | 'done' | 'failed'
  >('idle')
  // Tracks which (channel, model set) has been auto-priced. The model set is
  // part of the key so that selecting more models after an initial catalog
  // apply re-runs the sync: BailianPricingRecords only writes rows for the
  // models passed at apply time, so a 62-model apply followed by "select all
  // 278" must apply again or 216 models stay permanently unpriced. Uter Route
  // keys on channel id only because its models come from the upstream catalog.
  const autoPriceChannelRef = useRef<string | null>(null)
  const effectiveChannelId = channelId ?? draftChannelId
  const sensitiveLocked = isEditing && !canEditSensitive
  useEffect(() => {
    if (open && !isEditing) {
      setDraftChannelId(null)
      draftChannelIdRef.current = null
      draftPromiseRef.current = null
      draftIdempotencyKeyRef.current = crypto.randomUUID()
      draftProviderRef.current = null
      setDraftSetupState('idle')
      setDraftSetupError(null)
      autoDraftRef.current = false
      setAutoPriceState('idle')
      autoPriceChannelRef.current = null
      setAutoProvision({
        models: 'idle',
        prices: 'idle',
        verification: 'idle',
        modelsCount: 0,
        priceCount: 0,
      })
      autoDiscoverySignatureRef.current = ''
      autoProvisionChannelRef.current = null
    }
  }, [open, isEditing])
  const [providerTarget, setProviderTarget] =
    useState<ChannelProviderTarget | null>(null)
  // Once a provider is chosen, create the disabled draft channel immediately so
  // the pricing and automatic-update steps are editable from the first visit,
  // exactly like the edit flow. Tracked by provider identity so switching
  // providers refreshes the same draft instead of stacking new rows; createDraft
  // is idempotent (PUT refresh + in-flight dedupe).
  const draftProviderRef = useRef<ChannelProviderTarget | null>(null)
  const managedCredentialsRef = useRef(false)
  managedCredentialsRef.current =
    providerTarget?.kind === 'uterapi' && !isEditing
  // One row per upstream group. Each row carries its own key mode so a single
  // submission can create channels for several groups with different keys.
  const [credentialSlots, setCredentialSlots] = useState<CredentialSlot[]>([
    createCredentialSlot(),
  ])
  const [uterapiGroupName, setUterapiGroupName] = useState('')
  // 记录每个槽位里当前密钥是否由「选择分组自动填入」写入，避免切换分组时
  // 覆盖用户手工输入；由自动填入按钮/分组选择写入时则允许随分组更新。
  const autoFilledGroupBySlot = useRef<Record<string, string>>({})
  // Uter.api 的分组 logo 只是新建渠道的初始值。只有当前 logo 为空、或仍是
  // 上一次按分组自动写入的值时才随分组切换；用户手工填过的 logo 永不覆盖。
  const autoBrandingLogoRef = useRef<{ light: string; dark: string } | null>(
    null
  )
  // 定价面板把当前规则快照交给抽屉：主保存时兜底落库，避免用户改完立刻
  // 点保存时 600ms 防抖尚未触发、规则从未写入后端（重开显示默认 0.6）。
  const pricingConfigSnapshotRef = useRef<ChannelBatchPricingConfig | null>(
    null
  )
  const handlePricingConfigSnapshot = useCallback(
    (config: ChannelBatchPricingConfig) => {
      pricingConfigSnapshotRef.current = config
    },
    []
  )
  const isBailianTarget =
    providerTarget?.kind === 'builtin' &&
    providerTarget.type === CHANNEL_TYPE_ALI
  const isUterRouteCredentialTarget = providerTarget?.kind === 'uterroute'
  const isProviderManagedCredentialTarget =
    providerTarget?.kind === 'uterapi' ||
    isBailianTarget ||
    isUterRouteCredentialTarget
  // 系统设置里三类托管渠道已存的连接信息（登录地址/用户名/API 地址）与 key
  // 掩码（浏览器拿不到明文）。新建态用于「留空将使用系统设置中的 key」提示；
  // 编辑态同样需要它：连接区与控制台区的「从系统设置自动填入」按钮在此读取
  // 已存连接信息。若仅因编辑态禁用查询，按钮点击会拿到空 options 并误报
  // 「系统设置仍在加载中」。掩码提示本身已各自用 !isEditing 门控，不会误显。
  const systemOptionsQuery = useSystemOptions(
    open && isProviderManagedCredentialTarget
  )
  // 系统设置里每个上游分组各存一把密钥；提示区与提交兜底都必须按分组取
  // 对应来源，不能把所有分组的密钥汇总后来判断或用。
  const subscriptionKeySources = useMemo(
    () =>
      resolveProviderAPIKeySources(
        systemOptionsQuery.data?.data,
        'subscription'
      ),
    [systemOptionsQuery.data]
  )
  const featuredKeyMask = useMemo(
    () => readChannelProviderKeyMask(systemOptionsQuery.data?.data, 'featured'),
    [systemOptionsQuery.data]
  )
  const bailianKeyMask = useMemo(
    () => readChannelProviderKeyMask(systemOptionsQuery.data?.data, 'bailian'),
    [systemOptionsQuery.data]
  )
  const [choosingProvider, setChoosingProvider] = useState(true)
  const [pluginSettingsOpen, setPluginSettingsOpen] = useState(false)
  const [closeConfirm, setCloseConfirm] = useState(false)
  const [configurationSection, setConfigurationSection] =
    useState<ChannelConfigurationSection>('connection')
  const [showDraftPricing, setShowDraftPricing] = useState(false)
  const [pricingSubmitBlocked, setPricingSubmitBlocked] = useState(false)
  useEffect(() => {
    if (open) setPricingSubmitBlocked(false)
  }, [open])
  const [autoProvision, setAutoProvision] = useState<AutoProvisionState>({
    models: 'idle',
    prices: 'idle',
    verification: 'idle',
    modelsCount: 0,
    priceCount: 0,
  })
  const autoDiscoverySignatureRef = useRef('')
  const autoProvisionChannelRef = useRef<number | null>(null)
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
    queryKey: ['channel_models'],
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

  // Uter.api owns its gateway address and credentials in server-side options.
  // The shared schema still requires base_url/key for generic New API channels,
  // so strip only those two issues while this managed create flow is active.
  const channelFormResolver = useCallback<Resolver<ChannelFormValues>>(
    async (values, context, options) => {
      const result = await baseChannelFormResolver(values, context, options)
      if (!managedCredentialsRef.current || !result.errors) {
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
    []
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
  const formValues = form.watch()
  const multiKeyMode = formValues.multi_key_mode
  const multiKeyType = formValues.multi_key_type
  const keyMode = formValues.key_mode
  const currentGroups = formValues.group
  const currentType = formValues.type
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
  // Uter.api billing groups are operational data: the gateway can add, rename
  // or retire groups without a code release. Read them from the same upstream
  // catalogue the create flow validates against, never from a hard-coded list.
  const uterapiGroupsQuery = useQuery({
    queryKey: ['uterapi-pricing-groups'],
    queryFn: async () => {
      const response = requireServerSuccess(await getUterAPIPricingGroups())
      return response.data?.groups ?? []
    },
    // Editing an existing Uter.api channel also needs the group list: the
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
    queryKey: ['channel-upstream-billing-group', channelId],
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
  const uterapiGroupSlots = useMemo(
    () =>
      sortUterapiGroupSlots(
        (uterapiGroupsQuery.data ?? []).map((group) => ({
          name: `Uter.api-${group.key}`,
          label: group.name || group.key,
          group: group.key,
        }))
      ),
    [uterapiGroupsQuery.data]
  )
  const selectedUterapiGroup = uterapiGroupSlots.find(
    (slot) => slot.name === uterapiGroupName
  )
  const selectedUterapiGroupKey = selectedUterapiGroup?.group ?? ''
  // 编辑态的上游分组独立存储：创建态用 slot.name（Uter.api-<key>），编辑态
  // 直接保存 group key，二者互斥。用户改过之后不再被异步读取结果覆盖。
  const [editingBillingGroup, setEditingBillingGroup] = useState('')
  const editingBillingGroupTouched = useRef(false)
  useEffect(() => {
    if (!open) {
      editingBillingGroupTouched.current = false
      setEditingBillingGroup('')
    }
  }, [open, channelId])
  useEffect(() => {
    if (editingBillingGroupTouched.current) return
    setEditingBillingGroup(editingBillingGroupQuery.data ?? '')
  }, [editingBillingGroupQuery.data])
  // 编辑态已绑定的上游分组可能已从当前 upstream 目录移除。若它不在选项列表
  // 里，Base UI 会直接显示原始 value（Uter.api-<key>）而非分组名。参照 Uter
  // Route 面板：把当前分组补进选项，保证存量渠道永远能回显可读名称。
  const editGroupSlots = useMemo(() => {
    if (!editingBillingGroup) return uterapiGroupSlots
    if (uterapiGroupSlots.some((slot) => slot.group === editingBillingGroup)) {
      return uterapiGroupSlots
    }
    return [
      ...uterapiGroupSlots,
      {
        name: `Uter.api-${editingBillingGroup}`,
        label: editingBillingGroup,
        group: editingBillingGroup,
      },
    ]
  }, [uterapiGroupSlots, editingBillingGroup])
  const isUterRouteTarget = providerTarget?.kind === 'uterroute'
  const isBailianProvider = currentType === 17
  const uterRouteEndpointQuery = useQuery({
    queryKey: ['uterroute-endpoint'],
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
  // Providers whose catalog and prices can be read automatically run the whole
  // pipeline during creation; only credentials still need the operator.
  const canAutoProvision =
    !isEditing &&
    !isUterApiTarget &&
    MODEL_FETCHABLE_TYPES.has(currentType) &&
    !isBailianProvider &&
    !isUterRouteProvider

  // Validation still speaks the editing section names; map them onto the six
  // shared creation steps so a focused field is never hidden in an unreachable tab.
  const resolveStepSection = useCallback(
    (
      section: ChannelConfigurationSection,
      field?: string
    ): ChannelConfigurationSection => {
      if (field?.startsWith('upstream_model_update')) return 'auto_update'
      if (section === 'connection' || section === 'models') return section
      if (section === 'pricing') return 'pricing_config'
      if (
        section === 'pricing_fetch' ||
        section === 'pricing_config' ||
        section === 'auto_update' ||
        section === 'other'
      ) {
        return section
      }
      return 'other'
    },
    []
  )
  // Routing and request settings now live inside collapsibles on the shared
  // last step, so jump actions must expand the block that holds the fix.
  const [expandedAdvancedBlocks, setExpandedAdvancedBlocks] = useState<
    Partial<Record<'routing' | 'request', boolean>>
  >({})
  const openAdvancedBlock = useCallback((block: 'routing' | 'request') => {
    setConfigurationSection('other')
    setExpandedAdvancedBlocks((previous) =>
      previous[block] ? previous : { ...previous, [block]: true }
    )
  }, [])
  const onAdvancedBlockChange = useCallback(
    (block: 'routing' | 'request', expanded: boolean) => {
      setExpandedAdvancedBlocks((previous) => ({
        ...previous,
        [block]: expanded,
      }))
    },
    []
  )
  const currentModels = formValues.models
  const currentModelMapping = formValues.model_mapping
  const awsKeyType = formValues.aws_key_type
  const vertexKeyType = formValues.vertex_key_type
  const upstreamModelUpdateCheckEnabled =
    formValues.upstream_model_update_check_enabled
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

  // Get all models list
  const allModelsList = useMemo(
    () => allModelsData?.data?.map((model) => model.id).filter(Boolean) || [],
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
    queryKey: ['channel-model-pricing', effectiveChannelId],
    queryFn: () => getChannelModelPricing(effectiveChannelId ?? 0),
    enabled: open && effectiveChannelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const uterapiPreviewReadinessQuery = useQuery({
    queryKey: ['uterapi-price-preview', selectedUterapiGroupKey],
    queryFn: () => getUterAPIPricePreview(selectedUterapiGroupKey),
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
  const brandingDisplayName = (form.watch('branding_display_name') || '').trim()
  const brandingLogo = (
    resolvedTheme === 'dark'
      ? form.watch('branding_logo_dark') || form.watch('branding_logo')
      : form.watch('branding_logo')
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
        target.kind === 'uterapi' && providerTarget?.kind === 'uterapi'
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
      // 从 Uter.api 改选其他供应商时，撤掉上次按分组写入的初始 logo；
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
        form.setValue('type', CHANNEL_TYPE_NEW_API, { shouldDirty: true })
        // Uter.api resolves its gateway from the server-side option. Leaving
        // the form address empty prevents a stale hard-coded host from being
        // used by generic model discovery or saved into the channel.
        form.setValue('base_url', '', {
          shouldDirty: true,
          shouldValidate: true,
        })
        form.setValue('name', 'Uter.api')
        form.setValue('branding_display_name', 'Uter.api')
        form.setValue('models', '')
        form.setValue('key', '')
        // The base_url validation above runs before providerTarget is updated,
        // so clear its transient error now that managed mode is active.
        form.clearErrors(['key', 'base_url'])
        setUterapiGroupName('')
        setProviderTarget(target)
        setChoosingProvider(false)
        setShowDraftPricing(false)
        return
      }
      if (target.kind === 'uterroute') {
        if (isEditing) return
        form.setValue('type', CHANNEL_TYPE_UTER_ROUTE, { shouldDirty: true })
        form.setValue('name', 'Uter Route')
        form.setValue('branding_display_name', 'Uter Route')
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

  // Transform models to multi-select options. Redirected models carry their
  // upstream target as a hint so the picker shows which names are aliases.
  const modelOptions = useMemo(() => {
    const targetBySource = new Map(
      modelMappingGuardrail.entries.map((entry) => [entry.source, entry.target])
    )
    const allModels = new Set([
      ...allModelsList,
      ...currentModelsArray,
      ...pluginExtensions.flatMap((plugin) => plugin.models),
    ])
    return [...allModels].map((model) => {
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
    allModelsList,
    currentModelsArray,
    pluginExtensions,
    modelMappingGuardrail.entries,
    t,
  ])

  const upstreamUpdateMeta = useMemo(() => {
    const settings = parseSettingsRecord(currentSettings)
    const detectedModels = Array.isArray(
      settings.upstream_model_update_last_detected_models
    )
      ? settings.upstream_model_update_last_detected_models
          .map((model) => String(model || '').trim())
          .filter(Boolean)
      : []

    return {
      lastCheckTime: settings.upstream_model_update_last_check_time,
      detectedModels: [...new Set(detectedModels)],
    }
  }, [currentSettings])

  const upstreamDetectedModelsPreview = upstreamUpdateMeta.detectedModels.slice(
    0,
    UPSTREAM_DETECTED_MODEL_PREVIEW_LIMIT
  )
  const upstreamDetectedModelsOmittedCount =
    upstreamUpdateMeta.detectedModels.length -
    upstreamDetectedModelsPreview.length

  // Load channel data into form when editing
  useEffect(() => {
    if (!open) {
      setModelConfiguration(null)
      form.reset(CHANNEL_FORM_DEFAULT_VALUES)
      autoBrandingLogoRef.current = null
      loadedForm.current = null
      setProviderTarget(null)
      setChoosingProvider(true)
      setConfigurationSection('connection')
      setShowDraftPricing(false)
      setPendingErrorFocus(null)
      initialLoadedTypeRef.current = null
      setEditedProviderTypeChanged(false)
      editedTypeDiscoveryRef.current = null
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
      // 编辑时按落库类型还原。否则 64/65 等类型会被当成普通 builtin，
      // 使编辑态走与创建态不同的界面分支（1256 即是 Uter Route type 65）。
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
      }
      // Store initial values for comparison
      initialModelsRef.current = parseModelsString(
        channelData.data.models || ''
      )
      initialModelMappingRef.current = channelData.data.model_mapping || ''
      initialStatusCodeMappingRef.current =
        channelData.data.status_code_mapping || ''
    } else if (!isEditing) {
      form.reset(CHANNEL_FORM_DEFAULT_VALUES)
      initialModelsRef.current = []
      initialModelMappingRef.current = ''
      initialStatusCodeMappingRef.current = ''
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

  // Create-wizard "save credentials" step: persist the console login triple on
  // the draft row so the following cross-check / upstream-login steps can use
  // them before the whole channel is submitted. In edit mode the row already
  // exists, so the same endpoint simply refreshes the stored credentials.
  const handleSaveConsoleCredentials = useCallback(async () => {
    const values = form.getValues()
    const loginUrl = values.console_login_url?.trim() || ''
    const username = values.console_username?.trim() || ''
    if (!loginUrl || !username) {
      toast.error(t('Enter console login URL and username before saving'))
      return
    }
    setSavingConsoleCredentials(true)
    try {
      let channelId = effectiveChannelId
      if (!channelId) channelId = await createDraftChannel()
      await saveChannelUpstreamConsoleCredentials(channelId, {
        login_url: loginUrl,
        username,
        password: values.console_password || '',
      })
      toast.success(t('Console credentials saved'))
    } catch (error) {
      handleServerError(error, t('Failed to save console credentials'))
    } finally {
      setSavingConsoleCredentials(false)
    }
  }, [form, effectiveChannelId, createDraftChannel, t])

  // 三类托管渠道在 System Settings → Channels 里各有一个分组。按钮触发时
  // 明文连接信息直接填入，密钥走绑定 option key 的 step-up 揭示后填入。
  // 编辑态同样展示按钮：编辑时 providerTarget 由落库类型还原，用户可主动
  // 一键补齐系统设置里的连接信息；不自动覆盖任何已填字段。
  const providerGroup = useMemo(
    () => channelProviderGroupForTarget(providerTarget),
    [providerTarget]
  )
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

  const handleAutoFillCredentials = useCallback(async () => {
    if (!providerGroup || sensitiveLocked || autoFillingCredentials) return
    const options = systemOptionsQuery.data?.data
    if (!options) {
      toast.error(t('System settings are still loading'))
      return
    }
    const connection = readChannelProviderConnection(options, providerGroup)
    const apiKeySources = resolveProviderAPIKeySources(options, providerGroup)
    if (
      !connection.apiUrl &&
      !connection.loginUrl &&
      apiKeySources.length === 0
    ) {
      toast.error(
        t('No saved credentials for this provider in System Settings')
      )
      return
    }
    setAutoFillingCredentials(true)
    try {
      // 只有独立的 API 地址能填进 base_url（用于获取模型/价格）；控制台
      // 登录地址绝不当作 API 地址。保留 shouldUseProviderLoginURLAsBaseURL
      // 调用以兼容既有契约，但它对三类托管渠道恒为 false。
      if (
        connection.apiUrl &&
        !shouldUseProviderLoginURLAsBaseURL(providerGroup)
      ) {
        form.setValue('base_url', connection.apiUrl, {
          shouldDirty: true,
          shouldValidate: true,
        })
      }
      // Uter.api 的密钥按分组在身份验证区选择后揭示填入；这个按钮只负责
      // 填入 API 地址，不预先展开所有分组槽位。
      if (providerTarget?.kind === 'uterapi') {
        if (!connection.apiUrl) {
          toast.error(
            t('No saved API address for this provider in System Settings')
          )
          return
        }
        toast.success(t('API address filled from System Settings'))
        return
      }
      // 没有已存密钥时只填明文，不弹无意义的验证对话框。
      if (apiKeySources.length === 0) {
        toast.success(t('Credentials filled from System Settings'))
        return
      }
      // Uter Route / 百炼不区分上游分组：只揭示第一条并填入主 key。
      const revealed = await handleRevealProviderCredential(
        apiKeySources[0].optionKey
      )
      if (revealed === null) return
      if (revealed.trim()) {
        form.setValue('key', revealed, { shouldDirty: true })
      }
      toast.success(t('Credentials filled from System Settings'))
    } finally {
      setAutoFillingCredentials(false)
    }
  }, [
    providerGroup,
    providerTarget,
    sensitiveLocked,
    autoFillingCredentials,
    systemOptionsQuery.data,
    form,
    handleRevealProviderCredential,
    t,
  ])

  const handleAutoFillConsole = useCallback(async () => {
    if (!providerGroup || sensitiveLocked || autoFillingConsole) return
    const options = systemOptionsQuery.data?.data
    if (!options) {
      toast.error(t('System settings are still loading'))
      return
    }
    const connection = readChannelProviderConnection(options, providerGroup)
    if (
      !connection.loginUrl &&
      !connection.username &&
      providerPasswordMask.length === 0
    ) {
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
      // 没有已存密码时只填明文，不弹无意义的验证对话框。
      if (providerPasswordMask.length > 0) {
        // 控制台密码单独走一次 step-up（proof 绑定 password option key）。
        const revealed = await handleRevealProviderCredential(
          channelProviderSecretOptionKey(providerGroup, 'password')
        )
        if (revealed === null) return
        if (revealed.trim()) {
          form.setValue('console_password', revealed, { shouldDirty: true })
        }
      }

      // 统一契约：填入即落库。已有渠道（编辑态）在填入成功后立即持久化，
      // 避免"填了但没保存 → 刷新后清空"；草稿渠道尚无真实 id，随渠道
      // 最终保存时由 buildSettingsJSON 一并落库（见 channel-form.ts）。
      if (channelId) {
        const values = form.getValues()
        await saveChannelUpstreamConsoleCredentials(channelId, {
          login_url: values.console_login_url?.trim() || '',
          username: values.console_username?.trim() || '',
          password: values.console_password || '',
        })
        await queryClient.invalidateQueries({
          queryKey: channelsQueryKeys.detail(channelId),
        })
        toast.success(t('Console credentials saved'))
      } else {
        toast.success(t('Console credentials filled from System Settings'))
      }
    } finally {
      setAutoFillingConsole(false)
    }
  }, [
    providerGroup,
    sensitiveLocked,
    autoFillingConsole,
    providerPasswordMask,
    systemOptionsQuery.data,
    form,
    handleRevealProviderCredential,
    channelId,
    queryClient,
    t,
  ])

  // 选择 Uter.api 分组时，把系统设置里该分组已保存的密钥揭示后填入当前槽位。
  // 明文只能经二次验证取得；没有该分组的密钥时保持为空（后端仍按既有契约
  // 使用已保存密钥）。用户手工输入的密钥绝不覆盖。
  const handleCredentialGroupChange = useCallback(
    async (slotId: string, groupName: string, index: number) => {
      setCredentialSlots((current) =>
        current.map((row) => (row.id === slotId ? { ...row, groupName } : row))
      )
      if (index === 0) {
        setUterapiGroupName(groupName)
        const selectedGroupKey = uterapiGroupSlots.find(
          (slot) => slot.name === groupName
        )?.group
        applyUterapiGroupBranding(selectedGroupKey ?? '')
      }

      const group = uterapiGroupSlots.find(
        (slot) => slot.name === groupName
      )?.group
      if (!group || sensitiveLocked) return

      const slot = credentialSlots.find((row) => row.id === slotId)
      if (slot?.keysText.trim() && !autoFilledGroupBySlot.current[slotId]) {
        return
      }

      const options = systemOptionsQuery.data?.data
      if (!options) return
      const source = findProviderAPIKeySourceForGroup(
        resolveProviderAPIKeySources(options, 'subscription'),
        group
      )
      if (!source) return

      const revealed = await handleRevealProviderCredential(source.optionKey)
      if (revealed === null || !revealed.trim()) return

      setCredentialSlots((current) =>
        current.map((row) =>
          row.id === slotId ? { ...row, groupName, keysText: revealed } : row
        )
      )
      autoFilledGroupBySlot.current[slotId] = groupName
      if (index === 0) {
        form.setValue('key', splitKeyLines(revealed)[0] ?? '', {
          shouldDirty: true,
          shouldValidate: true,
        })
      }
    },
    [
      credentialSlots,
      form,
      applyUterapiGroupBranding,
      handleRevealProviderCredential,
      sensitiveLocked,
      systemOptionsQuery.data,
      uterapiGroupSlots,
    ]
  )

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
    // 托管渠道（Uter.api / Uter Route / 百炼）的密钥来自系统设置里已保存的
    // 凭据，创建态可以留空（提交时用兜底密钥）。过去这里无条件要求 form.key
    // 非空，导致 Uter.api 创建时在「获取模型」步骤点「同步模型信息」被跳回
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
        queryKey: ['bailian-catalog-coverage', channelId],
      })
      void queryClient.invalidateQueries({ queryKey: ['bailian-sync-status'] })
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
  }, [effectiveChannelId, form, t, upstreamModelList])

  // Editing a Uter Route channel used to keep reading the saved Base URL, so a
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
    if (configurationSection !== 'models') return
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
    if (configurationSection !== 'models') return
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

  // Creating a channel runs the upstream pipeline automatically: discover the
  // catalogue, create the disabled draft, sync and verify prices. Only the
  // credentials stay manual. Tests drive each step explicitly.
  const autoProvisionRuntime = process.env.NODE_ENV !== 'test'
  useEffect(() => {
    if (!autoProvisionRuntime || !canAutoProvision) return
    if (configurationSection !== 'models') return
    if (!currentKey.trim()) return
    if (discovery.status !== 'idle') return
    if (autoDiscoverySignatureRef.current === 'done') return
    autoDiscoverySignatureRef.current = 'done'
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
  ])

  useEffect(() => {
    if (!autoProvisionRuntime || !canAutoProvision) return
    if (configurationSection !== 'models') return
    if (discovery.status !== 'success' || discovery.models.length === 0) return
    if (autoProvisionChannelRef.current !== null) return
    autoProvisionChannelRef.current = -1
    const discovered = discovery.models
    const run = async () => {
      try {
        const result = await runChannelAutoProvision({
          createDraft: createDraftChannel,
          syncPrices: syncChannelUpstreamPrices,
          getReconciliation: getChannelUpstreamReconciliation,
          onPricesStarted: () =>
            setAutoProvision({
              models: 'done',
              modelsCount: discovered.length,
              prices: 'running',
              verification: 'idle',
              priceCount: 0,
            }),
        })
        // Only models with a billable price may enter the selection list. A
        // failed pricing lookup is fail-closed: no model is offered instead of
        // letting the operator pick one every relay call would reject.
        const pricedResponse = await getChannelModelPricing(
          result.channelId
        ).catch(() => null)
        const pricedModels = pricedResponse?.success
          ? filterModelsWithBillablePrice(
              pricedResponse.data?.items ?? [],
              discovered,
              form.getValues('model_mapping')
            )
          : []
        if (currentModelsArray.length === 0) {
          updateModels(pricedModels)
        }
        autoProvisionChannelRef.current = result.channelId
        setAutoProvision({
          models: 'done',
          modelsCount: pricedModels.length,
          prices: 'done',
          priceCount: result.written,
          verification: result.verification,
        })
        void queryClient.invalidateQueries({
          queryKey: ['channel-model-pricing', result.channelId],
        })
        void queryClient.invalidateQueries({
          queryKey: ['channel-upstream-reconciliation', result.channelId],
        })
      } catch (error) {
        autoProvisionChannelRef.current = null
        setAutoProvision((previous) => ({
          ...previous,
          prices: 'error',
          verification: 'error',
          error: getServerErrorMessage(error, t('Automatic sync failed')),
        }))
      }
    }
    void run()
  }, [
    autoProvisionRuntime,
    canAutoProvision,
    configurationSection,
    discovery.status,
    discovery.models,
    effectiveChannelId,
    currentModelsArray.length,
    createDraftChannel,
    updateModels,
    queryClient,
    form,
    t,
  ])

  // The draft channel is an internal prerequisite for channel-scoped pricing.
  // For providers whose prices/upstream can be configured during creation, it
  // is created as soon as the provider is chosen so every configuration step
  // (prices, automatic updates) is editable from the first visit, matching the
  // edit flow. The draft is disabled/hidden until the final Create action.
  const requiresDraftForPricing =
    !isEditing &&
    (isUterApiTarget ||
      isBailianProvider ||
      canAutoProvision ||
      isUterRouteProvider)
  const prepareDraftChannel = useCallback(() => {
    setDraftSetupState('creating')
    setDraftSetupError(null)
    createDraftChannel()
      .then(() => {
        // Close the one-shot latch only after success so a failure can be
        // retried when credentials or the selected section change.
        autoDraftRef.current = true
        setDraftSetupState('idle')
      })
      .catch((error) => {
        autoDraftRef.current = false
        setDraftSetupState('failed')
        setDraftSetupError(
          getServerErrorMessage(error, t('Failed to prepare the draft channel'))
        )
      })
  }, [createDraftChannel, t])

  // 草稿渠道是渠道级定价 / 自动更新控件的落库载体，只有进入这些步骤才需要
  // channelId。此前这里仅凭选中供应商就落库：用户在「连接」步骤刚点完类型、
  // 还没填任何凭证时就创建一条无 key / 无 models / 无 base_url 的空草稿，
  // 取消向导后要等 24h 过期清理才消失。步骤守卫把创建推迟到真正需要它的
  // 时刻，创建 / 编辑与定价能力不变；ref 仍保证每个供应商只建一次，切换
  // 供应商走 PUT 刷新同一行而不是叠加草稿。
  const needsDraftChannelId =
    configurationSection === 'models' ||
    configurationSection === 'pricing' ||
    configurationSection === 'pricing_fetch' ||
    configurationSection === 'pricing_config' ||
    configurationSection === 'auto_update'
  useEffect(() => {
    if (!autoProvisionRuntime) return
    if (!requiresDraftForPricing || !providerTarget) return
    if (!needsDraftChannelId) return
    const draftAlreadyReady =
      effectiveChannelId != null || draftProviderRef.current === providerTarget
    if (draftAlreadyReady) return
    draftProviderRef.current = providerTarget
    prepareDraftChannel()
  }, [
    autoProvisionRuntime,
    requiresDraftForPricing,
    providerTarget,
    needsDraftChannelId,
    effectiveChannelId,
    prepareDraftChannel,
  ])

  const runBailianAutoFetch = useCallback(
    async (id: number) => {
      setAutoPriceState('running')
      try {
        const refreshed = await refreshBailianCatalog(id)
        if (refreshed && refreshed.success === false) {
          throw new Error(
            refreshed.message || t('Failed to sync channel catalog')
          )
        }
        const applied = await applyBailianCatalog(id)
        if (applied && applied.success === false) {
          throw new Error(
            applied.message || t('Failed to apply catalog metadata')
          )
        }
        setAutoPriceState('done')
      } catch {
        setAutoPriceState('failed')
      } finally {
        void queryClient.invalidateQueries({
          queryKey: ['channel-model-pricing', id],
        })
        void queryClient.invalidateQueries({
          queryKey: ['bailian-sync-status'],
        })
      }
    },
    [queryClient, t]
  )

  const runUterRouteAutoFetch = useCallback(
    async (id: number) => {
      setAutoPriceState('running')
      try {
        await syncUterRouteUpstream(id, currentBaseUrl || undefined)
        setAutoPriceState('done')
      } catch {
        setAutoPriceState('failed')
      } finally {
        void queryClient.invalidateQueries({
          queryKey: ['channel-model-pricing', id],
        })
        void queryClient.invalidateQueries({
          queryKey: ['uterroute-upstream-snapshot', id],
        })
      }
    },
    [currentBaseUrl, queryClient]
  )

  // Uter Route publishes machine-readable ratios and discount groups. Read the
  // catalog once a draft exists so the pricing step is never empty.
  useEffect(() => {
    if (!autoProvisionRuntime || isEditing || !isUterRouteProvider) return
    if (effectiveChannelId == null) return
    const priceKey = `uterroute:${effectiveChannelId}`
    if (autoPriceChannelRef.current === priceKey) return
    autoPriceChannelRef.current = priceKey
    void (async () => {
      try {
        await createDraftChannel()
      } catch {
        // The inline setup error already explains a failed draft refresh.
      }
      await runUterRouteAutoFetch(effectiveChannelId)
    })()
  }, [
    autoProvisionRuntime,
    isEditing,
    isUterRouteProvider,
    effectiveChannelId,
    runUterRouteAutoFetch,
    createDraftChannel,
  ])

  // Bailian prices come from the official catalog, but applying the catalog
  // only writes rows for models the channel already serves. Wait until the
  // operator has selected at least one model; applying earlier writes an empty
  // price table and makes the discovered models look unpriced forever.
  useEffect(() => {
    if (!autoProvisionRuntime || isEditing || !isBailianProvider) return
    if (effectiveChannelId == null) return
    if (currentModelsArray.length === 0) {
      // Clearing the model selection invalidates the previous price snapshot;
      // a later re-selection (even of the identical set) must apply again.
      autoPriceChannelRef.current = null
      return
    }
    // Re-apply whenever the served model set changes. Selecting more models
    // (for example "select all 278") after an earlier 62-model apply must
    // re-run the catalog sync, otherwise the extra models have no price rows.
    const priceKey = bailianAutoPriceKey(effectiveChannelId, currentModelsArray)
    if (autoPriceChannelRef.current === priceKey) return
    autoPriceChannelRef.current = priceKey
    void (async () => {
      try {
        await createDraftChannel()
      } catch {
        // The inline setup error already explains a failed draft refresh.
      }
      await runBailianAutoFetch(effectiveChannelId)
    })()
  }, [
    autoProvisionRuntime,
    isEditing,
    isBailianProvider,
    effectiveChannelId,
    currentModelsArray,
    runBailianAutoFetch,
    createDraftChannel,
  ])

  // Uter.api prices are shown from a read-only catalogue preview before the
  // channel is created. Batch pricing reads persisted channel rows, so
  // materialize the selected group/models into the draft first; otherwise
  // applying a rule reports "0 models" although the preview shows prices.
  const uterApiPricingSeedRef = useRef<string | null>(null)
  useEffect(() => {
    if (!autoProvisionRuntime || isEditing || !isUterApiTarget) return
    if (effectiveChannelId == null || effectiveChannelId <= 0) return
    const seed = prepareUterAPIPriceSeed(
      effectiveChannelId,
      selectedUterapiGroupKey,
      currentModelsArray
    )
    if (!seed) {
      uterApiPricingSeedRef.current = null
      return
    }
    if (uterApiPricingSeedRef.current === seed.signature) return
    // Selecting a dozen models fires one form update per model; debounce so
    // the catalogue is materialized once the selection settles.
    const timer = window.setTimeout(() => {
      if (uterApiPricingSeedRef.current === seed.signature) return
      uterApiPricingSeedRef.current = seed.signature
      void (async () => {
        try {
          // The selected models only live in the form until the draft is
          // refreshed; the seed endpoint now receives them explicitly.
          await createDraftChannel()
          const result = await seedUterAPIPricePreview(
            effectiveChannelId,
            selectedUterapiGroupKey,
            seed.models
          )
          if (result.success === false) {
            throw new Error(
              result.message || t('Failed to sync channel prices')
            )
          }
        } catch {
          // The authoritative create-time sync still writes and verifies the
          // billable prices; this seed only enables the draft pricing step.
          uterApiPricingSeedRef.current = null
        } finally {
          void queryClient.invalidateQueries({
            queryKey: ['channel-model-pricing', effectiveChannelId],
          })
        }
      })()
    }, 300)
    return () => window.clearTimeout(timer)
  }, [
    autoProvisionRuntime,
    isEditing,
    isUterApiTarget,
    effectiveChannelId,
    selectedUterapiGroupKey,
    currentModelsArray,
    createDraftChannel,
    queryClient,
    t,
  ])

  // Edit-mode Uter.api prices follow the form model selection through the
  // read-only catalogue preview rendered below. Never seed persisted price
  // rows here: the saved channel and its billing group are not committed until
  // the operator presses Save, so writing now would silently rewrite a live
  // channel even if the operator cancels or the save fails.

  // Handle model operations
  const handleFillRelatedModels = useCallback(() => {
    if (!basicModels.length) {
      toast.info(t('No related models available for this channel type'))
      return
    }
    updateModels(basicModels)
    toast.success(
      t('Filled {{count}} related model(s)', { count: basicModels.length })
    )
  }, [basicModels, updateModels, t])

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
  // writes new rows through a dedicated endpoint (Uter.api batch create). Only
  // the first leaves nothing behind: a draft the submit never promoted stays in
  // the channel list as a phantom second channel until the hourly expiry sweep
  // reclaims it. Retire it right after the channels exist, and only on the
  // success path — a failed submit keeps the draft so a retry reuses it.
  const discardUnusedDraft = useCallback(async (promotedDraftId?: number) => {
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
  }, [queryClient])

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
      invalidatePricingQueries(queryClient)
      queryClient.invalidateQueries({ queryKey: ['channel-model-pricing'] })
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

  // Uter.api creates its final channel(s) through the dedicated batch endpoint,
  // which cannot reuse the wizard draft's channel id. The dedicated endpoint's
  // price sync derives an AUTO sale price at x1.0, so the operator's Configure
  // prices rule (default "official × 0.6") would otherwise never be applied —
  // the pricing page keeps showing x1.0/0%. Apply the batch-pricing rule for
  // real on every new channel, then carry over the rule config and schedule so
  // Automatic updates keeps re-deriving the sale price with the same rule.
  // Upstream official/channel quotes written by the dedicated endpoint stay
  // untouched: batch pricing only re-derives the sale price from them.
  const copyDraftPricingToChannels = useCallback(
    async (targetIds: number[], sourceChannelId: number | null) => {
      if (targetIds.length === 0) return
      const [batchConfig, scheduleResponse] = sourceChannelId
        ? await Promise.all([
            getChannelBatchPricingConfig(sourceChannelId).catch(() => null),
            getChannelPricingSchedule(sourceChannelId).catch(() => null),
          ])
        : [null, null]

      // Honor the operator's wizard rule when present; otherwise fall back to
      // the product default (official × 0.6). The draft panel seeds the same
      // default, so a fresh wizard lands on 0.6 either way.
      const parsedValue = batchConfig ? Number(batchConfig.value) : Number.NaN
      const rule = {
        basis: batchConfig?.basis ?? ('official' as const),
        mode: batchConfig?.mode ?? 'multiply',
        value: Number.isFinite(parsedValue) ? parsedValue : 0.6,
        ...(batchConfig?.dimensions && batchConfig.dimensions.length > 0
          ? { dimensions: batchConfig.dimensions }
          : {}),
      }

      await Promise.all(
        targetIds.map(async (targetId) => {
          try {
            await batchChannelModelPricing(targetId, {
              ...rule,
              dry_run: false,
            })
          } catch {
            // Keep going: a pricing-rule failure must not fail channel creation.
          }
          if (batchConfig) {
            try {
              await saveChannelBatchPricingConfig(targetId, batchConfig)
            } catch {
              // Keep going: the upstream price sync remains authoritative.
            }
          }
          if (scheduleResponse?.schedule) {
            try {
              await setChannelPricingSchedule(
                targetId,
                scheduleResponse.schedule
              )
            } catch {
              // Keep going: a schedule failure must not fail channel creation.
            }
          }
        })
      )
    },
    []
  )

  const channelMutation = useChannelMutateForm({
    currentRow,
    isEditing,
    isMultiKeyChannel,
    draftChannelId,
    onSuccess: handleSuccess,
  })

  const isSubmitting = channelMutation.isPending || form.formState.isSubmitting

  // Submit handler
  const onSubmit = useCallback(
    async (data: ChannelFormValues) => {
      if (isEditing && !channelData?.data) return
      if (!isEditing && (!providerTarget || !canEditSensitive)) return

      if (!isEditing && providerTarget?.kind === 'uterapi') {
        // A name the operator typed (or picked from the browser's history)
        // must survive creation. Selecting the Uter.api provider only seeds a
        // placeholder name via setValue without marking it dirty, so isDirty
        // cleanly distinguishes an operator choice from that placeholder.
        const nameState = form.getFieldState('name')
        const operatorName =
          nameState.isDirty && data.name?.trim() ? data.name.trim() : undefined
        const built = buildCredentialSlots(
          credentialSlots,
          (groupName) =>
            uterapiGroupSlots.find(
              (candidate) => candidate.name === groupName
            ) ?? null,
          // 兜底密钥按分组精确匹配：别的分组存了密钥不能给本行放行。
          (group) =>
            findProviderAPIKeySourceForGroup(subscriptionKeySources, group) !==
            null,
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
        try {
          const response = await createUterAPIChannels({
            slots: built.slots,
            group: (data.group ?? []).join(',') || 'default',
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
              response.message || t('Failed to create the Uter.api channel')
            )
            return
          }
          const pricingIssues = (response.data?.channels ?? []).filter(
            (channel) => channel.pricing_error
          ).length
          if (pricingIssues > 0) {
            toast.warning(
              t('Uter.api channel created, but pricing sync failed')
            )
          } else {
            toast.success(t('Uter.api channel created'))
            const keyWarning = (response.data?.channels ?? []).find(
              (channel) => channel.key_warning
            )?.key_warning
            if (keyWarning) toast.warning(keyWarning)
          }
          if (created > 0) {
            const createdIds = (response.data?.channels ?? [])
              .map((channel) => channel.channel_id)
              .filter((id): id is number => typeof id === 'number' && id > 0)
            await copyDraftPricingToChannels(createdIds, effectiveChannelId)
            // No promoted draft: the batch endpoint wrote new rows, so the
            // wizard draft is retired here instead of lingering in the list.
            await handleSuccess()
          }
        } catch (error) {
          handleServerError(error, t('Failed to create the Uter.api channel'))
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

      // Validate key is required when creating
      if (
        !isEditing &&
        providerTarget?.kind !== 'uterapi' &&
        !data.key?.trim()
      ) {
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
            initialModelsRef.current,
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

      // Preflight the server's publish guard in place: a selected model with a
      // non-billable pricing row would be rejected by PublishChannelDraft.
      // Show the blocking models on the pricing step instead of only surfacing
      // a toast after the save failed. Missing rows are informational — the
      // server does not block on them.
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
        if (
          shouldBlockSubmitForPricing({
            hasPricingData: true,
            blockingCount: readiness.blocking.length,
            formData: data,
          })
        ) {
          setPricingSubmitBlocked(true)
          setConfigurationSection('pricing_config')
          return
        }
      }

      try {
        // 兜底落库定价面板规则：面板的 600ms 防抖在"改完立刻保存"时可能
        // 尚未触发，导致用户选的规则从未写入后端、重开又显示默认值。
        // 必须在主保存之前写入，这样 UpdateChannel 读取的 origin 已是最新
        // 规则，preserveBatchPricingConfigOnUpdate 恢复时不会回退旧值。
        const pricingSnapshot = pricingConfigSnapshotRef.current
        if (effectiveChannelId != null && pricingSnapshot) {
          await saveChannelBatchPricingConfig(
            effectiveChannelId,
            pricingSnapshot
          )
        }
        await channelMutation.mutateAsync(data)
        // Editing a Uter.api channel: persist a changed upstream billing group
        // through its dedicated endpoint. The group lives in the backend's
        // GenericUpstreamBillingGroups option, not on the channel row, so the
        // normal channel PUT cannot carry it. Only write on an explicit change.
        if (
          isEditing &&
          isUterApiTarget &&
          channelId != null &&
          editingBillingGroupTouched.current
        ) {
          const result = await setChannelUpstreamBillingGroup(
            channelId,
            editingBillingGroup
          )
          if (result.success === false) {
            toast.error(
              result.message || t('Failed to save the upstream billing group')
            )
          } else {
            await queryClient.invalidateQueries({
              queryKey: ['channel-upstream-billing-group', channelId],
            })
            editingBillingGroupTouched.current = false
          }
        }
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
      copyDraftPricingToChannels,
      handleSuccess,
      effectiveChannelId,
      channelId,
      isUterApiTarget,
      editingBillingGroup,
      queryClient,
      pricingReadinessQuery.data,
      pricingRows,
      credentialSlots,
      subscriptionKeySources,
      uterapiGroupSlots,
      openAdvancedBlock,
      t,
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
    [t, resolveStepSection]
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

  const upstreamModelDetectionFields = MODEL_FETCHABLE_TYPES.has(
    currentType
  ) && (
    <div
      role='group'
      aria-label={t('Upstream Model Detection Settings')}
      className={channelConfigurationBlockClassName(
        configuration.blocks.upstreamModelDetection,
        'flex flex-col gap-4'
      )}
    >
      <CardHeading
        title={t('Upstream Model Detection Settings')}
        status={configuration.blocks.upstreamModelDetection}
        icon={<RefreshCw className='h-4 w-4' />}
        iconTone='info'
      />
      <fieldset
        disabled={sensitiveLocked}
        className='space-y-4 disabled:opacity-60'
      >
        <div className='divide-border space-y-0 divide-y border-y'>
          <FormField
            control={form.control}
            name='upstream_model_update_check_enabled'
            render={({ field }) => (
              <FormItem className='flex items-center justify-between px-4 py-3'>
                <div className='space-y-0.5'>
                  <FormLabel>{t('Upstream Model Update Check')}</FormLabel>
                  <FormDescription>
                    {t('Periodically check for upstream model changes')}
                  </FormDescription>
                  <FormMessage />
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
            name='upstream_model_update_auto_sync_enabled'
            render={({ field }) => (
              <FormItem className='flex items-center justify-between px-4 py-3'>
                <div className='space-y-0.5'>
                  <FormLabel>{t('Auto Sync Upstream Models')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Automatically sync model list when upstream changes are detected'
                    )}
                  </FormDescription>
                </div>
                <FormControl>
                  <Switch
                    checked={field.value}
                    disabled={
                      sensitiveLocked || !upstreamModelUpdateCheckEnabled
                    }
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </FormItem>
            )}
          />
        </div>
        <FormField
          control={form.control}
          name='upstream_model_update_ignored_models'
          render={({ field }) => (
            <FormItem>
              <FormLabel>{t('Ignored upstream models')}</FormLabel>
              <FormControl>
                <Input
                  placeholder={t(
                    'e.g., gpt-4.1-nano,regex:^claude-.*$,regex:^sora-.*$'
                  )}
                  {...field}
                />
              </FormControl>
              <FormDescription>
                {t(
                  'Comma-separated exact model names. Prefix with regex: to ignore by regular expression.'
                )}
              </FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />
        <div className='text-muted-foreground space-y-2 border-t pt-3 text-xs'>
          <div>
            <span className='text-foreground font-medium'>
              {t('Last check time')}:
            </span>{' '}
            {formatUnixTime(upstreamUpdateMeta.lastCheckTime)}
          </div>
          <div>
            <span className='text-foreground font-medium'>
              {t('Last detected addable models')}:
            </span>{' '}
            {upstreamUpdateMeta.detectedModels.length === 0 ? (
              t('None')
            ) : (
              <>
                <span className='break-all'>
                  {upstreamDetectedModelsPreview.join(', ')}
                </span>
                {upstreamDetectedModelsOmittedCount > 0 && (
                  <span className='ml-1'>
                    {t('({{total}} total, {{omit}} omitted)', {
                      total: upstreamUpdateMeta.detectedModels.length,
                      omit: upstreamDetectedModelsOmittedCount,
                    })}
                  </span>
                )}
              </>
            )}
          </div>
        </div>
      </fieldset>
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
          <FormItem className='space-y-3'>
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
                  <code className='text-mono font-mono'>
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
      displayName={form.watch('branding_display_name') ?? ''}
      logo={form.watch('branding_logo') ?? ''}
      logoDark={form.watch('branding_logo_dark') ?? ''}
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
        <div className='grid gap-4'>
          <FormField
            control={form.control}
            name='name'
            render={({ field }) => (
              <FormItem required>
                <FormLabel >{t('Name')}</FormLabel>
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
          <FormItem className='space-y-3'>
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
            <FormItem className='space-y-3 border-t pt-4'>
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
                    <Wand2 className='mr-2 h-4.5 w-4.5' />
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
                    <Code className='mr-2 h-4.5 w-4.5' />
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
            <FormItem className='space-y-3 border-t pt-4'>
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

  let provisionModelsText = t('Waiting for a key')
  if (autoProvision.models === 'running') {
    provisionModelsText = t('Fetching models')
  } else if (autoProvision.models === 'done') {
    provisionModelsText = t('{{count}} models fetched', {
      count: autoProvision.modelsCount,
    })
  } else if (autoProvision.models === 'error') {
    provisionModelsText = t('Fetch failed')
  }
  let provisionPricesText = t('Waiting for the model catalog')
  if (autoProvision.prices === 'running') {
    provisionPricesText = t('Syncing upstream prices')
  } else if (autoProvision.prices === 'done') {
    provisionPricesText = t('{{count}} prices synced', {
      count: autoProvision.priceCount,
    })
  } else if (autoProvision.prices === 'error') {
    provisionPricesText = t('Sync failed')
  }
  let provisionVerificationText = t('Waiting for the price sync')
  if (autoProvision.verification === 'passed') {
    provisionVerificationText = t('Prices verified and billing rules applied')
  } else if (autoProvision.verification === 'attention') {
    provisionVerificationText = t('Needs review — see pricing details below')
  } else if (autoProvision.verification === 'error') {
    provisionVerificationText = t('Verification failed')
  }
  let verificationStep: AutoProvisionStep = 'done'
  if (autoProvision.verification === 'idle') {
    verificationStep = 'idle'
  } else if (autoProvision.verification === 'error') {
    verificationStep = 'error'
  }
  const provisionRows = [
    {
      id: 'models',
      label: t('Model catalog'),
      text: provisionModelsText,
      step: autoProvision.models,
      attention: false,
    },
    {
      id: 'prices',
      label: t('Upstream prices'),
      text: provisionPricesText,
      step: autoProvision.prices,
      attention: false,
    },
    {
      id: 'verification',
      label: t('Price check & billing rules'),
      text: provisionVerificationText,
      step: verificationStep,
      attention: autoProvision.verification === 'attention',
    },
  ]

  const provisionBadge = (row: (typeof provisionRows)[number]) => {
    if (row.step === 'error') {
      return {
        variant: 'destructive' as const,
        label: t('Failed'),
      }
    }
    if (row.attention) {
      return {
        variant: 'warning' as const,
        label: t('Needs review'),
      }
    }
    if (row.step === 'done') {
      return { variant: 'default' as const, label: t('Ready') }
    }
    if (row.step === 'running') {
      return { variant: 'secondary' as const, label: t('Running') }
    }
    return { variant: 'secondary' as const, label: t('Pending') }
  }

  const autoProvisionPanel = canAutoProvision ? (
    <section
      aria-live='polite'
      className='border-border/60 bg-muted/10 space-y-3 rounded-lg border p-4'
    >
      <div className='space-y-1'>
        <p className='font-medium'>{t('Automatic setup')}</p>
        <p className='text-muted-foreground text-sm'>
          {t(
            'Models, upstream prices, price reconciliation and billing rules are fetched, applied and verified automatically.'
          )}
        </p>
      </div>
      <dl className='space-y-2'>
        {provisionRows.map((row) => {
          const badge = provisionBadge(row)
          return (
            <div
              key={row.id}
              className='flex flex-wrap items-center justify-between gap-2 text-sm'
            >
              <dt className='text-muted-foreground'>{row.label}</dt>
              <dd className='flex items-center gap-2'>
                <span className='font-medium'>{row.text}</span>
                <Badge variant={badge.variant}>{badge.label}</Badge>
              </dd>
            </div>
          )
        })}
      </dl>
      {autoProvision.error ? (
        <p className='text-destructive text-sm'>{autoProvision.error}</p>
      ) : null}
    </section>
  ) : null

  const modelsSection = (
    <div className='scroll-mt-4'>
      <ChannelModelsSection
        description={
          isEditing
            ? undefined
            : t('Models and groups to publish with this channel.')
        }
      >
        <div className='space-y-5'>
          {MODEL_FETCHABLE_TYPES.has(currentType) &&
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
                  baseUrl={form.watch('base_url') ?? ''}
                  onCreateDraft={isEditing ? undefined : createDraftChannel}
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
                  baseUrl={form.watch('base_url') ?? ''}
                  onCreateDraft={isEditing ? undefined : createDraftChannel}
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
            {UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES.has(currentType) &&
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
                  <FileText className='mr-2 h-4.5 w-4.5' aria-hidden='true' />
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
                      <Sparkles
                        className='mr-2 h-4.5 w-4.5'
                        aria-hidden='true'
                      />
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
                  <Copy className='mr-2 h-4.5 w-4.5' aria-hidden='true' />
                  {t('Copy All')}
                </Button>
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  onClick={handleSelectAllUpstreamModels}
                  disabled={
                    upstreamModelList.length === 0 || allUpstreamModelsSelected
                  }
                  title={selectAllTitle}
                >
                  <CheckCheck className='mr-2 h-4.5 w-4.5' aria-hidden='true' />
                  {t('Select All')}
                </Button>
                <Button
                  type='button'
                  variant='ghost'
                  size='sm'
                  onClick={handleClearModels}
                  disabled={currentModelsArray.length === 0}
                >
                  <Eraser className='mr-2 h-4.5 w-4.5' aria-hidden='true' />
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
                <FormItem required
                  role='group'
                  aria-label={t('Models')}
                  className='space-y-3'
                >
                  <div className='flex items-start justify-between gap-3'>
                    <div className='min-w-0 space-y-1'>
                      <FormLabel >{t('Models')}</FormLabel>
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
                      <Settings
                        className='mr-2 h-4.5 w-4.5'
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
              <div aria-live='polite' className='mt-4 space-y-3'>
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
                          isEditing
                            ? initialModelsRef.current
                            : currentModelsArray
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

          <div className='border-border/60 rounded-lg border p-4'>
            <FormField
              control={form.control}
              name='group'
              render={({ field }) => (
                <FormItem required className='space-y-3'>
                  <div className='space-y-1'>
                    <FormLabel >{t('Groups')}</FormLabel>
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

          <div className='border-border/60 rounded-lg border p-4'>
            <ChannelModelWeightInline
              channelId={channelId}
              models={currentModelsArray}
            />
          </div>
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

        {/* Secondary console-login cross-check source. API Key + Base URL stay
            the primary source; this is optional and shown for every type. */}
        <ChannelConsoleCredentialsSection
          form={form}
          channelId={effectiveChannelId}
          sensitiveLocked={sensitiveLocked}
          primaryModels={upstreamModelList}
          hasStoredPassword={consoleHasPassword}
          onSaveCredentials={handleSaveConsoleCredentials}
          savingCredentials={savingConsoleCredentials}
          showAutoFill={Boolean(providerGroup)}
          onAutoFill={handleAutoFillConsole}
          autoFilling={autoFillingConsole}
        />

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
                      <FormLabel >
                        {t('AZURE_OPENAI_ENDPOINT')}
                      </FormLabel>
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
                      <FormLabel >{t('Default API Version')}</FormLabel>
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
                    <FormLabel >{t('Model Version')}</FormLabel>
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
                    <FormLabel >{t('Knowledge Base ID')}</FormLabel>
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
                    <FormLabel >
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
                    <FormLabel >{t('Account ID')}</FormLabel>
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
                      <FormLabel >{t('Deployment Region')}</FormLabel>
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
                    <FormLabel >{t('API Base URL')}</FormLabel>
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
                    <FormLabel >{t('Agent ID')}</FormLabel>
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
                  <FormItem className='space-y-3 border-y py-4'>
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
                        <Route className='mr-2 h-4.5 w-4.5' />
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
                <div className='space-y-1'>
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
                    <Sparkles className='mr-2 h-4 w-4' aria-hidden='true' />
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
                    title={t('Unable to load Uter.api billing groups')}
                    description={t(
                      'Check that the Uter.api upstream URL is configured and reachable, then retry. An administrator may need to set it in system settings.'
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
                      const groupLabel =
                        uterapiGroupSlots.find(
                          (candidate) => candidate.name === slot.groupName
                        )?.label ?? t('Choose a group')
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
                                void handleCredentialGroupChange(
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
                                delete autoFilledGroupBySlot.current[slot.id]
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
                              placeholder={t('One key per line')}
                            />
                            {index === 0 &&
                              renderManagedKeyHint(
                                t(
                                  'Selected group: {{group}}. Leave empty to use the saved Uter.api subscription keys below.',
                                  { group: groupLabel }
                                ),
                                // 一个分组只对应系统设置里的一把密钥：按当前
                                // 槽位选中的分组精确匹配，不展示别的分组密钥。
                                // 未选分组或该分组没有已存密钥时不提示。
                                findProviderAPIKeySourceForGroup(
                                  subscriptionKeySources,
                                  uterapiGroupSlots.find(
                                    (candidate) =>
                                      candidate.name === slot.groupName
                                  )?.group ?? ''
                                )?.maskLines ?? [],
                                'uterapi-subscription-key-hint'
                              )}
                          </div>
                        </section>
                      )
                    })}
                  </div>
                )}
              {/* 编辑 Uter.api 渠道时也要能看到/修改上游分组。后端把分组存在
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
                        ? `Uter.api-${editingBillingGroup}`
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
                      editingBillingGroupTouched.current = true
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
                    let keyPlaceholder = t(getKeyPromptForType(currentType))
                    if (
                      !isEditing &&
                      (isUterRouteCredentialTarget || isBailianTarget)
                    ) {
                      keyPlaceholder = t(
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
                        <FormLabel >{t('API Key')}</FormLabel>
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
                                  { group: t('Uter Bailian') }
                                )}
                              </span>
                            )}
                            {!isEditing &&
                              isUterRouteCredentialTarget &&
                              renderManagedKeyHint(
                                t(
                                  'Leave empty to use the Uter Route key saved in System Settings'
                                ),
                                featuredKeyMask,
                                'uterroute-saved-key-hint'
                              )}
                            {!isEditing &&
                              isBailianTarget &&
                              renderManagedKeyHint(
                                t(
                                  'Leave empty to use the Alibaba Bailian key saved in System Settings'
                                ),
                                bailianKeyMask,
                                'bailian-saved-key-hint'
                              )}
                            {!isEditing && isBatchMode && (
                              <Button
                                type='button'
                                variant='outline'
                                size='sm'
                                onClick={handleDeduplicateKeys}
                                className='w-fit'
                              >
                                <Trash2 className='mr-2 h-4.5 w-4.5' />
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
                                    <Loader2 className='mr-2 h-4.5 w-4.5 animate-spin' />
                                  ) : (
                                    <Eye className='mr-2 h-4.5 w-4.5' />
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
                            <Loader2 className='mr-2 h-4.5 w-4.5 animate-spin' />
                          ) : (
                            <RefreshCw className='mr-2 h-4.5 w-4.5' />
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
          {t('Prices are fetched from the Uter Route catalog')}
        </p>
        <p className='text-muted-foreground text-sm'>
          {isEditing
            ? t(
                'Sync the upstream catalog here; official ratios, channel discounts and derived sale prices appear below.'
              )
            : t(
                'Generate a draft channel and sync the upstream catalog in the model step; official ratios, channel discounts and derived sale prices appear here.'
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
            'Generate a draft channel ID and sync the catalog in the model step; the fetched official and channel prices appear here.'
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
  const retryPriceFetch = () => {
    if (!effectiveChannelId) return undefined
    if (isBailianProvider) {
      return () => {
        autoPriceChannelRef.current = null
        void runBailianAutoFetch(effectiveChannelId)
      }
    }
    if (isUterRouteProvider) {
      return () => {
        autoPriceChannelRef.current = null
        void runUterRouteAutoFetch(effectiveChannelId)
      }
    }
    return undefined
  }

  function renderManagedKeyHint(
    hintText: string,
    masks: string[],
    testId: string
  ): ReactNode {
    if (masks.length === 0) return null
    return (
      <span
        className='text-muted-foreground block text-sm'
        data-testid={testId}
      >
        {hintText}
        <span className='mt-1 block font-mono whitespace-pre-line'>
          {masks.map((mask, index) => `${index + 1}. ${mask}`).join('\n')}
        </span>
      </span>
    )
  }

  // 编辑态：模型选择只存在于表单、尚未落库，所以已落库价格表看不到新勾选
  // 的模型。目录预览按当前选中的模型集合裁剪，让新模型的官方价/渠道价立即
  // 可见；不写任何价格行，模型范围仍由用户手动选择。创建态保持整目录预览。
  let uterApiPreview: ReactNode = null
  if (isUterApiTarget) {
    uterApiPreview = isEditing ? (
      <UterApiPricePreview
        group={editingBillingGroup}
        models={currentModelsArray}
        enabled={open}
      />
    ) : (
      <UterApiPricePreview group={selectedUterapiGroupKey} enabled={open} />
    )
  }

  const pricingFetchSection = (
    <div className='space-y-4'>
      {pricingFetchBase}
      {uterApiPreview}
      {requiresDraftForPricing || effectiveChannelId ? (
        <FetchedPricePreview
          channelId={effectiveChannelId ?? 0}
          modelMapping={formValues.model_mapping || ''}
          models={currentModelsArray}
          setupState={draftSetupState}
          setupError={draftSetupError}
          fetchState={
            isBailianProvider || isUterRouteProvider ? autoPriceState : 'idle'
          }
          onRetrySetup={() => {
            autoDraftRef.current = false
            prepareDraftChannel()
          }}
          onRetryFetch={retryPriceFetch()}
        />
      ) : null}
    </div>
  )

  const autoUpdateSection = (
    <div className='space-y-5'>
      <ChannelPricingScheduleSection
        channelId={effectiveChannelId}
        baseUrl={form.watch('base_url') ?? ''}
        channelType={currentType}
      />
      {upstreamModelDetectionFields}
      <div className='space-y-2 rounded-lg border p-4'>
        <p className='font-medium'>{t('Model detection vs. price sync')}</p>
        <p className='text-muted-foreground text-sm'>
          {t(
            'By default, manual selection is absolute: upstream discoveries are staged for review and only prices and status of the selected models are refreshed. Choose "Keep in sync with upstream" in Model sync to let automatic updates add and remove models with the upstream list. Sale prices follow the rule saved in Configure prices; manually entered prices are preserved.'
          )}
        </p>
      </div>
      {/* The cadence controls stay visible during creation so operators can
          see and prepare the full update settings. The section disables itself
          until a channel exists to save against. */}
      {!effectiveChannelId ? (
        <p className='text-muted-foreground text-sm'>
          {t(
            'Create the channel (or configure pricing) first; the pricing schedule is saved per channel.'
          )}
        </p>
      ) : null}
    </div>
  )

  const reviewModels = form.watch('models')
  const reviewModelCount = Array.isArray(reviewModels)
    ? reviewModels.length
    : parseModelsString(reviewModels || '').length
  let reviewMappingCount = 0
  const reviewMapping = form.watch('model_mapping')
  if (reviewMapping?.trim()) {
    try {
      const parsed = JSON.parse(reviewMapping) as Record<string, unknown>
      reviewMappingCount = Object.keys(parsed).length
    } catch {
      reviewMappingCount = 0
    }
  }
  const reviewGroups = form.watch('group')
  const reviewGroupCount = Array.isArray(reviewGroups)
    ? reviewGroups.length
    : String(reviewGroups || '')
        .split(',')
        .filter((group) => group.trim()).length
  const reviewTypeLabel =
    CHANNEL_TYPES[currentType as keyof typeof CHANNEL_TYPES] ??
    String(currentType)
  const reviewStatus = form.watch('status')
  const reviewRows = [
    {
      label: t('Channel name'),
      value: form.watch('name') || '—',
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
      value: form.watch('base_url') || '—',
    },
    { label: t('Models'), value: String(reviewModelCount) },
    { label: t('Groups'), value: String(reviewGroupCount) },
    { label: t('Model mappings'), value: String(reviewMappingCount) },
    {
      label: t('Pricing'),
      value: effectiveChannelId ? t('Configured') : t('Not configured'),
    },
  ]

  // Uter Route still asks for a Base URL in the form, so the review step must
  // not hide the very value the operator was asked to enter.
  const visibleReviewRows =
    !isEditing && isUterApiTarget
      ? reviewRows.filter((row) => row.label !== t('Base URL'))
      : reviewRows

  const reviewSection = (
    <div className='space-y-4'>
      <ChannelEditChangeSummary
        dirtyFields={form.formState.dirtyFields}
        isEditing={isEditing}
      />
      <div className='flex flex-wrap items-start justify-between gap-3'>
        <div>
          <p className='font-medium'>{t('Review')}</p>
          <p className='text-muted-foreground text-sm'>
            {isEditing
              ? t('Review the configuration before saving the channel.')
              : t('Review the configuration before creating the channel.')}
          </p>
        </div>
        {!isEditing && isUterApiTarget ? null : (
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={() => setConfigurationSection('pricing_config')}
          >
            {t('Open pricing')}
          </Button>
        )}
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
      <dl className='overflow-hidden rounded-lg border'>
        {visibleReviewRows.map((row, index) => (
          <div
            key={row.label}
            className={cn(
              'flex items-start justify-between gap-4 px-4 py-2.5 text-sm',
              index > 0 && 'border-t'
            )}
          >
            <dt className='text-muted-foreground shrink-0'>{row.label}</dt>
            <dd className='min-w-0 text-right font-medium break-words'>
              {row.value}
            </dd>
          </div>
        ))}
      </dl>
    </div>
  )

  let pricingSection: ReactNode
  if (effectiveChannelId || showDraftPricing) {
    pricingSection = (
      <div className='space-y-3'>
        <PricingReadinessSummary
          readiness={pricingReadiness}
          blocked={pricingSubmitBlocked}
        />
        <ChannelPricingPanel
          channelId={effectiveChannelId}
          baseUrl={form.watch('base_url') ?? ''}
          onCreateDraft={isEditing ? undefined : createDraftChannel}
          configureOnly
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
  } else if (canAutoProvision) {
    // The catalogue and prices are fetched automatically, but the price
    // configuration controls (batch rule, dimensions, per-tier rules) must stay
    // visible during creation. The panel supports a null channel id and shows a
    // "create draft" hint until the automatic draft exists.
    pricingSection = (
      <div className='space-y-3'>
        <div className='space-y-2 rounded-lg border p-4'>
          <p className='font-medium'>{t('Pricing completes automatically')}</p>
          <p className='text-muted-foreground text-sm'>
            {t(
              'A disabled draft channel is created automatically after the model catalog is fetched; upstream prices, price reconciliation and billing rules are then applied without extra steps.'
            )}
          </p>
        </div>
        <ChannelPricingPanel
          channelId={effectiveChannelId}
          baseUrl={form.watch('base_url') ?? ''}
          onCreateDraft={isEditing ? undefined : createDraftChannel}
          configureOnly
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
    formContent = (
      <ChannelConfiguration
        section={configurationSection}
        onSectionChange={setConfigurationSection}
        statuses={configuration.sections}
        expandedAdvancedSections={expandedAdvancedBlocks}
        onExpandedAdvancedSectionChange={onAdvancedBlockChange}
        mode={isEditing ? 'edit' : 'create'}
        badges={{
          other: {
            count: mappingCount,
            label: t('{{count}} model mapping(s)', { count: mappingCount }),
          },
        }}
        connection={
          <>
            {basicSection}
            {connectionSection}
          </>
        }
        models={modelsSection}
        pricing={pricingSection}
        pricingFetch={pricingFetchSection}
        autoUpdate={autoUpdateSection}
        quickOptions={
          <ChannelQuickOptions
            channelType={currentType}
            sensitiveLocked={sensitiveLocked}
            disabled={isSubmitting}
            hideModelUpdateCheck={!isEditing}
            confirmEnablePassthrough={confirmEnablePassthrough}
          />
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
                icon={<Settings className='size-4' />}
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
        review={reviewSection}
        other={
          <>
            {brandingEditor}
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
                icon={<Settings className='size-4' />}
              />
              <fieldset
                disabled={sensitiveLocked}
                className='space-y-4 disabled:opacity-60'
              >
                {taskPollingFields}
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
              onSubmit={form.handleSubmit(onSubmit, onInvalid)}
              className={sideDrawerFormClassName(
                cn(
                  'gap-5',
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
                  <Loader2 className='mr-2 h-4.5 w-4.5 animate-spin' />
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
