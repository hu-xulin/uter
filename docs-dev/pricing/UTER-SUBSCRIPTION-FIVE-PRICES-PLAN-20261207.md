# Uter-Claude / Uter-GPT 六价体系改造方案（最终口径版 v5 · 镜像上游）

- 日期：2026-12-07
- 性质：**方案已按用户决策收敛，供确认后实施**。本轮不改任何业务代码、不提交、不推送、不写库、不创建渠道。
- 需求来源：用户 2026-12-07 13:30 给出五价决策，13:58 新增「卡片原价」并重命名价格体系，14:05 确认 Q6/Q8 并调研卡片原价获取，14:08 明确**最高原则：上游有哪些价格信息，我们就需要有哪些；上游怎么算，我们就怎么算**；14:15 进一步用截图纠正②卡片原价为 `billing_expr` 首档系数原值、不含 `group_ratio`。本方案据此升级为 v5（镜像上游最终口径版）。
- 蓝本：2026-12-07 Uter-Router 六价方案（该独立文档已删除，其权威结论已并入本文 §0–§2 与文末证据表；Uter-Router 现行口径见 `UTER-ROUTER-PRICE-DEFINITION-20261209.md`）。
- 权威依据：`AGENTS.md`、`.agents/context/PROJECT-CONTEXT.md`、源码实测与线上 API 实测（见文末证据表）。

> **2026-12-10 最终口径覆盖说明**：本文 §0–§11 保留为历史推演与证据链；用户已在 2026-12-10 重新裁决六价名称、字段身份与计算链，并授权三品牌统一实施。**现行真值以 §12 为准**，旧章节中的「卡片原价 / 采购价 / 优特价」「③=②×成本率÷汇率」「④含充值成本率」等描述均已作废，不得再作为实现或验收依据。

---

## 0. 最高原则（14:08 用户明确）

> **上游有哪些价格信息，我们就需要有哪些；上游是怎么计算的，我们也采用同样的计算逻辑。**

这条原则是本方案的裁决标准，覆盖以下具体落实：
1. **不发明上游没有的价格字段**：官网原价是唯一例外（来自厂商官网，非上游），仅展示。
2. **不抓网页、不手工录入**：截图的卡片原价已证实就是 `/api/pricing` 的 `billing_expr` 首档系数原值；上游网页另展示的金额才是「系数 × group_ratio」，不能混入②（§5.1）。
3. **原样保留上游全部价格维度**：`p / c / cr / cc / cc1h / image / audio / thinking / multi` 等表达式里的所有维度，一个不丢。
4. **换算逻辑与上游一致**：分组倍率 `group_ratio` 的用法与上游网页完全同构；充值成本率与汇率是 Uter 侧的记账口径，与上游价格信息分层存放，不混写。

## 0.1 用户决策（已锁定）

| 编号 | 决策点 | 用户拍板 | 落实 |
|---|---|---|---|
| 1 | 新增卡片原价 + 价格重命名 | 六价：官网原价 / 卡片原价 / 渠道原价 / 渠道售价 / 采购价 / 优特价 | 见 §2 |
| 2 | Q2 provider 身份 | **新增 `uterclaude` / `utergpt`** | 写侧落库、读侧 `ChannelPricingIdentityForRequest` 均按新 provider |
| 3 | Q3 存量渠道 | **现有 7 个 Uter.api 渠道（1442~1448）保持不变** | 不动存量、不做数据迁移；新类型只用于新建 |
| 4 | Q4 充值成本率 | **渠道管理里新增 Uter-Claude 和 Uter-GPT 两个槽位** | 两个独立成本率配置，不改现有 Uter-API/Uter-Router 值 |
| 5 | Q5 配置价格基准 | **渠道原价在基准下拉新增一个选项** | 前端「价格基准」与「基准价格类型」各新增对应项 |
| 6 | D1 渠道形态 | 新建两个类型独立品牌 | 类型 `66=Uter-Claude`、`67=Uter-GPT` |
| 7 | D3 优特价公式 | 支持多种定价方式 | 6 种模式全保留，由渠道配置决定 |
| 8 | D5 渠道原价落库 | 独立字段，反算仅历史兜底 | 新增 `CardOriginalPrice` + `ChannelOriginalPrice` |
| 9 | Q6（14:05） | ④上游侧计费价、⑥Uter 侧扣款价，**本来就不同** | ④=`ChannelPrice`、⑥=`InternalPricing`，两套独立口径 |
| 10 | Q8（14:05） | 定价卡片折扣角标分母用**②卡片原价** | 角标算法改为 ⑥优特价 / ②卡片原价 |
| 11 | 卡片原价获取（14:05） | 调研「能否获取上游网页显示的数据」 | **已解决**：无需抓网页，从 `/api/pricing` 的 `billing_expr` 系数推导，见 §5.1 |
| 12 | Q7（14:24） | Uter-Claude / Uter-GPT 两个新成本率槽位默认值均为 `1.0304` | 写侧默认值、读侧 getter、前端表单默认值与测试统一按此值 |

