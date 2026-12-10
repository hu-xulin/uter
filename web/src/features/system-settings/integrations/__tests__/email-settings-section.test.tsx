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
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState, type ComponentProps } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { SettingsPageProvider } from '../../components/settings-page-context'
import { createEmailSchema } from '../email-settings-schema'
import { EmailSettingsSection } from '../email-settings-section'

type EmailValues = ComponentProps<typeof EmailSettingsSection>['defaultValues']
const defaults: EmailValues = {
  QuotaRemindThreshold: '0',
  EmailProvider: 'smtp',
  ResendApiKey: '',
  ResendKeyConfigured: true,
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

const schemaDefaults = {
  ...defaults,
  ResendSenderName: '',
  SMTPAccounts: [
    {
      account: 'sender@example.com',
      from: 'sender@example.com',
      dailyLimit: '0',
      token: '',
    },
  ],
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
  return userEvent.setup()
}
afterEach(() => vi.restoreAllMocks())

describe('email delivery settings', () => {
  it('keeps the balance notification threshold editable when Resend is selected', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({ EmailProvider: 'resend' })
    expect(
      screen.getByRole('textbox', { name: 'Sender email address' })
    ).toBeVisible()
    const threshold = screen.getByRole('spinbutton', {
      name: /Default reminder threshold/,
    })
    expect(threshold).toBeVisible()
    await user.clear(threshold)
    await user.type(threshold, '50')
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() =>
      expect(request).toHaveBeenCalledWith(
        '/api/option/',
        expect.objectContaining({ key: 'QuotaRemindThreshold' })
      )
    )
  })

  it('requires a key before first activating Resend and does not disable SMTP', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({ ResendKeyConfigured: false })
    await user.click(screen.getByRole('radio', { name: 'Resend API' }))
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    expect(
      await screen.findByText(
        'Configure a Resend API key before enabling Resend'
      )
    ).toBeVisible()
    expect(request).not.toHaveBeenCalled()
  })

  it('selects only one provider, hides inactive fields and retains SMTP drafts when switching back', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail()
    const host = screen.getByRole('textbox', { name: 'SMTP Host' })
    await user.clear(host)
    await user.type(host, 'draft.smtp.example.com')
    await user.click(screen.getByRole('radio', { name: 'Resend API' }))
    expect(screen.getByRole('radio', { name: 'Resend API' })).toBeChecked()
    expect(screen.getByRole('radio', { name: 'SMTP' })).not.toBeChecked()
    expect(
      screen.queryByRole('textbox', { name: 'SMTP Host' })
    ).not.toBeInTheDocument()
    // 展示态用 text 呈现掩码串（可核对前4后4），进入编辑态才切成 password。
    const resendKey = screen.getByLabelText('Resend API key')
    expect(resendKey).toHaveAttribute('type', 'text')
    await user.click(resendKey)
    expect(resendKey).toHaveAttribute('type', 'password')
    await user.click(screen.getByRole('radio', { name: 'SMTP' }))
    expect(screen.getByRole('textbox', { name: 'SMTP Host' })).toHaveValue(
      'draft.smtp.example.com'
    )
    expect(screen.queryByLabelText('Resend API key')).not.toBeInTheDocument()
    expect(request).not.toHaveBeenCalled()
  })

  it('saves Resend credentials before activating it and ignores invalid inactive SMTP fields', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({
      ResendKeyConfigured: false,
      SMTPPort: 'invalid',
      SMTPFrom: 'invalid',
    })
    await user.click(screen.getByRole('radio', { name: 'Resend API' }))
    const from = screen.getByRole('textbox', { name: 'Sender email address' })
    await user.clear(from)
    await user.type(from, 'mail@example.com')
    await user.type(
      screen.getByRole('textbox', { name: 'Sender name' }),
      'New API'
    )
    await user.type(screen.getByLabelText('Resend API key'), 'test-key')
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() => expect(request).toHaveBeenCalledTimes(3))
    expect(request.mock.calls.map((call) => call[1])).toEqual([
      { key: 'ResendFrom', value: '"New API" <mail@example.com>' },
      { key: 'ResendApiKey', value: 'test-key' },
      { key: 'EmailProvider', value: 'resend' },
    ])
    // 保存后密钥字段回到掩码展示态：只保留前 4 位，明文不留在表单里。
    await waitFor(() =>
      expect(screen.getByLabelText('Resend API key')).toHaveValue('test****')
    )
  })

  it('keeps a saved Resend key when its input is blank', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({ EmailProvider: 'resend' })
    const from = screen.getByRole('textbox', { name: 'Sender email address' })
    await user.clear(from)
    await user.type(from, 'changed@example.com')
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() => expect(request).toHaveBeenCalledTimes(1))
    expect(request).toHaveBeenCalledWith('/api/option/', {
      key: 'ResendFrom',
      value: 'changed@example.com',
    })
  })

  it('retains both Resend sender drafts when switching providers', async () => {
    const user = renderEmail({ EmailProvider: 'resend' })
    const from = screen.getByRole('textbox', { name: 'Sender email address' })
    await user.clear(from)
    await user.type(from, 'notify@another.example')
    await user.type(
      screen.getByRole('textbox', { name: 'Sender name' }),
      'New API 通知'
    )
    await user.click(screen.getByRole('radio', { name: 'SMTP' }))
    expect(
      screen.queryByRole('textbox', { name: 'Sender name' })
    ).not.toBeInTheDocument()
    await user.click(screen.getByRole('radio', { name: 'Resend API' }))
    expect(
      screen.getByRole('textbox', { name: 'Sender email address' })
    ).toHaveValue('notify@another.example')
    expect(screen.getByRole('textbox', { name: 'Sender name' })).toHaveValue(
      'New API 通知'
    )
  })

  it('switches back to SMTP without clearing or updating Resend credentials', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({ EmailProvider: 'resend' })
    await user.click(screen.getByRole('radio', { name: 'SMTP' }))
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() => expect(request).toHaveBeenCalledTimes(1))
    expect(request).toHaveBeenCalledWith('/api/option/', {
      key: 'EmailProvider',
      value: 'smtp',
    })
  })

  it('does not activate Resend if saving its credential fails', async () => {
    const request = vi.spyOn(api, 'put').mockResolvedValue({
      data: { success: false, message: 'Credential save rejected' },
    })
    const user = renderEmail()
    await user.click(screen.getByRole('radio', { name: 'Resend API' }))
    await user.type(screen.getByLabelText('Resend API key'), 'test-key')
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() => expect(request).toHaveBeenCalledTimes(1))
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Save Changes' })).toBeEnabled()
    )
    expect(request.mock.calls.map((call) => call[1])).toEqual([
      { key: 'ResendApiKey', value: 'test-key' },
    ])
  })

  it('rejects an empty Resend sender without submitting settings', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({ EmailProvider: 'resend', ResendFrom: '' })
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    expect(
      await screen.findByText('Enter a valid sender email address')
    ).toBeVisible()
    expect(request).not.toHaveBeenCalled()
  })

  it('supports changing the provider with the keyboard', async () => {
    const user = renderEmail()
    await user.click(screen.getByRole('radio', { name: 'SMTP' }))
    await user.keyboard('{ArrowRight}')
    expect(screen.getByRole('radio', { name: 'Resend API' })).toBeChecked()
    expect(
      screen.getByRole('textbox', { name: 'Sender email address' })
    ).toBeVisible()
  })

  it('loads a legacy named sender into two fields without changing saved settings', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({
      EmailProvider: 'resend',
      ResendFrom: 'New API <notify@example.com>',
    })
    expect(
      screen.getByRole('textbox', { name: 'Sender email address' })
    ).toHaveValue('notify@example.com')
    expect(screen.getByRole('textbox', { name: 'Sender name' })).toHaveValue(
      'New API'
    )
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    expect(request).not.toHaveBeenCalled()
  })

  it('round-trips quoted sender names and allows clearing the name', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({
      EmailProvider: 'resend',
      ResendFrom: '"New API, \\"Mail\\"" <notify@example.com>',
    })
    const name = screen.getByRole('textbox', { name: 'Sender name' })
    expect(name).toHaveValue('New API, "Mail"')
    await user.clear(name)
    await user.type(name, 'New API, "Support"')
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() =>
      expect(request).toHaveBeenLastCalledWith('/api/option/', {
        key: 'ResendFrom',
        value: '"New API, \\"Support\\"" <notify@example.com>',
      })
    )
    await user.clear(name)
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() =>
      expect(request).toHaveBeenLastCalledWith('/api/option/', {
        key: 'ResendFrom',
        value: 'notify@example.com',
      })
    )
  })

  it.each(['notify', 'New API <notify@example.com>'])(
    'rejects %s instead of a complete standalone sender email',
    async (address) => {
      const request = vi
        .spyOn(api, 'put')
        .mockResolvedValue({ data: { success: true } })
      const user = renderEmail({ EmailProvider: 'resend' })
      const from = screen.getByRole('textbox', { name: 'Sender email address' })
      await user.clear(from)
      await user.type(from, address)
      await user.click(screen.getByRole('button', { name: 'Save Changes' }))
      expect(
        await screen.findByText('Enter a valid sender email address')
      ).toBeVisible()
      expect(request).not.toHaveBeenCalled()
    }
  )

  it('validates provider values on the form boundary', () => {
    expect(
      createEmailSchema((key) => key).safeParse({
        ...schemaDefaults,
        EmailProvider: 'both',
      }).success
    ).toBe(false)
  })

  it('rejects line breaks in a Resend sender name', () => {
    const parsed = createEmailSchema((key) => key).safeParse({
      ...schemaDefaults,
      EmailProvider: 'resend',
      ResendSenderName: 'New API\r\nBcc: other@example.com',
    })
    expect(parsed.success).toBe(false)
    if (!parsed.success) {
      expect(parsed.error.issues).toEqual([
        expect.objectContaining({ path: ['ResendSenderName'] }),
      ])
    }
  })

  it('renders multiple sender accounts with usage and keeps unchanged tokens blank on save', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({
      SMTPAccountsView: JSON.stringify([
        {
          account: 'info@uter.ai',
          from: 'info@uter.ai',
          daily_limit: 400,
          token: 'info****a1b2',
          today_sent: 123,
        },
        {
          account: 'info01@uter.ai',
          from: '',
          daily_limit: 0,
          token: '',
          today_sent: 0,
        },
      ]),
    })
    // 两个账号按顺序渲染，并展示当日已发量。
    expect(screen.getByText(/Account 1/)).toBeVisible()
    expect(screen.getByText(/Account 2/)).toBeVisible()
    expect(screen.getByText(/Today sent: 123/)).toBeVisible()
    const accounts = screen.getAllByRole('textbox', { name: 'Sender account' })
    expect(accounts).toHaveLength(2)
    expect(accounts[0]).toHaveValue('info@uter.ai')
    expect(accounts[1]).toHaveValue('info01@uter.ai')

    // 只改第二行的每日上限：两个账号的密码都未动 → token 以空串提交
    // = 沿用库中原凭据（掩码串/留空都不当作新值）。
    const limits = screen.getAllByRole('spinbutton', {
      name: 'Daily send limit',
    })
    await user.clear(limits[1])
    await user.type(limits[1], '300')
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() =>
      expect(request).toHaveBeenCalledWith('/api/option/', {
        key: 'SMTPAccounts',
        value: JSON.stringify([
          {
            account: 'info@uter.ai',
            from: 'info@uter.ai',
            daily_limit: 400,
            token: '',
          },
          { account: 'info01@uter.ai', from: '', daily_limit: 300, token: '' },
        ]),
      })
    )
  })

  it('保存后 SMTP token 输入框回显掩码而不是被清空（存量凭据可回显）', async () => {
    vi.spyOn(api, 'put').mockResolvedValue({ data: { success: true } })
    const user = renderEmail({
      SMTPAccountsView: JSON.stringify([
        {
          account: 'info@uter.ai',
          from: 'info@uter.ai',
          daily_limit: 400,
          token: 'info****a1b2',
          today_sent: 0,
        },
      ]),
    })
    const limits = screen.getAllByRole('spinbutton', {
      name: 'Daily send limit',
    })
    await user.clear(limits[0])
    await user.type(limits[0], '500')
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))

    await waitFor(() => {
      expect(
        screen.getAllByLabelText('Password / Access Token')[0]
      ).toHaveValue('info****a1b2')
    })
  })

  it('sends a new token only for the row where it was typed', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({
      SMTPAccountsView: JSON.stringify([
        {
          account: 'info@uter.ai',
          from: '',
          daily_limit: 400,
          token: 'info****a1b2',
          today_sent: 0,
        },
        {
          account: 'info01@uter.ai',
          from: '',
          daily_limit: 400,
          token: 'info****c3d4',
          today_sent: 0,
        },
      ]),
    })
    await user.type(
      screen.getAllByLabelText('Password / Access Token')[1] as HTMLElement,
      'brand-new-secret'
    )
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() =>
      expect(request).toHaveBeenCalledWith('/api/option/', {
        key: 'SMTPAccounts',
        value: JSON.stringify([
          { account: 'info@uter.ai', from: '', daily_limit: 400, token: '' },
          {
            account: 'info01@uter.ai',
            from: '',
            daily_limit: 400,
            token: 'brand-new-secret',
          },
        ]),
      })
    )
  })

  it('requires at least one sender account in SMTP mode', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail({
      SMTPAccount: '',
      SMTPAccountsView: '[]',
    })
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    expect(
      await screen.findByText('At least one sender account is required')
    ).toBeVisible()
    expect(request).not.toHaveBeenCalled()
  })

  it('adds and removes sender accounts', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = renderEmail()
    await user.click(screen.getByRole('button', { name: 'Add sender account' }))
    const accounts = screen.getAllByRole('textbox', { name: 'Sender account' })
    expect(accounts).toHaveLength(2)
    await user.type(accounts[1], 'info01@uter.ai')
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    await waitFor(() =>
      expect(request).toHaveBeenCalledWith('/api/option/', {
        key: 'SMTPAccounts',
        value: JSON.stringify([
          {
            account: 'sender@example.com',
            from: 'sender@example.com',
            daily_limit: 0,
            token: '',
          },
          { account: 'info01@uter.ai', from: '', daily_limit: 0, token: '' },
        ]),
      })
    )
  })
})

