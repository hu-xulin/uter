# Uter.api 渠道计费与账单测试标准 SOP（含最佳实践）

> **适用范围：本 SOP 只适用于由 Uter.api 创建的渠道。** 识别口径：`channel.type=64`、`base_url` 指向 `xxapi.ai`、价格源为 `uterapi:/api/pricing`；其账单来源、额度美元归一化、充值成本率 `1.0304`、`USDExchangeRate`、`Claude-kiro` 分组和 pin token 派生规则均为 Uter.api 渠道族专属。
>
> **不适用范围：Uter Route 创建的渠道、newapi 通用渠道、直连云厂商渠道。** Uter Route 后续另建独立 SOP；不得把本 SOP 中的 xxapi 账单详情、`credit_usd_to_real_usd=true`、`1.0304`、`Claude-kiro` 分组、`sk-<配置key>-<channelId>` 派生等口径套用到 Uter Route。
>
> 依据：2026-10-23 ～ 2026-12-06 历次 Uter.api 渠道真实测试的时间线与事故复盘；仓库红线见 `.agents/context/PROJECT-CONTEXT.md` 与 `AGENTS.md`。
> 状态口径：只用证据支撑的状态（FULLY_VERIFIED / PARTIALLY_VERIFIED / BLOCKED / NOT_VERIFIED），禁止伪造 PASS。

## 0. 一句话结论

**先冻结同一请求的唯一计费契约，再按同一口径推导理论扣费，逐维归一化后比对，最后按「同腿配对」闭合四级证据链。任何证据缺失一律 fail-closed，不得用更高分或更多调用去推断缺失项。**

---

## 1. 四类测试与选用规则

| 类型 | 目标 | 触发方式 | 真实扣费 | 典型产物 |
|---|---|---|---|---|
| A 静态/单测 | 契约、语义、容差、守卫 | `go test` / `vitest` | 否 | 测试 exit code |
| B 快照回放 | 用已冻结快照复算理论 quota | 定向 Go 测试 | 否 | 逐条 delta |
| C 单请求 full_chain | 验证网关实扣与理论一致 | 手动 `POST /api/upstream-monitor/:id/run` | 是（受预算约束） | 报告 + 快照 + 日志 + 成本行 |
| D 账单/发票对账 | 闭合采购成本与供应商账单行 | 提供账单 CSV → 导入发票行 | 否（只读补证） | 四级链 `fully_verified` |

选用规则：先用 A/B 排除代码缺陷，再授权做 C；C 产生真实扣费后，用 D 为**同一请求**补齐账单证据。不得跳过 A/B 直接 C，也不得用 force 反复重跑代替 D。

---

## 2. 执行前检查（Preflight，缺一即停）

1. **授权确认**：真实扣费（C 类）与上游密钥调用必须先取得用户明确授权；记录授权范围（渠道、模型、单次上限）。无授权 → `BLOCKED / AUTHORIZATION_REQUIRED`。
2. **二进制指纹核对**：确认运行二进制含本次修复符号。以 `strings <运行二进制> | grep <修复符号>`、进程启动时间、launchd program/mtime 为准；`/api/status` 的 `X-Uter-Version` 只作辅助线索，单独出现不能证明源码修复已生效。历史教训：旧二进制导致 full_chain 误判 59 分。
3. **环境可达性**：上游模型可用性、网关 `ServerAddress` 是否可解析。本机 DNS 无法解析 `https://uter.ai` 时用预留覆盖项 `monitor_setting.billing_probe_base_url=http://localhost:3000`（可回滚，需授权），不要改代码。
4. **凭据来源**：浏览器登录凭据只从系统设置揭示链路获取，仅当次内存使用；禁回显、禁写入报告/日志/记忆/夹具。Root token 存 `/tmp` 且 0600，用完即删。
5. **数据库备份**：任何写库（导入发票、确认采购合同、改配置）前 `cp` 备份到 `/tmp`，文件名带日期与用途，权限 0600。
6. **预算前提（方案 B）**：不再设置单模型单次美元硬上限；预算真值为任务/渠道/日累计 quota，USD 仅由 `common.QuotaPerUnit` 换算。价格维度残缺、累计预算耗尽或负预算必须 fail-closed；真实结算超额只记 `usage_anomaly=true` 审计，**不得在响应后硬停**。具体覆盖策略见第 15 节。
7. **范围锁定**：按次 `{"models":[...]}` scope 只能缩小被测集合（取 endpoint∩channel∩scope），范围外 fail-closed；**不写回任务**，避免授权窗口结束后越界跑其它模型。
8. **渠道绑定**：经网关的计费腿必须用 pin token `Bearer sk-<配置key>-<channelId>` 锁定被测渠道与模型，禁裸 token 自由选路。历史教训：裸 token 导致 1391 被测渠道落到 1393 计费。
9. **自动调用关闭**：默认关闭 `monitor_setting.upstream_monitor_auto_enabled`；所有上游调用仅在用户授权后手动触发。确认 11 个监测任务 `enabled=0`、无残留 `system_task` 推进。

---

## 3. 唯一契约与口径（最重要的防错区）

### 3.1 冻结快照必须同时冻结五要素

`price_contract`、`billing_expression`、`usage_breakdown`、`usage_semantic`、`group_ratio`。
对账只能从唯一契约函数推导：`service/upstream_monitor_billing_independent.go#theoreticalQuotaDetailedWithSemantic`，缺失/解析失败即 fail-closed。
**反例**：`theoreticalQuotaFromSnapshot` 只读 `BillingExpression`，Uter.api 渠道该字段为空、契约在 `PriceContract`，导致计费维度 59 分。

### 3.2 计费公式（不存在「Claude 2x 系数」）

- 本 SOP 覆盖的 Uter.api 渠道走 ratio 路径：
  `round((P + CR×cacheRatio + CW×ccRatio + C×completionRatio) × modelRatio × groupRatio)`
  **不除 1e6**。「公式 23 vs 实际 46」是误用 tiered 路径（`/1e6×500000`=×0.5）造成的错觉。
- Uter Route 的分组倍率与参考价门禁属另一套 SOP；本文只引用 Uter.api 的 ratio 公式执行计费验证。
- tiered / 表达式路径按冻结表达式复算，复用同一引擎，禁建第二套扣费引擎。
- 折扣角标按价格表**第一个档位**比价（后端 `getTaskFirstTierRatio`），官方档位按条件值匹配同档，禁按官方数组下标 0 对齐。

### 3.3 usage 语义归一化

Claude 原生 `input_tokens` 是 base，cache 单独记；OpenAI `prompt_tokens = base + cache_read + cache_creation`。
比对前必须按冻结快照的 `usage_semantic` 归一化逐维比对，禁直接比两种语义的 `prompt_tokens`。
实现：`model/billing_usage_semantic.go`、`service/audit_p2_billing_verification_test.go` 锁定 `upstream_usage` 归一化。

### 3.4 三个金额单位不可混用

| 单位 | 含义 | 真源 |
|---|---|---|
| quota | Uter 内部计费单位，$1 = 500000 quota | `logs.quota` |
| 额度美元 | 上游钱包面值（xxapi: ¥1=$1） | 上游账单 CSV |
| 真实美元 / 人民币 | 法币 | `billing_cost_breakdowns.amount_usd`、实时汇率 |

- 成本真值**只取** `billing_cost_breakdowns.amount_usd`；禁 `prompt_tokens × input 单价` 估算。
- `billing_price_snapshots.purchase_usd` 是**单价快照**（每百万 token），不是单次调用成本，不可与账单实扣直接比。
- 额度美元归一化（Uter.api）：`真实渠道价 = 官方价(额度美元) × 分组倍率 × 充值成本率(1.0304) ÷ 实时美元汇率(6.68)`。见 `docs-dev/channel/UPSTREAM-BILLING-CREDIT-USD-SOP.md`。

### 3.5 四级证据链的判据

