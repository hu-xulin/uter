# 第 18 章 Phase 0：价格发布链路现状审计（P0）

- 日期：2026-12-05
- 基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 分支：`main`（未创建/切换分支）
- 审计方式：只读源码审计，未修改业务代码
- 原则：不得建立与现有价格版本、渠道状态、模型状态互相冲突的第二套发布系统；已有等价能力必须统一映射并复用

## 1. 真实调用链（源码逐段核对）

```text
价格配置
  controller/channel_draft.go#CreateChannelDraft / channel_model_pricing.go
  -> 渠道草稿其他设置 other.Draft=true，价格行 ChannelModelPricing 落库
价格证据校验
  model/official_price_evidence_wiring.go#officialEvidenceStatus（EffectiveUntil/TTL/来源/身份）
  model/official_price_evidence_compat.go / official_price_converter.go（B1 八类转换器）
采购价格校验
  model/purchase_cost_truth.go / channel_price_account_verification.go
  model.ValidatePurchaseCostBeforePublish（第 11 章 §11.5.3 真实性门禁）
售价规则计算
  service/channel_batch_pricing.go#ApplyChannelBatchPricingWithOptions
  service/pricing_comparison_engine.go / service/billing_expression_golden.go
价格维度完整性校验
  model/pricing_channel_view_test.go 契约 / model/channel_pricing_dimensions（13 维身份键）
  draftPublishBlockers（已选模型逐一可计费、身份唯一、有售价表达式、有版本）
生成不可变价格版本
  service/uterroute_pricing_version.go#buildPricingFingerprints（model_set_hash + pricing_data_hash）
  model.PricingRelease（STAGED 账本）与 PricingVersionState（durable ACTIVE CAS）
发布资格检查（现有，分散）
  service/automatic_pricing_release.go#buildAutomaticVersionChecks（8 项）
  service/channel_pricing_sync_summary.go / channel_pricing_review.go（人工复核）
审批或自动发布授权（现有，部分）
  model.ChannelPricingReview（复核审批，绑 pricing_version，无内容哈希、无自审批校验）
  service/batch_pricing 审批模式（审批备注+来源，非版本绑定）
原子切换生效版本
  service/uterroute_pricing_version.go#ActivatePricingVersion
  单事务：价格行 + PricingRelease 账本 + ACTIVE 版本 + 身份 CAS + option 同提交
  model.ActivatePricingRelease（numeric CAS：WHERE status=0 / expectedActiveVersion）
缓存失效或版本切换
  service/automatic_pricing_release.go#InvalidatePublishedPricing
  model/pricing_cache_epoch.go（持久化 epoch）+ CacheStatus（PUBLISHED/INVALIDATED/PENDING）
模型售卖状态检查
  service/upstream_monitor_eligibility.go#ValidateMonitoringEligibility
  （渠道启用、模型已选、价格 billable、身份、映射）——仅监测入口接入
生产请求读取价格版本
  relay/helper/price.go#ModelPriceHelper -> model.ResolveEffectiveChannelPricingFor
  relay/relay_task.go#LoadFrozenTaskPriceContract/RestoreFrozenTaskPrice（任务重试冻结契约）
计费结算
  service/billing_snapshot.go#RecordBillingPriceSnapshot（落 PricingVersion/表达式/Usage/GroupRatio）
  service/tiered_settle.go#validateTieredBillingSnapshot（结算前契约校验，失败保留预扣不重读）
监测门禁
  service/upstream_monitor_billing.go / upstream_monitor_eligibility.go
  model/billing_price_snapshot.go（冻结 usage 语义逐维核验）
审计日志
  controller/audit.go#recordManageAudit / model.RecordOperationAuditLog
  PricingRelease 账本保留 FAILED + FailureReason，回滚另起新版本
```

## 2. 现有能力 → 施工单要求映射

