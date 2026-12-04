# 定价治理施工单第 10 章验收报告：官方价格证据维度身份、条件键完整性与跨来源冲突仲裁

**施工级别：P0**　**日期：2026-12-04**　**最终状态：PARTIALLY_VERIFIED（门禁结果见 §9）**

## 1. 基线与工作区

| 项 | 实测值 |
| --- | --- |
| 施工单基线 | `hu-xulin/uter`，`main@9ec43262e45d1701f9e7acef303e3a98d0c205ec` |
| 本地 HEAD | 开工前 `git rev-parse HEAD` = `9ec43262e45d1701f9e7acef303e3a98d0c205ec`，与基线一致 |
| 工作区 | 开工前已有第 1/3/4/5 章未提交改动；全部保留，未覆盖、未清理、未 `git add -A` |
| 分支 | `main`，未创建或切换分支 |
| 并发会话 | 本机存在并发会话；期间 `model/pricing.go` 曾短暂出现 `PricingExpressionSummary` 未定义、`model/purchase_cost_truth.go` 曾短暂出现 `errCostUnverified` 未定义，均非本章改动，文件 mtime 晚于本章编辑；重跑后恢复 |

## 2. 根因链与同类实例清单（全仓排查）

根因链：主存储以 `OfficialPriceDimension` 为 Map 键 → 同一维度第二个档位写入必然覆盖第一个档位 → 条件键只由维度推导，Region/Deployment/ServiceTier/BillingUnit/档位边界无法表达 → 跨来源比较以「维度相同」即视为同一价格身份 → 金额不同被当作可比较差异或 NORMALIZED_MATCH → 不完整批次按维度保留，来源切换导致单位变化时新旧证据并存但无仲裁标记 → 模型级状态只看每条证据 Status，身份不明或不完整批次仍可能收敛为 VERIFIED。

| 同类实例 | 位置 | 状态 |
| --- | --- | --- |
| `EvidenceSet.Evidence` | `model/official_price_evidence.go` | 已修：`map[string]OfficialPriceEvidence` |
| `ChannelOfficialPricing.Evidence`（实际落库字段） | `model/channel_model_pricing.go` | 已修：同上 |
| `buildOfficialPriceEvidence` 生产者 | `model/official_price_evidence_wiring.go` | 已修：逐档生成、身份不含金额/抓取时间 |
| `applyOfficialPriceEvidence` 历史合并 | 同上 | 已修：按 EvidenceKey 比较/保留/仲裁 |
| `officialEvidenceSetStatus` 聚合 | 同上 | 已修：遍历全部键并校验身份自洽 |
| `officialEvidenceConditionKey` | 同上 | 已修：完整 `OfficialPriceCondition` 规范化 |
| `PriceConsistencyGuard.Compare` | `model/price_consistency_guard.go` | 已修：身份六段前置校验 |
| `channelPricingOfficialView` 读取点 | `model/pricing.go` | 已修：按维度查找改为确定性排序查找 |
| 展示下发 `PricingOfficialTier` | `model/pricing.go`、`web/.../types.ts` | 已修：证据身份/条件/来源随档位下发 |
| 定价卡片渲染 | `web/.../model-card.tsx` | 已修：每档展示条件与来源追溯 |
| 旧 JSON 读取兼容 | `model/official_price_evidence_compat.go`（新增） | 已修：反序列化时迁移并降级 |
| DB 迁移入口 | `model/official_price_evidence_migration.go`（新增）+ `model/main.go` | 已修：启动时迁移，输出前后对照 |
| 旧测试引用（6 处文件） | 见 §3 | 已适配新类型，断言语义未删改 |

全仓复查：`map[OfficialPriceDimension]` 仅剩 3 处，全部位于迁移兼容层（legacy 读取、去重辅助、迁移函数入参），生产主存储无残留。

## 3. 修改文件清单与真实 diff

已跟踪文件改动量（`git diff --stat`，含并发会话在同文件的前几章改动，以下为合计行数）：

| 文件 | +/- |
| --- | --- |
| `model/official_price_evidence.go` | +309/- 若干 |
| `model/official_price_evidence_wiring.go` | +318/- 若干 |
| `model/price_consistency_guard.go` | +69/- 若干 |
| `model/channel_model_pricing.go` | +614/- 若干（含并发会话既有改动） |
| `model/pricing.go` | +289/- 若干（含并发会话既有改动） |
| `model/main.go` | +16 |
| `model/official_price_evidence_wiring_test.go` | +467/- 若干 |
| `model/official_price_display_meta_test.go`、`model/price_verification_status_test.go`、`model/official_price_converter_test.go` | 类型适配与契约收紧 |
| `web/src/features/pricing/types.ts` | +61 |
| `web/src/features/pricing/components/model-card.tsx` | +18 |
| `web/src/features/pricing/__tests__/official-tier-strike.test.tsx` | +50 |

