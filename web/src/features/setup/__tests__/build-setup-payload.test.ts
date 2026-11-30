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

import { buildSetupPayload } from '../api'
import type { SetupFormValues, SetupUsageMode } from '../types'

const baseValues: SetupFormValues = {
  username: 'Uter.ai',
  password: 'a-strong-password',
  confirmPassword: 'a-strong-password',
  usageMode: 'external',
}

// Input-space matrix for the "form values -> setup API payload" boundary.
// The two mode flags are derived from usageMode and must never leak the
// usageMode key itself; credentials are included only before root init.
describe('buildSetupPayload', () => {
  const modeCases: Array<{
    usageMode: SetupUsageMode
    self: boolean
    demo: boolean
  }> = [
    { usageMode: 'external', self: false, demo: false },
    { usageMode: 'self', self: true, demo: false },
    { usageMode: 'demo', self: false, demo: true },
  ]

  test.each(modeCases)(
    '$usageMode 模式只映射对应的 flag，不下发 usageMode 本身',
    ({ usageMode, self, demo }) => {
      const payload = buildSetupPayload({ ...baseValues, usageMode }, false)
      expect(payload).toEqual({
        username: baseValues.username,
        password: baseValues.password,
        confirmPassword: baseValues.confirmPassword,
        SelfUseModeEnabled: self,
        DemoSiteEnabled: demo,
      })
      expect(payload).not.toHaveProperty('usageMode')
    }
  )

  test('root 已初始化时只下发模式 flag，绝不携带凭据', () => {
    const payload = buildSetupPayload(baseValues, true)
    expect(payload).toEqual({
      SelfUseModeEnabled: false,
      DemoSiteEnabled: false,
    })
    expect('username' in payload).toBe(false)
    expect('password' in payload).toBe(false)
    expect('confirmPassword' in payload).toBe(false)
  })

  test('root 未初始化时保留凭据原值，不做 trim 或改写', () => {
    const values: SetupFormValues = {
      ...baseValues,
      username: '  spaced-user  ',
      password: ' p@ss with space ',
      confirmPassword: ' p@ss with space ',
    }
    const payload = buildSetupPayload(values, false) as SetupFormValues & {
      SelfUseModeEnabled: boolean
      DemoSiteEnabled: boolean
    }
    expect(payload.username).toBe('  spaced-user  ')
    expect(payload.password).toBe(' p@ss with space ')
    expect(payload.confirmPassword).toBe(' p@ss with space ')
  })

  test('未知 usageMode 一律降级为两个 flag 都 false', () => {
    const payload = buildSetupPayload(
      { ...baseValues, usageMode: 'unknown' as SetupUsageMode },
      false
    )
    expect(payload.SelfUseModeEnabled).toBe(false)
    expect(payload.DemoSiteEnabled).toBe(false)
  })
})
