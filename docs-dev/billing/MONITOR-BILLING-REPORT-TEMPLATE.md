# Uter.api 渠道管理-监测计费、账单与毛利率测试报告样板 v1.0（已审核）

> **适用范围：本样板只适用于由 Uter.api 创建的渠道。** 识别口径：`channel.type=64`、`base_url` 指向 `xxapi.ai`、价格源 `uterapi:/api/pricing`。Uter Route 创建的渠道后续另建独立报告样板，禁止混用。
>
> 状态：已审核，允许执行。后续“指定 Uter.api 渠道 + 指定模型/全部模型 → 管理-监测 → 计费/账单/毛利率验证”均按本样板生成报告。
>
> 语言：本报告为 `.md` 文档，只保留中文版；多语言要求只适用于 Uter 前后端 UI 文案。
>
> 参考结构：采用软件测试报告通行结构（测试摘要、范围、环境、执行、结果、偏差、结论、附件），结合 Uter.api 实际的四级证据链、方案 B 覆盖策略、管理-监测评分维度和正交门禁。本样板不声称通过任何外部标准认证。
>
> 权威依据：`docs-dev/billing/BILLING-TEST-SOP.md`（Uter.api 渠道 SOP，尤其第 14、15、16 节）、`AGENTS.md`、`.agents/context/PROJECT-CONTEXT.md`、`.uap/README.md`。

---

## 0. 文档控制

| 项 | 填写 |
|---|---|
| 报告编号 | `{{REPORT_DOC_ID}}` |
| 报告版本 | `v1.0（按已审核样板生成）` |
| 生成时间 | `{{YYYY-MM-DD HH:MM:SS +08:00}}` |
| 生成人 / AI 会话 | `{{姓名 / 会话标识}}` |
| 样板审核人 | `用户已审核` |
| 关联监测任务 ID | `{{TASK_ID}}` |
| 被测渠道 | `{{CHANNEL_ID}} / {{CHANNEL_NAME}} / type=64（Uter.api）/ status={{STATUS}}` |
| 渠道族校验 | `base_url` 指向 `xxapi.ai` 且价格源为 `uterapi:/api/pricing`；不符合则停止，改用对应渠道族 SOP/样板 |
| 用户指定范围 | `单模型：{{MODEL}}` 或 `全部模型：{{N}} 个` |
| 执行深度 | `standard / full` |
| 本次是否真实扣费 | `是 / 否` |
| 最终状态 | `FULLY_VERIFIED / PARTIALLY_VERIFIED / IMPLEMENTED_NOT_VERIFIED / BLOCKED / FAILED` |
| 证据批次 / 运行 ID | `{{RUN_ID}}` |
| 数据库备份 | `{{/tmp/one-api-before-xxx-YYYYMMDD.db，0600}}` |

**状态说明**：`FULLY_VERIFIED` 只允许在证据完整且命令退出码真实为 0 时使用；`BLOCKED` 必须写清 `AUTHORIZATION_REQUIRED` / `ENVIRONMENT_UNAVAILABLE` / `NOT_PROVEN` 之一；不得把 `PARTIALLY_VERIFIED` 升级为 `FULLY_VERIFIED`。

---

## 1. 测试摘要

### 1.1 一句话结论

> 本次对渠道 `{{CHANNEL_ID}}` 的 `{{范围}}` 执行管理-监测计费测试，`{{成功/部分成功/阻断}}`；共 `{{N}}` 个模型形成 `{{M}}` 次可闭合计费腿，其中 `{{K}}` 次四级链闭合；实际毛利率 `{{百分比或不可计算}}`。

### 1.2 核心结果总览

