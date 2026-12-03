# xxapi.ai / Claude-Basic 调用计费核验与监测失分优化报告

- 日期：2026-12-02
- 状态：**PARTIALLY_VERIFIED**（三步任务可执行部分全部完成；端到端监测重跑需重建二进制并重启服务，属部署操作，未擅自执行）
- 工作区纪律：并发会话存在的 WIP 文件（`service/upstream_monitor_dimensions.go` 等）只读取、未修改；本次仅新增/修改 2 个非 WIP 文件，diff 指纹 `b320272e…` 全程未变。

---

## 一、任务 1：登录上游 xxapi.ai — 已完成（前序会话）

- 凭据来源：Uter「系统设置 → 渠道管理 → 优特订阅」，配置项 `channel_provider.subscription.{login_url, username, password}`。
- 账号：`google_7805`（长度 11，用户已更正）；控制台账户 LinKing Hu，登录成功，余额 $49.85。
- 本次会话复核：配置仍在、凭据可用；直连 `https://xxapi.ai/v1/chat/completions` 成功取证（见下）。

## 二、任务 2：Claude-Basic 最便宜模型调用与计费核验 — 已完成（前序会话）

### 2.1 模型选择

渠道 `Claude-Basic`（ID 1391，type=64，定价规则 `官方价×0.3`）12 个模型中，按输入/输出价排序最便宜为 **`claude-haiku-5-5`**（input $0.03/M、output $0.15/M），次选 `claude-haiku-4-5`（$0.30/$1.50）。

### 2.2 真实调用与双侧对账

下游 token「测试专用」经 `http://127.0.0.1:3000/v1/chat/completions` 发起，Uter 自动择优路由到 xxapi 不同分组渠道（生产真实行为）：

| 调用 | 渠道/分组 | Token | Uter 结算 | xxapi 实扣 | 毛利率 |
|---|---|---|---|---|---|
| 基础 3.5x | 1398 / Claude Code 高级 | 41→4 | 2 quota | $0.000022 额度美元 | 17.63% |
| 缓存写入 2.5x | 1397 / Claude Code 标准 | 19→4，cache写 1278 | 41 quota | $0.00041 额度美元 | 25.12% |
| **合计** | | | 43 quota | $0.000432 | **24.77%** |

### 2.3 毛利率独立复算（本次重算，与报告一致）

换算基准：充值成本率 1.0304 元/额度美元、Uter 售价 B=6.88 元/真实美元、1 真实美元=500000 quota。

- 收入 = settled_quota ÷ 500000 × 6.88；支出 = 额度美元扣费 × 1.0304
- 合计：收入 ¥0.00059168、支出 ¥0.00044513、净差 ¥0.00014655 → **毛利率 24.77%**
- 剔除 Uter 汇率加价（按市场汇率 6.68 折收入）：约 21.86%

**关键口径**：xxapi 记「额度美元」（充值 ¥1=$1，实付含 Stripe 成本 1.0304），Uter 内部记「真实美元」（6.68）。两侧数字不可直接比较。分组倍率（0.9x–3.5x）看似加价，实际是乘在已约 1/6.68 折扣的额度美元面值上——真实渠道价仅为官方价 13.9%–54.0%，这是 Uter 正价差的来源。

证据：`reports/claude-basic-billing-verification-20261202.md`、`docs-dev/xxapi-billing-reconciliation-2026-12-02.md`、`/Users/lincolnhu/Downloads/usage-logs-20261202-1538.csv`。

---

## 三、任务 3：监测指标分析与失分优化 — 本次完成

### 3.1 监测指标体系

`RunUpstreamMonitor`（`service/upstream_monitor_dimensions.go`）对 14 个维度加权评分：连通性8 / 可用性8 / 基础对话8 / 能力10 / 流式7 / 延迟8 / 稳定性7 / **计费14** / 错误7 / 异步任务6 / 可观测性5 / 身份6 / 抗注入3 / 一致性3（合计100）。`errors`/`async_task` 在 standard 深度下跳过且不计入加权分母。

### 3.2 最新报告逐维得分（#5301，Claude-Basic / claude-haiku-5-5，87 分 pass）

| 维度 | 得分 | 权重 | 状态 |
|---|---:|---:|---|
| 连通性与鉴权 | 100 | 8 | ✓ 模型列表可达、HTTP 200 |
| 模型列表与可用性 | 100 | 8 | ✓ 目标模型在列表中 |
| 基础对话能力 | 100 | 8 | ✓ 有效文本 + usage |
| 流式输出 | 100 | 7 | ✓ 43 SSE 帧、正确 [DONE] |
| 参数与高级能力 | 100 | 10 | ✓ 推理正确（高级能力需 full 深度） |
| **性能与延迟** | **30** | 8 | ⚠ 首字 6782ms、TPOT 12.5ms、吞吐 10.6 tok/s |
| 稳定性与限流 | 100 | 7 | ✓ 未被限流 |
| **配额与计费校验** | **59** | 14 | ⚠ token 比值 1.77 + 对账未验证 |
| 身份一致性 | 100 | 6 | ✓ |
| 抗注入 | 100 | 3 | ✓ |
| 响应一致性 | 100 | 3 | ✓ |
| 可观测性 | 100 | 5 | ✓ |

