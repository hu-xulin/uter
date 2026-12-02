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
import { describe, expect, test } from 'vitest'

import type { ApiKey } from '../../types'
import {
  getApiKeyFormDefaultValues,
  transformApiKeyToFormDefaults,
  transformFormDataToPayload,
} from '../api-key-form'

const baseApiKey = (channelLimits: string[] | null): ApiKey => ({
  id: 1,
  name: 'test',
  key: 'sk-test',
  status: 1,
  remain_quota: 0,
  used_quota: 0,
  unlimited_quota: true,
  expired_time: -1,
  created_time: 1,
  accessed_time: 0,
  group: 'default',
  auto_groups: null,
  cross_group_retry: false,
  model_limits_enabled: false,
  model_limits: '',
  allow_ips: '',
  allow_user_quota_query: false,
  channel_limits: channelLimits,
})

describe('token channel binding form mapping', () => {
  test('new key defaults to no channel restriction', () => {
    const values = getApiKeyFormDefaultValues(false)
    expect(values.channel_limits).toEqual([])
    const payload = transformFormDataToPayload(values)
    expect(payload.channel_limits).toEqual([])
  })

  test('single bound channel round-trips from API key to payload', () => {
    const values = transformApiKeyToFormDefaults(baseApiKey(['Claude-Max']))
    expect(values.channel_limits).toEqual(['Claude-Max'])
    expect(transformFormDataToPayload(values).channel_limits).toEqual([
      'Claude-Max',
    ])
  })

  test('legacy multi-channel binding keeps only the first on save', () => {
    const values = transformApiKeyToFormDefaults(
      baseApiKey(['Claude-Max', 'GPT-Pro'])
    )
    // 表单保留原始多值，供界面提示「当前绑定多个渠道」；保存时收敛为所选的一个。
    expect(values.channel_limits).toEqual(['Claude-Max', 'GPT-Pro'])
    expect(transformFormDataToPayload(values).channel_limits).toEqual([
      'Claude-Max',
    ])
  })

  test('null channel_limits from legacy keys becomes empty (unrestricted)', () => {
    const values = transformApiKeyToFormDefaults(baseApiKey(null))
    expect(values.channel_limits).toEqual([])
    expect(transformFormDataToPayload(values).channel_limits).toEqual([])
  })

  test('clearing all channels sends an explicit empty list', () => {
    const values = getApiKeyFormDefaultValues(false)
    values.channel_limits = []
    expect(transformFormDataToPayload(values).channel_limits).toEqual([])
  })
})
