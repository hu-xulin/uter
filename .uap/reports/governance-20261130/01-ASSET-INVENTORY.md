# UAP 全量资产清单（Phase 1）

> 生成时间：2026-11-30 ｜ 基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` ｜ 分支：`main`

> 本清单为只读盘点结果，不改动任何既有资产。运行时产物（evidence/state/reports）不计入核心源码资产。

## 1. 资产总览

| 类别 | 数量 | 说明 |
| --- | --- | --- |
| 核心文件总数 | 160 | 排除 evidence/state/reports 后的 UAP 文件 |
| 规范定义 | 32 | UAP-00-001 ~ UAP-09-002，32 个唯一 ID |
| 运行时组件 | 11 | 10 个可测试组件 + status-engine 辅助模块 |
| 校验器 | 11 | 按 domain 注册的校验器模块 |
| 执行引擎 | 12 | 产品/架构/开发/审查/测试/修复/安全/跨平台/交付/知识 |
| 工具脚本 | 30 | 生成/验证/审计/修复工具 |
| 测试文件 | 25 | 含正反/负向测试 |
| JSON Schema | 7 | 结果/证据/任务/状态 Schema |
| YAML 配置 | 7 | 规范/权限/执行映射/探针/校验器/工作流注册 |
| 运行时证据产物 | 13706 | evidence/ 目录，历史绑定证据 |
| 运行时状态产物 | 32 | state/ 目录 |
| 运行时报告产物 | 135 | reports/ 目录 |

## 2. 执行入口与 CI 集成

- `AGENTS.md`
- `CLAUDE.md`
- `.github/workflows/ci.yml`
- `uap`
- `scripts/verify-all.sh`

## 3. 审计分类（A–J）摘要

- **A_correct_current**：规范层32份+配置层8份+运行时10组件+执行引擎10个+验证层32个+证据/状态引擎
- **B_needs_completion**：证据绑定链（tests/validators/build 结果未绑定当前 execution）
- **C_outdated**：历史报告/卡片绑定旧 HEAD（属运行时产物，应重生成而非手工改）
- **I_missing**：Requirement evidence records 409/538 缺失
- **J_unverified**：3 个 P1 校验器缺陷(adr/web/consistency)需根因修复

## 4. 唯一性与有效性核对

- 规范 ID：32 个，无重复；32 个规范文件全部存在。
- 校验器 ID：32 个，无重复。
- `.uap/` 内 Markdown 链接：1 条失效，位于历史报告 `UAP-UTER-FINAL-ACCEPTANCE-20261116.md`，指向已退役 ADR-0002；该报告已标注 HISTORICAL，按"历史报告只追加更正不改写"保留。

> 逐文件资产明细见 `ASSET-INVENTORY.json` 的 `assets` 数组。
