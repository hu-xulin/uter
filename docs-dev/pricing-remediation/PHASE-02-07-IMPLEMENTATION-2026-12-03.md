# Phase 2–7 — 定价治理统一方案功能开发完成报告（v2.0 定稿）

- 执行日期：2026-12-03
- 实施基线：`PHASE-00-GOVERNANCE-BASELINE-2026-12-03.md`（用户已确认）
- 前置：`PHASE-01-IMPLEMENTATION-2026-12-03.md`（已 PARTIALLY_VERIFIED）
- 用户指令：先完成所有功能开发、确保价格正确，再进行真实调用测试。**本轮不执行任何真实上游调用**。
- 状态：**PARTIALLY_VERIFIED**（功能开发完成 + 全量门禁通过；真实账户/账单验证待最后单独执行，标 BLOCKED: AUTHORIZATION_REQUIRED）
- 实施原则：新增契约层 + 兼容现有数据；不改现有计费数值；无凭据一律 fail-closed。

---

## 1. 逐阶段交付清单（编号 / 状态 / 文件）

### Phase 2 官方价证据与来源治理 — 已实现
| 编号 | 交付项 | 文件 |
|---|---|---|
| 2.1 | 统一四状态机 VERIFIED/STALE/NEEDS_REVIEW/UNVERIFIED + 只有 VERIFIED 可发布 | `model/price_verification_status.go`（新增） |
| 2.2 | 维度级证据 OfficialPriceEvidence（15 项字段）+ 哈希可复现 | `model/official_price_evidence.go`（新增） |
| 2.3 | PriceConsistencyGuard 跨来源一致性校验（身份/维度/来源/单位/价格） | `model/price_consistency_guard.go`（新增） |
| 2.4 | 五维矩阵测试 | `model/price_verification_status_test.go`（新增） |

### Phase 3 渠道报价与采购成本验证 — 已实现
| 编号 | 交付项 | 文件 |
|---|---|---|
| 3.1 | Provider 字段语义映射表（account_cost/quote/retail/official/group_ratio/billing_expr/unknown） | `service/provider_price_field_semantics.go`（新增） |
| 3.2 | ChannelCostVerificationEngine 三条独立对账关系 + 无凭据 BLOCKED | `service/channel_cost_verification.go`（新增） |
| 3.3 | 成本验证矩阵测试（含"数字全吻合但无凭据仍 BLOCKED"） | `service/provider_price_field_semantics_test.go`（新增） |

### Phase 4 销售价基准与统一比较 API — 已实现
| 编号 | 交付项 | 文件 |
|---|---|---|
| 4.1 | base_price_kind 显式基准声明 + 缺失基准 fail-closed | `service/sale_price_base_declaration.go`（新增） |
| 4.2 | batch_pricing_config.BasePriceKind 字段（omitempty 兼容） | `service/channel_batch_pricing.go`（+5 行） |
| 4.3 | PricingComparisonEngine 后端唯一比较结果生产者 | `service/pricing_comparison_engine.go`（新增） |
| 4.4 | GET /api/pricing/comparison + 路由与 access_token 同步 | `controller/pricing_comparison.go`（新增）、`router/api-router.go`、`middleware/access_token_routes.go` |
| 4.5 | 基准声明与比较引擎矩阵测试 | `service/pricing_comparison_engine_test.go`（新增） |

### Phase 5 原子发布与版本回滚 — 已实现
| 编号 | 交付项 | 文件 |
|---|---|---|
| 5.1 | PricingRelease 版本表（release_id/version/diff/rollback_of/status） | `model/pricing_release.go`（新增）、`model/main.go` 注册 |
| 5.2 | CAS 激活（版本错配拒绝）+ 整版本回滚（回滚自身是新版本） | `model/pricing_release.go` |
| 5.3 | CAS 与回滚矩阵测试（SQLite 内存库） | `model/pricing_release_test.go`（新增） |

### Phase 6 监测独立验证 — 已实现
| 编号 | 交付项 | 文件 |
|---|---|---|
| 6.1 | 逐维六态 PASS/MISMATCH/BLOCKED/UNVERIFIED/STALE/NEEDS_REVIEW | `service/upstream_monitor_dimension_verdict.go`（新增） |
| 6.2 | 六态判定矩阵测试（只有 PASS 算通过，防止模型级 PASS 掩盖维度失败） | `service/upstream_monitor_dimension_verdict_test.go`（新增） |

