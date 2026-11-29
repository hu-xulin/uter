# Uter Route 渠道创建生命周期安全审计

> 本轮实际审计，非历史报告复用。所有结论均附命令、退出码与代码位置；未执行项标记 `BLOCKED` / `NOT_EXECUTED`。

## 1. 审计基线

| 项 | 值 |
| --- | --- |
| 执行起点 HEAD | `f4ed98211052dcba6eea7746f29aa01e999ac07a` |
| 报告写成时 HEAD | `e8df9e1add18fc38d702a8b3e1ea909051eba6da`（并发会话提交：百炼审计报告、系统设置表单） |
| 分支 | `main`（未建分支、未切换、未重置） |
| 审计开始时工作区 | 50+ 项并发 WIP（含 `model/channel.go`、`VERSION`、多份 design-system 与 i18n 文件） |
| 本轮改动文件 | `controller/upstream_pricing.go`、`controller/channel_draft.go`、`controller/uterroute_audit_regression_test.go`（新增）、`model/option.go`、`model/channel.go`、`model/channel_model_pricing.go`、`service/uterroute_manual_reprice.go` |
| 生产操作 | 未执行；未写生产库、未触发扣费/退款 |

## 2. 安全缺陷与修复

### SEC-01（P0，已修复）：同步接口可用请求 URL 绕过渠道身份

**位置**：`controller/upstream_pricing.go::SyncUterRouteUpstream`（修复前 62–85 行）。

**根因**：原实现只遍历 `[]string{channel.GetBaseURL(), req.BaseURL}`，任一命中 `service.IsUterRouteEndpoint()` 即放行；且未校验 `channel.Type`。两个直接后果：

1. 任意类型渠道（例如 type=1）只要配上正确 URL，即可写入 Uter Route 专属价格。
2. channel 自身指向别处、请求传入正确 URL 时校验通过，价格写到错误渠道。

**修复**：

- `channel_id > 0` 时强制 `channel.Type == constant.ChannelTypeUterRoute`（`upstream_pricing.go:81`）。
- 渠道自身 BaseURL 必须完整匹配服务端配置端点（`service.IsUterRouteEndpoint`）。
- 请求 BaseURL 仅作一致性断言，通过 `sameUterRouteSyncOrigin()` 做 scheme+host+port 精确匹配，并拒绝 path/query/fragment（`upstream_pricing.go:243–265`）。
- 上游拉取固定使用渠道存储的 URL，请求 URL 不再覆盖（`req.BaseURL = channelBaseURL`）。

**回归测试**（新增 `controller/uterroute_audit_regression_test.go`）：

- `TestAuditSyncUterRouteRejectsNonUterRouteChannel`
- `TestAuditSyncUterRouteRejectsMismatchedChannelBaseURL`
- `TestAuditSyncUterRouteRejectsRequestPathOverride`
- `TestAuditSyncUterRouteAcceptsExactConfiguredEndpoint`（正向控制）

**证据**：修复前 3 项 FAIL（成功返回 `success:true`），修复后 4 项全 PASS。

### SEC-02（P1，已修复）：JSON 解析错误被静默忽略

**位置**：`controller/upstream_pricing.go:30`。修复前 `_ = c.ShouldBindJSON(&req)`，畸形 JSON 被当作空请求继续同步；另新增 `channel_id < 0` 的 400 拒绝。修复后错误直接返回 HTTP 400，不以默认参数掩盖错误请求。

**回归测试**：`TestAuditSyncUterRouteRejectsMalformedJSON`（修复前 HTTP 200，修复后 HTTP 400）。

### SEC-03（P1，已修复）：非法凭据模式静默降级

**位置**：`controller/channel_draft.go::normalizeDraftCredentialMode`。修复前未知 mode 直接 `return nil`，`IsMultiKey` 保持 false 而多行 Key 被写入，运行时可能把多行 Key 作为单个 Authorization 头发送。

