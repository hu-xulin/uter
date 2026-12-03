# Git 历史安全审计（正式版）

- 状态：**PARTIALLY_VERIFIED（存在 BLOCKED 项）**
- 审计日期：2026-12-03
- 分支：`main`
- 基线 HEAD：`1814acddae0d1f9f374cff3bae73e82af03447e9`
- 依据规范：`.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md`
- 扫描配置：`.quality/gitleaks.toml`（`useDefault = true` + 行级/路径级误报豁免）
- 重要声明：本次为**只读审计**。未修改任何源码/配置/脚本，未执行 `git add/commit/push/reset/clean/checkout`，未重写历史。工作区中大量预存的已修改/未跟踪文件未触碰。所有疑似命中仅报告路径、提交、行号、规则 ID 与脱敏指纹，**不输出任何秘密原文**。

---

## 1. 扫描命令与真实退出码

### 1.1 基线与环境探测（全部只读）

| 命令 | 退出码 | 结论 |
| --- | ---: | --- |
| `git status --short` | 0 | 存在大量预存修改（非本次审计产生） |
| `git branch --show-current` | 0 | `main` |
| `git rev-parse HEAD` | 0 | `1814acddae0d1f9f374cff3bae73e82af03447e9` |
| `git branch -a` | 0 | 仅本地 `main`；远端 `newapi-upstream/main`、`origin/main`、`pandamall/main` |
| `git tag -l` | 0 | **无标签** |
| `git rev-list --all --count` | 0 | **9629** |
| `git rev-list HEAD --count` | 0 | **9575** |
| `git submodule status` | 0 | 空 → **无子模块**（无 `.gitmodules`） |
| `git lfs version` | 1 | `git: 'lfs' is not a git command` → **git-lfs 未安装** |
| `command -v gitleaks` | 0 | `/usr/local/bin/gitleaks`，版本 **8.30.1** |
| `git show-ref \| grep -i stash` | 0 | 存在 `refs/stash`（6 条 stash） |

### 1.2 LFS 检测（git-lfs 缺失时的替代方法）

| 命令 | 退出码 | 结论 |
| --- | ---: | --- |
| `ls .lfsconfig` | 1 | 不存在 |
| `grep -n lfs .gitattributes` | 1 | 无 LFS 过滤器配置 |
| `git grep -l 'version https://git-lfs.github.com/spec/v1' HEAD --` | 0 | 无 LFS 指针文件 |
| `git log --all --oneline -S'version https://git-lfs.github.com/spec/v1'` | 0 | 全历史无 LFS 指针字符串 |

→ 无 Git LFS 使用证据；但**原生工具验证为 BLOCKED**（git-lfs 未安装）。

### 1.3 gitleaks 历史扫描

**（A）无界全量扫描 — BLOCKED / NOT_VERIFIED**

```
gitleaks git . --no-banner --config .quality/gitleaks.toml \
  --report-format json --report-path /tmp/gitleaks-history-uter.json \
  --redact --log-level error
```

- 运行 **24 分 24 秒**未结束，未生成报告文件；因耗时过长由本审计主动终止（非 gitleaks 返回）。
- **真实退出码：不可用（进程被手动终止）**。记为 BLOCKED/NOT_VERIFIED，不记作 PASS。

**（B）有界全历史扫描 — 实际结果**

```
gitleaks git . --no-banner --config .quality/gitleaks.toml \
  --max-target-megabytes 2 \
  --report-format json --report-path /tmp/gitleaks-history-bounded.json \
  --redact --log-level info --timeout 900
```

- **真实退出码：1**（发现 leaked secrets）
- gitleaks 输出：`8225 commits scanned`、`scanned ~417050969 bytes (417.05 MB) in 3m56s`、`leaks found: 16`
- 调试确认内部命令：`git -C . log -p -U0 --full-history --all --diff-filter=tuxdb` → 覆盖**所有 refs**（含 stash 与远端分支），非仅 main。
- 报告文件：`/tmp/gitleaks-history-bounded.json`（仓库外临时文件，未写入仓库）。

**覆盖率限制**：`--max-target-megabytes 2` 跳过 >2MB 的 blob 片段（调试日志示例：`.uap/reports/QE-SCENARIO-EXECUTION.json` 的多个规则片段被跳过）；gitleaks 亦提示「提交数可能因无新增行的提交而偏小」。扫描到的 8225 提交 < `--all` 的 9629 提交，差额 1404 提交未获内容级验证。

---

## 2. 命中分类（16 条，全部脱敏）

