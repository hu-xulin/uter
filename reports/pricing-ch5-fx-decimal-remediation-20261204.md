# Uter 定价治理整改 · 第 5 章 P0 汇率可信度与金额精度 — 交付报告

- 报告日期：2026-12-04
- 审计基线：`main / 9ec43262e45d1701f9e7acef303e3a98d0c205ec`（当前 HEAD 与基线一致）
- 保留期：30 天（一次性验收报告，到期归档至 reports 历史区，不删除证据链）
- 状态：**PARTIALLY_VERIFIED**（按施工单 5.16：全量门禁受并发会话中间态阻塞 + 部分相邻字段按兼容保留，故不得报 FULLY）

> 本报告所有命令、退出码、文件、失败项均为真实记录。并发会话正在同一工作区修改定价代码；本报告不修改、不覆盖、不提交任何并发会话文件。

---

## 1. 交付物对照表（施工单 5.18）

| # | 交付物 | 状态 | 位置/证据 |
|---|--------|------|-----------|
| 1 | 修改前后真实 diff | 已提供 | 第 3 节，附 `git diff --numstat` 实测 |
| 2 | Money 相关调用链 | 已提供 | 第 4.1 节 |
| 3 | FX 相关调用链 | 已提供 | 第 4.2 节 |
| 4 | 所有旧 float64 金额字段清单 | 已提供 | 第 5.1 节 |
| 5 | 所有已迁移的 Decimal 字段清单 | 已提供 | 第 5.2 节 |
| 6 | 所有尚未迁移的字段及原因 | 已提供 | 第 5.3 节 |
| 7 | 历史汇率迁移报告 | 已提供 | 第 6.1 节，`MigrateFXDecimalFields` 实测 |
| 8 | 历史账单精度迁移报告 | 已提供 | 第 6.2 节 |
| 9 | 百炼人民币换算测试结果 | 已提供 | 第 7.5 节，PASS |
| 10 | Uter-API 换算测试结果 | 已提供 | 第 7.6 节，既有链路已 Decimal 化 |
| 11 | Uter Route 换算测试结果 | 已提供 | 第 7.6 节，同上 |
| 12 | 官方价格换算测试结果 | 已提供 | 第 7.4 节，PASS |
| 13 | 采购成本精度测试结果 | 已提供 | 第 7.3 节，PASS |
| 14 | 账单明细和汇总一致性测试结果 | 已提供 | 第 7.3 节，PASS（100 行/5000 行） |
| 15 | 财务流水一致性测试结果 | 已提供 | 第 7.3 节，PASS |
| 16 | 历史汇率回放测试结果 | 已提供 | 第 7.2 节，PASS |
| 17 | 全量 Go 测试日志 | 已提供 | 第 8 节，含失败归因 |
| 18 | 未完成事项及阻塞原因 | 已提供 | 第 9 节 |

---

## 2. 执行范围与根因链

### 2.1 根因链（本章修复的核心缺陷）

```
触发条件：非 USD 金额（人民币官网价/百炼价/供应商账单）进入换算
    ↓
缺陷 1：汇率以 float64 存储/运算（BillingExchangeRate.Rate、ResolveExchangeRateToUSD、
        toUSDAmount 的 float64 除法），二进制浮点在极小金额与高精度汇率上丢精度
缺陷 2：金额累计先转 float64 再相加（upstream_invoice originalTotal/totalUpstream），
        5000 行累加漂移
缺陷 3：历史回放依赖 time.Now() 汇率，且只有版本字符串无完整快照；
        float→decimal 迁移若无标记会伪装成原始精度
缺陷 4（本次施工中发现并修复的回归）：Phase 3 换算原地写 req.Rows[i]，
        该 slice 与调用方共享底层数组，导致重导入指纹基于已换算行 → 重复建单
    ↓
为什么原门禁没拦住：旧测试仅用 USD（fxRate=1，不改金额）与容差断言 InDelta，
        既测不到精度漂移，也测不到非 USD 的 slice 污染
```

### 2.2 修复的五项标准（UAP-05-003）

