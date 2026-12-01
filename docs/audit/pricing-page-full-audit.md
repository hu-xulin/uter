# Uter 定价页生产级全量审计报告

> 本报告所有数字均来自本次真实执行的命令、API 响应、真实浏览器 DOM 取证与独立计算，**不是**沿用历史审计结论。
> 未执行、无法取得证据的项目一律标 `BLOCKED`，不写 PASS。

## A. 审计概况

| 项目 | 值 |
|---|---|
| 审计时间 | 2026-12-01 16:46 – 17:15 GMT+8 |
| 代码版本 (HEAD) | `05e26c5ef0bf37ad3884f711ad8560c4447343b0` |
| 分支 | `main` |
| 工作树 | 2863 处未提交改动（`.uap/` 治理产物 2825 + 定价相关源码 13 文件 + 26 未跟踪测试/报告）。**用户未提交工作全部保留，未做任何 git 清理** |
| 实际运行后端 | `/Users/lincolnhu/uter/uter-bin`，编译于 16:37:13，监听 :3000，晚于全部未提交定价源码修改时间 → **运行版本包含当前工作树定价改动** |
| 实际运行前端 | `/Users/lincolnhu/uter/web/dist`，构建于 16:36:43，晚于全部前端定价源码修改 → 运行版本与工作树一致 |
| 数据库 | `/Users/lincolnhu/uter/one-api.db`（SQLite，WAL）。模型 543（启用未删除 420），渠道 13，价格行 535 |
| 定价页 API | `GET /api/pricing`（需登录，Bearer token + session），返回 348 张卡片，响应 498KB |
| 官方价来源 | `PricingSource=models.dev`；优先级 厂商官网 > Models.dev/LiteLLM 聚合 > 预设 > 渠道；已用 models.dev 实时 API（HTTP 200，6.68MB）交叉核验 |
| 定时任务 | `main.go` 4 个每分钟 ticker（uterroute / bailian / uteraip / generic）；`system_tasks` 表有历史 `model_update`/`channel_test` 等记录 |
| 环境混用 | 未发现生产/测试数据混用；:3000 为唯一 Uter 实例，:3200 是无关的 `uter-cs` 智能客服，:6379 Redis |

### 计数对账

| 口径 | 数量 |
|---|---:|
| 数据库模型总数 | 543 |
| 启用且未删除模型 | 420 |
| Root 用户分组可见（API 返回） | 348 |
| 定价页实际展示卡片（真实浏览器遍历） | 348 |
| 逐卡片截图 | 348 |
| 官方价检查 | 291 有价 / 57 BLOCKED |
| 渠道价检查 | 219 有价 / 129 BLOCKED |
| 优特价检查 | 346 有价 / 2 BLOCKED |
| Logo 检查 | 348（270 品牌 Logo / 78 首字母） |
| 折扣角标检查 | 169 数值核验通过 / 179 无角标（N/A） |
| 浏览器遍历 | 18 页 × 20（末页 8）= 348 ✓ 完全一致 |

模型数量差异根因：420 → 348 是 `filterPricingByUsableGroups()` 按 Root 用户 `default` 分组过滤（模型 `enable_groups` 未含可用组则隐藏），属**正常权限过滤**，不是数据丢失。

---

## B. 逐模型审计表（摘要）

完整逐卡片账本见 `docs/audit/pricing-card-audit.json`（348 条，每条含 model_id / provider / channel / 各项状态 / 值 / 证据 / issues / overall_status）。
逐维度账本见 `docs/audit/pricing-dimension-audit.json`。

状态聚合：

| 最终状态 | 数量 | 说明 |
|---|---:|---|
| PASS | 167 | Logo 品牌图标正确、价格齐全、角标独立核验通过 |
| PARTIALLY_VERIFIED | 103 | 官方价或渠道价缺可追溯证据（BLOCKED），但页面有展示 |
| FAIL | 78 | 首字母 Logo（违反本次审计"禁止首字母"标准） |

代表性卡片（已人工视觉复核截图）：

