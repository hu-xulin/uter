# Uter 加载与运行性能审计（2026-11-29）

## 1. 目标与范围

- 目标：优化 Uter 加载速度，重点是定价页；随后全链路检测并优化其它性能热点。
- 范围：`/api/pricing` 服务端组装与序列化、定价页首屏数据获取与渲染、前端构建产物、数据库索引、启动预热、访问令牌路由登记。
- 纪律：不重启 launchd 托管的 3000 服务；不删除测试、不放宽断言；只改动本轮明确文件集。

## 2. 基线与根因

状态：已测量（2026-11-29 21:30，localhost:3000，Bearer 认证）。

| 指标 | 优化前 |
| --- | --- |
| `/api/pricing` 原始响应 | 2,296,617 B（约 2.24 MB） |
| gzip 传输 | 约 459 KB（Accept-Encoding: gzip 已生效） |
| 模型 / 供应商 / 渠道 | 348 / 26 / 11 |
| 冷缓存延迟 | 407.6 ms |
| 热缓存延迟 | 56.6–133.3 ms，中位 68.9 ms |
| `official_prices` 条目 | 8,394（页面只用到 291 个模型名） |
| 全语种描述副本 | 341 个模型 × 7 语种，约 900 KB 原始 |

根因（按收益排序）：

1. **参考价全量下发**：预置表覆盖 8,394 个模型，前端所有查找都以当前渲染的 `model_name` 为键；其余条目是纯传输成本。
2. **多语描述内联首屏**：`descriptions` 全语种副本占约 900 KB；卡片只需当前语言的单值即可首屏绘制，切换语言时才需要副本。
3. **每次请求重建参考价合并表**：服务端每请求合并数千条 preset/vendor 行，虽然底层源已有缓存，合并结果却没有复用。
4. **全局构建产物偏大**：生产构建总 74,113.9 KB（gzip 25,687.4 KB），entry 1,963.4 KB（gzip 488.1 KB），CSS 564.6 KB（gzip 111.1 KB）；最大异步 chunk 6,785.9 KB 来自 `@lobehub/icons` 的 SVG 组件集合。
5. **缓存边界抖动**：`model.GetPricing()` 每 1 分钟同步重建，重建请求承担约 400 ms 长尾。

已确认不是瓶颈：关键表索引齐全（abilities / channels / channel_model_pricing / models / options）；定价构建的 `GetAllEnableAbilityWithChannels` 与 `loadChannelInternalPrices` 均为单次批量查询，无 N+1；启动预热中 `WarmPresetRatios` / `WarmOfficialPricingReferences` 均异步；非英语 i18n 已代码分割。

## 3. 已执行优化

| 编号 | 状态 | 文件 | 变更 |
| --- | --- | --- | --- |
| P-1 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `controller/pricing.go` | 参考价增加 20 秒 TTL 请求缓存；按可见模型裁剪 `official_prices`；`full_official=1` 为管理端保留全量 |
| P-2 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `controller/pricing.go` | 首屏剥离 `descriptions`，保留按访客语言解析的单值 `description`；裁剪不修改共享缓存 |
| P-3 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `controller/pricing.go` | 新增 `GetPricingDescriptions`，惰性返回全语种副本 |
| P-4 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `router/api-router.go`、`middleware/access_token_routes.go` | 新路由 `GET /api/pricing/descriptions` 使用与 `/api/pricing` 相同的模块鉴权，并登记访问令牌规则 |
| P-5 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `web/src/features/pricing/api.ts`、`hooks/use-pricing-data.ts` | 首屏不等多语副本；副本到达后按模型名合并；失败静默回退到单值描述 |
| P-6 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `web/src/features/model-pricing/api.ts` | 管理端参考价读取改用 `full_official=1`，避免裁剪影响尚未上架模型的预填 |
| P-7 | IMPLEMENTED_NOT_VERIFIED（3000 未重启） | `controller/pricing_dump_live_test.go` | 固定数据导出逻辑与新的响应契约保持一致 |

