# Blocked Items

> 由 `./uap report` 依据真实运行产物生成 · 2026-11-30T20:41:21.201Z · UAP 1.1.0
> 数据来源：`.uap/state/`、`.uap/reports/*.json`、`.uap/evidence/` 与实时文件系统探测。

## 汇总

共 **6** 条。按来源分组：VALIDATOR=2, AUTH=4。

## 明细

| ID | 级别 | 原因 | 来源 |
| --- | --- | --- | --- |
| VALIDATOR:quality.qe_validation_integrity | BLOCKER | quality.qe_validation_integrity 独立复算: agent_independence=PASS(QE Agent 角色定义=5, 未注册=0, 总 Agent=16); workflow_completeness=PASS(QE Workflow 期望=uap-qe-workflow-a,uap-qe-workflow-b,uap-qe-workflow-c,uap-qe-workflow-d, 未注册=0); gate_metrics=PASS(门禁项=12, PASS=12, claim_allowed=true); evidence_binding=PASS(git_head=ce8035de2b96f2b9078195ae681b1334a27b7ab8, execution_id=UAP-EXEC-20261130195531-9a2d03fa); no_status_forgery=PASS(六态未被转换为 PASS=true); scenario_execution_real=PASS(场景=604, PASS=604, 无证据却标 PASS=0); same_batch_coherence=FAIL(基准 execution=UAP-EXEC-20261130201827-ceea293d(批次锁), 绑定不一致的报告=QE-TRACEABILITY.json,QE-BLIND-SPOTS.json,QE-GATES.json,QE-DEEP-TEST.json,QE-MUTATION.json,QE-COVERAGE.json,QE-SCENARIO-EXECUTION.json); evidence_batch=FAIL(批次报告 status=INCOHERENT, batch_execution_id=UAP-EXEC-20261130201827-ceea293d, 锁匹配=true, execution漂移=无, 源码漂移=有(警告,不影响同批绑定)) \| 独立读取配置/报告/批次卡复算；证据必须全部绑定当前 execution，旧证据一律 FAIL | VALIDATION-RESULTS.json |
| VALIDATOR:cross_platform.web_integrity | BLOCKER | cross_platform.web_integrity 实检: web_build_config=PASS(node 子进程统计 web/src .ts/.tsx=1804 个; scripts.build=true scripts.build:check=true; 仅结构核验，不代表构建执行成功); web_tests_config=PASS(scripts.test=true scripts.typecheck=true; web/src 测试文件=448 个; 仅结构核验，不代表测试执行成功); build_execution=PASS(BUILD-RESULTS 绑定当前批次 UAP-EXEC-20261130201827-ceea293d @ 0bd2f058a35bb35b9402c1971bf3659c8ecbdeea; status=PASS exit_code=0); test_execution=FAIL(TEST-RUNS 当前批次记录=2; exit_codes=1,1; statuses=FAILED_EXECUTED,FAILED_EXECUTED); route_integrity=PASS(routeTree 生成文件=1; @tanstack/react-router 依赖=true; web/src 存在=true) \| registryIntegrity 40/40 checks / 0 findings \| evidence_refs 3631 个 \| 配置检查仅核对源码/脚本结构；build_execution 与 test_execution 必须读取绑定当前 execution_id/HEAD/指纹的真实执行证据，缺失即 BLOCKED | VALIDATION-RESULTS.json |
| AUTH:production_deploy | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |
| AUTH:production_database_write | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |
| AUTH:real_payment | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |
| AUTH:real_refund | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |


## 生产授权事项

生产发布、生产数据库写入、真实支付、真实退款、密钥导出均因缺少显式生产授权而记录为 BLOCKED。UAP 已完成本地模拟与源码级验证，不擅自执行。
