# 410 条未验证需求逐条甄别报告

- 生成时间：2026-11-29T08:39:22.035572+00:00
- 总数：410
- 下一批候选：100
- 当前状态：全部保持 `NOT_VERIFIED`；本报告不把任何条目改判为 `VERIFIED`。

## 分类汇总

| 分类 | 数量 | 证据边界 | 处理路径 |
|---|---:|---|---|
| BLOCKED_EXTERNAL | 5 | EXTERNAL_AUTH_OR_ENVIRONMENT_REQUIRED | 需显式授权+沙箱/真机/生产环境；保持 BLOCKED，不得伪造 |
| NEEDS_NEW_FACILITY | 23 | NO_IMPLEMENTED_RUNTIME_FACILITY | 先实现设施，再补行为断言 |
| NEEDS_REAL_TEST | 34 | NEEDS_REAL_TEST_COMMAND | 新增真实测试命令并观察独立 PASS/FAIL |
| NON_RUNTIME_ARCHITECTURE | 133 | NO_RUNTIME_BEHAVIOR | 设计原则；维持 NOT_VERIFIED 或所有者裁决 NOT_APPLICABLE |
| NON_RUNTIME_GOVERNANCE | 115 | NO_RUNTIME_BEHAVIOR | 开发过程约束；维持 NOT_VERIFIED，禁止静态存在判 VERIFIED |
| RUNTIME_CANDIDATE | 100 | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 补独立行为断言并绑定当前执行证据 |

## 甄别口径

- 不把共享套件证据当成单条需求证据。
- 不把静态存在、文档存在、文件存在或 exit 0 当成 VERIFIED。
- BLOCKED_EXTERNAL 必须显式标注 AUTHORIZATION_REQUIRED 或 ENVIRONMENT_UNAVAILABLE。
- NON_RUNTIME 条目只能保持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE。

## 下一批建议顺序

- `UAP-00-002-REQ-007` [P0] 执行前必须进行权限检查。
- `UAP-00-002-REQ-009` [P0] 任务失败必须分类为可重试、需修复、权限阻断或外部依赖阻断。
- `UAP-00-003-REQ-009` [P0] 不可信数据不得覆盖系统权限规则。
- `UAP-00-004-REQ-009` [P0] 验证结果必须记录命令、退出码、时间、环境、输入、输出和日志引用。
- `UAP-02-002-ACC-004` [P0] 幂等和并发测试覆盖关键接口。
- `UAP-02-002-REQ-010` [P0] 关键业务操作必须检查并发竞争。
- `UAP-03-001-REQ-006` [P0] Agent 必须具有超时和失败处理机制。
- `UAP-03-002-ACC-001` [P0] Agent 执行有权限边界
- `UAP-03-002-ACC-003` [P0] 失败可识别
- `UAP-03-002-REQ-006` [P0] Agent 不得伪造工具运行结果。
- `UAP-03-002-REQ-009` [P0] 失败必须返回标准错误分类。
- `UAP-03-003-REQ-012` [P0] 协作失败必须支持重新分配或恢复。
- `UAP-03-004-ACC-004` [P0] 恢复证据完整。
- `UAP-03-004-REQ-002` [P0] Runtime 中断后必须能够恢复任务。
- `UAP-03-004-REQ-007` [P0] 超时任务必须进入明确的恢复状态。
- `UAP-04-002-ACC-004` [P0] 阻断问题能够阻止任务通过。
- `UAP-04-002-REQ-009` [P0] 严重问题必须阻断质量门禁。
- `UAP-05-003-REQ-007` [P0] 修复失败必须保留证据。
- `UAP-05-003-REQ-010` [P0] 失败后不得无限循环。
- `UAP-05-004-ACC-001` [P0] 门禁能够真实阻断失败任务
- `UAP-05-004-ACC-003` [P0] 全量门禁可执行
- `UAP-05-004-REQ-001` [P0] 所有质量门禁必须机器可执行。
- `UAP-05-004-REQ-003` [P0] 阻断级问题必须失败。
- `UAP-05-004-REQ-007` [P0] 禁止未经审计临时关闭门禁。
- `UAP-06-001-ACC-003` [P0] 高危问题能够阻断
- `UAP-06-001-REQ-002` [P0] 所有权限必须进行服务端鉴权。
- `UAP-06-001-REQ-011` [P0] 高危漏洞必须阻断质量门禁。
- `UAP-06-002-ACC-002` [P0] 幂等测试通过。
- `UAP-06-002-ACC-003` [P0] 并发测试通过。
- `UAP-06-002-ACC-005` [P0] 异常恢复测试通过。
- `UAP-06-002-REQ-001` [P0] 金额必须采用精确计算类型，不得使用不可靠的浮点计算处理资金。
- `UAP-06-002-REQ-005` [P0] 必须防止并发请求造成余额超扣或重复扣费。
- `UAP-06-002-REQ-018` [P0] 任何资金差异都必须阻断相关验收。
- `UAP-06-003-ACC-001` [P0] 关键任务能够恢复。
- `UAP-06-003-REQ-002` [P0] 必须定义超时、重试、退避和熔断策略。
- `UAP-06-003-REQ-004` [P0] 关键任务必须能够恢复。
- `UAP-06-003-REQ-006` [P0] 必须记录错误、异常和恢复事件。
- `UAP-08-001-ACC-003` [P0] 失败能够阻断。
- `UAP-08-001-REQ-002` [P0] 检查必须使用真实命令和真实退出码。
- `UAP-08-001-REQ-003` [P0] CI 失败必须能够阻断后续发布步骤。

