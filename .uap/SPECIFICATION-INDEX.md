# UAP 1.0 — 规范索引

<!-- UAP-STATUS-BLOCK {"computed_by":"runtime.status-engine/computeFinalStatus","execution_id":"UAP-EXEC-20261204125119-365ec37e","git_head":"9ec43262e45d1701f9e7acef303e3a98d0c205ec","overall_status":"IMPLEMENTED_NOT_VERIFIED","claim_allowed":false,"requirements_total":598,"requirements_verified":0,"specifications_verified":31,"specifications_total":37,"generated_at":"2026-12-04T12:51:42.223Z"} -->

- 生成时间：2026-12-04T12:51:42.223Z（由 `node .uap/tools/generate-index.mjs` 依据真实注册表生成）
- 规范总数：**37**
- 注册表完整性：**PASS**（40/40 项检查，0 条阻断发现）

## 统一最终状态（与 FINAL-STATUS.json、uap status 同源）

| 字段 | 值 |
| --- | --- |
| 计算函数 | `runtime.status-engine/computeFinalStatus` |
| execution_id | `UAP-EXEC-20261204125119-365ec37e` |
| git_head | `9ec43262e45d1701f9e7acef303e3a98d0c205ec` |
| **overall_status** | **IMPLEMENTED_NOT_VERIFIED** |
| claim_allowed | false |
| 适用要求 / 已验证 | 598 / 0 |
| 规范已验证 / 总数 | 31 / 37 |
| 能力缺口 | real_code_repair, independent_regression, recovery, e2e, database_integration, financial_integrity |

> 状态口径由状态机给出：`NOT_BUILT` / `PARTIALLY_BUILT` / `IMPLEMENTED_NOT_VERIFIED` / `PARTIALLY_VERIFIED` / `FULLY_VERIFIED` / `FULLY_OPERATIONAL` / `BLOCKED` / `FAILED`。
> 规范文件头的 `ACTIVE` 只表示「规范已建成」，不表示「已验证」；`IMPLEMENTED_NOT_VERIFIED` 不得自动改成 PASS。
> 判定原因：`stale artefacts not bound to current execution/HEAD: tests,validators`；`598/598 applicable requirements lack current valid evidence`；`51 requirement(s) have no evidence record`；`6 unresolved P0 blocker(s)`

## 统一章节要求

每份规范必须包含：`标准编号`、`规范目标`、`强制性要求`、`执行流程`、`对应执行器`、`对应验证器`、`输入和输出`、`失败处理`、`验收条件`、`证据要求`、`依赖标准`，另含「Uter 落地细则」。

## 按域索引

### core

| 编号 | 名称 | 文件 | 关键级别 | 验证状态 | 头部声明 | 执行器 | 验证器 | 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-00-001 | UAP 核心架构规范 | [`.uap/core/UAP-00-001-CORE-ARCHITECTURE.md`](../.uap/core/UAP-00-001-CORE-ARCHITECTURE.md) (14591B) | P0 | VERIFIED (18/18) | ACTIVE | `core.architecture` | `core.architecture_integrity` | — |
| UAP-00-002 | 自主执行规范 | [`.uap/core/UAP-00-002-AUTONOMOUS-EXECUTION.md`](../.uap/core/UAP-00-002-AUTONOMOUS-EXECUTION.md) (13945B) | P0 | VERIFIED (20/20) | ACTIVE | `core.autonomous_execution` | `core.execution_integrity` | UAP-00-001 |
| UAP-00-003 | 自主工程安全边界规范 | [`.uap/core/UAP-00-003-SECURITY-BOUNDARY.md`](../.uap/core/UAP-00-003-SECURITY-BOUNDARY.md) (14710B) | P0 | VERIFIED (19/19) | ACTIVE | `security.policy` | `security.permission_boundary` | UAP-00-001 |
| UAP-00-004 | 证据与状态管理规范 | [`.uap/core/UAP-00-004-EVIDENCE-AND-STATE.md`](../.uap/core/UAP-00-004-EVIDENCE-AND-STATE.md) (14152B) | P0 | VERIFIED (19/19) | ACTIVE | `core.evidence` | `core.evidence_integrity` | UAP-00-001 |

