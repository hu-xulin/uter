# Git 提交安全与文件纳入规范

**编号：** UAP-10-001
**状态：** IMPLEMENTED_NOT_VERIFIED
**版本：** 1.1.0
**领域：** security
**关键级别：** P0

> 本文件是 Git 提交安全与文件纳入的**唯一权威正文**，同时承担 UAP-10-001 的注册规范职责。
> 历史上另有一份只做注册接入、不重述细则的注册壳文件，已合并入本文件第 9 节，
> 不再单独维护——同一规则只保留一处定义。

**规范级别：P0（提交安全门禁）**  
**适用对象：** 所有开发者、WorkBuddy、Qoder、Codex 及其他 AI Agent  
**适用范围：** Uter 仓库所有分支、提交、推送、自动化发布和代码生成任务  
**权威原则：** 本规范与 `AGENTS.md`、UAP 安全规范共同生效；冲突时采用更严格的规则。

## 1. 目标与不可违反原则

GitHub 是源代码与可复现工程资产的版本库，不是本机运行状态、生产数据、凭据、缓存或临时工作区的备份位置。

任何 AI 在执行 `git add`、`git commit`、`git push`、自动同步脚本或 GitHub API 写入之前，必须完成本规范的提交前审查。

1. 默认拒绝纳入不确定文件；不能判断是否应提交时，停止提交并报告，不得猜测。
2. 只提交完成当前任务所必需、可解释、可复现、无敏感数据的文件。
3. `.gitignore` 只影响未跟踪文件；已跟踪文件仍可能被提交，必须检查 Git index 和 staged diff。
4. 不得通过重命名、压缩、编码、改扩展名、复制到其他目录或打包等方式绕过敏感文件检查。
5. 不得为让检查通过而删除测试、审计证据、质量门禁或降低扫描规则。
6. 不得清理、覆盖、重置或提交用户已有的未提交改动。先记录 `git status --short`，只暂存本任务明确变更的路径。
7. 不得使用 `git add -A`、`git add .` 或 `git add --all` 作为默认暂存方式；不得使用 `git clean`、破坏性 reset 或强制推送规避检查。
8. 发现疑似真实凭据时，不得在终端输出、报告、聊天或测试快照中回显完整值；只报告文件路径、类型、行号和脱敏指纹。

## 2. 禁止提交的文件与内容

以下项目无论位于仓库哪个目录，原则上均不得进入 Git 历史。

### 2.1 凭据、密钥与认证材料（绝对禁止）

- 真实环境变量文件：`.env`、`.env.local`、`.env.development`、`.env.production`、`.env.*.local` 等。
- 私钥与密钥容器：`*.key`、`*.pem`（若确认为私钥/混合证书容器）、`*.p12`、`*.pfx`、`*.jks`、`*.keystore`、SSH 私钥、云厂商凭据文件。
- 云服务账户 JSON、服务账号密钥、OAuth client secret、Webhook secret、签名密钥、JWT secret、加密主密钥。
- 数据库 DSN/连接串中包含的真实用户名、密码、访问令牌。
- API Key、Bearer Token、Cookie、Session、Refresh Token、Personal Access Token、支付商户私钥/证书、真实回调签名材料。
- `secrets/`、`credentials/`、`private/` 等目录中的真实凭据。

允许提交的例外仅限明确的模板文件，例如 `.env.example`、`.env.sample`、`.env.template`；模板必须使用明显虚构的占位符，不得包含可用凭据、真实域名下的敏感路径或真实账户标识。例外必须逐文件检查，不能仅凭文件名放行。

### 2.2 数据库、用户数据与运行数据（绝对禁止）

- SQLite、MySQL、PostgreSQL、ClickHouse 等数据库文件及其快照、转储、日志、WAL/SHM/journal 文件。
- 本地/生产数据库备份、恢复快照、脱敏不充分的数据导出。
- 用户资料、账户、API Key、Token 使用记录、请求/响应正文、账单、充值/退款、支付回调原文。
- 上传文件、用户附件、对象存储下载副本、运行时生成的文件。
- 本地数据目录、救援目录、临时恢复目录。

数据库迁移源码、schema、fixture 和明确构造的合成测试数据可以提交；必须证明不含真实用户数据、生产快照或凭据。

### 2.3 日志、调试和诊断产物（禁止提交）

- `*.log`、日志轮转文件、崩溃转储、core dump、诊断包。
- 含 Authorization、Cookie、API Key、用户输入/输出、真实请求头/响应体的调试记录。
- 临时抓包、HAR、浏览器网络导出、屏幕录像、调试页面快照。
- 本地 profiling、trace、heap、coverage 和性能采样文件。

