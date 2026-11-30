# Uter Route 价格版本一致性报告（最终审计）

> 基线 HEAD：`3d24a1bff002c97a4c3bbd7e1fd9411aacadd294`
> 结论：**PARTIALLY_VERIFIED** — 代码层统一版本提交已实现并有红绿证据；真实上游版本逐行对账 BLOCKED。

## 1. 一致性目标

要求四类价格与目录快照属于同一有效版本，且可区分来源：

| 数据 | 存储位置 | 版本绑定 | 本轮状态 |
|---|---|---|---|
| Official Price | `channel_model_pricing.official_pricing` / `normalized_pricing` | `PricingVersion` + `CatalogBinding` | ✅ 代码层绑定 |
| Upstream Discount / Channel Price | `normalized_pricing.tiers[].channel_price` | 同上 | ✅ |
| Uter Sale Price | `internal_pricing` | 同上；人工价格受 `PricingOwner` 保护 | ✅ |
| Reference Price | `official_price` ratio-only 行 | `needs_review`，不自动计费 | ✅ 既有机制 |
| Billing Expression | `internal_pricing` / `billing_expr` | 编译门禁 `billing_expr` | ✅ |

## 2. 本轮修复

### 2.1 统一提交入口（P0）

- 新增 `service/uterroute_pricing_version_commit.go`
- `CommitUterRoutePricingVersion`：构建 `PricingVersionCandidate` → 8 项证据门禁 → `ActivatePricingVersion` 单事务激活 → 写 `PricingVersionCatalogBinding`
- 手动同步（`controller/upstream_pricing.go`）与定时同步（`service/uterroute_upstream_task.go`）均改为调用该入口
- 编辑后重验通过 `RunUterRouteUpstreamSyncForChannel` 间接接入

### 2.2 目录版本绑定（P0）

- `PricingVersionCatalogBinding` 保存 `ChannelID + Provider + EndpointIdentity + CatalogVersion + PricingVersion`
- 发布门禁 `applyUterRouteCatalogPublishGate` 新增 `VerifyPricingVersionCatalogBinding` 逐行校验
- 版本不匹配的价格行进入 `NEEDS_REVIEW`，不得发布

### 2.3 红绿证据

| 用例 | 修复前 | 修复后 |
|---|---|---|
| `TestFinalAuditManualSyncActivatesPricingVersion` | FAIL（版本状态为 nil） | PASS |
| `TestFinalAuditPublishRejectsStaleCatalogVersion` | 既有目录门禁已覆盖，PASS | PASS |
| `service` 版本机 3 项既有测试 | — | PASS |

命令：`go test ./controller/ -run '^TestFinalAudit' -count=1` EXIT=0；`go test ./service/ -run '^TestFinalAudit' -count=1` EXIT=0。

## 3. 未解决 / BLOCKED

- 真实上游 `pricing_version` 与官方价格逐维一致性：**BLOCKED**（无授权只读凭据）。
- 真实账单 × 采购成本对账：**BLOCKED**（见 `UTER-ROUTE-FINAL-BILLING-RECONCILIATION.md`）。
- `CatalogVersion` 采用上游 `pricing_version` 字符串；上游若版本字符串不变而内容变化，绑定无法区分。建议后续引入内容指纹。
