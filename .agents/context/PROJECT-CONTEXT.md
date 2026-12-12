# Uter 项目上下文真相源（跨账号 / 跨 AI 客户端）

> 分类：正式资产（UAP-09-003）。保留期：长期（随项目存续）。更新：合并两套本地记忆后生成。
> 这是 Uter 唯一被 git 跟踪的项目级上下文索引。WorkBuddy（各账号）、Claude Code、Qoder 及其他 AI 客户端必须读本文件，不得把账号私有记忆当作项目事实来源。

## 加载顺序（所有客户端一致）
1. 读仓库根 `AGENTS.md`（规则总入口；含 UAP 入口与设计系统权威）。
2. 读本文件 `.agents/context/PROJECT-CONTEXT.md`（项目红线与历史决策索引）。
3. 遇到本文件标注「细节见」的条目，按需读 `.agents/context/PROJECT-CONTEXT-DETAIL.md`。
4. 执行状态握手：`git status --short`（识别并发 WIP）+ `./uap status`（识别治理状态）。
5. 触及 `web/` 再读 `web/AGENTS.md`；触及计费/支付再读 `.agents/rules/billing.md`。

## 敏感信息边界（强制）
- 本文件与 detail 已脱敏：Root 凭据、测试账号口令、哈希、邮箱、API 密钥、融资条款一律不落版本库。
- 需要登录验证时，从系统设置服务端的揭示链路获取凭据，仅当次使用；禁回显、禁写日志/报告/夹具/提交。
- 明文只存在于本地未跟踪目录 `.workbuddy/memory/` 与 `.workbuddy-ai/memory/`，仅作本机缓存，不得作为跨账号共享源。

## 冲突口径
- 规则与红线以 `AGENTS.md` 为准；设计系统以 UDS 8.0.0（`ACCEPTANCE_READY`、`accepted=false`）为准；本文件只记录项目历史决策与踩坑事实。
- 历史条目中的旧版本口径（如「DESIGN SYSTEM 7.0」）是历史事实，不代表当前权威。

---

<!-- 来源：.workbuddy/memory/MEMORY.md -->

# uter 项目长期约定（速查）
> 只留红线 + 指针。**完整展开（含 2026-11-24 精简前全量备份）=`.agents/context/PROJECT-CONTEXT-DETAIL.md`，任何条目细节先查它**。设计权威=`AGENTS.md` §1 指向 `docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md`（UDS 8.0.0）；治理入口=`AGENTS.md` 顶部 UAP 段。

## 环境 / 仓库纪律
- 🔴 **AI 协作五项自律（`AGENTS.md`）**：①新会话/切任务先读 `AGENTS.md`+`CLAUDE.md`，前端 `web/AGENTS.md`，设计 3.0/8.0 规范，治理 `.uap/README.md`+`.uap/config/*.yaml`；②改完真跑门禁（全量 `./scripts/verify-all.sh`／`--quick`；前端 cd web=`bun run typecheck|lint|test|lint:design:strict|copyright:check|build:check`）；③验收证据=实际命令+退出码+失败名+改动文件，禁「已检查」；④先 `git status --short` 记脏区（并发 WIP 绝不混入）、`git add <路径>` 禁 `-A`、commit/push/merge/rebase/部署逐次授权、禁 `rm -rf`/`git clean -fd`、`.env`/`*.db`/`logs`/产物不进提交；⑤**缺陷处理两铁律（`AGENTS.md` §6，2026-12-02 用户要求）**：任何 bug 必先定位根因并彻底修复（复现→定位→修复→回归验证+补守卫，禁只修表象/特例规避）；用户报告一个问题（含单张卡片/组件截图）视为一类问题，必须**全 Uter 横向排查**所有同类组件/卡片/页面/渠道/模型/规则路径一次性找全修完，报告须列排查范围与逐项结果，禁"只修被截图那个"。
- 🔴 未经用户明确要求不得在 `docs/` 新增文件（`AGENTS.md:359`）。沙箱已关（`app-config.json` `sandboxSafetyEnabled=false` 勿改回）。bash 3.2 `${var}` 写全；`set -u` 空 `"$@"` 守卫。
- 🔴 **单分支模式（2026-11-06）**：只留 `main`、本地直改、不建分支/PR；force push 与自动合并 PR 禁；有 WIP 的 worktree 一律保留。**commit 前一刻必再查暂存区**（并发共享 index）。
- origin=`git@github-huxulin:hu-xulin/uter.git`（全局 gitconfig 把 https 改 gh-proxy 故**必须 SSH**；push 前 `git remote -v`、后 `git ls-remote`）；🔴公司仓 `git@github-uter` 无权勿推；pandamall=`panda-mall/uter.git`。身份=`Uter.ai <[已脱敏：提交身份邮箱见 git config]>`；pre-commit 拒=身份不对**勿 `--no-verify`**，用方须同时提交定义方。
- 🔴 **上游标识/许可证义务已清除（2026-11-11）**：LICENSE/NOTICE/README/页脚署名/locale 键/版权头全清；唯一保留=`tokenkit/tokenkit/go.mod` module path。
- Redis 容器 `uter-redis`(6379)；Docker 没起→`open -a Docker`→`./rebuild-all.sh --no-build`；别 stop/rm 项目容器。flaky 用 `go test -count=1`；类型门禁 `npx tsgo -b --force`；安全 scope=`service/security_verification.go`。
- 🔴 **本地门禁（2026-11-07）**：`verify-all.sh` Go 段前必跑 `scripts/quality/ensure-go-embed-artifacts.sh`；全量前移开 `web/dist`，跑完 `docs-web/scripts/copy-to-web.mjs` 恢复。🔴 **golangci-lint 必 v2.15.0**（存量基线 121 只拦新增）；relaykit/tokenkit 走 go vet。

