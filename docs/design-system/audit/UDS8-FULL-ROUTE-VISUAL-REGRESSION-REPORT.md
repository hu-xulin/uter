# UDS8 全站视觉回归报告（Phase 8）

> 执行时间：2026-11-30 13:45–14:05 GMT+8 · 分支 `main`
> 基线 HEAD：`073e7d2c6…`；最终观测 HEAD：`684e0affa…`
> 用户授权：Phase 8 覆盖全部真实路由、主题、视口的完整视觉回归（明确授权，不再作为待决策项）。

## 1. 结论

**PARTIALLY_VERIFIED / 部分 BLOCKED**。未达到用户要求的"全部真实路由 × 2 主题 × 5 视口"全量 VERIFIED，按验收标准不得标记全项目合规。差异已逐项分类并给出依据，未自动更新基线消除失败。

## 2. 覆盖矩阵（理论 vs 实际）

| 维度 | 用户要求 | 现有体系能力 | 缺口 |
|---|---|---|---|
| 页面 | 全部真实路由（79 路由文件 / 153 URL pattern） | 22 路由（13 公开 + 9 认证）| 缺 57+ 路由未纳入视觉用例 |
| 主题 | Light + Dark | 仅 Light（`*-chromium-darwin.png` 基线）| Dark 无独立基线 |
| 视口 | 1440×900 / 1280×800 / 768×1024 / 390×844 / 360×800 | 2 个（1440×900、390×844）| 缺 3 个视口 |
| 理论组合 | 79×2×5 = 790 | — | — |
| 实际基线 | — | 44（22×2）| 覆盖率约 5.6% |

## 3. 实际执行记录（真实命令 + 退出码）

| 命令 | 退出码 | 结果 |
|---|---|---|
| `bunx playwright test --config e2e/visual/playwright.config.ts public.spec.ts` | 1 | 26 组合：**20 PASS / 6 FAIL**（3.3 分钟）|
| 冒烟 `--grep "about - desktop"` | 0 | about 页 PASS（证明体系可运行）|
| `VISUAL_COLOR_SCHEME=dark ... --grep "home - desktop\|about - desktop"` | 1 | 2 FAIL：无 dark 基线，必然与 light 基线比对失败 |
| axe：`bunx playwright test --config e2e/axe/playwright.config.ts` | 0 | **14/14 PASS**（鉴权页批量 + 13 公开页，0 violations）|

## 4. 6 个 FAIL 的差异分类（按用户 A–F 分类法）

| 页面 | 差异 | 分类 | 依据 |
|---|---|---|---|
| pricing（desktop+mobile）| 页面显示登录表单而非定价页 | C（业务数据/配置变化）| `/pricing` HTTP 200 无重定向；Playwright 快照显示 `heading "登录"`，系客户端认证守卫/服务配置态差异 |
| sign-in（desktop+mobile）| 基线有"使用 Passkey 登录"按钮，实际无 | C（业务配置变化）| diff 图与预期/实际截图对比确认：唯一内容差异是 Passkey 按钮（WebAuthn 启用态不同），无字号/token/布局错误 |
| rankings（desktop+mobile）| 像素差约 3% | D（合理动态内容）| 排行榜依赖榜单动态数据；与 pricing 同为数据驱动页，未发现 UDS8 结构偏移 |

**关键判定**：无 A 类（UDS8 实现错误）、无 B 类（页面布局错误）。diff 图中"文字重叠"是 Playwright 差异可视化把预期与实际的垂直位移叠加显示；实际截图（`sign-in-desktop-actual.png`）元素完整、布局规整、字号正确。已由 `lint:design:strict`（1389 文件零违规）+ `design:8:check` C09/C21 佐证。

## 5. 未自动更新基线的声明

用户明确禁止"直接自动更新视觉基线消除失败"。本任务**未执行** `test:visual:e2e:update`，未修改任何 `*-snapshots/*.png`（git status 确认快照目录 clean）。6 个 FAIL 保留为真实记录。

## 6. BLOCKED 项

1. **Dark 主题回归 BLOCKED**：无 dark 基线（`*-dark-chromium-darwin.png` 不存在），无法比对。生成 dark 基线属基线审批事项，未擅自创建。
2. **3 个新增视口 BLOCKED**：`VIEWPORTS` 仅 desktop/mobile；扩展需新增基线并走审批。
3. **57+ 路由未纳入 BLOCKED**：认证态路由需要稳定测试账号与数据种子（工作记忆记载需隔离栈 `phase2-test-stack.sh` + `/tmp/seed-userguide.sql` 重放），当前服务为 :3000 生产副本，不具备固定数据前提。
4. **6 个 FAIL 的处置待裁决**：属 C/D 类，需先固定服务端配置（Passkey/榜单数据/公开页可见性）再重新比对，或经基线审批更新，AI 不擅自处理。

## 7. 结论口径

Phase 8 = **PARTIALLY_VERIFIED**：视觉回归体系真实可运行（26 组合执行、axe 14/14 PASS），但全量覆盖矩阵（790 组合）未达成，6 个组合存在 C/D 类差异，dark/多视口/认证路由 BLOCKED。不满足"全站真实路由 × 主题 × 视口全通过"的 VERIFIED 条件。
