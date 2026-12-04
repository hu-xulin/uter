# PHASE 08 — 多币种与财务核算

状态：**PARTIALLY_BUILT**
（币种/汇率、合同成本、表达式一致性校验与用量样本对账已实现；
供应商发票导入与真实账单对账仍为 BLOCKED）

## 1. 已实现

- `ChannelOfficialPricing`：`Currency`、`FXRateToUSD`、`FXSource`、`FXTimestamp`。
- `ChannelPricingRawComponent`：原始金额、原始币种、原始单位、换算 USD、汇率、
  汇率来源/时间、是否推断币种、价格来源、生效时间。
- `ChannelBillingPricing`：`Currency`、`FXRate`，进入消费日志 admin 字段。
- 百炼 CNY 报价经 `USDExchangeRate` 转换为 USD 后存储；原始组件保留。

## 2. 合同成本（本轮新增）

- `ChannelModelPricing.PurchasePricing` 保存操作员录入的合同成本，与公开报价隔离。
- 编辑弹窗可录入 input/output（token 模式）或 per-call/second/minute，并设置
  “Cost verified”。
- 计费快照 `PurchaseUSD` 优先取合同成本，并记录 verified/source。
- 批量毛利在合同成本存在时以其比较；未验证时 `MarginVerified=false`。

## 2.1 上游计费对账（工作区已有实现）

- `service.ReconcileChannelUpstreamBilling`：对渠道每个可执行表达式运行确定性
  用量样本，报告 `RULES_PASSED / RULE_FAILED / NO_EXPRESSION_RULE`。
- `service.ReconcileUpstreamBillingSamples`：接收上游账单样本用量与成本，计算
  Uter 按当前售价应收金额、差额与差额百分比，状态 `MATCHED / MISMATCHED /
  NO_PRICE / UNSUPPORTED`。
- 管理入口：`GET /api/channel/:id/upstream_reconciliation`、
  `POST /api/channel/:id/upstream_reconciliation/samples`，前端渠道定价面板
  展示对账结果。
- 供应商发票导入（本轮新增）：`POST /api/channel/:id/upstream_invoices` 接收
  period/currency/source/rows，逐行与渠道售价对账后持久化到
  `upstream_billing_invoices`；返回匹配/不一致/未匹配数量与总额。
- 自动拉取供应商账单仍返回 `BLOCKED`，因为没有授权账单导出。

仍未实现：

- CSV/Excel 文件解析、模型别名字典、赠送额度、合同折扣、账单周期规则。
- 采购币种、销售币种、结算币种三分法：当前只记录来源币种与换算 USD。
- 汇率历史版本表：只保存当前汇率快照，无按生效时间查询的历史序列。
- 发票级账单差异与未匹配记录（样本级对账已实现）。
- 实际结算毛利：没有账单数据，无法计算。
- Decimal 财务账本：使用 int 配额与受检浮点转换。

## 3. 毛利口径（当前可声明）

| 口径 | 是否可计算 | 依据 |
|---|---|---|
| 理论毛利 | 可 | 销售价 - 上游公开报价 |
| 预估毛利 | 可 | 同上，且标记报价来源 |
| 已验证毛利 | 可（仅当合同成本标记 verified） | 销售价 - 合同成本 |
| 实际结算毛利 | 条件可计算 | 仅当上游账单行与 Uter 网关腿按请求 ID、模型、时间窗口、token 形态、账单来源唯一配对，且成本来自 `billing_cost_breakdowns.amount_usd`；直连探针成本不得计入网关腿收入。产品自动拉取账单仍为 BLOCKED。 |

界面/API 不得把前两者表述为“已验证”或“实际”。

## 4. 外部依赖

供应商账单通常需要：
- 供应商账户授权或账单导出权限；
- 账单周期与用量明细；
- 合同折扣/赠送额度规则。

当前环境没有这些凭据，故不对账功能做任何“模拟通过”声明。

## 5. 验证

币种/汇率字段的正确性由现有百炼同步与计费测试覆盖（包含在
`GOWORK=off go test ./...` exit 0 中）。对账功能无实现，无测试可执行。

## 6. 计费对账防复发标准（2026-12-03）

用户授权将以下标准写入 Uter，后续所有上游监测、账单核对、毛利报告必须遵守：

1. **唯一计费契约**：冻结快照必须同时冻结 `price_contract`、`billing_expression`、`usage_breakdown`、`usage_semantic`、`group_ratio`。理论 quota 只能从唯一契约函数推导；契约缺失或解析失败必须 fail-closed，禁止只读 `BillingExpression`。
2. **成本收入同腿配对**：只有经过 Uter 网关的计费腿产生收入；直连探针成本只能记为监测审计成本，禁止配给网关腿收入。配对键必须包含请求 ID、模型、时间窗口、token 形态、账单行来源，禁止按报告行序或金额猜配对。
3. **usage 语义归一化**：Claude 原生 `input_tokens` 是 base prompt，cache 单独记录；OpenAI 兼容层 `prompt_tokens = base + cache_read + cache_creation`。比较前必须按 `usage_semantic` 归一化，禁止直接比较两种语义的 `prompt_tokens`。
4. **成本真值**：成本只取 `billing_cost_breakdowns.amount_usd`。禁止使用 `prompt_tokens × input 单价` 估算真实成本；xxapi 上报的大 prompt 含服务端注入 cache，不是 usage 虚报。`x1.6/x2.5` 是采购分组倍率，只影响毛利水平，不代表真实计费错误。
5. **报告数字自动生成**：收入、成本、毛利率与合计必须从数据库字段直接生成，禁止人工复制合计。每次验证必须同时记录冻结快照、实扣 quota、上游账单行和配对依据。
6. **部署态指纹**：监测前必须确认运行二进制包含相关修复符号/指纹，避免源码已修但旧二进制仍生效导致误判。
7. **异常审计不硬停**：超预算只标 `usage_anomaly=true` 审计，计费对账永不跳过；硬预算拦截已证明会把 full_chain 退化为 static。
8. **回归门禁**：新增对账路径必须补 ratio 契约、usage 语义、cache 维度、原生协议回退、真实结算成本异常、注入误报和 token 膨胀矩阵，并保留静态守卫；禁止删测试或放宽断言让问题消失。

历史事故必须作为反例：旧逻辑只读 `BillingExpression` 忽略 `PriceContract`；把直连探针长提示成本配给网关腿短提示收入，造成 Claude-Pro 假负毛利；手工汇总把额度美元合计写成 `0.026364`（正确为 `0.025364`）；旧二进制未含修复符号导致误判 full_chain 59 分。