经人工/自动脱敏后专门整理、用于稳定回归的最小测试样例可以提交，但必须移除所有真实身份、凭据和业务数据。

### 2.4 构建产物、依赖安装和缓存（禁止提交）

- Go/前端/Electron 编译产物、可执行文件、对象文件、临时二进制。
- `node_modules/`、`vendor/`（除非某项依赖被明确决策为必须 vendoring）、Bun/npm/pnpm/yarn 下载缓存。
- `dist/`、`build/`、打包目录、临时安装目录、增量编译缓存。
- 测试运行报告、Playwright trace/blob/report、临时截图、Vitest 报告、coverage 文件。
- IDE 索引、操作系统元数据、编辑器临时文件、交换文件。
- AI Agent 本地会话、聊天记忆、任务运行时状态、私有工作区、自动生成的临时计划和本地审计草稿。

注意：被项目明确作为测试基准的截图、哈希基线或 fixture 不属于临时截图；应按第 4 节判断。

### 2.5 本机配置和个人工作区（禁止提交）

- IDE 用户配置、工作区绝对路径、个人调试配置、机器专属脚本参数。
- 本地 hosts、代理、证书信任、私有 SSH 配置、个人 shell 历史。
- 临时 patch、编辑器备份、交换文件、个人 TODO/草稿。
- 其他项目的 clone、副本或构建目录（包括误放入 Uter 工作区的独立仓库）。

## 3. 需要审查后才能提交的文件

以下文件不是一律禁止，但必须逐项确认：

| 文件类别 | 允许提交的条件 | 必须拒绝的情况 |
|---|---|---|
| `.env.example` / 配置模板 | 仅占位符、无真实凭据 | 真实 Key、密码、账户或生产连接串 |
| YAML/JSON/TOML 配置 | 通用默认值、可复现、无本机信息 | 生产密钥、私有 URL、账户信息 |
| JSON/CSV/SQL 数据 | 明确合成数据或公开数据，已审查字段 | 用户数据、生产导出、账单/支付数据 |
| 测试快照/fixture | 稳定、必要、可重复、完全脱敏 | Cookie、Token、真实响应正文、个人信息 |
| 图片/视频/PDF/HAR | 是项目所需的正式资产且无隐私/凭据 | 调试截图、用户上传、后台真实数据 |
| 证书/公钥 | 确认是公开证书或公钥且业务确实需要 | 私钥、可导出密钥容器、证书包内含私钥 |
| 生成代码 | 项目构建/运行/类型检查明确依赖该文件，且生成可复现 | 临时生成物、与源文件不一致的过期产物 |
| 审计报告/证据 | 属于正式、可复核、被 UAP 明确要求跟踪的证据 | 一次性运行状态、临时批次、含敏感原文的报告 |

审查结果必须说明文件用途、来源、是否含敏感数据、是否可再生、为何需要纳入版本控制。

## 4. Uter 必须保留并提交的工程资产

不得因为文件是生成的、体积较大或位于隐藏目录就一概忽略。以下通常属于正式源资产：

- Go/TypeScript/React/Electron 源代码、必要的脚本、构建配置和测试。
- `go.mod`、`go.sum`、`web/bun.lock` 等项目权威依赖锁文件。
- UAP 的规范、注册表、执行器、验证器、权限配置、工作流配置及被正式跟踪的证据。
- UDS 8.0.0 的正式规范、Token Manifest、设计实现、必要的 Showcase 和基线。
- `.github/workflows/` 中的 CI、安全扫描、发布门禁工作流；工作流不得包含硬编码凭据。
- Dockerfile、Compose 模板、部署脚本、示例配置和回滚脚本；不得包含生产秘密。
- 正式测试、合成 fixtures、契约样例、明确登记的视觉回归基线。
- 许可证、NOTICE、版权声明、第三方依赖声明和项目正式文档。
- 路由生成清单、代码生成产物等被当前构建链明确要求跟踪的文件。

特别规则：
- `.uap/` 不是整体忽略目录。正式规范、机器配置、执行器、验证器和被要求跟踪的证据必须保留。
- 不得整体忽略 `docs/`、`scripts/`、`tests/`、`web/`、`.github/`、`.agents/` 或 `.uap/`。
- `web/e2e/visual/*-snapshots/` 等经项目确认的视觉基线可能必须跟踪；Playwright 登录态、报告、trace 和临时快照不得跟踪。
- `web/bun.lock` 是前端权威锁文件；不得用 npm 生成的锁文件替代。不得忽略项目真实使用的依赖锁文件。
- 不得把 `.gitignore`、安全扫描配置或本规范本身加入忽略列表。

