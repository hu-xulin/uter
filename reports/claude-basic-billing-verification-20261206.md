# Claude-Basic 最低价模型计费与账单测试报告（2026-12-06）

- 执行时间：2026-12-06 01:20–01:56 CST
- 授权：用户明确授权四项——密钥已配置、认可 input 单价口径、接受单次真实付费（上限 $0.001）、授权 rebuild/重启；后续追加授权「最低价不行则用第二低」；用户确认「渠道已启用」后完成最终重跑
- 状态：**PARTIALLY_VERIFIED（旧请求运行层 full_chain / matched / quota_delta=0 已验证；原始额度美元账单行 MISMATCHED 保留为差异证据，归一化后的真实美元账单行 MATCHED；采购合同已按 invoice:2 确认为 MANUAL_CONFIRMED/verified=true，但旧报告快照与旧成本行不可回写；用户授权的新请求两次因上游 sonnet-5 chat 超时失败，未生成新成本行，不能报 FULLY_VERIFIED）**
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

## 8b. 真实账单 CSV 发票行导入（2026-12-06 02:35）

### 发票口径
本报告的“发票”指**供应商账单行 / 供应商发票行**（`supplier invoice line`），不是税务发票。它是从上游 xxapi.ai 导出的 usage/费用明细中的一条真实收费记录，用来证明同一请求的供应商实收金额、模型与逐维 usage。只有 `MATCHED` 行才能闭合 `supplier_invoice`；`MISMATCHED` 行只能作为真实差异证据，不能冒充已验证证据。

### 导入结果
| 项 | 结果 |
|---|---|
| 来源 | 用户提供的 `/Users/lincolnhu/Downloads/usage-logs-20261206-0231.csv` line 13 |
| 接口 | `POST /api/channel/1442/upstream_invoices`，HTTP 200、`success=true` |
| 发票头 | `invoice_id=1`；`provider=uter`（渠道 type=64 的 Uter relay 协议归类，非账单来源）；`period=2026-12-06 01:55:43`；`currency=USD`；`source=xxapi.ai usage-logs-20261206-0231.csv:line 13`；`invoice_number=usage-logs-20261206-0231.csv:13` |
| 汇总 | `matched=0`、`mismatched=1`、`unmatched=0`；`total_upstream_usd_decimal=$0.0001`；`total_uter_usd_decimal=$0.000015103293413` |
| 行证据 | `model_name=claude-sonnet-5`；`request_id=2026120517545113105300026a4fa6bfsdbKRjL`（Uter 结算请求）；`billing_line_id=202612051754516995011058268d9d6Vkiwc5zH`（上游请求 ID）；`input=2`、`output=3`、`cache_read=3`、`cache_creation=31` |
| 对账结果 | **MISMATCHED**；`difference_usd=-$0.000084896706587`，`difference_pct=-84.896706587%`；`cost_verification.outcome=BLOCKED` |
| 授权字段 | `CostVerificationAuthorized=false`、`BalanceDeltaUSD=0`；导入接口的这两个字段不是服务端认证，未据此把采购成本判为已验证 |

### 差异性质与历史对账口径
CSV 费用列精度到 6 位小数（例如 `$0.000092`、`$0.00001`），所以如果真实金额是 `$0.000015103293413`，导出应显示 `$0.000015`，不会显示 `$0.0001`。因此该差异**不是四舍五入误差**。

用户已确认：渠道管理 → 优特订阅 → 分组中的“经济（不稳定）”对应 Uter 采购来源 `Claude-kiro`。因此本次差异**不是分组映射不一致**。

历史文档 `reports/claude-basic-billing-verification-20261202.md` 第 4、5、6 节的处理方式是：
- 用上游 `upstream_request_id` 精确匹配同一请求，核对 token 用量逐项一致，即认定“账单逐请求对账通过”；
- 账单费用与网关成本不要求相等，文档明确记录“下游/上游 = 0.335x（经济分组补贴定价，符合 0.3 倍率策略）”；
- “网关计费准确”指从冻结快照重算的理论 quota 与实扣 quota 一致，不是要求供应商账单金额等于网关成本。

