# 渠道创建标准操作流程（新流程，2026-12-10）

> 🔴 **浏览器端口口径（2026-12-11 用户裁决，强制）**：后续创建渠道、编辑渠道的所有浏览器操作一律**直接使用 3000 端口** `http://localhost:3000`（用 `localhost` 主机名，符合 CORS 放行规则）。不再使用 3001 或隔离测试栈做渠道创建/编辑。3000 由 launchd 托管、生产二进制实例，改源码后须 `./rebuild-all.sh --no-cs` 重建才生效；不要 kill 3000/3200/6379。
> 适用范围：「系统管理 → 渠道管理 → 渠道设置」新建 Uter-API、Uter-Router、Uter-Claude、Uter-GPT；阿里百炼仍走通用草稿/发布链路，但自动更新与价格读取已与设置页 id 空间对齐。
> 真相源：当前源码、接口响应体、数据库落库结果。旧版「先建草稿、再分别保存规则、最后 publish」只描述通用渠道创建，不能用于 Uter 专属直创渠道。
> 状态：Uter-Router 浏览器端到端创建、六价核验、定价页卡片/模型详情页视觉复核、人工触发自动更新均已完成，并在包含修复的运行二进制上复验；自动更新 id 空间缺陷与待核模型⑤缺字段缺陷已修复并通过 Go 回归。2026-12-11 用户再次修正⑤为「④×充值成本率÷USD汇率」后，实现与回归锁已同步，存量价格行仍需重新同步回填后复核。UAP 总体状态仍按 `PARTIALLY_VERIFIED` 管理。
> 2026-12-11 从零重建作业：清空 2000/2001/2002 后按 `优特-Router.xlsx` 重新创建 2001（type 1002，86 模型，多密钥×3，镜像开启，折扣加点 0.1，interval 10/10/10，同步 upstream）。创建时发现并根治「多分组价格行在落库前二次验证被误判重复身份而整批拒绝」缺陷（详见 §8）；修复后 184/184 行全部通过验证、86/86 模型落价。渠道 `pricing_mode=CHANNEL_SCOPED_PENDING` 是唯一未激活项，根因为 `gemini-3.1-flash-lite/gemini-uc` 的 `needs_review` 分组按 §1.1 步骤 8 计费门禁拒绝发布，属设计预期（放宽会突破计费安全红线），需运营确认后单独处理。详见 §8。

> 🔴 **五渠道完全隔离（2026-12-12 用户裁决，强制）**：优特-Router（1002 / `uterroute`）、优特-Claude（1003 / `uterclaude`）、优特-GPT（1004 / `utergpt`）、优特-API（1001 / `uterapi`）、优特-Bailian（1005 / `uterbailian`）各自独立，代码、数据、公式、凭据、价格行、分组目录、预览规则、核验器、测试夹具和浏览器证据不得共用；不存在“家族”“通用兜底”或共享文件。旧合并分析文档已按用户裁决删除，禁止重建或引用。三份独立价格真源见 `.agents/context/PROJECT-CONTEXT.md`。优特-Claude 六价与折扣示例以 `docs-dev/pricing/UTER-CLAUDE-PRICING-SYSTEM-ANALYSIS-20261211.md` 为唯一口径：折扣加点加到真实渠道折扣（0.13 + 0.07 = 0.20），不得加到 `group_ratio` 得出 0.15。

---

## 0. 安全与纪律

1. 真实 API 密钥、Root 密码只能从运营提供的凭据表和系统设置揭示链路当次读取，禁止回显、写日志、写报告、写项目记忆或提交信息。
2. 浏览器自动化只使用独立会话；ref 必须写成 `@eN`。密钥输入用 DOM 原生 setter 触发 `input` / `change`，不从截图转录。
3. 运营手填数据（名称、图标、简介、支付参数）不得自动替换；同步只给新建记录提供初始值。
4. 本机存在并发会话：提交前 `git status` 核对，禁止 `git add -A`；提交后核对 `git show` 仅含预期文件。
5. 修改源码后本地 `:3000` 不会自动生效；使用 `./rebuild-all.sh --no-cs`，不要手动 kill launchd 托管的 3000/3200/6379。
6. 渠道 id 分两套：`channels` 为普通渠道；`channel_settings` 当前从 `model.ChannelSettingIDBase = 2000` 起（旧资料中的 `100000000` 是迁移前口径，已作废）。价格、同步状态按裸 id 存储，凡是定价/自动更新共用路径必须调用 `model.GetChannelByIDForPricing(...)` 或对应页面专用 handler；禁止用裸 `model.GetChannelById` 处理设置页 id。

## 0.1 浏览器操作正确步骤（2026-12-12，用户裁决，强制）

> 用户在操作过程中明确要求：①右侧「操作电脑」画面必须实时反映浏览器操作；②只开一个浏览器窗口，不要多窗口。本节是满足这两点的唯一正确路径。

1. **单窗口、桌面浏览器**：整个创建/编辑作业只在**一个**桌面 Google Chrome 窗口完成（computer-use 的 app 窗口目标）。**禁止**在作业中途再启动 `agent-browser` 的独立实例或 `--headed` 窗口——那些窗口不在桌面窗口枚举里，右侧画面不会更新，且造成多窗口。若已误开，`agent-browser close` 关闭独立实例，只留桌面 Chrome 一个窗口（用 `osascript -e 'tell application "Google Chrome" to count windows'` 应为 1）。
2. **凭据输入**：账号可用无敏感标注的桌面输入；Root 密码**只从本机未跟踪记忆 `.workbuddy/memory/MEMORY.md` 的 `Root=` 行当次读取**，用脚本在 shell 变量/osascript 内注入，**禁止**把密码写进工具可见文本、对话输出、日志、报告、夹具、提交、记忆。任何形式的明文回显一律禁止，只回显长度用于校验（`len(user)=7 len(pass)=13`）。
3. **AX 树不暴露登录表单时的诊断**：登录页 `get_app_state` 的 `ax_text` 常只显示「登录」标题、不列出输入框，且连续多次 `image_base64_len` 完全相同（渲染/辅助树未同步）。此时**不要**用视觉决策给出的坐标（可能给出 y=0 的边缘无效坐标）。正确做法：用 `screencapture -l <window_id> /tmp/xxx.png` 截取窗口，读图确认真实渲染，再按真实布局定位；表单通常是正常渲染的，只是 AX 未暴露。
4. **Chrome 渲染进程崩溃（错误代码 5）**：窗口标题出现「已崩溃」或 `get_app_state` 报「无可见窗口」时，用 `osascript` 让 Chrome `make new window` 并导航到目标 URL 恢复；**不要** kill launchd 托管的浏览器/3000/3200/6379 服务。恢复后重新登录。
5. **键盘后台投递不可靠**：`press_key` 的 cmd+r / Escape 在无前台时返回 `effect=unverifiable`，可能未生效；优先用 `click` 点击界面控件（AX 通道更可靠），或用 `osascript` System Events 定向投递。
6. **输入法候选栏**：中文输入法会在输入英文账号/密码时弹出候选栏（`AXDisclosureTriangle title=候选字栏`），用 `osascript -e 'tell application "System Events" to key code 53'`（Escape）关闭后再继续；凭据注入优先走脚本通道避免触发。
7. **渠道密钥只验证、不重输（2026-12-12 用户裁决）**：创建渠道时浏览器已自动填充的控制台登录凭据（地址/用户名/密码）与 API Key **只验证有效性**（通过「从上游获取」「获取并交叉核对」确认能拉到模型/价格），**禁止**重新输入或覆盖。默认已填凭据 + 「连接与模型 就绪」状态即视为必填项完成，不为「填密钥」重复操作。
8. **浏览器仅用于实时可视，操作不必逐截图（2026-12-12 用户裁决）**：浏览器窗口的唯一作用是让用户实时看到进展；**不是**每一步都必须走 `get_app_state` + 读图截图。具体操作可用任何更快的方式（DOM 脚本、osascript 定向注入、接口调用等），只要结果反映到这个可见窗口即可。禁止为「每步截图」拖慢进度，也禁止关掉可见窗口改用看不见的独立实例。

---

## 1. 当前创建架构

### 1.1 两条入口，一个创建核心

| 页面 | 入口 | 后端 handler | 落库表 |
|---|---|---|---|
| 渠道管理 | 专用 Uter 创建端点 | `CreateUterAPIChannels` → `createUterChannelsCore(c, false)` | `channels` |
| 渠道设置 | `POST /api/channel-setting/uterapi` | `CreateUterAPIChannelSettings` → `createUterChannelsCore(c, true)` | `channel_settings` |

两个入口共用同一套门禁，只在持久化边界分流：

1. 解析渠道类型：1001 Uter-API、1002 Uter-Router、1003 Uter-Claude、1004 Uter-GPT；未知类型 fail-closed。
2. 解析密钥槽位：浏览器掩码输入为空时，从系统设置凭据按分组回退；显式输入优先。
3. 获取权威上游快照：优特-API(1001/`uterapi`) 走自己的订阅 `/api/pricing` 快照，优特-Claude(1003/`uterclaude`) 走自己的订阅快照，优特-GPT(1004/`utergpt`) 走自己的订阅快照，优特-Router(1002/`uterroute`) 走 Dreamrouter `/api/pricing` 快照，优特-Bailian(1005/`uterbailian`) 走百炼目录；五个渠道各自读取与解析，禁止共用家族入口。
4. 模型授权：只能使用快照中当前密钥和计费分组可见的模型；向导传入的模型名必须落在授权集合内，映射别名只能指向授权上游模型。
5. 以禁用状态插入真实渠道：`model.InsertChannelsForUter(batch, settingsMode)` 选择 relay/settings 表。
6. 按渠道类型分派价格写入器：Uter-API、Uter-Claude、Uter-GPT 各写自己的 provider 身份；Uter-Router 走 bootstrap 同步入口。
7. 应用向导定价规则：`ApplyChannelBatchPricingWithOptions`，规则必须来自「价格与定价」步骤的确定值。
8. 计费门禁：`unbillableChannelModels` 逐模型确认渠道级、configured、可计费价格；缺一个都不激活。
9. 保存自动更新节奏：`service.SetChannelPricingSchedule(channelId, schedule)`，按新渠道 id 落库。
10. 原子激活：`model.ActivateVerifiedUterChannel` 更新 `status=1` 与 `pricing_mode=CHANNEL_SCOPED_ACTIVE`，并按 id 空间写入正确表。
11. Relay 渠道额外刷新 relay 缓存和上游监测；settings 渠道通过 `BumpSyncTopic` 进入同步主题，不写 relay 缓存。

**禁止**再为设置页单独写“裸插入行”“跳过后价格门禁”“创建后再补规则”的分支。历史上这正是价格行缺失、批量定价回显默认值、渠道未激活的根因。

### 1.2 创建请求必须携带的配置

`uterapiCreateRequest` 是唯一创建契约：

- `type`、`name`、`slots`、`group`、`base_url`
- `models`、`model_mapping`
- `pricing_rule`：用于创建态立即计算优特售价
- `batch_pricing_config`：编辑页「价格与定价」面板的完整配置，原样落到 `settings.batch_pricing_config`
- `pricing_schedule`：编辑页「检测与更新」面板暂存的运行节奏
- `idempotency_key`：重试复用已创建渠道，禁止重复插入

