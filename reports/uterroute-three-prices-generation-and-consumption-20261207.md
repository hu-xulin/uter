# Uter Route 官方价 / 渠道价 / 优特价生成逻辑与消费链梳理

- 梳理日期：2026-12-07 02:39 CST
- 范围：`Uter Route`（渠道类型 65）及其三类价格的生成、存储、消费全链路
- 性质：只读源码梳理，未改动业务代码、未提交、未推送、未写库
- 口径基准：`AGENTS.md`、`.agents/context/PROJECT-CONTEXT.md`、UDS 8.0.0

## 0. 一句话结论

三类价格是三条**刻意隔离**的链路：**官方价全局唯一**（厂商官网 > models.dev > LiteLLM），只作划线基准与折扣分母，**不参与扣款**；**渠道价跟着渠道走**（Uter Route `/api/pricing` 上游报价 × 分组折扣），只作采购成本与利润核算，**不进用户账单**；**优特价是本站对用户的售价**（批量定价规则作用在官方/渠道/当前三种基准上），是**中继计费实际扣款的唯一价格**。上游网关自己命名的 `official_price` 在 Uter 内部一律降级为渠道报价，绝不冒充官方价——这是 2026-12-02 确立、当前工作区 WIP 正在加固的产品红线。

## 1. 三个术语的准确定义

| 术语 | 本质 | 唯一权威来源 | 是否被扣款 | 前端字段名 |
| --- | --- | --- | --- | --- |
| 官方价 Official | 厂商列表价/划线基准 | 全局官方参考链：厂商官网详情页 > models.dev > LiteLLM | 否 | `Official` / `official_prices` |
| 渠道价 Channel | Uter 的采购成本/上游结算价 | Uter Route `/api/pricing` × 计费组折扣 | 否（经账单侧计价） | `UpstreamQuote` / `ChannelPrice` |
| 优特价 Uter price | 本站对用户的售价 | 批量定价规则对基准价应用倍率/折扣/加点 | 是 | `Uter` / `Uter price (1x)` |

关键口径（`.agents/context/PROJECT-CONTEXT.md`）：`官方价全局唯一，渠道价跟着渠道走`。上游任何金额（含 `official_price`、表达式系数、`model_ratio` 推导值）都是渠道报价，不得写入全局官方价字段。

## 2. 官方价生成逻辑

### 2.1 四层链路

1. **采集**（`service/vendor_official_pricing.go`）：`vendorOfficialSources`（Anthropic/OpenAI/Gemini 按模型名进官网详情页，`detailVendor` 解析器）+ `aggregatedPricingSources`（models.dev 门控后回落 LiteLLM）。每模型同时写入倍率（`model_ratio`/`completion_ratio`/`cache_ratio`）与绝对价（`official_price_*_per_1m`）。详情页条目整体替换同来源总表同名项；跨来源**整行 first-wins**，不逐维拼接。
2. **合并**（`controller/pricing.go:418 resolveOfficialPricesWithReferences` → `service/official_catalog.go:136 ResolveOfficialCatalogWithInputs`）：
   - 展示档 `OfficialDisplay`：先 `MergeOfficialCatalogSources(vendor, aggregated, preset)` 再叠加 channel/presetFallback，仅做受控维度补全（相对维度仅在两侧 `model_ratio` 基准一致时补）。
   - 权威档 `OfficialAuthoritative`：自动定价与写入身份判定禁止跨源拼维度，STALE/EXPIRED 输入被过滤。
   - 模型名匹配统一走 `OfficialCatalogReferenceCandidates`（大小写、日期后缀、`cmaas-`/`aliyun-`/`openrouter/` 前缀归一）。
3. **注入展示**（`controller/channel_pricing_display_enrich.go:64 enrichChannelPricingOfficial`）：把参考条目经 `officialTierFromReference` 映射为可展示 tier（唯一换算契约 `resolveOfficialUSD`），跳过已有真实官方 tier 的行；`officialTierIsReferenceIdentity` 判定 `RATIO_ONLY`/`HISTORICAL_SNAPSHOT` 为"参考价身份"，允许被真源覆盖。
4. **展示**（`web/src/features/pricing/lib/price.ts` + `components/model-card.tsx`）：官方价行始终划线，作为折扣角标分母。

