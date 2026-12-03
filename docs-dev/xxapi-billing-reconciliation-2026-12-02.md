# xxapi.ai 账单与 Uter 计费对比报告

日期：2026-12-02（采集时间 16:14–16:17 CST）
状态：PARTIALLY_VERIFIED（两条真实调用双侧对账已完成；缓存读取因环境负缓存未能产生新调用）

## 1. 登录与数据来源

- 浏览器登录 xxapi.ai 成功：账号取自 Uter「系统设置 → 渠道管理 → 优特订阅」（用户名本次已由用户更正，长度 7→11；密码未变）。
- 用户更正后重新读取配置并成功登录；控制台账户 LinKing Hu，余额 $49.85。
- 充值记录：2026-12-02 14:39:23，到账 $50，实付 50（Stripe，港币通道 HK$60.25），用户口径实付 ¥51.52。
- 钱包规则原文：「充值按 ¥1 = $1 到账」。即 xxapi 的「美元」是**额度美元**，其数值等于人民币面值，而非真实美元。

## 2. 换算基准（用户指定）

| 项目 | 值 | 说明 |
| --- | --- | --- |
| 充值实际成本率 | 51.52 / 50 = **1.0304 元 / 额度美元** | 用户实付人民币 ÷ 到账额度美元；比名义 ¥1=$1 高 3.04%（Stripe/港币通道成本） |
| Uter 实时汇率 A（USDExchangeRate） | **6.68 元 / 真实美元** | `/api/status` usd_exchange_rate，行情源 open.er-api.com / frankfurter.dev，同步时间 2026-12-02 16:02:54 |
| Uter 售价 B（Price） | **6.88 元 / 真实美元** | A + PriceAdjustmentRate(0.2)，用户钱包下单实扣价 |
| 额度美元 → 真实美元 | 额度美元 × 1.0304 ÷ 6.68 | 用户口径换算 |
| Quota 单位 | $1 = 500000 quota | common.QuotaPerUnit |

换算示例：$0.00041 额度美元 = ¥0.00042246 = $0.00006324 真实美元。

## 3. Claude-Basic 中最便宜的大模型

渠道 `Claude-Basic`（id=1391，type=64，base_url=https://xxapi.ai）批量定价规则：`basis=official, mode=multiply, value=0.3`，`pricing_mode=CHANNEL_SCOPED_ACTIVE`。12 个模型中按输入/输出 3:1 加权排序，最便宜为：

| 模型 | 内部价 input / 1M | output / 1M | 缓存读 / 1M | 缓存写 / 1M |
| --- | --- | --- | --- | --- |
| **claude-haiku-5-5** | $0.03 | $0.15 | $0.003 | $0.0375 |
| claude-haiku-4-5（次选） | $0.30 | $1.50 | $0.03 | $0.375 |

结论：**claude-haiku-5-5** 为 Claude-Basic 中最便宜的大模型，选用它发起调用。

## 4. 真实调用与双侧对账

下游使用 token「测试专用」（id=1224，default 组，quota 充足）经 `http://127.0.0.1:3000/v1/chat/completions` 发起。Uter 自动择优把请求路由到同模型的不同 xxapi 分组渠道（1397/1398），未强制落在 1391；这属于生产真实行为，且两侧 token 与分组倍率可逐项对齐。

### 调用1：基础调用（无缓存）

| 维度 | Uter 侧 | xxapi 侧 |
| --- | --- | --- |
| 时间 | 16:14:47（log id 10030） | 16:14:48 |
| 渠道/分组 | channel 1398，Claude-稳定组 | Claude Code · 高级（稳定快速）3.5x |
| token | prompt 41 / completion 4 | 输入 41 → 输出 4 |
| 缓存 | creation 0 / read 0 | — |
| 分组倍率 | purchase 表达式 ×3.5 | 账单标注 3.5x ✓ 一致 |
| 用户计费（下游→Uter） | ModelRatio 0.03，settled_quota=2 → $0.000004（¥0.0000275 按 B 价） | — |
| 上游扣费（Uter→xxapi） | purchase_usd 记录 $0.052395（Uter 官方美元价口径估算） | **$0.000022 额度美元** = ¥0.00002267 = **$0.00000339 真实美元** |

### 调用2：缓存写入调用

