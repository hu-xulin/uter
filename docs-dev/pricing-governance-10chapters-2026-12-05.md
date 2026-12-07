# Uter 定价治理 10 章执行记录与验收状态

- 日期：2026-12-05（北京时间 UTC+8）
- 基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 分支：`main`（未创建/切换分支）
- 工作树：执行前已有 253 项未提交改动（含其他会话产物），本轮**未 reset / 未 clean / 未覆盖**，仅追加与最小修复
- 原则：先真实源码盘点，再改代码；不新建第二套计费/价格系统；不伪造 PASS

## 1. 盘点结论

文档 10 章的大部分要求在仓库中已有实现（前序会话按原 18 章落地）。本轮用契约标识符逐一核对后，确认三类真实缺口：

| 契约 | 盘点结果 | 处理 |
|---|---|---|
| `BILLING_STAGE_1..4` 四阶段命名与状态机 | 0 命中，完全缺失 | 本轮新增 |
| `MONITOR_LAYER_1..5` 五层命名 | 0 命中 | 本轮新增 |
| 监测结算资金隔离证据 | 无专用监测账户/隔离账本判定 | 本轮新增 fail-closed 门禁 |
| `DERIVED_FROM_UPSTREAM` 第四级候选 | 0 命中，无来源仲裁函数 | 本轮新增 |
| `cost_dependency` / `CostDependency` | 0 命中 | 本轮新增 |
| 采购成本真实性五态、资格门禁、证据生命周期 | 已实现（`model/purchase_cost_truth.go`） | 复用，未重写 |

## 2. 本轮代码改动

### 新增

| 文件 | 内容 |
|---|---|
| `service/billing_stage.go` | 四阶段/五层命名空间、七态状态机 `CanTransitionBillingStage`、聚合 `AggregateBillingStageStatus`、`BillingStagesFromChain`（复用唯一真源 `BillingVerificationChain`）、`MonitorLayerForStage` 映射、`EvaluateSettlementIsolation` + `ApplySettlementIsolationGate` |
| `service/billing_stage_test.go` | 命名隔离、逐级映射、聚合优先级、未知态 fail-closed、状态机矩阵、与 `FullyVerified` 一致性、隔离门禁、真实入口接线 |
| `service/sale_price_cost_dependency.go` | `CostDependency` NONE/REQUIRED、声明合法性、`BLOCKED_COST_UNAVAILABLE` 门禁、估算仅预览、依赖变更必须新版本 |
| `service/sale_price_cost_dependency_test.go` | 成本缺失/过期/冲突/估算/未授权逐项阻断、官方价规则独立放行、声明矛盾、版本变更 |
| `model/official_source_priority.go` | 四级来源优先级 `ClassifyOfficialSource`、`ArbitrateOfficialEvidence` 仲裁、`ValidateDerivedCandidate`、`RefreshMustNotExtendExpiry` |
| `model/official_source_priority_test.go` | 推导候选不得覆盖官网、无高优先级时仅作候选、原始证据必填、同层冲突、低优先级不覆盖、刷新不得延长有效期、身份不合并 |

### 修改

| 文件 | 变更 |
|---|---|
| `service/upstream_monitor_types.go` | `BillingReconciliation` 新增 `billing_stages`、`settlement_isolation` 字段（既有 `verification` / `fully_verified` 语义不变） |
| `service/upstream_monitor_billing.go` | 在唯一收口 `defer` 中派生四阶段视图并施加资金隔离门禁 |
| `web/src/features/upstream-monitor/types.ts` | 新增 `BillingStageSet` / `BillingStageStatus` / `SettlementIsolationStatus` |
| `web/src/features/upstream-monitor/lib/billing-verification.ts` | 新增 `billingStageRows`（只透传后端结论）、`billingStagesPass`（只认后端 aggregate） |
| `web/src/features/upstream-monitor/lib/__tests__/billing-verification.test.ts` | 四阶段透传、旧报告不显示通过、未知态 BLOCKED、聚合只认后端 |
| `web/src/features/upstream-monitor/components/upstream-monitor-report-detail.tsx` | 渲染四阶段与隔离状态（精确插入，未触碰同文件既有的 `usage_quality` 改动） |
| `service/price_update_run_detail_test.go` | 修复 3 处符号引用（`Channel.CreatedAt`→`CreatedTime`、`PriceVerificationStatusVerified`→`PriceVerificationVerified`、`PurchaseCostConfirmed`→`PurchaseCostManualConfirmed`）；该文件为本轮前已存在的未跟踪破损文件，导致整个 `service` 包测试无法编译，修复不删除测试、不放宽断言 |

## 3. 测试证据

```text
go build ./...                                   exit 0
go vet ./model/ ./service/ ./controller/         exit 0
go test ./model/ ./service/ -count=1             ok  model 15.570s / service 36.993s
go test ./controller/ -run 'Pricing|Channel|Official' -count=1   ok 15.842s
npx vitest run src/features/upstream-monitor     11 files / 95 tests passed
npx tsc --noEmit（监测模块）                     无相关错误
```

