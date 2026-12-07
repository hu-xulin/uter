# Uter Route 按 Uter.api 标准全链路改造方案

- 日期：2026-12-07 02:45 CST；更新：2026-12-07 03:07 CST（四项确认落地 + 最简路径）
- 口径：用户已确认 **全链路对齐 Uter.api + 彻底退役 Uter Route 专用能力 + 交付方案与可视化**
- 四项确认（2026-12-07 03:00）：① 上游 Dreamrouter.ai；② 充值成本率 68.86 元=10 美元即 6.886；③ provider 全量迁移授权；④ 接受退役后无独立快照/历史价
- 性质：**方案设计，本轮不改任何业务代码、不提交、不推送、不写库**
- 目标渠道：Uter Route（类型 65）→ 对齐 Uter.api（类型 64 / `uterapi` catalog key）
- 权威依据：`AGENTS.md`、`.agents/context/PROJECT-CONTEXT.md`、源码实测（见文末证据表）

## 0. 结论先行

**可以改，但存在一个必须先决策的硬前提，且"彻底退役"意味着一次高风险计费口径迁移。**

1. **硬前提（阶段 0 必须拍板）**：Uter.api 标准的地基是「每渠道 API key → Bearer 认证拉取账户级文档 → 按 key 校验组授权 → 多 key 一致性 → 只能授权模型可计费」。而 Uter Route 当前是**公开、无 key、无授权维度**的 `/api/pricing` 快照。若上游不提供 per-key 认证文档，则"组授权、key 健康、多 key 一致性"这三层无法 1:1 复刻，只能用「公开快照 + 渠道静态配置组」近似替代。**这不是代码问题，是上游契约问题，必须先确认。**
2. **改造本质**：把 Uter Route 从「独立快照 + 自动组链 + 参考价门禁 + 自有版本提交」整套专用体系，切换为 Uter.api 的「generic 文档解析 + 权威官方参考链注入 + 组倍率 + 充值成本率÷汇率 + 采购合同 + 版本 CAS」。
3. **风险等级：高**。涉及计费口径（售价来源、组折扣、FX 换算）、历史价格行迁移、渠道激活门禁。必须分阶段、每阶段先写回归测试、逐阶段验收，禁止一次性大爆炸切换。

## 1. 目标态：Uter.api 标准到底是一套什么

按源码实测，Uter.api 标准由 7 层构成，缺一层都不算"完全对齐"：

| 层 | Uter.api 标准做法 | 核心函数 |
| --- | --- | --- |
| L1 数据源 | per-key `Bearer` 认证拉账户级文档；多 key 必须组一致 | `fetchUterAPIPricingPayloads` / `validateUterAPIGroupConsistency` |
| L2 授权 | 按所选组 `enable_groups` 判定模型是否可计费；失去授权即 `needs_review` | `fetchUterAPIAuthorizedCatalog` / `authorizedUterAPIModelSet` |
| L3 官方价 | 网关自称的 official 金额一律降级为渠道价；Tiers 只由独立参考链（厂商页 > models.dev > LiteLLM）注入，带 provenance | `rewriteGatewayOfficialPrice` / `applyAuthoritativeOfficialReference` |
| L4 渠道价 | 上游一切金额写 `ChannelPrice`（CHANNEL_QUOTE/CHANNEL_RATIO/BILLING_EXPRESSION）；比率按 `ratio×1e6/quotaPerUnit` 换算 | `genericOfficialPricing` |
| L5 折扣与 FX | 组倍率 `applyGroupRatioToRecord`；充值美元按 `充值成本率÷USD汇率` 转真实 USD（只缩放渠道价，官方价不动） | `applyGroupRatioToRecord` / `applyUterAPICreditExchangeRate` |
| L6 采购合同 | `(官方表达式×FX因子)×组倍率` 写 `PurchasePricing`，`Verified=false` 待人工确认；与渠道价同因子 | `attachUterAPICreditGroupPurchaseCost` |
| L7 版本与门禁 | 二次校验（新 context 重算逐行比对）+ 身份 CAS（key/组/endpoint）+ 组 option 同事务 + PricingRelease 账本；刷新路径不重算售价，售价由 operator 批量规则唯一生成 | `VerifyAndFilterPricingRecords` / `AssertPricingIdentityCurrent` / `CommitAutomaticPricingVersionWithOptions` |

