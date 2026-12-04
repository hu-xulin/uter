# 定价治理施工单第 16 章验收报告：价格版本不可变、历史账单可追溯与安全回滚

- 执行日期：2026-12-05
- 基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 工作区约束：会话开始时已有 400+ 未提交文件（第 1/3/4/5/7/10/12 章及并发会话产物），全部保留；未 reset、未覆盖、未使用 `git add -A`
- 并发约束：本机存在并发会话，同期在改 `controller/channel_model_pricing.go`（第 18 章发布门禁/审批）、`service/pricing_release_gate.go`、`service/pricing_release_approval.go`；本轮不修改这些文件
- 最终状态：**PARTIALLY_VERIFIED**（Phase 6 生产迁移 BLOCKED；E2E 真实账单需外部凭据 AUTHORIZATION_REQUIRED；不宣称 OVERALL VERIFIED）

---

## 1. Phase 0：真实源码映射（只读审计，未改代码）

```text
[PRICE-VERSION-SOURCE-MAP]

official_price_version:
  model/official_price_evidence.go#OfficialPriceEvidence
    逐维证据：EvidenceKey/TierKey/BillingUnit/ModelKey/Dimension/SourceType/
    SourceURL/SourceRecordID/FetchedAt/EffectiveFrom/EffectiveUntil/
    SourceVersion/RawHash/RawCurrency/RawValue/NormalizedUSD/Status/
    Region/Deployment/ServiceTier/ConditionKey
  构建：model/official_price_evidence_wiring.go#buildOfficialPriceEvidence
  状态门禁：model/official_price_evidence.go#OfficialPriceEvidence.IsPublishable
  有效性：model/official_price_evidence_wiring.go#officialEvidenceStatus（含
    EffectiveUntil 过期、24h TTL、5 分钟时钟容忍）

channel_cost_version:
  model/channel_model_pricing.go#ChannelPurchaseCost（含 Status/EvidenceID/
    EvidenceHash/AccountID/Authorization/VerifiedAt/EffectiveFrom/EffectiveUntil）
  真实性：model/purchase_cost_truth.go
  发布门禁：model.ValidatePurchaseCostBeforePublish
  账本：model/billing_ledger.go#BillingCostBreakdown（逐维 RequestId/TaskId/
    ModelName/Dimension/Tier/Quantity/Unit/UnitPriceUSD/AmountUSD）

exchange_rate_version:
  model/billing_exchange_rate.go#BillingExchangeRate（Base/Quote/EffectiveAt/
    Rate/RateDecimal/Source/Version；唯一索引含生效时间，禁止覆盖）
  版本：BillingExchangeRateVersionDecimal（base>quote:decimal，方向入哈希）
  解析：service/billing_fx.go#ResolveExchangeRateAt / ResolveExchangeRateToUSDDecimal
  快照：service/pricing_money_conversion.go#ResolvedExchangeRate

pricing_rule_version:
  model/pricing_cache_invalidation.go#CacheDimPricingRule
  service/channel_batch_pricing.go（唯一规则源 channels.settings.batch_pricing_config）
  service/automatic_pricing_release.go#PricingVersionCandidate.RuleVersions

billing_rule_version:
  pkg/billingexpr/validation.go + ExprHashString
  model/billing_price_snapshot.go#BillingExpression / BillingExpressionHash
  service/billing_expression_golden.go（规范表达式）

published_price_version:
  model/pricing_release.go#PricingRelease（ReleaseID/ChannelID/Version/TaskID/
    ModelScope/ModelSnapshot/SourceVersions/RuleVersions/FXVersion/
    ModelSetHash/PricingDataHash/DiffJSON/VerificationResult/Status/
    PublishResult/FailureReason/RolledBackFrom/CacheStatus）
  生成：service/uterroute_pricing_version.go#pricingReleaseForCandidate

active_version_pointer:
  service/uterroute_pricing_version.go#PricingVersionState.ActiveVersion
  持久化于 options 表；service/durableActiveVersionAndFingerprint 读事务内真值
  CAS：ActivatePricingRelease / ActivatePricingVersion（双重 CAS + 内容指纹）

billing_record_schema:
  model/billing_price_snapshot.go#BillingPriceSnapshot（RequestId/TaskId/
    ModelName/ChannelId/Provider/Region/DeploymentId/PricingVersion/
    PurchaseVersion/BillingMode/BillingExpression/Hash/PriceContract/Hash/
    PurchaseContract/Hash/PriceSource/PurchaseUSD/GroupRatio/UserPricingRatio/
    Currency/FXRate/QuotaPerUnit/UsageSemantic/UsageBreakdown/
    PricingDimensions/PreConsumedQuota/SettledQuota/RefundQuota/SettleStatus）
  持久化凭证：model/billing_ledger.go#BillingFinancialLedger
  供应商对账：model/upstream_billing_invoice.go#UpstreamBillingInvoice

request_record_schema:
  relay/common/relay_info.go#RelayInfo.RequestId / ChannelPricingVersion
  赋值：relay/helper/price.go、relay/relay_task.go（请求开始时冻结）
  快照写入：service/log_info_generate.go → service/billing_snapshot.go#RecordBillingPriceSnapshot
  异步任务：controller/relay.go#RecordBillingPriceSnapshotForTask

monitor_evidence_schema:
  model/upstream_monitor.go#UpstreamMonitorReport（Billing/DimensionVerdicts）
  service/upstream_monitor_billing.go#reconcileBilling
  service/upstream_monitor_billing_independent.go#theoreticalQuotaDetailedWithSemantic
  service/upstream_monitor_billing.go#buildBillingVerificationChain（四级链）

rollback_service:
  model/pricing_release.go#RollbackPricingRelease（创建新版本 + RolledBackFrom）
  service/automatic_pricing_release.go#RollbackAutomaticPricingVersion
  controller/channel_model_pricing.go#RollbackChannelPricingRelease（路由
    ChannelSensitiveWrite 权限，router/channel-router.go:135）

audit_log:
  model/audit_log.go#AuditLog / RecordAuditLog（独立 LOG_DB，category=operation）
  model/log.go#RecordOperationAuditLog
  controller/audit.go#auditOperatorInfo / auditContentEN
  ⚠ 审计前：回滚路径无独立审计事件（第 5 节已补服务层事件构造）

existing_version_immutability:
  PARTIAL（审计前）：只有 CAS 激活改 status；PricingRelease 无字段级
  GORM 守卫，直接 UPDATE model_snapshot/fx_version 可行 → 本次 Phase 1 补齐
existing_historical_snapshot:
  YES：BillingPriceSnapshot 冻结双合同 + 表达式 + usage 语义 + 维度 + 倍率
existing_version_reference:
  PARTIAL：PricingVersion/PurchaseVersion（上游目录版本）已冻结；release_id
  与 FXVersion 未进账单快照（本次未改计费链路，见剩余风险）
existing_rollback_tests:
  YES：TestDiffAndRollbackAutomaticPricingVersion、
  TestRollbackAutomaticPricingVersionExceptionMatrix、
  TestPricingReleaseRollbackDetectsLaterVersion
```

