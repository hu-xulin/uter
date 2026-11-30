# UDS8 遗留问题报告

> 执行时间：2026-11-30 14:20 GMT+8 · 基线 HEAD `073e7d2c6…` / 最终观测 HEAD `684e0affa…`
> 用途：按用户要求逐项记录未关闭项、未覆盖范围、不能自动处理事项。

## 1. 全量门禁 3 个 FAIL（均归因并发会话 WIP，非本任务改动）

| 检查项 | 失败内容 | 归因 | 处置 |
|---|---|---|---|
| 格式检查 | `src/components/ui/__tests__/visibility-toggle-aria-pressed.test.tsx` 格式不符 | 并发会话新增文件（工作区 WIP）| 本任务未触碰；由并发会话提交 `b09f5484e` 修复 |
| 前端单测 | `channel-configuration.test.tsx > an operator without sensitive write permission can discover saved models and update routing`（1 failed / 3961 passed）| 渠道权限测试，属并发渠道 WIP 范畴；与设计系统改动无关 | 本任务未触碰；需渠道模块所有者确认 |
| 安全扫描 | `govulncheck:.` 编译错误 `controller/channel.go:1664:63: originChannel.Channel undefined` | 并发会话未完成的 Go 改动（工作区 `controller/channel.go` 为 M）| 本任务未触碰；需并发会话完成后重跑 |

本任务改动的 7 个文件全部通过各自的格式/类型/单测/门禁复验（见清理报告 §4）。全量门禁 11/14 PASS 的 3 个 FAIL 没有一项源于本任务。

## 2. Phase 8 视觉回归遗留（详见视觉回归报告）

1. 6 个组合 FAIL：pricing×2（C 类配置/认证态）、sign-in×2（C 类 Passkey 配置态）、rankings×2（D 类动态数据）——未自动更新基线，待固定服务配置后重比或走基线审批。
2. Dark 主题无基线（BLOCKED）。
3. 3 个新增视口（1280×800 / 768×1024 / 360×800）无基线（BLOCKED）。
4. 57+ 真实路由未纳入视觉用例（BLOCKED，需隔离栈固定数据种子）。
5. 理论 790 组合 vs 实际 44 基线，覆盖率约 5.6%——不满足全量 VERIFIED。

## 3. 时点与凭证遗留

1. 用户手写签名凭证 `UDS8-FINAL-ACCEPTANCE-SIGNATURE.json` 绑定 `fa5e1d5`；Phase 6 证据绑定 `110baf149`；当前 HEAD `684e0affa` 相差数百提交。已在各报告中如实记录，不把历史 HEAD 验证当作当前 HEAD 验证。
2. `USER-ACCEPTANCE-EVIDENCE.json::phase6_migration` 仍为 `USER_AUTHORIZED_DEFERRED`（11-24 时点）；本次用户消息重新授权 Phase 6/8，凭证为 append-only 历史未改写，时点差异已记录。
3. `accepted=false` / `Phase 6 NOT_STARTED` / 38 模块 IMPLEMENTED·PARTIAL 为门禁保护字段，未手改（手改=造假）。

## 4. 双维度状态命名（用户指出的问题 C）

web 注册表 `status=ACTIVE`（实现维度）与 docs 注册表 `implementation_status=EXISTS_PRE_6` / `migration_status=PENDING_VISUAL_FREEZE`（迁移维度）并存，语义不同但命名易混。已在迁移报告 §3 明确双维度含义；未改字段名（字段由生成器模板产出且受门禁保护）。如需统一命名，应单独授权并同步生成器模板+7 注册表+C08。

## 5. 口径瑕疵（记录不改）

- PAGE-REGISTRY `route_files=80` 含 1 个测试文件（`public-routes-render.test.tsx`），真实路由文件为 79。已在迁移报告 §4.1 记录；生成器扫描口径属既有实现，未擅自改。
- Phase 0 基线记录当时 HEAD `073e7d2c6`，执行期间并发会话推进 HEAD 至 `684e0affa`，证据采用双 HEAD 记录。

## 6. 未自动处理事项清单（按用户"不能自动处理"要求）

| 事项 | 原因 |
|---|---|
| 不更新视觉基线消除 6 个 FAIL | 用户明确禁止；且属 C/D 类需先固定配置 |
| 不创建 dark / 多视口基线 | 基线审批事项，未授权 |
| 不改门禁保护状态字段 | C14/C15/C18 保护，手改即造假 |
| 不修复并发 WIP 的 3 个门禁 FAIL | 红线：不覆盖用户未提交改动 |
| 不改写历史凭证/接受记录 | append-only 证据纪律 |
| 不提交/推送 | 用户本轮未授权 commit/push，且工作区有并发 WIP，提交会混入 |
