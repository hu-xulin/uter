# Uter 全面测试用例矩阵（2026-12-12）

> 分类：验证报告（UAP-09-003）。目录：`reports/`。保留期：30 天（到 2027-01-11）。
> 用途：本次「全面测试」的执行清单，逐用例记录命令、退出码与结果，供复核。
> 语言：中文（按 AGENTS.md，`.md` 文档仅中文）。
> 项目名：仅使用 `Uter` / `uter`（拼写门禁 `scripts/check-project-spelling.mjs`）。

## 1. 范围与原则

### 1.1 覆盖分层

| 层 | 范围 | 用例组 |
|---|---|---|
| L1 静态门禁 | Go 格式/vet/拼写、前端 typecheck/lint/设计令牌/版权/i18n | TC-STAT-* |
| L2 Go 单元测试 | 主模块（约 991 个 `_test.go` 中的主模块部分）、relaykit（38）、tokenkit（2） | TC-GO-* |
| L3 前端单元测试 | Vitest 全量（585 个测试文件） | TC-WEB-* |
| L4 边界值专项 | 配额饱和/无符号溢出/max_tokens/渠道 id 空间/定价零负/金额取整 | TC-BOUND-* |
| L5 异常流与 fail-closed | 鉴权/越权/安全验证/fail-closed/双表隔离/上游错 | TC-EXC-* |
| L6 全量门禁 | verify-all.sh 全量（含 build、文档产物、定价链路） | TC-GATE-* |
| L7 缺陷闭环 | 发现 bug 的根因修复与回归 | TC-FIX-* |

### 1.2 执行原则

1. **真实执行**：每条用例必须给出可复制命令与实际退出码；未执行标注 `NOT_EXECUTED`，不得写 PASS。
2. **不删测试、不放宽断言**：失败用例定位根因后修复源码；不得删测试或改断言造绿。
3. **并发 WIP 保护**：工作区已有大量未提交改动（本次开始时 `git status --short` 记录），本测试不修改源码；如需修复，仅改缺陷相关文件并在报告中逐项列明。
4. **状态口径**：使用 AGENTS.md §7 定义的状态（`FULLY_VERIFIED` / `PARTIALLY_VERIFIED` / `BLOCKED` / `FAILED` 等）。
5. **资金安全**：支付/退款一律模拟，不连生产库、不真实动账。

### 1.3 基线快照

- 分支：`main`（单分支模式，不建分支）。
- HEAD：`80059f881`（执行前记录）。
- 工作区：开始时 60+ 处未提交改动（并发 WIP），测试期间不清理、不暂存、不提交。

---

## 2. L1 静态门禁用例（TC-STAT-*）

| 用例 ID | 用例名称 | 命令 | 预期 | 边界/异常点 |
|---|---|---|---|---|
| TC-STAT-01 | Go 格式 | `gofmt -l .`（排除 vendor） | 输出为空，exit 0 | 新增/修改的 Go 文件必须 gofmt |
| TC-STAT-02 | Go vet 主模块 | `GOWORK=off go vet ./...` | exit 0 | vet 静态缺陷 |
| TC-STAT-03 | Go vet relaykit | `cd relaykit && GOWORK=off go vet ./...` | exit 0 | 模块独立性 |
| TC-STAT-04 | Go vet tokenkit | `cd tokenkit && GOWORK=off go vet ./...` | exit 0 | 模块独立性 |
| TC-STAT-05 | 项目名拼写 | `bun scripts/check-project-spelling.mjs` | exit 0，无多 t 拼写 | 自然语言/代码/UI/提交信息 |
| TC-STAT-06 | 前端类型检查 | `cd web && bun run typecheck` | exit 0 | tsgo -b 类型错误 |
| TC-STAT-07 | 前端 lint+i18n | `cd web && bun run lint` | exit 0 | oxlint + lobe-icon 扩展名 + i18n 七语齐全 |
| TC-STAT-08 | i18n 键一致性 | `cd web && bun run i18n:check` | exit 0 | 七份 locale 键对齐 |
| TC-STAT-09 | 设计令牌 strict | `cd web && bun run lint:design:strict` | exit 0 | T1–T18 门禁、ALLOWLIST 空 |
| TC-STAT-10 | 版权头 | `cd web && bun run copyright:check` | exit 0 | 版权头合规 |
| TC-STAT-11 | 前端格式 | `cd web && bun run format:check` | exit 0 | oxfmt 格式 |
| TC-STAT-12 | 设计展示页数据链 | `cd web && bun run design:showcase:check` | exit 0 | 规范↔真源↔展示页一致 |
| TC-STAT-13 | lobe 图标扩展名 | `cd web && bun run check:lobe-icons` | exit 0 | 恒 `.mjs`，无 `.js` |

