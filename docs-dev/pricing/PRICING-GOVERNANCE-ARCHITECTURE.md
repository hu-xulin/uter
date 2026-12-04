# Uter 定价治理统一架构方案（整合决策稿）

> 状态：**待决策，不直接实施**
> 日期：2026-12-03
> 输入：用户《价格流程审查意见》九节 + 当前 Uter 源码与测试实证
> 范围：官方价、渠道价、优特价三条链路，自动更新与监测闭环，定价页/创建渠道/编辑渠道/监测四类消费者
> 结论摘要：审查意见指出的方向**大部分正确**，其中 3 项（来源优先级、渠道价三概念分离、fail-closed）在源码里已有基础实现但**未被统一表述或未被独立验证**；5 项为**真实架构缺口**，需要新建组件；2 项与用户既有硬约束存在张力，**必须单独决策，不能默认采纳**。

---

## 0. 一页决策摘要

### 0.1 用户三条硬约束（本次方案继续遵守，不可被审查意见覆盖）

| 编号 | 硬约束 | 当前真源 |
|---|---|---|
| H1 | 官方价唯一；渠道价不得以任何容差/倍率升级为官方价 | `controller/pricing.go#resolveOfficialPricesWithReferences`、`model/pricing.go#channelPriceDisplayView` |
| H2 | 优特价唯一来源是创建/编辑渠道配置的定价规则 | `channels.settings.batch_pricing_config`、`ChannelInternalPricing`、`service/channel_batch_pricing.go` |
| H3 | 角标只能由 `优特价 / 官方价` 推导；无官方价静默；多档按价格表第一档与同档官方价比 | `web/src/features/pricing/lib/price.ts#getDiscountInfo`、`getTaskFirstTierRatio` |
| H4（补充红线） | 手动选择的模型列表是绝对边界，自动同步只改属性不增删 | `service/channel_batch_pricing.go`、`pruneHiddenUterRouteModels` |
| H5（补充红线） | 运营手填价格、渠道与页面配置不得被自动订正 | 各 provider 同步器 `OverwriteManual=false` |

### 0.2 五个 P0（建议按此顺序决策与实施）

| P0 | 审查意见要求 | 本方案建议 | 是否需要新增表 |
|---|---|---|---|
| P0-1 | 官方价来源优先级统一 + LiteLLM 显式化 + 维度级来源追踪 | 优先级**代码已实现六级**（P0 厂商页 → P1 Models.dev 原厂 → P2 LiteLLM 原厂 → P3 预设 → P4 上游官方参考 → P5 兄弟预设），先统一文档与配置表；**新增**维度级来源证据快照 | 是 |
| P0-2 | 官方价 / 渠道采购价 / 优特销售价彻底分离；group_ratio 语义归一 | 数据字段**已分离**（`Tiers` / `ChannelPrice` / `PurchasePricing` / `InternalPricing`），但**命名与写入链混淆**；新增 `PriceKind` 强类型与 `ratio_scope` 字段，禁止跨层写入 | 部分 |
| P0-3 | 渠道价必须经真实账户/账单验证，不能用官方价×倍率冒充 | 现状 `applyGroupRatioToRecord` 在别名占位场景**确实用官方参考价 × 分组倍率写渠道价**，必须标记 `DERIVED_FROM_OFFICIAL` 且 `UNVERIFIED`；已有 `purchase_pricing` 手工验证入口与发票导入，需升级为独立验证引擎 | 是 |
| P0-4 | 统一前后端价格计算，修复表达式档位与计费单位不一致 | 建 `Pricing Governance Engine` 作为**唯一**标准化产出方；前端 `getDiscountInfo` 退化为纯展示消费者。保留用户已授权的首档/同档匹配语义，不用"AST 顺序"覆盖业务规则 | 否（新增服务端接口） |
| P0-5 | 自动更新原子发布、版本、回滚、冲突检测、失败隔离 | 现状是**逐条写 + 失败保留上一行**，无批次原子性；新增 `pricing_release` 批次表 + 两阶段发布（staging → CAS 切换） | 是 |

### 0.3 需要用户拍板的 6 个决策项

