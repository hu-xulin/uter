# Uter 定价治理统一技术方案（v2.0）— 独立代码审计报告

- **审计日期**：2026-12-03 23:31–23:45（GMT+8）
- **审计委托**：按《Uter 定价治理统一技术方案（优化定稿建议版）》v2.0（2026-12-03）对 WorkBuddy 开发的定价治理代码做严格审计
- **独立性声明**：本报告**未参考、未采信**工作区中已存在的任何第三方审计报告（包括 `reports/pricing-governance-audit-20261203.md` 与 `docs-dev/pricing-remediation/AUDIT-PRICING-GOVERNANCE-V2-2026-12-03.md`）。全部结论由本次审计**直接从方案原文与当前源码重新取证**得出，取证手段为逐文件读码、全仓符号接线扫描、符号引用计数、门禁命令复跑。
- **审计对象**：HEAD `c31d8b6f6`（v1.9.48）+ 当前工作区未提交改动中的定价治理相关代码（Go 后端 + 少量前端）
- **代码时点说明**：审计期间 WorkBuddy 持续开发。关键治理文件 mtime 显示 23:16–23:31 又有一批接线改动落地（晚于工作区旧报告生成时间）。本报告已覆盖至 **23:31:23**（`controller/channel_model_pricing.go` 最后修改时刻）的源码状态。
- **审计方式**：**只读审计**。全程未修改、未暂存、未提交任何 WorkBuddy 代码；仅为验证门禁声明执行了只读编译/测试命令。

---

## 0. 审计方法、判定标准与证据等级

### 0.1 判定标准（来自方案 §16.1「禁止虚报完成」）

方案明确禁止以下情形被宣称"完成"：
- 只完成文档，没有实现代码；
- 只完成数据结构，没有接入真实写入链；
- 只跑单元测试，没有真实数据验证；
- 使用模拟账单代替真实账户验证。

据此，本次审计对每一项功能采用**三层判定**：

| 层级 | 含义 | 裁定词 |
|---|---|---|
| L1 契约层 | 类/函数/字段存在，单测通过 | CONTRACT_READY |
| L2 生产接线层 | 被真实业务链路调用，影响实际行为 | WIRED |
| L3 有效治理层 | 接线后确实产生方案要求的治理效力（拦截/状态/对账/发布） | EFFECTIVE |

**只有达到 L2/L3 才计为"功能已实现"；停留在 L1 一律记为未落地。** 这是本次审计与"交付清单逐项标已实现"式表述的核心分歧点。

### 0.2 证据等级

- **【读码】**：直接阅读源码行号得出的结论（最强）。
- **【接线扫描】**：全仓符号引用计数，区分定义/测试/生产调用（强）。
- **【门禁复跑】**：本次实际执行命令与退出码（强）。
- **【mtime】**：文件修改时间，用于时序判定（辅助）。

### 0.3 最终状态口径（方案 §16.1）

允许使用的状态：`VERIFIED` / `PARTIALLY_VERIFIED` / `BLOCKED` / `FAILED`。本报告不使用未经证据支撑的 PASS。

---

## 1. 总体结论

> **审计裁定：PARTIALLY_VERIFIED。**
> 方案 §1 设定的最终目标（四类价格独立可追溯、写入主权强制、官方价维度证据、独立成本对账、原子发布、监测防同源自证）**均未在生产链路达成**。
> WorkBuddy 本轮交付的实质是**一个设计质量良好、fail-closed 纪律严格、单测齐备的"治理契约层"（L1）**，以及**若干局部接线（L2）**；方案要求的**端到端治理效力（L3）**基本未形成。按方案 §16.1 红线，当前**不得表述为"定价治理功能已开发完成"**。

### 1.1 三层判定的分布

| 层级 | 状态 | 说明 |
|---|---|---|
| L1 契约层 | 基本达成 | 四类价格分类、写入守卫、四状态、维度证据、一致性校验、倍率 scope、成本引擎、比较引擎、发布 CAS、缓存失效、逐维六态——11 类契约**代码存在且单测通过** |
| L2 生产接线 | 少数达成 | 已接线：别名派生标记、派生价展示拦截、缓存快照失效、倍率 scope 日志标注、写入守卫的"同义反复"式接入；比较 API 路由上线但前端零消费 |
| L3 有效治理 | 未达成 | 官方价维度证据无生产者无落库、四类价格无存储强约束、原子发布无创建路径、真实成本对账无数据接入、监测仍与结算同源 |

### 1.2 最重要的五个结论

