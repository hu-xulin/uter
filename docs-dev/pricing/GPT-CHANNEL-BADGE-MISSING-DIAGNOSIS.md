# 定价页 GPT-Pro / GPT-Max / GPT-Ultra 渠道角标未显示 —— 根因诊断与修复方案

> 状态：**待决策**。本文只做根因定位与方案设计，**未修改任何业务代码、未审批 pending review、未改数据库、未重启服务**。
> 证据基线：工作树 `main`，仅 `VERSION` 为并发会话改动；数据库 `/Users/lincolnhu/uter/one-api.db` 全程 `sqlite3 -readonly`；治理状态 `./uap status` exit 0（`IMPLEMENTED_NOT_VERIFIED`，0/606 requirements verified）。
> 调研日期：2026-12-06。

---

## 0. 结论先行（决策摘要）

**现象不是全部 GPT 模型角标缺失，而是每个 GPT 渠道 10 个模型中 7 个缺失、3 个正常。**

| 渠道 | ID | VERIFIED / 角标正常 | NEEDS_REVIEW / 角标隐藏 |
|---|---|---|---|
| GPT-Pro | 1457 | gpt-6-luna、gpt-6.2-astra、gpt-6.2-sol | gpt-5.6-luna、gpt-5.6-sol、gpt-5.6-terra、gpt-6-astra、gpt-6-sol、gpt-6.1-sol、gpt-6.1-terra |
| GPT-Max | 1458 | 同上 3 个 | 同上 7 个 |
| GPT-Ultra | 1459 | 同上 3 个 | 同上 7 个 |

**根因（一句话）**：这 7 个模型的价格行虽然 `pricing_status=configured`、渠道售价已落库，但其**官方价证据状态** `normalized_pricing.verification_status=NEEDS_REVIEW`、`freshness_state=STALE`、`needs_review=1`，不满足唯一官方价门控 `OfficialPriceCurrentVerified`；后端统一比较接口据此把 `badge.visible=false`，前端 `DiscountTag` 按设计静默返回 `null`。**这是 fail-closed 的证据状态门控，不是角标算法错误、不是渲染组件坏了、也不是渠道名映射错误。**

**证据状态的直接原因（关键新证据）**：按 `source_url` 分组实测，7 个 NEEDS_REVIEW 模型的官方来源全部指向厂商**总定价页** `https://developers.openai.com/api/docs/pricing.md`，而 3 个 VERIFIED 模型指向**模型级详情页** `https://developers.openai.com/api/docs/models/<model>.md`（如 `gpt-6-luna.md`、`gpt-6.2-astra.md`）。总定价页无法提供「该模型一手价格」的独立证据，因此被 `channelOfficialReferenceAvailable` / `OfficialPriceCurrentVerified` 判为非权威；详情页通过。这与项目既有事实一致：详情条目整体替换同来源总表同名项、只有已抓到详情页的模型（Anthropic/OpenAI/Gemini 部分）能拿到全量维度验证。

**为什么证据会变成 NEEDS_REVIEW/STALE（上游根因）**：根因是**官方价证据批次未刷新**——这 7 个模型的 `normalized_pricing` 停留在 `NEEDS_REVIEW/STALE`（典型为官方缓存写维度证据未随批量创建刷新）。经全量交叉验证，**这与 `channel_pricing_review` 的 pending 条目不是因果关系**：7 个 NEEDS_REVIEW 模型中每渠道只有 `gpt-5.6-luna` 一条 pending review（1/7），而有 pending review 的 `gpt-6-luna` 反而处于 `VERIFIED/CURRENT_VERIFIED`。

**并行的独立缺陷（不是本次角标缺失的直接原因，但必须一并修）**：同批创建的 Uter.api 渠道在 2026-12-06 同步时检测到 `primary_price_usd` 的 **1900% / 2400% 假性涨幅**（`old=0.00616 → new=0.1232` 为 20 倍，`old=0.01232 → new=0.308` 为 25 倍）。来源是把**已乘分组倍率的上游表达式价**与**批量定价基于官方价重算的售价**当成同一字段 `primary_price_usd` 比较。它产生 6 条 pending review，但只与 1/7 的 NEEDS_REVIEW 模型重合，**不能解释另外 6 个模型的证据状态**。

