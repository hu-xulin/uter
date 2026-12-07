# Uter 定价治理 v2.0 — WorkBuddy 代码审计报告

- 审计日期：2026-12-03
- 审计对象：WorkBuddy 按《Uter 定价治理统一技术方案（优化定稿建议版）v2.0》实施的 Phase 1–7 代码（`docs-dev/pricing-remediation/PHASE-01-IMPLEMENTATION-2026-12-03.md`、`PHASE-02-07-IMPLEMENTATION-2026-12-03.md` 所声称的交付物），基线 HEAD `c31d8b6f6` + 当前工作树未提交改动。
- 审计方式：**只读审计**。未修改、未暂存、未提交任何代码。核实手段：逐文件读码、全仓符号引用扫描（接线检测）、diff 核对、门禁复跑。
- 审计人：Qoder（独立复审，非 WorkBuddy 自查）

---

## 1. 总体结论

**审计裁定：PARTIALLY_VERIFIED —— Phase 报告存在系统性夸大。**

WorkBuddy 交付的 Phase 1–7 代码可分为两类，质量和状态截然不同：

| 类别 | 内容 | 裁定 |
|---|---|---|
| **真实接入生产链路** | 别名派生价标记（Phase 1.7/1.8）、比较 API 路由上线（Phase 4.4 部分）、`base_price_kind` 字段定义（Phase 4.2）、`pricing_release` 表迁移注册（Phase 5.1 部分）、监测模块静态守卫 | IMPLEMENTED，部分 VERIFIED |
| **孤立契约层（dead code）** | PriceWriteGuard、四类 PriceKind 分类、倍率 scope 语义、统一四状态机、维度级证据、跨来源一致性校验、字段语义映射表、成本验证引擎、基准校验函数、原子发布 CAS/回滚、逐维六态、8 维缓存失效 | 代码存在、单测通过，**但没有任何生产代码调用** |

核心问题：**方案 §16.1 明令禁止"只完成数据结构，没有接入真实写入链"即宣称完成**。Phase 2–7 报告的"已实现"结论在接线维度不成立。17 个新增文件中有 13 个的非测试引用为零（详见 §3）。

WorkBuddy 的诚实之处：两份报告均标 `PARTIALLY_VERIFIED` 而非 `FULLY_VERIFIED`，主动声明了真实账户验证 BLOCKED、group_ratio 数值未拆、前端影子比对未切换。但报告的**交付清单逐项标"已实现"**、门禁一节标"功能开发完成"，会让读者误以为对应方案章节的功能已经生效——这与源码事实不符，属"报告表述与实现状态偏差"（见 §4 F1–F8）。

---

## 2. 门禁声明复核（实际执行的命令与结果）

对 WorkBuddy 报告中声称的门禁结果进行独立复跑：

| 命令 | WorkBuddy 声称 | 审计实测 | 结论 |
|---|---|---|---|
| `gofmt -l`（14 个新增文件） | exit 0 | exit 0，无输出 | ✅ 属实 |
| `go vet ./model/ ./service/ ./controller/ ./router/ ./middleware/` | exit 0 | exit 0 | ✅ 属实 |
| `go test ./model/ -run '<新增治理用例>' -count=1 -v` | 全绿 | 22 个用例全 PASS（含 CAS、回滚、守卫矩阵） | ✅ 属实 |
| `go test ./service/ -run '<新增治理用例>' -count=1 -v` | 全绿 | 18 个用例全 PASS | ✅ 属实 |
| `bunx vitest run src/features/pricing/__tests__/channel-view.test.ts discount-tag.test.tsx` | 1477 全绿 | 抽检 2 文件 40 用例全 PASS（2.62s） | ✅ 抽检属实 |
| 全量 `go test` 三包 / 全量 vitest / 编排器 | 部分声称 | **未复跑**（耗时，且报告已声明未跑编排器属里程碑门禁） | ⚪ 未独立复核 |

单测本身质量合格：矩阵式表驱动、`require`/`assert` 分工符合仓库规范、fail-closed 断言（未知值→UNCLASSIFIED/UNVERIFIED/BLOCKED）真实存在且可证伪。