## 字号 / 设计规范（细节见 detail「字号 / 设计规范展开明细」）
- 刻度真源=`web/src/design-system/tokens/typography.css` `@theme --text-*`（Tailwind v4 `--text-*` 是字号注册机制**不得删**）。
- 🔴 **7.0 阶梯（2026-11-16 勿回退到 v1.2）**：2xs12/xs13/sm14/base16/lg18/xl20/2xl24/3xl30/4xl36/5xl48；正文14/22；全站最小12px(T16)；派生档(dense/mono/md15/group)保留 v1.2。严禁 `text-uk-*`、13px 走 `text-dense`/`text-mono`、`<12→12`、`tracking-*` 移除；`text-base` 仅四类；局部放大例外仅 features/{home,dashboard,pricing,rankings} 的 xs→sm。
- 🔴 门禁 T1–T17 经 `lint:design:strict`：T12 tracking、T13 `text-foreground/NN`→`text-fg-secondary`、T14 `hover:bg-X/NN`→`*-hover`、T15 `bg-X/NN`→`*-soft`、T16 <12px、T17 任意间距。焦点环 2px 真值、装饰 ring-1 1px 保留。基线 `web/design-tokens.baseline.json`(0)只减不增、透明度 92 处已修勿回退、ALLOWLIST 空；演示色 `term-*`、代码色 `syntax-*` 不互引；装饰 `ds-decor-*`、渐变 `@utility ds-text-gradient-brand`。
- 🔴 **圆角（2026-11-16 勿回退）**：sm3/md5/lg8/xl12/2xl16/3xl20，基准 `--radius:5px`；真源 theme.css `calc(var(--radius)*N)`。`tokens.test.ts` 三方守卫。
- ⚠️ **版本口径冲突（如实记录勿臆断）**：历史条目写"现行 7.0"，当前 `AGENTS.md` §1 明示 **UDS 8.0.0 唯一权威**（报告 `UDS-8.0.0-FINAL-IMPLEMENTATION-AND-ACCEPTANCE-REPORT.md`，`ACCEPTANCE_READY`/`accepted:false`）。以 AGENTS.md 为准。

## 业务红线（细节见 detail「业务红线展开明细」）
- 🔴 **资金链路（2026-11-07）**：SQLite DSN `common/database.go:64` 含 `_txlock=immediate`+busy_timeout+WAL，勿把「跳过行锁」误判竞态；支付/余额/计费高风险须专项测试+独立审查。
- 🔴 **option** 权威 `common.OptionMap`；`/api/status` 单一源 `statusQueryOptions`。🔴 **降本V2** 模型保真，`ApplyArbitrage`/`ApplyCascade`/`ComplexityRouting`/`RouterLM` 恒 no-op。
- 🔴 **渠道同步固定每 10 分钟**（`DreamRouterSyncHour` 废弃）；C 类分层计费删陈旧 `ModelPrice`（键存在即 usePrice，写0触发免费逻辑）。
- 🔴 **能力矩阵（2026-11-20）**：`UpstreamProviderForChannel` 先判类型——`ChannelTypeUter`(60) 恒 `uterProviderDescriptor`（八维 SUPPORTED）即使 BaseURL 是 dreamrouter；同步诊断按**主机**分发。
- 🔴 **百炼官方价（2026-11-20）**：目录价=官方价→`tiers`+镜像 `channel_price(_tiers)`，source=`bailian-official`；自动写售价 `SeedBailianInternalPricing`+每分钟兜底+启动重算，从不覆盖人工/batch/schedule 价。多档→tiered_expr；峰谷→hour()；TTS每次→per_call、每万字符→per_1M；变体价→`component_prices`。仅无价/ASR按时长/qima_*图片/同模型多按次价 保留 needs_review。
- 🔴 **渠道创建（2026-11-23）**：草稿由前端 `createDraftChannel` 幂等自动创建/刷新（PUT 更新+promise 去重），禁"生成草稿渠道 ID"按钮；触发=创建态+百炼/canAutoProvision/Uter Route（Uter API 多 key 除外）。
- ⚠️ 并发会话同改 pricing 文件：编辑前重读、提交前核对 git log/mtime。插件 `pkg/jsplugin`：`requiredCapabilities` 是版本契约非 ACL，新 host API 必套 `jsonStateBudget`。i18n 同步 7 份+`check-i18n-keys`（**不覆盖 .mdx**）。
- **融资**：国沄控股现金 **[已脱敏：融资条款见本地未跟踪记忆]**入股 **[已脱敏：融资条款见本地未跟踪记忆]**（旧 [已脱敏：融资条款见本地未跟踪记忆]/[已脱敏：融资条款见本地未跟踪记忆]/[已脱敏：融资条款见本地未跟踪记忆] 作废）；工商缺失标【待补充】。🔑 Root=`Uter.ai`/`[已脱敏：Root 凭据见本地未跟踪记忆]`（只许登录不得改，明文在 gitignore 的 `.workbuddy/`）。其余见 detail。

