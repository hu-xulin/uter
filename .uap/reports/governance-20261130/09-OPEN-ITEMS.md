# 未完成事项与阻塞原因清单（Phase 8）

| # | 事项 | 状态 | 原因分类 | 真实原因 |
| --- | --- | --- | --- | --- |
| 1 | 538 Requirement 当前批次证据收敛 | 未完成 | ENVIRONMENT_UNAVAILABLE | 并发会话持续改 HEAD/指纹，执行身份每次变化，旧证据失效。需在冻结工作树下单批重跑 `final-remediation-run`。 |
| 2 | `cross_platform.web_integrity` BLOCKED 解除 | 未完成 | ENVIRONMENT_UNAVAILABLE | build/test 证据绑定旧批次（`BATCH_MISMATCH`）；校验器 fail-closed 拒绝判 PASS。需在冻结工作树重跑 build/test 生成当前批次证据。 |
| 3 | `SPECIFICATION-INDEX.md` 状态块与正文不同步 | 未修正 | 依赖单批重生成 | 状态块为旧批次 `FAILED/129`，正文为当前 `IMPLEMENTED_NOT_VERIFIED/0`；属生成物，需 `report --final` 重生成，不手改。 |
| 4 | 409 条 `PROBE_SHARED_EVIDENCE` 需求 | 保持 NOT_VERIFIED | 设计如此（不得改判） | 共享测试套件不构成单条需求独立证据；按红线不得改判 VERIFIED。 |
| 5 | 工作区既有未提交改动 | 未处理 | AUTHORIZATION_REQUIRED | 132 tracked + 612 untracked（设计系统/渠道/百炼价格/监测/插件价格等），按红线不覆盖、不重置、不强推。 |
| 6 | 历史报告 ADR-0002 失效链接 | 保留 | 历史只追加更正 | 位于标注 HISTORICAL 的验收报告，按规范不改写历史快照。 |

## 阻塞解除条件

- 需要一段**无并发写入**的窗口：HEAD 与工作树指纹保持稳定。
- 在该窗口内运行：`./uap build` → `./uap test --all` → `./uap audit` → `./uap report --final` → `./uap accept`（或 `final-remediation-run` 单批编排）。
- 之后 `./uap status` 才能基于当前批次证据给出真实 VERIFIED 判定；在此之前保持 PARTIALLY_VERIFIED。
