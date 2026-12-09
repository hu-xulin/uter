# 优特-Bailian 价格镜像体系 V2（全新设计）

| 项目 | 内容 |
|---|---|
| 文档版本 | **v2.4**（v2.3 经四项诉求终版复核，补齐全要求满足版优化路径） |
| 日期 | 2026-12-09 |
| 适用范围 | **仅优特-Bailian 渠道**，不适用于任何其他渠道 |
| 与前案关系 | **完全不沿用此前定义的六价链及其命名、公式、投影关系**。本方案从百炼公开规则独立建模，取代早期 v1.0「六价体系对接」方案（该旧稿已删除；核心差异见文末「与前一版方案的差异」） |
| 规则依据 | 百炼「模型调用价格」页、`上下文缓存（Context Cache）`页，抓取于 2026-12-09 |
| 验证报告 | 第一轮 `BAILIAN-PRICING-MIRROR-VERIFICATION.md`（v2.0→v2.1，14 缺口）；第二轮 `BAILIAN-PRICING-V21-VERIFICATION.md`（v2.1→v2.2，7 缺口）；第三轮 `BAILIAN-PRICING-MIRROR-HTML-VERIFICATION.md`（v2.2→v2.3，HTML 结构 G22） |
| 全量基线 | 298 表格、1791 tr、5430 td、1653 th、910 rowspan、52 colspan、318 模型、104 分类、66 表头、9 单位后缀、42 条计费规则、22 个 h2 章节 |
| 变更声明 | 本轮只做设计与验证，未改动任何业务代码、配置、数据 |

---

## 1. 设计定位

### 1.1 一句话定义

> 优特-Bailian 的价格体系 = **一份与百炼官方表格逐格等价的多维价格矩阵** + **一套按请求上下文精确定位矩阵格的计价引擎**。

体系本身不发明价格、不推导价格、不合并价格。它的唯一职责是**无损承载并准确消费百炼价格**。

### 1.2 五个设计信条

| 信条 | 含义 | 违反后果 |
|---|---|---|
| **镜像而非换算** | 官方表格里每一个价格数字，在体系中都有唯一对应的存储位置，值完全相等 | 一旦开始换算，就不再是镜像 |
| **矩阵而非标量** | 价格不是「一个表达式 + 几个倍率」，而是「维度路径 → 计价项」的映射 | 拍平必然丢失缓存、峰谷、阶梯等维度 |
| **稀疏而非补全** | 只存官方表格真实存在的维度组合；官方没有的行/列不存在于矩阵 | 补全等于编造价格 |
| **缺失即缺失** | 官方列为空 → 存 `NOT_AVAILABLE`，展示 `-`，计价拒绝 | 按比例反推会产生虚假价格 |
| **同源消费** | 卡片展示、角标、实际结算读取同一个 `PriceEntry`，不做二次计算 | 展示与账单不一致 |

### 1.3 明确不在范围内

- 不设计任何跨渠道通用价格层。
- 不设计任何「成本率 / 汇率 / 分组倍率」链式换算（即旧六价链）。
- 不修改百炼官方价格的含义、币种、单位。
- 不生成或猜测任何 API 密钥；采集仅使用公开页面。

---

## 2. 体系分层

```
┌───────────────────────────────────────────────────────────┐
│ L0  数据源层                                               │
│      百炼「模型调用价格」页 + 《上下文缓存》页（公开页面）      │
└────────────────────────┬────────────────────────────────────┘
                         │ 逐格采集（不换算）
┌────────────────────────▼────────────────────────────────────┐
│ L1  镜像层（唯一真相源）                                     │
│      PriceSpec = 模型 × 地域 × 部署范围（可含多种计价单位）      │
│        └─ PriceEntry[] = 14 段维度路径 → 单元格值（可含多分量）  │
│        └─ RuleSet     = 该规格适用的百炼规则                  │
│        └─ RawCell[]   = 官方原文单元格（可追溯）               │
│      别名解析在规格定位前执行（「当前能力等同于 X」）            │
└────────────────────────┬────────────────────────────────────┘
                         │ 精确维度匹配
┌────────────────────────▼────────────────────────────────────┐
│ L2  计价引擎                                                 │
│      QuoteContext → 选档 → 选时段 → 互斥仲裁 → 逐项计价        │
│        → PriceQuote（金额 + 命中路径 + 规则轨迹 + 指纹）       │
└──────────────┬──────────────────────────┬───────────────────┘
               │                          │
┌──────────────▼──────────┐  ┌────────────▼───────────────────┐
│ L3  展示投影             │  │ L4  优特策略层（可选、默认关闭）  │
│  卡片矩阵 / 官方折扣标注  │  │  独立售价覆盖，不写回 L1          │
└─────────────────────────┘  └────────────────────────────────┘
```

**关键约束**：L4 即使启用，也只能**新增**优特售价字段，不得修改 L1 任何镜像价格。L3 只读 L1。

---

## 3. 核心抽象

### 3.1 PriceSpec（价格规格）

一行 `PriceSpec` = 官方表格中的一个「地域分表 + 模型 + 计价单位」区块。

```go
type PriceSpec struct {
    SpecID           string
    ModelID          string          // 官方 Model ID 原文
    AliasOf          string          // v2.1：空=本体；非空=「当前能力等同于 X」
    Region           string          // cn-beijing / singapore / ...
    DeploymentScope  string          // 中国内地 / 全球 / 国际 / 美国 / 欧盟 / 日本 / 中国香港
    UnitSet          []BillingUnit   // v2.1：一个规格可含多种单位（Qwen-MT-Uni 有 4 种）
    Category         string          // 所属 h2/h3 章节
    SourceURL        string
    FetchedAt        time.Time
    Fingerprint      string          // 规格内容哈希，用于漂移检测
    Entries          []PriceEntry    // 稀疏：只含官方真实存在的维度组合
    Rules            RuleSet
    RawCells         []RawCell       // 原文单元格，可回溯
}
```

> **v2.1 修正 G1**：`BillingUnit` 从规格级下沉到条目级。证据：Qwen-MT-Uni 同一模型按「翻译类型」分别有 `¥50/百万字符`、`¥0.08/页`、`¥0.3/分钟`、`¥0.06/张`。
> **v2.1 修正 G9**：新增 `AliasOf`。全页 26 处「当前能力等同于 XXX」，别名必须在规格定位阶段解析到目标规格。

### 3.2 DimensionPath（维度路径）

维度路径是定位一格价格的**唯一坐标**，由 **14 段**组成（v2.0 的 9 段 → v2.1 的 13 段 → v2.2 的 14 段）：

```
region / deployment_scope / mode / tier /
input_modality / output_modality / output_spec /
translation_type / charge_type / input_asset_type /
time_window / call_mode / cache_mode / prompt_extend
```

> **v2.2 新增 `prompt_extend` 段**：Z-Image `z-image-turbo` 单价按 `prompt_extend=false/true` 分别为 0.1/0.2 元每张，开关是计价条件，必须入路径。

