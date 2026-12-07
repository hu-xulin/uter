# Uter 定价治理统一技术方案 v2.0 — 第四次独立代码审计报告

- **审计对象**：WorkBuddy 在 `uter` 仓库开发的定价治理代码（含 00:00–00:35 最新改动）
- **审计依据**：《Uter 定价治理统一技术方案（优化定稿建议版）》v2.0 / 2026-12-03（唯一准绳）
- **代码基线**：HEAD `c31d8b6f6`（v1.9.48）+ 未提交工作区改动；审计时点 2026-12-04 **00:52–00:55**
- **审计方式**：完全独立、只读。不采信工作区任何既有审计报告或审计处置文档；全部结论来自本轮重新读码 + 全仓接线扫描 + 门禁实测。未修改任何 WorkBuddy 代码。
- **本轮焦点**：从头复核全部条款；判定第三次审计（23:57 快照）后 13 个源码文件 + 4 份处置文档的改动效力；给出每项偏差的优化措施。

---

## 1. 总体裁定

**裁定：`PARTIALLY_VERIFIED` / 整体 `PARTIALLY_BUILT`。契约层持续加固，写入主权首次获得真实否决权，核心治理仍三缺其二。**

本轮最重要的变化：**P0-1 写入主权守卫从"NOP"跨越到"有效部分覆盖"**——新增 `GuardPriceWriteBySource` 基于精确的"官方标价源"集合做独立否决，接入 4 个真实写入口，且生产代码确实存在会触发拒绝的来源字符串（如 `official_api`）。但审计发现一条**绕过路径**：`UpsertChannelOfficialPricingInTx` 直接写 `InternalPricing` 且不经过守卫。P0-2（原子发布）、P0-3（监测同源自证）维持未修复。

### 判定框架
- **L1 契约层**：定义 + 单测；**L2 生产接线**：被真实生产代码调用；**L3 有效治理**：调用改变行为、fail-closed、可证伪。仅 L2/L3 算"已实现"（方案 §16.1）。

### 相对上一轮（R3）的接线进度
| 组件 | R3（23:57） | R4（00:55） | 变化 |
|---|---|---|---|
| 写入主权（§2.3） | 1 个 NOP 调用 | **4 个有效否决调用 + 1 条绕过路径** | ↑↑ 重大改善但有缺口 |
| 销售价基准声明（§6.2） | 只存不读 | **接入批量定价 fail-closed 链** | ↑ 新增 |
| parity 官方金额口径（H8） | 与展示层矛盾 | **统一为估算**（O8 采纳） | ↑ 新增 |
| 原子发布（§10） | 0 | 0（仅 AutoMigrate） | — P0 维持 |
| 监测同源自证（§12.2） | 表达式渠道残留 | 表达式渠道残留（无 SHARED_ENGINE 标记） | — P0 维持 |
| 官方价证据落库（§3.3） | 无 | 无 | — |
| 六态（§12.4）/字段语义（§4.5）/成本引擎（§4.6） | 0 | 0 | — |
| Comparison API（§8） | 前端零消费 | 前端零消费 | — |

---

## 2. 本轮源码增量（mtime 客观证据）

| 时间 | 文件 | 本轮独立判定 |
|---|---|---|
| 23:59:10 | `service/upstream_monitor_billing.go` | 监测计费链再改动（+217 行），同源引擎仍在 |
| 00:11:44 / 00:13:41 | `model/pricing_kind_contract.go` + 测试 | 新增 `IsOfficialListingSource`/`GuardPriceWriteBySource` |
| 00:15:44 | `model/channel_model_pricing_test.go` | 写入守卫测试 |
| 00:17:31 / 00:17:57 | `service/channel_pricing_audit.go` + 测试 | parity 口径统一（OFFICIAL_RATIO→估算） |
| 00:19:28 | `service/uterapi_catalog.go` | 小改动 |
| 00:19:36 / 00:19:47 | `model/channel_model_pricing.go` / `price_verification_status_test.go` | 4 个写入口接入守卫 |
| 00:21:47 | `model/pricing_release_test.go` | 发布测试（生产仍零接线） |
| 00:35:13 / 00:35:31 | `service/channel_batch_pricing.go` / comparison test | 基准声明接入批量定价 |

---

## 3. 本轮确认的积极变化

