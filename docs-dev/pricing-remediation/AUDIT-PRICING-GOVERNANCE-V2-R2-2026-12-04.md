# Uter 定价治理 v2.0 — WorkBuddy 代码审计报告（第二轮 · 全新取证）

- 审计日期：2026-12-03 23:45 → 2026-12-04 00:1x（快照截止 `service/model_fallback.go` 等最新 mtime 23:54）
- 审计依据：《Uter 定价治理统一技术方案（优化定稿建议版）》v2.0（2026-12-03）
- 审计对象：HEAD `c31d8b6f6` + 工作区未提交改动（含 WorkBuddy 首轮审计后 22:45–23:54 三批增量：治理接线增量、真实调用测试与监测链修复、审计反馈修复）
- 审计方式：**只读**。逐文件读码 + 全仓符号接线扫描 + 门禁实际复跑；未修改、未暂存、未提交 WorkBuddy 代码
- 判定分层（本轮采用）：**L1 CONTRACT_READY**（契约存在、单测绿）/ **L2 WIRED**（有生产调用点、改变实际行为）/ **L3 EFFECTIVE**（产生方案要求的治理效力并有真实证据）
- 独立性：本报告直接从方案原文与当前源码取证，未采信 WorkBuddy 自查报告或其他审计报告的结论

---

## 1. 总体裁定

**审计状态：PARTIALLY_VERIFIED（较首轮显著改善：L2 接线点从 1 处增至 6 处；核心发布链、证据链、成本验证链仍为 L1）**

与首轮审计（快照 22:40）相比，WorkBuddy 在 90 分钟内做了三类实质改进，且**多数直接回应了审计发现**：

1. **契约层首次接入生产写路径**：`PriceWriteGuard.StrictAllows` 植入 `pricingReplaceableByOwner`（model 层 7 个生产调用点共用此判定）；`ClassifyPriceKind` 接入定价审计与控制器展示门禁；四状态机接入管理端视图；8 维缓存失效接入定价缓存快照与汇率/规则两个生产者。
2. **真实调用验证落地**（用户授权后）：Claude-Basic 渠道两次真实付费调用、576=576 quota 对账 delta=0、成本 < $0.001 上限、request_id/pricing_version 可追溯，并借此**发现并修复了一个真实根因 bug**（`reconcileBilling` 非具名返回值 + defer 导致四级验证链在所有 return 路径返回空对象）——该 bug 使"同源自证防护"形同虚设，属于方案 §12 监测链上的 P0 级缺陷，修复含多路径回归锁。
3. **修复首轮/增量审计指出的具体缺陷**：守卫白名单伪造绕过（`automl-*`/`batchfile-*` 前缀放行）已收紧为委托生产真源 `IsAutoDerivedPricingSource`；`OFFICIAL_RATIO` 误判官方价候选已按 H1 重新归类；`UNVERIFIED` 常量双真源已消除。

**仍未达成方案门槛的部分**（WorkBuddy 在 `AUDIT-FIX-INCREMENTAL-2026-12-03.md` §2 已如实标 `DEFINED_ONLY`，与本次独立复扫一致）：原子发布流水线、逐维六态、成本对账引擎、维度级官方证据、跨来源一致性校验、字段语义映射、基准声明消费——七个组件仍为零生产调用方。方案 §16.1"只完成数据结构，没有接入真实写入链"的红线在**发布与验证主干**上依旧未解除。

---

## 2. 首轮发现（F1–F14）处置复核

