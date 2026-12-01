# UAP-QE 能力整合映射表（Phase 1 审计 + Phase 2 映射）

**生成依据**：对当前工作区 `/Users/lincolnhu/uter` 的真实审计，非历史报告转录。
**审计基线**：分支 `main`，HEAD `16b4a5da5b826809bf1869ebb71f84c3bb27545b`，工作区有 5 个未提交修改 + 2 个未跟踪文件（并发会话产物，全程保留）。
**uap status**：`IMPLEMENTED_NOT_VERIFIED`，0/538 需求在当前 HEAD 有有效证据，`claim_allowed=false`；registry 37/37 PASS；runtime 31/32 验证器通过；open P1=1。
**生成时间**：Phase 1–2（本次执行）。

---

## 1. 审计方法

逐项读取并验证：`.uap/README.md`、6 份机器配置、`.uap/SPECIFICATION-INDEX.md`、`.uap/config/requirement-probes.yaml`、`.uap/engines/testing/index.mjs`、`.uap/validators/quality/index.mjs`、`.uap/tools/requirement-matrix.mjs`、`final-acceptance-gate.mjs`、`.uap/runtime/_lib/config.mjs`，并对 `.uap/ web/src/ model/ service/ controller/` 做深度测试关键词精确扫描（fuzz / property / mutation / fault-injection / pairwise / equivalence-class / differential）。

---

## 2. 六类能力状态判定

| # | 已有能力 | 判定类别 | 证据 |
| --- | --- | --- | --- |
| 1 | 32 份规范 + 稳定 Requirement ID（538 条）提取 | ① 已完整实现 | `requirement-matrix.mjs` 的 `extractRequirements` / `assertStableIds`；矩阵真实行数 538 |
| 2 | 严格 4 态验证（VERIFIED/NOT_VERIFIED/BLOCKED/NOT_APPLICABLE） | ① 已完整实现 | `requirement-probes.yaml` policy 段；STATIC_EXISTENCE 永不 VERIFIED |
| 3 | BEHAVIOR_EXECUTION + distinct output assertion | ① 已实现 | `bhv.*` 探针绑定 `requirement_id` 与 `--- PASS:` 断言 |
| 4 | 证据绑定 current execution / HEAD / worktree fingerprint | ① 已实现 | `strictOverlay()` 拒绝陈旧 overlay；manifest 校验 |
| 5 | fail-closed 权限策略（12 项 deny） | ① 已完整实现 | `permission-policy.yaml`；`policy.fail_closed` PASS |
| 6 | 11 Agent / 7 Workflow / 32 Validator 注册表 | ① 已完整实现 | 37/37 registry checks PASS |
| 7 | auto-repair + independent-review + recovery | ② 已实现未充分验证 | 有真实实现文件与专项 report，但当前 HEAD 证据陈旧 |
| 8 | E2E / visual / database-integration / financial-simulation | ② 已实现未充分验证 | `.uap/reports/` 有报告，但绑定旧 execution id |
| 9 | 测试执行引擎 `quality.testing` | ③ 已有但能力不足 | 仅 `node --test` 自测 + 发现测试文件计数，无深度测试类型 |
| 10 | 质量门禁 `quality.gates` | ③ 已有但能力不足 | 复用 testing 引擎，无量化指标门禁 |
| 11 | 需求级测试策略类型 / 场景注册表 / 风险分级 | ④ 未实现 | 精确扫描 0 命中 |
| 12 | 等价类 / 边界值 / 组合(2/3/4-way) / 属性 / 模糊 / 差分 / 变异 | ④ 未实现 | 精确扫描 `pairwise`/`equivalence.class`/`mutation test` 0 命中；`fuzz` 仅为代码注释误匹配 |
| 13 | 故障注入 | ⑤ 局部重复/分散 | 散落于 `payment_recovery_fault_injection_test.go` / `adapter_test.go`，无统一引擎 |
| 14 | 5 类专职测试 Agent / 4 条质量 Workflow | ④ 未实现 | agent-registry 仅 `uap-test-agent`，workflow-registry 无 A/B/C/D |
| 15 | 旧 `reports-before/` 与 acceptance-20261113 快照 | ⑥ 已过时 | 绑定旧 HEAD，不得作为当前验收依据 |

---

## 3. 整合映射表：Existing → Required → Implementation → Verification Evidence

