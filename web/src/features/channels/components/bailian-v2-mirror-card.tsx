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
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Text } from '@/design-system'
import { cn } from '@/lib/utils'

import type {
  BailianV2DisplayCell,
  BailianV2DisplayRow,
} from '../lib/bailian-v2-mirror'

/**
 * V2 mirror card matrix (design §8). Each cell renders the mirrored published
 * value verbatim. The five states are mutually exclusive; NOT_AVAILABLE shows
 * a dash and never a derived or zero price.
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
    <Card className={cn('gap-2', props.className)}>
      <CardHeader className="flex flex-wrap items-center gap-2">
        <Text className="text-sm font-medium">{row.modelId}</Text>
        <Badge variant="secondary">{row.region}</Badge>
        <Badge variant="outline">{row.scope}</Badge>
      </CardHeader>
      <CardContent className="flex flex-col gap-2">
        {dimensionLabels.length > 0 && (
          <Text className="text-xs text-muted-foreground">
            {dimensionLabels.join(' · ')}
          </Text>
        )}
        <div className="grid grid-cols-2 gap-2">
          {row.cells.map((cell) => (
            <BailianV2CellView key={`${cell.entryId}-${cell.itemKey}`} cell={cell} />
          ))}
        </div>
        {props.overrideViews && props.overrideViews.length > 0 && (
          <div className="flex flex-wrap items-center gap-2 border-t pt-2">
            <Text className="text-2xs text-muted-foreground">
              {t('Bailian V2: uter price line')}
            </Text>
            {props.overrideViews.map((override) => (
              <Badge key={`${override.entryId}-${override.mode}`} variant="secondary">
                {override.displayText}
              </Badge>
            ))}
          </div>
        )}
      </CardContent>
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
    <div className="flex flex-col gap-0.5 rounded-md border px-2 py-1">
      <Text className="text-xs text-muted-foreground">{cell.itemKey}</Text>
      <Text
        className={cn(
          'text-sm font-medium',
          cell.cellState === 'NOT_AVAILABLE' && 'text-muted-foreground',
        )}
      >
        {display}
        {cell.cellState === 'VERIFIED' && cell.unit
          ? ` ${cell.unit}`
          : ''}
      </Text>
      {note && <Text className="text-2xs text-muted-foreground">{note}</Text>}
    </div>
  )
}
