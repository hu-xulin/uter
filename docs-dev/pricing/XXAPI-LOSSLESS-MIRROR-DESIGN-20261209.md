# 优特-Claude / 优特-GPT 上游无损镜像价格体系设计方案

- 日期：2026-12-09
- 性质：**设计方案，供确认后实施**。本轮不改业务代码、不提交、不推送、不写库、不访问线上接口。
- 适用渠道：优特-Claude（type 66）、优特-GPT（type 67），上游均为 xxapi.ai。
- 需求来源：用户 2026-12-09 连续诉求——梳理上游价格体系；全新设计镜像方案（不考虑旧六价链）；用全部 49 个模型验证；补充"随时同步"；改为无人值守（首次输入确认后全自动）；逐项验证四项诉求并优化至全部满足。
- 最高原则：**上游有哪些价格信息，我们就需要有哪些；上游怎么算，我们就怎么算。**
- 权威依据：上游快照 `service/testdata/xxapi-pricing-snapshot-20261125.json`（49 条）、配置真源代码、真实解析器测试。

---

## 0. 四项诉求与验收标准

| # | 诉求 | 验收标准 |
|---|---|---|
| 1 | 完全、准确镜像上游价格 | 上游目录全部字段（顶层 + 行级）无损落库；任一语义变更都能被检出 |
| 2 | 无需人工介入（首次输入确认后全自动） | 首次配置密钥/分组/规则后，自动链路无任何审批 API，失败自动重试 |
| 3 | 自动跟随上游变化 | 上游变化后分钟级感知并同步，无需人工触发 |
| 4 | 最合理、最优化 | 单一判定源、无冗余机制、无伪变更、改动最小 |

## 1. 上游 xxapi.ai 价格体系实测梳理

### 1.1 数据来源

- 目录入口：`https://xxapi.ai/api/pricing`
- 本地快照：`service/testdata/xxapi-pricing-snapshot-20261125.json`，49 条模型，`pricing_version=a42d372ccf0b5dd13ecf71203521f9d2`
- 顶层字段（9 个）：`auto_groups` / `data` / `group_display` / `group_ratio` / `pricing_version` / `success` / `supported_endpoint` / `usable_group` / `vendors`
- 行级字段（13 个）：`billing_expr` / `billing_mode` / `completion_ratio` / `description` / `enable_groups` / `model_name` / `model_price` / `model_ratio` / `owner_by` / `pricing_version` / `quota_type` / `supported_endpoint_types` / `vendor_id`

### 1.2 价格种类

| 字段 | 形态 | 是否价格来源 | 说明 |
|---|---|---|---|
| `billing_expr` + `billing_mode=tiered_expr` | 分档表达式 | ✅ 唯一价格来源 | 49/49 条均有 |
| `model_price` | 绝对价（如 0.02） | 按次兜底 | 仅 `gpt-image-2.5` >0；与表达式并存时表达式优先 |
| `model_ratio` / `completion_ratio` | 倍率 | ❌ 占位/审计 | 快照中 `model_ratio=37.5`、`completion_ratio` 有 0/1/2/4/5/6/60 多种 |
| `quota_type` | 0 按量 / 1 按次 | 模式判定 | 49 条中 48 按量、1 按次 |
| `group_ratio`（顶层） | 14 组倍率映射 | ✅ 分组计价倍率 | 见 §1.4 |

上游**没有** `official_price` / `list_price` 字段。定价页展示的"原价"是 `billing_expr` 首档系数原值。

### 1.3 计费维度全集

表达式变量 12 个：`p` 输入、`c` 输出、`cr` 缓存读、`cc` 缓存写、`cc1h` 1 小时缓存写、`cc12h` 12 小时缓存写、`img` 图片输入、`img_cr` 图片缓存、`img_o` 图片输出、`ai` 音频输入、`ao` 音频输出、`rt` realtime、`image_count` 图片张数。

