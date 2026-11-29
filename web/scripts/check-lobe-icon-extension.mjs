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
/**
 * LobeHub 图标扩展名契约门禁。
 *
 * 为什么需要独立的检查器：
 *   lobe-icon.tsx 的动态 import 模板与 webpackInclude 注释必须和「实际安装」
 *   的 @lobehub/icons 文件一致。历史上有人把 .mjs 改成 .js，并同步修改了
 *   配套测试的期望路径，导致测试仍然全绿、但所有图标在运行时降级为首字母圆点。
 *
 * 本检查器刻意不读取：
 *   - package.json 的 main / module / exports 入口（入口是 es/index.mjs，
 *     不代表每个品牌变体文件的扩展名，据入口推断正是历史误判来源）；
 *   - 任何测试文件（测试可以被同一次提交配套改写，不能作为事实源）。
 *
 * 唯一事实源是 node_modules/@lobehub/icons/es/ 下真实存在的文件。
 * 检查器同时被 CI 硬门禁步骤与本地 pre-commit 片段调用。
 */
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const HERE = dirname(fileURLToPath(import.meta.url))
export const WEB_ROOT = resolve(HERE, '..')
export const DEFAULT_SOURCE_PATH = join(WEB_ROOT, 'src/lib/lobe-icon.tsx')
export const DEFAULT_ES_ROOT = join(WEB_ROOT, 'node_modules/@lobehub/icons/es')
export const DEFAULT_LOCK_PATH = join(WEB_ROOT, 'bun.lock')

const VARIANTS = [
  'Mono',
  'Avatar',
  'Brand',
  'BrandColor',
  'Color',
  'Combine',
  'Text',
  'TextCn',
  'TextColor',
  'Simple',
  'Morden',
]
const EXTENSION_RE = /\.(mjs|js|cjs)$/

