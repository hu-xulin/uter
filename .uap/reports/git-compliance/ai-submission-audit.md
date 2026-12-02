# AI 提交入口与自动同步审计草稿

> 状态：DRAFT，仅审计建议，未实施。审计时点：2026-12-03，工作区状态（含并行未提交改动）。
> 本草稿不含任何凭据原文；所有搜索只记录路径、行号与计数。

## 0. 入口清单

| 类别 | 文件路径 | 关键行/事实 |
|---|---|---|
| 一键同步脚本 | `scripts/git-sync.sh` | 已跟踪、可执行；默认 `git add -u`，`--all` 走 `git add -A`，最终 `git commit -m` + `git push` / `git push -u`；`--force` 仅跳过"陈旧 index"检查；无秘密扫描、无 staged diff 内容审查、无 `--no-verify`（尚未发现） |
| AI 主指令 | `AGENTS.md` | `:234` 要求显式 `git add <path>`，禁止 `git add -A`/`-u`；`:237` 禁止 `rm -rf`/`git clean -fd`；`:520` 禁止 Agent 创建/更新/合并 PR；`:526-539` 第 9 节要求提交前遵循 P0 规范 |
| AI 入口 | `CLAUDE.md` | 仅声明 `.uap/` 为权威规则来源，无独立 git 提交指令（继承 AGENTS.md） |
| AI 入口 | `web/AGENTS.md` | 前端规范，无 git 写操作指令 |
| Agent 模板 | `.agents/github/ISSUE.md`、`.agents/github/PR.md` | 模板正文，无执行写操作代码；PR 模板与 `:520` 的"PR 已禁用"策略并存，属历史参考材料 |
| 权威规范 | `.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md` | P0，已跟踪，22KB 级别；规定基线、显式暂存、staged diff 审查、秘密扫描、禁止绕过、报告格式与验收标准 |
| 本地 hook 路由 | `.githooks/pre-commit` | 当前：先运行 `scripts/git-security/hooks.mjs pre-commit`，再 `exec .git/hooks/pre-commit` 交回既有链；若真实钩子缺失则仅做安全扫描后放行 |
| 分支策略 hook | `.githooks/reference-transaction` | 禁止创建非 main 本地分支/删除 main；`git config core.hooksPath=.githooks` 已生效 |
| 既有钩子安装器 | `web/scripts/setup-git-hooks.mjs` | `bun install` 的 `prepare`（`web/package.json:13`）调用；以 marker 幂等插入 `design-token`、`lobe-icon`、`copyright` 三段到 `.git/hooks/pre-commit`，不覆盖身份守卫；未安装 `commit-msg` / `pre-push` |
| 新安全钩子实现 | `scripts/git-security/{hooks,scan,rules,file-classifier,staged-diff,archive-scan,report,classify-paths}.mjs` | 支持 `staged` / `range` / `commit-msg` 扫描；目前只有 `pre-commit` 通过 `.githooks/pre-commit` 接入 |

## 1. 发现与风险

### A-01 `scripts/git-sync.sh` 是唯一本地自动提交/推送入口 —— 风险：高

现状：默认 `git add -u`（`scripts/git-sync.sh:64`），`--all` 使用 `git add -A`（`:62`），随后 `git commit`（`:92`）与 `git push`（`:98`/`:100`）。`:51-57` 有陈旧 index 检查，可被 `--force`（`-f`）跳过；`--dry` 仅预览。
风险：
- 与 `AGENTS.md:234` 的"显式路径暂存"策略直接冲突；即使是 `-u` 也会把工作区中所有已跟踪改动卷入同一个提交，可能混入他人 WIP（规范 §1.6/§5.1 明令禁止）。
- `--all` 会把 G-03 中约 1671 个未忽略的本机状态文件纳入。
- 脚本没有任何秘密扫描、staged diff 内容审查、文件分类或"任务变更清单比对"；`--force` 会跳过唯一的陈旧 index 保护。
建议最小改造点：
1. 在 `:62` 和 `:64` 之后、`:67` 之前插入强制门禁：调用 `node scripts/git-security/scan.mjs --mode=staged`，任何非零退出即中止；禁止把扫描器缺失当作通过。
2. 移除或降级 `--all`：改为要求显式路径参数（例如 `git-sync.sh -- <path>...`），仅对这些路径 `git add --`；如必须保留 `--all`，则要求 `CONFIRM_ALL=1` 显式确认并强制执行同一扫描。
3. 把 `--force` 改名为 `--ack-stale-index` 并打印已暂存清单，避免"绕过检查"语义；不得用它跳过扫描。
4. 在脚本头部加一行策略引用：执行前必须阅读 `.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md`。

### A-02 GitHub API 写入入口 —— 风险：中

现状：全仓 `gh api`/`api.github.com` 写操作主要位于 CI 与发布流程，不在本地脚本中：
- `.github/workflows/nightly-full-audit.yml:152-159`：`gh issue list` / `gh issue comment` / `gh issue create`；
- `.github/workflows/weekly-security-audit.yml:207-214`：同上；
- `.github/workflows/sync-release-to-gitcode.yml:244`：调用第三方 reusable workflow `nvdacn/sync_to_gitcode/.../CreateReleaseOnGitCode.yaml@<完整 SHA>`（已固定 SHA）；
- `release.yml` / `electron-build.yml` / `docker-build.yml` 使用 `softprops/action-gh-release@<完整 SHA>` 发布资产；
- 应用代码 `oauth/github.go` 与 `web/src/features/system-update/api.ts:45` 属于产品功能（OAuth、只读 releases 查询），不是仓库提交入口。
风险：`issues: write` 权限仅由定时任务使用，范围可接受；第三方 reusable workflow 虽固定 SHA，但其代码不在本仓审查范围，且会以调用方 token 运行。
建议最小改造点：保持 SHA 固定；在 `sync-release-to-gitcode.yml` 增加一段注释说明外部 workflow 的审查责任人与 SHA 更新流程；`release.yml` 的 `contents: write` 应收敛到发布 job（把顶层权限下沉到 job 级 `permissions`），减少其他 job 的写权限面。

