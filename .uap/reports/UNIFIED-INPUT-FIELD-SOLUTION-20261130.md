# 系统管理输入框统一行为解决方案（决策稿 + 执行记录）

> 日期 2026-11-30 · 状态 `PARTIALLY_IMPLEMENTED`（P0 + P1 已执行，P2 待授权）
> 依据：三份只读现状调查（渠道分组 / 系统设置其他模块 / 后端 option 与揭示契约）+ 生产库只读核查
> 用户于 2026-11-30 授权「按照方案执行」= 6 项推荐全采纳，执行 P0 + P1，P2（scope 合并 / 全量加密迁移）留待单独授权。
> 本文不含任何真实密钥值。

---

## 执行记录（2026-11-30）

| 项 | 状态 | 文件 | 验证 |
|---|---|---|---|
| P0-1 统一契约写入 19 号规范 | DONE | `docs/design-system/registry/spec-modules.mjs`（生成器源）+ 重新生成的 19 号规范等 14 个产物 | `node docs/design-system/registry/build.mjs` EXIT=0；设计系统 22/22 PASS |
| P0-2 写入 UAP-07-001 | DONE | `.uap/cross-platform/UAP-07-001-WEB-ENGINEERING.md`（第 4a 条 + 运行时落地细则） | 文件 diff 核对 |
| P0-3 可执行守卫测试 | DONE | `web/src/features/system-settings/__tests__/secret-field-guard.test.ts`（7 项） | vitest 7/7 PASS |
| P0-4 自动填入即落库 | DONE | `channel-mutate-drawer.tsx` 的 `handleAutoFillConsole` | `channel-wizard-autofill.test.tsx` 6/6 PASS（含新增落库回归） |
| P0-5 access_key_id 归 L1 | DONE | `channel-provider-settings-form.ts` | 新增守卫先红后绿，13/13 PASS |
| P1-1 空值语义统一 | DONE | 新增 `secret-field-guard.ts` 单一入口；翻译 API Key + 渠道分组接入 | 20/20 PASS；翻译字段原「清空即抹掉密钥」缺陷已修 |
| P1-2 组件统一到 VerifiedSecretInput | DEFERRED | 渠道分组仍用自有 SecretInput；P0-1 第 14 条已立规，待后续迁移 | 未执行，不虚报 |
| P1-3 控制台回显守卫 | DONE | `channel-console-credentials.test.ts` 既有 + 新增落库回归 | 4 文件 31/31 PASS |
| P2 scope 合并 / 全量加密 | NOT_EXECUTED | 需单独授权 | 不虚报 |

**单项验证**：typecheck EXIT=0；lint EXIT=0；设计系统 22/22 PASS；showcase check PASS；Go 控制台测试 PASS。

**全量门禁（最终）**：
- 首轮 `./scripts/verify-all.sh`：EXIT=1，`13 PASS / 1 FAIL / 0 SKIP`，失败项为格式检查。
- 格式问题定位：3 个非本次逻辑改动文件——`channel-pricing-schedule-section.test.tsx`、`channel-pricing-schedule-section.tsx`（并发会话「大模型数量模式」未提交功能改动）与 `channel-console-credentials-section.tsx`（干净文件，HEAD 基线既存缩进问题，正是本次任务区块组件）。
- 处置：仅对三者做 oxfmt **纯空白格式化**，不改任何逻辑/数据；`git diff -w` 核对确认并发文件的实质差异仍是对方原有功能新增，格式化未引入逻辑变化。
- 重跑 `./scripts/verify-all.sh`：**EXIT=0，`14 PASS / 0 FAIL / 0 SKIP`，全部门禁通过**（vitest 604s、安全扫描 191s）。
- 提交边界：并发会话两个定价文件**不纳入本次提交**（其功能改动属他人工作），只保留其工作区格式修复。

---

## 0. 执行摘要

**一句话结论**：问题反复出现不是因为"没写规则"，而是因为规则只活在会话记忆里，从未进入设计规范、UAP 和可执行门禁；同时系统里并存两套互不相通的输入框体系，没有任何契约约束"保存后必须回显"。

