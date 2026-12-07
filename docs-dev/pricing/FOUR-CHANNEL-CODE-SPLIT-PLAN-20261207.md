# 五类 Uter 自有渠道代码路径拆分方案（最终实施版）

> 版本：v3（最终实施口径）
> 日期：2026-12-07
> 状态：IMPLEMENTED（最终方案：固化入口 + 精确分派）— 代码、测试与逐改动门禁已完成；「完全复制内核」「严格五套前端组件」两项用户已明确不实施（见 §0、§7）。UAP 全量编排门禁结论以当次 UAP 状态与报告为准，不在本文复制
> 目标：64（Uter-API）、65（Uter Route）、66（Uter-Claude）、67（Uter-GPT）、68（Uter-Bailian）成为互不串扰的独立渠道；改任一类的身份、凭据、成本率、定价写路径，不影响其它四类，也不影响 legacy 17/60/58。
> 文件名沿用 `FOUR-CHANNEL-...` 以保持既有引用稳定；内容已覆盖五类。

---

## 0. 最终决策

1. **目标**：五类渠道必须独立，不能因共享运行时参数造成身份或数据串扰。
2. **拆分深度**：用户最终选择 **固化入口 + 精确分派**，不是完全复制内核。
   - 公开写入入口不接收运行时 `providerID`，provider 身份在编译期绑定。
   - 分派层按 `channel.Type` 精确 switch。
   - 允许无身份的通用纯函数作为底层公共层；禁止运行时把一类渠道改写成另一类身份。
3. **前端深度**：沿用共享 UI 骨架，不复制五套组件；五类身份、图标、预填、配置分派与七语言 i18n 必须独立且可验证。
4. **65 架构**：Uter Route 使用专用快照/版本/身份 CAS 链路，共享引擎对 65 fail-closed。
5. **68 架构**：Uter-Bailian 使用独立 `uterbailian` 身份，与 legacy 17 没有任何兼容别名；17 保持 upstream newapi 语义。
6. **变更纪律**：不删测试、不放宽断言；账号、数据、密钥、生产环境按仓库红线执行。

---

## 1. 最终架构

### 1.1 写路径

| 渠道 | 公开入口 | provider 身份 | 写路径 |
|---|---|---|---|
| 64 | `Sync/Refresh/ReverifyUterAPIChannelPricing` | `UterAPIProviderID = "uterapi"` | 固化入口 → 无身份公共内核 |
| 65 | `RunUterRouteUpstreamSyncForChannel*` / `RunUterRouteBootstrapSyncForChannel*` | `"uterroute"` | 专用快照 + 版本 CAS + 身份校验；不进共享引擎 |
| 66 | `Sync/Refresh/ReverifyUterClaudeChannelPricing` | `UterClaudeProviderID = "uterclaude"` | 固化入口 → 无身份公共内核 |
| 67 | `Sync/Refresh/ReverifyUterGPTChannelPricing` | `UterGPTProviderID = "utergpt"` | 固化入口 → 无身份公共内核 |
| 68 | Bailian 专用入口 | `UterBailianProviderID = "uterbailian"` | 百炼专用内核；与 17 不共用身份/凭据/成本率 |

公共内核只接受已绑定的非空 provider 身份；空身份直接失败，禁止回退到 64 或其它渠道。

### 1.2 65 专用链路

- 主程序启动 `service.UterRouteUpstreamSyncTask()`。
- `service/generic_upstream_pricing.go`：
  - `usesUterCatalogPricingEngine` 对类型 65 返回 false；
  - `syncGenericChannelPricingWithModels` 对类型 65 显式返回错误。
- `controller/upstream_pricing.go`：
  - 手动同步进入 `RunUterRouteUpstreamSyncForChannelWithGroup`；
  - 草稿/空模型进入 `RunUterRouteBootstrapSyncForChannelWithGroup`，只允许在创建边界采用授权目录一次；
  - 控制器不得调用共享 Uter 写入器。
- 分组切换通过 `UterRouteDiscountGroupOptionValue` 并入版本提交事务；价格写失败时分组保持旧值。
- 创建预览、编辑重验、通用“立即更新”均走专用链路。

### 1.3 68 独立身份

- provider 身份全链路统一为 `uterbailian`：适配器注册、写侧价格行、读侧身份匹配、账单身份、同步审计、成本率槽位、前端预填与七语言 i18n。
- 生产代码不识别 `alibaba-bailian` / `bailian` 作为 68 的兼容身份；仅在历史说明注释中出现。
- legacy 17 保持 upstream newapi 语义，不因 68 改动而改变 provider、凭据、成本率或黄金快照。

### 1.4 前端

- 使用共享 `ChannelConfiguration` 骨架，按 `isUterCustomWizardChannel(64-68)` 选择六步向导；非 64-68 渠道保持 upstream newapi 四步配置。
- 五类类型常量、图标、品牌、预填、凭据分组、成本率默认值与 i18n 文案独立。
- 66/67 未配置上游地址时 fail-closed，不回退 64。

---

## 2. 隔离判定口径

任一类的修改不得造成以下结果：