## 渠道/定价一致性（2026-11-24，细节见 detail）
- 🔴 **Uter Route(65) 模型清单以定价目录为权威**：`fetchChannelUpstreamModelIDs` 走 `service.FetchUterRouteUpstream`(`/api/pricing`)，禁裸 `/v1/models`。测试=`controller/channel_upstream_update_test.go::TestFetchUterRouteModelsUsesPricingCatalogNotRawModelList`。
- 🔴 **渠道变更必失效前端 `['pricing']`**：`lib/channel-actions.ts::invalidatePricingQueries` 挂全部 16 处 lists() 失效后 + `use-channel-mutate-form.ts` onSuccess。
- 🔴 **吸顶表头不透明**：`data-table-page.tsx` renderDesktop 的 tableHeaderClassName 恒含 `[background-color:var(--table-header)]`。
- 编号：65 Uter Route 唯一（60 Uter.ai、64 Uter-API、61 任务插件），logo 同 Uter.ai（`channel-utils.ts` 65:'Uter'）。
- 🔴 **「表达式占位价劫持」事故链（勿回退）**：写侧 `8eb4d6832` 让 UterRoute host 也走 generic `newapi:/api/pricing` 同步→无折扣上下文把官方价写成渠道价+生成 `tiered_expr`(×1.1) 双身份行；选侧 `model/pricing.go::loadChannelInternalPrices` 里 tiered_expr 占位 `inputUSD=1` 恒赢绝对价→毒化定价页。修复=`channelPricePreferred`（绝对价优先）+byChannel/best 统一；写侧守卫=generic 内 `IsUterRouteHost` 跳过+主机改走 provider 解析器（Uter-API 守卫 HEAD 已有）。**根治待：守卫提交+`./rebuild-all.sh --no-cs` 重建**（重建前每 ~6h 复发，清理前备份 `/tmp/newapi-dirty-rows-backup-*.sql`）。现 `UpstreamProviderForChannel` 已映射 'uterroute' 使计费精确匹配。
- 🔴 **图标扩展名恒 `.mjs`（2026-11-26，勿回退 `.js`）**：`web/src/lib/lobe-icon.tsx` 的 webpackInclude 正则+动态 import 模板必须与已装 `@lobehub/icons@5.23.1`（`es/` 下 2339 个 `.mjs`、0 个 `.js`）一致；`.js` 会让渠道/定价卡片/厂商 logo 全部降级成首字母圆点。守卫=`web/src/lib/__tests__/lobe-icon.test.tsx` 的「解析到真实存在文件」用例。
- 🔴 **批量定价规则保存必同步 React Query 缓存（2026-11-29）**：`channel-pricing-panel.tsx` 的 `saveConfig.onSuccess` 必须 `setQueryData(['channel-batch-pricing-config', channelId], config)`（+invalidate），否则后端已写入但重开抽屉先用旧缓存完成一次性回显，refetch 新值被 `lastHydratedChannel` 守卫忽略（0.3→重开仍 0.6）。守卫=`batch-pricing-persistence.test.tsx` 同 QueryClient 重开用例；勿删一次性回显守卫（防打字被 refetch 覆盖）。
- 🔴 **渠道视图卡片维度缺失（2026-11-29，勿回退）**：`features/pricing/lib/channel-view.ts` 的 `applyChannelPrice` 必须「渠道行有该维度才覆盖，缺维度保留全局模型值」（原 `price.X || undefined` 会清空全局维度）；`officialEntry(price, globalOfficial)` 必须基于全局官方价逐维叠加（原 `?? 0` 填充会让 ratioOf 过滤 0、维度消失）。口径真相源=`relay/helper/price.go:295-317`（渠道有则覆盖、无则 fallback 全局 ratio）。官方基准用 `positiveRatio`(>0) 守卫，与 `getOfficialPresetTokenUSD` 的 model_ratio>0 契约一致。案例：gemini-4-neon 丢 Audio Input、gemini-3.6-flash 丢 Cache Write。守卫=`pricing/__tests__/channel-view.test.ts` 两条用例。对所有渠道生效。
- 🔴 **官方价来源唯一 + 详情页抓取（2026-11-29，勿回退）**：官方价优先级=大模型官网>Models.dev>LiteLLM>上游渠道（获取与准确性同序）。**来源唯一**：一个模型的官方价整体由最高优先级来源决定，`service/mergeOfficialReferences` 与 `controller/mergeOfficialPriceSources` 必须保持**整行 first-wins**——缺维度宁可为空，禁止跨来源拼接（曾误改维度级合并被用户否定，已回退）。守卫=`service/vendor_official_pricing_dimension_test.go`。**详情页抓取**：`officialPricingSource.detailVendor` + `vendorDetailProfile`（parsers）按模型名进官网详情页取全量维度，详情条目**整体替换**同来源总表同名项（非跨源拼维度）；已实现 Anthropic/OpenAI/Gemini，真实抓到 36/12/41 模型。缓存 5m/1h 维度非必需——解析器 `if >0 才写`，缺维度仍返回有效价（守卫 `TestModelDetailPricingToleratesMissingCacheDimensions`）。**md 优先**：`fetchOfficialPricingDocument` 对非 `.md` URL 先试 `url+".md"`，仅 `looksLikeMarkdown` 才用、否则回退（有些站点 `.md` 返回 HTML/404）；百炼渠道同步本就用 `model-pricing.md`。🔴 **百炼管道表格**：`parseBailianPricingMarkdown` 开头 `bailianPipeTablesToHTML` 转管道表为 HTML `<table>`，`normalizeBailianPageModel` trim 加反引号——否则新版 `|...|` 价格表（含缓存命中价）整张被跳过（实测 input_token_cache 0→6）。实测官网结构：仅 Anthropic/OpenAI/Gemini 有含价详情页；Alibaba/Z.AI/AntLing/ByteDance 详情页无价；DeepSeek/Kimi/MiniMax/Meta/StepFun/Tencent 纯单页或 JS 渲染。用户策略=修全量维度解析、不引入浏览器渲染。遗留：alibaba-intl/bytedance/meta/tencent 抓到 0 模型。守卫=`service/vendor_model_detail_test.go`。

## 用户指南截图（2026-11-24，勿回退）
- 🔴 截图账号=隔离栈副本 `U100000004`/`Test`（id51、role1 普通用户、email 空）；**任何截图不得出现邮箱**，生产/Test123 账号禁用。
- ⚠️ `phase2-test-stack.sh start` 每次重拷生产库覆盖种子——`/tmp/seed-userguide.sql` 必在 start 后重放+`redis-cli -p 6380 FLUSHDB`，勿再走脚本重启。
- 主题 localStorage `newapi:theme:v1:mode`=light|dark；语言 `i18nextLng`=en|zh；输出 `web/public/user-guide/{en,zh}/<slug>/{light,dark}/NN-name.webp`；fr/ja/ru/vi 共用 en 图、zh-TW 共用 zh 图。
- 章节顺序真相源=`web/src/features/docs/native/user-guide-identity.ts::USER_GUIDE_CHAPTER_SLUGS`；mdx=`web/src/docs-content/user-guide/<lang>/<slug>.mdx`（7 语言）；无自动截图脚本，流程见 detail。


