# Uter 多 AI 并行开发隔离与测试调度 — 实施与验收报告

- 执行时间：2026-12-03 02:46 — 03:22 (CST)
- 分支：`main`（未新建分支、未切换分支）
- 会话开始 HEAD：`2853fcb9`
- 执行期间 HEAD（并发会话持续推进）：`3afda838d` → `1f6f7d85f` → `b498f5c44` → `c2bd0818e` → `3f70c084d`
- 工作区状态：执行期间存在约 2440 项他方未提交修改，全部保留，未清理、未覆盖
- 整体状态：**PARTIALLY_VERIFIED**

> 之所以不是 FULLY_VERIFIED：核心隔离/调度机制已用真实命令与真实测试验证；但「完整业务全量回归的改造前后耗时对比」未取得可比数据（执行期间工作区被并发会话持续修改，全量回归结果不可作为基线），且 `uap test --all` 的 11 项失败需要干净工作区才能复现通过。详见第 6、7 节。

---

## 1. 审计发现：现有并行开发风险清单

审计对象为真实代码与配置，非推测。

| # | 风险 | 证据 | 等级 |
|---|---|---|---|
| R1 | 无多会话工作区隔离，所有窗口直接改同一物理工作区 | `git worktree list` 仅有临时审计 worktree，无 `.ai-worktrees` | P0 |
| R2 | 无跨会话会话注册表，无法判断「谁在改什么」 | 全仓无 session/registry 实现 | P0 |
| R3 | 无冲突检测；Git 只能发现文本冲突，无法发现共享契约冲突 | 无冲突扫描入口 | P0 |
| R4 | `scripts/phase2-test-stack.sh` 使用固定端口 3100/3101/3102/6380，两个并行测试栈必然冲突 | `scripts/phase2-test-stack.sh:30-37` | P0 |
| R5 | 测试产物目录固定，多个任务会互相覆盖 | 无 run_id 维度目录 | P1 |
| R6 | 无测试指纹与去重，相同测试被反复执行 | 无 fingerprint 实现 | P1 |
| R7 | 无资源感知并发，vitest 只能靠手工 `VITEST_MAX_WORKERS` | `web/vitest.config.ts:30-38` 注释记录默认并发导致随机红 | P1 |
| R8 | 无影响范围分析，任何改动都可能触发全量回归 | 无 impact 映射 | P1 |
| R9 | 无集成门禁，无法证明「合并的是被测过的那个版本」 | 无 integrate 入口 | P1 |
| R10 | UAP `scheduler`/`resource-manager` 的锁写在 `.uap/state/locks.json`，每个 worktree 各一份，**跨窗口无效** | `.uap/runtime/resource-manager/index.mjs:8-14` | P1 |

已有且必须保留的正确实现（本次未推翻）：

- `pkg/testdb` 的「禁止测试指向运营库」静态守卫（`TestNoTestTargetsTheOperatorDatabase`）。
- `scripts/phase2-test-stack.sh` 的生产护栏（拒绝仓库内隔离目录、拒绝生产端口、只杀 pidfile 内 PID）。
- `web/vitest.config.ts` 的 worker 限流与实测注释。
- `scripts/verify-all.sh` 的统一门禁入口。

---

## 2. 实现清单

| 文件 | 类型 | 内容 |
|---|---|---|
| `.uap/runtime/parallel/session.mjs` | 新增 | 会话注册表、worktree 生命周期、主仓库根定位、跨进程锁（同步/异步双实现）、文件级+共享面冲突扫描 |
| `.uap/runtime/parallel/testenv.mjs` | 新增 | run_id、动态端口分配与归属校验、生产库 fail-closed 守卫、资源采样与并发计算、测试指纹与缓存、隔离执行器 |
| `.uap/runtime/parallel/impact.mjs` | 新增 | 影响分析、测试队列提交/去重/执行/取消、集成检查与合并计划 |
| `.uap/runtime/parallel/index.mjs` | 新增 | 统一导出、10 项能力声明、16 项真实自检 `health()` |
| `.uap/config/parallel-policy.json` | 新增 | 端口范围、受保护端口、资源阈值、分级可复用策略、敏感标签、共享面清单、影响映射、忽略规则 |
| `.uap/bin/uap.mjs` | 修改 | 新增 `parallel` 命令（17 个子命令）+ dispatch + help |
| `.uap/tests/parallel-isolation.test.mjs` | 新增 | 23 项真实测试（临时 git 仓库内运行） |
| `.uap/README.md` | 修改 | 命令列表补充 parallel |
| `.gitignore` | 修改 | 忽略 `.ai-worktrees/`、`.ai-shared/`、`.ai-test-runs/` |
| `docs-dev/parallel-development/README.md` | 新增 | 操作手册（会话、冲突、隔离、调度、门禁、红线） |

