# Uter 定价治理整改 · 第 4 章验收报告（P0 价格维度完整性与比较键唯一性）

- 执行时间：2026-12-04 22:19–23:05（GMT+8）
- 审计基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`（与施工单审计基线一致）
- 基线工作树：已存在大量未提交改动（第 3 章成果）。本次执行**未清理、未覆盖、未重置、未提交**任何既有改动。
- 最终状态：**PARTIALLY_VERIFIED**
  - Phase 0–5 的生产代码与回归测试已落地，新增全部定向测试与前端 pricing 全量测试通过；
  - Phase 6 全量门禁**未取得全绿证据**：MySQL/PostgreSQL 环境未就绪，且同期存在并发会话在同批文件推进另一组改动，造成旧测试与新守卫不匹配；
  - 定价页真实浏览器截图、Relay 端到端计费与账单验证未执行。

---

## 1. 结论摘要（对齐施工单 4.17）

| 验收项 | 状态 | 证据 |
|---|---|---|
| 4.17.1 统一维度契约 | 已实现 | `ChannelPricingDimensions`（13 维）为 DB/缓存/比较唯一来源 |
| 4.17.2 数据库身份隔离 | SQLite 已验证 | 8 类条件互斥测试通过；MySQL/PG 未执行 |
| 4.17.3 缓存隔离 | 已验证 | 缓存键 5 段→6 段 + 失效逻辑回归测试 |
| 4.17.4 自动同步不跨条件 | 已验证 | upsert 候选枚举 + tier 过滤 + fail-closed + 3 项同步回归 |
| 4.17.5 官方价格条件 | 部分 | ServiceTier 从证据提取；Batch/LongContext 上游未声明保持 UNKNOWN |
| 4.17.6 渠道报价条件 | 部分 | 同上；不伪造未声明维度 |
| 4.17.7 采购成本 | 代码已验证 | 已验证合同不被同步覆盖；外部证据仍 BLOCKED |
| 4.17.8 售价规则基准 | 已验证 | 沿用第 3 章 base_price_kind 机制，未削弱 |
| 4.17.9 最低价格同条件竞争 | 部分 | `ComparePricingDimensions` 已实现；未接入 `channelPricePreferred` 主路径 |
| 4.17.10 折扣溢价不跨条件 | 部分 | 比较结果带身份；主展示路径未强制校验 |
| 4.17.11 定价页展示适用范围 | 部分 | scope 进缓存键 + 后端身份透出；卡片 UI 未改 |
| 4.17.12 监测账单维度一致 | 代码已验证 | `VerifyBillingDimensions` fail-closed + 探针维度声明接入 |
| 4.17.13 多数据库迁移 | **未执行** | MySQL/PG DSN 未配置、端口关闭 |
| 4.17.14 兼容性可追溯 | SQLite 已验证 | 历史行迁移/幂等/冲突隔离测试通过 |
| 4.17.15 全量测试 | **未通过** | 见 §6 阻塞原因 |

---

## 2. 修改文件清单

| 文件 | 改动 |
|---|---|
| `model/channel_model_pricing.go` | 维度结构/键/验证/三态、BeforeSave 统一摘要、upsert 候选枚举与 tier 过滤、缓存键与失效修复 |
| `model/channel_model_pricing_migration.go` | `PrepareChannelPricingDimensions`：加列、回填、UNKNOWN、冲突隔离、索引重建、二次检测 |
| `model/pricing.go` | `ComparePricingDimensions` + 7 态比较状态 |
| `model/main.go` | 迁移挂入启动链（AutoMigrate 之前） |
| `model/billing_price_snapshot.go` | 快照新增 `PricingDimensions` 冻结字段 |
| `model/billing_snapshot_dimension_guard.go`（新增） | `VerifyBillingDimensions` fail-closed 校验 |
| `service/pricing_comparison_engine.go` | `ComparisonIdentity` + `BuildComparisonIdentity`，结果透出身份 |
| `service/upstream_monitor_types.go` | 探针配置/对账结果新增维度字段 |
| `service/upstream_monitor_billing.go` | 对账载入快照后执行维度校验 |
| `controller/pricing_comparison.go` | 比较 API 返回规范化身份 |
| `web/src/features/pricing/types.ts` | 前端 `PricingComparisonIdentity` 类型（复用现有 types 组织） |
| `web/src/features/pricing/lib/backend-comparison.ts` | 缓存键纳入适用范围 + pricing_version |
| 4 个新增 Go 测试文件 + 1 个前端测试文件 | 覆盖施工单 4.14 A/B/C/D/E/F/G 中可离线验证项 |

---

## 3. 新旧身份键对照

| 层 | 旧键 | 新键 |
|---|---|---|
| 数据库唯一索引 | `(channel_id, provider, region, deployment_id, model_name)` | 同 5 列 + `pricing_dimension_key`（SHA-256 of 13 维键） |
| 运行时缓存键 | `channelId\0provider\0region\0deployment\0model` | 同 5 段 + `ChannelPricingDimensionsKey` |
| 前端比较缓存键 | `model\0channel\0group\0version` | `model\0channel\0group\0version\0scope` |
| 显式身份列 | 无 | `service_tier, condition_key, batch_state, long_context_state, pricing_unit, price_dimension` |

**索引设计决策**：施工单 4.5.2 给出的 11 列唯一索引在 MySQL 8.0 utf8mb4 下合计约 3984 字节，超过 3072 字节索引上限。采用施工单 4.5.2 允许的「独立稳定条件键」方案：6 个显式列保留用于审计/查询，SHA-256 摘要列进入唯一索引。当前一行含多个 tier，禁止拆行，以免破坏既有计费表达式。

---

## 4. 数据库迁移统计（SQLite 实跑）

- 历史行回填：从 `normalized_pricing` 仅提取明确存在的 `service_tier` / `unit` / `source_currency`。
- 无证据维度：Batch / LongContext 写 `UNKNOWN`，**不写 FALSE**。
- 历史多行 tier 集合：`price_dimension=MULTI`，不误标为 `input`。
- 冲突处理：重复身份行写 `MIGRATION_QUARANTINE_<id>` 并标 `needs_review`，保留全部价格证据，不按最新时间覆盖。
- 幂等：迁移重复执行结果一致；建索引后二次重复检测通过。
- MySQL 8.0 / PostgreSQL 16：测试代码已就位（`UTER_TEST_MYSQL_DSN` / `UTER_TEST_POSTGRES_DSN`），本次环境未配置 DSN，标记 NOT_EXECUTED。

---

## 5. 通过的验证命令与结果

| 命令 | 结果 |
|---|---|
| `go test ./model/ -run '<第4章全部定向测试>' -count=1` | **ok**，全部通过 |
| `go test ./model/... -count=1`（Phase 1–4 完成时） | **ok** |
| `go build ./model/ ./service/ ./controller/` | **exit 0** |
| `gofmt -l`（我修改的全部 Go 文件） | 无输出 |
| `npx vitest run src/features/pricing` | **55 文件 / 635 用例通过** |
| `bun run typecheck`（Phase 4 完成时） | 通过 |

---

## 6. 未完成事项与阻塞原因

1. **多数据库迁移未执行**：本机 3306/5432 端口关闭，DSN 未配置。测试会 SKIP，不得宣称 MySQL/PG 通过。
2. **全量门禁未通过**：本次工作期间存在并发会话，在同一批文件上推进「价格版本指纹双重 CAS」「售价写入身份必填守卫」「batch pricing decimal」等另一组改动。其中途状态导致：
   - `model` 旧测试调用无身份参数的 `SetChannelInternalPricing`，被新增的 `ErrChannelPricingIdentityRequired` 拒绝；
   - `service/channel_batch_pricing_integration_test.go:1283` 断言失败；
   - 前端 `channel-model-pricing-summary.test.tsx` 因 `summarizePricingByIdentity` 签名变更出现 4 处 TS2554。

   这些失败**不是第 4 章改动的回归**：我新增的全部定向测试、前端 pricing 全量测试与全量 `go build` 均通过。待并发改动稳定后需重跑全量门禁。
3. **定价页浏览器验证截图**：未做。
4. **Relay 端到端计费与账单验证**：未做；只完成冻结快照维度的离线 fail-closed 校验。
5. **最低价选择主路径**：`channelPricePreferred` 尚未接入 `ComparePricingDimensions` 的分组约束，跨条件比较的最终防线仍待接线。

---

## 7. 状态判定

按施工单 4.17「禁止宣布完成的情形」，当前存在多项未完成与全量测试未通过，整体状态保持 **PARTIALLY_VERIFIED**，不得报最终成功。本次改动**未提交**，且本机有并发会话，后续提交必须按显式文件清单暂存，禁止 `git add -A`。
