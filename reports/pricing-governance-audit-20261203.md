# Uter 定价治理统一技术方案（v2.0）代码审计报告

- **审计对象：** WorkBuddy 在 `uter` 仓库开发的定价治理相关代码
- **审计依据：** 《Uter 定价治理统一技术方案（优化定稿建议版）》版本 2.0，日期 2026-12-03（下称"方案"）
- **代码基线：** HEAD `c31d8b6f6`（2026-12-03 14:43，v1.9.48）+ 未提交工作区改动
- **审计时点：** 2026-12-03 约 22:40（快照式审计。WorkBuddy 在审计期间持续开发，22:04–22:32 又新增多个契约文件，本报告已覆盖至最新状态）
- **审计方式：** 只读审计。全程未修改任何 WorkBuddy 代码；为验证门禁声明实际执行了定向测试与格式检查（见 §8）
- **方法：** Phase 0 基线交叉验证 + 4 路并行源码审计（官方价 / 渠道报价与成本 / 销售价与比较 / 状态与监测页面）+ 主审计对关键引用的逐条抽查复核

---

## 1. 总体结论

**当前状态判定：PARTIALLY_BUILT（Phase 1 契约层已交付且质量良好；生产链路治理尚未生效）**

一句话结论：**WorkBuddy 正在按方案 Phase 1 施工，已完成的"契约与守卫定义层"与方案高度一致、测试齐备；但方案要求的核心治理效力——写入主权强制、官方价证据链落地、倍率拆分、独立成本对账、原子发布、监测防同源自证——在生产代码中均未接线或未实现。** 按方案 §16.1 的判定标准（"只完成数据结构，没有接入真实写入链"不得宣称完成），当前不能认定任何 Phase 已"完成"，WorkBuddy 自己也如实标注了 PARTIALLY_VERIFIED，这一点值得肯定。

### 开发进度还原（经源码验证）

| WorkBuddy 阶段 | 时间证据 | 审计判定 |
|---|---|---|
| Phase 0 基线核实 | `docs-dev/pricing-remediation/PHASE-00-GOVERNANCE-BASELINE-2026-12-03.md`（21:13 生成，只读） | **属实**。报告中的行号引用与差距结论经本次抽查基本成立（个别函数名有出入，见 §5.1 勘误） |
| Phase 1 契约层（1.1–1.8） | 22:04–22:32 连续新增 14 个 Go 文件/改动 | **代码属实、测试通过**；但"实施完成"仅指契约定义，接入未开始 |
| Phase 2–7 | 无对应生产接线改动 | **未开始** |

---

## 2. 已完成功能逐项审计

以下功能经判定"开发完成"（代码存在 + 配套测试 + 定向测试实测通过），逐项对照方案审计。

### F1 四类价格分类契约（方案 §2.1）
- **实现：** `model/pricing_kind_contract.go:37-81` 定义 OFFICIAL_PRICE / UPSTREAM_QUOTE / PURCHASE_COST / UTER_SALE_PRICE + UNCLASSIFIED；`ClassifyPriceKind` 对未知值 fail-closed。矩阵测试 `model/pricing_kind_contract_test.go` 通过（实测 ok 2.965s）。
- **符合：** 四类定义、不互相冒充的注释语义、fail-closed 均符合 §2.1。
- **偏差 ①：** `ClassifyPriceKind` 把 `OFFICIAL_RATIO` 判为官方价候选（`pricing_kind_contract.go:72-73` `OfficialEligible: true`），而 `model/channel_model_pricing.go:190-192` 的既有注释明确说"倍率假设换算值不是官方绝对价"。倍率推导值被归入官方价类，与 H1"官方价唯一"精神冲突。
- **偏差 ②：** 契约是纯新增层，全仓生产代码对 `ClassifyPriceKind` 零调用（仅 `gpt_luna_official_price_governance_test.go:148` 等测试消费）。分类目前不约束任何行为。

### F2 PriceWriteGuard 写入主权守卫（方案 §2.3）
- **实现：** `model/pricing_kind_contract.go:117-168`：`PriceWriteGuard.DetectCrossClassWrite` / `StrictAllows`；`service/pricing_write_sovereignty_guard_test.go:98-118` 跨类拒绝矩阵通过。
- **不符合项（重要）：**
  1. **未接入任何生产写入路径。** `PriceWriteIntent{}` 全仓仅出现在两个测试文件；`UpsertChannelOfficialPricingInTx`（`model/channel_model_pricing.go:1326`）、`SetChannelInternalPricingFor/WithAudit/IfVersion`（`:1662,1710,1778`）等真实写入函数均不调用守卫。方案 §2.3 要求"所有价格写入必须通过统一 PriceWriteGuard"——当前是**声明性契约，无强制力**。
  2. **守卫内置例外直接违反方案文本。** 规则 3（`pricing_kind_contract.go:155-160`）允许 `owner=AUTO + 自动来源` 用 OFFICIAL_PRICE 类写入销售价字段；§2.1 明令"不得把 OFFICIAL_PRICE 自动当作 UTER_SALE_PRICE"，§2.3 写入主权表禁止官方价引擎"写入采购成本或优特销售价字段"。WorkBuddy 在 Phase 1 报告中说明这是为保护 `channel_model_pricing.go:1440-1444` 既有计费行为、留待后续切断——**理由可理解，但严格以方案为准这是未整改的违规 + 被固化进守卫的例外**，且白名单 `autoDerivedPriceSource`（:122-132）用 `strings.HasPrefix` 匹配 `"bailian"/"batch"/"auto"` 等前缀，来源字符串由写入方自报，守卫可被伪造来源绕过。
  3. **静态守卫覆盖面不达 §2.3 要求。** 方案要求"扫描新增及现有写入路径"；现有静态守卫（`pricing_write_sovereignty_guard_test.go:36-60`）只扫 `upstream_monitor*.go` 六个禁用符号 + 一条 PriceKind 保持 string 的断言（:64-70），未覆盖 `controller/`、`service/`、`model/` 的其余写入入口（Phase 1 报告 §4.3 已自认）。

