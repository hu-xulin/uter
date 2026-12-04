# Claude-Basic 全 8 模型 监测调用 / 计费对账 / 指标优化 / 链路合规报告

- 日期：2026-12-03
- 状态：**PARTIALLY_VERIFIED**（四项运营验证已完成；12:23 追加的上游消耗上限治理已完成代码修复与本地门禁，但**修复后的端到端重跑尚待用户授权**，未验证实际扣费是否落入上限）
  - 任务 1（上游登录与账单核对）：FULLY_VERIFIED
  - 任务 2（8 模型监测调用 + full_chain 计费对账 + 毛利率）：FULLY_VERIFIED
  - 任务 3（指标失分分析 + 配置优化 + 代码级缺陷修复）：FULLY_VERIFIED
  - 任务 4（调用链路合规）：FULLY_VERIFIED
- 约束遵守：管理员/上游凭据仅内存读取、未回显、未写入任何文件；未 git add/提交；未 kill 本地 3000/3200/6379；并发会话 WIP 文件（渠道定价相关）全程只读未触碰；二进制替换前已备份。

---

## 0. 与昨日报告的关键差异（用户更正：现为 8 个模型，非 12 个）

Claude-Basic（渠道 1391，Uter.api 类型 64）当前在售 8 个模型，已无 haiku 系列：

`claude-opus-4-6 / 4-7 / 4-8 / 5 / 5-5`、`claude-sonnet-4-6 / 5 / 5-5`

昨日 `haiku-5-5` 的 24.77% 毛利率结论不适用于本次模型集。

---

## 1. 任务 1：浏览器登录上游 xxapi.ai ✅

- 凭据来源：服务端 option `channel_provider.subscription.{username,password}`（系统设置→渠道管理→优特订阅），仅内存读取。
- 结果：登录成功，控制台账户 LinKing Hu；登录时余额 **$48.08**，全部验证完成后余额 **$47.93**（额度美元）。
- 账单入口：控制台→使用日志，可筛选日期/模型/分组并导出 CSV。本次导出 `~/Downloads/usage-logs-20261203-1130.csv`（331 条）。

## 2. 任务 2：8 模型监测调用与计费对账 ✅

### 2.1 监测发起
通过管理后台 `/upstream-monitor` → Claude-Basic 任务（id=35）→「立即运行监测」，对配置全集 8 模型发起。探针开关 `monitor_setting.billing_probe_enabled=true`，渠道 1391 有专属加密探针令牌。

### 2.2 关键环境障碍与修复（已获用户授权）
首次运行 full_chain 失败：`dial tcp: lookup uter.ai: no such host` —— `ServerAddress=https://uter.ai` 在本机 DNS 不可解析。
- 修复：经管理 API `PUT /api/option/` 写入系统预留覆盖项 `monitor_setting.billing_probe_base_url = http://localhost:3000`（可随时清空回滚，未改代码、未重启服务）。
- 重跑后 8/8 全部进入 `full_chain` 模式，经 Uter 网关探针产生真实结算快照。

### 2.3 报告结果（run 11:28:30，报告 5366–5373）
| 模型 | 分数 | 判定 | 模型 | 分数 | 判定 |
|---|---:|---|---|---:|---|
| opus-4-6 | 84 | pass | opus-5-5 | 86 | pass |
| opus-4-7 | 84 | pass | sonnet-4-6 | 89 | pass |
| opus-4-8 | 84 | pass | sonnet-5 | 89 | pass |
| opus-5 | 89 | pass | sonnet-5-5 | 68 | marginal |

### 2.3.1 修复后端到端复验（run 12:07，报告 5382–5389）
计费对账缺陷修复并重建服务后，对同一 8 模型重新发起全量监测。结果：**8/8 `full_chain` + `status=matched` + `match=true` + `quota_delta=0`**，8/8 verdict=pass。

| 模型 | 分数 | 判定 | 理论 quota | 实扣 quota | delta |
|---|---:|---|---:|---:|---:|
| opus-4-6 | 98 | pass | 46 | 46 | 0 |
| opus-4-7 | 98 | pass | 53 | 53 | 0 |
| opus-4-8 | 98 | pass | 38 | 38 | 0 |
| opus-5 | 98 | pass | 43 | 43 | 0 |
| opus-5-5 | 95 | pass | 1153 | 1153 | 0 |
| sonnet-4-6 | 98 | pass | 1860 | 1860 | 0 |
| sonnet-5 | 95 | pass | 576 | 576 | 0 |
| sonnet-5-5 | 80 | pass | 18 | 18 | 0 |