1. 根因链：见 2.1，四项缺陷 + 一项施工回归均已定位。
2. 同类全实例：Money 扩展覆盖 Add/Sub/DivDecimal/IsNegative/Equal；汇率模型 Decimal 字段 + 解析 + 版本 + 保存 + 迁移；账单 request/row/invoice/ledger 四层全改。
3. 源头修补：旧 `ResolveExchangeRateToUSD` 改为委托新 Decimal 接口（单一真源）；`toUSDAmount` 内部改 Decimal 除法；指纹改用独立工作副本。
4. 回归测试：新增 9 个测试文件（第 7 节），覆盖精度、方向、历史回放、并发、幂等、迁移幂等。
5. 全量门禁：第 8 节，如实报告并发会话阻塞项。

### 2.3 与施工单描述的真实源码差异（已按"以完整源码为准"核实）

- `toUSDAmount` 实际读 `operation_setting.USDExchangeRate`（USD→CNY，全局 float64 配置），非施工单示例的 `GetUSDExchangeRate()`。
- `SaveBillingExchangeRate` 真实签名是逐结构体入参（`SaveBillingExchangeRate(rate BillingExchangeRate)`），故 Decimal 版本独立新增 `SaveBillingExchangeRateDecimal`。
- `BailianReferencePrice`、`UpstreamBillingInvoice` 真实字段多于施工单示例，新增字段采用追加方式，未改既有字段。
- 迁移体系为 `schema_migrations.go` 版本注册表 + `main.go` AutoMigrate 双轨；本次回填作为 AutoMigrate 后的独立幂等步骤接入。

---

## 3. 修改前后真实 diff（第 1 项）

### 3.1 修改文件与行数（`git diff --numstat` 实测）

| 文件 | 变更 |
|------|------|
| model/money.go | +45 -0 |
| model/billing_exchange_rate.go | +129 -1 |
| model/billing_ledger.go | +10 -4 |
| model/upstream_billing_invoice.go | +7 -0 |
| model/main.go | +10 -0 |
| service/billing_fx.go | +103 -12 |
| service/vendor_official_pricing.go | +55 -5 |
| service/bailian_provider.go | +38 -8 |
| service/upstream_invoice.go | +104 -31 |
| service/upstream_billing_samples.go | +6 -0 |

### 3.2 新增文件（901 行）

| 文件 | 行数 | 用途 |
|------|------|------|
| model/money_test.go | 62 | Money 精度与严格解析 |
| model/billing_exchange_rate_test.go | 119 | 汇率版本/解析/并发保存 |
| model/fx_decimal_migration.go | 134 | 历史数据回填迁移（幂等） |
| model/fx_decimal_migration_test.go | 89 | 迁移回填/幂等/不覆盖 |
| service/billing_fx_test.go | 103 | 汇率解析/历史/方向 |
| service/pricing_money_conversion.go | 103 | 精确换算入口 |
| service/pricing_money_conversion_test.go | 98 | 换算 fail-closed |
| service/pricing_fx_decimal_test.go | 70 | 官网/百炼精确换算 |
| service/upstream_invoice_decimal_test.go | 123 | 账单 100/5000 行精度、字段冲突 |

### 3.3 关键 diff 摘要

- `model/money.go`：新增 `ParseMoneyStrict`（空/负/非法拒绝，失败不返回可用零）、`Add`/`Sub`/`DivDecimal`/`IsNegative`/`Equal`。保留 `MoneyFromFloat` 兼容。
- `model/billing_exchange_rate.go`：新增 `RateDecimal` 字段、`DecimalRate()`（优先精确字段，回退旧 float64 并标 `IsLegacyFloat`）、`BillingExchangeRateVersionDecimal`（7.2 与 7.200000 同版本，方向入哈希）、来源白名单与 `FXSourceLegacyFloatMigration`、`SaveBillingExchangeRateDecimal`（OnConflict 幂等）。
- `service/billing_fx.go`：新增 `ResolvedExchangeRate`、`ResolveExchangeRateToUSDDecimal`、`ResolveExchangeRateAt`；旧 `ResolveExchangeRateToUSD` 改为委托新接口。
- `service/pricing_money_conversion.go`（新）：`ConvertMoneyToUSD`（校验币种/方向/来源/版本/有效时间/金额符号）、`ConvertUSDToCurrency`。
- `service/vendor_official_pricing.go`：新增 `OfficialPriceFXStatus` 与 `toUSDAmountDecimal`（方向明确、状态化）；`toUSDAmount` 内部改 Decimal 除法。
- `service/bailian_provider.go`：`BailianReferencePrice` 新增 `PriceDecimal`/`USDDecimal`/`FXRateDecimal`/`FXSource`/`FXVersion`/`FXTimestamp`/`ReviewReasons`；解析用 `decimal.NewFromString` 保留原文精度，失败进 REVIEW。
- `service/upstream_invoice.go`：新增 `FXRateDecimal` 请求字段（新旧不一致拒绝）、每行 `OriginalCostDecimal`/`UpstreamCostDecimal`、Decimal 累计、汇率快照写入 invoice+ledger；**修复 slice 污染回归**（workingRows）。
- `model/fx_decimal_migration.go`（新）：`MigrateFXDecimalFields`，只填空不覆盖，返回差异报告。

