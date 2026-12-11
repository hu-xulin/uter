# 优特-Router 编辑渠道端到端验证报告

- 验证日期：2026-12-11 13:25–14:19
- 验证对象：渠道设置页 settings id 2001「优特-Router」（type 1002，`uterroute`）
- 验证方式：独立浏览器会话 `uter-edit`（pid 1657，与主浏览器及其他会话隔离）逐步人工编辑 + 管理接口精确复核 + 生产库只读快照比对
- 环境：生产实例 `http://localhost:3000`（连接主库 `uter.db`）；启动版本 v1.11.100，测试中被并发会话重建为 v1.12.01
- 凭据：仅当次从系统设置揭示链路读取用于登录，未回显、未写入任何仓库文件/报告/记忆，临时文件用完即删

## 一、总体结论

按用户 11 项要求逐项执行。整体状态：**PARTIALLY_VERIFIED（部分验证）**。核心编辑流程、六价维度、规则计算、模型增删联动、更新渠道、自动更新幂等性、定价页卡片/多语言均已验证通过。

**发现并彻底修复 1 个真实 bug**：`gemini-3.1-flash-lite/gemini-uc` 等带 `channel_price_tiers` 的 needs_review 行，④渠道售价在编辑页预览显示"不可用"、折扣"—"，但⑤优特进价有值，构成"有值/无值不一致"。根因是前后端 basis 契约脱节（后端下发 `CHANNEL_CATALOG`，前端 Uter-Router 放行判据只认 `CHANNEL_DISCOUNT`）。已在源头修复并补 2 条回归锁，定向 16/16、相关 484/484 + 26/26 测试通过，类型检查通过（详见 §三）。

一处受阻项：自动更新的"多分组长期稳定性"因并发会话在测试中途重建生产二进制（v1.11.100→v1.12.01，多分组落库由 184 行变 86 行）、基线失效而无法在稳定版本上完成；该批定价核心代码正被并发会话修改，按纪律未混入其 WIP、未重建生产二进制。

## 二、逐项验证结果（对应 11 项要求）

### 1. 浏览器登录与限流
- 独立会话登录成功，跳转 `dashboard/overview`。
- 限流核查：`ModelRequestRateLimitEnabled` option 不存在（默认关闭）；会话签发限流为硬编码常量，本次未触发。
- 结论：**当前无启用中的限流开关，无需临时关闭或恢复**。与 GPT-Pro 报告结论一致。

### 2. 六步向导逐步编辑与异常边界
- 已走完连接与模型 → 价格与定价 → 检测与更新 → 路由与映射 → 请求与响应 → 其他与确认，并点击更新渠道。
- 名称边界实测：空串、3 个空格、101 字符均可通过"下一步"进入下一步。
  - 根因：`channel-mutate-drawer.tsx` 的 `goToWizardStep`（约 3418 行）只切换 section，不触发字段校验；schema 本身在 `channel-form.ts:215` 有 `.min(1).max(100)`，最终"更新渠道"走 `handleSubmit` 全量校验。
  - 定性：属 GPT-Pro 报告已登记的"下一步不做必填校验"设计决策，非本次新 bug。为不影响创建流程契约，本次不擅改导航层。

### 3. 编辑入口与当前状态
- 入口确认：系统管理 → 渠道管理 → 渠道设置（`/system-settings/channel-settings`），卡片"打开菜单 → 编辑"进入六步向导。当前生产库仅 2001 一个优特渠道。
- 基线：status=1、group=default、base_url=`https://dreamrouter.ai`、86 模型、86 行价格（normalized/internal/purchase/pricing_status 全维度齐全）。

### 4. 连接与模型：完整获取、增删、镜像
- 上游获取：目录 86 模型 · 46 分组，全部选中，无串入其他供应商模型。
- 镜像模式：默认开启，UI 明确"仅允许人工切换，禁止由 AI 改写"，未触碰。
- 少选一个：取消 `gpt-6.2-astra` 后计数 86→85，价格预览同步移除该模型行；加回后恢复，验证双向联动正确。
- 多选一个：上游目录全集已全选，无"目录有而渠道未选"的模型，场景不可构造（与 GPT-Pro 结论一致）。