条件维度：`len`（上下文长度分档）、`weekday` / `hour`（峰谷时段，DeepSeek 官方组高峰 2 倍）。

算子：`tier(name, expr)` 分档、`fixed(x)` 按次固定、`image_count` 乘数。

49 条实测分布：单档 28、长度分档 15、峰谷时段 4、按次 15；实际用到 `p/c/cr`（各 49）、`cc`（34）、`cc1h`（16）、`image_count`（15）、`ai`（1）。

计价规则：表达式用了某子维度变量，对应 token 从 `p`/`c` 扣除单独计价；未用则留在 `p`/`c` 按基础价。`len` 始终代表完整输入长度，不受扣除影响，分档条件必须用 `len`。

### 1.4 分组倍率全集（14 组）

| 分组 | 倍率 | 分组 | 倍率 |
|---|---:|---|---:|
| Grok-heavy | 0.3 | Grok-标准 | 0.45 |
| Codex Pro | 0.4 | Codex-高级 | 0.6 |
| DeepSeek 官方 | 0.65 | Claude-kiro | 0.9 |
| Codex-企业稳定 | 0.9 | Banana 图片 | 1 |
| image 图像 | 1 | Claude-福利 | 1.6 |
| Claude-max | 2.5 | Claude-稳定 | 3.5 |
| Gemini-标准 | 4 | image 4K 图像 | 7 |

- 优特-Claude 覆盖 4 组：Claude-kiro / 福利 / max / 稳定（15 个模型）
- 优特-GPT 覆盖 6 组：Codex Pro / 高级 / 企业稳定 / image 图像 / image 4K 图像 / Banana 图片
- 用户已确认 Banana 图片组 3 个模型纳入优特-GPT：`gemini-3-pro-image-preview`、`gemini-nano-banana-2.1`、`gemini-3.1-flash-image-preview`（快照中 `.enable_groups` 含 `Banana 图片`）

### 1.5 充值成本率与换算

- 名义：¥1 = $1 额度美元（面值）
- 实测：¥51.52 到账 $50 → 每额度美元成本 ¥1.0304（`DefaultUterAPICreditPurchaseCostRate`）
- 唯一换算：`real_usd = credit_usd × 1.0304 ÷ USDExchangeRate`，函数 `service/uterapi_credit_exchange_rate.go#UterAPICreditUSDToRealUSDFactor`
- 零/负/NaN/Inf 一律 fail-closed
- 真实渠道价 = 系数 × 分组倍率 × 1.0304 ÷ 汇率；相对官网官方价为 13.9%–54.0%

## 2. 设计原则

1. **完整照搬**：快照层 1:1 复制上游目录全部字段（顶层 + 行级 + 原文），不因渠道品牌裁剪。
2. **分层隔离**：镜像层（L1/L2）与换算层（L3）、我方售价层（L4）物理隔离；充值成本率与汇率只出现在 L3。
3. **单一真源**：变更检测只用一个判定源——规范化快照指纹；不叠加 version 快路径。
4. **原文保真**：`billing_expr` 原文与结构化视图双存；原文是最终真相源，结构化视图是派生缓存。
5. **无人值守**：首次输入确认后，全流程程序化闭环，失败 fail-closed + 自动重试。

## 3. 价格分层（全新命名，与旧六价脱钩）

| 层 | 名称 | 定义 | 单位 | 是否镜像上游 |
|---|---|---|---|---|
| L1 | 目录标价 | 表达式首档系数原值 | 额度美元面值/1M | ✅ |
| L2 | 分组成交价 | L1 × 渠道所属分组倍率 | 额度美元面值/1M | ✅ |
| L3 | 落地成本 | L2 × 1.0304 ÷ 汇率 A | 真实 USD | 换算出上游 |
| L4 | 对外售价 | 定价规则（以 L2 或 L3 为基准） | 真实 USD | 我方自有 |

