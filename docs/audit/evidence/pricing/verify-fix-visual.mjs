/*
修复后视觉验证（免登录）：拦截 /api/pricing 注入本次审计抓取的真实 API 快照，
让新前端代码（含 Alibaba logo 兜底）渲染，逐卡片取证首字母是否消失。
数据源 API-SNAPSHOT.json 是本次真实抓取，不是伪造价格。
*/
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'
const require = createRequire('/Users/lincolnhu/uter/web/package.json')
const { chromium } = require('@playwright/test')

const DIR = path.resolve(import.meta.dirname)
const BASE = process.argv[2] || 'http://localhost:3001'
const api = JSON.parse(fs.readFileSync(path.join(DIR, 'API-SNAPSHOT.json'), 'utf8'))

const browser = await chromium.launch({ headless: true })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, locale: 'zh-CN', colorScheme: 'light' })
const page = await ctx.newPage()

// 用真实快照响应 /api/pricing 与 /api/pricing/descriptions
await page.route('**/api/pricing', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(api) }))
await page.route('**/api/pricing/descriptions', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ success: true, data: {} }) }))
// status 提供 price / usd_exchange_rate 等（取默认，不影响 Logo）
await page.route('**/api/status', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ success: true, data: { price: 6.87, usd_exchange_rate: 6.67, enable_drawing: true, setup: true } }) }))

await page.goto(`${BASE}/pricing?channel=all`, { waitUntil: 'networkidle', timeout: 60000 })
await page.waitForTimeout(2000)

const result = await page.evaluate(() => {
  const cards = [...document.querySelectorAll('div')].filter(
    (e) => typeof e.className === 'string' && e.className.includes('group/card') && e.className.includes('bg-card')
  )
  return cards.map((card) => {
    const h3 = card.querySelector('h3')
    const tile = card.querySelector('div[aria-hidden]')
    const svg = tile?.querySelector('svg')
    const initial = tile?.querySelector('span')?.innerText?.trim()
    let name = ''
    if (h3) { const c = h3.cloneNode(true); c.querySelectorAll('span').forEach((n) => n.remove()); name = (c.textContent || '').trim() }
    return { name, hasSvg: !!svg, initial: initial || '', svgTag: svg?.outerHTML?.slice(0, 120) || '' }
  })
})

// 遍历所有 18 页
const all = [...result]
for (let p = 2; p <= 18; p++) {
  const nextBtn = page.getByRole('button', { name: /next page|下一页/i })
  await nextBtn.first().click({ timeout: 10000 })
  await page.waitForTimeout(500)
  const pageCards = await page.evaluate(() => {
    const cards = [...document.querySelectorAll('div')].filter(
      (e) => typeof e.className === 'string' && e.className.includes('group/card') && e.className.includes('bg-card')
    )
    return cards.map((card) => {
      const h3 = card.querySelector('h3'); const tile = card.querySelector('div[aria-hidden]')
      const svg = tile?.querySelector('svg'); const initial = tile?.querySelector('span')?.innerText?.trim()
      let name = ''
      if (h3) { const c = h3.cloneNode(true); c.querySelectorAll('span').forEach((n) => n.remove()); name = (c.textContent || '').trim() }
      return { name, hasSvg: !!svg, initial: initial || '', svgTag: svg?.outerHTML?.slice(0, 120) || '' }
    })
  })
  all.push(...pageCards)
}

const initialFallback = all.filter((c) => c.initial && !c.hasSvg)
const summary = {
  base_url: BASE,
  total_cards: all.length,
  unique_names: new Set(all.map((c) => c.name)).size,
  logo_with_svg: all.filter((c) => c.hasSvg).length,
  logo_initial_fallback: initialFallback.length,
  remaining_initial_models: initialFallback.map((c) => c.name),
}
fs.writeFileSync(path.join(DIR, 'FIX-VERIFY-VISUAL.json'), JSON.stringify({ summary, cards: all }, null, 2))
console.log(JSON.stringify(summary, null, 2))
await browser.close()
process.exit(initialFallback.length > 0 ? 1 : 0)
