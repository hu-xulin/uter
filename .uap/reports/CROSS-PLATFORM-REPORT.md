# Cross-Platform Report

> 由 `./uap report` 依据真实运行产物生成 · 2026-11-28T19:51:31.293Z · UAP 1.0.0
> 数据来源：`.uap/state/`、`.uap/reports/*.json`、`.uap/evidence/` 与实时文件系统探测。

## 平台目录探测

| 路径 | 存在 | 文件数 |
| --- | --- | --- |
| web | YES | 4607 |
| electron | YES | 14 |
| desktop | NO | 0 |
| web/src/design-system | YES | 41 |
| web/src/features/wallet | YES | 43 |
| docs/design-system | YES | 214 |


## 设计系统约束

UDS 8.0.0 文档集：PRESENT / ACCEPTANCE_READY / accepted=false; --ds-* bridge 由 TOKEN-MANIFEST 派生；UDS 3.0 runtime compatibility boundary 已按 ADR-0002 于 2026-11-25 获授权并完成验证后退役（RETIREMENT=EXECUTED），全部按 UDS 8.0.0 执行，不以已删除的 COMPAT/MIGRATION 文件推断现行范围；web/AGENTS.md：存在。

## 结论

仅报告真实探测到的目录与命令结果；未完成独立平台构建验证的部分不标记为 PASS。
