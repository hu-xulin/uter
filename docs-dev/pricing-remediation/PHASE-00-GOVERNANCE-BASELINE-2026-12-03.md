# Phase 0 — 定价治理统一方案（v2.0 定稿）源码基线核实报告

- 执行日期：2026-12-03
- 仓库分支：`main`（未创建/切换分支）
- 核实 HEAD：`c31d8b6f6ccae1acdd8a89d35fc69c29e65af4dd`
- 基线性质：**只读核实**——未修改任何源码、配置、测试或数据；未运行任何测试/构建命令
- 状态口径：**PARTIALLY_VERIFIED**（源码核实动作完成；测试基线未执行；真实账户/账单验证 BLOCKED）
- 与旧基线关系：`PHASE-00-BASELINE.md` 基于 `674eebd6a`（2026-11-21）且含"已修复/已执行"结论。当前 HEAD 与工作树均已变化（工作区存在大量未提交改动），**旧结论不继承**，本报告独立核实。

> 证据纪律：以下每条均为本次实际读取的源码事实（文件路径 + 行号）。方案中的描述、子代理的推断未经本次读码确认的一律标 `NOT_VERIFIED`。子代理给出的行号已对关键结论做交叉验证。

---

## 1. 源码调用关系图（本次核实口径）

```text
[官方价来源]
  service/vendor_official_pricing.go:197-233      14 家厂商官网 + models.dev-all + litellm
  service/vendor_official_pricing_parsers.go       各 fetch*OfficialReference / parseLiteLLM / parseModelsDevAll
  service/modelsdev_official_gate.go:66,149        原厂门控（生产链）
  service/official_provider_identity.go:84-137     原厂注册表 / 第三方转售名单 / OfficialPriceEligible
        ↓
[渠道报价 / 采购成本]
  service/upstream_provider.go:18-42               UpstreamProviderAdapter 注册
    ├─ uterapiAdapter(:183)   └─ bailianAdapter(:144)
    ├─ uterRouteAdapter(:108) └─ manualProviderAdapter(:259)
  service/generic_upstream_pricing.go:849-967      按 unit/字段名启发式定 PriceKind
  service/uterapi_credit_exchange_rate.go:54-135   factor=1/USDExchangeRate；channelFactor=factor×充值成本率
        ↓
[落库] model/channel_model_pricing.go
  ChannelModelPricing:64  四列 OfficialPricing / NormalizedPricing / InternalPricing / PurchasePricing
  ChannelOfficialPricing:176（Tiers / PriceKind:193 / RatioBasis / ChannelPrice / Source / FetchedAt）
  ChannelInternalPricing:254   ChannelBillingPricing:467   EffectiveChannelPricing:2337
  UpsertChannelOfficialPricing:1280→InTx:1310  /  SetChannelInternalPricingFor:1646
  service/channel_pricing_write_verify.go:150,333  落库前指纹 + 过滤（fail-closed）
  service/channel_pricing_lock.go:44                 并发锁
        ↓
[销售价规则] channel.OtherSettings.batch_pricing_config（唯一权威）
  relaykit/dto/channel_settings.go:260-265
  service/channel_batch_pricing.go:2224-2259 读取 / :395 应用 / :1384-1474 基准求解
  ChannelPricingSchedule:2010-2033（隐藏字段被面板规则覆盖 :2489-2517）
        ↓
[显示契约] model/pricing.go:1190-1278 channelPriceDisplayView（唯一生产者）
  web/src/features/pricing/lib/channel-view.ts:120-163 applyChannelView
  web/src/features/pricing/lib/price.ts:697-736 getTaskFirstTierRatio（角标）
        ↓
[计费/结算] relay/helper/price.go:89-117 消费 group ratio + custom pricing
        ↓
[监测] service/upstream_monitor_billing.go:275-386
  theoreticalQuotaFromSnapshot：BillingExpression 优先，空走 PriceContract ratio
  ratio = (P+CR·cacheRatio+CC·ccRatio+C·completionRatio)·modelRatio·groupRatio（无 1e6、无 ×2）
  成本真值只用 ListBillingCostBreakdowns.AmountUSD（:164-172）
```

关键结论：**前端比较完全本地完成**，不存在后端统一比较 API；**前端角标后端不产出**，与方案 §8 的目标相反。