### G1 写入主权守卫获得真实否决权（P0-1 部分修复）
`model/pricing_kind_contract.go:195-231`：
- `officialListingSources` 精确集合（8 个值）+ `IsOfficialListingSource()`（精确匹配，非前缀，避免误伤合法来源）。
- `GuardPriceWriteBySource(field, source, owner)`：仅在目标是 `PURCHASE_COST`/`UTER_SALE_PRICE` 字段**且**来源为官方标价源时，构造 `PriceWriteIntent` 交 `DetectCrossClassWrite` 否决。
- **独立于 owner 判定**，不与 bySource 形成同义反复。
- 生产接线 4 处：`SetChannelPurchaseCostFor`（:436）、`SetChannelInternalPricingFor`（:1696）、`WithAudit`（:1753）、`IfVersionFor`（:1827）；委托函数 `SetChannelInternalPricing`、`IfVersion` 空版本路径经 For 版覆盖——**销售价写入口覆盖完整**。
- **可触发性实证**：`service/upstream_uterroute.go:1183` 的 `Source: "official_api"` 确在精确集合内；单元测试 `TestGuardPriceWriteBySourceMatrix` 锁定拒绝矩阵。

### G2 销售价基准声明接入（§6.2）
`service/channel_batch_pricing.go:533-542` 调用 `validateDeclaredBasePriceKind`（:1394-1429）：显式 `base_price_kind` 与 basis 冲突时 fail-closed 跳过；未声明时走 `LegacyBasisToBaseKind` 等价映射（零行为回归）。字段 `BasePriceKind` 加入 `BatchPricingOptions` 与 `channelManualBatchPricingConfig`（`base_price_kind,omitempty`）。`ValidateBaseDeclaration` 首次接入生产链。

### G3 parity 官方金额口径统一（H8）
`service/channel_pricing_audit.go:290-305`：`HasOfficial` 改用 `!priceClass.DerivedFromOfficial`；`OFFICIAL_RATIO` 从"官方金额"移入 `HasOfficialEstimate`。消除与展示层 `controller:258` 的同价双身份矛盾（R3 报告的 O8 建议被采纳）。

---

## 4. 遗留核心缺陷（P0）

### P0-1（残留）官方价同步链写销售价绕过守卫
**证据**：`model/channel_model_pricing.go:1427`（新建行）与 `:1469`（更新行）——`UpsertChannelOfficialPricingInTx` 直接把 `record.InternalPricing` 写入销售价字段，**不调用** `GuardPriceWriteBySource`。该 record 来自 `service/upstream_uterroute.go:1686`，`Source: "uterroute-official"`，其 `InternalPricing` 由官方价派生。虽然 `uterroute-official` 不在 `officialListingSources` 精确集合内（即当前不会触发拒绝），但这正说明守卫的**来源集合不覆盖官方价同步链来源**，跨类写入可经此路径发生。方案 §2.3"所有价格写入必须通过统一守卫"仍未完全达成。

**优化措施 O1**：
1. 在 `UpsertChannelOfficialPricingInTx` 的 `:1469` 覆盖分支前调用 `GuardPriceWriteBySource("internal_pricing", internalPricingSource(record.InternalPricing), PricingOwnerForSource(...))`，拒绝则跳过该行的 InternalPricing 覆盖（保留官方价写入）。
2. 将 `uterroute-official`、`uterroute-official-api` 纳入 `officialListingSources`（或引入语义化判定：凡 `PriceKindClassOfficialPrice` 来源写的销售价字段一律守卫），避免精确集合随新来源扩充而漏放。
3. 静态守卫测试：扫描 `channel_model_pricing.go` 全部 `InternalPricing =` 赋值点，断言其所在函数包含 `GuardPriceWriteBySource` 或经 `pricingReplaceableByOwner` 的守卫路径。

### P0-2 两阶段原子发布零生产接线（§10.2/10.3）
**证据**：`grep ActivatePricingRelease` 非测试引用仅 `pricing_release.go:143`——**回滚函数内部自调用**，非外部生产入口；无 STAGED 记录创建，`diff_json`/`rollback_of` 全仓零命中。自动同步链仍直接落库。

**优化措施 O2**：（同 R3，维持）
1. 同步链改 staging→CAS→activate；批次全部必需模型成功后 `ActivatePricingRelease(tx, ...)`。
2. 任一必需模型失败 → 保留旧 ACTIVE、该渠道批次不发布（其他渠道继续）。
3. 回滚前代码级人工变更检测（当前仅注释 `pricing_release.go:102`）。

