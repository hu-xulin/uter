# UDS3 兼容边界退役报告（Phase 7）

> 执行时间：2026-11-30 13:45–13:55 GMT+8 · 分支 `main`
> 基线 HEAD：`073e7d2c6…`；最终观测 HEAD：`684e0affa…`
> 用户授权：对此前已授权的 UDS3 兼容边界继续完成消费者迁移与退役验证（明确授权）。

## 1. 结论

**FULLY_VERIFIED（A/B/C 类退役成果在当前 HEAD 存续）**。D 类（ADR-0002 保护的生成器合规状态字段）按授权边界保留，未删除、未篡改。

## 2. 授权范围四分类（按用户要求区分 A/B/C/D）

| 类别 | 内容 | 处置 |
|---|---|---|
| A 已授权退役的兼容实现 | CM-06 输入框边框历史值、font-sans/font-manrope 别名、173 组 computed-style 例外 | 已在旧 HEAD `fa5e1d5` 执行（RETIREMENT=EXECUTED），本次在当前 HEAD 验证存续 |
| B 无有效消费者的旧代码 | DS7_* 导出符号（web/src 零消费者） | 本次 Phase 1 已重命名为 DS8_*，生成产物 DS7 残留 0（见清理报告）|
| C 仍有消费者但属授权迁移范围 | 无新增项 | — |
| D ADR-0002 保护但未授权退役 | 生成器 `build.mjs` 的合规状态字段（Phase 6 NOT_STARTED / accepted=false / 38 模块 IMPLEMENTED·PARTIAL）| **保留**，未触碰 |

## 3. A 类退役现状核验（源码层）

| 项 | 核验结果 |
|---|---|
| `theme.css` 的 `font-sans`/`font-manrope` 别名 | 无定义；仅剩 1 处注释说明"aliases were retired"，符合退役 |
| CM-06 `--input` 历史硬编码值（#d1d5e5/#45465f）| 无残留；当前走 `--ds-color-border-input` |
| 173 组例外 | `decision-execution.json` totals：`UDS8_ADOPTED=173`、`REGISTERED_EXCEPTION=0`、`FIXED=1`、`PARTIAL_FIX=1` |
| `EXCEPTION-REGISTRY.json` EX-005 | `RESOLVED` |
| 退役守卫测试 | `bunx vitest run src/design-system/__tests__/uds8-retirement-execution.test.ts` EXIT=0，8/8 PASS |

## 4. B 类（DS7 符号）退役

Phase 1 已把生成器与生成产物的 DS7_* 五个导出统一为 DS8_*，并新增负向守卫：C06/C20 对 DS7 导出 fail-closed（负向注入测试 EXIT=1 正确拦截）。详见 `UDS8-FULL-PROJECT-CLEANUP-REPORT.md`。

## 5. 验证证据

| 命令 | 退出码 | 结果 |
|---|---|---|
| `bunx vitest run src/design-system/__tests__/uds8-retirement-execution.test.ts` | 0 | 8/8 PASS |
| `bun run design:8:check` | 0 | C20 扫 3489 文件，DS7/旧版引用 0 |
| `grep font-sans\|font-manrope\|--input: #d1d5e5` theme.css | — | 无有效别名定义 |

## 6. 未覆盖 / 风险

- 退役执行证据 `UDS8-RETIREMENT-EXECUTION-EVIDENCE.md` 绑定旧 HEAD `fa5e1d5`（用户手写签名亦绑该 HEAD，相差数百提交）；本次在当前 HEAD 验证退役成果存续，但不等同于对当前 HEAD 重新签名。
- 未删除任何 D 类受保护代码；如需退役 D 类须单独授权且不得手改门禁状态字段。

## 7. 结论口径

Phase 7 = **FULLY_VERIFIED**（范围 A/B/C 已退役且当前 HEAD 验证存续；D 按授权边界保护）。
