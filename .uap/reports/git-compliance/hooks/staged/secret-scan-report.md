# 敏感信息扫描报告

- 状态：FAIL
- 扫描模式：staged
- 规则版本：1.0.0
- HEAD：c31d8b6f6ccae1acdd8a89d35fc69c29e65af4dd
- 分支：main
- 扫描文件数：413
- 扫描提交数：不适用

## 执行命令

| 命令 | 退出码 | 结果 |
| --- | ---: | --- |
| git diff --cached --check | 0 | - |
| gitleaks git --staged --no-banner --no-color --config=/Users/lincolnhu/uter/.quality/gitleaks.toml --redact=100 --max-archive-depth=3 --max-target-megabytes=64 --report-format=json --report-path=/Users/lincolnhu/uter/.uap/reports/git-compliance/.gitleaks-78401-1796366095873.json . | 0 | no findings |

## 发现

| 规则 | 严重度 | 文件 | 行号 | 脱敏摘要 |
| --- | --- | --- | ---: | --- |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | .uap/reports/git-compliance/drafts/uap-integration-draft.md | 54 | 34`、…<sha256:e3792d47e950> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | controller/upstream_monitor.go | 73 | stri…<sha256:161fdba173a3> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | relay/common/relay_info.go | 422 | comm…<sha256:e27493cfb360> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | service/upstream_monitor_cache_visibility_test.go | 92 | &Pro…<sha256:af2af2bb2d8b> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | service/upstream_monitor_run.go | 237 | prob…<sha256:9cf2ab0918da> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | service/upstream_monitor_run.go | 271 | mode…<sha256:75d61eac71a1> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | service/upstream_monitor_thrifty_test.go | 76 | &Pro…<sha256:53b9a8a38aee> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | web/src/features/models/components/dialogs/create-deployment-drawer.tsx | 340 | valu…<sha256:953243041cc2> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | web/src/features/system-settings/auth/custom-oauth/components/provider-form-dialog.tsx | 136 | prop…<sha256:b48b010924a9> |
| UTER-HIGH-ENTROPY-ASSIGNMENT | MAJOR | web/src/features/system-settings/auth/custom-oauth/components/provider-form-dialog.tsx | 178 | isMa…<sha256:3c8f588050bf> |

## 阻断与未验证项

无。

## 统计

```json
{
  "categories": {
    "C": 178,
    "A": 234,
    "E": 1
  },
  "archive_entries": 0,
  "staged_files": 413,
  "workspace_files": 0
}
```