**修复**：仅接受 `""`（兼容服务端凭据填充）、`single`、`batch`、`multi_to_single`；其他值返回 `Unsupported add mode`，与 `controller/channel.go::AddChannel` 的契约一致。增加单 Key 长度（4096 B）、Key 数量（1000）与总长度（1 MiB）上限，过滤空行并按值去重。

**回归测试**：`TestAuditCreateChannelDraftRejectsUnknownCredentialMode`（修复前成功创建残留渠道行，修复后 0 行）。

### SEC-04（P2，已修复）：草稿创建失败残留

**位置**：`controller/channel_draft.go::CreateChannelDraft`。原三步写入（插入 → 强制 status=0 → 禁用 abilities）跨事务，任一步失败留下不可用草稿。新增 `model.InsertDraftChannel()` 将三步纳入单事务（`model/channel.go:472`），失败全回滚；缓存仅在提交后刷新。

**回归测试**：`TestAuditCreateChannelDraftRollsBackOnAbilityFailure`（通过 GORM 回调注入 ability 更新失败；修复前残留 1 行，修复后 0 行）。

## 3. 已存在且本轮确认保留的安全机制

| 机制 | 代码证据 | 结论 |
| --- | --- | --- |
| SSRF 基础防护 | `service/upstream_host.go::validateUpstreamEndpoint`、`safeUpstreamDialContext`、`upstreamGuardTransport`；拦截元数据地址、用户凭据 URL、DNS 解析结果 | 有效；`private range` 按设计放行以支持自建网关（残留风险，见 §5） |
| 重定向策略 | `newUpstreamHTTPClient` 最多 3 跳，且逐跳 `validateUpstreamRedirect` | 有效 |
| 超时与响应体上限 | `FetchUterRouteUpstream` 30s 超时、`io.LimitReader(..., 8<<20)` | 有效 |
| 价格身份隔离 | 独立 `ChannelTypeUterRoute=65`、独立 `uterroute` provider、独立快照，不写全局 `ModelRatio` | 有效；本轮未改动 |
| 同步锁 | 进程锁 + 跨实例锁 + 渠道级锁（`service/upstream_sync_lock.go`） | 有效；本轮未改动 |
| 删除级联 | `model/channel_cascade_delete.go` 在单事务清理 13 张引用表与折扣组 option 键 | 有效；本轮未改动 |
| Root 权限 | 同步端点受 Root 鉴权保护 | 有效；本轮未收紧鉴权范围 |

## 4. 测试结果

| 命令 | 退出码 |
| --- | --- |
| `go test ./controller/ -run '^TestAudit' -count=1`（修复前） | 1（8 FAIL） |
| `go test ./controller/ -run '^TestAudit(SyncUterRoute\|CreateChannelDraft\|PublishChannelDraft)' -count=1`（修复后） | 0 |
| `go test ./controller/ -run 'UterRoute\|Draft' -count=1 -timeout 180s` | 0 |
| `go test ./controller/ -run 'UterRoute\|Draft\|Channel' -count=1 -timeout 300s` | 0 |
| `go test ./... -count=1 -timeout 900s` | 0 |
| `go test ./controller/ ./service/ ./model/ -race -run 'UterRoute\|Draft\|Uterroute' -count=1 -timeout 600s` | 0 |
| `go vet ./controller/ ./service/ ./model/` | 0 |
| `git diff --check`（本轮改动文件） | 0 |

## 5. 未关闭风险

1. **内网地址放行（P2，设计性残留）**：`isBlockedUpstreamHost` 明确不阻断私网 IP，以便自建网关使用。若攻击者可控制服务端配置的 Uter Route endpoint，则可指向内网服务。当前 endpoint 仅管理员可配置，且新增的精确渠道身份校验缩小了攻击面；彻底关闭需要产品侧决定是否禁止私网 endpoint。
2. **真实上游安全验证 BLOCKED**：未提供只读授权凭据，未对生产 Uter Route 目录做逐模型安全校验；离线 fixture 不能替代真实环境。
3. **前端安全用例未新增**：本轮无前端改动；现有 Key 掩码/多 Key 前端测试未逐条复跑（见生产验收报告）。