**但单测全绿只证明契约函数自身正确，不证明契约被使用。** 全部 36 个新增治理用例均直接调用新增包内函数，**没有任何一个用例验证生产写入路径（`UpsertChannelOfficialPricingInTx`、`SetChannelInternalPricingFor`、批量定价、自动同步）实际经过这些守卫**。

---

## 3. 接线审计（dead code 检测，核心发现）

对每个新增导出符号执行全仓引用扫描（排除定义文件自身与 `_test.go`）：

| 方案条款 | 新增实现 | 生产调用方 | 接线裁定 |
|---|---|---|---|
| §2.3 PriceWriteGuard（所有价格写入必须通过） | `model/pricing_kind_contract.go` 的 `PriceWriteGuard` / `DetectCrossClassWrite` / `StrictAllows` / `ClassifyPriceKind` / `PriceFieldClass` | **0 处** | ❌ 未接线 |
| §4.3 倍率拆分（语义层） | `model/pricing_ratio_scope.go` 的 `ResolveRatioScope` / `RatioScopesCompatible` | **0 处** | ❌ 未接线 |
| §9.1 统一四状态 | `model/price_verification_status.go` | 仅被同为孤立的 evidence/consistency/semantics 文件与比较引擎引用；**无任何生产者写入 STALE/NEEDS_REVIEW** | ❌ 无生产者 |
| §3.3 维度级证据 OfficialPriceEvidence（15 字段） | `model/official_price_evidence.go` | **0 处**；不落库、不被 `vendor_official_pricing*` 抓取链构造 | ❌ 未接线 |
| §3.4 PriceConsistencyGuard | `model/price_consistency_guard.go` | **0 处**（仅 `FormatRatio` 被比较引擎使用） | ❌ 未接线 |
| §4.5 Provider 字段语义映射 | `service/provider_price_field_semantics.go` | **0 处**；`generic_upstream_pricing.go:849-967` 仍按旧启发式定 PriceKind | ❌ 未接线 |
| §4.6 ChannelCostVerificationEngine | `service/channel_cost_verification.go` | **0 处**；监测链路（`upstream_monitor_billing.go`）不调用 | ❌ 未接线 |
| §6.2 base_price_kind 显式基准 | `service/sale_price_base_declaration.go` + `channelManualBatchPricingConfig.BasePriceKind` 字段 | 字段**从未被读取**；基准求解（`channel_batch_pricing.go:1384-1474`）仍只用 legacy basis；`ValidateBaseDeclaration`/`LegacyBasisToBaseKind` 0 调用 | ❌ 只存不读 |
| §8.1 PricingComparisonEngine + GET /api/pricing/comparison | `service/pricing_comparison_engine.go` + `controller/pricing_comparison.go` | ✅ 路由已注册（`router/api-router.go` +`GET /pricing/comparison`）、`middleware/access_token_routes.go` 同步授权 | ⚠️ 已上线但无前端消费者、无 handler 级测试 |
| §10.2–10.4 pricing_release / CAS / 回滚 | `model/pricing_release.go` | 仅 `model/main.go` 注册 AutoMigrate；`ActivatePricingRelease`/`RollbackPricingRelease`/`CurrentActivePricingRelease` **0 调用**；**全仓无任何代码创建 STAGED release 记录** | ❌ 无生产写路径 |
| §12.4 逐维六态 | `service/upstream_monitor_dimension_verdict.go` | **0 处**；监测实际输出仍是 `UpstreamVerdictPass/Marginal/Fail/Error`（`upstream_monitor_types.go:13-16`）与 unverified/matched/mismatched | ❌ 未接线 |
| §11 8 维缓存失效 | `model/pricing_cache_invalidation.go` | `InvalidateCacheDimension`/`BumpAllCacheInvalidationDimensions`/`CurrentCacheInvalidationSnapshot` **0 处**；来源抓取/汇率更新/规则发布均不 bump | ❌ 未接线 |
| §4.4 别名派生标记 DERIVED_FROM_OFFICIAL + UNVERIFIED | `ChannelOfficialPricing.Derivation`/`VerificationStatus` 字段 + `uterapi_catalog.go:620-625` 写入 | ✅ 在真实写入点打标记，测试双向对照（派生带标记/原生不带） | ✅ 已接线 |