## 2. 现状 vs 目标：逐环节差异对照

| 环节 | Uter Route 现状（类型 65） | Uter.api 标准（类型 64） | 改造动作 |
| --- | --- | --- | --- |
| 数据源 | 公开 `GET /api/pricing`，无 key、无认证 | `Bearer key` 账户级文档，多 key 一致 | **前提决策**：上游是否提供认证文档 |
| 分组来源 | `AutoGroups ∩ EnableGroups` 自动链 + 每渠道 `UterRouteDiscountGroup` option | 每渠道 `GenericUpstreamBillingGroup`，随 key 授权校验 | 退役自动组链，改用显式组 + 授权校验 |
| 官方价身份 | 函数内仍构造 official tier，靠 WIP `defer Tiers=nil` 清空 | 上游金额先写 ChannelPrice，再 `applyAuthoritativeOfficialReference` 从独立链注入 Tiers | 对齐：删掉内部官方 tier 构造，统一走参考链 |
| 渠道价换算 | 比率 `×2`（硬编码 `$2/1M`）或表达式系数 | 比率 `×1e6/quotaPerUnit`（用实例 quota 基准） | 对齐：改用 quota 基准，杜绝硬编码 2 |
| 折扣实现 | `scaleUpstreamPriceLine` / `scaleBillingExprByFactor` × 组折扣 | `applyGroupRatioToRecord` | 统一到 generic 的组倍率函数 |
| FX 换算 | **无** | `充值成本率÷USD汇率`，只缩放渠道价 | 新增（若 Uter Route 上游也以充值美元计价） |
| 参考价门禁 | `REFERENCE_PRICE_BILLING_NOT_AUTHORIZED` 显式授权开关 | 无此开关，改由「独立参考链 provenance + 二次校验 + 身份 CAS」把关 | 退役专用开关，用标准门禁 |
| 优特价派生 | 同步时 `uterRouteChannelExpressionPricing` 直接派生 | 创建时派生（deriveSalePrice=true），**刷新时不重算售价** | 对齐：刷新路径停写售价 |
| 采购合同 | 无独立写入（折扣信息塞在 internal） | `PurchasePricing` 独立写入，`Verified=false` | 新增 |
| 二次校验 | `VerifyAndFilterPricingRecords`（provider 解析器重算） | 同函数 + 新 context + 授权重算 | 对齐重算口径 |
| 版本提交 | `CommitUterRoutePricingVersionWithIdentity` | `CommitAutomaticPricingVersionWithOptions` + IdentityCommit hook | 退役专用提交，统一版本 CAS |
| 隐藏模型 | `pruneHiddenUterRouteModels` 标 needs_review | 失去授权即 needs_review | 语义合并 |
| 计费身份 | provider=`uterroute` | provider=`uterapi` | 迁移（需数据迁移） |
| 前端 | `uterroute-channel-panel.tsx` + `lib/uterroute.ts` + 专用 prefill | 通用渠道面板 | 退役专用 UI |

## 3. 阶段 0：硬前提已全部确认（2026-12-07 03:00）

### 3.1 上游契约（已核实：Dreamrouter.ai）
- **实测来源**：`https://dreamrouter.ai/docs`（官方文档）、`https://api.dreamrouter.ai/api/pricing`（实测抓取）、`https://api.dreamrouter.ai/v1/models`（实测）。
- **认证文档**：**有**。官方文档明确 Base URL `https://api.dreamrouter.ai`、API Key `sk-` 64 位；OpenAI/Responses 用 `Authorization: Bearer <key>`，Claude 用 `x-api-key`，Gemini 用 `x-goog-api-key`。FAQ 含 "403 model not authorized"——token 有 allowed models 范围。→ **L1 的 per-key 认证存在**。
- **定价端点**：`/api/pricing` **公开无 key 也返回 200**（37108 字节，85 个模型），假 Bearer key 同样 200。带不带 key 内容一致。顶层字段：`auto_groups`/`data`/`group_ratio`（45 组）/`usable_group`/`enable_groups`/`billing_expr`/`pricing_version`/`vendors`。与 Uter.api 的 `GenericPricingPayload` **字段完全兼容**。
- **group 参数无效**：`?group=claude/default/openai/svip` 返回的 `model_ratio` 完全相同——所有折扣信息在 `group_ratio` 映射中，不在 URL 参数里。→ **L1/L2 可复刻**：组倍率取 `group_ratio[group]`，授权模型集取每条 `enable_groups ∩ group`。
- **`quota_per_unit` 缺失（关键）**：顶层与条目均无该字段。`genericQuotaPerUnit` 返回 0 → `genericOfficialPricing` 走 `RATIO_ONLY` + `NeedsReview=true`（`RATIO_BASIS_UNKNOWN`），**算不出 USD 价、无法自动计费**。必须注入基准（Uter Route 现状硬编码 ×2 等价 quotaPerUnit=500000）。
- **结论**：选项 A（真·全链路对齐）基本成立；唯一缺口是 `quota_per_unit`，需显式注入，不能指望上游提供。

