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
import { afterEach, describe, expect, test } from 'vitest'

const { api } = await import('@/lib/api')
const { API_ENDPOINTS } = await import('../constants')
const { getUserChannels } = await import('../api')

type ApiMethod = (url: string) => Promise<{ data: unknown }>
type MockableApi = { get: ApiMethod }

const apiClient = api as unknown as MockableApi
const originalGet = apiClient.get

afterEach(() => {
  apiClient.get = originalGet
})

describe('playground getUserChannels', () => {
  test('渠道按定价页左侧固定渠道顺序置顶，其余按名称排序', async () => {
    apiClient.get = async (url) => {
      expect(url).toBe(API_ENDPOINTS.USER_CHANNELS)
      return {
        data: {
          success: true,
          data: [
            '普通渠道Z',
            'GPT-Pro',
            '优特-百炼',
            'Alpha 渠道',
            'Claude-Basic',
            '优特-精选',
          ],
        },
      }
    }

    const channels = await getUserChannels()

    expect(channels.map((channel) => channel.value)).toEqual([
      '优特-精选',
      '优特-百炼',
      'Claude-Basic',
      'GPT-Pro',
      'Alpha 渠道',
      '普通渠道Z',
    ])
  })
})