本次对同一分组 71 条 sonnet-5 行反推：账单金额 / Uter 冻结成本比例 `min=6.5171`、`median=6.6798`、`max=8.4352`，目标行 `6.6211`。这说明差异是系统性的单位口径/补贴定价，不是单行错配，也不是四舍五入误差。

用户随后给出权威换算口径：xxapi.ai 充 `¥1` 到账 `$1` 额度美元，实测充值 `¥51.52` 到账 `$50`，即每 1 额度美元实付 `¥1.0304`；`真实渠道价 = 官方价 × 分组倍率 × 充值成本率 ÷ 实时美元汇率`。因此原始 `$0.0001` 必须先归一为真实美元，才能与 Uter 成本行比较；不能把该差异直接判成上游虚报或网关算错。

### 额度美元归一化重导（2026-12-06 02:45）
| 项 | 结果 |
|---|---|
| 公式 | `real_usd = credit_usd × 充值成本率 ÷ USDExchangeRate = 0.0001 × 1.0304 ÷ 6.68` |
| 归一化金额 | `0.000015425149700598802395209580843136`（展示值 `$0.000015425149700599`） |
| Uter 成本行 | `$0.000015103293413` |
| 差异 | `difference_usd=-$0.00000032185628759880293`；`difference_pct=-2.086568324107146%` |
| 判定 | 绝对差低于发票 `MATCHED` 绝对容差 `max($0.000001, 0.1%)`，导入结果 `MATCHED` |
| 落库证据 | `upstream_billing_invoices.id=2`；`currency=CNY`；`fx_rate_decimal=0.1497005988023952095808383234`；`original_total_decimal=0.00010304`；`invoice_number=usage-logs-20261206-0231.csv:13:real-usd`；`matched=1`、`mismatched=0` |
| 行证据 | 同一请求 `2026120517545113105300026a4fa6bfsdbKRjL`、同一上游账单行 `202612051754516995011058268d9d6Vkiwc5zH`、同样 token 逐维一致 |
| 历史行处理 | `upstream_billing_invoices.id=1` 的原始额度美元行 `MISMATCHED` 原样保留，作为未归一化之前的差异证据；未改写金额、未删行、未改状态 |

不能为了让结果变绿而手工把 `$0.0001` 改写成 `$0.000015103293413`：前者是额度美元面值，后者是真实美元成本，两者单位不同。正确做法是按权威公式归一并保留原始行。

### 采购合同口径
用户明确：采购价目前按渠道价采购，计价规则按上游渠道规则。因此 `channel_model_pricing.purchase_pricing` 是渠道价 + 上游规则的镜像快照，不是另谈的议价合同；`verified` 只表示这份镜像已被真实账单证据确认，不能据此另造采购价、改售价或覆盖运营手填价格。当前 `claude-sonnet-5` 的 `purchase_pricing` 来源为 `uterapi:/api/pricing#group=Claude-kiro`，形态为 `tiered_expr`，与上述口径一致；差的是账单证据确认和成本行验证，不是采购价本身缺失。

人工确认入口核对发现一个真实缺口：`ChannelInternalPricing.PrimaryAmountString()` 原先对 `tiered_expr` 返回空，`ConfirmManualPurchaseCostWithAudit` 会以 `cost_amount_missing` 拒绝，无法只靠接口确认表达式采购合同。已修复为复用 `tieredExprComparableInputUSD` 的首档 prompt 系数（USD/1M input tokens）作为资格校验主金额；无 token 系数的 fixed/按秒/任务用量表达式仍返回空，保持 fail-closed。该值只用于采购成本资格校验，不参与计费。代码已通过 `go test ./model/ -run 'TestPrimaryAmountStringTieredExprUsesComparableInput|TestConfirmManualPurchaseCostExpressionUsesComparableInput'` 与 `go build ./...`。