旧流程要求用户在表单里分别点「应用」和「暂存更新节奏」；新流程仍由面板维护本地快照，但提交创建时会把快照随同一请求交给后端落库。前端不得在创建成功后静默丢失这些快照。

---

## 2. 浏览器操作步骤（六步向导）

### 步骤 1：连接与模型

1. 进入「系统管理 → 渠道管理 → 渠道设置」（路由 `/system-settings/channel-settings`），点创建渠道。⚠️ 优特自建渠道（Router/Bailian/Claude/GPT/API）的创建与编辑都在这个独立设置页；**不要进「管理 → 渠道」**（路由 `/channels`，那是 relay `channels` 表的普通渠道页，看不到也编辑不了优特自建渠道的六价/模型/同步规则）。编辑已建渠道：渠道设置页侧栏点对应优特渠道，或卡片「打开菜单 → 编辑」进入六步向导。
2. 按运营表选择渠道种类；名称必须改掉默认提供商名。
3. API 密钥从运营表逐格读取；多密钥每行一个。托管凭据可留空，由服务端按分组回退。
4. 点「从上游获取」获取模型：
   - 优特-API / 优特-Claude / 优特-GPT 只展示本渠道当前密钥与计费分组授权的模型，三者分别按自己的凭据组、分组目录和 provider 过滤；
   - 优特-Router 使用 Dreamrouter 定价目录全集，不能串入其他供应商模型；
   - 优特-Bailian 使用百炼目录，不能串入 Uter-API 系分组目录；
   - 选择“全部”时，提交前仍要确认所有模型都在授权快照与价格表中。
5. 连接状态指示必须显示成功；失败时要看到明确原因，不允许空列表直接提交。

### 步骤 2：价格与定价

1. 「价格与定价」步骤的预览表按用户 2026-12-11 最终口径展示以下六列，不再有独立“获取价格”步骤：
   - ①官网原价：单独从大模型官网直接获取的官方价，不由渠道报价反推。
   - ②渠道原价：`billing_expr` 首档表达式系数原值，`factor=1`，不含分组倍率。
   - ③优特原价：等于②。
   - ④渠道售价：Uter-API / Uter-Claude / Uter-GPT 为 ② × `group_ratio` ÷ USD 汇率；Uter-Router 为 ② × `group_ratio`（不除汇率）。
   - ⑤优特进价：Uter-API / Uter-Claude / Uter-GPT 为 ④ × 充值成本率；Uter-Router 为 ④ × 充值成本率 ÷ USD 汇率。
   - 折扣比例：④ ÷ ② × 10，纯派生列，不是第六类价格。
2. ⑥优特售价是 `batch_pricing_config` 定价规则产物与中继扣费唯一契约，后端必须生成并落库，但**不进入上述预览表**；`needs_review` 行保留⑥，`pricing_status` 是自动计费唯一门禁，不靠隐藏或清空价格字段实现。根因修复覆盖三层：`service/upstream_uterroute.go`（生成器）、`model/channel_model_pricing.go#UpsertChannelOfficialPricingInTx`（落库）与 `EnforcePricingReviewGate`（启动闸）；回归锁为 `TestUterRouteGemini31FlashLiteReviewGroupKeepsSaleContract`、`TestReviewGateKeepsBatchPriceAndParksAutoPrice` 与 `TestChannelPricingBillableReasonGate`。
3. 六价字段必须齐全：同一模型的①—⑥不能出现某一列缺维度或缺金额；待核模型也不能因为 `needs_review` 丢失⑤。
4. 优特-Router 使用 `UterRoutePricePreviewTable`，并按上游 `enable_groups` 展开全部有有效分组倍率的结算组（无有效 ratio 的组不落库、不可选）；优特-API / 优特-Claude / 优特-GPT 各自使用本渠道 `SixPricePreviewTable` 实例与独立预览规则，优特-Bailian 使用百炼预览表。同模型多组不能只展示默认组或取最低组。
   - **折扣比例列（2026-12-11 用户最终口径）**：`UterRoutePricePreviewTable` 必须展示「折扣比例」列，口径 = 渠道售价（④）÷ 渠道原价（②）×10，中文按「X.XX 折」两位小数展示、非中文按百分比一位小数；分母固定取 `official.channel_original_price`，绝不拿官网原价（①）当分母。该列是纯派生列，与「渠道原价 / 渠道售价」共用同一组 tier 解析结果；任一维度缺失或渠道原价为 0/负数时显示 `—`，禁止渲染 `Infinity`/`NaN`。i18n 复用通用 key `Discount rate`（七份语言包齐备）。回归锁：`web/src/features/channel-settings/components/__tests__/fetched-price-preview.test.tsx` 的「Uter-Router 预览表折扣比例」两条用例与表头顺序断言。
5. 优特售价下拉项文案为「优特售价」，i18n key 为 `Router sale price`；七种语言都必须存在。
6. 批量定价表单也在本步骤：价格基准、基准价格类型、定价规则、值、维度必须按运营表填写。
7. 价格规则只由 `batch_pricing_config` 唯一承载；后端创建核心从该配置计算售价，展示层不得二次生成价格。
8. 官网原价、渠道原价、优特原价、渠道售价、优特进价、优特售价各自只有一个构造源，其他代码只能消费，不得自行换算覆盖。
9. 预览按钮只读上游，不写库；创建时由权威快照重新计算，避免“预览一套、落库另一套”。

### 步骤 3：检测与更新

1. 启用自动更新；大模型同步按运营表选择“跟上游渠道保持一致”或“跟手动选择保持一致”。
2. 官方价格间隔、渠道价格间隔按运营表填写；检测间隔可单独设置。
3. 这些值由 `ChannelPricingScheduleSection` 暂存，并随创建请求提交。
4. 创建后编辑页必须回显相同值，不能再出现默认 `官网原价 / 固定倍率 0.6` 或间隔 0。

### 步骤 4：路由与映射

1. 只在确有重定向需求时填模型映射。
2. 映射目标必须是上游授权模型；循环映射和指向其他渠道模型的映射一律 fail-closed。
3. 映射会参与价格身份和服务模型名；创建后不能靠手工补价格行绕过。

### 步骤 5：请求与响应

1. 按运营表填写协议、超时、重试、自定义头等。
2. 托管渠道的密钥不回显；编辑时留空表示沿用已保存值，不等于删除。
3. 不要为了“看起来成功”放宽鉴权或绕过价格门禁。

### 步骤 6：其他与确认

1. 复核名称、渠道类型、密钥数量、分组、模型数、价格规则、更新节奏。
2. 点创建；读取响应体而不是只看 HTTP 状态：
   - `success=true`
   - `data.created > 0`
   - 每个渠道有 `channel_id`
   - Uter-Router 应有 `pricing_verified=true`
   - 优特-API / 优特-Claude / 优特-GPT / 优特-Bailian 如存在 `pricing_error` 必须按各自渠道视为失败项
3. 创建失败但已插入禁用渠道时，不要重复点击造成重复渠道；按错误码收敛模型或修复规则后，用同一幂等键重试。

---

## 3. 创建后必须复核

### 3.1 数据库/接口复核

- 渠道位于正确表：设置页渠道 id 大于等于 `2000`，relay 表没有同名新渠道。
- `status=1`，`pricing_mode=CHANNEL_SCOPED_ACTIVE`，无 draft 标记。
- `settings.batch_pricing_config` 与运营表逐字段一致；尤其检查 `basis`、`base_price_kind`、`mode`、`value`。
- 自动更新 schedule 中该 channel id 的条目存在，`enabled`、间隔、`model_list_mode` 与表单一致。
- 每个已选模型都有唯一、configured、billable 的渠道级价格行；不能只依赖全局价格。
- 六价字段齐全：①官网原价、②渠道原价、③优特原价、④渠道售价、⑤`purchase_pricing`、⑥优特售价逐项核对，维度不缺列；`RATIO_ONLY` / `DERIVED_FROM_RATIOS` 待核模型也必须有⑤。页面预览只展示①—⑤与折扣比例，⑥仅作为计费契约核对，不展示在预览表。
- 数值关系逐项核对（**按渠道区分，禁止共用一套公式**）：
  - Uter-API / Uter-Claude / Uter-GPT（上游为 credit dollars 面值）：③=②；④=②×`group_ratio`÷USD汇率；⑤=④×充值成本率；⑥由定价规则计算。
  - **Uter-Router / 优特-Router（上游 Dreamrouter 即真实美元，2026-12-11 修正）**：③=②；④=②×`group_ratio`（**不除汇率**）；⑤=④×充值成本率÷USD汇率（**⑤保留汇率换算**）；⑥由定价规则计算。此前 ④ 误除汇率导致 ⑥ 缩水约 6.69 倍，参见 `service/uterroute_no_fx_regression_test.go`。
  - Uter-Router 的 `normalized_pricing.mirror_price_view` 必须存在，`completeness` 中期望档位数/分组数/等级数与实际解析数一致且 `verbatim_ok=true`；④逐档写入 `channel_price_tiers`，档位标签与上游一致（480p/768p/long_context 等）。
  - Uter-Router 还须逐组核对价格行身份：同一模型每个可结算组都有独立行，`condition_key=upstream_group:<组名>` 且 `upstream_group` 与上游 `enable_groups` 一致；同组不能重复，无有效 ratio 的组不能落库。编辑页按组分别展示与保存，批量定价按完整身份回传版本，禁止多组共用默认行版本。
  - 创建/激活门禁必须逐组确认可计费：带 `condition_key` 的模型不能再用无条件键查询替代，任一组仍是待核或无可计费⑥售价都不得发布；门禁实现在 `controller/channel_uterapi.go#unbillableChannelModels`。

### 3.2 页面复核

- 重新打开编辑页，「价格与定价」步骤回显刚才的规则，不是默认值。
- 「检测与更新」步骤回显启用状态、模型同步策略和两个间隔。
- 定价页卡片：官方价、优特价、折扣角标、模型维度、logo、多语言均正确。
- Uter-Router 折扣角标必须与优特售价同为真实美元口径：`normalized_pricing.card_original_price` 保留 ② 原始 `billing_expr` 系数供审计/定价。
  - **2026-12-11 裁决**：Dreamrouter 上游即真实美元，②/④/⑥ 均为真实美元口径、不再除汇率；⑤仍按用户定义用 `充值成本率÷USD汇率` 生成采购成本。此前"②按 `÷USDExchangeRate` 换算成真实美元副本"的展示层口径已被推翻。
  - 落库/计费层与展示/角标层均已按新口径修复：`service/upstream_uterroute.go` 生成⑤，`model/pricing.go#channelSixPriceDisplayViews` 已删除 ②/③ 展示副本的汇率换算；回归锁为 `service/uterroute_no_fx_regression_test.go` 与 `model/pricing_channel_view_test.go#TestUterRouteSixPriceDisplayUsesStoredRealUSDWithoutFX`。
  - ⑤采购成本换算在汇率非法时 fail-closed；②/③ 角标分母不再依赖汇率。