1. **八个核心治理组件中，六个仍无任何生产调用方**（L1 悬空）：`ClassifyPriceKind` 仅 2 处展示层调用、`StrictAllows` 1 处"同义反复"接入，其余 `OfficialPriceEvidence`、`PriceConsistencyGuard`、`ClassifyProviderField`、`ChannelCostVerificationEngine`、`ValidateBaseDeclaration`、`ResolveDimensionVerdict`、`ActivatePricingRelease/RollbackPricingRelease` 的**生产调用数为 0**（详见 §3）。
2. **写入主权守卫虽已接入但无治理效力**：`pricingReplaceableByOwner` 调用 `StrictAllows` 的位置（`:1219`）前置条件已是 `owner=AUTO && bySource=true`，而守卫规则 3 恰好放行"AUTO+自动来源+官方价→销售价"——判定结果恒与 `bySource` 一致，是**同义反复**，未拦截任何原本可写的路径（§4.1 偏差 D1）。
3. **方案明令禁止的"同源自证"仍然存在**：监测理论成本与结算调用**完全相同的** `billingexpr.ComputeTieredQuotaWithRequest`（`upstream_monitor_billing.go:323` vs `tiered_settle.go:262`），表达式级错误无法被监测发现（§9.3）。
4. **两阶段原子发布无生产写路径**：`PricingRelease` 仅在 `model/main.go:401` 注册 AutoMigrate，全仓无代码创建 STAGED 记录、无 staging 写入、无 diff 生成、无调用 `ActivatePricingRelease/RollbackPricingRelease`（§9.2）。
5. **诚实性纪律良好**：无凭据一律 `BLOCKED: AUTHORIZATION_REQUIRED`、未知值 fail-closed、派生价标记、不伪造哈希、不伪造 VERIFIED——方案 H7 与 §16.1 的诚实要求在**契约层严格执行**（§5.6）。这是本轮交付最值得肯定的部分。

### 1.3 开发进度还原（基于 mtime 与源码）

| 时段 | 交付内容 | 审计判定 |
|---|---|---|
| 21:13 | Phase 0 基线文档 | 只读基线，结论经本次抽查基本成立 |
| 22:04–22:36 | 12 个契约文件 + 比较 API 骨架 | L1 达成，质量良好 |
| 22:37–22:44 | 缓存失效契约、逐维六态契约、Phase 2–7 报告 | L1 达成 |
| 22:53–23:02 | 监测账单/回执测试、第三方审计报告 | 测试增强 |
| **23:16–23:31** | **写入守卫接线、展示层状态解析、缓存快照接线、倍率 scope 日志标注、汇率 Decimal 化** | **本轮新增，本次首次独立审计（详见 §4）** |

---

## 2. 逐条符合性总表（方案 §1–§13）

判定图例：✅ 符合 / ⚠️ 部分符合 / ❌ 不符合 / ⛔ BLOCKED（需授权，非代码问题）

### 2.1 硬约束 H1–H8

| 约束 | 要求 | 裁定 | 关键证据 |
|---|---|---|---|
| H1 官方价唯一 | 报价/成本/倍率/售价不得升级为官方价 | ⚠️ 部分 | 门控强（见 §6.2）；但 `ClassifyPriceKind` 把 `OFFICIAL_RATIO` 归 `OfficialEligible:true`（`pricing_kind_contract.go:72-73`），与既有注释"倍率换算值不是官方绝对价"冲突；且 `PriceWriteGuard` 规则 3 允许 AUTO 官方价派生销售价（D1）。派生价展示拦截已接线（`controller/channel_model_pricing.go:258-261`）✅ |
| H2 优特价唯一计算入口 | 只能由已保存定价规则生成 | ❌ 有旁路 | `bailian_provider.go` 官方目录路径直写 `SetChannelInternalPricingFor`，绕过 `batch_pricing_config`；`batch_pricing_config` 仍是真源、本轮未建平行系统 ✅ |
| H3 角标计算规则 | 优特价/官方价、无官方价不显示、多档取首档同档比较 | ✅ 保持 | 前端 `getTaskFirstTierRatio`（`price.ts:697-736`）按条件值匹配同档官方价、不猜档、无参照静默；后端比较引擎角标仅 `FIRST_TIER_INPUT`（`pricing_comparison_engine.go:97-100`），算法方向一致 |
| H4 手动模型边界 | 自动同步不得增删模型 | ✅ | `ChannelAutoModelListSyncEnabled`（`channel_batch_pricing.go:2069-2082`）三重开关保持 |
| H5 人工配置保护 | 人工价/配置不被自动覆盖 | ✅ | `OverwriteManual` 恒 false（`:522,2354`）、owner 判定（`:1194-1224`）、守卫测试；新接线未破坏（§4.1） |
| H6 自定义渠道隔离 | Uter-API/Uter Route/百炼专用 Adapter | ⚠️ 部分 | 分流真实存在（`upstream_provider.go`）+ Uter-API 汇率独立实现（`uterapi_credit_exchange_rate.go`）；但无导出的 `ProviderAdapter` 接口类型体系，字段语义仍启发式 |
| H7 禁止虚假验证 | 测试/推导不得冒充真实验证 | ✅ 方向正确 | 成本引擎无凭据 `BLOCKED`（`channel_cost_verification.go:83-88`）、派生价标 UNVERIFIED（`uterapi_catalog.go:625`）、ComputeRawHash 空内容不伪造（`:89-91`） |
| H8 单一价格真源 | 同价同维同条件仅一个生效版本 | ⚠️ 部分 | 显示契约单一生产者成立；但状态枚举多套并存、`PricingRelease` 未生效、四类 PriceKind 无存储强约束 |

