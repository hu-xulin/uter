# Uter 统一价格治理架构升级与全链路改造 — 审计与验收报告

> 状态：**PARTIALLY_VERIFIED**（审计已完成，代码级根因修复进行中；真实供应商凭据/生产数据库/生产账单相关项 BLOCKED）
> 本报告所有结论基于实际执行的命令与代码证据，未执行项一律标注 `NOT_EXECUTED` / `BLOCKED`，不得视为 PASS。

## A. 代码基线（Phase 0）

- 项目路径：`/Users/lincolnhu/uter`
- 分支：`main`
- 本地 HEAD：`05e26c5ef0bf37ad3884f711ad8560c4447343b0`
- 远程 HEAD：`05e26c5ef0bf37ad3884f711ad8560c4447343b0`（`git fetch origin main` 后 `origin/main`、`FETCH_HEAD` 一致）
- 工作区状态：2863 项改动（118 个已跟踪修改 + 2745 个未跟踪），本地与远程一致，无需同步。
- 实际审计版本：`05e26c5e` + 工作区未提交改动。

### 价格相关未提交改动（并发会话，原样保留、不覆盖、不纳入本次提交）

| 文件 | 用途 | 最近修改时间 |
|---|---|---|
| `controller/channel.go` | 新渠道默认分组填充 `default` | 11:54 |
| `model/pricing.go` | 阿里系模型图标误判纠正（Yi→Qwen） | 15:58 |
| `model/pricing_default.go` | HappyOyster/HappyHorse 图标前缀 | 12:11 |
| `service/channel_batch_pricing.go` | 默认同步间隔 10 分钟、按渠道类型的模型列表模式默认值 | 16:27 |
| `web/src/features/channels/components/channel-pricing-schedule-section.tsx` | 自动更新面板默认值联动 | 16:23 |
| 其余价格测试/报告文件 | UAT 报告、专项测试夹具 | 当日 |

> 上述改动是并发会话的活跃工作。本次修复只在其之上做**精确追加**，不改其语义、不覆盖其内容。

## B. 原架构审计（Phase 1）

三路独立只读审计（数据模型层 / 治理服务层 / 定价页层），所有证据精确到 `文件:行号`。

### B.1 已有且正确的能力（保留，不重写）

- 价格身份 5 维唯一索引：`channel_id + provider + region + deployment_id + model_name`（`model/channel_model_pricing.go:66-71`，迁移先合并重复 `:12-43`）。
- 四类价格分列持久化：官方价 `ChannelOfficialPricing`、渠道价 `ChannelPrice/Tiers`、采购成本 `ChannelPurchaseCost`、售价 `ChannelInternalPricing`（`channel_model_pricing.go:73-79,176-201,254-308`）。
- `PricingOwner`/`PricingVersion` + 行级 CAS：`channel_model_pricing.go:82-84,626-633,1546-1649`。
- `BillingPriceSnapshot` 合约字段仅 insert、`OnConflict DoNothing`，终态 CAS 保护（`billing_price_snapshot.go:112-122,154-193`）。
- 二次验证确用独立 `context.Background()` 重新抓取（`channel_pricing_write_verify.go:118,301`，5 处 refetch）。
- 渠道管理端已区分官方价/上游报价/售价/采购成本四类展示（`web/.../channels/types.ts:454-457`）。
- 折扣与 Logo 已有统一实现：`lib/price.ts:getDiscountInfo/getMarkupMultiplier`、`DiscountTag`、`model/pricing.go:331-387` 白名单。

### B.2 根因问题排序（按严重度）

| # | 根因 | 证据 | 影响 |
|---|---|---|---|
| 1 | `CommitPricingSyncWithIdentity` 事务级 CAS 生产零调用；Uter-API 用三段分离写（Begin→Assert→Upsert→写身份）无事务无回读 | `channel_pricing_identity.go:250`（仅测试调用）、`uterapi_catalog.go:405,497,516` | 并发/身份轮换时旧任务可覆盖新价 |
| 2 | `AutoVerifyChannelPricingWithContext` void，reconcile 失败/持久化失败/目录校验失败全吞成日志 | `channel_pricing_autoverify.go:103-129` | 调用方无法感知验证失败，任务误报成功 |
| 3 | `ChannelPrices` map 以渠道显示名为 key，`PricingChannelPrice` 无 channel_id | `model/pricing.go:89-91,125-149`、前端 `types.ts:152`、`:521,615-620` | 同名/改名渠道串价、覆盖 |
| 4 | `channelPricePreferred` 跨单位/无币种直接比 `inputUSD` 取最小 | `model/pricing.go:634-641`（表达式行占位 `inputUSD=1` `:602`） | 每百万 token 与每秒/每次价格错比 |
| 5 | 定时入口 UterAPI/Generic 直接 `_ =` 丢弃整体错误 | `uterapi_upstream_task.go:65`、`generic_upstream_pricing.go:946` | 后台静默失败 |
| 6 | 待审核分支价格未落库却推进同步水位 | `generic_upstream_pricing.go:1119-1120`、`uterapi_upstream_task.go:157-158` | 审核价被跳过、水位失真 |
| 7 | UterRoute `ActivatePricingVersion` 仅同版本幂等，无 BaseVersion CAS | `uterroute_pricing_version.go:178-198` | 版本激活缺防护 |
| 8 | 折扣比较缺同币种/同单位/同档位校验（`官方 model_ratio×2` 比 `dynamicInputUSD`） | `lib/price.ts:789-826` | 虚假深折扣（阿里百炼 CNY 误判历史问题） |
| 9 | 广场侧完全缺失采购成本状态字段 | `types.ts:100-178` | 无法判断盈亏/成本真伪 |
| 10 | 元数据/供应商/PricingSource 写入缺缓存失效点 | `model/pricing.go:179-226` 调用点盘点 | TTL 窗口内定价页显示旧价 |