### 2.2 当前 WIP 加固点（相对 HEAD）

`service/upstream_uterroute.go:1859` 由 `defer ensureUterRouteOfficialTiers(&view, item)` 改为 `defer func() { view.Tiers = nil }()`：Uter Route 渠道行的官方价 Tiers 被强制清空，杜绝渠道倍率长期冒充官方价，也避免官方价富化因"已有 tiers"跳过真源。该改动尚未提交。

## 3. 渠道价生成逻辑

核心文件 `service/upstream_uterroute.go`（2115 行）。

### 3.1 抓取与隔离快照

`FetchUterRouteUpstream`（:1090）GET `{BaseURL}/api/pricing`（模型清单同样以此目录为权威，禁裸 `/v1/models`），解析为 `UpstreamSnapshot`。快照存于 `options` 键 `UterRouteUpstreamSnapshot`（:25），**读取/刷新快照绝不改变任何渠道的实际计费**（:21-25）。`UterRouteOfficialReferenceCandidates`（:390）把快照绝对价转成比率形状 map 供定价页划线用。

### 3.2 官方价线推导（`uterRouteOfficialLine` :301）

优先级从高到低，每级带来源标签：
1. `billing_expr` 完整可执行计费表达式 → `DERIVED_FROM_EXPR`（最丰富，含上下文分层/媒体时长/缓存规则）
2. `model_price > 0` 按次绝对价 → `OFFICIAL_API`
3. `model_ratio`（非占位 37.5）→ `usd_per_1m = model_ratio × 2` → `DERIVED_FROM_RATIOS`
4. 历史快照 `legacy` → `HISTORICAL_SNAPSHOT`
5. 兜底：`RATIO_ONLY_NO_ABSOLUTE_PRICE` / `UNSUPPORTED_BILLING_EXPR`（fail-closed）

### 3.3 折扣因子（`UterRouteDiscountForModel` :590）

权威规则=定价卡片自动组链：`AutoGroups` 中模型启用的第一个组，取该组在 `group_group_ratio`（或 flat `group_ratio`）中的倍率。链命中但倍率非法 → fail-closed（`NO_UPSTREAM_DISCOUNT`），不得退到更低优先级组。无 AutoGroups 的旧快照走确定性兜底：多组倍率不同即判歧义（避免猜最低组误报成本/毛利），相同则取值。选中组按渠道存 `UterRouteDiscountGroupOptionKey`。

### 3.4 渠道价生成与落库（`uterRouteChannelOfficialPricing` :1841）

- 阶梯表达式：`scaleBillingExprByFactor` 逐系数缩放（字符串级 `(expr)*factor` 会漏掉 `fixed()` 分支，被计费引擎拒绝），保留每层每条件自身系数。
- flat 价：`scaleUpstreamPriceLine` 整体乘折扣。
- 结果写入渠道行三个字段：`ChannelOfficialPricing`（官方身份留空，Tiers 由全局链注入）、`ChannelPrice`（渠道价 tier）、`InternalPricing`（可计费售价，source=`uterroute-discount`）。
- **参考价门禁**（`markUterRouteReferencePriceReview` :2080）：`DERIVED_FROM_RATIOS`/`HISTORICAL_SNAPSHOT` 行始终记录来源，但仅当 option `UterRouteReferencePriceBillingAuthorized` 显式为真值才允许据此计费；未设置/false/拼写错误一律 fail-closed（2026-11-28 运营决策）。
- `NeedsReview=true` 时 `internalPricing=""`，即硬门禁禁止自动启用计费（:2061-2064）。

## 4. 优特价生成逻辑

核心文件 `service/channel_batch_pricing.go`。

### 4.1 批量定价规则（`ApplyChannelBatchPricingWithOptions` :668）

三种基准（basis）：
- `official`：全局官方参考价（`resolveBatchBasePriceWithReferences` :1855，先读行内 normalized official tier，需 `PriceKind ∈ {"",OFFICIAL_ABSOLUTE,OFFICIAL_RATIO,OFFICIAL_LIST}`；否则回落 `batchBaseFromOfficialReference` 读全局 refs）。上游渠道表达式不得充当 official 基准（`officialBillingExpressionSourceEligible` :1782）。
- `channel`：真实采购价。优先 `ChannelPriceTiers`/`ChannelPrice`；阶梯表达式场景用 `realChannelExprFactor`（:1822）= 真实渠道价 input ÷ 官方表达式 input，保留汇率/充值成本率换算（Uter.api/xxapi.ai 场景 factor≈0.1386，缺失时会把售价抬高约 6.5 倍）。无真实渠道价的 UterRoute 行保留旧 DiscountRatio 路径。
- `current`：当前售价（`resolveCurrentBatchBasePrice` :2098）。

