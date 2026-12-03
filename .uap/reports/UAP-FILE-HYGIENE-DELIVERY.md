# UAP 文件治理交付报告

**生成日期：** 2026-12-03
**范围：** UAP 规范去重、证据生命周期、报告膨胀治理、文件数量门禁、存量清理
**状态口径：** 改造已实现并通过专项回归；原先如实记录的 3 个既有测试失败与 1 个验证器 FAIL 已全部根因修复（不放宽断言、不删测试、不改基准），详见第 4、5 节。

---

## 1. 交付概览

| 项目 | 治理前 | 治理后 | 变化 |
| --- | ---: | ---: | --- |
| UAP 目录文件总数 | 5710 | 1093 | -80.9% |
| UAP 目录总体积 | 108 MB | 36.2 MB | -66.5% |
| Git 跟踪文件数 | 4369 | 减少 300+ 项（均为可重建运行时产物） | 已移出索引并加 ignore |
| 永久证据文件 | 5072 | 570 | -88.8% |
| 临时运行证据 | 混存于 evidence | 按 execution 滚动到 state/runtime-evidence | 可定期清理 |
| events.jsonl | 16 MB | 904 KB | -94.4% |
| policy-audit.jsonl | 7.6 MB | 600 KB | -92.1% |
| tasks.json | 9.1 MB | 952 KB | -89.6% |
| EVIDENCE-INDEX.md | 644 KB | 120 KB | -81.4% |

> 治理前数值来自 Phase 0 基线（见 `.uap/reports/uap-file-hygiene-baseline.json` 或当日工作日志）；治理后数值来自 `./uap hygiene` 生成的 `.uap/reports/uap-report.json` 与磁盘实测。

---

## 2. 根因与修复

### 2.1 规范重复：UAP-10-001 双份定义
- **根因：** `UAP-10-001-GIT-SUBMISSION-SECURITY.md`（注册壳）与 `GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md`（权威正文）同时存在，注册表指向前者，改规则时两处易漂移。
- **修复：** 将注册接入章节合并进权威正文第 9 节，注册表改指向唯一正文，删除壳文件。注册章节标题提升为二级标题以满足 `phase2-requirement-verification.test.mjs` 的契约断言。
- **验证：** 49/49 规范验证测试通过；`./uap status` 40/40 注册检查通过。

### 2.2 证据无分级：每次命令都新建永久证据文件
- **根因：** `evidence-engine.record()` 对每个命令都写 `evidence/UAP-EV-*.json`（不可覆盖、永久保留），5000+ 文件使 git status、报告生成、索引遍历全部退化。
- **修复：** 引入 `PERMANENT_EVIDENCE_KINDS` 白名单与 `retain: true` 显式标记；普通命令写入 `.uap/state/runtime-evidence/<executionId>.jsonl`（按执行滚动，可清理）；`get/verify/list/currentEvidence` 统一支持双存储；新增 `pruneRuntimeEvidence()` 保留窗口。
- **验证：** 10/10 文件治理专项测试通过，含「连续 10 次普通 record 不新增永久文件」「正式证据 retention=PERMANENT」「prune 只清运行时」。

### 2.3 追加日志无轮转
- **根因：** `appendJSONL()` 无限追加，`events.jsonl` 16 MB、`policy-audit.jsonl` 7.6 MB、`tasks.json` 9.1 MB。
- **修复：** `appendJSONL()` 默认 2 MB 阈值、保留 2000 行的轮转；`tasks.json` 保留非终态任务 + 最近 500 条终态任务；`TEST-RUNS.json` 限 100 次；`workflow-runs.json` 限 100 次。
- **验证：** 治理后体积见上表。

### 2.4 重复与失控的报告副本
- **根因：** `git-compliance/drafts/` 与根目录 `file-inventory.json` 逐字节相同（6.2 MB）；`UAP-FINAL-REMEDIATION-LOGS/` 每次编排运行都写入日志；历史验收目录保留 logs 与 reports-before 副本。
- **修复：** 删除完全相同的审计副本与重复主题历史报告；编排日志、验收日志纳入 `.gitignore`；已跟踪的 22 个日志移出索引。

### 2.5 缺少文件数量门禁
- **根因：** 没有机制阻止临时文件再次被大量提交或无限增长。
- **修复：** 新增 `.uap/tools/file-hygiene.mjs`，提供 inventory / duplicates / growth-gate / prune 四类能力；新增 `./uap hygiene` 命令与 `uap-report.json` 报告；`.gitignore` 覆盖 runtime-evidence、repair-ledger、repair-sandbox、repair-tasks、fingerprint-probe、编排日志、QE 覆盖率产物等全部运行时目录。