**推荐路径（最优解 = 最小改动 + 最大防回归）**：

1. **P0（立即做，零业务风险）**：定义"统一字段行为契约"，写进 19 号设计规范生成源 + UAP 规范 + 可执行守卫测试；修复截图中"自动填入不落库导致刷新丢失"的具体问题。
2. **P1（需逐项拍板，中风险）**：收敛 6 处不一致中的 4 处（空值语义、access_key_id 归类、组件统一入口、保存后回显范围）。
3. **P2（需单独授权，高风险）**：涉及权限模型与数据迁移的两处（揭示 scope 合并、全量密钥加密落库）——**不建议本轮做**，理由见第 5 节。

**需要你拍板的核心问题只有一个**：截图中"自动填入信息"按钮，填入后是否应**自动落库**？推荐"是"，因为它直接对应你说的"自动保存、自动回显"。

---

## 1. 为什么相同问题反复出现（根因）

### 1.1 规则不在能被检查的地方

- 「配置保存后必须按现有规则前端展示，不得刷新后清空」这条约定只存在于会话记忆：用户级 `MEMORY.md:11-13`、项目级 `.workbuddy-ai/memory/MEMORY.md:47-49`。
- 设计规范 `docs/design-system/19-FORM-AND-INPUT-STANDARD.md` 全文无"回显/保存/刷新/清空/persist/restore"任何条款（只讲尺寸、字号、Token、可访问性）。
- UAP-07-001-WEB-ENGINEERING.md:20,40 对表单只要求"字段校验和错误提示"，无数据回显契约；UAP 需求池中也搜不到对应条目。
- 结论：**没有任何测试、门禁或规范会在"保存后清空"发生时报警**。规则靠"我记得"执行，新会话/并发改动/上下文切换后必然丢失。

### 1.2 两套体系没有共享契约

- A 体系（系统设置 → option 表）：掩码 + 二次揭示，组件 `VerifiedSecretInput`，行为相对完整。
- B 体系（渠道表单 → channel.settings）：自有 `SecretInput` + 独立揭示 hook，密码用 AES 信封但**不回显**。
- 两套体系没有共同的"字段行为"抽象，同一个词（"回显"）在两边含义不同：A 是"回填掩码串"，B 是"明文回填或星号占位"。

### 1.3 截图中"三个框全空"的直接原因（证据链）

1. 生产库 `options` 表中三组 `channel_provider.{featured,bailian,subscription}.{login_url,username}` **均已保存**，凭据掩码也有条目。
2. 生产库 `channels.settings` 中**没有任何一条**含 `upstream_console` —— 即这些值从未落到渠道侧。
3. 代码链路：`channel-mutate-drawer.tsx:1934-1990` 的 `handleAutoFillConsole` 只用 `form.setValue` 把值写进**表单状态**，不写数据库；`channel-console-credentials-section.tsx:223-261` 显示"保存凭据"按钮需要用户**另点一次**；`channel-form.ts:614,737-739` 回显只在 `channel.settings` 有值时才发生。
4. 因此：系统设置的值 → 手动点"自动填入" → 只进表单 → 未走保存路径 → 刷新后 `form.reset(defaults)`（drawer:1597）从空 settings 读回 → **三个框全空**。这就是你看到的现象，不是渲染 bug。

---

## 2. 现状全景

### 2.1 两套体系对照

