# 优特-Router 保真镜像价格体系设计（2026-12-09）

> 范围：仅 `provider == "uterroute"`（渠道类型 65，界面名 Uter-Router / 优特-Router）。
> 目标：完全、准确地镜像上游 Dreamrouter.ai 的价格与维度，不沿用旧六价链。
> 真相源：上游 `/api/pricing` 原始响应。历史验证依据为
> `service/testdata/uterroute-pricing-live.json`（85 条模型 + 4 张全局表，pricing_version=c8e1b5f9…）；
> 现行复核基线见 §14（86 条模型，同一版本串但内容已变）。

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

> 本节数量为历史 85 条快照；现行 86 条快照的 E46/R32/P8 与新增价格类型见 §14。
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

---

## 14. 2026-12-11 复核：价格类型全集、展示断点与完全镜像收敛方案

> 本节覆盖前文基于 85 条历史快照的数量与字段描述，是现行设计与实施验收基线。
> 证据：`/tmp/dreamrouter-pricing-20261211.json`（实拉 `https://api.dreamrouter.ai/api/pricing`）、
> `/Users/lincolnhu/uter/uter.db` 中 `channel_id=2001 and provider='uterroute'` 的 86 行。

### 14.1 现行快照基线

| 项 | 现行值 | 说明 |
|---|---|---|
| `pricing_version` | `c8e1b5f93a2d7406ebf8a1c3d5e7f9b2` | 与历史夹具相同 |
| 模型数 | 86 | 相对历史夹具新增 `muse-ember-1.0` |
| 模式 | E=46 / R=32 / P=8 | 判别式仍是「有效表达式优先，其次按 `quota_type`」 |
| `group_ratio` | 46 键 | 新增 `ccmax`、`claude-aws-bai` |
| `group_group_ratio` | 6 等级 | `default/vip/svip/lvip/duser/claude-official` |
| `auto_groups` | 31 | 新增 `minimax-h3`，移除 `gemini-uc` |
| `usable_group` | 46 | 仅作诊断提示，不作硬过滤 |
| `vendors` / `supported_endpoint` | 13 / 11 | 全文档纳入判同与差异审计 |

`pricing_version` 未变而模型、分组、自动分组链均已变化，再次证明判同只能用规范化全文档哈希，
不能用版本串快路径。

### 14.2 价格类型全集

#### 14.2.1 三种计费模式

| 模式 | 判据 | 数量 | 原语 | 必须保留的镜像内容 |
|---|---|---:|---|---|
| E 分档表达式 | `billing_mode=tiered_expr` 且表达式非空 | 46 | `billing_expr` 原文 | 全部档位、每档逐维系数、条件原文、时间/请求/长度规则 |
| R 倍率制 | 无有效表达式且 `quota_type=0` | 32 | `model_ratio`、`completion_ratio`、`cache_ratio`、`create_cache_ratio`、`image_ratio`、`audio_ratio`、`cache_storage_price` | 倍率原值与单位；`cache_storage_price` 是绝对单价，不得当倍率 |
| P 按次 | 无有效表达式且 `quota_type=1` | 8 | `model_price` | 按次金额、端点与身份元数据 |

#### 14.2.2 E 模式主类型（互斥归类，合计 46）

| 主类型 | 数量 | 结构特征 | 代表模型 | 完全镜像的硬性要求 |
|---|---:|---|---|---|
| 纯 token 基准 | 24 | `tier("base", p*… + c*… + cr*… + cc*… + cc1h*…)` | `claude-opus-5-5` | 首档逐维系数全部进入视图，禁止只留 input 标量 |
| 长度阈值档 | 14 | `len <= X ? tier(standard,…) : tier(long_context,…)` | `gpt-6-luna`、`muse-ember-1.0` | 阈值 `X`、两档标签、两档逐维系数都要可回溯 |
| 请求规则档 | 4 | `has(lower(param(…)), …) ? tier(480p,…) : tier(768p,…)` | `MiniMax-H3-Max`、`wan3.0-video` | 参数路径、匹配词、档位逐维系数、按秒形态全部保留 |
| 时间乘子单档 | 2 | 单个 `tier(base,…)` 外挂多个 `weekday/hour ? 0.5 : 1` | `deepseek-v4-1-flash-261017` | 静态首档与每个时间乘子分开存；角标只读静态首档 |
| 时间选档多档 | 2 | `month/day ? tier(discount,…) : tier(peak,…)` | `gemini-4-argon/carbon` | 时间条件原文与两档逐维系数都进入视图 |

