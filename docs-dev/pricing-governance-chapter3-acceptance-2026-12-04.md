# Uter 定价治理整改 · 第 3 章验收报告

- 执行时间：2026-12-04 22:08–22:30（GMT+8）
- 审计基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 基线工作树：已存在大量未提交改动（含并发会话新增的价格条件身份列）。
  本次执行**未清理、未覆盖、未重置**任何既有改动，全量测试已验证两类改动兼容。
- 最终状态：**PARTIALLY_VERIFIED**
  - 代码级 P0 身份隔离缺陷已彻底修复并有回归门禁；
  - 真实供应商账单 / 账户余额 / 采购合同等外部证据未取得，采购成本 `VERIFIED` 保持 `BLOCKED`，不得升级为 `PASS`。

---

## 1. 结论摘要

| 施工单项 | 状态 | 说明 |
|---|---|---|
| 3.1 官方价回退渠道报价 | 已修复并验证 | `OFFICIAL_REFERENCE` 回退从生产代码彻底删除 |
| 3.2 倍率推导进官方绝对价 | 已修复并验证 | `ratio*2` 写入 `Official.Tiers` 的路径删除 |
| 3.3 Models.dev / LiteLLM 原厂 Provider 身份 | 生产准入已验证 | `modelsdev_official_gate.go`、`vendor_official_pricing_parsers.go` 已接 `OfficialPriceEligible` |
| 3.3 Provider×字段联合语义注册项 | **未完成** | 见 §6 未完成项 |
| 3.4 百炼自有/第三方模型隔离 | 已验证 | 双向用例均通过 |
| 3.5 官方价证据来源保真 | 已修复并验证 | `SourceRecordID`/`SourceVersion` 不再互相冒充 |
| 3.6 采购成本独立验证 | 代码已验证；外部证据 BLOCKED | 三项对账引擎 fail-closed |
| 3.7 写入跨类隐式例外 | 已修复并验证 | AUTO 官方价→销售价例外删除 |
| 3.8 销售价基准声明 | 已验证 | 前端表单、持久化、预览、执行、定时同步全链路已接线 |
| 3.9 Uter-API / Uter Route / 百炼专用语义 | 已验证 | Uter-API 别名推导写渠道字段并标 `DERIVED_FROM_OFFICIAL`+`UNVERIFIED` |
| 3.10 自动同步跨字段覆盖 | 已修复并验证 | 新增数据库回归锁定人工成本与人工销售价 |

---

## 2. 本次修改文件（15 个）

| 文件 | 本次改动 |
|---|---|
| `controller/channel_model_pricing.go` | 重写 `channelUpstreamQuote()`，删除官方价回退；补齐渠道价全计费维度与 `Tiers` |
| `controller/channel_model_pricing_test.go` | 新增 5 个渠道报价身份测试 |
| `controller/channel_model_pricing_view_test.go` | 修正 2 个锁定错误行为的断言 |
| `controller/channel_pricing_display_enrich.go` | `officialTierFromReference()` 只接受绝对价格字段 |
| `controller/channel_pricing_display_enrich_test.go` | 修正 1 个子测试，新增倍率字段拒绝矩阵 |
| `controller/channel_uterapi_preview_test.go` | fixture 改用绝对价字段，新增 ratio-only 拒绝测试 |
| `model/pricing_kind_contract.go` | 删除 `DetectCrossClassWrite` 的 AUTO 跨类例外 |
| `model/pricing_kind_contract_test.go` | 同步更新例外矩阵 |
| `model/channel_model_pricing.go` | `guardPriceWriteToSalePrice` 写入身份改为 `UTER_SALE_PRICE` |
| `model/channel_model_pricing_test.go` | 新增百炼双向用例 + 自动同步保护数据库回归 |
| `model/official_price_evidence_wiring.go` | 证据来源标识不再使用 `ExpressionHash` 冒充 |
| `model/official_price_evidence_wiring_test.go` | 新增证据保真测试 |
| `service/channel_batch_pricing.go` | 修正过时的「前端零引用」注释 |
| `web/src/features/channels/lib/channel-price-display.ts` | 推导报价可展示但保留身份；`official` 显式不参与渠道价判定 |
| `web/src/features/channels/lib/__tests__/channel-price-display.test.ts` | 新增 3 个身份隔离用例 |

