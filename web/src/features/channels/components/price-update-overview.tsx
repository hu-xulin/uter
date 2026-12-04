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
import { Activity, AlertTriangle, CheckCircle2, Clock3, Hourglass } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'

import { getPriceUpdateOverview, type PriceUpdateOverview } from '../api'

// All timestamps are displayed in Beijing time (UTC+8) per chapter 15 §15.13.D;
// the database keeps the project-standard Unix seconds unchanged.
export function formatBeijingTime(unixSeconds: number): string {
  if (!unixSeconds) return '-'
  return new Intl.DateTimeFormat('zh-CN', {
    timeZone: 'Asia/Shanghai',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  }).format(new Date(unixSeconds * 1000))
}

interface MetricProps {
  label: string
  value: number | string
  icon: React.ReactNode
  tone?: 'default' | 'warning' | 'danger' | 'success'
}

function Metric({ label, value, icon, tone = 'default' }: MetricProps) {
  const toneClass =
    tone === 'danger'
      ? 'text-destructive'
      : tone === 'warning'
        ? 'text-warning'
        : tone === 'success'
          ? 'text-success'
          : 'text-foreground'
  return (
    <div className="flex items-center gap-3 rounded-lg border border-border p-3">
      <span className={toneClass} aria-hidden="true">
        {icon}
      </span>
      <div className="min-w-0">
        <div className={`text-lg font-semibold ${toneClass}`}>{value}</div>
        <div className="truncate text-xs text-muted-foreground">{label}</div>
      </div>
    </div>
  )
}

export function PriceUpdateOverviewPanel() {
  const { t } = useTranslation()
  const { data, isLoading, isError } = useQuery<PriceUpdateOverview>({
    queryKey: ['price-update-overview'],
    queryFn: getPriceUpdateOverview,
    refetchInterval: 60_000,
  })

  if (isLoading) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>{t('Auto-update overview')}</CardTitle>
        </CardHeader>
        <CardContent className="text-sm text-muted-foreground">{t('Loading...')}</CardContent>
      </Card>
    )
  }
  if (isError || !data) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>{t('Auto-update overview')}</CardTitle>
        </CardHeader>
        <CardContent className="text-sm text-destructive">
          {t('Failed to load auto-update overview')}
        </CardContent>
      </Card>
    )
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Activity className="size-4" aria-hidden="true" />
          {t('Auto-update overview')}
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <div className="grid grid-cols-2 gap-3 md:grid-cols-3">
          <Metric
            label={t('Last run (Beijing time)')}
            value={formatBeijingTime(data.last_run_at)}
            icon={<Clock3 className="size-4" aria-hidden="true" />}
          />
          <Metric
            label={t('Running')}
            value={data.running_runs}
            icon={<Activity className="size-4" aria-hidden="true" />}
          />
          <Metric
            label={t('Awaiting approval')}
            value={data.awaiting_approval}
            icon={<Hourglass className="size-4" aria-hidden="true" />}
            tone="warning"
          />
          <Metric
            label={t('Completed')}
            value={data.completed_runs}
            icon={<CheckCircle2 className="size-4" aria-hidden="true" />}
            tone="success"
          />
          <Metric
            label={t('Failed')}
            value={data.failed_runs + data.blocked_runs + data.invalidated_runs}
            icon={<AlertTriangle className="size-4" aria-hidden="true" />}
            tone="danger"
          />
          <Metric
            label={t('Cache invalidation pending')}
            value={data.cache_invalidation_pending}
            icon={<Clock3 className="size-4" aria-hidden="true" />}
            tone={data.cache_invalidation_pending > 0 ? 'warning' : 'default'}
          />
        </div>
        <p className="text-xs text-muted-foreground">
          {t('Status counts')}:{' '}
          {Object.entries(data.status_counts ?? {})
            .map(([status, count]) => `${status}: ${count}`)
            .join('  ·  ') || '-'}
        </p>
      </CardContent>
    </Card>
  )
}
