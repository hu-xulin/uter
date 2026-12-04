# Uter 定价治理 v2.0 方案 — 第二轮独立审计报告（2026-12-04）

> 审计对象：WorkBuddy 针对第一轮审计（`reports/pricing-governance-v2-full-audit-20261204.md`）整改后的**最新代码**（本地 main 工作区，HEAD `c31d8b6f6` 之上的未提交改动）。
> 准绳：《Uter 定价治理统一技术方案（优化定稿建议版）v2.0》（2026-12-03）。
> 被审计方自查报告：`docs-dev/pricing-remediation/PHASE-10-SPEC-CONFORMANCE-2026-12-04.md`。
> 方法：五个独立审计子代理逐域复核 + 主审计人亲自验证关键结论（读码 + 复跑门禁），只审计、零改动。
> 状态口径：已修复 / 部分修复 / 未修复 / 新发现；全部结论附 file:line 证据。

---

## 0. 总体结论

| 维度 | 第一轮 | 第二轮 | 变化 |
|---|---|---|---|
| 整体状态 | PARTIALLY_VERIFIED | **PARTIALLY_VERIFIED** | 实质改善，未达 VERIFIED |
| 第一轮 6 项 P0 | 全部 open | 4 项已修复、1 项部分修复、1 项（冻结契约）修复代码不可达并新增 P0 | 见 §2 |
| §14 29 场景 | ≥7 场景无测试 | 声明测试全部真实存在且复跑通过 | PHASE-10 声明基本可信 |
| PHASE-10 报告诚信 | — | 整体诚实；**2 个领域标签 over-claim**（分组倍率、状态），1 处自我矛盾（任务态） | 见 §6 |
| 门禁 | 全绿 | Go 四包复跑全绿（exit 0）；前端 vitest 144 文件/1491 用例复跑全绿（见 §5） | 声明属实 |

**判定：PARTIALLY_VERIFIED。** WorkBuddy 本轮整改是真实的大面积修复而非测试粉饰——并发发布 CAS、新鲜度三态、缓存版本持久化、`base_price_kind`、逐维倍率（后端）、影子比对持久化、Logo/官方价元信息卡片等均有可复现的实现与测试。但存在一个**新的 P0 级结构缺陷**（§3.1：任务重试冻结价格契约分支在生产路径不可达，且两文件注释互相矛盾），以及若干 PHASE-10 声称"VERIFIED（代码层）"与逐行证据不符的 over-claim。

---

## 1. 第一轮 P0 缺口逐项复核

### P0-1 §14 并发两次发布 — ✅ 已修复（上轮为未测试/无条件 UPDATE）

- 修复真实：`model/ability.go:512-519` 新增 `ActivateChannelWithAbilities` 的 CAS 变体 `ActivateChannelDraftWithAbilities`，`WHERE id = ? AND status = 0`，与 abilities 写同一事务；落败返回 `ErrChannelPublishCASFailed`，HTTP 409。
- 进程内互斥 + `Idempotency-Key` 回放：`service/channel_publish_guard.go:34-106`，单进程边界已在注释中明示（多实例依赖 DB CAS 兜底，语义正确）。
- 回归锁：`TestSection14ConcurrentPublishCAS` 断言 8 个并发只有 1 个成功——**本轮亲自复跑通过**（见 §7 门禁）。
- 诚实披露：PHASE-10 §2 主动记录了修复过程中 3 个测试夹具自身问题（sqlite `:memory:` 多连接、`Channel.Status` gorm default、静态守卫误报），均未放宽产品断言。可信。

### P0-2 §9.2 任务重试冻结价格契约 — ❌ 修复代码存在但**生产不可达**（本轮新 P0，详见 §3.1）

### P0-3 §2.3 PriceWriteGuard 覆盖不完整 — 🟡 大部分修复

- `UpsertChannelOfficialPricingInTx` 现已过守卫（`guardOfficialSyncSalePriceWrite` + `applyOfficialPriceEvidence`），百炼目录直写销售价被 `TestBailianSalePriceWritesUseConfiguredRule`（`service/pricing_write_sovereignty_guard_test.go:99-110`）源码级锁死。
- 写入路径清单守卫 `TestPriceWritePathInventoryIsGuarded` 已扩到 13 条路径（`model/pricing_write_path_coverage_test.go`）。
- **残留缺口**：该覆盖测试用硬编码路径清单 + 字符串提取做反向扫描，且只扫 `model/` 顶层非递归——结构体字面量直写（`InternalPricing:` 赋值）可逃逸；`service/`、`controller/` 层的写入点不在扫描范围。守卫机制是"清单驱动"而非"全量 AST 驱动"，属于可绕过防线。定级 P1。

