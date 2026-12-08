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

import { ERROR_MESSAGES } from '../../constants'
import { CHANNEL_FORM_DEFAULT_VALUES, channelFormSchema } from '../channel-form'

type NameCase = {
  label: string
  raw: string
  valid: boolean
  normalized?: string
  message?: string
}

const nameCases: NameCase[] = [
  { label: '正常名称', raw: 'GPT-Pro', valid: true, normalized: 'GPT-Pro' },
  {
    // 创建流程既有契约：名称保留原样，纯空格由上游自动命名逻辑处理。
    label: '前后空格保留原样',
    raw: '  GPT-Pro  ',
    valid: true,
    normalized: '  GPT-Pro  ',
  },
  {
    label: '空串被拒绝',
    raw: '',
    valid: false,
    message: ERROR_MESSAGES.REQUIRED_NAME,
  },
  {
    label: '100 字符边界通过',
    raw: 'X'.repeat(100),
    valid: true,
    normalized: 'X'.repeat(100),
  },
  {
    label: '101 字符被拒绝',
    raw: 'X'.repeat(101),
    valid: false,
    message: ERROR_MESSAGES.NAME_TOO_LONG,
  },
  {
    label: '超长名称被拒绝',
    raw: 'X'.repeat(200),
    valid: false,
    message: ERROR_MESSAGES.NAME_TOO_LONG,
  },
]

describe('渠道名称表单校验', () => {
  test.each(nameCases)(
    '$label',
    ({ raw, valid, normalized, message }: NameCase) => {
      const result = channelFormSchema.safeParse({
        ...CHANNEL_FORM_DEFAULT_VALUES,
        name: raw,
      })
      expect(result.success).toBe(valid)
      if (valid) {
        if (result.success) expect(result.data.name).toBe(normalized)
        return
      }
      if (!result.success) {
        expect(result.error.issues[0].message).toBe(message)
      }
    }
  )
})