### 1.1 禁止重复建设核对

16.1.2 要求复用的既有能力均已定位并复用，未新建平行版本编号体系：

| 既有能力 | 复用方式 |
|---|---|
| 官方价格证据系统 | 直接读取 `OfficialPriceEvidence`，未新建证据表 |
| 渠道采购价格系统 | `ChannelPurchaseCost` + `BillingCostBreakdown` |
| 统一计费维度 | `ChannelPricingDimensions` / `BillingPriceSnapshot.PricingDimensions` |
| 汇率管理 | `BillingExchangeRateVersionDecimal` / `ResolveExchangeRateAt` |
| B2B/B2C 售价规则 | `batch_pricing_config` / `RuleVersions` |
| 自动更新引擎 | `CommitAutomaticPricingVersion(WithOptions)` |
| 原子发布机制 | `ActivatePricingVersion` 双重 CAS |
| 监测证据系统 | `BillingPriceSnapshot` 冻结契约供 `reconcileBilling` 独立重算 |

---

## 2. 本次修改清单

| 文件 | 阶段 | 变更 |
|---|---|---|
| `model/pricing_release_immutability.go`（新增） | Phase 1 | `PricingRelease.BeforeUpdate` 语义列白名单守卫 + `BeforeDelete` 账本删除守卫 + `ErrPricingReleaseImmutable` |
| `model/pricing_release_immutability_test.go`（新增） | Phase 1 | 11 类语义字段矩阵、生命周期字段放行、struct 绕过、删除、并发修改、回滚不改历史 |
| `service/pricing_snapshot_hash_test.go`（新增） | Phase 1/4 | 可复现哈希矩阵：顺序无关、7 类业务语义敏感、空快照 fail-closed |
| `service/pricing_rollback_audit.go`（新增） | Phase 5 | `PricingRollbackAudit` 结构化事件 + 前置校验 fail-closed + 操作审计 params 投影 |
| `service/pricing_rollback_audit_test.go`（新增） | Phase 5 | 回滚异常矩阵（缺目标/哈希/操作者/原因/自回滚/结果非法/审批缺失） |
| `service/billing_snapshot_historical_test.go`（新增） | Phase 3 | 发布新价后历史账单不变、回滚+规则变更后凭证不变、分页不重算 |

