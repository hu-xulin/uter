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

import { UterRouteMirrorModeSection } from '../uterroute-mirror-mode-section'

const getMirrorMode = vi.fn()
const setMirrorMode = vi.fn()

vi.mock('../lib/bailian-v2-config-api', () => ({
  getUterRouteMirrorMode: (...args: unknown[]) => getMirrorMode(...args),
  setUterRouteMirrorMode: (...args: unknown[]) => setMirrorMode(...args),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}))

vi.mock('sonner', () => ({
  toast: { success: vi.fn(), error: vi.fn() },
}))

describe('UterRouteMirrorModeSection', () => {
  beforeEach(() => {
    getMirrorMode.mockReset()
    setMirrorMode.mockReset()
  })

  it('keeps both actions disabled until a valid channel id is entered', () => {
    render(<UterRouteMirrorModeSection />)
    expect(screen.getByRole('button', { name: 'Uter-Router mirror: enable' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Uter-Router mirror: disable' })).toBeDisabled()
    expect(getMirrorMode).not.toHaveBeenCalled()
  })

  it('queries current state once a numeric channel id is entered', async () => {
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: true })
    render(<UterRouteMirrorModeSection />)
    await userEvent.type(screen.getByLabelText('Uter-Router mirror: channel id'), '42')
    await waitFor(() => expect(getMirrorMode).toHaveBeenCalledWith(42))
    await waitFor(() =>
      expect(screen.getByText('Uter-Router mirror: on')).toBeDefined(),
    )
  })

  it('enables mirror mode via an explicit operator action', async () => {
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: false })
    setMirrorMode.mockResolvedValue({ success: true, mirror_mode: true })
    render(<UterRouteMirrorModeSection />)
    await userEvent.type(screen.getByLabelText('Uter-Router mirror: channel id'), '42')
    await waitFor(() => expect(getMirrorMode).toHaveBeenCalled())
    await userEvent.click(screen.getByRole('button', { name: 'Uter-Router mirror: enable' }))
    await waitFor(() => expect(setMirrorMode).toHaveBeenCalledWith(42, true))
    await waitFor(() =>
      expect(screen.getByText('Uter-Router mirror: on')).toBeDefined(),
    )
  })

  it('does not enable when the server rejects the request', async () => {
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: false })
    setMirrorMode.mockResolvedValue({ success: false, message: 'not Uter-Router' })
    render(<UterRouteMirrorModeSection />)
    await userEvent.type(screen.getByLabelText('Uter-Router mirror: channel id'), '9')
    await waitFor(() => expect(getMirrorMode).toHaveBeenCalled())
    await userEvent.click(screen.getByRole('button', { name: 'Uter-Router mirror: enable' }))
    await waitFor(() => expect(setMirrorMode).toHaveBeenCalledWith(9, true))
    expect(screen.getByText('Uter-Router mirror: off')).toBeDefined()
  })
})
