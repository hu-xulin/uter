# 渠道创建/编辑 UI — UDS 8.0.0 现状审计报告（Phase 0）

> 审计编号 `CHANNEL-UI-UDS8-AUDIT` · 审计时间 2026-11-30 16:57–17:05 (GMT+8)
> 审计 HEAD `4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` · 分支 `main` · 工作树含未提交改动
> 权威来源：`AGENTS.md` §1 → `docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md`（UDS 8.0.0 唯一设计权威）
> **本报告全部结论来自真实命令退出码与源码读取；未执行项如实标记，不以文档或截图代替运行证据。**

---

## 0. 审计结论（先看这里）

**审计阶段状态：`PARTIALLY_VERIFIED`。** 静态代码审计、组件结构梳理、UDS 真源核对、脚本存在性核对均已完成并有证据；真实浏览器测试、视觉回归、axe、E2E、门禁实跑属于 Phase 6，尚未执行，不在此处宣称 PASS。

三项决定后续走向的事实：

1. **代码基准三方一致，无需合并远程更新。** 本地 HEAD、远程 `origin/main`、任务指定审计参考 SHA 完全相同，分叉计数 `0 0`。
2. **目标能力已高度成熟，任务描述中的多数"需求"在代码里已实现。** 六步向导、状态驱动导航、草稿幂等、密钥脱敏、四类价格语义分离、三个自定义渠道专用面板、571 个渠道测试用例均已存在。这不是一个需要推倒重来的页面，而是需要"精修 + 补缺 + 验证"的成熟实现。
3. **存在重大前置风险：工作区 756 个未提交文件，且 UDS 8.0.0 设计真源正被另一并发任务改写。** `docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md`、`COMPONENT-REGISTRY.json`、`EXCEPTION-REGISTRY.json`、`19-FORM-AND-INPUT-STANDARD.md`、`29-MODEL-AND-CHANNEL-MANAGEMENT-STANDARD.md` 均有未提交改动（mtime 16:33，审计开始前约 24 分钟）。**在并发改写设计真源的同时进行 Phase 2–7 的大规模 UI 改动，存在设计依据漂移与 Git 冲突的现实风险。**

---

## 1. 代码基准（证据）

| 项目 | 实测值 | 命令/来源 |
|---|---|---|
| 本地 HEAD | `4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` | `git rev-parse HEAD` |
| 远程 HEAD | `4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` | `git fetch origin main` + `git rev-parse origin/main` |
| 审计参考 SHA | `4e27ea8141d5aa40b27e06ecaaadbbcd92efd802` | `git cat-file -t`（返回 `commit`） |
| 分叉计数（本地…远程） | `0 0` | `git rev-list --left-right --count HEAD...origin/main` |
| 当前分支 | `main` | `git branch --show-current` |
| 工作区改动总数 | 756 | `git status --short \| wc -l` |
| origin | `git@github-huxulin:hu-xulin/uter.git` | `git remote -v` |

**结论：** 审计基于最新 main，不存在"基于旧 SHA 覆盖新实现"的问题。但**工作树并非干净基线**，见 §2。

---

## 2. 并发 WIP 风险评估（关键）

`git status --short` 共 756 项改动。按目录归类：

| 类别 | 代表文件 | 与本任务关系 |
|---|---|---|
| UAP 治理层 | `.uap/**` 大量 md/json/mjs、`AGENTS.md` | 治理规则正在被改写，非本任务范围，**不触碰** |
| UDS 设计真源 | `docs/design-system/**`（38 份规范 + 7 份注册表） | **是本任务的设计依据，正在被并发改写** |
| 设计系统前端 | `web/src/design-system/**`、`web/public/design-system/**`、`web/scripts/check-design-system-8.0.0.mjs` | 与本任务共用设计基础设施 |
| 渠道配置（非核心 UI） | `web/src/features/channels/constants.ts`（+15/-7）、`lib/channel-plugin-extensions.ts`（+3/-1）、`lib/__tests__/channel-identity-isolation.test.ts` | 渠道常量被并发改动，与本任务有交集 |
| 上游监控 | `service/upstream_monitor_*.go`、`web/src/features/upstream-monitor/**` | 另一个独立任务，非本任务范围 |

**核心渠道 UI 文件全部干净（未出现在 `git diff --name-only`）：**
`channel-mutate-drawer.tsx`、`channel-pricing-panel.tsx`、`channel-form.ts`、`bailian-channel-panel.tsx`、`uterroute-channel-panel.tsx`、`channel-configuration.ts(x)`、`channel-model-pricing-section.tsx`。

