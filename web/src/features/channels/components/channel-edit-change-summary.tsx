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

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'

import { deriveChangeImpacts, targetLabelKey } from '../lib/edit-change-impact'

type ChannelEditChangeSummaryProps = {
  dirtyFields?: Readonly<Record<string, unknown>>
  isEditing: boolean
}

/**
 * Phase 5 §2.4/§2.5 — review-step change summary.
 *
 * Rendered only when editing an existing channel with real dirty fields.
 * The downstream impact list is derived from the actual field dependency map;
 * fields without a known dependency are intentionally omitted.
 */
export function ChannelEditChangeSummary(props: ChannelEditChangeSummaryProps) {
  const { t } = useTranslation()
  const impacts = deriveChangeImpacts(props.dirtyFields)

  if (!props.isEditing || impacts.length === 0) return null

  const changedLabels = impacts.map((impact) => t(impact.labelKey))

  return (
    <Alert variant='warning' role='status' className='space-y-2'>
      <AlertTitle>{t('Changed Fields')}</AlertTitle>
      <AlertDescription className='space-y-2'>
        <p>
          {t('Changed fields: {{fields}}', {
            fields: changedLabels.join(', '),
          })}
        </p>
        <ul className='space-y-1 text-xs'>
          {impacts.map((impact) => (
            <li key={impact.field}>
              {`${t(impact.labelKey)} → ${impact.targets
                .map((target) => t(targetLabelKey(target)))
                .join(', ')}`}
            </li>
          ))}
        </ul>
      </AlertDescription>
    </Alert>
  )
}
