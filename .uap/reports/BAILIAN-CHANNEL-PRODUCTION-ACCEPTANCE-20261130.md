# 百炼渠道创建安全边界生产验收报告

> 日期：2026-11-30 · 基线 HEAD：`684e0affa84290517526a4627c54e98a36323fc1`
> 关联报告：
> - `.uap/reports/BAILIAN-CHANNEL-LATEST-AUDIT-20261130.md`
> - `.uap/reports/BAILIAN-CHANNEL-REMEDIATION-20261130.md`
> - `.uap/reports/BAILIAN-CHANNEL-TEST-RESULTS-20261130.md`
>
> 结论口径：`PASS` / `PARTIALLY_VERIFIED` / `FAIL` / `BLOCKED` / `NOT_VERIFIED`。
> 本报告不含真实密钥，不以 mock 结果替代真实上游、真实账单或真实 E2E。

---

## 0. 最终判定

| 验收维度 | 状态 | 判定依据 |
|---|---|---|
| 多 Key 逐 Key 授权 | **PASS（代码级）** | 所有启用 Key 独立探测；401/403、权限差异、模型集合差异均 fail-closed；httptest 通过 |
| 配置版本与竞态 | **PASS（代码级）** | generation/fingerprint 绑定创建、草稿、编辑与同步任务；变更后旧任务拒绝；测试通过 |
| 原子激活安全边界 | **PASS（代码级）** | 事务内复核渠道类型、待验证状态、generation/fingerprint、价格快照；SQLite 与隔离全量测试通过 |
| 明文凭据保护 | **PASS（代码级）** | 同步指纹改为 SHA-256 `KeyFingerprint`；测试断言序列化结果不含 Key |
| 现有计费价格保护 | **PASS（代码级，沿用既有结论）** | 本轮未改价格算法；全量 Go 测试通过 |
| 前端状态一致性 | **PARTIALLY_VERIFIED** | 前端 typecheck 与 428 文件 / 3958 用例全过；未跑真实百炼异步创建 E2E |
| 真实多 Key 授权 | **BLOCKED** | 无授权真实 Key / workspace |
| 真实计费与账单核对 | **BLOCKED** | 无真实调用、无账单 |
| SSRF 真机压力测试 | **BLOCKED** | 本轮无授权目标与专项执行 |
| 生产发布 / 线上验证 | **NOT_VERIFIED** | 本轮未重建、未发布、未重启；线上二进制不包含本轮改动 |
| **整体生产就绪** | **PARTIALLY_VERIFIED** | 三处安全边界代码级闭环，但真实凭证、计费、E2E、发布均未验证/未授权 |

**不得写 PASS 的四条理由**：
1. 没有真实百炼多 Key 凭证，无法证明真实 workspace 权限一致性。
2. 没有真实计费调用与账单，无法证明逐笔金额正确。
3. 没有真实创建/编辑异步 E2E，无法证明前端状态在真实链路中始终一致。
4. 本轮改动未发布，线上仍是旧二进制。

---

## 1. 交付项逐项状态

| 编号 | 交付项 | 状态 | 文件 / 证据 |
|---:|---|---|---|
| 1 | 重新审计最新代码 | 已完成 | `BAILIAN-CHANNEL-LATEST-AUDIT-20261130.md`；基线 `684e0affa` |
| 2 | 多 Key 逐 Key 验证修复 | 已完成 | `controller/bailian_catalog.go:583,647`；`service/bailian_provider.go:2297,2324` |
| 3 | 配置版本与竞态修复 | 已完成 | `controller/channel.go:1068-1080,1655-1675,1730-1743`；`controller/bailian_catalog.go:446-497` |
| 4 | 原子激活修复 | 已完成 | `model/channel.go:598-665,675-764`；`controller/bailian_catalog.go:504-568` |
| 5 | 安全指纹去明文 Key | 已完成 | `service/bailian_upstream_task.go:372-392` |
| 6 | 新增自动化测试 | 已完成 | 2 个新测试文件 + 2 个扩展测试文件；详见测试结果报告 |
| 7 | Go build / vet / test | 通过 | 隔离工作树全部门禁退出码 0 |
| 8 | relaykit build / test | 通过 | 隔离工作树退出码 0 |
| 9 | 前端 typecheck / test | 通过 | `tsgo -b` 0；Vitest 428/428 文件、3958/3958 用例 |
| 10 | 四份证据报告 | 已完成 | 本目录四份 20261130 报告 |
| 11 | 生产发布与线上验证 | 未执行 | 无本轮发布/重启授权 |
| 12 | 真实上游与计费验收 | BLOCKED | 无真实凭证、无账单 |

