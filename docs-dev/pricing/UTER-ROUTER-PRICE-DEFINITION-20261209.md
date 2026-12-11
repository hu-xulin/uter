# 优特-Router 价格名字与规则重定义（2026-12-09）

> 权威来源：用户 2026-12-09 提供的规则截图及后续逐条纠正，上游 `Dreamrouter.ai`。
> 本文取代 2026-12-07 Uter-Router 六价方案（该独立文档已删除，其隔离硬约束已并入下条与 `FOUR-CHANNEL-CODE-SPLIT-PLAN-20261207.md`）中针对优特-Router 的六价命名与规则；
> 其他渠道（Uter.api 64 / Uter-Claude 66 / Uter-GPT 67 / 百炼 / 通用网关）保持现状不变。

## 1. 适用范围

仅 `provider == "uterroute"`（渠道类型 65，界面名 Uter-Router / 优特-Router）。
优特-Router 不再使用原六价名字；改名、规则与卡片展示变更都必须以 `provider == "uterroute"` 精确门控，
并有对照测试锁死其他渠道行为不变。

## 2–6. 已删除：历史命名稿（2026-12-11 用户裁决）

> 原有 §2–§6 的六价命名与规则表述已作废并从本文删除，不再作为实现、沟通或核验依据。
> 唯一标准术语与优特-Router 专属计算规则见本文 §7；其他渠道各有自己的一套价格计算逻辑，禁止套用。

---

## 7. 2026-12-11 现行唯一口径（仅优特-Router）

> 用户 2026-12-11 最终裁决：本文的六价术语与计算规则**只适用于优特-Router**（`provider == "uterroute"`，渠道类型 1002）。其他渠道各有自己的一套价格计算逻辑，禁止套用本文规则。此前任何跨渠道统一表述均作废。

### 7.1 优特-Router 六价唯一标准术语

> **2026-12-11 用户裁决修正（覆盖本文早期 §2/§5 中关于 ④ 除汇率的表述）**：
> 每个渠道的价格定义不同，禁止共用一套换算公式。Dreamrouter 上游本身就是**真实美元**
> 标价（`billing_expr` 首档 $10/$50 即真实美元），不是 Uter-API/xxapi 的 credit dollars
> 面值。因此 Uter-Router 的 ④⑥ **不再除 USD 汇率**；⑤ 按用户最新裁决仍保留
> 「充值成本率 ÷ USD汇率」的采购成本换算。此前误套「credit dollars ÷
> 汇率」把 claude-fable-5 的 ④ 从 $6 缩成 $0.89686、再经 discount_plus 反算得 ⑥=$1.046，
> 导致 relay 每笔少收约 6.69 倍。回归测试 `service/uterroute_no_fx_regression_test.go`
> 锁定下列六价契约。

| # | 名称 | 定义（2026-12-11 权威） | 字段 |
|---|---|---|---|
| ① | 官网原价 | 从大模型官网直接获取的官方价，仅展示；网关金额不得占用该字段 | `official.Tiers`（全局参考链） |
| ② | 渠道原价 | 上游 Dreamrouter 基础价格 = `billing_expr` 首档系数原值，不含 `group_ratio`、成本率、汇率 | `CardOriginalPrice` |
| ③ | 优特原价 | 等于②，恒等复制，不计算充值成本率与汇率 | `ChannelOriginalPrice` |
| ④ | 渠道售价 | `② × group_ratio`，**真实美元，不除汇率** | `ChannelPrice` / `ChannelPriceTiers` |
| ⑤ | 优特进价 | `④ × 充值成本率 ÷ USD汇率`，⑤ 保留汇率换算 | `PurchasePricing` |
| ⑥ | 优特售价 | 基于定价规则计算（discount_plus 等），真实美元，中继扣款唯一价格 | `InternalPricing` |

### 7.2 Router 专属实现边界

- ④由 `UterRouteChannelPricingRecordsWithMapping` 直接产出真实美元（`②×group_ratio`），
  不经过任何汇率换算；`upstream_uterroute.go` 已移除原「channel sale FX」除法段。
- ⑤由 `uterRoutePurchasePricing` 基于④生成，factor 是 `currentUterAPICreditChannelFactorForProvider("uterroute")`
  解析出的**充值成本率 ÷ USD汇率**；④不除汇率与⑤保留汇率换算是两条独立规则。