### F3 分组倍率四拆（方案 §4.3 / 决策 D2）
- **实现：** `model/pricing_ratio_scope.go` 四 scope + 不可重复应用 + 跨层拒绝矩阵，测试通过。
- **判定：不符合（仅语义标注层）。** `ResolveRatioScope` / `RatioScopesCompatible` 生产代码零调用。裸 `group_ratio` 跨层复用实证（本次核实 + 子代理取证）：
  - 上游侧把组倍率烤进销售表达式：`service/uterapi_catalog.go:587-589`；
  - Uter Route 把上游公布的用户组倍率表当渠道折扣：`service/upstream_uterroute.go:914,1909`；
  - 销售侧同一 GroupRatio 字段再乘用户倍率：`relay/helper/price.go:112,166,319`；`setting/ratio_setting/group_ratio.go:12-31`。
- **风险提示：** 在数值链路未拆分前，"禁止上游倍率与用户分组倍率混用"（§4.3）实际上仍在发生。WorkBuddy 声明拆字段属高风险计费改动需单独授权——流程上正确，但 §4.3 不能记为已实现。

### F4 别名派生价标记（方案 §4.4）——本轮唯一完整接线到生产的功能
- **实现：** `model/channel_model_pricing.go:222-236` 新增 `Derivation`/`VerificationStatus` 字段；`service/uterapi_catalog.go:617-625` 别名路径写 ChannelPrice 时打 `DERIVED_FROM_OFFICIAL + UNVERIFIED`；对照测试 `service/gpt_luna_official_price_governance_test.go:144-147,196`（派生带标记 / 原生报价不带标记），实测通过。
- **符合：** 标记写入位置正确（ChannelPrice 而非 Tiers）、值语义与 §4.4 要求逐字一致。
- **残留缺口：**
  1. **同类路径未全覆盖：** Uter Route 用官方 tier × discount 直写渠道价（`service/upstream_uterroute.go:1900-1939`）与百炼推导路径均无 DERIVED 标记；
  2. **标记无消费点：** `Derivation` 字段除测试外无任何读取方，不拦截发布、不影响状态展示——目前只是"贴标签"，未形成门禁。

### F5 维度级官方价证据（方案 §3.3）
- **实现：** `model/official_price_evidence.go`（22:24 新增）：16 个维度枚举 + 15 项证据字段 + `IsPublishable` 五条件 fail-closed + sha256 `ComputeRawHash`；`EvidenceSet.PublishableDimensions`。测试齐备并通过。
- **判定：契约符合 §3.3，落地不符合。** 全仓 grep 确认 `OfficialPriceEvidence/EvidenceSet` 无任何生产写入点或落库路径（无表、无 Upsert）。实际存储仍是 tier 级 `RawComponents`（`model/channel_model_pricing.go:100-117`，缺每维来源 URL/失效时间/地区/服务等级）+ 模型级 `ChannelOfficialVerified` 布尔（`model/pricing.go:87,1276-1295`）——正是 §3.3 明令禁止的"仅模型级 verified"形态。cache 价多由 input 派生 ratio 而无独立来源证据。

### F6 PriceConsistencyGuard（方案 §3.4）
- **实现：** `model/price_consistency_guard.go`：身份→维度→来源→地区/服务等级→币种/单位→价格 的校验顺序与六种结论（MATCH/NORMALIZED_MATCH/DIFFERENCE/NEEDS_REVIEW/REJECT_IDENTITY/REJECT_DIMENSION），Decimal 比较，无"取平均"或"差异小都算对"；矩阵测试通过。
- **判定：契约符合，生产未接线。** 零调用方。现行跨源校验只有渠道行 vs 同步基准（`model/channel_official_crosscheck.go:371-390` `crossCheckOfficialPrice`），且存在两个**直接豁免分支**：`authoritativeOfficialList` 与 `differentMeasureUpstreamOfficialPrice`（:266-292,364-367,388-390）命中时数值不一致也返回"通过"——与 §3.4"存在价格差异：记录差异并判断是否需要复核"相悖。官网↔Models.dev↔LiteLLM 三源互校不存在。
- **符合项：** "阈值仅作预警不作真伪判据"已在监测链实现（`service/uterroute_drift_alert.go:11-17,171-187`：漂移入人工审核队列，不拒绝价格；配套测试 `uterroute_drift_alert_test.go:57-127`）。

### F7 统一验证四状态（方案 §9.1）
- **实现：** `model/price_verification_status.go`：四态 + `CanPublish` 仅 VERIFIED + `ParsePriceVerificationStatus` 未知 fail-closed 到 UNVERIFIED，不默认 VERIFIED。测试 `price_verification_status_test.go` 通过。
- **判定：部分符合。**
  1. 消费面仅 3 处（`uterapi_catalog.go:625`、`provider_price_field_semantics.go:56-81`、`pricing_comparison_engine.go`）；旧状态字符串仍五套并存（`official_provider_identity.go:47-52` 六态、`vendor_official_pricing.go:164-166` FRESH/STALE/EXPIRED、`channel_model_pricing.go:24-28` PricingStatus、`upstream_billing_samples.go:24` 对账态、`upstream-monitor/types.ts:79` 三态）；
  2. `channel_model_pricing.go:236` 又新增字符串常量 `PriceVerificationUnverified = "UNVERIFIED"`，与刚建的枚举 `PriceVerificationUnverifiedValue` 重复——同义双真源，违反 H8 精神；
  3. **任务态未拆分：** `model/task.go:38-44` 仍是 SUCCESS/FAILURE/UNKNOWN，无方案 §9.1 要求的 FAILED/BLOCKED/PARTIALLY_COMPLETED 口径；
  4. 监测路径 **STALE 完全缺失**（`upstream_monitor*.go` 零命中）。

