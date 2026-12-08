# Claude-Basic 渠道编辑全流程端到端验证报告

- 日期：2026-12-08
- 目标渠道：Claude-Basic（渠道 ID `1474`，类型 `优特-Claude 类型 #66`，分组 `Claude Code · 经济（不稳定）` / 上游 `Claude-kiro`，分组倍率 `0.9`）
- 验证方式：独立 Playwright Chromium 实例登录 `localhost:3000`，逐步模拟人工点击；测试脚本均放在 `/tmp`，不进入仓库
- 总体状态：`PARTIALLY_VERIFIED`。人工编辑、模型增减、五维价格、规则切换、更新落库、反复手动触发与 3 分钟自动调度均已验证；更长期的连续运行以及「折扣加点」规则类型未完成端到端验证

## 1. 交付逐项状态

| 编号 | 项目 | 状态 | 证据摘要 |
|---|---|---|---|
| 1 | 浏览器登录并定位 Claude-Basic | `FULLY_VERIFIED` | 独立浏览器登录成功，筛选后表格视图定位渠道 ID `1474` |
| 2 | 六步编辑向导与异常边界 | `PARTIALLY_VERIFIED` | 六步 tab 完整；步骤 1 清空名称仍可点下一步，但提交层 `z.string().min(1)` 兜底，未作为阻塞缺陷；其他边界按步骤覆盖 |
| 3 | 完整获取上游模型与模型增减 | `FULLY_VERIFIED` | 上游显示已获取 10 个模型，与已选 10 个一致；少选 1 个后价格行 10→9，重新勾选恢复 10，无多余/遗漏 |
| 4 | 五维价格与折扣角标 | `FULLY_VERIFIED` | 六个表头齐全；示例 `claude-haiku-4-5`：官网/优特官方价 `$1.0000 / $5.0000`，渠道原始价 `$0.1543 / $0.7713`，渠道销售价 `$0.1388 / $0.6941`，折扣 `1.39折 / 1.39折`，符合分组倍率 `0.9` |
| 5 | 配置规则与价格重算 | `PARTIALLY_VERIFIED` | 固定倍率 `0.3 → 0.5 → 0.3` 已落库并验证；优特价 `$0.5 / $2.5`、折扣 `-50%`；「折扣加点」等其他规则类型未执行 |
| 6 | 点击更新渠道后复核 | `FULLY_VERIFIED` | toast `渠道更新成功`，抽屉关闭；重开后规则仍为 `0.3`，价格维度齐全，角标正确 |
| 7 | 缩短自动更新间隔与边界值 | `FULLY_VERIFIED` | `10/10 → 1/1` 并随渠道保存成功；`0` 合法（后端回落默认 10 分钟），`-1`、`abc`、`999999` 均禁用暂存按钮 |
| 8 | 反复启动自动更新与长稳准确性 | `PARTIALLY_VERIFIED` | 8 次触发：4 次成功完成，4 次返回 `uterapi upstream sync is already running` 互斥提示；每次价格六维稳定、无警告。1 分钟间隔下 3 分钟轮询观察到 2 次自动同步；更长期运行未覆盖 |
| 9 | 最终配置恢复 | `FULLY_VERIFIED` | 间隔恢复 `10/10`，规则恢复 `0.3`，10 个模型与价格行保持完整 |

## 2. 代码修复与根因

### 2.1 已修改文件

1. `web/src/features/channels/components/uterapi-price-preview.tsx`
   - 增加 `priceCatalogReady` 门禁：只有 React Query 查询成功且非加载中，才计算 `missingPriceCount`。
   - 修复加载期间把全部已选模型误判为「无可用价格」的错误警告。
2. `web/src/features/channels/components/__tests__/uterapi-price-preview.test.tsx`
   - 新增回归测试「目录预览加载期间不把全部选中模型误报为无价」。
   - 模拟接口延迟返回，断言 loading 期间与数据就绪后均不出现错误警告。

关键代码：

```tsx
const priceCatalogReady = !query.isFetching && !query.isError && query.data?.data != null
const selectedNames = new Set(
  (models ?? []).map((name) => String(name).trim()).filter(Boolean)
)
const missingPriceCount = priceCatalogReady
  ? [...selectedNames].filter(
      (name) => !items.some((row) => row.model_name === name)
    ).length
  : 0
```

### 2.2 根因链

1. 编辑器打开时目录价格查询处于 `isFetching` 状态，`items` 为空。
2. 旧逻辑仍按空 `items` 计算 `missingPriceCount`，把 10 个已选模型全部算作缺价。
3. 页面在 300ms、1000ms、2500ms 持续显示错误警告，约 5 秒数据返回后才消失。
4. 修复后警告计算与 body 渲染使用同一数据就绪门禁。

### 2.3 同类排查

- 全仓检索 `missingPriceCount`、`selectedNames`、`without a price` / `无可用价格`，仅此一处使用空结果直接计算缺价警告，无遗漏实例。
- 未修改或删除任何既有测试与断言。

## 3. 浏览器端到端证据

### 3.1 模型与价格