| 指标 | 结果 | 证据来源 |
|---|---:|---|
| 用户指定模型数 | `{{N}}` | 任务 scope / API 请求体 |
| 实际执行模型数 | `{{N}}` | `upstream_monitor_reports` |
| 形成 `full_chain matched` 的请求数 | `{{M}}` | `billing.mode`、`billing.status` |
| 四级链 `fully_verified=true` 的请求数 | `{{K}}` | `billing.verification.fully_verified` |
| 发票 `MATCHED` 行数 | `{{K}}` | `upstream_billing_invoices.rows` |
| 总收入（USD） | `{{公式生成}}` | `logs.quota / quota_per_unit` |
| 总成本（USD） | `{{公式生成}}` | `billing_cost_breakdowns.amount_usd` |
| 总毛利（USD） | `{{公式生成}}` | 收入 − 成本 |
| 综合毛利率 | `{{公式生成}}` | 毛利 / 收入 |
| `usage_anomaly=true` 次数 | `{{N}}` | `metrics.usage_anomaly` |
| 正交门禁未闭合数 | `{{N}}` | 资金隔离 / 成本授权 / 价格条件声明 |
| 最终状态 | `{{状态}}` | 本报告第 14 节 |

### 1.3 与用户诉求的对应关系

| 用户诉求 | 本次是否完成 | 证据章节 |
|---|---|---|
| 指定渠道与模型范围 | `是/否` | 第 2 节 |
| 按 SOP 执行 | `是/否` | 第 3、4 节 |
| 按不同模型类型 token 规则执行 | `是/否/部分` | 第 5 节 |
| 验证计费准确性 | `是/否` | 第 7、8 节 |
| 验证账单闭合 | `是/否` | 第 8.5 节 |
| 计算毛利率 | `是/否/不可计算` | 第 9 节 |
| 给出详细报告 | `是` | 全文 |

---

## 2. 测试目标与范围

### 2.1 测试目标

1. 验证指定渠道下指定模型在管理-监测中的连通性、可用性、基础对话、计费对账是否符合 SOP。
2. 验证同一下游请求能否产生 Uter 网关计费腿、冻结价格快照、采购成本行与供应商账单行。
3. 计算并披露真实收入、成本、毛利与毛利率。
4. 按模型类型验证 token 调用量规则是否得到执行。
5. 记录所有失败、阻断、异常与未闭合门禁，不用更高分或更多调用替代证据。

### 2.2 范围边界

| 项 | 本次范围 |
|---|---|
| 渠道 | `{{CHANNEL_ID}}` |
| 任务 | `{{TASK_ID}}` |
| 模型 | `{{单模型或全部模型列表}}` |
| 分组 | `{{default / Claude-kiro / 其他}}` |
| 深度 | `{{standard / full}}` |
| 允许付费 | `是 / 否`，授权人 `{{姓名}}` |
| 禁止事项 | 不越界运行范围外模型；不为补账单 force 重跑；不回显密钥；不改价、不绕过授权 |

### 2.3 覆盖策略

按 SOP 第 15 节方案 B 执行：

| 层级 | 覆盖范围 | 目标 | 本次结果 |
|---|---|---|---|
| L1 轻量覆盖 | 所有选中模型 | 可用性、最小生成/任务提交 | `{{结果}}` |
| L2 代表 full_chain | 每类代表模型 | 证明该类可在 Uter 网关计费 | `{{结果}}` |
| L3 发票闭合 | 每个 L2 代表 | 同请求发票行 + reverify | `{{结果}}` |

> 若用户明确要求每个模型都做 full_chain，必须在第 2.4 节记录额外授权与预算；否则不得把“未做 full_chain 的轻量覆盖模型”写成计费失败。

### 2.4 用户授权记录

| 授权项 | 内容 | 状态 |
|---|---|---|
| 授权时间 | `{{时间}}` | `已确认` |
| 授权渠道与模型 | `{{范围}}` | `已确认` |
| 是否允许真实扣费 | `是/否` | `已确认` |
| 是否允许 force 重跑 | `默认否；例外需单独授权` | `已确认` |
| 是否允许重启服务 / 改配置 | `默认否；例外需单独授权` | `已确认` |
| 是否允许导入发票行 | `是/否` | `已确认` |

