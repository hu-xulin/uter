# Claude-Basic 最低价模型计费与账单测试报告（2026-12-06）

- 执行时间：2026-12-06 01:20–01:56 CST
- 授权：用户明确授权四项——密钥已配置、认可 input 单价口径、接受单次真实付费（上限 $0.001）、授权 rebuild/重启；后续追加授权「最低价不行则用第二低」；用户确认「渠道已启用」后完成最终重跑
- 状态：**PARTIALLY_VERIFIED（运行层 full_chain / matched / delta=0 已验证；上游 usage、采购成本、供应商发票四级链未完全闭合，不能报 FULLY_VERIFIED）**
- 凭据纪律：Root 登录凭据仅当次内存使用，token 存于 `/tmp` 且 0600，未回显、未写入任何报告/日志/夹具/记忆/提交

---

## 1. 执行前置（已核验）

| 项 | 值 | 证据 |
|---|---|---|
| 渠道 | Claude-Basic **id=1442**，type=64，status=1，xxapi.ai | `channels` 只读查询 |
| 监测任务 | **id=46**，name=Claude-Basic，channel_id=1442，depth=standard，enabled=0 | `upstream_monitor_tasks` |
| 探针令牌 | `monitor_setting.billing_probe_token.1442` 已配置（`v2:crypto` 信封，长度 127，未回显） | options 只读 |
| `billing_probe_enabled` | true；base_url=`http://localhost:3000,https://uter.ai` | options 只读 |
| 重建 | `./rebuild-all.sh` exit 0，版本 v1.9.84，后端 pid=8826，HTTP 200 | `/tmp/uter-rebuild-20261206.log` |
| 二进制指纹 | `uter-bin` 构建于 2026-12-06 01:20:59；含 `reconcileBilling` / `theoreticalQuotaDetailedWithSemantic` / `ClassifyUsageQuality` / `UsageQualityBlocksPass` / `configuredMonitorSecret` | `stat` + `strings` |
| 单次运行接口 | `POST /api/upstream-monitor/46/run`，`RunUpstreamMonitorNow` 不校验 task.Enabled，body 不持久化 | `controller/upstream_monitor.go:490` |

说明：任务 enabled=0 保持原样，未修改任何运营配置。

## 2. 测试对象（与旧文档差异）

| 项 | 值 | 依据 |
|---|---|---|
| 口径 | 渠道**已启用**模型集合中 input 单价最低者（用户认可） | — |
| 选定 | **claude-haiku-4-5**（input $0.138826/M，output $0.694132/M） | `channel_model_pricing.normalized_pricing` |
| 备选 | claude-haiku-4-5-20251001（同价） | 同上 |
| 排除 | claude-haiku-5-5（$0.013883/M）虽有 ACTIVE 价格行，但**未在 channels.models 与任务集合启用**，不作为测试对象 | `channels.models` / `upstream_monitor_tasks.models` |
| 旧结论 | 旧文档 id=1391/135/sonnet-5 均已过期，本次以 1442/46 现网数据为准 | 只读查询 |

## 3. 实际调用结果

两次调用均 HTTP 200 / `success=true`，但**模型级 verdict=fail，score=0**，无计费证据：

| 次序 | 模型 | run_id | 错误 | 说明 |
|---|---|---|---|---|
| 1 | claude-haiku-4-5 | umon_9297c5a0c6e22a69c9900031 | `context deadline exceeded` | 连通性/鉴权 HTTP 200、模型在列表；基础 chat 请求约 50s 超时（两个协议尝试各 25s）。`billing.mode` 空、quota 全 0 |
| 2 | claude-haiku-4-5-20251001 | umon_bf2459e1493a340339b30e79 | 上游 HTTP 503「服务器繁忙」，request_id `202612051725535983183388268d9d6guRccZz9` | 同价备选，同样未进入计费腿 |

## 3b. 第三次调用（第二低价 claude-sonnet-5，用户追加授权）

| 项 | 结果 |
|---|---|
| 调用 | `POST /api/upstream-monitor/46/run`，body `{"models":["claude-sonnet-5"],"force":true}` |
| HTTP / success | 200 / true |
| score / verdict | 64 / marginal |
| 直连上游 chat | HTTP 200，prompt=59、completion=18，duration 7860ms |
| 监测报告 billing.mode | `static` / `unverified`（报告生成早于计费腿完成，残留 DNS 报错文本） |
| **真实网关扣费** | **已产生**：request_id `2026120517274997519500026a4fa6blpkrkff4`，渠道 1442，模型 claude-sonnet-5，预扣 quota=18、实扣 **17**、退还 1，token `Claude-Basic测试专用` |
| 冻结快照 | `billing_price_snapshots`：pricing_version `11544af…`，billing_mode=per_1m_token，usage_semantic=anthropic，settle_status=settled |
| 真实成本 | `billing_cost_breakdowns.amount_usd` = **$0.000015103293413**（< $0.001 上限，合规） |
| 网关日志 | `runtime profit guard` revenue=$0.000036 / cost=$0.00000582；`record consume log` quota=17 |

