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

import { DEFAULT_GOTIFY_PRIORITY } from '../constants'
import { normalizeUserSettings } from '../lib/user-settings'

// Input-space matrix for the settings blob loaded from the server. It can be
// empty, malformed, from an older version, or contain a method that was
// retired. Unknown values must fail closed to safe defaults, and switches the
// user never chose must stay undefined so the server default still applies.
describe('normalizeUserSettings', () => {
  test('无设置时用安全默认值', () => {
    const result = normalizeUserSettings(undefined)
    expect(result.notify_type).toBe('email')
    expect(result.quota_warning_threshold).toBe(0)
    expect(result.notification_email).toBe('')
    expect(result.webhook_url).toBe('')
    expect(result.webhook_secret).toBe('')
    expect(result.gotify_priority).toBe(DEFAULT_GOTIFY_PRIORITY)
    expect(result.quota_warning_enabled).toBeUndefined()
    expect(result.channel_notify_enabled).toBeUndefined()
  })

  test.each([
    { label: '空串', input: '' },
    { label: '纯空格', input: '   ' },
    { label: '损坏 JSON', input: '{ not json' },
    { label: 'JSON 非对象', input: '42' },
    { label: 'JSON null', input: 'null' },
  ])('$input 降级为默认值', ({ input }) => {
    expect(normalizeUserSettings(input)).toEqual(
      normalizeUserSettings(undefined)
    )
  })

  test.each(['email', 'webhook', 'bark', 'gotify'])(
    '合法通知方式 %s 被保留',
    (method) => {
      expect(
        normalizeUserSettings(JSON.stringify({ notify_type: method }))
          .notify_type
      ).toBe(method)
    }
  )

  test.each(['retired-method', '', 'EMAIL', 42, null])(
    '非法通知方式 %s 降级为 email',
    (method) => {
      expect(
        normalizeUserSettings(JSON.stringify({ notify_type: method }))
          .notify_type
      ).toBe('email')
    }
  )

  test('已选择的开关保留 false，未选择的保持 undefined', () => {
    const result = normalizeUserSettings(
      JSON.stringify({
        quota_warning_enabled: false,
        channel_notify_enabled: true,
        record_ip_log: false,
      })
    )
    expect(result.quota_warning_enabled).toBe(false)
    expect(result.channel_notify_enabled).toBe(true)
    expect(result.record_ip_log).toBe(false)
    expect(result.upstream_model_update_notify_enabled).toBe(false)
  })

  test('字段名原样保留，不丢失 webhook/gotify 凭据', () => {
    const input = {
      webhook_url: 'https://example.com/hook',
      webhook_secret: 'secret-value',
      bark_url: 'https://bark.example',
      gotify_url: 'https://gotify.example',
      gotify_token: 'token-value',
      gotify_priority: 8,
      notification_email: 'a@example.com',
    }
    expect(normalizeUserSettings(JSON.stringify(input))).toMatchObject(input)
  })
})