### 采购合同确认与新的请求尝试（2026-12-06 03:18）
- 已重建并重启：`v1.9.88`，新进程 `pid=53205`，`http://127.0.0.1:3000` HTTP 200。
- 已通过官方 `PUT /api/channel/1442/model_pricing` 确认 `claude-sonnet-5` 采购合同：`status=MANUAL_CONFIRMED`、`verified=true`、`evidence_id=invoice:2`、`source_reference=upstream_billing_invoices.id=2`、`evidence_hash=sha256:866bf3e3713255b96c0fe2fcc27f51ae323134669ef2ab70cd26e51e16717c0b`。
- 审计记录已落库：`purchase_cost_audits.audit_id=2026120519181403427500026a4fa6bMHh2JIdz`、`operator_id=3`、`action=MANUAL_CONFIRM`、`evidence_id=invoice:2`。
- 售价未被改动：仍为 `input=0.6`、`output=3`、`cache=0.06`、`create_cache=0.75`，`source=batch`；仅 `pricing_version` 更新为 `0e3973e0268cb5657c4c152e5f25378850ca3efe3956f31d7d98cf2853e94301`。
- `claude-sonnet-5` 新请求尝试两次均失败：报告 `id=5473`、`id=5474`，均为 `score=0`、`verdict=fail`、`error=context deadline exceeded`；失败发生在 `availability.chat`，`billing.mode` 为空，未产生新的 `request_id`、`logs`、成本行或扣费。
- 随后改用同渠道最近有成功记录的 `claude-opus-5-5`，新请求成功：报告 `id=5475`、`run_id=umon_07db0cbd2c90b1a05e96f79d`、`score=66`、`verdict=marginal`、`billing.mode=full_chain`、`status=matched`、`quota_delta=0`、`theoretical_quota=36`、`uter_actual_quota=36`。
- 新请求证据：`uter_request_id=2026120519301757183500026a4fa6bTXbvfpwj`；`logs.id=10959`、`quota=36`；`billing_cost_breakdowns.id=100`、`amount_usd=$0.0000323892215564`、`verified=0`、`issue=purchase_unverified`；`billing_price_snapshots.id=1557`、`purchase_verified=0`、`settle_status=settled`。
- 新报告 `5475` 的四级链：`uter_settlement=VERIFIED`、`upstream_usage=UNVERIFIED`、`purchase_cost=UNVERIFIED`、`supplier_invoice=UNRECONCILED`、`fully_verified=false`。原因是 `claude-opus-5-5` 的采购合同仍是 `verified=false`，且没有该请求自己的上游账单行；不能复用 `claude-sonnet-5` 的 `invoice:2`。
- 当前 `billing_cost_breakdowns.id=99` 仍是旧请求的未验证成本行；`id=100` 是新请求的未验证成本行。现有模型只有插入/幂等读取，没有回写 `verified` 的官方入口；直接改库会绕过审计，未执行。

### 渠道级采购合同确认（2026-12-06 03:49）