<!-- 来源：.workbuddy-ai/memory/MEMORY.md -->

# UTER 长期约定（精简红线索引）

> 完整历史与细节见 `.agents/context/PROJECT-CONTEXT-DETAIL.md`；过程见 `YYYY-MM-DD.md`。本文只留「违反就会出事」的条目。

## 语言与交付
- 思考过程与全部输出必须简体中文；例外仅限代码、命令、路径、标识符、错误消息原文、无通用中文译名术语、用户明确要求引用的英文原文。每次开始工作自检语言，发现英文立即改正并承认。
- 🔴 **项目名拼写红线（2026-12-11 用户要求写入跨项目 / 跨账号记忆）**：项目 / 品牌名只有 `Uter`（标题、句首、专名）或 `uter`（路径、命令、小写标识符），正确拼写为 U-t-e-r，中间只有一个 `t`。严禁在自然语言、报告、提交信息、任务描述、UI 文案和新增代码标识符中使用多一个 `t` 的错误拼写；发现即改正。2026-12-04 `5511ce505` 曾在定价比较 API 与审计文档中首次误命名并被后续提交扩散，2026-12-11 已全量修正并新增 `scripts/check-project-spelling.mjs` 静态门禁（`verify-all.sh` 每次执行）；不得为「兼容历史契约」回退旧写法。
- 🔴 **多语言边界（2026-12-06 用户最终明确，覆盖同日早先的宽口径）**：多语言**只适用于 Uter 前后端 UI 面向用户的文字**（UI 标签/按钮/错误态/不可用原因/toast/枚举文案/描述）。前端走 `web/src/i18n/locales/{en,zh,zh-TW,fr,ru,ja,vi}.json` 七份 + `t()`，门禁 `bun run i18n:check`；后端用户可见消息走 `i18n/` en+zh。缺任一语言即未完成，须列改动 locale 文件与门禁退出码。**所有 `.md` 类型文档（报告/SOP/指南/审计/证据/说明）只需要中文版即可，不做多语言**，禁止为 md 报告生成多语言摘要/译本。「先英文后补翻译」在 UI 文案上仍禁止。
- 交付逐项列编号/状态/文件/根因/命令退出码/回归/未解决项；未执行测试标注「未执行」；禁删测试、放宽断言、忽略错误关问题。
- 改代码不能影响已有功能和数据；有影响必须先取得用户授权。

## 根因修复与同类排查
- 任何 bug 先定位真正根因，一次性彻底修复：根因链、同类全实例、源头修补、回归锁因、全量门禁五项缺一不可；禁「发现一个补一个」。
- 用户报告问题必须全仓按同类组件/渲染函数/契约/数据源枚举清单、逐项核对、统一修复，并给出「同类实例清单+每项状态」；只修点名实例验收 FAIL。

## 测试矩阵
- 字段/表单必须按输入来源、值形态、字段联动、状态流、端到端五维 `test.each` 矩阵覆盖；精确断言结果值，禁止 `toHaveBeenCalled()` 即通过；禁止只补单条复现。
- 模板：`web/src/features/channels/components/__tests__/channel-wizard-uterapi.test.tsx` 的 `NameInputCase[]` + `test.each`。

## 账号、数据、并发
- 唯一 Root 与登录验证凭据取系统设置服务端选项，细节见 `.agents/context/PROJECT-CONTEXT-DETAIL.md`；禁创建账号、改密码哈希、绕过登录插数据；账号不可用即停下告知。
- 浏览器登录凭据从系统设置揭示链路获取，仅当次使用；禁回显或写入日志、报告、夹具、提交信息、项目记忆。
- 运营手填数据（图标/名称/简介、渠道与页面配置、支付参数）禁自动替换或批量订正；同步只给新建记录初始值。
- 本机有并发会话：提交前 `git status` 核对，禁 `git add -A`；提交后核对 `git show` 仅含预期文件。

## 安全与密钥
- 查询/复核异常一律 fail-closed；计费动账与 quota 原子 CAS，失败释放抢占并回改 quota。
- 密钥只能用户手动生成/配置：监测唯一入口 `service/upstream_monitor_secret_guard.go#configuredMonitorSecret` 与 `setConfiguredAPIKeyHeader()`；空/掩码/占位 fail-closed；禁代码或 AI 自生成。唯一例外是用户授权的 pin 派生 `sk-<配置key>-<channelId>`，必须基于配置解密密钥。静态守卫 `TestMonitorModuleHasNoGeneratedSecretPaths` 禁生成调用与硬编码 `sk-` 字面量；新增请求路径必须复用入口并补测试。
- `SecretInspection` 不回显；夹具/注释禁形似真实密钥；GitHub secret scanning 全历史需单独 PATCH alert resolve。
- 公开仓库中的 `docker-compose*.yml` 禁写任何凭据字面量；密码统一用 `${VAR:?}` 注入且缺变量 fail-closed，发布端口绑定 `127.0.0.1`；DSN 占位行触发扫描时只允许带 owner/有效期的 `git-sec-allow` 行级豁免，禁改全局规则。
- `router/api-router.go` 新面板路由必须同步 `middleware/access_token_routes.go`。

## 证据批次与门禁
- 源码指纹稳定后才可运行 `qe-evidence-batch`；`QE-EVIDENCE-BATCH.json` 须 `COHERENT` 且 `source_drift_detected=false`，再 `qe-verify-batch` 得 `COHERENT_VERIFIED`。禁单独生成器即宣称有效；禁无 lock 调 `currentExecution()` 做只读检查（用 `current-execution.json`）；禁手改报告 execution_id。
- 批次卡必须保留 `startExecution()` 冻结身份，禁止 `bindExecution()` 覆盖；CI 自检与验证器按批次卡比对，错绑 exit 1/FAIL。
- UAP 在 `.uap/`，入口 `./uap`；`overall_status=PARTIALLY_VERIFIED`，不得报最终成功；BLOCKED 须标明 `ENVIRONMENT_UNAVAILABLE`/`AUTHORIZATION_REQUIRED`。AES=`PARTIALLY IMPLEMENTED`。全量门禁约 9–10 分钟。