### F8 Provider 字段语义映射表（方案 §4.5）
- **实现：** `service/provider_price_field_semantics.go`：七类语义（account_cost/account_quote/retail_price/official_price/group_ratio/billing_expr/unknown）→ 允许写入 PriceKindClass + 官方身份门控旗标 + 默认 UNVERIFIED；unknown fail-closed；`CanWriteVerifiedPrice` 恒 false（字段语义本身不赋予 VERIFIED 资格）。矩阵测试通过（实测 PASS）。
- **判定：契约符合，生产未接线。** `ClassifyProviderField` 零生产调用；真实链路仍按字段名启发式定语义（`service/generic_upstream_pricing.go:895-897` 见 `official_price` 字段即定 `OFFICIAL_ABSOLUTE`），"同一字段在不同上游不同语义须专用 Adapter"未落实。

### F9 ChannelCostVerificationEngine（方案 §4.6）
- **实现：** `service/channel_cost_verification.go`：三条对账关系（理论↔账单、账单↔余额、系统用量↔账单用量）逐项布尔 + 全真才 VERIFIED；Decimal 容差比较；**无授权一律 `BLOCKED: AUTHORIZATION_REQUIRED`（:83-88），绝不返回 VERIFIED**。测试 `TestCostVerificationAuthorityGate`、`TestCostVerificationReconciliationMatrix` 通过。
- **判定：契约与 §4.6 高度一致，但是死代码。** 零生产调用方。实际运行的监测对账链（`upstream_monitor_billing.go:190-222,628-644`）只有"两腿半"：理论↔结算凭证（且理论值与结算同源，见 F12）、人工导入发票行按 requestID 匹配；**账单↔余额变化对账在全仓不存在**（无任何 provider balance 接口调用）。诚实性方面无伪造 VERIFIED 路径：`upstream_reconciliation.go:72` 发票恒 BLOCKED、`upstream_monitor_billing.go:114` 默认 unverified。

### F10 销售价基准声明（方案 §6.2）
- **实现：** `service/sale_price_base_declaration.go`：四类 `SalePriceBaseKind` + UNSPECIFIED fail-closed；`ValidateBaseDeclaration` 拒绝基准缺失/采购成本未验证时用作基准（:76-88）；`LegacyBasisToBaseKind` 兼容映射 official/channel/current。**无测试文件**（22:32 刚交付，尚未配套）。
- **判定：契约符合，未接入。** `service/channel_batch_pricing.go` 仍用三值 basis（`:19-22`），不引用本契约；批量定价的缺失基准行为本身是正确的 fail-closed（channel 基准不回落官方价 `:1502-1504`、多档送 review `:1461,1508`、discount_plus 缺官方价转 review `:655-667`）——**"不偷换价格类型"在现网已成立**，但输出是 skipped reason 而非标准 UNVERIFIED/BLOCKED 状态；规则治理字段（优先级/生效时间/规则版本/人工锁定）在 config 结构中仍缺失（`controller/channel_batch_pricing_config.go:40-59`）。

### F11 PricingComparisonEngine + `GET /api/pricing/comparison`（方案 §8.1）
- **实现：** `service/pricing_comparison_engine.go` + `controller/pricing_comparison.go`，已路由（`router/api-router.go:52`，鉴权走 `HeaderNavModuleAuth("pricing")`）。复用单一显示契约数据源（`model.GetPricing`），未建第二套口径；无官方价不产 Ratio、未验证不产 Ratio、角标仅 input 维 FIRST_TIER_INPUT——**H3 角标语义在后端得以保持**；引擎测试 `pricing_comparison_engine_test.go` 通过（实测 ok 2.639s）。
- **偏差：**
  1. 方案要求的参数 `dimension` 与 `at` 被忽略（controller 仅读 model/channel_id/group）；
  2. 数值经 float64 ratio `formatFloat` 序列化（`pricing_comparison.go:88-97`），非全程 Decimal——与 §8.1"明确的十进制字符串"勉强兼容但违背 §5.2/§6.4 的 Decimal 原则；
  3. 维度覆盖仅 input/output/cache_read 三维，§3.3/§6.4 的按秒/按张/按次/音频/图片维度未入比较契约；
  4. controller 层无测试；
  5. **前端零消费**（`grep 'pricing/comparison' web/src` 无命中）——§8.3 阶段一"影子比对"未开始，角标真源仍是前端本地 `price.ts:697-736`。

### F12 此前已存在的生产能力（Phase 0 判定经本次复核维持）

