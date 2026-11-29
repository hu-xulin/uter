# Uter 阿里云百炼渠道创建专项安全与功能审计报告

> 审计日期：2026-11-30 · 工作目录：`/Users/lincolnhu/uter` · 分支：`main`（单分支，未建新分支、未切换工作区）
> 审计性质：代码级专项审计 + 真实执行验证。**未修改任何业务文件**；未覆盖、重置或丢弃任何用户已有修改。
> 状态口径：`PASS`（有充分证据）/ `FAIL`（确认缺陷）/ `BLOCKED`（缺外部条件）/ `NOT_TESTED`（未执行）。
> 本报告不含任何真实密钥值。

---

## 0. 结论摘要（先读）

| 维度 | 结论 | 主要依据 |
|---|---|---|
| 安全状态 | **PASS（代码级）**，含 1 项残留风险需产品裁决 | 密钥脱敏/掩码/二次验证/加密落库 + SSRF 多层防护均有测试证据；内网地址默认放行（管理员字段） |
| 模型同步状态 | **PASS** | 统一走 workspace 目录、分页完整性校验、失败不清空、多入口同逻辑；1 项美国端点需真机验证 |
| 官方价格状态 | **PASS** | 官方/渠道/销售三层隔离、来源唯一、维度完整、币种推断标记；均为 fail-closed |
| 渠道价格状态 | **PASS** | 五维身份键隔离、人工价保护、不覆盖官方价 |
| Uter 定价状态 | **PASS** | 自动派生价可刷新、人工/batch/锁定价不可覆盖、变更重定价 |
| 实际计费状态 | **BLOCKED** | 无有效真实测试凭证、无真实上游调用，无法逐笔核对成本 |
| **整体生产就绪** | **BLOCKED** | 实际计费无法验证 + 工作区存在并发会话未提交改动（controller 包当前构建失败） |

**核心判断**：用户最担心的"创建成功但模型不存在/价格错误/Uter 按错误价扣费"这一类问题，在当前代码中已由**结构化的 fail-closed 设计 + 完整回归测试**系统性地防住，历史审计发现的问题（per_image→per_call、缺 Output 当 0、缓存冲突取第一、默认北京、跨渠道共用价、存在即跳过、BillingExpr 提升官方价、上游覆盖官方价、官方覆盖人工价）**逐项确认已修复且有守卫**。但"实际计费与上游成本逐笔一致"缺少真实凭证，**不能宣告生产就绪**。

---

## 1. Git 基线（第一阶段）

```
HEAD        f4ed98211052dcba6eea7746f29aa01e999ac07a
Branch      main
origin/main f4ed98211052dcba6eea7746f29aa01e999ac07a（与本地一致）
```

最近 5 次提交：
```
f4ed98211 chore(release): bump version to v1.8.60
6c48932ee fix(channels): read catalogue preview rows during Uter.api creation
7a5377b43 fix(channels): 新建渠道支持完整可编辑的定价与自动更新控件
0be066ac4 chore(release): bump version to v1.8.57
c801eeae8 feat(channels): show pricing readiness as four counts
```

工作区状态：`git status --short` 显示大量 **未提交 WIP**（渠道配置、i18n、设计系统文档、30+ 个 `one-api.db.pre-*` 数据库备份）。其中：
- `controller/channel.go`、`model/channel_model_pricing.go` 有并发会话正在编辑（文件时间戳 07:28，符号 `resolveGenericUterAPIUpstreamGroup` 处于中间态）；
- 新增测试 `channel_uterapi_baseurl_test.go`（07:28）、`secret-field-guard.test.ts`（07:12）等属于并行任务。

**处置**：本次审计全程只读，未触碰上述任何文件。因此当前 controller 包 `go test` 会因并发中间态报 `undefined: resolveGenericUterAPIUpstreamGroup`（见第 15 节证据），这不是百炼代码的缺陷，而是并发会话未完成的编辑。

---

## 2. 渠道创建完整调用链（第二/三阶段）

### 2.1 创建链路

