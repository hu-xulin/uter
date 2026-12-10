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
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { UterMirrorModeToggle } from '../uter-mirror-mode-toggle'

const getMirrorMode = vi.fn()
const setMirrorMode = vi.fn()

vi.mock(
  '../../../system-settings/models/lib/bailian-v2-config-api',
  () => ({
    getUterMirrorMode: (...args: unknown[]) => getMirrorMode(...args),
    setUterMirrorMode: (...args: unknown[]) => setMirrorMode(...args),
  })
)

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}))

vi.mock('sonner', () => ({
  toast: { success: vi.fn(), error: vi.fn(), warning: vi.fn() },
}))

describe('UterMirrorModeToggle', () => {
  beforeEach(() => {
    getMirrorMode.mockReset()
    setMirrorMode.mockReset()
  })

  it('Claude 品牌：创建态拨动只暂存意图，绝不写后端', async () => {
    const onChange = vi.fn()
    render(
      <UterMirrorModeToggle
        brand='claude'
        channelId={null}
        checked={false}
        onCheckedChange={onChange}
      />
    )
    await userEvent.click(
      screen.getByRole('switch', { name: 'Uter-Claude mirror mode' })
    )
    expect(onChange).toHaveBeenCalledWith(true)
    expect(getMirrorMode).not.toHaveBeenCalled()
    expect(setMirrorMode).not.toHaveBeenCalled()
  })

  it('GPT 品牌：编辑态挂载读取状态，拨动即时写入品牌通用端点', async () => {
    const onChange = vi.fn()
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: true })
    setMirrorMode.mockResolvedValue({ success: true, mirror_mode: false })
    render(
      <UterMirrorModeToggle
        brand='gpt'
        channelId={42}
        checked
        onCheckedChange={onChange}
      />
    )
    await waitFor(() => expect(getMirrorMode).toHaveBeenCalledWith(42))
    const sw = screen.getByRole('switch', { name: 'Uter-GPT mirror mode' })
    expect(sw).toHaveAttribute('aria-checked', 'true')
    await userEvent.click(sw)
    await waitFor(() => expect(setMirrorMode).toHaveBeenCalledWith(42, false))
    await waitFor(() => expect(onChange).toHaveBeenCalledWith(false))
  })

  it('编辑态：写入被拒绝时不改变状态', async () => {
    const onChange = vi.fn()
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: false })
    setMirrorMode.mockResolvedValue({
      success: false,
      message: 'channel is not an Uter upstream brand channel',
    })
    render(
      <UterMirrorModeToggle
        brand='claude'
        channelId={9}
        checked={false}
        onCheckedChange={onChange}
      />
    )
    await waitFor(() => expect(getMirrorMode).toHaveBeenCalledWith(9))
    await userEvent.click(
      screen.getByRole('switch', { name: 'Uter-Claude mirror mode' })
    )
    await waitFor(() => expect(setMirrorMode).toHaveBeenCalledWith(9, true))
    expect(onChange).not.toHaveBeenCalledWith(true)
  })
})
