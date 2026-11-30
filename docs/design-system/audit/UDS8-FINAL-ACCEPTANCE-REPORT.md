# UDS 8.0.0 最终验收报告（本次治理任务）

> 执行时间：2026-11-30 13:21–14:20 GMT+8 · 分支 `main`
> 基线 HEAD：`073e7d2c6d9e94d5625bdd59ed210f9a0f8f9996`（Phase 0）
> 最终观测 HEAD：`684e0affa84290517526a4627c54e98a36323fc1`
> 授权：Phase 6 全站迁移 + Phase 8 全量视觉回归 + UDS3 兼容退役，用户本次明确授权。

## 0. 最终整体状态

**PARTIALLY_VERIFIED**

依据用户最终验收标准：F（全量视觉回归）未达标，D/E/I/J 为 PARTIAL。按"任何条件未满足则 overall_status 必须为 PARTIALLY_VERIFIED 或 FAILED，不得因部分阶段通过宣布全项目验收完成"的规则，本次不宣布 UDS 8.0.0 全项目合规。

与既有门禁保护字段的关系：本报告是本次治理任务的执行结论，不改写 `final-acceptance.json` 的 `PARTIALLY_VERIFIED`、`accepted=false`、38 模块 `IMPLEMENTED/PARTIAL` 等受保护状态字段（C14/C15/C18 保护，手改即造假）。

## 1. 分维度最终状态（用户要求分别报告）

| 维度 | 最终状态 |
|---|---|
| UDS8 规范治理状态 | FULLY_VERIFIED |
| UDS8 组件合规状态 | VERIFIED（实现维度）/ PARTIALLY_VERIFIED（迁移维度）|
| UDS8 全站迁移状态 | PARTIALLY_VERIFIED |
| UDS8 全量视觉回归状态 | PARTIALLY_VERIFIED / BLOCKED |
| UDS3 授权兼容边界退役状态 | FULLY_VERIFIED（A/B/C）/ 受保护（D）|
| 自动化门禁状态 | PARTIALLY_VERIFIED |
| **最终整体状态** | **PARTIALLY_VERIFIED** |

## 2. 本次实际交付

1. **Phase 1 根因修复**：DS7_* 生成器/产物/检查器旧命名统一为 DS8_*；C06 反向断言纠正；C20 扩展三类旧版盲区检测（DS7 符号、失效文档引用、旧生成器引用、跨行授权豁免）；7.0/6.0 注释与失效引用逐条纠正；新增 4 用例守卫测试。
2. **验证证据**：design:8:check 22/22、typecheck/lint:design:strict/设计系统单测 153/153、axe 14/14、路由渲染 3/3、三类负向测试均正确 FAIL；重跑生成器实现生成同源。
3. **8 份报告**：本报告 + 清理/迁移/视觉回归/退役/合规/遗留/HEAD 证据。

## 3. 关键未达标项（阻塞全项目合规）

1. **F 全量视觉回归**：理论 790 组合，实际 44 基线，覆盖约 5.6%；26 组合实跑 6 FAIL（C/D 类）；dark、3 个新视口、57+ 路由 BLOCKED；未自动更新基线。
2. **并发 WIP 导致 3 个门禁 FAIL**：格式检查（并发新增测试文件）、前端单测（渠道权限 1 例）、安全扫描（`controller/channel.go` 编译错误）——均非本任务改动，本任务未触碰。
3. **全量浏览器审计时点**：86/86 场景决策绑定旧 HEAD `110baf149`，当前 HEAD 未重跑。

## 4. 证据纪律声明

- 所有状态来自真实命令退出码，逐条落盘于 `UDS8-CURRENT-HEAD-EVIDENCE.json`。
- 未通过修改 JSON 状态、报告文字、测试断言或豁免规则制造 PASS。
- 4 类负向测试（DS7 导出、失效引用、旧生成器、无授权边界提及）均验证检查器正确 FAIL，证明检查器能识别真实违规而非仅"当前恰好通过"。
- 未自动更新视觉基线；未手改门禁保护字段；未覆盖并发 WIP；未提交/推送（本轮无授权）。

## 5. 若要达成 FULLY_VERIFIED 的后续条件