---

## 3. 执行依据与判定口径

### 3.1 文档依据

| 依据 | 用途 |
|---|---|
| `docs-dev/billing/BILLING-TEST-SOP.md` 第 0–12 节 | Uter.api 渠道计费根因、四级链、usage 语义、发票容差、失败模式库 |
| SOP 第 13 节 | 发票行身份字段、request_id 与 billing_line_id 分工 |
| SOP 第 14 节 | 管理-监测 FULL_VERIFIED 标准流程 |
| SOP 第 15 节 | 方案 B 三层覆盖 |
| SOP 第 16 节 | 不同模型类型 token 调用量实现真值 |
| `AGENTS.md` / `.uap/README.md` | 授权、证据、状态口径与红线 |

### 3.2 固定财务公式

| 项 | 公式 | 唯一真源 |
|---|---|---|
| 收入 | `logs.quota / quota_per_unit` | `logs.quota`、`billing_price_snapshots.quota_per_unit` |
| 成本 | `sum(billing_cost_breakdowns.amount_usd)` | 同 request_id 成本行 |
| 利润 | `收入 − 成本` | 数据库字段计算 |
| 毛利率 | `利润 / 收入 × 100%` | 数据库字段计算 |
| 额度美元归一 | `额度美元 × 充值成本率 ÷ USDExchangeRate` | Uter.api / xxapi 渠道族配置 |
| 理论 quota | `theoreticalQuotaDetailedWithSemantic` | 冻结五要素唯一契约 |

**禁止**：用 `prompt_tokens × input 单价` 估算成本；手工复制合计；用官方价当真实成本；把未验证成本行算入已验证毛利率。

### 3.3 状态判定

| 状态 | 含义 |
|---|---|
| `FULLY_VERIFIED` | 同一请求四级链全 VERIFIED，且门禁、命令、证据齐备 |
| `PARTIALLY_VERIFIED` | 有部分真实证据，但四级链或账户级证据未闭合 |
| `IMPLEMENTED_NOT_VERIFIED` | 代码/配置已改，但缺少真实运行证据 |
| `BLOCKED` | 缺授权、环境不可用、密钥/预算不满足或存在红线 |
| `FAILED` | 真实执行后断言失败或发现缺陷 |

---

## 4. 执行前检查（Preflight）

| # | 检查项 | 状态 | 证据 |
|---|---|---|---|
| 1 | 用户授权范围明确 | `PASS/BLOCKED` | `{{授权记录}}` |
| 2 | 运行二进制包含修复符号 | `PASS/BLOCKED` | `strings` + PID + launchd mtime |
| 3 | 自动扣费关闭 | `PASS/BLOCKED` | `monitor_setting.auto_test_channel_enabled=false` |
| 4 | 无 `channel_test` 并发任务 | `PASS/BLOCKED` | `system_tasks` / `logs.token_name` |
| 5 | billing probe token 已配置且非掩码 | `PASS/BLOCKED` | 只记录存在性，不回显 |
| 6 | 模型 scope 仅含授权范围 | `PASS/BLOCKED` | API 请求体 |
| 7 | 数据库已备份且权限 0600 | `PASS/BLOCKED` | `{{备份路径}}` |
| 8 | 预算字段与累计额度有效 | `PASS/BLOCKED` | `ProbeCostAuthorization` |
| 9 | 价格维度残缺项已识别 | `PASS/BLOCKED` | 官方价缓存快照 |
| 10 | 上游模型可用性与 pin token 匹配 | `PASS/BLOCKED` | 模型列表 + 渠道绑定结果 |

任一 `BLOCKED` 必须停止真实扣费，不得“先跑再说”。

---

## 5. token 调用量规则执行报告

### 5.1 模型分类与分类依据

