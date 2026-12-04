# Uter 定价治理 v2.0 — WorkBuddy 代码审计报告（第三轮 · 全新取证）

- 审计窗口：2026-12-04 00:4x – 01:2x
- 审计依据：《Uter 定价治理统一技术方案（优化定稿建议版）》v2.0（2026-12-03）
- 快照结构：本轮审计期间代码**持续移动**，分三个窗口取证——
  - **S1 稳定窗口（至 00:35）**：第三批修复（独立守卫否决、parity 口径、真源收敛、BasePriceKind 接线、回滚回归锁）；
  - **S2 中途窗口（01:0x）**：审计复跑首次捕获并发竞态与隔离缺陷证据；
  - **S3 在飞窗口（01:05–01:2x，未结束）**：§5.3/N1 百炼帮助中心官方价门控整改正在进行——期间出现编译失败（01:09，`model/pricing.go:712` 类型不匹配）与 8 个测试失败（01:18）。**S3 不作为裁定依据，单列为在飞项。**
- 审计方式：只读。逐文件读码 + 全仓符号接线复扫 + 门禁独立复跑（含 `-count=2`、`-p 1` 隔离探针）；未修改 WorkBuddy 任何代码
- 分层口径：沿用 L1 CONTRACT_READY / L2 WIRED / L3 EFFECTIVE

---

## 1. 总体裁定

**审计状态：PARTIALLY_VERIFIED（S1 口径）。治理接线点继续净增：守卫获得真实独立否决权（首个会"拒绝"的守卫）、BasePriceKind 完成零行为接线、双真源常量删除、parity 同价双身份收敛、回滚陈旧版本回归锁落地。**

**新增一项此前两轮都未暴露的重要缺陷（R3-1）：五包测试套件存在确定性的跨测试全局状态污染**——`controller` 包在 `-count=2` 下**必然**失败（非偶发），意味着 WorkBuddy 各报告声称的"全量绿"仅在当前进程单次执行序下成立，门禁结论的可信边界比两轮报告假设的更窄。同时观察到 S3 在飞整改方向正确但尚未自洽（旧测试与新 §5.3 判定标准冲突，8 个测试红）。

发布流水线（PricingRelease staging→CAS→activate）、成本对账引擎、维度证据、六态监测输出、provider 字段语义——五个主干组件连续三轮保持 **DEFINED_ONLY / 零生产调用方**，本轮符号复扫再次确认。方案 §16.1 红线在发布/验证主干上仍未解除，且 WorkBuddy 处置文档将其全部归为"需授权"，属于合理的治理停顿而非隐瞒。

---

## 2. S1 第三批修复逐项核验（AUDIT-FIX-THIRD 声称 vs 独立证据）

