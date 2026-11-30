# 阿里百炼：创建/编辑/监测第二轮专项审计报告

> 基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` → 修复后 `d91c0c71cbd7f3442a80d3e2f2c7239ff773657d`
> 日期：2026-11-30
> 状态：`PARTIALLY_VERIFIED`

## 1. 调用链

创建向导 → `controller/channel_draft.go::CreateChannelDraft`（禁用草稿落库、幂等键）→ `controller/bailian_catalog.go`（目录获取）→ `service/bailian_provider.go`（区域/Workspace 识别、逐 Key 验证）→ `service/bailian_pricing_page.go`（官方价 Markdown 解析、渠道价）→ 售价规则/价格版本 → `ChannelActivationGuard` 原子激活（generation/fingerprint/snapshot）→ 定时同步 → `service/upstream_monitor_*`（探测与对账）。

## 2. 功能状态

| 需求 | 实现位置 | 状态 |
|---|---|---|
| 创建先禁用落库 | `controller/channel_draft.go` | PASS（代码级） |
| 逐 Key 验证 | `service/bailian_provider.go` | PASS（代码级） |
| Workspace/区域隔离 | `service/bailian_provider.go` | PARTIALLY_VERIFIED（未逐场景真实验证） |
| 配置版本与原子激活 | `model/channel.go::ChannelActivationGuard`、`ActivateVerifiedChannel` | PASS（代码级） |
| 编辑后旧验证失效 | generation/fingerprint 递增 | PASS（代码级） |
| 自动跟随/手动选择 | 目录策略与价格范围分离 | PARTIALLY_VERIFIED |
| 官方价/渠道价分离 | `service/bailian_pricing_page.go` | PASS（代码级） |
| 价格快照与计费 | `service/billing_snapshot.go` | PASS（代码级冻结） |
| 监测端点适配 | `service/upstream_monitor_transport.go` | PARTIALLY_VERIFIED |
| 监测计费对账 | `service/upstream_monitor_billing.go` | PASS（本轮核心修复验证） |
| 每个已选模型独立检测 | `service/upstream_monitor_cost.go::selectProbeModels` | PASS（本轮修复） |
| 监测模型范围服务端校验 | `controller/upstream_monitor.go`、`service/upstream_monitor.go` | PASS（本轮修复） |
| 真实 Key/目录/调用/扣费/供应商账单 | — | BLOCKED（无授权 Key） |

## 3. 本轮修复涉及百炼的部分

百炼与另两渠道共享监测框架，因此以下修复对百炼同样生效：

1. 计费对账改用同一 request id 的冻结快照重算（`90bd46428` 中 `upstream_monitor_billing.go`）。
2. `withinTolerance` 零值/缺失不再误判 MATCH。
3. `selectProbeModels` 不再丢弃同厂商/版本的已选图片/视频模型。
4. 监测任务服务端按渠道当前模型校验，执行时再次核验交集。

## 4. 缺陷与根因

| 等级 | 缺陷 | 根因 | 修复 |
|---|---|---|---|
| P0 | 计费对账可能误报匹配 | 上游探针用量与另一笔 Uter 请求扣费混算；理论金额 0 时 `actual>=0` 判匹配 | 同一快照重算 + fail-closed（既有改动，本轮验证） |
| P1 | 部分已选模型无独立报告 | `selectProbeModels` 按厂商/版本折叠 | 仅去完全重复/空值（本轮修复） |
| P1 | 构造请求可越界监测 | `normalizeUpstreamMonitorRequest` 信任前端 Models | 服务端读取渠道模型校验 + 执行时交集（本轮修复） |

## 5. 测试

- 计费对账：`TestReconcileBillingUsesSameRequestFrozenSnapshot` 等 4 项通过（既有改动）。
- 逐模型：`TestSelectProbeModelsKeepsEverySelectedModel` 先失败（6→3）后通过。
- 范围校验：`TestNormalizeUpstreamMonitorRequestRejectsForeignModels`、`TestReconcileMonitorModelsWithChannel*` 先失败后通过。
- 全量：`go test ./service/ ./controller/ ./model/` 通过；race、vet、前端门禁通过（详见综合报告 §5）。

## 6. 未闭环 / BLOCKED

- 中国站/国际站/区域/Workspace 逐组合真实目录获取：BLOCKED（无授权）。
- 不同 Workspace 缓存隔离真实验证：UNVERIFIED。
- 供应商正式账单对账：BLOCKED。
- 未逐项执行 Playwright E2E：UNVERIFIED。

## 7. 结论

```text
代码级：PASS（共享监测链路的 P0/P1 修复已生效）
真实验证：BLOCKED / UNVERIFIED
状态：PARTIALLY_VERIFIED
```