/**
 * UDS 8.0.0 视觉契约回归。
 *
 * 这三组断言锁的是「改了样式但没改对」的静默退化：字号档位、选中态、
 * 卡片圆角、错误播报都不会让任何行为测试失败，只能靠显式契约守住。
 */
describe('email settings UDS 8.0.0 visual contract', () => {
  const providerCases = [
    { label: 'SMTP', forId: 'email-provider-smtp' },
    { label: 'Resend API', forId: 'email-provider-resend' },
  ] as const

  it.each(providerCases)(
    '供应商单选卡 $label 走 default 档位而不是继承设置页 field 档',
    ({ label }) => {
      renderEmail()
      const card = screen.getByRole('radio', { name: label }).closest('label')
      expect(card).not.toBeNull()
      // UDS8-S19 §3：单选项文字是 14/500，必须显式声明，否则会继承
      // SettingsForm 下发的 field（16/600），比旁边的普通标签还大。
      expect(card).toHaveAttribute('data-tier', 'default')
    }
  )

  it.each(providerCases)(
    '供应商单选卡 $label 具备品牌选中态与 UDS Card 圆角',
    ({ label }) => {
      renderEmail()
      const card = screen.getByRole('radio', { name: label }).closest('label')
      const className = card?.className ?? ''
      // UDS8-S20 §2/§8：选中态不能只靠 radio 圆点，卡片要有描边 + 浅底。
      expect(className).toContain('has-data-checked:border-primary')
      expect(className).toContain('has-data-checked:bg-primary-subtle')
      // UDS8-S07 §2 规则 3：Card 圆角是 xl(10px)，不是 lg(8px)。
      expect(className).toContain('rounded-xl')
      expect(className).not.toContain('rounded-lg')
    }
  )

  it('发信账号卡标题高于卡内字段标签，不出现层级倒挂', () => {
    renderEmail({
      SMTPAccountsView: JSON.stringify([
        {
          account: 'info@uter.ai',
          from: 'info@uter.ai',
          daily_limit: 400,
          token: 'info****a1b2',
          today_sent: 0,
        },
      ]),
    })
    // UDS8-S16：卡片标题 16/600（field）> 卡内字段 14/600（row）> 说明 14/400。
    const cardTitle = screen.getByText(/Account 1/).closest('label')
    expect(cardTitle).toHaveAttribute('data-tier', 'field')
    const fieldLabel = screen.getByText('Sender account').closest('label')
    expect(fieldLabel).toHaveAttribute('data-tier', 'row')
  })

  it('发信账号卡使用 UDS Card 圆角', () => {
    renderEmail({
      SMTPAccountsView: JSON.stringify([
        {
          account: 'info@uter.ai',
          from: '',
          daily_limit: 0,
          token: '',
          today_sent: 0,
        },
      ]),
    })
    const card = screen.getByText(/Account 1/).closest('div.rounded-xl')
    expect(card).not.toBeNull()
    expect(card?.className).not.toContain('rounded-lg')
  })

  it('选中态由 radio 的 data-checked 驱动，卡片描边选择器可命中', async () => {
    const user = renderEmail()
    const resend = screen.getByRole('radio', { name: 'Resend API' })
    const card = resend.closest('label')
    // 未选中时卡片不应带 data-checked，否则 `has-data-checked:` 会常亮。
    expect(resend).not.toHaveAttribute('data-checked')
    await user.click(resend)
    expect(resend).toHaveAttribute('data-checked')
    expect(card).not.toBeNull()
  })

  it('账号组错误以 role=alert 播报，而不是只显示红字', async () => {
    const user = renderEmail({ SMTPAccount: '', SMTPAccountsView: '[]' })
    await user.click(screen.getByRole('button', { name: 'Save Changes' }))
    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('At least one sender account is required')
  })
})
