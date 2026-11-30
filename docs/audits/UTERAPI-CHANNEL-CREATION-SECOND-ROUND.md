# Uter.api 渠道创建第二轮生产级专项审计

- 审计日期：2026-11-30
- 审计参考基线：`3d24a1bff002c97a4c3bbd7e1fd9411aacadd294`（用户指定）
- 实际执行 HEAD：`8421ea09f6b195ca81b2f86819dfedcd62dc0c90`（`origin/main` 同 SHA）
- 说明：审计期间有并发会话持续提交（HEAD 从 `3d24a1bb` 依次前移到 `684e0affa`、`8421ea09f`）。本轮以实际 HEAD 为准，未强制回退参考基线。
- 分支：`main`；未建分支、未切换、未 reset、未 force push。
- 工作区：存在大量并发会话未提交改动与数据库备份文件；本轮全部保留，未暂存、未覆盖、未删除。
- 提交状态：本轮**未提交、未推送**（用户纪律第 11 条）。
- 执行边界：未连接生产数据库、未真实扣费/退款、未生产部署；全部代码级与隔离测试。
- 状态：`PARTIALLY_VERIFIED`。真实上游与计费闭环未在本轮完成，不得宣称生产就绪。

## 1. 审计范围与调用链

### 1.1 专用创建入口

`CreateUterAPIChannels`（`controller/channel_uterapi.go:152`）：

```
ShouldBindJSON + group 默认 default（:154-158）
→ req.Status 丢弃（:166，禁止绕过验证启用）
→ uterapiBaseURL()（:168 → UterAPIEffectiveBaseURL()）
→ SubscriptionChannelProviderCredentials() + resolveUterAPICreateSlotsWithSkipped（:181-182）
→ discoverUterAPIModels 逐 Key 取交集（:201）
→ AuthorizedUterAPIModels 按 enable_groups 授权（:209）
→ requestedUterAPIModels 查环与授权（:222）
→ 凭据合并 + validateChannel（:261-270）
→ model.BatchInsertChannelsAsDisabled（:279，单事务禁用落库+abilities）
→ SyncUterAPIChannelPricing（:295 → service/uterapi_catalog.go:231）
   → syncUterAPIChannelPricing
     → acquireChannelPricingSyncLock（:266）
     → fetchUterAPIAuthorizedCatalog / RefreshCatalog（:285-294）
     → 重新校验分组授权（:316-346）
     → GenericChannelPricingRecordsWithMapping（:368）
     → applyGroupRatioToRecord（:384）→ applyUterAPICreditExchangeRate（:391）
     → model.UpsertChannelOfficialPricing（:425）
     → 【本轮新增】版本身份 CAS 守卫与记录（见 §3.1）
     → AutoVerifyChannelPricingWithContext（:411/459）
→ unbillableChannelModels（:326）
→ ActivateVerifiedUterAPIChannel（:338，单事务 status+settings+abilities）
```

### 1.2 通用创建入口

`AddChannel`（`controller/channel.go:921`）对 type=64：

```
applyChannelProviderCredentialsDetailed（:947，系统 APIURL 强制覆盖）
→ status=Pending（:987）
→ model.BatchInsertChannelsAsDisabled 同类入口（:1075）
→ resolveGenericUterAPIUpstreamGroup（:1110，缺失 fail-closed 保持禁用）
→ 异步 syncUterAPIPricingAfterGenericCreate（:1117 → channel_uterapi.go:383）
   → SetGenericUpstreamBillingGroup + SyncUterAPIChannelPricing + 激活（:396/424）
```

### 1.3 编辑入口

`UpdateChannel`（`controller/channel.go:1385`）：type=64 保留托管 BaseURL（:1620），`uterAPIPricingInputsChanged`（:1630）→ 强制 status=0 + 禁 abilities（:1696-1700）→ 异步 `syncUterAPIPricingAfterEdit`（:1703 → channel_uterapi.go:481）重新验证后恢复。

### 1.4 定时同步

`UterAPIUpstreamSyncTask`（`service/uterapi_upstream_task.go:61`）→ `runUterAPIUpstreamSync`（:73）→ `acquireUpstreamSyncLock("uterapi-upstream")`（:75）→ 逐渠道 `RefreshUterAPIChannelPricing`（:133）→ 履历/复核/重定价 → `AutoVerifyChannelPricingWithContext`（:169）。

