# Uter 四条价格线：获取与计算逻辑（源码核对）

> 核对时间：2026-12-05
> 范围：官方价、渠道价、采购价、优特价（售价）
> 方法：只读源码 + 本地数据库（`one-api.db`）+ 上游 `/api/pricing` 实测，不含推测

---

## 0. 一句话结论

官方价规范**是完整的**（四级来源、逐维证据、四状态、24h TTL、展示门禁），
但它只对「厂商一手绝对价」生效。Uter.api 这类只发倍率的转售网关，
在采集阶段就把官网绝对价压平成了倍率，落到渠道行只能是 `OFFICIAL_RATIO`，
按价格身份契约永远不可能成为 `OFFICIAL_LIST`，因此：

- 证据链判 `UNVERIFIED` / `STALE`（正确）
- 展示门禁判「官方价不可用」（正确但过严）
- 同步诊断判 `UNSUPPORTED` 并弹「官方价格不可用」（口径落后，属误报观感）

---

## 1. 四条价格线的定位

| 价格线 | 语义 | 存储字段 | 唯一写入者 |
|---|---|---|---|
| 官方价 | 厂商官网发布的一手标价 | `channel_model_pricing.normalized_pricing`（`tiers` + `evidence`） | 官方同步链路（官网/models.dev/LiteLLM） |
| 渠道价 | 上游按计费分组给的报价 | 同一 JSON 的 `channel_price` / `channel_price_tiers` | 上游 `/api/pricing` + 分组倍率 |
| 采购价 | 我方实际进货成本 | `purchase_pricing` | 人工确认或上游账单确认 |
| 优特价 | 我方向用户售卖的价格 | `internal_pricing` | 批量定价规则 / 运营手填 |

四者必须隔离：渠道价不得冒充官方价，采购价不得由官方价推算，售价只能由显式规则产生。

---

## 2. 官方价

### 2.1 规范（代码里的四层）

**第一层：来源优先级**

`service/vendor_official_pricing.go`

```
vendorOfficialSources（厂商官网，优先级最高）
  deepseek / zai / alibaba-cn / alibaba-intl / anthropic /
  google-gemini / openai / moonshot-kimi / minimax / bytedance /
  meta / stepfun / ant-ling / tencent

aggregatedPricingSources（聚合库，补缺）
  models.dev-all（带 OFFICIAL_PROVIDER 身份门禁）
  litellm
```

合并顺序在 `controller/pricing.go:resolveOfficialPricesWithReferences`：
`厂商官网 → models.dev/LiteLLM → preset 兜底`，先到先得，不跨源拼接维度。

**第二层：逐维证据**

`model/official_price_evidence.go`

- 维度：input / output / cache_read / cache_write / cache_write_5m/1h/12h /
  audio / image / per_second / per_image / per_call / long_context / batch / priority
- 每条证据带：`EvidenceKey`（模型+维度+档位+单位+地区+部署+服务等级+条件键）、
  `SourceType`、`SourceURL`、`RawHash`、`RawValue`、`NormalizedUSD`、
  `EffectiveFrom/Until`、`Status`
- 金额与抓取时间**不参与** EvidenceKey（价格变动不改变身份）

**第三层：状态机**

`model/price_verification_status.go` + `model/price_freshness_state.go`

| 状态 | 含义 |
|---|---|
| `VERIFIED` | 来源身份、模型身份、币种/单位、原始哈希、金额、抓取时间全部成立，且未过 24h TTL |
| `UNVERIFIED` | 来源不合格、字段缺失、或倍率推导价 |
| `STALE` | 过期（来源失效期到达或超 24h TTL），保留 last-known-good |
| `NEEDS_REVIEW` | 证据冲突、身份歧义、批次不完整 |

模型级聚合 `officialEvidenceSetStatus`：任一维有问题即降级，不允许用一档掩盖另一档。

**第四层：展示门禁**

`model/pricing.go:ChannelPricingOfficialDisplayAvailable`

```
authoritative = OfficialPriceCurrentVerified(
    channelOfficialReferenceAvailable(view),  // 必须是 OFFICIAL_LIST
    view.VerificationStatus,                  // 必须 VERIFIED
    view.FreshnessState,                      // 必须 CURRENT_VERIFIED
)
```

`channelOfficialReferenceAvailable` 只接受两类：`authoritativeOfficialList`
（`PriceKind == OFFICIAL_LIST` + http(s) 来源 + 原始金额）或阿里自有模型的百炼帮助中心快照。