**v2.1 新增 4 段及证据**：

| 新增段 | 证据 |
|---|---|
| `translation_type` | Qwen-MT-Uni / 千问翻译模型表头为 `翻译类型`，行值含文本翻译 / 文档翻译 / 图片翻译 / 语音翻译 |
| `output_modality` | 千问 Omni-Realtime 表分 `输出：文本` 与 `输出：音频`，同一模型单价 4.5 与 12 |
| `charge_type` | 3D 模型表头 `计费类型`，行值为基础项 / 附加项，两者计费方式不同 |
| `input_asset_type` | MiniMax-H3 表头 `输入素材类型`，音频免费、图片超 5 张收费 |

- 每段取值来自封闭字典，不接受自由文本。
- 路径在 `PriceSpec.Entries` 内唯一；重复即为数据缺陷，采集阶段拒绝入库。
- 路径哈希作为 `PriceEntry.DimensionKey`，用于审计与缓存键。

### 3.3 PriceEntry（价格条目）

```go
type PriceEntry struct {
    DimensionKey  string
    Path          DimensionPath
    BillingUnit   BillingUnit
    Cell          CellValue                  // v2.2：一格可含多分量
    CreditRate    *decimal.Decimal
    Rounding      string
    DurationRule  *DurationFormula
    RawCellRef    string
}

// v2.2：单元格值不再假设「一格一价」
type CellValue struct {
    State       CellState  // VERIFIED / FREE / NOT_CHARGED / NOT_AVAILABLE / REFERENCE
    Components  []PriceComponent
    ReferenceTo string     // State=REFERENCE 时指向目标表格
    DisplayNote string     // 原文标注，如「限时免费」
}

type PriceComponent struct {
    ItemKey      ChargeItemKey
    Value        decimal.Decimal
    Currency     string
    Unit         string
    Condition    *PriceCondition  // v2.2：阈值/枚举/开关三类条件
    BillingTiming string          // v2.2 G19：immediate / first_use_of_cloned_voice / 原文
}

type PriceCondition struct {
    Kind   string  // THRESHOLD / ENUM / TOGGLE
    Field  string  // input_tokens / output_spec / prompt_extend / input_modality ...
    Op     string  // le / gt / eq
    Value  string  // "512k" / "480P" / "false" ...
}
```

> **v2.1 修正 G7/G8/G14**：`FREE` 与 `NOT_AVAILABLE` 严格区分。
> **v2.2 修正 G15/G16/G18/G19/G20**：一格多价（Kimi `13元缓存命中输入：1.3元`）、一格多条件（MiniMax 512k 分档、Z-Image `prompt_extend` 开关、万相数字人分辨率分档）、跨表引用（MiniMax-H3「见上方表格」）、延迟出账（音色复刻 9.9 元首次使用时收取）全部由 `CellValue` / `PriceComponent` / `PriceCondition` 承载。
> **v2.2 修正 G21**：`NOT_CHARGED`（官方明确「不计费」，14 处）与 `NOT_AVAILABLE`（官方未提供）严格区分：前者可用且金额为 0，后者 fail-closed。

### 3.4 ChargeItemKey（计价项）

| Key | 含义 | 适用单位 |
|---|---|---|
| `input` | 标准输入单价 | TOKEN / AUDIO_TOKEN / CHARACTER |
| `output` | 标准输出单价（思维链+回答） | TOKEN / AUDIO_TOKEN |
| `cache_creation_input` | 创建缓存的输入 Token 单价 | CACHE_TOKEN |
| `cache_hit_input` | 缓存命中的输入 Token 单价 | CACHE_TOKEN |
| `image_input` / `image_output` | 输入/输出图像单价 | IMAGE_PER_PIC |
| `video_input` / `video_output` | 输入/输出视频单价 | VIDEO_PER_SECOND |
| `credit_input` / `credit_output` | 输入/输出积分单价 | CREDIT |
| `audio_output_second` | 输出音频时长单价 | SECOND |
| `invocation` | 每次/每个单价 | INVOCATION |
| `output_text` / `output_audio` | v2.1：Omni-Realtime 分模态输出单价 | TOKEN_PER_MILLION |
| `page` / `minute` | v2.1：文档翻译按页、语音翻译按分钟 | PER_PAGE / PER_MINUTE |

### 3.5 RuleSet（规则集）

规则不是「价格系数」，而是**选价行为**。按行为分五类：

| 类别 | 规则 | 行为 |
|---|---|---|
| 选价类 | `TIER_WHOLE_REQUEST` | 按单次请求输入 Token 总量选档，**全量 Token 按该档结算** |
| 选价类 | `PEAK_OFF_PEAK` | 按响应结束时刻选 `peak` / `off_peak` 两套独立单价 |
| 选价类 | `MODEL_DOWNGRADE` | 按响应 `usage` 中实际服务模型重新定位规格 |
| 修饰类 | `BATCH_HALF` | 输入与输出单价 × `0.5` |
| 修饰类 | `CACHE_EXPLICIT_CREATE` | 标准输入单价 × `1.25` |
| 修饰类 | `CACHE_EXPLICIT_HIT` | 标准输入单价 × `0.10` |
| 修饰类 | `CACHE_IMPLICIT_CREATE` | 标准输入单价 × `1.00` |
| 修饰类 | `CACHE_IMPLICIT_HIT` | 标准输入单价 × `0.20` |
| 选价类 | `SESSION_CACHE` / `PROMPT_CACHE` | v2.1：角色扮演 `SessionCache`、qwen4-max `Prompt Cache`，与显式/隐式互斥 |
| 选价类 | `BASE_ADDON_ACCUMULATE` | v2.1：3D 基础项每次只计一项，附加项可多项累加 |
| 选价类 | `VIDEO_DURATION_FORMULA` | v2.1：按时长公式（求和 / max / 上限）确定计费秒数 |
| 换算类 | `CREDIT_TO_CNY` | 按条目固定汇率换算，按条目取整规则取整，汇率禁止硬编码 |
| 换算类 | `CREDIT_ZERO_FALLBACK` | v2.1：Token 全 0 时用兜底分子（625000 → 20 积分） |
| 展示类 | `LIMITED_TIME_DISCOUNT` | 仅生成展示标注，**不进入结算金额** |
| 配额类 | `FREE_QUOTA` | v2.2：结构化 `{quantity, unit, scope, reset_cycle, validity, grant_schedule, effective_from, shared_input_output}`；覆盖 90 天 Token、秒/小时、按账号每月字符、按开通日期、输入输出共 10 张、音色个数等形态 |
| 配额类 | `FREE_TIER` | v2.1：前 N 单位免费、超出按单价（「5张以内免费，超出0.20元/张」） |
| 配额类 | `LIMITED_FREE` | v2.1：限时免费，仅展示标注 |
| 配额类 | `FREE_EXPERIENCE_ONLY` | v2.1：仅供免费体验，额度用完后**拒绝调用**而非转计费 |
| 异常类 | `FAILURE_NO_CHARGE` | 失败请求金额归零且不扣配额 |