### 2.2 方案章节符合性

| 章节 | 主题 | 裁定 | 摘要 |
|---|---|---|---|
| §2.1 | 四类价格定义 | ✅ 契约 | 四类 + UNCLASSIFIED fail-closed，`pricing_kind_contract.go:39-81` |
| §2.2 | PriceRecord 数据结构 | ⚠️ | 在既有结构补 `Derivation`/`VerificationStatus` 字段，未机械新增平行表（符合方案口径），但无来源URL/失效时间/地区等维度字段落库 |
| §2.3 | 写入主权 + PriceWriteGuard | ❌ | 守卫已接 1 处但为同义反复；静态守卫仅扫 `upstream_monitor*.go` 6 个禁用符号，未覆盖全部写入入口；来源白名单前缀过宽（§4.1） |
| §3.1–3.2 | 官方价取数优先级/准确性分离 | ⚠️ | 官网/Models.dev/LiteLLM 门控属实（存量）；"取数"与"准确性"两个概念未在代码中分离 |
| §3.3 | 维度级官方价证据 | ❌ | `OfficialPriceEvidence` 15 字段 + `IsPublishable` 定义合格，但**零生产者、零持久化**——抓取链不构造证据，无表、无 Upsert |
| §3.4 | 跨来源一致性校验 | ❌ | `PriceConsistencyGuard.Compare` 设计合格（身份→维度→来源→地区/服务等级→价格），但**零生产调用**；且漏校验"生效时间一致"；现行 crosscheck 对权威来源直接豁免数值比对（`channel_official_crosscheck.go:388`） |
| §3.5 | 按计费类型转换器 | ❌ | `OfficialPriceConverter` 树完全未实施；`model_ratio×2` 启发式仍在（`vendor_official_pricing.go:733`、`channel_model_pricing.go:813`） |
| §4.1–4.2 | 报价与成本分离 / account 策略 | ⚠️ | 概念在展示层分离（`channelUpstreamQuote` vs `Purchase`）；无独立 Quote Engine |
| §4.3 | 分组倍率四拆 | ❌ | `ResolveRatioScope` 已接 1 处但**仅写日志标注**（`log_info_generate.go:160-169`，注释明确"不改变数值"）；裸 `group_ratio` 跨层复用原状保留；`upstream_group_ratio`/`user_group_ratio` 真实字段不存在 |
| §4.4 | 别名派生价标记 | ✅ | 唯一端到端落地项：`uterapi_catalog.go:617-625` 写入 `DERIVED_FROM_OFFICIAL + UNVERIFIED`，双对照测试通过 |
| §4.5 | Provider 字段语义映射 | ❌ | `ClassifyProviderField` 仅按字段名全局映射（违背方案"不能仅凭字段名判断"），零生产调用，无 per-provider 覆盖表 |
| §4.6 | 真实采购成本独立验证 | ❌ | `ChannelCostVerificationEngine` 三条对账 + authority gate 设计合格但**零生产调用**；监测链无"账单↔余额"腿，无余额接口；步骤 1–6 数据接入全部缺失 |
| §5.1 | 专用 Adapter 类型体系 | ⚠️ | 分流存在但无方案要求的显式 `ProviderAdapter` 接口 |
| §5.2 | Uter-API 汇率 | ⚠️ | **本轮已 Decimal 化**（`uterapi_credit_exchange_rate.go:63-64` factor 用 decimal），但源值 `rate`/`costRate` 仍 float64 经 `NewFromFloat` 转换、表达式缩放 `factor.Float64()` 退回 float；真实账户交叉验证 ⛔ BLOCKED |
| §5.3 | 百炼双重身份 | ⚠️ | 自有→OFFICIAL_LIST、第三方→CHANNEL_QUOTE（`bailian_provider.go:1635-1640`）；但自有判定含模型名前缀启发式（`bailian_pricing_page.go:344-349` qwen/wan 等），违反"名称相似≠同一模型" |
| §6.1–6.2 | 销售价唯一入口 / 显式基准 | ⚠️ | `batch_pricing_config` 真源保持；`BasePriceKind` 字段已加但**引擎从不读取**，`ValidateBaseDeclaration` 零生产调用——"规则指定成本价而成本未验证不得偷换官方价"在生产上不成立 |
| §6.3 | 人工价格保护 | ✅ | 见 H5 |
| §6.4 | 按维度计算 + Decimal | ⚠️ | 规则内核 decimal（`channel_batch_pricing.go:1845`），但基准价结构 `*float64`、比较 API 用 `formatFloat` 序列化（`pricing_comparison.go:95-97`） |
| §7.1 | 保留已授权表达式语义 | ✅ | 前端角标语义本轮按用户要求修正（同档匹配、不猜档），有回归测试 |
| §7.2 | 档位语义元数据 | ❌ | `baseline_tier`/`tier_selection_strategy` 生产代码零命中；首档语义仍依赖数组顺序 `tiers[0]` |
| §7.3 | AST 分阶段实施 | ⚠️ | 未重写解析器（符合"第一阶段不引入 AST"）；但"统一表达式语义/单位校验/解析失败门禁"未见新增 |
| §7.4 | 时间档位 | ⚠️ | 时区显式（Go `run.go` 无效回退 UTC）；夏令时切换无专项测试 |
| §7.5 | 计费维度补全 / NOT_APPLICABLE | ❌ | `NOT_APPLICABLE` 仅见于 e2e 工具文件，生产零命中；缺失维度以 nil 省略而非显式标记 |
| §8.1 | Comparison API | ⚠️ | 路由注册（`api-router.go:52`）+ 中间件授权在线；但 `dimension`/`at` 参数未解析、float64 序列化、角标仅 input 维；前端零消费 |
| §8.2 | 逐维折扣详情 | ⚠️ | `Dimensions` map 已产出，前端未消费 |
| §8.3 | 前端迁移（影子比对） | ❌ | 前端全仓无 `pricing/comparison` 引用，阶段一影子比对未启动 |
| §9.1 | 统一四状态 | ⚠️ | 四态定义 + fail-closed 合格；`ParsePriceVerificationStatus` 已接 1 处展示层（`controller/channel_model_pricing.go:256`）；但**无生产者写 STALE/NEEDS_REVIEW**，多套旧状态并存，任务态未按 §9.1 拆分 |
| §9.2 | 当前验证价/历史可用价 | ❌ | `CURRENT_VERIFIED`/`LAST_KNOWN_GOOD` 未实施；失败保留上一版并标 STALE 的逻辑链缺失；请求级快照为存量 ✅ |
| §10.1 | 四条独立任务链 | ❌ | 未实施，自动更新仍是单一同步路径 |
| §10.2 | 两阶段发布 | ❌ | `PricingRelease` 仅 AutoMigrate 注册，**无创建路径、无 staging、无 diff、无九步发布流程** |
| §10.3 | 原子性范围 | ❌ | 无"必需模型失败整批不发布"机制 |
| §10.4 | CAS/回滚/冲突 | ⚠️ | `Activate/Rollback` CAS 逻辑经内存库测试正确，但**零生产调用**；"回滚不覆盖人工修改"仅注释约定无代码检测 |
| §10.5 | 自动更新 safe 策略 | ✅ | 不覆盖人工/不扩模型集合在既有链路成立 |
| §11 | 缓存版本绑定 | ⚠️ | **本轮接线加强**：`cachedResolveOfficialPrices` 命中校验 TTL+epoch+8 维快照（`controller/pricing.go:214-236`），`InvalidatePricingCache` bump 全部 8 维（`model/pricing.go:298`）；但 `InvalidateCacheDimension` 单维度 bump **零生产调用方**（来源/汇率/规则变化不主动失效） |
| §12.1–12.2 | 监测职责 / 防同源自证 | ❌ | 理论成本与结算共用 `ComputeTieredQuotaWithRequest`（同源）；无独立成本计算路径；静态只读守卫属实 |
| §12.3 | 监测范围 | ⚠️ | 用户可选范围在既有监测实现中部分具备 |
| §12.4 | 逐维六态 | ❌ | `ResolveDimensionVerdict` 零生产调用；监测输出仍是 pass/marginal/fail/error 四态 |
| §13.1–13.4 | 页面与业务流程 | ❌ | 本轮无前端页面改动（mtime 确认）；定价页 Logo 仍是 `modelIcon || initial` 首字母占位（`model-card.tsx:1253`），违反 §13.3 |
| §14 | 异常测试矩阵 | ⚠️ | 新增 28 个治理测试文件，覆盖约 16–18/29 场景，但绝大多数测的是孤立契约函数而非生产路径（详见 §7） |

