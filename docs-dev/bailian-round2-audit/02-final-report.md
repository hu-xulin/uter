# 百炼渠道第二轮缺陷修复与生产验收 — 最终报告

## 1. Git 基线 — PASS
- 修复起点 HEAD：`7fa93336bf7005be066fcc12d76b2ced8fd4a535`，分支 `main`（未建分支、未切工作区、未重置）。
- 本轮收口时 HEAD：`073e7d2c6d9e94d5625bdd59ed210f9a0f8f9996`，分支 `main`。并发会话在修复期间产生两次提交（`6cc43672`、`073e7d2c`），其中包含本任务修复文件；本次任务自身未执行 `git add` 或 `git commit`。本轮 lint 修复与本报告更新仍为未提交改动。
- 审计前证据：`00-baseline-evidence.md`；缺陷清单：`01-confirmed-defects.md`。
- 并发会话：12:16–12:23 有会话改同一批百炼 P1/P2 文件；经用户明确授权接手，接手快照存 `/tmp/*.handover.*`，未丢弃其改动、未删任何用户修改或数据库备份。

## 2. 已确认缺陷 — PASS
- D1 P1 状态误报：全局单 key `BailianSyncStatus` 串用；`FinishedAt` 无条件写；前端仅凭 `finished_at` 显示 Synced。
- D2 P2 美国 Endpoint：官方文档（help.aliyun.com/regions 与 usa-virginia-global，2026-11-30/10-13）确认美国有 `{WorkspaceId}.us-east-1.maas.aliyuncs.com` 专属域名，`dashscope-us.aliyuncs.com` 为存量兼容域名；并发会话实现与此冲突。
- D3 P2 地域串用：香港/德国/日本 fallback 到北京 DashScope；香港官方 `cn-hongkong.dashscope.aliyuncs.com` 未识别。
- D4 P2 自定义 Endpoint 安全：普通自定义允许私网、HTTP、任意端口，无分级授权。

## 3. 修复文件及行号 — PASS
P1：
- `service/bailian_provider.go:2280` 五态常量；`:2321` 渠道隔离 key；`:2348` 按渠道读取；`:2375` 鉴权失败分类；`:2394` `DeriveBailianSyncState`；终态才写 `FinishedAt`。
- `controller/bailian_catalog.go:389` 状态接口按 `channel_id` 读取；`:497-507` 创建同步 defer 用步骤推导状态并仅终态写 `FinishedAt`。
- `web/src/features/channels/api.ts` 状态请求带 `channel_id`；`bailian-channel-panel.tsx:214` 渠道隔离 queryKey、`:301-334` 状态优先于 `finished_at`、`:338-346` 鉴权文案、partial 优先；`:282-290` 定时同步状态改为普通 `if/else`，消除两处嵌套三元。
- 测试：`service/bailian_round2_status_test.go`、`web/.../__tests__/bailian-channel-panel-status.test.tsx`。

P2：
- `service/bailian_provider.go:42-77` 官方六地域表；`:84` `BailianWorkspaceBaseURL`；`:102` `ParseBailianWorkspace`；美国回归 workspace 专属域名，香港/美国 DashScope 兼容域名识别，未知地域 unspecified。
- `service/bailian_catalog.go` 未知 base fail-closed 不默认北京、fallback 不跨地域。
- `web/.../bailian-channel-panel.tsx:56` 后端下发地域表 + 离线回退一致、legacy DashScope 域名归位。
- 测试：`service/bailian_round2_region_security_test.go`。

P4：
- `service/upstream_host.go:20` `BailianAllowPrivateEndpoints`；`:24` 端口白名单；`:28` 官方 Endpoint 判定；`:39` 私网 IP 判定；`:53` `validateBailianCustomEndpoint` 三分类、私网/IPv6/端口/HTTPS 校验；既有 DNS 重绑定、每次重定向重验、超时、同 host 不降级保持不变。
- `service/bailian_catalog.go` 百炼目录入口改用强化校验。

## 4. 修复前后差异 — PASS
- 前：`finished_at` 存在即 Synced，失败/部分成功被伪装；所有渠道共享一个状态行；美国固定无 workspace 域名；香港/德国/日本 fallback 北京；自定义 endpoint 可指向私网/HTTP/任意端口。
- 后：五态（PENDING/RUNNING/SUCCESS/PARTIAL_SUCCESS/FAILED）+ 失败步骤/原因；模型成功价格失败显示 PARTIAL_SUCCESS；401/403/无效 key 显示明确鉴权错误；状态按渠道隔离；六地域官方域名统一；未知地域 fail-closed；自定义 endpoint 默认仅公网 HTTPS + 白名单端口，自托管需显式授权且仍禁元数据/DNS 重绑定。

