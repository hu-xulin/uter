# 优特-Claude 价格体系与六价计算独立规范

- 状态：本文件是优特-Claude唯一价格口径真源；与优特-Router、优特-GPT、优特-Claude、优特-API、优特-Bailian 中除本渠道外的任何渠道完全隔离，禁止引用、复用或互套其公式、数据、凭据、测试夹具与验收结论。
- 渠道身份：优特-Claude（类型 `1003`，provider `uterclaude`）。
- 上游快照：`GET https://xxapi.ai/api/pricing`；抓取时间 `2026-12-11 23:57:11 CST`；文件 19072 字节，SHA256 `9f4d437d19f0445ce6d6780998d36bcac2b208e7cc8e7ab28a6c4a1cf9bd4f6a`；`pricing_version=a42d372ccf0b5dd13ecf71203521f9d2`；`success=true`。
- 参数真源：`A` 来自 `operation_setting.USDExchangeRate`；`c` 来自本渠道系统设置中独立配置的充值成本率；零、负、NaN、Inf 一律 fail-closed，禁止硬编码。
- 禁止事项：`pricing_version` 不能单独判定无变化；禁止用最小 `group_ratio` 代替上游分组；禁止用 `model_ratio`/`completion_ratio` 生成表达式价格；禁止把其他渠道的模型、分组、公式或截图证据并入本渠道验收。

## 1. 六价唯一口径

| 标准术语 | 唯一来源 / 公式 | 单位 / 用途 |
|---|---|---|
| 官网原价 | 从大模型官网直接获取的官方价 | 真实美元 / 1M token，仅展示与溯源；本快照无该字段时标“不可用”，不得回填 |
| 面值原价 | 上游面值，即 `billing_expr` 首档系数原值 `b` | 额度美元面值 / 1M token |
| 优特原价 | 恒等于面值原价 `b` | 展示与比较基准 |
| 渠道售价 | `b × group_ratio ÷ A`，不含充值成本率 | 真实美元 / 1M token，定价规则输入 |
| 优特进价 | `渠道售价 × c`，成本率全链路仅出现一次 | 真实美元 / 1M token，采购成本记录 |
| 优特售价 | 基于本渠道定价规则计算 | 真实美元 / 1M token，relay 扣款唯一价格 |

严格链路：

```text
官网原价   = 官网直接价；不可用时标“不可用”
面值原价   = b
优特原价   = b
渠道售价   = b × group_ratio ÷ A
优特进价   = 渠道售价 × c
优特售价   = 本渠道定价规则产物
```

## 2. 本渠道范围

- 分组（5）：`Claude-kiro`、`Claude-max`、`Claude-企业`、`Claude-福利`、`Claude-稳定`。
- 模型（13）：`claude-opus-4-8`、`claude-opus-5`、`claude-opus-5-5`、`claude-opus-4-6`、`claude-opus-4-7`、`claude-sonnet-5`、`claude-sonnet-5-5`、`claude-haiku-4-5`、`claude-haiku-4-5-20251001`、`claude-haiku-5-5`、`claude-fable-5`、`claude-fable-5-1`、`claude-fable-5-2`。
- 形态：单档 token 12 个；长度多档 1 个（`claude-haiku-5-5`）。出现 Codex/Gemini/DeepSeek/图片模型即越界 fail-closed。


## 3. 本渠道金标准取值

```text
claude-opus-4-8 / Claude-企业 r=5：面值 5 → 渠道售价 3.73692077727952 → 优特进价 3.85052316890882
claude-opus-5-5 / Claude-企业 r=5：面值 4 → 渠道售价 2.98953662182362 → 优特进价 3.08041853512706
claude-haiku-5-5 / Claude-kiro r=0.9 短档：面值 0.1 → 渠道售价 0.01345291479821 → 优特进价 0.01386188340807
claude-opus-4-6 / 实际渠道折扣≈0.13454，折扣加点 0.07：优特折扣应为 0.20，不得用 group_ratio 0.9 算出 0.15
```


## 4. 核验契约

1. `provider` 必须等于 `uterclaude`；出现其他 provider 即 `MODEL_OUTSIDE_CHANNEL_SCOPE`，fail-closed。
2. ②面值原价、③优特原价、④渠道售价必须逐维存在；③逐维等于②；②等于 `billing_expr` 首档系数。
3. ④逐维等于 `② × group_ratio ÷ A`；⑤逐维等于 `④ × c`；成本率不得在④重复出现。
4. ⑥优特售价契约必须存在且可解析，不因 `needs_review` 清空；计费只消费该契约。
5. 多密钥场景必须逐密钥比对规范化文档指纹与 `group_ratio`；任一不一致整批 `BLOCKED`。
6. 浏览器、截图证据必须来自真实登录态与同批快照；缺证据只能标 `EXTERNAL_EVIDENCE_REQUIRED`，不得判通过。
7. 版本、模型数、分组数、文档指纹、`A`、`c` 任一漂移，`source_drift_detected=true`，整批作废重跑。

## 5. 与其他渠道的隔离红线

- 本文件只约束 优特-Claude。优特-Router 的 Dreamrouter 公式、折扣文案、自洽校验器不得进入本渠道。
- 优特-Bailian 的官方价目录、AccessKey 凭据和计费形态不得进入本渠道。
- 优特-Claude、优特-GPT、优特-API 虽同为 xxapi.ai 上游，但模型范围、分组范围、provider 身份、凭据组、价格行和验收结论各自独立；禁止共用实现入口或互相借用测试夹具。
- 本渠道任何公式修正都必须同步更新本文件、本渠道回归测试和本渠道浏览器复核证据；不得通过修改其他渠道文档或测试制造通过。