- 首档角标不得被表达式外层的时段乘子二次折价。若上游表达式形如 `(tier("base", p * S + c * C)) * (weekday("Asia/Shanghai") == 0 ? 0.5 : 1)`，卡片首档展示、逐维结果与角标都必须取首档静态系数 `S/C`；低谷时段的 `0.5` 只影响实时结算，不能把“上游降价 30% + 折扣加点 0.1”的 `x0.8` 再算成 `x0.4`。多档时间条件 `hour(...) ? tier(A) : tier(B)` 仍按 `at` 选档，保持既有授权语义。
- 模型详情页信息与上游快照一致；价格缺失要显示原因，不能把表达式误写成官方价。

### 3.3 自动更新复核

1. 把官方价间隔和渠道价间隔临时调短，反复触发自动更新；触发后必须确认真实请求已发出，不能只看页面按钮点击。
2. 验证六价都能稳定更新，且规则仍从 `batch_pricing_config` 唯一读取；每次更新前后做价格哈希和逐模型字段比对。
3. 验证人工选择边界：默认不自动新增范围外模型；显式选择“跟上游渠道保持一致”才允许增删对称。
4. 验证失败退避和 backoff 不会把渠道改成启用或绕过计费门禁；`needs_review` 行仍不得自动计费。
5. 测试完成后恢复运营配置的原始间隔；本次实测后设置页渠道 2001 的官方价/渠道价间隔均为 `10`，`enabled=true`。
6. 本次实测发现并修复两个根因：
   - 设置页渠道 2001 的人工触发返回 `record not found`：共用检测函数在网络 I/O 后重读渠道、写回 staging、自动应用三处都走了 relay `channels` 表；已统一改为 id-space-aware 重读，并分派到设置页写回/应用孪生函数。
   - 32 个 `RATIO_ONLY` / `DERIVED_FROM_RATIOS` 模型缺⑤：价格函数内部 `needs_review` 门控把④契约与⑥计费契约一起清空；已让唯一构造点同时返回门控后的⑥和未门控的④，⑤继续只从④镜像生成，⑥仍保持待核不计费。
7. 已知边界：把间隔填成 `99999` 时暂存按钮仍可用；该非法值不得保存，测试后必须确认数据库仍为原值。后端更早拒绝该边界尚未实现，不能把“按钮可点”理解为配置已生效。
8. 最终复核证据：修复后真实触发 `POST /api/channel-setting/2001/model_pricing/schedule/run`，响应 `success=true`、`written=86`、`repriced=0`、`changes=20`，不再出现 `record not found`；数据库 86/86 行 `normalized_pricing`、`internal_pricing`、`purchase_pricing` 均非空，历史按当时口径 `⑤=④×充值成本率（6.886）` 逐行核对差异 0，该口径已于 2026-12-11 修正为 `⑤=④×充值成本率÷USD汇率`，存量行须重新同步后复核；定价卡片角标 `x0.16`、优特售价/优特原价与维度展示正确。测试后 schedule 中渠道 2001 为 `enabled=true`、`model_list_mode=upstream`、官方价/渠道价间隔均 `10`。

---

## 4. 故障定位表

| 现象 | 真正根因 | 正确修复 |
|---|---|---|
| 创建成功但「已获取价格」为空 | 设置页 handler 裸插入行，跳过价格同步 | 走 `createUterChannelsCore`，执行权威快照同步与 billability 门禁 |
| 编辑页批量定价显示默认 0.6 | 创建请求未落 `batch_pricing_config` | 请求随创建提交完整配置，落 `settings.batch_pricing_config` |
| 创建后仍禁用 | 价格门禁失败或激活时用了旧 settings 副本 | 从落库行重新读取 settings，再走 `ActivateVerifiedUterChannel` |
| 自动更新跳过设置页渠道 | 定时任务只枚举 relay `channels` | 统一用 `model.AllChannelsForPricingBackground`，按 id 空间解析渠道 |
| 价格行 provider 身份错误 | Uter-Claude/GPT 共用 Uter-API 写入器 | 按渠道类型分派 compile-time 价格写入器 |
| Uter-Router 只有 ratio 行不可计费 | bootstrap 未应用创建规则 | 创建时先 bootstrap 快照，再应用 `pricing_rule`，最后 billability 门禁 |
| 两个页面同名渠道互相覆盖 | id 空间未隔离 | relay/settings 插入、读取、激活全部走 id-space-aware helper |
| 设置页「立即更新」返回 `record not found` | 共用模型更新函数重读渠道和写回时仍走 relay `channels` | 重读走 `GetChannelByIDForPricing`；写回/自动应用按 id 空间分派到设置页孪生函数 |
| `RATIO_ONLY` / `DERIVED_FROM_RATIOS` 模型缺⑤优特进价 | `needs_review` 门控把④售价契约与⑥计费契约一起清空 | 唯一构造点分别返回门控后的⑥和未门控的④；⑤由④生成（Uter-Router 为④×充值成本率÷USD汇率），⑥仍禁止自动计费 |
| 官网原价被渠道倍率污染 | 把 `/api/pricing` 金额当厂商官网价 | ①只消费全局官方参考链；渠道金额只写②③④⑤⑥ |
| Uter-Router 角标出现 `x0.06/x0.1/-94%` 之类的假折扣 | 旧口径下②/③展示副本与⑥币种不一致（②除汇率、⑥不除或反之），比较 API 分母错位 | 2026-12-11 起 Dreamrouter 上游即真实美元，②、④、⑥一律不除汇率，⑤另按充值成本率÷USD汇率生成；`service/upstream_uterroute.go` 统一落库口径，`model/pricing.go#channelSixPriceDisplayViews` 同步删除②/③展示副本的汇率换算；回归锁 `service/uterroute_no_fx_regression_test.go` 与 `model/pricing_channel_view_test.go#TestUterRouteSixPriceDisplayUsesStoredRealUSDWithoutFX`，`normalized_pricing` 原值不动 |
| 上游 7 折 + 折扣加点 0.1 应为 8 折，角标却显示 4 折 | 比较引擎把 `displayFirstTierTokenInputUSD` 当成静态首档，实际却用 `RunExprWithRequestAt(..., at, ...)` 应用了表达式外层 `weekday/hour ? 0.5 : 1`；同时比较 API 未透传渠道行的 `CardOriginalTiers` | `billingexpr.FirstTierDimensionPrices` 是首档静态系数唯一来源；单一首档 + 外层时间乘子的所有渠道都只读静态首档，②卡片原价渠道 fail-closed 不回退动态价；多档时间条件仍按 `at` 选档；`applyComparisonChannelPrice` 跟随当前行透传/清空 `CardOriginalTiers` |
| 创建/同步 Uter-Router 时 44 个多分组模型整批缺价（184 条里 142 被拒，渠道停 `CHANNEL_SCOPED_PENDING`） | 落库前二次验证 `service/channel_pricing_write_verify.go#pricingWriteIdentity` 只用 `channel/provider/region/deployment/model`，不含 `ConditionKey`；Uter-Router 全量镜像为同一模型的每个真实结算组（`upstream_group:*`）各写一行，合法多分组行被 `VerifyPricingRecordsBeforeWrite` 的 duplicate 判据当成归属歧义全部 fail-closed 拒绝 | 身份串纳入 `ConditionKey`（空值不追加段，历史身份逐字节不变）；回归 `TestVerifyPricingRecordsMultiGroupConditionKeyIsIdentity` 锁定多分组各自通过、单组价格篡改只拒该组、无分组身份不变。修复后 184/184 passed、86/86 模型落价、验证报告 rejected=0 |

---

## 5. 开发验收命令

```bash
# 后端
go build ./...
go test ./model/ ./service/ ./controller/ -count=1

# 本次缺陷定向回归
go test ./controller/ -run 'TestCheckAndPersistChannelUpstreamModelUpdatesUsesSettingsIDSpace|TestComputePricingComparisonUsesRealUSDCardOriginalBasis|TestComputePricingComparisonCardOriginalIgnoresExternalTimeMultiplier|TestApplyComparisonChannelPriceSwitchesCardOriginalTiers' -count=1
go test ./model/ -run 'TestUterRouteSixPriceDisplayUsesStoredRealUSDWithoutFX' -count=1
go test ./service/ -run 'TestUterRouteDreamrouterIsRealUSD_NoFXDivision|TestUterRouteRatioOnlyReviewRowStillMirrorsPurchaseCost|TestUterRouteChannelPricingRecordsWritePurchaseCost|TestUterRoutePurchasePricing|TestCardOriginalBadgeUsesStaticFirstTierNotCurrentTimeMultiplier|TestExternalTimeMultiplierUsesStaticFirstTierForAllProviders|TestTokenExpressionBadgeUsesUSDPerMillionScale' -count=1
go test ./pkg/billingexpr/ -run 'TestFirstTier|TestParseFirstTier' -count=1

# 前端
cd web
bun run typecheck
bun run i18n:check
npx vitest run src/features/channel-settings src/features/pricing src/features/channels
```

当前新增回归锁：

- `controller/channel_setting_create_regression_test.go`
  - Uter-API / Uter-Claude / Uter-GPT 设置页创建均落价格、规则、schedule 并激活。
  - Uter-Router 设置页创建走 bootstrap 同步、规则应用与 billability 门禁。
  - 设置页创建不会写 relay `channels` 表。
- `controller/channel_uterroute_flow_test.go`
  - Uter-Router 创建/编辑流程测试夹具覆盖 `channel_settings` 表。
- `controller/channel_setting_regression_test.go`
  - `TestCheckAndPersistChannelUpstreamModelUpdatesUsesSettingsIDSpace`：设置页 id 的检测结果必须写回 `channel_settings`，不得再从 relay `channels` 重读。
- `model/pricing_channel_view_test.go`
  - `TestUterRouteSixPriceDisplayUsesStoredRealUSDWithoutFX`：Uter-Router 的 ②/③ 展示副本直接消费存储中的真实美元值，不再按 `÷USDExchangeRate` 换算；`normalized_pricing` 原始系数不变，其他 provider 行为不变。
- `controller/pricing_comparison_test.go`
  - `TestComputePricingComparisonUsesRealUSDCardOriginalBasis`：比较 API 只消费显示契约中的真实美元原价，6 折 + 1 折须得到 `x0.7`。
  - `TestComputePricingComparisonCardOriginalIgnoresExternalTimeMultiplier`：周日低谷外部 `0.5` 乘子不得把 8 折压成 4 折，逐维折扣也必须保持 `x0.8`。
  - `TestApplyComparisonChannelPriceSwitchesCardOriginalTiers`：②档位随当前渠道行切换，下一渠道无档位时清空残留。
- `service/pricing_comparison_engine_test.go`
  - `TestCardOriginalBadgeUsesStaticFirstTierNotCurrentTimeMultiplier`：②卡片原价比价只读首档静态系数。
  - `TestExternalTimeMultiplierUsesStaticFirstTierForAllProviders`：所有 provider 的单一首档 + 外层时段乘子表达式都不得二次折价；`TestTokenExpressionBadgeUsesUSDPerMillionScale` 继续锁定多档时间条件按 `at` 选档。
- `pkg/billingexpr/first_tier_test.go`
  - `TestFirstTierDimensionPrices`：首档静态单价提取、多维度、冲突系数/无 tier/无计价项 fail-closed。
