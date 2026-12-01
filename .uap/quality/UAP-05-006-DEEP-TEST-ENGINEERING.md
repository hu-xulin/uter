# UAP-05-006 — 深度测试与异常探索规范

**编号：** UAP-05-006
**标准编号：** UAP-05-006
**名称：** 深度测试与异常探索规范
**版本：** 1.0.0
**状态：** ACTIVE
**适用范围：** 约束 UAP-QE 自动化测试引擎对 Uter 全部关键业务实施等价类、边界值、组合、状态机、属性、模糊、故障注入、并发幂等、变异与差分测试；覆盖 `model/pricing.go` 定价计算、`common/quota_math.go` 金额运算、`service/paymentsandbox/` 支付沙箱、`controller/` 网关回调、`service/channel_batch_pricing.go` 自动定价、`web/src/features/channels/` 渠道向导等关键路径。执行器为 `quality.qe_deep_test`，验证器为 `quality.qe_deep_test_integrity`。
**关键级别：** P0
**依赖标准：** UAP-05-002、UAP-05-005、UAP-06-002

## 规范目标

本规范解决「测试通过但不代表没有遗漏重要异常」的问题。它把十二类深度测试能力固化为可执行引擎与可验证门禁，要求：自动识别输入空间并生成等价类与边界值；用成熟算法生成 2-way/3-way/4-way 组合并识别依赖与互斥；对生命周期业务建立状态机正反例；对关键不变量做属性测试与模糊测试并固定种子、缩减失败样本、自动生成永久回归用例；在隔离环境做故障注入验证数据完整性；验证并发与幂等；对关键业务做变异测试且得分不低于 90%；对有独立参考结果的计算做差分测试并先统一币种、单位、精度、时间与业务口径。

## 强制性要求

1. 等价类必须覆盖：正常值、缺失值、空值、非法值、特殊值、类型错误、重复值、超长值、特殊编码、业务约束冲突。
2. 边界值必须对数值/字符串/数组/日期/时间/分页/价格/数量/超时/资源限制实施下限前一单位、下限、下限后一单位、上限前一单位、上限、上限后一单位、零、负数、极小数、极大数、精度边界、溢出、非有限数值测试，并按业务定义判断合法性，禁止机械判非法。
3. 组合测试必须使用成熟算法：普通 2-way、重要 3-way、高风险 4-way 或更高、极高风险定向全组合；必须输出实际执行组合数、覆盖率与未覆盖原因；必须识别参数依赖、互斥与无效组合。
4. 状态机测试必须覆盖合法转换、非法转换、重复转换、跳过步骤、逆序执行、并发转换、中途失败、重试、恢复、删除与重新创建，并检查实现与实际数据库状态一致。
5. 属性测试与模糊测试必须：自动生成输入、探索边界附近数据、验证业务不变量、自动缩减失败样本、固定随机种子、保存失败输入、自动生成永久回归用例。
6. 故障注入必须在隔离环境覆盖：网络中断、DNS 错误、超时、连接重置、上游不可用、错误响应、数据库断开、事务失败、缓存不可用、进程退出、文件读写失败、后台任务中断；并检查数据完整性、事务一致性、重试与恢复。
7. 并发与幂等测试必须覆盖重复提交、并发创建/修改/删除/同步、任务重复执行、响应丢失后重试、数据库竞争、状态竞争、重复副作用。
8. 变异测试必须在隔离工作区对关键业务逻辑实施，覆盖条件判断、比较符号、权限校验、数据校验、价格公式、精度、状态转换、异常处理、幂等保护、事务处理；关键业务得分目标 ≥90%。
9. 无法检测的变异必须形成分析报告；等价变异与不可达变异不得伪装成测试通过。
10. 差分测试必须先统一币种、单位、精度、时间与业务口径，重点覆盖前后端、上下游、原始与标准化价格、单条与批量、保存前后、不同接口同一业务结果。
11. 深度测试必须由独立验证器确认真实执行（exit_code、原始日志、断言输出），不得只凭测试脚本存在或报告存在判 PASS。
12. 任何测试失败必须保留 FAIL 证据；禁止删除失败测试、跳过用例或放宽断言制造通过。

## Uter 落地细则

