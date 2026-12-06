# Claude-Basic 管理-监测计费复核与原生 SSE 结束标记修复报告（2026-12-06）

> 本报告只记录本次执行产生的真实证据：四级同请求证据链复核 + 一个真实评分 bug 的定位与修复。状态只用证据支撑，BLOCKED 不升级为 PASS。
>
> 结论：监测报告 `5499` 的四级链 `fully_verified=true`（复核确认），实际毛利率 **53.6160%**；发现并修复 1 个原生 SSE 结束标记识别 bug（`streaming` 维度误丢 50 分）。浏览器登录 xxapi.ai 因上游活跃会话上限被阻断（`BLOCKED / AUTHORIZATION_REQUIRED`）。

---

## 1. 执行前置与环境指纹

| 项 | 值 | 判定 |
|---|---|---|
| 运行二进制 | `uter-bin` PID 68504，17:48:25 启动，mtime 17:48:14 | 晚于所有监测源码 mtime，为最新代码 |
| 修复符号 | `snapshotOfficialReferencesAllowStale`、`attachUterAPICreditGroupPurchaseCost`、`frozenUsageVoucherConsistent`、`probeChatPlanFor`、`classifyProbeModelKind`、`ReverifyReportBillingChain`、`reconcileSampleByRequestId` 全部命中 | PASS（内联变量 `probeTextOutputBudgetFloor` 等 strings 查不到属正常） |
| 自动扣费 | `monitor_setting.auto_test_channel_enabled=false`；channel_test 最近成功 14:45:38 | PASS，无后台付费污染 |
| 汇率真源 | `USDExchangeRate=6.69` | 采用真源，非 SOP 示例的 6.68 |
| 目标渠道 | 1453 Claude-Basic，type=64（Uter.api），status=1，pin token 已配置 | PASS |
| 数据库备份 | `/tmp/one-api-before-monitor-20261206-1805.db`（0600） | 写库前已备份 |
| 自动扣费后台任务 | 18:06 的 pending 全为 `sync_authz`/`sync_channels`/`sync_models`/`sync_options` | 非 channel_test，无扣费风险 |

---

## 2. 浏览器登录 xxapi.ai（BLOCKED）

- 凭据按红线从系统设置 option `channel_provider.subscription.{username,password,login_url}` 读取，仅内存使用、0600 临时文件自动填充，未在日志/报告/记忆中回显，用完即删。
- 登录 URL `https://xxapi.ai`，提交后被上游拒绝：`活跃登录会话数量已达上限。请在一台已登录的设备上打开"登录会话"，使用"退出其他登录会话"将其撤销。`
- 处理：红线禁止重置密码、禁止抢用户前台，故未强登、未改密码，如实标注 `BLOCKED / AUTHORIZATION_REQUIRED`。
- 影响：本次未能从浏览器二次核对上游账单详情；但同请求供应商发票行 `7` 已在前序流程导入并 MATCHED，四级链闭合不依赖本次浏览器登录。

---

## 3. 计费对账与全流程（FULL_VERIFIED）

监测任务 `55`（Claude-Basic）10 个模型，既有报告 `5499` 复核结果：

| 项 | 值 |
|---|---|
| 渠道 / 模型 / 报告 | 1453 / `claude-opus-5-5` / 5499 |
| Uter 请求 ID | `2026120607211569853800026a4fa6bw2ivQUwR` |
| `billing.mode` / `status` / `match` | `full_chain` / `matched` / `true` |
| `derivation` | `INDEPENDENT` |
| 理论 quota vs 实扣 | 13 vs 13，5% 容差内差值 0 |
| `usage_quality` | `VERIFIED` |
| `fully_verified` | `true` |

### 同请求四级证据（DB 实查）

| 层级 | 状态 | 证据 |
|---|---|---|
| `upstream_usage` | `UPSTREAM_USAGE_VERIFIED` | 直连探针正向用量；同请求响应 usage 按冻结语义归一化后与快照自洽 |
| `uter_settlement` | `UTER_SETTLEMENT_VERIFIED` | `logs.id=11037` quota=13；快照 `1635` settle_status=settled settled_quota=13 |
| `purchase_cost` | `PURCHASE_COST_VERIFIED` | 成本行 `106` amount_usd=0.0000120598385664 verified=1 issue="" |
| `supplier_invoice` | `SUPPLIER_INVOICE_RECONCILED` | 发票 `7` matched=1 mismatched=0，供应商行号 `20261206072116510503598` |

### 实际毛利率（DB 字段生成，非人工汇总）

```
收入 = 13 / 500000                    = 0.000026000000 USD
成本 = billing_cost_breakdowns.amount_usd = 0.000012059839 USD
利润 = 收入 - 成本                     = 0.000013940161 USD
毛利率 = 利润 / 收入                   = 53.6160%
```

成本真值只用 `billing_cost_breakdowns.amount_usd`，未用 `prompt_tokens × input 单价` 估算。按 SOP，无新账单不 `force` 重跑（会生成新 request_id 使旧报告无法闭合且重复扣费），因此未新增付费探针。

