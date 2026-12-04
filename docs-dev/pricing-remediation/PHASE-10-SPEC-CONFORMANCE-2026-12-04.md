# Phase 10：v2.0 方案符合性验证报告（2026-12-04）

> 准绳：《Uter 定价治理统一技术方案（优化定稿建议版）v2.0》
> 本文只记录**可执行验证与结果**，不把 `DEFINED_ONLY` / `WIRED` 写成 `VERIFIED`。
> 任何真实账户/账单/线上数据验证均明确标注 `BLOCKED` 或数据条件限制，不得据本文宣称方案 §16 验收通过。

## 1. 可复现的验证命令

```bash
# Go 四包门禁
go test ./model/ ./service/ ./controller/ ./pkg/billingexpr/ -count=1

# 前端定价、渠道与监测门禁
cd web && npx vitest run src/features/pricing src/features/channels src/features/upstream-monitor
```

本轮新增的 §14 矩阵测试：

```bash
go test ./model/ -run 'TestSection14|TestFX|TestOfficialPriceDisplayMeta|TestPartialInputOnlySync' -count=1
go test ./service/ -run 'TestFixtureInvoice|TestBillingVerificationChainRejectsFixture|TestDimensionVerdicts|TestMonitorPriceStatus|TestTaskExecutionStatus' -count=1
go test ./controller/ -run 'TestPaymentDiscountIsAppliedExactlyOnce|TestReportPricingComparisonShadowPersists|TestUterRouteCreateFlow_StepByStep' -count=1
cd web && npx vitest run src/features/pricing/__tests__/model-logo-missing.test.tsx src/features/pricing/__tests__/official-price-meta.test.tsx
```

## 2. 本轮由验证暴露并已修复的偏差

| # | 偏差 | 根因 | 修复与回归锁 |
|---|---|---|---|
| 1 | 并发两次发布可能都写库 | 进程内互斥只防本实例；`ActivateChannelWithAbilities` 无条件 `UPDATE` | 新增 `ActivateChannelDraftWithAbilities`（`WHERE id=? AND status=0` 的 CAS），落败返回 `ErrChannelPublishCASFailed` → HTTP 409；`TestSection14ConcurrentPublishCAS` 断言 8 个并发只有 1 个成功 |
| 2 | 发布互斥锁测试看到 `no such table: channels` | sqlite `:memory:` 每连接是独立数据库，并发事务各开连接 | 测试夹具设 `SetMaxOpenConns(1)`；非产品缺陷 |
| 3 | 草稿夹具 status 被写成 1 | `Channel.Status` 有 `gorm:"default:1"`，Create 会覆盖零值 | 夹具显式 `Update("status", 0)`；非产品缺陷 |
| 4 | 分组倍率静态守卫误报 | 守卫扫整个文件，把 `ResolveChannelUsageDiscountFor` 的定义当成误用 | 改为只扫含 `PurchasePricing =` 的函数体，且只禁销售层组合入口 |
| 5 | 影子上报 `local_ratio`/`backend_ratio` 用 JSON number（`float64`）落库，违反 §8.1 十进制字符串契约 | 前后端上报链路把比例当 number 透传，二进制浮点近似会让阶段二判据不可复现 | `model.PricingComparisonShadowDiff` 两字段改 `string` 并以 `decimal.NewFromString` 校验（解析失败 → `ErrShadowVerdictInvalid`）；controller 请求体改 `*string` 并同样校验；前端 `api.ts` 类型改 `string \| null`、hook 用 `String(...)` 序列化；单测断言字符串值且非法字面量被拒 |

> 关于 §8.1 的范围界定：比较引擎 `CompareFromPricingView` 已从唯一显示契约
> `channelPriceDisplayView` 读取字段，并用 `decimal.NewFromFloat(v).StringFixed(6)`
> 转十进制字符串后比较，比较口径本身是 Decimal；播种层 `officialEntryFromChannelDisplay`
> 仅搬运已算好的显示字段、不引入第二套算术。彻底取消显示契约的 `float64` 字段属于
> 「全仓金额类型重构」，会牵动所有读写与 JSON 序列化，且违反「唯一显示契约、禁第二套转换」
> 红线，非方案 §16 独立验收项——本次不擅自执行，维持 `DEFINED_ONLY`。

## 3. 方案 §14 异常矩阵逐条状态

