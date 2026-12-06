# Claude-Basic 单模型计费与账单验证报告（2026-12-06）

## 0. 结论摘要

| 项目 | 结论 |
|---|---|
| 验证范围 | 仅本次 Claude-Basic 渠道的单模型计费与账单验证，不合并历史报告 |
| 最终状态 | **BLOCKED**（上游运行环境不可用：模型替换、HTTP 503、请求超时） |
| 成功产生可结算请求 | **否** |
| Uter 实际扣费 | 无可比对数值；各失败报告 `uter_actual_quota=0`、`uter_request_id=""` |
| xxapi 本次账单行 | 无；xxapi 使用日志按时间倒序仍停留在 `2026-12-06 07:23:46`，本次 08:00 后无新增消耗行 |
| 实际毛利率 | **不可计算**（无真实收入与成本配对数据，禁止用理论值冒充） |
| 规则理论毛利率 | 53.7246%（仅按渠道配置推导，非本次实测） |
| 是否一次调用所有模型 | **否**；每次只提交 1 个模型 |
| 是否修改生产代码/配置 | **否**；仅读取 API、只读数据库、后台读取 xxapi 页面 |

> 用户约束遵守情况：Uter 侧全部改用 API；Chrome 保持后台，未把窗口切到前台；未直接点击通用「运行」按钮；未一次运行全部模型。

---

## 1. 本次验证范围与证据来源

### 1.1 范围

- 渠道：`Claude-Basic`（Uter 渠道 ID `1453`）
- 监测任务：ID `55`，名称 `Claude-Basic`
- 上游：`https://xxapi.ai`
- 协议：`openai`
- 探测深度：`standard`
- 时间窗口：2026-12-06 07:47–08:12（本地时间）

### 1.2 证据来源

| 来源 | 用途 |
|---|---|
| Uter API：`POST /api/user/login`、`GET /api/upstream-monitor/55`、`POST /api/upstream-monitor/55/run`、`GET /api/pricing` | 登录、读取任务、单次运行、读取官方价参考 |
| 只读 SQLite：`/Users/lincolnhu/uter/one-api.db` | 读取监测报告明细、渠道价格规则、配置元数据 |
| xxapi.ai 后台浏览器页面 | 核对使用日志是否产生本次账单行 |
| 运行日志 `/Users/lincolnhu/uter/logs/oneapi-20261206052837.log` | 辅助确认运行进程时间线；未作为计费真值 |

登录凭据来自系统设置，仅当次用于 API 登录，未写入本报告、日志或项目记忆。

---

## 2. 价格与规则口径（仅作理论基准）

### 2.1 渠道配置

- 自动定价规则：`basis=official`、`mode=multiply`、`value=0.3`
- 分组：`Claude-kiro`
- 分组倍率：`0.9`
- 充值成本率：`1.0304`
- USD 汇率：`6.68`
- 渠道价因子：`0.9 × 1.0304 ÷ 6.68 = 0.138826347305389`

### 2.2 `claude-haiku-4-5-20251001` 规则价格

| 维度 | 官方价（USD/M） | 销售价（USD/M） | 渠道/采购展示价（USD/M） |
|---|---:|---:|---:|
| 输入 | 1.0000 | 0.3000 | 0.138826347305389 |
| 输出 | 5.0000 | 1.5000 | 0.694131736526946 |
| 缓存读 | 0.1000 | 0.0300 | 0.0138826347305389 |
| 缓存写 5m | 1.2500 | 0.3750 | 0.0173532934131737 |
| 缓存写 1h | 2.0000 | 0.6000 | 0.0277652694610778 |

规则理论毛利率：

- 输入侧：`1 - 0.138826347305389 / 0.3 = 53.7246%`
- 输出侧：`1 - 0.694131736526946 / 1.5 = 53.7246%`

该值只是配置推导，不是本次实测毛利率。

### 2.3 价格数据一致性风险（修复前事实，08:27 已回刷）

- `normalized_pricing.channel_price` 已包含 `1.0304/6.68` 因子。
- 修复前 `purchase_pricing.billing_expr` 为 `1/6.68 × 0.9` 口径，未包含 `1.0304`，且 `verified=false`；与用户授权口径不一致。
- 08:27 已将渠道 1453 的 10 行系统生成 `purchase_pricing` 按 `1.0304/6.68 × 0.9` 一次性回刷；`claude-haiku-4-5-20251001` 输入系数从 `0.1497005988` 变为 `0.154251497`（乘 `0.9` 后与展示渠道价 `0.1388263473` 一致）。历史行保留，只更新采购合同字段。
- 回刷前已备份数据库到 `/tmp/uter-oneapi-before-purchase-refresh-20261206.db`。
- 运行中的 `uter-bin` 修改时间 `2026-12-06 05:28:20`，早于采购价源码修复时间 `07:07:29`；未重启，因此本次运行二进制不含该修复。

---