## 5. 提交前强制审查流程

所有 AI Agent 必须按顺序执行，任一步失败即停止提交：

### 5.1 建立工作区基线

```bash
git status --short
git branch --show-current
git rev-parse HEAD
```

记录开始任务前已存在的 staged、unstaged、untracked 文件；不得将其混入当前任务。

### 5.2 检查忽略规则与已跟踪文件

```bash
git status --short --ignored
git ls-files
git check-ignore -v <候选文件路径>
```

- 对候选文件检查忽略规则；不得因 `git check-ignore` 无输出就认为文件安全。
- 对已被 Git 跟踪的敏感文件，必须使用 `git ls-files` 与 staged diff 检查；补充 `.gitignore` 不会自动停止跟踪。
- 如发现历史中已提交的真实凭据，立即停止后续推送；按安全事件处理，轮换/撤销凭据，并按授权流程清理历史。仅删除当前文件或增加 ignore 规则不代表泄露已解决。

### 5.3 仅暂存明确路径

只允许：
```bash
git add -- <明确的文件或目录路径>
```

禁止默认使用 `git add .`、`git add -A`、`git add --all`。如任务必须新增目录，先枚举目录内容，再逐项暂存；不能把整个工作区当作提交集合。

### 5.4 审查暂存区（不可跳过）

```bash
git diff --cached --name-status
git diff --cached --stat
git diff --cached --check
git diff --cached
```

必须逐文件审查新增、修改、删除、重命名和二进制文件。对大文件检查大小与文件类型；对文本和二进制均进行敏感信息扫描。任何未知文件、意外文件、敏感命中或来源不明的二进制均阻断提交。

### 5.5 自动化安全扫描

在可用环境中运行仓库已配置的秘密扫描器（当前质量规范使用 Gitleaks）和依赖/安全门禁。至少覆盖：
- 工作区未跟踪文件与已跟踪文件；
- 暂存区实际 diff；
- 新增文件、重命名文件及二进制文件；
- 常见凭据模式和高熵疑似密钥；
- 文件名、路径、扩展名和文件大小异常。

不得只扫描工作区而漏掉 staged diff；不得只扫描新增文件而漏掉被修改的旧文件。扫描工具缺失、配置错误或扫描未覆盖目标时，状态必须为 BLOCKED/NOT_VERIFIED，不得声称安全通过。

### 5.6 提交与推送

只有在：
- 暂存文件清单与任务变更清单一致；
- 无未解释文件；
- 无真实秘密、用户数据或本机状态；
- 敏感扫描和适用质量门禁通过；
- 既有用户改动没有被混入；

才允许提交。推送前再次检查提交内容与目标分支。禁止以 `--force`、`--no-verify`、关闭扫描器或修改 ignore 规则的方式绕过失败。

## 6. 对当前仓库现有规则的补充解释

- 根目录 `.gitignore`、`web/.gitignore`、`.dockerignore` 的用途不同：Git 忽略规则、前端子目录忽略规则、Docker 构建上下文排除规则不能互相替代。
- 修改 `.gitignore` 时，必须同步评估 `.dockerignore` 是否也应排除相同的本地运行产物；但不得把所有 Git 源文件机械复制到 Docker ignore。
- 根目录 `scripts/git-sync.sh` 默认 `git add -u` 只降低误加未跟踪文件的风险，不等于安全扫描；其 `--all` 会扩大纳入范围，必须经过同样的逐文件审查。任何自动提交入口都必须执行本规范门禁。
- `web/.gitignore` 对 `*.local` 的覆盖不意味着根目录和其他目录的所有本地配置都已安全；逐层检查真实规则。
- `.gitignore` 新增规则不得导致正式源码、测试、UAP/UDS 规范、CI 工作流、依赖锁文件或回归基线被误忽略。

## 7. 违规处置与报告格式

发现疑似违规项：
1. 立即停止 commit/push，不要尝试自动提交后再补救。
2. 不删除用户文件、不清理工作区、不擅自重写 Git 历史。
3. 输出脱敏报告，列出路径、分类、命中原因、是否已跟踪、是否已暂存、建议处置。
4. 若是真实凭据泄露，按安全事件处理并建议立即撤销/轮换；不得把秘密复制到报告。
5. 修复忽略规则/门禁后重新扫描并复验。