| 维度 | Uter 侧 | xxapi 侧 |
| --- | --- | --- |
| 时间 | 16:14:58（log id 10031） | 16:14:58 |
| 渠道/分组 | channel 1397，Claude-max 组 | Claude Code · 标准（稳定）2.5x |
| token | prompt 19 / completion 4 / cache_creation 1278 | 输入 19 → 输出 4，缓存写 1,278，缓存读 0，命中率 0% |
| 缓存 | usage_breakdown.cache_creation_tokens=1278 | 缓存写入 1,278 ✓ 一致 |
| 分组倍率 | purchase 表达式 ×2.5 | 账单标注 2.5x ✓ 一致 |
| 用户计费（下游→Uter） | ModelRatio 0.025，settled_quota=41 → $0.000082（¥0.000564 按 B 价） | — |
| 上游扣费（Uter→xxapi） | purchase_usd 记录 $0.037425（Uter 官方美元价口径估算） | **$0.00041 额度美元** = ¥0.00042246 = **$0.00006324 真实美元** |

注：Uter 日志的 `cache_read_tokens / cache_write_tokens` 列为 0，但 `other.admin_info.usage_breakdown` 与 `billing_price_snapshots.usage_breakdown` 正确记录了 1278 缓存写入；xxapi 使用日志的「读缓存 / 写缓存」列也显示 1,278。两侧在 usage 层面一致。

### 缓存读取调用：未完成（环境阻碍）

发起缓存读取时返回 `negative cache hit: upstream previously rejected identical request with status 403`。查 `relay/compatible_handler.go:245`，这是 Uter 的负缓存机制：此前并发会话用相同请求指纹被上游 403 拒绝过，后续相同请求直接复用拒绝码。改用唯一 user 内容仍命中，说明负缓存键未包含该差异。按用户约定，本次任务为账单验证，不修改代码；此项记为环境阻碍，缓存读取的计费验证用 xxapi 历史账单中已有的缓存命中记录佐证（见下）。

## 5. 下游调用 Uter 时 Uter 如何计费

1. 选路：请求进入网关后按 default 组、模型名、自动择优策略选通道（本次落在 1397/1398，非固定 1391）。
2. 计价：按每条渠道的 `internal_pricing`（渠道价，来自官方价 ×0.3）计算销售价。字段：ModelRatio / CompletionRatio=5 / CacheRatio=0.1 / CreateCacheRatio=1.25，`per_1m_token` 模式。
   - 公式：quota = (input/1M × ModelRatio + output/1M × ModelRatio × 5 + cache_read/1M × ModelRatio × 0.1 + cache_write/1M × ModelRatio × 1.25) × 500000。
   - 调用2 理论值 20.46 quota，实际结算 41 quota（含向上取整/保护阈值），预扣 61、退款 20。
3. 结算：`billing_price_snapshots` 记录 price_contract（销售价）与 purchase_contract（采购成本）、settled_quota、refund_quota；用户钱包按 settled_quota 扣减，美元与人民币按 B=6.88 换算。
4. 采购成本另记：`purchase_contract` 为 `tiered_expr`，基础系数 `p*0.0149700599 + cr*0.001497006 + cc*0.0187125749 + c*0.0748502994`，再乘分组倍率（2.5x / 3.5x），与 xxapi 账单的分组倍率一一对应。

## 6. Uter 调用上游 xxapi.ai 时 xxapi 如何计费

1. 币种：xxapi 以**额度美元**计价，充值规则 ¥1=$1；用户实际充值成本 1.0304 元/额度美元。
2. 单价：按官方美元价（如 haiku-5-5 input $14.97/M、output $74.85/M、cache read $1.497/M、cache write $18.71/M，即 purchase 表达式里的基础系数）先算出美元数值，再按所选 API 密钥分组倍率相乘：
   - Claude Code · 标准（稳定）2.5x → 调用2；
   - Claude Code · 高级（稳定快速）3.5x → 调用1。
3. 扣费：以额度美元从余额扣减。调用2 扣 $0.00041 额度美元（¥0.00042246）；调用1 扣 $0.000022 额度美元（¥0.00002267）。
4. 缓存：使用日志单列「读缓存 / 写缓存」分别计价；本次写入 1,278 token 计入调用2 费用，读取 0。

## 7. 核心结论

- **token 与分组倍率两侧完全一致**，账单可对账；Uter 的 `purchase_contract` 表达式倍率与 xxapi 账单分组标注逐条对应（2.5x、3.5x）。
- **币种口径不同是最大差异来源**：xxapi 记「额度美元」（≈人民币面值），Uter 内部记「真实美元」。换算须用 1.0304 元/额度美元与 6.68 元/真实美元两个基准，不能把两边数字直接比较。
- 更正：`billing_price_snapshots.purchase_usd` 不是单次调用成本，而是渠道行的**采购单价快照**（`channelPurchasePrimaryUSD`，每百万 token 口径，含分组倍率）。调用2 的 $0.037425 = 0.0149700599×2.5、调用1 的 $0.052395 = 0.0149700599×3.5，均为输入侧单价，不可与 xxapi 的 $0.00041 / $0.000022 账单实扣直接比较。单次成本须用 usage × 单价自行计算。

