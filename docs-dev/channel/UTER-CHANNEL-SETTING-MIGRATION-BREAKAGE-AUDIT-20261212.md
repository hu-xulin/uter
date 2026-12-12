# Uter 品牌渠道 / 品牌模型迁移后的功能失败清单

> 排查范围：**仅限 Uter 品牌渠道（`channel_settings`，id ≥ 2000）与品牌模型（`model_settings`）从「管理」迁移到「渠道设置 / 模型设置」** 这一改动。
> 「管理-渠道（`channels`）」「管理-模型」是对齐上游 new-api 的原生实现，不在本次排查范围内，仅作为对照组。
>
> 排查方式：路由表比对 + 调用图闭包 + 前端 API 调用点求交，全部结论可回溯到 `文件:行号`。
> 生成时间：2026-12-12

---

## 0. 一句话结论

迁移把「页面」搬到了 `/system-settings/channel-settings` 与 `/system-settings/model-settings`，但**双表隔离只做到了"列表 / 增删改 / 定价"这一层**。凡是继承自 `/api/channel` 的**运维动作类端点**，仍按 id 去查 `channels` 表，遇到 id ≥ 2000 的品牌渠道必然 `record not found`；另有一批批量操作端点**静默作用在 `channels` 表上**，对品牌渠道完全不生效却不报错。

实测数据：`/api/channel` 共 **103** 个端点，设置页自有 **48** 个，**继承 55** 个；前端实际会打到继承实现的端点 **38** 个，其中 **14 个不安全**。

---

## 1. 根因总览

| # | 根因 | 载体 | 后果 |
|---|---|---|---|
| R1 | 继承的 relay handler 用 `model.GetChannelById`（只查 `channels`）读渠道行 | `router/channel_setting-router.go:31-38` 的继承循环 | 品牌渠道 → `record not found` → 500 |
| R2 | 批量/标签类端点直接操作 `channels` 表，无 id 空间过滤 | `controller/channel.go`、`model/channel.go` | 品牌渠道静默跳过，返回 `success:true` |
| R3 | 部分端点在 `channelPermissionRoutes` 数组**之外**单独注册，继承循环取不到 | `router/channel-router.go:44-51` | 前端调用 → 404 |
| R4 | 前端新页面是"复制改造"，未同步旧页的全部分节与对话框 | `web/src/features/model-settings/` | 功能入口消失 |
| R5 | 新页面权限守卫收紧为 `SUPER_ADMIN`，旧页为 `ADMIN` | `routes/_authenticated/system-settings/route.tsx:29` | 普通管理员被 403 |
| R6 | 菜单新旧并存，同一功能两组入口 | `system-settings.config.ts:93,106` | 用户不知道点哪个 |

> 注：`model.GetChannelByIDForPricing`（`model/channel_setting.go:259`）是**正确**的分流入口——`IsChannelSettingID` 为真走 `GetChannelSettingAsChannel`，否则回落 `GetChannelById`。凡是经过它的路径（如 `service/bailian_catalog.go:462`）都已适配，**不在故障清单内**。

---

## 2. A 类｜硬失败（后端读错表，必然报错）

### A1. Codex 用量与重置（3 个端点）

| 项 | 内容 |
|---|---|
| 端点 | `GET /api/channel-setting/:id/codex/usage`<br>`GET /api/channel-setting/:id/codex/usage/reset-credits`<br>`POST /api/channel-setting/:id/codex/usage/reset` |
| 现象 | 设置页点开 Codex 渠道的「用量 / 额度重置」，面板空白并弹 `record not found` |
| 根因 | `controller/codex_usage.go:67` → `model.GetChannelById(channelId, true)`，三条端点共用 `fetchCodexChannelWhamData` |
| 影响 | 全部 Codex 类型品牌渠道的用量查询、重置额度、重置次数 |
| 修复 | `fetchCodexChannelWhamData` 内把 `model.GetChannelById` 换成 `model.GetChannelByIDForPricing`（该函数只读取 `key` / `base_url` / `other`，投影后的 `Channel` 结构完全够用） |

### A2. Codex 凭证刷新（1 个端点）

| 项 | 内容 |
|---|---|
| 端点 | `POST /api/channel-setting/:id/codex/refresh` |
| 现象 | 「刷新凭证」按钮报错，OAuth 过期后无法在设置页续期 |
| 根因 | `service/codex_credential_refresh.go:44` → `model.GetChannelById(channelID, true)` |
| 影响 | Codex 品牌渠道的 OAuth 续期链路整体不可用 |
| 修复 | 同上改 `GetChannelByIDForPricing`；注意该函数内部有 `Update` 写回，写回目标需按 id 空间分流（见 §6 通用改法） |

