# 自动更新导致定价页价格/折扣偶发错误 —— 根因排查报告

> 日期：2026-12-01
> 触发：用户报告“定价页的价格和折扣不时出现错误，怀疑自动更新导致”，要求排查具体原因并彻底修复。
> 方法：只读代码审计 + 浏览器网络层实证，不臆测。
> 并发事实：排查期间另一会话正在活跃修改本次相关文件（`bailian_upstream_task.go` 15:33、`uterroute_upstream_task.go` 15:38、新建 `channel_pricing_write_verify.go` 15:31）。本报告只记录根因与证据，避免覆盖并发改动。

---

## 0. 结论摘要

| 根因 | 严重度 | 直接后果 | 证据 | 当前状态 |
|---|---|---|---|---|
| R1 渠道价变更检测快照漏 `ChannelPriceTiers` | P0 | 上游渠道价变化不触发销售价重算，折扣停留旧值 | `service/uterroute_upstream_task.go` `channelOfficialPriceSnapshot` 的 fingerprint 只用 `view.ChannelPrice` | **待修复** |
| R2 官方价参考缓存不随自动更新失效 | P1 | 新销售价配旧官方参考价，20s 窗口折扣算错 | `controller/pricing.go:178-213` 独立 20s 缓存；`model/pricing.go:203-211` `InvalidatePricingCache` 清不到它 | **待修复** |
| R3 重算错误被吞掉 | P1 | 部分模型重算失败仍报成功，价格永久停留旧值 | 原 `repriceChangedChannel` 仅 `SysError` 返回 0 | **并发会话已修**（签名改为 `(int,error)`，调用方检查 `scheduledRepriceFailures`） |
| R4 落库前二次比对 | — | 用户要求“价格变化后与官网/上游二次比对” | `VerifyAndFilterPricingRecords` 已接入全部自动更新链路，refetch 用新 context 真抓取、fail-closed | **已存在**（并发会话新建，非缺陷） |

---

## R1：渠道价变更检测漏 `ChannelPriceTiers`（核心根因）

### 证据链

1. 权威结构 `model/channel_model_pricing.go:176-201`：

   ```go
   type ChannelOfficialPricing struct {
       Tiers             []ChannelPricingTier `json:"tiers"`
       ChannelPrice      *ChannelPricingTier  `json:"channel_price,omitempty"`
       ChannelPriceTiers []ChannelPricingTier `json:"channel_price_tiers,omitempty"`
   }
   ```

   渠道价有两处载体：单档 `ChannelPrice` 与多档 `ChannelPriceTiers`。

2. `ChannelPriceTiers` 才是上游渠道报价的真实来源，被以下计费/展示路径采用：
   - `controller/channel_pricing_display_enrich.go:187`
   - `controller/channel_model_pricing.go:266-269`
   - `model/channel_model_pricing.go:563-564`
   - `service/bailian_provider.go:692, 946, 1004, 1993-2001`

3. 但变更检测快照 `service/uterroute_upstream_task.go:channelOfficialPriceSnapshot`：

   ```go
   out[row.ModelName] = channelOfficialPricePoint{
       official:    officialTierPrimaryUSD(&view.Tiers[0]),
       channel:     officialTierPrimaryUSD(view.ChannelPrice),
       fingerprint: channelOfficialPriceFingerprint(&view.Tiers[0], view.ChannelPrice),
   }
   ```

   fingerprint 与 `channel` 值**都只取 `view.ChannelPrice`，完全没有 `view.ChannelPriceTiers`**。

### 失效场景

当上游把某模型的渠道价从单档改成多档阶梯（或只改 `ChannelPriceTiers` 里的 output/cache 系数）时：

- 同步写入的新 `NormalizedPricing` 已含新渠道价；
- 但 `before`/`after` 两次快照的 fingerprint 因只看 `ChannelPrice` 而相同；
- `channelOfficialPriceChanged` 判为“无变化”；
- `repriceChangedChannel` 不执行 → 销售价（优特价）保留旧值；
- 定价页官方价是新的、销售价是旧的 → **折扣偶发错误**。

阿里百炼渠道价常以多档 tier 落库（`bailian_provider.go` 大量使用 `ChannelPriceTiers`），因此最易触发。

### 建议修复（需等并发会话结束该文件后执行）

把 `channelOfficialPricePoint` 的 fingerprint 改为覆盖完整官方价与渠道价：

```go
fingerprint: channelOfficialPriceFingerprintFull(
    view.Tiers,
    view.ChannelPrice,
    view.ChannelPriceTiers,
    view.DiscountRatio,
),
```

