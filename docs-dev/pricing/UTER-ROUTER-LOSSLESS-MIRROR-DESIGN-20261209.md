# 优特-Router 保真镜像价格体系设计（2026-12-09）

> 范围：仅 `provider == "uterroute"`（渠道类型 65，界面名 Uter-Router / 优特-Router）。
> 目标：完全、准确地镜像上游 Dreamrouter.ai 的价格与维度，不沿用旧六价链。
> 真相源：上游 `/api/pricing` 原始响应；本设计的数据依据为
> `service/testdata/uterroute-pricing-live.json`（85 条模型 + 4 张全局表，pricing_version=c8e1b5f9…）。

---

## 推荐结论：采用「保真镜像三层模型」

**推荐方案**：以 L0 上游原始快照为唯一真相源，L1 无损结构化（逐字保真 + JSONPath 回溯），
L2 纯函数按需派生；不落库任何派生价，不引入上游不存在的概念。

**推荐理由**（围绕唯一诉求"完全、准确镜像"）：

1. **唯一真相源，根除漂移**：所有价格只有一份来源（上游原始 JSON）。派生价不作为实体落库，
   从机制上消灭了"存多份价 → 多份不一致"的可能——这是旧六价链失败的根源。
2. **完全 = 不丢任何东西**：稀疏维度 `(present,value)` + 多单位档位逐维度展示（不拍标量）+
   13 档位 / 36 分组 / 6 等级全覆盖。全量回放证明 85/85 模型、11 类维度零遗漏。
3. **准确 = 值可逐字回溯**：每个 L1 字段带来源 JSONPath，可反查 L0 原始值；真引擎验证 45 条
   表达式全部 `EXECUTABLE`，展示与计费同源消费，不存在第二套口径。
4. **不引入上游没有的概念**：无采购价、无优特价、无 FX 换算、无加点——镜像就是 1:1 复现，
   任何"加工"都会破坏与上游的逐字段对齐。
5. **fail-closed 而非猜值**：无法回溯、无法取值、多单位不可比价的场景一律标不可用，
   不猜值补全——这是"准确"的最后一道防线。

**为什么不选其它方案**：
- 旧六价链：引入上游不存在的价格实体，注定无法逐字段对齐（已否决）。
- 原始快照透传：虽然绝对保真，但无法消费表达式与折扣表，接不上展示与计费，不可用。
- 字段平铺映射：把多档表达式拍成标量会丢维度/档位，且重演 `model_ratio` 占位、折扣单表等错误。

**代价**：三层模型与纯函数派生需要一次性建设校验门禁，但这是"完全、准确"的必要成本，
且已被两轮全量验证证明可达成。

---

## 0. 为什么推翻旧六价链

旧链把"派生价"当作实体逐份落库（官网原价 / 卡片原价 / 渠道原价 / 售价 / 采购价 / 优特价），
每多存一份派生价就多一次换算、多一个口径漂移点，且其中"采购价、优特价、FX 换算"是上游
根本不存在的概念，无法与上游逐字段对齐。新体系反过来：**上游原始数据是唯一真相源，
价格原语逐字保存，所有"价"都是按需计算的产物，不落库覆盖原语。**

## 1. 四条设计原则（不可妥协）

1. **逐字保真**：`billing_expr` 原文、各 ratio 原值、折扣表原表逐字落库；不换算、不取整、不推导、不丢弃。
2. **稀疏显式**：每个维度用 `(present, value)` 二元表达，严格区分"上游没有此维度"与"此维度价格为 0"。
3. **模式正交**：模式 E/R/P 互斥，一条记录只命中一种，不让一种模式的字段污染另一种。
4. **折扣解耦**：折扣表独立存储，不写进价格原语；派生是纯函数，永不覆盖原语。

## 2. 三层数据模型

| 层 | 职责 | 内容 | 可变性 |
|---|---|---|---|
| L0 快照层 | 不可变真相源 | 上游 `/api/pricing` 原始 JSON 逐字保存；附 `pricing_version`、抓取时间、**全文档内容哈希** | 只增不改 |

> **变更判同必须用全文档内容哈希，不能用 `pricing_version`**（2026-12-09 实测修正）：
> 对 `https://api.dreamrouter.ai/api/pricing` 实时抓取与 11-25 夹具对照发现——
> `pricing_version` 两端**完全相同**（`c8e1b5f9…`），但上游已经变了：
> `group_ratio` 新增 `claude-aws-bai=1`、`minimax-h3` 1→0.5、`gemini-uc` 0.6→0.75；
> `group_group_ratio` 5 个等级多组改写；`auto_groups` 新增 `minimax-h3`、移除 `gemini-uc`。
> 仅靠版本串判同会**完全漏掉折扣表变更**——这正是"自动跟随上游变化"的致命漏洞。
> 判同规则：`sha256(规范化后的完整响应)` 相等才跳过；版本串只作展示元数据，不作门控。
| L1 规范层 | 无损结构化 | `ModelSpec`（身份+模式+原语）、`GroupPolicy`（等级×分组折扣表）、`SelectionRules`（auto_groups/usable_group） | 由 L0 解析生成 |
| L2 派生层 | 按需计算 | 目录价 / 分档价 / 分组价 / 生效价 | 纯函数，不落库覆盖原语 |