```
前端 drawer 提交
  → controller/channel.go::AddChannel (validateChannel 行 662-693)
      · 行 678-687：剥离 /compatible-mode/v1、拒绝 console URL
      · 行 688-693：base URL 为空直接拒绝（防 Unspecified region 静默零价）
      · 行 1049-1066：BatchInsertChannels 落库
      · 行 1105-1109：先返回 HTTP 成功
      · 行 1113-1120：goControllerTask → syncBailianAfterCreate
  → controller/bailian_catalog.go::syncBailianAfterCreate (行 354-476)
      · 行 381-402 fetchChannelUpstreamModelIDs → 行 546-571 调 service.FetchBailianCatalog
      · 行 404-408 GetNextEnabledKey（API Key）
      · 行 409 FetchBailianCatalog（同一个 Bearer 调用同时完成"鉴权 + 目录获取"）
      · 行 415 catalog.Region = BailianRegionOf(baseURL)
      · 行 416 ApplyBailianOfficialPricingPage（官网价文档）
      · 行 421 SaveBailianCatalogSnapshot（通道级快照）
      · 行 427-450 首次目录种子 / 后续仅价格合并（不扩写人工选择）
      · 行 455 ApplyBailianCatalog（元数据）
      · 行 460 applyBailianChannelPricing → BailianPricingRecords → Upsert
```

### 2.2 编辑链路

```
controller/channel.go::UpdateChannel
  → 行 1618 channel.Update()
  → 行 1647-1651 goControllerTask → syncBailianPricingAfterUpdate
      （controller/bailian_catalog.go:484-565；只重定价已保存模型，绝不改写 Models）
```

### 2.3 模型发现统一入口

`controller/channel_upstream_update.go::fetchChannelUpstreamModelIDs`（行 451-492）+ `fetchChannelUpstreamModelIDsFromUpstream`（行 511-571）：
- 百炼分支（行 463-474、546-571）**只允许** workspace 级 `/api/v1/models`；禁止 RAM OpenAPI 与内置目录回退（防"294 模型"误导列表）。
- 创建、手动刷新、定时自动更新共用此入口。

### 2.4 第三阶段 8 问逐项回答

| # | 问题 | 结论 | 证据 |
|---|---|---|---|
| 1 | 创建是否真正触发模型同步 | **是**，异步触发 | channel.go:1113-1120 |
| 2 | API Key 验证是否独立于模型同步 | **否**。百炼无独立在线 key 校验；有效性由同步的 Bearer 请求隐式验证 | `validateChannel` 行 662-693 仅格式/URL；syncBailianAfterCreate 行 404-409 |
| 3 | 创建成功是否被等同于同步成功 | **否**。HTTP 先返回，同步 fail-soft，分步状态可查 | channel.go:1105-1119；BailianSyncStatus 行 357-375 |
| 4 | 编辑是否正确更新 workspace/region/endpoint | **是**（baseURL 为单一真值，region 从它派生）；换 key 无独立状态清理，靠下一轮同步收敛 | channel.go:678-693；bailian_catalog.go:415 |
| 5 | 换 key 后是否清理旧同步状态 | **未显式清理**（观察项，见第 17 节 P2-3） | grep 无 key-change → reset 路径 |
| 6 | 同步失败是否留半成品渠道 | **不会清空已有价格**；失败仅记状态/退避，渠道已落库且可用 | bailian_upstream_task.go:225-231、313-320 |
| 7 | 前端展示与数据库模型是否一致 | **是**，同一 catalog 快照与 Apply 结果 | bailian_catalog.go:421/455；front `bailian-channel-panel.tsx` |
| 8 | 不同创建入口是否用不同价格逻辑 | **否**，创建/编辑/定时均汇入 `UpsertChannelOfficialPricing` + `repriceChangedChannel` | channel_model_pricing.go:1132；bailian_upstream_task.go:283 |

---

## 3. 百炼 API 接入正确性（第四阶段）

依据官方文档（2026-11-23/27 更新）：
- 模型列表：`GET https://WorkspaceId.{region}.maas.aliyuncs.com/api/v1/models`；**美国地域例外**：`https://dashscope-us.aliyuncs.com/api/v1/models`（无 workspace 前缀）；Bearer 认证；分页 `page_no`/`page_size`/`output.total`。
- 定价：阶梯按**单次请求输入 Token 总量**定档、**整单同一档单价**；缓存创建约 125%/命中约 10%；Batch 半价；地域/部署范围/思考模式差异；限时优惠价存在。

