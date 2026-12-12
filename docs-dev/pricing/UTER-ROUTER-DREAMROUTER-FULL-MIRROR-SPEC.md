# 优特-Router 完全镜像 Dreamrouter 价格规范

版本：1.0（2026-12-11）
适用范围：**仅优特-Router**（`provider == "uterroute"`，渠道类型 `1002`，设置页渠道名“优特-Router”）。
不适用范围：优特-Claude、优特-GPT、优特-Bailian、优特-API、relay 渠道及其他任何渠道。其他渠道各有自己的价格计算逻辑，本文任何公式、术语映射、分组规则与展示规则均不得套用到其他渠道。

---

## 1. 唯一标准术语

以下六个名称是本渠道唯一标准术语；此前任何命名一律不再引用。

| 标准术语 | 唯一来源 / 公式 | 优特-Router 字段 | 是否参与计费 |
|---|---|---|---|
| **官网原价** | 从大模型官网直接获取的官方价；仅展示，不参与任何计算、比较或审核 | `official.Tiers` | 否 |
| **渠道原价** | 上游 Dreamrouter 基础价格，即 `billing_expr` 首档系数原值；不乘分组倍率、成本率或汇率 | `CardOriginalPrice` | 作为计算基准 |
| **优特原价** | 等于渠道原价，恒等复制；不乘成本率或汇率 | `ChannelOriginalPrice` | 作为展示与比较基准 |
| **渠道售价** | 渠道原价 × `group_ratio`；真实美元，不除 USD 汇率 | `ChannelPrice` / `ChannelPriceTiers` | 作为定价规则输入 |
| **优特进价** | 渠道售价 × 充值成本率 ÷ USD 汇率；逐维换算 | `PurchasePricing` | 采购成本记录 |
| **优特售价** | 按渠道定价规则计算；真实美元，relay 扣款唯一价格 | `InternalPricing` | 是 |

补充约束：

1. **官网原价只能来自大模型官网**。上游 `/api/pricing`、`billing_expr`、渠道报价、历史快照都不能冒充官网原价；未取得已核实官网来源时显示“不可用”，不得用渠道原价回填。
2. **渠道原价与优特原价数值相同、语义不同**。二者都取 `billing_expr` 首档系数原值，但字段身份不可互相覆盖。
3. **渠道售价不除汇率**。Dreamrouter 上游本来就是真实美元；把渠道售价再除汇率会把 `$5.5` 错缩成约 `$0.82`。
4. **优特进价保留汇率换算**。它表示把真实美元的渠道售价折算为人民币采购成本后的美元等值。
5. **优特售价是计费契约**。不论 `pricing_status` 是否为 `needs_review`，生成器、落库与启动闸三层都不得清空优特售价；自动计费只由 `ChannelPricingBillableReason` + `pricing_status` 阻断。

---

## 2. 完全镜像原则

“完全镜像”不是参考上游，也不是按本地逻辑“算得更合理”，而是逐项对齐：

1. **上游发布什么就落什么**：`billing_expr` 原文、首档系数、分组列表、`group_ratio`、`group_group_ratio`、`auto_groups`、`usable_group` 必须原样保存。
2. **上游展示哪个分组，优特-Router 就展示哪个分组**。禁止在本地取最小 `group_ratio`，禁止用默认分组覆盖上游卡片分组。
3. **上游卡片售价 = 渠道售价**。上游定价页卡片对 `claude-fable-5` 展示 `ccmax` 的 `$5.5 / $27.5`，优特-Router 对应展示的必须是同一分组的渠道售价，不是其他分组、不是官网原价、不是优特售价。
4. **优特售价仍按本渠道定价规则生成**，用于 relay 扣款；它与上游卡片展示的渠道售价是两个不同字段，不得互相替代。
5. **折扣展示与倍率一一对应**：上游显示 `-45%` 时，倍率为 `0.55`，等价 `5.5 折`。公式为：折扣展示 = `(group_ratio - 1) × 100%`；倍率 = `group_ratio`。

---

## 3. 唯一真源与冻结规则

### 3.1 上游数据真源

- 上游入口：`https://dreamrouter.ai/api/pricing`
- 本地快照：`UterRouteUpstreamSnapshot`
- 必须保存：
  - `provider_id`
  - `pricing_version`
  - `fetched_at`
  - `raw_payload`
  - 每个模型的 `billing_expr`
  - `enable_groups`
  - `group_ratio`
  - `group_group_ratio`
  - `auto_groups`
  - `usable_group`
  - 上游卡片展示分组 `card_display_group`

