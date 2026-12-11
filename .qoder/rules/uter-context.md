---
description: Uter 项目上下文加载协议（跨账号 / 跨 AI 客户端唯一口径）
alwaysApply: true
---

# Uter 项目上下文加载协议

本仓库的项目级上下文真相源在仓库内、被 git 跟踪，不依赖任何 AI 账号或客户端的私有记忆。

## 每次任务开始，按顺序执行

1. 用 Read 工具完整读取仓库根 `AGENTS.md`（不要用 `@AGENTS.md` 内联，不要凭记忆或摘要）。
2. 读取 `.agents/context/PROJECT-CONTEXT.md`（项目红线与历史决策索引）。
3. 遇到「细节见」条目，按需读取 `.agents/context/PROJECT-CONTEXT-DETAIL.md`。
4. 状态握手：`git status --short`（识别并发 WIP，绝不混入）与 `./uap status`（治理状态）。
5. 触及 `web/` 再读 `web/AGENTS.md`；触及计费 / 支付再读 `.agents/rules/billing.md`。

## 强制边界

- 不得把账号私有记忆当作项目事实来源：WorkBuddy 云端 profile、`~/.workbuddy/user-*/MEMORY.md`、`.workbuddy/memory/`、`.workbuddy-ai/memory/`、Qoder Memory（`~/.qoder/memory/`）均只作本机缓存。
- 项目名只能是 `Uter` / `uter`（U-t-e-r，中间一个 `t`）；严禁在代码、文档、UI 文案、任务描述与提交信息中使用多一个 `t` 的错误拼写。`scripts/check-project-spelling.mjs` 是阻断门禁，不得绕过。
- 需要登录凭据时，从系统设置服务端揭示链路获取，仅当次使用；禁回显，禁写入日志 / 报告 / 夹具 / 提交信息。
- 设计系统唯一权威为 UDS 8.0.0（`ACCEPTANCE_READY`、`accepted=false`），见 `AGENTS.md` §1。
- 项目 skill 唯一真源为 `.agents/skills/`；`.claude/skills/` 是有意的 Claude 运行时适配器，勿双写覆盖。
- 单分支模式：只留 `main`，禁建分支 / PR、禁 force push、禁破坏性 Git 清理；提交前重新核对暂存区。
