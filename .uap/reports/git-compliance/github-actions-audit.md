# GitHub Actions 安全门禁审计草稿

> 状态：DRAFT，仅审计建议，未实施。审计时点：2026-12-03，工作区状态（含并行未提交改动）。
> 范围：`.github/workflows/*.yml` 共 9 个文件。

## 0. 工作流矩阵

| 工作流 | 触发 | 顶层权限 | continue-on-error | 第三方动作固定 SHA |
|---|---|---|---|---|
| `ci.yml` | push main / PR main（opened/synchronize/reopened） | `contents: read`, `pull-requests: read` | 17 处（证据采集步骤） | 是（actions/*、golangci-lint-action 等均完整 SHA） |
| `release-gate.yml` | `workflow_call` + `workflow_dispatch` | `contents: read` | 无 | 是 |
| `docker-build.yml` | push tags（排除 nightly*）+ 手动 | job 级权限下沉 | 无 | 是 |
| `docker-image-branch.yml` | 仅手动 | job 级权限下沉 | 无 | 是 |
| `electron-build.yml` | push tags（排除预发布）+ 手动 | 未设顶层，使用默认 | 无 | 是 |
| `release.yml` | push tags + 手动 | **顶层 `contents: write`** | 无 | 是（softprops/action-gh-release） |
| `nightly-full-audit.yml` | 定时 UTC 19:00 每日 + 手动 | `contents: read`, `issues: write` | 无 | 是 |
| `weekly-security-audit.yml` | 定时 UTC 周一 19:00 + 手动 | `contents: read`, `issues: write` | 无 | 是 |
| `sync-release-to-gitcode.yml` | 仅手动 | `actions: read`, `contents: read` | 无 | 是；调用第三方 reusable workflow 并固定 SHA |

结论：触发面、权限面和 SHA 固定整体良好；**主要缺口在"内容门禁"和"密钥扫描退出码被吞"**。

## 1. 发现与最小改造点

### C-01 `continue-on-error` 收集证据但最终门禁会兜底（PR 与 push 不完全一致）—— 风险：中

现状：`ci.yml` 的 UAP 步骤（`:117`–`:328`）普遍 `continue-on-error: true` + `if: always()`，目的是收集完整证据；`:357-380` 的 "Enforce UAP governance gate" 会逐项 `test "$X" = success`，因此在 push 上失败会阻断。
缺口：`:371` 的 `UAP_POST_AUDIT_VERIFY` 与 `ACCEPTANCE` 只在 `GITHUB_EVENT_NAME == push` 时强制；PR 事件即使 UAP 最终验收失败也只输出 `::warning::`（`:372`、`:352-356`），不会失败。
建议最小改造点：把 PR 上的 UAP 验收也纳入必需检查（至少要求 `ACCEPTANCE_OUTCOME=success` 或明确记录"PR 仅采集证据、由 push 门禁兜底"的策略）；不要简单删除所有 `continue-on-error`，否则会丢失诊断证据。

### C-02 发布门禁不检查提交实际内容 —— 风险：高

现状：`release-gate.yml` 是 `release.yml`、`docker-build.yml`、`electron-build.yml`、`docker-image-branch.yml` 的第一道依赖，检查 gofmt/vet/build/test、govulncheck、桌面密钥持久化测试、前端 typecheck/test/lint/design tokens。
缺口：**没有秘密扫描、没有忽略规则边界检查、没有"正式资产是否被误忽略"检查、没有 staged/tracked 敏感文件分类检查**。CI 中的 `uap verify-security` 只在 push 事件运行（`ci.yml:290`，`if: always() && github.event_name == 'push'`），PR 与 tag 发布路径都不执行。这意味着打 tag 发布可以绕过 CI 的内容门禁。
建议最小改造点：在 `release-gate.yml` 增加一个 `content-hygiene` job（或在 `backend` job 加一步），复用本地同一套检查器：
```bash
node scripts/git-security/scan.mjs --root=. --mode=workspace --output=/tmp/git-compliance-ci --quiet
```
并加入两条断言（对应草稿 gitignore-audit.md V1/V2）：
```bash
git check-ignore -v go.mod go.sum web/bun.lock 2>/dev/null && exit 1   # 正式资产被误忽略即失败
test -z "$(git ls-files -ci --exclude-standard | grep -v '<已审阅白名单>')"
```
`--mode=scan` 的具体参数以扫描器实际 CLI 为准（见 `scripts/git-security/scan.mjs`），实施前先本地试跑确认退出码语义。

### C-03 gitleaks 扫描结果被 `tee` 吞掉退出码 —— 风险：高

现状：`weekly-security-audit.yml:110-112` 与 `nightly-full-audit.yml:110-112`：
```bash
gitleaks dir . --no-banner --config .quality/gitleaks.toml | tee "$GITHUB_STEP_SUMMARY"
```
该 step 未设置 `set -o pipefail`，shell 退出码取 `tee` 的 0；gitleaks 即便发现秘密也会返回 0，`secrets` job 判定为成功，`:166` 的告警条件不会触发。
对照：同文件 `govulncheck` 步骤用 `if ! (...) | tee ...; then status=1; fi` 正确处理了管道退出码（weekly `:57-67`），说明这是遗漏而非设计。
建议最小改造点（两处各改一行）：
```bash
set -o pipefail
gitleaks dir . --no-banner --config .quality/gitleaks.toml | tee "$GITHUB_STEP_SUMMARY"
```
或写成 `gitleaks ... > report.txt` 后 `cat report.txt >> "$GITHUB_STEP_SUMMARY"`，确保非零退出能传播。改后必须做负向验证（见 V2）。

### C-04 `release.yml` 顶层 `contents: write` 权限过宽 —— 风险：低/中

现状：`release.yml:2-3` 顶层 `contents: write`，所有 job 继承；实际只有三个 `softprops/action-gh-release` 步骤需要写权限。
建议最小改造点：顶层改 `contents: read`，在三个发布 job 分别加 `permissions: contents: write`；`release-gate.yml` 调用仍保持只读。这样 CI 门禁与测试 job 即使被攻陷也无法写 releases。

### C-05 第三方 reusable workflow 与 SHA 固定 —— 基本通过，需补文档约束

现状：所有第三方 action 均固定完整 Commit SHA；`weekly-security-audit.yml:152-160` 还有机器检查（`uses:` 若 `@v*`/`@main`/`@master`/`@latest` 则失败）。`sync-release-to-gitcode.yml:244` 调用 `nvdacn/sync_to_gitcode/.../CreateReleaseOnGitCode.yaml@<完整 SHA>` 并传入 `GH_TOKEN`。
注意：`.github/workflows/weekly-security-audit.yml:72` 的 `actions/upload-artifact@cf430e03... # v4` 注释与同一 SHA 在 `ci.yml` 中的 `# v7.0.2` 不一致；SHA 固定有效，但注释会误导审查者。
建议最小改造点：修正注释为 `# v7.0.2`；为外部 reusable workflow 增加维护说明（SHA 更新需人工审查），并确保 pin 检查覆盖 `uses: <owner>/<repo>/.../file.yaml@<sha>` 形式（当前 `case @*/*` 判断不覆盖这种带路径写法，但完整 SHA 不含 `/`，不会误报，安全性不受影响）。

### C-06 `issues: write` 仅用于告警 —— 通过

现状：`nightly-full-audit.yml` 与 `weekly-security-audit.yml` 顶层 `issues: write`，`report` job 通过 `gh issue list/comment/create` 创建或更新 `quality-alert` issue；`nightly` 的 `release-gate` 调用处显式降为 `contents: read`（`:36`）。权限面可接受，不需要改造。

## 2. 验证命令（草稿，未执行写操作）

```bash
cd /Users/lincolnhu/uter