### 1.5 权限

`router/channel-router.go:77-81`：`POST /`、`POST /uterapi` = `ChannelSensitiveWrite`；`GET groups`/`price-preview` = `ChannelRead`。经 `middleware/access_token_routes.go:411` 的 `DeclareAccessTokenPermissionRoute` 自动登记 token scope。

## 2. 已确认问题（修复前）

| 编号 | 级别 | 问题 | 证据 |
|---|---|---|---|
| P0-1 | P0 | 价格同步缺少版本身份与 CAS。`authorization_version` / `pricing_snapshot_version` / `catalog_version` / `credential_fingerprint` / `endpoint_identity` 在 Go 代码中零匹配；旧任务可晚于新任务提交并覆盖新授权下的价格。 | `service/uterapi_catalog.go` 写库段原仅 `model.UpsertChannelOfficialPricing`；第一轮报告 R2 |
| P0-2 | P1 | 两处同步锁 fail-open：DB 无表/nil 时 `return func(){}, true, nil`；Redis 不可用时同样返回 acquired=true。两实例可同时无锁写价。 | `service/channel_pricing_lock.go:45-47`、`service/upstream_sync_lock.go:38-40`；第一轮报告 R3 |
| P1-1 | P1 | 创建接口无持久化幂等键，浏览器超时重试可重复创建。 | 创建链路无 `Idempotency-Key`；第一轮报告 R4 |
| P1-2 | P1 | 模型映射变更后旧别名价格行只做生命周期处理，未统一进入 needs_review/失效。 | 第一轮报告 R5 |
| P1-3 | P1 | 加价缩放失败可能静默置空售价。 | 第一轮报告 R6 |
| P1-4 | P1 | 创建响应无 `created/activated/pending/failed/partial_success` 结构化字段；前端仅消费 `created`/`pricing_error` 等。 | `controller/channel_uterapi.go:303-365`、`web/.../api.ts:237-320` |
| P2-1 | P2 | Uter.api 向导草稿正式创建后残留 disabled 行。 | 第一轮报告 R7 |
| BILL-1 | P0 | 倍率/按次计费路径 `TryTieredSettle` 无版本一致性强制校验，凭证路径有，但两条路径不统一。 | `pkg/billingexpr/settle.go`、`service/tiered_settle.go:247-250` |
| FE-1 | P1 | 前端无完整 Uter.api 多分组/多 Key/掩码复用/部分成功/幂等重试回归。 | 第一轮报告 R10；本轮前端全量仅 coverage，未新增 Uter.api 专项用例 |

## 3. 本轮已修复

### 3.1 P0-1 价格版本与授权一致性（FIXED / TESTS_PASSED）

新增可复用服务 `service/channel_pricing_identity.go`：

- `PricingSyncIdentity`：channel_id / provider / endpoint_identity / credential_fingerprint / billing_group / authorization_version / catalog_version / pricing_snapshot_version / pricing_version / verified_at。
- `BeginPricingSync()`：任务开始时捕获授权快照 + 当前 active pricing version（`BaseVersion`）。Key 集合、分组、端点任一变化都会产生不同 `AuthorizationVersion`；顺序无关；原始 Key 不落库，只存指纹。
- `AssertPricingIdentityCurrent()`：写价前守卫，重新解析实时授权并比对；`BaseVersion` 字符串 CAS 防止同秒时间戳碰撞。
- `CommitPricingSyncWithIdentity()`：在调用方事务内完成 CAS + 价格写 + 身份写的原子提交。
- `LoadChannelPricingIdentity()`：内存优先、DB 兜底，保证重启后 CAS 仍有效。

接入 `service/uterapi_catalog.go#syncUterAPIChannelPricing`：

- 任务开始捕获 `startScope`；
- 所有上游抓取/派生完成后、任何写价前调用守卫；过期任务返回 `ErrPricingSyncIdentityStale`，不写任何价格行；
- 写价成功后以 `model.UpdateOption`（DB+内存）记录本次版本身份。

回归：`service/round2_pricing_identity_test.go` 6 条测试覆盖 Key 轮换/分组变更/端点变更/目录变更/价格变更/旧版本被拒/成功提交原子记录/预写守卫。