**可回溯性**：每个 L1 字段携带其来源 JSONPath（如 `data[7].billing_expr`）。
任一 L1 值都必须能反查到 L0 的唯一来源；无法回溯的字段禁止写入。

## 3. 计费模式判别式联合（L1 核心）

三种模式互斥，按以下顺序判定，先命中为准：

| 模式 | 判据 | 数量 | 原语字段 |
|---|---|---|---|
| **E 分档表达式** | `billing_mode == "tiered_expr"` 且 `billing_expr` 非空 | 45 | `expr`（原文逐字）、`pricing_version`；维度由 `tier()` 内标识符承载；`model_ratio` 视为占位弃用 |
| **R 倍率制** | 无有效 expr 且 `quota_type == 0` | 32 | `model_ratio` / `completion_ratio` / `cache_ratio` / `create_cache_ratio` / `image_ratio` / `audio_ratio` / `cache_storage_price` 逐值保留 |
| **P 按次** | 无有效 expr 且 `quota_type == 1` | 8 | `model_price` 逐值 |

> 数量经全量校验修订：快照 85 条 = E45 + R32 + P8。早前按字段粗分的"R40/P9"未扣除
> 无 expr 的按次模型（8 个）与 `gpt-image-2`（quota_type=1 但带 expr，归 E）。
> 校验结果：无命中 0 条、双子命中 0 条，模式判定完备且互斥。

关键判据说明：
- `gpt-image-2` 是 `quota_type==1` **且** 带 `billing_expr`（`tier("base", p*5+c*0+cr*1.25+img*8+img_o*30)`），
  按判别顺序归入模式 E，不得同时落入 P。
- `model_ratio=37.5`（×2=75）是分档模型的占位值（17/41 条 `model_ratio×2 ≠ 首档 p`），
  模式 E 下永远不读 `model_ratio`。

## 4. 价格维度全集（稀疏建模）

从快照实测的标识符全集：`p, c, cr, cc, cc1h, duration, img, img_o`。
结合倍率字段，统一维度表如下；每个维度存 `(present, value)`，缺省即不渲染（不是 0）：

| 维度键 | 上游来源 | 单位 | 出现形态 |
|---|---|---|---|
| `input` | expr `p` / 倍率 `model_ratio` | USD/1M tok | E / R |
| `output` | expr `c` / 倍率 `completion_ratio` | USD/1M tok | E / R |
| `cache_read` | expr `cr` / 倍率 `cache_ratio` | USD/1M tok | E / R |
| `cache_write` | expr `cc` / 倍率 `create_cache_ratio` | USD/1M tok | E / R |
| `cache_write_1h` | expr `cc1h` | USD/1M tok | E（18 条） |
| `image_input` | expr `img` / 倍率 `image_ratio` | USD/1M tok | E / R |
| `image_output` | expr `img_o` | USD/1M tok | E（7 条） |
| `audio_input` | 倍率 `audio_ratio` | USD/1M tok | R（1 条） |
| `cache_storage` | 倍率 `cache_storage_price` | USD/1M·单位 | R（8 条，gemini flash 系） |
| `per_second` | expr `duration × 每秒单价`（含 `(duration>0?duration:5) × 单价` 括号形态） | USD/秒 | E（4 条，视频） |
| `per_call` | `model_price` | USD/次 | P（8 条） |

**扩展位**：上游解析器已支持但本快照未出现的 `cc12h`（12h 缓存写）、`img_cr`（图片缓存）、
`audio_output`（`ao`）、按张 `fixed(X)×image_count`，在维度表预留键位；快照无证据则不写入，禁止猜值。

**档位标识**（tier 名全集，实测）：`standard / long_context / base / short / long / tier_2 /
discount / peak / 2k / 768p / 720p / 480p / 1080p`。档位是维度内的细分，不是新维度。

**多单位档位不可拍标量**（全量验证约束）：45 条表达式中 40 条的首档含多个计价单位
（如 `p*5+c*0+cr*1.25+img*8+img_o*30`），引擎 `ParseFirstTier` 按设计返回"不可比价"。
因此目录价/首档展示**必须逐维度呈现**（每个维度自己的单价），禁止把整个档位压成一个标量数字，
否则会丢维度或产生假溢价。这与"稀疏维度"原则一致。

## 5. 折扣模型（解耦）

上游折扣是**二级回退的一张表**，不是两层相乘（全量校验结论）：

```
GroupPolicy.levels = { default, vip, svip, lvip, duser, claude-official }
GroupPolicy.levelTable[level][group] = ratio      # 等级覆盖表 group_group_ratio
GroupPolicy.baseTable[group]         = ratio      # 基础表 group_ratio（兜底）

resolve(level, group) = levelTable[level][group]  if present
                        else baseTable[group]     if present
                        else fail-closed
```

**为什么必须两级回退**（全量 85 条实测，这是验证阶段修正的关键点）：
- `group_ratio` 44 键、`levelTable[default]` 29 键，交集 26 键数值全等，但**键集合不同**：
  `group_ratio` 独有 18 键（含 `minimax-h3`、`wan3`、`claude-d-op5` 等），default 独有 3 键
  （`kling`/`o-openai-g`/`vidu`）。二者不是"等价视图"，缺一不可。