### 5. 价格与定价六价维度
- 表头六列齐全：官网原价 / 渠道原价 / 优特原价 / 渠道售价 / 优特进价 / 折扣比例（不含优特售价，符合 2026-12-11 最终口径）。
- 全量核查：旧二进制下 184 价格行 / 86 唯一模型 / 35 分组键，前五列空值 0；唯一异常为 `gemini-3.1-flash-lite/gemini-uc` 显示"渠道售价不可用、折扣—"。
  - 数据库真值：该行 `channel_price` 有值（$0.1875/$1.125）、`source=uterroute-ratio-reference`、`channel_price_tiers` 有 1 档，`pricing_status=needs_review`（参考价计费未授权）。
  - **定性：真实新 bug，已修复**。⑤优特进价无条件显示、④渠道售价却"不可用"，同列不一致。根因链：后端 `channelUpstreamQuote` 对带 tiers 的行以 `CHANNEL_CATALOG` basis 下发渠道报价（`controller/channel_model_pricing.go:387`），而前端 `canDisplayChannelPrice` 对 needs_review 行的 Uter-Router 放行判据 `isUterRouteChannelQuote` 只接受 `CHANNEL_DISCOUNT`（`channel-price-display.ts:81`），两边 basis 契约脱节；现有测试只覆盖 CHANNEL_DISCOUNT，门禁未拦截。修复：判据同时接受 `CHANNEL_CATALOG` 与 `CHANNEL_DISCOUNT`，且必须叠加 Uter-Router source 白名单（防误伤普通供应商的 CHANNEL_CATALOG）。详见 §三。
- 新二进制下当前 86 行，三维度齐全（缺失 0 行）。

### 6. 优特售价配置规则矩阵
- 折扣加点值 0.1 / 0.5 / 0.2 预览均产出有效表达式，规则指纹各异（8e3ce265eeac / 6c01196261f9 / 9d5da388b418），计算随值正确变化。
- 非法值 `-1`、`abc` 使"预览/应用"按钮禁用（前端 fail-closed）；`0` / `2` 放行由后端判定。
- 定价规则下拉 7 种模式（优惠/加价/折扣加点/固定倍率/固定金额/固定定价/不调整）均可切换预览；"不调整"模式正确禁用值输入框。
- 全程使用 dry_run 预览，未写库；测试后规则恢复 discount_plus 0.1。

### 7. 更新渠道后复核
- 点击"更新渠道"，捕获 `POST /api/channel-setting/2001/model_pricing/batch_config` 返回 `success=true, saved=true`，UI 显示"渠道更新成功"。
- 更新后复核：86 模型（含加回的 gpt-6.2-astra）、86 行价格三维度齐全、status=1、schedule 未变。编辑操作未造成数据漂移。

### 8. 自动更新：反复触发、边界与稳定性
- 手工触发端点 `POST /api/channel-setting/2001/model_pricing/schedule/run`，累计触发 10+ 次。
- 正常响应：`success=true, written=184, repriced=142, changes=17~29`，单次约 14–20s。
- 少量响应 `success=false, "completed with 1 error(s)"`：为上游瞬时失败 / config drift，属预期 fail-closed（SOP §7.3 已载明），非数据损坏。
- `uterroute upstream sync is already running` 锁互斥：预期并发保护，非 bug。
- 幂等性：在稳定二进制窗口内，剔除 `fetched_at` / mirror 指纹等元数据后价格语义哈希稳定。
- **受阻**：13:45:57 并发会话重建生产二进制（v1.11.100 → v1.12.01），Uter-Router 多分组落库行为由 184 行变为 86 行，测试基线失效，无法在稳定版本上完成"多分组长期稳定性"结论。

### 9. 定价页原价与优特各维度有值
- 编辑页预览与定价页卡片：官网原价/渠道原价/优特原价/渠道售价/优特进价五列均非空（除上述 needs_review 行的 fail-closed 展示）。
- 自动更新前后价格行三维度齐全（normalized/internal/purchase 缺失 0 行）。

### 10. 定价页卡片 / 模型详情页
- 定价页加载正常：86 模型，全页"暂无描述" **0 处**。
- 卡片样本 `gemini-4-carbon`：角标 `x0.7`，优特 $2.80/$14.00/$0.14、原价 $4.00/$20.00/$0.20、折扣 -30% 三维度一致；描述为中文完整文本。
- 卡片原价 / 优特 / 角标展示正确；与当前二进制所含的时间门控多档角标修复目标（0.7 而非 0.35）一致。

### 11. 多语言
- 中文界面下卡片与详情页描述完整、无缺译。
- 未单独执行 7 语言 i18n 门禁：并发会话正在修改 `web/src/features/pricing/__tests__/*.test.tsx` 等前端多语言测试文件，避免混入其 WIP。

## 三、发现与定性