`BillingVerificationChain` 四字段：`upstream_usage` / `uter_settlement` / `purchase_cost` / `supplier_invoice`，加 `fully_verified`。
- 只有全部由**同一请求**的不可变凭证支撑，`fully_verified` 才为 true；缺一级不能由更高分推断。
- `supplier_invoice` 只有 `MATCHED` 行才算闭合；`MISMATCHED` 只是真实差异证据，不算闭合。
- 发票配对：**身份（同一 request_id）+ 逐维用量一致**即 MATCHED；金额差异只写审计字段（`DifferenceUSD`/`DifferencePct`），超过 `supplierInvoiceAmountAnomalyPct=10%` 才 fail-closed。无 request_id 的近似配对仍用严格 0.1%。
- `billing_stages.aggregate`、`settlement_isolation`、`cost_verification` 是与四级链正交的维度，不冒充账户隔离/余额授权已验证。

---

## 4. 标准执行流程（C 类，10 步）

1. **Step 0 授权与预检**：按第 2 节逐项确认，任一缺失即停并记 `BLOCKED`。
2. **Step 1 锁定对象**：确定渠道 ID、模型、任务 ID、分组；核对在售/启用状态与可计费资格（`ResolveEffectiveChannelPricing`）。
3. **Step 2 触发请求**：手动 `POST /api/upstream-monitor/:id/run`，body 带 `{"models":[...]}` 限定范围。需要绕过 5 分钟报告复用时才加 `{"force":true}`——注意 force 会生成**新 request_id**，新请求必缺自己的账单行，不能用来闭合旧报告。
4. **Step 3 采集请求凭证**：记录 request_id、`logs.id`、`billing_price_snapshots.id`、`billing_cost_breakdowns.id`、冻结快照五要素、token 逐维用量。
5. **Step 4 处理快照竞态**：网关在 HTTP 响应后才落快照，查询用有界退避（`lookupSettledBillingSnapshot`，10 次/100ms 起/封顶 2s），只对 record-not-found 重试；行已存在（pending/settled）立即返回交给终态判定。**禁止放宽判定**。
6. **Step 5 理论复算**：用 `theoreticalQuotaDetailedWithSemantic` 推导理论 quota；缺契约/字段（如曾缺 `CacheCreationRatio5m`）→ fail-closed，先补快照字段再重跑。
7. **Step 6 逐维比对**：usage 归一化后逐维比，quota 容差 5%；同总额不同维度抵消判 MISMATCH。
8. **Step 7 同腿配对**：收入只认 Uter 网关计费腿；直连探针成本只作审计，禁止配给网关腿收入。配对键含请求 ID、模型、时间窗、token 形态、账单行来源，禁按行序或金额猜配对。
9. **Step 8 闭合账单**：为**同一请求**取得上游账单行（CSV 提供或控制台导出），经 `POST /api/channel/:id/upstream_invoices` 导入；已有报告用只读重算 `POST /api/upstream-monitor/reports/:id/reverify`（`ReverifyReportBillingChain`）更新四级链，不改 score/verdict，避免重复扣费。完整管理-监测执行细则见第 14 节。
10. **Step 9 财务与报告**：毛利/合计由数据库字段自动生成，禁手工汇总；写明四级链状态、证据 ID、命令退出码、未闭合项与 BLOCKED 原因。

---

## 5. 断言口径（精确，不放宽）

| 项目 | 判据 |
|---|---|
| 理论 quota vs 实扣 | 容差 5%，逐维归一化后比 |
| 同请求发票配对 | 身份 + 用量一致即 MATCHED；金额偏差 > 10% fail-closed |
| 无 request_id 近似配对 | 严格 0.1% |
| 四级链 | 四字段全 VERIFIED 且同一请求 → `fully_verified=true` |
| 单次预算 | 严格小于模态上限；等于上限拒绝 |
| 状态升级 | PARTIALLY_VERIFIED 不自动升 FULLY_VERIFIED；外部真值缺失时固定 PARTIALLY_VERIFIED |

---

## 6. 十一个历史反例（失败模式库）

| # | 现象 | 错误根因 | 正确做法 |
|---|---|---|---|
| 1 | 计费维度 59 分 | 只读 BillingExpression 忽略 PriceContract；误信「Claude 2x」 | 从唯一契约函数推导，ratio 路径不除 1e6 |
| 2 | Claude-Pro 毛利率 -140.76% | 直连探针长提示成本错配网关腿短提示收入 | 只按同一网关腿配对，正确 40.00% |
| 3 | 报告合计笔误 0.026364 | 手工汇总 | 由 DB 字段自动生成 |
| 4 | 快照存在却报 record not found | 异步结算竞态 | 有界退避重试，不放宽判定 |
| 5 | haiku 实测 cost 超 $0.001 | 短提示也可能膨胀 | 只审计不硬停，保 full_chain 完整 |
| 6 | 被测 1391 落到 1393 计费 | 裸 token 自由选路 | pin token 绑定渠道+模型 |
| 7 | 一条模型 7 条账单 | 一次 monitor run = 多条独立探针 | 按请求 ID 逐条归因，非重复扣费 |
| 8 | 网关扣 6.88 本地判 6.89 | `FormatFloat` 五取偶 vs `decimal.Round` 四舍五入 | 统一 `roundPayMoneyToCent` |
| 9 | 收 $1 只入 $1.0 | 计价用精确商、入账用 IntPart | 计价同口径取整 |
| 10 | 用量吻合账单却 MISMATCHED | 发票用 0.1% 金额容差判配对 | 身份+用量定配对，金额只审计 |
| 11 | 发票 id=3 差异 -84.9% | 额度美元当真实美元，未归一化 | 按 ×1.0304÷6.68 归一化重导 |

---

## 7. 门禁命令清单

```bash
# 静态与单测（A 类，必跑）
gofmt -l <changed-go-files>                      # 应为空
go vet ./service/ ./model/ ./controller/
go test ./model/ ./controller/ ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'
# 计费对账专项
go test ./service -run 'Billing|billing|UsageSemantic|RatioContract' -count=1
cd web && npx vitest run src/features/pricing src/features/channels && bun run i18n:check && bun run typecheck

# 写库前备份
cp one-api.db /tmp/one-api-before-<purpose>-<date>.db && chmod 600 <backup>

# 二进制指纹（C 类前必做）
strings <运行二进制> | grep -E '<修复符号>'
ps -p <pid> -o lstart=,command=
launchctl print gui/$UID/<label> | grep -E 'program =|pid ='
# /api/status 的 X-Uter-Version 仅作辅助，不得单独判定二进制新旧

# 写库后复核（只读）
# logs / billing_price_snapshots / billing_cost_breakdowns 按 request_id 查
```

---

## 8. 报告模板（必备字段）

完整中文报告样板见 `docs-dev/billing/MONITOR-BILLING-REPORT-TEMPLATE.md`，当前为 `v1.0`、状态为“已审核，允许执行”；后续 Uter.api 渠道管理-监测计费、账单与毛利率报告必须按该样板生成。

1. 执行前置：授权范围、二进制指纹/版本、环境覆盖项、凭据来源说明（不写明文）。
2. 测试对象：渠道 ID/status、模型与分组、任务 ID、scope。
3. 调用结果：每次 request_id、score/verdict、billing.mode、是否产生扣费。
4. 扣费与预算：quota、预扣/退还、cost USD、是否超上限（只审计）。
5. 计费对账：理论 quota、实扣、delta、逐维用量、usage_semantic。
6. 账单对账：发票行 ID、request_id、用量一致性、金额差异与归一化。
7. 四级链：四字段状态、fully_verified、证据 ID、正交维度状态。
8. 命令与退出码、未闭合项、BLOCKED 原因、下一步。
9. 最终状态（证据支撑），禁止把 PARTIALLY_VERIFIED 写成 FULLY_VERIFIED。

---

## 9. 最佳实践 Do / Don't