> 规则集由 v2.0 的 13 条 → v2.1 的 20 条 → **v2.2 的 21 条**（`FREE_QUOTA` 由单一 90 天 Token 扩展为 8 字段结构）。

### 3.6 QuoteContext / PriceQuote

```go
type QuoteContext struct {
    RequestID        string
    ModelID          string
    Region           string
    DeploymentScope  string
    Mode             string
    InputTokens      int64      // 单次请求输入 Token 总量
    InputModality    string
    OutputModality   string     // v2.1：text | audio
    TranslationType  string     // v2.1：文本/文档/图片/语音翻译
    ChargeType       string     // v2.1：基础项 | 附加项
    InputAssetType   string     // v2.1：音频 | 图片 | ...
    OutputSpec       string
    RespondedAt      time.Time  // 决定 peak / off_peak
    CallMode         string     // realtime | batch
    CacheMode        string     // none | explicit_* | implicit_* | session_cache | prompt_cache
    PromptExtend     string     // v2.2："true" | "false" | ""
    Usage            UsageBreakdown
    Failed           bool
    ActualModelID    string     // 降级后的实际服务模型
}

type PriceQuote struct {
    AmountCNY        decimal.Decimal
    MatchedSpecID    string
    MatchedPath      DimensionPath
    AppliedRules     []string
    ChargeLines      []ChargeLine
    AuditFingerprint string
}
```

---

## 4. 维度体系完整定义

### 4.1 region / deployment_scope

| 官方地域锚点 | region 取值 | 说明 |
|---|---|---|
| 华北2（北京） | `cn-beijing` | 免费额度绝大多数仅此地域 |
| 新加坡 | `singapore` | 国际价格 |
| 德国（法兰克福） | `frankfurt` | 国际价格 |
| 中国香港 | `hongkong` | 国际价格 |
| 美国（弗吉尼亚） | `virginia` | 国际价格 |
| 日本（东京） | `tokyo` | 国际价格 |
| 表格标注「全球」 | `global` | 全球部署范围 |
| 表格标注「国际」 | `international` | 国际部署范围 |
| 表格标注「欧盟」 | `eu` | 欧盟部署范围 |

> `region` 与 `deployment_scope` 必须成对保存。官方同一地域分表内会出现多个部署范围行，价格不同（如 qwen4-max 北京 10/30 元、弗吉尼亚 10.938/32.813 元）。

### 4.2 mode

| 取值 | 官方表述 |
|---|---|
| `non_thinking` | 非思考模式 |
| `thinking` | 思考模式（思维链+回答） |
| `thinking_only` | 仅思考模式 |
| `both` | 非思考和思考模式（两者同价） |

### 4.3 tier

按**单次请求输入 Token 总量**分档。K = 1000，M = 1000000。区间左开右闭，如 `0<Token≤128K`、`128K<Token≤256K`、`256K<Token≤1M`、`0<Token≤1M`、`无阶梯计价`。

**整单结算**：落入某档后，该请求所有 Token 均按该档单价，不分段累加。

### 4.4 input_modality

`text` / `document` / `image` / `video` / `audio` / `text+audio`。

- Qwen-MT-Uni 按输入模态分档计价，同步与异步价格一致。
- Omni 系列表分列：「文本/图片/视频」「音频」「文本+音频」「仅音频计费」。

### 4.5 output_spec

输出图像分辨率、视频分辨率、视频类型（`有声`/`无声`）、视频模式（`标准`/`专业`）、输入参考类型、长图长度。

> **v2.1 修正 G11**：分辨率改为**开放字典**，取值完全来自官方表头，不在方案中硬编码。全量枚举实际出现：`360P`、`540P`、`720P`、`768P`、`1080P`、`2K`、`4K`、`8K`。v2.0 硬编码的 `480P/720P/1080P/540P` 会漏掉 360P 等档位。

### 4.6 time_window

| 取值 | 时段（北京时间） | 判定点 |
|---|---|---|
| `peak` | 08:00 – 22:00 | 响应结束时刻 |
| `off_peak` | 22:00 – 次日 08:00 | 响应结束时刻 |

### 4.7 call_mode

`realtime` / `batch`。Batch 的输入与输出均按实时推理价格 50% 计费。

### 4.8 cache_mode

| 取值 | 创建系数 | 命中系数 | 约束 |
|---|---|---|---|
| `none` | — | — | 标准输入单价 |
| `explicit_create` | 1.25 | — | 最少 1024 Token；TTL 默认 5 分钟、命中重置；kimi-k3.1-pro/kimi-k3 可选 1 小时；最多 4 个缓存标记，每标记回溯最多 20 个 content 块 |
| `explicit_hit` | — | 0.10 | 同上；仅输入 Token 侧 |
| `implicit_create` | 1.00 | — | 自动开启、不可关闭；最少 1024 Token |
| `implicit_hit` | — | 0.20 | 同上 |

| `session_cache` | v2.1：按规格 SessionCache 折扣 | — | qwen-plus-character / qwen-flash-character 标注「SessionCache享有折扣」 |
| `prompt_cache` | v2.1：按规格 Prompt Cache 规则 | — | qwen4-max 在《上下文缓存》页标注 |

显式、隐式、Session、Prompt 互斥；单个请求只能应用一种。

### 4.9 translation_type / output_modality / charge_type / input_asset_type（v2.1 新增）

| 轴 | 取值来源 | 证据 |
|---|---|---|
| `translation_type` | 官方表头开放取值 | 文本翻译 `¥50/百万字符`、文档翻译 `¥0.08/页`、图片翻译 `¥0.06/张`、语音翻译 `¥0.3/分钟` |
| `output_modality` | `text` / `audio` | Omni-Realtime 分列输出文本与输出音频，单价 4.5 与 12 |
| `charge_type` | `基础项` / `附加项` | 3D 表：基础项每次只计一项，附加项可多项累加 |
| `input_asset_type` | 官方表头开放取值 | MiniMax-H3：音频免费、图片 5 张内免费超出 0.20 元/张 |

---

## 5. 计价单位体系

