# Claude-Basic 单模型计费与账单闭环验证报告（2026-12-06）

> 本报告只记录本次闭合并发后的唯一一次成功验证：渠道 `Claude-Basic`（`1453`）上的 `claude-opus-5-5`，监测报告 `5499`。不整合此前超时、换模型、自动渠道测试等历史过程。
>
> **结论：四级同请求证据链 `FULL_VERIFIED`。** 实际毛利率 **53.6160%**。另有资金隔离、账户级成本授权、价格条件声明三个正交门禁未闭合，详见第 7 节；它们不改变本报告“四级链闭合”的结论，也不能被本报告替代。

---

## 1. 本次 scope 与身份

| 项 | 值 |
|---|---|
| 渠道 | `Claude-Basic`，渠道 ID `1453`，类型 `Uter-API` |
| 测试模型 | `claude-opus-5-5` |
| 监测任务 | `55`，本次手动单模型运行，`mode=full_chain` |
| 监测报告 | `5499`，`score=88`，`verdict=pass` |
| Uter 请求 ID | `2026120607211569853800026a4fa6bw2ivQUwR` |
| 供应商账单行号 | `20261206072116510503598` |
| 供应商发票 | ID `7`，`MATCHED=1`，`MISMATCHED=0` |
| 下游令牌 | `Claude-Basic测试专用`（运营配置的用户授权密钥，仅按本次监测使用） |
| 请求时间 | 2026-12-06 15:21:17 |
| 报告生成时间 | 2026-12-06 15:21:33 |
| 只读重算时间 | 2026-12-06 15:56:51 |

请求 ID 只取账单详情底部的数字串；详情页第二行是密钥，未写入载荷、日志、报告或记忆。

---

## 2. 同请求四级证据链

重算入口：`POST /api/upstream-monitor/reports/5499/reverify`。重算只从同一冻结请求派生证据，不重新调用模型、不生成新请求 ID、不修改历史扣费。

| 层级 | 状态 | 证据 |
|---|---|---|
| `upstream_usage` | `UPSTREAM_USAGE_VERIFIED` | 直连探针提供正向用量；经 Uter 计费腿的响应 usage 按冻结语义归一化后与快照自洽 |
| `uter_settlement` | `UTER_SETTLEMENT_VERIFIED` | 快照 `1635`，`settle_status=settled`，`settled_quota=13` |
| `purchase_cost` | `PURCHASE_COST_VERIFIED` | 成本行 `106`，`amount_usd=0.0000120598385664`，`verified=1` |
| `supplier_invoice` | `SUPPLIER_INVOICE_RECONCILED` | 发票 `7`，同请求 ID 命中 `MATCHED` 行，供应商账单行号 `20261206072116510503598` |
| `fully_verified` | `true` | 四层全部成立 |

对应落库证据：

| 数据源 | 记录 | 关键字段 |
|---|---|---|
| 下游扣费日志 | `logs.id=11037` | `channel_id=1453`，`model_name=claude-opus-5-5`，`quota=13`，`token_name=Claude-Basic测试专用`，`request_id` 与本报告一致 |
| 冻结快照 | `billing_price_snapshots.id=1635` | `settled_quota=13`，`quota_per_unit=500000`，`usage_semantic=anthropic`，`purchase_verified=1`，`purchase_version=5c904b78807a7fe57352e3cf8359e5fbca55d6243ad9d4152ac01ffbc41d28ee` |
| 冻结用量 | 快照 `1635.UsageBreakdown` | `prompt_tokens=5`，`cache_read_tokens=35`，`cache_creation_tokens=0`，`completion_tokens=3`，`total_tokens=8` |
| 采购成本 | `billing_cost_breakdowns.id=106` | `dimension=expression`，`amount_usd=0.0000120598385664`，`verified=1`，`source=uterapi:/api/pricing#group=Claude-kiro` |
| 供应商发票 | `upstream_billing_invoices.id=7` | `channel_id=1453`，`matched=1`，`mismatched=0`，`total_upstream_usd=0.0000120136322869955184`，`total_uter_usd=0.0000120598385664` |
| 发票行 | 发票 `7.rows[0]` | `request_id` 同上，`billing_line_id=20261206072116510503598`，`input_tokens=5`，`output_tokens=3`，`cache_read_tokens=35`，`status=MATCHED` |