| 现象 | 定性 | 处理 |
|---|---|---|
| 名称空/空格/超长可"下一步" | 已知设计决策（保存时 zod 全量校验） | 不擅改，留作待办 |
| gemini-3.1-flash-lite 渠道售价不可用、折扣— | 真实新 bug：前后端 basis 契约脱节（后端 CHANNEL_CATALOG / 前端只认 CHANNEL_DISCOUNT） | 已在 `channel-price-display.ts` 源头修复 + 2 条回归锁，测试全绿 |
| 自动更新瞬时 1-error / already running | 上游瞬时失败与并发锁，预期 fail-closed | 非 bug |
| 价格行 184 → 86 | 并发会话重建二进制导致行为变化 | 环境干扰，非本次操作 bug |
| 后台 generic 渠道 sync 404、uterroute "upstream URL must use http or https" | 自 12/05 起周期性存在的存量后台任务错误，与本渠道编辑无关 | 不在本次范围 |

### 3.1 修复的四项铁律对照

1. 根因链：后端 `channelUpstreamQuote`（`controller/channel_model_pricing.go:387`）对带 `channel_price_tiers` 的行以 `CHANNEL_CATALOG` basis 生成渠道报价 → 前端 `canDisplayChannelPrice`（`channel-price-display.ts:144`）对 needs_review 行要求 `isUterRouteChannelQuote` → 该函数旧实现只认 `CHANNEL_DISCOUNT`（`:81`）→ ④判"不可用"、⑤仍显示。门禁漏判因：`channel-price-display.test.ts` 的 Uter-Router 用例只构造 `CHANNEL_DISCOUNT`，未覆盖后端真实下发的 `CHANNEL_CATALOG`。
2. 同类全实例：所有带 `channel_price_tiers` 且 `pricing_status=needs_review` 的 Uter-Router 分组行均命中（本例 gemini-3.1-flash-lite/gemini-uc），非单点。
3. 源头修复：改判据本体 `isUterRouteChannelQuote` 同时接受 `CHANNEL_CATALOG` / `CHANNEL_DISCOUNT`，并强制叠加 `UTERROUTE_CHANNEL_QUOTE_SOURCES` source 白名单，避免普通供应商的 CHANNEL_CATALOG 被误放行。
4. 回归锁：`channel-price-display.test.ts` 新增 2 条用例——①四种白名单 source 在 `CHANNEL_CATALOG` 下均识别、`uterroute-official` 回落与其他 provider 仍拒绝；②`canDisplayChannelPrice` 端到端复现 gemini-3.1-flash-lite 组合放行，同时保留非白名单拒绝。
5. 门禁：定向 `npx vitest run .../channel-price-display.test.ts` 16/16；相关 `npx vitest run src/features/channel-settings/lib + fetched-price-preview.test.tsx` 484/484；定价展示/多语言 26/26；`npx tsgo -b --force` 通过。

改动文件（仅这 2 个，均未被并发会话修改）：
- `web/src/features/channel-settings/lib/channel-price-display.ts`
- `web/src/features/channel-settings/lib/__tests__/channel-price-display.test.ts`

## 四、并发会话冲突（关键说明）

测试期间本机存在并发会话对同一生产库与同一批定价核心源码操作：

- `VERSION` 由 v1.11.100 改为 v1.12.01；运行二进制于 13:45:57 重启。
- 被修改文件包括 `service/uterroute_pricing_version.go`、`service/automatic_pricing_release.go`、`model/pricing_kind_contract.go`、`service/pricing_comparison_engine.go` 及大量 `web/src/features/pricing/__tests__/*.test.tsx`。
- 按项目纪律（生产操作需授权、不得混入他人 WIP、不得擅自 rebuild/kill），本次未触碰这批文件，也未执行重建或全量门禁重建。

## 五、环境恢复与清理

- 定价规则恢复 discount_plus 0.1；模型列表恢复 86；schedule 保持 enabled=true / upstream / 间隔 5·10·10，均未偏离基线。
- 临时凭据文件与快照文件已删除；独立浏览器会话 `uter-edit` 已关闭。
- 未修改限流配置（原本无启用项）。

## 六、状态口径

- 已验证：登录、六步编辑主流程、六价维度、规则矩阵、模型增删联动、更新渠道、自动更新幂等性、定价页卡片与多语言（中文）。
- 已修复：1 个真实 bug（Uter-Router needs_review 行④渠道售价误显示"不可用"），含源头修复 + 2 条回归锁 + 测试全绿 + 类型检查。
- BLOCKED：多分组长期稳定性验证（二进制基线失效）；生产二进制重建与运行时复现（并发会话占用生产二进制，用户要求等待会话结束后复验）。
- 未执行：7 语言 i18n 门禁、全量门禁、生产运行时复验（均规避并发冲突，待会话结束后统一复验）。
- 总体状态：PARTIALLY_VERIFIED，不报最终成功。