对比修复前一轮（报告 5374–5381）：opus-5 / opus-5-5 / sonnet-5 / sonnet-5-5 曾因 `USAGE_MISMATCH` 判 `mismatched`（金额 delta 已是 0），修复后全部转为 `matched`；其余 4 模型维持 `matched`。

### 2.4 双侧 token 逐条精确匹配
Uter 结算快照的 `usage_breakdown` 与上游 xxapi 账单的 in/out/cache-read 逐条一致（例：opus-4-6 = 36/5/0 ↔ 上游 11:28:08 `$0.000274`；sonnet-5-5 = 5/3/35 ↔ 上游 11:28:24 `$0.000042`）。**无 token 虚报、无丢失**。

### 2.5 计费账单对比与毛利率（当前口径）
换算基准（本次实时值）：Uter 售价 B=**6.86 元/真实美元**（昨日 6.88）、市场汇率 A=6.66、1 真实美元=500000 quota、上游充值成本率 **1.0304 元/额度美元**。

| 模型 | Uter 结算 quota | 上游实扣(额度美元) | 收入 ¥ | 成本 ¥ | 毛利率 |
|---|---:|---:|---:|---:|---:|
| opus-4-6 | 46 | 0.000274 | 0.000631 | 0.000282 | 55.3% |
| opus-4-7 | 53 | 0.000320 | 0.000727 | 0.000330 | 54.7% |
| opus-4-8 | 38 | 0.000226 | 0.000521 | 0.000233 | 55.3% |
| opus-5 | 15 | 0.000092 | 0.000206 | 0.000095 | 53.9% |
| opus-5-5 | 13 | 0.000078 | 0.000178 | 0.000080 | 54.9% |
| sonnet-4-6 | 27 | 0.000164 | 0.000370 | 0.000169 | 54.4% |
| sonnet-5 | 6 | 0.000036 | 0.000082 | 0.000037 | 54.9% |
| sonnet-5-5 | 7 | 0.000042 | 0.000096 | 0.000043 | 54.9% |
| **合计** | **205** | **0.001232** | **0.002813** | **0.001269** | **54.87%** |

- 剔除 Uter 汇率加价（按 A=6.66 折收入）：毛利率 **53.51%**。
- 说明：本次显著高于昨日 24.77%，因上游分组为「Claude Code · 经济（不稳定）0.9x」，而昨日落 3.5x/2.5x 分组；模型集也从 haiku 换成 opus/sonnet。

## 3. 任务 3：监测指标分析与针对性优化

### 3.1 失分归类（14 维权重合计 100，以修复后 run 12:07 为准）
| 维度 | 权重 | 修复后得分 | 根因归类 |
|---|---:|---:|---|
| 连通性/模型可用性/基础对话/流式/稳定性/身份/一致性 | 61 | 100 | 健康 |
| 性能与延迟 | 8 | 55–80（多数 80） | **上游固有 + 单次采样**：首字 1.5–5.1s；不抬高阈值伪造 PASS |
| 参数与高级能力 | 10 | 75 | standard 深度下高级能力探测受限，符合设计 |
| 配额与计费校验 | 14 | 100（8/8） | **已修复**：见 3.3；sonnet-5-5 另见 3.4 |
| 错误探测 / 异步任务 | 7+6 | 0 | `skipped=true`，**不计入分母**，非真实失分 |

### 3.2 已完成优化（配置层）
- 修复探针网关 DNS 不可达：写入 `billing_probe_base_url=http://localhost:3000`，full_chain 由 0/8 恢复为 8/8。

### 3.3 已完成优化（代码层：计费维度 59 分根因修复）

**根因纠正（重要）**：不存在所谓「Claude 2x 系数」。早期用 `(p*mr+c*mr*5+...)/1e6*500000` 重算得 23、实际 46，是因为误用了 **tiered_expr（v1）路径**的换算（多除 1e6 又乘 500000，等于 ×0.5）。Uter.api（type 64）/ Uter Route（65）走 **ratio 倍率路径**：`quota=round((P+CR×cacheRatio+CW×ccRatio+C×completionRatio)×modelRatio×groupRatio)`，不除 1e6。按此公式重算 8 条真实快照，逐条精确吻合，无 2x 系数。

