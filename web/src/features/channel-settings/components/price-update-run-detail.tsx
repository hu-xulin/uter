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
import { FileDiff } from '@/components/ui/hugeicon-adapter'
import { useTranslation } from 'react-i18next'

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'

import {
  getChannelPriceUpdateRuns,
  getPriceUpdateRunDetail,
  type PriceUpdateEvidenceView,
} from '../api'
import { formatBeijingTime } from './price-update-overview-utils'

function evidenceLabel(
  evidence: PriceUpdateEvidenceView,
  t: (key: string) => string
): string {
  const parts: string[] = []
  if (evidence.official_evidence_id) {
    parts.push(`${t('Official evidence')}: ${evidence.official_evidence_id}`)
  }
  if (evidence.purchase_evidence_id) {
    parts.push(`${t('Purchase evidence')}: ${evidence.purchase_evidence_id}`)
  }
  return parts.join(' · ') || t('No evidence recorded')
}

interface DetailProps {
  channelId: number
}

export function PriceUpdateRunDetailPanel({ channelId }: DetailProps) {
  const { t } = useTranslation()
  const runsQuery = useQuery({
    queryKey: ['channel-setting-price-update-runs', channelId],
    queryFn: () => getChannelPriceUpdateRuns(channelId),
    enabled: channelId > 0,
    refetchInterval: 60_000,
  })
  const runs = runsQuery.data?.items ?? []
  const selected =
    runs.find((run) =>
      [
        'AWAITING_APPROVAL',
        'PARTIALLY_COMPLETED',
        'FAILED',
        'BLOCKED',
      ].includes(run.status)
    ) ?? runs[0]
  const detailQuery = useQuery({
    queryKey: ['channel-setting-price-update-run-detail', selected?.run_id],
    queryFn: () => getPriceUpdateRunDetail(selected?.run_id ?? ''),
    enabled: Boolean(selected?.run_id),
  })
  const detail = detailQuery.data

  if (runsQuery.isLoading || detailQuery.isLoading) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>{t('Auto-update run detail')}</CardTitle>
        </CardHeader>
        <CardContent className='text-muted-foreground text-sm'>
          {t('Loading...')}
        </CardContent>
      </Card>
    )
  }
  if (runsQuery.isError || detailQuery.isError || !detail) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>{t('Auto-update run detail')}</CardTitle>
        </CardHeader>
        <CardContent className='text-muted-foreground text-sm'>
          {t('No run records')}
        </CardContent>
      </Card>
    )
  }

  const snapshot = detail.snapshot
  return (
    <Card>
      <CardHeader>
        <CardTitle className='flex items-center gap-2'>
          <FileDiff className='size-4' aria-hidden='true' />
          {t('Auto-update run detail')}
        </CardTitle>
      </CardHeader>
      <CardContent className='space-y-4 text-sm'>
        <section className='space-y-1 rounded-lg border p-3'>
          <div className='font-medium'>{t('Run detail')}</div>
          <div className='text-muted-foreground'>
            {detail.run.run_id} · {t('Status')}: {detail.run.status} ·{' '}
            {t('Task')}: {detail.run.task_id || '-'} ·{' '}
            {t('Created (Beijing time)')}:{' '}
            {formatBeijingTime(detail.run.created_at)}
          </div>
          {detail.run.failed_stage ? (
            <div className='text-destructive'>
              {t('Failed stage')}: {detail.run.failed_stage} /{' '}
              {detail.run.error_code}
            </div>
          ) : null}
        </section>

        {snapshot ? (
          <section className='space-y-1 rounded-lg border p-3'>
            <div className='font-medium'>{t('Config snapshot')}</div>
            <div className='text-muted-foreground break-all'>
              {Object.entries(snapshot)
                .filter(([key]) => key !== 'run_id' && key !== 'channel_id')
                .map(([key, value]) => `${key}: ${value || '-'}`)
                .join('  ·  ')}
            </div>
          </section>
        ) : null}

        <section className='space-y-1 rounded-lg border p-3'>
          <div className='font-medium'>{t('Diff details')}</div>
          {detail.changes.length ? (
            <ul className='text-muted-foreground space-y-1'>
              {detail.changes.map((change) => (
                <li
                  key={JSON.stringify([
                    change.run_id,
                    change.model_id,
                    change.dimension,
                    change.change_type,
                    change.old_value,
                    change.new_value,
                  ])}
                >
                  {change.model_id} · {change.change_type} ·{' '}
                  {change.dimension || '-'} · {change.old_value || '-'} →{' '}
                  {change.new_value || '-'} · {t('Ratio')}:{' '}
                  {change.change_ratio || '-'}
                </li>
              ))}
            </ul>
          ) : (
            <div className='text-muted-foreground'>
              {t('No changes recorded')}
            </div>
          )}
        </section>

        <section className='space-y-1 rounded-lg border p-3'>
          <div className='font-medium'>{t('Evidence chain')}</div>
          {detail.evidence.length ? (
            <ul className='text-muted-foreground space-y-1'>
              {detail.evidence.map((evidence) => (
                <li key={`${evidence.model_id}-${evidence.dimension_key}`}>
                  {evidence.model_id} · {evidenceLabel(evidence, t)} ·{' '}
                  {t('Official status')}: {evidence.official_status || '-'} ·{' '}
                  {t('Purchase status')}: {evidence.purchase_status || '-'}
                </li>
              ))}
            </ul>
          ) : (
            <div className='text-muted-foreground'>
              {t('No evidence recorded')}
            </div>
          )}
        </section>

        <section className='space-y-1 rounded-lg border p-3'>
          <div className='font-medium'>{t('B2B / B2C calculation')}</div>
          {detail.calculation.length ? (
            <ul className='text-muted-foreground space-y-1'>
              {detail.calculation.map((calc) => (
                <li key={`${calc.model_id}-${calc.dimension_key}`}>
                  {calc.model_id} · {t('Uter original price')} {t('Input')}/{t('Output')}:{' '}
                  {calc.official_input_usd || '-'}/
                  {calc.official_output_usd || '-'} · {t('Channel')}:{' '}
                  {calc.channel_input_usd || '-'}/
                  {calc.channel_output_usd || '-'} · {t('Sale')}:{' '}
                  {calc.sale_input_usd || '-'}/{calc.sale_output_usd || '-'} ·{' '}
                  {t('Purchase')}: {calc.purchase_input_usd || '-'}/
                  {calc.purchase_output_usd || '-'} · {t('Rule version')}:{' '}
                  {calc.rule_version || '-'} · {t('Pricing version')}:{' '}
                  {calc.pricing_version || '-'}
                </li>
              ))}
            </ul>
          ) : (
            <div className='text-muted-foreground'>
              {t('No calculation recorded')}
            </div>
          )}
        </section>

        <section className='space-y-1 rounded-lg border p-3'>
          <div className='font-medium'>{t('Impacted models')}</div>
          <div className='text-muted-foreground break-all'>
            {detail.impacted_models.join(' · ') || '-'}
          </div>
        </section>

        <section className='space-y-1 rounded-lg border p-3'>
          <div className='font-medium'>{t('Approval risks')}</div>
          <div className='text-muted-foreground break-all'>
            {detail.risks.join(' · ') || t('No risk flags')}
          </div>
        </section>
      </CardContent>
    </Card>
  )
}