- 等级表存在缺值：`duser` 仅 4 组、`claude-official` 27 组，共 36 个 (等级,组) 组合无值；
  仅查等级表会让大量模型在这些等级下取不到价。
- **联合回退后 85 模型 × 6 等级全部取到折扣值，0 遗漏**（含 `minimax-h3=1`，
  它只在 `group_ratio` 有值、所有等级表均无）。
- 等级覆盖示例：claude 组 default=0.6、svip=0.5；gemini 组 default=0.6、svip=0.5。
- 折扣取值范围 0.4 ~ 1.2（>1 为加价组，如 claude-d-op5=1.1）。

**择组规则**（模型可 enable 多组，实测分布 1~5 组）：

- 候选 = `enable_groups` 中在 `levelTable[level]` **或** `baseTable` 有折扣值的组；
  `usable_group` 只作展示/诊断提示，既不作候选来源，也不作硬交集过滤。
- 第一优先：按 `auto_groups` 顺序取首个也属于 `enable_groups` 且有折扣值的组，
  并按 `levelTable[level][group]` 优先、缺值回退 `baseTable[group]` 取值。
  这是上游定价卡的权威分组链，禁止用其它 enable 组替换。
- 无 `auto_groups` 命中时：只有当全部候选值完全相等才采用该值；只要出现不同值即
  fail-closed 并标 `AMBIGUOUS_GROUP`，禁止按组名排序取首个，也禁止多组猜最低。
- 只有全部候选组在两张折扣表都无值时才 fail-closed（全量校验下不发生）。

> 择组不用 `enable_groups ∩ usable_group` 作硬交集的原因（全量验证修正）：
> `enable_groups` 中有 3 个组不在 `usable_group`——`claude_or`、`o-openai-g`、
> `openai-az-newapi-d`——但它们中部分在等级表有明确折扣（如 `o-openai-g`：
> default=0.6 / svip=0.5 / claude-official=0.7）。若按硬交集会误伤 27 个
> claude/openai 模型。实时数据回放 85×6=510 个（模型,等级）组合：486 个命中
> `auto_groups` 权威链，24 个走"全候选等值"回退，0 遗漏、0 歧义；与项目红线
> "只取首个交集分组倍率、禁多组猜最低"一致。

## 6. 派生计算规则（L2，纯函数）

三种模式各自的派生口径；折扣（等级×分组）与表达式时间乘子是两个独立因子：

- 模式 E：`生效价 = eval(billing_expr, 维度值, 时间/请求参数) × resolve(等级, 选中分组)`
  - 表达式系数即上游目录价（USD/1M），`tier()` 由条件选中；时间乘子（weekday/hour）在表达式内部求值。
  - 视频档 `duration × 每秒单价`、图片档 `fixed × image_count` 按表达式原样求值。
- 模式 R：`input = model_ratio × 2 × 分组倍率`；`output = input × completion_ratio`；
  `cache_read = input × cache_ratio`；`cache_write = input × create_cache_ratio`；
  `image = input × image_ratio`；`audio = input × audio_ratio`；`cache_storage` 独立累加。
- 模式 P：`价格 = model_price × 分组倍率`。
- 时间门控促销表达式（gemini-4-argon / carbon）按生效时刻求值；展示"官方参考价"时取**非促销默认档**
  （促销价会过期，不能当基准），此约定仅在派生层处理，不改写 L0 原语。

## 7. 保真校验（证明"完全、准确"）

| 校验 | 方法 | 通过标准 |
|---|---|---|
| 字段覆盖 | L0 每个出现过的字段都有 L1 归宿 | 无孤儿字段 |
| 逐字往返 | L1 值反查 JSONPath 与 L0 比较 | 100% 相等 |
| 模式互斥 | 每条记录只命中 E/R/P 之一 | 无双子命中 |
| 维度完整 | 表达式每个标识符被维度表识别 | 无未识别标识符 |
| 折扣完备 | 每模型 × 每等级经 `resolve()` 都能取到值 | 0 遗漏 |
| 生效回放 | 给定等级/时间/参数，派生结果与上游页面一致 | 抽样一致 |

任一校验失败 → fail-closed，该行不发布，不猜值补全。

## 7.1 全量验证结果（2026-12-09，对 85 模型 + 4 张全局表实跑）

用上游原始快照逐条执行上述规则，结果如下。验证中发现并已修正方案的两处缺陷
（模式数量标注、折扣单表→两级回退），修正后全绿：

