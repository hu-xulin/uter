# Uter × 上游 new-api 差距重扫报告（2026-12-07）

> 上游：`QuantumNous/new-api` @ `6e40d9a639ff048ac4e0ac6634b724a8c16215cb`（2026-12-05 15:26 CST）
> 上次基线：`ce8fc49e4b1a874aa917dce4f1a8416c52ec8ec0`（2026-11-17，见 `upstream-gap-register.json`）
> 中间快照：`669d774976369e986f03b6e24fff1042f6f94832`（2026-11-17）
> 方法：`git fetch newapi-upstream main` 只读获取 → 提交主题分类 → 文件级差集 → 关键项 Uter 现状核对。全程未 merge、未写入任何业务代码、未改库、未重启服务。
> 结论口径：`PARTIALLY_VERIFIED`；移植范围须用户确认后按批次执行，禁止整仓 merge。

---

## 1. 总览

- 自上次基线：`50` 个提交，`241` 个文件变更，`+14603 / -6295` 行。
- 变更目录分布：`web` 73、`pluginkit` 35、`relay` 30、`relaykit` 24、`controller` 22、根 15、`model` 11、`service` 9、`middleware` 9、`pkg` 8、`router` 5、`common` 5、`plugins` 4、`i18n` 4。
-性质：以**插件体系重构（pluginkit 独立模块）**、**渠道插件路由开关**、**模型广场排序**、**市场插件批量更新**、**一批 relay/billing 缺陷修复**为主。

---

## 2. 新功能（feat）清单与 Uter 现状

| # | 上游提交 | 功能 | Uter 现状 | 建议批次 |
|---|---|---|---|---|
| F1 | `944464420` / `92866e5ea` | 插件渠道可按渠道开关提供商插件路由（`enabled_by`） | 无 `pluginkit/`、无 `web/.../plugin-channel-routes.tsx`、`lib/plugin-routes.ts` | P1 · 需评估 |
| F2 | `bea361647` | 路由转换器支持 OpenAI Responses → Anthropic Messages | `relaykit/relayconvert` 已有同名目录，需逐函数核对是否含此转换 | P1 · 核对 |
| F3 | `d6ab606bd` | MiniMax-H3-Max 视频：专属时长/分辨率/usage | 上游 relay 变更，Uter 无对应映射 | P2 |
| F4 | `c27abf362` | 模型广场推荐顺序 + 按用量排序 | 无 `service/model_square_order.go`、`setting/.../model_square_setting.go`、排序弹窗 | P2 |
| F5 | `def76a60d` | 放宽插件响应与 JSON 克隆大小限制 | Uter 有 `jsonStateBudget` 约束，属计费/安全边界，需专项评估 | P1 · 安全 |
| F6 | `ede88eb1c` | 批量更新已安装的市场插件 | 无 `marketplace-updates-dialog.tsx` / `marketplace-update-row.tsx` / `marketplace-install.ts` | P2 |
| F7 | `ac1330c5c` | Kling 4.0 的 4:3 / 3:4 尺寸映射 | relay 映射缺失 | P2 |

注：`92866e5ea` 曾引入 `enabled_by` 后由 `5456425f9` 回滚，最终以 `944464420` 的"按渠道开关"形态落地，移植时以最终形态为准，勿移植被回滚版本。

## 3. 结构性变更

- **pluginkit 独立模块**（`0c1be7b1a`）：新增 `pluginkit/`（35 文件，含 go.mod/go.sum），把插件 API v1 从主仓拆成独立模块。Uter 现无此模块，`pkg/jsplugin` 是自己的实现。此为架构级分叉，**不建议整体照搬**，只按 F1/F5 抽取所需契约。
- **relaykit 多处修复**：Gemini thinking levels、Claude schema oneOf/anyOf/allOf 扁平化、Gemini usage cached tokens、Claude chunk data frame 细节等 —— 多为 bug 修复，见 §4。
- **i18n**：4 份 YAML（上游用 YAML，Uter 用 `web/src/i18n/locales/*.json` 七语言）；按项目约定需人工映射到 JSON，禁止覆盖式同步。

## 4. 缺陷修复清单（按功能域，供选择性移植）

- relay：`080997bf2` Claude 流开始后不换渠道重试；`16369071a` `/pg/` 路径归一；`50a976702` 全部分组缺模型返回 404；`bea361647` Responses→Anthropic；`3546e9382` GPT-6.2 参数规则。
- relaykit：`5ff8157dd` schema oneOf 扁平化；`5f8525d83` thinking_tokens 映射；`c53dcf335` Gemini cached tokens；`a85f7e844` Gemini 4 thinking 家族前缀；`e8c6a5d95` Gemini 文本拼接。
- billing：`1c0b4d647` 订阅超额在结算时封顶（非拒绝）——涉及 Uter 计费红线，须专项评估，**默认不移植**。
- middleware：`5911c8cca` 取消的 Redis 限流检查以 499 中止。
- task：`0d0d396f4` 通过状态索引找未完成任务；`48f9df96e` 私有渠道媒体下载；`5cc159213` 纯文本 multipart；`4407b8470` 满进度仍轮询。
- channels：`f0c94957f` VolcEngine 上游模型发现。
- web：`6e40d9a63` 自定义页脚 HTML 消毒渲染（安全，建议移植）；`81c1fd20e` 排序弹窗延迟读系统选项；`8542c9d64` 模型广场私有分组；`bb30732b8` 缓存计费分类统一。
- payment：`1a395c76a` Epay RSA 回调校验 partner ID（支付安全，建议移植）。