正交特征计数（可与主类型重叠）：按秒 4（4 个请求规则档均是按秒）、按张 0、
`cc1h` 18、`img` 5、`img_o` 7、`weekday` 12、`hour` 8。档位标签去重后 13 个：
`base / long_context / standard / 480p / 768p / 720p / 1080p / 2k / short / long / discount / peak / tier_2`。

#### 14.2.3 维度与分组

维度全集：`input / output / cache_read / cache_write / cache_write_1h / cache_write_12h /
image_input / image_output / image_cache / audio_input / audio_output / cache_storage /
per_second / per_image / per_call`。单位必须逐维保留，禁止跨单位相加或比价。

分组折扣仍是两级回退：`group_group_ratio[level][group]` 优先，`group_ratio[group]` 兜底，
缺值即失败关闭。`usable_group` 只提示，不参与硬过滤；择组仍按 `auto_groups` 权威链优先、
全候选等值回退、歧义失败关闭。

### 14.3 当前链路断点与证据

| 环节 | 现状 | 证据 | 判定 |
|---|---|---|---|
| L0 原始快照 | 86/86 行 `normalized_pricing.raw_upstream` 存在 | 数据库统计 | 通过 |
| L1 规范层 | 86/86 行 `normalized_pricing.mirror_spec` 存在 | 数据库统计 | 通过，但只保留默认档维度 |
| L2 派生层 | 有 `DeriveUterRouteMirrorPrice`，但没有 `MirrorPriceView`，未被定价页/比较 API 消费 | 全仓检索无 `MirrorPriceView` | 不通过 |
| ②多档展示 | `card_original_tiers` 4/86 | 数据库统计 | 不通过 |
| ④多档展示 | `channel_price_tiers` 0/86 | 数据库统计 | 不通过 |
| 多档样本 | `MiniMax-H3-Max` 的②有 480p/768p 两档，④无档位，`mirror_spec.dimensions` 只有 768p 默认档 | 数据库样本 | 不通过 |
| 辅助维度样本 | `gemini-3.5-flash-lite` 的 `mirror_spec` 有 `cache_storage`，②/④未展示该维度 | 数据库样本 | 不通过 |
| 分组/等级视图 | 文档级 `UterRouteMirrorDocument` 有 policy/selection，但价格行只暴露单一 `discount_ratio/discount_group` | 代码与数据库 | 不通过 |
| 前端消费 | 定价页只消费 `card_original_tiers`，未消费 `mirror_spec`/`MirrorPriceView` | 前端检索 | 不通过 |
| 角标比较 | 已修静态首档与跨渠道档位隔离，但仍读旧②字段 | `model/pricing.go`、`controller/pricing_comparison.go` | 部分通过 |
| 币种一致性 | 写入已是真实美元，显示层却仍对②做 `÷USDExchangeRate` | `claude-opus-5-5`：②=4、④=2.4、⑤=2.4703、⑥=2.8、汇率=6.69 | 本轮已修 |

**结论**：「没有完全镜像」的根因不是 L0 没保存，而是 L1/L2 没有成为展示与比较的唯一契约；
旧字段各自复算，导致多档、多分组、多时段、请求规则与辅助维度在消费层丢失。

### 14.4 币种冲突裁决与本轮修正

按 `UTER-ROUTER-PRICE-DEFINITION-20261209.md §7` 的 2026-12-11 权威口径：
Dreamrouter 上游即真实美元，②=③=`billing_expr` 首档系数原值，④=②×`group_ratio`，
⑥=定价规则产物；②/③/④/⑥ 不再除 USD 汇率，⑤=④×充值成本率÷USD汇率，
由 `currentUterAPICreditChannelFactorForProvider("uterroute")` 生成，非法汇率失败关闭。

