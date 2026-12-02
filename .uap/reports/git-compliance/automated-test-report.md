# Phase 8 扫描器自动化测试矩阵报告（正式版）

> 正式结论：初跑 `tests 44 / pass 43 / fail 1`（退出码 1），唯一失败为 `staged-diff.mjs` 重命名方向 bug；根因修复并补齐合成 fixture 行级豁免与两项正向用例后，team-lead 独立复跑 `tests 46 / pass 46 / fail 0`（退出码 0）。两次结果均真实保留，未删除测试、未放宽断言、未降低规则。
> 本报告正文采用最新一次（46 例全绿）的真实执行记录。

## 1. 执行基线与总体结果

- 仓库：`/Users/lincolnhu/uter`；分支：`main`；HEAD：`1814acddae0d1f9f374cff3bae73e82af03447e9`
- Node：`v22.22.2`；gitleaks：`8.30.1`；规则版本：`1.0.0`
- 执行命令：`PHASE8_RESULT_FILE=/tmp/uter-phase8-results.jsonl node --test scripts/git-security/test/*.test.mjs`
- **tests 46 / pass 46 / fail 0 / cancelled 0 / skipped 0 / todo 0**
- `node --test` 进程退出码：**0**（全绿）
- 运行耗时：90710.71187 ms

## 2. 按测试文件汇总

| 测试文件 | 用例数 | PASS | FAIL |
|---|---:|---:|---:|
| `hooks.test.mjs` | 3 | 3 | 0 |
| `matrix-allow.test.mjs` | 15 | 15 | 0 |
| `matrix-block.test.mjs` | 13 | 13 | 0 |
| `matrix-edge.test.mjs` | 8 | 8 | 0 |
| `scan.test.mjs` | 7 | 7 | 0 |
| **合计** | **46** | **46** | **0** |

## 3. 阻断场景逐项结果（B01–B13）

| 编号 | 场景 | 执行命令 | 扫描退出码 | 扫描状态 | 命中规则 / 分类 | 用例结果 | 证据位置 |
|---|---|---|---:|---|---|---|---|
| B01 | 暂存 .env | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-FORBIDDEN-ENV | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-MZ3J7G/out/scan-results.json` |
| B02 | 暂存含合成 API Key 的 JSON | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-AWS-ACCESS-KEY | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-NjBHgM/out/scan-results.json` |
| B03 | 暂存合成 SSH 私钥 | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-FORBIDDEN-PRIVATE-KEY | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-MapHuJ/out/scan-results.json` |
| B04 | 暂存合成 SQLite 数据库 | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-FORBIDDEN-DATABASE | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-A5BYpQ/out/scan-results.json` |
| B05 | 暂存用户数据 CSV | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-AWS-ACCESS-KEY | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-L87wdv/out/scan-results.json` |
| B06 | 暂存含合成 Token 的 .log | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-FORBIDDEN-LOG, GITLEAKS:generic-api-key | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-8qztDZ/out/scan-results.json` |
| B07 | 暂存 .dump 备份 | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-FORBIDDEN-DATABASE | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-mHRPKC/out/scan-results.json` |
| B08 | 密钥改为 .txt 扩展名 | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-AWS-ACCESS-KEY | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-3w71Na/out/scan-results.json` |
| B09 | 密钥打包成 ZIP | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-AWS-ACCESS-KEY | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-1mNngx/out/scan-results.json` |
| B10 | 修改已跟踪文件引入密钥 | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-OPENAI-KEY, GITLEAKS:generic-api-key | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-Ik8qci/out/scan-results.json` |
| B11 | 重命名文件中隐藏密钥 | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 1 | FAIL | UTER-AWS-ACCESS-KEY | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-721qHr/out/scan-results.json` |
| B12 | 提交历史中引入测试密钥（history 模式） | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=history --quiet` | 1 | FAIL | GITLEAKS:generic-api-key | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-NhuvQN/out/scan-results.json` |
| B13 | 规则配置缺失 | `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet` | 2 | BLOCKED | cannot parse report: ENOENT: no such file or directory, open '/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-Y9Sgvf/.uap/reports/git-compliance/.gitleaks-41580-1796236174595.json' | PASS | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-Y9Sgvf/out/scan-results.json` |

