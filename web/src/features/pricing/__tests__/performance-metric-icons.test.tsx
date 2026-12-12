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
import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { Timer, type LucideIcon } from '@/components/ui/hugeicon-adapter'

import { PERFORMANCE_METRIC_ICONS } from '../lib/performance-metric-icons'

function glyphOf(Icon: LucideIcon): string {
  const { container } = render(<Icon />)
  return container.querySelector('svg')?.innerHTML ?? ''
}

describe('定价页性能三项指标图标', () => {
  it('按 2026-12-12 决策绑定三个不同图标', () => {
    expect(PERFORMANCE_METRIC_ICONS.tps.displayName).toBe(
      'DashboardSpeed01Icon'
    )
    expect(PERFORMANCE_METRIC_ICONS.latency.displayName).toBe('Clock03Icon')
    expect(PERFORMANCE_METRIC_ICONS.success.displayName).toBe(
      'Cardiogram01Icon'
    )

    const glyphs = Object.values(PERFORMANCE_METRIC_ICONS).map(glyphOf)
    expect(new Set(glyphs).size).toBe(3)
  })

  it('TPS 与平均延迟不得再共用秒表图形', () => {
    const stopwatch = glyphOf(Timer)
    expect(glyphOf(PERFORMANCE_METRIC_ICONS.tps)).not.toBe(stopwatch)
    expect(glyphOf(PERFORMANCE_METRIC_ICONS.latency)).not.toBe(stopwatch)
  })
})