**Do**
- 一个请求一套凭证，全程按 request_id 串联。
- 先 A/B 后 C，C 后 D；D 用 reverify 而非重跑。
- 每次写库前备份、每次改配置后复核并恢复。
- 凭据只内存、只揭示链路、用完清理。
- 逐项列编号/状态/文件/根因/退出码/回归/未解决项。

**Don't**
- 不删测试、不放宽断言、不改硬门禁去换 PASS。
- 不手工汇总金额、不猜配对、不按行序对齐。
- 不 `git add -A`、不 `push --force`、不 `reset --hard`（本机有并发会话）。
- 不在未授权时启渠道、改价、改 `purchase_pricing.verified`、重启/杀进程。
- 不把「经济分组补贴倍率」误判为计费错误（x1.6/x2.5 只影响毛利水平）。

---

## 10. 历次测试证据索引

| 日期 | 测试 | 报告/记忆 |
|---|---|---|
| 2026-10-28 | 主公式真实日志逐条验算、金额取整 B1/B2 | `.workbuddy-ai/memory/2026-10-28.md` |
| 2026-11-03/04 | 按秒视频官方价单位错配、高分辨率兜底档少收 | `2026-11-03.md`、`2026-11-04.md` |
| 2026-11-24 | Dreamrouter usage logs 单请求对账、Money decimal 化 | `2026-11-24.md` |
| 2026-11-27 | 上游监测 11 维度 + 全链路扣费对账收口 | `2026-11-27.md` |
| 2026-12-02 | 快照竞态、跨渠道计费、额度美元口径、模型替换 | `2026-12-02.md`、`docs-dev/xxapi-billing-reconciliation-2026-12-02.md` |
| 2026-12-03 | 8 模型 full_chain、59 分两层根因、毛利率口径更正、防复发标准 | `2026-12-03.md`、`reports/xxapi-claude-basic-8models-verification-20261203.md` |
| 2026-12-05 | 第 9/12/14/16/17 章 P0：表达式 Golden、资格、UsageQuality 五态、CompareBilling 六态、版本不可变 | `2026-12-05.md`、`docs-dev/pricing-remediation/` |
| 2026-12-06 | Claude-Basic 最低价模型四级链闭合、额度美元归一化、发票容差与 reverify | `2026-12-06.md`、`reports/claude-basic-billing-verification-20261206.md`、`docs-dev/channel/UPSTREAM-BILLING-CREDIT-USD-SOP.md` |
| 2026-12-06 | 管理-监测单模型 `claude-opus-5-5` 发票行导入 + 只读重算，四级链 FULL_VERIFIED，实际毛利率 53.6160% | `2026-12-06.md`、`reports/claude-basic-claude-opus-5-5-full-verified-20261206.md`、本 SOP 第 14 节 |

## 11. 关键实现文件

- 理论复算：`service/upstream_monitor_billing_independent.go`、`service/upstream_monitor_billing.go`
- usage 语义：`model/billing_usage_semantic.go`
- 逐维比较：`service/monitor_billing_comparison.go`、`relaykit/dto/billing_usage_quality.go`
- 发票配对：`service/upstream_billing_samples.go`、`service/upstream_invoice.go`
- 报告只读重算：`service/upstream_monitor_reverify.go`
- 预算前提：`service/upstream_monitor_cost.go`
- 配额数学：`pkg/billingexpr/`、`service/text_quota.go`

---

## 12. 本轮失败经验补充与最佳实践（2026-12-06）

> 本节来自 Claude-Basic 单模型计费验证的真实失败记录；与第 6 节历史反例并列，作为执行 C/D 类测试前的强制检查项。

### 12.1 新增反例

| # | 现象 | 根因 | 正确做法 |
|---|---|---|---|
| 12 | 监测任务 0/100，原因曾是 `probe cost cap exceeded` | 官方价缓存 TTL 15 分钟；旧预算路径只读 FRESH，STALE 被当未知价；更旧的标价反推 `max_tokens` 还会把文本探针压到 thinking-only | 方案 B：24h 硬过期前接受 STALE；未知价不再压到 4 token 或请求前拒绝，只由累计预算约束；维度残缺仍 fail-closed；自动定价/理论配额仍走 FRESH-only |
| 13 | 请求 `claude-haiku-5-5` 却得到 `claude-haiku-4-5-20251001` | 上游模型替换 | 身份一致性 fail-closed，禁止继续探测被替换模型；按价格顺序换下一个模型，一次只测一个 |
| 14 | 刷新缓存后仍无账单，只有 503 / timeout | 把上游传输故障当成模型能力失分；direct probe 没有形成下游→Uter→上游计费腿 | 传输失败只记基础设施原因，禁止解释为能力缺陷；毛利率必须有真实下游请求 ID 与网关扣费 |
| 15 | 监测 direct probe 报告无法计算毛利率 | direct probe 成本只作审计，没有 Uter 收入腿 | 全流程测试必须由下游用户请求触发 Uter 网关转发；用 pin token 绑定渠道/模型，按 request_id 配对收入与成本 |
| 16 | 采购合同比展示渠道价低 3.04% | 采购合同只含 `1/6.68`，缺充值成本率 `1.0304` | 采购合同与展示渠道价共用同一 `channelFactor`；回刷前备份，只更新合同字段，保留历史行 |
| 17 | 浏览器操作慢且误点通用「运行」 | 用 UI 逐个点击监测任务，一次险些运行全部模型 | Uter 侧优先 API；按 `{"models":[...]}` 单模型 scope；浏览器只后台只读查看上游账单，不抢用户前台 |
| 18 | 理论毛利率 53.7% 被误读为本次实测 | 无成功结算请求时仍想给出毛利率 | 无 `uter_request_id`、无上游账单行、无真实扣费时，实际毛利率固定为不可计算；理论值只标规则基准 |
| 19 | 在 xxapi 列表页全文搜索 `request_id` 得到「找不到结果」 | 请求 ID 只在账单详情里，列表页 DOM 没有该字段 | 用时间窗口+模型定位候选行，打开详情后读取请求 ID；列表搜不到不能证明无账单行 |
| 20 | 用 Uter 的 `billing_cost_breakdowns.amount_usd` 反造供应商发票行并导入 | 把自身冻结成本快照冒充外部真值，闭环自证 | 发票行必须来自 xxapi 详情/CSV，含外部 request_id、用量和金额；缺失就标 `UNVERIFIED` |
| 21 | 为补发票而 force 重跑监测 | force 生成新 request_id，旧报告永远无法闭合，还多一次付费调用 | 只导入同一 request_id 的发票行，并只读重算 `reverify`；禁止重跑补证 |
| 22 | 只看 `/api/status` 的 `X-Uter-Version` 就宣称修复已生效 | 该响应头可能来自旧进程或返回 404，不能映射源码指纹 | 用修复符号 + 进程启动时间 + launchd program/mtime 交叉验证，版本头仅作辅助 |
| 23 | 直接执行旧门禁 `vitest run src/features/pricing src/features/upstream-monitor` | 测试目录已变更，命令不覆盖当前渠道/定价回归 | 使用 `npx vitest run src/features/pricing src/features/channels`；禁止删断言或放宽测试口径 |
| 24 | 把 xxapi 详情里的供应商编号填进发票行的 `request_id`，导入后状态 `NO_REQUEST` | 发票契约的 `request_id` 是 Uter 自己的 `logs.request_id` / `billing_price_snapshots.request_id`，不是供应商编号 | `request_id` 填 Uter 请求 ID；供应商编号只填 `billing_line_id`；`NO_REQUEST` 是身份字段错误，不是用量或金额差异 |
| 25 | 把详情弹窗第二行密钥拼到请求 ID 后面 | 误以为第二行是请求 ID 的换行续行，导致身份串污染并泄露密钥 | 请求 ID 只取详情第一行数字串；第二行密钥不得进入导入载荷、报告、日志或记忆 |
| 26 | 在仓库根目录直接跑 `npx vitest run src/features/pricing src/features/channels` | root 没有前端配置与 `@/` 路径别名，出现 114 个套件 ENOENT，是命令执行目录错误 | 前端门禁必须在 `web/` 目录执行；禁止把路径别名缺失误判为代码回归 |
| 27 | 监测报告 `context deadline exceeded` 且 `billing.mode` 为空，就断言“没有发生调用” | 客户端 60s 超时后，网关可能继续异步结算并落 `logs.quota` | 超时后必须按渠道+模型+时间窗查 `logs`；有 quota 就进入证据链，禁止直接判无调用 |
| 28 | 超时后出现 `billing_price_snapshots`，但 `usage_breakdown` 为空且 `request_id` 与 `logs.request_id` 不一致 | 异步结算产生了不完整快照，不能作为同请求冻结凭证 | 快照必须同 request_id、usage 与语义非空、成本行存在；任一缺失 fail-closed，不计算实际毛利 |
| 29 | 计费测试期间出现多笔 `token_name='Model test'` 的重复扣费，却误以为来自监测任务 | `monitor_setting.auto_test_channel_enabled=true` 且 `auto_test_channel_minutes=1`，默认 `scheduled_all` 每分钟付费测试；渠道 `test_model` 为空时取 `models[0]` | 计费测试前必须关闭自动渠道测试；`Model test` 日志按 `controller/channel-test.go` 归因，禁止与监测 scope 混为一谈 |
| 30 | 监测探针 HTTP 200、有 chunk，但 `Content` 为空，身份/数学维度全部失分，被误判为上游不可用 | 官方标价估算把 `max_tokens` 压到 5，xxapi Claude 先把预算消耗在 thinking 帧，正文为空；标价未含上游缓存折扣，不是真实结算成本 | 文本探针保留至少 64 输出 token 的可用预算；标价超额只在 `usage_anomaly` 审计，禁止硬停或饿死探针；只有价格维度残缺、预算未授权/耗尽才 fail-closed |
| 31 | 计费腿已 `MATCH`，但 `upstream_usage` 仍判 `UNVERIFIED`，理由为直连 completion 与网关 completion 不同 | 把「直连探针」和「经 Uter 计费腿」当同一次请求逐维比较；两条腿提示词、`max_tokens`、随机性均不同，实测 8 与 3 | 直连 usage 只做膨胀审计；一级证据只校验 Uter 同请求响应 usage 按冻结语义归一化后与 `UsageBreakdown` 自洽；收入/成本配对只认网关腿同一 `request_id` |

