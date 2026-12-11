# 上游账单对账 SOP：Uter-API / xxapi.ai 额度美元归一化（2026-12-06）

## 0. 适用范围与一句话结论

适用范围：Uter-API / xxapi.ai 系渠道（`constant.ChannelTypeUterAPI = 64`，以及 base URL 指向 `xxapi.ai` 的兼容渠道）的真实账单导出、发票导入、逐请求计费对账、四级账单链复核。

**一句话结论**：xxapi.ai 账单里的 `$0.0001` 是「额度美元」面值，不是真实美元；与 Uter 的 `billing_cost_breakdowns.amount_usd`（真实美元）比较前，必须先按 `× 充值成本率 ÷ USDExchangeRate` 归一化。不归一化会得到约 6.5–8 倍的假成本差异，并把真实账单误判为 `MISMATCHED`。

---

## 1. 权威口径（唯一真源）

| 项 | 真源 | 说明 |
|---|---|---|
| 充值成本率 | 系统设置 → 渠道管理 → 优特-API → 充值成本率；代码默认 `DefaultUterAPICreditPurchaseCostRate = 1.0304` | 运营实测充值 ¥51.52 到账 $50 额度美元，即每 1 额度美元实付 ¥1.0304 |
| 市场美元汇率 | `operation_setting.USDExchangeRate`（A） | 当前现网值从 DB/配置读取；不得硬编码假设 |
| 换算公式 | `service/uterapi_credit_exchange_rate.go#UterAPICreditUSDToRealUSDFactor` | `real_usd = credit_usd × 充值成本率 ÷ USDExchangeRate` |
| 渠道价公式 | `docs-dev/xxapi-billing-reconciliation-2026-12-02.md` | `真实渠道价 = 官方价(额度美元面值) × 分组倍率 × 充值成本率 ÷ USD 汇率` |
| 分组对应 | 系统设置 → 渠道管理 → 优特-API → 分组 | 例如 CSV 的“经济（不稳定）”对应 Uter 采购来源 `Claude-kiro`；不要按中文名猜 |
| 历史对账判据 | `reports/claude-basic-billing-verification-20261202.md` 第 4–6 节 | 同 request_id + token 用量逐项一致即“账单逐请求对账通过”；账单费用与网关成本不要求相等 |

### 1.1 必须区分的三个金额单位

1. **额度美元（credit USD）**：xxapi.ai 控制台导出账单里的 `$` 金额，面值口径，`¥1 → $1 额度`。
2. **人民币真实成本**：`credit_usd × 1.0304`。
3. **真实美元（real USD）**：`人民币真实成本 ÷ USDExchangeRate`，与 Uter 成本行同单位。

任何跨单位比较都必须先归一；禁止拿额度美元直接减真实美元。

### 1.2 采购合同口径

- 采购价目前**按渠道价采购**，计价规则**按上游渠道规则**。
- `channel_model_pricing.purchase_pricing` 是这套渠道价 + 上游规则的**镜像快照**，不是另谈的议价合同；`pricing.mode` / `pricing.billing_expr` 必须保持上游规则形态。
- `verified` 只表示这份镜像是否已被真实账单证据确认，不表示另有一套采购价；确认时不得改售价、不得覆盖运营手填价格、不得把账单金额直接写成采购价。
- `purchase_cost` 闭合要求：冻结快照 `PurchaseVerified=true`，且成本行 `verified=true`、`issue=""`。只改其中一个布尔位不算闭合。

### 1.3 采购合同的确认粒度：渠道级，不逐模型

- 同一上游渠道（如整个 uter.api / xxapi.ai 渠道）的**采购口径相同**：都按渠道价采购、都按上游渠道规则计价。因此**不需要逐个模型判断合同是否成立**（用户 2026-12-06 明确）。
- 但「合同口径相同」不等于「金额相同」：每个模型的金额仍来自**它自己的渠道价镜像**，确认时只提升状态与证据，绝不跨模型复制金额。
- 确认入口是渠道级：`POST /api/channel/:id/purchase_cost/confirm`，一次事务覆盖该渠道全部带采购镜像的价格行。请求体：

  ```json
  {
    "evidence_id": "invoice:2",
    "evidence_hash": "sha256:...",
    "authorization": "运营授权依据（非令牌原文）",
    "effective_from": 1796499000,
    "effective_until": 1828035000,
    "model_names": ["可选，缺省表示整条渠道"]
  }
  ```

- 响应必须逐行给出 `CONFIRMED` / `SKIPPED` 与原因码，不允许只返回成功项：
  - `no_purchase_mirror`：该行没有采购价镜像，不伪造合同
  - `purchase_mirror_unparsable`：镜像无法解析
  - `purchase_mode_missing`：镜像缺少计价模式
  - `purchase_not_eligible:<reason>`：资格校验不合格（金额/生效窗口/证据等）
  - `purchase_authorization_invalid:<reason>`：来源授权不合格
