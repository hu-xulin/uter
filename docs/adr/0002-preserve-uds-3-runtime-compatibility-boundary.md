---
id: ADR-0002
title: Retire UDS 3.0 runtime compatibility boundary under authorized migration
status: Accepted
date: 2026-11-17
updated: 2026-11-30
decision_owner: Uter Project Owner
clarifies: ADR-0001
authorization: Phase 6 全站迁移启动 + Phase 8 全路由/主题/视口覆盖（项目所有者已授权）
retirement: RETIREMENT=EXECUTED（2026-11-25，已完成验证的消费者）
---

# ADR-0002：UDS 3.0 runtime compatibility boundary 的授权迁移与退役验证

## 背景

UDS 8.0.0 是唯一设计系统事实来源，状态为 `ACCEPTANCE_READY`，但 `accepted=false` 在正式视觉验收完成前不得修改。项目所有者已授权 Phase 6 全站迁移与 Phase 8 全路由/主题/视口覆盖，并裁决"全部按 UDS 8.0.0 执行"；已完成验证的 UDS 3.0 runtime compatibility boundary 于 2026-11-25 执行退役（`RETIREMENT=EXECUTED`，证据见 `docs/design-system/audit/UDS8-RETIREMENT-EXECUTION-EVIDENCE.md`）。授权不等于所有消费者均已验证，未验证消费者仍受本 ADR 保护。

## 决策

1. UDS 8.0.0 的 `TOKEN-MANIFEST.json` 继续作为新建和修改 UI 的唯一设计系统事实来源；不得创建第二套设计系统或第二个 Token 真源。
2. 迁移授权范围已由项目所有者在 Phase 6 / Phase 8 明确给出：全站迁移、覆盖全部真实路由、主题和视口，并绑定当前 HEAD 与可验证验收条件。**不得再以"尚未获得迁移授权"作为阻止迁移或阻止退役验证的理由**。
3. 已完成消费者盘点、兼容行为映射、逐项迁移证据、Web/H5 行为与视觉回归、可访问性验证且无未分类差异的兼容实现，允许按授权退役；退役事实记录为 `RETIREMENT=EXECUTED`。
4. **未验证的消费者继续标记为 `PRESERVED / NOT_VERIFIED_FOR_RETIREMENT`，不得直接删除其兼容代码**。退役验证必须逐项继续：绑定当前 HEAD 的消费者清单、行为验证、视觉验证、兼容性验证与证据清单缺一不可。文件缺失、旧文档删除、静态扫描零命中、`ACCEPTANCE_READY` 均不得单独作为某一消费者退役的证明。
5. 本 ADR 补充并限定 ADR-0001：兼容边界仅用于保护尚未验证的运行时消费者，不构成并行设计系统或新的 Token 来源；所有新 UI 仍必须遵循 UDS 8.0.0。`accepted=false` 属门禁保护字段，不得因退役执行而改写。

## 适用范围

本决策只覆盖仓库中现存的 UDS 3.0 运行时兼容边界及其消费者，不批准新增旧版设计实现，也不批准任何生产部署、数据库变更或真实支付操作。

## 可核验实现锚点

- `docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md`
- `docs/design-system/TOKEN-MANIFEST.json`
- `docs/design-system/UDS-8.0.0-FINAL-IMPLEMENTATION-AND-ACCEPTANCE-REPORT.md`
- `web/src/styles/theme.css`
- `web/src/design-system/tokens/typography.css`

这些路径用于定位当前规范、运行时源文件和状态证据；它们的存在不单独证明兼容边界已完整验证。验证器必须读取文件内容、核对状态并保留失败或未验证结果。

## 后果

- UAP 规范、验证器、探针与知识索引必须将 UDS 8.0.0 的规范就绪状态和 3.0 运行时兼容边界分开判定，并区分"授权已完成"与"逐消费者验证已完成"。
- 不再依赖已删除的 `UDS-8.0.0-MIGRATION-REPORT.md`、`COMPAT-MAP.json` 或 `FINAL-ACCEPTANCE-REPORT.md` 推断迁移状态。
- 已完成当前 HEAD 验证的消费者按 `RETIREMENT=EXECUTED` 记录；尚未完成验证的消费者保持 `PRESERVED / NOT_VERIFIED_FOR_RETIREMENT`，不得报告为已退役，也不得删除其兼容实现。