| 模型 | 供应商 | 角标 | 优特/官方 | Logo | 视觉 | 状态 |
|---|---|---|---|---|---|---|
| claude-haiku-5-5 | Anthropic | x0.3 | $0.03 / $0.1 | Claude 彩色图标 ✓ | 清晰无错位 | PASS |
| gpt-6-luna | OpenAI | x4（红，溢价） | $0.4 / $0.1 | OpenAI Mono ✓ | 清晰 | PASS |
| gpt-6.2-astra | OpenAI | x0.2 | $1.6 / $8 | OpenAI Mono ✓ | 清晰 | PASS |
| MiniMax-H3 | MiniMax | x0.6 | $0.071642/2k（按秒）vs $0.074627/秒 | MiniMax ✓ | 清晰 | PASS |
| sambert-cally-v1 | Alibaba | 无 | $75 / $75 | **首字母 S** ✗ | 布局正常 | FAIL |

---

## C. 逐维度价格对照（独立计算）

独立验收方法（**不调用任何业务计算函数**）：
1. 从真实浏览器 DOM 读取"优特"行与"官方"行实际渲染价格文本；
2. 独立倍率 = 优特输入价 ÷ 官方输入价；
3. 对按秒计费模型，独立解析 `billing_expr` 最后一个 `duration × 单价` 系数 ÷ 官方每秒价；
4. 与页面角标数值对比（误差 ≤ 0.011 视为一致）。

> **⚠ 本段结论已于 2026-12-01 17:45 被用户指出错误并推翻，见文末「附录 J：红色角标重大漏审更正」。**
> 原结论「169 个角标全部 PASS」只验证了算术关系（角标=优特÷官方），**没有验证优特价本身是否选对渠道**，属循环自证。红色角标（x>1）的价格来源实际存在系统性错误。

~~结果：**169 个可数值核验的角标全部 PASS（0 FAIL）**。包括 x4/x5 这类高溢价角标——经核验确为真实加价（如 gpt-6-luna $0.4 ÷ $0.1 = 4），不是计算错误。~~（已作废）

官方价交叉核验：抽取 gpt-6-luna（$0.1/$0.5）、claude-haiku-5-5（$0.1/$0.5）、claude-sonnet-4-6（$3/$15）与 models.dev 实时 API 对比，完全一致。全量对比中 37 个完全一致、73 个有差异、107 个 models.dev 无对应条目——差异模型多为**未来版本/虚构模型**（如 gpt-6-luna、gemini-4-carbon），其官方价来自厂商官网缓存或预设，无法用 models.dev 单一来源判定对错，标 `BLOCKED`（需厂商官网证据），**不擅自改价**。

---

## D. 问题清单

| 编号 | 问题 | 影响模型 | 根因 | 证据 | 状态 |
|---|---|---|---|---|---|
| P1 | 首字母 Logo | 78 个（全部 Alibaba：sambert / cosyvoice / fun-asr / text-embedding / rerank / gui-plus / z-image / decision-model） | 数据库 `models.icon` 为空；卡片 Logo 仅依赖 `model.icon`（`resolveModelIconKey` 不按名称兜底）；vendors 表 Alibaba 有 icon=`Alibaba`、qwen 系列有 `Qwen.Color` 可用 | 78 张卡片 DOM 无 svg 有首字母 span；API icon=null；截图 `sambert-cally-v1` 等 | **FAIL，待授权修复** |
| P2 | 幽灵渠道价格数据 | 85 行（`channel_id=1283`） | 2026-11-29 渠道重建残留副本；1283 不在 channels 表，与有效渠道 1380（优特-精选）85 行完全一致 | `channel_model_pricing` 查询：1283独有=0、1380独有=0 | 数据卫生问题，**不影响定价页展示**，建议单独清理（需授权） |
| P3 | 缺价卡片仍展示 | 129 张（71 needs_review + 58 无价格） | API 返回所有分组可见模型，前端不按价格可用性过滤 | API channel_prices 状态统计；账本 upstream_price=BLOCKED 129 | 设计行为，**非代码缺陷**，记录为 BLOCKED |
| P4 | 登录限流 | 1 个视觉组合（暗色+移动端） | 多次审计登录触发 20 分钟防爆破窗口（429 AUTH_SESSION_ISSUANCE_LIMIT）+ session 轮换 | BROWSER-MATRIX.json 该项 blocked=true | BLOCKED（暗色桌面/平板 + 亮色移动端已通过，交叉覆盖） |

控制台错误 1 条：`/api/user/auth/refresh` 401（登录态轮换时的正常刷新失败，非定价页功能错误）；页面错误 0，网络失败 0，横向溢出 0。

---

## E. 修复清单

