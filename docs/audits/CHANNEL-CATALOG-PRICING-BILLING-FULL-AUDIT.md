# 上游模型目录、价格管理与真实计费监测 — 综合审计报告

> 审计基线 HEAD：`8421ea09f6b195ca81b2f86819dfedcd62dc0c90`（本地 = origin/main，0 ahead/0 behind）
> 交付时 HEAD：`99362dd0ae1d38fa63ccfc68e95861ae3323b8d6`（并发会话持续推进，本地 = origin/main）
> 分支：`main`（未新建分支、未 force push、未丢弃用户改动）
> 整体状态：**PARTIALLY_VERIFIED** — 代码级的目录/价格/隔离链路已验证；真实上游调用、真实扣费、供应商正式账单对账受外部条件限制，为 BLOCKED/UNVERIFIED。

---

## 1. 基线 / 工作区 / 测试基线

| 项 | 值 |
|---|---|
| 基线分支/HEAD | `main` / `8421ea09f`（fetch origin main 后与远程一致，0/0） |
| 交付时 HEAD | `99362dd0a`（本地 = origin/main；并发会话推进） |
| 工作区脏区 | 424 文件（98 修改 + 326 未跟踪），主要为并发会话 WIP（`.uap/`、Bailian、UDS8 脚本、30+ 数据库备份），全程未触碰 |
| 暂存区 | 审计开始时为空；审计执行期间未执行 git add/commit/push，本报告于审计收尾后单独提交 |
| 测试基线 | `go build ./...` EXIT=0；`go test ./constant/` EXIT=0；渠道隔离+对账相关测试 EXIT=0 |

## 2. 本轮改动清单

| 文件 | 根因 / 目的 |
|---|---|
| `web/src/features/channels/constants.ts` | 新增语义准确的 `UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES`（=60/64/65），旧名 `NEW_API_COMPATIBLE_CHANNEL_TYPES` 降为兼容别名。根因：后端 `IsNewAPICompatibleChannelType` 仅认 type 60，前端同名集合却含 64/65，名称会把 Uter-API/Uter Route 误归为 New API 渠道，诱导维护者接入 New API 目录/价格接口 |
| `web/src/features/channels/lib/channel-plugin-extensions.ts` | 三处任务插件调用点改用语义名；修正误导性注释 |
| `web/src/features/channels/lib/channel-form.ts` | `buildSettingJSON` 的任务插件写入改用语义名 |
| `web/src/features/channels/components/drawers/channel-mutate-drawer.tsx` | 任务插件 UI 门禁用语义名 |
| `web/src/features/channels/lib/__tests__/channel-identity-isolation.test.ts`（新增） | 红绿守卫：语义集合精确 = 60/64/65、排除百炼(17)/普通 OpenAI(1)、旧名与新名等价 |

上述 5 个文件已由并发会话以 commit `e64535538 fix(channels): isolate Uter relay plugin capability` 完整入库（92+/10-），内容核对无误、未被覆盖。

---

## 3. 功能现状清单（19 项）

状态口径：`IMPLEMENTED`（实现完整且有测试证据）/ `PARTIALLY_IMPLEMENTED`（部分实现）/ `IMPLEMENTED_UNVERIFIED`（代码存在但需真实环境才能验证）/ `INCORRECT`（存在逻辑错误）/ `NOT_IMPLEMENTED`（缺失）。