`card_display_group` 是本次镜像契约必须显式记录的字段：它由上游定价页卡片/浏览器可见展示确定，不由本地最低价规则推导。缺失时该模型不得宣称“完全镜像”，状态置 `needs_review`。

### 3.2 冻结

任何核对或报告开始前必须冻结并记录：

- `pricing_version`
- 价格行数量与指纹
- `fetched_at`
- `raw_payload` 哈希
- 浏览器 URL、视图状态、登录态、分组上下文
- 用户截图哈希

`pricing_version`、行数或指纹任一变化，整批结果作废并重跑，禁止局部修补。

### 3.3 五路交叉核验

| 路径 | 必须核对的内容 |
|---|---|
| API | `billing_expr` 首档系数、`group_ratio`、`group_group_ratio`、全部可结算分组逐组展开、真实美元口径 |
| 浏览器 | 真实用户视图中的卡片分组、卡片售价、折扣角标；使用稳定定位，不靠父元素遍历 |
| 截图 | 用户截图为 golden evidence；结构化记录模型名、分组、金额、折扣文案 |
| 数据库 | 六价字段完整、`condition_key` 精确对应 `upstream_group:<组名>`、行数与指纹一致 |
| 算术 | 逐维用十进制复算六价，断言精确值，禁止只看“非空” |

五路全部一致才允许通过；任一路不一致即 fail-closed，标 `needs_review` 或 `BLOCKED`，并写明原因码。

### 3.4 交叉验证的已落地实现（代码即契约）

§3.3 的五路不是口头约定。每一路都有唯一执行载体、明确的判定规则与 fail-closed 语义；规范与实现不一致时，先修实现再同步本文，禁止只改文档。

| 路 | 执行载体 | 锁定内容 | 失败语义 |
|---|---|---|---|
| API | `TestDreamrouterPricingChainFixture`（`service/pricing_chain_crosscheck_test.go` + `service/testdata/dreamrouter-pricing-chain.json`） | 上游 `billing_mode` / `billing_expr` 与落库 `normalized_pricing` 逐字相等，且该行通过生产自洽核验器 | 任一模型不一致即测试失败，整批不得发布 |
| 数据库 | `VerifyChannelPricingRecordSelfConsistency`（`service/channel_pricing_selfcheck.go`） | ②=③；渠道折扣为有限正数；④=当前生效档渠道原价×折扣；⑥=渠道原价×(折扣+0.1)；时间档用 `now` 求值 | `INCORRECT` + 原因码；无法证明公式的行 `NOT_APPLICABLE`，不得冒充通过 |
| 算术 | `TestDreamrouterClaudeFable5GoldenStandard`、`TestDreamrouterClaudeFable5FinalSalePrice`、`TestDreamrouterFable5LevelRatios` | §5.3/§5.4/§5.5 全分组逐维六价精确值；⑥ 端到端 `6.5 / 32.5`；等级倍率矩阵 | 任一维不等即测试失败 |
| 展示层 | `TestComparisonDimensionsCoverVisibleDiscountRows`（`service/pricing_comparison_engine_test.go`） | 卡片上每个有③与⑥的维度都必须给出同口径 `VERIFIED` ratio，含 `image_output` / `image_cache` / `tier:*` | 角标与逐维折扣不一致即测试失败 |
| 前端 DOM | `web/src/features/pricing/__tests__/display-crosscheck-discount-rows.test.tsx` | 角标 `x0.5` / `x0.6` 与每条可见折扣行同源渲染 | 漏行或口径不一致即测试失败 |
| 浏览器 | `web/e2e/visual/pricing-chain.spec.ts` | 真实登录态逐模型核对角标、折扣行数量与截图 | 无凭据显式 `SKIPPED`（`NO_CREDENTIALS_NO_FAKE_PASS`）；不一致 `BLOCKED` |
| 截图 | 报告字段 `ScreenshotPath` + 用户 golden 截图哈希 | 截图必须与冻结 `pricing_version` 同批 | 缺证据 `EXTERNAL_EVIDENCE_REQUIRED` |
| 编排 | `scripts/verify-pricing-chain.sh` | 只读串起上述链路；`--browser` 启用浏览器路 | 退出码 `0` 通过 / `1` 失败 / `2` 参数错误 |

报告层判定式（`BuildDreamrouterFiveWayReport`，`service/uterroute_dreamrouter_mirror.go`）：