---

## 2. 价格字段写入矩阵

| 字段/结构 | 主要写入入口（文件:行号） | 是否经统一守卫 | 跨层写入风险 |
|---|---|---|---|
| `OfficialPricing` / `ChannelOfficialPricing` | `model/channel_model_pricing.go:1280,1310`（Create :1401 / Save :1452）、`:2524`；`service/generic_upstream_pricing.go:1097→1111,1177→1207`；`service/bailian_upstream_task.go:286→308`；`service/uterroute_upstream_task.go:318`；`service/uterapi_catalog.go:446` | PricingOwner 判定内嵌于 upsert（`:1423-1428`）；落库前二次验证 `service/channel_pricing_write_verify.go:150,333` | 官方价行在 AUTO owner 下可写 `InternalPricing`（`:1425`） |
| `InternalPricing`（销售价） | `model/channel_model_pricing.go:1646,1694,1762`；`service/channel_batch_pricing.go:1030`；`service/bailian_provider.go:668,830`；`service/uterapi_catalog.go:206`；`service/uterroute_pricing_version.go:300`（InTx CAS） | 同上；无按价格类型的字段授权表 | **官方目录路径直写销售价**：`service/bailian_provider.go:668,830` |
| `PurchasePricing`（采购成本） | 手工合同成本列；`service/upstream_monitor_cost.go:143` 只读 | 同上 | 监测侧无写价格表调用（已交叉验证 `upstream_monitor_billing.go` 无 balance/wallet 写） |
| 价格历史/审核 | `model/channel_pricing_history.go:13`、`model/channel_pricing_review.go:18`、`service/channel_pricing_history.go:32` | 随主写入 | 单条回滚在 `controller/channel_model_pricing.go:946-986` |
| 控制器入口 | `controller/channel_model_pricing.go:464,539,986`（import/manual/rollback）、`:636,908`（批量）；`controller/bailian_catalog.go:1055` | 经 model 层 | 批量路径多入口 |

**守卫现状**：有 `PricingOwner`（AUTO/OPERATOR/BATCH/APPROVED，`model/channel_model_pricing.go:29-36`）、`pricingReplaceableByOwner:1180`、`PricingOwnerProtectionIntact:1198`、`AssertPricingIdentityCurrent`（`service/channel_pricing_write_verify.go:133`）。**不存在** `PriceWriteGuard` 命名实体、按价格类型的字段授权矩阵、扫描写入路径的静态守卫测试（现有静态守卫仅在监测模块：`service/upstream_monitor_secret_guard_test.go:102`、`upstream_monitor_scope_guard_test.go:32`、`upstream_monitor_pin_source_guard_test.go:32`）。

---

## 3. 价格来源与语义矩阵