并新增失败测试：构造 `before` 只有 `ChannelPrice`、`after` 只改 `ChannelPriceTiers` 的记录，断言 `channelOfficialPriceChanged` 返回该模型名（当前实现会返回空，测试应先红后绿）。

---

## R2：官方价参考缓存不随自动更新失效

### 证据

- `controller/pricing.go:178-213`：`officialPricesCache` 是 20s TTL 的独立缓存，`resetOfficialPricesCache()` 仅被测试调用。
- `model/pricing.go:203-211`：`InvalidatePricingCache()` 只清 `pricingMap`/`pricingChannelsList`/`vendorsList`，**无法清除 controller 包的官方价缓存**（跨包无导出接口）。
- 自动更新写入新官方价 → `model.InvalidatePricingCache()` 生效 → 销售价立刻是新的；官方参考价缓存最多滞后 20s → 折扣在这段时间算错。

### 建议修复

在 controller 导出 `InvalidateOfficialPricesCache()`，并由自动更新落库成功后调用；或让 `cachedResolveOfficialPrices` 的缓存键纳入定价版本号。补测试：写价失效后下一次定价接口返回新官方价。

---

## R3：重算错误被吞掉（并发会话已修）

原 `repriceChangedChannel` 在 `ApplyChannelBatchPricingWithOptions` 失败时只 `SysError` 后 `return 0`，调用方仍把同步标记为成功并推进水位，失败模型永久停在旧价。并发会话 15:38 版本已把签名改为 `(int, error)` 并新增 `scheduledRepriceFailures(result)` 检查部分写入失败，调用方现检查 `repriceErr`。此项视为已修复，待回归验证。

---

## R4：二次比对门禁（已存在，非缺陷）

`service/channel_pricing_write_verify.go:VerifyAndFilterPricingRecords` 在官方价/渠道价落库前：

- 用 `context.Background()` + 新超时 context **重新抓取**上游（绕开操作级缓存）；
- 分别比对 `official`（Tiers/BillingExpr/PriceKind）与 `channel`（ChannelPrice/ChannelPriceTiers/DiscountRatio）指纹；
- 抓取失败、超时、模型缺失、任一价格不一致一律 fail-closed，不落库并写审计。

已接入 `uterapi_catalog.go:441`、`uterroute_upstream_task.go:303`、`bailian_upstream_task.go:286`、`generic_upstream_pricing.go:812,892`。**用户要求的“价格变化后与官网/上游二次比对”在代码层已具备**，无需重复实现；应做的是验证其真实运行有效性并保证不被 R1/R2 绕过。

---

## 建议执行顺序

1. 等并发会话结束对 `service/uterroute_upstream_task.go` 的编辑。
2. 先补 R1 失败测试（先红），再修快照覆盖 `ChannelPriceTiers`/`DiscountRatio`（转绿）。
3. 修 R2 缓存失效联动。
4. 跑 `go test ./service/ ./model/ ./controller/` 与相关 bun 测试回归。
5. 浏览器复核定价页：官方价、渠道价、优特价、折扣、折扣角标在各维度一致。

---

## 5. 定价页浏览器实测（2026-12-01 16:00）

运行中二进制为 13:24 启动，本次修复（15:43–15:59）**未 rebuild、未生效**（未授权不得 restart/kill）。以下仅校验“渠道创建后当前数据状态”，不代表修复后行为。

| 校验项 | 结果 |
|---|---|
| 9 个渠道模型数 | 与创建时一致：Claude-Basic 12 / Pro 9 / Max 13 / Ultra 13 / GPT 各 10 / 优特-精选 85 / 优特-百炼 278 |
| Claude-Basic 12 张卡片折扣 | 全部与「优特价/官方价」数学一致（倍率 0.3 → -70%，缓存读等维度各自精确） |
| 优特-百炼 20 张卡片折扣 | 全部一致（人民币已换算为 USD，倍率 0.8） |
| 优特-精选 18/20 张卡片 | 折扣与组倍率 x0.6 口径一致 |
| 优特-精选 2 张视频卡（MiniMax-H3 / H3-Max） | 角标 -40% 取自组倍率 `(1-0.6)`，但官方价是按秒 `$0.074627/秒`、优特价是按次多档（480p/768p/2k）——**跨计费单位并排显示，易被误读为「相对官方价便宜 40%」**。属既有展示口径，非本次自动更新引入；建议后续单独评审「跨单位时不贴组倍率折扣角标」。 |
| logo | 百炼渠道 Qwen 10 / DeepSeek 4 / Kimi 2 / 首字母回退 4，均按模型自身 product logo，无错误统一 logo |

未解决/未验证：修复代码尚未 rebuild 到运行服务，R1/R2 的运行时效果待授权 rebuild 后复核。