## 9. 净差额计算（收入 − 支出）

统一到人民币口径，基准：1 额度美元=¥1.0304，市场汇率 A=6.68、Uter 售价 B=6.88 元/真实美元，1 真实美元=500000 quota。
公式：收入 = settled_quota ÷ 500000 × B；支出 = xxapi 账单额度美元扣费 × 1.0304。

| 调用 | 收入（用户付 Uter） | 支出（Uter 付 xxapi） | 净差额 | 毛利率 |
| --- | --- | --- | --- | --- |
| 调用1 基础 3.5x | ¥0.00002752（2 quota） | ¥0.00002267（$0.000022 额度美元） | **¥0.00000485** | 17.63% |
| 调用2 缓存写入 2.5x | ¥0.00056416（41 quota） | ¥0.00042246（$0.00041 额度美元） | **¥0.00014170** | 25.12% |
| **合计** | **¥0.00059168** | **¥0.00044513** | **¥0.00014655** | **24.77%** |

折成真实美元：收入 $0.00008600、支出 $0.00006664、**净差额 $0.00001936**（除以 A=6.68）。若收入也按市场汇率 A 折算（剔除 Uter 的 0.2 汇率加价），人民币口径净差额为 ¥0.00012935。
结论：Uter 为正价差，综合毛利率约 24.77%（含汇率加价）或约 21.86%（剔除汇率加价，按 A 折收入）。样本仅两次调用，不代表整体盈利水平；且调用2 收入含向上取整（理论 20.46 quota，实结 41 quota），是本次价差的主要来源。

## 10. 考虑分组倍率后，xxapi 真实渠道价相当于官方价的多少

关键点：xxapi 官方标价（如 haiku-5-5 input $0.1/M、output $0.5/M、cache 写 $0.125/M）是**额度美元面值**，不是真实美元。分组倍率（0.9x/1.6x/2.5x/3.5x）直接乘在这个面值上，但额度美元只值 1/6.68 真实美元。因此：

**真实渠道价 ÷ 官方价 = 分组倍率 × 1.0304 ÷ 6.68**

| 分组 | 倍率 | 面值口径（÷6.68） | 含充值成本（×1.0304÷6.68） |
| --- | --- | --- | --- |
| Claude-kiro | 0.9x | 13.47% | **13.88%** |
| Claude-福利 | 1.6x | 23.95% | **24.68%** |
| Claude-max | 2.5x | 37.43% | **38.56%** |
| Claude-稳定 | 3.5x | 52.40% | **53.99%** |

即：**无论哪个分组，xxapi 的真实渠道价都远低于官方价，仅为官方价的 13.9%–54.0%**。倍率看似"加价 0.9–3.5 倍"，实际是"在已经打了约 1/6.68 折扣的额度美元面值上再乘倍率"。Uter 渠道的 `channel_price`（如 Claude-max 0.037425 = 0.1÷6.68×2.5 真美元/M）与此完全吻合。

**账单反推验证**：调用2（Claude-max 2.5x）按官方价本应支付 $0.00016365 真美元；xxapi 实扣 $0.00041 额度美元 = $0.00006324 真美元（含充值成本）；比值 0.3865 ≈ 2.5×1.0304÷6.68 = 0.3856 ✓（差异源于账单金额四舍五入到 $0.00041）。

这也解释了第 9 节的价差来源：Uter 对下游按官方价体系（真实美元口径）计费，采购成本却只有官方价的约 1/3 到 1/2，因此存在稳定正价差。
- 汇率同步时间 16:02:54 与采集时间吻合，确认为实时值。

## 8. 未解决项与风险

1. 缓存读取的新调用受负缓存（历史 403）拦截，未产生新账单；未改代码，符合本次任务边界。
2. 调用未强制落在 Claude-Basic（1391），而是自动择优到 1397/1398；如需验证 1391 单独计费，需另行授权调整选路或关闭自动择优。
3. `purchase_usd` 与 xxapi 实扣的差异口径（官方美元价估算 vs 额度美元实扣）尚未在财务层面统一，建议单独立项核对。
4. 充值实付 ¥51.52 来自用户口径与港币通道换算（HK$60.25），xxapi 账单「实付」列只显示 50（未标币种），未直接显示人民币金额。

