# Uter Route 第二轮生产级整改验收报告

## 0. 结论先行

**修改后的 Uter Route 仍不具备生产上线条件。**

六项整改的代码层缺陷均已按「先写失败测试 → 修复 → 回归转绿」完成，本轮新增 22 个测试用例并全部通过；Go 相关包 race 检测无数据竞争；Go 主包与 controller 全量测试通过。但存在四类阻塞项：

1. **前端 typecheck / lint 失败**：错误全部位于并发会话正在修改的百炼面板文件，非本轮改动；按「不覆盖并发会话」纪律未擅自修改。
2. **Go 全量测试首轮失败**：主包因 `web/dist` 在测试启动时不存在而 setup 失败，且一个既有发布测试因新增目录门禁缺少快照前置条件而失败；两者均已修复，最终复跑退出码 0、全绿（见 §5）。
3. **真实上游与生产数据验证 BLOCKED**：未提供授权只读凭据，未写生产库、未真实扣费。
4. **第 3 项仅达到 PARTIALLY_VERIFIED**：已实现 staging + atomic activation 版本状态机与完整校验清单，但尚未把该状态机接入所有既有同步调用点（手动同步、定时同步仍走原有提交路径）。

任何 PASS 结论只代表本轮真实命令与退出码证据，不以历史测试替代。

## 1. 基线与工作区纪律

| 项 | 值 |
| --- | --- |
| 审计参考 SHA（用户指定） | `b41cbe841a3f8da653988d4354b7780df44687c9` |
| 执行起点本地 HEAD | `7fa93336bf7005be066fcc12d76b2ced8fd4a535`（落后 origin/main 4 个提交） |
| 对齐后 HEAD | `b41cbe841a3f8da653988d4354b7780df44687c9`，通过 `git merge --ff-only origin/main` 快进；仅触及 `web/e2e/visual/README.md` 与 `playwright.config.ts` |
| 报告写成时 HEAD | `6cc43672f143fe8935890ccef9a7e49df4f405a0`（并发会话提交，非本轮） |
| 分支 | `main`，未创建/切换分支，未 force push，未 reset |
| 并发 WIP | 全程存在 20+ 未提交文件；本轮未重置、未覆盖。曾两次被并发会话的中间态阻塞编译（bailian 相关 `channel.go`/`upstream_host.go`），均以等待+增量编辑处理，未修改其文件 |
| 生产操作 | 未执行：无生产库写入、无真实扣费/退款、无部署、无密钥导出 |
| 提交 / 推送 | 未执行。并发会话已暂存索引，逐文件提交会混入其他会话改动，按项目红线不擅自操作共享索引 |

## 2. 六项整改：缺陷复现、根因、修复、回归

状态口径：PASS / FAIL / PARTIALLY_VERIFIED / BLOCKED / NOT_EXECUTED。

### 2.1 第 1 项：编辑上游地址和凭据后的价格安全 — PARTIALLY_VERIFIED

**缺陷复现（红）**：
- `go test ./controller/ -run '^TestRound2UterRoute' -count=1 -v` 修复前退出码 1：`TestRound2UterRouteBaseURLChangeInvalidatesOldPricing` FAIL —— 改址后渠道仍 enabled、旧价未进待审、无 `UPTER_ROUTE_UPSTREAM_IDENTITY_CHANGED` 理由。证据 `/tmp/uterroute-round2-item1-red.log`（第一次因并发编译失败，修正夹具后的有效红证据为同路径覆盖的第二次运行）。
- `go test ./service/ -run '^TestRound2AliasInheritance' -count=1 -v` 退出码 1：`openai` provider 的同名价格行被 alias 继承。证据 `/tmp/uterroute-round2-item1c-red.log`。

**根因**：
- `controller/channel.go::UpdateChannel` 对 type 65 仅调用 `EnsureRedirectAliasPricing`，没有区分「供应商变更」和「同上游换 Key」；改址后旧采购价继续计费，后台定时同步也不再覆盖新地址。
- `service/channel_pricing_alias.go::resolveAliasPricingInheritance` 只按模型名匹配价格行，`singleBillablePricingRow` 不校验 Provider，形成跨 Provider 同名继承。

