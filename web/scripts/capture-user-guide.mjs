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
import fs from 'node:fs'
import path from 'node:path'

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
 * 用户指南截图采集（Playwright）。
 *
 * 覆盖 web/src/docs-content/user-guide 引用的全部截图位：
 * 16 章 × 50 个视图 × {zh,en} × {light,dark} = 200 张，输出 1600×900 PNG，
 * 再由 scripts/docs-screenshots/to_webp.py 转成
 * web/public/user-guide/<locale>/<slug>/<theme>/*.webp。
 *
 * 账号：脚本用 USERGUIDE_TEST_USER / USERGUIDE_TEST_PASSWORD（默认 Test），
 * 必须是**未绑定邮箱**的演示账号；演示数据由 seed_userguide_demo_data.py 生成。
 *
 * 用法：
 *   node scripts/docs-screenshots/capture_user_guide.mjs --locales zh,en --themes light,dark
 *   node scripts/docs-screenshots/capture_user_guide.mjs --slugs keys,wallet --locales zh
 */
import { chromium } from 'playwright'

const BASE = process.env.USERGUIDE_BASE_URL ?? 'http://127.0.0.1:3000'
const USER = process.env.USERGUIDE_TEST_USER ?? 'Test'
const PASS = process.env.USERGUIDE_TEST_PASSWORD ?? ''
const OUT = process.env.USERGUIDE_OUT ?? '/tmp/userguide-shots'

const argv = process.argv.slice(2)
function arg(name, fallback) {
  const i = argv.indexOf('--' + name)
  return i >= 0 && argv[i + 1] ? argv[i + 1] : fallback
}
const LOCALES = arg('locales', 'zh,en').split(',')
const THEMES = arg('themes', 'light,dark').split(',')
const ONLY = arg('slugs', '') ? new Set(arg('slugs', '').split(',')) : null

if (!PASS) {
  console.error('缺少 USERGUIDE_TEST_PASSWORD')
  process.exit(2)
}

/* ------------------------------------------------------------------ 工具 */

async function settle(page, ms = 900) {
  await page.waitForTimeout(ms)
  await page.evaluate(() => document.fonts?.ready)
}

/** 主内容滚动容器（布局里唯一 overflow-auto 的可滚动区）。 */
async function scrollToTop(page) {
  await page.evaluate(() => {
    for (const el of document.querySelectorAll('*')) {
      const s = getComputedStyle(el)
      if (
        /(auto|scroll)/.test(s.overflowY) &&
        el.scrollHeight > el.clientHeight + 40 &&
        el.clientHeight > 300
      ) {
        el.scrollTop = 0
      }
    }
    window.scrollTo(0, 0)
  })
}

/** 把匹配文本的区块滚到视口顶部（留出 sticky header 空间）。 */
async function scrollToText(page, text, offset = 12) {
  await page.evaluate(
    ({ t, o }) => {
      const all = [
        ...document.querySelectorAll('h1,h2,h3,h4,section,div,span,p'),
      ]
        .filter(
          (e) =>
            (e.textContent || '').trim().startsWith(t) && e.children.length < 14
        )
        .sort(
          (a, b) => (a.textContent || '').length - (b.textContent || '').length
        )
      const el = all[0]
      if (!el) return
      let scroller = el.parentElement
      while (scroller) {
        const s = getComputedStyle(scroller)
        if (
          /(auto|scroll)/.test(s.overflowY) &&
          scroller.scrollHeight > scroller.clientHeight + 40
        ) {
          break
        }
        scroller = scroller.parentElement
      }
      if (!scroller) {
        el.scrollIntoView({ block: 'start' })
        return
      }
      const delta =
        el.getBoundingClientRect().top - scroller.getBoundingClientRect().top
      scroller.scrollTop += delta - o
    },
    { t: text, o: offset }
  )
  await page.waitForTimeout(600)
}

async function scrollToBottom(page) {
  await page.evaluate(() => {
    for (const el of document.querySelectorAll('*')) {
      const s = getComputedStyle(el)
      if (
        /(auto|scroll)/.test(s.overflowY) &&
        el.scrollHeight > el.clientHeight + 40 &&
        el.clientHeight > 300
      ) {
        el.scrollTop = el.scrollHeight
      }
    }
  })
  await page.waitForTimeout(600)
}

