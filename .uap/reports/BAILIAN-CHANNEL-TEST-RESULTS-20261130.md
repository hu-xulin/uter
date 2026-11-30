# 百炼渠道创建安全边界测试结果报告

> 日期：2026-11-30 · 基线 HEAD：`684e0affa84290517526a4627c54e98a36323fc1`
> 验证环境：隔离工作树 `/tmp/uter-bailian-security-20261130-v2`，基于最新 `origin/main`，仅叠加本轮 10 个目标文件。
> 日志：`/tmp/uter-bailian-security-v2-tests.log`
> 口径：只记录真实执行过的命令与退出码；没有修复或跳过的失败测试；没有真实上游调用。

---

## 1. 总览

| 门禁 | 结果 | 退出码 |
|---|---|---:|
| gofmt（10 个目标文件） | 无输出 | 0 |
| Go build（controller/model/service/router/middleware/relay/helper） | 通过 | 0 |
| Go vet（model/service/controller/relay/helper/router/middleware） | 通过 | 0 |
| `go test ./model/ -count=1` | ok 18.246s | 0 |
| `go test ./service/ -count=1` | ok 22.941s | 0 |
| `go test ./controller/ -count=1` | ok 124.019s | 0 |
| `go test ./relay/... -count=1` | 全部 ok | 0 |
| relaykit `go build ./...` | 通过 | 0 |
| relaykit `go test ./... -count=1` | 全部 ok | 0 |
| web `bun run typecheck` | 通过 | 0 |
| web `bun run test` | 428 文件 / 3958 用例全过 | 0 |

**结论**：所有可执行门禁通过，无失败项。
**注意**：以下 4 项未执行，不能算 PASS——真实百炼多 Key 授权、真实计费/账单核对、真实端到端 E2E、SSRF 真机压力测试。

---

## 2. 具体命令与结果

### 2.1 格式、构建与静态检查

```bash
cd /tmp/uter-bailian-security-20261130-v2
/usr/local/go/bin/gofmt -l controller/bailian_catalog.go controller/channel.go controller/channel_draft.go \
  controller/bailian_multikey_verification_test.go model/channel.go model/channel_uterapi_atomic_test.go \
  relaykit/dto/channel_settings.go service/bailian_provider.go service/bailian_upstream_task.go \
  service/bailian_fingerprint_test.go
```
结果：无输出，退出码 `0`。

```bash
GOWORK=off /usr/local/go/bin/go build ./controller/ ./model/ ./service/ ./router/ ./middleware/ ./relay/helper/
```
结果：通过，退出码 `0`。

```bash
GOWORK=off /usr/local/go/bin/go vet ./model/ ./service/ ./controller/ ./relay/helper/ ./router/ ./middleware/
```
结果：通过，退出码 `0`。

### 2.2 Go 单元测试

```bash
GOWORK=off /usr/local/go/bin/go test ./model/ -count=1
```
结果：`ok github.com/uter-ai/uter/model 18.246s`，退出码 `0`。

```bash
GOWORK=off /usr/local/go/bin/go test ./service/ -count=1
```
结果：`ok github.com/uter-ai/uter/service 22.941s`，退出码 `0`。

```bash
GOWORK=off /usr/local/go/bin/go test ./controller/ -count=1
```
结果：`ok github.com/uter-ai/uter/controller 124.019s`，退出码 `0`。

```bash
GOWORK=off /usr/local/go/bin/go test ./relay/... -count=1
```
结果：`relay`、`relay/channel`、`relay/common`、`relay/helper`、`relay/requestplugin` 等全部 `ok` 或 `[no test files]`，退出码 `0`。

```bash
cd relaykit
GOWORK=off /usr/local/go/bin/go build ./...
GOWORK=off /usr/local/go/bin/go test ./... -count=1
```
结果：build 通过；`relaykit/dto`、`relaykit/relayconvert` 等全部 `ok` 或 `[no test files]`，两个退出码均为 `0`。

### 2.3 前端门禁

```bash
cd web
bun run typecheck
```
结果：`tsgo -b` 通过，退出码 `0`。

```bash
bun run test
```
结果：
```text
Test Files  428 passed (428)
Tests       3958 passed (3958)
Duration    1060.09s
```
退出码 `0`。

---

## 3. 本轮新增定向测试

以下定向测试在主工作区与隔离工作树均执行通过；其中 httptest 断言覆盖 401/403、权限差异、模型集合差异，本地 SQLite 覆盖配置变更与事务回滚边界。

```bash
GOWORK=off /usr/local/go/bin/go -C /Users/lincolnhu/uter test ./controller/ \
  -run 'TestEnabledBailianKeys|TestBailianCatalogSignature|TestVerifyBailianKeys|TestBailianConfigStillCurrent' -count=1
```
结果：`ok github.com/uter-ai/uter/controller 3.663s`，退出码 `0`。

```bash
GOWORK=off /usr/local/go/bin/go -C /Users/lincolnhu/uter test ./model/ \
  -run 'TestActivateVerifiedBailianChannel|TestBatchInsertChannelsAsDisabled|TestActivateVerifiedUterAPIChannel' -count=1
```
结果：`ok github.com/uter-ai/uter/model`，退出码 `0`。

```bash
GOWORK=off /usr/local/go/bin/go -C /Users/lincolnhu/uter test ./service/ \
  -run 'TestBailianChannelFingerprint' -count=1
```
结果：`ok github.com/uter-ai/uter/service`，退出码 `0`。

---

## 4. 工作区差异说明

- 主工作区 `go test ./model/ ./service/ ./controller/ -count=1` 曾出现失败；失败集中在 Uter Route、UterAPI、channel pricing update 等并发会话未完成区域。
- 为排除并发 WIP 干扰，本轮最终结论以隔离工作树为准：基于最新 `origin/main`，只叠加本轮 10 个目标文件，model/service/controller 全量均通过。
- 未删除测试，未放宽断言，未忽略任何错误来换取通过。

---

## 5. 未执行 / BLOCKED 项

| 项目 | 状态 | 原因 |
|---|---|---|
| 真实百炼多 Key 授权 | BLOCKED | 无授权真实 Key 与 workspace |
| 真实计费与账单逐笔核对 | BLOCKED | 无真实调用与账单 |
| 真实创建/编辑异步 E2E | BLOCKED | 需要真实上游与生产权限 |
| SSRF 压力测试 | BLOCKED | 本轮未获授权，静态防护不等于真机结论 |
| 生产发布与线上验证 | 未执行 | 无本轮发布/重启授权 |

以上项目未用 mock 结果替代，不能写成 PASS。
