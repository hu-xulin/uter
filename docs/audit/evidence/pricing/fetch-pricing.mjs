/*
定价 API 快照抓取（只读）。通过真实 API 登录拿服务端签发的 access_token，
再以 Bearer 调用 /api/pricing，避免消耗一次性 refresh cookie。
用法：
  cd /Users/lincolnhu/uter/web
  node ../docs/audit/evidence/pricing/fetch-pricing.mjs [输出路径] [baseURL]
凭据来源：web/.env.local 的 VISUAL_TEST_EMAIL / VISUAL_TEST_PASSWORD（本机 gitignore）。
*/
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'

const require = createRequire('/Users/lincolnhu/uter/web/package.json')
const { chromium } = require('@playwright/test')

const OUT = process.argv[2] || '/tmp/pricing-snapshot.json'
const BASE = process.argv[3] || process.env.AUDIT_BASE || 'http://localhost:3001'

function loadLocalEnv() {
  const file = '/Users/lincolnhu/uter/web/.env.local'
  if (!fs.existsSync(file)) return
  for (const raw of fs.readFileSync(file, 'utf8').split('\n')) {
    const m = raw.match(/^\s*([\w.]+)\s*=\s*(.*)\s*$/)
    if (!m) continue
    let v = m[2]
    if (
      (v.startsWith('"') && v.endsWith('"')) ||
      (v.startsWith("'") && v.endsWith("'"))
    ) {
      v = v.slice(1, -1)
    }
    if (process.env[m[1]] === undefined) process.env[m[1]] = v
  }
}

loadLocalEnv()
const username = process.env.VISUAL_TEST_EMAIL ?? ''
const password = process.env.VISUAL_TEST_PASSWORD ?? '' // git-sec-allow: env-var-reference, owner=security, expires=2099-12-31
if (!username || !password) {
  console.error('缺少 VISUAL_TEST_EMAIL / VISUAL_TEST_PASSWORD')
  process.exit(2)
}

const browser = await chromium.launch({ headless: true })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
const page = await ctx.newPage()

const loginRes = await page.request.post(`${BASE}/api/user/login`, {
  data: { username, password },
})
const loginBody = await loginRes.json().catch(() => ({}))
if (!loginRes.ok() || loginBody.success !== true) {
  console.error(
    `登录失败 HTTP ${loginRes.status()}：${loginBody.message ?? '(无信息)'}`
  )
  await browser.close()
  process.exit(3)
}
const accessToken = loginBody.data?.access_token // git-sec-allow: runtime-response-field, owner=security, expires=2099-12-31
if (typeof accessToken !== 'string' || !accessToken) {
  console.error('登录成功但未拿到 access_token')
  await browser.close()
  process.exit(4)
}

const res = await page.request.get(`${BASE}/api/pricing?channel=all`, {
  headers: { Authorization: `Bearer ${accessToken}` },
})
const body = await res.text()
fs.writeFileSync(OUT, body)
console.log(JSON.stringify({ status: res.status(), bytes: body.length, out: OUT }))
await browser.close()
