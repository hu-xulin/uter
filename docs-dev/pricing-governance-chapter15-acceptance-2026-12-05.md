# 第 15 章验收报告：P0 定价自动更新引擎、变更检测、审批门禁与故障恢复

- 执行日期：2026-12-05
- 基线分支/HEAD：`main` / `9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 工作区：会话开始时已有大量第 1/3/4/5/7 章及其他并发会话的未提交改动，全部保留；未 reset、未 `git add -A`、未覆盖他人文件
- Phase 0 只读审计：`docs-dev/pricing-governance-chapter15-auto-update-audit-2026-12-05.md`
- 最终状态：**PARTIALLY_VERIFIED / PARTIALLY_BUILT**
  - 代码层 Phase 0–6 全部落地并有定向测试；续作补完四条同步路径的 run 追踪、缓存失效定时重试、运行详情 API/UI 与快照门禁根因修复；
  - 最终重跑：后端 `service/controller/model/router` 全量 `go test` 全部退出码 0，`go build ./...` 退出码 0，渠道前端 93 文件/932 用例退出码 0；定价前端仍有 1 项历史基线失败（`image-tier-badge`，非本章改动），保留失败证据；
  - 真实运行时验证（多级门禁端到端、审批人身份、跨实例缓存最终一致）未完成 → 不得宣称 FULLY_VERIFIED。

---

## 1. [AUTO-UPDATE-ACCEPTANCE] 逐项结论

```text
SOURCE_MAPPING:                  PASS      （Phase 0 报告，逐项真实路径/函数/调用链）
STATE_MACHINE:                   PASS      （14 态 + 显式迁移表 + CAS + 终态保护；定向测试全绿）
CONFIG_SNAPSHOT:                 PASS      （8 维版本 ConfigHash + 漂移阻断 INVALIDATED；
                                             根因修复：门禁回读渠道必须带 Key，否则误报 channel_account 漂移）
MODEL_SELECTION:                 PASS      （FOLLOW_ALL/MANUAL 纯函数 + 10 场景矩阵）
DIMENSION_CHANGE_DETECTION:      PASS      （19 类变化 + Money/Decimal + 逐维配对）
OFFICIAL_PRICE_EVIDENCE_GATE:    PARTIAL   （复用既有第 1/3 章证据门，本章未新增独立验证）
CHANNEL_ACCOUNT_PRICE_GATE:      PARTIAL   （快照含账号摘要 + 门禁 BLOCK_CHANNEL_ACCOUNT，
                                             但采购合同真实性仍依赖既有 §11 契约）
EXCHANGE_RATE_GATE:              PARTIAL   （快照含 FX 版本，门禁 BLOCK_EXCHANGE_RATE_MISSING；
                                             未新增汇率新鲜度重验）
PRICING_RULE_ENGINE:             PASS      （复用唯一 ApplyChannelBatchPricingWithOptions，未建第二套）
SAFE_UPDATE_POLICY:              PASS      （三策略分离 + 版本化 option + 保守默认 + 16 场景矩阵）
APPROVAL_GATE:                   PARTIAL   （NEEDS_REVIEW 硬阻断已接入门禁；完整审批 UI 由并发会话
                                             pricing_release_approval.go 推进，本章未重复实现）
ATOMIC_PUBLISH:                  PARTIAL   （复用既有事务 + 双重 CAS；新增发布后回读验证；
                                             真实多实例并发发布未做 E2E）
CACHE_INVALIDATION:              PARTIAL   （INVALIDATION_PENDING 已由 master 定时单飞重试并补回归；
                                             多实例最终一致真实 E2E 仍未授权）
RETRY_AND_RECOVERY:              PASS      （6 类错误分类 + 有限重试 + 死信字段；定向测试全绿）
AUDIT_LOG:                       PARTIAL   （四条同步路径均记录触发者/原因/阶段/错误/重试/恢复；
                                             价格行/release 尚未逐行写 run_id）
ADMIN_UI:                        PARTIAL   （总览 + 运行详情 API/UI：差异、官方/采购证据、B2B/B2C 计算、
                                             影响模型、审批风险均已展示；真实审批人操作 E2E 未做）
DATABASE_MIGRATION:              PASS      （PriceUpdateRun 挂入 model/main.go AutoMigrate）
UNIT_TESTS:                      PASS      （本章新增/续作测试文件定向全绿）
INTEGRATION_TESTS:               PASS      （四条路径 run 追踪 + UterAPI 真实同步 run 落库 PASS；
                                             service/controller/model/router 全量 go test 退出码 0）