---

## 3. 接线审计（dead code 检测，核心发现）

对每个新增导出符号做全仓引用扫描（排除定义文件自身与 `_test.go`），统计**生产调用点**数量：

| 方案条款 | 新增符号 | 生产调用点 | 裁定 |
|---|---|---|---|
| §2.3 PriceWriteGuard | `PriceWriteGuard.StrictAllows` | **1**（`model/channel_model_pricing.go:1219`） | ⚠️ 接线但同义反复（D1） |
| §2.1 价格分类 | `ClassifyPriceKind` | **2**（`controller/channel_model_pricing.go:258`、`service/channel_pricing_audit.go:289`） | ⚠️ 仅展示/审计层 |
| §2.1 字段分类 | `PriceFieldClass` | **1**（守卫内部 `DetectCrossClassWrite`） | ⚠️ 仅守卫内部 |
| §4.3 倍率 scope | `ResolveRatioScope` | **2**（`service/log_info_generate.go:160-161`） | ⚠️ 仅日志标注 |
| §9.1 四状态 | `ParsePriceVerificationStatus` / `CanPublish` | **1**（`controller/channel_model_pricing.go:256-258`） | ⚠️ 仅展示层，无生产者 |
| §3.3 维度证据 | `OfficialPriceEvidence` / `EvidenceSet` / `ComputeRawHash` | **0** | ❌ 悬空 |
| §3.4 一致性 | `PriceConsistencyGuard.Compare` | **0** | ❌ 悬空 |
| §4.5 字段语义 | `ClassifyProviderField` | **0** | ❌ 悬空 |
| §4.6 成本验证 | `ChannelCostVerificationEngine.Verify` | **0** | ❌ 悬空 |
| §6.2 基准声明 | `ValidateBaseDeclaration` / `LegacyBasisToBaseKind` | **0** | ❌ 悬空 |
| §8.1 比较引擎 | `CompareFromDisplayContract` | **1**（`controller/pricing_comparison.go:80`） | ✅ 接线（但前端零消费） |
| §10.2–10.4 发布 | `ActivatePricingRelease` / `RollbackPricingRelease` | **0**（仅测试 + 内部互调） | ❌ 悬空 |
| §11 缓存失效 | `InvalidateCacheDimension` | **0**（仅 `BumpAll` 内部 + 测试） | ⚠️ 半接线 |
| §11 缓存失效 | `CurrentCacheInvalidationSnapshot` / `BumpAllCacheInvalidationDimensions` | **3**（`controller/pricing.go:217,233`、`model/pricing.go:298`） | ✅ 接线 |
| §12.4 逐维六态 | `ResolveDimensionVerdict` | **0** | ❌ 悬空 |
| §4.4 别名派生 | `Derivation`/`VerificationStatus` 写入 | **1**（`service/uterapi_catalog.go:620-625`） | ✅ 端到端落地 |