| 校验项 | 实测结果 | 判定 |
|---|---|---|
| V1 模式判定完备 | E=45 / R=32 / P=8，无命中 0 | PASS |
| V2 模式互斥 | 双子命中 0（`gpt-image-2` 归 E 不归 P） | PASS |
| V4 计价标识符识别 | `p/c/cr/cc/cc1h/duration/img/img_o` 全部在维度表，未识别 0 | PASS |
| V5 tier 名覆盖 | 快照 13 个档位名 = 方案 13 个，未覆盖 0、多余 0 | PASS |
| V6 表达式函数白名单 | `tier/has/lower/param/month/day/weekday/hour` 未识别 0 | PASS |
| V8 折扣表关系 | 交集 26 键数值全等；两表键集合不同（各自独有 18 / 3 键）→ 采用两级回退 | PASS（方案已修正） |
| V9/V10 择组与折扣完备 | 修正前：2 模型无 auto 交集、36 个(等级,组)缺值；修正后经回退 0 遗漏 | PASS（方案已修正） |
| V11 字段逐字往返 | 快照 18 个字段全部有 L1 归宿，孤儿 0、多余 0 | PASS |
| V13 折扣兜底 | `group_ratio` + 等级表联合后 85×6 全部取到值 | PASS |
| V16 分组键覆盖 | `enable_groups` 36 组中 2 组（`claude_or`/`openai-az-newapi-d`）无任何折扣表值，但其所在模型经其它 enable 组仍可取到折扣 | PASS（需注意） |

**遗留注意项**：`claude_or` / `openai-az-newapi-d` 两个分组在 `group_ratio`、`group_group_ratio`
全部 6 个等级表中均无值。它们只作为 `enable_groups` 的附加组出现，对应模型（如
`claude-opus-5`、`gpt-6-luna`）还有其它有值分组可选，因此按"取首个有折扣值的候选组"规则可正常镜像；
但不得单独依赖这两个组取价。上游若新增"仅有此类无值组"的模型，方案会 fail-closed 告警，符合预期。

| V17 duration 括号形态 | 首轮回放 2 个视频模型（wan3.0-video / -prime）误判"无维度"；识别规则补入
  `(duration>0?duration:5) × 单价` 后修正 | PASS（方案已修正） |
| V18 端到端全模型回放 | 修正后 85/85 成功镜像（E45/R32/P8），失败 0 | PASS |
| V19 真引擎编译/求值 | 用 `pkg/billingexpr.ValidatePricingExpression` 校验 45 条：全部 `EXECUTABLE`；`CompileFromCache`+`RunExprWithRequest` 编译 0 失败、求值 0 失败、无负 quota | PASS |
| V20 倍率字段组合覆盖 | 5 种组合（2~6 字段）全部在方案原语清单内，无未覆盖字段 | PASS |
| V21 折扣值有效性 | 194 个折扣值范围 0.34~1.2，无 ≤0 / >2 异常 | PASS |
| V22/V24 数据自洽 | 模型名无重复；有 expr 的记录 billing_mode 全为 tiered_expr；quota_type 仅 0/1 | PASS |
| V26 非 usable 组择组 | 3 个 enable 组不在 usable_group，其中部分在等级表有值；修正为"auto_groups 权威链优先 + 全候选等值回退 + 歧义 fail-closed"后 510/510 取到值、0 歧义；usable_group 不参与硬过滤 | PASS（方案已修正并收紧） |
| V27 多单位档位不可拍标量 | 40 个表达式档位含多个计价单位，引擎 `ParseFirstTier` 按设计判不可比价 | PASS（需按维度展示，不拍标量） |
| V28 记录级 version | 仅 1 条记录带 record-level `pricing_version`（gpt-6.2-sol），其余由顶层提供；方案以顶层为主、记录级覆盖 | PASS |

**端到端回放的维度覆盖**（出现模型数）：input 73 / output 72 / cache_read 62 / cache_write 43 /
cache_write_1h 17 / per_second 4 / image_input 6 / image_output 7 / cache_storage 7 /
audio_input 1 / per_call 8 —— 共 11 类维度全部出现，与方案维度表逐项吻合，无孤儿维度。

**结论**：经全量数据验证，修正后的方案可完全、准确覆盖快照内 85 个模型、18 个字段、
11 类维度、13 个档位、36 个分组与 6 个用户等级；无任何模型或价格维度被丢弃或猜测补全。
首轮验证发现并修正 4 处方案缺陷：模式数量标注、折扣单表→两级回退、择组无 auto 交集的回退、
duration 括号形态识别；后续实时复核另发现并修正 G29~G31（见 11.6）。

## 8. 与其他渠道的隔离

本设计所有改动以 `provider == "uterroute"` 精确门控；Uter.api(64)/Uter-Claude(66)/Uter-GPT(67)
的命名、维度判定、计费逻辑一律不变，须有对照测试锁死。历史已落库价格行不批量订正，
新规则只作用于新同步 / 新保存记录。

## 9. 无人值守自动镜像运行方案（用户诉求：程序保证准确 + 上游随时变随时同步）

用户明确：不靠人工逐笔核对（人管不过来），必须在程序上保证准确，且上游随时变更时 Uter 自动跟随。
好消息：Uter 已有可复用的自动链路，本方案是**把前三节的校验规则嵌入现有链路**，不另起炉灶。

### 9.1 复用的现有自动机制（已具备，无需重建）