1. 另一类的 provider 身份、成本率、凭据、价格行或同步状态变化；
2. 运行时把一类渠道身份改写为另一类；
3. 65 进入共享引擎，或共享引擎写出 65 身份行；
4. 68 回落到 legacy 17 身份；
5. 66/67 空配置回退到 64。

可接受的公共部分仅限：

- 无身份纯函数与 DTO；
- 按 `channel.Type` 的精确分派层；
- 前端共享 UI 骨架；
- 传输 adaptor 层的 APIType 复用。

---

## 3. 关键文件

### 3.1 后端

- `service/upstream_provider.go`：`UterAPIProviderID` / `UterBailianProviderID` 及适配器身份。
- `service/uterapi_catalog.go`：64 固化公开入口、内部无身份核心、legacy 非导出桥。
- `service/uterclaude_pricing.go` / `service/utergpt_pricing.go`：66/67 固化入口。
- `service/uterapi_upstream_task.go`：按类型精确分派刷新入口。
- `service/uterroute_upstream_task.go`：65 专用定时/手动/bootstrap 同步与分组原子提交。
- `service/generic_upstream_pricing.go`：公共无身份内核与 65 fail-closed。
- `controller/upstream_pricing.go`：65 手动同步专用分派，禁用共享写入器。
- `service/bailian_provider.go`、`service/upstream_capability.go`、`service/bailian_upstream_task.go`：68 独立身份与审计。
- `model/channel_model_pricing.go`：读侧身份匹配只认 `uterbailian`。

### 3.2 前端

- `web/src/features/channels/constants.ts`、`channel-type-config.ts`：五类类型与品牌配置。
- `web/src/features/channels/lib/channel-provider-prefill.ts`、`credential-slots.ts`、`channel-submit-guard.ts`：身份/凭据/提交边界。
- `web/src/assets/custom/icon-uter-{bailian,claude,gpt}.tsx`：品牌图标。
- `web/src/i18n/locales/*.json`：七语言文案。

---

## 4. 守卫测试

- `service/price_update_run_paths_test.go`：锁 65 专用任务、预览、控制器写路径与共享引擎禁入。
- `service/uter_catalog_identity_binding_test.go`：锁 64/66/67 公开签名无运行时 provider 参数，身份两两独立。
- `service/channel_isolation_test.go` / `service/uterroute_engine_dispatch_test.go`：锁分派结果。
- `service/upstream_uterroute_test.go`：锁 scheduled/bootstrap 模型边界。
- `controller/channel_uterroute_flow_test.go`、`controller/uterroute_audit_regression_test.go`：锁专用快照、版本 CAS、分组原子性。
- `model/channel_model_pricing_test.go`、`service/bailian_provider_test.go` 等：锁 68 新身份，禁止旧身份回流。
- 前端：`channel-identity-isolation.test.ts`、`channel-configuration-variant.test.tsx`、`uter-channel-naming.test.ts` 与五类向导/图标测试。

---

## 5. 门禁

逐改动门禁已执行并通过：

- `gofmt`、`go vet`、`go build ./...`
- `go test ./service/ ./model/ ./controller/ ./relay/helper/ -count=1`
- `bun run typecheck`
- `bun run lint`
- `bun run i18n:check`
- `npx vitest run src/features/channels src/features/pricing`

UAP 全量编排门禁按用户指令执行，结果不在本文复制，以当次 UAP 状态、证据与报告为准。

---

## 6. 历史方案与状态说明

v1/v2 曾以「完全复制内核、五套互不包含实现、严格五套前端组件」为目标，并留下相应共享点清单（S1–S11、B1–B8）与阶段计划。**该目标已被用户最终方案取代，明确不实施**；相关清单与阶段计划仅作决策历史留档，**不构成待办、不满足即不算未完成、不是验收条件**。最终验收条件只以本文 §0 和 §2 为准。

2026-12-07 晚间实施事实：

- 65 专用任务恢复，共享引擎 fail-closed，控制器与预览全部改专用链路。
- 68 provider 身份切为 `uterbailian`，显式与 17 分家。
- 64/66/67 公开入口固化 provider 身份，定时任务按类型精确分派。
- 前端按「固化入口 + 精确分派」收口，未复制五套组件。

---

## 7. 明确不实施项（最终口径）

以下两项经用户 2026-12-07 最终确认**不予实施**，属于主动排除的方案选项，**不是遗漏、不是待办、不满足不构成缺陷、不得据此判定本方案未完成**：

1. **完全复制内核**：不把 `generic_upstream_pricing.go` 复制成五份独立内核；实际保留无身份公共层，改以「编译期固化入口 + 按 `channel.Type` 精确分派 + 身份守卫」保证五类隔离。
2. **严格五套前端组件**：不把 64-68 的 UI 组件复制成五套；实际保留共享 UI 骨架，以类型常量、品牌图标、预填、配置分派与七语言 i18n 的独立化及守卫测试保证隔离。

验收只核对本文 §0 与 §2 的隔离判定口径；任何以“未复制内核/未拆五套组件”为由的缺陷判定，均与用户最终方案冲突，不予采纳。