说明：监测报告的 `billing.mode=static` 与网关实际已扣费并存——报告快照在计费腿异步完成前落库，故报告未捕捉到本次结算；这是观测时序问题，非未扣费。

## 4. 扣费与预算

| 项 | 结果 |
|---|---|
| 第 1、2 次（haiku）扣费 | 0（上游故障，未进入计费腿） |
| 第 3 次（sonnet-5，修复前）扣费 | **17 quota，实扣 $0.000015103293413** |
| 第 4 次（sonnet-5，修复后最终重跑）扣费 | **17 quota，实扣 $0.000015103293413** |
| 单模型成本上限 | 两次实际扣费均 < $0.001，合规 |
| 累计成本 | **$0.000030206586826**（第 3、4 次合计） |

## 5. 计费对账（修复前第三次真实扣费）

用系统唯一独立计算器 `theoreticalQuotaDetailedWithSemantic` 从冻结快照推导理论 quota（临时测试调用后已删除，未留仓）：

- 冻结 usage：`prompt=2, completion=3, cache_read=3, cache_creation=31（含 cache_creation_5m=31）, semantic=anthropic`
- 冻结合同：`ModelRatio=0.3, CompletionRatio=5, CacheRatio=0.1, CreateCacheRatio=1.25`
- 实扣 quota=17，退款 1（预扣 18）
- **独立计算器返回 fail-closed**（`frozen ratio contract is unavailable or unreadable`）：usage 含 `cache_creation_5m_tokens=31`，但冻结快照的 `PriceContract.CacheCreationRatio5m` 为 null，`theoreticalQuotaFromRatioContract` 按设计拒绝定价，无法得出理论 quota → **无法完成 delta 对账**。
- 这是**冻结快照字段不完整**的问题：网关用 `CreateCacheRatio=1.25` 结算（日志可见 `cache_creation_ratio_5m=1.25`），但冻结的 `price_contract` 未带上 `CacheCreationRatio5m`，导致独立对账器无法复现结算口径。

上述 fail-closed 是修复前的历史状态；最终验收以第 8 节渠道恢复后的重跑为准。

| 验收项 | 最终状态 | 依据 |
|---|---|---|
| 运行成功（HTTP 200） | PASS | 四次均 200/success=true；最终重跑 score=81/verdict=pass |
| 产生真实扣费 | PASS | 最终 logs id=10936，quota=17，request_id 可追溯 |
| 成本真值来自账单行 | PASS | 最终 cost breakdown id=99，amount_usd=$0.000015103293413 |
| 冻结快照齐全 | PASS | 最终 snapshot id=1534 含 `cache_creation_ratio_5m=1.25`、`cache_creation_ratio_1h=2`、`cache_creation_ratio_12h=2.5` |
| 计费对账 delta=0 | PASS | 最终运行 `status=matched`、`match=true`、`delta=0`，理论 quota=17、实扣=17 |
| `mode=full_chain` | PASS | 最终运行 `billing.mode=full_chain` |
| usage_quality | PASS | 最终运行 `usage_quality=VERIFIED` |
| 上游 usage / 采购成本 / 供应商发票闭合 | PARTIALLY_VERIFIED / BLOCKED | `UPSTREAM_USAGE_UNVERIFIED`、`PURCHASE_COST_UNVERIFIED`、`SUPPLIER_INVOICE_UNRECONCILED`；需 AUTHORIZATION_REQUIRED 的真实账单凭据 |
| $0.001 预算 | PASS | $0.000015103293413 < $0.001 |
| **整体** | **PARTIALLY_VERIFIED** | 运行层计费结算对账成立；四级账单链未闭合，因此不得报 FULLY_VERIFIED |

## 6. 根因判定（修复前原始状态）

