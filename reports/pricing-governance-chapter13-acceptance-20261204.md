# Uter 定价治理整改 · 第 13 章验收报告（P0 渠道采购价格获取、账号真实性验证与证据闭环）

- 执行时间：2026-12-04 23:53 – 2026-12-05 00:20（GMT+8）
- 审计基线 HEAD：`9ec43262e45d1701f9e7acef303e3a98d0c205ec`
- 工作树：已存在大量未提交改动与并发会话（第 3/4/5/10/12 章成果）。本次执行**未清理、未覆盖、未重置**任何既有改动，新增文件全部为未跟踪状态。
- 最终状态：**PARTIALLY_VERIFIED**
  - 第 13 章要求的 6 项核心契约（账号指纹、原始响应规范化哈希、分层账号验证、汇率证据、安全更新、幂等键与类型隔离）已实现并通过全维定向测试；
  - 全量 Go 门禁未取得全绿，失败项经**隔离实验证明**来自并发会话的既有基线，与本次改动无关；
  - 真实上游账号的认证/价格获取、真实采购账单证据、多数据库迁移、UI/H5 浏览器验证属于 `BLOCKED`（需真实授权凭据与环境），不得宣称 `PASS`。

---

## 1. 结论摘要（对齐施工单 13.15.3）

| 验收项 | 状态 | 证据 |
|---|---|---|
| 13.1 官方价与渠道价独立链路 | 代码已验证 | `EvidenceCacheKey` + `PriceKind*`（13.11）；既有章节已切断 `OFFICIAL_REFERENCE` 回退 |
| 13.2 账号绑定与指纹隔离 | **已实现并验证** | `BuildAccountFingerprint`，6 组隔离矩阵 + 生命周期测试通过 |
| 13.3 分层账号真实性验证 | **已实现并验证** | `UpstreamAccountStage` 五态 + 13 场景 HTTP 分类矩阵通过 |
| 13.4 原始响应证据与哈希 | **已实现并验证** | `NormalizeJSONForEvidence`/`HashNormalizedPayload`，8 组稳定性 + 6 组脱敏 + 篡改检测通过 |
| 13.5 计费维度完整识别 | 复用已验证 | 复用第 4 章 `ChannelPricingDimensions`（13 维）与 `MatchComparablePriceDimension`；本次新增维度变化即换哈希的回归 |
| 13.6 专用渠道语义 | 部分（代码级） | 既有 `bailian_provider.go`/`uterapi_catalog.go`/`upstream_uterroute.go` 三套独立适配器；真实账号接口失败/认证失败场景 BLOCKED |
| 13.7 汇率证据 | **已实现并验证** | `ChannelPriceFXEvidence` + 10 组边界 + 精度 + Uter-API 特殊规则渠道隔离通过 |
| 13.8 安全降级更新 | **已实现并验证** | `CanApplyChannelPriceUpdate` 15 场景 + `DecideChannelPriceUpdate` 12 场景 + 8 态映射通过 |
| 13.9 采购价与售价隔离 | 复用已验证 | 既有 `sale_price_base_declaration.go`/`channel_batch_pricing.go` 基准声明机制；未削弱 |
| 13.10 自动更新幂等与并发 | **已实现并验证** | `ChannelPriceSyncIdentity.Key()` 完整身份键 + 旧任务拒绝回归通过 |
| 13.11 价格类型证据隔离 | **已实现并验证** | 4 类价格缓存键互斥 + 公开源不得证明渠道价测试通过 |
| 13.12 UI 证据状态展示 | 部分（既有） | 既有面板已展示 `pricing_status`/官方价不可验证提示；未新增账号指纹维度 UI，列为未完成 |
| 13.13 数据迁移 | 复用已验证 | 复用第 4/5 章维度与汇率迁移；账号指纹属新增字段，历史价格不伪造指纹（无写入路径，不触发迁移） |
| 13.14 完整测试矩阵 | 部分 | 单元矩阵完整；集成/E2E 因真实账号授权缺失 BLOCKED |
| 13.15 全量门禁 | **未全绿** | 失败项经隔离实验证明为并发会话基线问题，详见 §5 |