### P0-4 §6.2 base_price_kind 前端零引用空契约 — ✅ 已修复

- 前端已消费：`web/src/features/channels/api.ts:1365-1369` 透传 `base_price_kind`，渠道定价面板按 kind 选择显示契约；`normalizeBasePriceKind` 从 basis 推断，不再出现空串静默。
- 后端 fail-closed：`validateDeclaredBasePriceKind`（`service/channel_batch_pricing.go:1428-1455`）拒绝与维度语义不符的声明；batch-pricing-persistence 测试断言入库 kind。
- 无遗留配置行为破坏（旧渠道缺 kind 时走推断而非报错）。

### P0-5 §6.4 逐维倍率（单一 BatchTierRule.Value 复用） — 🟡 后端已修复，前端缺编辑 UI

- 后端真修复：`DimensionValues map`（`service/channel_batch_pricing.go:330`）+ `batchDimensionValue`（:2004-2012）逐维取值，tierMoney 复用消除，fail-closed 校验；`TestBatchPricingDimensionValuesAreAppliedPerDimension` 为实质断言（各维不同值分别生效）。
- 前端：定价配置 UI 尚无逐维倍率编辑器，运营只能通过批次规则 JSON 原文编辑。定级 P2。

### P0-6 §13.3 Logo 首字母占位违反 H8 — ✅ 已修复

- `web/src/features/pricing/components/model-card.tsx`：缺失态统一 `ImageOff` 图标 + 品牌彩色图标兜底，首字母路径删除；`model-logo-missing.test.tsx` 行为测试锁定。本轮复跑通过。

---

## 2. 第一轮 P1 缺口逐项复核

