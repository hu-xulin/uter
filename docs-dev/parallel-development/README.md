# 多 AI 并行开发隔离与测试调度

本目录说明 Uter 在「多个 AI 客户端 / 多个窗口同时改代码」场景下的隔离机制。
实现代码在 `.uap/runtime/parallel/`，命令入口是 `./uap parallel <sub>`。

> 结论先行：隔离靠 **Git Worktree**，测试隔离靠 **独立 run_id + 动态端口 + 独立 DB/Redis 前缀/临时目录**，
> 调度靠 **指纹去重 + 资源感知并发**。所有清理操作都校验归属，绝不按进程名或端口批量杀进程。

---

## 1. 目录结构

```
uter/                        # 主集成工作区（main）
.ai-worktrees/<session_id>/  # 每个 AI 会话的独立 worktree（gitignored）
.ai-shared/                  # 跨会话共享的调度状态（gitignored）
  sessions/registry.json     #   会话注册表
  ports.json                 #   端口分配表（含 pid / run_id / session_id）
  test-queue/                #   测试任务队列
  test-cache/                #   指纹缓存（仅成功结果）
  locks/                     #   跨进程互斥锁
  conflicts/latest.json      #   最近一次冲突扫描结果
.ai-test-runs/<run_id>/      # 每个测试任务的隔离产物（gitignored）
  metadata.json logs/ artifacts/ temp/ database/ screenshots/ results.json
```

`*.ai-worktrees`、`.ai-shared`、`.ai-test-runs` 已加入 `.gitignore`，不会进入提交。

**共享目录始终定位到主仓库根**：即使命令在某个 worktree 内执行，
`git rev-parse --git-common-dir` 也会把它指回集成工作区，因此所有窗口看到同一份注册表和端口表。

---

## 2. 每个 AI 窗口的第一步

```bash
# 1) 建自己的会话工作区（默认 detached HEAD）
./uap parallel session create ai-a-window-1 --client=workbuddy --window=1 --task="修复定价页"

# 2) 进入该工作区干活
cd .ai-worktrees/ai-a-window-1

# 3) 随时查看状态
./uap parallel session status ai-a-window-1
```

**为什么默认 detached HEAD**：本仓库有 `reference-transaction` hook 强制执行 main-only 分支策略，
禁止创建任何本地分支。detached 工作区同样拥有独立的 HEAD、暂存区、未提交修改和 `git status`，
完全满足隔离需求，且不绕过既有治理。只有显式 `--branch` 且 hook 放行时才创建 `ai/<id>` 分支。

### 会话生命周期

| 命令 | 作用 | 安全约束 |
|---|---|---|
| `session create <id>` | 创建 worktree + 登记 | id 只允许 `[a-z0-9._-]`；路径被占用则拒绝 |
| `session list` | 列出主工作区 + 全部会话（含实时 dirty 统计） | 只读 |
| `session status <id>` | 单会话 HEAD / dirty / 领先 base 的提交数 | 只读 |
| `session resume <id>` | 异常退出后恢复：进程已死则标 `interrupted` | 不改动文件 |
| `session release <id>` | 删除 worktree | **有未提交修改一律拒绝**，需 `--force` 才强制 |

`release` 只作用于该会话自己的 worktree 路径，永远不会触碰其他会话或主工作区。

---

## 3. 冲突检测

```bash
./uap parallel conflict scan
```

扫描主工作区与所有 active 会话的变更集合，输出三类结果：

- `FILE_CONFLICT`：同一文件被两个会话改成不同内容 → **阻塞集成**
- `IDENTICAL_CHANGE`：同一文件改成相同内容 → 不阻塞，但提示
- `SHARED_SURFACE_CONFLICT`：命中共享面（公共 API、定价、计费、权限、路由、UDS Token、i18n、UAP 执行器、依赖锁等）

共享面清单在 `.uap/config/parallel-policy.json` 的 `shared_surfaces`，
命中即提示语义冲突风险——Git 的文本冲突检测无法表达「不同文件但改同一契约」。

退出码：有 `FILE_CONFLICT` 返回 `1`；仅有共享面命中返回 `0` 但状态为 `REVIEW_SHARED_SURFACE`。

---

## 4. 测试环境隔离

每次测试运行都有独立 `test_run_id`，并注入：

| 资源 | 隔离方式 |
|---|---|
| 端口 | 从 `4100-4999` 动态分配，跳过 `protected_ports`（3000/3001/3100/3101/3200/6379/6380 等）与他人已登记端口 |
| SQLite | `SQLITE_PATH=<run>/database/test.db`；解析后等于主仓库 `one-api.db` 立即 **fail-closed 拒绝** |
| Redis | `REDIS_KEY_PREFIX=uter:test:<run_id>:`（共享实例、独立命名空间） |
| 临时目录 | `TMPDIR=<run>/temp` |
| 日志/产物 | `<run>/logs`、`<run>/artifacts`、`<run>/screenshots` |
| 结果 | `<run>/results.json`（含 exit_code、耗时、stdout/stderr 尾部、资源前后采样） |