每次 AI 提交报告必须包含：
- 基线 HEAD 与提交目标分支；
- 原始工作区状态和本任务变更边界；
- 最终 staged 文件清单；
- 被排除文件及原因；
- 秘密扫描工具、版本、扫描范围、真实退出码和结果；
- `git diff --cached --check` 结果；
- 质量门禁执行命令、退出码、PASS/FAIL/BLOCKED；
- 是否存在未解决风险；
- 最终提交 SHA（仅在真实提交成功后填写）。

## 8. 验收标准

本规范只有在以下条件全部满足时，才可报告 FULLY_VERIFIED：
- 所有 AI 入口均能读取并遵守本规范；
- 提交前检查能发现未跟踪和已跟踪的敏感文件；
- staged diff 扫描能阻断真实凭据、数据库、用户数据和本机产物；
- 正式源码、UAP/UDS、锁文件、测试及视觉基线不会被误拦截；
- `.gitignore`、`web/.gitignore`、`.dockerignore` 的边界经验证；
- 正常提交、敏感文件阻断、已跟踪敏感文件阻断、历史 staged 污染、误忽略关键源文件等测试均有真实执行证据；
- CI 与本地提交入口的规则一致，且不能通过跳过 hook 绕过远端 CI 安全门禁。

**仅创建本文档、仅修改 .gitignore 或仅添加 Git Hook 均不代表本规范已全面落地。未完成执行器、验证器、CI 和负向测试时，必须如实标记 IMPLEMENTED_NOT_VERIFIED 或 PARTIALLY_VERIFIED。**

## UAP 注册接入（原 UAP-10-001 注册壳，已合并）

以下小节是 UAP-10-001 的注册接入定义，使用注册表要求的标准章节名（因此与第 1–8 节同级）。第 1–8 节是权威细则；这些小节只说明如何把细则接入 UAP 的注册表、执行器、验证器、工作流与 Agent 入口，不重复安全条款。

## 标准编号

UAP-10-001（Git 提交安全治理）。规范正文为本文件；注册文件路径为 `.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md`。

## 规范目标

把「任何 `git add` / `git commit` / `git push`、GitHub API 写入、自动同步脚本执行前必须做提交安全审查」从仓库级文档约束升级为 UAP 注册规范：可发现、可执行、可验证、有证据、fail-closed。防止本机状态、真实凭据、数据库快照、日志与构建产物借 AI Agent 或自动同步入口进入 Git 历史，同时防止正式资产（UAP/UDS、锁文件、CI、测试与视觉基线）被宽泛忽略规则误伤。

## 强制性要求

- 所有 AI 与自动提交入口在执行 `git add` / `git commit` / `git push`、GitHub API 写入或自动同步前，必须先读取并遵循本文件；该引用必须存在于 `AGENTS.md`、`CLAUDE.md`、`web/AGENTS.md` 及 `.uap/config/agent-registry.yaml` 的相应入口。
- 只允许显式路径暂存（`git add -- <path>`），禁止把 `git add -A` / `git add .` / `git add --all` 作为默认方式；`scripts/git-sync.sh` 的 `--all` 属于高风险入口，必须受同一扫描门禁约束。
- 禁止以 `--no-verify`、`--force`、强制推送、修改 ignore 规则或关闭扫描器的方式绕过门禁；本地钩子可被跳过，远端工作流 `.github/workflows/git-submission-security.yml` 是权威兜底层。
- 必须区分「本机状态 / 敏感产物」与「正式工程资产」：`.uap/`、`.claude/skills`、`docs/`、`scripts/`、`web/`、`.github/` 不得整体忽略；视觉回归基线、UAP/UDS 规范、CI 工作流和权威锁文件必须保持可跟踪。
- 验证器 `security.git_submission_integrity` 必须真实调用 `scripts/git-security/check-formal-assets.mjs` 与 `scripts/git-security/scan.mjs --mode=workspace`，任一非零退出即 FAIL；扫描工具缺失、配置错误或覆盖不全时按 NOT_VERIFIED / BLOCKED 处理，不得声称 PASS。
- 验证结果必须按 UAP-00-004 的证据分级落盘：正式验证结果用 `record({ retain: true })` 写入 `.uap/evidence/`，普通命令证据写入运行时证据；均通过 `evidence_refs` 可反查。报告不得输出任何秘密原文，只允许路径、类型、行号与脱敏指纹。

