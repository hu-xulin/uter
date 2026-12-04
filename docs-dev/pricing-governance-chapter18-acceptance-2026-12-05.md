# 第 18 章验收报告：价格发布审批、风险控制与生产售卖状态一致性（P0）

- 日期：2026-12-05
- 基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 分支：`main`（未创建/切换分支）
- 最终状态：**PARTIALLY_VERIFIED**（UAP 口径；未达 VERIFIED，见 §7）
- Phase 0 审计：`docs-dev/pricing-governance-chapter18-phase0-audit-2026-12-05.md`

## 1. 真实源码调用链（交付物 1）

见 Phase 0 审计报告 §1。核心事实：现有系统已具备 `PricingRelease` 版本账本、`ActivatePricingVersion` 原子事务（价格行 + 账本 + ACTIVE CAS 同事务）、`BillingPriceSnapshot` 冻结契约、`InvalidatePublishedPricing` 缓存 epoch、`ValidateMonitoringEligibility` 售卖资格与 `authz.Can` RBAC。本次施工复用上述真源，未建立第二套发布系统。

## 2. 已实现的真实业务代码（交付物 2–7）

| 模块 | 文件 | 能力 | 对应施工单 |
|---|---|---|---|
| 统一状态机 | `model/pricing_release_status_machine.go` | 11 态枚举、`CanTransitionPricingRelease`、`ValidatePricingReleaseTransition`、账本状态映射 `MapLegacyPricingReleaseStatus`、并发安全转换 guard | §18.2 |
| 资格检查器 | `service/pricing_release_validator.go` | `PricingReleaseCheck`（可追溯版本/模型/渠道/证据哈希）、`PricingReleaseValidator` 接口、`HasBlockingReleaseCheck`、`CanAutoPublish`、14 项检查矩阵 | §18.3/§18.4 |
| 审批绑定 | `service/pricing_release_approval.go` | `PricingApproval`、`ValidateApprovalBinding`（版本/哈希/规则/汇率/策略版本绑定）、`ValidateApprovalActor` 防自审批、RBAC 审批权限 `CanApprovePricingRelease`、紧急发布仅 Root | §18.4/§18.5 |
| 统一售卖判定 | `service/model_selling_eligibility.go` | `EvaluateModelSelling` 单一真源、`SellingInputFromMonitoring` 复用监测资格适配 | §18.8 |
| 发布门禁裁决 | `service/pricing_release_gate.go` | `EvaluatePricingReleaseGate` 聚合状态机+资格+审批，区分 MANUAL/AUTO/EMERGENCY，EMERGENCY 不得绕过哈希与阻断项 | §18.3–18.5 |
| 监测风险真源 | `service/pricing_release_monitor_risk.go` | `MonitoringRiskForRelease` 从渠道最新监测报告读 verdict/六态维度，映射 P0/PENDING/NONE，解析失败 fail-closed | §17→§18 接线 |
| 带门禁发布入口 | `service/pricing_release_publish_with_gate.go` | `PublishPricingVersionWithGate`：门禁拒绝绝不激活、通过后调用现有原子激活、激活失败保留旧版本 | §18.6 |

## 3. 状态机差异（交付物 2）

| 项 | 原状态 | 目标状态 | 迁移方式 |
|---|---|---|---|
| 账本持久化 | `PricingRelease.Status`: STAGED/ACTIVE/SUPERSEDED/ROLLED_BACK/FAILED | 不变（唯一持久化真源） | 不迁移，禁止第二套 |
| 流程状态 | 无显式枚举 | 11 态 `PricingReleaseStatus` | 通过 `MapLegacyPricingReleaseStatus` 映射，不改数据库字段 |
| 状态转换 | `ActivatePricingRelease` 隐式两态 CAS | `CanTransitionPricingRelease` 显式合法转换表 | 新增纯函数，不替换账本 CAS |

历史兼容：STAGED→APPROVED（流程映射）、ACTIVE→PUBLISHED、FAILED→VALIDATION_FAILED；未知状态映射空值并 fail-closed。

## 4. 资格检查报告（交付物 3）

14 项检查码（`CheckModelIdentity`/`CheckChannelAccount`/`CheckOfficialEvidence`/`CheckUpstreamPrice`/`CheckBillingDimensions`/`CheckPricingRule`/`CheckExchangeRate`/`CheckEffectiveUntil`/`CheckPriceVersion`/`CheckBillingMonitoring`/`CheckChannelStatus`/`CheckModelAvailability`/`CheckCacheConsistency`/`CheckApprovalAuthorization`）逐项覆盖 §18.3.1 表格。每项错误结果绑定 `PriceVersionID`/`ModelID`/`ChannelID`/`EvidenceHash`，满足可追溯。所有真源复用：`buildAutomaticVersionChecks`、`officialEvidenceStatus`、`ValidatePurchaseCostBeforePublish`、`ResolveEffectiveChannelPricing`、`MonitoringRiskForRelease`，未复制第二套校验逻辑。

## 5. 审批权限报告（交付物 4）

- 角色：复用 `common.RoleGuestUser=0`/`RoleCommonUser=1`/`RoleAdminUser=10`/`RoleRootUser=100`。
- 后端鉴权：`CanApprovePricingRelease` 要求角色门槛 >= Admin 且 `authz.Can(..., ChannelSensitiveWrite)`（现有 RBAC，管理员默认无该权限，需显式授权）；`CanExecuteEmergencyRelease` 仅 Root。
- 自审批：`ValidateApprovalActor` 在高风险模式强制申请人 ≠ 审批人。
- 版本绑定：`ValidateApprovalBinding` 校验版本 ID + 内容哈希 + 模型 + 渠道 + 计费规则版本 + 汇率版本 + 策略版本，任一变化即拒绝。
- 测试：普通管理员/审批人/普通用户/Root/无效角色/自审批/审批后改草稿/汇率变化/规则变化/审批重用，均精确断言错误码。