| 维度 | A 系统设置 → option | B 渠道表单 → channel.settings |
|---|---|---|
| 存储 | `/api/option/` PUT/GET | 渠道 PUT + 专用 `POST /:id/upstream_console/credentials` |
| 明文键 | `login_url/username/api_url` 明文下发 | 控制台地址/用户名存 settings 明文 |
| 掩码组件 | `VerifiedSecretInput/Textarea/FileInput` | 自有 `SecretInput/SecretTextarea` + `useChannelCredentialDisclosure` |
| 揭示 scope | `system.secret.read` | `channel.credential.read` |
| 揭示端点 | `/api/option/{key}/secret/reveal` | `/api/option/channel-provider/{key}/reveal` |
| 二次验证 | proof + context 绑定 option_key + 单次消费 | 同机制，scope 不同 |
| 加密落库 | 仅 `bailian.access_key_secret`、`billing_probe_token` | 控制台密码 AES-256-GCM 信封 |
| 共用组件 | **无**，两套独立实现 | **无** |

### 2.2 四类字段 × 五维度（现状）

| 类别 | 输入 | 展示 | 回显 | 二次查看 | 保存/空值 |
|---|---|---|---|---|---|
| L0 普通明文（地址/用户名/开关/数字/长文本） | 明文 Input/Switch/Textarea | 明文 | 原样回填 | 无需 | 明文写入；空=清空 |
| L1 密钥/密码（AdminPassword、OAuth secret、API Key、token） | SecretInput 只读态显示掩码，聚焦转 password | 掩码 `前4+****+后4` | 回填掩码串 | 眼睛→验证→揭示，每次重新验证 | 掩码/空=保留旧值 |
| L2 证书/文件（私钥、公钥 PEM） | 文件选择 | 前后4位截断 | 掩码态显示 Configured | 验证后揭示 | 独立 Clear 按钮 |
| L3 多密钥槽位（渠道凭证 slot） | 多行 SecretTextarea，一行一 key | 逐行掩码 | 逐行掩码回填 | 绑定 slot key 验证揭示 | 空/掩码/未变=跳过 |

### 2.3 六处不一致（现状，供裁决）

| # | 不一致 | 现状 | 风险 |
|---|---|---|---|
| 1 | 揭示 scope 两套 | `system.secret.read` vs `channel.credential.read` | 合并涉及权限模型变更 |
| 2 | 加密落库不一致 | 多数密钥明文落库，仅 3 类加密 | 全量迁移涉及密钥轮换与回滚 |
| 3 | 空值语义不一致 | 多数"留空保留"，翻译 API Key"留空清除"，L0"留空清空" | 用户认知混乱，易误清除 |
| 4 | 组件不统一 | 三套实现 | 新字段各自造轮子，规则漂移 |
| 5 | `access_key_id` 归类矛盾 | UI 是密钥框、显示掩码，保存走非密钥分支 | 空值会写空串，可能覆盖已存值 |
| 6 | "自动填入"≠落库 | 只写表单，需另点保存 | 本次截图问题的直接原因 |

---

## 3. 统一目标模型（推荐采用的契约）

**核心设计**：按"字段敏感级别"分层定义行为，而不是按"存储位置"分叉。同一级别的字段，无论落在 option 还是 channel.settings，行为一致。

### 3.1 四级字段行为契约

| 级别 | 定义 | 输入 | 展示 | 回显 | 二次查看 | 保存语义 |
|---|---|---|---|---|---|---|
| **L0 公开文本** | 非secret、可公开 | 明文 | 明文 | **保存后原样回填** | 不需要 | 空 = 清空 |
| **L1 私密凭证** | key/password/token/secret | 掩码态只读，点击转编辑 | 掩码 `前4+****+后4` | **保存后回填掩码串 + "已配置"标记** | proof 绑定 key，单次验证 | 空/掩码 = 保留 |
| **L2 证书文件** | PEM/base64 文件内容 | 文件选择 | 前后4位截断 | **保存后回填掩码态** | 验证后揭示 | 仅 Clear 显式清除 |
| **L3 多值凭证** | 一行一 key 的槽位 | 多行文本框 | 逐行掩码 | **保存后逐行掩码回填** | 绑定 slot key 验证 | 空/掩码/未变 = 跳过 |

### 3.2 四条通用铁律（写入规范与 UAP）