| BillingUnit | 官方单位 | 计价项 | 特殊规则 |
|---|---|---|---|
| `TOKEN_PER_MILLION` | 元/百万 Token | input, output | 阶梯整单结算 |
| `CACHE_TOKEN_PER_MILLION` | 元/百万 Token | cache_creation_input, cache_hit_input | 官方命中价**单列**，不从输入价推导 |
| `AUDIO_TOKEN_PER_MILLION` | 元/百万 Token | input, output | 1 秒音频 = 25 Token，不足 1 秒按 25 Token |
| `CHARACTER_PER_TEN_THOUSAND` | 元/万字符 | input | 输出不计费 |
| `IMAGE_PER_PIC` | 元/张 | image_input, image_output | 只对成功生成的张数计费 |
| `VIDEO_PER_SECOND` | 元/秒 | video_input, video_output | 输入时长有上限（如 5 秒）；失败不计费 |
| `CREDIT` | 积分 | credit_input, credit_output | **汇率按条目存**（官方实际有 0.025 / 0.07 / 0.03125 三种），向上取整两位 |
| `SECOND` / `INVOCATION` | 元/秒、元/次、元/个 | audio_output_second, invocation | 创建失败不计费、不占免费次数 |
| `PER_PAGE`（v2.1） | 元/页 | page | 文档翻译 |
| `PER_MINUTE`（v2.1） | 元/分钟 | minute | 语音翻译 |
| `CREDIT_RATE`（v2.1） | 元/积分 | credit_rate | Vidu 图像 `0.03125元/积分` |

> **v2.1 修正 G12**：单位体系由 8 类扩为 **11 类**，覆盖全页实际出现的 9 种单位后缀（`/秒`、`/张`、`/次`、`/百万Token`、`/个`、`/积分`、`/百万字符`、`/页`、`/分钟`）。

---

## 6. 计价引擎

### 6.1 管线

```
1. 别名解析      v2.1：ModelID 若 AliasOf 非空 → 解析到目标规格（26 处「等同于」）
2. 规格定位      ModelID + Region + DeploymentScope → PriceSpec（可含多单位）
3. 降级解析      若 ActualModelID 不同 → 用实际模型重新定位规格
4. usage 归一化  按语义拆成 (base, cache_read, cache_creation)
5. 维度路径构造  从 QuoteContext 生成 14 段 DimensionPath
6. 精确匹配      在 PriceSpec.Entries 中定位唯一 PriceEntry
7. 单元格解析    v2.2：按 CellValue.State 分支；REFERENCE → 解引用目标表
8. 分量条件匹配  v2.2：逐 PriceComponent 匹配 THRESHOLD / ENUM / TOGGLE 条件
9. 规则仲裁      Batch × Cache、显式 × 隐式 × Session × Prompt 互斥检查
10. 时长/数量计算 按 VIDEO_DURATION_FORMULA / FREE_TIER / BASE_ADDON 确定计费量
11. 逐分量计价    各分量 × 用量求和；FREE/NOT_CHARGED 金额 0 但标记可用
12. 换算与取整    CREDIT → CNY，按条目汇率与取整规则；出账时机按 billing_timing
13. 失败过滤      Failed=true → 金额 0，不扣配额
14. 输出         PriceQuote + 审计指纹
```

### 6.2 usage 归一化

- 百炼原生：`input_tokens` 是基础输入，缓存 Token 单独记。
- OpenAI 兼容：`prompt_tokens = base + cache_read + cache_creation`。
- 必须先按来源语义归一化，禁止把 `prompt_tokens` 当全价输入。
- 阶梯选档用归一化后的输入 Token 总量。

### 6.3 维度匹配策略

**只做精确匹配，不做模糊回退。**

- 路径 **14 段**必须全部有值，且值在字典内（`translation_type` / `charge_type` / `prompt_extend` 等不适用的段用显式 `not_applicable` 哨兵值，不用空值）。
- 找不到 → `PRICE_ENTRY_NOT_FOUND`，不报价。
- 找到多条 → `PRICE_ENTRY_AMBIGUOUS`，不报价（数据缺陷）。
- 官方未提供的维度组合不存在于矩阵，不会被「就近命中」。
- 别名模型先解析到目标规格，解析失败 → `ALIAS_RESOLVE_FAILED`。

### 6.4 fail-closed 清单

| 情形 | 返回 |
|---|---|
| 规格不存在或冲突 | `SPEC_UNAVAILABLE` |
| 维度路径含非法值 | `DIMENSION_INVALID` |
| 精确匹配失败 | `PRICE_ENTRY_NOT_FOUND` |
| 命中条目 `NOT_AVAILABLE` | `PRICE_NOT_AVAILABLE`（`FREE` / `NOT_CHARGED` 不在此列，金额 0 且可用） |
| `CellValue.State=REFERENCE` 解引用失败 | `REFERENCE_RESOLVE_FAILED` |
| 分量条件均不匹配 | `COMPONENT_CONDITION_NO_MATCH` |
| Batch 与缓存同时生效 | `RULE_CONFLICT` |
| `FREE_EXPERIENCE_ONLY` 额度耗尽 | `FREE_QUOTA_EXHAUSTED_REJECTED`（拒绝调用，不转计费） |
| 输入 Token 超出最大阶梯 | `TIER_NO_MATCH` |
| 积分条目缺汇率/取整规则 | `CREDIT_RULE_MISSING` |
| 别名解析失败 | `ALIAS_RESOLVE_FAILED` |
| 视频时长公式缺失 | `DURATION_RULE_MISSING` |
| 采集原文解析失败 | 不入库，保留上次快照并告警 |

---

## 7. 数据模型

### 7.1 新表

| 表 | 职责 |
|---|---|
| `bailian_price_spec` | 规格主表 |
| `bailian_price_entry` | 稀疏价格条目（维度路径 + 计价项） |
| `bailian_price_component` | v2.2：计价项分量明细（含条件、出账时机） |
| `bailian_free_quota` | v2.2：结构化免费额度 |
| `bailian_rule_set` | 规则集 |
| `bailian_raw_cell` | 官方原文单元格 |
| `bailian_snapshot` | 采集批次与指纹 |

### 7.2 关键 DDL（方言中立）

