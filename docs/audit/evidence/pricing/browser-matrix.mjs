/*
Phase 7.3 多环境视觉检查：桌面/平板/移动端 × 亮色/暗色，整体页截图与溢出检查。
*/
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'
import { execFileSync } from 'node:child_process'
const require = createRequire('/Users/lincolnhu/uter/web/package.json')
const { chromium } = require('@playwright/test')

const DIR = path.resolve(import.meta.dirname)
const SHOT_DIR = path.join(DIR, 'screenshots')
fs.mkdirSync(SHOT_DIR, { recursive: true })
const BASE = process.argv[2] || 'http://localhost:3000'
const ROOT = path.resolve(DIR, '../../../..')
const DB = path.join(ROOT, 'one-api.db')
function cred(key) {
  try { return execFileSync('sqlite3', ['-readonly', DB, `SELECT value FROM options WHERE key='${key}';`], { encoding: 'utf8' }).trim() } catch { return '' }
}
const AUDIT_USER = process.env.AUDIT_USER || cred('AdminAccount')
const AUDIT_PASS = process.env.AUDIT_PASS || cred('AdminPassword')
const STATE_FILE = path.join(DIR, 'AUTH-STATE.json')
// 先做一次登录取得 storageState（失败则后续各组合用页内 fetch 登录兜底）
let haveState = fs.existsSync(STATE_FILE)

const browser = await chromium.launch({ headless: true })
const results = []
const viewports = [
  { name: 'desktop', width: 1440, height: 900 },
  { name: 'tablet', width: 820, height: 1180 },
  { name: 'mobile', width: 390, height: 844 },
]
const themes = ['light', 'dark']

for (const theme of themes) {
  for (const vp of viewports) {
    const ctx = await browser.newContext({
      storageState: haveState ? STATE_FILE : undefined,
      viewport: { width: vp.width, height: vp.height },
      colorScheme: theme,
      locale: 'zh-CN',
    })
    const page = await ctx.newPage()
    await page.goto(`${BASE}/pricing?channel=all`, { waitUntil: 'networkidle', timeout: 60000 })
    if (/\/sign-in/.test(page.url())) {
      await page.evaluate(async ({ u, p }) => {
        await fetch('/api/user/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, credentials: 'include', body: JSON.stringify({ username: u, password: p }) })
      }, { u: AUDIT_USER, p: AUDIT_PASS })
      await page.goto(`${BASE}/pricing?channel=all`, { waitUntil: 'networkidle', timeout: 60000 })
    }
    await page.waitForTimeout(1500)
    const info = await page.evaluate(() => ({
      cards: [...document.querySelectorAll('div')].filter((e) => typeof e.className === 'string' && e.className.includes('group/card') && e.className.includes('bg-card')).length,
      htmlTheme: document.documentElement.className,
      scrollW: document.documentElement.scrollWidth,
      clientW: document.documentElement.clientWidth,
      overflow: document.documentElement.scrollWidth > document.documentElement.clientWidth + 1,
    }))
    const file = `pricing-${theme}-${vp.name}.png`
    await page.screenshot({ path: path.join(SHOT_DIR, file), fullPage: false })
    results.push({ theme, viewport: vp.name, ...info, screenshot: file })
    console.log(`${theme}/${vp.name}: cards=${info.cards} overflow=${info.overflow} theme=${info.htmlTheme}`)
    await ctx.close()
  }
}
fs.writeFileSync(path.join(DIR, 'BROWSER-MATRIX.json'), JSON.stringify(results, null, 2))
await browser.close()
