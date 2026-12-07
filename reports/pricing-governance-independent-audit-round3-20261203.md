# Uter 定价治理统一技术方案 v2.0 — 第三次独立代码审计报告

- **审计对象**：WorkBuddy 在 `uter` 仓库开发的定价治理相关代码（含 23:50–23:52 最新改动）
- **审计依据**：《Uter 定价治理统一技术方案（优化定稿建议版）》v2.0 / 2026-12-03（下称"方案"），仅此一份准绳
- **代码基线**：HEAD `c31d8b6f6`（v1.9.48）+ 未提交工作区改动；审计时点 2026-12-03 **23:52–23:57**（工作区实时变动，契约测试文件 mtime 至 23:52:53）
- **审计方式**：完全独立、只读。不采信工作区任何既有审计报告；全部结论来自本轮重新读码 + 全仓接线扫描 + 门禁实测。全程未修改任何 WorkBuddy 代码。
- **本轮焦点**：① 从头复核全部条款；② 判定 23:31 之后新增改动（守卫契约、审计链、Phase 8 财务核算）的真实治理效力；③ 对每项偏差给出可执行优化措施。

---

## 1. 总体裁定

**裁定：`PARTIALLY_VERIFIED` / 整体 `PARTIALLY_BUILT`。已交付契约层，生产治理仍局部生效。**

一句话结论：本轮 WorkBuddy 修复了上两轮审计指出的两个契约偏差（`OFFICIAL_RATIO` 分类、守卫白名单双真源），并新增了两处**真实有效**的生产接线（展示层派生价降级、缓存 FX/规则单维失效）与 Phase 8 财务核算；但方案要求的核心治理效力——**写入主权强制、原子发布、监测独立对账、维度证据落地**——仍在生产链路缺席。按方案 §16.1（"只完成数据结构，没有接入真实写入链"不得宣称完成），当前仍不能认定任何 Phase"完成"。

### 判定框架（三层）
- **L1 契约层**：契约定义 + 单测存在且质量合格。
- **L2 生产接线**：契约被真实生产代码调用。
- **L3 有效治理**：调用改变行为、fail-closed、可被证伪。
- 只有 L2/L3 才算"功能已实现"（方案 §16.1 的直接要求）。

### 接线进度（以核心 8 组件计）
| 组件 | 上轮（23:35） | 本轮（23:57） | 变化 |
|---|---|---|---|
| PriceWriteGuard（§2.3） | 1 个 NOP 调用点 | 1 个 NOP 调用点（白名单已收紧） | 契约改善，治理效力不变 |
| 缓存失效（§11） | 仅全量 Bump | 全量 Bump + **2 维单维失效** | ↑ 实质改善 |
| ClassifyPriceKind（§2.1） | 0 生产接线 | **2 个生产调用点** | ↑ 新增 |
| 原子发布（§10） | 0（仅 AutoMigrate） | 0（仅 AutoMigrate） | — P0 维持 |
| 逐维六态（§12.4） | 0 | 0 | — |
| BasePriceKind（§6.2） | 只存不读 | 只存不读 | — |
| 成本验证引擎（§4.6） | 0 | 0 | — P0 维持 |
| Comparison API（§8） | 前端零消费 | 前端零消费 | — |
| 监测同源自证（§12.2） | 表达式渠道残留 | 倍率渠道已独立，表达式渠道残留 | 局部收窄 |

---

## 2. 本轮源码增量（mtime 客观证据，非采信报告）

| 时间 | 文件 | 本轮独立判定 |
|---|---|---|
| 23:50:37 | `model/channel_model_pricing.go` | 守卫白名单委托生产真源，消除双真源 |
| 23:51–23:52 | `model/pricing_kind_contract.go` + 测试 | `OFFICIAL_RATIO` 分类修正 + 委托真源 |
| 23:52:44 | `service/channel_pricing_audit.go` | `ClassifyPriceKind` 接入 parity 报告（等价重构） |
| （既有） | `controller/channel_model_pricing.go:258` | `ClassifyPriceKind` 接入展示层（真实降级） |
| （既有） | `service/exchange_rate.go:174`、`controller/channel_batch_pricing_config.go:149` | 缓存单维失效 2 处 |
| （既有） | `PHASE-08-FINANCIAL-RECONCILIATION.md` | 财务核算/合同成本/发票导入，自标 PARTIALLY_BUILT |

