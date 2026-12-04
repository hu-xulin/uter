# 全仓库定价治理冲突审计工作记录（过程文档）

> 性质：本轮专项审计的**过程工作记录**，不是新的定价治理规范，也不替代验收报告。
> 唯一业务基准：《Uter 定价治理统一技术方案（优化定稿建议版）v2.0》。
> 当前现行验收报告：`docs-dev/pricing-remediation/PHASE-10-SPEC-CONFORMANCE-2026-12-04.md`。
> 状态：`IN_PROGRESS`。未全量审计完成前不得宣称 `FULLY_VERIFIED`。

## 1. Phase 0 只读基线

| 项目 | 实测结果 |
|---|---|
| 审计仓库 | `/Users/lincolnhu/uter` |
| 当前分支 | `main` |
| HEAD | `45ac10c6c` |
| `origin/main` | `45ac10c6c` |
| 本地与远端关系 | `## main...origin/main`，无 ahead/behind |
| 工作区 | `git status --short --branch` 无未提交、无未跟踪文件 |
| 最近提交 | `45ac10c6c docs(pricing): record official basis guard delivery commit`；`472dd5f2c fix(pricing): guard global official basis across channels`；`39f714002 docs(pricing): record final delivery commit in phase 10 report`；`3e0746893 fix(pricing): converge final gap remediation with production release ledger`；`c1b82bbf5 fix(pricing): converge final spec audit blockers` |
| 运行服务 | `uter-bin` PID 43682 监听 `*:3000`；`redis-server` PID 3444 监听 `*:6379`；`3001` 无监听 |
| 运行构建/测试 | 未发现本仓库正在运行的 `go test` / `go build` / `vitest` / `vite` / `npm run build` |
| 处置约束 | 未 kill、未 restart、未改托管服务；3000 为旧二进制，不能代表当前源码 |

## 2. 基准文档与约束

| 类别 | 位置 | 使用口径 |
|---|---|---|
| 唯一业务基准 | 《Uter 定价治理统一技术方案（优化定稿建议版）v2.0》，附件标识 `bc048f2c-e986-45e9-83cf-8a9eab40a31d` | 所有冲突裁决以此为准 |
| 当前架构说明 | `docs-dev/pricing/PRICING-GOVERNANCE-ARCHITECTURE.md` | 用于定位 H1–H8、D1–D6 和分层目标，不覆盖方案原文 |
| 当前验收报告 | `docs-dev/pricing-remediation/PHASE-10-SPEC-CONFORMANCE-2026-12-04.md` | 记录已实施、已测试、已阻塞的真实状态；历史 over-claim 已在此修正 |
| 历史审计报告 | `reports/`、`docs-dev/pricing-remediation/AUDIT-*` | 只作历史事实与问题线索，不冒充当前状态 |
| UAP 约束 | `AGENTS.md`、`./uap`、`.uap/config/*.yaml` | 按轻量门禁逐项验证；全量编排只在明确里程碑执行；禁止破坏性清理 |
| 技术栈 | Go `1.27.3` / toolchain `1.27.4`；前端测试真源 `npm test` = `vitest run` | 前端禁用 `bun test` 口径 |

## 3. 审计范围

1. 后端四类价格语义、写入主权、持久化字段与生产调用链。
2. 官方价来源、全局唯一基准、渠道报价与百炼/Uter.api/Uter Route 专用适配器。
3. 自动同步、验证、发布、差异、CAS、回滚、缓存失效和并发失败隔离。
4. 定价页、渠道创建/编辑、比较 API、角标、折扣排序和前端官方价合并。
5. 监测、冻结快照、预扣、结算、退款、采购成本、供应商 usage、正式账单。
6. 历史兼容代码、重复实现、过期测试预期、配置字段语义和文档冲突。
7. 优特-精选（Uter Route）全部在售模型的逐模型独立核算证据链。

## 4. 全量冲突清单字段

每条冲突必须填写：

| 字段 | 说明 |
|---|---|
| 编号 | `C-001` 起递增 |
| 文件:行号 | 精确到文件与函数/行号 |
| 冲突类型 | 旧逻辑 / 重复实现 / 错误兼容 / 遗漏接线 / 矛盾语义 / 状态机 / 计算公式 / 测试预期 / 文档配置 |
| 现有逻辑 | 当前源码实际行为 |
| 方案要求 | 方案对应章节与硬约束 |
| 冲突原因 | 根因，不只描述症状 |
| 生产影响 | 真实调用链上的资金/展示/发布影响 |
| 真实调用链 | 入口 → 中间函数 → 落库/读取 → 消费者 |
| 修复方案 | 在现有架构中的根因修复，不另建平行系统 |
| 测试要求 | 可复现命令与精确断言 |
| 优先级 | P0 / P1 / P2 |
| 状态 | OPEN / FIXED / TESTED / BLOCKED / NOT_DEFECT / BASELINE_EXISTING |

## 5. 冲突清单

> 审计进行中，尚未填写完成；每条都必须先给出真实调用链和源码证据，再定优先级。