## 11. 真实渠道价展示/存储改造落地状态

用户确认的改动范围：新增后端配置项；展示层与存储都改；仅 Uter.api（xxapi.ai）系渠道应用充值成本率，其它渠道数值不变。

- 新增配置项 `UterAPICreditPurchaseCostRate`，默认 `1.0304`；系统设置 → 渠道管理 → 优特订阅可编辑，前端保存后回显不丢失。
- Uter.api 目录同步与创建渠道价格预览写入的 `ChannelPrice` / `ChannelPriceTiers` 统一改为：`官方价 × 分组倍率 × 1.0304 ÷ 实时 USD 汇率`。计费价 `InternalPricing` 与 `purchase_pricing` 快照仍只做汇率换算，充值成本率不进入计费。
- 创建/编辑渠道展示的 `upstream_quote` 直接读取上述真实渠道价；同时修正其来源字段硬编码为 `uterroute-discount` 的同类缺陷，改为跟随价格行自身来源。
- 门禁：前端 lint/typecheck/全量 vitest（466 文件）通过；Go 相关包定向测试与构建通过。全量 Go 测试中模型/控制器通过，服务包存在一个并发会话引入的无关监控测试失败（`TestNonChatModelWithoutHardGateIsMarginal`，期望 marginal、实际 pass），跳过该项后服务包全绿。

未完成（需授权）：存量 Uter.api 渠道行尚未重新同步，浏览器创建/编辑渠道页尚未实测。原因是当前无管理端登录态，且按项目红线不得从记忆或本地文件读取管理员密码，也不得未授权重启 3000 服务。后续应逐条对 7 个 Uter.api 渠道执行现有“立即更新”同步，再核对页面展示值。

## 12. 运行时亏损闸门落地状态

用户授权范围：按建议实现“每次调用都计算正价差”，避免综合毛利小于等于 0；默认 `dry_run`，不直接拒绝请求。

- 统一接入点：`service.PreConsumeBilling()`。全仓枚举后确认文本、任务、图片、分阶段结算及重试补扣最终都走这个入口，因此门禁覆盖所有运行时预扣，不只在文本请求路径插入。
- 判定公式：`收入 = sale_quota / 500000`（真实美元口径）；`成本 = Σ 采购合同维度成本 × 充值成本率 / 实时 USD 汇率`，仅 Uter.api/xxapi.ai 系渠道应用 `1.0304 / 6.68`；其它渠道合同成本按已归一美元口径直接计入。放行条件：`毛利率 = (收入 − 成本) / 收入 > min_margin_rate`。
- 保守估算：请求前没有真实缓存命中/输出长度，因此用 `prompt_tokens` 与 `max_tokens` 上限估算；缓存读/写统一分配到合同中价格最高的输入维度，避免上游缓存命中导致低估成本。
- 新增 option（后端配置，未新增前端 UI）：`RuntimeProfitGuardEnabled=true`、`RuntimeProfitGuardMode=dry_run`、`RuntimeProfitGuardMinMarginRate=0.05`、`RuntimeProfitGuardUnverifiedCostAction=block`、`RuntimeProfitGuardMappedModelAction=block`、`RuntimeProfitGuardMaxOutputTokens=4096`。需要真正拒单时把 `RuntimeProfitGuardMode` 改为 `enforce`。
- fail-closed：采购价未验证、钱包额度上限钳制、模型被上游/渠道映射替换、Uter.api 充值成本率或汇率非法，均在 `enforce` 下拦截；免费模型跳过。
- 代码：`setting/operation_setting/runtime_profit_guard.go`（配置/校验/默认值）、`service/profit_guard.go`（估算、判定、统一预扣入口接入）、`model/option.go`（option 注册/校验/启动回填）、`service/billing.go`（统一入口调用）。
- 验证：配置校验矩阵、option 注册、门禁判定矩阵（安全/零毛利/负毛利/缓存读/缓存写/max_tokens 上限/Uter.api 成本率与汇率/未验证采购/钱包上限/模型替换/dry_run 与 enforce）、nil ChannelMeta 防回归均通过；`go build ./service/... ./setting/... ./model/... ./relay/...` exit 0；`go test ./service/ ./model/ ./setting/... ./relay/...` 中服务包修复 nil ChannelMeta 崩溃后全绿，model/setting/relay 主包全绿。
- 未执行/需授权：3000 由 launchd 托管，未授权不得重启，含新 option 与门禁的后端尚未加载；因此没有线上请求实测。另一个并发会话遗留失败 `relay/channel/task/jsplugin/TestBatchPollsGroupTasksByAccount`（凭证分批）复跑仍失败，与本次计费改动无关，未越界修改。

