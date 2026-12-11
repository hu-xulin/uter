# xxapi.ai 价格体系分析、分类与旗舰模型举例计算（完全镜像基础）

- 日期：2026-12-11
- 性质：基于官网实时数据的只读分析；本轮不改业务代码、不写库、不提交。
- 数据来源：官网 `https://xxapi.ai/api/pricing`（GET，**无需登录**），抓取时间 `2026-12-11 23:57:11 CST`。
- 数据指纹：文件 19072 字节，SHA256 `9f4d437d19f0445ce6d6780998d36bcac2b208e7cc8e7ab28a6c4a1cf9bd4f6a`。
- 冻结口径：`pricing_version=a42d372ccf0b5dd13ecf71203521f9d2`、`success=true`、**41 个模型**、13 个分组。
- 参考规范：`UTER-ROUTER-DREAMROUTER-FULL-MIRROR-SPEC.md`（仅适用优特-Router 1002）。
- 定位：为「完全镜像 xxapi.ai」建立可复用的价格体系认知与样例计算基础，不是可执行镜像实现，也不是验收结论。

---

## 0. 一句话结论与最重要边界

**xxapi.ai 与优特-Router（Dreamrouter）是两套完全不同的价格体系，禁止互相套用公式。**

- 优特-Router 镜像的是 **Dreamrouter**，价格是**真实美元**，`group_ratio` 是**折扣倍率**（0.55/0.6/0.9/1，≤1）；六价术语只适用它。
- xxapi.ai 面向 **Uter-API 系渠道**（type 64 / base URL 指向 xxapi.ai），价格是**额度美元面值**（¥1=$1 面值），`group_ratio` 是**成交倍率**（0.4–7，既有折扣也有加价），必须再 `×充值成本率 ÷USD汇率` 才是真实美元成本。
- 因此：**优特-Router 的六价公式、折扣文案 `(r-1)×100%`、"不除汇率" 等规则，一条都不能搬到 xxapi.ai。** 本文件的四层命名是为 xxapi.ai 单独建立的，与六价无映射关系。

用户诉求中的「参考优特-Router 规范」指的是参考它的**分析严谨度与结构**（冻结真源、全字段、互斥分类、逐维精确计算、金标准断言、禁止事项），而不是复用它的价格公式。

---

## 1. 数据来源与冻结

| 项 | 值 |
|---|---|
| 入口 | `GET https://xxapi.ai/api/pricing` |
| 登录态 | 不需要（匿名可取全量） |
| 抓取时间 | 2026-12-11 23:57:11 CST |
| 字节数 / SHA256 | 19072 / `9f4d437d19f0445ce6d6780998d36bcac2b208e7cc8e7ab28a6c4a1cf9bd4f6a` |
| `pricing_version` | `a42d372ccf0b5dd13ecf71203521f9d2` |
| 模型数 / 分组数 | 41 / 13 |

### 1.1 关键发现：`pricing_version` 不足以做唯一变更判定源

本地历史快照 `service/testdata/xxapi-pricing-snapshot-20261125.json`（2026-11-25）的 `pricing_version` **同样是 `a42d372...`**，但内容已完全不同：

| 维度 | 2026-11-25 快照 | 2026-12-11 官网 |
|---|---|---|
| 模型数 | 49 | 41 |
| 分组 | 含 `Grok-heavy` / `Grok-标准` | 两组消失；新增 `Claude-企业`(5) |
| `gemini-4-argon` 表达式 | `p*2 + cr*0.1 + c*10` | `p*4 + cr*0.2 + c*20`（全面上调） |
| `claude-opus-4-7` | 不在名单 | 新增 |

**结论**：完全镜像的变更检测必须用「规范化全文档指纹」，不能信 `pricing_version` 快路径（与历史设计文档结论一致，本次实测独立复证）。

---

## 2. xxapi.ai 唯一标准术语（四层，禁止与六价混用）