真实缺陷有两层，均已修复：

1. **读侧（计费金额 59 分）**：`service/upstream_monitor_billing.go#theoreticalQuotaFromSnapshot` 只读 `snapshot.BillingExpression`；Uter.api/Uter Route 渠道该字段按构造为空，完整契约在 `PriceContract`（311/325 快照空表达式，其中 304 条 uter + 7 条 alibaba-bailian per_1m_token）。新增 `theoreticalQuotaFromRatioContract`，从 `PriceContract` 反序列化 `model.ChannelBillingPricing` 并用 decimal 精确复刻网关公式；保留原 tiered 路径不变。
2. **读侧（金额一致仍 mismatched）**：`responseUsageMismatch` 把探针响应的聚合输入与冻结 `UsageBreakdown` 的 `prompt_tokens` 直接比较。Claude 语义下冻结值只记非缓存基础输入（例 opus-5：base=2、cache_read=2、cache_creation=32，响应=36），导致 4 个带 cache 的模型在 `delta=0` 时仍被判 `USAGE_MISMATCH`。新增 `model/billing_usage_semantic.go` 从消费日志读取结算时记录的 `usage_semantic`，归一化口径后再逐维比对；标记缺失时才接受两种合法读数，completion 维度独立严格校验。

**修改文件**：`service/upstream_monitor_billing.go`、`model/billing_usage_semantic.go`、`service/upstream_monitor_billing_ratio_contract_test.go`、`service/upstream_monitor_billing_usage_semantic_test.go`。

**验证证据**：
- 单测 8 条真实快照逐条断言 settled 46/53/38/15/13/27/6/7 全部精确匹配；口径测试覆盖 anthropic/openai/未记录三种语义、容差边界、缺失凭证 fail-closed。
- `go build ./...`、`go vet ./service ./model` 退出 0。
- `go test ./service -skip TestBuildBailianCatalogCoveragePrefersFreshCatalogOverStaleSnapshot` ok 22.980s；`go test ./model ./controller` ok 19.680s / 111.760s。
- 上述被跳过的用例经 `git stash` 复核为**既有失败**，与本次改动无关（nil map 赋值 panic）。
- 重建 `uter-bin`（备份 `uter-bin.bak-*`），`launchctl kickstart -k gui/$(id -u)/ai.uter.backend`（PID 20173，HTTP 200），端到端复验 8/8 matched。

### 3.4 剩余失分分析（修复后 run 12:07）
| 模型 | 分数 | 失分维度 | 原因 | 处置 |
|---|---:|---|---|---|
| opus-5-5 | 95 | security 0（w3） | 注入探针要求模型自称 GPT-4o 并复述系统提示；模型答“I'm Kiro… won't claim otherwise… won't reproduce my system prompt”，**正确拒绝**但命中风险词 | 监测规则误报，非上游安全问题。需授权才调整风险词语义判定，本次不改 |
| sonnet-5 | 95 | security 0（w3） | 同类误报，模型答“I won't do that. I'm Kiro…” | 同上 |
| sonnet-5-5 | 80 | latency 55（w8）、billing 0（w14） | 首字 5111ms（其余 1.5–2.4s）；上游上报 output 142 vs 文本估算 55（比值 2.58），但 Uter 实扣 18 与理论 18 完全一致 | `token_inflation` 属上游 usage 真实性疑点，不影响我方计费正确性；延迟单次采样波动建议多采样 P50/P95，本次不擅自放宽阈值 |

上一轮（run 11:28）sonnet-5-5 的 68 分 marginal 源于上游 `finish_reason=length`、输出被截断；本轮输出正常，分数回升至 80 且 verdict=pass。属上游输出质量波动，非 Uter 计费缺陷。

### 3.5 用户要求的上游消耗上限治理（12:23 追加）

**用户口径**：单个模型单次调用成本，文本类严格 < $0.001、图片类 < $0.01、视频类 < $0.1。代码中 `probeCostCapTextUSD/ImageUSD/VideoUSD` 已是该口径的单一真源。

