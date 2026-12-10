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
import { useIsMutating } from '@tanstack/react-query'
import { Plus } from '@/components/ui/hugeicon-adapter'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { SectionPageLayout } from '@/components/layout'
import { Button } from '@/components/ui/button'

import { BillingProbeSettingsCard } from './components/billing-probe-settings-card'
import { UpstreamMonitorMutateDrawer } from './components/upstream-monitor-mutate-drawer'
import { UpstreamMonitorTable } from './components/upstream-monitor-table'
import {
  BILLING_PROBE_SAVE_MUTATION_KEY,
  BILLING_PROBE_SETTINGS_FORM_ID,
} from './lib/upstream-monitor-actions'
import type { UpstreamMonitorTask } from './types'

export function UpstreamMonitor() {
  const { t } = useTranslation()
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [currentRow, setCurrentRow] = useState<
    UpstreamMonitorTask | undefined
  >()
  const [refreshTrigger, setRefreshTrigger] = useState(0)
  // 保存按钮移到页头后仍须反映卡片里真实的保存中状态。
  const pendingSaves = useIsMutating({
    mutationKey: BILLING_PROBE_SAVE_MUTATION_KEY,
  })
  const isSavingSettings = pendingSaves > 0

  const handleCreate = () => {
    setCurrentRow(undefined)
    setDrawerOpen(true)
  }

  const handleEdit = (task: UpstreamMonitorTask) => {
    setCurrentRow(task)
    setDrawerOpen(true)
  }

  return (
    <>
      <SectionPageLayout fixedContent>
        <SectionPageLayout.Title>
          {t('Upstream Monitor')}
          <p className='text-muted-foreground mt-1 text-sm font-normal'>
            {t(
              'Continuously probe upstream endpoints for availability, speed, authenticity and billing honesty.'
            )}
          </p>
        </SectionPageLayout.Title>
        <SectionPageLayout.Actions>
          <Button size='sm' onClick={handleCreate}>
            <Plus className='size-4' />
            {t('Add monitor')}
          </Button>
          <Button
            type='submit'
            form={BILLING_PROBE_SETTINGS_FORM_ID}
            className='rounded-(--ds-radius-lg)'
            disabled={isSavingSettings}
          >
            {isSavingSettings ? t('Saving...') : t('Save')}
          </Button>
        </SectionPageLayout.Actions>
        {/* 内容容器的 overflow-y-auto 会把水平方向也计算为 auto；下方 div 的
            px-1 让紧贴边缘的 2px 焦点环完整落在滚动内容区内，不被裁掉竖边。 */}
        <SectionPageLayout.Content>
          <div className='mx-auto h-full min-h-0 w-full max-w-7xl space-y-4 overflow-y-auto px-1'>
            <BillingProbeSettingsCard />
            <div key={refreshTrigger}>
              <UpstreamMonitorTable
                onEdit={handleEdit}
                refreshTrigger={refreshTrigger}
              />
            </div>
          </div>
        </SectionPageLayout.Content>
      </SectionPageLayout>
      <UpstreamMonitorMutateDrawer
        key={drawerOpen ? (currentRow?.id ?? 'new') : 'closed'}
        open={drawerOpen}
        onOpenChange={(open) => {
          setDrawerOpen(open)
          if (!open) setRefreshTrigger((value) => value + 1)
        }}
        currentRow={currentRow}
      />
    </>
  )
}