| 方案要求 | 源码事实 | 状态 |
|---|---|---|
| OFFICIAL_PRICE / UPSTREAM_QUOTE / PURCHASE_COST / UTER_SALE_PRICE 四类强类型 | `PriceKind` 是自由字符串（`model/channel_model_pricing.go:193`），实际取值为 `OFFICIAL_LIST`/`CHANNEL_QUOTE`/`OFFICIAL_ABSOLUTE`/`RATIO_ONLY`/`DERIVED_FROM_RATIOS`/`HISTORICAL_SNAPSHOT`/`BILLING_EXPRESSION`/`UNKNOWN`（`service/generic_upstream_pricing.go:849-967`）。四类标识在 Go 源码中不作为 PriceKind 出现（已交叉验证） | **不存在** |
| 官方价 P0-P3 优先级 | 官网 14 源 + models.dev-all + litellm（`vendor_official_pricing.go:197-233`）；`PricingSource` 选源（`controller/pricing.go:85,328-332`） | **部分实现** |
| 原厂身份门控 | `official_provider_identity.go:84-137,206-260`；`modelsdev_official_gate.go:89,108`；LiteLLM 非官方前缀拒绝（`parsers.go:887-926`） | **已实现** |
| 维度级独立证据 | 六维度枚举 `channel_official_crosscheck.go:33-41`；证据挂在 tier 级 `RawComponents`（`channel_model_pricing.go:148`），cache 多由 input 派生 ratio | **部分实现** |
| VERIFIED/STALE/NEEDS_REVIEW/UNVERIFIED 四态 | 四字符串散落异义模块，无统一枚举：`official_provider_identity.go:47-52`（来源解析 6 态）、`vendor_official_pricing.go:164-166`（缓存新鲜度）、`channel_model_pricing.go:26`（PricingStatus）、`upstream_billing_samples.go:24`（对账）。监测路径 **STALE 完全缺失** | **不存在** |
| 跨来源一致性校验 PriceConsistencyGuard | 仅渠道价 ↔ 同步基准逐维交叉检查 `channel_official_crosscheck.go:372-450,514-542`；无跨官方来源互校 | **部分实现** |
| preset 来源/审核字段 | `presetRatioCacheEntry` TTL 10min（`controller/ratio_sync.go:1418-1426`）；`officialPricesCacheEntry` TTL 20s + epoch（`controller/pricing.go:193-201`）；preset 本体为裸 map，无来源/审核字段 | **部分实现** |
| 按计费类型独立转换器 | 仍存在 `model_ratio = inputUSD/2`（`vendor_official_pricing.go:729-738`）及 `ratio*2`（`channel_model_pricing.go:797`、`channel_pricing_display_enrich.go:119`）；非 token 维度按秒/按张原样保存 | **部分实现** |
| upstream_group_ratio / user_group_ratio 拆分 | 同一 `group_ratio` 兼作上游账户折扣（`service/uterapi_catalog.go:577-628`）与用户展示（`relay/helper/price.go:89-117`、`setting/ratio_setting/group_ratio.go:12-31`）；无 `upstream_group_ratio`、`ratio_scope`；`user_group_ratio` 仅为日志字段（`service/log_info_generate.go:156,372`） | **不存在（决策 D2 未落地）** |
| 专用 Adapter 四类 | 等效结构存在但未导出：`uterRouteAdapter:108`/`bailianAdapter:144`/`uterapiAdapter:183`/`manualProviderAdapter:259`（`service/upstream_provider.go`）；分流 `generic_upstream_pricing.go:991-1029`、`upstream_capability.go:120`、`channel_pricing_autoverify.go:72-84,98,322-339` | **部分实现** |
| Uter.api 汇率/充值成本率 | `service/uterapi_credit_exchange_rate.go:54-71` factor 与 channelFactor 公式、NaN/Inf/≤0 fail-closed；`:91-135` InternalPricing 只按 factor、ChannelPrice 按 channelFactor、官方 Tiers 不动；默认值 1.0304（`web/src/features/system-settings/channels/channel-provider-settings-form.ts:41`）。**无真实账户/账单交叉验证** | **公式已实现，验证 BLOCKED** |
| 百炼双重身份 | `bailian_provider.go:1635-1648` 默认 `CHANNEL_QUOTE`，阿里自有模型转 `OFFICIAL_LIST`，CNY→USD；展示侧 `channel-price-display.ts:74-83,97-107` needs_review 门控 | **已实现** |
| 别名派生标记 | `channel_pricing_alias.go:211-260` 标 `redirect_alias`；`ratio_sync_alias.go:150-185` 按 mapping 改写；**风险**：`uterapi_catalog.go:611-619` 用官方参考 tier × ratio 写 `ChannelPrice`，无 `DERIVED_FROM_OFFICIAL`/`UNVERIFIED` 标记 | **部分实现，存在缺口** |
| Provider 字段语义映射表 | `UpstreamProviderAdapter` 仅 `Descriptor()`/`Fetch()`（`upstream_provider.go:18-25`）；价格语义靠启发式（`generic_upstream_pricing.go:849-967`）；无 `account_cost`/`account_quote`/`retail_price` 映射表 | **不存在** |

---

## 4. 当前测试基线（未执行）

本次**未运行任何测试或构建**。以下为源码统计与命令声明，供后续 Phase 执行时作为对照基线：

