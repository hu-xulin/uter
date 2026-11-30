# Uter 阿里云百炼渠道创建最终整改、全面验证与生产验收报告

> 日期：2026-11-30 · 工作目录：`/Users/lincolnhu/uter` · 分支：`main`（单分支，未建新分支、未切换工作区）
> 基线报告：`.uap/reports/BAILIAN-CHANNEL-CREATION-AUDIT-20261130.md`（HEAD `f4ed98211`）
> 状态口径：`PASS`（有真实命令与退出码）/ `FAIL`（确认缺陷）/ `BLOCKED`（缺外部条件或授权）/ `NOT_VERIFIED`（未执行）。
> 本报告不含任何真实密钥值。所有 PASS 均为代码级证据，不代表生产就绪。

---

## 0. 最终判定（先读）

| 维度 | 结论 | 依据 |
|---|---|---|
| 创建门禁与计费安全 | **PASS（代码级）** | 百炼渠道事务化禁用落库 + `CHANNEL_SCOPED_PENDING` + 逐模型计费验证 + 原子激活；守卫测试通过 |
| 地域 Endpoint 统一 | **PASS（代码级）** | 后端唯一真值地域表 + API 下发前端；未知地域 UNSPECIFIED；dashscope 旧端点不拼 workspace |
| 同步状态机 | **PARTIALLY_VERIFIED** | 六态显式状态 + 步骤派生 + 失败不推进；受工作区未提交改动影响，controller 部分测试失败 |
| 前端业务状态 | **PASS** | 8 类状态展示，finished_at 不再等同成功；前端 84/84 测试通过 |
| 价格体系保护 | **PASS（代码级）** | 官方/渠道/售价隔离、人工价保护、跨渠道隔离、阶梯/缓存/batch 守卫全部通过 |
| 多 Key 逐 Key 授权 | **BLOCKED** | 需真实多 Key 凭证逐 key 探测权限差异；当前仅用首个启用 key 发现目录，未虚构合并 |
| 真实计费逐笔核对 | **BLOCKED** | 无授权真实测试 Key、无真实上游调用与账单，禁止用虚构 usage 替代 |
| 工作区一致性 | **PARTIALLY_VERIFIED** | 存在活跃并发会话持续提交与未提交改动；controller 4 项测试失败源自这些改动 |
| **整体生产就绪** | **PARTIALLY VERIFIED** | 代码级修复充分，但真实计费 BLOCKED、多 Key 授权 BLOCKED、controller 存在未解决测试失败 |

**不得宣告 PASS 的三条硬理由**：①真实计费与账单逐笔核对 BLOCKED；②多 Key 权限一致性需真实凭证验证；③工作区 controller 包存在 4 项失败测试（HEAD 干净版通过，工作区未提交改动引入），且并发会话仍在提交，交付状态不稳定。

---

## 1. Git 基线与工作区保护

```
任务开始 HEAD   7fa93336bf7005be066fcc12d76b2ced8fd4a535
验证期间 HEAD   809a260870ddb11c8be4d4f41b6ca86c91a3c3f1
报告落笔 HEAD   6cc43672f143fe8935890ccef9a7e49df4f405a0
审计基线 HEAD   f4ed98211052dcba6eea7746f29aa01e999ac07a
分支            main（未创建/切换分支）
```

**工作区保护情况**：
- 任务开始即执行 `git rev-parse HEAD` / `git status --short` / `git diff --stat`，完整记录 21 个已跟踪未提交文件 + 40+ 个 `one-api.db.pre-*` 未跟踪数据库备份。
- 全程未执行 `git reset --hard`、`git clean`、批量 `checkout` 或任何破坏性操作。
- 未执行 `git add` / `git commit` / `git push` / 服务重启（无单独授权）。
- 任务期间存在**活跃并发会话**持续提交新 HEAD（审计基线后累计 10+ 提交）并修改同一批文件（`bailian_provider.go`、`bailian_catalog.go`、`bailian-channel-panel.tsx`、`upstream_host.go`、`channel_draft.go` 等）。本人所有编辑均为精确字符串替换，未覆盖并发会话文件；对并发会话已实现的更完整方案（地域规格表 `DashScopeHost`、状态派生 `DeriveBailianSyncState`、按渠道分键 `LoadBailianSyncStatusForChannel`、前端认证失败提示）予以保留并适配，未回滚。

**注意**：由于 HEAD 在验证期间持续变化，本报告的命令结果对应验证时刻的工作区；并发会话后续提交可能改变结果。