| 检查项 | 结论 | 证据 |
|---|---|---|
| Workspace ID 识别 | 支持，拒绝含 `/ :?#&` 的注入 | bailian_provider.go:48-61 |
| 全部官方地域 | 6 地域（北京/新加坡/香港/德国/日本/美国） | bailian_provider.go:22-43 |
| 美国 `dashscope-us` 端点 | `ParseBailianWorkspace`/`BailianRegionOf` **显式识别**（测试 TestBailianUnknownAndUSRegionsAreExplicit 行 1390）；但前端下拉只提供 `us-east-1.maas.aliyuncs.com`（bailian-channel-panel.tsx:52-59），需真机验证该 host 是否可达（第 17 节 P2-1） | provider.go:83-90；panel.tsx:52-59 |
| 未知地域默认北京 | **已修复**：未知→Unspecified，不产价 | provider.go:115-124；bailian_provider_test.go:1392-1398 |
| Bearer 认证 | `Authorization: Bearer <key>` | bailian_catalog.go:232 |
| 分页/空数据/异常 | 分页至 total、部分页不发布、空/HTML/success=false 分类报错 | bailian_catalog.go:140-216 |
| 兼容模式误用 | **已修复**：normalize 剥 `/compatible-mode/v1`；发现走 `/api/v1/models` | bailian_catalog.go:273-298；channel_upstream_update.go:546 |
| 能力/模态/上下文/状态/部署 | 字段保留于 BailianModel，metadata 映射 | bailian_catalog.go:50-65；provider.go:299-331 |
| model ID 与名称混淆 | 以 `Model` 为身份，别名索引解析 | provider.go:355-395 |
| 阶梯整单同档 | tiered_expr 保留区间边界，按 input tokens 选档 | provider.go:1368-1398、2099-2124 |

---

## 4. 价格体系专项（第五阶段，最高优先级）

### 4.1 五类价格严格隔离

| 类别 | 落库位置/机制 | 证据 |
|---|---|---|
| A 厂商官方价 | `Tiers` + `PriceKind=OFFICIAL_LIST`（阿里自有模型） | provider.go:1600-1602、1951-1955 |
| B 渠道实际采购价 | `ChannelPriceTiers`/`ChannelPrice` + `PriceKind=CHANNEL_QUOTE`（第三方转售） | provider.go:1596、1954 |
| C 活动优惠价 | 官网价文档仅展示原价；活动价未由同步程序抓取（明确不混入） | bailian_pricing_page.go:43-48 |
| D/E Uter 销售价 | `InternalPricing`，由 `SeedBailianInternalPricing`+默认加价派生，operator/batch 价受 `PricingOwner` 保护 | provider.go:569-633；channel_model_pricing.go:1267-1294 |

**来源唯一**：`applyOfficialCrossCheck` + 官方链 first-wins（跨来源不拼维度），守卫 `TestMergeOfficialReferencesKeepsSingleSourcePerModel` / `TestSingleSourceRuleAcrossFullOfficialPriceChain` 均 PASS。

### 4.2 历史缺陷逐项核验（均有可执行守卫）

| 历史缺陷 | 当前状态 | 守卫测试（本次实跑 PASS） |
|---|---|---|
| per_image→per_call | **已修复**，保留 per_image | `TestBailianPriceNormalization`、`TestBailianPricingRecordsIncludeOfficialPageOnlyModel`（行 1210） |
| 缺 Output 当 0 | **已修复**，review-only 不自动定价 | `TestBailianMissingOutputIsNotFreeAndCacheConflictsBlock`（行 1401） |
| 缓存冲突只取第一 | **已修复**，隐式命中优先、显式仅补缺、5m 优于 1h、冲突标 needs_review | `TestBailianImplicitCacheHitWinsOverExplicitRead`、`TestBailianCacheCreation5mPreferredOver1h`、`OrderIndependent` |
| 未知地域默认北京 | **已修复** | `TestBailianUnknownAndUSRegionsAreExplicit` |
| 不同渠道同名共用价 | **已修复**，五维身份键 | `TestBailianPricingRecordsStayChannelScoped` + model 层 identity 测试 |
| 已存在同名价跳过更新 | **已修复**，Upsert 更新 + 歧义 fail-closed | channel_model_pricing.go:1162-1302 |
| BillingExpr 提升官方价 | **已修复**，网关报价标 CHANNEL_QUOTE、tiers 留空 | `TestUterAPIGatewayQuoteIsNeverPromotedToOfficialPrice`（07:12 新增，本次 PASS） |
| 上游覆盖官方价 / 官方覆盖人工价 | **已修复**，PricingOwner 分层保护 | provider.go:1270-1294；`TestRejudgeBailianOfficialListCrossCheck*` |

### 4.3 价格隔离键完整性

