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
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Text } from '@/design-system'
import { cn } from '@/lib/utils'

import type {
  BailianV2DisplayCell,
  BailianV2DisplayRow,
} from '../lib/bailian-v2-mirror'

/**
 * V2 mirror card matrix (design §8, §23, §31).
 *
 * 结构与系统设置其他数据卡片一致：CardHeader 放身份与分类，CardContent
 * 用 label/value 成对行展示数据，CardFooter 放独立的价格覆盖信息。
 * 价格类值统一右对齐 + 等宽数字；NOT_AVAILABLE 只显示短横线。
 */
export function BailianV2MirrorCard(props: {
  row: BailianV2DisplayRow
  /** L4 overrides rendered on their own line; never a mirror-price fallback. */
  overrideViews?: { entryId: string; displayText: string; mode: string }[]
  className?: string
}) {
  const { t } = useTranslation()
  const row = props.row
  const dimensionLabels = Object.entries(row.dimensions)
    .filter(([, value]) => value && value !== 'not_applicable')
    .map(([key, value]) => `${key}: ${value}`)

  return (
    <Card className={cn('gap-0', props.className)}>
      <CardHeader className='flex flex-row flex-wrap items-center justify-between gap-2 border-b pb-3'>
        <div className='min-w-0'>
          <CardTitle className='truncate font-mono'>{row.modelId}</CardTitle>
          <CardDescription>{row.scope}</CardDescription>
        </div>
        <Badge variant='secondary'>{row.region}</Badge>
      </CardHeader>

      <CardContent className='flex flex-col gap-3'>
        {dimensionLabels.length > 0 && (
          <Text className='text-muted-foreground text-sm'>
            {dimensionLabels.join(' · ')}
          </Text>
        )}

        <div className='divide-y rounded-lg border'>
          {row.cells.map((cell) => (
            <BailianV2CellView
              key={`${cell.entryId}-${cell.itemKey}`}
              cell={cell}
            />
          ))}
        </div>
      </CardContent>

      {props.overrideViews && props.overrideViews.length > 0 && (
        <CardFooter className='flex-wrap justify-between gap-2 py-3'>
          <Text className='text-muted-foreground text-sm'>
            {t('Bailian V2: uter price line')}
          </Text>
          <div className='flex flex-wrap items-center gap-1.5'>
            {props.overrideViews.map((override) => (
              <Badge
                key={`${override.entryId}-${override.mode}`}
                variant='secondary'
              >
                {override.displayText}
              </Badge>
            ))}
          </div>
        </CardFooter>
      )}
    </Card>
  )
}

function BailianV2CellView(props: { cell: BailianV2DisplayCell }) {
  const { t } = useTranslation()
  const cell = props.cell
  let display = cell.displayText
  let note = ''
  switch (cell.cellState) {
    case 'NOT_AVAILABLE':
      display = '-'
      note = t('Bailian V2: not provided officially')
      break
    case 'FREE':
      display = t('Bailian V2: free')
      note = cell.displayNote
      break
    case 'NOT_CHARGED':
      display = t('Bailian V2: not charged')
      note = cell.displayNote
      break
    case 'REFERENCE':
      note = t('Bailian V2: see referenced table')
      break
    default:
      note = cell.displayNote
  }

  return (
    <div className='grid grid-cols-[minmax(0,1fr)_auto] items-center gap-3 px-3 py-2'>
      <div className='min-w-0 space-y-0.5'>
        <Text className='text-muted-foreground text-sm'>{cell.itemKey}</Text>
        {note && <Text className='text-muted-foreground text-sm'>{note}</Text>}
      </div>
      <Text
        className={cn(
          'text-right font-mono text-sm font-medium tabular-nums',
          cell.cellState === 'NOT_AVAILABLE' && 'text-muted-foreground'
        )}
      >
        {display}
        {cell.cellState === 'VERIFIED' && cell.unit ? ` ${cell.unit}` : ''}
      </Text>
    </div>
  )
}
