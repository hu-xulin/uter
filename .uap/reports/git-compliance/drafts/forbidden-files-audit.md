# Git 全量合规治理：禁用/受限文件审计草稿

> 只读审计草稿。未修改任何源码、配置、脚本；未执行 `git add/commit/push/reset/clean/checkout` 等写操作；未删除任何文件。
> 敏感信息仅报告路径、行号、规则名与脱敏指纹，不输出任何真实密钥、密码或 Token 原文。

## 1. 审计基线与统计

- 仓库：`/Users/lincolnhu/uter`
- 分支：`main`，HEAD：`1814acddae0d1f9f374cff3bae73e82af03447e9`
- 生成时间（UTC）：`2026-12-02T18:08:08.763114+00:00`
- 枚举口径：已跟踪=`git ls-files`；未跟踪非忽略=`git ls-files --others --exclude-standard`；暂存=`git diff --cached --name-only`。
- 合计 **12432** 个文件：tracked **10731**，untracked **1701**，staged **0**。

| 分类 | 含义 | tracked | untracked | staged | 合计 |
|---|---|---:|---:|---:|---:|
| A | 必须保留 | 4932 | 16 | 0 | 4948 |
| B | 绝对禁止 | 215 | 16 | 0 | 231 |
| C | 条件允许 | 5571 | 1662 | 0 | 7233 |
| D | 历史遗留 | 13 | 7 | 0 | 20 |
| E | 无法确定 | 0 | 0 | 0 | 0 |

完整逐文件记录见 `drafts/file-inventory.json`（含 path/type/git_status/size_bytes/module/purpose_guess/category/formal_asset/sensitive_possible/reproducible/recommended_action/reason）。

## 2. B 类：绝对禁止提交的文件

### 修复沙箱/账本/备份为一次性运行态与私有状态，禁止提交（231 个；tracked 215 / staged 0 / untracked 16）

- 建议操作：从 Git 移除跟踪（保留工作区文件）并加入忽略
- 代表路径：
  - `.uap/state/repair-ledger/UAP-RREPAIR-1794538989511-ce327e.json`（tracked，type=runtime_state）
  - `.uap/state/repair-ledger/UAP-RREPAIR-1794566356873-86eec3.json`（tracked，type=runtime_state）
  - `.uap/state/repair-ledger/UAP-RREPAIR-1794585263037-63c283.json`（tracked，type=runtime_state）
  - `.uap/state/repair-ledger/UAP-RREPAIR-1794585319718-340fab.json`（tracked，type=runtime_state）
  - `.uap/state/repair-ledger/UAP-RREPAIR-1794585723364-5dac57.json`（tracked，type=runtime_state）
  - `.uap/state/repair-ledger/UAP-RREPAIR-1794585827449-e656eb.json`（tracked，type=runtime_state）
  - …… 其余 225 个见 JSON 清单

## 3. C 类：条件允许，需逐项审查

### 结构含 git_head/工作区指纹/执行记录，属 UAP 可复核证据，按条件允许（4749 个；tracked 3531 / staged 0 / untracked 1218）

- 建议操作：保留跟踪（正式证据，纳入前复核敏感信息）
- 代表路径：
  - `.uap/evidence/UAP-EV-20261113030342-1e3f21d2.json`（tracked，type=evidence）
  - `.uap/evidence/UAP-EV-20261113030342-20cc1eb2.json`（tracked，type=evidence）
  - `.uap/evidence/UAP-EV-20261113030342-375d5e8d.json`（tracked，type=evidence）
  - `.uap/evidence/UAP-EV-20261113030342-becc5e9f.json`（tracked，type=evidence）
  - `.uap/evidence/UAP-EV-20261113030342-c6934c0c.json`（tracked，type=evidence）
  - …… 其余 4744 个见 JSON 清单

### 审计证据材料，可能含真实页面截图，需确认无隐私/凭据（1148 个；tracked 721 / staged 0 / untracked 427）

