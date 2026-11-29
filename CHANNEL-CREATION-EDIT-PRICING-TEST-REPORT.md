# 渠道创建/编辑与定价页价格数据测试报告

- 日期：2026-11-29
- 范围：最新创建渠道、编辑渠道、草稿发布、批量定价、价格展示、定价页官方价/优特价/折扣显示与正确性、登录上游价格核对
- 总体状态：**PARTIALLY_VERIFIED**
- 说明：代码级与定价页展示级断言全部通过；parity 的 provider 映射、表达式单位误报、1270 手工接口误用账户级目录，以及 1273 的 `元`/非 token 单位解析错误均已修复。1262 / 1273 / 1270 的 `catalog_compared` 均为 true；1273 可见的 278 个渠道模型中官方价与优特价逐项差异均为 0，但三渠道仍有采购价未确认，1273 另有人工复核与已不在当前渠道模型列表的旧定价行差异，不能宣称 `FULLY_VERIFIED`。

---

## 1. 测试环境与账号边界

| 项目 | 值 |
|---|---|
| 后端 | `http://localhost:3100`（隔离栈） |
| 前端 | `http://localhost:3101`（隔离栈） |
| Redis | `localhost:6380`（隔离栈） |
| 数据库 | `/var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T//uter-phase2/one-api.db`（生产库副本） |
| 账号 | 仅复用 `web/.env.local` 中已有 `VISUAL_TEST_EMAIL` / `VISUAL_TEST_PASSWORD`，未创建账号，未回显凭据 |
| 临时提权 | 仅在隔离副本中把 `users.id=51` 的 `role` 从 1 提到 100，测试后已还原为 1 |
| 缓存清理 | `redis-cli -p 6380 FLUSHALL` 已执行，返回 `OK` |
| 生产库核对 | 生产 `one-api.db` 中 `users.id=51` 的 `role` 仍为 1 |
| 权限边界复核 | 还原角色后重新登录，`/api/channel/?p=1&page_size=200` 返回 HTTP 403、`success=false`、`Unauthorized, insufficient privileges` |

生产 `:3000`、生产数据库、真实上游写操作、账号创建、凭据导出均未执行。

---

## 2. 测试用例设计

### TC-01 通用渠道创建/编辑字段与边界

- 覆盖：必填字段、类型/分组/模型集合、空 key 清空语义、`status` 禁止随更新携带、敏感字段权限、更新后缓存失效。
- 依据：`controller/channel.go`、`controller/channel_authz_test.go`、`web/src/features/channels/hooks/use-channel-mutate-form.ts`、`web/src/features/channels/lib/channel-form.ts`。
- 结果：**PASS**。

### TC-02 草稿创建与发布闸门

- 覆盖：草稿强制禁用、初始 `draft=true` / `scoped_pending`、模型未配置可计费价时阻止发布、发布后启用 abilities、多密钥模式持久化。
- 依据：`controller/channel_draft.go`、`controller/channel_draft_test.go`、`web/src/features/channels/components/drawers/channel-mutate-drawer.tsx`。
- 结果：**PASS**。

### TC-03 Uter.api 渠道创建/编辑

- 覆盖：托管凭据回填、按上游计费分组而非下游分组、缺失 key 不创建、无效 key 失败、编辑 key 后 pending 并重新定价、掩码 key 不被当作新密钥、重定向别名落库。
- 依据：`controller/channel_uterapi_flow_test.go`、`controller/channel_uterapi_test.go`。
- 结果：**PASS**。

### TC-04 Uter Route 渠道创建/编辑

- 覆盖：定价目录读取、折扣组校验、写渠道失败时保留基线、编辑映射变化生成别名价格、错误端口拒绝。
- 依据：`controller/channel_uterroute_flow_test.go`、`controller/channel_upstream_update_test.go`。
- 结果：**PASS**。

### TC-05 阿里百炼渠道创建/编辑

