# 敏感信息扫描报告

- 状态：BLOCKED
- 扫描模式：staged
- 规则版本：1.0.0
- HEAD：21b73fcd03d4df7ed99e476016b6804bfa211d82
- 分支：main
- 扫描文件数：560
- 扫描提交数：不适用

## 执行命令

| 命令 | 退出码 | 结果 |
| --- | ---: | --- |
| git diff --cached --check | 2 | - |
| gitleaks git --staged --no-banner --no-color --config=/Users/lincolnhu/uter/.quality/gitleaks.toml --redact=100 --max-archive-depth=3 --max-target-megabytes=64 --report-format=json --report-path=/Users/lincolnhu/uter/.uap/reports/git-compliance/.gitleaks-46469-1796265369444.json . | 0 | no findings |

## 发现

| 规则 | 严重度 | 文件 | 行号 | 脱敏摘要 |
| --- | --- | --- | ---: | --- |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | .uap/reports/git-compliance/drafts/uap-integration-draft.md | 54 | 34`、…<sha256:e3792d47e950> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | docs/audit/evidence/pricing/fetch-pricing.mjs | 38 | proc…<sha256:dcbf0401b330> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | docs/audit/evidence/pricing/fetch-pricing.mjs | 59 | logi…<sha256:8b9d767db04d> |

## 阻断与未验证项

- staged-diff：git diff --cached --check failed

## 统计

```json
{
  "categories": {
    "C": 541,
    "A": 18,
    "E": 1
  },
  "archive_entries": 0,
  "staged_files": 4080,
  "workspace_files": 0
}
```