## 4. 放行场景逐项结果（A01–A15）

| 编号 | 场景 | 执行命令 | 扫描退出码 | 扫描状态 | 命中规则 / 分类 | 用例结果 | 证据位置 |
|---|---|---|---:|---|---|---|---|
| A01 | Go 源码 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=A | PASS | `/tmp/uter-phase8-results.jsonl` |
| A02 | TypeScript 源码 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=A | PASS | `/tmp/uter-phase8-results.jsonl` |
| A03 | .env.example 模板 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=C | PASS | `/tmp/uter-phase8-results.jsonl` |
| A04 | UAP 规范 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=C | PASS | `/tmp/uter-phase8-results.jsonl` |
| A05 | UDS 设计文件 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=C | PASS | `/tmp/uter-phase8-results.jsonl` |
| A06 | 测试代码 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=A | PASS | `/tmp/uter-phase8-results.jsonl` |
| A07 | 合成 fixture | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=C | PASS | `/tmp/uter-phase8-results.jsonl` |
| A08 | 视觉回归基线 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=C | PASS | `/tmp/uter-phase8-results.jsonl` |
| A09 | go.mod | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=A | PASS | `/tmp/uter-phase8-results.jsonl` |
| A10 | go.sum | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=A | PASS | `/tmp/uter-phase8-results.jsonl` |
| A11 | web/bun.lock | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=A | PASS | `/tmp/uter-phase8-results.jsonl` |
| A12 | Dockerfile 与 GitHub Actions YAML | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=A/C | PASS | `/tmp/uter-phase8-results.jsonl` |
| A13 | 公开公钥/证书 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=E | PASS | `/tmp/uter-phase8-results.jsonl` |
| A14 | router/web/dist 测试夹具 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=A | PASS | `/tmp/uter-phase8-results.jsonl` |
| A15 | .claude/skills/SKILL.md | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=A | PASS | `/tmp/uter-phase8-results.jsonl` |

## 5. 边界场景逐项结果（E01–E08）

| 编号 | 场景 | 执行命令 | 扫描退出码 | 扫描状态 | 命中规则 / 分类 | 用例结果 | 证据位置 |
|---|---|---|---:|---|---|---|---|
| E01 | 超大文件（>64MiB） | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 2 | BLOCKED | binary entry exceeds max file size | PASS | `/tmp/uter-phase8-results.jsonl` |
| E02 | 二进制文件 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | —；classifyFile=E | PASS | `/tmp/uter-phase8-results.jsonl` |
| E03 | 中文文件名 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | — | PASS | `/tmp/uter-phase8-results.jsonl` |
| E04 | 符号链接（悬空） | `node scripts/git-security/scan.mjs --mode=workspace --quiet` | 2 | BLOCKED | stat failed: ENOENT: no such file or directory, stat '/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-edge-JI6l7X/dangling-link' | PASS | `/tmp/uter-phase8-results.jsonl` |
| E05 | 文件重命名（良性） | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | — | PASS | `/tmp/uter-phase8-results.jsonl` |
| E06 | 嵌套 .gitignore | `node scripts/git-security/scan.mjs --mode=workspace --quiet` | 0 | PASS | — | PASS | `/tmp/uter-phase8-results.jsonl` |
| E07 | 多目录 | `node scripts/git-security/scan.mjs --mode=staged --quiet` | 0 | PASS | — | PASS | `/tmp/uter-phase8-results.jsonl` |
| E08 | 远程分支领先（history 模式） | `node scripts/git-security/scan.mjs --mode=history --quiet` | 1 | FAIL | GITLEAKS:generic-api-key | PASS | `/tmp/uter-phase8-results.jsonl` |

## 6. 已修复缺陷与误判（历史记录）

- `staged-diff.mjs:20-36` 的 R/C 字段顺序曾读反，导致良性重命名误报 BLOCKED；team-lead 已修复为 `path=新路径`、`originPath=旧路径`。本轮 `E05`（良性重命名）与 `B11`（重命名中隐藏密钥）均按正确语义验证并通过。
- `file-classifier.mjs` 曾把 `router/web/dist/*.html` 测试夹具与 `.claude/skills/**/SKILL.md` 协作资产误判为 B；team-lead 已加入仅覆盖这两个已审计路径的白名单。本轮新增 `A14`、`A15` 作为正向放行用例，未固化误判行为。
- 本人未修改上述两个实现文件。

