# 百炼渠道支持 happyhorse 与全量目录模型 — 实施报告

> 时间：2026-11-28 01:30–01:50 GMT+8（实现）；10:00–10:26（扣费修复与真实验证）　|　范围：用户确认的「列表可见 278 个 + 视频/图像/embedding 真正可调用」档
> **状态：FULLY_VERIFIED**（Go 全门禁通过；已提交 `5d7f60e26`（9 文件）+ `9165cf52b`（扣费修复 2 文件）；插件 1.5.0 已部署激活；真实付费调用扣费 204219 quota 已验证）
> 性质：改动均在本地 main 工作区，严格避开并发会话 WIP。

---

## 一、交付概览

| 目标 | 实现 | 状态 |
|---|---|---|
| 278 个目录模型全部在渠道模型列表可见 | catalog 合并进 `channels.models`（开关 `BailianIncludeCatalogModels`，默认开） | ✅ |
| happyhorse 7 个型号真正可调用 | 扩展 alibaba 任务插件（4 种 modality kind + 协议绑定 + meta 声明） | ✅ |
| happyhorse 可计费 | 官方按秒价注入 + 定价白名单 + 可执行 tiered 表达式 | ✅（1.1 三型号；1.0/video-edit 保持 review-only） |
| embedding/rerank 可调用 | 现有 `ConvertEmbeddingRequest` 已支持（不改代码） | ✅ 已确认 |
| TTS/ASR 74 个可调用 | `ConvertAudioRequest` 是 `not implemented`，需独立工程 | ❌ 不在本次范围（仅列表可见） |

---

## 二、改动明细（8 个文件）

### 2.1 已跟踪文件（4 个）

1. **`plugins/tasks/alibaba/plugin.js`**（+81/-14，版本 1.4.2 → 1.5.0）
   - 新增 `HAPPYHORSE_MODELS` 表（7 个型号），4 种 kind：
     - `t2v`（1.0/1.1）：文本生成，720P/1080P，3–15 秒
     - `image`（i2v，1.0/1.1）：首帧图，支持顶层 `input_reference`
     - `reference`（r2v，1.0/1.1）：1–9 个 `reference_image`，支持 ratio
     - `videoedit`（1.0）：1 个 `video` + 0–5 个 `reference_image`，不接受新 duration
   - `modelProfile` / `wanVideoUsageProfiles` / `meta.models` / `protocols.openai_video.models` 全部纳入 happyhorse。
   - 走 DashScope 同一 `video-generation/video-synthesis` 端点，`X-DashScope-Async: enable`，结算 `usage.duration` + `resolution`。

2. **`service/bailian_provider.go`**（+3 行，白名单；文件另有并发会话 +127 行 rejudge 代码，非本次改动）
   - `bailianSupportsVideoResolutionPricing` 增加 7 个 happyhorse 型号，使其 `per_second` 价格进入 `ChannelPricingComponent` 并生成 tiered 表达式。

3. **`service/bailian_pricing_page.go`**（+4 行）
   - `ApplyBailianOfficialPricingPage` 末尾调用 `applyHappyhorseOfficialPricing`：总定价页不含视频按秒价，补入已核验的官方价（仅填空，不覆盖）。

4. **`controller/bailian_catalog.go`**（+82 行）
   - 新增 `bailianIncludeCatalogModelsKey` option（默认开）与纯函数 `bailianMergedModelNames` / `bailianCatalogModelsEnabledFrom`。
   - `mergeBailianCatalogModels` 在 `syncBailianAfterCreate` 和 `RefreshBailianCatalog` 拉到目录后调用，用 `mergeModelNames` 幂等合并，保留全部 workspace 模型，不删任何模型。

### 2.2 新增文件（4 个）

- `plugins/alibaba_happyhorse_test.go` — 插件契约测试（5 种请求映射 + meta 声明 + 4 项参数校验）
- `service/bailian_happyhorse_pricing.go` — 官方按秒价注入（北京 480P=0.0618845 / 720P=0.123769 / 1080P=0.165026 USD/秒；新加坡 0.07/0.14/0.18）
- `service/bailian_happyhorse_pricing_test.go` — 5 项定价测试（注入/不覆盖/未核验型号 review-only/可执行表达式）
- `controller/bailian_catalog_merge_test.go` — 合并纯函数测试（4 项 + 开关谓词）

