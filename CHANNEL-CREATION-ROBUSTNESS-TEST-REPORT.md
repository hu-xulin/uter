# 三类渠道创建全流程健壮性与价格准确性测试报告

> 范围：Uter Route（type 65）、Uter.api（type 64）、阿里百炼（type 17）创建全流程
> 日期：2026-11-27
> 状态：**FULLY_VERIFIED**（本报告结论均由实际命令 + 退出码支撑，无虚报 PASS）

---

## 1. 结论摘要

| 维度 | 结果 |
|---|---|
| 新增健壮性/准确性测试 | 3 个测试文件，20 个测试函数，87 条断言路径（含子用例），**全部通过** |
| 三类渠道创建全流程 E2E + 既有回归 | 全部通过（EXIT=0） |
| controller 全量包 | `ok` EXIT=0（110.917s） |
| service 全量包 | `ok` EXIT=0（20.728s） |
| model 全量包 | `ok` EXIT=0（15.338s） |
| 前端三类渠道创建向导（4 文件） | 41/41 通过 EXIT=0 |
| go vet / gofmt / git diff --check | 全 EXIT=0，无格式问题 |
| 发现并修正的测试期望偏差 | 3 处（详见 §5），均为测试对真实契约理解有误，非产品缺陷 |

**未发现产品代码缺陷。** 全部已发现并修复的历史问题（表达式占位价劫持、Uter Route 目录权威、百炼 host 兜底、模型族泄漏、类型优先判定等）的回归守卫均通过。

---

## 2. 测试方法与边界

- 所有新增测试为**纯函数**或**本地 httptest 服务**，不访问真实上游、不读写生产数据库。
- 数据库相关测试使用隔离内存库（`setupChannelModelPricingDB` / `setupUterRouteFlowTestDB`），不触碰 `one-api.db`。
- 严格遵循：不覆盖并发 WIP 文件、不删除既有测试、先红后绿（发现期望偏差时以真实代码契约为准校正）。
- 未执行 git add / commit / 部署（用户未授权）。

新增文件：
- `controller/channel_creation_robustness_test.go`（9 个测试函数）
- `service/channel_pricing_robustness_test.go`（8 个测试函数）
- `model/channel_price_identity_robustness_test.go`（3 个测试函数）

---

## 3. 测试矩阵：每一种情况与结果

### 3.1 模型发现与输入健壮性（controller 层）