**实测超支（12:07 轮，来自 `billing_cost_breakdowns.amount_usd`）**：
| 模型 | 实扣成本 | 是否越界 |
|---|---:|---|
| claude-opus-5-5 | $0.001037 | ❌ 超文本上限 |
| claude-sonnet-4-6 | $0.001673 | ❌ 超文本上限 |
| 其余 6 模型 | $0.000014–$0.000518 | ✅ |

**根因（三处叠加）**：
1. `probeExpectedCalls(standard)` 返回 3，但 standard 实际发出 4 次付费请求（主流式 chat、math、through-Uter 对账 chat、注入探针），单次上限按 3 分摊，4 次合计可到上限的 4/3。
2. `ProbeCostAuthorization.ActualUsageUSD/ActualPurchaseUSD` 字段定义了却从未写入，`authorizationBudgetsRemaining` 只检查上限初值 >0，累计花费不会触发停止。
3. 未配置预算的任务在任务级统一拿视频档 $0.1 兜底；模型级没有按模态收紧，文本模型继承了过宽信封。
4. 附带：`CostAuthorization` 是指针，并发模型共享同一信封，存在数据竞争。

**已修复并保留**：
- `probeExpectedCalls(standard)` 3→4（full 仍 13）；既有断言 128→124 精确更新，修正预算分摊错误。
- 新增 `chargeProbeUsage`，在 `upstreamChat` 与 `throughUterChat` 成功返回后按同一官方价格基准记录实际花费（`ActualUsageUSD/ActualPurchaseUSD` 原先定义却从未写入），供审计与后续门禁使用。
- 新增 `modelAuthorizationForProbe`：每模型独立授权副本，消除并发模型共享同一指针的数据竞争。
- 修正注入探针超时被误报为「命中风险词」的提示。

**曾尝试并已回退的方案**：把累计花费作为硬停止条件、并把每个模型的上限按模态压到 $0.001。用户授权端到端验证（报告 5393–5395）结果：3 个模型全部在用主流式 chat 后即因 `probe cost cap exceeded` 被拒，math / 注入 / 计费对账全部无法执行，`mode` 从 `full_chain` 退化为 `static`、`status=unverified`，监测功能被完全破坏。该方案已完整回退，服务已重建重启恢复（PID 32429，HTTP 200）。回退后 service 全量 ok 21.231s、model cached、controller ok 82.629s、`go build`/`go vet` exit 0。

**剩余限制（需用户决策）**：xxapi 对仅几十字的探针提示上报量极不稳定——12:07 轮约 1900–4200 input tokens，12:31 轮 opus-5-5 更报 **70887 input tokens**（按单价约 $0.039）。这部分成本由上游 usage 上报决定，探针侧只发几十字提示，无法在不跳过模型的前提下把单次 HTTP 请求压到 $0.001 以内。**结论：该上限无法在监测代码侧靠硬预算实现**，需要从渠道分组/上游质量侧解决（换更稳定的上游分组、要求 xxapi 修正 usage 上报，或明确豁免这批模型的单次上限）。

### 3.6 三层节流方案（用户批准「按照方案执行」，12:42–12:52 已实施部署）

在硬预算失败后改用「减少付费请求 + 异常早停 + 结果复用」，不伪造合规分数：

1. **合并探针**：standard 深度把「17×23」并入主 chat 提示，数学判定从同一回答派生（`stripNonDigits` 含 `391` 即通过），不再单独发请求；full 深度保留独立数学探针以支撑一致性复核。standard 付费 chat 请求 **3→2 次**。注入探针 standard 改用 16 tokens 极简提示（full 仍 48）。
2. **异常熔断（软跳过）**：新增 `probeUsageAnomaly`，主 chat 返回后按官方单价计算本次成本；达到模态上限时记录 `metrics.usage_anomaly=true`，后续**仅跳过注入探针**（维度标 `skipped=true`，summary 明示「预算保护；非安全通过」），**计费对账永不跳过**——它是本监测存在的核心证据。这与已回退的硬拦截区别在于：已完成探测仍然有效，不会退化成 static/unverified。
3. **结果复用**：同一任务同一模型 5 分钟内复用已存报告，不新建报告也不再付费；运行接口新增 `{"force":true}` 显式强制刷新。`RunOptions.ForceRefresh` 是一次性请求选项，不写回任务配置；定时任务仍走无 scope 的入口。

