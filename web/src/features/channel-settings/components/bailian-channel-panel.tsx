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
import { type ReactNode, useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Info, RefreshCw, Sparkles } from '@/components/ui/hugeicon-adapter'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { handleServerError } from '@/lib/handle-server-error'
import { cn } from '@/lib/utils'

import {
  applyBailianCatalog,
  getBailianRegions,
  getBailianSyncStatus,
  getBailianCatalogCoverage,
  refreshBailianCatalog,
  type BailianRegionSpec,
  type BailianSyncStatus,
} from '../api'

// Offline fallback only. The authoritative table is returned by the backend
// /api/ratio_sync/bailian/regions endpoint and must stay in sync with it.
const FALLBACK_REGIONS: BailianRegionSpec[] = [
  {
    region: 'cn-beijing',
    host: 'cn-beijing.maas.aliyuncs.com',
    workspace_scoped: true,
    dashscope_host: 'dashscope.aliyuncs.com',
  },
  {
    region: 'ap-southeast-1',
    host: 'ap-southeast-1.maas.aliyuncs.com',
    workspace_scoped: true,
    dashscope_host: 'dashscope-intl.aliyuncs.com',
  },
  {
    region: 'cn-hongkong',
    host: 'cn-hongkong.maas.aliyuncs.com',
    workspace_scoped: true,
    dashscope_host: 'cn-hongkong.dashscope.aliyuncs.com',
  },
  {
    region: 'eu-central-1',
    host: 'eu-central-1.maas.aliyuncs.com',
    workspace_scoped: true,
  },
  {
    region: 'ap-northeast-1',
    host: 'ap-northeast-1.maas.aliyuncs.com',
    workspace_scoped: true,
  },
  // US (Virginia) also has the official workspace-scoped host. Legacy
  // dashscope-us.aliyuncs.com stays recognisable but is never generated.
  {
    region: 'us-east-1',
    host: 'us-east-1.maas.aliyuncs.com',
    workspace_scoped: true,
    dashscope_host: 'dashscope-us.aliyuncs.com',
  },
]

const UNSPECIFIED_REGION = 'unspecified'

function parseWorkspaceBase(
  baseUrl: string,
  regions: BailianRegionSpec[]
): { workspace: string; region: string } {
  const trimmed = baseUrl.trim()
  if (!trimmed) return { workspace: '', region: UNSPECIFIED_REGION }
  let host: string
  try {
    host = new URL(
      trimmed.includes('://') ? trimmed : `https://${trimmed}`
    ).hostname.toLowerCase()
  } catch {
    return { workspace: '', region: UNSPECIFIED_REGION }
  }
  const direct = regions.find((item) => item.host === host)
  if (direct) return { workspace: '', region: direct.region }
  // Legacy workspace-free DashScope hosts map to their own region, never to
  // Beijing: dashscope-us is US and cn-hongkong.dashscope is Hong Kong.
  const legacy = regions.find(
    (item) => item.dashscope_host && item.dashscope_host === host
  )
  if (legacy) return { workspace: '', region: legacy.region }
  for (const item of regions) {
    if (!item.workspace_scoped) continue
    const suffix = `.${item.host}`
    if (host.endsWith(suffix)) {
      const workspace = host.slice(0, -suffix.length)
      if (workspace && !workspace.includes('.')) {
        return { workspace, region: item.region }
      }
    }
  }
  // Unknown hosts must stay unspecified; never silently default to Beijing.
  return { workspace: '', region: UNSPECIFIED_REGION }
}

function buildWorkspaceBase(
  workspace: string,
  region: string,
  regions: BailianRegionSpec[]
): string | null {
  const spec = regions.find((item) => item.region === region)
  if (!spec) return null
  if (!spec.workspace_scoped) return `https://${spec.host}`
  const id = workspace.trim()
  if (!id) return null
  return `https://${id}.${spec.host}`
}

type StatItemProps = {
  label: string
  value: ReactNode
  help: string
}

function StatItem(props: StatItemProps) {
  const { t } = useTranslation()
  return (
    <span className='inline-flex min-w-0 items-center gap-1'>
      <span className='truncate'>{props.label}:</span>
      <Tooltip>
        <TooltipTrigger
          render={
            <Button
              type='button'
              variant='ghost'
              size='icon-xs'
              className='text-muted-foreground -my-1 size-(--ds-icon-sm) shrink-0 p-0'
              aria-label={t('About {{label}}', { label: props.label })}
            >
              <Info className='size-4' aria-hidden='true' />
            </Button>
          }
        />
        <TooltipContent className='max-w-xs whitespace-normal'>
          {props.help}
        </TooltipContent>
      </Tooltip>
      <span className='min-w-0'>{props.value}</span>
    </span>
  )
}

type BailianChannelPanelProps = {
  channelId: number | null
  baseUrl: string
  onChangeBaseUrl: (value: string) => void
}

