# UAP 持续强制执行机制（Phase 7）

> 基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` ｜ 2026-11-30

## 1. 已接入的强制检查点

| 检查点 | 实现 | 证据 |
| --- | --- | --- |
| 代码提交前（pre-commit hook） | `.githooks/` + 版权头防护（提交 352f44f28 前移） | git hooks 目录 |
| CI 自动检查 | `.github/workflows/ci.yml`：backend build、server、batch、build、doctor、`uap validate --all`、`uap test --all`、full audit、final acceptance | grep `ci.yml` |
| 构建前规范检查 | `uap build`（前端 build:check、go build、typecheck、go vet、design lint、产物校验） | `uap.mjs` cmdBuild |
| 测试前规范检查 | `uap test --all`（UAP 测试 + Uter Go/Bun/构建真实门禁） | CLI |
| 发布前完整验收 | `uap release check`（生产操作一律 BLOCKED）、`uap accept` + final-acceptance-gate | CLI + 门禁 |
| 权限边界 | `permission-policy.yaml` default=deny；policy-engine 动作前 fail-closed；生产/资金/密钥导出/强推/建分支拒绝 | `runtime.test.mjs` 类别5 |

## 2. 单批验收编排（防证据错配）

`.uap/tools/final-remediation-run.mjs` 强制顺序：代码冻结 → 全量测试 → 需求验证 → 最终报告 → 证据清单 → 最终门禁 → 只读完整性核对。通过 `UAP_BATCH_LOCK_ID` 把 15 份报告绑定同一 execution_id；任何源码漂移（指纹变化）fail-closed。这是"持续强制、不可绕过"的核心机制。

## 3. 新增模块/删除模块的规范映射

- 新增：`specification-registry.yaml` + `validator-registry.yaml` + requirement matrix 生成链（`tools/generate-index.mjs`、`requirement-matrix.mjs`）确保新规范必须有执行器与验证器。
- 删除：`registryIntegrity()` 37 项检查含依赖完整性、`architecture-adr-traceability.test.mjs` 校验 ADR 索引与真实文件一致；失效引用会被校验器捕获（如 ADR-0002 退役后 adr_integrity 的 `legacyVersionAdrRemoved` 断言）。

## 4. 自动化边界（遵守授权）

- 可安全自动修复的（如本次 Knip alias 代码级修复）已闭环。
- 涉及生产数据/生产资金/生产数据库/真实支付退款/权限边界的操作，一律走 `permission-policy.yaml` 授权门禁，不自动执行、不绕过。
- 资金验证 `simulated_only`（本批次 `uap audit` 19/19 财务检查全过，simulated_only=true）。

## 5. 违规报告可定位性

所有校验器/测试失败输出含 validator_id、checks 明细、evidence_ref、失败原因（`./uap validate --all` 输出即例：定位到 `cross_platform.web_integrity` 的 `build_execution=BATCH_MISMATCH` 及具体 execution_id），可定位到具体规范与证据。