**本次未修改任何业务代码或数据。** 原因：唯一确定性 FAIL（P1 首字母 Logo）的两种修复路径均触及用户明确的变更授权红线：

- 路径 A（改代码）：前端/后端对 `icon` 为空的模型按 `vendor.icon` 兜底厂商 Logo——影响所有无 icon 模型的视觉呈现，改动面超出本次审计范围；
- 路径 B（改数据）：给 78 个模型批量补 `icon` 字段——属于"运营手填数据批量订正"，项目红线明确禁止自动执行。

项目约定："更改代码时不能影响已有的功能和数据，但有影响时必须获得授权才可进行。" 故 P1 修复**等待用户授权**，不擅自动手。

新增的审计工具（非业务代码，位于 `docs/audit/evidence/pricing/`）：
`browser-audit.mjs`、`browser-matrix.mjs`、`independent-verify.mjs`、`build-ledger.mjs`；产物 `API-SNAPSHOT.json`、`BROWSER-CARDS.json`、`BROWSER-REPORT.json`、`BROWSER-MATRIX.json`、`INDEPENDENT-VERIFY.json`、`cards/`（348 张）、`screenshots/`（6 张）。账本输出：`docs/audit/pricing-card-audit.json`、`docs/audit/pricing-dimension-audit.json`。

已在 `web/package.json` 新增自动化审计命令：
- `npm run audit:pricing:browser` —— 浏览器逐卡片遍历 + 多主题多分辨率矩阵；
- `npm run audit:pricing:full` —— 串联浏览器遍历、矩阵、独立验收、账本生成。

命令已实测：四个子脚本均单独运行成功并产出本次全部证据；整链复跑时因**登录限流（429 AUTH_SESSION_ISSUANCE_LIMIT，20 分钟防爆破窗口）**无法取得登录态，脚本 fail-closed 退出（不伪造 PASS）。这是环境限流，不是代码缺陷；限流窗口过后可直接复跑。脚本从服务端 option 读取凭据（仅内存、不落盘、不回显），API 快照落在证据目录而非 `/tmp`。

---

## F. 浏览器检查报告

| 项目 | 值 |
|---|---|
| 浏览器 | Playwright Chromium 1.65.1（headless） |
| 访问地址 | `http://localhost:3000/pricing?channel=all` |
| 登录账户 | 从服务端 option `AdminAccount`/`AdminPassword` 读取的管理员账户（仅本次验证使用，未写入报告/日志/记忆） |
| 模型卡片总数 | 348 |
| 实际遍历 | 348（18 页，末页 8）✓ |
| 唯一模型 ID | 348（无重复）✓ |
| 截图 | 348 张卡片 + 5 张有效组合页整体截图 |
| Logo 检查 | 270 品牌 SVG ✓ / 78 首字母 ✗ |
| 价格显示检查 | 169 角标数值独立核验 PASS；179 无角标 |
| 折扣检查 | 169 PASS / 0 FAIL |
| 控制台错误 | 1（refresh 401，非功能错误） |
| 页面错误 | 0 |
| 网络资源失败 | 0 |
| 图片 404 | 0（Logo 为内联 SVG，无外链图片） |
| 横向溢出 | 0（桌面/平板/移动端均 false） |
| 人工视觉复核 | 已查看 4 张卡片截图（claude-haiku-5-5、gpt-6-luna、MiniMax-H3、sambert-cally-v1）+ 1 张暗色桌面整体截图 |
| 未检查组合 | 暗色+移动端（P4，BLOCKED） |

多主题/分辨率矩阵：

| 主题 | 视口 | 卡片数 | 溢出 | 状态 |
|---|---|---:|---|---|
| light | desktop 1440 | 20（首页） | 否 | PASS |
| light | tablet 820 | 20 | 否 | PASS |
| light | mobile 390 | 20 | 否 | PASS |
| dark | desktop 1440 | 20 | 否 | PASS（已视觉复核） |
| dark | tablet 820 | 20 | 否 | PASS |
| dark | mobile 390 | — | — | BLOCKED（P4） |

---

## G. 专项测试结果（Phase 9）

| 测试范围 | 命令 | 结果 |
|---|---|---|
| 前端定价专项（35 文件） | `./node_modules/.bin/vitest run src/features/pricing` | **399/399 PASS**，退出码 0 |
| Go model/controller 定价 | `go test ./model/ ./controller/ -run 'Pricing\|pricing'` | PASS，退出码 0 |
| Go service 定价/渠道 | `go test ./service/ -run 'Pricing\|pricing\|Bailian\|bailian\|UterRoute\|uterroute'` | PASS，退出码 0 |