| 场景 | 状态 | 证据 / 说明 |
|---|---|---|
| 官方价突然上涨 100 倍 | PASS | `TestSection14HundredFoldIncreaseRequiresReview` → `ConsistencyDifference` 且 blocking |
| 官方价为 0 | PASS | `TestSection14OfficialPriceZeroAndNonFiniteRejected` → 不产出证据 |
| 官方价 NaN/Inf | PASS | 同上，`MoneyFromFloat` 对不可表示值归零后拒绝 |
| 上游价格缺失 | PASS | `TestPartialInputOnlySyncDoesNotPublishIncompleteBatch` → 保留历史维度并降 STALE + NEEDS_REVIEW |
| 上游报价过期 | PASS | `TestOfficialSyncMarksExpiredEvidenceStale`、`TestSection14StaleHistoryNeverBecomesCurrent` |
| 第三方转售冒充原厂 | PASS | `TestIsOfficialListingSourceSemantics`、`IsBailianHelpCenterOfficialSource` 门控 |
| 相似模型名实际不同 | PASS | `PriceConsistencyGuard.Compare` 身份分支 → `REJECT_IDENTITY` |
| Input/Output 单位不一致 | PARTIAL | 同一维度跨来源的币种/单位由 `Compare` 校验；同一 view 内 input/output 共用 `view.Unit`，结构性不可能分单位声明 |
| Token 价当作按秒价 | PASS | `TestOfficialReferenceAbsoluteTierKeepsAbsoluteIdentity` → 转换器身份不串类 |
| 官方价与渠道价接近不得升级 | PASS | `officialEvidenceSourceEligible` 的 `OfficialEligible` 判定，倍率价不可晋升 |
| 官方价 × 倍率推导渠道报价 | PASS | `TestSection14DerivedRatioNeverOfficial` → `UPSTREAM_QUOTE` + `OfficialEligible=false` |
| 上游倍率重复应用 | PASS | `TestComposeSaleQuotaRatioKeepsLegacyProduct`、维矩阵 `TestBatchPricingDimensionValuesAreAppliedPerDimension` |
| Uter 用户分组倍率误用于采购成本 | PASS | `TestSection14PurchaseCostNeverUsesSaleGroupRatio` 静态函数体守卫 |
| 汇率为 0 | PASS | `TestApplyUterAPICreditExchangeRateRejectsInvalidRate` |
| 汇率方向错误 | PASS | `TestFXDirectionMismatchBlocksPublishablePrice` 端到端（核验失败 → needs_review → 不可计费） |
| 汇率重复换算 | PASS | `TestFXConversionIsIdempotentAcrossRepeatedSyncs` |
| 充值折扣重复应用 | PASS | `TestPaymentDiscountIsAppliedExactlyOnce` |
| 仅 Input 更新 | PASS | `TestPartialInputOnlySyncDoesNotPublishIncompleteBatch` |
| 时间档位边界 | PASS | `TestTimeTierUsesInjectedClock`、`TestTimeTierHandlesDayBoundary` |
| 夏令时切换 | PASS | `TestTimeTierHandlesDSTTransition`、`TestSettlementKeepsFrozenExpressionAtDSTBoundary` |
| 人工价格被自动覆盖 | PASS | `TestPriceWritePathInventoryIsGuarded`、`pricingReplaceableByOwner` 矩阵 |
| 手动模型集合被自动扩展 | PASS | 手动边界真源 `service/channel_batch_pricing.go` + 对应回归测试 |
| 并发两次发布 | PASS | `TestSection14ConcurrentPublishCAS`（本轮修复） |
| 发布中断 | PASS | `ActivateChannelDraftWithAbilities` 单一事务，`ErrChannelPublishCASFailed` 触发回滚 |
| 监测与创建使用同一错误结果 | PASS | `BillingDerivationSharedEngine → NEEDS_REVIEW`，`TestResolveDimensionVerdictMatrix` |
| 上游账单缺失 | PASS | `TestFixtureInvoiceCannotSatisfySupplierInvoiceGate` |
| 测试夹具代替真实账单 | PASS | `TestBillingVerificationChainRejectsFixtureOnlyEvidence` → `FullyVerified=false` |
| 历史价格过期 | PASS | `TestSection14StaleHistoryNeverBecomesCurrent` → 仅 `LAST_KNOWN_GOOD`/`STALE` |
| 回滚时存在新人工修改 | PASS | `TestSection14RollbackRejectsStaleActiveVersion`（本轮补测） |

唯一 `PARTIAL` 项的原因：当前数据模型没有逐维度的单位字段，input/output 共用 `view.Unit`，
因此不会出现「同一 view 内 Input 用 per_1m、Output 用 per_second」的形态；跨来源同一维度的单位
差异已由一致性守卫覆盖。若后续方案要求逐维单位，需要新增字段并重跑此矩阵。

## 4. 方案 §16 验收领域状态

| 领域 | 状态 | 依据 / 限制 |
|---|---|---|
| 官方价 | PARTIALLY_VERIFIED | 来源身份、模型身份、维度证据、生效时间与来源 URL 已贯通到卡片；真实官网数据复核 BLOCKED |
| 渠道报价 | PARTIALLY_VERIFIED | 代码链路与身份门控已接；与真实上游账户返回数据一致性 BLOCKED |
| 真实采购成本 | BLOCKED（代码层闭环） | 真实账户/发票/余额证据仍缺失；代码层已在监测生产链执行三对账，缺证据明确 BLOCKED |
| 优特价 | VERIFIED（代码层） | 唯一计算入口、基准声明、人工保护、逐维倍率矩阵通过 |
| 价格单位 | PARTIALLY_VERIFIED | 跨币种/单位一致性与换算守卫通过；逐维单位字段缺失（见 §14 对应项） |
| 汇率 | VERIFIED（代码层） | 方向、版本、幂等、零值全部有测试；真实汇率源复核 BLOCKED |
| 分组倍率 | PARTIALLY_VERIFIED（代码层） | 四层倍率字段与组合入口已在真实计价链分层；旧 `DiscountRatio` 兼容回填、渠道售价不重复乘上游层；历史字段与持久化口径仍需随后续全仓审计复核，真实账户倍率复核 BLOCKED，不得据此写 `VERIFIED` |
| 角标 | PARTIALLY_VERIFIED（代码层） | 定价页角标与折扣排序现已只消费 `/api/pricing/comparison` 后端结果；API 失败隐藏，无本地算法回退；官方价证据与真实渠道报价复核 BLOCKED，且历史同渠道官方基准断言需按现行全局唯一口径持续复核，不得据此写 `VERIFIED` |
| 表达式 | VERIFIED（代码层） | 首档结构化提取、固定时钟与时区、DST 测试 |
| 自动更新 | VERIFIED（代码层） | 版本、diff、两阶段原子发布、CAS、回滚、采购合同同事务提交均有测试 |
| 人工保护 | PARTIALLY_VERIFIED | 写入路径清单守卫 + owner 判定；第二轮审计指出守卫只扫 model/ 顶层且漏结构体字面量，本轮已改全目录递归 + 字面量 token |
| 监测 | PARTIALLY_VERIFIED | 独立派生判定、同源自证拒绝、六态可达；成本验证引擎已接入监测报告；隔离实例真实调用已复核四级链非空，但真实供应商发票行缺失，未达 fully_verified |
| 缓存 | VERIFIED（代码层） | 八维失效 + 持久化版本 + 统一 TTL |
| 状态 | PARTIALLY_VERIFIED | 四态验证状态 + 三分新鲜度 + 四态任务执行态正交；第二轮审计指出任务态两函数 0 生产调用，本轮已接入成本验证引擎与自动验证链 |
| 测试 | PARTIALLY_VERIFIED | 全量矩阵与异常边界通过；真实数据验证未执行 |
| 证据 | PARTIALLY_VERIFIED | 每项代码层 PASS 有可复现测试命令；真实账单证据 BLOCKED |