E2E_TESTS:                       BLOCKED   （真实审批人操作、多实例缓存、真实账单仍需环境授权）
BUILD:                           PASS      （go build ./... 退出码 0；
                                             go build ./model ./service ./controller ./router 退出码 0；
                                             npm run typecheck 退出码 0）
OVERALL:                         PARTIALLY_VERIFIED
```

---

## 2. 实际修改文件（本章新增，全部为未跟踪新文件）

### 业务代码
| 文件 | 内容 |
|---|---|
| `model/price_update_run.go` | 14 态状态机 + CanTransition + 配置快照 ConfigHash + 漂移检测 + run 表 + CAS 迁移 + 死信字段 + 活跃 run 查询 |
| `model/price_change.go` | 19 类 PriceChange + 逐维配对差异检测 + Decimal 变化率 + 模型身份变化 |
| `service/price_update_run.go` | 从真源收集配置快照（模型/账号摘要/规则指纹/汇率版本/维度）+ 发布前漂移门禁 |
| `service/model_selection_scope.go` | FOLLOW_ALL/MANUAL 纯函数（复用 normalizeChannelModelListMode 真源） |
| `service/safe_update_policy.go` | 三策略 + 版本化 option 配置 + SAFE 综合门禁 + 10 类阻断码 |
| `service/pricing_publish_verification.go` | 发布后回读 ACTIVE 版本/release/价格行并比对候选指纹 |
| `service/price_update_recovery.go` | 6 类错误分类 + 有限重试退避 + 死信记录 + 缓存失效重试函数 |
| `service/price_update_overview.go` | 总览统计 + 渠道 run 列表 |

### 接入点（在既有文件中追加，均标注 §15 注释）
| 文件 | 改动 |
|---|---|
| `model/main.go` | AutoMigrate 增加 `&PriceUpdateRun{}` |
| `service/automatic_pricing_release.go` | 两个自动发布入口增加 `GuardActiveRunBeforeAutomaticPublish` 发布前门禁 |
| `service/generic_upstream_pricing.go` | generic 同步每渠道创建 run、推进阶段、失败/审批/完成状态 |
| `service/uterroute_pricing_version.go` | 事务提交后增加 `VerifyPublishedPricingVersion` 回读验证 |
| `controller/channel_model_pricing.go` | `GetPriceUpdateOverview` / `ListPriceUpdateRuns` 接口 |
| `router/channel-router.go` | 两条只读路由（经 handlePermissionRoute 自动声明 access_token 白名单） |
| `web/src/features/channels/api.ts` | 总览/run 类型与 API 函数 |
| `web/src/features/channels/components/price-update-overview.tsx` | 总览组件（北京时间展示） |
| `web/src/features/channels/components/channel-pricing-panel.tsx` | 挂载总览组件 |
| `web/src/i18n/locales/{en,zh,zh-TW,fr,ru,ja,vi}.json` | 10 个新键（非英文语言给对应译文） |

### 测试代码（新增）
- `model/price_update_run_test.go`、`model/price_change_test.go`
- `service/price_update_run_test.go`、`model_selection_scope_test.go`、`safe_update_policy_test.go`、
  `pricing_publish_verification_test.go`、`price_update_recovery_test.go`、`price_update_overview_test.go`

### 续作新增/修改（同日续作）
- `service/price_update_run.go`：新增 `BeginPriceUpdateRun` / `MarkPriceUpdatePublished` /
  `CompletePriceUpdateRun` / `MarkPriceUpdateRunFailure` / `MarkPriceUpdateRunAwaitingApproval`；
  修复发布门禁 `GetChannelById(..., false)` 漏读 Key 导致的 channel_account 假漂移。
- `service/price_update_recovery.go` + `main.go`：新增 `StartPriceUpdateCacheInvalidationRetry`
  master 定时单飞重试，配置由 `PriceUpdateCacheRetry` option 控制。
- `service/generic_upstream_pricing.go`、`service/uterapi_upstream_task.go`、
  `service/bailian_upstream_task.go`、`service/uterroute_upstream_task.go`：四条路径统一 run 追踪。
- `service/price_update_run_detail.go`：运行详情服务，拼装真实 run/快照/差异/证据/计算/影响模型/风险。
- `controller/channel_model_pricing.go` + `router/channel-router.go`：
  `GET /api/channel/price_update/runs/:run_id` 只读详情接口。
- `web/src/features/channels/api.ts`、`price-update-run-detail.tsx`、
  `channel-pricing-panel.tsx`、`price-update-overview.tsx`：详情 UI 挂入渠道面板，并修复
  `status_counts` 缺失时总览组件崩溃。
- `web/src/i18n/locales/{en,zh,zh-TW,fr,ru,ja,vi}.json`：新增运行详情文案。
- 新增测试：`service/price_update_run_paths_test.go`、`service/price_update_run_detail_test.go`、
  `web/src/features/channels/components/__tests__/price-update-run-detail.test.tsx`。

---

## 3. 关键调用链

```text
调度: main.go → GenericUpstreamSyncTask → runGenericUpstreamSync
  → StartPriceUpdateRun（冻结 8 维配置快照，ConfigHash）
  → AdvancePriceUpdateRun ×4（RUNNING→FETCHED→VALIDATED→CHANGE_DETECTED）
  → SyncGenericChannelPricing
      → CommitAutomaticPricingVersionWithOptions
          → GuardActiveRunBeforeAutomaticPublish
              → LatestActivePriceUpdateRun → GuardRunSnapshotBeforePublish
                  → SnapshotDrift(frozen, current) → 漂移则 INVALIDATED + CONFIG_SNAPSHOT_CHANGED + 阻断
          → ActivatePricingVersion（既有短事务 + 双重 CAS + PricingRelease 账本）
          → VerifyPublishedPricingVersion（回读 ACTIVE 版本/release/价格行比对）
          → InvalidatePublishedPricing（CacheStatus=INVALIDATED / INVALIDATION_PENDING）
  → 审批分支 → AWAITING_APPROVAL；成功 → COMPLETED；失败 → FAILED（死信字段）