### Phase 7 缓存多维失效 — 已实现
| 编号 | 交付项 | 文件 |
|---|---|---|
| 7.1 | 8 维缓存失效标记（来源/报价/成本/规则/汇率/映射/表达式/发布） | `model/pricing_cache_invalidation.go`（新增） |
| 7.2 | 快照对比失效测试（20s TTL 不是准确性证明） | `model/pricing_cache_invalidation_test.go`（新增） |

**合计**：新增 17 个文件（含测试），修改 7 个文件，共 38 行新增 / 1 行删除（修改文件）。

---

## 2. 关键设计决策（不破坏现有功能）

1. **四状态与既有 PricingStatus 分离**：`PricingStatus`（official_only/configured/needs_review）描述计费配置，`PriceVerificationStatus` 描述来源可信度；任务成功 ≠ 价格 VERIFIED。
2. **成本验证无凭据必 BLOCKED**：`ChannelCostVerificationEngine.Verify` 即使三条数字完美吻合，只要 `HasAuthority=false` 就返回 `BLOCKED: AUTHORIZATION_REQUIRED`，杜绝同源自证（H7）。
3. **比较 API 复用单一数据源**：`GetPricingComparison` 消费 `model.GetPricing()` 与单一显示契约字段，不新增第二套价格转换逻辑；前端仍保留旧算法，处于影子比对阶段（D4 阶段一）。
4. **CAS 版本单调递增**：回滚本身创建一个新版本（`target.Version+1` 与 `current.Version+1` 取大），保证并发冲突检测有效；被替换的 ACTIVE 标 `SUPERSEDED`。
5. **缓存失效与 TTL 解耦**：8 维失效快照独立于 20s TTL；旧快照检测到任一维度版本上升即 STALE。
6. **全程 Decimal**：成本对账、比例计算用 `shopspring/decimal`，禁止浮点近似；分母为 0/非法输入 fail-closed。

---

## 3. 全量门禁结果（命令 / 退出码 / 结果）

| 命令 | 退出码 | 结果 |
|---|---|---|
| `gofmt -l`（30 个改动文件） | 0 | 无输出，全部已格式化 |
| `go vet ./model/ ./service/ ./controller/ ./router/ ./middleware/` | 0 | 通过 |
| `go test ./model/ ./service/ ./controller/ ./router/ ./middleware/ -count=1` | 0 | model 23s / service 54s / controller 162s / router 10s / middleware 15s 全绿 |
| `npm run typecheck`（web，tsgo -b） | 0 | 通过 |
| `npx vitest run src/features/pricing src/features/channels` | 0 | 141 文件 / 1477 测试全绿，301s |
| 各阶段定向测试（Phase 1–7） | 0 | 全部通过 |

测试真源：前端 `vitest run`（用户 2026-12-03 确认），未使用 `bun test`。未跑全量编排器（里程碑门禁，非逐改动门禁）。

---

## 4. 未解决项与诚实状态

1. **PARTIALLY_VERIFIED，非 FULLY_VERIFIED**：功能代码完成且门禁通过，但真实账户/账单对账（Phase 3 成本验证的 `HasAuthority=true` 路径、Phase 6 监测账单↔余额）尚未执行。
2. **真实调用测试未执行**：按用户指令"先完成所有功能开发、确保价格正确后再测"，已推迟到最后单独执行。
3. **D4 影子比对未完成前端切换**：后端比较 API 已上线，前端仍用旧算法；需影子比对无差异后再切换为后端唯一消费（方案 §8.3 阶段二）。
4. **group_ratio 数值拆分未做**：仅语义标注层，拆字段影响计费，需单独授权。
5. **工作区并发改动**：`controller/channel_model_pricing.go` 等既有未提交改动非本轮所为，未触碰。本轮未 `git add`、未提交、未重启服务。

---

## 5. 下一步：真实调用测试（待用户确认参数后执行）

按用户授权"从 Claude-Basic 渠道选最便宜的大模型，调用管理-监测功能测试"。执行前需确认：
- 渠道定位与"最便宜"判定口径（按 input 单价或首档综合价）；
- 监测触发方式（管理端界面 vs API）；
- 真实成本上限（文本模型 $0.001/次，strictly less）。

执行后输出独立成本对账报告，含冻结快照、实扣 quota、上游账单行、配对依据与三条对账关系结论。
