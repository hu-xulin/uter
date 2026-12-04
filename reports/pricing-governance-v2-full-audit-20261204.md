# Uter 定价治理统一技术方案 v2.0 — WorkBuddy 代码独立审计报告

**审计日期：** 2026-12-04
**审计依据：** `Uter 定价治理统一技术方案（优化定稿建议版）` v2.0（2026-12-03，附件 `bc048f2c-e986-45e9-83cf-8a9eab40a31d.txt`）
**审计对象：** WorkBuddy 在 `/Users/lincolnhu/uter` 工作树中未提交的定价治理改动（基线 HEAD `c31d8b6f6` v1.9.48）
**审计方式：** 独立只读审计（代码逐行核对 + git diff + 真实命令验证）。WorkBuddy 的自述文档（`docs-dev/pricing-remediation/`、`reports/`）仅作对照，不作为事实依据。
**审计纪律：** 本次审计未修改任何 WorkBuddy 代码。

---

## 0. 总体结论

> **最终状态：PARTIALLY_VERIFIED（部分达成，不可按方案 §16 验收通过）**

WorkBuddy 的实现覆盖了方案的大部分骨架，且**质量方向正确**：四类价格身份契约、官方价证据链与 fail-closed 门控、成本验证引擎三条对账、监测独立重算、两阶段原子发布（同事务 CAS）、八维缓存失效、Comparison API、H1/H2/H8 硬约束——这些均有真实代码与实质性回归测试支撑，**未发现伪造 VERIFIED / 虚假账户验证等违反 H7 的行为**。

但按方案"必须严格并完整实现"的标准，存在 **6 项 P0 级实质缺口**（详见 §8 风险分级）：

1. **§2.3 统一 PriceWriteGuard 未达成**：官方字段主写入函数不经守卫、静态扫描仅覆盖 2 个模块，"扫描全部写入路径"未实现。
2. **§4.3 分组倍率未真正拆分**：现网计费路径仍是裸 `group_ratio` 复用（`relay/relay_task.go:334-445` 等），新增的 `pricing_ratio_scope.go` 仅为语义标注层，文件自述"不修改现有 group_ratio 的数值计算"。
3. **§6.2 base_price_kind 是纸面契约**：前端零引用（已实测 grep 确认），`BasePriceKind` 恒为空、一律走 legacy basis 映射、校验恒通过——对现有批量定价零行为变化（`service/channel_batch_pricing.go:1400-1403` 自述）。
4. **§9.2 CURRENT_VERIFIED / LAST_KNOWN_GOOD / STALE 三分未实现**：全仓代码 0 命中（仅文档提及）；且 task 重试路径每次重新取价（`service/billing_snapshot.go:51-53` 注释自认），违背"预扣与结算遵循同一份价格契约"。
5. **§7 表达式治理基本未达成**：比较引擎另建第三套正则解析路径（后端引擎正则 / billingexpr 解释器 / 前端独立解析器并存）；后端时间档位测试无固定时钟注入且断言析取化（`billingexpr_test.go:1044-1047` "want 7000 or 3500"）；计费维度矩阵仅覆盖约 6/16；`tier_selection_strategy` 元数据不存在。
6. **§14 异常矩阵 ≥7 个场景无定向测试**：汇率方向错误、汇率重复换算、充值折扣重复应用、夏令时切换、仅 Input 更新不发不完整批次、夹具冒充真实账单的自动门禁、监测同源注入错误（表达式渠道场景）。

---

## 1. 改动范围盘点

| 维度 | 数量 |
|---|---|
| 已跟踪文件修改（不含 `.uap/` 状态） | ~100 个（后端 ~40，前端 ~60） |
| 新增未跟踪代码文件 | 51 个（后端 Go 33，前端 TS/TSX 13，其他 5） |
| diff 规模 | 153 files changed, +5,360 / −1,299 |
| WorkBuddy 自述文档 | `docs-dev/pricing-remediation/` 24 份 + `reports/` 多份 |

新增核心文件与方案章节映射：

| 方案章节 | WorkBuddy 新增文件 |
|---|---|
| §2.3 写入主权 | `model/pricing_kind_contract.go`, `service/pricing_write_sovereignty_guard_test.go` |
| §3.3 维度证据 | `model/official_price_evidence.go(+wiring)` |
| §3.4 一致性 | `model/price_consistency_guard.go` |
| §3.5 转换器 | `model/official_price_converter.go` |
| §4.3 倍率拆分 | `model/pricing_ratio_scope.go` |
| §4.5 字段语义 | `service/provider_price_field_semantics.go` |
| §4.6 成本验证 | `service/channel_cost_verification.go` |
| §6.2 基准声明 | `service/sale_price_base_declaration.go` |
| §8.1 比较引擎 | `controller/pricing_comparison.go`, `service/pricing_comparison_engine.go` |
| §9.1 四状态 | `model/price_verification_status.go` |
| §10.2 原子发布 | `model/pricing_release.go`, `service/uterroute_pricing_version.go` |
| §11 缓存失效 | `model/pricing_cache_invalidation.go` |
| §12 监测独立 | `service/upstream_monitor_billing_independent.go`, `upstream_monitor_dimension_verdict.go` |
| §8.3 影子比对 | `web/src/features/pricing/lib/comparison-shadow.ts`, `hooks/use-pricing-comparison-shadow.ts` |

