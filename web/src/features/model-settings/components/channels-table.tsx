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
import { getRouteApi, useNavigate } from '@tanstack/react-router'
import type { ColumnDef } from '@tanstack/react-table'
import { MoreHorizontal } from '@/components/ui/hugeicon-adapter'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import {
  DataTablePage,
  DataTableBulkActions,
  useDataTable,
} from '@/components/data-table'
import { ErrorState } from '@/components/error-state'
import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { ChannelTypeLogo } from '@/features/channel-settings/components/channel-type-badge'
import { CHANNEL_TYPE_OPTIONS } from '@/features/channel-settings/constants'
import { getChannelTypeLabel } from '@/features/channel-settings/lib/channel-utils'
import { useTableUrlState } from '@/hooks/use-table-url-state'
import { formatTimestampToDate } from '@/lib/format'
import {
  createServerError,
  getServerMessage,
} from '@/lib/server-error-message'

import { searchModelSettingChannels } from '../api'
import type { ModelSettingChannel } from '../types'

const route = getRouteApi('/_authenticated/system-settings/model-settings/$section')

/**
 * Channel tab of Model Settings. Lists the channels configured in Channel
 * Settings (channel_settings) with the same data-fetching shape as the Vendors
 * tab: a model-setting scoped search endpoint, server-side keyword/type
 * filters, and a server-computed linked-model count. Channel CRUD itself lives
 * in Channel Settings, so the edit actions navigate there rather than
 * duplicating its wizard.
 */