### A3. 插件登录（3 个端点）

| 项 | 内容 |
|---|---|
| 端点 | `POST /api/channel-setting/:id/plugin_login`<br>`POST /api/channel-setting/:id/plugin_login/continue`<br>`POST /api/channel-setting/plugin_login/callback` |
| 现象 | 「插件登录 / 扫码授权」启动即失败；已启动的流程无法继续，回调也读不到 flow |
| 根因 | `service/provider_plugin_login.go:141`（`StartPluginLogin`）、`:350`（`loadPluginLoginFlow`）均用 `model.GetChannelById` |
| 影响 | 所有依赖插件登录获取凭证的品牌渠道（Claude / GPT 系） |
| 修复 | 两处改 `GetChannelByIDForPricing`；`loadPluginLoginFlow` 还需确认 flow 落库时的 `channel_id` 不被二次校验拒掉 |

### A4. 推理引擎状态（2 个端点）

| 项 | 内容 |
|---|---|
| 端点 | `GET /api/channel-setting/:id/vllm/status`<br>`GET /api/channel-setting/:id/sglang/status` |
| 现象 | vLLM / SGLang 渠道卡片的状态徽标一直红点，详情打不开 |
| 根因 | `controller/channel_inference.go:64` `getInferenceChannelStatus` → `model.GetChannelById(id, true)`，两个 handler 共用 |
| 影响 | vLLM / SGLang 类型品牌渠道的健康检查与模型列表 |
| 修复 | 改 `GetChannelByIDForPricing`；`fetchInferenceStatus` 里的 `SaveChannelInfo` 写回需同样分流 |

### A5. 单渠道定价审计（1 个端点）

| 项 | 内容 |
|---|---|
| 端点 | `GET /api/channel-setting/:id/pricing_audit` |
| 现象 | 「定价审计」抽屉报错 |
| 根因 | `service/channel_pricing_audit.go:140` `AuditChannelPricing` → `model.GetChannelById` |
| 影响 | 品牌渠道的单渠道审计；注意**全量**审计 `GET /pricing_audit` 是另一条路径（见 B5） |
| 修复 | 改 `GetChannelByIDForPricing` |

### A6. 批量定价后的自动激活（1 个端点）

| 项 | 内容 |
|---|---|
| 端点 | `POST /api/channel-setting/:id/model_pricing/batch` |
| 现象 | 批量改价成功，但"待激活的 UterAPI 渠道"永远不会被激活，需手动再点一次 |
| 根因 | `controller/channel_model_pricing.go:959` `maybeActivatePendingUterAPIAfterBatchPricing` → `model.GetChannelById` |
| 影响 | 品牌渠道批量定价 → 自动上架链路断在最后一步 |
| 修复 | 改 `GetChannelByIDForPricing`，并确认激活时写的是 `channel_settings.status` 而非 `channels.status` |

---

## 3. B 类｜静默无效（不报错，但什么都没做）

这类最危险：前端拿到 `success: true`，用户以为改成功了。

| # | 端点 | 现象 | 根因 |
|---|---|---|---|
| B1 | `POST /tag/disabled`、`/tag/enabled`、`PUT /tag` | 按标签批量启停品牌渠道，提示成功，状态不变 | `model.DisableChannelByTag` / `EnableChannelByTag` / `EditTagChannels` 只 `UPDATE channels`，`channel_settings` 虽同样有 `Tag` 字段（`model/channel_setting.go:63`）却不参与 |
| B2 | `POST /batch/tag` | 给品牌渠道打标签，重进页面标签没了 | `controller/channel.go` `BatchSetChannelTag` → `model.Update`（relay 表） |
| B3 | `POST /fix` | 「修复渠道能力」跑完，品牌渠道仍不可调度 | `FixChannelsAbilities` → `FixAbility`，只重建 `abilities` 中来自 `channels` 的行 |
| B4 | `GET /priority/order`、`POST /priority/reorder` | 拖拽排序时列表里根本没有品牌渠道；拖了也不生效 | `controller/channel_priority.go` → `model.GetChannelPriorityOrder` / `ReorderChannelPriority`，只读 `channels` |
| B5 | `GET /pricing_audit`（全量） | 全量审计结果里永远缺品牌渠道 | `AuditAllChannelPricing` 遍历 `GetAllChannels`（relay） |
| B6 | `POST /upstream_updates/detect_all`、`/apply_all` | 全量检测/应用上游模型更新，品牌渠道被跳过 | `Detect/ApplyAllChannelUpstreamModelUpdates` 只遍历 relay 渠道 |