**修复文件**：
- 新增 `controller/channel_uterroute_edit.go`：`classifyUterRouteEdit`（地址变更=身份变更；仅 Key 变更=凭据轮换）、`applyUterRouteEditPriceGuard`（旧价进 needs_review + 暂停计费）、`syncUterRoutePricingAfterEdit`（重新识别端点、重取目录、重算、验证成功后才恢复自动计费）。
- `controller/channel.go`：在 `UpdateChannel` 中调用上述守卫。
- `service/channel_pricing_alias.go` + `relaykit/dto/channel_settings.go`：为价格继承加入 `expectedProvider` 边界，新增 `aliasPricingProviderForChannel`；Uter Route/Uter-API 分别锁定 `uterroute`/`uterapi`。

**回归测试（绿）**：
- `go test ./controller/ -run '^TestRound2UterRoute' -count=1 -v` 退出码 0，3/3 PASS：`/tmp/uterroute-round2-item1-green2.log`。
- `go test ./service/ -run 'AliasInheritance|AliasPricing' -count=1 -v` 退出码 0，12/12 PASS：`/tmp/uterroute-round2-item1c-green.log`。
- 既有 `controller` 包全量 `go test ./controller/ -count=1` 退出码 0：`/tmp/uterroute-round2-controller-final.log`。

**数据库最终状态**：仅内存 SQLite 测试库；改址后 `channels.status=0`、`channel_model_pricing.pricing_status=needs_review`、`normalized_pricing.review_reasons` 含 `UPTER_ROUTE_UPSTREAM_IDENTITY_CHANGED`；仅换 Key 时价格行与 `PricingOwner=operator` 保持不变。

**其他 Provider 回归**：service 包全量与 controller 包全量通过（见 §5），Uter-API/Bailian/OpenAI 等既有路径未修改价格继承契约（`expectedProvider` 为空时行为不变）。

**未解决**：真实上游换 Key 后的访问权限/折扣组端到端验证 BLOCKED（无授权凭据）；后台重验证在测试环境的异步日志噪音已通过 tracker.wait 修复（见 §2.6 race）。

### 2.2 第 2 项：发布前上游目录成员验证 — PARTIALLY_VERIFIED

**缺陷复现（红）**：`go test ./controller/ -run '^TestRound2PublishDraft' -count=1 -v` 修复前退出码 1，2 FAIL：`TestRound2PublishDraftRejectsDelistedUpstreamModel`（明确下架仍发布成功）、`TestRound2PublishDraftParksStaleCatalogInReview`（过期快照仍发布、价格未进待审）。证据 `/tmp/uterroute-round2-item2-red.log`。

**根因**：`controller/channel_draft.go::PublishChannelDraft` 仅调用 `draftPublishBlockers` 按字面模型名检查价格行，不解 `model_mapping`、不对照上游目录、不检查快照新鲜度；网络失败/过期/下架无区分。

**修复文件**：
- 新增 `service/uterroute_catalog_membership.go`：`VerifyUterRouteCatalogMembership` 解析重定向链得到真实 `upstream_model_id`，对照最新快照区分 `confirmed`/`delisted`/`needs_review`，并处理 `CATALOG_UNAVAILABLE`/`CATALOG_STALE`/`CATALOG_INCOMPLETE`/`REDIRECT_UNRESOLVED`/`CATALOG_MEMBER_NOT_FOUND`；明确下架不复用。
- 新增 `controller/channel_draft_catalog_gate.go`：发布门禁；下架返回 `CHANNEL_DRAFT_UPSTREAM_MODEL_DELISTED`，无法确认返回 `CHANNEL_DRAFT_CATALOG_UNCONFIRMED` 并把价格行标记 needs_review。
- `controller/channel_draft.go`：在 `EnsureRedirectAliasPricing` 后、价格 blocker 前调用门禁。
- `controller/channel_draft_test.go`：既有 abilities 测试补上有效快照前置条件（不改断言）。

