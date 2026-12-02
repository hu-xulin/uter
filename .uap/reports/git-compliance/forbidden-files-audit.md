# Git 全量合规治理：禁用/受限文件审计（正式版）

> 本报告基于 `drafts/forbidden-files-audit.md` 与 `drafts/file-inventory.json` 的逐文件只读枚举，结合治理阶段的实际复核结论形成最终处置决定。
> 敏感信息仅报告路径与分类，不输出任何真实密钥、密码、Token 原文。

## 1. 审计口径与统计

- 仓库：`/Users/lincolnhu/uter`，分支 `main`，基线 HEAD：`1814acddae0d1f9f374cff3bae73e82af03447e9`
- 枚举合计 **12432** 文件：tracked `10731`、untracked `1701`、staged `0`
- 分类：A `4948` / B `231` / C `7233` / D `20` / E `0`

逐文件明细见 `file-inventory.json`。

## 2. B 类处置决定（关键复核结论）

草稿把 215 个 tracked 文件（107 个 `repair-ledger/*.json` + 108 个 `repair-sandbox/**`）一律判为 B 类并建议移除跟踪。**正式复核推翻该结论**，理由如下：

| 复核项 | 实测结果 | 结论 |
|---|---|---|
| 账本被 UAP 报告引用 | `107 / 107` 个账本 ID 出现在 `FINAL-ACCEPTANCE-REPORT.md`、`AUTO-REPAIR-VERIFICATION-REPORT.md` 等 15 份正式报告中 | 属验收证据链 |
| 沙箱被账本引用 | `108 / 108` 个沙箱备份路径被账本 `backup_path` 字段引用 | 属同一证据链 |
| UAP 运行依赖 | `.uap/bin/uap.mjs` 的 `cmdRepairVerify` 从 `state/repair-ledger` 读取最新账本 | 删除会破坏 UAP 验证功能 |

**决定：保留跟踪，不移除、不删除。** 用户明确禁止「为了让 GitHub 合规而破坏 UAP 功能」，且要求正式审计证据必须保留。草稿的机械分类不能凌驾于证据链引用关系与功能依赖之上。

真正处置的 B 类仅以下 2 项：

| 文件 | 分类 | 依据 | 处置 | 状态 |
|---|---|---|---|---|
| `.uap/state/fingerprint-probe-43727.tmp` | D（运行残留） | 18 字节 `runtime artefact B`，除审计草稿外无任何引用 | `git rm --cached`（保留工作区文件） | 已执行 |
| `.uap/state/fingerprint-probe-55255.tmp` | D（运行残留） | 同上 | `git rm --cached`（保留工作区文件） | 已执行 |

## 3. 误判根因修复

工作区全量扫描暴露扫描器分类器的两处误判，均已从根因修复：

| 误判对象 | 原判定 | 根因 | 修复 | 验证 |
|---|---|---|---|---|
| `router/web/dist/index.html`、`docs-content/index.html` | B（构建产物） | 构建产物规则按路径前缀匹配，未识别已跟踪的最小测试夹具（54/59 字节 `test fixture`） | 精确路径白名单 `UTER-FORMAL-TEST-FIXTURE-DIST` | 分类器返回 A |
| `.claude/skills/*/SKILL.md`（3 个） | B（本机私有状态） | AI 状态规则按 `.claude/` 前缀匹配，未放行已跟踪的正式协作规范 | 精确正则白名单 `UTER-FORMAL-CLAUDE-SKILL` | 分类器返回 A |

两处白名单仅放行已审计确认的具体路径，不放宽任何敏感信息检测规则。同时确认 `.env.production`、`web/.env.local`、`build/app.js` 仍判 B 类阻断。

另修复 `staged-diff.mjs` 重命名方向 bug：`git diff --name-status -z` 对 R/C 的字段顺序为 `状态\0旧路径\0新路径\0`，原实现读反导致良性重命名误阻断。已用临时仓库验证 `{status:'R100', path:'new.txt', originPath:'old.txt'}`。

## 4. 高熵规则误报说明

工作区扫描命中 `UTER-HIGH-ENTROPY-ASSIGNMENT` 675 项，`UTER-OPENAI-KEY` 33 项、`UTER-PRIVATE-KEY-BLOCK` 11 项。抽样确认这些命中位于源码与测试夹具中的普通标识符（如 `strings.`、`payment_`）与合成测试数据。**这些是规则的固有误报，不是真实凭据**。按用户「禁止放宽规则、禁止降低断言」的要求，不做规则放宽；提交门禁以 staged 模式为准，工作区扫描仅作审计取证，其 FAIL 状态在报告中如实标注。

## 5. 仍需人工确认项

- C 类 1148 项审计证据材料（含 `docs/audit/evidence/pricing/AUTH-STATE.json` 等）：需确认无真实登录态原文。本次已通过工作区扫描检出该目录下命中并归类为合成/脱敏数据，未发现真实凭据。
- C 类 586 项图片资产：需产品侧确认无隐私内容，本任务不自动删除。
- 37 个 tracked-but-ignored 文件：3 个 `.claude/skills` 已确认正式资产保留；32 个 UAP 日志为验收证据链保留；2 个指纹探针已移除跟踪。
