# UAP-05-005 — 测试需求追踪与测试场景注册规范

**编号：** UAP-05-005
**标准编号：** UAP-05-005
**名称：** 测试需求追踪与测试场景注册规范
**版本：** 1.0.0
**状态：** ACTIVE
**适用范围：** 约束 UAP 全部已注册 Requirement（当前基线 538 条，升级后以真实提取数为准）到测试策略、测试场景、风险等级与验收证据的双向追踪；覆盖 `.uap/reports/REQUIREMENT-TRACEABILITY-MATRIX.json`、`.uap/config/qe-registry.yaml`、`.uap/config/qe-scenarios.yaml` 与全部 `web/src/**/__tests__`、`*_test.go`、`.uap/tests/*.test.mjs` 测试资产。执行器为 `quality.qe_traceability`，验证器为 `quality.qe_traceability_integrity`。
**关键级别：** P0
**依赖标准：** UAP-05-001、UAP-05-002、UAP-01-001

## 规范目标

本规范把「测试」从交付末端活动提升为需求全生命周期的强制属性。每一条 Requirement 必须在进入开发前建立可机器校验的测试追踪关系，至少关联：功能测试、输入等价类测试、边界值测试、异常流测试、状态转换测试、参数组合测试、集成测试、回归测试、风险等级与验收条件。对高风险需求，按风险追加属性测试、模糊测试、故障注入、并发测试、变异测试、性能测试、安全测试或端到端测试。对不适用的测试类型必须写明理由与风险评估，禁止空着不写或套用统一模板。

同时建立统一测试场景注册机制：每个场景具有全局唯一 ID，关联 Requirement ID、模块、功能、风险等级、测试类型、前置条件、输入数据、执行步骤、预期结果、实际结果、自动化脚本、执行环境、代码版本、测试证据与当前状态。场景不得只存在于临时对话或临时报告，必须进入 `.uap/config/qe-scenarios.yaml` 这一可维护、可自动执行、可追溯的注册源。

## 强制性要求

1. 每条 Requirement 必须在 `qe-registry.yaml` 中存在测试策略条目，键为 Requirement ID。
2. 每条测试策略必须声明九类基础测试（functional/equivalence/boundary/exception/state_transition/combination/integration/regression）各自的场景 ID 或显式不适用理由。
3. 不适用理由必须包含 `reason`、`risk_assessment`、`approved_by_validator` 三个字段，缺一不可。
4. 风险等级只允许 Critical / High / Medium / Low 四值，必须由影响范围、发生概率、可检测性、故障后果四个维度计算得出，不得手工随手赋值。
5. Critical 风险必须附加至少一项：故障注入、并发与幂等、安全测试、端到端测试。
6. High 风险必须附加至少一项：属性测试、模糊测试、变异测试、差分测试。
7. 高风险场景必须由独立验证器复核，不得由开发者自证。
8. 每个测试场景必须具有唯一 `scenario_id`，格式 `QE-SC-<spec-id>-<tag>-<ordinal>`。
9. 每个场景必须声明 `precondition` / `input` / `steps` / `expected` / `automation` / `environment` / `git_head` / `execution_id` / `status`。
10. `expected` 必须来自需求原文或权威业务规则，禁止从当前实现反推。
11. 场景 `status` 只允许 PASS / FAIL / BLOCKED / NOT_IMPLEMENTED / NOT_TESTED / WAIVED；禁止把 BLOCKED / NOT_TESTED / NOT_IMPLEMENTED 记为 PASS。
12. 场景必须绑定当前 `execution_id` 与 `git_head`；代码变化后旧场景证据自动失效，必须重新评估。
13. 测试追踪率、场景字段完整率、高风险强化测试覆盖率必须可由机器从注册表实时计算，不得引用历史报告数字。
14. 禁止用「通用报告覆盖全部需求」或「一条测试覆盖无关需求」制造追踪率。
15. 任何新增 Requirement（含本次升级新增）必须同时提交测试策略条目，否则注册表校验失败。

## Uter 落地细则

- 需求真源：`.uap/tools/requirement-matrix.mjs` 的 `extractRequirements()` 从 32 份规范原文「强制性要求」「验收条件」章节稳定提取；升级后三份新规范进入同一注册表，Requirement ID 继续按 `<spec-id>-REQ|ACC-<ordinal>` 派生。
- 资金与权限类需求固定为 Critical：`UAP-06-002-*`（支付/退款/余额/金额）、`UAP-00-003-*`（权限边界）、`UAP-06-001-*`（应用安全）。其实测场景必须复用 `controller/topup_gateway_contract_test.go`、`controller/topup_alipay_query_test.go`、`service/paymentsandbox/adapter_test.go` 的真实断言（签名拒绝、金额快照不符拒入账、重复通知幂等、四态查单）。
- 定价与模型目录类需求固定为 High：`UAP-01-003-*`、`UAP-02-002-*` 中涉及价格/精度/状态的条目。场景预期取自 `model/pricing.go` 的 `channelPriceDisplayView()` 契约、`billing_setting.billing_expr` 权威规则与上游真实数据，不得从当前实现反推。
- 前端输入矩阵遵循项目既有红线：渠道向导名称输入必须复用 `web/src/features/channels/components/__tests__/channel-wizard-uterapi.test.tsx` 的 `NameInputCase[] + test.each` 结构，覆盖逐字符输入、autofill 一次性 change、粘贴、程序 setValue、清空重填，以及前后空格、纯空格、空串、特殊字符、超长、批量多值、字段联动、创建态/编辑态、payload 精确断言。
- 场景注册源文件 `.uap/config/qe-scenarios.yaml` 与 `requirement-probes.yaml` 并存：前者是测试设计层（前置/输入/步骤/预期），后者是执行探针层（命令/断言/证据）。两者通过 `scenario_id` 与 `requirement_id` 关联，禁止重复建设。
- 字段完整率、追踪率的计算由 `.uap/engines/qe/index.mjs` 的 `traceabilityStats()` 完成，结果写入 `.uap/reports/QE-TRACEABILITY.json`，并由 `quality.qe_traceability_integrity` 独立复算。