### product

| 编号 | 名称 | 文件 | 关键级别 | 验证状态 | 头部声明 | 执行器 | 验证器 | 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-01-001 | 产品需求工程规范 | [`.uap/product/UAP-01-001-PRODUCT-REQUIREMENTS.md`](../.uap/product/UAP-01-001-PRODUCT-REQUIREMENTS.md) (13987B) | P1 | VERIFIED (15/15) | IMPLEMENTED_NOT_VERIFIED | `product.requirements` | `product.requirement_traceability` | UAP-00-001 |
| UAP-01-002 | PRD 与原型双向同步规范 | [`.uap/product/UAP-01-002-PRD-PROTOTYPE-SYNC.md`](../.uap/product/UAP-01-002-PRD-PROTOTYPE-SYNC.md) (13878B) | P1 | VERIFIED (17/17) | IMPLEMENTED_NOT_VERIFIED | `product.prototype_sync` | `product.prototype_consistency` | UAP-01-001 |
| UAP-01-003 | 业务规则工程规范 | [`.uap/product/UAP-01-003-BUSINESS-RULES.md`](../.uap/product/UAP-01-003-BUSINESS-RULES.md) (14153B) | P0 | VERIFIED (16/16) | ACTIVE | `product.business_rules` | `product.business_rule_integrity` | UAP-01-001 |

### architecture

| 编号 | 名称 | 文件 | 关键级别 | 验证状态 | 头部声明 | 执行器 | 验证器 | 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-02-001 | 系统架构规范 | [`.uap/architecture/UAP-02-001-SYSTEM-ARCHITECTURE.md`](../.uap/architecture/UAP-02-001-SYSTEM-ARCHITECTURE.md) (14479B) | P1 | VERIFIED (16/16) | IMPLEMENTED_NOT_VERIFIED | `architecture.analyzer` | `architecture.consistency` | UAP-00-001 |
| UAP-02-002 | API 与数据库规范 | [`.uap/architecture/UAP-02-002-API-AND-DATABASE.md`](../.uap/architecture/UAP-02-002-API-AND-DATABASE.md) (15449B) | P0 | VERIFIED (18/18) | ACTIVE | `architecture.api_database` | `architecture.api_database_integrity` | UAP-02-001 |
| UAP-02-003 | 技术决策规范 | [`.uap/architecture/UAP-02-003-TECHNICAL-DECISIONS.md`](../.uap/architecture/UAP-02-003-TECHNICAL-DECISIONS.md) (14817B) | P2 | VERIFIED (13/13) | IMPLEMENTED_NOT_VERIFIED | `architecture.adr` | `architecture.adr_integrity` | UAP-02-001 |

### agents

| 编号 | 名称 | 文件 | 关键级别 | 验证状态 | 头部声明 | 执行器 | 验证器 | 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-03-001 | Agent 架构规范 | [`.uap/agents/UAP-03-001-AGENT-ARCHITECTURE.md`](../.uap/agents/UAP-03-001-AGENT-ARCHITECTURE.md) (13885B) | P0 | VERIFIED (14/14) | IMPLEMENTED_NOT_VERIFIED | `agents.registry` | `agents.registry_integrity` | UAP-00-001, UAP-00-003 |
| UAP-03-002 | Agent 执行规范 | [`.uap/agents/UAP-03-002-AGENT-EXECUTION.md`](../.uap/agents/UAP-03-002-AGENT-EXECUTION.md) (12897B) | P0 | VERIFIED (16/16) | IMPLEMENTED_NOT_VERIFIED | `agents.execution` | `agents.execution_integrity` | UAP-03-001 |
| UAP-03-003 | Agent 协作规范 | [`.uap/agents/UAP-03-003-AGENT-COLLABORATION.md`](../.uap/agents/UAP-03-003-AGENT-COLLABORATION.md) (13217B) | P1 | VERIFIED (16/16) | IMPLEMENTED_NOT_VERIFIED | `agents.collaboration` | `agents.collaboration_integrity` | UAP-03-001, UAP-03-002 |
| UAP-03-004 | Agent 恢复规范 | [`.uap/agents/UAP-03-004-AGENT-RECOVERY.md`](../.uap/agents/UAP-03-004-AGENT-RECOVERY.md) (13102B) | P0 | VERIFIED (16/16) | IMPLEMENTED_NOT_VERIFIED | `agents.recovery` | `agents.recovery_integrity` | UAP-03-002 |