---

## 1. 上游价格信息完整清单（镜像对象）

实测来源：线上 `https://xxapi.ai/api/pricing` + 本地快照 `service/testdata/xxapi-pricing-snapshot-20261125.json`（49 条）。

### 1.1 API 返回的字段（我们全部需要）

| 层级 | 字段 | 含义 | 下游用途 |
|---|---|---|---|
| 顶层 | `group_ratio` | 14 个计费分组的倍率映射 | ④渠道售价的倍率来源；②卡片原价不包含该倍率 |
| 顶层 | `group_display` | 分组中文名（如「Claude Code · 经济（不稳定）」） | 创建向导分组下拉显示 |
| 顶层 | `usable_group` / `auto_groups` | 可用分组 / 自动分组 | 分组授权判定 |
| 顶层 | `vendors` | 供应商清单 | 模型归类 |
| 顶层 | `pricing_version` | 目录版本 | 同步指纹 / 版本 CAS |
| 行级 | `model_name` | 模型名 | 主键 |
| 行级 | `billing_expr` | **分档计费表达式**（49/49 条都有，`tiered_expr`） | **真正的价格来源**：②卡片原价从这里取系数 |
| 行级 | `billing_mode` | 计费模式 | 表达式执行 |
| 行级 | `model_ratio` / `completion_ratio` | 倍率（本快照为占位 37.5/1） | 审计保留，不作为价格来源 |
| 行级 | `model_price` | 按次绝对价（1 条 >0） | 按次模型的价格来源 |
| 行级 | `enable_groups` | 该模型授权的分组 | 分组授权边界（已选模型必须有价） |
| 行级 | `quota_type` | 0=按量 / 1=按次 | 计费模式判定 |
| 行级 | `supported_endpoint_types` | 支持的协议 | 能力路由 |
| 行级 | `vendor_id` / `owner_by` | 供应商 / 归属 | 归类审计 |

**表达式中的价格维度**（`billing_expr` 里的变量名，需全部保留）：
`p` 输入、`c` 输出、`cr` 缓存读取、`cc` 缓存创建、`cc1h` 1 小时缓存创建、`image` 图像、`audio` 音频、`thinking` 思考、`multi` 多模态等。

### 1.2 上游没有的信息（不要伪造）

- **无** `official_price` / `official_ratio` / `list_price` 字段（线上与快照均已核实）。
- 截图红框中的②卡片原价 = `billing_expr` 首档表达式系数原值，不是 API 里的独立字段，也不含 `group_ratio`。
- 上游网页上另展示的金额 = 表达式系数 × `group_ratio`，这是网页显示口径，不是②卡片原价；该差异由用户 14:15 截图明确纠正。
- 因此「官网原价」只能是厂商官网链的产物，不是上游提供的；仅用于展示对比。

---

## 2. 六价定义（用户 13:58 命名，14:15 纠正，最终口径）

以 `claude-sonnet-5-5` 为例：表达式 `tier("standard", p*2 + cr*0.2 + cc*2.5 + cc1h*4 + c*10)`，
Claude-kiro 分组倍率 0.9，充值成本率 1.0304，USD 汇率 6.68。

