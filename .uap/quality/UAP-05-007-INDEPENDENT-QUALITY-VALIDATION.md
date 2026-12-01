# UAP-05-007 — 独立质量验证与持续质量门禁规范

**编号：** UAP-05-007
**标准编号：** UAP-05-007
**名称：** 独立质量验证与持续质量门禁规范
**版本：** 1.0.0
**状态：** ACTIVE
**适用范围：** 约束 UAP-QE 的 5 类专职测试 Agent、4 条质量工作流、量化质量门禁与证据版本绑定；覆盖 Requirement Test Designer / Test Executor / Bug Hunter / Regression Guardian / Independent Quality Validator 五职责，以及 Workflow A/B/C/D 与 `.uap/tools/final-acceptance-gate.mjs` 的对接。执行器为 `quality.qe_validation`，验证器为 `quality.qe_validation_integrity`。
**关键级别：** P0
**依赖标准：** UAP-05-004、UAP-05-005、UAP-05-006、UAP-00-004

## 规范目标

本规范解决「自己写代码、自己写测试、自己证明自己正确」的独立性问题。它要求测试设计与测试验收独立于业务实现：Requirement Test Designer 只读需求原文独立生成预期，不得照抄实现；Independent Quality Validator 不得继承开发者的 PASS 结论，必须独立检查实现、测试有效性、断言质量、原始日志与证据-版本绑定，独立判定验收。它同时把量化质量指标纳入现有 Acceptance Engine，严格区分 PASS/FAIL/BLOCKED/NOT_IMPLEMENTED/NOT_TESTED/WAIVED，禁止把后三种转换成 PASS，并把全部测试证据绑定到当前 HEAD 与执行指纹。

## 强制性要求

1. 五类测试职责必须在 `.uap/config/agent-registry.yaml` 注册为明确 Agent，声明输入、输出、权限、执行条件与职责边界。
2. Requirement Test Designer 不得读取业务实现代码作为预期来源；违规视为独立性破坏，返回 FAIL。
3. Independent Quality Validator 不得直接继承开发者 `status=PASS`；必须独立重算断言与证据。
4. 四条质量工作流（A 需求驱动开发 / B 代码修改验证 / C Bug 自动修复 / D 持续质量监控）必须在 `workflow-registry.yaml` 注册且步骤可执行。
5. Bug 自动修复必须先生成失败回归测试，再修根因，再执行原始失败测试与新增异常测试，最后跨模块回归；顺序不可颠倒。
6. 量化门禁指标必须由机器从真实数据计算：追踪率 100%、等价类/边界值覆盖 100%、高风险异常流 100%、关键状态转换 100%、关键 2-way 100%、高风险 3-way 100%、关键分支 100%、关键语句 ≥95%、变异得分 ≥90%、历史 Bug 回归 100%、证据完整 100%。
7. 状态必须严格六分：PASS / FAIL / BLOCKED / NOT_IMPLEMENTED / NOT_TESTED / WAIVED；WAIVED 必须有范围、理由、期限、批准验证器。
8. 出现以下任一情况不允许需求 VERIFIED：缺必要测试、关键异常流未覆盖、关键测试未执行、证据不完整、测试结果与当前 HEAD 不一致、假阳性、关键 Bug 未修复、回归失败、独立验证失败、业务结果不符规范。
9. 所有测试证据必须绑定：Requirement ID、Test Case ID、Test Execution ID、Git Commit SHA、当前 HEAD、worktree fingerprint、测试环境、工具版本、数据版本、随机种子、执行时间、原始日志、断言结果、报告、执行者、独立验证者。
10. 代码变化后必须重新评估旧证据有效性，禁止沿用到新版本。
11. UAP 原有状态引擎、权限策略与证据规则不得因引入 UAP-QE 而降低；最终状态仍由 `computeFinalStatus` 依据真实证据计算。
12. 高成本测试可分层安排，但不得永久跳过；不得因 CI 时间限制删除或跳过失败测试。

## Uter 落地细则

