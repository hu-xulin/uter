# Runtime Test Report

> 由 `./uap report` 依据真实运行产物生成 · 2026-12-07T15:45:45.320Z · UAP 1.1.0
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

命令：`node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs`

真实退出码：**0**；耗时 273988ms；测试文件 25 个。

```
o positional
ok 175 - parseArgv: unknown bare flags never leak into positional
  ---
  duration_ms: 0.451731
  type: 'test'
  ...
# Subtest: parseArgv: explicit and option flags keep historic semantics
ok 176 - parseArgv: explicit and option flags keep historic semantics
  ---
  duration_ms: 0.424975
  type: 'test'
  ...
# Subtest: fingerprint ignores generated report writes (no self-invalidation)
ok 177 - fingerprint ignores generated report writes (no self-invalidation)
  ---
  duration_ms: 1687.392041
  type: 'test'
  ...
# Subtest: buildExecutionPlan: noParallel produces a single serial group covering all files
ok 178 - buildExecutionPlan: noParallel produces a single serial group covering all files
  ---
  duration_ms: 0.205303
  type: 'test'
  ...
# Subtest: global lock: a lock owned by a dead PID is reclaimed immediately
ok 179 - global lock: a lock owned by a dead PID is reclaimed immediately
  ---
  duration_ms: 2.248693
  type: 'test'
  ...
# Subtest: mergeTapResults: TAP fail count does NOT override exit-code PASS (negative suites)
ok 180 - mergeTapResults: TAP fail count does NOT override exit-code PASS (negative suites)
  ---
  duration_ms: 0.137003
  type: 'test'
  ...
# Subtest: generated Playwright reports do not invalidate a UAP execution batch
ok 181 - generated Playwright reports do not invalidate a UAP execution batch
  ---
  duration_ms: 1.224742
  type: 'test'
  ...
# Subtest: Playwright test sources and frozen visual baselines remain fingerprint-bound
ok 182 - Playwright test sources and frozen visual baselines remain fingerprint-bound
  ---
  duration_ms: 0.207495
  type: 'test'
  ...
# Subtest: visual baseline generation is disabled by default and requires the explicit update command
ok 183 - visual baseline generation is disabled by default and requires the explicit update command
  ---
  duration_ms: 0.7352
  type: 'test'
  ...
1..183
# tests 283
# suites 35
# pass 283
# fail 0
# cancelled 0
# skipped 0
# todo 0
# duration_ms 273858.30585

```

## 测试文件清单

| 文件 |
| --- |
| .uap/tests/architecture-adr-traceability.test.mjs |
| .uap/tests/ci-workflow-evidence.test.mjs |
| .uap/tests/deployment-drill-classification.test.mjs |
| .uap/tests/execution-identity-race.test.mjs |
| .uap/tests/execution-lifecycle.test.mjs |
| .uap/tests/file-hygiene.test.mjs |
| .uap/tests/final-acceptance-capabilities.test.mjs |
| .uap/tests/final-acceptance-negative.test.mjs |
| .uap/tests/final-remediation-regression.test.mjs |
| .uap/tests/fixtures/repair-e2e/full.test.mjs |
| .uap/tests/fixtures/repair-e2e/module.test.mjs |
| .uap/tests/fixtures/repair-e2e/original.test.mjs |
| .uap/tests/fixtures/repair-e2e/regression.test.mjs |
| .uap/tests/independent-repair-review.test.mjs |
| .uap/tests/independent-verification.test.mjs |
| .uap/tests/parallel-isolation.test.mjs |
| .uap/tests/phase2-requirement-verification.test.mjs |
| .uap/tests/phase2-security-negative.test.mjs |
| .uap/tests/qe-blindspot-async-regression.test.mjs |
| .uap/tests/real-code-repair-boundaries.test.mjs |
| .uap/tests/real-repair-e2e.test.mjs |
| .uap/tests/requirement-behavior-suite.test.mjs |
| .uap/tests/requirement-honesty.test.mjs |
| .uap/tests/requirement-matrix-stable-id.test.mjs |
| .uap/tests/runtime.test.mjs |
| .uap/tests/status-consistency.test.mjs |
| .uap/tests/status-snapshot.test.mjs |
| .uap/tests/test-collector.test.mjs |
| .uap/tests/test-orchestrator.test.mjs |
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