| # | 缺口 | 复核结果 | 证据 |
|---|---|---|---|
| 1 | §4.3 分组倍率未真正拆分，采购成本可引用销售倍率 | 🟡 **部分修复**。成本侧已隔离：`model/pricing_ratio_scope.go` 定义 upstream/user/discount/sale 四类 scope，`ComposeSaleQuotaRatio` 为唯一销售组合入口，`TestSection14PurchaseCostNeverUsesSaleGroupRatio` 静态守卫。**但** `relay/relay_task.go` 四条预估路径中三条（:341-342、:397-398、:452-453）仍直接用原始 `groupRatioInfo.GroupRatio` 乘算，只有分层表达式路径（:509-522）走 scoped 组合，且该路径组合出错时静默回落原始倍率（:520）；`RatioScopeInfo` 六项声明仍缺三项。PHASE-10 标 VERIFIED（代码层）**over-claim**。 | relay_task.go:341,397,452 vs :509-522 |
| 2 | §7.3 三套并行表达式解析器 + 后端无固定时钟 | 🟡 **大部分修复**。比较引擎 regex 已删，统一走 `pkg/billingexpr/first_tier.go` `ParseFirstTier`（:214-217 单一真值）；时钟注入 `RunExprWithRequestAt` 落地，`time_clock_test.go` 覆盖 DST/日界注入；`TestSettlementKeepsFrozenExpressionAtDSTBoundary` 锁定结算侧。**残留**：`ParseFirstTier` 内部仍是 regex 提取（与方案"结构化解析"有差距）；`pricing_comparison_engine.go:385` 还有一条独立 `comparisonImageCountTerm` regex；`billingexpr_test.go:1045-1046` 旧析取式测试仍在；`tier_selection_strategy` 全仓 0 命中（方案 §7 维度矩阵声明项未实现）。 | first_tier.go:48-149,214-217 |
| 3 | §8.3/§13.3 前端未消费后端比较引擎 | 🟡 **按计划推进（阶段一完成）**。影子比对差异持久化真实落地：`model/pricing_comparison_shadow_diffs` 表 + 十进制字符串 fail-closed 入库 + `POST /api/pricing/comparison/shadow` 已注册（`router/api-router.go:53`，本轮亲自确认）+ 前端上报全部 verdict 构成阶段二判据分母。**保留限制**：采样上限 30 条 + localStorage 开关门控，`discount-tag.tsx` 仍用本地 `getDiscountInfo` 渲染角标（方案本就定义阶段一如此）。 | api-router.go:53 |
| 4 | §9.2 新鲜度三态 CURRENT_VERIFIED/LAST_KNOWN_GOOD 0 实现 | ✅ **已修复且有真实生产者**。`model/price_freshness_state.go:36-74` 三态判定函数 + `official_price_evidence_wiring.go:132` 接线，STALE 不得直升 VERIFIED 的门规则进 `TestSection14StaleHistoryNeverBecomesCurrent`。 |
| 5 | §11 缓存版本号未持久化、TTL 双口径 | ✅ **已修复**。`model/pricing_cache_epoch.go` 落 `pricing_cache_epochs` 表，多实例 1s 节流同步；TTL 统一 `model.PricingCacheTTL=20s` 单一来源。 |
| 6 | §9.1 任务执行态无 BLOCKED/PARTIALLY_COMPLETED | 🟡 **半修复**。四态已定义且与验证态正交（`service/task_execution_status.go`），`CanPublishPrice()` 恒 false。**但**只有 `channel_pricing_autoverify.go:209` 一个生产调用点；`DeriveTaskExecutionStatus`、`TaskExecutionStatusForCostVerification` 生产代码 0 调用；`model/task.go` 任务模型本身未加两态。PHASE-10 状态域 VERIFIED（代码层）**over-claim**；WorkBuddy 自己的 memory 日志（line 14）也承认 C6 未闭环，与 PHASE-10 措辞自相矛盾。 |
| 7 | §12.4 监测差异无数值、缺版本/状态 | 🟡 **大部分修复**。`DifferenceRatio` 计算并入库，六维全填 PriceVersion/Status，STALE/NEEDS_REVIEW 可达（P1-10 打通 `ResolveDimensionVerdict`）。**残留**：`verdict.go:145` `Source` 仍硬编码 `"upstream_monitor_run"`；非计费维度的 Expected/Actual 仍是文本摘要而非结构化数值。 |
| 8 | §13.4 监测页缺 price_version 展示 | ❌ **未修复**。本轮 `web/src/features/upstream-monitor/` 目录无改动；`types.ts:137` 有 `price_version?` 字段但 components/ 下 0 处渲染（本轮 grep 复核为空）。 |
| 9 | 汇率镜像 ×2 冒充官方价（上轮 P0） | ✅ **已降级封死**。ratio×2 同步结果强制 `UPSTREAM_QUOTE` + `OfficialEligible=false` + UNVERIFIED 双门（`model/official_price_converter.go` 八类转换器 + `TestSection14DerivedRatioNeverOfficial`）。**残留 P1**：`controller/channel_pricing_display_enrich.go:119` 展示富集层仍在用 `ratio*2` 填充 `view.Official.Tiers` 且 `PriceKind` 留空——计费与角标判定不受影响（走引擎），但展示层重新引入了"倍率推导价出现在官方区块"的观感，违反 H8 单一真源的展示面。 |
| 10 | 官方价证据缺 SourceURL/EffectiveFrom | 🟡 部分：SourceURL/EffectiveFrom/ServiceTier 及 RawValue 分离已填充（`applyOfficialPriceEvidence` 已接官方同步唯一入口 `model/channel_model_pricing.go:1488,1528`，长上下文转换器亦已在链路上，仅当官方价含 `MinInputTokens≥200000` 档才触发）。**但 `EffectiveUntil` 生产端从不赋值**（仅 `model/price_consistency_guard.go:114-120` 消费，0 即无限期恒成立）——官方明示有效期时语义丢失，过期只能靠 24h 同步 TTL 兜底。 |
| 11 | i18n 缺翻译 | 🟡 7 语言键已补齐，但 **vi/ru/fr/ja 的值仍是英文原文**（占位未译）。 |

---

## 3. 本轮新发现（按严重度）

### 3.1 P0 — 任务重试"冻结价格契约"分支在生产路径不可达，且注释自相矛盾

方案 §9.2/§4.4 要求：同一任务重试不得重新定价，必须复用创建时冻结契约。WorkBuddy 本轮在 `relay/relay_task.go:299-306` 加了冻结分支，注释声称"§9.2：同一任务在同一渠道同一计费模型上的重试必须复用创建时冻结的价格契约"。**但该分支实际无法命中**：

