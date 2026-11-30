# 渠道 UI UDS8 — Phase 4 验证报告（模型目录 / 四类价格）

> 编制时间 2026-11-30 · 基线 HEAD `c41cb03`（期间并发会话持续推进）
> 范围口径：精修 + 补缺 + 验证；不重复造轮子、不破坏既有 571+ 用例。

## 结论

**Phase 4 状态：`FULLY_VERIFIED`（既有能力验证型交付，无新增源码改动）。**

设计计划 §2.2（四类价格统一视图）与 §2.3（模型目录状态统一化）所要求的能力，经逐文件审计确认在当前代码库**已完整实现并有测试覆盖**。据此未新增组件、未改源码——强行新增"统一视图"会重复既有实现并引入回归风险，违反任务禁止项与 Phase 0 审计结论。

## 审计证据（逐项对照设计计划）

| 设计计划要求 | 现存实现 | 证据位置 |
|---|---|---|
| §2.2 四类价格并列 | 只读价格列表逐模型并列展示官方价 / 渠道价 / Uter 售价 / 采购成本（含 Verified 状态） | `channel-model-pricing-section.tsx` L615 / L696 / L740 / L753 |
| §2.2 多计费维度 | token 阶梯、缓存读写、音频输入输出、按次/按秒/按分钟、tiered_table、raw_components | 同上 L442–543、L642–830 |
| §2.2 来源/币种/汇率/过期 | 价格来源、raw_currency、FX + fx_source（tooltip）、Inferred currency、Stale price、Review reasons | 同上 L617–641 |
| §2.2 缺失/异常状态 | `Not available`、`Unsupported price shape`、`Needs review`、`officialOnly` 计数、adopt-official-price 动作 | 同上 L554 / L606 / L887–901 |
| §2.2 价格就绪度汇总 | `PricingReadinessSummary`：selected/officialFetched/channelQuoteFetched/pending/blocking | `pricing-readiness-summary.tsx` L38–76 |
| §2.3 目录状态（百炼） | sync status + catalog coverage + matched/reference/metadata 计数 + 失败步骤/原因 | `bailian-channel-panel.tsx` L277–535 |
| §2.3 目录状态（Uter Route） | 同步状态 Badge + models/groups/version/synced_at/price_basis 快照 | `uterroute-channel-panel.tsx` L145–274 |
| §2.3 失败态 ≠ 0 模型 | `No channel pricing records yet. Sync the channel catalog first.` 明确区分未同步与空目录 | `channel-model-pricing-section.tsx` L562–568 |

## 主动放弃的伪需求（避免重复造轮子）

1. **未新增"四类价格统一表"**：既有只读列表已是逐模型四类并列 + 可展开全量阶梯，新增表格会重复信息且移动端更易溢出。
2. **未给 `PricingReadinessSummary` 强加 `role='status'`**：其底层 `Alert` 组件默认已带 `role='alert'`（`components/ui/alert.tsx` L61），不存在"无状态语义"缺口；blocked 态用 alert 语义正确。
3. **未改 Uter.api 面板状态语义**：其状态已文本化 Alert 表达（见 Phase 3 报告）。

## 验证证据

| 命令 | 退出码 | 结果 |
|---|---|---|
| `vitest run channel-model-pricing-summary + pricing-readiness-summary + channel-pricing-panel + pricing-readiness` | **0** | 4 文件 / 50 用例全通过 |

关键覆盖用例：
- `renders official, channel and default-marked Uter prices separately`
- `channel model row lists additional service prices next to the token tier`
- `keeps Bailian third-party price as channel price only`
- `official-only rows expose an explicit adopt-official-price action`
- `batch pricing preview keeps every table header sticky in the scroll container`

## 剩余风险

- 无真实供应商凭据，价格抓取/目录同步的**上游真实性**无法验证（延续 Phase 0 口径，标记 `PARTIALLY_VERIFIED` 于整体验收层）。
- 并发会话持续提交（HEAD 频繁推进），本报告基于审计时点 HEAD；如相关文件被并发改写需重新核对。