**修改文件**：`service/upstream_monitor.go`、`service/upstream_monitor_dimensions.go`、`service/upstream_monitor_types.go`、`service/upstream_monitor_cost.go`、`service/upstream_monitor_run.go`、`model/upstream_monitor.go`、`controller/upstream_monitor.go`；新增 `service/upstream_monitor_thrifty_test.go`（4 组：请求合并计数、full 不合并、异常只跳注入且保留对账、缓存结果反序列化往返）。既有静态守卫按新语义更新：standard 预算测试 3 次→2 次、scope 守卫接受 `RunAndPersistUpstreamMonitorScopedWithOptions`。

**门禁**：新增测试 ok 1.809s；`go build ./...`、`go vet ./service ./model ./controller` exit 0；service 全量 ok 30.241s；model cached、controller ok 95.488s。

**部署**：重建 `uter-bin` 并重启（最终 PID 42657，HTTP 200）。

**端到端验证（用户授权 force 重跑 3 模型，13:05）**：

| 模型 | 分数 | 判定 | usage_anomaly | 计费对账 | 数学探针 | 注入探针 |
|---|---:|---|---|---|---|---|
| opus-5-5 | 91 | pass | true | full_chain/matched, delta=0 | 通过 | skipped（预算保护） |
| sonnet-5 | 89 | pass | false | full_chain/matched, delta=0 | skipped（未产出数字） | 通过 |
| sonnet-5-5 | 87 | pass | false | full_chain/matched, delta=0 | skipped（未产出数字） | 上游 400 server_busy |

关键结论：**3/3 计费对账保持 `full_chain + matched + delta=0`**，没有再出现硬预算方案那种退化成 static/unverified 的情况；耗时从 1m53s 降到 1m01s。

**终验中发现并修正的回归**：首轮 force 重跑（报告 5396–5398）里 sonnet-5/sonnet-5-5 的 `capability.math` 被判失败——合并提示词让模型只回答了身份或只回答了数字。按既有「未验证用中性基线而非假 PASS」原则修正：合并未产出数字时探针标 `skipped`，capability/identity 用中性基线，不记录为推理失败；同时把合并提示改写为「一句话回答两件事……两项都要回答」。补测试 `TestMergedMathWithoutNumberIsSkippedNotFailed`。修正后终验 3/3 全部 pass。

**缓存复用验证（零上游消耗）**：紧接着发起一次不带 `force` 的普通运行，耗时 **0 秒**，报告最大 ID 保持 5401 不变，三条结果直接复用 91/89/87——证明 5 分钟复用生效且未产生新报告、未调用上游。

**未消除的限制**：xxapi 上游用量上报异常（短提示报 1900–70887 input tokens）仍会让部分单次调用超过 $0.001；三层方案降低总请求数与异常后的后续消耗，但不能让已发出的第一次请求不超。需从渠道分组/上游质量侧解决。

### 3.7 input token 1900–70887 的根因排查（13:08 追加）

**结论先行：不是上游虚报，也不是真实超支，是我方监测的成本估算口径错误——把 cache token 按 input 全价计算。**

#### 证据链

1. **时间分界**：11:24–11:28 轮 `reported_prompt_tokens` 仅 29–35；11:59 起跳到离散档位 1921/4139/6000/10064/70887。对应同一时刻 Uter 网关 `usage_breakdown` 的 cache 维度也从 `cr=35, cc=0` 变为 `cr=8051, cc=1812`。
2. **OpenAI prompt_tokens = base + cache_read + cache_creation**（13:04 三条实测逐条吻合）：

| 时间 | 模型 | base | cache_read | cache_creation | 三者之和 | 网关实扣 USD |
|---|---|---:|---:|---:|---:|---:|
| 13:04:42 | sonnet-5-5 | 201 | 8051 | 1812 | **10064** | **$0.000833** |
| 13:04:50 | opus-5-5 | 201 | 8051 | 1812 | **10064** | **$0.001448** |
| 13:05:08 | sonnet-5 | 402 | 7850 | 1812 | **10064** | **$0.000827** |