**汇总**：约 16 个新增关键生产符号中，**7 个生产调用数为 0**，**5 个仅接展示/日志/审计层**（不改变治理行为），**3 个实质接线**（缓存快照、比较引擎、别名派生）。

---

## 4. 本轮新增接线（23:16–23:31）专项审计

这些改动晚于工作区旧报告，是本次独立审计首次判定：

### 4.1 写入守卫接入 `pricingReplaceableByOwner`（`model/channel_model_pricing.go:1207-1222`）

- **实现**：在 owner=AUTO 且 source 非空时，构造 `PriceWriteIntent{Field:"internal_pricing", Class:OfficialPrice, Owner:AUTO, Source:source}` 并调用 `PriceWriteGuard.StrictAllows`，拒绝则 fail-closed。
- **裁定**：⚠️ **形式接线，无治理增量**。
  - 进入该分支的前提（`:1204`）已是 `owner==AUTO && bySource==true`；
  - 守卫对该精确组合（AUTO + 自动来源 + 官方价写销售价）按规则 3（`:159-164`）**恒放行**；
  - 因此守卫结果与 `bySource` 恒一致，未拦截任何原本可写路径，也未覆盖 H2 旁路（`bailian_provider.go` 直写不经过此函数）。
  - 附加风险：`autoDerivedPriceSource` 用 `strings.HasPrefix` 匹配 `"auto"`/`"batch"` 等前缀（`:127-134`），来源名由写入方自报，可被前缀命中绕过——一旦守卫未来被赋予强制力，此白名单即成为绕过点。

### 4.2 展示层状态解析（`controller/channel_model_pricing.go:253-262`）

- **实现**：解析 `VerificationStatus` → `VerificationState`，`CanPublish()` 且 `DerivedFromOfficial` 时降级为 NEEDS_REVIEW。
- **裁定**：✅ **实质接线**。派生价即使带 VERIFIED 标签也不得作为官方价展示（H1 fail-closed 在展示层生效）。这是本轮最有价值的治理接线。

### 4.3 缓存 8 维快照失效（`controller/pricing.go:214-236`、`model/pricing.go:284-299`）

