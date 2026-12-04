# 第 14 章 P0 验收报告：监测系统计费准确性、账单一致性与证据治理

- 基线：`main` 工作区（施工单基线 HEAD `9ec4326`，保留全部并发会话未提交改动）
- 执行日期：2026-12-05 00:10–00:40 CST（会话跨零点）
- 范围：监测系统计费证据质量分级、逐维金额比较器及其在监测报告中的可审计展示
- 结论状态：**PARTIALLY_VERIFIED**（并发环境下 service 全量门禁未稳定通过；真实账单/余额/渠道成本外部证据仍 BLOCKED）

---

## 1. [PHASE-0-MONITOR-AUDIT] 源码映射（只读审计结果）

```
production_billing_chain:
  request_entry:          relay/relay.go / relay/compatible_handler.go（DoResponse → PostTextConsumeQuota）
  usage_parser:           relaykit/dto/billing_usage.go#CanonicalUsage；relay/channel/*/relay-*.go
                          （各上游 usage 提取，含 claude/gemini/openai 方言）
  billing_calculator:     pkg/billingexpr（唯一计费引擎）；service/tiered_settle.go#TryTieredSettle
  pre_consume:            service/billing_session.go#preConsume / service/quota.go#PreConsumeTokenQuota
  settlement:             service/billing.go#SettleBilling / SettleBillingForLog
  refund_or_compensation: service/billing_session.go#Refund / model/refund_intent.go#ExecuteRefundIntent
  bill_storage:           model/log.go#RecordConsumeLog / service/billing_snapshot.go#RecordBillingPriceSnapshot
  channel_cost_chain:     service/billing_financials.go#buildPurchaseCostRows；model/purchase_cost_truth.go
monitor_chain:            service/upstream_monitor_run.go#RunAndPersistUpstreamMonitorScopedWithOptions
                          → service/upstream_monitor_dimensions.go（探针）→ service/upstream_monitor_billing.go#reconcileBilling
                          → model/upstream_monitor.go#UpstreamMonitorReport（持久化）→ controller/upstream_monitor.go
usage_parser:             service/upstream_monitor_billing.go#tokenParamsFromUsage / #responseUsageMismatch
                          / #cacheDimensionsFromUsage；model/billing_usage_semantic.go
billing_calculator:       service/upstream_monitor_billing_independent.go#theoreticalQuotaDetailedWithSemantic
                          / #independentQuotaFromExpression（独立于生产结算引擎重算）
settlement_chain:         reconcileBilling → lookupSettledBillingSnapshot → buildBillingVerificationChain
bill_storage:             model/upstream_monitor.go#UpstreamMonitorReport.Billing/DimensionVerdicts
channel_cost_chain:       service/upstream_monitor_cost.go#monitorProbePurchasePrice；
                          service/upstream_monitor_billing.go#costVerificationFromMonitorEvidence
database_schema:          model/upstream_monitor.go（Task/Report）、model/billing_price_snapshot.go、
                          model/billing_ledger.go#BillingCostBreakdown、model/refund_intent.go
permission_chain:         router/api-router.go:359 /upstream-monitor（RootAuth-only）；
                          middleware/access_token_routes.go:252-261
frontend_monitor_routes:  web/src/features/upstream-monitor/（table / mutate-drawer / report-detail）
existing_tests:           service/upstream_monitor_*_test.go（40+ 文件，含 billing/ratio contract/usage semantic/
                          cache visibility/inflation/injection/thrifty/eligibility/secret guard 等）
missing_tests（本次补齐）: Usage 质量五态分类矩阵、逐维金额比较矩阵（含同总额不同维度抵消）
duplicated_logic:         NONE——独立计算器刻意不调用生产结算引擎，比较器不复制定价逻辑
confirmed_bugs（本次修复）:
  - 监测缺少显式 Usage 证据质量分级：冻结 Usage 无论来源/估算/非法值均不阻断，无法阻止把部分/估算证据当完整计费核验
  - 监测缺少逐维金额比较：只有同请求总 quota 比较（withinTolerance），维度抵消（输入多扣/输出少扣且总额相同）无法识别
potential_bugs（未闭环，非本次范围）: 真实账单/余额/发票四级链 BLOCKED（AUTHORIZATION_REQUIRED）
```

---

## 2. 落地内容

