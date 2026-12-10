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
import type { ColumnDef } from '@tanstack/react-table'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { BadgeListCell, TruncatedCell } from '@/components/data-table'
import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Tooltip,
  TooltipTrigger,
  TooltipContent,
} from '@/components/ui/tooltip'
import {
  useCanEditModelPricing,
  type ModelPricingConfig,
} from '@/features/model-pricing/api'
import { modelPricingDisplay } from '@/features/model-pricing/pricing'
import { ModelPriceCell } from '@/features/pricing/components/model-price-cell'
import { usePriceUnitCaption } from '@/features/pricing/hooks/use-price-unit-caption'
import { officialTierVariablePriceUSD } from '@/features/system-settings/models/model-pricing-core'
import { useMediaQuery } from '@/hooks'
import { formatTimestampToDate } from '@/lib/format'
import { getLobeIcon, resolveModelIconKeyTransparent } from '@/lib/lobe-icon'

import { getNameRuleConfig } from '../constants'
import { parseModelTags, formatEndpointsDisplay } from '../lib'
import { getModelChannelState } from '../lib/model-utils'
import type { Model, Vendor } from '../types'
import { DataTableRowActions } from './data-table-row-actions'
import { DescriptionCell } from './description-cell'
import { ModelSquareStatus } from './model-square-status'
import { useModels } from './models-provider'

const OFFICIAL_VARIABLE_KEYS = [
  'p',
  'c',
  'cr',
  'cc',
  'cc1h',
  'cc12h',
  'img',
  'img_cr',
  'img_o',
  'ai',
  'ao',
] as const

function officialVariables(
  entry: Record<string, number> | undefined
): Record<string, number | null> | undefined {
  if (!entry) return undefined
  const result: Record<string, number | null> = {}
  for (const key of OFFICIAL_VARIABLE_KEYS) {
    result[key] = officialTierVariablePriceUSD(entry, key)
  }
  return result
}