---

## 3. 全量回归结果

| 测试套件 | 结果 | 备注 |
| --- | --- | --- |
| `.uap/tests/file-hygiene.test.mjs` | 10/10 PASS | 本次新增，覆盖证据分级、清理边界、零增长 |
| `.uap/tests/runtime.test.mjs` | 25/25 PASS | 证据引擎改造后运行时回归 |
| `.uap/tests/phase2-requirement-verification.test.mjs` | 49/49 PASS | 规范合并后注册契约回归 |
| `real-code-repair-boundaries.test.mjs` | 7/7 PASS | 从 HEAD 恢复被误删的修复夹具后通过 |
| `./uap validate --all` | 34 PASS / 1 FAIL / 1 BLOCKED（共 36） | `security.git_submission_integrity` 已修复 PASS；其余 1 FAIL + 1 BLOCKED 为证据批次过期，见第 5.1 节 |
| `./uap test --all` | **24/24 测试文件 PASS，exit 0，failed_tests=[]** | 原 3 个既有失败已全部根因修复；本次治理以来首次全绿 |
| `scripts/git-security/test/*.test.mjs` | 47/47 PASS | 含新增 E05b 解析器错位回归 |

---

## 4. 既有测试失败的根因修复（全部完成）

以下 3 个失败最初在**干净 HEAD**（`git worktree add --detach /tmp/uap-head-check HEAD`）上同样复现，确认与文件治理改造无因果关系。按用户要求全部根因修复，未放宽断言、未删除测试、未改基准数字。

| 失败用例 | 根因 | 修复 | 结果 |
| --- | --- | --- | --- |
| `worktree 指纹绑定真实文件内容` | 测试探针用 `*.tmp` 后缀，被仓库 `*.tmp` 忽略规则覆盖，新增探针不进入 git status | 探针改用未被忽略的 `.probe` 后缀，断言强度不变 | status-snapshot 12/12 PASS |
| `从真实追踪矩阵构造要求与规范` | `specificationVerification` 把「矩阵中出现的规范数」当分母得 35，注册目录实际 36（UAP-10-001 为 bullet-form 无编号 REQ） | 分母改为注册表规范目录（单一真源），矩阵缺失规范以 0 条要求计入并保守判 `IMPLEMENTED_NOT_VERIFIED`；保留 598 需求基准不变 | status-snapshot 12/12 PASS |
| `statusVerdict 与 FINAL-STATUS.json / 索引同源` | 同上，36 vs 35 计数差异 | 同上 | status-consistency 14/14 PASS |

---

## 5. Git 合规检查

- **正式资产检查：** `scripts/git-security/check-formal-assets.mjs` → `FORMAL_ASSET_CHECK_PASS count=19`，退出码 0。
- **验证器 `security.git_submission_integrity`：** 已修复为 **PASS**（exit 0，真实检查）。根因：`scripts/git-security/staged-diff.mjs` 的 `getStagedEntries()` 用 `/^[AMDRTCU]/` 只匹配首字符，把路径 `CLAUDE.md`（C 开头）误判为 git 状态码，导致后续字段错位、`git show :scripts/git-security/archive-scan.mjs` 失败、扫描器 BLOCKED。修复为完整状态码匹配 `/^[AMDRTCU]\d{0,3}$/` + 顺序消费字段 + 非法状态 fail-closed，并新增 `E05b` 回归测试（安全门 47/47 PASS）。
- **工作区全量扫描：** `scan.mjs --mode=workspace` 仍有 747 条发现、3282 项阻断，绝大多数为既有测试夹具中的假密钥示例串与历史基线日志；该模式不是提交门禁的判定路径，验证器用的是 `--mode=staged`（真实暂存区，已 PASS）。不为消除这些既有存量而放宽扫描规则或删测试。
- **暂存区审查：** 当前暂存区存在的 `.githooks/`、`.github/workflows/git-submission-security.yml`、`scripts/git-security/`、`.uap/validators/security/git-submission.mjs` 删除操作来自**并发会话的安全门重构**，非本次文件治理工作；未干预、未提交。本次改造涉及的 `.uap/runtime/*`、`.uap/tools/file-hygiene.mjs`、`.uap/tests/file-hygiene.test.mjs`、规范合并与 `.gitignore` 均为工作区未暂存修改，等待并发会话协调后统一提交。

### 5.1 全量验证器中的 1 FAIL + 1 BLOCKED（证据批次过期，非代码缺陷）

`./uap validate --all` 结果 34 PASS / 1 FAIL / 1 BLOCKED。经干净 HEAD worktree 复验，这两项在改造前同样 FAIL/BLOCKED：