**修复分两层，需用户拍板**：
- **P0（数据/运营层，无需改代码）**：对三渠道重跑官方证据刷新 / 手动自动更新，使 7 个 NEEDS_REVIEW 模型的证据升级为 `VERIFIED/CURRENT_VERIFIED`。同时复核 6 条假性 pending review 并按运营判断处理（建议 `reject`；拒绝的是「按假涨幅重定价」，**不影响已落库的渠道售价**）。此项涉及运营数据决策，**未获授权不得执行**。
- **P0（代码层，源头修复）**：修正 `genericPrimaryPriceUSD` / `genericPriceChanges` 的口径混用——比较双方必须同为「上游原始报价」或同为「归一化官方价」，禁止跨口径比对；并给 `BuildChannelPricingReviews` 增加倍数级异常（≥10×）的 `SUSPECT_UNIT_MISMATCH` 分类，避免把一个数量级错误走成需要人工逐条审批的变更。

> 重要边界（三层数据必须分开，不可互相推导）：
> ① `channel_model_pricing.pricing_status` DB 列全为 `configured`；
> ② `channel_pricing_review` pending 每渠道 2 条（gpt-5.6-luna、gpt-6-luna）；
> ③ `normalized_pricing.verification_status / freshness_state` 每渠道 7 NEEDS_REVIEW/STALE + 3 VERIFIED/CURRENT_VERIFIED。
> **真正驱动角标门控的是③**。只处理②的 pending review 不能恢复另外 6 个模型的角标；只刷新③而不处理②，则假涨幅仍会在下次同步触发错误审批。两者都要处理。

---

## 1. 现象与复现

### 1.1 用户报告
> 定价页 GPT-Pro、GPT-Max、GPT-Ultra 渠道角标未显示。

### 1.2 可验证事实（只读实测）

数据库 `one-api.db`（只读）：

```sql
-- 三渠道价格行：pricing_status 全部 configured，售价已落库
SELECT channel_id, model_name, pricing_status, lifecycle_status
FROM channel_model_pricing WHERE channel_id IN (1457,1458,1459);
-- 30 行全部：configured / ACTIVE

-- 但官方价证据状态：每渠道 3 VERIFIED + 7 NEEDS_REVIEW/STALE
SELECT model_name,
       json_extract(normalized_pricing,'$.verification_status'),
       json_extract(normalized_pricing,'$.freshness_state'),
       json_extract(normalized_pricing,'$.needs_review'),
       json_extract(normalized_pricing,'$.source_url')
FROM channel_model_pricing WHERE channel_id=1457;
-- 7 个 NEEDS_REVIEW/STALE/needs_review=1 → source_url 均为
--   https://developers.openai.com/api/docs/pricing.md（厂商总定价页）
-- 3 个 VERIFIED/CURRENT_VERIFIED → source_url 均为
--   https://developers.openai.com/api/docs/models/<model>.md（模型详情页）
-- gpt-6-luna          VERIFIED      CURRENT_VERIFIED
-- gpt-6.2-astra       VERIFIED      CURRENT_VERIFIED
-- gpt-6.2-sol         VERIFIED      CURRENT_VERIFIED
-- 其余 7 个            NEEDS_REVIEW  STALE

-- 定价审批表：每渠道 2 条 pending 假涨幅
SELECT model_name, old, new, percent, status
FROM channel_pricing_review WHERE channel_id IN (1457,1458,1459);
-- gpt-6-luna    0.00616083707025411 → 0.123216741405082   1900%  pending
-- gpt-5.6-luna  0.0123216741405082  → 0.308041853512706  2400%  pending
-- （1458/1459 同模型同倍率，绝对值按 0.3/0.4 缩放）
```