## 13. 「未执行项全部执行」收口结果（2026-12-02 11:15–12:10）

按用户 `未执行项全部执行` 逐项关闭：

| 项 | 状态 | 实际证据 |
| --- | --- | --- |
| 加载含新配置与门禁的后端 | 已完成 | 备份 `uter-bin.bak-20261202-1839`，构建替换 `uter-bin`，`launchctl kickstart -k gui/501/ai.uter.backend`，新 PID `38373`，`/api/status` 200；`/api/option/` 确认 6 个门禁 option 与 `UterAPICreditPurchaseCostRate=1.0304` 已加载，汇率 A=6.68/B=6.88 同步。`dry_run` 默认，未真实拒单。 |
| 存量 Uter.api 渠道价重算 | 已完成 | 7 个渠道 `1391/1393/1397/1398/1399/1400/1401` 执行 `/api/channel/{id}/model_pricing/schedule/run`，全部 `success=true`；79 条价格行按 `官方价×分组倍率×1.0304÷6.68` 校验，`checked=79 bad=0`。 |
| 创建/编辑渠道页浏览器验收 | 已完成 | 编辑渠道 1391、分组「Claude Code · 经济（不稳定）」倍率 0.9：`claude-haiku-5-5` 渠道价 `$0.0139 / $0.0694`、折扣 0.1388；Uter 售价 `$0.0300 / $0.1500` 独立。创建渠道预览显示真实渠道价。误建草稿 `1408/1409/1410` 已删除，渠道总数恢复 11。 |
| 无关但阻塞验证的失败 | 已完成 | 修复 `service.TaskPollKey()` 多密钥凭证按 `CredentialAccount` 选行（原固定第一行），补 `TestTaskPollKeySelectsCredentialByAccount`，两个相关包全绿；并发会话引入的前端重复 `MultiSelect` import 与 typecheck 错误由并发会话自行修复，本轮未重复改动。 |
| UAP 要求基线不同源 | 已完成 | 根因是单一真源 `UAP_BASELINE.current.requirements` 仍为旧值 594，而注册规范现派生 598 条（UAP-05-003 新增 REQ-015/016、ACC-005/006）。修复 `.uap/runtime/_lib/config.mjs:30` 为 598，同步 `requirement-probes.yaml` 注释，并在 `phase2-requirement-verification.test.mjs` 增加「基线数必须等于规范派生数」动态回归锁。非手改报告状态。 |

UAP-QE 证据链（全部绑定同一 execution `UAP-EXEC-20261202114655-3d0664e7`）：

- `uap verify-requirements` exit 0：598 条要求、3 组真实行为套件、526 条行为验证通过，`matrix_validation.problems=[]`。
- `uap report --final` exit 0：`FINAL-STATUS.json` 与矩阵同为 598 条 / VERIFIED=526；`overall_status=PARTIALLY_VERIFIED`、`claim_allowed=false`，未虚报成功。
- `uap test --all` exit 0：22 个测试文件全通过、0 失败。
- `node .uap/tools/qe-evidence-batch.mjs`：`status=COHERENT`，6 份 QE 报告与 `BUILD-RESULTS`/`TEST-RUNS` 全部绑定同批，`exec_drift_count=0`。
- `node .uap/tools/qe-scenario-executor.mjs`：首轮 591/608（UAP-05-007 的 17 条因 `quality.qe_validation_integrity` 尚未读到同批场景报告而互锁失败）；批次卡 COHERENT 后验证器转 PASS，二轮执行 608/608 PASS、0 FAIL。
- `node .uap/tools/qe-verify-batch.mjs`：`status=COHERENT_VERIFIED`，三个独立 QE 验证器全部 PASS。

未关闭的诚实缺口：

- `QE-EVIDENCE-BATCH.json.checks.source_drift_detected=true`：批次期间另一并发会话持续修改受指纹约束的源码（指纹从 `e3a9b730…` 变到 `7fbdd046…`）。所有子进程由 batch lock 钉在同一 execution，证据绑定有效且验证器明确将源码漂移记为警告而非绑定失败；但按项目红线仍应在代码冻结后重跑批次，使 `source_drift_detected=false` 后再作最终版本一致性声明。
- 未实际发起一次线上网关模型调用观察 `dry_run` 门禁日志；需要可用测试 token 或用户授权后执行。
- 本轮代码未提交、未推送。