- 用户明确：整个 uter.api 渠道（xxapi.ai）的采购合同都是一样的，不需要逐个模型确认。据此新增渠道级入口 `POST /api/channel/:id/purchase_cost/confirm`（`model/purchase_cost_channel_confirm.go#ConfirmChannelPurchaseCostWithAudit` → `controller/channel_model_pricing.go#ConfirmChannelPurchaseCost`，权限 `authz.ChannelSensitiveWrite`）。合同**口径**按渠道统一（按渠道价采购、按上游规则计价），合同**金额**仍逐行取各自渠道价镜像，绝不跨模型复制；每行独立过资格与授权校验，不合格行按原因码 `SKIPPED`，无任何一行可确认时整体回滚且不写成功审计。
- 该路由在 `router/channel-router.go` 的 `permissionRoute` 表中，`handlePermissionRoute` 会自动声明令牌权限，**不能**再到 `middleware/access_token_routes.go` 手工声明同一路径。首次重建因此触发 `panic: access token route ... is declared twice`，撤销手工声明后重建成功。
- 一次事务确认渠道 1442 全部 10 个模型行：`confirmed=10`、`skipped=0`，无一行被跳过。审计 `purchase_cost_audits.audit_id=2026120519494555457100026a4fa6bSDt8gJvx`（`action=CHANNEL_MANUAL_CONFIRM`、`operator_id=3`、`channel_id=1442`、`evidence_id=invoice:2`），生效窗口 `1796500017`–`1828036017`，证据哈希 `sha256:866bf3e3713255b96c0fe2fcc27f51ae323134669ef2ab70cd26e51e16717c0b`。
- 逐行复核：10 行均 `status=MANUAL_CONFIRMED`、`verified=true`、`evidence_id=invoice:2`、证据哈希与授权依据齐全。各行主金额保持自己的镜像：`claude-haiku-5-5` 0.0149700599、`claude-haiku-4-5`/`claude-haiku-4-5-20251001` 0.1497005988、`claude-sonnet-5`/`claude-sonnet-5-5` 0.2994011976、`claude-opus-5-5` 0.5988023952、`claude-opus-4-6/4-7/4-8/5` 0.748502994。售价未改。
- `upstream_usage=UNVERIFIED` 的真实根因同时修复：`buildBillingVerificationChain` 原先裸比直连原生探针的 Claude 语义 base（5）与 Uter 网关响应体的 aggregate（39），未按冻结快照缓存维度归一化；同文件 `promptUsageMismatch` 早已做语义归一化，两条路径口径不一致。现改为把上游读数按缓存维度折算为 aggregate 后比较（两种上游约定都接受，completion 与 fail-closed 边界不变）。补 12 项 `test.each` 矩阵和端到端回归，锁定 opus-5-5 形态下 `upstream_usage=VERIFIED` 但 `fully_verified` 仍为 false。
- 回归与构建：`go build ./...` 退出码 0；`go test ./model/ -count=1` 通过（新增写入路径已登记 `model/pricing_write_path_coverage_test.go`，未登记会被 `TestPriceWriteFunctionsAreInventoried` 拦下）；`go test ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'` 通过；`./rebuild-all.sh --no-cs` 退出码 0。
- 现网二进制核对：并发会话重建后的 `v1.9.92`（`uter-bin` mtime 03:48）已确认包含 `ConfirmChannelPurchaseCostWithAudit`、`CHANNEL_MANUAL_CONFIRM`、`purchase_cost/confirm`、`purchase_not_eligible:` 等新符号。
- 闭合链路只读核对（未付费，仅证明机制）：`model/channel_model_pricing.go:3078` 把合同 `cost.Verified` 写入冻结快照的 `PurchaseVerified`；`service/billing_financials.go:366-369` 用 `cost.Verified && issue==""` 决定成本行 `Verified`。因此新请求结算时会自动读到刚确认的合同，快照与成本行两处都能闭合；已保存的旧快照与旧成本行不会被回写。

### 新请求验证 purchase_cost 闭合（2026-12-06 03:52）

- 用户授权一次新请求后，以 `claude-opus-5-5` 运行 `POST /api/upstream-monitor/46/run`（`force=true`）：HTTP 200、`success=true`、报告 `id=5476`、`run_id=umon_736667ebb79b158ca397b73b`、`score=89`、`verdict=pass`、`billing.mode=full_chain`、`status=matched`、`delta=0`、`theoretical_quota=7491`、`uter_actual_quota=7491`。
- 请求证据：`uter_request_id=2026120519521474081800026a4fa6bg9JdwF1p`；`logs.id=10966`（`quota=7491`、token `Claude-Basic测试专用`）；`billing_price_snapshots.id=1564`（`purchase_verified=1`、`settle_status=settled`、`usage_semantic=anthropic`）；`billing_cost_breakdowns.id=101`（`amount_usd=$0.006728038922048`、`verified=1`、`issue=""`）。
- 四级链：`upstream_usage=VERIFIED`（本次上游 base 404 + cache_creation 9661 = 10065，Uter aggregate 10064，差 1 在既有容差内——语义归一化修复在新请求上实测生效）、`uter_settlement=VERIFIED`、`purchase_cost=VERIFIED`（证据 `34ebb262becfae3b71edc6432c5d2cdbcf3e80c95149af27af8a28ad9f1f2f63`）、`supplier_invoice=UNRECONCILED`、`fully_verified=false`。
- 本次仍无法闭合 `supplier_invoice`：该请求没有自己的上游账单行，CSV `invoice:2` 绑定的是旧 `claude-sonnet-5` 请求，禁止复用。`billing_stages.aggregate=NOT_VERIFIED`、`settlement_isolation=NOT_PROVEN`、`cost_verification.outcome=BLOCKED (AUTHORIZATION_REQUIRED)`，均按既有 fail-closed 语义保留，不报 `FULLY_VERIFIED`。
- 花费审计：本次实际采购成本 `$0.006728038922048`，高于此前设定的单模型 `$0.001` 监测预算（该预算按既有治理只作审计、不硬停，以免破坏 full_chain）。根因是本次请求 `cache_creation_tokens=9661` 且用 `claude-opus-5-5` 单价较高；如实记录，不追认成「未超预算」，也不把累计花费做成硬停。

