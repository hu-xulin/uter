# UDS 过时/错误内容与引用梳理及 UDS8 口径统一报告

> 执行时间：2026-11-30 13:00–13:25 GMT+8 · 工作目录 `/Users/lincolnhu/uter` · 分支 `main`
> 基线 HEAD：`6cc43672f143fe8935890ccef9a7e49df4f405a0`（会话期间并发会话持续提交；本次为纯文档修订，未提交）
> 用户裁决：梳理 UDS 中过时/错误的文件、文档内容与引用，全部按最新 UDS8 执行；范围含验收报告口径统一。

## 1. 结论摘要

| 项 | 结论 |
|---|---|
| UDS8 核心规范（Token/模块/注册表/生成器） | **无过时或错误**——修订前后 `design:8:check` 均 22/22 PASS |
| 过时描述（可改，已改） | AGENTS.md 3 处、38 个规范模块、DEPRECATED-REGISTRY policy、build.mjs 模板 2 处——把"旧边界待授权保留"更新为"已授权退役、全部按 UDS8 执行" |
| 验收报告口径（已统一） | 明确 11-16 版为门禁锚定权威报告；11-24 版为历史快照；后续完成项指向独立证据，不改写历史结论 |
| 门禁刻意状态（不可改，未动） | `accepted=false`、`Phase 6 NOT_STARTED`、38 模块 `IMPLEMENTED/PARTIAL`——手改触发 C14/C15/C18 失败，属造假 |
| 检查器盲区旧版本记录 | `.workbuddy/memory/` 历史日志中的 7.0/v1.2 为 append-only 历史，非 UDS 现行文件，未改 |

## 2. 权威口径确认（依据文件与证据）

1. `AGENTS.md:176/189/379`：UDS 8.0.0 唯一权威，`ACCEPTANCE_READY`、`accepted: false`，不得宣称最终接受。
2. `docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md:13-15,36`：UDS 8.0.0 唯一现行设计系统与执行依据；颜色语义层 `--ds-*` bridge 为新 UI 唯一运行时权威。
3. `docs/design-system/audit/UDS8-RETIREMENT-EXECUTION-EVIDENCE.md:6-7,18`：**用户裁决"全部按照 UDS8 执行"**；`RETIREMENT=EXECUTED`、`VERIFICATION=PASS`；明确把"规范生成器的合规 NOT_STARTED 状态"排除在退役范围外，禁止手改。
4. `docs/design-system/audit/PHASE6-MIGRATION-EVIDENCE.md:10,30`：Phase 6 `PARTIALLY_VERIFIED`，技术工作闭合；规范文本 `Phase 6 NOT_STARTED` / `verification=PARTIAL` 是生成器硬编码的合规状态，非缺陷。
5. `docs/design-system/audit/UDS8-FINAL-ACCEPTANCE-SIGNATURE.json`：`signer=胡旭林`、`system_status=ACCEPTANCE_READY`、`accepted_field=false (gate-protected, unchanged)`。
6. `web/scripts/check-design-system-8.0.0.mjs:105-140`：C20 旧版本零残留检查及其豁免规则——只有同时含精确短语 `UDS 3.0 runtime compatibility boundary` 与 `ADR-0002`/`明确授权迁移` 的行才被豁免；C03 禁止占位词；C15 锁定状态字段。

**判定要点**：退役证据证明"授权已发生并执行完毕"，故原描述"待所有者授权迁移"确属过时；但状态字段是门禁刻意保护值，两者必须分开处理。

## 3. 逐项问题清单与修复

### P1-A 过时描述：旧边界"待授权保留"（已修复，43 文件）

- **证据**：`AGENTS.md:176/189/379`、38 个 `NN-*-STANDARD.md` 第 15 行、`DEPRECATED-REGISTRY.json:6`、`registry/build.mjs:405/488` 均写"UDS 3.0 runtime compatibility boundary 按 ADR-0002 保留，直至授权迁移"；与退役证据 `RETIREMENT=EXECUTED` 冲突。
- **修复**：统一改为"已按 ADR-0002 于 2026-11-25 获授权并完成行为/视觉/兼容验证后退役（RETIREMENT=EXECUTED），全部按 UDS 8.0.0 执行"。英文表述对应改为 "was retired on 2026-11-25 after ... (RETIREMENT=EXECUTED); all UI follows UDS 8.0.0"。
- **门禁安全**：所有改写保留 C20 豁免短语 `UDS 3.0 runtime compatibility boundary` + `ADR-0002`，避免被旧版本扫描误判；不含 C03 占位词。
- **生成同源**：同时改 `build.mjs` 模板，重跑生成器不会回退旧描述。已验证模板与 38 产物、DEPRECATED-REGISTRY 三处均含新文案且无旧描述残留。

