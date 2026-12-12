import { expect, test } from '@playwright/test'

import {
  hasVisualCredentials,
  loginViaApi,
  VisualAuthUnavailableError,
} from './lib/login'
import { finalizeUapStatus, setUapStatus } from './lib/status'
import { BASE_URL, ISOLATED_TEST_STACK } from './lib/target'

/**
 * 定价全链路浏览器复核：用真实登录态打开定价页，逐个模型确认角标倍率与
 * 每一条可见折扣行都来自后端比较结果。这里不重新计算价格，只做展示层
 * 交叉验证，避免「数据正确但卡片渲染漏行」再次漏检。
 */
test.afterEach(async ({ page: _page }, testInfo) => {
  finalizeUapStatus(testInfo)
})

async function openPricingWithAuth(page: import('@playwright/test').Page) {
  if (!hasVisualCredentials()) {
    setUapStatus(test.info(), {
      status: 'SKIPPED',
      reason:
        '未配置 VISUAL_TEST_EMAIL / VISUAL_TEST_PASSWORD（web/.env.local），浏览器复核未执行',
      policy: 'NO_CREDENTIALS_NO_FAKE_PASS',
    })
    test.skip(true, '未配置视觉回归凭据（机读 UAP_STATUS:SKIPPED）')
  }

  try {
    await loginViaApi(page)
  } catch (error) {
    if (error instanceof VisualAuthUnavailableError && !ISOLATED_TEST_STACK) {
      setUapStatus(test.info(), {
        status: 'BLOCKED',
        reason: `${error.backendMessage}；目标 ${BASE_URL} 不是测试专用隔离栈`,
        policy: 'AUDIT_RED_LINE_NO_PRODUCTION_AUTH_CHANGE',
      })
      test.skip(true, `BLOCKED: ${error.message}`)
    }
    throw error
  }

  await page.goto('/pricing')
  await expect(
    page.getByRole('heading', { name: '定价', exact: true })
  ).toBeVisible({ timeout: 30_000 })
}

const cases = [
  {
    query: 'gemini-3.1-flash-image',
    badge: 'x0.5',
    discount: '-50%',
    minDiscountRows: 4,
    screenshot: 'pricing-chain-gemini-3.1-flash-image.png',
  },
  {
    query: 'MiniMax-H3-Max',
    badge: 'x0.6',
    discount: '-40%',
    minDiscountRows: 2,
    screenshot: 'pricing-chain-minimax-h3-max.png',
  },
  {
    query: 'MiniMax-H3',
    badge: 'x0.6',
    discount: '-40%',
    minDiscountRows: 4,
    screenshot: 'pricing-chain-minimax-h3.png',
  },
]

test('定价卡片角标与每条可见折扣行一致', async ({ page }, testInfo) => {
  await openPricingWithAuth(page)
  const search = page.getByRole('textbox', { name: '搜索模型' })

  for (const item of cases) {
    await search.fill(item.query)
    await expect(
      page.getByText(item.badge, { exact: true }).first()
    ).toBeVisible({ timeout: 30_000 })
    const discounts = page.getByText(item.discount, { exact: true })
    await expect(discounts.first()).toBeVisible({ timeout: 30_000 })
    await expect
      .poll(async () => discounts.count(), { timeout: 30_000 })
      .toBeGreaterThanOrEqual(item.minDiscountRows)

    await testInfo.attach(item.screenshot, {
      body: await page.screenshot({ fullPage: true }),
      contentType: 'image/png',
    })
  }
})