### development

| 编号 | 名称 | 文件 | 关键级别 | 验证状态 | 头部声明 | 执行器 | 验证器 | 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-04-001 | 编码规范 | [`.uap/development/UAP-04-001-CODING-STANDARD.md`](../.uap/development/UAP-04-001-CODING-STANDARD.md) (14357B) | P1 | VERIFIED (17/17) | IMPLEMENTED_NOT_VERIFIED | `development.coding_standard` | `development.coding_compliance` | UAP-00-001 |
| UAP-04-002 | 自动代码审查规范 | [`.uap/development/UAP-04-002-CODE-REVIEW.md`](../.uap/development/UAP-04-002-CODE-REVIEW.md) (14494B) | P0 | VERIFIED (16/16) | IMPLEMENTED_NOT_VERIFIED | `development.code_review` | `development.review_integrity` | UAP-04-001 |
| UAP-04-003 | 依赖管理规范 | [`.uap/development/UAP-04-003-DEPENDENCY-MANAGEMENT.md`](../.uap/development/UAP-04-003-DEPENDENCY-MANAGEMENT.md) (14267B) | P1 | VERIFIED (16/16) | IMPLEMENTED_NOT_VERIFIED | `development.dependencies` | `development.dependency_integrity` | UAP-04-001 |

### quality

| 编号 | 名称 | 文件 | 关键级别 | 验证状态 | 头部声明 | 执行器 | 验证器 | 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-05-001 | 质量工程总规范 | [`.uap/quality/UAP-05-001-QUALITY-ENGINEERING.md`](../.uap/quality/UAP-05-001-QUALITY-ENGINEERING.md) (17387B) | P0 | VERIFIED (16/16) | ACTIVE | `quality.engineering` | `quality.engineering_integrity` | UAP-04-002 |
| UAP-05-002 | 自动化测试规范 | [`.uap/quality/UAP-05-002-AUTOMATED-TESTING.md`](../.uap/quality/UAP-05-002-AUTOMATED-TESTING.md) (16767B) | P0 | VERIFIED (18/18) | ACTIVE | `quality.testing` | `quality.test_integrity` | UAP-05-001 |
| UAP-05-003 | 自动修复规范 | [`.uap/quality/UAP-05-003-AUTO-REPAIR.md`](../.uap/quality/UAP-05-003-AUTO-REPAIR.md) (19890B) | P0 | IMPLEMENTED_NOT_VERIFIED (18/22) | ACTIVE | `quality.auto_repair` | `quality.repair_integrity` | UAP-05-001, UAP-05-002 |
| UAP-05-004 | 质量门禁规范 | [`.uap/quality/UAP-05-004-QUALITY-GATES.md`](../.uap/quality/UAP-05-004-QUALITY-GATES.md) (18211B) | P0 | VERIFIED (16/16) | ACTIVE | `quality.gates` | `quality.gate_integrity` | UAP-05-001, UAP-05-002, UAP-05-003 |
| UAP-05-005 | 测试需求追踪与测试场景注册规范 | [`.uap/quality/UAP-05-005-TEST-TRACEABILITY-AND-SCENARIOS.md`](../.uap/quality/UAP-05-005-TEST-TRACEABILITY-AND-SCENARIOS.md) (9486B) | P0 | VERIFIED (21/21) | ACTIVE | `quality.qe_traceability` | `quality.qe_traceability_integrity` | UAP-05-001, UAP-05-002, UAP-01-001 |
| UAP-05-006 | 深度测试与异常探索规范 | [`.uap/quality/UAP-05-006-DEEP-TEST-ENGINEERING.md`](../.uap/quality/UAP-05-006-DEEP-TEST-ENGINEERING.md) (9626B) | P0 | VERIFIED (18/18) | ACTIVE | `quality.qe_deep_test` | `quality.qe_deep_test_integrity` | UAP-05-002, UAP-05-005, UAP-06-002 |
| UAP-05-007 | 独立质量验证与持续质量门禁规范 | [`.uap/quality/UAP-05-007-INDEPENDENT-QUALITY-VALIDATION.md`](../.uap/quality/UAP-05-007-INDEPENDENT-QUALITY-VALIDATION.md) (8105B) | P0 | IMPLEMENTED_NOT_VERIFIED (0/17) | ACTIVE | `quality.qe_validation` | `quality.qe_validation_integrity` | UAP-05-004, UAP-05-005, UAP-05-006, UAP-00-004 |

