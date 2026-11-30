# Blocked Items

> 由 `./uap report` 依据真实运行产物生成 · 2026-11-30T06:53:31.774Z · UAP 1.0.0
> 数据来源：`.uap/state/`、`.uap/reports/*.json`、`.uap/evidence/` 与实时文件系统探测。

## 汇总

共 **10** 条。按来源分组：VALIDATOR=3, UAP-DEFECT-0008=1, UAP-DEFECT-0009=1, UAP-DEFECT-0010=1, AUTH=4。

## 明细

| ID | 级别 | 原因 | 来源 |
| --- | --- | --- | --- |
| VALIDATOR:architecture.adr_integrity | BLOCKER | architecture.adr_integrity 实检: decision_records=PASS(ADR 索引条目=2; ID 唯一=true; frontmatter ID/status/date 与索引一致=true; Accepted ADR 至少引用 2 个真实文件=true; 规范含 ADR/背景/备选方案/状态=true); decision_traceability=FAIL(依赖标准 UAP-02-001 文件存在=true; ADR 索引/文件/frontmatter 一致=true; Accepted ADR 代码/文档引用存在=true; go.mod/web/package.json 存在=true; 当前 UDS 总纲+Manifest+正式报告为 ACCEPTANCE_READY/accepted=false=true; ADR-0002 已记录 3.0 runtime compatibility boundary 退役授权=false) \| registryIntegrity 37/37 checks / 0 findings \| evidence_refs 13465 个 \| 解析 ADR 索引与 frontmatter、验证唯一 ID/状态/日期、Accepted 决策的真实文件引用及 UDS 当前验收/兼容边界证据 | VALIDATION-RESULTS.json |
| VALIDATOR:cross_platform.web_integrity | BLOCKED | cross_platform.web_integrity 实检: web_build_config=PASS(node 子进程统计 web/src .ts/.tsx=1781 个; scripts.build=true scripts.build:check=true; 仅结构核验，不代表构建执行成功); web_tests_config=PASS(scripts.test=true scripts.typecheck=true; web/src 测试文件=429 个; 仅结构核验，不代表测试执行成功); build_execution=BLOCKED(NOT_EXECUTED / BATCH_MISMATCH: BUILD-RESULTS.execution_id=UAP-EXEC-20261128193918-e84da8fc current=UAP-EXEC-20261130063352-0506affb; 不得判 PASS); test_execution=BLOCKED(NOT_EXECUTED / BATCH_MISMATCH: TEST-RUNS 无绑定当前批次 UAP-EXEC-20261130063352-0506affb @ 684e0affa84290517526a4627c54e98a36323fc1 的记录; 不得判 PASS); route_integrity=PASS(routeTree 生成文件=1; @tanstack/react-router 依赖=true; web/src 存在=true) \| registryIntegrity 37/37 checks / 0 findings \| evidence_refs 13480 个 \| 配置检查仅核对源码/脚本结构；build_execution 与 test_execution 必须读取绑定当前 execution_id/HEAD/指纹的真实执行证据，缺失即 BLOCKED | VALIDATION-RESULTS.json |
| VALIDATOR:cross_platform.consistency_integrity | BLOCKER | cross_platform.consistency_integrity 实检: feature_mapping=FAIL(重复移动端源码树=无; web/src/features 实际 feature 目录数=31; UDS 8.0.0 SSOT/Token Manifest/正式验收报告/Showcase 完整且 accepted=false=true; --ds-* bridge 与 3.0 runtime compatibility boundary 退役证据明确=false; AGENTS.md 绑定当前设计系统总纲=true); api_consistency=PASS(web/src 下 API 客户端/请求封装文件=261; 后端 service/authz 存在=true; 无独立 H5 API 树=true; 前后端共用同一 API 层); business_consistency=PASS(product-model.json source_of_truth=true; i18n locales=14; web/H5 规范依赖同一基线=true (["UAP-01-001"]); 依赖存在=true) \| registryIntegrity 37/37 checks / 0 findings \| evidence_refs 13482 个 \| 源码/配置级一致性真实核对(单一 web/src 源码树/统一 API/共享 SSOT); 真机两端一致性未验证(见 h5_integrity BLOCKED); feature 目录计数=31 | VALIDATION-RESULTS.json |
| UAP-DEFECT-0008 | P1 | architecture.adr_integrity: FAIL | DEFECT-REGISTRY.json |
| UAP-DEFECT-0009 | P1 | cross_platform.web_integrity: BLOCKED | DEFECT-REGISTRY.json |
| UAP-DEFECT-0010 | P1 | cross_platform.consistency_integrity: FAIL | DEFECT-REGISTRY.json |
| AUTH:production_deploy | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |
| AUTH:production_database_write | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |
| AUTH:real_payment | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |
| AUTH:real_refund | BLOCKED_BY_DESIGN | requires explicit production authorization; UAP performs local simulation only | .uap/config/permission-policy.yaml |


## 生产授权事项

生产发布、生产数据库写入、真实支付、真实退款、密钥导出均因缺少显式生产授权而记录为 BLOCKED。UAP 已完成本地模拟与源码级验证，不擅自执行。