| # | 价格 | 定义（用户原话） | 来源 | 计算 | 存储 | 用途 |
|---|---|---|---|---|---|---|
| ① | **官网原价** | 从官网获取的真正官方价 | 厂商官网 / models.dev / LiteLLM | 官网标价；倍率推导时 `model_ratio×2` | `Tiers` | **仅展示**，不参与门控、不下发卡片 |
| ② | **卡片原价** | 展示在定价页卡片中原价处；**上游渠道官方价，未转换的美元价格** | `billing_expr` 首档**表达式系数原值** | `p/c/cr = 2 / 10 / 0.2`（**不含分组倍率**，用户 14:15 明确） | 新增 `CardOriginalPrice` | 定价页卡片「原价」行展示；折扣角标分母 |
| ③ | **渠道原价** | 按充值成本率换算后的价格 | 由②换算 | `② × 充值成本率 ÷ USD汇率` | 新增 `ChannelOriginalPrice` | 配置价格基准（新增选项） |
| ④ | **渠道售价** | 渠道真实对外的售价，计费的价格 | 现有 `ChannelPrice` 链路 | `② × group_ratio × 充值成本率 ÷ USD汇率`（对拍实测，见 §5.1） | `ChannelPrice` / `ChannelPriceTiers` | 采购价默认来源；计费基准 |
| ⑤ | **采购价** | 默认=渠道售价，运营可配 | 复制④ | 运营可覆盖 | `PurchasePricing` | 成本核算、利润守卫 |
| ⑥ | **优特价** | Uter 平台对外销售价 | 配置规则 | 支持多种模式（§4） | `InternalPricing` | 中继计费唯一扣款价格 |

**换算链（对拍验证，2026-12-07 14:14）**：
```
① 官网原价 ──（仅展示对比②，不参与计算）──┐
② 卡片原价 = 表达式系数原值（2 / 10 / 0.2），不含 group_ratio
③ 渠道原价 = ② × 充值成本率 ÷ USD汇率
④ 渠道售价 = ② × group_ratio × 充值成本率 ÷ USD汇率   ← 现有 ChannelPrice 已是此值
⑤ 采购价   = ④（默认，运营可配）
⑥ 优特价   = ③ 或 ④ × 定价规则（多模式）
```

**端到端对拍实测**（真实预览链路 `PreviewUterAPIPriceCatalogWithBaseURL` + 截图三模型，Claude-kiro 0.9、成本率 1.0304、汇率 6.68）：

| 模型 | ②卡片原价 (p/c/cr) | ④渠道售价实测 (input/output/cache) | 公式校验 |
|---|---|---|---|
| claude-sonnet-5-5 | 2 / 10 / 0.2 | 0.27765 / 1.38826 / 0.02777 | `2×0.9×1.0304÷6.68 = 0.27765` ✓ |
| claude-opus-5-5 | 4 / 20 / 0.2 | 0.55531 / 2.77653 / 0.02777 | `4×0.9×1.0304÷6.68 = 0.55531` ✓ |
| claude-haiku-5-5 | 0.1 / 0.5 / 0.01 | 0.01388 / 0.06941 / 0.00139 | `0.1×0.9×1.0304÷6.68 = 0.01388` ✓ |

**结论**：现有 `ChannelPrice` 已经是「系数 × 分组倍率 × 成本率 ÷ 汇率」，即④渠道售价，**无需改动④的计算逻辑，也不存在重复乘倍率**。只需新增②卡片原价（存系数原值）与③渠道原价字段。

**关键隔离**：
- ①官网原价与②卡片原价来源不同、金额可能不同，**不一致只展示提示，不阻塞发布**。
- ②是表达式系数原值（未乘分组倍率、未换算）；③是换算后的真实美元价。二者不可混用，界面必须标注口径。
- ④渠道售价是「渠道真实对外售价/计费价格」；⑥优特价是「Uter 对外售价/实际扣款价格」。二者语义关系已由用户 14:05 确认：本就不同（见 §0.1 决策 9）。

---

## 3. 两个新渠道类型（66 / 67）