关键断言：

- Stage1/2 PASS 但 Stage3 无真实供应商账单 → 聚合 `NOT_VERIFIED`，非 PASS；
- Stage4 无真实用户扣费流水 → 聚合非 PASS；
- 任一级 FAIL → 聚合 FAIL；任一级 BLOCKED → 至少 BLOCKED；
- 未知状态 → 聚合 BLOCKED（不是 PASS）；
- `INVALIDATED` 优先于一切，旧 PASS 不得继续生效；
- 隔离未证明（`NOT_PROVEN`）→ Stage4 降为 `NOT_VERIFIED`；
- 隔离违规（`VIOLATED`）→ Stage4 `BLOCKED`；
- 第四级推导候选不得覆盖有效官网证据，且最高状态只能是 `NEEDS_REVIEW`；
- 成本型规则在成本缺失/过期/冲突/估算/未授权时返回 `BLOCKED_COST_UNAVAILABLE`，不按 0 成本计算。

## 4. 逐章状态

| 章 | 主题 | 状态 | 依据 |
|---|---|---|---|
| 1 | 官方价证据与验证治理 | PARTIALLY_VERIFIED | 证据身份/有效期/验证态已实现；本轮补第四级候选与仲裁并有测试；真实来源采集未在本次运行 |
| 2 | 官方价与采购成本隔离 | PARTIALLY_VERIFIED | `purchase_cost_truth` 五态、资格门禁、审计、证据生命周期、迁移已实现并有测试；真实账号报价未验证 |
| 3 | 多维售价规则引擎 | PARTIALLY_VERIFIED | 基准声明与成本依赖门禁已实现；完整 AST 解析/校验/执行未在本轮逐一核验 |
| 4 | 自动同步与版本治理 | PARTIALLY_VERIFIED | 发布状态机/资格检查器/审批绑定/原子发布已存在（前序会话）；并发 CAS 与事件幂等未在本次重跑 |
| 5 | 计费冻结合同与异步任务 | PARTIALLY_VERIFIED | 冻结快照与任务重试契约已实现；监测请求级冻结合同未落地（缺可信 `is_monitoring` 上下文） |
| 6 | 监测用量一致性与四阶段账单 | PARTIALLY_VERIFIED | 本轮补齐命名/状态机/聚合/隔离门禁并接线、有测试；Stage3 供应商真实账单与 Stage4 隔离账户流水 `NOT_VERIFIED` |
| 7 | 专用渠道适配器与生命周期 | PARTIALLY_VERIFIED | 百炼/Uter-API/Uter Route 适配器已存在；Uter Route 全量在售模型核算未执行 |
| 8 | 前端定价页与渠道管理交互 | PARTIALLY_VERIFIED | 本轮补四阶段类型/透传/UI 与测试；逐卡片全量浏览器验收未执行（3001 未起） |
| 9 | 全链路自动化与故障恢复 | PARTIALLY_VERIFIED | 恢复/回滚审计已存在；故障注入与并发调度未执行 |
| 10 | 生产验收与真实业务证据 | BLOCKED | 真实供应商账单、专用监测账户、生产库写入均不可得 |

**整体状态：`PARTIALLY_VERIFIED`**（不高于最弱关键门禁）。

## 5. 未完成与阻塞

| 项 | 状态 | 原因 |
|---|---|---|
| 供应商真实账单（Stage 3） | NOT_VERIFIED | 无供应商账单导入/授权 |
| 隔离监测账户流水（Stage 4） | NOT_VERIFIED | 无专用监测账户与隔离账本证据，`settlement_isolation=NOT_PROVEN` |
| 监测请求级冻结合同（第 5 章） | 未实施 | 需服务端可信 `is_monitoring` 上下文，涉及请求链路改造，未授权 |
| Uter Route 全量模型核算（第 7 章） | 未执行 | 需真实账号与在售模型快照 |
| 浏览器逐卡片验收（第 8/10 章） | 未执行 | `:3001` 未启动，`:3000` 为托管旧二进制，未授权重启 |
| 生产库写入/迁移执行（第 10 章） | BLOCKED | 生产写权限拒绝 |

## 6. 行为影响说明

`billing_stages` 与 `settlement_isolation` 是新增字段，既有 `verification`、`fully_verified` 与历史报告读取行为完全不变。新增字段的结论是 fail-closed：当前系统没有隔离证据，因此 Stage 4 在新视图中显示 `NOT_VERIFIED`，聚合不会是 PASS。这是对「理论成本冒充实际扣费」的纠正，不是伪造失败。

## 7. 最终结论

- 已由源码与测试证明：四阶段命名/状态机/聚合、五层映射、资金隔离门禁、来源优先级与第四级候选、成本依赖门禁、前端只透传不重算。
- 尚未由真实上游/账单证明：Stage 3 供应商实际扣费、Stage 4 隔离结算流水、各渠道真实账号采购价。
- 因此不得报告 FULLY_VERIFIED；当前为 `PARTIALLY_VERIFIED`，阻塞项如上。
