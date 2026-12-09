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
import { Puzzle } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { LoadingState } from '@/components/loading-state'
import { StatusBadge } from '@/components/status-badge'
import { Badge } from '@/components/ui/badge'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useTheme } from '@/context/theme-provider'
import { AutoGroupFlowBorder } from '@/features/keys/components/auto-group-visuals'
import { PluginIcon } from '@/features/task-plugins/components/plugin-icon'
import { useMediaQuery } from '@/hooks/use-media-query'
import { resolveLocalizedText } from '@/lib/localized-text'

import type { TaskPluginOption } from '../../api'
import {
  CHANNEL_PROVIDER_PRESENTATION,
  CHANNEL_TYPE_UTER,
  CHANNEL_TYPE_OPTIONS,
  CHANNEL_TYPE_TASK_PLUGIN,
  CHANNEL_TYPE_NEW_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_BAILIAN,
  type ChannelProviderPresentation,
} from '../../constants'
import {
  CHANNEL_TYPE_ADVANCED_CUSTOM,
  isAdvancedCustomLikeChannelType,
} from '../../lib/advanced-custom'
import { getChannelTypeIcon } from '../../lib/channel-utils'
import {
  channelTypeForProviderTarget,
  type ChannelProviderTarget,
} from '../../lib/channel-configuration'
import {
  getChannelPluginExtensions,
  LEGACY_TASK_PLUGIN_KEYS,
} from '../../lib/channel-plugin-extensions'
import { ChannelTypeLogo } from '../channel-type-badge'

type ChannelProviderPickerProps = {
  isCreating?: boolean
  plugins: TaskPluginOption[]
  currentProvider?: ChannelProviderTarget | null
  canBindPlugin: boolean
  loading: boolean
  failed: boolean
  disabled: boolean
  onRetry: () => void
  onSelect: (target: ChannelProviderTarget) => void
}

function providerLogoChannelType(target: ChannelProviderTarget): number {
  if (target.kind === 'builtin') return target.type
  // Uter-Claude (66) / Uter-GPT (67) are branded siblings of the Uter-API
  // family. They share the `uterapi` target kind but must show their own
  // default logo; only the plain Uter-API card (no explicit type) falls back
  // to the Advanced Custom Uter mark.
  if (target.kind === 'uterapi') {
    return target.type ?? CHANNEL_TYPE_ADVANCED_CUSTOM
  }
  if (target.kind === 'uterroute') return CHANNEL_TYPE_UTER_ROUTE
  return CHANNEL_TYPE_TASK_PLUGIN
}

function providerChannelType(target: ChannelProviderTarget): number | null {
  return channelTypeForProviderTarget(target)
}

// Uter 自有品牌图标（Uter/UterClaude/UterGPT/UterBailian）是宽扁几何，viewBox
// 垂直只占约 58%，同样 size 下视觉明显小于占满 viewBox 的厂商图标。渠道选择
// 卡片里统一按 22px 渲染，并给 svg 加 size-* class 以避开 CommandItem 的
// `[&_svg:not([class*='size-'])]:size-4` 兜底（否则尺寸会被强制成 16px）。
function isUterBrandLogo(type: number): boolean {
  const key = getChannelTypeIcon(type)
  return (
    key === 'Uter' ||
    key === 'UterClaude' ||
    key === 'UterGPT' ||
    key === 'UterBailian'
  )
}

// Types shown under the Custom tab. Only Uter-Bailian (68) is a Uter-owned
// independent channel that belongs here. Alibaba Bailian (17) and Advanced
// Custom (58) are ordinary built-in channel types: the picker lists them under
// Built-in and badges them "Built-in". Their dedicated configuration panel and
// protocol-conversion behaviour are unchanged — only the picker category and
// badge classification follow the built-in/custom split.
const CUSTOM_BUILTIN_TYPES: ReadonlySet<number> = new Set([
  CHANNEL_TYPE_UTER_BAILIAN,
])

function isCustomProviderTarget(target: ChannelProviderTarget): boolean {
  return (
    target.kind === 'uterapi' ||
    target.kind === 'uterroute' ||
    (target.kind === 'builtin' && CUSTOM_BUILTIN_TYPES.has(target.type))
  )
}

function providerBadgeLabel(
  isCurrent: boolean,
  hasPlugin: boolean,
  target: ChannelProviderTarget,
  translate: (key: string) => string
): string {
  if (isCurrent) return translate('Current')
  if (hasPlugin) return translate('Plugin')
  if (isCustomProviderTarget(target)) return translate('Custom')
  return translate('Built-in')
}