| 类型号 | 品牌名 | 用途 | 上游分组族 | 对应现有渠道（保持不变） |
|---|---|---|---|---|
| **66** | Uter-Claude | 专门创建现有 Uter.api 的 Claude 渠道 | Claude-* | 1442 Claude-Basic、1443 Claude-Pro、1444 Claude-Max、1445 Claude-Ultra |
| **67** | Uter-GPT | 专门创建现有 Uter.api 的 Codex 渠道 | Codex-* | 1446 GPT-Pro、1447 GPT-Max、1448 GPT-Ultra |

- 传输层复用 `APITypeUter`（`constant/api_type.go:51-60`），relay adaptor 零改动。
- 定价层参数化复用 Uter.api 引擎，`isUterAPIPricingChannel` 归类扩展，provider 写侧落 `uterclaude`/`utergpt`。
- provider 身份写读一致：`ChannelPricingIdentityForRequest(66/67)` 返回对应 provider。
- **存量 7 个 Uter.api 渠道完全不动**：不改类型、不改 provider、不改成本率、不改价格行。

---

## 4. ⑥优特价：支持多种定价方式

引擎现有 6 种模式全部保留（`service/channel_batch_pricing.go`）：

| 模式 | 公式 |
|---|---|
| `multiply` | `base × value` |
| `discount` | `base × value` |
| `markup` | `base × (1 + value)` |
| `add` | `base + value` |
| `fixed` | `value` |
| `discount_plus` | `base + original × points` |

- 基准可选③渠道原价或④渠道售价，由「价格基准」下拉决定。
- `base_price_kind` 显式声明，缺失 fail-closed；规则指纹 `ExpectedRuleHash` 与毛利底线 `MinMarginRate` 保持不变。
- **禁止照搬 UterRoute 的 `discount_plus` 折扣方向**（`batchUterRouteChannelOriginalBase` 仅对 `provider=uterroute` 生效）。

---

## 5. 数据来源与 fail-closed

### 5.1 卡片原价获取方式：已解决，无需抓取网页（14:05 调研 + 14:15 用户纠正）

**实测事实**：线上 `https://xxapi.ai/api/pricing` 与本地快照（49 条）**均无** `official_price`/`official_ratio`/`list_price` 字段；行字段只有 `billing_expr / billing_mode / completion_ratio / enable_groups / model_name / model_price / model_ratio / owner_by / pricing_version / quota_type / supported_endpoint_types / vendor_id`，顶层只有 `auto_groups / data / group_display / group_ratio / pricing_version / success / supported_endpoint / usable_group / vendors`。

**关键发现**：卡片原价**可以从现有 `/api/pricing` 数据精确推导**，无需抓取网页、无需运营手工录入：

> **②卡片原价 = `billing_expr` 的首档表达式系数原值（不含 `group_ratio`），用户 14:15 明确**
> （按次模型用 `model_price`；纯 ratio 模型用 `model_ratio × 1e6 / quotaPerUnit`）

**用户 14:15 截图确认**：红框中的「表达式系数 (p/c/cr)」列才是卡片原价：

| 模型 | ②卡片原价 (p/c/cr) |
|---|---|
| claude-sonnet-5-5 | 2 / 10 / 0.2 |
| claude-opus-5-5 | 4 / 20 / 0.2 |
| claude-haiku-5-5 | 0.1 / 0.5 / 0.01 |

**端到端对拍（14:14，真实预览链路）证实④渠道售价不重复乘倍率**：

| 模型 | ②系数 | ×0.9×1.0304÷6.68 | ④实测 ChannelPrice (input) |
|---|---|---|---|
| claude-sonnet-5-5 | 2 | 0.27765 | 0.27765 ✓ |
| claude-opus-5-5 | 4 | 0.55531 | 0.55531 ✓ |
| claude-haiku-5-5 | 0.1 | 0.01388 | 0.01388 ✓ |

**结论**：现有 `ChannelPrice` 已是「系数 × 分组倍率 × 成本率 ÷ 汇率」，即④渠道售价。②卡片原价只存系数原值（不含分组倍率），③渠道原价 = ②×成本率÷汇率。④无需改动，**Q9 已解决：不存在重复乘倍率**。

### 5.2 各价格来源与 fail-closed