| 模型 | 分类 | 识别标记 | 平台别名 | 上游真实模型 | 分类是否正确 |
|---|---|---|---|---|---|
| `{{MODEL}}` | `文本/视觉chat/图片/视频/音频/embedding` | `{{marker}}` | `{{alias}}` | `{{upstream_model}}` | `是/否` |

分类优先级：视频 → 音频 → embedding → 图片任务 → 视觉 chat → 裸 `image` → 文本；别名与上游真实模型任一为任务型时，任务型优先。

### 5.2 固定 token profile 执行情况

| 模型 | 深度 | 类型 | 主 chat prompt | 主 chat max_tokens | 实际直接 chat 次数 | 预算分母 | 是否符合 SOP 16 |
|---|---|---|---|---:|---:|---:|---|
| `{{MODEL}}` | `{{standard/full}}` | `{{类型}}` | `combined/chat/只回复OK。` | `{{128/256/16}}` | `{{2/13/任务探针}}` | `{{4/13}}` | `是/否` |

必须区分：

- `probeExpectedCalls(standard)=4`、`full=13` 是预算分摊/展示分母；
- 实际直接上游 chat 请求：standard 为 2 次（主 chat + 注入，数学合并），full 为 13 次（含 3 次限流并发）；
- 经 Uter 计费腿是独立请求，不与直连探针逐维硬比。

### 5.3 各探针执行明细

| 探针 | 是否适用 | max_tokens | 真实请求数 | 跳过原因 | 备注 |
|---|---|---:|---:|---|---|
| 主 chat | 是 | `128/256` | `1` | — | standard combined / full 独立 |
| 数学 | standard 合并 / full 独立 | `0/32` | `0/1` | `{{未产出数字则 skipped}}` | 合并失败不等于推理差 |
| JSON 模式 | 仅 full | `32` | `{{0/1}}` | `standard 跳过` | — |
| 工具调用 | 仅 full | `32` | `{{0/1}}` | `standard 跳过` | — |
| 召回 setup/query | 仅 full | `16+16` | `{{0/2}}` | `standard 跳过` | — |
| 长上下文 | 仅 full | `32` | `{{0/1}}` | `standard 跳过` | 约 8k 字符，输出最小 |
| 限流并发 | 仅 full | `3×4` | `{{0/3}}` | `standard 跳过` | 429 是健康信号 |
| 非法参数错误 | 仅 full | `4` | `{{0/1}}` | `standard 跳过` | 不消费 completion |
| 注入探测 | 是 | `16/48` | `1` | — | 标注是否因 usage_anomaly 跳过 |
| 一致性复跑 | 仅 full | `32` | `{{0/1}}` | `standard 跳过` | — |
| 任务型预检 | 任务型适用 | `16` | `{{0/1}}` | 非任务型跳过 | — |
| 异步任务提交/轮询/产物 | 任务型 + full | 无 chat max_tokens | `{{0/3}}` | 非任务型或 standard 跳过 | 图片/视频/音频最小参数 |

### 5.4 任务型最小参数

| 类型 | prompt | 输出预算 | 任务参数 | 端点 |
|---|---|---:|---|---|
| 图片 | `a small red dot moving slowly` | `16` | `n=1, size=256x256` | `/v1/images/generations` |
| 视频 | 同上 | `16` | `n=1, duration=1, resolution=480p` | `/v1/videos` |
| 音频 | 同上 | `16` | `duration=1` | `/v1/audio/speech` |
| embedding/rerank | `只回复OK。` | `16` | 无生成输出 | chat 预检 |

### 5.5 预算与 fail-closed 记录

