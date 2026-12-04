# Uter 定价治理 v2.0 — 第二轮审计（全新取证）处置裁定

- 审计依据：`docs-dev/pricing-remediation/AUDIT-PRICING-GOVERNANCE-V2-R2-2026-12-04.md`（2026-12-04 00:03 快照）
- 处置时点：2026-12-04 00:32，代码最后改动 00:21:47，门禁在 00:23 之后运行（N4 时效性已核对）
- 判定：接受审计 `PARTIALLY_VERIFIED` 裁定；本轮审计确认的前序修复保持不变

## 1. 审计确认的前序修复（无需重复处置）

- §3.1–3.6：守卫植入覆盖判定、`ClassifyPriceKind` 接入审计/展示、四状态展示消费、缓存多维失效读侧、倍率 scope 日志标注、真实调用与根因修复——审计均给出 L2/L3 正面判定。本轮第三次审计修复（P0-1 独立否决权、O8 parity 口径、P2-4 真源收敛）在其后，已由 `AUDIT-FIX-THIRD-2026-12-04.md` 记录并经全量门禁验证。
- §2 F9/F14：守卫白名单收紧、真实账户验证状态变化——已处置。

## 2. 本轮新发现逐项裁定

| 编号 | 级别 | 审计发现 | 裁定 | 依据 |
|---|---|---|---|---|
| N1 | P1 | 百炼 help-center 价对第三方模型（glm 等）经 `channelOfficialReferenceAvailable` 晋升官方价，与方案 §5.3 冲突 | **需业务裁决，未改代码** | 是否认定百炼帮助中心为第三方模型的授权官方参考价源，属业务证据标准问题。项目既有约定明确"官方缓存读/写维度缺失维持现状、等运营在定价配置维护缓存倍率"，说明该补位路径可能是有意的现状。不擅自收紧，避免把官方价列改回 `-`。请业务确认后决定：收紧为阿里自有模型，或在方案中登记百炼 help-center 为授权源。 |
| N2 | P1 | model_fallback 横跨 relay 重试与计费重定价，无 Phase 文档、无监测证据 | **需授权，未改代码** | 该功能是 18:39–19:05 的既有改动，本次审计首次纳入。补文档可零风险完成，但"过监测独立验证 + 对账证据"需要真实调用与监测配置变更，属授权范围。 |
| N3 | P1 | 影子比对停滞（比较 API 缺 dimension/at、float64、角标不等价、前端零引用） | **需授权，未改代码** | 改 API 契约 + 前端影子开关 + 后端角标复刻 `getTaskFirstTierRatio`，属 §8 完整实施，改变前后端比对行为。 |
| N4 | P2 | 门禁时效性（编辑竞态导致首跑 service FAIL、复跑全绿）；VERSION 升至 1.9.58 | **已核对** | 本轮代码最后改动 00:21:47；Go 全量门禁 00:23 起、vitest 00:23:48 起，均在改动之后，当前快照门禁有效。提交前须按 AGENTS §9 重新锁定复跑。 |
| N5 | P2 | 工件卫生（evidence/reports/.uap state/本地 db） | **未执行提交，已登记** | 本轮全程未 `git add`/`git commit`；提交时须逐项甄别并显式路径暂存。 |
| N6 | P2 | 守卫"同义复核"问题 | **部分已修复** | 第三次审计已新增 `GuardPriceWriteBySource` 独立否决维度并接入 4 个真实写入函数；`pricingReplaceableByOwner` 内的同义复核仍在，但已不是唯一守卫点。 |
| N7 | INFO | `ratio_scope_isolation` 常量级重算无运行时信息量 | **已知，待数值拆分后移除** | 审计建议为过渡措施；数值拆分需授权。 |

## 3. 审计 §6 优化措施裁定

