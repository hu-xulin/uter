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
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, test, vi } from 'vitest'

import { ChannelApiAccessSection } from '../drawers/sections/channel-api-access-section'
import { ChannelAuthSection } from '../drawers/sections/channel-auth-section'
import { ChannelBasicSection } from '../drawers/sections/channel-basic-section'
import { ChannelModelsSection } from '../drawers/sections/channel-models-section'

// Return the key verbatim so the section titles are stable/assertable.
vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { resolvedLanguage: 'en', language: 'en' },
  }),
}))

afterEach(() => {
  cleanup()
})

describe('channel configuration section accessible grouping (Phase 2)', () => {
  test('SideDrawerSection-backed sections expose an accessible name via the heading', () => {
    render(
      <>
        <ChannelBasicSection>
          <span>basic body</span>
        </ChannelBasicSection>
        <ChannelApiAccessSection>
          <span>api body</span>
        </ChannelApiAccessSection>
      </>
    )

    const basic = screen.getByRole('region', { name: 'Basic Information' })
    const api = screen.getByRole('region', { name: 'Credentials' })

    expect(basic).toBeTruthy()
    expect(api).toBeTruthy()
    expect(basic.querySelector('h3')?.id).toBeTruthy()
    expect(api.querySelector('h3')?.id).toBeTruthy()
    expect(basic.getAttribute('aria-labelledby')).toBe(
      basic.querySelector('h3')?.id
    )
    expect(api.getAttribute('aria-labelledby')).toBe(
      api.querySelector('h3')?.id
    )
  })

  test('channel form sections use the 24px group gap token', () => {
    render(
      <>
        <ChannelBasicSection>
          <span>basic body</span>
        </ChannelBasicSection>
        <ChannelApiAccessSection>
          <span>api body</span>
        </ChannelApiAccessSection>
        <ChannelModelsSection>
          <span>models body</span>
        </ChannelModelsSection>
      </>
    )

    expect(
      screen.getByRole('region', { name: 'Basic Information' })
    ).toHaveClass('gap-6')
    expect(screen.getByRole('region', { name: 'Credentials' })).toHaveClass(
      'gap-6'
    )
    expect(screen.getByRole('region', { name: 'Models & Groups' })).toHaveClass(
      'gap-6'
    )
  })

  test('ChannelAuthSection exposes a named group instead of an unlabeled divider', () => {
    render(
      <ChannelAuthSection>
        <span>auth body</span>
      </ChannelAuthSection>
    )

    const group = screen.getByRole('group', { name: 'Authentication' })
    expect(group).toBeTruthy()
    expect(group.textContent).toContain('auth body')
  })

  test('section headings remain visible text (no name/label mismatch)', () => {
    render(
      <ChannelAuthSection>
        <span>auth body</span>
      </ChannelAuthSection>
    )

    // Visible heading text must match the accessible name of its group.
    expect(screen.getByText('Authentication')).toBeTruthy()
    expect(screen.getByRole('group', { name: 'Authentication' })).toBeTruthy()
  })
})
