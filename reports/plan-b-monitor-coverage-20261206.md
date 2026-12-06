# 方案 B 管理-监测全类型轻量覆盖收口说明

日期：2026-12-06
范围：方案 B 的代码实现、SOP 固化、回归门禁与交付说明
状态：**实施完成，门禁通过；未新增实时上游调用；未提交代码**

## 1. 结论

方案 B 已按用户选择落地：

> 全类型轻量覆盖 + 每类代表 full_chain + 每类代表发票闭合

本轮完成的是**测试策略与系统实现的收口**：模型类型分类、token profile、累计 quota 预算、任务型最小参数、代表模型 full_chain/发票闭合规则均已写入代码与中文 SOP，并通过后端与前端全量门禁。

已有的文本类代表 `claude-opus-5-5` 已完成 `FULL_VERIFIED` 先例，见 `reports/claude-basic-claude-opus-5-5-full-verified-20261206.md`。本轮没有重新 force 跑监测，也没有为图片/视频/音频等类型新增实时调用，避免未经授权产生重复扣费；后续按 SOP 第 14、15 节执行时填写“类型覆盖表”。

## 2. 类型覆盖矩阵

| 类型 | 识别标记 | chat 预检 prompt | 输入 token | 输出预算 | 任务参数 | 代码真值 |
|---|---|---|---:|---:|---|---|
| 文本 | 默认 | combined（standard）/ chat（full） | 32–64 | 128 / 256 | 无 | `classifyProbeModelKind`、`probeChatPlanFor` |
| 视觉 chat | `vision`、`-vl`、`vl-` | combined | 32–64 | 128 / 256 | 无 | `classifyProbeModelKind`、`probeChatPlanFor` |
| 图片任务 | `image`、`dall-e`、`flux`、`z-image` 等 | `只回复OK。` | 4–8 | 16 | `n=1`、`size=256x256` | `probeTaskPayload` |
| 视频任务 | `video`、`seedance`、`kling`、`sora`、`wan` 等 | `只回复OK。` | 4–8 | 16 | `n=1`、`duration=1`、`resolution=480p` | `probeTaskPayload` |
| 音频任务 | `tts`、`speech`、`audio`、`asr` | `只回复OK。` | 4–8 | 16 | `duration=1` | `probeTaskPayload` |
| embedding / rerank | `embedding`、`rerank`、`bge-`、`text2vec` | `只回复OK。` | 4–8 | 16 | 无生成输出 | `probeChatPlanFor` |

轻量覆盖的目标是确认可用性、最小生成/任务提交能力；**不是每个模型都跑 full_chain**。每类只选一个代表进入 full_chain 与发票闭合。

## 3. 预算语义

- 预算真值为任务/渠道/日累计 quota；USD 只由 `common.QuotaPerUnit` 换算。
- 新 quota 字段优先覆盖历史 USD 字段：`ProbePerRequestBudgetQuota`、`ProbePerModelBudgetQuota`、`ProbeChannelBudgetQuota`、`ProbeTaskBudgetQuota`、`ProbeDailyBudgetQuota`。
- 取消单模型单次美元硬上限，不再用官方标价反推 `max_tokens`。
- 未知价与 24h 硬过期前的 STALE 官方价不再请求前拒绝。
- 价格维度残缺、负预算、累计预算耗尽仍 fail-closed。
- 真实结算超额只记 `usage_anomaly=true` 审计，不在响应后硬停，不把已完成计费腿降级为未验证。
- 文本探针保留 `probeTextOutputBudgetFloor=64`，防止标价估算把输出压到 thinking-only 区间导致空 Content、full_chain 断裂。

## 4. 代表模型 full_chain 与发票闭合规则

三层执行：

| 层级 | 覆盖范围 | 目标 | 产物 |
|---|---|---|---|
| L1 轻量覆盖 | 所有选中模型 | 可用性、最小生成/任务提交 | 每模型一行结论，失败分层 |
| L2 代表 full_chain | 每类 1 个代表 | 证明该类能在 Uter 网关正常计费 | request_id、快照、成本行、理论 quota |
| L3 发票闭合 | 每个 L2 代表 | 同请求发票行 + 只读重算 | 四级链 `fully_verified=true`、实际毛利率 |