```text
COHERENT_VERIFIED =
  versionOK
  ∧ APIPath.Passed ∧ DatabasePath.Passed ∧ ArithmeticPath.Passed
  ∧ BrowserPath.Passed ∧ ScreenshotPath.Passed
  ∧ len(NeedsReview) == 0 ∧ len(Blocked) == 0
  ∧ !SourceDriftDetected
```

冻结记录（`DreamrouterFreezeFromSnapshot`）的指纹与 `raw_payload` 哈希都由 L0 原文现算，不信任快照里可能过期的元数据；`pricing_version`、行数、指纹任一变化即 `source_drift_detected=true`，整批作废重跑。

执行命令：

```bash
./scripts/verify-pricing-chain.sh            # 只读交叉验证（浏览器路未执行）
./scripts/verify-pricing-chain.sh --browser  # 追加真实登录态浏览器复核
```

**当前基线（诚实状态）**：86 个模型中仅 `claude-fable-5` 具备已核验卡片证据，其余 85 个 `needs_review`；浏览器与截图两路缺外部证据 `blocked`。因此当前报告恒为 `COHERENT_VERIFIED=false`，这是设计上的 fail-closed，不是缺陷。补齐证据前不得对外宣称「完全镜像成功」。

---

## 4. 分组倍率、价格行身份与展示分组

### 4.1 分组倍率来源优先级

对模型 `m`、上游分组 `g`、计费等级 `l`，有效倍率 `r(m,g,l)` 按以下顺序确定：

1. 若 `group_group_ratio[l][g]` 存在且有效，使用它；
2. 否则若 `group_ratio[g]` 存在且有效，使用它；
3. 否则该组在该等级下不是可结算组，不落可计费价格行。

空等级按 `default` 处理。倍率必须为正且有限；无效倍率 fail-closed，禁止取最小值、禁止猜测。

`card_display_group` 只决定定价页卡片展示哪个分组，不删除其他可结算分组。上游展示 `ccmax` 时，Uter 卡片必须展示 `ccmax`；同时其他可结算分组仍必须逐组落库并在明细中可查。

### 4.2 `claude-fable-5` 分组倍率矩阵

| 分组 | default 有效倍率 | 等级差异 | 倍率来源 | default 可结算 | 卡片分组 |
|---|---:|---|---|---|---|
| `ccmax` | `0.55` | 所有等级均 `0.55` | `group_group_ratio[*][ccmax]` | 是 | 是（金标准） |
| `claude` | `0.6` | `lvip=0.55`、`svip=0.5`、`vip=0.6` | default 为 `group_group_ratio[default][claude]`；其余按等级表优先，缺失时回落基础表 | 是 | 否 |
| `claude-aws` | `0.9` | 所有等级均 `0.9` | `group_group_ratio[*][claude-aws]` | 是 | 否 |
| `claude-aws-bai` | `1` | 等级表无覆盖 | 基础 `group_ratio[claude-aws-bai]` | 是 | 否 |
| `claude_or` | 无 | `claude-official=0.7`、`lvip=0.7`；default/svip/vip 无有效倍率 | 仅等级表提供 | 否；仅指定等级可结算 | 否 |

同一分组在不同等级可以有不同倍率；禁止把 default 倍率套到其他等级。

### 4.3 价格行身份

1. 上游 `enable_groups` 中每个可结算分组都必须落一行；身份为 `upstream_group:<真实组名>`。
2. 同一模型同一分组只允许一条可计费行；出现多条时选价失败，禁止猜价。
3. relay 请求必须解析出真实上游分组并写入精确 `ConditionKey`；无法证明分组时选价失败，不回退到历史默认行。

---

## 5. `claude-fable-5` 全分组完整计算演示

### 5.1 冻结输入

| 项 | 值 |
|---|---|
| 模型 | `claude-fable-5` |
| 上游 | Dreamrouter |
| `pricing_version` | `c8e1b5f93a2d7406ebf8a1c3d5e7f9b2` |
| 上游卡片分组 | `ccmax` |
| `billing_expr` | `tier("base", p * 10 + c * 50 + cr * 1 + cc * 12.5 + cc1h * 20)` |
| USD 汇率 | `6.69` |
| 优特-Router 充值成本率 | `6.886` |
| 当前定价规则 | `basis=channel`，`base_price_kind=UPSTREAM_QUOTE`，`discount_plus=0.1` |
| 优特-Router 设置 id | `2000`（类型 `1002`） |

上游首档系数即渠道原价的五个维度：输入 `10`、输出 `50`、缓存读 `1`、缓存写 5 分钟 `12.5`、缓存写 1 小时 `20`，单位均为每 1M token 的真实美元。

