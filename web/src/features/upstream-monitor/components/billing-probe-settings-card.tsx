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
import { useQuery } from '@tanstack/react-query'
import { type FormEvent, useCallback, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { FormItem } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { handleServerError } from '@/lib/handle-server-error'
import { isMaskedSecret, maskSecret } from '@/lib/secret'

import {
  SettingsForm,
  SettingsFormGrid,
  SettingsFormGridItem,
} from '../../system-settings/components/settings-form-layout'
import { SettingsSection } from '../../system-settings/components/settings-section'
import { VerifiedSecretInput } from '../../system-settings/components/verified-secret-input'
import { useSystemOptions } from '../../system-settings/hooks/use-system-options'
import { SystemSecretDisclosureProvider } from '../../system-settings/hooks/use-system-secret-disclosure'
import { useUpdateOption } from '../../system-settings/hooks/use-update-option'
import { fetchUpstreamMonitorChannels } from '../../upstream-monitor/api'
import {
  BILLING_PROBE_SAVE_MUTATION_KEY,
  BILLING_PROBE_SETTINGS_FORM_ID,
  billingProbeChannelTokenKey,
  upstreamMonitorQueryKeys,
} from '../../upstream-monitor/lib/upstream-monitor-actions'

const ENABLED_OPTION = 'monitor_setting.billing_probe_enabled'
const BASE_URL_OPTION = 'monitor_setting.billing_probe_base_url'
const CHANNEL_TOKEN_PREFIX = 'monitor_setting.billing_probe_token.'

/**
 * BillingProbeSettingsCard configures the optional "through Uter" leg of
 * billing reconciliation. The global probe token has been removed: every
 * channel carries its own operator-configured token, which is the ONLY token
 * used for that channel's monitor runs. Stored tokens follow the same
 * verified-secret contract as every other secret option: GetOptions returns a
 * mask, the field displays that mask after load/save, the eye button reveals
 * it only after step-up verification, and resubmitting an unchanged mask is
 * treated as "not modified".
 */
export function BillingProbeSettingsCard() {
  return (
    <SystemSecretDisclosureProvider>
      <BillingProbeSettingsCardForm />
    </SystemSecretDisclosureProvider>
  )
}

function BillingProbeSettingsCardForm() {
  const { t } = useTranslation()
  const optionsQuery = useSystemOptions()
  const updateOption = useUpdateOption(BILLING_PROBE_SAVE_MUTATION_KEY)
  const [baseURL, setBaseURL] = useState<string | null>(null)
  const [pendingEnabled, setPendingEnabled] = useState<boolean | null>(null)
  // 每个渠道一份草稿值：初始为服务端掩码，编辑态不被异步 refetch 覆盖。
  const [tokenDrafts, setTokenDrafts] = useState<Record<number, string>>({})
  const [syncedTokenSnapshot, setSyncedTokenSnapshot] = useState<string | null>(
    null
  )

  const options = useMemo(
    () => optionsQuery.data?.data ?? [],
    [optionsQuery.data?.data]
  )
  const storedBaseURL =
    options.find((o) => o.key === BASE_URL_OPTION)?.value ?? ''
  const storedEnabled = options.find((o) => o.key === ENABLED_OPTION)?.value
  const serverEnabled = storedEnabled === 'true' || storedEnabled === '1'
  const effectiveEnabled = pendingEnabled ?? serverEnabled
  // 普通文本字段走「加载后回显、编辑态不覆盖」的同一契约；null 表示尚未接
  // 收服务端值，避免异步 refetch 覆盖操作员正在输入的内容。
  const effectiveBaseURL = baseURL ?? storedBaseURL

  // 渠道列表只提供选择与展示名；明文探针密钥始终留在服务端。
  const channelsQuery = useQuery({
    queryKey: upstreamMonitorQueryKeys.channels(),
    queryFn: fetchUpstreamMonitorChannels,
    meta: { errorToast: false },
  })
  // 稳定引用：下面几个 useMemo/useCallback 都依赖它，直接 `?? []` 会在每次
  // 渲染新建数组，导致快照与提交回调无条件重建（react-hooks/exhaustive-deps）。
  const channels = useMemo(() => channelsQuery.data ?? [], [channelsQuery.data])

  // 渠道 ID → 服务端已保存的掩码。没有配置过的渠道不在 Map 里。
  const serverTokenMap = useMemo(() => {
    const map = new Map<number, string>()
    for (const option of options) {
      if (!option.key.startsWith(CHANNEL_TOKEN_PREFIX)) continue
      const channelID = Number(option.key.slice(CHANNEL_TOKEN_PREFIX.length))
      if (!Number.isInteger(channelID) || channelID <= 0) continue
      map.set(channelID, option.value)
    }
    return map
  }, [options])

  // 渠道列表 + 服务端值构成同步快照：Uter 新增/停用渠道时 channels 变化，
  // 这里随之重建草稿，做到「渠道增删，这里同步增删」。refetch 到相同值时
  // 快照不变，不会覆盖操作员正在输入的新密钥。
  const tokenSnapshot = useMemo(
    () =>
      channels
        .map(
          (channel) => `${channel.id}:${serverTokenMap.get(channel.id) ?? ''}`
        )
        .join('|'),
    [channels, serverTokenMap]
  )
  if (optionsQuery.isSuccess && syncedTokenSnapshot !== tokenSnapshot) {
    setSyncedTokenSnapshot(tokenSnapshot)
    setTokenDrafts(
      Object.fromEntries(
        channels.map((channel) => [
          channel.id,
          serverTokenMap.get(channel.id) ?? '',
        ])
      )
    )
  }

  const onSubmit = useCallback(
    async (event: FormEvent) => {
      event.preventDefault()
      try {
        // 每个渠道一份独立 option。遍历全部渠道：只有真正改过、且不是
        // 掩码的值才提交；留空表示保留已保存令牌（删除走「移除」按钮）。
        for (const channel of channels) {
          const key = billingProbeChannelTokenKey(channel.id)
          if (!key) continue
          const stored = serverTokenMap.get(channel.id) ?? ''
          const draft = (tokenDrafts[channel.id] ?? '').trim()
          if (draft === stored) continue
          if (draft !== '' && !isMaskedSecret(draft)) {
            await updateOption.mutateAsync({ key, value: draft })
            setTokenDrafts((prev) => ({
              ...prev,
              [channel.id]: maskSecret(draft),
            }))
          }
        }
        if (pendingEnabled !== null && pendingEnabled !== serverEnabled) {
          await updateOption.mutateAsync({
            key: ENABLED_OPTION,
            value: pendingEnabled ? 'true' : 'false',
          })
        }
        const enteredBaseURL = effectiveBaseURL.trim()
        if (enteredBaseURL !== storedBaseURL.trim()) {
          await updateOption.mutateAsync({
            key: BASE_URL_OPTION,
            value: enteredBaseURL,
          })
        }
        setBaseURL(enteredBaseURL)
        setPendingEnabled(null)
        toast.success(t('Billing probe settings saved'))
      } catch (error) {
        handleServerError(error, t('Failed to save billing probe settings'))
      }
    },
    [
      channels,
      effectiveBaseURL,
      pendingEnabled,
      serverEnabled,
      serverTokenMap,
      storedBaseURL,
      t,
      tokenDrafts,
      updateOption,
    ]
  )

  const removeChannelToken = useCallback(
    async (channelID: number) => {
      const key = billingProbeChannelTokenKey(channelID)
      if (!key) return
      try {
        // 空值等价于删除该渠道的专属令牌；该渠道的全链对账随即 fail-closed。
        await updateOption.mutateAsync({ key, value: '' })
        setTokenDrafts((prev) => ({ ...prev, [channelID]: '' }))
        toast.success(t('Billing probe settings saved'))
      } catch (error) {
        handleServerError(error, t('Failed to save billing probe settings'))
      }
    },
    [t, updateOption]
  )

  return (
    <SettingsSection title={t('Billing probe settings')}>
      <SettingsForm id={BILLING_PROBE_SETTINGS_FORM_ID} onSubmit={onSubmit}>
        <SettingsFormGrid>
          <p className='text-muted-foreground text-sm'>
            {t(
              'Configure a probe token for each channel to verify actual deductions against upstream usage. Each probe run makes one small real request. Runs use only the token configured for that channel.'
            )}
          </p>

          <SettingsFormGridItem span='full'>
            <FormItem>
              <Label tier='field'>{t('Channel probe token')}</Label>
              <div className='space-y-3'>
                {channels.length > 0 ? (
                  channels.map((channel) => {
                    const inputID = `billing-probe-token-${channel.id}`
                    const stored = serverTokenMap.get(channel.id) ?? ''
                    return (
                      <div key={channel.id} className='space-y-1.5'>
                        <Label htmlFor={inputID} tier='row'>
                          {channel.name}
                        </Label>
                        <div className='flex items-center gap-2'>
                          <VerifiedSecretInput
                            optionKey={billingProbeChannelTokenKey(channel.id)}
                            id={inputID}
                            className='min-w-0 flex-1'
                            value={tokenDrafts[channel.id] ?? ''}
                            onChange={(value) =>
                              setTokenDrafts((prev) => ({
                                ...prev,
                                [channel.id]: value,
                              }))
                            }
                            placeholder={t('Leave empty to keep stored token')}
                            disabled={updateOption.isPending}
                            mono
                          />
                          {stored !== '' && (
                            <Button
                              type='button'
                              variant='ghost'
                              className='text-sm'
                              disabled={updateOption.isPending}
                              onClick={() =>
                                void removeChannelToken(channel.id)
                              }
                            >
                              {t('Remove')}
                            </Button>
                          )}
                        </div>
                      </div>
                    )
                  })
                ) : (
                  <p className='text-muted-foreground text-sm'>
                    {t('No channels available')}
                  </p>
                )}
              </div>
              <p className='text-muted-foreground text-sm'>
                {t(
                  'Each channel uses its own probe token during monitor runs. Channels without a token skip the billing leg.'
                )}
              </p>
            </FormItem>
          </SettingsFormGridItem>

          <SettingsFormGridItem span='full'>
            <FormItem>
              <Label htmlFor='billing-probe-base-url' tier='field'>
                {t('Probe gateway address')}
              </Label>
              <Input
                id='billing-probe-base-url'
                value={effectiveBaseURL}
                onChange={(event) => setBaseURL(event.target.value)}
                placeholder={t('https://uter.ai,http://localhost:3000')}
                disabled={updateOption.isPending}
                mono
              />
              {/* 用户约定：此说明与卡片内其它说明一致用 14px（text-sm）。 */}
              <p className='text-muted-foreground text-sm'>
                {t(
                  'Comma-separated candidates are tried in order, e.g. https://uter.ai,http://localhost:3000'
                )}
              </p>
            </FormItem>
          </SettingsFormGridItem>

          <SettingsFormGridItem span='full'>
            <FormItem className='flex items-center justify-between'>
              <Label htmlFor='billing-probe-enabled' tier='field'>
                {t('Enable full-chain reconciliation')}
              </Label>
              <Switch
                id='billing-probe-enabled'
                checked={effectiveEnabled}
                onCheckedChange={(checked) => setPendingEnabled(checked)}
              />
            </FormItem>
          </SettingsFormGridItem>
        </SettingsFormGrid>
      </SettingsForm>
    </SettingsSection>
  )
}
