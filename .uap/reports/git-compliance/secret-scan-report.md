# 敏感信息扫描报告

- 状态：PASS
- 扫描模式：staged
- 规则版本：1.0.0
- HEAD：0eabbe07d61bcffa25d292e290fe403c62446d88
- 分支：main
- 扫描文件数：4
- 扫描提交数：不适用

## 执行命令

| 命令 | 退出码 | 结果 |
| --- | ---: | --- |
| git diff --cached --check | 0 | - |
| gitleaks git --staged --no-banner --no-color --config=/Users/lincolnhu/uter/.quality/gitleaks.toml --redact=100 --max-archive-depth=3 --max-target-megabytes=64 --report-format=json --report-path=/Users/lincolnhu/uter/.uap/reports/git-compliance/.gitleaks-23110-1796412271699.json . | 0 | no findings |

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
    "C": 4
  },
  "archive_entries": 0,
  "staged_files": 4,
  "workspace_files": 0
}
```