| 编号 | 议题 | 审查意见 | 现状/硬约束 | 建议 |
|---|---|---|---|---|
| D1 | 角标是否展示多维度折扣 | 每维度独立计算；不一致时显示范围 | H3 只允许 `优特价/官方价` 单一比值；用户 2026-12-03 已授权"多档按第一档" | **拆分表达**：保持单一角标算法不变，另增"逐维折扣明细"展示；不改角标契约 |
| D2 | 分组倍率语义 | group_ratio 必须明确是采购/折扣/销售哪一层 | 代码里同一个 `group_ratio` 同时出现在上游账户分组（`applyGroupRatioToRecord`）和用户展示分组（`getDisplayGroupRatio`） | **重命名为两类**：`upstream_group_ratio` / `user_group_ratio`；必须显式声明 scope，禁止裸用 |
| D3 | 是否引入统一 AST 解析器 | 建 AST，显式声明基准档/生效档 | 现有正则+时间门控规则已被测试锁定，AST 重写有回归风险 | **渐进**：先加"档位语义声明"元数据与静态守卫，AST 作为 P2 独立课题，不推翻首档规则 |
| D4 | 前端是否完全停止价格计算 | 后端产出标准化结果，前端只消费 | `getDiscountInfo` 在前端，且被 566+ 用例覆盖 | **两阶段**：P0 新增后端 comparison 接口并让前端优先消费；P2 删除前端计算分支（需全量回归授权） |
| D5 | 官方价实时性 | 来源版本/规则/汇率/渠道变化触发主动失效；区分 LAST_KNOWN_GOOD / CURRENT_VERIFIED | 20s TTL + `PricingCacheEpoch`，无来源版本失效；已有 `OfficialFetchEvidence` 但未接入缓存键 | **采纳**：缓存键加入来源哈希 + 汇率版本；新增 `freshness_status`，过期数据只允许标 STALE，不得作为 VERIFIED 发布 |
| D6 | 自动更新是否默认发布 | 原子发布、失败回滚、不发布不完整版本 | 当前逐条写、失败保留上一行；`ChannelPricingSchedule` 隐藏 basis 不参与 | **采纳原子发布**：失败整批不发布；但"人工配置价"永远不被自动更新覆盖（H5） |

---

## 1. 现状基线（实证清单）

### 1.1 三层价格数据的物理落库（已实现，命名需治理）

| 概念 | 存储位置 | 语义 | 当前写入方 | 风险 |
|---|---|---|---|---|
| 官方绝对价 / 倍率 | `ChannelOfficialPricing.Tiers` + `PriceKind=OFFICIAL_ABSOLUTE/OFFICIAL_RATIO` | 厂商公开列表价 | `resolveOfficialPrices`、vendor/aggregated 采集器 | 倍率换算有 `RatioBasis` 记录公式版本（`service/generic_upstream_pricing.go:959`） |
| 上游渠道报价 | `ChannelOfficialPricing.ChannelPrice` / `ChannelPriceTiers` | 上游账户在所选分组下的报价 | `applyGroupRatioToRecord`（`service/uterapi_catalog.go:577`）、`genericOfficialPricing` | **别名占位模型用官方参考价 × 分组倍率写此字段**（`uterapi_catalog.go:611-619`），无 `DERIVED` 标记 |
| 渠道采购成本 | `ChannelModelPricing.PurchasePricing` → `ChannelPurchaseCost{verified,source}` | 操作员确认的合同成本 | 人工录入；`PurchaseVerified=true` 需合同/账单确认 | 无自动账单驱动；`service/upstream_invoice.go` 仅做样本/发票对账，不写回成本 |
| 优特销售价 | `ChannelInternalPricing` | 创建/编辑渠道定价规则 | 批量定价、手工编辑；同步只改自动派生价 | `Source` 字段标识写入方，人工价受保护 |
| 计费表达式 | `BillingExpr` + `ExpressionHash` + `ExpressionStatus` | 可执行规则 | `NormalizeUpstreamExpression` 编译通过后写入 | 未编译通过标 `NeedsReview`，不生成猜测价（`model/channel_model_pricing.go:211-220`） |
| 请求级价格快照 | `BillingPriceSnapshot`（不可变） | 预扣/结算同一契约 | 请求日志生成时写入 | 唯一键 `(request_id, task_id, model_name)`；`PriceContract`/`PurchaseContract` 冻结（`model/billing_price_snapshot.go:66-109`） |

**结论**：审查意见"三者必须独立存储"在数据层面**已基本实现**；真正缺口是**类型契约不强制**（字段可空、可错填）、**写入链未隔离**（官方价派生值可进渠道价）、**语义标记缺失**（无 `PriceKind` 强校验的传播链）。

### 1.2 官方价链路（部分实现）

**六级优先级已在代码中实现**（`controller/pricing.go:294-345`）：

```
P0 厂商官网    CachedVendorOfficialReference()
P1 Models.dev  ┐
P2 LiteLLM     ┘ CachedAggregatedOfficialReference()（有序：models.dev 先、LiteLLM 补缺，service/vendor_official_pricing.go:214-232）
P3 预设        getPresetModelRatiosNonBlocking(referencePresetID)
P4 上游渠道    service.LoadUterRouteOfficialReference()
P5 兄弟预设    getPresetModelRatiosNonBlocking(fallbackPresetID)
```