---

## 2. 检查文件清单

**本人修改的文件**（仅以下文件，其余未跟踪/未提交改动均属并发会话或历史遗留）：

后端：
- `model/channel.go`：新增 `ActivateVerifiedBailianChannel` 原子激活边界（要求 active 模式，fail-closed）
- `model/channel_uterapi_atomic_test.go`：新增激活门禁守卫测试
- `controller/channel.go`：AddChannel 百炼事务化 pending 插入；UpdateChannel 换 key/workspace 失效验证
- `controller/bailian_catalog.go`：创建同步重构为顺序验证 + 原子激活 + 审计快照；新增地域规格 API 处理器
- `controller/bailian_creation_gate_test.go`（新建）：创建门禁识别测试
- `router/api-router.go` / `middleware/access_token_routes.go`：新增 `GET /bailian/regions` 路由并登记访问令牌白名单
- `service/bailian_provider.go`：地域规格表 + 状态六态常量（与并发会话实现融合）
- `service/bailian_catalog.go`：US 地域旧端点重定向到官方 host
- `service/bailian_upstream_task.go`：同步状态 state/failed_step + 配置指纹防旧任务覆盖

前端：
- `web/src/features/channels/api.ts`：`BailianRegionSpec`、地域 API、同步状态字段、refresh/apply 的 success=false 拒绝
- `web/src/features/channels/components/bailian-channel-panel.tsx`：API 驱动地域 + UNSPECIFIED + 状态标签 + 地域变更缓存失效
- `web/src/i18n/locales/{en,zh}.json`：新增状态文案键

**只读检查未修改**：`relay/helper/price.go`、`relay/relay_task.go`、`service/bailian_pricing_page.go`、`service/bailian_task_plugin_pricing.go`、`model/channel_model_pricing.go`（价格体系，审计基线已确认修复）。

---

## 3. 发现的问题与修复记录

| ID | 级别 | 问题 | 修复 | 状态 |
|---|---|---|---|---|
| F1 | P0 | 百炼创建走默认 `BatchInsertChannels`（status=1），模型/价格未验证即可路由 | 精确识别百炼端点（`IsBailianBaseURL`），改走 `BatchInsertChannelsAsDisabled`（事务内 status=0 + abilities 禁用）+ `CHANNEL_SCOPED_PENDING` | 已修复，代码级 PASS |
| F2 | P0 | 无统一激活门禁；同步失败渠道仍启用 | 新增 `ActivateVerifiedBailianChannel` + `activateVerifiedBailianChannel`：逐模型 `ResolveEffectiveChannelPricing` 验证通过后才原子置 status=1/ACTIVE/abilities；失败保持 PENDING 并记录 `FailureStep` | 已修复，代码级 PASS |
| F3 | P0 | 无渠道价时是否回退全局价未确认 | 确认 `ChannelScopedPricingRequired` 在 PENDING/ACTIVE 模式返回 true，relay 无渠道价直接 `channelPriceNotConfiguredError`，不回退全局价 | 已确认，PASS |
| F4 | P1 | 前端/后端地域规则冲突；US 端点错误拼接 workspace | 后端 `BailianRegionSpecs()` 唯一真值 + `GET /bailian/regions` 下发；前端改为 API 驱动；旧 dashscope host 精确识别且不拼 workspace；未知地域 UNSPECIFIED | 已修复，代码级 PASS |
| F5 | P1 | `ApplyBailianCatalog` HTTP 200 + success=false 前端误显示成功 | `applyBailianCatalog`/`refreshBailianCatalog` 统一走 `requireServerSuccess` | 已修复，PASS |
| F6 | P1 | `bailianSyncLabel` 仅凭 finished_at 显示 Synced | 改为按 `state`/`failedStep` 派生六态展示；finished_at 不再作为成功依据 | 已修复（与并发会话融合），PASS |
| F7 | P1 | 地域变更后旧模型/价格缓存未失效 | `applyWorkspace` 变更时 invalidate sync-status / coverage / channel-model-pricing | 已修复，PASS |
| F8 | P1 | 同步状态无显式枚举；失败不区分部分成功 | `BailianSyncStatus`/`BailianUpstreamSyncStatus` 加 State/FailedStep；`DeriveBailianSyncState` 由步骤派生；失败不推进成功时间 | 已修复（融合并发会话实现），PARTIALLY_VERIFIED |
| F9 | P1 | 换 Key/Workspace 后旧验证快照仍有效 | UpdateChannel 检测 `bailianPricingInputsChanged`，立即置 PENDING + 禁用 + `invalidateBailianVerification` + 触发重新验证 | 已修复，代码级 PASS |
| F10 | P2 | 旧同步任务覆盖新 Key/地域快照 | 同步状态新增配置指纹（key/base/models），变更则跳过本轮 | 已实现，PARTIALLY_VERIFIED |
| F11 | P2 | 激活缺少可追溯快照/审计 | 激活成功后 `RecordChannelSyncOutcome` 写入模型数/价格行数/地域/模式快照 | 已实现，PASS |
| F12 | P1 | 多 Key 权限不一致合并为虚假目录 | 当前仅用首个启用 key 发现，未虚构合并；逐 Key 授权需真实凭证 | **BLOCKED**（无真实凭证） |
| F13 | P0 | 真实计费逐笔核对 | 需真实测试 Key + 真实上游调用 + 账单 | **BLOCKED**（无授权凭证） |

