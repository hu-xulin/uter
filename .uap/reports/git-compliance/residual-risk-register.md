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

## RR-07 refs/stash 中的生产数据库快照（P0，需所有者授权）

- 现象：`refs/stash` 的提交 `8a33ec065`（`untracked files on main`）含 3 个 55,021,568 字节 SQLite 业务库快照（含 `users`/`api_key`/`token`/`session`/`passkey_credentials` 等表结构），另有 SHM/WAL。已确认不在 `main` 可达历史，`git log main -- '*one-api.db*'` 为空。
- 风险：若该 stash 曾被推送、被 CI fetch 或共享给他人，即构成数据泄露面。本次审计为避免暴露数据，仅读表名/字段名，未导出行数据。
- 处置：需仓库所有者确认后过期/丢弃对应 stash 条目并评估是否需轮换；本任务未执行任何 stash 删除或历史改写。
- 状态：`BLOCKED`（需所有者授权，禁止擅自 `git stash drop`/clear）。

## RR-04 GitHub Actions 实际运行与分支保护（P1，需远程权限）

- 现象：本地已创建 `.github/workflows/git-submission-security.yml`；远程 Actions 实际运行与 main 分支保护状态需要 GitHub 权限验证。
- 风险：本地 hook 可被 `--no-verify` 绕过，唯一可靠防线是远端 CI + 分支保护。
- 实测：`gh api repos/hu-xulin/uter/branches/main/protection` → HTTP 404 `Branch not protected`；rulesets 仅有 active 的 `BLOCK-UNAUTHORIZED-BRANCH-CREATION`（限制分支创建，不构成提交门禁）。
- 需所有者手动配置（本任务权限不足，标 `BLOCKED`）：在 Settings → Branches 启用 main 保护，勾选 "Require status checks to pass before merging"，并将 `Workspace, staged-equivalent, history and artifact hygiene`（工作流 `git-submission-security.yml` 的 job 名）设为必需状态检查；同时建议要求 PR、禁止 force push 与删除分支。
- 本地 hook 可被 `--no-verify` 绕过，未启用分支保护前远端 CI 是唯一强制防线；CI 已在 main push/PR 上触发。
- 缓解：远端 CI 已在 main push/PR 上真实运行并 SUCCESS（run `46952888580`）；但无分支保护时，拥有写权限者仍可通过非 PR 直推绕过检查。
- 状态：`BLOCKED`（需仓库所有者授权配置）。

## RR-05 旧 nightly/weekly 工作流退出码问题（P1）

- 现象：`github-actions-audit.md` 记录旧工作流中 gitleaks 被 `tee` 吞退出码，失败不阻断。
- 风险：旧门禁本身不可靠。
- 处置：新建的 `git-submission-security.yml` 为独立强制门禁，不依赖旧工作流；旧工作流修复需评估是否属于并发会话改动范围。
- 状态：`PARTIALLY_VERIFIED`。

## RR-06 并发会话未提交改动（P1）

- 现象：任务开始时工作区已有大量 `.uap/reports/*`、`.uap/state/*`、`docs/audit/evidence/pricing/*` 的未暂存修改（基线 92 项，当前 99 项）与 1677 个未跟踪文件。
- 风险：误暂存会混入他人改动，或覆盖用户数据。
- 处置：本治理只用显式路径暂存；禁止 `git add ./-A/--all`、`git reset --hard`、`git clean -fd`、`git checkout .`、`--no-verify`；提交后核对 `git show` 仅含预期文件。
- 状态：`PARTIALLY_VERIFIED`（流程约束已建立，最终提交需再次核对）。