### 3.2 存量数据迁移（已授权：全量）
- 用户已授权 provider 从 `uterroute` **全量迁移**到 `uterapi`，不做灰度。
- 迁移前仍需备份 `one-api.db` 并预演；`provider` 字段与版本账本一并重写。
- 注意：若采用第 8 节"新建类型 64 渠道"路径，则**无需迁移存量行**——旧渠道停用/删除即可，存量账单行保留作为历史。

### 3.3 充值成本率与汇率口径（已确认：含，6.886）
- 用户确认：Uter Route 上游金额**含充值成本率**，按 `68.86 元 = 10 美元` 计算，即 **6.886 元/额度美元**。
- 现有 `UterAPICreditPurchaseCostRate` 是**全局单例 option**（默认 1.0304，专为 xxapi.ai 设计），`applyUterAPICreditExchangeRate` 对所有类型 64 渠道无条件套用。
- **硬冲突**：若直接用全局 1.0304，DreamRouter 渠道价 = 面值 ×(1.0304÷7.3)，正确应为 ×(6.886÷7.3)，**低估约 6.68 倍**；改全局值又会污染现有 Uter.api 渠道。
- **必须改造**：成本率改为按渠道/provider 配置（per-channel option 或 provider 维度 map），与 `USDExchangeRate` 分开；FX 因子公式不变（`costRate ÷ rate`），只换 costRate 来源。

## 4. 分阶段实施顺序（每阶段先写回归测试再改代码）

### 阶段 1 — 价格身份隔离（低风险，可独立上线）
- **目标**：Uter Route 渠道行官方价字段只由独立参考链注入；上游一切金额只在 `ChannelPrice`。
- **落地当前已存在的 WIP**：`service/upstream_uterroute.go` 的 `defer func(){view.Tiers=nil}()`，并彻底删除函数内 `official` tier 构造分支（`uterRouteOfficialTierFromUnits`、`upsertOfficialTier` 相关）。
- **改动文件**：`service/upstream_uterroute.go`、`controller/channel_pricing_display_enrich.go`。
- **回归**：`service/uterroute_official_dimensions_test.go`、`controller/channel_pricing_display_enrich_test.go`、新增"UterRoute 行 Tiers 恒空 + 参考链注入后非空"用例。
- **验收**：Uter Route 渠道在定价页的官方价 = 全局官方价，与 Uter.api 同模型一致；渠道价不受影响。

### 阶段 2 — 渠道价换算口径对齐
- **目标**：比率换算从硬编码 `×2` 改为 `×1e6/quotaPerUnit`；组折扣统一走 `applyGroupRatioToRecord`；若需 FX 则接入 `applyUterAPICreditExchangeRate`。
- **改动文件**：`service/upstream_uterroute.go`（`uterRouteOfficialLine`/`resolveBatchBasePriceWithReferences` 比率分支）、复用 `service/generic_upstream_pricing.go` 组倍率函数。
- **回归**：新增"quota 基准非 500000 时渠道价正确"用例（防硬编码 2 复发）、"组倍率与 Uter.api 同值"对照用例。
- **验收**：同一模型在 Uter Route 与 Uter.api 渠道的渠道价口径一致（排除各自折扣差异）。

