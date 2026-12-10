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

import { UterRouteMirrorModeToggle } from '../uterroute-mirror-mode-toggle'

const getMirrorMode = vi.fn()
const setMirrorMode = vi.fn()

vi.mock(
  '../../../system-settings/models/lib/bailian-v2-config-api',
  () => ({
    getUterRouteMirrorMode: (...args: unknown[]) => getMirrorMode(...args),
    setUterRouteMirrorMode: (...args: unknown[]) => setMirrorMode(...args),
  })
)

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}))

vi.mock('sonner', () => ({
  toast: { success: vi.fn(), error: vi.fn(), warning: vi.fn() },
}))

describe('UterRouteMirrorModeToggle', () => {
  beforeEach(() => {
    getMirrorMode.mockReset()
    setMirrorMode.mockReset()
  })

  it('创建态：拨动开关只暂存意图，绝不写后端', async () => {
    const onChange = vi.fn()
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: false })
    render(
      <UterRouteMirrorModeToggle
        channelId={null}
        checked={false}
        onCheckedChange={onChange}
      />
    )
    await userEvent.click(
      screen.getByRole('switch', { name: 'Uter-Router mirror mode' })
    )
    expect(onChange).toHaveBeenCalledWith(true)
    expect(getMirrorMode).not.toHaveBeenCalled()
    expect(setMirrorMode).not.toHaveBeenCalled()
  })

  it('编辑态：挂载读取渠道状态，拨动开关即时写入', async () => {
    const onChange = vi.fn()
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: false })
    setMirrorMode.mockResolvedValue({ success: true, mirror_mode: true })
    render(
      <UterRouteMirrorModeToggle
        channelId={42}
        checked={false}
        onCheckedChange={onChange}
      />
    )
    await waitFor(() => expect(getMirrorMode).toHaveBeenCalledWith(42))
    await userEvent.click(
      screen.getByRole('switch', { name: 'Uter-Router mirror mode' })
    )
    await waitFor(() => expect(setMirrorMode).toHaveBeenCalledWith(42, true))
    await waitFor(() => expect(onChange).toHaveBeenCalledWith(true))
  })

  it('编辑态：默认开启的渠道显示开启，手工关闭显式写入 false', async () => {
    const onChange = vi.fn()
    // 后端对未配置渠道返回 mirror_mode=true（默认开启）。
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: true })
    setMirrorMode.mockResolvedValue({ success: true, mirror_mode: false })
    render(
      <UterRouteMirrorModeToggle
        channelId={77}
        checked
        onCheckedChange={onChange}
      />
    )
    await waitFor(() => expect(getMirrorMode).toHaveBeenCalledWith(77))
    const sw = screen.getByRole('switch', { name: 'Uter-Router mirror mode' })
    expect(sw).toHaveAttribute('aria-checked', 'true')
    await userEvent.click(sw)
    await waitFor(() => expect(setMirrorMode).toHaveBeenCalledWith(77, false))
    await waitFor(() => expect(onChange).toHaveBeenCalledWith(false))
  })

  it('编辑态：写入被拒绝时不改变状态', async () => {
    const onChange = vi.fn()
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: false })
    setMirrorMode.mockResolvedValue({
      success: false,
      message: 'not Uter-Router',
    })
    render(
      <UterRouteMirrorModeToggle
        channelId={9}
        checked={false}
        onCheckedChange={onChange}
      />
    )
    await waitFor(() => expect(getMirrorMode).toHaveBeenCalledWith(9))
    await userEvent.click(
      screen.getByRole('switch', { name: 'Uter-Router mirror mode' })
    )
    await waitFor(() => expect(setMirrorMode).toHaveBeenCalledWith(9, true))
    // 挂载读取会回调一次当前值(false)；写入被拒绝后不得再回调 true。
    expect(onChange).not.toHaveBeenCalledWith(true)
  })
})
