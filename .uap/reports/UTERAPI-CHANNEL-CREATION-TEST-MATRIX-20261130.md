# Uter.api 渠道创建第二轮测试矩阵（2026-11-30）

- HEAD：`8421ea09f6b195ca81b2f86819dfedcd62dc0c90`
- 执行模式：全部为本地隔离测试（内存 SQLite / miniredis / httptest），无生产数据库、无真实扣费。
- 状态口径：`PASS` / `FAIL` / `BLOCKED` / `NOT_EXECUTED`。`BLOCKED` 与 `NOT_EXECUTED` 不得计为通过。

## 1. 本轮新增测试（P0-1 / P0-2）

文件：`service/round2_pricing_identity_test.go`、`service/round2_sync_lock_failclosed_test.go`

| 编号 | 场景 | 期望 | 结果 |
|---|---|---|---|
| R2-ID-A | Key 轮换 / 分组变更 / 端点变更各自产生不同授权版本；Key 顺序无关 | 版本随身份变化 | PASS |
| R2-ID-B | 目录与价格快照变化产生不同价格版本；相同输入幂等 | 版本随价格/目录变化 | PASS |
| R2-ID-C | 任务开始后 Key 轮换 → CAS 拒绝且不写价 | stale 拒绝 | PASS |
| R2-ID-D | 更新任务已提交新版本 → 旧任务 CAS 拒绝 | stale 拒绝 | PASS |
| R2-ID-E | 当前任务原子提交版本身份 | 版本落库可读 | PASS |
| R2-ID-F | 预写守卫对实时 Key/分组变化的拒绝 | stale 拒绝 | PASS |
| R2-LK-A | DB nil → channel 同步锁 fail-closed | 返回错误、不 acquired | PASS |
| R2-LK-B | 无任何锁后端 → provider 同步锁 fail-closed | 返回错误、不 acquired | PASS |
| R2-LK-C | Redis 关闭但 DB 锁表存在 → DB fallback 且互斥 | 获得锁、二次进入被拒 | PASS |

修复前失败证据：`GOWORK=off go test ./service -run 'TestRound2...' -count=1` → 编译失败（`undefined: ErrChannelPricingLockUnavailable` / `ErrUpstreamSyncLockUnavailable`），exit=1。

## 2. 用户测试矩阵覆盖状态

### 阶段 1 创建入口与状态机（C01–C12）

| 编号 | 场景 | 状态 | 证据 |
|---|---|---|---|
| C01 | 专用接口正常创建、先禁用后激活 | PASS（第一轮 F1/F2 + 本轮 controller 定向） | `TestCreateUterAPIChannels*` 定向套件 |
| C02 | 通用 AddChannel type=64 同等门禁 | PASS（第一轮 F3/F4 回归） | 定向套件含 Generic/AddChannel |
| C03 | 请求 status=1 不得绕过 | PASS（第一轮，代码 `:166` 丢弃） | `channel_uterapi.go:166` |
| C04–C12 | BaseURL/发现失败/分组缺失/价格失败/部分模型无价/原子激活/回滚/逐槽位 | PARTIAL | 第一定律已覆盖主要项；本轮未新增独立断言，逐槽位结构化字段见 P1-4 未解决 |

### 阶段 2 密钥与分组授权（K01–K15）

| 编号 | 场景 | 状态 | 证据 |
|---|---|---|---|
| K01–K09 | 分组/多 Key 交集/失效 Key/无 enable_groups 推断 | PASS（第一轮已有） | `uterapi_authorization.go` 相关测试 |
| K10–K11 | 掩码 Key 留空复用不误发 | PASS（第一轮） | 前端掩码 + 服务端补齐 |
| K12 | 修改 Key 后重新同步、旧授权不沿用 | PASS（本轮 P0-1） | R2-ID-A/C/F |
| K13–K15 | batch/single/multi_to_single 添加模式 | NOT_EXECUTED | 本轮未新增专项 |

### 阶段 3 模型目录与映射（M01–M12）