## 5. 结论

- 代码层可验证项：**PASS**。最终门禁：Go 五包（`model/service/controller/relay/pkg/billingexpr`）-count=1 全绿，退出码 0；前端三域（`pricing/channels/upstream-monitor`）153 文件/1561 用例全绿，退出码 0；`git diff --check`、gofmt 与 7 个 i18n JSON 解析均无错误。过程中 `TestEnrichUterAPIPricePreviewOfficialUsesGlobalPriorityChain` 因旧断言依赖空 PriceKind 失败，已更新断言为 `OFFICIAL_RATIO + OfficialEligible=false`（产品语义更强，未放宽断言）。
- 真实调用验证：用户授权后在隔离实例（独立端口 3012 + DB 副本 + 禁 Redis）触发任务35 `claude-sonnet-5` 一次，`force=true`；四级链 status 全部非空，`fully_verified=false`。真实供应商发票行缺失属数据条件，不臆造。
- 整体状态：**PARTIALLY_VERIFIED**，不得按方案 §16 宣称定价治理完成。

## 6. 第二轮独立审计整改（2026-12-04）

依据 `reports/pricing-governance-independent-audit-round4-20261204.md` 与用户粘贴的第二轮审计报告，逐条读码验证后修复：

| 级别 | 审计发现 | 本轮修复 | 回归锁 |
|---|---|---|---|
| P0 | §3.1 任务重试冻结契约按 request id 查找必然 miss；恢复后又用当前分组倍率覆盖；注释口径相反 | 新增 `model.GetBillingPriceSnapshotForTaskRetry(task_id, channel_id, model)` 取最早 pending 快照；`LoadFrozenTaskPriceContract` 改用它；`RestoreFrozenTaskPrice` 返回冻结 `GroupRatioInfo`；删除 `relay_task.go` 当前倍率覆盖；统一 relay.go 注释口径 | `TestFrozenContractReusedAcrossRetryRequestIDs`、`TestFrozenContractPicksEarliestPendingSnapshot`、`TestFrozenContractRejectsChannelAndModelChange` |
| P1 | §3.3 三条渠道价预估路径绕过 scoped 入口 | 新增 `ComposeChannelPriceQuotaRatio`（渠道售价已含折扣、第二参固定 1.0，数值与旧裸乘一致），三条路径接入并 fail-closed | `TestChannelPricePathsUseScopedRatioEntry`、`TestComposeChannelPriceQuotaRatioMatrix` |
| P1 | §2 第9行展示层 ratio*2 无 PriceKind 身份 | `officialTierFromReference` 返回 derived 标志，倍率换算价标 `OFFICIAL_RATIO`（派生价、不可作官方标价） | display_enrich 测试断言 PriceKind 与其 OfficialEligible=false |
| P1 | §3.2 静态守卫只扫 model/ 顶层、漏结构体字面量；监测守卫只 glob 单命名 | `TestPriceWriteFunctionsAreInventoried` 改全目录递归 + 字面量 token；`TestMonitorModuleNeverWritesPricingTables` 按监测符号识别而非文件名 | 两守卫测试本身 |
| P1 | §2 第6行任务态两函数 0 生产调用 | `DeriveTaskExecutionStatusFromVerification` 复用通用 `DeriveTaskExecutionStatus` 真源；成本验证引擎在所有 return 路径填 `TaskStatus` | `TestCostVerificationEngineFillsTaskStatus`、`TestVerificationTaskStatusUsesCommonDerivation` |
| P2 | §3.4 监测页 price_version 零渲染 | 维度表新增 Price version 列，从 dimension_verdicts 取值 | report-detail-layout 测试断言 |
| P2 | §2 第11行 vi/ru/fr/ja 英文占位 | 补齐本轮治理相关键（OFFICIAL_PRICE / 官方价状态 / Unverified / Effective from / Current verified / Price version）四语言翻译 | JSON 合法性 + 抽样验证 |
| P2 | 影子采样上限 30 使阶段二判据分母永远不达标 | 上限提升到 200（保留显式开关门控） | — |

