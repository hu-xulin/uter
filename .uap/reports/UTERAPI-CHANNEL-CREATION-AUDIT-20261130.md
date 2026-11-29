# Uter.api 渠道创建生产级专项审计与修复报告

- 审计日期：2026-11-30
- 审计基线：`f4ed98211052dcba6eea7746f29aa01e999ac07a`
- 远程比对：`origin/main` 同为 `f4ed98211052dcba6eea7746f29aa01e999ac07a`，`0 ahead / 0 behind`
- 工作区：存在其他并发任务的未提交改动；本次未切换分支、未回滚、未覆盖这些改动
- 执行边界：未提交、未推送、未重启服务、未连接生产数据库、未执行真实支付或扣费
- 最终状态：`PARTIALLY_VERIFIED`，**不得判定为生产就绪**

## 1. 审计范围

本次覆盖专用创建、通用创建、编辑重定价、模型发现、多 Key 授权、上游 Billing Group、价格构造、官方价隔离、模型映射、价格同步锁、SSRF/重定向、密钥泄露、路由权限与前端创建态价格预览。

重点代码：

- `controller/channel_uterapi.go`
- `controller/channel.go`
- `controller/channel_provider_credentials.go`
- `controller/channel_upstream_update.go`
- `controller/channel_model_pricing.go`
- `controller/channel_draft.go`
- `service/uterapi_authorization.go`
- `service/uterapi_catalog.go`
- `service/uterapi_upstream_cache.go`
- `service/uterapi_upstream_task.go`
- `service/uterapi_key_health.go`
- `service/generic_upstream_pricing.go`
- `service/upstream_provider.go`
- `service/upstream_host.go`
- `model/channel.go`
- `model/channel_model_pricing.go`
- `router/channel-router.go`
- `middleware/access_token_routes.go`
- `web/src/features/channels/**`

## 2. 已修复问题

### F1 P0：创建时短暂启用窗口

- 证据：`model/channel.go` 的 `BatchInsertChannels()` 原先用 GORM 默认 `status=1` 插入，随后由 controller 单独 UPDATE 为 0；abilities 也在提交后另行禁用。
- 风险：提交后、补写禁用前，其他节点可通过缓存同步、管理查询或定时任务看到启用渠道；abilities 也可能短暂启用。
- 修复：新增 `model.BatchInsertChannelsAsDisabled()`，在同一事务内创建渠道、改写 `status=0`、再创建 disabled abilities。专用创建 `CreateUterAPIChannels` 与通用 type-64 创建均改用该入口。
- 回归：`TestBatchInsertChannelsAsDisabledNeverExposesEnabledRow` PASS。
- 状态：已修复。

### F2 P0：启用与 ACTIVE 定价模式、abilities 不原子

- 证据：原路径先 `UpdateChannelStatus(...)`，再单独更新 settings；错误只写日志，接口仍可能返回 `pricing_verified=true`。
- 修复：新增 `model.ActivateVerifiedUterAPIChannel()`，在单事务内更新 status、settings、abilities，提交后才同步缓存；专用创建与通用创建后处理均改用该服务，序列化或激活失败会保留禁用状态并写入 `pricing_error`。
- 回归：`TestActivateVerifiedUterAPIChannelUpdatesStatusSettingsAndAbilitiesTogether` PASS。
- 状态：已修复。

### F3 P0/P1：通用创建把下游用户组当上游 Billing Group

- 证据：原 `AddChannel` 在没有 credential slot group 时回退 `Channel.Group`。
- 修复：新增 `resolveGenericUterAPIUpstreamGroup()`，只有 slot 提供的上游组才被接受；缺失时 fail-closed，渠道保持禁用且跳过价格验证并写日志。
- 回归：`TestGenericUterAPICreateNeverUsesDownstreamGroupAsUpstreamGroup` PASS。
- 状态：已修复；旧 key/无槽位场景现在需要管理员补齐系统设置槽位。

### F4 P1：通用创建与编辑可覆盖 Uter.api 托管地址

