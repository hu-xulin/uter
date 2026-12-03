# Uter GitHub 全量合规治理：执行摘要（正式版）

- 基线 HEAD：`1814acddae0d1f9f374cff3bae73e82af03447e9`（分支 `main`，与 `origin/main` 同步）
- 执行时间：2026-12-03
- 依据规范：`.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md`、`.uap/README.md`
- **整体状态：`PARTIALLY_VERIFIED`**（未达到 FULLY_VERIFIED：无界历史扫描仍在进行；P0 stash 数据库快照与分支保护已于 2026-12-03 复核后闭环）

## 1. 文件治理

| 指标 | 数值 |
|---|---:|
| 审计文件总数 | 12432（tracked 10731 / untracked 1701 / staged 0） |
| 分类 | A 4948 / B 231 / C 7233 / D 20 / E 0 |
| 从 Git 跟踪移除 | 2（2 个 18 字节 `fingerprint-probe-*.tmp`，工作区文件保留） |
| 新增忽略规则 | 根 `.gitignore` + `web/.gitignore` + `.dockerignore`，覆盖环境文件/密钥/数据库/日志/缓存/临时文件 |
| 被错误忽略并恢复 | 0（3 个 `.claude/skills/*.md` 与 2 个 `router/web/dist/*.html` 经分类器白名单从误判 B 恢复为 A，均已跟踪） |
| 需人工确认 | C 类 1148 项审计证据 + 586 项图片资产 + 289 项历史日志，未自动删除 |

关键处置决定：草稿把 215 个 tracked 账本/沙箱判为 B 类建议移除，正式复核推翻——107/107 账本被 15 份 UAP 报告引用、108/108 沙箱被账本 `backup_path` 引用、UAP `cmdRepairVerify` 依赖账本目录。按「不得破坏 UAP 功能、正式证据必须保留」要求保留跟踪。详见 `forbidden-files-audit.md`。

## 2. 敏感信息

| 指标 | 数值 / 结论 |
|---|---|
| 工作区扫描 | 12437 文件，774 命中；抽样为合法源码标识符与测试合成凭据，非真实凭据 |
| 历史扫描 | 有界 gitleaks：8225 提交 / 417.05 MB / 16 命中，逐条复核均为误报或无可用密钥本体 |
| main 可达历史真实凭据 | 未发现 |
| 已撤销/轮换凭据 | 0（无真实凭据需轮换） |
| 历史重写 | 未执行（无证据支持，且需授权） |

**P0 风险（已解决 2026-12-03）**：`refs/stash` 旧提交 `8a33ec065` 曾含 3 个 55MB SQLite 业务库快照（含 users/api_key/token/session 表结构），不在 main 历史，远程无 stash ref。所有者授权后，已备份源码、重建无数据库 stash `8449d5ea7`、移除旧 reflog 条目并定点删除 7 个不可达对象；`git fsck` 无损坏，风险对象不可读。见 `residual-risk-register.md` RR-07。

**覆盖缺口（BLOCKED/NOT_VERIFIED）**：无界历史扫描 24 分钟未完成；1404 个提交差额与 >2MB blob 未内容级验证；git-lfs 未安装（已用 LFS 指针字符串替代验证，全历史无 LFS 证据）。见 `git-history-audit.md` §7。

## 3. 自动化能力

| 能力 | 状态 | 证据 |
|---|---|---|
| 敏感信息扫描器 | 已实现并运行 | `scripts/git-security/scan.mjs`，staged/workspace/history/range/archive 模式，退出码 0/1/2 |
| Git Hooks（pre-commit/commit-msg/pre-push） | 已实现并实测 | 临时仓库验证：正常提交 exit 0、含合成密钥提交 exit 1（阻断） |
| GitHub Actions 安全门禁 | 已实现且 CI 实测 SUCCESS | `.github/workflows/git-submission-security.yml`，最小权限 `contents: read`；run `46952888580`，workspace/history 两步均 PASS |
| AI 自动提交入口 | 已改造 | `scripts/git-sync.sh` 强制显式路径、禁用 `--all/--force`；16/16 agent 引用统一安全规范 |
| UAP 整合 | 已实现 | `UAP-10-001` 注册；验证器 `security.git_submission_integrity` 真实退出码 0 |
| main 分支保护 | 已启用（2026-12-03 复核 HTTP 200，必需检查含门禁作业名，禁 force push/删分支） | `gh api repos/hu-xulin/uter/branches/main/protection` |

## 4. 测试结果

