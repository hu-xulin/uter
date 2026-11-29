# PROVIDER PRICING DATA AUDIT — Uter Route / 阿里百炼 / Uter.api

- 审计基线：`0c5368177` + 本轮未提交整改（main，无分支）
- 审计日期：2026-11-22
- 数据来源：真实上游接口 + 本地 `one-api.db` 只读查询
- 结论：**PARTIALLY_VERIFIED**；发现并修复多项计价口径问题，仍有需人工审批的数据库状态

## 1. UterRoute

真实请求：`/api/pricing` 成功。

| 指标 | 结果 |
|---|---|
| 上游模型 | 86 |
| 折扣组 | 44，组覆盖 6 |
| 渠道 32 记录 | 86（含补入的 MiniMax-H3 / H3-Max） |
| 上游可执行自动价 | 54（46 表达式 + 8 绝对价） |
| 待审核/不可计费 | 32（24 RATIO_ONLY + 8 HISTORICAL_SNAPSHOT） |
| 内部价执行失败 | 0 |

发现与修复：

1. **多档表达式被压平**：原解析只保留首个 `p/c/cr` 系数。现完整保留表达式，
   折扣以 `fixed()` 内缩放或整体乘数方式应用，所有档位参与计费。
2. **待审核仍可计费**：`NeedsReview=true` 时不再返回内部售价；
   `UpsertChannelOfficialPricing` 统一硬门禁，review 行不会被置为 `configured`。
3. **倍率语义**：`RATIO_ONLY`/`HISTORICAL_SNAPSHOT` 不再自动生成售价；
   记录 `PriceKind` 与 `RatioBasis`，仅作参考。
4. **模型元数据**：8 个缺失，自动补全成功 2 个；`seedance-2.0*` 等 6 个
   上游目录暂无资料，保留缺失，不伪造描述。
5. **视频分辨率漏计费**：任务表达式里的 `param("resolution")` 原先只读请求
   Body，读不到插件上报的用量事实，2K 请求会落到 768p 档少收。现在 `param()`
   在 Body 缺失时回退到 `RequestInput.Usage`，H3 2K 十秒从 0.3731 修正为
   0.5970 USD。

## 2. 阿里百炼

真实请求：渠道 31 的 `/api/v1/models` 分页成功。

| 指标 | 结果 |
|---|---|
| 上游目录 | 275 模型，266 有价格，940 条参考价 |
| 区域 | cn-beijing |
| 渠道 31 模型 | 23 |
| 新解析记录 | 17（6 个渠道模型未在目录中匹配） |
| 可生成内部价 | 15 |
| 待审核 | 2（多个 cache read / cache creation 价格冲突） |
| 内部价执行失败 | 0 |
| 渠道元数据缺失 | 0 |
| 库内历史遗留行 | 158（其中 136 行不在当前渠道模型列表，保留历史） |

发现与修复：

1. 补充 `dashscope-us.aliyuncs.com` → `us-east-1`；未知区域不再默认北京，
   返回 UNSPECIFIED 并阻止价格记录生成。
2. 未知区域不再推断币种。
3. 缺失 Output 价格不再写 0：chat 模型保持待审核；TTS/embedding/图片等无
   output 维度的模型按 N/A 处理。
4. 同一维度存在多个不同缓存价格时不再取第一条，直接阻止自动播种。
5. `PriceKind` 标记为 `CHANNEL_QUOTE`，不与官方绝对价混用。

## 3. Uter.api

- 公开 `https://<upstream-host>/api/pricing` 在无鉴权下返回 **404**。
- 仓库无 Uter.api 密钥，创建渠道、模型发现、分组价格同步无法做真实调用，
  标记 **BLOCKED（缺少授权密钥）**。
- 表达式/倍率解析已用确定性 fixture 覆盖：
  - QuotaPerUnit 250000/500000/1000000 → ratio 1 分别为 $4/$2/$1。
  - 无 QuotaPerUnit → `RATIO_ONLY` + `RATIO_BASIS_UNKNOWN`，不生成美元价。
  - 双密钥创建、分组倍率、表达式同步测试通过。

## 4. 数据库硬门禁迁移（已执行）

预览：98 行 `needs_review=true` 且内部价非空、状态 `configured`。
其中 Uter Route 76 行来源为 `batch`（运营批量价），百炼 22 行为
`bailian-channel` 自动价。

执行：

1. 备份：`/tmp/one-api-before-review-gate-20261122-163601.db`。
2. `EnforcePricingReviewGate` 只清理自动来源：首次 22 行，旧进程回写后再次 20 行。
3. 百炼重新同步：清理 131 条过期自动价，写入 17 条官方记录，播种 21 条售价。
4. 修复后台任务 `AutoConfigureBailianPrices` 使用 nil 模型列表导致为已下架模型
   重新播种的问题，并清理不在当前渠道模型列表中的自动售价。
5. 重建并重启后端后复核：渠道 31 稳定 21 条内部价，不再被旧价格回写。

`batch`/人工价格按策略保留，不因官方 review 标记被暂停；自动来源价格
不得在 review 状态下计费。