- 覆盖：base URL 归一、控制台 URL 拒绝、兼容路径剥离、帮助页目录价作为渠道价展示、CNY 按快照汇率归一到 USD。
- 依据：`controller/channel_creation_robustness_test.go`、`controller/channel_pricing_display_enrich_test.go`、`service/bailian_provider.go`。
- 结果：**PASS**。

### TC-06 批量定价规则持久化与继承

- 覆盖：读写 API、其他设置保留、通用保存不覆盖、编辑即自动保存、关闭抽屉前 flush debounce、Apply 后回显、0.3 与 0.6 缓存一致性。
- 依据：`controller/channel_batch_pricing_config_test.go`、`web/src/features/channels/components/__tests__/batch-pricing-persistence.test.tsx`。
- 结果：**PASS**。

### TC-07 价格身份与唯一展示契约

- 覆盖：顶层“所有渠道”与 `channel_prices` 使用同一 `channelPriceDisplayView()`；tiered_expr 对外 `quota_type=0` 且带 `BillingMode/BillingExpr`；绝对价压过表达式占位价；禁用渠道不贡献价格；官方价来自同一渠道行 `normalized_pricing`。
- 依据：`model/pricing_channel_view_test.go`、`model/channel_price_identity_robustness_test.go`、`controller/channel_model_pricing_view_test.go`、`controller/pricing_source_test.go`。
- 结果：**PASS**。

### TC-08 定价页“官方价 / 优特价 / 折扣”显示与数值正确性

- 覆盖：
  - 组件 DOM：官方价、优特价、折扣/溢价角标确实渲染；
  - 按秒模型、请求计费模型、tiered_expr 模型、分时模型均能按同一折扣倍率口径显示；
  - 实盘定价页数据：三类渠道的官方价、渠道价、折扣角标按 `round(UterPrice / OfficialPrice, 2)` 计算；`ratio<1` 为折扣，`ratio>1` 为溢价，`ratio=1` 为 `x1.0`。
- 依据：`web/src/features/pricing/__tests__/pricing-card-regressions.test.tsx`、`web/src/features/pricing/__tests__/discount-tag.test.tsx`、`web/src/features/pricing/__tests__/channel-view.test.ts`、`/tmp/verify-channel-pricing-live.mjs`。
- 结果：**PASS**（显示与当前载荷数值）。

### TC-09 登录上游价格核对

- 覆盖：用渠道管理中已保存的上游控制台凭据只读登录，拉取上游模型/价格；与本地 `official`、`upstream_quote`、`internal` 三层价格及上游 parity/reconciliation 报告核对。
- 结果：**PARTIALLY_VERIFIED**；三渠道完整目录 parity 均已成立（`catalog_compared=true`），但采购价未确认项、1273 的规则/人工复核差异仍保留；详见第 5 节。

### TC-10 权限边界

- 覆盖：普通角色读取渠道列表被拒绝；临时提权仅在隔离副本生效；测试后还原。
- 结果：**PASS**。

---

## 3. 执行命令与退出码