### 优化后体积（同源数据，按相同转换规则离线计算）

| 指标 | 优化前 | 优化后 | 降幅 |
| --- | --- | --- | --- |
| 原始响应 | 2,240.9 KB | 662.4 KB | 70.4% |
| gzip 传输 | 458.9 KB | 95.7 KB | 79.1% |
| `official_prices` 条目 | 8,394 | 291 | 96.5% |

说明：3000 服务按要求未重启，优化后的 HTTP 延迟没有在 3000 上复测。体积数字由同一份真实 `/api/pricing` 响应按与后端一致的裁剪/剥离规则计算，并由 `TestDumpPricingPayload` 的真实数据库导出验证结构（导出结果 `models=109`、`official keys=92`，因测试夹具的可用分组不同，模型数与线上 348 不同）。

## 4. 回归测试

先写失败用例，再实现修复；全部用例保留，无断言放宽。

| 命令 | 退出码 | 结果 |
| --- | --- | --- |
| `go test ./controller/ -run 'TestGetPricingDefersMultilingualDescriptions\|TestGetPricingDescriptionsReturnsAllLocales\|TestGetPricingTrimsOfficialPricesToVisibleModels\|TestGetPricingFullOfficialOptInKeepsAdminCoverage' -count=1` | 0 | 4 用例通过（修复前因 `undefined: GetPricingDescriptions` 构建失败） |
| `go test ./controller/ ./model/ ./middleware/ -count=1` | 0 | 163.965 s / 20.399 s / 11.933 s，全部通过 |
| `go test ./service/ -count=1` | 0 | 52.732 s，全部通过 |
| `bun run web test -- src/features/pricing src/features/model-pricing` | 0 | 34 文件 / 433 用例通过 |
| `bun run web test -- src/features/pricing` | 0 | 31 文件 / 377 用例通过 |
| `bun run web test -- src/features/pricing/hooks/__tests__/use-pricing-data.test.ts` | 0 | 3 用例通过 |
| `bun run web typecheck` | 0 | 通过 |
| `bun run web lint` | 0 | 0 error / 0 warning（含 LobeHub 图标契约与 i18n 键检查） |
| `bun run web build` | 0 | 构建成功 |
| `git diff --check -- <本次文件集>` | 0 | 无空白错误 |

## 5. 未执行项与残留风险

1. **3000 服务未重启**：新代码未在运行中的 3000 实测 HTTP 延迟；按要求不 restart/kill launchd 托管服务，需运维窗口生效。
2. **图标异步 chunk 过大**：最大 6.8 MB（gzip 2.7 MB）来自 `@lobehub/icons` SVG 组件集合。当前实现按单变体懒加载且已有安装契约检查，改成静态 SVG 或图标字体属于高风险/需授权的渲染系统变更，本轮未执行。
3. **定价缓存同步重建长尾**：`model.GetPricing()` 每 1 分钟同步重建，偶发约 400 ms。改为 stale-while-revalidate 需要把多个派生缓存改为原子发布以避免 slice header 数据竞争，属于并发结构重构，本轮未执行。
4. **entry / CSS 体积**：entry gzip 488 KB、CSS gzip 111 KB；en 语言包静态打包约 704 KB。进一步拆分涉及全站启动链路与 i18n 初始化，本轮未执行。
5. **参考价缓存一致性**：20 秒 TTL 内后台源刷新不会立刻反映到页面；与既有定价缓存 1 分钟刷新窗口同量级，未做跨包失效钩子。

## 6. 建议的后续优化（需授权）

- 为定价页图标建立首屏白名单，把常用品牌 SVG 合并成小 chunk，避免一次打卡触发 MB 级图标 chunk。
- 用原子快照重构定价缓存，实现过期后先返回旧值、后台刷新。
- 对管理端编辑页单独拆分 en 语言包，减少首屏固定成本。
- 在运维窗口重启 3000 后，用同一脚本复测冷/热延迟并归档对比数据。
