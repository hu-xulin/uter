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

import {
  BadgeCell,
  BadgeListCell,
  DataTableColumnHeader,
} from '@/components/data-table'
import { GroupBadge } from '@/components/group-badge'
import { StatusBadge } from '@/components/status-badge'
import { getLobeIcon, monoIconName, resolveModelIconKey } from '@/lib/lobe-icon'

import { parseTags } from '../lib/filters'
import type { PricingModel } from '../types'
import { CachedPriceCell } from './cached-price-cell'
import { DiscountTag } from './discount-tag'
import { ModelBillingModeBadge } from './model-billing-mode-badge'
import { ModelPriceCell, type ModelPriceCellOptions } from './model-price-cell'

// ----------------------------------------------------------------------------
// Pricing Table Columns
// ----------------------------------------------------------------------------

export type PricingColumnsOptions = ModelPriceCellOptions & {
  /** Selected plaza pricing source (official / models.dev / channel). */
  pricingSource?: string
  /** Per-model official reference ratios from the selected preset. */
  officialPrices?: Record<string, Record<string, number>>
  /** Whether the viewer is a super administrator (affects source label). */
  isSuperAdmin?: boolean
}

export function usePricingColumns(
  options: PricingColumnsOptions = {}
): ColumnDef<PricingModel>[] {
  const { t } = useTranslation()

  // 列定义每次渲染都重建会让 useDataTable 反复 setOptions 并重建行模型。
  // 按参与渲染的字段记忆化，保持列数组引用稳定。
  const {
    tokenUnit,
    priceRate,
    usdExchangeRate,
    showRechargePrice,
    selectedGroup,
    officialPrices,
    officialPricesByVariable,
    layout,
    pricingSource,
    isSuperAdmin,
  } = options

  const columns = useMemo<ColumnDef<PricingModel>[]>(() => {
    const cellOptions: PricingColumnsOptions = {
      tokenUnit,
      priceRate,
      usdExchangeRate,
      showRechargePrice,
      selectedGroup,
      officialPrices,
      officialPricesByVariable,
      layout,
      pricingSource,
      isSuperAdmin,
    }

    let sourceLabel = t('Official price')
    if (pricingSource === 'channel') {
      sourceLabel = isSuperAdmin ? t('Platform price') : t('Price')
    }

    return [
      // Model column
      {
        accessorKey: 'model_name',
        meta: { label: t('Model') },
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title={t('Model')} />
        ),
        cell: ({ row }) => {
          const model = row.original
          // 模型列只渲染模型自己的产品 logo（彩色），不用供应商公司 logo。
          const modelIconKey = resolveModelIconKey(model.icon, model.model_name)
          const modelIcon = modelIconKey ? getLobeIcon(modelIconKey, 14) : null

          return (
            <div className='flex max-w-full min-w-0 items-center gap-2'>
              {modelIcon}
              <span className='text-mono truncate font-mono font-medium'>
                {model.model_name}
              </span>
              <DiscountTag
                model={model}
                officialPrices={cellOptions.officialPrices}
                selectedGroup={cellOptions.selectedGroup}
                className='shrink-0'
              />
            </div>
          )
        },
        minSize: 200,
      },

      // Type column
      {
        accessorKey: 'quota_type',
        header: t('Type'),
        cell: ({ row }) => (
          <ModelBillingModeBadge model={row.original} className='-ml-1.5' />
        ),
        size: 110,
        enableSorting: false,
      },

      // Price column
      {
        accessorKey: 'price',
        meta: { label: t('Price') },
        header: ({ column }) => (
          <div className='flex flex-col items-start gap-0.5'>
            <DataTableColumnHeader column={column} title={t('Price')} />
            <span className='bg-muted text-muted-foreground rounded px-1.5 py-0.5 text-sm font-medium'>
              {sourceLabel}
            </span>
          </div>
        ),
        cell: ({ row }) => (
          <ModelPriceCell
            model={row.original}
            options={cellOptions}
            showOfficialMeta
          />
        ),
        size: 180,
        enableSorting: false,
      },

      // Cached price column (Vercel AI Gateway style)
      {
        id: 'cached_price',
        header: t('Cached'),
        cell: ({ row }) => (
          <CachedPriceCell model={row.original} options={cellOptions} />
        ),
        size: 110,
        enableSorting: false,
      },

      // Vendor column
      {
        accessorKey: 'vendor_name',
        header: t('Vendor'),
        cell: ({ row }) => {
          const model = row.original
          if (!model.vendor_name) {
            return <span className='text-muted-foreground text-sm'>—</span>
          }
          const vendorIcon = model.vendor_icon
            ? getLobeIcon(monoIconName(model.vendor_icon), 12)
            : null
          return (
            <BadgeCell className='gap-1.5'>
              {vendorIcon}
              <StatusBadge
                label={model.vendor_name}
                autoColor={model.vendor_name}
                size='sm'
                copyable={false}
              />
            </BadgeCell>
          )
        },
        size: 130,
        enableSorting: false,
      },

      // Tags column
      {
        accessorKey: 'tags',
        header: t('Tags'),
        cell: ({ row }) => {
          const tags = parseTags(row.original.tags)
          return (
            <BadgeListCell
              items={tags.map((tag) => (
                <StatusBadge
                  key={tag}
                  label={tag}
                  autoColor={tag}
                  size='sm'
                  copyable={false}
                />
              ))}
            />
          )
        },
        size: 140,
        enableSorting: false,
      },

      // Endpoints column
      {
        accessorKey: 'supported_endpoint_types',
        header: t('Endpoints'),
        cell: ({ row }) => {
          const endpoints = row.original.supported_endpoint_types || []
          return (
            <BadgeListCell
              items={endpoints.map((ep) => (
                <StatusBadge
                  key={ep}
                  label={ep}
                  autoColor={ep}
                  size='sm'
                  copyable={false}
                />
              ))}
            />
          )
        },
        size: 130,
        enableSorting: false,
      },

      // Enable Groups column
      {
        accessorKey: 'enable_groups',
        header: t('Groups'),
        cell: ({ row }) => {
          const groups = row.original.enable_groups || []
          return (
            <BadgeListCell
              items={groups.map((group) => (
                <GroupBadge key={group} group={group} size='sm' />
              ))}
              tooltipClassName='max-w-[280px] p-2'
            />
          )
        },
        size: 130,
        enableSorting: false,
      },
    ]
  }, [
    t,
    tokenUnit,
    priceRate,
    usdExchangeRate,
    showRechargePrice,
    selectedGroup,
    officialPrices,
    officialPricesByVariable,
    layout,
    pricingSource,
    isSuperAdmin,
  ])

  return columns
}