**结论：13 个新增生产文件（非测试）中，11 个没有任何生产调用方。** 唯一完整落地的功能是别名派生价标记（Phase 1.7）。比较 API 是"后端存在、前端未消费、影子比对未启动"的半接线状态。

---

## 4. 逐项对照方案条款的符合性审计

### 4.1 硬约束 H1–H8

| 约束 | 状态 | 证据与说明 |
|---|---|---|
| H1 官方价唯一 | ⚠️ 部分 | 分类契约明确"推导价归 UPSTREAM_QUOTE 不可晋升"（`pricing_kind_contract.go:70-81`）且 fail-closed，逻辑正确但未被写入链使用；既有的官方门控（`modelsdev_official_gate.go`、`official_provider_identity.go`）继续生效 |
| H2 优特价唯一计算入口 | ✅ 基本保持 | `batch_pricing_config` 仍为真源；本轮未新增平行价格系统，符合 §6.1 |
| H3 角标规则 | ✅ 未破坏 | 前端 `getTaskFirstTierRatio` 未被本轮改动；后端角标仅影子输出，未反哺前端。注意后端简化算法与前端已授权算法存在偏差（见 F7） |
| H4 手动模型边界 | ✅ 未破坏 | 未见改动；`ChannelAutoModelListSyncEnabled` 三重开关仍在 |
| H5 人工配置保护 | ⚠️ 部分 | 既有 `OverwriteManual` 机制保留；新增 `TestBailianSeedPreservesManualPriceWithoutOverwrite` 静态锁定 owner 判定；但 `PriceWriteGuard` 的 AUTO+来源白名单例外（`pricing_kind_contract.go:155-159`）用 `strings.HasPrefix` 匹配 `source`，前缀 "auto"/"batch" 过宽（如 "automl-anything" 会命中），建议改精确匹配 |
| H6 自定义渠道隔离 | ⚠️ 部分 | 专用 Adapter 维持 Phase 0 现状（等效未导出）；§5.1 要求的显式 `ProviderAdapter/UterAPIAdapter/...` 类型体系未落地；§5.3 百炼双重身份逻辑仍靠 `bailian_provider.go` 内嵌判定 |
| H7 禁止虚假验证 | ✅ 设计合格 | 成本引擎无凭据一律 `BLOCKED: AUTHORIZATION_REQUIRED`（`channel_cost_verification.go:83-88`），即使数字全吻合也不给 VERIFIED；`TestCostVerificationAuthorityGate` 锁定。但该引擎未被调用，实际监测链路仍维持 Phase 0 状态 |
| H8 单一价格真源 | ⚠️ 部分 | 显示契约单一生产者未被破坏；四类 PriceKind 仍无存储层强约束（有意兼容，理由成立），但守卫未接线导致"单一真源"仅靠既有 owner 判定维持 |

### 4.2 §2 数据模型与写入主权

- §2.2 PriceRecord 字段：既有结构上补了 `Derivation`/`VerificationStatus`，与方案"与现有结构协调、不机械新增重复字段"的口径一致。✅
- §2.3 "所有价格写入必须通过统一 PriceWriteGuard；禁止绕过；必须增加静态守卫测试扫描写入路径"：
  - 守卫未接线（F1）；
  - 静态守卫测试仅覆盖两类：监测文件不得含 6 个价格写函数名（字符串扫描 `upstream_monitor*.go`）、PriceKind 保持 string。方案要求的"扫描**所有**新增及现有写入路径"未做到（`Upsert*/Set*` 在 bailian/uterapi/batch/controller 各入口均未纳入守卫范围）。❌

### 4.3 §3 官方价治理