| 首轮编号 | 发现 | 本轮状态 | 证据 |
|---|---|---|---|
| F1（P0） | 契约层 11/13 文件零调用 | **部分改善**：6 处新接线；evidence/consistency/cost-engine/verdict/release/base-declaration/provider-semantics 7 项仍孤立 | §3 接线表 |
| F2（P0） | PricingRelease 无创建路径 | ❌ 未变：仅 AutoMigrate，`ActivatePricingRelease`/`RollbackPricingRelease` 全仓非测试引用为 0；已诚实标 DEFINED_ONLY | 符号扫描 |
| F3（P0） | `bailian_provider.go:668,830` 直写销售价旁路 | ❌ 未变（报告列为"未整改，需授权"）；守卫已接入覆盖判定路径可拦截部分场景，但直写入口本身未经守卫 | 读码 |
| F4（P1） | BasePriceKind 只存不读 | ❌ 未变：仍仅 `channel_batch_pricing.go:2200` 字段定义，无读取点；`ValidateBaseDeclaration`/`LegacyBasisToBaseKind` 零调用 | 符号扫描 |
| F5（P1） | 四状态无生产者 | **半改善**：消费端接通（`channelModelPricingToView` 归一化 `VerificationState`，派生 VERIFIED 降级 NEEDS_REVIEW，H1 fail-closed 正确）；生产端仍只有 uterapi 别名一处写 UNVERIFIED，**STALE/VERIFIED 无任何落库生产者** | controller/channel_model_pricing.go:253-261 |
| F6（P1） | 监测六态未接入 | ❌ 未变：`ResolveDimensionVerdict` 零调用，监测仍输出 pass/marginal/fail/error；已标 DEFINED_ONLY | upstream_monitor_types.go:13-16 |
| F7（P1） | 比较 API 缺 dimension/at、float64、角标算法不等价、无 handler 测试 | ❌ 未变（文件 mtime 22:33，本轮未触碰） | controller/pricing_comparison.go |
| F8（P1） | 缓存失效无 bump/读取 | **大幅改善**：`officialPricesCacheEntry.snapshot` 按 8 维快照判过期（读侧）；`InvalidatePricingCache` 全量 bump；汇率更新 bump `CacheDimFX`、批量规则保存 bump `CacheDimPricingRule`（生产侧 2/8）。**残留**：其余 6 维仍无独立生产者，且全量 bump 使维度总是同步移动，单维精细失效只对 fx/rule 成立 | controller/pricing.go:214-236、service/exchange_rate.go:174、controller/channel_batch_pricing_config.go:149 |
| F9（P2） | 守卫来源白名单前缀过宽 | ✅ **已修复**：`autoDerivedPriceSource` 委托 `IsAutoDerivedPricingSource`（带分隔符精确前缀表），并有伪造来源拒绝回归锁 | pricing_kind_contract.go:137-139 |
| F10（P2） | ConsistencyGuard 漏生效时间校验 | ❌ 未变（且整文件仍孤立） | price_consistency_guard.go:51 |
| F11（P2） | 字段语义仅按字段名映射、无调用 | ❌ 未变 | provider_price_field_semantics.go |
| F12（P2） | §3.5 计费类型转换器缺失 | ❌ 未变（未在报告声称，属静默缺口） | vendor_official_pricing.go:729 |
| F13（P2） | 工作树存在报告未覆盖的定价改动 | **改善但未消除**：增量修复报告补齐了 22:45–23:54 大部分改动的说明；**`service/model_fallback.go` + `controller/relay_model_fallback.go` + `controller/relay.go` 重试循环改造 + `relay/common/relay_info.go` 字段仍无任何 Phase/增量文档覆盖**（见 N4） | 文档比对 |
| F14（INFO） | 真实账户验证 BLOCKED | ✅ 状态变化：用户授权后已执行真实调用测试（见 §4），账单↔余额腿仍 BLOCKED（诚实） | REAL-CALL 报告 + 代码 |

**首轮"正面认定"6 项全部保持**，其中"别名派生标记"进一步获得了伪造来源绕过修复与常量单源化的加固。

---

## 3. 本轮新增接线点逐项审计（L2/L3 判定）

### 3.1 PriceWriteGuard 植入覆盖判定 — L2 WIRED（方向正确，覆盖面尚窄）

