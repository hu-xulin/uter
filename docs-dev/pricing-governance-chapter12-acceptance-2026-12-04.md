# 定价治理施工单第 12 章验收报告：模型计费监测、账单准确性验证与异常闭环

- 执行日期：2026-12-04
- 基线分支/HEAD：`main` / `9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 工作区约束：会话开始时已有 122 个未提交文件（第 1/3/4/5/7 章及其他会话产物），全部保留，未 reset、未覆盖、未使用 `git add -A`
- 最终状态：**PARTIALLY_VERIFIED**（存在 `BLOCKED: AUTHORIZATION_REQUIRED` 与未执行的真实数据验证，不得宣称计费准确性验证已完成）

---

## 1. 源码审计报告（真实调用链与职责边界）

### 1.1 真实调用链（按源码逐跳核对）

```text
已发布售卖模型
  model.Channel.GetModels()                       model/channel.go:318
  model.ResolveEffectiveChannelPricing()          model/channel_model_pricing.go:3131
    ↓
监测任务创建
  controller.CreateUpstreamMonitorTask()          controller/upstream_monitor.go:302
  controller.normalizeUpstreamMonitorRequest()    controller/upstream_monitor.go:70
    ↓
监测任务调度
  service.RunScheduledUpstreamMonitor()           service/upstream_monitor.go:518
  controller/system_task_handlers.go:50
    ↓
监测渠道和模型选择
  service.resolveUpstreamEndpoint()               service/upstream_monitor.go:165
  service.reconcileMonitorModelsWithChannel()     service/upstream_monitor.go:117
  service.filterEligibleMonitorModels()  【本次新增】service/upstream_monitor_eligibility.go
  service.restrictProbeModelsByScope()            service/upstream_monitor_run.go:94
  service.selectProbeModels()                     service/upstream_monitor_cost.go:483
    ↓
测试请求构造与上游调用
  service.RunUpstreamMonitor / probe*             service/upstream_monitor_dimensions.go
  service.throughUterChat()                       service/upstream_monitor_transport.go:895
    ↓
上游用量和计费信息读取
  service.parseChatUsage / cacheDimensionsFromUsage  service/upstream_monitor_billing.go:288
    ↓
Uter 计费计算（复用正式计费契约）
  service.reconcileBilling()                      service/upstream_monitor_billing.go:111
  service.theoreticalQuotaDetailedWithSemantic()
  model.BillingPriceSnapshot（冻结凭证）           model/billing_price_snapshot.go:70
    ↓
用户余额和账单记录（由网关正常计费链路产生，监测模块不直接写）
  pin token → middleware/auth.go:768 渠道约束 → relay 计费
    ↓
理论费用与实际费用比较
  service.withinTolerance()                       service/upstream_monitor_billing.go:541
  service.buildBillingVerificationChain()         service/upstream_monitor_billing.go:581
    ↓
监测结果保存
  model.CreateUpstreamMonitorReport()             model/upstream_monitor.go:226
    ↓
异常记录与告警
  UpstreamVerdict（pass/marginal/fail/error）+ DimensionVerdicts
  ⚠ 未发现独立告警状态机（DETECTED→CLASSIFIED→…）