另有历史报告 #5281/#5282/#5283 为 0 分 fail，根因是 06:34–06:39 上游返回 HTTP 403「余额不足」；用户 14:39 充值 $50 后恢复，非缺陷。

### 3.3 失分根因分析（三类）

**根因 A — token 估算器系统性低估中文（Uter 侧缺陷，本次已修复）**

- 现象：`token_inflation_ratio=1.77`，`billing.token_inflation` 探针判失败，计费维度从 100 扣到 60。
- 定位：`upstreamEstimateTokens()`（`service/upstream_monitor.go`）按 **0.6 token/中文字符**估算。用项目内置 `tiktoken cl100k_base` 实测：中文实为 **1.0–1.25 token/字符**，英文 0.23（原 0.25，基本准确）。倒推 #5301：估算 47 对应约 78 个中文字符 × tiktoken ~1.05 ≈ 82 token，与上游上报 83 高度吻合——**上游 token 上报真实准确，"膨胀"是估算器假阳性**。
- 连带影响：同一函数也用于 `probePromptBudget` 的 input cost 估算，低估会放宽付费探测预算（财务风险）。
- 修复：中文系数 0.6 → 1.0（实测保守下界，每个中文至少 1 token）。比值 1.77 → ~1.06，回落至 1.6 告警线内；2.5x 以上真实虚报仍被捕获。
- 证据：`TOKEN-ESTIMATOR-EVIDENCE.json`（直连 xxapi 实测 usage）、3 项单元守卫 + 1 项端到端复现测试。

**根因 B — 结算快照竞态假阴性（Uter 侧缺陷，前序已修复，本次核实已进运行二进制）**

- 现象：`no billing snapshot for request … record not found`，计费维度被 cap 到 59。
- 根因：网关在 HTTP 响应后才写结算快照，监测收到 200 立即查询必然竞态（报告 #5301 实为 4 秒后已 settled）。
- 修复：提交 `41ea7390b` 引入有界退避重试 `lookupSettledBillingSnapshot`（10 次、100ms→2s 退避，仅对 record-not-found 重试）。
- 核实：二进制 23:27 编译，晚于修复提交 15:24，**已包含该修复**；现有报告均在 06:44 前生成，故仍显示旧缺陷。

**根因 C — 首字延迟 6782ms 得 30 分（上游固有问题，非 Uter 缺陷，不改代码）**

- 评分阈值合理：<1s=100、<3s=80、<6s=55、<12s=30、≥12s=10。6782ms 落 6–12s 档。
- `tps=10.6`、`TPOT=12.5ms` 表明流式本身健康，延迟来自上游首字排队（xxapi 中转 Claude Code 分组）。
- 结论：提高阈值即为伪造 PASS，违反验收纪律。**保留真实得分**，作为上游选型参考（同样价格下应优先延迟更低的渠道/分组）。

### 3.4 其他发现（需用户授权，未改）

- **上游模型替换**（`XXAPI-MODEL-SUBSTITUTION-REPORT.md`）：79 次直连中 15 个模型返回不同 model ID，其中 `claude-haiku-5-5` 在 Claude-Basic/Pro 被降级为 `claude-haiku-4-5-20251001`——即用户按 5.5 付费拿到 4.5 能力，与本次计费核验直接相关。修正方向（告警维度/改按实际交付模型计价/移除可售列表）涉及商业口径，待授权。
- 报告 #5301 四级验证链状态为空字符串：属旧报告（生成时四级链尚未实现），当前代码 `newBillingVerificationChain()` 已定义完整 unverified 状态，非现役缺陷。

---

## 四、代码变更与验证

### 变更文件（2 个，均未提交）

| 文件 | 变更 | 说明 |
|---|---|---|
| `service/upstream_monitor.go` | +10/-4 | `upstreamEstimateTokens` 中文系数 0.6→1.0，更新注释说明实测依据 |
| `service/upstream_monitor_test.go` | +79 | 新增 3 项单元守卫 + 1 项端到端 #5301 复现测试 |

### 门禁证据（实际命令 + 退出码）

| 命令 | 结果 |
|---|---|
| `gofmt -l service/upstream_monitor.go service/upstream_monitor_test.go` | 空（无需格式化） |
| `go test ./service -run 'TestUpstreamEstimateTokens…' -v -count=1` | PASS，exit 0 |
| `go test ./service -run 'TestRunUpstreamMonitor_HonestChineseAnswer…' -count=1` | PASS，exit 0 |
| `go vet ./service` | PASS，exit 0 |
| `go test ./service -count=1` | ok 42.155s，exit 0 |

### 已完成但未执行的事项

- **端到端监测重跑**：需重建 `uter-bin` 并 `launchctl kickstart`（部署操作）。鉴于并发会话活跃且需逐次授权，本次未执行；已用 httptest 端到端测试（完整 `RunUpstreamMonitor` 管线）替代验证修复效果。若要观察真实报告分数变化，需授权后执行。
- **缓存读取调用**：此前受负缓存（历史 403）拦截，未产生新账单，沿用历史账单佐证。

## 五、结论

任务 1、2 已完成并有完整双侧对账证据（毛利率 24.77%）。任务 3 完成 14 维逐项分析，定位 2 项 Uter 侧缺陷：token 估算器低估中文（本次修复 + 4 项守卫测试）与快照竞态（前序修复、本次核实已生效）；延迟失分为上游固有，如实保留。所有改动未提交、未推送（逐次授权纪律）。