1. **保存即回显**：任何已保存字段，重新打开表单时必须按本级展示规则回填，**禁止清空**。这是本次立规矩的核心，必须是可执行断言。
2. **掩码即未修改**：掩码串代表"已存值"，提交时一律忽略，不得当明文写入。
3. **揭示需绑定**：明文揭示必须 proof + scope + context 绑定具体字段 key，单次消费，每次重新验证；审计只记 key 不记值。
4. **单一实现入口**：同一级别的字段只能使用同一套组件与揭示 hook；新增字段必须声明级别，禁止绕过。

### 3.3 "自动填入"语义澄清（针对截图）

把模糊的"自动填入信息"拆成两个明确动作：

- **预填（Prefill）**：从系统设置把 L0 明文（地址/用户名）写进表单。**不落库**，但必须给用户明确提示"尚未保存"。
- **落库（Persist）**：用户点保存后写入目标渠道，此后刷新按 3.1 回显。
- **推荐改造**：对已存在 channelId 的渠道，"自动填入"成功后**自动触发一次落库**（复用 `handleSaveConsoleCredentials`），让"自动保存、自动回显"名副其实；对草稿渠道则在渠道保存时一并落库。

---

## 4. 分层解决方案

### 4.1 P0 立即修复（推荐无条件执行，零业务风险）

| 项 | 动作 | 文件 |
|---|---|---|
| P0-1 | 在 19 号规范生成器 `rules` 中加入 3.1/3.2 的契约条款，运行 `node docs/design-system/registry/build.mjs` 生成 md | `docs/design-system/registry/spec-modules.mjs:527-537` |
| P0-2 | 在 UAP-07-001 增加"表单字段保存后行为"硬条款，挂到 UAP 需求与行为断言 | `.uap/cross-platform/UAP-07-001-WEB-ENGINEERING.md:40` |
| P0-3 | 新增可执行守卫测试：L0 保存后回显、L1 掩码回显不落明文、空值语义、自动填入后落库 | `web/src/features/channels/lib/__tests__/` 与 `web/src/features/system-settings/channels/__tests__/` |
| P0-4 | 修复"自动填入不落库"：填入成功后对已有渠道自动调用凭据保存；对草稿在渠道保存时带上 | `channel-mutate-drawer.tsx:1934-1990`、`api.ts:268-282` |
| P0-5 | 修复 `access_key_id` 保存分支：按 L1 处理，空/掩码跳过 | `channel-provider-settings-form.ts:291-292` 附近 |

### 4.2 P1 一致性收敛（需逐项授权，中风险）

| 项 | 动作 | 前置 |
|---|---|---|
| P1-1 | 统一空值语义：L1/L2/L3 空=保留，新增显式"清除"按钮；翻译 API Key 从"留空清除"改为统一语义 | 决策点 3 获批 |
| P1-2 | 所有 L1 字段统一走 `VerifiedSecretInput` 系列，渠道分组通过参数注入 scope | 决策点 4 获批 |
| P1-3 | 控制台地址/用户名纳入"保存后原样回显"守卫；密码维持 L1 掩码占位 | 决策点 6 获批 |

### 4.3 P2 安全加固（需单独授权，高风险，本轮不建议）

| 项 | 动作 | 风险 |
|---|---|---|
| P2-1 | 合并揭示 scope 为单一 `system.secret.read` | 权限模型变更，需重新评估 PAT/session-only 边界 |
| P2-2 | 所有密钥类 option 加密落库 | 需要存量数据迁移 + 密钥轮换预案，回滚复杂 |

---

## 5. 六个决策点逐项建议