| 编号 | 场景 | 状态 | 证据 |
|---|---|---|---|
| M06–M10 | 别名映射/循环映射/目标未授权 | PASS（既有 + 第一轮） | `channel_pricing_alias` 测试 |
| M07 | 映射变更旧价格失效 | UNRESOLVED（P1-2） | 第一轮 R5，本轮未修 |
| M01–M05/M11/M12 | 目录增删/空目录/去重/大小写/下架重上/跨渠道隔离 | PARTIAL | 既有生命周期测试，未逐项独立断言 |

### 阶段 4 价格与计费（P01–P24）

| 编号 | 场景 | 状态 | 证据 |
|---|---|---|---|
| P01–P05 | 官方/渠道/售价分离、分组折扣单次、加价单次 | PASS（第一轮 F7 + 既有） | 官方价隔离测试 |
| P08–P09 | 渠道价缺失不全局兜底、售价缺失不激活 | PASS（fail-closed 设计） | `unbillableChannelModels` |
| P17–P18 | 人工价不被覆盖 | PASS（既有） | Upsert owner 保护 |
| P19–P22 | 价格变化生成新版本、失败保留旧版本、原子切换 | PASS（本轮 P0-1） | R2-ID-B/C/D/E |
| P23 | 跨渠道同名模型价格隔离 | PASS（既有） | channel_id 隔离 |
| P24 | 网关报价不冒充官方价 | PASS（第一轮 F7） | `rewriteGatewayOfficialPrice` |
| P06–P07/P10–P16 | 多 Key 不同价/官方缺失/表达式异常/精度/多模态 | PARTIAL | 既有覆盖部分，未逐项独立断言 |
| 财务三项 | 同版本预扣/结算/退款、在途请求、重复结算 | BLOCKED/NOT_VERIFIED | 见阶段 6 计费闭环 |

### 阶段 5 并发与安全（S01–S18）

| 编号 | 场景 | 状态 | 证据 |
|---|---|---|---|
| S01–S03 | 创建幂等 | UNRESOLVED（P1-1） | 无 Idempotency-Key |
| S04 | 两同步任务只有一个有效提交 | PASS（本轮） | R2-LK-C + CAS |
| S05 | Redis 不可用不得 fail-open | PASS（本轮） | R2-LK-B/C（DB fallback 仍互斥） |
| S06 | DB 锁表缺失不得无锁写入 | PASS（本轮） | R2-LK-A/B |
| S07 | 旧任务晚于新任务 → CAS 拒绝 | PASS（本轮） | R2-ID-D |
| S08–S09 | 创建期间改 Key/分组 | PASS（本轮） | R2-ID-C/F |
| S10–S12 | HTTPS 重定向安全 | PASS（第一轮 F6） | `validateUpstreamRedirect` |
| S13–S14 | 私网/DNS rebinding | PARTIAL | 既有 SSRF 白名单；未逐项独立断言 |
| S15 | 日志无明文 Key | PASS（既有） | 指纹化 |
| S16–S17 | 权限边界 | PASS（既有） | access_token_routes |
| S18 | Key 健康与路由同步 | PASS（第一轮 F5） | `EnabledUterAPIKeys` |

### 阶段 6 前端与生命周期（F01–F12）

| 编号 | 场景 | 状态 | 证据 |
|---|---|---|---|
| F01–F12 | 创建向导/多分组/部分成功/预览失败/掩码/幂等重试/刷新恢复/响应式 | NOT_EXECUTED（专项） | 本轮未新增前端专项用例 |
| 前端全量 | typecheck/lint/test/build | PARTIAL | typecheck 0、lint 0、build 0；test 1 failed/3961 passed（失败项单独重跑 35/35 PASS，判定 flake） |

## 3. 全量回归命令与退出码

见 `UTERAPI-CHANNEL-CREATION-SECOND-ROUND-20261130.md` §5 与 `FINAL-ACCEPTANCE-20261130.md`。

## 4. 未执行 / 阻塞

- 真实上游只读验证：`BLOCKED`（授权 Key + 隔离栈上游连通未提供）。
- 实际计费闭环（Usage/采购成本/用户扣费/预扣/结算/退款对账）：`BLOCKED`（真实扣费/退款被权限策略拒绝）。
- 前端 Uter.api 专项回归 F01–F12：`NOT_EXECUTED`。