### 5.2 通用公式

设某维度渠道原价为 `b`，分组倍率为 `r`：

```text
优特原价 = b
渠道售价 = b × r
优特进价 = 渠道售价 × 6.886 ÷ 6.69
优特售价 = 渠道售价 + b × 0.1
折扣展示 = (r - 1) × 100%
```

换算因子：

```text
6.886 ÷ 6.69 = 1.029297458893871...
```

### 5.3 `ccmax` 金标准逐维计算

`r=0.55`，折扣展示 `(0.55-1)×100%=-45%`。

| 维度 | 官网原价 | 渠道原价 | 优特原价 | 渠道售价 | 优特进价 | 优特售价 | 折扣展示 |
|---|---:|---:|---:|---:|---:|---:|---:|
| 输入 | 不可用 | 10 | 10 | 5.5 | 5.661136023916293 | 6.5 | -45% |
| 输出 | 不可用 | 50 | 50 | 27.5 | 28.305680119581465 | 32.5 | -45% |
| 缓存读 | 不可用 | 1 | 1 | 0.55 | 0.566113602391629 | 0.65 | -45% |
| 缓存写 5 分钟 | 不可用 | 12.5 | 12.5 | 6.875 | 7.076420029895366 | 8.125 | -45% |
| 缓存写 1 小时 | 不可用 | 20 | 20 | 11 | 11.322272047832586 | 13 | -45% |

说明：

1. 官网原价为“不可用”：当前证据来自 Dreamrouter 上游快照，不是大模型官网直接来源；禁止把 `10 / 50` 回填成官网原价。
2. 上游卡片展示的 `$5.5 / $27.5` 是 `ccmax` 分组的渠道售价。
3. 优特售价 `$6.5 / $32.5` 是优特-Router 按当前定价规则生成的计费价格，不能拿来冒充上游卡片售价。
4. 优特进价保留全精度存储；界面展示精度必须与上游一致或按既有显示规则处理，不得通过提前四舍五入改变计费值。

### 5.4 全分组逐组结果

下表展示输入/输出两个主维度；缓存维度按 §5.2 同一公式逐维生成。

| 分组 / 等级 | 有效倍率 | 输入渠道售价 | 输入优特进价 | 输入优特售价 | 输出渠道售价 | 输出优特进价 | 输出优特售价 | 折扣展示 |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `ccmax` / default | 0.55 | 5.5 | 5.661136023916293 | 6.5 | 27.5 | 28.305680119581465 | 32.5 | -45% |
| `claude` / default | 0.6 | 6 | 6.175784753363229 | 7 | 30 | 30.878923766816143 | 35 | -40% |
| `claude` / lvip | 0.55 | 5.5 | 5.661136023916293 | 6.5 | 27.5 | 28.305680119581465 | 32.5 | -45% |
| `claude` / svip | 0.5 | 5 | 5.146487294469357 | 6 | 25 | 25.732436472346786 | 30 | -50% |
| `claude-aws` / default | 0.9 | 9 | 9.263677130044843 | 10 | 45 | 46.318385650224215 | 50 | -10% |
| `claude-aws-bai` / default | 1 | 10 | 10.292974588938714 | 11 | 50 | 51.464872944693572 | 55 | 0% |
| `claude_or` / claude-official 或 lvip | 0.7 | 7 | 7.205082212257100 | 8 | 35 | 36.025411061285501 | 40 | -30% |

`claude_or` 在 default、svip、vip 无有效倍率，不得落可结算行。

### 5.5 金标准断言

```text
card_display_group(claude-fable-5) = ccmax
ccmax:       渠道售价 5.5 / 27.5，优特售价 6.5 / 32.5，折扣展示 -45%
claude:      渠道售价 6 / 30，优特售价 7 / 35，折扣展示 -40%
claude-aws:  渠道售价 9 / 45，优特售价 10 / 50，折扣展示 -10%
claude-aws-bai: 渠道售价 10 / 50，优特售价 11 / 55，折扣展示 0%
claude/lvip: 渠道售价 5.5 / 27.5，优特售价 6.5 / 32.5，折扣展示 -45%
claude/svip: 渠道售价 5 / 25，优特售价 6 / 30，折扣展示 -50%
claude_or/claude-official|lvip: 渠道售价 7 / 35，优特售价 8 / 40，折扣展示 -30%
```

任何一项不一致，整批 86 模型核对失败，禁止发布。

---

## 6. 86 个模型特殊计费形态全量梳理与样例计算

### 6.1 互斥分类总表