## 价格治理
- 🔴 优特-Router 角标唯一公式=⑥优特售价 ÷ ③优特原价：后端 `controller/pricing_comparison.go` 以当前渠道行的 `card_original_price` 为唯一分母，`service/pricing_comparison_engine.go` 从 `billing_expr` 首档取⑥并计算；前端 `DiscountTag` 只消费 `verification_status=VERIFIED` + `freshness_status=CURRENT_VERIFIED` + `badge.visible=true` 的结果，不做本地比价。③缺失时角标 fail-closed 隐藏，禁止回落官网原价、②渠道原价或④渠道售价。回归锁 `TestUterRouteBadgeRatioIsOnlyUterSaleOverUterOriginal`。
- 唯一显示契约 `model/pricing.go#channelPriceDisplayView`；顶层与 `channel_prices` 字段级一致，禁第二套转换。
- 已配置渠道价（含 `tiered_expr`）压过全局 `billing_setting.billing_expr`；顶层 `QuotaType=0`，用 `BillingMode/BillingExpr` 表达阶梯价，内部 mode 4 不外泄。
- 官方参考价来自同一渠道行 `normalized_pricing`；`overlayChannelOfficialPrices`/`applyChannelView` 不得因 tiered/quota_type 跳过。
- 官方价分母全局唯一：切换渠道不得改变同一模型的官方基准。渠道行仅在全局缺失且 `official_verified=true` 时建基，或在同基准（1% 容差）下只补缺失维度；未验证行的 `official_tiers`/`official_per_second_usd` 不得进入角标。后端门控 `controller/pricing.go#guardedOfficialEntryFromChannelPrice`，前端 `channel-view.ts#officialEntry` 必须同构；`discount_plus 0.1` 真实溢价不得误判为算法错误。
- DreamRouter/Uter Route 统一按定价卡片详情取价：Uter 为 `default` 组，渠道价只取 `auto_groups` 与 `enable_groups` 首个交集分组倍率，禁多组猜最低；参考价受 `REFERENCE_PRICE_BILLING_NOT_AUTHORIZED` 门禁。按秒模型只写 `official_price_per_second`，不除 2、不写 `model_ratio`。定时同步/批量重定向必须 mapping-aware。
- 改定价必跑 `model/pricing_channel_view_test.go`、`controller/pricing_source_test.go`、`web/.../channel-view.test.ts`、`go test ./model/ ./controller/ ./service/`、前端 `npx vitest run src/features/pricing src/features/channels`（用户 2026-12-03 确认 `vitest run` 为唯一测试真源，禁用 `bun test` 口径）；本地 `:3000` 旧二进制不自动生效，未授权不得 restart/kill。
- Uter-API 编辑态模型增删必须由表单显式传 `models` 给价格 seed 接口并按 `channelId+group+sorted(models)` 触发；目录预览只裁剪展示，不能替代价格行同步。历史价格行保留，靠当前模型过滤展示，禁为「同步」删除价格行。
- 官方缓存读/写维度缺失（`glm-5.3-prime`、`qwen3.8-max-0902` 官方列显示 `-`）**维持现状**：百炼定价页声明不含缓存单价，规则在《上下文缓存》页（显式创建 125%/显式命中 10%/隐式创建 100%/隐式命中 [已脱敏：融资条款见本地未跟踪记忆]），我方未接该源；不按规则自动推导、不自动补 preset，等运营在定价配置维护缓存倍率（用户 2026-12-03 明确）。
- 任务计费折扣角标口径：多档三元表达式按**价格表第一个档位**比价，官方档位必须按条件值匹配同档（`qima_output_1k`↔`1k`、`720P`↔`720P`），禁按官方数组下标 0 对齐（档位顺序会被重排，happyhorse 会得 ×1.6 假溢价）；`quota_type=2` 无表达式时用 `channel_internal_per_second_usd` 兜底。实现 `web/src/features/pricing/lib/price.ts#getTaskFirstTierRatio`。
- 上游监测 full_chain 对账：Uter-API/Uter Route 走 ratio 路径 `round((P+CR×cacheRatio+CW×ccRatio+C×completionRatio)×modelRatio×groupRatio)`（不除 1e6，**不存在「Claude 2x 系数」**），契约在 `PriceContract` 而非 `BillingExpression`；冻结 usage 与探针响应口径不同（Claude 语义 prompt 只记 base、cache 另记），必须先按日志 `usage_semantic` 归一化再逐维比对，禁直接比 `prompt_tokens`。实现 `service/upstream_monitor_billing.go`、`model/billing_usage_semantic.go`。
- 监测预算：文本/图片/视频单模型上限 $0.001/$0.01/$0.1（strictly less），standard 深度实际 4 次付费请求（除数用 4）。**禁止把累计花费做成硬停或把模型上限压到模态 cap**：xxapi 短提示可报 70887 input tokens，首次请求后硬停会让 math/注入/计费对账全部跳过，full_chain 退化 static。花费只记录审计；超上限须从渠道分组/上游 usage 侧解决。注入检测按肯定式泄露+拒绝语境判定，禁裸子串 `system prompt`。
- 省 token 三层节流：standard 把数学并入主 chat（付费 chat 3→2 次，full 保留独立数学）；`probeUsageAnomaly` 命中后**只跳过注入探针**（标 skipped、注明非安全通过），**计费对账永不跳过**；同任务同模型 5 分钟复用旧报告，验证重跑必须带 `{"force":true}`。硬预算拦截已证明会破坏 full_chain，禁再用。
- xxapi input token 1900–70887 根因：OpenAI `prompt_tokens` = base + cache_read + cache_creation，上游服务端注入 Kiro 类缓存上下文（cr≈8051/cc≈1812），**不是虚报**；网关按 Claude 语义分维度计价实扣 ~$0.001，按 prompt_tokens×input 单价估出 $0.039 是错误口径（差 27 倍）。成本判定必须用 `billing_cost_breakdowns.amount_usd` 真实结算，禁拿 OpenAI prompt_tokens 当全价 input。
- 直连原生协议边界：仅 xxapi.ai 的 Claude 直连 chat 探针优先 `/v1/messages`（已配置密钥经 `x-api-key`+`anthropic-version`），原生 400/404/405/422/501/传输错误才回退 OpenAI，401/403/429/5xx 禁重试；HTTP 200 后 SSE 空流且无任何内容/usage/数据帧时超时可回退，已有部分内容禁回退以免重复计费。经 Uter 网关计费腿、其他上游、非 Claude 模型协议不变。原生 `upstream_cache_*` 是上游 telemetry，禁覆盖来自冻结快照的 `cache_read_tokens`/`cache_creation_tokens` 结算维度。