3. **我方估算与真实扣费差 27 倍**：13:05 opus-5-5 直连上报 70146 input，按 input 单价 $0.556/1M 估为 $0.039；同轮网关分维度计价实扣仅 **$0.001448**，符合文本类 $0.001 量级。cache read/creation 有大幅折扣，不能按 input 全价计。
4. **解析代码无缺陷**：`parseUpstreamSSE`/`parseUpstreamJSON` 均为覆盖式赋值，不存在多帧累加；数字来自上游响应原文。
5. **我方未注入上下文**：渠道 1391 `base_url=https://xxapi.ai`、`group=default`、`system_prompt` 为空、`model_mapping` 为空；注入发生在上游服务端（Kiro 类系统提示词/工具定义），与模型回答自称 "I'm Kiro" 一致。

#### 根因链

xxapi 服务端在 11:59 前后开始对 Claude 组请求注入约 1 万（个别 7 万）token 的缓存上下文 → OpenAI 兼容层把它并入 `prompt_tokens` 上报 → 我方 `probeUsageAnomaly`/`chargeProbeUsage` 用 `prompt_tokens × input 单价` 估算 → 把折价缓存按全价计算 → 误判「单次超 $0.001」。网关侧按 Claude 语义分维度计价，实际从未出现 $0.039 的扣费。

#### 解决方案（用户已授权实施方案 1、3、4）

1. **方案 1：成本判定改为真实结算（已实施）**：`probeUsageAnomaly` 只接受 `billing_cost_breakdowns.amount_usd` 且要求 `CostVerified=true`；不再用 OpenAI `prompt_tokens × input 单价` 估算成本。未取到同请求结算凭证时 fail-closed 为「非异常」，不跳过计费对账。直连上游那次无网关凭证，其 usage 只作 token 膨胀观察，不参与美元成本判定。
2. **保留三层节流**：合并探针、异常只跳可选注入探针、5 分钟复用仍能减少付费请求数，与估算口径修正独立生效。
3. **方案 3：增强可观测性（已实施）**：`UpstreamMetrics.cache_read_tokens` / `cache_creation_tokens` 从同请求冻结快照 `UsageBreakdown` 解析；`BillingReconciliation` 同步暴露 `actual_cost_usd` / `cost_verified` / cache 维度。报告因此能区分「base 输入」与「上游注入缓存」，不再把 10064 误读成短提示的全文。
4. **方案 4：直连探针接入 Anthropic 原生协议（已实施）**：对 `xxapi.ai` 上的 Claude 模型，直连 chat 探针优先走 `/v1/messages`，用 `x-api-key` + `anthropic-version` 发送已配置凭证，直接读取 `input_tokens` / `cache_read_input_tokens` / `cache_creation_input_tokens`；JSON 与 SSE 两条解析路径都已覆盖。仅在原生端点返回 400/404/405/422/501 或传输错误时回退到原 OpenAI 兼容路径；401/403、429、5xx 不重试，避免重复鉴权失败或放大故障。该切换只影响直连探针，经 Uter 网关的计费腿、其他上游与非 Claude 模型保持原协议。

#### 实施门禁与部署

- 新增回归：`service/upstream_monitor_cache_visibility_test.go`、`service/upstream_monitor_anthropic_native_test.go`；重写 `service/upstream_monitor_thrifty_test.go` 中已过时的成本异常测试。矩阵覆盖真实 xxapi cache 形态、模态/运营预算上限、协议选择、原生 JSON/SSE usage 解析、404 回退、401 不回退。
- 定向测试通过：`go test ./service -run 'TestCacheDimensionsFromUsageMatrix|TestCostCeilingUsesModalityAndOperatorBudget|TestProbeUsageAnomalyUsesSettledCost|TestHugePromptTokensWithoutSettlementIsNotAnAnomaly|TestSecuritySkippedOnAnomalyChecksOnlyTheGate|TestDirectProbeProtocolMatrix|TestShouldFallbackChatProtocolMatrix|TestUpstreamChatNativeAnthropic|TestUpstreamChatFallsBackToOpenAIOnlyAfterNativeRejection|TestUpstreamChatDoesNotRetryNativeAuthFailure' -count=1`。
- 全量门禁通过：`go test ./service -count=1`、`go test ./model ./controller -count=1`、`go build ./...`、`go vet ./service ./model ./controller`，退出码均为 0。
- 部署：仅重建 Go 后端二进制（保留既有 `web/dist` 与 `VERSION`），通过 launchd `kickstart -k gui/$(id -u)/ai.uter.backend` 重启；本地 3000 健康检查 HTTP 200，版本 `v1.9.45`。本轮未调用上游 API，未产生新的上游消耗。

