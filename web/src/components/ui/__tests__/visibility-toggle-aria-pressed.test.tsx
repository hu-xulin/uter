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
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import { PasswordInput } from '../../password-input'
import { SecretFileInput } from '../secret-file-input'
import { SecretInput } from '../secret-input'
import { SecretTextarea } from '../secret-textarea'

/**
 * UDS8 §19 规则 8：所有可见性切换按钮必须同时提供 aria-label 与 aria-pressed，
 * 且 aria-pressed 与当前明文态一一对应。此前只有 aria-label，读屏用户无法
 * 判断当前是明文还是隐藏态。
 */
const MASKED = 'abcd********wxyz'
const PLAIN_TEXT = 'abcd12345678wxyz'

describe('可见性切换按钮的 aria-pressed（§19 规则 8）', () => {
  it('PasswordInput 切换时 aria-pressed 随明文态同步', async () => {
    const user = userEvent.setup()
    render(<PasswordInput aria-label='API key' />)

    const button = screen.getByRole('button', {
      name: 'Toggle password visibility',
    })
    expect(button).toHaveAttribute('aria-pressed', 'false')

    await user.click(button)
    expect(button).toHaveAttribute('aria-pressed', 'true')

    await user.click(button)
    expect(button).toHaveAttribute('aria-pressed', 'false')
  })

  it('SecretInput 的 aria-pressed 与揭示态同步', () => {
    const props = {
      value: MASKED,
      onChange: vi.fn(),
      onReveal: vi.fn(),
      onHide: vi.fn(),
      'aria-label': 'Secret key',
    }
    const { rerender } = render(<SecretInput {...props} />)

    expect(screen.getByRole('button', { name: 'Reveal secret' })).toHaveAttribute(
      'aria-pressed',
      'false'
    )

    rerender(<SecretInput {...props} revealedValue={PLAIN_TEXT} />)
    expect(screen.getByRole('button', { name: 'Hide secret' })).toHaveAttribute(
      'aria-pressed',
      'true'
    )
  })

  it('SecretTextarea 的 aria-pressed 与揭示态同步', () => {
    const props = {
      value: MASKED,
      onChange: vi.fn(),
      onReveal: vi.fn(),
      onHide: vi.fn(),
      'aria-label': 'Certificate',
    }
    const { rerender } = render(<SecretTextarea {...props} />)

    expect(screen.getByRole('button', { name: 'Reveal secret' })).toHaveAttribute(
      'aria-pressed',
      'false'
    )

    rerender(<SecretTextarea {...props} revealedValue={PLAIN_TEXT} />)
    expect(screen.getByRole('button', { name: 'Hide secret' })).toHaveAttribute(
      'aria-pressed',
      'true'
    )
  })

  it('SecretFileInput 的 Reveal / Hide 按钮带正确的 aria-pressed', async () => {
    const user = userEvent.setup()
    render(<SecretFileInput value={PLAIN_TEXT} onChange={vi.fn()} />)

    expect(screen.getByRole('button', { name: 'Reveal' })).toHaveAttribute(
      'aria-pressed',
      'false'
    )

    await user.click(screen.getByRole('button', { name: 'Reveal' }))
    expect(screen.getByRole('button', { name: 'Hide' })).toHaveAttribute(
      'aria-pressed',
      'true'
    )
  })

  it('SecretFileInput 掩码凭证的 aria-pressed 与受控揭示态同步', () => {
    const props = {
      value: MASKED,
      onChange: vi.fn(),
      onReveal: vi.fn(),
      onHide: vi.fn(),
    }
    const { rerender } = render(<SecretFileInput {...props} />)

    expect(screen.getByRole('button', { name: 'Reveal' })).toHaveAttribute(
      'aria-pressed',
      'false'
    )

    rerender(<SecretFileInput {...props} revealedValue={PLAIN_TEXT} />)
    expect(screen.getByRole('button', { name: 'Hide' })).toHaveAttribute(
      'aria-pressed',
      'true'
    )
  })
})