## 计费对账防复发标准（2026-12-03 用户授权写入）
- 唯一计费契约：冻结快照必须同时冻结 `price_contract`、`billing_expression`、`usage_breakdown`、`usage_semantic`、`group_ratio`；对账只从唯一契约函数推导理论 quota，契约缺失/解析失败 fail-closed，禁只读 `BillingExpression`。
- 成本与收入必须同腿配对：仅 Uter 网关计费腿产生收入；直连探针成本仅作监测审计，禁配给网关腿收入；配对键含请求 ID、模型、时间窗口、token 形态、账单行来源，禁按行序/金额猜配对。
- usage 先归一化再比较：Claude 原生 `input_tokens` 是 base、cache 单独记；OpenAI `prompt_tokens=base+cache_read+cache_creation`；必须按 `usage_semantic` 归一化逐维比对，禁直接比两种语义的 `prompt_tokens`。
- 成本真值只用 `billing_cost_breakdowns.amount_usd`；禁 `prompt_tokens×input 单价` 估算成本。`x1.6/x2.5` 是采购分组倍率，只影响毛利水平，不代表真实计费变错。
- 报告收入/成本/毛利/合计必须由数据库字段自动生成，禁人工复制合计；每次验证须同时记录冻结快照、实扣 quota、上游账单行、配对依据。
- 监测前必须核对运行二进制含修复符号/指纹，防源码已修但旧二进制生效；监测异常超预算只标 `usage_anomaly=true` 审计，禁硬停破坏 full_chain。
- 回归门禁固定覆盖 ratio 契约、usage 语义、cache 维度、原生协议回退、真实结算成本异常、注入误报与 token 膨胀；禁删测试或放宽断言使问题消失。任何新对账路径必须补同类矩阵与静态守卫。
- Uter-API / xxapi.ai 账单的 `$` 是「额度美元」（¥1 到账 $1 面值），不是真实美元；与 `billing_cost_breakdowns.amount_usd` 比较前必须按 `real_usd = credit_usd × 充值成本率 ÷ USDExchangeRate` 归一。充值成本率真源=系统设置→渠道管理→优特-API（默认 `1.0304`，实测 ¥51.52 到账 $50），汇率真源=`operation_setting.USDExchangeRate`；唯一换算函数 `service/uterapi_credit_exchange_rate.go#UterAPICreditUSDToRealUSDFactor`，零/负/NaN/Inf fail-closed，仅 Uter-API 或 base URL 含 xxapi.ai 的渠道可用。导入开关 `credit_usd_to_real_usd` 只在显式启用时改发票幂等指纹，历史发票身份不变；禁止拿额度美元直接减真实美元、禁止手写换算或为凑 MATCHED 改金额/放宽断言。SOP：`docs-dev/channel/UPSTREAM-BILLING-CREDIT-USD-SOP.md`。
- 采购合同口径（2026-12-06 用户明确）：采购价目前按渠道价采购，计价规则按上游渠道规则；`channel_model_pricing.purchase_pricing` 是这套渠道价/上游规则的镜像快照，不是另谈的议价合同。`verified` 只表示该镜像已被真实账单证据确认，不得据此另造采购价、改售价或覆盖运营手填价格；确认时必须带证据并保留原价格表达式。`purchase_cost` 闭合仍要求冻结快照 `PurchaseVerified=true` 且成本行 `verified=true`、`issue=""`。
- 供应商账单行配对判据（2026-12-06 修正）：`reconcileSampleByRequestId` 以**同 request_id + 逐维 token 一致**为 MATCHED 依据，金额差异只写 `DifferenceUSD/DifferencePct` 供审计，不得因系统性补贴差异（实测 2–3%）把真实账单误判为 MISMATCHED；偏差超过 `supplierInvoiceAmountAnomalyPct=10%` 才判异常 fail-closed。禁止为凑 MATCHED 改金额或放宽用量校验。无 request_id 的近似配对仍走严格 0.1% 容差，两套语义不可混用。
- 报告四级链重算（2026-12-06 新增）：`POST /api/upstream-monitor/reports/:id/reverify` → `service.ReverifyReportBillingChain`，用报告里已冻结的同一 request_id 重读快照/成本行/MATCHED 账单行，只更新 `billing.verification` + `billing_stages`，不改 score/verdict/dimensions。供应商账单行常在报告生成后才到，而 `force=true` 每次生成新 request_id，靠重跑永远补不上 supplier_invoice；必须走重算接口，禁止重跑刷报告或手改数据库。缺快照/成本行/MATCHED 账单行一律 fail-closed。
- 采购合同确认粒度是**渠道级**（2026-12-06 用户明确：整个 uter.api 渠道采购合同一样，不需要单个大模型确认）：唯一入口 `model.ConfirmChannelPurchaseCostWithAudit` → `POST /api/channel/:id/purchase_cost/confirm`，一次事务覆盖整条渠道带镜像的价格行。金额仍逐行取各自镜像、绝不跨模型复制；每行独立过资格与授权校验，不合格行按原因码 `SKIPPED`；无任何一行可确认时整体回滚且不写成功审计；审计动作 `CHANNEL_MANUAL_CONFIRM` 与单模型 `MANUAL_CONFIRM` 区分。单模型入口仅作例外保留。