---

## 2. 硬约束 H1–H8 逐项判定

| 编号 | 判定 | 证据与说明 |
|---|---|---|
| H1 官方价唯一 | **符合** | 推导/倍率类 price kind 全部 `OfficialEligible:false`（`model/pricing_kind_contract.go:82-87`）；`official_price_converter.go:79` 据此拒转官方；百炼第三方模型不晋升官方（`model/channel_official_crosscheck.go:272,325`）；`CanPublish` 仅 VERIFIED 放行（`model/price_verification_status.go:41-49`）。轻微缺口：预设价"审核人/审核记录"字段未建模。 |
| H2 优特价唯一计算入口 | **符合** | `batch_pricing_config` 仍是唯一自动售价权威（`service/channel_batch_pricing.go:2203`）；官方标价源禁直写销售价（`model/channel_model_pricing.go:1801`）；百炼无规则 fail-closed（`service/bailian_provider.go:639-659`）。未发现平行定价系统。 |
| H3 角标计算规则 | **部分符合** | 后端已按 H3 统一计算（首档+同档官方比较、无官方价 `visible:false`，`service/pricing_comparison_engine.go:131-133,413-483`）；**但前端角标仍由本地 `getDiscountInfo` 渲染**（`web/src/features/pricing/components/discount-tag.tsx:48`），后端角标未被 UI 消费——处于 §8.3 阶段一，"后端统一输出"仅完成一半。 |
| H4 手动模型边界 | **符合** | 手动模型列表 fail-closed（`service/channel_batch_pricing.go:2115,2217-2224`）；边界测试 `controller/manual_model_selection_boundary_test.go:19,32,66`。 |
| H5 人工配置保护 | **符合** | `!OverwriteManual && manualModelPrice → skip`（`channel_batch_pricing.go:526-528`），自动路径强制 `OverwriteManual=false`（:2402-2406）；发布 gate `manual_price_protection`（`service/uterroute_pricing_version_commit.go:143`）。覆盖人工价仅通过运营显式保存的规则字段，非隐蔽绕过。 |
| H6 自定义渠道隔离 | **部分符合** | Generic 路径对自定义渠道显式报错（`service/generic_upstream_pricing.go:1040-1042`）；但四个 Adapter 是**类型别名薄封装**（`service/upstream_provider.go:34-39` 注释自认"不复制任何取数逻辑"），且 UterAPI 下游仍复用 generic 逻辑（`service/uterapi_catalog.go:562` 调 `applyGenericGroupPurchaseCost`），GenericNewAPIAdapter 并非注册 adapter（契约测试用 `ManualProviderAdapter` 顶替）。 |
| H7 禁止虚假验证 | **符合** | 无凭据一律 `BLOCKED: AUTHORIZATION_REQUIRED`（`service/channel_cost_verification.go:83-88`）；字段语义表全表默认 UNVERIFIED（`service/provider_price_field_semantics.go:53-83`）；夹具冒充真实账单被门禁拒绝（`service/audit_p0_failclosed_test.go:42-65`）。未发现伪造 VERIFIED 路径。Uter.api 公式仅由夹具自证（见 §5 详findings），属"未证明"而非"伪造"，按方案应标 `BLOCKED: AUTHORIZATION_REQUIRED`。 |
| H8 单一价格真源 | **符合** | 复合唯一索引 `idx_channel_model_pricing_identity`（`model/channel_model_pricing.go:66-71`）+ `PricingVersion` 哈希 + ACTIVE release 指针（`model/pricing_release.go:32-90`）。 |

---

## 3. 分章节详细审计

### §2 统一价格数据模型 — 部分符合

