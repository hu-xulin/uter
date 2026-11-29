# 渠道手动模型选择被自动覆盖问题定位与修复（2026-11-29）

## 1. 现象与结论

- 现象：用户在「优特-百炼」渠道手动选择 31 个模型后，模型列表变成 278 个。
- 结论：**不是数据库异常，也不是用户误操作**，是两条自动同步路径把上游/目录的全量模型并入了渠道的 `models` 字段。
- 用户红线：手动选择优先级最高，任何自动/定时/目录代码都不得扩大或缩小该范围，只能更新已选模型的价格与状态；只有“渠道原本没有模型时给初始值”和“用户明确确认新增/删除”才允许写入列表。

## 2. 证据链

| 证据 | 值 |
| --- | --- |
| 渠道 1273「优特-百炼」当前模型数 | 278 |
| `BailianCatalogSnapshot`（channel 1273）`total` | 278 |
| 快照抓取时间 | 2026-11-29T14:29:52Z（北京时间 22:29） |
| `BailianSyncStatus` | `actual_models=280`、`catalog_models=280` |
| 渠道设置 | `upstream_model_update_check_enabled=true`、`upstream_model_update_auto_sync_enabled=true` |

## 3. 越界路径与根因

| 编号 | 状态 | 文件 | 根因 |
| --- | --- | --- | --- |
| R-1 | FIXED | `controller/bailian_catalog.go` | `bailianMergedModelNames()` 把官方目录全量模型并入已有列表；`BailianIncludeCatalogModels` 默认开启。刷新目录时 31 → 278 的直接来源。 |
| R-2 | FIXED | `controller/bailian_catalog.go` | `bailianModelsAfterDiscovery()` 创建后把 workspace 发现结果并入手工列表，扩大范围。 |
| R-3 | FIXED | `controller/channel_upstream_update.go` | `checkAndPersistChannelUpstreamModelUpdatesWithContext()` 在 `auto_sync_enabled` 时，把 `upstream - local` 的全量差集写回 `channel.Models`，定时任务持续扩大选择。 |
| R-4 | OPEN | `service/upstream_uterroute.go` | `pruneHiddenUterRouteModels()` 会在 UterRoute 同步时自动删除渠道模型（缩小范围），与红线冲突，但属于此前已授权的隐藏模型修复，未获授权本轮不改。 |
| R-5 | OK | `service/generic_upstream_pricing.go` | `AppendChannelModelNames()` 仅在 `len(channel.GetModels()) == 0` 时调用，属于新建初始化，符合红线。 |
| R-6 | OK | `model/model_meta.go` | 删除模型元数据时级联清理渠道模型，属于用户主动删除后的数据一致性，不算自动更新。 |

## 4. 修复内容

| 编号 | 状态 | 文件 | 变更 |
| --- | --- | --- | --- |
| F-1 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `controller/bailian_catalog.go` | 目录合并与 workspace 发现改为：已有模型列表即视为手动选择，原样返回、不新增不删除；空列表才允许用目录/发现结果初始化。 |
| F-2 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `controller/bailian_catalog.go` | 新增 `bailianInitialModelNames()`，仅在新建且未选择时用 discovered + catalog 一次性初始化；`syncBailianAfterCreate` 记录初始是否为空，后续刷新不再扩张。 |
| F-3 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `controller/channel_upstream_update.go` | 定时任务与自动同步不再写 `channel.Models`；新发现的模型只写入 `UpstreamModelUpdateLastDetectedModels` 供用户在界面确认。 |
| F-4 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `controller/manual_model_selection_boundary_test.go`（新增） | 5 个用例锁定红线：目录/发现不扩张、自动同步不扩张、空列表可初始化、用户主动确认仍可扩张。 |
| F-5 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `.workbuddy-ai/memory/MEMORY.md` | 将红线写入项目长期约定，防止后续会话重新引入。 |

未改变的行为：用户在界面上点击“应用检测到的模型变更”仍然可以新增/删除模型；新建渠道且未选模型时仍会自动初始化可用列表；价格同步仍会更新已选模型的价格。

## 5. 回归测试

先写失败用例复现，再实现修复；既有测试按新契约更新，未删除测试、未放宽断言。

| 命令 | 退出码 | 结果 |
| --- | --- | --- |
| `go test ./controller/ -run 'TestBailianDiscoveryRespectsManualModelSelection\|TestBailianCatalogMergeRespectsManualModelSelection\|TestBailianEmptySelectionCanBeInitialized\|TestUpstreamAutoSyncRespectsManualModelSelection\|TestUserInitiatedApplyStillExpandsSelection' -count=1` | 0 | 修复前 3 个失败（手工列表被扩成 3 个、autoAdded=2、渠道被写成 `manual-a,upstream-x,upstream-y`）；修复后 5 个通过 |
| `go test ./controller/ -run 'Bailian\|UpstreamModel\|GroupBound\|ManualModelSelection\|UserInitiatedApply\|EmptySelection' -count=1` | 0 | 通过 |
| `go test ./controller/ -count=1` | 0 | 169.983 s，全量通过 |
| `go test ./service/ ./model/ ./middleware/ -count=1` | 0 | 34.633 s / 27.280 s / 16.199 s，全量通过 |
| `git diff --check -- <本次文件集>` | 0 | 无空白错误 |

## 6. 数据恢复（未执行，需用户确认）

当前渠道 1273 仍为 278 个模型。本轮**没有修改任何数据库数据**，因为恢复会覆盖现有选择，属于用户数据操作。

