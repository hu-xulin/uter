# Uter Route 全生命周期生产级验收报告

## 结论先行

**当前不具备生产发布条件。** 代码层 4 项已确认缺陷（渠道身份校验、折扣组提交一致性、草稿事务、发布门禁/凭据模式）已按「先红后绿」完成修复并通过 Go 全量测试与 race 测试；但真实上游逐模型验证与生产账单对账仍 `BLOCKED`，六产物单一事务与发布前目录成员校验仅 `PARTIALLY_VERIFIED`，且前端全量测试与 typecheck 因**并发会话改动**失败（本轮未修改任何前端文件）。不得将上述任一项表述为 PASS。

## 1. 基线与证据边界

| 项 | 值 |
| --- | --- |
| 执行起点 HEAD / origin-main | `f4ed98211052dcba6eea7746f29aa01e999ac07a` |
| 报告写成时 HEAD / origin-main | `e8df9e1add18fc38d702a8b3e1ea909051eba6da` |
| 期间并发提交 | `bf6d19c78`（系统设置表单）、`e8df9e1ad`（百炼审计报告）；均非本轮改动 |
| 分支 | `main`，未建分支、未切分支、未 force push |
| 工作区纪律 | 开始时 50+ 项并发 WIP；本轮仅修改 7 个明确列出的文件（6 改 1 增），未覆盖、未重置其他会话改动 |
| 生产操作 | 未执行；无生产库写入、无真实扣费/退款、未部署 |
| 提交 / 推送 | **未执行**（原因见 §6） |

## 2. 缺陷与修复总表

| ID | 级别 | 文件 / 函数 | 根因 | 修复 | 回归测试 | 状态 |
| --- | --- | --- | --- | --- | --- | --- |
| R-01 | P0 | `controller/upstream_pricing.go::SyncUterRouteUpstream` | 未校验 `channel.Type`；渠道 URL 与请求 URL 使用 OR 判断 | 强制 type=65 + 渠道 URL 精确匹配 + 请求 URL 仅作一致性断言；全 origin 比较，拒绝 path/query | 4 项（含 1 正向控制） | **PARTIALLY_VERIFIED**（代码层已验证；真实上游未验证） |
| R-02 | P0 | `controller/upstream_pricing.go`、`service/uterroute_manual_reprice.go` | 折扣组在价格写入前持久化 | 折扣组 option + 价格行单事务提交；内存映射提交后更新；交叉检查移到事务外修复 SQLite 死锁 | 失败注入测试 1 项 | **PARTIALLY_VERIFIED**（组+价格原子；六产物未全量单事务） |
| R-03 | P1 | `controller/channel_draft.go`、`model/channel.go` | 草稿插入/状态/能力跨事务；空模型列表可发布 type=65 | `model.InsertDraftChannel` 单事务；type=65 空选拒绝，错误码 `CHANNEL_DRAFT_NO_MODELS_SELECTED` | 2 项 | **PARTIALLY_VERIFIED**（目录成员校验未实现） |
| R-04 | P1 | `controller/channel_draft.go::normalizeDraftCredentialMode` | 未知 mode 静默降级 | 严格模式白名单 + Key 数量/长度上限 + 去重 | 1 项 | **PARTIALLY_VERIFIED**（真实多 Key 轮询未端到端验证） |
| R-06 | P1 | `controller/upstream_pricing.go` | `_ = ShouldBindJSON` 忽略解析错误 | 畸形 JSON → HTTP 400；负 channel_id → 400 | 1 项 | **PASS** |
| P0-EXT | P0 | 价格交叉检查事务内读 | 全局快照查询与写事务争用 SQLite 写锁，导致同步挂起 90s | 抽出 `ApplyOfficialCrossCheckForChannelPricing()` 在事务前执行 | `TestUterRouteEditFlow_StepByStep` 由挂起转为通过 | **PASS** |

## 3. 新增测试与红→绿证据

新增文件：`controller/uterroute_audit_regression_test.go`（9 项）。

| 阶段 | 命令 | 退出码 | 结果 |
| --- | --- | --- | --- |
| 修复前 | `go test ./controller/ -run '^TestAudit' -count=1` | **1** | 8 FAIL：非 65 渠道通过、渠道 URL 错配通过、请求路径覆盖通过、折扣组未回滚、畸形 JSON 返回 200、非法 mode 创建残留、ability 失败残留、空模型发布成功；1 PASS（精确 endpoint 正向控制） |
| 修复后 | `go test ./controller/ -run '^TestAudit(SyncUterRoute\|CreateChannelDraft\|PublishChannelDraft)' -count=1` | **0** | 9/9 PASS |

失败原始输出保存于 `/tmp/uterroute-audit-red.log`，修复后输出于 `/tmp/uterroute-audit-green.log`。未删除测试、未放宽断言、未改状态字段制造 PASS。

## 4. 门禁执行记录

