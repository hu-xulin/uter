# UAP 内容逐项审计与清理报告（Phase 2）

> 基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` ｜ 2026-11-30
> 审计方式：只读扫描 + 真实命令执行，所有结论有命令证据。

## 1. 审计维度与结果

| 检查项 | 结果 | 证据 |
| --- | --- | --- |
| 规范编号唯一性 | PASS：32 个 ID 无重复 | `specification-registry.yaml` 正则提取 |
| 规范文件存在性 | PASS：32/32 存在 | `os.path.exists` 逐一核对 |
| 校验器编号唯一性 | PASS：32 个无重复 | `validator-registry.yaml` |
| 版本一致性 | PASS：`.uap/VERSION`=1.0.0，7 份 YAML schema_version=1.0，platform_version=1.0.0 | 直接读取 |
| 占位/TODO 内容 | PASS：核心规范层零 TODO/TBD/占位 | grep 扫描 |
| 退役体系运行时依赖 | PASS：0 处运行时依赖；knowledge 引擎仅保留 `RETIRED` 检测常量用于拦截残留引用 | `engines/knowledge/index.mjs:20` |
| `.uap/` 内 Markdown 链接 | 1 处失效：历史报告引用已退役 ADR-0002 | 见下 |
| 校验器真实执行 | 30/32 PASS，1 FAIL，1 BLOCKED | `./uap validate --all` exit=1 |

## 2. A–J 分类结论

- **A 正确且最新（保留）**：规范层 32 份、配置层 8 份、运行时 10 组件、执行引擎、验证层、Schema、执行入口与 CI 集成。
- **B 正确但不完整（补充）**：证据绑定链——tests/validators/build 结果必须绑定当前 execution_id+HEAD+指纹，历史批次证据不可复用。
- **C 内容过时（重生成，不手写）**：`evidence/`、`state/`、`reports/` 共 13843 个运行时产物绑定旧 HEAD；按"历史报告只追加更正不改写"和"文件存在≠证据"，应在当前批次重跑生成，而非改写旧文件。
- **J 无法确认/需真实修复**：3 项曾记录的校验器缺陷（adr_integrity / consistency_integrity 已在工作区既有改动中修复；dependency_integrity 为真实 Knip 失败，已用代码级修复）。

## 3. 失效链接处置

- 文件：`.uap/reports/UAP-UTER-FINAL-ACCEPTANCE-20261116.md`
- 链接：`../../docs/adr/0002-preserve-uds-3-runtime-compatibility-boundary.md`
- 状态：该报告顶部已标注 `HISTORICAL / NOT CURRENT ACCEPTANCE EVIDENCE — 2026-11-17`；ADR-0002 已于本批次前按用户授权退役删除。
- 处置：**保留不改写**。依据：历史报告只追加更正不改写；该链接属历史快照事实，不是当前规范引用。已在资产清单中登记为已知历史残留。

## 4. 本阶段实际修复

| 问题 | 类型 | 修复 | 验证 |
| --- | --- | --- | --- |
| `development.dependency_integrity` FAIL | 真实缺陷（合法兼容别名被 Knip 判为重复导出） | 将 `NEW_API_COMPATIBLE_CHANNEL_TYPES` 改为 `export { X as Y }` re-export 形式，保留别名语义，不删测试、不加裸豁免 | `bunx knip` exit=0；`tsgo --noEmit` exit=0；`channel-identity-isolation.test.ts` 3/3 PASS |
| `architecture.adr_integrity` / `consistency_integrity` | 工作区既有改动已修复 | 本批次未改动，重跑校验器确认不再出现在失败列表 | `./uap validate --all` 最新结果 |

## 5. 未解决项（转入 Phase 4/8）

- `cross_platform.web_integrity` BLOCKED：build/test 证据未绑定当前批次，需在冻结工作树下重跑真实构建与测试。（非代码缺陷）
- 538/538 需求缺当前有效证据、409 条无 evidence record：需在单批编排中重新生成绑定证据。（状态引擎 fail-closed 的正确表现）

## 6. 不改动的既有工作

本批次前工作区有 102 个已修改文件 + 338 个未跟踪产物（含设计系统、渠道、百炼价格、监测、插件价格补齐等既有工作）。本阶段仅新增本报告与 1 处 Knip 代码级修复，未覆盖或删除任何既有改动。