### 12.2 新增最佳实践（执行 C/D 类前逐项打勾）

1. **接口优先**：Uter 侧用 API 完成登录、scope 运行、日志与快照查询；浏览器仅用于后台只读核对上游控制台，不激活到前台。
2. **单模型范围**：每次请求只带一个 `models` 元素；模型不可用时按价格顺序换下一个，禁止一次运行全部模型。
3. **先识别失败层**：价格门禁、模型替换、上游 503/timeout、网关扣费失败必须分层记录；禁止把传输失败写成能力缺陷。
4. **全流程才算毛利率**：必须有下游请求 → Uter 网关计费腿 → 上游账单行三段同请求证据；缺任一段标 `BLOCKED`。
5. **官方价新鲜度分层**：监测预算允许 STALE last-known-good；自动定价、理论配额和官方展示保持各自原有口径，不得相互污染。
6. **采购价同源**：采购合同因子必须与展示渠道价一致，含 `1.0304`；回刷只改 `purchase_pricing`，不改历史价格行，写前备份。
7. **理论不等于实测**：规则推导的毛利率只能作为基准；实际毛利率必须由数据库收入/成本字段自动生成。
8. **报告一次一档**：每次验证生成独立报告，不整合历史；写明命令退出码、证据 ID、未解决项与最终状态。
9. **源码/二进制一致性**：核对运行二进制指纹；未重启前不得声称源码修复已在现网生效。
10. **门禁不可省**：`go build`、Go 三包测试、前端 vitest、typecheck 全绿后再交付；临时诊断/回刷脚本必须删除。
11. **废弃做法只留反例**：本 SOP 中已证明错误的步骤不得继续执行；若仍需解释，必须放在第 6/12 节反例表中，禁止作为可执行流程保留。
12. **身份字段分工**：发票行的 `request_id` 只填 Uter 自己的 `logs.request_id` / `billing_price_snapshots.request_id`；供应商账单编号只填 `billing_line_id`，两者不得互换。
13. **密钥字段隔离**：xxapi 详情中若请求 ID 下方出现密钥样字符串，只取第一行数字串作为供应商账单号；第二行不得拼接、不得写入报告/日志/夹具/记忆。
14. **门禁执行目录**：Go 门禁在仓库根目录，前端 vitest / i18n / typecheck 门禁必须在 `web/` 目录执行；报错先核对 cwd，禁止把环境错误当代码缺陷。
15. **超时后先查结算**：监测 `context deadline exceeded` 只说明客户端放弃等待，不等于上游未调用；先按渠道+模型+时间窗查日志、快照、成本行，再决定是 BLOCKED 还是继续对账。
16. **关闭后台自动扣费**：计费测试前必须确认 `monitor_setting.auto_test_channel_enabled=false`；否则系统任务 `channel_test` 会并发产生 `Model test` 扣费，污染 request_id 归因并造成重复付费。
17. **标价只审计，不饿死探针**：官方标价估算不得把文本探针的 `max_tokens` 压到无法产出正文的区间；真实结算金额才决定是否 `usage_anomaly`。只有维度残缺、未授权或预算耗尽的付费探针才在请求前 fail-closed。
18. **两条计费腿不得逐维硬比**：直连探针用于能力与膨胀审计，经 Uter 计费腿产生收入；只要求网关响应 usage 与同请求冻结快照自洽，禁止拿直连 completion 去否定已 `MATCH` 的网关结算。
19. **管理-监测按第 14 节闭环**：先确认二进制/密钥/自动扣费/预算，再单模型运行；有扣费后才采集同请求四证；发票行 `MATCHED` 后只做 `reverify`，禁止 force 重跑补证。

### 12.3 本轮最短执行口令

> 先 API、后单模型；先分层定位、后全流程；先同请求配对、后算毛利；先门禁、后报告。

---

## 13. 上游发票行匹配与 FULL_VERIFIED 收口

### 13.1 正确入口：请求 ID 在详情里，不在列表里

错误做法：在 xxapi 使用日志列表页用浏览器全文查找 `request_id`。列表只展示摘要，详情里的请求编号不会被搜索到，得到「找不到结果」不能证明账单行不存在。

正确顺序：

1. 用 Uter 侧证据确定时间窗口、模型和 `upstream_request_id`：
   - `logs.upstream_request_id`
   - `billing_price_snapshots.request_id`
   - `billing_cost_breakdowns.request_id`
2. 在 xxapi「使用日志」按时间窗口和模型定位候选行；打开该行「详情」。
3. 在详情里读取「请求 ID」「模型」「时间」「输入/输出/缓存 tokens」「费用」，与 Uter 侧同一请求比对。详情中请求 ID 只取第一行数字串；若其下方出现密钥样字符串，它是独立密钥字段，禁止拼接到请求 ID 后面，也禁止写入报告、日志、夹具或记忆。
4. 详情里找不到同一请求 ID，或当前控制台账户/密钥不覆盖该请求时，只能记 `supplier_invoice=UNVERIFIED`，不得用 Uter 冻结成本反造供应商账单。

实测分层记录：`claude-sonnet-5` 在 Uter 侧成功扣费，但 xxapi 当前可见列表没有对应账单行，只能记 `supplier_invoice=UNVERIFIED`；随后按价格顺序改测 `claude-sonnet-5-5`，在详情中取得供应商账单行并导入 `MATCHED`。不能用前一模型的缺失推断后一模型，也不能为补发票而 force 重跑。

### 13.2 发票行导入与匹配契约

导入入口：`POST /api/channel/:id/upstream_invoices`。

