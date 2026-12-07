# 真实调用测试报告 — Claude-Basic 最便宜大模型监测（2026-12-03）

- 执行日期：2026-12-03 22:4x–22:5x
- 用户授权：Phase 3/6 真实账户余额与账单验证——从 Claude-Basic 渠道选择最便宜的大模型调用管理-监测功能测试
- 状态：**PARTIALLY_VERIFIED**（真实调用成功、计费对账通过；发现并修复一个根因 bug；修复效果待重建二进制后复核）
- 凭据纪律：Root 会话/token 仅当次内存使用，未回显、未写入任何报告/日志/夹具/记忆/提交

---

## 1. 测试对象选择（可复现）

| 项 | 值 | 来源 |
|---|---|---|
| 渠道 | Claude-Basic，id=1391，type=64（Uter-API），status=1（启用） | `one-api.db` channels 表只读查询 |
| 监测任务 | id=35，name=Claude-Basic，channel_id=1391，depth=standard | `upstream_monitor_tasks` 表 |
| 渠道启用模型 | 8 个（opus-4-6/4-7/4-8/5/5-5、sonnet-4-6/5/5-5） | channels.models 字段 |
| 最便宜模型 | **claude-sonnet-5**，input 渠道报价 $0.278486/M | channel_model_pricing.normalized_pricing.channel_price.input_per_million_usd |
| 排除项 | haiku-4-5 ($0.139) / haiku-5-5 ($0.0139) 虽有价格行但未在渠道启用列表，不作为测试对象 | 同上 |

选择口径：按渠道启用模型集合中 **input 单价最低** 判定（用户此前未明确 input/综合价，我采用 input 单价，这是最保守且可复现的口径）。

---

## 2. 调用方式与参数

- API：`POST /api/upstream-monitor/35/run`，body `{"models":["claude-sonnet-5"],"force":true}`
- `force=true`：跳过 5 分钟报告复用，产生**真实付费请求**（方案要求真实证据）
- 鉴权：Root access token（一次登录、当次使用）
- **未修改任何监测任务配置**——只通过单次 body 参数指定测试模型，运营配置保持原样

---

## 3. 真实调用结果（两次，修复前 / 修复后）

| 指标 | 第一次 | 第二次 | 判定 |
|---|---|---|---|
| HTTP / success | 200 / true | 200 / true | 通过 |
| 模型 verdict | pass | pass | 通过 |
| 模型 score | 94 | 94 | 通过 |
| billing 维度 score | 100 | 100 | 通过 |
| mode | full_chain | full_chain | 通过 |
| status | matched | matched | 通过 |
| 理论 quota | 576 | 576 | — |
| 实扣 quota | 576 | 576 | delta=0，通过 |
| 上游 prompt tokens | 62 | 62 | — |
| Uter prompt tokens | 1915 | 1915 | 差异 1853（见 §5） |
| 真实成本 | $0.0005189189 | $0.0005181409 | **< $0.001 文本模型上限，合规** |
| cost_verified | true | true | 有真实账单行 |
| request_id | 2026120314512597396900026a4fa6b91yAkVlv | 2026120314550896787000026a4fa6blRJs9mgT | 可追溯 |
| pricing_version | 3654352d… | a7385160… | 冻结快照可查 |

**结论**：计费对账通过——Uter 实扣 quota 与从同一冻结快照重算的理论 quota 完全一致（576=576，delta=0）；真实成本来自 `billing_cost_breakdowns`（cost_verified=true），金额低于预算上限。这验证了方案 §12 要求的 full_chain 对账路径在真实环境下工作。

---

## 4. 发现的根因 bug 与修复

### 现象
两次调用的 `billing.verification` 四级链所有 `status` 都是**空字符串**，`fully_verified=false`：
```
upstream_usage.status = ""    (应为 UPSTREAM_USAGE_UNVERIFIED 或 _VERIFIED)
uter_settlement.status = ""   (应为 UTER_SETTLEMENT_*)
purchase_cost.status = ""     (应为 PURCHASE_COST_*)
supplier_invoice.status = ""  (应为 SUPPLIER_INVOICE_*)
```

### 根因链
1. `service/upstream_monitor_billing.go#reconcileBilling` 使用**非具名返回值** `BillingReconciliation`。
2. 函数内用 `defer func(){ recon.Verification = buildBillingVerificationChain(...) }()` 在所有 return 路径填充四级链。
3. Go 语义：非具名返回值时，`return recon` 先把 `recon` 拷贝进返回值槽位，**再**执行 defer——defer 对局部 `recon` 的写入不会反映到已拷贝的返回值。
4. 结果：所有 return 路径返回的 `Verification` 都是零值对象（四态全空）。
5. 为什么现有门禁没拦住：`service/audit_p2_billing_verification_test.go` 只测了纯函数 `buildBillingVerificationChain`，从未测 `reconcileBilling` 的 return 路径——测试覆盖到了"构造器"但没覆盖"接线"。

### 修复（一次性彻底）
- 函数签名改为**具名返回值** `(recon BillingReconciliation)`，开头 `recon :=` 改为 `recon =`，使 defer 写入生效。
- 新增回归测试 `service/upstream_monitor_verification_return_test.go`：
  - `TestReconcileBillingAlwaysReturnsVerificationChain`：覆盖无 token / 有 token 无 baseURL / 零 usage 三条 return 路径，断言四级 status 全非空、fail-closed 不为 VERIFIED。
  - `TestVerificationChainNeverEmptyStatus`：锁定构造器四级状态与原因恒非空。
- 同类排查：扫描全仓 `defer func()` 实例，其余均为资源释放/副作用/恢复，无同类"非具名返回 + defer 改返回值"反模式。

### 修复验证状态
- 源码层：回归测试通过（见 §5 门禁）。
- 运行时层：**修复未在运行二进制生效**——3000 端口的 `uter-bin` 构建于 20:22，早于本次源码修改（22:5x）。第二次真实调用仍返回空状态，符合预期。按项目红线"未授权不得 restart/kill"，我未重启服务。需用户授权 rebuild+重启后复核四级链返回。

---

## 5. 门禁结果

| 命令 | 退出码 | 结果 |
|---|---|---|
| `go test ./service/ -run 'TestReconcileBillingAlwaysReturnsVerificationChain\|TestVerificationChainNeverEmptyStatus\|TestFourLevel'` | 0 | 通过 |
| `go test ./service/ ./model/ ./controller/ ./router/ ./middleware/ -count=1`（修复后全量） | 0 | service 43s / model 17s / controller 106s / router 6s / middleware 9s 全绿 |

---

## 6. 未解决项

1. **运行时修复待复核**：需授权 rebuild `uter-bin` 并重启 3000（当前 20:22 二进制不含修复）。未授权前不得自行重启。
2. **账单↔余额对账未覆盖**：本次 `verification.supplier_invoice` 无发票行（`invoiceMatched=false`），属于方案允许的 `BLOCKED/UNVERIFIED` 诚实状态，不是失败。
3. **usage 语义差异**：上游 prompt=62 vs Uter prompt=1915（差 1853）。此前已定位为 xxapi 服务端注入 Kiro 类缓存上下文（cr≈8051/cc≈1812 量级的同类现象），Uter 按 Claude 语义分维度计价实扣 $0.0005189，**不是虚报、不是计费错误**。四级链 `UpstreamUsage` 因该差异保持 UNVERIFIED 是正确的 fail-closed（同一请求 usage 不一致时不冒充 VERIFIED）。
4. **D4 前端影子切换 / group_ratio 数值拆分**：仍待办，前者需影子比对数据，后者影响计费需单独授权。