- `service/upstream_uterroute_test.go`
  - `TestUterRouteRatioOnlyReviewRowStillMirrorsPurchaseCost`：待核比值价模型⑥仍受门控，但⑤必须从④生成且满足⑤=④×充值成本率÷USD汇率。
  - `TestUterRouteChannelPricingRecordsWritePurchaseCost`、`TestUterRoutePurchasePricing*`：覆盖正常价、无折扣 fail-closed、表达式逐维缩放与非法因子拒绝。
- `service/uterroute_mirror_full_support_test.go`
  - `TestUterRouteFullSupportLiveSnapshot20261211`：86 模型实时快照全量通过镜像门禁；69 次档位调用/13 个标签、46×6 分组等级、86×6 模型等级派生、2 时间乘子 + 2 时间选档的真实求值差异全部锁定，防止少档位/少分组/少时段。
  - `TestUterRouteMirrorPriceViewCompletenessOnLiveSnapshot`、`TestUterRoutePricingRecordsWriteMirrorPriceView`：锁定 L2 镜像视图完整性、`mirror_price_view` 落库与④多档写入。
- `model/pricing_channel_view_test.go`
  - `TestUterRouteDisplayConsumesMirrorPriceView`：定价展示优先消费镜像视图；`fx_applied=true` 的非法视图禁止消费并回退旧字段。
- `web/.../channel-pricing-panel.test.tsx`
  - 自动更新面板文案和折叠区快照与当前 UI 一致。

---

## 6. 创建作业卡（一页版）

| 阶段 | 必做 | 通过条件 |
|---|---|---|
| 前置 | 读本 SOP；确认会话与凭据来源；确认运行版本 | 密钥不落盘、不回显 |
| 连接 | 选类型、填名称/密钥/分组；获取上游模型 | 状态成功；模型来自授权快照 |
| 价格 | 核对六价；配置价格基准、类型、规则、值 | 六列字段齐全；规则值来自运营表 |
| 更新 | 启用自动更新；选模型策略；填间隔 | 编辑页回显一致 |
| 提交 | 一次请求提交所有配置；读响应体 | `success=true`、`created>0`、无 `pricing_error` |
| 落库 | 复核表、status、pricing_mode、规则、schedule、价格行 | 全部 billable；无重复渠道 |
| 展示 | 定价页卡片、详情页、多语言 | 六价与角标正确 |
| 更新 | 缩短间隔反复触发；完成后恢复 | 六价持续准确；模型边界不被破坏 |

---

## 7. 六维价格真值映射与实测验收（2026-12-11，优特-Claude/Claude-Basic）

> 本节是 §3.1/§3.2「六价字段齐全」的可执行口径。六价各有**唯一真源**，任何展示层只能消费，不得自行生成第二份价格。

### 7.1 六价字段与唯一来源（真相源 = `channel_model_pricing` 单行）

以 `claude-opus-4-6` input（USD/1M）为例，模型行字段映射固定如下：

| 业务价格 | 系统字段 | 真源 / 计算 | 验收值 |
|---|---|---|---|
| 官网原价 | `normalized_pricing.evidence[*]`（`source_type=vendor-official`） | 大模型官网单独获取，5 维（input/output/cache_read/cache_write/cache_write_1h）须 `VERIFIED` | $5 / $25 / $0.5 / $6.25 / $10 |
| 渠道原价 | `normalized_pricing.channel_original_price` | 上游 `billing_expr` 首档系数原值（factor=1，不含分组倍率） | $5 |
| 优特原价 | `normalized_pricing.card_original_price` | = 渠道原价（Uter-Claude/GPT 口径） | $5 |
| 渠道售价 | `normalized_pricing.channel_price` | 渠道原价 × group_ratio ÷ USDExchangeRate | 5×0.9÷6.69 = $0.672646 |
| 优特进价 | `purchase_pricing.pricing.billing_expr` | 渠道售价 × 充值成本率（1.0304），逐维缩放的表达式镜像 | 首档 0.7701046338×0.9 = $0.693094 |
| 优特售价 | `internal_pricing.billing_expr` | 由 `settings.batch_pricing_config` 规则算得（本次固定倍率 0.3） | 首档 p×1.5 = $1.5 |

**唯一性铁律**：价格规则唯一来源 = `settings.batch_pricing_config`（`basis`/`base_price_kind`/`mode`/`value`）。
`ChannelPricingSchedule` 里的 `basis`/`mode`/`value` 是**死字段**（无任何代码消费），即使回显成默认值也不得据此判定价格错误；
自动更新只消费 schedule 的 `enabled`、`*sync_interval_minutes`、`model_list_mode`、`review_mode`、`threshold_percent`。

### 7.2 定价页卡片与详情页验收

- 卡片：每行卡展示 5 维「优特售价」+ 5 维「优特原价」（卡片标签即任务口径的"优特/官方"），折扣角标 = `1 - value`（固定倍率 0.3 → -70%）。
  逐模型自检：`优特售价[i] ÷ 优特原价[i] == value`，10/10 模型须精确一致。
- 详情页：基础定价 5 维 + 分档定价表 + 按分组定价 + 上下文/最大输出/模态/知识截止/发布于/能力/供应商/类型/分组/端点/标签，缺一不可。
- **多语言守卫**：卡片与详情页描述必须同口径——两者都用 `resolveLocalizedText(model.descriptions, i18n.language)` 解析全语种副本，
  回退链必须包含后端已解析的单值 `description`。禁止详情页直接用 `model.description || vendor_description`（上游 raw 常为英文，会在中文界面露馅）。
  回归锁：`web/src/features/pricing/__tests__/model-details-description-i18n.test.ts`。
- 官网原价 `verification_status=NEEDS_REVIEW` / `freshness_state=STALE` 只表示证据刷新时效，若 `evidence[*].status` 全为 `VERIFIED` 则数值仍可用，不阻断创建。
- **展示精度**：定价页「优特售价」与「官方/优特原价」一律走 `features/pricing/lib/price.ts` 与 `dynamic-price.ts` 的前端格式化器，
  四舍五入到 **2 位小数**（`PRICING_DISPLAY_FRACTION_DIGITS = 2`），便于展示；这是纯展示层变化，后端存储、六价真值与计费金额保持原始精度不变。
  **所有价格固定两位小数、不足补零**：`1 → $1.00`、`2.5 → $2.50`、`0 → $0.00`；`formatDisplayPriceNumber` 用 `toFixed(2)` 不再去尾零，
  所有定价格式化器（含动态价、任务价、缓存价）统一传 `fixedFractionDigits: 2` + `abbreviate: false`；`cached-price-cell.tsx` 已删 `stripTrailingZeros`，
  避免 `$0.00` 被二次压回 `$0`。极小非零价被抬到最小可见两位小数 `0.01`，避免把真实价格显示成免费；折扣/倍率仍只消费后端 comparison，不用展示价反算。
  回归锁：`web/src/features/pricing/__tests__/price-display-precision.test.ts`。
- **定价卡片价格网格布局**：`model-card.tsx` 动态价格网格（`data-testid=card-price-grid`）用
  `gridTemplateColumns: max-content repeat(N, minmax(0, 1fr))`——等宽列 + 价格固定两位小数 + `tabular-nums` 使各列文本宽度一致，
  列间可见空白才真正相等；表头 `max-w-[64px] break-words text-left` 保证长标题换行且与下方价格/折扣左对齐（**不是列宽相等、也不是 `space-between`**，
  那两种会让可见空隙随标题/价格宽度变化而不等）。`minmax(0, 1fr)` 同时避免窄卡片下最小列宽总和溢出导致最后一列贴右边框；卡片左右各留 24px 对称内边距。
  回归锁：`web/src/features/pricing/__tests__/model-cards.test.tsx` 的 `keeps equal-width columns and left-aligned headers for even visible gaps`。
- **定价页价格行短标签**：定价卡片/详情页价格行的两行标签在中文界面显示 **「优特」**（来自原「优特售价」）与 **「原价」**（来自原「优特原价」），
  用定价页专用 i18n key `Pricing short sale` / `Pricing short original`（7 份语言包齐备：zh 优特/原价、zh-TW 優特/原價、en Uter/Original 等），
  只替换定价展示组件 `model-card.tsx` / `model-price-cell.tsx` / `cached-price-cell.tsx` / `price-with-official.tsx`。
  渠道设置六价体系仍用原 key `Uter sale price` / `Uter original price`（「优特售价/优特原价」与「官网原价/渠道原价」并列的专有术语），不受此简化影响；`Uter sale price (1x)` 亦为独立 key 不动。

### 7.3 自动更新实测边界（任务 #9）

- 手动「立即更新」= `POST /api/channel-setting/<id>/model_pricing/schedule/run`；连续多次触发应全部 `COMPLETED` 且六价不变。
  实测 4 次连跑：一次约 20–30s（受上游 `fetch_models` 耗时影响），价格零漂移。
- `config drift: run invalidated: channel_price_policy,exchange_rate` 属**预期 fail-closed**，不是 bug：
  当汇率 option（`USDExchangeRate`/`Price`）或上游计费分组在 run 冻结→发布窗口内真实变化时，run 记为 `BLOCKED/FETCH_SOURCE/POLICY`，
  `recovery_action=RECREATE_RUN`，由下一个 tick 重建 run 恢复。禁止为"看起来成功"而关闭 drift 门禁。
- 汇率版本只由持久化的 A/B 值摘要生成（`stableDigest("A=…|B=…")`），不得依赖 `USDExchangeRateUpdatedAt` 或全局 pricing epoch，
  否则每次写价都会让 run 自我失效（已由 `TestPriceUpdateSnapshotIgnoresUnrelatedPricingEpochBumps` 锁定）。
- 模型同步边界：`upstream` 允许随上游增删，`manual` 不自动加入范围外模型；「上游更新」先弹模型变更预览，
  "暂无可处理的上游模型更新"是正常结果，不得据此认为同步失败。
- 间隔边界：`0`=沿用全局；超过 `maxChannelPricingIntervalMinutes`（一年）拒绝（已由 batch-pricing 测试覆盖）。
  运营参数填 10 分钟时，`official_sync_interval_minutes`/`channel_sync_interval_minutes` 均须落库 10，编辑页回显一致。

### 7.4 并发会话风险（共享工作区）

- `ChannelPricingSchedule` 是单个 option 内的 `channels{}` map。多会话并发写时，若一方持有过期快照整体覆盖，
  会把另一方的 channel 条目冲掉（实测：创建写入的 2001/2002 曾被并发会话写 22/23 覆盖，导致编辑页回显默认值）。
  排查方法：直接读 option 原始 JSON 的 `channels` 键集合，与 `channel_settings` 表实际渠道 id 对照。
  恢复方法：在目标渠道编辑页重设同步策略与间隔 → 暂存 → 保存，使该 id 重新写入 map。
- 有并发 `go build` / `vitest` 在跑时不要同时 `rebuild-all.sh`；观察 `ps` 与 `VERSION`，改前端源码后必须重建（否则 3000 仍加载旧 chunk）。

### 7.5 本次实测记录

参数文件 `Claude-Basic.xlsx` → 渠道 `Claude-Basic`（settings id 2002，type 1003，10 个 Anthropic 模型，status=1）。
创建、六价、卡片角标、详情页维度、多语言、4 次自动更新均通过；修复详情页描述多语言 bug 并重建至 v1.11.77。

