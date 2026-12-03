# xxapi.ai 上游模型替换实测报告

## 结论

**xxapi.ai 确实存在系统性的模型替换行为**：79 次直连调用中，15 个模型返回了与请求不同的模型 ID，另有 1 个模型返回 503。

Uter 网关侧没有调错：监测任务的网关腿用 pin token 锁定到被测渠道，请求体里发出的模型名就是监测里选中的模型名（网关日志 `response_model.upstream_model` 已证实）。返回模型 ID 不一致发生在上游。

## 方法

- 时间：2026-12-02
- 覆盖 xxapi.ai 的 7 个渠道、79 个模型：Claude-Basic(1391)、Claude-Pro(1393)、Claude-Max(1397)、Claude-Ultra(1398)、GPT-Pro(1399)、GPT-Max(1400)、GPT-Ultra(1401)
- 调用方式：**用渠道自身的 key 直连** `https://xxapi.ai/v1/chat/completions`，完全绕过 Uter 网关
- 请求：`1+1=`，`max_tokens=16`，`temperature=0`
- 对比 `requested_model` 与响应体 `model`
- 凭据只从数据库读取到内存，未写入任何输出文件

## 结果汇总

| 渠道 | ID | 模型数 | 一致 | 被替换 | 错误 |
|---|---|---:|---:|---:|---:|
| Claude-Basic | 1391 | 12 | 9 | 2 | 1 (503) |
| Claude-Pro | 1393 | 11 | 9 | 2 | 0 |
| Claude-Max | 1397 | 13 | 12 | 1 | 0 |
| Claude-Ultra | 1398 | 13 | 12 | 1 | 0 |
| GPT-Pro | 1399 | 10 | 7 | 3 | 0 |
| GPT-Max | 1400 | 10 | 7 | 3 | 0 |
| GPT-Ultra | 1401 | 10 | 7 | 3 | 0 |
| **合计** | | **79** | **63** | **15** | **1** |

## 替换规律

### Claude 系列

| 请求模型 | 实际返回 | 涉及渠道 | 性质 |
|---|---|---|---|
| `claude-haiku-4-5` | `claude-haiku-4-5-20251001` | 全部 4 个 Claude 渠道 | 版本别名展开，模型相同 |
| `claude-haiku-5-5` | `claude-haiku-4-5-20251001` | Claude-Basic、Claude-Pro | **跨版本降级**，5.5 变成 4.5 |

### GPT 系列

| 请求模型 | 实际返回 | 涉及渠道 | 性质 |
|---|---|---|---|
| `gpt-6.1-terra` | `gpt-6.1-sol` | 全部 3 个 GPT 渠道 | 跨型号替换 |
| `gpt-6-luna` | `gpt-6-sol` | 全部 3 个 GPT 渠道 | 跨型号替换 |
| `gpt-5.6-luna` | `gpt-5.6-sol` | 全部 3 个 GPT 渠道 | 跨型号替换 |

GPT 系列替换在三个分组中完全一致，说明是上游通道侧的固定映射，不是单个子渠道的偶发行为。

## 影响

1. **计费错配**：`gpt-6-luna`、`gpt-5.6-luna` 实际跑的是 `gpt-6-sol`、`gpt-5.6-sol`。这解释了此前审计中「GPT-Pro / Max / Ultra 里的 luna 价格都是错的」——Uter 按 luna 的规则计费，但上游交付的是 sol 模型。
2. **监测误判**：监测报告里 `returned_model` 与 `requested_model` 不一致，容易被误读为 Uter 选错渠道或模型；实际是上游替换。
3. **Claude 降级**：Claude-Basic / Claude-Pro 的 `claude-haiku-5-5` 实际交付 4.5 版本，用户按 5.5 的价格付费却拿到 4.5 的能力。
4. **偶发错误**：`claude-opus-4-5` 在 Claude-Basic 上返回 503「服务器繁忙」，属上游容量问题，非映射错误。

## 证据文件

- `XXAPI-MODEL-SUBSTITUTION.json`：逐次调用的完整账本（含 channel_id、请求模型、返回模型、状态、耗时）
- `verify-model-substitution.mjs`：可复现脚本
- `verify-model-substitution.log`：执行日志

## 待用户决策

这些是上游交付与模型名不符的问题，修正方向涉及真实商业口径，需明确授权后才能改：

1. 是否在监测报告里增加「上游返回模型不一致」的显式告警维度；
2. 是否把被替换模型的售价改按实际交付模型（sol / 4.5）计算；
3. 是否把这些模型从渠道可售列表中移除，或向上游确认别名映射后修正渠道 `model_mapping`。