五种模式：multiply / discount / markup / add / fixed，另有 `discount_plus`（折扣加点，basis 强制 channel + `base_price_kind=UPSTREAM_QUOTE`，factor=(折扣率+加点)/折扣率）。

### 4.2 安全约束

- 规则指纹 `ExpectedRuleHash`：预览与执行必须同一规则快照，规则变更则整批拒绝（:738-750）。
- 维度校验、多档价需复核、毛利底线 `MinMarginRate`、保护模式 strict/partial/approval。
- 结果写入 `ChannelInternalPricing`（`billing_expr` 或 flat 倍率价），这是计费消费的唯一价格对象。

## 5. 价格的消费方与消费方式

### 5.1 优特价 → 中继计费扣款（主要消费）

`relay/helper/price.go:196 ModelPriceHelper`：
1. `channelPricingIdentity`（:92）构造渠道隔离身份（channel + model + provider/region/deployment）。
2. `model.ResolveEffectiveChannelPricingFor(identity)`（`model/channel_model_pricing.go:3327`）取该渠道有效售价；无配置且渠道要求 scope pricing → 报错 fail-closed。
3. `loadChannelInternalPrices`（`model/pricing.go:940`）从渠道行 `InternalPricing` 解析倍率/表达式。`channelPricePreferred`（:1458）保证绝对价优先于表达式占位价（`inputUSD=1`），防"表达式占位价劫持"；`bestChannelPreferred` 按 channelID 确定性选代表（渠道间价格不可比）。
4. 若 `BillingExpr != ""` → `executeChannelTieredPricing` 执行阶梯表达式；否则取 `modelRatio`/`completionRatio`/`cacheRatio` 等倍率。
5. `ratio := modelRatio * groupRatioInfo.GroupRatio`（:341）→ `QuotaFromFloatStrict` 预扣 quota。注意倍率基准：1 倍= `$2/1M`（`common.QuotaPerUnit=500000`），即 `usd_per_1m = model_ratio × 2`。
6. `per_call`：`quota = modelRatio/2 × QuotaPerUnit × groupRatio`（:539）。

> 用户账单扣的是优特价；官方价、渠道价均不参与扣款。

### 5.2 渠道价 → 采购成本 / 利润 / 对账

- `service/billing_financials.go:132 purchasePriceBookFor`：把 `ChannelInternalPricing` 降为每计量单位的采购价，按 input/output/cache/image/audio/duration 逐维计算成本，缺维度标 `purchase_missing` 而非静默复用基准率。
- `service/profit_guard.go`：收入（优特价 revenue）- 成本（采购价 cost）= margin；低于 `MinMarginRate` 或采购未验证 → 拦截/观察。输入 `relayInfo.ChannelPricingPurchaseUSD`（:210）。
- `service/log_info_generate.go:104`：把 `channel_pricing_purchase_usd/verified/source` 写入日志 other 字段。
- `service/upstream_monitor_*`：full_chain 对账，Uter.api/Uter Route 走 ratio 路径 `round((P + CR×cacheRatio + CW×ccRatio + C×completionRatio) × modelRatio × groupRatio)`，契约在 `PriceContract`；四级链需 `*_VERIFIED`/`*_RECONCILED` 才算通过。

### 5.3 官方价 → 定价展示 / 角标