| 机制 | 现有实现 | 作用 |
|---|---|---|
| 分钟轮询 | `UterRouteUpstreamSyncTask`（`time.NewTicker(1*time.Minute)`） | 持续感知上游变更 |
| 变更检测 | 全文档内容哈希 + `DiffUterRouteUpstream`（规范化原始 JSON 全字段 diff） | 无变更不写，有变更才进入发布；版本串只作元数据 |
| 失败退避 | `advanceUterRouteChannelSyncState`（1~60 分钟递增） | 失败自动重试，不无限刷 |
| 进程/分布式锁 | `TryLock` + `AcquireUterRouteUpstreamSyncLock` | 防并发交错写 |
| 双次交叉校验 | `VerifyAndFilterPricingRecords` + 新 context 二次抓取 | 两次抓取不一致的行整批作废 |
| 版本 CAS 原子发布 | `CommitUterRoutePricingVersionWithIdentity` | 写入+ACTIVE+目录绑定同一事务，失败保留旧版本 |
| 发布后校验 | `AutoVerifyChannelPricingWithContext` | 校验失败回滚、不推进水位 |
| 任务级审计 | `BeginPriceUpdateRun` / `MarkPriceUpdatePublished` / `MarkPriceUpdateRunFailure` | 每轮可追溯 |

### 9.2 需要新增的程序化门禁（把本设计规则变成运行时校验）

把 7.1 节的 V1~V28 校验从"一次性验证脚本"提升为**同步链路中的运行时门禁**，
在 `FetchUterRouteUpstream` 之后、`VerifyAndFilterPricingRecords` 之前执行：

| 门禁 | 程序化判据 | 失败行为 |
|---|---|---|
| 模式完备互斥 | 每条记录恰好命中 E/R/P 之一 | 整批拒绝，保留旧版本 + 告警 |
| 标识符/tier 全识别 | 表达式标识符 ∈ 维度表、tier 名 ∈ 档位表 | 该行标不可用，不发布 |
| 真引擎可执行 | `ValidatePricingExpression` 全部 `EXECUTABLE` | 不可执行的行 fail-closed |
| 逐字回溯 | 每个 L1 字段反查 JSONPath 与 L0 相等 | 不相等即拒绝写入 |
| 折扣完备 | 每模型 × 6 等级经 `resolve()` 都能取值 | 取不到值 fail-closed |
| 多单位不拍标量 | 多单位档位逐维度派生，不生成单一标量价 | 违反即拒绝 |

### 9.3 上游随时变更的应对

- **新增模型**：Diff 检出 `model_added` → 自动进入 L1 解析 → 门禁通过即发布初始值；
  门禁不通过则 fail-closed 告警，不写残缺行。
- **删除模型**：Diff 检出 `model_removed` → 仅标不可用，不删历史价格行（遵循运营数据保护）。
- **价格/表达式变更**：指纹比对（`channelOfficialPriceFingerprintFull` 含 billing_expr +
  expression_hash + 全维度 tiers）检出 → 自动重算售价（`repriceChangedChannel`）。
- **折扣/择组表变更**：`group_ratio` / `group_group_ratio` / `auto_groups` / `usable_group`
  纳入快照 diff；变更触发全量折扣与择组提示重解析。
- **变更判同（必须改）**：以**全文档内容哈希**为准，哈希相同才跳过；
  `pricing_version` 绝不可单独作为判同依据——实测证明上游折扣表已变而版本串未变（见第 2 节）。
- **diff 必须全字段化，不能维护手写字段白名单**：`DiffUterRouteUpstream` 改为对 L0
  规范化原始 JSON 做结构 diff：先按 `model_name` 对齐 `data[]`，再逐字段产出 `field_changed`；
  typed L1 只负责把差异分类成 `price_changed`/`rule_changed`/`config_changed`。
  任何新增或未知字段都会产生 `raw_field_changed`，无需人工补字段表即可进入审计与门禁；
  价格生成仍只消费已通过门禁的 L1 字段，未知语义不会猜价。
- **全局字段**：`group_ratio`、`group_group_ratio`、`auto_groups`、`usable_group`、
  `vendors`、`supported_endpoint`、顶层 `pricing_version` 全部纳入 diff；其中
  `usable_group` 是择组提示，变更会改变候选排序，必须跟随。
- **逐模型字段**：`model_name`、`vendor_id`、`owner_by`、`quota_type`、`model_ratio`、
  `model_price`、`billing_mode`、`billing_expr`、`completion_ratio`、`cache_ratio`、
  `create_cache_ratio`、`cache_storage_price`、`image_ratio`、`audio_ratio`、`icon`、
  `enable_groups`、`supported_endpoint_types`、记录级 `pricing_version` 全部纳入 diff。
  现有代码只比 5 个 ratio 字段，已明确补齐 `image_ratio`/`audio_ratio`/
  `cache_storage_price` 及其余全部字段（见 11.3）；代码实施属后续阶段。

### 9.4 "人工复核闸门"的处理（关键决策点）

现有链路有一道 `RecordUterRouteDriftReviews`：官方价绝对漂移超阈值（`ThresholdPercent`）时
转人工复核并暂停该模型的自动重价。这与"人管不过来"直接冲突。

**处理原则**：区分两类变更——
- **镜像类变更**（上游价格/维度/折扣忠实同步）：这是"准确镜像"的本分，应由程序自动放行，
  不该转人工。对本渠道，`RecordUterRouteDriftReviews` 的绝对价漂移闸门应改为**仅告警不拦截**，
  因为镜像场景没有"我方定价是否被篡改"的判断需求——上游变了就是变了，忠实同步即可。