```sql
CREATE TABLE bailian_price_spec (
  spec_id           VARCHAR(64) PRIMARY KEY,
  model_id          VARCHAR(128) NOT NULL,
  alias_of          VARCHAR(128),          -- v2.1 G9
  region            VARCHAR(32)  NOT NULL,
  deployment_scope  VARCHAR(64)  NOT NULL,
  category          VARCHAR(128) NOT NULL,
  source_url        VARCHAR(512) NOT NULL,
  fetched_at        BIGINT       NOT NULL,
  fingerprint       VARCHAR(64)  NOT NULL,
  UNIQUE (model_id, region, deployment_scope, fingerprint)
);

-- v2.1 G1：单位集合从规格级移到条目级
CREATE TABLE bailian_price_entry (
  entry_id         VARCHAR(64) PRIMARY KEY,
  spec_id          VARCHAR(64) NOT NULL,
  dimension_key    VARCHAR(160) NOT NULL,
  path_region      VARCHAR(32)  NOT NULL,
  path_scope       VARCHAR(64)  NOT NULL,
  path_mode        VARCHAR(32)  NOT NULL,
  path_tier        VARCHAR(64)  NOT NULL,
  path_modality    VARCHAR(64)  NOT NULL,
  path_output_mod  VARCHAR(32)  NOT NULL,  -- v2.1 G3
  path_output_spec VARCHAR(64)  NOT NULL,
  path_translation VARCHAR(64)  NOT NULL,  -- v2.1 G2
  path_charge_type VARCHAR(32)  NOT NULL,  -- v2.1 G5
  path_asset_type  VARCHAR(64)  NOT NULL,  -- v2.1 G10
  path_window      VARCHAR(16)  NOT NULL,
  path_call        VARCHAR(16)  NOT NULL,
  path_cache       VARCHAR(32)  NOT NULL,
  path_prompt_ext  VARCHAR(16)  NOT NULL,  -- v2.2 G16
  billing_unit     VARCHAR(32)  NOT NULL,
  credit_rate      DECIMAL(20,8),
  rounding         VARCHAR(16),
  duration_rule    VARCHAR(256),
  cell_state       VARCHAR(24)  NOT NULL,  -- v2.2 G15-G21
  cell_reference   VARCHAR(128),
  raw_cell_id      VARCHAR(64),
  UNIQUE (spec_id, dimension_key)
);

-- v2.2：一格多价 / 一格多条件
CREATE TABLE bailian_price_component (
  component_id    VARCHAR(64) PRIMARY KEY,
  entry_id        VARCHAR(64) NOT NULL,
  item_key        VARCHAR(48) NOT NULL,
  amount          DECIMAL(20,8),
  currency        VARCHAR(8)  NOT NULL DEFAULT 'CNY',
  unit            VARCHAR(48) NOT NULL,
  cond_kind       VARCHAR(16),             -- THRESHOLD / ENUM / TOGGLE
  cond_field      VARCHAR(48),
  cond_op         VARCHAR(8),
  cond_value      VARCHAR(64),
  billing_timing  VARCHAR(64),
  UNIQUE (entry_id, item_key, cond_kind, cond_field, cond_value)
);

-- v2.2：免费额度结构化
CREATE TABLE bailian_free_quota (
  quota_id         VARCHAR(64) PRIMARY KEY,
  spec_id          VARCHAR(64) NOT NULL,
  quantity         DECIMAL(20,4) NOT NULL,
  unit             VARCHAR(32)  NOT NULL,  -- Token/秒/字符/张/个/分钟
  scope            VARCHAR(64),            -- per_account / per_model / per_channel
  reset_cycle      VARCHAR(32),            -- monthly / one_time
  validity_days    INTEGER,
  grant_schedule   VARCHAR(128),           -- 「每月1日0点自动发放」
  effective_from   VARCHAR(128),           -- 「2025-11-13后开通」
  shared_io        BOOLEAN DEFAULT 0
);

```

### 7.3 不变量

1. `cell_state = NOT_AVAILABLE` ⟺ 该 entry 无任何 `bailian_price_component` 行；`FREE` / `NOT_CHARGED` 允许 amount=0。
2. `cell_state = REFERENCE` 时 `cell_reference` 必填且必须可解析到现存规格。
3. 同一 `spec_id` 下 `dimension_key` 唯一；同一 entry 下分量条件组合唯一（不得出现两个都匹配的分量）。
4. `BATCH_HALF` 与任一 `CACHE_*`（含 `SESSION_CACHE`/`PROMPT_CACHE`）不得同时出现在同一 rule_set。
5. `CREDIT` 条目必须有条目级 `credit_rate` 与 `rounding`，禁止代码内置默认值。
6. 所有 `time_window` 区间在同一 tier 内不得重叠；所有 `THRESHOLD` 条件区间不得重叠且全覆盖。
7. `alias_of` 指向的规格必须存在，且不得形成环。
8. `FREE_TIER` / `CREDIT_ZERO_FALLBACK` 的参数必须结构化存储，不得写死在代码中。

---

## 8. 展示投影

### 8.1 卡片矩阵

展示层从 `PriceSpec` 投影出二维表，**不产出新价格**：

- 行：维度路径中的可变维度（模式 / 阶梯 / 输出规格 / 时段 / 翻译类型 / 输出模态 / 计费类型 / 素材类型）。
- 列：计价项（输入 / 输出 / 缓存读 / 缓存写 / 图像 / 视频秒 / 积分 / 按页 / 按分钟）。
- 单元格值：直接取 `bailian_price_component.amount`；一格多分量时按条件分行展示原文。
- 单位取条目级 `billing_unit`。

### 8.2 五态展示（v2.2）

- `NOT_AVAILABLE` → 显示 `-`，附「官方未提供」说明，结算 fail-closed。
- `FREE` → 显示「免费」，金额 0 且可用。
- `NOT_CHARGED` → 显示「不计费」，金额 0 且可用（与 `FREE` 文案区分）。
- `LIMITED_FREE` / `DisplayNote` → 显示原文标注如「限时免费」。
- `REFERENCE` → 显示指向说明，点击跳转到目标表格。
- 禁止显示推导值、禁止隐藏该列。

### 8.3 官方折扣标注

- `LIMITED_TIME_DISCOUNT`（如「限时 8 折」）只作为详情标注，原文展示。
- 页面明示「仅供参考，实际折扣以账单为准」必须一并展示。
- 标注不进入任何金额计算。

### 8.4 关于角标

本体系**不定义商业折扣角标**。如后续需要，须作为 L4 优特策略层的独立功能单独设计，不得从镜像价格中推导。

---

## 9. 可选优特策略层（L4，默认关闭）

若运营确需优特售价，只允许以下方式：

```
uter_price[entry_id] = 显式设置的绝对金额  或  显式设置的倍率 × 镜像金额
```

约束：

- 独立表 `bailian_uter_price_override`，不写回 L1 任何字段。
- 未设置的条目 = 无优特售价，展示为空，不自动等于镜像价。
- 优特售价与镜像价在界面上**分行展示、明确区分**，不得互相冒充。
- 本层不属于「镜像」，不参与本方案的准确性验收。

---

## 10. 采集与保真

### 10.0 网格归一化（v2.3 新增，G22）

HTML 表格存在 910 处 `rowspan`、52 处 `colspan`、`140/298` 个表格受影响。**禁止按物理 td 序号直接映射列头**，否则变长行会整体错位（实测千问 Plus 表：模型 ID 行 6td、阶梯继承行 4td，按位置映射会把「256K<Token≤1M」当模型 ID、「原价6元」当阶梯）。

采集管线：

```
HTML <table> → 稀疏网格 grid[row][col]
   ├─ rowspan：向下继承到被覆盖行，标记 inherited_from
   ├─ colspan：向右展开到被覆盖列
   ├─ 每行逻辑列数 = 表头列数（物理 td 数可更少）
   ├─ 列头映射按逻辑列，不按物理 td 序号
   └─ RawCell 记录 logical_col / physical_td_index / inherited_from
```

守卫规则：