未修改任何生产计费数值、现有价格数据或历史账单，未删除/放宽任何既有测试。

---

## 3. 关键 Diff 摘要

### 3.1 版本不可变守卫（根因源头修补）

原状态：`PricingRelease` 只有 CAS 激活（改 status），但任何代码可直接
`UPDATE pricing_release SET model_snapshot / fx_version / pricing_data_hash ...`
改写已发布版本，历史账单的 release 引用随之失效。

修复：`BeforeUpdate` 用**可变列白名单**（status/published_at/cache_status/
publish_result/failure_reason/rolled_back_from/updated_at）拦全部语义列更新；
`BeforeDelete` 拒绝删除账本任意记录。守卫挂在模型回调上，覆盖所有 UPDATE/
DELETE 路径，而非逐接口打补丁。生命周期更新（CAS 激活、缓存失效）放行。

### 3.2 回滚审计（补齐 16.7.4）

原状态：回滚只创建 `RolledBackFrom` 新版本，无 `rollback_id/operator/reason/
target_content_hash/previous_version_id/result` 操作事件。

修复：新增结构化审计对象 + 前置校验（目标/哈希/操作者/原因/自回滚/结果/
审批），失败一律 fail-closed；`PricingRollbackAuditParams` 复用现有
`RecordOperationAuditLog`，不另造审计体系。

### 3.3 哈希与历史账单测试

复用真实生产函数 `buildPricingFingerprints` / `candidateVersionID`，锁定
16.4 顺序无关与语义敏感；复用 `BillingPriceSnapshot` 真实写入/查询路径，
锁定 16.5 发布新价与回滚都不改写历史实扣与冻结合同。

---

## 4. 测试证据（真实命令与退出码）

| 命令 | 结果 |
|---|---|
| `go test ./model -run 'TestPublishedPricingReleaseIsImmutable\|...' -count=1` | PASS（6 用例组） |
| `go test ./model -count=1 -timeout=8m` | PASS，14.222s 与最终复验 23.735s，均 exit 0 |
| `go test ./service -run 'TestPricingSnapshotHash...\|TestCandidateVersionID...' -count=1` | PASS |
| `go test ./service -run 'TestValidatePricingRollbackAudit...\|TestRequireRollbackApproval\|TestPricingRollbackAuditParams...' -count=1` | PASS |
| `go test ./service -run 'TestHistoricalBill...' -count=1` | PASS |
| `go test ./service -run 'TestPricingSnapshotHash\|TestCandidateVersionID...\|TestValidatePricingRollbackAudit\|TestRequireRollbackApproval\|TestPricingRollbackAuditParams\|TestHistoricalBill\|TestPricingReleaseRollbackDetectsLaterVersion\|TestPricingVersionActivationWritesActiveRelease' -count=1` | PASS，3.222s，exit 0 |
| `go test ./service -count=1 -timeout=12m` | FAIL（11 项，见下方归因） |
| `gofmt -w`（本次新增 6 文件） | exit 0 |
| `git diff --check`（本次 6 文件 + 报告） | exit 0 |

说明：

1. 首次 model 全包运行触发 601s 超时，根因是并发会话同时运行多个
   `go test` 导致系统 load 120；隔离重跑 14.2s PASS。
2. 另一次 model 全包失败是我新增并发测试夹具用 SQLite `:memory:` 多连接
   （`no such table`），已通过 `SetMaxOpenConns(1)` 修正，重跑全包 PASS。
3. service 全包 FAIL 的 11 项（TestAutomaticVersionValidatesPreparedPurchaseContract、
   TestGenericSyncFreezesGroupPurchaseCost、TestUterAPI* 等）失败现场是
   `no such table: pricing_cache_epochs` / `no such table: system_tasks`，
   来自并发会话同期改写的发布链路测试夹具缺表；失败栈中**无本轮任何新增
   文件符号**（`grep pricing_rollback_audit|pricing_snapshot_hash|
   billing_snapshot_historical` 在失败日志中零命中）。隔离运行本轮相关
   全部测试 PASS。三处均为并发环境/夹具问题，未删测试或放宽产品断言。