### 2.1 Usage 证据质量五态分类（§14.3）

- 新增 `relaykit/dto/billing_usage_quality.go`：`UsageQuality` 五态 + `ClassifyUsageQuality` + `UsageQualityBlocksPass`
  - 复用现有 `BillingUsage`/`CanonicalUsage`，**不新建平行 UsageSnapshot 结构**（施工单 §14.3.1 要求）
  - 判定优先级：MISSING → INVALID（负值递归覆盖 OpenAI/Claude/Gemini 全部维度）→ ESTIMATED → PARTIAL（方言不可识别）→ VERIFIED
  - 零输出 token **不判缺失**（施工单 §14.3.3 明确约束，已由测试锁定）
  - 只依据 Usage 自身，不读账本/扣款/账单，保证期望侧独立
- 接入：`service/upstream_monitor_billing.go#usageQualityFromFrozenSnapshot` 从同一请求冻结快照派生，`reconcileBilling` 写入 `BillingReconciliation.UsageQuality`（json `usage_quality`，空串兼容历史报告）
- 测试：`relaykit/dto/billing_usage_quality_test.go`（17 场景矩阵）、`service/upstream_monitor_usage_quality_test.go`（8 形态 + recon 暴露）

### 2.2 逐维金额比较器（§14.4）

- 新增 `service/monitor_billing_comparison.go`：`BillingCheckStatus` 六态 + `CompareBillingDetails` + `CompareBilling`（粗粒度入口）+ `chargesFromCostRows`（对接真实冻结成本明细，非孤立工具）
  - 逐维比较：维度身份/计费数量/计费单位/单位价格/维度金额/货币/舍入规则/价格版本/计费规则版本/总金额
  - 金额与数量全部用 `decimal.Decimal` 精确比较，不用 float（施工单 §14.4.2）
  - **同总额不同维度抵消判 MISMATCH**（施工单 §14.4.4 核心）
  - 不支持维度判 UNSUPPORTED，缺失证据判 MISSING_EVIDENCE，版本不一致判 INVALID_VERSION
- 测试：`service/monitor_billing_comparison_test.go`（15 场景，覆盖 §14.4.5 全部五类）

### 2.3 可审计展示（§14.8/§14.9，UDS 8.0.0）

- `web/src/features/upstream-monitor/types.ts`：`BillingReconciliation.usage_quality?: string`
- `upstream-monitor-report-detail.tsx`：Billing reconciliation 区 Status 后展示 Usage quality；非 VERIFIED 明确标注"usage evidence is incomplete, not a full billing check"，**不给绿色 PASS**
- 7 语言 i18n 追加 2 键（英文源字符串键 + 本地化值）
- 测试：`__tests__/usage-quality-display.test.ts`（4 项静态契约）

---

## 3. [MONITOR-BILLING-ACCEPTANCE]

```
SOURCE_MAPPING:              PASS    （见 §1 源码映射，真实路径+函数+调用关系）
USAGE_STANDARDIZATION:       PASS    （五态分类复用现有结构，17+8 测试矩阵）
EXPECTED_BILLING:            PASS    （独立计算器为前序实现，本次未改动；逐维比较器已补）
DIMENSION_COMPARISON:        PASS    （15 场景含同总额维度抵消，decimal 精确）
SETTLEMENT_VERIFICATION:     PASS    （前序四级链，本次 recon 暴露 UsageQuality）
IDEMPOTENCY:                 PASS    （前序 RefundIntent/BillingSnapshot 唯一键，本次未改动）
INVOICE_VERIFICATION:        PASS    （前序供应商发票配对，本次未改动）
UPSTREAM_COST_VERIFICATION:  BLOCKED （真实上游账单/账号授权 AUTHORIZATION_REQUIRED）
EXCHANGE_RATE:               BLOCKED （真实汇率证据需授权；前序 decimal 换算已实现）
ALIYUN_BAILIAN:              BLOCKED （真实渠道账号/账单接口需授权）
UTER_API:                    BLOCKED （真实渠道账号/账单接口需授权）
UTER_ROUTE:                  BLOCKED （真实路由成本语义需授权）
MONITOR_UI:                  PASS    （usage_quality 展示 + 非 VERIFIED 不 PASS，11 文件/91 用例）
SECURITY:                    PASS    （RootAuth-only 路由未改；新字段仅展示脱敏质量枚举）
DATABASE_MIGRATION:          NOT_REQUIRED （均为 JSON 字段/新代码，无表结构变更）
UNIT_TESTS:                  PASS    （relaykit dto 全绿；service 定向全绿；前端监测 91/91）
INTEGRATION_TESTS:           PARTIALLY_VERIFIED （service 全量受并发会话中间态阻塞，见 §4）
E2E_TESTS:                   BLOCKED （隔离环境真实调用需授权，前序已实证环境可用但凭据 BLOCKED）
BUILD:                       PARTIALLY_VERIFIED （service 包在并发稳定窗口 go build 通过；
                                                  并发活跃期 transient 失败）
OVERALL:                     PARTIALLY_VERIFIED
```

