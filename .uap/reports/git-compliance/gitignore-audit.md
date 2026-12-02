# 忽略规则审计草稿（Git / Docker）

> 状态：DRAFT，仅审计建议，未实施。审计时点：2026-12-03，工作区状态（含并行未提交改动）。
> 审计范围：根目录 `.gitignore`、`web/.gitignore`、`.dockerignore`，以及所有实际生效的嵌套 `.gitignore`。
> 约定：不输出任何秘密原文；只列路径、规则、计数和命令。

## 0. 生效文件清单

| 文件 | 跟踪状态 | 说明 |
|---|---|---|
| `.gitignore` | 已跟踪 | 根级主忽略规则，工作区末尾新增了凭据/DB/日志/临时文件规则（尚未提交） |
| `web/.gitignore` | 已跟踪 | 前端子目录规则，含 `.auth/`、视觉产物与基线例外 |
| `.dockerignore` | 已跟踪 | 构建上下文排除，工作区末尾新增凭据类规则（尚未提交） |
| 其他嵌套 `.gitignore` | 无 | `git ls-files '*.gitignore'` 仅上述两个；`find` 亦仅上述两个 |
| `.git/info/exclude` | 无自定义项 | 仅 Git 默认注释 |
| 全局 excludes `~/.gitignore_global` | 2 条 | 仅 `*~`、`.DS_Store`，无宽泛源码忽略 |

## 1. 结论摘要

- **通过项**：`go.mod`、`go.sum`、`web/bun.lock`、`UAP/`、`UDS/`、`.github/workflows/`、`docs/`、`scripts/`、测试目录、视觉基线均未被忽略（见 V1）。
- **主要风险 1**：大量本机审计状态文件未跟踪且未被忽略，`git add -A` / `scripts/git-sync.sh --all` 会一次性纳入约 1671 个文件（G-03）。
- **主要风险 2**：37 个**已跟踪**文件命中当前忽略规则；`.gitignore` 对已跟踪文件无效，必须靠 staged diff 审查（G-02）。
- **主要风险 3**：`*.pem` 未覆盖；宽泛目录模式可能误伤未来新增的同名正式目录（G-04、G-05）。

## 2. 逐项发现与最小改造点

### G-01 正式资产误忽略检查 —— 通过（无需改造）

现状：`git check-ignore -v` 对下列路径均无输出：
`go.mod`、`go.sum`、`web/bun.lock`、`web/package.json`、`web/.gitignore`、`.github/workflows`、`.dockerignore`、`.env.example`、`docs`、`scripts`、`UAP`、`UDS`、`web/e2e/visual`、`web/visual-regression`、`web/e2e/visual/baseline.json`。
`web/.gitignore` 明确保留像素基线 `e2e/visual/*.spec.ts-snapshots/*.png` 与 `visual-regression/baseline.json`，仅忽略 `.visual-snapshots/`、`.visual-e2e/`、`.auth/`（含登录 Cookie）等可再生/敏感产物。
风险：无。注意不要为清理本地状态而整体忽略 `.uap/`、`docs/`、`web/`（与既有 P0 规范 §4 冲突）。
建议最小改造点：保持现状；任何新增忽略规则都必须先跑 V1 复验。

### G-02 已跟踪文件命中忽略规则 —— 风险：中

现状：`git ls-files -ci --exclude-standard` 返回 37 项：
- `.uap/reports/UAP-FINAL-REMEDIATION-LOGS/*.log`（约 25 个）、`.uap/reports/baseline-2026-11-13/*.log`（12 个）被新增的 `*.log` 命中；
- `.uap/state/fingerprint-probe-*.tmp`（2 个）被 `*.tmp` 命中；
- `.claude/skills/*/SKILL.md`（3 个）被 `.claude` 命中。
风险：`git add -u` / 提交不会因 ignore 而排除这些已跟踪文件；若它们被移出索引再用 `git add -A` 重建，则不会再被纳入，造成证据丢失。另一方向上，未来若有人把真实日志写进这些路径，ignore 不会提供保护。
建议最小改造点：
1. 把根级 `*.log` / `*.log.*` 收敛为精确路径，例如 `.uap/reports/**/*.log`（保留对 UAP 日志的排除，不再全局误伤；注意已跟踪文件需单独处置，不能靠 ignore 清除）。
2. 若 `.claude/skills/*/SKILL.md` 属于正式资产，增加显式放行 `!.claude/skills/**/SKILL.md`（须位于 `.claude` 规则之后）；否则走单独的"移出跟踪"授权流程，不在本次草稿中决定。
3. 不要删除或整体忽略 `.uap/`：其中规范、状态 JSON 与正式证据需保留。

### G-03 本地状态未排除 —— 风险：中高

