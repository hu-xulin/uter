# UAP 自身完整性验证与检查器正反测试（Phase 4）

> 基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` ｜ 2026-11-30

## 1. 完整性验证结果

| 检查项 | 结果 | 证据 |
| --- | --- | --- |
| 全部文档链接 | 1 处历史残留（已标注 HISTORICAL 的历史报告引用退役 ADR-0002），保留不改写 | Phase 1 扫描 |
| 规范编号唯一性 | PASS（32 唯一） | Phase 2 |
| 规范覆盖率 | 538 Requirement 覆盖 32 规范，字段完整 | Phase 3 |
| 配置格式/解析 | PASS（6 份 YAML 全可解析，见 `runtime.test.mjs` 类别2） | UAP test |
| 脚本静态检查 | PASS（UAP build 内含 mjs 语法检查） | `./uap build` |
| 权限策略测试 | PASS（default=deny，高危/未注册/未声明权限均 DENY） | `runtime.test.mjs` 类别5 |
| 执行入口测试 | PASS（CLI doctor/status/validate/test 真实命令有真实退出码） | 本批次实跑 |
| CI 工作流检查 | `.github/workflows/ci.yml` 已接入 `uap validate --all` 等门禁 | grep 核实 |
| 重复/冲突规范 | 无重复 ID；状态块与正文曾不同步（生成物历史遗留，需单批重生成） | Phase 3 |
| 机器配置与文档一致性 | 版本一致（1.0.0）；退役体系零运行时依赖 | Phase 2 |

## 2. 校验器真实执行

- 修复前：`./uap validate --all` exit=1，30 PASS / 1 FAIL / 1 BLOCKED。
- 修复 Knip duplicate-export（代码级 re-export，非豁免）后：`./uap validate --all` exit=2，31 PASS / 0 FAIL / 1 BLOCKED。
- 唯一 BLOCKED：`cross_platform.web_integrity`，因 build/test 执行证据绑定旧批次（`PROBE_SHARED_EVIDENCE` / `BATCH_MISMATCH`），校验器 fail-closed 拒绝判 PASS。**这是正确行为，不是缺陷**。

## 3. 检查器有效性：正向 + 反向测试

UAP 自带 21 个测试文件，含明确的正向与反向（故意违规）测试：

- 反向测试样例（均为"故意制造违规→检查器必须失败"）：
  - `final-acceptance-negative.test.mjs`：篡改报告 git_head、删除 evidence hash、BLOCKED 改 PASS、重复/缺失 requirement ID → 断言 `verifyFinalReportBindings` / `strictCard` 必须 FAIL。
  - `phase2-security-negative.test.mjs`：N1 无独立证据不得 VERIFIED；N2 哈希/绑定不一致不得 VERIFIED；N3 独立验证失败不得 PASS；N4 沙箱误指生产网关被拒；N5 未授权生产操作被权限策略拒绝。
  - `real-code-repair-boundaries.test.mjs`、`real-repair-e2e.test.mjs`、`execution-identity-race.test.mjs` 等覆盖修复边界、端到端与并发身份竞态。

- 正向测试：`runtime.test.mjs` 14+ 类别覆盖 Runtime 启动、配置加载、规范注册表、Agent 注册、任务 DAG、并行、中断恢复、重试、证据完整性、工作流端到端、安全边界。

## 4. 环境与阻塞（真实披露）

- **并发会话持续改仓库**：基线 HEAD `352f44f28` → 本阶段已变为 `4e27ea814`（期间一次提交）；tracked 修改从 102 增至 121。每次 HEAD/指纹变化都会开启新 execution_id，使前一批次证据失效。
- 因此 `cross_platform.web_integrity` 的 BLOCKED 与 538 需求的 stale 证据**无法在并发写入下收敛**，这是 `ENVIRONMENT_UNAVAILABLE`（工作树不可冻结）类阻塞，不得通过伪造证据或改状态字段消除。
- 单批验收编排器 `.uap/tools/final-remediation-run.mjs` 已实现"代码冻结→全量测试→需求验证→报告→证据清单→最终门禁"的顺序与指纹漂移 fail-closed，但前提是工作树可冻结。**当前环境不满足该前提**。

## 5. 结论

UAP 自身完整性与检查器正反测试机制有效、真实、不可伪造。剩余 BLOCKED 属环境（并发写入导致工作树不可冻结），不是 UAP 质量缺陷。