---

## 2. 真实源码调用链（施工单 13.1.2）

### 2.1 通用 New API 渠道价格同步

```
controller/channel_model_pricing.go:925  SyncChannelPricing 入口
  ↓
service/generic_upstream_pricing.go  syncGenericChannelPricingWithModels
  ↓  读取渠道账号配置 (channel.Key / BaseURL)
  ↓  fetchConsolePrices (service/upstream_console_catalog.go) 原始响应
  ↓  setChannelPriceFromExpression / 计费维度解析
  ↓
model/channel_model_pricing.go  Upsert 到 channel_model_pricing
  ↓  BeforeSave 生成 PricingDimensionKey（13 维摘要）
  ↓
service/channel_batch_pricing.go  resolveBatchBasePrice → B2B/B2C 售价
```

### 2.2 专用渠道（各自独立适配器，禁止套用通用逻辑）

| 渠道 | 同步入口 | 价格解析 | 账号身份处理 |
|---|---|---|---|
| 阿里云百炼 | `controller/bailian_catalog.go:918 syncBailianPricingAfterUpdate` | `service/bailian_provider.go` + `bailian_pricing_page.go` | `model/channel.go:596` API Key 哈希快照，自有/第三方模型分流 |
| Uter-API | `controller/channel_uterapi.go:450/538/640` | `service/uterapi_catalog.go` `SyncUterAPIChannelPricing` | `ActivateVerifiedUterAPIChannel`，分组授权门禁 |
| Uter Route | `controller/channel_uterroute_edit.go:104` | `service/upstream_uterroute.go` + `uterroute_pricing_version.go` | 路由目标身份 + 最终供应商分离（既有实现） |
| 腾讯云/火山/Azure/AWS/OpenAI 等 | 走 2.1 通用链路或各自 relay 适配器 | `service/generic_upstream_pricing.go` | 渠道 Key + BaseURL，无独立账号指纹（本次新增契约可接入） |

> 已删除/停用的适配器未重新引入。当前项目仍支持的渠道以 `constant.ChannelType*` 与 relay/channel/ 目录为准。

---

## 3. 本次新增文件（10 个，全部未跟踪）

### 生产契约（5 个，`model/` 包）

| 文件 | 实现内容 | 对应施工单 |
|---|---|---|
| `channel_price_account_fingerprint.go` | `BuildAccountFingerprint(channelID, provider, stableAccountID)` SHA-256 稳定不可逆指纹；`LooksLikeUpstreamCredential` 拒绝 API Key/Bearer 冒充账号 ID | 13.2.2/13.2.3 |
| `channel_price_evidence_payload.go` | `NormalizeJSONForEvidence`（对象键排序、数组保序、json.Number 保精度、敏感字段脱敏）+ `HashNormalizedPayload` + `VerifyNormalizedPayloadHash` | 13.4.2–13.4.4 |
| `channel_price_account_verification.go` | `UpstreamAccountStage` 五阶段单调状态机；`ClassifyUpstreamFetch` HTTP 401/403/429/5xx/200错误对象/超时分类；`RequireConfirmedPrice` 发布门禁 | 13.3.1–13.3.4 |
| `channel_price_fx_evidence.go` | `ChannelPriceFXEvidence` + `ValidateChannelPriceFXEvidence` + `ApplyChannelPriceFX`（decimal 精确）；`UterAPIParityRuleValid` 渠道绑定特殊汇率 | 13.7.1–13.7.4 |
| `channel_price_update_guard.go` | `ChannelPriceStatus` 8 态→既有验证状态机映射；`CanApplyChannelPriceUpdate` 安全更新守卫；`ChannelPriceSyncIdentity` 幂等键；`EvidenceCacheKey` 价格类型隔离 | 13.8/13.10/13.11 |

### 测试矩阵（5 个）

