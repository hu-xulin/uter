# 416 条需求断言逐条甄别报告（FINAL-ACCEPTANCE 基准）

> 基准锚点：`.uap/reports/FINAL-ACCEPTANCE.json` line 40 `"necessary_unverified": 416`，line 351 `"NOT_VERIFIED": 416`。

> 最终验收快照：`generated_at=2026-11-27T11:22:08.793Z`，`git_head=commit_sha=f7574ea66fda78b10a6eedb24a8ad10279fe9a9d`。

> 逐条基准：归档提交 `7e3829fdb5b98b58a15deb3c1a2d2bde7401a7b4` 中的 `.uap/reports/REQUIREMENT-TRACEABILITY-MATRIX.json`，`generated_at=2026-11-27T11:12:33.086Z`，文件内 `git_head=f7574ea66fda78b10a6eedb24a8ad10279fe9a9d`，状态计数为 `NOT_VERIFIED=416 / VERIFIED=122`。同提交中的 `REQUIREMENT-VERIFICATION-RESULTS.json` 计数一致。

> 口径说明：用户明确要求以 `FINAL-ACCEPTANCE.json:40` 的 416 条为准，因此本报告不采用当前工作树矩阵已补齐后的 410 条。当前矩阵后续转为 VERIFIED 的 6 条仍按基准快照保留在 416 条中：UAP-00-002-ACC-001、UAP-00-002-ACC-005、UAP-00-002-REQ-010、UAP-00-003-ACC-004、UAP-00-003-REQ-003、UAP-00-004-ACC-002。

> 快照差异说明：在 `f7574ea66fda78b10a6eedb24a8ad10279fe9a9d` 这棵提交树中，矩阵文件路径上的内容是较早的 `415/123` 版本；与最终验收 `416/122` 计数匹配的矩阵在同 HEAD 下归档于后续提交 `7e3829fdb5b98b58a15deb3c1a2d2bde7401a7b4`。为避免把 415 条误当 416 条，本报告使用后者。

## 甄别方法

逐条读取 `status`、`status_reason_code`、`declared_probe_kinds`、`behavior_assertions`、`evidence_refs`、`test_cases`、`blockers`、`implementation_status`、`execution_id`、`git_head`，按下列规则判定：

- **A 类（共享/静态证据）**：`status_reason_code=PROBE_SHARED_EVIDENCE`，且未绑定独立行为断言；声明的套件/CLI/构建命令为多条需求共享 → 维持 NOT_VERIFIED。
- **B 类（断言未观测）**：`status_reason_code=BEHAVIOR_ASSERTION_NOT_OBSERVED`，虽绑定断言但真实输出未观测到断言标记 → 维持 NOT_VERIFIED。
- **可改判**：只有当该 requirement ID 存在独立行为断言、断言在真实执行输出中被观测到、证据引用落盘且绑定 HEAD/工作树指纹时，才可改判 VERIFIED。本轮 416 条均不满足。

关键事实：416 条全部 `implementation_status=IMPLEMENTED`；415 条状态理由为 `PROBE_SHARED_EVIDENCE`，1 条为 `BEHAVIOR_ASSERTION_NOT_OBSERVED`；416 条均无 `evidence_refs`、无独立 `test_cases`、无 `blockers`。问题不在实现缺失，而在验证证据未绑定到具体需求。

## 逐条甄别明细