## 执行流程

- 执行器：`security.git_submission`（映射到已有 `.uap/engines/security/index.mjs`，不新增平行实现）。
- 治理链：`.uap/config/specification-registry.yaml` 注册 UAP-10-001 → `.uap/config/execution-mapping.yaml` 映射 executor → `.uap/config/validator-registry.yaml` 注册 `security.git_submission_integrity` → `.uap/validators/security/git-submission.mjs` 真实执行检查 → `.uap/config/workflow-registry.yaml` 的 `uap-git-submission-security` 编排 → `.github/workflows/git-submission-security.yml` 在远端独立复验。
- 提交前必经步骤：工作区基线记录 → ignore 边界检查 → 已跟踪文件与 staged diff 审查 → 秘密/敏感文件扫描 → 显式暂存 → 提交 → 推送前复验。任一失败即停止，不自动补救。

## 对应执行器

`security.git_submission`：复用 `.uap/engines/security/index.mjs`（该模块已导出 `health()` / `execute()`，满足 executor 契约），不新建执行器实现，不修改既有安全引擎行为。

## 对应验证器

`security.git_submission_integrity`：实现文件 `.uap/validators/security/git-submission.mjs`，检查项为 `formal_assets_not_ignored`、`workspace_secret_scan_real_exit`。结果由 `.uap/runtime/_lib/contract.mjs` 的 `validatorResult()` 归一化；`PASS` 仅在两个外部命令均真实执行且退出码为 0、无 BLOCKER findings 时成立。

## 输入和输出

- 输入：`ctx`（UAP runtime 上下文、仓库根目录与配置集合）、`task_id`、显式声明的提交范围；验证器不读取秘密值本身。
- 输出：`validatorResult`（`status` / `executed` / `exit_code` / `checks_run` / `commands` / `findings` / `evidence_refs` / `summary`）、`command_exit_codes`（两个外部命令的真实退出码）、`blocked_reasons`、`audit_report`（指向 `.uap/reports/git-compliance/` 下报告的路径）。

## 失败处理

- `formal_assets_not_ignored` 失败：说明正式资产被 ignore，立即阻断提交，修复忽略规则后重新验证；不得通过 `git add -f` 规避。
- `workspace_secret_scan_real_exit` 非零：按扫描器退出码区分「发现阻断项（1）」与「执行失败（>1）」，两者均判 FAIL；工具缺失或无法执行判 NOT_VERIFIED / BLOCKED。
- 发现疑似真实凭据：停止 commit/push，不输出原文，按本规范第 7 节上报并走轮换/撤销流程；不得删除证据或清理工作区掩盖事实。
- 验证器异常：`runValidator` 会置 FAIL 并保留真实错误；禁止捕获异常后改写为 PASS。

## 验收条件

- UAP-10-001 已在规范注册表注册，注册路径指向本文件，且本文件包含注册表要求的全部标准章节与状态声明。
- `security.git_submission_integrity` 已注册、实现文件存在，且真实执行两个外部命令；`checks_run` 与注册表声明一致。
- 工作流注册表含 `uap-git-submission-security`，步骤覆盖正式资产检查与工作区秘密扫描；远端 `.github/workflows/git-submission-security.yml` 不可被本地 `--no-verify` 替代。
- 所有 Agent 入口均引用本规范；状态口径为 `IMPLEMENTED_NOT_VERIFIED`，除非有真实 UAP 验证证据支撑，否则不得升级为 FULLY_VERIFIED。

## 证据要求

- 正式验证结果按 UAP-00-004 写入 `.uap/evidence/`（`retain: true`），由 `record()` 生成唯一 ID；每个验证结果含命令原文、真实 `exit_code`、开始时间、命令输出摘要与 findings。
- 必须保留失败与 BLOCKED 证据，禁止覆盖或删除；状态迁移遵循 `.uap/runtime/_lib/contract.mjs` 的 `TASK_TRANSITIONS`。
- 报告中的敏感信息必须脱敏；扫描报告与草稿仅记录路径、命中类型与计数，不复现任何凭据、数据库内容或请求正文原文。

## 依赖标准

- UAP-00-003（安全边界）：fail-closed、最小权限与敏感操作审计。
- UAP-00-004（证据与状态）：证据不可覆盖、失败证据保留与可追溯。
- UAP-06-001（应用安全）：密钥扫描口径与 `.quality/gitleaks.toml` 配置。
- UAP-08-001（CI/CD）：远端门禁与本地检查一致性，防止本地绕过。