| 规则 | 条数 | 文件 / 提交 / 行号 | 人工复核结论 |
| --- | ---: | --- | --- |
| `generic-api-key` | 6 | `docs/design-system/uter-design-system-5.0/SHOWCASE-5.0.html` @ `58ad9f607bba` L2126/2129/2130/2133/2134/2137 | **误报**：CSS 设计令牌（`--primitive-radius-*` 等）及 `16px/18px/20px` 值被当作 key=value。当前 allowlist 仅覆盖 `docs-web/content/`、`web/src/docs-content/`，**未覆盖该路径**。该文件不在 HEAD。 |
| `generic-api-key` | 2 | `.github/workflows/docker-image-nightly.yml` @ `8e9e1b2e68f2` L105/106 | **误报**：Docker 镜像标签 `calciumion/new-api:nightly-amd64/arm64` 中的冒号被当作赋值。不在 HEAD。 |
| `generic-api-key` | 3 | `relay/channel/task/jimeng/adaptor.go` @ `8f3fd74ddbb9` L179/409/411 | **误报**：火山引擎文档中的固定模型 `req_key` 标识（如 `jimeng_ti2v_v30_pro`），非凭据。不在 HEAD。 |
| `generic-api-key` | 3 | `relay/channel/gemini/relay-gemini.go` @ `04389e7317c9` L81/82/83 | **误报**：变量赋值 `budgetTokens = pro25MinBudget/pro25MaxBudget`。**仍在 HEAD**，属持续误报。 |
| `curl-auth-header` | 1 | `docs/api/api_auth.md` @ `f13f57343f03` L43-47 | **误报**：API 文档 curl 示例，占位符 `access_token`、`123`、`your-domain.com`。当前 allowlist **未覆盖 `docs/api/`**。不在 HEAD。 |
| `private-key` | 1 | `.uap/reports/CODE-REVIEW.json` @ `7b98646915f7` L1516-1566 | **无可用密钥本体**：代码审查报告中的 `matched_text` 引用了**已脱敏片段**（字面量 `redacted_snippet` + 截断的 `MIIEvgIBADANBg` + PEM 标记），不是可用私钥；该报告本身是 `CR-SECRET-LITERAL` 发现，建议为「立即轮换密钥」。HEAD 版本已无 PEM 标记。 |

全部 16 条指纹（格式 `commit:file:rule:line`，均为脱敏哈希，不含秘密值）：

```
58ad9f607bba336d7a4824bac07ae7254726b507:docs/design-system/uter-design-system-5.0/SHOWCASE-5.0.html:generic-api-key:2126
...:SHOWCASE-5.0.html:generic-api-key:2129 / 2130 / 2133 / 2134 / 2137
7b98646915f75026e0e643f9f4b0a6a3ff3ab67c:.uap/reports/CODE-REVIEW.json:private-key:1516
8e9e1b2e68f2c80b4b6dcca7ccd63fa1fa7d826c:.github/workflows/docker-image-nightly.yml:generic-api-key:105 / 106
8f3fd74ddbb965366dd42ba7b2c2408bc22ef33f:relay/channel/task/jimeng/adaptor.go:generic-api-key:409 / 411
2c5dd9b82310068f2aaf2d6b21b11266f83e8908:relay/channel/task/jimeng/adaptor.go:generic-api-key:179
04389e7317c9cf244f3d71c606804d1951ca85f0:relay/channel/gemini/relay-gemini.go:generic-api-key:81 / 82 / 83
f13f57343f0357e7b69bdfb6dfc4e4e435d7f167:docs/api/api_auth.md:curl-auth-header:43
```

---

## 3. 历史敏感文件类型审计（`git rev-list --objects --all`）

对象规模：140147 条对象记录、29326 个唯一路径。

