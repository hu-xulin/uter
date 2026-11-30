# Uter 对 UAP 的执行符合性报告

| 字段 | 值 |
| --- | --- |
| audit_head | 4e27ea8141d5aa40b27e06ecaaadbbcd92efd802 |
| branch | main |
| execution_id | UAP-EXEC-20261130082757-c1bb3bcf |
| worktree_fingerprint | 343802989100892eb25bc2f092e6a091db62ef6987256259f7555f527ea99bf5 |
| environment_fingerprint | 1df5a854a84ec20bd7bf0a826c440470783b2785a8130ce284b2ba986ad1343a |
| generated_at | 2026-11-30T08:27:59.064Z |

> **证据批次一致性：FAIL** — 0/28 条命令证据绑定当前 execution_id。命令证据跨批次采集，未逐条绑定当前 execution_id/HEAD；不得作为单一当前批次的最终验收依据。历史条目仅作审计追溯。


## 三条验收线（不得混淆）

- UAP 自身：见 UAP-SELF-AUDIT.md。
- Uter 执行：本报告。需求总数=538，报告记录的已验证=N/A，未有效验证=409。
- 业务结果：业务正确性不因测试文件或规范存在而推定；未执行项按 NOT_EXECUTED 记录。

## 历史报告口径

| 文件 | HEAD | 分类 | 可用于当前验收 |
| --- | --- | --- | --- |
| .uap/reports/ACCESSIBILITY-RESULTS.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/AUDIT-REPORT.json |  | HISTORICAL_ONLY | false |
| .uap/reports/AUTO-REPAIR.json |  | HISTORICAL_ONLY | false |
| .uap/reports/BUILD-RESULTS.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/BUSINESS-CODE-REPAIR.json | 412f0a28b12f60aadec5cfd21bb25d5cd5975ecc | HISTORICAL_ONLY | false |
| .uap/reports/CODE-REVIEW.json |  | HISTORICAL_ONLY | false |
| .uap/reports/CROSS-PLATFORM.json |  | HISTORICAL_ONLY | false |
| .uap/reports/CURRENT-EXECUTION-BASELINE.json | abefb72bb6474eddaae3a931ddf1edc3c9d52c3c | HISTORICAL_ONLY | false |
| .uap/reports/DATABASE-INTEGRATION.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/DATABASE-MIGRATIONS.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/DEFECT-REGISTRY.json |  | HISTORICAL_ONLY | false |
| .uap/reports/DELIVERY.json |  | HISTORICAL_ONLY | false |
| .uap/reports/DEPLOY-DRY-RUN.json |  | HISTORICAL_ONLY | false |
| .uap/reports/E2E-RESULTS.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/EVIDENCE-INDEX.json |  | HISTORICAL_ONLY | false |
| .uap/reports/EVIDENCE-MANIFEST.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/FINAL-ACCEPTANCE.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/FINAL-STATUS.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/FINANCIAL-INTEGRITY.json |  | HISTORICAL_ONLY | false |
| .uap/reports/H5-BROWSER-MATRIX.json |  | HISTORICAL_ONLY | false |
| .uap/reports/H5-TOUCH-PROBE.json |  | HISTORICAL_ONLY | false |
| .uap/reports/INDEPENDENT-REGRESSION.json | 412f0a28b12f60aadec5cfd21bb25d5cd5975ecc | HISTORICAL_ONLY | false |
| .uap/reports/PAYMENT-LIVE-RECONCILIATION-20261118.json |  | HISTORICAL_ONLY | false |
| .uap/reports/PAYMENT-SANDBOX.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/PHASE-2-REMAINING-WORK.json |  | HISTORICAL_ONLY | false |
| .uap/reports/QUALITY-GATES.json |  | HISTORICAL_ONLY | false |
| .uap/reports/RELEASE-CHECK.json |  | HISTORICAL_ONLY | false |
| .uap/reports/REMEDIATION-BASELINE.json | b39a35a77c4ed4cbd9863579d2ee69a9e7f690f7 | HISTORICAL_ONLY | false |
| .uap/reports/REPAIR-RUN.json |  | HISTORICAL_ONLY | false |
| .uap/reports/REQUIREMENT-INDEPENDENT-VALIDATION.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/REQUIREMENT-NOTVERIFIED-TRIAGE.json |  | HISTORICAL_ONLY | false |
| .uap/reports/REQUIREMENT-TRACEABILITY-MATRIX.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/REQUIREMENT-VERIFICATION-RESULTS.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/RUNTIME-TEST-RESULTS.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/SECURITY-SCAN.json |  | HISTORICAL_ONLY | false |
| .uap/reports/SECURITY-VERIFICATION.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/SPEC-HEADER-REPAIR.json |  | HISTORICAL_ONLY | false |
| .uap/reports/STATUS-CONSISTENCY.json | fd1f4830c240101b0c1578bd2f3169032a42e1bc | HISTORICAL_ONLY | false |
| .uap/reports/TEST-RUNS.json |  | HISTORICAL_ONLY | false |
| .uap/reports/UAP-FINAL-REMEDIATION-BASELINE.json |  | HISTORICAL_ONLY | false |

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

## 需要项目所有者决策的事项

| 编号 | 事项 | 本次执行处理 |
| --- | --- | --- |
| B01 | 旧版本已删除 | 项目所有者授权：UDS 8.0.0 为唯一设计系统；旧版本决策记录、退役证据与兼容层文件已全部删除，运行时无旧版 Token，设计门禁 fail-closed 拦截回归 |
| B02 | UDS 8.0.0 最终视觉接受 | accepted=false 保持不变 |
| B03 | 历史 BASELINE 与旧证据 | 原样保留，标记 HISTORICAL_ONLY，不篡改 |
| B04 | 历史报告和过期报告 | 保留并由当前基线自动分类 HISTORICAL_ONLY |
| B05 | 生产数据库验证 | DENY，未执行 |
| B06 | 生产部署 | DENY，未执行 |
| B07 | 真实支付和退款 | DENY，仅模拟 |
| B08 | 外部服务商沙箱调用 | 无真实凭证/授权，BLOCKED |
| B09 | 不可逆数据迁移、历史 Git 重写 | 不自动执行 |