差异检测: Detect(modelID, runID, oldPoints, newPoints)
  → ChannelPricingDimensionsKey 精确配对 → 语义配对（维度名）
  → comparePoint 输出 19 类变化 + Decimal 变化率
  → EvaluateSafePublish(policy, changes, context) → SAFE_ALLOW / SAFE_BLOCK:<codes>

管理 UI: GET /api/channel/price_update/overview → GetPriceUpdateOverview
  → PriceUpdateOverviewPanel（React Query，北京时间）
  → GET /api/channel/price_update/runs/:run_id → GetPriceUpdateRunDetail
      → run + DecodeSnapshot + GetChannelPricingSyncSummary + ListChannelModelPricing
      → 差异 / 官方价证据 / 采购价证据 / B2B-B2C 计算 / 影响模型 / 审批风险

四条同步路径: generic / UterAPI / Bailian / UterRoute
  → BeginPriceUpdateRun（冻结快照 + CHANGE_DETECTED）
  → MarkPriceUpdatePublished（唯一原子发布入口成功后）
  → CompletePriceUpdateRun 或 MarkPriceUpdateRunFailure（阶段/死信字段）
```

---

## 4. 测试证据

### 本章定向测试（全绿）
```bash
go test ./model -run 'TestPriceUpdate|TestDetectPriceChanges|TestDetectModelIdentity|TestPriceChangeType|TestDecimalRatio' -count=1   # ok
go test ./service -run 'TestPriceUpdateSnapshotCollects|TestGuardActiveRun|TestAdvancePriceUpdateRunSequence|TestManualSelection|TestModelSelectionMatrix|TestSafeUpdatePolicy|TestEvaluateSafePublish|TestVerifyPublishedPricingVersion|TestClassifyPriceUpdateError|TestShouldRetry|TestRetryDelay|TestRecordPriceUpdateFailure|TestPriceUpdateOverview|TestListPriceUpdateRuns' -count=1   # ok

# 续作定向测试
go test ./service -run 'TestPriceUpdateCacheRetryConfigMatrix|TestRunPriceUpdateCacheRetryOnceKeepsFailureAndRecovers|TestBeginAndFinishPriceUpdateRunTracking|TestMarkPriceUpdateRunFailureTracksStage|TestMarkPriceUpdateRunAwaitingApproval|TestAllAutomaticPricingPathsTrackRuns|TestUterAPISyncTracksRealRun|TestGetPriceUpdateRunDetail|TestGuardRunSnapshotBeforePublishLoadsChannelKey' -count=1   # ok
cd web && npx vitest run src/features/channels/components/__tests__/price-update-run-detail.test.tsx src/features/channels/components/__tests__/channel-pricing-panel.test.tsx   # 2 files / 21 tests PASS
npm run --prefix web typecheck   # 退出码 0
go build ./model ./service ./controller ./router   # 退出码 0
```

### 全量回归

#### 最终重跑（当前工作树，退出码均为 0）
```bash
go test ./service ./controller -count=1
# ok  github.com/uter-ai/uter/service     37.138s
# ok  github.com/uter-ai/uter/controller  87.186s

