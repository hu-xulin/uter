# rebuild-all.sh 构建后页面未变 / 角标未显示 —— 排查结论

> 状态：排查完成，结论为「构建发布链正常，角标缺失是数据证据状态问题」。
> 本轮全程只读，未改业务代码、未改数据库、未 git add、未提交、未重启服务。
> 排查时间：2026-12-07 00:05 GMT+8。

## 0. 一句话结论

**两者都不是构建脚本的 bug，也不是角标渲染代码的 bug。**

- `rebuild-all.sh` **执行成功**：新前端已内嵌进运行中的二进制，版本与源码一致，服务健康。
- 「前端页面没有变化」是**符合预期的**：本轮及上一轮均未修改任何前端角标渲染代码，重建只是把同样的源码重新编译一次。
- 「角标没有显示」的根因在**数据层证据状态**（`UNVERIFIED / NEEDS_REVIEW + STALE`），后端比较接口据此 fail-closed 置 `badge.visible=false`，前端 `DiscountTag` 按设计静默。**重建前端不会改变数据库里的证据状态，所以 rebuild 多少次角标都不会出现。**

## 1. 证据链 A：rebuild-all.sh 构建发布链正常

| 检查项 | 命令 | 实测结果 | 判定 |
|---|---|---|---|
| 脚本存在且逻辑正确 | `Read rebuild-all.sh` | `[1/5] mv web/dist → npm run build` → `[2/5] go build -embed web/dist` → `[4/5] stop_port + launchd kickstart/spawn` → HTTP + `/docs-search/zh.json` 体检；全程无写库语句 | 正常 |
| 旧产物清理方式 | `rebuild-all.sh:418-422` | 用 `mv` 移到 `/tmp/uter-dist-before-build-$$`，规避删除保护，非 `rm -rf` | 正常（已知坑已处理） |
| 前端产物已重建 | `stat web/dist` | `index.html` 与全部子目录时间戳 `2026-12-07 00:03` | 正常 |
| 后端二进制已重建 | `stat uter-bin` | `2026-12-07 00:03:47`，大小 182927384 | 正常 |
| 运行二进制版本 | `curl -D - /api/status \| grep X-Uter-Version` | `X-Uter-Version: v1.10.20`，与 `VERSION` 文件内容 `v1.10.20` 一致 | 正常（非旧二进制） |
| 服务已重启 | `lsof -iTCP:3000` | `uter-bin PID 67774`（上一轮为 34222） | 正常 |
| **内嵌前端 = 新产物** | 磁盘 `web/dist/index.html` 的 JS hash vs 运行中 `curl /` 的 JS hash | 两侧均为 `vendor-ui-primitives.b3174a725c.js`、`vendor-tanstack.e63f75a0f0.js`、`lib-react.24a7ddbf6f.js`、`vendor-zod.fd9bca11f8.js`、`a3k.b0ff1b8ce5.js` | **关键证据：新前端已生效** |
| 脚本本身是否写库 | `grep -iE 'sqlite\|one-api.db\|UPDATE \|INSERT \|DELETE FROM' rebuild-all.sh` | 无匹配（仅构建 + 重启 + 体检） | 正常 |

**结论**：`rebuild-all.sh` 代码没有导致「页面不变」的缺陷。产物新、二进制新、服务新、内嵌资源 hash 与磁盘一致、健康检查通过。

## 2. 证据链 B：角标缺失是数据证据状态，与构建无关

### 2.1 当前数据库实测（只读，`one-api.db`）

注意：数据库在 `00:03`（正是重建时刻）被**并发会话**改动，渠道 ID 从上一轮的 `1457/1458/1459` 变为 `1464/1465/1466`。`rebuild-all.sh` 无任何写库语句，ID 变化不是本脚本造成的。

| 渠道 | ID | 角标证据状态分布（`normalized_pricing`） |
|---|---|---|
| GPT-Pro | 1464 | **10 行全部不可发布**：`UNVERIFIED/STALE` ×9 + `NEEDS_REVIEW/STALE` ×1 |
| GPT-Max | 1465 | `VERIFIED/CURRENT_VERIFIED` ×3 + `NEEDS_REVIEW/STALE` ×7 |
| GPT-Ultra | 1466 | `VERIFIED/CURRENT_VERIFIED` ×3 + `NEEDS_REVIEW/STALE` ×7 |

`channel_pricing_review` 中三渠道当前**无 pending 行**（上一轮的 6 条假涨幅复核已被并发会话清理）。

