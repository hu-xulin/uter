# 渠道创建标准操作流程（新流程，2026-12-10）

> 适用范围：「系统管理 → 渠道管理 → 渠道设置」新建 Uter-API、Uter-Router、Uter-Claude、Uter-GPT；阿里百炼仍走通用草稿/发布链路，但自动更新与价格读取已与设置页 id 空间对齐。
> 真相源：当前源码、接口响应体、数据库落库结果。旧版「先建草稿、再分别保存规则、最后 publish」只描述通用渠道创建，不能用于 Uter 专属直创渠道。
> 状态：Uter-Router 浏览器端到端创建、六价核验、定价页卡片/模型详情页视觉复核、人工触发自动更新均已完成；自动更新 id 空间缺陷与待核模型⑤缺字段缺陷已修复并通过 Go 回归。修复后的二进制重启与浏览器二次复核待授权，按 `PARTIALLY_VERIFIED` 管理。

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

1. 进入「系统管理 → 渠道管理 → 渠道设置」，点创建渠道。
2. 按运营表选择渠道种类；名称必须改掉默认提供商名。
3. API 密钥从运营表逐格读取；多密钥每行一个。托管凭据可留空，由服务端按分组回退。
4. 点「从上游获取」获取模型：
   - Uter-API 家族只展示当前密钥与计费分组授权的模型；
   - Uter-Router 使用定价目录全集，不能串入其他供应商模型；
   - 选择“全部”时，提交前仍要确认所有模型都在授权快照与价格表中。
5. 连接状态指示必须显示成功；失败时要看到明确原因，不允许空列表直接提交。

### 步骤 2：价格与定价

1. 六类价格在「价格与定价」步骤的预览表里展示，不再有独立“获取价格”步骤：
   - ①官网原价：从大模型官网直接获取的官方价，不由渠道报价反推。
   - ②渠道原价：`billing_expr` 首档表达式系数原值，`factor=1`，不含分组倍率。
   - ③优特原价：等于②。
   - ④渠道售价：② × `group_ratio` ÷ USD 汇率。
   - ⑤优特进价：④ × 充值成本率。
   - ⑥优特售价：基于 `batch_pricing_config` 定价规则计算。
2. 六价必须字段齐全：同一模型的六列不能出现某一列缺维度或缺金额；待核模型也不能因为 `needs_review` 丢失⑤。
3. Uter-Router 使用 `UterRoutePricePreviewTable`；其他 Uter 家族使用 `SixPricePreviewTable`。
4. 优特售价下拉项文案为「优特售价」，i18n key 为 `Router sale price`；七种语言都必须存在。
5. 批量定价表单也在本步骤：价格基准、基准价格类型、定价规则、值、维度必须按运营表填写。
6. 价格规则只由 `batch_pricing_config` 唯一承载；后端创建核心从该配置计算售价，展示层不得二次生成价格。
7. 官网原价、渠道原价、优特原价、渠道售价、优特进价、优特售价各自只有一个构造源，其他代码只能消费，不得自行换算覆盖。
8. 预览按钮只读上游，不写库；创建时由权威快照重新计算，避免“预览一套、落库另一套”。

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
- 六价字段齐全：①官网原价、②渠道原价、③优特原价、④渠道售价、⑤`purchase_pricing`、⑥优特售价逐项核对，维度不缺列；`RATIO_ONLY` / `DERIVED_FROM_RATIOS` 待核模型也必须有⑤。
- 数值关系逐项核对：③=②；④=②×`group_ratio`÷USD汇率；⑤=④×充值成本率；⑥由定价规则计算。

### 3.2 页面复核

- 重新打开编辑页，「价格与定价」步骤回显刚才的规则，不是默认值。
- 「检测与更新」步骤回显启用状态、模型同步策略和两个间隔。
- 定价页卡片：官方价、优特价、折扣角标、模型维度、logo、多语言均正确。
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
| `RATIO_ONLY` / `DERIVED_FROM_RATIOS` 模型缺⑤优特进价 | `needs_review` 门控把④售价契约与⑥计费契约一起清空 | 唯一构造点分别返回门控后的⑥和未门控的④；⑤=④×充值成本率，⑥仍禁止自动计费 |
| 官网原价被渠道倍率污染 | 把 `/api/pricing` 金额当厂商官网价 | ①只消费全局官方参考链；渠道金额只写②③④⑤⑥ |

---

## 5. 开发验收命令

```bash
# 后端
go build ./...
go test ./model/ ./service/ ./controller/ -count=1

# 本次缺陷定向回归
go test ./controller/ -run 'TestCheckAndPersistChannelUpstreamModelUpdatesUsesSettingsIDSpace' -count=1
go test ./service/ -run 'TestUterRouteRatioOnlyReviewRowStillMirrorsPurchaseCost|TestUterRouteChannelPricingRecordsWritePurchaseCost|TestUterRoutePurchasePricing' -count=1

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
- `service/upstream_uterroute_test.go`
  - `TestUterRouteRatioOnlyReviewRowStillMirrorsPurchaseCost`：待核比值价模型⑥仍受门控，但⑤必须从④生成且满足⑤=④×充值成本率。
  - `TestUterRouteChannelPricingRecordsWritePurchaseCost`、`TestUterRoutePurchasePricing*`：覆盖正常价、无折扣 fail-closed、表达式逐维缩放与非法因子拒绝。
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
