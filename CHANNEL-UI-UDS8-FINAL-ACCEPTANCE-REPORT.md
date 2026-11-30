# 渠道创建/编辑 UI 全面优化 — Phase 7 最终审计与验收报告

> 项目：Uter（AI API 网关）｜范围：管理 → 渠道 → 创建/编辑渠道 UI/UX
> 执行基准 HEAD：`4e27ea8141d5aa40b27e06ecaaadbbcd92efd802`（三方一致，分叉 0 0）
> 报告时 HEAD：`9adfaac28912df58c23455c97ac27f98c4bc84e4`（并发会话推进，非本会话提交）
> 报告时间：2026-11-30 18:15 GMT+8
> 设计依据：UDS 8.0.0（唯一权威，ACCEPTANCE_READY / accepted=false，不宣称最终接受）

---

## 最终验收状态：`PARTIALLY_VERIFIED`

**结论先行**：UI 代码改动已全部完成，所有确定性门禁（单元/集成测试、类型检查、lint、UDS 门禁、i18n、构建）均为真绿；但渠道 UI 专项浏览器截图/E2E、真实供应商凭据链路、视觉回归人工审核三项受阻，按任务第十五节要求，**如实标记 `PARTIALLY_VERIFIED`，不宣称全部完成**。

分维度状态见本报告第五部分。

---

## A. 修改清单

### A.1 源码改动（按阶段）

| 阶段 | 文件 | 改动目的 |
|---|---|---|
| Phase 2 | `web/src/components/drawer-layout.ts` | `SideDrawerSection`/`SideDrawerSectionHeader` 增加可选 `ariaLabelledBy`/`headingId`，使 `<section>` 成为具名 region；默认值不变 |
| Phase 2 | `sections/channel-basic-section.tsx` | `useId()` 配对 section 与 h3 |
| Phase 2 | `sections/channel-api-access-section.tsx` | 同上（凭据区） |
| Phase 2 | `sections/channel-auth-section.tsx` | 裸 div 加 `role='group'` + `aria-label` |
| Phase 3 | `bailian-channel-panel.tsx` | 同步状态 Badge 加 `role='status'`（辅助技术可播报） |
| Phase 3 | `uterroute-channel-panel.tsx` | 同步状态 Badge 加 `role='status'`；价格基准空值兜底 `t('Unknown')`（不空白、不编造价格） |
| Phase 5 | `lib/edit-change-impact.ts`（新增） | 纯函数：按真实字段依赖映射变更影响（base_url/key→验证+目录，settings→目录+价格，model_mapping→价格校验，models→销售范围）；无依赖字段不告警 |
| Phase 5 | `components/channel-edit-change-summary.tsx`（新增） | review 区变更摘要，warning Alert + `role='status'`，复用现有 i18n 键（零新增键） |
| Phase 5 | `drawers/channel-mutate-drawer.tsx` | 接入变更摘要 + 未保存退出确认（复用 `ConfirmDialog`）；修复 RHF `formState.isDirty` 订阅 bug |
| Phase 4 | 无源码改动 | 验证型交付：设计计划 §2.2/§2.3 能力在 HEAD 已完整实现，主动放弃重复造轮子 |

### A.2 测试改动

| 文件 | 改动 |
|---|---|
| `__tests__/channel-section-accessibility.test.tsx`（新增，Phase 2） | 3 用例：section 可访问命名 |
| `__tests__/channel-panel-sync-status-a11y.test.tsx`（新增，Phase 3） | 2 用例：同步状态 `role='status'` + 价格基准兜底 |
| `__tests__/bailian-channel-panel-status.test.tsx`（Phase 3） | 追加 1 断言：status region |
| `__tests__/edit-change-impact.test.tsx`（新增，Phase 5） | 9 用例：变更影响映射 + 组件呈现 |
| `__tests__/channel-configuration.test.tsx`（Phase 5） | 追加 3 用例：未保存退出确认（脏字段拦截/确认后关闭/无修改直接关闭） |

### A.3 交付文档（仓库根目录）

- `CHANNEL-UI-UDS8-AUDIT.md` — Phase 0 现状审计（代码基准、并发风险、组件结构、六步状态机、20 项差距矩阵）
- `CHANNEL-UI-UDS8-DESIGN-PLAN.md` — Phase 1 设计计划
- `CHANNEL-UI-UDS8-PHASE4-VERIFY.md` — Phase 4 验证报告
- `CHANNEL-UI-UDS8-PHASE6-TEST-REPORT.md` — Phase 6 测试矩阵报告
- 本报告 — Phase 7 最终验收

### A.4 未删除/未破坏

- 未删除任何测试、未降低任何断言、未关闭 axe。
- 未改后端 API 契约、价格计算逻辑、账单与快照语义。
- 未把三个自定义渠道合并为通用配置。
- 未混入 629 个并发未提交文件；未触碰 UDS 真源改写。