| 价格 | 数据来源 | 缺失时处理 |
|---|---|---|
| ②卡片原价 | `/api/pricing` 的 `billing_expr` 首档**系数原值**（不含 `group_ratio`；或 `model_price`）；**不抓网页、不用①回填** | 表达式不可执行 → fail-closed，标 `needs_review` |
| ③渠道原价 | 由②×成本率÷汇率换算 | 成本率/汇率非法 → fail-closed，不发布 |
| ④渠道售价 | 上游报价×分组倍率×成本率÷汇率（现有链路） | 现有 `applyGroupRatioToRecord` 不变 |
| ⑥优特价 | 配置规则 | 基准缺失 → fail-closed |

---

## 6. 改造清单

### 6.1 类型注册（新增 66 / 67）

| 文件 | 改动 |
|---|---|
| `constant/channel.go` | 新增 `ChannelTypeUterClaude=66`、`ChannelTypeUterGPT=67`；`ChannelTypeDummy=67`；更新归类 helper |
| `constant/api_type.go` | 新增 `APITypeUterClaude`/`APITypeUterGPT` = `APITypeUter` |
| `common/api_type.go` | `ChannelType2APIType` 增加 66/67 case |
| `model/task_plugin.go`、`model/channel_autoupdate_defaults_migration.go` | 归类覆盖 66/67 |
| `controller/channel_upstream_update.go`、`channel_uterapi.go`、`channel_draft.go`、`channel_provider_credentials.go` | 类型判断扩展到 66/67 |
| `service/upstream_capability.go` | 66/67 → `uterclaude`/`utergpt` 身份映射 |
| `service/generic_upstream_pricing.go` | `isUterAPIPricingChannel` 扩展；`rewriteGatewayOfficialPriceForProvider` 按新 provider 隔离 |
| `service/channel_pricing_update_now.go`、`channel_price_preview.go` | 分派扩展 |
| `web/src/features/channels/constants.ts` | `CHANNEL_TYPES` 增加 66/67 名称、描述、密钥提示 |
| `web/.../lib/channel-type-config.ts`、`channel-utils.ts`、`channel-provider-prefill.ts`、`channel-configuration.ts`、`subscription-credential-mask.ts`、`uterapi-branding.ts` | 类型→品牌/图标/provider/凭证槽位映射 |
| `web/src/i18n/locales/{en,zh,zh-TW,fr,ru,ja,vi}.json` | 新增类型名、价格名、基准项文案，七语言齐全 |

### 6.2 成本率槽位（Q4）

| 文件 | 改动 |
|---|---|
| `setting/operation_setting/payment_setting.go` | 新增 `UterClaudeCreditPurchaseCostRate` / `UterGPTCreditPurchaseCostRate` 读写与默认值；`GetCreditPurchaseCostRateForProvider` 增加 `uterclaude`/`utergpt` 分支 |
| `controller/option.go` | 新增渠道管理视图字段 |
| `web/src/features/system-settings/channels/channel-provider-settings-form.ts` | 新增两个成本率输入项，写对应 option key |
| i18n 七语言 | 新增标签文案 |

### 6.3 六价落库与展示

| 编号 | 改动 | 文件 |
|---|---|---|
| A | ①官网原价退出门控 | `model/channel_official_crosscheck.go`、`service/generic_upstream_pricing.go`、`controller/channel_draft.go` |
| B | ②卡片原价、③渠道原价独立落库；**从 `billing_expr` 首档系数原值推导，不含 `group_ratio`，保留 p/c/cr/cc/cc1h/image/audio/thinking/multi 全部维度；④继续沿用现有 `group_ratio` 链路** | `model/channel_model_pricing.go`、`service/generic_upstream_pricing.go`、`service/uterapi_catalog.go`、`service/upstream_expression.go`（`upstreamExpressionTier`） |
| C | ⑤采购价默认复制④，operator 手工价受守卫 | `service/uterapi_credit_exchange_rate.go#attachUterAPICreditGroupPurchaseCost` |
| D | ⑥优特价基准支持③/④，多模式 | `service/channel_batch_pricing.go`、`service/sale_price_base_declaration.go` |
| E | 定价卡片：②展示在「原价」行；①不下发 | `controller/channel_model_pricing.go`、`model/pricing.go#channelPriceDisplayView`、`web/src/features/pricing/components/model-card.tsx`、`lib/channel-view.ts` |
| F | 基准下拉新增③渠道原价选项（Q5） | `web/src/features/channels/components/channel-pricing-panel.tsx`：`Price basis` 与 `Base price kind` 各加一项；后端枚举 `channel_batch_pricing.go` / `sale_price_base_declaration.go` 同步 |
| G | 自动同步只更新②③④与⑤默认，⑥由批量规则唯一写入 | `service/channel_pricing_update_now.go`、`service/uterapi_upstream_task.go` |