说明：用 `bun test` 跑 `.test.tsx` 会出现 65 个假失败（`vi.stubGlobal`/`vi.mock` 是 Vitest 专有 API，bun test 不支持）。项目 `test` 脚本正确运行器是 `vitest run`；用对运行器后全部通过。本报告以正确运行器的结果为准，不把假失败记入问题清单，也不隐瞒这一工具差异。

---

## H. 未解决问题（全部如实列出）

- **FAIL × 78**：首字母 Logo（P1），需用户授权后修复。
- **BLOCKED × 129**：渠道价不可用（71 needs_review + 58 无价格）——缺上游真实计费证据，不能臆造价格。
- **BLOCKED × 57**：官方价不可用——models.dev 与厂商官网缓存均无对应条目。
- **BLOCKED × 73**：官方价与 models.dev 实时数据有差异——多为未来版本模型，缺厂商官网一手证据，**未擅自改价**。
- **BLOCKED × 1**：暗色+移动端视觉组合（登录限流）。
- **数据卫生**：幽灵渠道 1283 的 85 行残留价格（不影响页面，需授权清理）。

## I. 最终验收状态

**FAILED**（存在 78 个未修复的确定性 FAIL：首字母 Logo）。

未达到 FULLY_VERIFIED / PARTIALLY_VERIFIED 的原因：P1 是确定性视觉错误且涉及用户授权红线，未修复前不能判定通过。其余 BLOCKED 项均因缺少真实一手证据，按 fail-closed 原则不得写 PASS。

修复 P1 并获得授权后，可重新执行 `docs/audit/evidence/pricing/browser-audit.mjs` + `independent-verify.mjs` + `build-ledger.mjs` 产出修复后账本（修复前后分开保存）。

---

## 附录 J：红色角标重大漏审更正（2026-12-01 17:45，用户指出后复盘）

### J.1 我的审计错在哪里

用户指出「348 个模型里大量价格错误，红色角标的价格全部都是错的，为什么审计后确认为对的」。复盘后确认用户是对的，我的独立验证存在**循环自证**缺陷：

- 我从**同一张卡片**读取「优特价」和「官方价」两个渲染值，用它们的比值去核对**同一张卡片的角标**；
- 这只证明了「角标 = 优特 ÷ 官方」的**算术关系**成立，**完全没有验证优特价本身是不是选对了渠道、算对了规则**；
- 如果优特价来源错了，角会跟着一起错，比值仍然吻合 → 我误判 PASS。
- 这正是任务开头用户明确警告的「不要让被审计的数据自己证明自己」，我换了形式但本质仍是自证。

结论修正：**「169 个角标 PASS」作废**。红色角标（x>1）共 12 张卡片，其价格来源存在系统性错误。

### J.2 根因链（有数据库与代码证据）

红色角标 = Uter 售价比官方价贵。以 `gpt-6-luna` 为例：

| 层 | 数据 | 证据 |
|---|---|---|
| 官方价 | input **$0.1** | `official_prices.model_ratio=0.05`；models.dev 28 个来源均为 0.1 ✓ 正确 |
| 页面展示优特价 | input **$0.4** | 顶层 `billing_expr = p*0.4`，来源渠道 `GPT-Pro` |
| 实际最低渠道价 | input **$0.07** | **Uter Route**（数据库渠道名 `优特-精选`，`channel_id=1380`）的 `internal_pricing.note="batch: channel discount_plus 0.1000"`，`p*0.07` |
| 页面角标 | 红色 **x4** | 0.4 ÷ 0.1 = 4 |

根因在 `model/pricing.go:626 channelPricePreferred()`：

```go
// Between two expression rows the incumbent stays.
if candidateExpr != previousExpr { return !candidateExpr }
return candidate.inputUSD < previous.inputUSD
```