### 2.2 价格身份契约（关键）

`model/pricing_kind_contract.go:ClassifyPriceKind`

| PriceKind | 归类 | 可作官方价 |
|---|---|---|
| `OFFICIAL_LIST` / `OFFICIAL_ABSOLUTE` | 官方标价 | 是 |
| `OFFICIAL_RATIO` | 上游报价（倍率换算） | **否**（DerivedFromOfficial=true） |
| `CHANNEL_QUOTE` / `CHANNEL_RATIO` / `BILLING_EXPRESSION` | 上游报价 | 否 |
| `RATIO_ONLY` / `DERIVED_FROM_RATIOS` / `HISTORICAL_SNAPSHOT` | 渠道侧推导 | 否 |
| 未知/空 | UNCLASSIFIED | 否（fail-closed） |

注释原文：`OFFICIAL_RATIO` 是「用官方倍率 × quota 基准换算出的金额，不是厂商发布的绝对标价」，
可作为销售价基准来源，但绝不可冒充对外展示的官方标价。

### 2.3 实际链路（Uter.api 为例）

`service/generic_upstream_pricing.go`

```
GET {baseURL}/api/pricing
  → genericOfficialPricing(entry)
      · 有 billing_expr  → PriceKind=BILLING_EXPRESSION，只写 ChannelPrice，Tiers 留空
      · 有 official_ratio → PriceKind=CHANNEL_RATIO（仍是上游账户报价）
      · 只有 model_ratio  → PriceKind=CHANNEL_RATIO
  → applyAuthoritativeOfficialReference(&official, name, officialRefs)
      · 仅当 Tiers 为空时，用全局参考链补一个 tier
      · token 模型一律 ratio*2 换算 → PriceKind=OFFICIAL_RATIO
      · view.Source = "uter-official-reference"
  → officialReferenceExpression() 生成初始售价表达式（仅创建时）
  → model.applyOfficialPriceEvidence() 写逐维证据
```

### 2.4 实测：Uter.api `/api/pricing` 的真实形状

```
HTTP 200，45 条 data
每条字段：billing_expr / billing_mode / completion_ratio / enable_groups /
          model_name / model_price / model_ratio / owner_by /
          pricing_version / quota_type / supported_endpoint_types / vendor_id
official_price 出现次数：0
official_ratio 出现次数：0
```

分组映射（上游 `group_display`）：

```
Claude-kiro  → "Claude Code · 经济（不稳定）"   group_ratio 0.9   11 个模型
Claude-max   → "Claude Code · 标准（稳定）"     group_ratio 2.5
Claude-福利  → "Claude Code · 福利（无 Fable）"  group_ratio 1.6
Claude-稳定  → "Claude Code · 高级（稳定快速）" group_ratio 3.5
```

本地渠道 `1438 Claude-Basic`（该分组）11 条价格行实测：

```
pricing_status       = official_only（全部）
pricing_source       = uterapi:/api/pricing
normalized.source    = uter-official-reference
price_kind           = OFFICIAL_RATIO
verification_status  = UNVERIFIED
freshness_state      = STALE
evidence[].status    = UNVERIFIED
tiers[0]             = input $3 / output $15 / cache $0.3 / create_cache $3.75
ratio_basis          = model_ratio 1.5 × $2/M，formula model_ratio_x2_v1
```

即：官方参考金额正确（Anthropic 官方 $3/$15），但身份是「倍率推导」。

### 2.5 为什么证据永远 VERIFIED 不了（两处具体缺陷）

**缺陷 A（主因）：官网绝对价在采集阶段被压平成倍率**

`vendor_official_pricing.go` 的所有解析器返回 `map[string]map[string]float64`，
键是 `model_ratio` / `completion_ratio` / `cache_ratio`，Anthropic 官网的
「$3 input / $15 output」被换算成 `model_ratio=1.5`。来源 URL、原始币种、
绝对金额都只留在 `OfficialFetchEvidence` 这个独立的抓取日志里，
**不进入渠道行**。下游无法区分「官网 $3」和「第三方倍率推出 $3」。

**缺陷 B（次因）：证据资格取了行级来源，而不是官方侧来源**

`model/official_price_evidence_wiring.go:officialEvidenceSourceEligible`

```go
source := strings.TrimSpace(record.Source)   // = "uterapi:/api/pricing"
```

`record.Source` 是行级抓取来源（上游网关），而官方侧来源是
`view.Source = "uter-official-reference"`（这个能通过 `IsOfficialListingSource`）。
证据链却用前者判定 → `eligible=false` → 全部 `UNVERIFIED`。
即使修好 A，这一处也会继续挡住 VERIFIED。