### 2.2 为什么这会导致角标隐藏（代码链，上一轮已逐行核验）

```
normalized_pricing.verification_status ∈ {UNVERIFIED, NEEDS_REVIEW}
  + freshness_state = STALE
  ↓ 未通过 model/price_verification_status.go#OfficialPriceCurrentVerified
official_verified = false
  ↓ controller/pricing_comparison.go / service/pricing_comparison_engine.go
badge.visible = false，verification_status = UNVERIFIED
  ↓ web/src/features/pricing/lib/backend-comparison.ts:192,202
前端 DiscountTag 要求 VERIFIED + CURRENT_VERIFIED + visible
  ↓ web/src/features/pricing/components/discount-tag.tsx:53
return null —— 角标静默
```

**关键性质**：角标唯一数据源是后端批量比较 API，前端无本地算法回退。因此**改前端代码、重新构建前端，都不可能让不合格证据的角标显示**。唯一能解锁角标的是把证据状态升级为 `VERIFIED / CURRENT_VERIFIED`（需补采模型级一手来源证据），或由业务侧 approve 复核。

### 2.3 为什么「页面没变化」符合预期

- 最近 5 次提交 `63aa5094b / e49025b1e / 4a1bb1266 / 576ee15d6 / d96292e3c` 中，无本次角标渲染代码修改；最近前端定价提交 `ba239d5ff / 031a19f79 / 1348abe9e / f2bd8b4d3 / f7928db7f` 均已在 HEAD 内。
- 本轮与上一轮均**未改任何前端角标源码**（仅写诊断文档）。
- 因此 rebuild 产出与重建前源码一致 → 页面视觉无变化 → 这是正确行为，不是构建失败。

## 3. 修复路径（需决策，未执行）

| 编号 | 路径 | 是否解锁角标 | 前置条件 |
|---|---|---|---|
| D0 | 为三渠道 10 个模型补采**模型级详情页**官方价证据（`developers.openai.com/api/docs/models/<model>.md`），刷新证据状态至 `VERIFIED/CURRENT_VERIFIED` | **是（直接必要项）** | 需授权执行证据刷新；不改售价、不改运营手填数据 |
| D1 | 源码修 `genericPrimaryPriceUSD` 跨口径比较（已乘分组倍率的上游报价 vs 归一化官方售价），并加数量级异常门禁 `SUSPECT_UNIT_MISMATCH` | 否（防复发，不直接恢复角标） | 需代码评审 + 回归门禁 |
| D2 | 全渠道视图 `channel_id=0` 与每渠道缓存键不一致 | 否（P1 独立缺陷） | 需代码评审 |
| 禁止项 | 放宽 fail-closed 门禁 / 强制 UPDATE 证据状态为 VERIFIED / 本地回退角标算法 | — | **不得执行**：违反单一真相源与安全红线 |

详细根因与修复方案见 `docs-dev/pricing/GPT-CHANNEL-BADGE-MISSING-DIAGNOSIS.md`（326 行）。

## 4. 未解决 / 受限项

- **未登录获取实时比较 API 响应**：`/api/pricing` 与 `/api/pricing/comparison/batch` 返回 401 `AUTH_UNAUTHORIZED`，未使用凭据登录，故「页面上实际有几个角标」以 DB 证据状态推断，未经浏览器实测。
- **浏览器缓存未逐一验证**：已确认服务返回的 `index.html` 引用新 hash JS，理论上强刷即可加载新产物；未用浏览器逐台验证缓存状态。
- **并发会话改动**：DB 在排查期间被并发会话重建渠道（ID 变更、pending review 清理），证据状态分布与上一轮诊断文档中的数字不同；本结论以排查时刻（00:05）实测为准。
- **未执行任何写操作**：未 approve/reject review、未刷新证据、未改数据库、未重启/杀进程、未 git add/提交。

## 5. 最终判定

| 问题 | 判定 |
|---|---|
| `rebuild-all.sh` 代码有问题？ | **否**。构建、内嵌、重启、体检全链通过，新产物已生效 |
| 角标有问题（代码/渲染层）？ | **否**。角标按设计 fail-closed，是数据证据状态不合格导致静默 |
| 真正根因 | **数据层**：三渠道模型官方价证据为 `UNVERIFIED/NEEDS_REVIEW + STALE`，未通过 `OfficialPriceCurrentVerified` |
| 为什么 rebuild 后没变化 | 源码未改 + 根因在数据不在前端，重建前端不会改变证据状态 |
