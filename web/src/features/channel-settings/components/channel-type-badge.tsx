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
import { Puzzle, Server } from '@/components/ui/hugeicon-adapter'
import { useTranslation } from 'react-i18next'

import { BailianLogo } from '@/assets/brand-icons/icon-bailian'
import { ProviderBadge } from '@/components/provider-badge'
import { StatusBadge } from '@/components/status-badge'
import { PluginIcon } from '@/features/task-plugins/components/plugin-icon'
import type { PluginIconInput } from '@/features/task-plugins/lib/plugin-icon'
import {
  ADMIN_PERMISSION_ACTIONS,
  ADMIN_PERMISSION_RESOURCES,
  hasPermission,
} from '@/lib/admin-permissions'
import { getLobeIcon } from '@/lib/lobe-icon'
import { requireServerSuccess } from '@/lib/server-error-message'
import { cn } from '@/lib/utils'
import { useAuthStore } from '@/stores/auth-store'

import { getTaskPluginOptions } from '../api'
import { CHANNEL_TYPE_OPTIONS, CHANNEL_TYPE_TASK_PLUGIN } from '../constants'
import { isAdvancedCustomLikeChannelType } from '../lib/advanced-custom'
import { getChannelTypeIcon } from '../lib/channel-utils'

export function ChannelTypeLogo(props: {
  type: number
  plugin?: PluginIconInput
  size?: number
  className?: string
}) {
  const size = props.size ?? 16
  if (props.type === 17) {
    return <BailianLogo size={size} className={props.className} />
  }
  if (props.type === CHANNEL_TYPE_TASK_PLUGIN && props.plugin) {
    return <PluginIcon plugin={props.plugin} size={size} />
  }
  // Uter relay (60) is a cross-page brand identity used by the pricing
  // sidebar even though Channel Settings itself only exposes 1001–1005. Keeping
  // the icon recognition here prevents the settings catalogue trim from
  // degrading that shared brand icon into a generic server glyph.
  const isKnownType =
    props.type === 60 ||
    CHANNEL_TYPE_OPTIONS.some((option) => option.value === props.type) ||
    isAdvancedCustomLikeChannelType(props.type)
  if (props.type === CHANNEL_TYPE_TASK_PLUGIN || !isKnownType) {
    const Icon = props.type === CHANNEL_TYPE_TASK_PLUGIN ? Puzzle : Server
    return (
      <Icon
        className={cn('text-muted-foreground shrink-0', props.className)}
        size={size}
        aria-hidden='true'
      />
    )
  }
  return (
    <span className={cn('inline-flex shrink-0', props.className)}>
      {getLobeIcon(`${getChannelTypeIcon(props.type)}.Color`, size)}
    </span>
  )
}

export function TaskPluginChannelBadge(props: {
  pluginKey?: string
  /** Per-channel branding overrides the plugin icon/label when configured. */
  customLogo?: string
  customDisplayName?: string
}) {
  const { t } = useTranslation()
  const user = useAuthStore((s) => s.auth.user)
  const canBind = hasPermission(
    user,
    ADMIN_PERMISSION_RESOURCES.TASK_PLUGIN,
    ADMIN_PERMISSION_ACTIONS.BIND
  )
  const query = useQuery({
    queryKey: ['task-plugin-options'],
    queryFn: async () => requireServerSuccess(await getTaskPluginOptions()),
    enabled: Boolean(props.pluginKey) && canBind,
    staleTime: 60 * 1000,
  })
  const plugin = query.data?.find((item) => item.key === props.pluginKey)
  const pluginLabel = plugin?.name || props.pluginKey || t('Task Plugin')
  const label = props.customDisplayName || pluginLabel
  const iconInput =
    plugin ?? (props.pluginKey ? { key: props.pluginKey } : undefined)
  const customLogo = props.customLogo?.trim() || ''

  return (
    <div
      className='flex max-w-full min-w-0 items-center gap-1.5'
      title={
        props.pluginKey
          ? `${t('Task Plugin')} · ${label} (${props.pluginKey})`
          : label
      }
    >
      <ProviderBadge
        iconNode={
          customLogo ? (
            <img
              src={customLogo}
              alt=''
              aria-hidden='true'
              className='size-4 rounded-full object-cover'
            />
          ) : (
            <ChannelTypeLogo
              type={CHANNEL_TYPE_TASK_PLUGIN}
              plugin={iconInput}
              size={18}
            />
          )
        }
        label={label}
        colorText={false}
        copyable={false}
        showDot={false}
        className='min-w-0 overflow-hidden'
      />
      {props.pluginKey && (
        <StatusBadge
          label={t('Task Plugin')}
          variant='neutral'
          size='sm'
          copyable={false}
          showDot={false}
          className='shrink-0 text-xs'
        />
      )}
    </div>
  )
}
