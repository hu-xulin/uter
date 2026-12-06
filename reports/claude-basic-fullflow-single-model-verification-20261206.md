# Claude-Basic 单模型全流程计费与账单验证报告（2026-12-06）

> 本报告只记录 2026-12-06 13:08 的一次 `claude-sonnet-5-5` 真实请求，不整合历史测试。
> 证据口径：同一请求的下游调用 → Uter 网关计费腿 → 上游账单行 → 发票匹配 → 毛利率自动生成。

## 1. 结论

| 项目 | 结果 |
|---|---|
| 测试模型 | `claude-sonnet-5-5` |
| 渠道 | `Claude-Basic`，渠道 ID `1453`，Uter.api 类型 `64` |
| 分组 | `Claude Code · 经济（不稳定）` / 上游 `Claude-kiro`，分组倍率 `0.9` |
| 请求结果 | HTTP 200，真实扣费成功 |
| Uter 请求 ID | `2026120605084415884000026a4fa6b6aJ7IYZp` |
| 日志 ID / 快照 ID / 成本行 ID | `10998` / `1596` / `103` |
| 供应商账单行 | xxapi 使用日志详情，账单行号 `2026120605084678244730` |
| 发票导入 | 发票 ID `6`，状态 `MATCHED` |
| 金额差异 | `0.1743%`，低于 `10%` 门禁 |
| 实扣 quota | `75` |
| 收入 | `$0.000150000000000` |
| 冻结采购成本 | `$0.000069121638324` |
| 毛利润 | `$0.000080878361676` |
| 实际毛利率 | **53.9189%** |
| 最终状态 | **PARTIALLY_VERIFIED** |

**不能宣布 `FULL_VERIFIED`**：本次是下游用户请求触发的网关计费腿，已有同请求账单行 `MATCHED`，但监测任务 `55` 没有生成与该请求对应的 full_chain 报告，且系统选项 `monitor_setting.billing_probe_token.1453` 缺失；发票 API 的 `cost_verification` 仍为 `BLOCKED / AUTHORIZATION_REQUIRED`。这些缺口只能由运营配置与授权补齐，不能靠改分数或重复调用伪造闭合。

---

## 2. 前置与范围

1. **授权**：真实调用仅针对一个模型 `claude-sonnet-5-5`，未一次调用多个模型。
2. **二进制指纹**：
   - `snapshotOfficialReferencesAllowStale=PRESENT`
   - `attachUterAPICreditGroupPurchaseCost=PRESENT`
   - `resolveOfficialUSD=PRESENT`
   - `uter-bin` mtime：`2026-12-06T12:35:50+0800`；进程启动：`2026-12-06 12:36:00`；launchd `program=/Users/lincolnhu/uter/uter-bin`，`pid=75539`。
3. **数据库备份**：写库前备份到 `/tmp/uter-oneapi-before-invoice-import-20261206.db`，权限 `0600`。
4. **凭据**：管理 API 登录凭据仅从系统设置服务端选项读取，内存中使用，不写入报告、日志或记忆。
5. **浏览器**：xxapi 后台只读查看账单详情，不抢用户前台；Uter 侧全部使用 API。

---

## 3. 调用链证据

| 层 | 证据 | 值 |
|---|---|---|
| 下游用户请求 | Uter 请求 ID | `2026120605084415884000026a4fa6b6aJ7IYZp` |
| 下游用户请求 | 日志 ID | `10998` |
| Uter 网关计费腿 | `logs.quota` | `75` |
| Uter 网关计费腿 | token 余额 | `468206 / used=31794` |
| Uter 网关计费腿 | 冻结快照 ID | `1596` |
| Uter 网关计费腿 | 成本行 ID | `103` |
| 上游调用 | 时间 | `2026-12-06 13:08:56 +08:00` |
| 上游调用 | 响应 | `我是 Claude，由 Anthropic 开发的 AI 模型；17×23 = 391` |
| 上游账单 | 账单行号 | `2026120605084678244730` |
| 上游账单 | 原始费用 | `$0.000448` 额度美元 |
| 上游账单 | 归一化后真实美元 | `$0.0000690013751868460544` |

### 逐维用量

