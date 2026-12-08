# Uter-API 渠道创建第二轮最终验收（2026-11-30）

## 0. 验收身份

- HEAD：`8421ea09f6b195ca81b2f86819dfedcd62dc0c90`（`origin/main` 同 SHA）
- 审计参考基线：`3d24a1bff002c97a4c3bbd7e1fd9411aacadd294`
- 分支：`main`
- 提交/推送：本轮**未执行**
- 最终状态：`PARTIALLY_VERIFIED`
- 是否达到生产上线条件：**否**

## 1. 五项核心关注点核对

| 用户关注 | 结论 | 证据 |
|---|---|---|
| 1. 旧价格覆盖问题是否真正解决 | **代码级已解决**：版本身份 + 写前 CAS + DB/内存双写持久化。旧任务（Key/分组/端点变化或版本已前进）被 `AssertPricingIdentityCurrent` 拒绝，不写价。 | `service/channel_pricing_identity.go`、`uterapi_catalog.go`、R2-ID-C/D/F |
| 2. 多 Key 是否真正一致 | **沿用第一轮已验证**：所有启用 Key 共同授权取交集，任一 Key 失效丢弃并报告；本轮新增 Key 轮换即触发新授权版本。 | `uterapi_authorization.go`、R2-ID-A/C/F |
| 3. 创建是否真正安全 | **沿用第一轮已验证**：禁用落库 + 全模型可计费验证 + 原子激活；本轮不改变状态机。 | 第一轮 F1/F2，`BatchInsertChannelsAsDisabled`/`ActivateVerifiedUterAPIChannel` |
| 4. 实际计费是否正确 | **未验证 / BLOCKED**：未连接授权上游，未执行 Usage→采购成本→用户扣费逐项对账；倍率路径版本强制一致性未改。 | 无证据 |
| 5. 测试是否真正完整 | **代码级完整、生产级不完整**：Go 定向/全量、race、vet、前端 typecheck/lint/test/build 均执行；但 controller 全量有 1 个并发会话导致的失败，前端全量 1 个 flake，真实上游/计费 BLOCKED。 | 见 §3 |

## 2. 代码级 17 条验收标准逐项

| # | 标准 | 结论 | 说明 |
|---|---|---|---|
| 1 | 创建状态机完整 | PASS | 第一轮 F1/F2 |
| 2 | 专用与通用创建入口一致 | PASS | 第一轮 F3/F4；本轮定向回归 |
| 3 | Billing Group 授权准确 | PASS | 分组来自真实槽位，不猜下游组 |
| 4 | 多 Key 逻辑准确 | PASS | 共同授权 + 健康同步 |
| 5 | 模型目录与映射准确 | PARTIAL | 别名/循环/授权已覆盖；映射变更旧价失效未修 |
| 6 | 官方/渠道/售价完全分离 | PASS | 第一轮 F7 + 本轮不改 |
| 7 | 价格表达式正确 | PASS | 既有 fail-closed + 单元测试 |
| 8 | 价格版本和授权版本一致 | PASS（本轮） | P0-1 |
| 9 | 分布式同步不存在 fail-open | PASS（本轮） | P0-2 |
| 10 | 创建具有幂等性 | FAIL | P1-1 未实现 |
| 11 | 旧任务不能覆盖新价格 | PASS（本轮） | CAS |
| 12 | 失效模型不能继续错误计费 | PARTIAL | 生命周期已覆盖；映射旧价未统一失效 |
| 13 | 安全测试通过 | PARTIAL | 第一轮 F5/F6 + 既有 SSRF；未逐项独立断言 |
| 14 | 前端完整回归通过 | PARTIAL | 全量 3961/3962，专项 F01–F12 未执行 |
| 15 | Go 全量测试通过 | PARTIAL | model/service 全绿；controller 全量 1 failure（并发会话） |
| 16 | 真实上游测试有证据 | BLOCKED | 授权 Key 未提供 |
| 17 | 实际计费闭环有证据 | BLOCKED | 真实扣费/退款权限拒绝 |
| 18 | 无未解决 P0 | FAIL | BILL-1（倍率路径版本强制）、真实上游/计费 P0 未闭环 |

