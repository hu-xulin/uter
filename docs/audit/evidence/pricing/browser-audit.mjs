/*
定价页逐卡片真实浏览器审计脚本（只读，不修改业务数据）。
用法：
  cd /Users/lincolnhu/uter/web
  node ../docs/audit/evidence/pricing/browser-audit.mjs [stateFile] [baseURL]

产物：
  docs/audit/evidence/pricing/BROWSER-CARDS.json      逐卡片 DOM 取证
  docs/audit/evidence/pricing/BROWSER-REPORT.json     汇总（错误/溢出/Logo/分页）
  docs/audit/evidence/pricing/cards/<safe-name>.png   逐卡片截图
*/
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'
import { execFileSync } from 'node:child_process'

// 从 web/node_modules 解析 playwright（本脚本位于 docs/audit 下，ESM 默认解析不到）
const require = createRequire('/Users/lincolnhu/uter/web/package.json')
const { chromium } = require('@playwright/test')

const ROOT = path.resolve(import.meta.dirname, '../../../..')
const OUT = path.join(ROOT, 'docs/audit/evidence/pricing')
const CARDS_DIR = path.join(OUT, 'cards')
const STATE = process.argv[2] && process.argv[2] !== '-' ? process.argv[2] : ''
const BASE = process.argv[3] || 'http://localhost:3000'
const DB = path.join(ROOT, 'one-api.db')

// 凭据只从服务端 option 读取，仅内存使用，不落盘、不回显
function serverCredential(key) {
  try {
    return execFileSync('sqlite3', ['-readonly', DB, `SELECT value FROM options WHERE key='${key}';`], { encoding: 'utf8' }).trim()
  } catch { return '' }
}
const AUDIT_USER = process.env.AUDIT_USER || serverCredential('AdminAccount')
const AUDIT_PASS = process.env.AUDIT_PASS || serverCredential('AdminPassword')

fs.mkdirSync(CARDS_DIR, { recursive: true })

function safeName(name) {
  return String(name).replace(/[^a-zA-Z0-9._-]+/g, '_').slice(0, 120)
}

const browser = await chromium.launch({ headless: true })
const context = await browser.newContext({
  storageState: fs.existsSync(STATE) ? STATE : undefined,
  viewport: { width: 1440, height: 900 },
  deviceScaleFactor: 1,
  timezoneId: 'Asia/Shanghai',
  locale: 'zh-CN',
  colorScheme: 'light',
})
const page = await context.newPage()

// 从环境变量注入凭据到页面上下文（仅内存，不落盘、不回显）
await page.addInitScript(({ u, p }) => {
  window.__AUDIT_USER__ = u
  window.__AUDIT_PASS__ = p
}, { u: AUDIT_USER, p: AUDIT_PASS })

const consoleErrors = []
const pageErrors = []
const failedRequests = []
page.on('console', (m) => {
  if (m.type() === 'error') consoleErrors.push(m.text())
})
page.on('pageerror', (e) => pageErrors.push(String(e)))
page.on('requestfailed', (r) => {
  failedRequests.push({ url: r.url(), error: r.failure()?.errorText })
})

await page.goto(`${BASE}/pricing?channel=all`, { waitUntil: 'networkidle', timeout: 60000 })
await page.waitForTimeout(1000)

// 若被重定向到登录页，在页面上下文内 fetch 登录（同域自动种 cookie），再回到 /pricing
if (/\/sign-in/.test(page.url())) {
  const loginResult = await page.evaluate(async () => {
    // 凭据从服务端 option 读取后由调用方通过环境变量注入，不落盘、不回显
    const payload = {
      username: window.__AUDIT_USER__,
      password: window.__AUDIT_PASS__,
    }
    const r = await fetch('/api/user/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include',
      body: JSON.stringify(payload),
    })
    return { status: r.status, ok: (await r.json()).success }
  }).catch((e) => ({ status: -1, ok: false, error: String(e) }))
  console.log('登录结果：', JSON.stringify(loginResult))
  await page.goto(`${BASE}/pricing?channel=all`, { waitUntil: 'networkidle', timeout: 60000 })
  await page.waitForTimeout(1500)
}
// 保存当前登录态供 matrix 等后续脚本复用（凭据不落盘，仅 cookie）
await context.storageState({ path: path.join(OUT, 'AUTH-STATE.json') })

// 确认已登录：页面应显示“总计 N 个”而不是登录表单
const pageText = await page.evaluate(() => document.body.innerText)
if (/输入您的用户名|密码/.test(pageText) && !/总计/.test(pageText)) {
  console.error('登录态失效：定价页未渲染模型列表')
  await browser.close()
  process.exit(2)
}

// 抓取定价页 API 原始快照（浏览器上下文内，复用登录态），落盘到证据目录
const apiSnapshot = await page.evaluate(async () => {
  const r = await fetch('/api/pricing', { credentials: 'include' })
  if (!r.ok) return null
  return r.json()
})
if (apiSnapshot) {
  fs.writeFileSync(path.join(OUT, 'API-SNAPSHOT.json'), JSON.stringify(apiSnapshot))
  console.log('API 快照已保存：', apiSnapshot.data?.length, '个模型，', (apiSnapshot.official_prices && Object.keys(apiSnapshot.official_prices).length) || 0, '个官方价')
} else {
  console.error('警告：无法抓取 API 快照')
}