| 能力 | 判定 | 关键证据 |
|---|---|---|
| 原厂身份门控（官网/models.dev/LiteLLM 拒绝第三方转售冒充） | **已实现** | `service/official_provider_identity.go:84-137`；`modelsdev_official_gate.go:100`（零/负价拒绝有测试）；LiteLLM 前缀拒绝 `vendor_official_pricing_parsers.go:887-926` |
| 官方价 0/NaN/Inf 拒绝 | **已实现** | `parsers.go:1167-1169`、`pricing.go:483-486,658-659`、`crosscheck:476`、`channel_model_pricing.go:2427` |
| Gemini 官网多 tab 只取 Standard 档（防 Batch/Priority/Contributor 覆盖） | **已实现**（今日 20:19 修复） | `vendor_official_pricing_parsers.go:1683-1800` `geminiStandardPricingTable`；`vendor_model_detail_test.go:219-280` 复现并锁定原缺陷；实测 Gemini 测试通过 |
| Uter Route/Bailian/UterAPI 专用分流（不继承 Generic 默认语义） | **部分实现** | `upstream_provider.go:36-43` 注册分流、`generic_upstream_pricing.go:1019-1034` snapshot 隔离属实；但无导出 Adapter 类型、无 §5.1 的 ProviderAdapter 接口形态 |
| 百炼双重身份（阿里自有→OFFICIAL_LIST，第三方→CHANNEL_QUOTE） | **部分实现** | `bailian_provider.go:1635-1641`；但自有模型判定含**模型名前缀启发式**（`bailian_pricing_page.go:344-349` qwen/wan 等兜底）——名称相似≠同一模型，存在误标官方价风险 |
| Uter-API 汇率公式（factor=1/USDExchangeRate，方向正确、NaN/Inf fail-closed） | **公式已实现，验证 BLOCKED** | `uterapi_credit_exchange_rate.go:63-64,212`；**全程 float64 而非 Decimal**（`payment_setting.go:212`、`uterapi_catalog.go:562,601`）——违背 §5.2"所有计算使用 Decimal"；无真实账户交叉验证 |
| 人工价/手动模型集合保护（H4/H5） | **已实现** | `channel_batch_pricing.go:347-349,2351,522-527`、`ChannelAutoModelListSyncEnabled:2073-2082`；守卫测试实测通过 |
| 请求级价格快照（预扣↔结算同契约，§9.2） | **已实现** | `model/billing_price_snapshot.go:124,194,230`；`relay/common/relay_info.go:134,238-241`；`service/billing_snapshot.go:47-55,173` |
| 定价 CAS 与失败隔离（Phase 5 的一部分） | **部分实现** | `service/uterroute_pricing_version.go:284-299`（无条件 CAS、指纹自愈、幂等、失败保留 ACTIVE、激活失效缓存，测试齐备） |
| 两阶段原子发布（§10.2 pricing_release/release_id/diff_json/rollback_of/staging） | **不符合（缺失）** | 全仓 Go 零命中 `release_id/diff_json/pricing_release/rollback_of`；`STAGED` 常量（:43）从未被写入，是死代码；回滚仅单行级（`controller/channel_model_pricing.go:949`），无整版本回滚 |
| 缓存版本绑定（§11） | **不符合** | 仅 20s TTL + epoch（`model/pricing.go:251,293`、`controller/pricing.go:212-226`）；fx_version/rule_version/source_hash/model_mapping_version 均未进缓存键，无主动失效 |
| 监测防同源自证（§12.2） | **不符合（残留）** | 监测理论成本重算调用**与结算完全相同的引擎** `billingexpr.ComputeTieredQuotaWithRequest`（`upstream_monitor_billing.go:320` vs `tiered_settle.go:262`）；ratio 路径注释自认"replicating service/text_quota.go…exactly""only a heuristic cross-check"（:326-343）。表达式级错误无法被监测发现。只读守卫属实：`upstream_monitor_scope_guard_test.go:32` + 本次静态扫描确认监测不写价格表 |
| 监测逐维六态（§12.4） | **不符合** | `upstream_monitor_types.go:115-133` 仅 Score/Skipped、Probe Passed/Skipped；无 PASS/MISMATCH/BLOCKED/UNVERIFIED/STALE/NEEDS_REVIEW |
| 定价页厂商 Logo（§13.3） | **不符合** | `web/src/features/pricing/components/model-card.tsx:262,1252-1255` 仍 `modelIcon || initial` 首字母占位 |
| 前端角标 H3 语义 | **已实现** | `web/src/features/pricing/lib/price.ts:697-736,688-692`（同档匹配防下标错位）、`discount-tag.tsx:67`（无参照静默）；今日 19:28-19:32 的修复有回归测试（`pricing-card-regressions.test.tsx` 等） |
| 前后端表达式语义一致性（§7.1/§7.3） | **已实现** | 同一组语义用例 `pkg/billingexpr/testdata/frontend_simulation.json` 被 Go（`billingexpr_test.go:1221`）与前端（`billing-expression.test.ts:26`）共同加载；时区显式（Go `run.go:201-207` 无效回退 UTC；前端 `runtime.ts:136-165` Intl 校验） |
| 档位语义元数据（§7.2） | **不符合** | `baseline_tier/active_tier/tier_selection_strategy` 全仓零命中；首档语义仍依赖数组顺序（`price.ts:702 tiers[0]`） |
| NOT_APPLICABLE 维度语义（§7.5） | **不符合** | 全仓零命中；缺失维度以 nil 指针省略，非显式标记 |
| 销售价 Decimal（§6.4） | **部分符合** | 规则内核 decimal（`channel_batch_pricing.go:1845-1865`），但基准价结构 `*float64`（:184-221）、逐维计算 float 乘法（:667）、展示契约 `input / 2` float 除法（`model/pricing.go:1248`）、前端 number |

---

## 3. 硬约束 H1–H8 符合性总表

| 约束 | 判定 | 关键差距 |
|---|---|---|
| H1 官方价唯一 | ⚠️ 部分 | 门控强、无类型强制；`OFFICIAL_RATIO→OfficialEligible`（F1 偏差①）；preset/兄弟预设可无证据进入官方划线价展示（§5.2） |
| H2 优特价唯一计算入口 | ❌ 有违规旁路 | `bailian_provider.go:668,830` 官方目录路径直写 `SetChannelInternalPricingFor`（本次抽查确认），绕过 batch_pricing_config 规则引擎 |
| H3 角标计算规则 | ✅ 保持 | 前端语义未变；新后端引擎同样遵守（F11） |
| H4 手动模型边界 | ✅ | fail-closed 三重开关 + prune 只标 review |
| H5 人工配置保护 | ✅ | OverwriteManual 恒 false + 守卫测试实测通过 |
| H6 自定义渠道隔离 | ⚠️ 部分 | 分流真实存在，但无导出 Adapter 契约、字段语义仍启发式（F8） |
| H7 禁止虚假验证 | ✅ 方向正确 | 引擎无凭据即 BLOCKED；发票恒 BLOCKED；测试夹具无法通过门禁（`pricing_audit_live_test.go:86` 要求 auth token + live 标记） |
| H8 单一价格真源 | ⚠️ 部分 | 显示契约唯一生产者成立；状态枚举双真源（F7 偏差②）、四类 PriceKind 无强制 |