复核：

| channel | 内部价 | 可计费 | 执行失败 |
|---|---|---|---|
| 31 百炼 | 21 | 15 | 0 |
| 32 Uter Route | 86（84 条批量价 + 2 条 H3 自动表达式 自动表达式；官方 46 表达式 + 8 绝对价已刷新） | 86 | 0 |
| 33 Apiko | 52 | 52 | 0（fixed 表达式在任务路径可执行） |

百炼 6 条内部价对应模型已不在上游目录，生命周期为 DISABLED，不计费。
数据库中已无 `bailian-`/`uterroute-` 自动价同时处于 review + configured。

## 5. 计费一致性

实际运行日志（2026-11-22 17:53）显示三家渠道均完成真实 Token 请求并按渠道价扣费：

| channel | 模型 | quota | 关键快照 |
|---|---|---|---|
| 31 百炼 | deepseek-v4.1-flash-1017 | 14 | CNY / FX 6.69 / tiered_expr / peak:Default |
| 32 Uter Route | claude-fable-5 | 290 | USD / ratio 3.3 / completion 5 / cache 0.1 |
| 33 Apiko | claude-fable-5 | 121 | USD / tiered_expr / base |

- 52 个 Uter Route 可执行内部价、15 个百炼内部价均通过确定性用量执行，
  无零额度/异常值。
- 任务/退款/重复回调的计费合同测试通过（`go test ./model ./service ./controller`）。
- 页面展示、数据库归一化价与内部售价来自同一 `NormalizedPricing`；
  实际扣费由 `ResolveEffectiveChannelPricingFor` 读取同一版本。

## 6. 未完成/外部受限

- Uter.api 真实创建与同步：缺少密钥（公开 `/api/pricing` 无鉴权返回 404）。
- Uter Route 6 个 seedance 模型：上游无元数据。
- 百炼推理服务过滤是否需覆盖 `alibaba-cloud-modelstudio`：需官方接口确认，
  未擅自扩大过滤条件。

## 7. 全自动维护（无需人工介入）

- 未显式配置同步计划的渠道按默认周期自动运行（模型/官方价 24h，失败指数退避）。
  只有管理员显式关闭计划（`Enabled=false`）才跳过。
- UterRoute、New API 兼容、Apiko：同步时自动把上游新模型加入渠道模型列表；
  UterRoute/Bailian 自动播种缺失的销售价，人工/批量价永不覆盖。
- 每次同步结束自动执行 `AutoVerifyChannelPricing`：运行全部可执行表达式，
  报告写入 `ChannelPricingAutoVerify:<channel>` option；失败规则写入系统日志。
- fixed 图片/任务表达式按 relay 实际请求路径校验，不再被 tiered token 校验误判。
- 上游失败按 1/2/4…60 分钟退避，避免无效重试刷屏；成功即清除退避。
- 自动价格处于 review 状态时仍由硬门禁阻止计费，不需要人工点击审核即可保证安全。
- Uter.api 在提供密钥后自动沿用同一套模型发现、分组价格同步与自动校对流程。

## 8. 官方价来源覆盖复核（2026-11-30，HEAD `d3b29c7ee`）

对官方 provider 页面的取价能力做实测复核，区分两种不同的抓取层次，避免把"已实现"误报成"未实现"。

### 8.1 聚合定价页（每厂商一页列出全部模型）

已全部实现，全部 14 个官方 provider 在 `service/vendor_official_pricing.go` 的 `vendorOfficialSources` 中登记，各自有解析函数（`service/vendor_official_pricing_parsers.go`）。2026-11-30 实测页面可达性：

| 厂商 | 实测 URL | HTTP | 返回形态 | 解析器 | 状态 |
| --- | --- | --- | --- | --- | --- |
| Alibaba CN | `help.aliyun.com/zh/model-studio/model-pricing.md` | 200 | 真 Markdown | `fetchAlibabaOfficialReference` | 已实现 |
| DeepSeek | `api-docs.deepseek.com/quick_start/pricing.md` | 200 | 真 Markdown | `fetchDeepSeekOfficialReference` | 已实现 |
| Moonshot/Kimi | `platform.kimi.com/docs/pricing/chat.md` | 200 | 真 Markdown | `fetchKimiOfficialReference` | 已实现 |
| MiniMax | `platform.minimax.io/docs/pricing/overview.md` | 200 | 真 Markdown | `fetchMinimaxOfficialReference` | 已实现 |
| Z.AI | `docs.z.ai/guides/overview/pricing.md` | 200 | 真 Markdown | `fetchZaiOfficialReference` | 已实现 |
| StepFun | `platform.stepfun.com/docs/zh/guides/pricing/details.md` | 200 | 真 Markdown | `fetchStepFunOfficialReference` | 已实现 |
| Anthropic / OpenAI / Gemini | 各自 pricing 页 | 200 | Markdown | `fetchMarkdownTableOfficialReference` / `fetchGeminiOfficialReference` | 已实现 |
| Alibaba Intl / ByteDance / Meta / AntLing / Tencent | 各自定价页 | 200 / 超时 | HTML / JS challenge | `fetchMarkdownTableOfficialReference` | 已实现，页面为非静态渲染 |