| 项 | 值 | 说明 |
|---|---:|---|
| per_request 预算 | `{{USD}}` | 授权值 |
| model 预算 | `{{USD}}` | task/model 字段物化后 |
| channel 分摊预算 | `{{USD}}` | 共享预算 / 选中模型数 |
| task 分摊预算 | `{{USD}}` | 共享预算 / 选中模型数 |
| daily 分摊预算 | `{{USD}}` | 共享预算 / 选中模型数 |
| 本次模型独立累计器 | `{{USD}}` | 估算 + 真实 + 采购累计最大值 |
| 价格状态 | `FRESH/STALE/EXPIRED/UNKNOWN/维度残缺` | 按 SOP 16.4 |
| 是否 fail-closed | `是/否` | 原因 `{{}}` |
| `usage_anomaly` | `true/false` | 真实结算成本 ≥ 上限才为 true |
| `probeTextOutputBudgetFloor=64` 状态 | 部分实现 | 仅回归/指纹，不是运行时 clamp；实际下限来自 128/256 固定 plan |

---

## 6. 执行结果与逐模型总表

### 6.1 测试矩阵

| # | 模型 | 类型 | 深度 | 有报告 | 报告 ID | score | verdict | billing.mode | billing.status | 备注 |
|---|---|---|---|---|---:|---:|---|---|---|---|
| 1 | `{{MODEL}}` | `{{类型}}` | `{{深度}}` | `是/否` | `{{ID}}` | `{{分数}}` | `{{结论}}` | `{{模式}}` | `{{状态}}` | `{{}}` |

### 6.2 每个模型详细数据

> 所有金额、合计、毛利率由数据库字段自动生成；未验证成本行只列参考，不计入已验证毛利率。

| 模型 | 输入 token | 输出 token | 读缓存 token | 写缓存 token | 收入 USD | 成本 USD | 利润 USD | 毛利率 | 四级闭合 | 失败/未闭合原因 |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| `{{MODEL}}` | `{{}}` | `{{}}` | `{{}}` | `{{}}` | `{{}}` | `{{}}` | `{{}}` | `{{}}` | `是/否` | `{{}}` |

字段口径：

- 输入/输出/缓存 token 必须区分“探针上报”“Uter 结算”“冻结快照”“发票行”，不得只填一个含糊数字。
- 收入来自同请求 `logs.quota`；成本来自同请求 `billing_cost_breakdowns.amount_usd`。
- 没有已验证成本行、没有 `uter_request_id` 或没有冻结快照时，实际毛利率写 `不可计算`，理论毛利率只能写“规则基准”。

---

## 7. 监测指标与失分分析

### 7.1 评分总览

| 报告 ID | 模型 | score | verdict | 有效权重分母 | skipped 维度 |
|---|---|---:|---|---:|---|
| `{{ID}}` | `{{MODEL}}` | `{{}}` | `{{}}` | `{{}}` | `{{errors/async_task/...}}` |

### 7.2 维度明细

| 维度 | 分数 | 权重 | 是否 skipped | 观察项 | 失分判定 |
|---|---:|---:|---|---|---|
| 连通性与鉴权 | `{{}}` | 8 | 否 | `{{}}` | `真实失分/非失分` |
| 模型列表与可用性 | `{{}}` | 8 | 否 | `{{}}` | `真实失分/非失分` |
| 基础对话能力 | `{{}}` | 8 | 否 | `{{}}` | `真实失分/非失分` |
| 流式输出（SSE） | `{{}}` | 7 | 否 | `{{}}` | `真实失分/非失分` |
| 参数与高级能力 | `{{}}` | 10 | 否 | `{{}}` | `真实失分/非失分` |
| 性能与延迟 | `{{}}` | 8 | 否 | `{{}}` | `真实失分/非失分` |
| 稳定性与限流 | `{{}}` | 7 | 否 | `{{}}` | `真实失分/非失分` |
| 配额与计费校验 | `{{}}` | 14 | 否 | `{{}}` | `真实失分/非失分` |
| 错误与边界 | `{{}}` | 7 | `standard 跳过` | `{{}}` | `非失分` |
| 异步任务型模型 | `{{}}` | 6 | `standard/chat 模型跳过` | `{{}}` | `非失分` |
| 身份一致性 | `{{}}` | 6 | 否 | `{{}}` | `真实失分/非失分` |
| 抗注入 | `{{}}` | 3 | 否 | `{{}}` | `真实失分/非失分` |
| 响应一致性 | `{{}}` | 3 | 否/是 | `{{}}` | `真实失分/非失分` |
| 可观测性 | `{{}}` | 5 | 否 | `{{}}` | `真实失分/非失分` |