const shotDir = (locale, theme, slug) => path.join(OUT, locale, theme, slug)
async function shot(page, locale, theme, slug, file) {
  const dir = shotDir(locale, theme, slug)
  fs.mkdirSync(dir, { recursive: true })
  await page.screenshot({
    path: path.join(dir, `${file}.png`),
    animations: 'disabled',
    caret: 'hide',
  })
}

const click = async (page, re, opts = {}) => {
  const loc = page
    .getByRole('button', { name: re })
    .filter({ visible: true })
    .first()
  await loc.click({ timeout: 15000, ...opts })
}
const clickTab = async (page, re) => {
  await page
    .locator('[role="tab"]')
    .filter({ hasText: re })
    .filter({ visible: true })
    .first()
    .click({ timeout: 15000 })
}

/** 登录页：勾选「我已阅读并同意用户协议」。 */
async function agreeTerms(page) {
  const box = page.locator('[role="checkbox"], input[type="checkbox"]').first()
  if (await box.count()) {
    await box.click({ force: true }).catch(() => {})
  } else {
    const label = page
      .getByText(/我已阅读并同意|I have read and agree/i)
      .first()
    if (await label.count()) await label.click({ force: true }).catch(() => {})
  }
  await settle(page, 400)
}

/** 概览页：展开顶部「设置引导」卡片（已完成接入的账号默认收起）。 */
async function expandSetupGuide(page) {
  const trigger = page
    .getByRole('button', { name: /设置引导|Setup guide/i })
    .first()
  if (await trigger.count()) {
    const expanded = await trigger.getAttribute('aria-expanded')
    if (expanded !== 'true') await trigger.click().catch(() => {})
    await settle(page, 900)
  }
}

/** 点击表格行内的操作（详情列的「查看」/「详情」），避开工具栏同名按钮。 */
async function clickRowAction(page, label) {
  const clicked = await page.evaluate((text) => {
    const tb = document.querySelector('tbody')
    if (!tb) return false
    const nodes = [...tb.querySelectorAll('*')].filter(
      (n) => n.children.length === 0 && (n.textContent || '').trim() === text
    )
    const target = nodes[0]
    if (!target) return false
    const clickable = target.closest('button,a,[role="button"]') || target
    clickable.click()
    return true
  }, label)
  if (!clicked) throw new Error(`行内操作未找到: ${label}`)
  await settle(page, 1600)
}

/** 游乐场示例提示词，按当前 context 的语言取一条（与既有截图保持一致）。 */
async function playgroundSamplePrompt(page) {
  const lang = await page.evaluate(
    () => localStorage.getItem('i18nextLng') || 'zhCN'
  )
  return lang.startsWith('en')
    ? 'Please analyze the trend in this sales data and summarize the key conclusions.'
    : '请分析这份销售数据的变化趋势，并给出关键结论。'
}

/* -------------------------------------------------------------- 视图定义 */
/**
 * anon: 需要未登录上下文（登录页截图）
 * prep(page, ctx): 导航与交互
 */