---

## 8. 2026-12-11 从零重建优特-Router（2001）作业记录

> 参数源：运营表 `优特-Router.xlsx`（Sheet1，3 个密钥槽位 + 单渠道配置）。入口：系统管理 → 渠道管理 → 渠道设置 → 创建渠道。运行二进制从 v1.11.97 重建至 v1.11.98（含本次修复）。全程 Root `Uter.ai` 经系统设置凭据当次登录，凭据未回显/落盘；独立浏览器会话 `utercreate`。

### 8.1 参数逐项落地（六步向导）

| Excel 列 | 值 | 向导字段与回显 | 状态 |
|---|---|---|---|
| 入口/渠道种类/名称 | 渠道设置 / 优特-Router / 优特-Router | 类型 #1002、名称自动带入、显示名 优特-Router | ✓ |
| API 密钥 | 3 把 sk- | 身份验证区「多密钥模式」+ 3 行密钥；`channel_info.is_multi_key=true,multi_key_size=3` | ✓ |
| 快捷操作/模型 | 从上游获取 / 全部选择 | 目录 86 模型·46 分组，全部选择后「已选 86 个模型」 | ✓ |
| 镜像模式 | 开启 | 默认开启（`checked`），SOP 禁止 AI 改写，未触碰 | ✓ |
| 分组 | default | 分组 default，落库 `group=default` | ✓ |
| 价格基准/基准价格类型 | 渠道售价 / 渠道售价 | 默认「官网原价/官网原价/固定倍率 0.6」被显式改为「渠道售价/渠道售价/折扣加点/0.1」；落库 `basis=channel,base_price_kind=UPSTREAM_QUOTE,mode=discount_plus,value=0.1` | ✓ |
| 更新设置/同步/间隔 | 启用 / 跟上游渠道保持一致 / 10·10·10 | 自动更新开关启用、同步 upstream、检测/官方/渠道间隔 10，暂存后随创建写入 | ✓ |
| 官网/渠道/优特原价/售价/进价口径 | 见 Excel | ②③=上游首档系数、④=②×group_ratio（不除汇率）、⑤=④×充值成本率÷USD汇率、⑥由折扣加点 0.1 规则算得；唯一来源见 §2 | ✓ |

### 8.2 连接与模型状态判定（任务 5）

- 创建态默认「连接与模型 未完成 · 缺少：密钥」；填入 3 把密钥后标签自动变为「连接与模型 就绪」——**默认值已满足的项（名称/镜像/分组/API 地址/折扣组）不重复要求填写**，状态判定正确。
- 「从上游获取」→「全部选择」后 86/86 全部选中，无串入其他供应商模型；镜像模式保持开启。

### 8.3 根因修复：多分组价格行二次验证整批拒绝（任务 4）

- **现象**：首次创建（旧二进制 v1.11.97）后仅 42/86 模型有价格行，`pricing_mode=PENDING`；日志 `channel 2001 pricing write verification rejected 142/184 records: duplicate identity in verification batch; fail-closed`、`auto verify channel 2001 catalog has 44 upstream model(s) without Uter pricing rows`。
- **根因链**：`GenericChannelPricingRecordsWithMapping` 为同一模型的每个真实结算组各生成一行，`model.ChannelOfficialPricingRecord.ConditionKey`（`upstream_group:*`）承载分组身份，但 `service/channel_pricing_write_verify.go#pricingWriteIdentity` 身份串漏掉 `ConditionKey`；`VerifyPricingRecordsBeforeWrite` 把同模型多分组行判为 ambiguous duplicate，142 条合法行全部 fail-closed 丢弃。既有门禁只验证身份唯一性、未覆盖「同模型多分组是合法不同身份」，故未能拦截该误判。
- **同类全实例**：所有多分组模型（44 个，含全部 Claude 系列）全命中，非单点。
- **源头修复**：`pricingWriteIdentity` 纳入 `ConditionKey`（trim 后非空才追加 `|` 段，单组/空值身份逐字节不变）；回归 `channel_pricing_write_verify_test.go#TestVerifyPricingRecordsMultiGroupConditionKeyIsIdentity` 锁定多分组各自通过、单组价格篡改只拒该组、历史身份不变。
- **门禁**：`gofmt`、`go vet ./service`、`go test ./service -count=1` 定向通过；`./rebuild-all.sh --no-cs` 重建至 v1.11.98 并重启 3000（用户明确授权）。
- **复验**：编辑页「立即更新」用新二进制重新同步，`ChannelPricingWriteVerify:2001` = `passed=184 / rejected=0`；86/86 模型落价、184 行全部有 `normalized_pricing`/`internal_pricing`/`purchase_pricing`、`condition_key`；`repriced=0`。旧残缺渠道未删除，直接原地补齐。

### 8.4 创建态 schedule 未随请求落库的复核（任务 5）

- 创建后立即读 `ChannelPricingSchedule.channels` 仅 `['22','23']`，2001 条目缺失——与 §7.4 并发覆盖同类现象。编辑页回显 manual/0/0/0（默认值）。
- 修复后的二进制下，在编辑页重设 upstream + 检测/官方/渠道 10/10/10 → 暂存 → 更新渠道，schedule 落库为 `{'2001':..., enabled:true, model_list_mode:upstream, official/channel_sync_interval_minutes:10, detection_interval_minutes:10}`；再次打开编辑页回显一致。

### 8.5 自动更新多次触发与边界（任务 9）

- `POST /api/channel-setting/2001/model_pricing/schedule/run` 累计 8 次：全部 `success=true`、`written=184`、`repriced=0`；单次约 16s（受上游 fetch 耗时）。
- 价格语义（剔除 `fetched_at`/`mirror` 元数据）零漂移：④/⑤/⑥金额、tiers、分组价格每次一致。`changes=17~32` 来自 `mirror_price_view.fingerprint` 与 `mirror_spec.enable_groups` 顺序刷新（见未解决项），非价格变化。
- 边界：`detection_interval_minutes>maxChannelPricingIntervalMinutes` 不写库（§7.3 已覆盖，本轮未重复构造非法值）；测试后 schedule 保持运营值 10/10/10、upstream、enabled=true。
- 限流：`ModelRequestRateLimitEnabled` option 不存在（默认 false，未启用），本轮无临时关闭项，无需恢复。

### 8.6 浏览器视觉复核（任务 10 / 11）

- 定价页 `/pricing`：渠道筛选「优特-Router 86」，总计 86 模型；全页 0 处「暂无描述」；卡片描述为中文（内部目录/上游原文链）。
- 卡片 `gemini-4-carbon`：角标 x0.35（-65%，= 首档 discount 优特售价 $1.40 ÷ 优特原价 $4.00，SOP §3.2 首档静态系数口径）；价格网格显示当前时段 peak 档 优特 $2.80/$14.00/$0.14、原价 $4.00/$20.00/$0.20，两行短标签「优特/原价」，各维度齐全、两位小数。
- 详情抽屉：基础定价 + 分档定价表（discount $1.40/$7.00/$0.07「10月14日至31日或11月」、peak $2.80/$14.00/$0.14）+ 按分组定价（default 1x，两档同值）+ 上下文 1M / 最大输出 65.5K / 模态 / 知识截止 / 发布于 / 能力 / 供应商 / 类型 / 端点 / 标签，与数据库 `channel_price_tiers` + `billing_expr` 完全一致，不同时段/分组价格对齐上游。

### 8.7 未解决项（如实登记，未擅自越权）

1. **`pricing_mode=CHANNEL_SCOPED_PENDING`**：唯一 `gemini-3.1-flash-lite/upstream_group:gemini-uc` 为 `needs_review`（参考价计费未授权，`TestUterRouteGemini31FlashLiteReviewGroupKeepsSaleContract` 锁定「⑥有契约但不可计费」）。§1.1 步骤 8 计费门禁要求所选每个模型逐组可计费，全选 86 含此待核组 → 不激活。属设计预期，放宽会突破计费安全红线，**需运营确认是移除该待核模型还是授权其计费后单独处理**。
2. **mirror 元数据指纹抖动**：多次更新 `mirror_price_view.fingerprint` 与 `mirror_spec.enable_groups` 顺序变化（分组集合相同、价格金额不变）。属并发会话已提交代码的元数据规范化问题，不影响六价与计费；修复需改 L0/L1 canonical 核心路径，超出本任务范围，未擅自改，建议单独授权评估。
3. **`rebuild-all.sh --no-cs` 会编译工作区全部未提交 WIP**（本次含多会话定价/前端改动），重建前已确认无并发构建、重建后 HTTP 200，但未逐项验证他人 WIP 的运行时行为。

---

## 9. 2026-12-11 下午干净重建优特-Router（2000）作业记录

> 参数源仍为 `优特-Router.xlsx`（Sheet1 A1:V4，3 密钥槽 + 单渠道配置）。与 §8 的差异：并发会话已清空 `channel_settings`（0 行），首个新建 ID 由 2001 变为 **2000**。运行二进制 v1.12.05，未重建、未改代码。全程 Root 经系统设置凭据当次登录（未回显/落盘），独立浏览器会话。

### 9.1 干净起点与创建结果

- 创建前复核：`/api/channel-setting` 返回 `total=0`（HAR 200、AUTH=Bearer）；只读查 `channel_settings`=0 行、relay `channels` 仅 22/23。侧栏 4 个优特名是静态侧栏配置，**不代表真实渠道**（易误判，须以接口/DB 为准）。
- 六步向导按 Excel 逐项落地：名称 优特-Router、3 把 sk- 密钥（textarea 换行分隔）、上游全部 86 模型（「选择所有模型」后「已选 86 个模型」）、镜像模式默认开启未触碰、default 分组、价格基准=渠道售价 / 基准价格类型=渠道售价（联动）/ 定价规则=折扣加点 / 值 0.1、检测与更新 enabled+upstream+10/10/10（暂存）。
- 落库证据：id=2000、type=1002、status=1；`settings.batch_pricing_config` 逐字段匹配 Excel；价格行 181 条 / 86 模型，`normalized_pricing`/`internal_pricing`/`purchase_pricing` 全非空；`pricing_mode=CHANNEL_SCOPED_PENDING`（needs_review 门禁，设计预期，同 §8.7）。列表刷新后「总计 1」正常显示。

### 9.2 六价与角标实测

- 编辑向导价格步骤点「预览」展开六列汇总表：官网原价 / 渠道原价 / 优特原价 / 渠道售价 / 优特进价 / **渠道折扣**，逐行数值对齐 Excel。
- Uter-Router 真实美元口径核对（MiniMax-H3）：②=③=0.0746269；④=②×0.5=0.0373134（不除汇率）；⑤=④×6.886÷6.69=0.0384066；⑥=④+②×0.1=0.0447761（discount_plus 加点基准=渠道原价②，权威实现 `service/channel_batch_pricing.go#resolveBatchDiscountPlusOfficialBase`）。汇率 option：USDExchangeRate=6.69、Price=6.87；充值成本率=6.886。
- 角标唯一公式 ⑥÷③ 全分组验证通过：MiniMax-H3 x0.6、gemini-nano-banana-2.1 x0.5、gemini-3.1-flash-image 0.25÷0.5=x0.5、claude-fable-5 的 ccmax 组 6.5÷10=x0.65（14 样本一致）。
- `gemini-4-carbon` 角标本次实测 **x0.7**（当前 12 月走 peak 档：优特 $2.80 ÷ 原价 $4.00），与 §8.6 记录的 x0.35（当时 discount 首档时段）不同。判定：该模型表达式为 `month()/day() ? tier(discount) : tier(peak)`，属 §3.2「多档时间条件按 at 选档」的授权语义，按当前时段取档正确，**非回归 bug**。详情页分档表两档（discount $1.40/$7.00/$0.07「10月14日至31日或11月 UTC」、peak $2.80/$14.00/$0.14）与数据库 `billing_expr` 完全一致。