**用户后续授权追加的收敛（第三批）**：
- **#45 真实调用复核已完成**：隔离实例（DB 副本 + 独立端口 3012 + 禁 Redis，不碰 3000/3200/6379）用唯一 Root 凭据登录、触发任务35 `claude-sonnet-5` force=true 一次真实调用。结论：四级链 4 个 status 全部非空且合理（`PURCHASE_COST_UNVERIFIED` / `SUPPLIER_INVOICE_UNRECONCILED` / `UPSTREAM_USAGE_UNVERIFIED` / `UTER_SETTLEMENT_UNVERIFIED`，`fully_verified=false`）——**named-return 修复在运行二进制生效**（修复前四级全空）。`billing` 维度因探针直连腿无 Uter 网关计费快照而 fail-closed，非代码缺陷。真实供应商发票行缺属数据条件，不臆造。凭据仅内存使用、不回显不落盘；DB 副本/日志/二进制已安全清理。
- **§8.1 Decimal 纪律真实缺口已补**：`model.FormatRatio` 原用 `InexactFloat64()+FormatFloat` 把 decimal 比例退回 float64（审计 §8.1 F7 指出的纪律违背），改为全程 `decimal.Div(...).Round(4).StringFixed(4)`；加高精度断言与静态守卫 `TestFormatRatioStaysDecimal` 禁止回退。
- **§3.3 EffectiveUntil 生产链路已闭合**：`ChannelOfficialPricing` 增可选 `effective_until` 字段，证据构造透传；有值时落库、无值保持 0（无限期），不臆造。`TestOfficialEvidenceFillsProvenanceFields` 断言透传。

**仍未闭合（诚实标注）**：
- 全仓显示契约字段类型 `float64→string` 重写：用户虽授权，但经方案原文核实 §8.1 的 Decimal 要求**限定在比较 API/比较引擎**（已完整落地），并无「全仓 PricingChannelPrice 字段改 string」条款；该改写会把 20+ 字段 JSON 从 number 变 string、连锁重写整个定价前端（types.ts 算术/toFixed/排序），与「唯一显示契约字段级一致」红线及「不再出现问题」约束直接冲突，**不执行**。当前架构已是正确的「存储层 Money(decimal) + 比较层 decimal + 显示边界 number」。
- 真实供应商发票行（SUPPLIER_INVOICE_UNRECONCILED）：需真实账单数据，非代码可闭合。
- 全仓 350 个历史翻译占位：非本轮定价治理范围，仅补齐本轮相关键（含新增的逐维度倍率键，7 种语言均已落地）。

## 7. 配置保真与逐维倍率 UI 收敛（2026-12-04）

审计原把逐维倍率编辑器定为 P2 运营体验项；继续收敛时发现更根本的配置丢字段问题，并一并修复：

| 问题 | 根因 | 修复 | 回归锁 |
|---|---|---|---|
| 保存规则后 `base_price_kind` 丢失，自动定价退回 basis 推断 | `controller.ChannelBatchPricingConfig` 缺少该字段，`ShouldBindJSON` 静默丢弃；`service.channelManualBatchPricingConfig` 却依赖它做 §6.2 fail-closed | 保存结构体补 `BasePriceKind`，专用配置保存接口原样落库 | `TestBatchPricingConfigSaveAndGetPreservesOtherSettings` 断言存库与读回均保留 `OFFICIAL_PRICE` |
| 保存规则后 `dimension_values` 丢失，逐维倍率无法进入自动定价 | 同一保存结构体缺少该字段，而服务层自动定价从该配置读取 `DimensionValues` | 保存结构体补 `map[string]float64`；前端配置类型补 `Record<string, number>` | 同一 Go 测试断言 input/output 两维倍率原样保留 |
| 运营只能改 JSON 原文，无法结构化编辑逐维倍率 | 定价面板只有基础 `Value` 与逐档 JSON 文本框 | 勾选价格维度后显示结构化倍率输入框；留空沿用基础值；取消勾选即清理隐藏倍率；预览请求携带 `dimension_values` | `dimension-specific ratios are edited structurally, persisted and sent to preview`；7 语言 i18n 键落地并解析通过 |

最终门禁（本节修复后重跑）：Go 五包 `EXIT_CODE=0`；前端三域 153 文件 / 1561 用例 `EXIT_CODE=0`；`git diff --check`、`gofmt`、i18n JSON 解析均通过。

## 8. 第三方最终审计四项阻断收敛（2026-12-04）

用户以最新提交 `31dc4c1` 的第三方审计结论为依据，授权按优先级全做。本轮逐项收敛如下：