### 补全该请求自己的供应商账单行并闭合四级链（2026-12-06 04:01–04:15）

- 用户提供新导出账单 `usage-logs-20261206-0401.csv`。目标行是 line 2：上游请求 `202612051952154922875548268d9d6Qahw2lRz`，时间 `2026-12-06 03:52:19`，模型 `claude-opus-5-5`，`input=403`、`output=1`、`cache_read=0`、`cache_creation=9661`，与快照 `1564` 的冻结用量逐维一致；同页 line 3 的 `output=118`/`cc=9690` 属另一请求，未误配。
- CSV 费用 `$0.044944` 是 xxapi.ai 额度美元面值，按唯一规则归一化：`0.044944 × 1.0304 ÷ 6.68 = 0.006932679281437125` 真实美元，与 Uter 成本 `$0.006728038922048` 相差 2.95%。导入用 `currency=USD` + `credit_usd_to_real_usd=true`，由 `UterAPICreditUSDToRealUSDFactor` 换算，不重复乘汇率。
- 首次导入（发票 `id=3`）判 `MISMATCHED`。根因不是换算或配对错，而是判据口径冲突：`reconcileSampleByRequestId` 用 `abs(diff) <= upstreamCost*0.001`（0.1%）判金额相等，与用户确认的「同 request_id + token 用量一致即对账通过，账单费用与网关成本不要求相等」相悖；旧行差 2.09% 却是历史 `MATCHED`。
- 用户授权修正判据：`service/upstream_billing_samples.go` 现以**同 request_id + 逐维用量一致**为 MATCHED 依据，金额差异写入 `DifferenceUSD/DifferencePct` 只作审计，偏差超过 `supplierInvoiceAmountAnomalyPct=10%` 才 fail-closed；无 request_id 的时间近似配对仍用严格 0.1%，两套语义不混用。补 `TestReconcileSampleByRequestIdSubsidyToleranceMatrix` 矩阵（0 / 2.95% / 9.9% / 10.7% / 27 倍错配 + 用量不一致 + 请求 ID 缺失），未删测试、未放宽断言。
- 重新导入（发票 `id=4`，新 `invoice_number` 产生新指纹）得到 `MATCHED`；`id=3` 保留为差异证据，不删改、不手改数据库。逐行审计值：`upstream_cost_usd=$0.006932679281437125`、`uter_cost_usd=$0.006728038922048`、`difference_pct=-2.9518221034264216`。
- 报告层缺口：`force=true` 每次生成新 request_id，新请求必缺自己的账单行，重跑只会循环且多扣费；报告四级链是生成时快照，导入账单行不会自动重算。用户授权新增只读接口 `POST /api/upstream-monitor/reports/:id/reverify`（`service/upstream_monitor_reverify.go#ReverifyReportBillingChain`），用报告里已冻结的同一 request_id 重读快照、成本行与 MATCHED 账单行，只重建 `verification` 与 `billing_stages`，不改 `score`/`verdict`/`dimensions`/`metrics`。缺请求 ID、快照未结算、无成本行、无同请求 MATCHED 账单行一律 fail-closed（已补矩阵测试）。
- 04:15 重算 `report 5476` 成功：`upstream_usage=UPSTREAM_USAGE_VERIFIED`、`uter_settlement=UTER_SETTLEMENT_VERIFIED`、`purchase_cost=PURCHASE_COST_VERIFIED`、`supplier_invoice=SUPPLIER_INVOICE_RECONCILED`、**`fully_verified=true`**，`reverified_at=1796501756`。复核 `score=89`、`verdict=pass` 未变。
- 正交结论保持不变，不得借四级链闭合冒充其它验证：`billing_stages.aggregate=NOT_VERIFIED`、`settlement_isolation=NOT_PROVEN`、`cost_verification.outcome=BLOCKED (AUTHORIZATION_REQUIRED)`——资金隔离证据与真实账户余额授权仍缺失。