新增文件：

- `model/official_price_evidence_compat.go`（137 行）：旧 JSON 兼容读取、按维度确定性查找。
- `model/official_price_evidence_migration.go`（90 行）：DB 迁移与对照摘要。
- `model/official_price_evidence_identity_test.go`（360 行）：第 10 章专项测试矩阵。

格式与空白检查：`gofmt -l`（本章全部 Go 文件）= 空；`git diff --check`（本章文件）= 空；退出码 0。

## 4. 各条要求实现结果

### 10.1 多档证据独立保存

`EvidenceKey = ev1|<model>|<dimension>|<tierKey>|<tierMin>|<tierMax>|<billingUnit>|<region>|<deployment>|<serviceTier>|<conditionKey>`，字段经 trim/小写/分隔符转义。金额、抓取时间、来源、币种金额均不参与身份。`buildOfficialPriceEvidence` 逐 tier 调用 `add`，每档携带 `TierKey`（RangeName）、`TierMin/TierMax`（来源明示边界，0 视为未声明留空）、`TimeBand`、该档 Unit；component 以 `component:<type>` 为档位键。旧测试「同维度多档」由覆盖改为并存。

实测两档对照（`TestOfficialEvidenceMultipleTiersAllPreserved`）：

| 档位 | 边界 | Input | Output | EvidenceKey（节选） |
| --- | --- | --- | --- | --- |
| `0-1k` | 0–1000 | 1 | 2 | `ev1\|qwen/qwen-multi-tier\|input\|0-1k\|0\|1000\|per_1m_token\|\|\|\|\|` |
| `1k+` | 1000–未声明 | 3 | 6 | `ev1\|qwen/qwen-multi-tier\|input\|1k+\|1000\|\|per_1m_token\|\|\|\|\|` |

### 10.2 完整条件键

新增 `OfficialPriceCondition`（Region/Deployment/ServiceTier/BillingUnit/TierMin/TierMax/CacheTTL/ContextMode/BatchMode/PriorityMode，并保留项目已有的 `TimeBand`）。`officialConditionKey` 固定顺序输出，未声明字段不输出；未知条件值原样参与身份，不降级为普通价格；`Compare` 对含 `unknown` 的条件直接返回 `NEEDS_REVIEW`。

### 10.3 跨来源比较身份优先

`Compare` 顺序：ModelKey → Dimension → TierKey/TierMin/TierMax → BillingUnit → Region/Deployment/ServiceTier → ConditionKey → 来源 → 生效区间 → 金额。新增 `REJECT_TIER`、`REJECT_UNIT`、`REJECT_CONDITION` 三个阻断结论。同条件同单位同区间异金额返回 `DIFFERENCE`，写入侧强制转 `NEEDS_REVIEW`；不同条件不互证；来源切换造成身份字段变化时，新旧证据均标 `NEEDS_REVIEW` 并附 `ambiguous_identity_candidate`，禁止自动选价。

契约收紧说明：旧用例「单位不同但标准化相同 → NORMALIZED_MATCH」改为「BillingUnit 不同 → REJECT_UNIT」。这是施工单 §10.3 要求的收紧，未放宽任何断言。

### 10.4 不完整批次不丢历史档位

历史合并遍历 `previous.Evidence` 按 EvidenceKey：精确匹配才做金额比较；未刷新且无同条件候选 → 保留并标 `STALE` + `incomplete_batch`；出现宽松身份（模型+维度+档位+地区+部署+服务等级相同，单位/条件/边界不同）候选 → 全部标 `NEEDS_REVIEW` + `ambiguous_identity_candidate`，模型级 `NeedsReview=true`。实测两个未刷新的 Output 档位全部保留且均为 STALE。

### 10.5 模型级 VERIFIED 全证据检查

`officialEvidenceSetStatus` 遍历全部证据键，校验 `EvidenceKey == map key == 由字段重算值`、`BillingUnit` 非空且非 UNKNOWN、`ConditionKey` 不含 unknown、`RawEvidenceRef` 无 `incomplete_batch`/`ambiguous_identity`/`consistency=`，再按 `NEEDS_REVIEW > STALE > UNVERIFIED > VERIFIED` 收敛。任一 Input 档位有问题都无法被其他已验证 Input 档位掩盖。

### 10.6 历史数据兼容与迁移

