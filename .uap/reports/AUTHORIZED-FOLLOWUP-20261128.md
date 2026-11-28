# 授权跟进执行报告（2026-11-28）

## 范围与原则

用户授权的两批事项：

1. UAP 410 条需求独立断言、视觉差异裁决、支付沙箱、注册用户、三库矩阵。
2. 适配器 `TODO implement me` 与 `count_tokens` 路由。

执行原则：真实执行、真实断言、失败留痕；不得用共享证据、静态存在性、`test.skip` 或放宽阈值伪装 PASS。除本次授权范围外，不重启/杀死用户进程，不写生产库，不创建生产账号。

## 1. `count_tokens` 路由

- 状态：PASS
- 文件：`router/relay-router.go`、`router/relay_router_test.go`
- 变更：恢复 `POST /v1/messages/count_tokens` 注册。
- 验证：先红后绿；`GOWORK=off go test ./router -count=1` 通过。
- 遗留：无。

## 2. 适配器 `ConvertClaudeRequest`

- 状态：PASS（真实 panic 已消除）
- 文件：`relay/channel/claude_convert_contract_test.go` 及 11 个 `relay/channel/*/adaptor.go`。
- 变更：
  - `cloudflare`、`mistral` 委派 `openai.Adaptor{}`。
  - `cohere`、`baidu`、`mokaai`、`xunfei`、`tencent`、`zhipu`、`jina`、`dify`、`palm` 返回明确错误。
- 验证：`GOWORK=off go test ./relay/channel -run TestClaudeConvertContractNeverPanics -count=1` 通过。
- 说明：剩余 `TODO implement me` 是可选能力的 fail-closed 返回，不是 panic/错误请求路径；未盲目实现。

## 3. UAP 需求独立断言

- 状态：PARTIAL
- 文件：`.uap/tools/requirement-behavior-suite.mjs`
- 已修：诚实性测试“矩阵完整性”用例本身 10/10 真实通过，但行为套件的期望名称写错，导致 `UAP-00-001-REQ-010` 没有 PASS 行；已改为实际测试名。
- 验证：
  - 行为套件：123 次尝试 / 123 条真实 `REQ_ASSERT PASS` / 0 未断言，退出码 0。
  - 状态重算：538 条需求，`VERIFIED=129`、`NOT_VERIFIED=409`，独立验证器 PASS，退出码 0。
- 未解决：409 条全部为 `IMPLEMENTED`，但 `PROBE_SHARED_EVIDENCE`、`behavior_assertions=0`、`evidence_refs=0`。这些需求没有独立真实行为断言，不能复用同一套件、静态存在性或别名断言转 VERIFIED；保持 `NOT_VERIFIED`，不伪造。
- 模块分布（前 5）：UAP-09-002 18、UAP-01-002 17、UAP-04-001 17、UAP-05-003 17、UAP-06-001 17。
- 下一步：按规范模块逐条补 409 个独立、真实可观测的行为断言，并为每条产出唯一证据；纯文档/治理性陈述若无可执行语义，须走 `NOT_APPLICABLE` 审批或保留 `NOT_VERIFIED`，不得伪转 VERIFIED。

## 4. 视觉差异裁决与基线重冻结

- 状态：PASS
- 文件：11 张 `web/e2e/visual/public.spec.ts-snapshots/*.png`、`docs/design-system/audit/VISUAL-DIFF-FREEZE-DECISION-20261128.md`
- 裁决：14 项 diff 均为文字/链接/表格着色变化，无结构性回归；接受为新基线，未放宽阈值。
- 验证：
  - `--update-snapshots`：26 passed，退出码 0。
  - 无更新复验两次均为 25 passed / 1 failed，失败是 `:3000` PID 从 77629 变为 92315 导致的 `ERR_CONNECTION_REFUSED`，不是像素差异。
  - `--retries=1` 复验：26 passed，退出码 0。
- 遗留：本机 `:3000` 由外部进程托管；未重启或杀死该服务。

## 5. 支付沙箱

- 状态：本地沙箱 PASS；真实 provider sandbox BLOCKED
- 验证：`GOWORK=off go test ./service/paymentsandbox/ -count=1 -v`，21 项 PASS，退出码 0。
- 真实调用阻断：仓库无真实 provider sandbox 凭据/可达端点；`ValidateConfig` 明确拒绝真实商户凭据和无凭据的 provider 模式，测试 `TestProviderSandboxAvailabilityProbe`、`TestGatewayVerificationNeverFaked` 均以 fail-closed 通过。
- 结论：不伪造真实扣款/退款/网关验证；真实 provider sandbox 仍需外部凭据与端点。

## 6. 注册用户 E2E

- 状态：PASS（仅隔离栈副本）
- 执行：只在 `:3100` 与 `/tmp/uter-phase2/one-api.db` 副本上临时开启 `RegisterEnabled`/`PasswordRegisterEnabled`，临时提升测试账号角色，创建一次性用户并完成登录。
- 清理：关闭两个开关、还原角色、删除测试用户；`OPTIONS_RESTORED PASS`、`ROLE_RESTORED PASS`、`USER_CLEANUP PASS`，退出码 0。
- 首次失败：一次性用户名超过 20 字符，触发产品校验；缩短后真实注册与登录通过，属于夹具修正，不是产品缺陷。
- 生产影响：无。生产 `:3000` 与 `one-api.db` 未写入。

## 7. 三库矩阵

- 状态：PASS
- 准备：启动 Docker Desktop；只启动 `mysql`、`postgres` 容器，未启动/触碰 6379 Redis 容器。
- 验证：
  - `TestMultiDBDialectCompat`：SQLite/MySQL/PostgreSQL 均 PASS，ClickHouse 未提供 DSN 故跳过，退出码 0。
  - `GOWORK=off go test ./model/ ./controller/ -count=1` 并设置 `UTER_TEST_*`/`TEST_*` DSN：`model 26.977s`、`controller 119.610s`，退出码 0。
- 遗留：ClickHouse 作为独立日志库未在本次三库主矩阵中覆盖。

## 8. 最终门禁

- 首轮 `./scripts/verify-all.sh`：13 PASS / 1 FAIL；失败项为格式检查。
- 根因：已跟踪文件 `web/src/features/channels/lib/official-price-display.ts` 在提交时未格式化；只做 oxfmt 排版修复，无逻辑变化。
- 最终 `./scripts/verify-all.sh`：14 PASS / 0 FAIL / 0 SKIP，退出码 0。Go 测试 290s、vitest 597s、安全扫描 169s。

## 9. 本次提交边界

纳入提交：本次授权范围内的源码、测试、视觉快照、裁决报告、UAP 报告产物与本文件；另含第 8 节所述的纯格式修复。
排除：数据库备份、`one-api.db*`、`web/node_modules/.vitest-cache.tmp-*`、`.uap/state/*`、`.uap/evidence/*`、并发会话产生的定价展示改动（`controller/channel_model_pricing.go`、`controller/channel_pricing_display_enrich*.go`、两个 channels 前端组件）、`VERSION`。