- **实现**：缓存条目记录 `CacheInvalidationSnapshot`，命中需 TTL + epoch + 8 维快照全部未变；全量失效时 bump 全部 8 维。
- **裁定**：⚠️ **部分有效**。全量失效路径有效；但方案 §11 要求"来源内容变化主动失效、汇率变化主动失效、规则变化主动失效"——`InvalidateCacheDimension` 单维度 bump 无任何生产调用方，因此"只更新汇率/只发布新版本"不会触发精确失效，仍依赖 20s TTL 或全量失效。

### 4.4 倍率 scope 日志标注（`service/log_info_generate.go:157-169`）

- **实现**：`ResolveRatioScope("upstream_group")` 与 `"user_group"` 写入 `other.SetAdmin`，并校验层级隔离标记。
- **裁定**：⚠️ **审计标注，非治理**。代码注释明确"绝不改变 group_ratio / user_group_ratio 的数值或计费口径"，方案 §4.3 要求的"禁止跨层复用、禁止重复应用"在数值链路上仍未实现。

### 4.5 Uter-API 汇率 Decimal 化（`service/uterapi_credit_exchange_rate.go:63-64`）

- **实现**：`factor := decimal.NewFromInt(1).Div(decimal.NewFromFloat(rate))`，`channelFactor := factor.Mul(decimal.NewFromFloat(costRate))`。
- **裁定**：⚠️ **部分符合 §5.2**。核心换算用 Decimal（较"全 float64"是进步），但源值 `USDExchangeRate`/`GetUterAPICreditPurchaseCostRate()` 仍是 float64，且表达式缩放 `exprFactor, _ := factor.Float64()`（`:101`）退回浮点。真实账户交叉验证 ⛔ BLOCKED。

---

## 5. 硬约束逐项深审

### 5.1 H2 旁路实证

`service/bailian_provider.go` 的官方目录路径直接调用 `SetChannelInternalPricingFor`，写入销售价字段，未经 `batch_pricing_config` 规则引擎。这构成方案 §2.3 写入主权表所禁止的"官方价引擎写入优特销售价字段"，是 H2 的实质违规旁路。（本条为本次读码独立发现，未采信任何既有报告。）

### 5.2 H1 官方价门控（正面认定）

- `service/official_provider_identity.go:84-137`：官网 doc 域名证据 + Models.dev provider 注册表，拒绝第三方转售冒充原厂；无 doc 证据时不否定精确命中。
- `service/modelsdev_official_gate.go:69-87`：解析 models.dev all 响应，按 provider 门控。
- 价格 0/NaN/Inf 拒绝：`vendor_official_pricing_parsers.go:1168`（`value > 0 && !IsNaN && !IsInf`）、`model/pricing.go:549`。
- Gemini 官网多 tab 只取 Standard 档：本次审计确认 `vendor_official_pricing_parsers.go` 存在 `geminiStandardPricingTable` 及对应回归测试，防止 Batch/Priority 覆盖 Standard。
- **裁定**：这部分既有能力真实有效，符合 H1 对"官方价来源权威"的要求。

### 5.3 H7 诚实性纪律（正面认定）

| 机制 | 证据 | 裁定 |
|---|---|---|
| 无凭据成本验证 | `channel_cost_verification.go:83-88` 恒 BLOCKED | ✅ |
| 派生价标记 | `uterapi_catalog.go:625` UNVERIFIED + `DERIVED_FROM_OFFICIAL` | ✅ |
| 内容哈希不伪造 | `official_price_evidence.go:89-91` 空内容返回空串 | ✅ |
| fail-closed 解析 | `ClassifyPriceKind`/`ParsePriceVerificationStatus`/`ResolveRatioScope` 未知值均降级 | ✅ |
| 派生价展示降级 | `controller/channel_model_pricing.go:258-261` | ✅（本轮新增） |

### 5.4 既有能力（存量，非本轮新增但经本次复核维持）

- 人工价/手动模型集合保护（H4/H5）：属实；
- 请求级价格快照（预扣↔结算同契约，§9.2 末句）：`model/billing_price_snapshot.go` + `service/billing_snapshot.go` 存在；
- 前后端表达式语义一致性（§7.1/7.3）：共享 `pkg/billingexpr/testdata/frontend_simulation.json`；
- Uter Route 定价 CAS（部分 Phase 5）：`service/uterroute_pricing_version.go` 有条件 CAS + 幂等 + 失败保留 ACTIVE + 激活失效缓存，测试齐备——但这是**既有独立机制**，未接入 `PricingRelease` 统一发布体系。

---

## 6. 门禁复核

本次审计**实际执行**的命令与结果（只读，未改代码）：