---

## 3. L2 Go 单元测试用例（TC-GO-*）

| 用例 ID | 用例名称 | 命令 | 预期 | 边界/异常点 |
|---|---|---|---|---|
| TC-GO-01 | 主模块全量单测 | `GOWORK=off go test ./... -count=1` | 全包 PASS，exit 0 | 记录失败包/用例名 |
| TC-GO-02 | relaykit 全量单测 | `cd relaykit && GOWORK=off go test ./... -count=1` | PASS | 模块独立可测 |
| TC-GO-03 | tokenkit 全量单测 | `cd tokenkit && GOWORK=off go test ./... -count=1` | PASS | 模块独立可测 |
| TC-GO-04 | make test 汇总 | `make test` | 三模块均 PASS | 与 01–03 交叉验证 |
| TC-GO-05 | 竞态检测（关键包） | `GOWORK=off go test -race ./service/... ./model/... -count=1` | 无 data race | 并发计费/缓存竞态（如超时可标注部分执行） |

> 注：TC-GO-01/04 有重叠，01 用 `-count=1` 禁用缓存确保真实执行；04 为仓库标准入口交叉验证。

---

## 4. L3 前端单元测试用例（TC-WEB-*）

| 用例 ID | 用例名称 | 命令 | 预期 | 边界/异常点 |
|---|---|---|---|---|
| TC-WEB-01 | Vitest 全量 | `cd web && bun run test` | 全 PASS，exit 0 | 记录失败测试文件与用例名 |
| TC-WEB-02 | 定价域定向 | `cd web && bunx vitest run src/features/pricing` | PASS | 渠道视图/角标/六价 |
| TC-WEB-03 | 渠道域定向 | `cd web && bunx vitest run src/features/channels` | PASS | 创建向导/字段矩阵 |
| TC-WEB-04 | 设计系统守卫 | `cd web && bunx vitest run src/design-system/__tests__` | exit 0 | 字号/圆角/令牌 |

---

## 3. L4 边界值专项用例（TC-BOUND-*）

| 用例 ID | 用例名称 | 命令/方法 | 预期 | 验证的边界 |
|---|---|---|---|---|
| TC-BOUND-01 | 配额饱和与舍入 | `GOWORK=off go test ./common -run 'TestQuota' -count=1 -v` | 全 PASS | `QuotaFromFloat`/`QuotaRound`/`QuotaFromDecimal` 饱和、NaN、Inf、int32 边界、负值与零 |
| TC-BOUND-02 | 无符号 JSON 溢出 | `GOWORK=off go test ./relay/helper ./relay/... -run 'Overflow\|Uint\|MaxTokens' -count=1` | 全 PASS | `*uint` 接收超大数包裹负值、`max_tokens` 上限 |
| TC-STAT-02 补充 | 图片生成参数边界 | `GOWORK=off go test ./relay/helper -run 'Image' -count=1` | exit 0 | `Extra["parameters"]` passthrough 的乘数边界 |
| TC-BOUND-03 | 定价零值与负值 | `GOWORK=off go test ./service ./model ./controller -run 'Pricing|Price|Ratio|Quota' -count=1` | exit 0 | `AddOtherRatio` 拒绝非正/NaN/Inf，零价触发免费逻辑 |
| TC-BOUND-04 | 渠道 id 空间 | `GOWORK=off go test ./model ./service ./controller -run 'ChannelSettingID|Isolation|ChannelID' -count=1` | exit 0 | id≥2000 走 channel_settings，id<2000 走 channels，不越界 |
| TC-BOUND-05 | 支付金额与取整 | `GOWORK=off go test ./controller -run 'Topup|Payment|Amount' -count=1` | exit 0 | `toPayAmount` 禁 Math.floor、TOPAY 精度、取整边界 |

---

## 4. L5 异常流与 fail-closed 用例（TC-EXC-*）