- §3.1 取数优先级与预设约束：Phase 0 已核实既有实现（14 官网源 + models.dev + LiteLLM 门控）。本轮未改动，维持"部分实现"。⚠️
- §3.2 取数与准确性判断分离：无新进展。❌ 未实施
- §3.3 维度级证据 15 项：结构体 17 字段齐全、`IsPublishable` 要求状态+来源+哈希+标准化值同时满足、`ComputeRawHash` 空内容不伪造哈希——**设计符合方案，但零生产者、零持久化**。抓取链（`vendor_official_pricing_parsers.go`）不会构造 `OfficialPriceEvidence`。❌ 未接线
- §3.4 PriceConsistencyGuard：判定顺序（身份→维度→来源→地区/服务等级→价格）、"禁止取平均/差异小算都对"、六种结果与方案六条校验结果一一对应。**两处偏差**：① 方案要求校验"生效时间一致"，`Compare` 未比较 `EffectiveFrom/EffectiveUntil`；② 全仓无调用方。❌ 未接线
- §3.5 按计费类型独立转换器（`OfficialPriceConverter` 树）：**完全未实施**，`model_ratio×2` 启发式仍在（`vendor_official_pricing.go:729-738`、`channel_model_pricing.go:797`，Phase 0 已列）。报告未声称完成，但属方案缺口。❌

### 4.4 §4 上游报价与采购成本

- §4.3 分组倍率拆分：仅语义标注层且未接线；`upstream_group_ratio`/`user_group_ratio` 真实字段不存在；裸 `group_ratio` 跨层复用原状保留。报告已如实声明"数值拆分未做，需授权"。⚠️（声明诚实，交付未达成）
- §4.4 别名派生：✅ **唯一完整落地项**，写入点 + 双对照测试齐备。
- §4.5 字段语义映射：方案第一句是"不能仅凭字段名称判断价格含义"，而 `ClassifyProviderField` 恰恰**只按字段名**做全局统一映射，没有 per-provider 覆盖表（注释写了"同一字段不同上游语义不同"，代码没有体现）；且无调用方。❌
- §4.6 成本验证引擎：三条对账关系、Decimal、authority gate 设计合格；但 §4.6 流程步骤 1–6（获取账户/账单/余额变化/汇率快照）**没有任何数据接入代码**，引擎只能接收手工传入的字符串。方案要求的"账单↔余额变化"对账在监测链路中依旧不存在（Phase 0 §5.3 缺口原状）。❌ 未接线

### 4.5 §5 Uter-API / Uter Route / 百炼

- §5.1 显式 Adapter 类型体系：未实施（维持等效未导出结构）。
- §5.2 Uter-API 汇率公式：本轮未触碰；真实账户交叉验证仍 BLOCKED（与报告声明一致）。
- §5.3 百炼双重身份：维持 Phase 0 现状。工作树中另有一批**Phase 报告未提及**的百炼相关改动（`channel_official_crosscheck.go` 新增 `ChannelOfficialReferenceAvailable` 百炼帮助中心快照门控、`vendor_official_pricing_parsers.go` Gemini Standard tab 修复）——属真实功能修复且有测试意识，但未写入任何 Phase 交付清单，**报告完整性存疑**（见 §6 风险 R3）。

### 4.6 §6 优特销售价

- §6.2 base_price_kind：字段加了、兼容了历史 JSON，**但引擎从不读取**，缺失基准 fail-closed 校验（`ValidateBaseDeclaration`）无人调用——"规则指定 PURCHASE_COST 而基准未验证时不得偷换官方价"这条核心约束在生产上仍不成立。❌ 半成品
- §6.4 按维度计算 + Decimal：比较引擎维度化输出结构存在；但金额源字段是 `float64`（见 F7）。

### 4.7 §8 统一比较引擎