`fetchOfficialPricingDocument` 在 HTML URL 上先探测同名 `.md`，只有响应确为 Markdown 才采用，否则回退原页面，避免把 404/HTML 当价格表解析。

### 8.2 逐模型详情页（按具体模型名进入其 overview 页取完整维度）

仅 Anthropic / OpenAI / Gemini 三家文档站提供这种结构，已实现（`vendorDetailProfiles` + `collectVendorModelDetailReferences`）。用户举例的 `platform.claude.com/docs/en/models/fable-5-2/overview` 已有夹具测试 `vendor_model_detail_test.go`。

其余厂商实测**没有逐模型详情页结构**，因此没有可实现的抓取目标：

- MiniMax：`/docs/pricing/models/text.md` 返回 `Page Not Found`；`llms.txt` 只列聚合定价页与模型介绍页，无 per-model 定价页。
- Kimi：`llms.txt` 的价格项只有 `pricing/chat.md`、`pricing/batch.md` 等聚合页；`models.md` 是模型清单而非定价详情。
- DeepSeek：`api/list-models.md` 是模型清单（API 元数据，无价格），价格集中在 `quick_start/pricing.md` 单页。
- Alibaba / Z.AI / StepFun：价格在单个聚合页按小节列出，无独立 per-model 定价 URL。
- ByteDance / Meta / AntLing / Tencent：`.md` 返回 HTML/JS challenge，属用户明确豁免的非静态页。

结论：第 4 项要求的"按具体模型名进入详情页"在存在该结构的站点上已全部实现；无该结构的站点由 8.1 的聚合页解析覆盖全面价格。不新增无效 profile（否则只会抓到 404/HTML）。

### 8.3 状态更正

第 7 节"UterRoute、New API 兼容、Apiko：同步时自动把上游新模型加入渠道模型列表"已被手动选择红线取代。当前行为见 `docs/audits/UTER-MANUAL-MODEL-SELECTION-BOUNDARY-20261129.md`：已有模型列表即绝对边界，自动同步只更新已选模型的价格/状态，不扩大或缩小列表。

## 9. 官方价打折 / 渠道价加价的处理方案（2026-11-30）

针对"有的模型按官方价打折、有的按渠道价加价，官网/Models.dev/LiteLLM 价是否要写进渠道计费行"的问题，结论与依据如下。

### 9.1 官方价打折与渠道价加价已由同一套规则引擎支持

`service/channel_batch_pricing.go` 的 `BatchPricingOptions` 已提供三种基准与七种模式，可组合出两类销售策略：

- 按官方价打折：`basis=official` + `mode=discount` / `multiply`（如 0.8 表示八折）。
- 按渠道价加价：`basis=channel` + `mode=markup` / `add`（如 0.1 表示加价 10%）。
- 混合场景（同一渠道不同模型）：用 `scope=models` 与 `selected_models` 分两组，分别为官方价组与渠道价组保存规则；`manualBatchPricingOptions` 会把规则限制在所选模型上，不越界。

批量规则来自渠道创建/编辑面板保存的 `channels.settings.batch_pricing_config`，自动同步通过 `ScheduledBatchPricingOptions` 读取，价格变化时按同一规则重算销售价；手工填写的单模型价由 `manualModelPrice` 保护，不被覆盖。

### 9.2 官网/Models.dev/LiteLLM 价不需要写入渠道计费价格行

- 官网价（厂商官网、Models.dev、LiteLLM）进入 `resolveOfficialPrices`，是**展示层的划线参考价**，用于折扣角标；它按来源优先级 first-wins 合成，不允许跨源拼接维度。
- 渠道计费行的官方基准来自**该渠道抓取到的官方价**：百炼帮助中心价写入 `NormalizedPricing.Tiers`（`PriceKind=OFFICIAL_LIST`），UterRoute 上游官方基准按同样形状落库。`resolveBatchBasePrice` 在 `basis=official` 时读取这些 `Tiers`，因此"按官网价打折"在渠道层已成立，无需把展示层参考价写进计费行。
- 把展示层参考价接入计费会触发 `REFERENCE_PRICE_BILLING_NOT_AUTHORIZED` 门禁：比值推导价、历史快照等不是厂商公布的决定价，直接计费会发布猜测价格。该门禁属于既定红线，本轮不改。

### 9.3 百炼渠道的一个界面约束（需运营知晓，未改代码）

`web/src/features/channels/components/channel-pricing-panel.tsx` 在识别到百炼 base_url 时，强制把基准切到 `channel` 并禁用 `official` 选项。后端并没有禁用百炼的 `official` 基准（`resolveBatchBasePrice` 明确接受 `OFFICIAL_LIST`），因此"百炼按官方价打折"在后端可行、界面被隐藏。是否放开该选项属于产品交互变更，需用户明确授权后再改，本轮保持原状。