- **LiteLLM 事实**：已实现，URL 为 `model_prices_and_context_window.json`（`vendor_official_pricing.go:153`），有原厂身份门控 `litellmOfficialSourceEligible`（`vendor_official_pricing_parsers.go:893-925`），非原厂/转售商被拒绝。审查意见"未明确 LiteLLM"是**文档表述问题**，不是功能缺失。
- **来源身份分类已实现**：`service/official_provider_identity.go` 定义 `VERIFIED / OFFICIAL_PROVIDER_NOT_FOUND / UNKNOWN_PROVIDER / MODEL_IDENTITY_MISMATCH / REJECTED_NON_OFFICIAL_SOURCE`，第三方不能靠排序晋升。
- **抓取证据已实现**：`OfficialFetchEvidence{URL, HTTPStatus, ContentType, ResponseHash, FetchedAt, ParsedModelCount, Reason}`（`vendor_official_pricing.go:48-85`），但**只在源级**，未到单个价格维度。
- **缓存**：`officialPricesCacheTTL = 20 * time.Second`，`cachedResolveOfficialPrices` 用 `model.PricingCacheEpoch()` 做失效（`controller/pricing.go:201-226`）。无来源版本/汇率版本/上游变化触发失效。
- **覆盖门禁**：`overlayChannelOfficialPrices` 只在容差内补缺；`ChannelOfficialVerified` 为 boolean 标记（`model/pricing.go:87,184`），无 `source_url/effective_from/raw_value/normalized_value` 维度级字段。

**缺口**：
1. 维度级来源元数据（审查意见 1 的 11 个字段）**未实现**；
2. 跨源一致性校验引擎（审查意见 2）**未实现**；
3. `PricingCacheEpoch` 不含来源/汇率版本，**LAST_KNOWN_GOOD vs CURRENT_VERIFIED 未区分**；
4. 官方价换算 `model_ratio × 2` 对 New API ratio 有 `RatioBasis` 记录，但**未对每种计费形态建立独立转换器契约**。

### 1.3 渠道价链路（部分实现，语义风险真实存在）

- `genericOfficialPricing`（`service/generic_upstream_pricing.go:858-968`）按 `billing_expr > quota_type/model_price > official_price > ratio` 判定，但**已修正语义**：可执行 `billing_expr` 写入 `ChannelPrice`，`Tiers` 留空，注释明确"网关发布的是渠道报价，不是厂商官方价"（`:871-880`）；无单位的 `official_price` 标 `UNKNOWN + needs_review`（`:908-923`）；ratio 需要 `quota_per_unit` 才能换算，否则标 `RATIO_BASIS_UNKNOWN`（`:938-951`）。
- `applyGroupRatioToRecord`（`service/uterapi_catalog.go:577-629`）把上游分组倍率同时写入 `InternalPricing.billing_expr`（`(expr) * ratio`）与 `ChannelOfficialPricing.ChannelPrice`。**别名占位分支**（`:611-619`）用官方参考 tier × ratio 写 `ChannelPrice`，注释解释是"上游目录把别名挂在另一模型的表达式下"的兜底——这正是审查意见 P0-3 指出的"用官方价乘倍率冒充渠道价"的真实场景。
- Uter.api 汇率（`service/uterapi_credit_exchange_rate.go:33-71`）：`factor=1/USDExchangeRate`，`channelFactor=factor×UterAPICreditPurchaseCostRate`；只换算 `ChannelPrice`，官方 `Tiers` 不变；`InternalPricing` 只按 FX 换算（不含充值成本率）。有真实公式与非零/NaN/Inf 门禁，但**只有测试夹具（5 倍汇率、1.0304 成本率），无真实账户余额/账单交叉验证**。
- 已有对账能力：`ReconcileChannelUpstreamBilling`（规则样本）、`ReconcileUpstreamBillingSamples`（用量+成本样本）、`upstream_invoices` 导入（`docs-dev/pricing-remediation/PHASE-08-FINANCIAL-RECONCILIATION.md`）；自动拉取账单仍 `BLOCKED`（无授权凭据）。
- 监测复用计费函数：`service/upstream_monitor_billing.go` 的网关腿按同一 `PriceContract` 推导理论 quota，与真实扣费对账；上游成本来自 `billing_cost_breakdowns.amount_usd`。

**结论**：审查意见"渠道价真实性验证"部分已被 `purchase_pricing` + 发票导入覆盖，但**默认路径（无人工合同成本时）仍依赖上游公开报价与派生值，标 `UNVERIFIED` 的机制不完整**。

### 1.4 优特价与角标链路（部分实现，用户已授权规则需保留）

`web/src/features/pricing/lib/price.ts#getDiscountInfo` 分支顺序：

```
按秒（channel_official_per_second_usd / official_price_per_second）
  → 多档任务首档 getTaskFirstTierRatio（同档匹配）
  → 按张 getTaskPerImageUSD
  → 按次 quota_type=1
  → 表达式输入价 getDynamicInputPriceUSD（分时按 now，普通取首档）
  → 全局 ratio → 无官方价静默
```

