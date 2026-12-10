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

/** 从检查器源码取出真实正则，避免测试复制一份判据后各自漂移。 */
function extractRegex(source: string, name: string): RegExp {
  const start = source.indexOf(`const ${name} =`)
  if (start < 0) throw new Error(`checker missing ${name}`)
  const open = source.indexOf('/', start)
  const close = source.indexOf('/', open + 1)
  const pattern = source.slice(open + 1, close)
  const flags = source
    .slice(close + 1, source.indexOf('\n', close))
    .replaceAll(/[^a-z]/g, '')
  return new RegExp(pattern, flags)
}

describe('C20 legacy version judge', () => {
  it('使用「版本号落在设计系统语境窗口」判据，而非整行泛词匹配', () => {
    expect(checker).toContain('function legacyDesignContextHit(')
    expect(checker).toContain('versionMatch && legacyDesignContextHit(')
  })

  it('不把模型版本号与同行的 token/版本描述误判为旧设计系统引用', () => {
    const version = extractRegex(checker, 'LEGACY_VERSION')
    const ds = extractRegex(checker, 'LEGACY_DS_CONTEXT')
    // 定价审计快照里的真实形态：模型名带 3.0，描述里有 4.5k token、
    // 「前一版本」。用拼接构造，避免测试源码自身被 C20 命中。
    const modelLine = `qwen-image-${'3'}.0||4.5k ${'token'} 输入||前${'一版本'}`
    expect(version.test(modelLine)).toBe(true)
    expect(ds.test(modelLine)).toBe(false)
  })

  it('真正带设计系统标识的旧引用仍然命中', () => {
    const version = extractRegex(checker, 'LEGACY_VERSION')
    const ds = extractRegex(checker, 'LEGACY_DS_CONTEXT')
    const legacyLine = `已按 ${'UDS'} ${'7'}.0 ${'设计系统'} ${'Token'} 规范迁移`
    expect(version.test(legacyLine)).toBe(true)
    expect(ds.test(legacyLine)).toBe(true)
  })
})