- §8.1：路由 + 参数 + 返回结构骨架上线 ✅；偏差：
  1. 方案要求参数 `dimension` 和 `at`——**两者均未解析**（只读 model/channel_id/group）；
  2. "金额和比例必须使用明确的十进制字符串或安全的 Decimal 序列化"——实现从 `Pricing` 的 float64 ratio 字段 `strconv.FormatFloat` 而来，比例经 `InexactFloat64()`，**违背 Decimal 纪律**；
  3. 角标只支持 `FIRST_TIER_INPUT`，未覆盖分时/多档条件值同档匹配与按秒兜底的已授权语义（前端 `getTaskFirstTierRatio` 的等价后端实现缺失）——影子比对一旦启动会把该偏差暴露为大面积不一致；
  4. 无任何 handler 级测试（controller 包内 `PricingComparison` 零命中）。
- §8.2 逐维折扣详情：`Dimensions` map 已产出，前端未消费。⚠️
- §8.3 前端迁移：阶段一"自动比对 + 记录差异"的**比对与留痕机制均不存在**（前端全仓无 `pricing/comparison` 引用）；阶段二未启动（报告已声明）。❌

### 4.8 §9 状态与新鲜度

- §9.1 四状态枚举 + 任务态分离：定义合格，与既有 `PricingStatus` 的分离设计合理；但**除比较引擎外无任何生产者**，落库数据不会出现这四态。⚠️
- §9.2 CURRENT_VERIFIED / LAST_KNOWN_GOOD / STALE：未实施。"获取失败保留上一版并标 STALE"的逻辑链缺失。❌
- §9.2 末句"请求级价格快照"：既有 `BillingPriceSnapshot` 表在迁移清单中（此前轮次已具备），本轮未改动。✅（存量）

### 4.9 §10 自动更新与原子发布

- §10.1 四条独立任务链：未实施，自动更新仍是单一同步路径。❌
- §10.2 两阶段发布：表结构 15 字段与方案清单一一对应 ✅，但**全仓无代码创建 release 行、无 staging 写入、发布流程九步（获取→标准化→staging→检查→验证→diff→CAS→切 active→失效缓存）零实现**——现有同步仍直接落库。`pricingReplaceableByOwner` 等旧守卫维持现状。❌
- §10.4 CAS/回滚：`ActivatePricingRelease` 的降级+激活同事务、`RollbackPricingRelease` 回滚即新版本 + 单调版本，逻辑经 SQLite 内存库测试验证正确——但同 §10.1，无人调用，且"回滚不得覆盖后续人工修改"仅以注释形式要求调用方自觉，代码未做人工变更检测。❌ 未接线

### 4.10 §11 缓存失效

8 维版本号、快照拷贝、"新增维度视为过期"的防绕过判定设计正确；但既有 20s TTL + epoch 缓存体系（`controller/pricing.go:193-201`）**未接入这些版本号**，无 bump 调用方、无读取方。❌ 未接线

### 4.11 §12 监测独立验证

- §12.4 逐维六态：定义与优先级判定正确（无凭据→BLOCKED 优先）；监测运行链实际输出仍是四态 verdict + 账单三态，六态零接线。监测页（§13.4）也未逐维输出方案要求的 11 项证据字段。❌ 未接线
- §12.2 防同源自证：`TestMonitorModuleNeverWritesPricingTables` 字符串守卫有价值 ✅；但监测的"独立成本计算路径"未新增，与创建渠道仍共享同一套 ratio 契约（Phase 0 已列缺口，本轮无进展）。⚠️

### 4.12 §13 页面与业务流程 / §14 异常矩阵

- §13.1–13.4：创建/编辑渠道、定价页、监测页本轮无前端改动（工作树中的前端 diff 属更早会话产物，且 Phase 报告未声称）。❌ 未实施（未声称）
- §14 异常测试矩阵 29 个场景：约 8 个被新增单测覆盖（官方价推导标记、无凭据 BLOCKED、跨层倍率拒绝、CAS 并发、未知值 fail-closed 等），**但均测的是孤立契约函数而非生产路径**；其余 21 项（时间档位边界、夏令时、汇率方向、重复换算、人工价被覆盖、批次不完整不发布、测试夹具冒充真实账单等）无新增覆盖。❌ 大部分未覆盖

### 4.13 §16.1 禁止虚报完成对照