| # | 功能 | 状态 | 关键实现 / 证据 | 复用判断 |
|---|---|---|---|---|
| 1 | 创建/编辑渠道 | IMPLEMENTED | `controller/channel_draft.go`、`channel-mutate-drawer.tsx`；草稿事务、幂等键、多 Key 模式校验 | 直接复用 |
| 2 | 获取上游模型目录（Uter.ai/Uter-API/Uter Route/百炼） | IMPLEMENTED | `service/uterroute_upstream_task.go`、`service/uterapi_*`、`service/bailian_catalog.go`、`service/upstream_console_catalog.go`，各自专用实现 | 直接复用 |
| 3 | 获取官方价格 | IMPLEMENTED | `service/vendor_official_pricing.go`：厂商官网 > Models.dev > LiteLLM > 渠道证据；`mergeOfficialReferences` 整行 first-wins（守卫 `vendor_official_pricing_dimension_test.go`） | 直接复用 |
| 4 | 获取渠道实际价格 | IMPLEMENTED | `service/generic_upstream_pricing.go`、`service/uterapi_credit_exchange_rate.go`、`bailian_pricing_page.go`、Uter Route 专用解析器 | 直接复用 |
| 5 | 模型手工选择 | IMPLEMENTED | `controller/manual_model_selection_boundary_test.go`（6 用例 PASS）：`TestBailianDiscoveryRespectsManualModelSelection` 等 | 直接复用 |
| 6 | 模型自动跟随（mirror） | IMPLEMENTED | `TestMirrorUpstreamModelListModeAppliesDetectedChanges` PASS；新增模型进 review 不自动写入选择（`TestUserInitiatedApplyStillExpandsSelection`） | 直接复用 |
| 7 | 价格批量计算 | IMPLEMENTED | `service/channel_batch_pricing.go`、`channels.settings.batch_pricing_config` | 直接复用 |
| 8 | 单模型手工价保护 | IMPLEMENTED | `TestApplyChannelLifecycleSnapshotRetainsManualPrice`、`TestManualPriceReactivatesDisabledModel` PASS | 直接复用 |
| 9 | 定时价格更新 | IMPLEMENTED | `SyncGenericChannelPricing`、`runUterRouteUpstreamSync`、调度锁/退避；两路径统一走 `CommitUterRoutePricingVersion` | 直接复用 |
| 10 | 价格版本发布 | IMPLEMENTED | `service/uterroute_pricing_version.go` 状态机、`uterroute_pricing_version_commit.go` 统一提交 + 目录绑定校验 | 直接复用 |
| 11 | 模型真实调用测试 | IMPLEMENTED_UNVERIFIED | 监测探针 `service/upstream_monitor_probes.go`、`relay` 调用链；代码存在，无授权凭据无法做真实上游调用 | 复用；真实环境待验 |
| 12 | 监测任务 | IMPLEMENTED | `service/upstream_monitor_run.go`、`controller/upstream_monitor.go`、前端 `features/upstream-monitor`；7 类任务 + 报告 | 直接复用 |
| 13 | Uter 用户扣费 | IMPLEMENTED | `relay/relay_task.go`：`ChannelPricingVersion` + `TieredBillingSnapshot` 绑定当时价格；资金链路有并发基线 | 复用；真实扣费待验 |
| 14 | 上游账单获取 | PARTIALLY_IMPLEMENTED | `model/upstream_billing_invoice.go` 数据模型存在；`ReconcileChannelUpstreamBilling` 将 `UpstreamInvoice` 硬编码为 `BLOCKED`（无授权账单导出） | 复用模型；账单源 BLOCKED |
| 15 | 账单对账 | PARTIALLY_IMPLEMENTED | `service/upstream_reconciliation.go`：规则执行 + 内部快照对账；正式账单对账明确标 BLOCKED | 复用；正式账单 BLOCKED |
| 16 | 成本/收入/毛利 | IMPLEMENTED_UNVERIFIED | `service/upstream_monitor_cost.go`、`upstream_monitor_dimensions.go`；需真实用量数据验证 | 复用；真实数据待验 |
| 17 | 异常告警 | IMPLEMENTED | `service/upstream_monitor.go` + 报告详情前端；下线/价格变化/负毛利等告警类型 | 直接复用 |
| 18 | 逐模型发布前验证 | IMPLEMENTED | `service/uterroute_catalog_membership.go`（confirmed/delisted/needs_review，失败不误判下线）、`controller/channel_draft_catalog_gate.go`（价格版本目录绑定） | 直接复用 |
| 19 | 渠道身份与 New API 隔离 | INCORRECT → 已修复 | 前端常量命名冲突（本轮修复）；后端 `IsNewAPICompatibleChannelType`(60) / `IsCustomPricingChannelType`(64,65) / `IsUterOwnedPricingChannel` 三谓词分离且通用同步 4 处门禁正确 | 已修复 |

---

## 4. 第四阶段（本次优先项）：渠道身份隔离 — 审计与修复

### 4.1 结论

后端隔离**功能正确**，前端存在**命名语义缺陷**（已修复）。

### 4.2 后端证据（无需修改）