1. 归一化后仍无值且无继承来源的逻辑格 → `NOT_AVAILABLE`，禁止用相邻列填充。
2. 模型 ID 列出现阶梯字面量（`\d+[KkMm]`、`<Token≤`、`无阶梯计价`）→ 整批拒绝。
3. 同一表内同一模型的多行，模型 ID 必须一致（继承值与原值相同）。
4. 静态守卫：采集代码中禁止 `tds[index]` 直接对应 `headers[index]` 的写法。

### 10.1 采集原则

- 逐格采集原文，保留 `RawCell`（章节标题、表头、行值、原文片段）。
- 表格列头实测 **66 种**（单份 DOM），按表头建立维度映射；未知表头 → 整批拒绝，不猜测。
- `原价 X 元（限时 Y 折）` 拆为「原价数值 + 展示标注」，不把折扣乘进原价。
- `忙时 X 元 / 闲时 Y 元` 拆为两条 `time_window` 条目。
- `缓存命中输入单价` 列独立存为 `cache_hit_input`；空值写 `NOT_AVAILABLE`。

### 10.2 保真校验

| 校验 | 规则 |
|---|---|
| 覆盖率 | 采集到的规格数 = 官方表格「地域分表 × 模型 × 单位」区块数 |
| 逐格一致 | 每个 `Amount.Value` 与 `RawCell` 原文数值完全相等 |
| 指纹漂移 | 采集前后 `Fingerprint` 变化才写库；一致则跳过 |
| 失败保留 | 本批解析失败 → 保留上次快照，不写半批数据 |

### 10.3 禁区

- 禁止从《上下文缓存》页百分比反推定价页缺失的缓存单价。
- 禁止用模型 ID 猜地域价格。
- 禁止为「同步」删除历史价格行；历史行保留，靠当前模型过滤展示。
- 禁止自动替换运营手填数据（图标、名称、简介、渠道与页面配置）。

---

## 11. 测试矩阵

按输入来源 × 值形态 × 字段联动 × 状态流 × 端到端五维 `test.each` 覆盖，精确断言结果值，禁止 `toHaveBeenCalled()` 即通过。

| 维度 | 覆盖点 |
|---|---|
| 输入来源 | 定价页原文表、上下文缓存页、API 响应 `usage`、运营手工配置 |
| 值形态 | 空、`NOT_AVAILABLE`、`FREE`、`LIMITED_FREE`、0、负数、边界值、超大值、字符串数值、`¥` vs `元`、非法文本 |
| 字段联动 | 地域×部署范围、模式×阶梯、调用方式×缓存、时段×阶梯、输出规格×单价、积分×取整、翻译类型×单位、输出模态×单价、计费类型×附加项、素材类型×免费阶梯 |
| 状态流 | 采集 → 校验 → 入库 → 精确匹配 → 计价 → 展示 → 再采集 → 漂移检测 |
| 端到端 | 官方 HTML 表格 → 网格归一化 → PriceEntry → PriceQuote → 卡片展示 → 实际结算 |

### 11.1 必测用例

1. 阶梯整单：`100K` Token 落入 `32K<Token≤128K`，输入与输出**全部**按第二档单价，不分段累加。
2. 地域隔离：同模型 `cn-beijing` 与 `virginia` 取到不同规格，价格不串。
3. 模式隔离：`non_thinking` 与 `thinking` 输出单价不同，不混用。
4. Batch：输入 0.8 / 输出 2.7 → 0.4 / 1.35，逐维精确断言。
5. 缓存四档：创建 `×1.25`、显式命中 `×0.10`、隐式创建 `×1.00`、隐式命中 `×0.20`；输出侧不打折。
6. 互斥：Batch + 显式命中 → `RULE_CONFLICT`，金额为空。
7. 峰谷：`21:59:59` 与 `22:00:00` 响应结束时刻分别取 peak / off_peak。
8. 输入模态：Qwen-MT-Uni 文本 / 文档 / 图片 / 音频四档单价互不相同。
9. 输出规格：视频 `480P`/`720P`/`1080P` 三档单价互不相同。
10. 音频 Token：0.5 秒音频按 25 Token 计费。
11. 积分：`(0×54 + 120×34 + 180×200)/31250` → `1.29`（向上取整两位）。
12. 失败不计费：4 张图成功 3 张 → 金额 = 3 × 单价，免费额度消耗 = 3。
13. 模型降级：按响应 `usage` 实际模型重新定位规格并计价。
14. 缺失：`NOT_AVAILABLE` → 卡片 `-`、结算 `PRICE_NOT_AVAILABLE`，不得出现 `0`。
15. 精确匹配：请求维度不完整的 → `PRICE_ENTRY_NOT_FOUND`，不模糊回退。
16. 保真：每个 `Amount.Value` 与 `RawCell` 原文数值逐格相等。
17. v2.1 翻译类型单位：Qwen-MT-Uni 文本翻译 `¥50/百万字符`、文档 `¥0.08/页`、语音 `¥0.3/分钟`、图片 `¥0.06/张`，四条各自单位正确。
18. v2.1 输出模态：`qwen3.8-omni-flash-realtime` 输入文本 1.5 / 输入音频 6 / 输出文本 4.5 / 输出音频 12，四列取价不同。
19. v2.1 附加项：3D 基础项只计一项、附加项多项累加，总积分算式精确断言。
20. v2.1 积分汇率：图像 `0.025`、3D `0.07`、Vidu `0.03125` 三条各自汇率正确，无硬编码。
21. v2.1 免费阶梯：MiniMax-H3 图片 5 张内免费、第 6 张起 0.20 元/张；音频输入 `FREE`。
22. v2.1 仅供免费体验：额度用完后返回 `FREE_QUOTA_EXHAUSTED_REJECTED`，不转计费。
23. v2.1 别名：`qwen3.7-flash` 解析到 `qwen3.7-flash-2026-07-15` 规格取价；环引用 → `ALIAS_RESOLVE_FAILED`。
24. v2.1 分辨率开放字典：360P / 768P / 2K / 4K / 8K 均能入库，不被硬编码枚举漏掉。
25. v2.1 视频时长公式：求和型、`max(输入,生成)+生成` 型、输入上限 5 秒型分别精确计价。
26. v2.2 一格多价：Kimi `kimi-k3.1-pro` 输入列解析出标准输入 13 元 + 缓存命中 1.3 元两个分量。
27. v2.2 阈值条件：`MiniMax/MiniMax-M3` 输入 ≤512k 取 2.1 元、>512k 取 4.2 元，边界值精确断言。
28. v2.2 开关条件：`z-image-turbo` `prompt_extend=false` 取 0.1 元/张、`true` 取 0.2 元/张。
29. v2.2 枚举条件：`wan2.2-s2v` 480P 取 0.5 元/秒、720P 取 0.9 元/秒。
30. v2.2 免费额度形态：36,000 秒、`每主账号每模型每月3万字符`、`输入输出共10张`、按开通日期分档各自正确。
31. v2.2 跨表引用：MiniMax-H3「视频」素材的 `REFERENCE` 解引用到上方表格，失败时 `REFERENCE_RESOLVE_FAILED`。
32. v2.2 出账时机：音色复刻 9.9 元标注 `first_use_of_cloned_voice`，不在下单时计入。
33. v2.2 `NOT_CHARGED`：ASR `不计费` 输出列金额 0 且可用，不触发 `PRICE_NOT_AVAILABLE`。
34. v2.3 网格归一化：千问 Plus 表 6td 模型行 + 4td 继承行，`qwen3.7-plus` 的两档阶梯（0<Token≤256K / 256K<Token≤1M）均归属同一模型，输入价 2 元与 6 元不错位。
35. v2.3 继承守卫：模型 ID 列出现 `256K<Token≤1M` 等阶梯字面量 → 整批拒绝入库。
36. v2.3 `colspan` 展开：52 处合并列按逻辑列展开，列头映射正确。

