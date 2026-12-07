# Uter-Router 六价体系改造方案（2026-12-07 终版）

> 命名：渠道类型 65 与系统设置区块的用户可见名统一为 **Uter-Router**（中文界面 **优特-精选**，繁中 **优特-精選**）；
> 内部标识 `provider="uterroute"`、类型 65、option key `featured` 保持不变，避免破坏 Uter.api 隔离与计费门控。

 > 状态：2026-12-07 用户已完成全部口径确认，实施中。
> 硬约束：**UterRoute 改造不得影响 Uter.api（类型 64）的代码与逻辑**；所有改动以 `provider == "uterroute"` 精确门控，并有对照测试守卫 Uter.api 行为不变。
> 进度：改动 A ✅（含 Uter.api 对照测试）、改动 B ✅（由 A 覆盖，发布门控无需改）、改动 C ✅、改动 D ⏸（暂缓，不阻塞发布验收，后续补）、改动 E ✅（2026-12-07）、改动 F ✅（验证后确认已端到端存在，无需重做）。
> 本文取代同日早先的「四类价自包含」版本（该版本的“官方价=上游价”口径已被用户否定并撤销）。

---

## 0. 一句话结论

建立**六价体系**（2026-12-07 14:17 用户精确定义，取代早前五价口径）：
**官网原价／卡片原价／渠道原价／渠道售价／采购价／优特价**。
官网原价仅展示对比、不参与门控；定价卡片展示的是卡片原价（上游渠道官方价、未做汇率换算）；
配置价格基于渠道原价与渠道售价。按此解决 1471 渠道 25 行发布阻塞。

---

## 1. 六价定义（用户 2026-12-07 14:17 权威口径）

| # | 价格 | 精确定义（用户原话） | 数据来源 | 现有字段 |
|---|---|---|---|---|
| ① | **官网原价** | 从官网获取的真正官方价 | 厂商官网 / models.dev / LiteLLM | `official.Tiers`（官方侧），保持公网标价不动 |
| ② | **卡片原价** | 展示在定价页卡片「原价」处，**= 上游渠道官方价（见截图），没有进行转换的美元价格** | 上游 Dreamrouter `/api/pricing` 的原始报价（credit dollar） | 上游 entry（FX 前的 `model_ratio×2` / 分档首档） |
| ③ | **渠道原价** | 按充值成本率换算后的价格 | ② × `1/USDExchangeRate` × 成本率 | FX/成本率换算后的 `ChannelPrice` |
| ④ | **渠道售价** | 渠道真实对外的售价，**计费的价格** | ③ × 上游分组折扣 `group_ratio` | 计费表达式 / 渠道计费价 |
| ⑤ | **采购价** | 优特向上游采购的价格，**默认等于渠道售价** | 默认 = ④，运营可配 | `PurchasePricing` / `PurchaseUSD` |
| ⑥ | **优特价** | 优特对外的销售价，按照价格配置规则计算 | 折扣加点规则 | `InternalPricing` |

**字段映射已由代码注释确认**（`service/uterapi_credit_exchange_rate.go:33-49, 214-219`）：
- `official.Tiers` = ① 官网原价（公开参考价，FX 转换时保持不动）；
- 上游 `ChannelPrice` 在 FX 前 = ② 卡片原价（credit dollar）；
- 经 `factor=1/rate × costRate` 换算后 = ③ 渠道原价（真实美元成本）；
- ④ 渠道售价是实际计费价；⑤ `PurchaseUSD` 采购快照用与③相同的换算因子；⑥ `InternalPricing` 是优特价（规则计算，不走 FX）。
- 换算幂等：每次同步都从新生成的原始记录重算，重复同步不会累乘。

**关键确认（用户逐条拍板）：**
- 卡片②展示上游官方美元原价（未换算）；官网原价①只做展示对比，不下放卡片、不参与门控。
- 官网原价①与卡片原价②**不一致不影响发布**：只出展示提示，不标 `needs_review`、不清空优特价。
- 优特价⑥ = 卡片原价 × (上游折扣 + 加点 0.1)，即现有 `discount_plus` 规则，**引擎公式无需改**。
  “Dreamrouter 折扣 0.6 / 采购 0.6 / 优特 0.7”与现有实现一致。
