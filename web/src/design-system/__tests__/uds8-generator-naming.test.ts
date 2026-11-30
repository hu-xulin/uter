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
import { join } from 'node:path'

import { describe, expect, it } from 'vitest'

const repo = join(process.cwd(), '..')
const generator = readFileSync(
  join(repo, 'docs/design-system/registry/build.mjs'),
  'utf8'
)
const generatedTs = readFileSync(
  join(repo, 'docs/design-system/runtime/tokens.ts'),
  'utf8'
)
const checker = readFileSync(
  join(repo, 'web/scripts/check-design-system-8.0.0.mjs'),
  'utf8'
)

const DS7_EXPORT =
  /\bDS7_(?:TOKENS|TOKEN_NAMES|GRADIENT_UTILITY|SYNTAX_LANGUAGES|HIGHLIGHTER_ENGINES)\b/

describe('UDS8 generator export naming', () => {
  it('generator emits DS8_* token exports', () => {
    expect(generator).toContain('export const DS8_TOKENS')
    expect(generator).toContain('export const DS8_TOKEN_NAMES')
    expect(generator).toContain('export const DS8_GRADIENT_UTILITY')
    expect(generator).toContain('export const DS8_SYNTAX_LANGUAGES')
    expect(generator).toContain('export const DS8_HIGHLIGHTER_ENGINES')
  })

  it('generator template contains no DS7_* exports', () => {
    expect(DS7_EXPORT.test(generator)).toBe(false)
  })

  it('generated tokens.ts contains no DS7_* exports', () => {
    expect(generatedTs).toContain('export const DS8_TOKENS')
    expect(DS7_EXPORT.test(generatedTs)).toBe(false)
  })

  it('C06 asserts DS8_TOKENS and rejects DS7_* exports', () => {
    expect(checker).toContain("ts.includes('DS8_TOKENS')")
    expect(checker).toContain('TS 仍含 DS7_* 旧导出')
  })
})
