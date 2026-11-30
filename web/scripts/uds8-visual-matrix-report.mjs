#!/usr/bin/env node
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
 * UDS8 FINAL VERIFICATION — 全矩阵视觉覆盖差异报告生成器（只读分析）。
 *
 * 职责：枚举「真实路由 × 2 主题 × 5 视口」完整矩阵，逐组合标注覆盖状态，
 * 输出机器可读 JSON。本脚本：
 *  - 只读 routeTree.gen.ts 与现有 PNG 快照，不修改任何基线；
 *  - 不自动接受差异、不放宽阈值、不把缺基线算 PASS；
 *  - 缺基线组合一律标 BLOCKED_MISSING_BASELINE，参数化/OAuth 路由标
 *    NOT_APPLICABLE 并给出理由。
 *
 * 用法（从 web/ 发起）：node scripts/uds8-visual-matrix-report.mjs
 * 输出：docs/design-system/audit/UDS8-VISUAL-COVERAGE-MATRIX.json
 */
import { execFileSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'

const WEB_ROOT = process.cwd()
const REPO_ROOT = path.resolve(WEB_ROOT, '..')
const ROUTE_TREE = path.join(WEB_ROOT, 'src/routeTree.gen.ts')
const SNAP_DIRS = [
  path.join(WEB_ROOT, 'e2e/visual/public.spec.ts-snapshots'),
  path.join(WEB_ROOT, 'e2e/visual/authed.spec.ts-snapshots'),
]
const OUT = path.join(
  REPO_ROOT,
  'docs/design-system/audit/UDS8-VISUAL-COVERAGE-MATRIX.json'
)

const VIEWPORTS = [
  { name: 'desktop', width: 1440, height: 900 },
  { name: 'laptop', width: 1280, height: 800 },
  { name: 'tablet', width: 768, height: 1024 },
  { name: 'mobile', width: 390, height: 844 },
  { name: 'small-mobile', width: 360, height: 800 },
]
const THEMES = ['light', 'dark']

// 与 e2e/visual/lib/pages.ts 的 name→path 对应；仅列已声明基线场景的 name。
const NAMED_ROUTES = [
  ['home', '/'],
  ['about', '/about'],
  ['pricing', '/pricing'],
  ['rankings', '/rankings'],
  ['docs', '/docs'],
  ['sign-in', '/sign-in'],
  ['sign-up', '/sign-up'],
  ['forgot-password', '/forgot-password'],
  ['error-404', '/404'],
  ['error-500', '/500'],
  ['privacy-policy', '/privacy-policy'],
  ['user-agreement', '/user-agreement'],
  ['recharge-agreement', '/recharge-agreement'],
  ['dashboard', '/dashboard'],
  ['keys', '/keys'],
  ['wallet', '/wallet'],
  ['models', '/models'],
  ['usage-logs', '/usage-logs'],
  ['playground', '/playground'],
  ['channels', '/channels'],
  ['profile', '/profile'],
  ['subscriptions', '/subscriptions'],
]

function extractPaths() {
  const src = fs.readFileSync(ROUTE_TREE, 'utf8')
  const re = /\bpath:\s*'([^']+)'/g
  const seen = []
  let m
  while ((m = re.exec(src)) !== null) {
    if (!seen.includes(m[1])) seen.push(m[1])
  }
  return seen
}

function classify(p) {
  if (p.includes('$')) {
    return {
      kind: 'PARAMETERIZED',
      status: 'NOT_APPLICABLE',
      reason: '参数化路由，须以确定性参数实例化后才可视觉验证',
    }
  }
  if (/oauth/i.test(p)) {
    return {
      kind: 'OAUTH_CALLBACK',
      status: 'NOT_APPLICABLE',
      reason: 'OAuth 回调是一次性跳转端点，非可截图页面',
    }
  }
  return { kind: 'STATIC', status: null, reason: null }
}