---

## 3. 本轮确认的积极变化（经源码验证）

### G1 `OFFICIAL_RATIO` 分类偏差已修正（原 P1）
`model/pricing_kind_contract.go:82-83`：由 `OfficialEligible:true` 改为 `PriceKindClassUpstreamQuote + DerivedFromOfficial:true + OfficialEligible=false`。符合 H1——倍率推导值不再冒充官方标价。

### G2 守卫白名单双真源已消除（原 P1）
`pricing_kind_contract.go:137-139`：`autoDerivedPriceSource()` 由"裸前缀并集"改为直接委托 `IsAutoDerivedPricingSource()`（`channel_model_pricing.go:1118`，带分隔符精确前缀表）。`automl-x`/`batchfile-x` 伪造来源不再能绕过守卫例外。

### G3 展示层派生价降级接线（有效治理，H1）
`controller/channel_model_pricing.go:256-261`：解析四状态后，若 `verification.CanPublish() && ClassifyPriceKind(PriceKind).DerivedFromOfficial`，强制降为 `NEEDS_REVIEW`。这是**真实改变行为**的 L3 接线：派生价即便带 VERIFIED 标签也不得对外呈现为已验证官方价。

### G4 缓存单维失效首次接线（§11 部分闭环）
`service/exchange_rate.go:174` → `CacheDimFX`；`controller/channel_batch_pricing_config.go:149` → `CacheDimPricingRule`。上轮为零，本轮 2 处。来源变化/规则变化现可主动失效对应维度。

### G5 Phase 8 财务核算诚实性
`PHASE-08` 自标 PARTIALLY_BUILT，明确"发票级账单差异、实际结算毛利、汇率历史表、Decimal 财务账本"未实现；`upstream_reconciliation.go:72` 发票恒 `BLOCKED`。无虚假 VERIFIED，符合 H7。

---

## 4. 遗留核心缺陷（P0，阻断验收）

### P0-1 写入主权守卫仍是 NOP，且三大写入点未覆盖（§2.3）
**证据**：
- 唯一生产调用点 `model/channel_model_pricing.go:1221` 位于 `pricingReplaceableByOwner`。其前置条件（:1206）`owner==AUTO && bySource` 中的 `bySource = internalPricingReplaceable(raw) = IsAutoDerivedPricingSource(pricing.Source)`，而守卫 intent 的 Source 取自同一 `internalPricingSource(raw)` 且 `autoDerivedPriceSource == IsAutoDerivedPricingSource`——**两者同源恒等**，守卫必放行，从未产生一次拒绝。
- `UpsertChannelOfficialPricingInTx`、`SetChannelInternalPricingFor`、`SetChannelPurchaseCostFor`（:444 直接 `DB.Model(row).Updates`）均不调用守卫。
- 方案 §2.3 要求"所有价格写入必须通过统一 PriceWriteGuard"——未达成。

**优化措施 O1**：
1. 在三个真实写入函数入口构造 `PriceWriteIntent{Field, Class, Owner, Source}` 并调用 `DetectCrossClassWrite`，`cross==true` 时 `return error`（fail-closed）。`SetChannelPurchaseCostFor` 写 `purchase_pricing` 字段，`PriceFieldClass` 已支持（:107），可直接接入。
2. 打破 `pricingReplaceableByOwner` 的同义反复：把守卫调用移到 `owner==""` 分支之前，或让守卫使用**独立于 bySource 的更严格规则**（如要求 `SourceVersion`/`RuleVersion` 显式声明），使守卫具备独立否决权。
3. 增加静态守卫测试：扫描全部 `Updates(map[string]any{...})` 中含 `internal_pricing`/`purchase_pricing`/`official_pricing`/`tiers` 的写入点，断言其所在函数包含 `PriceWriteGuard` 调用（方案 §2.3"扫描新增及现有写入路径"）。