`old/new` 倍率反推：`0.123216741405082 / 0.00616083707025411 = 19.999999999999964`，`0.308041853512706 / 0.0123216741405082 = 25.000000000000004`。**恰好 20× / 25×，不是随机数据漂移。**

价格变更历史 `channel_pricing_history`（1457 / gpt-6-luna）显示两侧口径：

| id | source | old_pricing 摘要 | new_pricing 摘要 |
|---|---|---|---|
| 13349 | batch | `tiered_expr`：`(tier("base", p * 0.0149476831 + cr * 0.0014947683 + cc * 0.0186846039 + c * 0.0747384155)) * 0.4`，`source=uterapi:/api/pricing#group=Codex Pro` | `per_1m_token`：`input=0.02, output=0.1`，`note=batch: official multiply 0.2000 (base 0.1000 → 0.0200)`，`source=batch` |
| 13423 | batch | 同上 batch 价 | 同值重写（`updated_at=0`） |

**关键**：左侧是**已乘 `group_ratio=0.4` 的上游分组表达式价**，右侧是**批量定价基于官方价 `0.10 × 0.2` 的渠道售价**。两者不是同一价格概念，却被 `genericPrimaryPriceUSD` 统一读成 `primary_price_usd` 做差。

### 1.3 反证（排除其他假设）

- `docs/audit/evidence/pricing/LIVE-DISCOUNT-VERIFY.json` 中这些模型的 `discount.hasDiscount=true, percent=80, ratio=0.2`——该数据来自**本地** `getDiscountInfo`（`price.ts:826`），但**实际渲染的 `DiscountTag` 不调用它**（`discount-tag.tsx:47-48` 明示无本地回退）。「数据层有折扣 ≠ 页面显示角标」。
- 全 `web/src` 无 GPT-Pro/Max/Ultra 渠道名特判；三渠道 ID 唯一（1457/1458/1459），无同名冲突。
- Claude 三渠道（1454/1455/1456）13/13 VERIFIED，角标正常，说明渲染链本身完好。
- `PRICING_VERSION_CONFLICT` 会令全站无价，与「仅 GPT 三渠道部分模型」不符，排除。

---

## 2. 根因链（触发 → 缺陷 → 为什么门禁没拦住）

**主链（直接导致角标隐藏）**：

```
① 2026-12-06 批量创建 GPT-Pro/Max/Ultra（1457/1458/1459）与 Claude 三渠道
   │  每渠道 10 个（GPT）/ 9~13 个（Claude）模型，售价由批量定价落库
   ▼
② 官方价证据只指向厂商总定价页 pricing.md（无模型级详情页）：
   7/10 模型的 normalized_pricing.verification_status = NEEDS_REVIEW、
   freshness_state = STALE、needs_review = 1
   （3 个 VERIFIED/CURRENT_VERIFIED 指向 /models/<model>.md 详情页：
     gpt-6-luna、gpt-6.2-astra、gpt-6.2-sol）
   │  注：这是③层数据，与 channel_pricing_review pending（②层）不是因果关系
   ▼
③ 定价页 GET /api/pricing 下发价格行（pricing_status=configured，售价有效），
   但官方证据不合格：controller/pricing_comparison.go:131-139
   置 HideReason=OFFICIAL_UNVERIFIED / OFFICIAL_STALE；
   service/pricing_comparison_engine.go:103-106,442-446 令 badge.visible=false，
   verification_status=UNVERIFIED
   │
   ▼
④ 前端角标唯一数据源 = 后端批量比较 API（web/src/features/pricing/index.tsx:132-136）
   backend-comparison.ts:192 要求 VERIFIED + CURRENT_VERIFIED；
   :202 要求 badge.visible；discount-tag.tsx:53 任一不满足即 return null
   │
   ▼
⑤ 用户看到：GPT-Pro/Max/Ultra 每渠道 7 个模型角标不显示、
   3 个模型角标正常；Claude 三渠道全部正常
```

**并行链（独立缺陷，不是角标隐藏的直接原因）**：