能力 → 实现映射：

| UAP 治理项 | 实现 |
|---|---|
| AI Session Registry | `session.mjs` `loadRegistry/saveRegistry`，`.ai-shared/sessions/registry.json` |
| Workspace Isolation | `createSession/releaseSession/resumeSession`，`.ai-worktrees/<id>` |
| File Conflict Detection | `scanConflicts`，`FILE_CONFLICT / IDENTICAL_CHANGE / SHARED_SURFACE_CONFLICT` |
| Test Environment Isolation | `runIsolated` + `createRunDir` + `allocatePort` + `assertDisposableDb` |
| Test Scheduler | `submitTest/runQueue/cancelTask` |
| Resource Monitoring | `sampleResources/computeConcurrency` |
| Test Deduplication | 指纹比对 + 队列内同指纹复用 |
| Test Impact Analysis | `analyzeImpact` + `impact_map` + 忽略规则 + 回退 L3 |
| Integration Gate | `integrationCheck/integrationPlan` |
| Regression Test Gate | `L3` + 绑定 HEAD 的证据判定 |

---

## 3. 关键设计决策

1. **默认 detached HEAD**。仓库有 `reference-transaction` hook 强制 main-only 分支策略，创建 `ai/<id>` 分支会被 hook 拒绝（已实测：`BLOCKED by main-only branch policy`）。不绕过治理，改用 detached worktree —— 同样具备独立 HEAD、暂存区、未提交修改。显式 `--branch` 且 hook 放行时才建分支，失败则如实降级并写入 `notes`。
2. **共享目录定位主仓库根**。worktree 内 `git rev-parse --git-common-dir` 指回主仓库 `.git`，因此注册表、端口表、缓存天然全局一致，不需要额外同步。
3. **端口/资源归属校验**。端口表记录 `pid/host/session_id/run_id`；释放时校验 `run_id`，他人登记拒绝删除；进程死亡才回收登记。
4. **绝不按名称杀进程**。超时只对本进程组 `process.kill(-pid)` 发 SIGTERM，5 秒后 SIGKILL。
5. **指纹包含工作区内容**。`git diff --binary` + 未跟踪文件逐文件哈希，避免「commit 相同但工作区不同」复用结果。
6. **只有成功结果入缓存**。`L2/L3` 与 `security/billing/payment/refund/race/concurrency` 标签一律禁止复用。

---

## 4. 真实测试证据

| 命令 | 结果 |
|---|---|
| `node --test .uap/tests/parallel-isolation.test.mjs` | **23 tests / 23 pass / 0 fail**（37.9s） |
| `./uap parallel health` | **PASS**，16 项检查全 true |
| `./uap build` | **PASS**，6/6 真实命令 exit 0，`web/dist` 真实构建 2965 文件 |
| `./uap validate --all` | 36 项：33 PASS / 2 FAIL / 1 BLOCKED（失败项见第 7 节，均非本次改动） |
| `./uap test --all` | 24 文件 / 267 tests / 256 pass / 11 fail（失败项见第 7 节） |

测试覆盖（23 项）包括：两会话独立 worktree 与独立暂存区、不同文件无冲突、同文件不同内容 `FILE_CONFLICT`、同内容 `IDENTICAL_CHANGE`、共享面命中、dirty 拒绝释放、释放互不影响、worktree 内主仓库根定位、glob 语义、端口唯一与归属校验、**同进程并发端口分配不死锁**、运营库 fail-closed、高负载并发退化、指纹随内容变化、敏感标签禁止复用、同指纹去重、未知文件回退 L3、隔离环境真实注入与端口释放、超时只杀自身进程、无证据会话 BLOCKED、dry-run 不执行、失败如实记录、成功缓存/失败不入缓存。