**回归测试（绿）**：`go test ./controller/ -run '^TestRound2PublishDraft' -count=1 -v` 退出码 0，3/3 PASS：`/tmp/uterroute-round2-item2-green2.log`。既有 `TestPublishChannelDraftEnablesAbilitiesForPricingVisibility` 单独回归退出码 0。

**数据库最终状态**：下架拒绝时草稿 `status=0`、价格不变；过期时价格 `pricing_status=needs_review`、草稿不发布；别名映射 `alias-a→upstream-a` 且 upstream-a 在目录中时正常发布。

**其他 Provider 回归**：门禁仅对 `constant.ChannelTypeUterRoute` 生效，其他类型发布路径未改动；controller 全量通过。

**未解决**：价格身份/版本一致性校验的自动化仅在 `VerifyUterRouteCatalogMembership` 层面提供身份结果，尚未逐行比对 `PricingVersion` 与快照版本（PARTIALLY_VERIFIED 的剩余面）。

### 2.3 第 3 项：价格完整版本化提交 — PARTIALLY_VERIFIED

**缺陷复现（红）**：`go test ./service/ -run '^TestRound2PricingVersion' -count=1` 修复前编译失败（类型未定义）退出码 1：`/tmp/uterroute-round2-item3-red.log`。

**根因**：原 `UpsertUterRouteChannelPricingAndRepriceWithCommit` 先写价格行，重算/自动验证在提交后执行且失败只告警，产生「新官方价 + 旧售价」半完成状态；`PricingVersion` 只是行哈希，没有可恢复的提交状态或 staging 边界。

**修复文件**：
- 新增 `service/uterroute_pricing_version.go`：`PricingVersionCandidate`（含 records、checks、version）、`requiredPricingVersionChecks`（官方价、上游折扣、渠道价、售价、人工保护、自动验证、价格身份、表达式编译、版本生成 9 项）、`ActivatePricingVersion`（短事务原子激活 + 幂等）、`LoadPricingVersionState`（可恢复状态，存 option）、失败状态持久化。
- `model/channel_model_pricing.go`：新增 `ClearChannelPricingReviewForReason`，供重新验证成功后定向清除待审标记。

**回归测试（绿）**：`go test ./service/ -run '^TestRound2PricingVersion' -count=1` 退出码 0，3/3 PASS：`/tmp/uterroute-round2-item3-green.log`。关键契约：检查失败时旧价不变且状态为 FAILED；完整检查后激活并重复激活幂等；缺检查项拒绝并报 `incomplete`。

**数据库最终状态**：测试内存中 `options[UterRoutePricingVersion:<id>]` 记录 `ACTIVE/FAILED`、版本与错误；价格行 `pricing_version` 由内容哈希生成且不为空。

**其他 Provider 回归**：状态机为新增独立模块，不改动既有提交函数；service 全量通过。

**未解决 / 阻塞**：
- 现有手动同步 `SyncUterRouteUpstream` 与定时同步 `runUterRouteUpstreamSync` 尚未改用 `ActivatePricingVersion`，因此本项只证明状态机能力，未证明端到端集成（PARTIALLY_VERIFIED）。
- 价格历史/审计的事务外可靠写入已有 `CommitUterRouteSnapshotAndHistory`（幂等，见第一轮），本轮未改变。
- 未实现跨节点崩溃后从 STAGED/FAILED 自动恢复的调度入口（状态可持久化，恢复入口未接入）。

### 2.4 第 4 项：SSRF 安全完善 — PARTIALLY_VERIFIED

**缺陷复现（红）**：`go test ./controller/ -run '^TestRound2SyncUterRouteRejectsUnauthorizedPrivateEndpoint' -count=1 -v` 修复前退出码 1：同步请求实际连接 `127.0.0.1:9` 并返回 `connection refused`，错误信息不含 `not authorized`。证据 `/tmp/uterroute-round2-item4-red.log`。

