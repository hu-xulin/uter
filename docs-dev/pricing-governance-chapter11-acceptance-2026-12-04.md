# 定价治理整改第 11 章：采购成本真实性、估算隔离与验证授权闭环

- 执行日期：2026-12-04 晚至 2026-12-05 凌晨
- 基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`（main 分支，未创建新分支）
- 状态口径：`PARTIALLY_VERIFIED / PARTIALLY_BUILT`（未宣称 FULLY_VERIFIED）
- 本机存在并发会话，改动按显式清单管理，未使用 `git add -A`；未覆盖任何用户未提交改动。

---

## 1. 源码审计报告（真实调用链）

按施工单 §11.1.2 逐节点核查，以下路径/函数/字段均为真实源码（非示例）：

| 节点 | 真实文件 | 函数 / 结构 / 字段 |
|---|---|---|
| 上游渠道价格获取 | `service/generic_upstream_pricing.go`、`service/vendor_official_pricing.go`、`service/uterapi_catalog.go`、`service/bailian_provider.go`、`service/uterroute_pricing_version.go` | 抓取官方价/渠道报价，写入 `ChannelOfficialPricing` |
| 价格解析与模型身份匹配 | `model/channel_model_pricing.go` | `channelPurchasePrimaryUSD`、`channelPurchaseEstimateCost`、`selectChannelPricingRow`、`normalizePricingIdentity`、`channelPricingProviderCompatible`、`ChannelPricingIdentity`、`ChannelPricingDimensionsKey` |
| 采购成本保存 | `model/channel_model_pricing.go` | `ChannelPurchaseCost`（存 `PurchasePricing` 字段）、`SetChannelPurchaseCostFor`、`ClearChannelPurchaseCostFor`、`CanReplacePurchaseCost`、`UpsertChannelOfficialPricingInTx` |
| 采购成本读取 | `model/channel_model_pricing.go` | `loadChannelPricingFor` → `ParseChannelPurchaseCost` / `channelPurchaseEstimateCost` → `ChannelBillingPricing.PurchaseUSD/PurchaseVerified/PurchaseSource/PurchaseContract` |
| 利润/毛利计算 | `service/profit_guard.go`、`service/billing_financials.go` | `EvaluateRuntimeProfitGuard`、`buildPurchaseCostRows`、`runtimeFallbackCostRows` |
| 售价规则计算 | `service/channel_batch_pricing.go`、`service/automatic_pricing_release.go` | `batch_pricing_config` 派生、`CommitAutomaticPricingVersion` |
| 自动更新 | `service/channel_batch_pricing.go`、`service/uterroute_pricing_version.go`、`service/bailian_provider.go` | 定时/手动同步入口 |
| 价格发布 | `service/automatic_pricing_release.go` | `CommitAutomaticPricingVersionWithOptions` → `checkPricingVersionContract`（采购成本校验段） |
| 定价页展示 | `controller/channel_model_pricing.go`、`model/pricing.go` | `channelModelPricingToView`、`channelPriceDisplayView`（唯一显示契约未改动） |
| 人工成本写入入口 | `controller/channel_model_pricing.go` | `SetChannelModelPricing`（`req.Purchase` 分支） |
| 成本验证引擎 | `service/channel_cost_verification.go` | `ChannelCostVerificationEngine.Verify`（三条对账，缺授权 fail-closed BLOCKED） |
| 证据结构 | `model/official_price_evidence.go` | `OfficialPriceEvidence`、`EvidenceSet`、`MigrateOfficialEvidenceMap` |
| 权限体系 | `service/authz/{resolver,permission,registry,resources_channel}.go` | `authz.Can`、`ChannelSensitiveWrite`、`ChannelWrite` |
| 审计体系 | `model/audit_log.go`、`model/channel_pricing_history.go` | `AuditLog`、`ChannelPricingHistory` |

### 审计结论：现有体系已有的能力
- `ChannelPurchaseCost` 与销售价分离存储，上游同步不覆盖 operator 成本（`CanReplacePurchaseCost` 所有权判据）。
- 无合同时读取路径使用 `channelPurchaseEstimateCost` 生成估算，`Verified=false` 标记，不作为真实成本。
- 成本验证引擎在缺真实账户授权时 fail-closed 返回 `BLOCKED: AUTHORIZATION_REQUIRED`。
- 官方价已有完整逐维证据与身份键（`OfficialPriceEvidence`/`EvidenceKey`）。

### 审计结论：相对施工单的真实缺口
1. `ChannelPurchaseCost` 只有 `Verified bool`，缺五态、证据 ID/哈希、有效期、验证时间、授权依据、账号身份。
2. 无统一成本资格校验函数，利润/发布各调用点自行拼条件。
3. 无采购成本专用身份键（渠道/账号/模型/维度/地区/部署/服务层级/条件）。
4. 估算与确认成本共用同一覆盖字段，缺少"估算只能写独立记录"的写入门禁。
5. 人工成本确认无服务端专门权限 + 渠道范围 + 证据 + 同事务审计闭环。
6. 发布前未对带真实性契约的成本做二次资格校验。
7. 管理端未展示成本性质、证据、有效期与使用限制。

---

## 2. 修改清单

全部新增文件使用 `model/purchase_cost_*` 前缀，独立于既有文件，避免与并发会话踩踏。

| 文件 | 类型 | 原因 / 内容 / 影响范围 |
|---|---|---|
| `model/purchase_cost_truth.go` | 新增 | 五态 `PurchaseCostStatus`、七态不可用原因 `CostUnavailableStatus`、`PurchaseCostResult`、统一资格校验 `IsPurchaseCostEligibleForProfit` / `EvaluatePurchaseCostResult`、来源授权 `ValidatePurchaseCostAuthorization`、身份键 `PurchaseCostIdentityKey`、估算记录 `PurchaseCostEstimate`、审计结构 `PurchaseCostAudit`、证据状态机 `CanTransitionPurchaseCostEvidence` 与 `PurchaseCostEvidence`、发布前校验 `ValidatePurchaseCostBeforePublish`、来源分流 `DecideIncomingPurchaseCost`。纯新增，不改既有计费语义。 |
| `model/channel_model_pricing.go` | 修改 | 扩展 `ChannelPurchaseCost` 增加真实性字段（全 `omitempty`，向后兼容）；新增 `TruthStatus`/`IsLegacyUnverified`/`EligibilityRecord`/`PrimaryAmountString`；`CanReplacePurchaseCost` 叠加估算隔离与确认态资格门禁。影响：仅带显式新状态的记录受新门禁，legacy 保持原行为。 |
| `model/purchase_cost_audit.go` | 新增 | `ConfirmManualPurchaseCostWithAudit`：`DB.Transaction` 内写成本 + 写审计，失败整体回滚；服务端注入权限/渠道范围回调，证据必填。 |
| `model/purchase_cost_migration.go` | 新增 | `ClassifyPurchaseCostForMigration`、`BuildPurchaseCostMigrationReport`、`ValidatePurchaseCostMigrationIntegrity`：只读分类统计，不修改历史。 |
| `model/main.go` | 修改 | AutoMigrate 注册 `PurchaseCostAudit`。 |
| `service/automatic_pricing_release.go` | 修改 | `checkPricingVersionContract` 采购成本校验段接入 `ValidatePurchaseCostBeforePublish`：带真实性契约的成本发布前二次资格校验，估算/过期/缺证据阻断。 |
| `controller/channel_model_pricing.go` | 修改 | `channelModelPricingToView` 增加 `purchase_truth` 展示投影；`SetChannelModelPricing` 人工确认分支接入估算拒绝 + `authz.Can` 权限 + 渠道范围 + 同事务审计。 |
| `web/src/features/channels/types.ts` | 修改 | `ChannelPurchaseCostView` 增加真实性字段；新增 `ChannelPurchaseTruthView`；记录增 `purchase_truth`。 |
| `web/src/features/channels/lib/purchase-cost-truth.ts` | 新增 | `describePurchaseTruth` / `hasPurchaseEvidence`：状态文字标识 + 使用限制，纯函数。 |

### 关键兼容决策（避免破坏既有功能与数据）
- 所有新字段 `omitempty`。历史 `Verified=true` 但无状态/证据的记录由 `IsLegacyUnverified()` 标记为待核验，**保留原值继续参与既有计费**，不伪造来源/验证时间/证据（符合 §11.8 与项目"不改变已有功能和数据"红线）。
- 新门禁只对"带显式新状态"的记录强制；legacy 路径保持原行为。
- 未新建第二套权限系统（复用 `authz.Can`）与第二套价格显示契约（未改 `channelPriceDisplayView`）。

---

## 3. 数据迁移报告（本地库只读扫描）

对本地 `one-api.db`（544 行 `channel_model_pricing`）执行只读统计：

| 指标 | 数量 |
|---|---|
| 价格行总数 | 544 |
| 有采购成本记录 | 96 |
| 带新真实性状态契约 | 0 |
| 上游确认 | 0 |
| 人工确认 | 0 |
| 估算（新状态） | 0 |
| legacy verified（标记待核验） | 7 |
| legacy 未验证（历史估算） | 89 |

结论：历史 96 条成本全部无第 11 章证据契约。按施工单 §11.8，不批量伪造证据/验证时间，不删除历史，不把历史估算升级为确认成本。迁移函数已就位（只读分类 + 完整性 fail-closed），生产库迁移属 `production_write`（deny），未执行。

---

## 4. 测试报告

新增/扩展测试（均真实执行，退出码见门禁段落）：
- `model/purchase_cost_truth_test.go`：五态资格矩阵（17 用例）、不可用结果、来源授权、身份隔离（10 变体）、来源分流、证据状态机、发布前校验。
- `model/purchase_cost_isolation_test.go`：显式估算不得写正式成本、legacy 兼容。
- `model/purchase_cost_audit_test.go`：人工确认成功、权限拒绝、渠道范围拒绝、证据必填、审计失败回滚。
- `model/purchase_cost_migration_test.go`：历史分类统计、完整性 fail-closed。
- `controller/channel_purchase_truth_view_test.go`：展示投影（legacy/估算/确认）。
- `web/src/features/channels/lib/__tests__/purchase-cost-truth.test.ts`：展示决策（5 用例）。

### 根因修复记录一：审计事务死锁
- 现象：审计事务测试挂起 5 分钟无输出。
- 根因：事务内调用全局 `DB` 的 `GetChannelModelPricingFor`，单连接 SQLite 下与当前事务争用连接导致死锁；且读旧值不在事务内，破坏原子性。
- 修复：事务内改用 `tx.Where(...).Find` 与 `selectChannelPricingRow`，读写全程同一事务。回归测试 `TestManualCostAuditSameTransaction` 锁定。
- 未删测试、未放宽断言。

### 根因修复记录二：新门禁误伤 legacy 历史成本
- 现象：`service` 测试 `TestAutomaticVersionValidatesPreparedPurchaseContract` 失败（原本应为可发布的 legacy `tiered_expr` 成本被判不可用）。
- 根因：`ValidatePurchaseCostBeforePublish` 用 `TruthStatus()` 判断是否 legacy，但 legacy 与显式 UNKNOWN 都解析为 `UNKNOWN`，导致无显式状态契约的历史估算被新资格门禁误判为不可用而阻断发布。
- 修复：新增 `HasTruthContract()` 明确区分"无状态字段的 legacy 记录"与"显式状态记录"；发布前校验只对带显式契约的记录强制门禁，legacy 保持既有行为（Verified 标记待核验、未验证估算作参考，均不阻断）。回归测试在 `TestValidatePurchaseCostBeforePublish` 增加 legacy 未验证估算用例。
- 未删测试、未放宽断言；修复后该 service 用例单独复验 PASS。

---

## 5. 权限报告

- 人工确认入口 `SetChannelModelPricing` 对显式 `MANUAL_CONFIRMED` 成本强制 `authz.Can(operatorID, role, ChannelSensitiveWrite)` 与渠道写权限范围，operator ID 取自服务端会话（禁信任前端）。
- 事务函数 `ConfirmManualPurchaseCostWithAudit` 二次注入权限/范围回调校验，证据 ID 与哈希必填。
- 权限拒绝/范围拒绝/证据缺失均有测试，且验证"拒绝时不写成本、不写审计"。

---

## 6. 证据报告

- 新增 `PurchaseCostEvidence` 结构（来源类型/渠道/账号/模型/维度/条件/原始价/币种/单位/时间/安全引用/哈希/验证器版本/结果/失败原因），禁明文凭证。
- 状态机 `CanTransitionPurchaseCostEvidence` 服务端控制：`REJECTED` 不能直接转 `VERIFIED`，`REVOKED` 不可恢复，`EXPIRED` 只能重新进入验证链路。
- 真实证据关联情况：本地库 96 条成本均无新证据契约字段。真实上游账单/账户余额证据仍 `BLOCKED: AUTHORIZATION_REQUIRED`（成本验证引擎既有结论，未改变）。

---

## 7. 端到端报告

代码级链路已打通：上游报价 → 成本解析/身份匹配 → 真实性资格校验 → 估算隔离写入门禁 → 人工授权与同事务审计 → 发布前二次校验 → 管理端状态展示。

未完成的真实端到端项（如实标注）：
- 真实供应商发票行、账户余额授权、真实账单四级链（`BLOCKED: AUTHORIZATION_REQUIRED`，需生产凭据，红线禁止创建账号/读取运营密钥）。
- 真实浏览器 H5 端到端（托管 3000 为旧二进制，未授权重启；隔离实例浏览器验证未执行）。
- 多数据库（MySQL/PostgreSQL）迁移实跑（DSN 未配置，端口未开）。

---

## 8. 剩余风险清单

1. 历史 96 条成本无证据契约，7 条 legacy verified 仅标记待核验，未强制失效（避免破坏既有计费；如需强制需用户授权）。
2. `PurchaseCostEstimate` 独立估算表未建物理表（估算记录目前通过 `DecideIncomingPurchaseCost` 决策 + 写入门禁隔离，落库到独立表属后续阶段）。
3. 成本身份键 `PurchaseCostIdentityKey` 已实现并有隔离测试，但尚未接入"仅按 model_name 查询最新成本"的生产查询改造（已审计 `loadChannelPricingFor` 使用完整 `ChannelPricingIdentity`，未发现纯 model_name 查询最新成本的路径）。
4. 真实账单/余额证据、多数据库迁移、浏览器 H5 端到端为外部 BLOCKED。
5. 本机并发会话可能改写共享文件；最终提交前需 `git status` 核对、显式清单暂存。

---

## 9. 门禁执行结果

| 命令 | 退出码 | 结果 |
|---|---|---|
| `go test ./model/ -count=1` | 0 | PASS（含全部新增采购成本测试） |
| `go test ./service/ -count=1` | 0 | PASS |
| `go test ./controller/ -count=1` | 0 | PASS |
| `go test ./model/ ./service/ ./controller/ -count=1` | 0 | PASS（最终复核，三包全绿） |
| `go build ./model/ ./service/ ./controller/` | 0 | PASS |
| `bun run typecheck`（`tsgo -b`） | 0 | PASS |
| `npx oxlint`（新增前端 3 文件） | 0 | PASS（0 warnings / 0 errors） |
| `npx vitest run src/features/channels/lib/__tests__/purchase-cost-truth.test.ts` | 0 | PASS（5/5） |
| `npx vitest run src/features/channels src/features/pricing` | 1 | 1 既有失败：`image-tier-badge.test.ts` 的 "does not render an absurd markup from nominal model_ratio"（期望 markup=null，实际 24975）。该文件与 HEAD 完全一致（git diff 0 行），相关 lib（backend-comparison/channel-view/dynamic-price）为会话前既有未提交改动，非本轮第 11 章改动引起。未删测试、未放宽断言。 |
| `gofmt -l`（本轮改动 Go 文件） | 0 | 无输出，PASS |
| `git diff --check` | 0 | 无输出，PASS |

### 并发会话干扰说明
- 首轮 `go test` 期间，并发会话正在重构定价发布链路（`service/uterroute_pricing_version.go`、`pricing_publish_verification.go` 等），出现 `VerifyPublishedPricingVersion` 签名不匹配的 build failed 与 4 个 UterAPI 渠道创建测试失败（`CHANNEL_SCOPED_PENDING` vs `ACTIVE`）。
- 按项目纪律先核对文件 mtime（00:52:57 晚于测试启动）与调用链再归因，确认非本轮改动；待并发会话稳定后重跑，三包全绿（EXIT=0）。
- 未修复/回滚并发会话正在修改的文件。

---

## 10. 最终状态

`PARTIALLY_VERIFIED`：代码级采购成本真实性、估算隔离、资格校验、授权审计、证据状态机、身份键、发布门禁、展示闭环已实现并有单元测试；真实账单授权、多数据库迁移、浏览器端到端为 BLOCKED/NOT_EXECUTED，不宣称采购成本治理整体完成。