| 编号 | 命令 | 退出码 | 结果摘要 |
|---|---|---:|---|
| E1 | `GOWORK=off go test ./controller -run 'TestBatchPricingConfig\|TestUpdateChannelPreservesSavedBatchPricingConfig\|TestUterRoute\|TestUterAPI\|TestSyncGenericChannelPricingHandler\|TestGenericUpstreamBillingGroupHandlers' -count=1` | 0 | `ok github.com/uter-ai/uter/controller 8.186s` |
| E2 | `GOWORK=off go test ./service -run 'TestApplyChannelBatchPricing\|TestBatchPricing\|TestResolveBatchBasePrice\|TestGeneric\|TestUterRoute\|TestUterAPI\|TestIsUterOwned' -count=1` | 0 | `ok github.com/uter-ai/uter/service 20.357s` |
| E3 | `GOWORK=off go test ./model -run 'TestPricingChannelViewsShareOnePriceContract\|TestPricingTopLevelUsesBestConfiguredChannelPriceView\|TestChannelPricingOfficialViewIgnoresChannelPriceTiers\|TestChannelPriceDisplayViewNeverLeaksInternalMode\|TestLoadChannelInternalPricesAbsolutePriceWinsOverExpressionRow\|TestLoadChannelInternalPricesKeepsPerChannelAndReviewEntries\|TestCrossCheckOfficialPriceAgainstSynchronizedPricing\|TestPricingIncludesServingChannelNames' -count=1` | 0 | `ok github.com/uter-ai/uter/model 12.070s` |
| E4 | `GOWORK=off go test ./controller -run 'TestEnrichChannelPricingOfficial\|TestEnrichBailianCatalogChannelQuote\|TestResolveOfficialPrices\|TestOverlayChannelOfficialPrices\|TestChannelModelPricingView\|TestDraftPublishBlockers\|TestCreateChannelDraft\|TestUpdateDraftChannel\|TestAddChannelUterAPI\|TestCreateUterAPIChannels\|TestUpdateChannelUterAPI\|TestUterRouteEditFlow\|TestBatchPricingConfig' -count=1` | 0 | `ok github.com/uter-ai/uter/controller 13.650s` |
| E5 | `cd web && bun run vitest run src/features/pricing/__tests__/channel-view.test.ts src/features/pricing/__tests__/discount-tag.test.ts src/features/pricing/__tests__/pricing-card-regressions.test.tsx src/features/channels/lib/__tests__/channel-price-display.test.ts src/features/channels/lib/__tests__/official-price-display.test.ts src/features/channels/components/__tests__/batch-pricing-persistence.test.tsx src/features/channels/components/__tests__/channel-pricing-panel.test.tsx src/features/channels/components/__tests__/uterapi-price-preview.test.tsx src/features/channels/components/__tests__/fetched-price-preview.test.tsx src/features/channels/components/__tests__/channel-wizard-uterroute.test.tsx` | 0 | 10 files / 91 tests passed |
| E6 | `cd web && bun run typecheck` | 0 | `tsgo -b` 无诊断输出 |
| E7 | `node /tmp/verify-channel-pricing-live.mjs` | 0 | 登录上游与定价页实盘断言完成，结果见第 4、5 节 |
| E8 | Python 脚本还原隔离副本 `role=1` + `redis-cli -p 6380 FLUSHALL` | 0 | isolated role 100→1，production role=1，Redis `OK` |
| E9 | `node /tmp/verify-role-boundary.mjs` | 0 | role=1 时渠道列表 HTTP 403 / `success=false` |
| E10 | `gofmt -w service/channel_pricing_audit.go service/upstream_parity_test.go && GOWORK=off go test ./service -run 'TestParityAudit\|TestBuildUpstreamParityReport\|TestUpstreamCatalogProvider\|TestUpstreamProviderForChannel\|TestFetchUpstreamCatalog' -count=1` | 0 | `ok github.com/uter-ai/uter/service 4.633s`，新增表达式单位与不可执行表达式回归 |
| E11 | `GOWORK=off go test ./service ./controller ./model -count=1` | 0 | service 23.698s / controller 242.386s / model 20.800s，全部 `ok` |
| E12 | `scripts/phase2-test-stack.sh stop && scripts/phase2-test-stack.sh start` | 0 | 隔离后端 pid=99472、前端 pid=99473；仅隔离副本 role 1→100，生产 role=1 |
| E13 | `node /tmp/verify-channel-pricing-live.mjs` | 0 | 1262 `catalog_compared=true`、85 模型、`RULE_MISMATCH=0`；1270 `catalog_compared=true`、50 模型、`RULE_MISMATCH=0`；1273 因 `bailian API key is empty` 仍 false |
| E14 | 隔离副本 `role=1` + `redis-cli -p 6380 FLUSHALL` + `node /tmp/verify-role-boundary.mjs` | 0 | isolated role=1、production role=1；渠道列表 HTTP 403 / `success=false` |
| E15 | `gofmt -w service/channel_pricing_autoverify.go controller/channel_pricing_audit.go service/uterapi_fix_test.go && GOWORK=off go test ./service -run 'TestFetchChannelParityCatalog\|TestNormalizeParityRowsForChannel\|TestDiscoverAuthorizedUterAPI\|TestAutoVerifyCatalog\|TestParityAudit' -count=1` | 0 | `ok github.com/uter-ai/uter/service 5.974s`，授权子集、缺分组/缺 key fail-closed、别名归一化回归通过 |
| E16 | `GOWORK=off go test ./service ./controller ./model -count=1` | 0 | service 20.179s / controller 240.171s / model 20.927s，全部 `ok` |
| E17 | `scripts/phase2-test-stack.sh stop && scripts/phase2-test-stack.sh start` | 0 | 隔离后端 pid=6136、前端 pid=6137；仅隔离副本 role 1→100，生产 role=1 |
| E18 | `node /tmp/verify-channel-pricing-live.mjs` | 0 | 15/15 断言 PASS；1270 `catalog_compared=true`、12 个授权模型、`MODEL_MISSING=0`、`PURCHASE_UNVERIFIED=12` |
| E19 | 隔离副本 `role=1` + `redis-cli -p 6380 FLUSHALL` + `node /tmp/verify-role-boundary.mjs` | 0 | isolated role=1、production role=1；渠道列表 HTTP 403 / `success=false` |
| E20 | `gofmt -w service/bailian_provider.go service/bailian_provider_test.go model/pricing.go model/pricing_channel_view_test.go && go test ./model ./service -run '...新增百炼回归...' -count=1` | 0 | 新增单位解析、帮助页定价生命周期、历史行展示回退回归全部通过 |
| E21 | `go test ./model/ ./controller/ ./service/ -count=1` | 0 | model 27.095s / controller 249.270s / service 30.711s，全部 `ok` |
| E22 | `cd web && bun run vitest run src/features/pricing` | 0 | 27 files / 365 tests passed |
| E23 | `scripts/phase2-test-stack.sh stop && scripts/phase2-test-stack.sh start` + `node /tmp/force-bailian-sync-verify.mjs` | 0 | 隔离后端 pid=18476、前端 pid=18477；强制百炼同步 `due_channels=1`、`written=278` |
| E24 | `node /tmp/verify-bailian-parity-pricing.mjs` + `node /tmp/compare-bailian-official-display.mjs` + `node /tmp/verify-channel-pricing-live.mjs` | 0 | 1273 `RULE_MISMATCH=0`；可见 278 行 `official_missing=0`、`official_mismatch=0`、`sale_mismatch=0`；15/15 实盘断言 PASS |