**根因**：`service/upstream_host.go::validateUpstreamEndpoint` 只拦元数据/link-local，私网与回环按设计放行给自建网关；`controller/upstream_pricing.go` 只校验 URL 与配置的 origin 相等，没有区分官方 HTTPS 端点与自建网关，也没有授权/白名单层。

**修复文件**：
- 新增 `service/upstream_host_ssrf.go`：`ValidateUterRouteFetchEndpoint`（配置端点唯一合法目标；公网 HTTPS 直接放行并检查解析 IP 非私网；私网/明文 HTTP 视为自建网关，要求 `UterRouteCustomGatewayPolicy` 显式授权 + CIDR/端口白名单）、`LoadUterRouteGatewayPolicy`、`isPrivateUterRouteIP`、`upstreamCandidateIPs`（DNS 解析后校验，防 rebinding）。

注意：并发会话同期在 `service/upstream_host.go` 中为百炼实现同类防护并占用通用函数名 `isPrivateUpstreamIP`，本轮以 Uter Route 专用命名避免冲突，未修改该文件。

**回归测试（绿）**：
- `go test ./service/ -run '^TestRound2SSRF' -count=1 -v` 退出码 0，4/4 PASS：`/tmp/uterroute-round2-item4-unit.log`。
- `go test ./controller/ -run '^TestRound2(SyncUterRouteRejectsUnauthorizedPrivateEndpoint|UterRoute|PublishDraft)' -count=1 -v` 退出码 0：`/tmp/uterroute-round2-item4-green.log`。
- `controller/channel_uterroute_flow_test.go::setUterRouteFlowOption` 为 mock 端点显式写入授权策略（仅测试夹具），保证合法自建网关能力未被破坏。

**数据库最终状态**：无数据库写入；授权策略存于 `common.OptionMap[UterRouteCustomGatewayPolicy]`（测试内存），生产需管理员配置。

**其他 Provider 回归**：校验只在 Uter Route 同步入口调用，Bailian/其他 provider 的 `validateUpstreamEndpoint` 行为未变；controller/service 全量通过。

**未解决 / 阻塞**：
- 重定向逐跳 IP 验证与实际连接目标钉扎（IP pinning）未实现；现有 `validateUpstreamRedirect` 仍只校验 host/scheme/port，`safeUpstreamDialContext` 解析后仍拨原 address。官方端点的 DNS rebinding 通过解析 IP 检查缓解，但未完全钉扎。
- 其他 fetch 调用点（`channel_upstream_update.go:605`、`generic_upstream_pricing.go:793`、`upstream_monitor_transport.go:471`）尚未接入 `ValidateUterRouteFetchEndpoint`。

### 2.5 第 5 项：前端完整回归 — PARTIALLY_VERIFIED（本轮无前端源码改动）

**基线取证**：
- `cd web && bun run typecheck` 本轮开始时退出码 0（`/tmp/uterroute-round2-typecheck.log` 首次运行无错误）；第一轮报告的 3 个 TS 错误与 17 项失败测试已由并发会话修复到 1 项失败。
- `cd web && bun run test` 退出码 1，3943 PASS / 1 FAIL / 425 文件，失败为 `bailian-channel-panel.test.tsx > 外部 base_url 改变后 workspace 输入框同步刷新`（`TestingLibraryElementError: Unable to find an element with the display value: ws-b`）。证据 `/tmp/uterroute-round2-frontend-test-before.log`。

**最终门禁状态（报告写成时）**：
- `bun run typecheck` 退出码 1：`src/features/channels/components/__tests__/bailian-channel-panel-status.test.tsx(62,48): error TS2339: Property 'channel_id' does not exist on type '{}'`。
- `bun run lint` 退出码 1：i18n 检查失败，`bailian-channel-panel.tsx` 新增 4 个 key 在 zh-TW/fr/ru/ja/vi 缺失。
- `bun run build` 退出码 0：`/tmp/uterroute-round2-build.log`，产物生成到 `web/dist`。