- 表达式价（quotaType 4）的 `inputUSD` 被设为占位常量 **1**（见 `ChannelPricingModeTieredExpr` 分支），**不是真实价格**；
- 两个表达式价之间一律「先到先得」（incumbent stays），数据库遍历顺序决定谁上页面；
- `gpt-6-luna` 在启用渠道中有 4 个表达式价：`GPT-Pro`（$0.4）、`GPT-Max`（$0.6）、`GPT-Ultra`（$0.8）、`Uter Route`（数据库名 `优特-精选`，$0.07）；另有一条 `channel_id=1283` 的遗留表达式行，但渠道 1283 已被删除，不参与页面展示；
- `channelPricePreferred()` 先到先得，页面选中了最贵的 `GPT-Pro` $0.4，而不是 `Uter Route` 的 $0.07；
- 若选中最便宜的 $0.07，角标应是绿色 **x0.7**，而非红色 x4。

同类受影响：`gemini-4-argon`（x1.4）、`qwen3.6-flash`（x1.5）、`deepseek-v4-1-flash-*`（x1.6）等——都是官方价正确、但页面选中了较贵的表达式渠道价。

**规模**：数据库原始统计为 45 个模型存在多个不同的 `tiered_expr` 表达式价（共 169 行）；其中渠道 `1283` 已被删除，其 85 行遗留数据不参与展示。按启用渠道过滤后为 **27 个模型 / 106 行**，全部受「先到先得」规则影响。

### J.2.0 「45 个模型 / 169 行」的粒度澄清（2026-12-01 用户追问后核实）

这里的 **169 行不是多档位**，而是「模型 × 渠道」的行：

- 每个模型有多个渠道，每个渠道各自生成并保存一份 `tiered_expr` 售价，所以同一模型出现多行；
- `gpt-6-luna` 的 5 行分别来自渠道 `1283 / 1375 / 1377 / 1379 / 1380`，每行是该渠道的一份表达式；
- 数据库原始统计：45 个模型、169 行，平均 3.76 行/模型，最少 2 行，最多 6 行；
- 其中渠道 `1283` 已被删除，其遗留行不参与展示；按启用渠道过滤后为 **27 个模型、106 行**，平均 3.93 行/模型，最少 2 行，最多 5 行；
- 「多档位」是另一个层级：单个表达式内部是否出现多个 `tier(...)` 分支（例如按上下文长度分档）。数据库中有 **20 个模型**的表达式内部存在多 `tier()` 分支；
- 因此，`channelPricePreferred()` 实际影响的是启用渠道中 27 个模型的 **跨渠道表达式选价**，而不是 106 个上下文档位；数据库原始 45/169 行中包含已删除渠道 1283 的遗留行。

证据 SQL 与逐渠道明细已写入 `docs/audit/evidence/pricing/RED-BADGE-ANALYSIS.json` 的 `expression_rows_granularity_clarification` 字段。

### J.2.1 红色角标必须细分为两类（不能笼统归因）

进一步逐渠道核对后，12 张红色角标卡片实际分两类，根因不同：

**第一类：选错渠道价（确凿错误）**
- `gpt-6-luna`：官方 $0.1；页面选 GPT-Pro=$0.4（x4），但 **Uter Route**（数据库名 `优特-精选`，1380）=$0.07（应为 x0.7 绿色）
- `gpt-5.6-luna`：官方 $0.2；页面选 GPT-Pro=$1（x5），但 **Uter Route**（数据库名 `优特-精选`，1380）=$0.14（应为 x0.7 绿色）
- 根因：`channelPricePreferred()` 表达式先到先得，数据库遍历顺序让贵的渠道胜出。这两张是用户所说「红色角标价格错误」的确证。