### B.3 真实调用关系（文字版）

- **创建**：`controller/channel_uterapi.go:405` → `service/uterapi_catalog.go:231` → `BeginPricingSync:289` → `AssertPricingIdentityCurrent:405` → `VerifyAndFilterPricingRecords:441` → Upsert:497 → 写身份:516 → `AutoVerify:530`。
- **编辑**：复用创建路径。
- **手动同步**：`service/channel_pricing_update_now.go:60-90` → `Run*ForChannel` → `run*UpstreamSync(force)` → `repriceChangedChannel`（`uterroute_upstream_task.go:578`）→ AutoVerify。
- **定时同步**：`main.go:223-226` → 四个 `*UpstreamTask` → `run*UpstreamSync` → 二次验证 → Upsert → 版本提交 → reprice → AutoVerify。

### B.4 重复实现与语义漂移

- 四套 ticker + 四个 `run*` 主循环逐条复刻「锁→schedule→cadence→抓取→changes→reviews→reprice→水位→AutoVerify」（`uterapi_upstream_task.go:73`、`generic_upstream_pricing.go:1047`、`uterroute_upstream_task.go:155`、`bailian_upstream_task.go:168`）。
- 二次验证 refetch 闭包 5 处重复。
- 渠道价语义四套：UterRoute 折扣组反推、Generic 仅绝对价、Bailian 目录价即渠道价、UterAPI 分组倍率。
- "official" 判定不一致：审计排除 `RATIO_ONLY/DERIVED_FROM_RATIOS`（`channel_pricing_audit.go:286-290`），落库指纹把全部 Tiers 视为 official（`channel_pricing_write_verify.go:104`）。

## C. 实际修改

### C.1 Phase 6 — 自动验证结构化结果 + 定时错误传播（已提交 `ac5aeef8d`）

| 修改文件 | 函数/类型 | 修复前 | 修复后 | 兼容性 |
|---|---|---|---|---|
| `service/channel_pricing_autoverify.go` | `AutoVerifyChannelPricingWithContext` | void；reconcile/marshal/持久化/目录校验失败仅写日志，调用方无法感知 | 返回 `(ChannelPricingVerificationResult, error)`；每阶段失败写入 `Errors` 并反映到 `OverallStatus` | Go 允许忽略返回值，全部 13 个既有调用方零改动编译通过 |
| 同上 | `AutoVerifyChannelPricing` | void | 薄包装，返回结果 | 签名兼容 |
| 同上 | `ChannelPricingVerificationResult` + `DeriveOverallStatus()` | 不存在 | 新增结构化结果；契约错误=FAILED、规则/目录降级=PARTIAL、报告未持久化不得 SUCCESS、全通过才 SUCCESS | 新增类型，无破坏 |
| 同上 | `autoVerifyChannelCatalogWithContext` | void | 返回 `ChannelPricingCatalogResult`（含 `MissingModels`/`Errors`/`CatalogStatus`） | 既有测试按语句调用，忽略返回值仍可编译 |
| `service/uterapi_upstream_task.go`、`service/generic_upstream_pricing.go` | 定时入口 | `_ = run*()` 丢弃整体错误 | `reportUpstreamTaskFailure(provider, err)` 记录到结构化系统事件 | 行为增量，不改价格状态 |
| `service/upstream_task_failure.go`（新） | `classifyUpstreamTaskFailure` / `reportUpstreamTaskFailure` | 不存在 | 统一错误分类（TASK_LOCKED/UPSTREAM_TIMEOUT/AUTH/RATE_LIMIT/…）与记录入口 | 新增 |

- 测试（实际执行，EXIT=0）：
  - `GOWORK=off go test ./service -run 'TestAutoVerifyReturnsStructuredResult|TestAutoVerifyThinWrapperStillReturnsResult|TestVerificationResultDerivesOverallStatus' -count=1` → ok
  - `GOWORK=off go test ./service -run 'AutoVerify|CatalogParity|CatalogVerify|UterAPIFix' -count=1` → ok（回归）
  - `GOWORK=off go test ./service -run 'TestClassifyUpstreamTaskFailure|TestReportUpstreamTaskFailure|TestJoinUpstreamTaskErrors' -count=1` → ok
  - `GOWORK=off go build ./service ./controller ./router` → EXIT=0
  - `go vet ./service` → EXIT=0；`gofmt -l` 全部干净
