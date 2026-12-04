# Claude-Pro 最便宜单模型监测与账单验证（2026-12-03）

## 0. 范围与授权

- 渠道：`Claude-Pro`（渠道 ID `1393`）。
- 监测任务：`Claude-Pro`（任务 ID `32`）。
- 用户要求：只对 Claude-Pro 中**最便宜的一个大模型**发起一次监测，核对计费与账单，计算毛利率，分析失分与链路合规。
- 实际执行：仅对 `claude-sonnet-5-5` 发起 **1 次非 force 监测**；未重试、未 force、未改渠道配置、未改价格配置。
- 凭据：上游控制台密码经系统设置揭示链路获取，仅内存使用；本报告不含用户名、密码或 API 密钥。

## 1. 结论摘要

| 项目 | 结果 |
|---|---|
| 选定模型 | `claude-sonnet-5-5` |
| 监测报告 | ID `5466`，run_id `umon_6be59603afccefdec6ab286b` |
| 监测结果 | `0` 分，`fail` |
| 直接失败原因 | 最小生成请求 `context deadline exceeded (Client.Timeout or context cancellation while reading body)` |
| 上游账单 | 1 条请求，15:51:57，`claude-sonnet-5-5`，`Claude Code · 福利 1.6x`，缓存读取 60、写入 0，实付约 `$0.00002`（概览页按 4 位小数显示 `-$0.0001`） |
| Uter 网关腿 | 无冻结快照、无 quota 结算、无 `billing_cost_breakdowns` |
| 计费对账 | 本次无法形成 matched/unmatched 结论；不是金额不一致，而是网关腿未产生 |
| Uter 毛利率 | **不适用（N/A）**：本次 0 收入、无可配对的网关腿成本，不能计算毛利率 |

## 2. 最便宜模型选择依据

从 Uter 实时定价中读取 Claude-Pro 8 个模型的单价倍率：

| 模型 | ModelRatio | CompletionRatio | CacheRatio | CreateCacheRatio |
|---|---:|---:|---:|---:|
| claude-opus-4-6 | 0.75 | 5 | 0.1 | 1.25 |
| claude-opus-4-7 | 0.75 | 5 | 0.1 | 1.25 |
| claude-opus-4-8 | 0.75 | 5 | 0.1 | 1.25 |
| claude-opus-5 | 0.75 | 5 | 0.1 | 1.25 |
| claude-opus-5-5 | 0.6 | 5 | 0.05 | 1.25 |
| claude-sonnet-4-6 | 0.45 | 5 | 0.1 | 1.25 |
| claude-sonnet-5 | 0.3 | 5 | 0.1 | 1.25 |
| **claude-sonnet-5-5** | **0.3** | **5** | **0.05** | **1.25** |

`claude-sonnet-5-5` 与 `claude-sonnet-5` 输入/输出倍率同为最低的 `0.3/5`，但 `claude-sonnet-5-5` 的缓存读取倍率更低（`0.05 < 0.1`），因此选定为最便宜的大模型。

## 3. 计费与账单详细对比

### 3.1 上游控制台基线

- 监测前：余额 `$46.22`；今日消耗 `$2.69 / 498` 次请求。
- 监测后：余额 `$46.22`；今日消耗仍显示 `$2.69 / 498` 次请求（页面按 4 位小数汇总，单次 `$0.00002` 不改变该显示值）。

### 3.2 本次请求配对

| 维度 | Uter 网关腿 | xxapi 上游账单 |
|---|---|---|
| 请求数 | 0 | 1 |
| 时间 | — | 2026-12-03 15:51:57 |
| 模型 | — | `claude-sonnet-5-5` |
| 上游分组 | — | `Claude Code · 福利 1.6x` |
| 输入 / 输出 tokens | — | `- / -`（未产生有效 usage） |
| 缓存读取 / 写入 | — | 60 / 0 |
| 首字 / 总耗时 | — | 6.8 秒 / 60.0 秒 |
| 流状态 | — | `error` |
| 实付 | — | `$0.00002`（概览页显示 `-$0.0001`） |
| 冻结快照 | 无 | 不适用 |
| settled quota | 无 | 不适用 |
| `billing_cost_breakdowns` | 无 | 不适用 |

### 3.3 毛利率

本次不能计算 Uter 毛利率：

- 收入端：无 Uter 网关腿，quota = 0，收入 = 0。
- 成本端：只有直连探针的上游审计成本 `$0.00002`，不能配给不存在的网关腿收入。
- 因此毛利率为 **N/A**，不是 0%，也不是负毛利。

这是按防复发标准执行的正确性要求：直连探针成本只能记为监测审计，禁止配给网关腿收入。

## 4. 监测指标与失分分析

### 4.1 结果概览

- 报告 ID：`5466`
- 分数：`0`
- verdict：`fail`
- 错误：`context deadline exceeded (Client.Timeout or context cancellation while reading body)`
- 探针：
  - `availability.models`：通过，模型列表返回 11 个模型。
  - `availability.chat`：失败，最小生成请求超时。

### 4.2 关键 metrics