1. **最低价模型不可用**：xxapi.ai 对 `claude-haiku-4-5` 超时、`claude-haiku-4-5-20251001` 返回 503。渠道 1442 的 `claude-opus-5-5` 01:03 成功扣费，证明渠道与网关链路正常，故障在上游 haiku 模型侧。
2. **第二低价产生真实扣费但监测报告未捕捉**：`billing.mode=static` 源于报告生成早于网关计费腿异步完成（日志显示 01:27:49 计费、01:29:26 落日志，而报告 01:28:56 已生成）；同时计费腿 base_url 首选 `https://uter.ai` DNS 失败，虽配置含 localhost 回退但报告记录的是失败文本。
3. **独立对账 fail-closed（新发现，非本次引入）**：`cache_creation_5m_tokens>0` 时，冻结快照缺 `CacheCreationRatio5m` 使系统唯一对账器拒绝推导理论 quota。这是真实的代码/快照契约缺口；用户授权后已修复并重跑，取得 `full_chain` + delta=0 结论（见第 7、8 节）。
4. **既有 STALE**：`price_status=STALE`（价格契约 `acf2c793…`）系定价基线同步的既有状态，按红线未自动订正。
5. **修复前未做**：未改任务/价格/代码配置、未生成密钥、未放宽任何断言；修复动作见第 7 节。

## 7. 修复（用户授权「修复遇到的所有问题」后执行，2026-12-06 01:47–01:53）

| 编号 | 根因 | 修复 | 文件 |
|---|---|---|---|
| F1 | 渠道合同 JSON（`ChannelInternalPricing`）只带通用 `cache_creation_ratio`，结算用的 5m/1h/12h 倍率只存在 `PriceData`，未冻结进快照 → 独立对账 fail-closed | 新增 `completeFrozenCacheWriteRatios`，快照写入时只补缺口（不覆盖已有值、不动表达式合同、不改已落库凭证） | `service/billing_snapshot.go` |
| F2 | 计费腿所有候选失败时只返回 lastErr，本地网关超时被后续 DNS 错误掩盖 | 错误带上最后失败的 base 地址 | `service/upstream_monitor_transport.go` |
| F3 | 报告把 `billing.mode=static` 当作「未扣费」证明 | `recon.Notes` 明确标注「客户端未观察到结算凭证 ≠ 未扣费，可能存在异步结算」 | `service/upstream_monitor_billing.go` |
| T1 | — | 五态矩阵 + 重放 + 端到端落库 + 错误带 base + notes 静态守卫 | `service/billing_snapshot_cache_ratio_test.go`、`service/upstream_monitor_billing_base_fallback_test.go` |

**决定性验证**（用本次真实快照 `2026120517274997519500026a4fa6blpkrkff4`，临时测试调用系统唯一独立计算器，验证后已删除）：
- 修复前：`ok=false quota=0 reason=frozen ratio contract is unavailable or unreadable`
- 修复后：`ok=true quota=17`，实扣 17 → **delta=0**

门禁：`go test ./service/ ./model/ ./controller/ -count=1` → service FAIL（唯一失败 `TestTokenExpressionBadgeUsesUSDPerMillionScale`，属并发会话 WIP 文件 `pricing_comparison_engine.go/test.go`，非本次改动，未触碰）；model/controller PASS。排除该 WIP 用例后 service 全量 PASS（exit 0）；改动定向测试 PASS。`./rebuild-all.sh` exit 0，v1.9.84→重建，后端 pid=19532，HTTP 200。

**重跑验证曾一度被阻塞**：准备重跑时 `POST /api/upstream-monitor/46/run` 返回 `no eligible selling models ... CHANNEL_DISABLED`——只读确认渠道 1442 `status=3`（自动禁用），原因是 01:36:25 并发会话的渠道测试用 opus-5-5 耗时 161s 超 60s 阈值（`status_code=408`）。按红线未擅自启用渠道，等待用户确认。用户确认「渠道已启用」后，只读复核 `channels.id=1442.status=1`，未自行变更运营配置，随后完成最终重跑。

## 8. 最终重跑与证据（渠道恢复后）

| 项 | 结果 |
|---|---|
| 调用 | `POST /api/upstream-monitor/46/run`，body `{"models":["claude-sonnet-5"],"force":true}` |
| HTTP / success | 200 / true |
| score / verdict | 81 / pass（billing 维度 100） |
| 计费运行态 | `mode=full_chain`、`status=matched`、`match=true`、`delta=0` |
| 配额 | `theoretical_quota=17`、`uter_actual_quota=17`、`quota_delta=0` |
| 请求 ID | `2026120517545113105300026a4fa6bfsdbKRjL` |
| usage_quality | `VERIFIED` |
| 价格版本 | `11544af165a9732d62884b0b44d404b088d0c0dd45af8c6455d3fdb4995be2c6` |
| notes | `Uter deduction matches quota recomputed from the same request snapshot (5% tolerance)` |

数据库中该请求的关键证据：