### 修复的真实缺陷

| 缺陷 | 根因 | 修复 |
|---|---|---|
| 冲突扫描文件名首字母丢失（`service/a.go` → `ervice/a.go`） | `git status --porcelain -z` 输出首字符是状态空格，被 `.trim()` 吃掉 | 新增 `gitRaw`（不 trim），`porcelainEntries` 改用原始输出 |
| 同进程并发分配端口死锁（15s 超时） | 同步自旋锁 `Atomics.wait` 阻塞事件循环，持锁方 `await portInUse()` 无法推进到释放 | 新增 `acquireLockFileAsync`（`setTimeout` 让出事件循环），`withLockAsync` 改用它 |
| 失败结果写入可复用缓存 | `runQueue` 只判断 `reusable`，未判断 `passed` | 改为 `passed && reusable` 才写缓存 |

---

## 5. 性能测量（真实数据，非估算）

方法：4 个等价的 2 秒隔离任务，分别在串行与 `Promise.all` 并发下执行，同一 fixture 仓库、同一策略。

| 指标 | 串行 | 并发 |
|---|---|---|
| 总耗时 | 8881 ms | 2270 ms |
| 提速 | — | **3.91×** |
| 端口唯一数 | — | 4 |
| run_id 唯一数 | — | 4 |
| 全部通过 | 是 | 是 |

这是**机制层**的真实测量，证明隔离后的测试进程可以安全并行、资源互不串用。
**未做**完整业务全量回归的改造前后对比：执行期间主工作区被并发会话持续修改，任何全量耗时都无法作为可比基线。该项标记 `NOT_VERIFIED`，不得据此宣称「全量回归提速 X%」。

---

## 6. 边界与红线验证

| 红线 | 验证方式 | 结果 |
|---|---|---|
| 不覆盖他人未提交修改 | 全程未执行 `git add/checkout/reset/stash`；2440 项他方修改保留 | 通过 |
| 不删除他人 worktree | `release` 只操作 registry 内本会话路径；实测 dirty 时返回 `DIRTY_WORKTREE` 拒绝 | 通过 |
| 不杀他人进程 | 超时仅 `process.kill(-child.pid)`；端口释放校验 run_id | 通过（单测覆盖） |
| 不碰生产库 | `assertDisposableDb` 对主仓库 `one-api.db` 抛错；单测覆盖 | 通过 |
| 不绕过 main-only 分支 hook | 默认 detached；`--branch` 被 hook 拒绝时如实降级并记录 | 通过（实测被 hook 拒绝） |
| 不降覆盖率/不伪造 PASS | 失败结果不入缓存；`runQueue` 内前序命令失败即停；集成门禁要求绑定当前 HEAD 的证据 | 通过 |

---

## 7. 未通过项与归因

### 7.1 `uap test --all` 的 11 项失败

失败项：`statusVerdict 与 FINAL-STATUS 同源`、`执行身份绑定`、`真实快照适配器`、`worktree 指纹绑定真实文件内容`、`从真实追踪矩阵构造要求与规范`、`WIP 保护（ENOENT）`、`缺陷不成立时 fail-closed（ENOENT）`、`有界重试（ENOENT）`、`真实修复产物（ENOENT）`、`独立复核脚本与修复账本（ENOENT）`、`Phase 2 安全负向测试`。

**归因证据**：用本工具创建干净 worktree（`git status --porcelain` = 0 行）后，在**同一 HEAD** 上重跑其中 6 个失败文件：

| 测试文件 | 主工作区（2440 项未提交修改） | 干净 worktree |
|---|---|---|
| `status-consistency.test.mjs` | 失败 | 通过 |
| `execution-lifecycle.test.mjs` | 失败 | 通过 |
| `worktree-fingerprint-exclusions.test.mjs` | 失败 | 通过 |
| `real-code-repair-boundaries.test.mjs` | 失败 | 通过 |
| `independent-repair-review.test.mjs` | 失败 | 通过 |
| `requirement-behavior-suite.test.mjs` | 失败 | 通过 |
| 合计 | — | **41 tests / 41 pass / 0 fail** |