- 严格性不因渠道级而放松：每行仍独立过资格与授权校验；**没有任何一行可确认时整体回滚**，不留「确认成功但没生效」的状态，也不写成功审计。
- 审计动作名为 `CHANNEL_MANUAL_CONFIRM`，与单模型的 `MANUAL_CONFIRM` 区分；`AfterValue` 记录本次确认的模型清单与各行金额。
- 单模型入口 `PUT /api/channel/:id/model_pricing` 仍然保留，只用于**单个模型**需要不同证据或单独调整的例外场景。

---

## 2. 执行前检查

1. **确认现网对象，不信任旧文档**
   - 当前任务：`upstream_monitor_tasks.id=46`
   - 当前渠道：`channels.id=1442 Claude-Basic`
   - 旧文档中的 `1391 / 35` 已过期。
2. **确认渠道与任务状态**
   - `channels.id=1442.status=1`；若为自动禁用，等待用户确认后复核，禁止擅自启用。
   - 任务 enabled=0 是既有状态，单次运行接口不要求 enabled。
3. **确认探针密钥**
   - 渠道专属令牌：`monitor_setting.billing_probe_token.1442`。
   - 禁止全局回退；密钥只能来自用户配置，空值/掩码/占位 fail-closed。
4. **确认运行二进制含修复**
   - 修改 Go 代码后必须重新构建并重启服务；本地 `:3000` 旧二进制不会自动生效。
   - 未经用户授权不得 kill/restart。
5. **不要为了刷新报告而重复付费**
   - `force=true` 会产生新的真实扣费；重跑前必须取得明确授权。

---

## 3. 标准执行步骤

### 步骤 1：取得真实监测证据

- 调用 `POST /api/upstream-monitor/46/run`，body 形如 `{"models":["claude-sonnet-5"],"force":true}`。
- 验收：`billing.mode=full_chain`、`status=matched`、`delta=0`、`usage_quality=VERIFIED`。
- 记录：Uter request id、上游 request id、冻结快照 id、成本行 id、实扣 quota。

### 步骤 2：定位账单 CSV 行

- 从用户下载的上游 CSV 中，用**上游 request id**精确定位，不要按金额或行序猜。
- 同时核对：时间、模型、类型=消耗、input/output/cache_read/cache_write。
- 示例目标行（2026-12-06）：CSV line 13，上游 request `202612051754516995011058268d9d6Vkiwc5zH`，Uter request `2026120517545113105300026a4fa6bfsdbKRjL`，额度美元 `$0.0001`。

### 步骤 3：归一化金额

```text
raw_credit_usd = 0.0001
cost_rate      = 1.0304            # 系统设置 → 优特-API
A              = USDExchangeRate   # 读取当前值，禁止硬编码
CNY_cost       = raw_credit_usd × cost_rate
real_usd       = CNY_cost ÷ A
```

以本次 A=6.68 为例：

```text
CNY_cost = 0.0001 × 1.0304 = 0.00010304
real_usd = 0.00010304 ÷ 6.68 = 0.000015425149700599
```

Uter 成本行：`0.000015103293413`；绝对差 `-$0.000000321856288`，相对差约 `-2.09%`。发票 `MATCHED` 使用绝对容差 `max($0.000001, 0.1%)`，本行绝对差低于 `$0.000001`，因此归一后判为 `MATCHED`；相对百分比不可单独拿来判失败。

### 步骤 4：导入供应商发票行

推荐（代码已支持时）：使用 Uter-API 归一化开关。

```json
{
  "period": "2026-12-06 01:55:43",
  "currency": "USD",
  "credit_usd_to_real_usd": true,
  "source": "xxapi.ai usage-logs-20261206-0231.csv:line 13",
  "invoice_number": "usage-logs-20261206-0231.csv:13:real-usd",
  "rows": [{
    "model_name": "claude-sonnet-5",
    "request_id": "2026120517545113105300026a4fa6bfsdbKRjL",
    "billing_line_id": "202612051754516995011058268d9d6Vkiwc5zH",
    "input_tokens": 2,
    "output_tokens": 3,
    "cache_read_tokens": 3,
    "cache_creation_tokens": 31,
    "original_cost_decimal": "0.0001",
    "occurred_at": 1796493343
  }]
}
```

兼容做法（无开关时）：手动按 CNY 口径导入，`currency=CNY`、`fx_rate_decimal=1/A`、`original_cost_decimal=CNY_cost`，并在 `note` 中保留原始额度美元金额与换算因子。

### 步骤 5：确认导入结果

