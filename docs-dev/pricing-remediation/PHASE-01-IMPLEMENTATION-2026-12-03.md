# Phase 1 — 价格类型与写入主权实施报告（v2.0 定稿）

- 执行日期：2026-12-03
- 实施基线：`PHASE-00-GOVERNANCE-BASELINE-2026-12-03.md`（用户已确认）
- 分支：`main`（未创建/切换分支）
- 状态：**PARTIALLY_VERIFIED**（代码实施完成、定向与全量门禁通过；真实账户/账单验证属 Phase 3/6，另行执行）
- 实施原则：**新增契约层 + 兼容现有数据**——不替换历史 `PriceKind` 字符串、不改现有计费数值、不切断合法销售价派生路径。

---

## 1. 交付清单（逐项编号 / 状态 / 文件）

| 编号 | 交付项 | 状态 | 文件 |
|---|---|---|---|
| 1.1 | 四类价格分类契约（OFFICIAL_PRICE / UPSTREAM_QUOTE / PURCHASE_COST / UTER_SALE_PRICE + UNCLASSIFIED） | 已实现 | `model/pricing_kind_contract.go`（新增 7516B） |
| 1.2 | 价格分类矩阵测试（五维：来源×形态×层级×方向×fail-closed） | 已实现 | `model/pricing_kind_contract_test.go`（新增 8954B） |
| 1.3 | 写入主权守卫 `PriceWriteGuard` + 跨类检测 | 已实现 | `model/pricing_kind_contract.go` |
| 1.4 | 静态守卫：监测模块不得写价格表、PriceKind 保持 string 兼容 | 已实现 | `service/pricing_write_sovereignty_guard_test.go`（新增 5396B） |
| 1.5 | 倍率语义拆分（D2：upstream_group / user_group / account_discount / utter_sale 四 scope） | 已实现 | `model/pricing_ratio_scope.go`（新增 4430B） |
| 1.6 | 倍率语义矩阵测试 + 跨层混用禁止 | 已实现 | `model/pricing_ratio_scope_test.go`（新增 3987B） |
| 1.7 | 别名派生价标记（DERIVED_FROM_OFFICIAL + UNVERIFIED） | 已实现 | `model/channel_model_pricing.go`（+16 行）、`service/uterapi_catalog.go`（+6 行） |
| 1.8 | 别名派生对照测试（派生带标记 / 原生不带标记） | 已实现 | `service/gpt_luna_official_price_governance_test.go`（+9 行） |

---

## 2. 关键设计决策与根因说明

### 2.1 为什么是"新增分类层"而不是"替换 PriceKind"
- **根因**：现网 `PriceKind` 是自由字符串，实际取值有 10 种（`OFFICIAL_LIST`/`CHANNEL_QUOTE`/`OFFICIAL_ABSOLUTE`/`RATIO_ONLY`/`BILLING_EXPRESSION`/`DERIVED_FROM_RATIOS`/`HISTORICAL_SNAPSHOT`/`CHANNEL_RATIO`/`OFFICIAL_RATIO`/`UNKNOWN`），散落在 `model/channel_model_pricing.go`、`service/generic_upstream_pricing.go`、`service/upstream_uterroute.go`、`service/bailian_provider.go`。
- **为什么不能直接替换**：直接把这些值改成四类枚举会破坏已落库的价格记录、让二次验证指纹（`pricingWriteFingerprintOf` 比对 `PriceKind` 原值）失效、并改变展示。这违反"改代码不能影响已有功能和数据"的硬约束。
- **做法**：`ClassifyPriceKind(raw)` 把历史取值归类到四类，未知值 fail-closed 到 `UNCLASSIFIED`。测试 `TestPriceContractIsAdditive` 锁定 `PriceKind` 字段保持 `string` 类型、历史原值可读。