# V1 触发方式 / 权限 / 危害开关总览
for f in .github/workflows/*.yml; do
  echo "--- $f"
  grep -nE '^(on:|  push:|  pull_request:|  schedule:|  workflow_dispatch:|permissions:|  contents:|  issues:|  actions:)|continue-on-error: true|^      uses:' "$f" | head -60
done

# V2 gitleaks 管道退出码负向验证（改造前后各跑一次；不应输出任何秘密原文）
# 在临时目录放入一条可由 .quality/gitleaks.toml 命中的合成测试串，然后：
bash -c 'set -o pipefail; printf " SyntheticFinding=AKIA%s\n" "0000000000000000" | gitleaks stdin --no-banner --config .quality/gitleaks.toml | tee /tmp/gitleaks-check.txt'; echo "exit=$?"

# V3 第三方 action 是否全部固定 SHA
grep -rhoE 'uses: [^[:space:]]+' .github/workflows/*.yml | sort -u | grep -v '^\./' \
  | grep -vE '@[0-9a-f]{40}$' || echo 'all pinned'

# V4 发布门禁是否包含内容检查（期望出现 scan.mjs / gitleaks / check-ignore）
grep -nE 'git-security|gitleaks|check-ignore|ls-files -ci' .github/workflows/release-gate.yml || echo 'MISSING-CONTENT-GATE'

# V5 YAML 语法与差异检查（actionlint 若可用）
git diff --check -- .github/workflows
command -v actionlint >/dev/null 2>&1 && actionlint .github/workflows/*.yml || echo 'actionlint not installed'
```