---

## 4. 定价页官方价 / 优特价 / 折扣实盘结果

实盘载荷：

- 定价页模型数：348
- 官方价条目：3286
- 渠道筛选项：11

| 渠道 | 渠道 ID | 定价页渠道模型数 | 可比模型数 | 生成折扣/溢价角标数 | 结果 |
|---|---:|---:|---:|---:|---|
| 优特-精选（Uter Route） | 1262 | 85 | 85 | 85 | PASS |
| 优特-百炼 | 1273 | 278 | 95 | 95 | PASS |
| Claude-Basic（Uter.api） | 1270 | 12 | 12 | 12 | PASS |

“可比模型数”指同一渠道行同时具备可解析官方价与优特价，包含 token 价、按秒价、请求价与 tiered_expr 表达式价。不可比行保持无角标，不伪造折扣。

抽样值：

| 渠道 | 模型 | 官方价 | 优特价 | 期望角标 | 依据 |
|---|---|---:|---:|---|---|
| 优特-精选 | gpt-6-luna | 0.100000 USD/1M | 0.070000 USD/1M | x0.7 | `tiered_expr` 输入档，折扣 30% |
| 优特-精选 | muse-spark-1.1 | 1.250000 USD/1M | 0.875000 USD/1M | x0.7 | 同一渠道行官方价与优特价相除 |
| 优特-百炼 | qwen3.7-text-embedding-flash | 0.018797 USD/1M | 0.014993 USD/1M | x0.8 | 帮助页目录价归一后与内部价保持同一比例 |
| Claude-Basic | claude-haiku-4-5-20251001 | 1.000000 USD/1M | 0.300000 USD/1M | x0.3 | `tiered_expr` 输入档解析，上游折扣口径分别保留 |