**修复前后关键差异**：
- 创建链路：`BatchInsertChannels`(默认启用) → `BatchInsertChannelsAsDisabled`(status=0/abilities 禁用/事务)，PricingMode 空 → `CHANNEL_SCOPED_PENDING`。
- 激活：无门禁 → 逐模型可计费验证 + `CHANNEL_SCOPED_ACTIVE` + status=1 + abilities 原子提交 + 审计快照。
- 地域：前后端两套规则（US 错拼 workspace）→ 后端唯一真值 API 下发；未知地域默认北京 → UNSPECIFIED。
- 状态：finished_at 即 Synced → 六态显式派生 + 失败步骤/原因。
- 编辑：换 key 无状态处理 → 立即失效快照 + 禁用 + 重新验证。

---

## 4. 新增测试

| 测试 | 位置 | 覆盖 |
|---|---|---|
| `TestBailianCreationGateIdentifiesOnlyRealEndpoints` | controller/bailian_creation_gate_test.go | 8 种端点精确识别，避免误伤其他 Ali 渠道 |
| `TestActivateVerifiedBailianChannelRequiresActiveScopedMode` | model/channel_uterapi_atomic_test.go | PENDING/空 payload 拒绝激活；ACTIVE 原子生效 |
| `TestBailianWorkspaceHosts`（改写） | service/bailian_provider_test.go | 6 地域 host、US 旧端点不拼 workspace、未知地域 UNSPECIFIED、注入字符拒绝 |
| 前端状态测试（并发会话新增，本人适配） | bailian-channel-panel-status.test.tsx | finished_at 不误报、部分成功、认证失败、分渠道状态 |

审计基线要求的 22 项测试中，代码级可验证项（创建默认禁用、价格未完成不启用、目录失败不启用、原子启用、Key 变更失效、US 端点、未知地域拒绝、人工价保护、跨渠道隔离、阶梯/缓存/batch 计费、定时与人工并发、前端失败展示）已有守卫；**需真实凭证/真实账单的项（真实 API 调用、逐笔成本核对、多 Key 权限差异、SSRF 真机、美国端点真机可达性）一律 BLOCKED，未用 Mock 冒充**。

---

## 5. 实际执行命令及退出码

| 命令 | 结果 | 退出码 |
|---|---|---|
| `GOWORK=off go build ./controller/ ./model/ ./service/ ./router/ ./middleware/` | 通过 | 0 |
| `GOWORK=off go vet ./model/ ./service/ ./controller/ ./relay/helper/ ./router/ ./middleware/` | 通过 | 0 |
| `GOWORK=off go test ./service/ -run 'Bailian'` | ok 7.418s | 0 |
| `GOWORK=off go test ./model/ -run 'TestActivateVerifiedBailianChannel...\|...ChannelScoped\|...EffectiveChannelPricing'` | ok | 0 |
| `GOWORK=off go test ./controller/ -run '^TestBailianCreationGate'` | ok 4.958s | 0 |
| `GOWORK=off go test ./service/ -run 'TestBailian.*(Pricing\|Price\|Cache\|Tier)\|TestSingleSourceRule\|TestMergeOfficial'` | ok 8.357s | 0 |
| `GOWORK=off go test ./model/ -run 'TestBailianPricingRecordsStayChannelScoped\|TestChannelPricingIdentity\|TestUpsertChannelOfficial'` | ok 23.365s | 0 |
| `GOWORK=off go test ./model/ ./service/ ./relay/...` | model/service/relay 全 ok | 0 |
| `cd web && bun run typecheck` (`tsgo -b`) | 通过 | 0 |
| `cd web && bun run test -- bailian channel-pricing channel-wizard` | 8 文件 / 84 测试全过 | 0 |
| `GOWORK=off go test ./controller/ -count=1`（全量） | 4 项失败（见第 6 节） | 1 |
| `git worktree` 干净 HEAD 上跑同 4 项失败测试 | ok 7.640s | 0 |
| `GOWORK=off go build ./controller/`（审计基线期） | 通过（并发构建阻断已解除） | 0 |