| 层 | 标准术语 | 唯一来源 / 公式 | 单位 | 是否我方定价 |
|---|---|---|---|---|
| L1 | **目录面值价** | `billing_expr` 首档系数原值（上游面值） | 额度美元面值 / 1M token（或 /次） | 否 |
| L2 | **分组成交价** | L1 × `group_ratio[分组]` | 额度美元面值 / 1M token | 否 |
| L3 | **落地成本** | L2 × 充值成本率 ÷ USD汇率 | **真实美元** / 1M token | 否（换算出上游） |
| L4 | **对外售价** | Uter 按渠道定价规则生成 | 真实美元 / 1M token | 是 |

补充约束：

1. **L1 不是"官网原价"**。它是 xxapi 上游快照的表达式系数，不是大模型官网价；禁止用六价术语称呼，禁止进入任何角标分母或审核门禁（官网原价仅展示的优特-Router 规则不适用于此）。
2. **L2 是额度美元面值，不是真实美元**。倍率 0.4–7 有的人为加价（如 Gemini-标准 4×、image 4K 7×），有的是折扣（如 Claude-kiro 0.9×、Codex Pro 0.4×）；本体系**没有"折扣展示=(r-1)×100%"这种文案口径**。
3. **L3 才落到真实美元**，是采购成本与对账基准。换算因子 `f = 充值成本率 ÷ 汇率`，真源：充值成本率取系统设置→渠道管理→优特-API（代码默认 `1.0304`），汇率取 `operation_setting.USDExchangeRate`（**运行时读取，禁止硬编码**）。
4. **L4 与 L2 是两个字段**，不得互相替代。xxapi 的账单/发票金额是 L2 口径（额度美元），与 Uter `billing_cost_breakdowns.amount_usd`（真实美元）比较前必须先做 L2→L3 归一。
5. 换算因子示例（仅演示，真源运行时读取）：`f = 1.0304 ÷ 6.68 = 0.1542514970059880239520958084...`。

---

## 3. 全字段审计

### 3.1 顶层字段（9 个）

`auto_groups`（当前为空数组）、`data`、`group_display`、`group_ratio`、`pricing_version`、`success`、`supported_endpoint`、`usable_group`、`vendors`。

- `vendors`：4 个（Google=1 / Anthropic=-1002 / DeepSeek=-1005 / OpenAI=-1012）。
- `supported_endpoint`：4 类路径模板 —— `anthropic:/v1/messages`、`openai:/v1/chat/completions`、`gemini:/v1beta/models/{model}:generateContent`、`image-generation:/v1/images/generations`。
- `group_display`：每个分组含展示名 `name`、可选 `summary`、`tool`、`recommended`。
- `usable_group`：13 个分组的自映射（分组名→同名）。
- `auto_groups` 为空 —— 说明 **UterRoute 的 `auto_groups ∩ enable_groups` 分组规则不适用于 xxapi**（历史设计文档已指出），xxapi 直接查 `group_ratio[分组]` 并要求多密钥一致。

### 3.2 行级字段（13 个，含出现次数）

| 字段 | 覆盖 | 语义 |
|---|---|---|
| `model_name` | 41/41 | 模型名（唯一身份） |
| `quota_type` | 41/41 | 0 按量 / 1 按次（仅 `gpt-image-2.5`=1） |
| `model_ratio` | 41/41 | 占位/审计（全部 37.5），**不是价格来源** |
| `model_price` | 41/41 | 绝对价兜底（仅 `gpt-image-2.5`=0.02） |
| `owner_by` | 41/41 | 归属（当前全空） |
| `completion_ratio` | 41/41 | 遗留倍率（1/2/4/5/6/60），表达式模式下**不参与计费** |
| `enable_groups` | 41/41 | 该模型可用分组 |
| `supported_endpoint_types` | 41/41 | 端点类型数组 |
| `billing_mode` | 41/41 | 当前全部 `tiered_expr` |
| `billing_expr` | 41/41 | **唯一价格来源**，原文保真 |
| `vendor_id` | 39/41 | 厂商 id（2 个替换声明模型缺失） |
| `description` | 2/41 | 替换声明（`gpt-6-luna`→gpt-6-sol、`gpt-5.6-luna`→gpt-5.6-sol） |
| `pricing_version` | 1/41 | 行级版本（仅 1 行带） |