### P0-2 两阶段原子发布零生产接线（§10.2/10.3）
**证据**：`grep pricing_release` 生产命中仅 `model/pricing_release.go` 定义自身 + `model/main.go:401` AutoMigrate；`diff_json`/`rollback_of` 全仓零命中。无 STAGED 记录创建、无 staging→CAS→activate 流程。自动同步仍直接落库。

**优化措施 O2**：
1. 在渠道同步链（`service/channel_batch_pricing.go`、`service/upstream_uterroute.go`）将"直接落库"改为：先写 `STAGED` release（含 `model_selection_snapshot`/`source_versions`/`rule_versions`/`diff_json`）。
2. 批次内**全部必需模型**成功后调用 `ActivatePricingRelease(tx, releaseID, channelID, expectedVersion)`（CAS）；任一必需模型失败 → 保留旧 ACTIVE、该渠道批次不发布（其他渠道继续，满足 §10.3 失败隔离）。
3. 回滚前增加代码级人工变更检测：比较 `row.UpdatedAt`/`PricingOwner==MANUAL` 与 release `published_at`，冲突则拒绝回滚（当前仅注释约定 `pricing_release.go:102`）。

### P0-3 监测同源自证仅局部收窄（§12.2）
**证据**：`service/upstream_monitor_billing.go:323` 仍调用与结算 `service/tiered_settle.go:262` **完全相同**的 `billingexpr.ComputeTieredQuotaWithRequest`。虽有 `theoreticalQuotaFromRatioContract`（:345）为倍率契约渠道提供独立重算，但表达式渠道仍共享被验证引擎——方案 §12.2 明令禁止。

**优化措施 O3**：
1. 将 `theoreticalQuotaFromExpression`（:306）改为独立实现：自行解析表达式档位 + 独立 token 口径，不调用 `billingexpr` 包；无法独立重算时返回 `UNVERIFIED`，**不得**因共享引擎结果一致而输出 PASS。
2. 在监测 run 中标注每条记录的 `derivation=INDEPENDENT|SHARED_ENGINE`，前端对 SHARED_ENGINE 的 PASS 显示"未经独立验证"。
3. 增加错误注入测试：在结算侧注入倍率/单位错误，断言监测必须报 `MISMATCH`（锁定 §14"监测与创建使用同一错误结果"场景）。

---

## 5. 硬约束 H1–H8 符合性总表

| 约束 | 本轮判定 | 关键证据 | 优化措施 |
|---|---|---|---|
| H1 官方价唯一 | ✅→⚠️ 改善 | `OFFICIAL_RATIO` 已降级（G1）；展示层派生价降级（G3）；但 `channel_pricing_audit.go:292` 仍把 OFFICIAL_RATIO 当官方金额展示，与 G3 口径矛盾 | **O8**：parity 报告同步把 OFFICIAL_RATIO 归 `HasOfficialEstimate` |
| H2 优特价唯一入口 | ❌ 违规旁路 | `bailian_provider.go:668,830` 官方目录直写 `SetChannelInternalPricingFor`，绕过 `batch_pricing_config` | **O5**：改经规则引擎或至少过守卫 |
| H3 角标规则 | ✅ 保持 | 前端 `price.ts` 同档匹配；后端 comparison 引擎 FIRST_TIER_INPUT | 维持 |
| H4 手动模型边界 | ✅ | fail-closed 三重开关 + prune 只标 review | 维持 |
| H5 人工配置保护 | ✅ | `OverwriteManual` 恒 false + 守卫测试 | 维持 |
| H6 自定义渠道隔离 | ⚠️ 部分 | 分流真实存在，无导出 Adapter 契约、字段语义仍启发式（`generic_upstream_pricing.go:895`） | **O7c**：`ClassifyProviderField` 接入字段解析 |
| H7 禁止虚假验证 | ✅ 方向正确 | 引擎无凭据 BLOCKED；发票恒 BLOCKED；派生价标记 | 维持 |
| H8 单一价格真源 | ⚠️ 部分 | 双真源已消除（G2）；但状态枚举五套并存、任务态未拆（`task.go` 仅 SUCCESS/FAILURE） | **O10**：合并 `PriceVerificationUnverified` 双常量，任务态补 BLOCKED/PARTIALLY_COMPLETED |