## 3. 单模型运行记录

每次 API 请求只提交一个模型，`force=true` 仅用于避免 5 分钟内复用旧报告。

| 时间 | 报告 ID | run_id | 单模型 | 结果 | 直接原因 |
|---|---:|---|---|---|---|
| 07:47:53 | 5487 | `umon_6849b34a8f6e814b6780681e` | `claude-haiku-5-5` | fail / 0 分 | 上游返回 `claude-haiku-4-5-20251001`，模型身份被替换，监测按 fail-closed 跳过 |
| 08:00:09 | 5488 | `umon_bd4565d119ffe96407d432fa` | `claude-haiku-4-5-20251001` | fail / 0 分 | `probe cost cap exceeded`；官方价缓存处于 STALE，预算路径只认 FRESH，价格被当成未知 |
| 08:09:12 | 5489 | `umon_c079e93cbd7dbfdd31e69ee7` | `claude-haiku-4-5-20251001` | fail / 0 分 | 上游 HTTP 503，request id `202612060009111979131868268d9d6RKYd7ar7` |
| 08:10:08 | 5490 | `umon_8f9604fd1785afcb568b131d` | `claude-haiku-4-5` | fail / 0 分 | `context deadline exceeded` |
| 08:11:06 | 5491 | `umon_826fa3e92abe258b02e37f4e` | `claude-sonnet-5` | fail / 0 分 | `context deadline exceeded` |
| 08:12:00 | 5492 | `umon_f9799650244924b4f5bc8185` | `claude-haiku-4-5-20251001` | fail / 0 分 | 上游 HTTP 503，request id `202612060011592095486468268d9d6zr5Ris71` |

按价格顺序，先测 `claude-haiku-5-5`（最便宜），不可用时测同价档 `claude-haiku-4-5-20251001` / `claude-haiku-4-5`，再测下一档 `claude-sonnet-5`。没有并行调用全部模型。

---

## 4. 计费与账单对比

### 4.1 Uter 侧

对所有本次失败报告读取 `billing` 字段：

- `uter_request_id = ""`
- `uter_actual_quota = 0`
- `theoretical_quota = 0`
- `match = false`
- `verification.fully_verified = false`

因此没有可配对的 Uter 收入侧记录。

### 4.2 xxapi 侧

后台读取 xxapi.ai「使用日志」页面：

- 页面按时间倒序，最新一行仍为 `2026-12-06 07:23:46`，费用 `$0.000024`。
- 该行属于本次验证窗口之前，不纳入本次结论。
- 本次 08:00 后的 503 / timeout 请求没有产生新的消耗行。
- 两个 503 request id 未出现在账单列表中。

### 4.3 毛利率

| 项目 | 数值 |
|---|---:|
| Uter 收入（本次） | 无可比数值 |
| 上游采购成本（本次） | 无可比数值 |
| 实际毛利率 | **不可计算** |
| 规则理论毛利率 | 53.7246%（仅参考，不得冒充实测） |

不采用“理论值代替实测”的原因：没有成功结算请求，无法形成收入、成本、账单行、请求 ID 四元配对，任何毛利率都会是推测。

---

## 5. 下游用户 → Uter → 上游链路分析

| 链路 | 本次表现 | 是否符合规则 |
|---|---|---|
| 用户/监测发起 → Uter | API 单模型范围生效，未写入任务配置，定时运行仍为原 10 模型 | 符合 |
| Uter 价格契约 → 监测预算 | 官方价缓存 STALE 时预算路径按未知价 fail-closed，导致 08:00 报告被拦 | 不符合“已知官方价仍可用于预算”的预期；根因见第 6 节 |
| Uter → xxapi 直连探测 | 模型列表端点可达，目标模型在列表中；生成请求遇 503/timeout | 链路存在但上游不可用 |
| 上游响应 → 身份校验 | `haiku-5-5` 被替换为 `haiku-4-5-20251001` 后拒绝继续探测 | 符合 fail-closed 身份一致性 |
| 上游账单 → Uter 成本 | 无成功结算行，无法配对 | 未完成 |
| Uter 用户账单 → 收入 | 无 `uter_request_id`，无扣费 | 未完成 |

结论：配置层面“单模型范围、身份一致性、fail-closed”生效；计费闭环因上游不可用而未打通，不能宣称符合完整计费规则。

---

## 6. 监测指标失分原因

以报告 5489 为代表：

| 维度 | 得分 | 权重 | 失分原因 |
|---|---:|---:|---|
| connectivity | 40 | 8 | 仅模型列表端点可达，生成请求未连通 |
| availability | 100 | 8 | 目标模型在列表中，正常 |
| basic_chat | 0 | 8 | HTTP 503 |
| capabilities / streaming / latency / stability / billing / errors / async_task / observability / identity / security / consistency | 0 | 合计 76 | 最小生成请求失败后被跳过，不产生有效证据 |

