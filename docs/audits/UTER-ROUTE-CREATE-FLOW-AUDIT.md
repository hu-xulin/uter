# Uter Route 创建 / 编辑 / 发现 / 发布链路审计

> 本轮实际审计。基线 HEAD `f4ed98211052dcba6eea7746f29aa01e999ac07a`，报告写成时 HEAD `e8df9e1add18fc38d702a8b3e1ea909051eba6da`。

## 1. 调用链（按真实调用关系，非按文件猜测）

```text
创建态
  channel-mutate-drawer.tsx
    → POST /api/channel/draft → controller.CreateChannelDraft
        → applyChannelProviderCredentialsDetailed（系统设置 Key/URL 填充）
        → normalizeDraftCredentialMode（Key 形态与 IsMultiKey 对齐）
        → model.InsertDraftChannel（单事务：插入 + status=0 + abilities disabled）
    → POST /api/upstream/uterroute/sync → controller.SyncUterRouteUpstream
        → 渠道身份/URL 校验 → 进程锁 + 跨实例锁 + 渠道锁
        → service.FetchUterRouteUpstream（/api/pricing 目录）
        → service.UpsertUterRouteChannelPricingAndRepriceWithCommit
        → service.CommitUterRouteSnapshotAndHistory
    → GET 上游模型 → controller.fetchChannelUpstreamModelIDs
        → type 65 专用分支：service.FetchUterRouteUpstream（定价目录为权威，不走裸 /v1/models）
    → POST /api/channel/draft/:id/publish → controller.PublishChannelDraft
        → EnsureRedirectAliasPricing → draftPublishBlockers → ActivateChannelWithAbilities

编辑态
  PUT /api/channel → controller.UpdateChannel（model_mapping 变化时物化别名价格）
  POST /api/upstream/uterroute/sync（切换 discount_group 时走同一提交路径）

删除
  DELETE /api/channel → model.BatchDeleteChannels → deleteChannelCascadeRows（13 表 + 折扣组 option 键）
```

## 2. 本轮缺陷与修复

### FLOW-01（P0，已修复）：渠道身份可被请求参数绕过

见 `UTER-ROUTE-CREATE-SECURITY-AUDIT.md` SEC-01。此项同时是创建/编辑链路缺陷：价格可被写入非 65 渠道，编辑态切换折扣组会污染其他 provider。

### FLOW-02（P1，已修复）：草稿创建非事务化

`controller/channel_draft.go::CreateChannelDraft` 原三步写入跨事务，失败留下半成品草稿。改为 `model.InsertDraftChannel()` 单事务（`model/channel.go:472`）。回归测试 `TestAuditCreateChannelDraftRollsBackOnAbilityFailure` 修复前残留 1 行、修复后 0 行。

### FLOW-03（P1，已修复）：非法凭据模式静默降级

`normalizeDraftCredentialMode` 严格拒绝未知 mode，并增加 Key 数量/长度上限与去重。回归测试 `TestAuditCreateChannelDraftRejectsUnknownCredentialMode` 修复前创建残留渠道行、修复后明确拒绝。

### FLOW-04（P1，已修复）：空模型列表可发布 Uter Route 草稿

**位置**：`controller/channel_draft.go::PublishChannelDraft`（`:266–280`）。修复前 `draftPublishBlockers()` 在 `len(wanted)==0` 时返回 nil，Uter Route 草稿无模型也可转 ACTIVE，形成无计费身份的空壳渠道。

**修复**：仅对 `channel.Type == constant.ChannelTypeUterRoute` 增加空选拒绝，返回稳定错误码 `CHANNEL_DRAFT_NO_MODELS_SELECTED`；其他渠道沿用原有空列表语义，避免把 Uter Route 专属规则套到别的 provider。

**回归测试**：`TestAuditPublishChannelDraftRejectsUterRouteWithNoModels`（修复前 publish 成功，修复后拒绝）。

**边界说明**：`draftPublishBlockers()` 纯函数自身仍允许空列表，既有测试 `TestDraftPublishBlockersAllowChannelWithNoSelectedModels` 保持通过；Uter Route 规则放在入口层，防止跨渠道污染。

## 3. 已确认正确的既有设计（本轮未改动）

- 草稿默认 `status=0` 且 `PricingMode=ScopedPending`，能力初始 disabled，发布时由 `ActivateChannelWithAbilities` 单事务重建 abilities。
- 发布门禁逐模型校验：价格行唯一性、`PricingStatus=configured`、内部售价可执行、存在 `PricingVersion`；未选中模型的 review 行不阻塞发布。
- `EnsureRedirectAliasPricing` 在发布前为 model_mapping 别名物化渠道价格，避免别名计费无价。
- Uter Route 模型发现走定价目录（`channel_upstream_update.go:602–613`），不混入裸 `/v1/models` 的隐藏条目；上游失败不回退到通用全 vendor 目录。
- 手动同步会 `PruneHiddenUterRouteModels`，上游隐藏模型保留为 review 行且不覆盖人工选择。
- 编辑 `model_mapping` 后新别名会自动物化价格行（`TestUterRouteEditFlow_MappingChangeMaterializesAliasPricing` 通过）。
- 删除渠道的级联清理覆盖价格、历史、审计关联引用与折扣组配置键，且在同一事务内。

## 4. 仍存在的链路缺口（未修复，如实记录）

| 项 | 级别 | 现状 | 影响 |
| --- | --- | --- | --- |
| 发布时不校验所选模型是否仍存在于当前有效上游目录 | P1 | `PublishChannelDraft` 只校验价格行，不比对 `LoadUterRouteUpstreamSnapshot().Models`；`model_mapping` 别名亦未做反向验证 | 上游下架模型后，草稿仍可能发布并保留陈旧售价；需产品确认别名/历史快照的放行规则后再实现，避免误伤合法别名 |
| 草稿过期清理与幂等创建 | P2 | 重复创建请求生成多个草稿；无过期回收任务 | 管理列表堆积空壳草稿；当前可在列表中手动删除，风险有限 |
| 编辑 URL / Key 后的价格重验 | P1 | 编辑 Key 有掩码回写保护；编辑 BaseURL 后未强制重新拉取上游目录 | 上游地址变更后旧价格可能继续使用；需与 URL 变更权限策略一起设计 |

上述三项本轮**未修复**，以免在没有真实环境与产品规则依据的情况下引入猜测式改动。

## 5. 验证证据

- 新增回归测试 9 项（安全报告 §4 列出命令）；修复前 8 FAIL / 1 PASS，修复后全 PASS。
- `go test ./controller/ -run 'UterRoute|Draft|Channel' -count=1 -timeout 300s`：EXIT=0。
- `go test ./... -count=1 -timeout 900s`：EXIT=0。
- Go race（UterRoute/Draft 范围）：EXIT=0，0 DATA RACE。
- 真实上游逐模型创建验证：`BLOCKED`（未提供只读授权凭据）。