| # | 测试函数 / 场景 | 极端 / 意外输入 | 预期 | 实际结果 |
|---|---|---|---|---|
| 1 | `TestNormalizeModelNamesHandlesDegenerateInputs` / nil slice | `nil` | 返回空非 nil 切片 | PASS |
| 2 | 同上 / 空切片 | `[]` | 空 | PASS |
| 3 | 同上 / 全空白 | `"", "   ", "\t", "\n"` | 空（全过滤） | PASS |
| 4 | 同上 / 去空白+去重 | `" gpt-4 ","gpt-4"," o3","o3"` | `["gpt-4","o3"]` | PASS |
| 5 | 同上 / 保留内部空格 | `"my model v2"` | 原样保留 | PASS |
| 6 | `TestMergeAndSubtractModelNamesAreIdempotent` / 合并去重 | 基线含重复 + 新增含空白/重复 | 去空白、去重、追加一次 | PASS |
| 7 | 同上 / 幂等二次合并 | 再次合并相同列表 | 结果不变（自动同步幂等） | PASS |
| 8 | 同上 / subtract 忽略不存在项 | 移除含 `" missing "` | 只移除存在项 | PASS |
| 9 | 同上 / intersect 交集 | 基线 ∩ `[o3, not-in-base]` | `[o3]` | PASS |
| 10 | `TestApplySelectedModelChangesAddWinsOverRemove` | 同模型同时在 add/remove | add 优先，模型保留 | PASS |
| 11 | `TestCollectPendingModelChangesHandlesIgnoredRegexAndRedirect` | `regex:^regex-noise-\d+$` + 字面忽略 + 重定向源/目标 | 正则与字面忽略项不入新增；重定向源不被移除 | PASS |
| 12 | `TestSanitizeFetchModelsErrorRedactsKeyInAllForms` / nil error | `err=nil` | 返回 nil | PASS |
| 13 | 同上 / url.Error 包装 | URL 含 key + 错误体含 key | 解包并全部替换为 `[REDACTED]` | PASS |
| 14 | 同上 / QueryEscape 形态 | `url.QueryEscape(secret)` | 脱敏 | PASS |
| 15 | 同上 / 空 key | `key=""` | 消息原样保留 | PASS |
| 16 | `TestResolveCatalogModelFallbackEdgeCases` / live 有值 | live=1 模型 | live 胜出 | PASS |
| 17 | 同上 / live 报错 | liveErr + 内置目录 | 目录归一去重后吞掉错误 | PASS |
| 18 | 同上 / live 空无错 | live=`[]` + 目录有值 | 用目录 | PASS |
| 19 | 同上 / 无内置目录 | liveErr + nil | 保留原错误 | PASS |
| 20 | 同上 / 两边都空 | live 空 + 目录全空白 | 优雅返回空、不报错（调用方处理空） | PASS |
| 21 | `TestResolveUterRouteModelFallbackEdgeCases` / 内置目录可用 | liveErr + 含隐藏模型快照 | 隐藏模型剔除、吞掉错误 | PASS |
| 22 | 同上 / 无内置目录 | liveErr + nil | 保留原错误 | PASS |
| 23 | 同上 / live 成功但空 | 空快照 | 明确 "empty" 错误 | PASS |
| 24 | `TestNormalizeBailianChannelBaseURLEdgeCases` / 空 | `"  "` | `""` | PASS |
| 25 | 同上 / 裸主机补 scheme | `dashscope.aliyuncs.com` | `https://dashscope.aliyuncs.com` | PASS |
| 26 | 同上 / 裸 aliyuncs 映射 | `aliyuncs.com` | `https://dashscope.aliyuncs.com` | PASS |
| 27 | 同上 / www 映射 | `https://www.aliyuncs.com` | dashscope 主机 | PASS |
| 28 | 同上 / 剥 compatible-mode/v1 | `.../compatible-mode/v1` | 根主机 | PASS |
| 29 | 同上 / 尾斜杠 | `.../compatible-mode/v1/` | 根主机 | PASS |
| 30 | 同上 / 仅 /v1 | `.../v1` | 根主机 | PASS |
| 31 | 同上 / query+fragment | `.../v1?x=1#frag` | 根主机 | PASS |
| 32 | 同上 / 国际站主机 | `dashscope-intl.aliyuncs.com/compatible-mode/v1` | 保留国际主机 | PASS |
| 33 | 同上 / 大写主机 | `https://ALIYUNCS.com/` | 映射为 dashscope | PASS |
| 34 | 同上 / 自定义域名路径 | `gateway.example.com/api/` | 路径保留 | PASS |
| 35 | `TestParseOpenAIModelIDsUnexpectedShapes` / data 为对象 | `{"data":{"id":"gpt-4"}}` | 报 response 错误 | PASS |
| 36 | 同上 / data 为字符串 | `{"data":"gpt-4"}` | 报错 | PASS |
| 37 | 同上 / null id | `{"id":null}` + 有效项 | null 过滤，保留有效项 | PASS |
| 38 | 同上 / 尾部垃圾 | `{...}garbage` | 报错 | PASS |

### 3.2 价格获取准确性与身份隔离（service 层）