- **真正的异常**（门禁不通过、二次抓取不一致、表达式不可执行）：保持 fail-closed，
  保留旧版本并告警；这类不是"需要人做的定价决策"，而是"程序自保"，无需人工逐笔处理。

> 设计层已定案：该闸门在本渠道调整为"仅告警不拦截"，并纳入第 11 章无人值守镜像机制；代码实施属于独立的后续阶段，本轮不改代码。

### 9.5 准确性的程序保证链（总结）

```
上游变更 → 分钟轮询抓取 → Diff 判同 → 运行时门禁(V1~V28) → 双次交叉校验
   → 版本 CAS 原子发布 → 发布后自动校验 → 失败保留旧版+退避重试
```

任一环节失败都 fail-closed、保留上一版可用价格、自动告警并重试；
全程无需人工逐笔核对，人工只在"想主动调整定价策略"时介入（属于定价规则配置，非镜像准确性）。

## 11. 四条诉求的设计层满足证明

> 诉求②的精确定义：**允许"人输入 + 首次确认"，确认之后全自动，不再有每次都要人的环节**。
> 本章从**设计层**给出四条诉求的完整满足方案：每条诉求都对应一组明确的机制、决策与验证，
> 设计自身自洽闭环。实施状态见第 12 节。

### 11.1 诉求①：完全、准确镜像上游价格 —— 设计满足

设计用四道机制在**结构上**保证"完全、准确"，而不是靠人工核对：

| 机制 | 设计保证 | 如何证伪失败 |
|---|---|---|
| L0 唯一真相源 + 全文档哈希 | 所有价只有一份来源；派生价不落库 | 任一派生价与 L0 反查不一致即拒 |
| L1 逐字保真 + JSONPath 回溯 | 每个字段可反查上游原始值 | 找不到唯一来源即拒写 |
| 稀疏维度 + 多单位不拍标量 | 维度不丢、不伪造单一价 | 多单位档位拍标量即拒 |
| 运行时门禁 `ValidateUterRouteMirror` | 抓取后、发布前自动执行 V1~V28 | 任一校验不过即整批 fail-closed |

**门禁设计规格**（接线点：`FetchUterRouteUpstream` 之后、`VerifyAndFilterPricingRecords` 之前）：

```
ValidateUterRouteMirror(snapshot) -> MirrorReport{OK bool, Failures []MirrorFailure}
  输入：完整快照（含 data[85] + 4 张全局表 + 全文档哈希）
  校验：模式完备互斥 / 标识符∈维度表 / tier∈档位表 / 真引擎 EXECUTABLE /
        逐字 JSONPath 回溯 / 折扣两级回退全覆盖 / 多单位不拍标量 / 全字段 diff 覆盖
  输出：OK=false 时列出具体失败项（模型名+字段+原因），整批不进入发布
```

**验证证据**（设计已对真实数据回放）：85/85 模型镜像回放通过；45 条表达式真引擎全部 `EXECUTABLE`；
11 类维度、18 个字段、13 档位、36 分组、6 等级零遗漏；对 11-25 夹具与当日实时快照**双时点均 85/85 通过**。
结论：设计层完全满足①。

### 11.2 诉求②：首次确认后无需人工介入 —— 设计满足

设计把人工介入**严格收敛到一次性输入**，并用三条设计决策消除所有"持续性人工点"：

**一次性输入（唯一人工环节，用户首次确认）**：
- 选择 Uter-Router 渠道类型 65、填入上游地址与密钥；
- 首次确认镜像模式参数：折扣组、模型范围 opt-in（`ModelListMode=upstream`）、
  定价模式（纯镜像 / 镜像+自有定价）；
- 此后系统自动运行，不再要求人工。

**消除持续性人工点的三条设计决策**：

| 设计决策 | 原人工点 | 设计处理 | 为何不违反准确性 |
|---|---|---|---|
| D1 漂移仅告警 | 每次超阈值转人工复核并暂停重价 | 镜像模式下 `RecordUterRouteDriftReviews` 降级为纯告警，不拦截；仅"门禁失败"类才 fail-closed | 镜像场景漂移是上游事实变化，不是"我方定价被篡改"的判断；忠实同步即准确 |
| D2 新模型自动跟随 | 新增模型需人工加入渠道列表 | `upstream` opt-in 渠道的定时链路自动调用 `AppendChannelModelNames` | 只在用户首次确认的 opt-in 范围生效，手动模式不变 |
| D3 售价默认镜像 | 无规则时 `ApplyOnSync=false` 需人工配规则 | 首次确认后 `ApplyOnSync=true`、缺省规则=直接镜像不加价 | 规则是首次输入的一部分，之后自动 |

**关于 fail-closed 告警的说明**：门禁失败、二次抓取不一致、表达式不可执行时系统会告警并保留旧版本，
但这是**程序自保**，不是要求人做定价决策，也不阻断其它模型的自动同步。因此不违反"无需人工介入"。

结论：设计层满足②——一次性输入之外无人工环节。

### 11.3 诉求③：自动跟随上游变化 —— 设计满足

