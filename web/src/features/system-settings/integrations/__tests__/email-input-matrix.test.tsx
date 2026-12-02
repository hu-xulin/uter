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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState, type ComponentProps } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { SettingsPageProvider } from '../../components/settings-page-context'
import { EmailSettingsSection } from '../email-settings-section'

type EmailValues = ComponentProps<typeof EmailSettingsSection>['defaultValues']
const defaults: EmailValues = {
  QuotaRemindThreshold: '0',
  EmailProvider: 'smtp',
  ResendApiKey: '',
  ResendKeyConfigured: false,
  ResendFrom: 'notify@example.com',
  SMTPServer: 'smtp.example.com',
  SMTPPort: '587',
  SMTPAccount: 'sender@example.com',
  SMTPFrom: 'sender@example.com',
  SMTPToken: '',
  SMTPAccountsView: '[]',
  SMTPSSLEnabled: false,
  SMTPStartTLSEnabled: true,
  SMTPInsecureSkipVerify: false,
  SMTPForceAuthLogin: false,
}

function EmailFixture(props: { values: EmailValues }) {
  const [actions, setActions] = useState<HTMLDivElement | null>(null)
  return (
    <SettingsPageProvider actionsContainer={actions}>
      <div ref={setActions} />
      <EmailSettingsSection defaultValues={props.values} />
    </SettingsPageProvider>
  )
}

function renderEmail(values: Partial<EmailValues> = {}) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <EmailFixture values={{ ...defaults, ...values }} />
    </QueryClientProvider>
  )
  return {
    user: userEvent.setup(),
    host: screen.getByRole('textbox', { name: 'SMTP Host' }),
  }
}

type InputSource = 'type' | 'paste' | 'autofill' | 'clear-refill'

/**
 * 系统设置输入框的输入空间矩阵：来源 × 值形态 × 精确 payload。
 * 每个用例断言保存后实际提交的值（trim 后），而不是只断言「调用成功」。
 */
type MatrixCase = {
  name: string
  source: InputSource
  raw: string
  expected: string
}

const matrixCases: MatrixCase[] = [
  {
    name: '正常值逐字符输入',
    source: 'type',
    raw: 'smtp.new.example',
    expected: 'smtp.new.example',
  },
  {
    name: '正常值粘贴',
    source: 'paste',
    raw: 'smtp.paste.example',
    expected: 'smtp.paste.example',
  },
  {
    name: '前后空格被 trim',
    source: 'type',
    raw: '  smtp.trim.example  ',
    expected: 'smtp.trim.example',
  },
  {
    name: '浏览器 autofill 一次性 change',
    source: 'autofill',
    raw: 'smtp.autofill.example',
    expected: 'smtp.autofill.example',
  },
  {
    name: '清空后重填',
    source: 'clear-refill',
    raw: 'smtp.refill.example',
    expected: 'smtp.refill.example',
  },
  {
    name: '特殊字符保留',
    source: 'paste',
    raw: 'smtp-1.example:2525',
    expected: 'smtp-1.example:2525',
  },
  {
    name: '超长值按原样提交（不截断）',
    source: 'autofill',
    raw: `${'a'.repeat(300)}.example`,
    expected: `${'a'.repeat(300)}.example`,
  },
]

async function applyInput(
  user: ReturnType<typeof userEvent.setup>,
  host: HTMLElement,
  source: InputSource,
  raw: string
) {
  if (source === 'type') {
    await user.clear(host)
    await user.type(host, raw)
    return
  }
  if (source === 'paste') {
    await user.clear(host)
    await user.paste(raw)
    return
  }
  if (source === 'autofill') {
    fireEvent.change(host, { target: { value: raw } })
    return
  }
  await user.clear(host)
  await user.type(host, raw)
}

afterEach(() => vi.restoreAllMocks())

describe('SMTP Host 输入空间矩阵', () => {
  it.each(matrixCases)(
    '$name（来源=$source）精确提交 $expected',
    async (caseItem) => {
      const put = vi
        .spyOn(api, 'put')
        .mockResolvedValue({ data: { success: true } })
      const { user, host } = renderEmail()
      await applyInput(user, host, caseItem.source, caseItem.raw)

      await user.click(screen.getByRole('button', { name: 'Save Changes' }))
      await waitFor(() =>
        expect(put).toHaveBeenCalledWith(
          '/api/option/',
          expect.objectContaining({
            key: 'SMTPServer',
            value: caseItem.expected,
          })
        )
      )
    }
  )

  it('纯空格视为清空：提交 trim 后的空串，不提交原始空格', async () => {
    const put = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const { user, host } = renderEmail()
    await user.clear(host)
    await user.type(host, '   ')

    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() =>
      expect(put).toHaveBeenCalledWith(
        '/api/option/',
        expect.objectContaining({ key: 'SMTPServer', value: '' })
      )
    )
  })

  it('保存后输入框回显已保存值，不被清空', async () => {
    vi.spyOn(api, 'put').mockResolvedValue({ data: { success: true } })
    const { user, host } = renderEmail()
    await user.clear(host)
    await user.type(host, 'smtp.persist.example')

    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() => expect(host).toHaveValue('smtp.persist.example'))
  })
})