go test ./model ./router -count=1
# ok  github.com/uter-ai/uter/model       15.383s
# ok  github.com/uter-ai/uter/router       3.510s

go build ./model ./service ./controller ./router  # 退出码 0
go build ./...                                  # 退出码 0（当前 web/dist 存在）
npm run --prefix /Users/lincolnhu/uter/web typecheck  # 退出码 0
cd web && npx vitest run src/features/channels
# Test Files 93 passed (93)；Tests 932 passed (932)；Duration 250.58s
git diff --check   # 退出码 0
```

#### 历史失败证据（保留，不覆盖、不删除）
```bash
go test ./model/ ./service/ ./controller/ ./router/ -count=1
# 早期一次运行：model/router ok；service 11 项 billing_expr / 发布契约失败；
# controller 4 项 UterAPI 渠道创建/编辑失败。
# 因果验证：临时禁用本章 GuardActiveRunBeforeAutomaticPublish 与 VerifyPublishedPricingVersion 后，
#           上述失败仍然存在 → 非本章引入；已恢复本章代码。
# 最终重跑中上述 service/controller 失败未复现，四包全绿。
go build ./...
# 早期一次运行因并发会话移走 web/dist 报 pattern web/dist: no matching files found；
# 当前 web/dist 已存在，重跑退出码 0。
```

#### 定价前端基线失败（当前重跑仍存在）
```bash
cd web && npx vitest run src/features/pricing
# 退出码 1
# Test Files 1 failed | 54 passed (55)
# Tests     1 failed | 639 passed (640)
# FAIL src/features/pricing/__tests__/image-tier-badge.test.ts >
#      per-image dynamic pricing badge > does not render an absurd markup from nominal model_ratio
# 相关文件 mtime 均早于本章会话开始；非本章改动，未删测试、未放宽断言。
```

---

## 5. 未解决项与阻断

1. **定价前端基线失败（非本章引入）**：`image-tier-badge.test.ts` 1 项角标测试在当前重跑中仍 FAIL；早期 service 11 项 `billing_expr`/发布契约与 controller 4 项 UterAPI 创建/编辑失败已做因果验证（禁用本章代码复跑仍失败），最终重跑未复现，历史失败证据保留。不删测试、不放宽断言，如实标注。
2. **真实运行时验证 BLOCKED**：审批人身份操作、多实例缓存最终一致、真实账单对账需 Root 凭据与渠道密钥，按红线不得读取/创建，不宣称。
3. **缓存失效多实例 E2E 未做**：master 定时单飞重试已挂接并有失败保留/恢复/幂等测试；跨实例最终一致仍需授权环境。
4. **审批人真实操作未做**：总览、差异详情、官方/采购证据、B2B/B2C 计算、影响模型与风险已展示；真实审批身份与数据库写入 E2E BLOCKED。
5. **跨模块 run_id 串联**：四条同步路径均已创建/推进 run；价格行与 PricingRelease 尚未逐行写 run_id，只能按任务/时间窗关联。
6. **配置漂移的 ModelScopeVersion 语义**：`CollectPriceUpdateSnapshot` 使用“已选模型集合”而非上游模型目录版本，FOLLOW_ALL 模式下上游目录变化到下个同步周期才反映。

---

## 6. 交付状态判定

Phase 0–6 及续作的业务代码与定向测试均已完成，Source Mapping / State Machine / Config Snapshot / Model Selection / Dimension Change Detection / Safe Policy / Retry-Recovery 达到 PASS；四条同步路径已统一 run 追踪，缓存失效已挂定时重试，运行详情 API/UI 已展示逐维差异、证据与计算过程，并修复了快照门禁漏读渠道 Key 的根因。最终重跑中后端四包全量 `go test`、`go build ./...`、前端 typecheck 与渠道前端 93 文件/932 用例均退出码 0；定价前端仍保留 1 项历史基线失败证据，未删测试、未放宽断言。但 CACHE_INVALIDATION 的多实例 E2E、ADMIN_UI 的真实审批人操作、ATOMIC_PUBLISH 的真实并发发布与真实账单验证仍未完成。按“任何一环没有验证，都不能宣称自动更新已经完整实现”的最终原则，本报告结论为 **PARTIALLY_VERIFIED**，不宣称 FULLY_VERIFIED 或 FULLY_OPERATIONAL。
