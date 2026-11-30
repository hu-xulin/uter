# Uter.api：创建/编辑/监测第二轮专项审计报告

> 基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` → 修复后 `d91c0c71cbd7f3442a80d3e2f2c7239ff773657d`
> 历史对照报告：`.uap/reports/UTERAPI-CHANNEL-CREATION-FINAL-ACCEPTANCE-20261130.md`（基于更早 HEAD `8421ea09`）
> 日期：2026-11-30
> 状态：`PARTIALLY_VERIFIED`

## 1. 调用链

专用创建 `controller/channel_uterapi.go::CreateUterAPIChannels`（幂等 → 上游缓存 → 逐槽位解析 → `/v1/models` 发现 → `AuthorizedUterAPIModels` 分组授权交集 → `requestedUterAPIModels` 别名/映射 → 禁用落库 `BatchInsertChannelsAsDisabled` → `SyncUterAPIChannelPricing` → `unbillableChannelModels` 全模型可计费验证 → `ActivateVerifiedUterAPIChannel`）→ 通用创建 `syncUterAPIPricingAfterGenericCreate` → 定时同步（`channel_pricing_identity.go`/`upstream_sync_lock.go` CAS + 分布式锁）→ 监测（`upstream_monitor_*`）。

## 2. 用户关注 5 项核对（本轮）

| 关注 | 结论 | 证据 |
|---|---|---|
| 创建幂等（前端带键后端无字段） | **本轮修复** | `uterapiCreateRequest.IdempotencyKey` + `dto.ChannelOtherSettings.CreateIdempotencyKey` + `findUterAPIIdempotentChannels` 复用；`channel_uterapi_idempotency_test.go` 先复现重复建 2 个渠道后通过 |
| 计费版本一致性（BILL-1） | PARTIALLY_VERIFIED | 当前 HEAD `RelayInfo` 冻结 `ChannelPricingVersion`/`ChannelPricingContractJSON`/`TieredBillingSnapshot`，`billing_snapshot.go:126` 用冻结字段写快照；真实扣费版本一致性 BLOCKED |
| 映射变更旧价失效 | UNVERIFIED | 历史遗留项，本轮未专项修复 |
| 加价缩放失败统一 needs_review | UNVERIFIED | 历史遗留项，本轮未专项修复 |
| 三渠道共用监测框架引用渠道价格快照 | **PASS（本轮验证）** | 对账改用同一 request id 的 `BillingPriceSnapshot` 冻结表达式/倍率/用量重算 |

## 3. 历史报告遗留项对照

| 历史结论 | 当前代码状态 | 本轮判断 |
|---|---|---|
| P0-1 价格版本一致性已修（代码级） | 当前 HEAD 具备冻结字段与 CAS | 沿用，不重复开发 |
| P0-2 分布式锁 fail-open 已修 | `upstream_sync_lock.go` | 沿用 |
| P1-1 创建幂等 FAIL | 本轮补齐 | **已修复** |
| BILL-1 倍率路径版本强制 FAIL | 当前 HEAD 已有冻结机制，但无真实验证 | PARTIALLY_VERIFIED / BLOCKED |
| 映射变更旧价失效 | 未专项核验 | UNVERIFIED |
| 加价缩放失败处理 | 未专项核验 | UNVERIFIED |
| 真实上游/计费闭环 | BLOCKED | 维持 BLOCKED |

## 4. 本轮缺陷与根因

| 等级 | 缺陷 | 根因 | 修复 | 测试 |
|---|---|---|---|---|
| P1 | 重复提交创建多个渠道 | `uterapiCreateRequest` 无幂等键字段，服务端无防重 | 增加 Key 字段 + DTO 持久化 + 创建前复用同 Key 已建渠道 | `TestCreateUterAPIChannelsIdempotent` 失败→通过 |
| P1 | 构造请求可越界监测其他渠道模型 | `normalizeUpstreamMonitorRequest` 信任前端 Models | 服务端按渠道当前模型校验 + 执行时交集 | `TestNormalizeUpstreamMonitorRequestRejectsForeignModels` 等失败→通过 |
| P1 | 部分已选模型无独立报告 | `selectProbeModels` 折叠同厂商/版本 | 仅去完全重复/空值 | `TestSelectProbeModelsKeepsEverySelectedModel` 失败→通过 |

## 5. 一致性核验

- 专用与通用创建入口共用价格门禁：PASS（代码级）。
- 多 Key/多分组授权交集、逐槽位部分成功：`channel_uterapi_test.go` 多项通过。
- 禁用落库 + 全模型可计费验证 + 原子激活：PASS（代码级）。
- 汇率不重复换算、历史汇率保留：代码有实现，真实汇率验证 BLOCKED。
- 价格同步 CAS + 分布式锁：PASS（代码级，历史已修）。

## 6. 测试与门禁

幂等、范围校验、逐模型三组失败测试均先失败后通过。全量 `go test ./service/ ./controller/ ./model/`、race、vet、前端 typecheck/lint/vitest/build 全部通过（首次 controller 全量 1 项 flake，复跑通过）。详见综合报告 §5。

## 7. 未闭环 / BLOCKED

- 真实 `/api/pricing`、分组授权交集、价格预览：BLOCKED（无授权 Key）。
- USD→CNY 真实汇率与采购成本：BLOCKED。
- 真实扣费与正式账单对账：BLOCKED。
- 映射变更旧价失效、加价缩放失败 needs_review：UNVERIFIED（需独立专项回归）。
- Playwright E2E：UNVERIFIED。

## 8. 结论

```text
代码级：PASS（幂等、监测范围、逐模型、共享对账修复完成）
真实调用/扣费/账单：BLOCKED
遗留专项项：UNVERIFIED
状态：PARTIALLY_VERIFIED
不具备生产上线条件
```
