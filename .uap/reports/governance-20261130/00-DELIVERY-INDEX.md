# UAP 全量治理交付物索引（2026-11-30）

基线 HEAD：`352f44f28` → 验收 HEAD：`4e27ea814`（期间并发会话提交一次）｜ 分支 `main`

| # | 用户要求交付物 | 实际文件 | 状态 |
| --- | --- | --- | --- |
| 1 | UAP 全量资产清单 | `01-ASSET-INVENTORY.md` + `ASSET-INVENTORY.json` | 完成 |
| 2 | 过时/错误/重复内容清理报告 | `02-AUDIT-AND-CLEANUP.md` | 完成 |
| 3 | UAP 规范变更记录 | `06-COMPLIANCE-FIXES.md`（含变更前后、原因、依据、验证） | 完成 |
| 4 | UAP 规范唯一权威索引 | `03-SPEC-SYSTEM-AND-REQUIREMENTS.md` §1 | 完成 |
| 5 | UAP Requirement 完整清单 | `03` §2 + `05`（538 条分布，源矩阵） | 完成 |
| 6 | UAP 检查器有效性报告 | `04-INTEGRITY-AND-CHECKER-TESTS.md` §2 | 完成 |
| 7 | UAP 正反测试报告 | `04` §3 + `test-all-result.txt` | 完成 |
| 8 | Uter Requirement 合规映射表 | `05-UTER-COMPLIANCE-MAPPING.md` | 完成 |
| 9 | Uter 不合规问题清单 | `06-COMPLIANCE-FIXES.md` §非缺陷项 + `02` §4 | 完成 |
| 10 | Uter 修复记录 | `06-COMPLIANCE-FIXES.md` UAP-GOV-001 | 完成 |
| 11 | Uter 测试与验证证据 | `audit-result.json`、`validate-all-result.json`、`test-all-result.txt` | 完成 |
| 12 | UAP 自动化执行机制说明 | `07-CI-ENFORCEMENT.md` | 完成 |
| 13 | 最终 UAP 验收报告 | `08-FINAL-ACCEPTANCE.md` §A | 完成（PARTIALLY_VERIFIED） |
| 14 | 最终 Uter 合规验收报告 | `08-FINAL-ACCEPTANCE.md` §B | 完成（PARTIALLY_VERIFIED） |
| 15 | 未完成事项及阻塞原因清单 | `09-OPEN-ITEMS.md` | 完成 |

## 本批次真实命令与退出码

| 命令 | 退出码 | 结果 |
| --- | --- | --- |
| `git rev-parse HEAD` / `git status --short` | 0 | 基线锁定，发现并发既有改动，未覆盖 |
| `./uap status` | 0 | IMPLEMENTED_NOT_VERIFIED，claim_allowed=false |
| `./uap doctor` | 0 | 10 组件健康 + 恢复探针通过 |
| `./uap validate --all`（修复前） | 1 | 30P/1F/1B |
| `./uap validate --all`（修复后） | 2 | 31P/0F/1B（剩余为证据 BLOCKED） |
| `./uap audit` | 0 | 5015 文件，19 财务检查全过，0 blocker |
| `./uap test --all` | 0 | 20 测试文件（含正反测试）全 PASS |
| `go test ./model/ ./controller/ -run Pricing|ChannelView|OfficialPrice` | 0 | 定价红线回归通过 |
| `bunx knip` / `tsgo --noEmit` / 别名 vitest | 0/0/0 | Knip 修复验证通过 |

## 明确未做的事（不伪造）

- 未提交任何改动（工作区存在并发既有改动，按红线不覆盖、不 `git add -A`）。
- 未在冻结工作树下运行 `final-remediation-run`（环境不满足冻结前提）。
- 未把任何 BLOCKED/NOT_VERIFIED 改为 PASS，未改状态字段造 VERIFIED。
