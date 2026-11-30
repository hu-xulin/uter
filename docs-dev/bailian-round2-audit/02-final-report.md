# 百炼渠道第二轮缺陷修复与生产验收 — 最终报告

## 1. Git 基线 — PASS
- HEAD：`7fa93336bf7005be066fcc12d76b2ced8fd4a535`，分支 `main`（未建分支、未切工作区、未重置）。
- 审计前证据：`00-baseline-evidence.md`；缺陷清单：`01-confirmed-defects.md`。
- 并发会话：12:16–12:23 有会话改同一批百炼 P1/P2 文件；经用户明确授权接手，接手快照存 `/tmp/*.handover.*`，未丢弃其改动、未删任何用户修改或数据库备份。

## 2. 已确认缺陷 — PASS
- D1 P1 状态误报：全局单 key `BailianSyncStatus` 串用；`FinishedAt` 无条件写；前端仅凭 `finished_at` 显示 Synced。
- D2 P2 美国 Endpoint：官方文档（help.aliyun.com/regions 与 usa-virginia-global，2026-11-30/10-13）确认美国有 `{WorkspaceId}.us-east-1.maas.aliyuncs.com` 专属域名，`dashscope-us.aliyuncs.com` 为存量兼容域名；并发会话实现与此冲突。
- D3 P2 地域串用：香港/德国/日本 fallback 到北京 DashScope；香港官方 `cn-hongkong.dashscope.aliyuncs.com` 未识别。
- D4 P2 自定义 Endpoint 安全：普通自定义允许私网、HTTP、任意端口，无分级授权。

## 3. 修复文件及行号 — PASS
P1：
- `service/bailian_provider.go:2319-2478` 渠道隔离 key、状态推导 `DeriveBailianSyncState`、鉴权分类、终态才写 FinishedAt。
- `controller/bailian_catalog.go:389-403` 状态接口按 `channel_id` 读取；`:497` 创建同步 defer 用步骤推导状态。
- `web/src/features/channels/api.ts:1055` 状态请求带 channel_id；`bailian-channel-panel.tsx:176-181/243-299` 渠道隔离 queryKey、状态优先于 finished_at、鉴权文案、partial 优先。
- 测试：`service/bailian_round2_status_test.go`、`web/.../__tests__/bailian-channel-panel-status.test.tsx`。

P2：
- `service/bailian_provider.go:42-77/84-137` 官方六地域表、美国回归 workspace 专属域名、香港/美国 DashScope 兼容域名识别、未知地域 unspecified。
- `service/bailian_catalog.go:105-122`（未知 base fail-closed 不默认北京）、`:318-336`（fallback 不跨地域）。
- `web/.../bailian-channel-panel.tsx:56-110` 后端下发地域表 + 离线回退一致、legacy DashScope 域名归位。
- 测试：`service/bailian_round2_region_security_test.go`。

P4：
- `service/upstream_host.go:17-92` `BailianAllowPrivateEndpoints` 显式授权、`validateBailianCustomEndpoint` 三分类、私网/IPv6/端口/HTTPS 校验；既有 `:249-388` DNS 重绑定、每次重定向重验、超时、同 host 不降级保持不变。
- `service/bailian_catalog.go:143-148` 百炼目录入口改用强化校验。

## 4. 修复前后差异 — PASS
- 前：`finished_at` 存在即 Synced，失败/部分成功被伪装；所有渠道共享一个状态行；美国固定无 workspace 域名；香港/德国/日本 fallback 北京；自定义 endpoint 可指向私网/HTTP/任意端口。
- 后：五态（PENDING/RUNNING/SUCCESS/PARTIAL_SUCCESS/FAILED）+ 失败步骤/原因；模型成功价格失败显示 PARTIAL_SUCCESS；401/403/无效 key 显示明确鉴权错误；状态按渠道隔离；六地域官方域名统一；未知地域 fail-closed；自定义 endpoint 默认仅公网 HTTPS + 白名单端口，自托管需显式授权且仍禁元数据/DNS 重绑定。

## 5. 测试结果 — 见下节逐条（含真实退出码）

## 6. 真实调用结果 — BLOCKED
无 `BAILIAN_LIVE`、无百炼 API Key 环境变量、本地 `one-api.db` 中 `type=14` 渠道数为 0。
各地域真实 API/Key 验证、模型发现、文本/图片/视频/音频调用、真实 usage、成本对账、历史账单：全部 BLOCKED。未伪造任何调用记录或 usage。

## 7. 未验证项目 — BLOCKED
- 真实凭证下的地域 API 与鉴权；真实 usage 与账单对账；价格变更前后历史账单。
- 德国/日本/香港/美国真实 endpoint 连通性（仅代码与解析级验证）。

## 8. 剩余风险 — 需关注
- 并发会话仍在本仓库活跃写入（新增 `channel_draft_catalog_gate.go`、`upstream_host_ssrf.go` 等未跟踪文件）；本任务只接手百炼 P1/P2/P4，其新增 UterRoute gate 导致 `TestPublishChannelDraftEnablesAbilitiesForPricingVisibility` 失败（非本任务引入，已如实标注 FAIL）。
- 状态存储从全局 key 迁移到渠道 key：旧全局行仅在 ChannelID 匹配时作为兼容读取，历史未带 ChannelID 的行不会显示（fail-closed，符合“不得串用”）。
- 自托管授权开关 `BailianAllowPrivateEndpoints` 是全局 option，粒度为“全部允许/全部禁止”，未按 host 白名单细分；后续可加强为 CIDR 白名单（本次未做，避免超范围）。

## 9. 生产就绪判定 — BLOCKED（不得宣告整体就绪）
理由：用户明确“未完成真实计费对账，不得宣告整体生产就绪”。真实调用与成本对账全部 BLOCKED；且 controller 有一项并发会话引入的 FAIL。代码级 P1/P2/P4 修复与自动化测试 PASS，可进入“待真实凭证验收”阶段，但不是生产就绪。