- `constant/channel.go`：`IsNewAPICompatibleChannelType` 仅 type 60；`IsUterRelayProtocolChannelType` = {60,64,65}；`IsCustomPricingChannelType` = {64,65}。三者独立。
- `service/generic_upstream_pricing.go`：
  - L744-747：`IsCustomPricingChannel && !IsUterOwnedPricingChannel` → 拒绝通用同步；
  - L754-772：Uter-API 走专用 `RefreshUterAPIChannelPricing`；
  - L788-829：Uter Route/Uter.ai 走 `FetchUterRouteUpstream` 专用解析器；
  - L1033：定时任务跳过 type 17 与所有 Uter-owned 渠道。
- `service/upstream_host.go`：`IsUterRouteEndpoint`（完整 origin 匹配）、`IsUterAPIHost`、`IsBailianHost`、`IsUterOwnedPricingChannel`、`IsCustomPricingChannel` 五个谓词按主机/类型精确识别。
- CH07/CH08/CH09/CH10（普通 OpenAI 兼容渠道不默认走 `/api/pricing`、New API 真实渠道正确、XXAPI/Apiko 历史归属）由上述谓词与既有测试 `generic_upstream_pricing_test.go`、`channel_pricing_robustness_test.go` 覆盖。

### 4.3 前端缺陷与修复（已入库）

- 缺陷：`NEW_API_COMPATIBLE_CHANNEL_TYPES` = {60,64,65}，与后端 `IsNewAPICompatibleChannelType`（仅 60）语义冲突。三处调用点功能上正确（任务插件扩展），但命名会诱导把 Uter-API/Uter Route 当作 New API 渠道接入目录/价格接口。
- 修复：`UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES` 成为权威名；旧名降为 `@deprecated` 别名；三处调用点改用语义名；新增 3 用例守卫。
- Apiko/XXAPI：无独立渠道类型，XXAPI 仅作 Uter-API 历史 host/汇率兼容（`applyUterAPICreditExchangeRate` 注释明确 xxapi.ai），符合"仅保留兼容逻辑"要求。

### 4.4 验证

| 命令 | 退出码 |
|---|---|
| 守卫测试（修复前） | 1（红，常量不存在） |
| 守卫测试（修复后） | 0（3/3 PASS） |
| `bun run typecheck` | 0 |
| `bun run lint:design:strict` | 0 |
| 前端相关 39 文件 | 0（364/364 PASS） |
| `git diff --check` | 0 |

> `bun run lint` EXIT=1，唯一 error 在 `scripts/uds8-visual-matrix-report.mjs:177`（CommonJS `require`），属并发会话未跟踪文件，与本轮 5 个改动文件无关（已逐个核实无 lint 命中）。

---

## 5. 价格链路要点

- **官方价优先级**：厂商官网 > Models.dev > LiteLLM > 渠道证据 > 推算（ESTIMATED）；`mergeOfficialReferences` 整行 first-wins，不跨来源拼维度（守卫 `vendor_official_pricing_dimension_test.go`）。详情页 Profiles 覆盖 Anthropic/OpenAI/Gemini，Markdown 优先、HTML 回退。
- **Uter-API 汇率**：`applyUterAPICreditExchangeRate` 用 `1/USDExchangeRate`，无效汇率 fail-closed；每次对新生成记录换算，重复同步不叠加。历史汇率不被覆盖（快照留痕）。
- **百炼**：阿里系官方价=渠道价证据但字段分离；第三方价只进渠道价，官方价独立获取（已由前序百炼审计报告确认）。
- **Uter Route**：专用 `/api/pricing`（pricing catalog）目录，禁裸 `/v1/models`；quota/比例价需明确基准，基准未知标 UNVERIFIED。
- **数据标准**：`model/channel_model_pricing.go`（价格/快照/生命周期）、`model/billing_price_snapshot.go`；渠道隔离、版本可回溯。

---

## 6. 监测与对账边界

- **三级结论严格区分**：`service/upstream_reconciliation.go` 将 `UpstreamInvoice = "BLOCKED"`，原因"no authorized upstream billing export is configured"；`UTER_INTERNAL_RECONCILED` 与 `OFFICIAL_INVOICE_RECONCILED` 不混同。
- **目录失败不误判下线**：`VerifyUterRouteCatalogMembership` 对 snapshot 为空/过期/不完整分别返回 needs_review，只有明确 `ExcludedModels` 才判 delisted，符合"一次失败不下线"。
- **监测范围**：仅针对渠道当前销售模型（`channel.GetModels()` / `ListChannelModelPricing`），非上游全目录。

---

## 7. 测试矩阵执行结果（摘要）