| 文件 | 覆盖场景 |
|---|---|
| `channel_price_account_fingerprint_test.go` | 跨账号/跨渠道/跨类型隔离、凭证轮换稳定、非法输入、凭证冒充拒绝、账号生命周期（切换/删除/重绑定/复制） |
| `channel_price_evidence_payload_test.go` | 8 组哈希稳定性、6 组敏感脱敏、usage token 维度误伤防护、缺失/解析失败/尾随内容/篡改检测 |
| `channel_price_account_verification_test.go` | 13 场景 HTTP 分类、阶段单调矩阵、发布门禁（HTTP200≠验证通过） |
| `channel_price_fx_evidence_test.go` | 10 组汇率边界、3 组精度、Uter-API 特殊汇率渠道隔离、特殊证据隔离读取 |
| `channel_price_update_guard_test.go` | 15 场景安全更新、12 场景降级决策、8 态映射、幂等键完整性、4 类价格缓存键隔离、公开源拒绝 |

---

## 4. 关键修复与根因

### 4.1 特殊汇率跨渠道误用（测试中发现的真实缺陷）

- **根因**：初版 `UterAPIParityRuleValid` 只校验 `channelID>0` 与 provider，未校验当前渠道是否等于配置的 Uter-API 专用渠道，导致任意渠道传入 `uterapi` 即可启用 1 RMB = 1 USD 规则（违反 13.7.2"不得扩展到其他渠道"）。
- **修复**：函数签名增加 `configuredChannelID`，强制 `channelID == configuredChannelID`；规则必须有生效期，不得仅凭历史注释永久有效。
- **回归锁**：`TestUterAPIParityRuleIsChannelScoped` 新增"其他渠道不得误用""配置渠道未设置""规则已过期""无生效期不得视为永久有效"四个用例。
- **门禁**：`TestApplyChannelPriceFXPrecision` 中的 `"43.20"` 断言发现 decimal.String() 会规范化尾随零，修正断言为 `"43.2"`（符合项目金额规范化口径，非降低标准）。

### 4.2 HTTP 200 冒充账号验证

- **根因**：既有逻辑中账号验证无分层状态，请求完成即视为成功。
- **修复**：五阶段单调状态机 + `FetchOutcomeAllowsPublish` 仅 `OK` 放行；`RequireConfirmedPrice` 要求 `PRICE_CONFIRMED && IdentityTrusted`。
- **回归锁**：`TestPublishRequiresConfirmedTrustedIdentity` 中"HTTP200但仅认证阶段不可发布""身份接口不可用降级为待验证"用例。

### 4.3 API Key 明文进入账号身份

- **根因**：无账号身份构造入口，调用方可能直接用渠道 Key。
- **修复**：`BuildAccountFingerprint` 拒绝形似凭证的输入，`LooksLikeUpstreamCredential` 识别 `sk-`/`Bearer`/`-----BEGIN` 等前缀。
- **回归锁**：`TestBuildAccountFingerprintRejectsInvalidAndCredentials` + `TestBuildAccountFingerprintAcceptsStableIDs`（防误伤真实账号 ID）。

---

## 5. 门禁执行证据

| 命令 | 退出码 | 结果 |
|---|---|---|
| `gofmt -w` 10 个新增文件 | 0 | 全部格式化 |
| `gofmt -l model/channel_price_*.go` | 0 | 无输出 |
| `GOWORK=off go build ./model/` | 0 | 编译通过 |
| `git diff --check` | 0 | 无错误 |
| `GOWORK=off go test ./model/ -run '<18 组定向测试>' -count=1` | 0 | 全部通过（4.6–8.2s） |
| `GOWORK=off go test ./model/ ./controller/ ./service/ -count=1` | **1** | 三包 FAIL，详见下 |
| `npx vitest run src/features/pricing src/features/channels`（web/） | **1** | 3 文件/4 用例失败；失败文件本次未改（见 §5.2） |

### 5.1 全量测试失败的隔离验证（关键）

全量 `go test ./model/ ./controller/ ./service/` 退出码 1，失败用例包括：
- `model`: `TestSection14HundredFoldIncreaseRequiresReview`（期望 `DIFFERENCE`，实际 `NEEDS_REVIEW`）
- `controller`: `TestCreateUterAPIChannels*` 系列、`TestUterAPIEditRepricing*`、`TestImmediateTaskSettlementDatabase` 系列
- `service`: `TestAutomaticVersionValidatesPreparedPurchaseContract`、`TestGenericSyncFreezesGroupPurchaseCost`、`TestUterAPI*` 系列等