| 指标 | 值 | 解读 |
|---|---:|---|
| http_status | 200 | HTTP 层可达 |
| models_endpoint_ok | true | 鉴权与模型列表正常 |
| model_advertised | true | 目标模型已暴露 |
| stream_supported | false | 本次未取得有效流 |
| ttft_ms / tpot_ms / tps | 0 | 无有效响应，不能评分 |
| reported_prompt_tokens | 0 | 无有效 usage |
| reported_completion_tokens | 0 | 无有效 usage |
| cache_read_tokens | 0 | 结算维度未冻结 |
| cache_creation_tokens | 0 | 结算维度未冻结 |
| usage_anomaly | false | 无真实结算，未触发异常 |
| billing.status | 空 | 未进入计费对账 |

### 4.3 失分根因

14 个维度全部为 0，是因为 `availability.chat` 最小生成请求失败后，后续 basic_chat、capabilities、streaming、latency、stability、billing、security 等均被标为 `upstream unreachable` 并跳过。这不是 14 个独立缺陷，而是同一个根因的连锁表现：

1. 模型列表和鉴权正常，说明账号、API 密钥、模型可见性没有问题。
2. 上游账单显示该请求等待 60 秒后以 `error` 结束，缓存读取 60、写入 0，未产生输入/输出 usage。
3. Uter 侧未产生冻结快照与网关腿，因此计费维度无法对账。
4. 这是上游模型级延迟/空流问题，不是 usage 解析错误，也不是金额算错。

## 5. 调用链路合规性

| 检查项 | 结论 |
|---|---|
| 浏览器登录 xxapi.ai | 完成；凭据经系统设置揭示链路获取，仅当次内存使用 |
| 监测调用范围 | 仅 1 个模型、1 次非 force 运行，符合用户本次授权 |
| 上游密钥来源 | 复用 Claude-Pro 渠道已配置密钥，未生成、未猜测、未硬编码 |
| 手动模型边界 | 未增删模型，未改渠道配置 |
| 价格规则 | 渠道 `pricing_mode=CHANNEL_SCOPED_ACTIVE`，自动定价规则为官方价 ×0.4；本次未改规则 |
| 采购分组 | 上游账单显示 `Claude Code · 福利 1.6x`；历史契约显示 1.6x 为采购分组倍率，影响毛利水平，不代表计费错误 |
| full_chain 计费对账 | 本次无网关腿，不能证明 full_chain；此前成功的同任务报告已有 5/8 matched 且 quota delta=0 的证据 |
| 凭据落盘 | 无用户名、密码、API 密钥写入报告、日志、记忆或提交 |

结论：本次调用链路在授权、模型边界、密钥来源和配置变更方面符合 Uter 规则；但链路在“最小生成请求 → 网关计费腿 → 冻结快照 → 结算对账”这一段被上游超时截断，所以本次无法完成计费合规证明。

## 6. 针对性优化实施结果

前四项已在源码中实施，第五项仍保持“需重新授权”：

1. **单协议独立超时（已实施）**：新增 `directProbeAttemptTimeout`，原生 `/v1/messages` 与 OpenAI 回退各自有 attempt deadline；默认 25 秒，且不超过总超时的 1/2，避免第一个协议耗尽整个全局 deadline。
2. **空流快速回退（已实施）**：HTTP 200 后若没有内容/usage，即使只有 metadata 帧，也视为不可用原生尝试并回退 OpenAI；一旦有正文或 usage，仍禁止回退以免重复计费。
3. **报告记录上游请求 ID（已实施）**：从响应头读取 `X-Request-Id` 等有限白名单头，写入 `metrics.upstream_request_id` 与 `billing.upstream_request_id`，不落 Authorization 等敏感头。
4. **区分生成失败与上游不可达（已实施）**：当模型列表与鉴权正常但最小生成请求失败时，connectivity/availability 保留已验证证据，只把基础对话标为失败并标记 `generation_unavailable`；模型列表也失败时才走原 `upstream_unreachable` 全零逻辑。
5. **低成本重试仍需重新授权**：本次上游请求已达 60 秒且无有效 usage；若继续线上验证，需用户明确授权后再选择其他时段或次便宜模型 `claude-sonnet-5`。

涉及文件：

- `service/upstream_monitor_transport.go`
- `service/upstream_monitor_dimensions.go`
- `service/upstream_monitor_types.go`
- `service/upstream_monitor_anthropic_native_test.go`
- `service/upstream_monitor_generation_failure_test.go`

门禁结果：`go test ./service -count=1 -timeout 600s`、`go test ./model ./controller -count=1 -timeout 600s`、`go build ./...`、`go vet ./service ./model ./controller` 全部 exit 0。

## 7. 执行与未解决项

- 服务端只收到 1 次成功 `POST /api/upstream-monitor/32/run`；未 force，未重试。
- 已关闭浏览器会话。
- 优化项已补测试并通过门禁；未重建、未重启本地 `:3000`，因此线上运行二进制尚未生效。
- 未改渠道分组、售价、模型列表或任何业务配置。
- 未调用上游 API 密钥；未 `git add`、未提交、未推送。
- 未解决：本次没有有效网关腿，Uter 毛利率无法计算；若要拿到可计算毛利率，需要用户重新授权后再次验证。