| 用例 ID | 用例名称 | 命令 | 预期 | 异常路径 |
|---|---|---|---|---|
| TC-EXC-01 | 安全验证与密钥揭示 | `GOWORK=off go test ./service -run 'SecurityVerification|SecureVerification' -count=1` | exit 0 | proof 过期/重放/context mismatch、scope 绑定 |
| TC-EXC-02 | 支付回调安全矩阵 | `GOWORK=off go test ./controller -run 'Callback|Webhook|Verify' -count=1` | exit 0 | 签名错/验签失败/重复回调/金额不符 |
| TC-EXC-03 | 鉴权与权限 | `GOWORK=off go test ./middleware ./service/authz -count=1` | exit 0 | RootAuth（role=100）、Casbin 越权拒绝 |
| TC-EXC-04 | 渠道 fail-closed | `GOWORK=off go test ./service ./model -run 'FailClosed|NotFound|Invalid|Reject' -count=1` | exit 0 | 未知渠道/provider 拒绝，不回落通用兜底 |
| TC-EXC-05 | 上游监控密钥守卫 | `GOWORK=off go test ./service -run 'MonitorSecret|GeneratedSecret' -count=1` | exit 0 | 空/掩码/占位密钥 fail-closed，禁代码生成密钥 |
| TC-EXC-06 | 资金链路并发 | `GOWORK=off go test ./service -run 'Concurrent|Race|Atomic' -count=1` | exit 0 | quota CAS 原子性、失败释放抢占并回改 |

---

## 5. L6 全量门禁用例（TC-GATE-*）

| 用例 ID | 用例名称 | 命令 | 预期 | 说明 |
|---|---|---|---|---|
| TC-GATE-01 | 全量门禁 | `./scripts/verify-all.sh` | exit 0，通过/失败/跳过统计 | 含 build:check、文档产物、定价链路；任何 FAIL 阻断 |
| TC-GATE-02 | AI 上下文一致性 | `./scripts/verify-ai-context.sh` | exit 0 | 规则文件同步 |
| TC-GATE-03 | i18n 键完整 | `cd web && bun run i18n:check` | exit 0 | 七语言键一致 |
| TC-GATE-04 | 设计令牌 strict | `cd web && bun run lint:design:strict` | exit 0 | T1–T18 |

---

## 6. 结果记录表（执行时填写）

> 状态取值：PASS / FAIL / BLOCKED / NOT_EXECUTED。`FAIL` 必须附失败测试名与根因。

> 最终结果由验收报告 `reports/uter-full-test-acceptance-20261212.md` 汇总。以下为执行结论摘要。

| 用例 ID | 状态 | exit code | 关键结果 | 备注 |
|---|---|---|---|---|
| TC-STAT-01 gofmt | PASS | 0 | 输出空 | — |
| TC-STAT-02~04 go vet 三模块 | PASS | 0 | 全通过 | — |
| TC-STAT-05 拼写 | PASS | 0 | 通过 | — |
| TC-STAT-06 typecheck | PASS | 0 | 通过 | — |
| TC-STAT-07 lint | FAIL | 1 | 48 errors / 57 warnings | 存量（§6.1） |
| TC-STAT-08 i18n | PASS | 0 | 10423+737 键 × 7 语言 | — |
| TC-STAT-09 design strict | PASS | 0 | 通过 | — |
| TC-STAT-10 copyright | PASS | 0 | 通过 | — |
| TC-STAT-11 format | FAIL | 1 | 255 文件 | 存量（§6.1） |
| TC-STAT-12 showcase | PASS | 0 | 通过 | — |
| TC-STAT-13 lobe-icons | PASS | 0 | 通过 | — |
| TC-GO-01 主模块全量 | 初次 FAIL→最终 PASS | 初次 7 失败→make test 0 | 2 真实缺陷已修（§4.1、§4.3），5 flaky（§4.4） | — |
| TC-GO-02 relaykit | PASS | 0 | 全 ok | — |
| TC-GO-03 tokenkit | PASS | 0 | 全 ok | — |
| TC-GO-04 make test | PASS | 0 | 三模块全绿 | — |
| TC-WEB-01 Vitest 全量 | PARTIAL | 1 | 582/589 文件，5782/5809 用例 | 26 flaky/已修，1 存量无效断言（§6.2） |
| TC-BOUND-01~05 | PASS | 0 | 全部通过 | — |
| TC-EXC-01~06 | PASS | 0 | 全部通过 | — |
| TC-GATE-01 verify-all 全量 | NOT_EXECUTED | — | 并发会话冲突，改跑 --quick | 见 TC-GATE-01Q |
| TC-GATE-01Q verify-all --quick | PARTIAL | 1 | 9 PASS / 3 FAIL / 4 SKIP | 3 FAIL 均存量（§6） |
| TC-GATE-02 AI 上下文 | PASS | 0 | 通过 | — |
| TC-GATE-03 i18n | PASS | 0 | 通过 | — |
| TC-GATE-04 design strict | PASS | 0 | 通过 | — |