**风险判定：**
- 设计真源（UDS 8.0.0）是本任务唯一设计依据，但它正在被另一会话改写（mtime 16:33，接近审计时刻）。此时按当前真源做 Phase 2–7 的视觉实现，可能在提交时与真源的新状态不一致。
- `channels/constants.ts` 被并发改动，而六步向导与供应商分类直接依赖该文件的常量。修改向导逻辑时需重读该文件最新内容。
- 依 `AGENTS.md` / `UAP permission-policy.yaml`：`preserve_uncommitted_changes: true`、`forbid_destructive_git_operations: true`。**本审计未改动任何上述文件，也未执行任何 Git 写操作。**

---

## 3. 真实入口与组件结构

### 3.1 入口链路

渠道页 → `channels-primary-buttons.tsx` → `ChannelMutateDrawer`（`components/drawers/channel-mutate-drawer.tsx`）。**创建与编辑共用同一个 `ChannelMutateDrawer`**，以 `currentRow` 是否存在区分 `isEditing`（源码 line 578）。

### 3.2 核心文件规模（客观复杂度）

| 文件 | 行数 | 职责 |
|---|---:|---|
| `drawers/channel-mutate-drawer.tsx` | 7658 | 主状态机 + 全部步骤编排 |
| `components/channel-pricing-panel.tsx` | 2099 | 价格配置面板 |
| `components/channel-model-pricing-section.tsx` | 1336 | 四类价格 + 多维度字段 |
| `lib/channel-form.ts` | 1141 | Zod schema + 表单默认值 + 转换 |
| `components/bailian-channel-panel.tsx` | 619 | 百炼专用面板 |
| `components/drawers/channel-provider-picker.tsx` | 564 | 供应商选择 |
| `constants.ts` | 561 | 渠道类型 / 描述 / 占位符 |
| `components/drawers/channel-configuration.tsx` | 373 | 六步 Tabs 导航 + 上一步/下一步 |
| `lib/channel-configuration.ts` | 297 | 步骤状态机推导 |
| `components/channel-console-credentials-section.tsx` | 382 | 控制台凭据区 |
| `components/uterroute-channel-panel.tsx` | 302 | Uter Route 专用面板 |
| `hooks/use-channel-mutate-form.ts` | 156 | 创建/更新/发布 mutation |

**判断：** 单个 7658 行组件是显著的复杂度债务，但本次任务的验收标准是"不破坏现有功能、不删除业务字段"，大规模拆分属于高风险重构，需在明确范围后决策（见 §11）。

### 3.3 组件复用（符合 web/AGENTS.md 3.3）

主抽屉复用项目既有封装：`@/components/drawer-layout`、`EmptyState`/`ErrorState`/`LoadingState`、`MultiSelect`、Base UI `Sheet`/`Tabs`/`Collapsible`/`Popover`、`ui/form` 系列、`ChannelKeyDisplay`、`useCopyToClipboard` 等。未见手写等价基础控件绕过封装。

---

## 4. 六步状态机分析

### 4.1 实际步骤（`drawers/channel-configuration.tsx` line 146–153）

| 序 | id | 展示标签 | 任务期望对应 |
|---|---|---|---|
| 01 | `connection` | Connect channel | ① 连接配置 ✅ |
| 02 | `models` | Fetch models | ② 模型目录 + ③ 模型选择（合并） |
| 03 | `pricing_fetch` | Fetch prices | ④ 价格获取 |
| 04 | `pricing_config` | Configure prices | ④ 价格配置 |
| 05 | `auto_update` | Automatic updates | 高级/自动跟随配置 |
| 06 | `other` | Other settings | 验证/确认/高级配置（合并） |

**与任务期望的差异：** 任务建议六步为「连接 / 模型目录 / 模型选择 / 价格配置 / 验证检查 / 确认保存」。现状将「模型目录+模型选择」合并为一步、将「验证+确认+高级」归入 `other` 步。现状步骤由真实业务数据流划分，且已有大量测试与交互耦合；直接改名/拆步会触及状态机与 571 个用例，需评估收益与风险。

### 4.2 状态驱动（真实，非视觉伪装）

`lib/channel-configuration.ts::getChannelConfigurationState(values, errors, isEditing, { managedCredentials })`：
- 依据 `channelFormSchema.safeParse(values)` 的真实校验结果 + 各 block 字段填充状态，推导每个 block 与 section 的状态：`idle` / `configured` / `ready` / `error`。
- `connection` 步骤的 `ready` 需满足：无连接字段错误、name 非空、type > 0、且（编辑态 || 托管凭据 || key 非空）——不是点"下一步"即完成。
- `ChannelConfiguration` 组件渲染步骤状态图标、错误步骤计数、跳转首个错误步骤按钮（line 161–163、340–352）。

