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
| 1 | `CommitPricingSyncWithIdentity` 事务级 CAS 生产零调用；Uter.api 用三段分离写（Begin→Assert→Upsert→写身份）无事务无回读 | `channel_pricing_identity.go:250`（仅测试调用）、`uterapi_catalog.go:405,497,516` | 并发/身份轮换时旧任务可覆盖新价 |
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
- **Uter.api Claude-Basic（id=1367, type=64）**：上游 `/api/pricing` 46 个模型；库内 12 条价格行的模型全部仍在上游目录中（`db_models_missing_upstream=[]`）；上游分组倍率键含 `Claude-max` 等 12 组。
- **Uter Route 优特-精选（id=1380, type=65）**：上游 85 个模型；库内 85 条价格行与上游**完全对应**（`db_models_missing_upstream=[]`）；上游 `auto_groups=32`、`group_group_ratio` 6 组（default/vip/svip/…）。
- 结论：两个重点渠道的**模型目录真实性与授权可见性一致**（价格行未引用上游已下线模型）。此项为目录级验证，不等于逐商品价格数值验证（后者见 BLOCKED 的账单核对）。

### Phase 4 — 事务级 CAS 接入判定

- `CommitPricingSyncWithIdentity`（`service/channel_pricing_identity.go:250`）事务级 CAS 已实现并有完整单测（`round2_pricing_identity_test.go` 覆盖密钥轮换/分组变更/端点变更/旧版本拒绝/成功原子提交），但**生产链路零调用**；Uter.api 用 `AssertPricingIdentityCurrent`（`uterapi_catalog.go:405`）做写库前授权校验 + 每渠道锁串行化。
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
