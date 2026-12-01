# Runtime Test Report

> 由 `./uap report` 依据真实运行产物生成 · 2026-11-30T20:41:19.833Z · UAP 1.1.0
> 数据来源：`.uap/state/`、`.uap/reports/*.json`、`.uap/evidence/` 与实时文件系统探测。

## 10 个核心组件健康

| 组件 | 结果 | 错误 |
| --- | --- | --- |
| orchestrator | PASS | — |
| task-engine | PASS | — |
| state-machine | PASS | — |
| event-system | PASS | — |
| scheduler | PASS | — |
| resource-manager | PASS | — |
| recovery-engine | PASS | — |
| agent-runtime | PASS | — |
| evidence-engine | PASS | — |
| policy-engine | PASS | — |


## UAP 自身测试

命令：`node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs`

真实退出码：**1**；耗时 311067ms；测试文件 21 个。

```
未校验的证据一律失败
    ok 1 - 缺少绑定字段或哈希未校验的证据一律失败
      ---
      duration_ms: 0.569445
      type: 'test'
      ...
    1..1
ok 130 - 证据链 fail-closed
  ---
  duration_ms: 0.767147
  type: 'suite'
  ...
# Subtest: fixtures are excluded, real self-tests are kept
ok 131 - fixtures are excluded, real self-tests are kept
  ---
  duration_ms: 6.658671
  type: 'test'
  ...
# Subtest: current-execution independent verification is post-audit, not a pre-audit self-test
ok 132 - current-execution independent verification is post-audit, not a pre-audit self-test
  ---
  duration_ms: 3.880477
  type: 'test'
  ...
# Subtest: the intentionally failing repair canaries are never collected
ok 133 - the intentionally failing repair canaries are never collected
  ---
  duration_ms: 0.652183
  type: 'test'
  ...
# Subtest: discovery is fail-closed on non-test / malformed paths
ok 134 - discovery is fail-closed on non-test / malformed paths
  ---
  duration_ms: 0.778731
  type: 'test'
  ...
# Subtest: the CLI actually uses the shared collector (no re-introduced inline filter)
ok 135 - the CLI actually uses the shared collector (no re-introduced inline filter)
  ---
  duration_ms: 2.05025
  type: 'test'
  ...
# Subtest: generated Playwright reports do not invalidate a UAP execution batch
ok 136 - generated Playwright reports do not invalidate a UAP execution batch
  ---
  duration_ms: 1.898212
  type: 'test'
  ...
# Subtest: Playwright test sources and frozen visual baselines remain fingerprint-bound
ok 137 - Playwright test sources and frozen visual baselines remain fingerprint-bound
  ---
  duration_ms: 0.229765
  type: 'test'
  ...
# Subtest: visual baseline generation is disabled by default and requires the explicit update command
ok 138 - visual baseline generation is disabled by default and requires the explicit update command
  ---
  duration_ms: 1.793967
  type: 'test'
  ...
1..138
# tests 228
# suites 29
# pass 221
# fail 7
# cancelled 0
# skipped 0
# todo 0
# duration_ms 310878.754969

```

## 测试文件清单

| 文件 |
| --- |
| .uap/tests/architecture-adr-traceability.test.mjs |
| .uap/tests/ci-workflow-evidence.test.mjs |
| .uap/tests/deployment-drill-classification.test.mjs |
| .uap/tests/execution-identity-race.test.mjs |
| .uap/tests/execution-lifecycle.test.mjs |
| .uap/tests/final-acceptance-capabilities.test.mjs |
| .uap/tests/final-acceptance-negative.test.mjs |
| .uap/tests/final-remediation-regression.test.mjs |
| .uap/tests/fixtures/repair-e2e/full.test.mjs |
| .uap/tests/fixtures/repair-e2e/module.test.mjs |
| .uap/tests/fixtures/repair-e2e/original.test.mjs |
| .uap/tests/fixtures/repair-e2e/regression.test.mjs |
| .uap/tests/independent-repair-review.test.mjs |
| .uap/tests/independent-verification.test.mjs |
| .uap/tests/phase2-requirement-verification.test.mjs |
| .uap/tests/phase2-security-negative.test.mjs |
| .uap/tests/qe-blindspot-async-regression.test.mjs |
| .uap/tests/real-code-repair-boundaries.test.mjs |
| .uap/tests/real-repair-e2e.test.mjs |
| .uap/tests/requirement-behavior-suite.test.mjs |
| .uap/tests/requirement-honesty.test.mjs |
| .uap/tests/runtime.test.mjs |
| .uap/tests/status-consistency.test.mjs |
| .uap/tests/status-snapshot.test.mjs |
| .uap/tests/test-collector.test.mjs |
| .uap/tests/worktree-fingerprint-exclusions.test.mjs |


## 中断恢复

| 检查 | 结果 |
| --- | --- |
| child_process_crashed | true |
| state_persisted_before_crash | true |
| step1_completed_before_crash | true |
| recovery_reached_succeeded | true |
| completed_steps_not_repeated | true |
| recovery_evidence_written | true |

最终状态：SUCCEEDED，整体 ok=true