**修复方向（B 类统一）**：给这组 model 函数加 id 空间分流，或显式声明「仅作用于 relay 渠道」并在前端对品牌渠道隐藏对应按钮。**推荐后者**——标签 / 优先级 / 能力重建在双表架构下语义本就不同，硬套会让两套数据互相污染。至少要在 UI 上把这些操作对品牌渠道禁用，不能继续"假成功"。

---

## 4. C 类｜路由缺失（404）

| 项 | 内容 |
|---|---|
| 端点 | `POST /api/channel-setting/:id/key` |
| 现象 | 设置页「查看 / 复制密钥」直接 404 |
| 根因 | `router/channel-router.go:44-51` 把 `/:id/key` **单独注册在 `channelPermissionRoutes` 数组之外**（带 `RootAuth` + `SecureVerificationRequired`）。`registerChannelSettingRoutes` 的继承循环只遍历数组，取不到这条 |
| 前端调用点 | `web/src/features/channel-settings/api.ts:738` |
| 修复 | 在 `registerChannelSettingRoutes` 里显式补一条 `POST /:id/key`，handler 用 `GetChannelSettingKey`（需新增，读 `channel_settings` 并保留 `RootAuth` + 安全验证），**不要**直接复用 `GetChannelKey` |

> 附带核对：`GET /:id/plugin_credentials` 在设置页有自有实现（`controller.GetChannelSettingPluginCredentials`），不继承，**安全**。

---

## 5. D 类｜前端功能缺失

### D1. 模型设置丢掉 `deployments` 分节

| 项 | 内容 |
|---|---|
| 现象 | `/system-settings/model-settings` 只有 metadata / vendors / **channels** 三个 tab；部署管理（Deployments）整块消失 |
| 根因 | `web/src/features/model-settings/section-registry.tsx:23-38` 的 sections 为 `metadata / vendors / channels`；对照 `web/src/features/models/section-registry.tsx:23-38` 是 `metadata / vendors / deployments`——**channels 顶掉了 deployments** |
| 连带 | `components/deployments-table.tsx`、`deployments-columns.tsx`、`dialogs/create-deployment-drawer.tsx`、`extend-deployment-dialog.tsx`、`rename-deployment-dialog.tsx`、`hooks/use-model-deployment-settings.ts` 全部变成**不可达死代码** |
| 修复 | 分节改为 `metadata / vendors / deployments / channels`，并在 `index.tsx` 的 `activeSection === 'deployments'` 分支渲染 `DeploymentsTable` |

### D2. 模型广场下单对话框缺失

| 项 | 内容 |
|---|---|
| 现象 | 模型广场的"订购 / 下单"入口在设置页点不开 |
| 根因 | `features/model-settings/components/models-dialogs.tsx` 的 import 列表（第 19-27 行）**没有** `ModelSquareOrderDialog`；对照 `features/models/components/models-dialogs.tsx:21` 有 `./dialogs/model-square-order-dialog`，而该文件在 `model-settings/dialogs/` 下**不存在** |
| 修复 | 把 `models/dialogs/model-square-order-dialog.tsx` 复制到 `model-settings/dialogs/`，补 import 与渲染 |

### D3. 另外两个对话框缺失

| 缺失文件 | 用途 | 影响 |
|---|---|---|
| `dialogs/upstream-conflict-dialog.tsx` | 上游模型冲突解决 | 同步上游模型时冲突无法处理 |
| `dialogs/vendors-management-dialog.tsx` | 厂商批量管理 | 厂商管理只能逐个改 |
| `lib/vendor-actions.ts` | 厂商操作封装 | 相关操作需内联重写 |

### D4. 旧链接未重定向到新设置页

| 项 | 内容 |
|---|---|
| 现象 | 老书签 / 外部文档里的 `/console/channel`、`/console/models` 仍跳到旧页 |
| 根因 | `web/src/lib/legacy-route.ts:23-26`：`/console/models → /models`、`/console/channel → /channels`，未指向 `/system-settings/model-settings` / `channel-settings` |
| 修复 | 若确认旧页下线，改为指向新设置页；若旧页保留（对齐 new-api），则在文档中明确"品牌渠道请走设置页" |