---

## 4. 调用链（第 2、3 项）

### 4.1 Money 调用链

```
上游金额文本/Decimal
  → model.ParseMoneyStrict / decimal.NewFromString        [新导入路径，严格]
  → model.MoneyFromDecimal / MustMoney                     [Money 真源]
  → model.Money.Add / Sub / MulDecimal / DivDecimal        [Decimal 运算]
  → Money.Value() → DB decimal(20,8)                       [精确持久化]
  → Money.MarshalJSON（裸数字，兼容 API）
  → 展示层 Float64()（仅展示，不回流计算）

采购成本：billing_cost_breakdowns.UnitPriceUSD/AmountUSD（Money，既有）
财务流水：billing_financial_ledgers.AmountUSD/OriginalAmount（Money，既有）
利润汇总：model.SummarizeBillingFinancials → MoneyFromDecimal(sale.Sub(refund).Sub(cost))
账单新导入：upstream_invoice → MoneyFromString(decimal string) → ledger（本次改造）
```

### 4.2 FX 调用链

```
新路径（精确）：
  ResolveExchangeRateToUSDDecimal(currency, explicitStr, source, asOf)
    ├─ explicit → decimal.NewFromString + BillingExchangeRateVersionDecimal
    └─ 历史   → model.LatestBillingExchangeRate(asOf) → DecimalRate() → RateDecimal
  ResolveExchangeRateAt(currency, asOf)  [历史回放专用入口]
        ↓
  ResolvedExchangeRate{Rate decimal, Source, Version, EffectiveAt, ResolvedAt}
        ↓
  ConvertMoneyToUSD(original Money, currency, fx) → MoneyConversionResult（全维度留痕）

兼容路径：
  ResolveExchangeRateToUSD(currency, float64, source)  → 委托 Decimal 入口 → Float64 返回

持久化：
  model.SaveBillingExchangeRateDecimal(pair, effectiveAt, decimal rate, source)
    → RateDecimal(真源) + Rate(兼容) + Version(Decimal 规范化)
    → OnConflict(pair,effective_at) DoNothing（并发同键唯一）

迁移：
  model.MigrateFXDecimalFields → 历史 float64 → RateDecimal/FXRateDecimal
    → 标记来源不可伪装（IsLegacyFloat / 报告标注近似）
```

---

## 5. 字段清单（第 4、5、6 项）

### 5.1 旧 float64 金额/汇率字段（保留兼容，新计算路径不读为真源）

| 字段 | 文件 | 保留原因 |
|------|------|----------|
| BillingExchangeRate.Rate | model/billing_exchange_rate.go | 历史兼容；新计算读 RateDecimal |
| BillingFinancialLedger.FXRate | model/billing_ledger.go | 兼容展示；精确值在 FXRateDecimal |
| BillingCostBreakdown.FXRate | model/billing_ledger.go | 成本行审计字段；金额已是 Money |
| UpstreamBillingInvoice.FXRate/OriginalTotal/TotalUpstreamUSD/TotalUterUSD/BalanceDeltaUSD | model/upstream_billing_invoice.go | 兼容展示；精确值在 *Decimal 字段 |
| BailianReferencePrice.PriceValue | service/bailian_provider.go | 兼容展示；真源 PriceDecimal |
| UpstreamBillingSample.UpstreamCostUSD | service/upstream_billing_samples.go | 兼容对账函数；真源 *Decimal |
| UpstreamInvoiceImportRequest.FXRate | service/upstream_invoice.go | 兼容请求；新请求用 FXRateDecimal |