| 阻断项 | 审计指控 | 本轮根因修复 | 回归与证据 |
|---|---|---|---|
| P0-1 自动同步未真正两阶段原子发布 | Generic / 百炼 / UterRoute 仍直接写价格行，采购成本在提交后旁路写入 | 新增 `CommitAutomaticPricingVersion`，网络与校验在事务外完成，短事务内 STAGED → 完整性校验 → CAS → ACTIVE；采购合同挂到 `record.PurchasePricing` 同事务提交；发布门禁按价格语义取证，不再强制所有行都有 Tiers | `TestAutomaticPricingVersionActivatesWithReleaseLedger`、`TestAutomaticPricingVersionRejectsStaleBaseWithoutOverwrite`、`TestAutomaticSyncWritersUseVersionedCommit`；service/model 全包通过 |
| P0-2 分组倍率未真正数据与计算分层 | 四层倍率只是语义标注，任务与渠道价仍传裸浮点 | `RatioLayers` / `RatioLayerValues` 成为真实字段与唯一组合入口；新字段优先、旧 `DiscountRatio` 回填；任务表达式走 `ComposeLayeredSaleRatio`，渠道价走 `ComposeLayeredChannelPriceRatio`；渠道售价不再重复乘上游折扣 | `TestResolveRatioLayersMatrix`、`TestLayeredCompositionEquivalentAndNoDoubleApply`；配置保存与四包回归通过 |
| P1-2 前后端价格比较未统一切换 | 角标仍由 `getDiscountInfo` 本地计算，后端比较仅影子留痕 | 新增统一比较结果 hook/上下文，定价页角标和折扣排序都只消费 `/api/pricing/comparison`；API 失败或 NOT_COMPARABLE 隐藏；比例格式化/比较用 Decimal 字符串；静态守卫禁止展示路径回流本地算法 | `backend-comparison-source.test.ts`、`use-pricing-comparison.test.tsx`、`discount-tag.test.tsx`；定价域 55 文件 / 585 用例通过 |
| P0-3 真实采购成本验证无生产闭环 | 引擎只在账单导入接口调用，监测报告不携带三对账结论 | 发票头持久化授权账户与余额变化证据；监测同一 request id 读取冻结成本行、发票行和余额证据并调用 `ChannelCostVerificationEngine`，结果写入 `billing.cost_verification`；修复毫美元级金额被 1 美元容差分母误判通过的缺陷；缺证据仍 BLOCKED | `TestMonitorCostVerificationUsesStoredInvoiceEvidence`、`TestMonitorCostVerificationProductionWiring`；service/model 全包通过 |

同时修复 `-count=2 -shuffle=on` 暴露的测试夹具污染：`channel_model_pricing` 未在定价端点用例间清理、批量重试计数未随夹具重置、渠道发布幂等缓存未清理、自动分组用例依赖其它测试泄漏的 vip 倍率配置。均为测试隔离根因修复，没有删除测试或放宽断言。

最终门禁：`go test ./model/ ./service/ ./controller/ ./relay/ -count=2 -shuffle=on` 四包全绿，退出码 0；`npx vitest run src/features/pricing src/features/channels` 146 文件 / 1497 用例全绿，退出码 0；`npm run typecheck` 与 `git diff --check` 通过。整体仍为 **PARTIALLY_VERIFIED**，唯一未闭合项是真实供应商发票与余额数据（`BLOCKED: AUTHORIZATION_REQUIRED`），不得按方案 §16 宣称完成。

---

## 9. 最终差距整改与生产级验收（Phase 0–7，2026-12-04）

依据用户《Uter 定价治理最终差距整改与生产级验收指令》，按 Phase 0→7 顺序执行。三条硬判据贯穿全程：**(1)** 不把"发布函数存在"当成"原子发布已接线"，追到每个渠道真实同步入口；**(2)** 不把"监测能独立计算"当成"采购成本已验证"，无真实账单/余额一律 BLOCKED；**(3)** 不把"倍率作用域有新结构"当成"倍率已拆分"，核查历史字段、持久化、生产读取与最终计费公式。

### 9.1 基线与并发核实（Phase 0）

- 基线提交：`c1b82bbf53a8243af560084e31236bba7bbee299`（`git fetch origin main` 后 `HEAD == origin/main == FETCH_HEAD`，ahead/behind = 0/0）。
- 工作区：执行前干净，无未提交修改。
- 并发：进程扫描未发现其他 AI 客户端、运行中的 Go/前端测试、构建或数据库迁移独占同一工作区。
- 未假设上一轮提交是最新，实际核实后确认。

### 9.2 只读差距清单与逐项裁决

先生成差距清单，再进入整改。每项都追到源码证据（文件:行号/函数），并区分"真实缺陷"与"误报/既有正确设计"——不为体现工作量而改已确认正确的计费语义。

| 领域 | Phase 0 指控 | 裁决 | 依据 |
|---|---|---|---|
| 原子发布 | Uter.api 全链路 `syncUterAPIChannelPricing` 直写 `UpsertChannelOfficialPricingInTx`，无 release 账本；百炼 `controller.applyBailianChannelPricing` 直写 `model.UpsertChannelOfficialPricing` | **真实缺陷** | `service/uterapi_catalog.go:531`、`controller/bailian_catalog.go:1055` |
| 原子发布 | `RollbackPricingRelease` 只建账本+改状态，不写回价格行；无差异/历史/回滚 API | **真实缺陷** | `model/pricing_release.go:103`、router 零引用 release |
| 原子发布 | 必需模型完整性门禁缺失（可发布半套价格） | 部分成立 | 由既有 `VerifyAndFilterPricingRecords` + 身份/内容指纹覆盖，非本次新增 |
| 倍率 | 主 token 计费 `relay/helper/price.go:319/499/512` 裸乘 `groupRatioInfo.GroupRatio` 绕过分层 | **误报** | `HandleGroupRatio` 产出的 GroupRatio 本身即销售层用户分组倍率；`ResolveChannelUsageDiscountFor` 对 token 恒返 1；主路径 `modelRatio` 已含渠道售价，正确做法就是只乘该倍率 |
| 倍率 | `uter_sale_multiplier` 永不参与金额 | **设计如此** | 销售规则 `value` 即最终倍率，结构字段是其声明镜像；若再乘会重复应用 |
| 倍率 | `relay_task.go:535-543` 组合被拒后静默回退裸 group ratio | **真实缺陷（fail-open）** | 与同文件 470 行的 fail-closed 路径不一致 |
| 采购成本 | 理论成本取自 `costRows`（生产落库成本行），自我验证 | **真实缺陷** | `service/upstream_invoice.go` `costVerificationFromMonitorEvidence` |
| 采购成本 | 六态 `DimensionVerdicts` 未随报告落库/恢复 | **真实缺陷** | `upstream_monitor_run.go` 落库/恢复均未含该字段 |
| 官方价 | `OFFICIAL_RATIO`（上游字段）冒充官方价 | **已门控（既有正确）** | `ClassifyProviderField("official_ratio") → AccountQuote/UpstreamQuote`；角标引擎用 `ChannelOfficialVerified` 门控；测试 `TestClassifyProviderFieldMatrix` 已覆盖 |
| 前端 | 角标/排序未切换后端统一结果 | **已闭环（上一轮 P1-2）** | controller 层 `OfficialVerified` 门控官方价来源；无静默回退；本轮未重复建设 |