- 建议操作：逐项审查后决定
- 代表路径：
  - `docs/audit/evidence/pricing/API-SNAPSHOT.json`（tracked，type=data）
  - `docs/audit/evidence/pricing/AUTH-STATE.json`（tracked，type=data）
  - `docs/audit/evidence/pricing/BROWSER-CARDS.json`（tracked，type=data）
  - `docs/audit/evidence/pricing/BROWSER-MATRIX.json`（tracked，type=data）
  - `docs/audit/evidence/pricing/BROWSER-REPORT.json`（tracked，type=data）
  - …… 其余 1143 个见 JSON 清单

### 图片资产，需确认是否为正式资产且无隐私（586 个；tracked 586 / staged 0 / untracked 0）

- 建议操作：逐项审查后决定
- 代表路径：
  - `assets/screenshots/dashboard.en.jpg`（tracked，type=image）
  - `assets/screenshots/dashboard.zh-CN.jpg`（tracked，type=image）
  - `assets/screenshots/models.en.jpg`（tracked，type=image）
  - `assets/screenshots/models.zh-CN.jpg`（tracked，type=image）
  - `assets/screenshots/plugin-marketplace.en.jpg`（tracked，type=image）
  - …… 其余 581 个见 JSON 清单

### UAP 报告/状态文件，可能为正式证据或运行态，需逐项确认（226 个；tracked 223 / staged 0 / untracked 3）

- 建议操作：逐项审查后保留（正式证据可跟踪）
- 代表路径：
  - `.uap/reports/ACCESSIBILITY-RESULTS.json`（tracked，type=data）
  - `.uap/reports/AGENT-COMPLIANCE-REPORT.md`（tracked，type=data）
  - `.uap/reports/AGENT-VERIFICATION-REPORT.md`（tracked，type=data）
  - `.uap/reports/AUDIT-COMMANDS.json`（tracked，type=data）
  - `.uap/reports/AUDIT-REPORT.json`（tracked，type=data）
  - …… 其余 221 个见 JSON 清单

### 测试探针运行记录，属一次性测试数据（189 个；tracked 181 / staged 0 / untracked 8）

- 建议操作：逐项审查后决定，测试用证据一般不纳入
- 代表路径：
  - `.uap/evidence/UAP-EV-TEST-20261112110157-67704179.json`（tracked，type=evidence）
  - `.uap/evidence/UAP-EV-TEST-20261112110221-fc0cdd84.json`（tracked，type=evidence）
  - `.uap/evidence/UAP-EV-TEST-20261112110235-cd846fe0.json`（tracked，type=evidence）
  - `.uap/evidence/UAP-EV-TEST-20261112121710-dddf1c9e.json`（tracked，type=evidence）
  - `.uap/evidence/UAP-EV-TEST-20261112142321-e916bfe1.json`（tracked，type=evidence）
  - …… 其余 184 个见 JSON 清单

### 配置/数据文件，需确认无生产密钥、私有 URL 或用户数据（159 个；tracked 155 / staged 0 / untracked 4）

- 建议操作：逐项审查后决定
- 代表路径：
  - `.github/FUNDING.yml`（tracked，type=config）
  - `.github/ISSUE_TEMPLATE/bug_report.yml`（tracked，type=config）
  - `.github/ISSUE_TEMPLATE/bug_report_en.yml`（tracked，type=config）
  - `.github/ISSUE_TEMPLATE/config.yml`（tracked，type=config）
  - `.github/ISSUE_TEMPLATE/feature_request.yml`（tracked，type=config）
  - …… 其余 154 个见 JSON 清单

### 文档需确认含正式内容（140 个；tracked 140 / staged 0 / untracked 0）

- 建议操作：审查后决定
- 代表路径：
  - `.agents/github/ISSUE.md`（tracked，type=documentation）
  - `.agents/github/PR.md`（tracked，type=documentation）
  - `.agents/rules/billing.md`（tracked，type=documentation）
  - `.agents/skills/i18n-translate/SKILL.md`（tracked，type=documentation）
  - `.agents/skills/shadcn-ui/SKILL.md`（tracked，type=documentation）
  - …… 其余 135 个见 JSON 清单