### 6.4 红线（不改）

- 存量 7 个 Uter.api 渠道保持不变。
- 中继计费实时扣款只读 `InternalPricing`。
- 运营手填数据不自动替换；历史价格行保留不删。
- 不删测试、不放宽 fail-closed 断言。

---

## 7. 回归测试矩阵（先红后绿）

| 测试名 | 覆盖 | 断言 |
|---|---|---|
| `TestNewChannelTypesRegistered` | 类型注册 | 66/67 在常量、APIType、前端配置、i18n 七语言齐全 |
| `TestNewProvidersIsolated` | provider | 66/67 写读 provider 一致；存量 64 不受影响 |
| `TestCreditCostRateSlotsIndependent` | 成本率 | 4 个槽位（Uter-API/Uter-Router/Uter-Claude/Uter-GPT）互不影响 |
| `TestCardOriginalFromUpstreamExpression` | ② | ②=`billing_expr` 首档系数原值、不含 `group_ratio`；缺失时 needs_review，不用①回填 |
| `TestChannelOriginalFromCardOriginal` | ③ | ③=②×成本率÷汇率；非法 fail-closed |
| `TestPurchaseFollowsChannelSale` | ⑤ | 无手工覆盖时⑤逐维=④；operator 价不覆盖 |
| `TestSalePriceAllModesSupported` | ⑥ | 6 种模式均可算；新增基准选项可用；指纹变更整批拒绝 |
| `TestOfficialPriceNotOnCard` | E | 卡片「原价」行=②；①不下发 |
| `TestRefreshKeepsSalePrice` | G | 10 分钟多轮同步后⑥不漂移 |

命令：`go test ./model/ ./controller/ ./service/ -count=1`；前端 `npx vitest run src/features/pricing src/features/channels`、`bun run lint`、`bun run i18n:check`、`./scripts/verify-all.sh`。

---

## 8. 风险与不变量

1. **②分组口径（已由用户 14:15 纠正并通过对拍）**：②=表达式系数原值，**不含** `group_ratio`；④=②×`group_ratio`×成本率÷汇率。截图中 3 个模型的端到端对拍已证实现有 `ChannelPrice` 仅在④乘一次分组倍率，不存在重复乘倍率。
2. **②③币种区分**：②是上游表达式系数原值（不含分组倍率、充值成本率与汇率换算），③是②×成本率÷汇率后的价格，界面必须标注。
3. **存量隔离**：现有 7 个渠道保持不变，新 provider 与成本率槽位独立，禁止改全局值污染。
4. **分组倍率方向**：0.4~7 是充值放大，禁照搬 UterRoute 折扣公式。
5. **①身份**：①仍可能是 `OFFICIAL_RATIO`（UNVERIFIED），退出门控不等于可冒充已验证官方标价。
6. **并发 WIP**：工作区 40+ 未提交改动（含 UterRoute 五价实施中），落地前须冻结源码指纹、锁定范围。
7. **本地二进制**：`:3000` 是旧二进制，改动不自动生效；未授权不得 restart/kill。

---

## 9. 实施前需确认（不阻塞本方案）

标准化前置条件已全部确认，无待确认项。

> 已解决：Q1（②获取方式 → `billing_expr` 首档系数原值推导，见 §5.1）、Q6（④与⑥本来就不同）、Q7（Uter-Claude / Uter-GPT 成本率默认值均为 `1.0304`）、Q8（角标分母用②）、Q9（②不含分组倍率，④才乘分组倍率；端到端对拍确认不存在重复乘倍率）。