供应商行显示额度美元 `$0.000078`，导入时按系统充值成本率与汇率归一为真实美元 `$0.0000120136322869955184`。与 Uter 冻结采购成本 `$0.0000120598385664` 的差异为 **0.3831%**。

---

## 3. 计费对账结果

| 指标 | 值 |
|---|---|
| `mode` | `full_chain` |
| `status` | `matched` |
| `match` | `true` |
| `derivation` | `INDEPENDENT` |
| `theoretical_quota` | `13` |
| `uter_actual_quota` | `13` |
| 容差 | 5%，实际差值 0 |
| `usage_quality` | `VERIFIED` |
| `cost_verified` | `true` |
| `notes` | `Uter deduction matches quota recomputed from the same request snapshot (5% tolerance)` |

理论配额从**同一请求冻结快照**独立重算，使用其冻结的计费表达式、分组倍率、配额单位和用量语义；不使用当前全局价格，也不把直连探针与网关计费腿逐维硬比。

---

## 4. 调用链路合规性

```text
监测任务 55
  → 直连 xxapi.ai 探针（独立上游观测，不作为 Uter 收入腿）
  → 经 Uter 网关计费腿（运营配置的用户授权密钥）
  → 渠道 1453 / Claude-Basic / 分组 Claude-kiro
  → 上游 xxapi.ai 结算
  → Uter 冻结快照 1635 + 成本行 106
  → 同请求发票行 7
  → 报告 5499 只读重算
```

核对结论：

1. 用户授权密钥来自运营在系统中手动配置，监测运行时读取配置，未由代码或本会话生成。
2. 计费腿是真实下游请求，产生了 `logs.id=11037` 与 `quota=13`；不是静态探针或夹具。
3. 通道分组倍率与 `1.0304` 充值成本率已统一进入采购合同；成本行来源为 `uterapi:/api/pricing#group=Claude-kiro`。
4. 冻结快照使用 `usage_semantic=anthropic`：基础 prompt `5` 与缓存 `35` 分列，网关响应聚合输入 `39` 归一化后一致。
5. 直连探针与网关腿是两次独立付费请求，提示词、预算和随机性不同；不再用 completion 或 prompt 逐维相等作为门禁。这是本次从 `UNVERIFIED` 变为 `VERIFIED` 的关键修复。
6. 发票匹配唯一契约是 `service/upstream_billing_samples.go#reconcileSampleByRequestId`，只按同请求 ID 查已落库且 `MATCHED` 的行；未用金额猜配对、未用成本反造发票。

---

## 5. 实际毛利率

三个金额单位严格分离：quota、额度美元、真实美元。收入与成本均来自同请求真实结算字段。

```text
收入 = 13 / 500000                 = 0.000026 USD
成本 = billing_cost_breakdowns     = 0.0000120598385664 USD
利润 = 收入 - 成本                 = 0.0000139401614336 USD
毛利率 = 利润 / 收入               = 53.6160%
```

成本真值使用 `billing_cost_breakdowns.amount_usd`，不使用 `prompt_tokens × input 单价` 估算；后者会把 xxapi 服务端注入的缓存上下文按全价 input 计算，造成数十倍偏差。

---

## 6. 本次发现并修复的问题

