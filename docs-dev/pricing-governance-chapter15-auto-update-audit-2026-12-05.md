# 第 15 章 Phase 0 只读审计：定价自动更新引擎

- 执行日期：2026-12-05
- 基线分支/HEAD：`main` / `9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 工作区：会话开始已有大量第 1/3/4/5/7 章及其他会话的未提交改动，全部保留，未 reset、未覆盖、未使用 `git add -A`
- 本阶段：只读审计，**未修改任何业务代码**
- 结论口径：`PARTIALLY_BUILT / NOT_FOUND`，禁止把"发布函数存在"当成"自动更新引擎已实现"

---

## 1. [AUTO-UPDATE-SOURCE-MAP]

每一项正确填写真实源码路径、函数与调用链；仓库中不存在的功能标 `NOT_FOUND`。

```text
official_price_sync:
  service/vendor_official_pricing.go        refreshOfficialSource / VendorOfficialReference /
                                            AggregatedOfficialReference / checkOfficialCoverage
  model/model_catalog_modelsdev.go          Models.dev 目录适配器
  service/modelsdev_official_gate.go        Models.dev 官方来源准入
  service/vendor_official_pricing_parsers.go  官网文档解析器
  调用链: main.go:WarmOfficialPricingReferences → refreshOfficialSource → officialReferenceCache

channel_cost_sync:
  service/generic_upstream_pricing.go       FetchGenericUpstreamPricing /
                                            GenericChannelPricingRecords /
                                            attachGenericGroupPurchaseCost
  service/uterapi_upstream_task.go          RefreshUterAPIChannelPricing
  service/bailian_upstream_task.go          百炼目录价同步
  service/uterroute_upstream_task.go        Uter Route 目录价同步
  service/upstream_uterroute.go             FetchUterRouteUpstream / UpstreamSnapshot
  model/purchase_cost_truth.go              采购成本契约 ValidatePurchaseCostBeforePublish
  调用链: GenericUpstreamSyncTask → runGenericUpstreamSync → syncGenericChannelPricingWithModels
          → (Uter-API/UterRoute/Bailian 分支) → CommitAutomaticPricingVersion

exchange_rate_sync:
  service/exchange_rate.go                  StartExchangeRateSync / runExchangeRateSyncOnce
  model/billing_exchange_rate.go            BillingExchangeRateVersionDecimal /
                                            SaveBillingExchangeRateDecimal / 来源白名单
  service/billing_fx.go                     ResolveExchangeRateToUSDDecimal / ResolveExchangeRateAt
  controller/option.go                      SyncExchangeRate（管理端立即刷新）
  调用链: main.go:248 → StartExchangeRateSync → runExchangeRateSyncOnce
          → UpdateOption(USDExchangeRate) + InvalidateCacheDimension(CacheDimFX)
  注: 展示汇率 A/B 与计价汇率 billing_exchange_rates 两套并存，第 5 章已建立 Decimal 真源

billing_rule_sync:
  service/channel_batch_pricing.go          BatchPricingRuleSnapshot / batchPricingRuleFingerprint /
                                            selectBatchTierRule / applyBatchRuleDecimal /
                                            validateBatchDimensionValues
  controller/channel_batch_pricing_config.go  规则配置写入 + InvalidateCacheDimension(PricingRule)
  调用链: 配置写入 → batchPricingRuleFingerprint → settings.batch_pricing_config
          → ScheduledBatchPricingOptions → ApplyChannelBatchPricingWithOptions

scheduler:
  main.go:223-227                           UterRoute/Bailian/UterAPI/Generic 四个 goroutine ticker
  service/system_task.go                    RegisterSystemTaskHandler / RunScheduler
  model/system_task.go                      SystemTask / ClaimSystemTask（CAS + lease）/ ExpireStaleSystemTaskLocks
  注: 无统一 "price update run" 调度入口；四类同步各自 main.go 直挂 goroutine

task_executor:
  service/generic_upstream_pricing.go       GenericUpstreamSyncTask / runGenericUpstreamSync
  service/uterroute_upstream_task.go        UterRouteUpstreamSyncTask
  service/bailian_upstream_task.go          BailianUpstreamSyncTask
  service/uterapi_upstream_task.go          UterAPIUpstreamSyncTask
  注: 执行入口真实存在，但阶段边界不清晰（FETCH/NORMALIZE/VALIDATE/DETECT/CALCULATE 混在同一函数）