```
① 同批 Uter.api 同步把「已乘 group_ratio 的表达式报价」写入 normalized_pricing，
   批量定价把「官方价 × 倍率」写入 internal_pricing
   ▼
② genericChannelPriceSnapshot() 读 normalized_pricing → genericPrimaryPriceUSD()
   取 ChannelPriceTiers[0]/ChannelPrice/Tiers[0].InputPerMillionUSD
   （service/generic_upstream_pricing.go:1457-1484）
   同步前后两次快照的 primary_price 跨口径：
   old=已乘分组倍率的上游价（0.00616），new=批量定价基准价（0.1232）
   ▼
③ genericPriceChanges() 算出 primary_price_usd +1900% / +2400%
   （service/generic_upstream_pricing.go:1514-1563；BuildChannelPricingReviews:54-95
     percent = |new-old|/old*100，只按阈值过滤，不做单位/口径 sanity check）
   ▼
④ 6 条假性变更进入 channel_pricing_review（pending）→ run 标记 APPROVAL_GATE
   交叉验证：7 个 NEEDS_REVIEW 模型中仅 gpt-5.6-luna 有 pending（1/7）；
   有 pending 的 gpt-6-luna 反而 VERIFIED → 两链不互为因果
```

**为什么现有门禁没拦住（并行链第 2～3 步）**：
- `BuildChannelPricingReviews` 只做 `thresholdPercent` 阈值判断与 `oldValue <= 0` 过滤，**没有数量级异常检测**，20×/25× 与真实涨价走同一路径。
- `genericPrimaryPriceUSD` 的取值优先级 `ChannelPriceTiers → ChannelPrice → Tiers` 不区分「官方参考价 / 上游分组报价 / 归一化售价」，**字段名相同、语义不同**。
- 快照 before/after 取的是 `model.ListChannelModelPricing()` 的 `normalized_pricing`，而批量定价写的是 `internal_pricing`；两者被当成同一价格序列比较（**跨口径比较**）。

**为什么证据状态门禁没有"误伤"（主链第 2 步）**：这是**设计内的正确行为**。项目约定明确「只有 VERIFIED 的价格才能作为已验证价格正常发布；历史正确不等于当前正确」。NEEDS_REVIEW/STALE 的 7 个模型缺的是**证据刷新**，不是缺价格；因此修复方向是补齐证据，而**不是放宽门禁**。

---

## 3. 同类实例清单（强制全仓排查结果）

### 3.1 角标渲染组件 / 函数（前端）

| # | 组件 / 渲染函数 | 路径:行号 | 角标显示条件 | 是否命中本次问题 |
|---|---|---|---|---|
| 1 | `DiscountTag`（模型名倍率角标，唯一入口） | `web/src/features/pricing/components/discount-tag.tsx:50-64` | `backendBadgeViewFromResult()` 非 null | **命中**：主症状 |
| 2 | 卡片模型名角标调用点 | `web/src/features/pricing/components/model-card.tsx:1284-1292` | 同上 | **命中** |
| 3 | 表格模型列角标调用点 | `web/src/features/pricing/components/pricing-columns.tsx:111-116` | 同上 | **命中** |
| 4 | 详情抽屉角标调用点 | `web/src/features/pricing/components/model-details.tsx:645-649` | 同上 | **命中** |
| 5 | 卡片 token 价格行 `-X%`/`x` | `model-card.tsx:1028-1070,1117-1122` | `backendVerifiedDimensionRatio()` 非 null | **命中**：同一状态门控 |
| 6 | `PriceMetricOfficial` 价格行角标 | `web/src/features/pricing/components/price-with-official.tsx:141-146,202-214` | 同上 | **命中**：同一状态门控 |
| 7 | 卡片按秒行 `x` | `model-card.tsx:502-544` | `per_second` 维度 VERIFIED | 条件命中（按秒模型） |
| 8 | 卡片档位 markup（本地兜底） | `model-card.tsx:724-776,830-861,886-919` | `getMarkupMultiplier()>1` 且 `!noBillableSale` | 否（影子逻辑，不渲染倍率角标） |
| 9 | 表格价格行 markup（本地兜底） | `model-price-cell.tsx:204-230,466-498,526-558` | 同上 | 否 |
| 10 | 影子比对上报 | `hooks/use-pricing-comparison-shadow.ts:39-100` | DEV + localStorage 开关 | 否（只上报不渲染） |

