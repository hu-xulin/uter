# Git 全量合规治理：残余风险登记册

> 状态口径：`FULLY_VERIFIED` / `PARTIALLY_VERIFIED` / `IMPLEMENTED_NOT_VERIFIED` / `BLOCKED`。
> 本登记册只记录治理后仍存在、需要人工或外部权限处理的风险，不伪造 PASS。

## RR-01 高熵规则固有误报（P2，已接受）

- 现象：工作区扫描命中 `UTER-HIGH-ENTROPY-ASSIGNMENT` 675 项、`UTER-OPENAI-KEY` 33 项、`UTER-PRIVATE-KEY-BLOCK` 11 项；抽样为源码标识符（`strings.`、`payment_`）与测试合成凭据。
- 风险：误报可能淹没真实告警。
- 处置：不放宽规则（用户明确禁止降低检测能力）；提交门禁以 staged 模式为准，工作区扫描仅作审计取证。
- 缓解：所有输出经脱敏；行级豁免必须含负责人与有效期。
- 状态：`PARTIALLY_VERIFIED`。

## RR-02 UAP 证据链文件保留在仓库（P2，授权接受）

- 现象：107 个账本 + 108 个沙箱备份为运行态产物，但被 15 份 UAP 正式报告与账本 `backup_path` 引用，且 UAP `cmdRepairVerify` 依赖账本目录。
- 风险：仓库体积较大；运行态产物进入历史。
- 处置：按用户「不得破坏 UAP 功能、正式证据必须保留」要求保留跟踪，不执行历史重写。
- 状态：`PARTIALLY_VERIFIED`（证据链完整性已验证，体积风险接受）。

## RR-03 历史凭据审计覆盖缺口（P1）

- 现象：有界 gitleaks 全历史扫描（8225 提交 / 417MB / 16 命中）的 16 条经逐条复核全部为误报或无可用密钥本体，`main` 可达历史未发现真实可用凭据；但无界扫描 24 分钟未完成、1404 个提交差额与 >2MB blob 未获内容级验证。
- 风险：覆盖缺口内可能隐藏真实凭据。
- 处置：不在证据不足时执行历史重写；如需 FULLY_VERIFIED，须在更长预算下重跑无界扫描补齐覆盖。详见 `git-history-audit.md` §7。
- 状态：`PARTIALLY_VERIFIED`（有界扫描 PASS 结论成立，无界扫描 `BLOCKED/NOT_VERIFIED`）。

## RR-07 refs/stash 中的生产数据库快照（P0，已解决 2026-12-03）

- 现象：`refs/stash` 的提交 `8a33ec065`（`untracked files on main`）含 3 个 55,021,568 字节 SQLite 业务库快照（含 `users`/`api_key`/`token`/`session`/`passkey_credentials` 等表结构），另有 SHM/WAL。已确认不在 `main` 可达历史，`git log main -- '*one-api.db*'` 为空。
- 风险：若该 stash 曾被推送、被 CI fetch 或共享给他人，即构成数据泄露面。`git ls-remote origin` 确认远程无 stash ref，泄露面仅限本地。
- 处置（已获所有者授权）：先完整备份源码到仓库外 `/Users/lincolnhu/uter-stash-backup-20261203/`（28 个 untracked 源码逐文件 sha256 比对一致 + tracked 补丁 716375 字节）；用临时 index 剔除 5 个数据库 blob 后重建 untracked 提交 `bf0e37b9f` 与 stash 提交 `8449d5ea7`（保留全部源码），替换栈顶；`git reflog delete --rewrite stash@{1}` 移除旧风险条目；对 7 个已不可达的松散对象执行定点删除（3×55MB 快照 + SHM + 旧 stash/untracked commit + 旧 tree）。
- 验证：`git fsck --no-reflogs` 无损坏；风险 blob 与 `8a33ec065` 均 `git cat-file -e` 不存在；其余 5 条 stash 哈希逐一核对未变；HEAD 仍 `da06bc7d5`；未执行 `git gc`（避免影响并发会话悬空对象），对象库 882M → 845M。
- 状态：`RESOLVED`（P0 已闭环；如需轮换凭据由所有者另行评估，本审计未发现可用密钥本体）。

## RR-04 GitHub Actions 实际运行与分支保护（P1，已解决 2026-12-03）