/** 从 bun.lock 读取被冻结的 @lobehub/icons 版本。 */
export function readLockedIconVersion(lockPath = DEFAULT_LOCK_PATH) {
  const text = readFileSync(lockPath, 'utf8')
  const match = text.match(
    /"@lobehub\/icons":\s*\["@lobehub\/icons@(\d+\.\d+\.\d+)/
  )
  if (!match) {
    throw new Error(`无法从 ${lockPath} 解析 @lobehub/icons 的锁定版本。`)
  }
  return match[1]
}

/** 从实际安装包读取版本（与扩展名事实源同属一个包）。 */
export function readInstalledIconVersion(esRoot = DEFAULT_ES_ROOT) {
  const manifest = join(esRoot, '..', 'package.json')
  if (!existsSync(manifest)) {
    throw new Error(`找不到已安装包的 package.json：${manifest}`)
  }
  return JSON.parse(readFileSync(manifest, 'utf8')).version
}

/**
 * 版本漂移门禁。
 *
 * 历史根因：bun.lock 冻结在 5.22.0（组件是 .js），本机 node_modules 却是
 * 5.23.1（组件是 .mjs）。两个环境各自按真实文件得出相反结论并互改源码，
 * CI 用 --frozen-lockfile 又与本机不同。只校验扩展名不足以阻止这种分歧。
 */
export function assertVersionAlignment({ lockedVersion, installedVersion }) {
  if (lockedVersion !== installedVersion) {
    throw new Error(
      `@lobehub/icons 版本漂移：bun.lock 冻结 ${lockedVersion}，` +
        `实际安装 ${installedVersion}。扩展名随版本变化（5.22.0 为 .js，5.23.1 为 .mjs），` +
        `请先更新 bun.lock 到实际版本，再据真实文件裁决扩展名。`
    )
  }
}

/**
 * 从真实安装目录发现变体文件的扩展名与所在层级。
 * 只做文件系统发现，不硬编码 .mjs —— 包升级后扩展名若合法变更，检查器自动适配。
 */
export function discoverInstalledIconContract(esRoot = DEFAULT_ES_ROOT) {
  if (!existsSync(esRoot)) {
    throw new Error(
      `图标包目录不存在：${esRoot}\n请先执行 bun install --frozen-lockfile。`
    )
  }

  const extensionCounts = new Map()
  const layoutCounts = new Map()
  const samples = []
  let brandCount = 0

  for (const entry of readdirSync(esRoot, { withFileTypes: true })) {
    if (!entry.isDirectory()) continue
    const brand = entry.name
    const brandDir = join(esRoot, brand)

    // 历史上有一次提交把路径改成 es/<Brand>/<Variant>.mjs（去掉 components），
    // 因此必须同时检查品牌根目录，并在两种布局并存时 fail-closed。
    for (const file of readdirSync(brandDir, { withFileTypes: true })) {
      if (!file.isFile()) continue
      if (!VARIANTS.some((variant) => file.name.startsWith(`${variant}.`))) {
        continue
      }
      if (!EXTENSION_RE.test(file.name)) continue
      addCount(layoutCounts, 'brand-root', 1)
      if (samples.length < 12) samples.push(`${brand}/${file.name}`)
    }

    const componentsDir = join(brandDir, 'components')
    if (!existsSync(componentsDir)) continue
    const nestedFiles = readdirSync(componentsDir, {
      withFileTypes: true,
    }).filter((file) => file.isFile() && EXTENSION_RE.test(file.name))
    if (nestedFiles.length === 0) continue

    brandCount += 1
    addCount(layoutCounts, 'components', nestedFiles.length)
    for (const file of nestedFiles) {
      const extension = file.name.slice(file.name.lastIndexOf('.'))
      addCount(extensionCounts, extension, 1)
      if (samples.length < 12) samples.push(`${brand}/components/${file.name}`)
    }
  }

  if (extensionCounts.size === 0) {
    throw new Error(
      `在 ${esRoot} 下没有发现任何品牌变体文件，无法校验图标契约。`
    )
  }
  if (extensionCounts.size > 1) {
    const detail = [...extensionCounts.entries()]
      .map(([extension, count]) => `${extension}=${count}`)
      .join(', ')
    throw new Error(
      `图标包内出现多种变体扩展名（${detail}），无法唯一裁决契约。请人工核对包版本后再放行。`
    )
  }
  if (layoutCounts.size > 1) {
    const detail = [...layoutCounts.entries()]
      .map(([layout, count]) => `${layout}=${count}`)
      .join(', ')
    throw new Error(
      `图标包内变体文件同时出现在多个层级（${detail}），无法唯一裁决路径模板。请人工核对包版本。`
    )
  }

  const [layout] = layoutCounts.keys()
  const [extension] = extensionCounts.keys()
  return {
    extension,
    layout,
    brandCount,
    fileCount: extensionCounts.get(extension),
    samples,
    esRoot,
  }
}

/** 从源码提取动态 import 模板与 webpackInclude 正则中声明的契约。 */
export function extractSourceContract(sourceText) {
  const templateMatch = sourceText.match(
    /`((?:\.\.\/){2}node_modules\/@lobehub\/icons\/es\/\$\{baseKey\}(?<middle>[^`]*)\$\{variant\}(?<ext>\.[a-z0-9]+))`/
  )
  if (!templateMatch) {
    throw new Error(
      'lobe-icon.tsx 中找不到动态图标 import 模板（../../node_modules/@lobehub/icons/es/${baseKey}/.../${variant}.<ext>）。'
    )
  }
  const template = templateMatch[1]
  const middle = templateMatch.groups?.middle ?? ''
  const importExtension = templateMatch.groups?.ext ?? ''

  const includeMatch = sourceText.match(
    /\/\*\s*webpackInclude:\s*\/([^\r\n]*?)\/\s*\*\//
  )
  if (!includeMatch) {
    throw new Error('lobe-icon.tsx 中找不到 webpackInclude 注释。')
  }
  const includeSource = includeMatch[1]
  const includeExtensionMatch = includeSource.match(/\.([a-z0-9]+)\$/)
  if (!includeExtensionMatch) {
    throw new Error(`webpackInclude 正则末尾没有扩展名：${includeSource}`)
  }

  return {
    template,
    importExtension,
    importLayout: middle.replaceAll(/^\/+|\/+$/g, ''),
    includeSource,
    includeExtension: `.${includeExtensionMatch[1]}`,
    includeLayout: includeSource.includes('components')
      ? 'components'
      : 'brand-root',
  }
}

function addCount(map, key, amount) {
  map.set(key, (map.get(key) ?? 0) + amount)
}

/**
 * 校验源码契约与实际安装文件是否一致。
 * 任一来源冲突即抛错（fail-closed），不猜测、不取交集。
 */
export function validateLobeIconContract({
  sourcePath = DEFAULT_SOURCE_PATH,
  esRoot = DEFAULT_ES_ROOT,
  sourceText,
} = {}) {
  const installed = discoverInstalledIconContract(esRoot)
  const lockedVersion = readLockedIconVersion()
  const installedVersion = readInstalledIconVersion(esRoot)
  assertVersionAlignment({ lockedVersion, installedVersion })
  const source = sourceText ?? readFileSync(sourcePath, 'utf8')
  const declared = extractSourceContract(source)

  if (declared.importExtension !== installed.extension) {
    throw new Error(
      `动态 import 扩展名错误：源码声明 ${declared.importExtension}，` +
        `实际安装的是 ${installed.extension}（${installed.fileCount} 个文件，${installed.brandCount} 个品牌）。\n` +
        `Rspack 的 webpackInclude 会跳过所有不匹配 chunk，图标将降级为首字母圆点。`
    )
  }
  if (declared.includeExtension !== installed.extension) {
    throw new Error(
      `webpackInclude 扩展名错误：注释声明 ${declared.includeExtension}，` +
        `实际安装的是 ${installed.extension}。`
    )
  }
  if (declared.importExtension !== declared.includeExtension) {
    throw new Error(
      `动态 import（${declared.importExtension}）与 webpackInclude（${declared.includeExtension}）扩展名不一致。`
    )
  }
  if (declared.importLayout !== installed.layout) {
    throw new Error(
      `变体路径层级错误：源码声明 ${declared.importLayout || 'brand-root'}，` +
        `实际安装的是 ${installed.layout}。`
    )
  }
  if (declared.includeLayout !== installed.layout) {
    throw new Error(
      `webpackInclude 路径层级错误：注释声明 ${declared.includeLayout}，` +
        `实际安装的是 ${installed.layout}。`
    )
  }

  let includeRegex
  try {
    includeRegex = new RegExp(declared.includeSource)
  } catch (error) {
    throw new Error(`webpackInclude 正则无法编译：${error.message}`)
  }

  // 逐样本验证：模板替换后必须是真实存在的文件，且 webpackInclude 必须放行。
  for (const sample of installed.samples) {
    const parts = sample.split('/')
    const brand = parts[0]
    const fileName = parts.at(-1) ?? ''
    const variant = fileName.slice(0, fileName.lastIndexOf('.'))
    const relativePath = declared.template
      .replace('${baseKey}', brand)
      .replace('${variant}', variant)
    // 模板中的 ../../ 相对 lobe-icon.tsx 所在的 src/lib，不是 web 根目录。
    const absolutePath = resolve(join(WEB_ROOT, 'src/lib'), relativePath)
    if (!existsSync(absolutePath)) {
      throw new Error(`动态 import 模板解析到不存在的真实文件：${absolutePath}`)
    }
    if (
      !includeRegex.test(join('/pkg/node_modules/@lobehub/icons/es', sample))
    ) {
      throw new Error(`webpackInclude 正则拒绝了真实文件：${sample}`)
    }
  }

  // 关键防线：若有人把扩展名写宽（例如同时接受 .js），必须拒绝。
  const wrongExtension = installed.extension === '.mjs' ? '.js' : '.mjs'
  for (const sample of installed.samples) {
    const fake = sample.slice(0, sample.lastIndexOf('.')) + wrongExtension
    if (includeRegex.test(join('/pkg/node_modules/@lobehub/icons/es', fake))) {
      throw new Error(
        `webpackInclude 正则匹配了不存在的 ${wrongExtension} 文件：${fake}`
      )
    }
  }

  return {
    extension: installed.extension,
    layout: installed.layout,
    brandCount: installed.brandCount,
    fileCount: installed.fileCount,
    samples: installed.samples,
    sourcePath,
    esRoot: installed.esRoot,
    version: installedVersion,
  }
}

export function formatReport(report) {
  return [
    'LobeHub 图标契约检查通过：',
    `  包版本     : ${report.version}（bun.lock 与实际安装一致）`,
    `  扩展名     : ${report.extension}（来自 ${report.fileCount} 个真实文件 / ${report.brandCount} 个品牌）`,
    `  变体层级   : ${report.layout}`,
    `  安装目录   : ${report.esRoot}`,
    '  事实源     : node_modules 实际文件（不读取 package.json 入口与测试断言）',
  ].join('\n')
}

if (
  process.argv[1] &&
  resolve(process.argv[1]) === fileURLToPath(import.meta.url)
) {
  try {
    console.log(formatReport(validateLobeIconContract()))
  } catch (error) {
    console.error(`✗ LobeHub 图标契约检查失败：\n${error.message}`)
    process.exit(1)
  }
}