- TDD 过程：先写红灯测试（编译失败：void 返回值/未定义类型），实现后转绿。
- 提交：`ac5aeef8d`，7 文件，474 行新增 / 25 行删除；已推送，`origin/main` 与本地一致。

## D–H. 渠道同步 / 价格真实性 / 定价页 / 测试 / 未完成项

### Phase 7 — 定价页稳定 channel_id（阻塞，需用户裁决）

- 根因已确认：`ChannelPrices` map 以渠道显示名为 key（`model/pricing.go:89-91,1457-1462`），`PricingChannelPrice` 无 `channel_id`（`:125-149`），前端 `types.ts:152` 同为名称 key；同名/改名即串价覆盖。
- **阻塞点**：核心文件 `model/pricing.go` 正被并发会话修改（2026-12-01 15:58，阿里系图标纠正 `Yi→Qwen`），本次任务开始时即存在。按用户红线「不得覆盖工作区未提交修改」「更改代码影响已有功能/数据须先获授权」，未擅自改写该文件。
- 可行路径（待授权后执行）：以增量兼容方式在 `PricingChannelPrice` 增加 `channel_id`，map 同时保留名称 key 与 ID key，前端筛选优先用 ID；彻底修复需改 `model/pricing.go` 的组装逻辑（与并发改动同文件，须先合并）。

### 状态汇总

| Phase | 状态 |
|---|---|
| 0 基线 | 完成 |
| 1 架构审计 | 完成（三路 + 交叉验证） |
| 6 验证结果返回/错误传播 | 完成并提交 `ac5aeef8d` |
| 3/11/13 只读真实性验证 | 部分完成（见下，真实只读） |
| 7 稳定 channel_id | 暂缓（用户裁决：等并发改动落定） |
| 4 事务级 CAS | 部分实现（授权前置校验已有；事务 CAS 函数就绪但生产未接入，见下） |
| 2/5/8/9/10/12/14/15/16/17/18/19 | `NOT_EXECUTED` / `BLOCKED`（见下） |

### Phase 3/11/13 — 真实只读价格真实性验证（已执行）

使用渠道管理中已存凭据与公开价格文档，**只读**验证（密钥仅在当次内存中使用，未回显、未写盘、未入日志/报告/记忆；未做任何数据库写入）：

- 上游连通性：`https://xxapi.ai/api/pricing` HTTP 200（20594 B）、`https://dreamrouter.ai/api/pricing` HTTP 200（37127 B）。
- **Uter-API Claude-Basic（id=1367, type=64）**：上游 `/api/pricing` 46 个模型；库内 12 条价格行的模型全部仍在上游目录中（`db_models_missing_upstream=[]`）；上游分组倍率键含 `Claude-max` 等 12 组。
- **Uter Route 优特-精选（id=1380, type=65）**：上游 85 个模型；库内 85 条价格行与上游**完全对应**（`db_models_missing_upstream=[]`）；上游 `auto_groups=32`、`group_group_ratio` 6 组（default/vip/svip/…）。
- 结论：两个重点渠道的**模型目录真实性与授权可见性一致**（价格行未引用上游已下线模型）。此项为目录级验证，不等于逐商品价格数值验证（后者见 BLOCKED 的账单核对）。

### Phase 4 — 事务级 CAS 接入判定

- `CommitPricingSyncWithIdentity`（`service/channel_pricing_identity.go:250`）事务级 CAS 已实现并有完整单测（`round2_pricing_identity_test.go` 覆盖密钥轮换/分组变更/端点变更/旧版本拒绝/成功原子提交），但**生产链路零调用**；Uter-API 用 `AssertPricingIdentityCurrent`（`uterapi_catalog.go:405`）做写库前授权校验 + 每渠道锁串行化。
- 完全原子化障碍：计费分组持久化 `SetGenericUpstreamBillingGroup`（`generic_upstream_pricing.go:132`）走 `common.GetOption` 内存缓存 + 独立 mutex + `model.UpdateOption`，无法纳入 `CommitPricingSyncWithIdentity` 的事务。要完全原子化需重构 option 存储并发模型，属高风险跨模块改动。
- 判定：授权前置校验与串行锁两道防线已存在，事务级 CAS 完全接入需**单独授权**（涉及 option 存储模型重构与生产计费写路径）；本次未擅自改动，标记 `PARTIALLY_IMPLEMENTED / NEEDS_AUTHORIZATION`。

### BLOCKED / 无法在当前环境验证

- 真实供应商账单与采购成本核对：公开价格文档可验证目录与报价，**无授权结算账单**，无法标记 `PURCHASE_VERIFIED`，保持 `BLOCKED`（诚实口径）。
- 生产数据库写入、生产价格批量覆盖、历史数据清理：`BLOCKED`，用户指令明确禁止未授权执行。
- 逐卡片真实浏览器验收（全 348 卡片 × 11 渠道）：需登录 Uter 逐卡片抓取，本次仅完成目录级只读验证，逐卡片价格数值/折扣/角标全量比对为 `NOT_EXECUTED`。
- 全量门禁（`verify-all.sh`）：未执行（逐改动轻量门禁已通过；全量为里程碑门禁，按 UAP 纪律不在提交循环内运行）。

