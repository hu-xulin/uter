# 敏感信息扫描报告

- 状态：PASS
- 扫描模式：staged
- 规则版本：1.0.0
- HEAD：283a0fefd7a2353ffba5e22eb3353bdf7bc9a4e0
- 分支：main
- 扫描文件数：108
- 扫描提交数：不适用

## 执行命令

| 命令 | 退出码 | 结果 |
| --- | ---: | --- |
| git diff --cached --check | 0 | - |
| gitleaks git --staged --no-banner --no-color --config=/Users/lincolnhu/uter/.quality/gitleaks.toml --redact=100 --max-archive-depth=3 --max-target-megabytes=64 --report-format=json --report-path=/Users/lincolnhu/uter/.uap/reports/git-compliance/.gitleaks-23734-1796493818372.json . | 0 | no findings |

## 发现

| 规则 | 严重度 | 文件 | 行号 | 脱敏摘要 |
| --- | --- | --- | ---: | --- |
| （无） | - | - | - | - |

## 阻断与未验证项

无。

## 统计

```json
{
  "categories": {
    "C": 54,
    "A": 53,
    "E": 1
  },
  "archive_entries": 0,
  "staged_files": 108,
  "workspace_files": 0,
  "baseline_entries": 785,
  "baseline_active": 778,
  "baseline_expired": 0,
  "suppressed_findings": 0
}
```
