# Claude-Basic 监测任务重新测试报告（2026-12-06 14:02–14:08）

> 本报告只记录本次按最新 SOP 重新运行监测任务的四次尝试，不整合历史测试。
> 结论先行：**BLOCKED — EVIDENCE_INCOMPLETE**。实际毛利率不可计算；理论基准 53.9137% 只能作规则参考，不能当实测结果。

## 1. 前置核对

| 项 | 结果 |
|---|---|
| 运营配置的用户授权密钥 | `monitor_setting.billing_probe_token.1453` 已配置，长度 127，非掩码 |
| 备用计费地址 | `monitor_setting.billing_probe_base_url=http://localhost:3000,https://uter.ai`；`localhost` 可解析，`uter.ai` 本机不可解析，但本地地址排在首位 |
| 渠道状态 | 初始为 `status=3`（自动禁用）；经用户授权后备份数据库并通过 API 启用，复核为 `status=1` |
| 数据库备份 | `/tmp/uter-oneapi-before-reenable-1453-20261206.db`，权限 0600 |
| 监测任务 | 任务 `55`，`enabled=0`（手动运行），`probe_depth=standard`，`timeout=60s` |
| 运行二进制 | 三项修复符号 `snapshotOfficialReferencesAllowStale` / `attachUterAPICreditGroupPurchaseCost` / `resolveOfficialUSD` 均 PRESENT |

未修改密钥、价格、模型列表或任务配置；渠道启用是用户明确授权后的操作。

---

## 2. 本次运行记录

四次均通过管理 API 单模型 scope 运行，未使用一次调用覆盖全部模型。

| 报告 ID | 请求模型 | 运行方式 | 时间 | 结果 | 计费腿 |
|---|---|---|---|---|---|
| 5493 | `claude-sonnet-5-5` | 普通单次 | 14:02:39 | `score=0 / fail`，`context deadline exceeded` | `billing.mode` 空，无 `uter_request_id` |
| 5494 | `claude-sonnet-5-5` | `force=true` 重试 | 14:03:30 | `score=0 / fail`，`context deadline exceeded` | 同上 |
| 5495 | `claude-opus-5-5` | 按价格顺序换模型 | 14:04:39 | `score=0 / fail`，`context deadline exceeded` | 同上 |
| 5496 | `claude-haiku-4-5` | 再换低价模型 | 14:06:37 | `score=0 / fail`，`context deadline exceeded` | 同上 |

`claude-sonnet-5-5` 是用户点名要重测的模型，两次均为上游/网关侧超时，未产生可归因扣费；按用户既有规则“没发生调用就换下一个模型”，继续测试了 opus-5-5 与 haiku-4-5，仍无计费腿。

---

## 3. 监测指标失分原因

四次报告的维度表现完全一致：

| 维度 | 结果 | 说明 |
|---|---|---|
| `connectivity` 连通性与鉴权 | 100 分 | 模型列表端点可达，鉴权 HTTP 200 |
| `availability` 模型可用性 | 100 分 | 目标模型在上游模型列表中 |
| `basic_chat` 基础对话 | 0 分 | `context deadline exceeded`，硬门禁 `generation_unavailable` |
| `capabilities` / `streaming` / `latency` / `stability` / `billing` / `errors` / `async_task` / `observability` / `identity` / `security` / `consistency` | 0 分并 skipped | 最小生成请求失败后无观测，状态为 `UNVERIFIED` |

**失分根因**：不是价格、密钥或模型列表问题，也不是计费公式错误；是网关到上游的生成请求在 60 秒客户端超时内没有返回。由于最小生成请求失败，后续 11 个维度被跳过，总分被硬门禁压到 0。

**不能这样解释**：不能把 `billing=0`、`identity=UNVERIFIED`、`security=UNVERIFIED` 说成模型能力或计费规则缺陷；这些只是没有发生观测。

---

## 4. 同时间窗扣费的真实来源（已查清）

超时后按 SOP 追加查询 `logs`，发现三条扣费日志。进一步追踪后确认它们**不是恶意扣费，也不是本次监测 scope 产生**，而是系统自带的自动渠道测试：

| 日志 ID | 模型 | 时间 | quota | 对应系统任务 |
|---|---|---|---:|---|
| 11003 | `claude-opus-5-5` | 14:03:36 | 154 | `176625` 创建 14:03:32、完成 14:03:36 |
| 11004 | `claude-opus-5-5` | 14:05:04 | 154 | `176632` 创建 14:05:02、完成 14:05:04 |
| 11005 | `claude-opus-5-5` | 14:06:31 | 154 | `176640` 创建 14:06:28、完成 14:06:31 |

证据链：

- 三条日志的 `token_name='Model test'`、`content='Model test'`，这是 `controller/channel-test.go#testChannel` 写入 consume log 的固定标记；
- 对应时刻存在 `system_tasks.type=channel_test` 任务，完成时间与日志创建时间逐秒一致；
- 系统配置 `monitor_setting.auto_test_channel_enabled=true`、`monitor_setting.auto_test_channel_minutes=1`，缺省模式为 `scheduled_all`，即每分钟自动付费测试；
- 渠道 `1453.test_model` 为空，`testChannel` 取 `channels.models[0]`，该渠道第一个模型正是 `claude-opus-5-5`；
- 今日该渠道共有 49 笔 `Model test` 日志，合计 2665 quota（约 `$0.00533`），说明这是持续性后台行为，不是偶发异常。