### security

| 编号 | 名称 | 文件 | 关键级别 | 验证状态 | 头部声明 | 执行器 | 验证器 | 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-06-001 | 应用安全规范 | [`.uap/security/UAP-06-001-APPLICATION-SECURITY.md`](../.uap/security/UAP-06-001-APPLICATION-SECURITY.md) (20985B) | P0 | VERIFIED (17/17) | ACTIVE | `security.application` | `security.application_integrity` | UAP-00-003 |
| UAP-06-002 | 资金与数据完整性规范 | [`.uap/security/UAP-06-002-FINANCIAL-AND-DATA-INTEGRITY.md`](../.uap/security/UAP-06-002-FINANCIAL-AND-DATA-INTEGRITY.md) (25893B) | P0 | VERIFIED (25/25) | ACTIVE | `security.financial_integrity` | `security.financial_integrity_validator` | UAP-01-003, UAP-02-002, UAP-06-001 |
| UAP-06-003 | 可靠性与恢复规范 | [`.uap/security/UAP-06-003-RELIABILITY-AND-RECOVERY.md`](../.uap/security/UAP-06-003-RELIABILITY-AND-RECOVERY.md) (20345B) | P0 | VERIFIED (16/16) | ACTIVE | `security.reliability` | `security.reliability_integrity` | UAP-00-004 |
| UAP-10-001 | UAP-10-001 | [`.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md`](../.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md) (21287B) | P0 | MISSING | IMPLEMENTED_NOT_VERIFIED | `security.git_submission` | `security.git_submission_integrity` | UAP-00-003, UAP-00-004, UAP-06-001, UAP-08-001 |

### cross-platform

| 编号 | 名称 | 文件 | 关键级别 | 验证状态 | 头部声明 | 执行器 | 验证器 | 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-07-001 | Web 工程规范 | [`.uap/cross-platform/UAP-07-001-WEB-ENGINEERING.md`](../.uap/cross-platform/UAP-07-001-WEB-ENGINEERING.md) (21142B) | P1 | VERIFIED (16/16) | ACTIVE | `cross_platform.web` | `cross_platform.web_integrity` | UAP-01-001 |
| UAP-07-002 | H5 工程规范 | [`.uap/cross-platform/UAP-07-002-H5-ENGINEERING.md`](../.uap/cross-platform/UAP-07-002-H5-ENGINEERING.md) (19554B) | P1 | IMPLEMENTED_NOT_VERIFIED (0/16) | ACTIVE | `cross_platform.h5` | `cross_platform.h5_integrity` | UAP-01-001 |
| UAP-07-003 | 跨平台一致性规范 | [`.uap/cross-platform/UAP-07-003-CROSS-PLATFORM-CONSISTENCY.md`](../.uap/cross-platform/UAP-07-003-CROSS-PLATFORM-CONSISTENCY.md) (21161B) | P1 | VERIFIED (16/16) | ACTIVE | `cross_platform.consistency` | `cross_platform.consistency_integrity` | UAP-07-001, UAP-07-002 |