以下 7 类合计 86 个模型；“多分组”是横切属性，另列。

| 类别 | 数量 | 模型 |
|---|---:|---|
| 单档 token 表达式 | 16 | `claude-opus-4-8`、`claude-opus-4-5`、`claude-haiku-4-5-20251001`、`claude-sonnet-4-5-20250929`、`claude-sonnet-5`、`claude-opus-4-5-20251101`、`claude-fable-5`、`claude-opus-4-6`、`claude-sonnet-4-6`、`claude-haiku-4-5`、`claude-opus-5`、`claude-opus-5-5`、`claude-opus-4-7`、`claude-fable-5-1`、`claude-fable-5-2`、`claude-sonnet-5-5` |
| 上下文/提示多档 | 15 | `gpt-6-luna`、`gpt-5.6-sol`、`gpt-6-sol`、`gpt-5.5`、`gpt-5.6-luna`、`gpt-6.1-terra`、`gpt-6-astra`、`claude-haiku-5-5`、`gpt-6.2-sol`、`qwen3.6-flash`、`gemini-3.1-pro-preview`、`gpt-5.6-terra`、`muse-ember-1.0`、`gpt-6.1-sol`、`gpt-6.2-astra` |
| 多时段/日期档 | 4 | `deepseek-v4-1-flash-261017`、`gemini-4-argon`、`deepseek-v4-1-flash-260910`、`gemini-4-carbon` |
| 视频按秒（分辨率多档） | 4 | `MiniMax-H3-Max`、`MiniMax-H3`、`wan3.0-video`、`wan3.0-video-prime` |
| 图像 token 维度（`img` / `img_o`） | 7 | `gpt-image-2`、`gpt-image-2.5-flare`、`gemini-nano-banana-2.1`、`gpt-image-2.5-sunburst`、`gemini-3.1-flash-image`、`gpt-image-2.6-flare`、`gpt-image-2.6-sunburst` |
| 按次绝对价（`model_price`, USD/call） | 8 | `wan2.7-image-pro`、`gemini-2.5-flash-image`、`qwen-image-2.0-pro`、`doubao-seedream-5-0-260128`、`doubao-seedream-4-5-251128`、`gemini-3.1-flash-image-preview`、`doubao-seedream-4-0-250828`、`gemini-3-pro-image-preview` |
| 纯倍率推导（无表达式） | 32 | `gemini-4-hydrogen`、`gemini-3.5-flash-lite`、`doubao-seedance-2-0-260128`、`muse-spark-1.2`、`gemini-4-neon`、`gemini-3-flash-preview`、`kimi-k2.5`、`seedance-2.5-ab`、`deepseek-v4-flash-0731`、`kimi-k2.6`、`qwen3.7-max`、`glm-5.3`、`muse-spark-1.1`、`gemini-3.1-flash-lite`、`seedance-2.0-ab`、`gemini-3.7-flash`、`MiniMax-M2.5`、`deepseek-v4-pro`、`seedance-2.0`、`glm-5.2`、`seedance-2.0-mini`、`seedance-2.5`、`gemini-3.5-flash`、`gemini-3.6-flash`、`deepseek-v4-pro-0813`、`muse-spark-1.3`、`doubao-seedance-2-5-260628`、`muse-wonder-1.0`、`deepseek-v4-flash-ga-260731`、`seedance-2.0-fast`、`gemini-3.8-flash`、`glm-5.1` |

多分组横切清单：`claude-opus-4-8`、`gemini-4-hydrogen`、`claude-opus-4-5`、`claude-haiku-4-5-20251001`、`claude-sonnet-4-5-20250929`、`gemini-4-argon`、`gemini-4-neon`、`gpt-6-luna`、`gpt-image-2`、`gpt-5.6-sol`、`gpt-6-sol`、`claude-sonnet-5`、`claude-opus-4-5-20251101`、`gemini-2.5-flash-image`、`gpt-5.6-luna`、`claude-fable-5`、`claude-opus-4-6`、`claude-sonnet-4-6`、`gpt-image-2.5-flare`、`gpt-6.1-terra`、`gemini-3.7-flash`、`claude-haiku-4-5`、`claude-opus-5`、`claude-opus-5-5`、`gpt-6-astra`、`claude-haiku-5-5`、`gemini-nano-banana-2.1`、`gpt-6.2-sol`、`gpt-image-2.5-sunburst`、`claude-opus-4-7`、`gemini-3.1-flash-image`、`seedance-2.0-mini`、`gemini-3.5-flash`、`gemini-3.6-flash`、`gemini-3.1-pro-preview`、`claude-fable-5-1`、`claude-fable-5-2`、`gpt-5.6-terra`、`seedance-2.0-fast`、`gemini-3.8-flash`、`gpt-image-2.6-flare`、`claude-sonnet-5-5`、`gpt-6.1-sol`、`gpt-6.2-astra`、`gpt-image-2.6-sunburst`。