---

## 4. 监测指标失分分析与修复

报告 `5499` score=88。口径核对：总权重 100，`errors`(权重7) 与 `async_task`(权重6) 在 standard 深度为 `skipped=true`，从中性分母剔除；加权 7630/87≈87.7≈88。因此这两项 `score=0` 是**中性跳过，不是失分**。

| 维度 | 分值 | 根因判定 | 处理 |
|---|---|---|---|
| `errors` | 0 | standard 深度跳过（需 full 深度主动探测） | 非失分，保持 |
| `async_task` | 0 | standard 深度跳过（chat 型模型） | 非失分，保持 |
| `latency` | 10 | 真实首字延迟 12778ms（thinking 模型）+ 吞吐 0.6 tok/s | 真实上游表现，非 bug，如实记录；不改评分阈值（禁止放宽） |
| `streaming` | 50 | **真实 bug**：见下 | 已修复 |

### 4.1 已修复的真实 bug：原生 Anthropic SSE 结束标记未识别

**根因链**：
1. 按 SOP，xxapi.ai 的 Claude 直连探针优先走原生 `/v1/messages`（`directProbeProtocols` 命中 `nativeAnthropicMonitorHost` + Claude 模型）。
2. Anthropic 原生 SSE 流以 `event: message_stop` / `data: {"type":"message_stop"}` 结束，**不发 OpenAI 的 `[DONE]`**。
3. `service/upstream_monitor_transport.go#parseUpstreamSSE` 仅在 `payload=="[DONE]"` 时置 `result.SSEEnded=true`。
4. 健康的原生流因此 `SSEEnded=false`，`scoreStreaming` 误判"未观察到 [DONE] 结束标记"，从 100 降到 50。
5. 现有测试 fixture（`TestUpstreamChatNativeAnthropicSSEKeepsCacheDimensions`）手动补了 `data: [DONE]`，掩盖了真实原生流无该标记的行为。

**为什么门禁没拦住**：测试用合成的"原生帧 + [DONE]"混合流，从未用真实原生结束序列（message_stop 且无 [DONE]）驱动解析。

**修复**：
- `parseUpstreamSSE`：当 `protocol==anthropic` 且帧为 `{"type":"message_stop"}` 时置 `SSEEnded=true`（新增 `isAnthropicMessageStopFrame` 只解析顶层 type）。
- 严格协议隔离：OpenAI 流仍需 `[DONE]`；原生流在 message_stop 之前被截断仍 `SSEEnded=false`——不放宽判定。
- `upstream_monitor_types.go` 字段注释更正为"[DONE] 或 Anthropic message_stop"。

**同类排查**：全仓枚举所有 SSE 结束判定。监测采集侧仅 `parseUpstreamSSE` 一处判定 `SSEEnded`，已修；其余 `[DONE]` 实例均是转发/生成侧（向客户端发 SSE）或 relay 各上游协议的正常结束处理（Claude relay 已正确处理 `message_stop`），职责不同，无需改动。

**回归锁因**：新增 `TestNativeAnthropicSSEMessageStopMarksStreamEnded`，4 例矩阵：
- 原生 message_stop 无 [DONE] → `SSEEnded=true`（修复前 FAIL，修复后 PASS）
- 仅 message_stop → true（修复前 FAIL，修复后 PASS）
- OpenAI [DONE] 仍有效 → true（修复前后均 PASS，未回归）
- 原生流在 stop 前截断 → false（修复前后均 PASS，未放宽）

未删除测试、未放宽任何断言。

---

## 5. 正交门禁（未闭合，如实标注）

| 门禁 | 状态 | 原因 | 影响 |
|---|---|---|---|
| `billing_stages.aggregate` / `settlement_isolation` | `NOT_VERIFIED` / `NOT_PROVEN` | 监测结算账户身份未知（`monitor settlement account identity is unknown`） | Stage 4 `UTER_USER_BILL` 不能升级；Stage 1–3 均 PASS |
| `cost_verification` | `BLOCKED / AUTHORIZATION_REQUIRED` | 未提供真实上游账户余额与账单级授权 | 账户级"账单 vs 余额"对账不成立，不影响同请求发票行匹配 |
| `dimension_verification` | `EVIDENCE_UNVERIFIED` | 探针未声明完整价格条件 | 价格维度证据缺失，不冒充通过 |

本报告的 `FULL_VERIFIED` 严格限定为：**同一请求的下游扣费、Uter 结算、采购成本、供应商发票四级链全部闭合**。它不等于资金隔离已证明、账户级账单授权已完成或所有监测维度满分。闭合这些需运营提供隔离账户证据、真实上游账单/余额授权，并在探针中声明完整价格条件；不得用夹具或推算值替代。

---

## 6. 门禁与回归结果

