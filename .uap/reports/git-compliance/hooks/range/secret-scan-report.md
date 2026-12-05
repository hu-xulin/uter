# 敏感信息扫描报告

- 状态：PASS
- 扫描模式：range
- 规则版本：1.0.0
- HEAD：cb1e4f04a71655ecd5146e3a7da2814ba7bad5af
- 分支：main
- 扫描文件数：0
- 扫描提交数：不适用

## 执行命令

| 命令 | 退出码 | 结果 |
| --- | ---: | --- |
| gitleaks git --no-banner --no-color --config=/Users/lincolnhu/uter/.quality/gitleaks.toml --redact=100 --max-archive-depth=3 --max-target-megabytes=64 --report-format=json --report-path=/Users/lincolnhu/uter/.uap/reports/git-compliance/.gitleaks-71778-1796468654295.json --log-opts=refs/heads/main..refs/heads/main . | 0 | no findings |

## 发现

| 规则 | 严重度 | 文件 | 行号 | 脱敏摘要 |
| --- | --- | --- | ---: | --- |
| （无） | - | - | - | - |

## 阻断与未验证项

无。

## 统计

```json
{
  "categories": {},
  "archive_entries": 0,
  "staged_files": 0,
  "workspace_files": 0,
  "baseline_entries": 785,
  "baseline_active": 778,
  "baseline_expired": 0,
  "suppressed_findings": 0
}
```