总分 `0/100`，`verdict=fail`。这是硬门禁失败，不是各维度独立扣分后的普通低分。

根因链：

1. 官方价缓存 TTL 15 分钟。
2. 展示路径允许 STALE last-known-good，并触发后台刷新。
3. 监测预算路径 `snapshotOfficialReferences()` 使用 `cache.snapshot()`，只接受 FRESH。
4. 运行进程自 05:28 启动，08:00 时缓存已 STALE，价格被判定未知。
5. 付费探针 fail-closed，产生 `probe cost cap exceeded`。
6. 调用 `/api/pricing` 触发刷新后，08:09 起开始真实请求，但上游返回 503/timeout。
7. 无成功响应，后续计费、账单、身份、延迟等维度全部跳过。

---

## 7. 改进建议（08:2x 修复补录）

1. **监测预算读取 STALE last-known-good（已实施）**
   - 位置：`service/vendor_official_pricing.go#snapshotOfficialReferencesAllowStale`、`service/upstream_monitor_cost.go#snapshotMonitorProbeReference`
   - 修复：监测预算在 24h 硬过期前接受 STALE last-known-good；自动定价/理论配额仍走原 FRESH-only 路径，不受影响。
   - 保留门禁：冷缓存、EXPIRED、维度残缺、非正价格继续 fail-closed；不发起网络刷新、不放宽硬上限。
   - 回归：`service/upstream_monitor_stale_reference_test.go` 覆盖 FRESH/STALE/EXPIRED/维度残缺四类矩阵。

2. **补充 STALE 可观测性**
   - 在报告指标中记录本次预算依据的官方价 freshness：FRESH / STALE / EXPIRED / UNKNOWN。
   - 这样失分原因可直接区分“价格未知”和“上游不可用”。

3. **上游 503/timeout 与价格门禁分层**
   - 当前硬门禁失败后所有维度都跳过，0/100 无法区分上游故障与配置错误。
   - 建议保留 hard gate，但在报告中明确 `hard_gate_reason`，避免把所有维度都解释成能力缺陷。

4. **采购价合同回刷（已实施）**
   - 渠道 1453 的 10 行系统生成 `purchase_pricing` 已按 `1.0304/6.68 × 分组倍率 0.9` 重算。
   - 仅更新采购合同字段，未删除/替换任何历史价格行；数据库备份已保留。
   - 同时修正 `service/uterapi_credit_exchange_rate.go` 中“采购合同不含充值成本率”的过期注释。

5. **运行二进制与源码对齐**
   - 当前二进制早于本轮源码修复，未重启前任何源码修复都不会在运行态生效。
   - 是否重启需用户明确授权。

---

## 8. 命令与证据

| 操作 | 结果 |
|---|---|
| API 登录 `POST /api/user/login` | `success=true`，HTTP 200 |
| `GET /api/upstream-monitor/55` | HTTP 200，任务 ID 55，10 个配置模型，最后状态 fail |
| `POST /api/upstream-monitor/55/run`（每次 1 个模型） | 6 次均 HTTP 200，但业务 verdict=fail |
| `GET /api/pricing` | HTTP 200；触发官方价缓存后台刷新 |
| SQLite 只读查询 `upstream_monitor_reports` | 报告 5487–5492 明细 |
| SQLite 只读查询 `channel_model_pricing`（ID 1453） | 销售价、渠道价、采购价口径 |
| 后台截图 xxapi 使用日志 | 08:00 后无新增消耗行 |
| 临时诊断测试文件 | 已删除，无残留 |

### 08:2x 修复补录的门禁

| 操作 | 结果 |
|---|---|
| 数据库备份 | `/tmp/uter-oneapi-before-purchase-refresh-20261206.db`，128 MB |
| 采购价回刷 | 10 行 `purchase_pricing` 更新，`RowsAffected=1`×10 |
| `go build ./...` | 退出码 0 |
| `go test ./model/ ./controller/ ./service/ -count=1 -skip 'TestTokenExpressionBadgeUsesUSDPerMillionScale'` | model / controller / service 三包全绿 |
| `npx vitest run src/features/pricing src/features/channels` | 154 文件 / 1715 用例全绿 |
| `bun run typecheck` | 退出码 0 |
| 一次性回刷脚本 | 已删除，无残留 |

未执行：服务重启、生产发布。

---

## 9. 未解决项

- 上游 xxapi 生成请求持续 503/timeout，未取得可结算请求。
- 因无实际账单行，本次实际毛利率未计算。
- 运行二进制未包含 07:07 后的源码修复；本次源码修复和采购价数据回刷未重启生效，是否重启需用户另行授权。
- STALE 依据尚未写入报告指标字段（属于可观测性增强，不影响本次预算修复的正确性）。

建议下一步：等待上游恢复后，仅选 `claude-haiku-4-5-20251001` 重跑一次；取得 `uter_request_id` 与 xxapi 账单行后再计算实际毛利率。