---

## 4. 第 14 章异常测试矩阵覆盖审计

**有测试（16/29 ≈ 55%）：** NaN/Inf、上游价缺失、报价 STALE、转售冒充原厂、相似模型名拒绝合并、Input/Output 单位不一致、Token↔按秒拒绝、官方价隔离不升级、DERIVED_FROM_OFFICIAL 标记、汇率换算幂等、时间档位边界、人工价保护、手动模型集合边界、并发 CAS、发布中断、账单缺失 BLOCKED、历史价 STALE。

**部分覆盖（7/29 ≈ 24%）：** 官方价暴涨 100 倍（仅监测 inflation 测试，无官方价发布侧强审用例）、倍率重复应用、分组倍率跨层、汇率为 0（`billing_fx.go:44` 回退历史价，无专用拒绝测试）、仅 Input 更新整批不发布、同源自证发现能力。

**无测试（6/29 ≈ 21%）：**
1. 官方价为 0 的发布拒绝（仅门控侧覆盖价格读取，发布链路无用例）；
2. 汇率方向错误阻止发布；
3. 充值折扣重复应用；
4. **夏令时切换**（全仓零 DST 用例，仅 `run.go:203` LoadLocation 机制存在）；
5. 测试夹具冒充真实账单的显式门禁用例；
6. 回滚遇新人工修改的保护（`controller/channel_model_pricing.go:984` 有 expectedVersion CAS 但无测试锁定"回滚不覆盖新人工修改"）。

---

## 5. 最严重偏差清单（按风险排序）

### P0（阻断方案验收）
1. **Phase 1 契约层整体悬空——"治理引擎"尚不存在于生产链路。** PriceWriteGuard / ClassifyPriceKind / ResolveRatioScope / PriceConsistencyGuard / OfficialPriceEvidence / ClassifyProviderField / ChannelCostVerificationEngine / SalePriceBaseDeclaration 八个组件生产调用点合计为 **0**（唯一例外是 F4 的 DERIVED 标记已写入但无消费）。按 §16.1，现阶段任何"定价治理已生效"的表述都不成立。
2. **跨层写入违规仍活跃：** 百炼官方目录直写销售价（H2 旁路，`bailian_provider.go:668,830`）；Uter Route 官方价×倍率写渠道价无派生标记（`upstream_uterroute.go:1906-1939`）；守卫例外把 AUTO 官方→销售价派生永久合法化且可被来源前缀绕过（F2）。
3. **监测同源自证未消除（§12.2）：** 监测理论值与结算共用 `billingexpr.ComputeTieredQuotaWithRequest`，表达式级错误监测必然发现不了——恰好命中 §14"监测与创建使用同一错误结果"场景的反面。
4. **两阶段原子发布核心缺失（§10.2/10.3）：** 无 pricing_release/release_id/diff/整版本 rollback_of；STAGED 死代码；必需模型失败时整渠道批次不发布的机制不存在。

### P1（功能缺陷）
5. 真实采购成本三对账缺"账单↔余额"腿，余额接口不存在（§4.6）；无凭据链路的诚实性依赖调用方自觉传入 HasAuthority。
6. 维度级证据无落库路径；现行 crosscheck 对权威来源直接豁免数值比对（§3.4 违背）。
7. Uter-API 全链 float64（§5.2 明令 Decimal）；`model_ratio×2` 通用公式残留 8 处（`vendor_official_pricing.go:733` 为源头，被 ≥10 个 parser 调用；另有 `channel_model_pricing.go:813-814` 硬编码 Div(2)）。
8. preset 无来源/审核人/更新时间字段即充当官方划线价，-100 预设源头是 basellm 社区镜像而非厂商官网（`controller/ratio_sync.go:41,1418-1421`，§3.1 违背）。
9. 状态枚举五套并存 + 同义常量双真源；监测路径无 STALE；任务态未按 §9.1 拆分。

### P2（体验/工程性）
10. Comparison API 参数不完整（dimension/at 被忽略）、controller 无测试、前端影子比对未启动。
11. 定价页首字母 Logo 占位仍在（§13.3 违背）；`official_verified` 类型声明无消费。
12. NOT_APPLICABLE、§7.2 档位元数据未建。

### 5.1 对 WorkBuddy Phase 0 报告的勘误（审计抽查发现）
- Phase 0 §2 称守卫现状"无静态守卫测试"——今晚已补 `pricing_write_sovereignty_guard_test.go`（范围见 F2.3）；
- 子代理与基线中部分行号有漂移（如 `statusIsComparable` 实为 `crossCheckOfficialPrice`，`channel_official_crosscheck.go:371`），本报告全部以本次实测行号为准；
- Phase 0 其余关键结论（bailian 直写、group_ratio 复用、比较前端本地、release 缺失）均经本次源码复核**成立**。

---

## 6. Phase 1 报告门禁声明的独立复核

WorkBuddy 在 `PHASE-01-IMPLEMENTATION-2026-12-03.md` 声明全部门禁通过，本次审计独立执行了可复核的部分：