> 注意：`model/channel_model_pricing.go`、`model/official_price_evidence_wiring.go`、
> `model/official_price_evidence_wiring_test.go` 在基线时已有未提交改动，
> `git diff` 中包含这些既有改动；上表只列本次第 3 章实际改动。

---

## 3. 关键修复：原始代码 → 修改后代码

### 3.1 官方价回退渠道报价（P0）

原始代码（`controller/channel_model_pricing.go`）：

```go
if official == nil || len(official.Tiers) == 0 {
    return nil
}
return quoteFromTier(official.Tiers[0], "OFFICIAL_REFERENCE", official.Source, nil)
```

修改后：

```go
// 核心隔离规则：没有真实渠道报价时返回 nil。
// 绝不能把 official.Tiers[0] 包装成 upstream_quote。
return nil
```

同时 `ChannelPrice` 分支补齐原缺失的 `PerUnitUSD`、全部计费维度及 `Tiers`，
Uter Route `per_call` 分支补齐 `PerUnitUSD`；`model_ratio*2` 数值与分组折扣语义未变。

### 3.2 倍率推导污染官方绝对价（P0）

原始代码（`controller/channel_pricing_display_enrich.go`）：

```go
ratio, ok := entry["model_ratio"]
input := model.MoneyFromFloat(ratio * 2)
return tier, "per_1m_token", true, true   // derived=true → OFFICIAL_RATIO
```

修改后：

```go
// model_ratio、completion_ratio、cache_ratio 等是倍率或推导依据，
// 不是厂商直接发布的绝对价格。不得将 ratio*2 生成的金额写入
// view.Official.Tiers；这些值由渠道报价/倍率计算链处理。
return model.ChannelPricingTier{}, "", false, false
```

四返回值签名按施工单要求保留，`derived` 恒为 `false`。

### 3.5 证据来源字段混用（P0）

原始代码（`model/official_price_evidence_wiring.go`）：

```go
SourceRecordID: strings.TrimSpace(view.ExpressionHash),
SourceVersion:  strings.TrimSpace(view.ExpressionHash),
```

修改后：

```go
SourceRecordID: "",          // 无上游真实记录 ID 时 fail-closed
SourceVersion: rawHash,      // 内容版本来自原始响应哈希
```

`ExpressionHash` 是计费表达式的规则审计字段，不是来源版本，已停止冒充。

### 3.7 跨类写入隐式例外（P0）

原始代码（`model/pricing_kind_contract.go`）：

```go
if fieldClass == PriceKindClassUterSalePrice &&
    intent.Class == PriceKindClassOfficialPrice &&
    intent.Owner == ChannelPricingOwnerAuto &&
    autoDerivedPriceSource(intent.Source) {
    return false, ""
}
```

修改后：该例外整体删除。写入口 `guardPriceWriteToSalePrice` 的意图身份由
`PriceKindClassOfficialPrice` 改为 `PriceKindClassUterSalePrice`——因为
`InternalPricing` 是销售价规则引擎生成后的产物，本就应带销售价身份。

---

## 4. 全仓同类实例排查清单