- **2.1 四类价格**：`PriceKindClass` 四值 + `UNCLASSIFIED` fail-closed（`model/pricing_kind_contract.go:39-47`），未知值绝不默认官方。缺口：存储层仍是裸 `PriceKind string`（`model/channel_model_pricing.go:193`，且被测试显式锁定不改类型），约束是"分类+入口校验"而非类型/数据库级强约束。
- **2.2 PriceRecord 字段**：`SourceType→PricingSource`、`SourceURL/SourceRecordID/EffectiveFrom/Until/RawHash→OfficialPriceEvidence`（`model/official_price_evidence.go:59-65`）、`FreshnessStatus`（比较引擎）、`RuleVersion→PricingRelease.RuleVersions` 均已落地；**缺** `SourceVersion` 独立字段、`RawValue` 未显式命名，且证据字段仅在 JSON 结构内、非 DB 列/索引，无法 SQL 级按时效查询。
- **2.3 写入主权**：守卫本体存在（`DetectCrossClassWrite`、`GuardPriceWriteBySource`，`pricing_kind_contract.go:151-169,254-271`）并接入了采购成本、销售价、InternalPricing 等主要写入点（`channel_model_pricing.go:447,1243,1802,1862,1940`）。**不符合点**：
  - `UpsertChannelOfficialPricingInTx` 对官方字段本身（tx.Create/Save，:1502,:1556）不经跨类守卫；
  - `ClearAutoDerivedChannelPricing`、`MarkChannelPricingNeedsReviewForModels` 直接写库未过守卫；
  - 静态守卫测试为**源码文本扫描**（`filepath.Glob("upstream_monitor*.go")` + 6 个禁止函数名匹配，`service/pricing_write_sovereignty_guard_test.go:36-60`），仅覆盖监测与百炼 2 个模块，未实现方案要求的"扫描新增及现有全部写入路径"。

### §3 官方价治理 — 部分符合

- **3.1 优先级链**：真实实现（`controller/pricing.go:313-318` vendor 官网→Models.dev→LiteLLM→预设→上游参考；`service/vendor_official_pricing.go:214-233` first-wins，低优先级不得补维度 :597-599）。转售门控落实：models.dev 原厂门控 `fetchModelsDevAllOfficialReferenceGated`（`service/modelsdev_official_gate.go:149`，拒绝更便宜转售候选、无原厂 fail-closed）、LiteLLM 转售前缀黑名单（`vendor_official_pricing_parsers.go:887-891`）。**缺口**：第 5 优先级"兄弟预设"补位（`pricing.go:345-348`、`ratio_sync.go:1519-1558`）构成方案 §3.1 警示的自动兜底通道（虽为精确键匹配）。
- **3.2 两优先级分离**：冲突记录已落实（跨来源冲突降 NEEDS_REVIEW 并写 ReviewReasons，`official_price_evidence_wiring.go:66-73`；渠道价 vs 同步基线不一致标 needs_review，`channel_official_crosscheck.go:14-24`）。**缺口**：plaza 展示的预设参考价不经过证据链、直接作为划线"官方价"（`controller/pricing.go:82-88`），身份未显式降级为"受控参考数据"。
- **3.3 维度级证据 15 项**：15 字段全部存在于结构体（`official_price_evidence.go:55-74`）；模型级状态仅全维度 VERIFIED 才 VERIFIED（`wiring.go:215-241`）+`IsPublishable` 逐维判定——方向正确。**实质缺口**：
  - 枚举缺 cache 5m 独立维度、缺 region-specific 维度；long_context/batch 有枚举但 wiring 从不填充；
  - `buildOfficialPriceEvidence` 未填 `SourceURL/EffectiveFrom/Until/ServiceTier`（`wiring.go:138-153`），`RawValue` 被写成标准化值，**原始金额丢失**；
  - 展示链的模型级 `ChannelOfficialVerified` 布尔仍独立存在（`model/pricing.go:1297`、`controller/pricing.go:487`），由 `channelOfficialReferenceAvailable` 而非维度证据集合授予，两条链未合流。
- **3.4 PriceConsistencyGuard**：8 项校验实现 6 项（身份/维度/币种单位标准化/地区+服务等级，`price_consistency_guard.go:53-85`）；**生效时间一致、缓存/长上下文/批量条件一致 2 项缺失**。6 种结果分支齐备（:31-37）；阈值只作预警（Reason 记录，:90-92）与"任何 DIFFERENCE 阻止自动合并需人工放行"符合 fail-closed 语义。
- **3.5 转换器**：注册表含 ratio/token/cache_ttl/audio/image/per_second/per_image/per_call（`official_price_converter.go:60-69`），无匹配 fail-closed 且不删价（:211-224）。**缺口**：无 `LongContextPriceConverter`；各转换器未声明方案要求的 8 项元数据（结构仅 5 字段）；`model_ratio × 2` 残留 8 处（`controller/channel_model_pricing.go:334`、`setting/custom_pricing/channel_price.go:131`、`service/generic_upstream_pricing.go:455`、`service/upstream_monitor_cost.go:236` 等）——其中 **`generic_upstream_pricing.go:455` 将目录 model_ratio×2 直接镜像为官方 token 档位**（已实测 Read 确认），是通用换算的活跃使用点，违背 §3.5 禁令。

### §4 上游报价与真实采购成本 — 大体符合，两处保留