- Go 测试文件（按 pricing/channel/monitor/price/billing 命名匹配）：`model/` 43、`controller/` 45、`service/` 88。关键文件：`model/pricing_channel_view_test.go:18,168,276,352,424,480,570`、`model/channel_price_identity_robustness_test.go:62,369,479`、`controller/pricing_source_test.go`、`service/upstream_monitor_billing_usage_semantic_test.go:43-149`。
- 前端测试文件：`web/src/features/pricing/__tests__` 45、`pricing/lib/__tests__` 4、`channels/__tests__` 3、`channels/components/__tests__` 43、`channels/lib/__tests__` 42。
- 已声明命令：`web/package.json:14` `typecheck: tsgo -b`；`:26` `test: vitest run`（**不是 `bun test`**）；`:34` `audit:catalog`；`makefile:43-51` `make test`；`:77-85` `make verify`/`verify-quick` → `scripts/verify-all.sh`；`AGENTS.md:209-210,251-252` 规定门禁。
- **口径冲突**：项目长期记忆记载 `bun test -- src/features/pricing`，当前 `package.json` 实际为 `vitest run`。后续以 `package.json` 为准，需用户确认是否更新记忆条目。
- 全部命令状态：**未执行（NOT_EXECUTED）**，不得写作 PASS。

---

## 5. 已有功能与缺失功能清单

### 5.1 对照硬约束 H1-H8

| 约束 | 状态 | 依据 |
|---|---|---|
| H1 官方价唯一 | 部分实现：有源字段分离与原厂门控，但无类型强约束，官方派生值可进渠道价/销售价 | §3 矩阵 |
| H2 优特价唯一计算入口 | 已实现：`batch_pricing_config` 为唯一自动售价权威（`channel_settings.go:260-265`、`channel_batch_pricing.go:2154,2190`） |
| H3 角标计算规则 | 已实现：`getTaskFirstTierRatio` 按条件值同档匹配、按秒兜底、无官方价不显示（`price.ts:697-736,878-913`、`discount-tag.tsx:58-86`） |
| H4 手动模型边界 | 已实现：`ChannelAutoModelListSyncEnabled:2073-2082` 需三重开关，未知值 fail-closed；`pruneHiddenUterRouteModels:963-995` 只标 review 不移除 |
| H5 人工配置保护 | 已实现：`OverwriteManual` 默认 false（`:347-349`），自动同步恒 false（`:2351`），跳过 `:522-527` + `manualModelPrice:1937-1952` |
| H6 自定义渠道隔离 | 部分实现：等效 Adapter 存在且分流，但无导出类型、无字段语义映射表 |
| H7 禁止虚假验证 | 部分实现：成本真值只用 `AmountUSD`（`upstream_monitor_billing.go:164-172`），拒绝 `prompt_tokens×单价` 估算（`upstream_monitor_cost.go:295-302`）；但无真实账户交叉验证，供应商发票恒 BLOCKED（`upstream_reconciliation.go:72`） |
| H8 单一价格真源 | 部分实现：有显示契约唯一与 owner 判定，但四类 PriceKind 无强约束、无写入主权守卫 |

### 5.2 对照决策 D1-D6

| 决策 | 建议 | 源码现状 | 差距 |
|---|---|---|---|
| D1 多维折扣 | 保留原角标 + 逐维详情 | 角标已实现；后端显示契约有逐维字段 | `official_verified` 前端仅类型声明（`types.ts:107,187`）无消费点；逐维折扣详情未落地 |
| D2 分组倍率拆分 | 拆分 upstream/user group ratio | 单一 `group_ratio` 多处复用 | **未实现** |
| D3 AST 暂不替换 | 先统一语义 | 现有表达式引擎 + 内部语义函数 | 无统一解析契约/语义测试集；`NOT_VERIFIED` |
| D4 前端影子比对后切换 | 先影子后后端唯一 | 比较完全在前端本地 | 无比较 API、无影子差异留痕；**未实现** |
| D5 缓存多维失效 | 来源/汇率/规则/发布版本失效 | 20s TTL + epoch（`pricing.go:193-201,219`、`model/pricing.go:284-293`） | 无 `fx_version`/`rule_version`/`source_hash` 驱动失效 |
| D6 两阶段原子发布 | staging + 按渠道批次 CAS | 有 CAS 事务（`uterroute_pricing_version.go:284-322`）与单条回滚 | `release_id`/`diff_json` 不存在，`STAGED` 常量从未写入（`:43`），无整版本回滚 |

### 5.3 对照 16 章验收标准（仅列未达标项）

