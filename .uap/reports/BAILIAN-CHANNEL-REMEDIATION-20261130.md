# 百炼渠道创建安全边界整改实施报告

> 日期：2026-11-30 · 基线 HEAD：`684e0affa84290517526a4627c54e98a36323fc1`
> 执行原则：先审计、再修复、再测试；不新增价格同步代码；不伪造 PASS；不记录真实密钥。
> 本轮只改代码与测试，未提交、未推送、未重建发布、未重启服务。

---

## 1. 修改文件清单

| 文件 | 改动规模 | 本轮作用 |
|---|---:|---|
| `controller/bailian_catalog.go` | +315 / -? | 逐 Key 验证、目录签名、配置重校验、原子激活入口 |
| `controller/channel.go` | +23 | 创建/编辑时写入并推进 verification generation/fingerprint |
| `controller/channel_draft.go` | +13 | 草稿创建绑定初始 verification 状态 |
| `controller/bailian_multikey_verification_test.go` | 新增 191 行 | 多 Key、401/403、权限差异、配置变更竞态测试 |
| `model/channel.go` | +162 | 配置指纹、价格快照、原子激活边界与事务内二次校验 |
| `model/channel_uterapi_atomic_test.go` | +110 | 激活门禁、陈旧 guard、价格变化、非 pending 测试 |
| `relaykit/dto/channel_settings.go` | +22 | 持久化 `ChannelVerificationState` 与状态常量 |
| `service/bailian_provider.go` | +46 / -? | `BailianKeyVerification` 与同步状态字段 |
| `service/bailian_upstream_task.go` | +25 / -? | 同步指纹去除明文 Key，改 SHA-256 |
| `service/bailian_fingerprint_test.go` | 新增 31 行 | 明文 Key 不落库、Key rotation 指纹变化测试 |

已跟踪文件合计：`646 insertions(+), 70 deletions(-)`；新增测试文件 2 个，共 222 行。

---

## 2. 修复项与修复前后差异

### B1 多 Key 逐 Key 授权

**修复前**：同步只使用一个可用 Key 发现目录，其余启用 Key 的授权失败、权限差异、模型集合差异不会阻断激活。

**修复后**：
- `enabledBailianKeys()` 枚举所有启用 Key，跳过禁用与空 Key。
- `verifyBailianKeys()` 对每个 Key 独立调用真实目录接口；任一 401/403 或目录签名不同即失败。
- 每个 Key 只记录安全指纹、状态、模型数、目录哈希、失败原因，不记录明文 Key。
- 失败时 `FailureStep=verify_keys`，渠道保持禁用与 `CHANNEL_SCOPED_PENDING`。

### B2 逐 Key 审计记录

**修复前**：同步状态没有“哪个 Key 失败”的证据。

**修复后**：`BailianSyncStatus.KeyVerifications` 持久化逐 Key 结果；401/403 的错误文案经脱敏后写入，Key 本体不会进入日志或状态。

### B3 配置变更竞态

**修复前**：任务在启动后读到旧配置，运营编辑 Key/Workspace/Endpoint/Models 后旧任务仍可能继续写价格并激活。

**修复后**：
- 创建与草稿生成 `Generation=1` 和当前配置指纹。
- 编辑关键字段时 bump generation，改 `CHANNEL_SCOPED_PENDING`，禁用渠道与 abilities，重新触发完整验证。
- `bailianConfigStillCurrent()` 在关键步骤后重读渠道；generation/fingerprint 不匹配立即失败。
- 任务自身 seeding 模型后只允许用自己的 generation 重绑指纹；操作者编辑无法绕过。

### B4 明文 Key 入指纹

**修复前**：`bailianChannelFingerprint.Key` 保存明文 API Key。

**修复后**：改为 `KeyFingerprint = SHA-256(trim(key))`；普通 option 行不再含有凭据明文。

### B5 原子激活缺少版本校验

**修复前**：`ActivateVerifiedBailianChannel` 接受 active settings 后直接启用，不校验任务对应的配置版本和价格快照。

**修复后**：
- 新 `ChannelActivationGuard{Generation, Fingerprint, SnapshotID}`。
- 入口先验证 settings 必须为 `CHANNEL_SCOPED_ACTIVE`，guard 三项完整，settings 中 verification 与 guard 一致。
- 事务内再次读取渠道，校验类型、状态、generation/fingerprint、价格快照，再一次性提交 status/settings/abilities。
- MySQL/PostgreSQL 使用 `clause.Locking{Strength: "UPDATE"}`；SQLite 测试不强制行锁。

### B6 价格快照与激活身份绑定

**修复前**：验证后价格若变化，旧任务仍可按旧结论激活。

**修复后**：`ChannelBailianPriceSnapshotID()` 对每个已选模型要求 `PricingStatus=configured` 且 `internal_pricing` 非空，然后按模型名/状态/价格/更新时间生成 SHA-256；激活事务内重新计算并比对。

---

## 3. 新增测试

| 测试 | 覆盖点 |
|---|---|
| `TestEnabledBailianKeysEnumeratesEveryEnabledCredentialSafely` | 仅启用 Key 参与验证；指纹不含 Key 明文 |
| `TestBailianCatalogSignatureDetectsPermissionDifferences` | 模型集合/权限差异产生不同目录签名 |
| `TestVerifyBailianKeysRejectsUnauthorizedCredentialWithoutLeakingKey` | 401、403 各一轮；失败原因包含 HTTP 状态且不含 Key |
| `TestVerifyBailianKeysRejectsDifferentModelSetsBetweenEnabledKeys` | 两个启用 Key 返回不同模型集合时阻断 |
| `TestBailianConfigStillCurrentRejectsChangedGenerationOrFingerprint` | generation 变更、fingerprint 变更均使旧任务失败 |
| `TestBailianChannelFingerprintNeverStoresPlaintextKey` | 同步状态不含明文 Key；rotated Key 指纹变化 |
| `TestActivateVerifiedBailianChannelRequiresActiveScopedMode` | pending payload 拒绝；active payload 原子生效 |
| `TestActivateVerifiedBailianChannelRejectsStaleGuard` | 旧 generation、旧 fingerprint、旧价格快照均拒绝 |
| `TestActivateVerifiedBailianChannelRejectsPriceChangeBeforeActivation` | 价格变化后拒绝，abilities 不部分启用 |
| `TestActivateVerifiedBailianChannelRejectsNonPendingChannel` | 非 pending 渠道拒绝二次激活 |
| `TestBatchInsertChannelsAsDisabledNeverExposesEnabledRow` | 初始落库时 status/abilities 均禁用 |
| `TestActivateVerifiedUterAPIChannelUpdatesStatusSettingsAndAbilitiesTogether` | UterAPI 激活适配未破坏原子性 |

所有测试均使用本地占位凭据或 httptest；没有真实 API Key、真实上游请求或真实账单。

---

## 4. 未实施项

- 未改价格解析、官方价抓取、批量重定向或销售价算法。
- 未改前端地域备用表；用户最新裁定优先三处安全边界。
- 未做真实多 Key 授权验证、真实计费、真实 E2E、SSRF 真机压力测试。
- 未发布、未重启服务；当前线上二进制不包含本轮改动。

---

## 5. 状态

三处安全边界（多 Key 授权、配置版本、原子激活）已完成代码修复与测试覆盖，结论为：**代码级 PASS**。
整体状态仍为：**PARTIALLY_VERIFIED**，原因见生产验收报告中的 BLOCKED 项。