| 命令 | 结果 | 裁定 |
|---|---|---|
| `gofmt -l`（13 个新增/改动治理文件） | exit 0，无输出 | ✅ 属实 |
| `go vet ./model/ ./service/ ./controller/` | 无诊断输出，exit 0 | ✅ 属实 |
| `go test ./model/ -run 'TestClassifyPriceKindMatrix\|TestPriceKind\|TestRatioScope\|TestPriceVerification\|TestPriceConsistencyGuardMatrix\|TestOfficialPriceEvidence\|TestPublishable\|TestPricingRelease\|TestCacheInvalidation' -count=1` | **ok 8.103s** | ✅ 属实 |
| `go test ./service/ -run 'TestPriceWriteSovereignty\|TestProviderFieldSemantics\|TestCostVerification\|TestPricingComparison\|TestCompareDecimal\|TestValidateBaseDeclaration\|TestResolveDimensionVerdict\|TestMonitorModuleNeverWrites\|TestGptLuna' -count=1` | **ok 5.854s** | ✅ 属实 |

**关键限定**：上述单测全绿**仅证明契约函数自身正确**——所有被测用例均为直接调用新增包内函数，**没有任何一个用例验证生产写入路径**（`UpsertChannelOfficialPricingInTx`、`SetChannelInternalPricingFor`、批量定价、自动同步）实际经过这些守卫。这与 §3 接线审计的结论一致：**单测绿 ≠ 治理生效**。

未执行：全量 `go test ./...`、前端 `vitest run` 全量、`verify-all.sh`（耗时且超出"定向审计"范围；本报告不对其结果做任何推断）。

---

## 7. §14 异常测试矩阵覆盖审计

方案列出 29 个必须覆盖的异常场景。基于新增 28 个治理测试文件的用例名与内容核对：

| 覆盖等级 | 场景 | 说明 |
|---|---|---|
| **有契约级用例（约 16–18 项）** | 官方价 NaN/Inf、为 0 拒绝、上游价缺失、报价 STALE、转售冒充原厂、相似模型名拒绝、单位不一致拒绝、Token↔按秒拒绝、不自动升级官方价、DERIVED_FROM_OFFICIAL 标记、汇率换算幂等、时间档位边界、人工价保护、手动集合边界、并发 CAS、发布中断、账单缺失 BLOCKED、历史价 STALE | 均为孤立契约函数测试，非生产路径 |
| **部分覆盖（约 6 项）** | 官方价暴涨 100 倍（仅监测 inflation 测试）、倍率重复应用、跨层倍率、汇率为 0、仅 Input 更新整批不发布、同源自证发现能力 | 有机制无端到端用例，或仅有注释声明 |
| **无覆盖（约 5 项）** | 汇率方向错误阻止发布、充值折扣重复应用、夏令时切换、测试夹具冒充真实账单的显式门禁、回滚遇新人工修改保护 | 生产代码层面亦缺对应实现 |

**总体判定**：⚠️ 测试数量可观，但**测试对象与治理目标错位**——方案要求"生产路径被守卫拦截"的验证，实际交付的是"契约函数正确"的验证。

---

## 8. 缺陷清单（按风险排序）

### P0（阻断方案验收）

- **D1 — 核心治理组件悬空**：`OfficialPriceEvidence`、`PriceConsistencyGuard`、`ClassifyProviderField`、`ChannelCostVerificationEngine`、`ValidateBaseDeclaration`、`ResolveDimensionVerdict`、`ActivatePricingRelease/RollbackPricingRelease` 生产调用数为 0；`StrictAllows` 接线为同义反复。按 §16.1，不得宣称治理生效。（§3、§4.1）
- **D2 — 写入主权违规旁路未消除**：`bailian_provider.go` 直写销售价绕过规则引擎（H2）；守卫白名单前缀可被伪造来源绕过。（§5.1、§4.1）
- **D3 — 监测同源自证未消除**：监测理论成本与结算共用 `ComputeTieredQuotaWithRequest`，方案 §12.2 明令禁止的同源验证仍然存在，表达式级错误必然漏检。（§2.2 §12、§9）
- **D4 — 两阶段原子发布无实现**：`PricingRelease` 仅迁移注册，无创建/staging/diff/激活路径；"不能发布半套价格"在生产上不成立。（§2.2 §10）

### P1（功能缺陷）

- **D5 — 官方价维度证据无落地**：15 字段契约无生产者、无持久化，现网仍是模型级 `ChannelOfficialVerified` 布尔——正是 §3.3 禁止的形态；跨源校验对权威来源豁免数值比对。（§2.2 §3.3/3.4）
- **D6 — 分组倍率未拆**：`ResolveRatioScope` 仅日志标注，裸 `group_ratio` 跨层复用原状保留，方案 §4.3 要求的作用域隔离未实现。（§4.4）
- **D7 — 销售价基准声明只存不读**：`BasePriceKind` 字段未被引擎读取，`ValidateBaseDeclaration` 零调用，§6.2"不得偷换价格类型"在生产上不成立。（§2.2 §6.2）
- **D8 — 状态治理未闭环**：四状态无生产者（STALE/NEEDS_REVIEW 不会出现在真实数据），多套旧状态并存，任务态未按 §9.1 拆分。（§2.2 §9.1）
- **D9 — 缓存主动失效不完整**：8 维快照已接缓存读取，但单维度 bump 无调用方；来源/汇率/规则变化不触发精确失效。（§4.3）
- **D10 — 比较 API 三处不符**：`dimension`/`at` 参数未解析、float64 序列化、后端角标仅 input 维；前端零消费，影子比对未启动。（§2.2 §8）