结论：失败由「并发会话持续提交 + 工作区大量未提交修改」导致的执行身份漂移与指纹不稳定引起，**非本次改动引入**。这恰好是本次改造要解决的问题：每个会话应在自己的干净 worktree 内跑测试。

### 7.2 `uap validate --all` 的 3 项

| 验证器 | 状态 | 归因 |
|---|---|---|
| `quality.qe_validation_integrity` | FAIL | QE 报告绑定旧 execution（`UAP-EXEC-20261202114655` / 批次 `20261202144126`），与当前执行不一致；本次未改动 QE 报告 |
| `cross_platform.web_integrity` | BLOCKED | `BUILD-RESULTS`/`TEST-RUNS` 绑定旧 execution，需在干净批次下重跑 build+test 才可判 PASS；这是「证据必须绑定当前批次」的正确行为，不是代码缺陷 |
| `security.git_submission_integrity` | FAIL | 暂存区存在**他方**中间状态：`scripts/git-security/archive-scan.mjs` 在磁盘存在但不在索引，而暂存的 `scan.mjs` 引用它，导致 `git show :archive-scan.mjs` exit 128 → 扫描器 `BLOCKED`。本次未 `git add` 任何文件 |

### 7.3 并发协作风险（需集成负责人注意）

执行期间发现他方 `git add -A` 把本会话的 `.gitignore` 修改一起暂存，随后暂存区版本又变成**不含** `.ai-worktrees/` 等三行的旧版本：

- `HEAD:.gitignore` 含三行（已被他人提交）
- `:.gitignore`（暂存区）**不含**三行
- 工作区 `.gitignore` 含三行

若直接提交暂存区，会**删除** `.ai-*` 忽略规则，导致 worktree 产物进入版本库。本次未擅自 `git reset`/`git add` 干预，需集成负责人核对后再提交。

---

## 8. 遗留问题

| # | 问题 | 状态 | 建议 |
|---|---|---|---|
| L1 | 全量回归改造前后耗时对比 | NOT_VERIFIED | 在干净基线 + 无并发写入时重跑，才有可比数据 |
| L2 | UAP 测试会写被跟踪的 `.uap/evidence`/`.uap/reports`，使 worktree 变脏 | 已知 | `release` 默认拒绝 dirty 是正确保护；可考虑增加「仅运行时产物」的识别与提示 |
| L3 | 暂存区 `.gitignore` 与 HEAD/工作区不一致 | 待人工处理 | 集成前核对，避免删除 `.ai-*` 忽略规则 |
| L4 | QE 证据批次仍绑定旧 execution | 既有 | 需在干净批次重跑 QE 报告生成 |
| L5 | `phase2-test-stack.sh` 仍是固定端口单实例 | 未改 | 与 `parallel test` 并存即可；多实例 E2E 建议后续接入动态端口 |

---

## 9. 最终结论

- 多 AI 工作区隔离：**已实现并验证**（独立 worktree、独立暂存区、主仓库根正确解析）。
- 冲突检测：**已实现并验证**（文件级 + 共享面，含 4 类判定）。
- 测试环境隔离：**已实现并验证**（动态端口、独立 DB、Redis 前缀、TMPDIR、产物目录、归属校验）。
- 调度 / 去重 / 缓存：**已实现并验证**（资源感知、同指纹去重、仅成功入缓存）。
- 影响分析：**已实现并验证**（映射 + 共享面升级 + 未映射回退 L3 + 文档/证据忽略）。
- 集成门禁：**已实现并验证**（只读检查、dry-run 计划、逐条 cherry-pick、冲突即中止）。
- 全量业务测试：**未在当前脏工作区通过**，但同 HEAD 的干净 worktree 中 41/41 通过。
- 生产污染风险：**已阻断**（`assertDisposableDb` fail-closed，双层守卫）。

因此整体状态为 **PARTIALLY_VERIFIED**：机制可用且经真实证据验证，但「全量回归性能提升」与「当前工作区全绿」两项无法诚实宣称。

不允许据此报告宣称：FULLY_VERIFIED、全量回归已提速、当前工作区测试全绿。
