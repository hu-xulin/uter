# 阿里百炼渠道模型数量差异与 happyhorse 缺失根因分析

> 分析时间：2026-11-28 00:40 GMT+8　|　渠道：`优特-百炼`（id=1273, type=17, cn-beijing）
> 数据源：本地 `one-api.db`（只读）、代码静态审查、`help.aliyun.com` 定价页、百炼官方模型市场 API 同源快照
> **性质：只读诊断，未修改任何产品代码、未提交、未 rebuild。**

---

## 一、结论速览

| 数字 | 来源 | 含义 |
|---|---|---|
| **130** | 控制台 `bailian.console.aliyun.com/cn-beijing/model/market`（用户观测） | 控制台市场页**可见**的模型卡片数。该页为纯 JS SPA + 需登录，无法静态抓取精确构成（见 §5.1）。 |
| **191** | Uter 渠道 `channels.models`（id=1273），实测 `LENGTH-LENGTH(REPLACE)+1 = 191` | workspace 端点 `{base_url}/compatible-mode/v1/models` 返回的**可调用**模型 ID 数。 |
| **278** | `options['BailianCatalogSnapshot:1273'].total`，同源百炼市场 API `{base_url}/api/v1/models` | 百炼**模型市场全量**目录（含视频/语音/图像/embedding 等所有模态），与控制台市场页同源。 |

**三者的关系（实测）：**

```
市场目录 278  ──┬── 与 191 交集 = 120
                └── 市场有但渠道从未获取 = 158   ← §4 全部列出
渠道列表 191  ──┬── 与 278 交集 = 120
                └── 渠道有但市场目录无 = 71     ← 41 个厂商前缀第三方 + 34 个日期版本别名（含重叠）
```

**三个核心答案：**

1. **为什么 Uter 191 > 控制台 130？** 统计口径不同。Uter 的 191 来自 workspace 的 OpenAI 兼容 `/v1/models`，把 **41 个厂商前缀第三方模型**（`MiniMax/`、`kimi/`、`ZHIPU/`、`vanchin/`、`siliconflow/` 等）和 **34 个日期版本别名**（`qwen3.7-max-2026-06-08`、`qwen-plus-2025-12-01` 等）逐条计为独立模型；控制台市场页按"模型卡片"聚合展示，且受地域/开通状态筛选。两者不可直接比较。

2. **为什么获取不到 happyhorse？** **不是被代码过滤掉，而是三层系统性缺失叠加**：① 上游 `/compatible-mode/v1/models` 根本不返回视频生成模型（191 中视频模型 = **0**）；② 目录（278，含 7 个 happyhorse）只做价格快照，从不写入 `channels.models`；③ 即使手工加入，happyhorse 也无官方定价条目、不在视频价格白名单、无任务插件路由 → 无法真正发起请求。详见 §3。

3. **控制台市场里还有哪些模型我们一直没获取到？** 以同源市场目录为基准，共 **158 个**（278 − 120），其中语音合成 56、视频生成/编辑 41、图像 23、语音识别 18、向量/重排 16、决策 2、文本对话 2。**真正"文本类但 Uter 没有"的只有 2 个**（`kimi-k3.1-pro-prime`、`qwen-audio-3.1-live`）——其余 156 个全部是非 chat 补全类模型。详见 §4。

---

## 二、数量差异的完整机制

### 2.1 两条模型发现链路（代码事实）

| 链路 | 触发 | URL | 用途 | 数量 |
|---|---|---|---|---|
| A. workspace 兼容端点 | `fetchChannelUpstreamModelIDsFromUpstream`（`controller/channel_upstream_update.go:519,620-623`） | `{base_url}/compatible-mode/v1/models`，Bearer workspace key | **唯一写入 `channel.Models` 的来源**（`controller/bailian_catalog.go:266`） | 191 |
| B. 模型市场目录 | `service.FetchBailianCatalog`（`service/bailian_catalog.go:97,132-152`） | `{base_url}/api/v1/models?page_no=N&page_size=100&language=zh-CN&inference_providers=aliyun-bailian&supports=inference` | 只存 `options` 快照 + 价格，**从不写 `channel.Models`** | 278 |

关键代码注释（明确的隔离设计）：

