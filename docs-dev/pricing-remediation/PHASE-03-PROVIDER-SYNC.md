# PHASE 03 — 供应商模型与价格同步

状态：**PARTIALLY_BUILT**
（渠道计费价自动同步仅覆盖 Uter Route / 百炼 / Uter.api / New API 兼容；
官网官方参考价与 Models.dev / LiteLLM 聚合预设价已实现后台预热和非阻塞回退，
但只做展示参考，不会写入渠道计费价，也不会清除 `needs_review`）

> 2026-11-23 状态更正：Apiko 已由 Uter.api 替代。运行时代码、路由、后台任务和
> 渠道类型均已删除；仅保留 `apiko-` 价格来源前缀用于识别并审计历史价格行。
> 本文中 Apiko 的旧描述仅作为历史记录，不再是当前能力声明。

## 1. 统一 Adapter 注册

`service/upstream_provider.go:21`：

```go
type UpstreamProviderAdapter interface {
    Descriptor() UpstreamProvider
    Fetch(ctx context.Context, cfg UpstreamFetchConfig) (any, error)
}
```

- 已注册：UterRoute、阿里百炼、Uter.api（New API 兼容价格文档）、手动定价供应商。
- `UpstreamProviders()` 返回真实能力声明。
- 能力结构（`service/upstream_uterroute.go:51`）：模型发现、元数据、官方价、
  渠道价、折扣、区域价、阶梯价、媒体价、定时同步。

未实现的一体化方法（FetchContractPricing / FetchRegionalPricing 等）没有独立
函数签名，能力由各 provider 的 Fetch 结果与 Descriptor 表达能力体现。此差异
记录为架构债，不影响当前已接入供应商的正确性。

## 2. 各供应商状态

| 供应商 | 模型目录 | 官方价 | 渠道/折扣价 | 自动同步 | 证据 |
|---|---|---|---|---|---|
| Uter Route | `/api/pricing` | 有绝对价时用绝对价；仅倍率时保留倍率语义 | 按折扣组反推 | `UterRouteUpstreamSyncTask` | `service/upstream_uterroute.go` |
| 阿里百炼 | `/api/v1/models` 分页 | 解析 CNY 价格项并转 USD | 目录报价作为渠道价 | `BailianUpstreamSyncTask` | `service/bailian_provider.go` |
| Uter.api | `/api/pricing`（需渠道 API Key） | 上游表达式 | 分组倍率后的渠道价 | 创建时 `SyncUterAPIChannelPricing`；定时走 `UterAPIUpstreamSyncTask` | `service/uterapi_catalog.go` |
| New API 兼容 | `/api/pricing` | 仅在有绝对价时 | ratio 标记为 `CHANNEL_RATIO` | `GenericUpstreamSyncTask` | `service/generic_upstream_pricing.go` |
| OpenAI / Anthropic / Gemini | 官网定价页抓取参考价 | 官网价 / 聚合预设价 | 人工或渠道报价 | 官网参考价后台预热 | `service/vendor_official_pricing*.go` |
| Azure OpenAI | 无公开部署价接口 | 人工或 LiteLLM 参考价 | 人工 | 官方参考价仅聚合回退 | `service/vendor_official_pricing_parsers.go` |
| AWS Bedrock | 无公开凭据接口 | LiteLLM 参考价 | 人工 | 官方参考价仅聚合回退 | `service/vendor_official_pricing_parsers.go` |
| 腾讯云 / 火山引擎 | 官网定价页抓取参考价 | 官网价 / LiteLLM 参考价 | 人工或渠道报价 | 官网参考价后台预热 | `service/vendor_official_pricing*.go` |

### 2.1 官网官方价与聚合预设价

`service/vendor_official_pricing.go` 与 `service/vendor_official_pricing_parsers.go`
按运营商授权链接抓取官网定价页，解析 token、按秒、按张价格，并接入
`resolveOfficialPrices()` 的显示参考价链：

1. 模型厂商官网 / 厂商授权定价页；
2. LiteLLM、Models.dev `api.json?type=all` 等聚合预设价，另有
   `models.json?type=all` 用于别名归一；