**完全镜像落库要求**：顶层 9 字段 + 行级 13 字段（含 `owner_by`、缺失字段的显式零值）全部无损落库；原文保真；指纹由规范化全文档计算。

---

## 4. 分组倍率体系（13 组）

| 分组 | 倍率 | 语义 | group_display 展示名 |
|---|---:|---|---|
| Grok-heavy / Grok-标准 | — | 已消失 | — |
| Codex Pro | 0.4 | 折扣 | Codex · 标准（稳定） |
| Codex-高级 | 0.6 | 折扣 | — |
| DeepSeek 官方 | 0.65 | 折扣 | — |
| Claude-kiro | 0.9 | 折扣 | Claude Code · 经济（不稳定） |
| Codex-企业稳定-专线毫秒响应 | 0.9 | 折扣 | — |
| Banana 图片 | 1 | 平价 | 生图 · Nano Banana 4K |
| image 图像 | 1 | 平价 | — |
| Claude-福利 | 1.6 | 加价 | Claude Code · 福利（无 Fable 模型） |
| Claude-max | 2.5 | 加价 | Claude Code · 标准（稳定，recommended） |
| Claude-稳定 | 3.5 | 加价 | Claude Code · 高级（稳定快速） |
| Gemini-标准 | 4 | 加价 | — |
| **Claude-企业**（新增） | **5** | 加价 | Claude Code · 企业 |
| image 4K 图像 | 7 | 加价 | — |

> 倍率范围 0.4–7，跨越折扣与加价两侧；这与优特-Router 0.55–1 的纯折扣体系不可同日而语。

---

## 5. 计费表达式体系（`pkg/billingexpr`）

### 5.1 变量全集（官网当前实际用到 7 个）

输入侧：`p` 输入（计价用，自动扣除子类别）、`len` 上下文总长（仅条件判断，不被扣除）、`cr` 缓存读、`cc` 缓存写（Claude 5 分钟 / 通用）、`cc1h` 缓存写 1 小时、`ai` 音频输入、`image_count` 图片张数。
输出侧：`c` 输出（计价用，自动扣除子类别）。

覆盖统计：`p/c/cr` 各 41、`cc` 34、`cc1h` 14、`image_count` 11、`ai` 1。条件变量：`len` 11、`weekday/hour` 各 2。
解析器还支持 `cc12h`/`img`/`img_cr`/`img_o`/`ao`/`rt`，但**当前官网快照未使用** —— 完全镜像的解析器要支持全集，落库按快照实际维度。

### 5.2 核心语义（来自 `pkg/billingexpr/expr.md` 权威规则）

1. **表达式即唯一合同**：一个表达式字符串完整定义计费，无外部 ratio 表、无隐式倍率。
2. **变量 opt-in + 自动扣除**：表达式用了某子类别变量（如 `cr`），对应 token 就从 `p` 扣除单独计价；没用则留在 `p` 里按基础价。`len` 不受扣除影响，**分档条件必须用 `len` 而非 `p`**。
3. **价格即真实价格**：`p*2.5` 表示 $2.50/1M（此处的美元按上游面值口径，L1）。
4. **算子**：`tier(name,expr)` 分档、`fixed(x)` 按次/按张、`*` 乘子（峰谷、image_count）。
5. 未在表达式引用的长效缓存写（`cc1h`/`cc12h`）按短效写入的固定倍数折算，不是免费。

---

## 6. 41 个模型互斥分类