### D5. `channel-settings` 路由无分节

| 项 | 内容 |
|---|---|
| 现象 | 渠道设置是单页，`/system-settings/channel-settings/xxx` 会 404 |
| 根因 | `routes/_authenticated/system-settings/channel-settings/` 下只有 `index.tsx`，**没有** `$section.tsx`；而 `model-settings/` 两者都有 |
| 修复 | 若渠道设置保持单页，属预期；否则补 `$section.tsx` + `section-registry` |

---

## 6. E 类｜权限收紧（普通管理员被挡）

| 项 | 内容 |
|---|---|
| 现象 | 角色为 ADMIN（10）的管理员，原先能进「管理-渠道 / 管理-模型」，迁移后进不了「渠道设置 / 模型设置」 |
| 根因 | 新页守卫 `routes/_authenticated/system-settings/route.tsx:29`：`role !== ROLE.SUPER_ADMIN → /403`（SUPER_ADMIN=100）<br>旧页守卫 `routes/_authenticated/channels/index.tsx:40`、`routes/_authenticated/models/index.tsx:29`：`role < ROLE.ADMIN → /403`（ADMIN=10） |
| 影响 | 所有非超管的运维账号，品牌渠道 / 品牌模型完全不可见 |
| 修复 | 二选一并写进权限矩阵：<br>① 保持 SUPER_ADMIN（品牌渠道涉及上游凭证，属敏感操作）→ 则需给 ADMIN 提供只读视图；<br>② 放宽到 ADMIN → 但需把 `/:id/key`、`plugin_login`、`upstream_console/credentials` 单独提权到 SUPER_ADMIN |

---

## 7. F 类｜入口重复 —— **复核后不成立，已撤销该判断**

初版把 `/system-settings/channels/*` 与 `/system-settings/models/*` 当成新旧两套重复入口，实施时逐页核对后确认判断错误：

| 路径 | 实际内容 | 与新页关系 |
|---|---|---|
| `/channels`、`/models` | 管理-渠道 / 管理-模型（对齐 new-api） | 独立页面，保留 |
| `/system-settings/channel-settings` | 品牌渠道**列表与运维** | 新页 |
| `/system-settings/channels/{featured,uterbailian,uterclaude,utergpt}` | 各 provider 的**共享凭证配置**（`api_url` / `access_key_id` / `access_key_secret` / 分组槽位），用于创建渠道时预填 | **不是列表页**，功能独立，必须保留 |
| `/system-settings/model-settings` | 品牌模型**目录与厂商** | 新页 |
| `/system-settings/models/{global,gemini,claude,grok,model-deployment,cost-optimization,bailian-v2-mirror}` | 模型**全局配置** | **不是目录页**，功能独立，必须保留 |

结论：菜单里两组入口并存是有意设计，不是重复。已恢复 `getChannelSectionNavItems` / `getModelsSectionNavItems`，也撤销了把 `/console/channel`、`/console/models` 改指向新页的改动——那两个 legacy 路径的语义本来就是 new-api 管理页。

---

## 8. 修复优先级

| 优先级 | 项目 | 理由 |
|---|---|---|
| **P0** | A1 ~ A6 全部（把 `GetChannelById` 改 `GetChannelByIDForPricing`） | 6 处改动即可救活 10 个端点，收益/成本最高 |
| **P0** | C（补 `/:id/key`） | 缺密钥查看等于渠道不可运维 |
| **P1** | E（权限矩阵定稿） | 阻塞所有非超管账号 |
| **P1** | B1 ~ B6（让批量操作真正覆盖品牌渠道） | 消除"假成功"，避免误判 |
| **P2** | D1、D2、D3（补 deployments 分节与缺失对话框） | 功能缺失，但有旧页兜底 |
| **P3** | D4（旧链接重定向）、D5（分节路由） | 边缘功能 |
| — | ~~F（清理重复入口）~~ | 复核后不成立，见 §7 |

---

## 9. 通用改法（P0 一次到位）

对 A 类 6 处，统一按下面这条规则改，不要各写各的：

```go
// 读：一律走分流入口
channel, err := model.GetChannelByIDForPricing(id, true)

// 写：必须按 id 空间落到对应的表
if model.IsChannelSettingID(id) {
    // UPDATE channel_settings SET ... WHERE id = ?
} else {
    // UPDATE channels SET ... WHERE id = ?
}
```