| 编号 | 文件:行号 | 冲突类型 | 现有逻辑 | 方案要求 | 冲突原因 | 生产影响 | 真实调用链 | 修复方案 | 测试要求 | 优先级 | 状态 |
|---|---|---|---|---|---|---|---|---|---|---|---|
| C-001 | `service/generic_upstream_pricing.go:1640-1664`；`model/channel_model_pricing.go:1591-1595` | 错误兼容 / 计算公式 | `attachGenericGroupPurchaseCost` 生成 `Verified:false` 的上游分组成本；upsert 仅判断 `record.PurchasePricing != ""` 即覆盖旧成本 | `PURCHASE_COST` 只能由人工合同或真实账单验证写入；未验证报价不得晋升 | 覆盖判定只看字段非空，未看 `Verified` 与目标 owner | 每次自动同步可抹掉 operator 已验证成本，污染毛利、监测对账和冻结采购凭证 | `GenericUpstreamSyncTask` / `syncUterAPIChannelPricing` → `attachGenericGroupPurchaseCost` → `CommitAutomaticPricingVersion` → `UpsertChannelOfficialPricingInTx` | incoming 未 Verified 时不得覆盖已有 Verified/operator 成本；仅允许无成本时落 UNVERIFIED 估算 | 构造人工 Verified 成本后跑 Generic/Uter.api 同步，断言成本不变；无成本时允许 UNVERIFIED | P0 | FIXED（定向回归通过） |
| C-002 | `model/billing_price_snapshot.go:316-329`；`service/frozen_price_contract.go:78-87`；`relay/relay_task.go:262-306` | 状态机 / 资金正确性 | retry 查最早快照，但只允许 `pending`/空；最早为 `settle_failed` 时返回 false 并走当前价 | §9.2 任务重试必须复用创建时冻结契约 | 把“最早快照”与“只接受 pending”串联，遗漏 settle_failed 重试起点 | 结算失败重试遇调价会重新定价，预扣与结算落不同契约 | task retry → `LoadFrozenTaskPriceContract` → 最早快照 → 失败 → 当前渠道行取价 | 允许 `pending` 与 `settle_failed` 复用冻结契约；同步修正 262 行旧注释 | 最早 settle_failed + 后续重定价快照，断言 quota 与 GroupRatio 复用首轮 | P0 | FIXED（定向回归通过） |
| C-003 | `web/.../components/price-with-official.tsx:129-211`；`model-card.tsx:987-1055,1209-1221`；`lib/price.ts:772-786` | 第二套算法 / 遗漏接线 | 价格行折扣与 `x{multiple}` 仍本地用 `officialPreset` 计算，绕过比较 API 与 `official_verified` 门禁 | 角标/折扣比较必须唯一消费后端统一结果；无验证不比较 | 影子切换只替换标题角标，价格行旧算法未下线 | 同一卡片可能标题隐藏角标但价格行显示折扣/溢价；未验证渠道行仍可造分母 | `index.tsx` → `channelView.officialPrices` → `ModelCard` / `PriceWithOfficial` 本地比较 | 价格行折扣/溢价改为消费后端 comparison 维度结果；无结果或 NOT_COMPARABLE 隐藏；扩展静态守卫 | API 失败、未验证渠道、后端 ratio 冲突三场景断言价格行隐藏/取后端值 | P0 | FIXED（定向回归通过） |
| C-004 | `service/upstream_invoice.go:50-63,247-275`；`service/channel_cost_verification.go:58-99` | 外部认证 / 禁止虚报 | 发票导入的 `cost_verification_authorized` 完全来自请求体，服务端未验证真实账户凭据即可 `HasAuthority=true` | 无真实账户/账单授权必须 BLOCKED，不得用夹具或自证冒 VERIFIED | 授权状态由请求方布尔声明，不是服务端验证结果 | 有渠道权限者可自造账单与布尔得到 VERIFIED，绕过 H7 | `POST /channels/:id/upstream_invoices` → `ImportUpstreamBillingInvoice` → `verifyImportedInvoiceCost` → `Verify` | 导入接口本身不得授予 `HasAuthority`；无服务端凭据验证时成本验证恒 BLOCKED | 夹具 + `authorized=true` 断言 outcome 非 VERIFIED | P0 | FIXED（定向回归通过） |
| C-005 | `web/.../components/channel-pricing-panel.tsx:607-621`；`:199-202,736-745` | 状态机 / 前端配置 | `ruleSignature` 含 `dimensions` 勾选列表但漏 `dimension_values` 的实际倍率值 | 逐维倍率须进入预览与落库，规则变更须使旧预览失效 | 两个签名口径不一致 | 改倍率后旧 preview 未清，运营按旧预览 Apply 新倍率 | `updateDimensionValue` → 签名不变 → preview 保留 → apply 旧版本 | `ruleSignature` 使用同一完整配置签名 | 改 dimension_values 后断言 preview 清空、须重新预览 | P1 | FIXED（定向回归通过） |
| C-006 | `model/billing_price_snapshot.go:70-118`；`service/upstream_monitor_billing.go:340-347` | 遗漏接线 / 冻结契约 | 快照无 `UsageSemantic`；理论重算用日志 `GetUsageSemanticByRequest` 与渠道启发式 | 冻结快照必须冻结 usage_semantic | 字段设计与消费位置遗漏 | OpenAI 语义下 cache 可能双算，理论成本与真实扣费误判 | 结算 → 日志语义 → 监测归一化；理论重算不知道冻结语义 | 快照新增 UsageSemantic 并在监测独立重算中优先使用 | 两种语义同 breakdown 落快照，断言理论配额不同且符合语义 | P1 | FIXED（定向回归通过） |
| C-007 | `service/frozen_price_contract.go:103-118,124-167`；`service/billing_snapshot.go:139-172` | 冻结契约不完整 | retry 恢复只带回 contract/currency/fx/version/Quota/GroupRatio，不带 PurchaseUSD/Verified/Source/UserPricingRatio/PurchaseVersion | 采购合同与请求冻结凭证必须一致 | 冻结字段集与恢复字段集不同 | 重试快照采购凭证为空，区分不了真无证据与被重试抹掉 | retry → `RestoreFrozenTaskPrice` → 新快照采购字段空 | 扩展 FrozenTaskPriceContract 与恢复逻辑，回填全部采购冻结字段 | 首轮带采购字段，断言重试快照一致 | P1 | FIXED（定向回归通过） |
| C-008 | `controller/pricing.go:576-596`；`web/.../channel-view.ts:383-395` | 门禁不同构 | 全局官方价存在时同基准补缺只校验 1% 容差，不校验 `official_verified` / 百炼来源 | 未验证渠道行不得提供官方维度 | 清字段路径与建基补缺路径口径不一致 | 未验证同基准行可补 completion/cache 等维度，影响逐维比较 | `GetPricingComparison` → `guardedOfficialEntryFromChannelPrice` → 维度 ratio | 补缺前统一加 `comparisonOfficialVerified`；前端同构 | 未验证同基准行带 cache_ratio，断言不新增该键 | P1 | FIXED（定向回归通过） |
| C-009 | `controller/pricing.go:611-620`；`web/.../channel-view.ts:383-395` | 门禁不同构 | 后端有百炼帮助中心第三方来源门禁，前端 `officialEntry` 只看 `official_verified` | 前后端官方价合并必须同构 | 前端漏补后端来源身份门禁 | 第三方模型切换百炼渠道时官方列可能被渠道报价污染（角标已由后端门控） | 渠道切换 → `officialEntry` → 卡片官方价列 | 前端补同款来源门禁或由后端下发已过滤 verified | 百炼帮助中心 + `gpt-4o` + verified=true 断言不建基 | P1 | FIXED（定向回归通过） |
| C-010 | `service/upstream_uterroute.go:1049`；`service/uterapi_price_preview.go:206`；`service/channel_pricing_alias.go:259` | 旧发布旁路 | 三处生产路径直接 `UpsertChannelOfficialPricing`，无 release/CAS/diff/rollback | 自动发布必须经版本账本；采购合同同事务 | 历史直连未收敛 | 写入不可追溯、不可回滚；别名继承还写销售价 | review 行 / 向导种子 / 别名继承 → 直写价格行 | 逐处裁决：发布类走版本账本；review/草稿须明确非发布语义并加守卫 | 断言无未标注直连；发布类调用后 release 行数与 ACTIVE 一致 | P1 | FIXED（定向回归通过） |
| C-011 | `docs-dev/pricing-remediation/PHASE-10-SPEC-CONFORMANCE-2026-12-04.md:91` | 文档 over-claim | 现行报告仍写“分组倍率 VERIFIED（代码层）”，同时承认真实账户倍率受数据条件限制 | 不把 WIRED/DEFINED_ONLY 写成 VERIFIED | 整改未回写汇总表 | 现行报告内部口径不一致，可能被援引为 §16 通过依据 | 文档消费者 | 改为 PARTIALLY_VERIFIED（代码层），真实账户复核 BLOCKED | 文档一致性核对 | P1 | FIXED |
| C-012 | `web/src/features/channels/components/channel-pricing-panel.tsx:105,156` | 错误兼容 | `normalizeBasePriceKind` 在缺字段时按 basis 推断，保证声明永不为空 | §6.2 缺声明应 fail-closed | 历史兼容路径制造了声明 | 老配置缺字段时可能绕过 fail-closed 取错基准 | 保存配置 → 读回 → 推断 → 预览/自动定价 | 新保存路径缺声明必须拒绝；历史只读兼容不得参与自动发布 | 缺 `base_price_kind` 保存断言失败 | P1 | FIXED（定向回归通过） |
| C-013 | `controller/pricing.go:576-596,656-694`；`web/.../channel-view.ts:356-392` | 边界语义 | 同基准补缺未验证渠道行；按秒/tiers 不在补缺键内 | 未验证行不得提供官方档位 | 与 C-008 同源，仅影响维度不是角标分母 | 逐维“已验证折扣”可能建立在未验证补入维度上 | 比较 API → engine dimension | 与 C-008 同修 | 同 C-008 | P2 | FIXED（定向回归通过） |
| C-014 | `service/upstream_monitor_types.go:225-227`；`web/.../upstream-monitor-report-detail.tsx` | 遗漏接线 | `cost_verification` 已落库恢复，但前端类型与详情组件无引用 | 监测结论必须可见、可审计 | 后端字段未接前端 DTO/UI | 运营看不到 VERIFIED/BLOCKED 三对账结论与理由 | `reconcileBilling` → 报告 → API → 前端忽略 | 补前端类型与渲染 | 报告详情断言渲染 outcome/reason/三项布尔/TaskStatus | P2 | FIXED（定向回归通过） |
| C-015 | `web/.../lib/backend-comparison.ts:93-101`；`hooks/use-pricing-comparison.tsx:105-111` | 缓存边界 | 前端比较缓存键/签名不含 `at`/`dimension` | dimension/at 参与真实计算与断言 | 页面把 at 当一次性快照 | 长时间停留跨分时档位边界角标不刷新 | `usePricingComparisonResults` → `getPricingComparison(at)` | 评估是否需要按 at 粒度失效；若无需求则记录为既有设计 | 峰/谷两个 at 断言 key 与角标更新 | P2 | NOT_DEFECT（已裁定：at 为模型集合级快照，dimension 为同一响应多维度输出） |
| C-016 | `model/ability.go:410` | 历史重复实现 | `ActivateChannelWithAbilities` 无条件 UPDATE，生产已改 CAS 版且零生产调用 | 并发发布只能一个生效 | 新函数引入后旧函数未清理 | 死代码，误用会重现双写 | 仅定义/注释引用 | 删除或加静态守卫禁止新增调用 | 静态守卫断言零调用 | P2 | FIXED（定向回归通过） |
| C-017 | `web/.../lib/price.ts:859`；`hooks/use-pricing-comparison-shadow.ts:27,61` | 受控第二真源 | 本地 `getDiscountInfo` 仅在 DEV shadow 主动调用，不参与展示 | 展示路径唯一消费后端结果 | D4 阶段一影子对照被长期保留 | 算法漂移只告警不阻断，存在分叉风险 | shadow hook → 本地算法 vs 后端 → 上报 | 设下线门槛或标注受控过渡；展示路径保持零引用守卫 | 现有 `backend-comparison-source` 守卫扩展 shadow 边界 | P2 | NOT_DEFECT（受控过渡，已固化下线门槛） |
| C-018 | `web/src/i18n/locales/{zh-TW,fr,ru,ja,vi}.json` | 文档配置 / 遗漏接线 | 监测报告详情 4 个既有界面键在 5 份语言包缺失，`npm run lint` 失败 | 界面文案不得回退成英文占位 | C-014 新增卡片时只补了新增键，未复跑全量 i18n 门禁 | 中文界面直接漏英文，规范门禁红 | 报告详情 → `t()` → 语言包 | 补齐 5 份语言包的 4 个键，保持 key=英文原文 | `npm run lint` → 0；7 份 JSON 解析 → 0 | P2 | FIXED |
| C-019 | `web/.../hooks/use-pricing-comparison.tsx`；`components/price-with-official.tsx`；`upstream-monitor-report-detail.tsx`；`channel-pricing-panel.tsx` | 质量门禁 / 状态机 | lint 暴露 7 个错误：组件文件导出多个 hook、嵌套三元、渲染期读 ref（其中 1 个由本轮 hydrate 门禁引入） | 质量门禁非零即停，不得放宽规则 | 历史 hook 与 provider 同文件；本轮新增 ref 读未走 effect | 快速刷新失效、渲染期 ref 读到旧值，lint 阻断交付 | 定价页/渠道配置/监测详情 → 各组件 | hook 拆到独立 `.ts` 并用 effect 同步 ref；三元改 if/else；hydrate 启用条件改由 query success 派生 | `npm run lint` → 0（保留 4 个既有 warning） | P2 | FIXED |
| C-020 | `web/src/features/pricing/components/model-card.tsx:988-1043` | 测试回归 / 展示维度 | C-003 删除本地比价时同时删除了「平台价与官方价都不可显示则不渲染该维度」的存在性守卫，导致无价维度显示 `-` | 移除第二套算法不得改变维度可见性 | 把价格存在性判断与折扣计算一起删除 | 卡片多出 4 个空维度列，破坏既有价格展示契约 | `ModelCard` → `formatPrice` → 维度列 | 仅恢复 `getTokenPriceUSD` 存在性判断，折扣/溢价仍唯一来自后端结果 | `model-cards.test.tsx` 全绿；前端三域全量 | P0 | FIXED |
| C-021 | `controller/channel_batch_pricing_config_test.go:409` | 测试夹具 / 契约同步 | 夹具保存批量规则时缺 `base_price_kind`，被 C-012 新 fail-closed 拒绝，publish 后无规则可保留 | 新保存接口必须显式声明基准 | 生产契约收紧后夹具未同步 | 全量门禁失败，误报发布丢配置 | 保存接口 → publish → settings | 夹具补 `base_price_kind: OFFICIAL_PRICE`，不改生产逻辑、不放宽断言 | 定向 `-count=2 -shuffle=on` → 0 | P1 | FIXED |
| C-022 | `controller/channel_uterroute_flow_test.go:459` | 测试夹具 / 契约同步 | 别名继承改走版本账本后要求每行有可解析的官方/渠道报价契约，夹具 `NormalizedPricing` 只有币种与单位 | 发布态写入必须过版本账本校验 | 原直连 upsert 不校验，夹具从未携带渠道报价 | 全量门禁失败，别名价格未发布 | 编辑渠道 → `EnsureRedirectAliasPricing` → `CommitAutomaticPricingVersion` | 夹具补 `discount_ratio`，使既有账单行满足发布校验；断言保持不变 | 定向 `-count=2 -shuffle=on` → 0 | P1 | FIXED |
| C-023 | `service/repro_gptimage_test.go:17` | 测试环境 / 外部网络 | 全量乱序运行中访问 `https://dreamrouter.ai/api/pricing` 出现 TLS handshake timeout；同用例在工作树与干净 HEAD 隔离复跑均通过 | 全量门禁应可复现；外部网络失败不得冒充代码回归 | 用例真实依赖外网，抖动与随机种子无因果关系 | `service` 全量偶发红，非定价代码缺陷 | 测试 → 外网 pricing 端点 | 不改断言、不改业务；记录为环境抖动并以复跑证据关闭 | 隔离 `-run TestReproGptImage -count=1` 两侧均 0；`service -count=2 -shuffle=on` 复跑 0 | P2 | BASELINE_EXISTING（外部网络抖动） |
| C-024 | `controller/task_plugin_test.go` 等 | 非定价测试污染 / 随机种子 | 同一 shuffle 种子 `1796384561479277000` 下，干净 HEAD 与本工作树的 `controller` 均出现 task plugin 夹具冲突；另一随机种子下干净 HEAD 通过 | 全量门禁失败必须区分本轮回归与既有污染 | task plugin 全局状态跨用例泄漏，非定价治理引入 | 四包总门禁随机种子依赖，不能据此宣称定价回归 | `go test ./controller/ -count=2 -shuffle=on` | 不改无关业务代码；在干净 HEAD 用同种子复现并记为 BASELINE_EXISTING | 本工作树种子 exit 1；干净 HEAD 同种子 exit 1；干净 HEAD 默认种子 exit 0 | P1 | BASELINE_EXISTING |