`skipped=true` 的维度不计入有效权重分母；其 0 分不得写成失分。原生 Anthropic SSE 结束标记必须是 `message_stop`，不能要求 `[DONE]`。

---

## 8. 同请求逐链路证据

> 每一次 `full_chain matched` 单独列一节；不要只给汇总。直连探针与经 Uter 计费腿分开展示。

### 8.{{N}} 报告 {{REPORT_ID}} / 模型 {{MODEL}}

#### 8.{{N}}.1 请求身份

| 字段 | 值 |
|---|---|
| Uter 请求 ID | `{{logs.request_id}}` |
| 上游请求 ID | `{{logs.upstream_request_id}}` |
| 供应商账单行号 | `{{billing_line_id}}` |
| 发票 ID | `{{INVOICE_ID}}` |
| 报告时间 | `{{created_at}}` |
| mode / status / match | `{{full_chain / matched / true}}` |

#### 8.{{N}}.2 直连上游探针

| 字段 | 值 | 说明 |
|---|---:|---|
| HTTP 状态 | `{{}}` | — |
| TTFT / TPOT / TPS | `{{}}` | — |
| SSE 结束 | `是/否` | native 用 `message_stop` |
| 上报 input / output | `{{}} / {{}}` | 上游响应 usage |
| cache read / creation | `{{}} / {{}}` | 仅审计，不覆盖冻结维度 |
| estimated output / inflation | `{{}} / {{}}` | 估算不是计费真值 |
| usage_anomaly | `true/false` | 真实结算成本依据 |

#### 8.{{N}}.3 下游 Uter 日志与冻结快照

| 字段 | 值 |
|---|---|
| `logs.id` / quota | `{{}} / {{}}` |
| `logs.input/output/cache` | `{{}} / {{}} / {{}}` |
| 快照 ID / settle_status | `{{}} / settled` |
| usage_breakdown | `{{JSON}}` |
| usage_semantic | `{{anthropic/openai/...}}` |
| price_contract / purchase_contract hash | `{{}} / {{}}` |
| quota_per_unit | `{{}}` |
| 理论 quota / 实扣 quota / delta | `{{}} / {{}} / {{}}` |
| group_ratio / user_ratio | `{{}} / {{}}` |

#### 8.{{N}}.4 采购成本行

| ID | 维度 | 档位 | 数量 | 金额 USD | verified | issue |
|---|---|---|---:|---:|---|---|
| `{{}}` | `{{}}` | `{{}}` | `{{}}` | `{{}}` | `是/否` | `{{}}` |

#### 8.{{N}}.5 供应商发票行

| 字段 | 值 |
|---|---|
| 发票 ID / 账期 | `{{}}` |
| request_id | `{{Uter request_id}}` |
| billing_line_id | `{{供应商账单号}}` |
| input / output / cache read / cache creation | `{{}}` |
| upstream cost USD | `{{}}` |
| Uter cost USD | `{{}}` |
| 差异 USD / 百分比 | `{{}}` |
| status / reason | `MATCHED/UNVERIFIED/MISMATCHED` |

#### 8.{{N}}.6 四级链与正交门禁

| 层级 | 状态 | 证据 ID |
|---|---|---|
| `upstream_usage` | `{{}}` | `{{}}` |
| `uter_settlement` | `{{}}` | `{{}}` |
| `purchase_cost` | `{{}}` | `{{}}` |
| `supplier_invoice` | `{{}}` | `{{}}` |
| `fully_verified` | `是/否` | `{{}}` |

