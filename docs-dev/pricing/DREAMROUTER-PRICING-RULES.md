# 上游 DreamRouter（Uter Route）定价逻辑提炼

> 调研日期：2026-12-03。用途：供产品决策「我方官方价/渠道价如何参考上游」。
> 证据：`service/testdata/uterroute-pricing-live.json`（上游 API 原始快照）、
> `docs/audit/evidence/pricing/LIVE-SNAPSHOT-20261202.json`（我方运行时快照）、
> `service/upstream_uterroute.go`、`service/uterroute_pricing_expr.go`、
> `model/pricing.go`、`web/src/features/pricing/`。

## 1. 上游返回的三类价格数据

以 `gemini-4-argon` 为例（截图模型）：

```
上游 API 单条记录：
  model_ratio   = 0.5          # 历史字段，= $1 / 2，与下方分档价不同源
  completion_ratio = 5
  cache_ratio      = 0.05
  enable_groups    = ["gemini", "gemini-uc"]
  billing_mode     = tiered_expr
  billing_expr     = ((month("UTC")==10 && day("UTC")>=14) || month("UTC")==11)
                     ? tier("discount", p*2 + c*10 + cr*0.1)
                     : tier("peak",     p*4 + c*20 + cr*0.2)
```

上游快照还附带三张全局表：

```
group_ratio      = { gemini: 0.6, gemini-uc: 0.6, ... }       # 分组采购折扣
group_group_ratio = { default: { gemini: 0.6, ... }, ... }     # 用户组×模型组组合折扣
auto_groups      = [...]                                      # 自动分组链
```

## 2. 从截图反推的上游展示规则（关键）

截图（argon 详情页）展示：

| 上游 UI 区块 | 数值 | 来源 |
|---|---|---|
| 基础价格 | 输入 $2 / 输出 $10 / 缓存 $0.1 | **分档表的第一档 discount** |
| 分档价格表 | discount $2/$10/$0.1；peak $4/$20/$0.2 | 从 `billing_expr` 解析出的**全部档位** |
| 按分组定价 gemini 0.6x | discount $1.2/$6/$0.06；peak $2.4/$12/$0.12 | 分档价 × `group_ratio.gemini=0.6` |
| 按分组定价 gemini-uc 0.6x | 同上 | 分档价 × `group_ratio.gemini-uc=0.6` |
| 卡片主价格 | 输入 $1.2 / 输出 $6 | **基础价 $2 × 0.6**（用户所属组） |
| 角标 | −40% | **1 − 0.6 = 40%**（分组折扣本身） |

**规则提炼（上游 DreamRouter 口径）：**

1. **官方/目录价 = 表达式中第一个出现的档**（`discount` $2），不是当前生效档、不是默认档。
2. **分组价 = 分档价 × 分组倍率**（gemini 0.6）。
3. **卡片价 = 第一档价 × 用户所属组倍率**。
4. **角标 = 分组倍率的折扣**（1−0.6），与「我方售价 vs 官方价」无关。
5. **`model_ratio`（0.5）不参与展示**，是上游独立的历史倍率字段。

## 3. 我方现行规则（对照）

| 环节 | 我方实现 | 与上游差异 |
|---|---|---|
| 官方价来源 | `controller/pricing.go:294` 五级优先级：厂商官网 > models.dev（原厂门控）> 预设 > 上游参考 > 兄弟预设 | 我方**优先厂商官网**（Google 官网 $4），上游用**表达式首档** $2 |
| 分档官方价档位 | `service/uterroute_pricing_expr.go:92`：`uterRouteOfficialUnitPrices` 对**时间门控三元取 else 默认档**（peak $4）；对**乘法/结构分档取首档** | 上游 UI 一律取首档 discount $2；我方对 gemini 取 peak $4 |
| `model_ratio` 用途 | 官方参考价的载体（`USD = model_ratio × 2`），由厂商官网/models.dev 覆盖 | 上游该字段只是历史遗留，不用于展示 |
| 渠道售价 | `discount_plus 0.1`：官方表达式 × (0.6+0.1) = ×0.7（gemini discount $1.4 / peak $2.8） | 上游分组价是 ×0.6；我方多了 0.1 加点 |
| 角标 | `getDiscountInfo` 用「渠道最低档价 / 官方价」 | 上游角标是分组折扣 1−0.6 |
| 官方行缩放 | `model-card.tsx:342` `timeTierScale` 假设官方价是最低档，乘「当前档/最低档」 | 上游**没有任何缩放**，直接用首档 |