**根因与处置**：上述 typecheck/lint 错误均位于并发会话正在修改的百炼面板文件，非本轮 Uter Route 改动；按「先检查当前文件状态和并发 WIP，不得把其他会话代码覆盖掉」的指令，未擅自修改。相关项记为 PARTIALLY_VERIFIED（有真实命令与退出码，但失败不在本轮范围且未消除）。

**重点场景覆盖**：创建/编辑渠道、BaseURL 修改、Key 修改、折扣组切换、模型目录刷新、价格刷新、价格缺失阻止发布、上游下架提示，均由本轮新增或既有 Go 集成测试覆盖（见 §2.1/§2.2）；Light/Dark 主题未做 UI 改动，E2E NOT_EXECUTED。

### 2.6 第 6 项：草稿治理 — PARTIALLY_VERIFIED

**缺陷复现（红）**：
- `go test ./model/ -run '^TestRound2DraftCleanup' -count=1 -v` 修复前退出码 1，3 FAIL：人工定价、待审记录、执行中任务的过期草稿被删除。证据 `/tmp/uterroute-round2-item6-red.log`。
- `go test ./controller/ -run '^TestRound2CreateDraft' -count=1 -v` 修复前退出码 1：`TestRound2CreateDraftReusesIdempotencyKey` FAIL（同键创建两个草稿）。证据 `/tmp/uterroute-round2-item6-idem-red.log`。

**根因**：`model/channel_draft_cleanup.go::DeleteExpiredDraftChannels` 仅按 status=0 + Draft + CreatedTime 判定，未保护人工决策与在途任务；`controller/channel_draft.go::CreateChannelDraft` 无幂等键，重试产生重复草稿；无最后活动时间字段，长配置会话被误判为过期。

**修复文件**：
- `model/channel_draft_cleanup.go`：新增 `draftHasProtectedWork`（人工定价 `PricingOwner=operator && configured`、pending 审核、IN_PROGRESS 任务），清理时跳过；`IsExpiredDraftChannel` 改为以 `max(CreatedTime, DraftLastActiveAt)` 判断新鲜度。
- `relaykit/dto/channel_settings.go`：`ChannelOtherSettings` 新增 `DraftIdempotencyKey`、`DraftLastActiveAt`。
- `controller/channel_draft.go`：请求结构新增 `idempotency_key`；`findReusableDraft` 复用仍 draft 且 status=0 的同键草稿（已发布不复用）；`touchDraftLastActive` 刷新心跳；创建时写入键与初始时间。
- `controller/channel.go`：草稿编辑时调用 `touchDraftLastActive`。

**回归测试（绿）**：
- `go test ./model/ -run '^TestRound2DraftCleanup' -count=1` 退出码 0：`/tmp/uterroute-round2-item6-green.log`。
- `go test ./controller/ -run '^TestRound2(CreateDraft|UterRoute|PublishDraft|SyncUterRoute)' -count=1` 退出码 0。
- Race：新增 `controllerBackgroundTaskTracker.wait()`（`controller/channel.go`）并在 `setupUterRouteFlowTestDB` cleanup 中 join 后台任务，修复后台重验证与测试 DB 切换的数据竞争；`go test ./controller/ ./service/ ./model/ -race -run 'UterRoute|...' -count=1` 退出码 0，3 包全绿：`/tmp/uterroute-round2-race-final.log`。

**数据库最终状态**：同幂等键只保留一个草稿；发布后草稿不再被复用；过期但有人工价/待审/在途任务的草稿保留；无保护资产的过期草稿被级联删除。

**其他 Provider 回归**：`DraftIdempotencyKey` 为可选字段，无键时行为不变；model/controller 全量通过。