- 角标单一算法 `badgeFromRatio`，`ratio<1` 显示折扣、`round(ratio×100)/100>1` 显示溢价（`price.ts:794-822`）。**只比较输入价**，审查意见三.1 成立；但"多档按第一档"是用户 2026-12-03 明确授权，不能推翻。
- 精度：后端 `decimal.Decimal` + 受检浮点转换 + int quota（`common.QuotaFromFloatStrict`/`QuotaRoundStrict`）；前端角标 `Math.round(ratio*100)/100` 与展示 `toFixed(4/6)`。**前后端精度规则不统一**，审查意见三.6 成立。
- 前后端口径：后端 `channelPriceDisplayView` 产出标准化价格字段，但**角标在前端算**，后端不产出比较结果（审查意见三.4 成立）。
- 分时：`getCurrentTimePricingTiers` 用 `now`；后端 `uterRouteTimeGatedDefaultSource` 取 else 默认档。时区/夏令时/边界主动失效**未完整实现**（审查意见三.3 成立）。

### 1.5 自动更新与监测（部分实现）

- 唯一规则：`channels.settings.batch_pricing_config`；隐藏 `ChannelPricingSchedule` basis/mode/value 不参与（`MEMORY-details.md:190`）。
- 调度：`GenericUpstreamSyncTask` / `UterRouteUpstreamSyncTask` / `BailianUpstreamSyncTask`，互斥锁 `acquireUpstreamSyncLock` / `acquireChannelPricingSyncLock`（`PHASE-06`）。
- 保护：同步只覆盖自动派生价，人工价保留；`PricingVersion` 变化写入账单；失败保留上一版。
- **未实现**：批次级原子发布、版本号显式字段、更新前后完整 diff、自动回滚、冲突检测、异常告警分发、部分模型失败隔离后的整批门禁（`PHASE-06 §3` 与审查意见五一致）。
- 监测独立验证：`service/upstream_monitor_*` 使用冻结快照 `PriceContract` + `billing_cost_breakdowns.amount_usd` 真值，按 `usage_semantic` 归一化后逐维比对；**不是简单调用同一个价格函数**——但创建渠道侧没有同等的"独立账户对账"入口。

---

## 2. 审查意见逐条对齐矩阵

### 2.1 官方价链路（5 条）

| # | 意见 | 判定 | 处置 | 优先级 |
|---|---|---|---|---|
| A1 | 来源优先级统一、补齐 LiteLLM | **部分成立**：代码已六级且含 LiteLLM，文档未统一 | 统一 `PRICE-SOURCE-PRIORITY.md`；配置项显式列 P0–P5 与使用条件；加静态守卫禁止渠道源进入 P0–P3 | P0-1 |
| A2 | 每维度保存 11 个来源字段 | **成立：未实现** | 新增 `OfficialPriceEvidence` 维度级记录；每维度写 source/source_url/source_record_id/fetched_at/effective_from/until/version/currency/billing_unit/verification_status/raw+normalized | P0-1 |
| A3 | first-wins 增加一致性校验 | **成立：未实现** | 新增 `PriceConsistencyGuard`：模型/地区/币种/单位/服务等级/生效时间六维一致校验，超阈值进 `NEEDS_REVIEW`，禁止拼接 | P0-1 / P1 |
| A4 | 价格接近不代表官方价，普通渠道价不得升级 | **代码已遵守，但文档表述有漏洞** | `overlayChannelOfficialPrices` 保持只补缺；`ChannelOfficialVerified` 只能由官方注册表证据置位；补测试锁死"2% 容差不得升级" | P0-2 |
| A5 | `model_ratio×2` 不能推广 | **部分成立** | 为 token/按秒/按张/按次/音频/缓存 TTL 建独立 `OfficialPriceConverter` 接口；ratio 路径保留 `RatioBasis` 审计 | P1 |
| A6 | 缓存实时性与 LAST_KNOWN_GOOD/CURRENT_VERIFIED | **成立：未实现** | 缓存键加入来源哈希+汇率版本+规则版本；新增 `freshness_status=VERIFIED/STALE/NEEDS_REVIEW/UNVERIFIED`；过期价格不得标 VERIFIED | P0-5 / P1 |

### 2.2 渠道价链路（4 条）