现状（`git ls-files --others --exclude-standard` 计数）：
- `.uap/evidence/` 1226 个；`docs/audit/evidence/` 429 个；`.uap/state/` 16 个；`.uap/reports/` 1 个。
- 三个命名敏感但未忽略的证据文件：`docs/audit/evidence/pricing/LIVE-SNAPSHOT-20261202.json`、`docs/audit/evidence/pricing/before-audit-20261202-131901/API-SNAPSHOT.json`、`docs/audit/evidence/upstream-monitor/TOKEN-ESTIMATOR-EVIDENCE.json`。按凭据模式扫描命中计数为 0（仅计数，未读取/输出原文）。
风险：`scripts/git-sync.sh --all`（`git add -A`）或任意宽泛暂存会把约 1671 个本机运行状态纳入提交；其中可能含请求/响应正文、临时探针输出。它们未被 ignore 也不代表是正式证据。
建议最小改造点：
1. 首选在**提交入口**做路径白名单与逐文件审查（见 ai-submission-audit.md），不改 ignore 的目录边界。
2. 若确认为一次性运行状态，由 owner 逐目录确认后新增**精确**规则 `.uap/evidence/`、`.uap/state/`、`docs/audit/evidence/`；添加前必须用 `git ls-files <目录>` 确认没有已跟踪的正式证据会被"逻辑上遮蔽"。
3. 对上述三个 JSON 做人工字段审查后再决定是否纳入；不得因文件名含 SNAPSHOT/TOKEN 就认定安全或危险。

### G-04 凭据与密钥命名覆盖 —— 基本通过，一处明确缺口

现状：`.gitignore` 与 `web/.gitignore` 均已覆盖 `.env.*`（并显式放行 `!.env.example`/`!.env.sample`/`!.env.template`）、`*.key`、`*.p12`、`*.pfx`、`*.jks`、`*.keystore`、`id_rsa`、`id_ed25519`、`credentials.json`、`service-account.json`；DB/日志/备份变体已覆盖。`.dockerignore` 同步了同一组规则并保留 `!THIRD-PARTY-LICENSES.md`。
缺口：P0 规范 §2.1 点名的 `*.pem` 未覆盖；仓库当前无 `.pem` 文件，补规则零副作用，但需注意将来若引入公开证书 `.pem` 应逐文件审查放行。
建议最小改造点：在两个 `.gitignore` 与 `.dockerignore` 的密钥段补 `*.pem`（可选 `*.crt` 不补，避免误伤公开证书）。

### G-05 宽泛目录模式 —— 风险：低（watch）

现状：根 `.gitignore` 的 `logs`、`upload`、`build` 不带前导 `/`，按 Git 语义匹配任意层级；`.dockerignore` 的 `logs`、`data`、`upload`、`build` 亦为宽泛模式。
实例：`controller/logs`、`model/logs`、`service/logs` 当前无跟踪文件；`web/src/features/usage-logs/data` 下有 1 个已跟踪文件（Docker 侧按注释语义仅匹配根级，暂未受影响）。
风险：未来若在 `docs/`、`web/src/` 下新增同名正式目录（fixture、文档资源），会在 `git add <显式路径>` 时被静默跳过，且 `git check-ignore` 才能发现。
建议最小改造点：若只需排除根级产物，改为 `/logs`、`/upload`、`/build`、`.dockerignore` 中 `/logs`、`/data`、`/upload`、`/build`；改后必须复验 V1 与 V2。此项优先级低于 G-03，可在 owner 确认目录用途后再定。

## 3. 验证命令（草稿，未执行写操作）

```bash
# V1 正式资产未被误忽略（期望全部输出 [NOT IGNORED]）
cd /Users/lincolnhu/uter
for p in go.mod go.sum web/bun.lock .github/workflows docs scripts UAP UDS \
         web/e2e/visual web/visual-regression web/e2e/visual/baseline.json; do
  printf '%-42s' "$p"; git check-ignore -v "$p" || echo '[NOT IGNORED]'
done

# V2 已跟踪且被忽略的文件（期望仅列出已评估的白名单/日志）
git ls-files -ci --exclude-standard

# V3 未跟踪且未忽略的本机状态计数（改造前后对比）
for d in .uap/evidence docs/audit/evidence .uap/state .uap/reports; do
  printf '%-25s ' "$d"; git ls-files --others --exclude-standard "$d" | wc -l
done

# V4 Docker 上下文是否误伤正式资产（只列路径，不构建）
git diff -- .dockerignore
grep -nE '^(/)?(logs|data|upload|build)$|!THIRD-PARTY-LICENSES' .dockerignore

# V5 忽略规则改动后的差异审计
git diff --check -- .gitignore web/.gitignore .dockerignore
git diff -- .gitignore web/.gitignore .dockerignore
```