已存在的事务内变体 `GetChannelByIDForPricingInTx(tx, id, includeKey)`（`model/channel_setting.go:271`）同样按 id 空间分流，事务内的身份校验与写回应成对使用它。

**验收口径**：改完后，对 id ≥ 2000 的品牌渠道逐条实测 A 类 10 个端点 + C 类 1 个端点，全部返回 200 且数据来自 `channel_settings`；同时确认 id < 2000 的 relay 渠道行为不变（回归）。

---

## 附：继承端点全量对照（55 个）

| 端点 | 结论 |
|---|---|
| `/:id/codex/usage`、`/:id/codex/usage/reset`、`/:id/codex/usage/reset-credits`、`/:id/codex/refresh` | **A 类失败** |
| `/:id/plugin_login`、`/:id/plugin_login/continue`、`/plugin_login/callback` | **A 类失败** |
| `/:id/vllm/status`、`/:id/sglang/status` | **A 类失败** |
| `/:id/pricing_audit` | **A 类失败** |
| `/:id/model_pricing/batch` | **A 类失败** |
| `/tag`、`/tag/disabled`、`/tag/enabled`、`/batch/tag`、`/fix`、`/priority/reorder` | **B 类静默无效** |
| `/pricing_audit`、`/upstream_updates/apply_all`、`/upstream_updates/detect_all` | **B 类静默无效** |
| `/:id/model_pricing`（GET/PUT）、`/:id/model_pricing/{seed,import,history,runs,releases,releases/diff,reviews,reviews/reject,schedule,sync-summary}`、`/:id/billing_snapshots`、`/:id/sync_states`、`/:id/upstream_invoices*`、`/:id/upstream_billing_group`、`/:id/upstream_reconciliation`、`/:id/purchase_cost/confirm` | 只按 id 读写定价/账单/同步表，**安全** |
| `/:id/model_substitutions`、`/tag/models`、`/default_base_urls`、`/price-preview`、`/uterapi/*`、`/price_update/*` | 无渠道行依赖，**安全** |
| `/:id/bailian/coverage` | 经 `GetChannelByIDForPricing`，**已适配** |

---

## 10. 修复实施记录（已完成）

### 后端

| 问题 | 改动 |
|---|---|
| A1 ~ A6 | 6 处 `model.GetChannelById` → `model.GetChannelByIDForPricing`：`controller/codex_usage.go`、`service/codex_credential_refresh.go`、`service/provider_plugin_login.go`（2 处）、`controller/channel_inference.go`、`service/channel_pricing_audit.go`、`controller/channel_model_pricing.go` |
| A 类写回 | 新增 `model.UpdateChannelColumnsForPricing` / `...Tx`，按 id 空间写 `channel_settings` 或 `channels`；改写回点：codex 用量、codex 凭证刷新、插件凭证落库、定价激活、上游模型设置、优先级重排 |
| 插件凭证落库 | `model.UpdateTaskPluginChannelLocked` 事务内按 id 空间读/写两张表；`Channel.Update()`、`SaveChannelInfo`、`activateVerifiedChannelWithStatus` 同样分流 |
| B1 ~ B2 | `BatchSetChannelTag`、`EnableChannelByTag`、`DisableChannelByTag`、`EditChannelByTag` 同时更新 `channel_settings` |
| B3 | `/fix` 是 relay-only 语义且品牌页无按钮，保持原状；同时给所有共享路径的 `UpdateAbilities` 调用加 id 空间闸，避免给品牌渠道物化出无法被 relay join 读到的脏 ability 行 |
| B4 | `GetChannelPriorityOrder` / `ReorderChannelPriority` 合并两张表的 (id, priority)，按 id 空间写回 |
| B5 | `AuditAllChannelPricing` 追加遍历 `GetAllChannelSettingsAsChannels()` |
| B6 | `findEnabledChannelsAfterID` 按 id 空间顺序扫两张表；`updateChannelUpstreamModelSettings` 分流写回 |
| C | 新增 `controller.GetChannelSettingKey`（只读 `channel_settings`），在 `registerChannelSettingRoutes` 显式注册 `POST /:id/key`，保留 `RootAuth` + `CriticalRateLimit` + `DisableCache` + `SecureVerificationRequired` |
| 附带 | `notifyPricingReviewAdmins` 用分流入口取渠道名，通知不再显示 `#2000` 之类裸 id |

### 前端