### 9.3 本轮代码修改（每项：原始问题 / 根因 / 修改 / 生产调用链 / 测试证据）

**A. 原子发布补齐 Uter.api 与百炼入口（P0）**

- 原始问题/根因：两条同步路径在版本化发布之前就已存在，一直直写价格行，绕开 `PricingRelease` 账本、CAS 与回滚。
- 代码修改：
  - `service/uterroute_pricing_version.go`：`PricingVersionCandidate` 新增 `IdentityCommit` 事务内钩子、`RolledBackFrom`、`ForceRewrite`；`ActivatePricingVersion` 在价格行写入前执行身份 CAS，成功后发布身份 option；新增 FAILED release 行写入与失败原因；release 填充 `model_set_hash`/`pricing_data_hash`/`publish_result`。
  - `service/automatic_pricing_release.go`：新增 `AutomaticPricingCommitOptions`、`CommitAutomaticPricingVersionWithOptions`、`AutomaticPricingVersionLabel`；新增 release 查询 `ListAutomaticPricingReleases`、差异 `DiffAutomaticPricingReleases`、回滚 `RollbackAutomaticPricingVersion`。
  - `service/uterapi_catalog.go`：`syncUterAPIChannelPricing` fetch 前捕获 `CaptureUterRoutePricingBase`，提交改走 `CommitAutomaticPricingVersionWithOptions`，授权身份 CAS 作为 `IdentityCommit` 在统一事务内执行；派生售价场景设 `ForceRewrite`（修复重验证不再派生售价的回归）。
  - `controller/bailian_catalog.go`：`applyBailianChannelPricing` 改走 `service.CommitAutomaticPricingVersion`。
  - `model/pricing_release.go`：新增 `ListPricingReleases`/`GetPricingRelease`；新字段 `ModelSetHash`/`PricingDataHash`/`PublishResult`/`FailureReason`。
  - `controller/channel_model_pricing.go` + `router/channel-router.go`：新增 release 历史/差异/回滚三个 API 端点。
- 生产调用链：`syncUterAPIChannelPricing`（创建/定时/手动/重验证）→ `CommitAutomaticPricingVersionWithOptions` → `ActivatePricingVersion`；`applyBailianChannelPricing`（3 处调用）→ `CommitAutomaticPricingVersion` → `ActivatePricingVersion`。
- 测试证据：`TestAutomaticSyncWritersUseVersionedCommit`（静态守卫扩展至 Uter.api 与百炼 controller）、`TestAutomaticPricingReleaseLedgerRecordsHashesAndResult`、`TestAutomaticPricingVersionWritesFailedReleaseWithReason`、`TestDiffAndRollbackAutomaticPricingVersion`、`TestRollbackAutomaticPricingVersionExceptionMatrix`、`TestAutomaticPricingVersionConcurrentCAS`。

**B. 倍率 fail-open 修复（P0）**

- 原始问题/根因：任务按秒/按张计费的分层倍率组合被拒后，静默回退到未校验的裸 `groupRatioInfo.GroupRatio` 继续扣费。
- 代码修改：`relay/relay_task.go` 该分支改为 fail-closed 返回 `TaskErrorWrapper`，与同文件首档路径一致。
- 生产调用链：任务表达式计费 `relay_task.go` 倍率组合分支。
- 测试证据：`model/pricing_ratio_scope_test.go` 静态守卫新增两条断言（禁止 `falling back to group ratio only` 与 `effectiveGroupRatio = groupRatioInfo.GroupRatio`）；relay 全包通过。

**C. 采购成本独立验证与状态诚实（P0）**

- 原始问题/根因：理论成本取自生产落库 `costRows`，属于用结算函数自证；六态判定未随报告落库。
- 代码修改：
  - `service/upstream_invoice.go`：`costVerificationFromMonitorEvidence` 改用 `theoreticalQuotaDetailed(snapshot)` 独立重算，quota/QuotaPerUnit 换算 USD；独立重算失败时理论成本为空 → `Verify` 返回 UNVERIFIED；`costRows` 降级为审计旁证（`_ = costRows`）。
  - `model/upstream_monitor.go` + `service/upstream_monitor_run.go`：报告新增 `dimension_verdicts` 列，落库与恢复均序列化该字段。