- 定价卡片标签「官方」已改「原价」（改动 E），中文显示「优特-精选 / Uter-Router」命名见 §4。

---

## 2. 现状诊断（1471 渠道，25 行阻塞）

| 类别 | 行数 | 根因 | 新口径下的处理 |
|---|---|---|---|
| `needs_review` | 7 | 官方原价（官网链回填的 OFFICIAL_RATIO）与 Uter 同步 baseline 数值不等 → `applyOfficialCrossCheck` 标 review + 清空内部价 | 取消这道门控：官方原价只展示，不再触发清空与 review |
| `official_only` | 18 | `CHANNEL_RATIO/CHANNEL_QUOTE/None` 行拿不到官网 official base → `discount_plus` 规则跳过，无优特价 | 优特价基准改读渠道原价（本行上游 entry），不再依赖官网价 |

---

## 3. 具体改动（后端）

### 改动 A：官方原价不再触发 needs_review 门控

**文件**：`model/channel_official_crosscheck.go`、`service/generic_upstream_pricing.go`

- UterRoute 行的官方原价与同步 baseline 不一致时，**只记录展示对比信息，不设 `NeedsReview`、不清空 `InternalPricing`**。
- 做法：`applyOfficialCrossCheck` 对 `provider == "uterroute"`（或 source 前缀 `uterroute`）跳过；
  或更精确：把 disagreement 从“写入 NeedsReview + 清空售价”降级为“仅写入展示对比字段”。
- 其它 provider（Uter.api、百炼、通用网关）交叉校验规则**不变**。

### 改动 B：发布门控只看优特价可计算

**文件**：`controller/channel_draft.go::draftPublishBlockers`

- UterRoute 行：`PricingStatus` 为 `needs_review`（仅因官方原价不一致）但 `InternalPricing` 有效时，允许发布。
- 保留对 `PRICE_MISSING / PRICE_IDENTITY_AMBIGUOUS / SALE_PRICE_MISSING / PRICE_EXPRESSION_INVALID / PRICE_VERSION_MISSING` 的严格拦截。

### 改动 C：优特价基准改读渠道原价

**文件**：`service/channel_batch_pricing.go`

- `resolveBatchBasePrice` / `resolveBatchDiscountPlusOfficialBase` 对 UterRoute 的 basis：
  - `discount_plus` 的官方侧基准改用本行上游渠道原价（entry 的 `model_ratio×2` / 分档首档），
    不再走 `authoritativeOfficialReferences()` 官网链。
  - `CHANNEL_RATIO/CHANNEL_QUOTE/None` 行由此拿到基准，`discount_plus` 算出优特价，状态转 `configured`。
- 保留“基准必须存在”fail-closed 守卫，不降低标准。

### 改动 D：采购价默认复制渠道售价

**文件**：`service/generic_upstream_pricing.go`、`service/upstream_uterroute.go`

- UterRoute 新建/同步时，运营未手工覆盖采购价 → 从渠道售价（`ChannelPrice`）复制写入 `PurchasePricing`。
- `GuardPriceWriteBySource` 守卫保持：只有 operator 来源可覆盖，自动同步不覆盖手工价。

---

## 4. 具体改动（前端 + 展示）

### 改动 E：定价卡片"官方"改"原价"，不展示官网原价 ✅ 2026-12-07

**文件**：`web/src/i18n/locales/*.json`（7 份）、`web/src/features/pricing/components/{model-card,model-price-cell,cached-price-cell,price-with-official}.tsx`、`web/src/features/channels/components/price-update-run-detail.tsx`，及相关定价测试断言。

- 新增 i18n 键 `"Original"`（en=Original / zh=原价 / zh-TW=原價 / fr=Original / ja=オリジナル / ru=Оригинал / vi=Gốc），插在 `Official` 之后，7 份键序一致。
- **仅定价展示场景** `t('Official')` → `t('Original')`（5 个组件共 12 处）；保留 `Official` 键与非价格场景不动，避免"原价插件/原价渠道"这类错误文案：
  - 保留：`task-plugins/marketplace-sources-dialog.tsx`、`marketplace-panel.tsx`（插件来源徽章"官方"）、`system-settings/models/channel-selector-dialog.tsx`（渠道选择标签）、后台配置界面的 `Official price` 等术语。