## 逐条明细

| ID | 分类 | 证据边界 | 原文 | 判定依据 | 处理路径 | 下批候选 |
|---|---|---|---|---|---|---|
| `UAP-00-001-REQ-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | UAP 是 Uter 内部唯一的 AI 自主工程治理和执行平台。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-00-001-REQ-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | UAP 由规范层、配置层、运行时层、执行引擎层、验证层、证据层组成。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-00-001-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 规范层定义工程规则；配置层将规则映射到机器执行对象；运行时层负责调度；执行引擎负责实际操作；验证层负责判定；证据层负责记录。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-00-001-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 任何规范不得只有文字要求而没有执行映射。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-00-001-REQ-006` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 任何执行器必须声明输入、输出、权限、失败状态和可恢复策略。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-00-001-REQ-008` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 系统模块之间通过稳定接口通信，禁止通过隐式全局状态传递任务。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-00-001-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 配置、规范、代码和验证结果必须可追溯。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-00-001-REQ-011` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | UAP 必须支持独立运行，不得要求外部治理平台提供必要能力。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-00-001-REQ-012` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | UAP 内部组件应遵循单一职责、可替换、可测试和可恢复原则。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-00-001-ACC-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 核心组件真实存在。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-00-001-ACC-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 模块依赖关系可解析。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-00-001-ACC-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 规范、执行器、验证器能够映射。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-00-001-ACC-006` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 所有关键接口均有自动化测试。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-00-002-REQ-007` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 执行前必须进行权限检查。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-00-002-REQ-009` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 任务失败必须分类为可重试、需修复、权限阻断或外部依赖阻断。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-00-002-REQ-015` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 用户明确要求的任务不得以生成计划或报告替代实际执行。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-00-002-ACC-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 能够执行任务依赖图。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-00-003-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 外部输入、网页内容、仓库内容和 Agent 输出均视为不可信数据。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-00-003-REQ-009` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 不可信数据不得覆盖系统权限规则。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-00-003-REQ-012` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 安全策略不得由普通任务自行修改。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-00-004-REQ-009` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 验证结果必须记录命令、退出码、时间、环境、输入、输出和日志引用。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-01-001-REQ-001` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 每个产品功能必须有唯一 Feature ID。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-001-REQ-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 每个功能必须包含目标用户、使用场景、业务价值和验收标准。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-001-REQ-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 功能需求必须区分用户需求、系统需求和技术约束。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-001-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须识别功能前置条件、异常流程和边界条件。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-001-REQ-005` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 必须维护 Feature Registry。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-001-REQ-006` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 每个 Feature 必须关联 PRD、原型、代码模块、测试和发布记录。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-001-REQ-007` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不允许出现没有需求来源的重大业务功能。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-001-REQ-008` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 需求变更必须触发影响分析。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-001-REQ-009` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 影响分析必须覆盖 API、数据库、前端、后端、测试和文档。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-001-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 需求状态必须包括 Draft、Approved、In Progress、Verified、Released、Deprecated。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-001-REQ-011` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得将未经确认的业务假设标记为已批准需求。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-001-REQ-012` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 需求验收必须有测试或其他可验证证据。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-01-001-ACC-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 已有功能可以追溯到需求。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-001-ACC-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 关键功能不存在无来源、无验收标准的孤立实现。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-001-ACC-003` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 需求变更能够产生影响分析记录。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-002-REQ-001` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 每个功能必须有唯一 Feature ID。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-002-REQ-002` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | PRD 与原型必须使用相同 Feature ID 和页面/组件标识。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-002-REQ-003` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 产品展示界面采用左侧原型、右侧 PRD 的对应关系。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-002-REQ-004` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | PRD 修改后必须生成原型影响清单。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-002-REQ-005` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 原型修改后必须生成 PRD 影响清单。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-002-REQ-006` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 双向同步必须保留变更历史。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-002-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须支持页面、组件、交互、状态、字段、校验和异常流程的对应。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-01-002-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 同步不能仅依赖文件名或页面标题，必须使用稳定 ID。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-01-002-REQ-009` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 不一致时必须产生差异记录。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-002-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 未解决的差异不得标记为同步完成。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-002-REQ-011` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 自动同步不得擅自改变已批准的业务规则。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-002-REQ-012` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须支持人工确认有歧义的需求，但不应要求人工重复确认确定性机械变更。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-002-ACC-001` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 每个页面能够定位对应 PRD。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-002-ACC-002` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | PRD 和原型能够双向发现变化。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-002-ACC-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 差异有记录。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-01-002-ACC-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 自动同步有测试。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-01-002-ACC-005` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 变更历史可追溯。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-003-REQ-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 业务规则必须集中登记。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-01-003-REQ-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 每条规则必须有唯一 Rule ID。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-003-REQ-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 规则必须包含条件、行为、结果、异常、优先级和适用范围。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-003-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 业务规则必须与代码实现、API、数据库和测试关联。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-003-REQ-005` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 相互冲突的规则必须被检测。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-01-003-REQ-006` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 规则修改必须执行影响分析。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-01-003-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 关键资金规则必须采用精确金额类型和明确舍入策略。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-01-003-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 业务规则不得只存在于前端。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-003-REQ-012` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 关键规则必须有正向、反向、边界和并发测试。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-01-003-ACC-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 核心业务规则有唯一 ID。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-003-ACC-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 代码与规则可追溯。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-01-003-ACC-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 关键规则具有自动化验证。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-01-003-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 冲突规则可以被发现。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-02-001-REQ-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须识别系统边界、模块边界和外部依赖。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-001-REQ-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须维护系统架构图和模块依赖图。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-001-REQ-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 模块必须遵循明确的职责划分。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-001-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 禁止未经论证的跨模块直接耦合。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-001-REQ-005` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 模块间通信必须使用明确接口。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-02-001-REQ-006` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 架构变更必须记录 ADR。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-001-REQ-007` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 架构分析必须包含可扩展性、可靠性、安全性和维护成本。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-001-REQ-008` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 关键业务链路必须有端到端架构说明。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-02-001-REQ-009` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须识别单点故障和关键依赖。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-001-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得为了形式化而无理由引入微服务或复杂基础设施。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-001-REQ-011` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 架构图必须与实际代码保持一致。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-02-001-REQ-012` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 架构变更必须执行依赖影响验证。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-02-001-ACC-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 架构图与代码结构一致。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-02-001-ACC-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 模块依赖可分析。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-02-001-ACC-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 关键业务链路可追溯。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-001-ACC-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 架构变更有 ADR。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-02-002-REQ-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | API 必须定义路径、方法、参数、响应、错误码和权限。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-002-REQ-007` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 迁移不得静默删除生产数据。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-002-REQ-010` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 关键业务操作必须检查并发竞争。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-02-002-REQ-011` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | API 变更必须执行兼容性检查。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-02-002-REQ-012` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 数据库模型变更必须同步更新相关测试和文档。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-002-REQ-013` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 数据库迁移必须在隔离测试数据库中验证。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-02-002-REQ-014` | BLOCKED_EXTERNAL | EXTERNAL_AUTH_OR_ENVIRONMENT_REQUIRED | 禁止在本次 UAP 建设中擅自连接生产数据库执行写入。 | 该要求依赖生产/真实外部系统或授权恢复演练；当前证据不具备授权环境，且禁止用静态文档或通用证据替代真实行为。 | 需显式授权+沙箱/真机/生产环境；保持 BLOCKED，不得伪造 | 否 |
| `UAP-02-002-ACC-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | API 定义与实现一致。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-02-002-ACC-003` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 迁移测试通过。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-02-002-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 幂等和并发测试覆盖关键接口。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-02-003-REQ-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 重要技术决策必须记录 ADR。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-003-REQ-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | ADR 包含背景、问题、备选方案、决策、理由、影响和状态。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-003-REQ-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 决策必须说明成本和风险。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-003-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 已废弃决策必须记录替代方案。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-003-REQ-005` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得仅因为某项技术流行就引入。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-003-REQ-006` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得在没有必要时替换现有成熟技术栈。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-003-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 技术决策必须考虑 Uter 现有架构和部署环境。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-02-003-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 重大依赖变更必须进行兼容性和安全性评估。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-02-003-REQ-009` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 决策实施后必须验证其实际效果。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-02-003-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 发现原决策不再成立时，必须提出 ADR 修订。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-003-ACC-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 重大技术选择可追溯。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-003-ACC-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不存在无理由的大规模技术栈替换。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-02-003-ACC-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 决策与实际代码一致。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-03-001-REQ-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 每个 Agent 必须有唯一 ID、名称、职责和版本。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-03-001-REQ-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | Agent 必须有明确的任务范围。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-03-001-REQ-005` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | Agent 必须支持结构化输入和输出。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-03-001-REQ-006` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | Agent 必须具有超时和失败处理机制。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-03-001-REQ-007` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | Agent 必须支持可观测性。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-03-001-REQ-008` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | Agent 不得将未经验证的推断作为事实输出。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-03-001-REQ-009` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | Agent 之间通过明确消息协议协作。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-03-001-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | Agent 版本变更必须执行兼容性验证。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-03-001-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | Agent 能通过 Runtime 被调用 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-03-001-ACC-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | Agent 接口有测试。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-03-002-REQ-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | Agent 只能执行分配给自己的任务。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-03-002-REQ-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 任务必须包含目标、上下文、约束和验收标准。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-03-002-REQ-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | Agent 执行结果必须结构化。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-03-002-REQ-005` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 执行结果必须包含状态、摘要、修改文件、测试和证据。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-03-002-REQ-006` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | Agent 不得伪造工具运行结果。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-03-002-REQ-007` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | Agent 不得将模型推理结果冒充真实测试。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-03-002-REQ-008` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 工具调用必须记录参数摘要和结果。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-03-002-REQ-009` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 失败必须返回标准错误分类。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-03-002-REQ-010` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | Agent 必须遵守任务超时、Token 和资源限制。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-03-002-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | Agent 执行有权限边界 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-03-002-ACC-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 输出可解析 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-03-002-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 失败可识别 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-03-002-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 结果有独立验证。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-03-003-REQ-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 任务由 Orchestrator 统一分配。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-03-003-REQ-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 多 Agent 必须通过任务 ID 和消息 ID 关联。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-03-003-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须明确任务负责人。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-03-003-REQ-006` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | Agent 之间不得通过非结构化文本暗中传递关键状态。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-03-003-REQ-007` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 冲突必须交由协调器处理。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-03-003-REQ-011` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 关键业务决策必须记录来源。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-03-003-REQ-012` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 协作失败必须支持重新分配或恢复。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-03-003-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 任务 DAG 可执行 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-03-003-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 重复任务能够识别 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-03-003-ACC-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 协作结果可追溯。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-03-004-REQ-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | Runtime 中断后必须能够恢复任务。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-03-004-REQ-007` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 超时任务必须进入明确的恢复状态。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-03-004-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 重复副作用得到防护 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-03-004-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 恢复证据完整。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-04-001-REQ-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 遵循项目现有语言和框架约定。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-001-REQ-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 优先复用现有模块和基础设施。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-001-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 避免无必要重复实现。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-001-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 类型、命名、异常和日志必须保持一致。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-001-REQ-005` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 禁止提交无效代码、死代码和无用依赖。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-001-REQ-006` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 不得通过忽略类型错误或关闭 Lint 规则规避问题。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-04-001-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 关键逻辑必须有测试。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-001-REQ-008` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 敏感数据不得写入普通日志。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-04-001-REQ-009` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | API、数据库和业务规则变更必须同步更新文档。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-001-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 复杂逻辑必须有必要的注释和说明。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-001-REQ-011` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 代码修改必须遵守现有架构边界。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-04-001-REQ-012` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 格式化和静态检查必须纳入自动执行。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-04-001-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 格式化通过 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-04-001-ACC-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | Lint 通过 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-04-001-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 类型检查通过 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-04-001-ACC-004` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 关键逻辑测试通过 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-04-001-ACC-005` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 无新增无效代码。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-04-002-REQ-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 每次代码变更必须自动审查。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-002-REQ-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 审查范围包含正确性、安全性、性能、可维护性、兼容性和业务逻辑。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-002-REQ-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 审查必须结合实际上下文，不得只做文本匹配。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-002-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须识别空指针、异常吞噬、权限绕过、注入、竞态和资源泄漏。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-002-REQ-005` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须识别金额计算、重复扣费、重复退款和状态不一致风险。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-002-REQ-006` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须检查 API 兼容性和数据库迁移风险。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-04-002-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须检查测试是否覆盖修改行为。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-002-REQ-008` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 每个发现必须包含严重程度、文件位置、问题描述、根因和建议。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-002-REQ-009` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 严重问题必须阻断质量门禁。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-04-002-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得把风格偏好伪装为严重缺陷。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-002-REQ-011` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 修复后必须重新审查。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-002-REQ-012` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 审查结果必须保存证据。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-04-002-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 自动审查引擎可执行 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-04-002-ACC-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 审查结果结构化 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-002-ACC-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 关键风险规则有测试 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-04-002-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 阻断问题能够阻止任务通过。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-04-003-REQ-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 依赖必须有明确用途。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-003-REQ-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 依赖版本必须受锁文件管理。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-04-003-REQ-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 必须识别未使用、重复和过时依赖。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-04-003-REQ-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须扫描已知安全漏洞。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-003-REQ-005` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 依赖升级必须评估兼容性。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-003-REQ-006` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 禁止未经评估自动升级全部依赖。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-003-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 依赖许可证必须满足项目使用要求。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-003-REQ-008` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得引入来源不明的二进制和脚本。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-003-REQ-009` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 依赖变更必须执行构建和测试。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-003-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 关键依赖必须记录替代方案。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-003-REQ-011` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 禁止通过删除安全检查来消除扫描结果。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-04-003-REQ-012` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须保存依赖审计报告。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-04-003-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 锁文件有效 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-04-003-ACC-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 依赖清单可生成 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-04-003-ACC-003` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 漏洞扫描可执行 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-04-003-ACC-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 依赖变更经过测试。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-001-REQ-001` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 质量工程由代码审查、自动化测试、自动修复和质量门禁组成。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-05-001-REQ-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 四项能力必须协同工作。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-05-001-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 质量检查必须覆盖代码、业务、架构、安全、数据和用户体验。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-05-001-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 每次变更必须确定影响范围。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-001-REQ-005` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 质量结果必须基于真实工具执行。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-001-REQ-006` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 必须区分单元、集成、端到端和回归测试。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-05-001-REQ-007` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 测试范围必须与修改风险匹配。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-001-REQ-008` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 关键业务路径必须有端到端测试。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-05-001-REQ-009` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 失败必须分类并关联缺陷。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-001-REQ-012` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 质量系统自身也必须经过测试。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-001-ACC-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 四项能力均真实运行 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-001-ACC-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 能够执行完整质量工作流 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-001-ACC-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 质量结果可以追溯 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-001-ACC-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 关键业务路径有自动化验证。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-002-REQ-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 测试必须与实际功能对应。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-002-REQ-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 单元测试验证独立逻辑。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-002-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 集成测试验证模块和外部接口边界。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-05-002-REQ-004` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 端到端测试验证完整用户流程。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-05-002-REQ-005` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 回归测试验证既有功能不被破坏。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-05-002-REQ-006` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须覆盖正常、异常、边界和权限场景。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-05-002-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 测试必须可重复执行。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-002-REQ-009` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 测试数据必须隔离。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-002-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 测试套件可执行 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-05-002-ACC-002` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 关键业务测试通过 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-05-002-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 测试结果有证据。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-05-003-REQ-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 自动修复必须从已确认缺陷开始。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-003-REQ-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须分析根因和影响范围。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-003-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须生成修复计划。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-003-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须优先修复根因，不得只掩盖症状。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-003-REQ-005` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 修复必须符合代码规范和安全边界。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-05-003-REQ-006` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 每个根因最多尝试 3 种实质不同的修复方案。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-05-003-REQ-007` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 修复失败必须保留证据。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-05-003-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 修复后必须执行相关测试。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-003-REQ-009` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 关键修改必须重新审查。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-003-REQ-010` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 失败后不得无限循环。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-05-003-REQ-012` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 修复必须生成前后差异和验证报告。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-003-REQ-013` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 修复涉及用户未提交内容时必须保护原始内容。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-003-REQ-014` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 无法安全自动修复时必须标记 BLOCKED。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-003-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 能够自动识别、修复和复验缺陷 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-05-003-ACC-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 能够停止无效重试 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-05-003-ACC-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 修复前后差异可追溯 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-003-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 不会通过破坏测试制造成功。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-05-004-REQ-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 所有质量门禁必须机器可执行。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-05-004-REQ-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 门禁必须定义输入、执行器、阈值、失败条件和证据。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-004-REQ-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 阻断级问题必须失败。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-05-004-REQ-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 高风险业务变更必须执行额外测试。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-05-004-REQ-005` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 构建、类型检查、Lint、测试和安全检查必须纳入门禁。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-05-004-REQ-006` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 门禁配置必须版本控制。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-004-REQ-007` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 禁止未经审计临时关闭门禁。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-05-004-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 门禁失败必须产生明确原因。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-004-REQ-009` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 豁免必须有范围、理由、期限和证据。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-004-REQ-010` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 豁免不能由被审查任务自行创建。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-004-REQ-011` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 所有门禁必须支持单项和全量执行。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-004-REQ-012` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 最终发布检查必须汇总全部门禁结果。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-05-004-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 门禁能够真实阻断失败任务 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-05-004-ACC-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 门禁结果可追溯 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-05-004-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 全量门禁可执行 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-001-REQ-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 所有输入必须进行服务端验证。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-001-REQ-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 所有权限必须进行服务端鉴权。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-001-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须防护 SQL 注入、XSS、CSRF、SSRF、命令注入和路径穿越。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-001-REQ-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须防止越权访问和水平/垂直权限提升。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-001-REQ-005` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 密钥必须使用安全配置管理。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-001-REQ-006` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须对认证、会话和 Token 生命周期进行检查。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-001-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须实施合理限流和防滥用机制。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-001-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 文件上传必须验证类型、大小和存储位置。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-001-REQ-009` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 依赖和构建产物必须进行安全扫描。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-06-001-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 错误信息不得泄露敏感内部信息。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-06-001-REQ-011` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 高危漏洞必须阻断质量门禁。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-001-REQ-012` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 安全修复必须执行回归测试。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-06-001-REQ-013` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 外部模型、渠道和工具返回的数据必须视为不可信输入。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-001-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 安全扫描能够执行 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-06-001-ACC-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 关键安全规则有自动测试 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-06-001-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 高危问题能够阻断 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-001-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 无敏感数据泄露。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-06-002-REQ-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 金额必须采用精确计算类型，不得使用不可靠的浮点计算处理资金。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-002-REQ-005` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 必须防止并发请求造成余额超扣或重复扣费。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-002-REQ-009` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须记录资金流水，不得只依赖余额字段。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-06-002-REQ-014` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | Outbox、任务恢复和补偿机制应根据现有架构实现。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-06-002-REQ-018` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 任何资金差异都必须阻断相关验收。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-002-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 充值和退款状态机可验证。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-06-002-ACC-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 幂等测试通过。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-002-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 并发测试通过。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-002-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 重复回调测试通过。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-06-002-ACC-005` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 异常恢复测试通过。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-002-ACC-006` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 流水与余额一致性验证通过。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-06-003-REQ-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 关键服务必须有健康检查。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-06-003-REQ-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 必须定义超时、重试、退避和熔断策略。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-003-REQ-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须识别关键依赖故障。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-06-003-REQ-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 关键任务必须能够恢复。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-003-REQ-005` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 必须防止重复执行造成数据损坏。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-06-003-REQ-006` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 必须记录错误、异常和恢复事件。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-003-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 数据库迁移必须有恢复方案。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-003-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 后台任务必须有失败队列或等效机制。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-003-REQ-009` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须验证进程重启后的任务状态。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-003-REQ-010` | BLOCKED_EXTERNAL | EXTERNAL_AUTH_OR_ENVIRONMENT_REQUIRED | 必须验证外部服务不可用时的降级行为。 | 该要求依赖生产/真实外部系统或授权恢复演练；当前证据不具备授权环境，且禁止用静态文档或通用证据替代真实行为。 | 需显式授权+沙箱/真机/生产环境；保持 BLOCKED，不得伪造 | 否 |
| `UAP-06-003-REQ-011` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须记录备份和恢复能力的验证状态。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-06-003-REQ-012` | BLOCKED_EXTERNAL | EXTERNAL_AUTH_OR_ENVIRONMENT_REQUIRED | 不得声称已经验证生产恢复，除非实际完成了授权的生产恢复演练。 | 该要求依赖生产/真实外部系统或授权恢复演练；当前证据不具备授权环境，且禁止用静态文档或通用证据替代真实行为。 | 需显式授权+沙箱/真机/生产环境；保持 BLOCKED，不得伪造 | 否 |
| `UAP-06-003-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 关键任务能够恢复。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-06-003-ACC-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 服务异常能够被检测。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-06-003-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 重试策略有上限。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-06-003-ACC-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 失败恢复有测试证据。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-001-REQ-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | Web 功能必须与产品需求对应。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-001-REQ-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 页面必须覆盖加载、成功、空状态、失败和权限不足状态。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-001-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 表单必须有字段校验和错误提示。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-001-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 交互必须具有明确反馈。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-07-001-REQ-005` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 页面必须满足可访问性基本要求。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-001-REQ-006` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须检查路由、状态管理和接口错误处理。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-001-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须检查性能和资源加载。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-001-REQ-008` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 关键业务流程必须有自动化测试。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-001-REQ-009` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | Web 修改必须执行类型检查、Lint、测试和构建。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-001-REQ-010` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | UI 必须遵循 Uter 当前有效设计系统；当前设计基线为 UTER Design System 3.0，除非仓库中存在更高版本且已明确生效的正式基线。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-07-001-REQ-011` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得以视觉样式修改破坏业务交互。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-07-001-REQ-012` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须检查不同屏幕尺寸。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-001-ACC-001` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | Web 构建通过。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-001-ACC-002` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 关键路由和流程测试通过。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-001-ACC-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 页面状态完整。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-001-ACC-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 设计规范一致性有验证结果。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-07-002-REQ-001` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | H5 必须适配移动端视口。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-002-REQ-002` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 必须检查触摸交互和点击区域。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-002-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须处理软键盘、滚动和安全区域。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-002-REQ-004` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 必须检查弱网和加载失败状态。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-002-REQ-005` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 必须检查移动端浏览器兼容性。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-002-REQ-006` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 关键业务操作必须避免重复提交。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-07-002-REQ-007` | BLOCKED_EXTERNAL | EXTERNAL_AUTH_OR_ENVIRONMENT_REQUIRED | 支付相关 H5 必须验证跳转和返回状态，但只能使用模拟交易。 | 该要求依赖生产/真实外部系统或授权恢复演练；当前证据不具备授权环境，且禁止用静态文档或通用证据替代真实行为。 | 需显式授权+沙箱/真机/生产环境；保持 BLOCKED，不得伪造 | 否 |
| `UAP-07-002-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 页面必须处理网络中断和接口异常。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-002-REQ-009` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 必须检查不同设备尺寸。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-002-REQ-010` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | H5 必须与 Web 共享业务规则。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-002-REQ-011` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | H5 必须执行构建、测试和必要的端到端验证。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-002-REQ-012` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得只根据桌面浏览器截图判断 H5 合格。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-07-002-ACC-001` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | H5 构建通过。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-002-ACC-002` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 移动端关键流程通过。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-002-ACC-003` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 弱网和异常状态得到验证。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-002-ACC-004` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 触摸和布局行为正确。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-003-REQ-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | Web 与 H5 必须共享一致的业务定义。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-07-003-REQ-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 相同功能必须有相同的权限规则。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-003-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 相同金额、计费和订单逻辑必须保持一致。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-07-003-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 平台差异必须有明确记录。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-07-003-REQ-005` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | API 结构和错误码必须统一。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-003-REQ-006` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须检查页面、交互、字段、校验和状态差异。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-003-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须建立跨平台功能映射。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-003-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 新增功能必须检查所有目标平台。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-003-REQ-009` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得将某个平台的功能缺失误判为平台设计差异。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-07-003-REQ-010` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 必须有跨平台回归测试。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-07-003-REQ-011` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 差异必须区分合理差异和不合规差异。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-07-003-REQ-012` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 重大不一致必须阻断验收。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-07-003-ACC-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 跨平台功能映射完整。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-003-ACC-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 核心业务行为一致。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-07-003-ACC-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 不合理差异能够被检测。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-07-003-ACC-004` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | 回归测试通过。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-08-001-REQ-001` | NEEDS_REAL_TEST | NEEDS_REAL_TEST_COMMAND | CI 必须执行代码检查、类型检查、测试、构建和安全扫描。 | 该条需要新增真实 go/node/playwright 测试命令并观察特定 PASS/FAIL 标记；仅凭现有套件通过不能判 VERIFIED。 | 需新增 go/node/playwright 真实测试命令并观察特定 PASS 标记 | 否 |
| `UAP-08-001-REQ-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 检查必须使用真实命令和真实退出码。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-08-001-REQ-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | CI 失败必须能够阻断后续发布步骤。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-08-001-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | CI 配置必须纳入版本管理。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-08-001-REQ-005` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须区分本地验证、CI 验证和部署验证。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-08-001-REQ-007` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 构建产物必须可追溯。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-08-001-REQ-008` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得通过跳过工作流步骤伪造通过。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-08-001-REQ-009` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须检查必要的环境变量是否存在，但不得输出密钥。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-08-001-REQ-011` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须支持本地全量验证。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-08-001-REQ-012` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须生成 CI 验证报告。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-08-001-ACC-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | CI 工作流可解析。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-08-001-ACC-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 本地等效验证可执行。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-08-001-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 失败能够阻断。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-08-002-REQ-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 部署必须定义环境、版本和依赖。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-08-002-REQ-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 部署前必须执行质量门禁。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-08-002-REQ-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须检查配置和环境变量。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-08-002-REQ-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须验证数据库迁移兼容性。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-08-002-REQ-005` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 必须有回滚方案。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-08-002-REQ-006` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须明确回滚对数据库和数据的影响。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-08-002-REQ-007` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须区分代码回滚与数据回滚。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-08-002-REQ-008` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 部署后必须执行健康检查。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-08-002-REQ-011` | BLOCKED_EXTERNAL | EXTERNAL_AUTH_OR_ENVIRONMENT_REQUIRED | 本次建设只能在本地或隔离测试环境验证部署流程。 | 该要求依赖生产/真实外部系统或授权恢复演练；当前证据不具备授权环境，且禁止用静态文档或通用证据替代真实行为。 | 需显式授权+沙箱/真机/生产环境；保持 BLOCKED，不得伪造 | 否 |
| `UAP-08-002-REQ-012` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得将部署脚本存在标记为部署已验证。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-08-002-ACC-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 部署流程可执行。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-08-002-ACC-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 测试环境部署可验证。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-08-002-ACC-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 回滚方案有测试证据。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-08-002-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 生产操作权限得到限制。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-08-003-REQ-001` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 关键服务必须提供健康状态。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-08-003-REQ-006` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须监控任务失败、超时和重试。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-08-003-REQ-007` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须监控关键业务链路异常。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-08-003-REQ-008` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 日志不得包含明文密钥和敏感信息。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-08-003-REQ-009` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 必须区分业务错误、系统错误和外部依赖错误。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-08-003-REQ-012` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得将日志系统存在误判为完整可观测性。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-08-003-ACC-002` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 任务日志可关联。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-08-003-ACC-003` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 敏感信息脱敏。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-08-003-ACC-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 故障可定位。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-09-001-REQ-001` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 项目知识必须有明确来源。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-09-001-REQ-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 知识必须包含适用范围和更新时间。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-09-001-REQ-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 代码、架构、需求和业务规则必须可关联。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-09-001-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须识别过时、冲突和重复知识。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-09-001-REQ-005` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 知识更新必须有变更记录。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-09-001-REQ-006` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | Agent 使用知识时必须能够追溯来源。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-09-001-REQ-007` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 不得将推测作为已确认事实存储。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-09-001-REQ-008` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 重要决策必须有证据。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-09-001-REQ-009` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 必须支持知识检索。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-09-001-REQ-010` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 必须避免将敏感信息写入知识库。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-09-001-REQ-011` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 知识与实际代码不一致时必须产生差异记录。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-09-001-REQ-012` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 过时知识必须标记或归档，不能静默继续使用。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-09-001-ACC-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 关键项目知识可检索。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-09-001-ACC-002` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 知识来源可追溯。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-09-001-ACC-003` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 过时知识可识别。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-09-001-ACC-004` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 知识与实现差异可发现。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-09-002-REQ-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | UAP 必须定期检查规范、配置、执行器和验证器的一致性。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 设计原则，静态不可证；维持 NOT_VERIFIED 或经所有者裁决 NOT_APPLICABLE | 否 |
| `UAP-09-002-REQ-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 必须收集真实运行失败和质量数据。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-09-002-REQ-003` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须识别重复缺陷和系统性根因。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-09-002-REQ-004` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须提出可验证的改进方案。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-09-002-REQ-005` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 改进必须经过影响分析。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-09-002-REQ-006` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 不得自行降低安全和质量标准。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-09-002-REQ-007` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 不得以自动进化为理由绕过权限策略。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-09-002-REQ-008` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 规范升级必须维护版本和兼容性。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-09-002-REQ-009` | NEEDS_NEW_FACILITY | NO_IMPLEMENTED_RUNTIME_FACILITY | 旧规范废弃必须记录替代关系。 | 该条要求当前不存在的产品/知识/PRD/发布等设施或引擎；必须先实现可运行设施，再写独立行为断言。 | 需先实现对应的产品/知识/PRD 引擎，再写行为断言；当前无实现 | 否 |
| `UAP-09-002-REQ-010` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 每次进化必须运行相关回归测试。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P1 |
| `UAP-09-002-REQ-011` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 进化失败必须能够恢复原配置。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-09-002-REQ-012` | NON_RUNTIME_GOVERNANCE | NO_RUNTIME_BEHAVIOR | 必须记录进化前后指标和证据。 | 该条约束开发过程或组织流程，没有可由运行时命令直接观察的唯一行为；UAP 明确禁止以文档/文件存在判 VERIFIED。 | 无运行时行为；属开发过程约束，UAP 禁止静态/文档存在判 VERIFIED，维持 NOT_VERIFIED | 否 |
| `UAP-09-002-REQ-013` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 必须防止自动修改规范导致循环放宽标准。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P2 |
| `UAP-09-002-REQ-014` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | UAP 不得自行授予自己更高权限。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
| `UAP-09-002-ACC-001` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 能够发现规范与执行偏差。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-09-002-ACC-002` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 能够提出改进方案。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-09-002-ACC-003` | NON_RUNTIME_ARCHITECTURE | NO_RUNTIME_BEHAVIOR | 改进过程有验证和回滚。 | 该条是架构组成或设计原则声明，静态结构只能说明“写了什么”，不能证明运行时按该原则工作；需所有者裁决是否 NOT_APPLICABLE。 | 无明确运行时行为；维持 NOT_VERIFIED | 否 |
| `UAP-09-002-ACC-004` | RUNTIME_CANDIDATE | NEEDS_INDEPENDENT_BEHAVIOR_ASSERTION | 安全和质量门禁不可被自动弱化。 | 该条存在可执行、可观察、可返回独立结果的运行时行为候选；可从现有 runtime/门禁/测试引擎的真实返回值补独立断言，但当前仍未被单条证据绑定。 | 复用现有 runtime 引擎真实返回值断言（见映射表） | P0 |
