# UDS8 全站迁移报告（Phase 2–3 + Phase 6）

> 执行时间：2026-11-30 13:32–13:45 GMT+8 · 分支 `main`
> 基线 HEAD：`073e7d2c6d9e94d5625bdd59ed210f9a0f8f9996`；最终观测 HEAD：`684e0affa…`
> 用户授权：Phase 6 全站 UDS8 迁移（本次明确重新授权，覆盖 11-24 凭证中的 `USER_AUTHORIZED_DEFERRED` 时点状态）。

## 1. 结论

| 维度 | 状态 | 依据 |
|---|---|---|
| Token 真源唯一（Phase 2） | VERIFIED | C01/C04/C05/C06/C07/C16 全绿；383 tokens 在 tokens.ts/tokens.css 零缺失 |
| 组件体系（Phase 3） | VERIFIED（实现维度） | C08 65 组件、C11 单一渐变 owner、C13 色系隔离、C16 无第二套 token |
| 全站页面迁移（Phase 6） | PARTIALLY_VERIFIED | 既有证据 `PHASE6-MIGRATION-EVIDENCE.md`（86/86 场景，1 FIXED/1 PARTIAL_FIX/173 例外）绑定旧 HEAD `110baf149`；当前 HEAD 增量验证通过，但未在当前 HEAD 重跑全量浏览器审计 |

## 2. Phase 2 Token 真源核对

| 项 | 实测 |
|---|---|
| TOKEN-MANIFEST | v8.0.0，383 tokens，status=ACCEPTANCE_READY |
| tokens.ts 缺失 token | 0 |
| tokens.css 缺失 token | 0 |
| Light/Dark | 230 themed tokens × 2，全部同名（C05/C07）|
| 对比度 | C09 实算 2002 渐变采样 + 40 syntax + 16 text + 6 brand-solid，全部 ≥4.5:1 |
| 生成同源 | 全部产物由 `registry/build.mjs` 生成；本次重跑后同源一致 |

结论：无第二套 Token 真源；业务页面无硬编码设计系统数值被 C16/C11 捕获。

## 3. Phase 3 组件体系核对（双维度状态口径）

发现 web 与 docs 两个组件注册表的状态维度不同（用户指出的"口径不清晰"问题）：

| 注册表 | 状态字段 | 值 | 维度含义 |
|---|---|---|---|
| `web/src/design-system/component-registry.json` | `status` | 65/65 `ACTIVE` | 组件实现活跃度（singleImplementationRoot=true）|
| `docs/design-system/COMPONENT-REGISTRY.json` | `implementation_status` | `EXISTS_PRE_6` | UDS8 迁移起点 |
| `docs/design-system/COMPONENT-REGISTRY.json` | `migration_status` | `PENDING_VISUAL_FREEZE` | UDS8 迁移/视觉验收状态 |

这两个维度并存是设计意图，不是数据错误；但命名不够直观。**未篡改**：这些状态由 `build.mjs:315/342` 硬编码且受 C15/C14/C18 保护，手改即制造 PASS。正确处置=在验收报告中明确双维度含义（本报告 §3），不改写字段。

组件实现证据由 C08/C11/C13/C16 + `components:registry:check` 覆盖，65 组件实现合规。

## 4. Phase 6 全站迁移核对

### 4.1 真实路由清单（从代码提取，非菜单推算）

- `web/src/routes/` 下 79 个真实路由文件 + 1 个测试文件 = PAGE-REGISTRY `route_files=80`。
- `routeTree.gen.ts` 含 153 个 path 定义（含布局/嵌套路由的真实 URL pattern）。
- `comm` 比对：实际路由文件与 PAGE-REGISTRY 完全一致，无遗漏、无幽灵路由。
- 口径提示：PAGE-REGISTRY 把 `public-routes-render.test.tsx` 也计入 route_files，测试文件不应算"真实页面路由"——记录为口径瑕疵，非迁移缺陷。

### 4.2 增量验证（当前 HEAD）

| 命令 | 退出码 | 结果 |
|---|---|---|
| `bun run design:8:check` | 0 | C08 路由/组件计数一致、C21 真实页面回归 PASS、22/22 |
| `bunx vitest run src/routes/__tests__/public-routes-render.test.tsx` | 0 | 3/3 PASS（真实路由树渲染，无 route-id 错配）|

### 4.3 未覆盖 / BLOCKED（如实记录）

- 既有 86/86 场景决策数据（`audit/comprehensive/audit-data.json` 30MB、88 截图）绑定旧 HEAD `110baf149`；当前 HEAD 未重新执行全量浏览器 computed-style 审计。
- 因此 Phase 6 整体只能标记 `PARTIALLY_VERIFIED`：规范/代码/增量门禁层已验证，全量浏览器审计层绑定历史 HEAD。

## 5. 授权状态矛盾（如实记录，不篡改）

`docs/design-system/audit/USER-ACCEPTANCE-EVIDENCE.json::phase6_migration` 记录 `USER_AUTHORIZED_DEFERRED`（11-24 暂缓）。本次用户消息明确重新授权启动 Phase 6/8。本任务以本次用户消息为准执行；凭证为 append-only 历史证据，**未改写**，时点差异记录于此。

## 6. 变更文件

本阶段无业务代码改动；仅生成器重跑刷新注册表 `generated_at`。结论与口径写入本报告。