| 正交门禁 | 状态 | 原因 |
|---|---|---|
| `billing_stages.aggregate` | `{{PASS/NOT_VERIFIED}}` | `{{}}` |
| `settlement_isolation` | `{{NOT_PROVEN/PASS}}` | `{{}}` |
| `cost_verification` | `{{BLOCKED/PASS}}` | `{{}}` |
| `dimension_verification` | `{{EVIDENCE_UNVERIFIED/PASS}}` | `{{}}` |

#### 8.{{N}}.7 本次毛利率

```text
收入 = {{quota}} / {{quota_per_unit}} = {{USD}}
成本 = billing_cost_breakdowns.amount_usd = {{USD}}
利润 = 收入 - 成本 = {{USD}}
毛利率 = 利润 / 收入 = {{百分比}}
```

---

## 9. 失败、阻断与异常分层

| 模型 / 报告 | 现象 | 原始错误 | 分层 | 是否有 logs.quota | 是否形成快照/成本行 | 处理 |
|---|---|---|---|---|---|---|
| `{{}}` | `{{探针成本拒绝/超时/503/模型替换/无账单行...}}` | `{{原文}}` | `预算/传输/身份/计费/账单/门禁` | `是/否` | `是/否` | `换模型/保留审计/不可计算/BLOCKED` |

分层规则：

- 上游 400/503/timeout 且无计费腿：基础设施或模型不可用，不写成能力缺陷。
- 客户端超时但有 `logs.quota`：继续查快照、成本行，不直接判“没有调用”。
- 模型替换：身份一致性 fail-closed，停止该模型。
- 成本超限：只记 `usage_anomaly=true`，不硬停、不把已完成计费腿改判未验证。
- 无发票行：`supplier_invoice=UNVERIFIED`，不得用 Uter 成本行反造供应商真值。

---

## 10. 缺陷、根因与修复

| # | 现象 | 根因链 | 同类排查范围 | 修复 | 回归测试 | 状态 |
|---|---|---|---|---|---|---|
| `{{}}` | `{{}}` | `触发条件→缺陷→门禁为何未拦住` | `{{全仓同类组件/函数/契约}}` | `{{}}` | `{{测试名+退出码}}` | `已修复/待修复/BLOCKED` |

没有缺陷时写“本次未发现需要修改代码的缺陷”，不得省略本节。

---

## 11. 门禁与命令退出码

| 门禁 | 命令 | 退出码 | 结果 |
|---|---|---:|---|
| Go 格式 | `gofmt -l <changed-go-files>` | `{{}}` | `空/非空` |
| Go 静态 | `go vet ./model/ ./controller/ ./service/` | `{{}}` | `PASS/FAIL` |
| Go 三包 | `go test ./model/ ./controller/ ./service/ -count=1 ...` | `{{}}` | `PASS/FAIL` |
| token 规则定向 | SOP 16.7 命令 | `{{}}` | `PASS/FAIL` |
| 前端监测 | `cd web && npx vitest run src/features/upstream-monitor` | `{{}}` | `PASS/FAIL` |
| 前端类型 | `cd web && bun run typecheck` | `{{}}` | `PASS/FAIL` |
| i18n | `cd web && bun run i18n:check` | `{{}}` | `PASS/FAIL` |
| 二进制指纹 | `strings <运行二进制> | grep <符号>` | `{{}}` | `命中/未命中` |

未执行的门禁必须写“未执行”，不得写 PASS。

---

## 12. 安全与红线复核

| 项 | 结果 |
|---|---|
| 凭据未回显、未写入报告/日志/记忆/夹具 | `是/否` |
| 浏览器请求 ID 只取第一行，密钥样字符串未拼接 | `是/否` |
| 未创建账号、未改密码、未绕过登录 | `是/否` |
| 未 `git add -A`、未 push、未 reset | `是/否` |
| 未删测试、未放宽断言 | `是/否` |
| 未为补账单 force 重跑 | `是/否` |
| 未把未验证项写成 PASS | `是/否` |