- `summary.MATCHED=1`、`rows[0].status=MATCHED`。
- 若 `MISMATCHED`，按顺序排查：
  1. request id 是否绑错；
  2. usage 维度是否一致；
  3. 是否漏做额度美元归一化；
  4. 充值成本率或汇率是否读错；
  5. 冻结采购合同是否真的错。
- **禁止**为了让结果变绿而手工改金额、改状态、删测试或放宽断言。

### 步骤 6：复核四级链

- `supplier_invoice`：只有 `MATCHED` 行命中同 request id 才会闭合。
- `purchase_cost`：仍要求冻结采购合同 `purchase.verified=true` 且成本行 `verified=true`、`issue=""`。
- `upstream_usage`：仍按 `usage_semantic` 逐维归一化；原始字段不同不等于已验证。
- `fully_verified=true` 必须四项全闭合；否则诚实报 `PARTIALLY_VERIFIED`。

---

## 4. 注意事项 / 红线

1. **发票 ≠ 税务发票**：本 SOP 的“发票”是供应商账单行（`supplier invoice line`）。
2. **额度美元 ≠ 真实美元**：这是本次最大坑；约 6.5–8 倍的差异是单位口径，不是价格错。
3. **充值成本率真源在渠道管理 → 优特-API**，不要写死在脚本或报告里。
4. **分组对应真源也在优特-API → 分组**；CSV 中文分组与 Uter 分组名不必字面相同。
5. **历史“对账通过”按同 request_id + token 用量一致判定**，不是要求账单金额等于网关成本。
6. **CSV 金额精度到 6 位小数**：`$0.0001` 不可能是 `$0.0000151` 的四舍五入结果。
7. **Root token 仅当次使用**：从授权源登录，写入 `/tmp` 0600 或不落盘，禁止回显；收尾清理。
8. **不改运营手填数据**：售价、采购价、模型列表、渠道配置不自动订正。
9. **不重复扣费**：为了刷新报告而 `force=true` 需单独授权。
10. **不动并发会话改动**：`git status` 核对，禁 `git add -A`。
11. **改代码必须补测试**：换算函数、fail-closed、导入 MATCHED、历史指纹兼容都要覆盖；禁止放宽旧断言。
12. **源码-二进制一致性**：修改后需构建/重启；本地旧二进制不会自动生效。

---

## 5. 验证清单

- [ ] 现网 task/channel/model 与用户授权一致
- [ ] 探针密钥来自用户配置且未回显
- [ ] 运行二进制含本次修复符号
- [ ] 监测报告 `full_chain / matched / delta=0`
- [ ] CSV 行按上游 request id 精确匹配
- [ ] token 用量逐项一致
- [ ] 额度美元已按 `×1.0304÷A` 归一
- [ ] 发票导入结果 `MATCHED`
- [ ] 四级链状态逐项读取，不为凑全绿改数据
- [ ] 报告/日志/记忆无凭据
- [ ] 临时 token 已清理
- [ ] 回归测试通过

---

## 6. 相关文件

- `setting/operation_setting/payment_setting.go`：充值成本率默认值与说明
- `service/uterapi_credit_exchange_rate.go`：唯一换算函数
- `service/upstream_invoice.go`：发票导入与归一化开关
- `docs-dev/xxapi-billing-reconciliation-2026-12-02.md`：真实渠道价公式与历史验证
- `reports/claude-basic-billing-verification-20261202.md`：历史逐请求对账判据
- `reports/claude-basic-billing-verification-20261206.md`：本次 2026-12-06 验证记录

---

## 7. 本次落地记录（2026-12-06）

