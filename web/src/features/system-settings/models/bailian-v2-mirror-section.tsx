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
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { LoadingState } from '@/components/loading-state'
import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import {
  ChevronLeft,
  ChevronRight,
  RefreshCw,
} from '@/components/ui/hugeicon-adapter'
import { Input } from '@/components/ui/input'
import { BailianV2MirrorCard } from '@/features/channel-settings/components/bailian-v2-mirror-card'
import {
  getBailianV2Matrix,
  syncBailianV2Mirror,
} from '@/features/channel-settings/lib/bailian-v2-mirror'
import { handleServerError } from '@/lib/handle-server-error'
import { requireServerSuccess } from '@/lib/server-error-message'

import {
  SettingsPageActionsPortal,
  SettingsPageTitleStatusPortal,
} from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { BailianV2ConfigForms } from './bailian-v2-config-forms'

/** Cards per page. The published snapshot holds 1600+ specs, so the viewer
 * must page; rendering every card at once left the section blank. */
const PAGE_SIZE = 24

/**
 * Uter-Bailian V2 mirror viewer (design §8, §9, §15.2, §31).
 *
 * 与系统设置其他只读区块共用同一套骨架：页头承载操作与状态，区块内先说明，
 * 再按 loading / error / empty / success 四态渲染，最后接配置表单。
 * L4 overrides 永远独立成行，且不会回退成镜像价格。
 */
export function BailianV2MirrorSection() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const queryKey = ['bailian-v2-matrix']
  const [modelDraft, setModelDraft] = useState('')
  const [modelFilter, setModelFilter] = useState('')
  const [page, setPage] = useState(0)

  const matrix = useQuery({
    queryKey: [...queryKey, modelFilter, page],
    queryFn: async () =>
      requireServerSuccess(
        await getBailianV2Matrix({
          model: modelFilter || undefined,
          limit: PAGE_SIZE,
          offset: page * PAGE_SIZE,
        })
      ),
    refetchOnWindowFocus: false,
  })

  const sync = useMutation({
    mutationFn: () => syncBailianV2Mirror(),
    onSuccess: (result) => {
      if (!result.success) {
        toast.error(result.message || t('Bailian V2: sync failed'))
        return
      }
      toast.success(t('Bailian V2: sync complete'))
      void queryClient.invalidateQueries({ queryKey })
    },
    onError: (error) => handleServerError(error),
  })

  const rows = (matrix.data?.rows ?? []).map((row) => ({
    ...row,
    cells: row.cells ?? [],
    dimensions: row.dimensions ?? {},
  }))
  const overrides = matrix.data?.overrides ?? []
  const l0bEnabled = matrix.data?.l0b_enabled === true
  // Pagination is on the spec axis (API returns total/offset/limit in specs),
  // while `rows` are expanded display cards — one spec can yield several rows
  // for its dimension variants. Mixing the two units made the summary read
  // "1–45 of 826" with a 24-per-page limit. Use the spec-unit limit so first
  // and last stay in the same unit as total.
  const total = matrix.data?.total ?? 0
  const offset = matrix.data?.offset ?? 0
  const limit = matrix.data?.limit ?? PAGE_SIZE
  const pageCount = Math.max(1, Math.ceil(total / limit))
  const firstRow = total === 0 ? 0 : offset + 1
  const lastRow = Math.min(offset + limit, total)

  const applySearch = () => {
    setModelFilter(modelDraft.trim())
    setPage(0)
  }

  const clearSearch = () => {
    setModelDraft('')
    setModelFilter('')
    setPage(0)
  }

  return (
    <>
      <SettingsPageActionsPortal>
        <Button
          size='sm'
          variant='outline'
          disabled={sync.isPending}
          onClick={() => sync.mutate()}
        >
          <RefreshCw data-icon='inline-start' className='size-4' />
          {t('Bailian V2: sync now')}
        </Button>
      </SettingsPageActionsPortal>

      <SettingsPageTitleStatusPortal>
        <StatusBadge
          label={t(
            l0bEnabled
              ? 'Bailian V2: billing source on'
              : 'Bailian V2: billing source off'
          )}
          variant={l0bEnabled ? 'success' : 'neutral'}
          copyable={false}
        />
      </SettingsPageTitleStatusPortal>

      <SettingsSection title={t('Bailian V2 Mirror')}>
        <p className='text-muted-foreground text-sm'>
          {t('Bailian V2: mirror snapshot hint')}
        </p>

        <div className='flex flex-wrap items-center gap-2'>
          <Input
            value={modelDraft}
            onChange={(event) => setModelDraft(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                event.preventDefault()
                applySearch()
              }
            }}
            placeholder={t('Bailian V2: search model')}
            aria-label={t('Bailian V2: search model')}
            className='max-w-xs'
          />
          <Button size='sm' variant='outline' onClick={applySearch}>
            {t('Bailian V2: search')}
          </Button>
          {modelFilter && (
            <Button size='sm' variant='ghost' onClick={clearSearch}>
              {t('Bailian V2: clear search')}
            </Button>
          )}
          {matrix.isSuccess && (
            <span className='text-muted-foreground ms-auto text-sm tabular-nums'>
              {t('Bailian V2: page summary', {
                first: firstRow,
                last: lastRow,
                total,
              })}
            </span>
          )}
        </div>

        {matrix.isLoading && <LoadingState />}

        {matrix.isError && (
          <ErrorState
            title={t('Bailian V2: matrix unavailable')}
            onRetry={() => void matrix.refetch()}
          />
        )}

        {matrix.isSuccess && rows.length === 0 && (
          <EmptyState
            title={t(
              modelFilter
                ? 'Bailian V2: no model match'
                : 'Bailian V2: no published snapshot'
            )}
          />
        )}

        {matrix.isSuccess && rows.length > 0 && (
          <div className='grid gap-4 xl:grid-cols-2'>
            {rows.map((row) => {
              const rowOverrides = overrides.filter(
                (override) => override.entryId === row.cells[0]?.entryId
              )
              return (
                <BailianV2MirrorCard
                  key={row.specId || row.modelId}
                  row={row}
                  overrideViews={rowOverrides}
                />
              )
            })}
          </div>
        )}

        {matrix.isSuccess && pageCount > 1 && (
          <div className='flex flex-wrap items-center justify-end gap-2'>
            <Button
              size='sm'
              variant='outline'
              disabled={page <= 0}
              onClick={() => setPage((current) => Math.max(0, current - 1))}
            >
              <ChevronLeft data-icon='inline-start' className='size-4' />
              {t('Bailian V2: previous page')}
            </Button>
            <span className='text-muted-foreground text-sm tabular-nums'>
              {t('Bailian V2: page number', {
                page: page + 1,
                pages: pageCount,
              })}
            </span>
            <Button
              size='sm'
              variant='outline'
              disabled={page + 1 >= pageCount}
              onClick={() =>
                setPage((current) => Math.min(pageCount - 1, current + 1))
              }
            >
              {t('Bailian V2: next page')}
              <ChevronRight data-icon='inline-end' className='size-4' />
            </Button>
          </div>
        )}

        <BailianV2ConfigForms
          entryIds={rows.flatMap((row) =>
            row.cells.map((cell) => cell.entryId).filter(Boolean)
          )}
          onSaved={() => void queryClient.invalidateQueries({ queryKey })}
        />
      </SettingsSection>
    </>
  )
}