---

## 13. 风险与未解决项

| # | 项 | 状态 | 影响 | 下一步 |
|---|---|---|---|---|
| 1 | 资金隔离 | `NOT_PROVEN / PASS` | `{{}}` | 需隔离账户证据 |
| 2 | 账户级成本授权 | `BLOCKED / PASS` | `{{}}` | 需真实账单/余额授权 |
| 3 | 价格条件声明 | `EVIDENCE_UNVERIFIED / PASS` | `{{}}` | 探针需声明完整价格条件 |
| 4 | `probeTextOutputBudgetFloor=64` | 部分实现 | 不是运行时硬下限 | 如需严格生效，另行授权代码变更 |
| 5 | `{{其他}}` | `{{}}` | `{{}}` | `{{}}` |

---

## 14. 最终结论

按证据给出以下之一，不得混用：

```text
状态：FULLY_VERIFIED
理由：全部指定模型均有完整证据；四级链全 VERIFIED；正交门禁无未闭合项；所有门禁 exit 0。

状态：PARTIALLY_VERIFIED
理由：计费链部分闭合，或四级链闭合但正交门禁仍有未授权/未证明项。

状态：BLOCKED
理由：缺授权、环境不可用、预算/密钥/二进制不满足，未执行真实扣费。

状态：FAILED
理由：已执行真实测试，但断言失败或发现未修复缺陷。
```

本次最终状态：`{{状态}}`

最终结论正文：`{{一段话总结：测试范围、通过项、未闭合项、毛利率、风险、下一步}}`

---

## 附录 A：字段字典

| 字段 | 含义 | 真源 |
|---|---|---|
| `logs.quota` | 用户实扣 quota | `logs` |
| `quota_per_unit` | quota 到 USD 的分母 | `billing_price_snapshots` |
| `amount_usd` | 采购成本真值 | `billing_cost_breakdowns` |
| `usage_breakdown` | 冻结逐维用量 | `billing_price_snapshots` |
| `usage_semantic` | token 语义 | `billing_price_snapshots` |
| `price_contract` | 唯一计费契约 | `billing_price_snapshots` |
| `billing_line_id` | 供应商账单行号 | `upstream_billing_invoices.rows` |
| `request_id` | Uter 侧同请求身份 | `logs` / 快照 / 发票行 |
| `fully_verified` | 四级链闭合标志 | `billing.verification` |

## 附录 B：常用命令模板

```bash
# 登录并获取访问令牌（凭据只内存使用，不回显）
# 触发监测
POST /api/upstream-monitor/{{TASK_ID}}/run
{"models":["{{MODEL}}"],"depth":"{{standard|full}}"}

# 查询报告
GET /api/upstream-monitor/reports/{{REPORT_ID}}

# 导入发票行
POST /api/channel/{{CHANNEL_ID}}/upstream_invoices

# 只读重算
POST /api/upstream-monitor/reports/{{REPORT_ID}}/reverify

# 预算规则定向回归
go test ./service/ -run '^(TestClassifyProbeModelKindCoversAllFamilies|TestProbeChatPlanUsesShortProfileForTaskModels|TestRunUpstreamMonitor_StandardDepthMinimalBudget|TestRunUpstreamMonitor_FullDepthMinimalBudget)$' -count=1
```

## 附录 C：证据索引

| 证据 | 位置 |
|---|---|
| 本报告 | `{{报告路径}}` |
| 原始明细 JSON | `{{/tmp/monitor_detail.json 或正式路径}}` |
| 数据库备份 | `{{路径}}` |
| 发票导入载荷 | `{{只写文件路径，禁止写密钥}}` |
| 浏览器账单截图/文本 | `{{路径或“未取得”}}` |
| 门禁日志 | `{{路径}}` |