[model/channel_model_pricing.go:1198-1221](file:///Users/lincolnhu/uter/model/channel_model_pricing.go#L1198)：`pricingReplaceableByOwner` 在 `owner==AUTO && bySource` 后追加守卫二次确认，守卫拒绝即不覆盖（fail-closed）。该函数被 upsert（`:1460,1474,1538,1599`）、批量（`:1921,1964,2008`）等 7 个生产写路径共用——**这是首轮以来最有价值的接线**。

**残留偏差**（方案 §2.3"所有价格写入必须通过统一守卫"）：
- 守卫只裁决 **官方价→销售价（internal_pricing）** 这一条跨类边；官方 tier 本体写入（`UpsertChannelOfficialPricingInTx` Create/Save 分支）与采购成本字段写入不经过守卫意图判定；
- `source == ""` 的历史 AUTO 行绕过守卫沿用 bySource（注释已声明，风险可接受但应登记为受控例外）；
- 意图构造为硬编码 `{Field: internal_pricing, Class: OfficialPrice, Owner: AUTO}`——守卫在此实际是"复核 bySource 判定"，与 `bySource=internalPricingReplaceable(raw)` 高度同义（`IsAutoDerivedPricingSource` 同时是两者真源），**治理增量≈把既有行为形式化**，尚不能拦截"官方价引擎写采购成本"这类真正想定罪的跨类写入，因为那些路径根本不询问守卫。

### 3.2 ClassifyPriceKind 接入审计与展示 — L2 WIRED，等价性论证成立

`service/channel_pricing_audit.go:291` 用 `DerivedFromOfficial` 替换三段手写 `!=` 比较，并显式保留 `OFFICIAL_RATIO` 原展示行为（注释+测试锁定逐值等价）；`controller/channel_model_pricing.go:258` 用分类结果做 H1 降级（派生价即使带 VERIFIED 标签也降 NEEDS_REVIEW）。**判定正确**。`OFFICIAL_RATIO` 重归类（UPSTREAM_QUOTE + derived + 不具官方资格）修正了首轮未发现的**既有契约缺陷**，方向符合 H1。

### 3.3 四状态机展示层消费 — L2（消费端）/ L1（生产端）

控制器视图新增 `VerificationState`，legacy/空值归一化 UNVERIFIED，绝不默认 VERIFIED。**但**：落库 JSON 中 `verification_status` 只有别名派生一处写入；前端 `types.ts:107/187` 的 `official_verified`/`verification_state` 依旧零消费（首轮 D1 未落地问题原状）。§9.1"不能把任务成功等同于 VERIFIED"在展示侧已体现，数据侧未闭环。

### 3.4 缓存多维失效 — L2 WIRED（部分）

读侧：`cachedResolveOfficialPrices` 命中条件加 `!entry.snapshot.IsStaleRelativeTo(invalidation)`，快照取读写两次比对，逻辑正确（含新增维度视为过期的防绕过）；`controller/official_prices_cache_invalidate_test.go` 提供专项锁。写侧：2/8 维度有独立生产者。注意 `InvalidatePricingCache` 全量 bump 意味着"规则变化"同时失效 fx 维度——粗粒度安全但不精确；反之只更新汇率时销售价缓存（依赖 epoch 的路径）不会重建，**fx 单维变更与既有 epoch 机制的耦合需要一次端到端复核**。

### 3.5 倍率 scope 日志标注 — L2（仅审计标注）

`GenerateTextOtherInfo` 写入 `upstream_group_ratio_scope`/`user_group_ratio_scope`/`ratio_scope_isolation` admin 字段。判定逻辑正确（两层不同→PASS）。**实效有限**：这是请求级静态重算，两个 scope 的解析结果恒为常量，每条日志重复计算无新信息；真正的 §4.3 数值拆分（含"是否已包含在原始报价中"等 6 项声明）仍未实施——报告已诚实声明需授权。

### 3.6 真实调用测试与监测链根因修复 — L3 EFFECTIVE（本轮最高质量交付）

`docs-dev/pricing-remediation/REAL-CALL-MONITOR-TEST-2026-12-03.md`：
- 测试对象、选择口径、请求参数、两次调用全部指标（含 request_id、pricing_version、$0.0005189189 真实成本）可复现、可追溯；未改运营配置；凭据纪律合规；
- 预扣=结算对账 delta=0 验证了冻结快照契约（§9.2 请求级快照）真实工作；
- **发现的 `reconcileBilling` 非具名返回值 + defer 赋值的 Go 语义 bug 是真实 P0 缺陷**：四级验证链（upstream_usage/uter_settlement/purchase_cost/supplier_invoice）在所有 return 路径返回空状态，"无异常即通过"的旧客户端会误读。修复（具名返回值）+ 三条 return 路径回归锁 + 全仓同类反模式扫描——完全符合仓库"根因+全仓清扫"纪律；
- 诚实边界：运行二进制 20:22 早于修复，**运行时生效未复核**（需授权 rebuild+重启）；supplier_invoice 无发票行保持 BLOCKED/UNVERIFIED，未冒充 VERIFIED；usage 语义差异（上游 62 vs Uter 1915）按 §4.6 账单语义正确保持 UPSTREAM_USAGE_UNVERIFIED。

### 3.7 百炼帮助中心价提升为官方参考（overlay 补位）— ⚠️ 新风险，见 N1

---

## 4. 新发现（本轮独有）

| 编号 | 级别 | 发现 | 位置与证据 |
|---|---|---|---|
| **N1** | **P1** | **与方案 §5.3 冲突**："第三方模型，百炼提供的价格属于百炼渠道报价，不得自动认定为第三方模型的官方价格"。`channelOfficialReferenceAvailable` 接受 `price_source=bailian-channel` 且组件名含 help-center 的快照为"第一手官方"，注释明说对 **glm-5.3-prime（智谱=第三方模型）** 的 channel_price 生效；本轮 `overlayChannelOfficialPrices` 进一步用 `ChannelOfficialReferenceAvailable` 门控把这些行**补进全局官方价**（首填缺失维度）。百炼帮助中心公布的是百炼零售价，不是智谱官方价——这是把上游报价晋升官方价候选的通路（H1 边缘）。**需要用户/业务裁决**：若认定百炼 help-center 是这些模型的授权官方参考价源（P3"有明确证据的厂商官方参考价格"），须在方案中登记证据标准；否则应把 bailian-channel 提升路径限制为阿里自有模型 | [model/pricing.go:570-590](file:///Users/lincolnhu/uter/model/pricing.go#L570)、[controller/pricing.go:466-481](file:///Users/lincolnhu/uter/controller/pricing.go#L466)、model/channel_official_crosscheck.go（首轮已见） |
| **N2** | **P1** | 模型替换（model fallback）功能横跨 relay 重试循环与计费重定价，**不在任何 Phase/增量审计报告中声称或说明**：白名单渠道（Claude-Basic/Pro）、仅"模型不可用"错误触发、重定价失败 fail-closed、日志记录 from/to/price_source——设计克制且有测试（`model_fallback_test.go`、`relay_model_fallback_test.go`），但这是直接改变"计费模型身份与预扣链"的 relay 面改动（`relayInfo.OriginModelName/BillingModelName` 迁移），按方案 §12 应过监测独立验证、按仓库规则应有对账证据；当前 REAL-CALL 测试与增量文档均未覆盖它 | service/model_fallback.go、controller/relay_model_fallback.go、controller/relay.go 重试循环、relay/common/relay_info.go:142-154 |
| **N3** | **P1** | 影子比对（§8.3 阶段一）实质停滞：后端比较 API 自 22:33 未动（缺 dimension/at 参数、float64 口径、角标算法与前端 `getTaskFirstTierRatio` 不等价），前端对 `/api/pricing/comparison` **零引用**、零差异留痕。一旦启动切换将产生系统性差异噪音。这是 Phase 4 的门禁项（"前后端结果一致"） | controller/pricing_comparison.go |
| **N4** | **P2** | 审计期间代码持续变动：23:51–23:57 全量 `go test` 首跑 service FAIL，恰与 WorkBuddy 23:54 的编辑竞态；复跑（当前快照）model/service/controller/router/middleware **全绿**。说明"门禁全绿"结论具有时效性，**最终提交点必须重新锁定复跑**；本轮另观察到 VERSION 已从 v1.9.48 升至 v1.9.58（含未提交的发布版本推进） | 本报告 §5 门禁表 |
| **N5** | **P2** | 工件卫生：`docs/audit/evidence/pricing/*.json`（LIVE-SNAPSHOT 等）与 `reports/*.html`、多份审计/对比 md 属会话产物，按 `.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md` 提交前需逐项甄别，避免混入发布提交 | docs/audit/evidence/、reports/ |
| **N6** | **P2** | 守卫"同义复核"问题（§3.1 第三条）：当前唯一接线点的守卫结论与 `bySource` 共享同一真源函数，短期无害，但会造成"守卫已全面生效"的错觉，掩盖其余写入路径未询问守卫的事实 | model/channel_model_pricing.go:1203-1221 |
| **N7** | **INFO** | `ratio_scope_isolation` 为常量级重算，无运行时信息量；若为过渡措施应在数值拆分后移除 | service/log_info_generate.go:157-169 |

---

## 5. 门禁复跑证据（本次审计实际执行）

| 命令 | 结果 |
|---|---|
| `go test ./model/ ./service/ ./controller/ ./router/ ./middleware/ -count=1`（首轮，23:51–23:57） | controller ok 188.1s / router ok 10.0s / middleware ok 21.5s / **service FAIL（与 WorkBuddy 23:54 编辑竞态）** |
| `go test ./service/ ./model/ -count=1`（复跑，当前快照） | **service ok 70.9s / model ok 31.4s** |
| `gofmt -l`（本轮 6 个增量修改文件） | 无输出，全部已格式化 |
| `go vet ./model/ ./service/ ./controller/ ./router/ ./middleware/` | exit 0 |
| 前端 `bunx vitest run channel-view.test.ts discount-tag.test.tsx` | 40 用例全 PASS（2.62s） |
| 未执行 | 全量 vitest、三数据库矩阵、编排器（里程碑门禁）、运行时二进制复核（需授权重启）、真实发票对账（BLOCKED） |

REAL-CALL 报告声称的门禁（定向 + 全量 exit 0）与本次复跑在**当前快照**上一致；WORKBUDDY 各报告未发现伪造门禁数字。

---

## 6. 优化措施（按优先级，含具体落点）

### P0 —— 解除 §16.1 红线（发布与验证主干接线）

1. **原子发布流水线落地**（F2）：在批量同步任务（`service/channel_batch_pricing.go` 自动同步入口）改造为「构造 `PricingRelease`(STAGED, 含 model_selection_snapshot/diff_json/来源版本) → 完整性校验（要求模型集合逐维齐全，缺 Output 不得发布整批）→ `ActivatePricingRelease` CAS → `InvalidatePricingDimension(CacheDimRelease)`」。回滚路径接 `controller/channel_model_pricing.go` 现有 rollback 入口并增加"回滚前检测后续人工写入"（方案 §10.4 红线，目前只有注释约束）。
2. **守卫覆盖面从"复核"升级为"裁决"**（N6/F3）：`UpsertChannelOfficialPricingInTx` 的 tier 本体写、`SetChannelPurchasePricing`、bailian `SetChannelInternalPricingFor` 直写点（`:668,:830`）在写前构造 `PriceWriteIntent` 询问守卫；旁路整改需业务授权，但至少应先加 `AttachGuardVerdict` 审计日志（记录而非拦截）建立违规基线。
3. **成本对账腿接通**（§4.6 步骤 1–6）：`ChannelCostVerificationEngine.Verify` 唯一缺的是输入生产者。优先接 `bill_vs_balance`：监测 run 在探针前后读上游账户余额（Uter.api 有 credit 余额接口），把 `billing_cost_breakdowns` 行与余额差喂给引擎；无凭据渠道如实 BLOCKED。把 REAL-CALL 已验证的单次人工对账固化为引擎调用，杜绝"人工传字符串"模式。

### P1 —— 让已定义组件产生治理效力

4. **四状态生产者**（F5）：官方价抓取成功→写 tier 级 `verification_status=VERIFIED`+`raw_hash`（复用 `ComputeRawHash`）；抓取失败→保留旧值并标 `STALE`（方案 §9.2 LAST_KNOWN_GOOD 语义）；一致性冲突→`NEEDS_REVIEW`。落库点就在 `UpsertChannelOfficialPricingInTx`，与守卫合并实施。
5. **维度级证据落库**（§3.3）：`OfficialPriceEvidence` 无需新表——以 JSON 数组挂在 `ChannelOfficialPricing.Tiers[].Evidence`（omitempty 兼容），由 parsers 在现有 `RawComponents` 采集点顺带填充；`PriceConsistencyGuard.Compare` 用于 models.dev/litellm/官网三源交叉时调用（先接 `channel_official_crosscheck` 现成互校点），补生效时间比较（F10）。
6. **BasePriceKind 消费**（F4）：`resolveBatchBasePrice`（channel_batch_pricing.go:1384-1474）入口读 `cfg.BasePriceKind`，经 `ValidateBaseDeclaration` fail-closed；历史配置为空时 `LegacyBasisToBaseKind` 映射（函数已备）。此项不改变现有数值（legacy 路径等价），可安全先行。
7. **监测六态接入**（F6）：`upstream_monitor_run` 的逐维输出改走 `ResolveDimensionVerdict`，报告结构附加 §12.4 的 11 项证据字段；前端监测页按维渲染，禁止模型级 PASS 掩盖维度失败（`DimensionVerdictDetail.IsPass` 已备）。
8. **比较 API 对齐后再启动影子比对**（N3/F7）：补 `dimension`/`at` 参数；金额改 `decimal.Decimal` 序列化（输入是 float ratio，先在 `FormatRatio`/display 契约侧改 Decimal）；后端角标复刻 `getTaskFirstTierRatio` 的分时/多档同档匹配与按秒兜底，否则差异噪音会淹没真实问题；前端在 `price.ts` 加影子比对开关（dev-only，比对结果 console/上报，不改渲染）。
9. **裁决 N1**：与用户确认百炼 help-center 价对第三方模型（glm 等）的资格定位；若非官方源，`channelOfficialReferenceAvailable` 需追加"模型厂商==阿里"或"PricingSource 为厂商域名"条件，`overlayChannelOfficialPrices` 首填同理收紧。

### P2 —— 补齐与卫生

10. **文档同步**：model_fallback（N2）补 Phase 文档与监测证据（含 H2 销售价基准在替换模型后的一致性说明）；VERSION v1.9.58 的发布内容清单需涵盖本轮全部定价改动。
11. **提交卫生**（N5）：提交前 `git status` 逐项甄别 `docs/audit/evidence/`、`reports/*.html`、`.uap/state`、本地 `one-api.db`；按 AGENTS §9 用显式路径暂存。
12. **fx 单维失效端到端测试**（§3.4 残留）：构造"仅汇率变化"场景，断言官方参考价缓存重建且销售价计费链使用新汇率的版本一致（§5.2"自动更新时汇率是否使用同一版本"）。
13. **§3.5 转换器**（F12）与 **§14 矩阵剩余 21 项**（时间档位边界/夏令时/汇率方向/重复换算/批次不完整等）按 Phase 计划补生产路径用例；优先"仅 Input 更新不得发布不完整批次"（与 P0-1 同批实施）。
14. **运行时复核**（REAL-CALL 未决项）：获得授权后 rebuild `uter-bin` 并重启，复跑一次监测，确认四级链 status 非空且 fail-closed，闭环 `IMPLEMENTED_NOT_VERIFIED → VERIFIED`。

---

## 7. 结论

WorkBuddy 本轮的开发质量与响应速度值得肯定：面对审计指认没有辩解堆砌，而是完成了真实调用验证、抓出并修掉一个会静默掏空监测验证链的 P0 bug、收紧了守卫绕过面，并把未接线组件如实降级标注为 DEFINED_ONLY。**从"合同层"到"治理生效"的关键跃迁仍差三步：发布流水线（P0-1）、守卫覆盖面（P0-2）、成本对账腿（P0-3）**；加上四状态生产者与 BasePriceKind 消费，即可把方案 §16 验收表中"自动更新""人工保护""监测""优特价"四个领域的状态从 DEFERRED 推进到可验证。

**最终审计状态：PARTIALLY_VERIFIED。禁止在任何对外表述中称"定价治理已完成"；真实发票对账与运行时修复复核维持 BLOCKED: AUTHORIZATION_REQUIRED（待授权项见 §6-14）。**