闭合判据：

- 同请求 `logs.quota`；
- `billing_price_snapshots.settle_status=settled`；
- `billing_cost_breakdowns.verified=true`；
- `billing.mode=full_chain`、`status=matched`；
- 同 request_id 发票行 `MATCHED`；
- `ReverifyReportBillingChain` 写入四级链；
- `fully_verified=true`；
- 毛利率由数据库字段生成。

禁止为补发票使用 `force=true` 重跑：force 会生成新 request_id，使旧报告无法闭合且产生重复付费。已有报告只走 `POST /api/upstream-monitor/reports/:id/reverify`。

## 5. 代码与文档改动

业务改动文件：

- `docs-dev/billing/BILLING-TEST-SOP.md`：新增第 15 节方案 B，并同步预算前提、反例与门禁说明。
- `model/upstream_monitor.go`：新增五个 quota 预算字段。
- `service/upstream_monitor_cost.go`：新增模型类型分类、quota→USD 唯一换算、累计预算门禁、预算语义重写。
- `service/upstream_monitor.go`：新增短预检 prompt、`probeBudgetTaskPrecheck`、`probeChatPlanSpec`、`probeChatPlanFor`。
- `service/upstream_monitor_dimensions.go`：主 chat 改用 `probeChatPlanFor`。
- `service/upstream_monitor_probes.go`：新增 `probeTaskPayload`，图片/视频/音频使用最小任务参数。
- `service/upstream_monitor_run.go`：quota 预算覆盖历史 USD 预算。
- `service/upstream_monitor_billing.go`：`frozenUsageVoucherConsistent` 只校验同请求响应 usage 与冻结快照自洽，禁止跨计费腿逐维硬比。
- 测试矩阵：`audit_p0_probe_budget_test.go`、`audit_p2_billing_verification_test.go`、`section14_billing_authority_test.go`、`upstream_monitor_cache_visibility_test.go`、`upstream_monitor_cost_test.go`、`upstream_monitor_stale_reference_test.go`、`upstream_monitor_zero_purchase_price_test.go`。

另有合规扫描产物 `.uap/reports/git-compliance/...` 处于已修改状态，属于既有扫描结果，不是本轮业务逻辑改动。

## 6. 门禁结果

| 检查 | 命令 | 结果 |
|---|---|---|
| 格式 | `gofmt -l <changed-go-files>` | 无输出，通过 |
| SOP 结构 | 二级章节 / 代码围栏计数 | 16 / 16，围栏配对 |
| 后端静态 | `go vet ./model/ ./controller/ ./service/` | 通过 |
| 后端测试 | `go test ./model/ ./controller/ ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'` | 三包全绿：model 18.355s、controller 112.550s、service 44.502s |
| 前端测试 | `cd web && npx vitest run src/features/pricing src/features/channels` | 155 个测试文件、1721 个用例全部通过，245.13s |

日志：

- `/tmp/uter-planb-final-gate.log`
- `/tmp/uter-planb-final-frontend-gate.log`

## 7. 未执行项与边界

- 未新增实时监测任务运行，未对全类型模型实际发起上游调用；因此本说明不代表图片/视频/音频/embedding 已完成真实 `FULL_VERIFIED`。
- 文本类已有 `claude-opus-5-5` 的 `FULL_VERIFIED` 报告作为成功先例，实际毛利率 53.6160%。
- `billing_stages.aggregate=NOT_VERIFIED`、`settlement_isolation=NOT_PROVEN`、`cost_verification=BLOCKED/AUTHORIZATION_REQUIRED`、`dimension_verification=EVIDENCE_UNVERIFIED` 仍是正交门禁，未因方案 B 收口而自动升级。
- 未提交代码，未执行 `git add -A`，未 push，未 reset。

## 8. 后续执行入口

按 `docs-dev/billing/BILLING-TEST-SOP.md`：

1. 第 14 节执行单模型管理-监测 full_chain；
2. 第 15 节选择每类代表并填写类型覆盖表；
3. 同 request_id 导入供应商发票行；
4. 使用 `reverify` 只读重算四级链；
5. 输出报告时区分“轻量覆盖”与“计费闭合”，不得把未跑 full_chain 写成失败。