| 命令（本次实际执行） | 结果 |
|---|---|
| `go test ./model/ -run 'PriceKind\|RatioScope\|PriceVerification\|Consistency\|OfficialPriceEvidence\|Publishable' -count=1` | ✅ ok（2.965s） |
| `go test ./service/ -run 'PriceWriteSovereignty\|...ProviderFieldSemantics\|CostVerification\|...' -count=1 -v` | ✅ 全部 PASS（含三对账矩阵、authority gate、守卫矩阵） |
| `go test ./service/ -run 'PricingComparison\|CompareDecimal' -count=1` | ✅ ok（2.639s） |
| `go test ./service/ -run 'Gemini' -count=1` | ✅ ok（3.329s） |
| `gofmt -l`（10 个今晚新增/改动文件） | ✅ 无输出 |
| 全量 `go test ./...`、前端 `vitest run`、`verify-all.sh` | ⛔ **未执行**（耗时/非本审计范围；WorkBuddy 声明的全绿结果未经本次复核） |

新增契约文件均带 AGPL 版权头、注释密度与 fail-closed 纪律良好，工程规范符合 `AGENTS.md`。

---

## 7. 审计限制

1. **时点性：** WorkBuddy 在审计期间（22:04→22:32）持续提交新文件，本报告截至 22:40 快照；22:32 后 `channel_batch_pricing.go` 又出现改动（4 行，未涉及基准声明接线），下一次接线动作不在本报告范围内。
2. **未执行真实账户验证：** §4.6/§5.2 要求的真实账单、余额交叉验证属 BLOCKED: AUTHORIZATION_REQUIRED，本审计无法也不应代为验证（方案 §4 与 AGENTS.md 安全条款均禁止在审计中执行真实支付/账户操作）。
3. **未运行全量测试矩阵：** Phase 1 报告声明的 service/controller 全量测试与前端 1477 用例本次仅抽样复核。
4. **工作区含大量非今晚的历史未提交改动**（12-02 及更早会话产物），报告已按 mtime 区分，但个别 18:30–20:22 的改动（token.go、前端 pricing 等）未逐行审计，仅覆盖其与方案条款的交叠部分。

---

## 8. 建议（不改动代码，仅供 WorkBuddy 后续阶段参考）

1. **接线优先于新增契约：** Phase 1 剩余工作应是把八个契约组件接入 `UpsertChannelOfficialPricingInTx` / `SetChannelInternalPricing*` / `crossCheckOfficialPrice` / 监测链，并把守卫调用做成运行时强制（而非仅测试期扫描），否则 §2.3 门禁永远无法达成。
2. **重新谈判"守卫例外"：** AUTO 官方→销售价派生要么在方案层面获得明确豁免记录，要么在 Phase 2 切断并迁移现有数据；同时把来源前缀白名单改为集中登记的 source 枚举，防伪造。
3. **统一状态枚举迁移计划：** 五套旧状态字符串应列出替换顺序，先收敛 `channel_model_pricing.go:236` 与 `PriceVerificationUnverifiedValue` 的双真源。
4. **Phase 5 动工前先建 pricing_release 表与批次模型选择快照结构**，否则 CAS 再完善也不满足 §10.3"整渠道批次不可发不完整结果"。
5. **监测独立性（Phase 6）是最高优先级的正确性风险：** 在 F9 引擎接线之前，监测页输出的 PASS 均应视为"未经独立验证"，建议前端/报告先行标注。
6. 按 §16.1 口径，最终状态如实标注：**当前 = PARTIALLY_BUILT；Phase 3/6 真实对账 = BLOCKED: AUTHORIZATION_REQUIRED**。

---

*报告生成：Qoder Desktop 审计会话；除 §6 所列只读验证命令外未执行任何写操作。*

---

# 增量审计（22:40 → 23:35 快照）

> 本章应作者要求追加，覆盖首轮报告快照之后 WorkBuddy 的新交付。审计约束不变：只读、未改动任何 WorkBuddy 代码。

## 9.1 增量时间线（mtime 证据）

| 时间 | 交付物 | 性质 |
|---|---|---|
| 22:36 | `model/pricing_release.go` + 测试 | §10 原子发布表 + CAS + 回滚 |
| 22:37 | `service/upstream_monitor_dimension_verdict.go` + 测试 | §12.4 逐维六态 |
| 22:38 | `model/pricing_cache_invalidation.go` + 测试 | §11 8 维缓存失效 |
| 22:44 | `PHASE-02-07-IMPLEMENTATION-2026-12-03.md` | Phase 2–7 交付报告 |
| 22:53 | `service/upstream_monitor_billing.go`（改动）+ `upstream_monitor_verification_return_test.go` | 真实调用发现的返回值 bug 修复 |
| 22:58 | `REAL-CALL-MONITOR-TEST-2026-12-03.md` | 真实调用监测报告 |
| 23:02 | `AUDIT-PRICING-GOVERNANCE-V2-2026-12-03.md` | 工作树内的第三方独立复审报告（署名 Qoder 复审） |
| 23:16–23:19 | `model/pricing.go`、`controller/pricing.go` + `official_prices_cache_invalidate_test.go` | §11 生产接线（D5） |
| 23:25 | `model/pricing_kind_contract.go`、`model/channel_model_pricing.go` | §2.3 守卫生产接线（D2）+ 白名单扩容 |

## 9.2 逐项审计结论

