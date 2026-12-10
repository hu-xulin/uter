# 优特-Router 价格名字与规则重定义（2026-12-09）

> 权威来源：用户 2026-12-09 提供的规则截图及后续逐条纠正，上游 `Dreamrouter.ai`。
> 本文取代 2026-12-07 Uter-Router 六价方案（该独立文档已删除，其隔离硬约束已并入下条与 `FOUR-CHANNEL-CODE-SPLIT-PLAN-20261207.md`）中针对优特-Router 的六价命名与规则；
> 其他渠道（Uter.api 64 / Uter-Claude 66 / Uter-GPT 67 / 百炼 / 通用网关）保持现状不变。

## 1. 适用范围

仅 `provider == "uterroute"`（渠道类型 65，界面名 Uter-Router / 优特-Router）。
优特-Router 不再使用原六价名字；改名、规则与卡片展示变更都必须以 `provider == "uterroute"` 精确门控，
并有对照测试锁死其他渠道行为不变。

## 2. 新六价定义（权威）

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

| # | 名称 | 定义 | 字段 |
|---|---|---|---|
| ① | 官网原价 | 从大模型官网直接获取的官方价，仅展示 | `official.Tiers` |
| ② | 渠道原价 | `billing_expr` 首档表达式系数原值，`factor=1`，不含 `group_ratio`、充值成本率、汇率 | `CardOriginalPrice` / `CardOriginalTiers` |
| ③ | 优特原价 | 等于②，不计算充值成本率与汇率 | `ChannelOriginalPrice` |
| ④ | 渠道售价 | `② × group_ratio ÷ USD汇率`，只做纯汇率换算 | `ChannelPrice` / `ChannelPriceTiers` |
| ⑤ | 优特进价 | `④ × 充值成本率` | `PurchasePricing` |
| ⑥ | 优特售价 | 定价规则产物，中继扣款唯一价格 | `InternalPricing` |

### 7.2 Router 专属实现边界

- ④上游先产出 credit dollars 面值；`UterRouteChannelPricingRecordsWithMapping` 中单独乘纯汇率因子转为真实美元。
- ⑤由 `uterRoutePurchasePricing` 基于④生成，等价于「新④ × 充值成本率」。
- ⑥ `internalPricing` 保持原 credit dollars 语义，不改 relay 扣款路径。
- 创建渠道预览仍为五价布局（①官网原价、②渠道原价、③优特原价、④渠道售价、⑤优特进价），但名称与三品牌统一；⑥不进入预览表。
- 定价卡维度可见性仍按⑥优特售价是否有可显示数值判定；该规则不受本次改名影响。

### 7.3 前端与语言

- `web/src/features/channel-settings/lib/router-price-labels.ts` 三品牌共用 `SIX_PRICE_KEYS`；`usesRouterPriceNames` 只保留 Router 五价布局语义。
- `web/src/features/channel-settings/components/channel-model-pricing-section.tsx` 中所有六价品牌渠道统一使用新 key，legacy 渠道仍保留旧标签。
- 七语言统一为：官网原价 / 渠道原价 / 优特原价 / 渠道售价 / 优特进价 / 优特售价；Router 专属旧名不再出现。