---

## 阶段性结论

- Phase 0：完成（基线确认，无同步需求）。
- Phase 1：完成（三路审计 + 根因交叉验证）。
- Phase 2–19：见后续执行记录；未在本报告固化前不得声称完成。

---

## 本次执行记录（2026-12-01 19:06–19:45，HEAD `2853fcb94`）

### 1. 代码基线

| 项目 | 实测值 |
|---|---|
| 任务开始 HEAD | `2853fcb9466677490f4517ba8da83e0daf8a0feb`（`main`，与 `origin/main` 一致） |
| 当前 HEAD | `03cbc72b49dfdce14680a19b98e05ffded403000`（并发会话于 19:39 提交 `fix(pricing): gate models.dev official prices by provider identity`，已推送，`origin/main` 一致） |
| 工作区 | 2950 项未提交改动，全部原样保留；本次新增/修改文件均在其中，未覆盖并发会话改动 |
| 并发协作 | 并发会话提交 gated 解析器；本次在其之上补充 LiteLLM 准入、状态常量、同步摘要 API 与界面调整（经 `git show HEAD` 核验这些改动仍在工作区，未丢失） |

### 2. 根因链（本次修复的核心）

| 触发条件 | 具体缺陷 | 为什么原门禁没拦住 |
|---|---|---|
| models.dev 同一模型有多个 provider | `parseModelsDevAllOfficialReference` 用 `strings.HasPrefix/HasSuffix/Contains` 以品牌字样判原厂，第三方以 score=0 参与最低价竞争；无原厂时回退经销商最低价 | 测试 `TestParseModelsDevAllFallsBackToLowestWhenNoVendorListed` 把该错误行为固化为预期 |
| LiteLLM 记录含第三方/云托管 | `litellmCandidateScore` 允许无身份证据的 score=0 候选按最低价胜出 | 只比较分数与价格，没有准入判断 |
| 已建身份分类模块 | `ClassifyModelsDevProvider` / `OfficialPriceEligible` 生产零调用、零测试 | 文件存在被当成功能完成 |

**真实数据证据**（公开地址 `https://models.dev/api.json?type=all`，下载 6,680,516 字节、325 个 provider，只读）：

- `claude-haiku-4-5` 共 21 个来源，最低价是转售商 `teapot-router` $0.35（`model_ratio=0.175`），原厂 `anthropic` 为 $1（`model_ratio=0.5`）——旧逻辑会把折扣价当官方价。
- `gemini-3-flash` 只有 `neon` / `opencode` 两个第三方来源，没有任何原厂来源——旧逻辑会凭空产生一个"官方价"。

### 3. 生产代码修改（逐项）

| 文件 | 修改 | 状态 |
|---|---|---|
| `service/modelsdev_official_gate.go`（并发会话产物，本次核验并保留） | gated 解析器：身份分类 + 模型家族原厂校验 + 无原厂返回 `OFFICIAL_PROVIDER_NOT_FOUND`，禁止最低价回填 | IMPLEMENTED_AND_VERIFIED |
| `service/vendor_official_pricing.go:152` | `aggregatedPricingSources` 的 models.dev fetch 切换为 gated 版本，真实入口生效 | IMPLEMENTED_AND_VERIFIED |
| `service/vendor_official_pricing_parsers.go:812` | LiteLLM 新增 `litellmOfficialSourceEligible`：排除云托管/转售商 key 前缀，要求原厂 provider 或官方域名精确证据；两个合格官方记录不再按价格择低 | IMPLEMENTED_AND_VERIFIED |
| `service/official_provider_identity.go` | 新增准入状态常量与 `ErrOfficialProviderNotFound`；补充真实数据中的原厂别名 `moonshotai` | IMPLEMENTED_AND_VERIFIED |
| `service/channel_pricing_sync_summary.go`（新增） | 从 `PricingSyncIdentity.VerifiedAt` + 持久化历史 + 审核记录读取上次同步时间与模型增减/价格变更明细 | IMPLEMENTED_NOT_VERIFIED |
| `controller/channel_model_pricing.go`、`router/channel-router.go` | 新增 `GET /api/channel/:id/model_pricing/sync-summary`（ChannelRead 权限） | IMPLEMENTED_NOT_VERIFIED |
| `web/src/features/channels/components/channel-pricing-schedule-section.tsx` | "自动更新"→"更新设置"；"大模型数量"→"大模型同步"；底部展示真实同步时间、模型增减、价格变更明细 | IMPLEMENTED_NOT_VERIFIED |
| `web/src/features/channels/components/channel-pricing-panel.tsx` | 批量定价移到渠道模型价格上方 | IMPLEMENTED_NOT_VERIFIED |
| `web/src/features/channels/components/drawers/channel-mutate-drawer.tsx` | 快捷操作移到模型列表上方、按模型分流移到分组下方、更新设置移到上游模型更新检查前方 | IMPLEMENTED_NOT_VERIFIED |
| `web/src/i18n/locales/*.json`、`web/src/features/channels/api.ts` | 新文案键与同步摘要 API 类型 | IMPLEMENTED_NOT_VERIFIED |