export function ChannelsTable() {
  const { t } = useTranslation()
  const navigate = useNavigate()

  const state = useTableUrlState({
    search: route.useSearch(),
    navigate: route.useNavigate(),
    pagination: {
      pageKey: 'cPage',
      pageSizeKey: 'cPageSize',
      defaultPage: 1,
      defaultPageSize: 10,
    },
    globalFilter: { enabled: true, key: 'cFilter' },
    columnFilters: [
      { columnId: 'type', searchKey: 'cType', type: 'array' },
    ],
  })

  const typeFilter = (
    state.columnFilters.find((filter) => filter.id === 'type')?.value as
      | string[]
      | undefined
  )?.[0]
  const selectedType =
    typeFilter && typeFilter !== 'all' ? Number(typeFilter) : undefined

  const params = useMemo(
    () => ({
      keyword: state.globalFilter,
      type: selectedType,
      p: state.pagination.pageIndex + 1,
      page_size: state.pagination.pageSize,
    }),
    [
      state.globalFilter,
      selectedType,
      state.pagination.pageIndex,
      state.pagination.pageSize,
    ]
  )

  const query = useQuery({
    queryKey: ['model-settings', 'channels', params],
    queryFn: async () => {
      const response = await searchModelSettingChannels(params)
      if (!response.success) {
        throw createServerError(response, t('Failed to load channels'))
      }
      return response.data
    },
  })

  const openChannelSettings = useMemo(
    () => (name?: string) =>
      void navigate({
        to: '/system-settings/channel-settings',
        search: { filter: name ?? '' },
      }),
    [navigate]
  )

  const openModelsForChannel = useMemo(
    () => (name: string) =>
      void navigate({
        to: '/system-settings/model-settings/$section',
        params: { section: 'metadata' },
        search: { channel: [name], page: 1 },
      }),
    [navigate]
  )

  const columns: ColumnDef<ModelSettingChannel>[] = [
    {
      id: 'select',
      enableHiding: false,
      enableSorting: false,
      size: 40,
      header: ({ table }) => (
        <Checkbox
          checked={table.getIsAllPageRowsSelected()}
          indeterminate={table.getIsSomePageRowsSelected()}
          onCheckedChange={(checked) =>
            table.toggleAllPageRowsSelected(Boolean(checked))
          }
          aria-label={t('Select all')}
        />
      ),
      cell: ({ row }) => (
        <Checkbox
          checked={row.getIsSelected()}
          onCheckedChange={(checked) => row.toggleSelected(Boolean(checked))}
          aria-label={t('Select {{name}}', { name: row.original.name })}
        />
      ),
    },
    {
      accessorKey: 'name',
      header: t('Channel'),
      enableHiding: false,
      size: 250,
      meta: { mobileTitle: true },
      cell: ({ row }) => (
        <div className='flex min-w-0 items-center gap-2'>
          <span className='flex size-7 shrink-0 items-center justify-center'>
            <ChannelTypeLogo type={row.original.type} size={24} />
          </span>
          <Button
            variant='link'
            size='inline'
            className='text-foreground min-w-0 justify-start text-left'
            title={row.original.name}
            onClick={() => openChannelSettings(row.original.name)}
          >
            <span className='max-w-72 truncate'>{row.original.name}</span>
          </Button>
        </div>
      ),
    },
    {
      accessorKey: 'type',
      header: t('Channel type'),
      size: 140,
      cell: ({ row }) => (
        <StatusBadge label={t(getChannelTypeLabel(row.original.type))} variant='neutral' size='sm' />
      ),
      meta: { mobileBadge: true },
    },
    {
      accessorKey: 'remark',
      header: t('Description'),
      size: 300,
      cell: ({ row }) => (
        <p
          className='text-muted-foreground line-clamp-2 max-w-lg break-words whitespace-normal'
          title={row.original.remark}
        >
          {row.original.remark || '—'}
        </p>
      ),
    },
    {
      id: 'linked_models',
      header: t('Linked models'),
      size: 160,
      cell: ({ row }) => (
        <Button
          variant='link'
          size='inline'
          className='tabular-nums'
          onClick={() => openModelsForChannel(row.original.name)}
        >
          {row.original.model_count}
        </Button>
      ),
    },
    {
      accessorKey: 'id',
      header: t('ID'),
      size: 80,
    },
    {
      accessorKey: 'created_time',
      header: t('Created At'),
      cell: ({ row }) => formatTimestampToDate(row.original.created_time),
    },
    {
      id: 'actions',
      header: t('Actions'),
      enableHiding: false,
      size: 70,
      cell: ({ row }) => (
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button variant='ghost' size='icon' aria-label={t('Open menu')} />
            }
          >
            <MoreHorizontal className='size-4.5' />
          </DropdownMenuTrigger>
          <DropdownMenuContent align='end'>
            <DropdownMenuItem onClick={() => openChannelSettings(row.original.name)}>
              {t('Edit in Channel Settings')}
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      ),
    },
  ]

  const { table } = useDataTable({
    data: query.data?.items ?? [],
    columns,
    totalCount: query.data?.total ?? 0,
    getRowId: (channel) => String(channel.id),
    ...state,
    enableRowSelection: true,
    manualPagination: true,
    manualFiltering: true,
    initialColumnVisibility: {
      id: false,
      created_time: false,
    },
  })

  const typeFilterOptions = useMemo(
    () => [
      { label: t('All Channels'), value: 'all' },
      ...CHANNEL_TYPE_OPTIONS.map((option) => ({
        label: t(option.label),
        value: String(option.value),
      })),
    ],
    [t]
  )

  if (query.isError) {
    return (
      <ErrorState
        description={
          getServerMessage(query.error) ?? t('Failed to load channels')
        }
        onRetry={() => void query.refetch()}
      />
    )
  }

  return (
    <DataTablePage
      showMobileBulkActions
      mobileProps={{ enableRowSelection: true }}
      table={table}
      columns={columns}
      isLoading={query.isLoading}
      isFetching={query.isFetching}
      emptyTitle={t('No channels found')}
      emptyDescription={t('Add a channel or adjust your search.')}
      applyHeaderSize
      toolbarProps={{
        searchPlaceholder: t('Search channels by name or type'),
        searchDebounceMs: 300,
        filters: [
          {
            columnId: 'type',
            title: t('Channel type'),
            singleSelect: true,
            options: typeFilterOptions,
          },
        ],
      }}
      bulkActions={
        <DataTableBulkActions table={table} entityName={t('channel')}>
          <Button
            variant='outline'
            size='sm'
            onClick={() => openChannelSettings()}
          >
            {t('Manage channels')}
          </Button>
        </DataTableBulkActions>
      }
    />
  )
}