## 6. 修复与验证记录

> 按 `P0 → P1 → P2` 顺序追加。每项修复必须包含：先补可复现测试、再修生产代码、再跑定向与关联门禁。

| 编号 | 修复文件 | 根因修复摘要 | 生产链路确认 | 定向命令/退出码 | 关联门禁/退出码 | 状态 |
|---|---|---|---|---|---|---|
| C-001 | `model/channel_model_pricing.go`；`service/generic_upstream_pricing.go`；`model/channel_model_pricing_test.go`；`service/generic_upstream_pricing_test.go` | 新增 `CanReplacePurchaseCost` 覆盖判据：未验证报价不得覆盖已验证或 operator 持有的采购成本 | Generic/Uter.api 自动同步 upsert 已调用该判据 | `go test ./model/ -run TestCanReplacePurchaseCostMatrix -count=1` → 0；`go test ./service/ -run TestGenericSync -count=1` → 0 | 全量门禁待执行 | FIXED |
| C-002 | `service/frozen_price_contract.go`；`service/frozen_price_contract_test.go`；`relay/relay_task.go` | `settle_failed` 纳入可复用冻结契约状态；重试不再按当前价重新定价 | task retry → `LoadFrozenTaskPriceContract` → `RestoreFrozenTaskPrice` | `go test ./service/ -run 'TestLoadFrozenTaskPriceContractMatrix\|TestFrozenContract' -count=1` → 0 | 全量门禁待执行 | FIXED |
| C-003 | `web/src/features/pricing/components/price-with-official.tsx`；`model-card.tsx`；`model-price-cell.tsx`；`lib/backend-comparison.ts`；相关测试 | 价格行折扣/溢价改为只消费统一比较 API，缺失比较结果时不显示本地推算 | 定价卡片 → comparison provider → 价格行 | `npx vitest run src/features/pricing/...` → 0；`npm run typecheck` → 0 | 全量前端门禁待执行 | FIXED |
| C-004 | `service/upstream_invoice.go`；`service/upstream_invoice_test.go`；`service/upstream_monitor_cost_verification_test.go` | 发票导入与发票头布尔不再授予服务端成本验证授权，无账户证据恒 BLOCKED | 导入 → 成本验证 → 监测报告 | `go test ./service/ -run 'TestImportUpstreamBillingInvoiceRunsCostVerification\|TestMonitorCostVerification' -count=1` → 0 | 真实账单/账户授权仍 BLOCKED | FIXED |
| C-005 | `web/src/features/channels/components/channel-pricing-panel.tsx`；`batch-pricing-persistence.test.tsx` | 预览签名改为完整配置签名，`dimension_values` 变更立即使旧预览失效 | 渠道配置编辑 → 预览 → 应用 | `npx vitest run src/features/channels/components/__tests__/batch-pricing-persistence.test.tsx` → 0 | 全量前端门禁待执行 | FIXED |
| C-006 | `model/billing_price_snapshot.go`；`relay/common/relay_info.go`；`service/text_quota.go`；`service/billing_snapshot.go`；`service/upstream_monitor_billing.go`；`service/upstream_monitor_billing_independent.go`；相关测试 | 凭证新增 `UsageSemantic` 并在结算同刻冻结；独立重算优先使用冻结语义，历史空值仅回退同请求日志，缺失语义 fail-closed；聚合语义先扣除 prompt 内嵌 cache | 结算 → 快照 → 监测独立重算/usage 归一化 | `go test ./service/ -run 'TheoreticalQuota\|FrozenUsageSemantic\|RecordBillingPriceSnapshot' -count=1` → 0 | 全量门禁待执行 | FIXED |
| C-007 | `service/frozen_price_contract.go`；`service/frozen_price_contract_test.go` | 冻结契约补齐 `UsageSemantic`、采购金额/验证/来源/版本、用户倍率并在重试恢复时写回 RelayInfo | task retry → `RestoreFrozenTaskPrice` → 新快照采购字段 | `go test ./service/ -run 'TestLoadFrozenTaskPriceContractMatrix\|TestRestoreFrozenTaskPrice' -count=1` → 0 | 全量门禁待执行 | FIXED |
| C-008/C-013 | `controller/pricing.go`；`web/src/features/pricing/lib/channel-view.ts`；相关测试 | 前后端统一：全局官方价存在时，只有已验证且同基准的渠道行才能补缺失维度 | 比较 API / 前端卡片官方价合并 | `go test ./controller/ -run TestGuardedOfficialEntry -count=1` → 0；`npx vitest run src/features/pricing/__tests__/channel-view.test.ts` → 0 | 全量门禁待执行 | FIXED |
| C-009 | `web/src/features/pricing/lib/channel-view.ts`；`web/src/features/pricing/types.ts`；`__tests__/channel-view.test.ts` | 前端补 `comparisonOfficialVerified` 同构门禁：百炼帮助中心只对阿里自有模型是官方价 | 渠道切换 → `officialEntry` → 官方价列 | `npx vitest run src/features/pricing/__tests__/channel-view.test.ts` → 0；`npm run typecheck` → 0 | 全量前端门禁待执行 | FIXED |
| C-010 | `model/channel_model_pricing.go`；`service/upstream_uterroute.go`；`service/uterapi_price_preview.go`；`service/channel_pricing_alias.go`；静态守卫与 release 测试 | review/草稿改为显式非发布写入口并拒绝销售价/采购成本；别名继承写销售价改走 `CommitAutomaticPricingVersion` 版本账本 | review 行 / 向导种子 / 别名继承 | `go test ./model/ -run TestExplicitNonPublishPricingWritersFailClosed -count=1` → 0；`go test ./service/ -run 'TestNoUnclassifiedDirectOfficialPricingWrites\|TestRedirectAliasCommitUsesReleaseLedger' -count=1` → 0；`go test ./controller/ -run TestRound2UterRouteAliasInheritanceRejectsForeignProvider -count=1` → 0 | 全量门禁待执行 | FIXED |
| C-011 | `docs-dev/pricing-remediation/PHASE-10-SPEC-CONFORMANCE-2026-12-04.md` | 第 4 节「分组倍率」「角标」从 `VERIFIED（代码层）` 改为 `PARTIALLY_VERIFIED（代码层）`，并新增第 11 节说明真实账户/官方价证据仍 BLOCKED | 文档消费者 / §16 状态裁决 | 文档一致性人工复核：现行报告仅保留一个状态真源 | 全量门禁不涉及代码 | FIXED |
| C-012 | `controller/channel_batch_pricing_config.go`；`web/.../api.ts`；`channel-pricing-panel.tsx`；前后端测试 | 专用配置保存接口拒绝空/未知 `base_price_kind`；前端缺声明归入 `UNSPECIFIED`，hydration 前禁止自动回写默认值 | 配置保存 → 批量定价 → 自动发布 | `go test ./controller/ -run TestSaveBatchPricingConfigRejectsMissingBasePriceKind -count=1` → 0；`npx vitest run src/features/channels/components/__tests__/batch-pricing-persistence.test.tsx` → 0；`npm run typecheck` → 0 | 全量门禁待执行 | FIXED |
| C-014 | `web/.../upstream-monitor/types.ts`；`upstream-monitor-report-detail.tsx`；7 个 i18n JSON；布局测试 | 前端 DTO 补 `cost_verification`，详情页渲染 outcome/reason/task_status 与三对账布尔 | 监测报告 API → 报告详情 | `npx vitest run src/features/upstream-monitor` → 0；`npm run typecheck` → 0；7 个 i18n JSON 解析通过 | 全量门禁待执行 | FIXED |
| C-015 | `web/.../hooks/use-pricing-comparison.tsx`；`lib/backend-comparison.ts` | 裁定无代码缺陷：签名覆盖 model/channel/group/pricing_version，`at` 在每次签名变更时作为同批请求的冻结时刻传入后端；`dimension` 是同一次响应的多维度输出，不是独立查询输入 | 定价页 → 统一比较 API | 源码复核：`pricingComparisonKey` 与 `getPricingComparison` 参数链 | 无 | NOT_DEFECT |
| C-016 | `model/ability.go`；`model/channel_lifecycle_test.go` | 删除零调用的旧 `ActivateChannelWithAbilities` 无条件 UPDATE 实现，并加静态守卫禁止恢复/调用 | 渠道发布只能走 CAS 版 | `go test ./model/ -run TestLegacyActivateChannelWithAbilitiesStaysRemoved -count=1` → 0；`go build ./...` → 0 | 全量门禁待执行 | FIXED |
| C-017 | `web/.../lib/comparison-shadow.ts`；`hooks/use-pricing-comparison-shadow.ts`；`backend-comparison-source.test.ts` | 固化受控过渡下线门槛：≥100 可比样本且零角标差异后删除本地影子算法；展示路径继续保持零引用 | DEV shadow → 上报 → 下线判据 | `npx vitest run src/features/pricing/__tests__/backend-comparison-source.test.ts src/features/pricing/__tests__/pricing-comparison-shadow.test.ts` → 0；`npm run typecheck` → 0 | 展示路径无改动 | NOT_DEFECT |
| C-018 | `web/src/i18n/locales/{zh-TW,fr,ru,ja,vi}.json` | 补齐 4 个既有监测详情键的本地化文案 | 报告详情 → `t()` → 语言包 | `npm run lint` → 0；7 个 JSON 解析 → 0 | 全量前端门禁 0（155 文件/1577 用例） | FIXED |
| C-019 | `web/.../hooks/use-pricing-comparison-hooks.ts`（新增）；`use-pricing-comparison.tsx`；`price-with-official.tsx`；`upstream-monitor-report-detail.tsx`；`channel-pricing-panel.tsx` | 比较 hook 拆出组件文件；ref 改为 effect 同步；嵌套三元改 if/else；hydrate 派生改 query success；不禁用规则、不改业务语义 | 定价页/渠道配置/监测详情 | `npm run lint` → 0（4 个既有 warning）；`npm run typecheck` → 0；定向 8 文件 vitest → 0 | 全量前端门禁 0（155 文件/1577 用例） | FIXED |
| C-020 | `web/src/features/pricing/components/model-card.tsx` | 恢复维度存在性判断（仅判断有无价格），折扣/溢价仍只消费后端比较结果 | `ModelCard` → 维度列 | `npx vitest run src/features/pricing/__tests__/model-cards.test.tsx` → 0（34 用例） | 全量前端门禁 0（155 文件/1577 用例） | FIXED |
| C-021 | `controller/channel_batch_pricing_config_test.go` | 保存夹具补显式 `base_price_kind`，匹配 C-012 fail-closed 契约 | save config → publish → settings | `go test ./controller/ -run TestPublishChannelDraftKeepsBatchPricingConfig -count=2 -shuffle=on` → 0 | 全量 Go 门禁见第 8 节（定价项全绿；非定价基线见 C-023/C-024） | FIXED |
| C-022 | `controller/channel_uterroute_flow_test.go` | 别名源行夹具补 `discount_ratio` 渠道报价契约，满足版本账本发布校验 | 编辑渠道 → alias release | `go test ./controller/ -run TestUterRouteEditFlow_MappingChangeMaterializesAliasPricing -count=2 -shuffle=on` → 0 | 全量 Go 门禁见第 8 节（定价项全绿；非定价基线见 C-023/C-024） | FIXED |