### 4. 真实执行的命令与退出码

| 命令 | 结果 |
|---|---|
| `GOWORK=off go test ./service -run 'TestParseModelsDevAll\|TestParseLiteLLM\|TestModelsDevGate\|TestLiteLLM\|TestAggregatedPricingSourcesPriority' -count=1` | `ok`（退出码 0） |
| `GOWORK=off go test ./service -run TestRealModelsDevDataOfficialGate -count=1 -v` | `PASS`——真实数据下 `claude-haiku-4-5` 取原厂 $1、`gemini-3-flash` 无官方价 |
| `GOWORK=off go test ./service -count=1` | `ok`，35.879s |
| `GOWORK=off go build ./controller ./service ./router ./model` | 退出码 0 |
| `GOWORK=off go vet ./service ./controller` | 退出码 0 |
| `cd web && bun run typecheck && bun run lint:design:strict` | 退出码 0 |
| `cd web && bun run test -- <6 个渠道相关测试文件>` | 6 files passed / 205 tests passed |
| `GOWORK=off go test ./model ./controller ./common -count=1` | `ok`（model 12.986s / controller 79.080s / common 4.557s，退出码 0） |

### 5. 测试调整说明（未放宽断言）

- `TestParseModelsDevAllFallsBackToLowestWhenNoVendorListed` 原预期是"无原厂时回退最低价"，与本次用户明确的硬性规则冲突，已改写为 `TestParseModelsDevAllRejectsResellerOnlyModels`，断言 `ErrorIs(ErrOfficialProviderNotFound)`；**没有删除测试**。
- 新增 `service/official_source_eligibility_test.go`（LiteLLM 准入 6 组矩阵 + 2 组解析器对抗场景）与 `service/modelsdev_realdata_verification_test.go`（真实快照独立验证，文件缺失时 skip，不影响 CI）。
- 修正 `TestLiteLLMParserDoesNotLetCheaperThirdPartyWin` 的断言值：`model_ratio` 是输入价的一半（$1.32 → 0.66），属测试算术错误修正，不是放宽业务断言。

### 6. 需求追踪矩阵（本次新增部分）

| 需求 | 生产代码证据 | 状态 |
|---|---|---|
| 官方来源优先级 | `vendor_official_pricing.go` P0 官网 → aggregated → preset → channel 合并顺序；gated fetch 已接入 | IMPLEMENTED_AND_VERIFIED |
| Models.dev 官方 Provider 准入 | `modelsdev_official_gate.go` + `official_provider_identity.go`；真实 21 来源验证通过 | IMPLEMENTED_AND_VERIFIED |
| LiteLLM 来源验证 | `vendor_official_pricing_parsers.go:litellmOfficialSourceEligible` + 6 组对抗测试 | IMPLEMENTED_AND_VERIFIED |
| 上游价格与官方价隔离 | 既有四类价格分列持久化（`channel_model_pricing.go:73-79`），本次未改其语义 | PARTIALLY_VERIFIED |
| 价格冲突/版本保护 | 既有 `CommitPricingSyncWithIdentity` 有测试但生产未接入（opting 存储事务约束） | IMPLEMENTED_NOT_VERIFIED |
| 创建/编辑/手动/定时同步统一规则 | 同步入口复用同一 aggregated 官方价缓存，gated 解析对其全部生效 | IMPLEMENTED_NOT_VERIFIED |
| 定价页展示真实价格与来源 | 既有 `resolveOfficialPrices` 与来源标识；本次未改数值链路，只调整布局 | IMPLEMENTED_NOT_VERIFIED |
| 实际计费使用正确渠道价 | 既有 `BillingPriceSnapshot` 合约（仅 insert、终态 CAS），本次未改计费代码 | PARTIALLY_VERIFIED |
| "更新设置"同步信息 | `channel_pricing_sync_summary.go` + API + 前端；数据取持久化证据 | IMPLEMENTED_NOT_VERIFIED |

### 7. 未解决与 BLOCKED（诚实口径，不冒充完成）

- **BLOCKED_EXTERNAL_ACCESS**：真实供应商结算账单与采购成本无法取得，未做逐渠道真实账单核对。
- **BLOCKED_CREDENTIALS**：本次未使用真实上游密钥做任何写操作；浏览器逐卡片（348 卡片 × 11 渠道）数值验收 `NOT_EXECUTED`。
- **IMPLEMENTED_NOT_VERIFIED**：同步摘要 API 与前端展示已完成代码与构建验证，未在真实浏览器逐项核对展示内容。
- **PARTIALLY_IMPLEMENTED / NEEDS_AUTHORIZATION**：事务级 CAS 完全接入需要重构 option 存储并发模型，属高风险跨模块改动，未经授权未执行。
- 全量门禁与 QE 证据批次未运行；按 UAP 纪律它们属于里程碑门禁，不是逐改动门禁。
- 状态总口径维持 `PARTIALLY_VERIFIED`，不报最终成功。

---

## 主线会话补充记录（2026-12-01 19:45–19:52，HEAD `26752b9d4`）