## 手动模型边界与自动定价
- 手动选择模型边界（2026-12-10 用户裁决修正，原「绝对边界、不得增删」表述作废）：自动/定时/目录同步不得把手动选择范围外的新上架模型自动加入；但手动选择范围内已在的上游下架模型必须自动删除（`controller/channel_upstream_update.go`，前提 `schedule.Enabled=true`，与 `ModelListMode` 无关）。`ModelListMode=upstream` 的显式 opt-in 才允许自动加入新模型，且增删条件必须对称。真值 `service/channel_batch_pricing.go`。检测间隔按渠道配置，存 `ChannelPricingSchedule.detection_interval_minutes`，全局 cron 仅作执行引擎。
- 自动定价唯一规则是 `channels.settings.batch_pricing_config`；隐藏 `ChannelPricingSchedule` 的 basis/mode/value 不得参与；无有效规则或空模型 fail-closed。
- Uter-API/Uter Route 走各自授权门禁，不得由 newapi 通用同步覆盖；`pruneHiddenUterRouteModels` 只标 `needs_review` 清自动售价，不改 `channel.Models`/删价格行。

## 模型标注边界
- 被替换/无官方价/无渠道价三类标注只适用于对外渠道；内部渠道不标注、不按替换日志取消选中或过滤，禁止自动订正。内部渠道 22 的 `sf-qwen3-8b` 属此豁免，不是缺陷（用户 2026-12-03 明确）。

## 渠道创建
- 🔴 **优特自建渠道编辑入口（2026-12-11 用户要求写入跨项目/跨账号记忆，避免每次都找错）**：
  - **唯一入口**：侧栏「设置」→ **系统管理** → **渠道管理** → **渠道设置**（路由 `/system-settings/channel-settings`）。
  - **不要进**「管理 → 渠道」（路由 `/channels`）：那是 relay `channels` 表的普通渠道页，只有 22/23 两个内部渠道，**看不到也编辑不了**四个优特渠道——这是每次都找错的地方。
  - 搜索关键词：`渠道设置`、`系统管理`、`渠道管理`、`/system-settings/channel-settings`、`Claude-Basic`、`优特-Router`。
  - 四个优特渠道在「渠道设置」页的位置（侧栏「渠道管理」展开后逐个列出，settings id 从 `ChannelSettingIDBase=2000` 起）：

    | 渠道名（侧栏/卡片） | settings id | 类型号 | 协议身份 |
    |---|---|---|---|
    | 优特-Router | 2001 | 1002 | `uterroute` |
    | 优特-Claude（卡片名如 `Claude-Basic`） | 2002 | 1003 | `uterclaude` |
    | 优特-GPT | 同段新建（按列表实际 id 为准） | 1004 | `utergpt` |
    | 优特-Bailian | 同段新建（按列表实际 id 为准） | 1005 | 优特品牌 Bailian |
    | 优特-API（旧名「优特订阅」） | 同段新建（按列表实际 id 为准） | 1001 | `uterapi` |

    > 2026-12-11 实测：当前库内只有 2001 优特-Router(1002)、2002 Claude-Basic(1003) 两个。
    > 未创建的渠道不要在文档里编 id，一律以渠道设置页列表与 `select id,name,type from channel_settings` 为准。

  - 操作路径：渠道设置页 → 点卡片「打开菜单 → 编辑」（或侧栏点渠道名）→ 六步向导：连接与模型 / 价格与定价 / 检测与更新 / 路由与映射 / 请求与响应 / 其他与确认 → 右下「更新渠道」。
  - id 空间不可混用：`channel_settings` 表（id ≥ 2000）与 relay `channels` 表（22/23）是两套；后端一律走 `model.GetChannelByIDForPricing` / `GetChannelSettingAsChannel`。
    - 🔴 **优特-Router 价格预览表列口径（2026-12-11 用户最终裁决，仅限优特-Router，覆盖早先「四品牌统一 / 五价 / 含优特售价 / 含计费表达式」表述）**：`SixPricePreviewTable` 只对优特-Router（1002 / `uterroute`）展示六列——①官网原价（从大模型官网直接获取的官方价）、②渠道原价、③优特原价、④渠道售价、⑤优特进价、折扣比例（④÷②×10，中文按「折」）；**不展示⑥优特售价，也不展示计费表达式**。其他渠道各有自己的一套价格计算逻辑与列口径，禁止套用本规则。⑥优特售价仍由 `internal_pricing` 承载定价规则与计费契约，`needs_review` 行由 `pricing_status` 阻断自动计费，禁止靠清空价格字段实现展示口径。🔴 根因修复：生成器 `service/upstream_uterroute.go`、落库 `UpsertChannelOfficialPricingInTx`、启动闸 `EnforcePricingReviewGate` 三层均不得清空⑥优特售价；唯一计费门禁是 `ChannelPricingBillableReason`。`gemini-3.1-flash-lite` 分组行回归=`TestUterRouteGemini31FlashLiteReviewGroupKeepsSaleContract`。
    - 🔴 **官网原价展示化（2026-12-11 用户裁决，仅限优特-Router，覆盖早先所有多渠道统一/参考价/交叉校验门禁表述）**：官网原价只用于展示，**不参与任何对比、审核判断或计费门禁**；倍率推导/历史快照来源只保留 provenance，不得写 `needs_review`、`REFERENCE_PRICE_BILLING_NOT_AUTHORIZED` 或清空⑥优特售价。唯一计费门禁仍是 `ChannelPricingBillableReason` + `pricing_status`。实现收敛在 `model.officialPricingNeedsReview`、`model.applyOfficialCrossCheck`、`service.recordUterRouteReferencePriceProvenance` 与 `service.genericOfficialPricing`。定价详情页「基础价格」是未乘分组倍率的计费链基础价（优特-Router 六价口径中的渠道原价，`card_original_price`），文案不得再称其为官网原价。
