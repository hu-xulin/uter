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
 * 把本地门禁片段插入 `.git/hooks/pre-commit`。
 *
 * ## 为什么是「插入」而不是设置 `core.hooksPath`
 *
 * 仓库已有身份守卫钩子（pre-commit / pre-push），由 git 的 `init.templateDir`
 * 下发，用来拒绝已退役的「yunhoon」身份。一旦设置 `core.hooksPath`，git 就
 * 只认那个目录，pre-push 会被整体忽略，等于静默拆掉一层身份防护。
 *
 * ## 为什么必须插在身份守卫之前
 *
 * 身份守卫里 `case "$origin" in … *) exit 0 ;; esac` 会**结束整个钩子**。
 * 排在它之后的门禁片段是永远执行不到的死代码（第一版设计令牌门禁踩过此坑：
 * 看着装上了，实际从不生效）。插入点固定在 `set -u` 之后。
 *
 * ## 幂等与更新
 *
 * 每个片段带独立 `# >>> … >>>` / `# <<< … <<<` 标记：
 *   - 标记不存在 -> 插入；
 *   - 内容一致 -> 跳过；
 *   - 内容过期 -> 就地替换（否则已安装钩子永远拿不到门禁修复）。
 *
 * `bun install` 的 prepare 每次都会调用本脚本，重复运行安全。
 */
import { execFileSync } from 'node:child_process'
import { chmodSync, existsSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

/** 门禁片段（随仓库提交，保证团队拿到同一份逻辑）。 */
const GATES = [
  {
    name: '设计令牌门禁',
    marker: '# >>> uter design-token gate >>>',
    snippet: fileURLToPath(
      new URL('./hooks/design-token-gate.sh', import.meta.url)
    ),
  },
  {
    name: 'LobeHub 图标扩展名门禁',
    marker: '# >>> uter lobe-icon gate >>>',
    snippet: fileURLToPath(
      new URL('./hooks/lobe-icon-gate.sh', import.meta.url)
    ),
  },
  {
    name: '版权头门禁',
    marker: '# >>> uter copyright gate >>>',
    snippet: fileURLToPath(
      new URL('./hooks/copyright-gate.sh', import.meta.url)
    ),
  },
]

function endMarkerOf(marker) {
  // 必须全局替换：标记首尾都有 >>>，只换首个会得到 <<< … >>> 而非 <<< … <<<。
  return marker.split('>>>').join('<<<')
}

function gitRoot() {
  try {
    return execFileSync('git', ['rev-parse', '--show-toplevel'], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    }).trim()
  } catch {
    return null
  }
}

function insertionPoint(lines) {
  const setU = lines.findIndex((line) => line.trim() === 'set -u')
  if (setU >= 0) return setU + 1
  const shebang = lines.findIndex((line) => line.trim().startsWith('#!'))
  return shebang >= 0 ? shebang + 1 : 0
}

const root = gitRoot()
if (!root) {
  console.log('· 非 Git 仓库，跳过本地门禁安装（CI 门禁仍然生效）。')
  process.exit(0)
}

function configuredHooksPath() {
  try {
    return execFileSync('git', ['config', '--get', 'core.hooksPath'], {
      cwd: root,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    }).trim()
  } catch {
    return null
  }
}

const hooksPath = configuredHooksPath()
if (!hooksPath) {
  execFileSync('git', ['config', 'core.hooksPath', '.githooks'], {
    cwd: root,
    stdio: 'ignore',
  })
  console.log('✓ 已启用仓库托管 hooksPath=.githooks。')
} else if (hooksPath !== '.githooks') {
  console.log(
    `· 保留已有 core.hooksPath=${hooksPath}，未覆盖本地配置；请确认该目录已接入仓库安全钩子。`
  )
}

const hookPath = join(root, '.git', 'hooks', 'pre-commit')
const gates = GATES.map((gate) => ({
  ...gate,
  endMarker: endMarkerOf(gate.marker),
  content: readFileSync(gate.snippet, 'utf8').trimEnd(),
}))

if (!existsSync(hookPath)) {
  writeFileSync(
    hookPath,
    `#!/bin/sh\n${gates.map((gate) => gate.content).join('\n')}\n`
  )
  chmodSync(hookPath, 0o755)
  console.log(`✓ 新建 pre-commit，写入 ${gates.length} 个门禁片段。`)
  process.exit(0)
}

let hook = readFileSync(hookPath, 'utf8')

for (const gate of gates) {
  const hasStart = hook.includes(gate.marker)
  const hasEnd = hook.includes(gate.endMarker)

  if (hasStart !== hasEnd) {
    console.error(
      `✗ ${gate.name}标记不完整（仅有起始或结束标记），已中止安装以免破坏钩子：${hookPath}`
    )
    process.exit(1)
  }

  if (hasStart) {
    const start = hook.indexOf(gate.marker)
    const end = hook.indexOf(gate.endMarker, start) + gate.endMarker.length
    if (hook.slice(start, end) === gate.content) {
      console.log(`· ${gate.name}已是最新。`)
    } else {
      hook = hook.slice(0, start) + gate.content + hook.slice(end)
      console.log(`✓ ${gate.name}已更新到仓库版本。`)
    }
    continue
  }

  const lines = hook.split('\n')
  lines.splice(insertionPoint(lines), 0, ...gate.content.split('\n'), '')
  hook = lines.join('\n')
  console.log(`✓ ${gate.name}已插入 pre-commit（身份守卫保留在后）。`)
}

writeFileSync(hookPath, hook)
chmodSync(hookPath, 0o755)