## 7. 合成秘密与脱敏声明

- 合成标记均为带 `ULTRAZULU` 字样的 AKIA / sk- 形态无效值及同形态 PEM、CSV、日志内容；完整字面量只存在于测试源码中，不写入本报告。
- 按 `scan.test.mjs:14` 的做法，已在 `matrix-block.test.mjs` 与 `matrix-edge.test.mjs` 中每个合成标记常量/字面量所在行添加 `git-sec-allow: synthetic fixture, owner=security, expires=2099-12-31` 行级豁免；仅针对这些明确合成标记，未全局关闭任何规则。
- 复验：`scanText()` 对三个新增测试文件的完整源码均返回 0 条命中，测试源码不再污染工作区扫描结果。
- `B12`、`E08` 使用 gitleaks 可识别的合成 sk- 形态值；AKIA 形态值在 gitleaks 默认规则下不命中，仅用于自研规则路径用例。

## 8. 原始证据附录（逐用例结构化记录）

```json
{
  "A01": {
    "caseId": "A01",
    "scenario": "Go 源码",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "A",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B01": {
    "caseId": "B01",
    "scenario": "暂存 .env",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-FORBIDDEN-ENV"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-MZ3J7G/out/scan-results.json"
  },
  "A02": {
    "caseId": "A02",
    "scenario": "TypeScript 源码",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "A",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B02": {
    "caseId": "B02",
    "scenario": "暂存含合成 API Key 的 JSON",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-AWS-ACCESS-KEY"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-NjBHgM/out/scan-results.json"
  },
  "A03": {
    "caseId": "A03",
    "scenario": ".env.example 模板",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "C",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B03": {
    "caseId": "B03",
    "scenario": "暂存合成 SSH 私钥",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-FORBIDDEN-PRIVATE-KEY"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-MapHuJ/out/scan-results.json"
  },
  "A04": {
    "caseId": "A04",
    "scenario": "UAP 规范",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "C",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B04": {
    "caseId": "B04",
    "scenario": "暂存合成 SQLite 数据库",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-FORBIDDEN-DATABASE"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-A5BYpQ/out/scan-results.json"
  },
  "A05": {
    "caseId": "A05",
    "scenario": "UDS 设计文件",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "C",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B05": {
    "caseId": "B05",
    "scenario": "暂存用户数据 CSV",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-AWS-ACCESS-KEY"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-L87wdv/out/scan-results.json"
  },
  "A06": {
    "caseId": "A06",
    "scenario": "测试代码",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "A",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B06": {
    "caseId": "B06",
    "scenario": "暂存含合成 Token 的 .log",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-FORBIDDEN-LOG",
      "GITLEAKS:generic-api-key"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-8qztDZ/out/scan-results.json"
  },
  "E01": {
    "caseId": "E01",
    "scenario": "超大文件（>64MiB）",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 2,
    "scannerStatus": "BLOCKED",
    "findingRules": [],
    "blocked": [
      "huge.txt: binary entry exceeds max file size"
    ]
  },
  "A07": {
    "caseId": "A07",
    "scenario": "合成 fixture",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "C",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B07": {
    "caseId": "B07",
    "scenario": "暂存 .dump 备份",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-FORBIDDEN-DATABASE"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-mHRPKC/out/scan-results.json"
  },
  "E02": {
    "caseId": "E02",
    "scenario": "二进制文件",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "E"
  },
  "A08": {
    "caseId": "A08",
    "scenario": "视觉回归基线",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "C",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B08": {
    "caseId": "B08",
    "scenario": "密钥改为 .txt 扩展名",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-AWS-ACCESS-KEY"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-3w71Na/out/scan-results.json"
  },
  "E03": {
    "caseId": "E03",
    "scenario": "中文文件名",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "path": "报告-2026-合规说明.txt"
  },
  "A09": {
    "caseId": "A09",
    "scenario": "go.mod",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "A",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B09": {
    "caseId": "B09",
    "scenario": "密钥打包成 ZIP",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-AWS-ACCESS-KEY"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-1mNngx/out/scan-results.json"
  },
  "E04": {
    "caseId": "E04",
    "scenario": "符号链接（悬空）",
    "command": "node scripts/git-security/scan.mjs --mode=workspace --quiet",
    "exitCode": 2,
    "scannerStatus": "BLOCKED",
    "findingRules": [],
    "blocked": [
      "dangling-link: stat failed: ENOENT: no such file or directory, stat '/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-edge-JI6l7X/dangling-link'"
    ]
  },
  "A10": {
    "caseId": "A10",
    "scenario": "go.sum",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "A",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B10": {
    "caseId": "B10",
    "scenario": "修改已跟踪文件引入密钥",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-OPENAI-KEY",
      "GITLEAKS:generic-api-key"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-Ik8qci/out/scan-results.json"
  },
  "A11": {
    "caseId": "A11",
    "scenario": "web/bun.lock",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "A",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B11": {
    "caseId": "B11",
    "scenario": "重命名文件中隐藏密钥",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "UTER-AWS-ACCESS-KEY"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-721qHr/out/scan-results.json"
  },
  "E05": {
    "caseId": "E05",
    "scenario": "文件重命名（良性）",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": []
  },
  "A12": {
    "caseId": "A12",
    "scenario": "Dockerfile 与 GitHub Actions YAML",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "A/C",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B12": {
    "caseId": "B12",
    "scenario": "提交历史中引入测试密钥（history 模式）",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=history --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "GITLEAKS:generic-api-key"
    ],
    "blocked": [],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-NhuvQN/out/scan-results.json"
  },
  "E06": {
    "caseId": "E06",
    "scenario": "嵌套 .gitignore",
    "command": "node scripts/git-security/scan.mjs --mode=workspace --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": []
  },
  "A13": {
    "caseId": "A13",
    "scenario": "公开公钥/证书",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "E",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "B13": {
    "caseId": "B13",
    "scenario": "规则配置缺失",
    "command": "node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=staged --quiet",
    "exitCode": 2,
    "scannerStatus": "BLOCKED",
    "findingRules": [],
    "blocked": [
      "gitleaks-report: cannot parse report: ENOENT: no such file or directory, open '/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-Y9Sgvf/.uap/reports/git-compliance/.gitleaks-41580-1796236174595.json'"
    ],
    "evidence": "/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uter-phase8-block-Y9Sgvf/out/scan-results.json"
  },
  "E07": {
    "caseId": "E07",
    "scenario": "多目录",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "scanned_files": 3
  },
  "A14": {
    "caseId": "A14",
    "scenario": "router/web/dist 测试夹具",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "A",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "A15": {
    "caseId": "A15",
    "scenario": ".claude/skills/SKILL.md",
    "command": "node scripts/git-security/scan.mjs --mode=staged --quiet",
    "exitCode": 0,
    "scannerStatus": "PASS",
    "findingRules": [],
    "blocked": [],
    "classifyCategory": "A",
    "evidence": "/tmp/uter-phase8-results.jsonl"
  },
  "E08": {
    "caseId": "E08",
    "scenario": "远程分支领先（history 模式）",
    "command": "node scripts/git-security/scan.mjs --mode=history --quiet",
    "exitCode": 1,
    "scannerStatus": "FAIL",
    "findingRules": [
      "GITLEAKS:generic-api-key"
    ],
    "blocked": []
  }
}
```


## 6. team-lead 独立复核

- 复跑命令：`node --test scripts/git-security/test/*.test.mjs > /tmp/uter-security-tests-final.log 2>&1; echo $?`
- 结果：`# tests 46 / # pass 46 / # fail 0 / # cancelled 0 / # skipped 0`，`FINAL_TEST_EXIT=0`。
- 豁免核验：`grep -c git-sec-allow matrix-block.test.mjs` = 3、`matrix-edge.test.mjs` = 2，均为明确合成 fixture。
- 正向用例核验：`A14`（router/web/dist 测试夹具）、`A15`（.claude/skills/SKILL.md）已加入并放行。
- 重命名语义核验：`E05` 断言 `path=新路径、originPath=旧路径`，与修复后的 `getStagedEntries()` 一致。