### 阶段 3 — 优特价派生路径对齐
- **目标**：创建时派生售价（参考链表达式或 generic 表达式），刷新时不重算售价；售价由 operator 批量规则唯一生成。
- **改动文件**：`service/uterroute_upstream_task.go`、`service/uterroute_sync_saleprice`（如存在）、`service/channel_batch_pricing.go`（统一 `realChannelExprFactor`）。
- **回归**：新增"刷新不改 InternalPricing / 创建派生 InternalPricing"用例。
- **验收**：周期性同步后售价不漂移；批量规则仍是唯一售价写入者。

### 阶段 4 — 采购合同写入
- **目标**：`(官方表达式×FX)×组倍率` 写 `PurchasePricing`，`Verified=false`，与渠道价同因子。
- **改动文件**：复用 `service/uterapi_credit_exchange_rate.go::attachUterAPICreditGroupPurchaseCost`，为 UterRoute 提供入口。
- **回归**："采购价与渠道价逐维一致""FX 非法 fail-closed"用例。

### 阶段 5 — 同步编排与门禁对齐
- **目标**：切换到 `VerifyAndFilterPricingRecords` 二次校验 + `AssertPricingIdentityCurrent` 身份 CAS + `CommitAutomaticPricingVersionWithOptions` 版本提交 + 组 option 同事务。
- **改动文件**：`service/generic_upstream_pricing.go`（统一编排入口）、退役 `service/uterroute_pricing_version.go` / `uterroute_pricing_version_commit.go` / `uterroute_snapshot_history_tx.go` 的专用提交。
- **回归**：复用 Uter.api 的 `uterapi_*_test.go` 门禁套件，参数化为两种 provider。

### 阶段 6 — 计费身份与数据迁移
- **目标**：provider 从 `uterroute` 迁移到 `uterapi`；存量价格行迁移；`UpstreamCatalogProviderForChannel`/`ChannelPricingIdentityForRequest` 移除 UterRoute 专用分支。
- **改动文件**：`service/upstream_capability.go`、`model/channel_model_pricing.go`、`controller/channel_price_preview.go`、`service/channel_pricing_update_now.go`。
- **迁移**：备份库 → 写迁移脚本（重写 provider 字段 + 版本账本）→ 预演 → 灰度 → 全量。
- **回归**：全链路计费用例（选价 Identity 精确命中），对比迁移前后账单。

### 阶段 7 — 彻底退役专用代码与前端
- **目标**：删除 UterRoute 专用快照、自动组链、参考价门禁、专用版本、专用面板。
- **删除/改造文件**（Go）：`service/upstream_uterroute.go`（保留必要 catalog 别名或删除）、`uterroute_catalog_membership.go`、`uterroute_legacy_reference.go`、`uterroute_manual_reprice.go`、`uterroute_pricing_expr.go`、`uterroute_pricing_version*.go`、`uterroute_snapshot_history_tx.go`、`uterroute_upstream_task.go`、`uterroute_drift_alert.go`、`controller/channel_uterroute_edit.go`。
- **前端**：`web/src/features/channels/components/uterroute-channel-panel.tsx`、`web/src/features/channels/lib/uterroute.ts`、相关 prefill/config 分支；`model-card.tsx`/`price.ts`/`dynamic-price.ts` 中的 `uterroute` 特判。
- **回归**：全量 `go build ./...`、`go test ./...`、`bun run typecheck|lint|test|lint:design:strict|i18n:check`、`./scripts/verify-all.sh`。

## 5. 风险门禁清单

1. **计费口径高风险**：任何阶段上线前，`service/` 全量测试 + 计费四级链专项测试必须通过；禁止跳过失败用例。
2. **回归测试先行**：每个改动点先写红→绿用例（用户既定工作流：tsgo + oxlint / go test -count=1）。
3. **并发 WIP 隔离**：当前工作区有大量并发改动（含本次梳理涉及的 WIP），改造期间必须按 mtime + diff 锁定本次改动范围，禁止混入他人 WIP。
4. **数据备份**：阶段 6 迁移前备份 `one-api.db`；保留回滚快照。
5. **授权与生产写入**：生产库写入、渠道激活、真实支付一律需你逐次授权；本方案不含任何生产写操作。
6. **i18n 门禁**：若新增/删除 UI 文案，七语言（en/zh/zh-TW/fr/ru/ja/vi）同步，`bun run lint` + `i18n:check` 通过。
7. **禁止 weaken**：不得为让测试通过而删测试、放宽 fail-closed 门禁或绕过版权头钩子。

## 6. 需你确认的事项（按优先级）

