# 渠道创建/编辑 UI — UDS 8.0.0 设计计划（Phase 1）

> 设计编号 `CHANNEL-UI-UDS8-DESIGN-PLAN` · 编制时间 2026-11-30
> 基线 HEAD `4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` · 设计权威 UDS 8.0.0（`ACCEPTANCE_READY`, `accepted=false`）
> 依据文档：`CHANNEL-UI-UDS8-AUDIT.md`（Phase 0 审计报告）
> **范围口径（用户确认）：精修 + 补缺 + 验证，不重排六步、不重写 7658 行主组件、不破坏 571 个既有用例。**
> **并发口径（用户确认）：以当前 HEAD 为真源，提交前复核并发改写。**

---

## 0. 设计原则

1. **不重造轮子**：任务要求的六步向导、供应商分类、三渠道专用面板、四类价格字段、密钥脱敏、草稿幂等均已实现。设计只补"展示层缺口 + 变更影响 + 验证证据"，不改后端契约、不改价格计算、不删业务字段。
2. **只引用 UDS 8.0.0 既有 Token 与组件**：颜色走 `--ds-*` bridge 与语义 Token（`text-fg-secondary`、`*-soft`、`*-hover`），间距/圆角走 `--ds-space-*`/`--ds-radius-*`；禁止业务组件写 HEX、裸 px、自创渐变（审计 §7）。
3. **组件先检索后新增**：所有补缺优先复用 `ui/alert`、`ui/badge`、`ui/collapsible`、`ChannelConfigurationStatusIndicator`、`PricingReadinessSummary` 等既有封装；确需新增时先查 `COMPONENT-REGISTRY.json` 并按 UDS 流程登记。
4. **数据来源唯一**：不复制后端价格公式。四类价格状态与就绪度继续由 `lib/pricing-readiness.ts`、`lib/official-price-display.ts`、`lib/channel-price-display.ts` 推导，UI 只做呈现。
5. **状态可验证**：每个改动配套回归测试；创建/编辑共用框架不被破坏。

---

## 1. 信息架构决策（保持现状 + 明确映射）

六步结构**保持不变**（审计 §4.1），因其状态由真实校验驱动、与 571 用例耦合，重排会引入高回归风险。任务期望的阶段与现状的映射在本次以"标签语义注释 + 帮助文案"对齐，不拆步：

| 任务阶段 | 现状步骤 | 本次处理 |
|---|---|---|
| ① 连接配置 | 01 Connect channel | 保持；补齐字段分组语义与必填标识（§2.1） |
| ② 模型目录 + ③ 模型选择 | 02 Fetch models | 保持；目录状态计数增强（§2.3） |
| ④ 价格配置 | 03 Fetch prices + 04 Configure prices | 保持；四类价格统一视图（§2.2） |
| 高级/自动跟随 | 05 Automatic updates | 保持 |
| ⑤ 验证检查 + ⑥ 确认保存 | 06 Other settings（含 `reviewSection`） | 保持；补变更影响提示（§2.4）与变更摘要（§2.5） |

步骤导航继续由 `getChannelConfigurationState` 驱动（非点击即完成），错误步骤跳转、状态图标保持现状。

---

## 2. 补缺设计（本次核心交付）

### 2.1 连接配置字段语义分组（精修）

- **目标**：降低理解成本，不改字段集合、不改 schema。
- **做法**：在 `ChannelBasicSection`/`ChannelAuthSection` 内用已有 `CardHeading` + `role='group'` + `aria-label` 组织为：基础信息 / 上游连接 / 认证凭据 / 区域或 Workspace / 账户与授权 / 高级连接参数。字段按供应商类型显隐的规则完全沿用现状（`FIELD_DESCRIPTIONS`/`FIELD_PLACEHOLDERS`）。
- **无障碍**：每个 group 有可访问名称；必填项用 `aria-required` 且视觉标识与 `aria-label` 一致；错误字段延续 `FormMessage` + 跳转逻辑。
- **不新增 Token、不新增组件**。

### 2.2 四类价格统一清晰视图（补缺，最高价值）

- **现状缺口**：四类价格字段齐备（审计 §6），但分散在 `channel-model-pricing-section.tsx` 的不同位置，缺少"每模型四类并列 + 来源/币种/单位/更新时间/版本/过期状态"的统一视图。
- **设计**：在 `pricing_config` 步骤增加一个**只读价格概览表**，数据来源为 `ChannelModelPricingRecord[]`（`official` / `upstream_quote` / `purchase` / 售价规则），列：
  | 模型 | 计费类型 | 官方价 | 上游渠道价 | Uter 采购成本 | 销售价 | 来源 | 币种/单位 | 更新/版本 | 状态 |
  |---|---|---|---|---|---|---|---|---|---|