### P1-B 验收报告口径不统一（已修复）

- **证据**：`AGENTS.md:99/379`、`registry/build.mjs` 检查器 C17、`.uap/tools/*`、`docs/adr/0002` 均锚定 `UDS-8.0.0-FINAL-IMPLEMENTATION-AND-ACCEPTANCE-REPORT.md`（11-16）；同时存在 `UDS-8.0-FINAL-ACCEPTANCE-REPORT.md`（11-24，PARTIAL_PASS，19 章）且其 §0 把"退役授权"列为未达成——与 11-25 退役完成事实形成时点矛盾。
- **修复**：两份报告顶部各加"口径定位"说明：
  - 11-16 版 = 唯一权威实施与验收报告（C17/`AGENTS.md` 锚定），状态字段受 C14/C15/C18 保护；后续退役/Phase 6/签名证据独立列出。
  - 11-24 版 = 补充深度审计的历史快照，`PARTIAL_PASS` 原样保留不追改；其待办完成项指向退役与 Phase 6 证据。
- **原则**：历史结论不改写（证据纪律），以指针方式说明后续状态，两份报告不互相覆盖。

### P2-C 检查器盲区旧版本记录（未改，非缺陷）

- `.workbuddy/memory/2026-10-30.md`、`2026-11-16.md`、`MEMORY-detail.md:408` 中的 v1.2/7.0 为 append-only 历史日志与已归档条目；`MEMORY.md:18/135-137` 已明确"UDS 8.0.0 唯一权威、以 AGENTS.md 为准"的口径纠正。不属于 UDS 现行文件或引用，按历史证据纪律不改。

### P0-不可动 门禁刻意状态（未改，正确）

- `accepted=false`、`38 模块 IMPLEMENTED/PARTIAL`、`Phase 6 NOT_STARTED` 由 `build.mjs:392/395/561` 硬编码，受 C14/C15/C18 保护；用户签名亦保持 `accepted_field=false`。手改将触发门禁失败 = 造假。本次严格未触碰。

## 4. 修复前后差异

| 维度 | 修复前 | 修复后 |
|---|---|---|
| 旧边界描述 | 待授权保留（与退役证据冲突） | 2026-11-25 已授权退役 + RETIREMENT=EXECUTED + 全部按 UDS8 |
| 描述载体 | AGENTS.md 3 + 38 模块 + 2 报告引用 + registry 2 | 同源更新；生成器与产物一致 |
| 报告关系 | 两份"最终报告"并列，口径不明 | 权威报告 + 历史快照 + 后续证据指针，层级清晰 |
| 状态字段/数值 | 未变 | 未变（diff 仅描述文字） |
| 变更规模 | — | 43 文件，53 插入 / 50 删除 |

## 5. 测试与门禁证据

| 命令 | 退出码 | 结果 |
|---|---|---|
| `cd web && bun run design:8:check` | 0 | `VERDICT PASS · 22/22 checks · 0 errors`（修订前 22/22、修订后两次复验均 22/22）；C03 49 md 0 占位词、C20 3487 文件 0 旧引用、C15 状态未误标 |
| `cd web && bun run lint:design:strict` | 0 | 通过，扫描 1389 文件，字号/行高/圆角/投影/颜色零违规 |
| `cd web && bunx vitest run src/design-system/__tests__/` | 0 | 15 文件 / 153 测试全 PASS |
| 生成同源检查（node 脚本） | 0 | build.mjs / 00-OVERVIEW / DEPRECATED-REGISTRY 均含 `RETIREMENT=EXECUTED`，旧描述残留 = false |
| 内部链接有效性检查（node 脚本） | 0 | 49 个 md，失效相对链接 0 |

## 6. 未验证 / 剩余风险

1. 未重跑 `node docs/design-system/registry/build.mjs` 全量生成器——因其会刷新 `generated_at` 时间戳并重写产物，产生与本次"仅改描述文字"无关的大范围 diff；改以同源字符串验证确认产物与模板一致。如需完整重生成，应在独立授权后执行并复核差异。
2. 并发会话 WIP（controller/service/web/src 多个文件、`docs/design-system/audit/syntax-validation.json`、30+ 数据库备份）全程未触碰；本次改动与之隔离。
3. 工作区未提交；用户如要求提交，需单独授权并逐项复核暂存区，避免混入并发 WIP。

## 7. 最终状态

- 过时描述清理：**FULLY_VERIFIED**（门禁实测 + 同源验证）
- 验收报告口径统一：**FULLY_VERIFIED**（双报告指针 + 门禁复验）
- 状态字段完整性：**FULLY_VERIFIED**（C15 PASS，diff 仅文字）
- 整体：文档层按 UDS8 口径统一完成；未改任何门禁保护字段与业务代码。