| 声称 | 独立核验结论 | 证据 |
|---|---|---|
| 守卫独立否决权 `GuardPriceWriteBySource` | ✅ 属实且为真增量 | [model/pricing_kind_contract.go:210-231](file:///Users/lincolnhu/uter/model/pricing_kind_contract.go#L210)：仅依赖 field+source，官方标价源精确集（8 项）写 `purchase_pricing`/`internal_pricing` 一律 fail-closed；接入 4 个真实写函数——`SetChannelPurchaseCostFor`（channel_model_pricing.go:436）、`SetChannelInternalPricingFor`（:1696）、`SetChannelInternalPricingWithAudit`（:1753）、`SetChannelInternalPricingIfVersionFor`（:1827，legacy 委托后者）。矩阵测试 + 精确匹配防误伤测试 + 端到端"拒绝后库内价格不变"测试均存在（`TestGuardPriceWriteBySourceMatrix` 等 3 项） |
| OFFICIAL_RATIO parity 双身份收敛 | ✅ 属实，方向正确 | service/channel_pricing_audit.go：`HasOfficial` 现排除全部 `DerivedFromOfficial`（含 OFFICIAL_RATIO），`HasOfficialEstimate` 显式纳入；测试断言"倍率换算值不得在 parity 中冒充官方金额"（channel_pricing_audit_test.go:141-145）。与 R2 锁定的"逐值等价"是有意的行为变更（展示层降级口径统一），H8 矛盾消除。**残留**：上方旧注释块未删（R3-3） |
| `PriceVerificationUnverified` 双真源删除 | ✅ 属实 | 全仓 grep 无 `PriceVerificationUnverified =` 定义；`service/uterapi_catalog.go:625` 改用 `string(model.PriceVerificationUnverifiedValue)`；`TestUnverifiedConstantsStayInSync` 锁定 |
| 回滚陈旧版本拒绝 | ✅ 属实 | `TestRollbackRejectsStaleVersionAfterNewWrite`（pricing_release_test.go:137）：回滚产生新版本后再有写入，陈旧 version CAS 必须失败且 ACTIVE 不变——§10.4"回滚不得覆盖人工修改"红线首次获得回归锁 |
| BasePriceKind 已接线（零行为变化） | ✅ 属实，等价性论证成立 | service/channel_batch_pricing.go:539 批量定价生产路径调用 `validateDeclaredBasePriceKind`（:1404），配置字段 :2249、传递 :2420；空声明走 `LegacyBasisToBaseKind` 三 basis 全放行（现网前端零引用、字段恒空——行为等价前提核实成立）；显式冲突/采购成本未验证 fail-closed；`TestValidateDeclaredBasePriceKindWiring` 锁定矩阵。**O7b 从 DEFINED_ONLY 升级为 L2 WIRED** |

处置文档（AUDIT-R2-DISPOSITION）对 R2 七个新发现的逐项裁定诚实且逐项有理由：N1/N2/N3 需授权或业务裁决、N4 已核对时效、N6 部分修复（与守卫独立否决互证）。**未发现本轮报告伪造或夸大门禁数字**——但见 R3-1 对门禁有效性的结构性限制。

## 3. S3 在飞整改（§5.3/N1 百炼帮助中心门控）方向评审

代码已见三层收口的意图：
1. `channelOfficialReferenceAvailable`（model/channel_official_crosscheck.go:317-334）：百炼帮助中心证据必须先过 `IsAlibabaOwnedBailianModel` 身份判定，第三方（glm 系）直接 false——证据与身份分离的设计正确；
2. `ChannelPricingOfficialDisplayAvailable`（model/pricing.go ~712）：标注门禁同步排除非权威的百炼帮助中心价；
3. `overlayChannelOfficialPrices`（controller/pricing.go:470-473）：全局官方价补位对百炼帮助中心来源 + 非阿里自有模型直接跳过。

**待复核风险（不计入本轮裁定）**：
- `IsAlibabaOwnedBailianModel` 在 provider 为空时回退**模型名前缀**（qwen/qwq/wan/tongyi…）判定阿里自有——模型名是渠道可配置字符串，"qwen-x" 可以是任何上游的别名，身份判定可被命名伪造。建议仅信任目录 Provider，前缀回退要么删除、要么标注为受控例外并有测试锁定；
- 该改动与既有测试冲突（8 个红：bailian_pricing_page、uteroute sync ×5、anomalies gate、final audit），需 WorkBuddy 收敛后重跑全量才能接线生效判定。

## 4. R3 新发现

| 编号 | 级别 | 发现 | 证据 |
|---|---|---|---|
| **R3-1** | **P1** | **测试套件存在确定性全局状态污染，"全量绿"结论有效期比既往假设更窄**。`go test ./controller/ -count=2` 必现 `TestEnrichUterAPIPricePreviewOfficialUsesGlobalPriorityChain` 失败（`channel_uterapi_preview_test.go:98`：官方 input 期望 4 实得 8）；单测隔离 `-run ... -count=2` 两次 PASS——包内其他测试写脏全局官方参考源/缓存（`presetRatioCache`/vendor 参考缓存/共享 SQLite），第二轮优先级链取到污染值。该测试恰好守护 R2 overlay/参考价链路，污染意味着**这条链路的重复调用语义没有被现有门禁覆盖**。此前两轮"首跑 FAIL 复跑绿"的 service 偶发同属一类：`go test ./model ./service ...` 单命令并行跑包二进制共享 SQLite 文件（SQL_DSN 未设时），竞态可复现于 `-count=2`，非纯偶发 | 本报告 §5 门禁表三条探针 |
| **R3-2** | **P2** | 守卫精确集合与生产来源口径缺口：生产代码生成 `Source = "uter-official-reference#expression"`（[service/generic_upstream_pricing.go:525](file:///Users/lincolnhu/uter/service/generic_upstream_pricing.go#L525)，新渠道初始销售价）写入 internal_pricing，因精确匹配不命中 `uter-official-reference` 而放行。若这是有意的 AUTO 初始价例外，应在守卫侧注释+测试显式豁免；若无意，同一语义来源带后缀即绕开主权判定，集合失守。两种情况下都应把来源常量的生产点与守卫集合作为同一真源维护（当前 `officialReferencePricingSource` 在 service 包、集合在 model 包，字面量双写） | 读码 + grep |
| **R3-3** | **P2** | `service/channel_pricing_audit.go` parity 段新旧两段注释叠加：前段仍写"parity 仍按原行为把 OFFICIAL_RATIO 当官方金额展示，故显式纳入"，后段是新口径"不得算作官方金额"，代码执行后者。矛盾注释会误导后续维护者回滚口径 | 读码 ~L283-292 |
| **R3-4** | **P2（更正 R2 表述）** | 比较引擎本体自始为十进制字符串口径（`CompareFromDisplayContract` + `CompareDecimal`，decimal 解析失败 fail-closed），R2 所述"float64"实际残留在**显示播种层**：`officialEntryFromChannelDisplay`（controller/pricing.go:496+）与 `channelPriceDisplayView` 的 float64 字段。缺 `dimension`/`at` 参数、角标简化算法（FIRST_TIER_INPUT vs 前端 `getTaskFirstTierRatio` 分时/多档匹配）、前端零消费维持 R2 判定不变（controller/pricing_comparison.go mtime 22:33 未动） | 读码 |
| **R3-5** | **INFO** | 七个孤立组件三轮复扫一致零生产调用方（`ActivatePricingRelease`/`RollbackPricingRelease` 除内部互调外无消费者——即**没有任何代码创建 STAGED 发布行**；`ResolveDimensionVerdict`、`ChannelCostVerificationEngine.Verify`、`PriceConsistencyGuard.Compare`、`OfficialPriceEvidence` 生产者、provider 字段语义均如此）。`model/main.go:401` 仅 AutoMigrate 注册。WorkBuddy 处置表与本扫描完全一致，无虚报 | 符号扫描 |
| **R3-6** | **INFO** | 前端 `official_verified`/`channel_official_verified` 仍只有 types.ts 声明（:107/:187），`verification_state` 前端零引用；web/src 自 23:00 后无改动（mtime 证实）。D1/O6 影子比对未启动——与处置"需授权"一致 | grep + mtime |

## 5. 门禁独立复跑证据（本次审计实际执行）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `go test ./model/ ./service/ ./controller/ ./router/ ./middleware/ -count=1`（00:4x 首跑，后台 tail 截断） | service FAIL（测试名未捕获）；controller/router/middleware ok |
| 2 | `go test ./model/ ./service/ ./controller/ ./router/ ./middleware/ -count=1`（01:0x 全量留档 /tmp/r3-fulltest.log） | **exit 0，五包全绿**（model 13.8s / service 41.2s / controller 105.2s / router 9.9s / middleware 12.2s） |
| 3 | `go test ./service/ ./controller/ -count=2` | service ok；**controller FAIL**：`TestEnrichUterAPIPricePreviewOfficialUsesGlobalPriorityChain` |
| 4 | `go test ./controller/ -count=2`（完整日志 /tmp/r3-ctrl2.log） | 复现同败，断言 `4 vs 8` @ channel_uterapi_preview_test.go:98 |
| 5 | `go test ./controller/ -run 'TestEnrich...PriorityChain' -count=2` | PASS → 证明为跨测试污染而非用例自身错误 |
| 6 | `go test -p 1 …五包…`（01:09） | **五包全部 build failed**（`model/pricing.go:712` 类型错误）→ S3 在飞 |
| 7 | `go test …五包… -count=1`（01:18） | model ok 19.1s / router ok / middleware ok；**service 1 FAIL + controller 7 FAIL**（全部与 §5.3 百炼门控在飞改动对应） |
| 8 | `gofmt -l`（本轮 6 个治理文件） | 无输出 |
| 9 | `go build ./model/ ./service/ ./controller/`（01:2x 复核） | 编译恢复通过；编辑仍活跃 |
| — | vitest | 未重跑（web/src 自 23:00 无改动，WorkBuddy 00:23 全量 1477 绿记录采信为 S1 口径；R3-1 同理提示其时效） |

**裁定基于 #2（01:0x S1 末态快照）；#6/#7 证明 01:05 后代码进入新的未收敛窗口。**

## 6. 优化措施（第三轮，更新优先级）

### P0

1. **让测试套件可重复**（R3-1，先于一切功能接线）：
   - `make test`/CI 门禁改用 `-count=2`（或至少 `-shuffle=on`）跑 controller/service，暴露既有污染；
   - controller 全局态（`presetRatioCache`、`officialPricesCache`、vendor 参考缓存、共享 SQLite 文件）为每个触碰它的测试补 setup/teardown——`resetOfficialPricesCache` 注释已声明"used by tests that swap preset fixtures"，说明作者知道该需求，但 `TestEnrich...PriorityChain` 自身未调用它，其他写脏方也未清理；
   - 五包并行跑共享 SQLite 的竞态（#1/#6 佐证）应通过每包独立 DB 路径或 `-p 1` 固化消除——否则"全量绿"永远是抽样结论。
2. **收敛并锁定 S3 的 §5.3 门控**：8 个红测试逐一裁定（改测试 or 改实现，禁止删测试凑绿）；`IsAlibabaOwnedBailianModel` 的前缀回退降级为显式受控例外（仅当目录 Provider 缺失，且注释+测试锁定风险）；补一条端到端回归：glm 系百炼行在参考可用性、标注门禁、overlay 播种三处全部出局。
3. **原子发布流水线**（三轮未动）：最低成本切入点是 `service/uterroute_pricing_version.go` 已有 STAGED→ACTIVE 版本门控语义——把批量自动同步的落库点改为先建 `PricingRelease`(STAGED, diff_json, 快照) 再 `ActivatePricingRelease` CAS；`RollbackPricingRelease` 接管理端回滚入口（回归锁 #O9 已备）。
4. **守卫来源口径闭环**（R3-2）：`officialListingSources` 与 service 侧来源常量（`officialReferencePricingSource`、`officialReferencePricingSource+"#expression"`）收敛为 model 包单一真源；对 `#expression` 变体明确裁决（豁免登记或纳入集合）。
5. **成本对账腿**（三轮 BLOCKED: AUTHORIZATION_REQUIRED）：维持原判——需用户提供真实账户凭据授权后接 `bill_vs_balance`。

### P1

6. **四状态生产者与方案澄清**（处置文档 P1-4 的反驳成立——"抓取成功≠VERIFIED"）：正确口径应为 VERIFIED 仅授予**证据完备**的行（首手 vendor 页 URL 来源 + raw_hash + 维度级证据），STALE 由"最近一次成功快照超过新鲜度 TTL"产生。实施前提是 §3.3 证据落库（措施 7），两者绑定推进；否则宁可先只产 STALE/NEEDS_REVIEW，VERIFIED 保持人工授予。
7. **维度证据落库**：维持 R2 方案（`Tiers[].Evidence` JSON 挂载，parsers 采集点顺带填充），接通 `PriceConsistencyGuard.Compare`（含缺失的生效时间比较，三轮未动）作为 models.dev/LiteLLM/官网互校的裁决器。
8. **监测六态接入**：输出结构改造需授权维持；建议在 S3 收敛后与运行时复核（措施 10）同一批次做，摊薄重启成本。
9. **比较 API + 影子比对**（R3-4 修订后）：补 dimension/at、对齐角标算法（复刻 `getTaskFirstTierRatio`）、前端影子开关；播种层 `officialEntryFromChannelDisplay` 的 float64 改 Money/Decimal 口径。
10. **运行时复核**：rebuild + 重启 3000 复核四级链（named-return 修复至今仍是 IMPLEMENTED_NOT_VERIFIED），与 S3 改动合并一次重启窗口，需授权。

### P2

11. 清理 channel_pricing_audit.go 矛盾注释（R3-3）。
12. model_fallback（R2-N2）补 Phase 文档；VERSION v1.9.58 发布清单需涵盖三轮全部定价改动。
13. 工件卫生与提交纪律维持 R2 措施 11：S3 收敛后按 AGENTS §9 显式路径暂存，`docs/audit/evidence`、`.uap/state`、本地 db 甄别。
14. §14 测试矩阵、§3.5 转换器、group_ratio 数值拆分、ratio_scope_isolation 移除：维持"需授权"队列不变。

## 7. 结论

S1 窗口的第三批修复质量高：守卫第一次拥有了不看调用方脸色的独立否决权，BasePriceKind 用严格等价论证完成零风险接线，回滚红线拿到回归锁——WorkBuddy 对"审计发现→修复→行为等价论证→回归锁"的闭环执行已经成型。R3 最重要的增量是**戳破了门禁的地基**：`-count=2` 必现的全局态污染证明当前"全量绿"只对单次执行序负责，修复它应是下一个 P0，否则后续所有接线工作的验证结论都建立在可漂移的沙地上。S3 的 §5.3 门控方向正确但未收敛，本轮不作接线生效认定。

**最终审计状态：PARTIALLY_VERIFIED。发布流水线、成本对账、六态监测、维度证据连续三轮 DEFINED_ONLY；运行时复核与真实发票对账维持 BLOCKED: AUTHORIZATION_REQUIRED；S3 在飞改动以 WorkBuddy 下一轮自证 + 本审计复核为准。**