| UAP 已有能力 | UAP-QE 所需能力 | 实现方式（升级而非新建） | 验证证据来源 |
| --- | --- | --- | --- |
| `UAP-01-001` 需求追踪矩阵 | 每条需求关联测试策略类型 + 风险等级 + 验收条件 | 扩展 `requirement-matrix.mjs` 输出字段；新增 `qe-registry.yaml` 存储测试策略矩阵 | `REQUIREMENT-TRACEABILITY-MATRIX.json` 中每条需求的 `test_strategy` / `risk_level` 字段 |
| `requirement-probes.yaml` 探针注册 | 统一测试场景注册（唯一 ID / 前置 / 输入 / 步骤 / 预期 / 实际 / 脚本 / 环境 / HEAD / 状态） | 新增 `qe-scenarios.yaml` + `qe-engine` 场景注册 API | 场景条目数量、字段完整率、HEAD 绑定率 |
| 规范 P0/P1/P2 criticality | 需求级 Critical/High/Medium/Low 风险分级 | 在 `qe-registry.yaml` 定义 `risk_rules`，按影响面/概率/可检测性/后果自动分级 | 高风险需求 100% 有强化测试策略 |
| `quality.testing` 测试引擎 | 等价类 + 边界值 + 组合 + 状态机深度测试生成与执行 | 在 `.uap/engines/testing/index.mjs` 新增 `qePlan()` / `runDeepTests()` | 生成的用例数、组合覆盖率、实际执行命令 + exit_code |
| 无 | 属性测试 + 模糊测试（固定种子 / 缩减 / 失败样本保存） | 新增 `.uap/engines/qe/index.mjs` 的 property/fuzz 模块（Go fuzz + JS 属性测试） | 种子、迭代数、失败样本文件、回归用例 |
| 散落的故障注入测试 | 统一故障注入（网络/DNS/超时/DB/缓存/进程/文件/后台任务） | 归入 `.uap/engines/qe/index.mjs` 的 fault 模块，复用现有测试 | 注入点清单 + 数据完整性断言 |
| 无 | 并发与幂等性测试 | QE 引擎编排现有 `-race` 与幂等测试 | `go test -race` exit_code + 幂等断言输出 |
| 无 | 变异测试（≥90% 关键业务得分） | QE 引擎 mutation 模块；隔离沙箱 + 变异算子 | 变异得分报告 + 存活变异分析；不可达/等价变异单列 |
| 无 | 差分测试（前后端/上游/单位/精度/单条批量） | QE 引擎 differential 模块 | 差分用例清单 + 一致率 |
| `uap-test-agent` | Test Designer / Test Executor / Bug Hunter / Regression Guardian / Independent Validator | 新增 5 个 Agent 条目，实现指向真实 QE 引擎与独立验证器 | agent-registry 条目 + 各 Agent 的 executorResult |
| `uap-quality-gate` / `uap-defect-repair` | Workflow A/B/C/D | 新增 4 条 Workflow，步骤落到 QE 引擎 | workflow-registry 条目 + 工作流执行证据 |
| `quality.gates` | 量化质量门禁指标 | 新增 `qe-gates.yaml` + 接入 `final-acceptance-gate.mjs` | 门禁逐项真实计算结果 |
| Evidence Registry | 测试证据绑定当前 HEAD / 种子 / 环境 | 扩展证据字段，复用 `currentExecution()` | HEAD/worktree/execution 三项一致率 |

---

## 4. 架构根因与最小必要升级

**根因**：UAP 注册表完整性校验（`.uap/runtime/_lib/config.mjs`）与多处运行时/测试硬编码 `specs===32`、`agents===11`、`workflows===7`、`requirements===538`。新增规范/Agent/Workflow 若不同步修复这些校验，会将 37/37 完整性直接破坏。

**最小必要升级清单**（逐项同步，禁止遗留）：
1. `config.mjs`：spec_count / agent_count / workflow_count 期望值改为从注册表读出的基线常量，或同步更新为新数字。
2. `agent-runtime/index.mjs`、`validators/{core,development,agents,architecture,evolution}/index.mjs`、`tools/requirement-{probes,behavior-suite}.mjs`、`tests/{runtime,status-snapshot}.test.mjs`、`.uap/bin/uap.mjs`：同步各自的数量断言。
3. `requirement-matrix.mjs` 的 `assertStableIds`：新增显式基线升级机制（带版本记录），使新增强制性要求不会触发「静默重编号」误判。
4. `CONFIG_NAMES` 新增 `qe-registry`，并同步 `config.present/parsed` 检查（自动随 CONFIG_NAMES 扩展）。

---

## 5. 三原则落点（用户强调的不可妥协项）

1. **UAP 必须能发现自己的测试盲区** → Bug Hunter Agent + `qe-engine` 的 `blindSpotScan()`，依据代码变更、调用关系、历史 Bug、未覆盖分支主动生成场景。
2. **测试设计与验收独立于实现** → Requirement Test Designer 读取需求原文独立生成预期（不得从实现反推）；Independent Quality Validator 不得继承开发者 PASS 结论。
3. **证据绑定当前代码版本** → 所有 QE 证据强制携带 `execution_id` / `git_head` / `worktree_fingerprint` / `random_seed`；陈旧证据一律 NOT_VERIFIED。

---

## 6. 本映射表的状态口径

本文件是**设计依据**，不是能力已完成的证明。新增能力只有在下列条件全部满足时才可标为 VERIFIED：
- 真实文件落地；
- 真实命令执行成功（exit_code=0）；
- 有绑定当前 execution/HEAD 的证据；
- 独立验证器复核通过。

在此之前一律保持 `IMPLEMENTED_NOT_VERIFIED` / `NOT_BUILT`，禁止手工改状态。