| # | 意见 | 判定 | 处置 | 优先级 |
|---|---|---|---|---|
| B1 | 三类价格独立存储 | **数据层已实现，语义层未强制** | 加 `PriceKind` 强类型写入门禁：官方价引擎只能写 Tiers，成本引擎只能写 PurchasePricing，销售规则只能写 InternalPricing | P0-2 |
| B2 | 官方价×group_ratio 不能当真实采购价 | **成立：别名分支真实存在** | 派生值必须标 `DERIVED_FROM_OFFICIAL` + `UNVERIFIED`；禁止进入 `PurchasePricing`；成本只认人工合同或账单对账 | P0-3 |
| B3 | group_ratio 语义必须明确 | **成立：命名的确混淆** | 拆 `upstream_group_ratio`（上游账户）与 `user_group_ratio`（用户分组）；所有写入点显式声明 scope | P0-2 |
| B4 | Generic 字段不能按名字判语义 | **部分成立**：已有 `PriceKind` 分类与冲突检测，但无上游字段映射表 | 新增 per-provider 字段语义映射配置（`account_cost`/`retail_price`/`official_price`/`group_ratio`），只有 `account_cost` 可写成本 | P0-3 |
| B5 | 汇率需真实账户验证 | **成立**：当前仅夹具 | 建立四账对账（余额变化/调用量/账单金额/系统金额）；无凭据时标 `UNVERIFIED`，不得标准确 | P0-3 |
| B6 | 独立 Channel Cost Verification Engine | **成立：未实现** | 新建引擎，独立于创建渠道计算函数；监测复用该引擎而非创建时逻辑 | P0-3 |

### 2.3 优特价链路（6 条）

| # | 意见 | 判定 | 处置 | 优先级 |
|---|---|---|---|---|
| C1 | 角标只比输入价可能误导 | **成立但与 H3 冲突** | 见 D1：角标算法不变，另加逐维折扣明细 | 决策后 P1 |
| C2 | 档位选择不依赖首档/末档顺序 | **部分成立**：首档/末档是用户授权规则 | 见 D3：加语义声明元数据，不推翻首档规则；AST 独立课题 | 决策后 P2 |
| C3 | 分时考虑时区、边界、缓存失效 | **成立：部分缺失** | 时间条件显式时区；档位切换前主动失效 comparison 缓存；补边界测试 | P1 |
| C4 | 前后端按秒/按张口径统一 | **成立** | 后端 `Pricing Comparison API` 产出标准化比较结果；前端优先消费；见 D4 | P0-4 |
| C5 | 优特价来源隔离 | **代码已实现**（`Source` 字段 + 人工价保护 + 手动模型边界） | 补"禁止自动覆盖人工配置/禁止自动扩展模型列表"的静态守卫与测试 | P1 |
| C6 | 精度与浮点 | **成立** | 统一 `Decimal` 金额与 ratio 精度契约；计算不提前 round，仅展示格式化 | P1 |

### 2.4 遗漏计费场景（审查意见四）

现有覆盖：Token 输入/输出、缓存读写（含 1h/12h）、长上下文阶梯、按秒、按张、按次、图片/音频维度、多档表达式。
待补：`Batch 折扣`、`服务等级（Standard/Priority/Flex）`、`区域定价`、`免费额度/赠送`、`最低消费`、`失败重试是否扣费`、`视频分辨率×时长组合`、`多模态混合计费`。
建议：作为 P1 范围，以"计费场景矩阵"形式纳入 `Pricing Engine` 的输入契约，不新增价格类型，只新增维度声明与测试矩阵。

### 2.5 自动更新（审查意见五）

现状与缺口见 §1.5。建议新增 `pricing_release` 批次表，字段含 `release_id, version, task_id, source_versions{official,channel,fx,rule}, diff_json, status(staged/verified/published/rolled_back), created_at, published_at, rollback_of`。两阶段发布：
1. 所有变更写 staging 表（不覆盖现行价）；
2. 独立验证引擎对 staging 全量校验；
3. 全部通过才用单条 CAS 切换 `active_release_id`；
4. 任一失败整批不发布，保留 `LAST_KNOWN_GOOD`，标 `STALE` + 告警。

### 2.6 测试不足（审查意见六）

| 现状 | 缺口 |
|---|---|
| 566+ 前端定价用例、Go 三包全绿、实盘快照 `LIVE-SNAPSHOT-20261202.json`、组件层角标断言 | 测试集中少数模型；同源验证（创建与监测同一函数）；异常矩阵不完整 |
| 已有 `gpt_luna_official_price_governance_test.go` 等门控测试 | 需扩展到全量已启用模型 + 全渠道 + 全维度 + 全分组 + 全表达式结构 |

建议补充的异常测试矩阵（节选，完整表见 §6）：官方价突然 100 倍、官方价为 0、上游缺价、旧价格、汇率为 0/反向、模型映射错误、分组倍率重复、重复维度、Token 价当秒价、时间档边界、仅输入价更新、并发写、发布中断。

---

## 3. 目标架构：Uter Pricing Governance Engine

### 3.1 分层图