**结论**：1～6 全部消费同一个后端比较结果，同源同根因；7 在按秒模型上条件命中；8～10 不参与展示。**无「只修点名组件」的空间——必须修后端证据状态。**

### 3.2 后端门控 / 数据源

| # | 契约 / 函数 | 路径:行号 | 本次状态 |
|---|---|---|---|
| 1 | `controller/pricing_comparison.go#computePricingComparison` | `controller/pricing_comparison.go:82-167` | **命中**：evidence 门禁 |
| 2 | `applyComparisonChannelPrice` | `controller/pricing_comparison.go:334-392` | **命中**：L340-360 先清空官方字段，仅 L367 verified 时回填 |
| 3 | `guardedOfficialEntryFromChannelPrice` | `controller/pricing.go:649-680` | **命中**：未验证行不建官方分母 |
| 4 | `overlayChannelOfficialPrices` | `controller/pricing.go:538-572` | 条件命中（全局价缺失时） |
| 5 | `channelPriceDisplayView` / `applyChannelPriceDisplay` | `model/pricing.go:1573-1699` | 条件命中（官方字段未透传） |
| 6 | `OfficialPriceCurrentVerified` | `model/price_verification_status.go:69-83` | **命中**：核心判据 |
| 7 | `channelOfficialReferenceAvailable` | `model/channel_official_crosscheck.go:340-357` | 条件命中（仅认 OFFICIAL_LIST / CHANNEL_QUOTE + 证据） |
| 8 | `genericPrimaryPriceUSD` / `genericPriceChanges` | `service/generic_upstream_pricing.go:1457-1563` | **命中（源头）**：跨口径比较 |
| 9 | `BuildChannelPricingReviews` | `service/channel_pricing_review.go:54-95` | **命中（源头）**：无数量级 sanity check |
| 10 | `IncomingChannelPricingStatus` | `model/channel_model_pricing.go:1771-1786` | 条件命中（review-only 行运行时判 needs_review） |

### 3.3 后端比较 API 其他候选（已排除为本次主因）

| 候选 | 证据 | 判定 |
|---|---|---|
| 全渠道视图 `channel_id=0` 与每卡缓存键不一致 | `index.tsx:105-111,132-136`；`api.ts:79`；`backend-comparison.ts:166-175` | 会导致**全部卡片**取全局结果，无法解释 Claude 正常 / GPT 部分隐藏；非本次主因，但属潜在缺陷，建议单独立项 |
| `ChannelIDs` 匹配失败（`pricing_comparison.go:91`） | GPT 三渠道在定价目录 `channel_ids` 中存在（DB 1457/1458/1459） | 排除 |
| 批量接口 429/5xx 失败无本地回退 | `use-pricing-comparison-hooks.ts:242-280` | 会导致**全部模型**静默，非 GPT 独有；排除 |
| 渠道名映射错误 | 全 `web/src` 无 GPT 特判，ID 唯一 | 排除 |

### 3.4 受影响渠道族（横向推广检查）

| 渠道族 | ID | 官方证据状态 | 角标 |
|---|---|---|---|
| Claude-Pro | 1454 | 9/9 VERIFIED | 正常 |
| Claude-Max | 1455 | 13/13 VERIFIED | 正常 |
| Claude-Ultra | 1456 | 13/13 VERIFIED | 正常 |
| GPT-Pro | 1457 | 3 VERIFIED + 7 NEEDS_REVIEW | **部分缺失** |
| GPT-Max | 1458 | 3 VERIFIED + 7 NEEDS_REVIEW | **部分缺失** |
| GPT-Ultra | 1459 | 3 VERIFIED + 7 NEEDS_REVIEW | **部分缺失** |

