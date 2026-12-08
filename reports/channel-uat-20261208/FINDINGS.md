# 渠道创建 UAT 发现记录（2026-12-08）

## 环境前置
- 独立浏览器会话 `channeluat`，已登录管理员 Uter.ai（凭据仅内存使用，未落盘）
- 运行二进制 `uter-bin` 构建于 17:41:41，晚于全部源码 WIP（最新 model/pricing.go 13:42），测试对象为最新代码
- 限流：`ModelRequestRateLimitEnabled` 默认 false（未覆盖），Web 层无环境变量限流；用 `clear-ratelimit.sh` 清理 Redis rateLimit:v2:*
- 管理员账号来自「身份验证 → 管理员账号」（AdminAccount=Uter.ai / AdminPassword，仅内存读取）

## 参数表（4 文件，只读）
| 类型 | # | 渠道 | 分组 | 价格基准 | 基准类型 | 规则 | 值 | 模型同步 | 间隔 |
|---|---|---|---|---|---|---|---|---|---|
| 优特-Claude | 66 | Claude-Basic | 经济（不稳定） | 优特官方价 | 优特官方价 | 固定倍率 | 0.3 | 跟上游 | 10/10 |
| 优特-Claude | 66 | Claude-Pro | 福利（无Fable） | 优特官方价 | 优特官方价 | 固定倍率 | 0.4 | 跟上游 | 10/10 |
| 优特-Claude | 66 | Claude-Max | 标准（稳定） | 优特官方价 | 优特官方价 | 固定倍率 | 0.5 | 跟上游 | 10/10 |
| 优特-Claude | 66 | Claude-Ultra | 高级（稳定快速） | 优特官方价 | 优特官方价 | 固定倍率 | 0.6 | 跟上游 | 10/10 |
| 优特-GPT | 67 | GPT-Pro/Max/Ultra | Codex 标准/高级/企业 | 优特官方价 | 优特官方价 | 固定倍率 | 0.2/0.3/0.4 | 跟上游 | 10/10 |
| 优特-Router | 65 | 优特-Router | 无 | 渠道销售价 | 渠道销售价 | 折扣加点 | 0.1 | 跟上游 | 10/10 |
| 优特-Bailian | 68 | 优特-Bailian | 无 | 优特官方价 | 优特官方价 | 固定倍率 | 0.8 | 跟手动 | 10/10 |

## 已验证结论
1. 类型编号：Claude#66 / GPT#67 / Router#65 / Bailian#68 / Uter-API#64（与系统一致）
2. 分组选项：Claude 经济/福利/标准/高级、Codex 标准/高级/企业均存在，与参数匹配
3. 新六价下拉：官网官方价/优特官方价/渠道销售价/渠道原始价/优特销售价 5 项齐全
4. 模型获取：优特-Claude 从上游获取 424 个模型（完整）；步骤3价格表仅列有价模型
5. 价格展示：官网官方价/优特官方价/渠道原始价/渠道销售价/折扣比例/计费表达式 均正确显示，无 console 错误
6. 六价来源：价格行含 card_original_price(②优特官方价=官方原价首档系数) / channel_price(④渠道销售价) 等，cc1h 等扩展维度齐全

## 发现的问题
### P1 — 全选模型导致创建失败（已按 SOP 收敛规避）
- 现象：步骤2「从上游获取」424 个模型并全选→步骤6创建返回 HTTP200 但 `success:false`，`model "fun-asr-flash-2026-06-15" is not authorized for this group`
- 根因：Uter-API 分组授权边界——424 是密钥可见全量，仅 9~10 个 claude 模型在所选分组有渠道价；无价模型被发布门禁 fail-closed 拒绝（正确行为，非缺陷）
- 规避：收敛到有价模型清单（步骤3价格表）后创建成功
- 待评估：前端「选择所有模型」在搜索 "claude" 筛选状态下仍全选 424 个（不按筛选结果选），且步骤6「可以创建」未提前提示 414 个待配置模型——UX 可优化项，非阻断缺陷

### P2 — 自动化操作污染（测试脚本问题，非产品缺陷）
- 用键盘 type 过滤分组时「经济」误入名称框；已修正，测试脚本改用精确选择器

### P3 — console 401（观察项）
- `/api/channel/ops?auto_ban=true` 返回 401，为独立后台轮询，与创建流程无关

## 渠道创建结果
### Claude-Basic（ID 1489）— 成功
- status=1, draft=空, pricing_mode=CHANNEL_SCOPED_ACTIVE
- batch_pricing_config: basis=uter_official, base_price_kind=UTER_OFFICIAL_PRICE, mode=multiply, value=0.3, scope=all
- 已选 9 模型 == 有价 9 == 价格行 9；计费审计通过
- 价格行含六价字段与 cc1h 扩展维度