```
┌─────────────────────────────────────────────────────────────────────┐
│ 统一数据消费者                                                       │
│ 创建渠道 · 编辑渠道 · 定价页 · 监测 · 自动更新 · 计费预扣/结算          │
└───────────────────────────┬─────────────────────────────────────────┘
                            │ 只消费标准化结果，不自行计算
┌───────────────────────────▼─────────────────────────────────────────┐
│ L4 独立验证与发布层                                                   │
│ Channel Cost Verification · Official Crosscheck · PriceConsistency  │
│ Diff/Version · Atomic Release · Rollback · Alert                    │
└───────────────────────────┬─────────────────────────────────────────┘
┌───────────────────────────▼─────────────────────────────────────────┐
│ L3 统一计算与比较层                                                   │
│ Official Resolver · ChannelCost Resolver · UterSale Resolver         │
│ Price Comparison Resolver（唯一角标产出方）· Decimal 精度契约          │
└───────────────────────────┬─────────────────────────────────────────┘
┌───────────────────────────▼─────────────────────────────────────────┐
│ L2 标准化与来源验证层                                                 │
│ 模型映射 · PriceKind 强类型 · 币种/单位/时区/生效时间归一              │
│ 来源身份门控（原厂/聚合/转售）· 维度级证据 · freshness_status          │
└───────────────────────────┬─────────────────────────────────────────┘
┌───────────────────────────▼─────────────────────────────────────────┐
│ L1 独立数据获取层                                                     │
│ 厂商官网 · Models.dev · LiteLLM · 上游账户（授权 API/登录）· 汇率      │
└─────────────────────────────────────────────────────────────────────┘
```

### 3.2 三类价格的写入主权（强约束）

| 价格数据 | 唯一写入引擎 | 允许写入字段 | 禁止行为 |
|---|---|---|---|
| OfficialPrice | Official Pricing Engine | `ChannelOfficialPricing.Tiers`, `PriceKind`, `OfficialEvidence` | 不得写 `ChannelPrice`/`PurchasePricing`/`InternalPricing` |
| ChannelCostPrice | Channel Cost Engine | `PurchasePricing`（`verified`, `source`, `note`） | 不得由官方价×倍率写入；不得由公开报价自动晋升 |
| UterSalePrice | Uter Pricing Rules Engine | `ChannelInternalPricing` | 不得读官方价自行生成；不得覆盖人工价；不得跨模型边界 |
| 展示折扣 | Price Comparison Engine | 只读计算，不落库到价格表 | 不得反向写任何价格字段 |

**实现手段**：把上述约束编码为 `PriceWriteGuard`，所有写 `ChannelModelPricing` 的路径必须经过它；新增静态守卫测试禁止绕过直接 `Model(...).Update`。

### 3.3 维度级来源证据与四状态

新增 `official_price_evidence` 与 `channel_price_evidence` 表（可按现有 `ChannelOfficialPricing` JSON 内嵌字段过渡，但最终独立成表）：

```
model_key, channel_id, dimension(input/output/cache/create_cache_1h/audio/image/per_second/per_call)
source, source_url, source_record_id, fetched_at
effective_from, effective_until, source_version
currency, billing_unit, service_tier, region
verification_status   // VERIFIED / STALE / NEEDS_REVIEW / UNVERIFIED
raw_value, normalized_value, raw_hash
```

**四状态语义（审查意见八）**：
- `VERIFIED`：来源与价格均经独立验证，且在有效期内 → 允许发布；
- `STALE`：曾验证正确但过期/来源版本变化未复核 → 只能作 LAST_KNOWN_GOOD 展示，不得标 VERIFIED；
- `NEEDS_REVIEW`：存在冲突、差异或不确定性 → 不参与比较与自动发布；
- `UNVERIFIED`：无足够证据 → 不参与比较，不猜价。

与现有 `OfficialSourceVerified / ChannelPricingVerifyStatus* / PurchaseVerified` 对齐，不另起第二套语义。

### 3.4 官方价来源链与一致性校验

1. 在 `controller/pricing.go` 注释所述的六级链上，为每层附 `source_tier` 与 `verification_status`；
2. `PriceConsistencyGuard` 在合并前校验：模型身份、地区、币种、计费单位、服务等级、生效时间；不一致则**拒绝拼接**，相关维度标 `NEEDS_REVIEW`；
3. 跨源差异超阈值（建议默认 ±15%，可配置）进人工复核，不自动选择"看起来合理"的值；
4. `overlayChannelOfficialPrices` 保持只补缺；新增测试：官输入 $1、渠道 $0.98、输出缺失时，渠道输出 $4.90 **不得**成为官方输出价。

### 3.5 Channel Cost Verification Engine（独立于创建渠道）

```
1. 通过已授权 API/登录获取上游账户价格与计费规则   // 无凭据 → BLOCKED/UNVERIFIED
2. 获取模型映射、分组倍率（upstream_group_ratio）、币种与汇率快照
3. 获取实际账户扣费记录（余额变化 + 调用量 + 账单行）
4. 用独立实现计算采购价（禁止调用创建渠道的价格函数）
5. 与 PurchasePricing 对比，超阈值标异常
6. 无法获取真实价格 → UNVERIFIED，不伪装准确
```