### P0-3 监测同源自证（§12.2）
**证据**：`service/upstream_monitor_billing.go:323` 仍调用与结算 `tiered_settle.go:262` 相同的 `billingexpr.ComputeTieredQuotaWithRequest`；本轮 `theoreticalQuotaFromExpression`（:306）虽"evaluates frozen tiered/expression form"，但调用点仍会落到共享引擎。`grep SHARED_ENGINE|INDEPENDENT|derivation` 在监测输出零命中——R3 建议的"独立标记"未采纳。

**优化措施 O3**：
1. `theoreticalQuotaFromExpression` 改为独立解析实现，不调用 `billingexpr`；无法独立重算返回 `UNVERIFIED`。
2. 监测输出增加 `derivation: INDEPENDENT|SHARED_ENGINE`，前端对 SHARED_ENGINE 的 PASS 标注"未经独立验证"。
3. 补错误注入测试：结算侧注入倍率/单位错误，断言监测报 MISMATCH。

---

## 5. 硬约束 H1–H8 总表

| 约束 | 本轮判定 | 关键证据 | 优化措施 |
|---|---|---|---|
| H1 官方价唯一 | ⚠️→改善 | 派生价展示降级 + parity 口径统一（G3）+ 官方标价源不得写成本/销售价（G1）；但 Upsert 绕过（P0-1） | O1 |
| H2 优特价唯一入口 | ❌ 违规旁路 | `bailian_provider.go:668,830` 官方目录直写 `SetChannelInternalPricingFor`（来源非官方标价源，守卫不拦） | O5：改经 batch_pricing_config |
| H3 角标规则 | ✅ 保持 | 前端 price.ts 同档匹配；后端 FIRST_TIER_INPUT | 维持 |
| H4 手动模型边界 | ✅ | fail-closed 三重开关 | 维持 |
| H5 人工配置保护 | ✅ | OverwriteManual 恒 false + 守卫测试 | 维持 |
| H6 自定义渠道隔离 | ⚠️ 部分 | 分流存在，无 Adapter 契约 | O7c |
| H7 禁止虚假验证 | ✅ | 无凭据 BLOCKED、派生标记、发票恒 BLOCKED | 维持 |
| H8 单一价格真源 | ⚠️→改善 | parity 双身份已消除（G3）；状态枚举仍五套、任务态未拆（task.go 仅 SUCCESS/FAILURE） | O10 |

---

## 6. §14 异常测试矩阵

- **已覆盖**（约 17/29）：NaN/Inf、上游价缺失、STALE、转售冒充、相似名拒绝、单位不一致、Token↔按秒拒绝、DERIVED 标记、汇率幂等、时间档位边界、人工价保护、手动模型边界、并发 CAS、发布中断、账单缺失 BLOCKED、回滚版本 CAS、**本轮新增：跨类写入拒绝矩阵**（`TestGuardPriceWriteBySourceMatrix`）。
- **未覆盖**（高风险）：官方价为 0 的发布拒绝、汇率方向错误阻止发布、充值折扣重复应用、夏令时切换、测试夹具冒充真实账单、回滚遇新人工修改、错误注入后监测报 MISMATCH。

**优化措施 O9**：按上列 7 项补定向测试，绑定方案 §14 场景编号，作为发布门禁必过项。

---

## 7. 其余偏差与优化措施

### P1-1 官方价维度证据无落库（§3.3）
`official_price_evidence` 全仓零命中；`OfficialPriceEvidence` 引用仅在契约定义/一致性守卫签名内；`PriceConsistencyGuard{}`、`ChannelCostVerificationEngine{}` 零生产构造。存储仍 tier 级 + 模型级 `ChannelOfficialVerified` 布尔。
**O4**：新增证据表 + 写入链同步落证据；发布前 `PublishableDimensions` 判定；取消 crosscheck 对权威来源的"命中即通过"豁免。

### P1-2 比较 API 参数与前端消费（§8）
controller 仅读 `model/channel_id/group`，缺 `dimension`/`at`；float64 序列化；前端 `grep pricing/comparison` 零命中。
**O6**：解析 dimension/at；Decimal 字符串；前端影子比对；补 handler 测试。

### P1-3 六态/字段语义/成本引擎零接线（§12.4/§4.5/§4.6）
`ResolveDimensionVerdict`、`ClassifyProviderField`、`ChannelCostVerificationEngine` 非测试引用均为 0。
**O7**：分别接入监测 run 输出、generic 字段解析、成本对账链。

