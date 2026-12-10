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
import { useMutation } from '@tanstack/react-query'
import {
  ChevronDown,
  Eye,
  Globe2,
  RefreshCw,
  Save,
  Sparkles,
} from '@/components/ui/hugeicon-adapter'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import {
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { handleServerError } from '@/lib/handle-server-error'

import {
  fetchChannelUpstreamConsoleCatalog,
  type UpstreamConsoleCatalog,
} from '../api'
import type { ChannelFormValues } from '../lib'

/**
 * 已存控制台密码的展示掩码。固定长度，不泄露真实密码长度；只作为输入框的
 * 展示值，绝不进入表单状态或提交载荷（否则会覆盖后端的真实密码）。
 */
export const STORED_PASSWORD_MASK = '••••••••'

type Props = {
  form: import('react-hook-form').UseFormReturn<ChannelFormValues>
  channelId: number | null
  sensitiveLocked: boolean
  // Models discovered by the PRIMARY API Key + base_url path, used to
  // cross-check the secondary console result.
  primaryModels: string[]
  // Create-wizard save step: persists console credentials on the draft row so
  // later steps can log into the upstream channel. Absent in read-only usage.
  onSaveCredentials?: () => Promise<void> | void
  savingCredentials?: boolean
  /** 后端已存密码标记：用星号占位展示，绝不回填真实密码。 */
  hasStoredPassword?: boolean
  /**
   * 点密码框的眼睛时才揭示明文。创建态从系统设置经二次验证取回；
   * 编辑态渠道密码只写不读，后端不提供揭示入口，此时不传该 prop。
   * 返回 null 表示用户取消或验证失败，调用方保持掩码展示。
   */
  onRevealPassword?: () => Promise<string | null>
  /** 托管渠道从系统设置自动填入控制台地址 / 用户名 / 密码的入口。 */
  onAutoFill?: () => Promise<void> | void
  autoFilling?: boolean
  /** 非托管渠道不展示自动获取按钮。 */
  showAutoFill?: boolean
}

/**
 * Secondary console-login credentials. This never replaces the primary
 * API Key + base_url discovery; it only CROSS-CHECKS model and price data.
 * When no credentials are configured or login fails, the API Key path stays
 * the single source of truth (backend returns fallback_primary=true).
 */
export function ChannelConsoleCredentialsSection(props: Props) {
  const { t } = useTranslation()
  const [showPassword, setShowPassword] = useState(false)
  // 用户聚焦密码框并准备输入新密码时进入编辑态；此时展示值让位给真实输入。
  const [passwordEditing, setPasswordEditing] = useState(false)
  const [showPrices, setShowPrices] = useState(false)
  const [catalog, setCatalog] = useState<UpstreamConsoleCatalog | null>(null)
  // null 表示「跟随配置状态」：已配置控制台登录时展开，否则收起。
  // 一旦操作员手动开合就固定为他的选择，避免异步加载的表单值把它顶回去。
  const [consoleOpen, setConsoleOpen] = useState<boolean | null>(null)

  const crossCheck = useMutation({
    mutationFn: () => {
      if (!props.channelId) {
        throw new Error(t('Save the channel before cross-checking'))
      }
      return fetchChannelUpstreamConsoleCatalog(props.channelId)
    },
    onSuccess: (data) => setCatalog(data),
    onError: (error) => handleServerError(error, t('Cross-check failed')),
  })

  const configured = Boolean(
    props.form.watch('console_login_url')?.trim() &&
    props.form.watch('console_username')?.trim()
  )

  const normalize = (value: string) => value.trim().toLowerCase()
  const primarySet = new Set(props.primaryModels.map(normalize))
  const consoleSet = new Set((catalog?.models ?? []).map(normalize))
  const shared = [...consoleSet].filter((model) => primarySet.has(model)).length
  const consoleOnly = [...consoleSet].filter(
    (model) => !primarySet.has(model)
  ).length
  const primaryOnly = [...primarySet].filter(
    (model) => !consoleSet.has(model)
  ).length

  return (
    <div className='border-border/60 bg-muted/10 rounded-lg border p-4'>
      {/* 控制台登录是可选辅助源。默认收起，让主流程（API 地址 + 密钥）
          在连接步骤首屏即可见；已配置控制台登录时默认展开，避免藏起既有配置。 */}
      <Collapsible
        open={consoleOpen ?? configured}
        onOpenChange={(open) => setConsoleOpen(open)}
      >
        <CollapsibleTrigger
          aria-label={t('Upstream console login (optional)')}
          className='hover:bg-muted/40 -m-1 flex w-full items-start justify-between gap-3 rounded-md p-1 text-start'
        >
          <span className='flex min-w-0 items-start gap-3'>
            <Globe2
              className='text-muted-foreground mt-0.5 h-4 w-4 shrink-0'
              aria-hidden='true'
            />
            <span className='min-w-0 flex-1'>
              <span className='block text-sm font-medium'>
                {t('Upstream console login (optional)')}
              </span>
              <span className='text-muted-foreground block text-sm'>
                {t(
                  'Secondary source to cross-check models and prices. API Key + Base URL remain the primary source; when login is unavailable the primary result is used.'
                )}
              </span>
            </span>
          </span>
          <ChevronDown className='size-4 shrink-0' aria-hidden='true' />
        </CollapsibleTrigger>
        <CollapsibleContent className='pt-4'>
          <fieldset
            disabled={props.sensitiveLocked}
            className='grid gap-4 disabled:opacity-60 sm:grid-cols-2'
          >
            {props.showAutoFill && props.onAutoFill ? (
              <div className='space-y-1 sm:col-span-2'>
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  disabled={props.sensitiveLocked || props.autoFilling === true}
                  data-testid='console-autofill-button'
                  onClick={() => void props.onAutoFill?.()}
                >
                  <Sparkles className='mr-2 h-4 w-4' aria-hidden='true' />
                  {props.autoFilling === true
                    ? t('Fetching...')
                    : t('Auto fill information')}
                </Button>
                <p className='text-muted-foreground text-sm'>
                  {t('Auto fill console login from settings')}
                </p>
              </div>
            ) : null}

            <FormField
              control={props.form.control}
              name='console_login_url'
              render={({ field }) => (
                <FormItem className='sm:col-span-2'>
                  <FormLabel>{t('Console login URL')}</FormLabel>
                  <FormControl>
                    <Input
                      mono
                      type='url'
                      placeholder={t('e.g., https://console.example.com')}
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={props.form.control}
              name='console_username'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Console username')}</FormLabel>
                  <FormControl>
                    <Input autoComplete='off' {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={props.form.control}
              name='console_password'
              render={({ field }) => {
                // 后端只返回 has_password 标记（明文/密文都不外发）。展示态显示固定
                // 长度掩码，让用户看到"这里有已存密码"；但掩码只是展示值，表单值始终
                // 为空，留空提交即保留已存密码。聚焦进入编辑态后才让位给真实输入。
                const hasStored =
                  props.hasStoredPassword === true &&
                  !field.value &&
                  !passwordEditing
                // 展示态用 text 呈现掩码串；否则跟随明文切换按钮。
                const inputType =
                  hasStored || showPassword ? 'text' : 'password'
                return (
                  <FormItem>
                    <FormLabel>{t('Console password')}</FormLabel>
                    {props.hasStoredPassword && !field.value && (
                      <div className='flex items-center gap-2'>
                        <Badge variant='secondary'>{t('Password saved')}</Badge>
                        <span className='text-muted-foreground text-sm'>
                          {t('Leave empty to keep the stored password')}
                        </span>
                      </div>
                    )}
                    <div className='relative'>
                      <FormControl>
                        <Input
                          mono
                          type={inputType}
                          autoComplete='new-password'
                          readOnly={hasStored}
                          placeholder={
                            props.hasStoredPassword &&
                            !field.value &&
                            !hasStored
                              ? t('Enter a new password to replace')
                              : undefined
                          }
                          className='pr-10'
                          {...field}
                          value={
                            hasStored
                              ? STORED_PASSWORD_MASK
                              : (field.value ?? '')
                          }
                          onFocus={() => {
                            if (props.hasStoredPassword && !field.value) {
                              setPasswordEditing(true)
                            }
                          }}
                          onBlur={() => {
                            setPasswordEditing(false)
                            field.onBlur()
                          }}
                          onChange={(event) => {
                            // 展示态（掩码）的任何输入都不写入表单，避免把掩码
                            // 当成新密码提交、覆盖后端真实密码。
                            if (hasStored) return
                            field.onChange(event)
                          }}
                        />
                      </FormControl>
                      <Button
                        type='button'
                        variant='ghost'
                        size='icon'
                        aria-label={
                          showPassword ? t('Hide password') : t('Show password')
                        }
                        onClick={async () => {
                          // 展示态（有已存密码但表单无明文）：点眼睛才走二次
                          // 验证揭示明文；这是「查看密码」的唯一入口。
                          if (!field.value && props.onRevealPassword) {
                            const revealed = await props.onRevealPassword()
                            if (!revealed?.trim()) return
                            field.onChange(revealed)
                            setPasswordEditing(true)
                            setShowPassword(true)
                            return
                          }
                          setShowPassword((value) => !value)
                        }}
                        className='absolute top-0 right-0 h-full px-3'
                      >
                        <Eye className='h-4.5 w-4.5' aria-hidden='true' />
                      </Button>
                    </div>
                    <FormMessage />
                  </FormItem>
                )
              }}
            />

            {configured && (
              <div className='flex flex-wrap items-center gap-2 sm:col-span-2'>
                {props.onSaveCredentials && (
                  <Button
                    type='button'
                    variant='secondary'
                    size='sm'
                    onClick={() => void props.onSaveCredentials?.()}
                    disabled={props.savingCredentials === true}
                    title={t(
                      'Save console credentials for later upstream login'
                    )}
                  >
                    {props.savingCredentials === true ? (
                      <RefreshCw className='mr-2 h-4.5 w-4.5 animate-spin' />
                    ) : (
                      <Save className='mr-2 h-4.5 w-4.5' />
                    )}
                    {t('Save credentials')}
                  </Button>
                )}
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  onClick={() => crossCheck.mutate()}
                  disabled={crossCheck.isPending || !props.channelId}
                  title={
                    !props.channelId
                      ? t('Save the channel before cross-checking')
                      : undefined
                  }
                >
                  {crossCheck.isPending ? (
                    <RefreshCw className='mr-2 h-4.5 w-4.5 animate-spin' />
                  ) : (
                    <RefreshCw className='mr-2 h-4.5 w-4.5' />
                  )}
                  {t('Fetch & cross-check')}
                </Button>
              </div>
            )}
          </fieldset>
        </CollapsibleContent>
      </Collapsible>

      {catalog && (
        <CrossCheckResult
          catalog={catalog}
          shared={shared}
          consoleOnly={consoleOnly}
          primaryOnly={primaryOnly}
          showPrices={showPrices}
          onTogglePrices={() => setShowPrices((value) => !value)}
        />
      )}
    </div>
  )
}

function CrossCheckResult(props: {
  catalog: UpstreamConsoleCatalog
  shared: number
  consoleOnly: number
  primaryOnly: number
  showPrices: boolean
  onTogglePrices: () => void
}) {
  const { t } = useTranslation()
  const { catalog } = props

  if (catalog.status !== 'success') {
    let message = t(
      'Console login failed. Using API Key + Base URL as the source of truth.'
    )
    if (catalog.status === 'not_configured') {
      message = t(
        'Console login not configured. Using API Key + Base URL as the source of truth.'
      )
    } else if (catalog.status === 'unsupported') {
      message = t(
        'Alibaba Bailian console uses Alibaba Cloud account login, which is not compatible with this console-login protocol. Use API Key + workspace endpoint as the source of truth.'
      )
    }
    return (
      <Alert className='mt-4'>
        <AlertDescription>{message}</AlertDescription>
      </Alert>
    )
  }

  const formatPrice = (value?: number) =>
    value === undefined || value === null ? '—' : String(value)

  return (
    <Alert variant='success' className='border-success-soft mt-4'>
      <AlertDescription className='flex flex-col gap-2'>
        <span className='flex items-center gap-2'>
          <Badge variant='default'>{t('Cross-check complete')}</Badge>
          <span>
            {t('{{count}} model(s) from console', {
              count: catalog.models.length,
            })}
            {' · '}
            {t('{{count}} price row(s)', { count: catalog.prices.length })}
          </span>
        </span>
        <span className='text-muted-foreground'>
          {t(
            '{{shared}} match, {{consoleOnly}} console-only, {{primaryOnly}} API-only',
            {
              shared: props.shared,
              consoleOnly: props.consoleOnly,
              primaryOnly: props.primaryOnly,
            }
          )}
        </span>
        {catalog.prices.length > 0 && (
          <Button
            type='button'
            variant='ghost'
            size='sm'
            className='self-start'
            aria-expanded={props.showPrices}
            onClick={props.onTogglePrices}
          >
            {props.showPrices
              ? t('Hide console prices')
              : t('Show console prices')}
          </Button>
        )}
        {props.showPrices && (
          <div className='border-border/60 mt-1 space-y-1 rounded-md border p-2'>
            <p className='text-sm font-medium'>{t('Console price')}</p>
            {catalog.prices.length === 0 ? (
              <p className='text-muted-foreground text-sm'>
                {t('No price rows returned')}
              </p>
            ) : (
              catalog.prices.map((price) => (
                <div
                  key={`${price.model}:${price.currency ?? ''}:${price.input_price ?? ''}:${price.output_price ?? ''}`}
                  className='text-sm'
                >
                  <span className='font-medium'>{price.model}</span>
                  {' — '}
                  {t('Input price')}: {formatPrice(price.input_price)}
                  {' · '}
                  {t('Output price')}: {formatPrice(price.output_price)}
                  {price.currency ? ` (${price.currency})` : ''}
                </div>
              ))
            )}
          </div>
        )}
        <span className='text-muted-foreground'>
          {t(
            'Console data is read-only. Apply any change through the normal model and price steps.'
          )}
        </span>
      </AlertDescription>
    </Alert>
  )
}
