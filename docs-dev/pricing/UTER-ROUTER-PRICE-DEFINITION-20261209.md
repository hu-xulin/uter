# 优特-Router 价格名字与规则重定义（2026-12-09）

> 权威来源：用户 2026-12-09 提供的规则截图及后续逐条纠正，上游 `Dreamrouter.ai`。
> 本文取代 2026-12-07 Uter-Router 六价方案（该独立文档已删除，其隔离硬约束已并入下条与 `FOUR-CHANNEL-CODE-SPLIT-PLAN-20261207.md`）中针对优特-Router 的六价命名与规则；
> 其他渠道（Uter.api 64 / Uter-Claude 66 / Uter-GPT 67 / 百炼 / 通用网关）保持现状不变。

## 1. 适用范围

仅 `provider == "uterroute"`（渠道类型 65，界面名 Uter-Router / 优特-Router）。
优特-Router 不再使用原六价名字；改名、规则与卡片展示变更都必须以 `provider == "uterroute"` 精确门控，
并有对照测试锁死其他渠道行为不变。

## 2. 新六价定义（历史命名稿）

> ⚠️ 本节为历史命名稿，④⑤ 的旧名称/旧表述不得再作为实现依据。
> 现行权威定义以本文 **§7（2026-12-11 修正）** 为准：Dreamrouter 上游即真实美元，④⑥ 不除汇率，⑤ 保留 `充值成本率 ÷ USD汇率`。

| # | 新名字 | 精确规则（截图原文） | 计算式 | 当前代码字段 |
|---|---|---|---|---|
| ① | **官网官方价** | 大模型官网获取 | 厂商官网 / models.dev | `official.Tiers` |
| ② | **Router官方价** | 镜像上游，billing_expr 首档，表达式第一个 tier 的系数 | 首档系数原值 | `CardOriginalPrice` |
| ③ | **Dreamrouter目录价** | 镜像上游，billing_expr 首档，表达式第一个 tier 的系数 | 首档系数原值（数值 = ②） | 新增（可与 ② 同源） |
| ④ | **Dreamrouter销售价** | 镜像上游，Dreamrouter目录价 × group_ratio | 首档 × group_ratio（不含 FX） | `ChannelPrice` |
| ⑤ | **Router采购价** | Dreamrouter销售价 × 充值成本率 ÷ 汇率 | 首档 × group_ratio × 成本率÷汇率 | 采购价字段 |
| ⑥ | **Router销售价** | 基于定价规则计算 | 定价规则产物（discount_plus 等） | `InternalPricing` |

字段身份（basis）不因改名改变；本轮只替换渠道配置面板中的显示名字，不修改计算、落库或计费语义。

### 2.1 关键语义

1. **②与③数值相同但语义不同**：② Router官方价是我方参考基准；③ Dreamrouter目录价是上游平台自己的目录价。
   两者都取 billing_expr 首档系数原值，但归属不同，不可互相覆盖。
2. **④与⑤必须拉开差距**：④ Dreamrouter销售价是上游视角售价，不含我方 FX；⑤ Router采购价含充值成本率÷汇率因子。
3. **⑥ Router销售价不变**：仍是 pricing rule（discount_plus: (group+0.1)×首档）产物，是最终计费价。
4. **④的数值口径调整属于后续规则实施**：本轮未改后端计算与落库，故当前代码字段仅表示字段身份，不代表数值已按新规则重写。

## 3. 定价页卡片展示规则（截图原文）

> **Router销售价中没有的价格维度，该字段直接不展示。**

- 判定只看 ⑥ Router销售价（卡片的优特价行）是否有可显示数值；
- 某个维度 Router销售价缺失（如模型没有缓存写）→ 整列不渲染，包括对应的原价行；
- 不再使用当前「优特价与官方价都没有才隐藏」的双侧判定。

本轮落地范围仅限渠道配置面板；定价页卡片文件 `web/src/features/pricing/components/model-card.tsx`
存在其他并发会话改动，卡片维度过滤本轮不改，规则定义在此保留待后续单独授权实施。

## 4. 与其他渠道的隔离