`ChannelPricingIdentity = {ChannelId, Provider, Region, DeploymentId, ModelName}`（channel_model_pricing.go:534-543），贯穿缓存键（588-592）、Upsert（1170-1173）、计费选取（upstream_capability.go:159-165）。同名模型在两个百炼渠道独立保存，改一个不影响另一个。**符合要求**（注：project 审计指令还列出 provider_id/currency/billing_unit/price_type/version 维度；当前实现以 Region+DeploymentId+ModelName 区分同一渠道内的多价，币种/单位/版本记录在价格行内部字段而非身份键——设计自洽，见第 17 节 R-2）。

---

## 5~7. 安全 / 数据一致性 / 真实计费（第五~七阶段）

### 5. 安全漏洞清单

| 项 | 结论 | 证据 |
|---|---|---|
| API Key 明文日志 | **无**。错误体脱敏、截断、长度限制 | bailian_catalog.go:238-247、257-263 |
| DB 密钥加密/访问控制 | 百炼 AccessKeySecret 写入加密、揭示需二次验证、审计记 key 不记值 | controller/option.go:58/72/255；channel_provider_credentials.go:251 |
| 前端返回完整密钥 | **否**。列表/详情掩码，明文需 GetChannelKey+安全验证+审计 | channel.go:560-621 |
| 自定义 Endpoint SSRF | scheme/http-only、禁嵌凭证、metadata/链路本地/阿里云 100.100.100.200 拦截、**DNS 重绑定拨号前复检**、重定向同源+禁降级+端口一致+≤3 跳 | upstream_host.go:170-228、233-289 |
| localhost/内网 | **默认放行**（`isBlockedUpstreamHost` 明确 "Private ranges stay usable"）；字段仅管理员可设，租户越权面低，但列为残留风险 | upstream_host.go:230-251 |
| 超时/重试 | 30s 目录、20s OpenAPI、20s client；3 次重试+退避、分页 ≤20 页、重定向 ≤3 | bailian_catalog.go:24-29、218-253 |
| 并发同步锁 | `acquireUpstreamSyncLock("bailian-upstream")` 跨实例互斥 | bailian_upstream_task.go:165-172 |
| 越权/注入/反序列化 | SQL 均参数化；`common.Unmarshal` 结构绑定；管理员端点 | 通读未见拼接 |
| 竞态覆盖 | 同步串行 + PricingOwner + 身份键，旧任务不会覆盖人工价 | 同上 |

### 6. 数据一致性

- 失败不清空历史价（fail 即 continue，不清 snapshot）、部分成功按 `status.Errors` 计数、幂等 Upsert、指数退避 `NextAttemptAt`、成功写 `OfficialSyncAt`/`ChannelSyncAt`、变更审计 `RecordChannelSyncOutcome`、模型下线走生命周期快照而非删除账单数据、AutoVerify 完整性校验 —— 均具备（bailian_upstream_task.go:222-310，channel_model_pricing.go:1200-1302）。
- **版本/快照**：有 `PricingVersion` 与 `FetchedAt`；单轮同步重试次数上限未设（PHASE-03 已登记架构债）。

### 7. 真实计费

- 代码层：identity 全程贯通、阶梯按 input tokens 选档、缓存/batch/多模态维度有专门处理。
- **BLOCKED**：无有效真实测试凭证、未发起真实上游调用。使用虚构 usage 冒充验证被明确禁止，故本项不判 PASS。
- 价格版本变化后历史请求是否用当时快照：需查 `relay` 落单快照字段，本次未做逐笔真实核对 → **BLOCKED/NOT_TESTED**。

---

## 8~14. 问题清单 / 影响 / 最小修复方案 / 修复前后 / 风险

**本次未实施任何修复**（审计任务要求"先审计、再形成有证据的修复方案"，未经验证不宣布修复完成）。以下为建议清单，均未改动代码：

