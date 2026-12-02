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
import { sortByPinnedChannelOrder } from '@/lib/channel-order'

import type { UpstreamMonitorTask } from '../types'

const BILLING_PROBE_TOKEN_PREFIX = 'monitor_setting.billing_probe_token.'

/**
 * 账单探针设置表单 ID：页头「保存」按钮在表单之外，通过 form 属性提交这张
 * 表单；两侧必须引用同一个 ID，否则按钮点了不会保存。
 */
export const BILLING_PROBE_SETTINGS_FORM_ID = 'billing-probe-settings-form'

/**
 * 账单探针保存的 mutationKey：页头按钮据此观察卡片里真实的保存中状态，
 * 避免另起 mutation 实例导致「已保存完但页头按钮仍显示保存中」。
 */
export const BILLING_PROBE_SAVE_MUTATION_KEY = [
  'billing-probe-settings-save',
] as const

/**
 * 按渠道探针令牌的 option 键。非法 ID 返回空串，调用方不得构造猜测键
 * （fail-closed）。放在 lib 中而不是组件文件，避免破坏组件 Fast Refresh。
 */
export function billingProbeChannelTokenKey(channelID: number): string {
  return Number.isInteger(channelID) && channelID > 0
    ? `${BILLING_PROBE_TOKEN_PREFIX}${channelID}`
    : ''
}

export const upstreamMonitorQueryKeys = {
  all: ['upstream-monitor'] as const,
  channels: () => [...upstreamMonitorQueryKeys.all, 'channels'] as const,
  tasks: () => [...upstreamMonitorQueryKeys.all, 'tasks'] as const,
  task: (id: number) => [...upstreamMonitorQueryKeys.all, 'task', id] as const,
  reports: (taskId: number, model?: string) =>
    [
      ...upstreamMonitorQueryKeys.all,
      'reports',
      taskId,
      model ?? 'all',
    ] as const,
  report: (id: number) =>
    [...upstreamMonitorQueryKeys.all, 'report', id] as const,
}

/**
 * Format a monitor task's score for the task table.
 *
 * A score of 0 is a legitimate result: a run completed and every probed model
 * scored zero. Only a task that has never run (last_run_at === 0) has no score
 * to display. Using `score > 0` here used to hide real 0-score runs as "—",
 * which made a failed run look like it had never been executed.
 */
export function formatMonitorScore(
  lastScore: number,
  lastRunAt: number
): string {
  return lastRunAt > 0 ? `${lastScore}/100` : '—'
}

/**
 * 监测间隔以分钟存储，但超过一天时显示成分钟会让 30 天看起来像 43200m。
 * 只在整小时/整天时缩写，其余保持分钟，避免四舍五入造成误导。
 */
export function formatMonitorInterval(minutes: number): string {
  if (!Number.isFinite(minutes) || minutes <= 0) return '—'
  if (minutes % 1440 === 0) return `${minutes / 1440}d`
  if (minutes % 60 === 0) return `${minutes / 60}h`
  return `${minutes}m`
}

/**
 * 监测任务列表排序：渠道任务按定价页左侧的固定渠道顺序排列（同一真源），
 * 手动任务（无关联渠道）排在最后。返回新数组，不修改入参。
 */
export function orderMonitorTasksByChannel(
  tasks: readonly UpstreamMonitorTask[]
): UpstreamMonitorTask[] {
  const channelTasks = sortByPinnedChannelOrder(
    tasks.filter((task) => task.channel_name),
    (task) => task.channel_name,
    (task) => task.models?.length ?? 0
  )
  return [...channelTasks, ...tasks.filter((task) => !task.channel_name)]
}