推荐决策：角标分母用 **L2**（上游真实成交价）；L4 基准默认 **L3**（真实成本口径）；两渠道成本率各用独立槽位（默认 1.0304）。

## 4. 快照数据结构设计

```json
{
  "document_raw_canonical": "<整份 /api/pricing JSON 的规范化形式>",
  "top_level": {
    "pricing_version": "...", "group_ratio": {...}, "group_display": {...},
    "usable_group": {...}, "auto_groups": [], "vendors": [...],
    "supported_endpoint": {...}, "success": true
  },
  "models": [{
    "model_name": "...",
    "expression_raw": "tier(\"standard\", p*2 + cr*0.2 + ...)",
    "row_raw_canonical": "<该行规范化 JSON，含 owner_by 及未来新增字段>",
    "billing_mode": "tiered_expr", "quota_type": 0, "unit": "per_1m_token",
    "tiers": [{"name": "...", "condition": "...", "coefficients": {...}}],
    "declared_serving_model": "...",
    "enable_groups": [...], "supported_endpoint_types": [...]
  }]
}
```

要点：
- `document_raw_canonical` 覆盖顶层全部字段，解决顶层表丢失问题
- `row_raw_canonical` 覆盖 `owner_by` 及未来新增字段
- 规范化必须显式实现，不能直接把原始字节当指纹输入

### 4.1 规范化 JSON 的准确定义

上一版写“`json.Unmarshal` 到 `any` 再 `json.Marshal`”不够严谨：默认解码把数字变成 `float64`，大整数或小数写法可能被改写；项目内也有“不依赖通用 JSON 编码器 map 顺序”的既有约定。最终方案必须定义专用 `canonicalJSON`：

1. 用 `json.Decoder.UseNumber()` 解码，数字以 `json.Number` 保留原始字面量，禁止先转 `float64`；
2. 递归排序所有 JSON object 的 key；
3. 去无意义空白；
4. 数组分为两类：`data` 模型数组按 `model_name + 内容摘要` 排序后再指纹；`enable_groups` / `auto_groups` / `supported_endpoint_types` 等集合语义数组排序去重；有业务顺序的数组保持原顺序；
5. 存储仍保留一份按上述规则生成的**规范化原文**，指纹只由这份规范化原文计算；
6. `FetchedAt`、密钥、请求头、抓取耗时不进入规范化文档，也不进入指纹。

这样满足：key 顺序变化不触发、空白变化不触发、模型数组重排不误报、`owner_by` 变化触发、顶层 `group_ratio` 变化触发、未来新增任意字段变化触发。

### 4.2 UterRoute 原文机制的可复用边界

只读核查结论（`service/upstream_uterroute.go`、`service/uterroute_snapshot_history_tx.go`）：

- UterRoute 的 `UpstreamSnapshot.RawPayload` 保存的是**整份 provider response 原始字节**，`service/upstream_uterroute.go:1190` 写入；
- 该快照经 `SaveUterRouteUpstreamSnapshot` / `CommitUterRouteSnapshotAndHistory` 写入 options（`service/upstream_uterroute.go:1271`、`service/uterroute_snapshot_history_tx.go:19`），并与变更历史同事务提交；
- `UpstreamModelRecord.RawUpstream` 保存行级原文，并在 `service/upstream_uterroute.go:1748` 写入 `NormalizedPricing`；
- 但 `RawPayload` 是 UterRoute 专属、原始字节、未规范化，且 `UpstreamSnapshot` 的 typed 字段并不覆盖 xxapi 的 `vendors` / `group_display` / `supported_endpoint` 等全部顶层语义。

因此：
- **不能原样复用 `UpstreamSnapshot` 结构**作为 xxapi 的完全镜像载体；
- **可以复用其架构模式**：独立快照 + 原文保真 + 原子提交 + 变更历史；
- xxapi 应新增独立的 `UterAPIPricingDocumentSnapshot`（或等价命名），至少包含：provider、channel/credential 身份摘要、fetched_at、规范化的整份文档、顶层 typed 视图、文档指纹；并与价格行/变更记录在同一事务发布。