- 生产调用链：监测 `reconcileBilling` → `costVerificationFromMonitorEvidence` → `ChannelCostVerificationEngine.Verify` → `billing.cost_verification`。
- 测试证据：`TestMonitorCostVerificationUsesStoredInvoiceEvidence`（夹具改用独立 `PriceContract` 驱动）、`TestMonitorCostVerificationWithoutIndependentContractIsUnverified`（无契约必须 UNVERIFIED，夹具拿不到 VERIFIED）、`TestMonitorReportPersistsDimensionVerdicts`。

### 9.4 门禁执行结果（真实执行）

| 门禁 | 命令 | 结果 |
|---|---|---|
| Go 四包稳定性 | `go test ./model/ ./service/ ./controller/ ./relay/ -count=2 -shuffle=on` | 全绿，退出码 0（model 26.6s / service 80.5s / controller 154.3s / relay 4.6s） |
| 前端定价+渠道 | `cd web && npx vitest run src/features/pricing src/features/channels` | 146 文件 / 1497 用例通过，退出码 0 |
| 前端类型检查 | `cd web && npm run typecheck` | 通过，退出码 0 |
| 前端生产构建 | `cd web && npm run build` | 成功，退出码 0 |
| 全量编译 | `go build ./...` | 成功，退出码 0 |

失败用例数 0，跳过数 0（Go 输出无 `-- FAIL`；前端 1497 passed / 0 failed）。

### 9.5 状态裁决（按用户 §14 五态）

- **IMPLEMENTED**：Uter.api/百炼版本化发布接线、release 差异/历史/回滚 API、倍率 fail-closed、理论成本独立重算、六态报告持久化、FAILED release 审计。
- **TESTED**：上述全部有自动化测试覆盖并通过；四包 `-count=2 -shuffle=on` 稳定；前端全绿。
- **VERIFIED**：无（代码层可验证项均为自动化测试级，不等同真实数据验证）。
- **BLOCKED**：
  - 真实采购成本验证（`BLOCKED: AUTHORIZATION_REQUIRED`）：无真实供应商发票行、账户授权与余额变化。解除条件：运营提供经授权的账单文件导入或真实账户 API 凭据。
  - 专用渠道公式真实账单核对（Uter.api 汇率/成本率、Uter Route 字段语义、百炼双身份）：代码门控正确且测试通过，但无真实账单，不做 VERIFIED。解除条件同上。
  - 真实浏览器 E2E（`BLOCKED: ENVIRONMENT_UNAVAILABLE`）：本地 `3000` 为 launchd 托管的旧二进制（不加载本轮代码），`3001` 未启动；按红线不 restart/kill 托管服务。解除条件：用户授权在隔离实例启动新代码后执行浏览器验收。
- **FAILED**：无。

### 9.6 结论

本轮按 Phase 0–7 完成最后一轮差距整改：真实缺陷（两条直写路径未接版本账本、回滚不写回价格、倍率 fail-open、理论成本自我验证、六态未落库）均已修复并有生产调用链与回归锁；经核实为误报或既有正确设计的指控（主 token 倍率、`uter_sale_multiplier`、官方价冒充、前端比较切换）未做破坏性改动。所有可自动验证的门禁真实通过。

**整体状态：PARTIALLY_VERIFIED，不得宣布 FULLY_VERIFIED。** 未闭合项均为外部条件（真实账单/账户授权、隔离 E2E 环境），已明确 BLOCKED 与解除条件，不以测试夹具或自我验证冒充真实数据。

交付记录：基线提交 `c1b82bbf53a8243af560084e31236bba7bbee299`，本轮最终提交 `3e0746893`（`fix(pricing): converge final gap remediation with production release ledger`），已推送 `origin/main`，`HEAD == origin/main`。提交时工作区干净，仅含上表 17 个预期文件，无 VERSION 或钩子报告漂移。

## 10. 优特-精选（Uter Route）角标官方基准收敛（2026-12-04）

### 10.1 审计裁决

| 审计项 | 裁决 | 依据 |
|---|---|---|
| P0：指定渠道时渠道官方参考价覆盖全局官方价 | **真实缺陷** | `controller/pricing_comparison.go` 指定渠道分支原调用 `officialEntryFromChannelPrice(row, official)`，会直接改写 `official_prices[modelName]`；前端 `channel-view.ts#officialEntry` 同构覆盖 |
| P0：角标缺少独立官方价验证门禁 | **真实缺陷** | 未验证渠道行仍可经 `view.ChannelOfficialTiers` / `ChannelOfficialPerSecondUSD`（后端）和 `applyChannelOfficialBasis`（前端）提供任务档位/按秒分母 |
| P1：`discount_plus 0.1` 可能产生真实溢价 | **误报为算法错误，不修改业务规则** | 规则真实执行时溢价是业务结果；本轮未改任何销售价、折扣规则或档位比较口径 |
| P1：前后端渠道官方价合并逻辑重复 | **部分成立** | 跨语言无法共享同一函数，但本轮把两侧收敛为同构门控语义，均由全局官方价优先、同基准只补缺、全局缺失仅验证快照建基 |
| P1：历史测试锁定「同渠道官方基准」 | **真实缺陷** | `channel-view.test.ts` 多处断言渠道行覆盖全局价；已改断言并补齐 `official_verified` 夹具 |
| P2：表达式缺少完整可比性证明 | **既有设计，不臆造** | 比较引擎在无法独立归因时返回 `NOT_COMPARABLE`；本轮未猜测可比性 |

### 10.2 代码修复