| # | 测试函数 / 场景 | 极端 / 意外输入 | 预期 | 实际结果 |
|---|---|---|---|---|
| 39 | `TestNormalizeBailianPriceUnitRobustness` | 14 种单位写法（每百万tokens/PER 1M TOKENS/每次/次/per request/每万字符/per 10k chars 等） | 正确归一到 per_1m_tokens/per_call/per_10k_chars 等 | PASS（14/14 子用例） |
| 40 | 同上 / 未知单位 | `unknown-unit`, `""`, `"  "` | 返回 `("",false)` | PASS |
| 41 | `TestNormalizeUterRouteModelKeySeparatorEquivalence` | 6 种分隔符写法 + 大小写 | 全部折叠为 `claude:fable:5:1` | PASS |
| 42 | 同上 / 连续分隔符 | `---gpt___6...` | `gpt:6` | PASS |
| 43 | 同上 / 纯分隔符 | `"  /\\|  "` | `""` | PASS |
| 44 | 同上 / 大小写不敏感 | `o3` vs `O3` | 相等 | PASS |
| 45 | `TestNormalizeCatalogModelNamesEdgeCases` / nil | `nil` | 空 | PASS |
| 46 | 同上 / 全空白 | `["","  ","gpt-4"]` | `[gpt-4]` | PASS |
| 47 | 同上 / 分隔符去重 | `claude-fable-5.1` + `claude-fable-5-1` | 保留首个拼写 | PASS |
| 48 | 同上 / 大小写去重 | `GPT-4` + `gpt-4` | 保留首个 | PASS |
| 49 | `TestUterRouteCatalogModelNamesExcludesHiddenAndDedups` / nil 快照 | `nil` | nil | PASS |
| 50 | 同上 / 隐藏剔除+去重 | 含隐藏、重复、空白、`kept.b`/`kept-b` | 隐藏剔除、空白丢弃、同归一化键保留首个 | PASS |
| 51 | `TestFetchUterRouteUpstreamMalformedPayloads` / HTTP 500 | 500 + `oops` | 报 "HTTP 500" | PASS |
| 52 | 同上 / 非 JSON | `<html>not json</html>` | 报 "decode" | PASS |
| 53 | 同上 / success=false | `{"success":false,...}` | 报 "success=false" | PASS |
| 54 | 同上 / 空 data | `{"success":true,"data":[]}` | 报 "no models" | PASS |
| 55 | 同上 / 全空白模型名 | `{"model_name":"  "}` | 报 "no usable model names" | PASS |
| 56 | `TestFetchUterRouteUpstreamVendorSemanticsEdge` | vendor_id 缺失(nil) / 0 / -3 / 7 | nil 和正数保留；≤0 进 ExcludedModels | PASS |
| 57 | `TestIsUterOwnedPricingChannelTypePriority` / 类型优先 | 60/64/65 + dreamrouter host / 空 host | 全部判为 Uter 自有（防改 host 逃逸） | PASS |
| 58 | 同上 / 遗留 host 兜底 | 配置 route 主机后普通类型 + 子域 | 命中 | PASS |
| 59 | 同上 / 百炼 | type17 + dashscope | 非 Uter 自有 | PASS |
| 60 | `TestUpstreamProviderForChannelTypeFirstMapping` | type60+ dreamrouter / type65 / type64 | 恒 `uter`（八维全 SUPPORTED，不被主机降级） | PASS |
| 61 | 同上 / 百炼 | type17 | `alibaba-bailian` | PASS |
| 62 | 同上 / 未知主机 | type1 + unknown host | `newapi-compatible`，PerMinute=UNSUPPORTED | PASS |

### 3.3 定价身份隔离与展示契约（model 层）

