/*
 * Copyright (C) 2023-2026 Uter.ai
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 *
 * For commercial licensing, please contact support@uter.ai
 */
import {
  mkdtempSync,
  mkdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

import { afterEach, describe, expect, it } from 'vitest'

import {
  assertVersionAlignment,
  DEFAULT_ES_ROOT,
  DEFAULT_SOURCE_PATH,
  discoverInstalledIconContract,
  extractSourceContract,
  validateLobeIconContract,
} from '../../../scripts/check-lobe-icon-extension.mjs'

const realSource = readFileSync(DEFAULT_SOURCE_PATH, 'utf8')
const tempDirs: string[] = []

function makeEsRoot(files: string[]) {
  const root = mkdtempSync(join(tmpdir(), 'lobe-icon-contract-'))
  tempDirs.push(root)
  for (const file of files) {
    const absolute = join(root, file)
    mkdirSync(join(absolute, '..'), { recursive: true })
    writeFileSync(absolute, '')
  }
  return root
}

afterEach(() => {
  for (const dir of tempDirs.splice(0)) {
    rmSync(dir, { recursive: true, force: true })
  }
})

describe('LobeHub 图标扩展名契约门禁', () => {
  it('对已安装包与源码的真实状态放行', () => {
    const report = validateLobeIconContract({
      sourceText: realSource,
      esRoot: DEFAULT_ES_ROOT,
    })
    expect(report.extension).toBe('.mjs')
    expect(report.layout).toBe('components')
    expect(report.fileCount).toBeGreaterThan(100)
    expect(report.brandCount).toBeGreaterThan(20)
  })

  it('拦截动态 import 模板写成 .js（历史回归：7c2610403 / a91948476）', () => {
    const tampered = realSource.replace('${variant}.mjs`', '${variant}.js`')
    expect(tampered).not.toBe(realSource)
    expect(() =>
      validateLobeIconContract({
        sourceText: tampered,
        esRoot: DEFAULT_ES_ROOT,
      })
    ).toThrow(/动态 import 扩展名错误/)
  })

  it('拦截只改 webpackInclude 注释而漏改 import 模板', () => {
    const tampered = realSource.replace('\\.mjs$/', '\\.js$/')
    expect(tampered).not.toBe(realSource)
    expect(() =>
      validateLobeIconContract({
        sourceText: tampered,
        esRoot: DEFAULT_ES_ROOT,
      })
    ).toThrow(/webpackInclude 扩展名错误/)
  })

  it('拦截把变体路径从 components 层级移到品牌根目录', () => {
    const tampered = realSource
      .replace(
        '/${baseKey}/components/${variant}.mjs',
        '/${baseKey}/${variant}.mjs'
      )
      .replace('components[\\\\/]', '')
    expect(() =>
      validateLobeIconContract({
        sourceText: tampered,
        esRoot: DEFAULT_ES_ROOT,
      })
    ).toThrow(/层级错误/)
  })

  it('从真实文件发现扩展名，不硬编码 .mjs', () => {
    const jsOnly = makeEsRoot([
      'OpenAI/components/Color.js',
      'Claude/components/Mono.js',
      'Gemini/components/Color.js',
    ])
    expect(discoverInstalledIconContract(jsOnly).extension).toBe('.js')
    expect(discoverInstalledIconContract(jsOnly).layout).toBe('components')
  })

  it('扩展名或层级存在歧义时 fail-closed', () => {
    const mixed = makeEsRoot([
      'OpenAI/components/Color.mjs',
      'Claude/components/Mono.js',
    ])
    expect(() => discoverInstalledIconContract(mixed)).toThrow(/多种变体扩展名/)

    const mixedLayout = makeEsRoot([
      'OpenAI/components/Color.mjs',
      'Claude/Color.mjs',
    ])
    expect(() => discoverInstalledIconContract(mixedLayout)).toThrow(/多个层级/)
  })

  it('拦截 bun.lock 与 node_modules 版本漂移（历史根因）', () => {
    expect(() =>
      assertVersionAlignment({
        lockedVersion: '5.22.0',
        installedVersion: '5.23.1',
      })
    ).toThrow(/版本漂移/)
    expect(() =>
      assertVersionAlignment({
        lockedVersion: '5.23.1',
        installedVersion: '5.23.1',
      })
    ).not.toThrow()
  })

  it('源码契约提取同时读取 import 模板与 webpackInclude', () => {
    const contract = extractSourceContract(realSource)
    expect(contract.importExtension).toBe('.mjs')
    expect(contract.includeExtension).toBe('.mjs')
    expect(contract.importLayout).toBe('components')
    expect(contract.includeLayout).toBe('components')
  })
})