| 同类实例 | 位置 | 状态 |
|---|---|---|
| `OFFICIAL_REFERENCE` 生产回退 | `controller/channel_model_pricing.go:357` | 已删除 |
| `OFFICIAL_REFERENCE` 历史占位符 | `channel_pricing_display_enrich_test.go`、`channel-price-display.test.tsx` | 保留为历史数据兼容用例，不再由生产生成 |
| `official.Tiers[0]` → 渠道价 | `channelUpstreamQuote` | 已删除 |
| `official.Tiers[0]` → 百炼渠道价 | `enrichBailianCatalogChannelQuote` | 保留：阿里自有模型「目录价即渠道价」的既定业务语义，第三方模型优先取 `ChannelPriceTiers` |
| `official.Tiers[0]` → Uter-API 渠道报价 | `service/uterapi_catalog.go:639` | 合规：写入 `ChannelPrice` 而非 `Tiers`，标 `DERIVED_FROM_OFFICIAL`+`UNVERIFIED` |
| `ratio*2` → 官方价 | `controller/channel_pricing_display_enrich.go` | 已删除 |
| `ratio*2` → Uter Route 渠道推导 | `service/upstream_uterroute.go`、`generic_upstream_pricing.go` | 保留：渠道推导价，非官方价 |
| `ratio*2` → 销售价基准 | `service/channel_batch_pricing.go`、`web/features/pricing/lib/price.ts` | 保留：销售价规则基准 |
| `ExpressionHash` 冒充证据字段 | `model/official_price_evidence_wiring.go` | 已修复 |
| AUTO 官方价→销售价例外 | `model/pricing_kind_contract.go` + `channel_model_pricing.go` | 已删除 |
| 官方同步覆盖人工成本/销售价 | `UpsertChannelOfficialPricingInTx` | 已有保护 + 新增数据库回归 |

---

## 5. 新增测试完整名称

Go（`controller`）：
- `TestChannelUpstreamQuoteNeverFallsBackToOfficialPrice`
- `TestChannelUpstreamQuotePreservesRealChannelPrice`
- `TestChannelUpstreamQuoteUsesChannelFieldWhenBothPricesExist`
- `TestChannelUpstreamQuoteUterRouteWithoutRatioReturnsNil`
- `TestChannelUpstreamQuoteKeepsUterRouteDerivedIdentity`
- `TestOfficialTierFromReferenceRejectsRatioFields`
- `TestEnrichUterAPIPricePreviewRejectsRatioOnlyPreset`

Go（`model`）：
- `TestBailianThirdPartyCatalogPriceIsNeverOfficial`
- `TestBailianAlibabaOwnedCatalogCanBeOfficialCandidate`
- `TestOfficialEvidencePreservesRawAndNormalizedValues`
- `TestOfficialSyncDoesNotOverwritePurchaseCost`
- `TestOfficialSyncDoesNotOverwriteOperatorSalePrice`

前端（`web/src/features/channels/lib/__tests__/channel-price-display.test.ts`）：
- `official reference is never displayed as channel quote`
- `derived ratio quote remains explicitly classified`
- `missing channel quote never falls back to official price`

---

## 6. 未完成项与阻塞项

### 6.1 Provider×字段联合语义注册项（未完成）

施工单 §3.3.4 要求「每个 Provider 的字段语义映射必须有明确注册项，且必须接入真实 Adapter
生产解析函数」。当前状态：

- **已完成**：Provider 身份与模型家族准入已生产接线
  （`modelsdev_official_gate.go:89,108`、`vendor_official_pricing_parsers.go:906,913,1099,1113`）；
  未知/转售 Provider 无原厂身份时不得进入官方价。
- **未完成**：`ClassifyProviderField()` 仍仅按字段名分类，没有独立的
  `Provider + 字段 + 字段来源` 注册表，Uter-API / Uter Route / 百炼 / Generic
  各自字段语义尚未逐项注册到同一张表。

安全影响有限但不为零：现有证据层（`officialEvidenceSourceEligible`）、字段语义层
（`CanWriteVerifiedPrice` 全部 `UNVERIFIED`）、写入守卫（`GuardOfficialFieldWrite`）
共同阻止了字段名单独晋升身份；但这不等于施工单要求的结构性注册项。

**因此第 3 章不得宣布完全 PASS。**

### 6.2 真实采购成本外部证据（BLOCKED）

- `HasAuthority=false` 时 `ChannelCostVerificationEngine.Verify()` 返回 `BLOCKED:
  AUTHORIZATION_REQUIRED`，已有测试 `TestMonitorCostVerificationWithoutServerAuthorityIsBlocked`
  锁定；`IsVerified()` 恒为 false。
