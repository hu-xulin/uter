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
/**
 * pre-commit 版权头自动补齐。
 *
 * 根因：`copyright:check` 只在 CI / verify-all 下游门禁执行，新增文件在提交时
 * 没有任何拦截，导致每次都要再开一个「补版权头」提交。此脚本把防护前移到
 * 提交瞬间：只处理本次暂存、且位于 web/src 或 web/scripts 的源文件。
 *
 * 并发安全：只碰完全暂存的文件。若目标文件同时存在未暂存改动，宁可阻断提交
 * 并给出明确指引，也不自动改写并暂存别人的 WIP。
 */
import { execFileSync, spawnSync } from 'node:child_process'
import path from 'node:path'

const SOURCE_EXTENSIONS = new Set([
  '.cjs',
  '.css',
  '.js',
  '.jsx',
  '.mjs',
  '.scss',
  '.ts',
  '.tsx',
])

function git(args, options = {}) {
  return execFileSync('git', args, {
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
    ...options,
  })
}

function hasUnstagedChanges(filePath, root) {
  try {
    git(['diff', '--quiet', '--', filePath], { cwd: root })
    return false
  } catch {
    return true
  }
}

function main() {
  const root = git(['rev-parse', '--show-toplevel']).trim()
  const webDir = path.join(root, 'web')
  const fixer = path.join(webDir, 'scripts', 'add-copyright.mjs')

  const staged = git(
    ['diff', '--cached', '--name-only', '--diff-filter=ACMR'],
    { cwd: root }
  )
    .trim()
    .split('\n')
    .filter(Boolean)

  const targets = staged.filter((filePath) => {
    const normalized = filePath.split(path.sep).join('/')
    return (
      /^web\/(src|scripts)\//.test(normalized) &&
      SOURCE_EXTENSIONS.has(path.extname(filePath))
    )
  })

  if (targets.length === 0) return

  const blocked = targets.filter((filePath) =>
    hasUnstagedChanges(filePath, root)
  )
  if (blocked.length > 0) {
    console.error(
      '✗ 版权头门禁：以下文件同时存在未暂存改动，无法安全自动补头。'
    )
    console.error(
      '  请先提交或暂存这些改动，再重新提交；禁止用 --no-verify 绕过。'
    )
    for (const filePath of blocked) console.error(`  - ${filePath}`)
    process.exitCode = 1
    return
  }

  const relativePaths = targets.map((filePath) =>
    path.relative(webDir, path.join(root, filePath)).split(path.sep).join('/')
  )

  const result = spawnSync(
    process.execPath,
    [fixer, '--files', ...relativePaths],
    {
      cwd: webDir,
      encoding: 'utf8',
    }
  )
  if (result.stdout) process.stdout.write(result.stdout)
  if (result.stderr) process.stderr.write(result.stderr)
  if (result.status !== 0) {
    console.error('✗ 版权头门禁：自动补齐失败，本次提交已阻断。')
    process.exitCode = 1
    return
  }

  const changed = targets.filter((filePath) =>
    hasUnstagedChanges(filePath, root)
  )
  if (changed.length === 0) return

  git(['add', '--', ...changed], { cwd: root, stdio: 'inherit' })
  console.log(`✓ 版权头门禁：已自动补齐并暂存 ${changed.length} 个文件。`)
}

try {
  main()
} catch (error) {
  console.error('✗ 版权头门禁执行失败：', error)
  process.exitCode = 1
}