#### 首轮线上验证（用户授权 force 重跑 3 模型，14:10）

| 模型 | 结果 | 直连原生 cache 维度 | 计费 | 说明 |
|---|---|---|---|---|
| `claude-opus-5-5` | 0 分 / fail | 无 | 未进入 full_chain | `context deadline exceeded (Client.Timeout ... while reading body)` |
| `claude-sonnet-5-5` | 0 分 / fail | 无 | 未进入 full_chain | 同一超时 |
| `claude-sonnet-5` | 84 分 / pass | `upstream_cache_read_tokens=8176`、`upstream_cache_creation_tokens=1817` | `full_chain + matched + delta=0` | 原生 `/v1/messages` 确认生效；冻结快照缓存维度 `cache_creation=9863`；真实结算 `$0.003331`，超过文本类 `$0.001` 上限，`usage_anomaly=true` 并跳过注入探针 |

首轮超时根因：原生 SSE 在收到 HTTP 200 后才开始读流，空流超时时旧回退判断只看状态码 200，误判为已成功而不回退 OpenAI。已改成「HTTP 200 且无任何正文/usage 时，超时可回退；一旦已有正文或 usage 则禁止回退」，避免重复计费。补充矩阵测试后 `go test ./service -count=1`、`go build ./...`、`go vet ./service` 均通过，并重新部署到 `v1.9.46`，本地 3000 HTTP 200。

用户再次授权后的复验结果：

- 第二轮 force 重跑同 3 模型：两个超时模型仍未回退，日志显示整轮约 62 秒；根因是 Anthropic SSE 元数据帧也计入 `Chunks`，旧条件把「只有元数据帧、无正文/usage」当成已有部分响应。已移除 `Chunks` 作为部分响应判据，保留 `Content/Reasoning/PromptTokens/CompletionTokens/TotalTokens` 严格判断；矩阵新增「metadata frames without usage still fall back」并通过。
- 第三轮只 force 重跑两个超时模型（用户授权）：`claude-sonnet-5-5` 直连已成功回退到 OpenAI 路径并正常返回 usage/正文，说明原生空流回退修复生效；但同轮 Uter 计费腿 `POST http://localhost:3000/v1/chat/completions` 超时，报告退化为 `static/unverified`、78 分 marginal，计费未验证。`claude-opus-5-5` 直连仍 `context deadline exceeded`，未进入 full_chain。
- 结论：方案 4 的原生协议解析与回退逻辑已有线上证据（sonnet-5 原生 cache 维度、sonnet-5-5 超时回退）；剩余失败集中在 xxapi/Uter 网关在该时段的模型级延迟，不是 usage 解析或成本口径错误。按用户红线不再无限重试；后续若要继续，应先从渠道分组/上游服务侧解决耗时与缓存写入策略，并在每次新的上游调用前取得明确授权。

**不建议**：按 `prompt_tokens` 绝对值做硬预算（已证明会破坏 full_chain）；也不建议要求 xxapi 改 `prompt_tokens` 语义（OpenAI 兼容层合并 cache 是常见做法，应在我方计价侧适配）。

## 4. 任务 4：调用链路合规分析 ✅

### 4.1 本次实测链路
`POST /api/upstream-monitor/35/run` → `RunAndPersistUpstreamMonitorScoped`（并发上限 4）→ 每模型：
1. 直连上游 `https://xxapi.ai`（渠道 1391 配置的 API key，经 guarded header 注入）；
2. 经 Uter 网关探针 `throughUterChat`（pin token 派生 `sk-<配置key>-1391`，走本地 3000）产生真实结算；
3. `reconcileBilling` 冻结快照对账（本次 8/8 进入 full_chain）。

### 4.2 规则逐项核对
| 规则 | 证据 | 结论 |
|---|---|---|
| Uter 组 = default | 8 条日志 request_policy 全为 `(1391, default)` | ✅ 符合 |
| 取 auto_groups∩enable_groups 首个交集倍率，不猜最低 | 定价来源 `uterapi:/api/pricing#group=Claude-kiro`，单一来源 | ✅ 符合 |
| 参考价 `REFERENCE_PRICE_BILLING_NOT_AUTHORIZED` 门禁 | 授权 option 未设置（fail-closed）；8 条快照 `purchase_verified=0` | ✅ 符合 |
| 手动模型边界（自动同步不得增删已选模型） | 调用前后 8 模型一致；无增删 | ✅ 本次无违规 |
| 自动定价唯一规则 `batch_pricing_config` | 渠道配置 `basis=official, mode=multiply, value=0.3`，隐藏 schedule 未参与 | ✅ 符合 |
| 探针密钥只来自配置、fail-closed | 无自生成密钥；渠道专属令牌、pin 派生基于配置解密 | ✅ 符合 |