3. 当前选中的 models.dev / 官方倍率预设；
4. 备用预设与上游渠道快照兜底。

`PricingSource=channel` 的既有语义不变：渠道官方基准仍优先，新收集来源只填充缺口。
抓取失败时 fail-closed，不使用旧价冒充新价；缓存 15 分钟，冷缓存由后台预热，
`/api/pricing` 与「编辑渠道 → 获取价格」不会同步等待外部页面。

### 2.2 大模型数量同步范围（显式 opt-in）

自动更新面板新增「大模型数量」选择，真值为
`ChannelPricingSchedule.ModelListMode`（`service/channel_batch_pricing.go`）：

- `manual`（默认，缺值/未知值一律回退到此值）：上游检测只更新已选模型的
  官方价、渠道价与生命周期状态，新增/下线模型继续暂存等待人工确认。
- `upstream`：仅当用户对某个渠道显式选择「跟上游渠道保持一致」且自动更新
  已启用时，定时任务与「立即更新」才应用上游检测到的模型新增/移除。

唯一应用点是 `controller/channel_upstream_update.go` 的上游模型检测任务与
`RunChannelPricingUpdateNow`；两者复用既有授权门禁（Uter.api 需逐个密钥的
分组授权，其它渠道按分组/渠道名过滤），不经过 newapi 通用价格同步。
`service.ChannelAutoModelListSyncEnabled()` 是唯一判定入口：无配置、未启用、
未知值均 fail-closed 为 manual。

## 3. Uter.api 自动同步

- `SyncUterAPIChannelPricing` 必须携带渠道 API Key；缺少可用密钥时直接失败，
  不再请求匿名价格接口。
- 价格身份为渠道、分组、模型三者组合；分组倍率来自上游 `/api/pricing`
  的 `group_ratio`，渠道价 = 上游表达式 × 分组倍率。
- 优特售价 = 渠道价 × 1.10（未人工配置时）；人工价与批量价不被同步覆盖。
- 定时同步由独立的 `UterAPIUpstreamSyncTask`（`service/uterapi_upstream_task.go`，
  进程启动时注册）承担，复用 `RefreshUterAPIChannelPricing` 并重新应用分组倍率；
  创建路径走 Uter.api 专属的 `SyncUterAPIChannelPricing`。两条路径写入同一价格结构。
  `GenericUpstreamSyncTask` 对 Uter.api 渠道只做分流（转 `RefreshUterAPIChannelPricing`），
  不直接执行通用 `newapi:/api/pricing` 同步。
- 价格写入后触发 `AutoVerifyChannelPricing`：先做计费规则对账，再做目录完整性
  校验（`autoVerifyChannelCatalogWithContext`）。目录拉取带 3 次指数退避重试并共享
  20s 超时预算；持久失败时记录 `CATALOG_VERIFY_FAILED` 可观测事件，不再静默跳过。
- 跨实例互斥使用 `system_task_locks`；手动与后台同步不会并发写同一渠道。
- `apiko-` 前缀仅保留在自动价格来源识别列表中，用于历史行审计与迁移，
  不对应任何运行时 Provider。

## 4. 未实现

- OpenAPI/云厂商官方价格抓取（无公开稳定接口或凭据）。
- 供应商合同采购价同步（无接口）。
- 区域/部署级价格自动发现（Azure/AWS）。
- 目录完整性校验已具备 3 次指数退避重试与 `CATALOG_VERIFY_FAILED` 事件；
  价格同步本身仍以每轮定时任务 + `system_task_locks` 串行重试，不设单轮内重试次数上限。

## 5. 验证

```bash
go test ./service/ -run 'UterAPI|Generic|AutoVerifyCatalog|ChannelModelListMode' -count=1  # 通过
go test ./controller/ -run 'MirrorUpstreamModelListMode|UpstreamAutoSyncRespectsManualModelSelection' -count=1  # 通过
go build ./...                                                     # exit 0
```

未执行真实供应商接口调用（无测试凭据），因此不声明真实验证通过。