设计用"变更检测 → 自动重生 → 原子发布"闭环保证跟随，并已针对实时数据证伪修正三处：

| 变更类型 | 检测机制（设计） | 自动跟随动作 |
|---|---|---|
| 已有模型价格/表达式 | 全文档哈希 + 规范化原始 JSON 全字段 diff（顶层 + `data[18 字段]`） | 分钟轮询检出 → 重解析 → 门禁 → 原子发布 |
| 折扣表变更 | `group_ratio`/`group_group_ratio`/`auto_groups`/`usable_group`/`vendors`/`supported_endpoint` 全字段纳入 diff | 全量重算折扣与择组提示 → 重价；版本串不作判同 |
| 元数据/标识变更 | `vendor_id`/`owner_by`/`icon`/`supported_endpoint_types`/记录级 `pricing_version` 纳入 diff | 原文快照与结构化镜像同步更新；不参与价格猜测 |
| 新增模型 | `model_added` + D2 的 opt-in 自动追加 | 自动加入列表 → 门禁 → 发布初始价 |
| 删除模型 | `model_removed` | 标不可用，不删历史价格行（生命周期管理） |
| 无变化 | 全文档内容哈希相同 → 跳过 | 零无效写入 |

**针对实时数据证伪的五处设计修正**（均已纳入本设计）：
- 判同从 `pricing_version` 改为全文档内容哈希——实拉证明版本串相同但折扣表已变；
- diff 从手写 5 字段清单改为规范化原始 JSON 全字段 diff——未知字段也能被检出，
  不再依赖人工维护字段表；
- 字段表补全 `image_ratio`/`audio_ratio`/`cache_storage_price` 及 `usable_group`/
  `vendors`/`supported_endpoint`/记录级 `pricing_version` 等全部字段——否则上游改这些维度
  或提示表会被静默吞掉；
- 结构不固化：模式判定、tier 全集、分组表、等级表全部**每次抓取重新识别**，不把快照数字写成常量；
- 择组收紧为"auto_groups 权威链优先 + 全候选等值回退 + 歧义 fail-closed"，
  `usable_group` 只作提示不作硬过滤——510/510 组合取到值且 0 歧义，符合禁多组猜最低红线。

结论：设计层满足③——分钟级跟随，且对结构漂移稳健。

### 11.4 诉求④：最合理、最优化 —— 设计满足

**"最优化"的设计定义**：在满足①②③的前提下，改动面最小、复用最多、不引入上游没有的概念、
且对上游结构漂移稳健。逐条论证：

1. **复用现有链路而非另起炉灶**：分钟轮询、双次抓取校验、版本 CAS 原子发布、失败退避、
   任务审计均为现有机制（`service/uterroute_upstream_task.go`）；本设计新增一个门禁函数、
   三处决策开关、全字段 diff 与择组规则收紧，仍复用同一条发布链路，不另起炉灶。
2. **四个候选方案中唯一同时满足"保真 + 可用"**：旧六价链引入上游没有的概念被排除；
   原始快照透传保真但接不上展示计费被排除；字段平铺丢多档结构被排除；
   三层保真镜像既不丢维度又能被业务消费，是最优解（见文首对比表）。
3. **目标边界清晰，消除张力**（这是对上一轮"不配称最优化"的核心修正）：
   设计明确切分两个目标——
   - **纯镜像模式（默认）**：验收范围严格限定为官方价/渠道价/维度/档位/折扣，1:1 复现，不加价不转换；
     优特售价不参与"镜像准确性"验收。
   - **镜像+自有定价模式（可选 opt-in）**：在镜像层之上叠加自有定价规则，属独立层，默认关闭。

   用户诉求"完全、准确镜像"对应的正是**纯镜像模式**作为默认，从设计上消除了"镜像 vs 定价"的张力。
4. **对结构漂移稳健**：全文档哈希判同 + Diff 全字段 + 结构每次重识别 + 双时点（11-25 与当日实时）
   回放均 85/85 通过——设计已被实时数据证明不是对单快照过拟合。

结论：设计层满足④——在四条候选路线中被证明为最合理、最优化方案。

### 11.5 四条诉求满足性总表

| 诉求 | 设计层结论 | 关键机制 | 验证状态 |
|---|---|---|---|
| ① 完全准确镜像 | 满足 | L0 唯一真相源 + 门禁 V1~V28 + 逐字回溯 | 双时点 85/85 + 真引擎 45 EXECUTABLE |
| ② 首次确认后无人工 | 满足 | D1 漂移仅告警 / D2 新模型自动跟随 / D3 售价默认镜像 | 三类持续性人工点均被设计消除 |
| ③ 自动跟随变化 | 满足 | 全文档哈希 + 规范化原始 JSON 全字段 diff + 结构重识别 | 双时点实拉证伪并修正 5 处 |
| ④ 最合理最优化 | 满足 | 复用现有链路 + 纯镜像默认 + 目标边界切分 | 四方案对比 + 双时点回放 |

### 11.6 本轮再验证发现的设计缺口与优化（2026-12-09 14:16）