- 现象：本地已创建 `.github/workflows/git-submission-security.yml`；远程 Actions 实际运行与 main 分支保护状态需要 GitHub 权限验证。
- 风险：本地 hook 可被 `--no-verify` 绕过，唯一可靠防线是远端 CI + 分支保护。
- 实测（2026-12-03 复核）：`gh api repos/hu-xulin/uter/branches/main/protection` → HTTP 200，`required_status_checks.strict=true`、contexts 含 `Workspace, staged-equivalent, history and artifact hygiene`（app_id 15368），`allow_force_pushes=false`、`allow_deletions=false`。执行摘要中的 HTTP 404 记录已过期。
- 缓解：远端 CI 已在 main push/PR 上真实运行并 SUCCESS（run `46952888580`）；分支保护现已强制该检查，直推绕过路径已关闭。
- 实测补充（2026-12-03 推送 `ec9da3216`）：GitHub 返回 `Bypassed rule violations for refs/heads/main: Required status check "Workspace, staged-equivalent, history and artifact hygiene" is expected`。证明因 `enforce_admins=false`，管理员直推仍可绕过必需检查；分支保护对非管理员 PR 有效，但非绝对防线。CI 仍在 push 上真实触发。
- 状态：`PARTIALLY_VERIFIED`（规则已配置；`enforce_admins=false` 的绕过缺口已实测确认，是否开启由仓库所有者决定）。

## RR-05 旧 nightly/weekly 工作流退出码问题（P1，已修复 2026-12-03）

- 现象：`github-actions-audit.md` 记录旧工作流中 gitleaks 被 `tee` 吞退出码，失败不阻断。
- 风险：旧门禁本身不可靠。
- 处置：`.github/workflows/nightly-full-audit.yml` 与 `weekly-security-audit.yml` 的 `Scan current tree` 步骤增加 `shell: bash` + `set -o pipefail`，使 gitleaks 非 0 时 pipeline 返回非 0。本地模拟验证：有 pipefail → exit 1，无 pipefail → exit 0，证明修复有效。新建的 `git-submission-security.yml` 仍为独立强制门禁。
- 状态：`RESOLVED`（本地行为已验证；远端下一次 nightly/weekly 运行属于调度触发，非本次提交门禁阻塞项）。

## RR-08 CI 主流程既有失败（P1，新发现 2026-12-03，属并行会话代码范围）

- 现象：推送 `ec9da3216` 后 CI run `47001523879` 中两个 job 失败：
  1. `Backend vet, build, and test`：提交 `3afda838d` 引入的 `controller/pricing_annotation_filter_test.go` 未通过 gofmt（两行 struct 字段对齐）。
  2. `UEQE review engine`：同上 gofmt 问题 + 提交 `1f6f7d85f` 引入的 `web/src/features/channels/components/upstream-model-selection.tsx:363` 触发 `react-hooks/exhaustive-deps`（`props` 依赖）。
- 归属核对：我本次提交 `ec9da3216` 仅含 2 个工作流 YAML（+4 行 pipefail），不含上述文件；两文件工作区干净、来自并行会话既有提交，非本次治理引入。
- 处置：按"不擅自修改并行会话功能代码"红线，未执行 gofmt -w 或改动 hooks 依赖；如实记录，需并行会话所有者确认修复。安全门禁 job（`Workspace, staged-equivalent, history and artifact hygiene`）在该 run 上仍 SUCCESS（`47001523827`），分支保护要求的检查项通过。
- 状态：`BLOCKED`（属并行会话代码范围，需所有者授权修复）。

## RR-06 并发会话未提交改动（P1）

- 现象：任务开始时工作区已有大量 `.uap/reports/*`、`.uap/state/*`、`docs/audit/evidence/pricing/*` 的未暂存修改（基线 92 项，当前 99 项）与 1677 个未跟踪文件。
- 风险：误暂存会混入他人改动，或覆盖用户数据。
- 处置：本治理只用显式路径暂存；禁止 `git add ./-A/--all`、`git reset --hard`、`git clean -fd`、`git checkout .`、`--no-verify`；提交后核对 `git show` 仅含预期文件。
- 状态：`PARTIALLY_VERIFIED`（流程约束已建立，最终提交需再次核对）。
