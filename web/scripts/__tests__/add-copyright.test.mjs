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
import { spawnSync } from 'node:child_process'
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

// jsdom 下 import.meta.url 不是 file scheme，按 vitest 工作目录（web/）解析。
const scriptPath = join(process.cwd(), 'scripts', 'add-copyright.mjs')
const canonicalHeader = `/*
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
`

let root

function runCheck(source) {
  root = mkdtempSync(join(tmpdir(), 'uter-copyright-check-'))
  mkdirSync(join(root, 'src'), { recursive: true })
  mkdirSync(join(root, 'scripts'), { recursive: true })
  writeFileSync(join(root, 'src', 'fixture.ts'), source)
  return spawnSync(process.execPath, [scriptPath, '--check'], {
    cwd: root,
    encoding: 'utf8',
  })
}

afterEach(() => {
  if (root) rmSync(root, { recursive: true, force: true })
  root = undefined
})

describe('copyright header check', () => {
  it('accepts the canonical Uter header without requesting an update', () => {
    const result = runCheck(`${canonicalHeader}export const fixture = true\\n`)

    expect(result.status).toBe(0)
    expect(result.stdout).toContain('checked 1')
  })

  it('fails closed when a source file has no project header', () => {
    const result = runCheck('export const fixture = true\\n')

    expect(result.status).toBe(1)
  })

  // 回归：own 头只要声明 Uter.ai 为版权人就必须标准化。此前判据要求整块
  // 完全匹配（含商业许可行），任何措辞变形都会被误判为第三方并永久跳过，
  // 导致残缺头反复出现在新建文件里。
  it.each([
    [
      '缺商业许可行',
      `/*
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
along with this program; see <https://www.gnu.org/licenses/>.
*/
`,
    ],
    [
      '缺少 If not 措辞',
      `/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

You should have received a copy of the GNU Affero General Public License
along with this program. If not see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
`,
    ],
    [
      '仅剩版权人一行',
      `/*
Copyright (C) 2023-2026 Uter.ai
*/
`,
    ],
    [
      '星号缩进的块注释',
      `/*
 * Copyright (C) 2023-2026 Uter.ai
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or (at your option) any later version.
 */
`,
    ],
  ])('normalizes a malformed Uter header: %s', (_label, header) => {
    const check = runCheck(`${header}export const fixture = true\n`)
    expect(check.status).toBe(1)
    expect(check.stdout).toContain('updated 1')
    expect(check.stdout).toContain('skipped third-party 0')

    const fix = spawnSync(process.execPath, [scriptPath], {
      cwd: root,
      encoding: 'utf8',
    })
    expect(fix.status).toBe(0)
    expect(readFileSync(join(root, 'src', 'fixture.ts'), 'utf8')).toBe(
      `${canonicalHeader}export const fixture = true\n`
    )

    const recheck = spawnSync(process.execPath, [scriptPath, '--check'], {
      cwd: root,
      encoding: 'utf8',
    })
    expect(recheck.status).toBe(0)
    expect(recheck.stdout).toContain('updated 0')
  })

  it('keeps a genuine third-party header untouched', () => {
    const thirdParty = `/*
Copyright (C) 2019 Some Other Project
Licensed under the MIT License.
*/
`
    const result = runCheck(`${thirdParty}export const fixture = true\n`)

    expect(result.status).toBe(0)
    expect(result.stdout).toContain('skipped third-party 1')
    expect(result.stdout).toContain('updated 0')
  })
})

describe('copyright header targeted mode (pre-commit)', () => {
  function setupTargeted() {
    root = mkdtempSync(join(tmpdir(), 'uter-copyright-targeted-'))
    mkdirSync(join(root, 'src'), { recursive: true })
    mkdirSync(join(root, 'scripts'), { recursive: true })
  }

  it('checks only listed files and fails closed on a missing header', () => {
    setupTargeted()
    writeFileSync(join(root, 'src', 'fixture.ts'), 'export const a = 1\n')
    writeFileSync(join(root, 'src', 'other.ts'), 'export const b = 2\n')

    const result = spawnSync(
      process.execPath,
      [scriptPath, '--check', '--files', 'src/fixture.ts'],
      { cwd: root, encoding: 'utf8' }
    )
    expect(result.status).toBe(1)
    expect(result.stdout).toContain('checked 1')
    expect(result.stderr).toContain('src/fixture.ts')
    expect(result.stderr).not.toContain('src/other.ts')
  })

  it('only rewrites explicitly listed files', () => {
    setupTargeted()
    writeFileSync(join(root, 'src', 'fixture.ts'), 'export const a = 1\n')
    writeFileSync(join(root, 'src', 'other.ts'), 'export const b = 2\n')

    const fix = spawnSync(
      process.execPath,
      [scriptPath, '--files', 'src/fixture.ts'],
      { cwd: root, encoding: 'utf8' }
    )
    expect(fix.status).toBe(0)
    expect(readFileSync(join(root, 'src', 'fixture.ts'), 'utf8')).toContain(
      'Copyright (C) 2023-2026 Uter.ai'
    )
    expect(readFileSync(join(root, 'src', 'other.ts'), 'utf8')).toBe(
      'export const b = 2\n'
    )
  })

  it('rejects paths outside src/scripts', () => {
    setupTargeted()
    const result = spawnSync(
      process.execPath,
      [scriptPath, '--files', 'README.md'],
      { cwd: root, encoding: 'utf8' }
    )

    expect(result.status).toBe(1)
    expect(result.stderr).toContain('outside src/scripts')
  })
})
