# Uter Route 价格体系审计（官方价 / 渠道价 / 售价 / 采购成本）

> 本轮实际审计。基线 HEAD `f4ed98211052dcba6eea7746f29aa01e999ac07a`；报告写成时 HEAD `e8df9e1add18fc38d702a8b3e1ea909051eba6da`。

## 1. 价格身份分层（代码事实）

| 层 | 存储 / 来源 | 关键约束 |
| --- | --- | --- |
| A 官方价 Official | `UpstreamSnapshot.Models[].OfficialPricing` / `ChannelModelPricing.OfficialPricing`，来源 `bailian-official`、`uterroute` 等 | 独立快照，不覆盖全局 `ModelRatio` / `ModelPrice` |
| B 渠道价 Channel | `ChannelModelPricing.ChannelPricing` / `NormalizedPricing`，按折扣组倍率从上游表达式推导 | 折扣组歧义时 fail-closed → `needs_review`，不猜最低价 |
| C 售价 Sale | `ChannelModelPricing.InternalPricing`，由批量定价规则/人工配置生成 | 人工价格所有权受保护，自动同步不覆盖 |
| D 采购成本 Purchase | `ChannelPurchaseCost`，仅 `SetChannelPurchaseCostFor`（运营合同价）写入 | 倍率参考价不得伪装为已验证采购成本 |

四层在数据库字段与写入口上分开；本轮未改变任何其他 provider 的定价规则。

## 2. 本轮核心缺陷与修复

### PRICE-01（P0，已修复）：折扣组先于价格写入持久化

**位置**：修复前 `controller/upstream_pricing.go:111–122`。

**根因**：请求切换折扣组时先执行 `service.SetUterRouteDiscountGroup()`（写 option + 内存映射），随后才生成并写入渠道价格。若价格写入失败，留下「折扣组=vip、已有价格仍按 default、快照仍为旧版本」的混合状态；下一次定时同步会用新组读旧价，造成持续错价。

**修复**：

1. 新增 `service.CommitUterRouteDiscountGroupAndPricing()`（`service/uterroute_manual_reprice.go:68`），在**一个 DB 事务**中写入折扣组 option 与由该组推导的价格行；任一失败全部回滚。
2. 内存 `OptionMap` 仅在事务提交成功后通过 `model.ApplyOptionMapValue()` 更新，避免回滚后内存仍显示新组。
3. 控制器不再提前写折扣组；手动同步与定时同步统一走 `UpsertUterRouteChannelPricingAndRepriceWithCommit()`（`:50`）。
4. 新增 `model.UpsertChannelOfficialPricingInTx()`（`:1161`）与 `model.UpdateOptionInTx()`（`model/option.go:441`）作为事务化写入原语。
5. **死锁修复**：`applyOfficialCrossCheck()` 会查询全局定价快照（独立连接），不能放在写事务内部；抽出 `model.ApplyOfficialCrossCheckForChannelPricing()`（`:1320`），在开事务前完成交叉检查。修复前该问题使 `TestUterRouteEditFlow_StepByStep` 挂起 90s 超时；修复后通过。

**回归测试**：`TestAuditSyncUterRouteKeepsDiscountGroupOnPricingWriteFailure`（注入删除 `channel_model_pricing` 表）：修复前折扣组变为 `vip`（FAIL），修复后保持 `default`（PASS）。

**原子性边界（如实说明）**：本轮实现的是「折扣组 + 渠道价格行」单事务。售价重算、自动验证、快照与历史仍为提交后的独立步骤（快照 + 历史自身已在同一事务，且刻意放在价格写入成功之后以支持重试）。因此用户要求的「六类产物单一事务」在本轮为 **PARTIALLY_VERIFIED**，不宣称完全原子。

### PRICE-02（P1，已修复）：同步接口错误参数可掩盖

见安全审计 SEC-02；畸形 JSON 现在返回 400，避免以默认折扣组/默认 URL 掩盖错误请求。

## 3. 既有价格机制的复核（本轮未改动代码）

| 机制 | 证据 | 结果 |
| --- | --- | --- |
| 混合表达式逐分支缩放（含 `fixed()`、图片数量乘数不缩放） | `service/uterroute_pricing_expr.go` + `TestUterRouteMixedFixedExpressionDiscountPreservesAllTerms` | 全量测试通过 |
| 多启用组倍率歧义拒绝猜价 | `service/upstream_uterroute.go::UterRouteDiscountForModel` + 相关测试 | 全量测试通过 |
| 参考价默认 `NEEDS_REVIEW`、无内部售价、不自动计费 | `REFERENCE_PRICE_BILLING_NOT_AUTHORIZED` 路径与测试 | 全量测试通过 |
| 人工价格所有权保护 | `pricingReplaceableByOwner` + `TestUterRouteEditFlow_StepByStep`  stepped 3 | 通过；人工价在重同步后保留 |
| 价格身份歧义 fail-closed | `UpsertChannelOfficialPricing` 末级匹配多候选时报错 | 通过 |
| 价格变化检测与新版本比较 | `DiffUterRouteUpstream`、`RecordUterRouteDriftReviews` | 离线测试通过 |
| 账单快照不可变 | `billing_snapshot.go` 存 contract hash/version，仅补结算字段 | 代码审计确认；本轮未新增端到端用例 |
| 缓存失效 | 提交后 `InvalidateChannelPricingWriteCaches()`，并保留渠道定价查询缓存失效 | 通过 |

## 4. 未关闭的价格风险

1. **真实上游逐模型价格验证 BLOCKED**：无授权只读凭据；现有 live test 需写生产快照或明确授权变量，未授权时 SKIP/BLOCKED。离线 fixture 不能替代线上目录与账单对账。
2. **全维度真实数据覆盖 PARTIALLY_VERIFIED**：代码路径支持 input/output/cache-read/cache-write/图片/音频/视频/per-call/per-second/tiered/fixed，但真实上游是否提供全部维度、以及每一维度的单位换算，未逐模型核对。
3. **六产物单一事务 PARTIALLY_VERIFIED**：见 PRICE-01 原子性边界。
4. **价格异常波动阈值 PARTIALLY_VERIFIED**：`RecordUterRouteDriftReviews` 有漂移审查，但没有逐维百分比阈值 + 自动阻断 + 人工放行闭环的完整证据。
5. **发布前上游目录成员校验 PARTIALLY_VERIFIED**：见创建流程审计 §4。
6. **生产数据库写入与回滚演练 NOT_EXECUTED**：按权限策略 `production_write: deny`，未执行。

## 5. 测试证据

| 命令 | 退出码 |
| --- | --- |
| 修复前 `go test ./controller/ -run '^TestAudit' -count=1` | 1（8 FAIL） |
| 修复后 `go test ./controller/ -run '^TestAudit(SyncUterRoute\|CreateChannelDraft\|PublishChannelDraft)' -count=1` | 0 |
| `go test ./controller/ -run 'UterRoute\|Draft\|Channel' -count=1 -timeout 300s` | 0 |
| `go test ./service/ -run 'UterRoute\|Uterroute\|uterroute' -count=1` | 0 |
| `go test ./model/ -count=1 -timeout 300s` | 0 |
| `go test ./... -count=1 -timeout 900s` | 0 |
| `go test ./controller/ ./service/ ./model/ -race -run 'UterRoute\|Draft\|Uterroute' -count=1 -timeout 600s` | 0 |
| `go vet ./controller/ ./service/ ./model/` | 0 |
