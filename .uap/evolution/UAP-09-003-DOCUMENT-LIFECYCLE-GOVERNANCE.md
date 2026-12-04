# UAP-09-003 — 文档创建、放置与生命周期治理规范

**编号：** UAP-09-003
**标准编号：** UAP-09-003
**名称：** 文档创建、放置与生命周期治理规范
**版本：** 1.0.0
**状态：** IMPLEMENTED_NOT_VERIFIED
**领域：** evolution
**关键级别：** P1
**依赖标准：** UAP-00-004, UAP-09-001, UAP-10-001

> 本规范约束"什么文档可以创建、放在哪里、保留多久、何时删除、引用如何同步"。
> 它不替代 UAP-09-001（知识来源与时效性）或 UAP-10-001（Git 提交安全），而是补齐两者之间的
> **物理生命周期**环节：知识有来源还不够，文件本身必须有归属位置、有效期与退出机制。
> 本规范只定义规则与门禁；仅创建本文档不代表规范已运行或 Uter 已合规。

## 规范目标

防止仓库根目录和正式文档目录被一次性报告、备份副本、运行产物和过期草稿填充，使每个文件：
- 有明确的**分类**（正式资产 / 过程证据 / 运行产物 / 临时草稿）；
- 有唯一的**归属位置**（按分类固定，不允许散落在根目录）；
- 有明确的**生命周期**（创建即声明保留期，到期即归档或删除）；
- 有同步的**引用关系**（删除文件时同步清理指向它的文字引用，不留死链）；
- 受**可执行的门禁**约束（发现违规项判 FAIL，而非口头约定）。

规则参考行业通行的文档管理实践（单一事实来源、分层目录、命名约定、保留期分级、
归档而非堆积、引用完整性、定期清理），并与本仓库既有约定保持一致。

## 强制性要求

- **创建前先验归属**：创建任何 `.md` / `.html` / `.json` 报告、证据或审计文档前，必须先确定其分类和目标目录；无法归类时不得创建，应先在任务中说明用途与保留期。
- **根目录最小集**：仓库根目录只允许保留工程入口、构建配置、依赖清单、许可证、正式 README 与入口脚本；一次性报告、审计草稿、备份副本、截图、日志、临时数据一律不得放在根目录。
- **正式文档进正式目录**：项目正式文档进 `docs/` 或 `docs-dev/`；被明确要求跟踪的 UAP 规范与证据进 `.uap/`；验收/验证报告进 `reports/`；未经用户明确请求不得在 `docs/` 下新增文件（沿用 `AGENTS.md` 既有禁令）。
- **目录各司其职**：`reports/` 只放验收/复核类正式报告；`.uap/evidence/` 只放由 `record({retain:true})` 写入的正式证据；`.uap/state/` 与运行日志只放可滚动清理的过程数据；不得把过程证据写入正式证据目录，也不得把正式报告散落到状态目录。
- **命名含身份与时间**：过程性报告与证据文件名必须包含用途标识与日期（如 `pricing-audit-20261203.md`），禁止 `final`、`report`、`new` 之类无身份命名；同一主题的多轮复核用轮次或日期区分，不得用覆盖方式制造"最新"。
- **创建即声明保留期**：临时草稿、一次性审计、调试报告在创建时即标注保留期（建议 7–30 天）与到期处置（归档/删除）；无法声明保留期的文档不得写入仓库。
- **到期即清理**：超过保留期的一次性报告、过程证据与备份副本必须删除或归档；归档必须移出活动目录并保留索引，不得靠"先堆着以后再说"维持。
- **删除走可恢复路径**：删除仓库内文件必须使用系统废纸篓（`trash`）或 Git 记录的删除，不得使用 `rm` 硬删；涉及数据库快照、运行数据、凭据文件时必须先确认无运行依赖，再执行。
- **运行中资产豁免**：正在被进程持有的二进制、数据库主文件及其 `-wal` / `-shm`、活跃日志不属于"可清理文件"；任何清理动作前必须用 `ps` / `lsof` 确认无占用，占用即停止。
- **安全网需显式授权**：数据库恢复快照（如 `.db-rescue/`）是灾难恢复资产，默认保留；删除必须获得用户对该目录的明确确认，不得纳入常规清理。
- **引用同步**：删除文件后，必须全仓检索指向该文件名的文字引用（文档、配置、报告、清单），把不该继续存在的引用改写为不依赖具体文件的表述；历史证据快照与审计清单属于历史身份，保留原样不改写。
- **忽略规则兜底**：数据库、备份副本、日志、构建产物、AI 本机状态必须被 `.gitignore` 覆盖；但不得整体忽略 `.uap/`、`docs/`、`scripts/`、`web/`、`.github/` 等正式资产目录（沿用 UAP-10-001 的正式资产边界）。
- **失败不掩盖**：清理或归档过程中发生错误必须如实报告失败项与残留文件，不得用"看起来删了"或忽略退出码的方式宣告完成。