change_detector:
  service/upstream_uterroute.go             UpstreamPriceChange（Kind=price_changed/model_added/model_removed）
  service/generic_upstream_pricing.go       genericPriceChanges / changedGenericModelNamesForChannel
  service/uterroute_drift_alert.go          UterRouteOfficialPriceDriftChanges
  service/channel_pricing_review.go         BuildChannelPricingReviews（按 ThresholdPercent）
  注: 无逐维差异结构；Old/New 为 *float64，无 ConditionKey/Currency/Unit/Evidence/EffectiveDate

pricing_rule_engine:
  service/channel_batch_pricing.go          ApplyChannelBatchPricingWithOptions /
                                            selectBatchTierRule / evaluateBatchMarginDimensions /
                                            batchBaseFromOfficialReference / resolveBatchBasePriceWithReferences
  注: 唯一售价规则引擎；ruleReason 返回 PRICING_RULE_* 类错误码

price_version_manager:
  service/uterroute_pricing_version.go      PricingVersionCandidate（SourceVersions/RuleVersions/FXVersion/
                                            ModelSetHash/PricingDataHash）/ PricingVersionState /
                                            ActivatePricingVersion / buildPricingFingerprints
  model/pricing_release.go                  PricingRelease / ActivatePricingRelease(CAS) /
                                            RollbackPricingRelease / CurrentActivePricingRelease

publish_service:
  service/automatic_pricing_release.go      CommitAutomaticPricingVersion /
                                            CommitAutomaticPricingVersionWithOptions /
                                            buildAutomaticVersionChecks / RollbackAutomaticPricingVersion /
                                            InvalidatePublishedPricing
  注: 两阶段短事务 + 双重 CAS（BaseVersion + ContentFingerprint + PricingDataHash），已接线四类同步

cache_invalidation:
  model/pricing_cache_invalidation.go       InvalidateCacheDimension / CacheInvalidationSnapshot /
                                            BumpAllCacheInvalidationDimensionsWithError
  model/pricing_cache_epoch.go              BumpPersistedPricingCacheEpochWithError（pricing_cache_epochs 表单行递增）
  model/pricing.go:360                      InvalidateAllPricingCachesWithError
  注: 有版本化 epoch 与多实例 1s 可见，但发布事务内只写 CacheStatus="PUBLISHED"，
      无独立可重试的 cache-invalidation 任务，失败不构成发布失败

retry_and_recovery:
  service/channel_pricing_autoverify.go     fetchCatalogWithBackoff（3 次，指数退避）
  service/generic_upstream_pricing.go       syncBackoffState / backoffActive / recordSyncFailure
  service/automatic_pricing_release.go      RollbackAutomaticPricingVersion / InvalidatePublishedPricing
  model/system_task.go                      ClaimSystemTask / ExpireStaleSystemTaskLocks / MarkSystemTaskLeaseExpired
  注: 无统一错误分类（TRANSIENT/PERMANENT/EVIDENCE/POLICY/PUBLISH/CACHE/UNKNOWN）与死信记录

