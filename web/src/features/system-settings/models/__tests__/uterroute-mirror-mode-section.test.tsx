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
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { SettingsPageProvider } from '../../components/settings-page-context'
import { UterRouteMirrorModeSection } from '../uterroute-mirror-mode-section'

const getMirrorMode = vi.fn()
const setMirrorMode = vi.fn()
const toastError = vi.fn()

vi.mock('../lib/bailian-v2-config-api', () => ({
  getUterRouteMirrorMode: (...args: unknown[]) => getMirrorMode(...args),
  setUterRouteMirrorMode: (...args: unknown[]) => setMirrorMode(...args),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}))

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn(),
    error: (...args: unknown[]) => toastError(...args),
  },
}))

function renderSection() {
  const actionsContainer = document.createElement('div')
  const titleStatusContainer = document.createElement('div')
  document.body.append(actionsContainer, titleStatusContainer)

  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  })

  render(
    <QueryClientProvider client={queryClient}>
      <SettingsPageProvider
        actionsContainer={actionsContainer}
        titleStatusContainer={titleStatusContainer}
      >
        <UterRouteMirrorModeSection />
      </SettingsPageProvider>
    </QueryClientProvider>
  )
}

describe('UterRouteMirrorModeSection settings skeleton', () => {
  beforeEach(() => {
    getMirrorMode.mockReset()
    setMirrorMode.mockReset()
    toastError.mockReset()
  })

  afterEach(() => {
    cleanup()
    document.body.replaceChildren()
  })

  it('keeps the page save action and switch disabled until a valid channel id is entered', () => {
    renderSection()

    expect(screen.getByRole('button', { name: 'Save Changes' })).toBeDisabled()
    expect(
      screen.getByRole('switch', { name: 'Uter-Router mirror: enable' })
    ).toHaveAttribute('aria-disabled', 'true')
    expect(getMirrorMode).not.toHaveBeenCalled()
  })

  it('queries current state and hydrates the standard switch once a numeric channel id is entered', async () => {
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: true })
    renderSection()

    await userEvent.type(
      screen.getByLabelText('Uter-Router mirror: channel id'),
      '42'
    )

    await waitFor(() => expect(getMirrorMode).toHaveBeenCalledWith(42))
    await waitFor(() =>
      expect(
        screen.getByRole('switch', { name: 'Uter-Router mirror: enable' })
      ).toHaveAttribute('aria-checked', 'true')
    )
    expect(screen.getByText('Uter-Router mirror: on')).toBeDefined()
  })

  it('enables mirror mode through the shared save action', async () => {
    let savedMirrorMode = false
    getMirrorMode.mockImplementation(async () => ({
      success: true,
      mirror_mode: savedMirrorMode,
    }))
    setMirrorMode.mockImplementation(async () => {
      savedMirrorMode = true
      return { success: true, mirror_mode: true }
    })
    renderSection()

    await userEvent.type(
      screen.getByLabelText('Uter-Router mirror: channel id'),
      '42'
    )
    await waitFor(() => expect(getMirrorMode).toHaveBeenCalledWith(42))
    await waitFor(() =>
      expect(
        screen.getByRole('switch', { name: 'Uter-Router mirror: enable' })
      ).toHaveAttribute('aria-checked', 'false')
    )
    await userEvent.click(
      screen.getByRole('switch', { name: 'Uter-Router mirror: enable' })
    )
    await userEvent.click(screen.getByRole('button', { name: 'Save Changes' }))

    await waitFor(() => expect(setMirrorMode).toHaveBeenCalledWith(42, true))
    await waitFor(() =>
      expect(
        screen.getByRole('switch', { name: 'Uter-Router mirror: enable' })
      ).toHaveAttribute('aria-checked', 'true')
    )
  })

  it('reverts the switch when the server rejects the request', async () => {
    getMirrorMode.mockResolvedValue({ success: true, mirror_mode: false })
    setMirrorMode.mockResolvedValue({
      success: false,
      message: 'not Uter-Router',
    })
    renderSection()

    await userEvent.type(
      screen.getByLabelText('Uter-Router mirror: channel id'),
      '9'
    )
    await waitFor(() => expect(getMirrorMode).toHaveBeenCalledWith(9))
    await userEvent.click(
      screen.getByRole('switch', { name: 'Uter-Router mirror: enable' })
    )
    await userEvent.click(screen.getByRole('button', { name: 'Save Changes' }))

    await waitFor(() => expect(setMirrorMode).toHaveBeenCalledWith(9, true))
    await waitFor(() => expect(toastError).toHaveBeenCalled())
    expect(
      screen.getByRole('switch', { name: 'Uter-Router mirror: enable' })
    ).toHaveAttribute('aria-checked', 'false')
  })
})