---

## 2. 根因与修复摘要

1. **多 Key 只验一个**：原先创建同步依赖单一可用 Key 发现目录，其他启用 Key 的权限差异不会阻断激活。现改为逐 Key 请求目录并比较目录哈希。
2. **任务与配置脱钩**：异步任务启动后，运营编辑 Key/Workspace/Endpoint/Models 时旧任务仍可能继续。现用 generation/fingerprint 绑定，并在每个关键步骤后重校验。
3. **激活只看 payload**：原子激活原先不核对任务身份和价格快照。现在事务内二次校验 guard、渠道类型、状态、价格快照，失败即回滚。
4. **Key 明文入 option**：同步指纹曾直接保存 Key。现在保存 SHA-256 指纹。

---

## 3. 命令与退出码证据

完整命令见 `BAILIAN-CHANNEL-TEST-RESULTS-20261130.md`。关键结果：

```text
gofmt 10 个目标文件                         exit 0
go build controller/model/service/router/middleware/relay/helper   exit 0
go vet model/service/controller/relay/helper/router/middleware     exit 0
go test ./model/ -count=1                   ok 18.246s  exit 0
go test ./service/ -count=1                 ok 22.941s  exit 0
go test ./controller/ -count=1              ok 124.019s exit 0
go test ./relay/... -count=1                全部 ok     exit 0
relaykit go build ./...                     exit 0
relaykit go test ./... -count=1             全部 ok     exit 0
web bun run typecheck                       exit 0
web bun run test                            428 files / 3958 tests passed, exit 0
```

所有测试均在最新 `origin/main` 的隔离工作树执行，避免主工作区并发会话 WIP 干扰；未删除测试、未放宽断言、未忽略错误。

---

## 4. 安全结论

- **代码级安全边界**：PASS。多 Key 失败、权限差异、配置变更、价格变更、陈旧 generation、非 pending 渠道均 fail-closed。
- **凭据保护**：PASS（代码级）。同步状态与测试夹具均不含真实 Key；失败原因对 Key 做脱敏。
- **SSRF**：NOT VERIFIED。现有静态端点防护未被本轮修改，但未做真机压力测试，不升级为 PASS。
- **生产暴露面**：本轮未发布，线上不暴露本轮修复，也不能认为线上已有这些保护。

---

## 5. 价格准确性与实际计费结论

- 本轮未新增或修改价格同步代码，价格解析、官方价、渠道价、销售价规则维持本轮之前状态。
- 代码级回归：model/service/controller/relay/relaykit 全量通过；价格相关既有门禁未被削弱。
- **价格准确性生产结论**：PARTIALLY_VERIFIED，因无真实百炼调用与账单核对。
- **实际计费结论**：BLOCKED。无授权真实测试 Key、无真实 usage、无账单逐笔核对，禁止用 mock 替代。

---

## 6. 未解决项与后续条件

| 项目 | 状态 | 解除 BLOCKED 所需条件 |
|---|---|---|
| 多 Key 真实授权一致性 | BLOCKED | 用户提供授权的真实 workspace 多 Key，或明确批准使用受控测试环境 |
| 真实计费逐笔核对 | BLOCKED | 真实调用 + 账单 + 授权核对范围 |
| 真实异步 E2E | BLOCKED | 可访问的测试环境、真实渠道创建/编辑权限 |
| SSRF 压力测试 | BLOCKED | 明确授权目标范围与测试窗口 |
| 生产发布与线上验证 | NOT_VERIFIED | 用户明确授权重建发布、重启与线上核验 |

---

## 7. 最终结论

**整体状态：PARTIALLY_VERIFIED。**

三处用户指定的安全边界——多 Key 授权、配置版本、原子激活——已经完成代码修复、守卫测试与全量回归，代码级可判 PASS。
但由于真实凭证、真实计费、真实 E2E、SSRF 压力测试与生产发布均未完成或未授权，**不得宣告生产 PASS**。
本轮未提交、未推送、未发布；交付物为代码改动与四份证据报告。