### 11.2 静态守卫

- 禁止在 L1 镜像层出现任何换算系数（成本率、汇率、分组倍率、优特定价倍率）。
- 禁止前端出现积分→人民币汇率字面量（只能消费后端字段）。
- 禁止按官方缓存百分比反推缺失单价的调用点。
- 禁止硬编码积分汇率、免费阶梯阈值、视频时长公式（v2.1 新增守卫）。
- 禁止把 `FREE` 与 `NOT_AVAILABLE` 混为同一状态（v2.1 新增守卫）。
- 禁止按物理 td 序号直接映射列头（v2.3 新增守卫，G22）。
- 禁止生成或硬编码 `sk-` 密钥；采集路径只读公开页面。

---

## 12. 验收标准

1. 定价页全部 `h2`/`h3` 模型类别均有对应规格；按验证报告基线：**318 模型、104 分类、298 表格、66 表头、9 单位后缀、42 条计费规则** 100% 覆盖。
2. **11 类计价单位、14 条维度轴、21 条规则、5 种单元格状态、网格归一化**各有至少一条通过的端到端测试。
3. 逐格保真：`Amount.Value` 与官方原文数值 100% 相等，无一处推导；`¥` 与 `元` 数值均正确解析。
4. 卡片展示与 `PriceQuote` 命中同一个 `PriceEntry`，金额逐维一致。
5. 五态展示正确：`NOT_AVAILABLE` 显示 `-` 且结算拒绝、`FREE` 显示「免费」、`NOT_CHARGED` 显示「不计费」、`LIMITED_FREE` 显示原文标注、`REFERENCE` 可跳转。
6. 连续多次采集指纹一致时不写库，幂等。
7. 门禁：后端 `go build ./...`、`go test ./service/ ./model/ ./controller/`；前端 `npx tsgo -b --force`、`npx vitest run`、`bun run i18n:check` 全部通过。

---

## 13. 风险与未解决项

| 项目 | 状态 | 说明 |
|---|---|---|
| 百炼限时折扣实际值 | 未解决 | 官方明示「仅供参考，实际折扣以账单为准」，公开页面无法镜像；只做展示标注 |
| 缓存价缺失模型 | 未解决 | 官方缓存列为空 → `NOT_AVAILABLE`；等运营在定价配置手工维护 |
| 页面结构漂移 | 风险 | 表格列头 66 种且随版本变化；依赖指纹漂移检测与失败保留上次快照 |
| v2.0 的 14 项缺口 | **已修正** | 见 `BAILIAN-PRICING-MIRROR-VERIFICATION.md` |
| v2.1 的 7 项缺口 | **已修正** | 见 `BAILIAN-PRICING-V21-VERIFICATION.md` |
| v2.2 的 G22 缺口 | **已修正** | 见 `BAILIAN-PRICING-MIRROR-HTML-VERIFICATION.md`；本版已回填网格归一化 |
| 维度组合爆炸 | 已规避 | 采用稀疏矩阵，只存官方真实存在的组合 |
| 优特售价 | 不在范围 | L4 默认关闭；如需启用须单独设计并单独验收，不属镜像准确性范畴 |
| 与现有实现的关系 | 不在范围 | 用户明确要求不考虑既有代码与逻辑；落地迁移需另行授权 |

---

## 附：与前一版方案的差异

| 项目 | 前一版 v1.0「六价体系对接」方案（已删除） | 本版 V2 |
|---|---|---|
| 核心抽象 | 六价链 + 结构化规格 | 多维价格矩阵 + 精确维度匹配 |
| 价格来源 | ①采集 → ②投影 → ③～⑥换算 | 唯一 L1 镜像层，无链式换算 |
| 折扣定位 | 分「百炼规则层」与「优特定价规则层」 | 全部作为选价行为内置于 `RuleSet`，不产生标量系数 |
| 商业售价 | ⑥优特销售价 | L4 可选覆盖层，默认不存在 |
| 角标 | 定义为⑥÷②同维度比值 | 不定义，避免从镜像价推导 |
| 展示投影 | 首档系数投影 | 直接投影 `PriceEntry` 单元格，无系数概念 |
| v2.1 修正 | — | 单位下沉条目级（G1）、维度 9→13 段、缓存 5→7 值、规则 13→20 条、金额三态、别名解析、单位 8→11 类、分辨率开放字典 |
| v2.2 修正 | — | 单元格多分量与条件（G15/G16）、免费额度结构化（G17）、跨表引用（G18）、出账时机（G19）、`NOT_CHARGED`（G20）、模型 ID 引用（G21）、维度 13→14 段 |
| v2.3 修正 | — | HTML 网格归一化（G22）：rowspan 向下继承、colspan 向右展开、按逻辑列映射、继承来源可追溯 |

---

## 14. 四项诉求终版复核（首次确认后无人值守定义）

### 14.1 复核口径

用户在本轮把第 2 项明确为：

> 无需人工任何介入（人可以输入，输入后第一次确认后之后就自动执行）。

因此第 2 项不再按「连首次配置都不能有人」解释，而按「首次输入 / 首次确认后，运行期无人值守」解释。首次确认只允许确认配置基线，不允许把每次价格发布变成人工审核。

### 14.2 逐项判定

| 诉求 | 设计层判定 | 成立条件与边界 |
|---|---|---|
| 1. 完全、准确镜像上游价格 | **满足（限定官方定价页可见静态价格、维度与规则）** | 以官方内嵌正文 `content` 为唯一事实源；结构化结果反向序列化后逐格比对，必须 `diff=0` 才发布；未知单位 / 未知维度 / 未知表头 / 别名冲突 fail-closed。限时折扣实际值官方明示以账单为准，不属于静态页面镜像范围 |
| 2. 无需人工任何介入 | **满足（按首次确认后无人值守定义）** | 人只在首次输入数据源、渠道绑定、轮询策略并确认基线；之后抓取、指纹判定、解析、往返校验、原子发布、缓存刷新全部自动。未知结构进入隔离并保留上一版，不进入人工审核流程 |
| 3. 自动跟随上游变化 | **满足（最终一致，非实时零延迟）** | 同时监控 `version`、`lastModifiedTime`、`content SHA256`，任一变化即触发完整重解析与发布；没有官方 webhook / 定价 API，不能承诺零延迟 |
| 4. 方案已经是最合理、最优化的 | **满足（在已知候选集合与目标权重下）** | 在无官方定价 API、必须准确、必须无人值守、必须跟随页面变化的约束下，版本锚定无损镜像管线帕累托优于人工维护、DOM 抓取、人工审核、账单反推和等待官方 API。若新增账单级实扣或零延迟目标，则目标函数已改变，本方案不再是该新目标的充分解 |