- 测试同步：`model-cards` / `pricing-card-regressions` / `missing-official-dimension` / `model-listing` 中定价渲染文本断言 `Official` → `Original`。
- **验证**：`bun run i18n:check`（8380 键全通过）、`npx tsgo -b --force`（exit 0）、`bun run lint`（0 error，另顺手修了 channel-mutate-drawer 的 exhaustive-deps）、`bun run lint:design:strict`（通过）、受影响 6 个测试文件 102 用例全绿。

### 改动 G：渠道/区块命名统一为 Uter-Router ✅ 2026-12-07

**用户诉求**（附截图：创建渠道 picker 卡片）：「渠道管理-优特精选改名 Uter-Router；渠道 Uter Route 命名为 Uter-Router；Uter-Router 的中文翻译：优特-精选」。

- i18n 值：7 语言包中含 `Uter Route` / `Uter Select` 的 20 个 value 统一——en/fr/ja/ru/vi=`Uter-Router`，zh=`优特-精选`，zh-TW=`优特-精選`。**只改 value、不改 key**（key 即英文原文，被 `t()` 引用；混淆键 `footer.new\u0061pi` 原样保留）。
- provider picker 卡片标题改为 `t('Uter Route')`（`channel-provider-picker.tsx` label），使中文界面显示「优特-精选」、英文显示「Uter-Router」；描述文案随语言包 value 一起变。
- 渠道实体名/类型名（数据层，非 UI 文案）用英文：`channel-mutate-drawer.tsx` 创建默认名、`constants.ts` 类型 65、`constant/channel.go` 类型名 → `Uter-Router`。
- **内部标识不动**：`provider="uterroute"`、类型 65、option key `featured`、`<kind:uterroute>`、文件名/函数名——改这些会破坏 Uter.api 隔离与计费门控。
- 测试：provider display 断言按各文件 i18n 加载行为分别匹配 `Uter Route`（空 bundle 返回 key）/ `Uter-Router`（加载了 value）；用户自定义渠道名 fixture `Uter Route existing` 保持不变。

### 改动 F：元数据/性能补进卡片 ✅ 验证后确认已端到端存在，无需重做

2026-12-07 实地核查结论（用户确认性能数据接 Uter 自有 perf_metrics，不引入 Dreamrouter 第二数据源）：

- **元数据**（上下文/最大输出/知识截止/发布日期/输入·输出模态/参数量/能力）：
  - 后端 `model/pricing.go:2403-2408` 从 models 表（models.dev + basellm 双源同步）下发；
  - 前端 `web/src/features/pricing/components/model-details.tsx::ModelBackendQuickStats` 消费展示。
- **性能**（TPS / 延迟 / 成功率）：走 Uter 自有 perf_metrics 真实请求统计（比 Dreamrouter 卡片展示值更权威，且满足"唯一来源"）。
  - 后端 `controller/perf_metrics.go` 提供 `/api/perf-metrics` 与 `/api/perf-metrics/summary`（支持 `recent_model` 批量取）；`ModelSummary` 含 `avg_tps`/`avg_latency_ms`/`success_rate`；
  - 前端 `model-card-grid.tsx` 用 `getPerfMetricsSummary` 给每卡片渲染 `ModelPerfBadge`；`model-details.tsx` 有独立 Performance Tab（`ModelDetailsPerformance` / `model-details-charts.tsx`）。
- 结论：改动 F 无需新增代码；禁止再抓 Dreamrouter `/api/perf-metrics` 引入第二性能数据源。

### 改动 H：四类渠道代码隔离 ✅ 2026-12-07

用户硬约束（2026-12-07 15:10）：**改动 Uter-Router 的任何代码不得影响 Uter-Claude / Uter-GPT，反之亦然；每个渠道的代码改动都不能影响其他渠道正常运行。**

四个渠道是完全独立的身份：Uter-Router(65) / Uter.api(64) / Uter-Claude(66) / Uter-GPT(67)。隔离边界分三层：