### 4.3 多密钥文档差异

xxapi 路径会按每个启用密钥抓取 `/api/pricing`，分组倍率要求多密钥一致，授权模型取各密钥 `enable_groups` 的交集（`service/uterapi_authorization.go:102/134`）。因此文档快照不能只存“第一份 payload”：

- 每份密钥对应一个按不可逆 credential fingerprint 标识的规范化文档快照；
- 任一密钥的文档语义变化都必须触发重新校验与重算；
- 分组倍率不一致 fail-closed，不用某一密钥的值覆盖其他密钥；
- 快照与错误日志不得出现明文密钥。


## 5. 无人值守同步闭环（复用现有链路）

| 环节 | 现有能力 | 真源 |
|---|---|---|
| 感知 | 1 分钟 tick | `service/uterapi_upstream_task.go:62` |
| 缓存 | 操作级非 TTL，每轮真抓上游 | `service/uterapi_upstream_cache.go` |
| 变更检测 | 全契约指纹 | `channelOfficialPriceFingerprintFull` |
| 原子发布 | 版本 CAS + 8 项检查集 | `CommitAutomaticPricingVersionWithOptions` |
| 发布后验证 | 契约 + 全目录完整性 | `AutoVerifyChannelPricingWithContext` |
| 失败闭环 | 不推进水位 + backoff + 自动重试 | `uterapi_upstream_task.go` |
| 规则复用 | 首次确认后指纹持续复用 | `ChannelPricingAppliedRuleKey` |

模型增删：上游新增模型只进快照不自动进在售列表；下架模型标 `needs_review` + 清自动售价，不删已选模型/历史价格行；仅 `schedule.Enabled=true` 且 `ModelListMode=upstream` 显式开启时自动增删。66/67 默认即为 upstream。

## 6. 严格验证结果

### 6.1 验证方法（实际执行）

- 全字段审计：`jq` 枚举 49 条模型字段与取值
- 变量核对：Python 提取全部表达式 token，与 `pkg/billingexpr/compile.go` 变量表比对
- 解析器验证：`GOWORK=off go test ./service -run 'TestXXAPISnapshotExpressionsProduceOfficialAndChannelTiers|TestXXAPIPricePreviewAppliesGroupRatioToOfficialAndImagePrices|TestXXAPIUnknownPriceShapeStaysUnpriced' -count=1 -v` → 3/3 PASS，exit 0
- 分组覆盖：Python 逐模型核对交集
- 自动链路核查：`grep` 审批/审核/version 快路径调用点

### 6.2 逐项结论

| 诉求 | 当前源码 | 按本方案实施后 | 证据 |
|---|---|---|---|
| 2 无人介入 | ✅ 满足 | ✅ 满足 | 默认 `ReviewMode=auto`、`ThresholdPercent=0`；`RequireRollbackApproval` 仅测试调用；无审批 API |
| 3 自动跟随 | ✅ 满足 | ✅ 满足 | 1 分钟 tick；操作级缓存；全契约指纹；66/67 默认随上游模型 |
| 1 完全镜像 | ❌ 不满足 | ✅ 满足（顶层元数据与 Banana 图片组已纳入） | 顶层 9 字段无落库位置；行级 `owner_by` 缺失；未来新增字段会被反序列化丢弃 |
| 4 最优化 | ❌ 不满足 | ✅ 满足 | 当前原始字节进指纹会伪变更；方案改为规范化文档单一判定源、无 version 快路径 |

注意：上表“实施后”是设计结论，不是当前代码验收结论。上一轮 3 个 Go 文件的改动已按用户授权回退；只有按 §7 实施并跑完 §11 测试矩阵后，才能把“实施后”改写为已验证状态。

### 6.3 验证中纠正的自身错误