- 官方价维度级证据、跨来源一致性、四状态统一：**未达标**（§3）。
- 真实采购成本与账单/余额独立对账：**未达标**——账单↔余额变化对账不存在（`upstream_monitor_billing.go:185` 只读 `SettledQuota`；`upstream*.go` 无 balance 逻辑），发票恒 `BLOCKED`（`upstream_reconciliation.go:72`）。
- 优特价显式 `base_price_kind`：**未达标**——basis 仅 `official/channel/current`（`channel_batch_pricing.go:19-24`）。
- 比较 API / 影子比对 / 四态展示：**未达标**（见 §5.2、§6）。
- 原子发布版本化：**未达标**（见 §5.2）。
- 监测逐维六态：**未达标**——维度仅 Score/Skipped、Probe 仅 Passed/Skipped（`upstream_monitor_types.go:115-133`），账单态 unverified/matched/mismatched（`:143-160`）。
- 测试与证据：**未达标**——本轮未执行任何测试；新增能力无对应测试文件。

### 5.4 对照 Phase 1-7 路线图（初始差距）

| Phase | 起点状态 |
|---|---|
| 1 价格类型与写入主权 | 需新建四类 PriceKind 常量、PriceWriteGuard、写入路径静态守卫；可复用 PricingOwner 判定与 `VerifyPricingRecordsBeforeWrite` |
| 2 官方价证据与来源治理 | 原厂门控/官网源已具备；需补维度级证据持久化、四状态机、跨来源一致性校验、preset 来源/审核字段 |
| 3 渠道报价与采购成本验证 | 等效 Adapter 与汇率公式已具备；需补字段语义映射表、别名 DERIVED 标记、账单↔余额对账（**需授权**） |
| 4 优特销售价与统一比较 | 销售价规则真源已具备；需补 base_price_kind、比较 API、影子比对、后端角标统一 |
| 5 自动更新与原子发布 | CAS 已具备；需补 staging/release_id/diff/整版本回滚、多维缓存失效 |
| 6 监测独立验证 | ratio 契约、usage 语义、成本真值、密钥守卫、预算节流已具备；需补余额对账、逐维六态、消除同源自证 |
| 7 全量回归与验收 | 测试文件已具规模，命令齐备；未执行，需按方案 14 章矩阵补新增能力用例 |

---

## 6. 阻塞项与风险（诚实状态）

1. **BLOCKED: AUTHORIZATION_REQUIRED** — 真实上游账户余额、账单行、调用后余额变化的交叉验证。当前源码只读 `SettledQuota` 与 `billing_cost_breakdowns`，无 provider 余额接口对账；无真实凭据时不得宣称 `VERIFIED`。
2. **NOT_VERIFIED** — 方案中关于"已实现"的历史描述（旧基线 `PHASE-00-BASELINE.md`）未继承；本轮仅核实上列路径。
3. **NOT_EXECUTED** — 全部 Go/前端测试与门禁命令。旧基线中 `GOWORK=off go test ./...` exit 0 等结论针对旧提交，不代表当前 HEAD。
4. **口径冲突** — 测试命令 `bun test` vs `vitest run`；需用户裁决后更新项目记忆。
5. **源码缺口风险** — 官方目录路径直写销售价（`bailian_provider.go:668,830`）、别名派生价无 UNVERIFIED 标记（`uterapi_catalog.go:611-619`）、`group_ratio` 跨层复用，均属方案明令禁止行为。
6. **并发会话风险** — 工作区有大量未提交改动；后续任何修改须先 `git status` 核对，禁 `git add -A`，提交后核对 `git show` 仅含预期文件。

---

## 7. 下一步（等待用户确认）

本报告仅完成 Phase 0 只读核实。**未进入 Phase 1，未改动任何代码**。建议确认顺序：

1. 确认本报告作为 v2.0 定稿的实施基线（尤其 §5 差距清单与 §6 阻塞项）。
2. 裁决测试命令口径（`vitest run` 是否为唯一真源）。
3. 明确 Phase 3/6 真实账户与账单授权范围；无授权则按方案标记 BLOCKED，不伪造验证。
4. 授权后按 Phase 1 → 7 逐阶段实施，每阶段单独交付证据与门禁结果。

最终状态：**PARTIALLY_VERIFIED**（源码核实完成，测试未执行，真实验证受阻）。不得表述为"定价治理已完成"。