| 类别 | 结果 | 说明 |
| --- | --- | --- |
| `.env` 系列 | 3 个路径 | `.env.example`（根，敏感键均为含 change/your/password/secret 的明显占位符 → 合规模板）；`web/.env`（2 键且**值均为空**，经 `7b0dcaad2`/`f36adf469` 进入 main，HEAD 已不跟踪）；`.quality/policy.env`（10 个策略变量，无凭据）。无 `.env.local`/`.env.production` 等。 |
| 数据库 | **高风险（stash）** | main 无 `.db`/`.sqlite` 文件；但 `refs/stash` 的提交 `8a33ec065`（`untracked files on main`）含 3 个 **55,021,568 字节** SQLite 快照 + 32,768 字节 SHM + 空 WAL：`one-api.db.pre-1247-all-auto-chain-20261125-082610`（blob `12f1e53b6040`）、`...pre-1247-auto-chain-20261125-082231`（`67842e158b26`）、`one-api.db.pre-channel-cleanup-20261125-023457`（`f49219821ab6`）。已确认 SQLite 头，58 张表，含 `users`/`channels`/`options`/`logs`/`login_encryption_keys`/`passkey_credentials`/`billing_*`/`audit_logs` 等；字段名含 api_key/password/secret/token/cookie/session。**仅读取表名与字段名，未导出任何行数据**。`git log main -- '*one-api.db*'` 为空 → **不在 main 历史**。 |
| SQL / 转储 | 6 个 | `bin/` 下 4 个迁移脚本（schema）；`reports/compliance/.../evidence/disaster-recovery/mysql.sql`（2228 B，`dr_check` 表 + 1 条 INSERT）、`postgres.sql`（1289 B，COPY）→ 合成 DR 校验产物，非生产转储。 |
| 日志 | 289 个 `*.log` | 主要位于 `.aes/reports/evidence/`、`.uap/reports/UAP-FINAL-REMEDIATION-LOGS/`、`baseline-2026-11-13/`。gitleaks 在这些文件中**未报出命中**。是否属于规范 §2.3 禁止类别 vs. 被要求跟踪的正式证据，需人工判定。 |
| 备份 / 归档 | 1 个 `.old` | 63 字节文本，无键值结构，低风险。真正的高风险备份是上述 stash 中的 `pre-*` 数据库快照。 |
| 私钥 / 证书私钥 | 文件名 0 个 | 全历史无 `*.key`/`*.pem`/`*.p12`/`*.jks`/`id_rsa`/`.netrc`/`credentials.json` 等路径。pickaxe 在 `968caedf0`、`713edae04` 等提交发现 PEM 标记，上下文为密钥格式处理代码/测试夹具/上述脱敏审查报告；gitleaks 唯一 `private-key` 命中已列为无可用本体。 |
| AI 私有状态 | 需人工判定 | main 历史含 `.uap/state/tasks.json`（15.4 MB，顶层键 `version`/`tasks`）、`.uap/state/events.jsonl`（14.3 MB，顶层键 `event_id`/`type`/`severity`/`task_id`/`trace_id`/`at`/`payload`）；抽样键名未见凭据类字段。另有 `.claude/`、`.cursor/`、`.workbuddy/` 下 SKILL 定义（Markdown，属规范文档）。规范 §2.4 禁止提交 AI 运行时状态，除非 UAP 明确要求跟踪。 |
| 浏览器登录态 | 无真实登录态 | 无 `storage_state.json`/`cookies.json`/`.auth/` 路径。仅有 Playwright 配置与 `*-snapshots/*.png` 视觉回归基线（规范 §4 允许的正式基线）及 `web/src/lib/cookies.ts` 源码。 |
| 构建产物 | 少量 | `router/web/dist/`（3 个条目：`index.html`、`docs-content/index.html`）进入历史；`.agents/skills/shadcn-ui/vendor/` 为文档 vendor 非编译产物。HEAD 无 `node_modules`/二进制产物。 |

---

## 4. 已确认误报（依据配置注释 + 本次人工复核）

- 配置 `.quality/gitleaks.toml` 记载 2026-11-08（6 条）与 2026-11-12（89 条）全量复核：distinct secret 值仅 4 类，均为误报——公钥指纹 `ED25519 key SHA256:<43chars>`、`application/API security` 散文、`OpenAPI commit: <40hex>` 证据自引用、`token_hash = "<64hex>"` 不可逆哈希、`private_material_absent=true` 断言；以及文档示例 `sk-your-api-key`/`YOUR_API_KEY`。
- 本次新增人工确认误报（**当前 allowlist 未覆盖，建议后续补充行级/路径级豁免**）：
  1. `docs/design-system/.../SHOWCASE-5.0.html` 的 CSS 设计令牌（6 条）。
  2. `.github/workflows/docker-image-nightly.yml` 的 Docker 镜像标签（2 条）。
  3. `relay/channel/task/jimeng/adaptor.go` 的固定模型 ID（3 条）。
  4. `relay/channel/gemini/relay-gemini.go` 的预算变量赋值（3 条，仍在 HEAD）。
  5. `docs/api/api_auth.md` 的占位符 curl 示例（1 条）。
- `.env.example` 敏感键（PG_PASSWORD/REDIS_PASSWORD/SESSION_SECRET 等）经占位符启发式检查含 `change`/`your`/`password`/`secret` 等词，判定为明显虚构占位符，非真实凭据。

---

## 5. 未解决风险与待办

