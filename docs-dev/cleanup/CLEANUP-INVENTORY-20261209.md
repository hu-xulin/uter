# Uter 阻塞/遗留/中断/缺陷/残留 盘点报告

| 项目 | 内容 |
|---|---|
| 日期 | 2026-12-09 16:00 GMT+8 |
| 范围 | 阻塞任务、历史遗留、中断任务、未完成、未修 bug、失效/错误文件与代码 |
| 方法 | 只读扫描：UAP 状态/任务/缺陷、git 状态、门禁命令、源码标记、时间戳 |
| 结论摘要 | **无未修复的真实产品 bug**；主要问题是并发会话临时文件与 UAP 自检探针噪音 |

---

## 1. 任务盘点（UAP `.uap/state/tasks.json`，1717 条）

| 类别 | 数量 | 状态 | 判定 |
|---|---:|---|---|
| 自检探针（probe / behavior / recovery / uap-tester） | 1595 | CREATED/WAITING_RECOVERY/RUNNING/FAILED 混杂 | **UAP 自身机制的历史噪音，非真实用户任务**，无需执行 |
| workflow（Financial Integrity Verification 等） | 40 | 多数 SUCCEEDED，1 条早期 RUNNING | 历史工作流记录，非待办 |
| 业务任务（"实现登录并补齐测试"） | 82 | 全部 CREATED | **UAP 自检模板任务，非真实需求** |
| FAILED | 21 | 全部是 `uap-tester behaviour probe` | 自检探针预期失败，**非产品 bug** |

**结论**：UAP 任务表里没有真实的用户业务任务被阻塞/中断/未完成。所有非终态条目均为 UAP 自检机制的产物。

## 2. 缺陷盘点（UAP `.uap/reports/DEFECT-REGISTRY.json`）

- 缺陷总数 10（P0×2、P1×8），状态 **FIXED×2 / VERIFIED×8** → **0 个未修复缺陷**。
- `./uap status`：open_p0=0、open_p1=0；registry 40/40 checks 通过。
- 验证器 35/37 通过：
  - `development.dependency_integrity` FAIL：Knip 把 `constants.ts` 中一条**有意的 deprecated alias 导出**（`NEW_API_COMPATIBLE_CHANNEL_TYPES`）误报为重复定义。这是工具误报，非真实缺陷。
  - `cross_platform.web_integrity` BLOCKED：历史批次指纹漂移，按 UAP §2.5 不重跑卡住的编排器。

## 3. 真实代码/门禁现状

| 检查 | 结果 |
|---|---|
| `go build ./...` | exit 0 |
| `go test ./model ./controller ./bailianv2 ./service`（上一轮） | 全绿 |
| `npx tsgo -b --force` | exit 0 |
| `i18n:check` | exit 0 |
| 全库 oxlint | 4 errors / 12 warnings，**4 errors 全部来自并发会话临时文件 `.probe*.mjs`**，0 个来自产品代码 |
| 源码 TODO/FIXME 扫描 | 6 处，均为正常技术债注释（非错误代码），删除会丢失信息 |

**结论**：产品代码无编译错误、无测试失败、无 lint error。

## 4. 文件/代码残留盘点

| 对象 | 归属 | 状态 | 处理建议 |
|---|---|---|---|
| `service/zz_tmp_inspect_test.go` | 疑似历史调试 | 12-09 之前存在，纯 `t.Logf` 检查测试 | **可清理**：无断言、无业务价值 |
| `web/.probe-links.mjs` / `.probe-tmp.mjs` / `.probe2.mjs` / `.probe3.mjs` | 并发会话（15:40–15:47 活跃） | Playwright 临时探测脚本 | **谨慎**：确认并发会话结束后清理；当前删除会中断对方工作 |
| `web/.probe-*.mjs` 产生的 4 个 lint error | 同上 | 临时文件 | 随文件清理消失 |
| `.uap/state/tasks.json` 1595 条探针 | UAP 运行时 | 运行时状态文件 | **不手改**（3.2MB 运行时数据）；可用 `uap hygiene --prune` 按保留策略处理 |
| 极小 Go 文件（constant/setup.go 等） | 产品代码 | 合法（常量/包占位） | **保留**，非垃圾 |
| `controller/ratio_sync_preset_timeout_test.go`、`web/src/lib/__tests__/dom-utils.test.ts` 等未跟踪文件 | 并发会话 | 新增测试 | **保留**，不属本任务 |

## 5. 历史日志中的"未解决项"（逐条判定）

| 未解决项 | 判定 | 可行动性 |
|---|---|---|
| UAP 全量门禁 FAILED（12-07 批次指纹漂移） | 按 UAP §2.5 不重跑卡住编排器，以轻量门禁为准 | 非产品 bug，不改 |
| 4 个既有 curly lint error | 当前扫描已不存在（并发会话已修复或被 probe error 取代） | 无需处理 |
| 外部 preset 超时 WARN | 观测项，非 bug | 保留观察 |
| Uter-Router 纯镜像模式需运营开启 | 产品 opt-in 设计，非 bug | 不改 |
| Bailian V2 全量采集保真未跑 / L0b 凭据 / L4 规则 / 前端挂载点 | 需用户提供或授权 | BLOCKED（用户已提供部分授权，凭据仍缺） |
| billing/payment 相关 BLOCKED | 需显式授权 | 本任务未授权，不改 |

---

## 6. 本轮可执行动作（依据用户授权）

1. 清理 `service/zz_tmp_inspect_test.go`（无主调试残留）。
2. 并发会话冷却后清理 `web/.probe*.mjs`（当前 12 分钟未更新，先确认无进程占用）。
3. 逐项精确提交本次修复/清理，测试通过后提交。
4. 本地构建 + 重启本机服务。

**明确不做**：
- 不改 UAP tasks.json（运行时状态，手改违反 UAP 治理）。
- 不删 UAP 自检探针记录（非产品代码）。
- 不删产品代码中的 TODO 技术债注释。
- 不碰暂存区并发会话的 7 个 UterRoute 文件。