| 层 | 处理 | 文件 |
|---|---|---|
| **身份层**（provider / 凭据组 / 成本率 / 计费身份 / 发票范围） | 已逐渠道独立分支，无需改；保留专项测试锁死 | `catalogProviderIDForChannel` / `creditUSDProviderForChannel` / `UpstreamCatalogProviderForChannel` / `aliasPricingProviderForChannel` / `UterAPIFamilyChannelProviderCredentials` / `GetCreditPurchaseCostRateForProvider` |
| **分派层**（引擎分派 / 利润守卫信用分类 / 模型清单默认值） | 原为 `family \|\| 65` 混合表达式，改为**每渠道独占一个 case + ISOLATION CONTRACT 注释** | `service/generic_upstream_pricing.go::usesUterCatalogPricingEngine`、`isUterAPIPricingChannel`、`service/profit_guard.go::isUterOwnedCreditChannelType`、`service/channel_batch_pricing.go::DefaultModelListModeForChannelType`、`model/channel_autoupdate_defaults_migration.go::autoupdateDefaultModelListMode` |
| **协议层**（endpoint types / balance API / task plugin / relay descriptor） | 60/64/65/66/67 共用 NewAPI 兼容 transport，**有意共享，不拆**——这是协议兼容而非价格/凭据身份 | `common/endpoint_type.go` / `controller/channel-billing.go` / `model/task_plugin.go` / `relay/common/relay_info.go` |

关键防污染点：dedicated type 优先于 host 兜底。Uter-Router(65) 即使 BaseURL 指向 Uter.api host，也不得被 `isUterAPIPricingChannel` 判进订阅契约（否则继承 subscription 凭据槽）；Uter-Claude(66)/Uter-GPT(67) 即使指向 Dreamrouter host，也不得继承 Uter-Router 的 provider 身份。四个 provider key 必须两两唯一。

守卫测试：`service/channel_isolation_test.go`（provider 身份一对一、host 伪装不越界、引擎分派独立、利润守卫分类独立、模型清单默认值独立、凭据组 Sentinel 隔离）。

---

## 5. 回归测试（先红后绿）

| 测试 | 覆盖 | 断言 |
|---|---|---|
| `TestUterRouteOfficialDisagreementDoesNotBlock` | A | 官方原价与 baseline 不等时不设 NeedsReview、不清空 InternalPricing |
| `TestUterRoutePublishIgnoresOfficialOnlyReview` | B | needs_review（仅官方原价不一致）+ 有效售价 → 允许发布 |
| `TestUterRouteDiscountPlusFromChannelOriginal` | C | CHANNEL_RATIO/QUOTE 行从渠道原价算优特价 = 原价×(group+0.1) |
| `TestUterRoutePurchaseFollowsChannelSale` | D | 无手工覆盖时采购价==渠道售价；operator 手工价不被覆盖 |
| 前端 i18n / 卡片文案用例 | E | “官方”已改“原价”，官网原价不下发卡片 |

命令：`go test ./service/ ./model/ ./controller/ -count=1`；前端 `bun run typecheck` + `lint:design:strict` + `check-i18n-keys`。

---

## 6. 验收标准

1. 删除 1471，按 Excel 重建 Uter Route，85 模型全部可发布，`status=1`。
2. 五价来源唯一：官方原价=官网；渠道原价/售价=上游；采购价=渠道售价派生；优特价=原价×(折扣+0.1)。
3. 抽样 10 个模型（ratio/表达式/按次行）核对：渠道原价=详情页基础价，优特价=原价×(group+0.1)。
4. 定价卡片只显示“原价/渠道售价/优特价”，无“官方”字样，官网原价不展示。
5. 官方原价与渠道原价不一致的行正常发布，仅展示提示。
6. 自动更新 10 分钟间隔连续多次，五价稳定、角标不丢。
7. 门禁全绿：`./scripts/verify-all.sh`、前端全套、`git diff --check`。

---

## 7. 已撤销的方向（勿回退）

- ❌ “官方价=上游价、每渠道自包含官方价”（用户 2026-12-07 中途提出，随后否定）：
  已撤销 `promoteUterRouteUpstreamOfficial` / `UPSTREAM_OFFICIAL` 等改动，代码已恢复。
  官方原价仍从官网获取（H1 契约保留），只是不再参与门控与卡片展示。