本轮修正：`model/pricing.go#channelSixPriceDisplayViews` 删除对 Uter-Router ②/③ 的
`÷USDExchangeRate` 分支，存储值即显示值；其它 provider 行为不变。
回归改为 `TestUterRouteSixPriceDisplayUsesStoredRealUSDWithoutFX` 与
`TestUterRouteSixPriceDisplayIgnoresFXRate`，锁定汇率变化不影响真实美元展示。
保留 `normalized_pricing` 原始系数作为审计与定价源，不再在读取时派生第二套金额。

### 14.5 MirrorPriceView：完全镜像的唯一消费契约

新增 L2 只读视图，建议结构如下（实施时以网关实际 JSON 契约为准）：

```go
type UterRouteMirrorPriceView struct {
    ModelName      string
    Fingerprint    string
    PricingVersion string
    SourcePath     string
    Mode           UterRouteMirrorMode
    PriceTypes     []string // 纯token / 长度阈值 / 请求规则 / 时间乘子 / 时间选档 / 按秒 / 倍率 / 按次
    Currency       string   // 固定 USD
    FXApplied      bool     // Uter-Router 恒 false
    RawExpression  string
    ExpressionHash string
    Rules          []UterRouteMirrorRule       // 条件原文、参数路径、阈值、时间范围、来源
    Catalogue      []UterRouteMirrorDimension  // 首档逐维原值
    Tiers          []UterRouteMirrorTier       // 全部档位，逐档逐维
    GroupPrices    []UterRouteMirrorGroupPrice // 等级×分组倍率后的逐维价
    Metadata       UterRouteMirrorMetadata     // vendor/端点/图标/身份
    Completeness   UterRouteMirrorCompleteness // 期望字段、已解析字段、逐字回溯结果
}
```

落库与消费链：

```text
L0 /api/pricing 原始 JSON + 全文档哈希
  -> L1 MirrorSpec / GroupPolicy / SelectionRules（逐字保真）
  -> L2 MirrorPriceView（纯函数派生，不覆盖原语）
  -> normalized_pricing.mirror_price_view（与价格行同事务写入）
  -> PricingChannelPrice.MirrorPriceView
  -> 定价页卡片 / 模型详情 / /api/pricing/comparison
```

硬约束：

1. `MirrorSpec` 仍是 L1 审计原语，`MirrorPriceView` 是 L2 展示/比较真源；两者同源于 L0，禁止互相生成。
2. ②/③/④/⑤/⑥只能消费 `MirrorPriceView`；`CardOriginalTiersFromExpression` 降级为历史行只读兜底，
   不再是 Uter-Router 的权威档位源。
3. ①官网原价仍走全局权威参考链，不从镜像视图生成，也不被镜像视图覆盖。
4. ⑥定价规则可以叠加加点，但输入只能是镜像视图的②和分组政策，不能另算首档系数。
5. 任何维度、档位、规则条件在 L0 存在但视图缺失，整行失败关闭，不得用默认档或标量补位。

### 14.6 门禁补齐

| 门禁 | 判据 | 失败行为 |
|---|---|---|
| 视图完备 | 86/86 行有 `mirror_price_view`，指纹与文档级指纹一致 | 整批失败关闭，保留上一版本 |
| 档位完备 | 表达式中每个 `tier(...)` 都在视图中出现，且每档维度数大于 0 | 该行失败关闭 |
| 规则完备 | `len/has/lower/param/weekday/hour/month/day/duration` 条件原文可回溯 | 该行失败关闭 |
| 维度对齐 | `MirrorSpec` 出现的每个维度在②/④视图中都有对应单位与值；`cache_storage` 等辅助维度不得丢失 | 该行失败关闭 |
| 分组完备 | 46 分组 × 6 等级均可解析，视图含选中组与解析倍率 | 该行失败关闭 |
| 币种一致 | 镜像视图②/③/④为 `currency=USD` 且 `fx_applied=false`；⑤单独使用 `充值成本率÷USD汇率`，不得把汇率除法回流到④；其它 provider 不变 | 整批失败关闭 |
| 档位白名单动态化 | 档位标签按每次快照重识别；只校验非空、可回溯，不再硬编码 13 个标签 | 静态白名单失败即视为门禁缺陷 |
| 变更检测 | 新增模型/分组/`auto_groups` 变化触发全量重建；版本串不得作判同快路径 | 漏检即视为缺陷 |