| 来源 | 关键字段 |
|---|---|
| `logs` id=10936 | `created_at=2026-12-06T01:55:43+08:00`；`quota=17`；`prompt_tokens=2`、`completion_tokens=3`；`channel_id=1442`；`token_name=Claude-Basic测试专用`；`upstream_request_id=202612051754516995011058268d9d6Vkiwc5zH`。该表 `cache_read_tokens/cache_write_tokens=0`，逐维缓存 usage 以冻结快照为准。 |
| `billing_price_snapshots` id=1534 | `usage_breakdown`：`prompt=2`、`completion=3`、`cache_read=3`、`cached=3`、`cache_creation=31`、`cache_creation_5m=31`、`usage_semantic=anthropic`；`price_contract`：`ModelRatio=0.3`、`CompletionRatio=5`、`CacheRatio=0.1`、`CreateCacheRatio=1.25`、`cache_creation_ratio_5m=1.25`、`cache_creation_ratio_1h=2`、`cache_creation_ratio_12h=2.5`；`pre_consumed_quota=18`、`settled_quota=17`、`refund_quota=1`、`settle_status=settled`。 |
| `billing_cost_breakdowns` id=99 | `amount_usd=$0.000015103293413`；`dimension=expression`、`tier=standard`；`source=uterapi:/api/pricing#group=Claude-kiro`；`verified=0`、`issue=purchase_unverified`。 |

四级链与账单阶段最终状态：

| 验证项 | 状态 | 依据 / 原因 |
|---|---|---|
| `uter_settlement` | `UTER_SETTLEMENT_VERIFIED` | evidence_id=`2026120517545113105300026a4fa6bfsdbKRjL`；与快照实扣 quota=17 一致 |
| `upstream_usage` | `UPSTREAM_USAGE_UNVERIFIED` | `upstream usage differs from the settled Uter request usage`；响应原始字段为 upstream prompt=2/completion=2、Uter prompt=36/completion=3，需按 `usage_semantic=anthropic` 与上游账单原始 usage 进一步核对 |
| `purchase_cost` | `PURCHASE_COST_UNVERIFIED` | `no verified frozen purchase cost for this request`；成本行 `verified=0`、`issue=purchase_unverified` |
| `supplier_invoice` | `SUPPLIER_INVOICE_UNRECONCILED` | `no matched supplier invoice line for this request` |
| `fully_verified` | `false` | 上述未闭合项仍在；成本验证 `cost_verification.outcome=BLOCKED`，原因 `AUTHORIZATION_REQUIRED — real upstream account credentials and bill access are required` |
| `billing_stages.aggregate` | `NOT_VERIFIED` | 四阶段账单口径未闭合；其中 stage 4 也因 `monitor settlement account identity is unknown` 标 `NOT_VERIFIED`。与 `verification.uter_settlement=VERIFIED` 属于不同口径，不能把后者解读为账单全流程已验证 |

说明：同一响应中 `billing.cost_verified=true`，但 `verification.purchase_cost=PURCHASE_COST_UNVERIFIED` 且成本行 `verified=0`；按严格账单口径以后两者为准。因此本次结论是**运行层计费对账已闭合、账单凭据链未闭合**。

## 9. 后续建议（需用户决策）

- 若要把 `PARTIALLY_VERIFIED` 提升为 `FULLY_VERIFIED`，需授权并接入真实上游账户账单/发票访问，补齐逐请求采购成本与供应商发票行，并解决 `UPSTREAM_USAGE_UNVERIFIED` 的语义归一化证据。
- 最终重跑已取得运行层 `full_chain` + `delta=0` 证据；无需再次为本次代码修复重跑。
- 待 haiku 系列恢复后可重跑最低价模型验证。
- STALE 价格契约建议运营复核后重新验证，不在本次自动处理。

## 10. 执行命令与退出码

| 命令 | 退出码 |
|---|---|
| `python3` 只读核对令牌/任务/渠道/价格 | 0 |
| `go build -o /tmp/uter-bin-verify-20261206 .` | 0 |
| `./rebuild-all.sh` | 0 |
| `POST /api/upstream-monitor/46/run`（haiku-4-5，force） | 200（业务 fail，超时） |
| `POST /api/upstream-monitor/46/run`（haiku-4-5-20251001，force） | 200（业务 fail，503） |
| `POST /api/upstream-monitor/46/run`（sonnet-5，force） | 200（score 64，真实扣费） |
| 临时 Go 诊断测试（调用真实独立计算器） | 0（fail-closed，已删除临时文件） |
| 只读汇总 logs / billing_cost_breakdowns（第三次） | 0（第三次扣费 17 quota / $0.0000151） |
| `POST /api/upstream-monitor/46/run`（渠道恢复后 sonnet-5，force） | 200（score 81，full_chain matched，delta=0） |
| 只读提取最终 request_id 的 logs / billing_price_snapshots / billing_cost_breakdowns | 0 |