- **4.1 分离**：类型契约 + 售价基准要求成本已验证（`sale_price_base_declaration.go:80`）+ 无采购证据禁止回退（`upstream_billing_samples.go:22,152`）。未发现报价直写成本或官方×倍率冒充成本。保留：分离靠约定+守卫测试，非 DB 层强约束。
- **4.2 account 策略**：步骤 1–6、8 有实现（UNVERIFIED 默认、`CanWriteVerifiedPrice` 永不因字段语义给 VERIFIED）；**步骤 7 无显式策略编排、步骤 9 仅手动发票导入对账**，自动账单拉取未实现（WorkBuddy 自述亦标 BLOCKED）。未发现伪造路径。
- **4.4 别名派生价**：`DERIVED_FROM_OFFICIAL + UNVERIFIED + UPSTREAM_QUOTE` 强制（`channel_model_pricing.go:245`；测试 `gpt_luna_official_price_governance_test.go:144-148`，含反向对照）。**PASS**。
- **4.5 字段语义映射**：七类语义齐全、unknown fail-closed（`provider_price_field_semantics.go:33-39,103-113`）。缺口：同一字段不同语义需专用 Adapter 的强制仅在 Uter.api/百炼零散实现，无注册层强制。
- **4.6 ChannelCostVerificationEngine**：三条对账关系真实计算差异（Decimal 容差，`channel_cost_verification.go:72-125`；`IsVerified` 要求三项全真 :51-53）；无凭据 BLOCKED（:83-88）；"余额差÷token"未出现且注释明令禁止（`upstream_invoice.go:241`）。**缺口**：十步中步骤 1–2（账户身份/规则自动获取）无实现；引擎无专属单测文件，仅由 `upstream_invoice_test.go:234` 间接覆盖。

### §5 Uter.api / Uter Route / 百炼专用适配 — 混合

- **5.1**：薄封装问题（见 H6）。独立 Fetch payload 类型是真实的（"never force different price models into one lossy structure"，`upstream_provider.go:19-21`），但"独立价格计算和验证"未在 Adapter 层强制。
- **5.2 Uter.api 公式**：汇率方向、credit 含义有详细注释（`uterapi_credit_exchange_rate.go:33-53`、`payment_setting.go:177-231`）；fx 变更精确失效缓存（`exchange_rate.go:172`）；FXVersion 绑定发布记录（`pricing_release.go:40`）。**不符合点**：
  - "所有计算使用 Decimal，不允许浮点近似"未达成：`USDExchangeRate` 为 float64、`decimal.NewFromFloat(rate)` 引入浮点源、`Ratio float64`（`uterapi_catalog.go:97`）、`BatchTierRule.Value float64`（`channel_batch_pricing.go:326`）；
  - `RatioScopeInfo` 缺"是否已含于原始报价"字段、生效时间、来源三项声明；
  - 公式正确性仅由夹具自证（`USDExchangeRate = 7` 类测试），无真实账单/余额交叉验证——按方案 §5.2 应标 `BLOCKED: AUTHORIZATION_REQUIRED`，代码未冒充 VERIFIED（风险为"未证明"而非"伪造"）。
- **5.3 百炼双重身份**：**符合**。`IsAlibabaOwnedBailianModel`（provider 优先、未知返回 false 防晋升，`pricing_kind_contract.go:284-313`）+ crosscheck 拒绝非自有模型官方价参考；无"来自百炼即官方价"写入路径。仅有 `Action="OFFICIAL_PRICE_AVAILABLE"` 标签易误导（后续仍被门禁拦截），属命名问题。

### §6 优特销售价 — 部分符合

- **6.1**：符合（H2）。
- **6.2**：四类枚举 + fail-closed 校验齐备、规则字段大部分存在（渠道/模型/分组/维度/优先级/生效间隔/自动更新策略/OverwriteManual/RuleVersion）——**但 `base_price_kind` 前端零引用（本次审计实测 grep `web/src` 0 命中），配置恒为空、一律走 legacy basis 映射、校验恒通过，"零行为变化"**（`channel_batch_pricing.go:1400-1403` 自述）。§6.2 目前是纸面契约。
- **基准缺失行为**：符合红线——PURCHASE_COST 未验证作基准直接拒绝（`sale_price_base_declaration.go:77-86`），未发现静默 fallback 到官方价×倍率。
- **6.3**：符合（H5），规则变更有版本 CAS + fingerprint + 审计（`uterroute_pricing_version.go:62-105`、`controller/channel_batch_pricing_config.go:150`）。
- **6.4**：**部分不符合**。存储为 Decimal `*Money`、批价内核 decimal（`applyBatchRuleDecimal`），逐维度 apply 存在；但 `BatchTierRule` 仅按 RangeName/TimeBand 覆盖、**无 per-dimension 倍率——基础规则单一 value 同时乘 Input/Output/Cache**（`channel_batch_pricing.go:687-746`），`tierMoney` 同一值复用到 ImageInput/ThinkingInput/Output/Cache 多维（:857-899），正是 §6.4 明令禁止的模式。边界仍经 float64 中转（`Ratio float64` 源数据入口）。