**同类结论**：本次问题只在 GPT 三渠道出现；但根因（跨口径价格比较 + 无数量级门禁）对**所有 Uter.api 渠道**成立，Claude 三渠道本次未命中只是因为其数据恰好未触发假变化。**修复必须覆盖全渠道族，不能只修 GPT 三渠道。**

---

## 4. 修复方案

### 方案 A（P0，数据/运营层）：刷新官方证据（解锁角标）+ 处理假 review（独立）

**前置授权**：需要用户明确批准（涉及运营审批动作与价格证据状态变更）。

**A-1 解锁角标（直接对应本次问题，必须做）**：
1. 对 1457/1458/1459 的 7 个模型补齐**模型级官方详情页证据**（`https://developers.openai.com/api/docs/models/<model>.md`），再重跑官方证据刷新 / 手动自动更新（`RunGenericUpstreamSyncForChannel`）。目标是把 `normalized_pricing` 的 `source_url` 从总定价页升级为详情页，`verification_status / freshness_state` 升级为 `VERIFIED/CURRENT_VERIFIED`、`needs_review=0`。这 7 个模型是：gpt-5.6-luna、gpt-5.6-sol、gpt-5.6-terra、gpt-6-astra、gpt-6-sol、gpt-6.1-sol、gpt-6.1-terra。
2. 若刷新后仍为 STALE（官方缓存写证据批次确实缺失），按项目既有约定**维持现状**、标 `NEEDS_REVIEW`，不猜价、不自动推导，**不得强制 UPDATE 状态为 VERIFIED**。此时角标继续隐藏是正确行为，需等运营在定价配置维护证据。
3. 验证：三渠道 30 行证据全 VERIFIED/CURRENT_VERIFIED；`GET /api/pricing/comparison/batch` 返回 `badge.visible=true`；页面角标恢复正常（GPT-Pro x0.2 / GPT-Max x0.3 / GPT-Ultra x0.4）。

**A-2 处理假 review（并行独立缺陷，建议同批处理）**：
1. 复核 6 条 pending review 的 `old/new`，确认 `percent` 为 1900%/2400% 且 `old→new` 恰好 20×/25×，判定为口径假变化。
2. 对 `channel_pricing_review` 中这 6 条按运营判断处理（建议 `reject`）。**注意**：这 6 条与 7 个 NEEDS_REVIEW 模型只有 1/7 重合（gpt-5.6-luna），**处理它们本身不能恢复其余 6 个模型的角标**；不处理也不会阻止 A-1 的角标恢复。
3. 拒绝的是「按假涨幅重定价」这个变更请求，已落库的 `internal_pricing` 售价 `0.02/0.03/0.04` 不变，用户手填价格不覆盖。

**风险与边界**：
- 不得 `approve` 这 6 条假 review——approve 会按假涨幅重定价，把渠道售价放大 20×/25×。
- 不得手改 `channel_model_pricing.internal_pricing` 或 `normalized_pricing`（运营手填数据红线）。
- 不得在缺证据时强制把状态 UPDATE 成 VERIFIED（伪造证据状态）。

### 方案 B（P0，源码层，源头修复）：统一 primary_price 口径 + 数量级异常门禁

**改动 1**：`service/generic_upstream_pricing.go#genericPrimaryPriceUSD`（:1457-1484）
- 现状：不区分语义，按 `ChannelPriceTiers → ChannelPrice → Tiers` 顺序取第一个 `InputPerMillionUSD`。
- 修复：新增 `PriceKind` / `source` 维度判定，只读**同一语义字段**——上游原始报价用 `official_pricing` 的原始 payload；归一化售价用 `internal_pricing`。before/after 快照必须来自同一个字段，禁止跨口径比较。
- 若无法保证同源，则**不生成 `primary_price_usd` 变更**，只生成 `pricing_contract` 指纹变更（不触发人工审批）。