## 7. 当前裁决

- Phase 0：完成。
- 规范定位：完成。
- 全量审计：完成（C-001～C-024）。
- 根因修复：完成（C-001～C-014、C-016、C-018～C-022 修复；C-015/C-017 裁定为受控设计并固化说明/门槛；C-023/C-024 为外部网络与非定价基线污染，不在本轮代码范围）。
- 独立复审：完成，结论见第 8 节。
- 当前状态：`PARTIALLY_VERIFIED`；真实供应商账单/账户授权与浏览器 E2E 仍 BLOCKED，不得标记 `FULLY_VERIFIED`。

## 8. 最终 A–G 交付

### A. 全量冲突清单

共 24 条：C-001～C-014、C-016、C-018～C-022 为 `FIXED`（20 条）；C-015/C-017 为 `NOT_DEFECT`（受控设计并固化门槛）；C-023/C-024 为 `BASELINE_EXISTING`（外部网络抖动、非定价 task plugin 随机种子污染）。逐条字段、真实调用链、生产影响与状态见第 5 节。

### B. 修复清单

1. 官方价全局唯一与百炼身份门禁：`controller/pricing.go`、`web/.../channel-view.ts`、`types.ts`。
2. 写入主权与非发布语义：`model/channel_model_pricing.go`、`service/upstream_uterroute.go`、`service/uterapi_price_preview.go`、`service/channel_pricing_alias.go`、静态守卫。
3. 冻结契约与 usage 语义：`model/billing_price_snapshot.go`、`relay/common/relay_info.go`、`service/text_quota.go`、`service/billing_snapshot.go`、`service/frozen_price_contract.go`、`service/upstream_monitor_billing*.go`。
4. 自动发布版本账本：`service/channel_pricing_alias.go` 的别名继承改走 `CommitAutomaticPricingVersion`。
5. 配置 fail-closed 与逐维倍率：`controller/channel_batch_pricing_config.go`、`web/.../channel-pricing-panel.tsx`、`api.ts`。
6. 前端统一比较：`model-card.tsx`、`price-with-official.tsx`、`model-price-cell.tsx`、hook 拆分与新 `use-pricing-comparison-hooks.ts`。
7. 成本验证可见性：`web/.../upstream-monitor-report-detail.tsx`、`types.ts`、7 份语言包。
8. 历史清理与质量门禁：`model/ability.go` 删除旧无 CAS 发布函数；i18n 缺键补齐；lint 错误改为结构性修复而非禁用规则。