### 14.7 回归矩阵

| 层 | 测试位置 | 必覆盖 |
|---|---|---|
| L1/L2 | `service/uterroute_mirror_price_view_test.go`（新增） | 46 条 E 表达式全档位；5 类主类型；32 条 R 与 8 条 P；46×6 分组等级；指纹与逐字回溯 |
| 显示契约 | `model/pricing_channel_view_test.go` | ②/③/④来自镜像视图；不除汇率；旧兜底不改变 Uter-Router 权威值；其它渠道逐字节不变 |
| 比较 API | `controller/pricing_comparison_test.go` | 多档角标只读镜像视图首档；时间乘子不二次折价；切换渠道清空旧档位；加点 0.1 得 8 折 |
| 前端 | `web/src/features/pricing/**` | 卡片与详情逐档逐维渲染；前端不自行算折扣；多语言维度名齐全 |
| 门禁 | `service/uterroute_mirror_guard_test.go` | 缺档位/缺维度/缺规则/分组无值/币种不一致均失败关闭 |

建议门禁命令：

```bash
go test ./pkg/billingexpr/ ./model/ ./service/ ./controller/ -count=1
npx vitest run src/features/pricing src/features/channels
git diff --check
```

### 14.8 全档位、全分组、全时段硬门禁（计费对齐底线）

用户 2026-12-11 明确：上游有几个档位、几种分组、几种时段都必须支持，否则无法对齐上游计费。
本节把「完全支持」量化为可验收门禁，不适用「只展示首档/单分组/首时段」的降级实现。

| 维度 | 实时快照数量 | 支持门禁 |
|---|---:|---|
| 档位 | 46 条 E 表达式共 69 次 `tier(...)`、13 个去重标签 | 69/69 全部进入 `MirrorPriceView.Tiers`；每档逐维系数非空；禁止只保留首档或把多单位拍成标量 |
| 分组 | 46 个 `group_ratio` + 6 等级 + 31 `auto_groups` + 46 `usable_group` | 46×6=276 个分组等级组合全解析；86×6=516 个模型等级全派生；择组歧义失败关闭 |
| 时段 | 4 个时间模型：2 个时间乘子单档、2 个时间选档多档 | 时间条件原文全保留；不同时刻的计费表达式求值结果必须不同；角标只读静态首档，计费按请求时刻求值 |
| 规则档 | 14 个长度阈值档、4 个请求规则档、4 个按秒档 | 阈值/参数路径/匹配词/逐维系数全保留；`per_second` 与 token 单位不得混用 |
| 模式 | E46 / R32 / P8 | 三模式正交完备，任一行只命中一种 |

回归锁：`service/uterroute_mirror_full_support_test.go#TestUterRouteFullSupportLiveSnapshot20261211`，
夹具为 `service/testdata/uterroute-pricing-20261211.json`。该测试直接对 86 模型实时快照验证：
门禁 `ValidateUterRouteMirror` 通过、L1/L2 可构建、276 个分组等级组合可解析、
516 个模型等级组合可派生、4 个时段模型在不同时刻产生不同计费结果。
任一数量或行为退化即失败，防止「看起来有镜像、实际少档位/少分组/少时段」。

### 14.9 实施分期与边界