admin_ui:
  web/src/features/channels/components/channel-pricing-panel.tsx
  web/src/features/channels/components/channel-pricing-schedule-section.tsx
  web/src/features/channels/components/pricing-readiness-summary.tsx
  web/src/features/channels/components/fetched-price-preview.tsx
  web/src/features/pricing/*                定价页
  router/channel-router.go:133-144          releases / diff / rollback / reviews / approve / reject /
                                            schedule / schedule/run
  注: 有发布历史/差异/回滚/审批/调度端点，但无"自动更新总览（最近/下次运行、渠道数、等待审批数）"

existing_lock:
  service/channel_pricing_lock.go           acquireChannelPricingSyncLock（10min TTL，跨实例）
  model/system_task.go                      SystemTaskLock（CAS 抢占）
  model/pricing_release.go                  ActivatePricingRelease（numeric CAS）
  service/pricing_post_sync.go              发布互斥锁 + Idempotency-Key 幂等回放

existing_idempotency:
  service/uterroute_pricing_version.go      BaseVersion + ContentFingerprint + PricingDataHash 双重 CAS
  service/pricing_post_sync.go              Idempotency-Key

existing_audit_log:
  controller/audit.go                       recordManageAudit（管理操作审计）
  model/pricing_release.go                  PricingRelease 账本（含 FailureReason）
  service/channel_pricing_sync_summary.go   同步摘要
  service/generic_upstream_history.go       UpstreamPriceHistory
  service/uterapi_observability.go          UterAPI 事件流
  注: 无 run 级别的"谁触发/为何触发/证据/计算过程/审批人/重试/回滚"统一追踪

existing_test_coverage:
  service/channel_batch_pricing_test.go / channel_pricing_review_test.go /
  service/automatic_pricing_release_test.go / service/uterroute_pricing_version_test.go /
  model/channel_pricing_dimensions_test.go / channel_price_update_guard_test.go /
  web/src/features/channels/components/__tests__/*  等
  注: 有单点测试，无 §15.14 六类完整矩阵（调度/来源/变更/售价/发布/恢复）
```

### 施工单目标符号盘点（全仓检索结论）

```text
PriceUpdateRunStatus        NOT_FOUND（现有 SystemTaskStatus 4 态 / PricingVersionStage 3 态 /
                            TaskExecutionStatus 4 态，均非 15 态运行阶段机）
CanTransition               NOT_FOUND（model/purchase_cost_truth.go 的同名函数属采购成本，非运行状态机）
PriceUpdateSnapshot         NOT_FOUND（PricingVersionCandidate 冻结部分版本，无 RunID/ConfigHash）
SafeUpdatePolicy            NOT_FOUND（现有 ChannelPricingSchedule.ReviewMode/ThresholdPercent +
                            DefaultUterRouteOfficialDriftPercent=50 未做三策略分离）
RetryPolicy                 NOT_FOUND（散点 backoff，无统一类型与错误分类）
applyManualSelection        NOT_FOUND（ChannelAutoModelListSyncEnabled + ModelListMode 语义已存在，
                            但无独立可测函数与上游消失/改名/ID 变化矩阵）
DetectPriceChanges          NOT_FOUND（UpstreamPriceChange 仅粗粒度价差，无逐维 PriceChange）
DeadLetter                  NOT_FOUND（定价域无死信；midjourney refund outbox 属其他域）
```

---

## 2. [AUTO-UPDATE-AUDIT]

### 2.1 现有自动更新调用链（真实逐跳）

```text
main.go:223-227
  → service.{UterRoute,Bailian,UterAPI,Generic}UpstreamSyncTask（每分钟 ticker）
  → runGenericUpstreamSync(force=false,channelID=0)
  → 每渠道: acquireChannelPricingSyncLock（跨实例 CAS，10min）
  → CaptureUterRoutePricingBase（捕获 durable ACTIVE 基准版本）
  → Fetch{Generic,UterRoute,UterAPI,Bailian}Upstream（网络抓取）
  → {Generic...,UterRoute...}ChannelPricingRecordsWithMapping（NORMALIZE）
  → VerifyAndFilterPricingRecords（二次抓取逐行比对；EVIDENCE 门）
  → attachGenericGroupPurchaseCost（采购成本契约同批提交）
  → CommitAutomaticPricingVersionWithOptions
  → ActivatePricingVersion（STAGED→ACTIVE 短事务 + 双重 CAS + PricingRelease 账本）
  → markPublished + 缓存 epoch 递增 + autoVerifyRunner
  → ScheduledBatchPricingOptions → ApplyChannelBatchPricingWithOptions（运营规则派生售价）
  → BuildChannelPricingReviews / RecordUterRouteDriftReviews（超阈值进审批）
```

### 2.2 已有且正确（不重建）

| 能力 | 状态 | 证据 |
|---|---|---|
| 官方价证据系统 | 已有 | `model/official_price_evidence_wiring.go` + 第 1/3 章门禁 |
| 渠道采购价契约 | 已有 | `model/purchase_cost_truth.go` + §11.5.3 发布前复核 |
| 价格维度身份 | 已有 | `model/channel_pricing_dimensions.go` 13 维 + 摘要列 + BeforeSave |
| 汇率 Decimal 真源 | 已有 | `model/billing_exchange_rate.go` + `service/billing_fx.go` |
| 售价规则引擎 | 已有（唯一） | `service/channel_batch_pricing.go#ApplyChannelBatchPricingWithOptions` |
| 价格版本与发布 | 已有 | `PricingVersionCandidate` + `PricingRelease` + 双重 CAS |
| 原子发布事务 | 已有 | `ActivatePricingVersion` 把价格行/版本/release/授权 CAS 同事务 |
| 监测 | 已有 | `service/upstream_monitor_*` + 第 12 章四级链 |
| 跨实例锁 | 已有 | `SystemTaskLock` + `channelPricingSyncLock` |
| 幂等 | 已有 | BaseVersion/ContentFingerprint/PricingDataHash + Idempotency-Key |

### 2.3 已确认缺陷（真实、可定位）

| # | 缺陷 | 对应施工单 | 根因 |
|---|---|---|---|
| D1 | 无统一 15 态运行阶段机与显式迁移校验；各同步函数在单一调用栈内前进，失败时无法表达 AWAITING_APPROVAL/INVALIDATED 等中间态 | §15.3 | 历史用 SystemTask 4 态 + TaskExecutionStatus 4 态拼装，三者层级不同、无 CanTransition |
| D2 | 发布前不比较"当前配置版本 vs 任务快照"；BaseVersion CAS 只校验 active version/fingerprint，配置漂移（规则/汇率/模型身份/账号）静默使用新配置 | §15.4 | PricingVersionCandidate 有版本字段但无 ConfigHash，也无发布前漂移判据 |
| D3 | 变更检测只比价格数值（*float64），无维度/ConditionKey/币种/单位/证据/有效期逐维比较；新增 Output 维度可能被判"无变化" | §15.6 | UpstreamPriceChange 结构仅 Field/Old/New，无维度身份键 |
| D4 | SAFE 发布门禁只看单一 ThresholdPercent；无身份/维度/证据/汇率/账号/规则版本/无冲突的综合判据；NEEDS_REVIEW 在 commit 层无硬阻断 | §15.7 | buildAutomaticVersionChecks 未含 review/exchange/dimension 检查 |
| D5 | 缓存失效不在发布闭环：发布成功只写 CacheStatus="PUBLISHED"，无独立可重试失效任务；失效失败不回滚也不重试 | §15.10 | 发布事务与 epoch 递增解耦，无 CacheStatus→INVALIDATION_PENDING 状态迁移 |
| D6 | 无错误分类与有限重试+死信；TRANSIENT/PERMANENT/EVIDENCE/POLICY/PUBLISH/CACHE/UNKNOWN 混用；重试前不检查已产生副作用 | §15.11 | 散点 backoff，无 run 级 attempt/error_code 记录 |
| D7 | 无 run 级统一审计（触发者/来源/证据/计算过程/审批人/重试/回滚） | §15.12 | 各模块各自 recordManageAudit，无 run_id 串联 |
| D8 | 管理 UI 无自动更新总览与"可解释每次变化"的审批页 | §15.13 | 现有审批只展示价格变化与阈值 |

### 2.4 潜在缺陷（需运行时验证，不在本阶段下结论）

- 多 Worker 抢占同一同步：已有 SystemTaskLock CAS，但四个同步 goroutine 不走 SystemTask 抢占，需验证重复触发行为。
- FOLLOW_ALL 模式下新模型身份证据验证：`AppendChannelModelNames` 只在 `len(GetModels())==0` 时补建，与"每次同步识别新增模型并验证"的语义差异需实机确认。
- 发布后回读验证：`ActivatePricingVersion` 事务成功后未回读 ACTIVE 行与候选比对。

### 2.5 不重建的边界（红线）

- 不新建第二套价格表、售价计算器、模型维度定义、发布流程。
- 新增的 run 状态机/快照只做**编排与门禁**，价格读写继续走 `CommitAutomaticPricingVersionWithOptions` → `ActivatePricingVersion` 唯一入口。
- 不得删除或放宽既有测试与断言。

---

## 3. 分阶段结论

Phase 0 只读审计完成；`SOURCE_MAPPING=PASS`，`STATE_MACHINE=NOT_FOUND`，`CONFIG_SNAPSHOT=PARTIAL`，`DIMENSION_CHANGE_DETECTION=NOT_FOUND`，`SAFE_UPDATE_POLICY=NOT_FOUND`，`ATOMIC_PUBLISH=PARTIAL`（已有但缺发布后回读），`CACHE_INVALIDATION=PARTIAL`，`RETRY_AND_RECOVERY=NOT_FOUND`，`AUDIT_LOG=PARTIAL`，`ADMIN_UI=PARTIAL`。

后续按 Phase 1→6 顺序实施，每个 Phase 先改业务代码再执行该阶段测试；本审计不宣称任何实现完成。