| # | 测试函数 / 场景 | 输入 | 预期 | 实际结果 |
|---|---|---|---|---|
| 63 | `TestChannelPricePreferredMatrix` / 绝对价胜占位表达式 | `abs(6.6)` vs `expr(inputUSD=1)` | 绝对价胜 | PASS |
| 64 | 同上 / 表达式永不胜绝对价 | `expr` vs `abs(6.6)` | 表达式负 | PASS |
| 65 | 同上 / 低绝对价胜 | `abs(3.3)` vs `abs(6.6)` | 低者胜 | PASS |
| 66 | 同上 / 高绝对价负 | `abs(9.9)` vs `abs(6.6)` | 高者负 | PASS |
| 67 | 同上 / 相等保 incumbent | `abs(6.6)` vs `abs(6.6)` | false | PASS |
| 68 | 同上 / 两表达式保 incumbent | `expr` vs `expr` | false | PASS |
| 69 | 同上 / 更小占位值仍负 | `expr(0.01)` vs `abs(0.1)` | 表达式仍负 | PASS |
| 70 | 同上 / 零绝对价胜 | `abs(0)` vs `expr` | 绝对价胜 | PASS |
| 71 | `TestChannelPriceDisplayViewNeverLeaksInternalMode` / tiered expr | quotaType=4 + expr | wire QuotaType=0 + BillingMode/Expr，内部 4 不外泄 | PASS |
| 72 | 同上 / review-only | quotaType=-1 | 无可计费价 | PASS |
| 73 | 同上 / 按秒/按分钟 | quotaType=2/3 | 保持 wire 类型 | PASS |
| 74 | `TestLoadChannelInternalPricesIgnoresMalformedAndDisabledRows` | 启用+禁用渠道各一价格行 | 禁用渠道不贡献价格；启用渠道正常加载 | PASS |

### 3.4 三类渠道创建全流程 E2E + 既有回归（既有测试）

| # | 测试套件 | 覆盖 | 结果 |
|---|---|---|---|
| E1 | `TestUterRouteCreateFlow_StepByStep` / `TestUterRouteEditFlow_StepByStep` | Uter Route：草稿→目录同步→模型发现→发布闸门 | PASS |
| E2 | `TestCreateUterAPIChannels*` | Uter.api：每槽一渠道/单渠道多 key/系统设置补 key | PASS |
| E3 | `TestDraftPublishBlockersRequireBillablePrices` 等草稿系列 | 草稿发布闸门、幂等、多 key 模式、abilities 重建 | PASS |
| E4 | `TestFetchBailianAKModelIDsFailsClosedWithoutCredentials` | 百炼 AK 无凭据 fail-closed | PASS |
| E5 | `TestNormalizeBailianChannelBaseURL` / 控制台 URL 拒绝 / compatible 路径剥离 | 百炼 URL 校验 | PASS |
| E6 | `TestFetchUterRouteModelsUsesPricingCatalogNotRawModelList` | Uter Route 目录权威（隐藏模型不入库） | PASS |
| E7 | `TestFetchBailianModelsNeverFallsBackToBuiltInCatalogue` | 百炼永不回退内置目录 | PASS |
| E8 | `TestFetchUterAPIModelsIgnoresStaleFormBaseURL` | Uter.api 忽略过期表单 baseURL | PASS |
| E9 | `TestFetchChannelUpstreamModelIDsFiltersByChannelName`（WIP 新增） | 档位渠道模型族泄漏守卫 | PASS |

### 3.5 前端渠道创建向导健壮性（既有测试，4 文件 41 用例）

| 渠道 | 关键健壮性场景 | 结果 |
|---|---|---|
| 百炼（11 用例） | 无 key 不自动建草稿、多密钥目录为空仍展示已发现模型、编辑态不重复 apply、手动同步、Region/Workspace 切换 | 11/11 PASS |
| Uter.api（16 用例） | 未选分组/空密钥/纯空白行不发包、单/批/多密钥模式、分渠道失败报 warning 非 success、请求抛错/created=0 不误报成功、分组为空、价格目录空态、编辑态 PUT | 16/16 PASS |
| Uter Route（10 用例） | 草稿失败重试、目录同步失败 toast、切换折扣组重同步、endpoint 查询失败仍可进入、编辑态不自动建草稿 | PASS |
| channel-auto-provision | 自动供给 | PASS |

---

## 4. 已发现修复问题的回归确认