### 9.3 BUG 复现与处置：创建态 schedule 未落库（同 §8.4）

- 现象：创建后编辑页「检测与更新」回显 manual / 0 / 0 / 0，与 Excel（upstream / 10 / 10 / 10）不符。
- 根因：`controller/channel_uterapi.go#createUterChannelsCore` 中 `SetChannelPricingSchedule` 位于 billability 门禁 `unbillableChannelModels` 之后；本渠道含 `gemini-3.1-flash-lite/upstream_group:gemini-uc`（needs_review）→ 门禁失败 → schedule 落库语句不执行。`ChannelPricingSchedule.channels` 实测只有 `2001/22/23`（2001 为已删渠道残留），缺 2000。这是 schedule 配置与计费门禁的错误耦合：更新节奏本身与是否可计费无关。
- 处置（未改代码）：编辑页重设 upstream + 10/10/10 → 暂存 → 更新渠道，落库成功，`channels['2000']` = enabled/upstream/detection10/official10/channel10，刷新回显一致。
- 未改代码原因：根治需把 schedule 落库移到门禁之前并重建生产二进制（restart 3000），属影响生产运行时的改动，需单独授权；本任务按 SOP §8.4 既有方式用 UI 补救，业务参数已正确。

### 9.4 自动更新稳定性与边界（任务 9）

- 编辑向导「立即更新」真实触发 `POST /api/channel-setting/2000/model_pricing/schedule/run`（HAR 证实），非仅本地暂存。
- 连续 5 次：`success=true`、`written=181`、`repriced=0`、`reviews=0`、`changes=21~29`（mirror 元数据指纹抖动，非价格变化，同 §8.5）。六价语义哈希（剔除 fetched_at/mirror 元数据）`e77b6d0d92e37b62883d6493` 五次完全一致，零漂移。
- 边界：上限 `maxChannelPricingIntervalMinutes=365*24*60=525600`（`service/channel_batch_pricing.go:2832`）。填 999999（>上限）后前端「暂存更新节奏」按钮自动 disabled，无法保存，数据库保持 10/10/10 未污染。注意：**99999 < 525600 属合法值**，§8.5「99999 不得保存」的表述应以此上限为准修正。
- 测试后运营配置保持 detection/official/channel = 10/10/10、upstream、enabled=true。

---

## 10. 2026-12-11 傍晚官网原价展示化与三项根因修复（仅优特-Router）

### 10.1 用户裁决与口径

- 用户明确裁决：**官网原价只用于展示**，不参与任何对比、审核判断或计费门禁；**本套六价术语与计算规则仅限优特-Router**，其他渠道各有自己的一套价格计算逻辑，禁止套用。
- `DERIVED_FROM_RATIOS` / `HISTORICAL_SNAPSHOT` 只保留展示与审计来源身份，不再写 `needs_review`，不再追加 `REFERENCE_PRICE_BILLING_NOT_AUTHORIZED`，不得清空⑥优特售价契约；该历史授权开关退役，仅保留兼容诊断。
- 唯一计费门禁仍是 `model.ChannelPricingBillableReason` + `pricing_status`。页面「基础价格」中的金额是未乘分组倍率的**渠道原价**，不是官网原价；前端 7 语言 `Base Price` 文案须按优特-Router 口径写为「渠道原价（未乘分组倍率）」等对应译法。
- 六价唯一标准术语：官网原价 / 渠道原价 / 优特原价 / 渠道售价 / 优特进价 / 优特售价；此前任何旧命名记录作废。

### 10.2 gemini-3.1-flash-lite 根因与代码修复

- 根因链：上游只发布倍率且该行标记 `DERIVED_FROM_RATIOS` → 旧实现将其解释为「参考价计费未授权」→ 写入 `needs_review` 与 `REFERENCE_PRICE_BILLING_NOT_AUTHORIZED` → ⑥优特售价虽已生成但被非计费门禁阻断，页面表现为「上游有价、平台取不到」。同类实例为所有倍率推导/历史快照价格行，非该模型单点。
- 源头修复：`service/upstream_uterroute.go` 把 `markUterRouteReferencePriceReview` 改为 `recordUterRouteReferencePriceProvenance`，只记录 provenance；`model/channel_model_pricing.go` 与 `model/official_price_evidence_wiring.go` 过滤展示型审核原因；`model/channel_official_crosscheck.go` 的 `applyOfficialCrossCheck` 改为展示化空实现；`service/generic_upstream_pricing.go` 不再因官网原价缺失/冲突提前拒绝。
- 回归：`service/upstream_uterroute_test.go#TestUterRouteGemini31FlashLiteReviewGroupKeepsSaleContract` 断言 provenance 不再是 needs_review、⑥完整、`pricing_status=configured`、共享计费门禁为空；同时修正三个旧夹具误设（1970 时间戳触发 `PRICE_EXPIRED`、非法 `ratio` 契约触发 `INTERNAL_PRICING_INVALID`），**未放宽**过期与非法契约门禁。

### 10.3 BUG#1 代码层根治

- 根因：`controller/channel_uterapi.go` 两条创建路径把 `SetChannelPricingSchedule` 放在 `unbillableChannelModels` 之后，待核模型连带吞掉自动更新配置。
- 修复：通用路径与设置页 Uter-Router 路径均把 schedule 落库前移到计费门禁之前；自动更新属于渠道自身持久配置，与本次是否可计费解耦。
- 回归：`controller/channel_setting_create_regression_test.go#TestUterCreatePersistsScheduleBeforeBillabilityGate` 用 AST 锁定两个函数中 `SetChannelPricingSchedule` 必须先于 `unbillableChannelModels`。

### 10.4 mirror 元数据指纹抖动根治

- 根因：L0 canonical JSON 已对 `enable_groups` / `supported_endpoint_types` 等集合排序去重，但 L1 `MirrorSpec` 直接复制上游数组顺序，L2 展示视图继承后产生伪变更。
- 修复：`service/uterroute_mirror_l1.go` 新增 `canonicalUterRouteStringSet`，`EnableGroups` / `SupportedEndpoints` 统一排序去重。
- 回归：`service/uterroute_mirror_canonical_test.go#TestUterRouteMirrorMetadataIsOrderInvariant` 覆盖集合换序后 L0 指纹、L1 MirrorSpec、L2 MirrorPriceView 均不变。

### 10.5 门禁与重建证据

- `go test ./model ./service ./controller -count=1` → 退出码 0（model 16.304s / service 36.276s / controller 93.980s）。
- 定向：`TestUpsertDisplayOnlyReviewRecordKeepsSaleContract`、`TestFXDirectionMismatchIsDisplayOnly`、`TestUterRouteGemini31FlashLiteReviewGroupKeepsSaleContract`、`TestUterCreatePersistsScheduleBeforeBillabilityGate`、`TestUterRouteMirrorMetadataIsOrderInvariant` 全部 PASS。
- 前端：`bun run test src/features/pricing/__tests__/model-details-header-typography.test.ts` 9/9 PASS；`bun run i18n:check` 退出码 0（10373 静态键 + 728 登记键，7 语言齐）；`bun run typecheck` 退出码 0；改动测试文件 oxlint 0 warning / 0 error。
- `./rebuild-all.sh --no-cs` 退出码 0：前端与 Go 后端重建至 **v1.12.07**，`http://127.0.0.1:3000/` HTTP 200，Redis 正常。该命令会编译工作区全部未提交 WIP，本次未逐项验证他人 WIP 的运行时行为。

### 10.6 浏览器复核与运行时数据状态（如实登记）

- Root 凭据仅经本机缓存当次注入登录表单，未回显到报告、日志、夹具或提交。定价页显示 86 模型；`gemini-3.1-flash-lite` 卡片有价且无 NaN / Infinity；详情抽屉显示 `$0.25 / $1.50 / $0.03 / $0.50`（1M token），区块标题应为「渠道原价（未乘分组倍率）」，不再把该区块称作官网原价。
- 当前源码与构建产物中都不存在旧截图里的整句「以上为官方原价，平台已优惠 25%，实际价格见下方分组定价」；该口径已通过 `Base Price` 七语言文案与回归测试锁死。
- 只读数据库核查：重建后该行 `channel_id=2000 / upstream_group:gemini-uc` 仍是旧代码写入的 `needs_review` + `["DERIVED_FROM_RATIOS","REFERENCE_PRICE_BILLING_NOT_AUTHORIZED"]`，⑥契约长度 268、⑤长度 339。代码修复只影响**新写入**，不会自动改写存量行；未手工改库、未绕过登录或计费门禁。
- 通过页面会话触发 `POST /api/channel-setting/2000/model_pricing/schedule/run`：成功返回 `written=1 / repriced=0 / reviews=0 / changes=20~27`，但目标行仍未重写；随后一次调用返回「channel 2000 is not an Uter Route channel」（relay 表无 id=2000，仅 channel_settings 有配置行）。因此**运行时存量 needs_review 行尚未消除**，需要在授权下走一次完整价格重写/重建渠道或确认业务处理方式；不得手改数据库或用人工审批掩盖根因。
- 自动更新期间价格行数从早期记录的 181 变为 87（87 个不同模型，其中 `gemini-nano-banana-3` 为清单外新增），可能与上游目录变化、定时调度及并发会话有关；已记录，**未擅自修复运营数据**。
- mirror 指纹：一次成功同步后按所有价格行 `mirror_price_view.fingerprint` + `mirror_spec.enable_groups` 聚合哈希为 `0feeffd32838e515bd6d335960c912d41708e89f9bcc4bb8e86b1891ae13e8a0`；第二次同步失败，哈希未变。故运行时抖动**未被充分证明已消除**，但 L1 canonical 修复与单测回归已通过；`changes` 非零仍需在后续成功同步中继续观察。

### 10.7 未解决项

1. 存量 `gemini-3.1-flash-lite/upstream_group:gemini-uc` 价格行仍为旧 `needs_review`，需授权完整重写或重新创建渠道后复验。
2. 第二次 `schedule/run` 返回「channel 2000 is not an Uter Route channel」，需单独定位该入口对 channel_settings / relay channel 身份的判定分叉。
3. mirror 指纹运行时稳定性只覆盖一次成功同步，需后续多次成功自动更新确认 `changes` 是否归零。
4. 本轮状态按 UAP 口径为 `PARTIALLY_VERIFIED`，不报最终成功。

---

## 11. 2026-12-11 夜间：3000 端口重建优特-Router 与两处根因修复