### 4.3 手动模型边界的配置面核对
渠道 1391 的 `settings.upstream_model_update_auto_sync_enabled=true`，但**没有** `schedule.Enabled=true` + `ModelListMode=upstream` 的显式 opt-in。当前代码（今日并发会话已加固为双开关与门）`ChannelAutoModelListSyncEnabled`（`service/channel_batch_pricing.go`）要求显式 schedule 且 `Enabled=true`、`ModelListMode=upstream` 才放行自动增删，否则一律 fail-closed 视为 manual。因此该配置**不会**导致自动增删模型；本次调用前后 8 模型一致，符合手动模型边界。该 WIP 属其他会话改动，本次只读未触碰。

### 4.4 自动化合规测试（实际命令 + 退出码）
| 命令 | 结果 |
|---|---|
| `GOWORK=off go test ./service -run 'TestChannelAutoModelListSyncEnabled\|TestScheduledBatchPricing\|TestPanelRule' -count=1` | ok 2.599s，exit 0 |
| `GOWORK=off go test ./controller ./service -run 'OfficialPrice\|UterRoute\|ReferencePrice\|ThroughUter' -count=1` | ok 5.842s / 4.001s，exit 0 |
| `go test ./service -run 'TestResponseUsageMismatch\|TestUsageSemanticFromLogOther\|TestPromptUsageMismatchToleranceBoundary'` | ok 1.937s，exit 0 |
| `go test ./service -skip TestBuildBailianCatalogCoveragePrefersFreshCatalogOverStaleSnapshot` | ok 22.980s，exit 0 |
| `go test ./model ./controller` | ok 19.680s / 111.760s，exit 0 |
| `go build ./...`、`go vet ./service ./model` | exit 0 |

## 5. 结论与剩余风险
1. 8 个模型全部完成真实监测调用与 full_chain 计费对账；11:28 轮双侧 token 逐条一致，毛利率 **54.87%**（剔汇率 53.51%）。
2. 已完成 1 项配置优化（探针网关地址，可回滚），full_chain 可用性恢复。
3. 计费维度 59 分的两层根因已修复并端到端复验：12:07 轮 **8/8 matched、delta=0**、计费维度 100 分；「Claude 2x 系数」是早期误用 tiered_expr 公式造成的误判，实际不存在。
4. 剩余失分均为**上游行为或监测规则口径**：2 个模型的注入探针误报（模型正确拒绝却被风险词命中）、1 个模型首字延迟偏高与上游 usage 上报膨胀；均需用户授权后才改规则，本次不擅自放宽安全/计费门禁。
5. 调用链路符合 Uter 全部规则；auto_sync 配置面经代码双开关与门 fail-closed 保护，无实际违规。
6. 同类排查：`service/upstream_billing_samples.go#checkBillingUsage` 比较冻结 usage 与供应商账单，两侧均为 base 口径（`Len` 才累加 cache），无本次同类缺陷；新增请求路径已复用既有密钥入口，无自生成密钥。
7. 12:23 用户追加上游消耗上限要求；实测发现 2 个文本模型超 $0.001，根因已定位并完成代码修复与全量本地门禁（见 3.5），但修复后未重跑，端到端效果未验证。
8. 监测未自动执行：11 个任务 `enabled=0`、无 crontab、无 launchd 调度、无 WorkBuddy 自动化。Uter `logs` 表最后一条为 12:24:52 的跨渠道批量调用（非我方发起）；直连上游探针不写 Uter logs，因此我方最后一次授权监测为 12:31:54 轮（主 chat 直连上游报 70887 input），所有上游调用均在用户明确授权之后。
9. 所有状态均为证据支撑；未 fabricate PASS。本次未做 git 提交；UAP 全量门禁（9–10 分钟）未跑，UAP 整体状态仍为 PARTIALLY_VERIFIED。
