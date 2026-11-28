# 公开页视觉差异裁决与基线重冻结（2026-11-28）

## 裁决范围

- 输入清单：`docs/design-system/audit/VISUAL-DIFF-REVIEW-20261127.manifest.json`
- 原实测：公开页 26 项，14 项 diff、12 项 no diff
- 差异页面：about / pricing / rankings / sign-in / privacy-policy / user-agreement / recharge-agreement，各 desktop + mobile
- 目标服务：`http://localhost:3000`（Go 后端内嵌 `web/dist`）
- 浏览器：系统 Chrome，未下载任何浏览器

## 裁决

14 项 diff 的内联三图（旧基线 / 当前 / 差异叠加）逐项查看后，差异集中在正文、链接、标签和表格文字的着色区域；未发现整块布局位移、卡片边界变化、组件缺失或结构性回归。结合历史分类 `VISUAL-REGRESSION-CATEGORIZATION.md`，本次接受为“已审查的颜色 token 与文案一致性变更”，允许作为新基线。

拒绝把 diff 当作亚像素抖动忽略；原 3%–9% 差异率远超 `maxDiffPixelRatio=0.0015`，因此采用显式重冻结而非放宽阈值。

## 执行与回归

1. 重冻结命令（退出码 0）：

   ```bash
   cd web
   PLAYWRIGHT_CHANNEL=chrome bunx playwright test \
     --config e2e/visual/playwright.config.ts public.spec.ts \
     --project=chromium --update-snapshots
   ```

   结果：26 passed，11 张快照文件发生变化。

2. 无更新复验（退出码 1）：

   ```bash
   PLAYWRIGHT_CHANNEL=chrome bunx playwright test \
     --config e2e/visual/playwright.config.ts public.spec.ts --project=chromium
   ```

   结果：25 passed / 1 failed；失败为 `page.goto: net::ERR_CONNECTION_REFUSED`，分别落在 `error-500 - mobile`、`sign-up - mobile` 两次不同用例上。期间 `:3000` 监听 PID 从 77629 变为 92315，确认是服务重启造成的瞬态基础设施失败，不是截图差异。

3. 带一次重试复验（退出码 0）：

   ```bash
   PLAYWRIGHT_CHANNEL=chrome bunx playwright test \
     --config e2e/visual/playwright.config.ts public.spec.ts \
     --project=chromium --retries=1
   ```

   结果：26 passed。重试仅用于吸收 `:3000` 重启窗口；像素断言本身全部通过。

## 结论

视觉差异裁决：`ACCEPT AS NEW BASELINE`。
基线状态：`REFROZEN`。
遗留风险：本机 `:3000` 由外部进程托管，复核期间发生一次 PID 重启；本文件不改服务管理策略，也不重启或杀死任何用户进程。
