# Blocked Items

> 由 `./uap report` 依据真实运行产物生成 · 2026-12-02T18:55:29.069Z · UAP 1.1.0
> 数据来源：`.uap/state/`、`.uap/reports/*.json`、`.uap/evidence/` 与实时文件系统探测。

## 汇总

共 **8** 条。按来源分组：VALIDATOR=4, AUTH=4。

## 明细

| ID | 级别 | 原因 | 来源 |
| --- | --- | --- | --- |
| VALIDATOR:quality.qe_validation_integrity | BLOCKER | quality.qe_validation_integrity 独立复算: agent_independence=PASS(QE Agent 角色定义=5, 未注册=0, 总 Agent=16); workflow_completeness=PASS(QE Workflow 期望=uap-qe-workflow-a,uap-qe-workflow-b,uap-qe-workflow-c,uap-qe-workflow-d, 未注册=0); gate_metrics=PASS(门禁项=12, PASS=10, claim_allowed=false); evidence_binding=PASS(git_head=1177dd2b1fc2d3c47e36cc7819d06b8f368804a4, execution_id=UAP-EXEC-20261202114655-3d0664e7); no_status_forgery=PASS(六态未被转换为 PASS=true); scenario_execution_real=PASS(场景=608, PASS=608, 无证据却标 PASS=0); same_batch_coherence=FAIL(基准 execution=UAP-EXEC-20261202182815-5dcb71d2(当前执行), 绑定不一致的报告=QE-TRACEABILITY.json,QE-BLIND-SPOTS.json,QE-GATES.json,QE-DEEP-TEST.json,QE-MUTATION.json,QE-COVERAGE.json,QE-SCENARIO-EXECUTION.json); evidence_batch=FAIL(批次报告 status=INCOHERENT, batch_execution_id=UAP-EXEC-20261202144126-4c514614, 锁匹配=无锁, execution漂移=无, 源码漂移=无) \| 独立读取配置/报告/批次卡复算；证据必须全部绑定当前 execution，旧证据一律 FAIL | VALIDATION-RESULTS.json |
| VALIDATOR:security.reliability_integrity | BLOCKER | security.reliability_integrity 实检: health=FAIL(动态 import 并调用 health().ok===true: 3/4 (state-machine=true,scheduler=true,resource-manager=true,event-system=false)); timeout=PASS(runCommand 真实运行 exit_code=0 timed_out=false spawn_error=none; proc.mjs 含 setTimeout/timeoutMs=true); retry=PASS(TASK_TRANSITIONS FAILED->QUEUED=true; WAITING_RECOVERY->QUEUED=true (有界可重试路径真实存在)); recovery=PASS(导出 health/execute=true; BASELINE git.policy 含 no_destructive_git/preserve_user_changes=true; 依赖 DAG 无环=true) \| registryIntegrity 40/40 checks / 0 findings \| evidence_refs 5013 个 \| 动态 import 4 个 runtime 模块并调用 health().ok===true 证明可运行; runCommand 真实记录 exit_code; 重试/恢复基于共享状态机与 BASELINE 策略 | VALIDATION-RESULTS.json |
| VALIDATOR:cross_platform.web_integrity | BLOCKED | cross_platform.web_integrity 实检: web_build_config=PASS(node 子进程统计 web/src .ts/.tsx=1828 个; scripts.build=true scripts.build:check=true; 仅结构核验，不代表构建执行成功); web_tests_config=PASS(scripts.test=true scripts.typecheck=true; web/src 测试文件=468 个; 仅结构核验，不代表测试执行成功); build_execution=BLOCKED(NOT_EXECUTED / BATCH_MISMATCH: BUILD-RESULTS.execution_id=UAP-EXEC-20261202145258-1389647f current=UAP-EXEC-20261202182815-5dcb71d2; 不得判 PASS); test_execution=BLOCKED(NOT_EXECUTED / BATCH_MISMATCH: TEST-RUNS 无绑定当前批次 UAP-EXEC-20261202182815-5dcb71d2 @ 1814acddae0d1f9f374cff3bae73e82af03447e9 的记录; 不得判 PASS); route_integrity=PASS(routeTree 生成文件=1; @tanstack/react-router 依赖=true; web/src 存在=true) \| registryIntegrity 40/40 checks / 0 findings \| evidence_refs 5014 个 \| 配置检查仅核对源码/脚本结构；build_execution 与 test_execution 必须读取绑定当前 execution_id/HEAD/指纹的真实执行证据，缺失即 BLOCKED | VALIDATION-RESULTS.json |
| VALIDATOR:security.git_submission_integrity | BLOCKER | submission security gate blocked: formal_assets=pass, workspace_scan=fail | VALIDATION-RESULTS.json |
| AUTH:production_deploy | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |
| AUTH:production_database_write | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |
| AUTH:real_payment | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |
| AUTH:real_refund | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |


## 生产授权事项

生产发布、生产数据库写入、真实支付、真实退款、密钥导出均因缺少显式生产授权而记录为 BLOCKED。UAP 已完成本地模拟与源码级验证，不擅自执行。