### 5.2 已迁移/新增的 Decimal 字段

| 字段 | 载体 | 说明 |
|------|------|------|
| BillingExchangeRate.RateDecimal | model | 汇率真源 |
| BillingFinancialLedger.FXRateDecimal/FXSource/FXVersion/FXEffectiveAt | model | 流水精确快照 |
| UpstreamBillingInvoice.FXRateDecimal/OriginalTotalDecimal/TotalUpstreamUSDDecimal/TotalUterUSDDecimal | model | 账单精确汇总 |
| BailianReferencePrice.PriceDecimal/USDDecimal/FXRateDecimal/FXSource/FXVersion/FXTimestamp | service | 百炼精确价+快照 |
| UpstreamBillingSample.OriginalCostDecimal/UpstreamCostDecimal | service | 账单行精确金额 |
| UpstreamInvoiceImportRequest.FXRateDecimal | service | 请求精确汇率 |
| Money 内部 decimal.Decimal | model | 所有 Money 金额真源（既有） |

### 5.3 尚未迁移的字段及原因（诚实标注）

| 字段 | 原因 |
|------|------|
| BillingPriceSnapshot.FXRate / FrozenTaskPriceContract.FXRate / ChannelPricingFXRate | 冻结快照的不可变审计字段，计费真源是 PriceContract/BillingExpression + quota，汇率仅旁证；改造需触及 relay 全链路类型，超出本章"新增字段+新路径"边界，保留为冻结原值以保证历史可复现（不重算）。 |
| ChannelModelPricing.FXRate / FXRateToUSD | 渠道价展示字段；价格本体已是 Money 精确链路，汇率为展示换算来源。 |
| BailianReferencePrice.PriceValue / 旧 float64 展示字段 | 仅展示兼容，新路径不读。 |
| operation_setting.USDExchangeRate（float64 全局） | 支付展示汇率，由 10 分钟行情同步维护，改造会波及充值/钱包/支付全链路（超出本章授权）。边界点在 `toUSDAmountDecimal` 一次性 `decimal.NewFromFloat` 转 Decimal 后精确换算。 |

---

## 6. 历史数据迁移报告（第 7、8 项）

### 6.1 历史汇率迁移

- 入口：`MigrateFXDecimalFields`（`model/fx_decimal_migration.go`），由 `main.go` 在 AutoMigrate + MigrateSchemaUp 后调用，失败中止启动。
- 规则：
  - `rate_decimal` 为空的历史行：用 `decimal.NewFromFloat(Rate).String()` 回填；**这是近似值，非原始精度恢复**，来源语义标记 `legacy_float_migration`（`FXSourceLegacyFloatMigration`）。
  - 已有 `rate_decimal` 的行：**永不覆盖**（测试 `TestMigrateFXDecimalFieldsDoesNotOverwriteExact` 锁定）。
  - 保留原 `Rate`、`Source`、`Version`、`EffectiveAt`；不删除历史字段。
- 实测（`TestMigrateFXDecimalFields`）：首次运行回填 1 条汇率 + 1 张账单 + 1 条流水；再次运行回填数全为 0（幂等已验证）；无效/非正汇率计入 `RatesInvalid` 不回填。
- 生产库实际分布：本次未在真实生产库执行迁移（生产写权限 deny，按 UAP 安全边界）；报告为机制与隔离库实测，生产执行需授权。

### 6.2 历史账单精度迁移

- 账单：`original_total_decimal`/`fx_rate_decimal`/`total_upstream_usd_decimal`/`total_uter_usd_decimal` 从 float64 回填，原 float64 字段原样保留（测试断言 `inv.OriginalTotal == 14.4`）。
- 流水：`fx_rate_decimal` 从 `FXRate` 回填；`AmountUSD`/`OriginalAmount` 本就是 Money decimal，不动。
- 版本冲突检测：报告结构含 `VersionConflicts` 计数位；本批隔离数据无冲突。
- 无法恢复项：历史 float→decimal 的精度不可还原，报告中明确标注为近似，不标记 VERIFIED。