备份中该渠道的历史模型数：

| 备份 | 模型数 | 明细 |
| --- | --- | --- |
| `one-api.db.pre-bailian-official-list-fix-20261129-170450` | 4 | `qwen4-max,qwen3.8-max,qwen3.8-max-0902,qwen3.8-flash` |
| `one-api.db.pre-official-dimensions-20261129-223026` | 278 | 已是扩展后状态 |
| 其它早期备份 | 191 / 349 / 351 | 不同阶段的自动同步结果 |

**未找到 31 个模型版本的可信备份**。可选方案：

1. 用户提供当初手工选择的 31 个模型名，按备份纪律先备份 `one-api.db`，再小批量写回并核对；
2. 恢复 17:04 备份中的 4 个模型（仅当那正是用户想要的选择）；
3. 保持现状，仅让修复生效，后续由用户在界面重新手工选择。

## 7. 残留风险

- 3000 服务未重启，修复尚未在运行实例生效；需运维窗口重启后再复测。
- R-4 `pruneHiddenUterRouteModels` 的自动删除行为与红线冲突，是否改为“只 gate 计费/展示、不改渠道模型列表”需用户授权。
- 本次修复改变了既有契约：创建百炼渠道时若用户在创建表单里填了模型，系统不再追加目录/workspace 发现模型；如果运营依赖该自动补齐行为，需要在界面显式确认。

## 8. 状态更正（2026-11-30，HEAD `d3b29c7ee`）

按审计纪律只追加更正、不改写上文历史记录。本节状态以当前 HEAD 的实际代码与本次实跑命令为准。

| 编号 | 更正后状态 | 依据 |
| --- | --- | --- |
| F-1 / F-2 | CODE_FIXED / TESTS_PASSED | 修复已随 `3be487261` 进入 HEAD；本轮实跑 `go test ./controller/ -run 'TestBailianDiscoveryRespectsManualModelSelection\|TestBailianCatalogMergeRespectsManualModelSelection\|TestBailianEmptySelectionCanBeInitialized\|TestUpstreamAutoSyncRespectsManualModelSelection\|TestUserInitiatedApplyStillExpandsSelection' -count=1` → `ok`，退出码 0。 |
| F-3 | CODE_FIXED / TESTS_PASSED | 同上提交已落地 `channel_upstream_update.go`；`TestUpstreamAutoSyncRespectsManualModelSelection` 通过。 |
| F-4 | TESTS_PASSED | `controller/manual_model_selection_boundary_test.go` 在 HEAD 中存在，本轮 5 个用例全通过。 |
| F-5 | DONE | 红线已写入项目级 `.workbuddy-ai/memory/MEMORY.md`。 |
| R-4 | **仍为 OPEN（未修复）** | 当前 HEAD 的 `pruneHiddenUterRouteModels()` 仍执行 `channel.Models = strings.Join(kept, ",")` + `channel.Update()`，会缩小手动选择范围，与红线冲突。工作区里存在改为 `MarkChannelPricingNeedsReviewForModels`（`UPSTREAM_HIDDEN_MODEL`）的未提交改动，但该文件处于并发会话 WIP 状态，未进入 HEAD，不作为已修复证据。需在获得授权并确认工作区归属后单独提交，再复跑边界测试并更新本行。 |

运行实例（3000）是否重启未在本次核验，第 7 节关于"运行实例未复测"的保留意见继续有效；本文不把测试通过等同于生产运行验证。

## 9. R-4 与价格基准授权收口（2026-11-30）

按审计纪律只追加更正，不改写上文历史记录。本节记录用户授权后的落地结果。

| 编号 | 状态 | 依据 |
| --- | --- | --- |
| R-4 | **CODE_FIXED / TESTS_PASSED（工作区改动已提交）** | 提交 `dde91e032` 将 `pruneHiddenUterRouteModels` 改为只调用 `MarkChannelPricingNeedsReviewForModels(..., "UPSTREAM_HIDDEN_MODEL")` 并写入 review-only 价格记录；不再执行 `channel.Models = ...`、`channel.Update()`、`UpdateAbilities` 或 `DeleteChannelModelPricingForModels`。新增 `service/uterroute_hidden_model_boundary_test.go` 断言模型列表与价格行不变、自动售价清空、手工价保留且状态为 `needs_review`；`controller/channel_uterroute_flow_test.go` 同步覆盖手动同步路径。针对性实跑 `GOWORK=off go test -count=1 -run TestPruneHiddenUterRouteModelsMarksReviewWithoutChangingSelection ./service/` → `ok`，退出码 0。 |
| 百炼 official 基准 | CODE_FIXED / TESTS_PASSED | 提交 `0c8d1cadf` 删除强制切 `channel` 基准和 `disabled={isBailian}`，保留用户自由选择；`channel-pricing-panel.test.tsx` 覆盖默认 official 可选、可切 channel 再切回。实跑该文件 10/10 通过。 |
| 面板规则权威化 / 立即更新 | CODE_COMMITTED | 提交 `903eb3209` 使定时与立即更新只按 `batch_pricing_config` 重算变化模型，手工价保留；新增单渠道立即更新 API 与前端入口。 |
| 前端测试夹具 | CODE_FIXED | 提交 `bd3364ece` 补齐 `getPricingDescriptions` 模拟与缺失版权头。 |

验证边界：本轮全量 `./scripts/verify-all.sh` 在用户中断前未跑完，最终全量门禁状态记为 **NOT_VERIFIED**；上表仅代表已实跑的针对性测试通过，不等同于生产运行验证。