**改动 2**：`service/generic_upstream_pricing.go#genericPriceChanges`（:1514-1563）
- 新增口径标识写入 `UpstreamPriceChange`（如 `PriceBasis` 字段），`genericChannelPriceSnapshot` 记录取值来源。

**改动 3**：`service/channel_pricing_review.go#BuildChannelPricingReviews`（:54-95）
- 新增数量级异常检测：`ratio = new/old`；若 `ratio >= 10` 或 `<= 0.1`，标记 `SUSPECT_UNIT_MISMATCH`，**不生成需要逐条审批的 `price_changed` review**，改为告警事件（单位/口径疑似不一致），交运营按批处理确认。
- 保留 `thresholdPercent` 正常路径，不放宽任何现有断言。

**改动 4**：回归测试（禁止删测试/放宽断言）
- `service/generic_upstream_pricing_test.go`：新增「已乘 group_ratio 表达式价 vs 官方价重算价」不生成 `primary_price_usd` review 的用例；新增 20×/25× 走 `SUSPECT_UNIT_MISMATCH` 的断言。
- `service/channel_pricing_review_test.go`：新增数量级矩阵 `[2×, 5×, 10×, 20×, 0.5×, 0.1×]`，精确断言 `Percent` 与分类。
- `controller/pricing_comparison_test.go`：新增「GPT 三渠道 7 NEEDS_REVIEW 模型 badge.visible=false / 3 VERIFIED 模型 badge.visible=true」用例，锁住 fail-closed 语义（**修的是数据源，不是把 fail-closed 改成放行**）。
- 前端 `web/src/features/pricing/__tests__/channel-view.test.ts`：新增三渠道同源矩阵，验证状态门禁不变。

**改动 5（可选，P1）**：全渠道视图 `channel_id=0` 与每卡缓存键不一致
- `index.tsx:132-136` 传的 `selectedComparisonChannelId` 在「全部渠道」时为 `undefined`，`api.ts:79` 统一发 `channel_id:0`，但 `expandPerChannel` 展开的每卡 `channel_ids=[各自ID]`，`backend-comparison.ts:166-175` 的缓存键按每卡 ID 生成。结果是全渠道视图每张卡拿到的是全局比较结果而非本渠道结果。
- 建议单独立项：批量请求按每卡自身 `comparisonChannelID` 发 `channel_id`，与缓存键对齐。**本次不并入 P0**，避免扩大改动面。

### 方案 C（P1，架构层）：官方证据状态可观测性

- 定价页在角标隐藏时展示 `OFFICIAL_UNVERIFIED` / `OFFICIAL_STALE` 原因（已有 `price-with-official.tsx:147,230` 的状态标签，需确认在卡片/表格视图都可见）。
- `channel_pricing_review` 增加 `basis` 字段，区分真实涨价与口径疑似错误，避免运营面对 1900% 这种假告警无从判断。

---

## 5. 回归门禁（修复后必须执行）

> 用户约定：改定价必跑以下门禁；本地 `:3000` 旧二进制不自动生效，未授权不得 restart/kill。

| # | 命令 | 用途 |
|---|---|---|
| 1 | `go test ./model/ ./controller/ ./service/ -count=1` | 后端全量（注意已知基线 `TestTokenExpressionBadgeUsesUSDPerMillionScale` 失败，需确认非本轮引入） |
| 2 | `go test ./controller/ -run 'TestPricingComparison' -count=1` | 比较 API 门控 |
| 3 | `go test ./model/ -run 'TestChannelPriceDisplay' -count=1` | 显示契约 |
| 4 | `npx vitest run src/features/pricing src/features/channels` | 前端定价与渠道（用户 2026-12-03 确认唯一测试真源） |
| 5 | `bun run typecheck` / `bun run lint` | 类型与 lint（含 i18n 门禁） |
| 6 | 只读 DB 复核：三渠道 30 行 evidence 全 VERIFIED/CURRENT_VERIFIED | 数据层验收 |
| 7 | `GET /api/pricing/comparison/batch`（需授权登录后只读请求） | API 层验收：`badge.visible=true`、ratio = 0.2/0.3/0.4 |
| 8 | 页面人工复核（浏览器只读） | 展示层验收：角标显示且颜色为绿（折扣）而非红（溢价） |

