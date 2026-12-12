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
import { describe, expect, it } from 'vitest'

import { buildApiParams, buildBaseParams } from '../utils'

/**
 * 日志查询的时间范围必须是秒。
 *
 * 回归锁因：绘图日志曾单独按毫秒下发（`useMilliseconds: logCategory === 'drawing'`），
 * 而后端 `midjourneys.submit_time` 是秒，`submit_time >= 1.7e12` 恒为假，
 * 「绘图日志」列表因此永远为空。这里断言绘图、任务、使用日志三类走同一口径。
 */
describe('log time range params', () => {
  const startMs = 1796774400_000 // 2026-12-09 00:00:00 +08:00
  const endMs = 1796805000_000

  it('drawing logs send second timestamps', () => {
    const params = buildBaseParams({
      page: 1,
      pageSize: 100,
      searchParams: { startTime: startMs, endTime: endMs },
    })
    expect(params.start_timestamp).toBe(1796774400)
    expect(params.end_timestamp).toBe(1796805000)
  })

  it('task logs send second timestamps', () => {
    const params = buildBaseParams({
      page: 1,
      pageSize: 100,
      searchParams: { startTime: startMs, endTime: endMs },
    })
    expect(params.start_timestamp).toBe(1796774400)
    expect(params.end_timestamp).toBe(1796805000)
  })

  it('common logs use the same second timestamps', () => {
    const params = buildApiParams({
      page: 1,
      pageSize: 100,
      searchParams: { startTime: startMs, endTime: endMs },
      isAdmin: false,
    })
    expect(params.start_timestamp).toBe(1796774400)
    expect(params.end_timestamp).toBe(1796805000)
  })

  it('keeps millisecond inputs out of every category', () => {
    for (const build of [
      () =>
        buildBaseParams({
          page: 1,
          pageSize: 20,
          searchParams: { startTime: startMs },
        }),
      () =>
        buildApiParams({
          page: 1,
          pageSize: 20,
          searchParams: { startTime: startMs },
          isAdmin: true,
        }),
    ]) {
      const params = build()
      expect(params.start_timestamp).toBeLessThan(1e11)
      expect(params.start_timestamp).toBe(1796774400)
    }
  })
})
