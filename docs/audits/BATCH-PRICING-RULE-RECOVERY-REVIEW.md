# 批量定价规则回显缺失 — 根因与恢复审核清单

> 状态：`REVIEW_PENDING`（已定位根因、已生成拟写入清单；**尚未写入任何渠道配置**）
> 生成时间：2026-12-01
> 数据来源：只读查询 `one-api.db` + 代码审计

## 1. 现象与判定

用户截图「价格基准 · 定价规则」显示：基准=官方价格、规则=固定倍率、值=0.6。

**判定：这是"没有回显"（面板配置从未持久化），不是"回显错误"。** 具体：

- 截图三个值正是面板的默认常量 `DEFAULT_BATCH_CONFIG`（`web/src/features/channels/components/channel-pricing-panel.tsx:72-91`：`basis='official'`, `mode='multiply'`, `value='0.6'`）。
- 面板有正确的 hydrate 逻辑（`:371-414`），但数据来源是 `getChannelBatchPricingConfig(id)` → `GET /api/channel/:id/model_pricing/batch_config` → 读取 `channel.settings.batch_pricing_config`。
- 数据库实测：9 个重点渠道的 `settings` 中**均无** `batch_pricing_config`（当前查询时刻，见第 4 节并发风险）。因此面板读到 null，回落到默认值 0.6。
- **真实售价没有丢失**：各渠道售价以完整表达式存在于 `channel_model_pricing.internal_pricing`，倍率分别为 0.2~0.6 不等。

## 2. 根因链

1. 创建渠道时，真实售价由批量定价端点写入 `channel_model_pricing`（`internal_pricing.note` 明确记录 `batch: official multiply 0.3000 (expression)` 等）。
2. 但批量定价端点**没有**同步写 `channel.settings.batch_pricing_config`；该配置只由专用端点 `PUT /api/channel/:id/model_pricing/batch_config` 写入。
3. 前端创建向导仅在"复制渠道"路径（`channel-mutate-drawer.tsx:3111-3117`）调用该专用端点；SOP 脚本按 API 创建渠道跳过了这一步。
4. 结果：价格行里有真实规则，面板配置里没有规则 → 面板显示默认 0.6，与真实售价脱节。

## 3. 拟写入清单（从价格行 `internal_pricing.note` 反推，确定性证据）

| channel_id | 渠道 | 类型 | 当前面板配置 | 反推的真实规则 | note 证据（示例） |
|---|---|---|---|---|---|
| 1367 | Claude-Basic | Uter.api(64) | 未配置 | `official × multiply 0.3` | `batch: official multiply 0.3000 (expression)` ×12 |
| 1369 | Claude-Pro | Uter.api(64) | 未配置 | `official × multiply 0.4` | `batch: official multiply 0.4000 (expression)` ×9 |
| 1371 | Claude-Max | Uter.api(64) | 未配置 | `official × multiply 0.5` | `batch: official multiply 0.5000 (expression)` ×13 |
| 1373 | Claude-Ultra | Uter.api(64) | 未配置 | `official × multiply 0.6` | `batch: official multiply 0.6000 (expression)` ×13 |
| 1375 | GPT-Pro | Uter.api(64) | 未配置 | `official × multiply 0.2` | `batch: official multiply 0.2000 (expression)` ×10 |
| 1377 | GPT-Max | Uter.api(64) | 未配置 | `official × multiply 0.3` | `batch: official multiply 0.3000 (expression)` ×10 |
| 1379 | GPT-Ultra | Uter.api(64) | 未配置 | `official × multiply 0.4` | `batch: official multiply 0.4000 (expression)` ×10 |
| 1380 | 优特-精选 | Uter Route(65) | 未配置 | `channel × discount_plus 0.1` | `batch: channel discount_plus 0.1000 (expression)` ×45 等 |
| 1381 | 优特-百炼 | 阿里百炼(17) | 未配置（当前查询） | `official × multiply 0.8` | `batch: official multiply 0.8000 (expression)` ×25 等 |

反推可靠性：7 个 Uter.api 渠道的所有价格行 note 倍率**完全一致**（经系数比值交叉验证：售价系数/官方系数 = 0.3/0.4/0.5/0.6/0.2，12/12、9/9、13/13 等全部一致）。Uter Route 用 discount_plus 0.1，note 明确记录。百炼 0.8 与工作日志一致。

拟写入字段：仅 `basis`、`mode`、`value` 三个字段按上表；其余字段（`scope`/`prefixes`/`selected_models`/…/`protection_mode`）取面板默认值，保持后端 `ChannelBatchPricingConfig` 结构完整。

## 4. 风险与前置条件

- **并发写入风险（重要）**：本任务执行期间，这些渠道的 `settings` 正被其它会话/运行服务修改——例如 1381 的 `settings` 在数分钟内从含 `branding`/`pricing_mode`/`batch_pricing_config` 变为仅 4 个键。直接写库可能与并发写竞争，覆盖或被覆盖。
- 写入方式必须**只改 `settings.batch_pricing_config` 一个键、保留所有其它键**，通过专用端点 `PUT /api/channel/:id/model_pricing/batch_config`（后端 `SaveChannelBatchPricingConfig` 已实现 merge 语义，`controller/channel_batch_pricing_config.go:135-145`），而不是整列覆盖。
- 写入后需复核：面板刷新显示真实值；价格行 `internal_pricing` 未被改动；渠道状态/分组/模型列表未被改动。

## 5. 未执行项

- 未写入任何渠道配置（遵守"影响已有数据须先授权"）。
- 未修改任何代码。
- 待用户确认拟写入清单后，通过专用端点逐渠道写入并复核。