端口释放会校验 `run_id` 归属：**其他 run 的端口无法被本 run 释放**。
超时只对本次 `spawn` 的进程组发 SIGTERM/SIGKILL，绝不按端口或进程名批量杀。

---

## 5. 影响分析与按需测试

```bash
./uap parallel impact                 # 基于当前工作区变更
./uap parallel impact --files=model/pricing.go,web/src/features/pricing/x.tsx
```

规则（见 `impact_map`）：

1. 文件 → Go 包 / vitest 目录 / UAP 测试的命令映射。
2. 命中 `shared_surfaces` → 升级到 `L2` 并给出原因。
3. 无法映射的文件 → **回退 `L3` 全量**，绝不静默跳过。
4. 纯证据/文档产物（`.uap/evidence/**`、`.uap/state/**`、`docs/**`、`reports/**`、`**/*.md`）不驱动代码测试，但 `AGENTS.md` 例外。

分级：`L0` 单元、`L1` 模块、`L2` 集成/构建/E2E、`L3` 全量回归。

---

## 6. 调度、去重与缓存

```bash
./uap parallel test submit --commands="GOWORK=off go test ./service/ -count=1" --level=L1 --priority=P1 --session=ai-a-window-1
./uap parallel test run --dry-run     # 只看计划
./uap parallel test run               # 真实执行队列
./uap parallel test status
./uap parallel test cancel <task-id>
```

- **指纹** = commit + 工作区变更内容哈希（含未跟踪文件）+ 依赖锁 + 测试文件 + 配置 + 工具版本。
  仅 commit 相同**不足以**复用结果。
- **去重**：相同指纹且仍在排队/运行的任务不重复入队，直接复用同一 `task_id`。
- **缓存**：只有**真实通过**的 `L0/L1` 结果进入缓存；`L2/L3` 以及 `security/billing/payment/refund/race/concurrency`
  标签一律禁止复用。
- **并发**：由 CPU 核心数、1 分钟负载、可用内存、可用磁盘共同决定；任一资源不足即降为 1 并给出原因，
  不为提速牺牲稳定性。

---

## 7. 集成门禁

```bash
./uap parallel integrate check                 # 只读
./uap parallel integrate plan <session>        # dry-run，列出待应用提交
./uap parallel integrate plan <session> --confirm   # 逐条 cherry-pick（--no-commit）
```

`check` 判定每个会话：worktree 是否存在、是否有未提交修改、是否有文件冲突、
**是否有绑定当前 HEAD 的测试证据**。任一不满足即 `BLOCKED`。

`--confirm` 只按该会话相对 base 的提交逐条应用，冲突立即 `--abort` 并返回 `CONFLICT_ABORTED`，
绝不「用最后一次修改覆盖之前的正确修改」。

---

## 8. 红线

1. 不覆盖、不清理其他会话或主工作区的未提交修改。
2. 不删除其他会话的 worktree；`release` 只删自己且 dirty 时拒绝。
3. 不杀其他 AI 的进程；超时只作用于自己的进程组。
4. 测试绝不连接生产库：`assertDisposableDb` 是 fail-closed 守卫。
5. 不通过跳过测试、降低覆盖率、伪造 PASS 提速。
6. 不绕过 main-only 分支 hook：默认 detached HEAD。

---

## 9. 与既有基础设施的关系

| 既有设施 | 关系 |
|---|---|
| `scripts/phase2-test-stack.sh` | 单实例 E2E 隔离栈（固定 3100/3101/6380）。并行多任务请用 `parallel test` 动态端口，两者不冲突 |
| `scripts/verify-all.sh` | 全量质量门禁入口；`L3` 回归可直接调用它 |
| `pkg/testdb` | Go 侧「禁止测试指向运营库」静态守卫；与 `assertDisposableDb` 形成双层防护 |
| `web/vitest.config.ts` | worker 限流；`runIsolated` 通过 `VITEST_MAX_WORKERS` 按资源覆盖 |
| `.uap/runtime/scheduler` | 单进程 DAG 调度；`parallel` 是跨进程、跨 worktree 的调度层，两者互补 |

---

## 10. 自检与测试

```bash
./uap parallel health                                  # 16 项真实检查
node --test .uap/tests/parallel-isolation.test.mjs      # 22 项隔离/调度/去重/门禁测试
```

测试在临时 git 仓库里运行，不触碰真实工作区、真实端口表和真实缓存。