| # | 决策点 | 推荐 | 理由 | 影响/风险 |
|---|---|---|---|---|
| 1 | 揭示 scope 是否统一 | **不统一，保留两套但文档化边界** | 两套 scope 对应不同授权域（渠道敏感写 vs 系统设置），合并扩大授权面，收益小于风险 | 低；只需在规范中写明各自适用域 |
| 2 | 是否全量加密落库 | **新增字段强制加密，存量保持可解密，不做全量迁移** | 现有机制已能解密两种格式；全量迁移需密钥轮换且回滚难 | 中；需补"新字段必须加密"的规范约束 |
| 3 | 空值语义是否统一 | **统一为"掩码/空 = 保留，显式 Clear = 清除"** | 消除"留空清除"特例，降低误清除风险 | 中；需改动翻译 API Key 等少数字段并补测试 |
| 4 | 组件是否统一 | **统一到 `VerifiedSecretInput` 系列，支持 scope 参数化** | 单一入口才能让规则不漂移 | 中；渠道分组需迁移，回归测试覆盖 |
| 5 | `access_key_id` 归类 | **归为 L1 密钥** | 与 Secret 成对，空值写空串会覆盖已存值 | 低；改一处保存分支 + 测试 |
| 6 | 自动填入是否落库 | **是：填入成功后自动落库** | 直接满足"自动保存、自动回显"诉求 | 中；需处理无 channelId 的草稿场景 |

---

## 6. 规范落地方案（关键：19 号规范是生成文件）

- **不能**直接编辑 `19-FORM-AND-INPUT-STANDARD.md`：它由 `docs/design-system/registry/spec-modules.mjs:524-544` 定义，`build.mjs:581` 每次 `write(join(DS_DIR, m.file), renderModule(m))` 全文重写。
- **正确路径**：
  1. 在 `spec-modules.mjs` 的 19 号模块 `rules` 数组追加 3.1/3.2 条款（预计 4-6 条）；必要时同步 `do/dont/acceptance`。
  2. 运行 `node docs/design-system/registry/build.mjs` 重新生成 md 与 SHOWCASE。
  3. UAP 侧写入 `UAP-07-001-WEB-ENGINEERING.md`，并在 requirement-probes 增加对应行为断言（真实执行，非静态存在性）。
  4. 守卫测试放在模块专属 `__tests__/`，纳入 `bun test` 与 `verify-all.sh`。

---

## 7. 验证计划

| 验证 | 命令 | 期望 |
|---|---|---|
| 前端单测 | `bun test -- src/features/channels src/features/system-settings` | 全部 PASS，含新增守卫 |
| 前端类型/格式 | `bun run typecheck && bun run format:check && bun run lint` | EXIT=0 |
| 规范一致性 | `node docs/design-system/registry/build.mjs` + `bun run design:showcase:check` | 生成产物与 manifest 一致 |
| 设计系统门禁 | `node web/scripts/check-design-system-8.0.0.mjs` | EXIT=0 |
| Go 侧相关 | `GOWORK=off go test ./controller/ ./service/` | EXIT=0 |
| 全量门禁 | `./scripts/verify-all.sh` | 14/14 PASS, 0 SKIP |
| 真机验证 | 隔离栈 `:3100`/`:3101` 走"改系统设置→开渠道→自动填入→刷新→看回显" | 回显符合级别规则 |

---

## 8. 风险与明确不做的事

- **不回显任何真实密钥**：文档、测试、日志、提交信息均不出现密钥值。
- **不擅自扩大自动写入模型/渠道数据的范围**：本次只改"输入框保存回显"，不碰定价、模型列表、支付参数。
- **不做全量加密迁移与 scope 合并**（P2），除非单独授权。
- **不删除或放宽任何既有测试/门禁**；守卫测试是新增。
- **生成文件不手改**：19 号规范只改生成器源。

---

## 9. 待你决策清单

请对以下 6 项给出"同意推荐 / 改为……"：

1. 揭示 scope：同意保留两套并文档化？
2. 加密落库：同意"新字段强制加密、存量不迁移"？
3. 空值语义：同意统一为"掩码/空=保留，显式 Clear=清除"？
4. 组件统一：同意迁移到 `VerifiedSecretInput` 并支持 scope 参数？
5. `access_key_id`：同意归为 L1 密钥？
6. 自动填入：同意"填入成功后自动落库"？

**默认推荐**：6 项全部同意 → 执行 P0 + P1（P1-1/P1-2 可延后），P2 留待后续单独授权。
