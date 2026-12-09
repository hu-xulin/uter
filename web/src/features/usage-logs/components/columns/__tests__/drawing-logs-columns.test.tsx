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
import {
  createTable,
  flexRender,
  getCoreRowModel,
  type TableState,
} from '@tanstack/react-table'
import { render } from '@testing-library/react'
import dayjs from 'dayjs'
import { expect, it } from 'vitest'

import type { MidjourneyLog } from '../../../types'
import { useDrawingLogsColumns } from '../drawing-logs-columns'

/**
 * 回归锁定：绘图日志的时间戳与 `logs` / `tasks` 一致，一律按**秒**入库。
 * 历史缺陷是前端按毫秒解释：`submit_time` 落到 1970 年，290 秒的耗时被渲染成 0.3s。
 */
const SUBMIT_TIME = 1788840000
const FINISH_TIME = SUBMIT_TIME + 290

const drawingLog = {
  id: 1,
  user_id: 2,
  channel_id: 22,
  action: 'IMAGINE',
  mj_id: 'ugdemo-mj-1',
  prompt: 'a red fox in the snow',
  prompt_en: 'a red fox in the snow',
  status: 'SUCCESS',
  progress: '100%',
  image_url: 'https://example.invalid/demo.webp',
  code: 1,
  submit_time: SUBMIT_TIME,
  finish_time: FINISH_TIME,
} as unknown as MidjourneyLog

function Fixture() {
  const columns = useDrawingLogsColumns(true)
  const table = createTable({
    data: [drawingLog],
    columns,
    getCoreRowModel: getCoreRowModel(),
    state: {} as TableState,
    onStateChange: () => {},
    renderFallbackValue: null,
  })

  // 核心 API 需要完全解析后的 state（React 封装层平时会合并 initialState）。
  table.setOptions((previous) => ({
    ...previous,
    state: { ...table.initialState, ...previous.state },
  }))

  return (
    <table>
      <tbody>
        {table.getRowModel().rows.map((row) => (
          <tr key={row.id}>
            {row.getVisibleCells().map((cell) => (
              <td key={cell.id} data-column={cell.column.id}>
                {flexRender(cell.column.columnDef.cell, cell.getContext())}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  )
}

it('renders drawing submit_time as a second-based timestamp, not 1970', () => {
  render(<Fixture />)

  const cell = document.querySelector('[data-column="submit_time"]')
  expect(cell).not.toBeNull()

  // 独立于被测实现换算期望值：秒 → 毫秒后格式化。
  const expected = dayjs(SUBMIT_TIME * 1000).format('YYYY-MM-DD HH:mm:ss')
  expect(cell?.textContent).toContain(expected)
  expect(cell?.textContent).not.toContain('1970')
})

it('renders drawing duration in seconds, not milliseconds', () => {
  render(<Fixture />)

  const cell = document.querySelector('[data-column="duration"]')
  expect(cell).not.toBeNull()

  // 290 秒必须显示 290.0s；毫秒口径会退化成 0.3s。
  expect(cell?.textContent).toContain('290.0s')
  expect(cell?.textContent).not.toContain('0.3s')
})