### 4.3 依赖失效机制（已存在）

- 百炼：修改 region/workspace（`applyWorkspace`）会 `invalidateQueries` 清掉 `bailian-sync-status`、`bailian-catalog-coverage`、`channel-model-pricing` 缓存（`bailian-channel-panel.tsx` line 223–238）——防止旧端点目录被复用。
- 创建态草稿：`draftIdempotencyKeyRef` + `createDraft`（PUT 刷新 + in-flight promise 去重），切换供应商刷新同一草稿而非堆叠新行（`channel-mutate-drawer.tsx` line 587–639）。
- 价格联动：`invalidatePricingQueries` 在所有渠道变更 mutation 成功后统一失效 `['pricing']` 查询（`use-channel-mutate-form.ts` line 149）。

---

## 5. 三个自定义渠道专用 UI

| 渠道 | 专用组件 | 专用能力（已实现证据） |
|---|---|---|
| 阿里百炼（type 17） | `BailianChannelPanel` | region/workspace 组合 Base URL（多区域含 cn-beijing/ap-southeast-1/cn-hongkong/eu-central-1/ap-northeast-1/us-east-1）、workspace 反解、官方目录同步状态（actual/catalog/matched/reference_prices/metadata created/updated/pricing records）、计划任务状态（models/written/changes/reviews/due）、目录覆盖率与 unmatched 模型、部分成功/失败/需复核状态、失败原因与鉴权失败识别（`bailian-channel-panel.tsx` line 54–93、277–347） |
| Uter.api（type 64） | 主抽屉内凭据槽 + `UterApiPricePreview` | 每分组一行凭据槽、各槽独立 key mode、分组授权、上游分组价预览、汇率/换算信息（由 `getUterAPIPricePreview` 提供）、模型映射；XXAPI.ai/Apiko 无独立入口（`channel-provider-picker.tsx` 仅 `uterapi`） |
| Uter Route（type 65） | `UterRouteChannelPanel` | 专用 endpoint、折扣组切换（切换即同步并失败回滚）、目录快照（models/groups/version/fetched_at/price_basis）、比例价基准说明、不臆造 USD 绝对价、同步结果 toast 与计数（`uterroute-channel-panel.tsx` line 54–143、155–299） |

**关键保护点（源码注释明确）：** Uter Route 上游发布的是 billing ratio 而非绝对官方价，面板从不臆造 USD 价格（`uterroute-channel-panel.tsx` line 57–60）；百炼应用目录只填空白元数据，从不覆盖 Uter 售价（`bailian-channel-panel.tsx` line 190–192）。这些语义与任务 §6 完全一致，**不得在优化中破坏**。

---

## 6. 四类价格语义

| 价格 | 代码来源 | 字段/证据 |
|---|---|---|
| ① 官方价 | `lib/official-price-display.ts`、`resolveOfficialDisplayTier`、`reference_prices` | tiers、每单位 USD、计量单位 |
| ② 上游渠道价 | `channel-model-pricing-section.tsx` 的 `upstream_quote` / `discount_ratio` | "Upstream discount ×ratio"、渠道价 |
| ③ Uter 采购成本 | `purchase` / "Contract purchase cost" | `purchase input/output per 1M`、`purchase per call/second/minute`、版本 `purchase_version`、需合同确认才启用（line 1205–1297） |
| ④ 销售价（B2B/B2C） | "Configure prices" 步骤 + 定价规则 | 售价规则独立于以上三类，手动价被保留 |

**计费维度（已支持，非仅输入/输出 Token）：** 输入/输出/缓存读/缓存写/音频输入/音频输出/按次（per call）/按秒/按分钟/阶梯 tiers（`channel-model-pricing-section.tsx` line 1025–1297）。

**判断：** 四类价格在数据结构与编辑字段层面已分离；任务 §5.4 要求的"每种模型展示四类价格的状态/来源/币种/更新时间/版本"属于**展示层增强**，`pricing-readiness.ts`（332 行）已提供就绪度汇总基础。

---

## 7. UDS 8.0.0 合规核对