## 4. 两类分档表达式的语义差异（我方必须区分）

| 表达式形态 | 例子 | 首档含义 | 默认档含义 | 官方价应取 |
|---|---|---|---|---|
| 时间门控三元 `时间条件 ? tier(A,...) : tier(B,...)` | gemini-4-argon/carbon：10–11 月促销 vs 常态 | **促销价 $2**（有明确有效期） | **常态价 $4**（Google 官网标价） | 默认档 $4（促销价会过期，不能当官方价） |
| 结构分档 `len<=X ? tier(standard,...) : tier(long,...)` | gpt-6.1-sol | **基准价 $2**（无条件适用） | 长文本加价 $4 | 首档 $2 |
| 乘法乘子 `tier(base,...) * (weekday?0.5:1)` | deepseek-v4.x | **基准价**（未打折） | 周末折扣 | 基准档 |

我方后端 `uterRouteOfficialUnitPrices` 已按此区分（时间门控取默认档、其余取首档），并有单测
`service/uterroute_pricing_expr_test.go:565` 锁定。上游 UI 没有做这个区分，一律取首档——
这就是「上游显示 $2、我方显示 $4」的直接原因，两边各自逻辑自洽。

## 5. 决策参考：三种可选口径

| 方案 | 官方价定义 | 角标定义 | 优点 | 代价 |
|---|---|---|---|---|
| A. 跟随上游 | 表达式首档（gemini $2） | 1−分组倍率（−40%） | 与上游页面完全一致 | 促销价会被当官方价，促销结束后基准漂移；放弃厂商官网一手价 |
| B. 坚持厂商官网（现行） | 官网标价（gemini $4） | 渠道最低档/官方价 | 官方价权威、不随促销漂移 | 需删掉前端 `timeTierScale` 的错误缩放；角标与上游页面数字不同 |
| C. 双基准 | 官网价 + 上游首档价分别展示 | 用官网价算 | 信息最全 | UI 复杂度上升，需新增字段与契约 |

**建议（待决策）**：方案 B。理由：官方价按定义应是厂商公开标价，不应随上游促销档变化；
上游首档 $2 是限时促销价（10/14–11/30，已过期），把它当官方价会在促销结束后产生错误基准。
代价仅是删除前端 `timeTierScale` 的重复缩放 + 刷新缓存到新代码，改动面小且可控。

## 6. 尚未解决的问题（无论选哪个方案都要处理）

1. **运行时二进制未更新**：`LIVE-SNAPSHOT-20261202.json` 里 carbon 官方价 3.6（$7.2）、argon 1（$2），
   但当前源码的门控解析器实测输出两者均为 2（$4）。源码已修，运行进程仍是旧二进制/旧缓存。
   需按部署流程刷新，不能由我在对话中擅自重启 3000 端口服务。
2. **前端 `timeTierScale`（`model-card.tsx:342-364`）**：注释假设官方价是最低档，与后端「时间门控取默认档、
   其余取首档」的契约相反。gemini 因此被二次放大（$7.2×2=$14.4）。
3. **全量偏差**：快照中 16 个模型的全局官方价与渠道官方价偏差 >15%，其中 12 个可被 models.dev 当前值
   证明是旧值/转售商价（如 gemini-4-neon 快照 2.7、实际 1.5；deepseek-v4-pro 快照 0.898、实际 0.33）。
   门控解析器已能输出正确值，同样只差运行时刷新。