- 原始额度美元行已保留：`upstream_billing_invoices.id=1`，`$0.0001`，状态 `MISMATCHED`，作为未归一化的差异证据，禁止删除或改写。
- 归一化后的真实美元行已导入：`upstream_billing_invoices.id=2`，`currency=CNY`、`fx_rate_decimal=0.1497005988023952095808383234`、`original_total_decimal=0.00010304`、`total_upstream_usd_decimal=0.000015425149700598802395209580843136`，状态 `MATCHED`。
- 同一请求：`2026120517545113105300026a4fa6bfsdbKRjL`；上游账单行：`202612051754516995011058268d9d6Vkiwc5zH`。
- 代码层的 `credit_usd_to_real_usd` 开关和唯一换算函数已写入并本地测试通过；2026-12-06 02:58 重建的 `/Users/lincolnhu/uter/uter-bin` 经 `strings` 核对已含 `UterAPICreditUSDToRealUSDFactor`、`currentUterAPICreditUSDToRealUSDFactor`、`credit_usd_to_real_usd` 符号，运行进程启动时间同为 02:58。后续仍须以构建产物/重启记录为准；未授权不得重启。
- 已保存的监测报告 `report_id=5472` 生成于归一化导入之前，数据库中仍是旧四级链快照；不要把它解读为已经重新验证。重跑会新增真实扣费，需单独授权。
- 2026-12-06 03:18 已按 `invoice:2` 将 `claude-sonnet-5` 采购合同确认到 `MANUAL_CONFIRMED`/`verified=true`，证据哈希 `sha256:866bf3e3713255b96c0fe2fcc27f51ae323134669ef2ab70cd26e51e16717c0b`，审计 `2026120519181403427500026a4fa6bMHh2JIdz`；售价和采购表达式未改。
- 表达式合同人工确认要求 `ChannelInternalPricing.PrimaryAmountString()` 能取到首档 prompt 系数；无 token 系数的 fixed/按秒/任务用量表达式会 fail-closed，不能确认。
- 旧成本行是结算快照，没有官方回写入口；不要直接改库。新请求成功后会生成新的成本行，且必须取得新请求自己的上游账单行，不能复用旧请求发票。
- 2026-12-06 03:19/03:20 两次新 `claude-sonnet-5` 请求均因上游 chat `context deadline exceeded` 失败，报告 id=5473/5474，无扣费；03:30 改用 `claude-opus-5-5` 的新请求成功（报告 id=5475，full_chain、delta=0），证明超时只影响该模型的探针。
- 2026-12-06 03:49 起采购合同改为**渠道级**确认（用户明确整个 uter.api 渠道合同一样，不需要逐个模型）。已通过 `POST /api/channel/1442/purchase_cost/confirm` 一次确认全部 10 个模型行：`confirmed=10`、`skipped=0`、审计 `2026120519494555457100026a4fa6bSDt8gJvx`（`CHANNEL_MANUAL_CONFIRM`、`evidence_id=invoice:2`）。各行金额仍是自己的渠道价镜像，未跨模型复制；售价未改。
- 该路由由 `permissionRoute` 表的 `handlePermissionRoute` 自动声明令牌权限，**禁止**再到 `middleware/access_token_routes.go` 手工声明，否则启动 panic「declared twice」。
- `upstream_usage` 裸比较缺口已修复：四级链改为按冻结快照缓存维度把上游 base 折算为 aggregate 后比较，与 `promptUsageMismatch` 同口径；已保存的旧报告快照不会自动重算，需要新请求体现。
- 2026-12-06 03:52 用户授权一次新请求，以 `claude-opus-5-5` 得到报告 `5476`（`score=89`/pass、`full_chain`、`delta=0`、理论/实扣 7491）。新快照 `1564` 的 `purchase_verified=1`，新成本行 `101` 的 `verified=1`/`issue=""`，四级链前三项全部 `VERIFIED`，证明渠道级合同确认与语义归一化修复都在新请求上生效。仅 `supplier_invoice=UNRECONCILED`，因为该请求还没有自己的上游账单行；不得复用旧 `invoice:2`。
- 本次成本 `$0.006728038922048` 高于单模型 `$0.001` 监测预算（`cache_creation_tokens=9661`、opus-5-5 单价高）。按既有治理该预算只做审计、不硬停；如实记录，不追认成未超预算。
- 2026-12-06 04:01 用户提供新导出 CSV `usage-logs-20261206-0401.csv`，目标行是 line 2：上游请求 `202612051952154922875548268d9d6Qahw2lRz`，`input=403`/`output=1`/`cache_read=0`/`cache_creation=9661`，与冻结快照逐维一致；费用 `$0.044944` 是额度美元。按唯一规则归一化：额度美元 × `1.0304` ÷ `6.68` = `$0.006932679281437125`，与 Uter 成本差 2.95%。
- 首次导入（发票 `id=3`）判 `MISMATCHED`，根因是配对代码用 0.1% 金额容差，与「同 request_id + token 用量一致即通过、金额差异属补贴」的业务口径冲突。用户授权修正判据后改为：身份+用量定配对，金额差异只作审计，超过 10% 才 fail-closed；已补矩阵测试。重新导入（发票 `id=4`，新 `invoice_number` 产生新指纹）得到 `MATCHED`；`id=3` 保留为差异证据，不删改。
- 报告 `5476` 的四级链是生成时快照，导入账单行不会自动重算；`force=true` 每次生成新 request_id，重跑只会循环且多扣费。用户授权新增只读重算接口 `POST /api/upstream-monitor/reports/:id/reverify`，用同一 request_id 重建验证链，不改探测结论。04:15 重算 `5476` 成功：四级链全部 `VERIFIED`、`fully_verified=true`、`reverified_at=1796501756`；`billing_stages.aggregate=NOT_VERIFIED`、`settlement_isolation=NOT_PROVEN`、`cost_verification.outcome=BLOCKED` 保持正交 fail-closed，不冒充账户隔离或余额授权已验证。