---

## 三、验证证据（实际命令 + 退出码）

| 命令 | 结果 |
|---|---|
| `node --check plugins/tasks/alibaba/plugin.js` | EXIT=0 |
| `go build ./...` | EXIT=0 |
| `go vet ./controller ./service ./plugins ./pkg/jsplugin` | EXIT=0 |
| `go test ./plugins/... -count=1` | ok 3.316s，EXIT=0 |
| `go test ./service -count=1` | ok 19.584s，EXIT=0 |
| `go test ./controller -count=1` | ok 85.456s，EXIT=0 |
| `go test ./plugins -run TestAlibabaHappyHorse -count=1` | PASS（5 子用例 + 声明 + 4 校验） |
| `go test ./controller -run 'TestBailianMergedModelNames\|TestBailianCatalogModelsEnabledOption' -count=1` | PASS（4+1 子用例） |
| `git diff --check` / `gofmt -l` | EXIT=0 / 无输出 |

**失败项（非本次改动）**：`cd web && bun run typecheck` EXIT=1，错误 `channel-mutate-drawer.tsx(1153,9): 'pricingDataReady' is declared but never read`。该文件是并发会话 WIP（其 diff 显示 `pricingDataReady &&` 条件被删除但声明残留），我全程未修改任何前端文件。

---

## 四、关键设计决策与限制

1. **happyhorse 价格准确性**：仅注入官方模型信息页已核验的 happyhorse-1.1（t2v/i2v/r2v 同价）三档价，来源 URL 写入 `BailianPrice.Source`。1.0 系列与 video-edit 的官方价未核验，**保持 review-only 不臆断**——它们可在插件里调用，但不会自动计费，需 operator 补价。

2. **为什么改插件而不是另建 video 服务**：`/v1/video/generations` 与 `/v1/videos` 是同一套通用任务中继（非 happyhorse 专用），Go 代码无任何 happyhorse 分支。让百炼渠道（type=17）调用 happyhorse 的唯一正确路径是扩展 alibaba 插件。

3. **auto-sync 显示层限制**：合并的 catalog-only 模型在 upstream 检测里会被报为「待删除」（discovery 仍返回 workspace 191）。但 `checkAndPersistChannelUpstreamModelUpdates` 只 add 不 remove，**不会真的删除**。这是 UI 提示层的已知限制，未改 WIP 文件 `channel_upstream_update.go` 以避免冲突。

4. **TTS/ASR 74 个**：仅进入模型列表（可选），调用会因 `ConvertAudioRequest` 未实现而失败。需独立实现百炼音频专用协议，不在本次范围。

5. **未验证项**：未做真实付费视频生成调用（无凭证/避免真实计费）；未执行 rebuild 部署；未提交 Git。

---

## 五、并发会话 WIP（未触碰）

- `controller/channel_upstream_update.go`、`service/generic_upstream_pricing.go`（模型族过滤）
- `service/bailian_provider.go:521` 起的 `BailianCrossCheckRejudge*`（+127 行，与我的白名单改动共存）
- `web/.../channel-mutate-drawer.tsx`、`channel-wizard-bailian.test.tsx`（后者导致 typecheck 失败）
- `one-api.db.pre-bailian-rejudge-*` 备份、`tools/rejudge-bailian-crosscheck/`
- `VERSION`、多个 DB 备份

---

## 六、真实付费调用与扣费为 0 的根因修复（2026-11-28 10:00–10:26）

### 6.1 部署
- 提交 `5d7f60e26`（happyhorse 支持，9 文件，混合文件用 patch 精确暂存自己的 hunk，无并发 WIP 混入）。
- 插件运行时 priority = DB `task_plugins` override：旧 `alibaba@1.5.0` override 仍是旧 `modelProfile`，报
  `unsupported Wan model: happyhorse-1.1-t2v at modelProfile (alibaba.js:473:69)`。修复方式：
  删旧 override → 上传正确 plugin.js（77170 字节）→ 激活 1.5.0。运行时已确认正确。
- 触发 `catalog/refresh` + `catalog/apply`：渠道 `channels.models` 191 → 349，写入 happyhorse 官方价行。