## 5. 需求3参照：渠道创建界面/流程（已核实）

- 上游最新 `channel-configuration.tsx` 为**四步**：`Connection & Models` / `Routing & Mapping` / `Request & Response` / `Other Settings`。
- Uter 并发会话已新增 `UpstreamChannelConfiguration` 四步实现，步骤标签与结构基本一致。发现的偏差：

| # | 偏差 | 上游 | Uter | 处理建议 |
|---|---|---|---|---|
| C1 | other 步骤内容 | 仅 `props.other` | `props.autoUpdate` + `props.other` | `autoUpdate` 是 Uter 六步定制，四步渠道应移除；需确认数据模型影响 |
| C2 | visited 更新 | `useEffect` | render 期 `setState` | 对齐 useEffect，避免渲染期 setState |
| C3 | 徽标字号 | `text-[10px]` | `text-xs` | 保留 Uter 的 `text-xs`（UDS 8.0 禁任意字号），不改 |
| C4 | visited 判定 | `section===X \|\| visited.has(X)` | 仅 `visited.has(X)` | 初始化已含 section，语义等价，可不动 |

- 分派已正确：`isUterCustomWizardChannel` 仅 64-68 为 true → 六步；其余（含 17/58）走四步，符合用户澄清。
- 全量测试 `npx vitest run src/features/channels`：93 文件通过 / 7 文件失败、1032 用例通过 / 45 失败。失败均为**假设所有渠道走六步**的老测试（百炼向导、草稿自动建、Fetch models 步骤、mapping 步骤），属需求3落地的预期行为变更，非回归缺陷。

## 6. 建议执行顺序（待用户确认）

1. **阶段 A（需求3收口）**：按四步新口径重写 45 个失败测试；移除四步渠道的 Uter 定制元素（C1）；跑 design:strict / lint / i18n / vitest 全绿。
2. **阶段 B（需求4）**：按 `FOUR-CHANNEL-CODE-SPLIT-PLAN-20261207.md` v2 做 64-68 五类代码路径完全拆分。
3. **阶段 C（需求2 移植）**：先安全修复 F7/F3/F4（低风险）；再评估 F1/F5（插件安全边界）；F2 核对后决定；F6 UI 批次。每批先写红→绿测试，跑三库与计费门禁。
4. **阶段 D**：更新 `upstream-gap-register.json` 的 `upstream.commit` 与状态，标记已移植项。

## 7. 安全与门禁

- 全程禁止整仓 merge；逐 feature 移植并保留 Uter 治理、计费红线、UDS 8.0。
- 计费/支付/订阅相关（billing `1c0b4d647`、payment `1a395c76a`）须专项安全审查，默认 BLOCKED 待授权。
- 前端移植须遵守 i18n 七语言（en/zh/zh-TW/fr/ru/ja/vi）、版权头、设计门禁。
- 状态口径：`PARTIALLY_VERIFIED`；所有"已移植"结论必须来自真实命令与退出码。

---

## 8. 阶段 A 收口：非 64-68 渠道移除 Uter 定制残留

用户 2026-12-07 明确要求：所有非 64-68 渠道的代码与 UI 恢复到上游 new-api 行为；Uter 六步定价向导只保留给 64-68。

已按唯一真值 `isUterCustomWizardChannel(currentType)` 收口以下残留：

| # | 残留项 | 处理 |
|---|---|---|
| C5 | `Upstream console login (optional)` / `ChannelConsoleCredentialsSection` | 仅 64-68 渲染；非 64-68 不再出现该 Uter 专属交叉校验来源 |
| C6 | `Channel display name` / 品牌编辑 | 四步渠道的 `other` slot 不再注入 `ChannelBrandingEditor` |
| C7 | `Pricing stack` / `pricing_engine` | 四步渠道的 `other` slot 不再渲染；64-68 保留 |
| C8 | 模型同步状态、「Select All」、「Probe model substitutions」、价格异常/供应商分组标注、模型权重内联编辑 | 全部限定在 64-68；非 64-68 保留上游的「Fetch from Upstream」与手动选择路径 |
| C9 | `Automatic updates` 步骤 | 四步渠道不注入；上游已有的 `Upstream Model Detection Settings` 回到 `Other Settings` |
| C10 | `Quick options` 的 `Detect model updates` | 非 64-68 创建态按上游显示，不再被 Uter 六步专用步骤隐藏；宽屏时按上游收进连接区 |
| C11 | 渠道类型 60 的插件渠道能力 | 保留上游 New API 语义（type 60），不因 64-68 收口被误删 |

回归锁：`web/src/features/channels/components/__tests__/channel-configuration.test.tsx` 新增类型矩阵，覆盖类型 1/17/60 的四步渠道与 64-68 的六步渠道，逐项断言上述 UI 出现/不出现。未新增 UI 文案，i18n 七语言键集不变。