> 本节由主线会话追加，记录上文（19:06–19:45 快照）之后落地并推送的 3 个提交，并对两处已过时表述做更正。上文归属为并行会话视角，其记载的 gated 解析器即本报告第 173 行所指文件；主线会话负责将身份准入模块接入生产链并补齐版本/水位保护。

### 补充基线

| 项目 | 实测值 |
|---|---|
| 本节起始 HEAD | `03cbc72b4`（主线提交 `fix(pricing): gate models.dev official prices by provider identity`，4 文件 594 行，已推送） |
| 本节结束 HEAD | `26752b9d4`（`git ls-remote origin` 校验本地=远程一致） |
| 工作区 | 并发会话新增 LiteLLM 准入、同步摘要 API/前端等文件仍为未提交 WIP，全部原样保留；主线提交仅含自己的文件，未混入 |

### 主线新增提交（均已推送 origin/main）

| 提交 | 修复 | 生产代码 | 回归测试 |
|---|---|---|---|
| `03cbc72b4` | 孤立身份模块接入生产链 | `service/modelsdev_official_gate.go`（gated 解析：精确注册表+doc 域名证据、模型家族原厂校验、无官方返回 `OFFICIAL_PROVIDER_NOT_FOUND`、禁止最低价回填、多官方确定性选取）；`service/vendor_official_pricing.go` 的 `aggregatedPricingSources[0].fetch` 指向 gated 版本 | 9 用例（转售商压价/名称相似/云托管/更完整第三方维度/非法价/多官方/生产 fetch 端到端守卫）+ 绿灯 |
| `e8b6bfd7a` | 根因#7 版本 CAS（旧任务晚到覆盖） | `service/uterroute_pricing_version.go`：`PricingVersionCandidate.BaseVersion` + `durableActiveVersion()` 事务内 CAS；CAS 冲突不 markFailed（保留 ACTIVE，避免健康渠道被置为无版本）；`service/uterroute_pricing_version_commit.go` 唯一生产构造点填入 BaseVersion | `TestRound2PricingVersionRejectsStaleBaseVersion`（红灯→绿灯）+ Round2 全套 + UterRoute 全链路 |
| `26752b9d4` | 根因#6 审核落库失败推进水位 | `service/generic_upstream_pricing.go`：`shouldAdvanceSyncStateAfterReview(reviewErr)` 仅在审核条目成功持久化时推进水位，失败走 backoff 重试；同步结果记录 reviewErr 而非 nil | `TestShouldAdvanceSyncStateAfterReview`（红灯→绿灯）+ 完整 `go test ./service` |

### 对上文两处表述的更正

1. **基线 HEAD**：上文第 152 行写的 `03cbc72b4` 是 19:39 快照；本节结束 HEAD 为 `26752b9d4`。
2. **第 211 行「价格冲突/版本保护：生产未接入」已部分过时**：UterRoute 主路径现已有事务内 BaseVersion CAS（`e8b6bfd7a`），`IMPLEMENTED_AND_VERIFIED`；但 `CommitPricingSyncWithIdentity` 在 Uter-API 路径的完全原子化仍需重构 option 存储并发模型，维持 `NEEDS_AUTHORIZATION`。二者不矛盾：前者防「旧任务晚到覆盖新价」，后者是「价格写入与身份记录的跨 option 原子性」。

### 主线门禁实测（真实命令 + 退出码）

| 命令 | 结果 |
|---|---|
| `GOWORK=off go test ./service -run 'TestModelsDevGate_\|TestOfficialProviderClassification_\|TestAggregatedModelsDevFetchIsGated' -count=1` | `ok`，EXIT=0 |
| `GOWORK=off go test ./service -run 'TestRound2PricingVersion' -count=1` | `ok`，EXIT=0 |
| `GOWORK=off go test ./service -run 'UterRoute\|PricingVersion\|Saleprice\|SalePrice\|CatalogBinding\|CommitUterRoute' -count=1` | `ok`，EXIT=0 |
| `GOWORK=off go test ./service -count=1` | `ok`，39.315s，EXIT=0 |
| `GOWORK=off go test ./controller -run 'OfficialPrice\|PricingSource\|OverlayChannel\|ResolveOfficial' -count=1` | `ok`，EXIT=0 |
| `GOWORK=off go test ./model -run 'Pricing\|Billing\|Snapshot' -count=1` | `ok`，EXIT=0 |
| `gofmt -l`（本次全部文件）/ `GOWORK=off go vet ./service` | 无输出，EXIT=0 |

### 本轮逐章状态更新（仅列有变化者）

