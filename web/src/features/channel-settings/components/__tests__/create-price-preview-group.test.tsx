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
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

import {
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
} from '../../constants'
import { WizardHarness } from './wizard-harness'
import {
  setupWizardApiMocks,
  wizardOriginalAuth,
  type WizardMockState,
} from './wizard-harness-data'

type PreviewProviderCase = {
  label: string
  optionName: RegExp
  channelType: number
  groupName: string
  expectedGroup: string
}

/**
 * 创建态六价预览的根因回归：自动回显把默认分组写入凭证槽位，但价格预览
 * 读取的却是另一个尚未同步的状态值，导致「分组下拉已显示、预览却提示
 * billing group is required」。同一路径覆盖 Uter-API / Uter-Claude / Uter-GPT。
 */
const PREVIEW_PROVIDER_CASES: PreviewProviderCase[] = [
  {
    label: 'Uter-API',
    optionName: /Uter-API.*#1001/i,
    channelType: CHANNEL_TYPE_UTER_API,
    groupName: 'Claude Code · 经济（不稳定）',
    expectedGroup: 'Claude-Only',
  },
  {
    label: 'Uter-Claude',
    optionName: /Uter-Claude.*#1003/i,
    channelType: CHANNEL_TYPE_UTER_CLAUDE,
    groupName: 'Claude Code · 经济（不稳定）',
    expectedGroup: 'Claude-Only',
  },
  {
    label: 'Uter-GPT',
    optionName: /Uter-GPT.*#1004/i,
    channelType: CHANNEL_TYPE_UTER_GPT,
    groupName: 'Codex · 标准',
    expectedGroup: 'Codex-Only',
  },
]

let mocks: WizardMockState

function setupPreviewProvider(item: PreviewProviderCase) {
  mocks = setupWizardApiMocks({
    groups: [
      {
        key: item.expectedGroup,
        name: item.groupName,
        ratio: 1,
      },
    ],
    extraGet: (url) => {
      if (url === '/api/option/') {
        return [
          {
            key: 'ChannelProviderCredentialMasks',
            value: JSON.stringify({ subscription: { api_key: 'masked-key' } }),
          },
          {
            key: 'channel_provider.subscription.api_url',
            value: 'https://preview-api.example.com',
          },
        ]
      }
      return undefined
    },
  })
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel-setting/fetch_models') {
      return { data: { success: true, data: ['claude-a'] } }
    }
    return { data: { success: true, data: { created: 1 } } }
  })
}

function previewCalls(): Array<{ group?: string; type?: number }> {
  return vi
    .mocked(api.get)
    .mock.calls.filter(
      ([url]) => url === '/api/channel-setting/uterapi/price-preview'
    )
    .map(([, config]) => {
      const params = (
        config as { params?: { group?: string; type?: number } } | undefined
      )?.params
      return { group: params?.group, type: params?.type }
    })
}

function discoveryCalls(): Array<{
  upstream_group?: string
  type?: number
}> {
  return mocks.postSpy.mock.calls
    .filter(
      (call: unknown[]) => call[0] === '/api/channel-setting/fetch_models'
    )
    .map((call: unknown[]) => {
      const body = call[1] as
        | { upstream_group?: string; type?: number }
        | undefined
      return { upstream_group: body?.upstream_group, type: body?.type }
    })
}

beforeEach(() => {
  vi.restoreAllMocks()
})

afterEach(() => {
  cleanup()
  mocks?.client.clear()
  useAuthStore.setState({ auth: wizardOriginalAuth })
  vi.restoreAllMocks()
})

describe('创建 Uter 品牌渠道时默认计费分组进入六价预览', () => {
  test.each(PREVIEW_PROVIDER_CASES)(
    '$label 选中供应商后自动用默认分组请求价格预览',
    async (item) => {
      const user = userEvent.setup()
      setupPreviewProvider(item)

      render(
        <WizardHarness client={mocks.client} autoFillFromProviderSettings />
      )
      await user.click(
        await screen.findByRole('option', { name: item.optionName })
      )

      await waitFor(() => {
        const calls = previewCalls()
        expect(calls.length).toBeGreaterThan(0)
        expect(calls).toContainEqual({
          group: item.expectedGroup,
          type: item.channelType,
        })
      })

      // 回归：模型发现请求必须携带同一个分组，否则「从上游获取」会返回
      // 当前分组无权计费的模型，创建提交时再逐项报 not authorized。
      await user.click(
        await screen.findByRole('button', { name: /Sync model information/i })
      )
      await waitFor(() => {
        expect(discoveryCalls()).toContainEqual({
          upstream_group: item.expectedGroup,
          type: item.channelType,
        })
      })
    }
  )
})
