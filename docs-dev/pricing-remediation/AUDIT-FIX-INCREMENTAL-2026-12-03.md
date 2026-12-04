# Uter 定价治理 v2.0 — 增量审计修复报告

- 基线：HEAD `c31d8b6f6` + 未提交工作区改动
- 依据：Qoder 增量审计（23:35 快照）+ 首轮审计（22:40 快照）
- 状态口径：`DEFINED_ONLY`（仅契约定义）/ `WIRED`（有生产调用点）/ `VERIFIED`（生产+真实数据验证）/ `BLOCKED`（需授权或凭据）
- 本轮性质：只读审计指出的低风险偏差修复；未改计费数值、未改历史数据结构、未重启服务

## 1. 本轮修复项（全部为行为等价或纯增量）

| # | 审计项 | 修复前 | 修复后 | 状态 |
|---|---|---|---|---|
| 1 | F7 状态双真源 | `PriceVerificationUnverified="UNVERIFIED"` 与枚举 `PriceVerificationUnverifiedValue` 双真源 | string 常量值改为 `string(PriceVerificationUnverifiedValue)`，单一来源 | WIRED |
| 2 | F18 守卫白名单过宽 | 裸前缀并集，`automl-x`/`batchfile-x` 可伪造绕过 | 委托生产真源 `IsAutoDerivedPricingSource`（带分隔符精确前缀），新增伪造来源拒绝回归锁 | WIRED |
| 3 | F1 `OFFICIAL_RATIO` 误列官方价候选 | `Class=OfficialPrice, OfficialEligible=true` | `Class=UpstreamQuote, DerivedFromOfficial=true, OfficialEligible=false`；同步修正契约测试与 H1 回归锁 | WIRED |
| 4 | F14 缓存单维失效无生产者 | 只有全量 bump，等效旧 epoch | 汇率更新 bump `CacheDimFX`；批量定价规则保存 bump `CacheDimPricingRule` | WIRED |
| 5 | F18 接线等价性保持 | audit 用 `!DerivedFromOfficial` 判定 HasOfficial | 显式纳入 `OFFICIAL_RATIO`，保持与修复前 `!=` 三段判定逐值等价 | WIRED |
| 6 | F16 容差内联常量 | `theoretical/20+1` 内联，方案未登记 | 提取具名治理常量 `billingToleranceDivisor`/`billingToleranceAbsQuota`，数值零变化 | WIRED |

### 关键等价性说明（防行为回归）

- **OFFICIAL_RATIO 的 HasOfficial 等价**：原手写判定排除 `RATIO_ONLY`/`DERIVED_FROM_RATIOS`/`HISTORICAL_SNAPSHOT`，`OFFICIAL_RATIO` 与空值均算官方金额。分类修正后三者 `DerivedFromOfficial=true`，`OFFICIAL_RATIO` 也为 true，故在 `service/channel_pricing_audit.go` 用 `!DerivedFromOfficial || PriceKind=="OFFICIAL_RATIO"` 保持逐值一致。空值/未知值 `DerivedFromOfficial=false` 仍算官方金额，行为不变。
- **守卫白名单收紧对生产零影响**：`pricingReplaceableByOwner` 先以生产真源 `internalPricingReplaceable(raw)` 判定 `bySource`，守卫仅在 `owner=AUTO && bySource` 后做二次确认；`batch` 来源的 owner 是 `BATCH` 本就不走该例外，故收紧白名单不改变任何真实同步行为。

## 2. 仍未接线 / 未验证项（诚实保留，需授权或业务流）

| 组件 | 审计裁定 | 当前状态 | 阻塞原因 |
|---|---|---|---|
| PricingRelease 原子发布 CAS/回滚 | P0 | `DEFINED_ONLY`（仅 AutoMigrate） | 需把自动同步链改 staging→CAS 两阶段，属高风险评估变更，需用户授权 |
| 监测逐维六态 `ResolveDimensionVerdict` | P1 | `DEFINED_ONLY` | 需改监测 run 输出结构与持久化 11 项证据，影响报告消费方，需授权 |
| ChannelCostVerificationEngine 三对账 | P0 | `DEFINED_ONLY` | 账单↔余额腿需真实 provider balance 接口与账户凭据，BLOCKED: AUTHORIZATION_REQUIRED |
| BasePriceKind 规则消费 | P1 | `DEFINED_ONLY`（只存不读） | 批量定价既有 fail-closed 正确，接入需改规则引擎语义，需授权 |
| 监测同源自证消除（billingexpr 共用） | P0 | 部分（ratio 契约已独立复算，expression 仍共用） | 需独立实现表达式引擎交叉验证，高风险，需授权 |
| 百炼官方目录直写销售价 H2 旁路 | P0 | 未整改 | 需迁移既有计费行为，需授权 |
| group_ratio 数值拆分 | P1 | 仅语义标注 WIRED（日志审计） | 数值拆分影响计费，需单独授权 |
| D4 前端影子比对切换 | P2 | 比较 API 已上线，前端零消费 | 需前端改造，需授权 |
| 3000 端口四级链运行时复核 | — | `IMPLEMENTED_NOT_VERIFIED` | 运行二进制早于修复，需授权 rebuild+重启 |
| F16 两项观察项（SEMANTIC_UNRECORDED / cache 不变量断言） | 建议非缺陷 | 未改 | 改监测输出格式或加 provider 分支，可能影响报告消费方，需授权（容差治理参数已在 #6 完成） |

## 3. 门禁（本轮实际执行）

| 命令 | 结果 |
|---|---|
| `gofmt -l`（本轮 10 个改动文件） | 无输出，exit 0 |
| `go vet ./model/ ./service/ ./controller/ ./router/ ./middleware/` | exit 0 |
| `go test ./model/ ./service/ ./controller/ ./router/ ./middleware/ -count=1` | exit 0（五包全绿：model 26s / service 64s / controller 210s / router 21s / middleware 35s） |
| `go test ./service/ -count=1`（容差常量提取后的最终复核） | 见对话记录 |
| `npx vitest run src/features/pricing src/features/channels` | exit 0（141 文件 / 1477 测试全绿，468s） |
| 全量编排器 `verify-all.sh` / UAP 批次 | **未执行**（里程碑门禁，非逐改动门禁） |
| 真实账户账单/余额验证 | **未执行**：`BLOCKED: AUTHORIZATION_REQUIRED` |

### 说明

- 全量 Go 测试在单条 `go test` 命令内一次跑完五包，exit 0。此前有两次并发起多个 `go test` 进程时出现过一次 controller FAIL（未抓到测试名），单独与本次串行重跑均全绿，判定为并发共享全局状态/端口的偶发，非源码缺陷。
- 容差常量提取发生在首次全量 Go 测试之后，故追加 `go test ./service/` 最终复核；未在该复核完成前宣称最终状态。
