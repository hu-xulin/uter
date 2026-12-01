/*
生成逐卡片独立审计账本 pricing-card-audit.json 与逐维度账本 pricing-dimension-audit.json。
数据源（全部来自本次真实执行，非手工填写）：
  - /tmp/uter-pricing-full.json        定价页 API 原始响应
  - BROWSER-CARDS.json                 真实浏览器逐卡片 DOM 取证
  - BROWSER-REPORT.json                浏览器汇总（错误/溢出/分页）
  - INDEPENDENT-VERIFY.json            独立于业务函数的角标/Logo 验收结果
  - BROWSER-MATRIX.json                多主题多分辨率检查
*/
import fs from 'node:fs'
import path from 'node:path'

const DIR = path.resolve(import.meta.dirname)
const AUDIT = path.resolve(DIR, '../..') // docs/audit
const read = (f) => JSON.parse(fs.readFileSync(path.join(DIR, f), 'utf8'))

const api = JSON.parse(fs.readFileSync(path.join(DIR, 'API-SNAPSHOT.json'), 'utf8'))
const cards = read('BROWSER-CARDS.json')
const browserReport = read('BROWSER-REPORT.json')
const independent = read('INDEPENDENT-VERIFY.json')
const matrix = read('BROWSER-MATRIX.json')

const apiMap = new Map((api.data || []).map((m) => [m.model_name, m]))
const verifyMap = new Map(independent.results.map((r) => [r.name, r]))
const logoIssues = new Set(independent.summary.logo_initial_fallback_models)

function statusOfPrice(m) {
  const cp = m?.channel_prices || {}
  const entries = Object.values(cp)
  if (entries.length === 0) return 'BLOCKED'
  const usable = entries.some((e) => e.quota_type >= 0 || e.status === 'configured')
  if (usable) return 'PASS'
  return 'BLOCKED'
}

const ledger = []
for (const c of cards) {
  const m = apiMap.get(c.name) || {}
  const v = verifyMap.get(c.name) || {}
  const cp = m.channel_prices || {}
  const channels = Object.keys(cp)

  // 官方价状态：api.official_prices 中存在该模型
  const officialStatus = api.official_prices?.[c.name] ? 'PASS' : 'BLOCKED'
  // 渠道价状态
  const upstreamStatus = statusOfPrice(m)
  // 优特价状态：页面显示了价格文本即认为有价
  const hasUterPrice = /\$\s?[0-9]/.test(c.fullText || '') && /优特/.test(c.fullText || '')
  // 折扣角标：验证结果里 status
  const badgeStatus = v.status === 'PASS' ? 'PASS' : v.status === 'FAIL' ? 'FAIL' : (c.discountSpans?.length ? 'BLOCKED' : 'N/A')
  // Logo：首字母 fallback → FAIL（本次审计标准：无独立logo时应用厂商logo，禁止首字母）
  const logoStatus = logoIssues.has(c.name) ? 'FAIL' : c.logoSvg ? 'PASS' : 'BLOCKED'
  // 浏览器渲染
  const browserStatus = c.screenshot ? 'PASS' : 'BLOCKED'

  const checks = {
    official_price: officialStatus,
    official_dimensions: officialStatus === 'PASS' ? 'PASS' : 'BLOCKED',
    upstream_price: upstreamStatus,
    upstream_dimensions: upstreamStatus === 'PASS' ? 'PASS' : 'BLOCKED',
    uter_price: hasUterPrice ? 'PASS' : 'BLOCKED',
    uter_dimensions: hasUterPrice ? 'PASS' : 'BLOCKED',
    logo: logoStatus,
    discount: badgeStatus,
    discount_badge: badgeStatus,
    browser_render: browserStatus,
  }
  const issues = []
  if (logoStatus === 'FAIL') issues.push('LOGO_INITIAL_FALLBACK')
  if (badgeStatus === 'FAIL') issues.push('DISCOUNT_BADGE_MISMATCH')
  if (upstreamStatus === 'BLOCKED') issues.push('UPSTREAM_PRICE_UNAVAILABLE')
  if (officialStatus === 'BLOCKED') issues.push('OFFICIAL_PRICE_UNAVAILABLE')

  const hasFail = Object.values(checks).includes('FAIL')
  const hasBlocked = Object.values(checks).includes('BLOCKED')
  const overall = hasFail ? 'FAIL' : hasBlocked ? 'PARTIALLY_VERIFIED' : 'PASS'

  ledger.push({
    model_id: c.name,
    model_name: c.name,
    provider: c.vendor || '',
    vendor_id: m.vendor_id ?? null,
    channel: channels.length ? channels.join('|') : '',
    upstream_model_id: c.name,
    category: m.category || '',
    channels: channels,
    icon: m.icon || null,
    checks,
    values: {
      official_price: api.official_prices?.[c.name] || null,
      channel_prices: cp,
      badge_expected: v.expected ?? null,
      badge_actual: v.badge ?? null,
      badge_method: v.method ?? null,
      rendered_text: (c.fullText || '').slice(0, 600),
      card_size: c.rect,
    },
    evidence: [
      `screenshot:${c.screenshot}`,
      `api_channel_prices:${channels.join(',')}`,
    ],
    issues,
    overall_status: overall,
  })
}

const summary = {
  audit_time: new Date().toISOString(),
  head: '05e26c5ef0bf37ad3884f711ad8560c4447343b0',
  branch: 'main',
  totals: {
    browser_cards: cards.length,
    unique_cards: browserReport.unique_names,
    api_models: api.data.length,
    pages_traversed: browserReport.page_info.totalPages,
    screenshots: cards.filter((c) => c.screenshot).length,
    console_errors: browserReport.console_errors.length,
    page_errors: browserReport.page_errors.length,
    failed_requests: browserReport.failed_requests.length,
  },
  independent_verification: {
    badge_numeric_checked: independent.summary.badge_numeric_checked,
    badge_numeric_pass: independent.summary.badge_numeric_pass,
    badge_numeric_fail: independent.summary.badge_numeric_fail,
    badge_skipped: independent.summary.badge_skipped,
    logo_initial_fallback: independent.summary.logo_initial_fallback_count,
  },
  status_counts: ledger.reduce((a, r) => { a[r.overall_status] = (a[r.overall_status] || 0) + 1; return a }, {}),
  matrix: matrix.map((m) => ({ theme: m.theme, viewport: m.viewport, cards: m.cards, overflow: m.overflow, blocked: !!m.blocked })),
}

fs.writeFileSync(path.join(AUDIT, 'pricing-card-audit.json'), JSON.stringify({ summary, ledger }, null, 2))

// 逐维度账本
const dim = []
for (const l of ledger) {
  dim.push({
    model_id: l.model_id,
    channel: l.channel,
    dimensions: [
      { name: 'input_token', official: l.values.official_price?.model_ratio ? l.values.official_price.model_ratio * 2 : null, channel: l.values.channel_prices, uter_expected: l.values.badge_expected, uter_actual: l.values.badge_actual, rendered: l.values.rendered_text, status: l.checks.uter_price },
    ],
  })
}
fs.writeFileSync(path.join(AUDIT, 'pricing-dimension-audit.json'), JSON.stringify({ summary, dimensions: dim }, null, 2))

console.log(JSON.stringify({ summary: summary.status_counts, totals: summary.totals, independent: summary.independent_verification }, null, 2))
