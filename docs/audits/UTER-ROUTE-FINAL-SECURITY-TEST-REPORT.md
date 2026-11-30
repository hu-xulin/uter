# Uter Route 安全测试报告（最终审计）

> 基线 HEAD：`3d24a1bff002c97a4c3bbd7e1fd9411aacadd294`
> 结论：**PARTIALLY_VERIFIED** — 映射 fail-closed 已修复并有红绿证据；SSRF 网络级场景受授权与测试环境限制，部分 BLOCKED。

## 1. 已验证防护（代码层 + 既有测试）

| 项 | 实现 | 证据 |
|---|---|---|
| 渠道身份 type=65 | `controller/upstream_pricing.go` 强制校验 | `channel_uterroute_flow_test.go` 既有 PASS |
| BaseURL 完整 origin 匹配 | `sameUterRouteSyncOrigin` | 既有红绿测试 PASS |
| 请求 URL 不可覆盖渠道 URL | 渠道自身 URL 为权威 | 既有测试 PASS |
| 私网地址授权 | `ValidateUterRouteFetchEndpoint` + `UterRouteGatewayPolicy` CIDR/端口白名单 | `upstream_host_ssrf_test.go` |
| DNS rebinding | `safeUpstreamDialContext` 拨号前重新解析并拦截 | 既有实现 |
| 重定向逐跳 | `newUpstreamHTTPClient.CheckRedirect` → `validateUpstreamRedirect`（同 host、禁 HTTPS 降级、同端口） | 既有实现 |
| 传输层兜底 | `upstreamGuardTransport.RoundTrip` 统一 `validateUpstreamEndpoint` | 既有实现 |
| 多 Key 模式白名单 | `normalizeDraftCredentialMode` | 既有测试 PASS |

## 2. 本轮修复

### 2.1 映射注入 fail-closed（P1）

- 文件：`service/upstream_uterroute.go::UterRouteChannelPricingRecordsWithMapping`
- 修复前：`model_mapping` JSON 解析失败静默 `mapping=nil`，回退直接模型名匹配 → 别名可能继承同名上游模型价格。
- 修复后：返回 `invalid Uter Route model_mapping` 错误，价格行不生成，渠道进入 NEEDS_REVIEW。
- 红绿：`TestFinalAuditMalformedMappingFailsClosed` 修复前 FAIL（期望 error 得到 nil）→ 修复后 PASS。
- 循环映射：`followUterRouteModelMapping` 的 visited-set 检测使循环请求名不产生价格行，`TestFinalAuditCyclicMappingFailsClosed` PASS（既有正确行为）。

## 3. BLOCKED / NOT_EXECUTED

| 场景 | 状态 | 原因 |
|---|---|---|
| 真实 DNS 同时返回公网/私网 IP | NOT_EXECUTED | 需受控 DNS 环境 |
| 真实 DNS rebinding 时序攻击 | NOT_EXECUTED | 需受控 DNS + 网络注入 |
| 真实 HTTP 重定向至私网的实际连接阻断 | NOT_EXECUTED | 需本地恶意上游 + 网络抓包确认无连接 |
| IPv4-mapped IPv6、IPv6 ULA 全量矩阵 | NOT_EXECUTED | 需 IPv6 测试网络 |
| 跨供应商同名模型价格继承 | PARTIALLY_VERIFIED | 代码层唯一索引 + Provider 守卫已验证；真实多供应商数据 BLOCKED |

上述项**不标记为 PASS**。