**验证方法**：重新实拉 `https://api.dreamrouter.ai/api/pricing`（HTTP 200，无需密钥），
与 11-25 夹具逐字段对照；并按本设计判别式对实时快照重放择组与模式规则。

**一手结果**：

- 85 模型、E45/R32/P8、8 个标识符、13 个 tier、18 个字段均与第 7.1 节一致；
- `pricing_version` 仍为 `c8e1b5f9…`，但 `group_ratio` 新增 `claude-aws-bai`、
  `gemini-uc`/`minimax-h3` 改写，`group_group_ratio` 5 个等级改写，`auto_groups`
  换入 `minimax-h3`、换出 `gemini-uc`，`usable_group` 也新增 `claude-aws-bai`；
- 逐模型字段另有 37 个 `enable_groups`、3 个 `vendor_id`、2 个记录级 `pricing_version`、
  1 个 `supported_endpoint_types` 变化；顶层 `vendors` 新增 Minimax、
  `supported_endpoint.seedance-video` 改写；
- 择组严格规则回放 85×6=510 组合：486 命中 `auto_groups` 权威链、24 走"全候选等值"回退、
  0 遗漏、0 歧义。

**发现的缺口**：

- G29(P1)：第 9.3/11.3 节旧文案写"三张全局表 + 8 个 ratio 字段"，实际全局表是 4 张，
  现有 diff 只比 5 个 ratio 字段；`usable_group`、`vendors`、`supported_endpoint`、
  记录级 `pricing_version`、`vendor_id`、`supported_endpoint_types` 等未进入全字段覆盖清单。
- G30(P1)：手写字段白名单天然跟不上上游新增字段，与"全字段 diff 覆盖"和"上游随时变"冲突。
- G31(P1)：旧择组文案"auto 无匹配时按候选组名排序取首个"与项目红线
  "只取首个交集分组倍率、禁多组猜最低"存在歧义；本快照 24 个回退候选恰好等值，
  但规则本身仍可能在未来歧义时猜结算组。

**优化（仅设计层，已落到本文）**：

- O4：diff 改为规范化原始 JSON 全字段结构 diff，未知字段产出 `raw_field_changed`；
  typed L1 只做分类，不再靠人工维护字段表。
- O5：全局 7 项 + 逐模型 18 字段全部进入 diff 清单，均衡量字段与元数据字段；
  `usable_group` 纳入择组提示跟随。
- O6：择组收紧为 `auto_groups` 权威链优先 → 全候选等值回退 → 歧义 fail-closed；
  `usable_group` 不硬过滤。回放 510/510、0 歧义，既全覆盖又不猜价。
- O7：第 11.4 节"改动面最小"改为如实陈述：新增门禁、三处开关、全字段 diff 与择组收紧，
  仍复用原发布链路。

**结论**：G29-G31 已在本文档修订；四条诉求在设计层仍全部满足。
代码实施仍为独立后续阶段，未因本轮设计优化自动获得授权。

## 12. 状态与授权边界

本文为**设计方案**：第 11 章完成四条诉求的**设计层满足证明**，第 11.6 节记录本轮再验证
及 O4~O7 优化，设计口径已定案。

## 13. 实施状态（2026-12-10 核查更新）

**状态：PARTIALLY_VERIFIED（代码已实施并测试；纯镜像默认开启，运营可手工关闭）**

| 项 | 状态 | 证据 |
|---|---|---|
| L0/L1/L2 三层保真镜像 | 已实现 | `service/uterroute_mirror_canonical.go`、`uterroute_mirror_l1.go`、`uterroute_mirror_l2.go` |
| 运行时门禁 V1~V28 | 已实现并接线 | `service/uterroute_mirror_guard.go`；同步链路 `service/uterroute_upstream_task.go:347` 的 `ValidateUterRouteMirror`，失败整批 fail-closed |
| 全文档哈希判同 + 全字段 diff | 已实现 | `TestUterRouteDocumentFingerprintCanonicalMatrix`、`TestDiffUterRouteUpstreamRawFields` |
| D1 漂移仅告警 / D2 新模型跟随 / D3 售价默认镜像 | 已实现（默认开启，可手工关闭） | `service/uterroute_mirror_mode.go`；`TestUterRouteMirrorDefaultOnMatrix`、`TestUterRouteMirror*` |
| L1 规范随价格行落库 | 已实现 | `ChannelOfficialPricing.MirrorSpec`（`model/channel_model_pricing.go`）+ 写入 `service/upstream_uterroute.go` + 读取契约测试 |
| 纯镜像模式默认状态 | 未配置渠道默认开启；显式 false 才关闭 | `UterRouteMirrorModeEnabled` 缺省视为开启；`SetUterRouteMirrorMode(id,false)` 显式落库关闭；运营 API + 两处界面开关可手工切换；禁 AI 自动改写 |

结论：代码侧镜像能力已交付并通过定向测试；未显式关闭的 Uter-Router 渠道默认进入纯镜像行为，运营可在「系统设置 → 模型 → Uter-Router 镜像模式」或渠道编辑页手工关闭。未取得线上端到端回放证据，不宣称 FULLY_VERIFIED。

原状态记录（2026-12-09）：代码实施属独立后续阶段，本轮未修改任何代码、字段值或数据。
