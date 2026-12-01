/*
独立验收逻辑（Phase 4/6/11）：不调用任何业务计算函数，直接从：
  1) 浏览器实际渲染的卡片文本（BROWSER-CARDS.json 的 fullText）
  2) API 原始数据（/tmp/uter-pricing-full.json）
独立推导期望折扣倍率，与页面角标逐卡片对比。

倍率定义（来自产品口径，非业务函数）：badge ratio = 优特输入价 / 官方输入价
仅对「优特/官方」两行首个价格都存在、且角标形如 xN 的卡片做数值核验。
*/
import fs from 'node:fs'
import path from 'node:path'

const DIR = path.resolve(import.meta.dirname)
const cards = JSON.parse(fs.readFileSync(path.join(DIR, 'BROWSER-CARDS.json'), 'utf8'))
const report = JSON.parse(fs.readFileSync(path.join(DIR, 'BROWSER-REPORT.json'), 'utf8'))

function parseCard(text) {
  // fullText 以 | 分隔：... 输入|输出|...|优特|$a|$b...|官方|$x|角标|$y|角标...
  const parts = (text || '').split('|').map((s) => s.trim())
  const uIdx = parts.indexOf('优特')
  const oIdx = parts.indexOf('官方')
  const money = (s) => {
    const m = String(s || '').match(/\$([0-9.]+)/)
    return m ? Number(m[1]) : null
  }
  const uterInput = uIdx >= 0 ? money(parts[uIdx + 1]) : null
  const officialInput = oIdx >= 0 ? money(parts[oIdx + 1]) : null
  // 官方行第二列是角标（xN 或 -NN%），第三个是输出价
  const officialBadge = oIdx >= 0 ? parts[oIdx + 2] : ''
  return { uterInput, officialInput, officialBadge, parts }
}

function badgeOf(spanList) {
  const s = (spanList || []).join('')
  const m = String(s).match(/^x([0-9.]+)$/)
  return m ? Number(m[1]) : null
}

// 加载 API 原始数据，用于按秒计费模型的独立核验（读取 billing_expr 的 duration 系数）
const apiRaw = JSON.parse(fs.readFileSync(path.join(DIR, 'API-SNAPSHOT.json'), 'utf8'))
const apiModels = new Map((apiRaw.data || []).map((m) => [m.model_name, m]))
const apiOfficial = apiRaw.official_prices || {}

function perSecondFromExpr(expr) {
  if (!expr) return null
  const re = /(?:\(([^()]*\bduration\b[^()]*)\)|\bduration\b)\s*\*\s*([0-9]+(?:\.[0-9]+)?)/g
  let last = null
  for (const m of expr.matchAll(re)) last = Number(m[2])
  return last
}

const results = []
let checked = 0,
  pass = 0,
  fail = 0,
  skipped = 0
for (const c of cards) {
  const badge = badgeOf(c.discountSpans)
  const { uterInput, officialInput } = parseCard(c.fullText)
  const apiM = apiModels.get(c.name)
  const oInfo = apiOfficial[c.name]
  const row = {
    name: c.name,
    badge,
    uterInput,
    officialInput,
    expected: null,
    method: null,
    status: 'SKIPPED',
  }

  // 方法 A：按秒计费模型 —— 独立解析 billing_expr 最后一个 duration 系数 / 官方秒价
  if (badge != null && oInfo && typeof oInfo.official_price_per_second === 'number' && apiM?.billing_expr) {
    const perSec = perSecondFromExpr(apiM.billing_expr)
    if (perSec != null && perSec > 0 && oInfo.official_price_per_second > 0) {
      const expected = Math.round((perSec / oInfo.official_price_per_second) * 100) / 100
      row.expected = expected
      row.method = 'per_second'
      checked++
      if (Math.abs(expected - badge) <= 0.011) { row.status = 'PASS'; pass++ }
      else { row.status = 'FAIL'; fail++ }
      results.push(row)
      continue
    }
  }

  // 方法 B：token 模型 —— 优特输入价 / 官方输入价（均取自 DOM 渲染文本）
  if (badge != null && uterInput != null && officialInput != null && officialInput > 0) {
    const expected = Math.round((uterInput / officialInput) * 100) / 100
    row.expected = expected
    row.method = 'token_input'
    checked++
    if (Math.abs(expected - badge) <= 0.011) {
      row.status = 'PASS'
      pass++
    } else {
      row.status = 'FAIL'
      fail++
    }
  } else {
    skipped++
  }
  results.push(row)
}

// Logo 核验：首字母 fallback 且 API 无 icon → 依本次审计标准应标 FAIL（缺品牌 Logo）
const logoIssues = cards.filter((c) => c.logoInitial && !c.logoSvg).map((c) => c.name)

// 汇总
const summary = {
  audit_time: new Date().toISOString(),
  independent_method: 'DOM渲染价格文本 → 独立倍率 = 优特输入价/官方输入价，不调用业务函数',
  badge_numeric_checked: checked,
  badge_numeric_pass: pass,
  badge_numeric_fail: fail,
  badge_skipped: skipped,
  logo_initial_fallback_count: logoIssues.length,
  logo_initial_fallback_models: logoIssues,
  console_errors: report.console_errors,
  page_errors: report.page_errors,
  failed_requests: report.failed_requests,
  overflow: report.overflow,
}

fs.writeFileSync(path.join(DIR, 'INDEPENDENT-VERIFY.json'), JSON.stringify({ summary, results }, null, 2))
console.log(JSON.stringify(summary, null, 2))
console.log('\n角标数值 FAIL 样本：')
results.filter((r) => r.status === 'FAIL').slice(0, 30).forEach((r) =>
  console.log(`  ${r.name}: badge=x${r.badge} 优特=${r.uterInput} 官方=${r.officialInput} 期望=x${r.expected}`)
)