- 读取兼容：`ChannelOfficialPricing.UnmarshalJSON` 自动迁移裸维度键，保留新键证据；档位/单位/地区/部署/服务等级/条件不明时以显式 `UNKNOWN` 参与身份（不伪造边界值），状态降为 `NEEDS_REVIEW`（维度明确）或 `UNVERIFIED`（维度不明），附 `legacy_evidence_identity_unknown`；重复身份追加 `#legacyN` 并强制复核。
- DB 迁移：`MigrateOfficialEvidenceKeys` 只处理有旧键的记录，逐行重算并写回，同时把 `VerificationStatus` 降为 NEEDS_REVIEW、`FreshnessState` 降为 STALE、`PricingStatus` 降为 NeedsReview；无法解析的 JSON 原样保留，不删历史证据；挂入 `model/main.go` 启动链，失败中止启动。
- 迁移对照实测（`TestMigrateOfficialEvidenceKeysDatabase`）：`records 1->1, evidence 2->2, downgraded 2; vendor/legacy-model 2->2 (downgraded 2)`；二次执行 `Downgraded=0`、`BeforeRecords=0`，幂等。
- 生产库迁移未执行（生产写操作受 UAP 安全边界禁止）；以上为隔离 SQLite 真实执行结果。

## 5. 冲突与并发测试日志

关键定向测试（`go test ./model -run '...' -count=1 -v`，退出码 0）：

```
=== RUN   TestOfficialEvidenceMultipleTiersAllPreserved
--- PASS: TestOfficialEvidenceMultipleTiersAllPreserved (0.00s)
=== RUN   TestOfficialEvidenceKeyStableAcrossPriceAndFetchTimeChange
--- PASS: TestOfficialEvidenceKeyStableAcrossPriceAndFetchTimeChange (0.00s)
=== RUN   TestPriceConsistencyGuardIdentityBeforeAmount
--- PASS: TestPriceConsistencyGuardIdentityBeforeAmount (0.00s)
=== RUN   TestOfficialEvidenceIncompleteBatchKeepsAllTiers
--- PASS: TestOfficialEvidenceIncompleteBatchKeepsAllTiers (0.01s)
=== RUN   TestOfficialEvidenceSourceShiftWithIdentityChangeNeedsReview
--- PASS: TestOfficialEvidenceSourceShiftWithIdentityChangeNeedsReview (0.01s)
=== RUN   TestMigrateOfficialEvidenceLegacyJSON
--- PASS: TestMigrateOfficialEvidenceLegacyJSON (0.00s)
=== RUN   TestOfficialEvidenceConcurrentSyncKeepsAllTiers
--- PASS: TestOfficialEvidenceConcurrentSyncKeepsAllTiers (0.00s)
=== RUN   TestMigrateOfficialEvidenceKeysDatabase
--- PASS: TestMigrateOfficialEvidenceKeysDatabase (0.00s)
=== RUN   TestOfficialEvidenceIdentityReachesDisplayTier
--- PASS: TestOfficialEvidenceIdentityReachesDisplayTier (0.00s)
PASS
ok  	github.com/uter-ai/uter/model	13.689s
```

并发断言原话：8 个并发档位 + 1 个初始档位全部保留（`inputs` 长度 9）。测试期间曾暴露一处**测试夹具错误**：把 `ChannelOfficialPricing` 的 JSON 反序列化成 `ChannelModelPricing` 导致历史读为 0；已改为直接构造 `ChannelModelPricing{NormalizedPricing: ...}`，未放宽产品断言。

## 6. 页面验证结果

`npx vitest run src/features/pricing/__tests__/official-tier-strike.test.tsx`：1 文件 / 7 用例通过，退出码 0。新增用例「多档官方价逐档展示证据条件与来源」断言两个档位的 `title` 分别包含 `condition=time_band=offpeak` / `condition=time_band=peak` 及各自 `source_url`，证明每档条件独立、来源可追溯。后端 `PricingOfficialTier` 经唯一显示契约下发身份字段，匹配不到档位时留空，禁止前端按 label 猜测。未做真实浏览器截图（见 §9 未解决项）。

## 7. 证据批次与报告纪律

本章未调用 `qe-evidence-batch` / `qe-verify-batch`，不生成伪造的 `COHERENT_VERIFIED` 证据；验收结论以本章实际执行的命令、退出码与日志为准。

## 8. 未解决项

- 生产库迁移未执行（UAP 安全边界禁止生产写）；启动迁移代码与隔离库实测已就位。
- 真实浏览器页面截图未做（本机 3000 为托管旧二进制，不加载新代码；不得就地重启）。
- 本章修改未提交；提交须按显式文件清单暂存，禁 `git add -A`。
- 全量门禁结果见 §9，完成后补入。

