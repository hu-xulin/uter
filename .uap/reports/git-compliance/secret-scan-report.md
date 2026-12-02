# 敏感信息扫描报告（正式版 — 历史审计）

- 状态：**PARTIALLY_VERIFIED（历史扫描存在 BLOCKED/NOT_VERIFIED 项）**
- 审计日期：2026-12-03
- 基线：分支 `main`，HEAD `1814acddae0d1f9f374cff3bae73e82af03447e9`
- 说明：本报告仅描述**当前树/历史扫描工具与结果摘要**。不复制任何秘密原文；疑似命中只给路径、提交、行号、规则 ID 与脱敏指纹。详细证据见 `git-history-audit.md`。

## 扫描工具

| 工具 | 版本 / 位置 | 用途 |
| --- | --- | --- |
| gitleaks | 8.30.1，`/usr/local/bin/gitleaks` | 工作区/staged/历史秘密扫描 |
| 扫描配置 | `.quality/gitleaks.toml` | `useDefault = true` + 行级精确正则豁免 + 路径豁免 |
| `git rev-list --objects --all` | git 内建 | 全历史文件路径清单（敏感文件类型审计） |
| `git log --all -S<pattern>` | git pickaxe | PEM 标记、LFS 指针、登录态关键词历史检索 |

## 当前树（staged/工作区）扫描摘要

- 同目录上层已有 `secret-scan-report.md` 记录另一路 staged 扫描：命令 `gitleaks git --staged ... --max-target-megabytes=64`，退出码 0，`staged_files=0`，无命中。本报告**不重复执行 staged 扫描**，也不把它当作历史安全结论。
- 本审计期间工作区存在大量**预存**的已修改/未跟踪文件（非本次产生），未纳入、未清理、未暂存。

## 历史扫描摘要（实际执行）

| 扫描 | 命令要点 | 真实退出码 | 结果 |
| --- | --- | ---: | --- |
| 无界全量历史 | `gitleaks git . --no-banner --config .quality/gitleaks.toml --report-format json --redact --log-level error` | **不可用**（24m24s 未结束，主动终止） | **BLOCKED / NOT_VERIFIED** |
| 有界全量历史 | 同上 + `--max-target-megabytes 2 --log-level info --timeout 900` | **1** | 8225 提交、417.05 MB、**16 条命中** |

- 内部 git 命令：`git -C . log -p -U0 --full-history --all --diff-filter=tuxdb` → 覆盖全部 refs（含 stash 与远端分支）。
- 有界扫描因 `--max-target-megabytes 2` 跳过 >2MB blob；8225 提交 < `--all` 的 9629 提交，存在覆盖缺口。

## 命中分类摘要（16 条，均为脱敏指纹）

| 规则 | 条数 | 复核结论 |
| --- | ---: | --- |
| `generic-api-key` | 14 | 全部误报：CSS 设计令牌（6）、Docker 镜像标签（2）、固定模型 ID（3）、变量赋值（3）；其中设计令牌与 `docs/api/` 文档示例**未被当前 allowlist 覆盖**，需补充规则。 |
| `curl-auth-header` | 1 | 误报：`docs/api/api_auth.md` 文档 curl 示例，占位符 `access_token`/`123`/`your-domain.com`；路径未被 allowlist 覆盖。 |
| `private-key` | 1 | `.uap/reports/CODE-REVIEW.json` 历史版本中的**已脱敏审查片段**（字面量 `redacted_snippet` + 截断 DER 前缀 + PEM 标记），无可用密钥本体；HEAD 已无该标记。需人工确认被审源文件是否曾含真实私钥并已轮换。 |

**结论：本次有界扫描未发现可用的真实凭据。** 该结论受限于下列 BLOCKED 项。

## 历史敏感文件类型摘要（`git rev-list --objects --all`）

- 对象记录 140147 条，唯一路径 29326 个。
- `.env`：3 个路径（根 `.env.example` 为占位符模板；`web/.env` 仅 2 个空值键且 HEAD 已不跟踪；`.quality/policy.env` 为策略变量，无凭据）。
- 数据库：main 无 `.db`/`.sqlite`；但 `refs/stash` 的提交 `8a33ec065` 含 **3 个 55MB SQLite 业务库快照** + SHM/WAL（含 users/channels/api_key/token/session 等表结构），**不在 main 历史**。仅检查表名/字段名/大小，未导出数据。
- 日志：289 个 `*.log`，gitleaks 未报命中；是否属正式证据需人工判定。
- 私钥/证书：文件名 0 个；pickaxe 发现的 PEM 标记均为密钥处理代码/测试夹具/上述脱敏报告。
- AI 私有状态：main 含 `.uap/state/tasks.json`（15.4MB）、`.uap/state/events.jsonl`（14.3MB），需确认是否属 UAP 明确要求跟踪的证据。
- 浏览器登录态：无真实 `storage_state.json`/`cookies.json`；仅 Playwright 配置与正式视觉基线。
- 构建产物：`router/web/dist/` 少量文件进入历史；HEAD 无 node_modules/二进制产物。

## BLOCKED / NOT_VERIFIED

1. 无界全量历史 gitleaks 扫描：24m24s 未完成、无退出码 → BLOCKED。
2. >2MB blob（含 55MB 数据库快照、15-30MB 状态/报告）未做内容级秘密扫描 → NOT_VERIFIED。
3. git-lfs 未安装，原生 LFS 验证 BLOCKED；替代的 LFS 指针字符串扫描显示全历史无 LFS 证据。
4. 8225 与 9629 提交差额（1404）未获内容级验证。
5. 历史秘密是否已外泄/已轮换：非只读 Git 审计可判定，需凭据所有者核查。

## 处置建议（本任务未执行）

- 不立即对 main 做历史重写；如覆盖缺口补齐后发现真实凭据，再按安全事件流程评估重写与轮换。
- 对 `refs/stash` 中的数据库快照：由所有者确认后按流程过期/丢弃，并评估数据暴露面。
- 为新增误报类别补充 gitleaks 行级/路径级豁免，并用 `scripts/quality/gitleaks-allowlist.test.sh` 负向探针验证。

## 复现命令

```bash
gitleaks version
gitleaks git . --no-banner --config .quality/gitleaks.toml \
  --max-target-megabytes 2 --report-format json \
  --report-path /tmp/gitleaks-history-bounded.json \
  --redact --log-level info --timeout 900
git rev-list --objects --all | wc -l
git rev-list --all --count
git ls-tree -r 8a33ec065
```