### F13 · §10 原子发布（`model/pricing_release.go`）— 契约合格，仍为零接线
- 表结构 15 字段与方案 §10.2 清单一一对应；`ActivatePricingRelease` CAS（旧 ACTIVE 降级 + 目标激活同事务、`RowsAffected==1` 强校验、版本错配拒绝）与 `RollbackPricingRelease`（回滚即新版本、版本单调取大）逻辑正确，SQLite 内存库矩阵测试通过。
- **但全仓除 `model/main.go:401` AutoMigrate 注册外，无任何生产代码创建 STAGED release、调用激活/回滚/查询接口**（grep `ActivatePricingRelease|RollbackPricingRelease|CurrentActivePricingRelease|PricingReleaseStatusStaged` 非测试命中仅定义文件自身）。自动同步链仍直接落库，§10.2 九步流程与"批次不可发半套价格"在生产上不成立。**维持 P0（首轮 F8/§5 偏差项不变）。**
- 回滚"不得覆盖后续人工修改"仅为注释约定（`pricing_release.go:102`"调用方必须先确认"），无代码级人工变更检测。

### F14 · §11 缓存失效（`model/pricing_cache_invalidation.go`）— **已部分接入生产（D5）**
- 8 个维度常量与方案 §11 清单逐一对应；`IsStaleRelativeTo` 把"当前新增、快照缺失"的维度也判为过期，防绕过设计正确。
- 生产接线核实：`model/pricing.go:298` 在 `InvalidatePricingCache` 中调用 `BumpAllCacheInvalidationDimensions`；`controller/pricing.go:214-234` 官方价缓存条目记录快照并在命中时做 `IsStaleRelativeTo` 判定（注释自认"D5 的生产接线点"）。新增 `controller/official_prices_cache_invalidate_test.go` 通过。
- **保留偏差：** 唯一失效生产者是全量 Bump——`InvalidateCacheDimension` 单维调用在生产代码中仍为零。来源抓取、汇率更新、规则发布单独变化时不会 bump 对应维度，"多维精确失效"目前名存实亡（所有维度总是同时递增，等效于旧 epoch）。§9 首轮 F5"四态无生产者"仅官方价缓存这一条链路得到改善。评级从 P1 → **P2（部分闭环）**。

### F15 · §12.4 逐维六态（`service/upstream_monitor_dimension_verdict.go`）— 契约合格，零接线
- 六态枚举与方案一致；判定优先级（无凭据→BLOCKED 最先、已验证但无本次证据不得 PASS、未知值 fail-closed 到 UNVERIFIED）设计严格，矩阵测试通过（本轮复跑 ok）。
- **生产调用方为零**：`ResolveDimensionVerdict`/`DimensionVerdictDetail` 非测试引用仅出现在 WorkBuddy 自己的整改清单（AUDIT 文档 :203 标为待办）。监测 run 实际输出仍是旧四态 verdict + 账单三态。首轮 F6"监测六态未接入"维持不变。

### F16 · 监测计费链修复（`service/upstream_monitor_billing.go`，22:53）— 真实生产改动，质量良好
本轮最大的一块**真实接入生产链路**的改动，且有真实调用佐证：
1. **具名返回值 bug 修复：** 原 `reconcileBilling` 非具名返回值 + `defer` 写 `recon.Verification`，Go 语义导致 defer 写入丢失，运行时四级验证链永远为空对象。修复为具名返回值并补 `TestReconcileBillingAlwaysReturnsVerificationChain` 锁定三条 return 路径（本轮复跑通过）。根因分析（REAL-CALL §4）诚实且正确——旧测试只测纯函数构造器、未测接线，属"构造器绿、链路空"的典型漏检。
2. **四级验证链 `buildBillingVerificationChain`**（§4.6 公开验证级别：UpstreamUsage/UterSettlement/PurchaseCost/SupplierInvoice）：起始全 UNVERIFIED + 原因、仅凭不可变凭证升级、`FullyVerified` 需四级同时满足——fail-closed 纪律合格。
3. **新增 `theoreticalQuotaFromRatioContract`：** Uter-API/Uter Route 等倍率契约渠道此前因无 BillingExpression 被永久卡 UNVERIFIED，现从冻结 PriceContract 独立重算（Decimal、复刻网关 quota=1 下限、读不到即 fail-closed）。作为监测侧独立复算路径符合 §12.2 方向（expression 渠道仍共享 `billingexpr`，首轮"同源自证"缺口在分级基础上收窄但未清零）。
4. **观察项（非缺陷，建议复核）：**
   - `promptUsageMismatch` 在结算日志未记录 usage_semantic 时**同时接受两种 token 口径**，属对 usage 维度的有意 fail-open（金额对账保持独立）。方向合理，但会让"缺观测标记"的真实不一致被放行，建议在监测报告中单独标注 `SEMANTIC_UNRECORDED`。
   - 金额容差 `diff <= theoretical/20+1`（5%+1 quota）为代码内联常量，方案 §12 未授权此数值，建议显式登记为治理参数。
   - `theoreticalQuotaFromRatioContract` 依赖"非零 cache 维度只出现在 Claude 渠道"的快照不变量（注释已声明），该不变量一旦被他渠道打破会静默误判口径，建议加断言或按 provider 分支。

### F17 · 真实调用测试报告复核（REAL-CALL-MONITOR-TEST，22:58）
- 与首轮 §4.2 不同，本轮 WorkBuddy **确实执行了真实付费调用**（渠道 1391 Claude-Basic，claude-sonnet-5，两次各 ~$0.00052，低于自设 $0.001 上限），request_id 可追溯、凭证冻结快照可查。凭据纪律（仅当次内存使用、不落盘）符合方案 §4 与 AGENTS.md。
- 对账结论"实扣 576 = 快照重算 576"与 §12 full_chain 方向一致；**但"修复未在运行二进制生效"被如实记录**（3000 端口二进制构建于 20:22，早于修复；未授权不重启）。运行时验证状态应记 **IMPLEMENTED_NOT_VERIFIED**，待 rebuild 后复核四级链返回。
- usage 差异（上游 62 vs Uter 1915）被解释为上游注入缓存上下文、按维度计价不虚报——解释自洽，且 `UpstreamUsage` 保持 UNVERIFIED 是正确 fail-closed 行为；不构成 H7 违规。
- **无夹具冒充真实验证的迹象**：报告反而以真实调用推翻了"单测全绿"的假象（发现返回值语义 bug），可信度较高。