- 最初称"6 个行级字段丢失"——精确核对 JSON tag 后实际只缺 `owner_by`，其余 12 个已由 `GenericPricingEntry` 覆盖。
- 最初主张加 `pricing_version` 快路径——`grep` 证实代码中本就不存在，且会引入第二判定源，已放弃。
- 上一轮把 `RawUpstream` 原始字节直接进指纹——经分析会产生伪变更，方向错误，需改为规范化。

## 7. 优化方案（满足全部四项）

实施顺序（三项范围问题已确认；本轮只更新方案，不实施代码）：

1. **先回退当前 3 个错误方向改动**，回到干净基线，避免在“原始字节入指纹”的地基上叠加。
2. **新增专用 `canonicalJSON`**：`UseNumber`、递归 key 排序、集合数组稳定化、`data` 按模型身份稳定化；加单元测试锁住 key 顺序 / 空白 / 数组重排 / 数字精度 / 新增字段五类变化。
3. **升级通用 payload 读取器**：`parseGenericPricingPayload` 一次读取同时产出 typed view、行级规范化原文、文档级规范化原文与文档指纹；所有 xxapi 抓取入口必须走该读取器，`FetchGenericUpstreamPricing` 等旁路不能漏。
4. **新增 xxapi 文档快照**：参考 UterRoute 的“快照 + 原文 + 原子提交”模式，新增独立 option/结构保存整份规范化文档、顶层 typed 字段与文档指纹；按 provider + 不可逆 credential fingerprint 隔离，多密钥任一变化都能触发重算。
5. **行级无损落库**：`ChannelOfficialPricing.RawUpstream` 保存规范化行级原文；`official_pricing` 与 `normalized_pricing` 两份 JSON 都携带该行原文，避免只在一个副本里保留。
6. **单一判定源**：变更指纹只由“规范化行级原文 + 文档指纹”计算，不加入 `pricing_version` 快路径；`FetchedAt` 不进指纹；同一函数同时回答“有无变化”和“变了什么”，不再维护第二个版本判定源。
7. **原子发布**：文档快照、价格行、变更历史在同一事务提交；失败不推进水位，靠现有 backoff 自动重试。
8. **分组倍率规则**：type 64 直接查 `group_ratio[分组]` 并校验多 key 一致（`auto_groups ∩ enable_groups` 是 UterRoute type 65 的规则，xxapi 的 `auto_groups` 为空，不可套用）。
9. **按次字段优先级**：`billing_expr` > `model_price` > `model_ratio` 派生，禁止双价并存。
10. **替换声明**：`description` 存 `declared_serving_model`，仅用于展示过滤，不参与价格生成。

修正后预期：① ✅ ② ✅ ③ ✅ ④ ✅。这里的“最优化”含义是：一个规范化真源、一个判定函数、一条发布事务；不是减少必要字段。

## 8. 上一轮代码改动处置结果

上一轮按“修复这两个问题”指令改过 3 个文件，`GOWORK=off go build ./service/` 曾通过（exit 0），但测试未跑即被叫停。用户确认后已按授权回退：

| 文件 | 原改动 | 问题 | 处置 |
|---|---|---|---|
| `service/generic_upstream_pricing.go` | `GenericPricingEntry` 加 `RawUpstream json:"-"`；新增 `parseGenericPricingPayload`；`genericOfficialPricing` 写入原文 | 只保留行级原文，不含顶层；原始字节未规范化 | 已回退至 HEAD |
| `service/uterapi_catalog.go` | 解析入口改用 `parseGenericPricingPayload` | 单独看方向正确，但依赖的上游改动方向错误 | 已回退至 HEAD |
| `service/uterroute_upstream_task.go` | 指纹纳入 `RawUpstream` 原始字节 | **方向错误**：会产生伪变更 | 已回退至 HEAD |