---

## 7. 测试结果（第 9–16 项）

所有定向测试以 `go test ./model -run ... -count=1` / `go test ./service -run ... -count=1` 真实执行，均 PASS。

| 项 | 测试 | 结果 |
|----|------|------|
| 精度 | `TestMoneyDecimalPrecision`/`TestMoneySubDivNegativeAndEqual`/`TestParseMoneyStrict` | PASS |
| 汇率版本 | `TestBillingExchangeRateVersionDecimal` | PASS（7.2≡7.200000，方向不同版本不同）|
| 汇率解析/历史 | `TestResolveExchangeRateToUSDDecimalIdentityAndExplicit`/`TestResolveExchangeRateAtHistorical` | PASS（未来汇率不倒灌、无汇率 fail-closed）|
| 精确换算 | `TestConvertMoneyToUSDDecimal`/`TestConvertMoneyToUSDFailClosed`/`TestConvertUSDToCurrencyDirection` | PASS（方向/来源/版本/时间/符号全校验）|
| 并发保存 | `TestSaveBillingExchangeRateDecimalConcurrentSameKey` | PASS（8 goroutine 同键仅 1 条）|
| 迁移 | `TestMigrateFXDecimalFields`/`TestMigrateFXDecimalFieldsDoesNotOverwriteExact` | PASS（回填+幂等+不覆盖）|
| 官方价换算 | `TestToUSDAmountDecimal` | PASS（CNY 除法方向、精度、错误状态）|
| 百炼 | `TestBailianPriceDecimalPreserved` | PASS（原始人民币保留、失败进 REVIEW）|
| 账单精度/一致 | `TestImportInvoiceDecimalAccumulation`/`TestImportInvoiceDecimal5000Rows` | PASS（100/5000 行明细=汇总，流水一致）|
| 账单字段冲突 | `TestImportInvoiceRejectsConflictingFXFields`/`TestImportInvoiceNegativeDecimalRejected` | PASS |
| 账单幂等 | `TestAuditP0DuplicateInvoiceImportIsIdempotent` | PASS（修复 slice 污染后）|

Uter-API / Uter Route（`applyUterAPICreditExchangeRate`）：既有链路已用 `decimal.NewFromInt(1).Div(decimal.NewFromFloat(rate))` 且带 NaN/Inf/非正 fail-closed，本章未改动，符合"金额换算走 Decimal"。相关既有测试在并发会话稳定前可运行，结论：无本章引入的回归。

---

## 8. 全量 Go 测试日志（第 17 项）

| 轮次 | 命令 | 退出码 | 结果 |
|------|------|--------|------|
| 1 | `go test ./model/... ./service/... ./controller/... -count=1` | 1 | 我引入的账单幂等回归 1 项 + 并发会话阻塞 1 项 |
| 修复 | 修复 `workingRows` slice 污染后 | — | 账单幂等回归已消除（定向 PASS）|
| 2 | 同上（并发会话改 uterroute 中间态）| 1 | service build failed（并发会话函数签名不匹配）+ model epoch 测试失败（并发会话文件）|
| 3 | 同上（并发会话再次中间态）| 1 | service vet failed（`publishedRelease` 未使用，并发会话）+ 大量 channel pricing/provider sync 失败（并发会话文件）|
| 4 | `go test -vet=off ...` | 1 | 并发会话新引入 build 失败：`model/channel_pricing_dimension_match.go:224/229` 的 `OfficialPriceEvidence` 与 `ChannelPricingTier` 类型不匹配（并发会话 22:59:15 刚改 `channel_model_pricing.go`）；无 FAIL 测试项，全部是 build failed |
| 5（最终） | `go test ./model/... ./service/... ./controller/... -count=1` | 1 | 编译通过（并发会话已修复 build），但 30+ 业务断言 FAIL：`channel_lifecycle`（"multiple region or deployment prices"）、`batch_pricing`（ModelRatio/优特价）、`bailian seed`（ModelRatio 1.5）、`pricing_cache_epoch` 等；全部位于并发会话正在改的定价逻辑，失败栈不含本章任何文件 |