### P1-4 定价页 Logo 占位（§13.3）
`model-card.tsx:1253` 仍 `{modelIcon || (<span>{initial}</span>)}`。
**O8b**：改统一"资源缺失"状态（中性图标 + tooltip）。

### P2-1 档位元数据与 NOT_APPLICABLE（§7.2/§7.5）
`baseline_tier`/`tier_selection_strategy`/`NOT_APPLICABLE` 全仓零命中。
**O11**：解析结果增 TierMetadata；缺失维度显式标 NOT_APPLICABLE。

### P2-2 缓存全维失效不完整（§11）
8 维中仅 FX、PricingRule 有单维生产者，其余仍靠全量 Bump。
**O12**：各生产者补 `InvalidateCacheDimension(dim)`。

### P2-3 销售价 Decimal 不彻底（§6.4/§5.2）
基准价结构 `*float64`（`channel_model_pricing.go:503`）、展示 `input / 2` float；Uter-API 源值 float64 经 `NewFromFloat`。
**O13**：基准价与展示除法改 decimal；Uter-API 源值不用 float 中转。

### P2-4 状态双真源与任务态（§9.1）
`PriceVerificationUnverified` 与 `PriceVerificationUnverifiedValue` 并存；`task.go` 无 BLOCKED/PARTIALLY_COMPLETED。
**O10**：合并双常量；补任务态。

---

## 8. 门禁复核证据（本轮实际执行）

| 命令 | 结果 |
|---|---|
| `gofmt -l`（6 个本轮改动文件） | ✅ exit 0，无输出 |
| `go test ./model/ -run 'TestClassifyPriceKind\|TestGuardPriceWriteBySource\|TestIsOfficialListingSource\|TestPricingRelease\|TestCacheInvalidation\|TestPriceVerification\|TestPriceConsistencyGuard\|TestOfficialPriceEvidence' -count=1` | ✅ ok 2.682s |
| `go test ./service/ -run 'TestPriceWriteSovereignty\|TestGuardPriceWrite\|TestBaseDeclaration\|TestDeclaredBase\|TestPricingComparison\|TestCostVerification\|TestReconcileBilling\|TestVerificationChain\|TestProviderField' -count=1` | ✅ ok 3.300s |
| `go test ./controller/ -run 'OfficialPricesCache\|ChannelPricingAudit\|Parity\|ChannelModelPricingView' -count=1` | ✅ ok 3.078s |
| `cd web && bun run typecheck`（tsgo -b） | ✅ 无错误 |

**限定**：单测绿只证明契约函数正确，不证明生产写入路径经过守卫。本轮虽新增 4 个写入口接线测试，但 `UpsertChannelOfficialPricingInTx` 的绕过路径无任何用例覆盖（见 P0-1）。

---

## 9. 审计限制

1. **时点性**：工作区实时变动，本报告锁定 00:55 快照；后续改动不在范围。
2. **真实账户验证**：§4.6/§5.2 真账单、余额交叉验证 = `BLOCKED: AUTHORIZATION_REQUIRED`，只读审计不代为验证。
3. **未运行全量矩阵**：全量 `go test ./...`、前端 vitest、`verify-all.sh` 未执行。
4. **只读纪律**：未修改/暂存/提交任何 WorkBuddy 代码；本轮唯一新增文件为本报告。

---

## 10. 结论与优先级建议

**当前状态**：`PARTIALLY_VERIFIED`（契约层 + 写入守卫有效否决 + 基准接线）；整体 `PARTIALLY_BUILT`。真实对账 = `BLOCKED: AUTHORIZATION_REQUIRED`。

**修复顺序**：
1. **P0-1 补齐 Upsert 绕过路径 + 来源集合语义化**（写入主权最后一块关键拼图）
2. **P0-2 原子发布生产者**（防半套价格）
3. **P0-3 监测独立化**（防同源错误自证）
4. P1：证据落库、百炼 H2 旁路、比较 API 闭环、六态/字段语义/成本引擎接线
5. P2：档位元数据、缓存全维、Decimal、状态统一

按方案 §16.1，上述 P0 完成并接入真实写入链之前，不得宣称定价治理完成。

---

*第四次独立审计生成：2026-12-04 00:55；全部结论来自本轮重新取证，未采信任何既有审计报告或处置文档；除只读门禁命令外未执行任何写操作。*
