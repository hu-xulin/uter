# Uter 定价页全量审计 · 最终报告（2026-12-02，指令版 12 阶段）

> 所有结论均来自本次真实执行的命令、实时 API 载荷、SQLite 只读查询与 Playwright 真实浏览器取证。
> 未经真实验证的项一律保留真实状态，未伪造任何 PASS。
> 机器可读版本：[final-summary.json](file:///Users/lincolnhu/uter/docs/audit/pricing-full-audit-20261202/final-summary.json)

## 0. 最终状态

**PARTIALLY_VERIFIED**

- 本指令可执行范围内全部核验通过：278 张模型卡片端到端一致性矩阵 **0 FAIL**；F11-1 根因修复经单元测试、全量回归与真实 HTTP E2E 三重验证；后端/前端全部门禁通过（唯一例外见 §4 已知失败）。
- 不宣称 PASS 的原因：glm/kimi 厂商官网一手价本轮未重复抓取（沿用 12-01 前序取证）；F4-1（21 模型双官方来源）与 F8-1（零价展示语义）属产品口径裁定项而非代码缺陷，已在 §5 记录裁定。

## 1. 范围与基线

| 项目 | 值 |
|---|---|
| 分支 / 起始 HEAD | `main` / `f4b0b30f7` |
| 模型卡片 | 278（14 个分页全量抓取） |
| 生效定价渠道 | 11（含 Uter-API=64、Uter Route=65、阿里百炼等） |
| 核验维度 | 官方价 / 渠道价 / 优特价 / 角标 / 折扣 / Logo / 卡片 UI / 汇率 |
| 采购价行 | 79 条 |
| 汇率口径 | CNY→USD 6.68（M5：208 PASS / 0 FAIL） |
| 测试栈 | 隔离栈 :3100(后端)/:3101(前端)/redis :6380，独立 DB 副本，未触碰生产 :3000 |

## 2. 缺陷与修复（Phase 10 核心）

### F11-1：渠道删除遗漏 channel-ID 键控 options 状态（已修复并验证）

- **现象**：删除渠道后，`UterRoutePricingVersion:<id>` 等孤儿 option 行残留（审计中实证 1283/1375/1312–1380 等已删渠道的行污染聚合检查）。
- **根因**：DELETE 级联只处理表行与 `:<id>` 后缀的少数键，未覆盖全部 channel-ID 键控状态。
- **全库清扫**（AGENTS.md §6.2）：枚举出 9 个前缀键族、7 个顶层 JSON map、5 个嵌套成员 map，共 13 处 channel-ID 键控状态；另确认 2 个数组式日志（ChannelPricingHistory 上限 1000 / ChannelPricingReviews 上限 500）为有界自过期兜底日志，不做清理并在代码注释中记录理由；`subscription_plans.AllowedChannelModels` 是 DB 列而非 option，记录为已知缺口（ADJ-3）。
- **修复**：`model/channel_cascade_delete.go` 建立单一权威注册表，`cleanupChannelKeyedOptions` 在删除事务内原子完成前缀行删除 + map 剪枝 + `SyncTopicOptions` 广播；13 个 service 文件的键名收敛为引用 model 常量；因 import cycle 无法别名的 `setting/custom_pricing`、`setting/channel_weight` 两个字面量由 `service/channel_keyed_option_names_test.go` 钉死。
- **证据**：
  - `go test ./model/ -run 'TestDeleteChannelCascade|TestCascadeTableList' -count=1` → ok（3 个新回归测试）
  - `go test ./service/ -run TestChannelKeyedOptionNamesMatchCascadeRegistry -count=1` → ok
  - 真实 E2E：隔离栈 POST 创建探测渠道 1408 → sqlite 注入 5 类孤儿状态 → DELETE /api/channel/1408 → 全部清除、对照渠道无损、渠道行消失
  - 历史数据清扫（隔离 DB）：删 246 条前缀 option 行、剪枝 6 个 map（折扣组 9 个死渠道 ID 等）、abilities 2 / channel_model_pricing 95 / channel_sync_states 9 行

### ENV-1：隔离栈 CORS 环境契约（仅环境修复）

手动重启丢失 `CORS_ALLOWED_ORIGINS`（及 `SESSION_SECRET`）导致 :3101 登录 403。定位证明 403 来自 `middleware/cors.go` 白名单为空，**与 `SessionCookieOriginGuard` 无关**（后者仅注册于 refresh/logout 且要求 https）。恢复环境变量重启后解决；未弱化任何安全代码。

### SCRIPT-1：审计矩阵脚本自身缺陷

M1 漏解析 tiered_table 的 `tiers` 数组、M3 受行序影响，曾致 15 个假 FAIL；修复后配合新鲜快照收敛为 0 FAIL。

## 3. Phase 7 端到端矩阵（修复后、新鲜快照 18:59）

| 检查 | 含义 | 结果 |
|---|---|---|
| M1 | DOM 优特价 ⊆ DB internal ∪ 派生比率 | 194 PASS / 0 FAIL / 84 NA |
| M2 | DOM 官方价 vs 预置候选(ratio×2) | 230 PASS / 0 FAIL / 48 NA |
| M3 | API channel_official×2 vs DB normalized 首档 | 160 PASS / 0 FAIL / 118 NA |
| M4 | API billing_expr ⊆ DB | 97 PASS / 0 FAIL |
| M5 | 全部 CNY 行 fx=6.68 | 208 PASS / 0 FAIL |
| M7 | 角标 = round(优特价/官方价) | 227 PASS / 0 FAIL / 51 NA |

合计 **278 模型、fail_count=0**。证据：`evidence/phase7_matrix.json`、`evidence/p7_dom_rows.json`。

## 4. 质量门禁证据（精确命令与退出码）

| 门禁 | 命令 | 退出码 | 备注 |
|---|---|---|---|
| Go 格式 | `gofmt -l <16 个改动文件>` | 0 | 无输出 |
| Go vet | `go vet ./model/ ./service/` | 0 | |
| Go 测试 | `go test ./model/ ./service/ ./controller/ -count=1` | 0 | model 18.6s / service 46.8s / controller 140.3s 全 ok |
| 前端类型 | `bun run typecheck` | 0 | 本轮早前执行 |
| 前端 lint | `bun run lint` | 0 | 本轮早前执行 |
| 设计令牌 | `bun run lint:design:strict` | 0 | |
| 版权头 | `bun run copyright:check` | 0 | checked 1869, added 0 |
| 前端构建 | `bun run build:check` | 0 | |
| 前端单测 | `bun run test`（vitest run） | **1** | 4404 passed / 6 failed，见下 |
| 端到端矩阵 | `python3 p7_matrix.py` | 0 | §3，0 FAIL |

**已知失败（不隐瞒）**：全量 vitest 6 用例失败集中于 4 个非 pricing 文件（channel-configuration、channel-wizard-uterapi 超时；pre-consume-settings、routing 超时+mock 竞争），且这 4 个文件均处于并行会话 WIP 改动范围内。隔离重跑 `bunx vitest run <4 失败文件 + pricing 全部套件>` → **38 文件 537 用例全部通过（exit 0）**，判定为整机并发负载（并行会话同时跑测试/构建）导致的超时，而非代码回归。日志：`evidence/p11_webtest2.log`。

## 5. 裁定与记录项

1. **official_prices v2→v3 漂移**：审计期间 models.dev 参考价刷新（如 gemini-3-flash-preview 0.45→0.25 ratio ⇒ 官方 0.9→0.5）。以 `reports/uterroute-pricing-card-verification.html` 一手基线 $0.50 裁定 **v3 正确**，旧 DOM 快照过期是 M2 假 FAIL 根因。
2. **qwen3.6-flash 跨渠道官方基准差**（1402: 0.27 vs 1403: 0.1796）：Uter Route 快照刷新节奏不同的 pending-drift 类，非引擎缺陷。
3. **F4-1 双官方来源（21 模型）**：裁定官方价以 models.dev + 厂商一手页（含 xxapi 价格表交叉源）为准；实现一致。
4. **F8-1 零价展示语义**：未定价不得折算为 0；前端对缺失价的渲染符合该口径。
5. **登录限流突发**：测试期 403/429 为 `CriticalRateLimit`（20 req/20min/IP）窗口产物，redis `rateLimit:v2` 命名空间可证。
6. **SyncExchangeRateOnce 无 reprice 钩子**：汇率变更不会自动触发重定价，记录为后续改进项。
7. **`service/profit_guard.go` gofmt 基线问题**属并行会话 WIP，未触碰。

## 6. 变更文件清单（仅本审计）

- `model/channel_cascade_delete.go` / `model/channel_cascade_delete_test.go`
- `service/channel_keyed_option_names_test.go`（新增）
- 13 个 service 文件键名常量收敛（见 JSON changed_files 列表）
- `docs/audit/pricing-full-audit-20261202/**`（本报告 + 机器可读 + 证据归档）

未创建 git commit；未 `git add`；工作区内并行会话的全部未提交改动（AGENTS.md、controller、profit_guard、model_substitution、web/channels 等）完整保留、未混入。

## 7. 后续建议

1. 将 `AllowedChannelModels` 清理纳入渠道删除级联（需订阅模块设计决策）。
2. 汇率变更路径挂接重价审核/重算钩子。
3. phase2-test-stack 重启脚本显式校验 `CORS_ALLOWED_ORIGINS`/`SESSION_SECRET`，避免手工重启破坏环境契约。
4. glm/kimi 一手价纳入下一轮取证补盲。
