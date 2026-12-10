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
import { describe, expect, test } from 'vitest'

import { isUterRouteBaseUrl, isUterRouteConfiguredBaseUrl } from '../uterroute'

describe('isUterRouteBaseUrl', () => {
  test('matches the configured host and its subdomains', () => {
    expect(
      isUterRouteBaseUrl(
        'https://example-upstream.test/v1',
        'example-upstream.test'
      )
    ).toBe(true)
    expect(
      isUterRouteBaseUrl('api.example-upstream.test', 'example-upstream.test')
    ).toBe(true)
    expect(
      isUterRouteBaseUrl(
        'https://EXAMPLE-UPSTREAM.TEST',
        'example-upstream.test'
      )
    ).toBe(true)
  })

  test('rejects lookalike hosts and missing configuration', () => {
    expect(
      isUterRouteBaseUrl(
        'https://example-upstream.test.evil.example',
        'example-upstream.test'
      )
    ).toBe(false)
    expect(
      isUterRouteBaseUrl(
        'https://evil-example-upstream.test',
        'example-upstream.test'
      )
    ).toBe(false)
    expect(
      isUterRouteBaseUrl('https://api.example.com', 'example-upstream.test')
    ).toBe(false)
    expect(isUterRouteBaseUrl('https://example-upstream.test', '')).toBe(false)
    expect(isUterRouteBaseUrl('', 'example-upstream.test')).toBe(false)
  })

  test('ignores a trailing dot on the configured hostname', () => {
    expect(
      isUterRouteBaseUrl(
        'https://example-upstream.test/v1',
        'example-upstream.test.'
      )
    ).toBe(true)
  })
})

describe('isUterRouteConfiguredBaseUrl', () => {
  test('matches the configured origin and ignores only the path', () => {
    expect(
      isUterRouteConfiguredBaseUrl(
        'https://route.example.com/v1/models',
        'https://route.example.com'
      )
    ).toBe(true)
    expect(
      isUterRouteConfiguredBaseUrl(
        'http://route.example.com',
        'https://route.example.com'
      )
    ).toBe(false)
    expect(
      isUterRouteConfiguredBaseUrl(
        'https://route.example.com:8443',
        'https://route.example.com'
      )
    ).toBe(false)
  })
})