**验收硬标准**：
- 不得删测试、放宽断言、把 fail-closed 改成放行来「修复」角标。
- 修复后 GPT-Pro/Max/Ultra 角标应为 **x0.2 / x0.3 / x0.4（绿色折扣）**，不是 x4/x5（红色溢价）——后者是历史「表达式占位价劫持」事故链（`docs/audit/pricing-page-full-audit.md`）的表现。
- 修复不得覆盖运营手填价格；不得 approve 假 review。

---

## 6. 源码与证据索引

| 主题 | 位置 |
|---|---|
| 角标唯一数据源 | `web/src/features/pricing/index.tsx:132-136`；`hooks/use-pricing-comparison-hooks.ts:119-128,134-293` |
| 角标渲染门禁 | `web/src/features/pricing/lib/backend-comparison.ts:94-104,186-208`；`components/discount-tag.tsx:50-64` |
| 前端官方价同构门控 | `web/src/features/pricing/lib/channel-view.ts:268-297,427-475` |
| 后端比较 API | `controller/pricing_comparison.go:82-167,334-392` |
| 后端官方价门控 | `controller/pricing.go:649-680,538-572`；`model/price_verification_status.go:69-83` |
| 源头跨口径比较 | `service/generic_upstream_pricing.go:1457-1563` |
| 假 review 生成 | `service/channel_pricing_review.go:54-95` |
| 运行时状态判定 | `model/channel_model_pricing.go:1771-1786`；`model/pricing_channel_view_test.go:145-156` |
| 只读数据证据 | `one-api.db` 表 `channel_model_pricing` / `channel_pricing_review` / `channel_pricing_history` |
| 历史同类事故 | `docs/audit/pricing-page-full-audit.md`；`.workbuddy-ai/memory/2026-12-01.md:188,215`；`2026-12-06.md:287,325` |

---

## 7. 待用户决策项

| # | 决策项 | 建议 | 影响 |
|---|---|---|---|
| D0 | 是否批准为 7 个模型补采**模型级官方详情页证据**并刷新证据状态 | **建议批准（本次角标恢复的直接必要项）** | 只补证据、不改售价；详情页证据到位后角标自动恢复 |
| D1 | 是否批准对 6 条假 pending review 执行 **reject** | 建议批准 | 处理并行的假告警；**不是解锁角标的必要条件**，不改已落库售价 |
| D2 | 是否批准源码层修复 `genericPrimaryPriceUSD` 跨口径比较 | 建议批准 | 防止同类假 review 在后续同步复发 |
| D3 | 是否批准新增 `SUSPECT_UNIT_MISMATCH` 分类与告警 | 建议批准 | 把 20×/25× 从「人工逐条审批」降为「批处理告警」 |
| D4 | 是否把「全渠道视图 channel_id=0」列入 P1 独立修复 | 建议列入 | 与本次角标缺失不同源，但属潜在错价风险 |
| D5 | 修复后是否授权重建并重启 `:3000` | 由用户决定 | 不授权则页面仍跑旧二进制，验证只能在 `:3001` 或测试环境 |

---

## 8. 本轮未执行项（诚实状态）

- 未执行任何写操作：`reject` review、刷新证据、改数据库、改代码、重建、重启均**未执行**。
- 未登录 `/api/pricing` 取实时响应（该接口 401 `AUTH_UNAUTHORIZED`，需授权），因此「当前页面实际隐藏几个角标」以 DB 证据状态推断（3 正常 / 7 隐藏），**未经浏览器实测**。
- 未运行全量门禁（方案未实施，无代码可验）。
- `./uap status` 为 `IMPLEMENTED_NOT_VERIFIED`，本文不声称任何 UAP 验收通过。