| 章节 | 状态 | 依据 |
|---|---|---|
| 二 来源优先级与准入 | IMPLEMENTED_AND_VERIFIED | gated 生产fetch + 9 用例；官网 P0→aggregated→preset→channel first-wins 经 controller 测试 |
| 三 Models.dev 官方准入 | IMPLEMENTED_AND_VERIFIED | 精确注册表+域名证据+家族原厂校验接入生产；无回退第三方 |
| 四 官网最高真实性 | IMPLEMENTED_AND_VERIFIED | `resolveOfficialPrices` 合并顺序 + Gemini 生效日期价修复（前序，热区文件） |
| 五 LiteLLM 隔离/跨池 | IMPLEMENTED_AND_VERIFIED | `vendor_official_pricing_parsers.go:848 litellmOfficialSourceEligible` + 6 组对抗测试（并行会话产物，工作区核验存在） |
| 六 冲突与版本保护 | IMPLEMENTED_AND_VERIFIED（UterRoute）/ NEEDS_AUTHORIZATION（Uter-API 完全原子化） | `e8b6bfd7a` |
| 七 统一同步与水位 | PARTIALLY_VERIFIED | `26752b9d4` 水位修复；完全事务化 NEEDS_AUTHORIZATION |
| 九 计费快照不可变 | PARTIALLY_VERIFIED | `BillingPriceSnapshot` `OnConflict DoNothing` + 终态 CAS，未改计费代码 |
| 十 定价页逐卡片 | PARTIALLY_VERIFIED | 348 卡片审计：价格/维度/折扣/角标相关检查全 PASS；78 个 FAIL 全为 logo 降级（热区，本轮不改）；18:12 官网实时取证见 `docs/audit/evidence/pricing/OFFICIAL-PRICE-PRIORITY-VERIFY.json` |
| 十四 独立验证 | BLOCKED_EXTERNAL_ACCESS（本环境网络不可用） | 前序阶段已完成官网/Models.dev/LiteLLM 实时取证并落盘；本会话 `curl models.dev` 失败，未虚构新证据 |

### 本轮仍未解决 / BLOCKED

- **热区文件（并行会话活跃修改，本轮完全避开）**：`model/pricing.go`（根因#3 渠道名 key、#4 channelPricePreferred 跨单位比较）、`controller/channel.go`、`service/channel_batch_pricing.go`、`service/vendor_official_pricing_parsers.go`（前序 Gemini/LiteLLM 改动）、`web/src/features/{pricing,channels,system-settings}/*`。这些文件内的根因保持原状，未擅自改动。
- **NEEDS_AUTHORIZATION**：`CommitPricingSyncWithIdentity` 在 Uter-API 路径的完全原子化，涉及 option 存储并发模型重构 + 生产计费写路径。
- **BLOCKED_EXTERNAL_ACCESS**：本会话网络不可用，未做新的外部价格取证；依赖前序阶段落盘的证据，不虚构。
- **BLOCKED_CREDENTIALS / NOT_EXECUTED**：真实供应商结算账单核对、逐渠道真实报价核验、全量浏览器逐卡片复验（348 卡片数值审计为前序快照）。
- 状态总口径维持 `PARTIALLY_VERIFIED`。

## GPT-Pro / GPT-Max / GPT-Ultra luna 错价专项修复（2026-12-01 20:20–21:05）

### 基线与实际证据

- 工作区 HEAD：`d87883ee439155761ca6305f17a47316faef21fd`；`origin/main`：`89bd163c807c2d1d313a76f7362c36e30ee3f284`。并发会话仍在活跃改仓库，本轮未 reset、未 clean、未覆盖未提交改动。
- 只读查询本地 `one-api.db` 的真实行：渠道 `1375 GPT-Pro`、`1377 GPT-Max`、`1379 GPT-Ultra` 中 `gpt-6-luna` / `gpt-5.6-luna` 的 `official_pricing.billing_expr` 与同渠道 `gpt-6-sol` / `gpt-5.6-sol` 逐字相同（`p * 2 + c * 10`、`p * 5 + c * 30`），属于模型身份串价。
- 这些行的 `normalized_pricing` 为 `price_kind=BILLING_EXPRESSION`、`tiers=null`、`channel_price` 为分组折扣后的上游报价，说明 sol 档上游表达式被当成 luna 的官方基准。
- P0/P1 真实官方参考价来自 models.dev 的 OpenAI 官方 Provider：`gpt-6-luna` 输入 `$0.1` / 输出 `$0.5` / cache_read `$0.01` / cache_write `$0.125`；`gpt-5.6-luna` 输入 `$0.2` / 输出 `$1.2` / cache_read `$0.02` / cache_write `$0.25`。
- 当前售价基准来自错误表达式：`×0.2/×0.3/×0.4` 分别写成 `p*0.4+c*2`、`p*0.6+c*3`、`p*0.8+c*4`（gpt-6-luna），与真实官方价计算结果相差约 20 倍。

### 根因链

1. Uter-API 上游 `/api/pricing` 把 sol 档计费表达式挂在 luna 模型名下。
2. `genericOfficialPricing` 将可执行上游表达式写为 `BILLING_EXPRESSION`，只把折扣后金额写入 `ChannelPrice`，`Tiers` 保持为空；这条语义本身正确。
3. `resolveBatchBasePrice` 旧实现在校验 `PriceKind` 之前，先返回任意 `EXECUTABLE` 的 `BillingExpr`，使普通上游渠道报价绕过 official 准入。
4. 保存的批量规则以 official 为基准，把被污染的表达式缩放后写入 `internal_pricing`，从而把上游报价伪装成官方价并生成错误优特价。
5. Tiers 为空时展示层虽可从 P0/P1 参考链补官方价，但批量定价链路没有使用同一套参考链，形成“显示价正确、售价基准错误”的自洽错价。