function collectBaselines() {
  const set = new Set()
  for (const dir of SNAP_DIRS) {
    if (!fs.existsSync(dir)) continue
    for (const f of fs.readdirSync(dir)) {
      if (!f.endsWith('.png')) continue
      // name-viewport-chromium-darwin.png
      set.add(f.replace(/-chromium-darwin\.png$/, ''))
    }
  }
  return set
}

function routeToNames(p) {
  const found = []
  for (const [name, rp] of NAMED_ROUTES) {
    if (p === rp || p === `${rp}/`) found.push(name)
  }
  return found
}

const paths = extractPaths()
const baselines = collectBaselines()
const combos = []
const counts = {}

for (const p of paths) {
  const cls = classify(p)
  if (cls.kind !== 'STATIC') {
    // 参数化/OAuth：按每个主题×视口登记 N/A，但合并为一条汇总避免噪音。
    combos.push({
      route: p,
      kind: cls.kind,
      status: cls.status,
      reason: cls.reason,
      combinations: [],
    })
    counts[cls.status] = (counts[cls.status] || 0) + 1
    continue
  }

  const names = routeToNames(p)
  const routeCombos = []
  for (const theme of THEMES) {
    for (const vp of VIEWPORTS) {
      let status = 'BLOCKED_MISSING_BASELINE'
      let baseline = null
      // 现有基线只覆盖 light + desktop/mobile；dark 无独立基线。
      if (
        theme === 'light' &&
        (vp.name === 'desktop' || vp.name === 'mobile')
      ) {
        for (const name of names) {
          const key = `${name}-${vp.name}`
          if (baselines.has(key)) {
            baseline = `${key}.png`
            status = 'BASELINE_PRESENT_NEEDS_RERUN'
            break
          }
        }
      }
      routeCombos.push({
        route: p,
        theme,
        viewport: vp.name,
        width: vp.width,
        height: vp.height,
        baseline,
        status,
      })
      counts[status] = (counts[status] || 0) + 1
    }
  }
  combos.push({
    route: p,
    kind: cls.kind,
    status: 'MATRIX_ENUMERATED',
    combinations: routeCombos,
  })
}

const report = {
  schema: 'UDS8-VISUAL-COVERAGE-MATRIX/1.0',
  generated_at: new Date().toISOString(),
  head: (() => {
    try {
      return execFileSync('git', ['rev-parse', 'HEAD'], {
        cwd: REPO_ROOT,
        encoding: 'utf8',
      }).trim()
    } catch {
      return 'unknown'
    }
  })(),
  dimensions: {
    themes: THEMES,
    viewports: VIEWPORTS,
    totalUniquePaths: paths.length,
    staticRoutes: paths.filter((p) => classify(p).kind === 'STATIC').length,
    parameterizedRoutes: paths.filter(
      (p) => classify(p).kind === 'PARAMETERIZED'
    ).length,
    oauthRoutes: paths.filter((p) => classify(p).kind === 'OAUTH_CALLBACK')
      .length,
  },
  theoreticalFullMatrix:
    paths.filter((p) => classify(p).kind === 'STATIC').length *
    THEMES.length *
    VIEWPORTS.length,
  baselinePngCount: baselines.size,
  statusCounts: counts,
  noFabrication:
    '缺基线组合标 BLOCKED_MISSING_BASELINE；有基线组合标 BASELINE_PRESENT_NEEDS_RERUN（表示需在当前 HEAD 重跑比对，非已通过）。本报告不含任何 PASS，不自动接受差异，不修改基线。',
  combos,
}

fs.mkdirSync(path.dirname(OUT), { recursive: true })
fs.writeFileSync(OUT, `${JSON.stringify(report, null, 2)}\n`)
console.log(`WROTE ${OUT}`)
console.log(
  `paths=${report.dimensions.totalUniquePaths} static=${report.dimensions.staticRoutes} theoretical=${report.theoreticalFullMatrix} baselines=${baselines.size}`
)
console.log('statusCounts=', JSON.stringify(counts))