### 被 UAP 验收/证据清单引用并绑定完整性指纹；但日志含本机绝对路径与运行输出，需复核脱敏（32 个；tracked 32 / staged 0 / untracked 0）

- 建议操作：保留跟踪但脱敏复核，不得新增含敏感原文的日志
- 代表路径：
  - `.uap/reports/UAP-FINAL-REMEDIATION-LOGS/bash-_Users_lincolnhu_uter_scripts_phase2-test-stack.sh-start.log`（tracked，type=log）
  - `.uap/reports/UAP-FINAL-REMEDIATION-LOGS/bash-_Users_lincolnhu_uter_scripts_phase2-test-stack.sh-stop.log`（tracked，type=log）
  - `.uap/reports/UAP-FINAL-REMEDIATION-LOGS/env-bun---version.log`（tracked，type=log）
  - `.uap/reports/UAP-FINAL-REMEDIATION-LOGS/env-git---version.log`（tracked，type=log）
  - `.uap/reports/UAP-FINAL-REMEDIATION-LOGS/env-go---version.log`（tracked，type=log）
  - …… 其余 27 个见 JSON 清单

### 新增钩子脚本，需确认内容与门禁规则一致后纳入（2 个；tracked 0 / staged 0 / untracked 2）

- 建议操作：审查后纳入 Git 跟踪
- 代表路径：
  - `.githooks/commit-msg`（untracked，type=script）
  - `.githooks/pre-push`（untracked，type=script）

### 扩展名为 .env 但内容为门禁策略参数，脱敏检查未见真实凭据，按配置类条件允许（1 个；tracked 1 / staged 0 / untracked 0）

- 建议操作：保留跟踪（已确认仅策略参数，无真实密钥）
- 代表路径：
  - `.quality/policy.env`（tracked，type=config）

### 模板文件经抽样确认仅含占位符，可按条件允许纳入（1 个；tracked 1 / staged 0 / untracked 0）

- 建议操作：保留跟踪（已确认仅占位符，无真实凭据）
- 代表路径：
  - `.env.example`（tracked，type=template）

## 4. D 类：历史遗留

### 根目录一次性报告或工作草稿，疑似历史遗留（17 个；tracked 10 / staged 0 / untracked 7）

- 建议操作：确认是否仍需跟踪，否则移除
- 代表路径：
  - `reports/channel-excel-config-recheck-20261202.html`（tracked，type=documentation）
  - `reports/channel-excel-config-verification-20261202.html`（tracked，type=documentation）
  - `reports/claude-basic-billing-verification-20261202.md`（untracked，type=documentation）
  - `reports/internal-channels-group-zero-20261202.html`（untracked，type=documentation）
  - `reports/monitor-page-width-alignment-20261202.html`（untracked，type=documentation）
  - `reports/pricing-5issues-independent-review-20261202.html`（untracked，type=documentation）
  - …… 其余 11 个见 JSON 清单

### 历史上已跟踪的临时或备份文件，疑似遗留，应清理跟踪（2 个；tracked 2 / staged 0 / untracked 0）

- 建议操作：从 Git 移除跟踪（保留工作区）并加入忽略
- 代表路径：
  - `.uap/state/fingerprint-probe-43727.tmp`（tracked，type=temporary）
  - `.uap/state/fingerprint-probe-55255.tmp`（tracked，type=temporary）

### 文件名明确标记为废弃，疑似历史遗留（1 个；tracked 1 / staged 0 / untracked 0）

- 建议操作：从 Git 移除跟踪或确认是否仍被引用
- 代表路径：
  - `docs/design-system/DEPRECATED-REGISTRY.json`（tracked，type=data）

## 5. E 类：无法确定

本次按路径/扩展名规则对全部 12432 个文件完成归类，无无法判断项（E=0）。
对第 7 节两个争议对象已通过代码/CI/文档引用核查给出明确判断，未列入 E。

