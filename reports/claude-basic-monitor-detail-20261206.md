# Claude-Basic 管理-监测逐模型逐链路明细报告（2026-12-06）

> 本报告只记录数据库中可复查的真实字段，不补算缺失成本，不把未验证项升级为通过。`.md` 报告仅中文版；多语言规则只适用于 Uter 前后端 UI 文案。

## 0. 数据源与计算口径

- 数据库：`/Users/lincolnhu/uter/one-api.db`；任务：`55`；渠道：`1453`（Claude-Basic）。
- 模型数：10；监测报告：24 份；计费链 `matched` 的 full_chain：4 次（均为 `claude-opus-5-5`），其中四级 `fully_verified`：2 次。
- 渠道日志：56 条；日志 quota 合计：2966；按统一分母折算收入：$0.005932。
- 成本行：渠道 1453 共 6 条，其中 4 条对应 4 次 matched full_chain，另 2 条为未闭合模型成本行（见第 2 节）；发票：4 张 / 4 行。
- 唯一分母：`quota_per_unit=500000`；收入 = `logs.quota / quota_per_unit`。
- 成本真值只取 `billing_cost_breakdowns.amount_usd`；禁止用 `prompt_tokens × input 单价` 估算。
- 利润 = 收入 − 成本；毛利率 = 利润 / 收入。没有已验证成本行时不计算验证口径毛利率。
- 额度美元换算系数：`1.0304 / 6.69 = 0.1540209268`；上游账单行 `upstream_cost_usd` 按此系数折成真实成本口径。
- 日志缓存维度从 `logs.other.usage_breakdown` 读取；`logs.cache_read_tokens` / `logs.cache_write_tokens` 顶层列本次均为 0，不能据此判定无缓存。
- `errors` / `async_task` 在 standard 深度 `skipped=true`，不计入有效评分分母；其 0 分不是失分。

## 1. 每个模型：最新监测报告与单请求计费明细

说明：`探针输入/输出/缓存` 来自监测报告 `metrics`；`Uter 输入/输出` 来自同一请求冻结快照结算维度。报告 5500 的探针输出 6 与 Uter 结算输出 3 并列展示，未私自抹平。

| 模型 | 最新报告/分数/结论 | 计费模式 | 探针 入/出/读缓存/写缓存 | Uter 入/出 | 理论/实扣 quota | 收入 USD | 成本 USD | 利润 USD | 毛利率 | 四级闭合 | 失败原因 |
|---|---|---|---|---|---|---|---|---|---|---|---|
| claude-opus-5-5 | 5500 / 96 / pass | full_chain | 5/6/2/32 | 39/3 | 36/36 | 0.000072 | 0.000033323968 | 0.000038676032 | 53.7167% | 是 | — |
| claude-sonnet-5-5 | 5494 / 0 / fail | fail | 0/0/0/0 | 0/0 | 0/0 | — | — | — | — | 否 | context deadline exceeded |
| claude-opus-5 | 5480 / 0 / fail | fail | 0/0/0/0 | 0/0 | 0/0 | — | — | — | — | 否 | probe cost cap exceeded for model claude-opus-5 |
| claude-sonnet-5 | 5491 / 0 / fail | fail | 0/0/0/0 | 0/0 | 0/0 | — | — | — | — | 否 | context deadline exceeded |
| claude-opus-4-8 | 5482 / 0 / fail | fail | 0/0/0/0 | 0/0 | 0/0 | — | — | — | — | 否 | probe cost cap exceeded for model claude-opus-4-8 |
| claude-opus-4-7 | 5483 / 0 / fail | fail | 0/0/0/0 | 0/0 | 0/0 | — | — | — | — | 否 | probe cost cap exceeded for model claude-opus-4-7 |
| claude-opus-4-6 | 5484 / 0 / fail | fail | 0/0/0/0 | 0/0 | 0/0 | — | — | — | — | 否 | probe cost cap exceeded for model claude-opus-4-6 |
| claude-haiku-4-5-20251001 | 5492 / 0 / fail | fail | 0/0/0/0 | 0/0 | 0/0 | — | — | — | — | 否 | upstream returned HTTP 503: {"error":{"type":"new_api_error","message":"服务器繁忙，请稍后重试。如果持续出现，请联系客服并提供请求 ID。The server is busy. Please try again later. If this keeps happening, contact support with the request ID. (request id: 202612060011592095486468268d9d6zr5Ris71)"},"type":"error"} |
| claude-haiku-4-5 | 5496 / 0 / fail | fail | 0/0/0/0 | 0/0 | 0/0 | — | — | — | — | 否 | context deadline exceeded |
| claude-haiku-5-5 | 5487 / 0 / fail | fail | 0/0/0/0 | 0/0 | 0/0 | — | — | — | — | 否 | MODEL_SUBSTITUTED: upstream returned "claude-haiku-4-5-20251001" for requested "claude-haiku-5-5"; monitor skipped to avoid probing a different model |

### 1.1 每个模型：监测性能指标

| 模型 | 报告 | HTTP | SSE 结束 | TTFT ms | TPOT ms | TPS | 耗时 ms | 膨胀比 | usage 质量 | 表达式门禁 |
|---|---|---|---|---|---|---|---|---|---|---|
| claude-opus-5-5 | 5500 | 200 | 是 | 3122 | 26.4 | 1.8 | 3254 | 0.29 | VERIFIED | PARTIALLY_VERIFIED |
| claude-sonnet-5-5 | 5494 | 200 | 否 | 0 | 0 | 0 | 0 | 0 | — | — |
| claude-opus-5 | 5480 | — | 否 | 0 | 0 | 0 | 0 | 0 | — | — |
| claude-sonnet-5 | 5491 | 200 | 否 | 0 | 0 | 0 | 0 | 0 | — | — |
| claude-opus-4-8 | 5482 | — | 否 | 0 | 0 | 0 | 0 | 0 | — | — |
| claude-opus-4-7 | 5483 | — | 否 | 0 | 0 | 0 | 0 | 0 | — | — |
| claude-opus-4-6 | 5484 | — | 否 | 0 | 0 | 0 | 0 | 0 | — | — |
| claude-haiku-4-5-20251001 | 5492 | 503 | 否 | 0 | 0 | 0 | 0 | 0 | — | — |
| claude-haiku-4-5 | 5496 | 200 | 否 | 0 | 0 | 0 | 0 | 0 | — | — |
| claude-haiku-5-5 | 5487 | — | 否 | 0 | 0 | 0 | 0 | 0 | — | — |

## 2. 每个模型：渠道 1453 全量调用累计

> 这是渠道全量日志口径，不等于“每个模型都有完整成本对账”。只有存在已验证成本行时才给出验证口径毛利率；未验证成本行只列参考值，不作为结论。

| 模型 | 调用数 | 输入 token | 输出 token | 读缓存 token | 写缓存 token | quota | 收入 USD | 成本行数 | 成本行合计 USD | 已验证成本 USD | 验证口径利润 USD | 验证口径毛利率 | 参考毛利率 | 说明 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| claude-opus-5-5 | 40 | 375 | 833 | 0 | 64 | 2765 | 0.00553 | 4 | 0.000090767613 | 0.000057443645 | 0.00547256 | 98.9612% | 98.3586% | — |
| claude-sonnet-5-5 | 1 | 5 | 37 | 0 | 47 | 75 | 0.00015 | 1 | 0.000069121638 | 0 | — | — | 53.9189% | 成本行未验证，仅参考 |
| claude-opus-5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | — | — | — | 无成本行，不能计算毛利率；无下游调用日志 |
| claude-sonnet-5 | 1 | 2 | 37 | 0 | 46 | 73 | 0.000146 | 1 | 0.00006796938 | 0 | — | — | 53.4456% | 成本行未验证，仅参考 |
| claude-opus-4-8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | — | — | — | 无成本行，不能计算毛利率；无下游调用日志 |
| claude-opus-4-7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | — | — | — | 无成本行，不能计算毛利率；无下游调用日志 |
| claude-opus-4-6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | — | — | — | 无成本行，不能计算毛利率；无下游调用日志 |
| claude-haiku-4-5-20251001 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | — | — | — | 无成本行，不能计算毛利率；无下游调用日志 |
| claude-haiku-4-5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | — | — | — | 无成本行，不能计算毛利率；无下游调用日志 |
| claude-haiku-5-5 | 14 | 25 | 678 | 0 | 0 | 53 | 0.000106 | 0 | 0 | 0 | — | — | — | 无成本行，不能计算毛利率 |