---

## 4. 修改文件清单

**新增（6）**
- `relaykit/dto/billing_usage_quality.go`
- `relaykit/dto/billing_usage_quality_test.go`
- `service/monitor_billing_comparison.go`
- `service/monitor_billing_comparison_test.go`
- `service/upstream_monitor_usage_quality_test.go`
- `web/src/features/upstream-monitor/__tests__/usage-quality-display.test.ts`

**修改（11）**
- `service/upstream_monitor_billing.go`（+89：UsageQuality 派生 + 接入）
- `service/upstream_monitor_types.go`（BillingReconciliation.UsageQuality 字段）
- `web/src/features/upstream-monitor/types.ts`
- `web/src/features/upstream-monitor/components/upstream-monitor-report-detail.tsx`
- `web/src/i18n/locales/{en,zh,zh-TW,fr,ja,ru,vi}.json`（各 +2 键）

## 5. 实际执行命令与结果

| 命令 | 结果 |
|---|---|
| `go test ./relaykit/dto/ -count=1` | PASS |
| `go test ./service/ -run 'TestUsageQuality…\|TestCompareBilling…\|TestReconcileBilling…\|TestBuildRuntimeDimensionVerdicts' -count=1` | PASS（并发稳定窗口，2.8s / 9.8s，exit 0） |
| `npx vitest run src/features/upstream-monitor --silent` | PASS，11 文件 / 91 用例，exit 0 |
| `gofmt -l`（全部新增/修改 Go 文件） | 无输出 |
| `git diff --check`（本次改动文件） | 无输出 |
| `go test ./service/ -count=1`（全量） | FAIL：`no such table: price_update_runs`（并发会话新增表未注册迁移），失败栈不含本章文件 |
| `npm run typecheck` | FAIL：5 项错误均在 `channel-model-pricing-summary.test.tsx`（前序遗留，非本章文件） |

## 6. 未解决项 / 阻断

1. **并发会话环境**：本机并发会话在 00:26–00:40 持续改写 `service/price_update_run.go`、`price_update_run_test.go`、`service/billing_tolerance_policy.go`、`web/src/i18n/locales/*.json` 等文件，导致 service 全量测试与 typecheck 无法取得稳定全绿。失败栈均不含本章文件，属并发会话中间态。按纪律未修改这些文件，待并发会话稳定后需重跑：`go test ./service/ -count=1`。
2. **真实账单/余额/渠道成本**：AUTHORIZATION_REQUIRED——需真实上游账号密钥与账单接口授权，红线禁止自生成密钥或读取运营凭据。前序已实证隔离环境可用（端口 3012 + DB 副本），阻塞点为授权而非环境。
3. **生产库迁移**：production_write deny，未执行；本次无表结构变更故 NOT_REQUIRED。
4. **真实端到端**：隔离环境真实调用需授权，未标记为 VERIFIED。

## 7. 复现命令（并发稳定后）

```bash
cd /Users/lincolnhu/uter
go test ./relaykit/dto/ -count=1
go test ./service/ -run 'TestUsageQuality|TestCompareBilling|TestChargesFromCostRows|TestReconcileBilling' -count=1
go test ./service/ -count=1          # 需并发会话稳定
cd web && npx vitest run src/features/upstream-monitor
```

---

**结论**：本次完成第 14 章两个真实缺失能力（Usage 证据质量五态、逐维金额比较器）并接入监测报告可审计展示，测试矩阵真实执行通过。整体维持 **PARTIALLY_VERIFIED**，不宣称 FULLY_VERIFIED。任何一项 BLOCKED 未被自动升级为 PASS。