**叠加约束**：`applyAuthoritativeOfficialReference` 对 token 模型强制写
`OFFICIAL_RATIO`，而 `ClassifyPriceKind` 判定它 `OfficialEligible=false`，
所以 `ConvertOfficialPriceView` 也不会放行。

### 2.6 诊断口径（「官方价不可用」提示的来源）

`controller/channel_sync_diagnostics.go:probeGenericPricing`

```go
if _, ok := item["official_price"]; ok { official++ ; continue }
if _, ok := item["official_ratio"]; ok { official++ }
```

只认这两个字段 → Uter.api 45 条全无 → `officialCount=0`
→ `official.Status="UNSUPPORTED"` → `warning_codes=["official_pricing_unavailable"]`
→ 前端 `channel-pricing-panel.tsx:diagnosticWarning` 显示
「官方价格不可用；不要视为已验证。」

这是**口径不一致**，不是同步失败：价格行里有官方参考金额，诊断却按字段缺失判定。

---

## 3. 渠道价

### 3.1 来源

同一份 `/api/pricing` 文档，`channel_price` / `channel_price_tiers` 字段。

### 3.2 计算

`service/uterapi_catalog.go:applyGroupRatioToRecord`

```
渠道价 = 上游报价 × 分组倍率（group_ratio）
Claude-kiro: 0.9
```

- 行上记录 `discount_group` / `discount_ratio` / `upstream_group_ratio` 供审计
- 只写 `ChannelPrice`，绝不写 `Tiers`（官方侧）
- 若上游给的是表达式，按系数等比缩放（`uterRouteScaleExpr`），保留全部维度
- 渠道价缺失时返回明确原因，不静默回退官方价

### 3.3 展示

`model/pricing.go:channelPriceDisplayView` → `PricingChannelPrice`：
`channel_pricing_status` / `billing_mode` / `billing_expr` / `official_*` 字段。

---

## 4. 采购价

### 4.1 状态（`model/purchase_cost_truth.go`）

| 状态 | 可参与利润 |
|---|---|
| `UPSTREAM_CONFIRMED` | 是 |
| `MANUAL_CONFIRMED` | 是 |
| `CALCULATED_ESTIMATE` | 否 |
| `INFERRED_ESTIMATE` | 否 |
| `UNKNOWN`（空值/未知） | 否（fail-closed） |

### 4.2 资格判据

`IsPurchaseCostEligibleForProfit(cost, now)`：

1. 状态必须是真实确认态
2. 身份、金额、币种、计费单位、证据不得缺失；金额可按十进制解析
3. 有效期覆盖 now；`VerifiedAt > 0 && <= now`（禁止伪造当前时间）

不合格返回 `PurchaseCostResult{Available:false, Status:...}`，
**绝不返回零成本**；`UnavailableCost` 强制带原因码。

### 4.3 写入授权

`ValidatePurchaseCostAuthorization`：
`MANUAL` 需授权依据，`UPSTREAM` 需上游账号身份与来源引用。
同步链路只在 `CanReplacePurchaseCost` 允许时替换，不得擦除运营已确认成本。

### 4.4 与售价的关系

售价规则若声明 `base_price_kind=PURCHASE_COST`，必须先通过
`ValidateBaseDeclaration`（采购成本状态 `CanPublish()`），否则 fail-closed，
不自动切换到官方价或渠道价。

---

## 5. 优特价（售价）

### 5.1 存储

`channel_model_pricing.internal_pricing`（`ChannelInternalPricing`）：
按维度存绝对金额或 `billing_expr`，`PricingOwner` 区分
`auto` / `operator` / `batch`，`PricingStatus` 为 `configured` / `official_only` / `needs_review`。

### 5.2 基准声明（`service/sale_price_base_declaration.go`）

| 基准 | 含义 |
|---|---|
| `OFFICIAL_PRICE` | 官方价 |
| `UPSTREAM_QUOTE` | 渠道价 |
| `PURCHASE_COST` | 采购价（必须已验证） |
| `MANUAL_BASE_PRICE` | 手填基准 |
| `UNSPECIFIED` | 未声明 → fail-closed，不默认官方价 |

历史 `basis`（official/channel/current）通过 `LegacyBasisToBaseKind` 兼容映射。

### 5.3 规则与公式（`service/channel_batch_pricing.go`）

