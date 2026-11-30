# 百炼渠道创建安全边界最新复审报告（多 Key / 配置版本 / 原子激活）

> 日期：2026-11-30 · 工作目录：`/Users/lincolnhu/uter` · 分支：`main`（未建新分支、未切换分支）
> 复审基线：`684e0affa84290517526a4627c54e98a36323fc1`（`origin/main` 最新值）
> 较早基线：`3d24a1bff002c97a4c3bbd7e1fd9411aacadd294`；复审期间 `origin/main` 前进 7 个提交，验证已重新基于最新基线。
> 结论口径：`PASS`（代码级）/ `PARTIALLY_VERIFIED` / `BLOCKED`（缺真实外部条件）/ `FAIL`。
> 本报告不记录任何真实 API Key；所有凭据均以哈希或明确标记的安全占位符出现。

---

## 0. 复审结论

本轮严格按用户最新裁定执行：**不继续增加价格同步代码**，只聚焦多 Key 授权、配置版本与原子激活三处安全边界。

| 审计域 | 复审结论 | 说明 |
|---|---|---|
| 多 Key 逐 Key 授权 | **已修复，代码级 PASS** | 所有启用 Key 独立探测；401/403、权限差异、模型集合差异均 fail-closed |
| 配置版本与竞态 | **已修复，代码级 PASS** | `channel_id + generation + fingerprint` 绑定每次任务；关键步骤后重校验 |
| 原子激活 | **已修复，代码级 PASS** | 事务内重校验 generation/fingerprint/价格快照/渠道类型/待验证状态 |
| 明文密钥落库 | **已修复，代码级 PASS** | 同步指纹只保存 SHA-256 `KeyFingerprint` |
| 编辑 Key 后旧渠道禁用 | **已确认已有链路并保持** | 编辑触发 `status=0` + abilities 禁用 + 重新验证 |
| 前端异步状态一致性 | **本轮未改动，PARTIALLY_VERIFIED** | 前端全量测试通过，但未做真实百炼异步流程 E2E |
| 真实多 Key 凭证验证 | **BLOCKED** | 无授权真实凭证，未伪造 PASS |
| 真实计费/账单核对 | **BLOCKED** | 无真实调用与账单，沿用治理红线 |
| 整体生产就绪 | **PARTIALLY_VERIFIED** | 三处安全边界代码级已闭环，但真实凭证、真实计费、生产发布仍未验证/未授权 |

---

## 1. 基线与工作区保护

```text
复审开始 HEAD      3d24a1bff002c97a4c3bbd7e1fd9411aacadd294
复审报告 HEAD      684e0affa84290517526a4627c54e98a36323fc1
origin/main        684e0affa84290517526a4627c54e98a36323fc1
本地分支            main
隔离验证工作树      /tmp/uter-bailian-security-20261130-v2
```

- 主工作区存在并发会话未提交改动（UAP、设计系统、百炼前端面板、数据库备份等）。
- 没有执行 `git reset --hard`、`git clean`、批量 `checkout`，没有 `git add -A`。
- 没有提交、推送、重启 3000/3200/6379，也没有重建发布生产二进制。
- 验证采用独立 detach worktree，基于最新 `origin/main`，只叠加本轮 10 个目标文件；因此测试结论不受主工作区并发 WIP 污染。
- 禁止记录真实密钥；测试中所有 Key 均为 `unit-test-*` 占位符。

---

## 2. 复审范围与排除项

### 2.1 纳入范围

1. 百炼渠道创建、草稿创建、编辑入口的配置版本初始化与失效。
2. 启用 Key 集合的枚举、逐 Key 授权探测、结果记录与失败门禁。
3. 同步任务在长流程各阶段的配置一致性重校验。
4. 原子激活事务内的 generation/fingerprint/价格快照二次校验。
5. 配置指纹中不出现明文 Key。

### 2.2 明确排除

- 未新增或修改价格同步算法；价格解析/刷新保持本轮之前状态。
- 未改前端地域备用表（用户最新裁定优先处理三处安全边界）。
- 未做 SSRF 真机压力测试；该项在无明确授权与真实目标时不得伪造 PASS。
- 未做真实百炼渠道端到端创建、真实账单逐笔核对、生产发布。

---

## 3. 发现的真实缺陷

| ID | 级别 | 缺陷 | 修复前行为 | 状态 |
|---|---|---|---|---|
| B1 | P1 | 多 Key 未逐 Key 验证 | 创建/同步只依赖一个可用 Key 发现目录；其余启用 Key 的 401/403 或权限差异不会被发现，渠道仍可能激活 | 已修复 |
| B2 | P1 | 验证结果缺少可审计的逐 Key 记录 | 同步状态只有汇总步骤，无法知道哪个 Key 失败、指纹是否一致 | 已修复 |
| B3 | P1 | 同步任务与配置变更存在竞态 | 任务启动后若编辑 Key/Workspace/Endpoint/Models，旧任务仍可能继续写价格并激活 | 已修复 |
| B4 | P1 | 配置指纹把 API Key 明文写入 option | `bailianChannelFingerprint.Key` 直接保存 Key，违反密钥安全边界 | 已修复 |
| B5 | P1 | 原子激活缺少配置版本校验 | `ActivateVerifiedBailianChannel` 只检查 active settings，不复核 generation/fingerprint/价格快照，陈旧任务可启用渠道 | 已修复 |
| B6 | P1 | 价格快照未与验证身份绑定 | 验证成功后、激活前若价格行变化，旧任务仍按旧验证结论启用渠道 | 已修复 |
| B7 | P2 | 前端异步验证状态展示 | 已由既有实现覆盖部分状态，但本轮无真实异步 E2E | PARTIALLY_VERIFIED |
| B8 | P2 | SSRF/私有端点压力测试 | 现有静态端点防护仍在，本轮未做专项压力验证 | BLOCKED |
| B9 | P1 | 真实多 Key 授权一致性 | 需要真实 workspace 与多 Key，无法用 mock 替代 | BLOCKED |

