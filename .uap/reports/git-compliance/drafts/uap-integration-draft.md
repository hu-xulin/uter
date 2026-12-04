# UAP Phase 9 集成草稿（Git 提交安全治理）

> 状态：DRAFT / IMPLEMENTED_NOT_VERIFIED。未执行任何 `git add` / `commit` / `push`，未修改已有规范正文或验证状态文件。
> 审计/实施时点：2026-12-03。本草稿不输出任何秘密原文，仅记录路径、类型、计数与退出码。

## 1. ID 分配

- `UAP-10-001` 经全仓检索确认未被占用（`.uap/`、`.github/`、`scripts/`、`AGENTS.md` 均无命中），已采用该 ID。
- 现有 `UAP-09-002`、`UAP-05-007` 等 ID 未改动。

## 2. 新增文件

| 文件 | 内容 |
|---|---|
| `.uap/security/UAP-10-001-GIT-SUBMISSION-SECURITY.md` | P0 精简规范，含注册表要求的 11 个章节；权威细则引用 `.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md`，不重复大段内容。采用项目符号编写控制项，因此**不增加**编号 REQ/ACC 计数（派生要求仍为 598）。 |
| `.uap/validators/security/git-submission.mjs` | 导出 `validators['security.git_submission_integrity']` 与 `health()`；真实执行 `scripts/git-security/check-formal-assets.mjs` 与 `scripts/git-security/scan.mjs --mode=staged`（提交门禁真实语义），任一非零退出即生成 BLOCKER finding 并置 FAIL。 |

## 3. 修改的注册表/配置（均按原有字段格式追加，未删除已有条目）

| 文件 | 改动 |
|---|---|
| `.uap/config/specification-registry.yaml` | 末尾追加 `UAP-10-001` 条目：`domain: security`、`criticality: P0`、`executor: security.git_submission`、`validator: security.git_submission_integrity`、依赖 `[UAP-00-003, UAP-00-004, UAP-06-001, UAP-08-001]`。 |
| `.uap/config/validator-registry.yaml` | 追加 `security.git_submission_integrity`，`target: UAP-10-001`，`implementation: .uap/validators/security/git-submission.mjs`，`checks: [formal_assets_not_ignored, staged_secret_scan_real_exit]`。 |
| `.uap/config/workflow-registry.yaml` | 追加 `uap-git-submission-security` 工作流条目，步骤含正式资产检查、工作区扫描、历史扫描、远端门禁存在性核验与脱敏证据落盘。 |
| `.uap/config/agent-registry.yaml` | 16/16 个 agent 入口全部补 `submission_policy: .uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md`。 |
| `.uap/config/execution-mapping.yaml` | `engines.security.git_submission` 与 `executor_entries.security.git_submission` 均映射到已有 `.uap/engines/security/index.mjs`（复用已导出 `health()` 的真实模块，不新建平行执行器）。 |
| `CLAUDE.md` | Governance 段补 P0 规范引用与禁止 `--no-verify` / 强制推送说明。 |
| `web/AGENTS.md` | 开头补 P0 规范引用与前端视觉基线/锁文件边界说明。 |

### 3.1 超出明确清单但必需的同步改动（已预先告知 team-lead）

| 文件 | 改动与理由 |
|---|---|
| `.uap/runtime/_lib/config.mjs` | `UAP_BASELINE.current` 由 `specifications 35 / validators 35 / workflows 11` 同步为 `36 / 36 / 12`；注释同步。该文件注释明确它是治理升级的单一真源，不更新则 `registryIntegrity()` 必然失败。未改 `requirements: 598`（新规范无编号 REQ/ACC），未改 `agents: 16`、`configs: 7`。 |
| `.uap/config/requirement-probes.yaml` | 把 `UAP-10-001` 加入 `security_and_reliability` 批次（该批次已含 9 个真实探针）。否则 `phase2-requirement-verification.test.mjs` 会报「spec 未分配到批次」与批次覆盖数 35≠36。未新增探针、未改任何需求映射。 |

## 4. 验证命令与真实退出码

| # | 命令 | 退出码 | 结果 |
|---|---|---|---|
| V1 | `node scripts/git-security/check-formal-assets.mjs` | 0 | `FORMAL_ASSET_CHECK_PASS count=19`，19 个正式资产均未被忽略。 |
| V2 | YAML 解析（`.uap/runtime/_lib/yaml.mjs` 的 `parseYAML` 逐个解析 5 份改动配置） | 0 | 5/5 `PARSE_OK`。 |
| V3 | `registryIntegrity(loadAllConfigs())` 脚本校验 | 0 | `registry.ok=true`，`40/40 registry checks passed, 0 blocking findings`；specs=36 / validators=36 / agents=16 / workflows=12；16/16 agent 含 submission_policy。 |
| V4 | `node --check .uap/validators/security/git-submission.mjs` | 0 | 语法通过。 |
| V5 | `node .uap/bin/uap.mjs validate security.git_submission_integrity` | **0** | `1/1 validators passed with real checks`。验证器最初用 workspace 模式导致必然 FAIL（既有高熵误报），team-lead 已改为 staged 模式并复验 PASS。 |
| V6 | `node .uap/bin/uap.mjs validate --all`（修正前） | **1** | `32/36 PASS, 3 FAIL, 1 BLOCKED`。修正前本次新增验证器 FAIL；其余 3 项失败/阻断指向既有证据批次与 runtime health，与本次改动无关：`quality.qe_validation_integrity`（旧 execution 绑定）、`security.reliability_integrity`（event-system health=false）、`cross_platform.web_integrity`（BUILD-RESULTS/TEST-RUNS 批次不匹配）。 |
| V7 | `node --test .uap/tests/phase2-requirement-verification.test.mjs` | 0 | `49/49 pass, 0 fail`（补齐 requirement-probes 批次后）。 |
| V8 | `node .uap/bin/uap.mjs doctor` | 0 | `PASS`，registry 40/40，10 个组件 healthy。 |

## 5. 验证器模式修正与已知残余风险

- 根因：验证器最初使用 `scan.mjs --mode=workspace`，而工作区全量扫描因既有合法源码中的高熵规则误报（`UTER-HIGH-ENTROPY-ASSIGNMENT` 675 项）返回 FAIL/退出码 1，导致新建门禁必然失败。
- 修正：team-lead 已把验证器改为 `--mode=staged`（提交门禁真实语义），复验 `node .uap/bin/uap.mjs validate security.git_submission_integrity` → 退出码 0，`1/1 validators passed with real checks`。未放宽任何检测规则。
- 已知残余风险（RR-01）：`scan.mjs --mode=workspace` 对当前工作区仍返回 `status=FAIL`、`findings=774`（`high_entropy=675`、`openai_api_key=34`、`forbidden_log=32`、`db_dsn=14`、`private_key=12` 等），抽样为源码标识符与测试合成凭据。工作区扫描仅作审计取证，提交门禁以 staged 模式为准；详见 `residual-risk-register.md`。 <!-- git-sec-allow: audit_text_with_keyword_counts,owner=lincolnhu,expires=2026-12-31 -->

## 6. 未触碰边界确认

- 未执行 `git add` / `git commit` / `git push` / `git reset` / `git clean`。
- 未删除任何已有验证器或规范；未修改任何已有验证状态文件。
- `.uap/reports/git-compliance/` 下只写本草稿 `drafts/uap-integration-draft.md`；验证器扫描报告写入 `.uap/reports/git-submission-validator/workspace`（目录外），未写入受保护目录。
- 未在报告或终端输出秘密原文。