- **数据来源纪律**：所有单元格复用 `resolveOfficialDisplayTier`、`canDisplayChannelPrice`、`pricing-readiness` 的既有推导；**不在 UI 重算价格公式**。缺失/未知/过期/无法解析显示准确状态文案（复用 `PRICE_ANOMALY_*` 与 `price_anomalies`），禁止显示"看似正确"的默认数值。
- **组件策略**：先查 `COMPONENT-REGISTRY.json` 是否有价格表/对比表组件；若无，用既有 `@/components/data-table` 或基础 `Table` 组合，并登记到注册表（UDS 流程）。移动端采用卡片式降列，不横向溢出。
- **测试**：`pricing-price-overview.test.tsx`（四类价格并列、缺失/过期状态、多计费维度、移动端不溢出）。

### 2.3 模型目录状态统一化（补缺）

- **现状缺口**：百炼有 `bailian-sync-status` 与 catalog coverage，Uter Route 有 upstream snapshot，但缺少跨渠道一致的"目录来源 / 最后同步时间 / 模型数 / 新增 / 下线 / 异常 / 价格可用性 / 待映射"语义。
- **设计**：新增一个**目录状态摘要条**，仅展示真实存在的字段（来自各专用 API 的 status/snapshot），对没有该字段的渠道**不显示该项**，绝不伪造"新增/下线"数量。接口失败时展示"目录获取失败，无法判断模型数量"，不展示"0 个模型"。
- **组件策略**：复用 `ChannelConfigurationStatusIndicator` + `Badge` + `Alert`，不新增基础组件。
- **测试**：`model-catalog-status-summary.test.tsx`（字段存在才显示、失败态与空态区分、三渠道数据来源）。

### 2.4 变更影响提示（补缺，编辑态）

- **现状缺口**：百炼 region/workspace 变更已有缓存失效（审计 §4.3）；但 Base URL、模型映射、价格策略、模型选择变更的下游影响未在 UI 系统化提示。
- **设计**：基于 `form.formState.dirtyFields`（已用于敏感字段守卫，源码 line 3026）计算变更字段集合，按**真实依赖关系**生成提示（不是无条件告警）：
  - key / base_url → 需重新验证连接与目录
  - region/workspace → 目录与价格需重新同步（百炼已实现失效，提示与之一致）
  - model_mapping → 关联模型价格需重新校验
  - 价格策略 → 受影响销售价格范围
  - 模型选择 → 发布后销售范围变化
- **呈现**：在 `other` 步骤的 review 区用 `Alert`（warning variant）集中展示，字段级提示就近展示；复用 `t()` 文案，key 进 i18n 同步（7 语言，`sync-i18n.mjs`，en 键序保持历史插入序）。
- **测试**：`edit-change-impact.test.tsx`（各字段变更触发对应提示、未变更不提示、与敏感字段守卫共存）。

### 2.5 保存前配置变更摘要（补缺，编辑态）

- **现状**：`reviewSection` 已存在（源码 line 6962），但主要是静态说明 + Uter.api 分组列表，**没有"未修改/已修改/待验证/已失效"的差异摘要**。
- **设计**：在 `reviewSection` 顶部增加**变更摘要块**（仅编辑态），依据 `dirtyFields` + `configuration.sections` 状态展示：
  - 已修改字段清单（按 §4 分区归类，不展开长 JSON）
  - 各步骤当前状态（复用 `ChannelConfigurationStatusIndicator`）
  - 待验证项（由 `PricingReadinessSummary` 的 `readiness.pending` 与 `configuration.sections.error` 汇总）
  - 保存按钮的禁用/风险提示与 `shouldBlockSubmitForPricing` 保持一致
- **取消编辑**：沿用现有 `Sheet` 关闭行为；对未保存修改增加确认提示（需查 `@/components/confirm-dialog` 复用），不改变既有 Escape 行为与焦点返回。
- **测试**：`edit-change-summary.test.tsx`（已修改/未修改/待验证/已失效四态、取消确认、保存门禁一致性）。

### 2.6 三个自定义渠道（精修，保留专用语义）

| 渠道 | 本次精修 | 不可触碰的红线 |
|---|---|---|
| 百炼 | 同步状态区增加"目录来源/覆盖率/价格解析状态"的可访问名称与 tooltip（字段已存在） | region/workspace 组合 Base URL、不覆盖售价、部分成功/失败/需复核状态、缓存失效链 |
| Uter.api | 多 Key 槽位状态可读性（每槽 key mode/分组/价格预览），复用 `UterApiPricePreview` | 每分组独立 key、USD/RMB 换算与汇率快照、不引入 XXAPI/Apiko 独立入口 |
| Uter Route | 折扣组/比例价基准/同步状态的可访问名称与"未知基准"清晰文案 | 不臆造 USD 绝对价、key-scoped 模型不等于目录下线、专用 `/api/pricing` 目录 |

各渠道继续使用专用 API 与面板，不合并为通用 New API 表单。

---

## 3. 响应式与主题设计（验证为主）