| 问题 | 改动 |
|---|---|
| E | `system-settings/route.tsx` 的 `beforeLoad` 按路径分流：`channel-settings` / `model-settings` 放宽到 ADMIN，其余仍限 SUPER_ADMIN；敏感写操作仍由后端 `ChannelSensitiveWrite` 控制 |
| E | `use-sidebar-view.ts` 对嵌套视图也应用 `requiredRole` 过滤；`system-settings.config.ts` 给超管专属分组加门；`use-sidebar-data.ts` 给 Admin 分组补「渠道设置 / 模型设置」入口 |
| D1 | `model-settings/section-registry.tsx` 补 `deployments` 分节；`index.tsx` 补 `DeploymentsSection` 与 `CreateDeploymentDrawer`；`ModelTabCategory` 同步 |
| D2/D3 | 从 `models/` 复制 `model-square-order-dialog.tsx`、`upstream-conflict-dialog.tsx`、`vendors-management-dialog.tsx`、`vendor-actions.ts` 到 `model-settings/`，并补齐 `getModelSquareUsage`、`deleteVendor`、`ModelSquareUsage`、`modelsQueryKeys.squareUsage`；`models-dialogs.tsx` 挂载下单对话框 |
| D4 | `legacy-route.ts` 保留原语义（复核后确认不该改） |
| D5 | `channel-settings` 是单页，无分节路由属预期，保持 |
| F | 复核后不成立，已撤销菜单与 legacy 路由改动，见 §7 |

### 验证

- `GOWORK=off go build ./...` 通过。
- `GOWORK=off go vet ./controller/... ./model/... ./service/... ./router/...` 通过。
- `cd web && npx tsgo -b --force` 通过（全量强制类型检查）。
- `cd web && npx vitest run src/features/model-settings src/features/channel-settings/lib/__tests__`：**60 个测试文件、585 个用例全部通过**。
- `GOWORK=off go test ./model/... ./service/authz/...` 全部通过（`service/authz` 3s，`model` 17s）。
- 修复过程中发现并解决一个自引入死锁：`loadChannelPriorityItems` 在事务内调用全局 `DB.Migrator().HasTable()`，而测试把连接池限制为 1 连接 → 自锁。已把表可用性检测移到事务外，并新增 `model/channel_priority_settings_test.go` 回归测试：品牌渠道出现在合并排序列表中，拖拽写回 `channel_settings` 且不误改 relay 行。

---

## 11. 端到端实测验收证据（2026-12-12）

> 本节记录对 §9 验收口径的实际执行结果。所有端点均通过 HTTP 实测（Bearer Token = SUPER_ADMIN Root 会话），
> 不是单元测试或代码推演。每个端点均对 id ≥ 2000 的品牌渠道（`channel_settings`）发起，
> 并核对响应数据来自品牌表、无 `record not found`、且 relay 表无对应行。

### 11.1 验证环境

| 项 | 值 |
|---|---|
| 服务 | 本地 `uter-bin`（PID 98463），监听 `:3000`，编译时间 16:25:53（晚于全部修复源码最晚改动 15:51:39，含最新修复） |
| 数据库 | `/Users/lincolnhu/uter/uter.db`（SQLite WAL），实测前已备份至 `/tmp/uter-e2e-backup/uter.db.e2e-1797067116.bak` |
| 缓存 | Redis `:6379`（服务已连接） |
| 登录态 | Root 账号 `Uter.ai`（id=3，role=100 SUPER_ADMIN），`POST /api/user/login` 获取 Bearer Token，`GET /api/user/self` 验证通过 |
| 上游 mock | 本地 `http://127.0.0.1:18765`，提供 Codex wham 三条路径、vLLM `/version`、SGLang `/server_info` 及 `/health`、`/v1/models`、`/metrics`，避免依赖真实外部服务 |
| 鉴权方式 | `Authorization: Bearer <access_token>`（Cookie-only 返回 401，已验证） |

### 11.2 测试夹具（id ≥ 2000，均在 `channel_settings`）

| id | 名称 | type | 用途 | relay 表同 id 行 |
|---|---|---|---|---|
| 2010 | E2E-Codex | 57 | Codex 用量 / 凭证端点组 | 无 |
| 2011 | E2E-Plugin | 61 | 插件登录端点组 | 无 |
| 2012 | E2E-vLLM | 62 | vLLM 状态端点 | 无 |
| 2013 | E2E-SGLang | 63 | SGLang 状态端点 | 无 |
| 2014 | E2E-UterAPI | 1001 | 定价审计 / 批量定价 / 密钥端点 | 无 |
| 2016 | E2E-Pending-Activate | 1001 | 批量定价后的自动激活（status=0，pricing_mode=CHANNEL_SCOPED_PENDING） | 无 |