1. 冻结契约查找 `service.LoadFrozenTaskPriceContract` 最终走 `model.GetBillingPriceSnapshot(requestId, taskId, modelName)`，其 SQL 是 `request_id = ? AND task_id = ? AND model_name = ?` 三键复合（`model/billing_price_snapshot.go:293`）。
2. 而每次中继尝试都会生成**新的** request id；快照只在任务插入成功后、以当次尝试的新 request id 写入（`controller/relay.go:870-881`，注释明说"retries re-price the request, so a failed attempt must not occupy the snapshot identity"）。
3. 于是跨请求重试时三键查询必然 miss → `frozenOK=false` → **回落到重新定价**，与 `:299` 注释宣称的契约相反。
4. 两处注释（relay.go:878-880 与 relay_task.go:299-301）对"重试是否复用价格"给出**相反的设计口径**，说明这不是有意的分阶段实现，而是接线未完成。
5. 叠加风险：即便分支命中，`relay/relay_task.go:305` 在恢复冻结价格后又执行 `priceData.GroupRatioInfo = helper.HandleGroupRatio(c, info)`——**用当前分组倍率覆盖冻结上下文**，再与冻结 quota 组合，重试时折扣变化仍会改变结算金额，违背"冻结契约"语义本身。
6. 该路径无回归测试：现有测试直接构造 snapshot 后同 request id 结算，未覆盖"任务重试换新 request id"这一真实形态。

**影响**：定价变更时窗口内的异步任务重试可能按新价结算旧任务（多收或少收），是资金正确性问题。修复方向应为按 `(task_id, channel_id, model)` 查找创建时快照、且恢复后不得重算 GroupRatio。

### 3.2 P1 — 静态守卫可绕过面

- 写入路径清单测试只扫 `model/` 顶层非递归 + 字符串匹配（§1 P0-3），结构体字面量赋值、`service/` 层写入不进清单。
- `TestMonitorModuleNeverWritesPricingTables`（`service/pricing_write_sovereignty_guard_test.go:36-60`）只 glob `upstream_monitor*.go` 一个命名模式的文件，监测逻辑若拆分/改名即失护。
- 分组倍率采购守卫是函数体文本扫描（PHASE-10 §2 第 4 行自述修复过程即暴露过误报），同样非 AST。

### 3.3 P1 — `relay/relay_task.go` 三条预估路径仍用原始 groupRatio

见 §2 表第 1 行。`:342/:398/:453` 与 scoped 组合入口并存，意味着"唯一销售组合入口"只在分层表达式路径成立。

### 3.4 P2 — 其余

| 项 | 证据 |
|---|---|
| 展示层 ratio*2 进官方区块且 PriceKind 空 | `controller/channel_pricing_display_enrich.go:119` |
| `EffectiveUntil` 无生产者赋值（长上下文转换器已在链路，仅缺真实数据验证） | 见 §2 表第 10 行 |
| `tier_selection_strategy` 未实现 | 全仓 0 命中 |
| 监测页 price_version 未渲染 | upstream-monitor components 0 引用（本轮复核） |
| 影子比对采样上限 30 + localStorage 门控 | 阶段二判据分母可能被低估 |
| vi/ru/fr/ja 翻译为英文占位 | `web/src/i18n/locales/{vi,ru,fr,ja}.json` |
| 逐维倍率前端编辑缺失 | 见 §2 P0-5 |

---

## 4. §14 十三项异常矩阵声明复核（抽查 PHASE-10 关键断言）

| PHASE-10 声明 | 复核 |
|---|---|
| 并发发布 8→1（`TestSection14ConcurrentPublishCAS`） | **属实**，本轮门禁复跑通过 |
| 汇率方向端到端（`TestFXDirectionMismatchBlocksPublishablePrice`） | 属实，测试为实质断言（核验失败→needs_review→不可计费） |
| 充值折扣仅一次（`TestPaymentDiscountIsAppliedExactlyOnce`） | 属实，断言含具体金额（24.0 vs 19.2） |
| 回滚拒绝陈旧版本（`TestSection14RollbackRejectsStaleActiveVersion`） | 属实 |
| 采购成本不用销售倍率 | 测试属实，但守卫为静态文本扫描且 relay 三路径未走 scope（§3.3），**PASS 判定偏乐观** |
| 分组倍率域 VERIFIED（代码层） | **与证据不符**（over-claim） |
| 状态域 VERIFIED（代码层） | **部分不符**：任务态两函数 0 生产调用（§2 表第 6 行） |
| 唯一 PARTIAL（逐维单位） | 理由陈述与代码一致，可接受 |

---