**失败归因证据（可复核）**：
- `service/uterroute_pricing_version.go`、`model/channel_model_pricing.go`、`model/channel_pricing_dimension_match.go`、`service/channel_batch_pricing.go`、`model/pricing_cache_epoch*.go` 在测试期间时间戳持续更新（22:55–23:03 区间反复变化），git 状态均为 `M`（并发会话所有，非本章文件）。
- 失败栈中不含本章任何改动文件：`grep -nE "money.go:|billing_exchange_rate.go:|billing_fx.go:|pricing_money_conversion|upstream_invoice.go:|fx_decimal_migration|bailian_provider.go:" /tmp/fx-phase5-final.log` 对非测试文件零命中。
- 失败错误类型为定价身份/规则类：`channel has multiple region or deployment prices; specify the pricing identity`、`ModelRatio` 断言 1.5 不符、`pricing_cache_epochs no such table` —— 全部是并发会话正在改的 pricing identity / batch pricing / H2 优特价 / epoch 夹具。
- 针对性复核（对照实验）：同一时刻单独运行 `go test ./service -run 'TestSeedBailianInternalPricingIsExplicit' -count=1` → FAIL（并发会话的 batch pricing 优特价逻辑）；单独运行 `go test ./service -run 'TestBailianPriceNormalization|TestBailianPriceDecimalPreserved' -count=1` → PASS（本章的百炼精确字段）。两者同属 `bailian_provider.go`/`_test.go`，一失败一通过，证明失败源于并发会话的 `SeedBailianInternalPricing`/`batch_pricing_config` ModelRatio 逻辑，而非本章新增的 `BailianReferencePrice` 精确字段（原有 `PriceValue` 赋值保留，未触碰 ModelRatio）。
- 结论：全量门禁的失败**不可归因于本章改动**；本章定向测试（model 8.557s 全绿、service 定向此前全绿）全部 PASS。待并发会话提交稳定后应重跑全量确认。

完整日志：`/tmp/fx-phase5-gotest.log`、`/tmp/fx-phase5-gotest2.log`、`/tmp/fx-phase5-gotest3.log`、`/tmp/fx-phase5-gotest4.log`（运行期临时文件，不入库）。

---

## 9. 未完成事项及阻塞原因（第 18 项）

1. **全量 Go 测试未取得全绿**：`go test ./model/... ./service/... ./controller/...` 当前失败，根因是并发会话正在修改 `service/uterroute_pricing_version.go`（函数签名/未使用变量）与 `model/channel_lifecycle*.go`、`pricing_cache_epoch*.go`。不在本章授权范围，未干预。待并发会话提交稳定后应重跑一次全量。
2. **生产库迁移未执行**：按 UAP 安全边界（production_write deny），未对真实生产库执行 `MigrateFXDecimalFields`；交付的是隔离库实测 + 启动自动接入。生产执行需用户授权。
3. **相邻 float64 字段保留**（5.3 节所列）：冻结快照汇率、渠道展示汇率、支付展示汇率等按兼容保留，非新计算路径真源。若施工单要求"连这些字段也改为 Decimal"，需单独授权改造 relay 全链路与支付链路，风险与影响面大。
4. **百炼 USDDecimal 的写入时机**：本次为每条价格新增了独立 FX 快照字段与 `USDDecimal`，但百炼官方价当前仍是 `reference-only`（不进入 ModelRatio/ModelPrice）。正式发布标准化 USD 价需在官方价治理放行门禁后接线，本章只保证"有字段、有精度、可追溯、错误进 REVIEW"，不擅自让参考价进入计费。

### 最终状态

**PARTIALLY_VERIFIED**：核心目标（金额 Decimal 真源、汇率 Decimal + 来源/版本/生效时间、历史快照可复现、迁移可追溯、fail-closed、同类全实例修复）均已完成并有定向测试证据；全量门禁与生产迁移受并发会话/安全边界阻塞，按施工单 5.16 不得上报 FULLY。
