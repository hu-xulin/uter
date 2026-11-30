# 百炼第二轮 — 当前 HEAD 上已确认缺陷（审计证据）

基线 HEAD：`7fa93336bf7005be066fcc12d76b2ced8fd4a535`（main）。
审计时间：2026-11-30 12:12–12:22 GMT+8。
接手说明：12:16–12:19 有并发会话改动同一批百炼文件（P1/P2 雏形）。用户已授权接手；
接手前快照保存在 `/tmp/*.handover.*`，本仓库未重置、未切换分支。

## D1（P1）同步成功误报 — CONFIRMED
- `service/bailian_provider.go:2290` 同步状态只写全局单 key `BailianSyncStatus`
  → 多个百炼渠道状态互相覆盖（要求 6「不得串用」被违反）。
- `service/bailian_provider.go:2354` `UpdateBailianSyncStatus` 无条件写 `status.FinishedAt`
  → FinishedAt 表示"写过"而非"成功"。
- `controller/bailian_catalog.go:365-370` `syncBailianAfterCreate` 的 defer 无条件写 FinishedAt，
  即使 discover/fetch/apply 任一步 failed。
- `web/.../bailian-channel-panel.tsx:189` 仅凭 `status?.finished_at || scheduled?.finished_at`
  显示 `Synced` → 失败步骤被伪装成功。
- `web/.../__tests__/bailian-channel-panel.test.tsx:92` 测试反而锁定该错误行为。
- 缺失整体状态字段（pending/running/success/partial_success/failed）、缺失失败步骤/原因、
  缺失鉴权错误区分、缺失"模型成功但价格失败"区分。

## D2（P2）美国地域 Endpoint — CONFIRMED（与官方冲突）
- 官方现行文档（2026-11-30 更新）：
  - `https://help.aliyun.com/zh/model-studio/regions`：
    美国（弗吉尼亚）`us-east-1` 业务空间专属域名 `{WorkspaceId}.us-east-1.maas.aliyuncs.com`；
    DashScope 域名 `dashscope-us.aliyuncs.com`；"每个地域有独立接入域名、API Key、模型列表，不能跨地域混用"，
    德国/日本/香港/美国需业务空间（Workspace）。
  - `https://help.aliyun.com/zh/model-studio/usa-virginia-global`（2026-10-13）：
    再次确认上述两者并存，业务空间专属域名为推荐项。
- 并发会话当前实现把 `us-east-1.maas.aliyuncs.com` 标记为 legacy 且 `workspace_scoped=false`，
  并强制把美国渠道 base URL 改写成 `https://dashscope-us.aliyuncs.com`
  （`service/bailian_catalog.go` FetchBailianCatalog 中）→ 与官方文档冲突，
  且会破坏"地域切换不改变价格身份"。

## D3（P2）地域串用 — CONFIRMED
- `service/bailian_catalog.go` `bailianFallbackHosts`：香港 `cn-hongkong.maas.aliyuncs.com`
  与德国/日本 `eu-central-1`/`ap-northeast-1` 均 fallback 到北京 `dashscope.aliyuncs.com`。
  官方：香港 DashScope 域名是 `cn-hongkong.dashscope.aliyuncs.com`，德国/日本**无** DashScope 域名。
  → 这些地域目录拉取会打到北京域名，价格/币种身份错乱。
- `service/bailian_provider.go` `ParseBailianWorkspace` 未识别 `cn-hongkong.dashscope.aliyuncs.com`
  → 该官方域名被判为未知地域。
- `web/.../bailian-channel-panel.tsx` 并发版本 `parseWorkspaceBase` 对未知 host 已返回
  `unspecified`（此项已修好），但 region 表由后端下发，需与 D2 一起纠正。

## D4（P2）自定义 Endpoint 安全 — CONFIRMED
- `service/upstream_host.go:230-251` `isBlockedUpstreamHost` 明确注释"Private ranges stay usable"，
  允许 RFC1918 私网地址；仅屏蔽 metadata/link-local/unspecified/multicast。
- 无区分"官方预设/管理员自定义/内网自托管"三类 endpoint；无显式自托管授权开关。
- `validateUpstreamRedirect` 每次重定向都重新调用 `validateUpstreamEndpoint`（有 DNS rebinding 检查），
  但普通自定义 endpoint 仍可指向私网；无端口限制；HTTP 未被强制禁止（仅禁降级）。

## NOT_CONFIRMED / 需真实凭证
- 各地域真实 API Key 有效性、模型发现、文本/图片/视频/音频调用、真实 usage 与计费对账：
  当前仓库无可用真实百炼凭证证据 → BLOCKED（不得伪造）。