export function useModelsColumns(
  vendors: Vendor[] = [],
  pricing?: ModelPricingConfig,
  pricingState?: 'loading' | 'error',
  officialPrices?: Record<string, Record<string, number>>,
  officialState?: 'loading' | 'error'
): ColumnDef<Model>[] {
  const { t } = useTranslation()
  const canPrice = useCanEditModelPricing()
  const { setCurrentRow, setOpen } = useModels()
  const vendorMap = useMemo(
    () => new Map(vendors.map((vendor) => [vendor.id, vendor])),
    [vendors]
  )
  const priceMap = useMemo(
    () =>
      new Map(pricing?.entries.map((entry) => [entry.model_name, entry]) ?? []),
    [pricing]
  )
  const rules = getNameRuleConfig(t)
  // The price unit is declared once in each pricing column header on the table.
  // The mobile card list has no header row, so it keeps the unit inline.
  const isMobile = useMediaQuery('(max-width: 640px)')
  const unitInHeader = !isMobile
  const { unitCaption } = usePriceUnitCaption('M')

  const renderPricingCell = (model: Model, side: 'official' | 'uter') => {
    if (!canPrice) {
      return (
        <span className='text-muted-foreground text-xs'>
          {t('Super admin')}
        </span>
      )
    }
    if (model.name_rule !== 0) {
      return (
        <span className='text-muted-foreground text-xs'>
          {t('Per matched model')}
        </span>
      )
    }
    const state = side === 'official' ? officialState : pricingState
    if (state) {
      return (
        <span className='text-muted-foreground text-xs'>
          {state === 'error'
            ? t('Failed to load model pricing')
            : t('Loading...')}
        </span>
      )
    }
    const official = officialPrices?.[model.model_name]
    if (side === 'official' && !official) {
      return <span className='text-muted-foreground text-xs'>—</span>
    }
    const entry = priceMap.get(model.model_name)
    const display = modelPricingDisplay(
      entry ?? { model_name: model.model_name, effective: {} }
    )
    return (
      <Button
        variant='ghost'
        size='inline'
        className='w-full max-w-full min-w-0 justify-start py-1 text-left font-normal hover:bg-transparent'
        aria-label={
          side === 'official'
            ? t('View official pricing for {{model}}', {
                model: model.model_name,
              })
            : t('View pricing for {{model}}', {
                model: model.model_name,
              })
        }
        onClick={() => {
          setCurrentRow(model)
          setOpen('price-model')
        }}
      >
        <ModelPriceCell
          model={display}
          options={{
            tokenUnit: 'M',
            side,
            unitInHeader,
            officialPrices,
            officialPricesByVariable:
              side === 'official' ? officialVariables(official) : undefined,
          }}
          showExpression={false}
        />
      </Button>
    )
  }

  return [
    {
      id: 'select',
      header: ({ table }) => (
        <Checkbox
          checked={table.getIsAllPageRowsSelected()}
          indeterminate={table.getIsSomePageRowsSelected()}
          onCheckedChange={(value) =>
            table.toggleAllPageRowsSelected(Boolean(value))
          }
          aria-label={t('Select all')}
        />
      ),
      cell: ({ row }) => (
        <Checkbox
          checked={row.getIsSelected()}
          onCheckedChange={(value) => row.toggleSelected(Boolean(value))}
          aria-label={t('Select {{name}}', { name: row.original.model_name })}
        />
      ),
      size: 40,
      enableSorting: false,
      enableHiding: false,
    },
    {
      // Channel column sits immediately before the model column so admins can
      // see which configured channel(s) expose a model at a glance and filter
      // the catalogue by channel from the toolbar or by clicking a channel.
      id: 'channel',
      header: t('Channel'),
      size: 170,
      enableSorting: false,
      meta: { label: t('Channel') },
      cell: ({ row, table }) => {
        const channels = row.original.bound_channels ?? []
        if (channels.length === 0) {
          return <span className='text-muted-foreground text-xs'>—</span>
        }
        const uniqueChannels = channels.filter(
          (channel, index) =>
            channels.findIndex((item) => item.name === channel.name) === index
        )
        const filterByChannel = (name: string) =>
          table.getColumn('channel')?.setFilterValue([name])
        return (
          <BadgeListCell
            expandable
            max={2}
            items={uniqueChannels.map((channel) => {
              const label = channel.name
              return (
                <StatusBadge
                  key={`${channel.name}:${channel.type}`}
                  label={label}
                  variant='neutral'
                  size='sm'
                  copyable={false}
                  role='button'
                  tabIndex={0}
                  aria-label={t('Filter by channel {{name}}', {
                    name: channel.name,
                  })}
                  className='cursor-pointer'
                  onClick={() => filterByChannel(channel.name)}
                  onKeyDown={(event) => {
                    if (event.key === 'Enter' || event.key === ' ') {
                      event.preventDefault()
                      filterByChannel(channel.name)
                    }
                  }}
                />
              )
            })}
          />
        )
      },
    },
    {
      accessorKey: 'model_name',
      header: t('Model'),
      size: 310,
      minSize: 250,
      enableHiding: false,
      meta: { mobileTitle: true },
      cell: ({ row }) => {
        const model = row.original
        const vendor = vendorMap.get(model.vendor_id ?? 0)
        // 与管理-模型页共用同一套图标契约：只渲染模型自己的产品 logo，
        // 供应商公司 logo 只在供应商列/筛选处出现，不做模型图标回退。
        // OpenAI 没有 Color 变体，透明化收敛到共享解析器，避免 Avatar 的
        // 实心背景在表格里变成黑块。
        // 没有产品 logo 时把首字母交给 getLobeIcon 渲染成统一的占位圆标，
        // 避免这里出现与管理页样式不一致的裸文本字母。
        const rawIcon = model.icon
        const iconKey = rawIcon
          ? resolveModelIconKeyTransparent(rawIcon, model.model_name)
          : (model.model_name?.[0] ?? '')
        return (
          <div className='flex max-w-[320px] min-w-0 items-start gap-2.5 py-1'>
            <span className='mt-1 flex size-6 shrink-0 items-center justify-center'>
              {getLobeIcon(iconKey, 24)}
            </span>
            <div className='min-w-0 flex-1'>
              <div className='flex min-w-0 items-center gap-1'>
                <Button
                  variant='link'
                  size='inline'
                  className='text-foreground text-mono-base min-w-0 shrink justify-start font-mono'
                  title={model.model_name}
                  onClick={() => {
                    setCurrentRow(model)
                    setOpen('update-model')
                  }}
                >
                  <span className='truncate'>{model.model_name}</span>
                </Button>
                <CopyButton
                  value={model.model_name}
                  className='size-(--ds-icon-md) shrink-0'
                />
              </div>
              <div className='text-muted-foreground mt-1 flex min-w-0 items-center gap-2 text-xs'>
                <span className='truncate' title={vendor?.name}>
                  {model.id > 0
                    ? (vendor?.name ?? t('No vendor'))
                    : t('Missing metadata')}
                </span>
                {model.name_rule !== 0 && (
                  <span className='shrink-0'>
                    {rules[model.name_rule as 0 | 1 | 2 | 3]?.label} ·{' '}
                    {model.matched_count ?? 0}
                  </span>
                )}
              </div>
            </div>
          </div>
        )
      },
    },
    {
      // Virtual column backing the "Model" (metadata) toolbar faceted filter.
      // It carries no data and is hidden from the table (see initialColumnVisibility
      // in models-table.tsx); it only exists so the toolbar's filter chip can read
      // and write its filter value through the table's column filter state.
      id: 'metadata',
      header: t('Model'),
      enableSorting: false,
      enableHiding: false,
      cell: () => null,
    },
    {
      // Virtual column backing the toolbar's pricing facet. The visible price
      // is split into the official and Uter columns below; this hidden column
      // keeps the existing `pricing` filter contract intact.
      id: 'pricing',
      header: t('Pricing'),
      enableSorting: false,
      enableHiding: false,
      cell: () => null,
    },
    {
      id: 'official_pricing',
      meta: {
        label: t('Official pricing'),
        headerNode: (
          <span className='flex min-w-0 flex-col gap-0.5'>
            <span>{t('Official pricing')}</span>
            <span className='text-muted-foreground text-xs font-normal'>
              {unitCaption}
            </span>
          </span>
        ),
      },
      size: 215,
      minSize: 180,
      enableSorting: false,
      cell: ({ row }) => renderPricingCell(row.original, 'official'),
    },
    {
      id: 'uter_pricing',
      meta: {
        label: t('Uter pricing'),
        headerNode: (
          <span className='flex min-w-0 flex-col gap-0.5'>
            <span>{t('Uter pricing')}</span>
            <span className='text-muted-foreground text-xs font-normal'>
              {unitCaption}
            </span>
          </span>
        ),
      },
      size: 215,
      minSize: 180,
      enableSorting: false,
      cell: ({ row }) => renderPricingCell(row.original, 'uter'),
    },
    {
      accessorKey: 'square_state',
      header: t('Display status'),
      size: 115,
      enableSorting: false,
      meta: { mobileBadge: true },
      cell: ({ row }) => <ModelSquareStatus model={row.original} />,
    },
    {
      id: 'connections',
      header: t('Channels and groups'),
      size: 180,
      enableSorting: false,
      cell: ({ row }) => {
        const state = getModelChannelState(row.original)
        return (
          <div className='min-w-0 text-sm'>
            <Tooltip>
              <TooltipTrigger
                render={
                  <span
                    tabIndex={0}
                    title={t(state.description)}
                    aria-description={t(state.description)}
                    className='block whitespace-normal sm:truncate'
                  />
                }
              >
                {t('Channels {{channels}} · Groups {{groups}}', {
                  channels: row.original.bound_channels?.length ?? 0,
                  groups: row.original.enable_groups?.length ?? 0,
                })}
              </TooltipTrigger>
              <TooltipContent role='tooltip'>
                {t(state.description)}
              </TooltipContent>
            </Tooltip>
          </div>
        )
      },
    },
    {
      accessorKey: 'tags',
      header: t('Tags'),
      size: 180,
      enableSorting: false,
      meta: { mobileHidden: true },
      cell: ({ row }) => (
        <BadgeListCell
          expandable
          max={1}
          items={parseModelTags(row.original.tags ?? '').map((tag) => (
            <StatusBadge key={tag} label={tag} variant='neutral' size='sm' />
          ))}
        />
      ),
    },
    {
      accessorKey: 'sync_official',
      header: () => (
        <TruncatedCell className='max-w-[120px]'>
          {t('Sync policy')}
        </TruncatedCell>
      ),
      size: 145,
      enableSorting: false,
      meta: { mobileHidden: true, label: t('Sync policy') },
      cell: ({ row }) => (
        <TruncatedCell className='text-muted-foreground max-w-[120px] text-sm'>
          {row.original.id > 0 &&
            (row.original.sync_official ? t('Allow updates') : t('Keep local'))}
          {!row.original.id && '—'}
        </TruncatedCell>
      ),
    },
    {
      id: 'actions',
      header: t('Actions'),
      enableSorting: false,
      enableHiding: false,
      size: canPrice ? 170 : 105,
      cell: ({ row }) => <DataTableRowActions row={row} />,
    },
    {
      accessorKey: 'status',
      header: t('Display policy'),
      enableHiding: false,
      enableSorting: false,
      cell: ({ row }) =>
        row.original.status === 1 ? t('Allowed') : t('Not listed'),
    },
    {
      accessorKey: 'id',
      header: t('ID'),
      cell: ({ row }) => row.original.id || '—',
      size: 65,
      meta: { mobileHidden: true },
    },
    {
      accessorKey: 'vendor_id',
      header: t('Vendor'),
      size: 150,
      enableSorting: false,
      cell: ({ row }) => (
        <TruncatedCell>
          {vendorMap.get(row.original.vendor_id ?? 0)?.name ?? '—'}
        </TruncatedCell>
      ),
      meta: { mobileHidden: true },
    },
    {
      accessorKey: 'name_rule',
      header: t('Match Type'),
      size: 100,
      enableSorting: false,
      cell: ({ row }) => rules[row.original.name_rule as 0 | 1 | 2 | 3]?.label,
      meta: { mobileHidden: true },
    },
    {
      accessorKey: 'description',
      header: t('Description'),
      size: 180,
      enableSorting: false,
      cell: ({ row }) => (
        <DescriptionCell
          modelName={row.original.model_name}
          description={row.original.description ?? ''}
        />
      ),
      meta: { mobileHidden: true },
    },
    {
      accessorKey: 'endpoints',
      header: t('Custom endpoints'),
      size: 180,
      enableSorting: false,
      cell: ({ row }) => (
        <BadgeListCell
          expandable
          expandLabel={t('Supported endpoints')}
          items={formatEndpointsDisplay(row.original.endpoints ?? '').map(
            (endpoint) => (
              <StatusBadge key={endpoint} label={endpoint} variant='neutral' />
            )
          )}
        />
      ),
      meta: { mobileHidden: true },
    },
    {
      accessorKey: 'created_time',
      header: t('Created'),
      size: 160,
      cell: ({ row }) =>
        row.original.id
          ? formatTimestampToDate(row.original.created_time)
          : '—',
      meta: { mobileHidden: true },
    },
    {
      accessorKey: 'updated_time',
      header: t('Updated'),
      size: 160,
      cell: ({ row }) =>
        row.original.id
          ? formatTimestampToDate(row.original.updated_time)
          : '—',
      meta: { mobileHidden: true },
    },
  ]
}