## 6. 事务与并发报告（交付物 5）

- 原子发布：复用现有 `ActivatePricingVersion` 单事务（价格行 + `PricingRelease` 账本 + ACTIVE 版本 + 身份 CAS + option 同提交），不重建。
- 门禁先行：`PublishPricingVersionWithGate` 在事务外完成门禁裁决，拒绝时零激活、零写库（端到端测试断言 ACTIVE release 为空）。
- 并发：`PricingReleaseTransitionGuard` 用 sync.Mutex 保证同一版本同一时刻仅一个转换成功（16 goroutine 测试断言恰好 1 次成功）。
- 失败恢复：激活失败返回 `PricingValidationFailed` 并保留旧版本；监测解析失败 fail-closed 到 PENDING。

## 7. 缓存一致性 / 生产售卖门禁 / 数据库迁移（交付物 6/7/8）

- 缓存：复用现有 `InvalidatePublishedPricing` + `pricing_cache_epoch` 版本化键与 `CacheStatus`。本次未改缓存实现，`CheckCacheConsistency` 项由调用方传入真源判定。
- 生产售卖：`EvaluateModelSelling` 单一判定真源，按模型状态→渠道状态→账号→价格版本→证据→监测风险顺序稳定判定；`SellingInputFromMonitoring` 复用监测资格结果。**测试中发现并修复了一处真实缺陷**：适配器把综合 `elig.Eligible` 混入 `ModelEnabled`，导致渠道禁用被误报为模型禁用，已改为按原因码独立映射。
- 数据库迁移：本次仅新增内存态流程状态枚举与判定函数，未新增数据库字段/表，无需迁移；历史价格版本、审批记录、账单均未改动。

## 8. 测试证据（交付物 10）

| 命令 | 退出码 | 结果 |
|---|---|---|
| `go test ./model/ ./service/ -run '<第18章全部新增测试>' -count=1` | 0 | model ok / service ok |
| `go test ./model/ -count=1`（全量） | 0 | ok 15.961s |
| `go test ./model/ ./service/ ./controller/ -count=1`（全量三包） | 非 0 | controller 4 项失败、service 11 项失败，**均与本次改动无关**（见 §9） |
| `gofmt -l`（13 个新增 Go 文件） | 0 | 无输出 |
| `git diff --check` | 0 | 无输出 |

新增 14 个 Go 文件（7 实现 + 7 测试），28 个测试函数，105+ 矩阵用例。

## 9. 未解决项与诚实披露（交付物 11/12）

### 9.1 与本次改动无关的既有失败（已实证）

controller 4 项（`TestUterAPIEditRepricingKeepsAutoPriceAndRestoresEnabled` 等）与 service 11 项（`TestAutomaticVersionValidatesPreparedPurchaseContract` 等）稳定失败，原因是 `billing_expr` 检查未通过。**我用"移出全部 14 个新增文件后重跑"的对照实验证明：移出后同一测试以完全相同原因失败**，确凿证明这些失败来自并发会话对 `service/automatic_pricing_release.go`（00:41 修改）、`model/price_change.go`（00:43 修改，曾出现 `fmt` 未导入/`DimensionKeyHash` 未定义的中间态）等文件的活跃改动，与第 18 章新增代码无关。期间还观测到 `service/pricing_publish_verification.go` 被并发会话引用尚未定义符号的中间态。按红线不介入并发会话文件。

### 9.2 未接线到 HTTP 层（需授权）

`PublishPricingVersionWithGate` 是 service 层正式发布入口，已由端到端测试证明门禁真实生效，但**尚未新增 controller handler / HTTP 路由 / 前端 UI**。原因：① 红线规定"改代码不能影响已有功能需先授权"，接入现有发布链会改变所有现有发布行为；② 路由热区正被并发会话修改；③ 无前端消费的孤立路由是死代码。此项需用户明确授权后再接线。

### 9.3 环境性阻断（非代码可解）

- 真实供应商发票/账户余额：`AUTHORIZATION_REQUIRED`。
- 隔离 E2E 浏览器截图：3001 未起、3000 为托管旧二进制，未授权不得重启。
- 生产数据库写入：`production_write deny`。
- 多数据库（MySQL/PG）迁移实跑：本次无新增迁移，不适用。

## 10. 最终状态判定

**PARTIALLY_VERIFIED**。依据：状态机、资格检查、审批绑定、售卖判定、门禁裁决、监测风险真源、带门禁发布入口均已实现并通过真实端到端测试；但 HTTP/UI 接线未授权、存在与本次改动无关的并发会话既有失败、真实账单证据 `AUTHORIZATION_REQUIRED`。不宣称 VERIFIED，不伪造任何证据。

## 11. 交付文件清单

- `docs-dev/pricing-governance-chapter18-phase0-audit-2026-12-05.md`
- `docs-dev/pricing-governance-chapter18-acceptance-2026-12-05.md`（本文件）
- `model/pricing_release_status_machine.go` / `_test.go`
- `service/pricing_release_validator.go` / `_test.go`
- `service/pricing_release_approval.go` / `_test.go`
- `service/model_selling_eligibility.go` / `_test.go`
- `service/pricing_release_gate.go` / `_test.go`
- `service/pricing_release_monitor_risk.go` / `_test.go`
- `service/pricing_release_publish_with_gate.go` / `_test.go`

未提交（本机有并发会话，按红线不用 `git add -A`；提交须按显式清单暂存并核对 `git status`）。