- 证据：`applyChannelProviderCredentialsDetailed()` 原先只在表单地址为空时回填系统设置；`UpdateChannel` 允许把已验证渠道的 base_url 改成任意地址。
- 修复：
  - 创建时，type=64 的 BaseURL 强制使用 `ChannelProviderSubscriptionAPIURLOption`，表单值不得覆盖。
  - 编辑时，保留 type=64 的 BaseURL 为 `service.UterAPIEffectiveBaseURL()`，避免把托管密钥发往任意 host。
- 回归：`TestUterAPIBaseURLCannotBeOverridden` PASS。
- 状态：已修复。

### F5 P1：失效 Key 不退出实际路由，价格健康状态与路由 Key 不一致

- 证据：`markUterAPIKeyHealth()` 原先只写健康 option；`GetNextEnabledKey()` 仍可能选中该 Key。自动更新路径还使用 `channel.GetKeys()`，包含 disabled Key。
- 修复：
  - 健康状态写回 `MultiKeyStatusList`，unhealthy Key 被标记为 `ChannelStatusAutoDisabled`，恢复健康且仅自动禁用时才恢复。
  - 自动模型发现改用 `service.EnabledUterAPIKeys(channel)`。
- 回归：`TestUnhealthyUterAPIKeyStopsParticipatingInRouting` PASS。
- 状态：已修复。

### F6 P1：同 Host HTTPS 降级/换端口仍携带 Authorization

- 证据：`newUpstreamHTTPClient().CheckRedirect()` 原先只校验 hostname，不校验 scheme/port；Go 同 Host 重定向会重发认证头。
- 修复：新增 `validateUpstreamRedirect()`，禁止 host 变化、HTTPS→HTTP 降级、默认端口变化，并继续走 `validateUpstreamEndpoint()`。
- 回归：`TestValidateUpstreamRedirectRejectsSchemeDowngradeAndPortChange` PASS。
- 状态：已修复。

### F7 P1：Uter.api 网关报价被误标为厂商官方价

- 证据：`genericOfficialPricing()` 的绝对价分支会把 `official_price` 写入 `OFFICIAL_ABSOLUTE` 与 `Tiers`；但 Uter.api adapter 明确声明不发布厂商官方价。
- 修复：新增 `rewriteGatewayOfficialPrice()`；provider 为 `uterapi` 时，把绝对价改写为 `CHANNEL_QUOTE`，只写 `ChannelPrice`，官方 `Tiers` 保持为空。
- 回归：`TestUterAPIGatewayQuoteIsNeverPromotedToOfficialPrice` PASS。
- 状态：已修复。

## 3. 审计中确认已存在且保持有效的防护

- Uter.api 与 newapi-compatible 价格行分离；专用 adapter 不写 generic provider 行。
- 分组授权依据 `/api/pricing` 的 `enable_groups`，不按模型名前缀推断。
- 多 Key 创建严格要求所有可用 Key 共同授权；失败 Key 被丢弃并报告。
- 官方展示价来自全局交叉验证链，展示层增强不改计费。
- 分组倍率与信用点汇率只作用于渠道价和内部售价，不污染官方参考价。
- 汇率非法、表达式不可执行时 fail-closed。
- 路由权限：创建为 `ChannelSensitiveWrite`，价格预览为 `ChannelRead`；注册由 `DeclareAccessTokenPermissionRoute` 自动完成。
- 错误响应与日志不回显 API Key，健康记录使用指纹。
- 价格记录按 `channel_id + provider + region + deployment_id + model_name` 隔离，未发现跨渠道覆盖。

## 4. 未解决风险

