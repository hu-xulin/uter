# 敏感信息扫描报告

- 状态：PASS
- 扫描模式：staged
- 规则版本：1.0.0
- HEAD：ec9da3216008c2d565a9160578d73c98d9f63f91
- 分支：main
- 扫描文件数：17
- 扫描提交数：不适用

## 执行命令

| 命令 | 退出码 | 结果 |
| --- | ---: | --- |
| git diff --cached --check | 0 | - |
| gitleaks git --staged --no-banner --no-color --config=/Users/lincolnhu/uter/.quality/gitleaks.toml --redact=100 --max-archive-depth=3 --max-target-megabytes=64 --report-format=json --report-path=/Users/lincolnhu/uter/.uap/reports/git-compliance/.gitleaks-13154-1796257700265.json . | 0 | no findings |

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
    "A": 6,
    "C": 11
  },
  "archive_entries": 0,
  "staged_files": 302,
  "workspace_files": 0
}
```