### §7 价格表达式与计费维度 — 大部分未达成

- **7.1**：已授权语义（首档、同档、按秒末档）在后端复刻且有注释确认（`pricing_comparison_engine.go:413-483,368-383`），前端镜像一致（`price.ts:697-732`）。但"前后端通过同一组语义测试"仅部分成立：共享 fixture 只覆盖表达式模拟器（`pkg/billingexpr/testdata/frontend_simulation.json`），**角标语义无跨端共享用例集**。
- **7.2**：`PricingTierSemantics` 含 7/8 字段，**`tier_selection_strategy` 不存在**；元数据非解析产物而是构造时硬编码 `Timezone:"UTC"`、比较后反填（`engine.go:181-184,253-261`）；"第一档"选取仍纯靠数组顺序（`engine.go:421,477-478`、前端 `price.ts:702`）——"数组顺序不能成为唯一语义依据"未落实（官方档匹配改为条件值归一是改进）。
- **7.3**：**不符合**。未重写解析器（合规），但比较引擎**另起正则解析路径**直接解析 BillingExpr（`engine.go:369,385,405-408`），与 billingexpr 解释器、前端独立解析器构成**三套解析路径**，与"统一解析结果结构"的第一阶段目标背道而驰，存在语义漂移风险。
- **7.4**：前端合规（`vi.setSystemTime`、固定时刻、跨日/月界边界测试）；**后端违反"必须使用明确时区和固定测试时间"**：`RunExpr` 无时钟注入（全包三处真实 `time.Now()`），测试只能断言析取分支（"want 7000 or 3500"）；`at` 参数仅 ±1 分钟内复用表达式路径否则 fail-closed；夏令时/缓存切换/系统时间异常无处理逻辑。
- **7.5**：**不符合**。比较引擎维度仅 6/16（input/output/cache_read/per_second/per_image/request，`engine.go:227-244`）；缺 cache_write、TTL、audio、长上下文、batch、priority/flex、区域、免费额度、最低消费、失败/重试扣费、多模态混合。`NOT_APPLICABLE` 机制在该端点内真实实现（`engine.go:55-57,199-201,268-272` + 测试），但仅限本端点，其余路径缺失值仍以空串/omitempty 省略。

### §8 统一价格比较引擎 — 后端达成，前端在阶段一

- **8.1**：**符合**。路由已注册且鉴权（`router/api-router.go:52`，本次审计实测确认）；参数 channel_id/model/group/dimension/at 齐备、at 强制 RFC3339；返回结构与文档一致（dimensions 逐维 official/utter/ratio/status 全 string、badge visible/ratio/basis、verification/freshness/pricing_version）；金额为 `decimal.StringFixed(6)` 十进制字符串，JSON 无 float。
- **8.2**：后端统一计算完成、H3 语义保持、逐维折扣详情进 API；**前端未消费**（discount-tag 仍本地算法）、逐维差异展示 UI 未落地。
- **8.3**：明确处于**阶段一（影子比对）**且实现真实（两侧 ratio 比对、mismatch console.warn、NOT_COMPARABLE 记 skipped 不算通过）。**缺口**：影子仅 DEV+localStorage 开关、限 30 模型、差异只进控制台**无持久化/上报**——"修复全部差异后再切换"缺证据链；阶段二未开始（接口失败仍显示旧角标，符合阶段一要求）。

### §9 状态与新鲜度 — 9.1 部分、9.2 未实现

- **9.1**：四状态唯一定义 + fail-closed 解析 + `CanPublish` 仅 VERIFIED（`price_verification_status.go:34-57`），各主要模块引用；"任务成功≠VERIFIED"落实。**缺口**：至少 5 处平行裸字符串状态常量未收敛（`bailian_provider.go:2393`、`upstream_reconciliation.go:54`、`service/price_consistency_guard.go:35`、`channel_cost_verification.go:32-35` 等）；**任务执行四态中 `BLOCKED`/`PARTIALLY_COMPLETED` 未实现**（`PARTIALLY_COMPLETED` 全仓代码 0 命中，已实测 grep 确认；WorkBuddy 在 AUDIT-FIX-THIRD 中以"领域不同"为由拒绝，属未经方案层裁决的自行豁免）。
- **9.2**：**未实现**。`CURRENT_VERIFIED`/`LAST_KNOWN_GOOD` 全仓代码 0 命中（实测确认，仅历史文档提及）；获取失败仅记 LastError，无"保留上一版+显式标 STALE+告警"链；无 STALE 自动升回 VERIFIED 路径（这点合规）。**请求级快照**：表结构完整（唯一索引幂等、结算状态机）但 `GetBillingPriceSnapshot` **生产代码零调用**——快照是计费时写下的审计凭证，不是结算回读的契约源；且 task 重试每次重新取价（`billing_snapshot.go:51-53` 注释自认），违背 §9.2 L780"预扣与结算遵循同一份价格契约"。