**未解决 / 阻塞**：
- 删除级联本身沿用 `model/channel_cascade_delete.go`（硬删价格行、审核记录等）；本轮通过「保护跳过」避免误删，但未实现审核记录单独留痕的软删除（PARTIALLY_VERIFIED）。
- 前端 `createChannelDraft`（`web/src/features/channels/api.ts:1312`）尚未生成并传递幂等键，多端/刷新场景的幂等需前端配合。
- 多节点清理任务仍各自执行，未加分布式锁。

## 3. 失败测试与断言纪律

- 本轮新增 22 个测试（5 个文件于 controller、1 个于 model、3 个于 service），全部为「先红后绿」：红证据在 `/tmp/uterroute-round2-*.log`，绿证据同名 `-green*`。
- 未删除任何失败用例，未放宽断言，未修改验收状态字段制造 PASS。
- 唯一修改的既有测试为 `controller/channel_draft_test.go::TestPublishChannelDraftEnablesAbilitiesForPricingVisibility`，仅补充新增门禁所需的有效快照前置条件，断言完全保留，修复后退出码 0。

## 4. 数据库与生产安全

- 所有测试使用内存 SQLite（`file:...?mode=memory&cache=shared`）或隔离测试 DB；未连接生产数据库。
- 未执行真实上游请求（无授权只读凭据）；未执行真实扣费/退款；未部署；未导出密钥。
- 未触碰 `one-api.db.pre-*` 等并发会话的备份文件。

## 5. 门禁执行记录

| 门禁 | 命令 | 退出码 | 结果 |
| --- | --- | --- | --- |
| 本轮文件 gofmt | `gofmt -w`（本轮 17 个文件） | 0 | 完成 |
| 限定文件 diff 检查 | `git diff --check -- <本轮文件>` | 0 | 0 错误 |
| 全量 diff 检查 | `git diff --check` | 128 | 并发会话写入导致索引竞态（`short read while indexing web/src/features/profile/constants.ts`），非本轮代码问题 |
| 编辑安全回归 | `go test ./controller/ -run '^TestRound2UterRoute' -count=1` | 0 | 3/3 PASS |
| 发布门禁回归 | `go test ./controller/ -run '^TestRound2PublishDraft' -count=1` | 0 | 3/3 PASS |
| SSRF 回归 | `go test ./service/ -run '^TestRound2SSRF' -count=1` | 0 | 4/4 PASS |
| 版本化回归 | `go test ./service/ -run '^TestRound2PricingVersion' -count=1` | 0 | 3/3 PASS |
| 草稿治理回归 | `go test ./model/ -run '^TestRound2DraftCleanup' -count=1` | 0 | 4/4 PASS |
| 幂等回归 | `go test ./controller/ -run '^TestRound2CreateDraft' -count=1` | 0 | 3/3 PASS |
| controller 全量 | `go test ./controller/ -count=1 -timeout 600s` | 0 | 120.607s，全绿 |
| Go 主包（dist 就绪后） | `go test . -count=1` | 0 | 54.675s |
| Go race（相关包） | `go test ./controller/ ./service/ ./model/ -race -run 'UterRoute\|...' -count=1` | 0 | 3 包全绿，无 DATA RACE |
| Go 全量（首轮，dist 缺失） | `go test ./... -count=1 -timeout 1200s` | 1 | 主包 setup 失败 + 1 既有发布测试失败；均已修复，见最终复跑 |
| Go 全量（最终复跑） | `go test ./... -count=1 -timeout 1200s` | 0 | 97 行日志全部 `ok` 或 `[no test files]`，无 FAIL/panic；`/tmp/uterroute-round2-go-all-final.log` |
| 前端 typecheck | `cd web && bun run typecheck` | 1 | 并发百炼测试文件 TS2339，非本轮 |
| 前端 lint | `cd web && bun run lint` | 1 | 并发百炼面板 i18n 缺 4 key ×5 语言，非本轮 |
| 前端 build | `cd web && bun run build` | 0 | 产物生成到 `web/dist` |
| 前端全量测试 | `cd web && bun run test` | 1 | 3943 PASS / 1 FAIL，失败为并发百炼面板测试 |
| E2E（visual/business） | `bun run test:visual:e2e` / `test:business:e2e` | — | **NOT_EXECUTED**：需已认证浏览器环境与运行中的服务，本轮无 UI 改动、无生产授权 |