1. **P0**：阶段 3.1 上游契约——Uter Route 能否提供 per-key 认证文档？（决定真对齐 vs 受限对齐）
2. **P0**：阶段 3.3 Uter Route 上游金额是否已含充值成本率？（决定是否引入 FX 换算）
3. **P1**：阶段 3.2 存量数据迁移是否授权？灰度还是全量？
4. **P1**：是否接受"彻底退役"后 Uter Route 不再有独立快照/历史价（功能减少）？

## 7. 证据（源码定位）

| 主题 | 文件:行 |
| --- | --- |
| Uter Route 公开无 key 抓取 | `service/upstream_uterroute.go:1090-1112` |
| Uter.api Bearer 认证抓取 | `service/uterapi_catalog.go:149`、`service/uterapi_authorization.go:84` |
| 网关官方价降级 | `service/generic_upstream_pricing.go:967-983` |
| 独立参考链注入 Tiers | `service/generic_upstream_pricing.go:545-602` |
| Uter.api 渠道价解析（比率×1e6/quota） | `service/generic_upstream_pricing.go:985-1147` |
| 记录构建与售价派生 | `service/generic_upstream_pricing.go:695-797` |
| 组倍率 + FX + 采购合同 | `service/generic_upstream_pricing.go:1782-1864`、`service/uterapi_credit_exchange_rate.go:55-129` |
| Uter.api 同步编排与门禁 | `service/uterapi_catalog.go:257-577` |
| 即时更新分派 | `service/channel_pricing_update_now.go:45-90` |
| 预览分派 | `service/channel_price_preview.go:95-145` |
| 计费身份 provider 选择 | `service/upstream_capability.go:120-156` |
| UterRoute 专用耦合点（15 个 Go 文件） | 见第 4 节与横向排查 |
| 当前官方价清空 WIP | `service/upstream_uterroute.go:1853-1859`（未提交） |
| Dreamrouter 官方文档（per-key Bearer + token 授权） | `https://dreamrouter.ai/docs`（实测 2026-12-07） |
| `/api/pricing` 公开 / group_ratio 45 组 / 无 quota_per_unit | `https://api.dreamrouter.ai/api/pricing`（实测 2026-12-07） |
| A/B 实测：无 key 与假 Bearer key 均 200，内容一致 | 同上（curl 实测） |
| FX 全局单例成本率 | `setting/operation_setting/payment_setting.go:214-247`、`service/uterapi_credit_exchange_rate.go:55-72` |
| quota 缺失走 RATIO_ONLY needs_review | `service/generic_upstream_pricing.go:1112-1128` |
| Uter.api 分派条件 | `service/generic_upstream_pricing.go:1151`（`Type==UterAPI \|\| IsUterAPIHost`） |
| 即时更新分派顺序（类型 65 优先） | `service/channel_pricing_update_now.go:56-88` |
| 计费读侧身份按类型硬编码 | `service/upstream_capability.go:139-158` |

## 8. 两条落地路径对比（2026-12-07 03:07 新增）

用户提出："UterRoute 仍是自定义渠道，但代码和流程走 Uter.api，只填 Uter Route 参数即可？"以及更早的"直接用 Uter.api 创建渠道是否免迁移免写码？"

### 8.1 结论：能免迁移，但免不了写代码；保持类型 65 反而比新建类型 64 更费力

| 路径 | 分派是否自动 | 身份一致性 | 必须改的代码点 | 存量迁移 |
|---|---|---|---|---|
| **A. 新建类型 64 渠道**（推荐） | 是。`isUterAPIPricingChannel` 对类型 64 恒真 | 写侧 `uterapi` / 读侧 `ChannelPricingIdentityForRequest(64)` = `uterapi`，天然一致 | 3 个适配点（见 8.2） | 免：旧 65 渠道停用/删除，存量账单保留 |
| **B. 保持类型 65 但走 Uter.api** | 否。`channel_pricing_update_now.go:56` 类型 65 优先命中 UterRoute 分支 | 冲突：读侧按类型 65 恒返回 `uterroute`，写侧 Uter.api 落 `uterapi`，选价精确匹配失败 | 4 处身份映射 + 分派顺序 + 3 个适配点 + 前端面板 | 仍需处理旧数据 |

### 8.2 三个必须改的适配点（两条路径共通）

