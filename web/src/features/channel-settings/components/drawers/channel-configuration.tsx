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
import { type ReactNode, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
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
import {
  Check,
  CircleAlert,
  CircleDashed,
} from '@/components/ui/hugeicon-adapter'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'

import {
  isWizardStep,
  type ChannelConfigurationSection,
  type ChannelConfigurationStatus,
  type WizardStepId,
} from '../../lib/channel-configuration'

type ChannelConfigurationProps = {
  /** Every channel renders the same six-step configuration wizard. */
  variant?: 'uter' | 'upstream'
  section: ChannelConfigurationSection
  onSectionChange: (section: ChannelConfigurationSection) => void
  statuses: Record<ChannelConfigurationSection, ChannelConfigurationStatus>
  /** i18n source keys for required fields still missing, per wizard step. */
  missingFields?: Partial<Record<WizardStepId, string[]>>
  /** Item counts shown on a tab; a count replaces the plain configured mark. */
  badges?: Partial<
    Record<ChannelConfigurationSection, { count: number; label: string }>
  >
  /**
   * Retained for call-site compatibility. Routing & Mapping and Request &
   * Response are first-class tabs in the six-step wizard, so no collapse
   * coordination is required here.
   */
  expandedAdvancedSections?: Partial<Record<'routing' | 'request', boolean>>
  onExpandedAdvancedSectionChange?: (
    section: 'routing' | 'request',
    expanded: boolean
  ) => void
  mode?: 'create' | 'edit'
  connection: ReactNode
  models: ReactNode
  /** Price fetch preview and channel-scoped sale-price rules. */
  pricing?: ReactNode
  /** Upstream model detection and the pricing refresh schedule. */
  autoUpdate?: ReactNode
  quickOptions: ReactNode
  routing: ReactNode
  request: ReactNode
  other: ReactNode
  /** Creation summary, rendered inside the last step. */
  review?: ReactNode
}

type ConfigurationStep = {
  id: ChannelConfigurationSection
  label: string
}

export function ChannelConfigurationStatusIndicator(props: {
  status: ChannelConfigurationStatus
  required?: boolean
  /** i18n source keys for fields still missing in this step. */
  missing?: string[]
}) {
  const { t } = useTranslation()
  if (props.status === 'idle' && !props.required) return null
  let label = t('Incomplete')
  let StatusIcon = CircleDashed
  let iconColor = 'text-warning'
  if (props.status === 'error') {
    label = t('Error')
    StatusIcon = CircleAlert
    iconColor = 'text-destructive'
  }
  if (props.status === 'ready') {
    label = t('Ready')
    StatusIcon = Check
    iconColor = 'text-success'
  }
  if (props.status === 'configured') {
    label = t('Configured')
    StatusIcon = Check
    iconColor = 'text-success'
  }
  // Tell the operator exactly which required fields are still empty instead of
  // a bare "Incomplete" that gives no hint where to click.
  const missing = props.missing ?? []
  const detail =
    missing.length > 0
      ? t('Missing: {{fields}}', {
          fields: missing.map((field) => t(field)).join(', '),
        })
      : null
  const tooltip = detail ? `${label} · ${detail}` : label
  return (
    <Tooltip>
      <TooltipTrigger
        render={
          <span
            role='img'
            aria-label={tooltip}
            className={cn('inline-flex shrink-0 items-center', iconColor)}
          />
        }
      >
        <StatusIcon className='size-4' aria-hidden='true' />
      </TooltipTrigger>
      <TooltipContent>{tooltip}</TooltipContent>
    </Tooltip>
  )
}

/**
 * Six-step channel configuration wizard shared by every channel type:
 * `Connection & Models`, `Prices & Pricing`, `Detection & Updates`,
 * `Routing & Mapping`, `Request & Response`, `Other & Confirm`.
 *
 * Section ids reuse the Uter union's existing members, so form state,
 * validation and submit logic need no data-model change. Each Uter-owned
 * channel keeps its dedicated model-sync panel in `Connection & Models` and
 * its branding/identity fields in `Other & Confirm`.
 */
export function ChannelConfiguration(props: ChannelConfigurationProps) {
  const { t } = useTranslation()
  const [visited, setVisited] = useState(
    () => new Set<ChannelConfigurationSection>([props.section])
  )
  // 与上游 newapi 保持一致：访问集合在 effect 中累积，避免渲染期 setState。
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect -- 与上游 newapi 的 ChannelConfiguration 契约一致：section 变化时累积 visited；不触发外部副作用
    setVisited((previous) => {
      if (previous.has(props.section)) return previous
      return new Set([...previous, props.section])
    })
  }, [props.section])
  const sections: ConfigurationStep[] = [
    { id: 'connection', label: t('Connection & Models') },
    { id: 'pricing', label: t('Prices & Pricing') },
    { id: 'auto_update', label: t('Detection & Updates') },
    { id: 'routing', label: t('Routing & Mapping') },
    { id: 'request', label: t('Request & Response') },
    { id: 'other', label: t('Other & Confirm') },
  ]

  return (
    <Tabs
      value={props.section}
      onValueChange={(value) =>
        props.onSectionChange(value as ChannelConfigurationSection)
      }
      className='min-h-0 flex-1 gap-6'
    >
      <div className='-mt-1 shrink-0 overflow-x-auto py-1'>
        <TabsList
          aria-label={t('Channel configuration')}
          variant='line'
          className='min-w-full justify-start'
        >
          {sections.map((section) => {
            const status = props.statuses[section.id]
            const badge = props.badges?.[section.id]
            const showBadge = Boolean(badge && badge.count > 0)
            return (
              <TabsTrigger
                key={section.id}
                value={section.id}
                className='gap-2 px-3'
              >
                {section.label}
                {showBadge && badge && (
                  <Badge
                    variant='secondary'
                    aria-label={badge.label}
                    className='h-4 min-w-4 px-1 text-xs tabular-nums'
                  >
                    {badge.count}
                  </Badge>
                )}
                {!(showBadge && status === 'configured') && (
                  <ChannelConfigurationStatusIndicator
                    status={status}
                    required={section.id === 'connection'}
                    missing={
                      isWizardStep(section.id)
                        ? props.missingFields?.[section.id]
                        : undefined
                    }
                  />
                )}
              </TabsTrigger>
            )
          })}
        </TabsList>
      </div>
      <TabsContent
        value='connection'
        keepMounted
        className='-m-1 min-h-0 overflow-y-auto overscroll-contain p-1'
      >
        <div className='grid min-w-0 items-start gap-6 lg:grid-cols-2'>
          <div className='flex min-w-0 flex-col gap-6'>{props.connection}</div>
          <div className='flex min-w-0 flex-col gap-6'>
            {props.models}
            {props.quickOptions}
          </div>
        </div>
      </TabsContent>
      <TabsContent
        value='pricing'
        keepMounted
        className='-m-1 min-h-0 space-y-6 overflow-y-auto overscroll-contain p-1'
      >
        {(props.section === 'pricing' || visited.has('pricing')) &&
          props.pricing}
      </TabsContent>
      <TabsContent
        value='auto_update'
        keepMounted
        className='-m-1 min-h-0 space-y-6 overflow-y-auto overscroll-contain p-1'
      >
        {(props.section === 'auto_update' || visited.has('auto_update')) &&
          props.autoUpdate}
      </TabsContent>
      <TabsContent
        value='routing'
        keepMounted
        className='-m-1 min-h-0 space-y-6 overflow-y-auto overscroll-contain p-1'
      >
        {(props.section === 'routing' || visited.has('routing')) &&
          props.routing}
      </TabsContent>
      <TabsContent
        value='request'
        keepMounted
        className='-m-1 min-h-0 space-y-6 overflow-y-auto overscroll-contain p-1'
      >
        {(props.section === 'request' || visited.has('request')) &&
          props.request}
      </TabsContent>
      <TabsContent
        value='other'
        keepMounted
        className='-m-1 min-h-0 space-y-6 overflow-y-auto overscroll-contain p-1'
      >
        {(props.section === 'other' || visited.has('other')) && (
          <div className='space-y-6'>
            {props.other}
            {props.review}
          </div>
        )}
      </TabsContent>
    </Tabs>
  )
}