---

## 10. 验收标准

1. 类型 66/67 可在创建向导选择，显示独立品牌名；发布成功：`success=true`、`status=1`、`draft=false`、`pricing_mode=CHANNEL_SCOPED_ACTIVE`、已选模型全部 billable。
2. 存量 7 个 Uter.api 渠道状态、价格、provider、成本率与改造前完全一致。
3. 六价来源唯一：①官网、②`billing_expr` 首档系数原值（不含分组倍率）、③=②×成本率÷汇率、④=②×分组倍率×成本率÷汇率（现有 `ChannelPrice`）、⑤=④或运营配置、⑥按规则。
4. 定价卡片「原价」行显示②；①不在卡片出现。
5. 基准下拉新增的渠道原价选项可正常选中并算出⑥；6 种定价模式均可执行。
6. ①与②不一致的行正常发布，仅展示提示。
7. 自动更新 10 分钟多轮，六价稳定、⑥不漂移。
8. 门禁全绿：`go test`、`vitest`、`bun run lint`、`bun run i18n:check`、`./scripts/verify-all.sh`、`git diff --check`。

---

## 11. 证据（源码定位）

| 主题 | 文件:行 |
|---|---|
| 类型 64/65 定义、Dummy 上界 | `constant/channel.go:67,70,73` |
| APIType 别名复用 | `constant/api_type.go:51-60`；`common/api_type.go:85-90` |
| 前端类型配置 | `web/src/features/channels/constants.ts:139-140,221-225`；`channel-type-config.ts:183-202` |
| 归类 helper | `service/generic_upstream_pricing.go:1151-1154` |
| GenericPricingEntry official 字段 | `service/generic_upstream_pricing.go:40,58-59` |
| 上游快照无 official 字段（实测） | `service/testdata/xxapi-pricing-snapshot-20261125.json`（49 条） |
| 官方价注入 | `service/generic_upstream_pricing.go:579-635` |
| 网关官方价降级 | `service/generic_upstream_pricing.go:993-1034` |
| 分组倍率缩放 | `service/uterapi_catalog.go:636-701` |
| credit$→真实USD | `service/uterapi_credit_exchange_rate.go:55-82,177-230` |
| 成本率 per-provider | `setting/operation_setting/payment_setting.go:278-297` |
| 成本率前端配置 | `web/src/features/system-settings/channels/channel-provider-settings-form.ts:44-48` |
| 采购合同写入 | `service/uterapi_credit_exchange_rate.go:133-165`；`router/channel-router.go:135` |
| 定价模式与基准枚举 | `service/channel_batch_pricing.go:22-26`；`service/sale_price_base_declaration.go:30-36` |
| 基准下拉实现 | `web/src/features/channels/components/channel-pricing-panel.tsx:81-114,1117-1178` |
| 真实渠道价因子 | `service/channel_batch_pricing.go:1822-1853` |
| UterRoute 折扣原价反算（禁照搬） | `service/channel_batch_pricing.go:2030-2074` |
| 五价实证 | `service/uterapi_xxapi_pricing_test.go:136-166,281-311` |
| 渠道创建 SOP | `docs-dev/channel/CREATE-CHANNEL-SOP.md` |
| UterRoute 五价蓝本 | 2026-12-07 Uter-Router 六价方案（独立文档已删除；隔离契约由 `UTER-ROUTER-PRICE-DEFINITION-20261209.md` 与 `FOUR-CHANNEL-CODE-SPLIT-PLAN-20261207.md` 覆盖） |

---

## 12. 2026-12-10 最终裁决（覆盖上文旧口径）

### 12.1 适用范围

用户确认 `uterclaude` / `utergpt` / `uterroute` 三个品牌的计算口径、显示名称与七语言文案全部统一改造。legacy `uterapi`（provider=uterapi）与 newapi-compatible 渠道保持旧计算口径，避免存量价格行漂移；但定价卡上的「官方 / 优特」标签按用户确认统一改为「优特原价 / 优特售价」。

### 12.2 六价唯一契约

