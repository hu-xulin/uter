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
import { readFileSync } from 'node:fs'

import { describe, expect, it } from 'vitest'

import { shouldSkipSecretWrite } from '../lib/secret-field-guard'

describe('统一契约 L1：空值与掩码一律跳过写入（不覆盖已存凭证）', () => {
  it.each(['', '   ', 'abcd****wxyz', '  abcd****wxyz  '])(
    'value=%j 视为未修改，跳过写入',
    (value) => {
      expect(shouldSkipSecretWrite(value)).toBe(true)
    }
  )

  it.each(['new-secret', 'UTERFAKEID0000002', 'line-one\nline-two'])(
    'value=%j 是新明文，允许写入',
    (value) => {
      expect(shouldSkipSecretWrite(value)).toBe(false)
    }
  )
})

describe('统一契约 L1：系统设置密钥保存路径必须共用单一守卫', () => {
  const readSource = (relativePath: string) =>
    readFileSync(new URL(relativePath, import.meta.url), 'utf8')

  it.each([
    ['../integrations/payment-settings-section.tsx', 'CreemWebhookSecret'],
    ['../models/cost-optimization-section.tsx', 'def.secret'],
    ['../auth/oauth-section.tsx', 'OAUTH_SECRET_KEYS'],
    ['../auth/admin-account-section.tsx', 'AdminPassword'],
    ['../auth/bot-protection-section.tsx', 'TurnstileSecretKey'],
    ['../integrations/worker-settings-section.tsx', 'WorkerValidKey'],
    ['../integrations/ionet-deployment-settings-section.tsx', 'apiKey'],
    ['../channels/channel-provider-settings-form.ts', 'shouldSkipSecretWrite'],
    [
      '../models/model-description-localization-section.tsx',
      'ModelDescriptionTranslateApiKey',
    ],
  ])('%s 使用 shouldSkipSecretWrite 守卫 %s', (relativePath, marker) => {
    const source = readSource(relativePath)
    expect(source).toContain('shouldSkipSecretWrite')
    expect(source).toContain(marker)
  })
})

describe('统一契约第 14 条：L1 输入控件只有一个实现入口', () => {
  const readSource = (relativePath: string) =>
    readFileSync(new URL(relativePath, import.meta.url), 'utf8')

  it.each([
    ['../channels/channel-provider-settings-section.tsx'],
    ['../../profile/components/tabs/notification-tab.tsx'],
    ['../components/verified-secret-input.tsx'],
  ])('%s 复用通用 VerifiedSecretInput 入口', (relativePath) => {
    expect(readSource(relativePath)).toContain(
      "from '@/components/ui/verified-secret-input'"
    )
  })
})