1. 在隔离栈固定服务配置（Passkey/榜单数据/公开页可见性）与数据种子后，补齐全部 79 路由 × 2 主题 × 5 视口基线（需基线审批），逐组合执行并分类处理差异。
2. 在当前稳定 HEAD 重跑全量浏览器 computed-style 审计（86 场景）并绑定该 HEAD。
3. 待并发会话完成后重跑格式/单测/安全扫描，清零 3 个 FAIL。
4. 由项目所有者决策是否统一组件双维度状态命名、是否退役 D 类受保护兼容字段（须新授权）。

以上四步完成且全绿后，方可重新评估全项目合规状态。

---

## 6. FINAL VERIFICATION 追加执行（2026-11-30 15:00–15:45 GMT+8）

用户将本阶段定义为「UDS8 FINAL VERIFICATION」，要求严格按 7 步顺序只补缺口。本节记录该轮执行，不改写上文历史结论。

### 6.1 七步执行结果

| 步骤 | 结果 | 证据 |
|---|---|---|
| 1 固定环境 | 完成 | 用户选择「继续并复验」处理并发会话冲突；HEAD 持续前进，逐命令记录执行时刻 HEAD |
| 2 三项门禁 FAIL | 2 项已修复 + 1 项隔离复验 | format/security 已 PASS；vitest 2 失败隔离重跑 8/8 PASS（资源争抢假 FAIL）；Go `TestUterRouteCreateFlow_StepByStep` 仍 FAIL，归属并发会话 UterRoute 渠道功能开发，非 UDS8 范围，BLOCKED |
| 3 补齐视觉基线矩阵 | 部分完成（缺口显式化） | 新增 `UDS8-VISUAL-COVERAGE-MATRIX.json`：100 唯一路径（80 静态/20 参数化·OAuth）、理论 800 组合、**有基线仅 68、缺基线 732、N/A 20**；公开页实跑 20/26 PASS |
| 4 处理 6 个视觉失败 | 归因完成，未改基线 | pricing/rankings = `HeaderNavModules.requireAuth=true` 配置差异；sign-in = Passkey `available` 动态；隔离副本固定配置为 false 后页正常渲染但模型数据空 → 全属 C 类；禁止自动接受差异，未改基线/生产 |
| 5 当前 HEAD 全量重验 | 完成 | design:8:check 22/22、typecheck EXIT 0、axe 13/14→修复后 pricing PASS、公开页视觉 20/26 PASS |
| 6 重新生成证据 | 完成 | `UDS8-CURRENT-HEAD-EVIDENCE.json` 追加 `final_verification` 段，绑定执行 HEAD；历史用户签名保留 |
| 7 最终判定 | PARTIALLY_VERIFIED | 见 6.3 |

### 6.2 本轮真实修复的缺陷

1. **pricing 页 serious 无障碍违规**（新发现并修复）：排序按钮 `aria-label`（英文方向描述）未包含可见文本（中文 label），违反 WCAG 2.5.3 / axe `label-content-name-mismatch`。修复 `web/src/features/pricing/components/pricing-toolbar.tsx`：仅当 ariaLabel 未含可见 label 时补前缀，保留英文测试断言。验证：`pricing-controls.test.tsx` 14/14 PASS；隔离栈 pricing 单页 axe 1 passed。该修复已进入 HEAD。
2. **视觉覆盖缺口显式化**：新增只读报告脚本 `web/scripts/uds8-visual-matrix-report.mjs`，禁止把缺基线算 PASS。

### 6.3 最终判定（不变）

**整体状态仍为 PARTIALLY_VERIFIED，不转 FULLY_VERIFIED。** 依据：
- F 全量视觉回归未达标：800 组合仅 68 有基线（8.5%），732 缺基线；按用户「禁止自动接受差异」红线，无法自动补齐到全绿。
- J 质量门禁未全绿：Go 1 个失败属并发会话业务功能开发中间态（BLOCKED，非本任务范围）。
- 已修复项：format/security/vitest 假 FAIL/pricing a11y 均已闭环且有真实证据。

### 6.4 达成 FULLY_VERIFIED 的剩余条件（更新）

1. 732 个缺基线组合需按审批规则逐批人工审阅并冻结（无法自动化，需用户/owner 决策）。
2. 动态页（pricing/rankings/sign-in）需在固定数据种子的隔离栈中重录基线（模型目录、Passkey 方法、榜单数据）。
3. 并发会话 UterRoute 渠道功能完成后，重跑 `make test` 清零 `TestUterRouteCreateFlow_StepByStep`。
4. 上述完成且在同一稳定 HEAD 全绿后，方可重新评估全项目合规。
