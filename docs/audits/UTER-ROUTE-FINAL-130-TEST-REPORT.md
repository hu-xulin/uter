# Uter Route T01–T130 测试执行报告（最终审计）

> 基线 HEAD：`3d24a1bff002c97a4c3bbd7e1fd9411aacadd294`
> 口径：仅记录在本次会话真实执行并有退出码/日志的项。未按编号逐项执行的一律 `NOT_EXECUTED`，不伪造 PASS。

## 1. 本次真实执行的测试

| 测试 | 覆盖编号 | 修复前 | 修复后 | 证据 |
|---|---|---|---|---|
| `TestFinalAuditManualSyncActivatesPricingVersion` | T89/T90 | FAIL（版本状态 nil） | PASS | `/tmp/final-audit-controller-red2.log` → `/tmp/final-audit-controller-green3.log` |
| `TestFinalAuditPublishRejectsStaleCatalogVersion` | T81/T92 | PASS（既有目录门禁） | PASS | 同上 |
| `TestFinalAuditMalformedMappingFailsClosed`（service + controller） | T73 | FAIL | PASS | `/tmp/final-audit-service-red2.log` → green |
| `TestFinalAuditCyclicMappingFailsClosed` | T72 | PASS（既有循环检测） | PASS | `/tmp/final-audit-service-green.log` |
| `TestFinalAuditFetchURLAdapterRejectsPrivateTarget` | SSRF 专项 | PASS | PASS | 同上 |
| `TestFinalAuditRepublishCannotEnableManuallyDisabled` | T96 | PASS（既有保护） | PASS | `/tmp/final-audit-controller-green3.log` |
| `service` 版本机既有 3 项（R2-03a/b/idempotent） | T83/T84/T86 | — | PASS | `/tmp/service-compile-check.log` |

执行：`go test ./controller/ -run '^TestFinalAudit' -count=1` EXIT=0；`go test ./service/ -run '^TestFinalAudit' -count=1` EXIT=0。

## 2. 既有测试套件覆盖（未逐项映射编号）

- `controller/channel_uterroute_flow_test.go`、`controller/uterroute_audit_regression_test.go`、`controller/uterroute_round2_*_test.go`
- `service/upstream_uterroute_test.go`、`service/uterroute_pricing_version_test.go`、`service/upstream_host_ssrf_test.go`
- 这些套件此前已有 PASS 记录，但本次未逐条重跑映射 T 编号，故不逐项标 PASS。

## 3. 未执行项（NOT_EXECUTED / BLOCKED）

| 编号范围 | 主题 | 状态 | 原因 |
|---|---|---|---|
| T01–T16 | 身份/密钥/SSRF 全矩阵 | PARTIALLY_VERIFIED | 代码审计 + 部分既有测试；真实网络攻击场景 NOT_EXECUTED |
| T17–T34 | 目录分页/下架/并发 | PARTIALLY_VERIFIED | 既有快照/并发测试；1000 模型/部分分页失败未逐项执行 |
| T35–T59 | 官方价与采购价逐维 | PARTIALLY_VERIFIED | 解析单测存在；真实上游逐维 BLOCKED |
| T60–T74 | 售价与人工保护 | PARTIALLY_VERIFIED | 批量定价测试存在；未逐项映射 |
| T75–T92 | 版本/事务/发布 | PARTIALLY_VERIFIED | 本轮新增统一版本红绿 + 既有版本机测试 |
| T93–T96 | 发布门禁 | PARTIALLY_VERIFIED | T96 新增用例 PASS；T93–T95 既有测试 |
| T97–T114 | 草稿/并发/编辑 | PARTIALLY_VERIFIED | 既有草稿/编辑测试；多节点清理 NOT_EXECUTED |
| T115–T130 | 运行时真实计费 | BLOCKED | 无授权上游 + 真实账单，见账单对账报告 |

## 4. 全量门禁

- `go build ./...` EXIT=0（本轮修改后）
- 全量 `go test ./...`：受并发会话测试文件（Bailian）中间状态影响，本轮**未取得可信通过证据**，标记 NOT_EXECUTED / 受污染。
- 前端：本轮未修改前端；见生产验收报告的门禁记录。