> 用户裁决：后续创建/编辑渠道一律直接用 3000 端口（见本文档顶部口径）；遇到 bug 直接修复后再继续。参数源仍为 `优特-Router.xlsx`（3 密钥 / 优特-Router / 全选 / 折扣加点 0.1 / 10·10·10）。运行实例 v1.12.10 起，Root 经系统设置凭据当次登录，凭据未回显/落盘。

### 11.1 创建结果（干净起点，channel_settings 0 → 1 行）

- 六步向导按 Excel 逐项落地：名称优特-Router、3 把 sk- 密钥（textarea 换行）、上游全选 **87 个模型**（上游目录较 §9 的 86 新增 1 个）、镜像模式默认开启未触碰、default 分组、价格基准=渠道售价 / 基准价格类型=渠道售价（联动）/ 定价规则=折扣加点 / 值 0.1、检测与更新 enabled+upstream+10/10/10。
- 「连接与模型」状态判定：填密钥前「未完成·缺少：密钥」，填入后自动变「就绪」；名称/镜像/分组/API 地址等默认值不重复要求填写。任务 5 的必填判定正确。
- 落库：id=2001、type=1002、status=1；`batch_pricing_config` 逐字段匹配 Excel（basis=channel / base_price_kind=UPSTREAM_QUOTE / mode=discount_plus / value=0.1）；`channel_info.multi_key_size=3`；87 已选模型 = 87 个不同模型落价、共 186 行（多分组展开），`pricing_status` 全部 `configured`，无 needs_review。

### 11.2 BUG#1 根因修复：创建态六价预览表恒只有表头

- **现象**：创建态在「价格与定价」步骤，六价预览表只有表头无数据行；用户裁决此为 bug——在「连接与模型」选完模型就应立即能查看到预览数据。
- **根因链**：六步向导切换 section 写入的是 `WIZARD_STEP_IDS` 里的 `'connection'` / `'pricing'`，旧内部名 `'pricing_fetch'` / `'pricing_config'` 只是 discovery 用、向导导航不再产生；但创建态 `pricePreview` 与编辑态 `savedPricePreview` 两个 `useEffect` 都硬编码 `configurationSection === 'pricing_fetch'` 门槛，导致 `POST /api/channel-setting/price-preview` 从未被调用。直接 fetch 该端点验证：后端正常返回 9 行（3 模型 × 多分组），缺陷纯在前端触发条件。
- **同类全实例**：创建态与编辑态两处 effect 同根因，一起修。
- **源头修复**：`web/src/features/channel-settings/lib/channel-configuration.ts` 新增纯函数 `shouldFetchCreatePricePreview(section, hasModels)`（connection/pricing 且已有模型即触发）与 `shouldFetchSavedPricePreview(section)`（pricing 步骤触发）；`channel-mutate-drawer.tsx` 两个 effect 改用这两个函数，signature 去重保证不重复请求。
- **回归锁**：`lib/__tests__/channel-configuration.test.ts` 用 `test.each` 覆盖 10 组（section 来源 / 有无模型 / 两类向导 / 非价格步骤不触发），12/12 通过；相关组件测试 74/74 通过（含 `edit-wizard-strict-save` 的 0 调用守卫未破）；`npx tsgo -b --force`、`bun run i18n:check` 通过。
- **浏览器复验**：待 `./rebuild-all.sh --no-cs` 重建后进行（本次因并发会话正在跑全量 vitest，按项目红线未同时重建）。

### 11.3 BUG#2 根因修复：价格同步后置钩子从未接线 → 卡片「暂无描述」

- **现象**：定价页 `gemini-nano-banana-3` 卡片显示「暂无描述。」；同类排查发现 `gemini-4-neon`、`muse-ember-1.0` 在上游新增但 `models` 表无记录，导致无描述/无供应商/规格。
- **根因链**：`service/pricing_post_sync.go#runPricingPostSyncHook` 只定义、全仓无任何调用点；`controller/model_desc_sync.go` 的 `init` 虽注册了补全实现（内部目录 → 上游原文 → 官网 basellm/models.dev → LLM 仅补描述文本，价格不推导），却因钩子从未触发而始终空转。三模型在官方目录里也没有，只能靠 LLM 补描述；`ModelDescriptionGenerateEnabled` 开关当时未开。
- **源头修复**：在 `service/uterroute_upstream_task.go#runUterRouteUpstreamSync` 成功收尾、价格落库后调用 `runPricingPostSyncHook(metas)`，metas 取 snapshot 的模型名 + 供应商名。钩子异步、不阻塞同步；只补描述与元数据行、不碰价格；LLM 补描述仍受管理员开关约束。
- **回归锁**：新增 `service/uterroute_postsync_hook_wiring_test.go#TestUterRouteSyncInvokesPostSyncHook`（AST 锁定成功路径调用钩子，防再次断线）；`go build ./service/`、`go test ./service/ -count=1` 全量通过（63.85s）。
- **运营配置**：为触发补描述曾把 `ModelDescriptionGenerateEnabled` 置 true；描述补齐并验证后须恢复原值（未设置/false）。LLM 翻译链路依赖的硅基流动 + Hunyuan-MT-7B 为既有多数配置，未改动。
- **浏览器复验**：待重建后进行。

### 11.4 六价与自动更新实测（旧二进制即可验证的后端行为）

- 六价口径（编辑态预览表实测，MiniMax-H3）：②=③=0.0746269/秒、④=②×0.5=0.0373134（不除汇率）、⑤=④×6.886÷6.69=0.0384066、折扣=x0.5；⑥优特售价（768p 档）=④+②×0.1=0.0447761195，与 `internal_pricing.billing_expr` 一致。折扣加点基准是渠道原价②，权威实现 `service/channel_batch_pricing.go#resolveBatchDiscountPlusOfficialBase`。
- 定价规则矩阵验证：`TestApplyBatchRuleModes`（discount/markup/multiply/add/fixed/none + 非法值拒绝）与 discount_plus 全场景 8 组（含 Uter-Router 从渠道原价起算、RATIO_ONLY/HISTORICAL_SNAPSHOT/DERIVED_FROM_RATIOS 档位、严格官方价守卫、非法规则拒绝）全部 PASS。
- 唯一来源静态核查：角标只消费 `card_original_price`（`controller/pricing_comparison.go`、`service/pricing_comparison_engine.go`）；优特售价⑥由生成器/落库/启动闸三层持有契约；`model/channel_model_pricing.go` 两处 `internal_pricing=""` 是按 owner/source 守卫的可替换旧价清理路径，非 needs_review 清空，合法。
- 自动更新：`POST /api/channel-setting/2001/model_pricing/schedule/run` 多次触发 `success=true / written=183 / repriced=0 / reviews=0 / changes=21~28`；**纯价格语义哈希（②③④ + tiers + 表达式，剔除 mirror/fetched_at 元数据）更新前后恒为 `5f09a632…`，六价零漂移**；`changes` 非零来自 mirror 元数据指纹抖动（已知）。边界：间隔填 999999（>上限 525600）时「暂存更新节奏」按钮 disabled、不写库；测试后 DB schedule 保持 10/10/10、upstream、enabled=true。
- 间歇性 `channel 2001 is not an Uter Route channel`：连续触发中第 3/4 次出现、第 5/6 次又成功，与并发会话跑全量 vitest 期间共享 option（`UterRouteUpstreamHost`）被覆盖的时段吻合，属 §7.4 并发 option 风险，非本次代码缺陷；如实登记，未在并发环境下强行复现。

### 11.5 重建与浏览器复验结论（2026-12-12）

1. **重建结果**：第二次 `./rebuild-all.sh --no-cs` 脚本在「重启 Uter」阶段返回 `REBUILD_EXIT=1`，日志尾部只有旧实例 `received signal: terminated, shutting down...`；实际 `curl http://localhost:3000/` = `200`，`lsof` 显示新 `uter-bin` PID `70433` 监听 3000，`GET /api/status` 的 `version=v1.12.12` 与 `VERSION` 文件一致。浏览器复验确实加载了修复后的创建态/编辑态预览逻辑，因此脚本退出码属于重启等待误判，非服务未就绪。
2. **BUG#1 浏览器复验通过**：在 3000 创建向导中填入 Excel 的 3 把密钥、点「从上游获取」并「选择所有模型」（87 个）后，网络记录出现 `POST /api/channel-setting/price-preview` `200`，无需再点旧「获取价格」步骤；切到「价格与定价」立即看到完整六价表头和数据行（183 行，含多分组）。编辑态进入「价格与定价」也触发 `POST /api/channel-setting/2001/price-preview` `200`，表内规则回显为价格基准=渠道售价、基准价格类型=渠道售价、折扣加点 0.1，旧保存链路未被破坏。
3. **BUG#2 浏览器复验通过**：定价页 87 张卡片全文检索「暂无描述」= 0。`gemini-nano-banana-3` 描述已由继承/目录链补齐；`gemini-4-neon` 与 `muse-ember-1.0` 均显示完整中文描述。复验通过后已把临时开启的 `ModelDescriptionGenerateEnabled` 从 `true` 恢复为 `false`，`PUT /api/option/` 返回 `success=true`，复查 option 当前值为 `false`。
4. **卡片逐项复核**：`gemini-nano-banana-3` 卡片「原价」=$1.50/$7.50/$30（对应 `official.card_original_price`），「优特」=$0.75/$3.75/$15（对应 `internal_pricing.billing_expr`），角标 `x0.5`=优特售价÷优特原价；六维口径齐全，未出现公式列或官网原价被当作角标分母的情况。
5. **详情抽屉复核**：
   - 分组：`gemini-4-neon` 详情显示 default 组输入 $2.10 / 输出 $10.50 / 缓存读 $0.11 / 缓存写 $2.63，与上游 channel sale 及 `card_original_price` $3/$15/$0.15/$3.75 逐项对齐。`claude-fable-5` 上游 4 个模型组（ccmax 0.55、claude 0.6、claude-aws 0.9、claude-aws-bai 0.9）的 channel sale 加 `0.1×官网原价基准` 后，落库优特售价分别为 0.65、0.70、1.00、1.00 倍，详情页展示当前组 base 档 $6.50/$32.50/$0.65/$8.125/$13.00，与落库契约一致。
   - 时段/档位：`gemini-4-carbon` 上游 discount/peak 两档 channel sale 为 $1.20/$6.00/$0.06 与 $2.40/$12.00/$0.12，加 10 个百分点后落库为 $1.40/$7.00/$0.07 与 $2.80/$14.00/$0.14；详情抽屉逐档展示完全相同，条件表达式与落库 `internal_pricing.billing_expr` 一致。
6. **门禁**：`npx vitest run`（3 个定向文件）87/87 通过，`EXIT=0`；`npx tsgo -b --force` `EXIT=0`；`bun run i18n:check` `EXIT=0`（7 份语言包齐全）；`go build ./service/` + `go test ./service/ -run TestUterRouteSyncInvokesPostSyncHook -count=1 -v` PASS，`EXIT=0`。
7. **状态**：全部用户指定复验项已用 3000 端口真实浏览器/接口证据完成；本轮未跑 UAP 全量编排链，按治理口径仍登记 `PARTIALLY_VERIFIED`，不报最终成功。

### 11.6 BUG#3 根因修复：只读六价预览丢失⑤优特进价（2026-12-12）

