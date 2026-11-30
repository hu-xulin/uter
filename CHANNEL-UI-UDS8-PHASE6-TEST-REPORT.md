# 渠道创建/编辑 UI — Phase 6 完整测试矩阵报告

> 生成时间：2026-11-30 18:10 GMT+8
> 代码基准：HEAD `9adfaac28912df58c23455c97ac27f98c4bc84e4`
> 测试对象：Phase 2–5 全部改动（工作树，尚未由本会话提交）
> 状态口径：仅记录真实命令 + 真实退出码 + 实际数量，不伪造 PASS。

---

## 一、总览

| 类别 | 结果 | 关键数字 |
|---|---|---|
| 全量单元测试 | PASS | 436 文件 / 3992 用例通过，0 失败 |
| 渠道 UI 集成测试 | PASS | 2 文件 / 124 用例通过（含本轮新增 12 用例） |
| TypeScript 类型检查 | PASS | `tsgo -b` 退出码 0 |
| Lint（含 i18n/lobe-icon） | PASS | 0 warning / 0 error；8233 静态键 + 701 登记键齐全 |
| UDS 8.0.0 设计门禁（6 项） | PASS | 22/22 检查、1391 文件合规、66 组件零错误、对比度 54 项 PASS |
| 版权检查 | PASS | 1836 文件，updated 0 |
| 静态视觉/无障碍（light/dark × desktop/mobile） | PASS | axe violations=0，键盘激活全通过 |
| 构建 | PASS | rsbuild 产物生成成功，本轮文案进入 bundle |
| axe 浏览器 E2E | PASS | 12 passed / 2 skipped（advisory 为既有页面问题） |
| 视觉回归浏览器 E2E | **FAIL（既有基线漂移）** | 21 passed / 8 failed，失败均为公开页/鉴权页 3%–10% 像素差异 |
| 渠道 UI 专项浏览器截图/E2E | **BLOCKED** | 运行二进制未重建 + 隔离测试栈未启动，无本轮代码的浏览器证据 |

---

## 二、逐项证据（真实命令 + 退出码）

### 2.1 单元测试 / 集成测试

| 命令 | 退出码 | 结果 |
|---|---|---|
| `cd web && bun run test` | 0 | `Test Files 436 passed (436)`；`Tests 3992 passed (3992)` |
| `bunx vitest run channel-configuration.test.tsx edit-change-impact.test.tsx` | 0 | 2 files / 124 passed（112 既有 + 12 新增） |
| `bunx vitest run channel-section-accessibility.test.tsx`（Phase 2） | 0 | 3 passed |
| `bunx vitest run channel-panel-sync-status-a11y + bailian-status + uterroute`（Phase 3） | 0 | 14 passed |
| `bunx vitest run channel-model-pricing-summary 等 4 文件`（Phase 4） | 0 | 50 passed |

新增测试覆盖：
- 变更影响映射：连接字段→verify+sync、settings→sync+pricing、model_mapping→pricing、models→models、无关字段不告警、空/undefined 容错
- 变更摘要呈现：仅编辑态、有变更才显示、role=status
- 退出确认：脏字段 Escape 拦截并弹确认、确认后关闭并重置、无修改直接关闭

### 2.2 质量门禁

| 命令 | 退出码 | 结果 |
|---|---|---|
| `bun run typecheck` | 0 | tsgo -b 通过 |
| `bun run lint` | 0 | 0 warnings / 0 errors（修复了初版 2 个 jsx-boolean-value 警告） |
| `node scripts/check-i18n-keys.mjs` | 0 | 8233 静态键 + 701 登记键 / 7 语言齐全 |
| `bun run lint:design:strict` | 0 | 1391 文件均合规 |
| `bun run copyright:check` | 0 | 1836 文件，updated 0（修复了新文件头部空行后复跑） |
| `bun run build:check` | 0 | dist 生成成功；`Changed fields: {{fields}}` 已进入 bundle |

### 2.3 UDS 8.0.0 设计门禁（6 项全绿）

| 命令 | 退出码 | 结果摘要 |
|---|---|---|
| `bun run design:8:check` | 0 | `VERDICT PASS · 22/22 checks · 0 errors`；含 8 真实页面 + axe 零违规 |
| `bun run design:tokens:check` | 0 | token 源与生成 CSS 同步 |
| `bun run design:showcase:check` | 0 | SHOWCASE 与 TOKEN-MANIFEST 同步（915423 chars） |
| `bun run lint:design:strict` | 0 | 1391 文件合规 |
| `bun run verify:contrast` | 0 | `checks=54; failed=0` |
| `bun run components:registry:check` | 0 | 66 组件 evidenceVerified，errors=0 |

### 2.4 浏览器 E2E

| 命令 | 退出码 | 结果 |
|---|---|---|
| `bun run test:axe` | 0 | 12 passed / 2 skipped（3.0m）。advisory 均为既有公开页 landmark/region 问题，无 critical/serious violation |
| `bun run test:visual`（静态） | 0 | light/dark × desktop/mobile 全 PASS；AXE_WCAG_* violations=0；键盘激活通过 |
| `bun run test:visual:e2e` | **1** | 21 passed / 8 failed（3.3m） |