### A-03 禁止绕过指令的现状 —— 基本通过

现状：`--no-verify` 仅在 `web/scripts/hooks/copyright-gate.sh:30`、`web/scripts/copyright-precommit.mjs:91`、`AGENTS.md:537`、P0 规范 `:179` 中作为"禁止"出现；`--force` 出现在 `AGENTS.md:483`（`tsgo -b --force`，与 git 无关）、`scripts/git-sync.sh:32`（陈旧 index 检查）。
风险：无已发现的"实际调用 `git push --force` / `git commit --no-verify`"的入口。但 `--no-verify` 能同时绕过 `.githooks/pre-commit` 与新安全钩子，而远端 CI 若不检查实际内容就无法兜底（见 github-actions-audit.md）。
建议最小改造点：在 CI/release gate 增加内容门禁（C-03），使跳过本地钩子无法跳过远端门禁；不修改本地脚本的 `--force` 语义以外的行为。

### A-04 Hook 安装入口与"不覆盖用户已有 hook" —— 风险：中

现状：
- `core.hooksPath=.githooks` 已生效；`.githooks/pre-commit` 路由到 `.git/hooks/pre-commit`，后者由 `web/scripts/setup-git-hooks.mjs` 以 marker 方式维护（`:144-171`），保留身份守卫等非受管内容，marker 残缺时 `:148-153` 主动中止而非覆盖，符合"不覆盖用户已有 hook"。
- `.git/hooks/pre-commit` 实际存在且含身份守卫 + 三段受管门禁；`.git/hooks/pre-push` 存在（身份守卫，Oct 17 安装）。
- `scripts/git-security/hooks.mjs` 已支持 `pre-commit` / `commit-msg` / `pre-push` 三种入口，但**只有 pre-commit 被 `.githooks/pre-commit` 调用**；`commit-msg`、`pre-push` 没有安装入口，`core.hooksPath=.githooks` 又会使 `.git/hooks/pre-push` 永不触发。
风险：
- 身份守卫的 pre-push 在 hooksPath 模式下静默失效（与 setup-git-hooks.mjs 注释描述的顾虑一致，方向相反）。
- `--no-verify` 可绕过所有本地钩子。
建议最小改造点：
1. 在 `.githooks/` 增加 `commit-msg` 与 `pre-push` 路由脚本：先调用 `node scripts/git-security/hooks.mjs <hook> "$@"`，再在保留原身份守卫逻辑的前提下 `exec` 对应的 `.git/hooks/<hook>`（若存在），不得直接复制/覆盖原钩子内容。
2. 在 `web/scripts/setup-git-hooks.mjs` 的 marker 列表之外增加"仅当目标文件不存在时创建路由文件"的逻辑；对已存在的用户 hook 只做 marker 插入，插入点用现有 `insertionPoint()` 的 `set -u` / shebang 策略，并在 marker 不完整时中止。
3. 安装入口打印 `git config --get core.hooksPath` 与已安装 hook 清单，供验收核对。

### A-05 AI 指令文件覆盖 —— 基本通过

现状：`AGENTS.md` 第 4、9 节与 P0 规范形成双层约束；`CLAUDE.md` 指向 `.uap/`；`web/AGENTS.md` 无冲突；`.agents/github/PR.md` 与 `AGENTS.md:520` 的"PR 已禁用"并存但未授予执行权限。
风险：约束主要靠自然语言，脚本层（`git-sync.sh`）与 hook 层尚未完全对齐（A-01、A-04）。
建议最小改造点：不改指令文本；优先让 A-01/A-04 的机器门禁与现有文本一致，避免"文档说禁止、脚本仍允许"。

## 2. 验证命令（草稿，未执行写操作）

```bash
cd /Users/lincolnhu/uter

# S1 搜索所有提交/推送/绕过入口（应只列出已知文件）
grep -rnE 'git (add|commit|push)|--no-verify|git push --force' \
  --include='*.sh' --include='*.mjs' --include='*.js' --include='*.md' \
  scripts web/scripts AGENTS.md CLAUDE.md .agents .githooks 2>/dev/null

# S2 搜索 GitHub API 写入（应只列出 workflows 与产品功能代码）
grep -rnE 'gh (issue|pr|api|repo)|api\.github\.com|GH_TOKEN|GITHUB_TOKEN' \
  --include='*.yml' --include='*.sh' --include='*.mjs' \
  .github scripts web/scripts 2>/dev/null

# S3 钩子安装状态（确认 hooksPath 与路由存在、用户钩子保留）
git config --get core.hooksPath
ls -l .githooks .git/hooks/pre-commit .git/hooks/pre-push
grep -n 'uter copyright gate\|uter design-token gate\|uter lobe-icon gate' .git/hooks/pre-commit

# S4 安全扫描器可直接对暂存区自检（只读，不写 Git 状态）
node scripts/git-security/scan.mjs --root=. --mode=staged --output=/tmp/git-compliance-selfcheck --quiet; echo "exit=$?"

# S5 同步脚本改造后复验（必须在 --dry 下确认无扫描绕过）
bash -n scripts/git-sync.sh
./scripts/git-sync.sh --dry
```
