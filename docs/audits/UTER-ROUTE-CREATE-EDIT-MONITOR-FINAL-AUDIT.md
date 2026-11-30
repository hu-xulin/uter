# Uter Route：创建/编辑/监测第二轮专项审计报告

> 基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` → 修复后 `d91c0c71cbd7f3442a80d3e2f2c7239ff773657d`
> 日期：2026-11-30
> 状态：`PARTIALLY_VERIFIED`

## 1. 调用链

创建/编辑 `controller/channel.go`、`controller/channel_uterroute_edit.go` → 专用目录 `service/upstream_uterroute.go`（`/api/pricing`，非裸 `/v1/models`、非 New API `/api/pricing`）→ 模型映射/重定向 `service/uterroute_catalog_membership.go` → 官方参考价与渠道实际价/比例价 → `service/uterroute_pricing_version.go` + `service/uterroute_pricing_version_commit.go` 统一版本提交（手动/定时/编辑重验）→ 目录绑定与发布门禁 → `controller/upstream_pricing.go` → 监测（`upstream_monitor_*`）。

## 2. 功能状态

| 需求 | 实现位置 | 状态 | 说明 |
|---|---|---|---|
| 创建/编辑专用端点 | `controller/channel_uterroute_edit.go` | PASS（代码级） | 地址变化识别为上游身份变化；Key 轮换单独处理 |
| 专用目录（`/api/pricing`） | `service/upstream_uterroute.go` | PASS（代码级） | 有回归测试证明不回退裸 `/v1/models` 或 New API `/api/pricing` |
| 模型别名/重定向链/`upstream_model_id` | `service/uterroute_catalog_membership.go` | PARTIALLY_VERIFIED | 映射循环检测/fail-closed 有实现；损坏 JSON 场景未逐一验证 |
| 官方参考价/渠道价/比例价/采购成本分离 | 定价目录 + `billing_snapshot.go` | PASS（代码级） | 快照冻结渠道版本与采购版本 |
| 价格版本状态机 | `service/uterroute_pricing_version.go`、`_commit.go` | PASS（代码级） | 手动/定时/编辑重验统一提交；目录绑定与发布门禁已接入 |
| 地址变化旧价失效 | `controller/channel_uterroute_edit.go` | PASS（代码级） | 旧价立即不参与计费 |
| Key 轮换保留手工价 | 同上 | PARTIALLY_VERIFIED | 代码区分身份变化，未逐场景真实回归 |
| 监测目录与正式计费一致 | `service/upstream_monitor_transport.go` | PARTIALLY_VERIFIED | 共享模型身份标准；真实调用未验证 |
| 监测计费对账 | `service/upstream_monitor_billing.go` | PASS（本轮核心修复验证） | 同一 request 快照重算 |
| 每个已选模型独立检测 | `service/upstream_monitor_cost.go` | PASS（本轮修复） | 不再折叠同厂商/版本模型 |
| 监测模型范围服务端校验 | `controller/upstream_monitor.go`、`service/upstream_monitor.go` | PASS（本轮修复） | 按渠道当前模型校验 + 执行时交集 |
| 真实调用/扣费/供应商账单 | — | BLOCKED | 无授权 Key |

结论：`代码基础较完整，需补链路验证`。

## 3. 统一价格版本提交入口复核

历史报告已指出手动同步、定时同步、编辑后重验均接入 `CommitUterRoutePricingVersion`。本轮按当前代码复核：确认三条写入路径均经过统一版本提交，且价格行绑定当前目录版本、发布前验证选中模型。**未重复开发**，符合用户要求。

## 4. 本轮修复对 Uter Route 的影响

三渠道共享监测框架，因此以下对本渠道同样生效：

1. 计费对账：同一 request id 的冻结快照重算，缺失依据不再误判 MATCH（P0）。
2. `selectProbeModels` 不再丢弃同厂商/版本已选模型（P1，M13）。
3. 监测任务服务端按渠道当前销售模型校验，执行时再次求交集（P1，M07/M08/M10/M11）。

## 5. 缺陷与根因

| 等级 | 缺陷 | 根因 | 修复 |
|---|---|---|---|
| P0 | 监测计费可能对账不同请求/理论金额 0 误报 | 混算两笔请求、`withinTolerance` 对零值放行 | 同快照重算 + fail-closed（既有改动，本轮验证） |
| P1 | 已选图片/视频模型被折叠无独立报告 | `selectProbeModels` 按厂商/版本去重 | 仅去完全重复/空值（本轮修复） |
| P1 | 构造请求越界监测 | 信任前端 Models | 服务端渠道模型校验 + 执行时交集（本轮修复） |

## 6. 测试与门禁

三渠道共享的监测修复测试（计费对账、逐模型、范围校验）均通过；`go test ./service/ ./controller/ ./model/`、race、vet、前端 typecheck/lint/vitest/build 全绿（详见综合报告 §5）。Uter Route 既有专项测试（目录绑定、版本门禁、编辑重验）在本轮全量中通过。

## 7. 未闭环 / BLOCKED

- 真实完整目录、映射重定向链、渠道实际价格获取：BLOCKED（无授权 Key）。
- 真实调用/usage/采购成本/用户扣费/上游账单核验：BLOCKED。
- 映射循环与损坏 JSON fail-closed 逐场景专项：UNVERIFIED。
- Key 轮换保留手工价逐场景回归：UNVERIFIED。
- Playwright E2E：UNVERIFIED。

## 8. 结论

```text
代码级：PASS（共享监测 P0/P1 修复 + 既有版本门禁复核）
真实验证：BLOCKED / UNVERIFIED
状态：PARTIALLY_VERIFIED
```