| 编号 | 级别 | 问题 | 状态 |
| --- | --- | --- | --- |
| R1 | P0 | 全量 `go test ./controller` 在 10 分钟超时，堆栈定位于 `TestUterRouteEditFlow_StepByStep`；单独重跑该测试 PASS。无法据此宣称全量控制器套件通过。 | UNRESOLVED |
| R2 | P0/P1 | 价格同步缺少 `pricing_snapshot_version` / `authorization_version` / `verified_at` CAS；旧任务可能覆盖新授权下的价格。 | UNRESOLVED |
| R3 | P1 | `acquireChannelPricingSyncLock` / `acquireUpstreamSyncLock` 在 DB 无表或 Redis 缺失时存在 fail-open，不是可靠跨实例互斥。 | UNRESOLVED |
| R4 | P1 | 创建请求无幂等键，浏览器超时重试可能重复创建渠道。 | UNRESOLVED |
| R5 | P1 | 模型映射修改或上游模型删除后，旧别名价格行只做生命周期处理，未物理失效/删除。 | UNRESOLVED |
| R6 | P1 | 默认加价缩放失败时只静默置空 internal，未统一标记 `needs_review`。 | UNRESOLVED |
| R7 | P2 | Uter.api 向导草稿渠道在正式创建后仍残留 disabled 行。 | UNRESOLVED |
| R8 | P1 | 未执行隔离测试栈的真实上游 Mock + 预扣 + 实际结算 E2E；未验证真实调用计费闭环。 | NOT_EXECUTED |
| R9 | P2 | 私网地址允许用于自建上游；虽限制在管理员配置场景，仍是需持续审计的 SSRF 面。 | ACCEPTED_RISK |
| R10 | P1 | 本轮未改动前端；前端创建状态、部分成功、价格缓存失效等未做完整回归。 | NOT_EXECUTED |

## 5. 测试与命令证据

TDD 失败证据：

```text
GOWORK=off go test ./model ./service -run 'TestBatchInsertChannelsAsDisabledNeverExposesEnabledRow|TestActivateVerifiedUterAPIChannelUpdatesStatusSettingsAndAbilitiesTogether|TestUterAPIGatewayQuoteIsNeverPromotedToOfficialPrice|TestValidateUpstreamRedirectRejectsSchemeDowngradeAndPortChange' -count=1
exit_code=1
```

修复后证据：

```text
GOWORK=off go test ./model ./service -count=1
ok  github.com/uter-ai/uter/model    30.004s
ok  github.com/uter-ai/uter/service  51.866s
exit_code=0

GOWORK=off go test ./controller -run 'UterAPI|Uterapi|UterApi|Generic|AddChannel|UpdateChannel|UpstreamRedirect|KeyHealth' -count=1 -timeout=300s
ok  github.com/uter-ai/uter/controller  51.216s
exit_code=0

GOWORK=off go vet ./model ./service ./controller
exit_code=0

gofmt + git diff --check
exit_code=0

GOWORK=off go test ./model ./service ./controller -count=1
model PASS, service PASS, controller FAIL after 609.229s
exit_code=1

GOWORK=off go test ./controller -run TestUterRouteEditFlow_StepByStep -count=1 -timeout=120s
ok  github.com/uter-ai/uter/controller  7.010s
exit_code=0
```

页面/前端测试：未执行（`NOT_EXECUTED`），本轮没有前端代码变更。

## 6. 本次改动文件

修改：

- `controller/channel.go`
- `controller/channel_provider_credentials.go`
- `controller/channel_upstream_update.go`（该文件同时存在并发会话改动，本次只追加启用 Key 收口）
- `controller/channel_uterapi.go`
- `model/channel.go`
- `service/generic_upstream_pricing.go`
- `service/upstream_host.go`
- `service/upstream_host_test.go`
- `service/uterapi_authorization.go`
- `service/uterapi_key_health.go`

新增测试：

- `controller/channel_uterapi_baseurl_test.go`
- `model/channel_uterapi_atomic_test.go`
- `service/uterapi_key_health_route_test.go`
- `service/uterapi_official_price_isolation_test.go`

## 7. 最终结论

本轮修复了创建原子性、原子激活、上下游分组混用、托管地址覆盖、密钥健康与路由错位、HTTPS 降级携密钥、官方价误标等 P0/P1 问题，并补充了对应的失败→通过测试。

但以下关键项仍未验证或未完成：全量控制器套件超时、价格快照版本/授权版本、跨实例锁 fail-open、创建幂等、真实调用计费闭环、前端完整回归。因此最终状态只能是：

```text
PARTIALLY_VERIFIED
```

不得宣称 Uter.api 渠道创建已生产就绪。