- `service/pricing_comparison_engine.go:296 CompareFromPricingViewWithEvidence`：官方价为分母、优特价为分子算逐维 `ratio = 优特价/官方价`，生成倍率/折扣角标。证据门控 `resolvedComparisonState`（:89）：官方分母来自 catalog 且 VERIFIED/CURRENT 才允许发布，fail-closed。
- `web/src/features/pricing/lib/channel-view.ts`：`applyChannelPrice` 把渠道行售价套到卡片，`officialEntry` 用全局官方价填充划线基准；`applyChannelOfficialBasis` 校验 `comparisonOfficialVerified` 后才绑定渠道行官方 tier。
- `web/src/features/pricing/components/model-card.tsx:515`：卡片两行展示——"优特/Uter" 为售价，"Official" 为划线官方价，附 `-N%` 折扣角标。
- 前端"1x 基准价"语义：详情弹窗 2026-12-06 已将 `Official price (1x)` 改为 `Uter price (1x)`（优特价基准=`model_ratio×2×1`），避免与厂商官网价混淆。

## 6. 三类价格的关系汇总

| 维度 | 官方价 | 渠道价 | 优特价 |
| --- | --- | --- | --- |
| 生成入口 | `vendor_official_pricing` + `ResolveOfficialCatalogWithInputs` | `FetchUterRouteUpstream` → `uterRouteChannelOfficialPricing` | `ApplyChannelBatchPricing` |
| 来源 | 厂商官网/models.dev/LiteLLM | 上游 `/api/pricing` × 组折扣 | 上述基准 × 定价规则 |
| 存储 | `official_prices` / option 快照 | `channel_model_pricing.ChannelPrice` | `channel_model_pricing.InternalPricing` |
| 消费方 | 定价页角标、划线价 | 采购成本、利润守卫、供应商对账 | 中继计费、用户账单、定价卡片 |
| 是否扣用户 quota | 否 | 否 | 是 |
| 隔离规则 | 全局唯一，跨渠道一致 | 每渠道独立，不可比 | 每渠道独立 |

## 7. 风险与注意事项

1. **官方价/官网价口径混淆**：详情弹窗已修为 `Uter price (1x)`；卡片 `Official` 行仍是厂商官网价。二者语义不同，勿合并。
2. **倍率基准固定 2 倍**：`usd_per_1m = model_ratio × 2` 仅在 `QuotaPerUnit=500000` 成立；批量定价 ratio 推导已改用 `model_ratio × 1e6 / QuotaPerUnit` 防止部署差异。
3. **表达式占位价劫持**：切勿让 `tiered_expr(inputUSD=1)` 行在选价时胜过绝对价行；`channelPricePreferred` 与 `bestChannelPreferred` 是守卫。
4. **UterRoute 官方价清空 WIP 未提交**：当前工作区 `defer func(){ view.Tiers=nil }()` 属并发会话改动，本梳理基于工作区现状；合并/提交前需确认其测试覆盖（`service/pricing_comparison_badge_contract_test.go` 等）。
5. **参考价计费授权默认关闭**：`UterRouteReferencePriceBillingAuthorized` 需显式真值，拼写错误一律 fail-closed。

## 8. 证据（源码定位）

| 主题 | 文件:行 |
| --- | --- |
| 快照隔离声明 | `service/upstream_uterroute.go:21-25` |
| 官方价线优先级 | `service/upstream_uterroute.go:301-364` |
| 官方价参考 map | `service/upstream_uterroute.go:387-430` |
| 折扣组解析 | `service/upstream_uterroute.go:590-638,646-686` |
| 渠道价生成 | `service/upstream_uterroute.go:1841-2071` |
| 参考价门禁 | `service/upstream_uterroute.go:2076-2091` |
| 官方价全局唯一 WIP | `service/upstream_uterroute.go:1853-1859` |
| 官方价合并链 | `controller/pricing.go:418-458` / `service/official_catalog.go:136-299` |
| 官方价展示注入 | `controller/channel_pricing_display_enrich.go:64-191` |
| 批量定价规则 | `service/channel_batch_pricing.go:655-750,1773-2011` |
| 真实渠道价因子 | `service/channel_batch_pricing.go:1822-1853` |
| 计费入口 | `relay/helper/price.go:196-395` |
| 选价优先级 | `model/pricing.go:940-1183,1453-1470` |
| 有效售价解析 | `model/channel_model_pricing.go:3327` |
| 采购成本 | `service/billing_financials.go:132-332` |
| 利润守卫 | `service/profit_guard.go:84-156,202-230` |
| 比较角标 | `service/pricing_comparison_engine.go:89-131,296-460` |
| 前端卡片 | `web/src/features/pricing/components/model-card.tsx:512-545` |