- 夹具初始快照已落 `/tmp/uter-e2e-initial-snapshot.txt`；实测后逐字段对比**完全一致**（无意外写回）。
- 构造方式：因 `AddChannelSetting` 仅开放 1001–1005，57/61/62/63 类型直接在 `channel_settings` 表插入；
  插入后同步 `channel_setting_id_counter.last_id`，避免后续 API 创建撞号。
- **构造坑（已定位并修正）**：初版插入的 `channel_info` 中 `multi_key_mode` 写成数字 `0`，
  GORM `Scan` 期望字符串枚举（API 创建行为 `""`），导致所有读接口报 `Channel not found`。
  改用 API 创建行的合法 JSON 模板后 5 个夹具全部可读。此坑属测试数据格式问题，非产品缺陷。

### 11.3 十二端点实测结果

| # | 端点 | 渠道 id | HTTP | 响应 / 证据 | 结论 |
|---|---|---|---|---|---|
| 1 | `GET /:id/codex/usage` | 2010 | 200 | `success:true`，`total_usage:100`；mock 日志见 `Bearer e2e-access-token` 命中 `/backend-api/wham/usage` | 通过：凭证来自品牌表 |
| 2 | `GET /:id/codex/usage/reset-credits` | 2010 | 200 | `success:true`，`reset_credits:3`；mock 命中 `/backend-api/wham/rate-limit-reset-credits` | 通过 |
| 3 | `POST /:id/codex/usage/reset` | 2010 | 200 | `success:true`，`remaining:2`；mock 命中 `/consume` | 通过 |
| 4 | `POST /:id/codex/refresh` | 2010 | 200 | 业务失败 `success:false`；服务日志 `failed to refresh codex channel credential: codex oauth refresh failed: status=401` | 通过：走到了真实 OAuth 刷新（假 refresh_token 被 401 拒绝），非 `record not found`；A2 分流生效 |
| 5 | `POST /:id/plugin_login` | 2011 | 200 | `This channel's plugin does not support login`（系统未注册带 login hook 的插件，走到插件能力检查） | 通过：读表成功，非 `Channel does not exist` |
| 6 | `POST /:id/plugin_login/continue` | 2011 | 200 | `Invalid parameters`（业务校验） | 通过：端点可达 |
| 7 | `POST /plugin_login/callback` | — | 200 | `Login flow is invalid or has expired`（flow 业务校验） | 通过：端点可达 |
| 8 | `GET /:id/vllm/status` | 2012 | 200 | 4 个探测端点 `/health`、`/version`、`/v1/models`、`/metrics` 全 200，`version:0.6.1-mock` | 通过：base_url 来自品牌表 |
| 9 | `GET /:id/sglang/status` | 2013 | 200 | 4 个探测端点全 200，`/server_info` 返回 `version:1.0.0-mock` | 通过 |
| 10 | `GET /:id/pricing_audit` | 2014 / 2010 | 200 | `channel_name` 分别为 `E2E-UterAPI` / `E2E-Codex`（取自品牌表），`authority:global` | 通过 |
| 11 | `POST /:id/model_pricing/batch` | 2014 / 2016 | 200 | dry_run 与 apply 均 `success:true`；`updated:0`（无价格行可改，符合预期）；日志无 `record not found` | 通过：分流入口被调用 |
| 12 | `POST /:id/key` | 2014 / 2010 | 200 | 带安全 proof 返回对应 key（`e2e-uterapi-key` / Codex OAuth JSON），来自品牌表；审计日志落库 `channel_setting.key_view` | 通过：C 类修复生效 |

**对照实验（证明分流真实生效，而非任意 id 都返回 200）**：

| 实验 | 输入 | 结果 | 说明 |
|---|---|---|---|
| 不存在的 relay id | `POST /999/plugin_login` | `Channel does not exist` | 走 relay 表查询 |
| 不存在的品牌 id | `POST /2999/plugin_login` | `Channel does not exist` | 走品牌表查询，同样未命中 |
| 存在的品牌 id | `POST /2011/plugin_login` | `This channel's plugin does not support login` | 命中品牌表行，进入业务逻辑 |
| relay id 读品牌页 | `GET /channel-setting/22` | `Channel not found` | 品牌页不越界读 relay 表 |
| relay id 读原生页 | `GET /channel/22` | 完整渠道数据 | relay 路径不受影响 |