/**
 * Alibaba Bailian channel configuration and sync state.
 *
 * The Base URL is composed from region + workspace so the channel stores one
 * auditable endpoint. The sync panel only reports reference data: applying the
 * channel catalog fills blank metadata and never overwrites the Uter sale price.
 */
export function BailianChannelPanel(props: BailianChannelPanelProps) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const regionsQuery = useQuery({
    queryKey: ['channel-setting-bailian-regions'],
    queryFn: getBailianRegions,
    retry: false,
    meta: { errorToast: false },
  })
  // The backend table is authoritative; the local list is only an offline
  // fallback. Both describe the same workspace-free US endpoint.
  const regions = regionsQuery.data?.length
    ? regionsQuery.data
    : FALLBACK_REGIONS
  const parsed = useMemo(
    () => parseWorkspaceBase(props.baseUrl, regions),
    [props.baseUrl, regions]
  )
  // The query key includes the channel ID: a cached result from another
  // Bailian channel must never be rendered for this one.
  const statusQueryKey = ['bailian-sync-status', props.channelId] as const
  const statusQuery = useQuery({
    queryKey: statusQueryKey,
    queryFn: () => getBailianSyncStatus(props.channelId),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })

  const applyWorkspace = (workspace: string, region: string) => {
    const base = buildWorkspaceBase(workspace, region, regions)
    if (!base || base === props.baseUrl.trim()) return
    props.onChangeBaseUrl(base)
    // Changing the region/workspace invalidates every price and model cache
    // derived from the old endpoint; a stale catalog must never be applied.
    void queryClient.invalidateQueries({
      queryKey: ['channel-setting-bailian-sync-status', props.channelId],
    })
    void queryClient.invalidateQueries({
      queryKey: ['channel-setting-bailian-catalog-coverage', props.channelId],
    })
    void queryClient.invalidateQueries({
      queryKey: ['channel-setting-channel-model-pricing', props.channelId],
    })
  }

  const coverageQuery = useQuery({
    queryKey: ['channel-setting-bailian-catalog-coverage', props.channelId],
    queryFn: () => getBailianCatalogCoverage(props.channelId ?? 0),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })
  const refresh = useMutation({
    mutationFn: () => refreshBailianCatalog(props.channelId ?? 0),
    onSuccess: () => {
      toast.success(t('Channel catalog synchronized'))
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-bailian-sync-status', props.channelId],
      })
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-bailian-catalog-coverage', props.channelId],
      })
    },
    onError: (error) =>
      handleServerError(error, t('Failed to sync channel catalog')),
  })

  const apply = useMutation({
    mutationFn: () => applyBailianCatalog(props.channelId ?? 0),
    onSuccess: () => {
      toast.success(t('Catalog metadata applied'))
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-bailian-sync-status', props.channelId],
      })
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-model-pricing', props.channelId],
      })
    },
    onError: (error) =>
      handleServerError(error, t('Failed to apply catalog metadata')),
  })

  const payload = statusQuery.data
  const status: BailianSyncStatus | null =
    payload?.post_create ??
    (payload?.channel_id != null ? (payload as BailianSyncStatus) : null)
  const scheduled = payload?.scheduled ?? null
  const scheduledState = (scheduled?.state ?? '').toUpperCase()
  let scheduledBadgeVariant: 'warning' | 'default' = 'warning'
  let scheduledBadgeLabel = t('Failed')
  if (scheduledState === 'PARTIAL_SUCCESS') {
    scheduledBadgeLabel = t('Partially synced')
  } else if (scheduled?.success) {
    scheduledBadgeVariant = 'default'
    scheduledBadgeLabel = t('Success')
  }

  // A finished_at timestamp alone used to report "Synced" after a failed
  // pull. The explicit business state (or failing step) is authoritative.
  const stepStates = Object.values(status?.steps ?? {}).map((s) => s.status)
  const effectiveState = (status?.state ?? '').toUpperCase()
  const failedStep =
    status?.failure_step ??
    Object.entries(status?.steps ?? {}).find(
      ([, step]) => step.status === 'FAILED' || step.status === 'failed'
    )?.[0]
  let bailianSyncLabel = t('Not synced yet')
  let bailianSyncVariant: 'secondary' | 'warning' | 'default' | 'destructive' =
    'warning'
  if (refresh.isPending || apply.isPending || statusQuery.isLoading) {
    bailianSyncLabel = t('Syncing...')
    bailianSyncVariant = 'secondary'
  } else if (
    effectiveState === 'PARTIAL_SUCCESS' ||
    stepStates.some((s) => s === 'PARTIAL_SUCCESS' || s === 'partial_success')
  ) {
    // An explicit partial outcome outranks a failed step: a successful model
    // sync with a failed price write is partial, not a total failure.
    bailianSyncLabel = t('Partially synced')
    bailianSyncVariant = 'warning'
  } else if (
    effectiveState === 'FAILED' ||
    effectiveState === 'NEEDS_REVIEW' ||
    failedStep
  ) {
    bailianSyncLabel =
      effectiveState === 'NEEDS_REVIEW'
        ? t('Pricing needs review')
        : t('Sync failed')
    bailianSyncVariant =
      effectiveState === 'NEEDS_REVIEW' ? 'warning' : 'destructive'
  } else if (effectiveState === 'RUNNING' || effectiveState === 'PENDING') {
    bailianSyncLabel =
      effectiveState === 'RUNNING' ? t('Syncing...') : t('Not synced yet')
    bailianSyncVariant = effectiveState === 'RUNNING' ? 'secondary' : 'warning'
  } else if (effectiveState === 'SUCCESS' || effectiveState === 'ACTIVE') {
    bailianSyncLabel = t('Synced')
    bailianSyncVariant = 'default'
  }
  // finished_at is deliberately never inspected: it records that the sync
  // wrote a row, not that the sync succeeded. A legacy row without an explicit
  // state stays "Not synced yet" rather than being reported as success.
  const failureReason = status?.failure_reason ?? ''
  const isAuthFailure =
    /unauthorized|authentication|forbidden|invalid api[- ]?key|http 401|http 403|no enabled api key/i.test(
      failureReason
    )
  const syncFailureDetail = isAuthFailure
    ? t('Authentication failed: {{reason}}', { reason: failureReason })
    : failureReason ||
      (failedStep
        ? t('Failed step: {{step}}', { step: failedStep })
        : undefined)

  const help = {
    actual: t(
      'Actual models are the models currently configured on this channel after merging workspace discovery and task-plugin models.'
    ),
    catalog: t(
      'Catalog models are the model entries returned by the upstream official model catalog.'
    ),
    matched: t(
      'Matched models are channel models that have an exact or alias match in the official catalog or official pricing page.'
    ),
    prices: t(
      "Channel prices are the official reference price entries found for this channel's models."
    ),
    created: t(
      'Metadata created is the number of new local model metadata records written when the catalog was applied.'
    ),
    updated: t(
      'Metadata updated is the number of existing local model metadata records refreshed when the catalog was applied.'
    ),
    records: t(
      "Pricing records are channel pricing rows written from the catalog for this channel's models."
    ),
    scheduled: t(
      'Scheduled sync shows the result of the latest scheduled upstream catalog sync.'
    ),
    scheduledModels: t(
      'Scheduled models are the upstream catalog models processed by the latest scheduled sync.'
    ),
    written: t(
      'Prices written is the number of channel price rows saved by the latest scheduled sync.'
    ),
    changes: t(
      'Price changes is the number of channel prices whose values changed in the latest scheduled sync.'
    ),
    reviews: t(
      'Reviews is the number of price changes queued for manual review by the latest scheduled sync.'
    ),
    due: t(
      'Due channels is the number of provider channels whose sync interval had elapsed.'
    ),
    coverage: t(
      'Catalog coverage is matched channel models divided by all channel models; unmatched models are absent from both the official catalog and the official pricing page.'
    ),
  }

  return (
    <div className='space-y-3 rounded-lg border p-3'>
      <div className='space-y-1'>
        <Label>{t('Alibaba Bailian')}</Label>
        <p className='text-muted-foreground text-sm'>
          {t('Build the workspace endpoint from region and workspace ID.')}
        </p>
        <div className='flex flex-wrap items-center gap-1.5 pt-1'>
          <span className='text-muted-foreground text-xs'>
            {t('Synced fields')}:
          </span>
          {[
            'Description',
            'Icon',
            'Tags',
            'Vendor',
            'Endpoints',
            'Context window',
            'Max output',
            'Knowledge cutoff',
            'Release date',
            'Input modalities',
            'Output modalities',
            'Channel prices',
          ].map((field) => (
            <Badge key={field} variant='outline' className='font-normal'>
              {t(field)}
            </Badge>
          ))}
        </div>
      </div>

      <div className='grid gap-3 sm:grid-cols-2'>
        <div className='space-y-1.5'>
          <Label htmlFor='bailian-region'>{t('Region')}</Label>
          <Select
            value={parsed.region === UNSPECIFIED_REGION ? '' : parsed.region}
            onValueChange={(value) => {
              if (value) applyWorkspace(parsed.workspace, value)
            }}
          >
            <SelectTrigger id='bailian-region' className='w-full'>
              <SelectValue placeholder={t('Select a region')} />
            </SelectTrigger>
            <SelectContent>
              {regions.map((region) => (
                <SelectItem key={region.region} value={region.region}>
                  {t(region.region)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className='space-y-1.5'>
          <Label htmlFor='bailian-workspace'>{t('Workspace ID')}</Label>
          <Input
            key={parsed.workspace}
            id='bailian-workspace'
            mono
            defaultValue={parsed.workspace}
            placeholder='ws-xxxxxxxxxxxx'
            onBlur={(event) =>
              applyWorkspace(event.target.value, parsed.region)
            }
          />
        </div>
      </div>

      {props.channelId != null && (
        <div className='space-y-2 border-t pt-3'>
          <div className='flex flex-wrap items-center gap-2'>
            <Button
              type='button'
              size='sm'
              variant='outline'
              onClick={() => refresh.mutate()}
              disabled={refresh.isPending || props.channelId == null}
            >
              <RefreshCw
                className={cn('size-4', refresh.isPending && 'animate-spin')}
              />
              {t('Sync channel catalog')}
            </Button>
            <Button
              type='button'
              size='sm'
              variant='outline'
              onClick={() => apply.mutate()}
              disabled={apply.isPending || props.channelId == null}
            >
              <Sparkles className='size-4' />
              {t('Apply catalog metadata')}
            </Button>
            <Badge variant={bailianSyncVariant} role='status'>
              {bailianSyncLabel}
            </Badge>
          </div>
          {syncFailureDetail ? (
            <p className='text-destructive text-sm' role='alert'>
              {syncFailureDetail}
            </p>
          ) : null}
          {props.channelId == null ? (
            <p className='text-muted-foreground text-sm'>
              {t(
                'Prices are read from the official catalog before the real channel is created.'
              )}
            </p>
          ) : null}
          <div className='text-muted-foreground grid grid-cols-2 gap-x-4 gap-y-1 text-sm sm:grid-cols-3'>
            <StatItem
              label={t('Actual models')}
              value={status?.actual_models ?? 0}
              help={help.actual}
            />
            <StatItem
              label={t('Catalog models')}
              value={status?.catalog_models ?? 0}
              help={help.catalog}
            />
            <StatItem
              label={t('Matched models')}
              value={status?.matched_models ?? 0}
              help={help.matched}
            />
            <StatItem
              label={t('Channel prices')}
              value={status?.reference_prices ?? 0}
              help={help.prices}
            />
            <StatItem
              label={t('Metadata created')}
              value={status?.metadata_created ?? 0}
              help={help.created}
            />
            <StatItem
              label={t('Metadata updated')}
              value={status?.metadata_updated ?? 0}
              help={help.updated}
            />
            <StatItem
              label={t('Pricing records')}
              value={status?.pricing_records ?? 0}
              help={help.records}
            />
          </div>
          {scheduled ? (
            <div className='text-muted-foreground grid grid-cols-2 gap-x-4 gap-y-1 border-t pt-2 text-sm sm:grid-cols-3'>
              <StatItem
                label={t('Scheduled sync')}
                value={
                  <Badge variant={scheduledBadgeVariant}>
                    {scheduledBadgeLabel}
                  </Badge>
                }
                help={help.scheduled}
              />
              <StatItem
                label={t('Models')}
                value={scheduled.models}
                help={help.scheduledModels}
              />
              <StatItem
                label={t('Prices written')}
                value={scheduled.written}
                help={help.written}
              />
              <StatItem
                label={t('Price changes')}
                value={scheduled.changes}
                help={help.changes}
              />
              <StatItem
                label={t('Reviews')}
                value={scheduled.reviews}
                help={help.reviews}
              />
              <StatItem
                label={t('Due channels')}
                value={scheduled.due_channels}
                help={help.due}
              />
            </div>
          ) : null}

          {coverageQuery.data ? (
            <div className='space-y-1.5 border-t pt-2'>
              <div className='flex flex-wrap items-center gap-2 text-sm'>
                <StatItem
                  label={t('Catalog coverage')}
                  value={
                    <>
                      <Badge variant='outline'>
                        {coverageQuery.data.matched} /{' '}
                        {coverageQuery.data.channel_models}
                      </Badge>
                      {coverageQuery.data.unmatched > 0 ? (
                        <Badge variant='warning'>
                          {t('{{count}} unmatched', {
                            count: coverageQuery.data.unmatched,
                          })}
                        </Badge>
                      ) : null}
                    </>
                  }
                  help={help.coverage}
                />
              </div>
              {coverageQuery.data.unmatched > 0 ? (
                <ul className='text-muted-foreground space-y-0.5 text-sm'>
                  {coverageQuery.data.models
                    .filter(
                      (item) =>
                        !item.in_catalog && !item.priced_by_official_page
                    )
                    .slice(0, 8)
                    .map((item) => (
                      <li key={item.model_name}>
                        {item.model_name} · {t(item.action)}
                      </li>
                    ))}
                </ul>
              ) : null}
            </div>
          ) : null}
        </div>
      )}
    </div>
  )
}