与现有 `ReconcileUpstreamBillingSamples` / `upstream_invoices` / `billing_cost_breakdowns.amount_usd` 对接；监测任务调用**本引擎**而非创建时计算函数，从而具备发现同源错误的能力。

### 3.6 统一表达式语义（不推翻用户授权规则）

- 保留：`getCurrentTimePricingTiers`（分时按 now）、`getDynamicPricingTiers` 首档、`getTaskFirstTierRatio` 第一档+同档匹配、`getTaskPerSecondUSD` 最后一个 duration（与后端逐字同口径）。
- 新增 `PricingTierSemantics` 元数据：`baseline_tier / active_tier / condition_scope / unit / timezone / effective_from_until`，由 resolver 显式声明，避免"数组顺序=业务语义"。
- P2 再评估统一 AST 解析器（D3），迁移前不得改变已锁定的档位选择结果。

### 3.7 统一比较结果产出（前后端口径）

新增服务端接口 `GET /api/pricing/comparison?channel=&model=&group=&at=` 返回：

```
{ model, channel, group, official_price, utter_price, ratio,
  dimensions: { input: {official, utter, ratio}, output: {...}, cache_read: {...} },
  basis: { tier_label, timezone, effective_at, source_versions },
  verification_status, freshness_status }
```

前端 `getDiscountInfo` 优先消费该结果；无接口时保留现有本地计算作为回退（D4 决策后移除）。角标算法保持 H3 不变。

### 3.8 精度契约

- 内部金额：`decimal.Decimal` + `Money`（当前已有）；
- ratio：高精度计算，展示时才 `round(ratio×100)/100`；
- 计费：`common.QuotaFromFloatStrict`/`QuotaRoundStrict`，禁止裸 `int(float64)`（当前已有）；
- 展示：`toFixed(4/6)` 按金额大小，与账单精度一致；
- 禁止用展示值参与任何下游计算。

### 3.9 原子发布

见 §2.5。发布状态写入 `pricing_release`，账单快照 `BillingPriceSnapshot.PricingVersion` 引用发布版本，保证历史请求可还原。

---

## 4. 分阶段路线图

| 阶段 | 范围 | 交付物 | 门禁 |
|---|---|---|---|
| P0-A（文档与契约） | 统一来源优先级文档、`PriceKind` 强类型与写入主权、group_ratio 重命名决策 | `PRICE-SOURCE-PRIORITY.md`、写守卫、静态测试 | `go test ./model/ ./controller/ ./service/`、`bun run test -- src/features/pricing` |
| P0-B（证据与验证） | 维度级证据表、四状态、Channel Cost Verification Engine、别名派生标记 | 新表迁移、验证 API、UNVERIFIED 门禁 | 异常矩阵全绿；无凭据场景必须 BLOCKED，不得 PASS |
| P0-C（原子发布） | `pricing_release`、两阶段发布、回滚、告警 | 发布 API、批次测试 | 中断/部分失败整批不发布；人工价不被覆盖 |
| P0-D（统一比较） | Comparison API、前端消费 | 新接口 + 前端适配 | 前后端角标逐模型一致；无官方价静默 |
| P1 | 一致性校验、缓存失效、时区边界、精度统一、遗漏计费场景、全量异常测试 | 各 converter/guard、测试矩阵 | 全量已启用模型 × 全渠道 × 全维度快照对账 |
| P2 | 统一 AST 解析器、前端计算逻辑移除、真实账户自动对账（需授权） | AST、清理 PR、对账任务 | 需用户单独授权与凭据；未授权保持 BLOCKED |

---

## 5. 验收标准（建议纳入 UAP）

| 验收项 | 硬性标准 | 当前状态 |
|---|---|---|
| 官方价来源 | 每维度可追溯到 VERIFIED 来源；LiteLLM 用原厂门控 | 部分（源级证据已有，维度级缺失） |
| 官方价准确性 | 与当前生效厂商价一致；过期标 STALE 不标 VERIFIED | 部分 |
| 渠道价准确性 | 与账户真实采购成本一致；派生值标 UNVERIFIED | 部分（人工合同成本已有） |
| 优特价准确性 | 与渠道配置规则一致；人工价不被自动覆盖 | 已实现，需补守卫 |
| 计费维度 | 不缺失、不错配、不混用 | 部分（`PriceComparisonScope`/`NOT_COMPARABLE` 已有） |
| 汇率 | 方向、时间、币种经验证；四账对账 | 部分（公式与门禁有，真账无） |
| 表达式 | 无法可靠解析时拒绝发布 | 已实现（`NeedsReview`） |
| 角标 | 同单位同条件比较；无官方价静默 | 已实现，多维度展示待决策 |
| 自动更新 | 原子更新、可回滚、不发布不完整版本 | 未实现 |
| 历史版本 | 可追溯、可回滚 | 部分（BillingPriceSnapshot 已有，release 缺失） |
| 监测 | 能发现同源计算错误 | 部分（真实成本对账有，创建侧无独立验证） |
| 异常处理 | 不猜价、不静默覆盖、不虚报 PASS | 已实现部分语义，需统一状态机 |