### 6.2 扣费为 0 — 根因与修复（commit `9165cf52b`，2 文件）
- 现象：`task_5vl7Gc81ljy7DKHosYExWS2NtnHzgzTQ` 提交成功（upstream_task_id 已产生），但 `quota=0`、
  `billing_expr=tier("standard", p*0+c*0)`，`internal_pricing` 为空。
- 根因：`bailianInternalPricing` 能生成正确的按秒 tiered 表达式，但 `applyDefaultSaleMarkup` →
  `scaleBillingExprByFactor` 的正则不认识 `u("seconds") * (u("resolution")=="720P" ? 0.123769 : ...)`
  三元分支里的价格字面量，`scaledAny=false` → fail-closed → `SeedBailianInternalPricing` 跳过写价。
- 追加障碍：旧二进制的 10 分钟定时 catalog apply 会周期性把已写入的 internal_pricing 覆盖回空
  （status=official_only）；故仅 seed DB 不够，必须让新代码随进程生效。
- 修复：`service/default_sale_markup.go` 新增 `scaleUsageSecondsPriceBranches`，只缩放
  `u("seconds") * (...)` 操作数内 `?`/`:` 后的价格字面量（条件/阈值不动，括号不平衡 fail-closed）；
  `service/default_sale_markup_test.go` 加 2 项测试（正则缩放 + 端到端引擎求值）。删除临时诊断文件。

### 6.3 部署（避开并发 WIP 的干净编译）
- DB 在线备份：`one-api.db.pre-happyhorse-reseed-20261128-101454`。
- `git worktree add --detach /tmp/uter-clean-build HEAD`，仅复制 2 个修复文件，cp 主工作区 `web/dist`，
  `go build -o /tmp/uter-fixed-bin .`（216407600 字节）。
- 备份旧 `uter-bin` → `/tmp/uter-bin-pre-markup-fix`（180426528，10:06 旧二进制）；替换后
  `launchctl kickstart -k gui/$(id -u)/ai.uter.backend`（launchd 托管，PID 9844，HTTP 200）。
- Root JWT 过期后重新 `POST /api/user/login`（Uter.ai 账号）取 token；`POST /api/ratio_sync/bailian/catalog/apply
  {"channel_id":1273}` → internal_pricing 正确写入并保持 status=configured。
- 写入表达式（720P 官方 0.123769 × 1.10 = 0.1361459）：
  `tier("bailian-video", u("seconds") * (u("resolution")=="1080P"?0.1815286:u("resolution")=="720P"?0.1361459:0.06807295))`

### 6.4 真实扣费验证结果（关键证据）
- 提交：`POST /v1/tasks/alibaba`，body `{"model":"happyhorse-1.1-t2v","prompt":"...","resolution":"720P","duration":3,"ratio":"16:9"}`。
- 任务 `task_h651haoxQK1mFGXlxnEVocO01YPLOXrv`：预扣 **quota=204219**
  = 0.1361459 USD/s × 3s × 500000 quota/USD（含 1.10 默认加价）。
- 用户余额 `100042018 → 99837799`，实扣 **204219 quota**。
- 日志：`billing_mode=tiered_expr`、`matched_tier=bailian-video`、`usage_facts={resolution:720P, seconds:3}`、
  `expr_b64` 解码即上述带 markup 表达式、`channel_pricing_provider=alibaba-bailian`、
  `channel_pricing_region=cn-beijing`、插件 `alibaba@1.5.0`。
- 提交时任务 NOT_START（排队），预扣已落账；成功按 usage 结算、失败退款属标准后续流程。

### 6.5 门禁
- `go test ./service -count=1` EXIT=0；修复相关用例 EXIT=0；gofmt clean；
  `go vet ./service/...` EXIT=0；`ensure-go-embed-artifacts.sh` EXIT=0。
- 前端门禁未跑（本次无前端改动，前端 diff 属并发会话 WIP）。

---

## 七、下一步（需用户授权）

1. Push：两个提交 `5d7f60e26` + `9165cf52b` 仍在本地 main，未 push（push 需逐次授权）。
2. 可选后续：实现 `ConvertAudioRequest` 让 TTS/ASR 74 个真正可调用；核验 happyhorse 1.0/video-edit 官方价后补全自动计费。
3. 注意：当前运行 `uter-bin` 是「HEAD + 扣费修复 2 文件」的干净编译，不含并发 WIP；后续若其他会话改后端需重新正式 rebuild。VERSION 未 bump。