### 3.2 P0-2 同步锁 fail-open（FIXED / TESTS_PASSED）

- `service/channel_pricing_lock.go`：DB nil / 无 `system_task_locks` 表 → 返回 `ErrChannelPricingLockUnavailable`，不再 acquired=true。底层 `TryAcquireSystemTaskLock` 保留 owner 标识 + 租约 + 释放校验。
- `service/upstream_sync_lock.go`：Redis 可用走 Redis；Redis 不可用降级到 DB `SystemTaskLock`（仍为跨实例锁，owner+租约）；两者都不可用才 fail-closed 返回 `ErrUpstreamSyncLockUnavailable`。绝不"静默无锁"。
- 回归：`service/round2_sync_lock_failclosed_test.go`（无后端 fail-closed、DB fallback 互斥、channel 锁 fail-closed）+ 原锁互斥/释放测试。

## 4. 潜在风险与未解决

- **P1-1 幂等性**：未实现持久化 Idempotency-Key，重复提交仍可能重复创建。属本轮范围外，未宣称修复。
- **P1-2/P1-3/P1-4/P2-1**：沿用第一轮状态，未在本轮修改。
- **BILL-1**：倍率路径与凭证路径的版本强制不一致，本轮未改计费引擎。
- **FE-1**：前端未新增 Uter.api 专项回归；本轮仅执行既有全量。
- **历史首轮 R1**：`go test ./controller` 全量在 10 分钟超时的问题，本轮实测 controller 全量 145–173s 完成；唯一失败来自并发会话未提交文件 `service/uterroute_pricing_version_commit.go`（Uter Route，非本任务）。

## 5. 测试证据（真实命令与退出码）

| 命令 | 退出码 | 结果 |
|---|---|---|
| `GOWORK=off go test ./service -run 'TestRound2' -count=1`（修复前） | 编译失败 | `undefined: ErrChannelPricingLockUnavailable` 等，记录失败证据 |
| `GOWORK=off go test ./model ./service -count=1 -race` | 0 | model 208s / service 204s 全绿 |
| `GOWORK=off go test ./model ./service -count=1` | 0 | 全绿 |
| `GOWORK=off go test ./controller -run 'UterAPI\|Uterapi\|UterApi\|Generic\|AddChannel\|UpdateChannel\|UpstreamRedirect\|KeyHealth' -count=1 -timeout=300s` | 0 | 全绿，stale 错误计数 0 |
| `GOWORK=off go test ./controller -count=1 -timeout=600s` | 1 | 唯一失败 `TestUterRouteCreateFlow_StepByStep`，来自并发会话 untracked 文件，非本任务 |
| `GOWORK=off go vet ./model ./service ./controller` | 0 | 无告警 |
| `cd web && bun run typecheck` | 0 | 通过 |
| `cd web && bun run lint` | 0 | 2 warnings / 0 errors（既有） |
| `cd web && bun run test` | 1 | 1 failed / 3961 passed（429 files）；失败为 `visual-billing-editor.test.tsx` |
| `cd web && bunx vitest run <该失败文件>` | 0 | 35/35 通过，判定为全量 flake |
| `cd web && bun run build` | 0 | 构建成功 |
| `git diff --check` + `gofmt -l`（本轮文件） | 0 | 无问题 |

## 6. 生产验证阻塞

- 真实上游只读验证（`/api/pricing`、`/v1/models`、价格预览、分组授权交集）：本轮未执行，标记 `BLOCKED`（需授权测试 Key 与隔离栈上游连通）。
- 实际计费闭环（Usage→采购成本→用户扣费→预扣/结算/退款对账）：本轮未执行，标记 `BLOCKED`（涉及真实扣费/退款，权限策略拒绝）。
- 未创建账号、未改凭据、未写生产库、未放宽任何断言、未伪造 PASS。

## 7. 结论

代码级 P0-1（价格版本一致性）与 P0-2（锁 fail-open）已在隔离测试下修复并回归通过；状态机、专用/通用入口一致性、官方/渠道/售价分离沿用第一轮已修复证据。因幂等性、加价异常、计费引擎版本统一、前端专项回归、真实上游与计费闭环仍未完成，本轮结论为 `PARTIALLY_VERIFIED`，**不具备生产上线条件**。