- `controller/channel_upstream_update.go:437-445`：`fetchChannelUpstreamModelIDs` 中百炼分支写明 **"Never substitute the built-in catalogue here"** —— 禁止用内置目录兜底。
- `service/bailian_provider.go:376-378` 与 `controller/bailian_catalog.go:161-163`：**"Official models the channel does not serve are never added to the channel"** —— 市场目录里的模型不会被自动加入渠道列表。
- `RefreshBailianCatalog`（`controller/bailian_catalog.go:34,70-88`）：手动刷新只更新快照与状态，**不改 `channels.models`**。

### 2.2 191 的构成（实测）

| 类别 | 数量 | 说明 |
|---|---|---|
| qwen 系列 | 120 | 含主模型 + 版本别名 |
| 厂商前缀第三方模型 | 41 | `MiniMax/`(9)、`kimi/`(8)、`ZHIPU/`(7)、`vanchin/`(9)、`siliconflow/`(4)、`stepfun/`(2)、`xiaomi/`(1)、`antdigital/`(1) |
| 带日期版本 / `-latest` 别名 | 34 | 与上述有重叠，是"191 看起来比控制台多"的主因 |
| 多模态（非视频） | 25 | 图像 12、音频 13（如 `qwen-image-3.0-pro`、`qwen-audio-3.1-realtime-flash`） |
| **视频生成模型** | **0** | 完全缺失 |

### 2.3 278 的模态分布（实测）

| 模态 | 数量 | 是否在 191 中 |
|---|---|---|
| 文本 | 99 | 大部分在 |
| 音频（TTS/ASR） | 84 | 仅 13 个在 |
| 视频 | 40 | **0 个在** |
| 图像 | 36 | 12 个在 |
| 向量/重排 | 19 | 3 个在 |

> 市场页"130"很可能是控制台对 278 施加地域（cn-beijing）+ 可调用状态 + 卡片聚合后的可见数；文本 99 + embedding 19 = 118 与之接近，但**无法从静态抓取证实精确构成**（该页是 SPA 且需登录）。

---

## 三、happyhorse 为什么获取不到（四层根因）

### 3.1 官方确实有这些模型（已验证）

- 官方文档明确列出 HappyHorse 1.1：`happyhorse-1.1-t2v`、`-i2v`、`-r2v`，HappyHorse 1.0：`-t2v`、`-i2v`、`-r2v`、`-video-edit`。
  来源：`https://help.aliyun.com/zh/model-studio/video-generate-edit-model`（及 `alibabacloud.com/help/doc-detail/2873061.html`）。
- 本地市场快照（catalog 278）中 **7 个 happyhorse 全部存在**：`happyhorse-1.0-{i2v,r2v,t2v,video-edit}`、`happyhorse-1.1-{i2v,r2v,t2v}`，`provider="happyhorse"`。

### 3.2 根因①（决定性）：上游兼容端点不返回视频模型

- `channels.models`（191）中 `grep -iE 'happyhorse|wan3|video|t2v|i2v|r2v'` → **0 个**（仅命中 `qwen-image`、`qwen-audio`，无视频）。
- 代码里**没有任何"排除视频/只保留文本"的过滤**：
  - `normalizeModelNames`（`channel_upstream_update.go:106-111`）只做 trim + 去重；
  - `FilterModelNamesByUpstreamGroup` / `FilterModelNamesByChannelName`（`service/generic_upstream_pricing.go:168-201`）只在非百炼分支调用；
  - `videoGenerationModelMarkers`（`controller/channel-test.go:794-817`）含 `happyhorse`，但**仅用于连通性测试跳过探测**，不参与模型列表过滤。
- 结论：这是**上游 API 能力差异**——happyhorse 走异步视频任务 API（`/api/v1/services/aigc/video-generation/video-synthesis`），不在 OpenAI 兼容 `/v1/models` 列表里。

### 3.3 根因②：目录不回写渠道列表

- catalog 快照含 7 个 happyhorse，但 §2.1 的代码事实决定了它**只用于价格/元数据**，`RefreshBailianCatalog` 与 `syncBailianAfterCreate` 都不把 catalog-only 模型写入 `channels.models`。所以即使目录里有，渠道下拉也永远看不到。

### 3.4 根因③：价格层 fail-closed

