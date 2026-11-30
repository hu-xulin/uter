# Uter Route 全量调用链图（最终审计）

> 审计基线 HEAD：`3d24a1bff002c97a4c3bbd7e1fd9411aacadd294`（本地/远端 main 一致）
> 交付时 HEAD：`684e0affa84290517526a4627c54e98a36323fc1`（并发会话推进，见验收报告）
> 执行方式：`grep -rn` 调用点追踪 + 函数体逐段阅读，非静态臆测。

## 1. 上游目录 / 价格获取入口

| 入口 | 调用 | SSRF 边界 | 接入版本状态机 |
|---|---|---|---|
| 手动同步 `controller.SyncUterRouteUpstream` | `service.FetchUterRouteUpstream` | `ValidateUterRouteFetchEndpoint`（显式） | ✅ 本轮修复后 `CommitUterRoutePricingVersion` |
| 定时同步 `service.runUterRouteUpstreamSync` | `FetchUterRouteUpstream(ctx,"")` | 仅 `validateUpstreamEndpoint`（通用）+ 拨号器/传输层守卫 | ✅ 本轮修复后 `CommitUterRoutePricingVersion` |
| 编辑后重验 `controller.syncUterRoutePricingAfterEdit` | `RunUterRouteUpstreamSyncForChannel` → 定时同步 | 继承定时同步 | ✅ 间接接入 |
| 上游模型发现 `controller.fetchChannelUpstreamModelIDs` | `FetchUterRouteUpstream` | 通用端点校验 | n/a（只读目录） |
| 监控刷新 `service.upstream_monitor_transport` | `FetchUterRouteUpstream` | 通用端点校验 | n/a（只读） |
| 通用定价后端 `service.generic_upstream_pricing` | `FetchUterRouteUpstream` | 通用端点校验 | n/a（不同 Provider） |

## 2. 价格写入 / 提交路径

```
UpstreamSnapshot
   │
   ├─ UterRouteChannelPricingRecordsWithMapping(snapshot, channelID, models, group, mapping)
   │     └─ 本轮修复：model_mapping JSON 损坏 → 返回 error（fail-closed，原为静默 direct match）
   │
   ├─ 手动同步路径
   │     └─ UpsertUterRouteChannelPricingAndRepriceWithCommit
   │           └─ CommitUterRouteDiscountGroupAndPricing（可选，折扣组+价格单事务）
   │     └─ 【本轮新增】CommitUterRoutePricingVersion
   │
   ├─ 定时同步路径
   │     └─ model.UpsertChannelOfficialPricing
   │     └─ repriceChangedChannel（仅已配置规则，不覆盖人工价）
   │     └─ 【本轮新增】CommitUterRoutePricingVersion
   │
   └─ 统一版本提交（本轮新增 service/uterroute_pricing_version_commit.go）
         ├─ buildVersionChecks：8 项证据型门禁（官方价/折扣/渠道价/售价/人工保护/自动验证/身份/表达式）
         ├─ ActivatePricingVersion：单事务写价格行 + ACTIVE 状态；失败 → FAILED 且保留旧版本
         └─ 写 PricingVersionCatalogBinding（ChannelID/Provider/Endpoint/CatalogVersion/PricingVersion）
```

## 3. 发布门禁

```
PublishChannelDraft
   ├─ status != 0 → already_published 幂等分支（T95/T96 边界）
   ├─ type 65 + 空模型 → CHANNEL_DRAFT_NO_MODELS_SELECTED（已实现）
   ├─ EnsureRedirectAliasPricing（别名价格具象化）
   ├─ applyUterRouteCatalogPublishGate
   │     ├─ VerifyUterRouteCatalogMembership：目录成员、下架、快照新鲜度
   │     └─ 【本轮新增】VerifyPricingVersionCatalogBinding：逐行价格版本 vs 当前目录版本
   └─ draftPublishBlockers：价格身份唯一、CONFIGURED、可执行表达式、PricingVersion 非空
```

## 4. 运行时计费

```
relay 请求 → 渠道模型别名 → model_mapping walk（followUterRouteModelMapping）
   → 上游真实模型 ID → channel_model_pricing（渠道作用域）→ 预扣/结算
```
本轮未改运行时代码；计费身份隔离由 `channel_model_pricing` 唯一索引与 `pricing_version` 字段承担。

## 5. 编辑 / 草稿

```
UpdateChannel → classifyUterRouteEdit
   ├─ IdentityChanged（BaseURL）→ applyUterRouteEditPriceGuard（停计费 + NEEDS_REVIEW）
   ├─ CredentialOnly（Key）→ 重验授权
   └─ syncUterRoutePricingAfterEdit → 定时同步 → 统一版本提交 → 校验通过后恢复
CreateChannelDraft → findReusableDraft（幂等复用）→ InsertDraftChannel（事务）
```

## 6. 结论

创建、手动同步、定时同步、编辑后重验**已通过本轮改动收敛到统一提交服务** `CommitUterRoutePricingVersion`。
发布门禁已逐行绑定目录版本。运行时计费链路未改动，依赖既有渠道作用域价格表。