| 类别 | 数量 | 模型 |
|---|---:|---|
| 单档 token 表达式 | 16 | `claude-opus-4-8`、`claude-opus-5`、`claude-opus-4-6`、`claude-opus-4-7`、`claude-opus-5-5`、`claude-sonnet-5`、`claude-sonnet-5-5`、`claude-haiku-4-5`、`claude-haiku-4-5-20251001`、`claude-fable-5`、`claude-fable-5-1`、`claude-fable-5-2`、`gemini-4-carbon`、`gemini-4-argon`、`gemini-4-neon`、`gemini-4-hydrogen` |
| 上下文长度多档（`len`） | 11 | `gpt-6-astra`、`gpt-6-sol`、`gpt-6-luna`、`gpt-6.1-terra`、`gpt-6.1-sol`、`gpt-6.2-astra`、`gpt-6.2-sol`、`gpt-5.6-sol`、`gpt-5.6-luna`、`gpt-5.6-terra`、`claude-haiku-5-5` |
| 按次/按张 `fixed×image_count` | 11 | `gpt-image-2`、`gpt-image-2-2k`、`gpt-image-2-4k`、`gpt-image-2.5`、`gpt-image-2.5-flare`、`gpt-image-2.5-sunburst`、`gpt-image-2.6-flare`、`gpt-image-2.6-sunburst`、`gemini-3-pro-image-preview`、`gemini-3.1-flash-image-preview`、`gemini-nano-banana-2.1` |
| 峰谷时段（`weekday/hour`×2） | 2 | `deepseek-v4-pro`、`deepseek-flash` |
| 音频维度（`ai`） | 1 | `gemini-3.8-flash` |

**多模型替换声明**（横切属性）：`gpt-6-luna`→`gpt-6-sol`、`gpt-5.6-luna`→`gpt-5.6-sol`，存 `description` 仅用于展示过滤，不参与价格生成。

> 分类交叉规则：`gemini-3.8-flash` 同时是单档 tier 和音频维度模型；`claude-haiku-5-5` 同时是长度多档和多分组模型。主类互斥，横切属性另计。

---

## 7. 旗舰大模型举例计算

统一换算因子 `f = 1.0304 ÷ 6.68 = 0.154251497005988...`（演示值，真源运行时读取）。
三层含义：L1 目录面值价（额度美元面值/1M）、L2 分组成交价（额度美元面值/1M）、L3 落地成本（真实美元/1M）。
公式：`L2 = L1 × r`；`L3 = L2 × f`。下表成本保留 14 位小数以便复算。

### 7.1 Claude 旗舰 `claude-opus-4-8`（单档 token）

表达式：`tier("standard", p*5 + cr*0.5 + cc*6.25 + cc1h*10 + c*25)`。
分组 `Claude-企业` r=5（加价）与 `Claude-稳定` r=3.5 对照：

| 维度 | L1 面值 | L2 成交(企业 5×) | L3 成本(企业) | L2 成交(稳定 3.5×) | L3 成本(稳定) |
|---|---:|---:|---:|---:|---:|
| 输入 | 5 | 25 | 3.85628742514970 | 17.5 | 2.69940119760479 |
| 输出 | 25 | 125 | 19.2814371257485 | 87.5 | 13.4970059880239 |
| 缓存读 | 0.5 | 2.5 | 0.38562874251497 | 1.75 | 0.26994011976047 |
| 缓存写 5 分钟 | 6.25 | 31.25 | 4.82035928143712 | 21.875 | 3.37425149700598 |
| 缓存写 1 小时 | 10 | 50 | 7.71257485029940 | 35 | 5.39880239520958 |

同族 `claude-opus-5-5`（`p*4 + cr*0.2 + cc*5 + cc1h*8 + c*20`）在 `Claude-企业` 5×：输入 L1 4 → L2 20 → L3 3.08502994011976；输出 L1 20 → L2 100 → L3 15.4251497005988。

### 7.2 最便宜大模型 `claude-haiku-5-5`（长度多档）

表达式：`len<=100000 ? tier("0_100k", p*0.1 + cr*0.01 + cc*0.125 + cc1h*0.2 + c*0.5) : tier("100k_plus", p*0.5 + cr*0.05 + cc*0.625 + cc1h*1 + c*2.5)`。
分组 `Claude-kiro` r=0.9（折扣）。短档逐维：

