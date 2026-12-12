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
import { useEffect, useRef, useState } from 'react'
import type { Control } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { RefreshCw, Save } from '@/components/ui/hugeicon-adapter'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { handleServerError } from '@/lib/handle-server-error'

import {
  getChannelPricingSchedule,
  getChannelPricingSyncSummary,
  runChannelPricingUpdateNow,
  setChannelPricingSchedule,
  type ChannelPricingSchedule,
} from '../api'
import type { ChannelFormValues } from '../lib/channel-form'
import {
  DEFAULT_CHANNEL_SYNC_INTERVAL_MINUTES,
  DEFAULT_OFFICIAL_SYNC_INTERVAL_MINUTES,
  defaultScheduleForType,
} from '../lib/channel-pricing-schedule-defaults'
import { actualChannelPriceChanges } from '../lib/channel-pricing-sync-summary'

// A channel that never saved a cadence is read back as a zero-value struct
// (basis/mode "", value 0). Treat the whole object as unset so those fields
// cannot overwrite the valid defaults and break server-side validation.
// Partially filled legacy data keeps explicit values and drops empty ones.
function resolveSchedule(
  saved: ChannelPricingSchedule | undefined,
  channelType: number | null | undefined
) {
  const loaded = defaultScheduleForType(channelType)
  if (saved) {
    const unset =
      !String(saved.basis ?? '').trim() && !String(saved.mode ?? '').trim()
    if (!unset) {
      for (const [key, value] of Object.entries(saved)) {
        if (value === '' || value === null || value === undefined) continue
        Object.assign(loaded, { [key]: value })
      }
    }
  }
  return {
    schedule: loaded,
    officialInterval: String(loaded.official_sync_interval_minutes),
    channelInterval: String(loaded.channel_sync_interval_minutes),
    detectionInterval: String(loaded.detection_interval_minutes ?? 0),
  }
}

const MAX_CHANNEL_PRICING_INTERVAL_MINUTES = 365 * 24 * 60

function formatSyncTime(unixSeconds: number): string {
  if (!unixSeconds || unixSeconds <= 0) return ''
  return new Date(unixSeconds * 1000).toLocaleString()
}

function intervalValid(text: string): boolean {
  const trimmed = text.trim()
  // Only plain decimal integers are accepted. Number("1e3") and
  // Number("+5") would pass a numeric-only check but are not valid cadences.
  if (!/^\d+$/.test(trimmed)) return false
  const value = Number(trimmed)
  return (
    Number.isSafeInteger(value) &&
    value >= 0 &&
    value <= MAX_CHANNEL_PRICING_INTERVAL_MINUTES
  )
}

// Unknown/legacy values keep the safe manual boundary.
function modelListMode(
  mode: ChannelPricingSchedule['model_list_mode'] | undefined
): 'manual' | 'upstream' | 'review' {
  return mode === 'upstream' || mode === 'review' ? mode : 'manual'
}

type ChannelPricingScheduleSectionProps = {
  channelId: number | null
  /** Kept for callers that share the pricing step; sync cadence has no host dependency. */
  baseUrl?: string
  /** False renders nothing (create wizard renders it in the Automatic updates step). */
  show?: boolean
  /** Channel type drives the default model-list mode (Uter-owned channels mirror upstream). */
  channelType?: number | null
  /**
   * Local-only mode: the cadence is editable but never written here. The
   * parent commits the snapshot when the operator saves the channel. Used by
   * both the create wizard (no channel row yet) and the edit drawer (strict
   * "write only on Update").
   */
  deferSave?: boolean
  /** Reports the current cadence so the parent can commit it on save. */
  onScheduleSnapshot?: (schedule: ChannelPricingSchedule) => void
  /** Form control for the ignored-model list stored in channel settings. */
  control?: Control<ChannelFormValues>
  sensitiveLocked?: boolean
  /** Detection status from channel settings, merged into one status panel. */
  lastCheckTime?: number
  detectedModels?: string[]
}