## 6. 重点专项检查

| 检查项 | 代表路径 | tracked/staged | 分类 | 依据 | 建议操作 |
|---|---|---|---|---|---|
| .env 变体 | `.env`（未跟踪/被忽略）、`.env.example`（tracked）、`.quality/policy.env`（tracked） | 否/0 | B / C / C | 根 `.env` 含疑似真实凭据；`.env.example` 抽样仅占位符；`policy.env` 为门禁策略参数 | 根 `.env` 保持未跟踪并确认忽略规则；模板与策略配置保留 |
| 数据库文件 | `one-api.db`、`one-api.db-wal`、`one-api.db-shm`、`one-api.db.bak-*`、`uter.db` | 否/0 | B | SQLite 主库/WAL/SHM/备份，含真实用户与运行数据 | 保持未跟踪，确认 .gitignore 覆盖，禁止提交 |
| 日志 | `.uap/reports/UAP-FINAL-REMEDIATION-LOGS/*.log`（32）、`.uap/reports/baseline-2026-11-13/*.log`（10） | 是/0 | C | 被 UAP 证据链与完整性指纹绑定；部分含本机绝对路径 | 保留跟踪前脱敏复核，禁止新增含敏感原文日志 |
| 构建产物 | `router/web/dist/index.html`、`router/web/dist/docs-content/index.html` | 是/0 | A | CI 与构建链依赖的最小测试夹具 | 保留跟踪 |
| 缓存/私有状态 | `.playwright-cli/`、`.db-rescue/`、`.workbuddy-ai/`、`.claude/skills/`（正式定义）、`tsgo-cache/`、`node_modules/` | 否/0 | B / A | 工具缓存与 AI 私有状态；`.claude/skills/` 为正式技能定义 | 缓存保持忽略；skills 定义保留 |
| 证书私钥 | 未发现 tracked 的 `.key/.p12/.pfx/.jks/.keystore/私钥 .pem` | 否/0 | — | 模式扫描 0 命中 | 维持现状 |
| 备份/临时文件 | `.uap/state/fingerprint-probe-43727.tmp`、`fingerprint-probe-55255.tmp` | 是/0 | D | 历史遗留的临时探针文件 | 从 Git 移除跟踪（保留工作区）并加入忽略 |
| 用户数据 | `one-api.db*`、`logs/`、`data/` 下运行数据 | 否/0 | B | 真实运行/用户数据，禁止进入版本库 | 保持未跟踪并确认忽略 |

## 7. 可疑已跟踪文件的引用核查

### 7.1 `.uap/reports/UAP-FINAL-REMEDIATION-LOGS/*.log`（32 个，tracked）

- 引用证据：`.uap/tools/final-remediation-run.mjs:40,81` 负责生成日志目录；`.uap/reports/FINAL-ACCEPTANCE.json:677-692`、`.uap/reports/REMEDIATION-BASELINE.json:55-67`、`.uap/reports/UAP-FINAL-REMEDIATION-RESULTS.json:33-177` 将日志路径写入验收结论、基线与执行结果并绑定指纹。
- 判断：日志是 UAP 证据链的可复核组成部分，`git rm --cached` 会破坏验收证据的可复现性，因此**不能仅从 Git 移除跟踪**；分类 C（条件允许）。
- 风险：日志文件名含 `/Users/...` 绝对路径片段；抽样 3 个日志正文出现 `/Users/` 路径 3 处/文件，属本机信息。建议脱敏复核后再决定是否保留跟踪，不得新增含敏感原文的日志。

### 7.2 `router/web/dist/index.html` 与 `router/web/dist/docs-content/index.html`（tracked）