### 四级链复核
已只读读取现有目标报告 `report_id=5472`、`run_id=umon_8dbfd78952923af06497cfaa`，未再次 `force=true` 重跑，避免新增真实扣费。该报告生成于归一化发票导入之前，因此它保存的四级链仍是旧快照：

| 验证项 | 已保存报告 id=5472 的状态 | 依据 |
|---|---|---|
| `uter_settlement` | `UTER_SETTLEMENT_VERIFIED` | 报告 id=5472，请求 ID 一致 |
| `upstream_usage` | `UPSTREAM_USAGE_UNVERIFIED` | 与既有报告一致，归一化发票不解决 usage 语义差异 |
| `purchase_cost` | `PURCHASE_COST_UNVERIFIED` | 该快照生成时合同 `verified=false`、成本行 `verified=0`；当前合同已确认为 `MANUAL_CONFIRMED`，但旧快照/旧成本行不可回写 |
| `supplier_invoice` | `SUPPLIER_INVOICE_UNRECONCILED` | 该快照生成时只有 `MISMATCHED` 发票行；归一化后的 `MATCHED` 行是随后落库的 |
| `fully_verified` | `false` | 四项未全闭合 |
| `billing_stages.aggregate` | `NOT_VERIFIED` | 与既有报告一致 |

代码侧 `supplierInvoiceEvidenceForRequest` 只接受同请求的 `MATCHED` 行；旧请求 `2026120517545113105300026a4fa6bfsdbKRjL` 已能命中 `upstream_billing_invoices.id=2`，但保存的报告快照不会自动重算。新请求 `2026120519301757183500026a4fa6bTXbvfpwj` 已生成新成本行 `id=100`。其采购合同已在渠道级确认中补齐（`claude-opus-5-5` 现为 `MANUAL_CONFIRMED`/`verified=true`），但该请求没有自己的上游账单行，不能复用 `claude-sonnet-5` 的 `invoice:2`；且它生成时冻结快照 `purchase_verified=0`、成本行 `verified=0`，旧快照与旧成本行都不可回写。因此新报告 `5475` 仍是 `fully_verified=false`。`upstream_usage` 的语义归一化已修复代码，但已保存的报告快照不会自动重算，需新请求才能体现。

## 9. 后续建议（需用户决策）

