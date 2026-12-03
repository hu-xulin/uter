# Runtime Test Report

> 由 `./uap report` 依据真实运行产物生成 · 2026-12-02T18:55:28.128Z · UAP 1.1.0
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

命令：`node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs`

真实退出码：**0**；耗时 196125ms；测试文件 1 个。

```
 权限组全为 deny；配置无 AES/UAES 引用；COMMAND_ALLOWLIST 不含 curl
      ---
      duration_ms: 51.980748
      type: 'test'
      ...
    1..1
ok 14 - 类别14 安全边界
  ---
  duration_ms: 52.252253
  type: 'suite'
  ...
# Subtest: 类别15 质量门禁阻断
    # Subtest: defaultValidator 对未成功步骤/无证据步骤返回 FAIL；合规任务返回 PASS
    ok 1 - defaultValidator 对未成功步骤/无证据步骤返回 FAIL；合规任务返回 PASS
      ---
      duration_ms: 0.65142
      type: 'test'
      ...
    # Subtest: assertTransition(CREATED,SUCCEEDED) 抛 IllegalTransitionError（fail-closed）
    ok 2 - assertTransition(CREATED,SUCCEEDED) 抛 IllegalTransitionError（fail-closed）
      ---
      duration_ms: 0.92789
      type: 'test'
      ...
    1..2
ok 15 - 类别15 质量门禁阻断
  ---
  duration_ms: 1.783308
  type: 'suite'
  ...
# Subtest: 类别16 模拟支付退款
    # Subtest: financialSimulation()：simulated_only=true、>=13 检查、PASS 检查有 evidence 且可追溯真实源码、无真实外部调用
    ok 1 - financialSimulation()：simulated_only=true、>=13 检查、PASS 检查有 evidence 且可追溯真实源码、无真实外部调用
      ---
      duration_ms: 115.943945
      type: 'test'
      ...
    1..1
ok 16 - 类别16 模拟支付退款
  ---
  duration_ms: 116.108633
  type: 'suite'
  ...
# Subtest: 类别17 自动修复闭环
    # Subtest: normalizeSpecHeaders({dryRun:true}) 返回 scanned/fixed/already_ok/unfixable 且连续两次幂等
    ok 1 - normalizeSpecHeaders({dryRun:true}) 返回 scanned/fixed/already_ok/unfixable 且连续两次幂等
      ---
      duration_ms: 120.133149
      type: 'test'
      ...
    1..1
ok 17 - 类别17 自动修复闭环
  ---
  duration_ms: 120.332664
  type: 'suite'
  ...
# Subtest: 类别18 状态机
    # Subtest: TASK_STATES 9 个；legalNext(SUCCEEDED) 为空；canTransition(RUNNING,WAITING_RECOVERY)=true；transition 原地更新并追加合法 history
    ok 1 - TASK_STATES 9 个；legalNext(SUCCEEDED) 为空；canTransition(RUNNING,WAITING_RECOVERY)=true；transition 原地更新并追加合法 history
      ---
      duration_ms: 1.35701
      type: 'test'
      ...
    1..1
ok 18 - 类别18 状态机
  ---
  duration_ms: 1.52434
  type: 'suite'
  ...
1..18
# tests 25
# suites 18
# pass 25
# fail 0
# cancelled 0
# skipped 0
# todo 0
# duration_ms 195847.469242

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