| 阶段 | 内容 | 状态 |
|---|---|---|
| P0 | 裁决真实美元口径，修复显示层二次除汇率，补回归 | 完成 |
| P1 | 新增 `MirrorPriceView` 生成与落库，保持 `MirrorSpec` 原语不变 | 完成：`model/uterroute_mirror_view.go`、`service/uterroute_mirror_price_view.go`，价格行写入 `mirror_price_view` 与④逐档 `channel_price_tiers` |
| P2 | 定价卡片、详情、比较 API 切换到镜像视图，旧字段只读兜底 | 后端完成：`channelSixPriceDisplayViews` 优先消费镜像视图，比较 API 继续消费同一②档位；前端文件属并发 WIP，本轮未改 |
| P3 | 门禁补齐、自动更新全量重建、回归 | 完成：`ValidateUterRouteMirror` 纳入视图完备性门禁；自动更新复用同一写入点；新增全档位/全分组/全时段精确回归；创建/激活门禁按每个已发布分组逐一确认可计费 |
| P4 | 更新渠道创建 SOP，运行全量门禁并形成证据 | 完成：SOP 与本文已同步；`go build ./...`、`go test ./pkg/billingexpr/ ./model/ ./service/ ./controller/ -count=1`、`git diff --check` 通过；前端 `npx vitest run src/features/pricing src/features/channels --maxWorkers=1 --maxConcurrency=1` 通过（103 文件 / 1163 用例） |

已知边界：浏览器端逐页视觉复核仍沿用上一轮证据，本轮未重启本地运行服务，也未触碰并发会话的前端展示文件；
新镜像字段由后端统一生成并直接填充既有卡片/详情字段，不涉及前端自行算价。
默认并行 `vitest run` 两次出现失败集合变化的跨文件时序污染；失败文件单独运行与单工作进程全量运行均通过，因此本轮以单工作进程结果作为稳定门禁证据，不把它归因于镜像改动。

### 14.10 多分组全量镜像落库与消费（2026-12-11）

P1 的 `MirrorPriceView` 解决了档位与维度保真，但尚未把「同一模型多上游分组」作为独立价格身份落库；原链路只写自动分组链命中的一组，导致同模型其它结算组无行可计费。本轮按用户授权补齐该缺口：

1. **全量枚举**：`billableUterRouteGroups` 按 `enable_groups` × 当前等级表 / 基础表枚举全部有有效 ratio 的组并稳定排序。以 `claude-fable-5` 的 2026-12-11 快照为例，`default` 用户等级落库 `ccmax=0.55`、`claude=0.6`、`claude-aws=0.9`、`claude-aws-bai=1` 四组；`claude_or` 无有效 ratio，不生成可结算行。
2. **全量生成**：`UterRouteChannelPricingRecordsForAllGroupsWithMapping` 为每组生成独立 `ChannelOfficialPricingRecord`，并把该组的逐档④渠道售价写入 `channel_price_tiers`；L1 `MirrorSpec`、L2 `MirrorPriceView`、原始整行仍是同一模型的一组镜像，不因分组派生第二套原语。
3. **身份复用**：分组编码进既有 `ConditionKey`（`upstream_group:<组名>`），由 `PricingDimensionKey` 唯一索引、运行时缓存键、版本 digest、比较器自动继承；不加数据库列，不改三方言迁移。
4. **运行时选行**：relay 在 token 与任务两条计费入口调用 `ApplyUpstreamGroupPricingIdentity`，依据 `UsingGroup` / `auto_group` 与冻结快照解析真实结算组；无法证明时写 `upstream_group:UNRESOLVED`，永不借用默认组价格。
5. **写侧贯通**：后台 view / 人工编辑 / 导入 / 批量定价 / 历史回滚 / 复核校验全部携带 `condition_key`；前端汇总、别名重映射、编辑保存与批量版本键也纳入该身份，避免同模型多组互相覆盖或把不同组版本错配。
6. **fail-closed**：某模型已有分组行后，请求未声明精确组、组未发布、或同组多行都拒绝计费；同步前仅存在历史无分组行时保留旧行为，避免 backfill 前全站失效。

状态：代码与定向回归已完成；存量行需通过正规同步入口重建，未在本次改动中直接写生产数据库。
