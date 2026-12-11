# 渠道创建标准操作流程（新流程，2026-12-10）

> 适用范围：「系统管理 → 渠道管理 → 渠道设置」新建 Uter-API、Uter-Router、Uter-Claude、Uter-GPT；阿里百炼仍走通用草稿/发布链路，但自动更新与价格读取已与设置页 id 空间对齐。
> 真相源：当前源码、接口响应体、数据库落库结果。旧版「先建草稿、再分别保存规则、最后 publish」只描述通用渠道创建，不能用于 Uter 专属直创渠道。
> 状态：Uter-Router 浏览器端到端创建、六价核验、定价页卡片/模型详情页视觉复核、人工触发自动更新均已完成，并在包含修复的运行二进制上复验；自动更新 id 空间缺陷与待核模型⑤缺字段缺陷已修复并通过 Go 回归。2026-12-11 用户再次修正⑤为「④×充值成本率÷USD汇率」后，实现与回归锁已同步，存量价格行仍需重新同步回填后复核。UAP 总体状态仍按 `PARTIALLY_VERIFIED` 管理。
> 2026-12-11 从零重建作业：清空 2000/2001/2002 后按 `优特-Router.xlsx` 重新创建 2001（type 1002，86 模型，多密钥×3，镜像开启，折扣加点 0.1，interval 10/10/10，同步 upstream）。创建时发现并根治「多分组价格行在落库前二次验证被误判重复身份而整批拒绝」缺陷（详见 §8）；修复后 184/184 行全部通过验证、86/86 模型落价。渠道 `pricing_mode=CHANNEL_SCOPED_PENDING` 是唯一未激活项，根因为 `gemini-3.1-flash-lite/gemini-uc` 的 `needs_review` 分组按 §1.1 步骤 8 计费门禁拒绝发布，属设计预期（放宽会突破计费安全红线），需运营确认后单独处理。详见 §8。

---

## 0. 安全与纪律

1. 真实 API 密钥、Root 密码只能从运营提供的凭据表和系统设置揭示链路当次读取，禁止回显、写日志、写报告、写项目记忆或提交信息。
2. 浏览器自动化只使用独立会话；ref 必须写成 `@eN`。密钥输入用 DOM 原生 setter 触发 `input` / `change`，不从截图转录。
3. 运营手填数据（名称、图标、简介、支付参数）不得自动替换；同步只给新建记录提供初始值。
4. 本机存在并发会话：提交前 `git status` 核对，禁止 `git add -A`；提交后核对 `git show` 仅含预期文件。
5. 修改源码后本地 `:3000` 不会自动生效；使用 `./rebuild-all.sh --no-cs`，不要手动 kill launchd 托管的 3000/3200/6379。
6. 渠道 id 分两套：`channels` 为普通渠道；`channel_settings` 当前从 `model.ChannelSettingIDBase = 2000` 起（旧资料中的 `100000000` 是迁移前口径，已作废）。价格、同步状态按裸 id 存储，凡是定价/自动更新共用路径必须调用 `model.GetChannelByIDForPricing(...)` 或对应页面专用 handler；禁止用裸 `model.GetChannelById` 处理设置页 id。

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
3. 获取权威上游快照：Uter-API 家族走订阅 `/api/pricing` 快照；Uter-Router 走 DreamRouter `/api/pricing` 快照。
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
   - Uter-API 家族只展示当前密钥与计费分组授权的模型；
   - Uter-Router 使用定价目录全集，不能串入其他供应商模型；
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
4. Uter-Router 使用 `UterRoutePricePreviewTable`，并按上游 `enable_groups` 展开全部有有效分组倍率的结算组（无有效 ratio 的组不落库、不可选）；其他 Uter 家族使用 `SixPricePreviewTable`。同模型多组不能只展示默认组或取最低组。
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
   - 其他 Uter 家族如存在 `pricing_error` 必须视为失败项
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
