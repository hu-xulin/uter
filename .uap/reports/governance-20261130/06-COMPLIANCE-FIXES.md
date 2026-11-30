# Uter 不合规问题修复记录（Phase 6）

> 基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` ｜ 2026-11-30
> 原则：针对根因、修一个验一个、不删测试、不放宽断言、不伪造 PASS。

## 问题 UAP-GOV-001（P1）

- **对应 Requirement**：UAP-04-003（依赖管理）/ validator `development.dependency_integrity`
- **文件与位置**：`web/src/features/channels/constants.ts:51-61`
- **问题描述**：Knip `duplicate exports` FAIL，`yarn/bun knip` exit=1，阻塞 `./uap validate --all`（30/32）。
- **根因分析**：`NEW_API_COMPATIBLE_CHANNEL_TYPES` 是带 `@deprecated` 的向后兼容别名，原写法 `export const B = A`（两个 const 指向同一值）被 Knip 判为重复导出。别名有测试 `channel-identity-isolation.test.ts` 引用，不能删除；裸加豁免违反"不靠豁免造 PASS"红线。
- **修复方案**：改用 ES re-export 语法 `export { UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES as NEW_API_COMPATIBLE_CHANNEL_TYPES }`。这是真正的别名语义（引用相等），Knip 识别为 alias 而非 duplicate，无需豁免、不删测试、不改测试预期。
- **修改内容**：仅该文件 1 处别名声明形式 + 补充 JSDoc 说明；未改任何业务数值、渠道类型集合或功能。
- **测试用例与结果**：
  - `bunx knip` → exit 0（修复前 exit 1）
  - `tsgo --noEmit -p tsconfig.json` → exit 0
  - `vitest run channel-identity-isolation.test.ts` → 3/3 PASS
  - `./uap validate --all` → fail 由 1 降为 0（30P/1F/1B → 31P/0F/1B）
- **状态**：FIXED / VERIFIED（代码级修复 + 独立回归证据）。

## 非缺陷项（不修复，如实记录）

| 项 | 判定 | 依据 |
| --- | --- | --- |
| `cross_platform.web_integrity` BLOCKED | 非代码缺陷 | build/test 证据绑定旧批次；并发会话持续改 HEAD/指纹，工作树不可冻结，无法在当前批次重跑收敛。属 ENVIRONMENT_UNAVAILABLE，不得伪造 PASS。 |
| 538 需求当前批次 0 verified | 非缺陷 | fail-closed 正确行为：旧批次证据不可复用；409 条共享证据被正确判 NOT_VERIFIED，不得改判 VERIFIED。 |
| ADR-0002 失效链接 | 历史残留 | 位于标注 HISTORICAL 的历史报告，按"历史报告只追加更正不改写"保留。 |
| 审计 24 条 findings | 全 INFO | 代码存在性/锚点计数探测，0 blocker；`Math.floor` 命中均为注释或测试，实际金额走 `toPayAmount` 保精度，符合红线。 |

## 未解决项（阻塞，非本阶段可修）

- `cross_platform.web_integrity`：需在工作树可冻结的环境下单批重跑 `./uap build` + `./uap test --all` 生成当前批次绑定证据。当前并发写入环境不满足前提。