```

### 1.2 职责边界核查结论

| 边界项 | 结论 | 证据 |
|---|---|---|
| 监测模块直接写官方价/渠道采购价/售价/价格规则/发布 | **未发现** | 静态守卫 `service/pricing_write_sovereignty_guard_test.go:36` `TestMonitorModuleNeverWritesPricingTables` 扫描全部含监测符号的生产文件，禁止调用 6 类价格写入函数；本次 `go test ./service -count=1` PASS |
| 监测以成功结果代替渠道价格验证 | **未发现** | 四级证据链默认全 unverified，`BillingReconciliation.Derivation` 仅 `INDEPENDENT` 可支撑 matched |
| 监测密钥自生成 | **未发现** | `TestMonitorModuleHasNoGeneratedSecretPaths` PASS；唯一例外是用户配置密钥派生的 pin token |
| 监测请求与真实用户资金隔离 | **存在真实缺口（BLOCKED）** | `throughUterChat()` 用 pin token 发起真实网关计费请求；全仓检索 `IsMonitoring` / `MonitoringRequestContext` / `is_monitor` 在计费、余额、账单链路零命中；`middleware/auth.go:768` 只把 pin 解析为渠道约束，未注入服务端监测身份 |

### 1.3 同类排查清单（按用户「报告问题必须全系统同类排查」铁律）

| 同类实例（监测入口/执行文件） | 资格校验状态 | 原因 |
|---|---|---|
| `service/upstream_monitor.go` | 已接入（经执行入口） | 调度与端点解析 |
| `service/upstream_monitor_run.go` | **已接入（本次修改）** | 两个执行入口共用同一 scoped 函数 |
| `controller/upstream_monitor.go` | 未改（仅模型属于渠道的既有限制） | 创建态不阻断存量草稿任务；执行态为准 |
| `service/upstream_monitor_auto_gate.go` | 未改（无模型枚举） | 只决定调度开关 |
| `service/upstream_monitor_sync.go` | 未改（任务生命周期） | 不执行探针 |
| `service/upstream_monitor_credentials.go` | 未改 | 凭据读取 |
| `service/upstream_monitor_billing.go` | 未改 | 计费对账，已有 fail-closed |
| `service/upstream_monitor_cost.go` | 未改 | `selectProbeModels` 在资格过滤之后执行 |
| `service/upstream_monitor_transport.go` | 未改 | 请求执行 |
| `service/upstream_monitor_dimensions.go` | 未改 | 探针实现 |
| `web/src/features/upstream-monitor/**` | 未改 | 前端展示 |

结论：所有会真正发起付费探针的执行路径都汇聚到 `RunAndPersistUpstreamMonitorScopedWithOptions`，本次在该唯一收口处接入资格门禁，属于源头修补，不是逐点补丁。

---

## 2. 修改清单

| 文件 | 变更 | 影响 |
|---|---|---|
| `service/upstream_monitor_eligibility.go`（新增） | 新增 `MonitoringEligibility` + 稳定原因码 + `ValidateMonitoringEligibility` + `filterEligibleMonitorModels`；价格资格复用 `model.ResolveEffectiveChannelPricing`，不建第二套判定 | 仅在正式售卖计费监测（配置了 Uter 探针令牌且任务绑定渠道）下生效；静态质量监测行为不变 |
| `service/upstream_monitor_run.go` | 在执行入口加入资格过滤；全部模型被剔除时 fail-closed 返回错误；把剔除原因写入运行摘要 | 停用渠道/被移出已选列表/价格失效的模型不再发付费探针、不再生成报告 |
| `service/upstream_monitor_types.go` | `UpstreamMonitorRunSummary` 新增 `eligibility_skipped` 字段 | 前端与 API 可直接看到被剔除模型原因，不把剔除误读为 PASS |
| `service/upstream_monitor_eligibility_test.go`（新增） | 9 场景资格矩阵 + 执行期间停用 + 过滤保序测试 | 锁定全部原因码与真例外（历史无映射 alias 回退） |

未改动任何价格写入、余额扣减、账单写入、渠道配置代码。

---

## 3. 计费验证报告（按模型的适用计费维度）

**状态：NOT_VERIFIED。** 本次未获得真实调用授权（需要 Root 凭据和渠道密钥；用户红线禁止创建账号、禁止读取运营凭据），因此没有执行任何真实付费探针，也没有产生模型级计费维度验证结果。不得用代码覆盖率替代本项。

代码层已实现的维度覆盖（供后续授权验证时逐维执行）：input/output token、cache read/creation、reasoning（若 usage 返回）、audio、image、per-request、per-second、long context、batch、task usage；每维 verdict 见 `service/upstream_monitor_dimension_verdict.go`，价格条件由 `model.ChannelPricingDimensions` 冻结（第 4 章成果）。

---

## 4. 账单一致性报告（三类费用）

**状态：NOT_VERIFIED（代码层 PARTIALLY_VERIFIED）。**

| 费用类型 | 现有对应字段 | 本次结论 |
|---|---|---|
| `EXPECTED_COST`（理论费用） | `BillingReconciliation.TheoreticalQuota`，由冻结凭证独立重算 | 代码层已实现；真实值未采集 |
| `UPSTREAM_REPORTED_COST`（上游明确实际费用） | **无独立字段**；现有 `ActualCostUSD` 来自本方 `billing_cost_breakdowns`，是采购结算行而非上游自报费用 | 缺口，标 NEEDS_REVIEW |
| `UTER_CALCULATED_COST`（Uter 正式计费结果） | `UterActualQuota`（冻结凭证的实扣 quota），四级链 `UTER_SETTLEMENT_*` | 代码层已实现；真实值未采集 |

比较状态仅有 `unverified / matched / mismatched`，缺少 `NORMALIZED_MATCH / NEEDS_REVIEW / REJECT_IDENTITY / REJECT_DIMENSION`；金额容差为集中常量 `billingToleranceDivisor=20`（5%）+ `billingToleranceAbsQuota=1`，未按模型/维度/币种分别配置与版本审计。因此不宣称 §12.7 完整通过。

---

## 5. 资金隔离报告

**状态：BLOCKED: AUTHORIZATION_REQUIRED。**

证据：`service/upstream_monitor_transport.go:895-933` 使用 `sk-<配置key>-<channelId>` pin token 向真实网关发起 `/v1/chat/completions`；该 token 在 `middleware/auth.go:768` 被解析为渠道固定约束，然后进入正常 relay 计费、余额扣减与账单写入链路。全仓检索未发现服务端监测身份标记贯穿到计费/账单/统计组件，只有「在监测侧读取冻结凭证」的审计能力。

因此无法证明：不扣真实用户余额、不产生正式用户账单/消费流水、不改变消费统计、不产生真实用户通知。按用户红线，修复必须改动真实资金链路并可能影响已有账单数据，未经单独授权不得实施；本次停在审计证据层，不宣称隔离完成。

---

## 6. 异常测试报告

- 已执行：`go test ./service -count=1` → `ok … 64.369s`，退出码 0。覆盖既有 usage 缺失/类型错误/负数、模型替换、重试、幂等、注入误报、token 膨胀、种子守卫等测试。
- 新增：9 场景资格矩阵、执行期间停用、剔除保序与原因码精确断言，全部 PASS。
- 未执行：真实流式中断、客户端取消、DNS/TLS/超时、HTTP 429/5xx、服务重启恢复、真实计费引擎失败与数据库写入失败的端到端场景。标 **NOT_VERIFIED**。

---

## 7. UI 报告

- 代码层：监测页位于 `web/src/features/upstream-monitor/`，已有渠道选择、模型范围、执行、报告详情与历史结果；结果以 `BillingReconciliation` + `DimensionVerdicts` 展示，不是单一绿色 PASS。
- 本次为资格剔除原因新增 `eligibility_skipped` 响应字段，前端未做对应展示改造（字段默认不显示，不影响现有渲染）。
- 桌面端 / H5 / 空数据 / 加载中 / 无权限 / 大量模型 / 多任务并发 / 证据缺失等浏览器矩阵 **未执行**，标 **NOT_VERIFIED**；不得宣称 UDS 8.0 验收通过。

---

## 8. 性能及预算报告

- 代码层并发上限：`upstreamMonitorModelConcurrency = 4`（`service/upstream_monitor_run.go:17`），任务级 `ProbeMaxConcurrency` 只能向下夹紧；按渠道/模型预算见 `ProbeCostAuthorization` 与 `chargeProbeUsage`。
- 资格门禁在发请求前执行，不合格模型不会产生任何上游费用，属于节省成本的额外保护。
- 真实并发压测、预算耗尽争抢、任务耗时统计 **未执行**，标 **NOT_VERIFIED**。

---

## 8.5 门禁执行记录（真实命令与退出码）

| 命令 | 退出码 | 结果 |
|---|---|---|
| `go test ./service -run 'TestMonitoringEligibility\|TestFilterEligibleMonitorModels' -count=1` | 0 | `ok … 4.361s` |
| `go test ./service -count=1` | 0 | `ok … 64.369s`，含价格写入主权守卫与密钥生成守卫 |
| `go test ./model/ ./controller/ ./relay/ ./pkg/billingexpr/ -count=1` | 1 | model / relay / billingexpr `ok`；controller 7 项 FAIL |
| `go test ./controller -run '<上述7项>' -count=1`（定向重跑） | 1 | 稳定失败，调用链不含本次修改函数 |
| `gofmt -l`（本次 4 个 Go 文件） | 0 | 无输出 |
| `git diff --check`（本次修改） | 0 | 无输出 |
| `npm run typecheck` | 1 | 5 个 `TS2554`，位于 `channel-model-pricing-summary.test.tsx:276-290`；该文件由并发会话于 23:03 修改，早于本次开始时间，与第 12 章改动无关 |
| `npx vitest run src/features/pricing src/features/channels src/features/upstream-monitor` | 1 | 155 文件：153 通过 / 2 失败；1636 用例：1634 通过 / 2 失败。失败为 `image-tier-badge.test.ts`（断言 24975≠null）与 `channel-configuration.test.tsx`（30s 超时），均非监测模块文件，本次未改任何前端代码 |

前端定向复验（`npx vitest run src/features/pricing/__tests__/image-tier-badge.test.ts src/features/channels/components/__tests__/channel-configuration.test.tsx`，退出码 1）：`channel-configuration.test.tsx` 单独运行 PASS，证明全量失败是并发 worker 环境性超时；`image-tier-badge.test.ts` 仍 `expected 24975 to be null`，是定价角标的既有断言失败，与第 12 章监测改动无调用关系，不删测试、不放宽断言，留作遗留项。

QE 证据批次（`qe-evidence-batch` / `qe-verify-batch`）**未执行**：本机并发会话在本次工作期间持续改写定价文件，源码指纹不稳定；按项目红线不在漂移状态下生成批次或宣称 `COHERENT_VERIFIED`。权威逐改动结论以上述真实命令与退出码为准。

controller 失败明细：`TestUterAPIEditRepricingKeepsAutoPriceAndRestoresEnabled`、`TestCreateUterAPIChannelsCreatesOneChannelPerSlot`、`TestCreateUterAPIChannelsPersistsXC0RedirectAlias`、`TestCreateUterAPIChannelsFillsConsoleCredentialsFromSystemSettings`、`TestImmediateTaskSettlementDatabase`（3 个子用例）。三项 Uter-API 用例依赖 `service/channel_batch_pricing.go`（并发会话 23:43 修改），结算用例断言费用翻倍；失败测试文件均未引用 `RunAndPersistUpstreamMonitor*` / `ValidateMonitoringEligibility` / `filterEligibleMonitorModels`，判定为既有或并发会话产物，非本次回归。按治理铁律不删测试、不放宽断言，不擅自修复他人并发改动。

---

## 9. Git 报告

- 分支：`main`（未创建/切换分支）
- 基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 会话开始 `git status --short`：122 个变更（含大量既有未提交章节成果与删除的历史报告），全部保留
- 本次新增/修改文件：见第 2 节（4 个文件，其中 2 个新增）
- 提交状态：**未提交**。本机存在并发会话，提交前必须按显式文件清单暂存，禁止 `git add -A`

---

## 10. 遗留问题清单（未验证 / 被阻断 / 需人工决策）

| 编号 | 项目 | 状态 | 解除条件 |
|---|---|---|---|
| L1 | 监测请求服务端身份与真实资金隔离 | `BLOCKED: AUTHORIZATION_REQUIRED` | 用户明确授权改动 relay 计费/余额/账单链路，允许新增独立监测账本或跳过正式账单 |
| L2 | 真实模型级计费维度验证与账单一致性 | `NOT_VERIFIED` | 取得 Root 凭据与渠道探针令牌的合规使用授权，在隔离实例执行并保留证据 |
| L3 | `UPSTREAM_REPORTED_COST` 独立字段 | 未实现 | 上游协议提供自报费用字段后接入；当前不得用采购结算行冒充 |
| L4 | 比较状态机（6 态）与按维度容差配置+版本审计 | 未实现 | 独立施工单；不得为通过测试放宽现有 5% 断言 |
| L5 | 任务创建时冻结渠道/映射版本与 `SnapshotHash` | 部分满足：请求级冻结凭证已覆盖价格/表达式/usage/语义/分组倍率，任务级快照缺失 | 需在任务模型新增快照列与迁移；不得破坏重试复用最早快照的既有修复 |
| L6 | 独立异常告警状态机与人工处理闭环 | 未实现 | 需新增告警表/API/UI 与状态转换审计 |
| L7 | 浏览器 E2E / H5 / 并发压测 | `NOT_VERIFIED` | 隔离栈启动并完成矩阵执行 |

---

## 最终裁决

按 §12.15.3 验收门槛：职责边界 PASS、模型选择 PARTIALLY_VERIFIED（本次已修复执行态）、配置快照 PARTIALLY_VERIFIED、资金隔离 BLOCKED、计费引擎复用 PASS、usage 校验 PASS（代码层）、多维度计费 PARTIALLY_VERIFIED、金额比较 PARTIALLY_VERIFIED、倍率计算 PARTIALLY_VERIFIED、流式/幂等/追溯/异常闭环 PARTIALLY_VERIFIED 或 NOT_VERIFIED、UI NOT_VERIFIED、并发控制 PARTIALLY_VERIFIED。

**至少一项 P0 门槛未通过，整体不得宣称监测系统已完成计费准确性验证。最终状态：PARTIALLY_VERIFIED。**