| 维度 | L1 面值 | L2 成交 | L3 成本 |
|---|---:|---:|---:|
| 输入 | 0.1 | 0.09 | 0.01388263473053 |
| 输出 | 0.5 | 0.45 | 0.06941317365269 |
| 缓存读 | 0.01 | 0.009 | 0.00138826347305 |
| 缓存写 5 分钟 | 0.125 | 0.1125 | 0.01735329341317 |
| 缓存写 1 小时 | 0.2 | 0.18 | 0.02776526946107 |

长档系数翻倍（0.5/2.5/0.05/0.625/1），r 不变；`len` 为完整输入长度，缓存命中不误判档位。

### 7.3 GPT 旗舰 `gpt-6-astra`（上下文长度多档）

表达式：`len<=272000 ? tier("0_272k", p*10 + cr*1 + cc*12.5 + c*50) : tier("272k_plus", p*20 + cr*2 + cc*25 + c*75)`。
分组 `Codex Pro` r=0.4（折扣）：

| 档位 / 维度 | L1 面值 | L2 成交 | L3 成本 |
|---|---:|---:|---:|
| 短档 输入 | 10 | 4 | 0.61700598802395 |
| 短档 输出 | 50 | 20 | 3.08502994011976 |
| 短档 缓存读 | 1 | 0.4 | 0.06170059880239 |
| 短档 缓存写 | 12.5 | 5 | 0.77125748502994 |
| 长档 输入 | 20 | 8 | 1.23401197604790 |
| 长档 输出 | 75 | 30 | 4.62754491017964 |

### 7.4 Gemini 旗舰 `gemini-4-argon`（单档）

官网当前系数已上调为 `tier("standard", p*4 + cr*0.2 + c*20)`，分组 `Gemini-标准` r=4（加价）：
输入 L1 4 → L2 16 → L3 2.46802395209580；输出 L1 20 → L2 80 → L3 12.3401197604790；缓存读 L1 0.2 → L2 0.8 → L3 0.12340119760479。

### 7.5 峰谷时段 `deepseek-v4-pro`

基础 `tier("base", p*4.5 + cr*0.15 + c*13.5)`，工作日（Asia/Shanghai）9–12 或 14–18 点 ×2，否则 ×1；分组 `DeepSeek 官方` r=0.65（折扣）。

| 场景 | 输入 L1→L2→L3 | 输出 L1→L2→L3 | 缓存读 L1→L2→L3 |
|---|---|---|---|
| 平峰 ×1 | 4.5→2.925→0.45118562874251 | 13.5→8.775→1.35355688622754 | 0.15→0.0975→0.01503952095808 |
| 高峰 ×2 | 9→5.85→0.90237125748502 | 27→17.55→2.70711377245508 | 0.3→0.195→0.03007904191616 |

时段乘子只影响运行时生效价，不改变 L1。

### 7.6 音频维度 `gemini-3.8-flash`

`tier("standard", p*0.75 + cr*0.075 + ai*0.75 + c*3.75)`，分组 `Gemini-标准` r=4：
文本输入 L1 0.75→L2 3→L3 0.46275449101796；音频输入 `ai` 同价；缓存读 0.075→0.3→0.04627544910179；输出 3.75→15→2.31377245508982。
`ai` 用了变量则从 `p` 扣除单独计价；未单独引用音频的模型，音频 token 留在 `p` 按基础价。

### 7.7 按张绝对价图像模型

`fixed(x) × image_count`，语义是 **额度美元/张**，不是 /1M token。

