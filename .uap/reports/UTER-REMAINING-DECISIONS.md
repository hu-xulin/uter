# 需要项目所有者决策的事项

| 字段 | 值 |
| --- | --- |
| audit_head | 4e27ea8141d5aa40b27e06ecaaadbbcd92efd802 |
| branch | main |
| execution_id | UAP-EXEC-20261130082757-c1bb3bcf |
| worktree_fingerprint | 343802989100892eb25bc2f092e6a091db62ef6987256259f7555f527ea99bf5 |
| environment_fingerprint | 1df5a854a84ec20bd7bf0a826c440470783b2785a8130ce284b2ba986ad1343a |
| generated_at | 2026-11-30T08:27:59.064Z |

> **证据批次一致性：FAIL** — 0/28 条命令证据绑定当前 execution_id。命令证据跨批次采集，未逐条绑定当前 execution_id/HEAD；不得作为单一当前批次的最终验收依据。历史条目仅作审计追溯。


## 需要项目所有者决策的事项

| 编号 | 事项 | 本次执行处理 |
| --- | --- | --- |
| B01 | 旧版本已删除 | 项目所有者授权：UDS 8.0.0 为唯一设计系统；旧版本决策记录、退役证据与兼容层文件已全部删除，运行时无旧版 Token，设计门禁 fail-closed 拦截回归 |
| B02 | UDS 8.0.0 最终视觉接受 | accepted=false 保持不变 |
| B03 | 历史 BASELINE 与旧证据 | 原样保留，标记 HISTORICAL_ONLY，不篡改 |
| B04 | 历史报告和过期报告 | 保留并由当前基线自动分类 HISTORICAL_ONLY |
| B05 | 生产数据库验证 | DENY，未执行 |
| B06 | 生产部署 | DENY，未执行 |
| B07 | 真实支付和退款 | DENY，仅模拟 |
| B08 | 外部服务商沙箱调用 | 无真实凭证/授权，BLOCKED |
| B09 | 不可逆数据迁移、历史 Git 重写 | 不自动执行 |

## 未解决问题

- 最终验收报告记录问题：147
- 缺陷登记项：10
- 批次一致性：FAIL（见 STATUS-CONSISTENCY.json）
- 历史报告不可用于当前验收：46 份（分类见 CURRENT-EXECUTION-BASELINE.json.historical_only_reports）