- ⑥ `internalPricing` 由上游 `billing_expr` 乘分组折扣生成，保持上游真实美元语义，relay 直接按此扣款。
- 价格预览（创建与编辑共用）按用户 2026-12-11 最终口径展示六列：①官网原价（单独从大模型官网获取）、②渠道原价、③优特原价、④渠道售价、⑤优特进价、折扣比例（④÷②×10）；⑥不进入预览表，但仍由 `internal_pricing` 承载定价规则与计费契约。2026-12-11 根因修复后，`needs_review` 行在生成器、落库与启动闸三层均保留⑥，自动计费唯一由 `pricing_status` 经 `ChannelPricingBillableReason` 阻断；`gemini-3.1-flash-lite` 的 `upstream_group:gemini-uc` 分组行由 `TestUterRouteGemini31FlashLiteReviewGroupKeepsSaleContract` 锁定。
- 定价卡维度可见性仍按⑥优特售价是否有可显示数值判定；该规则不受本次改名影响。

### 7.3 前端与语言

- 本文只约束优特-Router（`provider == "uterroute"`）的命名、展示与计算；其他渠道保持各自口径，不随本文改动。
- 优特-Router 六列预览布局语义：五类价格 + 折扣比例，不展示优特售价。
- 优特-Router 的唯一标准术语：官网原价 / 渠道原价 / 优特原价 / 渠道售价 / 优特进价 / 优特售价；此前任何旧命名不再引用。

### 7.4 多分组价格行身份（2026-12-11 授权实施）

上游 Dreamrouter 对同一模型公布多组 `enable_groups`，各组 `group_ratio` / `group_group_ratio[level]` 不同，真实结算组只有请求到达时才能确定。因此 Uter-Router 必须**全量镜像每个可结算分组**，不是只取默认自动组、也不是取最便宜的一组。

| 项 | 权威契约 |
|---|---|
| 可落库分组 | `service/upstream_uterroute.go#billableUterRouteGroups`：模型 `enable_groups` 中在当前用户等级表或基础表拥有有效 ratio 的组；无有效 ratio 的组（如 `claude_or`）不作为可结算行落库 |
| 生成入口 | `UterRouteChannelPricingRecordsForAllGroupsWithMapping`；创建预览、定时同步、回填统一使用，旧单组构造器只留兼容测试 |
| 价格行身份 | 复用 `model.ChannelOfficialPricingRecord.ConditionKey`，值为 `upstream_group:<真实组名>`；不新增数据库列，SQLite/MySQL/PostgreSQL 共用同一唯一键与缓存键 |
| 同组多行 | 同一模型同一分组只允许一条可计费行；出现多条时选价返回 `identity_ambiguous`，禁止猜价 |
| relay 选组 | `service.UterRouteSettlementUpstreamGroup` 用权威快照、模型映射与自动分组链解析本次请求的真实上游组；成功写入精确 `ConditionKey`，失败写入 `upstream_group:UNRESOLVED` 哨兵，选价失败关闭 |
| 空组历史行 | 空 `ConditionKey` 仅表示同步前遗留的无分组行；一旦该模型已有分组行，请求未声明可证明的组时不得回退历史行 |
| 后台编辑 | `GET /api/channel/:id/model_pricing` 暴露 `condition_key` / `upstream_group`；人工编辑与导入必须原样回传，否则会写到同模型默认行 |
| 批量定价 | `BatchPricingItem` 与前端版本键都纳入 `condition_key`；预览一组一版本，Apply 按完整身份校验，禁止多组共用一条版本 |
| 审计与复核 | 价格历史、回滚、复核 pending 去重与审批前版本校验全部纳入 `ConditionKey`；分组行遇到无精确组的复核一律拒绝 |
| 前端展示 | 定价明细按完整身份展开；同模型多组分别显示组标识，编辑保存回传该组身份；重定向别名预览保留全部组行 |

回归锁：`model/channel_pricing_upstream_group_test.go`、`service/uterroute_no_fx_regression_test.go`、`service/price_update_run_paths_test.go`、`controller/channel_model_pricing_view_test.go`、`service/channel_batch_pricing_test.go`、`service/channel_pricing_review_test.go` 及前端 `web/src/features/channel-settings/lib/__tests__/pricing-row-identity.test.ts`。存量价格行只通过正规同步入口重建，禁止直接改生产数据库或批量订正运营手填价格。
