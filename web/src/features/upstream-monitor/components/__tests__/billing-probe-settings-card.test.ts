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
import { join } from 'node:path'

import { describe, expect, it } from 'vitest'

const SOURCE = join(
  process.cwd(),
  'src/features/upstream-monitor/components/billing-probe-settings-card.tsx'
)

describe('billing probe settings card', () => {
  const source = readFileSync(SOURCE, 'utf8')

  it('mirrors the server switch value and lets the user turn it off', () => {
    expect(source).toContain(
      'const effectiveEnabled = pendingEnabled ?? serverEnabled'
    )
    expect(source).toContain('checked={effectiveEnabled}')
    expect(source).toContain(
      'onCheckedChange={(checked) => setPendingEnabled(checked)}'
    )
    expect(source).not.toContain('useEffect')
  })

  it('only submits credentials and option values that actually changed', () => {
    expect(source).toContain("if (entered !== '' && !isMaskedSecret(entered))")
    expect(source).toContain(
      'if (pendingEnabled !== null && pendingEnabled !== serverEnabled)'
    )
  })

  it('shows the configured token through the verified secret field and keeps it on an unchanged submit', () => {
    // The stored token arrives from GetOptions as a mask. It must be displayed
    // by the shared verified-secret control (mask + step-up reveal), rather
    // than an empty password box, and resubmitting the mask must be treated as
    // "not modified" so the real credential is preserved.
    expect(source).toContain(
      "options.find((o) => o.key === TOKEN_OPTION)?.value ?? ''"
    )
    expect(source).toContain('setToken(storedToken)')
    expect(source).toContain(
      "import { VerifiedSecretInput } from '../../system-settings/components/verified-secret-input'"
    )
    expect(source).toContain(
      "import { SystemSecretDisclosureProvider } from '../../system-settings/hooks/use-system-secret-disclosure'"
    )
    expect(source).toContain('<SystemSecretDisclosureProvider>')
    expect(source).toContain('optionKey={TOKEN_OPTION}')
    expect(source).toContain('!isMaskedSecret(entered)')
    expect(source).toContain('maskSecret(entered)')
    expect(source).not.toContain("type='password'")
  })

  it('uses the same save button style contract as the homepage sign-in button', () => {
    // 首页登录按钮 = 标准 Button（default 档）+ rounded-(--ds-radius-lg)。
    // 保存按钮必须同档，不能退回 size='sm'（32px / 12px 小按钮）。
    expect(source).toContain("className='rounded-(--ds-radius-lg)'")
    expect(source).not.toContain("size='sm'")
  })
})