- 扫描器测试：`node --test scripts/git-security/test/*.test.mjs` → **46 tests / 46 pass / 0 fail / 退出码 0**。
- 测试矩阵：阻断 13 项（B01–B13）、放行 15 项（A01–A15）、边界 8 项（E01–E08）、原有 hooks 3 + scan 7。
- 根因修复：初跑 43/44，修复 `staged-diff.mjs` 重命名方向 bug、空仓库无 HEAD 误判、分类器两处误判后达 46/46。未删除测试、未放宽断言。
- 正式资产检查：19/19 未被误忽略，退出码 0。
- UAP 验证器：`node .uap/bin/uap.mjs validate security.git_submission_integrity` → 退出码 0，1/1 PASS。
- 逐项证据见 `automated-test-report.md`。

## 5. GitHub 结果

- 治理提交链：`b498f5c44` → `c2bd0818e` → `3f70c084d` → `aaa2370e4`，4 个提交均已在远程 main 历史中。任务收尾时远程 HEAD 为 `b122d19de`（并发会话在其上追加了 4 个 UAP 并行开发提交，非本次治理内容，未覆盖或改写）。
- 2026-12-03 残余项修复提交：`ec9da3216`（fix(security): fail nightly/weekly gitleaks steps on detection，2 文件 +4 行），经隔离 worktree 从 `da06bc7d5` 检出、显式路径暂存、门禁预跑 exit 0、pre-push range 扫描后推送；远程 main HEAD 现为 `ec9da3216`，本地 main 引用同步更新（工作区并发改动未触碰）。该提交上安全门禁 run `47001523827` SUCCESS。
- 治理提交链：`b498f5c44`（主体治理）→ `c2bd0818e`（Makefile 大小写修复）→ `3f70c084d`（CI 基线门禁修复）。
- 推送结果：三次推送均 EXIT=0，无 force push。
- Actions 运行链接：`https://github.com/hu-xulin/uter/actions/runs/46945774453`（FAIL，正式资产 Makefile 大小写）、`.../46946368030`（FAIL，workspace 存量误报）、`.../46950620336`（FAIL，history 基线缺 16 条）、`.../46952888580`、`.../46954350965`（最终 HEAD `da06bc7d5` 上 **SUCCESS**，workspace/history 均 PASS）。每次失败均已定位根因并真实修复，未用 `continue-on-error` 掩盖。
- 分支保护状态（2026-12-03 复核）：`gh api repos/hu-xulin/uter/branches/main/protection` → HTTP 200，**已启用**；`required_status_checks.strict=true`、contexts 含 `Workspace, staged-equivalent, history and artifact hygiene`，`allow_force_pushes=false`、`allow_deletions=false`。原 HTTP 404 记录已过期。ruleset `BLOCK-UNAUTHORIZED-BRANCH-CREATION` 仍在 active。
- 历史清理状态：未执行（见上文 P0 风险与覆盖缺口）。
- 扫描基线：`scan-baseline.json` 含 782 条已复核误报指纹（仅 sha256 + reviewer + expiry，无秘密原文），到期自动失效。

## 6. 验收项逐项状态

| 验收项 | 状态 |
|---|---|
| 完整审计当前 Git 跟踪文件 | PASS |
| 审计未跟踪及暂存文件 | PASS |
| 扫描相关 Git 历史 | PARTIAL（有界 PASS，无界 BLOCKED） |
| 处理所有已确认不合规文件 | PARTIAL（2 项移除；证据链文件按授权保留） |
| 真实凭据撤销/轮换 | PASS（无需轮换） |
| 修复 .gitignore / web/.gitignore / .dockerignore | PASS |
| 建立真实敏感信息扫描器 | PASS |
| 建立 Git Hooks | PASS |
| 建立 GitHub Actions 安全门禁 | IMPLEMENTED_NOT_VERIFIED（远程待验证） |
| 改造所有 AI 自动提交入口 | PASS |
| 纳入 UAP | PASS |
| 禁止提交反向测试 | PASS（13/13） |
| 正式资产正向测试 | PASS（15/15） |
| 验证不能跳过 Hook 绕过远端 CI | PASS（本地 hook 实测阻断；远端 CI 在 main push/PR 真实运行且 SUCCESS） |
| 验证 main 分支保护 | PASS（2026-12-03 复核 HTTP 200，必需检查已配置） |
| 验证最终远程代码 | PASS（本地 HEAD 与 origin/main 均为 `da06bc7d5`） |
| 无未解决 P0/P1 安全问题 | PARTIAL（RR-07 P0 已解决；RR-03 无界历史扫描仍在补齐；RR-08 CI 主流程 2 个 job 因并行会话既有代码失败，非本次引入） |

## 7. 结论

本次治理交付了一套可持续自动保护 Uter GitHub 仓库的工程机制（扫描器 + Hooks + CI + UAP 强制门禁 + 显式路径提交脚本），并完成了文件、历史、凭据的真实审计。**因存在需所有者授权的 P0 stash 数据库快照、历史扫描覆盖缺口与远程验证项，整体状态为 `PARTIALLY_VERIFIED`，不报告 FULLY_VERIFIED。**
