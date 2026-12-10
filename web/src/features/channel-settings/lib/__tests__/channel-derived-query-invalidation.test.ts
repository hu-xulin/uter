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
import { QueryClient } from '@tanstack/react-query'
import { beforeEach, describe, expect, test, vi } from 'vitest'

import { modelsQueryKeys } from '@/features/models/lib/query-keys'

import {
  batchDeleteChannels,
  deleteChannel,
  updateChannelStatus,
} from '../../api'
import {
  handleBatchDelete,
  handleDeleteChannel,
  handleDisableChannel,
  handleEnableChannel,
  invalidateChannelDerivedQueries,
} from '../channel-actions'

vi.mock('../../api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../../api')>()
  return {
    ...actual,
    batchDeleteChannels: vi.fn(),
    deleteChannel: vi.fn(),
    updateChannelStatus: vi.fn(),
  }
})
vi.mock('@/lib/handle-server-error', () => ({ handleServerError: vi.fn() }))
vi.mock('sonner', () => ({
  toast: {
    error: vi.fn(),
    info: vi.fn(),
    success: vi.fn(),
    warning: vi.fn(),
  },
}))

type ChannelMutationCase = {
  name: string
  run: (client: QueryClient) => Promise<void>
}

const successResponse = <T extends (...args: never[]) => unknown>(
  value: object
) => value as unknown as Awaited<ReturnType<T>>

describe('渠道变更后的模型列表缓存失效', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(deleteChannel).mockResolvedValue(
      successResponse<typeof deleteChannel>({ success: true })
    )
    vi.mocked(batchDeleteChannels).mockResolvedValue(
      successResponse<typeof batchDeleteChannels>({ success: true, data: 2 })
    )
    vi.mocked(updateChannelStatus).mockResolvedValue(
      successResponse<typeof updateChannelStatus>({ success: true })
    )
  })

  test('统一入口同时失效定价与模型查询', () => {
    const client = new QueryClient()
    const invalidate = vi.spyOn(client, 'invalidateQueries')

    invalidateChannelDerivedQueries(client)

    expect(invalidate).toHaveBeenCalledWith({ queryKey: ['pricing'] })
    expect(invalidate).toHaveBeenCalledWith({ queryKey: modelsQueryKeys.all })
  })

  const cases: ChannelMutationCase[] = [
    {
      name: '单渠道删除',
      run: (client) => handleDeleteChannel(7, client),
    },
    {
      name: '批量渠道删除',
      run: (client) => handleBatchDelete([7, 8], client),
    },
    {
      name: '启用渠道',
      run: (client) => handleEnableChannel(7, client),
    },
    {
      name: '禁用渠道',
      run: (client) => handleDisableChannel(7, client),
    },
  ]

  test.each(cases)('$name 成功后不保留旧模型列表', async ({ run }) => {
    const client = new QueryClient()
    const invalidate = vi.spyOn(client, 'invalidateQueries')

    await run(client)

    expect(invalidate).toHaveBeenCalledWith({ queryKey: modelsQueryKeys.all })
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ['pricing'] })
  })

  test('删除失败不失效模型列表缓存', async () => {
    vi.mocked(deleteChannel).mockResolvedValue(
      successResponse<typeof deleteChannel>({ success: false })
    )
    const client = new QueryClient()
    const invalidate = vi.spyOn(client, 'invalidateQueries')

    await handleDeleteChannel(7, client)

    expect(invalidate).not.toHaveBeenCalledWith({
      queryKey: modelsQueryKeys.all,
    })
  })
})
