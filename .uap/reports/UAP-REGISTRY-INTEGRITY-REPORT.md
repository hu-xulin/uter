# UAP 注册表完整性报告

| 字段 | 值 |
| --- | --- |
| audit_head | 4e27ea8141d5aa40b27e06ecaaadbbcd92efd802 |
| branch | main |
| execution_id | UAP-EXEC-20261130082757-c1bb3bcf |
| worktree_fingerprint | 343802989100892eb25bc2f092e6a091db62ef6987256259f7555f527ea99bf5 |
| environment_fingerprint | 1df5a854a84ec20bd7bf0a826c440470783b2785a8130ce284b2ba986ad1343a |
| generated_at | 2026-11-30T08:27:59.064Z |

> **证据批次一致性：FAIL** — 0/28 条命令证据绑定当前 execution_id。命令证据跨批次采集，未逐条绑定当前 execution_id/HEAD；不得作为单一当前批次的最终验收依据。历史条目仅作审计追溯。


- 规范/执行器/验证器/Agent/工作流路径绑定的机器级核验结果以 AUDIT-COMMANDS.json 为准。
- 注册表一致不等于功能实现；功能结论见 UAP-EXECUTOR-COVERAGE-REPORT.md 与 UAP-VALIDATOR-COVERAGE-REPORT.md。

## 执行命令与真实退出码

| 项目 | 命令 | exit_code | 状态 | 证据 ID |
| --- | --- | --- | --- | --- |
| uap.doctor | ./uap doctor | 0 | PASS | UAP-EV-20261130062146-734e88fb |
| uap.audit | ./uap audit | 0 | PASS | UAP-EV-20261130063044-cdf6be6d |
| uap.validate.all | ./uap validate --all | 1 | FAIL | UAP-EV-20261130082643-718a5597 |
| uap.test.all | ./uap test --all | 2 | BLOCKED | — |
| uap.build | ./uap build | 0 | PASS | UAP-EV-20261130065217-1fbaf038 |
| uap.release.check | ./uap release check | 1 | FAIL | UAP-EV-20261130065233-de1ff8e8 |
| uap.report | ./uap report | 0 | PASS | UAP-EV-20261130065331-4ce0ddb4 |
| uap.verify.status | ./uap verify-status | 1 | FAIL | UAP-EV-20261130065600-f55ae4c3 |
| uap.accept.check | ./uap accept --check | 2 | BLOCKED | — |
| uap.verify.requirements | ./uap verify-requirements | 0 | PASS | UAP-EV-20261130070153-d079890b |
| uap.verify.capabilities | ./uap verify-capabilities | 0 | PASS | UAP-EV-20261130070207-99a228d2 |
| uap.verify.database | ./uap verify-database | 0 | PASS | UAP-EV-20261130070403-be2c505e |
| uap.verify.payment | ./uap verify-payment | 0 | PASS | UAP-EV-20261130070439-99d26907 |
| uap.verify.e2e | ./uap verify-e2e | 1 | FAIL | UAP-EV-20261130070902-fbc604ba |
| uap.verify.visual | ./uap verify-visual | 1 | FAIL | UAP-EV-20261130071257-c6f4dae5 |
| uap.verify.security | ./uap verify-security | 0 | PASS | UAP-EV-20261130071349-780aa7da |
| repo.verify.all | ./scripts/verify-all.sh | 1 | FAIL | — |
| go.gofmt | bash -lc test -z "$(gofmt -l .)" | 0 | PASS | — |
| go.vet | bash -lc GOWORK=off go vet ./... | 0 | PASS | — |
| go.test | make test | 2 | BLOCKED | — |
| web.typecheck | bash -lc cd web && bun run typecheck | 0 | PASS | — |
| web.lint | bash -lc cd web && bun run lint | 1 | FAIL | — |
| web.test | bash -lc cd web && bun run test | 0 | PASS | — |
| web.design.strict | bash -lc cd web && bun run lint:design:strict | 0 | PASS | — |
| web.copyright | bash -lc cd web && bun run copyright:check | 0 | PASS | — |
| web.format | bash -lc cd web && bun run format:check | 1 | FAIL | — |
| web.build.check | bash -lc cd web && bun run build:check | 0 | PASS | — |
| web.design.8 | bash -lc cd web && bun run design:8:check | 0 | PASS | — |

## 未解决问题

- 最终验收报告记录问题：147
- 缺陷登记项：10
- 批次一致性：FAIL（见 STATUS-CONSISTENCY.json）
- 历史报告不可用于当前验收：46 份（分类见 CURRENT-EXECUTION-BASELINE.json.historical_only_reports）