## 5. 测试结果 — 混合结果（PASS / FAIL / BLOCKED）
- PASS `GOWORK=off go test ./service/ -count=1`：退出码 `0`，`ok github.com/uter-ai/uter/service 22.866s`。
- PASS `GOWORK=off go test ./model/ -count=1`：退出码 `0`，`ok github.com/uter-ai/uter/model 15.378s`。
- PASS `GOWORK=off go test ./controller/ -count=1`：退出码 `0`，`ok github.com/uter-ai/uter/controller 185.503s`。先前并发会话引入的 `TestPublishChannelDraftEnablesAbilitiesForPricingVisibility` 失败，在后续并发提交中已消失；本轮未修改该测试或断言。
- PASS `cd web && bun run test -- bailian channel-pricing channel-wizard`：退出码 `0`，8 个测试文件 / 84 个用例全部通过，耗时 `74.91s`。
- PASS `cd web && bun run typecheck`：退出码 `0`。
- PASS `cd web && PATH="$PWD/node_modules/.bin:$PATH" bun run lint`：退出码 `0`；0 warnings / 0 errors；i18n 7 份语言包全量通过。修复前两处 `no-nested-ternary` 已消除。
- PASS `cd web && PATH="$PWD/node_modules/.bin:$PATH" oxfmt --check src/features/channels/components/bailian-channel-panel.tsx`：退出码 `0`，目标文件单独格式检查通过。
- FAIL `cd web && bun run format:check`：退出码 `1`。独立运行列出 3 个与本任务无关的既有格式漂移文件（`src/components/password-input.tsx`、`src/components/ui/secret-input.tsx`、`src/components/ui/__tests__/visibility-toggle-aria-pressed.test.tsx`）；`verify-all.sh --quick` 运行时并发会话已修掉其中两个，仅剩 `visibility-toggle-aria-pressed.test.tsx`。本任务目标文件不在此列表，未顺手格式化无关文件。
- FAIL `bash scripts/verify-all.sh --quick`：退出码 `1`；汇总 7 PASS / 2 FAIL / 4 SKIP。PASS 项：Go embed、Go 格式、Go vet、前端类型检查、前端 lint、设计令牌 strict、版权头；FAIL 项：`design:showcase:check`（manifest 渲染结果磁盘 914862 vs 生成 915423 字符漂移）、`format:check`（见上）。
- BLOCKED 完整 `bash scripts/verify-all.sh`（非 quick）：并发会话仍在本仓库运行 `go test ./... -count=1 -timeout 1200s` 与多组 `vitest`，且此前已观察到并行 verify-all 写 `web/dist` 的冲突；为避免互相污染，未在本轮原子完成 full 模式。修复期间曾停止本次自己启动的 full verify，未停止其他会话进程。

## 6. 真实调用结果 — BLOCKED
无 `BAILIAN_LIVE`、无百炼 API Key 环境变量、本地 `one-api.db` 中 `type=14` 渠道数为 0。
各地域真实 API/Key 验证、模型发现、文本/图片/视频/音频调用、真实 usage、成本对账、历史账单：全部 BLOCKED。未伪造任何调用记录或 usage。

## 7. 未验证项目 — BLOCKED
- 真实凭证下的地域 API 与鉴权；真实 usage 与账单对账；价格变更前后历史账单。
- 德国/日本/香港/美国真实 endpoint 连通性（仅代码与解析级验证）。
- 完整 `verify-all.sh`（非 quick）因并发验证进程未原子完成；仅完成 quick 模式并如实记录 2 项外部 FAIL。

## 8. 剩余风险 — BLOCKED
- 并发会话仍在本仓库活跃写入与提交；本任务文件已被并发会话提交进 `073e7d2c`，本次未自行提交。本轮 lint 修复与报告更新仍未提交，后续合并/提交前必须重新核对 `git status`。
- `verify-all.sh --quick` 仍有 2 项与本任务无关但会阻断整体门禁的 FAIL：`design:showcase:check` 数据链漂移、`format:check` 在 `visibility-toggle-aria-pressed.test.tsx` 的格式漂移。本任务未修改这些无关文件，也未降低门禁。
- 完整 `verify-all.sh` 因并发 `go test ./...` / `vitest` 持续运行而 BLOCKED，未能原子完成。
- 状态存储从全局 key 迁移到渠道 key：旧全局行仅在 ChannelID 匹配时作为兼容读取，历史未带 ChannelID 的行不会显示（fail-closed，符合“不得串用”）。
- 自托管授权开关 `BailianAllowPrivateEndpoints` 是全局 option，粒度为“全部允许/全部禁止”，未按 host 白名单细分；后续可加强为 CIDR 白名单（本次未做，避免超范围）。

## 9. 生产就绪判定 — BLOCKED（不得宣告整体就绪）
理由：用户明确“未完成真实计费对账，不得宣告整体生产就绪”。真实调用与成本对账全部 BLOCKED；完整验证脚本未能原子完成，快速门禁仍有 2 项与本任务无关的 FAIL。代码级 P1/P2/P4 修复与自动化测试 PASS，可进入“待真实凭证验收”阶段，但不是生产就绪。