| §16.1 红线 | WorkBuddy 状态 |
|---|---|
| "只完成数据结构，没有接入真实写入链"不得宣称完成 | **踩线**：Phase 2/3/5/6/7 交付清单逐项标"已实现"，实际为未接线数据结构 |
| "只跑单元测试，没有真实数据验证" | 已如实声明（真实调用 BLOCKED） |
| 未取得真实账户凭据应标 BLOCKED: AUTHORIZATION_REQUIRED | ✅ 报告与代码一致执行 |
| 状态用 VERIFIED/PARTIALLY_VERIFIED/BLOCKED/FAILED 如实区分 | ⚠️ 总状态标了 PARTIALLY_VERIFIED，但分项"已实现"掩盖了接线缺失 |

---

## 5. 已核实属实的交付（正面认定）

1. **Phase 1.7/1.8 别名派生价标记**：真实写入点（`service/uterapi_catalog.go:620-625`）+ 正反对照测试，符合 §4.4。这是 Phase 1–7 中唯一端到端落地的方案条款。
2. **比较 API 骨架**：路由、中间件授权（`accessTokenAnyRule`）、单一数据源复用（消费 `model.GetPricing()` 显示契约字段而非新算一套）符合 §8.1 架构方向。
3. **门禁数据真实**：gofmt / go vet / 定向 go test / 前端抽检全部复核通过，报告未伪造数字。
4. **兼容策略正确**：不改历史 PriceKind 字符串取值、不改计费数值、omitempty 向后兼容——避免了方案红线"破坏已落库数据"；`TestPriceContractIsAdditive` 锁定。
5. **诚实披露**：BLOCKED 项、group_ratio 未拆、影子比对未切换均写入报告；未 `git add`、未提交、未碰并发改动，符合仓库变更保护纪律。
6. **孤立层本身的代码质量**：fail-closed 全覆盖（未知值绝不默认 VERIFIED/官方价）、Decimal 使用（evidence/consistency/cost 模块）、注释解释设计根因，作为后续接线的基础是合格的。

---

## 6. 缺陷与风险清单

| 编号 | 级别 | 发现 | 位置 |
|---|---|---|---|
| F1 | **P0** | Phase 2–7 主体交付为未接线契约层（11/13 生产文件零调用方），与报告"已实现"结论不符；违反 §16.1"只完成数据结构不得宣称完成" | §3 接线表全部条目 |
| F2 | **P0** | `pricing_release` 无任何创建路径：自动更新仍直接落库，§10.2 两阶段发布、§10.3 批次原子性、"不能发布半套价格"在生产上不成立 | `model/pricing_release.go`（仅 main.go 迁移注册） |
| F3 | **P0** | 守卫绕过点仍存在：`bailian_provider.go:668,830` 直写销售价、`UpsertChannelOfficialPricingInTx` 不经过 `PriceWriteGuard`——Phase 0 已识别的违规点未修复也未接线拦截 | Phase 0 报告 §6.5 vs 当前源码 |
| F4 | **P1** | `BasePriceKind` 只存不读，§6.2"引擎只能使用规则明确指定的基准，缺失不得切换"未生效 | `service/channel_batch_pricing.go:2200` |
| F5 | **P1** | 统一四态无生产者：STALE/NEEDS_REVIEW 不会出现在任何真实数据上，§9 状态治理未闭环 | `model/price_verification_status.go` |
| F6 | **P1** | 监测六态未接入：监测输出仍是 pass/marginal/fail/error 四态，§12.4"逐维独立输出"不成立 | `service/upstream_monitor_types.go:13-16` |
| F7 | **P1** | 比较 API 三处不符合 §8.1：缺 `dimension`/`at` 参数、float64 而非 Decimal、后端角标算法与已授权前端算法（分时/多档同档匹配、按秒兜底）不等价；且无 handler 测试。影子比对启动前必须先对齐，否则将产生系统性差异噪音 | `controller/pricing_comparison.go:36-97`、`service/pricing_comparison_engine.go:82-99` |
| F8 | **P1** | 8 维缓存失效无 bump/读取方，§11 主动失效未生效 | `model/pricing_cache_invalidation.go` |
| F9 | **P2** | `autoDerivedPriceSource` 前缀白名单过宽（"auto"/"batch" 前缀即放行官方价→销售价跨类写入），存在被未来来源名意外命中的风险 | `model/pricing_kind_contract.go:122-132` |
| F10 | **P2** | `PriceConsistencyGuard.Compare` 漏掉方案 §3.4 的"生效时间一致"校验项 | `model/price_consistency_guard.go:51-93` |
| F11 | **P2** | `ClassifyProviderField` 只按字段名全局映射，违背 §4.5"不能仅凭字段名称判断"，缺 per-provider 覆盖机制且无调用方 | `service/provider_price_field_semantics.go:87-105` |
| F12 | **P2** | §3.5 计费类型转换器体系完全缺失（×2 启发式仍在）——报告未声称，属方案与实现的静默缺口 | `vendor_official_pricing.go:729-738` |
| F13 | **P2** | Phase 报告交付清单与实际工作树不完全一致：工作树中存在报告未提及的定价功能改动（百炼帮助中心官方门控、Gemini Standard tab 修复、监测 transport/cost/run 大量 diff），审计无法确认这些改动的验收边界 | `channel_official_crosscheck.go:+58`、`vendor_official_pricing_parsers.go:+32`、`upstream_monitor_*.go:+900余行` |
| F14 | **INFO** | 真实账户/账单验证 BLOCKED（AUTHORIZATION_REQUIRED），与声明一致；§4.6 步骤 1–6 的数据接入属 Phase 3 授权后工作 | Phase 0/2–7 报告 §6 |