// The schedule only refreshes upstream catalog and official/channel price
// data. Sale prices are owned by the pricing step and are never re-derived
// or overwritten here.
export function ChannelPricingScheduleSection(
  props: ChannelPricingScheduleSectionProps
) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()

  const scheduleQuery = useQuery({
    queryKey: ['channel-setting-channel-pricing-schedule', props.channelId],
    queryFn: () => getChannelPricingSchedule(props.channelId ?? 0),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })

  const syncSummaryQuery = useQuery({
    queryKey: ['channel-setting-channel-pricing-sync-summary', props.channelId],
    queryFn: () => getChannelPricingSyncSummary(props.channelId ?? 0),
    enabled: props.channelId != null,
    retry: false,
    meta: { errorToast: false },
  })

  const initial = resolveSchedule(
    scheduleQuery.data?.schedule,
    props.channelType
  )
  const [schedule, setSchedule] = useState<ChannelPricingSchedule>(
    initial.schedule
  )
  const [officialInterval, setOfficialInterval] = useState(
    initial.officialInterval
  )
  const [channelInterval, setChannelInterval] = useState(
    initial.channelInterval
  )
  const [detectionInterval, setDetectionInterval] = useState(
    initial.detectionInterval
  )
  const [prevScheduleData, setPrevScheduleData] = useState(scheduleQuery.data)
  // 服务端查询可能在操作员已经改了开关/下拉/间隔之后才返回（或 refetch 回来）。
  // 无守卫地 setSchedule 会把「跟手动选择保持一致」等选择打回服务端旧值，
  // 即用户看到的「手动选了却不回显」。任何本地交互都置位； adoption 只在
  // 无本地编辑时发生。切换渠道时重置，避免把上一个渠道的编辑状态带过来。
  const [userEdited, setUserEdited] = useState(false)
  const [lastChannelId, setLastChannelId] = useState(props.channelId)
  if (lastChannelId !== props.channelId) {
    setLastChannelId(props.channelId)
    setUserEdited(false)
  }

  // Adopt freshly loaded server values without resetting local edits on every
  // re-render.
  if (prevScheduleData !== scheduleQuery.data) {
    setPrevScheduleData(scheduleQuery.data)
    if (!userEdited) {
      const next = resolveSchedule(
        scheduleQuery.data?.schedule,
        props.channelType
      )
      setSchedule(next.schedule)
      setOfficialInterval(next.officialInterval)
      setChannelInterval(next.channelInterval)
      setDetectionInterval(next.detectionInterval)
    }
  }

  // A schedule can be prepared before the channel row exists (create wizard)
  // and must not be written before the operator saves (edit drawer). Both
  // cases keep the controls editable and report the value to the parent.
  const localOnly = props.channelId == null || props.deferSave === true
  const schedulePayload: ChannelPricingSchedule = {
    ...schedule,
    official_sync_interval_minutes: Number(officialInterval),
    channel_sync_interval_minutes: Number(channelInterval),
    detection_interval_minutes: Number(detectionInterval),
    interval_minutes: 5,
  }
  const snapshotRef = useRef(props.onScheduleSnapshot)
  const payloadRef = useRef(schedulePayload)
  useEffect(() => {
    snapshotRef.current = props.onScheduleSnapshot
    payloadRef.current = schedulePayload
  })
  const scheduleSignature = JSON.stringify(schedulePayload)
  useEffect(() => {
    if (!localOnly) return
    snapshotRef.current?.(payloadRef.current)
  }, [localOnly, scheduleSignature])

  const saveSchedule = useMutation({
    mutationFn: () => {
      if (localOnly) return Promise.resolve(null)
      return setChannelPricingSchedule(props.channelId ?? 0, schedulePayload)
    },
    onSuccess: () => {
      if (localOnly) {
        toast.success(
          t('Cadence staged; it is saved when you save the channel')
        )
        return
      }
      toast.success(t('Automatic update cadence saved'))
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-pricing-schedule', props.channelId],
      })
    },
    onError: (error) =>
      handleServerError(
        error,
        t('Failed to save the automatic update cadence')
      ),
  })

  const runNow = useMutation({
    mutationFn: () => {
      if (props.channelId == null) {
        return Promise.reject(
          new Error(t('Save the channel before running an update'))
        )
      }
      return runChannelPricingUpdateNow(props.channelId)
    },
    onSuccess: () => {
      toast.success(t('Automatic update completed'))
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-pricing-schedule', props.channelId],
      })
      void queryClient.invalidateQueries({
        queryKey: ['channel-setting-channel-model-pricing', props.channelId],
      })
      void queryClient.invalidateQueries({
        queryKey: [
          'channel-setting-channel-pricing-sync-summary',
          props.channelId,
        ],
      })
      // 自动更新会重写售价，定价页的卡片与折扣角标都来自 ['pricing']。
      // 不刷新它，运营点完「立即更新」回到定价页看到的仍是旧价格与旧角标。
      void queryClient.invalidateQueries({ queryKey: ['pricing'] })
    },
    onError: (error) =>
      handleServerError(error, t('Failed to run automatic update')),
  })

  if (props.show === false) {
    return null
  }

  const visiblePriceChanges = actualChannelPriceChanges(
    syncSummaryQuery.data?.price_changes
  )

  const disabled = false
  // 立即更新只要求渠道已落库：编辑向导对已保存渠道也传 deferSave（节奏随
  // 渠道一起保存），此前把它等价于「本地未保存」，导致已保存渠道在向导里
  // 永远点不了「立即更新」，而提示却写着「保存后请运行一次更新」——没有
  // 任何可达入口。节奏本身仍按 deferSave 走渠道保存，运行使用已保存配置。
  const canRunNow = props.channelId != null
  const valid =
    intervalValid(officialInterval) &&
    intervalValid(channelInterval) &&
    intervalValid(detectionInterval)

  const currentMode = modelListMode(schedule.model_list_mode)
  let strategyDescriptionKey: string
  if (currentMode === 'upstream') {
    strategyDescriptionKey =
      'Add and remove models together with the upstream catalogue.'
  } else if (currentMode === 'review') {
    strategyDescriptionKey =
      'Only detect upstream model changes and stage them for review; never change the model list automatically.'
  } else {
    strategyDescriptionKey =
      'Never add upstream models outside your selection; remove selected models that upstream no longer offers.'
  }

  return (
    <section
      className='space-y-4 rounded-lg border p-4'
      data-channel-form-stack='upstream-sync'
    >
      <div>
        <Label>{t('Model detection vs. price sync')}</Label>
        <p className='text-muted-foreground text-sm'>
          {t(
            'Upstream model detection is the single owner of the channel model list: it adds new models and reports removals. The pricing schedule below only refreshes official and channel prices and re-applies the pricing rule. Newly added models are priced on the next price sync.'
          )}
        </p>
      </div>

      {/* 保存过的节奏加载失败时必须可见：静默回落到默认值后直接保存会把
          运营配置打回出厂值（瞬时网络/后端重启即可触发）。 */}
      {props.channelId != null && scheduleQuery.isError && (
        <div className='border-destructive/40 bg-destructive-subtle text-destructive flex items-center justify-between gap-3 rounded-lg border px-3 py-2 text-sm'>
          <span>
            {t(
              'Could not load the saved update cadence. The form below shows defaults; saving now would overwrite them.'
            )}
          </span>
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={() => void scheduleQuery.refetch()}
          >
            {t('Retry')}
          </Button>
        </div>
      )}
      {props.channelId != null && syncSummaryQuery.isError && (
        <div className='border-destructive/40 bg-destructive-subtle text-destructive flex items-center justify-between gap-3 rounded-lg border px-3 py-2 text-sm'>
          <span>
            {t(
              'Could not load the sync summary. The panel below may be empty.'
            )}
          </span>
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={() => void syncSummaryQuery.refetch()}
          >
            {t('Retry')}
          </Button>
        </div>
      )}

      <div className='flex items-start gap-3'>
        <Switch
          checked={schedule.enabled}
          disabled={disabled}
          onCheckedChange={(checked) => {
            setUserEdited(true)
            setSchedule((current) => ({ ...current, enabled: checked }))
          }}
        />
        <div className='space-y-0.5'>
          <Label>{t('Enabled')}</Label>
          <p className='text-muted-foreground text-sm'>
            {t('Refresh upstream data automatically.')}
          </p>
        </div>
      </div>

      <fieldset
        disabled={!schedule.enabled || disabled}
        className='space-y-4 disabled:opacity-60'
      >
        <div className='space-y-1.5'>
          <Label htmlFor='schedule-sync-strategy'>{t('Sync strategy')}</Label>
          <Select
            value={currentMode}
            onValueChange={(value) => {
              setUserEdited(true)
              setSchedule((current) => ({
                ...current,
                model_list_mode:
                  value as ChannelPricingSchedule['model_list_mode'],
              }))
            }}
          >
            <SelectTrigger id='schedule-sync-strategy' className='w-full'>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value='manual'>
                {t('Keep manually selected models')}
              </SelectItem>
              <SelectItem value='upstream'>
                {t('Keep in sync with upstream')}
              </SelectItem>
              <SelectItem value='review'>
                {t('Detect only, apply later')}
              </SelectItem>
            </SelectContent>
          </Select>
          <p className='text-muted-foreground text-sm'>
            {t(strategyDescriptionKey)}
          </p>
        </div>

        <div className='space-y-1.5 sm:max-w-xs'>
          <Label htmlFor='schedule-detection-interval'>
            {t('Detection interval (minutes)')}
          </Label>
          <Input
            id='schedule-detection-interval'
            inputMode='numeric'
            value={detectionInterval}
            onChange={(event) => {
              setUserEdited(true)
              setDetectionInterval(event.target.value)
            }}
            placeholder='0'
          />
          <p className='text-muted-foreground text-sm'>
            {t('0 follows the global detection interval.')}
          </p>
          {!intervalValid(detectionInterval) && (
            <p className='text-destructive text-sm'>
              {t('Enter a whole number between 0 and 525600 (one year).')}
            </p>
          )}
        </div>

        <details className='space-y-3 border-t pt-3'>
          <summary className='cursor-pointer text-sm font-medium'>
            {t('Advanced options')}
          </summary>
          <div className='grid gap-3 sm:grid-cols-2'>
            <div className='space-y-1.5'>
              <Label htmlFor='schedule-official-interval'>
                {t('Official price interval (minutes)')}
              </Label>
              <Input
                id='schedule-official-interval'
                inputMode='numeric'
                value={officialInterval}
                onChange={(event) => {
                  setUserEdited(true)
                  setOfficialInterval(event.target.value)
                }}
                placeholder={String(DEFAULT_OFFICIAL_SYNC_INTERVAL_MINUTES)}
              />
              {!intervalValid(officialInterval) && (
                <p className='text-destructive text-sm'>
                  {t('Enter a whole number between 0 and 525600 (one year).')}
                </p>
              )}
            </div>
            <div className='space-y-1.5'>
              <Label htmlFor='schedule-channel-interval'>
                {t('Channel price interval (minutes)')}
              </Label>
              <Input
                id='schedule-channel-interval'
                inputMode='numeric'
                value={channelInterval}
                onChange={(event) => {
                  setUserEdited(true)
                  setChannelInterval(event.target.value)
                }}
                placeholder={String(DEFAULT_CHANNEL_SYNC_INTERVAL_MINUTES)}
              />
              {!intervalValid(channelInterval) && (
                <p className='text-destructive text-sm'>
                  {t('Enter a whole number between 0 and 525600 (one year).')}
                </p>
              )}
            </div>
          </div>
          {props.control ? (
            <FormField
              control={props.control}
              name='upstream_model_update_ignored_models'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Ignored upstream models')}</FormLabel>
                  <FormControl>
                    <Input
                      {...field}
                      disabled={props.sensitiveLocked}
                      placeholder={t(
                        'e.g., gpt-4.1-nano,regex:^claude-.*$,regex:^sora-.*$'
                      )}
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
          ) : null}
        </details>
      </fieldset>

      <div className='flex flex-wrap items-center gap-2'>
        <Button
          type='button'
          size='sm'
          variant='outline'
          disabled={!valid || saveSchedule.isPending}
          onClick={() => saveSchedule.mutate()}
        >
          <Save className='size-4' />
          {localOnly ? t('Stage cadence') : t('Save schedule')}
        </Button>
        <Button
          type='button'
          size='sm'
          variant='outline'
          disabled={!canRunNow || runNow.isPending}
          onClick={() => runNow.mutate()}
          title={
            canRunNow
              ? undefined
              : t('Save the channel before running an update')
          }
        >
          <RefreshCw
            className={runNow.isPending ? 'size-4 animate-spin' : 'size-4'}
          />
          {runNow.isPending ? t('Updating...') : t('Update now')}
        </Button>
        {!canRunNow ? (
          <p className='text-muted-foreground w-full text-sm'>
            {t(
              'The cadence is saved with the channel. Run an update after saving.'
            )}
          </p>
        ) : null}
      </div>

      <div className='space-y-2 border-t pt-3'>
        <p className='text-sm font-medium'>{t('Last sync')}</p>
        <div className='text-muted-foreground space-y-1 text-sm'>
          <p>
            {t('Sync time')}:{' '}
            {formatSyncTime(syncSummaryQuery.data?.last_sync_at ?? 0) ||
              t('No sync records yet')}
          </p>
          <p>
            {t('Last check time')}:{' '}
            {formatSyncTime(props.lastCheckTime ?? 0) || t('No records')}
          </p>
          <p>
            {t('Last detected addable models')}:{' '}
            {(props.detectedModels ?? []).length > 0
              ? (props.detectedModels ?? []).join(', ')
              : t('None')}
          </p>
          {syncSummaryQuery.data?.pricing_version ? (
            <p>
              {t('Pricing version')}: {syncSummaryQuery.data.pricing_version}
            </p>
          ) : null}
          <p>
            {t('Models added')}:{' '}
            {(syncSummaryQuery.data?.model_added ?? []).length > 0
              ? (syncSummaryQuery.data?.model_added ?? []).join(', ')
              : t('No records')}
          </p>
          <p>
            {t('Models removed')}:{' '}
            {(syncSummaryQuery.data?.model_removed ?? []).length > 0
              ? (syncSummaryQuery.data?.model_removed ?? []).join(', ')
              : t('No records')}
          </p>
          {visiblePriceChanges.length > 0 ? (
            <ul className='max-h-40 space-y-0.5 overflow-y-auto'>
              {visiblePriceChanges.map((change) => (
                <li key={JSON.stringify(change)}>
                  {change.model_name}: {change.old_input_usd ?? '—'} →{' '}
                  {change.new_input_usd ?? '—'} {t('USD / Mtok')}
                  {change.old_output_usd != null ||
                  change.new_output_usd != null
                    ? ` · ${t('Output')}: ${change.old_output_usd ?? '—'} → ${change.new_output_usd ?? '—'}`
                    : ''}
                </li>
              ))}
            </ul>
          ) : (
            <p>{t('Price changes: none')}</p>
          )}
        </div>
      </div>
    </section>
  )
}
