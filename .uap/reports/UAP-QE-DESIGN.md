# UAP-QE 升级设计说明（Phase 3 前置）

## 编号决策

用户要求「文件名称、编号、版本号及目录位置必须遵循当前 UAP 的命名、注册和版本管理规则，不得擅自创建第二套编号体系」。

现有质量域占用 UAP-05-001 ~ UAP-05-004。按域内递增规则，新增三份规范占用：

| 编号 | 文件 | 职责 |
| --- | --- | --- |
| UAP-05-005 | `.uap/quality/UAP-05-005-TEST-TRACEABILITY-AND-SCENARIOS.md` | 测试需求追踪 + 测试场景注册 + 风险分级 |
| UAP-05-006 | `.uap/quality/UAP-05-006-DEEP-TEST-ENGINEERING.md` | 等价类/边界值/组合/状态机/属性/模糊/故障注入/并发幂等/变异/差分 |
| UAP-05-007 | `.uap/quality/UAP-05-007-INDEPENDENT-QUALITY-VALIDATION.md` | 5 类独立 Agent + 4 条质量工作流 + 量化门禁 + 证据版本绑定 |

「UAP-QE」作为 UAP 1.x 内的**质量域能力标签**（Quality Engineering & Continuous Verification），不是独立编号体系。平台版本从 1.0.0 升级为 1.1.0（次版本，兼容现有 32 份规范与全部 Requirement ID）。

## 兼容性决策（硬约束）

`.uap/runtime/_lib/config.mjs:124` 使用 `specs.length === 32`，`:223` 使用 `agents.length === 11`，`:240` 使用 `workflows.length === 7`。此外约 12 处运行时/测试/验证器硬编码同一组数字。为避免「升级破坏既有 37/37 校验」，采用**单一真源基线常量**：在 `config.mjs` 导出 `UAP_BASELINE`，其余模块改为引用，而不是把 32 逐一改成 35 散落维护。

这样：
- 新规范 +3 → 35；新 Agent +5 → 16；新 Workflow +4 → 11；新 Validator +3 → 35。
- Requirement 数量随新规范的「强制性要求/验收条件」章节自然增长，ID 仍按 `<spec-id>-REQ|ACC-<ordinal>` 稳定派生，538 是升级前基线，升级后以真实提取为准。

## fail-closed 保持

- 不修改 `permission-policy.yaml` 的任何 deny 项。
- 不删除、不放宽任何既有测试或断言。
- 不手工把任何状态字段改成 PASS。
- 最终状态仍由 `runtime.status-engine/computeFinalStatus` 依据真实证据计算；达不到即保持未完成状态。