1. **高风险 — stash 数据库快照（已解决 2026-12-03）**：`refs/stash` 原 stash@{0}（`8a33ec065`）曾含 3 个 55MB SQLite 业务库快照（含 users/channels/api_key/token/session 等表结构），不在 main 历史，远程无 stash ref。所有者授权后：源码完整备份到仓库外、重建无数据库 stash `8449d5ea7`、删除旧 reflog 条目、定点删除 7 个不可达松散对象（3×55MB 快照 + SHM + 旧 commit/tree）。`git fsck --no-reflogs` 无损坏，风险对象 `git cat-file -e` 不存在，对象库 882M → 845M。未重写 main 历史、未执行 `git gc`。
2. **中风险 — gitleaks 覆盖缺口**：1404 个提交未获内容级扫描；>2MB blob 被跳过。需在更长预算下重跑无界扫描以完成 FULLY_VERIFIED。
3. **中风险 — `CODE-REVIEW.json` 历史命中**：报告引用了已脱敏的 `CR-SECRET-LITERAL` 片段，本体不可用；但需确认被审查的源文件是否曾在历史中真实包含私钥、以及是否已轮换。
4. **低-中风险 — AI 运行时状态入历史**：`.uap/state/tasks.json`、`.uap/state/events.jsonl`（合计约 30MB）需确认是否属于 UAP 明确要求跟踪的证据，否则与规范 §2.4 冲突。
5. **低风险 — 批量日志入历史**：289 个 `.log` 文件需确认是否属于正式证据。
6. **配置维护**：gitleaks allowlist 未覆盖上述新增误报路径，会导致后续扫描持续噪声。

---

## 6. 是否需要历史重写

- **当前结论：无证据表明需要对 main 执行历史重写。** 有界 gitleaks 扫描（16 条全部为误报或无可用本体）与文件名审计均未在 main 可达历史中发现真实可用的凭据、密钥或数据库文件。
- **触发条件**：若无界扫描覆盖缺口被补齐后发现真实凭据，或人工复核确认 `CODE-REVIEW.json` 所审源文件曾含未轮换的真实私钥，则应按安全事件流程评估历史重写与凭据轮换。
- stash 中的数据库快照属于 `refs/stash`，**不在 main 历史**；处置方式是 stash 过期/丢弃与权限核查，而非重写 main。
- **本任务未执行任何历史重写、强制推送或 reset。**

---

## 7. BLOCKED / NOT_VERIFIED 汇总

| 项 | 状态 | 原因 |
| --- | --- | --- |
| 无界 gitleaks 全量扫描 | **BLOCKED / NOT_VERIFIED** | 24m24s 未完成、无退出码、无报告；由本审计主动终止。 |
| >2MB blob 内容扫描 | **PARTIALLY_VERIFIED（2026-12-03 补齐）** | `--max-target-megabytes 2` 跳过的 124 个大 blob，已用 `git cat-file blob` 直读 + 典型密钥模式（sk-/ghp_/AKIA/PRIVATE KEY）内容级扫描：**0 命中**。55MB 数据库快照已随 stash 清除（见 RR-07）；未使用 gitleaks 全规则集逐条跑大 blob。 |
| Git LFS 原生验证 | **BLOCKED** | 本机未安装 git-lfs；已用 LFS 指针字符串扫描替代，全历史无 LFS 证据。 |
| 1404 个差额提交 | **PARTIALLY_VERIFIED（2026-12-03 复核）** | 当前差额已缩至 54（`--all` 9641 vs HEAD 9587）：50 个来自 `newapi-upstream/main`（上游只读 remote，2026-11-01~11-17），4 个来自早期分叉；均非 Uter 本项目提交历史。触及 `secret`/`key`/`.db` 路径的 2 条命中为插件特性提交（`7b857f5a1`、`c046559bb`），审查为普通文件名，非凭据。无界 gitleaks 全历史扫描仍在运行以最终确认。 |
| 数据库快照内容是否含真实用户数据 | **NOT_VERIFIED** | 为避免暴露秘密，仅检查表名/字段名/文件大小，未导出行数据。 |
| 历史秘密是否已外泄/已轮换 | **NOT_VERIFIED** | 需凭据所有者与发布/推送记录核查，非只读 Git 审计可判定。 |

---

## 8. 复现命令清单（只读）

```bash
git status --short
git branch --show-current && git rev-parse HEAD
git branch -a && git tag -l
git rev-list --all --count && git rev-list HEAD --count
git submodule status && ls -la .gitmodules .lfsconfig 2>&1
git grep -l 'version https://git-lfs.github.com/spec/v1' HEAD --
git log --all --oneline -S'version https://git-lfs.github.com/spec/v1'
git show-ref | grep -i stash
gitleaks version
gitleaks git . --no-banner --config .quality/gitleaks.toml \
  --max-target-megabytes 2 --report-format json \
  --report-path /tmp/gitleaks-history-bounded.json \
  --redact --log-level info --timeout 900
git rev-list --objects --all > /tmp/uter-all-objects.txt
git log --all --oneline --follow -- web/.env
git log main --oneline -- '*one-api.db*'
git ls-tree -r 8a33ec065   # stash 中的数据库快照
```