| 模型 | 分组 (r) | 面值/张 | 成交/张(L2) | 成本/张(L3) | 备注 |
|---|---|---:|---:|---:|---|
| `gpt-image-2.5` | image 图像 (1) | 0.05 | 0.05 | 0.00771257485030 | quota_type=1，model_price=0.02 |
| `gpt-image-2.6-flare` | image 图像 (1) | 0.05 | 0.05 | 0.00771257485030 | quota_type=0 |
| `gemini-3-pro-image-preview` | Banana 图片 (1) | 0.2 | 0.2 | 0.03085029940120 | 4K 出图 |

---

## 8. 金标准断言（冻结批次不得漂移）

```text
freeze: pricing_version=a42d372..., models=41, groups=13, success=true
f = 1.0304/6.68
claude-opus-4-8 / Claude-企业 r=5 : 输入 L1 5→L2 25→L3 3.85628742514970；输出 25→125→19.2814371257485
claude-opus-5-5 / Claude-企业 r=5 : 输入 4→20→3.08502994011976；输出 20→100→15.4251497005988
claude-haiku-5-5 / Claude-kiro r=0.9 短档 : 输入 0.1→0.09→0.01388263473053
gpt-6-astra / Codex Pro r=0.4 短档 : 输入 10→4→0.61700598802395；输出 50→20→3.08502994011976
gemini-4-argon / Gemini-标准 r=4 : 输入 4→16→2.46802395209580（注意系数已由 2/10 上调为 4/20）
deepseek-v4-pro / DeepSeek 官方 r=0.65 高峰 : 输入 9→5.85→0.90237125748502
gpt-image-2.5 / image 图像 r=1 : 0.05/张 → L3 0.00771257485030/张
```

任一项不一致，或 `pricing_version`/模型数/分组数/指纹任一变化，整批作废重跑，禁止局部修补。

---

## 9. 禁止事项

1. 禁止把优特-Router 六价术语、公式、折扣文案套用到 xxapi.ai。
2. 禁止把 L1 目录面值价称为"官网原价"，禁止让它进入角标分母或审核门禁。
3. 禁止把 L2 分组成交价（额度美元面值）当成真实美元，或直接与 `billing_cost_breakdowns.amount_usd` 比较。
4. 禁止把渠道售价/账单金额再除一次汇率（L3 已含换算）。
5. 禁止用 `pricing_version` 单独判定"无变化"（实测证明会漏检）。
6. 禁止硬编码汇率或充值成本率；真源分别为 `operation_setting.USDExchangeRate` 与系统设置→优特-API。
7. 禁止用 `model_ratio`/`completion_ratio` 参与表达式模式下的价格生成（它们是占位/遗留字段）。
8. 禁止凭空生成"按张"单价或把 `fixed×image_count` 当 /1M token。
9. 禁止用最小 `group_ratio` 代替上游真实分组；xxapi 分组直接查 `group_ratio[分组]` 并要求多密钥一致。

---

## 10. 为完全镜像打基础：待办与验收

本文建立的是"认知基础"，要达成完全镜像还需：

1. **快照层**：新增独立的规范化全文档快照（顶层 9 + 行级 13 字段 + 原文），按 provider + 不可逆 credential fingerprint 隔离；指纹由 `UseNumber` + key 排序的集合语义规范化计算，`FetchedAt`/密钥不入指纹。
2. **落库层**：`enable_groups` 每个可结算分组逐组落行；`billing_expr` 原文与结构化 tiers 双存；替换声明存 `description`。
3. **解析层**：覆盖 7 个已用变量 + 解析器支持的全部变量；`len` 用于分档；峰谷乘子按运行时时区；`fixed×image_count` 按张。
4. **换算层**：充值成本率、汇率只出现在 L3；零/负/NaN/Inf fail-closed。
5. **变更检测**：单一判定源=规范化文档指纹；不推进水位 + backoff 自动重试；任一密钥文档变化都触发重算。
6. **验收**：41 模型逐模型核对（不抽样），三类交叉（token 多档/峰谷/按张）+ 音频至少各一个真实样例五路核验；金标准断言全项通过；`source_drift_detected=false`。

> 状态：本文为 PARTIALLY_BUILT 的分析基础，不代表上述实现已完成或已验证。