| 门禁 | 命令 | 退出码 | 结果 |
| --- | --- | --- | --- |
| gofmt | `gofmt -w`（7 个改动文件） | 0 | 完成 |
| go vet | `go vet ./controller/ ./service/ ./model/` | 0 | 0 错误 |
| diff 检查 | `git diff --check`（改动文件） | 0 | 0 错误 |
| Go 全量 | `go test ./... -count=1 -timeout 900s` | 0 | 全部包 ok |
| Go race | `go test ./controller/ ./service/ ./model/ -race -run 'UterRoute\|Draft\|Uterroute' -count=1 -timeout 600s` | 0 | 0 DATA RACE |
| 渠道控制器集 | `go test ./controller/ -run 'UterRoute\|Draft\|Channel' -count=1 -timeout 300s` | 0 | 通过 |
| 服务层 Uter Route | `go test ./service/ -run 'UterRoute\|Uterroute\|uterroute' -count=1` | 0 | 通过 |
| model 全量 | `go test ./model/ -count=1 -timeout 300s` | 0 | 通过 |
| 前端 lint | `cd web && bun run lint` | 0 | 0 warning / 0 error |
| 设计严格门禁 | `bun run lint:design:strict` | 0 | 通过 |
| 版权检查 | `bun run copyright:check` | 0 | 通过 |
| 前端构建 | `bun run build:check` | 0 | 成功 |
| 前端 typecheck | `bun run typecheck` | **1** | 3 个错误，均位于并发 WIP：`auth/oauth-section.tsx:442`、`integrations/ionet-deployment-settings-section.tsx:52,103`；本轮未修改前端文件 |
| 前端全量测试 | `bun run test` | **1** | 17 FAIL / 3926 PASS（425 文件）；失败集中在 `system-settings/channels/__tests__/channel-provider-settings-*.test.tsx`，属并发 WIP 范围 |
| E2E | `bun run test:visual:e2e` / `test:business:e2e` | — | **NOT_EXECUTED**：本轮无 UI 改动，且需已认证浏览器环境与运行中的服务；不把未执行写成 PASS |

## 5. 未解决 / BLOCKED 项

| 项 | 状态 | 原因 |
| --- | --- | --- |
| 真实 Uter Route 上游逐模型目录与价格验证 | **BLOCKED** | 未提供授权的只读测试凭据；现有 live test 需写生产快照或授权变量，未授权时 SKIP/BLOCKED |
| 真实上游账单对账 | **BLOCKED** | 需供应商账单与隔离库，未授权 |
| 生产数据库写入与回滚演练 | **NOT_EXECUTED** | 权限策略 `production_write: deny` |
| 折扣组 + 价格 + 售价重算 + 快照 + 历史 + 审计六产物单一事务 | **PARTIALLY_VERIFIED** | 已实现折扣组+价格单事务；其余步骤为提交后独立阶段，快照+历史自身单事务 |
| 发布前所选模型对当前上游目录成员校验 | **PARTIALLY_VERIFIED** | 未实现；需先定义别名与历史快照放行规则 |
| 草稿幂等创建与过期清理 | **NOT_EXECUTED** | 未实现；当前可在管理列表手动删除 |
| 前端 typecheck / 17 项测试失败 | **FAIL（非本轮引入）** | 并发会话 WIP；已按文件级证据隔离，未擅自修改 |
| 全维度真实价格（cache/image/audio/video/tiered/fixed/per-second）逐模型核对 | **PARTIALLY_VERIFIED** | 代码路径与离线 fixture 已覆盖，真实目录未核对 |

## 6. 提交与推送状态

未提交、未推送。原因：`model/channel.go` 的 Git 索引中存在并发会话已暂存的 97 行 WIP（`BatchInsertChannelsAsDisabled` / `ActivateVerifiedUterAPIChannel`），而本轮对同一文件的修改处于未暂存区。执行 `git add model/channel.go` 会把并发 WIP 一并纳入提交，违反「不混入其他会话改动」红线。需在并发会话确认并清理索引后，逐文件核对再提交；本次不擅自操作共享索引。

## 7. 生产风险排序

1. **价格风险**：折扣组与价格行已原子化，但售价重算/快照仍在事务外；真实上游价格未逐模型验证，不能排除维度缺失或单位偏差。
2. **计费风险**：预扣/结算/退款沿用既有价格身份与账单快照机制，本轮未新增端到端真实计费用例；别名计费依赖 `EnsureRedirectAliasPricing` 与目录同步的一致性。
3. **隔离风险**：R-01 修复后跨渠道写入被拒绝；但私网 endpoint 按设计放行（自建网关需求），仍属残留 SSRF 面。
4. **流程风险**：空模型 Uter Route 草稿已被拦截；已存在的历史空壳草稿需人工核查清理。

## 8. 最终判定

| 能力 | 状态 |
| --- | --- |
| 渠道身份与 URL 校验 | PARTIALLY_VERIFIED（代码层 PASS） |
| 折扣组与价格原子提交 | PARTIALLY_VERIFIED |
| 草稿创建与发布门禁 | PARTIALLY_VERIFIED |
| 多 Key 凭据校验 | PARTIALLY_VERIFIED |
| 模型发现与目录一致性 | PARTIALLY_VERIFIED（离线 PASS） |
| 价格全维度准确性 | PARTIALLY_VERIFIED |
| 真实计费一致性 | PARTIALLY_VERIFIED（无新增真实账单证据） |
| 真实上游生产验收 | BLOCKED |
| 整体生产发布条件 | **不具备** |

任何未取得证据的项目均未标记为 PASS；本报告不以历史审计结论替代当前 HEAD 的验证。