---

## B. UI 优化说明

| 范围 | 优化结论 |
|---|---|
| 创建渠道页面 | 保留统一 Drawer 架构；连接配置区获得可访问语义分组（具名 region），未被重写 |
| 编辑渠道页面 | 新增保存前变更摘要（Changed Fields + 下游影响清单）与未保存退出确认；修复 `isDirty` 订阅 bug |
| 供应商选择 | 既有五类 Tabs + 百炼/Uter.api/Uter Route 专用卡片未改，保持分类展示 |
| 六步向导 | 保持真实步骤状态机（`safeParse` 驱动）；创建/编辑共用六步（有测试断言"展示相同六个步骤"）；未重排 |
| 模型目录 | 百炼/Uter Route 同步状态 Badge 均可被辅助技术播报；目录能力保持渠道专用 |
| 模型选择 | 既有搜索/筛选/批量/映射/自动跟随未改，保持成熟实现 |
| 价格配置 | Phase 4 验证：四类价格（官方价/渠道价/采购成本/售价）+ 多计费维度 + 来源/币种/汇率/过期状态在只读列表逐模型并列呈现（`channel-model-pricing-section.tsx` L615/696/740/753），未重复造表 |
| 百炼专用 UI | 同步状态 `role='status'`；价格语义保持第三方价=渠道价（不做官方价） |
| Uter.api 专用 UI | 经审计状态反馈已文本化 Alert，cross-check badge 属静态结果，按"不为改而改"未动 |
| Uter Route 专用 UI | 同步状态 `role='status'`；比例价格基准未知时显示 `t('Unknown')`，不编造 USD 价格 |
| 手机端 | 静态视觉检查覆盖 mobile（light/dark × desktop/mobile，axe=0）；360/480 真机专项未覆盖（见受限项） |
| Dark 模式 | 静态视觉检查覆盖 dark；渠道抽屉专项 dark 浏览器截图未覆盖（见受限项） |

**关键设计决策**：新增文案零新增 i18n 键——复用已有 `Unknown`、`Changed Fields`、`Changed fields: {{fields}}`、`Discard unsaved changes?` 等键，避免改动 7 个高冲突语言包文件。

---

## C. 测试结果

### C.1 Phase 7 最终复核（交付时刻，真实命令 + 退出码）

| 门禁 | 命令 | 退出码 | 结果 |
|---|---|---:|---|
| 渠道回归测试 | `bunx vitest run` × 5 文件 | **0** | **5 files / 135 tests passed** |
| 类型检查 | `bun run typecheck` | **0** | tsgo -b 通过 |
| 设计严格门禁 | `bun run lint:design:strict` | **0** | 1391 文件合规 |
| lint | `bun run lint` | **0** | 0 warning / 0 error（8233 i18n 键齐全） |

### C.2 Phase 6 完整测试矩阵（详见 `CHANNEL-UI-UDS8-PHASE6-TEST-REPORT.md`）

| 类别 | 命令 | 退出码 | 数量/结果 |
|---|---|---:|---|
| 全量单测 | `bun run test` | 0 | 436 文件 / **3992 用例通过** |
| 渠道集成 | `bunx vitest run channel-configuration + edit-change-impact` | 0 | 124 用例通过 |
| UDS design:8:check | `bun run design:8:check` | 0 | 22/22 |
| UDS design:tokens:check | `bun run design:tokens:check` | 0 | 通过 |
| UDS design:showcase:check | `bun run design:showcase:check` | 0 | 通过 |
| UDS verify:contrast | `bun run verify:contrast` | 0 | 54 项 |
| UDS components:registry:check | `bun run components:registry:check` | 0 | 66 组件 |
| copyright | `bun run copyright:check` | 0 | 合规 |
| i18n 键检查 | `node scripts/check-i18n-keys.mjs` | 0 | 8233 键齐全 |
| 静态视觉/无障碍 | `bun run test:visual` | 0 | light/dark × desktop/mobile，axe violations=0 |
| axe 浏览器 E2E | `bun run test:axe` | 0 | 12 passed / 2 skipped（advisory 为既有页问题，无 critical） |
| 视觉回归 E2E | `bun run test:visual:e2e` | 1 | **21 passed / 8 failed**（既有基线漂移，见下） |
| 构建 | `bun run build:check` | 0 | 通过；新 dist 含 Phase 5 文案 |

### C.3 视觉回归 8 项失败定性（不放宽断言、不更新基线）

- 失败集中在 dashboard/pricing/rankings/sign-in 公开页与鉴权页，像素漂移 3%–10%。
- 与 channels 目录改动**零交集**。
- 运行时二进制内嵌 dist 构建于 17:23，早于本轮 17:49+ 改动，浏览器证据不反映本轮代码。
- 结论：既有基线漂移，非本轮回归。按纪律未更新基线、未放宽断言。