### C. 历史逻辑清理清单

- 删除零生产调用的无 CAS `ActivateChannelWithAbilities`，加静态守卫禁止恢复。
- review/草稿/别名继承三条直连写入改为显式非发布入口或版本账本发布，禁止未分类直连。
- 删除 `normalizeBasePriceKind` 的 basis 推断；历史缺声明只读为 `UNSPECIFIED`，新保存 fail-closed。
- 展示路径不再调用本地 `getDiscountInfo`；影子算法仅在 DEV 显式开启，固化 ≥100 可比样本且零差异后下线的门槛。
- 删除价格行本地 ratio 推算折扣/溢价，统一消费后端比较结果；同时保留“无价维度不渲染”的既有展示契约。

### D. 生产链路覆盖矩阵

| 链路 | 真实入口 → 落库/读取 → 消费者 | 代码状态 | 真实验证 |
|---|---|---|---|
| 全局官方价唯一/角标 | 定价页 → `/api/pricing/comparison` → `guardedOfficialEntryFromChannelPrice` → 卡片角标 | IMPLEMENTED / TESTED | 真实官网证据复核 BLOCKED |
| 自动同步两阶段发布 | 渠道同步 → `CommitAutomaticPricingVersion` → release/CAS → ACTIVE → 缓存失效 | IMPLEMENTED / TESTED | 真实上游账户复核 BLOCKED |
| 四类价格与倍率分层 | upsert → owner 判据 → 快照 → 计费组合入口 | IMPLEMENTED / TESTED | 真实合同/账户倍率 BLOCKED |
| 冻结契约与重试 | 结算 → 快照 → `LoadFrozenTaskPriceContract` → retry | IMPLEMENTED / TESTED | 真实资金流水复核 BLOCKED |
| 监测成本验证 | 探针 → 冻结快照 → 独立重算 → 三对账 → 报告 UI | IMPLEMENTED / TESTED | 供应商发票/余额 BLOCKED |
| 配置保存与逐维倍率 | 面板 → 专用保存接口 → settings → 预览/自动发布 | IMPLEMENTED / TESTED | 真实运营配置复核 BLOCKED |
| 专用适配器 | 百炼 / Uter.api / Uter Route / OpenAI 兼容各自入口 | IMPLEMENTED / TESTED | 真实上游报价复核 BLOCKED |
| 手动模型边界 | 模型选择 → 同步 → 价格行过滤 | IMPLEMENTED / TESTED | 真实渠道清单复核 BLOCKED |