- 🔴 优特-Router 完全镜像 Dreamrouter 的唯一规范：`docs-dev/pricing/UTER-ROUTER-DREAMROUTER-FULL-MIRROR-SPEC.md`，仅适用 `provider == "uterroute"`（渠道类型 1002）。六价唯一标准术语：官网原价 / 渠道原价 / 优特原价 / 渠道售价 / 优特进价 / 优特售价；此前命名作废。金标准样例为 `claude-fable-5/ccmax`：渠道售价 `$5.5 / $27.5`、折扣展示 `-45%`、优特售价 `$6.5 / $32.5`。禁止本地取最低 `group_ratio` 代替上游卡片分组，禁止把其他渠道公式套用到优特-Router。
- 🔴 **五渠道完全隔离（2026-12-12 用户裁决，覆盖此前“三渠道共用/家族共用”表述）**：
  - 优特-Router（1002 / `uterroute`）独立 Dreamrouter 计价规则与文档。
  - 优特-Claude（1003 / `uterclaude`）独立计价规则，唯一真源 `docs-dev/pricing/UTER-CLAUDE-PRICING-SYSTEM-ANALYSIS-20261211.md`。
  - 优特-GPT（1004 / `utergpt`）独立计价规则，唯一真源 `docs-dev/pricing/UTER-GPT-PRICING-SYSTEM-ANALYSIS-20261211.md`。
  - 优特-API（1001 / `uterapi`）独立计价规则，唯一真源 `docs-dev/pricing/UTER-API-PRICING-SYSTEM-ANALYSIS-20261211.md`。
  - 优特-Bailian（1005 / `uterbailian`）独立计价规则与凭据，禁止并入优特-API 或任何其他渠道。
  - 旧合并分析文档已按用户裁决删除，禁止重建或引用；任何渠道不得从其他渠道文档推导价格。
  - 禁止跨渠道共用价格公式、折扣加点分母、汇率/成本率来源、provider scope、凭据槽位、分组目录、价格预览规则、核验器、测试夹具、浏览器证据；不存在“通用兜底”。未知渠道或 provider 一律 fail-closed。
  - 代码入口按渠道独立命名：`ResolveUterAPISlotForGroup` / `ResolveUterClaudeSlotForGroup` / `ResolveUterGPTSlotForGroup` / `ResolveUterRouteSlotForGroup` / `ResolveUterBailianSlotForGroup`；`batchDiscountPlusExpressionFactorForUterAPI` / `ForUterClaude` / `ForUterGPT` / `ForUterRoute` 分别实现。
  - 优特-Claude 折扣加点必须加到**真实渠道折扣**（示例 0.13 + 0.07 = 0.20），不得加到 `group_ratio=0.9` 得 0.15；优特售价随折扣一并重算。
- 先读 `docs-dev/channel/CREATE-CHANNEL-SOP.md`；凭据来自运营 Excel 逐格读取，禁写文档/日志/记忆。关键坑见详情文件。
- publish 成功必须响应 `success=true` 且复核 `status=1`、草稿清、`pricing_mode=CHANNEL_SCOPED_ACTIVE`、已选模型数=可计费价格行数；HTTP 200 或出现在列表不算。`PRICE_MISSING`/`CHANNEL_DRAFT_PRICING_NOT_BILLABLE` 按返回模型名移除未授权模型，禁手工造价格行。

## 设计系统
- 模型卡片只用模型自己的彩色 product logo，缺则首字母；`vendors.icon` 只用于供应商展示，禁注入 `models.icon`。
- 字号真值仅 `typography.css` `@theme`；任何字号改动必须先获用户明确授权，授权一次仅覆盖当次范围。正文禁 `text-base`。
- 焦点环贴边 `outline-offset:0`、全站恒 2px（`--ds-focus-ring-width:2px`），组件用 `focus-visible:ring-2`；禁按过时 1px 记录改 ring-1。
- 导航选中态用 `text-sidebar-active-foreground` + `bg-primary-subtle`，禁 `text-primary` 与 `leading-*`。
- 两字按钮左右各 30px（`--ds-button-2char-padding-x`，`Button` 自动识别）；带图标 pl/pr 同变量；三字/英文/数字/纯图标保持档内边距。
- 品牌色只声明在 `brand-colors.ts`；首屏渐变恒 `#60a5fa / #a78bfa / #a855f7`，不得为 AA 改深。

## 支付
- 订单标题金额为实扣人民币；微信 v2/v3 `scene_info` 不同；两条官方直连落网关金额快照。
- 支付宝请求签名含 `sign_type`、异步验签排除 `sign`+`sign_type`；微信回调串 `timestamp\nnonce\nbody\n`；查单验签用业务节点原始 JSON 字节。
- 前端金额禁 `Math.floor`，统一 `toPayAmount`；`return_url` 跟随当前站点，`notify_url` 优先备案域名。
- 查单四分 `success/pending/unpaid/closed`；`TRADE_NOT_EXIST`→`unpaid` 不改状态，`TRADE_CLOSED` 才终态；入账三路统一走 `applyAlipayQueryResult`，禁放宽 `topup_gateway_contract_test.go` 断言。

## 构建与同步
- 会话提示 cookie Go `new_api_has_session`，前端同时认 `new_api_has_session`/`uter_has_session`。
- 3000 由 launchd 托管，Redis 不通即退出；`rebuild-all.sh` 的 `rm -rf dist` 会被删除保护拦截，用 `mv` 移走再构建；浏览器验证用 `localhost:3001`；不要 kill 本地 3000/3200/6379。
- new-api 不能 merge，按 feature 逐条移植；上游 `docs/` 对应我方 `docs-dev/`，i18n YAML 与前端 JSON 两套；未移植 `880211326`。