- 上游模型数：10；已选模型数：10；价格行数：10。
- 少选 `claude-haiku-4-5`：价格行 10→9，精确移除该模型。
- 重新勾选：价格行恢复 10，无重复、无遗漏。
- 价格行示例：`claude-haiku-4-5`、`claude-haiku-4-5-20251001`、`claude-haiku-5-5`、`claude-opus-4-6` 等均具备完整六列。
- 配置规则读回：`优特官方价 / UTER_OFFICIAL_PRICE / multiply / 0.3`。

### 3.2 自动更新反复触发

脚本：`/tmp/uter-auto-stress.cjs`

- 间隔改为 `1/1` 并点击「更新渠道」后，重新打开仍为 `1/1`，说明节奏已落库。
- 8 次触发结果：
  - 第 4～7 次返回 `success=true`，`written=0`、`repriced=0`、`reviews=0`、`changes=0`，表示无价格变化但流程完整结束；
  - 第 1、2、3、8 次返回 `success=false`、`message=uterapi upstream sync is already running`，说明全局同步锁互斥生效，未产生重复写入；
  - 第 3 次期间观察到同步时间与价格版本更新，属于先前运行中的同步完成。
- 每次触发后读取价格页：六个表头齐全、10 个价格行、示例价格与角标保持不变、`warnings=[]`。
- 边界值：
  - `0/0`：可暂存；源码 `EffectiveIntervals()` 将 `<=0` 回落为默认 10 分钟，属既定设计。
  - `-1/-1`、`abc/abc`、`999999/999999`：暂存按钮禁用，无法写入。
- 编辑态「立即更新」按钮禁用并提示需先保存渠道；该行为由 `edit-wizard-strict-save.test.tsx` 明确锁定，属设计约束，未修改。反复触发使用已登录浏览器会话中的认证令牌调用同一后端端点。

### 3.3 自动调度长稳观察

脚本：`/tmp/uter-auto-longwait.cjs`

- 设置 `1/1` 并保存后，每 30 秒轮询一次，共 3 分钟：
  - 前两次轮询同步时间保持 `10:34:12 AM`；
  - 第 3 次轮询变为 `10:38:49 AM`，价格版本变化；
  - 第 4 次轮询变为 `10:39:49 AM`，价格版本再次变化；
  - 后两次保持稳定，无失败文案。
- 结论：1 分钟间隔下后端每分钟任务按期触发，连续两次自动同步均成功；首次延迟与全局同步锁/水位推进一致，不是漏调度。
- 最终恢复为 `10/10`，重新打开确认已落库。

## 4. 命令与退出码

| 命令 | 结果 |
|---|---|
| `node /tmp/uter-auto-stress.cjs` | 退出码 `0`，输出 `/tmp/uter-auto-stress-result.json` |
| `node /tmp/uter-auto-longwait.cjs` | 退出码 `0`，输出 `/tmp/uter-auto-longwait-result.json` |
| `node /tmp/uter-price5.cjs` | 退出码 `0`，价格六维与 10 行完整、`warnings=[]` |
| `node /tmp/uter-rule.cjs` | 退出码 `0`，规则读回 `0.3` |
| `npx vitest run src/features/channels/components/__tests__/uterapi-price-preview.test.tsx` | `12 passed` |
| `npx vitest run src/features/pricing src/features/channels` | `158 files / 1824 tests passed` |
| `npx tsgo -b --force` | 退出码 `0` |
| `bun run lint` | 通过；七语言静态键与登记键齐全，0 warning / 0 error |
| `./rebuild-all.sh --no-cs` | 构建成功，版本 `v1.10.55`；`localhost:3000` HTTP 200 |

## 5. 回归门禁

- 价格相关：`model/pricing_channel_view_test.go`、`controller/pricing_source_test.go`、`web/src/features/pricing/lib/price.ts` 相关测试、`npx vitest run src/features/pricing src/features/channels` 均通过。
- 前端类型：`npx tsgo -b --force` 通过。
- 国际化：本次未新增用户可见文案；已有警告 key 在 `en/zh/zh-TW/fr/ru/ja/vi` 七语言均存在，`bun run lint` 与 i18n 检查通过。
- 静态守卫：未删除测试、未放宽断言、未绕过质量门禁。

## 6. 未解决项与风险

1. 「折扣加点」等非固定倍率规则未做端到端落库验证；当前仅固定倍率 `0.3 ↔ 0.5` 已完整验证。
2. 自动更新只观察了 3 分钟连续运行，未做跨天/跨周的长期运营验证；状态保留 `PARTIALLY_VERIFIED`。
3. 多会话共享浏览器会抢占页面与登录态，本次全部测试使用独立 Chromium 实例规避；该环境风险仍存在。
4. 工作区存在其他并发会话改动（含 `.uap/`、部分 `service/` 文件）。本次只改了上述两个前端文件，未执行提交、未使用 `git add -A`。
5. `VERSION` 因授权重建被构建脚本更新；未手工修改业务代码以外的并发文件。

## 7. 配置最终状态

- 自动更新间隔：`10` / `10` 分钟。
- 自动刷新：启用。
- 大模型同步：`跟上游渠道保持一致`。
- 定价规则：`优特官方价 × 0.3`。
- 已选模型：10 个；价格行：10 行。
- 价格维度：官网官方价、优特官方价、渠道原始价、渠道销售价、折扣比例、计费表达式全部齐全。
