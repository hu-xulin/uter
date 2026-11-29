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

import {
  defaultVerificationInput,
  orderVerificationMethods,
  visibleVerificationMethods,
} from '../lib/verification-methods'
import type {
  VerificationMethodOption,
  VerificationRequirements,
} from '../types'

function options(
  values: VerificationMethodOption[]
): VerificationMethodOption[] {
  return values
}

describe('安全验证方式排序与配置过滤', () => {
  it('按 Passkey、邮箱验证码、密码、2FA、OAuth、会话的顺序排列', () => {
    const ordered = orderVerificationMethods(
      options([
        { method: 'session', available: true },
        { method: '2fa', available: true },
        { method: 'password', available: true },
        { method: 'oauth', available: true },
        { method: 'email_code', available: true },
        { method: 'passkey', available: true },
      ])
    )

    expect(ordered.map((option) => option.method)).toEqual([
      'passkey',
      'email_code',
      'password',
      '2fa',
      'oauth',
      'session',
    ])
  })

  it('隐藏管理员关闭的验证方式，保留设备不可用等运行时原因', () => {
    const visible = visibleVerificationMethods(
      options([
        {
          method: 'passkey',
          available: false,
          reason: 'Passkey authentication is disabled.',
        },
        {
          method: 'email_code',
          available: false,
          reason: 'No email address is available for verification.',
        },
        {
          method: 'password',
          available: false,
          reason: 'Password authentication is disabled.',
        },
        {
          method: '2fa',
          available: false,
          reason: 'This verification method is currently unavailable.',
        },
      ])
    )

    expect(visible.map((option) => option.method)).toEqual([
      'email_code',
      '2fa',
    ])
  })

  it('默认选中第一项可见且可用的验证方式', () => {
    const requirements: VerificationRequirements = {
      scope: 'access_token.generate',
      methods: options([
        {
          method: 'passkey',
          available: false,
          reason: 'Passkey authentication is disabled.',
        },
        { method: 'email_code', available: true },
        { method: 'password', available: true },
      ]),
      oauth_providers: [],
      password_encryption_enabled: false,
    }

    expect(defaultVerificationInput(requirements)).toEqual({
      method: 'email_code',
      code: '',
    })
  })

  it('没有可用方式时返回空输入', () => {
    const requirements: VerificationRequirements = {
      scope: 'access_token.generate',
      methods: options([
        {
          method: 'password',
          available: false,
          reason: 'Password authentication is disabled.',
        },
      ]),
      oauth_providers: [],
      password_encryption_enabled: false,
    }

    expect(defaultVerificationInput(requirements)).toBeNull()
  })
})