### 11.4 密钥端点安全验证链路（任务 14 专项）

| 步骤 | 请求 | HTTP | 结果 |
|---|---|---|---|
| 无 proof 访问 | `POST /channel-setting/2014/key` | 403 | `SECURITY_PROOF_REQUIRED`，端点存在（**非 404**，C 类修复核心证据） |
| 获取 proof | `POST /api/verify` password + scope `channel.key.read` + context `{channel_id:2014}` | 200 | 返回 `proof_token` |
| 有效 proof 访问 | `POST /channel-setting/2014/key` + `X-Security-Proof` | 200 | 返回品牌渠道 key |
| proof 跨 id 复用（2014→22） | 同一 proof 访问 relay id | 403 | `SECURITY_PROOF_CONTEXT_MISMATCH` |
| proof 跨 id 复用（2010→2014） | 2010 的 proof 访问 2014 | 403 | `SECURITY_PROOF_CONTEXT_MISMATCH` |
| 审计日志 | `audit_logs` 表 | — | id=12505，`action=channel_setting.key_view`，`route=/api/channel-setting/:id/key` |

> **RootAuth 说明**：`router/channel_setting-router.go:45-51` 已显式挂载 `middleware.RootAuth()` +
> `CriticalRateLimit` + `DisableCache` + `SecureVerificationRequired`；RootAuth 中间件要求
> `role == RoleRootUser(100)`（`middleware/auth.go:145`）。本地无可用 ADMIN 账号密码，未做非 Root 账号的黑盒 403 实测，
> 此项为代码级证据，非实测证据，如实标注。

### 11.5 定价激活与 abilities 零污染（任务 13 专项）

- 批量定价 apply 对 pending 品牌渠道（2016，status=0，`CHANNEL_SCOPED_PENDING`）返回 200，
  `maybeActivatePendingUterAPIAfterBatchPricing` 经 `GetChannelByIDForPricing` 分流读表，日志无 `record not found`。
- 完整激活写回（`channel_settings.status` 0→1 + settings 切换 `CHANNEL_SCOPED_ACTIVE`）需上游账单对账验证
  （`ReconcileChannelUpstreamBilling`）通过；本地 mock 无账单数据，`AutoVerify` 前置未满足，故未触发写回。
  **此项为"分流读表通过、激活写回链路因数据前置未走通"**，非分流缺陷；如需完整验证激活写回，需补上游账单夹具。
- **abilities 零污染**：实测前后 `SELECT COUNT(*) FROM abilities WHERE channel_id>=2000` 均为 **0**；
  批量定价未给品牌渠道物化无法被 relay join 读到的脏 ability 行（§10 B3 闸生效）。

### 11.6 双表隔离与 relay 渠道回归（任务 15 专项）

| 核验项 | 结果 |
|---|---|
| 跨表 id 碰撞（channels ∩ channel_settings） | **0** |
| abilities 中品牌 id（≥2000）行数 | **0** |
| relay channels 表实测前后数据 | 完全一致（id 22/23，name/type/status/base_url/used_quota 均未变） |
| 品牌夹具实测前后快照 | 完全一致（见 §11.2） |
| relay id 22 原生页 `GET /channel/22` | 正常返回完整数据（行为不变） |
| relay id 22 `pricing_audit` | 正常返回 `channel_model_pricing` 来源的完整审计数据（行为不变） |
| relay id 22 品牌页 `GET /channel-setting/22` | `Channel not found`（隔离正确，品牌页不越界读 relay 表） |

### 11.7 验收结论

- **12 个目标端点中，11 个完成真实 HTTP 实测并全部通过**（返回 200 且数据来自 `channel_settings`，无 `record not found`）：
  Codex 4 个、插件 3 个、推理引擎 2 个、定价审计 1 个、密钥 1 个、批量定价 1 个。
- **1 个存在数据前置限制**：批量定价的"激活写回"分支因缺少上游账单对账数据未走通，但分流读表已验证通过、abilities 零污染已确认。
- **1 项仅代码级证据**：密钥端点的 RootAuth 非 Root 拒绝（无可用 ADMIN 密码做黑盒）。
- 双表隔离、交叉污染、relay 回归三项核验**全部通过**。
- 状态：**PARTIALLY_VERIFIED → 核心分流行为 FULLY_VERIFIED**（激活写回与 RootAuth 黑盒两项为上述明确限制的补充说明）。