- 快照中 7 个 happyhorse 的 `prices` 数组**全部为空**（官方定价页 `model-pricing` 无视频按量价条目；视频价在另一个文档）。
- 视频价格白名单 `bailianSupportsVideoResolutionPricing`（`service/bailian_provider.go:796-810`）只含 wan 系列（`wan3.0-video`、`wan2.7-t2v`、`wan2.6-i2v-flash` …），**不含 happyhorse**。
- 代码注释（`:792-795`）：白名单刻意与 `plugins/tasks/alibaba/plugin.js` 绑定，避免给插件无法解析用量的模型生成价格表达式。

### 3.5 根因④：运行时无插件路由

- `plugins/tasks/alibaba/plugin.js` 的视频路由表（`plugin.js:4-5,230-231,328,867,895-896,1122`）**只定义 wan 系列**（`wan3.0-video`、`wan3.0-video-prime`、`wan2.7-t2v` …），**没有 happyhorse 的 kind/分辨率/usage 解析**。
- 因此即便强行把 happyhorse 塞进 `channels.models`，也无法真正发起视频生成任务。
- 补充：`service/testdata/uterroute-pricing-live.json` 中 `auto_groups` 含 `"happyhorse"` 与 `"wan3"`——那是 **Uter Route 自有中转定价分组**（渠道 65），与百炼官方渠道（17）的模型发现是两套独立机制，不能混为一谈。

### 3.6 修复路径建议（**未执行，需授权**）

若业务上要求百炼渠道支持 happyhorse，需同时补齐四环，缺一不可：
1. 模型发现：新增视频模型来源（AK 控制面 `ListBailianOpenAPIModels` 或 catalog）合并进候选，但**不能替换** workspace 可调用列表（会引入不可调用模型）。
2. 目录价格：为 happyhorse 接入视频专属定价文档，或明确标注 `needs_review`。
3. 价格白名单：在 `bailianSupportsVideoResolutionPricing` 增加 happyhorse（前提是插件能解析其 `resolution`/`duration` 用量）。
4. 插件路由：在 `plugins/tasks/alibaba/plugin.js` 增加 happyhorse 的 task kind / 分辨率 / 时长 / usage 表达式，并补 E2E 测试。

---

## 四、市场有但 Uter 从未获取的 158 个模型（完整清单）

> 计算口径：`catalog.models`（278）− `channels.models`（191）= 158（按模型名精确匹配，交集 120）。
> 按模态归类如下，**每一条都可在 `options['BailianCatalogSnapshot:1273']` 中查到**（快照时间 2026-11-27T16:21:50Z）。

### 4.1 语音合成 TTS —— 56 个

```
cosyvoice-v2, cosyvoice-v3-flash, cosyvoice-v3-plus, cosyvoice-v3.5-flash, cosyvoice-v3.5-plus,
qwen-audio-3.0-tts-flash, qwen-audio-3.0-tts-plus, qwen-audio-3.1-tts-flash, qwen-audio-3.1-tts-next, qwen-audio-3.1-tts-plus,
qwen-voice-enrollment, voice-enrollment, speech-biasing,
sambert-beth-v1, sambert-betty-v1, sambert-brian-v1, sambert-cally-v1, sambert-camila-v1, sambert-cindy-v1,
sambert-clara-v1, sambert-donna-v1, sambert-eva-v1, sambert-hanna-v1, sambert-indah-v1, sambert-perla-v1,
sambert-waan-v1, sambert-zhichu-v1, sambert-zhida-v1, sambert-zhide-v1, sambert-zhifei-v1, sambert-zhigui-v1,
sambert-zhihao-v1, sambert-zhijia-v1, sambert-zhijing-v1, sambert-zhilun-v1, sambert-zhimao-v1, sambert-zhimiao-emo-v1,
sambert-zhiming-v1, sambert-zhimo-v1, sambert-zhina-v1, sambert-zhinan-v1, sambert-zhiqi-v1, sambert-zhiqian-v1,
sambert-zhiru-v1, sambert-zhishu-v1, sambert-zhishuo-v1, sambert-zhistella-v1, sambert-zhiting-v1, sambert-zhiwei-v1,
sambert-zhixiang-v1, sambert-zhixiao-v1, sambert-zhiya-v1, sambert-zhiye-v1, sambert-zhiying-v1, sambert-zhiyuan-v1,
sambert-zhiyue-v1
```

