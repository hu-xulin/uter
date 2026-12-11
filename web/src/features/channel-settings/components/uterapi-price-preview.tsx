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
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { Label } from '@/components/ui/label'

import { getUterAPIPricePreview } from '../api'
import { CHANNEL_TYPES, usesSixPricePreview } from '../constants'
import { filterPricingRowsToSelectedModels } from '../lib/model-mapping-validation'
import {
  PricePreviewTable,
  SixPricePreviewTable,
} from './fetched-price-preview'

type UterApiPricePreviewProps = {
  /** Upstream billing group key; empty until the operator picks one. */
  group: string
  /** 1001 = Uter-API; 1002/1003/1004 = branded six-price preview. */
  channelType?: number
  enabled?: boolean
  /**
   * Models the operator currently serves. When provided, the catalogue view
   * is restricted to these names so a freshly selected model that has not been
   * persisted yet still shows its preview price. Omit to show the whole group.
   */
  models?: string[]
}

/**
 * Preview of the official and channel prices a Uter-API group publishes. The
 * data is derived from the public catalogue and is read-only; the channel's
 * authoritative sync and verification still happen when the operator saves.
 *
 * Used both by the creation wizard and by the edit drawer: in edit mode a
 * newly selected model has no persisted price row yet, so the saved-channel
 * preview alone would hide it. Restricting the catalogue view to the current
 * selection keeps that model's price visible without writing any row.
 */
export function UterApiPricePreview({
  group,
  channelType,
  enabled = true,
  models,
}: UterApiPricePreviewProps) {
  const { t } = useTranslation()
  const active = enabled && group.trim() !== ''
  const query = useQuery({
    queryKey: ['channel-setting-uterapi-price-preview', channelType, group],
    queryFn: () => getUterAPIPricePreview(group, channelType),
    enabled: active,
    retry: false,
    meta: { errorToast: false },
  })
  const items = useMemo(() => {
    const rows = query.data?.data?.items ?? []
    // 只有显式传入 models 时才按选中集合裁剪；缺省时保持旧的整目录行为。
    // 这里不能直接用 filterPricingRowsToSelectedModels：那个helper在选中集合
    // 为空时返回全部行（供创建向导的「尚未选择」态使用），而编辑态一旦显式
    // 传入空集合，就意味着用户清空了模型，必须显示空，不能回退到整目录。
    if (models === undefined) return rows
    const selected = new Set(
      models.map((name) => String(name).trim()).filter(Boolean)
    )
    if (selected.size === 0) return []
    return filterPricingRowsToSelectedModels(rows, models)
  }, [query.data?.data?.items, models])

  // 表头不随数据状态消失：五个优特渠道在「价格与定价」里必须先看到完整列
  // 口径。状态提示只作为补充信息放在表格上方，绝不替代表格本身。
  let notice: React.ReactNode
  if (!active) {
    notice = (
      <p className='text-muted-foreground text-sm'>
        {t('Choose a billing group to preview its prices.')}
      </p>
    )
  } else if (query.isFetching) {
    notice = <p className='text-muted-foreground text-sm'>{t('Loading...')}</p>
  } else if (query.isError) {
    notice = (
      <p className='text-muted-foreground rounded-lg border border-dashed p-4 text-sm'>
        {t('Could not preview prices for this group.')}
      </p>
    )
  } else if (items.length === 0) {
    notice = (
      <p className='text-muted-foreground rounded-lg border border-dashed p-4 text-sm'>
        {t('No published prices for this group.')}
      </p>
    )
  } else {
    notice = null
  }
  const table = usesSixPricePreview(channelType) ? (
    <SixPricePreviewTable items={items} channelType={channelType} />
  ) : (
    <PricePreviewTable items={items} />
  )

  // The preview is shared by the Uter-API / Uter-Router / Uter-Claude / Uter-GPT
  // brands. Name the catalogue after the channel actually being configured:
  // hardcoding "Uter-API" made the 优特-Claude wizard claim it was reading the
  // Uter-API catalogue, even though these are distinct channels.
  const catalogBrand = t(
    CHANNEL_TYPES[channelType as keyof typeof CHANNEL_TYPES] ?? 'Uter-API'
  )

  const preview = query.data?.data
  // An operator can select a model that the upstream catalogue does not price
  // (custom model, revoked group authorization, stale catalogue). The table
  // intentionally lists only priced rows, so surface the gap explicitly;
  // otherwise the operator cannot tell why a selected model has no price.
  // 只有在目录价格真正加载成功后，缺价警告才有意义。加载中 / 失败时 items
  // 为空或为旧值，若照常计算会把全部选中模型误判成「无价」，给用户错误信号
  // （编辑器刚打开、上游尚未返回时尤其明显）。与 notice 的状态分支保持同一门禁。
  const priceCatalogReady =
    !query.isFetching && !query.isError && query.data?.data != null
  const selectedNames = new Set(
    (models ?? []).map((name) => String(name).trim()).filter(Boolean)
  )
  const missingPriceCount = priceCatalogReady
    ? [...selectedNames].filter(
        (name) => !items.some((row) => row.model_name === name)
      ).length
    : 0
  return (
    <section className='space-y-2' aria-live='polite'>
      {missingPriceCount > 0 ? (
        <p className='border-warning-soft bg-warning-soft text-warning-soft-foreground rounded-lg border p-2 text-sm'>
          {t('Selected models without a price: {{count}}', {
            count: missingPriceCount,
          })}
        </p>
      ) : null}
      <div>
        <Label>{t('Fetched prices')}</Label>
        <p className='text-muted-foreground text-sm'>
          {t(
            'Official and channel prices from the {{channel}} catalog for the selected group.',
            { channel: catalogBrand }
          )}
        </p>
        {preview ? (
          <>
            <p className='text-muted-foreground text-sm'>
              {t('Group')}: {preview.group_name || preview.group} · {t('Ratio')}
              : {preview.ratio}
            </p>
            {preview.authenticated === false ? (
              <p className='border-warning-soft bg-warning-soft text-warning-soft-foreground rounded-lg border p-2 text-sm'>
                {t(
                  'Public catalog reference prices: no upstream credential was available, so model availability is unverified.'
                )}
              </p>
            ) : null}
          </>
        ) : null}
      </div>
      {notice}
      {table}
    </section>
  )
}