## 执行流程

1. `uap-qe-designer-agent` 读取规范原文与 `qe-registry.yaml`，对每条 Requirement 独立生成测试策略；不得读取业务实现代码作为预期来源。
2. 计算四维风险等级，写入 `qe-registry.yaml` 的 `risk_level` 与 `risk_basis`。
3. 对九类基础测试逐类生成 `scenario_id` 或填写不适用三元组。
4. `uap-qe-validator-agent` 独立审查策略完整性：追踪率、字段完整率、风险分级合理性、不适用理由；任一缺失返回 FAIL。
5. 审查通过后场景进入 `.uap/config/qe-scenarios.yaml`，由 Test Executor 按场景执行。
6. 每次代码变更后，`traceabilityStats()` 重新校验 HEAD 绑定；陈旧场景自动降级为 NOT_TESTED。

## 对应执行器

- 执行器 ID：`quality.qe_traceability`
- 实现路径：`.uap/engines/qe/index.mjs`
- 接口约定：`health(ctx)` 返回健康状态；`execute(task, ctx)` 返回结构化 executorResult；导出 `traceabilityStats()`。
- 权限：遵循 `uap-qe-designer-agent` 的 `project_read / evidence_write`；不得拥有 `project_write` 以外的生产权限。

## 对应验证器

- 验证器 ID：`quality.qe_traceability_integrity`
- 实现路径：`.uap/validators/qe/index.mjs`
- 检查项：`[traceability_rate, scenario_fields, risk_grading, independence]`
- 返回结构：`validatorResult()`；PASS 仅在 executed=true、exit_code=0 且无 BLOCKER 时成立。

## 输入和输出

| 类型 | 名称 | 说明 |
| --- | --- | --- |
| 输入 | `requirement_ids` | 来自 `REQUIREMENT-TRACEABILITY-MATRIX.json` 的真实 Requirement ID 列表 |
| 输入 | `qe_registry` | `.uap/config/qe-registry.yaml`，测试策略与风险分级 |
| 输入 | `qe_scenarios` | `.uap/config/qe-scenarios.yaml`，测试场景注册 |
| 输入 | `current_execution` | `runtime/status-engine/execution.mjs` 的当前执行绑定 |
| 输出 | `QE-TRACEABILITY.json` | 追踪率、字段完整率、风险分布、不适用清单 |
| 输出 | `executorResult` | 归一化结构化结果 |
| 输出 | `evidence_refs` | 绑定当前 HEAD 的证据 ID |

## 失败处理

1. **追踪率 < 100%**：validation_failed，repair_then_revalidate；禁止放宽分母或把 NOT_TESTED 计入 PASS。
2. **场景字段缺失**：validation_failed，交 Designer 补全；缺 `expected` 或 `git_head` 直接 BLOCKER。
3. **风险分级越权**：开发者自证高风险场景 → FAIL，必须由 Independent Validator 复核。
4. **证据陈旧**：HEAD 变化后旧证据失效 → NOT_TESTED，必须重新执行。
5. **permission_denied / unrecoverable**：按 `execution-mapping.yaml` 的 failure_policy fail-closed，保留失败证据。

## 验收条件

1. Requirement 测试追踪率 100%。
2. 已识别等价类/边界值覆盖率 100%。
3. 高风险异常流覆盖率 100%。
4. 关键状态转换覆盖率 100%。
5. 已执行测试证据完整率 100%。
6. 不存在未登记的场景状态隐式跳过。

## 证据要求

- 证据落盘 `.uap/evidence/`，ID 由 `newId('UAP-EVD')` 生成，禁止复用。
- 每条证据记录：`execution_id`、`git_head`、`worktree_fingerprint`、`requirement_id`、`scenario_id`、`random_seed`（如适用）、原始命令、`exit_code`、断言结果、执行者、独立验证者。
- 报告必须能经 `evidence_refs` 反查原始记录；`fail_if_evidence_missing: true` 强制存在。
- 失败/受阻证据必须保留，禁止删除制造通过。

## 依赖标准

- UAP-05-001（质量工程总规范）
- UAP-05-002（自动化测试规范）
- UAP-01-001（产品需求工程规范）
- UAP-00-004（证据与状态管理规范）