### E. 测试证据

| 命令 | 结果 |
|---|---|
| `go test ./model/ ./service/ ./controller/ ./relay/ -count=2 -shuffle=on` | exit 1；`model` 32.956s、`relay` 8.236s 通过；`service` 命中外部 TLS 超时（C-023）；`controller` 命中 task plugin 种子污染（C-024） |
| `go test ./service/ -count=2 -shuffle=on`（复跑） | exit 0，83.112s |
| `go test ./controller/ -run 'TestPublishChannelDraftKeepsBatchPricingConfig\|TestUterRouteEditFlow_MappingChangeMaterializesAliasPricing\|...' -count=2 -shuffle=on` | exit 0，4.210s |
| 干净 HEAD 同种子复现 `./controller/ -count=2 -shuffle=1796384561479277000` | exit 1，证明 C-024 为基线污染 |
| `npm --prefix web run test -- src/features/pricing src/features/channels src/features/upstream-monitor` | exit 0，155 文件 / 1577 用例全绿 |
| `npm --prefix web run typecheck` | exit 0 |
| `npm --prefix web run lint` | exit 0（4 个既有 warning，0 error） |
| `npm --prefix web run copyright:check`、`npm --prefix web run lint:design:strict` | exit 0 |
| `npm --prefix web run build` | exit 0 |
| `go test ./model/ -run 'TestMigrationSchemaStability\|...\|TestSection14RollbackRejectsStaleActiveVersion' -count=2 -shuffle=on`（迁移/回滚演练） | exit 0，2.719s；覆盖迁移稳定性、升级/回滚、业务行保留、篡改检测、隔离库重启幂等、事务崩溃恢复与发布 CAS/回滚 |
| `go build ./...`、`go vet ./...` | exit 0 / exit 0 |
| `git diff --check`、gofmt、7 份 i18n JSON 解析 | exit 0 / 无输出 / 全部通过 |
| `./uap status`、`./uap doctor` | status：IMPLEMENTED_NOT_VERIFIED（0/598，claim_allowed=false）；doctor exit 0 |

### F. BLOCKED 清单

1. 真实供应商发票行、账户授权、余额变化：`BLOCKED: AUTHORIZATION_REQUIRED`；不得用夹具或请求布尔替代。
2. 真实浏览器 E2E：`BLOCKED: ENVIRONMENT_UNAVAILABLE`；3001 未运行，按红线不重启托管 3000/3200/6379。
3. 优特-精选全部在售模型逐模型独立核算清单：需真实账户与账单数据，未完成。
4. `controller -count=2 -shuffle=on` 随机种子污染：C-024，已在干净 HEAD 同种子复现，非本轮定价回归；未在本次授权外修改无关 task plugin 代码。
5. UAP 全量编排：`IMPLEMENTED_NOT_VERIFIED`，`claim_allowed=false`；不作为代码层 PASS 的替代证据。

### G. 最终状态

`PARTIALLY_VERIFIED`。

代码层关键链路、前后端测试、类型/规范/版权/设计/构建/静态检查均已真实执行；定价相关门禁全绿。因真实账单与账户授权、浏览器 E2E、逐模型独立核算仍未闭合，且 UAP 明确 `claim_allowed=false`，**不得**按方案 §16 宣称 `FULLY_VERIFIED` 或治理完成。