备份位置：`/tmp/uter-xxapi-revert.qbZSu7`（`before.patch` 与三个文件副本），仅用于审计恢复。
`git diff --exit-code -- <三文件>` 退出码 0，确认无残留差异；后续按 §7 重新实施。

工作区同时存在其他并发会话改动（`controller`、`web`、`VERSION`、`.uap/state` 等）。本方案不触碰、不回退、不提交这些文件；后续实施时必须逐文件 `git diff` 复核，禁止 `git add -A`。

## 9. 用户已确认事项（2026-12-09 14:25）

1. 回退 3 个 Go 文件：同意；已执行，见 §8。
2. 顶层元数据纳入完全镜像：确认。`group_ratio`、`group_display`、`usable_group`、`vendors`、`supported_endpoint`、`auto_groups` 以及未来新增顶层字段都必须进入文档级规范化快照与变更检测。
3. Banana 图片组 3 个 gemini 系图像模型：确认纳入优特-GPT，见 §1.4。

以上三项已固化为本方案约束，不再作为待确认项。

## 10. 证据清单

| 主题 | 位置 |
|---|---|
| 上游快照 | `service/testdata/xxapi-pricing-snapshot-20261125.json` |
| 充值成本率默认值 | `setting/operation_setting/payment_setting.go:262` |
| 唯一换算函数 | `service/uterapi_credit_exchange_rate.go#UterAPICreditUSDToRealUSDFactor` |
| 全契约指纹 | `service/uterroute_upstream_task.go:624` |
| 分组一致性校验 | `service/uterapi_authorization.go:173` |
| 自动同步任务 | `service/uterapi_upstream_task.go:62` |
| 账单归一化 SOP | `docs-dev/channel/UPSTREAM-BILLING-CREDIT-USD-SOP.md` |
| 历史对账报告 | `docs-dev/xxapi-billing-reconciliation-2026-12-02.md` |
| UterRoute 原文快照模式 | `service/upstream_uterroute.go:919/935/1190/1271`、`service/uterroute_snapshot_history_tx.go:19` |
| 指纹稳定化既有约定 | `service/uterroute_pricing_version.go:296-390` |

## 11. 实施前锁定的测试矩阵

用户确认方案后，必须先补测试再改生产逻辑；禁止只补单条复现：

| 类别 | 必测用例 | 通过标准 |
|---|---|---|
| 文档无损 | 49 条快照全量解析；顶层 9 字段、行级 13 字段、未知字段均可在快照中找到 | 任一字段缺失即 FAIL |
| 行级原文 | `owner_by`、`gpt-6-astra` 行级 `pricing_version`、`gpt-image-2.5` 双价格字段保留 | 原文逐字段可回读 |
| 规范化 | key 顺序变化、空白变化、`data` 数组重排不触发；新增未知字段触发 | 指纹断言精确，不用“调用过”代替 |
| 数字稳定 | 大整数、小数写法、`UseNumber` 保留原始字面量 | 不因 float64 改写产生伪变更 |
| 多密钥 | 两密钥分组倍率一致 + 授权交集；不一致 fail-closed；任一密钥文档变化触发 | 不按单密钥猜价 |
| 自动链路 | 首次确认后规则复用、`ReviewMode=auto`、失败 backoff、水位不提前推进 | 无人工审批 API 可调用 |
| 发布原子性 | 文档快照 / 价格行 / 变更历史一次事务提交；失败无半态 | 回滚后可重放 |
| 门禁 | `go test ./service ./model ./controller` 与相关前端价格测试 | 全绿，无删测试、无放宽断言 |

---

## 12. 实施状态（2026-12-10 核查更新）

**状态：PARTIALLY_VERIFIED（代码已实施并测试；未取得 FULLY_VERIFIED 证据）**