| 组 | 覆盖 | 结果 |
|---|---|---|
| A 目录策略（C01-C16） | 手动选择边界 6 用例、自动跟随 mirror 2 用例、生命周期 4 用例 | PASS（12 用例实测） |
| B 渠道隔离（CH01-CH10） | 后端谓词单测 + 前端身份隔离守卫 | PASS（代码级）；真实调用 BLOCKED |
| C 官方价（P01-P12） | 来源优先级/整行 first-wins/详情页解析既有测试 | PASS（既有守卫） |
| D 百炼（B01-B10） | 前序百炼审计 9 缺陷守卫 | PASS（既有守卫） |
| E 自动售价（A01-A18） | 批量规则优先级、手工价保护、快照隔离既有测试 | PASS（既有守卫） |
| F 真实调用计费（R01-R16） | 代码链路存在 | UNVERIFIED（无授权凭据） |
| G 账单对账（RE01-RE12） | 规则执行 + 内部快照 | PARTIAL；正式账单 BLOCKED |
| H 安全并发异常（X01-X10） | 幂等锁、fail-closed、版本状态机既有测试 | PASS（既有守卫） |

完整逐项矩阵见 `docs/audits/UTER-ROUTE-FINAL-130-TEST-REPORT.md`。

---

## 8. 十问明确回答

1. **创建/编辑渠道是否实现两种目录策略？** 是。自动跟随（mirror）与手动选择均已实现且有测试守卫。
2. **自动跟随是否自动纳入新增模型？** 是，但新增模型先进 review/验证流程，不绕过用户边界直接销售（`TestMirrorUpstreamModelListModeAppliesDetectedChanges`、`TestUserInitiatedApplyStillExpandsSelection`）。
3. **手动选择是否严格限制价格更新范围？** 是。`TestBailianDiscoveryRespectsManualModelSelection`、`TestUpstreamAutoSyncRespectsManualModelSelection` PASS。
4. **已选模型确认下线后是否停销并保留历史？** 是。生命周期快照禁用缺失模型、保留手工价、历史价格不删（`channel_lifecycle_test.go`）；一次失败不误判下线（`VerifyUterRouteCatalogMembership`）。
5. **监测能否选择单个渠道？** 是（前端 `features/upstream-monitor` 渠道选择 + `controller/upstream_monitor.go`）。
6. **监测能否选择单个模型？** 是（当前销售模型列表，逐模型检测）。
7. **监测能否检测该渠道全部当前销售模型？** 是（一键全量基于 `channel.GetModels()`，非上游全目录）。
8. **是否真正验证了模型接口和实际扣费？** 否。代码链路已审计确认存在，但无授权凭据，未发起真实上游调用，标记 UNVERIFIED。
9. **是否真正获取并对账供应商正式账单？** 否。`UpstreamInvoice = BLOCKED`（无授权账单导出）；内部对账不冒充正式账单对账。
10. **距完整生产可用还缺什么？** ①授权只读凭据做真实上游逐模型目录/价格/可调用验证；②隔离测试账户做真实请求→Uter 扣费→流水一致性验证；③供应商正式账单/用量导出做三级对账；④E2E/Playwright 与 SSRF 网络级攻击验证（受控环境）。

---

## 9. 最终逐项验收状态

| 验收域 | 状态 |
|---|---|
| A 创建/编辑渠道（两种策略、手工价保护、逐模型验证） | PARTIALLY_VERIFIED（代码 PASS，真实调用 UNVERIFIED） |
| B 监测（范围、7 类任务、报告） | PARTIALLY_VERIFIED（功能 PASS，真实数据 UNVERIFIED） |
| C 统一数据标准（身份/价格字段/快照/历史不可改） | PASS（代码级守卫） |
| D 渠道身份隔离（本次优先项） | PASS（后端功能 + 前端修复 + 红绿守卫） |
| 真实上游接口调用 | UNVERIFIED |
| 真实扣费验证 | UNVERIFIED |
| 内部账单对账 | PARTIALLY_VERIFIED |
| 供应商正式账单对账 | BLOCKED |
| 成本/收入/毛利（真实数据） | UNVERIFIED |
| **整体** | **PARTIALLY_VERIFIED** — 不具完整生产上线条件 |

本轮严格区分：代码测试通过 ≠ 真实调用通过；真实调用通过 ≠ 扣费准确；内部对账通过 ≠ 正式账单对账通过。未将任何 BLOCKED/UNVERIFIED 包装为 PASS。