1. **成本率 per-provider**（P0）：`UterAPICreditPurchaseCostRate` 从全局单例改为按 provider/渠道取值；DreamRouter=6.886，xxapi.ai 保持 1.0304。公式 `factor=costRate/rate` 不变。
2. **注入 `quota_per_unit=500000`**（P0）：在 Uter.api 解析路径为缺失该字段的 payload 提供基准（Uter Route 现状 `$2/1M at ratio 1` 即等价 500000），否则全部 `needs_review`。
3. **配置有效 DreamRouter API key**（P1）：`fetchUterAPIAuthorizedCatalog` / `AuthorizedUterAPIModels` / `RefreshUterAPIChannelPricing` 均要求 `len(keys)>0`；公开 `/api/pricing` 无 key 可拉，但授权发现链需要 key。key 存 System Settings 凭证槽，不下发浏览器。

### 8.3 推荐执行顺序（路径 A）

1. 改 8.2 三点，各写红→绿回归测试（成本率按 provider 取、quota 注入、空 key fail-closed）。
2. 新建类型 64 渠道填 `https://api.dreamrouter.ai` + group；预览页核对渠道价 = 面值 ×(6.886÷7.3)×group_ratio。
3. 确认计费命中 `provider=uterapi` 价格行；停用/删除旧类型 65 渠道。
4. 原第 4–7 阶段（退役专用代码、前端面板）可按用户此前"彻底退役"口径继续执行，但**不再阻塞新渠道上线**。

### 8.4 补充：保留类型 65 + 复制 Uter.api 代码（方案 C）vs 参数化复用（方案 D）

用户追问："保留 UterRoute 自定义渠道，把 Uter.api 代码复制一份给 UterRoute 再调整即可？"

- **方向可行**：复制后写侧可落 `uterroute`、读侧类型 65 天然返回 `uterroute`，身份一致、免数据迁移、免改分派顺序。比 8.1 的路径 B 更优。
- **但不推荐物理复制**：Uter.api 链路共 6 个文件约 3785 行（`generic_upstream_pricing.go` 1929、`uterapi_catalog.go` 695、`uterapi_authorization.go` 360、`uterapi_credit_exchange_rate.go` 274、`uterapi_price_preview.go` 266、`uterapi_upstream_task.go` 261），另有 31 处配置键引用（`UterAPIUpstreamBaseURL`/`UterAPICreditPurchaseCostRate`/`GenericUpstreamBillingGroup` 等）+ 约 30 处 `uterapi` 硬编码需逐一改成 `uterroute`。物理复制后两份代码永久分叉：每次 bug 修复、门禁加固、测试更新都要做两遍，Uter.api 侧的正确修复极易遗漏在副本中——这正是项目红线反复强调的"同类问题一次找全修完"的反面。
- **推荐方案 D（参数化复用）**：核心引擎 `GenericChannelPricingRecords(..., providerID ...string)` / `GenericChannelPricingRecordsWithMapping(..., providerID string)` **本就把 providerID 作为参数**，且 `genericPricingRecordSource(providerID)` 会生成 `<provider>:/api/pricing`。只需：
  1. 把 UterRoute 的分派指向复用引擎，传 `providerID="uterroute"`（写侧落库即 `uterroute`）；
  2. 给三个适配点按 provider 取值（成本率 6.886 vs 1.0304、quota 基准注入、key 来源）；
  3. 保留类型 65 渠道身份不变——读侧 `ChannelPricingIdentityForRequest(65,...)` 天然返回 `uterroute`，无需迁移、无需改分派顺序。
- **结论**：想保 UterRoute 自定义渠道身份 → 走方案 D；想最省事 → 走 8.1 路径 A（新建类型 64）。两条路都共享同一套引擎与三个适配点，只是 provider 标签与渠道类型不同；**不要物理复制代码**。

## 9. 参考现有"渠道类型复用范式"后的收敛（2026-12-07 03:14 新增）

用户提示参考 1↔57、60↔58 的类型复用实现。核查后确认仓库已有三套成熟范式，且 **64↔65 的传输层早已 100% 复用**——这把方案 D 进一步简化。

### 9.1 四对类型的真实关系（源码证据）