- 内容：分别为 54/59 字节的 `<!doctype html>...test fixture...`，是最小占位测试夹具。
- 引用证据：`.github/workflows/ci.yml`、`nightly-full-audit.yml`、`release-gate.yml` 引用 `dist/index.html`；`scripts/make-frontend-placeholder.sh` 生成同类骨架；`main.go:51-57` 用 `//go:embed web/dist` 要求产物存在；`main_docs_test.go`、`scripts/quality/ensure-go-embed-artifacts.sh` 依赖该前置条件。
- 判断：属于构建/测试链明确要求跟踪的测试夹具，**不能从 Git 移除跟踪**；分类 A（必须保留），建议保留。

## 8. 敏感信息脱敏扫描摘要（不输出原文）

| 对象 | 状态 | 规则 | 位置 | 脱敏指纹 | 结论 |
|---|---|---|---|---|---|
| `.env` | 未跟踪/被忽略 | password_kv | L45 | `2ae***(len=96,sha256:810cf670)` | 疑似真实凭据，绝对禁止提交 |
| `.env.example` | tracked | password_kv | L15/L21/L25 | `__C***(len=25~28,sha256:928ffd90/c9c7ee8d/266f4afe)` | 占位符，模板安全 |
| UAP 跟踪日志 | tracked | absolute_path | 抽样 3 文件各 3 处 | 路径片段 `/Users/...` | 本机路径信息，需脱敏复核 |

说明：本草稿的脱敏抽样不替代仓库既定扫描器。`../scan-results.json` 记录 gitleaks staged 扫描 `status=PASS, findings=0`（由并行执行器产出），当前 staged 文件数为 0。

## 9. 被忽略但高风险的工作区文件（未纳入 Git）

| 路径 | 大小 | 分类 | 建议 |
|---|---:|---|---|
| `.env` | 3487 | B | 保持未跟踪并确认忽略规则 |
| `one-api.db` | 61411328 | B | 保持未跟踪并确认忽略规则 |
| `one-api.db-wal` | 4321912 | B | 保持未跟踪并确认忽略规则 |
| `one-api.db-shm` | 32768 | B | 保持未跟踪并确认忽略规则 |
| `one-api.db.bak-20261117-094002` | 21934080 | B | 保持未跟踪并确认忽略规则 |
| `one-api.db.bak-deselect-anomaly-20261202-193643` | 59965440 | B | 保持未跟踪并确认忽略规则 |
| `uter-bin` | 181553944 | B | 保持未跟踪并确认忽略规则 |
| `uter-bin.bak-20261202-1839` | 181508832 | B | 保持未跟踪并确认忽略规则 |
| `logs/` | 3264 | B | 保持未跟踪并确认忽略规则 |
| `.db-rescue/` | 352 | B | 保持未跟踪并确认忽略规则 |
| `.playwright-cli/` | 1696 | B | 保持未跟踪并确认忽略规则 |
| `.workbuddy-ai/` | 128 | B | 保持未跟踪并确认忽略规则 |
| `node_modules/` | 128 | B | 保持未跟踪并确认忽略规则 |
| `tsgo-cache/` | 192 | B | 保持未跟踪并确认忽略规则 |
| `.DS_Store` | 47108 | B | 保持未跟踪并确认忽略规则 |
| `FONT-SIZE-COMPLIANCE-REPORT.html` | 1287584 | C | tracked；大型 HTML 报告，需确认是否正式资产 |

## 10. 建议操作清单

1. 提交前先记录 `git status --short` 基线，禁止 `git add .` / `git add -A` / `git add --all`，只暂存明确路径。
2. 对 B 类：已跟踪的（修复沙箱/账本/临时探针）执行 `git rm --cached -- <path>` 移除跟踪并保留工作区，补齐 `.gitignore`；未跟踪的保持忽略。
3. 对 D 类：确认无引用后移除跟踪并归档，不要直接删除工作区文件。
4. 对 C 类：逐文件确认用途、来源、敏感性与可复现性；UAP 证据/日志在脱敏复核前保留跟踪。
5. 对 A 类：保留跟踪，不得因隐藏目录、体积或生成方式误加入忽略。
6. 若发现历史中已提交的真实凭据，按安全事件处理（撤销/轮换并按授权流程清理历史），仅删除当前文件或加 ignore 不算解决。