### 6.2 样例一：单档 token 表达式——`claude-sonnet-5`

分组 `claude`，倍率 `0.6`。`billing_expr=tier("base", p * 2 + c * 10 + cr * 0.2 + cc * 2.5 + cc1h * 4)`。

| 维度 | 官网原价 | 渠道原价 | 优特原价 | 渠道售价 | 优特进价 | 优特售价 |
|---|---:|---:|---:|---:|---:|---:|
| 输入 | 不可用 | 2 | 2 | 1.2 | 1.235156950672646 | 1.4 |
| 输出 | 不可用 | 10 | 10 | 6 | 6.175784753363229 | 7 |
| 缓存读 | 不可用 | 0.2 | 0.2 | 0.12 | 0.123515695067265 | 0.14 |
| 缓存写 5 分钟 | 不可用 | 2.5 | 2.5 | 1.5 | 1.543946188340807 | 1.75 |
| 缓存写 1 小时 | 不可用 | 4 | 4 | 2.4 | 2.470313901345291 | 2.8 |

单档表达式必须完整保留所有已发布维度；不得只取输入/输出两列。

### 6.3 样例二：上下文多档——`gpt-6-luna`

分组 `openai`，倍率 `0.6`。条件：`len <= 272000` 命中 `standard`，否则命中 `long_context`。卡片展示首档 `standard`，运行时按真实 `len` 选档。

表达式：`len <= 272000 ? tier("standard", p * 0.1 + c * 0.5 + cr * 0.01 + cc * 0.125) : tier("long_context", p * 0.2 + c * 0.75 + cr * 0.02 + cc * 0.25)`。

| 档位 | 维度 | 渠道原价 | 渠道售价 | 优特进价 | 优特售价 |
|---|---|---:|---:|---:|---:|
| standard | 输入 | 0.1 | 0.06 | 0.061757847533632 | 0.07 |
| standard | 输出 | 0.5 | 0.3 | 0.308789237668161 | 0.35 |
| standard | 缓存读 | 0.01 | 0.006 | 0.006175784753363 | 0.007 |
| standard | 缓存写 | 0.125 | 0.075 | 0.077197309417040 | 0.0875 |
| long_context | 输入 | 0.2 | 0.12 | 0.123515695067265 | 0.14 |
| long_context | 输出 | 0.75 | 0.45 | 0.463183856502242 | 0.525 |
| long_context | 缓存读 | 0.02 | 0.012 | 0.012351569506726 | 0.014 |
| long_context | 缓存写 | 0.25 | 0.15 | 0.154394618834081 | 0.175 |

`qwen3.6-flash` 使用 `p <= 256000` 作为档位条件，计算规则相同，但条件变量是 `p`，不得把 `len` 规则套上去。其 `qwen` 分组倍率 `0.9`：短档输入/输出渠道售价 `0.243 / 1.449`，长档 `0.972 / 3.861`。

### 6.4 样例三：日期门控多档——`gemini-4-carbon`

分组 `gemini`，倍率 `0.6`。表达式按 UTC 月份/日期切换：

```text
(month UTC == 10 && day >= 14) || month == 11
  ? tier("discount", p*2 + c*10 + cr*0.1)
  : tier("peak", p*4 + c*20 + cr*0.2)
```

该形态的渠道原价取**默认档 `peak`**，不是文本首档 `discount`；`discount` 是已结束或限时促销档。

| 场景 | 维度 | 渠道原价 | 渠道售价 | 优特进价 | 优特售价 |
|---|---|---:|---:|---:|---:|
| 11 月 5 日 discount | 输入 | 2 | 1.2 | 1.235156950672646 | 1.4 |
| 11 月 5 日 discount | 输出 | 10 | 6 | 6.175784753363229 | 7 |
| 11 月 5 日 discount | 缓存读 | 0.1 | 0.06 | 0.061757847533632 | 0.07 |
| 12 月 11 日 peak（当前默认） | 输入 | 4 | 2.4 | 2.470313901345291 | 2.8 |
| 12 月 11 日 peak（当前默认） | 输出 | 20 | 12 | 12.351569506726457 | 14 |
| 12 月 11 日 peak（当前默认） | 缓存读 | 0.2 | 0.12 | 0.123515695067265 | 0.14 |