| 施工单要求 | 现有等价能力 | 判定 |
|---|---|---|
| 18.2 统一发布状态机 | 账本隐式状态 STAGED/ACTIVE/SUPERSEDED/ROLLED_BACK/FAILED，`ActivatePricingRelease` 只做两态 CAS | **部分**：无显式状态枚举与合法转换函数，缺 VALIDATING/PENDING_APPROVAL/APPROVED/PUBLISHING/BLOCKED/ROLLBACK_PENDING |
| 18.3 发布资格检查器 | `buildAutomaticVersionChecks`(8 项)、`draftPublishBlockers`、`ValidateMonitoringEligibility` | **部分**：检查分散、结果不可追溯（仅 Name/Passed/Reason），无 Blocking/版本/证据维度，无统一接口与聚合 |
| 18.4 MANUAL/AUTO/EMERGENCY | auto SAFE 策略 + batch 审批模式 | **部分**：无显式发布模式枚举与 `CanAutoPublish` 门禁 |
| 18.5 审批绑定不可变版本+哈希 | `ChannelPricingReview.PricingVersion` | **缺口**：无 content_hash 绑定，无防自审批，审批后版本变化不失效审批 |
| 18.6 原子发布事务 | `ActivatePricingVersion` 已实现（同事务 + 双重 CAS + 幂等） | **已具备**：复用，不重建 |
| 18.7 请求固定价格版本 | `BillingPriceSnapshot` + 冻结契约 | **已具备**（任务重试主路径）；普通 chat 请求快照在结算时落库，需核查是否请求开始即固定 |
| 18.8 售卖资格判定 | `ValidateMonitoringEligibility` | **部分**：仅监测入口接入，未作为统一判定函数供模型列表/路由/结算共用 |
| 18.9 缓存一致性 | epoch 持久化 + CacheStatus + 版本化键 | **已具备**：复用 |
| 18.10 审计 | `recordManageAudit` + 账本 FAILED 原因 | **部分**：发布专用审计字段（操作人/旧新版本/哈希/请求 ID）不完整 |
| 18.12 数据库约束 | 账本 release_id unique、双哈希 CAS | **部分**：审批记录、发布事件幂等表缺失 |

## 3. 差距清单（本次施工的真实缺口，按 P0 排序）

1. **P0-1 显式统一状态机**：新增 `PricingReleaseStatus` 枚举（复用映射现有账本状态）+ `CanTransitionPricingRelease`，禁止非法状态回写。
2. **P0-2 结构化可追溯资格检查器**：`PricingReleaseCheck`（CheckCode/Passed/Blocking/版本/证据哈希）+ `PricingReleaseValidator` 接口 + `HasBlockingReleaseCheck` + `CanAutoPublish`，聚合复用现有真源，不复制第二套校验逻辑。
3. **P0-3 审批绑定不可变版本**：`PricingApproval`（版本 ID + 内容哈希 + 申请人/审批人）+ `ValidateApprovalBinding` + 防自审批 + 审批后哈希变化失效。
4. **P0-4 统一售卖判定**：`EvaluateModelSelling` 统一函数，复用渠道状态、模型已选、价格 billable、证据状态、监测风险。
5. **P0-5 接线到发布入口**：资格检查器与审批绑定接入 `ActivatePricingVersion` 前置门禁，fail-closed。

## 4. 复用的真源（禁止新建第二套）

- 价格可计费真源：`model.ResolveEffectiveChannelPricing` / `ResolveEffectiveChannelPricingFor`
- 证据状态真源：`officialEvidenceStatus` + `EffectiveUntil`
- 采购真实性：`ValidatePurchaseCostBeforePublish`
- 账本与 CAS：`PricingRelease` + `ActivatePricingRelease` + `ActivatePricingVersion`
- 缓存：`InvalidatePublishedPricing` + `pricing_cache_epoch`
- 权限：`authz.Can` + `c.GetInt("role")`，Root=100 / Admin=10

## 5. 环境性阻断（非代码可解，诚实标注）

- 真实供应商发票/账户余额：`AUTHORIZATION_REQUIRED`（历史 #45 结论）
- 隔离 E2E 浏览器截图：3001 未起、3000 为托管旧二进制，未授权不得重启
- 生产数据库写入：`production_write deny`

本审计仅确定代码层可施工范围；上述阻断项不得伪造证据，最终状态按真实证据判定为 `PARTIALLY_VERIFIED`。