const VIEWS = [
  // ---- 登录 ----
  {
    slug: 'auth',
    file: '02-email-code',
    anon: true,
    async prep(page) {
      await page.goto(BASE + '/sign-in', { waitUntil: 'domcontentloaded' })
      await settle(page, 2200)
      await click(page, /邮箱验证码|email code/i)
      await settle(page, 1200)
    },
  },
  {
    slug: 'auth',
    file: '03-github',
    anon: true,
    async prep(page) {
      await page.goto(BASE + '/sign-in', { waitUntil: 'domcontentloaded' })
      await settle(page, 2200)
      await agreeTerms(page)
      const btn = page.getByRole('button', { name: /GitHub/i }).first()
      await btn.hover().catch(() => {})
      await btn.focus().catch(() => {})
      await settle(page, 700)
    },
  },
  {
    slug: 'auth',
    file: '04-discord',
    anon: true,
    async prep(page) {
      await page.goto(BASE + '/sign-in', { waitUntil: 'domcontentloaded' })
      await settle(page, 2200)
      await agreeTerms(page)
      const btn = page.getByRole('button', { name: /Discord/i }).first()
      await btn.hover().catch(() => {})
      await btn.focus().catch(() => {})
      await settle(page, 700)
    },
  },

  // ---- 游乐场 ----
  // 空态 → 填写提示词 → 展开模型/渠道选择 → 展开参数设置。
  {
    slug: 'playground',
    file: '01-playground',
    async prep(page) {
      await page.goto(BASE + '/playground', { waitUntil: 'domcontentloaded' })
      await settle(page, 3000)
      await scrollToTop(page)
    },
  },
  {
    slug: 'playground',
    file: '02-prompts',
    async prep(page) {
      await page.goto(BASE + '/playground', { waitUntil: 'domcontentloaded' })
      await settle(page, 3000)
      const textarea = page.locator('textarea').first()
      await textarea.click()
      await textarea.fill(await playgroundSamplePrompt(page))
      await settle(page, 700)
    },
  },
  {
    slug: 'playground',
    file: '03-model',
    async prep(page) {
      await page.goto(BASE + '/playground', { waitUntil: 'domcontentloaded' })
      await settle(page, 3200)
      // 模型 + 渠道合一的触发按钮（role=combobox）。
      await page
        .getByRole('combobox')
        .filter({ visible: true })
        .first()
        .click({ timeout: 15000 })
      await settle(page, 1200)
    },
  },
  {
    slug: 'playground',
    file: '04-parameters',
    async prep(page) {
      await page.goto(BASE + '/playground', { waitUntil: 'domcontentloaded' })
      await settle(page, 3200)
      // 参数按钮无 aria-label，靠 lucide 图标定位（滑块图标）。
      await page
        .locator('svg.lucide-sliders-horizontal')
        .first()
        .click({ timeout: 15000 })
      await settle(page, 1200)
    },
  },

  // ---- 概览 ----
  {
    slug: 'overview',
    file: '00-setup-guide',
    async prep(page) {
      await page.goto(BASE + '/dashboard/overview', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await scrollToTop(page)
      await expandSetupGuide(page)
    },
  },
  {
    slug: 'overview',
    file: '01-glance',
    async prep(page) {
      await page.goto(BASE + '/dashboard/overview', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await scrollToText(page, '用量概览')
    },
  },
  {
    slug: 'overview',
    file: '02-api-info',
    async prep(page) {
      await page.goto(BASE + '/dashboard/overview', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await scrollToText(page, 'API 信息')
    },
  },
  {
    slug: 'overview',
    file: '03-faq',
    async prep(page) {
      await page.goto(BASE + '/dashboard/overview', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await scrollToText(page, '常见问题')
      const q = page.getByRole('button', { name: /支持哪些模型/ }).first()
      if (await q.count()) await q.click().catch(() => {})
      await settle(page, 800)
    },
  },
  {
    slug: 'overview',
    file: '04-uptime',
    async prep(page) {
      await page.goto(BASE + '/dashboard/overview', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await scrollToText(page, '运行时间')
    },
  },

  // ---- 数据看板 ----
  {
    slug: 'dashboard',
    file: '01-analytics',
    async prep(page) {
      await page.goto(BASE + '/dashboard/models', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 3000)
      await scrollToTop(page)
    },
  },
  {
    slug: 'dashboard',
    file: '02-charts',
    async prep(page) {
      await page.goto(BASE + '/dashboard/models', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 3000)
      await click(page, /调用趋势|Call trend/i)
      await settle(page, 1400)
      await page.evaluate(() => {
        for (const el of document.querySelectorAll('*')) {
          const s = getComputedStyle(el)
          if (
            /(auto|scroll)/.test(s.overflowY) &&
            el.scrollHeight > el.clientHeight + 40 &&
            el.clientHeight > 300
          ) {
            el.scrollTop = el.scrollHeight
          }
        }
      })
      await settle(page, 1200)
    },
  },
  {
    slug: 'dashboard',
    file: '03-flow',
    async prep(page) {
      await page.goto(BASE + '/dashboard/models', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 3000)
      await clickTab(page, /分流|Flow|Traffic/i)
      await settle(page, 1600)
    },
  },

  // ---- API 密钥 ----
  {
    slug: 'api-keys',
    file: '01-keys',
    async prep(page) {
      await page.goto(BASE + '/keys', { waitUntil: 'domcontentloaded' })
      await settle(page, 2400)
    },
  },
  {
    slug: 'api-keys',
    file: '02-create',
    async prep(page) {
      await page.goto(BASE + '/keys', { waitUntil: 'domcontentloaded' })
      await settle(page, 2400)
      await click(page, /创建 API 密钥|Create API/i)
      await settle(page, 1000)
      const nameInput = page.getByPlaceholder(/输入名称|name/i).first()
      if (await nameInput.count()) await nameInput.fill('Web 应用')
      const dlg = page.locator('[role="dialog"]')
      await dlg
        .getByRole('combobox')
        .first()
        .click()
        .catch(() => {})
      await settle(page, 600)
      await page
        .getByRole('option', { name: /Router|路由/i })
        .first()
        .click()
        .catch(() => {})
      await settle(page, 400)
      const sw = dlg.getByRole('switch').first()
      if (
        (await sw.count()) &&
        (await sw.getAttribute('aria-checked')) === 'true'
      ) {
        await sw.click().catch(() => {})
      }
      await settle(page, 300)
      const quotaInput = dlg
        .getByPlaceholder(/输入 USD 额度|USD quota/i)
        .first()
      if (await quotaInput.count()) await quotaInput.fill('0.5')
      await settle(page, 500)
    },
  },
  {
    slug: 'api-keys',
    file: '03-addresses',
    async prep(page) {
      await page.goto(BASE + '/keys', { waitUntil: 'domcontentloaded' })
      await settle(page, 2400)
      await click(page, /API 地址|API address/i)
      await settle(page, 1200)
    },
  },

  // ---- 使用日志 ----
  {
    slug: 'usage-logs',
    file: '01-logs',
    async prep(page) {
      await page.goto(BASE + '/usage-logs/common', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
    },
  },
  {
    slug: 'usage-logs',
    file: '02-filters',
    async prep(page) {
      await page.goto(BASE + '/usage-logs/common', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await click(page, /^展开$|^Expand$/i)
      await settle(page, 900)
    },
  },
  {
    slug: 'usage-logs',
    file: '03-details',
    async prep(page) {
      await page.goto(BASE + '/usage-logs/common', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await page.locator('tbody button[title]').first().click()
      await settle(page, 1600)
    },
  },
  {
    slug: 'usage-logs',
    file: '04-export',
    async prep(page) {
      await page.goto(BASE + '/usage-logs/common', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await click(page, /^导出$|^Export$/i)
      await settle(page, 1200)
    },
  },

  // ---- 审计日志 ----
  {
    slug: 'audit-logs',
    file: '01-logs',
    async prep(page) {
      await page.goto(BASE + '/usage-logs/audit', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
    },
  },
  {
    slug: 'audit-logs',
    file: '02-filters',
    async prep(page) {
      await page.goto(BASE + '/usage-logs/audit', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await click(page, /^展开$|^Expand$/i)
      await settle(page, 900)
    },
  },
  {
    slug: 'audit-logs',
    file: '03-details',
    async prep(page) {
      await page.goto(BASE + '/usage-logs/audit', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await page
        .getByRole('button', { name: /^详情$|^Details$/i })
        .filter({ visible: true })
        .first()
        .click()
      await settle(page, 1400)
    },
  },

  // ---- 任务日志 ----
  {
    slug: 'task-logs',
    file: '01-tasks',
    async prep(page) {
      await page.goto(BASE + '/usage-logs/task', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
    },
  },
  {
    slug: 'task-logs',
    file: '02-details',
    async prep(page) {
      await page.goto(BASE + '/usage-logs/task', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      const view = page
        .getByRole('button', { name: /查看详情|View details/i })
        .filter({ visible: true })
        .first()
      if (await view.count()) await view.click().catch(() => {})
      await settle(page, 1400)
    },
  },
  {
    slug: 'task-logs',
    file: '03-drawing',
    async prep(page) {
      await page.goto(BASE + '/usage-logs/task', {
        waitUntil: 'domcontentloaded',
      })
      await settle(page, 2600)
      await clickTab(page, /绘图日志|Drawing/i)
      await settle(page, 1500)
    },
  },

  // ---- 钱包 ----
  {
    slug: 'wallet',
    file: '01-wallet',
    async prep(page) {
      await page.goto(BASE + '/wallet', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToTop(page)
    },
  },
  {
    slug: 'wallet',
    file: '02-orders',
    async prep(page) {
      await page.goto(BASE + '/wallet', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await click(page, /订单历史|Order history/i)
      await settle(page, 1500)
    },
  },
  {
    slug: 'wallet',
    file: '03-plans',
    async prep(page) {
      await page.goto(BASE + '/wallet', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToText(page, '订阅计划')
      await page.waitForTimeout(800)
    },
  },

  // ---- 兑换码 ----
  {
    slug: 'redeem',
    file: '01-redeem',
    async prep(page) {
      await page.goto(BASE + '/redeem', { waitUntil: 'domcontentloaded' })
      await settle(page, 2400)
    },
  },
  {
    slug: 'redeem',
    file: '02-filled',
    async prep(page) {
      await page.goto(BASE + '/redeem', { waitUntil: 'domcontentloaded' })
      await settle(page, 2400)
      const input = page
        .locator('input[type="text"], input:not([type])')
        .filter({ visible: true })
        .first()
      if (await input.count()) await input.fill('UTER-DEMO-2026')
      await settle(page, 600)
    },
  },

  // ---- 推荐计划 ----
  {
    slug: 'referral',
    file: '01-referral',
    async prep(page) {
      await page.goto(BASE + '/referral', { waitUntil: 'domcontentloaded' })
      await settle(page, 2400)
    },
  },
  {
    slug: 'referral',
    file: '02-transfer',
    async prep(page) {
      await page.goto(BASE + '/referral', { waitUntil: 'domcontentloaded' })
      await settle(page, 2400)
      const btn = page
        .getByRole('button', { name: /转入余额|Transfer/i })
        .filter({ visible: true })
        .first()
      if (await btn.count()) await btn.click().catch(() => {})
      await settle(page, 1400)
    },
  },

  // ---- 每日签到 ----
  {
    slug: 'checkin',
    file: '01-checkin',
    async prep(page) {
      await page.goto(BASE + '/checkin', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToTop(page)
    },
  },
  {
    slug: 'checkin',
    file: '02-calendar',
    async prep(page) {
      await page.goto(BASE + '/checkin', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToText(page, '每日签到', 8)
      await page.evaluate(() => {
        for (const el of document.querySelectorAll('*')) {
          const s = getComputedStyle(el)
          if (
            /(auto|scroll)/.test(s.overflowY) &&
            el.scrollHeight > el.clientHeight + 40 &&
            el.clientHeight > 300
          ) {
            el.scrollTop = 300
          }
        }
      })
      await settle(page, 800)
    },
  },

  // ---- 设置 ----
  {
    slug: 'profile',
    file: '01-notifications',
    async prep(page) {
      await page.goto(BASE + '/profile', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToTop(page)
    },
  },
  {
    slug: 'profile',
    file: '02-rules',
    async prep(page) {
      await page.goto(BASE + '/profile', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToText(page, '接收哪些通知')
    },
  },
  {
    slug: 'profile',
    file: '03-language',
    async prep(page) {
      await page.goto(BASE + '/profile', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToText(page, '偏好设置')
    },
  },
  {
    slug: 'profile',
    file: '04-sidebar',
    async prep(page) {
      await page.goto(BASE + '/profile', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToText(page, '侧边栏个性化')
    },
  },

  // ---- 安全与访问 ----
  {
    slug: 'security',
    file: '01-account',
    async prep(page) {
      await page.goto(BASE + '/security', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToTop(page)
    },
  },
  {
    slug: 'security',
    file: '02-mfa',
    async prep(page) {
      await page.goto(BASE + '/security', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToText(page, '安全验证')
    },
  },
  {
    slug: 'security',
    file: '03-sessions',
    async prep(page) {
      await page.goto(BASE + '/security', { waitUntil: 'domcontentloaded' })
      await settle(page, 2600)
      await scrollToText(page, '会话与访问')
    },
  },

  // ---- 定价 ----
  {
    slug: 'pricing',
    file: '01-pricing',
    async prep(page) {
      await page.goto(BASE + '/pricing', { waitUntil: 'domcontentloaded' })
      await settle(page, 3200)
      await scrollToTop(page)
    },
  },
  {
    slug: 'pricing',
    file: '02-filter',
    async prep(page) {
      await page.goto(BASE + '/pricing', { waitUntil: 'domcontentloaded' })
      await settle(page, 3200)
      const btn = page
        .getByRole('button', { name: /图片|Image/i })
        .filter({ visible: true })
        .first()
      if (await btn.count()) await btn.click().catch(() => {})
      await settle(page, 1200)
      await scrollToTop(page)
    },
  },
  {
    slug: 'pricing',
    file: '03-details',
    async prep(page) {
      await page.goto(BASE + '/pricing', { waitUntil: 'domcontentloaded' })
      await settle(page, 3200)
      await page
        .getByRole('button', { name: /^详情$|^Details$/i })
        .filter({ visible: true })
        .first()
        .click()
      await settle(page, 1600)
    },
  },

  // ---- 排行 ----
  {
    slug: 'ranking',
    file: '01-models',
    async prep(page) {
      await page.goto(BASE + '/rankings', { waitUntil: 'domcontentloaded' })
      await settle(page, 3200)
      await scrollToTop(page)
    },
  },
  {
    slug: 'ranking',
    file: '02-share',
    async prep(page) {
      await page.goto(BASE + '/rankings', { waitUntil: 'domcontentloaded' })
      await settle(page, 3200)
      await scrollToText(page, '市场份额')
    },
  },
  {
    slug: 'ranking',
    file: '03-trending',
    async prep(page) {
      await page.goto(BASE + '/rankings', { waitUntil: 'domcontentloaded' })
      await settle(page, 3200)
      await scrollToBottom(page)
    },
  },
]

/* ------------------------------------------------------------------ 主流程 */

const views = VIEWS.filter((v) => !ONLY || ONLY.has(v.slug))
const browser = await chromium.launch()

// 一次登录拿 bundle，四个组合复用（会话按 context 隔离注入，避免 refresh 轮换冲突）
const probeCtx = await browser.newContext()
const probe = await probeCtx.newPage()
const loginResp = await probe.request.post(BASE + '/api/user/login', {
  data: { username: USER, password: PASS },
})
const loginBody = await loginResp.json()
await probeCtx.close()
if (!loginBody.success) {
  console.error('登录失败:', loginBody.message)
  process.exit(1)
}
const bundle = loginBody.data
if (bundle.user?.email) {
  console.error('该账号绑定了邮箱，截图会泄露邮箱，已中止:', bundle.user.email)
  process.exit(1)
}
console.log(
  `账号 ${bundle.user.username} (id=${bundle.user.id}) 未绑定邮箱，开始采集`
)

const failures = []
for (const locale of LOCALES) {
  const lang = locale === 'en' ? 'en' : 'zhCN'
  for (const theme of THEMES) {
    const ctx = await browser.newContext({
      viewport: { width: 1600, height: 900 },
      deviceScaleFactor: 1,
      locale: locale === 'en' ? 'en-US' : 'zh-CN',
      timezoneId: 'Asia/Shanghai',
      colorScheme: theme,
    })
    const page = await ctx.newPage()
    await page.addInitScript(
      ({ lang, theme }) => {
        document.cookie = 'new_api_has_session=1; path=/'
        localStorage.setItem('i18nextLng', lang)
        localStorage.setItem('newapi:theme:v1:mode', theme)
        localStorage.removeItem('playground_messages')
      },
      { lang, theme }
    )
    await page.route('**/api/user/auth/refresh', (route) =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ success: true, message: '', data: bundle }),
      })
    )

    // 登录页视图必须未登录：单独的匿名 context
    for (const view of views) {
      const started = Date.now()
      try {
        if (view.anon) {
          const anonCtx = await browser.newContext({
            viewport: { width: 1600, height: 900 },
            deviceScaleFactor: 1,
            locale: locale === 'en' ? 'en-US' : 'zh-CN',
            timezoneId: 'Asia/Shanghai',
            colorScheme: theme,
          })
          const anonPage = await anonCtx.newPage()
          await anonPage.addInitScript(
            ({ lang, theme }) => {
              localStorage.setItem('i18nextLng', lang)
              localStorage.setItem('newapi:theme:v1:mode', theme)
            },
            { lang, theme }
          )
          await view.prep(anonPage)
          await shot(anonPage, locale, theme, view.slug, view.file)
          await anonCtx.close()
        } else {
          await view.prep(page)
          await shot(page, locale, theme, view.slug, view.file)
        }
        console.log(
          `OK   ${locale}/${theme}/${view.slug}/${view.file} (${Date.now() - started}ms)`
        )
      } catch (err) {
        failures.push(
          `${locale}/${theme}/${view.slug}/${view.file}: ${err.message.split('\n')[0]}`
        )
        console.log(
          `FAIL ${locale}/${theme}/${view.slug}/${view.file}: ${err.message.split('\n')[0]}`
        )
        try {
          await page.keyboard.press('Escape')
        } catch {}
      }
    }
    await ctx.close()
  }
}

await browser.close()
if (failures.length) {
  console.log(`\n${failures.length} 个视图失败：`)
  for (const f of failures) console.log(' - ' + f)
  process.exit(1)
}
console.log('\n全部视图采集完成')