### 6.5 样例四：周/小时时段乘子——`deepseek-v4-1-flash-261017`

分组 `v-deepseek`，倍率 `0.7`。基础档：`p*0.3 + c*1.2 + cr*0.01`，外层再乘周/小时条件倍率。时段乘子只影响运行时生效价，不改变静态渠道原价。

| 场景（Asia/Shanghai） | 时段乘子 | 维度 | 静态渠道售价 | 运行时渠道售价 | 运行时优特进价 | 运行时优特售价 |
|---|---:|---|---:|---:|---:|---:|
| 周五 10:00 | 1 | 输入 | 0.21 | 0.21 | 0.216152466367713 | 0.24 |
| 周五 10:00 | 1 | 输出 | 0.84 | 0.84 | 0.864609865470852 | 0.96 |
| 周五 10:00 | 1 | 缓存读 | 0.007 | 0.007 | 0.007205082212257 | 0.008 |
| 周五 19:00 | 0.5 | 输入 | 0.21 | 0.105 | 0.108076233183857 | 0.12 |
| 周五 19:00 | 0.5 | 输出 | 0.84 | 0.42 | 0.432304932735426 | 0.48 |
| 周五 19:00 | 0.5 | 缓存读 | 0.007 | 0.0035 | 0.003602541106129 | 0.004 |

运行时优特售价计算为 `(渠道原价 × 分组倍率 + 渠道原价 × 0.1) × 时段乘子`，不得只在渠道售价上乘一次后漏掉加点，也不得对优特售价二次乘时段因子。

### 6.6 样例五：视频按秒——`wan3.0-video`

分组 `wan3`，倍率 `0.6`。分辨率档按请求参数选择；缺省时长为 5 秒。官方卡片的基准档是表达式最后一支 `720p`，运行时按分辨率选档。

| 分辨率档 | 渠道原价（USD/秒） | 渠道售价（USD/秒） | 优特进价（USD/秒） | 优特售价（USD/秒） | 10 秒渠道售价 | 10 秒优特进价 | 10 秒优特售价 |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1080p | 0.1791045 | 0.1074627 | 0.110611084035874 | 0.12537315 | 1.074627 | 1.106110840358744 | 1.2537315 |
| 480p | 0.0447761 | 0.02686566 | 0.027652755569507 | 0.03134327 | 0.2686566 | 0.276527555695067 | 0.3134327 |
| 720p（默认） | 0.0895522 | 0.05373132 | 0.055305511139013 | 0.06268654 | 0.5373132 | 0.553055111390135 | 0.6268654 |

`MiniMax-H3` 使用裸 `duration * 单价` 写法，无 5 秒兜底；`2k` 档渠道原价 `0.1194029851`/秒，`768p` 默认档 `0.0746268657`/秒。倍率 `0.5` 时，`2k` 档 10 秒渠道售价 `0.5970149255`、优特进价 `0.614505945738864`、优特售价 `0.7164179106`。

### 6.7 样例六：图像 token 维度——`gpt-image-2`

分组 `openai-image`，倍率 `0.75`。表达式：`tier("base", p * 5 + c * 0 + cr * 1.25 + img * 8 + img_o * 30)`。`c*0` 是明确发布为零的输出维度，必须保留，不得当作缺失。

| 维度 | 官网原价 | 渠道原价 | 优特原价 | 渠道售价 | 优特进价 | 优特售价 |
|---|---:|---:|---:|---:|---:|---:|
| 文本输入 | 不可用 | 5 | 5 | 3.75 | 3.859865470852018 | 4.25 |
| 文本输出 | 不可用 | 0 | 0 | 0 | 0 | 0 |
| 缓存读 | 不可用 | 1.25 | 1.25 | 0.9375 | 0.964966367713004 | 1.0625 |
| 图像输入 | 不可用 | 8 | 8 | 6 | 6.175784753363229 | 6.8 |
| 图像输出 | 不可用 | 30 | 30 | 22.5 | 23.159192825112108 | 25.5 |

`img` / `img_o` 是图像 token 维度，按每 1M 图像 token 解释；不得把它们当成每张图片的固定价。

### 6.8 样例七：按次绝对价——`wan2.7-image-pro`

上游只发布 `model_price=0.072`，语义是 **USD/call**，不是 USD/1M token。分组 `ali-image`，倍率 `0.8`。