- **断点**：沿用 UDS 8.0.0 七档 360/480/768/1024/1280/1440/1920；768 以下 Drawer 全宽（查 `SheetContent` 现有响应式类，必要时补 `max-sm:` 而非裸 px）。
- **价格表**：移动端卡片式降列（§2.2），禁止横向滚动溢出。
- **Light/Dark**：所有新增元素用语义 Token，`resolvedTheme` 已接入主抽屉；不做主题特例裸色值。
- **底部操作栏**：确认不遮挡最后一个字段（沿用 `sideDrawerFooterClassName`）。

---

## 4. 无障碍设计

- WCAG 2.2 AA：正文 ≥4.5:1、大字 ≥3:1、非文本控件 ≥3:1，全部走 Token，不写死颜色。
- 所有新增控件有可访问名称；`aria-label` 与可见中文文案一致（避免 label-content-name-mismatch）。
- 状态不只靠颜色：状态图标 + 文本标签（`ChannelConfigurationStatusIndicator` 已有 `role='img'` + `aria-label`）。
- 焦点：Drawer 打开焦点进入、关闭返回触发按钮（沿用 `Sheet`）；新增交互不改变 Tab 顺序。
- 验证：`test:axe` 实跑，结果如实记录。

---

## 5. 测试矩阵（Phase 6 执行）

### 5.1 新增单元测试/组件测试（先写，TDD）
| 测试文件 | 覆盖 |
|---|---|
| `pricing-price-overview.test.tsx` | 四类价格并列、缺失/过期、多计费维度、移动端 |
| `model-catalog-status-summary.test.tsx` | 字段存在才显示、失败与空态区分、三渠道来源 |
| `edit-change-impact.test.tsx` | 各字段变更提示、未变更不提示 |
| `edit-change-summary.test.tsx` | 四态摘要、取消确认、保存门禁一致 |

### 5.2 既有测试回归
- 渠道模块 78 文件 / 571 用例全量回归（`bun run test` 或定向 vitest）。
- 重点：`channel-configuration.test.tsx`、`batch-pricing-persistence.test.tsx`、`bailian-channel-panel-status.test.tsx`、`channel-wizard-{bailian,uterapi,uterroute}.test.tsx`。

### 5.3 浏览器/E2E/视觉/axe
- 有真实浏览器、无真实供应商凭据：用 Playwright 在**隔离环境**走创建/编辑交互；上游同步用 mock/MSW，状态如实标注为模拟。
- 视觉：`test:visual` + `test:visual:e2e`，覆盖 Light/Dark × 关键宽度 × 创建/编辑。
- axe：`test:axe` 实跑。
- **不以假数据截图替代真实业务流程测试**；无凭据的上游验证项标记 `PARTIALLY_VERIFIED`。

### 5.4 门禁（脚本均已确认存在）
```
bun run design:8:check / design:tokens:check / design:showcase:check
bun run lint:design:strict / verify:contrast / components:registry:check
bun run typecheck / lint / test / test:visual / test:visual:e2e / test:axe / build:check
```
提交前按用户确认的并发口径复核 UDS 真源与 `channels/constants.ts` 最新状态。

---

## 6. 实施顺序与交付边界

| Phase | 内容 | 交付物 | 确认点 |
|---|---|---|---|
| 0 ✅ | 现状审计 | `CHANNEL-UI-UDS8-AUDIT.md` | 已完成 |
| 1 ✅ | 设计计划 | 本文档 | 本阶段待确认 |
| 2 | 公共框架精修（§2.1 + 步骤语义对齐） | 代码 + 回归测试 | 逐阶段确认 |
| 3 | 三渠道精修（§2.6） | 代码 + 回归测试 | 逐阶段确认 |
| 4 | 价格视图 + 目录状态（§2.2/2.3） | 代码 + 回归测试 | 逐阶段确认 |
| 5 | 编辑体验（§2.4/2.5） | 代码 + 回归测试 | 逐阶段确认 |
| 6 | 完整测试矩阵 | 命令/退出码/数量 | 逐阶段确认 |
| 7 | 最终审计 | 验收报告（证据状态） | 最终确认 |

**交付纪律**：每阶段先写回归测试并跑通 → 实现 → 跑该阶段门禁 → 汇报证据（命令/退出码/改动文件）→ 经确认后进入下一阶段。commit/push 逐次授权，不自动提交。

---

## 7. 不做的事（明确边界）

- 不重排六步、不拆分 7658 行主组件（用户已选精修口径）。
- 不改后端 API 契约、价格计算、账单与快照语义。
- 不把三个自定义渠道合并为通用配置。
- 不混淆四类价格，不在 UI 复制价格公式。
- 不删除测试、不降低断言、不关闭 axe、不伪造截图与状态。
- 不混入 756 个并发未提交文件；不触碰 UDS 真源改写（提交前仅复核）。
- 未在 HEAD 真源中登记的 Token/组件，先按 UDS 流程登记再用。