- `controller/pricing.go`：新增 `guardedOfficialEntryFromChannelPrice(modelName, row, global)`、`comparisonOfficialVerified`、`cloneOfficialEntry`。语义：
  - 全局官方价存在且同基准：只补缺失维度，不覆盖任何已有键；
  - 全局官方价存在但异基准：返回全局价克隆，渠道行不参与；
  - 全局官方价缺失：仅 `OfficialVerified=true` 的第一手快照可建基；
  - 百炼帮助中心来源对非阿里自有模型不得建官方基准。
- `controller/pricing_comparison.go`：指定渠道比较入口改走统一门控；`applyComparisonChannelPrice` 对未验证渠道行先清空全部官方字段，防止任务档位/按秒角标沿用旧渠道或顶层分母。
- `web/src/features/pricing/lib/channel-view.ts`：`officialEntry` 与后端同构；`applyChannelOfficialBasis` 仅在 `official_verified === true` 时采用渠道官方档位/秒价，否则 fail-closed 清空。
- 未修改任何价格数据、销售规则、`discount_plus` 口径或计费公式。

### 10.3 门禁结果（真实执行）

| 门禁 | 命令 | 结果 |
|---|---|---|
| 后端新增门控定向 | `go test ./controller/ -run 'TestGuardedOfficialEntry|TestApplyComparisonChannelPrice' -count=1` | 通过，退出码 0 |
| 后端定价相关稳定性 | `go test ./controller/ -run 'Pricing|Comparison|Bailian' -count=2 -shuffle=on` | 通过，退出码 0 |
| 前端定向 | `npx vitest run src/features/pricing/__tests__/channel-view.test.ts` | 19/19 通过，退出码 0 |
| 前端定价+渠道全量 | `npx vitest run src/features/pricing src/features/channels` | 146 文件 / 1501 用例通过，退出码 0 |
| 前端类型检查 | `npm run typecheck` | 通过，退出码 0 |
| 前端生产构建 | `npm run build` | 通过，退出码 0 |
| 后端全量编译 | `go build ./...`（在 `web/dist` 生成后） | 通过，退出码 0 |
| 补丁卫生 | `git diff --check` | 通过，退出码 0 |
| Go 四包总门禁 | `go test ./model/ ./service/ ./controller/ ./relay/ -count=2 -shuffle=on` | **未全绿**：`model` / `service` / `relay` 通过；`controller` 命中 4 项与定价无关的既有乱序失败 |

`controller` 全量失败项：`TestDeleteRedemptionBatch`、`TestUpdateOptionAliasBillingExprUsesPluginSchema`、`TestValidateTaskPluginChannelFillsPluginDefaultBaseURL`、`TestDeleteActiveTaskPluginPromotesEnabledVersionInRuntime`。为排除本轮归因，使用当前 `HEAD` 的独立临时工作树复现：干净基线在 `-count=1` 下复现 `TestDeleteRedemptionBatch`；基线全量在两种乱序种子下也失败，命中的是同类 task plugin 顺序污染测试（`TestTaskPluginDisplayOrderAndMetadata`）。这些失败域与本轮 5 个改动文件无代码交集；本轮定价相关 controller 子集已在 `-count=2 -shuffle=on` 下全绿。临时工作树已移除。

### 10.4 五态裁决

- **IMPLEMENTED**：前后端官方价统一门控；未验证渠道官方字段隔离；百炼第三方来源门禁；同基准只补缺维度。
- **TESTED**：新增 Go/前端回归锁全部通过；前端全量 1501 用例、controller 定价子集稳定性、typecheck、build、diff 检查通过。
- **VERIFIED**：无。代码层自动化通过不等同真实线上价格复核。
- **BLOCKED**：
  - 真实供应商发票/账户授权/余额变化仍为 `BLOCKED: AUTHORIZATION_REQUIRED`。
  - 真实浏览器 E2E 仍为 `BLOCKED: ENVIRONMENT_UNAVAILABLE`（`3000` 是托管旧二进制，`3001` 未启动，按红线不重启/停止托管服务）。
  - 优特-精选全部在售模型独立核算清单仍缺真实官方价、真实渠道报价与实际销售规则数据，未在本次批量改价。
- **FAILED**：`controller` 全量乱序存在既有失败（非本轮引入），已列出测试名与基线复现证据；本轮改动范围内无失败。

### 10.5 结论

本轮只修复「官方价基准选择 + 验证门禁」这一根因链，不把 `discount_plus 0.1` 的真实溢价误判为折扣，也不先批量改价。整体状态继续为 **PARTIALLY_VERIFIED**，不得宣布 `FULLY_VERIFIED`。

交付记录：代码修复提交 `472dd5f2c`（`fix(pricing): guard global official basis across channels`，6 文件）已推送 `origin/main`；未修改任何价格数据或销售规则。

## 11. 全仓冲突审计后的状态修正（2026-12-04）

- 全仓冲突审计发现第 4 节「分组倍率」「角标」曾以 `VERIFIED（代码层）` 表述，属于 over-claim：代码接线通过不等于真实账户倍率或真实官方价证据已验证。两项现统一改为 `PARTIALLY_VERIFIED（代码层）`。
- 角标代码链现已收敛为唯一后端比较结果；未验证渠道行、百炼帮助中心第三方模型均不得建立或补强官方基准。真实官方价/渠道报价复核仍为 `BLOCKED`，不得据此宣告方案 §16 完成。
- 本文件仍是唯一现行验收报告；历史章节保留当时事实，但状态裁决以第 4 节修正后的表格与最终审计记录为准。