### 2.2 写入主权守卫的兼容边界
- `PriceWriteGuard.DetectCrossClassWrite` 拒绝跨类写入（官方价写采购成本、监测写销售价等），但保留**唯一兼容例外**：`owner=AUTO` + 自动来源（`newapi`/`bailian`/`uterroute`/`batch` 等）允许官方价同步派生销售价。
- **为什么保留例外**：这是 `UpsertChannelOfficialPricingInTx`（`model/channel_model_pricing.go:1424-1428`）的既有合法行为，粗暴切断会破坏既有计费。例外来源白名单由 `TestPriceWriteGuardSourceScope` 锁定，防止被无意扩大。

### 2.3 倍率语义拆分（D2）为什么不改数值
- **根因**：现网单一 `group_ratio` 被上游账户折扣（`service/uterapi_catalog.go:577`）与用户展示（`relay/helper/price.go:89`）复用。
- **为什么不在 Phase 1 拆字段**：拆 `group_ratio` 为 `upstream_group_ratio`/`user_group_ratio` 会改变计费数值，属高风险改动，需单独授权。本阶段先落地**语义标注层**（`ResolveRatioScope`/`RatioScopesCompatible`），明确四层 scope 与"不可重复应用"，用测试锁定跨层混用被拒。数值层面的真正拆字段留待后续授权。

### 2.4 别名派生价标记为什么只打标记不改数值
- **根因缺口**：`service/uterapi_catalog.go:611-619` 用官方参考价 × 倍率生成别名渠道价，但没有 `DERIVED_FROM_OFFICIAL`/`UNVERIFIED` 标记（Phase 0 报告 §5.2 缺口）。
- **做法**：新增 `Derivation`/`VerificationStatus` 两个 `omitempty` 字段（向后兼容历史 JSON），只打标记，不改价格数值、不触碰 `NeedsReview`（避免清空销售价破坏计费）。测试用"派生带标记/原生不带标记"对照锁定。

---

## 3. 门禁执行结果（命令 / 退出码 / 结果）

| 命令 | 退出码 | 结果 |
|---|---|---|
| `gofmt -l`（本次 8 个改动文件） | 0 | 无输出，全部已格式化 |
| `go vet ./model/ ./service/ ./controller/` | 0 | 通过 |
| `go test ./model/ ./service/ ./controller/ -count=1` | 0 | model 14.130s / service 50.880s / controller 134.125s 全绿 |
| `npx vitest run src/features/pricing src/features/channels`（web） | 0 | 141 文件 / 1477 测试全绿，266.02s |
| 定向测试（分类/守卫/倍率/别名标记） | 0 | 全部通过（见各节） |

- 测试命令真源：用户确认 `vitest run`（`web/package.json:26`）为唯一前端测试真源；本轮未使用 `bun test`。
- 未跑：全量编排器（`uap build` / `uap test --all`），按项目约定属里程碑门禁，非逐改动门禁。

---

## 4. 未解决项与诚实状态

1. **PARTIALLY_VERIFIED，不是 FULLY_VERIFIED**：本轮完成 Phase 1 代码与门禁，但真实账户/账单验证（Phase 3/6）尚未执行。
2. **`group_ratio` 数值未拆分**：仅落地语义标注层，真正的字段拆分（影响计费）待单独授权。
3. **跨层写入静态守卫覆盖有限**：当前静态守卫锁定"监测模块不写价格表"与"PriceKind 保持 string"，未覆盖所有 `Upsert*/Set*` 调用点（它们多属合法路径）。这是有意取舍，避免误伤。
4. **工作区并发改动**：`controller/channel_model_pricing.go` 等文件的既有未提交改动非本次所为，未触碰。本轮未 `git add`、未提交。

---

## 5. 下一步

用户已授权 Phase 3/6 真实账户监测测试：从 Claude-Basic 渠道选择最便宜的大模型，调用管理-监测功能测试。该测试涉及真实调用与账单对账，需在 Phase 1 确认后单独执行并记录证据。