| 模式 | 公式 |
|---|---|
| `multiply` / `discount` | `base × value` |
| `markup` | `base × (1 + value)` |
| `add` | `base + value` |
| `fixed` | `value` |
| `discount_plus` | `channel + official × value` |
| `none` | 保持 base |

- 乘法类规则作用于表达式时按系数等比缩放，保留 image/audio/cache 全部维度
- 加法/固定值不能作用于表达式（返回不可执行，进人工复核）
- 规则必须显式声明 `cost_dependency`：`NONE` 或 `REQUIRED`；
  `REQUIRED` 且成本不可用时返回 `BLOCKED_COST_UNAVAILABLE`，
  禁止按 0 成本或借用官方价

### 5.4 官方基准的可用性

`resolveBatchBasePriceWithReferences` 对 `basis=official`：

```
有 official.Tiers：
  PriceKind ∈ {"", OFFICIAL_ABSOLUTE, OFFICIAL_RATIO, OFFICIAL_LIST} → 可用
  多档 → 转 tiered_expr；无法转 → 人工复核
有 BillingExpr 且来源是 uter-official-reference / uterroute-official* → 直接用表达式
否则回退全局参考链；仍失败 → "official basis unavailable"
```

**所以 Uter.api 的「官方价格 + 固定倍率 0.3」是能算的**（白名单显式包含 `OFFICIAL_RATIO`），
「官方价不可用」提示不阻断定价与发布。

---

## 6. 四条线的关系图

```
厂商官网 / models.dev / LiteLLM
        │（采集时压平为倍率）
        ▼
全局官方参考缓存（model_ratio, completion_ratio, cache_ratio）
        │
        ├──► 官方价侧 tiers（PriceKind=OFFICIAL_RATIO）
        │        │
        │        ├─► 证据链：UNVERIFIED（来源/身份不合格）
        │        └─► 展示门禁：不可用（要求 OFFICIAL_LIST）
        │
上游 /api/pricing（model_ratio + billing_expr + enable_groups）
        │
        ├──► 渠道价侧 channel_price（× group_ratio）
        │
        └──► 售价 internal_pricing（基准 × 规则）
                 ▲
采购成本 purchase_pricing ──┘（仅 REQUIRED 规则参与）
```

---

## 7. 结论与修复建议

### 7.1 结论

1. 规范没有缺失，执行链也在跑；问题是**参考链只保留倍率，丢掉了「一手官网绝对价」身份**。
2. `OFFICIAL_RATIO` 按契约不得冒充官方标价，这是正确的 fail-closed，不是 bug。
3. 真正的 bug 有两处：
   - 证据资格用 `record.Source`（上游网关）而非官方侧来源，合格来源被忽略；
   - 诊断只认 `official_price`/`official_ratio` 字段，不认参考倍率，产生「官方价不可用」误报观感。

### 7.2 修复建议（需授权，涉及价格身份契约）

| 优先级 | 改动 | 影响面 |
|---|---|---|
| P0 | 证据资格改为「行级来源 OR 官方侧来源」任一合格 | 仅影响证据状态，不改金额 |
| P1 | 诊断增加 `DERIVED` 状态：仅有倍率但参考可推导时提示「参考价（未验证）」而非「不可用」 | 前端文案 + 一个状态码 |
| P2 | 参考链保留官网绝对价与 SourceURL，来源为一手官网时标 `OFFICIAL_LIST` | 改动大，影响身份判定与大量测试，需单独评审 |

P2 是让 Uter.api 真正拥有「已验证官方价」的唯一路径，但会改变现有价格身份口径，
必须单独授权后实施。

---

## 8. 证据清单

| 结论 | 证据 |
|---|---|
| 上游无官方绝对价字段 | `curl /api/pricing` 45/45 无 `official_price`、`official_ratio` |
| 分组映射 | 上游 `group_display["Claude-kiro"].name = "Claude Code · 经济（不稳定）"` |
| 行内官方参考金额 | `channel_model_pricing` id=1438，`tiers[0]` $3/$15，`price_kind=OFFICIAL_RATIO` |
| 证据状态 | 同行 `verification_status=UNVERIFIED`、`freshness_state=STALE` |
| 诊断判定 | `controller/channel_sync_diagnostics.go:330-334` |
| 证据资格 | `model/official_price_evidence_wiring.go:185-201` |
| 身份契约 | `model/pricing_kind_contract.go:69-90` |
| 展示门禁 | `model/pricing.go:833-870` |
| 售价白名单 | `service/channel_batch_pricing.go:1822-1826` |