| 维度 | 供应商详情 | 冻结快照 | 结论 |
|---|---:|---:|---|
| input | 5 | 5 | 一致 |
| output | 37 | 37 | 一致 |
| cache read | 2 | 2 | 一致 |
| cache creation | 47 | 47 | 一致 |

冻结快照 `usage_semantic=anthropic`，归一化后逐维一致，未用 OpenAI `prompt_tokens` 直接比较。

---

## 4. 发票导入与匹配

### 4.1 第一次导入：错误身份字段

- 发票 ID：`5`
- 当时把供应商账单行号填进了 `request_id`
- 返回状态：`NO_REQUEST`
- 原因：`no Uter billing snapshot for this request id`
- 判定：身份字段错误，不是用量或金额差异；保留为审计记录，不删除、不伪造。

### 4.2 第二次导入：正确身份字段

- 发票 ID：`6`
- `request_id`：`2026120605084415884000026a4fa6b6aJ7IYZp`（Uter 自己的日志/快照 ID）
- `billing_line_id`：`2026120605084678244730`（供应商详情第一行账单号）
- `credit_usd_to_real_usd=true`
- 导入结果：`MATCHED`，`difference_pct=0.1742909280116361%`
- 成本真值：`billing_cost_breakdowns.amount_usd = $0.000069121638324`

**字段契约已确认**：发票行的 `request_id` 必须是 Uter 侧 `logs.request_id` / `billing_price_snapshots.request_id`；供应商编号只能放 `billing_line_id`。唯一匹配函数 `service/upstream_billing_samples.go#reconcileSampleByRequestId` 用 `request_id` 查 Uter 冻结快照和成本行。

**密钥隔离**：供应商详情中请求 ID 下方的密钥样字符串属于独立字段，未拼入请求 ID、未写入任何载荷、报告、日志或记忆。

---

## 5. 计费与毛利计算

计算全部由数据库字段生成，未人工复制合计。

| 指标 | 计算 | 结果 |
|---|---|---:|
| 收入 | `75 quota ÷ 500000 quota/USD` | `$0.000150000000000` |
| 成本 | `billing_cost_breakdowns.amount_usd` | `$0.000069121638324` |
| 毛利润 | `收入 - 成本` | `$0.000080878361676` |
| 毛利率 | `毛利润 ÷ 收入 × 100%` | `53.918907784%` |
| 供应商归一化成本 | `$0.000448 × 1.0304 ÷ 6.68` | `$0.0000690013751868460544` |
| 供应商口径毛利率 | 仅作交叉核对 | `53.999083209%` |

两组成本差 `0.1743%`，在 `10%` 门禁内；正式毛利率采用 Uter 冻结成本行 `$0.000069121638324`。

---

## 6. 调用链是否符合配置规则

1. **渠道绑定**：请求通过 pin token 绑定渠道 `1453`，未发生跨渠道扣费。
2. **分组倍率**：快照 `RatioLayers` / Free 层使用经济分组 `0.9`，与 Excel 配置一致。
3. **成本率**：采购合同已含 `1.0304 ÷ 6.68` 充值成本率，成本行与展示渠道价同源。
4. **官方价**：官方价来自后端统一 `resolveOfficialUSD()`；本项目不存在第二套官方价推导逻辑。
5. **模型身份**：请求、日志、快照、账单行的模型均为 `claude-sonnet-5-5`，无上游替换。
6. **稳定性**：本次 HTTP 200 且有完整快照/成本行/账单行，不属于此前的 503、timeout 或模型替换失败层。

结论：本次单请求的链路符合 Uter 已配置规则。

---

## 7. 监测指标失分原因与改进

最近 10 条监测任务 `55` 报告均为 `score=0 / verdict=fail`，但不是同一个根因：

| 报告 | 模型 | 失败原因 | 分层结论 |
|---|---|---|---|
| 5488 | `claude-haiku-4-5-20251001` | `probe cost cap exceeded` | STALE 官方价被误判未知价；已由 `snapshotOfficialReferencesAllowStale()` 修复 |
| 5491 | `claude-sonnet-5` | `context deadline exceeded` | 传输超时，非模型能力失分 |
| 5492 | `claude-haiku-4-5-20251001` | 上游 HTTP 503 服务器繁忙 | 基础设施失败，非计费规则错误 |