### F18 · 守卫生产接线（D2，23:25）与白名单扩容
- `PriceWriteGuard` 获得**首个生产调用点**：`model/channel_model_pricing.go:1208-1222`，`pricingReplaceableByOwner` 中 AUTO owner + 非空 source 必须过 `StrictAllows`，拒绝即不覆盖（fail-closed）。方向正确。
- 其余主权写入点（`UpsertChannelOfficialPricingInTx`、`SetChannelInternalPricingFor`、批量定价入口）仍不经过守卫——§2.3"所有价格写入必须通过统一守卫"仍未达成，但已从零突破到一。
- **白名单扩容偏差（首轮 F9 加重）：** `autoDerivedPriceSource` 新增 `generic-/generic:/apiko-` 前缀，注释称与生产真源 `IsAutoDerivedPricingSource`（`channel_model_pricing.go:1116-1128`）取并集。逐字对照后：守卫集合 = 生产集合 ∪ {bare "newapi","bailian","uterroute","uterapi","batch","auto"}。守卫不会误拒合法同步（无行为回归），但跨类写入例外通道比生产真源更宽（"automl-x"、"batchfile-x" 均放行）。作为"唯一主权判定器"接入生产后，这一宽容度从测试语义变成运行时语义，建议下一轮收紧为与生产真源完全一致的带分隔符前缀。
- 首轮 P1 偏差 `OFFICIAL_RATIO → OfficialEligible:true`（比例推导价被归入官方价资格）在 23:25 版本仍未修正。

### F19 · 工作树内第三方复审报告（AUDIT-PRICING-GOVERNANCE-V2，23:02）
- 该文档为署名"Qoder（独立复审）"的代码审计报告，结论（11/13 生产文件零调用、§16.1 红线踩线、CAS/回滚未接线、六态未接入、比较 API 三处偏差）与本审计 22:40 快照**高度收敛**，可交叉印证首轮 P0 清单属实。
- 其整改建议 §7 的接线顺序（守卫→release→缓存→六态→基准消费）与其后 23:16–23:25 的实际动作吻合（缓存 D5、守卫 D2 已做，六态/基准消费仍待办）——WorkBuddy 正在按其整改清单滚动推进。
- **纪律注意：** 该报告同时存在于 `docs-dev/`，与本审计输出（`reports/`）非同一文档，引用时需区分署名与快照时点。

### F20 · Phase 2–7 交付报告表述复核
- `PHASE-02-07-IMPLEMENTATION.md` 交付清单逐项标"已实现"，其中 Phase 5（原子发布）与 Phase 6（六态）按 §16.1 口径应标"契约就绪/未接线"而非"已实现"——该夸大已被 AUDIT-V2（§4.13）与本审计共同确认。
- 其"合计 38 行新增/1 行删除（修改文件）"与实测不符：仅 `channel_batch_pricing.go` +4/-1、`upstream_monitor_billing.go` 改动远超 +200 行，且监测链改动未列入交付清单。报告完整性风险（对应 AUDIT-V2 F13）成立。
- 诚实项：总状态标 PARTIALLY_VERIFIED、真实调用推迟声明、group_ratio 未拆声明均属实。

## 9.3 增量门禁复核证据（本轮实际执行）

| 命令 | 结果 |
|---|---|
| `go test ./model/ -run 'PricingRelease\|CacheInvalidation' -count=1` | ✅ ok（4.511s） |
| `go test ./service/ -run 'DimensionVerdict\|ReconcileBilling\|VerificationChain\|FourLevel' -count=1` | ✅ ok（4.401s） |
| `go test ./controller/ -run 'OfficialPricesCache' -count=1` | ✅ ok（4.321s） |
| 生产调用点 grep（guard / release / dimension / base_price_kind） | 见 F13/F14/F15/F18 逐项引用 |
| 三份新文档全文通读 | 结论与源码交叉验证，偏差已单列 |

## 9.4 更新后的总体裁定（23:35 快照）

**维持 PARTIALLY_BUILT，但接线进度从 0/8 提升至 2.5/8：**

| 组件 | 22:40 | 23:35 |
|---|---|---|
| PriceWriteGuard（§2.3） | 零接线 | **1 个生产调用点**（覆盖判定 fail-closed） |
| 缓存失效（§11） | 零接线 | **官方价缓存已消费快照**；但仅全量 bump |
| 原子发布（§10） | 零接线 | 仍零接线（仅 AutoMigrate）——P0 维持 |
| 逐维六态（§12.4） | 零接线 | 仍零接线 |
| BasePriceKind（§6.2） | 只存不读 | 仍只存不读（grep 复核无读取方） |
| 监测四级验证链（§4.6/§12） | 运行时恒空 | **修复并在单测/真实调用路径接通**（运行二进制待 rebuild 复核） |
| 比较 API（§8） | 骨架上线 | 无变化（dimension/at 仍缺、float64 未改 Decimal、无 handler 测试） |

**新增 P1 级建议项：** ① pricing_release 生产者（同步链改 staging→CAS）是下一关键闭环；② 守卫白名单收紧至生产真源同集；③ 六态接入监测 run 输出并逐维持久化 11 项证据；④ 3000 端口二进制 rebuild 后按 REAL-CALL 报告流程复核四级链运行时返回（需用户授权重启）。

**当前审计状态：PARTIALLY_VERIFIED（增量部分）；整体仍为 PARTIALLY_BUILT。**

---

*增量审计生成：Qoder Desktop 审计会话，23:35 快照；只读验证命令见 §9.3，未执行任何写操作。*
