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
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { runUpstreamMonitorNow } from '../api'

const { post } = vi.hoisted(() => ({ post: vi.fn() }))

vi.mock('@/lib/api', () => ({ api: { post } }))

describe('runUpstreamMonitorNow 一次性模型范围', () => {
  beforeEach(() => {
    post.mockReset()
    post.mockResolvedValue({
      data: { success: true, data: { score: 84, verdict: 'pass', models: [] } },
    })
  })

  // 输入空间矩阵：不传 scope / 空 / 单 / 多 / 重复 / 特殊字符。
  const cases: Array<{
    name: string
    models: string[] | undefined
    expectedBody: unknown
  }> = [
    {
      name: '不传scope时body为undefined',
      models: undefined,
      expectedBody: undefined,
    },
    { name: '空数组仍传空models', models: [], expectedBody: { models: [] } },
    {
      name: '单模型精确传该模型',
      models: ['claude-haiku-5-5'],
      expectedBody: { models: ['claude-haiku-5-5'] },
    },
    {
      name: '多模型按原顺序传',
      models: ['claude-haiku-5-5', 'claude-opus-4-5'],
      expectedBody: { models: ['claude-haiku-5-5', 'claude-opus-4-5'] },
    },
    {
      name: '重复模型原样传给后端去重',
      models: ['claude-haiku-5-5', 'claude-haiku-5-5'],
      expectedBody: { models: ['claude-haiku-5-5', 'claude-haiku-5-5'] },
    },
    {
      name: '特殊字符模型名原样传',
      models: ['gpt-6.2-sol/pro', 'qwen:72b-chat'],
      expectedBody: { models: ['gpt-6.2-sol/pro', 'qwen:72b-chat'] },
    },
  ]

  it.each(cases)('$name', async ({ models, expectedBody }) => {
    await runUpstreamMonitorNow(1391, models)
    expect(post).toHaveBeenCalledTimes(1)
    const [url, body] = post.mock.calls[0] as [string, unknown]
    expect(url).toBe('/api/upstream-monitor/1391/run')
    expect(body).toEqual(expectedBody)
  })

  it('id 原样进入 URL，不被 scope 影响', async () => {
    await runUpstreamMonitorNow(42, ['m'])
    expect(post.mock.calls[0][0]).toBe('/api/upstream-monitor/42/run')
  })
})