| 渠道 | 价格命名 | 卡片维度规则 | 本轮是否改动 |
|---|---|---|---|
| 优特-Router (65) | 本文新六价 | 只展示获取到的维度（待实施） | 命名已改 |
| Uter.api (64) | 原有命名 | 双侧判定 | 不变 |
| Uter-Claude (66) | 原有命名 | 双侧判定 | 不变 |
| Uter-GPT (67) | 原有命名 | 双侧判定 | 不变 |
| 其他渠道 | 原有口径 | 双侧判定 | 不变 |

## 5. 本轮落地清单

### 5.1 后端

本轮不改后端计算、字段值或落库逻辑。

以下规则仅作为后续实施定义，当前不执行：

- `service/uterapi_credit_exchange_rate.go::applyUterAPICreditFXToRecordWithChannelFactor`
  对 `provider=="uterroute"`：④ `ChannelPrice` 只乘 group_ratio，⑤ 采购价保持乘 `channelFactor`；
- `service/upstream_uterroute.go`：新增 ③ Dreamrouter目录价（同源首档），
  ② Router官方价保持 `setBrandedCardOriginalPrice`；
- 所有写路径保留 fail-closed；非法汇率/成本率仍拒绝转换。

### 5.2 前端渠道配置面板命名

- `web/src/i18n/locales/{en,zh,zh-TW,fr,ru,ja,vi}.json` 新增 5 个 key：
  `Router official price`、`Dreamrouter catalogue price`、`Dreamrouter sale price`、
  `Router purchase price`、`Router sale price`；中文值严格按用户定义为
  「Router官方价 / Dreamrouter目录价 / Dreamrouter销售价 / Router采购价 / Router销售价」。
- `web/src/features/channels/lib/router-price-labels.ts`：集中式命名函数，
  仅当渠道类型为 65 时返回新 key，其他渠道返回原有 key；只换显示名，不参与计算或落库。
- 应用点：
  - `web/src/features/channels/components/channel-pricing-panel.tsx`：基准下拉与表单标签；
  - `web/src/features/channels/components/fetched-price-preview.tsx`：六价预览表头；
  - `web/src/features/channels/components/drawers/channel-mutate-drawer.tsx`：确认页基准标签；
  - `web/src/features/channels/components/channel-model-pricing-section.tsx`：模型价格区标签；
  - `web/src/features/channels/components/uterapi-price-preview.tsx`：预览表调用透传渠道类型。

### 5.3 回归测试

- `web/src/features/channels/components/__tests__/fetched-price-preview.test.tsx`：
  `test.each` 覆盖优特-Router 65 与 Uter-Claude 66，按渠道类型分别断言新名/原有名；
  新增 Router 六价表正反命名守卫，确认优特-Router 页面不再出现原有四个价格名。
- 其他渠道命名与使用原有名字的相关测试保持原有断言，确认未被改名影响。

## 6. 授权边界

- 优特-Router 不再使用原六价名字；本轮只替换为新名字，不保留旧名映射展示。
- 历史已落库价格行不批量订正（遵循「运营手填数据禁自动替换，同步只给新建记录初始值」）；
  新规则只作用于新同步 / 新保存记录。
- 最终计费价 ⑥ Router销售价的定价规则（discount_plus）不改，避免影响既有扣费。
- 本轮不修改数值计算、卡片维度过滤或落库逻辑；涉及价格数值与定价页核心文件的变更须另行授权。

---

## 7. 2026-12-10 最终口径（覆盖本文 §2–§6）

> 用户 2026-12-10 裁决：`uterclaude` / `utergpt` / `uterroute` 三品牌统一改名与计算，本文 §2 的 Router 专属六价名称与 §5 的「只改名不改数值」边界作废。现行真值以本节为准。

### 7.1 统一六价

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

- `web/src/features/channel-settings/lib/router-price-labels.ts` 三品牌共用 `SIX_PRICE_KEYS`；`usesRouterPriceNames` 只保留 Router 六列预览布局语义（五类价格 + 折扣比例，不展示⑥）。
- `web/src/features/channel-settings/components/channel-model-pricing-section.tsx` 中所有六价品牌渠道统一使用新 key，legacy 渠道仍保留旧标签。
- 七语言统一为：官网原价 / 渠道原价 / 优特原价 / 渠道售价 / 优特进价 / 优特售价；Router 专属旧名不再出现。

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