| 项目 | 状态 | 证据 |
|---|---|---|
| 唯一设计权威 | UDS 8.0.0，`ACCEPTANCE_READY` / `accepted=false` / 视觉审核 `PENDING_USER_REVIEW` | `UDS-8.0.0-FINAL-IMPLEMENTATION-AND-ACCEPTANCE-REPORT.md`、`00-UTER-DESIGN-SYSTEM-OVERVIEW.md` line 3/19–20 |
| 9 份必读真源文件 | 全部存在 | `TOKEN-MANIFEST.json`(338KB)、`COMPONENT-REGISTRY.json`(40KB)、`EXCEPTION-REGISTRY.json`、`DEPENDENCY-GRAPH.json`、`ACCEPTANCE-MATRIX.json`、`registry/build.mjs`、`registry/spec-modules.mjs`、验收报告、`check-design-system-8.0.0.mjs` |
| 13 个门禁脚本 | **全部存在**（未实跑） | `web/package.json` 脚本核对：`design:8:check`、`design:tokens:check`、`design:showcase:check`、`lint:design:strict`、`verify:contrast`、`components:registry:check`、`typecheck`、`lint`、`test`、`test:visual`、`test:visual:e2e`、`test:axe`、`build:check` 均 `OK` |
| 相关正式规范 | 存在 | `19-FORM-AND-INPUT-STANDARD.md`(9.5KB)、`29-MODEL-AND-CHANNEL-MANAGEMENT-STANDARD.md`(7KB)、`13-ACCESSIBILITY-STANDARD.md`、`12-RESPONSIVE-DESIGN-STANDARD.md` 等 |
| 历史合规基线 | 2026-11-24 审计结论 `PARTIALLY_VERIFIED`：C01–C22、T1–T18、8 门禁全通过；4 项规范强制挂起（accepted=false/视觉审核/产品迁移/Git 历史）需所有者授权 | `docs/design-system/audit/UDS8-COMPLIANCE-AUDIT-2026-11-24.md`（历史快照，HEAD 为当时 `33def7a5a`，**不代表当前 HEAD**） |

**门禁实跑结果：未在本次审计执行（Phase 6）。** 当前工作区含大量并发 WIP，此时跑门禁得到的结果反映的是"含他人未提交改动的工作树"，不能作为本任务交付证据。

---

## 8. 需求—实现差距矩阵（核心）

判定口径：`✅ 已实现`（有源码证据）/ `⚠️ 部分`（有基础但需增强或实测）/ `❌ 缺失` / `⛔ 需授权/阻塞`。

| # | 任务要求 | 现状判定 | 证据 / 说明 |
|---|---|---|---|
| 1 | 创建/编辑共用框架 | ✅ | `ChannelMutateDrawer` 单一组件，line 578–580 |
| 2 | 供应商分类展示 + 三重点渠道 | ✅ | 五类 Tabs + 三专用卡片，line 313–334、251–270 |
| 3 | 六步向导（真实步骤状态） | ✅ 结构存在 | 六 Tabs + 状态机；步骤划分与任务建议不同（§4.1） |
| 4 | 步骤完成由真实验证决定 | ✅ | `safeParse` + 字段填充推导，非点击即完成 |
| 5 | 错误步骤可见 + 跳转 | ✅ | 状态图标、错误计数、跳转按钮 |
| 6 | 返回修改使下游失效 | ✅ | 百炼 region/workspace 缓存失效；草稿幂等 |
| 7 | 密钥脱敏 / 多 Key / 不误提交 | ✅ | 空 key 删字段、权限字段删除、`ChannelKeyDisplay`、多槽独立 key mode |
| 8 | 四类价格语义分离 | ✅ 数据层 | 四组字段 + 多计费维度；展示层增强见 #9 |
| 9 | 四类价格统一清晰展示 + 来源/版本/币种 | ⚠️ | 字段齐备，但"每模型四类并列 + 状态徽标"的呈现需视觉确认与增强 |
| 10 | 模型目录状态（来源/时间/新增/下线/异常） | ⚠️ | 百炼/Uter Route 有同步状态与计数；统一"新增/下线/异常"展示需核对 |
| 11 | 模型选择（搜索/筛选/批量/映射/自动跟随） | ✅ | `MultiSelect`、`ConfigureModelsDialog`、`ModelMappingEditor`、自动跟随开关 |
| 12 | 自动跟随 vs 手动选择语义 | ✅ | 手动选择上游新增需复核；源码 line 6880 明确 |
| 13 | 三个自定义渠道专用 UI | ✅ | 三个专用面板，能力见 §5；未通用化 |
| 14 | 编辑态：脱敏/回显/变更影响/变更摘要 | ⚠️ | 脱敏与回显已有；"变更影响提示"与"保存前配置变更摘要"需核对完善 |
| 15 | 响应式（768 以下全宽、无横向溢出） | ⚠️ | 有 sm:/md:/lg: 断点，但 360/480 实测未做 |
| 16 | Light/Dark 双主题 | ⚠️ | `useTheme`/`resolvedTheme` 已接入，双主题实测未做 |
| 17 | WCAG 2.2 AA + aria-label 一致性 | ⚠️ | `aria-label`/`aria-description`/`role=alert` 存在；axe 实测未做 |
| 18 | 完整测试矩阵（E2E/视觉/axe/门禁） | ⛔ 未执行 | 脚本齐备，实测属 Phase 6 |
| 19 | UDS 8.0.0 权威且无自创规范 | ✅ | 设计真源与门禁脚本存在；组件均复用既有封装 |
| 20 | 不删除测试 / 不降低断言 / 不改后端契约 | ✅（承诺） | 本审计阶段未改动任何代码 |

