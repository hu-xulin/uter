# 计费与账单测试标准 SOP（含最佳实践）

> 适用范围：一切涉及真实扣费、计费准确性、账单核对、毛利核算的测试与验证。
> 依据：2026-10-23 ～ 2026-12-06 历次真实测试的时间线与事故复盘；仓库红线见 `.agents/context/PROJECT-CONTEXT.md` 与 `AGENTS.md`。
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
6. **预算前提**：单模型单次文本 < $0.001、图像 < $0.01、视频 < $0.1（strictly less，等于上限拒绝）；成本缺失/非法一律 fail-closed。超预算只记 `usage_anomaly=true` 审计，**不得硬停**（硬停会破坏 full_chain，让 math/注入/计费对账全部跳过）。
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

- Uter.api / Uter Route 走 ratio 路径：
  `round((P + CR×cacheRatio + CW×ccRatio + C×completionRatio) × modelRatio × groupRatio)`
  **不除 1e6**。「公式 23 vs 实际 46」是误用 tiered 路径（`/1e6×500000`=×0.5）造成的错觉。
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
9. **Step 8 闭合账单**：为**同一请求**取得上游账单行（CSV 提供或控制台导出），经 `POST /api/channel/:id/upstream_invoices` 导入；已有报告用只读重算 `POST /api/upstream-monitor/reports/:id/reverify`（`ReverifyReportBillingChain`）更新四级链，不改 score/verdict，避免重复扣费。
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
| 12 | 监测任务 0/100，原因却是 `probe cost cap exceeded` | 官方价缓存 TTL 15 分钟；展示路径允许 STALE，监测预算路径只读 FRESH，STALE 被当未知价 | 预算钳制在 24h 硬过期前接受 STALE last-known-good；自动定价/理论配额仍走 FRESH-only；冷缓存/EXPIRED/维度残缺继续 fail-closed |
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
  "cost_verification_authorized": true,
  "balance_delta_usd": 0,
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

Uter.api / xxapi.ai 渠道必须设置 `credit_usd_to_real_usd=true`；导入层用唯一因子 `充值成本率 ÷ USDExchangeRate` 把「额度美元」归一为真实美元，因子非法即 fail-closed。禁止人工填一个看起来相近的真实美元金额绕过归一化。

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

### 13.5 SOP 跟渠道族，不跟单个渠道

每个渠道族共用一套 SOP；单个渠道只保存自己的配置、凭据和证据，不复制 SOP。

| 渠道族 | 识别依据 | 共用 SOP 要点 |
|---|---|---|
| Uter.api | `channel.type=64`，`base_url` 指向 xxapi.ai，价格源 `uterapi:/api/pricing` | 额度美元归一化、充值成本率 `1.0304`、`Claude-kiro` 分组、xxapi 详情内匹配 |
| Uter Route | Uter Route 渠道类型/价格源 | Uter 为 `default` 组，分组倍率只取交集首组，参考价受授权门禁 |
| newapi 通用 | 通用 OpenAI 兼容上游 | 无 credit FX 因子，按渠道自身 `purchase_pricing` 与供应商账单匹配 |
| 直连云厂商 | 供应商官方定价页/账单 | 官方价与渠道价分离，按各自账单字段匹配 |

落地方式：在 UAP 中维护一份中文权威 SOP 与按渠道族的附录；管理-监测代码按 `channel.type + base_url + price_source` 解析渠道族 profile，再用同一 profile 驱动预算、配对、发票导入与 FULL_VERIFIED 判据。禁止每个渠道复制一份 SOP，也禁止把某个渠道的汇率/分组写死进通用代码。