---

## 5. [PRICE-VERSION-ACCEPTANCE] 逐项结论

```text
SOURCE_MAPPING:              PASS（第 1 节真实路径/结构/函数/调用关系）
VERSION_IMMUTABILITY:        PASS（Phase 1 守卫 + 矩阵；model 全包 PASS）
DIMENSION_SNAPSHOT:          PASS（既有 ChannelPricingDimensions + 冻结测试）
SNAPSHOT_HASH:               PASS（复用生产哈希函数，顺序无关/语义敏感矩阵）
REQUEST_VERSION_BINDING:     PARTIALLY_VERIFIED（请求时冻结已有测试；release_id
                             未进账单快照，见剩余风险）
HISTORICAL_BILLING:          PASS（新增不变性矩阵；发布新价/回滚/分页均不重算）
EXCHANGE_RATE_VERSION:       PARTIALLY_VERIFIED（汇率版本体系与账本快照已存在；
                             账单快照无 FXVersion 字段，见剩余风险）
BILLING_RULE_VERSION:        PARTIALLY_VERIFIED（BillingExpressionHash 冻结；
                             独立 billing_rule_version 字段未进账单）
SAFE_ROLLBACK:               PARTIALLY_VERIFIED（CAS 回滚不改历史已验证；服务层
                             审计事件已补，但 controller 接线因并发会话占用未做）
AUDIT_LOG:                   PARTIALLY_VERIFIED（审计体系存在；回滚事件构造已补，
                             实际写入需 controller 接线）
HISTORICAL_DATA_MIGRATION:   NOT_REQUIRED（本地库无历史价格版本表需迁移；生产
                             数据迁移被 production_write deny，BLOCKED）
ADMIN_UI:                    NOT_VERIFIED（未改 UI；并发会话占用发布/审批前端）
CONCURRENCY:                 PASS（并发修改版本被拒 + CAS 既有测试）
UNIT_TESTS:                  PASS（model 全包 + service 定向全绿）
INTEGRATION_TESTS:           PARTIALLY_VERIFIED（服务层集成测试通过；真实链路未做）
E2E_TESTS:                   BLOCKED（AUTHORIZATION_REQUIRED：真实账单验证需 Root
                             凭据与渠道密钥，用户红线禁止读取运营凭据/创建账号）
BUILD:                       PASS（go build 隐含于 go test 编译；未单独跑全量前端）
OVERALL:                     PARTIALLY_VERIFIED
```

---

## 6. 剩余风险与未解决项（诚实边界）

1. **账单快照未含 `release_id` / `FXVersion` / `BillingRuleVersion` 字段**：现有
   `BillingPriceSnapshot` 冻结了 `PricingVersion`（上游目录版本）、`PriceContractHash`、
   `FXRate`、`BillingExpressionHash`，可还原当时价格/汇率数值与合同，但施工单
   16.5.2 要求的发布账本 ID 与独立版本字段尚未进入账单。补这些字段需贯通
   `ChannelOfficialPricing → ChannelBillingPricing → RelayInfo → BillingPriceSnapshot`
   四个结构体与约 8 个赋值点，属计费核心改动；本机并发会话同期在改发布链路，
   按用户红线「多 AI 客户端不得并发修改同一工作区」本轮不触碰，避免互相覆盖。

2. **回滚审计事件尚未接入 controller**：服务层事件构造和校验已完成，但实际
   `RecordOperationAuditLog` 写入需改 `controller/channel_model_pricing.go`，
   该文件在会话期间被并发会话持续修改（mtime 00:34/00:35），本轮不改。

3. **Phase 6 历史数据迁移**：生产数据库写入被 `permission-policy.yaml` deny；
   本地库 `pricing_release` / `billing_price_snapshots` 为新增表，无历史数据需
   伪造版本，故标 NOT_REQUIRED；真实生产迁移需用户单独授权与备份方案。

4. **E2E 真实账单**：`BLOCKED: AUTHORIZATION_REQUIRED`，与第 12 章同口径。

5. **全量前端门禁与 UAP 编排**：本轮仅改 Go 文件，未跑前端；UAP 全量编排
   约 9–10 分钟且会重写大量证据文件，按项目约定不是逐改动门禁，未运行。

---

## 7. 基线/最终指纹

- 基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 本轮新增文件：6 个（见第 2 节），全部未提交（本机并发会话，按显式清单提交）
- 工作树状态：未提交，未 `git add -A`
