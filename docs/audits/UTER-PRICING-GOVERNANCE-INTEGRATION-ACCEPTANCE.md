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

## C. 实际修改（进行中）

（随修复推进逐项填写：修改文件、函数、原因、修复前后行为、兼容性。）

## D–H. 渠道同步 / 价格真实性 / 定价页 / 测试 / 未完成项

（待修复与验收完成后逐项填写；当前均为 `NOT_EXECUTED`。）

---

## 阶段性结论

- Phase 0：完成（基线确认，无同步需求）。
- Phase 1：完成（三路审计 + 根因交叉验证）。
- Phase 2–19：见后续执行记录；未在本报告固化前不得声称完成。