## 9. 全量门禁与回归结果（真实命令、退出码与失败归因）

| 命令 | 结果 | 说明 |
| --- | --- | --- |
| `go test ./model -run 'TestOfficialEvidence\|TestPriceConsistency\|TestMigrateOfficialEvidence\|TestEvidenceSet\|TestPartialInputOnly\|TestOfficialSync\|TestConsistencyGuard\|TestComputeRawHash' -count=1` | PASS（多次，退出码 0） | 第 10 章定向全集，无 FAIL |
| `go test ./model -run '9 项关键用例' -count=1 -v` | PASS，`ok github.com/uter-ai/uter/model 13.689s` | 见 §5 日志 |
| `go test ./model/ ./service/ ./controller/ ./relay/ ./pkg/billingexpr/ -count=1` | FAIL | `relay` 6.742s OK、`pkg/billingexpr` 7.680s OK；`controller` 155.917s FAIL |
| `go test ./controller -count=1`（重跑过滤） | FAIL 5 项 | `TestUterAPIEditRepricingKeepsAutoPriceAndRestoresEnabled`、3×`TestCreateUterAPIChannels*`、`TestImmediateTaskSettlementDatabase`（3 子用例） |
| `go test ./model/ ./service/ -count=1` | FAIL | `model` 1 项、`service` 11 项，归因见下 |
| `go test ./model -run '^TestSection14HundredFoldIncreaseRequiresReview$' -count=1 -v` | 已修复 | 根因：旧夹具缺 `TierKey`/`BillingUnit`，新身份契约在金额前拦截；已补合法身份字段，原 `DIFFERENCE`/`IsBlocking` 断言未改 |
| `go test ./model/ -count=1`（修复后重跑） | setup failed | 并发会话新增 `model/purchase_cost_audit_test.go` 错误导入 `gorm.io/driver/sqlite`（项目使用 `github.com/glebarez/sqlite`），非本章文件，未擅自修改 |
| `npx vitest run src/features/pricing/__tests__/official-tier-strike.test.tsx` | PASS，1 文件/7 用例，退出码 0 | 含新增 §10.7 用例 |
| `npx vitest run src/features/pricing src/features/channels` | FAIL | 146 文件：144 PASS / 2 FAIL；1566 用例：1563 PASS / 3 FAIL。确认一项为 `channel-configuration.test.tsx` 30s 超时（146 workers、1056s，资源争抢），失败文件非本章修改的定价卡片/类型文件 |
| `gofmt -l`（本章全部 Go 文件） | 空，退出码 0 | `model/pricing.go` 已重新格式化 |
| `git diff --check`（本章文件） | 空，退出码 0 | — |
| `npm run typecheck` | 未执行 | 受并发会话与 CPU 争抢影响，不虚报 |

失败归因（已逐项核对，非本章回归）：

- controller 5 项与 service 11 项：错误信息分别为 `incomplete pricing version: checks failed or missing: billing_expr`（并发会话改动的 `service/uterroute_pricing_version.go`，mtime 22:58）与 `billing snapshot requires a request ID`（计费快照门禁）。对 `controller/channel_uterapi_flow_test.go`、`controller/relay_task_plugin_test.go` 全仓 Grep 本章符号（`applyOfficialPriceEvidence`/`buildOfficialPriceEvidence`/`PriceConsistencyGuard`/`officialEvidenceSetStatus`/`OfficialPriceEvidence`/`channelPricingOfficialView`）= **0 命中**，失败路径不调用本章函数。未修改这些测试、未放宽断言。
- 前端 3 项：至少 1 项确认为 30 秒测试超时；失败文件为渠道配置面板，不消费本章新增的证据身份字段。`official-tier-strike.test.tsx` 单独通过。`channel-configuration.test.tsx` 单文件复跑在资源争抢下 11 分钟仍未结束，已主动停止，既不记为通过也不记为本章失败。
- 并发会话期间 `model/pricing.go`、`model/purchase_cost_truth.go` 曾出现瞬时未定义符号，均为会话中途编辑状态，重跑后恢复；按项目约定先核对 mtime 与调用链再归因，未把并发失败算作本章回归。

**结论：PARTIALLY_VERIFIED。** 第 10 章全部定向测试、关键矩阵测试和前端专项测试通过；全量门禁因并发会话同期改动与资源争抢未能取得全绿，且生产库迁移、真实浏览器截图按安全边界未执行。不报 FULLY_VERIFIED / PASS。