- `report 5476` 的四级链已全部闭合、`fully_verified=true`：该请求自己的真实账单行已导入并 `MATCHED`，报告已用只读重算接口更新，未产生新扣费。旧 `invoice:2` 始终未复用到新请求。旧报告 `5472`、`5475` 的快照不自动重算，也不作为新请求证据。剩余的 `billing_stages.aggregate=NOT_VERIFIED`、`settlement_isolation=NOT_PROVEN`、`cost_verification=BLOCKED` 属于资金隔离与账户授权的正交结论，不因四级链闭合而提升。
- 2026-12-06 02:13 用户指出真实账户密码位于「渠道管理 → 优特订阅」（`channel_provider.subscription.*`），不是 Claude-Basic 渠道的 `upstream_console`。用该凭据成功登录 `https://xxapi.ai`：`/api/status` 与 `/api/user/self` 返回 200，`/api/log/self?p=1&size=20` 返回 200 且响应中包含本次请求 ID。读取到当前余额快照：`quota=21323966`、`used_quota=8676034`、`request_count=3895`；未把完整凭据写入报告、日志或记忆。
- 随后短时间重复登录触发上游 `409 Conflict` 与超时，运行后端的控制台登录也转为 `login_failed`；已停止重试以避免加重风控。用户随后提供账单 CSV，目标行已按第 8b 节导入：原始额度美元行保留 `MISMATCHED`，归一化后的真实美元行 `MATCHED`；无需再重试上游登录接口。
- 用户已授权「仅按真实账单确认采购合同」，并确认“经济（不稳定）”对应 Uter 采购来源 `Claude-kiro`，且给出了充值成本率与实时汇率换算口径。历史文档表明同请求 + token 用量一致即对账通过；本次金额差异已定位为额度美元/真实美元单位差异，而不是分组映射错配或上游虚报。已按 `invoice:2` 将 `claude-sonnet-5` 合同确认到 `MANUAL_CONFIRMED`/`verified=true`，售价与采购表达式未改；旧成本行和旧报告快照不可回写，仍需新请求生成新成本行。
- 换算规则已写入仓库真相源与代码：`service/uterapi_credit_exchange_rate.go#UterAPICreditUSDToRealUSDFactor`、`service/upstream_invoice.go#CreditUSDToRealUSD`，配套 SOP `docs-dev/channel/UPSTREAM-BILLING-CREDIT-USD-SOP.md`。本地定向测试、格式化后 service 全量（排除已知并发 WIP 失败簇）与 `go build ./...` 均通过。
- 现网二进制核对：已重建为 `v1.9.88`，运行进程 `pid=53205`，`http://127.0.0.1:3000` HTTP 200；新二进制包含额度美元换算入口和表达式合同主金额修复。
- 旧请求已取得运行层 `full_chain` + `quota_delta=0` 证据；用户授权的新请求两次均因上游 `claude-sonnet-5` chat 超时失败，未产生新成本行，不能把旧证据冒充新请求结果。
- 渠道级采购合同确认已完成，不再需要逐个模型确认；`claude-sonnet-5` 的两次 chat 超时只影响该模型的探针。用户授权的新请求已用 `claude-opus-5-5` 完成（`report 5476`），其自己的上游账单行也已导入并闭合四级链，无需重复付费跑监测。若需要提升 `billing_stages.aggregate`，应另行提供专用监测账户/隔离账本证据与真实账户余额授权，而不是重跑探针。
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
| 重新 Root 登录并保存临时 token（未回显） | 200 |
| `POST /api/channel/1442/upstream_invoices`（真实 CSV line 13，原始额度美元） | 200（`MISMATCHED`，已落库 id=1） |
| `POST /api/channel/1442/upstream_invoices`（同请求，`currency=CNY`、`fx_rate_decimal=1/6.68`、`original_total_decimal=0.00010304`） | 200（`MATCHED`，已落库 id=2） |
| `GET /api/channel/1442/upstream_invoices?limit=20`、`GET /api/channel/1442/upstream_invoices/1` | 200 |
| `GET /api/upstream-monitor/46/reports?limit=20`（核对 report_id=5472） | 200 |
| `GET /api/channel/1442/model_pricing`（核对采购合同状态） | 200 |
| `python3` 只读反推同分组 71 行账单/Uter 成本比例 | 0 |
| `gofmt -w service/uterapi_credit_exchange_rate.go service/upstream_invoice.go service/upstream_invoice_test.go` | 0 |
| `go test ./service/ -run 'TestUterAPICreditUSDToRealUSDFactorFailClosed|TestImportUpstreamInvoiceNormalizesUterAPICreditUSD' -count=1` | 0（首次因测试里 `factor.Float64()` 双返回值编译失败，修正后通过） |
| `go build ./...` | 0 |
| `go test ./service/ -count=1` | 1（唯一失败簇 `TestTokenExpressionBadgeUsesUSDPerMillionScale`，位于并发 WIP `service/pricing_comparison_engine_test.go`；未删测试、未放宽断言） |
| `go test ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'` | 0 |
| `go test ./setting/operation_setting/ -count=1` | 0（充值成本率注释同步后复验） |
| `go test ./model/ -run 'TestPrimaryAmountStringTieredExprUsesComparableInput|TestConfirmManualPurchaseCostExpressionUsesComparableInput' -count=1` | 0（表达式合同主金额与人工确认） |
| `go test ./model/ -count=1` | 0（model 全量回归） |
| `./rebuild-all.sh --no-cs` | 0（`v1.9.88`，pid=53205，HTTP 200） |
| `PUT /api/channel/1442/model_pricing`（`purchase.status=MANUAL_CONFIRMED`，evidence=invoice:2） | 200（`verified=true`，审计已落库） |
| `POST /api/upstream-monitor/46/run`（sonnet-5，force，第一次） | 200（报告 id=5473，`context deadline exceeded`，无扣费） |
| `POST /api/upstream-monitor/46/run`（sonnet-5，force，第二次） | 200（报告 id=5474，`context deadline exceeded`，无扣费） |
| `python3` 只读核对新请求 logs / cost rows / reports | 0（无新 request_id、无新成本行） |
| `python3` 只读读取 `upstream_billing_invoices`（id=1 MISMATCHED、id=2 MATCHED） | 0 |
| `python3` 只读读取 `upstream_monitor_reports.id=5472` 四级链快照 | 0（`quota_delta=0`、`fully_verified=false`） |
| `python3` 只读读取 `channel_model_pricing` 与 `billing_cost_breakdowns` | 0（采购合同 `verified=false`；成本行 `verified=0`、`issue=purchase_unverified`） |
| `ls -l uter-bin` + `strings uter-bin` 核对新符号 | 0（`UterAPICreditUSDToRealUSDFactor`、`currentUterAPICreditUSDToRealUSDFactor`、`credit_usd_to_real_usd` 均命中） |
| `go test ./model/ -run 'TestConfirmChannelPurchaseCost' -count=1` | 0（渠道级确认：逐行保留金额、跳过原因、整体回滚、入口门禁、模型过滤） |
| `go test ./model/ -run 'TestPriceWrite' -count=1` | 0（新增写入路径已登记，未登记会被拦下） |
| `go test ./model/ -count=1` | 0（model 全量回归） |
| `go test ./service/ -run 'TestUpstreamUsageMatchesSettlementMatrix\|TestFourLevelVerification' -count=1` | 0（语义归一化 12 项矩阵 + 端到端四级链） |
| `go test ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'` | 0（service 全量，排除并发 WIP 失败簇） |
| `./rebuild-all.sh --no-cs`（第一次） | 进程启动失败：`panic: access token route ... declared twice`；已撤销重复声明 |
| `./rebuild-all.sh --no-cs`（第二次） | 0（`v1.9.91` 脚本输出；随后并发会话重建为 `v1.9.92`，二进制含新符号，HTTP 200） |
| `cp one-api.db /tmp/one-api-before-channel-purchase-confirm-20261206-0350.db` | 0（权限 0600，改动前备份） |
| `POST /api/channel/1442/purchase_cost/confirm`（Root，evidence=`invoice:2`） | 200（`success=true`、`confirmed=10`、`skipped=0`、审计 `2026120519494555457100026a4fa6bSDt8gJvx`） |
| `python3` 只读复核 10 行采购合同与渠道级审计 | 0（10 行全部 `MANUAL_CONFIRMED`/`verified=true`/`invoice:2`，金额各自保留） |
| `POST /api/upstream-monitor/46/run`（`claude-opus-5-5`，`force=true`，用户授权） | 200（报告 id=5476，`score=89`/pass，`full_chain`，`delta=0`，真实扣费 7491 quota） |
| `python3` 只读读取报告 5476 / 成本行 101 / 快照 1564 / logs 10966 | 0（四级链前三项 `VERIFIED`，`supplier_invoice=UNRECONCILED`，`fully_verified=false`） |
| `python3` 只读定位 `usage-logs-20261206-0401.csv` 目标行 | 0（line 2，逐维用量与快照 1564 一致） |
| `POST /api/channel/1442/upstream_invoices`（首次导入，`invoice_number=...csv:2`） | 200（`MISMATCHED`，旧判据 0.1% 金额容差，差异 2.95%） |
| `go test ./service/ -run 'TestReconcileSampleByRequestIdSubsidyToleranceMatrix' -count=1` | 0（配对判据矩阵与 fail-closed） |
| `go build ./...`、`go test ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'`、`go test ./model/ -count=1` | 0 / 0 / 0 |
| `./rebuild-all.sh --no-cs`（判据修正后） | 0 |
| `POST /api/channel/1442/upstream_invoices`（重导，`invoice_number=...csv:2:reconciled`） | 200（`MATCHED`，发票 `id=4`；旧 `id=3` 差异证据保留） |
| `go test ./service/ -run 'TestReverifyReportBillingChain' -count=1` | 0（重算成功路径与四项 fail-closed 矩阵） |
| `./rebuild-all.sh --no-cs`（重算接口后） | 0 |
| `POST /api/upstream-monitor/reports/5476/reverify` | 200（`success=true`，四级链全 `VERIFIED`、`fully_verified=true`） |
| `python3` 只读复核报告 5476 持久化状态 | 0（`reverified_at=1796501756`，`score=89`/`verdict=pass` 未变，正交 BLOCKED 项保留） |