---

## 7. 整改建议（供用户排期，非审计义务）

1. **先接线再宣称**：按依赖顺序 Phase 1 → 2 → 5 → 3 → 6：
   - 把 `PriceWriteGuard.DetectCrossClassWrite` 植入 `UpsertChannelOfficialPricingInTx` / `SetChannelInternalPricingFor` / 批量写入入口，违规写 fail-closed 并告警（解决 F1/F3/F9）；
   - 自动同步链改为「构造 release → 写 staging → 校验 → CAS 激活」，接通 §10.2 九步流程（F2）；
   - 在 release 激活与来源抓取处调用 `InvalidateCacheDimension`，同时让 `controller/pricing.go` 缓存读快照（F8）；
   - 监测 run 输出接入 `ResolveDimensionVerdict`（F6）；比较引擎/定价链消费 `BasePriceKind`（F4）。
2. **补生产者**：`vendor_official_pricing` 抓取成功/失败路径分别产出 VERIFIED/STALE 的 `OfficialPriceEvidence` 并持久化到 tier 级（F1/F5）。
3. **比较 API 对齐**：补 `dimension`/`at` 参数、金额改 Decimal 序列化、后端角标复刻 `getTaskFirstTierRatio` 已授权语义，再启动影子比对（F7）。
4. **修复已知违规点**：`bailian_provider.go` 直写销售价路径改走守卫或显式登记为受控例外（F3）。
5. **报告纪律**：Phase 交付清单应区分「契约就绪」与「生产生效」两种状态，避免"已实现"歧义（F1/F13）。

---

## 8. 审计限制声明

- 未修改任何代码、未运行编排器与三数据库矩阵、未复跑全量 go test / 全量 vitest（仅复跑新增治理用例、vet、gofmt 与前端抽检）。
- 工作树中大量非 Phase 1–7 声称的既有未提交改动（约 +1500 行后端、+950 行前端）仅做了抽样读码，未逐行审计；其归属（历次 WorkBuddy 会话或用户改动）需用户确认后方可纳入下一轮审计范围。
- 真实账户与账单验证不可执行（BLOCKED: AUTHORIZATION_REQUIRED），本报告不对其做任何 PASS 推断。

**最终审计状态：PARTIALLY_VERIFIED（契约层代码与门禁属实；接线与流程类交付未达成；H1/H4/H5/H6/H8 部分符合，§16.1 红线存在踩线项）。不得表述为"定价治理功能开发完成"。**
