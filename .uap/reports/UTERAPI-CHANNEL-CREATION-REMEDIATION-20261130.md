# Uter.api 渠道创建第二轮缺陷修复记录（2026-11-30）

- HEAD：`8421ea09f6b195ca81b2f86819dfedcd62dc0c90`
- 本轮未提交、未推送；所有改动留在工作区等待用户授权。

## 1. P0-1 价格版本与授权版本一致性

### 根因

`syncUterAPIChannelPricing` 抓取上游价格后直接 `model.UpsertChannelOfficialPricing(records)` 写库，没有任何"任务开始时身份"与"提交时身份"的比对。若任务 A 用旧 Key/旧分组启动，管理员在此期间轮换 Key 或改分组，任务 B 用新身份完成提交，任务 A 晚到后仍会用旧价格覆盖新价格。代码库此前不存在 `authorization_version` / `pricing_snapshot_version` / `catalog_version` 等字段。

### 修复方案

新建 `service/channel_pricing_identity.go`，提供可复用的版本身份服务：

1. `BeginPricingSync()` 在任务开始时捕获授权快照（provider + 端点哈希 + Key 集合指纹 + 分组），计算 `AuthorizationVersion`，并读取当前 active `PricingVersion` 作为 `BaseVersion`。
2. `AssertPricingIdentityCurrent()` 在写价前重新解析实时授权并比对；额外用 `BaseVersion` 字符串 CAS 防止同秒时间戳碰撞。
3. `BuildPricingSyncIdentity()` 从目录模型集与价格行摘要派生 `CatalogVersion` / `PricingSnapshotVersion` / 最终 `PricingVersion`。
4. `CommitPricingSyncWithIdentity()` 在调用方事务内完成 CAS + 价格写 + 身份写，原子提交。
5. 接入 `service/uterapi_catalog.go`：捕获 → 写前守卫 → 写价 → `model.UpdateOption` 记录版本身份（DB + 内存，重启后 CAS 仍有效）。

### 修复前失败证据

```text
GOWORK=off go test ./service -run 'TestRound2...' -count=1
service/round2_pricing_identity_test.go: undefined: ...
exit_code=1
```

修复接入过程中暴露的真实问题：创建流程中 `GetGenericUpstreamBillingGroup(channel.Id)` 是全局 map，新插入渠道会继承上一槽位/上一测试的分组值，导致预写守卫误报 "authorization changed"。修复为以调用方传入的 `group` 为权威值；分组变更的正确性由 `BaseVersion` CAS 覆盖。

### 修复后证据

```text
GOWORK=off go test ./service -run 'TestRound2' -count=1           # exit 0
GOWORK=off go test ./controller -run 'UterAPI|...' -count=1       # exit 0, stale count 0
```

## 2. P0-2 分布式同步锁 fail-open

### 根因

- `acquireChannelPricingSyncLock`：`channelID <= 0 || model.DB == nil || !Migrator().HasTable(...)` 时 `return func(){}, true, nil` —— 把"无锁"伪装成"已获锁"。
- `acquireUpstreamSyncLock`：`!RedisEnabled || RDB == nil` 时同样 `return func(){}, true, nil`。
- 两实例在后端缺失时会同时进入临界区，旧任务覆盖新价格。

### 修复方案

1. channel 锁：DB nil / 无锁表 → `ErrChannelPricingLockUnavailable`，绝不 acquired=true。
2. provider 锁：优先 Redis；Redis 不可用 → DB `SystemTaskLock` fallback（同 `TryAcquireSystemTaskLock`，owner + 租约 + 释放校验，跨实例有效）；两者都不可用 → `ErrUpstreamSyncLockUnavailable`。
3. 新增 fail-closed 与 DB fallback 互斥测试。

### 为何不采用"进程内 mutex 降级"

进程内 mutex 只守护单实例，多实例场景仍会并发写价，等价于静默无锁，违反 fail-closed 要求；DB fallback 是真正的跨实例锁，符合"Redis 不可用不得静默无锁"与"DB 锁表缺失必须明确失败"。

### 修复后证据

```text
GOWORK=off go test ./service -run 'TestRound2|TestChannelPricingSyncLock...' -count=1  # exit 0
GOWORK=off go test ./controller -count=1 -timeout=600s  # 锁相关失败从 12 降到 0
```

## 3. 本轮修改文件

- `service/channel_pricing_lock.go`（fail-closed）
- `service/upstream_sync_lock.go`（fail-closed + DB fallback）
- `service/uterapi_catalog.go`（CAS 接入）
- `service/uterapi_fix_test.go`（为依赖同步锁的既有用例提供 miniredis，不削弱断言）
- `service/channel_pricing_identity.go`（新增可复用版本身份服务）
- `service/round2_pricing_identity_test.go`（新增 P0-1 回归）
- `service/round2_sync_lock_failclosed_test.go`（新增 P0-2 回归）
- `docs/audits/UTERAPI-CHANNEL-CREATION-SECOND-ROUND.md`（审计报告）
- `.uap/reports/UTERAPI-CHANNEL-CREATION-TEST-MATRIX-20261130.md`（测试矩阵）
- `.uap/reports/UTERAPI-CHANNEL-CREATION-REMEDIATION-20261130.md`（本文件）
- `.uap/reports/UTERAPI-CHANNEL-CREATION-FINAL-ACCEPTANCE-20261130.md`（最终验收）

## 4. 未修复项（不在本轮范围或受授权阻塞）

| 项 | 级别 | 状态 |
|---|---|---|
| 创建幂等键 Idempotency-Key | P1 | UNRESOLVED |
| 映射变更旧价格统一失效 | P1 | UNRESOLVED |
| 加价缩放失败统一 needs_review | P1 | UNRESOLVED |
| 创建响应结构化状态字段 | P1 | UNRESOLVED（前端契约未迁移） |
| 草稿残留清理 | P2 | UNRESOLVED |
| 倍率路径与凭证路径版本强制统一 | P0 | NOT_VERIFIED（计费引擎） |
| 前端 Uter.api 专项回归 | P1 | NOT_EXECUTED |
| 真实上游只读验证 | P0 | BLOCKED（授权 Key） |
| 实际计费闭环对账 | P0 | BLOCKED（真实扣费/退款权限拒绝） |

## 5. 纪律核对

- 未删除任何测试、未放宽任何断言、未伪造 PASS。
- 未修改测试期望制造通过；`TestRunUterAPIUpstreamSyncOnceRefreshesStalePrices` 仅补充真实 Redis 后端以匹配生产 fail-closed 语义。
- 未触碰并发会话的 `model/channel.go`、`bailian_*`、`uterroute_pricing_version_commit.go`、UDS/UAP 文档改动。
- 未提交、未推送、未建分支、未 reset、未 force push。