### C.4 未覆盖项（BLOCKED，如实标注）

| 项 | 状态 | 原因 |
|---|---|---|
| 渠道 UI 专项浏览器截图/E2E | `BLOCKED` | 现有 5 个 E2E spec 不覆盖渠道抽屉；隔离栈 3100/3101 未启动；未擅自 rebuild 二进制并重启服务 |
| 360/480 真机宽度 + 渠道抽屉 dark 截图 | `BLOCKED` | 同上，静态视觉检查不能替代真实浏览器渠道专项 |
| 真实供应商凭据链路（百炼/Uter.api/Uter Route 上游同步） | `未覆盖` | 用户已确认无真实凭据，按纪律不用假数据截图替代 |
| 视觉人工审核 | `未完成` | 需所有者审阅，UDS accepted=false |

---

## D. 视觉验收

### D.1 已取得证据

- 静态视觉检查（`test:visual`）通过：light/dark × desktop/mobile，axe violations=0，含键盘激活验证。
- axe 浏览器 E2E（`test:axe`）通过：12 passed / 2 skipped，无 critical violation。
- UDS 对比度门禁 54 项通过，组件注册表 66 组件零错误。

### D.2 未取得证据（不伪造）

任务要求的渠道专项截图清单（创建供应商选择、连接配置、模型目录、模型选择、价格配置、验证确认、编辑已有配置、编辑修改状态、百炼/Uter.api/Uter Route 完整流程、Light/Dark、桌面/平板/手机）**未生成真实浏览器截图**。原因见 C.4。按任务禁止项"禁止使用假数据截图代替真实业务流程测试"，不提供伪造截图。

---

## E. 最终状态（分维度，仅用有证据支持的结果）

| 维度 | 状态 | 依据 |
|---|---|---|
| UI 实现状态 | `FULLY_VERIFIED` | 全部计划内代码改动完成，门禁全绿 |
| 功能测试状态 | `FULLY_VERIFIED` | 135 用例（交付时刻）+ 3992 全量用例通过 |
| 视觉回归状态 | `PARTIALLY_VERIFIED` | 静态视觉/axe 通过；E2E 21/29，8 项为既有基线漂移非本轮回归 |
| UDS 8.0.0 合规状态 | `FULLY_VERIFIED` | 6 项 UDS 门禁全绿，design:strict 1391 文件，注册表 66 组件零错误；accepted=false 如实保留 |
| 无障碍状态 | `PARTIALLY_VERIFIED` | a11y 代码改动（role=status/具名分组）+ axe 静态与浏览器 E2E 通过；渠道抽屉专项 axe 未跑 |
| 响应式状态 | `PARTIALLY_VERIFIED` | 静态视觉覆盖 desktop/mobile；360/480 真机与渠道抽屉专项未覆盖 |
| 创建渠道状态 | `FULLY_VERIFIED`（代码层） | 六步共用框架、供应商分类、真实状态机均有测试断言；浏览器专项见受限项 |
| 编辑渠道状态 | `FULLY_VERIFIED`（代码层） | 变更摘要 + 退出确认 + isDirty bug 修复，124 集成用例通过 |
| 三个自定义渠道状态 | `FULLY_VERIFIED`（代码层） | 专用 API/目录/价格入口保持独立（百炼 `/api/ratio_sync/bailian/regions`、UterRoute `getUterRouteEndpoint/syncUterRouteUpstream`、Uter.api `console_*`），未通用化 |
| 整体验收状态 | **`PARTIALLY_VERIFIED`** | UI 代码与确定性门禁全绿；浏览器专项取证、真实上游验证、视觉人工审核受阻 |

---

## 附：提交边界与后续建议

1. **本会话未执行任何 git 写操作**。Phase 2/3 改动已被并发会话纳入其提交（`e79e7c634` 等）；其提交中已包含本会话 Phase 3 源码（`role='status'` 与 `Unknown` 兜底在 HEAD 中齐全，半提交态已被修复）。
2. **Phase 5 的 5 个文件仍在工作树未提交**：3 个新文件（`??`）+ 2 个修改（` M`）。HEAD `9adfaac` 不含 Phase 5 实现。需所有者授权后按精确路径提交。
3. **剩余阻塞项解除路径**：
   - 渠道 UI 专项浏览器取证：授权启动隔离栈或 rebuild 二进制后，用 Playwright 针对渠道抽屉补 E2E/截图/axe。
   - 真实上游验证：提供百炼/Uter.api/Uter Route 凭据，在隔离环境走真实同步流程。
   - UDS 最终接受：需所有者审阅视觉与产品迁移，当前 `accepted=false` 不改。