- 金额边界：`common/quota_math.go` 的 `QuotaFromFloat` / `QuotaRound`（half-away-from-zero）/ `*Checked` 饱和行为、`MaxQuota = math.MaxInt32`、`MaxWalletQuota = 1<<53 - 1`（JS 安全整数域）做数值边界矩阵；断言取真实函数输出，禁止浮点近似替代。
- 支付状态机：`controller/topup_alipay_query_test.go`、`service/paymentsandbox/adapter_test.go` 覆盖 `created/paid/notfound/closed`、签名拒绝、金额快照不符拒入账、重复通知幂等；UAP-QE 在其上追加状态机非法跳转与重复回调矩阵。
- 定价差分：`model/pricing.go` 的 `channelPriceDisplayView()` 是唯一显示契约；差分测试对比顶层「所有渠道」与 `channel_prices` 字段级一致性、`tiered_expr` 覆盖全局 `billing_expr`、官方价来自同一渠道行 `normalized_pricing`；预期取权威规则与上游真实数据，不从实现反推。
- 渠道输入矩阵：复用 `web/src/features/channels/components/__tests__/channel-wizard-uterapi.test.tsx` 的 `NameInputCase[] + test.each`，覆盖输入来源×值形态×字段联动×状态流×端到端 payload 精确断言；每个用例必须断言 `payload.slots[i].name` 等具体值。
- 故障注入：复用 `controller/payment_recovery_fault_injection_test.go` 与 `service/paymentsandbox/adapter.go`，扩展缓存不可用（Redis 本地隔离替身）、后台任务中断、事务失败；资金一律 `simulated_only`，禁止真实支付/退款。
- 并发幂等：`go test -race -count=1 ./service/... ./relay/... ./middleware/... ./model/...` 为真实门禁；对 `quota` 推进与 `applyAlipayQueryResult` 追加并发 CAS 断言。
- 变异测试：在 `.uap/state/qe-mutation-sandbox/` 隔离副本上实施，禁止直接改工作树业务代码；变异算子清单与存活变异分析写入 `.uap/reports/QE-MUTATION.json`。
- 模糊/属性测试：Go 侧用 `go test -fuzz`（种子固定、失败样本落 `testdata/fuzz/`），前端用 `fast-check` 或等价属性测试；随机种子必须写入证据。

## 执行流程

1. Test Designer 依据场景注册生成深度测试计划，标注每类测试适用性与风险。
2. Test Executor 调用 `.uap/engines/qe/index.mjs` 的 `runDeepTests()`，按类型分派到 Go fuzz、Vitest 属性测试、隔离沙箱变异、故障注入替身。
3. 逐条采集命令、exit_code、种子、失败样本、缩减结果；非零退出立即记录 FAIL，不得吞掉。
4. Bug Hunter 对未覆盖分支、异常处理缺陷、竞态、数据一致性问题主动探索，失败自动缩减并生成永久回归用例。
5. Regression Guardian 管理回归用例集合，检查历史 Bug 是否重现。
6. 结果写入 `.uap/reports/QE-DEEP-TEST.json`，由 `quality.qe_deep_test_integrity` 独立复算得分与覆盖率。
7. Independent Quality Validator 检查断言有效性、证据与 HEAD 绑定，独立判定。

## 对应执行器

- 执行器 ID：`quality.qe_deep_test`
- 实现路径：`.uap/engines/qe/index.mjs`
- 接口约定：`health(ctx)`、`execute(task, ctx)`；导出 `runDeepTests()`、`blindSpotScan()`、`mutationScore()`。
- 权限：`uap-qe-executor-agent` 的 `project_read / local_command / test_environment / evidence_write`；`test_environment.isolated_environment_only: true`。

## 对应验证器

- 验证器 ID：`quality.qe_deep_test_integrity`
- 实现路径：`.uap/validators/qe/index.mjs`
- 检查项：`[execution_real, assertion_effective, seed_bound, mutation_score, no_false_pass]`
- PASS 仅在 executed=true、exit_code=0、无 BLOCKER 且变异得分达标时成立。

## 输入和输出

| 类型 | 名称 | 说明 |
| --- | --- | --- |
| 输入 | `scenario_ids` | 来自 `qe-scenarios.yaml` 的场景 ID |
| 输入 | `test_types` | 十二类深度测试类型集合 |
| 输入 | `fixed_seed` | 固定随机种子 |
| 输入 | `current_execution` | 当前执行绑定 |
| 输出 | `QE-DEEP-TEST.json` | 各类型执行结果、覆盖率、得分、失败样本 |
| 输出 | `QE-MUTATION.json` | 变异得分、存活/不可达/等价变异分析 |
| 输出 | `regression_cases` | 新增永久回归用例清单 |

## 失败处理

1. **关键测试 FAIL**：保留失败证据 → Bug 自动修复工作流（先失败回归测试，再修根因，再复验）。
2. **无法修复**：保留 FAIL 或 BLOCKED，禁止隐瞒。
3. **变异得分 < 90%**：validation_failed，列出未检测变异并生成针对性测试需求。
4. **permission_denied**：生产/真实资金/破坏性测试一律 DENY，按 BLOCKED 处理。
5. **unrecoverable**：FAILED，保留全部证据。

## 验收条件

1. 关键 2-way 组合覆盖率 100%。
2. 高风险 3-way 组合覆盖率 100%。
3. 关键业务分支覆盖率 100%。
4. 关键代码路径语句覆盖率 ≥95%。
5. 关键业务变异测试得分 ≥90%。
6. 历史 Bug 回归测试覆盖率 100%。

## 证据要求

- 每条深度测试证据记录：命令原文、exit_code、随机种子、失败样本路径、断言输出、耗时、环境、execution_id、git_head、worktree_fingerprint。
- 失败样本与缩减结果必须落盘，禁止删除。
- 变异测试证据必须含变异算子、变异位置、存活/杀死判定与得分计算过程。

## 依赖标准

- UAP-05-002（自动化测试规范）
- UAP-05-005（测试需求追踪与测试场景注册规范）
- UAP-06-002（资金与数据完整性规范）
- UAP-05-003（自动修复规范）