| 历史问题 | 回归守卫测试 | 结果 |
|---|---|---|
| 表达式占位价劫持（inputUSD=1 恒赢绝对价） | `TestLoadChannelInternalPricesAbsolutePriceWinsOverExpressionRow` + 本报告 #63–#70 | PASS |
| 写侧双写脏行（UterRoute 走 generic 同步） | `TestUterRouteChannelTypeReroutesGenericSyncToCatalog`, `TestIsUterOwnedPricingChannelCoversAllDedicatedTypes` + 本报告 #57–#59 | PASS |
| Uter Route 裸 /v1/models 泄漏隐藏模型 | `TestFetchUterRouteModelsUsesPricingCatalogNotRawModelList` + 本报告 #49/#50/#56 | PASS |
| 百炼控制台 URL 当 API 端点 / 回退全量目录 | `TestNormalizeBailianChannelBaseURL`, `TestFetchBailianModelsNeverFallsBackToBuiltInCatalogue` + 本报告 #24–#34 | PASS |
| 模型族泄漏（Claude/GPT 混模） | `TestFetchChannelUpstreamModelIDsFiltersByChannelName`, `TestFilterModelNamesByChannelName` + 本报告 #6–#9 | PASS |
| 密钥泄漏到错误主机 / 错误文本脱敏 | `TestFetchUterAPIModelsIgnoresStaleFormBaseURL` + 本报告 #12–#15 | PASS |
| 类型优先判定（改 host 逃逸） | `TestUpstreamProviderForChannelMapsTypesAndFallback`, `TestUterProviderSupportsEveryPriceDimension` + 本报告 #57–#62 | PASS |
| 渠道变更未失效前端 pricing 缓存 | `channel-actions.ts` 16 处失效 + `invalidatePricingQueries`（前端代码事实核对，本次未改） | 已接线（未在本次改动范围） |

---

## 5. 测试过程中发现并修正的 3 处期望偏差

以下均为**测试对真实契约理解有误**，以代码真实行为为准校正断言，**未修改任何产品代码**：

1. `resolveCatalogModelFallback` 在 live 与内置目录都为空且无错误时，返回 `(空, nil)`（调用方处理空），而非抛 "empty" 错误。"empty" 错误属于 `resolveUterRouteModelFallback`。已拆分为两个测试分别断言真实契约。
2. `UterRouteCatalogModelNames` 中 `kept.b` 与 `kept-b` 归一化后为同一键（`normalizeUterRouteModelKey` 折叠 `.`/`-`），只保留首个拼写——这是**正确**的反重复行为，非缺陷。
3. 构造函数 `float64Ptr` 已在同一 package 的既有测试文件中定义，复用之（避免重复声明）。

---

## 6. 门禁证据汇总（实际命令 + 退出码）

| 命令 | 退出码 | 说明 |
|---|---|---|
| `go build ./...` | 0 | 全模块构建 |
| `go test ./controller -run <9 新测试> -count=1` | 0 | controller 新增用例 |
| `go test ./service -run <8 新测试> -count=1` | 0 | service 新增用例 |
| `go test ./model -run <3 新测试> -count=1` | 0 | model 新增用例 |
| `go test ./controller -run <全流程+回归> -count=1` | 0 | 三类渠道全流程 E2E + 回归 |
| `go test ./controller -count=1` | 0（110.917s） | controller 全量 |
| `go test ./service -count=1` | 0（20.728s） | service 全量 |
| `go test ./model -count=1` | 0（15.338s） | model 全量 |
| `bunx vitest run <4 前端文件> -c vitest.config.ts` | 0（41/41） | 前端三类创建向导 |
| `go vet ./controller ./service ./model` | 0 | 静态检查 |
| `git diff --check` | 0 | 无空白错误 |
| `gofmt -l <3 新文件>` | 空 | 格式合规 |

---

## 7. 剩余风险与说明

- **并发 WIP 未触碰**：工作区既有的 `channel_upstream_update.go`/`generic_upstream_pricing.go`（模型族过滤修复）及前端 billing-probe 相关改动均为其他会话产出，本次未覆盖、未提交。
- **live 上游测试**：`bailian_sync_live_test.go`、`pricing_audit_live_test.go` 等需要真实凭据/网络，本次未运行（其逻辑已由本地 fixture 与纯函数测试覆盖）。
- **未执行部署**：未 rebuild、未重启、未提交（用户未授权）。
- 状态判定：**FULLY_VERIFIED**——所有列出的命令均实际执行并返回 0，无失败项。