- 真实账单、账户余额变化、采购合同需用户授权的外部凭据，本次未取得，
  按施工单 §3.13 不得伪造 `VERIFIED`，毛利保持 `pending_purchase`。

---

## 7. 门禁执行证据

| 命令 | 退出码 | 命中/结果 |
|---|---|---|
| `GOWORK=off go test ./model/ ./controller/ ./service/ -count=1` | 0 | 三包全通过（16.6s / 91.5s / 47.5s） |
| `GOWORK=off go test ./model -run 'Test.*PriceKind\|...' -count=1 -v` | 0 | 127 个 RUN 命中 |
| `GOWORK=off go test ./controller -run 'TestChannelUpstreamQuote\|...' -count=1 -v` | 0 | 77 个 RUN，42 个顶层 PASS，0 FAIL |
| `GOWORK=off go test ./service -run 'Test.*Provider.*Identity\|...' -count=1 -v` | 0 | 220 个 RUN，169 个顶层 PASS，0 FAIL |
| `bun run vitest run`（渠道 4 个指定文件） | 0 | 4 文件 / 50 用例通过 |
| `bun run vitest run src/features/pricing src/features/channels` | 0 | 146 文件 / 1550 用例通过 |
| `bun run typecheck` | 0 | 无错误 |
| `gofmt -l`（15 个改动文件） | 0 | 无输出 |
| `git diff --check` | 0 | 无错误 |

未删除任何测试、未降低断言、未放宽验证状态门禁。

---

## 8. 四类价格身份样例（隔离 SQLite 测试库）

以下样例来自本次新增的数据库回归测试，是**隔离测试环境的夹具**，不是生产数据，
也不作为真实供应商账单证据：

| 身份 | 字段 | 样例来源 | 验证状态 |
|---|---|---|---|
| `OFFICIAL_PRICE` | `NormalizedPricing` | `officialRecord()`：Source=`bailian-official`，tiers 10/50 | 证据层按来源与模型身份判定 |
| `UPSTREAM_QUOTE` | `ChannelPriceTiers` / `ChannelPrice` | `CHANNEL_CATALOG`（0.12/0.48）、`CHANNEL_DISCOUNT` | `UNVERIFIED` |
| `PURCHASE_COST` | `PurchasePricing` | `operator-confirmed-contract`（人工确认合同） | 自动同步不得覆盖 |
| `UTER_SALE_PRICE` | `InternalPricing` | `ChannelPricingModePerMillionTokens`，input=8，owner=operator | 自动同步不得覆盖 |

渠道样例：
- 百炼自有模型：`qwen-plus` + `ModelProvider=qwen` → `TestBailianAlibabaOwnedCatalogCanBeOfficialCandidate` 通过
- 百炼第三方模型：`deepseek-v4-pro` + `ModelProvider=deepseek` → `TestBailianThirdPartyCatalogPriceIsNeverOfficial` 通过
- Uter-API：`TestChannelUpstreamQuoteUsesTrueChannelPriceForUterAPI`、`TestChannelUpstreamQuotePreservesRealChannelPrice` 通过
- Uter Route：`TestChannelUpstreamQuoteKeepsUterRouteDerivedIdentity` 通过，`DERIVED_FROM_RATIOS` 身份保留
- 官方价存在但渠道价缺失：`TestChannelUpstreamQuoteNeverFallsBackToOfficialPrice` 证明返回 `nil`
- 采购成本无授权 BLOCKED：`TestMonitorCostVerificationWithoutServerAuthorityIsBlocked`

---

## 9. 未解决风险

1. Provider×字段联合语义注册表缺失（§6.1），需要单独施工并逐 Adapter 接生产解析函数。
2. 真实采购成本外部证据缺失（§6.2），保持 `BLOCKED`；不得用目录价、倍率或测试夹具替代。
3. 工作树含并发会话改动，提交前必须再次 `git status` 核对并按文件选择性暂存，禁止 `git add -A`。