| 项 | 状态 | 证据 |
|---|---|---|
| §7 规范化 JSON / 文档快照 / 行级无损 / 多密钥 fail-closed | 已实现 | `service/xxapi_pricing_mirror.go`、`service/generic_upstream_pricing.go`；`TestXXAPIMirror*` 全通过 |
| §7.6 单一判定源（顶层 group_ratio/vendors 变化触发重算） | 已修复 | `xxapiDocumentDigestKey` 混入 `recordDigests`（`service/uterapi_catalog.go`）；`TestXXAPIDocumentDigestKeyCoversTopLevelOnlyChange` 精确断言；`go test ./service/ -count=1` exit 0 |
| §5 无人值守同步 | 已实现 | 1 分钟 tick、全契约指纹、版本 CAS、backoff 复用现有链路 |
| §11 门禁矩阵 | 已执行 | `go test ./service/ ./model/ ./controller/` 通过（model 包另有并发会话图标用例失败，与本方案无关） |
| 线上真实同步回放 | 未执行 | 未在隔离环境做端到端真实上游抓取→发布→对账 |

判定说明：`xxapiDocumentFingerprintChanged` 保持仅测试使用，生产判同统一走 `recordDigest + documentDigest` 单一源；接入该函数会形成第二个判定源，违反 §7.6，故不接入。

原状态记录（2026-12-09）：三项范围决策已确认；3 个 Go 文件已回退；方案待实施。本轮已按 §7 实施代码并跑定向测试，但未宣称完全落地。

---

## 13. 2026-12-10 六价命名与镜像层映射（最终口径）

用户 2026-12-10 重新裁决三品牌六价名称与计算链，§1.5 与 §3 的历史换算描述作废。本方案的 L1/L2 镜像层仍然有效，但与新六价的映射关系固定如下：

| 六价新名称 | 对应本方案层 | 计算口径 | 字段 |
|---|---|---|---|
| ①官网原价 | 上游之外 | 厂商官网直接获取，仅展示 | `Tiers` |
| ②渠道原价 | L1 目录标价 | `billing_expr` 首档系数原值；不含 `group_ratio`、成本率、汇率 | `CardOriginalPrice` / `CardOriginalTiers` |
| ③优特原价 | L1 的展示身份 | 恒等于②，不计算成本率与汇率 | `ChannelOriginalPrice` |
| ④渠道售价 | L2 的纯汇率换算 | `L2 ÷ USD汇率`，不再乘充值成本率 | `ChannelPrice` / `ChannelPriceTiers` |
| ⑤优特进价 | 原 L3 落地成本 | `L2 × 充值成本率 ÷ USD汇率`，等价于 `④ × 充值成本率` | `PurchasePricing` |
| ⑥优特售价 | L4 对外售价 | 定价规则产物，中继扣款唯一价格 | `InternalPricing` |

> **2026-12-11 Uter-Router 修正**：上表 ④/⑤ 的相对关系仅适用于 Uter-API / Uter-Claude / Uter-GPT
> （L2 为 credit dollars 面值，④=L2÷USD汇率）。Uter-Router 的 Dreamrouter 上游本身就是真实美元：
> ④=L2×group_ratio（不除汇率），⑤=④×充值成本率÷USD汇率；禁止把两套相对公式混用。

裁决红线：

- 充值成本率只允许出现在⑤；②、③、④不得再乘 `1.0304` / `6.886` 等 provider 成本率。
- L1/L2 结构化镜像层与文档指纹、规范化快照、原文保真链路不变；改名只调整派生层对外命名与换算落点，不削弱无损镜像。
- legacy `uterapi` 保持旧计算口径；`uterclaude` / `utergpt` 统一新口径；`uterroute` 按 2026-12-11 裁决使用真实美元例外口径（见上方修正说明）。
- 七语言文案统一为：官网原价 / 渠道原价 / 优特原价 / 渠道售价 / 优特进价 / 优特售价；其中渠道设置价格预览只展示官网原价、渠道原价、优特原价、渠道售价、优特进价与折扣比例，优特售价不进入预览表（仍是计费契约）。