### delivery

| 编号 | 名称 | 文件 | 关键级别 | 验证状态 | 头部声明 | 执行器 | 验证器 | 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-08-001 | CI/CD 规范 | [`.uap/delivery/UAP-08-001-CI-CD.md`](../.uap/delivery/UAP-08-001-CI-CD.md) (21007B) | P0 | VERIFIED (16/16) | ACTIVE | `delivery.ci_cd` | `delivery.ci_integrity` | UAP-05-004 |
| UAP-08-002 | 部署与回滚规范 | [`.uap/delivery/UAP-08-002-DEPLOYMENT-AND-ROLLBACK.md`](../.uap/delivery/UAP-08-002-DEPLOYMENT-AND-ROLLBACK.md) (23512B) | P0 | IMPLEMENTED_NOT_VERIFIED (2/16) | ACTIVE | `delivery.deployment` | `delivery.deployment_integrity` | UAP-08-001, UAP-06-003 |
| UAP-08-003 | 可观测性规范 | [`.uap/delivery/UAP-08-003-OBSERVABILITY.md`](../.uap/delivery/UAP-08-003-OBSERVABILITY.md) (21691B) | P1 | VERIFIED (16/16) | ACTIVE | `delivery.observability` | `delivery.observability_integrity` | UAP-00-004 |

### evolution

| 编号 | 名称 | 文件 | 关键级别 | 验证状态 | 头部声明 | 执行器 | 验证器 | 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-09-001 | 知识管理规范 | [`.uap/evolution/UAP-09-001-KNOWLEDGE-MANAGEMENT.md`](../.uap/evolution/UAP-09-001-KNOWLEDGE-MANAGEMENT.md) (23524B) | P1 | VERIFIED (16/16) | ACTIVE | `evolution.knowledge` | `evolution.knowledge_integrity` | UAP-00-004 |
| UAP-09-002 | 持续进化规范 | [`.uap/evolution/UAP-09-002-CONTINUOUS-EVOLUTION.md`](../.uap/evolution/UAP-09-002-CONTINUOUS-EVOLUTION.md) (25284B) | P2 | VERIFIED (18/18) | ACTIVE | `evolution.continuous` | `evolution.evolution_integrity` | UAP-09-001, UAP-05-004 |
| UAP-09-003 | 文档创建、放置与生命周期治理规范 | [`.uap/evolution/UAP-09-003-DOCUMENT-LIFECYCLE-GOVERNANCE.md`](../.uap/evolution/UAP-09-003-DOCUMENT-LIFECYCLE-GOVERNANCE.md) (13095B) | P1 | MISSING | IMPLEMENTED_NOT_VERIFIED | `evolution.document_lifecycle` | `evolution.document_lifecycle_integrity` | UAP-00-004, UAP-09-001, UAP-10-001 |

## 机器配置

| 文件 | 用途 |
| --- | --- |
| `.uap/config/specification-registry.yaml` | 32 条规范的 ID / 路径 / 执行器 / 验证器 / 依赖 |
| `.uap/config/execution-mapping.yaml` | 执行器 ID → 真实 ESM 模块路径 + 执行契约 |
| `.uap/config/agent-registry.yaml` | 11 个 Agent 的身份、权限、工具、实现路径 |
| `.uap/config/permission-policy.yaml` | fail-closed 权限组与审计开关 |
| `.uap/config/workflow-registry.yaml` | 7 个工作流、步骤与验收条件 |
| `.uap/config/validator-registry.yaml` | 32 个验证器、实现路径与检查项 |