---

## 6. §14 异常测试矩阵覆盖（27 个新增治理测试文件）

- **已覆盖**：NaN/Inf、上游价缺失、报价 STALE、转售冒充、相似名拒绝、单位不一致、Token↔按秒拒绝、DERIVED 标记、汇率幂等、时间档位边界、人工价保护、手动模型边界、并发 CAS、发布中断、账单缺失 BLOCKED、回滚版本 CAS。
- **未覆盖（高风险）**：
  1. 官方价为 0 的发布拒绝（发布链无用例）
  2. 汇率方向错误阻止发布
  3. 充值折扣重复应用
  4. **夏令时切换**（零 DST 用例）
  5. 测试夹具冒充真实账单的显式门禁
  6. 回滚遇新人工修改的保护
  7. 错误注入后监测必须报 MISMATCH（见 O3）

**优化措施 O9**：按上列 7 项补定向测试，每项绑定方案 §14 场景编号，作为发布门禁的必过项。

---

## 7. 其余重要偏差与优化措施

### P1-1 官方价维度证据无落库（§3.3）
`official_price_evidence` 全仓零命中；`PriceConsistencyGuard{}`、`ChannelCostVerificationEngine{}` 零生产构造。实际存储仍 tier 级 + 模型级 `ChannelOfficialVerified` 布尔——正是 §3.3 禁止的形态；现行 crosscheck 对权威来源直接豁免数值比对。
**O4**：新增 `official_price_evidence` 表（16 维 × 15 证据字段），官方价写入 tiers 时同步落证据；发布前用 `EvidenceSet.PublishableDimensions` 判定，展示层读每维证据状态；取消 `authoritativeOfficialList`/`differentMeasureUpstreamOfficialPrice` 的"命中即通过"豁免，改为"记录差异 + 送 review"。

### P1-2 比较 API 参数与前端消费（§8）
`controller/pricing_comparison.go` 仅读 `model/channel_id/group`，忽略 `dimension`/`at`；数值经 float64 `formatFloat` 序列化；前端 `grep pricing/comparison` 零命中，影子比对未启动。
**O6**：controller 解析 `dimension`/`at`；金额改 Decimal 字符串序列化；前端接入影子比对（先记录差异、不切换角标真源）；补 handler 测试。

### P1-3 六态/基准声明/字段语义零接线（§12.4/§6.2/§4.5）
`ResolveDimensionVerdict`、`ValidateBaseDeclaration`/`LegacyBasisToBaseKind`、`ClassifyProviderField` 非测试引用仅定义自身。
**O7**：(a) 六态接入 `upstream_monitor_run` 输出并逐维持久化；(b) `ValidateBaseDeclaration` 接入 `channel_batch_pricing` 基准选择；(c) `ClassifyProviderField` 接入 `generic_upstream_pricing` 字段语义判定。

### P1-4 定价页 Logo 首字母占位（§13.3）
`web/src/features/pricing/components/model-card.tsx:1253` 仍 `{modelIcon || (<span>{initial}</span>)}`。
**O8b**：资源缺失改为统一明确状态（中性图标 + tooltip "Logo 资源缺失"），不以首字母代替应存在的厂商 Logo。

### P2-1 档位元数据与 NOT_APPLICABLE（§7.2/§7.5）
`baseline_tier`/`tier_selection_strategy`/`NOT_APPLICABLE` 全仓零命中；首档语义仍靠数组顺序 `tiers[0]`。
**O11**：在 billingexpr 解析结果增 `TierMetadata{baseline_tier,active_tier,condition_scope,tier_selection_strategy,timezone}`；缺失维度显式标 `NOT_APPLICABLE`，不省略为 nil。