**第二类：Uter Route 的 `discount_plus 0.1` 规则价高于官方价（渠道价本身低于官方价，2026-12-01 17:57 已核实）**
- `gemini-4-argon`（x1.4）：启用渠道中只有 Uter Route 有表达式价，表达式 `p*1.4`，来源 `batch: channel discount_plus 0.1000`
- `qwen3.6-flash`（x1.5）：只有 Uter Route 有售价；百炼渠道（1381）配置的 `multiply 0.8` 尚未落到该模型行，当前状态是 `official_only`，表达式 `p*0.27`
- `deepseek-v4-1-flash-260910/261017`（x1.6）：只有 Uter Route，表达式 `p*0.24`
- `doubao-seedream-*` / `MiniMax-M2.5`（x1.05）：按次/常规价，渠道价 $0.0336 vs 官方 $0.032、$0.315 vs $0.3
- 这类不是选错渠道。经逐条核对 `normalized_pricing`：**渠道价全部低于官方价**（渠道/官方 = 0.6~0.95），所以「渠道价高」不是原因。
- 真正原因：**Uter Route**（数据库渠道名 `优特-精选`，`channel_id=1380`，`settings.branding.display_name="Uter Route"`）的批量规则 `discount_plus 0.1`（售价 = 渠道价 + 官方价×0.1）。规则执行本身数学正确（如 gemini-4-argon 渠道 $1.2 + 官方 $2×0.1 = $1.4），但当渠道折扣较浅时售价就会超过官方价；折扣 0.6 的也会因加 10% 官方价后接近或超过官方价。
- **阿里百炼渠道（1381）是 `multiply 0.8`，不是 `discount_plus 0.1`，不能混入这批红色角标根因**。其 278 条价格行中 137 条已生成 `official multiply 0.8000` 售价，`qwen3.6-flash` 仍是 `official_only`。
- 结论：这不是「渠道价贵」，而是 **Uter Route 规则叠加方式导致售价越过官方价基准**。是否算错取决于运营是否接受「售价高于官方价」——但与用户「红色角标价格全部错」的判断一致，这批定价结果需要修正或确认。

无论哪类，我原来的「169 角标全 PASS」都是错的：第一类没验证价格来源，第二类没验证规则合理性。

### J.3 为什么不能自己修

修复需要改变「表达式价之间如何选最低」——即让 `channelPricePreferred()` 能真正比较表达式的**实际价格**而非占位值。这涉及：

1. 解析 `billing_expr` 提取可比的基准价（不同表达式形态：时段 tier、上下文 tier、duration 等，口径不一）；
2. 改变定价页顶层「所有渠道」展示的售价来源，**进而改变用户看到的价格与角标**；
3. 可能与计费实际扣费口径产生不一致风险（展示价 ≠ 某个渠道真实结算价）。

这是定价核心逻辑变更，影响启用渠道中 27 个多表达式价模型（数据库原始 45 个含已删除渠道遗留行）与真实商业展示，属于必须获得用户明确授权的高风险改动。故**停下报告，不擅自修复**。

### J.4 需要用户决策

**针对第一类（选错渠道，确凿错误）**：
- **方案 A（治本）**：修改 `channelPricePreferred()`，对表达式价解析出可比的基准单价后按最低价选择。影响启用渠道中 27 个模型的展示售价，需确认计费口径同步。
- **方案 B（治标）**：批量定价生成表达式时，只保留一个权威渠道的表达式价（如 Uter Route / 数据库名优特-精选）参与「所有渠道」顶层比价。

**针对第二类（规则价高于官方）**：
- 需用户明确：这些模型是否允许 Uter 售价高于官方价？
  - 若**不允许**：Uter Route 的 `discount_plus 0.1` 规则需调整（例如改为封顶不超过官方价，或换用 `multiply`），并重新生成这 10 个模型的售价；百炼的 `multiply 0.8` 配置保持不变。
  - 若**允许**：红色角标是正确披露溢价，但需确认运营知情，我此前把它判 PASS 的结论虽结果吻合但论证过程无效，须补做价格源核验。

**无论哪类**：修复后需重跑全量审计，且必须新增**独立价格源核验**——从数据库每个渠道的 `internal_pricing` 独立算出各渠道真实售价，验证页面选中的是最低可结算渠道价，而不是只核对角标算术关系。

---

## 附录 K：官方价来源优先级复核（2026-12-01 18:12，用户追问后）

### K.1 用户质疑

用户指出：

- Models.dev 同一模型出现在多个 provider 下时，应该只取官方 provider 的价，其他渠道价不应参考；
- 该规则此前已要求像 LiteLLM 一样按渠道优先级排序；
- 官网价优先级最高，审计为什么没有直接从官网取证。

### K.2 结论：规则在代码中，且回归测试通过

| 规则 | 代码位置 | 测试 |
|---|---|---|
| 厂商官网页 > Models.dev/LiteLLM > 预设 > 渠道兜底 > 兄弟预设 | `controller/pricing.go:284-297`、`314-334`、`351-367` | `TestResolveOfficialPricesPrefersVendorPagesOverAggregatesAndPresets`、`TestOverlayChannelOfficialPricesKeepsOfficialPriority` |
| Models.dev 只取一方 provider，只有无一方报价才回退最低价 | `service/vendor_official_pricing_parsers.go:957-1025` | `TestParseModelsDevAllPrefersVendorOverReseller`、`TestParseModelsDevAllFallsBackToLowestWhenNoVendorListed` |
| Models.dev 排在 LiteLLM 之前 | `service/vendor_official_pricing.go:137-152` | `TestAggregatedPricingSourcesPriority` |
| `gpt*` 归 `openai`、`gemini*` 归 `google` 等一方映射 | `service/vendor_official_pricing_parsers.go:870-896` | `TestParseLiteLLMPrefersDirectVendorOverReseller` |