function providerOptionAriaLabel(
  option: { label: string; target: ChannelProviderTarget },
  translate: (key: string) => string
): string {
  const target = option.target
  const channelType = providerChannelType(target)
  if (channelType !== null) {
    return `${option.label} ${translate('Type')} #${channelType}`
  }
  if (target.kind === 'plugin') {
    return `${option.label} ${translate('Plugin')} ${target.key}`
  }
  return option.label
}

export function ChannelProviderPicker(props: ChannelProviderPickerProps) {
  const { t, i18n } = useTranslation()
  const language = i18n.language
  const { resolvedTheme } = useTheme()
  const shouldReduceMotion = useMediaQuery('(prefers-reduced-motion: reduce)')
  const [search, setSearch] = useState('')
  const [selectedFilter, setSelectedFilter] = useState('all')
  const filter =
    !props.canBindPlugin && selectedFilter === 'plugin' ? 'all' : selectedFilter
  const keyword = search.trim().toLocaleLowerCase()
  const options = useMemo(() => {
    const availablePlugins =
      props.canBindPlugin && !props.loading && !props.failed
        ? props.plugins
        : []
    const pluginAliases = new Map<string, string>()
    const replacedTypes = new Set<number>()
    if (props.isCreating) {
      const availablePluginKeys = new Set(
        availablePlugins.map((plugin) => plugin.key)
      )
      for (const option of CHANNEL_TYPE_OPTIONS) {
        const pluginKey = LEGACY_TASK_PLUGIN_KEYS[option.value]
        if (!pluginKey) continue
        pluginAliases.set(
          pluginKey,
          `${option.value} ${option.label} ${t(option.label)}`
        )
        const isCurrent =
          props.currentProvider?.kind === 'builtin' &&
          props.currentProvider.type === option.value
        if (availablePluginKeys.has(pluginKey) && !isCurrent) {
          replacedTypes.add(option.value)
        }
      }
    }
    const entries: Array<{
      id: string
      label: string
      target: ChannelProviderTarget
      plugin?: TaskPluginOption
      description?: string
      detail?: string
      extensionNames?: string
      extensionSummary?: string
      badge?: ChannelProviderPresentation['badge']
      logo?: string
      logoDark?: string
      searchText: string
    }> = []
    for (const option of CHANNEL_TYPE_OPTIONS) {
      if (option.value === CHANNEL_TYPE_TASK_PLUGIN) {
        if (!props.canBindPlugin || (filter !== 'all' && filter !== 'plugin')) {
          continue
        }
        for (const plugin of props.plugins) {
          entries.push({
            id: `plugin:${plugin.key}`,
            label: plugin.name,
            target: { kind: 'plugin', key: plugin.key },
            plugin,
            description: resolveLocalizedText(plugin.description, language),
            searchText: `${plugin.name} ${plugin.key} ${pluginAliases.get(plugin.key) ?? ''}`,
          })
        }
      } else if (filter !== 'plugin') {
        // Keep legacy Zhipu available when editing existing channels.
        if (props.isCreating && option.value === 16) continue
        if (props.isCreating && option.value === 7) continue
        // Uter-API / Uter-Router / Uter-Claude / Uter-GPT have dedicated cards.
        // Keep the plain built-in entries hidden in both create and edit so the
        // provider list is identical on both paths; otherwise editing would
        // expose a duplicate built-in card that can overwrite the managed
        // target.
        if (option.value === CHANNEL_TYPE_NEW_API) continue
        if (option.value === CHANNEL_TYPE_UTER_ROUTE) continue
        if (option.value === CHANNEL_TYPE_UTER_CLAUDE) continue
        if (option.value === CHANNEL_TYPE_UTER_GPT) continue
        if (replacedTypes.has(option.value)) continue
        const isCustom = CUSTOM_BUILTIN_TYPES.has(option.value)
        const isGateway =
          option.value === CHANNEL_TYPE_UTER || option.value === 59
        if (filter === 'gateway' && !isGateway) continue
        if (filter === 'custom' && !isCustom) continue
        if (filter === 'builtin' && isCustom) continue
        const presentation = CHANNEL_PROVIDER_PRESENTATION[option.value]
        const extensions = getChannelPluginExtensions(
          option.value,
          availablePlugins
        )
        const extensionSummary = extensions
          .map((plugin) =>
            [plugin.name, resolveLocalizedText(plugin.description, language)]
              .filter(Boolean)
              .join(' · ')
          )
          .join(' / ')
        entries.push({
          id: `builtin:${option.value}`,
          label: t(option.label),
          target: { kind: 'builtin', type: option.value },
          description: presentation
            ? t(presentation.descriptionKey)
            : undefined,
          detail: presentation?.detailKey
            ? t(presentation.detailKey)
            : undefined,
          badge: presentation?.badge,
          extensionNames: extensions.map((plugin) => plugin.name).join(' · '),
          extensionSummary,
          searchText: `${option.value} ${option.label} ${t(option.label)} ${extensions.map((plugin) => `${plugin.name} ${plugin.key}`).join(' ')}`,
        })
      }
    }
    // Uter-API / Uter-Router / Uter-Claude / Uter-GPT cards are shown on both
    // create and edit so the provider step is identical. On edit, selecting
    // the already-current card just advances the wizard; switching to a
    // different provider is blocked by selectProvider. They are custom
    // Uter-managed channels (type 64/65/66/67), not built-in provider types,
    // so they belong to the Custom tab.
    if (filter !== 'plugin' && filter !== 'builtin' && filter !== 'gateway') {
      entries.push({
        id: 'uterapi',
        // Localized: zh shows 优特-API, en shows Uter-API. Never hard-code the
        // English label here, otherwise the Chinese console drifts again.
        label: t('Uter-API'),
        target: { kind: 'uterapi' },
        description: t(
          'Uter-API gateway: pick one group per channel and paste its key'
        ),
        // Keep the numeric type searchable: the plain built-in entries for
        // 64/65 are hidden above, so without the type number here the
        // "type numbers" placeholder would lead to a dead end for exactly
        // the two Uter-managed channel types.
        searchText: `${CHANNEL_TYPE_NEW_API} ${CHANNEL_TYPE_UTER_ROUTE} uterapi claude gpt ${t('Uter-API')} ${t('Uter-API gateway: pick one group per channel and paste its key')}`,
      })
      entries.push({
        id: 'uterclaude',
        label: t('Uter-Claude'),
        target: { kind: 'uterapi', type: CHANNEL_TYPE_UTER_CLAUDE },
        description: t(
          'Uter-Claude gateway: pick one group per channel and paste its key'
        ),
        // 搜索必须同时命中本地化显示名。这里曾经只拼了类型编号、provider
        // ID 与英文描述，于是中文控制台搜「优特-Claude」得到「未找到匹配的
        // 提供商」——运营唯一会输入的就是界面上看到的名字。凡是出现在列表
        // 里的 label，都必须出现在 searchText 里。
        searchText: `${CHANNEL_TYPE_UTER_CLAUDE} uterclaude claude ${t('Uter-Claude')} ${t('Uter-Claude gateway: pick one group per channel and paste its key')}`,
      })
      entries.push({
        id: 'utergpt',
        label: t('Uter-GPT'),
        target: { kind: 'uterapi', type: CHANNEL_TYPE_UTER_GPT },
        description: t(
          'Uter-GPT gateway: pick one group per channel and paste its key'
        ),
        searchText: `${CHANNEL_TYPE_UTER_GPT} utergpt gpt ${t('Uter-GPT')} ${t('Uter-GPT gateway: pick one group per channel and paste its key')}`,
      })
      entries.push({
        id: 'uterroute',
        label: t('Uter-Router'),
        target: { kind: 'uterroute' },
        description: t(
          'Uter-Router gateway: connect with one key and the configured endpoint'
        ),
        searchText: `${CHANNEL_TYPE_UTER_ROUTE} ${CHANNEL_TYPE_NEW_API} uterroute route ${t('Uter-Router')} ${t('Uter-Router gateway: connect with one key and the configured endpoint')}`,
      })
    }
    return entries.filter((entry) =>
      entry.searchText.toLocaleLowerCase().includes(keyword)
    )
  }, [
    filter,
    language,
    keyword,
    props.isCreating,
    props.canBindPlugin,
    props.currentProvider,
    props.loading,
    props.failed,
    props.plugins,
    t,
  ])

  const customType = Number(search.trim())
  const canUseCustomType =
    (filter === 'all' || filter === 'custom') &&
    /^\d+$/.test(search.trim()) &&
    Number.isSafeInteger(customType) &&
    customType > 0 &&
    !CHANNEL_TYPE_OPTIONS.some((option) => option.value === customType)
  const showPluginStatus =
    props.canBindPlugin && (filter === 'all' || filter === 'plugin')
  let currentProviderId: string | undefined
  if (props.currentProvider?.kind === 'builtin') {
    currentProviderId = `builtin:${props.currentProvider.type}`
  } else if (props.currentProvider?.kind === 'plugin') {
    currentProviderId = `plugin:${props.currentProvider.key}`
  } else if (props.currentProvider?.kind === 'uterapi') {
    if (props.currentProvider.type === CHANNEL_TYPE_UTER_CLAUDE) {
      currentProviderId = 'uterclaude'
    } else if (props.currentProvider.type === CHANNEL_TYPE_UTER_GPT) {
      currentProviderId = 'utergpt'
    } else {
      currentProviderId = 'uterapi'
    }
  } else if (props.currentProvider?.kind === 'uterroute') {
    currentProviderId = 'uterroute'
  }

  return (
    <Tabs
      value={filter}
      onValueChange={(value) => setSelectedFilter(String(value))}
      className='min-h-0 flex-1 gap-4 p-4 sm:p-6'
    >
      <TabsList
        aria-label={t('Provider source')}
        className='max-w-full shrink-0 flex-wrap justify-start group-data-horizontal/tabs:h-auto'
      >
        <TabsTrigger value='all' className='h-auto'>
          {t('All')}
        </TabsTrigger>
        <TabsTrigger value='builtin' className='h-auto'>
          {t('Built-in')}
        </TabsTrigger>
        {props.canBindPlugin && (
          <TabsTrigger value='plugin' className='h-auto'>
            {t('Plugins')}
          </TabsTrigger>
        )}
        <TabsTrigger value='gateway' className='h-auto'>
          {t('Gateways')}
        </TabsTrigger>
        <TabsTrigger value='custom' className='h-auto'>
          {t('Custom')}
        </TabsTrigger>
      </TabsList>
      {/* Keep the search and command state when changing categories. */}
      <TabsContent
        value={filter}
        keepMounted
        className='flex min-h-0 flex-1 flex-col gap-4'
      >
        <Command
          label={t('Search providers, plugins, or type numbers')}
          defaultValue={currentProviderId}
          shouldFilter={false}
          className='min-h-0 flex-1 bg-transparent p-0'
        >
          <CommandInput
            autoFocus
            className='placeholder:text-muted-foreground'
            value={search}
            onValueChange={setSearch}
            placeholder={t('Search providers, plugins, or type numbers')}
            aria-label={t('Search providers, plugins, or type numbers')}
          />
          <CommandList className='mt-3 max-h-none min-h-0 flex-1'>
            <CommandEmpty>{t('No matching provider')}</CommandEmpty>
            <CommandGroup className='p-1 [&_[cmdk-group-items]]:grid [&_[cmdk-group-items]]:gap-2.5 md:[&_[cmdk-group-items]]:grid-cols-2 xl:[&_[cmdk-group-items]]:grid-cols-3'>
              {options.map((option) => {
                const leadingIcon = (() => {
                  if (option.logo) {
                    // Use the theme-matched logo when available: dark-themed
                    // (white) variant in dark mode, otherwise the light variant.
                    const logoSrc =
                      resolvedTheme === 'dark' && option.logoDark
                        ? option.logoDark
                        : option.logo
                    return (
                      <img
                        src={logoSrc}
                        alt={option.label}
                        className='border-border/60 bg-background size-5 rounded-md border object-contain'
                      />
                    )
                  }
                  if (option.plugin) {
                    return <PluginIcon plugin={option.plugin} size={20} />
                  }
                  const logoType = providerLogoChannelType(option.target)
                  const isUter = isUterBrandLogo(logoType)
                  return (
                    <ChannelTypeLogo
                      type={logoType}
                      size={isUter ? 22 : 20}
                      iconClassName={isUter ? 'size-5.5' : undefined}
                    />
                  )
                })()
                return (
                  <CommandItem
                    key={option.id}
                    value={option.id}
                    aria-current={
                      option.id === currentProviderId ? true : undefined
                    }
                    data-checked={option.id === currentProviderId}
                    aria-label={providerOptionAriaLabel(option, t)}
                    aria-description={
                      [
                        option.badge && t(option.badge.labelKey),
                        option.detail || option.description,
                        option.extensionSummary &&
                          t('Supports plugin extensions'),
                        option.extensionSummary,
                      ]
                        .filter(Boolean)
                        .join(' · ') || undefined
                    }
                    disabled={props.disabled}
                    onSelect={() => props.onSelect(option.target)}
                    className='data-selected:border-primary/50 data-selected:bg-primary-subtle min-h-24 flex-col items-stretch justify-between gap-2.5 rounded-lg border p-3 md:min-h-32 [&>svg]:hidden'
                  >
                    {option.target.kind === 'builtin' &&
                      isAdvancedCustomLikeChannelType(option.target.type) && (
                        <AutoGroupFlowBorder
                          shouldReduceMotion={
                            shouldReduceMotion || props.disabled
                          }
                        />
                      )}
                    <span className='flex min-w-0 items-start gap-2.5'>
                      <span className='shrink-0'>{leadingIcon}</span>
                      <span className='min-w-0 flex-1'>
                        <span className='flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1'>
                          <span
                            className='max-w-full truncate font-medium'
                            title={option.label}
                          >
                            {option.label}
                          </span>
                          {option.badge && (
                            <StatusBadge
                              label={t(option.badge.labelKey)}
                              variant={
                                option.badge.tone === 'warning'
                                  ? 'warning'
                                  : 'info'
                              }
                              copyable={false}
                              size='sm'
                              className={
                                // 徽标文字用语义色，不写 color-mix 硬编码：
                                // warning 走已登记的 soft-foreground 档，
                                // primary 直接用品牌色（浅底上对比度足够）。
                                option.badge.tone === 'warning'
                                  ? 'bg-warning-soft text-warning-soft-foreground text-xs'
                                  : 'bg-primary-subtle text-primary-subtle-foreground text-xs'
                              }
                            />
                          )}
                        </span>
                        {option.description && (
                          <span
                            className='text-muted-foreground mt-1 line-clamp-2 text-xs break-words'
                            title={option.detail || option.description}
                          >
                            {option.description}
                          </span>
                        )}
                      </span>
                    </span>
                    <span className='flex min-w-0 items-center gap-2'>
                      <Badge
                        variant={
                          option.id === currentProviderId
                            ? 'default'
                            : 'secondary'
                        }
                        className='shrink-0 rounded-md px-1.5 py-0 text-xs font-normal'
                      >
                        {providerBadgeLabel(
                          option.id === currentProviderId,
                          Boolean(option.plugin),
                          option.target,
                          t
                        )}
                      </Badge>
                      {option.extensionNames && (
                        <span
                          aria-label={t('Plugin extensions')}
                          title={option.extensionSummary}
                          className='text-muted-foreground flex min-w-0 items-center gap-1 text-xs'
                        >
                          <Puzzle className='size-4' aria-hidden='true' />
                          <span className='truncate'>
                            {option.extensionNames}
                          </span>
                        </span>
                      )}
                      {option.plugin && (
                        <span
                          className='text-muted-foreground min-w-0 truncate text-xs'
                          title={option.plugin.key}
                        >
                          {option.plugin.key}
                        </span>
                      )}
                      {providerChannelType(option.target) !== null && (
                        <span className='text-muted-foreground ml-auto shrink-0 text-xs tabular-nums'>
                          {`${t('Type')} #${providerChannelType(option.target)}`}
                        </span>
                      )}
                      {option.plugin && (
                        <span className='text-muted-foreground ml-auto shrink-0 text-xs'>
                          {t('{{count}} models', {
                            count: option.plugin.models.length,
                          })}
                        </span>
                      )}
                    </span>
                  </CommandItem>
                )
              })}
              {canUseCustomType && (
                <CommandItem
                  value={`custom:${customType}`}
                  aria-current={
                    currentProviderId === `builtin:${customType}`
                      ? true
                      : undefined
                  }
                  data-checked={currentProviderId === `builtin:${customType}`}
                  aria-label={t('Use channel type {{type}}', {
                    type: customType,
                  })}
                  disabled={props.disabled}
                  onSelect={() =>
                    props.onSelect({ kind: 'builtin', type: customType })
                  }
                  className='data-selected:border-primary/50 data-selected:bg-primary-subtle min-h-24 gap-2.5 rounded-lg border p-3 md:min-h-32 [&>svg]:hidden'
                >
                  <span className='shrink-0'>
                    <ChannelTypeLogo
                      type={customType}
                      size={isUterBrandLogo(customType) ? 22 : 20}
                      iconClassName={
                        isUterBrandLogo(customType) ? 'size-5.5' : undefined
                      }
                    />
                  </span>
                  <span className='min-w-0 break-words'>
                    {t('Use channel type {{type}}', { type: customType })}
                  </span>
                  {currentProviderId === `builtin:${customType}` && (
                    <Badge>{t('Current')}</Badge>
                  )}
                </CommandItem>
              )}
            </CommandGroup>
          </CommandList>
        </Command>
        {showPluginStatus && props.loading && (
          <LoadingState inline message={t('Loading plugins...')} />
        )}
        {showPluginStatus && props.failed && (
          <ErrorState
            className='min-h-0 p-3'
            title={t('Failed to load plugins')}
            onRetry={props.onRetry}
          />
        )}
        {showPluginStatus &&
          !props.loading &&
          !props.failed &&
          props.plugins.length === 0 && (
            <EmptyState
              className='min-h-0 p-3'
              title={t('No plugins available for binding')}
            />
          )}
      </TabsContent>
    </Tabs>
  )
}