## 6. 真实证据路径

- 红证据：`/tmp/uterroute-round2-item1-red.log`、`item1c-red.log`、`item2-red.log`、`item3-red.log`、`item4-red.log`、`item6-red.log`、`item6-idem-red.log`。
- 绿证据：`/tmp/uterroute-round2-item1-green2.log`、`item1c-green.log`、`item2-green2.log`、`item3-green.log`、`item4-green.log`、`item4-unit.log`、`item6-green.log`。
- 门禁日志：`/tmp/uterroute-round2-go-all-final.log`、`go-root.log`、`race-final.log`、`controller-final.log`、`frontend-test-before.log`、`typecheck.log`、`lint.log`、`build.log`。

## 7. 未解决 / 阻塞项汇总

| 项 | 状态 | 原因 |
| --- | --- | --- |
| 真实 Uter Route 上游逐模型目录/价格验证 | BLOCKED | 未提供授权只读凭据 |
| 真实上游账单对账 | BLOCKED | 需供应商账单与隔离库，未授权 |
| 生产库写入与回滚演练 | BLOCKED | 权限策略 `production_write: deny` |
| 前端 typecheck / lint 失败 | FAIL（并发会话范围） | 百炼面板 TS 错误与 i18n 缺键；按纪律未修改 |
| 前端全量测试 1 项失败 | FAIL（并发会话范围） | 百炼面板测试缺 `ws-b` 输入框 |
| E2E visual / business | NOT_EXECUTED | 缺少运行服务与认证环境 |
| 价格版本状态机端到端接入所有同步路径 | NOT_BUILT | 状态机已实现并有单测，但未接入手动/定时同步 |
| SSRF 逐跳 IP 钉扎与全部 fetch 调用点覆盖 | PARTIALLY_VERIFIED | 已覆盖同步入口；重定向逐跳与目标钉扎未实现 |
| 草稿幂等键前端传递 | NOT_BUILT | 前端 `api.ts` 未生成幂等键 |
| 多节点草稿清理锁 | NOT_BUILT | 未实现分布式锁 |

## 8. 最终判定

| 能力 | 状态 |
| --- | --- |
| 第 1 项 地址/凭据变更价格安全 | PARTIALLY_VERIFIED（代码层 PASS，真实上游 BLOCKED） |
| 第 2 项 发布前目录成员验证 | PARTIALLY_VERIFIED（代码层 PASS，版本一致性未全量） |
| 第 3 项 价格版本化提交 | PARTIALLY_VERIFIED（状态机 PASS，端到端未接入） |
| 第 4 项 SSRF 完善 | PARTIALLY_VERIFIED（同步入口 PASS，逐跳钉扎未实现） |
| 第 5 项 前端回归 | PARTIALLY_VERIFIED（build PASS；typecheck/lint/test 因并发 WIP FAIL；E2E NOT_EXECUTED） |
| 第 6 项 草稿治理 | PARTIALLY_VERIFIED（幂等/保护 PASS；前端传键与多节点锁未实现） |
| Go 代码质量门禁 | PASS（全量、controller、主包、race 均退出码 0） |
| Overall | **PARTIALLY_VERIFIED** |
| 生产上线条件 | **不具备** |

**剩余阻塞项**：前端并发会话的 typecheck/lint/1 项测试失败；第 3/4/6 项的端到端接入缺口；真实上游与生产数据验证 BLOCKED；E2E NOT_EXECUTED。这些项未取得完整证据，因此不得宣称 Uter Route 已具备生产上线条件。

本报告只陈述本轮真实命令、真实退出码与真实数据库状态；历史审计结论、未执行命令或未取得授权的事项均明确标注。