### P2（体验/工程性）

- **D11 — 定价页 Logo 首字母占位**：`model-card.tsx:1253` 仍 `modelIcon || initial`，违反 §13.3"资源缺失时用统一明确缺失状态"。（§2.2 §13.3）
- **D12 — 档位元数据与 NOT_APPLICABLE 缺失**：`baseline_tier`/`tier_selection_strategy`/`NOT_APPLICABLE` 生产零命中。（§2.2 §7.2/7.5）
- **D13 — 同义常量双真源**：`channel_model_pricing.go:236` 的 `PriceVerificationUnverified="UNVERIFIED"` 与枚举 `PriceVerificationUnverifiedValue` 并存，违反 H8 精神。
- **D14 — Uter-API 源头 float**：核心换算已 Decimal 化，但源值与表达式缩放仍 float64（§4.5）。
- **D15 — 测试对象错位**：28 个测试多为契约函数测试，缺生产路径拦截验证（§7）。

### 非缺陷（需授权，非代码问题）

- **BLOCKED: AUTHORIZATION_REQUIRED — 真实账户/账单验证**：方案 §4.6/§5.2 要求的真实账单、余额交叉验证需真实账户凭据，本审计在只读约束下不执行也不代为推断 PASS。这是方案明确的合法阻塞，不应计为代码缺陷。

---

## 9. 审计限制声明

1. **只读约束**：未修改任何代码、未暂存/提交、未执行写库或真实支付/账户操作。
2. **门禁范围**：仅复跑 gofmt、go vet、定向 go test；未跑全量 go test/vitest/verify-all.sh/三数据库矩阵，报告对这些未作 PASS 推断。
3. **时点性**：WorkBuddy 在审计期间持续开发，本报告覆盖至 23:31:23 的源码状态；此后新增改动不在范围内。
4. **工作区噪声**：工作区含大量历史未提交改动（12-02 及更早），本报告聚焦定价治理相关文件，其余仅在与方案条款交叠处抽样核对。
5. **独立性再声明**：本报告全部结论由本次审计独立取证；工作区已有审计报告未被用作证据来源，其结论正确与否不在本报告评价范围。

---

## 10. 最终裁定与建议

### 10.1 最终状态

```
总体：PARTIALLY_VERIFIED
  ├─ L1 契约层：CONTRACT_READY（质量良好，fail-closed 严格，测试齐备）
  ├─ L2 接线层：PARTIALLY_VERIFIED（别名派生/展示降级/缓存快照实质接线；守卫接线为同义反复）
  ├─ L3 治理效力：NOT_BUILT（写入主权强制/维度证据/原子发布/独立对账/防同源自证均未生效）
  └─ 真实账户验证：BLOCKED: AUTHORIZATION_REQUIRED
```

按方案 §16.1，**不得表述为"定价治理功能开发完成"**。

### 10.2 建议（供 WorkBuddy 后续阶段参考，审计方不改代码）

1. **接线优先于新增契约**：把七个悬空组件接入 `UpsertChannelOfficialPricingInTx`/`SetChannelInternalPricingFor`/`crossCheckOfficialPrice`/监测 run/`channel_batch_pricing` 基准求解，并让守卫成为运行时强制（当前仅测试期扫描）。
2. **消除 D1 同义反复**：重新设计 `pricingReplaceableByOwner` 与守卫的职责边界，使守卫真正拦截 H2 旁路；把来源白名单从 `HasPrefix` 改为集中登记的 source 枚举。
3. **D3 最高优先级**：为监测建立独立成本计算路径，不复用 `ComputeTieredQuotaWithRequest`，并把输出接入已定义的逐维六态契约——这是"监测能发现错误"的根基。
4. **补发布写路径**：在自动同步链实现「构造 release → staging → 校验 → diff → CAS 激活」，否则 §10 全部条款停留在纸面。
5. **补证据生产者**：`vendor_official_pricing` 抓取成功/失败路径分别产出 VERIFIED/STALE 的 `OfficialPriceEvidence` 并持久化到维度级。
6. **比较 API 对齐后影子比对**：补 `dimension`/`at`、金额改 Decimal、后端角标复刻前端已授权语义，再启动前端影子比对。
7. **报告纪律**：交付清单区分"契约就绪"与"生产生效"两种状态，避免"已实现"歧义。

---

*报告结束。本次审计为只读，未对任何 WorkBuddy 代码做出修改。*
