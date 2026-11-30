# UDS8 全项目清理报告（Phase 0–1）

> 执行时间：2026-11-30 13:21–14:20 GMT+8 · 分支 `main` · 工作目录 `/Users/lincolnhu/uter`
> 基线 HEAD：`073e7d2c6d9e94d5625bdd59ed210f9a0f8f9996`（Phase 0，`git fetch origin main` 后本地=远端，0/0）
> 最终观测 HEAD：`684e0affa84290517526a4627c54e98a36323fc1`（执行期间并发会话持续提交，见 §6）
> 用户授权：Phase 6 全站迁移、Phase 8 全量视觉回归、UDS3 兼容边界退役，均明确授权，不再作为待决策项。

## 1. 结论

**Phase 0 = FULLY_VERIFIED；Phase 1 = FULLY_VERIFIED**（DS7 命名根因修复 + 失效引用修复 + 7.0 注释纠正 + 负向测试固化）。

未篡改任何门禁保护字段（`accepted=false`、`Phase 6 NOT_STARTED`、38 模块 `IMPLEMENTED/PARTIAL`）。

## 2. Phase 0 基线快照

| 项 | 实测值 |
|---|---|
| 本地 HEAD / origin/main | `073e7d2c6…` / `073e7d2c6…`（0 ahead / 0 behind）|
| 工作区状态 | 43+ 并发会话未提交改动（13:00–13:25 UDS8 口径统一）+ 30+ db 备份未跟踪 |
| 设计系统版本 | UDS 8.0.0，`status=ACCEPTANCE_READY` |
| Token 真源 | `TOKEN-MANIFEST.json` 383 tokens |
| 组件注册 | web 65 ACTIVE / docs 65 |
| 真实路由 | `web/src/routes/` 79 路由文件 + 1 测试文件；`routeTree.gen.ts` 153 path 定义；PAGE-REGISTRY `route_files=80` |
| 视觉基线 | `VISUAL-BASELINE.json` 15 场景 FROZEN |
| 验收模块 | `ACCEPTANCE-MATRIX.json` 38 模块 |

## 3. Phase 1 真实缺陷与修复

| # | 缺陷 | 修复 | 文件 |
|---|---|---|---|
| 1 | 生成器输出 `DS7_*` 五个旧导出；C06 反向要求 `DS7_TOKENS` | 生成器统一 `DS8_*`；C06 改断言 `DS8_TOKENS` 并拒绝 DS7_* | `docs/design-system/registry/build.mjs`、`web/scripts/check-design-system-8.0.0.mjs` |
| 2 | 生成产物 `runtime/tokens.ts` 含 DS7_* 导出 | 重跑生成器（非手改生成文件），DS7 残留归零 | `docs/design-system/runtime/tokens.ts` |
| 3 | `brand-colors.ts` 两处引用已删除的 `UDS-8.0.0-MIGRATION-REPORT` | 改指向真实存在的 `PHASE6-MIGRATION-EVIDENCE.md` | `web/src/design-system/tokens/brand-colors.ts` |
| 4 | `sync-design-showcase.mjs` 称"7.0 生成器薄包装"、G07 报错"7.0 生成器" | 改为"唯一生成入口 build.mjs"/"UDS 8.0.0 生成器" | `web/scripts/sync-design-showcase.mjs` |
| 5 | 7.0/6.0 注释残留（theme.css 3 处、primitives.css 2 处、verify-contrast 1 处、brand-colors 1 处） | 逐条核对数值未变，仅更新版本表述 | 对应 4 文件 |
| 6 | C20 无法拦截 DS7_* 导出、失效文档引用、旧生成器引用（用户指出的盲区） | 扩展 legacyScan：DS7 导出符号检测、失效报告引用检测（带元描述豁免）、CONTEXT 加"生成器"、跨行授权句豁免 | `web/scripts/check-design-system-8.0.0.mjs` |
| 7 | 无"新生成文件不得含 DS7 导出"的固化测试 | 新增 4 用例守卫测试 | `web/src/design-system/__tests__/uds8-generator-naming.test.ts`（新增）|

## 4. 验证证据（实际命令 + 退出码）

| 命令 | 退出码 | 结果 |
|---|---|---|
| `bun run design:8:check` | 0 | 22/22 PASS，C20 扫 3489 文件 0 旧引用 |
| 负向：注入 `DS7_TOKENS` 导出 | 1 | C06+C20 均 FAIL，正确拦截 |
| 负向：注入 `UDS-8.0.0-MIGRATION-REPORT` 引用 | 1 | C20 FAIL（deleted-doc-ref） |
| 负向：注入 `7.0 生成器` | 1 | C20 FAIL（旧版本引用） |
| 负向：注入无授权上下文的 `UDS 3.0 runtime compatibility boundary` | 1 | C20 FAIL（未误放宽） |
| `bun run typecheck` | 0 | tsgo 通过 |
| `bunx vitest run src/design-system/__tests__/` | 0 | 15 文件 153 测试 PASS |
| 新增守卫测试单独跑 | 0 | 4/4 PASS |
| `bun run lint:design:strict` | 0 | 1389 文件零违规 |
| `node docs/design-system/registry/build.mjs` | 0 | 383 tokens / 80 routes / 65 components，DS7 残留 0 |

## 5. 变更文件

- 本任务实际改动（工作区未提交）：`check-design-system-8.0.0.mjs`、`sync-design-showcase.mjs`、`verify-contrast.mjs`、`brand-colors.ts`、`primitives.css`、`theme.css`、新增 `uds8-generator-naming.test.ts`。
- 已随并发提交入库（HEAD 中）：`build.mjs`、`runtime/tokens.ts` 的 DS7→DS8 改动。
- 生成器重跑刷新了 7 个注册表 / 38 规范 / Showcase 的 `generated_at` 时间戳；并发会话的 `RETIREMENT=EXECUTED` 文案因生成器模板同源而未丢失。

## 6. 授权与未覆盖

- 授权范围：仅 Phase 1 缺陷修复；未删除任何仍有消费者的兼容代码；未改门禁状态字段；未碰并发 WIP。
- 未覆盖：`build.mjs` 与 `tokens.ts` 的改动由并发会话提交，归属记录在本报告；不重复提交。
- 剩余风险：并发会话持续提交导致 HEAD 漂移，所有证据绑定 Phase 0 基线 HEAD + 最终观测 HEAD 双记录。
