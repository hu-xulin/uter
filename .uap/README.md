# UAP 1.1.0 — Uter Autonomous Engineering Platform

UAP 是 Uter 仓库内部**唯一**的自主 AI 工程治理与执行系统。它不是一个文档集合：规范层、
配置层、运行时层、执行引擎层、验证层、证据层都是真实存在、可以启动、可以执行任务、
可以独立判定结果的代码。

- 版本：见 `.uap/VERSION`
- 规范索引：`.uap/SPECIFICATION-INDEX.md`
- 机器配置：`.uap/config/*.yaml`（7 份）
- 系统入口：仓库根 `AGENTS.md` / `CLAUDE.md`（顶部 UAP Entry Point，原有项目约定完整保留）
- 命令入口：`./uap <command>` 或 `node .uap/bin/uap.mjs <command>`

## 1. 分层

| 层 | 位置 | 职责 |
| --- | --- | --- |
| 规范层 | `.uap/{core,product,architecture,agents,development,quality,security,cross-platform,delivery,evolution}/` | 36 份独立规范，定义工程规则 |
| 配置层 | `.uap/config/` | 把规则映射到机器可解析的执行器 / 验证器 / Agent / 权限 / 工作流 |
| 运行时层 | `.uap/runtime/` | 10 个可测试组件：调度、任务、状态机、事件、资源、恢复、Agent、证据、策略、编排 |
| 执行引擎层 | `.uap/engines/` | 10 个真实工程引擎（产品、架构、开发、审查、测试、修复、安全、跨平台、交付、知识） |
| 验证层 | `.uap/validators/` | 36 个注册验证器，独立于执行器判定结果 |
| 证据层 | `.uap/evidence/` `.uap/state/` `.uap/reports/` | 正式证据不可覆盖；运行时证据滚动存放；统一报告 `uap-report.json` |

## 2. 快速开始

```bash
./uap status              # 平台状态（真实读取状态与证据）
./uap doctor              # 启动 Runtime 并对 10 个组件做真实健康检查
./uap audit               # 对 Uter 全项目扫描，生成 DEFECT-REGISTRY.json
./uap validate            # 执行全部 35 个验证器
./uap validate --all      # 验证器 + 7 份配置 + 2 份入口 + 执行器覆盖率
./uap test                # 运行 UAP 自身测试
./uap test --all          # UAP 测试 + Uter 真实门禁（Go / Bun / 构建）
./uap task list           # 列出持久化任务
./uap task run <task-id>  # 执行任务
./uap task resume <id>    # 从磁盘状态恢复任务
./uap repair              # 有界自动修复闭环（沙箱）
./uap build               # 全量门禁与产物验证
./uap release check       # 发布前检查（生产操作一律 BLOCKED）
./uap report              # 生成全部规定报告
./uap hygiene             # 文件清单 / 重复 / 净增长门禁，写入 uap-report.json
./uap hygiene --prune     # 按保留策略清理运行时证据、修复账本与沙箱备份
./uap parallel health     # 多 AI 并行开发隔离 + 测试调度自检（16 项真实检查）
./uap parallel session create <id>   # 为当前 AI 窗口创建独立 worktree
./uap parallel conflict scan         # 文件级 + 共享面冲突扫描
./uap parallel impact                # 按变更计算应执行的测试范围
./uap parallel test submit/run       # 隔离测试任务的排队、去重与资源感知执行
./uap parallel integrate check       # 集成门禁（只读，不做合并）
```

所有命令返回真实退出码：`0` 成功，`1` 存在失败，`2` 环境不满足或被阻断。

### 2.1 证据与文件生命周期（强制）

UAP 的证据分两类，**普通执行不再增加永久文件**：

| 类别 | 位置 | 是否入 Git | 生命周期 |
| --- | --- | --- | --- |
| 正式证据 | `.uap/evidence/` | 是 | 只由 `record({ retain: true })` 或 `final_acceptance` / `acceptance_batch` / `release_evidence` / `security_event` / `defect_repair_attestation` 写入；不可覆盖、不自动清理 |
| 运行时证据 | `.uap/state/runtime-evidence/<execution_id>.jsonl` | 否 | 每次执行一个滚动文件，由 `uap hygiene --prune` 按保留天数清理 |

其他约束：

- `events.jsonl`、`policy-audit.jsonl` 达到 2 MB 自动轮转，仅保留最近 2000 条。
- `tasks.json` 只保留非终态任务与最近 500 个终态任务；`TEST-RUNS.json` 保留最近 100 次运行。
- 编排日志 `.uap/reports/UAP-FINAL-REMEDIATION-LOGS/`、修复账本、沙箱备份、运行证据全部在 `.gitignore` 中。
- 正式报告统一为 `uap-report.json`（结构化）与可选的 `uap-summary.md`；不再为每个 Phase / Requirement / 检查器生成独立永久报告。
- 门禁：普通执行的永久文件净增长目标为 0；重复文件、被跟踪的临时文件由 `uap hygiene` 判 FAIL。
命令执行会写入 `.uap/evidence/` 证据与 `.uap/state/events.jsonl` 事件流。

## 2.4 修复缺陷的铁律（用户 2026-12-01 明确要求，全平台强制）

**先定位真正的根因，再一次性彻底修复；禁止只修症状、禁止「发现一个补一个」的补丁式修复、禁止同类问题再次出现。**

判定彻底修复的最低标准（缺一不可，见 UAP-05-003）：

