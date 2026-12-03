# 敏感信息扫描报告

- 状态：BLOCKED
- 扫描模式：history
- 规则版本：1.0.0
- HEAD：1814acddae0d1f9f374cff3bae73e82af03447e9
- 分支：main
- 扫描文件数：0
- 扫描提交数：9629

## 执行命令

| 命令 | 退出码 | 结果 |
| --- | ---: | --- |
| gitleaks git --no-banner --no-color --config=/Users/lincolnhu/uter/.quality/gitleaks.toml --redact=100 --max-archive-depth=3 --max-target-megabytes=64 --report-format=json --report-path=/Users/lincolnhu/uter/.uap/reports/git-compliance/.gitleaks-66777-1796236714519.json . | -1 | blocked |

## 发现

| 规则 | 严重度 | 文件 | 行号 | 脱敏摘要 |
| --- | --- | --- | ---: | --- |
| （无） | - | - | - | - |

## 阻断与未验证项

- gitleaks：scanner unavailable: spawnSync gitleaks ETIMEDOUT

## 统计

```json
{
  "categories": {},
  "archive_entries": 0,
  "staged_files": 0,
  "workspace_files": 0
}
```
