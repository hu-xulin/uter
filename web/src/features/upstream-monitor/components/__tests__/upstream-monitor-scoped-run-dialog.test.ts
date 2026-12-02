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
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

import { describe, expect, it } from 'vitest'

const DIALOG = readFileSync(
  join(
    process.cwd(),
    'src/features/upstream-monitor/components/upstream-monitor-scoped-run-dialog.tsx'
  ),
  'utf8'
)
const TABLE = readFileSync(
  join(
    process.cwd(),
    'src/features/upstream-monitor/components/upstream-monitor-table.tsx'
  ),
  'utf8'
)

describe('仅测选中模型对话框契约', () => {
  it('候选模型只来自任务当前配置的模型，不自行拉取上游或扩大范围', () => {
    expect(DIALOG).toContain('if (task?.models?.length) return task.models')
    expect(DIALOG).toContain('if (task?.model) return [task.model]')
    expect(DIALOG).not.toContain('fetchUpstreamMonitorModels')
  })

  it('每次打开按当前模型重置勾选（默认全选），空选禁止运行', () => {
    expect(DIALOG).toContain('selection.key !== signature')
    expect(DIALOG).toContain('setSelection({ key: signature, models })')
    expect(DIALOG).toContain('activeModels.length === 0 || models.length === 0')
  })

  it('运行回调只传任务 id 与勾选模型，不改任务配置', () => {
    expect(DIALOG).toContain('onRun(task.id, activeModels)')
    expect(DIALOG).not.toContain('updateUpstreamMonitorTask')
    expect(DIALOG).not.toContain('createUpstreamMonitorTask')
  })

  it('表格为每行加独立入口，并把 scope 传入 run，不复用全量 run', () => {
    expect(TABLE).toContain("aria-label={t('Run selected models only')}")
    expect(TABLE).toContain('setScopedRunTask(task)')
    expect(TABLE).toContain('runMutation.mutate({ id, models })')
    expect(TABLE).toContain('<UpstreamMonitorScopedRunDialog')
  })

  it('全量运行仍走无 scope 的 {id}，两者互不干扰', () => {
    expect(TABLE).toContain('runMutation.mutate({ id: task.id })')
    expect(TABLE).toContain('runUpstreamMonitorNow(vars.id, vars.models)')
  })
})