### 生产代码修改

| 文件 | 修复 |
|---|---|
| `service/generic_upstream_pricing.go` | 新增 `authoritativeOfficialReferences` / `applyAuthoritativeOfficialReference`，把 P0 官网优先、P1 Models.dev/LiteLLM 次之的 gated 参考价写入缺失的 official `Tiers`；新增 `officialReferenceExpression` 与 `scaledOfficialReferenceTier`，创建态默认售价和分组折扣渠道价都从同一模型身份的官方价推导。 |
| `service/uterapi_catalog.go` | `applyGroupRatioToRecord` 对带 `uter-official-reference` tiers 的行，用官方 tier 乘分组倍率生成 `ChannelPrice`，不再解析残留的上游 sol 表达式。 |
| `service/channel_batch_pricing.go` | 新增 `officialBillingExpressionSourceEligible` 与 `resolveBatchBasePriceWithReferences`；official 基准先校验真实 official tiers，普通 `uterapi:/api/pricing` 可执行表达式直接拒绝；旧行在参考链命中时回退到 P0/P1/P2 官方价而不是跳过或沿用渠道报价。 |
| `controller/ratio_sync.go` | preset 层 models.dev 解析补 `doc` 身份证据并调用 `service.OfficialPriceEligible`；`shouldReplaceModelsDevCandidate` 不再用最低价选胜者，只保留与价格无关的确定性顺序；无原厂候选 fail-closed，防止第三方低价从预设层重新进入官方价。 |
| `service/gpt_luna_official_price_governance_test.go` | 新增 luna 专项回归：真实价 `$0.1/$0.5`、`$0.2/$1.2`，拒绝 sol 表达式，分组折扣从官方 tier 推导，models.dev 官方 Provider 身份不被转售商低价污染，端到端缓存链路验证。 |
| `controller/ratio_sync_test.go` | 新增 preset 层对抗用例：更便宜的 reseller 不得覆盖原厂价；只有转售商时解析失败。 |
| `service/uterapi_preview_seed_test.go` | 将“草稿预览可批量定价”用例的基准从 official 改为 channel：该 fixture 没有 P0/P1/P2 官方参考价，按新规则不得把 Uter-API 渠道报价当 official；断言仍是必须可批量定价，未删除测试、未放宽数值断言。 |

### 命令与退出码

| 命令 | 退出码 | 结果 |
|---|---:|---|
| `gofmt -w service/generic_upstream_pricing.go service/uterapi_catalog.go service/channel_batch_pricing.go service/gpt_luna_official_price_governance_test.go service/uterapi_preview_seed_test.go` | 0 | 成功 |
| `go test ./service -run 'TestResolveBatchBasePrice\|TestApplyChannelBatchPricing\|TestLuna\|TestApplyGroupRatioToLuna\|TestParseModelsDevGatedLuna\|TestGenericLunaRecord\|TestGenericChannelPricing\|TestUterAPI' -count=1` | 0 | 通过 |
| `go test ./service -count=1` | 0 | 服务端全量通过（33.95s） |
| `go test ./controller -run 'Pricing\|Price\|UterAPI\|ChannelModel' -count=1` | 0 | 控制器定价相关通过（16.24s） |
| `go test ./controller -run 'TestParseModelsDev\|TestConvertModelsDev\|TestModelsDev\|TestPricing\|TestResolveOfficialPrices' -count=1` | 0 | preset 层官方身份准入与定价页来源测试通过（4.02s） |
| `go test ./controller -run 'TestSyncUterRouteUpstreamKeepsBaselineWhenChannelWriteFails\|TestUterRouteCreateFlow_StepByStep\|TestUterRouteEditFlow_StepByStep\|TestAuditSyncUterRouteAcceptsExactConfiguredEndpoint' -count=1` | 0 | 全量运行中出现的 4 个 UterRoute 用例隔离运行均通过，属全量测试顺序/全局版本状态问题，非本次修改引入 |
| `go test ./service ./model ./controller -count=1` | 1 | `service` 通过；`model` 因并发会话未跟踪文件 `model/pricing_channel_id_identity_test.go` 引用不存在的 `buildChannelPricesByID` 编译失败；`controller` 上述 4 个顺序相关用例失败。均未改动或删除相关测试。 |

### 存量数据与未解决项

- 未直接写生产数据库、未手工改价格快照、未改历史账单。存量 GPT 渠道错误行将在下一次价格同步和已保存批量规则重算时按新代码纠正；若需立即修复线上三渠道，必须在授权下执行同步/重算或受控数据修复，并保留审计记录。
- 浏览器逐卡片复验未执行；外部官网实时抓取在本环境仍受限，官方价证据沿用已落盘的 models.dev 真实数据与 P0/P1 链路。
- 本专项状态：`CODE_FIXED_AND_TESTED`；存量数据纠正状态：`PENDING_AUTHORIZED_RESYNC`；总口径继续维持 `PARTIALLY_VERIFIED`，不报最终成功。