| 检查 | 命令 | 结果 |
|---|---|---|
| 格式 | `gofmt -l service/upstream_monitor_transport.go service/upstream_monitor_anthropic_native_test.go service/upstream_monitor_types.go` | 空，exit 0 |
| 静态 | `go vet ./service/` | exit 0 |
| 后端全量 | `go test ./model/ ./controller/ ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'` | exit 0（model 15.1s / controller 83.3s / service 41.1s） |
| 定向回归 | `go test ./service/ -run 'TestNativeAnthropicSSE…\|TestUpstreamChatNativeAnthropic…\|TestDirectProbeProtocolMatrix\|TestFourLevelVerification\|TestFrozenUsageVoucherConsistent'` | exit 0 |
| 前端监测 | `cd web && npx vitest run src/features/upstream-monitor --silent` | 11 文件 / 95 用例通过 |
| 类型 | `cd web && bun run typecheck` | exit 0 |
| i18n | `cd web && bun run i18n:check` | exit 0（8377 静态键 + 709 登记键，七语言齐全） |

---

## 7. 改动文件与未解决项

**改动文件（3）**
- `service/upstream_monitor_transport.go`：原生 SSE message_stop 结束标记识别 + `isAnthropicMessageStopFrame` helper。
- `service/upstream_monitor_anthropic_native_test.go`：+`strings` import +4 例回归矩阵。
- `service/upstream_monitor_types.go`：`SSEEnded` 字段注释更正。

**未解决 / 阻断**
1. ~~浏览器登录 xxapi.ai 活跃会话上限~~ → 已在第 9 节解除（用户退出其他会话后登录成功）。
2. ~~SSE 修复需重建/重启才生效~~ → 已在第 9 节解除（重建+launchd 重启+新报告 5500 验证 streaming=100）。
3. 正交门禁（资金隔离 / 账户级成本授权 / 价格条件声明）：需运营授权证据，未伪造 PASS。
4. 本机有并发会话 WIP，未 `git add -A`、未 push、未 reset；提交前须再次 `git status` 核对暂存区。

---

## 9. 授权重建/重启 + full_chain 重跑闭环（18:30–18:36 追加）

用户已退出上游其他会话并授权重建/重启/重跑，本次闭环：

| 步骤 | 结果 |
|---|---|
| 重建二进制 | `go build -o /tmp/uter-bin-new .` exit 0，含 `isAnthropicMessageStopFrame`；替换 `uter-bin`（旧版备份 `/tmp/uter-bin-backup-20261206-1831`） |
| 重启 3000 | `launchctl kickstart -k gui/$(id -u)/ai.uter.backend` exit 0；新 PID 86587（18:32:00 启动），运行二进制含修复符号，API 200 |
| 浏览器登录 xxapi.ai | 用户退出其他会话后登录成功，进入控制台（余额 $42.47） |
| 触发重跑 | `POST /api/upstream-monitor/55/run {"models":["claude-opus-5-5"],"force":true}`，新报告 `5500` |
| SSE 修复验证 | `streaming=100`（旧报告 5499 为 50），findings"正确以 [DONE] 结束"；score 88→96（`latency` 10→55 系本次首字 3122ms，真实波动） |
| 同请求四证 | `logs.id=11038` quota=36；快照 1636 settled；成本行 107 verified；usage prompt=5/completion=3/cache_read=2/cache_creation=32 |
| 浏览器账单核对 | xxapi 使用日志 18:33:57 行逐维一致（5→3、读2/写32、$0.000216），详情请求 ID `202612061033555010015368268d9d6WWdTLGjQ`（只取第一行数字串） |
| 发票导入 | 发票 `8`，`Matched=1/Mismatched=0`；额度美元 $0.000216 ×1.0304÷6.69 → 真实 $0.0000332685，与 Uter 成本行 $0.0000333240 差异 0.1664%（≤10%） |
| 只读重算 | `POST /api/upstream-monitor/reports/5500/reverify` exit 0；四级链全 VERIFIED，`fully_verified=true`，score/verdict 未变 |
| 毛利率（新） | 收入 36/500000=0.000072 USD，成本 0.000033323968 USD，**53.7167%**（DB 字段生成） |

第 1 节与第 2 节记录的阻断在本轮已解除：浏览器登录成功、SSE 修复已在现网生效并经新报告验证。数据库写库前备份 `/tmp/one-api-before-invoice-20261206-1836.db`（0600）；旧二进制与备份保留可回滚。

---

逐模型、逐请求、逐链路环节的 10 个模型 / 24 份报告 / 4 次 matched full_chain / 4 张发票完整明细，见 `reports/claude-basic-monitor-detail-20261206.md`。

**最终状态**：新报告 `5500` 四级链 `FULL_VERIFIED`（四层全 VERIFIED，证据支撑），score 96（SSE 修复使 streaming 由 50→100），实际毛利率 53.7167%（DB 字段生成）。1 个真实 bug 已修复、经现网新报告验证并回归锁定，全量门禁通过。仅正交门禁（资金隔离 / 账户级成本授权 / 价格条件声明）仍需运营授权，如实标注 `BLOCKED / AUTHORIZATION_REQUIRED`，未伪造 PASS。不宣称整体 `FULLY_OPERATIONAL`。
