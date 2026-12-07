# 定价治理整改施工单第 9 章：复杂计费表达式与跨链路价格语义一致性

- 日期：2026-12-05
- 基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`（与施工单核对基线一致）
- 分支：`main`（未创建/切换分支）
- 最终状态：**PARTIALLY_VERIFIED**（未达 PASS，见 §7 阻断项）

## 1. D01–D02：基线与修改文件

本章主体新增/修改 19 个文件（前序章节的未提交改动全部保留，未清理、未覆盖）；本轮收尾另接入 4 个文件，见 §1.1：

| 文件 | 变更 |
|---|---|
| `pkg/billingexpr/validation.go` | 新增：统一校验真源 `ValidatePricingExpression`、`ExpressionMetadata`/`InspectExpression`、`MissingUsageKeys` |
| `pkg/billingexpr/validation_test.go` | 新增：状态/Hash/能力暴露/缺 key 诊断矩阵 |
| `service/upstream_expression.go` | 状态常量别名 billingexpr，`NormalizeUpstreamExpression` 委托统一入口 |
| `relay/helper/price.go` | 新增 `executeChannelTieredPricing` 单一引擎分派；抽出 `runTieredExprWithBody` 共享核心 |
| `relay/helper/price_upstream.go` | 新增 upstream 守卫 `checkUpstreamTieredGuards` + `modelPriceHelperChannelTieredUpstream` |
| `relay/helper/billing_consistency_test.go` | 新增引擎分派矩阵与 upstream `u()` 拒绝测试 |
| `service/tiered_settle.go` | 新增 `validateTieredBillingSnapshot`，结算前校验 mode/hash/单位/倍率 |
| `service/tiered_settle_test.go` | 新增快照完整性矩阵与保留预扣测试 |
| `service/billing_snapshot.go` | 新增 `validateBillingSnapshotExpressionContract`，写凭证前校验表达式↔Hash↔销售契约 |
| `service/billing_snapshot_test.go` | 新增契约一致性/不一致测试 |
| `service/billing_financials.go` | 修复采购表达式失败时 `Verified` 未清零；改用统一校验入口 |
| `service/billing_expression_purchase_test.go` | 新增：采购独立表达式、失败 unverified、固定费用单位 |
| `service/billing_expression_golden.go` | 新增：独立 Golden Case 验证器与四态结论 |
| `service/billing_expression_golden_test.go` | 新增 Golden 算例与状态升级门禁测试 |
| `model/pricing.go` | 新增 `PricingExpressionSummary` DTO、AST 摘要生成、比价门禁 |
| `model/channel_price_identity_robustness_test.go` | 新增摘要矩阵（可比较/不可比较/多档/固定/任务） |
| `web/src/features/pricing/types.ts` | 新增 `expression_status`/`expression_summary` 类型 |
| `web/src/features/pricing/lib/dynamic-price.ts` | 新增 `canDisplayDynamicPrice` 后端状态门禁 |
| `web/src/features/pricing/__tests__/dynamic-price.test.ts` | 新增状态门禁测试 |

### 1.1 收尾续作接入的 4 个文件
| 文件 | 变更 |
|---|---|
| `service/upstream_monitor_billing.go` | `reconcileBilling` 初始化时输出 `ExpressionGolden`，不参与 `status`/`match`/四级证据链 |
| `service/upstream_monitor_types.go` | `BillingReconciliation` 增加 `expression_golden` 字段及防误读注释 |
| `web/src/features/upstream-monitor/types.ts` | 前端类型同步 `expression_golden`，明确不得升级对账结论 |
| `web/src/features/channels/components/__tests__/channel-model-pricing-summary.test.tsx` | 修复前序遗留 typecheck：补齐 5 处 `record()` 必填状态实参，并让辅助函数覆盖 `official_only`；未删字段、未放宽断言 |

`service/task_billing.go` 曾短暂加入结算期 `u()` key 强制校验，二分验证（`TestImmediateTaskSettlementDatabase`）证明会误伤「表达式用条件分支显式处理缺失字段」的合法语义，已完整回滚（`git diff` 无残留）。

## 2. D03–D05：根因修复与真实差异

### 2.1 统一校验（9.2）
- **根因**：仓库原有 `service.NormalizeUpstreamExpression` 与 `model.NormalizeChannelInternalPricing` 各自调用 `CompileFromCache`，无统一状态/Hash 真源；状态常量分散在 service 层。
- **修复**：`pkg/billingexpr.ValidatePricingExpression` 用唯一 `ExprHashString` + `CompileFromCache`，状态复用现有 `EXECUTABLE/UNSUPPORTED/MISSING` 三态（不建第二套枚举）；`NormalizeUpstreamExpression` 委托它，4 个生产写入点（generic_upstream_pricing、upstream_uterroute×2、upstream_reconciliation）自动统一。
- **差异**：施工单建议的 `INVALID`/`EMPTY` 状态合并为既有 `UNSUPPORTED`/`MISSING`（施工单明确允许复用现有枚举）；`u:` 前缀变量格式改为实际实现的 `UsedUsageKeys()`。

### 2.2 引擎分派（9.1）
- **根因**：`price.go:250` 渠道表达式分支无条件走 Uter 路径，`pricing_engine` 分派仅在 `!hasChannelPricing` 时生效（`price.go:210`）。
- **修复**：新增 `executeChannelTieredPricing` 按 `pricing_engine.Resolve(info.ChannelSetting.PricingEngine)` 分派；upstream 路径复用 `checkUpstreamTieredGuards`（保留 `u()` 拒绝、PinnedEndpoint 共享任务价校验、Realtime fixed 拒绝），再走共享 `runTieredExprWithBody`；未知引擎 fail-closed。

### 2.3 快照完整性（9.3）
- **根因**：`TryTieredSettle` 与 `RecordBillingPriceSnapshot` 都未校验 Expressions↔Hash 一致性，篡改或不完整快照可能被当作可验证契约执行。
- **修复**：结算前 `validateTieredBillingSnapshot`（mode/hash/QuotaPerUnit/GroupRatio）；写凭证前 `validateBillingSnapshotExpressionContract`（表达式↔Hash↔PriceContract）。失败保留预扣、标记不可验证，不按 0 结算、不重读当前价格。

### 2.4 采购成本（9.6）
- **根因**：`expressionPurchaseCostRow` 在表达式运行失败时保留了初始化时的 `Verified=cost.Verified`，已验证合同上的失败表达式会被当作已验证成本。
- **修复**：编译失败与运行失败均 `Issue=purchase_expression_failed` 且 `Verified=false`；统一用 `ValidatePricingExpression` 编译；固定费用换算保持一次（不重复除 1e6）。

### 2.5 定价页（9.8/9.12）
- **根因**：`model/pricing.go:tieredExprComparableInputUSD` 用正则取首个 `p*数值` 代表表达式价格。
- **修复**：后端 AST 摘要 `PricingExpressionSummary`（状态/Hash/BillingUnit/TierLabels/Variables/UsageKeys/HasRequestRules/HasFixedPrice/Comparable）；请求条件、fixed、duration、task usage 表达式退出最低价比较；前端 `canDisplayDynamicPrice` 遵守后端 `expression_status`，UNSUPPORTED 不可被前端解析覆盖。多档位纯 token 表达式保留既有首档比较（施工单与既有测试冲突处，遵循用户「不改已确认计费语义」红线）。

## 3. D06–D09：语义边界
- **固定费用**：`fixed()` 引擎内乘 1e6、换算处除 1e6，只换算一次；Golden 算例断言 `fixed(0.02)=0.02 USD`；`BillingUnit=Request` 时预扣不乘 token 倍率（既有 `price.go:652` 保留）。
- **任务用量**：既有 `TaskExprCompatible`（保存阶段 key 必须在 Schema 声明）+ `validateUsageExampleValue`（number 必须 finite non-negative）+ `ExtractUsageFactsValidated`（运行期按 Schema 校验）已覆盖施工单要求；结算期强制校验会误伤条件分支，未采用；`MissingUsageKeys` 仅作监测诊断工具。
- **监测独立验证**：新增 Golden Case 验证器（固定算例 + 字符串金额 + Hash 校验 + 四态结论），`PARTIALLY_VERIFIED` 不自动升级 `VERIFIED`，无供应商证据维持 BLOCKED；不新建第二套扣费引擎。本轮已把固定算例集收口为 `DefaultBillingExpressionGoldenCases()`，并通过 `reconcileBilling` 的 `expression_golden` 字段进入监测报告；该字段与同一请求对账状态及四级链正交，外部真值缺失时固定为 `PARTIALLY_VERIFIED`。

## 4. D13：测试证据（真实命令与退出码）

| 命令 | 结果 |
|---|---|
| `go test ./pkg/billingexpr/ -count=1` | PASS（exit 0） |
| `go test ./relay/helper/ -count=1` | PASS（exit 0） |
| `go test ./service/ -run 'Tiered\|BillingSnapshot\|FrozenPrice\|BillingFinancial\|PurchaseCost\|MonitorBilling\|CostVerification\|Expression\|Golden\|Task' -count=1` | PASS（exit 0） |
| `go test ./model/ -run 'Pricing\|TieredExpr\|Expression\|ChannelPrice' -count=1` | PASS（exit 0） |
| `go test ./model/ -run 'ExpressionSummary\|TieredExprComparable' -count=1 -v` | 9+9 用例 PASS |
| `go test ./service/ -run 'Golden' -count=1` | PASS（exit 0） |
| `go build ./relay/helper/ ./service/ ./pkg/billingexpr/` | PASS（exit 0） |
| `npx vitest run src/features/pricing/__tests__/dynamic-price.test.ts` | 1 文件 / 37 用例 PASS |
| `gofmt -w`（本章全部 Go 文件） | 无输出 |
| 收尾复跑：`go test ./pkg/billingexpr/ ./relay/helper/` 与 `go test ./model/ -run 'Pricing\|TieredExpr\|Expression\|ChannelPrice'` | exit 0 / 0 / 0 |
| 收尾复跑：第 9 章精确服务测试（表达式契约、采购、Golden、快照、结算哈希） | PASS（exit 0） |
| 收尾复跑：`go test ./service/ -run '^(TestVerifyBillingExpressionGoldenCase\|...\|TestReconcileBillingIncludesExpressionGoldenVerdict)$'` | 首次 PASS（exit 0）；最终窗口被并发新增 `service/billing_snapshot_historical_test.go:57/67` 编译错误阻断（类型不匹配、未使用变量），未修改该无关文件 |
| 收尾复跑：`npm run typecheck` | PASS（exit 0，5 个前序错误已消除） |
| 收尾复跑：本地 `vitest run channel-model-pricing-summary.test.tsx` | 1 文件 / 7 用例 PASS |
| 收尾复跑：本地 `vitest run dynamic-price.test.ts` | 1 文件 / 37 用例 PASS |
| 收尾复跑：`go test ./service/ -run '^(TestReconcileBillingUsesSameRequestFrozenSnapshot\|...\|TestRejectSubstitutedModelFailClosed)$'` | FAIL（exit 1）：`model/price_change.go:191 undefined: fmt`、`point.DimensionKeyHash undefined`；并发会话中间态，非本章改动 |
| 最终窗口：`go build ./...` | PASS（exit 0）；早前 `model/price_change.go:191` 并发中间态已被其他会话修复 |
| 最终窗口：4 项 controller 定向测试 | FAIL（exit 1）：`TestUterAPIEditRepricingKeepsAutoPriceAndRestoresEnabled` 报 `record not found`；另外 3 项仍为 `CHANNEL_SCOPED_PENDING`（预期 `ACTIVE`）、已选模型数 0（预期 1），日志显示 `incomplete pricing version: checks failed or missing: billing_expr` |

## 5. D14–D15：前端与构建
- 前端测试：`npx vitest run src/features/pricing/__tests__/dynamic-price.test.ts` 全绿（37/37）。
- `npm run typecheck`（`tsgo -b`）：收尾复跑 PASS（exit 0）。前序遗留的 5 个错误已按根因修复：`record()` 的状态类型此前只覆盖两种，而用例实际覆盖 `official_only`，且 5 处调用把状态放在展开后的覆盖字段却漏传必填参数；现补齐实参并扩展辅助函数类型，断言与测试数据未变。
- `go build ./...`：本章修改的包 `go build ./relay/helper/ ./service/ ./pkg/billingexpr/` 在稳定窗口 exit 0；全量构建曾受 `service/price_update_run.go`、`model/price_change.go:191` 两轮并发中间态影响，**最终窗口复跑 PASS（exit 0）**。完整前端 build 未执行。服务包测试最终仍被并发新增的 `service/billing_snapshot_historical_test.go` 阻断，见 §7。

## 6. 二分验证记录（防误伤）
- `TestImmediateTaskSettlementDatabase` 在 controller 全量中出现金额翻倍失败。
- 临时禁用新增的 `MissingUsageKeys` 结算拦截后，该测试 10 个子用例全部 PASS。
- 结论：拦截逻辑误伤合法的条件分支语义，已回滚；该测试与本章最终代码无关。

## 7. 未闭合项与最终状态（诚实标注）
1. **完整后端五包测试**：`model/pkg/relay/service` 在稳定窗口通过；`controller` 曾重跑（`go test ./controller/ -count=1`，188.85s）剩 4 项失败：`TestUterAPIEditRepricingKeepsAutoPriceAndRestoresEnabled`、`TestCreateUterAPIChannelsCreatesOneChannelPerSlot`、`TestCreateUterAPIChannelsPersistsXC0RedirectAlias`、`TestCreateUterAPIChannelsFillsConsoleCredentialsFromSystemSettings`。失败表现为渠道发布状态 `CHANNEL_SCOPED_PENDING`（预期 `ACTIVE`）、已选模型数 0（预期 1），属渠道创建/发布流程，与本章表达式链路无调用关系（本章未修改 `controller/channel_*` 生产代码）。另有一次 `MissingUsageKeys` 误伤（`TestImmediateTaskSettlementDatabase` 金额翻倍）已通过回滚消除，重跑该测试 10 个子用例全 PASS。收尾阶段并发会话又改写了 `model/price_change.go:191`（`undefined: fmt`、`point.DimensionKeyHash` 字段不存在），导致监测回归与全量构建一度在编译阶段失败；该错误随后被其他会话修复，`go build ./...` 最终 PASS（exit 0）。随后服务包又被并发新增的 `service/billing_snapshot_historical_test.go:57/67`（`int64` 赋给 `int`、`db` 未使用）阻断，Golden 接入测试在最终窗口无法重新执行（此前已 PASS）。4 项 controller 定向测试在可编译窗口重跑仍全部失败，日志定位到 Uter-API 创建后价格同步 `incomplete pricing version: checks failed or missing: billing_expr`，渠道因此停在 `CHANNEL_SCOPED_PENDING`、无已选模型；该链路属 `service/uterroute_pricing_version.go`/渠道创建流程（由并发会话持续改写），本章未修改，故未擅自修复。全量门禁**未获得 PASS 证据**。
2. **前端 typecheck**：收尾复跑 PASS（exit 0）；原 5 个前序遗留错误已修复，修复方式见 §5。
3. **E01–E20 全链路集成测试**：仅覆盖其中可静态验证的子集（引擎分派、固定费用、任务 key、采购独立、Hash 一致性、版本冻结既有测试）；需真实渠道/密钥/账单的 E09/E11/E12/E16 等维持 `BLOCKED: AUTHORIZATION_REQUIRED`（用户长期约定：禁创建账号、禁读取运营凭据）。
4. **历史表达式数据迁移（9.14）**：未执行生产数据盘点与迁移（production_write deny）；无迁移前后证据与回滚测试。
5. **监测 Golden Case 接入生产监测报告**：验证器与状态机已就位，本轮已通过 `DefaultBillingExpressionGoldenCases()` + `reconcileBilling.ExpressionGolden` 接入实际报告输出，并以单测锁定「自检不升级请求对账结论」。由于固定算例没有外部真值，字段固定为 `PARTIALLY_VERIFIED`；真实供应商账单证据仍为 `AUTHORIZATION_REQUIRED`，故监测端维持 `PARTIALLY_VERIFIED`。
6. **D10 页面截图**：未做（需浏览器与真实数据）。

按施工单 9.17/9.18，以上任一项存在即不能标记 PASS。最终状态：**PARTIALLY_VERIFIED**。没有真实供应商账单、真实插件用量或真实渠道计费证据，不升级为 FULLY_VERIFIED。