| # | 新名称 | 定义 | 字段 | 计算 |
|---|---|---|---|---|
| ① | 官网原价 | 从大模型官网直接获取的官方价，仅展示 | `Tiers` | 官网标价；不参与任何计费 |
| ② | 渠道原价 | `billing_expr` 首档表达式系数原值，`factor=1`，不含 `group_ratio`、充值成本率与汇率 | `CardOriginalPrice` / `CardOriginalTiers` | 首档系数原值 |
| ③ | 优特原价 | 等于②，不计算充值成本率，不计算汇率 | `ChannelOriginalPrice` | `③ = ②` |
| ④ | 渠道售价 | ② 乘分组倍率后只做纯汇率换算 | `ChannelPrice` / `ChannelPriceTiers` | `④ = ② × group_ratio ÷ USD汇率` |
| ⑤ | 优特进价 | 在④基础上计算充值成本率 | `PurchasePricing` | `⑤ = ④ × 充值成本率` |
| ⑥ | 优特售价 | 基于定价规则计算，中继扣款唯一价格 | `InternalPricing` | 由 `service/channel_batch_pricing.go` 规则生成 |

换算链：`①仅展示；②=首档系数；③=②；④=②×group_ratio÷USD汇率；⑤=④×充值成本率；⑥=定价规则产物`。
> 注：上表 ④ 的「÷USD汇率」仅适用于上游为 credit dollars 面值的渠道（Uter-API / Uter-Claude / Uter-GPT）。
> **Uter-Router（上游 Dreamrouter 即真实美元，2026-12-11 用户裁决）例外**：④=②×group_ratio（不除汇率）、
> ⑤=④×充值成本率÷USD汇率（⑤保留汇率换算），⑥由定价规则直接以真实美元产出。禁止把两套口径混用，
> 回归锁见 `service/uterroute_no_fx_regression_test.go`。

关键隔离：充值成本率只允许出现在⑤；④不得再乘 `1.0304`/`6.886` 等 provider 成本率；③恒等于②，禁止二次缩放。
Uter-Router 的上游本身即真实美元，`UterRouteChannelPricingRecordsForAllGroupsWithMapping` 对 ④⑥ 不做汇率换算；
⑤由 `currentUterAPICreditChannelFactorForProvider("uterroute")` 生成，保留「充值成本率 ÷ USD汇率」，
relay 按请求命中的真实上游组选择对应价格行，直接按真实美元表达式扣款。多分组身份契约见
`docs-dev/pricing/UTER-ROUTER-PRICE-DEFINITION-20261209.md` §7.4。

### 12.3 已落地修改

- 后端：`service/uterapi_credit_exchange_rate.go` 拆分 `factor=1/汇率` 与 `channelFactor=充值成本率/汇率`；品牌渠道③逐维复制②，④只用 `factor`；legacy 渠道保持旧口径。
- 后端：`service/upstream_uterroute.go` ④移除纯汇率因子，⑤由 `uterRoutePurchasePricing` 基于④乘「充值成本率÷USD汇率」生成，⑥以真实美元产物生成。
- 契约：`model/channel_model_pricing.go`、`model/pricing.go`、`model/option.go`、`service/generic_upstream_pricing.go` 注释与字段口径同步。
- 前端：`web/src/features/channel-settings/lib/router-price-labels.ts` 三品牌统一 key；`web/src/features/pricing/components/model-card.tsx` 卡片「官方」行改为 `Uter original price`、「优特」行改为 `Uter sale price`；其余价格展示组件同类替换。
- 语言：`web/src/i18n/locales/{en,zh,zh-TW,fr,ru,ja,vi}.json` 统一六个基准名称与四段说明文案；新 key `Uter original price`、`Uter sale price (1x)` 七语言齐全。

### 12.4 回归门禁

- 后端：`go test ./service/ -count=1` 通过；`go test ./controller/ -count=1` 通过。
- 前端：`bun run typecheck`、`bun run i18n:check` 通过；价格改名定向 `vitest` 236/236 通过。
- 已知基线：`bun run lint` 存在 47 个与本次改动无关的既有 error；`bun run format:check` 存在大范围既有格式差异。未删除测试、未放宽断言、未批量格式化无关文件。
