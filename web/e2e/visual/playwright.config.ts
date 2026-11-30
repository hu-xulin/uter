import os from 'node:os'
import path from 'node:path'

import { defineConfig } from '@playwright/test'

import { BASE_URL } from './lib/target'

/**
 * 视觉回归（真实业务页面）专用 Playwright 配置。
 *
 * 两条轨的分工（2026-10-30 决策 B：双轨并存，互不替代）：
 *  - 第一轨 `scripts/visual-regression.mjs`（零依赖）：只截 docs/design-system/SHOWCASE-8.0.0.html
 *    静态核查页，秒级完成，本机 Chrome headless 即可。
 *  - 第二轨（本文件）：跑真实路由，含鉴权页，需要可访问的 Uter 服务（Go 后端内嵌 web/dist，或通过 VISUAL_BASE_URL 指向前端 dev server）。
 *
 * 本轨不进入通用跨平台前端 Job，但由 UAP governance Job 显式执行：
 * `uap.mjs verify-visual` 调用本配置，CI 固定使用 `macos-15-intel` 并断言
 * `x86_64`。本机与 CI 必须使用受控渲染环境；禁止自动更新快照，差异仍需审查。
 *
 * 路径约定：Playwright 把 testDir / outputDir / snapshotDir / globalSetup 都按
 * 本配置文件所在目录解析，所以一律用相对字符串，避免 ESM 下 `__dirname` 不可用。
 *
 * 前置条件：`BASE_URL` 对应的 Uter 服务必须已启动。本地默认使用 :3000 的 Go 后端
 * 内嵌构建产物；开发模式可通过 `VISUAL_BASE_URL` 指向 dev server。CI 由 UAP Job
 * 启动使用临时 SQLite 的隔离 Go 服务并显式设置目标地址。缺栈时 service-gate.ts
 * 判 BLOCKED 并让整轮 fail；鉴权凭据缺失也不得把相关场景计为 PASS。
 */

/**
 * 每轮使用唯一的 outputDir（os.tmpdir() 下带 pid + 时间戳）。
 *
 * 根因（2026-11-14 实测）：Playwright runner 启动时会清空 outputDir。固定目录
 * `../../.visual-e2e/results` 累积了 1220 个 trace/截图文件，一次清空触发宿主
 * 批量删除保护（SAFE_DELETE_BULK_CONFIRM_REQUIRED），runner 在收集用例阶段就
 * 异常退出 —— 29 项全部变成「用例执行异常：failed」。与 business 轨同款缺陷。
 * 一次性空目录让清空动作成为 no-op；机读报告仍固定写 `.visual-e2e/report.json`。
 */
const uniqueOutputDir = path.join(
  os.tmpdir(),
  `uter-visual-e2e-${process.pid}-${Date.now()}`
)

export default defineConfig({
  testDir: '.',
  // 产物落在唯一临时目录，不污染 web/ 工作区，也不触发批量删除保护。
  outputDir: uniqueOutputDir,
  snapshotDir: '.',
  globalSetup: './lib/service-gate.ts',
  // 截图比对对并行不友好：多 worker 争抢 GPU 会引入合成抖动。
  fullyParallel: false,
  workers: 1,
  // 单用例上限：登录 setup（等跳转）与慢路由截图都需要远超默认 30s 的余量。
  timeout: 120_000,
  forbidOnly: !!process.env.CI,
  retries: 0,
  // CI must never create missing platform-specific baselines implicitly.
  // Baseline refresh remains an explicit, reviewed `--update-snapshots` action.
  updateSnapshots: 'none',
  reporter: [
    ['list'],
    ['html', { open: 'never', outputFolder: '../../.visual-e2e/report' }],
    // 机读产物：UAP verify-visual 读这份文件而不是解析 stdout（与 axe 轨
    // 同因：stdout 解析在并发/截断下不可靠）。
    ['json', { outputFile: '../../.visual-e2e/report.json' }],
  ],
  use: {
    // 默认空 → 使用 Playwright 自带 Chromium（授权 D：下载官方二进制）。
    // 若本机无法下载官方二进制，可用系统 Chrome 兜底：
    //   PLAYWRIGHT_CHANNEL=chrome bun run test:visual:e2e
    channel: process.env.PLAYWRIGHT_CHANNEL,
    // 单一来源在 lib/target.ts：默认 Go 后端 :3000（内嵌 web/dist，title=Uter）。
    // ⚠ 本机 :3200 可能是 uter-cs 智能客服的 dev server（同有登录页，端点是
    // /api/auth/login），勿当 uter 目标——认准方法：uter 登录页调 /api/user/login。
    baseURL: BASE_URL,
    viewport: { width: 1440, height: 900 },
    deviceScaleFactor: 1,
    // 固定渲染环境，避免跨次基线漂移：
    // 时区跟随系统时区会因机器而异，统一锁 Asia/Shanghai；
    // 语言锁 zh-CN（国内主战场），切英文口径用 VISUAL_LOCALE 覆盖。
    timezoneId: 'Asia/Shanghai',
    locale: process.env.VISUAL_LOCALE ?? 'zh-CN',
    // 主题默认跟随系统（theme-provider 的 DEFAULT_THEME='system'）。不显式
    // 锁死 colorScheme 时，截图的明暗取决于运行机器的系统主题，整页配色反转
    // 会产生 0.9+ 的伪回归 diff。锁成可复现的单一口径，而不是放宽
    // maxDiffPixelRatio 来掩盖真实回归。基线重采集也统一用这个口径。
    colorScheme: process.env.VISUAL_COLOR_SCHEME === 'dark' ? 'dark' : 'light',
    trace: 'retain-on-failure',
  },
  expect: {
    toHaveScreenshot: {
      // 关掉动画与光标闪烁，否则同一页面相邻两次截图必然报差异。
      animations: 'disabled',
      caret: 'hide',
      scale: 'css',
      // 只抗亚像素/字体微调抖动，不放宽到掩盖真实回归：
      // 1440x900 的 0.15% ≈ 1900 像素，肉眼可见的错位远超这个量级。
      maxDiffPixelRatio: 0.0015,
      threshold: 0.2,
    },
  },
  projects: [
    {
      // 登录链路冒烟：凭据失效时这里先红，不让 16 个鉴权用例各自模糊失败。
      name: 'auth-setup',
      testMatch: /auth\.setup\.spec\.ts/,
    },
    {
      // 主轨：公开页未登录即可截（uter 公开页未登录渲染真实内容）；
      // 鉴权页在 authed.spec.ts 内部按视口独立 API 登录（refresh cookie 一次性
      // 轮换，不能跨 context 共享 storageState；登录接口限流也要求最少化登录次数）。
      name: 'chromium',
      testIgnore: /auth\.setup\.spec\.ts/,
      use: {
        browserName: 'chromium',
      },
    },
  ],
})