### §10 自动更新与原子发布 — 发布内核质量高，外围缺失

- **10.1**：四条链代码路径分立，但发布是**单条流水线内嵌 8 项 gate**（`uterroute_pricing_version.go:45`），非"版本+事件依赖"解耦的任务链。部分符合。
- **10.2**：**符合（本分区实现最好的部分）**。15 字段全有（fx_versions→单数 FXVersion、rollback_of→RolledBackFrom）；staging→8 项 required checks→CAS（无条件对比 durable 版本，:340-355）→**价格行+release+ACTIVE+binding+ExtraOptions 同事务原子切换**（:356-391）→提交后缓存失效→测试覆盖并发与回滚单调（`pricing_release_test.go:59-161`）。弱项：diff 仅 from/to 版本+fingerprint+模型名（非价格明细）；"通知消费者"仅进程内 map。
- **10.3**：渠道隔离真实（失败仅标本渠道）；**"用户明确要求同步的模型不得静默遗漏"的必需模型完备性 gate 未找到**；"仅 Input 有 Output 缺"停留在维度证据 fail-closed，未上升到 release gate。
- **10.4**：并发 CAS 双层有；**无同渠道任务互斥锁、无幂等任务 ID、无自动回滚、无独立告警**；人工冲突检测为 advisory 注释。回滚版本单调不覆盖新写入有测试。
- **10.5**：safe 七禁中"不覆盖人工规则""不扩大手动模型集"两条**未见显式守卫**，其余五条有 gate/测试对应（手动模型边界另见 H4 符合——该项以 H4 路径覆盖，规则保护确认缺失）。

### §11 缓存与版本 — 符合（两处保留）

8 维版本键全部定义并参与失效比较（`model/pricing_cache_invalidation.go:31-83`），7 类主动失效全部有真实调用点（official :1589 / quote :1591 / expression :1594 / purchase_cost :473 / mapping `channel.go:1282` / fx `exchange_rate.go:174` / release `uterroute_pricing_version.go:421`）+ 测试。**保留**：版本号是进程内 sync.Map 计数器，多实例/重启不共享、未参与缓存键组成；渠道定价缓存实为 30s（`channel_model_pricing.go:575`）与方案"20s TTL"表述不一致。

### §12 监测与独立验证 — 结构独立达成，输出不完整

- **12.2**：**符合（亮点）**。监测有独立 tokenizer/parser 求值器（`upstream_monitor_billing_independent.go:100-125`，未知语法/多 tier/负值一律 UNVERIFIED），静态守卫禁止监测调用共享引擎（`upstream_monitor_billing_test.go:304-314`），且"监测模块绝不写价格表"有源码扫描测试。保留：fixed/tier 换算刻意复刻共享语义（"独立实现同一契约"，方案允许共享数据结构，判可接受；契约本身错误会共同失真）。
- **12.4**：六态 verdict 齐全 fail-closed（`upstream_monitor_dimension_verdict.go:33-74`）+ 11 项附件字段结构齐备——**但填充不完整**：`DifferenceRatio` 从未赋值、非计费维度无预期/实际扣费与价格版本、Source 硬编码、BillRecord=requestID 复制、Expected/Actual 为文本摘要非价格数值、非计费维度状态硬编码 Unverified 导致运行路径 STALE/NEEDS_REVIEW 实际不可达。
- **12.3**：监测范围可选，且监测不改变渠道配置（写路径被守卫禁止）。符合。

### §13 页面与业务流程 — 大部分达成，四处缺口

- **13.1 创建渠道 14 步**：13 步可判定为已实现（含人工保护检查、发布前校验、版本保存的测试背书），步骤 8"来源与验证状态展示"部分实现（review_reasons 有，卡片级来源状态无）。
- **13.2 编辑渠道**：加载/保留人工配置/上游增删改对比/明确确认均有实现与测试；**"即将修改的价格字段级 diff 展示"未见独立实现**。
- **13.3 定价页**：模型名/厂商、官方价、维度、优特价及规则来源、角标已渲染；**卡片未渲染价格生效时间与官方价来源状态**（本次审计 grep 实测确认 components 目录 0 命中）；`price-with-official.tsx:112` 存在平台价兜底划线展示（来源标注依赖上游视图，有混淆风险）；**厂商/模型 Logo 缺失时仍显示首字母占位**（`model-card.tsx:254-262` 注释明示该设计），与 §13.3"不得使用首字母占位、须统一明确缺失状态"直接冲突——WorkBuddy 自己的 R4 审计已将其列为 O8b 待整改但未落实。
- **13.4 监测页**：十项中九项有渲染证据；"价格版本"字段未在 report-detail 检索到。模型级 PASS 掩盖维度失败已被后端禁止 + DimensionVerdicts 生产接线封死。