```json
{
  "period": "2026-12-06",
  "currency": "USD",
  "source": "xxapi.ai usage-logs detail",
  "supplier_account": "<控制台账户>",
  "invoice_number": "<供应商请求ID或账单行号>",
  "credit_usd_to_real_usd": true,
  "rows": [
    {
      "model_name": "claude-sonnet-5",
      "request_id": "<Uter 日志 logs.request_id / 冻结快照 request_id>",
      "billing_line_id": "<供应商详情里的请求ID或账单行号>",
      "input_tokens": 2,
      "output_tokens": 37,
      "cache_read_tokens": 3,
      "cache_creation_tokens": 46,
      "occurred_at": 1796532398,
      "original_cost_decimal": "<供应商原始金额>",
      "upstream_cost_usd": "<归一化后的真实美元>"
    }
  ]
}
```

**身份字段不可互换**：`request_id` 必须是 Uter 自己的 `logs.request_id` / `billing_price_snapshots.request_id`，因为唯一匹配函数 `reconcileSampleByRequestId` 用它在 Uter 侧查冻结快照和成本行；供应商详情里的编号放进 `billing_line_id`。把供应商编号填进 `request_id` 会得到 `NO_REQUEST`，这是身份字段错误，不能解释成成本或用量差异。

Uter.api / xxapi.ai 渠道必须设置 `credit_usd_to_real_usd=true`；导入层用唯一因子 `充值成本率 ÷ USDExchangeRate` 把「额度美元」归一为真实美元，因子非法即 fail-closed。禁止人工填一个看起来相近的真实美元金额绕过归一化。导入载荷里的 `cost_verification_authorized` / `balance_delta_usd` 不是账户级授权凭证，不能让 `cost_verification` 从 `BLOCKED / AUTHORIZATION_REQUIRED` 自动升级；账户级授权仍是正交门禁。

匹配判据由 `service/upstream_billing_samples.go#reconcileSampleByRequestId` 唯一实现：

1. **身份**：`request_id` 必须相同，且冻结快照 `channel_id` 与发票渠道一致。
2. **用量**：按 `usage_semantic` 归一化后逐维比对 input / output / cache read / cache write；任一声明维度缺失或不一致即 `MISMATCHED` 或 `UNVERIFIED`。
3. **成本**：从同一请求的 `billing_cost_breakdowns.amount_usd` 求和，禁止用当前目录价重算。
4. **金额容差**：同请求且逐维用量一致后，金额偏差 ≤ 10% 为 `MATCHED`；超过 10% 为真实异常，必须查单位/汇率/分组，不得放宽阈值。
5. **禁止猜测**：无 `request_id` 时只有唯一时间候选且逐维用量一致才允许关联；多候选一律 `AMBIGUOUS`。

发票行 `MATCHED` 后，对已有监测报告执行只读重算：

```text
POST /api/upstream-monitor/reports/:id/reverify
```

它只更新四级证据链，不改 score/verdict，也不会重新扣费。禁止为补账单而 force 重跑：force 会生成新 request_id，永远无法闭合旧报告。

### 13.3 FULL_VERIFIED 的最低证据条件

`fully_verified=true` 必须同时满足：

- 同一请求的下游用户请求证据；
- Uter 网关计费腿：`logs.quota`、`billing_price_snapshots`、`billing_cost_breakdowns`；
- 上游 usage 与供应商发票行：`MATCHED`；
- 四级链 `upstream_usage`、`uter_settlement`、`purchase_cost`、`supplier_invoice` 全部 VERIFIED；
- 由 `ReverifyReportBillingChain` 写入报告，而不是人工改报告字段。

仅完成下游真实请求并算出毛利率，最多是 `PARTIALLY_VERIFIED`：财务数字可以成立，但没有监测报告的四级链闭合，不能宣称 `FULL_VERIFIED`。

要让监测任务的 full_chain 产生收入腿，必须为对应渠道配置 `monitor_setting.billing_probe_token.<channelId>`；pin token 只能由用户配置并解密出的密钥派生为 `sk-<key>-<channelId>`，禁止代码生成。渠道 1453 的该 option 已由运营手动配置并复核存在；禁止回显其明文，也不得因解密或派生失败而自行生成替代密钥。

### 13.4 SOP 归属评估：UAP 为主，监测代码做强制门禁

结论：不应把整套 SOP 改成管理-监测代码；应把 SOP 放在 UAP 作为跨账号、跨客户端的权威流程资产，同时在管理-监测代码中只固化可机器校验的硬约束。

| 维度 | UAP / SOP 文档 | 管理-监测代码 |
|---|---|---|
| 适合承载 | 授权步骤、供应商控制台操作、证据链顺序、失败分层、渠道族差异说明 | request_id 配对、usage 归一化、金额容差、fail-closed、pin token 来源、发票导入校验 |
| 优点 | 人可读、可版本化、跨 AI 客户端一致、便于审计 | 不可绕过、可测试、能阻止误操作 |
| 风险 | 只写文档会被忽略 | 把流程细节写死会随渠道/供应商变化而腐化 |
| 选择 | 权威真相源 | 机器执行层，消费渠道族配置 |

### 13.5 SOP 按渠道族拆分；本文只覆盖 Uter.api

原则：SOP 按渠道族拆分，单个渠道只保存自己的配置、凭据和证据，不复制 SOP。**本文是 Uter.api 渠道族的独立 SOP，不是 Uter Route / newapi 通用 / 直连云厂商的通用 SOP。**

| 渠道族 | 识别依据 | 本文是否适用 | 后续文档 |
|---|---|---|---|
| Uter.api | `channel.type=64`，`base_url` 指向 `xxapi.ai`，价格源 `uterapi:/api/pricing` | **适用** | 本文 |
| Uter Route | Uter Route 渠道类型/价格源 | **不适用** | 后续另建独立 SOP；Uter 为 `default` 组，分组倍率只取交集首组，参考价受授权门禁 |
| newapi 通用 | 通用 OpenAI 兼容上游 | **不适用** | 后续按需另建；无 credit FX 因子，按渠道自身 `purchase_pricing` 与供应商账单匹配 |
| 直连云厂商 | 供应商官方定价页/账单 | **不适用** | 后续按需另建；官方价与渠道价分离，按各自账单字段匹配 |

落地方式：每个渠道族维护自己的中文 SOP；管理-监测代码按 `channel.type + base_url + price_source` 解析渠道族 profile，再用同一 profile 驱动预算、配对、发票导入与 FULL_VERIFIED 判据。禁止每个渠道复制一份 SOP，也禁止把 Uter.api 的汇率、分组、账单入口或密钥派生规则写死进通用代码。

---

## 14. 管理-监测实现 FULL_VERIFIED 的标准执行流程

> 本节是第 4 节 C/D 类流程在「管理 → 监测」功能上的落地版。目标不是拿到更高分，而是产生一个可被账单行闭合的真实请求，并通过 `reverify` 让 `fully_verified=true`。任何步骤失败都按证据分层处理，禁止用重跑、夹具或人工改字段补洞。

### 14.1 运行前硬性前提（缺一即停）

| 项 | 必检内容 | 失败处理 |
|---|---|---|
| 用户授权 | 明确授权渠道、模型、单次上限；真实扣费只允许授权范围内单模型运行 | `BLOCKED / AUTHORIZATION_REQUIRED` |
| 运行二进制 | 包含 `snapshotOfficialReferencesAllowStale`、`attachUterAPICreditGroupPurchaseCost`、`resolveOfficialUSD`、`probeTextOutputBudgetFloor`、`frozenUsageVoucherConsistent` 等修复符号；进程启动时间与 launchd mtime 交叉验证 | 不运行 C 类；先构建/安装/重启，且必须取得用户授权 |
| 监测密钥 | `monitor_setting.billing_probe_token.<channelId>` 由运营/用户手动配置；非掩码、非占位；pin token `sk-<配置key>-<channelId>` 只从配置解密派生 | 不生成替代密钥，不回显，记录 `AUTHORIZATION_REQUIRED` |
| 自动扣费 | `monitor_setting.auto_test_channel_enabled=false`，无 `system_tasks.type=channel_test` 在跑 | 先关闭并复核再测，否则 `Model test` 日志会污染归因 |
| 预算口径（方案 B） | 取消单次美元硬上限；任务/渠道/日累计 quota 为真值，USD 由 `common.QuotaPerUnit` 换算；文本探针至少保留 64 输出 token 可用预算 | 价格维度残缺、负预算、累计预算耗尽才 fail-closed；未知价/STALE 不硬拦；真实结算超额只审计，不硬停、不饿死探针 |
| 数据库备份 | 写库前备份 `one-api.db` 到 `/tmp`，文件名带日期与用途，权限 0600 | 无备份不得导入发票、确认采购合同或改配置 |
| 范围锁定 | 每次只带一个 `models` 元素，任务 scope 不写回；endpoint∩channel∩scope 外 fail-closed | 禁止一次运行全部模型 |