## 3. 测试执行汇总

| 命令 | 退出码 | 结果 |
|---|---|---|
| `GOWORK=off go test ./service -run 'TestRound2...' -count=1`（修复前） | 1 | 编译失败，记录失败证据 |
| `GOWORK=off go test ./model ./service -count=1` | 0 | 全绿 |
| `GOWORK=off go test ./model ./service -count=1 -race` | 0 | 全绿（model 208s / service 204s） |
| `GOWORK=off go test ./controller -run 'UterAPI\|Uterapi\|UterApi\|Generic\|AddChannel\|UpdateChannel\|UpstreamRedirect\|KeyHealth' -count=1 -timeout=300s` | 0 | 全绿 |
| `GOWORK=off go test ./controller -count=1 -timeout=600s` | 1 | 1 failed：`TestUterRouteCreateFlow_StepByStep`，根因为并发会话 untracked `service/uterroute_pricing_version_commit.go`（Uter Route，非本任务） |
| `GOWORK=off go vet ./model ./service ./controller` | 0 | 通过 |
| `cd web && bun run typecheck` | 0 | 通过 |
| `cd web && bun run lint` | 0 | 2 warnings / 0 errors |
| `cd web && bun run test` | 1 | 1 failed / 3961 passed（429 files）；`visual-billing-editor.test.tsx` |
| `cd web && bunx vitest run <该失败文件>` | 0 | 35/35 通过，判定 flake |
| `cd web && bun run build` | 0 | 通过 |
| `git diff --check` + `gofmt -l` | 0 | 无问题 |

## 4. 真实上游与计费验证

- 真实 `/api/pricing`、`/v1/models`、价格预览、分组授权交集：`BLOCKED` —— 本轮未提供授权测试 Key，且权限策略禁止读取/导出真实凭据。
- 实际计费闭环（创建→模型价→Usage→采购成本→用户扣费→预扣/结算/退款）：`BLOCKED` —— 涉及真实扣费与退款，被权限策略拒绝。
- 未以 Mock 冒充真实验证，未把代码修复描述为生产验证。

## 5. 未解决项与剩余风险

1. **P0（未闭环）**：`TryTieredSettle` 倍率路径未强制同版本预扣/结算；BILL-1。
2. **P1**：创建幂等键（S01–S03）；映射变更旧价失效（M07）；加价缩放失败统一 needs_review；创建响应结构化状态；前端 F01–F12 专项。
3. **环境**：controller 全量的 1 个失败来自并发会话未提交文件，本轮未触碰；并发会话仍在提交，HEAD 持续变化。
4. **测试 flake**：前端全量 1 个 billing UI 测试在隔离运行时通过，属测试隔离问题。

## 6. 交付物清单

- `docs/audits/UTERAPI-CHANNEL-CREATION-SECOND-ROUND.md`
- `.uap/reports/UTERAPI-CHANNEL-CREATION-TEST-MATRIX-20261130.md`
- `.uap/reports/UTERAPI-CHANNEL-CREATION-REMEDIATION-20261130.md`
- `.uap/reports/UTERAPI-CHANNEL-CREATION-FINAL-ACCEPTANCE-20261130.md`
- 代码：`service/channel_pricing_identity.go`（新增）、`service/round2_pricing_identity_test.go`（新增）、`service/round2_sync_lock_failclosed_test.go`（新增）；修改 `service/channel_pricing_lock.go`、`service/upstream_sync_lock.go`、`service/uterapi_catalog.go`、`service/uterapi_fix_test.go`。

## 7. 最终结论

本轮完成了用户最关注的两项 P0（价格版本一致性、分布式锁 fail-open）的代码修复、TDD 失败→通过证据、隔离回归与可复用服务设计，并生成四份规定报告。由于幂等性、加价异常、计费引擎版本统一、前端专项回归、真实上游与计费闭环仍未完成，且存在并发会话导致的 controller 单项失败与前端测试 flake，最终状态为：

```text
PARTIALLY_VERIFIED
```

不具备生产上线条件。未降低任何测试标准、未放宽安全门槛、未伪造 PASS。
