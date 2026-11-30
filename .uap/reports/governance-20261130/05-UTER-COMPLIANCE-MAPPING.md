# Uter Requirement 合规映射表（Phase 5）

> 基线 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` ｜ 2026-11-30

> 数据源：`REQUIREMENT-TRACEABILITY-MATRIX.json`（真实生成，538 条）。implementation_status 全为 IMPLEMENTED；verification_status 依证据决定。

| 规范 ID | 领域 | 级别 | 需求数 | 已验证(矩阵内) | 实现状态 | 适用 | 当前批次证据 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UAP-00-001 | core | P0 | 18 | 6 | IMPLEMENTED:18 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-00-002 | core | P0 | 20 | 16 | IMPLEMENTED:20 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-00-003 | core | P0 | 19 | 16 | IMPLEMENTED:19 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-00-004 | core | P0 | 19 | 18 | IMPLEMENTED:19 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-01-001 | product | P1 | 15 | 0 | IMPLEMENTED:15 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-01-002 | product | P1 | 17 | 0 | IMPLEMENTED:17 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-01-003 | product | P0 | 16 | 3 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-02-001 | architecture | P1 | 16 | 0 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-02-002 | architecture | P0 | 18 | 8 | IMPLEMENTED:18 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-02-003 | architecture | P2 | 13 | 0 | IMPLEMENTED:13 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-03-001 | agents | P0 | 14 | 4 | IMPLEMENTED:14 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-03-002 | agents | P0 | 16 | 3 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-03-003 | agents | P1 | 16 | 6 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-03-004 | agents | P0 | 16 | 12 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-04-001 | development | P1 | 17 | 0 | IMPLEMENTED:17 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-04-002 | development | P0 | 16 | 0 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-04-003 | development | P1 | 16 | 0 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-05-001 | quality | P0 | 16 | 2 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-05-002 | quality | P0 | 18 | 7 | IMPLEMENTED:18 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-05-003 | quality | P0 | 18 | 1 | IMPLEMENTED:18 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-05-004 | quality | P0 | 16 | 1 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-06-001 | security | P0 | 17 | 0 | IMPLEMENTED:17 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-06-002 | security | P0 | 25 | 14 | IMPLEMENTED:25 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-06-003 | security | P0 | 16 | 0 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-07-001 | cross-platform | P1 | 16 | 0 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-07-002 | cross-platform | P1 | 16 | 0 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-07-003 | cross-platform | P1 | 16 | 0 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-08-001 | delivery | P0 | 16 | 3 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-08-002 | delivery | P0 | 16 | 2 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-08-003 | delivery | P1 | 16 | 7 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-09-001 | evolution | P1 | 16 | 0 | IMPLEMENTED:16 | 是 | 绑定旧批次，当前批次 STALE |
| UAP-09-002 | evolution | P2 | 18 | 0 | IMPLEMENTED:18 | 是 | 绑定旧批次，当前批次 STALE |

## 汇总

- 适用 Requirement：538/538（无 NOT_APPLICABLE）。
- 实现：538/538 IMPLEMENTED。
- 矩阵内独立证据 VERIFIED：129；PROBE_SHARED_EVIDENCE（共享套件不构成独立证据）NOT_VERIFIED：409。
- 当前执行批次：证据全部 stale（并发会话持续改 HEAD/指纹），状态引擎判定 0/538 verified，属 fail-closed 正确行为。
- 判定：implementation 与 verification 状态分离；不因代码存在就标记 VERIFIED。