组件层已验证这些角标与官方价/优特价行真实渲染，不是只存在于接口载荷中。

---

## 5. 登录上游价格核对结果

### 5.1 已验证部分

| 渠道 | 控制台状态 | 登录成功 | 上游价格行 | 按模型名对照 | 数值形态配对 | 说明 |
|---|---|---|---:|---:|---:|---|
| 1262 Uter Route | `success` | 是 | 85 | 85 | 73/85 | 12 行控制台侧缺少可解析数值字段，未强行相减 |
| 1273 阿里百炼 | `unsupported` | 否 | 0 | 0 | 0 | 百炼是阿里云 SSO 控制台，不是 new-api 控制台；按设计回退主链路帮助页目录价 |
| 1270 Uter.api | `success` | 是 | 50 | 12 | 12/12 | 12 个授权模型全部有可审计数值 |

三类渠道本地 `model_pricing` 均为非空：

- 1262：85 行，官方价/渠道报价/内部价均存在；
- 1273：325 行，官方价来自帮助页目录，`upstream_quote.price_basis=CHANNEL_CATALOG`；
- 1270：12 行，官方价来自 `uterapi:/api/pricing`，`upstream_quote.price_basis=CHANNEL_DISCOUNT`。

reconciliation 状态：

- 1262：`RULES_PASSED`
- 1273：`PARTIALLY_VERIFIED`
- 1270：`RULES_PASSED`

### 5.2 parity 当前状态（不得据此宣称 FULLY_VERIFIED）

| 渠道 | `catalog_compared` | `catalog_error` | 当前 summary | 影响 |
|---|---|---|---|---|
| 1262 优特-精选 | true | 无 | `PURCHASE_UNVERIFIED=85`；`RULE_MISMATCH=0` | 85 个上游模型完整参与对比；原 45 条单位误报已消除；采购价仍未确认 |
| 1273 优特-百炼 | true | 无 | `FULLY_MATCHED=2`、`MANUAL_REVIEW=87`、`MODEL_MISMATCH=44`、`PURCHASE_UNVERIFIED=192`、`RULE_MISMATCH=0`；`purchase_unverified=192` | 本轮隔离副本百炼 API key 已可用，278 个上游模型参与对比；原 6 条单位规则误报已消除，44 条 `MODEL_MISMATCH` 对应已不在当前渠道模型列表中的旧定价行；仍有真实复核/采购价差异，不能判定通过 |
| 1270 Claude-Basic | true | 无 | `PURCHASE_UNVERIFIED=12`；`MODEL_MISSING=0`、`RULE_MISMATCH=0` | 12 个授权模型完整参与对比；原 38 条 `MODEL_MISSING` 与 12 条单位误报均已消除；采购价仍未确认 |

处理边界：

- 没有修改渠道凭据、上游数据或 parity 断言来凑通结果；
- 没有把控制台登录成功误报为完整上游目录 parity；
- 没有把 `reconciliation=RULES_PASSED` 扩大解释为采购价已验证：三渠道 `purchase_unverified` 分别为 85 / 192 / 12；
- `PURCHASE_UNVERIFIED` 是 fail-closed 的真实状态，不得改写为通过。