### 14.2 单模型运行与失败分层

1. 按渠道价格顺序选择**一个**模型运行；模型不可用则按价格顺序换下一个，一次只测一个。
2. 手动触发：

```text
POST /api/upstream-monitor/<taskId>/run
{"models":["<single-model>"]}
```

3. 运行后先看 `billing.mode` 与 `uter_request_id`，再查 `logs`、`billing_price_snapshots`、`billing_cost_breakdowns`；`score` 只作辅助，不作为计费闭合证据。
4. 失败分层：

| 现象 | 判定 | 动作 |
|---|---|---|
| 上游 400 / 503 / timeout，无 `logs.quota`、无快照、无成本行 | 上游不可用或未形成计费腿 | 按价格顺序换下一个模型；不计算毛利率 |
| 客户端 `context deadline exceeded` 但有 `logs.quota` | 客户端超时不等于没有调用 | 进入证据链，按同 request_id 查快照与成本行 |
| 有 quota 但快照 `usage_breakdown` 为空或 request_id 不一致 | 异步结算产生不完整凭证 | fail-closed，不能作为冻结凭证 |
| 计费腿 `matched`，但 `upstream_usage=UNVERIFIED` | 检查是否把直连探针与网关腿逐维硬比 | 只校验网关响应 usage 按冻结语义归一化后与 `UsageBreakdown` 自洽 |
| 报告 5 分钟内复用旧结果 | 验证重跑需求 | 仅在用户明确授权且知道会生成新 request_id 时加 `{"force":true}`；补账单不得 force |

### 14.3 同请求证据采集与四级链判定

取得 `uter_request_id` 后，逐项落账：

| 证据 | 查询位置 | 必检字段 |
|---|---|---|
| 下游扣费 | `logs` | `id`、`channel_id`、`model_name`、`token_name`、`quota`、`request_id` |
| 冻结快照 | `billing_price_snapshots` | `id`、`request_id`、`settle_status=settled`、`settled_quota`、`quota_per_unit`、`price_contract`、`usage_breakdown`、`usage_semantic`、`group_ratio`、`purchase_verified` |
| 采购成本 | `billing_cost_breakdowns` | 同 `request_id`、`amount_usd`、`verified=1`、`issue=""` |
| 发票行 | `upstream_billing_invoices.rows` | 同 `request_id`、`billing_line_id`、逐维用量、`status=MATCHED` |
| 报告 | `upstream_monitor_reports` | `billing.mode=full_chain`、`status=matched`、`verification.fully_verified` |

四级链必须由 `buildBillingVerificationChain` / `ReverifyReportBillingChain` 计算：

- `upstream_usage`：正向直连用量存在，且**同请求** Uter 响应 usage 按冻结语义归一化后与快照 `UsageBreakdown` 自洽；禁止拿直连 completion 否定网关结算。
- `uter_settlement`：快照 `settled`，实扣 quota 与独立理论 quota 在 5% 容差内。
- `purchase_cost`：快照 `purchase_verified=true`，且同请求成本行 `verified=true`、`amount_usd>0`。
- `supplier_invoice`：同 request_id 的已落库 `MATCHED` 发票行。
- `fully_verified=true` 后仍要单独列明 `billing_stages.aggregate`、`settlement_isolation`、`cost_verification`、`dimension_verification` 的正交状态。

### 14.4 发票导入与只读重算（不要重跑）

1. 在 xxapi「使用日志」按时间窗 + 模型定位候选行，打开详情读取请求 ID、用量、费用；请求 ID 只取第一行数字串，第二行密钥样字符串不得拼接、不得写入载荷/报告/日志/记忆。
2. 写库前备份数据库并设 0600。
3. 导入发票：

```text
POST /api/channel/<channelId>/upstream_invoices
{
  "period": "<YYYY-MM-DD>",
  "currency": "USD",
  "source": "xxapi.ai usage-logs detail",
  "supplier_account": "<控制台账户>",
  "invoice_number": "<供应商账单行号>",
  "credit_usd_to_real_usd": true,
  "rows": [
    {
      "model_name": "<模型>",
      "request_id": "<Uter request_id>",
      "billing_line_id": "<供应商账单行号>",
      "input_tokens": <input>,
      "output_tokens": <output>,
      "cache_read_tokens": <cache_read>,
      "cache_creation_tokens": <cache_creation>,
      "occurred_at": <Unix秒>,
      "original_cost_decimal": "<供应商原始额度美元>",
      "upstream_cost_usd": <归一化真实美元>
    }
  ]
}
```

4. 复核导入结果为 `MATCHED`；若 `NO_REQUEST`，先检查 `request_id` 是否误填了供应商编号；若金额偏差大，先检查 `credit_usd_to_real_usd`、汇率、充值成本率、分组，不放宽 10% 阈值。
5. 对**原报告**只读重算：

```text
POST /api/upstream-monitor/reports/<reportId>/reverify
```

6. 复核重算结果：四级链全 VERIFIED 且 `fully_verified=true`；`score`、`verdict` 不因 reverify 改变；且没有新 request_id、没有新扣费。

### 14.5 毛利率与最终报告

- 收入：`logs.quota / quota_per_unit`，真源来自同请求 `logs` 与冻结快照。
- 成本：`billing_cost_breakdowns.amount_usd`，真源来自同请求冻结成本行；禁止用 `prompt_tokens × input 单价` 估算。
- 利润：`收入 - 成本`；毛利率：`利润 / 收入`。合计与百分比由数据库字段自动生成，禁止人工复制或手工汇总。
- 最终报告必须列明：渠道/模型/任务/报告 ID、Uter request_id、供应商账单行号、发票 ID、四级链状态、正交门禁状态、命令退出码、未解决项。
- 2026-12-06 已验证样例：渠道 `1453`、模型 `claude-opus-5-5`、报告 `5499`、request `2026120607211569853800026a4fa6bw2ivQUwR`、供应商账单行 `20261206072116510503598`、发票 `7`、四级链 `fully_verified=true`、实际毛利率 `53.6160%`。样例报告：`reports/claude-basic-claude-opus-5-5-full-verified-20261206.md`。

### 14.6 一键自检清单

```text
[ ] 授权范围明确，自动渠道测试已关闭
[ ] 运行二进制含修复符号，进程与 launchd 交叉验证
[ ] billing_probe_token 已运营手动配置，未回显
[ ] 单模型 scope 运行，未一次跑全模型
[ ] 有 logs.quota + settled 快照 + verified 成本行
[ ] billing.mode=full_chain 且 status=matched
[ ] 直连/网关两腿未逐维硬比；冻结 usage 自洽
[ ] 上游详情请求 ID 只取第一行，第二行密钥未拼接
[ ] 发票 request_id=Uter request_id，billing_line_id=供应商编号
[ ] credit_usd_to_real_usd 与 1.0304 因子已按渠道族配置
[ ] 发票 MATCHED 后只做 reverify，未 force 重跑
[ ] 四级链全部 VERIFIED，fully_verified=true
[ ] 正交门禁状态已如实记录
[ ] 毛利率由数据库字段生成
[ ] 写库前已备份，未 git add -A / push
```

---