---

## 9. 测试覆盖现状

| 维度 | 实测值 | 命令 |
|---|---:|---|
| 渠道模块测试文件 | 78 | `find web/src/features/channels -name '*.test.ts*' \| wc -l` |
| 渠道模块用例数（静态计数） | 571 | `grep -rhE '^\s*(it\|test)\(' ... \| wc -l` |
| 三渠道向导专项 | 存在 | `channel-wizard-bailian.test.tsx`、`channel-wizard-uterapi.test.tsx`、`channel-wizard-uterroute.test.tsx` |
| 关键回归专项 | 存在 | `batch-pricing-persistence`、`pricing-readiness-summary`、`bailian-channel-panel-status`、`channge-key-display`、`edited-provider-model-rediscovery` 等 |

**未执行：** 上述用例尚未在本次审计运行；静态计数不等于通过数。

---

## 10. 识别的真实问题（按可处置性）

**A. 前置阻塞（需用户决策，非代码问题）**
1. **UDS 真源并发改写**：设计依据不稳定，Phase 2–7 视觉实现可能与并发提交冲突。
2. **756 个未提交文件**：大规模改动需注意不混入他人 WIP；`channels/constants.ts` 与任务有交集。
3. **任务范围与现状错位**：任务以"全面重新设计和实现"表述，但代码已成熟，多数需求已实现。真正的高价值工作是"精修展示层 + 补变更影响/摘要 + 实测验证"，而非重写 7658 行组件。

**B. 真实体验缺口（有证据、有改进价值）**
4. **四类价格展示层**：字段已分离，但缺少"每模型四类并列 + 来源/币种/更新时间/版本/过期状态"的统一清晰视图。
5. **变更影响提示**：除百炼 region/workspace 缓存失效外，Base URL、模型映射、价格策略变更的下游影响提示未在 UI 中系统化呈现。
6. **保存前配置变更摘要**：`other` 步骤有 `review` 插槽，但是否提供完整"未修改/已修改/待验证/已失效"差异摘要需核对增强。
7. **目录状态统一化**：百炼与 Uter Route 各有状态展示，缺少跨渠道一致的"新增/下线/异常数量"语义。
8. **响应式与双主题实测缺失**：360/480 宽度、Light/Dark、axe 均无运行证据。
9. **7658 行主组件**：复杂度债务，拆分需在不改行为前提下分阶段进行，风险高。

---

## 11. Phase 2–7 前置决策点

在进入代码改动前，以下决策需要明确（已用询问工具单独提出）：

1. **范围口径**：按"精修 + 补缺 + 验证"（推荐，保护现有功能与 571 用例）推进，还是要求按任务字面做"全面重新设计/重排六步"？后者风险显著更高。
2. **并发处理**：UDS 真源被改写期间，是等待其稳定、还是以当前 HEAD 为真源先行实现并在提交前复核？
3. **交付节奏**：是否按 Phase 逐阶段交付并逐次确认，还是一次性推进到 Phase 7？
4. **浏览器/视觉/axe 证据**：当前环境能否提供真实浏览器（Playwright/UI 自动化）与真实供应商凭据？若无，相关状态将如实标记 `PARTIALLY_VERIFIED` / `BLOCKED`，不以假数据截图替代。

---

## 12. 变更记录与证据边界

- 本次 Phase 0 **未修改任何源码或文档**（除本报告），未执行 Git 写操作。
- 所有"已实现"判定来自源码读取；所有"未执行"项未被伪装为 PASS。
- 本报告为审计时点快照；若并发任务改动了 UDS 真源或渠道常量，相关结论需在提交前复核。