| 类型对 | 关系 | 复用机制 | 证据 |
|---|---|---|---|
| 1 OpenAI ↔ 57 Codex | 独立 adaptor | **委托复用**：Codex 独立 struct，Responses 流式/非流式/compact 三个 handler 委托 `openai` 包；APIType 独立=`APITypeCodex`，仅能力层 `SupportsResponsesCompact` 归一组 | `relay/channel/codex/adaptor.go:123-128`；`common/api_type.go:76-77,103-113` |
| 60 Uter ↔ 58 AdvancedCustom | 两个不同族 | **归类归一**：58/62/63 经 `IsAdvancedCustomChannelType` 归一到同一 `APITypeAdvancedCustom`；60 本身是**常量别名** `ChannelTypeNewAPI = ChannelTypeUter` | `constant/channel.go:60,105-115`；`common/api_type.go:78-84` |
| 64 Uter.api ↔ 65 UterRoute | APIType 完全别名 | **传输层已复用**：`APITypeUterAPI = APITypeUterRoute = APITypeUter = APITypeNewAPI`，adaptor 工厂同一个 `case APITypeUter` → `&Uter.Adaptor{}` | `constant/api_type.go:51-60`；`relay/relay_adaptor.go:128` |

### 9.2 决定性结论：传输层已复用，只差定价层一个归类 helper

- **传输层（relay）**：64/65/60 三者 APIType 数值相同，共用同一 relay adaptor。请求转发、协议转换、响应处理**无需任何改造**。
- **定价层（catalog）**：分派靠单个 helper `isUterAPIPricingChannel`，当前定义为 `channel.Type == ChannelTypeUterAPI || IsUterAPIHost(baseURL)`（`service/generic_upstream_pricing.go:1151-1154`），被 7 处调用（preview / update_now / autoverify / upstream_task / 引擎内部等）。65 目前**不在**该 helper 中，故走独立 UterRoute 分支。
- **写侧 providerID 已参数化**：`GenericChannelPricingRecords(..., providerID ...string)`、`GenericChannelPricingRecordsWithMapping(..., providerID string)`，`genericPricingRecordSource(providerID)` 生成 `<provider>:/api/pricing`（`service/generic_upstream_pricing.go:360-379,695-702`）。65 落库身份可控，无需改引擎。

### 9.3 方案 D 收敛版（推荐，改动量最小）

按"归类归一"范式（照搬 58/62/63 的做法），把 65 并入既有 Uter.api 定价链：

1. **扩展归类 helper**（1 处）：`isUterAPIPricingChannel` 增加 `|| channel.Type == ChannelTypeUterRoute`，让 65 走 Uter.api 同步引擎；配套 `channel_pricing_update_now.go:78` 的分派 case 相应调整。
2. **provider 身份统一**（读侧几处）：`UpstreamCatalogProviderForChannel` / `ChannelPricingIdentityForRequest` 中 65 的 `uterroute` 分支改为 `uterapi`（`service/upstream_capability.go:120,139`）——与用户已授权的"provider 全量迁移到 uterapi"一致；此时 65 是纯品牌渠道类型，价格身份并入 `uterapi`。
3. **三个适配点**（8.2 已述，共通）：成本率按 provider 取 6.886、注入 `quota_per_unit=500000`、配置有效 key。
4. **退役 UterRoute 专用定价链路**（用户已授权）：`upstream_uterroute.go` 等专用快照/门禁/版本逻辑可停调用；保留品牌展示。

收益：无需复制 3785 行、无需新建渠道、无需改传输层、免数据迁移（读侧统一改 `uterapi` 后存量行 provider 也统一）；core 引擎零改动，仅扩展一个归类 helper + 读侧身份映射 + 三个适配点。

### 9.4 与路径 A（新建类型 64）的最终取舍

- 两条路现在都只需"三个适配点"，差异收敛为**品牌呈现与渠道类型**：
  - **路径 A**：新建 64 渠道，`api.dreamrouter.ai`，旧 65 停用；界面显示 "Uter.api"。
  - **方案 D 收敛版**：保留 65 自定义渠道（显示 "Uter Route"），扩展归类 helper 并入 Uter.api 引擎，价格身份 `uterapi`。
- 若用户希望**界面上保留 Uter Route 品牌身份** → 选方案 D 收敛版；若不介意显示为 Uter.api → 选路径 A（改动最少、无需动身份映射）。
