# Phase 9：H2 百炼旁路裁决与 model_fallback 证据口径（2026-12-04）

> 基准文档：《Uter 定价治理统一技术方案（优化定稿建议版）v2.0》。
> 本文只补充审计 R2-N2 / H2 旁路的可追溯口径，不替代 Phase 0–8 报告。

## 1. 结论

| 项目 | 状态 | 说明 |
|---|---|---|
| 百炼自动派生销售价写入守卫基线 | `WIRED` | 两处直写点在写入前调用共享 `PriceWriteGuard` 的裁决包装；`REJECT` 直接跳过，不再只靠下游函数兜底。 |
| 百炼自动派生价整体改经 `batch_pricing_config` 规则引擎 | `DEFINED_ONLY` | v2.0 的 H2 真源要求已记录；本轮不摧毁现网无面板规则的渠道价格，避免破坏既有计费数据。 |
| `model_fallback` 请求日志证据 | `WIRED` | `model_fallback` 管理字段此前已写入请求日志，包含 from/to、渠道、价格源、探测源。 |
| `model_fallback` 冻结计费凭证证据 | `WIRED` | `BillingPriceSnapshot.ModelFallback` 随凭证冻结，计费身份固定为替换模型，同时保留请求原模型。 |
| 监测结果中的模型替换证据 | `WIRED` | `BillingReconciliation.model_fallback` 从同一冻结凭证复制，未经真实调用复核，状态为 `IMPLEMENTED_NOT_VERIFIED`。 |

整体结论仍为 `PARTIALLY_VERIFIED`；真实调用与账单交叉验证仍按用户先前要求延后到功能完成后执行。

## 2. H2 百炼旁路

生产写入点：

- `service/bailian_provider.go#SeedBailianInternalPricing`
- `service/bailian_provider.go#RejudgeBailianCrossCheck`（跨来源复核后恢复可售）

本轮改动：

1. `model/pricing_kind_contract.go` 新增 `PriceWriteGuardVerdict`，把 `GuardPriceWriteBySource` 的裁决转换为可落盘的 `ALLOW/REJECT + reason`，唯一真源不变。
2. 两个百炼直写点在 `SetChannelInternalPricingFor` 之前调用 `recordBailianSalePriceGuardVerdict`。
3. 官方标价类来源（`official-list` 等）直接写销售价得到 `REJECT` 并跳过；`bailian-catalog` 自动派生来源得到 `ALLOW`，保持现有自动同步行为。
4. 静态测试锁定一处定义 + 两处生产调用，防止只改一个点造成"守卫已全面生效"的错觉。

边界：百炼自动派生价仍由 `bailianInternalPricing` 生成，尚未整体改经 `channels.settings.batch_pricing_config`。该迁移会改变当前没有面板规则的渠道是否需要销售价，属于对现网计费数据的实质改动；本轮按"不改已有功能和数据"的约束保留，状态明确标为 `DEFINED_ONLY`，不宣称 H2 全量完成。

## 3. model_fallback 证据口径

### 3.1 请求链

- 仅 `Claude-Basic` / `Claude-Pro` 渠道名白名单启用；
- 仅"模型不可用"类错误触发，认证/限流/瞬态错误不触发；
- 同渠道复用，不重新选渠道；
- `OriginModelName` 与 `BillingModelName` 一起迁移到替换模型，避免路由模型与计费模型不一致；
- 重定价失败 fail-closed，不发送未计费请求。

### 3.2 冻结凭证

`service/billing_snapshot.go` 在 `info.ModelFallbackApplied=true` 时写入：

```json
{
  "requested_model": "...",
  "replacement_model": "...",
  "billing_model": "...",
  "channel_id": 0,
  "price_source": "...",
  "probe_source": "..."
}
```

字段落库为 `BillingPriceSnapshot.ModelFallback`（JSON 文本，随 AutoMigrate 添加）。凭证的 `ModelName` 仍是替换后的计费模型，因此 `PriceContract`、`PriceSource`、`UsageBreakdown`、`GroupRatio` 与 from/to 证据属于同一请求。

### 3.3 监测结果

`reconcileBilling` 从冻结凭证复制 `ModelFallback` 到 `BillingReconciliation.model_fallback`；监测不读取请求日志来推断替换，也不把替换前后的模型混算到同一价格契约中。前端监测报告在计费卡片显示 `请求模型 → 替换模型 (价格源)`。

## 4. 测试与门禁

- `go test ./model ./service -run 'PriceWriteGuardVerdict|BailianSalePriceWritesCarryGuardVerdict|BillingPriceSnapshotFreezesModelFallbackEvidence|SeedBailianInternalPricing' -count=1`：通过。
- `npx vitest run src/features/upstream-monitor/__tests__/report-detail-layout.test.ts`：9 用例通过。
- `go test ./model ./service ./controller ./router ./middleware -count=1`：5 个包全部通过，退出码 0（model 14.116s / service 35.722s / controller 110.915s / router 10.317s / middleware 5.760s）。
- `cd web && npx vitest run`：485 个测试文件全部通过，退出码 0（414.80s，前端唯一测试真源）。
- `git diff --check`：无空白错误；本轮改动与新增 Go 文件的 `gofmt -l`：无输出。

全量门禁过程中修正的三处夹具/规范偏差：

1. `controller/channel_uterroute_flow_test.go#setupUterRouteFlowTestDB` 补 `&model.PricingRelease{}`，消除原子发布表的 `no such table: pricing_release`。
2. `controller/channel_model_pricing_view_test.go` 的百炼帮助中心快照补 §5.3 模型身份：阿里自有模型清除过期「无官方价」标注，第三方模型仍保留 `OFFICIAL_PRICE_UNAVAILABLE`，防止把渠道报价冒充官方价。
3. `web/src/features/keys/lib/__tests__/auto-group-form.test.ts` 补合法渠道夹具以适配已生效的「渠道必填」规则；`api-key-group-combobox.tsx` 警示图标从 `size-3` 改为规范允许的 16px 档 `size-4`。

未执行：真实账户余额/账单交叉验证、运行二进制复核。全量源码门禁通过只说明源码与测试一致，不替代真实调用证据；3000 端口运行二进制仍早于本轮修复，按项目红线未就地重启/替换。