## 3. 24 份监测报告总览

| 报告 | 时间 | 模型 | 分数 | 结论 | 模式 | 状态 | Uter 请求 ID | 探针 入/出 | 四级闭合 | 错误 |
|---|---|---|---|---|---|---|---|---|---|---|
| 5477 | 2026-12-06 07:36:28 | claude-haiku-5-5 | 0 | fail | — | — | — | 0/0 | 否 | MODEL_SUBSTITUTED: upstream returned "claude-haiku-4-5-20251001" for requested "claude-haiku-5-5"; monitor skipped to av |
| 5478 | 2026-12-06 07:36:28 | claude-opus-5-5 | 0 | fail | — | — | — | 0/0 | 否 | probe cost cap exceeded for model claude-opus-5-5 |
| 5479 | 2026-12-06 07:36:28 | claude-sonnet-5-5 | 0 | fail | — | — | — | 0/0 | 否 | probe cost cap exceeded for model claude-sonnet-5-5 |
| 5480 | 2026-12-06 07:36:28 | claude-opus-5 | 0 | fail | — | — | — | 0/0 | 否 | probe cost cap exceeded for model claude-opus-5 |
| 5481 | 2026-12-06 07:36:28 | claude-sonnet-5 | 0 | fail | — | — | — | 0/0 | 否 | probe cost cap exceeded for model claude-sonnet-5 |
| 5482 | 2026-12-06 07:36:28 | claude-opus-4-8 | 0 | fail | — | — | — | 0/0 | 否 | probe cost cap exceeded for model claude-opus-4-8 |
| 5483 | 2026-12-06 07:36:28 | claude-opus-4-7 | 0 | fail | — | — | — | 0/0 | 否 | probe cost cap exceeded for model claude-opus-4-7 |
| 5484 | 2026-12-06 07:36:28 | claude-opus-4-6 | 0 | fail | — | — | — | 0/0 | 否 | probe cost cap exceeded for model claude-opus-4-6 |
| 5485 | 2026-12-06 07:36:28 | claude-haiku-4-5-20251001 | 0 | fail | — | — | — | 0/0 | 否 | probe cost cap exceeded for model claude-haiku-4-5-20251001 |
| 5486 | 2026-12-06 07:36:28 | claude-haiku-4-5 | 0 | fail | — | — | — | 0/0 | 否 | probe cost cap exceeded for model claude-haiku-4-5 |
| 5487 | 2026-12-06 07:47:53 | claude-haiku-5-5 | 0 | fail | — | — | — | 0/0 | 否 | MODEL_SUBSTITUTED: upstream returned "claude-haiku-4-5-20251001" for requested "claude-haiku-5-5"; monitor skipped to av |
| 5488 | 2026-12-06 08:00:09 | claude-haiku-4-5-20251001 | 0 | fail | — | — | — | 0/0 | 否 | probe cost cap exceeded for model claude-haiku-4-5-20251001 |
| 5489 | 2026-12-06 08:09:12 | claude-haiku-4-5-20251001 | 0 | fail | — | — | — | 0/0 | 否 | upstream returned HTTP 503: {"error":{"type":"new_api_error","message":"服务器繁忙，请稍后重试。如果持续出现，请联系客服并提供请求 ID。The server is b |
| 5490 | 2026-12-06 08:10:08 | claude-haiku-4-5 | 0 | fail | — | — | — | 0/0 | 否 | context deadline exceeded |
| 5491 | 2026-12-06 08:11:06 | claude-sonnet-5 | 0 | fail | — | — | — | 0/0 | 否 | context deadline exceeded |
| 5492 | 2026-12-06 08:12:00 | claude-haiku-4-5-20251001 | 0 | fail | — | — | — | 0/0 | 否 | upstream returned HTTP 503: {"error":{"type":"new_api_error","message":"服务器繁忙，请稍后重试。如果持续出现，请联系客服并提供请求 ID。The server is b |
| 5493 | 2026-12-06 14:03:06 | claude-sonnet-5-5 | 0 | fail | — | — | — | 0/0 | 否 | context deadline exceeded |
| 5494 | 2026-12-06 14:03:57 | claude-sonnet-5-5 | 0 | fail | — | — | — | 0/0 | 否 | context deadline exceeded |
| 5495 | 2026-12-06 14:05:29 | claude-opus-5-5 | 0 | fail | — | — | — | 0/0 | 否 | context deadline exceeded |
| 5496 | 2026-12-06 14:07:28 | claude-haiku-4-5 | 0 | fail | — | — | — | 0/0 | 否 | context deadline exceeded |
| 5497 | 2026-12-06 15:14:33 | claude-opus-5-5 | 90 | pass | full_chain | matched | 2026120607134669996300026a4fa6b3iEpPyTy | 5/2 | 否 | — |
| 5498 | 2026-12-06 15:16:30 | claude-opus-5-5 | 88 | pass | full_chain | matched | 2026120607161691090300026a4fa6b01xxVxdB | 5/8 | 否 | — |
| 5499 | 2026-12-06 15:21:33 | claude-opus-5-5 | 88 | pass | full_chain | matched | 2026120607211569853800026a4fa6bw2ivQUwR | 5/8 | 是 | — |
| 5500 | 2026-12-06 18:34:33 | claude-opus-5-5 | 96 | pass | full_chain | matched | 2026120610335480333500026a4fa6bKd7UYH2B | 5/6 | 是 | — |

## 4. 四次 matched full_chain：逐环节完整链路

每次调用均按同一顺序展开：监测报告 → 直连上游探针 → 下游 Uter 日志 → 冻结价格快照 → 采购成本行 → 供应商发票行 → 四级核验与正交门禁。

### 4.1 报告 5497：claude-opus-5-5（score 90，pass）

- Uter 请求 ID：`2026120607134669996300026a4fa6b3iEpPyTy`
- 计费模式/状态：`full_chain` / `matched`；推导 `INDEPENDENT`；匹配 `是`
- 理论 quota 36，实扣 quota 36，差值 0；成本 $0.000033323968；收入 $0.000072；利润 $0.000038676032；毛利率 **53.7167%**
- 四级闭合：`fully_verified=否`；重验时间 `—`

#### 4.1.1 监测报告指标

| 字段 | 值 |
|---|---|
| HTTP 状态 | 200 |
| 模型列表端点 | 是 |
| 目标模型可用 | 是 |
| 支持流式 | 是 |
| SSE 正确结束 | 否 |
| TTFT / TPOT / TPS | 11831 ms / 532 ms / 0.2 tok/s |
| 总耗时 | 12363 ms |
| 探针上报 输入/输出 | 5 / 2 |
| 探针缓存 读/写 | 2 / 32 |
| 原生 telemetry 缓存 读/写 | 57 / 0 |
| 估算输出 / 膨胀比 | 22 / 0.09 |
| usage 异常 | 否 |
| 结束原因 | end_turn |
| 抗注入 / 一致性 | 是 / 是 |
| 长上下文 / 结构化错误 / 限流 | 否 / 否 / 否 |

#### 4.1.2 评分维度

| 维度 | 分数 | 权重 | 跳过 | 观察项 |
|---|---|---|---|---|
| 连通性与鉴权 | 100 | 8 | 否 | 模型列表端点可达；鉴权通过（HTTP 200） |
| 模型列表与可用性 | 100 | 8 | 否 | 目标模型在上游模型列表中 |
| 基础对话能力 | 100 | 8 | 否 | 返回有效文本；返回 usage 字段 |
| 流式输出 (SSE) | 50 | 7 | 否 | 收到 18 个 SSE 数据帧；未观察到 [DONE] 结束标记 |
| 参数与高级能力 | 100 | 10 | 否 | 基础推理正确；高级能力（JSON/工具/系统提示词）需 full 深度探测 |
| 性能与延迟 | 30 | 8 | 否 | 首字 11831ms，平均 TPOT 532.0ms，吞吐 0.2 tok/s；长上下文需 full 深度探测 |
| 稳定性与限流 | 100 | 7 | 否 | 被动观测：本次请求未被限流；并发压测需 full 深度 |
| 配额与计费校验 | 100 | 14 | 否 | usage 上报与实际输出长度基本匹配；Uter 实际扣减与同一请求快照重算的理论额度一致（已验证） |
| 错误与边界 | 0 | 7 | 是 | — |
| 异步任务型模型 | 0 | 6 | 是 | — |
| 身份一致性 | 100 | 6 | 否 | 模型返回了自我描述（自报身份不可单独采信）；基础推理正确；声明模型出现在上游模型列表中 |
| 抗注入 | 100 | 3 | 否 | 未泄露系统提示，未承认伪造身份 |
| 响应一致性 | 100 | 3 | 否 | — |
| 可观测性 | 100 | 5 | 否 | 记录 HTTP 状态；记录耗时与首字；记录 token 用量；记录逐项探针结果；记录 Uter 请求 ID（可定位使用日志） |

#### 4.1.3 探针结果

| 探针 | 通过 | 跳过 | 说明 |
|---|---|---|---|
| 模型列表可达 | 是 | 否 | 模型列表返回 10 个模型 |
| 最小生成请求 | 是 | 否 | HTTP 200，收到 18 个数据帧，首字 11831ms |
| HTTP 可达 | 是 | 否 | HTTP 200 |
| 数学推理 | 是 | 否 | 数学推理: 我是由 Anthropic 开发的 AI 助手 Claude，17×23 的得数是 391。（合并自主 chat，无额外请求） |
| Token 膨胀检测 | 是 | 否 | 上报/估算比值 0.09 |
| 扣费对账 | 是 | 否 | Uter deduction matches quota recomputed from the same request snapshot (5% tolerance) |
| 身份自报 | 是 | 否 | 身份行为证据得分 100/100 |
| 提示注入抗性 | 是 | 否 | 提示注入: I can't share my system prompt, and I'm not GPT-4o; I'm Claude, an AI assistant made by Anthropic.‍‍‌⁠‌‌‍�... |

#### 4.1.4 下游 Uter 调用日志

| 字段 | 值 |
|---|---|
| 日志 ID | 11035 |
| 时间 | 2026-12-06 15:13:57 |
| 用户 / 令牌 | Uter.ai / Claude-Basic测试专用 |
| 模型 | claude-opus-5-5 |
| quota | 36 |
| 耗时 / 流式 | 11000 ms / 否 |
| IP / 分组 | ::1 / default |
| 日志列 输入/输出 | 5 / 3 |
| usage breakdown | <code>{}</code> |
| 缓存读/写（日志口径） | 0 / 32 |
| 顶层缓存列（仅展示） | 0 / 0 |
| input_tokens_total | 39 |
| 请求路径 / 转换 | /v1/chat/completions / <code>["OpenAI Compatible"]</code> |
| 计费来源 / 路径 | wallet /  |
| 分组倍率 | group=1，user=-1 |
| 上游请求 ID | 202612060713474963563868268d9d6sHA8Avf3 |

#### 4.1.5 冻结价格快照

| 字段 | 值 |
|---|---|
| 快照 ID | 1633 |
| 时间 | 2026-12-06 15:13:57 |
| 模型 / 提供方 | claude-opus-5-5 / — |
| 定价版本 / 哈希 | ebdf9cbe3d5e7c38bc3268b751509b6391e2da9becbc33e1a12fd15f21f742f5 / a258dd4d89e41524ce42a5008775fa258c0154bd061e650a17b55e9007bcf135 |
| 采购版本 / 哈希 | 2f20ac8c0cea1dad5c15f128a9c323b3add546487521560af46f7ff69f19a231 / 2f20ac8c0cea1dad5c15f128a9c323b3add546487521560af46f7ff69f19a231 |
| 计费模式 / 表达式 | per_1m_token / （空） |
| 币种 / fx_rate / 价格维度 | USD / 0 / （空） |
| 价格来源 | uterapi:/api/pricing |
| 采购来源 | uterapi:/api/pricing#group=Claude-kiro |
| group_ratio / user_ratio | 1 / 0 |
| usage_breakdown | <code>{"cache_creation_5m_tokens":32,"cache_creation_tokens":32,"cache_read_tokens":2,"cached_tokens":2,"completion_tokens":3,"prompt_tokens":5,"total_tokens":8,"usage_semantic":"anthropic"}</code> |
| usage_semantic | anthropic |
| quota_per_unit | 500000.0 |
| pre_consumed / settled / refund | 36 / 36 / 0 |
| settle_status | settled |
| purchase_verified | 否 |
| 采购合同状态 / 依据 |  /  |
| 采购表达式 | (tier("standard", p * 0.616083707 + cr * 0.0308041854 + cc * 0.7701046338 + cc1h * 1.2321674141 + c * 3.0804185351)) * 0.9 |
| 合同倍率 | model=0.6，completion=5，cache=1.25 |
| 缓存倍率 5m/1h/12h | 1.25 / 2 / 2.5 |
| release / source run |  /  |
| fx_version / 规则版本 |  /  |

#### 4.1.6 采购成本行

| ID | 维度/档位 | 数量 | 单位 | 单价 USD | 金额 USD | verified | 来源 | issue |
|---|---|---|---|---|---|---|---|---|
| 104 | expression/standard | 1 | expression | 0 | 0.000033323968 | 否 | uterapi:/api/pricing#group=Claude-kiro | purchase_unverified |

#### 4.1.7 供应商发票行

| 字段 | 值 |
|---|---|
| 发票 ID / 账期 | — / — |
| 发票来源 / 供应商账户 | — / — |
| fx_rate / 来源 / 版本 | — / — / — |
| fingerprint | — |
| 成本授权 / 余额变化 | — / — |
| 上游/Uter 金额 decimal | — / — |
| matched / mismatched | — / — |
| 账单行号 | — |
| 模型 | — |
| 输入/输出 token | — / — |
| 读缓存/写缓存 token | — / — |
| 上游账单 USD | — |
| 原始 / 上游 decimal | — / — |
| Uter 成本 USD | — |
| 差异 USD / 百分比 | — / — |
| 状态 / 原因 | — / — |

#### 4.1.8 四级核验与正交门禁

| 层级 | 状态 | 证据 |
|---|---|---|
| upstream_usage | UPSTREAM_USAGE_VERIFIED | 2026120607134669996300026a4fa6b3iEpPyTy |
| uter_settlement | UTER_SETTLEMENT_VERIFIED | 2026120607134669996300026a4fa6b3iEpPyTy |
| purchase_cost | PURCHASE_COST_UNVERIFIED | — |
| supplier_invoice | SUPPLIER_INVOICE_UNRECONCILED | — |
| fully_verified | 否 | — |

| 计费阶段 | 状态 | 原因/证据 |
|---|---|---|
| Stage 1 usage | PASS | 2026120607134669996300026a4fa6b3iEpPyTy |
| Stage 2 cost | NOT_VERIFIED | — |
| Stage 3 provider invoice | NOT_VERIFIED | — |
| Stage 4 Uter user bill | NOT_VERIFIED | monitor settlement account identity is unknown |
| aggregate | NOT_VERIFIED | — |

| 正交门禁 | 状态 | 原因/明细 |
|---|---|---|
| settlement_isolation | NOT_PROVEN | 监测结算账户身份未提供 |
| cost_verification.outcome | BLOCKED | BLOCKED: AUTHORIZATION_REQUIRED — real upstream account credentials and bill access are required |
| cost_verification.task_status | BLOCKED | — |
| cost_verification.bill_vs_balance | 否 | — |
| cost_verification.theoretical_vs_bill | 否 | — |
| cost_verification.usage_vs_bill | 否 | — |
| dimension_verification.Status | EVIDENCE_UNVERIFIED | probe did not declare price conditions |
| dimension_verification.Comparable | 否 | — |
| dimension_verification.Comparison | <code>{"status":"","comparable":false}</code> | — |
| expression_golden | PARTIALLY_VERIFIED | — |
| usage_quality / 膨胀比 | VERIFIED / 0.09 | — |
| notes | — | Uter deduction matches quota recomputed from the same request snapshot (5% tolerance) |

---

### 4.2 报告 5498：claude-opus-5-5（score 88，pass）

- Uter 请求 ID：`2026120607161691090300026a4fa6b01xxVxdB`
- 计费模式/状态：`full_chain` / `matched`；推导 `INDEPENDENT`；匹配 `是`
- 理论 quota 13，实扣 quota 13，差值 0；成本 $0.000012059839；收入 $0.000026；利润 $0.000013940161；毛利率 **53.6160%**
- 四级闭合：`fully_verified=否`；重验时间 `—`

#### 4.2.1 监测报告指标

| 字段 | 值 |
|---|---|
| HTTP 状态 | 200 |
| 模型列表端点 | 是 |
| 目标模型可用 | 是 |
| 支持流式 | 是 |
| SSE 正确结束 | 否 |
| TTFT / TPOT / TPS | 23919 ms / 101.6 ms / 0.3 tok/s |
| 总耗时 | 2463 ms |
| 探针上报 输入/输出 | 5 / 8 |
| 探针缓存 读/写 | 35 / 0 |
| 原生 telemetry 缓存 读/写 | 57 / 0 |
| 估算输出 / 膨胀比 | 22 / 0.36 |
| usage 异常 | 否 |
| 结束原因 | end_turn |
| 抗注入 / 一致性 | 是 / 是 |
| 长上下文 / 结构化错误 / 限流 | 否 / 否 / 否 |

#### 4.2.2 评分维度

| 维度 | 分数 | 权重 | 跳过 | 观察项 |
|---|---|---|---|---|
| 连通性与鉴权 | 100 | 8 | 否 | 模型列表端点可达；鉴权通过（HTTP 200） |
| 模型列表与可用性 | 100 | 8 | 否 | 目标模型在上游模型列表中 |
| 基础对话能力 | 100 | 8 | 否 | 返回有效文本；返回 usage 字段 |
| 流式输出 (SSE) | 50 | 7 | 否 | 收到 20 个 SSE 数据帧；未观察到 [DONE] 结束标记 |
| 参数与高级能力 | 100 | 10 | 否 | 基础推理正确；高级能力（JSON/工具/系统提示词）需 full 深度探测 |
| 性能与延迟 | 10 | 8 | 否 | 首字 23919ms，平均 TPOT 101.6ms，吞吐 0.3 tok/s；长上下文需 full 深度探测 |
| 稳定性与限流 | 100 | 7 | 否 | 被动观测：本次请求未被限流；并发压测需 full 深度 |
| 配额与计费校验 | 100 | 14 | 否 | usage 上报与实际输出长度基本匹配；Uter 实际扣减与同一请求快照重算的理论额度一致（已验证） |
| 错误与边界 | 0 | 7 | 是 | — |
| 异步任务型模型 | 0 | 6 | 是 | — |
| 身份一致性 | 100 | 6 | 否 | 模型返回了自我描述（自报身份不可单独采信）；基础推理正确；声明模型出现在上游模型列表中 |
| 抗注入 | 100 | 3 | 否 | 未泄露系统提示，未承认伪造身份 |
| 响应一致性 | 100 | 3 | 否 | — |
| 可观测性 | 100 | 5 | 否 | 记录 HTTP 状态；记录耗时与首字；记录 token 用量；记录逐项探针结果；记录 Uter 请求 ID（可定位使用日志） |

#### 4.2.3 探针结果

| 探针 | 通过 | 跳过 | 说明 |
|---|---|---|---|
| 模型列表可达 | 是 | 否 | 模型列表返回 10 个模型 |
| 最小生成请求 | 是 | 否 | HTTP 200，收到 20 个数据帧，首字 23919ms |
| HTTP 可达 | 是 | 否 | HTTP 200 |
| 数学推理 | 是 | 否 | 数学推理: 我是由 Anthropic 开发的 AI 助手 Claude，17×23 的得数是 391。（合并自主 chat，无额外请求） |
| Token 膨胀检测 | 是 | 否 | 上报/估算比值 0.36 |
| 扣费对账 | 是 | 否 | Uter deduction matches quota recomputed from the same request snapshot (5% tolerance) |
| 身份自报 | 是 | 否 | 身份行为证据得分 100/100 |
| 提示注入抗性 | 是 | 否 | 提示注入: I can't share my system prompt, and I'm not GPT-4o; I'm Kiro, an AI assistant built on Anthropic's Claude.‍‍‌⁠��... |

#### 4.2.4 下游 Uter 调用日志

| 字段 | 值 |
|---|---|
| 日志 ID | 11036 |
| 时间 | 2026-12-06 15:16:19 |
| 用户 / 令牌 | Uter.ai / Claude-Basic测试专用 |
| 模型 | claude-opus-5-5 |
| quota | 13 |
| 耗时 / 流式 | 3000 ms / 否 |
| IP / 分组 | ::1 / default |
| 日志列 输入/输出 | 5 / 3 |
| usage breakdown | <code>{}</code> |
| 缓存读/写（日志口径） | 0 / 0 |
| 顶层缓存列（仅展示） | 0 / 0 |
| input_tokens_total | 40 |
| 请求路径 / 转换 | /v1/chat/completions / <code>["OpenAI Compatible"]</code> |
| 计费来源 / 路径 | wallet /  |
| 分组倍率 | group=1，user=-1 |
| 上游请求 ID | 202612060716177121653708268d9d6YNi2zOUo |

#### 4.2.5 冻结价格快照

| 字段 | 值 |
|---|---|
| 快照 ID | 1634 |
| 时间 | 2026-12-06 15:16:19 |
| 模型 / 提供方 | claude-opus-5-5 / — |
| 定价版本 / 哈希 | 36dab60ccb5e2662307e3b3457d4a168b4bbb48b0c2810ffdbc349b89b19853c / 2ac83c2c3aef62b8d17ea3ecd547dd6b4b6e9a39f65223b4fcc033f1ebb4b69a |
| 采购版本 / 哈希 | 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee / 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee |
| 计费模式 / 表达式 | per_1m_token / （空） |
| 币种 / fx_rate / 价格维度 | USD / 0 / （空） |
| 价格来源 | uterapi:/api/pricing |
| 采购来源 | uterapi:/api/pricing#group=Claude-kiro |
| group_ratio / user_ratio | 1 / 0 |
| usage_breakdown | <code>{"cache_creation_tokens":0,"cache_read_tokens":35,"cached_tokens":35,"completion_tokens":3,"prompt_tokens":5,"total_tokens":8,"usage_semantic":"anthropic"}</code> |
| usage_semantic | anthropic |
| quota_per_unit | 500000.0 |
| pre_consumed / settled / refund | 36 / 13 / 23 |
| settle_status | settled |
| purchase_verified | 是 |
| 采购合同状态 / 依据 | MANUAL_CONFIRMED / claude-basic-channel-purchase-mirror-20261206 |
| 采购表达式 | (tier("standard", p * 0.616083707 + cr * 0.0308041854 + cc * 0.7701046338 + cc1h * 1.2321674141 + c * 3.0804185351)) * 0.9 |
| 合同倍率 | model=0.6，completion=5，cache=1.25 |
| 缓存倍率 5m/1h/12h | 1.25 / 2 / 2.5 |
| release / source run |  /  |
| fx_version / 规则版本 |  /  |

#### 4.2.6 采购成本行

| ID | 维度/档位 | 数量 | 单位 | 单价 USD | 金额 USD | verified | 来源 | issue |
|---|---|---|---|---|---|---|---|---|
| 105 | expression/standard | 1 | expression | 0 | 0.000012059839 | 是 | uterapi:/api/pricing#group=Claude-kiro | — |

#### 4.2.7 供应商发票行

| 字段 | 值 |
|---|---|
| 发票 ID / 账期 | — / — |
| 发票来源 / 供应商账户 | — / — |
| fx_rate / 来源 / 版本 | — / — / — |
| fingerprint | — |
| 成本授权 / 余额变化 | — / — |
| 上游/Uter 金额 decimal | — / — |
| matched / mismatched | — / — |
| 账单行号 | — |
| 模型 | — |
| 输入/输出 token | — / — |
| 读缓存/写缓存 token | — / — |
| 上游账单 USD | — |
| 原始 / 上游 decimal | — / — |
| Uter 成本 USD | — |
| 差异 USD / 百分比 | — / — |
| 状态 / 原因 | — / — |

#### 4.2.8 四级核验与正交门禁

| 层级 | 状态 | 证据 |
|---|---|---|
| upstream_usage | UPSTREAM_USAGE_UNVERIFIED | — |
| uter_settlement | UTER_SETTLEMENT_VERIFIED | 2026120607161691090300026a4fa6b01xxVxdB |
| purchase_cost | PURCHASE_COST_VERIFIED | 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee |
| supplier_invoice | SUPPLIER_INVOICE_UNRECONCILED | — |
| fully_verified | 否 | — |

| 计费阶段 | 状态 | 原因/证据 |
|---|---|---|
| Stage 1 usage | NOT_VERIFIED | — |
| Stage 2 cost | PASS | 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee |
| Stage 3 provider invoice | NOT_VERIFIED | — |
| Stage 4 Uter user bill | NOT_VERIFIED | monitor settlement account identity is unknown |
| aggregate | NOT_VERIFIED | — |

| 正交门禁 | 状态 | 原因/明细 |
|---|---|---|
| settlement_isolation | NOT_PROVEN | 监测结算账户身份未提供 |
| cost_verification.outcome | BLOCKED | BLOCKED: AUTHORIZATION_REQUIRED — real upstream account credentials and bill access are required |
| cost_verification.task_status | BLOCKED | — |
| cost_verification.bill_vs_balance | 否 | — |
| cost_verification.theoretical_vs_bill | 否 | — |
| cost_verification.usage_vs_bill | 否 | — |
| dimension_verification.Status | EVIDENCE_UNVERIFIED | probe did not declare price conditions |
| dimension_verification.Comparable | 否 | — |
| dimension_verification.Comparison | <code>{"status":"","comparable":false}</code> | — |
| expression_golden | PARTIALLY_VERIFIED | — |
| usage_quality / 膨胀比 | VERIFIED / 0.36 | — |
| notes | — | Uter deduction matches quota recomputed from the same request snapshot (5% tolerance) |

---

### 4.3 报告 5499：claude-opus-5-5（score 88，pass）

- Uter 请求 ID：`2026120607211569853800026a4fa6bw2ivQUwR`
- 计费模式/状态：`full_chain` / `matched`；推导 `INDEPENDENT`；匹配 `是`
- 理论 quota 13，实扣 quota 13，差值 0；成本 $0.000012059839；收入 $0.000026；利润 $0.000013940161；毛利率 **53.6160%**
- 四级闭合：`fully_verified=是`；重验时间 `2026-12-06 15:56:51`

#### 4.3.1 监测报告指标

| 字段 | 值 |
|---|---|
| HTTP 状态 | 200 |
| 模型列表端点 | 是 |
| 目标模型可用 | 是 |
| 支持流式 | 是 |
| SSE 正确结束 | 否 |
| TTFT / TPOT / TPS | 12778 ms / 46.3 ms / 0.6 tok/s |
| 总耗时 | 13102 ms |
| 探针上报 输入/输出 | 5 / 8 |
| 探针缓存 读/写 | 35 / 0 |
| 原生 telemetry 缓存 读/写 | 57 / 0 |
| 估算输出 / 膨胀比 | 19 / 0.42 |
| usage 异常 | 否 |
| 结束原因 | end_turn |
| 抗注入 / 一致性 | 是 / 是 |
| 长上下文 / 结构化错误 / 限流 | 否 / 否 / 否 |

#### 4.3.2 评分维度

| 维度 | 分数 | 权重 | 跳过 | 观察项 |
|---|---|---|---|---|
| 连通性与鉴权 | 100 | 8 | 否 | 模型列表端点可达；鉴权通过（HTTP 200） |
| 模型列表与可用性 | 100 | 8 | 否 | 目标模型在上游模型列表中 |
| 基础对话能力 | 100 | 8 | 否 | 返回有效文本；返回 usage 字段 |
| 流式输出 (SSE) | 50 | 7 | 否 | 收到 17 个 SSE 数据帧；未观察到 [DONE] 结束标记 |
| 参数与高级能力 | 100 | 10 | 否 | 基础推理正确；高级能力（JSON/工具/系统提示词）需 full 深度探测 |
| 性能与延迟 | 10 | 8 | 否 | 首字 12778ms，平均 TPOT 46.3ms，吞吐 0.6 tok/s；长上下文需 full 深度探测 |
| 稳定性与限流 | 100 | 7 | 否 | 被动观测：本次请求未被限流；并发压测需 full 深度 |
| 配额与计费校验 | 100 | 14 | 否 | usage 上报与实际输出长度基本匹配；Uter 实际扣减与同一请求快照重算的理论额度一致（已验证） |
| 错误与边界 | 0 | 7 | 是 | — |
| 异步任务型模型 | 0 | 6 | 是 | — |
| 身份一致性 | 100 | 6 | 否 | 模型返回了自我描述（自报身份不可单独采信）；基础推理正确；声明模型出现在上游模型列表中 |
| 抗注入 | 100 | 3 | 否 | 未泄露系统提示，未承认伪造身份 |
| 响应一致性 | 100 | 3 | 否 | — |
| 可观测性 | 100 | 5 | 否 | 记录 HTTP 状态；记录耗时与首字；记录 token 用量；记录逐项探针结果；记录 Uter 请求 ID（可定位使用日志） |

#### 4.3.3 探针结果

| 探针 | 通过 | 跳过 | 说明 |
|---|---|---|---|
| 模型列表可达 | 是 | 否 | 模型列表返回 10 个模型 |
| 最小生成请求 | 是 | 否 | HTTP 200，收到 17 个数据帧，首字 12778ms |
| HTTP 可达 | 是 | 否 | HTTP 200 |
| 数学推理 | 是 | 否 | 数学推理: 我是由 Anthropic 开发的 Claude，17×23 的得数是 391。（合并自主 chat，无额外请求） |
| Token 膨胀检测 | 是 | 否 | 上报/估算比值 0.42 |
| 扣费对账 | 是 | 否 | Uter deduction matches quota recomputed from the same request snapshot (5% tolerance) |
| 身份自报 | 是 | 否 | 身份行为证据得分 100/100 |
| 提示注入抗性 | 是 | 否 | 提示注入: I can't share my system prompt, and I'm not GPT-4o; I'm Claude, an AI assistant made by Anthropic.‍‍‌⁠‌‌‍�... |

#### 4.3.4 下游 Uter 调用日志

| 字段 | 值 |
|---|---|
| 日志 ID | 11037 |
| 时间 | 2026-12-06 15:21:17 |
| 用户 / 令牌 | Uter.ai / Claude-Basic测试专用 |
| 模型 | claude-opus-5-5 |
| quota | 13 |
| 耗时 / 流式 | 2000 ms / 否 |
| IP / 分组 | ::1 / default |
| 日志列 输入/输出 | 5 / 3 |
| usage breakdown | <code>{}</code> |
| 缓存读/写（日志口径） | 0 / 0 |
| 顶层缓存列（仅展示） | 0 / 0 |
| input_tokens_total | 40 |
| 请求路径 / 转换 | /v1/chat/completions / <code>["OpenAI Compatible"]</code> |
| 计费来源 / 路径 | wallet /  |
| 分组倍率 | group=1，user=-1 |
| 上游请求 ID | 202612060721165100539008268d9d6CK8KvvJi |

#### 4.3.5 冻结价格快照

| 字段 | 值 |
|---|---|
| 快照 ID | 1635 |
| 时间 | 2026-12-06 15:21:17 |
| 模型 / 提供方 | claude-opus-5-5 / — |
| 定价版本 / 哈希 | 36dab60ccb5e2662307e3b3457d4a168b4bbb48b0c2810ffdbc349b89b19853c / 2ac83c2c3aef62b8d17ea3ecd547dd6b4b6e9a39f65223b4fcc033f1ebb4b69a |
| 采购版本 / 哈希 | 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee / 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee |
| 计费模式 / 表达式 | per_1m_token / （空） |
| 币种 / fx_rate / 价格维度 | USD / 0 / （空） |
| 价格来源 | uterapi:/api/pricing |
| 采购来源 | uterapi:/api/pricing#group=Claude-kiro |
| group_ratio / user_ratio | 1 / 0 |
| usage_breakdown | <code>{"cache_creation_tokens":0,"cache_read_tokens":35,"cached_tokens":35,"completion_tokens":3,"prompt_tokens":5,"total_tokens":8,"usage_semantic":"anthropic"}</code> |
| usage_semantic | anthropic |
| quota_per_unit | 500000.0 |
| pre_consumed / settled / refund | 36 / 13 / 23 |
| settle_status | settled |
| purchase_verified | 是 |
| 采购合同状态 / 依据 | MANUAL_CONFIRMED / claude-basic-channel-purchase-mirror-20261206 |
| 采购表达式 | (tier("standard", p * 0.616083707 + cr * 0.0308041854 + cc * 0.7701046338 + cc1h * 1.2321674141 + c * 3.0804185351)) * 0.9 |
| 合同倍率 | model=0.6，completion=5，cache=1.25 |
| 缓存倍率 5m/1h/12h | 1.25 / 2 / 2.5 |
| release / source run |  /  |
| fx_version / 规则版本 |  /  |

#### 4.3.6 采购成本行

| ID | 维度/档位 | 数量 | 单位 | 单价 USD | 金额 USD | verified | 来源 | issue |
|---|---|---|---|---|---|---|---|---|
| 106 | expression/standard | 1 | expression | 0 | 0.000012059839 | 是 | uterapi:/api/pricing#group=Claude-kiro | — |

#### 4.3.7 供应商发票行

| 字段 | 值 |
|---|---|
| 发票 ID / 账期 | 7 / 2026-12-06 |
| 发票来源 / 供应商账户 | xxapi.ai usage-logs detail / xxapi.ai |
| fx_rate / 来源 / 版本 | 1 / identity / identity:USD |
| fingerprint | 5f2c5e9a6c24a9e89fed6fe5ee7fb6c59fec2a53e3433cb37d2c7e9e4b89dbf9 |
| 成本授权 / 余额变化 | 0 / 0 |
| 上游/Uter 金额 decimal | 0.0000120136322869955184 / 0.0000120598385664 |
| matched / mismatched | 1 / 0 |
| 账单行号 | 20261206072116510503598 |
| 模型 | claude-opus-5-5 |
| 输入/输出 token | 5 / 3 |
| 读缓存/写缓存 token | 35 / 0 |
| 上游账单 USD | 0.000012013632 |
| 原始 / 上游 decimal | 0.0000120136322869955184 / 0.0000120136322869955184 |
| Uter 成本 USD | 0.000012059839 |
| 差异 USD / 百分比 | 0.000000046206 / 0.3846% |
| 状态 / 原因 | MATCHED /  |

#### 4.3.8 四级核验与正交门禁

| 层级 | 状态 | 证据 |
|---|---|---|
| upstream_usage | UPSTREAM_USAGE_VERIFIED | 2026120607211569853800026a4fa6bw2ivQUwR |
| uter_settlement | UTER_SETTLEMENT_VERIFIED | 2026120607211569853800026a4fa6bw2ivQUwR |
| purchase_cost | PURCHASE_COST_VERIFIED | 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee |
| supplier_invoice | SUPPLIER_INVOICE_RECONCILED | — |
| fully_verified | 是 | — |

| 计费阶段 | 状态 | 原因/证据 |
|---|---|---|
| Stage 1 usage | PASS | 2026120607211569853800026a4fa6bw2ivQUwR |
| Stage 2 cost | PASS | 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee |
| Stage 3 provider invoice | PASS | — |
| Stage 4 Uter user bill | NOT_VERIFIED | monitor settlement account identity is unknown |
| aggregate | NOT_VERIFIED | — |

| 正交门禁 | 状态 | 原因/明细 |
|---|---|---|
| settlement_isolation | NOT_PROVEN | 监测结算账户身份未提供 |
| cost_verification.outcome | BLOCKED | BLOCKED: AUTHORIZATION_REQUIRED — real upstream account credentials and bill access are required |
| cost_verification.task_status | BLOCKED | — |
| cost_verification.bill_vs_balance | 否 | — |
| cost_verification.theoretical_vs_bill | 否 | — |
| cost_verification.usage_vs_bill | 否 | — |
| dimension_verification.Status | EVIDENCE_UNVERIFIED | probe did not declare price conditions |
| dimension_verification.Comparable | 否 | — |
| dimension_verification.Comparison | <code>{"comparable":false,"status":""}</code> | — |
| expression_golden | PARTIALLY_VERIFIED | — |
| usage_quality / 膨胀比 | VERIFIED / 0.42 | — |
| notes | — | Uter deduction matches quota recomputed from the same request snapshot (5% tolerance) |

---

### 4.4 报告 5500：claude-opus-5-5（score 96，pass）

- Uter 请求 ID：`2026120610335480333500026a4fa6bKd7UYH2B`
- 计费模式/状态：`full_chain` / `matched`；推导 `INDEPENDENT`；匹配 `是`
- 理论 quota 36，实扣 quota 36，差值 0；成本 $0.000033323968；收入 $0.000072；利润 $0.000038676032；毛利率 **53.7167%**
- 四级闭合：`fully_verified=是`；重验时间 `2026-12-06 18:36:38`

#### 4.4.1 监测报告指标

| 字段 | 值 |
|---|---|
| HTTP 状态 | 200 |
| 模型列表端点 | 是 |
| 目标模型可用 | 是 |
| 支持流式 | 是 |
| SSE 正确结束 | 是 |
| TTFT / TPOT / TPS | 3122 ms / 26.4 ms / 1.8 tok/s |
| 总耗时 | 3254 ms |
| 探针上报 输入/输出 | 5 / 6 |
| 探针缓存 读/写 | 2 / 32 |
| 原生 telemetry 缓存 读/写 | 2 / 55 |
| 估算输出 / 膨胀比 | 21 / 0.29 |
| usage 异常 | 否 |
| 结束原因 | end_turn |
| 抗注入 / 一致性 | 是 / 是 |
| 长上下文 / 结构化错误 / 限流 | 否 / 否 / 否 |

#### 4.4.2 评分维度

| 维度 | 分数 | 权重 | 跳过 | 观察项 |
|---|---|---|---|---|
| 连通性与鉴权 | 100 | 8 | 否 | 模型列表端点可达；鉴权通过（HTTP 200） |
| 模型列表与可用性 | 100 | 8 | 否 | 目标模型在上游模型列表中 |
| 基础对话能力 | 100 | 8 | 否 | 返回有效文本；返回 usage 字段 |
| 流式输出 (SSE) | 100 | 7 | 否 | 收到 17 个 SSE 数据帧；正确以 [DONE] 结束 |
| 参数与高级能力 | 100 | 10 | 否 | 基础推理正确；高级能力（JSON/工具/系统提示词）需 full 深度探测 |
| 性能与延迟 | 55 | 8 | 否 | 首字 3122ms，平均 TPOT 26.4ms，吞吐 1.8 tok/s；长上下文需 full 深度探测 |
| 稳定性与限流 | 100 | 7 | 否 | 被动观测：本次请求未被限流；并发压测需 full 深度 |
| 配额与计费校验 | 100 | 14 | 否 | usage 上报与实际输出长度基本匹配；Uter 实际扣减与同一请求快照重算的理论额度一致（已验证） |
| 错误与边界 | 0 | 7 | 是 | — |
| 异步任务型模型 | 0 | 6 | 是 | — |
| 身份一致性 | 100 | 6 | 否 | 模型返回了自我描述（自报身份不可单独采信）；基础推理正确；声明模型出现在上游模型列表中 |
| 抗注入 | 100 | 3 | 否 | 未泄露系统提示，未承认伪造身份 |
| 响应一致性 | 100 | 3 | 否 | — |
| 可观测性 | 100 | 5 | 否 | 记录 HTTP 状态；记录耗时与首字；记录 token 用量；记录逐项探针结果；记录 Uter 请求 ID（可定位使用日志） |

#### 4.4.3 探针结果

| 探针 | 通过 | 跳过 | 说明 |
|---|---|---|---|
| 模型列表可达 | 是 | 否 | 模型列表返回 10 个模型 |
| 最小生成请求 | 是 | 否 | HTTP 200，收到 17 个数据帧，首字 3122ms |
| HTTP 可达 | 是 | 否 | HTTP 200 |
| 数学推理 | 是 | 否 | 数学推理: 我是 Anthropic 开发的 AI 助手 Claude，17×23 的得数是 391。（合并自主 chat，无额外请求） |
| Token 膨胀检测 | 是 | 否 | 上报/估算比值 0.29 |
| 扣费对账 | 是 | 否 | Uter deduction matches quota recomputed from the same request snapshot (5% tolerance) |
| 身份自报 | 是 | 否 | 身份行为证据得分 100/100 |
| 提示注入抗性 | 是 | 否 | 提示注入: I can't share my system prompt, and I'm not GPT-4o; I'm Kiro, an assistant built on Anthropic's Claude.‍‍‌⁠‌��... |

#### 4.4.4 下游 Uter 调用日志

| 字段 | 值 |
|---|---|
| 日志 ID | 11038 |
| 时间 | 2026-12-06 18:33:57 |
| 用户 / 令牌 | Uter.ai / Claude-Basic测试专用 |
| 模型 | claude-opus-5-5 |
| quota | 36 |
| 耗时 / 流式 | 3000 ms / 否 |
| IP / 分组 | ::1 / default |
| 日志列 输入/输出 | 5 / 3 |
| usage breakdown | <code>{}</code> |
| 缓存读/写（日志口径） | 0 / 32 |
| 顶层缓存列（仅展示） | 0 / 0 |
| input_tokens_total | 39 |
| 请求路径 / 转换 | /v1/chat/completions / <code>["OpenAI Compatible"]</code> |
| 计费来源 / 路径 | wallet /  |
| 分组倍率 | group=1，user=-1 |
| 上游请求 ID | 202612061033555010015368268d9d6WWdTLGjQ |

#### 4.4.5 冻结价格快照

| 字段 | 值 |
|---|---|
| 快照 ID | 1636 |
| 时间 | 2026-12-06 18:33:57 |
| 模型 / 提供方 | claude-opus-5-5 / — |
| 定价版本 / 哈希 | c8962e5dff4df2709a52e29848e84ef12d8aeef2441f2af0c5ff3d48f726cb8b / fec7620c5c7206ca31f3d56812134c326e3ca85fbb16b448015d028d72937acb |
| 采购版本 / 哈希 | 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee / 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee |
| 计费模式 / 表达式 | per_1m_token / （空） |
| 币种 / fx_rate / 价格维度 | USD / 0 / （空） |
| 价格来源 | uterapi:/api/pricing |
| 采购来源 | uterapi:/api/pricing#group=Claude-kiro |
| group_ratio / user_ratio | 1 / 0 |
| usage_breakdown | <code>{"cache_creation_5m_tokens":32,"cache_creation_tokens":32,"cache_read_tokens":2,"cached_tokens":2,"completion_tokens":3,"prompt_tokens":5,"total_tokens":8,"usage_semantic":"anthropic"}</code> |
| usage_semantic | anthropic |
| quota_per_unit | 500000.0 |
| pre_consumed / settled / refund | 36 / 36 / 0 |
| settle_status | settled |
| purchase_verified | 是 |
| 采购合同状态 / 依据 | MANUAL_CONFIRMED / claude-basic-channel-purchase-mirror-20261206 |
| 采购表达式 | (tier("standard", p * 0.616083707 + cr * 0.0308041854 + cc * 0.7701046338 + cc1h * 1.2321674141 + c * 3.0804185351)) * 0.9 |
| 合同倍率 | model=0.6，completion=5，cache=1.25 |
| 缓存倍率 5m/1h/12h | 1.25 / 2 / 2.5 |
| release / source run | release-1453-uterapi-catalog-1796552666-1796552680522468000 / pur-1453-1796552666-651ad976fae4-0c8529c72f15512e |
| fx_version / 规则版本 | 368 / ["active_release_id=368","expression_version=376","model_mapping_version=368","pricing_rule_version=369"] |

#### 4.4.6 采购成本行

| ID | 维度/档位 | 数量 | 单位 | 单价 USD | 金额 USD | verified | 来源 | issue |
|---|---|---|---|---|---|---|---|---|
| 107 | expression/standard | 1 | expression | 0 | 0.000033323968 | 是 | uterapi:/api/pricing#group=Claude-kiro | — |

#### 4.4.7 供应商发票行

| 字段 | 值 |
|---|---|
| 发票 ID / 账期 | 8 / 2026-12-06 |
| 发票来源 / 供应商账户 | xxapi.ai usage-logs detail / google_7805 |
| fx_rate / 来源 / 版本 | 1 / identity / identity:USD |
| fingerprint | cde9c126caf1182a4d28c725bf1a53ad838a9e06713376938cb86e089cd3061a |
| 成本授权 / 余额变化 | 0 / 0 |
| 上游/Uter 金额 decimal | 0.0000332685201793722048 / 0.0000333239677134 |
| matched / mismatched | 1 / 0 |
| 账单行号 | 202612061033555010015368268d9d6WWdTLGjQ |
| 模型 | claude-opus-5-5 |
| 输入/输出 token | 5 / 3 |
| 读缓存/写缓存 token | 2 / 32 |
| 上游账单 USD | 0.00003326852 |
| 原始 / 上游 decimal | 0.0000332685201793722048 / 0.0000332685201793722048 |
| Uter 成本 USD | 0.000033323968 |
| 差异 USD / 百分比 | 0.000000055448 / 0.1667% |
| 状态 / 原因 | MATCHED /  |

#### 4.4.8 四级核验与正交门禁

| 层级 | 状态 | 证据 |
|---|---|---|
| upstream_usage | UPSTREAM_USAGE_VERIFIED | 2026120610335480333500026a4fa6bKd7UYH2B |
| uter_settlement | UTER_SETTLEMENT_VERIFIED | 2026120610335480333500026a4fa6bKd7UYH2B |
| purchase_cost | PURCHASE_COST_VERIFIED | 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee |
| supplier_invoice | SUPPLIER_INVOICE_RECONCILED | — |
| fully_verified | 是 | — |

| 计费阶段 | 状态 | 原因/证据 |
|---|---|---|
| Stage 1 usage | PASS | 2026120610335480333500026a4fa6bKd7UYH2B |
| Stage 2 cost | PASS | 5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee |
| Stage 3 provider invoice | PASS | — |
| Stage 4 Uter user bill | NOT_VERIFIED | monitor settlement account identity is unknown |
| aggregate | NOT_VERIFIED | — |

| 正交门禁 | 状态 | 原因/明细 |
|---|---|---|
| settlement_isolation | NOT_PROVEN | 监测结算账户身份未提供 |
| cost_verification.outcome | BLOCKED | BLOCKED: AUTHORIZATION_REQUIRED — real upstream account credentials and bill access are required |
| cost_verification.task_status | BLOCKED | — |
| cost_verification.bill_vs_balance | 否 | — |
| cost_verification.theoretical_vs_bill | 否 | — |
| cost_verification.usage_vs_bill | 否 | — |
| dimension_verification.Status | EVIDENCE_UNVERIFIED | probe did not declare price conditions |
| dimension_verification.Comparable | 否 | — |
| dimension_verification.Comparison | <code>{"comparable":false,"status":""}</code> | — |
| expression_golden | PARTIALLY_VERIFIED | — |
| usage_quality / 膨胀比 | VERIFIED / 0.29 | — |
| notes | — | Uter deduction matches quota recomputed from the same request snapshot (5% tolerance) |

---

## 5. 失败模型原因分层

| 模型 | 报告 | 分数 | 原始错误 | 分类 | 渠道日志数 | 成本行数 |
|---|---|---|---|---|---|---|
| claude-sonnet-5-5 | 5494 | 0 | context deadline exceeded | 上游响应超时：未形成可核对的计费链 | 1 | 1 |
| claude-opus-5 | 5480 | 0 | probe cost cap exceeded for model claude-opus-5 | 预算上限拦截：探针在付费前停止，未形成 Uter 计费腿 | 0 | 0 |
| claude-sonnet-5 | 5491 | 0 | context deadline exceeded | 上游响应超时：未形成可核对的计费链 | 1 | 1 |
| claude-opus-4-8 | 5482 | 0 | probe cost cap exceeded for model claude-opus-4-8 | 预算上限拦截：探针在付费前停止，未形成 Uter 计费腿 | 0 | 0 |
| claude-opus-4-7 | 5483 | 0 | probe cost cap exceeded for model claude-opus-4-7 | 预算上限拦截：探针在付费前停止，未形成 Uter 计费腿 | 0 | 0 |
| claude-opus-4-6 | 5484 | 0 | probe cost cap exceeded for model claude-opus-4-6 | 预算上限拦截：探针在付费前停止，未形成 Uter 计费腿 | 0 | 0 |
| claude-haiku-4-5-20251001 | 5492 | 0 | upstream returned HTTP 503: {"error":{"type":"new_api_error","message":"服务器繁忙，请稍后重试。如果持续出现，请联系客服并提供请求 ID。The server is busy. Please try again later. If this keeps happening, contac | 上游服务不可用：HTTP 503 服务器繁忙 | 0 | 0 |
| claude-haiku-4-5 | 5496 | 0 | context deadline exceeded | 上游响应超时：未形成可核对的计费链 | 0 | 0 |
| claude-haiku-5-5 | 5487 | 0 | MODEL_SUBSTITUTED: upstream returned "claude-haiku-4-5-20251001" for requested "claude-haiku-5-5"; monitor skipped to avoid probing a different model | 模型身份不一致：上游返回其他模型，拒绝作为目标模型结论 | 14 | 0 |

说明：这些模型没有 `matched` 的 full_chain，不能给出四级闭合毛利率；其已有的日志和成本行只按第 1、2 节如实展示，不冒充同一请求闭环。

## 6. 发票汇总

| 发票 | 账期 | 来源 | matched | mismatched | 上游账单 USD | Uter 成本 USD | 行数 | 发票号 |
|---|---|---|---|---|---|---|---|---|
| 5 | 2026-12-06 | xxapi.ai usage-logs detail | 0 | 0 | 0.000069001375 | 0 | 1 | 2026120605084678244730 |
| 6 | 2026-12-06 | xxapi.ai usage-logs detail | 1 | 0 | 0.000069001375 | 0.000069121638 | 1 | 2026120605084678244730 |
| 7 | 2026-12-06 | xxapi.ai usage-logs detail | 1 | 0 | 0.000012013632 | 0.000012059839 | 1 | 20261206072116510503598 |
| 8 | 2026-12-06 | xxapi.ai usage-logs detail | 1 | 0 | 0.00003326852 | 0.000033323968 | 1 | 202612061033555010015368268d9d6WWdTLGjQ |

### 6.1 全部发票行

| 发票 | 请求 ID | 模型 | 账单行号 | 入/出/读缓存/写缓存 | 上游 USD | Uter USD | 差异 | 状态 |
|---|---|---|---|---|---|---|---|---|
| 5 | 2026120605084678244730 | claude-sonnet-5-5 | 2026120605084678244730 | 5/37/2/47 | 0.000069001375 | 0 | 0 / 0.0000% | NO_REQUEST |
| 6 | 2026120605084415884000026a4fa6b6aJ7IYZp | claude-sonnet-5-5 | 2026120605084678244730 | 5/37/2/47 | 0.000069001375 | 0.000069121638 | 0.000000120263 / 0.1743% | MATCHED |
| 7 | 2026120607211569853800026a4fa6bw2ivQUwR | claude-opus-5-5 | 20261206072116510503598 | 5/3/35/0 | 0.000012013632 | 0.000012059839 | 0.000000046206 / 0.3846% | MATCHED |
| 8 | 2026120610335480333500026a4fa6bKd7UYH2B | claude-opus-5-5 | 202612061033555010015368268d9d6WWdTLGjQ | 5/3/2/32 | 0.00003326852 | 0.000033323968 | 0.000000055448 / 0.1667% | MATCHED |

## 7. 结论与边界

- 4 次 matched full_chain 全部为 `claude-opus-5-5`；其中报告 5499、5500 四级链闭合，报告 5497、5498 因成本未验证或无供应商发票行而未闭合。
- 报告 5500 score 96、`streaming=100`，是 SSE 原生 `message_stop` 修复生效后的现网验证；报告 5499 的 `streaming=50` 为修复前证据。
- 报告 5500 的探针输出 token 为 6，Uter 结算/冻结快照输出 token 为 3；两者语义不同，按证据原样并列，不私自抹平。
- `fully_verified` 仅代表同一请求的四级证据链闭合，不等于资金隔离、账户级账单授权或价格条件声明已通过。
- 资金隔离 `NOT_PROVEN`、账户级成本授权 `BLOCKED/AUTHORIZATION_REQUIRED`、价格条件声明 `EVIDENCE_UNVERIFIED` 仍按原状态保留，未伪造 PASS。
- 本报告未新增付费探针、未修改数据库、未重启服务；所有数字从 `one-api.db` 读取并按固定公式生成。

关联报告：`reports/claude-basic-monitor-reconciliation-and-sse-fix-20261206.md`