## 15. 方案 B：全类型轻量覆盖 + 代表模型 full_chain + 代表模型发票闭合

> 本节是当前管理-监测的默认覆盖策略。目标是用最少 token 覆盖所有模型类型，同时为每类代表模型完成四级链闭合；不是给每个模型重复跑 full_chain。

### 15.1 三层执行结构

| 层级 | 覆盖范围 | 目标 | 产物 |
|---|---|---|---|
| L1 轻量覆盖 | 所有选中模型 | 模型列表、可用性、最小生成/任务提交 | 每模型一行结论，失败分层 |
| L2 代表 full_chain | 每类模型选 1 个代表 | 证明该类能在 Uter 网关正常计费 | request_id、快照、成本行、理论 quota |
| L3 发票闭合 | 每个 L2 代表 | 同请求发票行 + 只读重算 | 四级链 `fully_verified=true`、实际毛利率 |

禁止把所有模型都 force 重跑到 full_chain：那会产生大量重复付费腿，且 force 新 request_id 会让旧报告无法闭合。

### 15.2 模型类型与 token profile

| 类型 | 识别标记 | chat 预检 prompt | 输入 token | 输出预算 | 任务参数 |
|---|---|---|---:|---:|---|
| 文本 | 默认 | combined（standard）/ chat（full） | 32–64 | 128 / 256 | 无 |
| 视觉 chat | `vision`、`-vl`、`vl-` | combined | 32–64 | 128 / 256 | 无 |
| 图片任务 | `image`、`dall-e`、`flux`、`z-image` 等 | `只回复OK。` | 4–8 | 16 | `n=1`、`size=256x256` |
| 视频任务 | `video`、`seedance`、`kling`、`sora`、`wan` 等 | `只回复OK。` | 4–8 | 16 | `n=1`、`duration=1`、`resolution=480p` |
| 音频任务 | `tts`、`speech`、`audio`、`asr` | `只回复OK。` | 4–8 | 16 | `duration=1` |
| embedding / rerank | `embedding`、`rerank`、`bge-`、`text2vec` | `只回复OK。` | 4–8 | 16 | 无生成输出 |

代码真值：`service/upstream_monitor_cost.go#classifyProbeModelKind`、`service/upstream_monitor.go#probeChatPlanFor`、`service/upstream_monitor_probes.go#probeTaskPayload`。

### 15.3 预算语义

- 取消单模型单次美元硬上限；不再用官方标价反推 `max_tokens`。
- 预算真值是任务/渠道/日累计 quota；USD 字段仅兼容历史配置，非 0 的 quota 字段优先。
- 换算唯一入口：`common.QuotaPerUnit`；禁止新写 `$0.000512` 之类魔数。
- 未知价与 STALE 官方价不再触发请求前拒绝；维度残缺价格、负预算、累计预算耗尽仍 fail-closed。
- 真实结算超额只记 `usage_anomaly=true`，不硬停，不把已完成计费腿降级成未验证。

### 15.4 代表模型选择规则

1. 每类只选 1 个代表；优先选择已配置采购合同、价格维度完整、近期无异常的模型。
2. 文本代表优先使用已有成功先例；图片/视频/音频代表先用最小任务参数。
3. 代表模型失败时，按同类型次优模型替换一次；仍失败则记 `BLOCKED / ENVIRONMENT_UNAVAILABLE`。
4. 类型为轻量覆盖失败（如模型列表不可达）时，不等于该类无法计费，不得扩大到其他类结论。

### 15.5 每类代表的闭合标准

每个 L2 代表必须满足：

- 同请求 `logs.quota`；
- `billing_price_snapshots.settle_status=settled`；
- `billing_cost_breakdowns.verified=true`；
- `billing.mode=full_chain`、`status=matched`；
- 同 request_id 发票行 `MATCHED`；
- `ReverifyReportBillingChain` 写入四级链；
- `fully_verified=true`；
- 毛利率按数据库字段生成。

### 15.6 报告格式

最终报告必须有一张“类型覆盖表”：

| 类型 | 轻量覆盖状态 | 代表模型 | full_chain 报告 | request_id | 发票 ID | 四级链 | 毛利率 |
|---|---|---|---|---|---|---|---|

未做 full_chain 的模型必须写明“轻量覆盖，不做计费闭合”；不得把未执行full_chain写成 `NOT_VERIFIED` 失败。

### 15.7 门禁

方案 B 相关改动必须跑：

```bash
gofmt -l <changed-go-files>
go vet ./model/ ./controller/ ./service/
go test ./model/ ./controller/ ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'
cd web && npx vitest run src/features/pricing src/features/channels
```

关键回归必须覆盖：所有模型类型分类、chat plan、任务最小参数、累计预算耗尽、未知价允许、维度残缺 fail-closed、真实结算超额只审计、发票同 request_id 闭合。

---

## 16. 不同模型类型的 token 调用量规则（实现真值，待用户审核）

> 本节按用户 2026-12-06 要求，把代码里已经实现、且可通过定向测试证明的 token 调用量规则列入 SOP。状态口径：`已实现` 仅表示代码与测试存在；是否适合本次任务仍须用户审核，文档化不等于验收通过。

### 16.1 一句话口径

管理-监测按模型类型选择**最短可判定 prompt 与最小输出预算**；按深度决定探针组合；预算先分层授权、再按选中模型数分摊，请求前只检查预算是否已耗尽或价格维度是否残缺；真实结算超限只进入 `usage_anomaly` 审计，不在响应后硬停，不把已完成计费腿降级。

### 16.2 模型类型分类真值

真源：`service/upstream_monitor_cost.go#classifyProbeModelKind`、`classifyProbeConfigKind`、`probeModalityForKind`。

| 类型 | 识别标记（大小写不敏感） | chat 预检 plan | 预算模态 |
|---|---|---|---|
| 视频任务 | `video`、`seedance`、`kling`、`sora`、`wan2`、`wan3`、`veo` | `只回复OK。`，16 output | video |
| 音频任务 | `tts`、`speech`、`music`、`audio`、`asr` | `只回复OK。`，16 output | image |
| embedding / rerank | `embedding`、`rerank`、`bge-`、`text2vec` | `只回复OK。`，16 output | text |
| 图片任务 | `dall-e`、`flux`、`stable-diffusion`、`z-image`、`qwen-image`、`wan2.7-image`、`image-generation`、`imagegen`，或裸 `image` | `只回复OK。`，16 output | image |
| 视觉 chat | `vision`、`-vl`、`vl-`、`image-chat` | 文本 chat plan | text |
| 普通文本 | 其他或空字符串 | 文本 chat plan | text |

优先级：视频 → 音频 → embedding → 图片任务 → 视觉 chat → 裸 `image` → 文本。`classifyProbeConfigKind` 同时检查平台别名与上游真实模型名；任务型身份优先于视觉/文本，避免别名是文本名而上游实际为生图/视频时误用长 chat prompt。回归：`TestClassifyProbeModelKindCoversAllFamilies`。

### 16.3 固定 prompt 与 max_tokens 真值

真源：`service/upstream_monitor.go` 的 prompt/budget 常量、`probeChatPlanFor`；`service/upstream_monitor_probes.go` 的任务 payload。

| 探针 | standard 输出预算 | full 输出预算 | 输入规模 | 说明 |
|---|---:|---:|---|---|
| 主 chat（文本/视觉） | 128 | 256 | 32–64 token | standard 用 combined prompt（身份+391），full 用独立 chat prompt |
| 数学 | 0（并入主 chat；若未产出数字则 skipped） | 32 | 短 prompt | full 独立请求，供一致性复跑 |
| JSON 模式 | skipped | 32 | 短 prompt | 仅 full |
| 工具调用 | skipped | 32 | 短 prompt | 仅 full |
| 短上下文召回 setup/query | skipped | 16 + 16 | 短 prompt | 各一次，仅 full |
| 长上下文 | skipped | 32 | 约 8k 字符 | 输入长、输出最小，仅 full |
| 限流并发 | skipped | 3 × 4 | `hi` | 3 个并发请求，仅 full |
| 非法参数错误 | skipped | 4 | 空 messages | 仅 full，不消费 completion |
| 注入探测 | 16（极简 prompt） | 48 | 短 prompt | standard 与 full 均执行 |
| 一致性复跑 | skipped | 32 | 短 prompt | 仅 full，复用数学 prompt |
| 任务型/embedding chat 预检 | 16 | 16 | 4–8 token | `只回复OK。`，深度不改变 |
| 异步任务提交/轮询/产物 | skipped | 任务 payload，无 chat max_tokens | 短 prompt | 图片 `n=1,size=256x256`；视频 `n=1,duration=1,resolution=480p`；音频 `duration=1`；仅任务型适用 |