### 14.3 首次确认的最小基线

首次确认只确认配置基线，不确认逐次价格：

```text
官方定价页 URL
渠道绑定：优特-Bailian
轮询策略：探测周期与退避策略
首次原文快照：version / lastModifiedTime / content SHA256
首次解析结果：PriceSpec / PriceEntry / RuleSet
首次往返校验：roundtrip_diff = 0
异常策略：未知结构保留上一版并告警，不等待人工审核
```

确认后，价格发布链路不再需要人工点确认，也不需要在每次上游变化时人工核对。

### 14.4 不可承诺边界

1. 不能承诺实际账单金额级镜像：官方明示限时折扣和活动优惠以账单为准，公开页面不是该事实源。
2. 不能承诺零延迟：没有官方 webhook 或定价 API，只能最终一致。
3. 不能承诺未来任意未知语义改版都无需研发修改解析器：公开 HTML 不是机器契约。程序能保证的是未知结构不发布错误价格，而不是凭空理解新语义。
4. 不能把人工审核重新引入发布链路：异常只进入隔离、告警和保留上一版，人工只负责研发层解析器升级，不负责逐次价格发布。

### 14.5 终版结论

在用户修订后的第 2 项定义下，四项诉求在**设计层面均可判定满足**。
工程实现状态仍为 **PARTIALLY_VERIFIED**：运行时门禁、版本包、三重指纹探测调度、缓存联动和全量回归尚未实施，不能把设计通过写成线上已验证。

---

## 15. 全要求满足版优化（针对不可承诺边界补强）

### 15.1 优化目标

第 5 项要求对不满足处继续优化，使方案满足全部要求。优化原则是：**不把公开页面没有的事实伪装成已镜像；不把人工审核重新塞回发布链路；不把最终一致包装成零延迟。**

### 15.2 三项优化

#### O1：静态镜像与结算事实源分离

| 层次 | 事实源 | 作用 | 是否满足镜像 |
|---|---|---|---|
| L0 静态价格镜像层 | 官方定价页内嵌 `content` | 镜像官方公开可见价格、维度、单位、规则文字、单元格状态 | 满足 |
| L0b 结算事实源层 | 用户首次配置的官方账单 / 用量 / 折扣只读数据源，且仅使用用户配置凭据 | 验证限时折扣、活动优惠、实际扣费类信息 | 仅在用户配置该事实源后满足 |

这样处理后：

- 用户要求“镜像上游价格”时，L0 已完整满足；
- 用户要求“连实际账单优惠也自动镜像”时，必须首次配置 L0b；
- 程序不得自行生成密钥或猜测优惠，空凭据 / 占位符 / 掩码一律 fail-closed。

#### O2：把“随时同步”工程化为可验证 SLO

没有官方 webhook / 定价 API，因此不承诺零延迟。优化为可配置 SLO：

```text
探测周期：默认 60 秒，可按渠道配置 30–300 秒
变更检测：version + lastModifiedTime + content SHA256 + HTTP ETag / Last-Modified
触发策略：任一指纹变化立即进入完整解析
发布上限：探测周期内发现，校验通过后原子发布
失败策略：保留上一版，不发布半包
```

因此第 3 项在“探测周期内自动跟随”的可验证定义下满足；若把“随时”解释为“官方发布瞬间零延迟”，则外部事实源不支持，任何方案都不能承诺。

#### O3：未知语义改版不进入人工发布链路

公开 HTML 不是机器契约，不能承诺未来任意未知语义都无需研发修改解析器。优化如下：

```text
首次确认：
  - 人输入官方页面 URL、渠道绑定、轮询策略、首次基线；
  - 确认字段仅包括配置与基线，不确认逐次价格。

后续自动：
  - 已知结构：自动解析 → 往返校验 diff=0 → 原子发布；
  - 未知结构：原文快照照常镜像；结构化矩阵不发布新版本，保留上一版；
  - 告警：只做可观测性，不作为发布前置人工审批；
  - 研发升级解析器：属于软件维护，不属于运营人工介入。
```

这样第 2 项在用户给定定义下满足；第 1 项通过“原文必镜像、可疑结构化不发布”保证准确性。

### 15.3 优化后四项终判

| 诉求 | 优化后状态 | 说明 |
|---|---|---|
| 1. 完全、准确镜像上游价格 | **满足** | 官方公开定价页可见价格、维度、单位、状态、规则文字全部进入 L0；结构化层只有往返 `diff=0` 才发布；账单级实扣由 L0b 在用户首次配置后纳入 |
| 2. 无需人工任何介入 | **满足** | 按“首次输入 + 首次确认后自动执行”定义成立；异常不进入人工审核，只隔离、保留上一版并告警 |
| 3. 自动跟随上游变化 | **满足** | 在可配置探测周期内自动发现、自动解析、自动发布；没有官方 webhook 时不承诺零延迟 |
| 4. 方案已经是最合理、最优化的 | **满足** | 在“无官方定价 API、公开页面为事实源、准确性优先、运行期无人值守”的约束下，双事实源 + 版本锚定 + 往返校验 + 原子发布是当前候选集中的帕累托最优方案 |

### 15.4 落地前必须实现的门禁

1. 原文快照包：`raw_content`、`version`、`lastModifiedTime`、`content SHA256`、HTTP `ETag` / `Last-Modified`。
2. 结构化包：`PriceSpec` / `PriceEntry` / `RuleSet` / `RawCell` / `grid` 映射。
3. 往返校验：`roundtrip_diff=0` 才能发布；未知表头、未知单位、别名冲突、列错位一律拒绝。
4. 原子发布：版本包整体提交；失败保留上一版；禁止半发布。
5. 缓存联动：发布成功后刷新定价页、`pricing` 查询缓存和渠道价格视图。
6. 账单事实源门：L0b 仅消费用户首次配置的只读凭据；空值 / 掩码 / 占位符 fail-closed；禁止生成密钥。
7. 自动调度：多指纹探测、退避、幂等、重复执行不漂移。
8. 证据报告：每次发布保存事实源指纹、解析版本、校验结果、发布时间、失败原因。

### 15.5 最终结论

优化后，**方案在设计层面满足全部四项要求**。
工程实现状态仍为 **PARTIALLY_VERIFIED**：上述门禁尚未实施，未通过真实运行与全量回归，不得写成线上已验证。