## Uter 落地细则

- **根目录白名单**（允许长期存在的根目录文件）：`AGENTS.md`、`CLAUDE.md`、`README.*`、`NOTICE`、`THIRD-PARTY-LICENSES.md`、`VERSION`、`go.mod`、`go.sum`、`main.go`、`main_docs_test.go`、`makefile`、`Dockerfile*`、`docker-compose*.yml`、`*.sh`、`uap`、`.env.example`、`.air.toml`、`.golangci.yml`、`.gitattributes`、`.gitignore`、`.dockerignore`。白名单之外的根目录文件，须在任务中说明为何必须留在根目录，否则按一次性文件处理。
- **本次治理参照**：2026-12-04 从根目录清理了 12 份 Git 跟踪的一次性审计报告（`BAILIAN-*`、`CHANNEL-CREATION-*`、`CHANNEL-UI-UDS8-*`、`ORG-PERMISSION-*`、`UAP-COMPLIANCE-AUDIT-*`、`FONT-SIZE-COMPLIANCE-REPORT.html`）、8 个 `uter-bin.bak-*` 与 6 个 `one-api.db.bak-*` 备份、`.DS_Store`、0 字节 `uter.db`、未跟踪的 `_reports/` 目录，以及经单独确认后删除的 `.db-rescue/` 数据库快照；同时把 `docs-dev/xxapi-billing-reconciliation-2026-12-02.md` 中指向已删备份的具体文件名改写为通用表述。这些是"一次性文件不得长期占据根目录"的落地实例，不是可以重建的先例。
- **reports/ 与 .uap/ 的边界**：`reports/` 下的验收报告（如 `pricing-governance-*-20261203.md`）是可复核的正式产物，按保留期管理；`.uap/evidence/` 由 `record({retain:true})` 写入且不可覆盖；`.uap/state/runtime-evidence/` 按 `uap hygiene --prune` 滚动清理。三者不可混用。
- **docs-dev/ 的边界**：`docs-dev/` 放带适用范围的技术知识与 SOP（如 `channel/CREATE-CHANNEL-SOP.md`、`pricing/`、`plugin-api/`），不放一次性验收报告；报告应进 `reports/`。
- **命名示例**：合规 `reports/pricing-audit-comparison-20261203.md`、`reports/pricing-governance-independent-audit-round4-20261204.md`；不合规 `FINAL-REPORT.md`、`report-final-v2.md`、`CHANNEL-UI-UDS8-AUDIT.md`（无日期且位于根目录）。
- **引用核查范围**：删除文件后需检索 Markdown、YAML、JSON、MJS、TS/TSX、Shell 中的文件名与相对路径；UAP 合规审计快照（`.uap/reports/git-compliance/file-inventory.json` 等）记录的是历史工作树状态，属历史身份，不因当前删除而改写。
- **清理执行纪律**：分批执行（每批不超过 10 项），每批后核对残留；清理前后各记录一次 `git status --short`；删除 Git 跟踪文件后不自动提交，由用户在核对后决定。
- **验证器真实检查**：`evolution.document_lifecycle_integrity` 必须真实扫描根目录文件、核对 `.gitignore` 覆盖与正式目录存在性；发现根目录残留一次性报告/备份、正式资产被误忽略或目录缺失时判 FAIL；工具不可执行或文件不可读时判 BLOCKED，不得降级为 PASS。

## 执行流程

- 执行器：`evolution.document_lifecycle`，复用 `.uap/engines/knowledge/index.mjs`（与 `evolution.knowledge` 同一引擎，不新增平行实现）。
- 治理链：`.uap/config/specification-registry.yaml` 注册 UAP-09-003 → `.uap/config/execution-mapping.yaml` 映射 `evolution.document_lifecycle` → `.uap/config/validator-registry.yaml` 注册 `evolution.document_lifecycle_integrity` → `.uap/validators/evolution/document-lifecycle.mjs` 真实扫描 → `uap validate` 独立判定。
- 创建流程：判断分类 → 选定目录 → 按命名约定命名 → 标注保留期 → 写入 → 登记引用。任一环节缺失即不得创建。
- 清理流程：`ps`/`lsof` 排除运行中资产 → 枚举同类全部实例 → 核对引用 → 分批 `trash` → 每批核对残留 → 改写需清理的引用 → 复查 `git status` → 报告删除清单、回收量、未解决项。
- 验证流程：扫描根目录白名单违规项 → 检查 `.gitignore` 对备份/数据库/日志/Agent 状态的覆盖 → 检查 `reports/`、`.uap/evidence/`、`docs-dev/` 正式目录存在 → 按 `validatorResult()` 归一化输出。