- 五类 Agent 映射到现有实现：Designer → `.uap/engines/qe/index.mjs` 的 `designScenarios()`；Executor → `runDeepTests()`；Bug Hunter → `blindSpotScan()`；Regression Guardian → `regressionGuard()`；Independent Validator → `.uap/validators/qe/index.mjs`，均复用 `.uap/runtime/agent-runtime/index.mjs` 的权限校验。
- Workflow A/B/C/D 复用 `uap-defect-repair` 的既有重试上限 3 次、`preserve_user_changes: true` 与沙箱机制，不新建修复框架。
- 门禁对接：`.uap/tools/final-acceptance-gate.mjs` 新增对 `.uap/reports/QE-TRACEABILITY.json`、`QE-DEEP-TEST.json`、`QE-MUTATION.json` 的真实性复算，任何指标不达标即 `claim_allowed=false`。
- 证据绑定复用 `runtime/status-engine/execution.mjs` 的 `currentExecution()` 与 `runtime/evidence-engine/manifest.mjs` 的 `verifyEvidenceManifest()`，禁止另建证据索引。
- 当前 HEAD 的既有事实：`uap status` 显示 0/538 需求在当前 HEAD 有有效证据、runtime 31/32 验证器通过、open P1=1。本规范实施后这些数字必须由真实执行重新计算，不得手工改写。

## 执行流程

1. 需求进入 → Requirement 分析 → 业务规则提取 → 风险分级 → 测试场景生成 → 设计独立审查 → 开发任务 → 开发执行 → 自动验证 → 独立验收 → 证据归档（Workflow A）。
2. 每次代码修改 → 识别变更文件 → 受影响模块 → 关联 Requirement → 受影响场景 → 单元/集成/异常/回归测试 → 按风险 E2E → 独立验证（Workflow B）。
3. 发现 Bug → 记录 → 复现样本 → 根因 → 失败回归测试 → 修根因 → 原始失败测试 → 新增异常测试 → 关联模块 → 全局回归 → 独立验证 → 更新证据与 Bug 注册表（Workflow C）。
4. 定期 → 覆盖率/历史 Bug/未覆盖异常/模糊/组合/变异/依赖升级/稳定性/长期运行 → 质量趋势报告（Workflow D）。
5. Independent Validator 独立检查 assertion 有效性、原始日志、HEAD 绑定，独立判定。
6. 最终状态由 `computeFinalStatus` 计算，未达标保持未完成。

## 对应执行器

- 执行器 ID：`quality.qe_validation`
- 实现路径：`.uap/engines/qe/index.mjs`
- 接口约定：`health(ctx)`、`execute(task, ctx)`；导出 `independentReview()`、`gateStatus()`。
- 权限：`uap-qe-validator-agent` 的 `project_read / evidence_write`；不得拥有 `project_write`，确保独立性。

## 对应验证器

- 验证器 ID：`quality.qe_validation_integrity`
- 实现路径：`.uap/validators/qe/index.mjs`
- 检查项：`[agent_independence, workflow_completeness, gate_metrics, evidence_binding, no_status_forgery]`
- PASS 仅在 executed=true、exit_code=0、无 BLOCKER 且独立性检查通过时成立。

## 输入和输出

| 类型 | 名称 | 说明 |
| --- | --- | --- |
| 输入 | `requirement_rows` | 当前 Requirement 矩阵 |
| 输入 | `qe_reports` | QE-TRACEABILITY / QE-DEEP-TEST / QE-MUTATION |
| 输入 | `evidence_manifest` | `.uap/reports/EVIDENCE-INDEX.json` |
| 输入 | `current_execution` | 当前执行绑定 |
| 输出 | `QE-GATES.json` | 量化门禁逐项真实计算 |
| 输出 | `validatorResult` | 独立验证结论 |
| 输出 | `final_status` | 由 computeFinalStatus 计算 |

## 失败处理

1. 独立性破坏（Designer 读实现 / Validator 继承 PASS）→ FAIL，保留证据，不接受自证。
2. 门禁不达标 → `claim_allowed=false`，需求不得 VERIFIED。
3. 证据版本不一致 → NOT_VERIFIED，重新执行。
4. 状态伪造（BLOCKED/NOT_TESTED 改 PASS）→ BLOCKER，阻断验收。
5. permission_denied / unrecoverable → 按 failure_policy fail-closed。

## 验收条件

1. Requirement 测试追踪率 100%。
2. 已执行测试证据完整率 100%。
3. 独立验证真实执行。
4. 不存在 BLOCKED/NOT_TESTED/NOT_IMPLEMENTED 被转换为 PASS。
5. Uter 按升级后的 UAP-QE 执行。

## 证据要求

- 独立验证证据必须记录验证者 Agent ID、检查项、检查命令、exit_code、原始输出与判定理由。
- 门禁证据必须记录每项指标的分子、分母、计算来源与当前 HEAD。
- 证据不可覆盖、失败证据不可删除；状态迁移受 TASK_TRANSITIONS 约束。

## 依赖标准

- UAP-05-004（质量门禁规范）
- UAP-05-005（测试需求追踪与测试场景注册规范）
- UAP-05-006（深度测试与异常探索规范）
- UAP-00-004（证据与状态管理规范）