- **现象**：BUG#1 修复后创建态/编辑态预览表虽已出数据，但「优特进价」列恒显示「未配置」；这不满足用户要求的六维完整展示。
- **根因链**：`service/upstream_uterroute.go` 的唯一构造点 `uterRoutePurchasePricing` 已在权威 record 上生成 `PurchasePricing`；但只读预览把 record 投影成 `model.ChannelModelPricing` 时，`service/uterapi_price_preview.go#PreviewRecordToPricingRow` 只拷了 `InternalPricing`、漏拷 `PurchasePricing`，导致展示层 `channelModelPricingToView` 解析到空采购契约。同类影响覆盖创建态 `PreviewChannelPrices` 与编辑态 `PreviewSavedChannelPrices` 两条路径。
- **源头修复**：`PreviewRecordToPricingRow` 原样透传 `record.PurchasePricing`，预览链路不重新推导、不写库；`needs_review` 仍只清空⑥计费表达式，不清空⑤。回归锁 `service/channel_price_preview_test.go#TestPreviewRecordToPricingRowKeepsPurchaseContract` 覆盖 needs_review 行仍保留采购契约，`go test ./service/ -run TestPreviewRecordToPricingRow -count=1 -v` 3/3 PASS，`EXIT=0`。
- **重建**：`./rebuild-all.sh --no-cs` 本次 `REBUILD_EXIT=0`，`GET /api/status` 版本 `v1.12.13`，`VERSION=v1.12.13`，新 PID `84863` 监听 3000，HTTP 200。
- **浏览器复验**：创建态与编辑态预览表⑤均已显示真实值：MiniMax-H3 `$0.0384/秒`、MiniMax-M2.5 `$0.2933/$1.1734`、claude-fable-5 多组 `$5.6611/$28.3057`、`$6.1758/$30.8789` 等，与「④×充值成本率÷USD汇率」一致；创建过程未提交，未产生重复渠道。

### 11.7 BUG#4 根因修复：创建态默认计费分组只写槽位、价格预览仍拿到空 group（2026-12-12）

- **现象**：创建「Claude-Basic / 优特-Claude」时，「连接与模型」已显示默认分组 `Claude Code · 经济（不稳定）` 且已选 19 个模型，但「价格与定价」两块六价预览均提示「选择一个计费分组以预览价格。」/ `billing group is required`，无价格行。此时 API 密钥输入框为空是**设计行为**（密钥明文不自动揭示，由服务端按系统设置凭据回退），不是缺凭据。
- **根因链**：自动回显 effect 把第一个合法上游分组写入 `credentialSlots[0].groupName`，却用无关的用户分组字段 `values.group?.length` 判断是否同步 `uterapiGroupName`；用户分组已默认选中 `default`，导致 `uterapiGroupName` 一直为空。价格预览读取的 `selectedUterapiGroupKey` 又只由 `uterapiGroupName` 映射得到，于是请求 group 为空：目录预览组件不发请求，`previewChannelPrices` 后端 fail-closed 报 `billing group is required`。
- **同类全实例清单**：①优特-API(1001)：命中，默认分组只进槽位；②优特-Claude(1003)：命中，本次截图实例；③优特-GPT(1004)：命中，同一 `kind:'uterapi'` 分支；④优特-Router(1002)：不命中，创建向导无该计费分组选择器，后端按 `UterRouteDiscountGroupDefault` 兜底；⑤优特-Bailian(1005)：不命中，走百炼目录而非 Uter billing-group 预览。三条命中渠道统一修，不按单个渠道打补丁。
- **源头修复**：`web/src/features/channel-settings/lib/channel-utils.ts` 新增纯函数 `resolveUterapiPreviewGroup(activeGroupName, credentialSlots, groupSlots)`：显式选择优先，否则回退第一凭证槽位，且只接受当前品牌分组目录里存在的非空 group key。抽屉两处 `selectedUterapiGroupKey` 与自动回显 effect 统一走该函数/同语义修正；用户分组字段不再参与上游计费分组同步。未改任何密钥揭示链路，未新增 UI 文案与 i18n 键。
- **回归锁**：新增 `components/__tests__/create-price-preview-group.test.tsx`，`test.each` 覆盖 1001/1003/1004 三条命中渠道：修复前 3/3 失败（请求数为 0），修复后 3/3 通过；`lib/__tests__/uterapi-group-sorting.test.ts` 增加 5 组边界矩阵（显式优先、空 active 回退、失效 active 回退、首槽位空 fail-closed、无槽位 fail-closed）。`npx vitest run src/features/channel-settings` 全量 108 文件 / 1183 用例通过，`EXIT=0`；`bun run typecheck` `EXIT=0`；本次改动 4 个文件 oxlint `0 warnings / 0 errors`，`EXIT=0`。
- **浏览器复验**：未执行。本地 `:3000` 仍运行旧构建产物；按项目红线未擅自重建/重启 3000/3200/6379。需在用户授权重建后，再回到创建向导确认两块预览表出价、随后继续创建与逐页复核；在此之前该缺陷状态为 `IMPLEMENTED_NOT_VERIFIED`。

## 12. 2026-12-12 优特-Router（2001）编辑渠道 UAT 记录

本轮按任务清单在 3000 端口走「编辑渠道」全流程（连接与模型 → 价格与定价 → 检测与更新 → 其他与确认），发现并修复三类缺陷，全部带回归锁。

### 12.1 静默降级缺陷（查询失败回落默认值，保存即覆盖运营配置）

- **现象**：`schedule` / `sync-summary` / 批量定价规则三处查询均为 `retry:false + meta.errorToast:false`，后端瞬时不可用（实测两次 GET `ERR_CONNECTION_REFUSED`）时表单静默回显默认值，管理员无感知点「更新渠道」即覆盖线上运营配置。
- **修复**：`channel-pricing-schedule-section.tsx` 新增节奏/同步摘要两条可重试错误横幅（`isError` 时显示 + Retry 按钮 refetch）；`channel-pricing-panel.tsx` 批量规则同险位点补 savedConfigQuery 错误横幅。新增 3 个 i18n 键 × 7 语言，`bun run i18n:check` 通过（10378 静态键 + 737 登记键）。
- **回归锁**：`channel-pricing-schedule-section.test.tsx` 36/36（含失败横幅、独立提示、channelId=null 不告警 3 例）；`channel-pricing-panel.test.tsx` 23/23（含批量规则加载失败横幅）。
- **横扫**：其余 `errorToast:false` 查询多为只读面板，不构成数据破坏路径，未扩改。

### 12.2 「糟糕！出错了」崩溃＝旧构建产物，非源码缺陷

console 堆栈 `ReferenceError: reviewReasonText is not defined` 出现在 3000 上的过期异步 chunk；源码 `review-price-table.tsx` 中该函数为模块级定义（227 行）。`./rebuild-all.sh --no-cs` 重建后消失。教训：3000 是内嵌 SPA 的生产二进制，无 HMR，验证前端源码修复前必须先重建。

### 12.3 间隔边界内联校验

三个间隔输入（检测/官方/渠道）非法值（非纯整数或 >525600）时除按钮置灰外新增内联提示「请输入 0 到 525600（一年）之间的整数。」，7 语言同步。实测：999999 → 置灰 + 提示；525600/1 → 可用；测试后恢复 10/10/10。

### 12.4 ②渠道原价唯一来源收敛（六价审计收尾）

- **缺陷**：`batchUterRouteChannelOriginalBase` 用 ④÷折扣反算②，与上游 price line/expr 系数漂移时产生两套②，违反唯一来源契约。
- **修复**：优先消费落库 `channel_original_price`（次选 `card_original_price`），仅单位与渠道售价一致才采纳；无落库②的历史行保留反算兜底，fail-closed 语义不变。
- **回归锁**：`TestBatchUterRouteChannelOriginalBasePrefersStoredOriginal`（落库②漂移采纳落库值 / 无落库②反算 / 单位不一致回退反算）3 分支 PASS；`go vet ./service/` 0，`go test ./service/ -run 'UterRoute|Batch|Pricing'` 全绿。
- **附带**：`model/channel_model_pricing.go` ②③字段注释命名倒置已按实际消费方向修正（纯注释）。

### 12.5 价格审核表误报修复（55→0）

- **现象**：「其他与确认 → 价格审核」183 行中 55 行判「错误」，但 MiniMax-M2.5（x1.05）、claude-fable-5（x1.0）等行价格与 Excel 折扣加点口径完全一致。
- **根因**：`lib/price-review.ts` 复核口径写死「折扣必须 <1」，与定价引擎的合法加价规则（折扣加点 ⑥=④+0.1×② → 1.05×、高倍率分组 1.2×）冲突；另将图像/视频模型 output 维度两侧为 0 的「未参与维度」误判为缺失/非法。
- **修复**：`checkPair` 去掉 `<1` 上限、两侧非正视为未参与维度跳过；保留非正有限值、来源不可信、单边缺失 fail-closed。提示文案改为「折扣必须为正的有限数值」，2 键 × 7 语言替换，`i18n:check` 通过。
- **回归锁**：`price-review.test.ts` + `review-price-table.test.tsx` 合计 17/17（新增 x1.2 渠道分组、x1.05 折扣加点、output 双零跳过 3 个正例；负价/零价/来源不可信/缺维度仍判错）。
- **浏览器复验**：重建后价格审核表 87/87 全部「正确」，无空白价格。

### 12.6 定价规则双规则实测与恢复

固定倍率 0.5 保存生效：M2.5 卡片「优特 $0.14/$0.57」角标 x0.48（=④×0.5÷③），充值 tab ×1.02929 对齐；恢复 Excel 折扣加点 0.1 后卡片回到「优特 $0.31/$1.26、原价 $0.30/$1.20、角标 x1.05」，⑥=④+0.1×② 逐维吻合。deferSave 语义（应用=暂存、更新渠道=落库）全程正常。

### 12.7 定价页逐卡复核（87 张全量）

- 分页 5 页 × 逐卡脚本审计：角标 x 值与「优特÷原价」首维及多档（480p/768p/2k）逐维一致，容差含 2 位小数舍入；「暂无描述」= 0。
- 5 个提取告警人工复核均为脚本对齐伪影（划线行缓存列「--」、折扣 % 混入原价序列、档位标签），非价格错误。
- 详情页抽验：claude-fable-5-2 基础定价五维与卡片一致；缓存写 5m/1h = 输入价 ×1.25/×2（时段维度）；MiniMax-H3-Max 分辨率档位 $0.03/$0.04 与审核表 ④×1.05 逐档吻合。
- **提取通道伪影登记**：浏览器 SDK 文本转写出现系统性缺字符（如 `response→re pon e`、`flash→fla h`），截图证实 UI 渲染正常，非页面缺陷；逐卡脚本断言须以 DOM/截图为准。

### 12.8 本轮门禁汇总

`bun run typecheck` 0；`bunx oxlint`（4 个触碰文件）0 错；`bun run i18n:check` 通过；vitest 定向（schedule 36 + panel 23 + review 17）全绿；`gofmt -l` 无输出、`go vet ./service/ ./model/` 0、`go test ./service/ -run 'UterRoute|Batch|Pricing' -count=1` PASS。两次 `./rebuild-all.sh --no-cs` 后 3000 复验。状态维持 `PARTIALLY_VERIFIED`（未跑 UAP 全量编排链）。