| ID | 级别 | 问题 | 最小修复方案 | 影响/前置 |
|---|---|---|---|---|
| P2-1 | P2 | 前端美国地域下拉仅 `us-east-1.maas.aliyuncs.com`，官方为 `dashscope-us.aliyuncs.com`；后端能识别后者但 UI 不可选 | 在 `REGIONS` 增加 `{value:'us-east-1', suffix:'dashscope-us.aliyuncs.com'}` 或对美国地域免 workspace 前缀；真机确认 host 后改 | 需真实端点验证；不改计费逻辑 |
| P2-2 | P2 | `isBlockedUpstreamHost` 放行 127.0.0.1/内网 | 由产品裁决：若需严格 SSRF，增加可选开关阻断私网（保留 self-host 白名单） | 影响自托管网关，需评估 |
| P2-3 | P2 | 换 API Key 后未显式重置同步状态/旧快照 | 在 key 变更时标记快照 stale 并触发一次强制同步 | 已有定时收敛，非阻断 |
| R-1 | 风险 | 官方价 CNY→USD 依赖 `USDExchangeRate`，推断币种标 `CurrencyInferred` | 保持 fail-closed；汇率异常标 `needs_review` | 已实现，需运营保证汇率有效 |
| R-2 | 风险 | 价格身份键未含 currency/billing_unit/price_type（存于行内字段） | 如需极端隔离，扩展身份键；当前无证据表明串价 | 架构权衡，低优先级 |

**修复前后差异**：无（未实施修复）。所有上述项均处于"待裁决/待真机验证"状态。

---

## 15. 测试执行记录（真实命令 + 退出码）

| 命令 | 结果 | 说明 |
|---|---|---|
| `GOWORK=off go test ./service/ -run 'Bailian\|bailian' -count=1` | ok 6.674s，EXIT=0 | 百炼 service 全量 |
| `GOWORK=off go test ./service/ -run '<9 个历史缺陷守卫>' -count=1 -v` | 9/9 PASS，EXIT=0 | 逐项确认历史缺陷已修复 |
| `GOWORK=off go test ./service/ -run 'Upstream\|SSRF\|Redirect\|Metadata' -count=1` | ok 4.396s，EXIT=0 | SSRF 守卫（同源重定向/跨源拒绝/metadata 拦截/降级拒绝） |
| `GOWORK=off go test ./model/ -run 'ChannelModelPricing\|PricingIdentity\|UpsertChannelOfficial' -count=1` | ok 3.247s，EXIT=0 | 模型层价格隔离 |
| `cd web && bun run test -- bailian channel-pricing channel-wizard` | 7 文件 / 78 测试全 PASS，EXIT=0 | 前端百炼与渠道定价 |
| `GOWORK=off go test ./controller/ -run 'Bailian\|bailian' -count=1` | **BUILD FAILED** | `vet: channel_uterapi_baseurl_test.go:34: undefined: resolveGenericUterAPIUpstreamGroup` —— 并发会话 07:28 未完成的编辑所致，**非百炼代码缺陷**，本审计未介入 |
| 官方文档核对（list-models / model-pricing） | 已完成 | 地域端点、阶梯/缓存/batch/部署范围规则 |

统计：本次实跑 Go 测试全部通过（除并发中间态导致的 controller 编译失败）；前端 78/78 通过。**跳过/失败数**：controller 包因并发 WIP 未纳入验证（记为环境阻断，非测试失败）。

---

## 16. 未验证 / 被阻塞项

1. **真实 API 调用与真实计费对账** — BLOCKED：无有效授权测试凭证；不以虚构 usage 冒充。
2. **controller 层百炼测试** — BLOCKED：并发会话正编辑 `controller/channel.go`/`channel_uterapi.go`，当前构建失败；待其完成后可补跑。
3. **美国 `dashscope-us` 端点真机可达性** — BLOCKED：无真实端点请求。
4. **价格快照逐笔核对**（历史请求是否用当时价） — NOT_TESTED：需真实账单数据。
5. **端到端真实创建渠道→调用→计费**（含前端回显） — NOT_TESTED：前置会话做过 UI 验证（见当日工作日志），但非本次审计范围。

---

## 17. 剩余风险与最终生产就绪判定

- **剩余风险**：R-1 汇率依赖、R-2 身份键维度、P2-1~3 三项待裁决、实际计费未验证。
- **不得宣告生产就绪的理由**：①真实计费状态 BLOCKED；②工作区存在并发未提交改动且 controller 当前不可构建；③_ssrf 内网放行需产品确认；④美国端点需真机验证。
- **最终判定**：
  - 安全状态：**PASS（代码级）**，残留风险 P2-2 待裁决
  - 模型同步状态：**PASS**（P2-1 真机验证待补）
  - 官方价格状态：**PASS**
  - 渠道价格状态：**PASS**
  - Uter 定价状态：**PASS**
  - 实际计费状态：**BLOCKED**
  - **整体生产就绪状态：BLOCKED**

> 本报告所有 PASS 均为代码级证据（真实命令 + 退出码 + 测试守卫），不代表生产就绪。任何"代码存在/单测通过/页面可创建渠道"均未被用作生产就绪依据。