### 5.3 parity 根因与修复

1. **完整目录读取失败（已修复）**：
   - `GetChannelUpstreamParity()` 原先用 `UpstreamProviderForChannel()` 的能力描述符 ID 去查目录适配器；Uter Route / Uter.api 的能力 ID 是 `uter`，但目录适配器实际注册为 `uterroute` / `uterapi`，因此报 `unknown upstream provider`。
   - 新增 `service/upstream_capability.go#UpstreamCatalogProviderForChannel()`，把“能力语义”和“目录来源”分开；parity 与自动目录校验改用适配器 key。
   - 修复后 1262 读到 85 个上游模型，1270 先读到账户级 50 个模型；后续第 3 项修复把 1270 的比较范围收敛为 12 个授权模型。

2. **表达式计价行单位误报（已修复）**：
   - 1262 的 45 条、1270 的 12 条 `RULE_MISMATCH` 不是表达式不可执行，而是 `official.Unit="expression"`（规则类型）与官方/渠道行的 `per_second` / `per_1m_token`（计量单位）被当作同一维度比较。
   - `service/channel_pricing_audit.go#parityStructureReasons()` 现在不把 `expression` 规则类型加入计量单位集合；`RULE_MISMATCH` 的总文案也不再固定写成“表达式不可执行”，而是输出实际结构/表达式原因。
   - 新增 `TestParityAuditAcceptsExecutableExpressionTiers` 与 `TestParityAuditStillRejectsNonExecutableExpression`：合法表达式行判 `FULLY_MATCHED`，不可执行表达式仍判 `RULE_MISMATCH`，真实单位/档位不一致仍被检出。

3. **1270 授权目录范围误报（已修复）**：
   - 自动校验早已按 Uter.api 计费分组发现授权模型子集；持久化的 `ChannelPricingCatalogVerify:1270` 显示 `upstream_model_count=12` 且无 `MODEL_MISSING`。但手工 parity 接口仍用账户级完整目录（50 个模型）对比，导致 38 个其他分组模型被误报为 `MODEL_MISSING`。
   - 新增 `service/channel_pricing_autoverify.go#FetchChannelParityCatalog()` 与 `NormalizeParityRowsForChannel()`：Uter.api 按 `GetGenericUpstreamBillingGroup()` + `DiscoverAuthorizedUterAPIModels()` 取授权子集，非 Uter.api 仍用目录适配器 key；别名归一化也在两条路径共用。
   - `GetChannelUpstreamParity()` 改为加载含 key 的渠道对象（key 仅用于上游请求，不进入响应），并调用上述共享契约。缺分组或缺可用 key 时 fail-closed，不声明 `catalog_compared=true`。
   - 新增 `TestFetchChannelParityCatalogUsesAuthorizedUterAPISubset`、`TestFetchChannelParityCatalogFailsClosedWithoutBillingGroup`、`TestFetchChannelParityCatalogFailsClosedWithoutKey`、`TestNormalizeParityRowsForChannelResolvesAliasesForUterAPI`。
   - 修复后 1270 `catalog_compared=true`、`upstream_model_count=12`、`MODEL_MISSING=0`，仅保留 12 条 `PURCHASE_UNVERIFIED`。

