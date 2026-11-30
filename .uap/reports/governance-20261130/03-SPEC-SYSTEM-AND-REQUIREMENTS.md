# 统一规范体系与 Requirement 完整清单（Phase 3）

> 基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` ｜ 2026-11-30

## 1. 唯一权威来源

| 规范对象 | 唯一权威定义 | 引用方 |
| --- | --- | --- |
| 32 份规范 | `.uap/config/specification-registry.yaml` + 对应 `.md` | `SPECIFICATION-INDEX.md`（由 `tools/generate-index.mjs` 生成）、`status-engine`、各校验器 |
| 权限策略 | `.uap/config/permission-policy.yaml` | `runtime/policy-engine/index.mjs` |
| 校验器注册 | `.uap/config/validator-registry.yaml` | `validators/index.mjs` |
| 工作流 | `.uap/config/workflow-registry.yaml` | `runtime/orchestrator`、`workflows/index.mjs` |
| 状态判定 | `.uap/runtime/status-engine/index.mjs` 的 `computeFinalStatus()`（纯函数） | CLI status / SPECIFICATION-INDEX / FINAL-STATUS / 最终门禁同源 |

每份规范含强制章节：`标准编号`/`规范目标`/`强制性要求`/`执行流程`/`对应执行器`/`对应验证器`/`输入输出`/`失败处理`/`验收条件`/`证据要求`/`依赖标准`/`Uter 落地细则`。

## 2. Requirement 清单（538 条）

数据源：`.uap/reports/REQUIREMENT-TRACEABILITY-MATRIX.json`，字段完整（requirement_id、original_text、specification_id、code_locations、test_cases、acceptance_criteria、behavior_assertions、evidence、evidence_refs、implementation_status、verification_status/state、blockers 等）。

| 指标 | 数值 |
| --- | --- |
| 规范数 | 32 |
| Requirement 总数 | 538（强制性 402 + 验收 136） |
| 发现测试用例 | 203 |
| implementation_status=IMPLEMENTED | 538 |
| verification_status=VERIFIED | 129 |
| verification_status=NOT_VERIFIED | 409 |
| reason=REAL_BEHAVIOR_ASSERTION（独立证据） | 129 |
| reason=PROBE_SHARED_EVIDENCE（共享证据不成立） | 409 |

### 状态口径说明（重要）

状态引擎 `uap status` 显示 `0/538 verified`、`409 条无 evidence record`，与矩阵内 129/409 的分布并不矛盾：
- 矩阵的 129 条 VERIFIED 证据绑定在旧批次 `UAP-EXEC-...065203` / HEAD `8421ea09`；
- 当前执行身份已变为新 HEAD `4e27ea814`（并发会话提交）与新 execution；
- `isCurrent()` 要求 execution_id + git_head + 指纹 + exit_code 全等，故旧证据在当前批次一律不计。

这是 **fail-closed 的正确行为**，不是缺陷。禁止把 409 条 `PROBE_SHARED_EVIDENCE` 改判 VERIFIED——它们是"共享套件不能作为单条需求独立证据"的真实判定。

## 3. 状态可追溯性

- `computeFinalStatus()` 为纯函数，不读历史卡片、不写文件，杜绝改状态字段造 PASS。
- 证据绑定四元组：`execution_id` + `git_head` + `worktree_fingerprint` + `environment_fingerprint`；任一漂移即失效。
- 执行账本为 append-only（`executions.jsonl` + `execution-closures.jsonl`），中断执行标记 `SUPERSEDED`，不伪造在跑状态。

## 4. 本阶段结论

规范体系本身完整一致，无需新增/合并规范。Requirement 清单真实、字段完整、状态语义正确。剩余工作属于证据链重生成（Phase 4/8），不是规范内容缺失。
