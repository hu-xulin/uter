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
/* eslint-disable no-console */
import { chromium } from '@playwright/test'

const b = await chromium.launch({ headless: true, channel: 'chrome' })
for (const p of ['user-agreement', 'privacy-policy']) {
  const page = await b.newPage({
    viewport: { width: 1440, height: 900 },
    locale: 'zh-CN',
    colorScheme: 'light',
  })
  const errs = []
  const logs = []
  page.on('pageerror', (e) => errs.push(String(e)))
  page.on('console', (m) => {
    if (m.type() === 'error') logs.push(m.text())
  })
  const resp = await page
    .goto(`http://localhost:3000/${p}`, {
      waitUntil: 'networkidle',
      timeout: 60000,
    })
    .catch((e) => ({ err: String(e) }))
  await page.waitForTimeout(2500)
  const body = await page
    .locator('body')
    .innerText()
    .catch(() => '')
  console.log('===', p, '===')
  console.log('HTTP:', resp?.status?.() ?? resp?.err)
  console.log('TITLE:', await page.title().catch(() => ''))
  console.log('BODY_HEAD:', body.slice(0, 300).replaceAll(/\n+/g, ' | '))
  console.log('ERROR_BOUNDARY:', /糟糕|出错了|Something went wrong/.test(body))
  console.log(
    'H1:',
    await page
      .locator('h1')
      .allTextContents()
      .then((a) => a.slice(0, 3))
      .catch(() => [])
  )
  console.log('PAGE_ERRORS:', errs.slice(0, 4))
  console.log('CONSOLE_ERR:', logs.slice(0, 4))
  await page.screenshot({ path: `/tmp/legal-${p}-before.png`, fullPage: false })
  await page.close()
}
await b.close()