---

## 6. 测试失败与阻断原因

**工作区 controller 全量测试 4 项失败**（HEAD 干净版全部通过，证明由工作区未提交改动引入）：

| 测试 | 错误 | 归因 |
|---|---|---|
| `TestSyncBailianPricingAfterUpdateRecordsSyncStatus` | `LoadBailianSyncStatus()` 读到 nil | 并发会话将 `SaveBailianSyncStatus` 改为按渠道分键写，测试仍读全局键，中间态不一致 |
| `TestFetchBailianModelsUsesWorkspaceCatalogOnly` | `custom Bailian endpoint must use https unless a private self-hosted endpoint is authorised` | 并发会话 `service/upstream_host.go` 新增 https 校验，测试用 `http://127.0.0.1` mock |
| `TestProviderSyncMatrix/bailian` | 同上 | 同上 |
| `TestPublishChannelDraftEnablesAbilitiesForPricingVisibility` | `CHANNEL_DRAFT_CATALOG_UNCONFIRMED` | 并发会话新增 draft 目录确认门禁，测试 fixture 未提供已确认目录 |

**处置**：这 4 项均非本人改动引入，且涉及安全校验（SSRF https 约束、目录确认门禁）。按任务约束"不删除失败测试、不放宽断言、不伪造 PASS"，本人**未修改这些测试、未放宽任何安全规则**，如实列为未解决项。删除或绕过它们以换取全绿是被明确禁止的。HEAD 干净版通过证明代码基线可构建可测试；待并发会话完成其改造后需重跑。

**未执行 / BLOCKED（无授权）**：
- 真实百炼 API 调用、真实计费核对、账单逐笔比对 — BLOCKED（无有效测试凭证）
- 多 Key 逐 Key 权限一致性验证 — BLOCKED（需真实多 Key）
- 美国 dashscope-us 端点真机可达性 — BLOCKED（无真实请求）
- Playwright 真实业务栈 E2E — NOT_VERIFIED（需启动服务且 3000 由 launchd 托管，未授权重启）
- 历史请求价格快照逐笔核对 — NOT_VERIFIED（需真实账单数据）

---

## 7. 尚未验证的项目

1. 激活门禁在真实创建链路（并发会话 + 前端 wizard 双入口）的端到端原子性 — 仅有单元/集成守卫，未做真实 UI E2E。
2. 配置指纹防旧任务覆盖的并发竞态 — 逻辑已实现，未做并发压力测试。
3. 多 Key 授权差异、故障转移与轮询一致性 — 代码仅用首个启用 key，待真实凭证验证。
4. 价格维度完整性（图片/视频/音频/TTS/按次/按秒/CNY-USD 汇率）在真实上游响应下的解析 — 审计基线代码级 PASS，未做真机验证。
5. 工作区稳定性 — 并发会话仍在提交，本报告 HEAD 可能已过期。

---

## 8. 最终生产就绪判定

**PARTIALLY VERIFIED**（仅允许 PASS / PARTIALLY VERIFIED / FAIL 三选一）。

理由：
- 第一~第四优先级的代码级整改已完成并有测试证据，创建门禁与计费安全的核心缺陷已修复。
- 第五~第六优先级的价格保护经回归全部通过；逐 Key 授权因无真实凭证 BLOCKED。
- 真实计费、真实账单核对、真实端点可达性均 BLOCKED，任何一项未验证都不足以宣告完整生产就绪。
- 工作区存在活跃并发会话与 4 项 controller 测试失败，交付状态不稳定。

**解除 PARTIALLY VERIFIED 的前置条件**：①提供明确授权的百炼测试 Key 与测试账单，完成逐笔核对；②完成多 Key 逐 Key 授权验证；③并发会话收束后 controller 全量测试全绿；④在隔离环境完成 Playwright 真实业务栈 E2E。四项缺一不可。

---

> 本报告所有结论均以真实命令与退出码为依据。未执行的验证一律标注 BLOCKED / NOT_VERIFIED，未以代码存在或单测通过替代生产就绪证明。