### §14 异常与安全测试矩阵 — 约 20/29 有实质性测试

| 场景 | 状态 |
|---|---|
| 官方价 0 / NaN/Inf 拒绝 | ✅ 有测试 |
| 官方价涨 100 倍强审+证据放行 | ❌ 无定向测试 |
| 上游价缺失保留上版 / 报价过期 STALE | ✅（STALE 运行路径见 §12 缺口） |
| 转售冒充 / 相似名拒合并 / 单位不一致拒比 / Token 当按秒 | ✅ 有测试 |
| 价接近不晋升 / 倍率推导标记 | ✅ |
| 倍率重复应用 | ⚠️ 契约断言（Repeatable:false）+ 单次应用测试，无专名注入测试 |
| 用户分组倍率误用于成本 | ✅ 跨层不兼容断言 |
| 汇率为 0 | ✅ |
| **汇率方向错误阻止发布 / 汇率重复换算 / 充值折扣重复应用** | ❌ 三项均无测试 |
| **仅 Input 更新不发不完整批次** | ❌ 无定向测试（发布 gate 本身未建模完备性） |
| 时间档边界 | ✅ 前端固定时钟 / ⚠️ 后端析取断言 |
| **夏令时切换** | ❌ 仅时区有效性测试，无 DST 边界 |
| 人工价被覆盖 / 手动模型集扩展 | ✅ |
| 并发发布 CAS / 发布中断无半发布 | ✅（同事务原子性有测试） |
| 监测同源错误被发现 | ✅ 注入测试实质性（`upstream_monitor_billing_test.go:196-235`） |
| 账单缺失 BLOCKED | ✅ |
| 夹具冒充真实账单 | ⚠️ 有 fail-closed 门禁，自动门禁覆盖不全 |
| 历史价过期 STALE | ✅ |
| 回滚保留新人工修改 | ⚠️ 有单调性测试，人工冲突为 advisory |

---

## 4. 验证门禁实测证据（本次审计真实执行）

| 命令 | 结果 |
|---|---|
| `git status --short` / `git diff --stat` | 153 files changed, +5,360 / −1,299；51 个新增未跟踪代码文件 |
| `go build ./...` | ✅ exit 0（无编译错误） |
| `go vet ./model/... ./service/... ./controller/...` | ✅ exit 0 |
| `go test -count=1 ./model/... ./service/... ./controller/...` | ✅ exit 0，无任何 FAIL 行 |
| `bunx vitest run`（pricing-comparison-shadow / condition-display-calendar / badge-filter-consistency / official-price-single-contract） | ✅ 4 files / 27 tests 全过 |
| grep 实测复核 | `CURRENT_VERIFIED`/`LAST_KNOWN_GOOD`/`PARTIALLY_COMPLETED` 代码 0 命中；`base_price_kind` 前端 0 引用；`ratio * 2` 残留确认（`generic_upstream_pricing.go:455`）；`/api/pricing/comparison` 路由确认（`api-router.go:52`）；定价卡片无生效时间/来源状态渲染 |

**未运行（不计入本次证据）**：前端全量测试、`lint:design:strict`、三数据库矩阵、E2E/visual、真实账户账单对账——因此凡依赖上述验证的 WorkBuddy 声明均维持 UNVERIFIED 判定。

---

## 5. §16.1 禁止虚报完成 — 诚信审计

- **未发现系统性虚报**：`FINAL-ACCEPTANCE-REPORT.md` 自报 "PARTIALLY_VERIFIED / NOT ACCEPTANCE_PASS"，明确"不以代码存在冒充验收"并列出未完成清单；PHASE-08 如实承认账单自动拉取 BLOCKED；状态用词符合 VERIFIED/PARTIALLY_VERIFIED/BLOCKED/FAILED 分级。
- **超出证据的边缘声明**：
  1. `EXECUTION-REPORT.md:25` "完成的 Phase 0-12"表述超前于同日 R3/R4 审计发现的多处"零生产接线"（七组件悬空、17/29 测试覆盖）——**phase 级"完成"措辞夸大**；
  2. 多项 "IMPLEMENTED_AND_VERIFIED" 仅凭单元测试，未达方案 §16 "真实数据验证"标准（其限制栏已自述，但汇总口径偏乐观）；
  3. 对 §9.1 任务态 BLOCKED/PARTIALLY_COMPLETED 以"领域不同"自行豁免不改（AUDIT-FIX-THIRD P2-4），属未经方案方裁决的范围裁剪。
- **无违反 H7 的行为**：未找到测试夹具冒充真实账户验证结果、修改测试结果或跳过失败用例的证据。

---