| # | 需求 ID | 原文 | 规格 | 关键度 | 实现状态 | 声明探针 | 独立断言 | 证据引用 | 状态理由码 | 甄别类别 | 可改判 | 独立证据缺口 |
|---:|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | UAP-00-001-REQ-001 | UAP 是 Uter 内部唯一的 AI 自主工程治理和执行平台。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 2 | UAP-00-001-REQ-002 | UAP 由规范层、配置层、运行时层、执行引擎层、验证层、证据层组成。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 3 | UAP-00-001-REQ-003 | 规范层定义工程规则；配置层将规则映射到机器执行对象；运行时层负责调度；执行引擎负责实际操作；验证层负责判定；证据层负责记录。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 4 | UAP-00-001-REQ-004 | 任何规范不得只有文字要求而没有执行映射。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 5 | UAP-00-001-REQ-006 | 任何执行器必须声明输入、输出、权限、失败状态和可恢复策略。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 6 | UAP-00-001-REQ-008 | 系统模块之间通过稳定接口通信，禁止通过隐式全局状态传递任务。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 7 | UAP-00-001-REQ-010 | 配置、规范、代码和验证结果必须可追溯。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 有(1) | 无 | BEHAVIOR_ASSERTION_NOT_OBSERVED | B-断言未观测 | 否 | 已绑定断言但真实输出未观测到 REQ_ASSERT 标记，需重跑并落盘证据 |
| 8 | UAP-00-001-REQ-011 | UAP 必须支持独立运行，不得要求外部治理平台提供必要能力。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 9 | UAP-00-001-REQ-012 | UAP 内部组件应遵循单一职责、可替换、可测试和可恢复原则。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 10 | UAP-00-001-ACC-001 | 核心组件真实存在。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 11 | UAP-00-001-ACC-002 | 模块依赖关系可解析。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 12 | UAP-00-001-ACC-003 | 规范、执行器、验证器能够映射。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 13 | UAP-00-001-ACC-006 | 所有关键接口均有自动化测试。 | UAP-00-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 14 | UAP-00-002-REQ-007 | 执行前必须进行权限检查。 | UAP-00-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 15 | UAP-00-002-REQ-009 | 任务失败必须分类为可重试、需修复、权限阻断或外部依赖阻断。 | UAP-00-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 16 | UAP-00-002-REQ-010 | 可重试任务必须有最大重试次数和退避策略。 | UAP-00-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用；当前矩阵已补齐 |
| 17 | UAP-00-002-REQ-015 | 用户明确要求的任务不得以生成计划或报告替代实际执行。 | UAP-00-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 18 | UAP-00-002-ACC-001 | 能够从自然语言生成任务。 | UAP-00-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用；当前矩阵已补齐 |
| 19 | UAP-00-002-ACC-002 | 能够执行任务依赖图。 | UAP-00-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 20 | UAP-00-002-ACC-005 | 能够生成任务完成证据。 | UAP-00-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用；当前矩阵已补齐 |
| 21 | UAP-00-003-REQ-003 | 读取、写入、执行命令、网络访问、数据库访问和发布权限必须分开定义。 | UAP-00-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用；当前矩阵已补齐 |
| 22 | UAP-00-003-REQ-008 | 外部输入、网页内容、仓库内容和 Agent 输出均视为不可信数据。 | UAP-00-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 23 | UAP-00-003-REQ-009 | 不可信数据不得覆盖系统权限规则。 | UAP-00-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 24 | UAP-00-003-REQ-012 | 安全策略不得由普通任务自行修改。 | UAP-00-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 25 | UAP-00-003-ACC-004 | 敏感信息不会出现在普通日志。 | UAP-00-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用；当前矩阵已补齐 |
| 26 | UAP-00-004-REQ-009 | 验证结果必须记录命令、退出码、时间、环境、输入、输出和日志引用。 | UAP-00-004 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 27 | UAP-00-004-ACC-002 | 任务中断后能够恢复。 | UAP-00-004 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用；当前矩阵已补齐 |
| 28 | UAP-01-001-REQ-001 | 每个产品功能必须有唯一 Feature ID。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 29 | UAP-01-001-REQ-002 | 每个功能必须包含目标用户、使用场景、业务价值和验收标准。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 30 | UAP-01-001-REQ-003 | 功能需求必须区分用户需求、系统需求和技术约束。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 31 | UAP-01-001-REQ-004 | 必须识别功能前置条件、异常流程和边界条件。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 32 | UAP-01-001-REQ-005 | 必须维护 Feature Registry。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 33 | UAP-01-001-REQ-006 | 每个 Feature 必须关联 PRD、原型、代码模块、测试和发布记录。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 34 | UAP-01-001-REQ-007 | 不允许出现没有需求来源的重大业务功能。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 35 | UAP-01-001-REQ-008 | 需求变更必须触发影响分析。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 36 | UAP-01-001-REQ-009 | 影响分析必须覆盖 API、数据库、前端、后端、测试和文档。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 37 | UAP-01-001-REQ-010 | 需求状态必须包括 Draft、Approved、In Progress、Verified、Released、Deprecated。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 38 | UAP-01-001-REQ-011 | 不得将未经确认的业务假设标记为已批准需求。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 39 | UAP-01-001-REQ-012 | 需求验收必须有测试或其他可验证证据。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 40 | UAP-01-001-ACC-001 | 已有功能可以追溯到需求。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 41 | UAP-01-001-ACC-002 | 关键功能不存在无来源、无验收标准的孤立实现。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 42 | UAP-01-001-ACC-003 | 需求变更能够产生影响分析记录。 | UAP-01-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 43 | UAP-01-002-REQ-001 | 每个功能必须有唯一 Feature ID。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 44 | UAP-01-002-REQ-002 | PRD 与原型必须使用相同 Feature ID 和页面/组件标识。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 45 | UAP-01-002-REQ-003 | 产品展示界面采用左侧原型、右侧 PRD 的对应关系。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 46 | UAP-01-002-REQ-004 | PRD 修改后必须生成原型影响清单。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 47 | UAP-01-002-REQ-005 | 原型修改后必须生成 PRD 影响清单。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 48 | UAP-01-002-REQ-006 | 双向同步必须保留变更历史。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 49 | UAP-01-002-REQ-007 | 必须支持页面、组件、交互、状态、字段、校验和异常流程的对应。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 50 | UAP-01-002-REQ-008 | 同步不能仅依赖文件名或页面标题，必须使用稳定 ID。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 51 | UAP-01-002-REQ-009 | 不一致时必须产生差异记录。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 52 | UAP-01-002-REQ-010 | 未解决的差异不得标记为同步完成。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 53 | UAP-01-002-REQ-011 | 自动同步不得擅自改变已批准的业务规则。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 54 | UAP-01-002-REQ-012 | 必须支持人工确认有歧义的需求，但不应要求人工重复确认确定性机械变更。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 55 | UAP-01-002-ACC-001 | 每个页面能够定位对应 PRD。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 56 | UAP-01-002-ACC-002 | PRD 和原型能够双向发现变化。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 57 | UAP-01-002-ACC-003 | 差异有记录。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 58 | UAP-01-002-ACC-004 | 自动同步有测试。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 59 | UAP-01-002-ACC-005 | 变更历史可追溯。 | UAP-01-002 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 60 | UAP-01-003-REQ-001 | 业务规则必须集中登记。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 61 | UAP-01-003-REQ-002 | 每条规则必须有唯一 Rule ID。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 62 | UAP-01-003-REQ-003 | 规则必须包含条件、行为、结果、异常、优先级和适用范围。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 63 | UAP-01-003-REQ-004 | 业务规则必须与代码实现、API、数据库和测试关联。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 64 | UAP-01-003-REQ-005 | 相互冲突的规则必须被检测。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 65 | UAP-01-003-REQ-006 | 规则修改必须执行影响分析。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 66 | UAP-01-003-REQ-007 | 关键资金规则必须采用精确金额类型和明确舍入策略。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 67 | UAP-01-003-REQ-010 | 业务规则不得只存在于前端。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 68 | UAP-01-003-REQ-012 | 关键规则必须有正向、反向、边界和并发测试。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 69 | UAP-01-003-ACC-001 | 核心业务规则有唯一 ID。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 70 | UAP-01-003-ACC-002 | 代码与规则可追溯。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 71 | UAP-01-003-ACC-003 | 关键规则具有自动化验证。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 72 | UAP-01-003-ACC-004 | 冲突规则可以被发现。 | UAP-01-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 73 | UAP-02-001-REQ-001 | 必须识别系统边界、模块边界和外部依赖。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 74 | UAP-02-001-REQ-002 | 必须维护系统架构图和模块依赖图。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 75 | UAP-02-001-REQ-003 | 模块必须遵循明确的职责划分。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 76 | UAP-02-001-REQ-004 | 禁止未经论证的跨模块直接耦合。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 77 | UAP-02-001-REQ-005 | 模块间通信必须使用明确接口。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 78 | UAP-02-001-REQ-006 | 架构变更必须记录 ADR。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 79 | UAP-02-001-REQ-007 | 架构分析必须包含可扩展性、可靠性、安全性和维护成本。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 80 | UAP-02-001-REQ-008 | 关键业务链路必须有端到端架构说明。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 81 | UAP-02-001-REQ-009 | 必须识别单点故障和关键依赖。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 82 | UAP-02-001-REQ-010 | 不得为了形式化而无理由引入微服务或复杂基础设施。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 83 | UAP-02-001-REQ-011 | 架构图必须与实际代码保持一致。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 84 | UAP-02-001-REQ-012 | 架构变更必须执行依赖影响验证。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 85 | UAP-02-001-ACC-001 | 架构图与代码结构一致。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 86 | UAP-02-001-ACC-002 | 模块依赖可分析。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 87 | UAP-02-001-ACC-003 | 关键业务链路可追溯。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 88 | UAP-02-001-ACC-004 | 架构变更有 ADR。 | UAP-02-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 89 | UAP-02-002-REQ-001 | API 必须定义路径、方法、参数、响应、错误码和权限。 | UAP-02-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 90 | UAP-02-002-REQ-007 | 迁移不得静默删除生产数据。 | UAP-02-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 91 | UAP-02-002-REQ-010 | 关键业务操作必须检查并发竞争。 | UAP-02-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 92 | UAP-02-002-REQ-011 | API 变更必须执行兼容性检查。 | UAP-02-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 93 | UAP-02-002-REQ-012 | 数据库模型变更必须同步更新相关测试和文档。 | UAP-02-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 94 | UAP-02-002-REQ-013 | 数据库迁移必须在隔离测试数据库中验证。 | UAP-02-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 95 | UAP-02-002-REQ-014 | 禁止在本次 UAP 建设中擅自连接生产数据库执行写入。 | UAP-02-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 96 | UAP-02-002-ACC-001 | API 定义与实现一致。 | UAP-02-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 97 | UAP-02-002-ACC-003 | 迁移测试通过。 | UAP-02-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 98 | UAP-02-002-ACC-004 | 幂等和并发测试覆盖关键接口。 | UAP-02-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 99 | UAP-02-003-REQ-001 | 重要技术决策必须记录 ADR。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 100 | UAP-02-003-REQ-002 | ADR 包含背景、问题、备选方案、决策、理由、影响和状态。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 101 | UAP-02-003-REQ-003 | 决策必须说明成本和风险。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 102 | UAP-02-003-REQ-004 | 已废弃决策必须记录替代方案。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 103 | UAP-02-003-REQ-005 | 不得仅因为某项技术流行就引入。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 104 | UAP-02-003-REQ-006 | 不得在没有必要时替换现有成熟技术栈。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 105 | UAP-02-003-REQ-007 | 技术决策必须考虑 Uter 现有架构和部署环境。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 106 | UAP-02-003-REQ-008 | 重大依赖变更必须进行兼容性和安全性评估。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 107 | UAP-02-003-REQ-009 | 决策实施后必须验证其实际效果。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 108 | UAP-02-003-REQ-010 | 发现原决策不再成立时，必须提出 ADR 修订。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 109 | UAP-02-003-ACC-001 | 重大技术选择可追溯。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 110 | UAP-02-003-ACC-002 | 不存在无理由的大规模技术栈替换。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 111 | UAP-02-003-ACC-003 | 决策与实际代码一致。 | UAP-02-003 | P2 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 112 | UAP-03-001-REQ-001 | 每个 Agent 必须有唯一 ID、名称、职责和版本。 | UAP-03-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 113 | UAP-03-001-REQ-003 | Agent 必须有明确的任务范围。 | UAP-03-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 114 | UAP-03-001-REQ-005 | Agent 必须支持结构化输入和输出。 | UAP-03-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 115 | UAP-03-001-REQ-006 | Agent 必须具有超时和失败处理机制。 | UAP-03-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 116 | UAP-03-001-REQ-007 | Agent 必须支持可观测性。 | UAP-03-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 117 | UAP-03-001-REQ-008 | Agent 不得将未经验证的推断作为事实输出。 | UAP-03-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 118 | UAP-03-001-REQ-009 | Agent 之间通过明确消息协议协作。 | UAP-03-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 119 | UAP-03-001-REQ-010 | Agent 版本变更必须执行兼容性验证。 | UAP-03-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 120 | UAP-03-001-ACC-003 | Agent 能通过 Runtime 被调用 | UAP-03-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 121 | UAP-03-001-ACC-004 | Agent 接口有测试。 | UAP-03-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 122 | UAP-03-002-REQ-001 | Agent 只能执行分配给自己的任务。 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 123 | UAP-03-002-REQ-002 | 任务必须包含目标、上下文、约束和验收标准。 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 124 | UAP-03-002-REQ-004 | Agent 执行结果必须结构化。 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 125 | UAP-03-002-REQ-005 | 执行结果必须包含状态、摘要、修改文件、测试和证据。 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 126 | UAP-03-002-REQ-006 | Agent 不得伪造工具运行结果。 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 127 | UAP-03-002-REQ-007 | Agent 不得将模型推理结果冒充真实测试。 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 128 | UAP-03-002-REQ-008 | 工具调用必须记录参数摘要和结果。 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 129 | UAP-03-002-REQ-009 | 失败必须返回标准错误分类。 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 130 | UAP-03-002-REQ-010 | Agent 必须遵守任务超时、Token 和资源限制。 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 131 | UAP-03-002-ACC-001 | Agent 执行有权限边界 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 132 | UAP-03-002-ACC-002 | 输出可解析 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 133 | UAP-03-002-ACC-003 | 失败可识别 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 134 | UAP-03-002-ACC-004 | 结果有独立验证。 | UAP-03-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 135 | UAP-03-003-REQ-001 | 任务由 Orchestrator 统一分配。 | UAP-03-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 136 | UAP-03-003-REQ-002 | 多 Agent 必须通过任务 ID 和消息 ID 关联。 | UAP-03-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 137 | UAP-03-003-REQ-003 | 必须明确任务负责人。 | UAP-03-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 138 | UAP-03-003-REQ-006 | Agent 之间不得通过非结构化文本暗中传递关键状态。 | UAP-03-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 139 | UAP-03-003-REQ-007 | 冲突必须交由协调器处理。 | UAP-03-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 140 | UAP-03-003-REQ-011 | 关键业务决策必须记录来源。 | UAP-03-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 141 | UAP-03-003-REQ-012 | 协作失败必须支持重新分配或恢复。 | UAP-03-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 142 | UAP-03-003-ACC-001 | 任务 DAG 可执行 | UAP-03-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 143 | UAP-03-003-ACC-003 | 重复任务能够识别 | UAP-03-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 144 | UAP-03-003-ACC-004 | 协作结果可追溯。 | UAP-03-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 145 | UAP-03-004-REQ-002 | Runtime 中断后必须能够恢复任务。 | UAP-03-004 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 146 | UAP-03-004-REQ-007 | 超时任务必须进入明确的恢复状态。 | UAP-03-004 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 147 | UAP-03-004-ACC-003 | 重复副作用得到防护 | UAP-03-004 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 148 | UAP-03-004-ACC-004 | 恢复证据完整。 | UAP-03-004 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 149 | UAP-04-001-REQ-001 | 遵循项目现有语言和框架约定。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 150 | UAP-04-001-REQ-002 | 优先复用现有模块和基础设施。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 151 | UAP-04-001-REQ-003 | 避免无必要重复实现。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 152 | UAP-04-001-REQ-004 | 类型、命名、异常和日志必须保持一致。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 153 | UAP-04-001-REQ-005 | 禁止提交无效代码、死代码和无用依赖。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 154 | UAP-04-001-REQ-006 | 不得通过忽略类型错误或关闭 Lint 规则规避问题。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 155 | UAP-04-001-REQ-007 | 关键逻辑必须有测试。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 156 | UAP-04-001-REQ-008 | 敏感数据不得写入普通日志。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 157 | UAP-04-001-REQ-009 | API、数据库和业务规则变更必须同步更新文档。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 158 | UAP-04-001-REQ-010 | 复杂逻辑必须有必要的注释和说明。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 159 | UAP-04-001-REQ-011 | 代码修改必须遵守现有架构边界。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 160 | UAP-04-001-REQ-012 | 格式化和静态检查必须纳入自动执行。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 161 | UAP-04-001-ACC-001 | 格式化通过 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 162 | UAP-04-001-ACC-002 | Lint 通过 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 163 | UAP-04-001-ACC-003 | 类型检查通过 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 164 | UAP-04-001-ACC-004 | 关键逻辑测试通过 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 165 | UAP-04-001-ACC-005 | 无新增无效代码。 | UAP-04-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 166 | UAP-04-002-REQ-001 | 每次代码变更必须自动审查。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 167 | UAP-04-002-REQ-002 | 审查范围包含正确性、安全性、性能、可维护性、兼容性和业务逻辑。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 168 | UAP-04-002-REQ-003 | 审查必须结合实际上下文，不得只做文本匹配。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 169 | UAP-04-002-REQ-004 | 必须识别空指针、异常吞噬、权限绕过、注入、竞态和资源泄漏。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 170 | UAP-04-002-REQ-005 | 必须识别金额计算、重复扣费、重复退款和状态不一致风险。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 171 | UAP-04-002-REQ-006 | 必须检查 API 兼容性和数据库迁移风险。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 172 | UAP-04-002-REQ-007 | 必须检查测试是否覆盖修改行为。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 173 | UAP-04-002-REQ-008 | 每个发现必须包含严重程度、文件位置、问题描述、根因和建议。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 174 | UAP-04-002-REQ-009 | 严重问题必须阻断质量门禁。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 175 | UAP-04-002-REQ-010 | 不得把风格偏好伪装为严重缺陷。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 176 | UAP-04-002-REQ-011 | 修复后必须重新审查。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 177 | UAP-04-002-REQ-012 | 审查结果必须保存证据。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 178 | UAP-04-002-ACC-001 | 自动审查引擎可执行 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 179 | UAP-04-002-ACC-002 | 审查结果结构化 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 180 | UAP-04-002-ACC-003 | 关键风险规则有测试 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 181 | UAP-04-002-ACC-004 | 阻断问题能够阻止任务通过。 | UAP-04-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 182 | UAP-04-003-REQ-001 | 依赖必须有明确用途。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 183 | UAP-04-003-REQ-002 | 依赖版本必须受锁文件管理。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 184 | UAP-04-003-REQ-003 | 必须识别未使用、重复和过时依赖。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 185 | UAP-04-003-REQ-004 | 必须扫描已知安全漏洞。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 186 | UAP-04-003-REQ-005 | 依赖升级必须评估兼容性。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 187 | UAP-04-003-REQ-006 | 禁止未经评估自动升级全部依赖。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 188 | UAP-04-003-REQ-007 | 依赖许可证必须满足项目使用要求。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 189 | UAP-04-003-REQ-008 | 不得引入来源不明的二进制和脚本。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 190 | UAP-04-003-REQ-009 | 依赖变更必须执行构建和测试。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 191 | UAP-04-003-REQ-010 | 关键依赖必须记录替代方案。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 192 | UAP-04-003-REQ-011 | 禁止通过删除安全检查来消除扫描结果。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 193 | UAP-04-003-REQ-012 | 必须保存依赖审计报告。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 194 | UAP-04-003-ACC-001 | 锁文件有效 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 195 | UAP-04-003-ACC-002 | 依赖清单可生成 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 196 | UAP-04-003-ACC-003 | 漏洞扫描可执行 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 197 | UAP-04-003-ACC-004 | 依赖变更经过测试。 | UAP-04-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 198 | UAP-05-001-REQ-001 | 质量工程由代码审查、自动化测试、自动修复和质量门禁组成。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 199 | UAP-05-001-REQ-002 | 四项能力必须协同工作。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 200 | UAP-05-001-REQ-003 | 质量检查必须覆盖代码、业务、架构、安全、数据和用户体验。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 201 | UAP-05-001-REQ-004 | 每次变更必须确定影响范围。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 202 | UAP-05-001-REQ-005 | 质量结果必须基于真实工具执行。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 203 | UAP-05-001-REQ-006 | 必须区分单元、集成、端到端和回归测试。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 204 | UAP-05-001-REQ-007 | 测试范围必须与修改风险匹配。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 205 | UAP-05-001-REQ-008 | 关键业务路径必须有端到端测试。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 206 | UAP-05-001-REQ-009 | 失败必须分类并关联缺陷。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 207 | UAP-05-001-REQ-012 | 质量系统自身也必须经过测试。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 208 | UAP-05-001-ACC-001 | 四项能力均真实运行 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 209 | UAP-05-001-ACC-002 | 能够执行完整质量工作流 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 210 | UAP-05-001-ACC-003 | 质量结果可以追溯 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 211 | UAP-05-001-ACC-004 | 关键业务路径有自动化验证。 | UAP-05-001 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 212 | UAP-05-002-REQ-001 | 测试必须与实际功能对应。 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 213 | UAP-05-002-REQ-002 | 单元测试验证独立逻辑。 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 214 | UAP-05-002-REQ-003 | 集成测试验证模块和外部接口边界。 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 215 | UAP-05-002-REQ-004 | 端到端测试验证完整用户流程。 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 216 | UAP-05-002-REQ-005 | 回归测试验证既有功能不被破坏。 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 217 | UAP-05-002-REQ-006 | 必须覆盖正常、异常、边界和权限场景。 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 218 | UAP-05-002-REQ-008 | 测试必须可重复执行。 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 219 | UAP-05-002-REQ-009 | 测试数据必须隔离。 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 220 | UAP-05-002-ACC-001 | 测试套件可执行 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 221 | UAP-05-002-ACC-002 | 关键业务测试通过 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 222 | UAP-05-002-ACC-004 | 测试结果有证据。 | UAP-05-002 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 223 | UAP-05-003-REQ-001 | 自动修复必须从已确认缺陷开始。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 224 | UAP-05-003-REQ-002 | 必须分析根因和影响范围。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 225 | UAP-05-003-REQ-003 | 必须生成修复计划。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 226 | UAP-05-003-REQ-004 | 必须优先修复根因，不得只掩盖症状。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 227 | UAP-05-003-REQ-005 | 修复必须符合代码规范和安全边界。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 228 | UAP-05-003-REQ-006 | 每个根因最多尝试 3 种实质不同的修复方案。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 229 | UAP-05-003-REQ-007 | 修复失败必须保留证据。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 230 | UAP-05-003-REQ-008 | 修复后必须执行相关测试。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 231 | UAP-05-003-REQ-009 | 关键修改必须重新审查。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 232 | UAP-05-003-REQ-010 | 失败后不得无限循环。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 233 | UAP-05-003-REQ-012 | 修复必须生成前后差异和验证报告。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 234 | UAP-05-003-REQ-013 | 修复涉及用户未提交内容时必须保护原始内容。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 235 | UAP-05-003-REQ-014 | 无法安全自动修复时必须标记 BLOCKED。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 236 | UAP-05-003-ACC-001 | 能够自动识别、修复和复验缺陷 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 237 | UAP-05-003-ACC-002 | 能够停止无效重试 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 238 | UAP-05-003-ACC-003 | 修复前后差异可追溯 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 239 | UAP-05-003-ACC-004 | 不会通过破坏测试制造成功。 | UAP-05-003 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 240 | UAP-05-004-REQ-001 | 所有质量门禁必须机器可执行。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 241 | UAP-05-004-REQ-002 | 门禁必须定义输入、执行器、阈值、失败条件和证据。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 242 | UAP-05-004-REQ-003 | 阻断级问题必须失败。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 243 | UAP-05-004-REQ-004 | 高风险业务变更必须执行额外测试。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 244 | UAP-05-004-REQ-005 | 构建、类型检查、Lint、测试和安全检查必须纳入门禁。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 245 | UAP-05-004-REQ-006 | 门禁配置必须版本控制。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 246 | UAP-05-004-REQ-007 | 禁止未经审计临时关闭门禁。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 247 | UAP-05-004-REQ-008 | 门禁失败必须产生明确原因。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 248 | UAP-05-004-REQ-009 | 豁免必须有范围、理由、期限和证据。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 249 | UAP-05-004-REQ-010 | 豁免不能由被审查任务自行创建。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 250 | UAP-05-004-REQ-011 | 所有门禁必须支持单项和全量执行。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 251 | UAP-05-004-REQ-012 | 最终发布检查必须汇总全部门禁结果。 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 252 | UAP-05-004-ACC-001 | 门禁能够真实阻断失败任务 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 253 | UAP-05-004-ACC-002 | 门禁结果可追溯 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 254 | UAP-05-004-ACC-003 | 全量门禁可执行 | UAP-05-004 | P0 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 255 | UAP-06-001-REQ-001 | 所有输入必须进行服务端验证。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 256 | UAP-06-001-REQ-002 | 所有权限必须进行服务端鉴权。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 257 | UAP-06-001-REQ-003 | 必须防护 SQL 注入、XSS、CSRF、SSRF、命令注入和路径穿越。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 258 | UAP-06-001-REQ-004 | 必须防止越权访问和水平/垂直权限提升。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 259 | UAP-06-001-REQ-005 | 密钥必须使用安全配置管理。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 260 | UAP-06-001-REQ-006 | 必须对认证、会话和 Token 生命周期进行检查。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 261 | UAP-06-001-REQ-007 | 必须实施合理限流和防滥用机制。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 262 | UAP-06-001-REQ-008 | 文件上传必须验证类型、大小和存储位置。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 263 | UAP-06-001-REQ-009 | 依赖和构建产物必须进行安全扫描。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 264 | UAP-06-001-REQ-010 | 错误信息不得泄露敏感内部信息。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 265 | UAP-06-001-REQ-011 | 高危漏洞必须阻断质量门禁。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 266 | UAP-06-001-REQ-012 | 安全修复必须执行回归测试。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 267 | UAP-06-001-REQ-013 | 外部模型、渠道和工具返回的数据必须视为不可信输入。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 268 | UAP-06-001-ACC-001 | 安全扫描能够执行 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 269 | UAP-06-001-ACC-002 | 关键安全规则有自动测试 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 270 | UAP-06-001-ACC-003 | 高危问题能够阻断 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 271 | UAP-06-001-ACC-004 | 无敏感数据泄露。 | UAP-06-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 272 | UAP-06-002-REQ-001 | 金额必须采用精确计算类型，不得使用不可靠的浮点计算处理资金。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 273 | UAP-06-002-REQ-005 | 必须防止并发请求造成余额超扣或重复扣费。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 274 | UAP-06-002-REQ-009 | 必须记录资金流水，不得只依赖余额字段。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 275 | UAP-06-002-REQ-014 | Outbox、任务恢复和补偿机制应根据现有架构实现。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 276 | UAP-06-002-REQ-018 | 任何资金差异都必须阻断相关验收。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 277 | UAP-06-002-ACC-001 | 充值和退款状态机可验证。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 278 | UAP-06-002-ACC-002 | 幂等测试通过。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 279 | UAP-06-002-ACC-003 | 并发测试通过。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 280 | UAP-06-002-ACC-004 | 重复回调测试通过。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 281 | UAP-06-002-ACC-005 | 异常恢复测试通过。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 282 | UAP-06-002-ACC-006 | 流水与余额一致性验证通过。 | UAP-06-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 283 | UAP-06-003-REQ-001 | 关键服务必须有健康检查。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 284 | UAP-06-003-REQ-002 | 必须定义超时、重试、退避和熔断策略。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 285 | UAP-06-003-REQ-003 | 必须识别关键依赖故障。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 286 | UAP-06-003-REQ-004 | 关键任务必须能够恢复。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 287 | UAP-06-003-REQ-005 | 必须防止重复执行造成数据损坏。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 288 | UAP-06-003-REQ-006 | 必须记录错误、异常和恢复事件。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 289 | UAP-06-003-REQ-007 | 数据库迁移必须有恢复方案。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 290 | UAP-06-003-REQ-008 | 后台任务必须有失败队列或等效机制。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 291 | UAP-06-003-REQ-009 | 必须验证进程重启后的任务状态。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 292 | UAP-06-003-REQ-010 | 必须验证外部服务不可用时的降级行为。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 293 | UAP-06-003-REQ-011 | 必须记录备份和恢复能力的验证状态。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 294 | UAP-06-003-REQ-012 | 不得声称已经验证生产恢复，除非实际完成了授权的生产恢复演练。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 295 | UAP-06-003-ACC-001 | 关键任务能够恢复。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 296 | UAP-06-003-ACC-002 | 服务异常能够被检测。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 297 | UAP-06-003-ACC-003 | 重试策略有上限。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 298 | UAP-06-003-ACC-004 | 失败恢复有测试证据。 | UAP-06-003 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 299 | UAP-07-001-REQ-001 | Web 功能必须与产品需求对应。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 300 | UAP-07-001-REQ-002 | 页面必须覆盖加载、成功、空状态、失败和权限不足状态。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 301 | UAP-07-001-REQ-003 | 表单必须有字段校验和错误提示。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 302 | UAP-07-001-REQ-004 | 交互必须具有明确反馈。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 303 | UAP-07-001-REQ-005 | 页面必须满足可访问性基本要求。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 304 | UAP-07-001-REQ-006 | 必须检查路由、状态管理和接口错误处理。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 305 | UAP-07-001-REQ-007 | 必须检查性能和资源加载。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 306 | UAP-07-001-REQ-008 | 关键业务流程必须有自动化测试。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 307 | UAP-07-001-REQ-009 | Web 修改必须执行类型检查、Lint、测试和构建。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 308 | UAP-07-001-REQ-010 | UI 必须遵循 Uter 当前有效设计系统；当前设计基线为 UTER Design System 3.0，除非仓库中存在更高版本且已明确生效的正式基线。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 309 | UAP-07-001-REQ-011 | 不得以视觉样式修改破坏业务交互。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 310 | UAP-07-001-REQ-012 | 必须检查不同屏幕尺寸。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 311 | UAP-07-001-ACC-001 | Web 构建通过。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 312 | UAP-07-001-ACC-002 | 关键路由和流程测试通过。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 313 | UAP-07-001-ACC-003 | 页面状态完整。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 314 | UAP-07-001-ACC-004 | 设计规范一致性有验证结果。 | UAP-07-001 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 315 | UAP-07-002-REQ-001 | H5 必须适配移动端视口。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 316 | UAP-07-002-REQ-002 | 必须检查触摸交互和点击区域。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 317 | UAP-07-002-REQ-003 | 必须处理软键盘、滚动和安全区域。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 318 | UAP-07-002-REQ-004 | 必须检查弱网和加载失败状态。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 319 | UAP-07-002-REQ-005 | 必须检查移动端浏览器兼容性。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 320 | UAP-07-002-REQ-006 | 关键业务操作必须避免重复提交。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 321 | UAP-07-002-REQ-007 | 支付相关 H5 必须验证跳转和返回状态，但只能使用模拟交易。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 322 | UAP-07-002-REQ-008 | 页面必须处理网络中断和接口异常。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 323 | UAP-07-002-REQ-009 | 必须检查不同设备尺寸。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 324 | UAP-07-002-REQ-010 | H5 必须与 Web 共享业务规则。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 325 | UAP-07-002-REQ-011 | H5 必须执行构建、测试和必要的端到端验证。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 326 | UAP-07-002-REQ-012 | 不得只根据桌面浏览器截图判断 H5 合格。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 327 | UAP-07-002-ACC-001 | H5 构建通过。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 328 | UAP-07-002-ACC-002 | 移动端关键流程通过。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 329 | UAP-07-002-ACC-003 | 弱网和异常状态得到验证。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 330 | UAP-07-002-ACC-004 | 触摸和布局行为正确。 | UAP-07-002 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 331 | UAP-07-003-REQ-001 | Web 与 H5 必须共享一致的业务定义。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 332 | UAP-07-003-REQ-002 | 相同功能必须有相同的权限规则。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 333 | UAP-07-003-REQ-003 | 相同金额、计费和订单逻辑必须保持一致。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 334 | UAP-07-003-REQ-004 | 平台差异必须有明确记录。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 335 | UAP-07-003-REQ-005 | API 结构和错误码必须统一。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 336 | UAP-07-003-REQ-006 | 必须检查页面、交互、字段、校验和状态差异。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 337 | UAP-07-003-REQ-007 | 必须建立跨平台功能映射。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 338 | UAP-07-003-REQ-008 | 新增功能必须检查所有目标平台。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 339 | UAP-07-003-REQ-009 | 不得将某个平台的功能缺失误判为平台设计差异。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 340 | UAP-07-003-REQ-010 | 必须有跨平台回归测试。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 341 | UAP-07-003-REQ-011 | 差异必须区分合理差异和不合规差异。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 342 | UAP-07-003-REQ-012 | 重大不一致必须阻断验收。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 343 | UAP-07-003-ACC-001 | 跨平台功能映射完整。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 344 | UAP-07-003-ACC-002 | 核心业务行为一致。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 345 | UAP-07-003-ACC-003 | 不合理差异能够被检测。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 346 | UAP-07-003-ACC-004 | 回归测试通过。 | UAP-07-003 | P1 | IMPLEMENTED | BEHAVIOR_EXECUTION/STATIC_EXISTENCE | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 347 | UAP-08-001-REQ-001 | CI 必须执行代码检查、类型检查、测试、构建和安全扫描。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 348 | UAP-08-001-REQ-002 | 检查必须使用真实命令和真实退出码。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 349 | UAP-08-001-REQ-003 | CI 失败必须能够阻断后续发布步骤。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 350 | UAP-08-001-REQ-004 | CI 配置必须纳入版本管理。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 351 | UAP-08-001-REQ-005 | 必须区分本地验证、CI 验证和部署验证。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 352 | UAP-08-001-REQ-007 | 构建产物必须可追溯。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 353 | UAP-08-001-REQ-008 | 不得通过跳过工作流步骤伪造通过。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 354 | UAP-08-001-REQ-009 | 必须检查必要的环境变量是否存在，但不得输出密钥。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 355 | UAP-08-001-REQ-011 | 必须支持本地全量验证。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 356 | UAP-08-001-REQ-012 | 必须生成 CI 验证报告。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 357 | UAP-08-001-ACC-001 | CI 工作流可解析。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 358 | UAP-08-001-ACC-002 | 本地等效验证可执行。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 359 | UAP-08-001-ACC-003 | 失败能够阻断。 | UAP-08-001 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 360 | UAP-08-002-REQ-001 | 部署必须定义环境、版本和依赖。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 361 | UAP-08-002-REQ-002 | 部署前必须执行质量门禁。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 362 | UAP-08-002-REQ-003 | 必须检查配置和环境变量。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 363 | UAP-08-002-REQ-004 | 必须验证数据库迁移兼容性。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 364 | UAP-08-002-REQ-005 | 必须有回滚方案。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 365 | UAP-08-002-REQ-006 | 必须明确回滚对数据库和数据的影响。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 366 | UAP-08-002-REQ-007 | 必须区分代码回滚与数据回滚。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 367 | UAP-08-002-REQ-008 | 部署后必须执行健康检查。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 368 | UAP-08-002-REQ-011 | 本次建设只能在本地或隔离测试环境验证部署流程。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 369 | UAP-08-002-REQ-012 | 不得将部署脚本存在标记为部署已验证。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 370 | UAP-08-002-ACC-001 | 部署流程可执行。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 371 | UAP-08-002-ACC-002 | 测试环境部署可验证。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 372 | UAP-08-002-ACC-003 | 回滚方案有测试证据。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 373 | UAP-08-002-ACC-004 | 生产操作权限得到限制。 | UAP-08-002 | P0 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 374 | UAP-08-003-REQ-001 | 关键服务必须提供健康状态。 | UAP-08-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 375 | UAP-08-003-REQ-006 | 必须监控任务失败、超时和重试。 | UAP-08-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 376 | UAP-08-003-REQ-007 | 必须监控关键业务链路异常。 | UAP-08-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 377 | UAP-08-003-REQ-008 | 日志不得包含明文密钥和敏感信息。 | UAP-08-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 378 | UAP-08-003-REQ-009 | 必须区分业务错误、系统错误和外部依赖错误。 | UAP-08-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 379 | UAP-08-003-REQ-012 | 不得将日志系统存在误判为完整可观测性。 | UAP-08-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 380 | UAP-08-003-ACC-002 | 任务日志可关联。 | UAP-08-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 381 | UAP-08-003-ACC-003 | 敏感信息脱敏。 | UAP-08-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 382 | UAP-08-003-ACC-004 | 故障可定位。 | UAP-08-003 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 383 | UAP-09-001-REQ-001 | 项目知识必须有明确来源。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 384 | UAP-09-001-REQ-002 | 知识必须包含适用范围和更新时间。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 385 | UAP-09-001-REQ-003 | 代码、架构、需求和业务规则必须可关联。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 386 | UAP-09-001-REQ-004 | 必须识别过时、冲突和重复知识。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 387 | UAP-09-001-REQ-005 | 知识更新必须有变更记录。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 388 | UAP-09-001-REQ-006 | Agent 使用知识时必须能够追溯来源。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 389 | UAP-09-001-REQ-007 | 不得将推测作为已确认事实存储。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 390 | UAP-09-001-REQ-008 | 重要决策必须有证据。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 391 | UAP-09-001-REQ-009 | 必须支持知识检索。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 392 | UAP-09-001-REQ-010 | 必须避免将敏感信息写入知识库。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 393 | UAP-09-001-REQ-011 | 知识与实际代码不一致时必须产生差异记录。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 394 | UAP-09-001-REQ-012 | 过时知识必须标记或归档，不能静默继续使用。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 395 | UAP-09-001-ACC-001 | 关键项目知识可检索。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 396 | UAP-09-001-ACC-002 | 知识来源可追溯。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 397 | UAP-09-001-ACC-003 | 过时知识可识别。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 398 | UAP-09-001-ACC-004 | 知识与实现差异可发现。 | UAP-09-001 | P1 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 399 | UAP-09-002-REQ-001 | UAP 必须定期检查规范、配置、执行器和验证器的一致性。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 400 | UAP-09-002-REQ-002 | 必须收集真实运行失败和质量数据。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 401 | UAP-09-002-REQ-003 | 必须识别重复缺陷和系统性根因。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 402 | UAP-09-002-REQ-004 | 必须提出可验证的改进方案。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 403 | UAP-09-002-REQ-005 | 改进必须经过影响分析。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 404 | UAP-09-002-REQ-006 | 不得自行降低安全和质量标准。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 405 | UAP-09-002-REQ-007 | 不得以自动进化为理由绕过权限策略。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 406 | UAP-09-002-REQ-008 | 规范升级必须维护版本和兼容性。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 407 | UAP-09-002-REQ-009 | 旧规范废弃必须记录替代关系。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 408 | UAP-09-002-REQ-010 | 每次进化必须运行相关回归测试。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 409 | UAP-09-002-REQ-011 | 进化失败必须能够恢复原配置。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 410 | UAP-09-002-REQ-012 | 必须记录进化前后指标和证据。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 411 | UAP-09-002-REQ-013 | 必须防止自动修改规范导致循环放宽标准。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 412 | UAP-09-002-REQ-014 | UAP 不得自行授予自己更高权限。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 413 | UAP-09-002-ACC-001 | 能够发现规范与执行偏差。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 414 | UAP-09-002-ACC-002 | 能够提出改进方案。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 415 | UAP-09-002-ACC-003 | 改进过程有验证和回滚。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |
| 416 | UAP-09-002-ACC-004 | 安全和质量门禁不可被自动弱化。 | UAP-09-002 | P2 | IMPLEMENTED | STATIC_EXISTENCE/BEHAVIOR_EXECUTION | 无 | 无 | PROBE_SHARED_EVIDENCE | A-共享证据 | 否 | 需为该需求绑定独立行为断言、真实执行输出与唯一证据引用 |

## 汇总结论

- 416 条逐条甄别后，**无一条可直接改判 VERIFIED**：全部缺乏绑定该需求 ID 的独立、真实执行、可引用的行为证据。
- 415 条属共享证据/静态存在，1 条断言未观测；0 条有证据引用、0 条有独立测试用例。
- 当前矩阵后续补齐的 6 条不改变本报告的 FINAL-ACCEPTANCE 416 条基准；如需交付当前状态，应另出基于当前矩阵的 410 条报告。
- 状态口径维持：`overall_status=PARTIALLY_VERIFIED`、`claim_allowed=false`，不得报最终成功。
- 若要使任一条转为 VERIFIED，必须：为该 requirement ID 绑定独立行为断言 → 真实执行 → 在输出中观测断言标记 → 落盘带 hash 的证据引用 → 重新生成矩阵并绑定 HEAD 与工作树指纹。