### 4.2 视频生成 / 编辑 —— 41 个（happyhorse 在此）

```
happyhorse-1.0-i2v, happyhorse-1.0-r2v, happyhorse-1.0-t2v, happyhorse-1.0-video-edit,
happyhorse-1.1-i2v, happyhorse-1.1-r2v, happyhorse-1.1-t2v, happyoyster-1.0-adventure,
wan3.0-video, wan3.0-video-prime,
wan2.7-videoedit, wan2.7-i2v, wan2.7-i2v-2026-04-25, wan2.7-r2v, wan2.7-r2v-2026-06-12,
wan2.7-t2v, wan2.7-t2v-2026-04-25, wan2.7-t2v-2026-06-12,
wan2.6-i2v, wan2.6-i2v-flash, wan2.6-r2v, wan2.6-r2v-flash, wan2.6-t2v,
wan2.5-i2v-preview, wan2.5-t2v-preview,
wan2.2-i2v-flash, wan2.2-i2v-plus, wan2.2-t2v-plus, wan2.2-animate-mix, wan2.2-animate-move,
wan2.2-kf2v-flash, wan2.2-s2v, wan2.2-s2v-detect,
wanx2.1-i2v-plus, wanx2.1-i2v-turbo, wanx2.1-kf2v-plus, wanx2.1-t2v-plus, wanx2.1-t2v-turbo, wanx2.1-vace-plus,
video-style-transform, videoretalk
```

### 4.3 图像生成 / 处理 —— 23 个

```
qwen-image-2.1-turbo, qwen-mt-image, qwen-mt-image-2.0, image-erase-completion, image-instance-segmentation,
shoemodel-v1, virtualmodel-v2,
wan2.2-t2i-flash, wan2.2-t2i-plus, wan2.5-i2i-preview, wan2.5-t2i-preview, wan2.6-image, wan2.6-t2i,
wanx-v1, wanx-poster-generation-v1, wanx-sketch-to-image-lite, wanx-style-repaint-v1, wanx-virtualmodel, wanx-x-painting,
wanx2.0-t2i-turbo, wanx2.1-imageedit, wanx2.1-t2i-plus, wanx2.1-t2i-turbo
```

### 4.4 语音识别 ASR —— 18 个

```
fun-asr, fun-asr-flash-8k-realtime, fun-asr-flash-8k-realtime-2026-01-28, fun-asr-realtime, fun-asr-realtime-2026-02-28,
paraformer-8k-v2, paraformer-realtime-8k-v2, paraformer-realtime-v2, paraformer-v2,
qwen-audio-3.0-asr-flash-filetrans, qwen-audio-3.0-asr-flash-streaming,
qwen-audio-3.1-asr-flash, qwen-audio-3.1-asr-flash-filetrans, qwen-audio-3.1-asr-flash-message,
qwen-audio-3.1-asr-flash-streaming, qwen-audio-3.1-captioner, qwen3-asr-flash, qwen3-asr-flash-filetrans
```

### 4.5 向量 / 重排 Embedding —— 16 个

```
text-embedding-v1, text-embedding-v2, text-embedding-v3, text-embedding-v4, text-embedding-async-v1, text-embedding-async-v2,
gte-rerank-v2, qwen3-rerank, multimodal-embedding-v1, qwen2.5-vl-embedding, qwen3-vl-embedding, qwen3-vl-rerank,
tongyi-embedding-vision-flash, tongyi-embedding-vision-flash-2026-03-06,
tongyi-embedding-vision-plus, tongyi-embedding-vision-plus-2026-03-06
```

### 4.6 决策模型 —— 2 个

```
decision-model, decision-model-preview
```

### 4.7 文本对话类 —— 2 个（真正"控制台文本模型有而 Uter 没有"的）

```
kimi-k3.1-pro-prime, qwen-audio-3.1-live
```

> **小结**：158 个中 **156 个是非 chat 补全类模型**（TTS/视频/图像/ASR/embedding/决策），需要独立异步任务 API 或专用接口，本就不在 OpenAI 兼容 `/v1/models` 范畴。这解释了为什么"官方市场看起来有 130/278 个，我们却只有 191 且还缺 happyhorse"。