## 对应执行器

`evolution.document_lifecycle`：映射到 `.uap/engines/knowledge/index.mjs`（在该引擎的语义中，文档生命周期属于知识治理的物理层），复用其 `health()` / `execute()`，不新建执行器实现，不改变既有知识引擎行为。权限沿用 `agent-registry.yaml` 中与 evolution 域匹配的 Agent 定义。

## 对应验证器

`evolution.document_lifecycle_integrity`：实现文件 `.uap/validators/evolution/document-lifecycle.mjs`，导出 `validators['evolution.document_lifecycle_integrity']` 与 `health()`。检查项：`root_directory_whitelist`、`ignore_rules_coverage`、`official_directories_present`。PASS 仅在三项真实执行且无 BLOCKER 时成立；文件不可读、命令无法执行时返回 BLOCKED。

## 输入和输出

| 类型 | 名称 | 说明 |
| --- | --- | --- |
| 输入 | `task_id` | 任务唯一 ID |
| 输入 | `specification_ids` | `[UAP-09-003]` 及依赖 `UAP-00-004`、`UAP-09-001`、`UAP-10-001` |
| 输入 | `scope` | 待创建或清理的文档范围（路径清单） |
| 输入 | `constraints` | 分类、归属目录、命名、保留期、引用同步、运行中资产豁免 |
| 输入 | `acceptance_criteria` | 根目录无违规残留、忽略规则覆盖、正式目录存在、引用无死链 |
| 输出 | `validatorResult` | 含 `status` / `executed` / `exit_code` / `checks_run` / `findings` / `evidence_refs` / `summary` |
| 输出 | `inventory` | 根目录违规文件清单与分类 |
| 输出 | `cleanup_report` | 删除清单、每批残留核对、引用改写记录、回收量 |
| 输出 | `blocked_reasons` | 运行中资产占用、授权缺失、验证器不可执行等 |

## 失败处理

- 根目录出现一次性报告/备份：判 FAIL，列出具体路径与分类，要求按本规范归档或清理；不得自动删除未授权文件。
- 正式资产被 `.gitignore` 误忽略：判 FAIL，按 UAP-10-001 的正式资产边界修复忽略规则后复验。
- 目标目录缺失：判 FAIL，说明缺失目录与应放入的文档类别。
- 文件不可读或验证器执行异常：判 BLOCKED，保留真实错误，禁止捕获异常后改写为 PASS。
- 清理中发现文件被进程占用：停止该批次，报告占用进程与文件描述符，不得强制删除。
- 删除后仍有指向已删文件的引用：判 FAIL，列出引用位置，改写后复验。

## 验收条件

- UAP-09-003 已在规范注册表注册，注册路径指向本文件，且本文件包含全部标准章节。
- `evolution.document_lifecycle_integrity` 已注册、实现文件存在，三项检查真实执行。
- 根目录白名单、忽略规则覆盖、正式目录存在三项检查均有真实执行证据。
- 存在一次性报告/备份的根目录样本被验证器判 FAIL，清理后的样本判 PASS。
- 删除文件后指向它的文字引用被同步清理，历史证据快照保持原样。
- 状态口径为 `IMPLEMENTED_NOT_VERIFIED`，除非有真实 UAP 验证证据支撑，否则不得升级。

## 证据要求

- 验证结果按 UAP-00-004 落盘：正式结果写入 `.uap/evidence/`（`retain: true`），普通命令证据写入运行时证据，均通过 `evidence_refs` 可反查。
- 每条证据须记录：扫描命令原文、`exit_code`、执行时间、根目录违规清单、忽略规则命中项、正式目录状态、`findings` 与 `summary`。
- 清理任务须额外保留：删除前后 `git status --short`、每批删除清单与残留核对、运行依赖检查（`ps`/`lsof` 输出摘要）、引用改写 diff、回收空间统计。
- 失败与 BLOCKED 证据必须保留，禁止覆盖或删除；报告中的路径与内容不得泄露凭据、数据库数据或用户隐私。

## 依赖标准

- UAP-00-004（证据与状态）：证据分级、不可覆盖、失败证据保留与状态口径。
- UAP-09-001（知识管理）：知识来源、时效性、过时标记与归档，本规范负责其物理落地。
- UAP-10-001（Git 提交安全与文件纳入）：正式资产边界、忽略规则约束、显式路径暂存。
- AGENTS.md（项目级约定）：`docs/` 新增禁令、根目录最小集、用户改动保护。