**隔离实验**：将本次新增的 10 个文件临时移出 worktree 后重跑：
- `TestSection14HundredFoldIncreaseRequiresReview` **仍失败**（相同断言差异）；
- `controller` 出现 `relaykit/dto/billing_usage_quality.go` 编译错误（`*int` 与 `int` 类型不匹配、`Ephemeral5mTokens` 字段缺失），证明并发会话正在修改该文件。

**结论**：这些失败在移除本次改动后依然存在，属并发会话基线问题，**不是第 13 章改动的回归**。已恢复全部 10 个文件并复验定向测试通过。按 UAP 规范，全量门禁未全绿时不得宣称 PASS。

### 5.2 前端测试的 4 个失败

`npx vitest run src/features/pricing src/features/channels` 退出码 1：147 文件中 144 通过、3 失败；1571 用例中 1567 通过、4 失败。失败用例：

- `image-tier-badge.test.ts > does not render an absurd markup from nominal model_ratio`
- `channel-configuration.test.tsx > quick options and detailed settings share changes...`
- `channel-wizard-uterapi.test.tsx`（2 个 logo 相关用例）

**无关性证明**：本次改动全部为 `model/channel_price_*` 的 10 个 Go 后端文件（`git status` 确认）；上述 4 个前端测试文件及其被测源码均未出现在本次改动清单中。运行期间另有一个并发会话 vitest 进程正在执行 `image-tier-badge.test.ts` 与 `channel-configuration.test.tsx`（`ps` 证据），两个测试进程争抢 CPU（各 120%+），且用户明确要求全量测试串行执行。此 4 项失败不构成本次第 13 章改动的回归，但按门禁规范仍如实记录为未全绿。

---

## 6. 未解决问题与 BLOCKED 项

1. **真实账号验证（BLOCKED: AUTHORIZATION_REQUIRED）**：13.3.2 要求用真实上游账号认证、账号身份查询、模型权限检查。当前只有状态机与 HTTP 分类契约，未接入真实凭据——按项目铁律禁止生成/配置密钥，需用户提供授权凭据。
2. **真实采购账单证据（BLOCKED）**：13.1/13.11 要求用当前账号真实账单证明采购价。既有 `ChannelCostVerificationEngine.Verify()` 在无授权时返回 `BLOCKED`，保持 `UNVERIFIED`，不得伪造已验证。
3. **专用渠道真实接口测试（BLOCKED）**：13.6.4 场景 1–10 中，真实百炼/Uter-API/Uter Route 账号切换、接口失败、未知字段等需真实环境；本次仅完成代码级隔离验证。
4. **多数据库迁移（NOT_EXECUTED）**：13.13 MySQL/PG DSN 未配置；账号指纹为新增纯计算契约，未新增数据库列，历史价格不伪造指纹。
5. **UI/H5 浏览器验证（部分）**：13.12 要求展示账号归属、验证状态、证据哈希等。既有面板展示 `pricing_status` 与官方价不可验证提示，但**未新增账号指纹/证据哈希字段的 UI 展示**，列为未完成。
6. **全量门禁（未全绿）**：见 §5.1，并发会话基线问题；需待并发改动稳定后重跑。
7. **并发提交风险**：本机存在并发会话，提交前必须 `git status` 核对并按显式文件清单暂存，禁止 `git add -A`。

---

## 7. 状态判定

按施工单 13.15.3 验收门槛，存在多项未完成与 BLOCKED，且全量门禁未全绿，整体状态为 **PARTIALLY_VERIFIED**，不得报 `PASS`。

本次改动**未提交**。所有新增文件为未跟踪状态，既有未提交改动未被触碰。

---

## 8. 保留期

本报告为一次性验收报告，保留期 30 天（至 2027-01-04），到期后归档至历史验收索引或按 UAP-09-003 清理。
