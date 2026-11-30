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
  copyFileSync,
  mkdirSync,
  mkdtempSync,
  rmSync,
  writeFileSync,
} from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

import { afterEach, describe, expect, it } from 'vitest'

// jsdom 下 import.meta.url 不是 file scheme，按 vitest 工作目录（web/）解析。
const scriptsDir = join(process.cwd(), 'scripts')
const fixerScript = join(scriptsDir, 'add-copyright.mjs')
const precommitScript = join(scriptsDir, 'copyright-precommit.mjs')

let root

function git(args, options = {}) {
  return spawnSync('git', args, { cwd: root, encoding: 'utf8', ...options })
}

function setupRepo() {
  root = mkdtempSync(join(tmpdir(), 'uter-copyright-precommit-'))
  git(['init', '-q'])
  git(['config', 'user.name', 'Uter.ai'])
  git(['config', 'user.email', 'huxulin.hxl@gmail.com'])
  mkdirSync(join(root, 'web', 'scripts'), { recursive: true })
  mkdirSync(join(root, 'web', 'src'), { recursive: true })
  copyFileSync(fixerScript, join(root, 'web', 'scripts', 'add-copyright.mjs'))
  copyFileSync(
    precommitScript,
    join(root, 'web', 'scripts', 'copyright-precommit.mjs')
  )
}

function runGate() {
  return spawnSync(process.execPath, ['web/scripts/copyright-precommit.mjs'], {
    cwd: root,
    encoding: 'utf8',
  })
}

afterEach(() => {
  if (root) rmSync(root, { recursive: true, force: true })
  root = undefined
})

describe('copyright pre-commit gate', () => {
  it('adds the header to a fully staged source file and re-stages it', () => {
    setupRepo()
    writeFileSync(
      join(root, 'web', 'src', 'fixture.ts'),
      'export const a = 1\n'
    )
    git(['add', '--', 'web/src/fixture.ts'])

    const result = runGate()

    expect(result.status).toBe(0)
    const stagedBlob = git(['show', ':web/src/fixture.ts'])
    expect(stagedBlob.status).toBe(0)
    expect(stagedBlob.stdout).toContain('Copyright (C) 2023-2026 Uter.ai')
    expect(stagedBlob.stdout).toContain('export const a = 1')
  })

  it('blocks when a staged source file also has unstaged changes', () => {
    setupRepo()
    writeFileSync(
      join(root, 'web', 'src', 'fixture.ts'),
      'export const a = 1\n'
    )
    git(['add', '--', 'web/src/fixture.ts'])
    writeFileSync(
      join(root, 'web', 'src', 'fixture.ts'),
      'export const a = 2\n'
    )

    const result = runGate()

    expect(result.status).toBe(1)
    expect(result.stderr).toContain('同时存在未暂存改动')
    expect(result.stderr).toContain('web/src/fixture.ts')
  })

  it('leaves files outside web/src and web/scripts untouched', () => {
    setupRepo()
    writeFileSync(join(root, 'web', 'scripts', 'notes.txt'), 'plain text\n')
    git(['add', '--', 'web/scripts/notes.txt'])

    const result = runGate()

    expect(result.status).toBe(0)
    expect(git(['show', ':web/scripts/notes.txt']).stdout).toBe('plain text\n')
  })
})