因此这三条日志**不能作为本次监测计费腿**，也不据此计算毛利；但它们揭示了另一个真实风险：无人确认的自动付费测试会污染计费证据并造成重复扣费。

**处置**：经用户授权，先备份 `/tmp/uter-oneapi-before-disable-auto-channel-test-20261206.db`（0600），再通过管理 API 将 `monitor_setting.auto_test_channel_enabled` 从 `true` 改为 `false`，复核配置已为 `false`。关闭前最后一次自动任务为 14:45:38；关闭后未再新增 `channel_test` 任务。

---

## 5. 冻结快照缺口

同时间窗产生三条 `billing_price_snapshots`：

| 快照 ID | 时间 | `usage_breakdown` | 与日志 request_id 一致 |
|---|---|---|---|
| 1601 | 14:03:36 | 空 | 否 |
| 1602 | 14:05:04 | 空 | 否 |
| 1603 | 14:06:31 | 空 | 否 |

同时 `billing_cost_breakdowns` 在对应时间窗**没有任何行**。

这说明超时后可能出现“日志已扣费、快照不完整、成本行缺失”的异步结算缺口。按 SOP，冻结快照必须同时具备唯一 request_id、非空 usage、usage_semantic 与成本行；当前不具备，因此 fail-closed，不能推导实际成本。

---

## 6. 毛利率

| 口径 | 数值 | 是否可作为本次实测 |
|---|---:|---|
| 可归因收入 | 无 | 否（本次 scope 无 `uter_request_id`） |
| 可归因成本 | 无 | 否（无 `billing_cost_breakdowns.amount_usd`） |
| 实际毛利率 | **不可计算** | 否 |
| 理论基准毛利率 | **53.9137%** | 仅规则基准，不是实测 |

理论基准来源：日志 `admin_info` 显示 `model_ratio=0.6`、`completion_ratio=5`、`group_ratio=1`、`prompt=1`、`completion=51`，推得理论 quota `round((1 + 51×5)×0.6×1)=154`；采购表达式给出理论采购成本 `$0.00014194568609739`，相对 quota 收入 `$0.000308` 的理论毛利率为 `53.9137%`。

**该数字不得写成实测毛利率**：没有同请求收入凭证、没有冻结成本行、没有供应商账单行。

---

## 7. 调用链是否符合 Uter 规则

可验证部分：

- 连通性与鉴权通过，说明运营配置的渠道探针密钥可被监测系统解密并使用。
- 模型列表可见，说明 `claude-sonnet-5-5`、`claude-opus-5-5`、`claude-haiku-4-5` 均在任务/渠道可见范围内。
- 按次 scope 只缩小集合，没有写回任务配置。
- 价格证据 `price_status=VERIFIED`，`price_freshness=CURRENT_VERIFIED`，来源 `uterapi:/api/pricing`，没有出现 STALE 误拦或成本上限硬停。

不可验证部分：

- 下游用户 → Uter 网关计费腿：本次 scope 没有返回 `uter_request_id`，无法闭合。
- Uter 网关 → 上游账单行：没有取得本次 scope 的供应商账单行；未用推算金额反造发票。
- 四级链：`upstream_usage` / `uter_settlement` / `purchase_cost` / `supplier_invoice` 全未闭合，`fully_verified=false`。

结论：**前置规则符合，但调用链未闭合**。不能宣称本次验证通过。

---

## 8. 针对性改进

1. **计费测试前关闭自动渠道测试**：已通过 API 将 `monitor_setting.auto_test_channel_enabled=false`；这是防止后台重复付费与证据污染的第一道门禁。
2. **超时后必须补查结算日志**：监测客户端 `context deadline exceeded` 不等于没有调用；按渠道+模型+时间窗查询 `logs`，但有日志仍必须按 request_id 归因，时间接近不算证据。
3. **修复异步结算快照缺口**：若网关在客户端超时后仍落 quota，应同步落完整 `usage_breakdown`、`usage_semantic` 和 `billing_cost_breakdowns`，避免“有扣费无成本”。
4. **报告保留超时态 request_id**：即使响应超时，也应尝试从日志补写 `uter_request_id`，否则 full_chain 永远无法重算。
5. **把 60s 超时视作基础设施失败**：不计入模型能力缺陷；后续 skip 维度标 `UNVERIFIED`，不标 PASS 或 MISMATCH。
6. **xxapi 侧继续只读核对**：本次未取得可归因账单行，禁止用 Uter 自身成本反造供应商发票。

以上第 1、2、5 条已写入 `docs-dev/billing/BILLING-TEST-SOP.md` 反例 #27–#29 与最佳实践 #15/#16。

---

## 9. 最终状态

**BLOCKED — EVIDENCE_INCOMPLETE。**

已完成：运营配置核对、渠道授权启用、四次单模型监测、指标分层、重复扣费根因追踪、关闭自动渠道测试、理论基准计算、SOP 反例补充。

未完成：同请求计费腿、完整冻结快照、成本行、供应商账单行、实际毛利率、`FULL_VERIFIED`。

下一步建议：在 xxapi 侧确认 14:03–14:07 是否有与本次 scope 对应的账单行；若确认是超时异步结算，应修复“日志先落、快照/成本行缺失”的链路后，再用新请求重新验证，不对本次缺证据数据补造闭环。