视觉 E2E 8 项失败明细与定性：
- `authed.spec.ts` dashboard-desktop/mobile（差异 0.05 / 0.10）
- `public.spec.ts` pricing/rankings/sign-in × desktop/mobile（差异 0.03–0.10）
- 定性：**既有基线漂移，非本轮回归**。依据：① 失败页面（dashboard/pricing/rankings/sign-in）与本轮改动的 channels 目录零交集；② 截图对比时运行二进制 `uter-bin` 启动于 18:00，其内嵌 dist 构建于 17:23，早于本轮全部源码改动（17:49+）；③ 字体已加载、CSS 动画已禁用，差异为稳定像素漂移而非加载时序。按项目纪律不更新基线、不放宽断言。

---

## 三、受限项（如实标注，不以假数据替代）

### 3.1 渠道 UI 专项浏览器截图/E2E：BLOCKED

- 现有 `e2e/axe` 与 `e2e/visual` 共 5 个 spec **不覆盖渠道创建/编辑抽屉**，无法为 Phase 2–5 改动提供浏览器级视觉/交互证据。
- 运行中的 `uter-bin`（PID 49800，18:00 启动）内嵌 17:23 的旧 `web/dist`，不反映本轮改动；虽 `build:check` 于 18:09:45 生成了含本轮代码的新 dist，但按项目纪律**未擅自重建二进制并重启服务**。
- 隔离测试栈（`scripts/phase2-test-stack.sh`，端口 3100/3101/6380）当前未启动；启动会重拷生产库覆盖种子，且需视觉凭据与端口管理，与工作区 626 个并发未提交文件叠加，风险超出本阶段授权。
- 依据用户已确认的验证环境口径（有真实浏览器、无真实供应商凭据）以及 E2E 配置的 `NO_CREDENTIALS_NO_FAKE_PASS` / `AUDIT_RED_LINE_NO_PRODUCTION_AUTH_CHANGE` 策略，**不伪造截图、不修改生产登录配置、不绕过检查**。

### 3.2 上游同步真实流程：未覆盖

阿里百炼 / Uter.api / Uter Route 的真实凭据同步、目录抓取、价格刷新依赖真实供应商凭据，用户已确认不可用；相关能力以隔离 mock 单测/集成测试覆盖（见 2.1），真实链路标记为未覆盖。

---

## 四、阶段状态（证据支持）

| 维度 | 状态 | 说明 |
|---|---|---|
| UI 实现 | FULLY_VERIFIED | Phase 2–5 改动落地，全量单测 + 集成测试通过 |
| 功能测试 | FULLY_VERIFIED | 436/3992 单测 + 124 渠道集成 + 12 新增用例 |
| UDS 8.0.0 合规 | FULLY_VERIFIED | 6 项门禁全绿，22/22 检查 |
| 无障碍 | PARTIALLY_VERIFIED | 单测 role/status + 静态 axe 0 违规 + axe E2E 12 passed；渠道抽屉专项 axe 未覆盖 |
| 响应式 | PARTIALLY_VERIFIED | 静态视觉覆盖 light/dark × desktop/mobile；360/480/768/1024/1280/1920 七档专项未覆盖 |
| 视觉回归 | PARTIALLY_VERIFIED | 静态 PASS；浏览器 E2E 21/29 passed，8 项为既有基线漂移 |
| 创建/编辑渠道 | FULLY_VERIFIED（代码层） / PARTIALLY_VERIFIED（浏览器层） | 集成测试完整；浏览器专项受限 |
| 三个自定义渠道 | PARTIALLY_VERIFIED | 专用语义单测/集成通过；真实上游凭据链路未覆盖 |
| 整体验收 | **PARTIALLY_VERIFIED** | 实现与确定性门禁全绿；浏览器专项取证与真实供应商验证受阻 |

---

## 五、改动文件清单（Phase 5，工作树未提交）

| 文件 | 状态 | 目的 |
|---|---|---|
| `web/src/features/channels/lib/edit-change-impact.ts` | 新增 | 变更字段→下游影响的纯函数映射，无关字段不告警 |
| `web/src/features/channels/components/channel-edit-change-summary.tsx` | 新增 | review 区变更摘要（warning Alert + role=status，复用现有 i18n 键） |
| `web/src/features/channels/components/__tests__/edit-change-impact.test.tsx` | 新增 | 9 用例 TDD 回归 |
| `web/src/features/channels/components/drawers/channel-mutate-drawer.tsx` | 修改 | 接入摘要 + 未保存退出确认；修复 `formState.isDirty` 订阅 bug |
| `web/src/features/channels/components/__tests__/channel-configuration.test.tsx` | 修改 | 追加 3 用例退出确认回归 |

> 提交纪律：本会话未执行任何 git 写操作。并发会话已将 Phase 2/3 改动纳入 `91c22cf46`/`c41cb03`/`e79e7c634`。Phase 5 的 3 个新文件仍为 `??`、2 个修改文件仍为 ` M`，未混入并发提交。最终提交须由用户授权并按精确路径 `git add`。