## 5. 门禁复跑证据（本轮实际执行）

```bash
# Go 四包门禁（精确复刻 PHASE-10 §1 命令）
go test ./model/ ./service/ ./controller/ ./pkg/billingexpr/ -count=1
```

结果：**exit 0，全部 ok** — model 46.7s、service 85.5s、controller 387.8s、pkg/billingexpr 30.1s，无 FAIL 行。PHASE-10 所列全部新增测试名在对应包中真实存在并被执行。

```bash
# 前端定价与渠道门禁（精确复刻 PHASE-10 §1 命令）
cd web && npx vitest run src/features/pricing src/features/channels
```

结果：**exit 0，全绿** — `Test Files 144 passed (144)`、`Tests 1491 passed (1491)`、Duration 897.06s。与 PHASE-10 §1 声称的"前端 144 文件/1491 用例全绿"**逐字吻合**，声明属实。

---

## 6. WorkBuddy 整改诚信评估

- **无系统性虚报**：PHASE-10 主动把真实账单/线上验证标 BLOCKED、维持整体 PARTIALLY_VERIFIED、并披露修复过程中的测试自身问题；本轮抽查未发现"伪造 PASS"。
- **门禁数字逐字属实**：本审计独立复跑前端 `npx vitest run src/features/pricing src/features/channels`，结果 144 文件/1491 用例全绿，与 PHASE-10/memory 日志声称完全一致——不存在测试计数注水。
- **两处 over-claim**：§16 领域表中"分组倍率 VERIFIED（代码层）"与"状态 VERIFIED（代码层）"与逐行证据不符（§2 表 1/6 行），"代码层"限定词缓解了但未消除误导性。
- **一处自我矛盾**：memory 日志 line 14 承认 C6 任务态拆分未完成，PHASE-10 却把状态域列为 VERIFIED（代码层）——两份产物口径不一致，应以代码证据为准（半修复）。
- **注释质量退化**：relay.go 与 relay_task.go 对重试定价语义写下相反注释（§3.1.4），比无注释更危险。

---

## 7. 结论与剩余整改清单（供下一轮，不代改）

**P0**
1. 修复任务重试冻结契约查找键（按 `task_id+channel_id+model_name` 查创建快照）并删除 `relay_task.go:305` 的 GroupRatio 重算；统一 relay.go/relay_task.go 注释口径；补"跨 request id 重试复用价格"回归测试。

**P1**
2. `relay/relay_task.go:342/:398/:453` 三条预估路径接入 scoped `ComposeSaleQuotaRatio`，补齐 `RatioScopeInfo` 缺失声明。
3. `channel_pricing_display_enrich.go:119` 展示层 ratio*2 官方区块封死（或回填正确 PriceKind）。
4. 静态守卫升级为 AST/全目录扫描，覆盖 `service/`、`controller/` 与结构体字面量写入。
5. `DeriveTaskExecutionStatus` / `TaskExecutionStatusForCostVerification` 接入生产调用点。

**P2**
6. `EffectiveUntil` 生产者闭环（证据自带失效期）；`tier_selection_strategy` 落地或从方案声明中移除；真实官方页长上下文证据复核（链路已在，数据 BLOCKED）。
7. 监测页渲染 price_version；影子采样解除 30 条上限。
8. vi/ru/fr/ja 翻译补齐；逐维倍率前端编辑。

**最终状态：PARTIALLY_VERIFIED** — 相对第一轮显著改善（6 项 P0 中 4 项闭环、§14 矩阵测试全部补齐且真实），但 §3.1 冻结契约不可达是新的资金正确性 P0，且两个领域标签存在 over-claim；在 P0+P1 闭环、真实账单验证（BLOCKED: AUTHORIZATION_REQUIRED）解除之前，不得按方案 §16 宣称定价治理完成。

**交付形态备注**：本轮全部整改仍停留在未提交工作区（`git status` 407 项变更，HEAD 仍为 `c31d8b6f6` v1.9.48）。整改成果尚无提交粒度与回滚点，属于交付卫生风险而非方案符合性问题，但建议下一轮按 P0/P1/P2 分批提交。

---

## 8. 审计交付说明

- 本报告为第二轮独立审计最终稿；全程只读审计，未改动任何 WorkBuddy 开发的代码。
- 门禁证据均为本审计会话内实际执行的命令与原始输出（§5）。
- 整改优先级清单见 §7，供下一轮 WorkBuddy 整改与第三轮复审对照。
