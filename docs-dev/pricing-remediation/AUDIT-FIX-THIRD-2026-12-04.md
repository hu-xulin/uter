# Uter 定价治理 v2.0 — 第三次独立审计修复报告

- 基线：HEAD `c31d8b6f6` + 未提交工作区改动
- 依据：第三次独立审计报告（2026-12-03 23:57 快照，完全独立重取证）
- 状态口径：`DEFINED_ONLY` / `WIRED` / `VERIFIED` / `BLOCKED`（需授权/凭据/业务流）
- 本轮原则：P0-1 让守卫具备真实独立否决权；P1 口径统一；P2 真源收敛；高风险架构改动不擅动

## 1. 本轮修复项

| # | 审计项 | 修复内容 | 状态 |
|---|---|---|---|
| 1 | **P0-1 写入主权守卫 NOP** | 新增 `model.GuardPriceWriteBySource(field, source, owner)`：独立于 owner/bySource 的否决维度，厂商官方标价源（`uter-official-reference`/`official_api`/`vendor-official` 等精确集）写 `purchase_pricing`/`internal_pricing` 一律 fail-closed。接入 4 个真实写入函数：`SetChannelPurchaseCostFor`、`SetChannelInternalPricingFor`、`SetChannelInternalPricingWithAudit`、`SetChannelInternalPricingIfVersionFor`（legacy 变体委托后者）。 | WIRED + 有效否决 |
| 2 | P0-1 回归锁 | `TestGuardPriceWriteBySourceMatrix`（来源×字段×owner 矩阵，精确断言拒绝/放行）、`TestIsOfficialListingSource`（精确匹配防前缀误伤）、`TestWriteFunctionsEnforceSourceSovereignty`（端到端：拒绝后库内价格不变 + 合法来源零回归）。 | VERIFIED |
| 3 | **O8/H8 parity 口径矛盾** | 展示层已把派生价降级 NEEDS_REVIEW，parity 报告此前仍把 `OFFICIAL_RATIO` 当官方金额。修为 `HasOfficial` 排除全部 `DerivedFromOfficial`（含 OFFICIAL_RATIO），`HasOfficialEstimate` 显式纳入 `OFFICIAL_RATIO`；`HISTORICAL_SNAPSHOT` 维持原行为不扩大语义。补 parity 断言。 | WIRED |
| 4 | **P2-4 状态双真源** | 删除 `PriceVerificationUnverified` 字符串常量，生产点 `service/uterapi_catalog.go` 改用 `string(model.PriceVerificationUnverifiedValue)`，测试同步；枚举成为唯一真源。 | WIRED |
| 5 | **O9 回滚遇人工修改保护** | 补 `TestRollbackRejectsStaleVersionAfterNewWrite`：回滚产生新版本后若再有新写入（模拟人工改价），陈旧 version 回滚必须 CAS 失败且新版本保持 ACTIVE。 | VERIFIED |

### 关键行为等价/安全性说明

- **守卫否决的独立性**：此前 `pricingReplaceableByOwner` 里守卫 Source 与 `bySource` 同源恒等、从不拒绝（审计 P0-1 属实）。新守卫只依赖 `field + source`，与调用方自报 owner 无关；官方标价源精确集用完整值匹配（非前缀），不会误伤 `generic-`/`bailian-`/`contract` 等现网合法来源。全量测试确认零行为回归。
- **未擅改 H2 百炼旁路**：`bailian_provider.go:668,830` 直写销售价用的是 `bailian-...` 自动来源，属现网合法行为。新守卫对该来源放行（不破坏计费），但把"官方标价源直写销售价"这条真正的跨类路径堵死。彻底改经规则引擎仍需授权。

## 2. 本轮未处理（诚实保留，需授权/业务流）

| 审计项 | 状态 | 阻塞原因 |
|---|---|---|
| P0-2 两阶段原子发布（pricing_release staging→CAS→activate） | `DEFINED_ONLY` | 需把自动同步链改两阶段、批次失败隔离，高风险计费变更，需用户授权 |
| P0-3 监测同源自证（expression 渠道共用 billingexpr） | 部分 | 倍率渠道已独立复算；表达式渠道需独立实现表达式引擎，高风险，需授权 |
| P1-1 维度级证据落库 + 取消权威源比对豁免 | `DEFINED_ONLY` | 需新表/迁移 + 改 crosscheck 豁免逻辑，需授权 |
| O5 百炼 H2 旁路改经规则引擎 | 未整改 | 迁移现有计费行为，需授权 |
| O6 比较 API dimension/at + Decimal + 前端影子比对 | 部分 | 需改 API 契约与前端，需授权 |
| O7a/b/c 六态接入 / BasePriceKind 消费 / 字段语义接入 | `DEFINED_ONLY` | 需改监测输出、规则引擎、解析器，需授权 |
| P2-4 任务态补 BLOCKED/PARTIALLY_COMPLETED | 未改 | `model/task.go` 是异步视频/图片任务状态，与定价验证状态机不同领域；复用会混淆语义，需方案层澄清 |
| O9 其余 6 项测试（官方价 0 发布、汇率方向、充值折扣重复、DST、夹具冒充账单、错误注入 MISMATCH） | 未改 | 需生产代码注入点（时钟/发布门禁/错误注入）或涉及发布/监测链，超出纯测试补充范围，需授权 |
| O8b 定价页 Logo 首字母占位 | 未改 | 前端资源与 UX 变更，需授权 |
| O11 档位元数据 / NOT_APPLICABLE | 未改 | 需改 billingexpr 解析契约，需授权 |
| O13 Decimal 彻底化 | 部分 | 基准价结构/展示除法改 Decimal，影响面广，需授权 |
| 3000 端口四级链运行时复核 | `IMPLEMENTED_NOT_VERIFIED` | 运行二进制早于修复，需授权 rebuild+重启 |
| 真实账户账单/余额验证 | `BLOCKED` | `AUTHORIZATION_REQUIRED` |

## 3. 门禁（本轮实际执行）

| 命令 | 结果 |
|---|---|
| `gofmt -l`（本轮 10 个改动文件） | 无输出，exit 0 |
| `go vet ./model/ ./service/ ./controller/ ./router/ ./middleware/` | exit 0 |
| `go test ./model/ ./service/ ./controller/ ./router/ ./middleware/ -count=1` | exit 0（五包全绿：model 23s / service 48s / controller 161s / router 8s / middleware 18s） |
| `npx vitest run src/features/pricing src/features/channels` | exit 0（141 文件 / 1477 测试全绿，361s） |
| 全量编排器 `verify-all.sh` / UAP 批次 | **未执行**（里程碑门禁，非逐改动门禁） |
| 真实账户账单/余额验证 | **未执行**：`BLOCKED: AUTHORIZATION_REQUIRED` |

### 说明

- P0-1 守卫接入改到了 4 个真实写入函数，Go 五包全量 + vitest 全绿，确认零行为回归。
- 全量 Go 测试在单条 `go test` 命令内一次跑完五包，exit 0；未并行起多个 go test 进程，避免此前偶发的并发资源竞争。
