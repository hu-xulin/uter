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
import { describe, expect, test } from 'vitest'

import { DEFAULT_LOGO } from '@/lib/constants'

import { UterBrandLogo } from '../uter-brand-logo'

describe('UterBrandLogo', () => {
  test('bundled default renders an inline theme-aware SVG using --uter-logo-fg', () => {
    render(<UterBrandLogo src={DEFAULT_LOGO} alt='Uter' />)
    const mark = screen.getByRole('img', { name: 'Uter' })
    expect(mark.tagName.toLowerCase()).toBe('svg')
    expect(mark.getAttribute('viewBox')).toBe('0 0 1095 1095')
    expect((mark as HTMLElement).style.color).toBe('var(--uter-logo-fg)')
    // 内联 path 走 currentColor，不得写死 #181818（深色主题下会不可见）。
    const path = mark.querySelector('path')
    expect(path?.getAttribute('fill')).toBe('currentColor')
    expect(path?.getAttribute('fill-rule')).toBe('evenodd')
  })

  test('pathless /logo.png (legacy default) is also treated as the bundled mark', () => {
    render(<UterBrandLogo src='/logo.png' alt='Logo' />)
    expect(
      screen.getByRole('img', { name: 'Logo' }).tagName.toLowerCase()
    ).toBe('svg')
  })

  test('admin-uploaded custom logo still renders as an <img>', () => {
    render(
      <UterBrandLogo src='https://cdn.example.com/brand.svg' alt='Custom' />
    )
    const img = screen.getByAltText('Custom')
    expect(img.tagName.toLowerCase()).toBe('img')
    expect(img.getAttribute('src')).toBe('https://cdn.example.com/brand.svg')
    expect(img.querySelector('path')).toBeNull()
  })
})