4. **1273 百炼单位与展示口径误报（已修复）**：
   - `元` 是帮助页 token 行只写币种、不写计量单位的形态；原解析把 `元` 当未知单位，使 `qwen-audio-3.1-*` 等 6 行被判 `RULE_MISMATCH`。现在按 `price.type` 判定为每百万 token 价，仍保留真实业务复核项。
   - `asr_input_token` / `input_token` 这类 token 命名也可能带 `每秒` / `每张` 维度；原解析把金额写进 `input_per_million_usd`，而展示契约只读 `per_unit_usd`，导致创建渠道面板与定价页官方价不一致。现在按维度写入 `PerUnitUSD`，并对历史行在 `model/pricing.go#channelPriceDisplayView()` 做兼容回退。
   - `BailianSeenChannelModels()` 现在把帮助页仍有价、但推理目录 API 不返回的第三方模型算作已见，避免这类仍被渠道服务的模型被生命周期同步误判为 `DISABLED`。
   - 新增 `TestBailianOfficialPricingUsesDimensionFromPriceType`、`TestBailianSeenChannelModelsIncludesOfficialPagePricedModels`、`TestChannelPriceDisplayViewUsesStoredPerUnitFallback`。隔离栈复验：`RULE_MISMATCH=0`，原先 11 条非 token 单位官方价差异归零；325 行中 278 行进入定价页，按最终前端口径逐项核对 `official_missing=0`、`official_mismatch=0`、`sale_mismatch=0`。

5. **仍保留的未验证项**：
   - 采购价未确认：1262 85 条、1270 12 条、1273 192 条；
   - 1273 仍有 `MANUAL_REVIEW=87`、`MODEL_MISMATCH=44`；44 条 `MODEL_MISMATCH` 全部不在当前 1273 模型列表（278 个）内，属于旧定价行，未通过放宽断言使其通过；
   - 1270 原 38 条 `MODEL_MISSING` 已确认为对比范围误报并消除，不是通过放宽断言实现。

---

## 6. 价格准确性结论

1. **创建/编辑链路**：通用渠道、草稿、Uter.api、Uter Route、百炼、批量定价规则的定向后端与前端测试全部通过（退出码 0）。
2. **展示唯一契约**：顶层与渠道筛选价格来自同一 `channelPriceDisplayView()`；tiered_expr、按秒价、绝对价、needs_review 门禁均通过测试。
3. **定价页三项显示**：
   - 官方价：显示且来自同渠道官方基准或定价预设；
   - 优特价：显示且取自渠道内部可计费价；
   - 折扣：显示且按同一倍率口径计算，折扣/溢价/`x1.0` 行为已由组件测试覆盖。
4. **实盘数值**：三类渠道共 192 个可比模型均有正确角标；1273 修复后 278 个当前渠道模型中 `official_missing=0`、`official_mismatch=0`、`sale_mismatch=0`；47 行未出现在定价页均为已不在当前渠道模型列表的旧定价行。
5. **上游核对**：控制台登录核对已执行；1262 / 1273 / 1270 的 `catalog_compared` 均为 true，1270 已按授权子集完成对比且 `MODEL_MISSING=0`；1273 的 `RULE_MISMATCH` 由 6 降为 0，仍保留 87 条人工复核、44 条旧行 `MODEL_MISMATCH` 与 192 条采购价未确认。

**最终状态：PARTIALLY_VERIFIED。** 未宣称 FULLY_VERIFIED / FULLY_OPERATIONAL。

---

## 7. 未执行 / 保留项

- 未在真实生产站点、生产数据库或真实支付环境执行任何验证。
- 未执行浏览器端完整定价页逐模型 DOM 扫描；显示正确性由组件 DOM 测试覆盖，数值正确性由实盘接口载荷断言覆盖。
- 已修改业务代码修复 parity 的 provider 映射、表达式单位误报、1270 授权目录范围误报，以及 1273 的 `元`/非 token 单位解析与历史行展示回退；未修改渠道凭据或上游数据。1273 的目录 key 在本轮隔离副本中已可用，但 parity 仍有人工复核、旧行与采购价未确认，不能判定通过。
- `/tmp/verify-channel-pricing-live.mjs`、`/tmp/verify-bailian-parity-pricing.mjs`、`/tmp/compare-bailian-official-display.mjs` 与 `/tmp/verify-role-boundary.mjs` 为临时验证脚本，不纳入仓库交付；最新证据保存在 `/tmp/price-live-after-sync.json`、`/tmp/bailian-1273-evidence-after-sync.json` 与 `/tmp/bailian-1273-parity.json`。