| 措施 | 裁定 | 原因 |
|---|---|---|
| P0-1 原子发布流水线 | **需授权** | 改自动同步链为 staging→CAS→activate + 批次失败隔离，直接改变价格发布行为（高风险计费变更） |
| P0-2 守卫覆盖面（Upsert tier 本体、SetChannelPurchase、百炼旁路） | **需授权** | 百炼旁路整改改现有计费行为；tier 本体与采购成本写路径接守卫会改变哪些价格能落库 |
| P0-3 成本对账腿（bill_vs_balance） | **BLOCKED: AUTHORIZATION_REQUIRED** | 需真实上游账户余额接口与凭据 |
| P1-4 四状态生产者（抓取成功写 VERIFIED / 失败写 STALE） | **需方案澄清后授权** | 把"抓取成功"写为 VERIFIED 与 §9.1"不能把任务成功等同 VERIFIED"冲突；STALE 生产者需定义 LAST_KNOWN_GOOD 保留策略 |
| P1-5 维度级证据落库（挂在 Tiers[].Evidence） | **需授权** | 改 parsers 采集与 crosscheck 豁免逻辑，改变价格发布判定 |
| **P1-6 BasePriceKind 消费** | **已接线（零行为变化）** | 核实 `base_price_kind` 全仓仅两个 Go 文件定义、前端零引用、无任何写入路径，字段恒为空。因此在 `BatchPricingOptions` 新增字段并由 `manualBatchPricingOptions` 传递，在 `resolveBatchBasePrice` 前调用 `validateDeclaredBasePriceKind`（内部走 `ResolveSalePriceBaseKind` + `LegacyBasisToBaseKind` + `ValidateBaseDeclaration`）。空声明时三种 basis 全部放行（行为等价）；显式声明与 basis 冲突或采购成本未验证时 fail-closed。测试 `TestValidateDeclaredBasePriceKindWiring` 锁定矩阵。 |
| P1-7 监测六态接入 | **需授权** | 改监测报告结构与前端渲染 |
| P1-8 比较 API + 影子比对 | **需授权** | 同 N3 |
| P1-9 裁决 N1 | **需业务裁决** | 同 N1 |
| P2-10 文档同步（model_fallback / VERSION 清单） | **需授权** | 补文档可零风险，但 VERSION 发布内容清单需与发布流程对齐 |
| P2-11 提交卫生 | **提交时执行** | 未提交，无当前动作 |
| P2-12 fx 单维失效端到端测试 | **需授权** | 构造"仅汇率变化"场景需触达自动汇率同步链与计费链版本一致性，测试本身零风险但依赖环境 |
| P2-13 转换器 / §14 剩余矩阵 | **需授权** | 需生产路径用例 |
| P2-14 运行时复核 | **需授权 rebuild+重启** | 3000 端口二进制早于修复 |

## 4. 门禁（BasePriceKind 接线后最终锁定）

| 命令 | 结果 |
|---|---|
| `gofmt -l service/channel_batch_pricing.go service/pricing_comparison_engine_test.go` | 无输出 |
| `go vet ./model/ ./service/ ./controller/ ./router/ ./middleware/` | exit 0 |
| `go test ./model/ ./service/ ./controller/ ./router/ ./middleware/ -count=1` | exit 0（五包全绿：model 14s / service 44s / controller 98s / router 4s / middleware 2s） |
| `npx vitest run src/features/pricing src/features/channels`（00:23，前端未再改动） | exit 0（141 文件 / 1477 测试） |

## 5. 结论

本轮审计确认前序修复有效，新发现 7 项：N4/N6 已核对或部分修复，P1-6 BasePriceKind 已零行为风险接线，其余均需业务裁决或改计费/发布行为的授权。按用户红线"改代码不能影响已有功能和数据；有影响必须先取得用户授权"，未擅动任何高风险路径。

**最终状态维持 `PARTIALLY_VERIFIED` / 整体 `PARTIALLY_BUILT`；真实发票对账与运行时复核维持 `BLOCKED: AUTHORIZATION_REQUIRED`。**
