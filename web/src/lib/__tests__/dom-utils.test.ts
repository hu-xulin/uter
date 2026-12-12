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
import { afterEach, beforeEach, describe, expect, test } from 'vitest'

import { applyFaviconToDom } from '../dom-utils'

function addIconLink(rel: string, type: string, href: string) {
  const link = document.createElement('link')
  link.rel = rel
  link.type = type
  link.href = href
  document.head.appendChild(link)
  return link
}

describe('applyFaviconToDom', () => {
  beforeEach(() => {
    document
      .querySelectorAll<HTMLLinkElement>('link[rel~="icon"]')
      .forEach((l) => l.remove())
  })

  afterEach(() => {
    document
      .querySelectorAll<HTMLLinkElement>('link[rel~="icon"]')
      .forEach((l) => l.remove())
  })

  test('refreshes only the .ico fallback and keeps vector/PNG declarations', () => {
    addIconLink('icon', 'image/svg+xml', '/favicon.svg?v=12')
    addIconLink('alternate icon', 'image/png', '/favicon.png?v=12')
    const ico = addIconLink(
      'alternate icon',
      'image/x-icon',
      '/favicon-legacy.ico?v=11'
    )

    applyFaviconToDom('/favicon-legacy.ico?v=12')

    expect(document.querySelector('link[type="image/svg+xml"]')).not.toBeNull()
    expect(document.querySelector('link[type="image/png"]')).not.toBeNull()
    expect(new URL(ico.href).pathname + new URL(ico.href).search).toBe(
      '/favicon-legacy.ico?v=12'
    )
    expect(document.querySelectorAll('link[rel~="icon"]')).toHaveLength(3)
  })

  test('creates an .ico fallback when none exists without dropping other icons', () => {
    addIconLink('icon', 'image/svg+xml', '/favicon.svg?v=12')

    applyFaviconToDom('/favicon-legacy.ico?v=12')

    expect(document.querySelector('link[type="image/svg+xml"]')).not.toBeNull()
    const ico = document.querySelector<HTMLLinkElement>(
      'link[rel~="icon"][type="image/x-icon"]'
    )
    expect(ico).not.toBeNull()
    expect(
      ico ? new URL(ico.href).pathname + new URL(ico.href).search : null
    ).toBe('/favicon-legacy.ico?v=12')
  })

  test('is a no-op when the .ico already points at the target URL', () => {
    const ico = addIconLink(
      'alternate icon',
      'image/x-icon',
      '/favicon-legacy.ico?v=12'
    )

    applyFaviconToDom('/favicon-legacy.ico?v=12')

    expect(new URL(ico.href).pathname + new URL(ico.href).search).toBe(
      '/favicon-legacy.ico?v=12'
    )
    expect(document.querySelectorAll('link[rel~="icon"]')).toHaveLength(1)
  })
})