---

## 4. 关键代码证据（修复后）

### 4.1 多 Key 授权

- `controller/bailian_catalog.go:583` `enabledBailianKeys`：枚举全部启用 Key，过滤禁用/空 Key，并记录 12 位安全指纹。
- `controller/bailian_catalog.go:647` `verifyBailianKeys`：对每个启用 Key 独立调用 `FetchBailianCatalog`。
- `controller/bailian_catalog.go:668-685`：任一 Key 401/403 或目录签名不同即 `blocked=true`，不返回目录、不激活。
- `service/bailian_provider.go:2297` `BailianKeyVerification`：记录 index、key fingerprint、状态、原因、模型数、目录签名、generation、fingerprint。
- `service/bailian_provider.go:2324` `KeyVerifications` 进入同步状态，可追溯但不落明文 Key。

### 4.2 配置版本与竞态

- `relaykit/dto/channel_settings.go:241-262`：`BailianVerification` 持久化 `Generation/Fingerprint/SnapshotID/Status`。
- `controller/channel.go:1068-1080`：创建时绑定 `Generation=1` 与当前配置指纹。
- `controller/channel_draft.go:248-259`：草稿创建同样绑定初始验证状态。
- `controller/channel.go:1655-1675`：编辑 Key/Workspace/Endpoint/Models 后 bump generation、改 pending。
- `controller/channel.go:1730-1743`：编辑后强制禁用渠道与 abilities，并重新走完整验证。
- `controller/bailian_catalog.go:446-463` `bailianConfigStillCurrent`：每个关键步骤后重读渠道，generation/fingerprint 变化即失败。
- `controller/bailian_catalog.go:469-497` `rebindBailianVerification`：仅任务自身 seeding 模型后重绑指纹，操作者编辑因 generation 变化被拒绝。

### 4.3 原子激活

- `model/channel.go:598-616` `ChannelConfigFingerprint`：配置 SHA-256，Key 只作为哈希输入，不落明文。
- `model/channel.go:622-665` `ChannelBailianPriceSnapshotID`：对已配置 `internal_pricing` 做哈希；缺价/未 configured 直接失败。
- `model/channel.go:675-688` `ActivateVerifiedBailianChannel`：要求 ACTIVE scoped pricing、完整 guard、settings 与 guard 三项一致。
- `model/channel.go:690-764` `activateVerifiedChannel`：MySQL/PostgreSQL 下 `SELECT ... FOR UPDATE`；事务内再校验渠道类型、待验证状态、generation/fingerprint、价格快照，成功后一次性提交 status/settings/abilities。
- `controller/bailian_catalog.go:504-568`：控制器激活前再次查模型可计费性、配置一致性与价格快照，成功后记录审计快照。

---

## 5. 与历史审计的差异

历史报告 `.uap/reports/BAILIAN-CHANNEL-CREATION-AUDIT-20261130.md` 与 `BAILIAN-CHANNEL-FINAL-ACCEPTANCE-20261130.md` 的多 Key 项均为 BLOCKED。本轮复审不沿用该结论，而是重新从最新代码出发：

1. 旧结论“只使用首个启用 Key”已不再成立：当前代码逐 Key 探测并比较目录签名。
2. 旧结论“指纹可能存明文 Key”已不成立：当前同步指纹只存 SHA-256。
3. 旧结论“激活函数没有配置版本校验”已不成立：当前事务内强制校验 generation/fingerprint/价格快照。
4. 但“真实多 Key 凭证未验证”仍成立，因此该项不能升级为生产 PASS。

---

## 6. 未解决与风险

- **BLOCKED**：无真实百炼多 Key 凭证，无法验证真实 workspace 权限差异、真实 401/403 文案、真实目录分页一致性。
- **BLOCKED**：无真实计费调用与账单，不能宣告计费正确。
- **PARTIALLY_VERIFIED**：前端异步状态仅由全量测试覆盖，未做真实创建流程 E2E。
- **BLOCKED**：SSRF 私有端点压力测试未执行；不得用单元测试替代安全结论。
- **运行态风险**：本轮未发布新二进制；本地 3000 仍是旧构建，不能据此判断修复已在线上生效。

---

## 7. 复审最终判定

**代码级：三处安全边界已闭环，PASS。**
**整体：PARTIALLY_VERIFIED。**

不得写成生产 PASS 的原因：真实凭证、真实计费、真实 E2E、生产发布四项均未完成或未授权。