// 计算总页数
const pageInfo = await page.evaluate(() => {
  const txt = document.body.innerText
  const m = txt.match(/Page\s+(\d+)\s+of\s+(\d+)/) || txt.match(/第\s*(\d+)\s*页\s*[，,]\s*共\s*(\d+)\s*页/)
  const total = Number(txt.match(/总计\s*(\d+)\s*个/)?.[1] || 0)
  const cardCount = [...document.querySelectorAll('div')].filter(
    (e) => typeof e.className === 'string' && e.className.includes('group/card') && e.className.includes('bg-card')
  ).length
  return {
    current: m ? Number(m[1]) : 1,
    totalPages: m ? Number(m[2]) : Math.max(1, Math.ceil(total / 20)),
    totalModels: total,
    domCardCount: cardCount,
    pageTextSample: txt.slice(-300),
  }
})
console.log('页面诊断：', JSON.stringify({ totalModels: pageInfo.totalModels, domCardCount: pageInfo.domCardCount, totalPages: pageInfo.totalPages }))

const allCards = []
let duplicated = 0
const seen = new Set()

async function extractPage(pageNum) {
  return await page.evaluate(() => {
    const cards = [...document.querySelectorAll('div')].filter(
      (e) => typeof e.className === 'string' && e.className.includes('group/card') && e.className.includes('bg-card')
    )
    cards.forEach((c, i) => c.setAttribute('data-audit-card', String(i)))
    return cards.map((card) => {
      const h3 = card.querySelector('h3')
      const nameNode = h3 || card.querySelector('[title]')
      // 模型名 = h3 文本去掉尾随折扣角标（角标在独立 span 里，读取时排除）
      let name = ''
      if (h3) {
        const clone = h3.cloneNode(true)
        clone.querySelectorAll('span, [class*=discount], [data-discount]').forEach((n) => n.remove())
        name = (clone.textContent || '').trim()
      }
      const headerTile = card.querySelector('div[aria-hidden]')
      const svg = headerTile?.querySelector('svg')
      const initialSpan = headerTile?.querySelector('span')
      const vendorP = card.querySelector('p[title]')
      // 折扣角标：h3 内的 span
      const discountSpans = h3 ? [...h3.querySelectorAll('span')].map((s) => s.innerText.trim()).filter(Boolean) : []
      // 完整卡片文本（含“优特/官方”价格行），用于独立价格核验
      const fullText = (card.innerText || '').replace(/\n/g, '|')
      const rect = card.getBoundingClientRect()
      return {
        name,
        h3Text: h3?.innerText || '',
        vendor: vendorP?.getAttribute('title') || vendorP?.innerText || '',
        logoSvg: !!svg,
        logoInitial: initialSpan?.innerText?.trim() || '',
        logoSvgSize: svg ? { w: svg.getBoundingClientRect().width, h: svg.getBoundingClientRect().height } : null,
        discountSpans,
        fullText,
        rect: { w: Math.round(rect.width), h: Math.round(rect.height) },
      }
    })
  })
}

for (let p = 1; p <= pageInfo.totalPages; p++) {
  if (p > 1) {
    const nextBtn = page.locator('button', { hasText: /下一页|Next page/ })
    await nextBtn.click()
    await page.waitForTimeout(400)
  }
  const cards = await extractPage(p)
  for (let i = 0; i < cards.length; i++) {
    const c = cards[i]
    const key = c.name || `${p}-${i}`
    if (seen.has(key)) duplicated++
    seen.add(key)
    c.page = p
    c.index = i
    // 截图单卡片
    try {
      const target = page.locator('[data-audit-card="' + i + '"]')
      await target.screenshot({ path: path.join(CARDS_DIR, `${String(p).padStart(2, '0')}-${String(i).padStart(2, '0')}-${safeName(c.name)}.png`) })
      c.screenshot = `${String(p).padStart(2, '0')}-${String(i).padStart(2, '0')}-${safeName(c.name)}.png`
    } catch (e) {
      c.screenshotError = String(e)
    }
    allCards.push(c)
  }
  process.stdout.write(`第 ${p}/${pageInfo.totalPages} 页：${cards.length} 张卡片\n`)
}

// 横向溢出检查（桌面）
const overflow = await page.evaluate(() => ({
  scrollWidth: document.documentElement.scrollWidth,
  clientWidth: document.documentElement.clientWidth,
  overflow: document.documentElement.scrollWidth > document.documentElement.clientWidth + 1,
}))

const report = {
  audit_time: new Date().toISOString(),
  base_url: BASE,
  page_info: pageInfo,
  collected_cards: allCards.length,
  unique_names: seen.size,
  duplicated_names: duplicated,
  overflow,
  console_errors: consoleErrors,
  page_errors: pageErrors,
  failed_requests: failedRequests,
}

fs.writeFileSync(path.join(OUT, 'BROWSER-CARDS.json'), JSON.stringify(allCards, null, 2))
fs.writeFileSync(path.join(OUT, 'BROWSER-REPORT.json'), JSON.stringify(report, null, 2))
console.log('审计完成：', JSON.stringify({ collected: allCards.length, unique: seen.size, pages: pageInfo.totalPages, consoleErrors: consoleErrors.length, pageErrors: pageErrors.length, failed: failedRequests.length, overflow: overflow.overflow }))

await browser.close()