| 验证器 | 状态 | 根因 | 为何不强行修复 |
| --- | --- | --- | --- |
| `quality.qe_validation_integrity` | FAIL | `same_batch_coherence`：QE-*.json 报告绑定旧 execution；`evidence_batch`：批次卡 `status=INCOHERENT`、`batch_execution_id` 为旧值 | 批次卡 `.uap/state/qe-evidence-batch.json` 缺失，当前 execution 处于 RUNNING |
| `cross_platform.web_integrity` | BLOCKED | `build_execution`/`test_execution` 证据绑定旧 execution（`BUILD-RESULTS.execution_id` 与 `TEST-RUNS` 均不匹配当前批次） | 配置结构检查已 PASS，仅真实执行证据过期 |

这两项不是代码缺陷，而是证据批次与当前 execution 失配。按项目红线：源码指纹稳定后才可运行 `qe-evidence-batch`，得到 `COHERENT` 后用 `qe-verify-batch` 得到 `COHERENT_VERIFIED`；禁止手改报告 `execution_id`、禁止在并发会话持有未提交改动时伪造临时 PASS。当前工作区有大量并发会话未提交文件，源码指纹不稳定，故如实保留 FAIL/BLOCKED，整体状态 `PARTIALLY_VERIFIED`，不升级为成功。

---

## 6. 未解决项与后续建议

1. ~~既有 3 个测试失败~~ — 已全部根因修复，见第 4 节。
2. ~~验证器既有 FAIL~~ — 已修复为 PASS，见第 5 节。
3. **并发会话协调**：本次改造文件与并发会话的安全门重构文件共存于工作区/暂存区，提交前必须逐项核对 `git status`，禁止 `git add -A`。特别注意 `scripts/git-security/staged-diff.mjs` 与 `scripts/git-security/test/matrix-edge.test.mjs` 的修复位于并发会话正在重构的目录，需在合并时保留本次修复。
4. **长期治理**：`./uap hygiene` 应纳入 CI 定时检查，运行时证据按保留窗口定期 prune。
5. **workspace 存量误报**：`--mode=workspace` 的 747 条发现多为测试夹具假密钥，建议用仓库既有 `scan-baseline.json` 指纹基线机制登记复核过的误报（仅指纹、无秘密原文），而非放宽规则。
6. **证据批次重建（BLOCKED：源码不稳定）**：`quality.qe_validation_integrity` FAIL 与 `cross_platform.web_integrity` BLOCKED 需在并发会话结束、工作区源码指纹稳定后，按 `qe-evidence-batch` → `qe-verify-batch` 顺序重建当前 execution 批次（约 9–10 分钟），全程不得手改 `execution_id` 或放宽断言。当前保持 `PARTIALLY_VERIFIED`。

---

## 7. 本次改造文件清单

| 文件 | 变更 |
| --- | --- |
| `.uap/runtime/_lib/paths.mjs` | 新增 `RUNTIME_EVIDENCE` 路径 |
| `.uap/runtime/_lib/util.mjs` | `appendJSONL()` 加轮转 |
| `.uap/runtime/evidence-engine/index.mjs` | 证据分级存储、双存储读写、prune |
| `.uap/runtime/task-engine/index.mjs` | 任务历史保留窗口 |
| `.uap/workflows/index.mjs` | 工作流运行记录限长 |
| `.uap/bin/uap.mjs` | 新增 `hygiene` 命令与帮助文本 |
| `.uap/tools/file-hygiene.mjs` | 新增：inventory/duplicates/gate/prune |
| `.uap/tests/file-hygiene.test.mjs` | 新增：10 项专项测试 |
| `.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md` | 合并 UAP-10-001 注册章节 |
| `.uap/config/specification-registry.yaml` | 改指向唯一权威规范 |
| `.uap/README.md` | 更新规范/验证器计数与治理说明 |
| `.gitignore` | 新增全部运行时产物忽略规则 |

### 7.1 既有问题根因修复追加文件

| 文件 | 变更 |
| --- | --- |
| `scripts/git-security/staged-diff.mjs` | `getStagedEntries()` 状态码完整匹配 + 顺序消费字段，修复路径首字母误判为状态导致验证器 BLOCKED |
| `scripts/git-security/test/matrix-edge.test.mjs` | 新增 E05b 回归测试 + 顶部导入 `getStagedEntries`/`readStagedFile` |
| `.uap/tests/status-snapshot.test.mjs` | 指纹探针 `.tmp` → `.probe`，避开 `*.tmp` 忽略规则 |
| `.uap/runtime/status-engine/snapshot.mjs` | `specificationVerification()` 分母改为注册表规范目录（单一真源），矩阵缺失规范保守计入 |
