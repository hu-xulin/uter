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
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import { describe, expect, test } from 'vitest'

import {
  DEFAULT_LOGO,
  FAVICON_ICO_VERSION,
  FAVICON_PNG_URL,
  FAVICON_PNG_VERSION,
  FAVICON_SVG_URL,
  FAVICON_SVG_VERSION,
  FAVICON_URL,
  LOGO_ASSET_VERSION,
} from '../constants'

const indexHtml = readFileSync(resolve(__dirname, '../../../index.html'), 'utf8')

describe('favicon and logo asset versions', () => {
  test('static HTML favicon version matches the runtime cache-busted URL', () => {
    expect(FAVICON_URL).toBe(`/favicon-legacy.ico?v=${FAVICON_ICO_VERSION}`)
    expect(indexHtml).toContain(
      `href="/favicon-legacy.ico?v=${FAVICON_ICO_VERSION}"`
    )
  })

  test('declares the vector favicon and PNG fallback with matching versions', () => {
    expect(FAVICON_SVG_URL).toBe(`/favicon.svg?v=${FAVICON_SVG_VERSION}`)
    expect(FAVICON_PNG_URL).toBe(`/favicon.png?v=${FAVICON_PNG_VERSION}`)
    expect(indexHtml).toContain(
      `<link rel="icon" type="image/svg+xml" href="${FAVICON_SVG_URL}" />`
    )
    expect(indexHtml).toContain(
      `<link rel="alternate icon" type="image/png" href="${FAVICON_PNG_URL}" />`
    )
    // SVG must come before the raster fallbacks so browsers prefer vector.
    expect(indexHtml.indexOf('type="image/svg+xml"')).toBeLessThan(
      indexHtml.indexOf('type="image/png"')
    )
  })

  test('static HTML apple-touch logo version matches DEFAULT_LOGO', () => {
    expect(DEFAULT_LOGO).toBe(`/logo.png?v=${LOGO_ASSET_VERSION}`)
    expect(indexHtml).toContain(
      `href="/logo.png?v=${LOGO_ASSET_VERSION}"`
    )
  })
})