---

## 五、证据附录（可复现）

### 5.1 控制台页面静态抓取结果

```
GET https://bailian.console.aliyun.com/cn-beijing/model/market
→ 30,168 bytes HTML，无任何内嵌模型数据 / __ICE / api/v1/models / 数字统计
→ 仅 <script src="//g.alicdn.com/bailian-fe/bailian-site-fe/0.0.256/assets/index.js"> 等 SPA 入口
→ 结论：纯 JS 渲染 + 需登录，"130"无法静态取证；以同源 API 快照（278）为权威基准。
```

`https://help.aliyun.com/zh/model-studio/model-pricing` 可静态抓取，为**原价**文档，页面明确声明"仅展示模型调用原价，活动优惠请前往控制台查看"——与 Uter 的 `bailian-official` 定价源定位一致。

### 5.2 数据库查询（只读）

```
$ sqlite3 -readonly one-api.db "SELECT id,name,type,status,base_url FROM channels WHERE type=17;"
1273|优特-百炼|17|1|https://ws-ssc8bd9i0yuj89n4.cn-beijing.maas.aliyuncs.com

$ sqlite3 -readonly one-api.db "SELECT (LENGTH(models)-LENGTH(REPLACE(models,',',''))+1) FROM channels WHERE id=1273;"
191

$ options['BailianSyncStatus']  →  actual_models=191, catalog_models=278, matched_models=120,
                                   reference_prices=321, pricing_records=0
$ options['BailianCatalogSnapshot:1273']  →  total=278, models=278, region=cn-beijing,
                                   official_pricing_source=https://help.aliyun.com/zh/model-studio/model-pricing
```

### 5.3 关键代码位置

| 符号 | 文件:行 | 作用 |
|---|---|---|
| `fetchChannelUpstreamModelIDs` | `controller/channel_upstream_update.go:435` | 总入口；百炼分支禁止内置目录兜底 |
| `fetchChannelUpstreamModelIDsFromUpstream` | `controller/channel_upstream_update.go:519,620-675` | `/compatible-mode/v1/models` 拉取 → 191 来源 |
| `fetchBailianAKModelIDs` | `controller/channel_upstream_update.go:478-500` | AK 控制面回退 |
| `ListBailianOpenAPIModels` | `service/bailian_openapi.go:125` | `modelstudio.<region>.aliyuncs.com/modelstudio/models` |
| `FetchBailianCatalog` | `service/bailian_catalog.go:97,132-191` | `/api/v1/models` → 278 快照 |
| `syncBailianAfterCreate` | `controller/bailian_catalog.go:239,263-321` | 创建后编排：写 191 + 存 278 + 填价格 |
| `RefreshBailianCatalog` | `controller/bailian_catalog.go:34,70-88` | 手动刷新不写 `channels.models` |
| `bailianSupportsVideoResolutionPricing` | `service/bailian_provider.go:796-810` | 视频价格白名单（不含 happyhorse） |
| `videoGenerationModelMarkers` | `controller/channel-test.go:794-817` | 仅测试跳过，不参与列表过滤 |
| 阿里视频任务插件 | `plugins/tasks/alibaba/plugin.js:4-5,230-231,328,895-896` | 仅 wan 系列路由 |

### 5.4 happyhorse 官方文档

- `https://help.aliyun.com/zh/model-studio/video-generate-edit-model`
- `https://www.alibabacloud.com/help/doc-detail/2873061.html`
- `https://www.alibabacloud.com/help/zh/model-studio/liveportrait-quick-start`（"选择模型"列出 happyhorse-1.1-t2v/i2v/r2v）

---

## 六、需要说明的两点

1. **"130"未能静态验证**：控制台市场页是登录态 SPA，`WebFetch` / `curl` 只能拿到 SPA 骨架。本报告以**同源市场 API 快照（278）**作为"控制台市场全量模型"的权威基准，并明确标注 130 的构成为推断，不臆断。
2. **未改任何代码**：本次为诊断任务。§3.6 的修复路径涉及模型发现、定价、白名单、插件四处，属功能变更，需明确授权后再实施；且需评估"把异步视频模型纳入对话渠道"是否符合产品定位。