### P2-2 缓存全维失效不完整（§11）
8 维中仅 FX、PricingRule 有单维生产者，其余（official_source/upstream_quote/purchase_cost/model_mapping/expression/release/active_release）仍只靠全量 Bump。
**O12**：在各生产者源头补 `InvalidateCacheDimension(dim)` 调用，避免"所有维度一起递增"退化成旧 epoch。

### P2-3 销售价 Decimal 不彻底（§6.4/§5.2）
规则内核 decimal，但基准价结构 `*float64`（`channel_model_pricing.go:503`）、展示契约 `input / 2` float 除法；Uter-API 源值 float64 经 `NewFromFloat`（`uterapi_credit_exchange_rate.go:63`）。
**O13**：将基准价结构、展示除法改为 decimal；Uter-API 源值以字符串/整数配 decimal 表示传入，避免 `NewFromFloat` 精度损失。

### P2-4 状态双真源与任务态（§9.1）
`channel_model_pricing.go:236` `PriceVerificationUnverified` 与枚举 `PriceVerificationUnverifiedValue` 并存；`task.go` 无 BLOCKED/PARTIALLY_COMPLETED。
**O10**：合并双常量为单一真源；任务态按 §9.1 补齐 FAILED/BLOCKED/PARTIALLY_COMPLETED。

---

## 8. 门禁复核证据（本轮实际执行）

| 命令 | 结果 |
|---|---|
| `gofmt -l`（7 个治理文件） | ✅ exit 0，无输出 |
| `go test ./model/ -run 'TestClassifyPriceKind\|TestPriceKind\|TestRatioScope\|TestPriceVerification\|TestPriceConsistencyGuard\|TestOfficialPriceEvidence\|TestPublishable\|TestPricingRelease\|TestCacheInvalidation' -count=1` | ✅ ok 6.787s |
| `go test ./service/ -run 'TestPriceWriteSovereignty\|TestProviderFieldSemantics\|TestCostVerification\|TestPricingComparison\|TestValidateBaseDeclaration\|TestResolveDimensionVerdict\|TestReconcileBilling\|TestVerificationChain\|TestBilling' -count=1` | ✅ ok 4.278s |
| `go test ./controller/ -run 'OfficialPricesCache\|ChannelPricingAudit\|Parity\|ChannelModelPricingView' -count=1` | ✅ ok 4.942s |
| `cd web && bun run typecheck`（tsgo -b） | ✅ 无错误 |

**关键限定**：单测绿只证明契约函数正确，**不证明治理被接线**。没有任何用例验证生产写入路径经过守卫（见 P0-1）。

---

## 9. 审计限制

1. **时点性**：工作区实时变动（mtime 至 23:52:53），本报告锁定 23:57 快照；后续改动不在范围。
2. **真实账户验证**：§4.6/§5.2 真账单、余额交叉验证属 `BLOCKED: AUTHORIZATION_REQUIRED`，只读审计不代为验证。
3. **未运行全量矩阵**：全量 `go test ./...`、前端 vitest、`verify-all.sh` 未执行（耗时/非本审计范围）。
4. **只读纪律**：全程未修改/暂存/提交任何 WorkBuddy 代码；本轮唯一新增文件为本报告。

---

## 10. 结论与优先级建议

**当前状态**：`PARTIALLY_VERIFIED`（契约层 + 3 处有效接线）；整体 `PARTIALLY_BUILT`。真实对账 = `BLOCKED: AUTHORIZATION_REQUIRED`。

**建议修复顺序（按治理风险）**：
1. **P0-1 写入主权守卫强制化**（唯一能阻止跨类写入的机制，当前为 NOP）
2. **P0-2 原子发布生产者**（防止半套价格发布）
3. **P0-3 监测独立化**（防止同源错误被"验证"为 PASS）
4. P1 官方价证据落库 + 百炼 H2 旁路 + 比较 API 闭环
5. P2 档位元数据 / 缓存全维 / Decimal / 状态统一

按方案 §16.1 口径，在上述 P0 完成并接入真实写入链之前，不得宣称定价治理完成。

---

*第三次独立审计生成：2026-12-03 23:57；全部结论来自本轮重新取证，未采信任何既有审计报告；除只读门禁命令外未执行任何写操作。*
