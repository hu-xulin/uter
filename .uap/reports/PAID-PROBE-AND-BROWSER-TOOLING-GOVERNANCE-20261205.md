# 付费监测与浏览器工具治理记录（2026-12-05）

## 1. 状态

- 管理-监测付费测试当前状态：**BLOCKED**。
- 原因：Claude-Basic 三层价格尚未验证完成，不满足用户提出的「付费测试前先确保官方价、渠道价、优特价正确」前置条件。
- 本记录只描述治理约束与根因，不包含任何凭据、登录态、密钥或可回显的敏感值。

## 2. 用户硬约束（2026-12-05）

1. 正式付费测试只允许通过**管理-监测功能**进行；不是渠道名，也不是「公里-监测」渠道。
2. 测试必须遵守已有单次消耗限制：文本严格 `< $0.001`、图片严格 `< $0.01`、视频严格 `< $0.1`。
3. 首次测试只能选择 Claude-Basic 渠道中最便宜的大模型。
4. 付费测试前必须先确保官方价、渠道价、优特价正确。

## 3. 根因与修正

| 偏差 | 根因 | 修正 |
| --- | --- | --- |
| 把「管理-监测」误解为渠道名「公里-监测」并搜索渠道表 | 用户约束没有拆成「功能入口 / 渠道实体 / 模型范围 / 预算上限」四类 | 唯一入口固化为 `/upstream-monitor` → `POST /api/upstream-monitor/{taskId}/run`；禁止渠道测试、Playground、直接聊天接口或自建 curl |
| 声称「没有浏览器组件」 | 只查了自动化 CLI 是否在 PATH 和默认 Playwright 缓存，未枚举系统已有 Chrome / Chromium / profile；CLI 自带 Chromium 下载超时被误判为环境缺失 | 写入 UAP：先跑系统浏览器、CLI、profile 探测，再按最小侵入方式使用系统 Chrome/Chromium；下载失败不得替换用户环境 |
| 把通用价格门禁通过当成 Claude-Basic 三层价格已验证 | 门禁只覆盖通用换算与来源链，没有逐渠道断言 `pricing_status` / `verification_status` / `freshness_state` / `price_update_runs.status` | 写入 UAP：逐渠道状态未清零即判未验证；Claude-Basic 当前全部 `needs_review` + `NEEDS_REVIEW` + `STALE`，禁止付费 |

## 4. 已执行命令与结果摘要

| 命令 | 结果 |
| --- | --- |
| `bash scripts/verify-price-before-paid-probe.sh` | 退出码 0；三段通用价格门禁 PASS；只证明通用价格链通过，不证明 Claude-Basic 可付费 |
| 只读查询 `upstream_monitor_tasks` | 任务 35 = Claude-Basic，绑定渠道 1391，模型全集 8 个，`enabled=0`，任务级预算字段为 0；手动运行接口不检查 enabled |
| 只读查询 `controller/upstream_monitor.go#RunUpstreamMonitorNow` | 支持一次性 `{models:[...]}` scope 与 `{force:true}`；scope 不写回任务配置 |
| 只读查询 `service/upstream_monitor_cost.go` | `probeCostTestPreconditions` 真源为文本 `< $0.001`、图片 `< $0.01`、视频 `< $0.1`；`probeAuthorizationForTask` 在任务预算为 0 时生成受控信封 |
| 只读查询 `service/upstream_monitor_run.go#modelAuthorizationForProbe` | 未把累计花费做成硬停，避免 `full_chain` 退化为 `static`/`unverified` |
| 只读查询 `channel_model_pricing` for channel 1391 | 8 个模型均为 `pricing_status=needs_review`、`verification_status=NEEDS_REVIEW`、`freshness_state=STALE` |
| 只读查询 `price_update_runs` for channel 1391 | 最近一次 `status=CHANGE_DETECTED`；上一轮 `status=INVALIDATED` |
| `agent-browser --auto-connect snapshot --json` | 返回无 CDP 可连接浏览器；这不等于本机无浏览器 |
| `agent-browser --executable-path '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' --profile Default open http://localhost:3000/upstream-monitor` | 成功启动，但重定向到 `/sign-in?redirect=%2Fupstream-monitor`；登录态未复用，不能作为功能验收页 |

## 5. 首次模型候选（仅为候选，不是放行结论）

Claude-Basic 当前模型全集：`claude-opus-4-6 / 4-7 / 4-8 / 5 / 5-5`、`claude-sonnet-4-6 / 5 / 5-5`。

按官方输入/输出价排序，`claude-sonnet-5` 与 `claude-sonnet-5-5` 并列最低（输入 `$2/M`、输出 `$10/M`，渠道价输入约 `$0.278/M`、输出约 `$1.390/M`）。首选 `claude-sonnet-5`，因为它的缓存读维度与计费表达式一致，且最近管理-监测报告为 `pass`；但价格状态未清零前，该候选不得用于付费。

## 6. 放行条件

只有同时满足以下条件，才允许发起首次付费监测：

1. Claude-Basic 8 个模型的 `pricing_status` 不再为 `needs_review`；
2. `normalized_pricing.verification_status` 不再为 `NEEDS_REVIEW`，`freshness_state` 不再为 `STALE`；
3. 最近一次 `price_update_runs` 为 `COMPLETED`，不是 `CHANGE_DETECTED` / `INVALIDATED` / `FAILED`；
4. `scripts/verify-price-before-paid-probe.sh` 再次全绿；
5. 通过管理端 `/upstream-monitor` 一次性 scope 只选首模型候选；
6. 运行前确认浏览器位于监测页面而非登录页，且运行后记录报告 ID、扣费 quota、成本来源与 `full_chain` 对账结果。

## 7. 写入的 UAP 条目

- `.uap/security/UAP-06-002-FINANCIAL-AND-DATA-INTEGRITY.md`：付费监测唯一入口、价格前置门禁、预算真源、首次模型选择、逐渠道价格状态判据。
- `.uap/cross-platform/UAP-07-001-WEB-ENGINEERING.md`：浏览器/CLI/profile 探测顺序与登录态真实性要求。
- `.uap/agents/UAP-03-002-AGENT-EXECUTION.md`：禁止无证据宣称工具或浏览器不存在，禁止重复下载替换用户环境。
- `.uap/evolution/UAP-09-002-CONTINUOUS-EVOLUTION.md`：三类偏差的系统性根因与复盘入口。
- `.uap/config/permission-policy.yaml`：非监测付费探针、超预算探针、非最便宜首模型、价格未验证付费探针均 `deny`。