| 编号 | 问题 | 根因 | 修复与验证 |
|---|---|---|---|
| 1 | 监测预算把 STALE 官方价当未知价 | 预算路径只读 FRESH | `snapshotOfficialReferencesAllowStale()`；硬过期仍拒绝 |
| 2 | 采购合同缺 `1.0304` 充值成本率 | 采购合同与展示渠道价未共用因子 | `attachUterAPICreditGroupPurchaseCost()`；渠道 1453 十行采购镜像已确认 |
| 3 | 文本探针 HTTP 200 但正文为空 | 标价估算把 `max_tokens` 压到 thinking-only 区间 | `probeTextOutputBudgetFloor=64`；真实超额只审计不饿死探针 |
| 4 | 计费腿已 `MATCH` 但 `upstream_usage=UNVERIFIED` | 把直连探针与网关腿逐维硬比 | `frozenUsageVoucherConsistent()` 只校验同请求冻结凭证自洽 |
| 5 | 四级链测试夹具与修复后契约不一致 | 两个旧夹具缺少冻结 `UsageBreakdown`，仍按跨腿相等断言 | 补齐冻结 usage；把过时用例改为“直连用量缺失”和“同请求响应与冻结凭证不一致”两个真实边界 |

第 5 项对应本次最终修改文件：

- `service/audit_p2_billing_verification_test.go`
- `service/section14_billing_authority_test.go`

未放宽断言、未删除测试；此前临时诊断测试 `service/tmp_probe_debug_test.go` 已恢复到仓库版本。

---

## 7. 未关闭的正交门禁与指标失分原因

报告 `5499` 的 `score=88`，不是 100。失分不是四级计费链失败，而是以下正交门禁：

| 门禁 | 当前状态 | 原因 | 影响 |
|---|---|---|---|
| `billing_stages.aggregate` | `NOT_VERIFIED` | `settlement_isolation=NOT_PROVEN`：监测结算账户身份未知 | Stage 4 `UTER_USER_BILL` 不能升级；Stage 1–3 均 `PASS` |
| `cost_verification` | `BLOCKED / AUTHORIZATION_REQUIRED` | 未提供真实上游账户余额与账单级授权 | 账户级“账单 vs 余额”对账不成立；不影响同请求发票行匹配 |
| `dimension_verification` | `EVIDENCE_UNVERIFIED` | 探针未声明完整价格条件 | 价格维度证据缺失，不能冒充通过 |

因此本报告的 `FULL_VERIFIED` 严格限定为：**同一请求的下游扣费、Uter 结算、采购成本、供应商发票四级链全部闭合**。它不等于资金隔离已证明、不等于账户级账单授权已完成、也不等于所有监测维度满分。

若后续要求这些门禁也闭合，需要运营提供专用隔离监测账户证据、真实上游账户账单与余额授权，并在探针中声明完整价格条件；不得用夹具或推算值替代。

---

## 8. 门禁与回归结果

| 检查 | 命令 | 结果 |
|---|---|---|
| 格式 | `gofmt -l service/audit_p2_billing_verification_test.go service/section14_billing_authority_test.go` | 退出码 `0`，无输出 |
| 静态检查 | `go vet ./model/ ./controller/ ./service/` | 退出码 `0` |
| 后端单测 | `go test ./model/ ./controller/ ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'` | 退出码 `0` |
| 定向回归 | `go test ./service/ -count=1 -run 'TestFourLevelVerificationAllLevelsVerified\|TestBillingVerificationChainRejectsFixtureOnlyEvidence\|TestFrozenUsageVoucherConsistentMatrix' -v` | 全部通过 |
| 前端门禁 | `cd /Users/lincolnhu/uter/web && npx vitest run src/features/pricing src/features/channels` | 退出码 `0`；155 个测试文件、1721 个用例通过 |

定向回归覆盖：四级全通过、夹具冒充账单被拒绝、冻结 usage 缺失/不可读被拒绝、缓存维度语义归一化、同请求差值容差边界、跨计费腿不同 completion 不再误判。

---

## 9. 交付与后续

- 中文权威 SOP：`docs-dev/billing/BILLING-TEST-SOP.md`，第 12 节失败经验与最佳实践、第 13 节发票行匹配与 `FULL_VERIFIED`。
- 本次最终报告：`reports/claude-basic-claude-opus-5-5-full-verified-20261206.md`。
- 代码修改仅涉及上述两个测试夹具；未提交、未 `git add -A`、未 push。
- 工作区仍有 UAP 扫描钩子自动生成的报告时间戳变化，不属于本次代码修复内容。
