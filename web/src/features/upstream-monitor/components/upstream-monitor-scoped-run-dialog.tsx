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
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'

import type { UpstreamMonitorTask } from '../types'

export type UpstreamMonitorScopedRunDialogProps = {
  task: UpstreamMonitorTask | null
  open: boolean
  onOpenChange: (open: boolean) => void
  pending?: boolean
  onRun: (taskId: number, models: string[]) => void
}

/**
 * 一次性「仅测选中模型」对话框：只展示任务当前配置的模型，勾选后作为本次
 * 运行的 scope 传给后端。它不修改任务配置，定时任务仍按完整模型集运行。
 */
export function UpstreamMonitorScopedRunDialog({
  task,
  open,
  onOpenChange,
  pending = false,
  onRun,
}: UpstreamMonitorScopedRunDialogProps) {
  const { t } = useTranslation()
  const models = useMemo(() => {
    if (task?.models?.length) return task.models
    if (task?.model) return [task.model]
    return []
  }, [task])

  // 每次打开都按任务当前模型重置勾选：默认全选，用户可取消不需要的模型。
  // 用 React 官方的"渲染期调整 state"模式（记录上次签名），避免在 effect
  // 里同步 setState 触发额外渲染与 react-hooks lint。
  const [selection, setSelection] = useState<{
    key: string
    models: string[]
  }>({ key: '', models: [] })
  const signature = open ? `${task?.id ?? 0}:${models.join('|')}` : ''
  const activeModels = selection.key === signature ? selection.models : models
  if (open && selection.key !== signature) {
    setSelection({ key: signature, models })
  }

  const setSelected = (next: string[]) => {
    setSelection({ key: signature, models: next })
  }

  const toggle = (model: string, checked: boolean) => {
    const current = activeModels
    setSelected(
      checked
        ? [...new Set([...current, model])]
        : current.filter((item) => item !== model)
    )
  }

  const allSelected = models.length > 0 && activeModels.length === models.length

  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('Run selected models only')}
      description={t(
        'This run probes only the models you select. The monitor task configuration is not changed, and scheduled runs keep using all configured models.'
      )}
      footer={
        <>
          <Button
            variant='outline'
            onClick={() => onOpenChange(false)}
            disabled={pending}
          >
            {t('Cancel')}
          </Button>
          <Button
            disabled={
              pending || activeModels.length === 0 || models.length === 0
            }
            onClick={() => {
              if (task && activeModels.length > 0) onRun(task.id, activeModels)
            }}
          >
            {t('Run selected')}
          </Button>
        </>
      }
    >
      <div className='space-y-2'>
        <div className='flex items-center justify-between'>
          <span className='text-sm font-medium'>
            {t('{{count}} models configured', { count: models.length })}
          </span>
          <Button
            type='button'
            variant='ghost'
            size='sm'
            onClick={() => setSelected(allSelected ? [] : models)}
          >
            {allSelected ? t('Deselect all') : t('Select all')}
          </Button>
        </div>
        <div className='max-h-80 space-y-2 overflow-y-auto'>
          {models.map((model) => (
            <div key={model} className='flex items-center gap-2'>
              <Checkbox
                id={`scope-model-${model}`}
                checked={activeModels.includes(model)}
                onCheckedChange={(checked) => toggle(model, checked === true)}
              />
              <Label
                htmlFor={`scope-model-${model}`}
                className='cursor-pointer'
              >
                {model}
              </Label>
            </div>
          ))}
        </div>
      </div>
    </Dialog>
  )
}