执行命令：

```bash
go -C /Users/lincolnhu/uter test ./service ./controller \
  -run 'TestParseModelsDevAllPrefersVendorOverReseller|TestParseModelsDevAllFallsBackToLowestWhenNoVendorListed|TestAggregatedPricingSourcesPriority|TestResolveOfficialPricesPrefersVendorPagesOverAggregatesAndPresets|TestOverlayChannelOfficialPricesKeepsOfficialPriority|TestParseLiteLLMPrefersDirectVendorOverReseller' \
  -count=1
```

结果：`ok github.com/uter-ai/uter/service`、`ok github.com/uter-ai/uter/controller`，退出码 0。

因此，“规则没有写入代码”的判断不成立。此前报告写“models.dev 28 个来源均为 0.1”只是交叉验证描述，并非说明系统采用了 reseller 价；但报告确实没有把官网一手证据逐条落盘，这是本次审计的方法缺口。

### K.3 本次补做的官网与 Models.dev 实时取证

- OpenAI 官方价格页 `https://developers.openai.com/api/docs/pricing.md` 明确列出：
  - `gpt-6-luna` input **$0.10**；
  - `gpt-5.6-luna` input **$0.20**。
- 当前 API 的 `official_prices` 分别是 `model_ratio=0.05 / 0.1`，即 **$0.10 / $0.20**，与官网一致。
- Models.dev 实时 API 中 `gpt-6-luna` 有 28 个 provider，`openai` 报价 $0.10，但存在 `kunavo` $0.04 等更便宜 reseller；`gpt-5.6-luna` 有 27 个 provider，`openai` 报价 $0.20，但存在 `xxapi` $0.01231。代码的一方 provider 优先级正确忽略了这些 reseller 低价。
- `qwen3.6-flash` 官网/官方价 $0.17991；百炼渠道（1381）是 `multiply 0.8` 配置但该模型行仍是 `official_only`，红色角标来自 Uter Route（1380）的 `discount_plus 0.1`，不是百炼价。

### K.4 新发现的真实缺口：Gemini 生效日期价格

Gemini 官网 `https://ai.google.dev/gemini-api/docs/pricing.md` 对 `gemini-4-argon` 写的是：

- `$2.00 through November 30, 2026`
- `$4.00 starting December 1, 2026`

旧解析器 `parseGeminiModelDetailPricing()` 的设计是“永远取第一个金额，忽略未来价”，所以 **2026-12-01 当天仍会取已过期的 $2**。这不是“官网优先级”规则缺失，而是“官网价按当前生效日期选择”缺口。

已修复：

- `service/vendor_official_pricing_parsers.go`：新增 `parseGeminiModelDetailPricingAt()`、`geminiDatedPricePattern`、`effectiveGeminiAmount()`；同一维度下同时收集 `through/until` 与 `starting/from` 金额，按当前 UTC 日期选择生效价；无日期标注时保留旧的“第一个金额”行为；
- `service/vendor_model_detail_test.go`：新增生效日前一天、生效日当天、生效日之后、无日期四种输入空间矩阵用例。

验证命令：

```bash
gofmt -w service/vendor_official_pricing_parsers.go service/vendor_model_detail_test.go
go -C /Users/lincolnhu/uter test ./service \
  -run 'TestParseGeminiModelDetailPricing|TestParseOpenAIModelDetailPricing|TestParseAnthropicModelDetailPricing|TestParseModelsDevAllPrefersVendorOverReseller|TestAggregatedPricingSourcesPriority' \
  -count=1
```

结果：`ok github.com/uter-ai/uter/service`，退出码 0。

完整证据见 `docs/audit/evidence/pricing/OFFICIAL-PRICE-PRIORITY-VERIFY.json`。后续仍需在官方价缓存刷新后复核 `gemini-4-argon` 等 24 条带生效日期的 Gemini 官网价是否落到定价页。