## 注册表完整性检查明细

| 检查 ID | 结果 | 说明 |
| --- | --- | --- |
| `config.present.specification-registry` | PASS | specification-registry.yaml size=9542 bytes |
| `config.parsed.specification-registry` | PASS | specification-registry.yaml parsed to object |
| `config.present.execution-mapping` | PASS | execution-mapping.yaml size=4830 bytes |
| `config.parsed.execution-mapping` | PASS | execution-mapping.yaml parsed to object |
| `config.present.agent-registry` | PASS | agent-registry.yaml size=6517 bytes |
| `config.parsed.agent-registry` | PASS | agent-registry.yaml parsed to object |
| `config.present.permission-policy` | PASS | permission-policy.yaml size=1795 bytes |
| `config.parsed.permission-policy` | PASS | permission-policy.yaml parsed to object |
| `config.present.workflow-registry` | PASS | workflow-registry.yaml size=5743 bytes |
| `config.parsed.workflow-registry` | PASS | workflow-registry.yaml parsed to object |
| `config.present.validator-registry` | PASS | validator-registry.yaml size=7242 bytes |
| `config.parsed.validator-registry` | PASS | validator-registry.yaml parsed to object |
| `config.present.qe-registry` | PASS | qe-registry.yaml size=8763 bytes |
| `config.parsed.qe-registry` | PASS | qe-registry.yaml parsed to object |
| `registry.config_count` | PASS | machine configs = 7 (expected 7) |
| `registry.spec_count` | PASS | specification count = 37 (expected 37) |
| `registry.unique_ids` | PASS | unique IDs = 37/37 |
| `registry.status_values` | PASS | status_values = 8 values, equality=true |
| `registry.spec_files_nonempty` | PASS | spec files under 2000 bytes = 0 |
| `registry.spec_sections` | PASS | spec files with missing sections / bad header / bad status = 0 |
| `registry.dependencies_exist` | PASS | missing dependency references = 0 |
| `registry.dependencies_acyclic` | PASS | cycles = 0 |
| `registry.executor_mapping` | PASS | specs without a registered executor = 0 |
| `registry.executor_files` | PASS | executor entry files missing = 0 |
| `registry.validator_mapping` | PASS | specs without a registered validator = 0 |
| `registry.validator_files` | PASS | validator implementation files missing = 0 |
| `registry.validator_targets` | PASS | validators with wrong target = 0 |
| `registry.validator_unique` | PASS | unique validator IDs = 37/37 |
| `registry.validator_checks` | PASS | validators without checks = 0 |
| `registry.validator_orphans` | PASS | orphan validators = 0 |
| `registry.agent_unique` | PASS | unique agent IDs = 16/16 |
| `registry.agent_count` | PASS | registered agents = 16 (expected 16) |
| `registry.agent_permissions` | PASS | undeclared permissions = 0 |
| `registry.agent_implementation` | PASS | agents without real implementation = 0 |
| `policy.fail_closed` | PASS | default_effect=deny, missing denies=0 |
| `policy.enforcement` | PASS | enforcement.fail_closed=true |
| `registry.workflow_count` | PASS | workflows = 12 (expected 12) |
| `registry.workflow_unique` | PASS | unique workflow IDs = 12 |
| `registry.workflow_implementation` | PASS | workflows with missing steps/implementation = 0 |
| `independence.no_retired_governance_refs` | PASS | AES/UAES references in configs = 0 |

> 本索引由机器遍历真实文件生成，状态列来自 `runtime.status-engine`，与 `FINAL-STATUS.json` / `uap status` 共用同一计算函数。
> 文件存在只证明「规范已建成」，不证明「UAP 已运行」或「Uter 已合规」；三者的独立证据见 `.uap/reports/`。