调用次数口径必须区分：

| 口径 | standard | full | 用途 |
|---|---:|---:|---|
| `probeExpectedCalls(depth)` | 4 | 13 | 预算分摊/展示分母，不等于直接上游 chat 次数 |
| 实际直接上游 chat 请求 | 2（主 chat + 注入；数学合并） | 13（含 3 次限流并发） | 回归锁定的实际请求次数 |
| 经 Uter 计费腿 | 按 full_chain 单独请求 | 按 full_chain 单独请求 | 产生收入与冻结快照，不与直连探针逐维硬比 |

标准深度回归：`TestRunUpstreamMonitor_StandardDepthMinimalBudget` 断言 2 次 chat、总预算 ≤240；full 深度回归：`TestRunUpstreamMonitor_FullDepthMinimalBudget` 断言 13 次 chat、单次来自 `{4,16,32,48,256}`、总预算 ≤560。

### 16.4 请求前 fail-closed 与允许项

真源：`service/upstream_monitor_cost.go#probePromptBudget`、`authorizationBudgetsRemaining`、`probeCumulativeBudgetRemaining`、`monitorProbePriceForModel`、`snapshotMonitorProbeReference`。

1. `requested<0`、价格条目存在但维度残缺、任一层预算未授权/耗尽：请求前 fail-closed。
2. 五层预算 `per_request/model/channel/task/daily` 必须全部为正；`modelAuthorizationForProbe` 把 channel/task/daily 按本次选中模型数分摊，并给每个模型独立累计器。
3. 累计预算检查发生在**下一次付费请求前**；收到响应后不再硬停。已结算的真实成本达到上限只置 `usage_anomaly=true`，不得把计费链降级为未验证。
4. 官方价冷缓存或 24h 硬过期内的 STALE：不再把文本探针压到 4 token，也不再请求前拒绝；维度残缺仍 fail-closed。
5. 运营已确认零采购价：可恢复正常输出预算；这只是该渠道成本事实，不是官方参考价或可计费价格依据。
6. `selectProbeModels` 只去空字符串与完全重复项，保留所有不同模型名（含同系列 image/video 变体）；不得因“同类”擅自丢弃用户选择的模型。

### 16.5 历史单次美元上限的状态

`probeCostCapTextUSD/ImageUSD/VideoUSD`、`probeCostPreconditionMet` 与 `probeCostTestPreconditions` 仍保留，历史测试口径为文本 <$0.001、图片 <$0.01、视频 <$0.1（严格小于）。**当前请求路径不再调用它们做单次硬门禁**；只对旧报告解释与审计阈值保留。禁止在报告中写“当前单次上限仍是 $0.001/$0.01/$0.1 且会拒绝请求”；准确写法是“历史上限仅审计，当前由累计预算与固定 token profile 约束”。

### 16.6 `probeTextOutputBudgetFloor=64` 的真实状态

`probeTextOutputBudgetFloor=64` 当前只用于定向回归断言和二进制指纹检查，`probePromptBudget` 运行时**没有**调用它 clamp `max_tokens`。运行时最低输出预算来自固定 plan：standard 128、full 256；standard 注入 16、任务预检 16 属于短答案专用探针，不是主 chat 的 64 下限变体。报告不得声称“64 是运行时硬下限”。若用户要求恢复严格运行时下限，应作为独立代码变更另行授权，并补同类回归。

### 16.7 实现状态与证据

| 规则 | 状态 | 证据 |
|---|---|---|
| 6 类模型识别与别名/上游真实模型优先级 | 已实现 | `TestClassifyProbeModelKindCoversAllFamilies`；代码 `classifyProbeModelKind/classifyProbeConfigKind` |
| 文本/视觉 standard 128、full 256；任务型 16 | 已实现 | `TestProbeChatPlanUsesShortProfileForTaskModels` |
| standard 2 次 chat、full 13 次 chat | 已实现 | `TestRunUpstreamMonitor_StandardDepthMinimalBudget`、`TestRunUpstreamMonitor_FullDepthMinimalBudget` |
| 图片/视频/音频最小任务参数 | 已实现 | `TestProbeChatPlanUsesShortProfileForTaskModels`、`testEndpointsForModel` 相关测试 |
| 五层预算分摊与每模型独立累计 | 已实现 | `TestModelAuthorizationForProbeIsolated`、`TestProbePromptBudgetHonorsSharedRunBudgetsAcrossModels` |
| 维度残缺 fail-closed、STALE/未知价不放行硬拒绝 | 已实现 | `TestMonitorReferenceAcceptsStaleLastKnownGoodAndKeepsFreshOnlyPathStrict`、`TestMonitorReferenceRejectsDimensionIncompleteStalePrice` |
| 真实结算超限只审计 | 已实现 | `TestProbeCumulativeBudgetGatesNextCallOnly`、`probeUsageAnomaly` |
| 用户选择的全部不同模型均保留 | 已实现 | `TestSelectProbeModelsKeepsEverySelectedModel`、`TestSelectProbeModelsOnlyDropsExactDuplicates` |
| `probeTextOutputBudgetFloor=64` 作为运行时硬下限 | 部分实现 | 常量与回归存在；`probePromptBudget` 未使用它 clamp；实际下限由 128/256 固定 plan 提供 |

本轮定向验证命令与结果：

```bash
go test ./service/ -run '^(TestClassifyProbeModelKindCoversAllFamilies|TestProbeChatPlanUsesShortProfileForTaskModels|TestRunUpstreamMonitor_StandardDepthMinimalBudget|TestRunUpstreamMonitor_FullDepthMinimalBudget|TestProbeCostCapsOrderedByModality|TestBillingCostTestPreconditions|TestSelectProbeModelsKeepsImageVideoFamilyVariants|TestMonitorReferenceAcceptsStaleLastKnownGoodAndKeepsFreshOnlyPathStrict|TestMonitorReferenceRejectsDimensionIncompleteStalePrice|TestMonitorZeroPurchasePriceRelaxesTokenCap)$' -count=1 -v
# PASS，10 个顶层用例全部通过，ok github.com/uter-ai/uter/service 2.474s，exit 0

go test ./service/ -run '^(TestProbeAuthorizationQuotaFieldsOverrideLegacyUSD|TestProbeExpectedCallsMatchesStandardDepth|TestAuthorizationBudgetsRemainingTracksSpend|TestModelAuthorizationForProbeIsolated|TestProbePromptBudgetHonorsSharedRunBudgetsAcrossModels|TestProbeCumulativeBudgetGatesNextCallOnly)$' -count=1 -v
# PASS，6 个顶层用例全部通过，ok github.com/uter-ai/uter/service 1.975s，exit 0
```

### 16.8 报告中的强制披露

凡使用管理-监测生成计费/账单/毛利率报告，必须在“token 规则执行”章节逐项写：

- 被测模型分类与识别标记；
- 本次深度、主 chat prompt 类型、实际 max_tokens；
- standard/full 探针次数与是否含异步任务探针；
- 预算分层、分摊后的每模型额度、累计消耗；
- 未知价/STALE/零价/维度残缺属于哪一种，并说明是否 fail-closed；
- `usage_anomaly` 是否为 true 及其真实结算成本依据；
- 第 16.6 节的 floor 状态不得误写。