1. 能说清根因链：触发条件 → 具体缺陷 → 为什么现有门禁没拦住；
2. 修复覆盖同类全部实例，而非仅当次报错处；
3. 修补产生问题的源头（生成器 / 模板 / 校验器判据 / 钩子链路）；
4. 补回归测试锁住根因变体与真实例外，并验证幂等；
5. 跑全量门禁并报告命令、退出码、失败数与未解决项。

无法安全彻底修复时停下并标 `BLOCKED`，不得以局部补丁冒充完成；任何 executor 与编排器均不得绕过。

**接到问题报告必须全 Uter 同类排查（用户 2026-12-02 明确要求，强制）**：用户不可能逐个截图或点名，报告某一处（卡片 / 组件 / 页面 / 接口 / 配置项）有问题时，必须先按同类实例维度检索全仓，枚举所有同类卡片、组件、页面、调用点与数据源，逐项核对是否命中同一根因，再统一修复。禁止只修被点名的一处；交付报告必须列出同类实例总数、每项状态与是否同源。该要求与本节「一次性彻底修复」是同一铁律：前者约束修复范围，本条约束接报后的排查面。

## 2.5 编排器使用纪律（强制，见 AGENTS.md §5）

全量编排链（`final-remediation-run.mjs`、`uap test --all`、`uap validate --all`、
`uap build`、`verify-visual`、隔离栈 E2E/visual）是**里程碑门禁**，不是逐改动门禁。
它从不是 git hook，禁止进入提交循环。

- 逐改动验收使用轻量门禁 + 定向测试（`AGENTS.md` §2：Go `gofmt`/`go vet`/`go test`；
  `web/` 下 `bun run typecheck|lint|test|lint:design:strict|copyright:check|build:check`；
  覆盖该改动的单条 E2E/visual spec）。轻量门禁通过即可提交，不得为等待全量编排而延迟提交。
- 编排器只在显式里程碑（发布候选、验收评审）或用户点名时运行。它会串行跑
  build + self-tests + validators + 隔离栈 E2E/visual（10 分钟以上），并重写数百份
  evidence/report/state 文件。
- **禁止轮询、等待或重跑卡住的编排器**。若在编排层失败（批次漂移、HEAD 陈旧、
  `--no-stack` 模式），停止它，上报代码级门禁证据，继续提交。编排层失败不等于代码回归。
- 每次编排器运行后，须在同一任务内清理其运行时产物：删除时间戳批次证据
  `UAP-EV-<timestamp>-*`、`UAP-EV-TEST-*`、`UAP-RREPAIR-*`、`repair-sandbox/backups/`，
  只保留被受跟踪测试强引用或验收批次所需的证据。这些运行时产物绝不进入提交。
- 一致的证据批次不等于 PASS；BLOCKED / NOT_VERIFIED 是诚实状态。权威的逐改动结论
  是实际执行的轻量门禁与定向测试。

## 3. 三个必须分开的验收结论

UAP 明确拒绝用一层的证据替代另一层：

1. **规范完整性** — 证据来自 `registryIntegrity()` 与 `SPECIFICATION-REGISTRY-REPORT.md`。
   文件存在 ≠ 规范已实施。
2. **UAP 实际运行能力** — 证据来自 `uap doctor`、Runtime 18 类自身测试、任务 DAG / 中断恢复 /
   端到端工作流的真实运行记录。
   规范写得好 ≠ Runtime 能跑。
3. **Uter 真实合规性** — 证据来自全项目扫描、缺陷注册表、真实项目门禁的退出码与业务专项验证。
   UAP 能跑 ≠ Uter 已合规。

## 4. 安全边界

默认 `deny`。生产读写、生产部署、真实支付、真实退款、密钥导出、强制推送、建/切分支、
破坏性 Git 操作、关闭质量门禁、删测试造 PASS 全部被 `permission-policy.yaml` 拒绝，
并由 `.uap/runtime/policy-engine/index.mjs` 在动作前 fail-closed 检查。
资金验证一律 `simulated_only`，需要生产授权的事项如实记为 `BLOCKED`。

## 5. 独立性

UAP 不依赖 AES / UAES / `docs/ai-specs` / `uaes/standards`（该体系已于 2026-11-12 退役）。
运行时不读取任何外部治理平台的注册表、执行器或审批结果。
`registryIntegrity()` 有一项专门检查：7 份配置中不得出现对已退役体系的运行时引用。

## 6. 当前设计系统

- 当前设计系统事实来源：`docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md`、`TOKEN-MANIFEST.json`、`UDS-8.0.0-FINAL-IMPLEMENTATION-AND-ACCEPTANCE-REPORT.md` 与 `SHOWCASE-8.0.0.html`。
- UDS 8.0.0 当前为 `ACCEPTANCE_READY`、`accepted=false`；不得将其表述为用户已接受。
- UDS 8.0.0 是唯一设计规范与 Token 真源；旧版本及其兼容层、决策记录与证据文件已全部删除，不得重建。
- 任何历史 UAP 验收报告均不代表当前 HEAD。只有本次执行重新生成、包含唯一 requirement ID、精确证据引用、HEAD/工作树指纹和显式 BLOCKED/NOT_VERIFIED 项的报告才可用于当前验收。

## 7. 状态口径

`NOT_BUILT` / `PARTIALLY_BUILT` / `IMPLEMENTED_NOT_VERIFIED` / `PARTIALLY_VERIFIED` /
`FULLY_VERIFIED` / `FULLY_OPERATIONAL` / `BLOCKED` / `FAILED`。

`FULLY_OPERATIONAL` 只在 Runtime 真实启动、端到端任务、恢复演练与全量验证都有证据时使用；
未跑过的验证一律写 `NOT_EXECUTED`，不得写成 PASS。
