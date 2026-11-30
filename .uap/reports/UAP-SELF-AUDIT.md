# UAP 自身审计报告

| 字段 | 值 |
| --- | --- |
| audit_head | 4e27ea8141d5aa40b27e06ecaaadbbcd92efd802 |
| branch | main |
| execution_id | UAP-EXEC-20261130082757-c1bb3bcf |
| worktree_fingerprint | 343802989100892eb25bc2f092e6a091db62ef6987256259f7555f527ea99bf5 |
| environment_fingerprint | 1df5a854a84ec20bd7bf0a826c440470783b2785a8130ce284b2ba986ad1343a |
| generated_at | 2026-11-30T08:27:59.064Z |

> **证据批次一致性：FAIL** — 0/28 条命令证据绑定当前 execution_id。命令证据跨批次采集，未逐条绑定当前 execution_id/HEAD；不得作为单一当前批次的最终验收依据。历史条目仅作审计追溯。

## 结论

UAP 自身完整性结论以真实命令为准：PASS=17 / FAIL=8 / BLOCKED=3 / NOT_EXECUTED=0。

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

## 工作区变更（未提交内容全部保留）

共 524 项。

| 状态 | 路径 |
| --- | --- |
|  M | .github/workflows/ci.yml |
|  M | .uap/README.md |
|  M | .uap/agents/UAP-03-001-AGENT-ARCHITECTURE.md |
|  M | .uap/architecture/UAP-02-001-SYSTEM-ARCHITECTURE.md |
|  M | .uap/architecture/UAP-02-003-TECHNICAL-DECISIONS.md |
|  M | .uap/core/UAP-00-001-CORE-ARCHITECTURE.md |
|  M | .uap/core/UAP-00-004-EVIDENCE-AND-STATE.md |
|  M | .uap/cross-platform/UAP-07-001-WEB-ENGINEERING.md |
|  M | .uap/cross-platform/UAP-07-002-H5-ENGINEERING.md |
|  M | .uap/cross-platform/UAP-07-003-CROSS-PLATFORM-CONSISTENCY.md |
|  M | .uap/development/UAP-04-001-CODING-STANDARD.md |
|  M | .uap/engines/knowledge/index.mjs |
|  M | .uap/evolution/UAP-09-001-KNOWLEDGE-MANAGEMENT.md |
|  M | .uap/evolution/UAP-09-002-CONTINUOUS-EVOLUTION.md |
|  M | .uap/product/UAP-01-002-PRD-PROTOTYPE-SYNC.md |
|  M | .uap/quality/UAP-05-001-QUALITY-ENGINEERING.md |
|  M | .uap/reports/AUDIT-COMMANDS.json |
|  M | .uap/reports/DEPLOY-DRY-RUN.json |
|  M | .uap/reports/H5-BROWSER-MATRIX.json |
|  M | .uap/reports/VALIDATION-RESULTS.json |
|  M | .uap/runtime/status-engine/execution.mjs |
|  M | .uap/security/UAP-06-001-APPLICATION-SECURITY.md |
|  M | .uap/state/adr-inventory.json |
|  M | .uap/state/architecture-graph.json |
|  M | .uap/state/cli-last.json |
|  M | .uap/state/current-execution.json |
|  M | .uap/state/events.jsonl |
|  M | .uap/state/execution-closures.jsonl |
|  M | .uap/state/executions.jsonl |
|  M | .uap/state/knowledge-index.json |
|  M | .uap/state/policy-audit.jsonl |
|  M | .uap/state/recovery-verification.json |
|  M | .uap/state/runtime-health.json |
|  M | .uap/state/tasks.json |
|  M | .uap/tests/architecture-adr-traceability.test.mjs |
|  M | .uap/tests/status-snapshot.test.mjs |
|  M | .uap/tools/generate-uap-compliance-reports.mjs |
|  M | .uap/tools/report-generator.mjs |
|  M | .uap/tools/requirement-probes.mjs |
|  M | .uap/tools/spec-baseline.md |
|  M | .uap/validators/architecture/index.mjs |
|  M | .uap/validators/cross-platform/index.mjs |
|  M | AGENTS.md |
|  D | docs/adr/0002-preserve-uds-3-runtime-compatibility-boundary.md |
|  M | docs/adr/README.md |
|  M | docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md |
|  M | docs/design-system/01-BRAND-IDENTITY-STANDARD.md |
|  M | docs/design-system/02-DESIGN-PRINCIPLES-STANDARD.md |
|  M | docs/design-system/03-COLOR-STANDARD.md |
|  M | docs/design-system/04-TYPOGRAPHY-STANDARD.md |
|  M | docs/design-system/05-SPACING-AND-SIZING-STANDARD.md |
|  M | docs/design-system/06-LAYOUT-AND-GRID-STANDARD.md |
|  M | docs/design-system/07-SHAPE-AND-RADIUS-STANDARD.md |
|  M | docs/design-system/08-BORDER-AND-DIVIDER-STANDARD.md |
|  M | docs/design-system/09-ELEVATION-AND-SHADOW-STANDARD.md |
|  M | docs/design-system/10-ICONOGRAPHY-STANDARD.md |
|  M | docs/design-system/11-MOTION-AND-ANIMATION-STANDARD.md |
|  M | docs/design-system/12-RESPONSIVE-DESIGN-STANDARD.md |
|  M | docs/design-system/13-ACCESSIBILITY-STANDARD.md |
|  M | docs/design-system/14-CONTENT-AND-WRITING-STANDARD.md |
|  M | docs/design-system/15-DATA-VISUALIZATION-STANDARD.md |
|  M | docs/design-system/16-DENSITY-AND-INFORMATION-HIERARCHY-STANDARD.md |
|  M | docs/design-system/17-NAVIGATION-STANDARD.md |
|  M | docs/design-system/18-BUTTON-STANDARD.md |
|  M | docs/design-system/19-FORM-AND-INPUT-STANDARD.md |
|  M | docs/design-system/20-SELECTION-CONTROLS-STANDARD.md |
|  M | docs/design-system/21-FEEDBACK-AND-STATUS-STANDARD.md |
|  M | docs/design-system/22-OVERLAY-AND-FLOATING-STANDARD.md |
|  M | docs/design-system/23-DATA-DISPLAY-STANDARD.md |
|  M | docs/design-system/24-CODE-AND-DEVELOPER-UI-STANDARD.md |
|  M | docs/design-system/25-AUTHENTICATION-STANDARD.md |
|  M | docs/design-system/26-USER-AND-ORGANIZATION-STANDARD.md |
|  M | docs/design-system/27-BILLING-AND-PAYMENTS-STANDARD.md |
|  M | docs/design-system/28-API-AND-TOKEN-MANAGEMENT-STANDARD.md |
|  M | docs/design-system/29-MODEL-AND-CHANNEL-MANAGEMENT-STANDARD.md |
|  M | docs/design-system/30-DASHBOARD-STANDARD.md |
|  M | docs/design-system/31-PAGE-TEMPLATES-STANDARD.md |
|  M | docs/design-system/32-EMPTY-LOADING-AND-ERROR-STANDARD.md |
|  M | docs/design-system/33-LOCALIZATION-STANDARD.md |
|  M | docs/design-system/34-CROSS-PLATFORM-DESIGN-STANDARD.md |
|  M | docs/design-system/35-DESIGN-GOVERNANCE-STANDARD.md |
|  M | docs/design-system/CODE-SYNTAX-HIGHLIGHTING-STANDARD.md |
|  M | docs/design-system/DEPRECATED-REGISTRY.json |
|  M | docs/design-system/EXCEPTION-REGISTRY.json |
|  M | docs/design-system/GRADIENT-TYPOGRAPHY-STANDARD.md |
|  M | docs/design-system/UDS-8.0-FINAL-ACCEPTANCE-REPORT.md |
|  M | docs/design-system/UDS-8.0.0-FINAL-IMPLEMENTATION-AND-ACCEPTANCE-REPORT.md |
|  D | docs/design-system/audit/PHASE6-MIGRATION-EVIDENCE.md |
|  M | docs/design-system/audit/UDS8-COMPLIANCE-AUDIT-2026-11-24.md |
|  M | docs/design-system/audit/UDS8-COMPONENT-EVIDENCE-EXECUTION.md |
|  M | docs/design-system/audit/UDS8-CURRENT-HEAD-EVIDENCE.json |
|  M | docs/design-system/audit/UDS8-DECISION-BOARD.html |
|  M | docs/design-system/audit/UDS8-FINAL-ACCEPTANCE-REPORT.md |
|  M | docs/design-system/audit/UDS8-FINAL-ACCEPTANCE-SIGNATURE.json |
|  D | docs/design-system/audit/UDS8-FINAL-DECISION-AND-SIGNATURE.html |
|  M | docs/design-system/audit/UDS8-FULL-COMPLIANCE-REPORT.md |
|  D | docs/design-system/audit/UDS8-FULL-PROJECT-CLEANUP-REPORT.md |
|  D | docs/design-system/audit/UDS8-FULL-SITE-MIGRATION-REPORT.md |
|  D | docs/design-system/audit/UDS8-RETIREMENT-COMPARISON.html |
|  D | docs/design-system/audit/UDS8-RETIREMENT-EXECUTION-EVIDENCE.md |
|  M | docs/design-system/audit/UDS8-SIGNATURE-CREDENTIAL.html |
|  D | docs/design-system/audit/UDS8-UDS3-COMPATIBILITY-RETIREMENT-REPORT.md |
|  D | docs/design-system/audit/uds8-legacy-reference-report.json |
|  M | docs/design-system/registry/build.mjs |
|  M | "docs/uds8-audit-delivery/UDS8-\345\205\250\347\253\231\351\252\214\350\257\201\344\270\216\346\225\264\346\224\271\345\257\271\346\257\224\346\212\245\345\221\212.html" |
|  M | web/scripts/check-design-system-8.0.0.mjs |
|  M | web/scripts/uds8-visual-matrix-report.mjs |
|  M | web/src/design-system/__tests__/uds8-retirement-execution.test.ts |
|  M | web/src/design-system/tokens/brand-colors.ts |
|  M | web/src/design-system/tokens/semantic.css |
|  M | web/src/design-system/tokens/typography.css |
|  M | web/src/features/channels/constants.ts |
|  M | web/src/features/channels/lib/__tests__/channel-identity-isolation.test.ts |
|  M | web/src/features/channels/lib/channel-plugin-extensions.ts |
| ?? | .uap/evidence/UAP-EV-20261130045506-b7fe5a9f.json |
| ?? | .uap/evidence/UAP-EV-20261130050251-7cb3f67b.json |
| ?? | .uap/evidence/UAP-EV-20261130050305-1fc39a02.json |
| ?? | .uap/evidence/UAP-EV-20261130050333-bcd55240.json |
| ?? | .uap/evidence/UAP-EV-20261130050528-bc692ba6.json |
| ?? | .uap/evidence/UAP-EV-20261130050820-1b8d8030.json |
| ?? | .uap/evidence/UAP-EV-20261130050934-a182d063.json |
| ?? | .uap/evidence/UAP-EV-20261130051301-eb06676b.json |
| ?? | .uap/evidence/UAP-EV-20261130051500-a3230a57.json |
| ?? | .uap/evidence/UAP-EV-20261130052432-c5b9d453.json |
| ?? | .uap/evidence/UAP-EV-20261130052451-06c70f67.json |
| ?? | .uap/evidence/UAP-EV-20261130052513-3d3e0353.json |
| ?? | .uap/evidence/UAP-EV-20261130052526-0977d210.json |
| ?? | .uap/evidence/UAP-EV-20261130052551-5b82844b.json |
| ?? | .uap/evidence/UAP-EV-20261130052608-ea4a2920.json |
| ?? | .uap/evidence/UAP-EV-20261130052622-e5d98d58.json |
| ?? | .uap/evidence/UAP-EV-20261130052634-15bc0557.json |
| ?? | .uap/evidence/UAP-EV-20261130052646-26e3f2ff.json |
| ?? | .uap/evidence/UAP-EV-20261130052702-54c438d8.json |
| ?? | .uap/evidence/UAP-EV-20261130052712-4c892c48.json |
| ?? | .uap/evidence/UAP-EV-20261130052722-a1bbbcd7.json |
| ?? | .uap/evidence/UAP-EV-20261130052731-c880bd31.json |
| ?? | .uap/evidence/UAP-EV-20261130052740-2d49e500.json |
| ?? | .uap/evidence/UAP-EV-20261130052749-a3d1c0b2.json |
| ?? | .uap/evidence/UAP-EV-20261130052759-1e47ea86.json |
| ?? | .uap/evidence/UAP-EV-20261130052818-c0fbde00.json |
| ?? | .uap/evidence/UAP-EV-20261130053115-ac9bbdd9.json |
| ?? | .uap/evidence/UAP-EV-20261130053128-7034eec1.json |
| ?? | .uap/evidence/UAP-EV-20261130053138-f093624b.json |
| ?? | .uap/evidence/UAP-EV-20261130053205-2e02dc40.json |
| ?? | .uap/evidence/UAP-EV-20261130053216-44639ae8.json |
| ?? | .uap/evidence/UAP-EV-20261130053225-61d9b9ce.json |
| ?? | .uap/evidence/UAP-EV-20261130053234-28bceb92.json |
| ?? | .uap/evidence/UAP-EV-20261130053244-2b736398.json |
| ?? | .uap/evidence/UAP-EV-20261130053255-aa59be27.json |
| ?? | .uap/evidence/UAP-EV-20261130053305-fc7f0aa5.json |
| ?? | .uap/evidence/UAP-EV-20261130053316-a27bdeac.json |
| ?? | .uap/evidence/UAP-EV-20261130053327-b06bd8c3.json |
| ?? | .uap/evidence/UAP-EV-20261130053336-21393aeb.json |
| ?? | .uap/evidence/UAP-EV-20261130053346-d05c966b.json |
| ?? | .uap/evidence/UAP-EV-20261130053357-91affa45.json |
| ?? | .uap/evidence/UAP-EV-20261130053406-7cc3b17f.json |
| ?? | .uap/evidence/UAP-EV-20261130053436-0af21925.json |
| ?? | .uap/evidence/UAP-EV-20261130053447-ccc15b06.json |
| ?? | .uap/evidence/UAP-EV-20261130053456-f26f1e2b.json |
| ?? | .uap/evidence/UAP-EV-20261130053505-05871013.json |
| ?? | .uap/evidence/UAP-EV-20261130053513-091ddd8f.json |
| ?? | .uap/evidence/UAP-EV-20261130053521-b965f467.json |
| ?? | .uap/evidence/UAP-EV-20261130053529-ca3b43ac.json |
| ?? | .uap/evidence/UAP-EV-20261130053537-65c6ea79.json |
| ?? | .uap/evidence/UAP-EV-20261130053542-c0b168b5.json |
| ?? | .uap/evidence/UAP-EV-20261130053715-473cca94.json |
| ?? | .uap/evidence/UAP-EV-20261130053720-1a737789.json |
| ?? | .uap/evidence/UAP-EV-20261130053724-5822a0b4.json |
| ?? | .uap/evidence/UAP-EV-20261130053739-e6a68cd3.json |
| ?? | .uap/evidence/UAP-EV-20261130053745-74dfc2e0.json |
| ?? | .uap/evidence/UAP-EV-20261130053755-490b2677.json |
| ?? | .uap/evidence/UAP-EV-20261130053805-ec7c8bac.json |
| ?? | .uap/evidence/UAP-EV-20261130053815-c704eaad.json |
| ?? | .uap/evidence/UAP-EV-20261130053934-97a17793.json |
| ?? | .uap/evidence/UAP-EV-20261130054033-ceef0355.json |
| ?? | .uap/evidence/UAP-EV-20261130060651-e32c2290.json |
| ?? | .uap/evidence/UAP-EV-20261130060945-9eaf31f8.json |
| ?? | .uap/evidence/UAP-EV-20261130061612-9e6e15c0.json |
| ?? | .uap/evidence/UAP-EV-20261130061644-fe00a6ec.json |
| ?? | .uap/evidence/UAP-EV-20261130061805-a7960431.json |
| ?? | .uap/evidence/UAP-EV-20261130061813-874db1ce.json |
| ?? | .uap/evidence/UAP-EV-20261130061820-25e1a139.json |
| ?? | .uap/evidence/UAP-EV-20261130061847-1af8113e.json |
| ?? | .uap/evidence/UAP-EV-20261130061858-999025ec.json |
| ?? | .uap/evidence/UAP-EV-20261130061909-93355b3b.json |
| ?? | .uap/evidence/UAP-EV-20261130061911-412d2643.json |
| ?? | .uap/evidence/UAP-EV-20261130061918-82dd410b.json |
| ?? | .uap/evidence/UAP-EV-20261130061929-fece2b1d.json |
| ?? | .uap/evidence/UAP-EV-20261130061937-94b4ab15.json |
| ?? | .uap/evidence/UAP-EV-20261130061945-504ebbb6.json |
| ?? | .uap/evidence/UAP-EV-20261130061956-996adbd0.json |
| ?? | .uap/evidence/UAP-EV-20261130061956-f582e069.json |
| ?? | .uap/evidence/UAP-EV-20261130062004-2715c922.json |
| ?? | .uap/evidence/UAP-EV-20261130062014-bc0cbfca.json |
| ?? | .uap/evidence/UAP-EV-20261130062020-886f31dd.json |
| ?? | .uap/evidence/UAP-EV-20261130062026-9305e0fd.json |
| ?? | .uap/evidence/UAP-EV-20261130062032-23a106f2.json |
| ?? | .uap/evidence/UAP-EV-20261130062037-1232f9ff.json |
| ?? | .uap/evidence/UAP-EV-20261130062043-6d7a83a1.json |
| ?? | .uap/evidence/UAP-EV-20261130062045-c8f4bb26.json |
| ?? | .uap/evidence/UAP-EV-20261130062053-9c2ae5d6.json |
| ?? | .uap/evidence/UAP-EV-20261130062101-5a5b6959.json |
| ?? | .uap/evidence/UAP-EV-20261130062104-1c3b57ca.json |
| ?? | .uap/evidence/UAP-EV-20261130062108-d0e11e44.json |
| ?? | .uap/evidence/UAP-EV-20261130062111-9769b287.json |
| ?? | .uap/evidence/UAP-EV-20261130062116-13fff39d.json |
| ?? | .uap/evidence/UAP-EV-20261130062118-5e43c805.json |
| ?? | .uap/evidence/UAP-EV-20261130062124-f37936b3.json |
| ?? | .uap/evidence/UAP-EV-20261130062128-50585c4d.json |
| ?? | .uap/evidence/UAP-EV-20261130062132-408e5ed0.json |
| ?? | .uap/evidence/UAP-EV-20261130062135-cde2b8eb.json |
| ?? | .uap/evidence/UAP-EV-20261130062143-06bbd81e.json |
| ?? | .uap/evidence/UAP-EV-20261130062146-734e88fb.json |
| ?? | .uap/evidence/UAP-EV-20261130062150-e717b38c.json |
| ?? | .uap/evidence/UAP-EV-20261130062157-86c4513e.json |
| ?? | .uap/evidence/UAP-EV-20261130062202-fce12b93.json |
| ?? | .uap/evidence/UAP-EV-20261130062207-dfdb2243.json |
| ?? | .uap/evidence/UAP-EV-20261130062213-e182ce82.json |
| ?? | .uap/evidence/UAP-EV-20261130062218-6f1c7d2b.json |
| ?? | .uap/evidence/UAP-EV-20261130062227-8ff0b8b5.json |
| ?? | .uap/evidence/UAP-EV-20261130062240-2f745953.json |
| ?? | .uap/evidence/UAP-EV-20261130062250-f45815b4.json |
| ?? | .uap/evidence/UAP-EV-20261130062305-636d0151.json |
| ?? | .uap/evidence/UAP-EV-20261130062329-4d5bf24e.json |
| ?? | .uap/evidence/UAP-EV-20261130062343-e60924af.json |
| ?? | .uap/evidence/UAP-EV-20261130062353-82167214.json |
| ?? | .uap/evidence/UAP-EV-20261130062400-da2d150a.json |
| ?? | .uap/evidence/UAP-EV-20261130062410-3ddb4ed2.json |
| ?? | .uap/evidence/UAP-EV-20261130062418-a6b9c4b0.json |
| ?? | .uap/evidence/UAP-EV-20261130062421-d12ef377.json |
| ?? | .uap/evidence/UAP-EV-20261130062428-c47fe608.json |
| ?? | .uap/evidence/UAP-EV-20261130062436-42d69367.json |
| ?? | .uap/evidence/UAP-EV-20261130062443-9b82ee4b.json |
| ?? | .uap/evidence/UAP-EV-20261130062447-1b5e74f9.json |
| ?? | .uap/evidence/UAP-EV-20261130062450-1a9d0ffe.json |
| ?? | .uap/evidence/UAP-EV-20261130062458-31aa8cdf.json |
| ?? | .uap/evidence/UAP-EV-20261130062458-a7eee5d7.json |
| ?? | .uap/evidence/UAP-EV-20261130062507-0be350ba.json |
| ?? | .uap/evidence/UAP-EV-20261130062507-f2bcbe1a.json |
| ?? | .uap/evidence/UAP-EV-20261130062514-1a34ac47.json |
| ?? | .uap/evidence/UAP-EV-20261130062515-668fbff6.json |
| ?? | .uap/evidence/UAP-EV-20261130062522-ba979455.json |
| ?? | .uap/evidence/UAP-EV-20261130062530-f31b2b21.json |
| ?? | .uap/evidence/UAP-EV-20261130062533-72b54700.json |
| ?? | .uap/evidence/UAP-EV-20261130062543-084429c8.json |
| ?? | .uap/evidence/UAP-EV-20261130062556-7dee0570.json |
| ?? | .uap/evidence/UAP-EV-20261130062609-98565c7e.json |
| ?? | .uap/evidence/UAP-EV-20261130062634-de1adf6b.json |
| ?? | .uap/evidence/UAP-EV-20261130062641-57247f82.json |
| ?? | .uap/evidence/UAP-EV-20261130062650-4b252190.json |
| ?? | .uap/evidence/UAP-EV-20261130062659-c832b642.json |
| ?? | .uap/evidence/UAP-EV-20261130062711-a7f6ae7e.json |
| ?? | .uap/evidence/UAP-EV-20261130062720-b0011b33.json |
| ?? | .uap/evidence/UAP-EV-20261130062728-15f85aa8.json |
| ?? | .uap/evidence/UAP-EV-20261130062737-a0b01b12.json |
| ?? | .uap/evidence/UAP-EV-20261130062744-0eaeb209.json |
| ?? | .uap/evidence/UAP-EV-20261130062925-9074689e.json |
| ?? | .uap/evidence/UAP-EV-20261130062933-96725930.json |
| ?? | .uap/evidence/UAP-EV-20261130062941-bc3fdff5.json |
| ?? | .uap/evidence/UAP-EV-20261130063007-1190e707.json |
| ?? | .uap/evidence/UAP-EV-20261130063016-29f3efd3.json |
| ?? | .uap/evidence/UAP-EV-20261130063021-3058de47.json |
| ?? | .uap/evidence/UAP-EV-20261130063027-b620b6ce.json |
| ?? | .uap/evidence/UAP-EV-20261130063044-cdf6be6d.json |
| ?? | .uap/evidence/UAP-EV-20261130063050-8a542cff.json |
| ?? | .uap/evidence/UAP-EV-20261130063056-f83ffc23.json |
| ?? | .uap/evidence/UAP-EV-20261130063101-10301edf.json |
| ?? | .uap/evidence/UAP-EV-20261130063120-f97e8b20.json |
| ?? | .uap/evidence/UAP-EV-20261130063126-40d5b479.json |
| ?? | .uap/evidence/UAP-EV-20261130063131-bca55958.json |
| ?? | .uap/evidence/UAP-EV-20261130063137-8a1d9a26.json |
| ?? | .uap/evidence/UAP-EV-20261130063146-567252dd.json |
| ?? | .uap/evidence/UAP-EV-20261130063152-cfaab513.json |
| ?? | .uap/evidence/UAP-EV-20261130063158-0e754d40.json |
| ?? | .uap/evidence/UAP-EV-20261130063203-6500fe7b.json |
| ?? | .uap/evidence/UAP-EV-20261130063209-d5fd6638.json |
| ?? | .uap/evidence/UAP-EV-20261130063214-e915c225.json |
| ?? | .uap/evidence/UAP-EV-20261130063220-e89431a1.json |
| ?? | .uap/evidence/UAP-EV-20261130063226-24922f98.json |
| ?? | .uap/evidence/UAP-EV-20261130063232-1e3df937.json |
| ?? | .uap/evidence/UAP-EV-20261130063247-26a3d491.json |
| ?? | .uap/evidence/UAP-EV-20261130063257-25525d04.json |
| ?? | .uap/evidence/UAP-EV-20261130063304-d111f2d9.json |
| ?? | .uap/evidence/UAP-EV-20261130063313-eac31aa7.json |
| ?? | .uap/evidence/UAP-EV-20261130063321-e1f31f9b.json |
| ?? | .uap/evidence/UAP-EV-20261130063327-7b95fb42.json |
| ?? | .uap/evidence/UAP-EV-20261130063334-5ceaa31f.json |
| ?? | .uap/evidence/UAP-EV-20261130063345-ca22a600.json |
| ?? | .uap/evidence/UAP-EV-20261130063352-725fc744.json |
| ?? | .uap/evidence/UAP-EV-20261130063529-f9b56adc.json |
| ?? | .uap/evidence/UAP-EV-20261130063540-263d3e5e.json |
| ?? | .uap/evidence/UAP-EV-20261130063547-89df96f4.json |
| ?? | .uap/evidence/UAP-EV-20261130063617-683ee63f.json |
| ?? | .uap/evidence/UAP-EV-20261130063626-1592cc5a.json |
| ?? | .uap/evidence/UAP-EV-20261130063633-88061849.json |
| ?? | .uap/evidence/UAP-EV-20261130063639-490778cb.json |
| ?? | .uap/evidence/UAP-EV-20261130063649-bd7e9e8e.json |
| ?? | .uap/evidence/UAP-EV-20261130063753-adb38504.json |
| ?? | .uap/evidence/UAP-EV-20261130063801-8a04a9e2.json |
| ?? | .uap/evidence/UAP-EV-20261130063809-662db161.json |

（仅展示前 300 项，完整清单以 git status --porcelain 为准）

