# 三渠道创建/编辑/监测第二轮综合审计与缺陷修复报告

> 审计对象：阿里云百炼（Bailian）、Uter-API、Uter Route
> 审计范围：创建、编辑、模型目录、自动跟随/手动选择、价格发布、自动同步、监测、计费对账、成本与告警
> 起始基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802`（main，与 origin/main 一致，2026-11-30）
> 修复后 HEAD：`d91c0c71cbd7f3442a80d3e2f2c7239ff773657d`（main）
> 本轮实际代码提交：
> - `90bd46428` feat(monitor): 完善上游监测计费/成本/维度统计与边界测试（P0 计费对账 + P1 逐模型检测 + P1 模型范围执行时核验）
> - `18491e53a` fix(channels): Uter-API 专用创建端点支持幂等键并补齐设置 DTO（P1 幂等键）
> 审计日期：2026-11-30
> 最终状态：`PARTIALLY_VERIFIED`（代码级修复完成；真实上游调用、真实扣费、供应商正式账单对账 BLOCKED/UNVERIFIED）

---

## 0. 执行纪律与并发事实

- 已 `git fetch origin main`，确认起始本地与远程 HEAD 一致（`4e27ea81`），无落后提交。
- 起始工作区存在大量并发会话未提交改动（`.uap/` 治理报告、设计系统、数据库备份等）。本轮**未触碰**这些无关文件。
- 与本任务直接相关的 `service/upstream_monitor_*.go` 在审计开始时（mtime 16:38–16:45）已被并发会话修改，内容为 P0 计费对账修复；本轮**保留并验证**该修复，未覆盖重写。
- 审计期间并发会话在后台提交了这些改动（`90bd46428`、`18491e53a`）。本轮所有修改均已包含在上述提交中，代码完整保留，未丢失。
- 未执行 `git reset --hard`、`git clean -fd`、`git add -A`，未操作生产数据库、真实扣费、退款或生产部署。
- 所有缺陷均遵循「先写失败测试 → 修复 → 回归通过」的 TDD 流程。

---

## 1. 用户点名的 5 项重点缺陷：逐项结论

| # | 缺陷 | 严重级别 | 结论 | 证据 |
|---|---|---|---|---|
| 1 | `withinTolerance` 理论金额为 0 仍判匹配 | P0 | **已修复（既有改动，本轮验证）** | `service/upstream_monitor_billing.go:183`：`theoretical<=0` 与 `actual<=0` 均返回 false；`upstream_monitor_dimensions_test.go` 新增零值/负值断言 |
| 2 | 上游探针请求用量与另一笔 Uter 请求扣费混算 | P0 | **已修复（既有改动，本轮验证）** | 同文件 `theoreticalQuotaFromSnapshot()` 从**同一 request id 的冻结快照**重算理论金额；`upstream_monitor_billing_test.go` 用 8/2（上游）与 100/50（Uter）差异用量证明只认 Uter 同一笔 |
| 3 | `selectProbeModels` 按厂商/版本去重导致已选模型无独立报告 | P1 | **本轮修复** | `upstream_monitor_cost.go` 去重改为「只去完全重复+空值」；失败测试 `upstream_monitor_model_selection_test.go` 先复现（6→3）后通过 |
| 4 | Uter-API 创建缺 `idempotency_key` 服务端闭环 | P1 | **本轮修复** | `uterapiCreateRequest` 加字段 + `CreateIdempotencyKey` DTO 字段 + 按 key 复用；`channel_uterapi_idempotency_test.go` 先复现重复建 2 个渠道后通过 |
| 5 | Uter-API 倍率路径预扣/结算版本一致性（BILL-1） | P0 | **PARTIALLY_VERIFIED** | 当前 HEAD 的 `RelayInfo` 已在请求生命周期冻结 `ChannelPricingVersion`/`ChannelPricingContractJSON`/`TieredBillingSnapshot`，快照用冻结字段写入（`billing_snapshot.go:126`）。历史报告基于更早 HEAD `8421ea09`。真实扣费版本一致性需授权环境验证，标记 BLOCKED |

---

## 2. 三项渠道调用链与功能状态

### 2.1 阿里百炼（Bailian）

| 环节 | 实现位置 | 状态 | 说明 |
|---|---|---|---|
| 创建/草稿/逐 Key 验证 | `controller/bailian_catalog.go`、`controller/channel_draft.go`、`service/bailian_provider.go` | PASS（代码级） | 草稿禁用落库、逐 Key 验证、generation/fingerprint 与原子激活已实现（`ChannelActivationGuard`） |
| 区域/Workspace 隔离 | `service/bailian_provider.go`、`service/bailian_pricing_page.go` | PARTIALLY_VERIFIED | 代码有区域与 Workspace 识别；不同 Workspace 缓存隔离未逐场景真实验证 |
| 官方价/渠道价分离 | `service/bailian_pricing_page.go`、百炼专用解析器 | PASS（代码级） | 官方价 Markdown 解析与渠道价分别存储，来源唯一 |
| 自动跟随/手动选择 | `controller/channel_draft.go` 等 | PARTIALLY_VERIFIED | 见 §4 边界测试 |
| 监测目录适配 | `service/upstream_monitor_transport.go`、`FetchUpstreamModels` | PARTIALLY_VERIFIED | 有百炼端点适配；真实 Workspace 目录未验证 |
| 真实调用/扣费/供应商账单 | — | BLOCKED | 无授权 Key 与真实扣费权限 |

结论：`代码基础较完整，需补集成验证`。

### 2.2 Uter-API

| 环节 | 实现位置 | 状态 | 说明 |
|---|---|---|---|
| 专用创建入口 | `controller/channel_uterapi.go::CreateUterAPIChannels` | PASS（代码级） | 禁用落库 + 全模型可计费验证 + 原子激活；本轮补齐幂等 |
| 通用创建入口一致性 | `syncUterAPIPricingAfterGenericCreate` | PASS（代码级） | 通用路径复用专用价格门禁 |
| 多 Key/多分组 | `resolveUterAPICreateSlotsWithSkipped`、`AuthorizedUterAPIModels` | PASS（代码级） | 授权取交集，逐槽位报告部分成功 |
| 目录交集/映射 | `requestedUterAPIModels` | PARTIALLY_VERIFIED | 映射变更旧价失效为历史遗留项，需专项回归 |
| USD→CNY 汇率 | `service/uterapi_credit_exchange_rate.go` | PARTIALLY_VERIFIED | 代码有换算与历史保留；真实汇率未验证 |
| 价格版本/授权版本/CAS | `service/channel_pricing_identity.go`、`channel_pricing_lock.go`、`upstream_sync_lock.go` | PASS（代码级） | 历史 P0（版本一致性、锁 fail-open）已在更早提交修复 |
| 监测模型范围 | `controller/upstream_monitor.go`、`service/upstream_monitor.go` | PASS（本轮修复） | 服务端按渠道当前销售模型校验；执行时二次核验 |
| 真实调用/扣费/汇率核验 | — | BLOCKED | 无授权 Key |

结论：`仍有明确遗留问题（映射旧价、真实计费），本轮已闭环幂等与监测范围`。

### 2.3 Uter Route

| 环节 | 实现位置 | 状态 | 说明 |
|---|---|---|---|
| 创建/编辑专用端点 | `controller/channel_uterroute_edit.go`、`controller/channel.go` | PASS（代码级） | 专用端点、地址变化识别为上游身份变化 |
| 专用目录 | `service/upstream_uterroute.go`（`/api/pricing`） | PASS（代码级） | 不回退裸 `/v1/models` 或 New API `/api/pricing`；已有回归测试 |
| 模型映射/重定向 | `service/uterroute_catalog_membership.go` | PARTIALLY_VERIFIED | 循环检测与 fail-closed 有实现；映射损坏场景未逐一验证 |
| 价格版本提交 | `service/uterroute_pricing_version_commit.go` | PASS（代码级） | 手动/定时/编辑重验均接入统一版本提交入口；目录绑定与发布门禁已实现 |
| 监测目录一致性 | `service/upstream_monitor_transport.go` | PARTIALLY_VERIFIED | 监测与创建共享模型身份标准；真实调用未验证 |
| 真实调用/扣费/账单 | — | BLOCKED | 无授权 Key |

结论：`代码基础较完整，需补链路验证`。

---

## 3. 监测计费对账口径（本轮核心）

修复后的对账链路（`service/upstream_monitor_billing.go`）：

1. 由 Uter 发起**一笔**真实请求，取得平台 request id。
2. 以该 request id 读取 `BillingPriceSnapshot`（不可变凭证）。
3. 校验 `SettleStatus == settled`，否则 `unverified`。
4. 用**同一凭证**的冻结表达式、分组倍率、`QuotaPerUnit` 与**同一请求的用量**重算理论金额。
5. `withinTolerance` 在理论金额非正、实际扣费非正、快照缺失、表达式缺失/失败时一律返回 false。
6. 状态明确区分 `matched` / `mismatched` / `unverified`；`Notes` 记录原因。

四类金额严格分离：A 上游采购成本、B Uter 用户售价、C Uter 实际结算、D 供应商正式账单。当前代码对 A/B/C 有快照字段支撑，D 需正式账单数据（BLOCKED）。

---

## 4. 自动跟随与手动选择边界

- 本轮未修改价格更新范围逻辑。既有实现参见 `docs/audits/UTER-MANUAL-MODEL-SELECTION-BOUNDARY-20261129.md`。
- 三渠道目录策略（自动跟随）与价格更新范围（手动选择）为两个独立概念，目录新增不自动扩大手动选择范围。
- 状态：`PARTIALLY_VERIFIED`（代码级边界存在，三渠道逐一 E2E 未执行）。

---

## 5. 测试执行汇总（真实命令与结果）

| 命令 | 退出码 | 结果 |
|---|---|---|
| `go test ./service/ -run 'TestReconcileBilling\|...' -count=1`（修复前 P0） | 0 | 既有修复编译通过 |
| `go test ./service/ -run TestSelectProbeModels... -count=1`（修复前） | 1 | 失败：6 模型被去重为 3（缺陷复现） |
| `go test ./service/ -run TestSelectProbeModels... -count=1`（修复后） | 0 | 全绿 |
| `go test ./controller/ -run TestCreateUterAPIChannelsIdempotent -count=1`（修复前） | 1 | 失败：重复建 2 个渠道（缺陷复现） |
| `go test ./controller/ -run TestCreateUterAPIChannelsIdempotent -count=1`（修复后） | 0 | 全绿 |
| `go test ./controller/ -run TestNormalizeUpstreamMonitorRequest... -count=1`（修复前） | 1 | 失败：越界模型未被拒绝 |
| 同上（修复后） | 0 | 全绿 |
| `go test ./service/ -run TestReconcileMonitorModelsWithChannel -count=1`（修复前） | 1 | 编译失败：函数不存在 |
| 同上（修复后） | 0 | 全绿 |
| `GOWORK=off go test ./service/ ./controller/ ./model/ -count=1 -timeout=600s` | 首次 1 / 复跑 0 | 首次 controller 1 项 flake，复跑全绿（并发共享 DB，历史已知） |
| `GOWORK=off go test -race ./service/ -run '<改动相关>' -count=1` | 0 | 无数据竞争 |
| `GOWORK=off go vet ./service/ ./controller/ ./model/` | 0 | 通过 |
| `cd relaykit && GOWORK=off go vet ./dto/` | 0 | 通过 |
| `cd web && bun run typecheck` | 0 | 通过 |
| `cd web && bun run lint` | 0 | 0 warnings / 0 errors |
| `cd web && bunx vitest run <渠道创建相关 2 文件>` | 0 | 9/9 通过 |
| `cd web && bun run build` | 0 | 通过 |
| `git diff --check` + `gofmt -l` | 0 | 无问题 |

---

## 6. 真实环境验证（BLOCKED / UNVERIFIED）

| 项目 | 状态 | 原因 |
|---|---|---|
| 三渠道真实上游目录/授权/价格获取 | BLOCKED | 未提供授权测试 Key，权限策略禁止读取/导出真实凭据 |
| 真实模型调用与 usage | BLOCKED | 同上 |
| Uter 实际扣费与 BillingPriceSnapshot 真实性 | UNVERIFIED | 需授权测试账户与可识别的监测请求 ID |
| 供应商正式账单对账 | BLOCKED | 无正式账单数据 |
| Playwright 创建/编辑渠道与监测 E2E | UNVERIFIED | 本轮未执行（需独立测试栈与种子账号） |

未以 Mock 冒充真实验证，未把代码修复描述为生产验证。

---

## 7. 剩余风险与未闭环项

1. **P0/P1 代码缺陷**：用户点名的 5 项中，1–4 已修复，5 为 PARTIALLY_VERIFIED（代码冻结机制存在，真实验证缺失）。无已确认未修复的 P0。
2. **映射变更旧价失效（Uter-API）**：历史报告遗留项，本轮未专项修复，需独立回归（报告标记 UNVERIFIED）。
3. **加价缩放失败统一 needs_review**：历史报告遗留项，未专项修复。
4. **监测渠道列表过滤（4.6）**：`GetUpstreamMonitorChannels` 未过滤草稿/禁用/删除渠道，本轮未修改，标记风险项。
5. **监测模型上下线/无有效价格过滤（4.5 部分）**：本轮实现了「属于渠道当前模型集合」的边界与执行时交集，但「无有效计费价格」的具体判定未纳入。
6. **真实环境**：全部 BLOCKED，见 §6。
7. **测试 flake**：controller 全量首次 1 项失败（并发共享 DB），复跑通过，属已知隔离问题。

---

## 8. 最终结论

```text
代码级：PASS（用户点名 1–4 项修复完成；BILL-1 代码冻结机制存在）
真实调用/扣费/账单：BLOCKED / UNVERIFIED
综合状态：PARTIALLY_VERIFIED
不具备完整生产验证通过条件
```

核心判断已满足：**监测显示通过但实际计费依据错误**的风险从根因上缓解——对账改用同一请求、同一冻结快照重算理论金额，缺失依据一律 `unverified` 而不再误判 MATCH；三个渠道共用监测框架但各用自己的渠道快照字段。