**UAP 落地建议**：新增规范 `UAP-PRICE-GOVERNANCE`，executor=pricing.governance，validator=pricing.independent_verification；状态沿用 `PARTIALLY_VERIFIED`，未授权凭据场景标 `BLOCKED: AUTHORIZATION_REQUIRED`。

---

## 6. 必补异常测试矩阵（节选）

| 异常场景 | 预期 |
|---|---|
| 官方价突然上涨 100 倍 | 一致性校验拦截，整批不发布 |
| 官方价为 0 / NaN / Inf | 不作为正常价格，标 NEEDS_REVIEW |
| 上游价格缺失 | 标 UNVERIFIED，保留上一版 |
| 上游返回旧价格（source_version 落后） | 标 STALE，不标 VERIFIED |
| 汇率为 0 / 反向 | 阻止计算，保留上一版 |
| 分组倍率重复应用（alias 派生 + 账户分组） | 测试必须失败 |
| 同一模型出现重复维度 | 检测冲突，不拼接 |
| Token 价格被当按秒价比较 | 阻止比较，角标静默 |
| 时间档位切换边界（含夏令时） | 精确断言切换前后档位与缓存失效 |
| 仅输入价更新，输出价缺失 | 不发布半套价格 |
| 发布过程中任务失败 | 整批回滚，状态 ROLLBACK |
| 并发两次发布 | CAS 保证只有一个生效 |
| 渠道价 $0.98 接近官价 $1、输出缺失 | 渠道 $4.90 不得成为官方输出价 |
| 人工配置价被自动同步 | 测试必须失败（H5） |

---

## 7. 风险与不做的事

1. **不做实时账单自动拉取**（无授权凭据，保持 BLOCKED，不模拟 PASS）；
2. **不推翻用户已授权的档位规则**（首档、同档匹配、按秒末档）；多维度角标与 AST 重写必须单独决策；
3. **不覆盖运营手填价格/渠道配置**；自动更新只写自己拥有的字段；
4. **不改本地 3000 服务二进制**（未授权不得 restart/kill）；源码修复需按部署流程生效；
5. **不把测试夹具当线上真值**：`5 倍汇率 / 1.0304 成本率 / gpt-a` 只是公式验证夹具；
6. **不静默降级**：任何 UNVERIFIED/STALE/NEEDS_REVIEW 必须在 UI/API 可见。

---

## 8. 源码索引（供复核）

| 主题 | 入口 |
|---|---|
| 官方价优先级 | `controller/pricing.go#resolveOfficialPricesWithReferences`（294-345） |
| 聚合源 LiteLLM | `service/vendor_official_pricing.go:214-232`、`vendor_official_pricing_parsers.go:893-925` |
| 来源身份 | `service/official_provider_identity.go` |
| 抓取证据 | `service/vendor_official_pricing.go#OfficialFetchEvidence`（48-85） |
| 缓存 | `controller/pricing.go:201-226` |
| 渠道价分类 | `service/generic_upstream_pricing.go#genericOfficialPricing`（858-968） |
| 分组倍率写入 | `service/uterapi_catalog.go#applyGroupRatioToRecord`（577-629） |
| 汇率换算 | `service/uterapi_credit_exchange_rate.go:33-71` |
| 价格数据结构 | `model/channel_model_pricing.go:176-308` |
| 请求价格快照 | `model/billing_price_snapshot.go:66-109` |
| 角标算法 | `web/src/features/pricing/lib/price.ts#getDiscountInfo`（859-1056） |
| 首档比价 | `web/src/features/pricing/lib/price.ts#getTaskFirstTierRatio`（697-736） |
| 批量定价门禁 | `service/channel_batch_pricing.go#resolveBatchBasePriceWithReferences`（1424-1564） |
| 上游对账 | `service/upstream_reconciliation.go`、`service/upstream_billing_samples.go` |
| 监测计费验证 | `service/upstream_monitor_billing.go`、`model/billing_usage_semantic.go` |
| 已有治理阶段 | `docs-dev/pricing-remediation/PHASE-01/06/07/08`、`docs-dev/pricing/PRICE-ACCURACY-PLAN.md` |

---

## 9. 结论

审查意见指出的**三个正确方向**应当保留：官方价不能被普通渠道价覆盖；优特价只来自渠道配置；无法解析时 fail-closed。
五个 P0 中，**P0-2 / P0-3 / P0-4 / P0-5 为真实架构缺口**，P0-1 主要是文档与契约统一。
所有与既有硬约束冲突的建议（多维度角标、AST 重排档位）已转为 D1/D3 决策项，**未在本方案中默认改变用户已授权的定价语义**。
请优先对 §0.3 的 6 个决策项给出取舍，再进入 P0 实施。