## 6. 分章节判定汇总

| 章节 | 判定 | 一句话结论 |
|---|---|---|
| §1.2 H1–H8 | 6 符合 / 2 部分 | H3、H6 半程，其余有真实守卫与测试 |
| §2 数据模型与写入主权 | 部分符合 | 契约与守卫真实，但全链路强制与全量扫描未达成 |
| §3 官方价治理 | 部分符合 | 优先级链/门控/冲突降级扎实；证据字段写入与维度覆盖有实质缺口 |
| §4 报价与成本 | 大体符合 | 三条对账真实实现；账单自动拉取 BLOCKED、倍率未拆分 |
| §5 专用适配 | 混合 | 5.3 符合；5.1 薄封装；5.2 float 残留+公式未真实验证 |
| §6 优特销售价 | 部分符合 | 红线（缺基准不切换）守住；base_price_kind 未生效、跨维度单倍率违反 6.4 |
| §7 表达式治理 | 大部分不符合 | 三套解析路径、后端无固定时钟、矩阵 6/16 |
| §8 比较引擎 | 后端符合 / 前端阶段一 | API 契约达标；UI 未消费、影子差异无持久化 |
| §9 状态与新鲜度 | 9.1 部分 / 9.2 不符合 | 三分状态未实现、快照未接入结算读路径、task 重试重取价 |
| §10 原子发布 | 部分符合 | CAS+同事务切换质量高；互斥/幂等/自动回滚/告警/完备性 gate 缺 |
| §11 缓存版本 | 符合（保留） | 8 维失效真实；版本号为进程内计数器 |
| §12 监测独立验证 | 部分符合 | 独立重算真实；逐维附件填充不全 |
| §13 页面流程 | 部分符合 | 14 步基本齐；卡片生效时间/来源状态/Logo 缺失态违规 |
| §14 测试矩阵 | 约 20/29 | ≥7 场景无定向测试（见上表加粗项） |
| §16.1 诚信 | 基本符合 | 自报状态诚实；Phase 完成度措辞夸大 |

---

## 7. 建议整改优先级（供决策参考，本次未做任何改动）

**P0（违反硬约束语义/红线）**
1. 分组倍率实际拆分接入计费路径（§4.3/H4-H5 依赖），或在方案层正式批准"标注层过渡"并定义收编时限；
2. `base_price_kind` 前端接线并强制声明，否则 §6.2 治理不生效；
3. §6.4 per-dimension 倍率：拆 `BatchTierRule.Value` 与 `tierMoney` 跨维度复用；
4. §9.2 三分状态 + 结算读快照（含 task 重试路径固定价格契约）；
5. 清除 `generic_upstream_pricing.go:455` 等 `model_ratio×2`→官方参考镜像路径。

**P1（方案明确要求未实现）**
6. PriceWriteGuard 覆盖官方字段写入与状态写路径；静态扫描扩至全部 model 包写入函数；
7. `OfficialPriceEvidence` 补齐 SourceURL/EffectiveFrom/RawValue 原始金额/ServiceTier 写入，补 cache5m/region 维度产出；
8. PriceConsistencyGuard 补生效时间与条件一致性两项校验；补 LongContext 转换器与 8 项元数据声明；
9. 统一表达式解析结果结构，收敛比较引擎的正则路径；后端 RunExpr 注入时钟 + 固定时区测试；
10. 监测逐维 DifferenceRatio/价格数值/价格版本填充，打通 STALE/NEEDS_REVIEW 运行路径；
11. §14 缺失场景补测（汇率方向、重复换算、充值折扣、夏令时、批次完备性、夹具门禁）。

**P2（完备性与一致性）**
12. 定价卡片生效时间/来源状态渲染、Logo 统一缺失态；
13. 影子比对差异持久化/上报，制定阶段二切换判据；
14. 状态字符串常量收敛到 `price_verification_status` 枚举；任务态 BLOCKED/PARTIALLY_COMPLETED 提交方案层裁决；
15. 发布互斥锁、幂等任务 ID、自动回滚、告警链；缓存版本号持久化（多实例共享）；30s/20s TTL 口径统一。

---

## 8. 审计状态声明

依据方案 §16.1 与仓库 AGENTS.md 状态词表，本次审计对 WorkBuddy 定价治理实现的最终独立判定为：

```text
PARTIALLY_VERIFIED
```

- 取得真实证据的部分：见 §4 命令矩阵与各章节 file:line 证据。
- BLOCKED: AUTHORIZATION_REQUIRED 的部分（非 WorkBuddy 过失，为外部凭据缺失）：真实账户余额/账单交叉验证、Uter.api 公式真实验证、自动账单拉取。
- 不满足"严格并完整实现文档全部功能"验收条件，主要缺口见 §0 P0 清单与 §7。

*审计人：Qoder 独立审计会话 · 2026-12-04*