| 项 | 值 |
|---|---:|
| 官网原价 | 不可用 |
| 渠道原价 | 0.072 / 次 |
| 优特原价 | 0.072 / 次 |
| 渠道售价 | 0.072 × 0.8 = 0.0576 / 次 |
| 优特进价 | 0.0576 × 6.886 ÷ 6.69 = 0.059287533632287 / 次 |
| 优特售价 | 0.0576 + 0.072 × 0.1 = 0.0648 / 次 |

本快照的 8 个按次绝对价模型没有 `image_count` / `fixed()` 表达式；不得凭空生成“按张”单价。

### 6.9 样例八：纯倍率推导——`gemini-3.5-flash-lite`

无 `billing_expr`，`model_ratio=0.15`、`completion_ratio=8.333333333333`、`cache_ratio=0.1`。上游倍率空间按 `model_ratio × 2 = USD/1M` 推导渠道原价，来源是 `DERIVED_FROM_RATIOS`，不是官网原价。分组 `gemini-uc`，倍率 `0.75`。

| 维度 | 官网原价 | 渠道原价 | 优特原价 | 渠道售价 | 优特进价 | 优特售价 |
|---|---:|---:|---:|---:|---:|---:|
| 输入 | 不可用 | 0.3 | 0.3 | 0.225 | 0.231591928251121 | 0.255 |
| 输出 | 不可用 | 2.4999999999999 | 2.4999999999999 | 1.874999999999925 | 1.929932735425932 | 2.124999999999915 |
| 缓存读 | 不可用 | 0.03 | 0.03 | 0.0225 | 0.023159192825112 | 0.0255 |

### 6.10 分类交叉规则

1. 一个模型可同时属于“多分组”和某一主计费形态；例如 `gpt-6-luna` 同时是上下文档位与多分组模型。
2. 有 `billing_expr` 时，表达式优先于 `model_price`；`model_price` 只在无可执行表达式时作为绝对价来源。
3. 时间门控多档取当前生效档；上下文/提示长度多档在卡片展示首档、运行时按真实输入选档。
4. 视频按秒模型按分辨率档与时长计算；缺省时长只在表达式明确写出时使用。
5. 任一模型无法从上游原文证明单位或倍率时 fail-closed，标 `needs_review`，不得用其他渠道公式补齐。

## 7. 禁止事项

1. 禁止用最小 `group_ratio` 自动决定卡片分组。
2. 禁止用官网原价参与任何价格计算、比较或计费门禁。
3. 禁止把渠道售价再除 USD 汇率。
4. 禁止把优特售价当成上游卡片售价展示。
5. 禁止把 `needs_review` 行清空优特售价契约。
6. 禁止用未登录、标准视图或错误 DOM 层级代替用户实际卡片视图。
7. 禁止把其他渠道的公式、列口径或折扣规则套用到优特-Router。
8. 禁止在证据批次运行期间改写上游快照、价格行或汇率配置。
9. 禁止跳过 `scripts/verify-pricing-chain.sh` 的真实执行，用局部单测或口头结论代替五路交叉验证。
10. 禁止把浏览器/截图两路的缺证据状态改写成通过；`EXTERNAL_EVIDENCE_REQUIRED` 必须原样保留在报告中。

---

## 8. 验收标准

- 86 个模型逐模型核对，不允许抽样。
- 86 个模型必须按 §6.1 的互斥分类逐一归档；多分组横切清单逐项核对。
- 每个模型按上游可结算分组展开，精确断言每个已发布维度。
- 每类特殊计费形态至少有一个真实样例完成五路交叉核验：
  - 多分组倍率与等级倍率：`claude-fable-5`
  - 单档 token：`claude-sonnet-5`
  - 上下文/提示多档：`gpt-6-luna`、`qwen3.6-flash`
  - 日期门控多档：`gemini-4-carbon`
  - 周/小时时段乘子：`deepseek-v4-1-flash-261017`
  - 视频按秒：`wan3.0-video`、`MiniMax-H3`
  - 图像 token 维度：`gpt-image-2`
  - 按次绝对价：`wan2.7-image-pro`
  - 纯倍率推导：`gemini-3.5-flash-lite`
- `claude-fable-5` 全分组金标准样例全项通过。
- API、浏览器、截图、数据库、算术五路一致。
- 五路必须由 `./scripts/verify-pricing-chain.sh` 真实执行，并附退出码；浏览器路需 `--browser` 且凭据齐备。
- 报告标记 `COHERENT_VERIFIED` 且 `source_drift_detected=false`。
- 任一路不一致、存在 `needs_review` 或 `BLOCKED` 时，不得宣称完全镜像成功。
