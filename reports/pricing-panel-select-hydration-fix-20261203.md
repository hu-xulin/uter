# 渠道定价面板 / 大模型同步回显缺陷根因修复报告

日期：2026-12-03　状态：FULLY_VERIFIED（代码与测试层；未部署）

## 一、结论

两张截图反馈的"手动选了却不回显"属于**同一类确定性缺陷**：服务端查询在用户已经完成编辑之后才返回时，组件无条件用服务端数据覆盖本地表单状态。修复后，用户编辑始终优先，服务端数据仅在无本地编辑时 adoption。

## 二、真实复现证据

用可控 gate 延迟服务端查询，在用户完成选择后放行（测试内实测输出）：

| 位置 | 用户操作后 | 服务端数据到达后（修复前） |
|---|---|---|
| 批量定价 | `Channel price / Discount / 0.3` | `Official price / Fixed multiplier / 0.42` |
| 大模型同步 | `Keep manually selected models` | `Keep in sync with upstream` |

现有 6 项批量定价持久化测试全部通过，但只断言输入框 `value`，从未断言两个 `Select` 的 label，构成长期覆盖盲区。

## 三、根因与修复

### 1. `web/src/features/channels/components/channel-pricing-panel.tsx`

- **根因**：hydrate effect 中 `form.reset(normalizeConfig(saved))` 无条件执行。查询晚到或 refetch 时，把 `basis`/`mode`/`value` 全部打回服务端旧值。
- **修复**：订阅 `form.formState.isDirty`，仅在表单干净时 reset；脏表单保留，由已存在的 auto-save 写入并把 query cache 同步为新基线。不改变 `lastHydratedChannelRef` 的每渠道一次语义。

### 2. `web/src/features/channels/components/channel-pricing-schedule-section.tsx`

- **根因**：渲染期 `if (prevScheduleData !== scheduleQuery.data)` 分支无条件 `setSchedule` / `setOfficialInterval` / `setChannelInterval`，refetch 会重复覆盖。
- **修复**：新增 `userEditedRef` 与 `lastChannelIdRef`；开关、模型同步下拉、两个间隔输入的 handler 全部置位；数据 adoption 仅在无本地编辑时执行；切换渠道重置标记。

## 四、举一反三：管理页面横向排查

| 排查对象 | 模式 | 结论 |
|---|---|---|
| `channel-mutate-drawer.tsx` | query.data → `form.reset` | 已有 `loadedForm.current.snapshot` 快照守卫，保留未保存输入，无风险 |
| `vendor-mutate-dialog.tsx` | query.data → `form.reset` | 已有 `loadedKey` 守卫；且查询未完成时仅渲染 LoadingState，表单不可交互 |
| `model-mutate-drawer.tsx` | query.data → `form.reset` | 同上，双重保护 |
| 全库 `||` 默认值扫描 | `value={x \|\| default}` | 命中项均为展示层空值兜底（日志统计、筛选框），非表单回显，无确定缺陷，未做无依据改动 |
| `Select` items/value 绑定 | label 派生与类型一致性 | 已有 `select-localized-value.test.tsx` 覆盖；批量定价传显式 items，模型同步用自定义 SelectValue，均正常 |

修复范围限定为两处有精确复现证据的组件，未扩大改动面。

## 五、回归守卫（新增 3 项）

- `batch-pricing-persistence.test.tsx`
  1. 服务端配置晚于用户编辑返回时，basis/mode/value 均不被 hydration 覆盖。
  2. 选择渠道价/折扣并输入 0.3 后 Apply，重开时三项均回显用户值。
- `channel-pricing-schedule-section.test.tsx`
  3. 模型同步在服务端查询晚于用户选择返回时保留用户选择。

## 六、门禁证据

| 命令 | 结果 |
|---|---|
| `bun run typecheck`（`tsgo -b`） | PASS，无错误输出 |
| `node scripts/format-with-protected-headers.mjs --check` | exit 0 |
| `vitest run <两组件测试>` | 2 文件 / 32 测试 PASS |
| `vitest run src/features/channels src/features/pricing` | 128 文件 / 1340 测试：1339 PASS，1 flaky |
| 失败项单独重跑 `channel-configuration.test.tsx -t 'an operator without sensitive write permission'` | PASS（128 workers 并发瞬时失败，与本修复无关） |

说明：直接调用 `prettier --check` 会报 4 文件 warn，原因是项目未使用 prettier 默认配置；项目实际格式化入口为 `format-with-protected-headers.mjs`，其 `--check` 通过。

## 七、纪律与交付

- 并发会话 WIP（2036 项，含 `model/token_cache.go` 01:04 白名单 MAC 修复）全程未混入、未覆盖；本次只改 2 个业务文件 + 2 个测试文件。
- 未重建二进制、未重启服务（部署操作需逐次授权）；工作区改动未 commit / 未 push。
- 文件：`web/src/features/channels/components/channel-pricing-panel.tsx`、`web/src/features/channels/components/channel-pricing-schedule-section.tsx` 及对应两个 `__tests__` 文件。