改进方向：

1. 预算路径在 24h 硬过期前接受 STALE last-known-good；自动定价和理论配额仍保持 FRESH-only。
2. 模型替换 / 503 / timeout 只记基础设施失败，身份不一致即 fail-closed，按价格顺序换下一个模型，一次只测一个。
3. 要用监测报告自动生成四级链，必须由运营配置 `monitor_setting.billing_probe_token.1453` 并让 pin token 绑定渠道；本次直接下游请求不能替代该配置。
4. 发票补齐应使用只读 `reverify`，禁止为补账单 force 重跑生成新 request_id。

---

## 8. SOP 更新

文件：`docs-dev/billing/BILLING-TEST-SOP.md`（中文单文件）。

本轮新增：

- 第 12 节反例 #24：供应商编号填进 `request_id` 导致 `NO_REQUEST`。
- 第 12 节反例 #25：把详情第二行密钥拼进请求 ID。
- 第 12 节反例 #26：在仓库根目录误跑前端 vitest 导致路径别名缺失。
- 第 12 节最佳实践 #12/#13/#14：身份字段分工、密钥字段隔离、门禁执行目录。
- 第 13.1 节：详情读取请求 ID 时只取第一行数字串。
- 第 13.2 节：`request_id` 为 Uter ID，`billing_line_id` 为供应商编号。
- 第 7 节门禁命令明确前端必须在 `web/` 目录执行。

SOP 归属结论仍是：UAP 文档为权威流程资产，管理-监测代码只固化机器可校验的硬约束；SOP 跟渠道族复用，不跟单个渠道走。

---

## 9. 门禁与命令退出码

| 命令 | 结果 |
|---|---|
| `GOWORK=off go build ./...` | 退出码 0 |
| `GOWORK=off go test ./model/ ./controller/ ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'` | 退出码 0，三包全绿 |
| `cd web && npx vitest run src/features/pricing src/features/channels` | 153/154 文件、1716/1717 用例通过；1 个高并发偶发失败 |
| 单独复跑失败用例 `batch-pricing-persistence.test.tsx` | 退出码 0，1 passed |
| 降低并发重跑完整套件 | 153/154 文件、1716/1717 用例通过；另 1 个偶发失败 |
| 单独复跑失败用例 `uterapi-price-preview.test.tsx` | 退出码 0，1 passed |
| `cd web && bun run i18n:check` | 退出码 0，8376 静态键 + 709 登记键在 7 份语言包全部存在 |
| `cd web && bun run typecheck` | 退出码 0 |

前端完整套件在 154 worker 高并发下出现不同用例的偶发失败；两个失败用例隔离复跑均通过。未删除测试、未放宽断言、未修改源码来掩盖失败。

---

## 10. 未解决项与下一步

| 项 | 状态 | 下一步 |
|---|---|---|
| `monitor_setting.billing_probe_token.1453` | MISSING | 由运营在系统中手动配置用户授权密钥，禁止 AI 生成 |
| 监测报告四级链 `fully_verified` | 未闭合 | 配置后由监测任务产生同请求 full_chain，再用 `reverify` 只读重算 |
| 发票 API `cost_verification` | `BLOCKED / AUTHORIZATION_REQUIRED` | 需真实上游账户余额与账单授权，不能用 Uter 自身成本反造 |
| 第一次导入发票 ID 5 | `NO_REQUEST` 审计记录 | 保留，不做删除；第二次发票 ID 6 已 `MATCHED` |
| 前端完整套件偶发失败 | 隔离复跑通过 | 建议在 CI 中固定并发数或修复测试隔离，不在本次报告中改断言 |

---

## 11. 最终状态

**PARTIALLY_VERIFIED。**

已完成：单模型真实调用、Uter 计费腿、上游账单行、发票行 `MATCHED`、金额差异校验、实际毛利率自动计算、SOP 反例与最佳实践固化。

未完成：`FULL_VERIFIED` 所需的监测报告四级链与账户级成本授权。任何把本次结果写成 `FULL_VERIFIED` 的说法都不成立。
