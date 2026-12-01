# Evidence Index

> 由 `./uap report` 依据真实运行产物生成 · 2026-11-30T20:41:21.196Z · UAP 1.1.0
> 数据来源：`.uap/state/`、`.uap/reports/*.json`、`.uap/evidence/` 与实时文件系统探测。

## 汇总

证据总数 **3691**；SHA-256 校验通过 **3691**；失败 **0**。证据为 append-only，同 ID 覆盖写入会被拒绝。

## 逐条索引

| 证据 ID | 类型 | 命令 | 退出码 | 时间 | 完整性 |
| --- | --- | --- | --- | --- | --- |
| UAP-EV-20261113030342-1e3f21d2 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-13T03:03:42.734Z | HASH_OK |
| UAP-EV-20261113030342-20cc1eb2 | real_code_repair_command | go test ./model/ -run ^TestReproTrailingSlashCanonicalPathBreaksChannelMatching$ -count=1 | 1 | 2026-11-13T03:03:42.524Z | HASH_OK |
| UAP-EV-20261113030342-375d5e8d | real_code_repair_command | go vet ./common/ ./model/ | 0 | 2026-11-13T03:03:42.705Z | HASH_OK |
| UAP-EV-20261113030342-becc5e9f | real_code_repair_command | go test ./common/ -run ^TestCanonicalUpstreamPath -count=1 | 0 | 2026-11-13T03:03:42.643Z | HASH_OK |
| UAP-EV-20261113030342-c6934c0c | real_code_repair_command | go test ./common/ -count=1 | 0 | 2026-11-13T03:03:42.675Z | HASH_OK |
| UAP-EV-20261113030342-fb6e12f6 | real_code_repair_command | go test ./model/ -run ^TestReproTrailingSlashCanonicalPathBreaksChannelMatching$ -count=1 | 0 | 2026-11-13T03:03:42.610Z | HASH_OK |
| UAP-EV-20261113030342-fc8531a8 | real_code_repair_result | — | 0 | 2026-11-13T03:03:42.766Z | HASH_OK |
| UAP-EV-20261128062355-90460540 | cli_command | uap status | 0 | 2026-11-28T06:23:55.023Z | HASH_OK |
| UAP-EV-20261128080836-6adedd18 | cli_command | uap status | 0 | 2026-11-28T08:08:36.199Z | HASH_OK |
| UAP-EV-20261128130119-5a53693d | cli_command | uap status | 0 | 2026-11-28T13:01:19.487Z | HASH_OK |
| UAP-EV-20261128130154-2d9f666a | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-28T13:01:54.277Z | HASH_OK |
| UAP-EV-20261128130156-c9d806ac | validator_result | uap validate core.execution_integrity | 0 | 2026-11-28T13:01:56.972Z | HASH_OK |
| UAP-EV-20261128130159-b0122ae0 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-28T13:01:59.411Z | HASH_OK |
| UAP-EV-20261128130204-2f5ee7bb | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-28T13:02:04.809Z | HASH_OK |
| UAP-EV-20261128130209-7306e779 | cli_command | uap validate | 0 | 2026-11-28T13:02:09.249Z | HASH_OK |
| UAP-EV-20261128144944-4fbc7965 | cli_command | uap status | 0 | 2026-11-28T14:49:44.948Z | HASH_OK |
| UAP-EV-20261128144949-afb296e8 | cli_command | uap task list | 0 | 2026-11-28T14:49:49.150Z | HASH_OK |
| UAP-EV-20261128154011-c09baafb | task_step | step:probe.step1 | 0 | 2026-11-28T15:40:11.688Z | HASH_OK |
| UAP-EV-20261128154014-86e71b28 | task_step | step:probe.step1 | 0 | 2026-11-28T15:40:14.855Z | HASH_OK |
| UAP-EV-20261128154019-d2ddbacd | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T15:40:19.972Z | HASH_OK |
| UAP-EV-20261128154109-d8cc3597 | task_step | step:probe.step1 | 0 | 2026-11-28T15:41:09.842Z | HASH_OK |
| UAP-EV-20261128154112-52c74399 | task_step | step:probe.step1 | 0 | 2026-11-28T15:41:12.934Z | HASH_OK |
| UAP-EV-20261128154117-ab4417f5 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T15:41:17.820Z | HASH_OK |
| UAP-EV-20261128154213-88ac1784 | task_step | step:probe.step1 | 0 | 2026-11-28T15:42:13.366Z | HASH_OK |
| UAP-EV-20261128154216-3e99b49f | task_step | step:probe.step1 | 0 | 2026-11-28T15:42:16.231Z | HASH_OK |
| UAP-EV-20261128154221-8748d658 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T15:42:21.420Z | HASH_OK |
| UAP-EV-20261128154224-92796596 | requirement_behavior_verification | go test ./service/paymentsandbox/ -count=1 -v -run TestDuplicateNotificationIsIdempotent\|TestSignatureVerificationRejectsTampered\|TestOrderQueryFourState\|TestRefundStatusIdempotent\|TestAmountSnapshotMismatchRejected | 0 | 2026-11-28T15:42:24.139Z | HASH_OK |
| UAP-EV-20261128154226-cddec2c1 | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-11-28T15:42:26.113Z | HASH_OK |
| UAP-EV-20261128154228-ee1ae7cc | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-11-28T15:42:28.052Z | HASH_OK |
| UAP-EV-20261128155416-4f53a847 | task_step | step:probe.step1 | 0 | 2026-11-28T15:54:16.823Z | HASH_OK |
| UAP-EV-20261128155420-825917d1 | task_step | step:probe.step1 | 0 | 2026-11-28T15:54:20.120Z | HASH_OK |
| UAP-EV-20261128155425-59e5a01b | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T15:54:25.327Z | HASH_OK |
| UAP-EV-20261128155509-6629eda3 | task_step | step:probe.step1 | 0 | 2026-11-28T15:55:09.091Z | HASH_OK |
| UAP-EV-20261128155512-ad1793d1 | task_step | step:probe.step1 | 0 | 2026-11-28T15:55:12.725Z | HASH_OK |
| UAP-EV-20261128155518-ad7bdde8 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T15:55:18.410Z | HASH_OK |
| UAP-EV-20261128155524-53e0abe4 | requirement_behavior_verification | go test ./service/paymentsandbox/ -count=1 -v -run TestDuplicateNotificationIsIdempotent\|TestSignatureVerificationRejectsTampered\|TestOrderQueryFourState\|TestRefundStatusIdempotent\|TestAmountSnapshotMismatchRejected | 0 | 2026-11-28T15:55:24.415Z | HASH_OK |
| UAP-EV-20261128155527-99209a2c | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-11-28T15:55:27.229Z | HASH_OK |
| UAP-EV-20261128155530-b5f256d9 | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-11-28T15:55:30.394Z | HASH_OK |
| UAP-EV-20261128170219-46eea99b | cli_command | uap status | 0 | 2026-11-28T17:02:19.372Z | HASH_OK |
| UAP-EV-20261128170222-3f622921 | task_step | step:__health_step__ | 0 | 2026-11-28T17:02:22.026Z | HASH_OK |
| UAP-EV-20261128170224-6494b80a | task_result | uap task run UAP-TASK-HEALTH-20261128170221-64d215aa | 0 | 2026-11-28T17:02:24.546Z | HASH_OK |
| UAP-EV-20261128170227-95847878 | task_step | step:probe.step1 | 0 | 2026-11-28T17:02:27.820Z | HASH_OK |
| UAP-EV-20261128170230-bb8b659f | recovery | uap task resume UAP-TASK-INTERRUPT-20261128170227-fef49dcc | 0 | 2026-11-28T17:02:30.456Z | HASH_OK |
| UAP-EV-20261128170232-2102b076 | task_step | step:probe.step2 | 0 | 2026-11-28T17:02:32.776Z | HASH_OK |
| UAP-EV-20261128170234-ce76af54 | task_step | step:probe.step3 | 0 | 2026-11-28T17:02:34.998Z | HASH_OK |
| UAP-EV-20261128170237-53e2c128 | task_result | uap task run UAP-TASK-INTERRUPT-20261128170227-fef49dcc | 0 | 2026-11-28T17:02:37.531Z | HASH_OK |
| UAP-EV-20261128170239-69f21052 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261128170227-fef49dcc | 0 | 2026-11-28T17:02:39.836Z | HASH_OK |
| UAP-EV-20261128170241-c3c9ed8c | health_probe | evidence-engine.health() | 0 | 2026-11-28T17:02:41.788Z | HASH_OK |
| UAP-EV-20261128170245-57e955f6 | runtime_start | uap doctor | 0 | 2026-11-28T17:02:45.624Z | HASH_OK |
| UAP-EV-20261128170248-afcfce54 | task_step | step:probe.step1 | 0 | 2026-11-28T17:02:48.069Z | HASH_OK |
| UAP-EV-20261128170250-bea59450 | recovery | uap task resume UAP-TASK-INTERRUPT-20261128170247-1c7ae838 | 0 | 2026-11-28T17:02:50.694Z | HASH_OK |
| UAP-EV-20261128170253-70dbe047 | task_step | step:probe.step2 | 0 | 2026-11-28T17:02:53.343Z | HASH_OK |
| UAP-EV-20261128170255-fb85a7c9 | task_step | step:probe.step3 | 0 | 2026-11-28T17:02:55.802Z | HASH_OK |
| UAP-EV-20261128170258-e6682e9d | task_result | uap task run UAP-TASK-INTERRUPT-20261128170247-1c7ae838 | 0 | 2026-11-28T17:02:58.569Z | HASH_OK |
| UAP-EV-20261128170300-f1900bee | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261128170247-1c7ae838 | 0 | 2026-11-28T17:03:00.959Z | HASH_OK |
| UAP-EV-20261128170305-ed35cfac | cli_command | uap doctor | 0 | 2026-11-28T17:03:05.081Z | HASH_OK |
| UAP-EV-20261128170316-4919a9d6 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-28T17:03:16.779Z | HASH_OK |
| UAP-EV-20261128170319-a570628d | validator_result | uap validate core.execution_integrity | 0 | 2026-11-28T17:03:19.638Z | HASH_OK |
| UAP-EV-20261128170322-4e829c61 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-28T17:03:22.167Z | HASH_OK |
| UAP-EV-20261128170330-d39207eb | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-28T17:03:30.180Z | HASH_OK |
| UAP-EV-20261128170332-9cbdd31b | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-28T17:03:32.209Z | HASH_OK |
| UAP-EV-20261128170334-4448432a | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-28T17:03:34.245Z | HASH_OK |
| UAP-EV-20261128170336-2c74edcc | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-28T17:03:36.242Z | HASH_OK |
| UAP-EV-20261128170338-7686f913 | validator_result | uap validate architecture.consistency | 0 | 2026-11-28T17:03:38.440Z | HASH_OK |
| UAP-EV-20261128170340-0e51f241 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-28T17:03:40.443Z | HASH_OK |
| UAP-EV-20261128170342-61113346 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-28T17:03:42.474Z | HASH_OK |
| UAP-EV-20261128170344-c2153b32 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-28T17:03:44.454Z | HASH_OK |
| UAP-EV-20261128170346-13950c63 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-28T17:03:46.599Z | HASH_OK |
| UAP-EV-20261128170348-c9a2a7fa | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-28T17:03:48.599Z | HASH_OK |
| UAP-EV-20261128170350-5b91e43c | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-28T17:03:50.756Z | HASH_OK |
| UAP-EV-20261128170353-6492d86c | validator_result | uap validate development.coding_compliance | 0 | 2026-11-28T17:03:53.576Z | HASH_OK |
| UAP-EV-20261128170355-8d7034f6 | validator_result | uap validate development.review_integrity | 0 | 2026-11-28T17:03:55.678Z | HASH_OK |
| UAP-EV-20261128170403-ce47747c | validator_result | uap validate development.dependency_integrity | 1 | 2026-11-28T17:04:03.312Z | HASH_OK |
| UAP-EV-20261128170405-5fc2a274 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-28T17:04:05.459Z | HASH_OK |
| UAP-EV-20261128170407-4c690841 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-28T17:04:07.498Z | HASH_OK |
| UAP-EV-20261128170409-f6f88c13 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-28T17:04:09.545Z | HASH_OK |
| UAP-EV-20261128170411-0a8d8aca | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-28T17:04:11.602Z | HASH_OK |
| UAP-EV-20261128170413-8b96734d | validator_result | uap validate security.application_integrity | 0 | 2026-11-28T17:04:13.842Z | HASH_OK |
| UAP-EV-20261128170415-baf64f4e | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-28T17:04:15.921Z | HASH_OK |
| UAP-EV-20261128170418-eda9238d | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-28T17:04:18.816Z | HASH_OK |
| UAP-EV-20261128170421-a05a138b | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-28T17:04:21.564Z | HASH_OK |
| UAP-EV-20261128170550-f576d359 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-28T17:05:50.622Z | HASH_OK |
| UAP-EV-20261128170552-23ba827d | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-28T17:05:52.773Z | HASH_OK |
| UAP-EV-20261128170554-61c9b22d | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-28T17:05:54.682Z | HASH_OK |
| UAP-EV-20261128170604-9400a94e | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-28T17:06:04.912Z | HASH_OK |
| UAP-EV-20261128170607-db1bec82 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-28T17:06:07.435Z | HASH_OK |
| UAP-EV-20261128170609-eec74b9e | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-28T17:06:09.436Z | HASH_OK |
| UAP-EV-20261128170611-9f76fcd6 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-28T17:06:11.458Z | HASH_OK |
| UAP-EV-20261128170615-8bc88092 | cli_command | uap validate --all | 1 | 2026-11-28T17:06:15.466Z | HASH_OK |
| UAP-EV-20261128170704-7aa2ddd9 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-28T17:07:04.244Z | HASH_OK |
| UAP-EV-20261128170707-a467c171 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-28T17:07:07.207Z | HASH_OK |
| UAP-EV-20261128170709-306e2cc3 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-28T17:07:09.376Z | HASH_OK |
| UAP-EV-20261128170716-f8fcb1b1 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-28T17:07:16.610Z | HASH_OK |
| UAP-EV-20261128170718-732488c9 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-28T17:07:18.606Z | HASH_OK |
| UAP-EV-20261128170720-86628ecf | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-28T17:07:20.622Z | HASH_OK |
| UAP-EV-20261128170722-769d6b4f | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-28T17:07:22.618Z | HASH_OK |
| UAP-EV-20261128170724-28e4f3cd | validator_result | uap validate architecture.consistency | 0 | 2026-11-28T17:07:24.647Z | HASH_OK |
| UAP-EV-20261128170726-db69a28e | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-28T17:07:26.864Z | HASH_OK |
| UAP-EV-20261128170729-da29b734 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-28T17:07:29.075Z | HASH_OK |
| UAP-EV-20261128170731-3b5e3dba | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-28T17:07:31.133Z | HASH_OK |
| UAP-EV-20261128170733-98887520 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-28T17:07:33.220Z | HASH_OK |
| UAP-EV-20261128170735-66353988 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-28T17:07:35.138Z | HASH_OK |
| UAP-EV-20261128170737-e72e46e5 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-28T17:07:37.133Z | HASH_OK |
| UAP-EV-20261128170739-0c010ee4 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-28T17:07:39.881Z | HASH_OK |
| UAP-EV-20261128170741-075ae5df | validator_result | uap validate development.review_integrity | 0 | 2026-11-28T17:07:41.883Z | HASH_OK |
| UAP-EV-20261128170748-b691c4a8 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-28T17:07:48.711Z | HASH_OK |
| UAP-EV-20261128170750-d28635be | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-28T17:07:50.798Z | HASH_OK |
| UAP-EV-20261128170752-6ba2201e | validator_result | uap validate quality.test_integrity | 0 | 2026-11-28T17:07:52.704Z | HASH_OK |
| UAP-EV-20261128170754-8ad4d2fa | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-28T17:07:54.695Z | HASH_OK |
| UAP-EV-20261128170756-d78b0977 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-28T17:07:56.703Z | HASH_OK |
| UAP-EV-20261128170758-b81f6d6b | validator_result | uap validate security.application_integrity | 0 | 2026-11-28T17:07:58.829Z | HASH_OK |
| UAP-EV-20261128170800-c6b0219c | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-28T17:08:00.749Z | HASH_OK |
| UAP-EV-20261128170803-309aca71 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-28T17:08:03.247Z | HASH_OK |
| UAP-EV-20261128170805-3336fddd | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-28T17:08:05.426Z | HASH_OK |
| UAP-EV-20261128170930-8e61ff45 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-28T17:09:30.789Z | HASH_OK |
| UAP-EV-20261128170932-d838e27d | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-28T17:09:32.898Z | HASH_OK |
| UAP-EV-20261128170934-7b25c10b | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-28T17:09:34.826Z | HASH_OK |
| UAP-EV-20261128170944-34b4d7a7 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-28T17:09:44.797Z | HASH_OK |
| UAP-EV-20261128170947-a455cbd9 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-28T17:09:47.375Z | HASH_OK |
| UAP-EV-20261128170949-d713be22 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-28T17:09:49.396Z | HASH_OK |
| UAP-EV-20261128170951-15f9fc3e | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-28T17:09:51.414Z | HASH_OK |
| UAP-EV-20261128170955-425bfe3a | cli_command | uap validate --all | 0 | 2026-11-28T17:09:55.478Z | HASH_OK |
| UAP-EV-20261128171025-153b1af7 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-28T17:10:25.675Z | HASH_OK |
| UAP-EV-20261128171027-f8536240 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-28T17:10:27.946Z | HASH_OK |
| UAP-EV-20261128171029-42a43428 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-28T17:10:29.787Z | HASH_OK |
| UAP-EV-20261128171031-d15a2eca | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-28T17:10:31.620Z | HASH_OK |
| UAP-EV-20261128171033-073f65b1 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-28T17:10:33.441Z | HASH_OK |
| UAP-EV-20261128171035-0b38d8f3 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-28T17:10:35.267Z | HASH_OK |
| UAP-EV-20261128171037-fbc46dcd | real_code_repair_result | — | 0 | 2026-11-28T17:10:37.079Z | HASH_OK |
| UAP-EV-20261128171144-810d4890 | task_step | step:probe.step1 | 0 | 2026-11-28T17:11:44.989Z | HASH_OK |
| UAP-EV-20261128171148-803c8342 | task_step | step:probe.step1 | 0 | 2026-11-28T17:11:48.057Z | HASH_OK |
| UAP-EV-20261128171153-b082aa5b | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T17:11:53.117Z | HASH_OK |
| UAP-EV-20261128171200-15729ec2 | task_step | step:probe.step1 | 0 | 2026-11-28T17:12:00.597Z | HASH_OK |
| UAP-EV-20261128171203-acd59e26 | task_step | step:probe.step1 | 0 | 2026-11-28T17:12:03.388Z | HASH_OK |
| UAP-EV-20261128171208-e2a8e6e5 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T17:12:08.462Z | HASH_OK |
| UAP-EV-20261128171215-b0330dfd | task_step | step:probe.step1 | 0 | 2026-11-28T17:12:15.803Z | HASH_OK |
| UAP-EV-20261128171218-072eead7 | task_step | step:probe.step1 | 0 | 2026-11-28T17:12:18.602Z | HASH_OK |
| UAP-EV-20261128171223-5367fcdf | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T17:12:23.677Z | HASH_OK |
| UAP-EV-20261128171231-13bd9efc | task_step | step:probe.step1 | 0 | 2026-11-28T17:12:31.986Z | HASH_OK |
| UAP-EV-20261128171234-05249c07 | task_step | step:probe.step1 | 0 | 2026-11-28T17:12:34.763Z | HASH_OK |
| UAP-EV-20261128171239-5dfb6d41 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T17:12:39.878Z | HASH_OK |
| UAP-EV-20261128171247-a5f74142 | task_step | step:probe.step1 | 0 | 2026-11-28T17:12:47.260Z | HASH_OK |
| UAP-EV-20261128171250-185b7635 | task_step | step:probe.step1 | 0 | 2026-11-28T17:12:50.040Z | HASH_OK |
| UAP-EV-20261128171255-5e21e92a | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T17:12:55.139Z | HASH_OK |
| UAP-EV-20261128171258-c5fe365c | task_step | step:__health_step__ | 0 | 2026-11-28T17:12:58.442Z | HASH_OK |
| UAP-EV-20261128171301-d3496fc0 | task_result | uap task run UAP-TASK-HEALTH-20261128171258-9e83977b | 0 | 2026-11-28T17:13:01.005Z | HASH_OK |
| UAP-EV-20261128171304-86b4590e | task_step | step:probe.step1 | 0 | 2026-11-28T17:13:04.225Z | HASH_OK |
| UAP-EV-20261128171306-947578ae | recovery | uap task resume UAP-TASK-INTERRUPT-20261128171303-33122098 | 0 | 2026-11-28T17:13:06.615Z | HASH_OK |
| UAP-EV-20261128171308-7ae83a03 | task_step | step:probe.step2 | 0 | 2026-11-28T17:13:08.883Z | HASH_OK |
| UAP-EV-20261128171311-5825ac8b | task_step | step:probe.step3 | 0 | 2026-11-28T17:13:11.042Z | HASH_OK |
| UAP-EV-20261128171313-0f4e1be0 | task_result | uap task run UAP-TASK-INTERRUPT-20261128171303-33122098 | 0 | 2026-11-28T17:13:13.507Z | HASH_OK |
| UAP-EV-20261128171315-4363fd12 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261128171303-33122098 | 0 | 2026-11-28T17:13:15.725Z | HASH_OK |
| UAP-EV-20261128171317-56c0fdf8 | health_probe | evidence-engine.health() | 0 | 2026-11-28T17:13:17.733Z | HASH_OK |
| UAP-EV-20261128171322-42fa1f37 | task_step | step:probe.step1 | 0 | 2026-11-28T17:13:22.419Z | HASH_OK |
| UAP-EV-20261128171324-f00b9c01 | recovery | uap task resume UAP-TASK-INTERRUPT-20261128171321-5a266311 | 0 | 2026-11-28T17:13:24.778Z | HASH_OK |
| UAP-EV-20261128171327-2d59a51d | task_step | step:probe.step2 | 0 | 2026-11-28T17:13:27.095Z | HASH_OK |
| UAP-EV-20261128171329-98aad7dc | task_step | step:probe.step3 | 0 | 2026-11-28T17:13:29.215Z | HASH_OK |
| UAP-EV-20261128171331-ce35b7b2 | task_result | uap task run UAP-TASK-INTERRUPT-20261128171321-5a266311 | 0 | 2026-11-28T17:13:31.654Z | HASH_OK |
| UAP-EV-20261128171333-e81ac3f6 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261128171321-5a266311 | 0 | 2026-11-28T17:13:33.919Z | HASH_OK |
| UAP-EV-20261128171336-0f3ce15d | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-28T17:13:36.206Z | HASH_OK |
| UAP-EV-20261128171338-062e9f9a | task_result | uap task run UAP-TASK-TEST-20261128171335-9a6ae247 | 0 | 2026-11-28T17:13:38.616Z | HASH_OK |
| UAP-EV-20261128171341-c501a3f8 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-28T17:13:41.165Z | HASH_OK |
| UAP-EV-20261128171343-64473de8 | task_result | uap task run UAP-TASK-TEST-20261128171340-b0ca040f | 1 | 2026-11-28T17:13:43.589Z | HASH_OK |
| UAP-EV-20261128171349-847eaae9 | workflow_step | workflow:validate_environment | 0 | 2026-11-28T17:13:49.591Z | HASH_OK |
| UAP-EV-20261128171351-06ab2b5b | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-28T17:13:51.847Z | HASH_OK |
| UAP-EV-20261128171353-00468ac2 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-28T17:13:53.685Z | HASH_OK |
| UAP-EV-20261128171355-05f5c262 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-28T17:13:55.741Z | HASH_OK |
| UAP-EV-20261128171357-19c0e8a4 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-28T17:13:57.623Z | HASH_OK |
| UAP-EV-20261128171359-aced1408 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-28T17:13:59.666Z | HASH_OK |
| UAP-EV-20261128171401-619b26a3 | task_step | step:inspect_balance_ledger | 0 | 2026-11-28T17:14:01.621Z | HASH_OK |
| UAP-EV-20261128171403-b6521a2e | workflow_step | workflow:test_idempotency | 0 | 2026-11-28T17:14:03.778Z | HASH_OK |
| UAP-EV-20261128171405-1a68968a | task_step | step:test_idempotency | 0 | 2026-11-28T17:14:05.693Z | HASH_OK |
| UAP-EV-20261128171407-8425c041 | workflow_step | workflow:test_concurrency | 0 | 2026-11-28T17:14:07.751Z | HASH_OK |
| UAP-EV-20261128171409-d695c337 | task_step | step:test_concurrency | 0 | 2026-11-28T17:14:09.566Z | HASH_OK |
| UAP-EV-20261128171411-2f43936f | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-28T17:14:11.633Z | HASH_OK |
| UAP-EV-20261128171413-70d27a02 | task_step | step:test_duplicate_notifications | 0 | 2026-11-28T17:14:13.585Z | HASH_OK |
| UAP-EV-20261128171415-f22f7c03 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-28T17:14:15.608Z | HASH_OK |
| UAP-EV-20261128171417-5861939a | task_step | step:test_failure_recovery | 0 | 2026-11-28T17:14:17.459Z | HASH_OK |
| UAP-EV-20261128171419-1fb8cce3 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-28T17:14:19.542Z | HASH_OK |
| UAP-EV-20261128171421-427986b0 | task_step | step:verify_reconciliation | 0 | 2026-11-28T17:14:21.361Z | HASH_OK |
| UAP-EV-20261128171423-aa1d5ef2 | task_result | uap task run UAP-TASK-20261128171351-a7680a74 | 0 | 2026-11-28T17:14:23.675Z | HASH_OK |
| UAP-EV-20261128171546-2a01501a | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-28T17:15:46.460Z | HASH_OK |
| UAP-EV-20261128171548-a97b73b0 | cli_command | uap test --all | 0 | 2026-11-28T17:15:48.396Z | HASH_OK |
| UAP-EV-20261128171616-840a680a | cli_command | uap status | 0 | 2026-11-28T17:16:16.218Z | HASH_OK |
| UAP-EV-20261128171642-9bddbabe | cli_command | uap --help | 0 | 2026-11-28T17:16:42.977Z | HASH_OK |
| UAP-EV-20261128171720-b63e79d0 | task_step | step:probe.step1 | 0 | 2026-11-28T17:17:20.226Z | HASH_OK |
| UAP-EV-20261128171723-52d9f898 | task_step | step:probe.step1 | 0 | 2026-11-28T17:17:23.314Z | HASH_OK |
| UAP-EV-20261128171729-ee1660f8 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T17:17:29.043Z | HASH_OK |
| UAP-EV-20261128171731-f48b92c2 | requirement_behavior_verification | go test ./service/paymentsandbox/ -count=1 -v -run TestDuplicateNotificationIsIdempotent\|TestSignatureVerificationRejectsTampered\|TestOrderQueryFourState\|TestRefundStatusIdempotent\|TestAmountSnapshotMismatchRejected | 0 | 2026-11-28T17:17:31.653Z | HASH_OK |
| UAP-EV-20261128171733-252de336 | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-11-28T17:17:33.513Z | HASH_OK |
| UAP-EV-20261128171735-be7af2ac | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-11-28T17:17:35.356Z | HASH_OK |
| UAP-EV-20261128171741-3d7bb332 | cli_command | uap verify-requirements | 0 | 2026-11-28T17:17:41.493Z | HASH_OK |
| UAP-EV-20261128171808-93e734c6 | uap_real_code_repair_e2e | node .uap/tools/real-repair-e2e.mjs && node .uap/tools/independent-regression-e2e.mjs /var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uap-rrepair-xbEnnB 60000 | 0 | 2026-11-28T17:18:08.746Z | HASH_OK |
| UAP-EV-20261128171818-49aec35f | cli_command | uap verify-capabilities | 0 | 2026-11-28T17:18:18.563Z | HASH_OK |
| UAP-EV-20261128171846-36d19e29 | capability_card | uap verify-database (go test ./model/ -run TestPhase2DB\|TestIsolatedDB\|TestPhase2FK\|TestSchemaMigration\|TestEnsureSQLite\|TestPhase2EvidenceMarkers\|TestPhase2BusinessFunctions -count=1 -json) | 0 | 2026-11-28T17:18:46.538Z | HASH_OK |
| UAP-EV-20261128171848-09cab859 | cli_command | uap verify-database | 0 | 2026-11-28T17:18:48.451Z | HASH_OK |
| UAP-EV-20261128171903-69047d4b | capability_card | uap verify-payment (go test ./service/paymentsandbox/ -run Test -count=1 -json) | 0 | 2026-11-28T17:19:03.818Z | HASH_OK |
| UAP-EV-20261128171905-a46192f0 | cli_command | uap verify-payment | 0 | 2026-11-28T17:19:05.714Z | HASH_OK |
| UAP-EV-20261128171939-e16850bb | capability_card | uap verify-e2e (playwright axe + business) | 1 | 2026-11-28T17:19:39.837Z | HASH_OK |
| UAP-EV-20261128171941-11db8d16 | cli_command | uap verify-e2e | 1 | 2026-11-28T17:19:41.733Z | HASH_OK |
| UAP-EV-20261128174101-1059af07 | capability_card | uap verify-security (business negative tests + gitleaks) | 0 | 2026-11-28T17:41:01.690Z | HASH_OK |
| UAP-EV-20261128174103-fbe61357 | cli_command | uap verify-security | 0 | 2026-11-28T17:41:03.754Z | HASH_OK |
| UAP-EV-20261128175352-a79141bf | cli_command | uap build --full | 1 | 2026-11-28T17:53:52.808Z | HASH_OK |
| UAP-EV-20261128182741-f7b7c12e | cli_command | uap verify-e2e | 1 | 2026-11-28T18:27:41.089Z | HASH_OK |
| UAP-EV-20261128183129-1e4b499b | capability_card | uap verify-e2e (playwright axe + business) | 1 | 2026-11-28T18:31:29.767Z | HASH_OK |
| UAP-EV-20261128183131-e3066d62 | cli_command | uap verify-e2e | 1 | 2026-11-28T18:31:31.651Z | HASH_OK |
| UAP-EV-20261128183750-5fd9a12b | capability_card | uap verify-e2e (playwright axe + business) | 0 | 2026-11-28T18:37:50.758Z | HASH_OK |
| UAP-EV-20261128183752-03df12b4 | cli_command | uap verify-e2e | 2 | 2026-11-28T18:37:52.824Z | HASH_OK |
| UAP-EV-20261128184232-0da922a5 | capability_card | uap verify-visual (npx playwright test --config e2e/visual/playwright.config.ts) | 1 | 2026-11-28T18:42:32.150Z | HASH_OK |
| UAP-EV-20261128184234-f6b5c200 | cli_command | uap verify-visual | 1 | 2026-11-28T18:42:34.109Z | HASH_OK |
| UAP-EV-20261128184650-80e3dbf8 | capability_card | uap verify-visual (npx playwright test --config e2e/visual/playwright.config.ts) | 1 | 2026-11-28T18:46:50.707Z | HASH_OK |
| UAP-EV-20261128184652-bc9856af | cli_command | uap verify-visual | 1 | 2026-11-28T18:46:52.612Z | HASH_OK |
| UAP-EV-20261128184955-f721f0fd | capability_card | uap verify-visual (npx playwright test --config e2e/visual/playwright.config.ts) | 1 | 2026-11-28T18:49:55.160Z | HASH_OK |
| UAP-EV-20261128184958-7fa6558a | cli_command | uap verify-visual | 1 | 2026-11-28T18:49:58.906Z | HASH_OK |
| UAP-EV-20261128185508-0f10b201 | capability_card | uap verify-visual (npx playwright test --config e2e/visual/playwright.config.ts) | 1 | 2026-11-28T18:55:08.128Z | HASH_OK |
| UAP-EV-20261128185510-b603621f | cli_command | uap verify-visual | 1 | 2026-11-28T18:55:10.082Z | HASH_OK |
| UAP-EV-20261128191123-9130c9c6 | capability_card | uap verify-visual (npx playwright test --config e2e/visual/playwright.config.ts) | 1 | 2026-11-28T19:11:23.811Z | HASH_OK |
| UAP-EV-20261128191125-142f7174 | cli_command | uap verify-visual | 1 | 2026-11-28T19:11:25.865Z | HASH_OK |
| UAP-EV-20261128192434-9f2b02b8 | capability_card | uap verify-visual (npx playwright test --config e2e/visual/playwright.config.ts) | 0 | 2026-11-28T19:24:34.110Z | HASH_OK |
| UAP-EV-20261128192436-5213d67a | cli_command | uap verify-visual | 0 | 2026-11-28T19:24:36.331Z | HASH_OK |
| UAP-EV-20261128193919-48ebfc2a | cli_command | uap build --full | 0 | 2026-11-28T19:39:19.178Z | HASH_OK |
| UAP-EV-20261128193956-fdeb6627 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-28T19:39:56.776Z | HASH_OK |
| UAP-EV-20261128193959-fad45e12 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-28T19:39:59.890Z | HASH_OK |
| UAP-EV-20261128194002-7865eed6 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-28T19:40:02.343Z | HASH_OK |
| UAP-EV-20261128194010-bbe77220 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-28T19:40:10.343Z | HASH_OK |
| UAP-EV-20261128194012-508b0af9 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-28T19:40:12.553Z | HASH_OK |
| UAP-EV-20261128194014-42d5759a | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-28T19:40:14.765Z | HASH_OK |
| UAP-EV-20261128194016-5a70a9d1 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-28T19:40:16.947Z | HASH_OK |
| UAP-EV-20261128194019-818a86c5 | validator_result | uap validate architecture.consistency | 0 | 2026-11-28T19:40:19.185Z | HASH_OK |
| UAP-EV-20261128194021-ce1d697d | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-28T19:40:21.386Z | HASH_OK |
| UAP-EV-20261128194023-1b8d704d | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-28T19:40:23.623Z | HASH_OK |
| UAP-EV-20261128194025-bbaa253b | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-28T19:40:25.779Z | HASH_OK |
| UAP-EV-20261128194028-67b4fb0d | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-28T19:40:28.153Z | HASH_OK |
| UAP-EV-20261128194030-4f15c338 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-28T19:40:30.341Z | HASH_OK |
| UAP-EV-20261128194032-78dbd0c0 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-28T19:40:32.602Z | HASH_OK |
| UAP-EV-20261128194035-42ac8225 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-28T19:40:35.605Z | HASH_OK |
| UAP-EV-20261128194037-ca34824d | validator_result | uap validate development.review_integrity | 0 | 2026-11-28T19:40:37.906Z | HASH_OK |
| UAP-EV-20261128194045-649454f9 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-28T19:40:45.235Z | HASH_OK |
| UAP-EV-20261128194047-fa0d4615 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-28T19:40:47.561Z | HASH_OK |
| UAP-EV-20261128194049-f7b0b68f | validator_result | uap validate quality.test_integrity | 0 | 2026-11-28T19:40:49.816Z | HASH_OK |
| UAP-EV-20261128194052-cc36eb9f | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-28T19:40:52.128Z | HASH_OK |
| UAP-EV-20261128194054-3dddf267 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-28T19:40:54.461Z | HASH_OK |
| UAP-EV-20261128194056-faea027f | validator_result | uap validate security.application_integrity | 0 | 2026-11-28T19:40:56.913Z | HASH_OK |
| UAP-EV-20261128194059-b7fd91e3 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-28T19:40:59.139Z | HASH_OK |
| UAP-EV-20261128194102-ddee569c | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-28T19:41:02.023Z | HASH_OK |
| UAP-EV-20261128194104-af8976a2 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-28T19:41:04.651Z | HASH_OK |
| UAP-EV-20261128194227-d7162bc8 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-28T19:42:27.349Z | HASH_OK |
| UAP-EV-20261128194229-9cb51a59 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-28T19:42:29.812Z | HASH_OK |
| UAP-EV-20261128194232-89d68fd1 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-28T19:42:32.107Z | HASH_OK |
| UAP-EV-20261128194242-0c9515d0 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-28T19:42:42.695Z | HASH_OK |
| UAP-EV-20261128194245-66f9cb50 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-28T19:42:45.613Z | HASH_OK |
| UAP-EV-20261128194248-3cce0ab0 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-28T19:42:48.764Z | HASH_OK |
| UAP-EV-20261128194251-7a17c57f | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-28T19:42:51.108Z | HASH_OK |
| UAP-EV-20261128194255-abc7f129 | cli_command | uap validate --all | 0 | 2026-11-28T19:42:55.833Z | HASH_OK |
| UAP-EV-20261128194315-6e63f4fd | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-28T19:43:15.136Z | HASH_OK |
| UAP-EV-20261128194317-77d858eb | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-28T19:43:17.681Z | HASH_OK |
| UAP-EV-20261128194319-59668a16 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-28T19:43:19.903Z | HASH_OK |
| UAP-EV-20261128194322-eaec1a4e | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-28T19:43:22.065Z | HASH_OK |
| UAP-EV-20261128194324-1862d0df | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-28T19:43:24.205Z | HASH_OK |
| UAP-EV-20261128194326-fb3e5480 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-28T19:43:26.359Z | HASH_OK |
| UAP-EV-20261128194328-22cf5306 | real_code_repair_result | — | 0 | 2026-11-28T19:43:28.553Z | HASH_OK |
| UAP-EV-20261128194436-74588038 | task_step | step:probe.step1 | 0 | 2026-11-28T19:44:36.533Z | HASH_OK |
| UAP-EV-20261128194439-453efd96 | task_step | step:probe.step1 | 0 | 2026-11-28T19:44:39.804Z | HASH_OK |
| UAP-EV-20261128194445-2db01f35 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T19:44:45.177Z | HASH_OK |
| UAP-EV-20261128194453-fb697bc4 | task_step | step:probe.step1 | 0 | 2026-11-28T19:44:53.078Z | HASH_OK |
| UAP-EV-20261128194456-274888fa | task_step | step:probe.step1 | 0 | 2026-11-28T19:44:56.670Z | HASH_OK |
| UAP-EV-20261128194502-0c89605b | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T19:45:02.101Z | HASH_OK |
| UAP-EV-20261128194509-92039140 | task_step | step:probe.step1 | 0 | 2026-11-28T19:45:09.697Z | HASH_OK |
| UAP-EV-20261128194512-4d128115 | task_step | step:probe.step1 | 0 | 2026-11-28T19:45:12.611Z | HASH_OK |
| UAP-EV-20261128194518-3325ceb1 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T19:45:18.015Z | HASH_OK |
| UAP-EV-20261128194526-312b2467 | task_step | step:probe.step1 | 0 | 2026-11-28T19:45:26.202Z | HASH_OK |
| UAP-EV-20261128194529-543aa8ba | task_step | step:probe.step1 | 0 | 2026-11-28T19:45:29.479Z | HASH_OK |
| UAP-EV-20261128194535-8c064fd0 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T19:45:35.476Z | HASH_OK |
| UAP-EV-20261128194543-105e83a1 | task_step | step:probe.step1 | 0 | 2026-11-28T19:45:43.951Z | HASH_OK |
| UAP-EV-20261128194547-3813f4e8 | task_step | step:probe.step1 | 0 | 2026-11-28T19:45:47.271Z | HASH_OK |
| UAP-EV-20261128194553-0c16a67f | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T19:45:53.238Z | HASH_OK |
| UAP-EV-20261128194557-a98780c6 | task_step | step:__health_step__ | 0 | 2026-11-28T19:45:57.154Z | HASH_OK |
| UAP-EV-20261128194600-fdfe57a1 | task_result | uap task run UAP-TASK-HEALTH-20261128194556-ba47d3f2 | 0 | 2026-11-28T19:46:00.184Z | HASH_OK |
| UAP-EV-20261128194604-28b70542 | task_step | step:probe.step1 | 0 | 2026-11-28T19:46:04.052Z | HASH_OK |
| UAP-EV-20261128194606-d07961fd | recovery | uap task resume UAP-TASK-INTERRUPT-20261128194603-1a405f94 | 0 | 2026-11-28T19:46:06.955Z | HASH_OK |
| UAP-EV-20261128194609-a4f1ce89 | task_step | step:probe.step2 | 0 | 2026-11-28T19:46:09.750Z | HASH_OK |
| UAP-EV-20261128194612-34c0b3ff | task_step | step:probe.step3 | 0 | 2026-11-28T19:46:12.366Z | HASH_OK |
| UAP-EV-20261128194615-ef9ab7c4 | task_result | uap task run UAP-TASK-INTERRUPT-20261128194603-1a405f94 | 0 | 2026-11-28T19:46:15.322Z | HASH_OK |
| UAP-EV-20261128194618-dfb13c9d | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261128194603-1a405f94 | 0 | 2026-11-28T19:46:18.023Z | HASH_OK |
| UAP-EV-20261128194620-3689ec47 | health_probe | evidence-engine.health() | 0 | 2026-11-28T19:46:20.395Z | HASH_OK |
| UAP-EV-20261128194626-205af524 | task_step | step:probe.step1 | 0 | 2026-11-28T19:46:26.040Z | HASH_OK |
| UAP-EV-20261128194628-f6436a43 | recovery | uap task resume UAP-TASK-INTERRUPT-20261128194625-cbd531d5 | 0 | 2026-11-28T19:46:28.793Z | HASH_OK |
| UAP-EV-20261128194631-8682abf8 | task_step | step:probe.step2 | 0 | 2026-11-28T19:46:31.472Z | HASH_OK |
| UAP-EV-20261128194634-e04dae78 | task_step | step:probe.step3 | 0 | 2026-11-28T19:46:34.010Z | HASH_OK |
| UAP-EV-20261128194636-407a8399 | task_result | uap task run UAP-TASK-INTERRUPT-20261128194625-cbd531d5 | 0 | 2026-11-28T19:46:36.866Z | HASH_OK |
| UAP-EV-20261128194639-f51e99e3 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261128194625-cbd531d5 | 0 | 2026-11-28T19:46:39.557Z | HASH_OK |
| UAP-EV-20261128194642-8766f064 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-28T19:46:42.333Z | HASH_OK |
| UAP-EV-20261128194645-4be3d436 | task_result | uap task run UAP-TASK-TEST-20261128194641-e55da912 | 0 | 2026-11-28T19:46:45.196Z | HASH_OK |
| UAP-EV-20261128194648-575a805d | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-28T19:46:48.248Z | HASH_OK |
| UAP-EV-20261128194651-2897d4e2 | task_result | uap task run UAP-TASK-TEST-20261128194647-0700b882 | 1 | 2026-11-28T19:46:51.095Z | HASH_OK |
| UAP-EV-20261128194658-1f5c0b5e | workflow_step | workflow:validate_environment | 0 | 2026-11-28T19:46:58.443Z | HASH_OK |
| UAP-EV-20261128194701-fc2568ac | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-28T19:47:01.213Z | HASH_OK |
| UAP-EV-20261128194704-16347b10 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-28T19:47:04.113Z | HASH_OK |
| UAP-EV-20261128194706-e86507ef | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-28T19:47:06.771Z | HASH_OK |
| UAP-EV-20261128194709-1465e13f | task_step | step:inspect_refund_state_machine | 0 | 2026-11-28T19:47:09.210Z | HASH_OK |
| UAP-EV-20261128194711-f60211de | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-28T19:47:11.880Z | HASH_OK |
| UAP-EV-20261128194714-f05ca421 | task_step | step:inspect_balance_ledger | 0 | 2026-11-28T19:47:14.324Z | HASH_OK |
| UAP-EV-20261128194716-314e3594 | workflow_step | workflow:test_idempotency | 0 | 2026-11-28T19:47:16.955Z | HASH_OK |
| UAP-EV-20261128194719-b4738a39 | task_step | step:test_idempotency | 0 | 2026-11-28T19:47:19.377Z | HASH_OK |
| UAP-EV-20261128194722-fd70405c | workflow_step | workflow:test_concurrency | 0 | 2026-11-28T19:47:22.025Z | HASH_OK |
| UAP-EV-20261128194724-eabd99c6 | task_step | step:test_concurrency | 0 | 2026-11-28T19:47:24.826Z | HASH_OK |
| UAP-EV-20261128194728-cad57be5 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-28T19:47:28.065Z | HASH_OK |
| UAP-EV-20261128194730-b9a798ac | task_step | step:test_duplicate_notifications | 0 | 2026-11-28T19:47:30.881Z | HASH_OK |
| UAP-EV-20261128194733-1bee31f7 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-28T19:47:33.794Z | HASH_OK |
| UAP-EV-20261128194736-87f28f1d | task_step | step:test_failure_recovery | 0 | 2026-11-28T19:47:36.471Z | HASH_OK |
| UAP-EV-20261128194739-79462101 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-28T19:47:39.316Z | HASH_OK |
| UAP-EV-20261128194741-0eb6de92 | task_step | step:verify_reconciliation | 0 | 2026-11-28T19:47:41.861Z | HASH_OK |
| UAP-EV-20261128194744-4c5eb33f | task_result | uap task run UAP-TASK-20261128194700-d458b209 | 0 | 2026-11-28T19:47:44.943Z | HASH_OK |
| UAP-EV-20261128194931-f5d99ef3 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-28T19:49:31.278Z | HASH_OK |
| UAP-EV-20261128194933-3d0ef981 | cli_command | uap test --all | 0 | 2026-11-28T19:49:33.744Z | HASH_OK |
| UAP-EV-20261128194951-36888240 | cli_command | uap --help | 0 | 2026-11-28T19:49:51.657Z | HASH_OK |
| UAP-EV-20261128195037-d3aabace | task_step | step:probe.step1 | 0 | 2026-11-28T19:50:37.598Z | HASH_OK |
| UAP-EV-20261128195040-ebc6bb2e | task_step | step:probe.step1 | 0 | 2026-11-28T19:50:40.898Z | HASH_OK |
| UAP-EV-20261128195046-bf3ccc30 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-28T19:50:46.410Z | HASH_OK |
| UAP-EV-20261128195049-cdce2b86 | requirement_behavior_verification | go test ./service/paymentsandbox/ -count=1 -v -run TestDuplicateNotificationIsIdempotent\|TestSignatureVerificationRejectsTampered\|TestOrderQueryFourState\|TestRefundStatusIdempotent\|TestAmountSnapshotMismatchRejected | 0 | 2026-11-28T19:50:49.560Z | HASH_OK |
| UAP-EV-20261128195052-4803963d | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-11-28T19:50:52.503Z | HASH_OK |
| UAP-EV-20261128195054-f8977ba9 | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-11-28T19:50:54.712Z | HASH_OK |
| UAP-EV-20261128195101-b60fa19e | cli_command | uap verify-requirements | 0 | 2026-11-28T19:51:01.733Z | HASH_OK |
| UAP-EV-20261128195132-91befb94 | cli_command | uap report --final | 0 | 2026-11-28T19:51:32.860Z | HASH_OK |
| UAP-EV-20261128195253-e3a466f3 | cli_command | uap status --json | 0 | 2026-11-28T19:52:53.260Z | HASH_OK |
| UAP-EV-20261128195255-c3379738 | cli_command | uap accept --check | 1 | 2026-11-28T19:52:55.607Z | HASH_OK |
| UAP-EV-20261130045506-b7fe5a9f | cli_command | uap status | 0 | 2026-11-30T04:55:06.310Z | HASH_OK |
| UAP-EV-20261130050251-7cb3f67b | cli_command | uap status | 0 | 2026-11-30T05:02:51.057Z | HASH_OK |
| UAP-EV-20261130050305-1fc39a02 | task_step | step:__health_step__ | 0 | 2026-11-30T05:03:05.005Z | HASH_OK |
| UAP-EV-20261130050333-bcd55240 | task_result | uap task run UAP-TASK-HEALTH-20261130050303-d1a6776d | 0 | 2026-11-30T05:03:33.973Z | HASH_OK |
| UAP-EV-20261130050528-bc692ba6 | health_probe | evidence-engine.health() | 0 | 2026-11-30T05:05:28.716Z | HASH_OK |
| UAP-EV-20261130050820-1b8d8030 | runtime_start | uap doctor | 1 | 2026-11-30T05:08:20.782Z | HASH_OK |
| UAP-EV-20261130050934-a182d063 | cli_command | uap doctor | 1 | 2026-11-30T05:09:34.622Z | HASH_OK |
| UAP-EV-20261130051301-eb06676b | task_step | step:probe.step1 | 0 | 2026-11-30T05:13:01.653Z | HASH_OK |
| UAP-EV-20261130051500-a3230a57 | cli_command | uap --help | 0 | 2026-11-30T05:15:00.073Z | HASH_OK |
| UAP-EV-20261130052432-c5b9d453 | task_step | step:__health_step__ | 0 | 2026-11-30T05:24:32.290Z | HASH_OK |
| UAP-EV-20261130052451-06c70f67 | task_result | uap task run UAP-TASK-HEALTH-20261130052429-330b3d12 | 0 | 2026-11-30T05:24:51.028Z | HASH_OK |
| UAP-EV-20261130052513-3d3e0353 | task_step | step:probe.step1 | 0 | 2026-11-30T05:25:13.521Z | HASH_OK |
| UAP-EV-20261130052526-0977d210 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130052511-bd93f0d0 | 0 | 2026-11-30T05:25:26.116Z | HASH_OK |
| UAP-EV-20261130052551-5b82844b | task_step | step:probe.step2 | 0 | 2026-11-30T05:25:51.899Z | HASH_OK |
| UAP-EV-20261130052608-ea4a2920 | task_step | step:probe.step3 | 0 | 2026-11-30T05:26:08.831Z | HASH_OK |
| UAP-EV-20261130052622-e5d98d58 | task_result | uap task run UAP-TASK-INTERRUPT-20261130052511-bd93f0d0 | 0 | 2026-11-30T05:26:22.071Z | HASH_OK |
| UAP-EV-20261130052634-15bc0557 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130052511-bd93f0d0 | 0 | 2026-11-30T05:26:34.141Z | HASH_OK |
| UAP-EV-20261130052646-26e3f2ff | health_probe | evidence-engine.health() | 0 | 2026-11-30T05:26:46.339Z | HASH_OK |
| UAP-EV-20261130052702-54c438d8 | runtime_start | uap doctor | 0 | 2026-11-30T05:27:02.845Z | HASH_OK |
| UAP-EV-20261130052712-4c892c48 | task_step | step:probe.step1 | 0 | 2026-11-30T05:27:12.985Z | HASH_OK |
| UAP-EV-20261130052722-a1bbbcd7 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130052711-72cd8c07 | 0 | 2026-11-30T05:27:22.579Z | HASH_OK |
| UAP-EV-20261130052731-c880bd31 | task_step | step:probe.step2 | 0 | 2026-11-30T05:27:31.402Z | HASH_OK |
| UAP-EV-20261130052740-2d49e500 | task_step | step:probe.step3 | 0 | 2026-11-30T05:27:40.213Z | HASH_OK |
| UAP-EV-20261130052749-a3d1c0b2 | task_result | uap task run UAP-TASK-INTERRUPT-20261130052711-72cd8c07 | 0 | 2026-11-30T05:27:49.767Z | HASH_OK |
| UAP-EV-20261130052759-1e47ea86 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130052711-72cd8c07 | 0 | 2026-11-30T05:27:59.102Z | HASH_OK |
| UAP-EV-20261130052818-c0fbde00 | cli_command | uap doctor | 0 | 2026-11-30T05:28:18.402Z | HASH_OK |
| UAP-EV-20261130053115-ac9bbdd9 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T05:31:15.753Z | HASH_OK |
| UAP-EV-20261130053128-7034eec1 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T05:31:28.408Z | HASH_OK |
| UAP-EV-20261130053138-f093624b | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T05:31:38.794Z | HASH_OK |
| UAP-EV-20261130053205-2e02dc40 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T05:32:05.893Z | HASH_OK |
| UAP-EV-20261130053216-44639ae8 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T05:32:16.309Z | HASH_OK |
| UAP-EV-20261130053225-61d9b9ce | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T05:32:25.239Z | HASH_OK |
| UAP-EV-20261130053234-28bceb92 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T05:32:34.871Z | HASH_OK |
| UAP-EV-20261130053244-2b736398 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T05:32:44.664Z | HASH_OK |
| UAP-EV-20261130053255-aa59be27 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T05:32:55.502Z | HASH_OK |
| UAP-EV-20261130053305-fc7f0aa5 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T05:33:05.597Z | HASH_OK |
| UAP-EV-20261130053316-a27bdeac | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T05:33:16.230Z | HASH_OK |
| UAP-EV-20261130053327-b06bd8c3 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T05:33:27.280Z | HASH_OK |
| UAP-EV-20261130053336-21393aeb | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T05:33:36.984Z | HASH_OK |
| UAP-EV-20261130053346-d05c966b | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T05:33:46.086Z | HASH_OK |
| UAP-EV-20261130053357-91affa45 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T05:33:57.460Z | HASH_OK |
| UAP-EV-20261130053406-7cc3b17f | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T05:34:06.628Z | HASH_OK |
| UAP-EV-20261130053436-0af21925 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T05:34:36.739Z | HASH_OK |
| UAP-EV-20261130053447-ccc15b06 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T05:34:47.368Z | HASH_OK |
| UAP-EV-20261130053456-f26f1e2b | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T05:34:56.696Z | HASH_OK |
| UAP-EV-20261130053505-05871013 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T05:35:05.585Z | HASH_OK |
| UAP-EV-20261130053513-091ddd8f | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T05:35:13.677Z | HASH_OK |
| UAP-EV-20261130053521-b965f467 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T05:35:21.396Z | HASH_OK |
| UAP-EV-20261130053529-ca3b43ac | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T05:35:29.053Z | HASH_OK |
| UAP-EV-20261130053537-65c6ea79 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T05:35:37.181Z | HASH_OK |
| UAP-EV-20261130053542-c0b168b5 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T05:35:42.219Z | HASH_OK |
| UAP-EV-20261130053715-473cca94 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T05:37:15.280Z | HASH_OK |
| UAP-EV-20261130053720-1a737789 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T05:37:20.121Z | HASH_OK |
| UAP-EV-20261130053724-5822a0b4 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T05:37:24.278Z | HASH_OK |
| UAP-EV-20261130053739-e6a68cd3 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T05:37:39.878Z | HASH_OK |
| UAP-EV-20261130053745-74dfc2e0 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T05:37:45.173Z | HASH_OK |
| UAP-EV-20261130053755-490b2677 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T05:37:55.928Z | HASH_OK |
| UAP-EV-20261130053805-ec7c8bac | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T05:38:05.921Z | HASH_OK |
| UAP-EV-20261130053815-c704eaad | cli_command | uap validate --all | 0 | 2026-11-30T05:38:15.813Z | HASH_OK |
| UAP-EV-20261130053934-97a17793 | cli_command | uap task list | 0 | 2026-11-30T05:39:34.006Z | HASH_OK |
| UAP-EV-20261130054033-ceef0355 | cli_command | uap status | 0 | 2026-11-30T05:40:33.307Z | HASH_OK |
| UAP-EV-20261130060651-e32c2290 | cli_command | uap --help | 0 | 2026-11-30T06:06:51.596Z | HASH_OK |
| UAP-EV-20261130060945-9eaf31f8 | cli_command | uap execution show | 0 | 2026-11-30T06:09:45.299Z | HASH_OK |
| UAP-EV-20261130061612-9e6e15c0 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T06:16:12.681Z | HASH_OK |
| UAP-EV-20261130061644-fe00a6ec | cli_command | uap validate cross_platform.web_integrity | 2 | 2026-11-30T06:16:44.492Z | HASH_OK |
| UAP-EV-20261130061805-a7960431 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T06:18:05.272Z | HASH_OK |
| UAP-EV-20261130061813-874db1ce | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T06:18:13.492Z | HASH_OK |
| UAP-EV-20261130061820-25e1a139 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T06:18:20.366Z | HASH_OK |
| UAP-EV-20261130061847-1af8113e | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T06:18:47.359Z | HASH_OK |
| UAP-EV-20261130061858-999025ec | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T06:18:58.570Z | HASH_OK |
| UAP-EV-20261130061909-93355b3b | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T06:19:09.641Z | HASH_OK |
| UAP-EV-20261130061911-412d2643 | cli_command | uap execution start full UAP and Uter compliance audit after governance remediation | 0 | 2026-11-30T06:19:11.605Z | HASH_OK |
| UAP-EV-20261130061918-82dd410b | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T06:19:18.996Z | HASH_OK |
| UAP-EV-20261130061929-fece2b1d | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T06:19:29.148Z | HASH_OK |
| UAP-EV-20261130061937-94b4ab15 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T06:19:37.776Z | HASH_OK |
| UAP-EV-20261130061945-504ebbb6 | validator_result | uap validate architecture.adr_integrity | 1 | 2026-11-30T06:19:45.758Z | HASH_OK |
| UAP-EV-20261130061956-996adbd0 | cli_command | uap execution show | 0 | 2026-11-30T06:19:56.560Z | HASH_OK |
| UAP-EV-20261130061956-f582e069 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T06:19:56.232Z | HASH_OK |
| UAP-EV-20261130062004-2715c922 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T06:20:04.691Z | HASH_OK |
| UAP-EV-20261130062014-bc0cbfca | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T06:20:14.298Z | HASH_OK |
| UAP-EV-20261130062020-886f31dd | task_step | step:__health_step__ | 0 | 2026-11-30T06:20:20.838Z | HASH_OK |
| UAP-EV-20261130062026-9305e0fd | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T06:20:26.355Z | HASH_OK |
| UAP-EV-20261130062032-23a106f2 | task_result | uap task run UAP-TASK-HEALTH-20261130062019-9139c2e2 | 0 | 2026-11-30T06:20:32.666Z | HASH_OK |
| UAP-EV-20261130062037-1232f9ff | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T06:20:37.603Z | HASH_OK |
| UAP-EV-20261130062043-6d7a83a1 | task_step | step:probe.step1 | 0 | 2026-11-30T06:20:43.480Z | HASH_OK |
| UAP-EV-20261130062045-c8f4bb26 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T06:20:45.881Z | HASH_OK |
| UAP-EV-20261130062053-9c2ae5d6 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130062042-c177d9e9 | 0 | 2026-11-30T06:20:53.169Z | HASH_OK |
| UAP-EV-20261130062101-5a5b6959 | task_step | step:probe.step2 | 0 | 2026-11-30T06:21:01.020Z | HASH_OK |
| UAP-EV-20261130062104-1c3b57ca | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T06:21:04.321Z | HASH_OK |
| UAP-EV-20261130062108-d0e11e44 | task_step | step:probe.step3 | 0 | 2026-11-30T06:21:08.141Z | HASH_OK |
| UAP-EV-20261130062111-9769b287 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T06:21:11.248Z | HASH_OK |
| UAP-EV-20261130062116-13fff39d | task_result | uap task run UAP-TASK-INTERRUPT-20261130062042-c177d9e9 | 0 | 2026-11-30T06:21:16.386Z | HASH_OK |
| UAP-EV-20261130062118-5e43c805 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T06:21:18.983Z | HASH_OK |
| UAP-EV-20261130062124-f37936b3 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130062042-c177d9e9 | 0 | 2026-11-30T06:21:24.878Z | HASH_OK |
| UAP-EV-20261130062128-50585c4d | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T06:21:28.087Z | HASH_OK |
| UAP-EV-20261130062132-408e5ed0 | health_probe | evidence-engine.health() | 0 | 2026-11-30T06:21:32.740Z | HASH_OK |
| UAP-EV-20261130062135-cde2b8eb | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T06:21:35.269Z | HASH_OK |
| UAP-EV-20261130062143-06bbd81e | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T06:21:43.133Z | HASH_OK |
| UAP-EV-20261130062146-734e88fb | runtime_start | uap doctor | 0 | 2026-11-30T06:21:46.776Z | HASH_OK |
| UAP-EV-20261130062150-e717b38c | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T06:21:50.802Z | HASH_OK |
| UAP-EV-20261130062157-86c4513e | task_step | step:probe.step1 | 0 | 2026-11-30T06:21:57.809Z | HASH_OK |
| UAP-EV-20261130062202-fce12b93 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T06:22:02.463Z | HASH_OK |
| UAP-EV-20261130062207-dfdb2243 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130062155-fd2c0ea2 | 0 | 2026-11-30T06:22:07.717Z | HASH_OK |
| UAP-EV-20261130062213-e182ce82 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T06:22:13.222Z | HASH_OK |
| UAP-EV-20261130062218-6f1c7d2b | task_step | step:probe.step2 | 0 | 2026-11-30T06:22:18.763Z | HASH_OK |
| UAP-EV-20261130062227-8ff0b8b5 | task_step | step:probe.step3 | 0 | 2026-11-30T06:22:27.927Z | HASH_OK |
| UAP-EV-20261130062240-2f745953 | task_result | uap task run UAP-TASK-INTERRUPT-20261130062155-fd2c0ea2 | 0 | 2026-11-30T06:22:40.046Z | HASH_OK |
| UAP-EV-20261130062250-f45815b4 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130062155-fd2c0ea2 | 0 | 2026-11-30T06:22:50.668Z | HASH_OK |
| UAP-EV-20261130062305-636d0151 | cli_command | uap doctor | 0 | 2026-11-30T06:23:05.580Z | HASH_OK |
| UAP-EV-20261130062329-4d5bf24e | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T06:23:29.875Z | HASH_OK |
| UAP-EV-20261130062343-e60924af | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T06:23:43.320Z | HASH_OK |
| UAP-EV-20261130062353-82167214 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T06:23:53.381Z | HASH_OK |
| UAP-EV-20261130062400-da2d150a | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T06:24:00.772Z | HASH_OK |
| UAP-EV-20261130062410-3ddb4ed2 | validator_result | uap validate cross_platform.consistency_integrity | 1 | 2026-11-30T06:24:10.754Z | HASH_OK |
| UAP-EV-20261130062418-a6b9c4b0 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T06:24:18.607Z | HASH_OK |
| UAP-EV-20261130062421-d12ef377 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T06:24:21.044Z | HASH_OK |
| UAP-EV-20261130062428-c47fe608 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T06:24:28.711Z | HASH_OK |
| UAP-EV-20261130062436-42d69367 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T06:24:36.096Z | HASH_OK |
| UAP-EV-20261130062443-9b82ee4b | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T06:24:43.465Z | HASH_OK |
| UAP-EV-20261130062447-1b5e74f9 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T06:24:47.844Z | HASH_OK |
| UAP-EV-20261130062450-1a9d0ffe | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T06:24:50.670Z | HASH_OK |
| UAP-EV-20261130062458-31aa8cdf | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T06:24:58.039Z | HASH_OK |
| UAP-EV-20261130062458-a7eee5d7 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T06:24:58.538Z | HASH_OK |
| UAP-EV-20261130062507-0be350ba | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T06:25:07.897Z | HASH_OK |
| UAP-EV-20261130062507-f2bcbe1a | validator_result | uap validate architecture.adr_integrity | 1 | 2026-11-30T06:25:07.825Z | HASH_OK |
| UAP-EV-20261130062514-1a34ac47 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T06:25:14.809Z | HASH_OK |
| UAP-EV-20261130062515-668fbff6 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T06:25:15.271Z | HASH_OK |
| UAP-EV-20261130062522-ba979455 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T06:25:22.185Z | HASH_OK |
| UAP-EV-20261130062530-f31b2b21 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T06:25:30.925Z | HASH_OK |
| UAP-EV-20261130062533-72b54700 | cli_command | uap validate --all | 1 | 2026-11-30T06:25:33.394Z | HASH_OK |
| UAP-EV-20261130062543-084429c8 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T06:25:43.539Z | HASH_OK |
| UAP-EV-20261130062556-7dee0570 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T06:25:56.997Z | HASH_OK |
| UAP-EV-20261130062609-98565c7e | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T06:26:09.202Z | HASH_OK |
| UAP-EV-20261130062634-de1adf6b | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T06:26:34.474Z | HASH_OK |
| UAP-EV-20261130062641-57247f82 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T06:26:41.786Z | HASH_OK |
| UAP-EV-20261130062650-4b252190 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T06:26:50.097Z | HASH_OK |
| UAP-EV-20261130062659-c832b642 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T06:26:59.204Z | HASH_OK |
| UAP-EV-20261130062711-a7f6ae7e | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T06:27:11.333Z | HASH_OK |
| UAP-EV-20261130062720-b0011b33 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T06:27:20.468Z | HASH_OK |
| UAP-EV-20261130062728-15f85aa8 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T06:27:28.683Z | HASH_OK |
| UAP-EV-20261130062737-a0b01b12 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T06:27:37.385Z | HASH_OK |
| UAP-EV-20261130062744-0eaeb209 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T06:27:44.545Z | HASH_OK |
| UAP-EV-20261130062925-9074689e | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T06:29:25.745Z | HASH_OK |
| UAP-EV-20261130062933-96725930 | validator_result | uap validate cross_platform.consistency_integrity | 1 | 2026-11-30T06:29:33.407Z | HASH_OK |
| UAP-EV-20261130062941-bc3fdff5 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T06:29:41.553Z | HASH_OK |
| UAP-EV-20261130063007-1190e707 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T06:30:07.740Z | HASH_OK |
| UAP-EV-20261130063016-29f3efd3 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T06:30:16.059Z | HASH_OK |
| UAP-EV-20261130063021-3058de47 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T06:30:21.569Z | HASH_OK |
| UAP-EV-20261130063027-b620b6ce | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T06:30:27.730Z | HASH_OK |
| UAP-EV-20261130063044-cdf6be6d | cli_command | uap audit | 0 | 2026-11-30T06:30:44.762Z | HASH_OK |
| UAP-EV-20261130063050-8a542cff | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T06:30:50.526Z | HASH_OK |
| UAP-EV-20261130063056-f83ffc23 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T06:30:56.400Z | HASH_OK |
| UAP-EV-20261130063101-10301edf | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T06:31:01.719Z | HASH_OK |
| UAP-EV-20261130063120-f97e8b20 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T06:31:20.309Z | HASH_OK |
| UAP-EV-20261130063126-40d5b479 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T06:31:26.270Z | HASH_OK |
| UAP-EV-20261130063131-bca55958 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T06:31:31.674Z | HASH_OK |
| UAP-EV-20261130063137-8a1d9a26 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T06:31:37.413Z | HASH_OK |
| UAP-EV-20261130063146-567252dd | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T06:31:46.995Z | HASH_OK |
| UAP-EV-20261130063152-cfaab513 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T06:31:52.565Z | HASH_OK |
| UAP-EV-20261130063158-0e754d40 | validator_result | uap validate architecture.adr_integrity | 1 | 2026-11-30T06:31:58.204Z | HASH_OK |
| UAP-EV-20261130063203-6500fe7b | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T06:32:03.841Z | HASH_OK |
| UAP-EV-20261130063209-d5fd6638 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T06:32:09.170Z | HASH_OK |
| UAP-EV-20261130063214-e915c225 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T06:32:14.578Z | HASH_OK |
| UAP-EV-20261130063220-e89431a1 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T06:32:20.142Z | HASH_OK |
| UAP-EV-20261130063226-24922f98 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T06:32:26.983Z | HASH_OK |
| UAP-EV-20261130063232-1e3df937 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T06:32:32.377Z | HASH_OK |
| UAP-EV-20261130063247-26a3d491 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T06:32:47.547Z | HASH_OK |
| UAP-EV-20261130063257-25525d04 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T06:32:57.142Z | HASH_OK |
| UAP-EV-20261130063304-d111f2d9 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T06:33:04.671Z | HASH_OK |
| UAP-EV-20261130063313-eac31aa7 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T06:33:13.106Z | HASH_OK |
| UAP-EV-20261130063321-e1f31f9b | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T06:33:21.043Z | HASH_OK |
| UAP-EV-20261130063327-7b95fb42 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T06:33:27.843Z | HASH_OK |
| UAP-EV-20261130063334-5ceaa31f | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T06:33:34.619Z | HASH_OK |
| UAP-EV-20261130063345-ca22a600 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T06:33:45.643Z | HASH_OK |
| UAP-EV-20261130063352-725fc744 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T06:33:52.980Z | HASH_OK |
| UAP-EV-20261130063529-f9b56adc | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T06:35:29.627Z | HASH_OK |
| UAP-EV-20261130063540-263d3e5e | validator_result | uap validate cross_platform.consistency_integrity | 1 | 2026-11-30T06:35:40.417Z | HASH_OK |
| UAP-EV-20261130063547-89df96f4 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T06:35:47.487Z | HASH_OK |
| UAP-EV-20261130063617-683ee63f | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T06:36:17.672Z | HASH_OK |
| UAP-EV-20261130063626-1592cc5a | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T06:36:26.879Z | HASH_OK |
| UAP-EV-20261130063633-88061849 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T06:36:33.328Z | HASH_OK |
| UAP-EV-20261130063639-490778cb | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T06:36:39.646Z | HASH_OK |
| UAP-EV-20261130063649-bd7e9e8e | cli_command | uap validate --all | 1 | 2026-11-30T06:36:49.064Z | HASH_OK |
| UAP-EV-20261130063753-adb38504 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T06:37:53.507Z | HASH_OK |
| UAP-EV-20261130063801-8a04a9e2 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T06:38:01.910Z | HASH_OK |
| UAP-EV-20261130063809-662db161 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T06:38:09.130Z | HASH_OK |
| UAP-EV-20261130063815-9ae0fe46 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T06:38:15.202Z | HASH_OK |
| UAP-EV-20261130063821-4f1d2afd | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T06:38:21.665Z | HASH_OK |
| UAP-EV-20261130063832-1fdb8c8c | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T06:38:32.530Z | HASH_OK |
| UAP-EV-20261130063840-e6c7dae9 | real_code_repair_result | — | 0 | 2026-11-30T06:38:40.257Z | HASH_OK |
| UAP-EV-20261130064116-bc00b1ca | task_step | step:probe.step1 | 0 | 2026-11-30T06:41:16.234Z | HASH_OK |
| UAP-EV-20261130064129-e2639f29 | task_step | step:probe.step1 | 0 | 2026-11-30T06:41:29.255Z | HASH_OK |
| UAP-EV-20261130064151-5b770775 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T06:41:51.231Z | HASH_OK |
| UAP-EV-20261130064219-1d2806a1 | task_step | step:probe.step1 | 0 | 2026-11-30T06:42:19.346Z | HASH_OK |
| UAP-EV-20261130064232-890f5ee4 | task_step | step:probe.step1 | 0 | 2026-11-30T06:42:32.115Z | HASH_OK |
| UAP-EV-20261130064251-e46012a2 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T06:42:51.365Z | HASH_OK |
| UAP-EV-20261130064312-da01031b | task_step | step:probe.step1 | 0 | 2026-11-30T06:43:12.898Z | HASH_OK |
| UAP-EV-20261130064325-91b413c0 | task_step | step:probe.step1 | 0 | 2026-11-30T06:43:25.082Z | HASH_OK |
| UAP-EV-20261130064341-37ac6a01 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T06:43:41.415Z | HASH_OK |
| UAP-EV-20261130064407-33e3ca92 | task_step | step:probe.step1 | 0 | 2026-11-30T06:44:07.694Z | HASH_OK |
| UAP-EV-20261130064420-739f5ae8 | task_step | step:probe.step1 | 0 | 2026-11-30T06:44:20.664Z | HASH_OK |
| UAP-EV-20261130064453-a5d328a5 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T06:44:53.949Z | HASH_OK |
| UAP-EV-20261130064558-5c2e3f3b | task_step | step:probe.step1 | 0 | 2026-11-30T06:45:58.585Z | HASH_OK |
| UAP-EV-20261130064622-c8986495 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T06:46:22.920Z | HASH_OK |
| UAP-EV-20261130064655-f442e1b1 | task_step | step:__health_step__ | 0 | 2026-11-30T06:46:55.651Z | HASH_OK |
| UAP-EV-20261130064714-568752a5 | task_result | uap task run UAP-TASK-HEALTH-20261130064652-3dac125e | 0 | 2026-11-30T06:47:14.212Z | HASH_OK |
| UAP-EV-20261130064734-cbe7601a | task_step | step:probe.step1 | 0 | 2026-11-30T06:47:34.751Z | HASH_OK |
| UAP-EV-20261130064751-35535a08 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130064732-01c8ad9d | 0 | 2026-11-30T06:47:51.552Z | HASH_OK |
| UAP-EV-20261130064819-cde78195 | task_step | step:probe.step2 | 0 | 2026-11-30T06:48:19.423Z | HASH_OK |
| UAP-EV-20261130064834-31aa2f70 | task_step | step:probe.step3 | 0 | 2026-11-30T06:48:34.752Z | HASH_OK |
| UAP-EV-20261130064852-7d447b81 | task_result | uap task run UAP-TASK-INTERRUPT-20261130064732-01c8ad9d | 0 | 2026-11-30T06:48:52.537Z | HASH_OK |
| UAP-EV-20261130064903-992908dd | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130064732-01c8ad9d | 0 | 2026-11-30T06:49:03.278Z | HASH_OK |
| UAP-EV-20261130064914-dcfecfb5 | health_probe | evidence-engine.health() | 0 | 2026-11-30T06:49:14.193Z | HASH_OK |
| UAP-EV-20261130064941-7ec1e337 | task_step | step:probe.step1 | 0 | 2026-11-30T06:49:41.169Z | HASH_OK |
| UAP-EV-20261130064953-cd9f6a16 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130064939-23b167e5 | 0 | 2026-11-30T06:49:53.553Z | HASH_OK |
| UAP-EV-20261130065010-5da06a69 | task_step | step:probe.step2 | 0 | 2026-11-30T06:50:10.214Z | HASH_OK |
| UAP-EV-20261130065036-2718f53c | task_step | step:probe.step3 | 0 | 2026-11-30T06:50:36.640Z | HASH_OK |
| UAP-EV-20261130065052-5cb0deeb | task_result | uap task run UAP-TASK-INTERRUPT-20261130064939-23b167e5 | 0 | 2026-11-30T06:50:52.983Z | HASH_OK |
| UAP-EV-20261130065103-35e98ad6 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130064939-23b167e5 | 0 | 2026-11-30T06:51:03.150Z | HASH_OK |
| UAP-EV-20261130065130-0b81ec24 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T06:51:30.012Z | HASH_OK |
| UAP-EV-20261130065148-11caa199 | task_result | uap task run UAP-TASK-TEST-20261130065126-737830e5 | 0 | 2026-11-30T06:51:48.785Z | HASH_OK |
| UAP-EV-20261130065207-1b1dee21 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T06:52:07.247Z | HASH_OK |
| UAP-EV-20261130065217-1fbaf038 | cli_command | uap build | 0 | 2026-11-30T06:52:17.714Z | HASH_OK |
| UAP-EV-20261130065220-d87308c2 | task_result | uap task run UAP-TASK-TEST-20261130065205-6201490e | 1 | 2026-11-30T06:52:20.559Z | HASH_OK |
| UAP-EV-20261130065233-de1ff8e8 | cli_command | uap release check | 1 | 2026-11-30T06:52:33.411Z | HASH_OK |
| UAP-EV-20261130065304-b7effa8d | workflow_step | workflow:validate_environment | 0 | 2026-11-30T06:53:04.677Z | HASH_OK |
| UAP-EV-20261130065314-45a2392e | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T06:53:14.115Z | HASH_OK |
| UAP-EV-20261130065321-70446b8e | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T06:53:21.925Z | HASH_OK |
| UAP-EV-20261130065331-4ce0ddb4 | cli_command | uap report | 0 | 2026-11-30T06:53:31.825Z | HASH_OK |
| UAP-EV-20261130065331-b2301b8b | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T06:53:31.388Z | HASH_OK |
| UAP-EV-20261130065340-7e0fb687 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T06:53:40.420Z | HASH_OK |
| UAP-EV-20261130065356-74bb97ff | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T06:53:56.844Z | HASH_OK |
| UAP-EV-20261130065413-791d5aed | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T06:54:13.328Z | HASH_OK |
| UAP-EV-20261130065433-5a97f6b3 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T06:54:33.041Z | HASH_OK |
| UAP-EV-20261130065449-a8ef4d77 | task_step | step:test_idempotency | 0 | 2026-11-30T06:54:49.212Z | HASH_OK |
| UAP-EV-20261130065508-fc295b20 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T06:55:08.218Z | HASH_OK |
| UAP-EV-20261130065520-161c1de0 | task_step | step:test_concurrency | 0 | 2026-11-30T06:55:20.955Z | HASH_OK |
| UAP-EV-20261130065534-7e04b994 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T06:55:34.614Z | HASH_OK |
| UAP-EV-20261130065548-2da6dc28 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T06:55:48.097Z | HASH_OK |
| UAP-EV-20261130065548-702a35af | cli_command | uap status --json | 0 | 2026-11-30T06:55:48.462Z | HASH_OK |
| UAP-EV-20261130065600-f55ae4c3 | cli_command | uap verify-status | 1 | 2026-11-30T06:56:00.304Z | HASH_OK |
| UAP-EV-20261130065600-ff56f212 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T06:56:00.309Z | HASH_OK |
| UAP-EV-20261130065612-87b16590 | task_step | step:test_failure_recovery | 0 | 2026-11-30T06:56:12.365Z | HASH_OK |
| UAP-EV-20261130065630-83d279b2 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T06:56:30.404Z | HASH_OK |
| UAP-EV-20261130065643-9677f1b1 | task_step | step:verify_reconciliation | 0 | 2026-11-30T06:56:43.615Z | HASH_OK |
| UAP-EV-20261130065702-49757106 | task_result | uap task run UAP-TASK-20261130065313-56b9b04f | 0 | 2026-11-30T06:57:02.889Z | HASH_OK |
| UAP-EV-20261130070021-fb2cce1f | task_step | step:probe.step1 | 0 | 2026-11-30T07:00:21.126Z | HASH_OK |
| UAP-EV-20261130070036-7b592a43 | task_step | step:probe.step1 | 0 | 2026-11-30T07:00:36.020Z | HASH_OK |
| UAP-EV-20261130070055-31c621c6 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T07:00:55.932Z | HASH_OK |
| UAP-EV-20261130070106-1d72446f | requirement_behavior_verification | go test ./service/paymentsandbox/ -count=1 -v -run TestDuplicateNotificationIsIdempotent\|TestSignatureVerificationRejectsTampered\|TestOrderQueryFourState\|TestRefundStatusIdempotent\|TestAmountSnapshotMismatchRejected | 0 | 2026-11-30T07:01:06.145Z | HASH_OK |
| UAP-EV-20261130070115-992eabe5 | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-11-30T07:01:15.533Z | HASH_OK |
| UAP-EV-20261130070123-4afaace6 | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-11-30T07:01:23.267Z | HASH_OK |
| UAP-EV-20261130070153-d079890b | cli_command | uap verify-requirements | 0 | 2026-11-30T07:01:53.191Z | HASH_OK |
| UAP-EV-20261130070207-99a228d2 | uap_real_code_repair_e2e | node .uap/tools/real-repair-e2e.mjs && node .uap/tools/independent-regression-e2e.mjs /var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uap-rrepair-5hJ68O 60000 | 0 | 2026-11-30T07:02:07.998Z | HASH_OK |
| UAP-EV-20261130070300-ab06b3fd | cli_command | uap verify-capabilities | 0 | 2026-11-30T07:03:00.389Z | HASH_OK |
| UAP-EV-20261130070353-d20680c3 | capability_card | uap verify-database (go test ./model/ -run TestPhase2DB\|TestIsolatedDB\|TestPhase2FK\|TestSchemaMigration\|TestEnsureSQLite\|TestPhase2EvidenceMarkers\|TestPhase2BusinessFunctions -count=1 -json) | 0 | 2026-11-30T07:03:53.491Z | HASH_OK |
| UAP-EV-20261130070403-be2c505e | cli_command | uap verify-database | 0 | 2026-11-30T07:04:03.008Z | HASH_OK |
| UAP-EV-20261130070431-cf5c55db | capability_card | uap verify-payment (go test ./service/paymentsandbox/ -run Test -count=1 -json) | 0 | 2026-11-30T07:04:31.753Z | HASH_OK |
| UAP-EV-20261130070439-99d26907 | cli_command | uap verify-payment | 0 | 2026-11-30T07:04:39.949Z | HASH_OK |
| UAP-EV-20261130070857-8439843f | capability_card | uap verify-e2e (playwright axe + business) | 2 | 2026-11-30T07:08:57.508Z | HASH_OK |
| UAP-EV-20261130070902-fbc604ba | cli_command | uap verify-e2e | 1 | 2026-11-30T07:09:02.322Z | HASH_OK |
| UAP-EV-20261130071254-29da3739 | capability_card | uap verify-visual (npx playwright test --config e2e/visual/playwright.config.ts) | 1 | 2026-11-30T07:12:54.532Z | HASH_OK |
| UAP-EV-20261130071257-c6f4dae5 | cli_command | uap verify-visual | 1 | 2026-11-30T07:12:57.829Z | HASH_OK |
| UAP-EV-20261130071346-4179fe89 | capability_card | uap verify-security (business negative tests + gitleaks) | 0 | 2026-11-30T07:13:46.211Z | HASH_OK |
| UAP-EV-20261130071349-780aa7da | cli_command | uap verify-security | 0 | 2026-11-30T07:13:49.349Z | HASH_OK |
| UAP-EV-20261130074643-5fd2b91b | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T07:46:43.818Z | HASH_OK |
| UAP-EV-20261130074652-f531aad2 | cli_command | uap validate architecture.adr_integrity | 0 | 2026-11-30T07:46:52.279Z | HASH_OK |
| UAP-EV-20261130074656-587912e0 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T07:46:56.090Z | HASH_OK |
| UAP-EV-20261130074703-952d1119 | cli_command | uap validate cross_platform.web_integrity | 2 | 2026-11-30T07:47:03.250Z | HASH_OK |
| UAP-EV-20261130074711-5f62ac8e | cli_command | uap probe docs.baseline | 3 | 2026-11-30T07:47:11.884Z | HASH_OK |
| UAP-EV-20261130074836-df4c139e | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T07:48:36.505Z | HASH_OK |
| UAP-EV-20261130074840-b8b7a32a | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T07:48:40.648Z | HASH_OK |
| UAP-EV-20261130074844-59ebd021 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T07:48:44.163Z | HASH_OK |
| UAP-EV-20261130074858-68d8bdad | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T07:48:58.372Z | HASH_OK |
| UAP-EV-20261130074902-62cc36ef | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T07:49:02.635Z | HASH_OK |
| UAP-EV-20261130074908-8b145517 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T07:49:08.117Z | HASH_OK |
| UAP-EV-20261130074915-187ff055 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T07:49:15.992Z | HASH_OK |
| UAP-EV-20261130074924-d19e3d1c | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T07:49:24.974Z | HASH_OK |
| UAP-EV-20261130074937-62c52294 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T07:49:37.469Z | HASH_OK |
| UAP-EV-20261130074947-a2d66f28 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T07:49:47.608Z | HASH_OK |
| UAP-EV-20261130074957-19fe1f24 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T07:49:57.188Z | HASH_OK |
| UAP-EV-20261130075008-13fd79ee | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T07:50:08.258Z | HASH_OK |
| UAP-EV-20261130075018-c116a082 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T07:50:18.456Z | HASH_OK |
| UAP-EV-20261130075026-f0dcbe90 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T07:50:26.990Z | HASH_OK |
| UAP-EV-20261130075040-8a6de2d2 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T07:50:40.631Z | HASH_OK |
| UAP-EV-20261130075049-6830d632 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T07:50:49.425Z | HASH_OK |
| UAP-EV-20261130075114-23ee197a | validator_result | uap validate development.dependency_integrity | 1 | 2026-11-30T07:51:14.776Z | HASH_OK |
| UAP-EV-20261130075121-8049599a | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T07:51:21.758Z | HASH_OK |
| UAP-EV-20261130075126-b881ccd9 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T07:51:26.679Z | HASH_OK |
| UAP-EV-20261130075132-daaafcc6 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T07:51:32.297Z | HASH_OK |
| UAP-EV-20261130075138-fa730eba | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T07:51:38.873Z | HASH_OK |
| UAP-EV-20261130075145-7fa7da27 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T07:51:45.899Z | HASH_OK |
| UAP-EV-20261130075151-e5bf80a8 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T07:51:51.466Z | HASH_OK |
| UAP-EV-20261130075158-41b3d7c0 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T07:51:58.297Z | HASH_OK |
| UAP-EV-20261130075205-2b76be1b | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T07:52:05.115Z | HASH_OK |
| UAP-EV-20261130075338-16277ac6 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T07:53:38.835Z | HASH_OK |
| UAP-EV-20261130075343-01f0b37c | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T07:53:43.704Z | HASH_OK |
| UAP-EV-20261130075348-24ad5a01 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T07:53:48.812Z | HASH_OK |
| UAP-EV-20261130075406-113c2ff4 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T07:54:06.729Z | HASH_OK |
| UAP-EV-20261130075414-95eee844 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T07:54:14.621Z | HASH_OK |
| UAP-EV-20261130075419-de6bbaab | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T07:54:19.950Z | HASH_OK |
| UAP-EV-20261130075426-a182f4cf | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T07:54:26.463Z | HASH_OK |
| UAP-EV-20261130075440-2ea98d2a | cli_command | uap validate --all | 1 | 2026-11-30T07:54:40.469Z | HASH_OK |
| UAP-EV-20261130082034-5f3e5b87 | cli_command | uap status | 0 | 2026-11-30T08:20:34.050Z | HASH_OK |
| UAP-EV-20261130082132-4999ec24 | cli_command | uap status | 0 | 2026-11-30T08:21:32.958Z | HASH_OK |
| UAP-EV-20261130082158-84a405db | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T08:21:58.551Z | HASH_OK |
| UAP-EV-20261130082207-81add4c0 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T08:22:07.260Z | HASH_OK |
| UAP-EV-20261130082214-85418671 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T08:22:14.697Z | HASH_OK |
| UAP-EV-20261130082233-c4e82066 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T08:22:33.956Z | HASH_OK |
| UAP-EV-20261130082240-50e6f2a0 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T08:22:40.091Z | HASH_OK |
| UAP-EV-20261130082245-4c04bec1 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T08:22:45.780Z | HASH_OK |
| UAP-EV-20261130082251-dfacb6f9 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T08:22:51.764Z | HASH_OK |
| UAP-EV-20261130082258-cdd24d85 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T08:22:58.035Z | HASH_OK |
| UAP-EV-20261130082304-689c6382 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T08:23:04.304Z | HASH_OK |
| UAP-EV-20261130082310-f9c764d0 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T08:23:10.177Z | HASH_OK |
| UAP-EV-20261130082315-842af2c8 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T08:23:15.611Z | HASH_OK |
| UAP-EV-20261130082320-fcbb4a1b | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T08:23:20.166Z | HASH_OK |
| UAP-EV-20261130082324-c9d25fc9 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T08:23:24.661Z | HASH_OK |
| UAP-EV-20261130082329-7893af18 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T08:23:29.184Z | HASH_OK |
| UAP-EV-20261130082334-0818d44b | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T08:23:34.272Z | HASH_OK |
| UAP-EV-20261130082334-5ed0739b | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T08:23:34.105Z | HASH_OK |
| UAP-EV-20261130082338-891753af | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T08:23:38.964Z | HASH_OK |
| UAP-EV-20261130082338-c1454894 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T08:23:38.314Z | HASH_OK |
| UAP-EV-20261130082343-56e04fbb | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T08:23:43.212Z | HASH_OK |
| UAP-EV-20261130082348-757f55a1 | validator_result | uap validate development.dependency_integrity | 1 | 2026-11-30T08:23:48.756Z | HASH_OK |
| UAP-EV-20261130082352-f0d3a7fb | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T08:23:52.886Z | HASH_OK |
| UAP-EV-20261130082355-d7425b74 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T08:23:55.876Z | HASH_OK |
| UAP-EV-20261130082357-cb442ce9 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T08:23:57.085Z | HASH_OK |
| UAP-EV-20261130082401-2ecc66f7 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T08:24:01.369Z | HASH_OK |
| UAP-EV-20261130082403-5a2318b5 | cli_command | uap status | 0 | 2026-11-30T08:24:03.077Z | HASH_OK |
| UAP-EV-20261130082403-dd0fd748 | cli_command | uap validate | 0 | 2026-11-30T08:24:03.593Z | HASH_OK |
| UAP-EV-20261130082405-b5ac8388 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T08:24:05.540Z | HASH_OK |
| UAP-EV-20261130082409-24e80f68 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T08:24:09.797Z | HASH_OK |
| UAP-EV-20261130082414-82d514c0 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T08:24:14.221Z | HASH_OK |
| UAP-EV-20261130082419-c28150fd | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T08:24:19.025Z | HASH_OK |
| UAP-EV-20261130082423-ea47ba55 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T08:24:23.142Z | HASH_OK |
| UAP-EV-20261130082431-d92570bd | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T08:24:31.607Z | HASH_OK |
| UAP-EV-20261130082438-3b49583b | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T08:24:38.078Z | HASH_OK |
| UAP-EV-20261130082442-38e24667 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T08:24:42.432Z | HASH_OK |
| UAP-EV-20261130082454-d60b31cd | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T08:24:54.046Z | HASH_OK |
| UAP-EV-20261130082500-cafd688d | cli_command | uap validate | 0 | 2026-11-30T08:25:00.899Z | HASH_OK |
| UAP-EV-20261130082551-ce9fb441 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T08:25:51.755Z | HASH_OK |
| UAP-EV-20261130082557-8981cbc9 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T08:25:57.107Z | HASH_OK |
| UAP-EV-20261130082601-fca80513 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T08:26:01.651Z | HASH_OK |
| UAP-EV-20261130082618-3d99d2d1 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T08:26:18.658Z | HASH_OK |
| UAP-EV-20261130082624-806e4dee | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T08:26:24.583Z | HASH_OK |
| UAP-EV-20261130082629-d2fc6328 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T08:26:29.879Z | HASH_OK |
| UAP-EV-20261130082634-48418040 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T08:26:34.318Z | HASH_OK |
| UAP-EV-20261130082643-718a5597 | cli_command | uap validate --all | 1 | 2026-11-30T08:26:43.355Z | HASH_OK |
| UAP-EV-20261130082644-d389f601 | task_step | step:__health_step__ | 0 | 2026-11-30T08:26:44.141Z | HASH_OK |
| UAP-EV-20261130082649-db735e15 | task_result | uap task run UAP-TASK-HEALTH-20261130082643-ffeac491 | 0 | 2026-11-30T08:26:49.612Z | HASH_OK |
| UAP-EV-20261130082654-ea1328e9 | task_step | step:probe.step1 | 0 | 2026-11-30T08:26:54.975Z | HASH_OK |
| UAP-EV-20261130082659-1839d89f | recovery | uap task resume UAP-TASK-INTERRUPT-20261130082654-621dc004 | 0 | 2026-11-30T08:26:59.063Z | HASH_OK |
| UAP-EV-20261130082702-51e96361 | task_step | step:probe.step2 | 0 | 2026-11-30T08:27:02.785Z | HASH_OK |
| UAP-EV-20261130082706-e646fd78 | task_step | step:probe.step3 | 0 | 2026-11-30T08:27:06.478Z | HASH_OK |
| UAP-EV-20261130082710-239210f4 | task_result | uap task run UAP-TASK-INTERRUPT-20261130082654-621dc004 | 0 | 2026-11-30T08:27:10.353Z | HASH_OK |
| UAP-EV-20261130082714-541c82ba | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130082654-621dc004 | 0 | 2026-11-30T08:27:14.114Z | HASH_OK |
| UAP-EV-20261130082717-d497481c | health_probe | evidence-engine.health() | 0 | 2026-11-30T08:27:17.418Z | HASH_OK |
| UAP-EV-20261130082723-ba37db83 | runtime_start | uap doctor | 0 | 2026-11-30T08:27:23.653Z | HASH_OK |
| UAP-EV-20261130082727-0171ff70 | task_step | step:probe.step1 | 0 | 2026-11-30T08:27:27.626Z | HASH_OK |
| UAP-EV-20261130082732-521214c6 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130082727-bcb185b5 | 0 | 2026-11-30T08:27:32.013Z | HASH_OK |
| UAP-EV-20261130082736-95b3cc66 | task_step | step:probe.step2 | 0 | 2026-11-30T08:27:36.071Z | HASH_OK |
| UAP-EV-20261130082739-7d7f2615 | task_step | step:probe.step3 | 0 | 2026-11-30T08:27:39.935Z | HASH_OK |
| UAP-EV-20261130082743-77213baf | task_result | uap task run UAP-TASK-INTERRUPT-20261130082727-bcb185b5 | 0 | 2026-11-30T08:27:43.890Z | HASH_OK |
| UAP-EV-20261130082747-27d18143 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130082727-bcb185b5 | 0 | 2026-11-30T08:27:47.684Z | HASH_OK |
| UAP-EV-20261130082754-e2d53231 | cli_command | uap doctor | 0 | 2026-11-30T08:27:54.270Z | HASH_OK |
| UAP-EV-20261130082805-8d2b5111 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T08:28:05.702Z | HASH_OK |
| UAP-EV-20261130082809-64be92b0 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T08:28:09.609Z | HASH_OK |
| UAP-EV-20261130082813-b55d04e3 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T08:28:13.414Z | HASH_OK |
| UAP-EV-20261130082821-d86dd076 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T08:28:21.957Z | HASH_OK |
| UAP-EV-20261130082825-b4fa63bb | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T08:28:25.163Z | HASH_OK |
| UAP-EV-20261130082829-54ae97d0 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T08:28:29.048Z | HASH_OK |
| UAP-EV-20261130082832-b2142494 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T08:28:32.892Z | HASH_OK |
| UAP-EV-20261130082839-99ac639d | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T08:28:39.667Z | HASH_OK |
| UAP-EV-20261130082843-46eaeb36 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T08:28:43.419Z | HASH_OK |
| UAP-EV-20261130082847-5997b03e | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T08:28:47.231Z | HASH_OK |
| UAP-EV-20261130082850-e22f8196 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T08:28:50.493Z | HASH_OK |
| UAP-EV-20261130082854-2bac915a | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T08:28:54.380Z | HASH_OK |
| UAP-EV-20261130082900-c394edaa | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T08:29:00.405Z | HASH_OK |
| UAP-EV-20261130082905-d05b8d4b | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T08:29:05.725Z | HASH_OK |
| UAP-EV-20261130082909-046e34b6 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T08:29:09.732Z | HASH_OK |
| UAP-EV-20261130082913-0cc9f717 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T08:29:13.093Z | HASH_OK |
| UAP-EV-20261130082922-ede09415 | validator_result | uap validate development.dependency_integrity | 1 | 2026-11-30T08:29:22.168Z | HASH_OK |
| UAP-EV-20261130082926-cebe167d | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T08:29:26.284Z | HASH_OK |
| UAP-EV-20261130082930-e7e5d260 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T08:29:30.133Z | HASH_OK |
| UAP-EV-20261130082933-84fd63ef | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T08:29:33.665Z | HASH_OK |
| UAP-EV-20261130082937-774aa95b | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T08:29:37.940Z | HASH_OK |
| UAP-EV-20261130082941-d4155158 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T08:29:41.636Z | HASH_OK |
| UAP-EV-20261130082945-1d739c48 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T08:29:45.118Z | HASH_OK |
| UAP-EV-20261130082949-f5f89d15 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T08:29:49.092Z | HASH_OK |
| UAP-EV-20261130082952-3ac4828e | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T08:29:52.939Z | HASH_OK |
| UAP-EV-20261130083120-357feb76 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T08:31:20.539Z | HASH_OK |
| UAP-EV-20261130083124-034b4ee8 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T08:31:24.460Z | HASH_OK |
| UAP-EV-20261130083128-13a8d57a | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T08:31:28.409Z | HASH_OK |
| UAP-EV-20261130083143-be3fe432 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T08:31:43.478Z | HASH_OK |
| UAP-EV-20261130083148-445a8fe8 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T08:31:48.573Z | HASH_OK |
| UAP-EV-20261130083152-044a2e82 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T08:31:52.154Z | HASH_OK |
| UAP-EV-20261130083155-714e3f5a | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T08:31:55.878Z | HASH_OK |
| UAP-EV-20261130083206-dcc5fb8f | cli_command | uap validate --all | 1 | 2026-11-30T08:32:06.957Z | HASH_OK |
| UAP-EV-20261130083650-c5e56797 | task_step | step:__health_step__ | 0 | 2026-11-30T08:36:50.906Z | HASH_OK |
| UAP-EV-20261130083655-247f875b | task_result | uap task run UAP-TASK-HEALTH-20261130083650-e7f9c4df | 0 | 2026-11-30T08:36:55.465Z | HASH_OK |
| UAP-EV-20261130083700-bc33614e | task_step | step:probe.step1 | 0 | 2026-11-30T08:37:00.228Z | HASH_OK |
| UAP-EV-20261130083703-fe831f9e | recovery | uap task resume UAP-TASK-INTERRUPT-20261130083659-92ab43cd | 0 | 2026-11-30T08:37:04.000Z | HASH_OK |
| UAP-EV-20261130083707-0bb14bdb | task_step | step:probe.step2 | 0 | 2026-11-30T08:37:07.727Z | HASH_OK |
| UAP-EV-20261130083711-581693d1 | task_step | step:probe.step3 | 0 | 2026-11-30T08:37:11.494Z | HASH_OK |
| UAP-EV-20261130083715-29d7a233 | task_result | uap task run UAP-TASK-INTERRUPT-20261130083659-92ab43cd | 0 | 2026-11-30T08:37:15.420Z | HASH_OK |
| UAP-EV-20261130083719-2aa0d62e | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130083659-92ab43cd | 0 | 2026-11-30T08:37:19.129Z | HASH_OK |
| UAP-EV-20261130083722-633bbf2c | health_probe | evidence-engine.health() | 0 | 2026-11-30T08:37:22.476Z | HASH_OK |
| UAP-EV-20261130083730-1ebc2e9a | task_step | step:probe.step1 | 0 | 2026-11-30T08:37:30.804Z | HASH_OK |
| UAP-EV-20261130083735-7163bc12 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130083730-71ae37b3 | 0 | 2026-11-30T08:37:35.358Z | HASH_OK |
| UAP-EV-20261130083738-121a2133 | task_step | step:probe.step2 | 0 | 2026-11-30T08:37:38.983Z | HASH_OK |
| UAP-EV-20261130083743-1123079e | task_step | step:probe.step3 | 0 | 2026-11-30T08:37:43.017Z | HASH_OK |
| UAP-EV-20261130083747-6f12fc3c | task_result | uap task run UAP-TASK-INTERRUPT-20261130083730-71ae37b3 | 0 | 2026-11-30T08:37:47.262Z | HASH_OK |
| UAP-EV-20261130083752-147d9734 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130083730-71ae37b3 | 0 | 2026-11-30T08:37:52.375Z | HASH_OK |
| UAP-EV-20261130083756-b8d6c0a0 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T08:37:56.542Z | HASH_OK |
| UAP-EV-20261130083801-8577f7a3 | task_result | uap task run UAP-TASK-TEST-20261130083756-d94d56b9 | 0 | 2026-11-30T08:38:01.804Z | HASH_OK |
| UAP-EV-20261130083807-d464b672 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T08:38:07.421Z | HASH_OK |
| UAP-EV-20261130083811-7cc99117 | task_result | uap task run UAP-TASK-TEST-20261130083807-4495c1b0 | 1 | 2026-11-30T08:38:11.403Z | HASH_OK |
| UAP-EV-20261130083822-d2d769f8 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T08:38:22.348Z | HASH_OK |
| UAP-EV-20261130083826-797d1908 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T08:38:26.663Z | HASH_OK |
| UAP-EV-20261130083830-29a3f443 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T08:38:30.151Z | HASH_OK |
| UAP-EV-20261130083833-3c80e7e1 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T08:38:33.458Z | HASH_OK |
| UAP-EV-20261130083836-7b75b156 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T08:38:36.765Z | HASH_OK |
| UAP-EV-20261130083840-7e4d418e | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T08:38:40.157Z | HASH_OK |
| UAP-EV-20261130083843-b60ca7c1 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T08:38:43.339Z | HASH_OK |
| UAP-EV-20261130083846-5678a4e2 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T08:38:46.652Z | HASH_OK |
| UAP-EV-20261130083849-27e94c54 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T08:38:49.280Z | HASH_OK |
| UAP-EV-20261130083849-a35e6e3b | task_step | step:test_idempotency | 0 | 2026-11-30T08:38:49.963Z | HASH_OK |
| UAP-EV-20261130083853-24c62e2a | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T08:38:53.165Z | HASH_OK |
| UAP-EV-20261130083853-548dc1df | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T08:38:53.575Z | HASH_OK |
| UAP-EV-20261130083857-571a4cc1 | task_step | step:test_concurrency | 0 | 2026-11-30T08:38:57.915Z | HASH_OK |
| UAP-EV-20261130083857-a15d0a04 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T08:38:57.671Z | HASH_OK |
| UAP-EV-20261130083901-0d8882c1 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T08:39:01.508Z | HASH_OK |
| UAP-EV-20261130083904-e5a87305 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T08:39:04.760Z | HASH_OK |
| UAP-EV-20261130083908-d1b94d77 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T08:39:08.484Z | HASH_OK |
| UAP-EV-20261130083909-fede90a7 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T08:39:09.012Z | HASH_OK |
| UAP-EV-20261130083911-970d2da4 | task_step | step:test_failure_recovery | 0 | 2026-11-30T08:39:11.888Z | HASH_OK |
| UAP-EV-20261130083912-1d13ac22 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T08:39:12.435Z | HASH_OK |
| UAP-EV-20261130083915-9f309116 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T08:39:15.641Z | HASH_OK |
| UAP-EV-20261130083916-5730da32 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T08:39:16.034Z | HASH_OK |
| UAP-EV-20261130083919-48ac382d | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T08:39:19.456Z | HASH_OK |
| UAP-EV-20261130083919-c054bec4 | task_step | step:verify_reconciliation | 0 | 2026-11-30T08:39:19.126Z | HASH_OK |
| UAP-EV-20261130083923-3b3ae305 | task_result | uap task run UAP-TASK-20261130083826-26a9bedc | 0 | 2026-11-30T08:39:23.427Z | HASH_OK |
| UAP-EV-20261130083923-53cb5ee8 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T08:39:23.254Z | HASH_OK |
| UAP-EV-20261130083926-9c47e853 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T08:39:26.874Z | HASH_OK |
| UAP-EV-20261130083930-13baa826 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T08:39:30.353Z | HASH_OK |
| UAP-EV-20261130083931-4913a66e | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-11-30T08:39:31.060Z | HASH_OK |
| UAP-EV-20261130083933-0339f36a | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T08:39:33.781Z | HASH_OK |
| UAP-EV-20261130083934-6089f0a2 | cli_command | uap test | 0 | 2026-11-30T08:39:34.439Z | HASH_OK |
| UAP-EV-20261130083937-0a44e15c | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T08:39:37.732Z | HASH_OK |
| UAP-EV-20261130083941-ec8b289a | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T08:39:41.569Z | HASH_OK |
| UAP-EV-20261130083945-79cd9136 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T08:39:45.234Z | HASH_OK |
| UAP-EV-20261130083950-ad2480c4 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T08:39:50.675Z | HASH_OK |
| UAP-EV-20261130083954-16da9814 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T08:39:54.324Z | HASH_OK |
| UAP-EV-20261130084003-71c0a739 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T08:40:03.468Z | HASH_OK |
| UAP-EV-20261130084007-e723c341 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T08:40:07.232Z | HASH_OK |
| UAP-EV-20261130084010-29c578ee | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T08:40:10.817Z | HASH_OK |
| UAP-EV-20261130084014-2e47945a | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T08:40:14.404Z | HASH_OK |
| UAP-EV-20261130084018-d04740c8 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T08:40:18.113Z | HASH_OK |
| UAP-EV-20261130084022-f46f36ef | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T08:40:22.809Z | HASH_OK |
| UAP-EV-20261130084026-c37c935e | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T08:40:26.705Z | HASH_OK |
| UAP-EV-20261130084030-6d3b5fa1 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T08:40:30.828Z | HASH_OK |
| UAP-EV-20261130084035-b22fb4b2 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T08:40:35.104Z | HASH_OK |
| UAP-EV-20261130084200-ae94e624 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T08:42:00.060Z | HASH_OK |
| UAP-EV-20261130084204-5148b47a | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T08:42:04.704Z | HASH_OK |
| UAP-EV-20261130084208-49538c5a | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T08:42:08.262Z | HASH_OK |
| UAP-EV-20261130084220-f3586b9f | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T08:42:20.726Z | HASH_OK |
| UAP-EV-20261130084225-91137469 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T08:42:25.536Z | HASH_OK |
| UAP-EV-20261130084230-80dd97fb | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T08:42:30.031Z | HASH_OK |
| UAP-EV-20261130084234-abb0e7c5 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T08:42:34.774Z | HASH_OK |
| UAP-EV-20261130084243-ba8b33d4 | cli_command | uap validate --all | 2 | 2026-11-30T08:42:43.520Z | HASH_OK |
| UAP-EV-20261130084350-e7248d68 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T08:43:50.602Z | HASH_OK |
| UAP-EV-20261130084355-a58f433a | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T08:43:55.873Z | HASH_OK |
| UAP-EV-20261130084400-43c317b7 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T08:44:00.486Z | HASH_OK |
| UAP-EV-20261130084405-63ed7089 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T08:44:05.047Z | HASH_OK |
| UAP-EV-20261130084409-90988580 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T08:44:09.414Z | HASH_OK |
| UAP-EV-20261130084413-2f027db1 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T08:44:13.248Z | HASH_OK |
| UAP-EV-20261130084416-9a5d920c | real_code_repair_result | — | 0 | 2026-11-30T08:44:16.946Z | HASH_OK |
| UAP-EV-20261130084523-2e823f2f | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T08:45:23.417Z | HASH_OK |
| UAP-EV-20261130084526-f57415e4 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T08:45:26.848Z | HASH_OK |
| UAP-EV-20261130084530-cbb36e95 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T08:45:30.311Z | HASH_OK |
| UAP-EV-20261130084540-02d2daeb | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T08:45:40.872Z | HASH_OK |
| UAP-EV-20261130084543-7b6ce89e | task_step | step:probe.step1 | 0 | 2026-11-30T08:45:43.664Z | HASH_OK |
| UAP-EV-20261130084544-a344d576 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T08:45:44.069Z | HASH_OK |
| UAP-EV-20261130084547-737f03be | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T08:45:47.493Z | HASH_OK |
| UAP-EV-20261130084547-e35cf6b0 | task_step | step:probe.step1 | 0 | 2026-11-30T08:45:47.927Z | HASH_OK |
| UAP-EV-20261130084550-65f43e99 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T08:45:50.994Z | HASH_OK |
| UAP-EV-20261130084554-23932675 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T08:45:54.186Z | HASH_OK |
| UAP-EV-20261130084554-38f69737 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T08:45:54.689Z | HASH_OK |
| UAP-EV-20261130084557-56e188bd | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T08:45:57.386Z | HASH_OK |
| UAP-EV-20261130084601-f3ab8c24 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T08:46:01.051Z | HASH_OK |
| UAP-EV-20261130084603-bdd11948 | task_step | step:probe.step1 | 0 | 2026-11-30T08:46:03.993Z | HASH_OK |
| UAP-EV-20261130084604-67a88dda | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T08:46:04.640Z | HASH_OK |
| UAP-EV-20261130084608-780a065c | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T08:46:08.845Z | HASH_OK |
| UAP-EV-20261130084608-ff31e4bf | task_step | step:probe.step1 | 0 | 2026-11-30T08:46:08.718Z | HASH_OK |
| UAP-EV-20261130084612-a122b858 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T08:46:12.887Z | HASH_OK |
| UAP-EV-20261130084617-db67253f | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T08:46:17.782Z | HASH_OK |
| UAP-EV-20261130084617-dc268338 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T08:46:17.770Z | HASH_OK |
| UAP-EV-20261130084622-5924f591 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T08:46:22.197Z | HASH_OK |
| UAP-EV-20261130084625-bcf46d32 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T08:46:25.544Z | HASH_OK |
| UAP-EV-20261130084627-72f96502 | task_step | step:probe.step1 | 0 | 2026-11-30T08:46:27.353Z | HASH_OK |
| UAP-EV-20261130084631-1dd27e2e | task_step | step:probe.step1 | 0 | 2026-11-30T08:46:31.690Z | HASH_OK |
| UAP-EV-20261130084634-f12cc70e | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T08:46:34.786Z | HASH_OK |
| UAP-EV-20261130084638-4cdcf787 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T08:46:38.998Z | HASH_OK |
| UAP-EV-20261130084641-c8400cc3 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T08:46:41.261Z | HASH_OK |
| UAP-EV-20261130084643-bb8df379 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T08:46:43.490Z | HASH_OK |
| UAP-EV-20261130084647-08a71d02 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T08:46:47.160Z | HASH_OK |
| UAP-EV-20261130084650-8613a1b4 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T08:46:50.773Z | HASH_OK |
| UAP-EV-20261130084651-55e0a8db | task_step | step:probe.step1 | 0 | 2026-11-30T08:46:51.194Z | HASH_OK |
| UAP-EV-20261130084655-d97e44b4 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T08:46:55.225Z | HASH_OK |
| UAP-EV-20261130084656-bd15f717 | task_step | step:probe.step1 | 0 | 2026-11-30T08:46:56.368Z | HASH_OK |
| UAP-EV-20261130084658-9dcda47b | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T08:46:58.529Z | HASH_OK |
| UAP-EV-20261130084702-0a8f88cf | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T08:47:02.799Z | HASH_OK |
| UAP-EV-20261130084703-54a81d68 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T08:47:03.546Z | HASH_OK |
| UAP-EV-20261130084706-32436f0c | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T08:47:06.437Z | HASH_OK |
| UAP-EV-20261130084713-3a0eebf4 | task_step | step:probe.step1 | 0 | 2026-11-30T08:47:13.228Z | HASH_OK |
| UAP-EV-20261130084717-6bb316a6 | task_step | step:probe.step1 | 0 | 2026-11-30T08:47:17.204Z | HASH_OK |
| UAP-EV-20261130084723-b6988be8 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T08:47:23.936Z | HASH_OK |
| UAP-EV-20261130084728-6361c565 | task_step | step:__health_step__ | 0 | 2026-11-30T08:47:28.793Z | HASH_OK |
| UAP-EV-20261130084732-23e0bcd5 | task_result | uap task run UAP-TASK-HEALTH-20261130084728-a2275e6f | 0 | 2026-11-30T08:47:32.768Z | HASH_OK |
| UAP-EV-20261130084737-392ace71 | task_step | step:probe.step1 | 0 | 2026-11-30T08:47:37.365Z | HASH_OK |
| UAP-EV-20261130084740-258a602c | recovery | uap task resume UAP-TASK-INTERRUPT-20261130084736-c1e92795 | 0 | 2026-11-30T08:47:40.952Z | HASH_OK |
| UAP-EV-20261130084744-5eea595c | task_step | step:probe.step2 | 0 | 2026-11-30T08:47:44.473Z | HASH_OK |
| UAP-EV-20261130084747-4e927d4a | task_step | step:probe.step3 | 0 | 2026-11-30T08:47:47.682Z | HASH_OK |
| UAP-EV-20261130084751-bc270451 | task_result | uap task run UAP-TASK-INTERRUPT-20261130084736-c1e92795 | 0 | 2026-11-30T08:47:51.332Z | HASH_OK |
| UAP-EV-20261130084754-c6bbb666 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130084736-c1e92795 | 0 | 2026-11-30T08:47:54.941Z | HASH_OK |
| UAP-EV-20261130084758-41cad42e | health_probe | evidence-engine.health() | 0 | 2026-11-30T08:47:58.041Z | HASH_OK |
| UAP-EV-20261130084805-b2b11cf6 | task_step | step:probe.step1 | 0 | 2026-11-30T08:48:05.309Z | HASH_OK |
| UAP-EV-20261130084809-371d3f69 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130084804-0945d7aa | 0 | 2026-11-30T08:48:09.330Z | HASH_OK |
| UAP-EV-20261130084813-7ff31f19 | task_step | step:probe.step2 | 0 | 2026-11-30T08:48:13.247Z | HASH_OK |
| UAP-EV-20261130084817-7ed26a71 | task_step | step:probe.step3 | 0 | 2026-11-30T08:48:17.260Z | HASH_OK |
| UAP-EV-20261130084822-521eb705 | task_result | uap task run UAP-TASK-INTERRUPT-20261130084804-0945d7aa | 0 | 2026-11-30T08:48:22.241Z | HASH_OK |
| UAP-EV-20261130084826-a26452f7 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130084804-0945d7aa | 0 | 2026-11-30T08:48:26.194Z | HASH_OK |
| UAP-EV-20261130084830-73b49ee6 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T08:48:30.500Z | HASH_OK |
| UAP-EV-20261130084830-c790e928 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T08:48:30.429Z | HASH_OK |
| UAP-EV-20261130084834-6c67e691 | task_result | uap task run UAP-TASK-TEST-20261130084829-630ef626 | 0 | 2026-11-30T08:48:34.842Z | HASH_OK |
| UAP-EV-20261130084834-86917b8b | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T08:48:34.325Z | HASH_OK |
| UAP-EV-20261130084837-99fcfcfc | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T08:48:37.842Z | HASH_OK |
| UAP-EV-20261130084839-c22aaa20 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T08:48:39.050Z | HASH_OK |
| UAP-EV-20261130084844-ef864976 | task_result | uap task run UAP-TASK-TEST-20261130084838-823c490f | 1 | 2026-11-30T08:48:44.198Z | HASH_OK |
| UAP-EV-20261130084851-94ae6a86 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T08:48:51.132Z | HASH_OK |
| UAP-EV-20261130084854-30e8a09c | workflow_step | workflow:validate_environment | 0 | 2026-11-30T08:48:54.796Z | HASH_OK |
| UAP-EV-20261130084854-d3185676 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T08:48:54.865Z | HASH_OK |
| UAP-EV-20261130084858-05cb5971 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T08:48:58.338Z | HASH_OK |
| UAP-EV-20261130084858-e787f144 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T08:48:58.077Z | HASH_OK |
| UAP-EV-20261130084901-03131507 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T08:49:01.495Z | HASH_OK |
| UAP-EV-20261130084901-385d7570 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T08:49:01.251Z | HASH_OK |
| UAP-EV-20261130084904-4aba4633 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T08:49:04.996Z | HASH_OK |
| UAP-EV-20261130084908-33bcd4fe | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T08:49:08.775Z | HASH_OK |
| UAP-EV-20261130084912-82bd0317 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T08:49:12.431Z | HASH_OK |
| UAP-EV-20261130084912-9f1dfeeb | cli_command | uap audit | 0 | 2026-11-30T08:49:12.107Z | HASH_OK |
| UAP-EV-20261130084916-986c342b | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T08:49:16.446Z | HASH_OK |
| UAP-EV-20261130084921-81db4e1f | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T08:49:21.216Z | HASH_OK |
| UAP-EV-20261130084926-d184d1d3 | task_step | step:test_idempotency | 0 | 2026-11-30T08:49:26.258Z | HASH_OK |
| UAP-EV-20261130084930-04e16e7b | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T08:49:30.984Z | HASH_OK |
| UAP-EV-20261130084935-680b50dc | task_step | step:test_concurrency | 0 | 2026-11-30T08:49:35.249Z | HASH_OK |
| UAP-EV-20261130084939-9abd94b9 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T08:49:39.846Z | HASH_OK |
| UAP-EV-20261130084943-a18ea5a7 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T08:49:43.822Z | HASH_OK |
| UAP-EV-20261130084947-10db6e48 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T08:49:47.731Z | HASH_OK |
| UAP-EV-20261130084951-1f00ffa0 | task_step | step:test_failure_recovery | 0 | 2026-11-30T08:49:51.765Z | HASH_OK |
| UAP-EV-20261130084955-0c5d5956 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T08:49:55.859Z | HASH_OK |
| UAP-EV-20261130085000-9d446782 | task_step | step:verify_reconciliation | 0 | 2026-11-30T08:50:00.107Z | HASH_OK |
| UAP-EV-20261130085004-be04a12c | task_result | uap task run UAP-TASK-20261130084858-e4c04037 | 0 | 2026-11-30T08:50:04.947Z | HASH_OK |
| UAP-EV-20261130085240-5851eafa | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T08:52:40.551Z | HASH_OK |
| UAP-EV-20261130085243-763c603f | cli_command | uap test --all | 0 | 2026-11-30T08:52:43.762Z | HASH_OK |
| UAP-EV-20261130085326-ea62115d | cli_command | uap status | 0 | 2026-11-30T08:53:26.926Z | HASH_OK |
| UAP-EV-20261130090131-b440089c | cli_command | uap status | 0 | 2026-11-30T09:01:31.046Z | HASH_OK |
| UAP-EV-20261130101637-be655454 | cli_command | uap status | 0 | 2026-11-30T10:16:37.507Z | HASH_OK |
| UAP-EV-20261130102538-a364f751 | cli_command | uap status | 0 | 2026-11-30T10:25:38.312Z | HASH_OK |
| UAP-EV-20261130102539-157ba4ea | task_step | step:__health_step__ | 0 | 2026-11-30T10:25:39.191Z | HASH_OK |
| UAP-EV-20261130102540-279335ab | task_result | uap task run UAP-TASK-HEALTH-20261130102538-63ec36de | 0 | 2026-11-30T10:25:40.074Z | HASH_OK |
| UAP-EV-20261130102541-a06bfa4e | task_step | step:probe.step1 | 0 | 2026-11-30T10:25:41.749Z | HASH_OK |
| UAP-EV-20261130102542-49bf964e | recovery | uap task resume UAP-TASK-INTERRUPT-20261130102541-89fd6911 | 0 | 2026-11-30T10:25:42.440Z | HASH_OK |
| UAP-EV-20261130102543-86ebad57 | task_step | step:probe.step3 | 0 | 2026-11-30T10:25:43.490Z | HASH_OK |
| UAP-EV-20261130102543-fa042022 | task_step | step:probe.step2 | 0 | 2026-11-30T10:25:43.053Z | HASH_OK |
| UAP-EV-20261130102544-253bbc97 | task_result | uap task run UAP-TASK-INTERRUPT-20261130102541-89fd6911 | 0 | 2026-11-30T10:25:44.314Z | HASH_OK |
| UAP-EV-20261130102544-8f67c432 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130102541-89fd6911 | 0 | 2026-11-30T10:25:44.931Z | HASH_OK |
| UAP-EV-20261130102545-02593fdf | runtime_start | uap doctor | 0 | 2026-11-30T10:25:45.725Z | HASH_OK |
| UAP-EV-20261130102545-1d30437b | health_probe | evidence-engine.health() | 0 | 2026-11-30T10:25:45.207Z | HASH_OK |
| UAP-EV-20261130102546-059c96ef | task_step | step:probe.step1 | 0 | 2026-11-30T10:25:46.515Z | HASH_OK |
| UAP-EV-20261130102547-7f6529fc | task_step | step:probe.step2 | 0 | 2026-11-30T10:25:47.793Z | HASH_OK |
| UAP-EV-20261130102547-eb95d25f | recovery | uap task resume UAP-TASK-INTERRUPT-20261130102546-eea6d384 | 0 | 2026-11-30T10:25:47.180Z | HASH_OK |
| UAP-EV-20261130102548-28d2ffb7 | task_step | step:probe.step3 | 0 | 2026-11-30T10:25:48.231Z | HASH_OK |
| UAP-EV-20261130102549-3252e6b1 | task_result | uap task run UAP-TASK-INTERRUPT-20261130102546-eea6d384 | 0 | 2026-11-30T10:25:49.201Z | HASH_OK |
| UAP-EV-20261130102549-c038b564 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130102546-eea6d384 | 0 | 2026-11-30T10:25:49.837Z | HASH_OK |
| UAP-EV-20261130102550-a34ff673 | cli_command | uap doctor | 0 | 2026-11-30T10:25:50.326Z | HASH_OK |
| UAP-EV-20261130141122-0e314030 | cli_command | uap status | 0 | 2026-11-30T14:11:22.850Z | HASH_OK |
| UAP-EV-20261130141806-53527cbd | cli_command | uap status | 0 | 2026-11-30T14:18:06.050Z | HASH_OK |
| UAP-EV-20261130142125-ea7bb0b9 | task_step | step:__health_step__ | 0 | 2026-11-30T14:21:25.642Z | HASH_OK |
| UAP-EV-20261130142126-4f7a51e9 | task_result | uap task run UAP-TASK-HEALTH-20261130142125-721e50cf | 0 | 2026-11-30T14:21:26.374Z | HASH_OK |
| UAP-EV-20261130142127-9d6d8dfb | task_step | step:probe.step1 | 0 | 2026-11-30T14:21:27.856Z | HASH_OK |
| UAP-EV-20261130142128-06a0d95a | recovery | uap task resume UAP-TASK-INTERRUPT-20261130142127-9d1691f7 | 0 | 2026-11-30T14:21:28.415Z | HASH_OK |
| UAP-EV-20261130142128-1b2fb901 | task_step | step:probe.step2 | 0 | 2026-11-30T14:21:28.930Z | HASH_OK |
| UAP-EV-20261130142129-169cae12 | task_step | step:probe.step3 | 0 | 2026-11-30T14:21:29.250Z | HASH_OK |
| UAP-EV-20261130142129-90f6026a | task_result | uap task run UAP-TASK-INTERRUPT-20261130142127-9d1691f7 | 0 | 2026-11-30T14:21:29.921Z | HASH_OK |
| UAP-EV-20261130142130-9d8f4bd9 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130142127-9d1691f7 | 0 | 2026-11-30T14:21:30.433Z | HASH_OK |
| UAP-EV-20261130142130-b40bca88 | health_probe | evidence-engine.health() | 0 | 2026-11-30T14:21:30.602Z | HASH_OK |
| UAP-EV-20261130142131-e68d8e14 | task_step | step:probe.step1 | 0 | 2026-11-30T14:21:31.850Z | HASH_OK |
| UAP-EV-20261130142132-a87006f6 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130142131-d3ab5a76 | 0 | 2026-11-30T14:21:32.406Z | HASH_OK |
| UAP-EV-20261130142132-f9cd7487 | task_step | step:probe.step2 | 0 | 2026-11-30T14:21:32.882Z | HASH_OK |
| UAP-EV-20261130142133-087e9d7a | task_step | step:probe.step3 | 0 | 2026-11-30T14:21:33.254Z | HASH_OK |
| UAP-EV-20261130142133-b0e398da | task_result | uap task run UAP-TASK-INTERRUPT-20261130142131-d3ab5a76 | 0 | 2026-11-30T14:21:33.942Z | HASH_OK |
| UAP-EV-20261130142134-aa1ad696 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130142131-d3ab5a76 | 0 | 2026-11-30T14:21:34.420Z | HASH_OK |
| UAP-EV-20261130142135-28c04f6b | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T14:21:35.022Z | HASH_OK |
| UAP-EV-20261130142135-7c62920d | task_result | uap task run UAP-TASK-TEST-20261130142134-001ec06e | 0 | 2026-11-30T14:21:35.696Z | HASH_OK |
| UAP-EV-20261130142136-2e84534f | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T14:21:36.499Z | HASH_OK |
| UAP-EV-20261130142137-a5b7dc0d | task_result | uap task run UAP-TASK-TEST-20261130142136-aad02d21 | 1 | 2026-11-30T14:21:37.156Z | HASH_OK |
| UAP-EV-20261130142138-14318b10 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T14:21:38.354Z | HASH_OK |
| UAP-EV-20261130142138-3024055a | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T14:21:38.852Z | HASH_OK |
| UAP-EV-20261130142138-552023d5 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T14:21:38.523Z | HASH_OK |
| UAP-EV-20261130142139-5707a3c0 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T14:21:39.500Z | HASH_OK |
| UAP-EV-20261130142139-6adea28d | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T14:21:39.838Z | HASH_OK |
| UAP-EV-20261130142139-7be0a519 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T14:21:39.018Z | HASH_OK |
| UAP-EV-20261130142139-fba397cb | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T14:21:39.336Z | HASH_OK |
| UAP-EV-20261130142140-25220f6c | task_step | step:test_idempotency | 0 | 2026-11-30T14:21:40.004Z | HASH_OK |
| UAP-EV-20261130142140-3efb304d | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T14:21:40.819Z | HASH_OK |
| UAP-EV-20261130142140-a80e5623 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T14:21:40.336Z | HASH_OK |
| UAP-EV-20261130142140-d98822cc | task_step | step:test_concurrency | 0 | 2026-11-30T14:21:40.499Z | HASH_OK |
| UAP-EV-20261130142140-dce3b5ae | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T14:21:40.983Z | HASH_OK |
| UAP-EV-20261130142141-13541d22 | task_step | step:test_failure_recovery | 0 | 2026-11-30T14:21:41.496Z | HASH_OK |
| UAP-EV-20261130142141-1875d2ab | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T14:21:41.331Z | HASH_OK |
| UAP-EV-20261130142141-ee82c0ad | task_step | step:verify_reconciliation | 0 | 2026-11-30T14:21:41.978Z | HASH_OK |
| UAP-EV-20261130142141-fd6de27a | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T14:21:41.815Z | HASH_OK |
| UAP-EV-20261130142142-a6214354 | task_result | uap task run UAP-TASK-20261130142137-20987261 | 0 | 2026-11-30T14:21:42.665Z | HASH_OK |
| UAP-EV-20261130142143-b484aaeb | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 1 | 2026-11-30T14:21:43.671Z | HASH_OK |
| UAP-EV-20261130142144-32400f4b | cli_command | uap test | 1 | 2026-11-30T14:21:44.131Z | HASH_OK |
| UAP-EV-20261130142556-1e467622 | task_step | step:__health_step__ | 0 | 2026-11-30T14:25:56.059Z | HASH_OK |
| UAP-EV-20261130142558-23535788 | task_result | uap task run UAP-TASK-HEALTH-20261130142555-c08593a1 | 0 | 2026-11-30T14:25:58.128Z | HASH_OK |
| UAP-EV-20261130142600-d822b639 | task_step | step:probe.step1 | 0 | 2026-11-30T14:26:00.352Z | HASH_OK |
| UAP-EV-20261130142601-438d756b | recovery | uap task resume UAP-TASK-INTERRUPT-20261130142559-4b008627 | 0 | 2026-11-30T14:26:01.186Z | HASH_OK |
| UAP-EV-20261130142601-9172116e | task_step | step:probe.step2 | 0 | 2026-11-30T14:26:01.908Z | HASH_OK |
| UAP-EV-20261130142602-13f316f2 | task_step | step:probe.step3 | 0 | 2026-11-30T14:26:02.500Z | HASH_OK |
| UAP-EV-20261130142603-45016287 | task_result | uap task run UAP-TASK-INTERRUPT-20261130142559-4b008627 | 0 | 2026-11-30T14:26:03.784Z | HASH_OK |
| UAP-EV-20261130142604-175e60d7 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130142559-4b008627 | 0 | 2026-11-30T14:26:04.721Z | HASH_OK |
| UAP-EV-20261130142605-21ed4454 | health_probe | evidence-engine.health() | 0 | 2026-11-30T14:26:05.024Z | HASH_OK |
| UAP-EV-20261130142606-779d12be | task_step | step:probe.step1 | 0 | 2026-11-30T14:26:06.693Z | HASH_OK |
| UAP-EV-20261130142607-f511eede | recovery | uap task resume UAP-TASK-INTERRUPT-20261130142606-d7bafe0f | 0 | 2026-11-30T14:26:07.486Z | HASH_OK |
| UAP-EV-20261130142608-4fd3731b | task_step | step:probe.step2 | 0 | 2026-11-30T14:26:08.172Z | HASH_OK |
| UAP-EV-20261130142608-a3733778 | task_step | step:probe.step3 | 0 | 2026-11-30T14:26:08.638Z | HASH_OK |
| UAP-EV-20261130142609-e6f76a19 | task_result | uap task run UAP-TASK-INTERRUPT-20261130142606-d7bafe0f | 0 | 2026-11-30T14:26:09.585Z | HASH_OK |
| UAP-EV-20261130142610-585ae100 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130142606-d7bafe0f | 0 | 2026-11-30T14:26:10.262Z | HASH_OK |
| UAP-EV-20261130142611-93f2bc83 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T14:26:11.167Z | HASH_OK |
| UAP-EV-20261130142612-f860328c | task_result | uap task run UAP-TASK-TEST-20261130142610-d5a4ed1b | 0 | 2026-11-30T14:26:12.133Z | HASH_OK |
| UAP-EV-20261130142613-6dca5d6d | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T14:26:13.354Z | HASH_OK |
| UAP-EV-20261130142614-cdf937c0 | task_result | uap task run UAP-TASK-TEST-20261130142612-d4f77feb | 1 | 2026-11-30T14:26:14.424Z | HASH_OK |
| UAP-EV-20261130142616-08722f1c | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T14:26:16.323Z | HASH_OK |
| UAP-EV-20261130142616-b23d4b66 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T14:26:16.599Z | HASH_OK |
| UAP-EV-20261130142617-73f18d66 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T14:26:17.111Z | HASH_OK |
| UAP-EV-20261130142617-7880e1d6 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T14:26:17.873Z | HASH_OK |
| UAP-EV-20261130142617-ae0ba457 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T14:26:17.372Z | HASH_OK |
| UAP-EV-20261130142618-315a6c65 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T14:26:18.140Z | HASH_OK |
| UAP-EV-20261130142618-4ccf9560 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T14:26:18.649Z | HASH_OK |
| UAP-EV-20261130142618-c152bbda | task_step | step:test_idempotency | 0 | 2026-11-30T14:26:18.913Z | HASH_OK |
| UAP-EV-20261130142619-620283e8 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T14:26:19.427Z | HASH_OK |
| UAP-EV-20261130142619-a6ab76c9 | task_step | step:test_concurrency | 0 | 2026-11-30T14:26:19.693Z | HASH_OK |
| UAP-EV-20261130142620-512dc617 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T14:26:20.983Z | HASH_OK |
| UAP-EV-20261130142620-bf97b40a | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T14:26:20.471Z | HASH_OK |
| UAP-EV-20261130142620-cb8229c5 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T14:26:20.215Z | HASH_OK |
| UAP-EV-20261130142621-2c07b267 | task_step | step:test_failure_recovery | 0 | 2026-11-30T14:26:21.249Z | HASH_OK |
| UAP-EV-20261130142621-3b8a7978 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T14:26:21.756Z | HASH_OK |
| UAP-EV-20261130142622-f3297079 | task_result | uap task run UAP-TASK-20261130142615-46a36417 | 0 | 2026-11-30T14:26:22.987Z | HASH_OK |
| UAP-EV-20261130142622-f4c8d6a9 | task_step | step:verify_reconciliation | 0 | 2026-11-30T14:26:22.012Z | HASH_OK |
| UAP-EV-20261130142624-1be34db4 | cli_command | uap test | 1 | 2026-11-30T14:26:24.413Z | HASH_OK |
| UAP-EV-20261130142624-56f12634 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 1 | 2026-11-30T14:26:24.064Z | HASH_OK |
| UAP-EV-20261130142727-6ae2f769 | task_step | step:__health_step__ | 0 | 2026-11-30T14:27:27.718Z | HASH_OK |
| UAP-EV-20261130142729-df37ba56 | task_result | uap task run UAP-TASK-HEALTH-20261130142726-40dc4267 | 0 | 2026-11-30T14:27:29.795Z | HASH_OK |
| UAP-EV-20261130142732-9fd5fe70 | task_step | step:probe.step1 | 0 | 2026-11-30T14:27:32.264Z | HASH_OK |
| UAP-EV-20261130142733-1fa4ac06 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130142731-14afd448 | 0 | 2026-11-30T14:27:33.198Z | HASH_OK |
| UAP-EV-20261130142733-74141abd | task_step | step:probe.step2 | 0 | 2026-11-30T14:27:33.988Z | HASH_OK |
| UAP-EV-20261130142734-25a95f21 | task_step | step:probe.step3 | 0 | 2026-11-30T14:27:34.515Z | HASH_OK |
| UAP-EV-20261130142735-80e2c721 | task_result | uap task run UAP-TASK-INTERRUPT-20261130142731-14afd448 | 0 | 2026-11-30T14:27:35.575Z | HASH_OK |
| UAP-EV-20261130142736-2bdea681 | health_probe | evidence-engine.health() | 0 | 2026-11-30T14:27:36.708Z | HASH_OK |
| UAP-EV-20261130142736-5951cde3 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130142731-14afd448 | 0 | 2026-11-30T14:27:36.363Z | HASH_OK |
| UAP-EV-20261130142738-875989c2 | task_step | step:probe.step1 | 0 | 2026-11-30T14:27:38.849Z | HASH_OK |
| UAP-EV-20261130142739-2eb3bdd3 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130142738-2fff5697 | 0 | 2026-11-30T14:27:39.806Z | HASH_OK |
| UAP-EV-20261130142740-93b150c4 | task_step | step:probe.step2 | 0 | 2026-11-30T14:27:40.692Z | HASH_OK |
| UAP-EV-20261130142741-6cf618f1 | task_step | step:probe.step3 | 0 | 2026-11-30T14:27:41.313Z | HASH_OK |
| UAP-EV-20261130142742-acc0b0da | task_result | uap task run UAP-TASK-INTERRUPT-20261130142738-2fff5697 | 0 | 2026-11-30T14:27:42.435Z | HASH_OK |
| UAP-EV-20261130142743-488cf3c4 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130142738-2fff5697 | 0 | 2026-11-30T14:27:43.242Z | HASH_OK |
| UAP-EV-20261130142744-c999fc4b | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T14:27:44.265Z | HASH_OK |
| UAP-EV-20261130142745-fa76eae4 | task_result | uap task run UAP-TASK-TEST-20261130142743-66c48383 | 0 | 2026-11-30T14:27:45.375Z | HASH_OK |
| UAP-EV-20261130142746-0d4dc1d5 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T14:27:46.683Z | HASH_OK |
| UAP-EV-20261130142747-7fa7d472 | task_result | uap task run UAP-TASK-TEST-20261130142746-cc53bfbe | 1 | 2026-11-30T14:27:47.801Z | HASH_OK |
| UAP-EV-20261130142749-b8c6cd58 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T14:27:49.225Z | HASH_OK |
| UAP-EV-20261130142750-91305d7e | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T14:27:50.495Z | HASH_OK |
| UAP-EV-20261130142750-a624d6c1 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T14:27:50.206Z | HASH_OK |
| UAP-EV-20261130142751-890d8925 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T14:27:51.915Z | HASH_OK |
| UAP-EV-20261130142751-a34579e1 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T14:27:51.368Z | HASH_OK |
| UAP-EV-20261130142751-ad9a7ff2 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T14:27:51.076Z | HASH_OK |
| UAP-EV-20261130142752-be585b8f | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T14:27:52.830Z | HASH_OK |
| UAP-EV-20261130142752-ccea4fad | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T14:27:52.210Z | HASH_OK |
| UAP-EV-20261130142753-6129510d | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T14:27:53.691Z | HASH_OK |
| UAP-EV-20261130142753-970cd254 | task_step | step:test_idempotency | 0 | 2026-11-30T14:27:53.137Z | HASH_OK |
| UAP-EV-20261130142753-f36bbd70 | task_step | step:test_concurrency | 0 | 2026-11-30T14:27:53.967Z | HASH_OK |
| UAP-EV-20261130142754-051bcf57 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T14:27:54.840Z | HASH_OK |
| UAP-EV-20261130142754-1915c20b | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T14:27:54.512Z | HASH_OK |
| UAP-EV-20261130142755-65b44336 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T14:27:55.476Z | HASH_OK |
| UAP-EV-20261130142755-9122af95 | task_step | step:test_failure_recovery | 0 | 2026-11-30T14:27:55.796Z | HASH_OK |
| UAP-EV-20261130142756-4010f527 | task_step | step:verify_reconciliation | 0 | 2026-11-30T14:27:56.698Z | HASH_OK |
| UAP-EV-20261130142756-6be82ab3 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T14:27:56.390Z | HASH_OK |
| UAP-EV-20261130142757-96db3df0 | task_result | uap task run UAP-TASK-20261130142749-e5bd2e65 | 0 | 2026-11-30T14:27:57.830Z | HASH_OK |
| UAP-EV-20261130142759-ef3144dd | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-11-30T14:27:59.064Z | HASH_OK |
| UAP-EV-20261130142759-faf8d5d4 | cli_command | uap test | 0 | 2026-11-30T14:27:59.421Z | HASH_OK |
| UAP-EV-20261130142801-4eb28f9f | task_step | step:__health_step__ | 0 | 2026-11-30T14:28:01.057Z | HASH_OK |
| UAP-EV-20261130142802-733bc463 | task_result | uap task run UAP-TASK-HEALTH-20261130142800-af6f9dac | 0 | 2026-11-30T14:28:02.307Z | HASH_OK |
| UAP-EV-20261130142804-5b80af33 | task_step | step:probe.step1 | 0 | 2026-11-30T14:28:04.864Z | HASH_OK |
| UAP-EV-20261130142805-97832d1c | recovery | uap task resume UAP-TASK-INTERRUPT-20261130142804-5cbbf40d | 0 | 2026-11-30T14:28:05.828Z | HASH_OK |
| UAP-EV-20261130142806-01eab7c0 | task_step | step:probe.step2 | 0 | 2026-11-30T14:28:06.693Z | HASH_OK |
| UAP-EV-20261130142807-56228305 | task_step | step:probe.step3 | 0 | 2026-11-30T14:28:07.225Z | HASH_OK |
| UAP-EV-20261130142808-983fa754 | task_result | uap task run UAP-TASK-INTERRUPT-20261130142804-5cbbf40d | 0 | 2026-11-30T14:28:08.230Z | HASH_OK |
| UAP-EV-20261130142809-11d8efe8 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130142804-5cbbf40d | 0 | 2026-11-30T14:28:09.063Z | HASH_OK |
| UAP-EV-20261130142809-ec4dc3cd | health_probe | evidence-engine.health() | 0 | 2026-11-30T14:28:09.384Z | HASH_OK |
| UAP-EV-20261130142811-8631bb9d | task_step | step:probe.step1 | 0 | 2026-11-30T14:28:11.576Z | HASH_OK |
| UAP-EV-20261130142812-328df006 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130142810-998e5933 | 0 | 2026-11-30T14:28:12.470Z | HASH_OK |
| UAP-EV-20261130142813-1dd71610 | task_step | step:probe.step3 | 0 | 2026-11-30T14:28:13.876Z | HASH_OK |
| UAP-EV-20261130142813-a612464c | task_step | step:probe.step2 | 0 | 2026-11-30T14:28:13.309Z | HASH_OK |
| UAP-EV-20261130142815-1e779755 | task_result | uap task run UAP-TASK-INTERRUPT-20261130142810-998e5933 | 0 | 2026-11-30T14:28:15.048Z | HASH_OK |
| UAP-EV-20261130142815-416bf6d5 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130142810-998e5933 | 0 | 2026-11-30T14:28:15.817Z | HASH_OK |
| UAP-EV-20261130142816-b7d9831f | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T14:28:16.806Z | HASH_OK |
| UAP-EV-20261130142817-d6a03bb4 | task_result | uap task run UAP-TASK-TEST-20261130142816-d31a8af2 | 0 | 2026-11-30T14:28:17.905Z | HASH_OK |
| UAP-EV-20261130142819-b713ac88 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T14:28:19.225Z | HASH_OK |
| UAP-EV-20261130142820-fb240c37 | task_result | uap task run UAP-TASK-TEST-20261130142818-f105958f | 1 | 2026-11-30T14:28:20.306Z | HASH_OK |
| UAP-EV-20261130142821-97996121 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T14:28:21.731Z | HASH_OK |
| UAP-EV-20261130142822-ceea5d23 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T14:28:22.880Z | HASH_OK |
| UAP-EV-20261130142823-1b4af0ee | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T14:28:23.293Z | HASH_OK |
| UAP-EV-20261130142823-5f8cd19f | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T14:28:23.988Z | HASH_OK |
| UAP-EV-20261130142824-1440410d | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T14:28:24.379Z | HASH_OK |
| UAP-EV-20261130142825-234d2e69 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T14:28:25.019Z | HASH_OK |
| UAP-EV-20261130142825-3e1f8077 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T14:28:25.891Z | HASH_OK |
| UAP-EV-20261130142825-8b98d597 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T14:28:25.320Z | HASH_OK |
| UAP-EV-20261130142826-15d6362e | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T14:28:26.747Z | HASH_OK |
| UAP-EV-20261130142826-5b41eb37 | task_step | step:test_idempotency | 0 | 2026-11-30T14:28:26.186Z | HASH_OK |
| UAP-EV-20261130142827-1d01f4e6 | task_step | step:test_concurrency | 0 | 2026-11-30T14:28:27.032Z | HASH_OK |
| UAP-EV-20261130142827-2428b70e | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T14:28:27.861Z | HASH_OK |
| UAP-EV-20261130142827-5a025dcf | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T14:28:27.587Z | HASH_OK |
| UAP-EV-20261130142828-2c6fcc84 | task_step | step:test_failure_recovery | 0 | 2026-11-30T14:28:28.672Z | HASH_OK |
| UAP-EV-20261130142828-d31209ab | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T14:28:28.391Z | HASH_OK |
| UAP-EV-20261130142829-082504da | task_step | step:verify_reconciliation | 0 | 2026-11-30T14:28:29.558Z | HASH_OK |
| UAP-EV-20261130142829-88b1d910 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T14:28:29.256Z | HASH_OK |
| UAP-EV-20261130142830-3b2528cb | task_result | uap task run UAP-TASK-20261130142822-275ab255 | 0 | 2026-11-30T14:28:30.628Z | HASH_OK |
| UAP-EV-20261130142831-7ccfc053 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-11-30T14:28:31.764Z | HASH_OK |
| UAP-EV-20261130142832-df19f9d0 | cli_command | uap test | 0 | 2026-11-30T14:28:32.130Z | HASH_OK |
| UAP-EV-20261130142906-978d2376 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T14:29:06.859Z | HASH_OK |
| UAP-EV-20261130142906-f799ec91 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T14:29:06.142Z | HASH_OK |
| UAP-EV-20261130142907-62062602 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T14:29:07.288Z | HASH_OK |
| UAP-EV-20261130142908-1604e736 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T14:29:08.561Z | HASH_OK |
| UAP-EV-20261130142908-f66f0c81 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T14:29:08.910Z | HASH_OK |
| UAP-EV-20261130142909-0a5fae4b | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T14:29:09.553Z | HASH_OK |
| UAP-EV-20261130142909-72f84f67 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T14:29:09.852Z | HASH_OK |
| UAP-EV-20261130142909-a44036ca | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T14:29:09.238Z | HASH_OK |
| UAP-EV-20261130142910-a68223ff | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T14:29:10.155Z | HASH_OK |
| UAP-EV-20261130142910-a950c6f0 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T14:29:10.768Z | HASH_OK |
| UAP-EV-20261130142910-f1d765e9 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T14:29:10.477Z | HASH_OK |
| UAP-EV-20261130142911-276cae89 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T14:29:11.618Z | HASH_OK |
| UAP-EV-20261130142911-7bcdd330 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T14:29:11.325Z | HASH_OK |
| UAP-EV-20261130142912-9ae38057 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T14:29:12.056Z | HASH_OK |
| UAP-EV-20261130142913-4b71ff0c | validator_result | uap validate development.coding_compliance | 1 | 2026-11-30T14:29:13.857Z | HASH_OK |
| UAP-EV-20261130142914-d78e90b9 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T14:29:14.286Z | HASH_OK |
| UAP-EV-20261130142922-91803b0a | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T14:29:22.763Z | HASH_OK |
| UAP-EV-20261130142922-cded8e0c | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T14:29:22.296Z | HASH_OK |
| UAP-EV-20261130142923-4202709d | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T14:29:23.992Z | HASH_OK |
| UAP-EV-20261130142923-8a171038 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T14:29:23.084Z | HASH_OK |
| UAP-EV-20261130142923-b95d8da3 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T14:29:23.525Z | HASH_OK |
| UAP-EV-20261130142924-361ad9e6 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T14:29:24.946Z | HASH_OK |
| UAP-EV-20261130142924-8845e925 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T14:29:24.317Z | HASH_OK |
| UAP-EV-20261130142924-a2d957d0 | validator_result | uap validate quality.qe_deep_test_integrity | 1 | 2026-11-30T14:29:24.639Z | HASH_OK |
| UAP-EV-20261130142925-6e93ab8e | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T14:29:25.635Z | HASH_OK |
| UAP-EV-20261130142925-b6aadc9a | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T14:29:25.956Z | HASH_OK |
| UAP-EV-20261130142927-8e31fc75 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T14:29:27.259Z | HASH_OK |
| UAP-EV-20261130142927-b2c33ae5 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T14:29:27.789Z | HASH_OK |
| UAP-EV-20261130143054-2a53861e | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T14:30:54.908Z | HASH_OK |
| UAP-EV-20261130143055-539aa78e | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T14:30:55.430Z | HASH_OK |
| UAP-EV-20261130143055-6e0f5131 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T14:30:55.738Z | HASH_OK |
| UAP-EV-20261130143109-621c32b2 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T14:31:09.828Z | HASH_OK |
| UAP-EV-20261130143111-230be109 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T14:31:11.294Z | HASH_OK |
| UAP-EV-20261130143111-d2af4d70 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T14:31:11.634Z | HASH_OK |
| UAP-EV-20261130143112-77040d31 | cli_command | uap validate --all | 1 | 2026-11-30T14:31:12.730Z | HASH_OK |
| UAP-EV-20261130143112-f9a5cf49 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T14:31:12.104Z | HASH_OK |
| UAP-EV-20261130143245-344239dd | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T14:32:45.703Z | HASH_OK |
| UAP-EV-20261130143246-176cae1b | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T14:32:46.154Z | HASH_OK |
| UAP-EV-20261130143246-c6f66d90 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T14:32:46.417Z | HASH_OK |
| UAP-EV-20261130143247-5b5b8279 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T14:32:47.199Z | HASH_OK |
| UAP-EV-20261130143247-c4e9c0eb | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T14:32:47.403Z | HASH_OK |
| UAP-EV-20261130143247-ccfd4195 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T14:32:47.794Z | HASH_OK |
| UAP-EV-20261130143247-d970815d | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T14:32:47.602Z | HASH_OK |
| UAP-EV-20261130143247-dfdd0782 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T14:32:47.980Z | HASH_OK |
| UAP-EV-20261130143248-0e326e3f | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T14:32:48.359Z | HASH_OK |
| UAP-EV-20261130143248-69d6ae52 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T14:32:48.169Z | HASH_OK |
| UAP-EV-20261130143248-88273947 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T14:32:48.546Z | HASH_OK |
| UAP-EV-20261130143248-ecf069d1 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T14:32:48.893Z | HASH_OK |
| UAP-EV-20261130143249-5c1e7cb8 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T14:32:49.338Z | HASH_OK |
| UAP-EV-20261130143249-5fe51f50 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T14:32:49.078Z | HASH_OK |
| UAP-EV-20261130143250-8f0be473 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T14:32:50.404Z | HASH_OK |
| UAP-EV-20261130143250-f3391742 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T14:32:50.671Z | HASH_OK |
| UAP-EV-20261130143255-4f57218b | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T14:32:55.984Z | HASH_OK |
| UAP-EV-20261130143255-8ae76269 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T14:32:55.499Z | HASH_OK |
| UAP-EV-20261130143255-920ce0a1 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T14:32:55.796Z | HASH_OK |
| UAP-EV-20261130143256-0ba43295 | validator_result | uap validate quality.qe_deep_test_integrity | 1 | 2026-11-30T14:32:56.931Z | HASH_OK |
| UAP-EV-20261130143256-1c44ba26 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T14:32:56.539Z | HASH_OK |
| UAP-EV-20261130143256-98fbb139 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T14:32:56.264Z | HASH_OK |
| UAP-EV-20261130143256-c8288bda | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T14:32:56.737Z | HASH_OK |
| UAP-EV-20261130143257-dc191d38 | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T14:32:57.122Z | HASH_OK |
| UAP-EV-20261130143257-e2b0c501 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T14:32:57.730Z | HASH_OK |
| UAP-EV-20261130143257-f5b60c56 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T14:32:57.539Z | HASH_OK |
| UAP-EV-20261130143258-9f9900da | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T14:32:58.497Z | HASH_OK |
| UAP-EV-20261130143258-ff17562f | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T14:32:58.823Z | HASH_OK |
| UAP-EV-20261130143426-a801cd85 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T14:34:26.791Z | HASH_OK |
| UAP-EV-20261130143427-1f789ac9 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T14:34:27.820Z | HASH_OK |
| UAP-EV-20261130143427-bcf1054f | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T14:34:27.606Z | HASH_OK |
| UAP-EV-20261130143435-3dcf5896 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T14:34:35.994Z | HASH_OK |
| UAP-EV-20261130143435-99617c64 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T14:34:35.117Z | HASH_OK |
| UAP-EV-20261130143436-0f32fc71 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T14:34:36.207Z | HASH_OK |
| UAP-EV-20261130143436-24813455 | cli_command | uap validate --all | 1 | 2026-11-30T14:34:36.837Z | HASH_OK |
| UAP-EV-20261130143436-f4a514f6 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T14:34:36.470Z | HASH_OK |
| UAP-EV-20261130144637-75980cf1 | cli_command | uap status | 0 | 2026-11-30T14:46:37.613Z | HASH_OK |
| UAP-EV-20261130144914-8bc08393 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T14:49:14.500Z | HASH_OK |
| UAP-EV-20261130144915-1d0dc38b | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T14:49:15.551Z | HASH_OK |
| UAP-EV-20261130144916-2aa38f7d | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T14:49:16.249Z | HASH_OK |
| UAP-EV-20261130144917-a720e7a8 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T14:49:17.903Z | HASH_OK |
| UAP-EV-20261130144918-d53e5855 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T14:49:18.749Z | HASH_OK |
| UAP-EV-20261130144918-e721587d | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T14:49:18.333Z | HASH_OK |
| UAP-EV-20261130144919-994dfca6 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T14:49:19.587Z | HASH_OK |
| UAP-EV-20261130144919-bcaa3b56 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T14:49:19.177Z | HASH_OK |
| UAP-EV-20261130144920-819c2d6b | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T14:49:20.020Z | HASH_OK |
| UAP-EV-20261130144920-b874e9b2 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T14:49:20.816Z | HASH_OK |
| UAP-EV-20261130144920-ed63ca12 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T14:49:20.437Z | HASH_OK |
| UAP-EV-20261130144921-aab401ad | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T14:49:21.536Z | HASH_OK |
| UAP-EV-20261130144921-f2dcf41e | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T14:49:21.942Z | HASH_OK |
| UAP-EV-20261130144922-3e417a44 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T14:49:22.548Z | HASH_OK |
| UAP-EV-20261130144924-c3012831 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T14:49:24.861Z | HASH_OK |
| UAP-EV-20261130144924-d13deace | cli_command | uap status | 0 | 2026-11-30T14:49:24.451Z | HASH_OK |
| UAP-EV-20261130144925-528b373d | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T14:49:25.441Z | HASH_OK |
| UAP-EV-20261130144935-4e44ead1 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T14:49:35.614Z | HASH_OK |
| UAP-EV-20261130144936-3045196a | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T14:49:36.364Z | HASH_OK |
| UAP-EV-20261130144936-dd77019b | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T14:49:36.795Z | HASH_OK |
| UAP-EV-20261130144937-b9d1700e | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T14:49:37.375Z | HASH_OK |
| UAP-EV-20261130144938-cf8c576a | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T14:49:38.162Z | HASH_OK |
| UAP-EV-20261130144938-e5644752 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T14:49:38.731Z | HASH_OK |
| UAP-EV-20261130144939-5eedc9f6 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T14:49:39.249Z | HASH_OK |
| UAP-EV-20261130144939-f71986c3 | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T14:49:39.826Z | HASH_OK |
| UAP-EV-20261130144940-a47dc983 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T14:49:40.883Z | HASH_OK |
| UAP-EV-20261130144941-f74d6ee4 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T14:49:41.360Z | HASH_OK |
| UAP-EV-20261130144943-46070ef3 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T14:49:43.124Z | HASH_OK |
| UAP-EV-20261130144943-91d2e282 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T14:49:43.842Z | HASH_OK |
| UAP-EV-20261130145114-2ef134d7 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T14:51:14.800Z | HASH_OK |
| UAP-EV-20261130145115-29a7c698 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T14:51:15.833Z | HASH_OK |
| UAP-EV-20261130145115-34286cca | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T14:51:15.402Z | HASH_OK |
| UAP-EV-20261130145133-7a1dbe04 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T14:51:33.445Z | HASH_OK |
| UAP-EV-20261130145135-349c0a8a | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T14:51:35.383Z | HASH_OK |
| UAP-EV-20261130145135-647acf15 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T14:51:35.817Z | HASH_OK |
| UAP-EV-20261130145136-8620bf86 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T14:51:36.405Z | HASH_OK |
| UAP-EV-20261130145137-bc68be21 | cli_command | uap validate --all | 2 | 2026-11-30T14:51:37.261Z | HASH_OK |
| UAP-EV-20261130145249-d2e9e9ef | cli_command | uap status | 0 | 2026-11-30T14:52:49.441Z | HASH_OK |
| UAP-EV-20261130152455-77061a6c | task_step | step:__health_step__ | 0 | 2026-11-30T15:24:55.243Z | HASH_OK |
| UAP-EV-20261130152456-86840460 | task_result | uap task run UAP-TASK-HEALTH-20261130152454-0f03694f | 0 | 2026-11-30T15:24:56.493Z | HASH_OK |
| UAP-EV-20261130152458-0de84b04 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130152457-8f9f00d1 | 0 | 2026-11-30T15:24:58.592Z | HASH_OK |
| UAP-EV-20261130152458-de9e232d | task_step | step:probe.step1 | 0 | 2026-11-30T15:24:58.014Z | HASH_OK |
| UAP-EV-20261130152459-451edbe6 | task_step | step:probe.step3 | 0 | 2026-11-30T15:24:59.479Z | HASH_OK |
| UAP-EV-20261130152459-ad23d68e | task_step | step:probe.step2 | 0 | 2026-11-30T15:24:59.138Z | HASH_OK |
| UAP-EV-20261130152500-78b1c186 | health_probe | evidence-engine.health() | 0 | 2026-11-30T15:25:00.897Z | HASH_OK |
| UAP-EV-20261130152500-d789fb9e | task_result | uap task run UAP-TASK-INTERRUPT-20261130152457-8f9f00d1 | 0 | 2026-11-30T15:25:00.181Z | HASH_OK |
| UAP-EV-20261130152500-e45e3c7a | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130152457-8f9f00d1 | 0 | 2026-11-30T15:25:00.707Z | HASH_OK |
| UAP-EV-20261130152502-566ece09 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130152501-5d168293 | 0 | 2026-11-30T15:25:02.777Z | HASH_OK |
| UAP-EV-20261130152502-9fd3cd2d | task_step | step:probe.step1 | 0 | 2026-11-30T15:25:02.180Z | HASH_OK |
| UAP-EV-20261130152503-78bd4c28 | task_step | step:probe.step3 | 0 | 2026-11-30T15:25:03.632Z | HASH_OK |
| UAP-EV-20261130152503-d10ab873 | task_step | step:probe.step2 | 0 | 2026-11-30T15:25:03.271Z | HASH_OK |
| UAP-EV-20261130152504-4478c9c2 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130152501-5d168293 | 0 | 2026-11-30T15:25:04.831Z | HASH_OK |
| UAP-EV-20261130152504-ce2deb12 | task_result | uap task run UAP-TASK-INTERRUPT-20261130152501-5d168293 | 0 | 2026-11-30T15:25:04.334Z | HASH_OK |
| UAP-EV-20261130152505-d6f2c3d3 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T15:25:05.483Z | HASH_OK |
| UAP-EV-20261130152506-1b7b1131 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T15:25:06.988Z | HASH_OK |
| UAP-EV-20261130152506-f787d1aa | task_result | uap task run UAP-TASK-TEST-20261130152505-eaa9b6e4 | 0 | 2026-11-30T15:25:06.166Z | HASH_OK |
| UAP-EV-20261130152507-f21a8626 | task_result | uap task run UAP-TASK-TEST-20261130152506-cc78dd15 | 1 | 2026-11-30T15:25:07.681Z | HASH_OK |
| UAP-EV-20261130152508-dd5fc613 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T15:25:08.540Z | HASH_OK |
| UAP-EV-20261130152509-02dcc911 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T15:25:09.335Z | HASH_OK |
| UAP-EV-20261130152509-37a16ae5 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T15:25:09.703Z | HASH_OK |
| UAP-EV-20261130152509-58feca1e | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T15:25:09.889Z | HASH_OK |
| UAP-EV-20261130152509-97a2f022 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T15:25:09.146Z | HASH_OK |
| UAP-EV-20261130152510-4113febb | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T15:25:10.425Z | HASH_OK |
| UAP-EV-20261130152510-43f62806 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T15:25:10.240Z | HASH_OK |
| UAP-EV-20261130152510-c0bf92d2 | task_step | step:test_idempotency | 0 | 2026-11-30T15:25:10.977Z | HASH_OK |
| UAP-EV-20261130152510-ee13c8f9 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T15:25:10.792Z | HASH_OK |
| UAP-EV-20261130152511-4882218c | task_step | step:test_concurrency | 0 | 2026-11-30T15:25:11.507Z | HASH_OK |
| UAP-EV-20261130152511-8a76eea6 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T15:25:11.876Z | HASH_OK |
| UAP-EV-20261130152511-e6485ae7 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T15:25:11.325Z | HASH_OK |
| UAP-EV-20261130152512-15ac8d49 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T15:25:12.063Z | HASH_OK |
| UAP-EV-20261130152512-1d4111d8 | task_step | step:test_failure_recovery | 0 | 2026-11-30T15:25:12.597Z | HASH_OK |
| UAP-EV-20261130152512-39052105 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T15:25:12.963Z | HASH_OK |
| UAP-EV-20261130152512-c8d5d00e | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T15:25:12.413Z | HASH_OK |
| UAP-EV-20261130152513-8e13b35d | task_result | uap task run UAP-TASK-20261130152508-a8d5f200 | 0 | 2026-11-30T15:25:13.870Z | HASH_OK |
| UAP-EV-20261130152513-e99d4062 | task_step | step:verify_reconciliation | 0 | 2026-11-30T15:25:13.154Z | HASH_OK |
| UAP-EV-20261130152514-1c198bef | cli_command | uap test | 0 | 2026-11-30T15:25:14.863Z | HASH_OK |
| UAP-EV-20261130152514-ce90d110 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-11-30T15:25:14.634Z | HASH_OK |
| UAP-EV-20261130152542-0d2a5481 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T15:25:42.589Z | HASH_OK |
| UAP-EV-20261130152543-028c8006 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T15:25:43.332Z | HASH_OK |
| UAP-EV-20261130152543-ce877627 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T15:25:43.041Z | HASH_OK |
| UAP-EV-20261130152544-4552a25e | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T15:25:44.826Z | HASH_OK |
| UAP-EV-20261130152544-65b8b059 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T15:25:44.419Z | HASH_OK |
| UAP-EV-20261130152544-ad68f251 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T15:25:44.203Z | HASH_OK |
| UAP-EV-20261130152544-ed304aac | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T15:25:44.625Z | HASH_OK |
| UAP-EV-20261130152545-389adf99 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T15:25:45.021Z | HASH_OK |
| UAP-EV-20261130152545-3bfe65c2 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T15:25:45.216Z | HASH_OK |
| UAP-EV-20261130152545-576f559d | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T15:25:45.626Z | HASH_OK |
| UAP-EV-20261130152545-72b53990 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T15:25:45.974Z | HASH_OK |
| UAP-EV-20261130152545-8ea4702c | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T15:25:45.419Z | HASH_OK |
| UAP-EV-20261130152546-03e0adf6 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T15:25:46.166Z | HASH_OK |
| UAP-EV-20261130152546-2604a672 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T15:25:46.436Z | HASH_OK |
| UAP-EV-20261130152547-1798cb23 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T15:25:47.509Z | HASH_OK |
| UAP-EV-20261130152547-b89e299f | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T15:25:47.781Z | HASH_OK |
| UAP-EV-20261130152553-20786f9c | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T15:25:53.754Z | HASH_OK |
| UAP-EV-20261130152553-9ed79ca5 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T15:25:53.247Z | HASH_OK |
| UAP-EV-20261130152553-a05e6652 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T15:25:53.563Z | HASH_OK |
| UAP-EV-20261130152554-0f51811a | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T15:25:54.620Z | HASH_OK |
| UAP-EV-20261130152554-320b0643 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T15:25:54.811Z | HASH_OK |
| UAP-EV-20261130152554-9e1a65ba | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T15:25:54.305Z | HASH_OK |
| UAP-EV-20261130152554-bcce0533 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T15:25:54.030Z | HASH_OK |
| UAP-EV-20261130152555-16dcbb2a | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T15:25:55.009Z | HASH_OK |
| UAP-EV-20261130152555-d33004f4 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T15:25:55.617Z | HASH_OK |
| UAP-EV-20261130152555-d515029f | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T15:25:55.423Z | HASH_OK |
| UAP-EV-20261130152556-a113a07b | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T15:25:56.344Z | HASH_OK |
| UAP-EV-20261130152556-ec19fb87 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T15:25:56.669Z | HASH_OK |
| UAP-EV-20261130152722-9ab25576 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T15:27:22.890Z | HASH_OK |
| UAP-EV-20261130152723-c3f35781 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T15:27:23.255Z | HASH_OK |
| UAP-EV-20261130152723-cb642934 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T15:27:23.460Z | HASH_OK |
| UAP-EV-20261130152731-6f9fc4b2 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T15:27:31.271Z | HASH_OK |
| UAP-EV-20261130152732-09609b9f | cli_command | uap validate --all | 2 | 2026-11-30T15:27:32.986Z | HASH_OK |
| UAP-EV-20261130152732-6465477d | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T15:27:32.123Z | HASH_OK |
| UAP-EV-20261130152732-78459adb | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T15:27:32.331Z | HASH_OK |
| UAP-EV-20261130152732-c55a23c8 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T15:27:32.599Z | HASH_OK |
| UAP-EV-20261130152933-1219e3dc | cli_command | uap status | 0 | 2026-11-30T15:29:33.616Z | HASH_OK |
| UAP-EV-20261130152939-bc0f5fdd | cli_command | uap status --json | 0 | 2026-11-30T15:29:39.749Z | HASH_OK |
| UAP-EV-20261130152947-3fa56374 | cli_command | uap status --json | 0 | 2026-11-30T15:29:47.314Z | HASH_OK |
| UAP-EV-20261130152952-1aa1536a | cli_command | uap status | 0 | 2026-11-30T15:29:52.571Z | HASH_OK |
| UAP-EV-20261130154705-2f0d6e27 | cli_command | uap status --json | 0 | 2026-11-30T15:47:05.642Z | HASH_OK |
| UAP-EV-20261130164131-1056813b | task_step | step:probe.step1 | 0 | 2026-11-30T16:41:31.003Z | HASH_OK |
| UAP-EV-20261130164132-4a06c08e | task_step | step:probe.step1 | 0 | 2026-11-30T16:41:32.968Z | HASH_OK |
| UAP-EV-20261130164136-f7ba15fb | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:41:36.952Z | HASH_OK |
| UAP-EV-20261130164516-669e5db2 | task_step | step:probe.step1 | 0 | 2026-11-30T16:45:16.483Z | HASH_OK |
| UAP-EV-20261130164517-49e54e26 | task_step | step:probe.step1 | 0 | 2026-11-30T16:45:17.331Z | HASH_OK |
| UAP-EV-20261130164520-1146f00d | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:45:20.965Z | HASH_OK |
| UAP-EV-20261130164723-8428b552 | task_step | step:probe.step1 | 0 | 2026-11-30T16:47:23.049Z | HASH_OK |
| UAP-EV-20261130164723-e6f8dee1 | task_step | step:probe.step1 | 0 | 2026-11-30T16:47:23.942Z | HASH_OK |
| UAP-EV-20261130164727-13d3ac19 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:47:27.870Z | HASH_OK |
| UAP-EV-20261130165002-528aa354 | cli_command | uap build | 0 | 2026-11-30T16:50:02.041Z | HASH_OK |
| UAP-EV-20261130165018-e14c98f7 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T16:50:18.986Z | HASH_OK |
| UAP-EV-20261130165019-6c775498 | real_code_repair_result | — | 0 | 2026-11-30T16:50:19.102Z | HASH_OK |
| UAP-EV-20261130165019-990d996b | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T16:50:19.077Z | HASH_OK |
| UAP-EV-20261130165019-9ae09d1d | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T16:50:19.065Z | HASH_OK |
| UAP-EV-20261130165019-acfbd372 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T16:50:19.053Z | HASH_OK |
| UAP-EV-20261130165019-b81c11c8 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T16:50:19.041Z | HASH_OK |
| UAP-EV-20261130165019-b9ecad4a | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T16:50:19.089Z | HASH_OK |
| UAP-EV-20261130165124-ba220b40 | task_step | step:probe.step1 | 0 | 2026-11-30T16:51:24.499Z | HASH_OK |
| UAP-EV-20261130165125-65e53491 | task_step | step:probe.step1 | 0 | 2026-11-30T16:51:25.311Z | HASH_OK |
| UAP-EV-20261130165128-e92964be | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:51:28.987Z | HASH_OK |
| UAP-EV-20261130165134-6878690f | task_step | step:probe.step1 | 0 | 2026-11-30T16:51:34.900Z | HASH_OK |
| UAP-EV-20261130165135-afa86905 | task_step | step:probe.step1 | 0 | 2026-11-30T16:51:35.764Z | HASH_OK |
| UAP-EV-20261130165139-f289b4e5 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:51:39.331Z | HASH_OK |
| UAP-EV-20261130165144-2f70f964 | task_step | step:probe.step1 | 0 | 2026-11-30T16:51:44.375Z | HASH_OK |
| UAP-EV-20261130165145-fa733aad | task_step | step:probe.step1 | 0 | 2026-11-30T16:51:45.198Z | HASH_OK |
| UAP-EV-20261130165149-40adda4e | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:51:49.022Z | HASH_OK |
| UAP-EV-20261130165154-2c60f31c | task_step | step:probe.step1 | 0 | 2026-11-30T16:51:54.887Z | HASH_OK |
| UAP-EV-20261130165155-9f664619 | task_step | step:probe.step1 | 0 | 2026-11-30T16:51:55.805Z | HASH_OK |
| UAP-EV-20261130165159-b39fb4b7 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:51:59.515Z | HASH_OK |
| UAP-EV-20261130165204-cf61570f | task_step | step:probe.step1 | 0 | 2026-11-30T16:52:04.513Z | HASH_OK |
| UAP-EV-20261130165205-e7cc75e3 | task_step | step:probe.step1 | 0 | 2026-11-30T16:52:05.317Z | HASH_OK |
| UAP-EV-20261130165208-2c015c8e | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:52:08.863Z | HASH_OK |
| UAP-EV-20261130165210-a023fb52 | task_step | step:__health_step__ | 0 | 2026-11-30T16:52:10.290Z | HASH_OK |
| UAP-EV-20261130165210-bb640acc | task_result | uap task run UAP-TASK-HEALTH-20261130165209-d0742d5b | 0 | 2026-11-30T16:52:10.857Z | HASH_OK |
| UAP-EV-20261130165212-726e7323 | task_step | step:probe.step2 | 0 | 2026-11-30T16:52:12.960Z | HASH_OK |
| UAP-EV-20261130165212-9e407f3c | recovery | uap task resume UAP-TASK-INTERRUPT-20261130165211-2232e869 | 0 | 2026-11-30T16:52:12.636Z | HASH_OK |
| UAP-EV-20261130165212-ccbb7e3e | task_step | step:probe.step1 | 0 | 2026-11-30T16:52:12.240Z | HASH_OK |
| UAP-EV-20261130165213-9cdcc271 | task_result | uap task run UAP-TASK-INTERRUPT-20261130165211-2232e869 | 0 | 2026-11-30T16:52:13.688Z | HASH_OK |
| UAP-EV-20261130165213-a3e5f238 | task_step | step:probe.step3 | 0 | 2026-11-30T16:52:13.155Z | HASH_OK |
| UAP-EV-20261130165214-3334c73b | health_probe | evidence-engine.health() | 0 | 2026-11-30T16:52:14.048Z | HASH_OK |
| UAP-EV-20261130165214-465eb9cf | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130165211-2232e869 | 0 | 2026-11-30T16:52:14.022Z | HASH_OK |
| UAP-EV-20261130165215-0b2723e3 | task_step | step:probe.step3 | 0 | 2026-11-30T16:52:15.937Z | HASH_OK |
| UAP-EV-20261130165215-3bcf8d08 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130165214-29cab06b | 0 | 2026-11-30T16:52:15.437Z | HASH_OK |
| UAP-EV-20261130165215-78bee10d | task_step | step:probe.step2 | 0 | 2026-11-30T16:52:15.761Z | HASH_OK |
| UAP-EV-20261130165215-874d161a | task_step | step:probe.step1 | 0 | 2026-11-30T16:52:15.001Z | HASH_OK |
| UAP-EV-20261130165216-186ca253 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130165214-29cab06b | 0 | 2026-11-30T16:52:16.826Z | HASH_OK |
| UAP-EV-20261130165216-8f80ae52 | task_result | uap task run UAP-TASK-INTERRUPT-20261130165214-29cab06b | 0 | 2026-11-30T16:52:16.470Z | HASH_OK |
| UAP-EV-20261130165217-4bb08b93 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T16:52:17.247Z | HASH_OK |
| UAP-EV-20261130165217-708c68d9 | task_result | uap task run UAP-TASK-TEST-20261130165216-5902d738 | 0 | 2026-11-30T16:52:17.750Z | HASH_OK |
| UAP-EV-20261130165218-5a033bfc | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T16:52:18.450Z | HASH_OK |
| UAP-EV-20261130165219-49665cca | workflow_step | workflow:validate_environment | 0 | 2026-11-30T16:52:19.383Z | HASH_OK |
| UAP-EV-20261130165219-cb72fce6 | task_result | uap task run UAP-TASK-TEST-20261130165217-3a812f28 | 1 | 2026-11-30T16:52:19.036Z | HASH_OK |
| UAP-EV-20261130165219-e6af5f80 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T16:52:19.861Z | HASH_OK |
| UAP-EV-20261130165219-f26d1105 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T16:52:19.873Z | HASH_OK |
| UAP-EV-20261130165220-63ed3ae2 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T16:52:20.058Z | HASH_OK |
| UAP-EV-20261130165220-66e140a8 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T16:52:20.923Z | HASH_OK |
| UAP-EV-20261130165220-77395548 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T16:52:20.524Z | HASH_OK |
| UAP-EV-20261130165220-79053a27 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T16:52:20.715Z | HASH_OK |
| UAP-EV-20261130165220-ac8dbcbf | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T16:52:20.910Z | HASH_OK |
| UAP-EV-20261130165220-b784554d | task_step | step:test_concurrency | 0 | 2026-11-30T16:52:20.727Z | HASH_OK |
| UAP-EV-20261130165220-b7c2667a | task_step | step:test_idempotency | 0 | 2026-11-30T16:52:20.538Z | HASH_OK |
| UAP-EV-20261130165220-e29981dc | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T16:52:20.340Z | HASH_OK |
| UAP-EV-20261130165220-e82d3019 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T16:52:20.072Z | HASH_OK |
| UAP-EV-20261130165220-fa2e9dc3 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T16:52:20.328Z | HASH_OK |
| UAP-EV-20261130165221-0b6c27a3 | task_step | step:test_failure_recovery | 0 | 2026-11-30T16:52:21.110Z | HASH_OK |
| UAP-EV-20261130165221-5b12ff04 | task_step | step:verify_reconciliation | 0 | 2026-11-30T16:52:21.310Z | HASH_OK |
| UAP-EV-20261130165221-64338c10 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T16:52:21.098Z | HASH_OK |
| UAP-EV-20261130165221-7e9e13a0 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T16:52:21.296Z | HASH_OK |
| UAP-EV-20261130165221-f7c33754 | task_result | uap task run UAP-TASK-20261130165219-72afae10 | 0 | 2026-11-30T16:52:21.853Z | HASH_OK |
| UAP-EV-20261130165232-2d47fa3c | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-11-30T16:52:32.939Z | HASH_OK |
| UAP-EV-20261130165233-7eb4ad12 | cli_command | uap test --all | 1 | 2026-11-30T16:52:33.006Z | HASH_OK |
| UAP-EV-20261130165633-13cf920c | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T16:56:33.771Z | HASH_OK |
| UAP-EV-20261130165634-c5cd239d | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T16:56:34.811Z | HASH_OK |
| UAP-EV-20261130165635-1738a02e | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T16:56:35.213Z | HASH_OK |
| UAP-EV-20261130165635-1d3ca8d7 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T16:56:35.615Z | HASH_OK |
| UAP-EV-20261130165635-1e71a20a | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T16:56:35.014Z | HASH_OK |
| UAP-EV-20261130165635-52522e9d | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T16:56:35.415Z | HASH_OK |
| UAP-EV-20261130165635-5264f151 | real_code_repair_result | — | 0 | 2026-11-30T16:56:35.811Z | HASH_OK |
| UAP-EV-20261130165804-8f9e1cd8 | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:04.516Z | HASH_OK |
| UAP-EV-20261130165806-ac553cf1 | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:06.668Z | HASH_OK |
| UAP-EV-20261130165811-ca425f2a | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:58:11.158Z | HASH_OK |
| UAP-EV-20261130165817-52950d44 | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:17.300Z | HASH_OK |
| UAP-EV-20261130165818-44058775 | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:18.740Z | HASH_OK |
| UAP-EV-20261130165824-c48ac450 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:58:24.327Z | HASH_OK |
| UAP-EV-20261130165830-32cd1c2f | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:30.699Z | HASH_OK |
| UAP-EV-20261130165831-73b74688 | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:31.751Z | HASH_OK |
| UAP-EV-20261130165835-9e8babb1 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:58:35.633Z | HASH_OK |
| UAP-EV-20261130165842-348f4c03 | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:42.005Z | HASH_OK |
| UAP-EV-20261130165843-9a4816f3 | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:43.834Z | HASH_OK |
| UAP-EV-20261130165849-7808efb6 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:58:49.496Z | HASH_OK |
| UAP-EV-20261130165855-2df6d85a | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:55.164Z | HASH_OK |
| UAP-EV-20261130165856-04539a32 | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:56.290Z | HASH_OK |
| UAP-EV-20261130165900-03a757fe | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:59:00.198Z | HASH_OK |
| UAP-EV-20261130165902-d7eda8ba | task_step | step:__health_step__ | 0 | 2026-11-30T16:59:02.356Z | HASH_OK |
| UAP-EV-20261130165903-bc106c85 | task_result | uap task run UAP-TASK-HEALTH-20261130165901-ba93292b | 0 | 2026-11-30T16:59:03.236Z | HASH_OK |
| UAP-EV-20261130165905-c21e1727 | task_step | step:probe.step1 | 0 | 2026-11-30T16:59:05.019Z | HASH_OK |
| UAP-EV-20261130165906-3c4bd211 | task_step | step:probe.step2 | 0 | 2026-11-30T16:59:06.755Z | HASH_OK |
| UAP-EV-20261130165906-84ef5815 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130165904-5888cfdc | 0 | 2026-11-30T16:59:06.201Z | HASH_OK |
| UAP-EV-20261130165907-3eeec59e | task_result | uap task run UAP-TASK-INTERRUPT-20261130165904-5888cfdc | 0 | 2026-11-30T16:59:07.892Z | HASH_OK |
| UAP-EV-20261130165907-d66ebea5 | task_step | step:probe.step3 | 0 | 2026-11-30T16:59:07.149Z | HASH_OK |
| UAP-EV-20261130165908-7189b85a | health_probe | evidence-engine.health() | 0 | 2026-11-30T16:59:08.654Z | HASH_OK |
| UAP-EV-20261130165908-a2e0de96 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130165904-5888cfdc | 0 | 2026-11-30T16:59:08.440Z | HASH_OK |
| UAP-EV-20261130165910-037a9ebe | recovery | uap task resume UAP-TASK-INTERRUPT-20261130165909-14ab8e2d | 0 | 2026-11-30T16:59:10.711Z | HASH_OK |
| UAP-EV-20261130165910-12c40aa4 | task_step | step:probe.step1 | 0 | 2026-11-30T16:59:10.005Z | HASH_OK |
| UAP-EV-20261130165911-3e42d134 | task_step | step:probe.step3 | 0 | 2026-11-30T16:59:11.975Z | HASH_OK |
| UAP-EV-20261130165911-7962b1f7 | task_step | step:probe.step2 | 0 | 2026-11-30T16:59:11.398Z | HASH_OK |
| UAP-EV-20261130165912-931c2b0d | task_result | uap task run UAP-TASK-INTERRUPT-20261130165909-14ab8e2d | 0 | 2026-11-30T16:59:12.904Z | HASH_OK |
| UAP-EV-20261130165913-1f5d42c7 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130165909-14ab8e2d | 0 | 2026-11-30T16:59:13.640Z | HASH_OK |
| UAP-EV-20261130165914-1bde76ab | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T16:59:14.556Z | HASH_OK |
| UAP-EV-20261130165915-1a88f7d9 | task_result | uap task run UAP-TASK-TEST-20261130165913-e4b38898 | 0 | 2026-11-30T16:59:15.578Z | HASH_OK |
| UAP-EV-20261130165916-9f67ad12 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T16:59:16.777Z | HASH_OK |
| UAP-EV-20261130165917-2874199c | task_result | uap task run UAP-TASK-TEST-20261130165916-c046f04b | 1 | 2026-11-30T16:59:17.714Z | HASH_OK |
| UAP-EV-20261130165918-27298710 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T16:59:18.928Z | HASH_OK |
| UAP-EV-20261130165919-f202e5eb | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T16:59:19.886Z | HASH_OK |
| UAP-EV-20261130165920-1fc9c84a | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T16:59:20.170Z | HASH_OK |
| UAP-EV-20261130165920-2046981e | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T16:59:20.977Z | HASH_OK |
| UAP-EV-20261130165920-d6ccc6cb | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T16:59:20.691Z | HASH_OK |
| UAP-EV-20261130165921-6ce18725 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T16:59:21.749Z | HASH_OK |
| UAP-EV-20261130165921-a1fa4564 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T16:59:21.491Z | HASH_OK |
| UAP-EV-20261130165922-0eef0984 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T16:59:22.236Z | HASH_OK |
| UAP-EV-20261130165922-1cae85b6 | task_step | step:test_idempotency | 0 | 2026-11-30T16:59:22.469Z | HASH_OK |
| UAP-EV-20261130165922-3c0564c1 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T16:59:22.912Z | HASH_OK |
| UAP-EV-20261130165923-376f7583 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T16:59:23.533Z | HASH_OK |
| UAP-EV-20261130165923-9dc79aa3 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T16:59:23.734Z | HASH_OK |
| UAP-EV-20261130165923-f5252d1e | task_step | step:test_concurrency | 0 | 2026-11-30T16:59:23.122Z | HASH_OK |
| UAP-EV-20261130165924-2eee55b1 | task_step | step:test_failure_recovery | 0 | 2026-11-30T16:59:24.317Z | HASH_OK |
| UAP-EV-20261130165924-61fb3435 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T16:59:24.123Z | HASH_OK |
| UAP-EV-20261130165924-a2d75390 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T16:59:24.697Z | HASH_OK |
| UAP-EV-20261130165924-b2bf4cbc | task_step | step:verify_reconciliation | 0 | 2026-11-30T16:59:24.896Z | HASH_OK |
| UAP-EV-20261130165925-699bfd75 | task_result | uap task run UAP-TASK-20261130165919-48bfccde | 0 | 2026-11-30T16:59:25.615Z | HASH_OK |
| UAP-EV-20261130165938-1bdf7575 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T16:59:38.337Z | HASH_OK |
| UAP-EV-20261130165938-231696bd | cli_command | uap test --all | 0 | 2026-11-30T16:59:38.580Z | HASH_OK |
| UAP-EV-20261130165947-3f9911cb | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T16:59:47.818Z | HASH_OK |
| UAP-EV-20261130165947-f7c02746 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T16:59:47.329Z | HASH_OK |
| UAP-EV-20261130165948-5ee20b50 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T16:59:48.127Z | HASH_OK |
| UAP-EV-20261130165948-7dbd7342 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T16:59:48.664Z | HASH_OK |
| UAP-EV-20261130165948-f1d8d2ae | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T16:59:48.893Z | HASH_OK |
| UAP-EV-20261130165949-458bde5a | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T16:59:49.340Z | HASH_OK |
| UAP-EV-20261130165949-a13d7a93 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T16:59:49.986Z | HASH_OK |
| UAP-EV-20261130165949-b56ecf84 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T16:59:49.120Z | HASH_OK |
| UAP-EV-20261130165949-b7107869 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T16:59:49.768Z | HASH_OK |
| UAP-EV-20261130165949-b7f1860c | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T16:59:49.557Z | HASH_OK |
| UAP-EV-20261130165950-4f17256a | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T16:59:50.572Z | HASH_OK |
| UAP-EV-20261130165950-b94db5ac | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T16:59:50.196Z | HASH_OK |
| UAP-EV-20261130165950-ea5f087e | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T16:59:50.780Z | HASH_OK |
| UAP-EV-20261130165951-74e00a17 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T16:59:51.073Z | HASH_OK |
| UAP-EV-20261130165952-733db0c9 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T16:59:52.510Z | HASH_OK |
| UAP-EV-20261130165952-b2acc257 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T16:59:52.211Z | HASH_OK |
| UAP-EV-20261130165957-8534c786 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T16:59:57.755Z | HASH_OK |
| UAP-EV-20261130165958-1e321941 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T16:59:58.272Z | HASH_OK |
| UAP-EV-20261130165958-1fb2cafd | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T16:59:58.882Z | HASH_OK |
| UAP-EV-20261130165958-6e2b39de | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T16:59:58.062Z | HASH_OK |
| UAP-EV-20261130165958-b6863a44 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T16:59:58.578Z | HASH_OK |
| UAP-EV-20261130165959-6b8a3ca6 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T16:59:59.439Z | HASH_OK |
| UAP-EV-20261130165959-84cdd66d | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T16:59:59.221Z | HASH_OK |
| UAP-EV-20261130165959-d1406b35 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T16:59:59.894Z | HASH_OK |
| UAP-EV-20261130170000-26e769aa | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T17:00:00.530Z | HASH_OK |
| UAP-EV-20261130170000-59fe2f54 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T17:00:00.322Z | HASH_OK |
| UAP-EV-20261130170001-6bd7ab4d | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T17:00:01.654Z | HASH_OK |
| UAP-EV-20261130170001-e51afbc1 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T17:00:01.310Z | HASH_OK |
| UAP-EV-20261130170124-c4befe72 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T17:01:24.662Z | HASH_OK |
| UAP-EV-20261130170125-1efef372 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T17:01:25.794Z | HASH_OK |
| UAP-EV-20261130170126-7b65d510 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T17:01:26.111Z | HASH_OK |
| UAP-EV-20261130170136-dbb594d5 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T17:01:36.111Z | HASH_OK |
| UAP-EV-20261130170137-2e8c57bd | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T17:01:37.010Z | HASH_OK |
| UAP-EV-20261130170137-4a1b3ec5 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T17:01:37.516Z | HASH_OK |
| UAP-EV-20261130170137-73f34e4b | cli_command | uap validate --all | 1 | 2026-11-30T17:01:37.926Z | HASH_OK |
| UAP-EV-20261130170137-a784c77b | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T17:01:37.232Z | HASH_OK |
| UAP-EV-20261130170448-f177d1c1 | cli_command | uap build | 0 | 2026-11-30T17:04:48.351Z | HASH_OK |
| UAP-EV-20261130170453-6469eacc | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T17:04:53.313Z | HASH_OK |
| UAP-EV-20261130170453-693e6122 | real_code_repair_result | — | 0 | 2026-11-30T17:04:53.425Z | HASH_OK |
| UAP-EV-20261130170453-69cb6c1e | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:04:53.402Z | HASH_OK |
| UAP-EV-20261130170453-6c7b2cd5 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T17:04:53.413Z | HASH_OK |
| UAP-EV-20261130170453-72c3f357 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:04:53.377Z | HASH_OK |
| UAP-EV-20261130170453-da292948 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:04:53.366Z | HASH_OK |
| UAP-EV-20261130170453-eca76871 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:04:53.390Z | HASH_OK |
| UAP-EV-20261130170558-0e8acec4 | task_step | step:probe.step1 | 0 | 2026-11-30T17:05:58.537Z | HASH_OK |
| UAP-EV-20261130170559-d1578951 | task_step | step:probe.step1 | 0 | 2026-11-30T17:05:59.345Z | HASH_OK |
| UAP-EV-20261130170602-60d193d7 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:06:02.890Z | HASH_OK |
| UAP-EV-20261130170607-c5bdf7ef | task_step | step:probe.step1 | 0 | 2026-11-30T17:06:07.966Z | HASH_OK |
| UAP-EV-20261130170608-34865868 | task_step | step:probe.step1 | 0 | 2026-11-30T17:06:08.789Z | HASH_OK |
| UAP-EV-20261130170612-28a0a30e | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:06:12.378Z | HASH_OK |
| UAP-EV-20261130170617-0941824d | task_step | step:probe.step1 | 0 | 2026-11-30T17:06:17.464Z | HASH_OK |
| UAP-EV-20261130170618-02ef1fd7 | task_step | step:probe.step1 | 0 | 2026-11-30T17:06:18.296Z | HASH_OK |
| UAP-EV-20261130170621-e0ca8140 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:06:21.838Z | HASH_OK |
| UAP-EV-20261130170626-9215ab08 | task_step | step:probe.step1 | 0 | 2026-11-30T17:06:26.938Z | HASH_OK |
| UAP-EV-20261130170627-d4bb0f51 | task_step | step:probe.step1 | 0 | 2026-11-30T17:06:27.754Z | HASH_OK |
| UAP-EV-20261130170631-86fdd5c9 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:06:31.339Z | HASH_OK |
| UAP-EV-20261130170636-69667dc1 | task_step | step:probe.step1 | 0 | 2026-11-30T17:06:36.592Z | HASH_OK |
| UAP-EV-20261130170637-bba2f5dd | task_step | step:probe.step1 | 0 | 2026-11-30T17:06:37.516Z | HASH_OK |
| UAP-EV-20261130170641-e2da0525 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:06:41.116Z | HASH_OK |
| UAP-EV-20261130170642-382223db | task_step | step:__health_step__ | 0 | 2026-11-30T17:06:42.516Z | HASH_OK |
| UAP-EV-20261130170643-94db4e2c | task_result | uap task run UAP-TASK-HEALTH-20261130170642-e2f0b322 | 0 | 2026-11-30T17:06:43.088Z | HASH_OK |
| UAP-EV-20261130170644-0faf0801 | task_step | step:probe.step1 | 0 | 2026-11-30T17:06:44.527Z | HASH_OK |
| UAP-EV-20261130170644-e105b2d1 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130170644-1b307f42 | 0 | 2026-11-30T17:06:44.933Z | HASH_OK |
| UAP-EV-20261130170645-3290c874 | task_step | step:probe.step2 | 0 | 2026-11-30T17:06:45.288Z | HASH_OK |
| UAP-EV-20261130170645-89697211 | task_result | uap task run UAP-TASK-INTERRUPT-20261130170644-1b307f42 | 0 | 2026-11-30T17:06:45.989Z | HASH_OK |
| UAP-EV-20261130170645-f501abf6 | task_step | step:probe.step3 | 0 | 2026-11-30T17:06:45.470Z | HASH_OK |
| UAP-EV-20261130170646-7e2f4177 | health_probe | evidence-engine.health() | 0 | 2026-11-30T17:06:46.380Z | HASH_OK |
| UAP-EV-20261130170646-d8901a71 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130170644-1b307f42 | 0 | 2026-11-30T17:06:46.365Z | HASH_OK |
| UAP-EV-20261130170647-268f4dac | task_step | step:probe.step1 | 0 | 2026-11-30T17:06:47.358Z | HASH_OK |
| UAP-EV-20261130170647-c214c7b7 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130170646-529245cc | 0 | 2026-11-30T17:06:47.806Z | HASH_OK |
| UAP-EV-20261130170648-30abccd4 | task_step | step:probe.step2 | 0 | 2026-11-30T17:06:48.154Z | HASH_OK |
| UAP-EV-20261130170648-49298c8e | task_step | step:probe.step3 | 0 | 2026-11-30T17:06:48.329Z | HASH_OK |
| UAP-EV-20261130170648-5455501e | task_result | uap task run UAP-TASK-INTERRUPT-20261130170646-529245cc | 0 | 2026-11-30T17:06:48.859Z | HASH_OK |
| UAP-EV-20261130170649-70182fbb | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T17:06:49.678Z | HASH_OK |
| UAP-EV-20261130170649-d890cade | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130170646-529245cc | 0 | 2026-11-30T17:06:49.192Z | HASH_OK |
| UAP-EV-20261130170650-7796db1f | task_result | uap task run UAP-TASK-TEST-20261130170649-8e1df5ed | 0 | 2026-11-30T17:06:50.267Z | HASH_OK |
| UAP-EV-20261130170650-bab7ce66 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T17:06:50.976Z | HASH_OK |
| UAP-EV-20261130170651-1d17402e | workflow_step | workflow:validate_environment | 0 | 2026-11-30T17:06:51.854Z | HASH_OK |
| UAP-EV-20261130170651-eb586de3 | task_result | uap task run UAP-TASK-TEST-20261130170650-bbbd55e8 | 1 | 2026-11-30T17:06:51.520Z | HASH_OK |
| UAP-EV-20261130170652-1be65332 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T17:06:52.711Z | HASH_OK |
| UAP-EV-20261130170652-37122070 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T17:06:52.510Z | HASH_OK |
| UAP-EV-20261130170652-6cf9c29d | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T17:06:52.700Z | HASH_OK |
| UAP-EV-20261130170652-94c22048 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T17:06:52.911Z | HASH_OK |
| UAP-EV-20261130170652-9aa49c8f | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T17:06:52.335Z | HASH_OK |
| UAP-EV-20261130170652-bb99a008 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T17:06:52.521Z | HASH_OK |
| UAP-EV-20261130170652-c54439e2 | task_step | step:test_idempotency | 0 | 2026-11-30T17:06:52.923Z | HASH_OK |
| UAP-EV-20261130170652-e13175cc | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T17:06:52.323Z | HASH_OK |
| UAP-EV-20261130170653-103372fb | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T17:06:53.098Z | HASH_OK |
| UAP-EV-20261130170653-292ebfc5 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T17:06:53.691Z | HASH_OK |
| UAP-EV-20261130170653-2c5015b9 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T17:06:53.295Z | HASH_OK |
| UAP-EV-20261130170653-4e5b9929 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T17:06:53.505Z | HASH_OK |
| UAP-EV-20261130170653-8847cb2c | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T17:06:53.307Z | HASH_OK |
| UAP-EV-20261130170653-9b76cbcb | task_step | step:verify_reconciliation | 0 | 2026-11-30T17:06:53.703Z | HASH_OK |
| UAP-EV-20261130170653-bc2f95f3 | task_step | step:test_concurrency | 0 | 2026-11-30T17:06:53.109Z | HASH_OK |
| UAP-EV-20261130170653-c1663063 | task_step | step:test_failure_recovery | 0 | 2026-11-30T17:06:53.518Z | HASH_OK |
| UAP-EV-20261130170654-9cdf179f | task_result | uap task run UAP-TASK-20261130170651-be7519cf | 0 | 2026-11-30T17:06:54.274Z | HASH_OK |
| UAP-EV-20261130170704-3ebb07e5 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:07:04.323Z | HASH_OK |
| UAP-EV-20261130170704-4cfd4828 | cli_command | uap test --all | 0 | 2026-11-30T17:07:04.386Z | HASH_OK |
| UAP-EV-20261130170729-00d9155d | task_step | step:probe.step1 | 0 | 2026-11-30T17:07:29.397Z | HASH_OK |
| UAP-EV-20261130170730-6a95f281 | task_step | step:probe.step1 | 0 | 2026-11-30T17:07:30.246Z | HASH_OK |
| UAP-EV-20261130170733-b7fdec45 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:07:33.935Z | HASH_OK |
| UAP-EV-20261130171028-952642d7 | cli_command | uap build | 0 | 2026-11-30T17:10:28.588Z | HASH_OK |
| UAP-EV-20261130171033-03757c8d | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:10:33.608Z | HASH_OK |
| UAP-EV-20261130171033-05e7b2b4 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T17:10:33.519Z | HASH_OK |
| UAP-EV-20261130171033-15d8ac91 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:10:33.596Z | HASH_OK |
| UAP-EV-20261130171033-43d4b18d | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:10:33.572Z | HASH_OK |
| UAP-EV-20261130171033-43ef061d | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T17:10:33.620Z | HASH_OK |
| UAP-EV-20261130171033-b4b24440 | real_code_repair_result | — | 0 | 2026-11-30T17:10:33.631Z | HASH_OK |
| UAP-EV-20261130171033-e46a63b7 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:10:33.584Z | HASH_OK |
| UAP-EV-20261130171135-1abe3cbc | task_step | step:probe.step1 | 0 | 2026-11-30T17:11:35.858Z | HASH_OK |
| UAP-EV-20261130171136-ed896507 | task_step | step:probe.step1 | 0 | 2026-11-30T17:11:36.677Z | HASH_OK |
| UAP-EV-20261130171140-e2af1f4c | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:11:40.499Z | HASH_OK |
| UAP-EV-20261130171145-805895e5 | task_step | step:probe.step1 | 0 | 2026-11-30T17:11:45.828Z | HASH_OK |
| UAP-EV-20261130171146-54fe517d | task_step | step:probe.step1 | 0 | 2026-11-30T17:11:46.686Z | HASH_OK |
| UAP-EV-20261130171150-8bef2a16 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:11:50.268Z | HASH_OK |
| UAP-EV-20261130171155-97491a93 | task_step | step:probe.step1 | 0 | 2026-11-30T17:11:55.458Z | HASH_OK |
| UAP-EV-20261130171156-cc0ddf06 | task_step | step:probe.step1 | 0 | 2026-11-30T17:11:56.761Z | HASH_OK |
| UAP-EV-20261130171201-8c624fac | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:12:01.225Z | HASH_OK |
| UAP-EV-20261130171206-a30ab7db | task_step | step:probe.step1 | 0 | 2026-11-30T17:12:06.466Z | HASH_OK |
| UAP-EV-20261130171207-3cb9ade6 | task_step | step:probe.step1 | 0 | 2026-11-30T17:12:07.287Z | HASH_OK |
| UAP-EV-20261130171210-a91d743e | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:12:10.884Z | HASH_OK |
| UAP-EV-20261130171216-9fe2e4c7 | task_step | step:probe.step1 | 0 | 2026-11-30T17:12:16.933Z | HASH_OK |
| UAP-EV-20261130171216-bb21bc83 | task_step | step:probe.step1 | 0 | 2026-11-30T17:12:16.135Z | HASH_OK |
| UAP-EV-20261130171220-d7270565 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:12:20.505Z | HASH_OK |
| UAP-EV-20261130171221-022a9a14 | task_step | step:__health_step__ | 0 | 2026-11-30T17:12:21.858Z | HASH_OK |
| UAP-EV-20261130171222-ae62f433 | task_result | uap task run UAP-TASK-HEALTH-20261130171221-d9a9b86d | 0 | 2026-11-30T17:12:22.436Z | HASH_OK |
| UAP-EV-20261130171223-cca64fa4 | task_step | step:probe.step1 | 0 | 2026-11-30T17:12:23.966Z | HASH_OK |
| UAP-EV-20261130171224-c5787139 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130171223-4e01e698 | 0 | 2026-11-30T17:12:24.449Z | HASH_OK |
| UAP-EV-20261130171224-c867fb0d | task_step | step:probe.step2 | 0 | 2026-11-30T17:12:24.823Z | HASH_OK |
| UAP-EV-20261130171225-2d0c125b | task_step | step:probe.step3 | 0 | 2026-11-30T17:12:25.007Z | HASH_OK |
| UAP-EV-20261130171225-33d7f510 | task_result | uap task run UAP-TASK-INTERRUPT-20261130171223-4e01e698 | 0 | 2026-11-30T17:12:25.604Z | HASH_OK |
| UAP-EV-20261130171226-2fecda7c | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130171223-4e01e698 | 0 | 2026-11-30T17:12:26.070Z | HASH_OK |
| UAP-EV-20261130171226-ea6b73de | health_probe | evidence-engine.health() | 0 | 2026-11-30T17:12:26.086Z | HASH_OK |
| UAP-EV-20261130171227-554cd757 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130171226-f0dae467 | 0 | 2026-11-30T17:12:27.650Z | HASH_OK |
| UAP-EV-20261130171227-6ee0b460 | task_step | step:probe.step1 | 0 | 2026-11-30T17:12:27.226Z | HASH_OK |
| UAP-EV-20261130171228-7d4583f0 | task_step | step:probe.step2 | 0 | 2026-11-30T17:12:28.071Z | HASH_OK |
| UAP-EV-20261130171228-ac392446 | task_step | step:probe.step3 | 0 | 2026-11-30T17:12:28.251Z | HASH_OK |
| UAP-EV-20261130171228-e94f8a6f | task_result | uap task run UAP-TASK-INTERRUPT-20261130171226-f0dae467 | 0 | 2026-11-30T17:12:28.861Z | HASH_OK |
| UAP-EV-20261130171229-14e583cb | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T17:12:29.782Z | HASH_OK |
| UAP-EV-20261130171229-be6d59c0 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130171226-f0dae467 | 0 | 2026-11-30T17:12:29.323Z | HASH_OK |
| UAP-EV-20261130171230-c94718a2 | task_result | uap task run UAP-TASK-TEST-20261130171229-ef60625c | 0 | 2026-11-30T17:12:30.326Z | HASH_OK |
| UAP-EV-20261130171231-0e41ea69 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T17:12:31.891Z | HASH_OK |
| UAP-EV-20261130171231-2854a635 | task_result | uap task run UAP-TASK-TEST-20261130171230-8609e4c2 | 1 | 2026-11-30T17:12:31.560Z | HASH_OK |
| UAP-EV-20261130171231-85549dbc | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T17:12:31.008Z | HASH_OK |
| UAP-EV-20261130171232-084b5432 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T17:12:32.770Z | HASH_OK |
| UAP-EV-20261130171232-30e5bbbd | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T17:12:32.982Z | HASH_OK |
| UAP-EV-20261130171232-835d0e0c | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T17:12:32.580Z | HASH_OK |
| UAP-EV-20261130171232-8807c272 | task_step | step:test_idempotency | 0 | 2026-11-30T17:12:32.994Z | HASH_OK |
| UAP-EV-20261130171232-920bd92d | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T17:12:32.404Z | HASH_OK |
| UAP-EV-20261130171232-b57f3599 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T17:12:32.782Z | HASH_OK |
| UAP-EV-20261130171232-bd273256 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T17:12:32.592Z | HASH_OK |
| UAP-EV-20261130171232-c6a24223 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T17:12:32.392Z | HASH_OK |
| UAP-EV-20261130171233-06b79169 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T17:12:33.366Z | HASH_OK |
| UAP-EV-20261130171233-07927149 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T17:12:33.177Z | HASH_OK |
| UAP-EV-20261130171233-14df9a16 | task_step | step:test_failure_recovery | 0 | 2026-11-30T17:12:33.591Z | HASH_OK |
| UAP-EV-20261130171233-2b8b864c | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T17:12:33.378Z | HASH_OK |
| UAP-EV-20261130171233-52887cf3 | task_step | step:verify_reconciliation | 0 | 2026-11-30T17:12:33.781Z | HASH_OK |
| UAP-EV-20261130171233-5b10a945 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T17:12:33.577Z | HASH_OK |
| UAP-EV-20261130171233-5c8d2b90 | task_step | step:test_concurrency | 0 | 2026-11-30T17:12:33.189Z | HASH_OK |
| UAP-EV-20261130171233-beab411d | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T17:12:33.769Z | HASH_OK |
| UAP-EV-20261130171234-346e93f1 | task_result | uap task run UAP-TASK-20261130171232-6e245b43 | 0 | 2026-11-30T17:12:34.313Z | HASH_OK |
| UAP-EV-20261130171244-1aa2bd85 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:12:44.686Z | HASH_OK |
| UAP-EV-20261130171244-caaa3baa | cli_command | uap test --all | 0 | 2026-11-30T17:12:44.756Z | HASH_OK |
| UAP-EV-20261130171309-633244d5 | task_step | step:probe.step1 | 0 | 2026-11-30T17:13:09.441Z | HASH_OK |
| UAP-EV-20261130171310-3b231a0c | task_step | step:probe.step1 | 0 | 2026-11-30T17:13:10.353Z | HASH_OK |
| UAP-EV-20261130171314-1460bf17 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:13:14.287Z | HASH_OK |
| UAP-EV-20261130171712-29097708 | cli_command | uap build | 0 | 2026-11-30T17:17:12.963Z | HASH_OK |
| UAP-EV-20261130171721-09e4a9ee | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T17:17:21.342Z | HASH_OK |
| UAP-EV-20261130171721-2fec8ece | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:17:21.241Z | HASH_OK |
| UAP-EV-20261130171721-64446328 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:17:21.322Z | HASH_OK |
| UAP-EV-20261130171721-9f645a25 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:17:21.292Z | HASH_OK |
| UAP-EV-20261130171721-c414279e | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T17:17:21.155Z | HASH_OK |
| UAP-EV-20261130171721-d4574177 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:17:21.273Z | HASH_OK |
| UAP-EV-20261130171721-db9cdc5c | real_code_repair_result | — | 0 | 2026-11-30T17:17:21.370Z | HASH_OK |
| UAP-EV-20261130171920-f2a2b275 | task_step | step:probe.step1 | 0 | 2026-11-30T17:19:20.249Z | HASH_OK |
| UAP-EV-20261130171921-f39ad04e | task_step | step:probe.step1 | 0 | 2026-11-30T17:19:21.801Z | HASH_OK |
| UAP-EV-20261130171928-9bceda81 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:19:28.294Z | HASH_OK |
| UAP-EV-20261130171938-2d1f2329 | task_step | step:probe.step1 | 0 | 2026-11-30T17:19:38.071Z | HASH_OK |
| UAP-EV-20261130171939-e1acd6ea | task_step | step:probe.step1 | 0 | 2026-11-30T17:19:39.579Z | HASH_OK |
| UAP-EV-20261130171945-2688eb4d | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:19:45.814Z | HASH_OK |
| UAP-EV-20261130171955-2c83288c | task_step | step:probe.step1 | 0 | 2026-11-30T17:19:55.900Z | HASH_OK |
| UAP-EV-20261130171957-3176b39a | task_step | step:probe.step1 | 0 | 2026-11-30T17:19:57.564Z | HASH_OK |
| UAP-EV-20261130172004-92c4abc2 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:20:04.703Z | HASH_OK |
| UAP-EV-20261130172017-89646802 | task_step | step:probe.step1 | 0 | 2026-11-30T17:20:17.366Z | HASH_OK |
| UAP-EV-20261130172019-4991a698 | task_step | step:probe.step1 | 0 | 2026-11-30T17:20:19.815Z | HASH_OK |
| UAP-EV-20261130172028-388c9b74 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:20:28.370Z | HASH_OK |
| UAP-EV-20261130172038-7929825a | task_step | step:probe.step1 | 0 | 2026-11-30T17:20:38.805Z | HASH_OK |
| UAP-EV-20261130172040-cb06bf57 | task_step | step:probe.step1 | 0 | 2026-11-30T17:20:40.261Z | HASH_OK |
| UAP-EV-20261130172046-548086a0 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:20:46.671Z | HASH_OK |
| UAP-EV-20261130172049-0466a82d | task_step | step:__health_step__ | 0 | 2026-11-30T17:20:49.369Z | HASH_OK |
| UAP-EV-20261130172050-185fe2ca | task_result | uap task run UAP-TASK-HEALTH-20261130172048-9d7f38de | 0 | 2026-11-30T17:20:50.441Z | HASH_OK |
| UAP-EV-20261130172052-be6768c0 | task_step | step:probe.step1 | 0 | 2026-11-30T17:20:52.883Z | HASH_OK |
| UAP-EV-20261130172053-0d47a136 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130172052-c5d1a0c4 | 0 | 2026-11-30T17:20:53.636Z | HASH_OK |
| UAP-EV-20261130172054-87cfe8a0 | task_step | step:probe.step3 | 0 | 2026-11-30T17:20:54.530Z | HASH_OK |
| UAP-EV-20261130172054-9efc273e | task_step | step:probe.step2 | 0 | 2026-11-30T17:20:54.220Z | HASH_OK |
| UAP-EV-20261130172055-84eb3801 | task_result | uap task run UAP-TASK-INTERRUPT-20261130172052-c5d1a0c4 | 0 | 2026-11-30T17:20:55.468Z | HASH_OK |
| UAP-EV-20261130172056-29c654d2 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130172052-c5d1a0c4 | 0 | 2026-11-30T17:20:56.233Z | HASH_OK |
| UAP-EV-20261130172056-73f70083 | health_probe | evidence-engine.health() | 0 | 2026-11-30T17:20:56.288Z | HASH_OK |
| UAP-EV-20261130172058-11d7fd35 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130172057-8411f348 | 0 | 2026-11-30T17:20:58.939Z | HASH_OK |
| UAP-EV-20261130172058-56a20489 | task_step | step:probe.step1 | 0 | 2026-11-30T17:20:58.113Z | HASH_OK |
| UAP-EV-20261130172059-440e3fe5 | task_step | step:probe.step3 | 0 | 2026-11-30T17:20:59.954Z | HASH_OK |
| UAP-EV-20261130172059-49323989 | task_step | step:probe.step2 | 0 | 2026-11-30T17:20:59.643Z | HASH_OK |
| UAP-EV-20261130172100-25de50a1 | task_result | uap task run UAP-TASK-INTERRUPT-20261130172057-8411f348 | 0 | 2026-11-30T17:21:00.842Z | HASH_OK |
| UAP-EV-20261130172101-b8220b18 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130172057-8411f348 | 0 | 2026-11-30T17:21:01.515Z | HASH_OK |
| UAP-EV-20261130172102-51b3dc7e | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T17:21:02.362Z | HASH_OK |
| UAP-EV-20261130172103-dc8278c8 | task_result | uap task run UAP-TASK-TEST-20261130172101-d544b8b9 | 0 | 2026-11-30T17:21:03.273Z | HASH_OK |
| UAP-EV-20261130172104-7c3eef46 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T17:21:04.520Z | HASH_OK |
| UAP-EV-20261130172105-2b7101ac | task_result | uap task run UAP-TASK-TEST-20261130172103-a8db69b2 | 1 | 2026-11-30T17:21:05.468Z | HASH_OK |
| UAP-EV-20261130172106-4889fe08 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T17:21:06.916Z | HASH_OK |
| UAP-EV-20261130172106-5eb7e277 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T17:21:06.934Z | HASH_OK |
| UAP-EV-20261130172106-d3864a06 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T17:21:06.111Z | HASH_OK |
| UAP-EV-20261130172107-0121088a | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T17:21:07.605Z | HASH_OK |
| UAP-EV-20261130172107-4aa5dfe1 | task_step | step:test_idempotency | 0 | 2026-11-30T17:21:07.975Z | HASH_OK |
| UAP-EV-20261130172107-9b93b5ba | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T17:21:07.283Z | HASH_OK |
| UAP-EV-20261130172107-fccc3134 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T17:21:07.954Z | HASH_OK |
| UAP-EV-20261130172107-fd476b1f | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T17:21:07.261Z | HASH_OK |
| UAP-EV-20261130172107-ff243299 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T17:21:07.586Z | HASH_OK |
| UAP-EV-20261130172108-22cab016 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T17:21:08.958Z | HASH_OK |
| UAP-EV-20261130172108-31158db0 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T17:21:08.658Z | HASH_OK |
| UAP-EV-20261130172108-4301a77c | task_step | step:test_concurrency | 0 | 2026-11-30T17:21:08.317Z | HASH_OK |
| UAP-EV-20261130172108-6b2dd8d6 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T17:21:08.295Z | HASH_OK |
| UAP-EV-20261130172108-91a83f11 | task_step | step:test_failure_recovery | 0 | 2026-11-30T17:21:08.977Z | HASH_OK |
| UAP-EV-20261130172108-c97b6a53 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T17:21:08.640Z | HASH_OK |
| UAP-EV-20261130172109-76dcc7f4 | task_step | step:verify_reconciliation | 0 | 2026-11-30T17:21:09.341Z | HASH_OK |
| UAP-EV-20261130172109-7900587b | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T17:21:09.322Z | HASH_OK |
| UAP-EV-20261130172110-d1d1fcb4 | task_result | uap task run UAP-TASK-20261130172106-fcd34ab9 | 0 | 2026-11-30T17:21:10.312Z | HASH_OK |
| UAP-EV-20261130172128-0b74f641 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:21:28.561Z | HASH_OK |
| UAP-EV-20261130172128-a9e25431 | cli_command | uap test --all | 0 | 2026-11-30T17:21:28.674Z | HASH_OK |
| UAP-EV-20261130172215-66af35a5 | task_step | step:probe.step1 | 0 | 2026-11-30T17:22:15.715Z | HASH_OK |
| UAP-EV-20261130172217-691ef6bc | task_step | step:probe.step1 | 0 | 2026-11-30T17:22:17.338Z | HASH_OK |
| UAP-EV-20261130172224-5f6d9ab8 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:22:24.467Z | HASH_OK |
| UAP-EV-20261130172619-89e56b12 | cli_command | uap build | 1 | 2026-11-30T17:26:19.194Z | HASH_OK |
| UAP-EV-20261130172809-729f028f | cli_command | uap build | 0 | 2026-11-30T17:28:09.625Z | HASH_OK |
| UAP-EV-20261130172815-09b4b319 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:28:15.897Z | HASH_OK |
| UAP-EV-20261130172815-0cceccc2 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:28:15.911Z | HASH_OK |
| UAP-EV-20261130172815-5011336b | real_code_repair_result | — | 0 | 2026-11-30T17:28:15.953Z | HASH_OK |
| UAP-EV-20261130172815-65486af0 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T17:28:15.939Z | HASH_OK |
| UAP-EV-20261130172815-6c67e090 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T17:28:15.821Z | HASH_OK |
| UAP-EV-20261130172815-723a9f1b | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:28:15.883Z | HASH_OK |
| UAP-EV-20261130172815-cd2511d7 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:28:15.926Z | HASH_OK |
| UAP-EV-20261130172926-672c18e3 | task_step | step:probe.step1 | 0 | 2026-11-30T17:29:26.902Z | HASH_OK |
| UAP-EV-20261130172927-01e0fd12 | task_step | step:probe.step1 | 0 | 2026-11-30T17:29:27.768Z | HASH_OK |
| UAP-EV-20261130172931-af105404 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:29:31.541Z | HASH_OK |
| UAP-EV-20261130172937-35b8bcb9 | task_step | step:probe.step1 | 0 | 2026-11-30T17:29:37.986Z | HASH_OK |
| UAP-EV-20261130172938-d70f281c | task_step | step:probe.step1 | 0 | 2026-11-30T17:29:38.913Z | HASH_OK |
| UAP-EV-20261130172942-80fb0162 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:29:42.829Z | HASH_OK |
| UAP-EV-20261130172948-452d59cf | task_step | step:probe.step1 | 0 | 2026-11-30T17:29:48.917Z | HASH_OK |
| UAP-EV-20261130172948-5e39c4ed | task_step | step:probe.step1 | 0 | 2026-11-30T17:29:48.062Z | HASH_OK |
| UAP-EV-20261130172952-8393b2d0 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:29:52.620Z | HASH_OK |
| UAP-EV-20261130172957-5a80bd34 | task_step | step:probe.step1 | 0 | 2026-11-30T17:29:57.891Z | HASH_OK |
| UAP-EV-20261130172958-631a4cf2 | task_step | step:probe.step1 | 0 | 2026-11-30T17:29:58.775Z | HASH_OK |
| UAP-EV-20261130173002-ac2f21e2 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:30:02.635Z | HASH_OK |
| UAP-EV-20261130173008-4a57d304 | task_step | step:probe.step1 | 0 | 2026-11-30T17:30:08.300Z | HASH_OK |
| UAP-EV-20261130173009-a355cb86 | task_step | step:probe.step1 | 0 | 2026-11-30T17:30:09.183Z | HASH_OK |
| UAP-EV-20261130173012-3d7fc3ad | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:30:12.959Z | HASH_OK |
| UAP-EV-20261130173014-0eeb26e6 | task_step | step:__health_step__ | 0 | 2026-11-30T17:30:14.376Z | HASH_OK |
| UAP-EV-20261130173014-51faba4d | task_result | uap task run UAP-TASK-HEALTH-20261130173013-bcd93d7c | 0 | 2026-11-30T17:30:14.970Z | HASH_OK |
| UAP-EV-20261130173016-71157e49 | task_step | step:probe.step1 | 0 | 2026-11-30T17:30:16.517Z | HASH_OK |
| UAP-EV-20261130173016-8a01b7df | recovery | uap task resume UAP-TASK-INTERRUPT-20261130173015-0f64867b | 0 | 2026-11-30T17:30:16.996Z | HASH_OK |
| UAP-EV-20261130173017-d73e177f | task_step | step:probe.step3 | 0 | 2026-11-30T17:30:17.535Z | HASH_OK |
| UAP-EV-20261130173017-e46d1a33 | task_step | step:probe.step2 | 0 | 2026-11-30T17:30:17.358Z | HASH_OK |
| UAP-EV-20261130173018-234caa14 | task_result | uap task run UAP-TASK-INTERRUPT-20261130173015-0f64867b | 0 | 2026-11-30T17:30:18.129Z | HASH_OK |
| UAP-EV-20261130173018-3d78631e | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130173015-0f64867b | 0 | 2026-11-30T17:30:18.514Z | HASH_OK |
| UAP-EV-20261130173018-7e074dd9 | health_probe | evidence-engine.health() | 0 | 2026-11-30T17:30:18.529Z | HASH_OK |
| UAP-EV-20261130173019-19f13829 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130173019-c6b47a36 | 0 | 2026-11-30T17:30:19.935Z | HASH_OK |
| UAP-EV-20261130173019-4bcf3254 | task_step | step:probe.step1 | 0 | 2026-11-30T17:30:19.520Z | HASH_OK |
| UAP-EV-20261130173020-354c5d1f | task_step | step:probe.step3 | 0 | 2026-11-30T17:30:20.481Z | HASH_OK |
| UAP-EV-20261130173020-97e7a5f4 | task_step | step:probe.step2 | 0 | 2026-11-30T17:30:20.298Z | HASH_OK |
| UAP-EV-20261130173021-629171cc | task_result | uap task run UAP-TASK-INTERRUPT-20261130173019-c6b47a36 | 0 | 2026-11-30T17:30:21.017Z | HASH_OK |
| UAP-EV-20261130173021-abbae859 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T17:30:21.981Z | HASH_OK |
| UAP-EV-20261130173021-f61a8a16 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130173019-c6b47a36 | 0 | 2026-11-30T17:30:21.479Z | HASH_OK |
| UAP-EV-20261130173022-6a696b31 | task_result | uap task run UAP-TASK-TEST-20261130173021-12a6d49d | 0 | 2026-11-30T17:30:22.599Z | HASH_OK |
| UAP-EV-20261130173023-0560ba15 | task_result | uap task run UAP-TASK-TEST-20261130173022-e97ce3eb | 1 | 2026-11-30T17:30:23.868Z | HASH_OK |
| UAP-EV-20261130173023-7bf30fdc | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T17:30:23.302Z | HASH_OK |
| UAP-EV-20261130173024-53dbc3ff | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T17:30:24.677Z | HASH_OK |
| UAP-EV-20261130173024-741cbf8e | workflow_step | workflow:validate_environment | 0 | 2026-11-30T17:30:24.204Z | HASH_OK |
| UAP-EV-20261130173024-90e2de08 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T17:30:24.888Z | HASH_OK |
| UAP-EV-20261130173024-c409d85e | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T17:30:24.876Z | HASH_OK |
| UAP-EV-20261130173024-ee2a78eb | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T17:30:24.689Z | HASH_OK |
| UAP-EV-20261130173025-2d6091fa | task_step | step:test_concurrency | 0 | 2026-11-30T17:30:25.653Z | HASH_OK |
| UAP-EV-20261130173025-54ab49ca | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T17:30:25.639Z | HASH_OK |
| UAP-EV-20261130173025-5655aae0 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T17:30:25.317Z | HASH_OK |
| UAP-EV-20261130173025-6632a50e | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T17:30:25.830Z | HASH_OK |
| UAP-EV-20261130173025-7285ae2d | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T17:30:25.088Z | HASH_OK |
| UAP-EV-20261130173025-855b672e | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T17:30:25.841Z | HASH_OK |
| UAP-EV-20261130173025-bd0f4a8e | task_step | step:test_idempotency | 0 | 2026-11-30T17:30:25.333Z | HASH_OK |
| UAP-EV-20261130173025-ec3375a9 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T17:30:25.101Z | HASH_OK |
| UAP-EV-20261130173026-3043f76f | task_step | step:verify_reconciliation | 0 | 2026-11-30T17:30:26.259Z | HASH_OK |
| UAP-EV-20261130173026-5b0c5168 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T17:30:26.247Z | HASH_OK |
| UAP-EV-20261130173026-67f19075 | task_result | uap task run UAP-TASK-20261130173024-f94788a8 | 0 | 2026-11-30T17:30:26.823Z | HASH_OK |
| UAP-EV-20261130173026-dd6065fe | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T17:30:26.038Z | HASH_OK |
| UAP-EV-20261130173026-fe4e3797 | task_step | step:test_failure_recovery | 0 | 2026-11-30T17:30:26.051Z | HASH_OK |
| UAP-EV-20261130173037-0ed71dae | cli_command | uap test --all | 0 | 2026-11-30T17:30:37.539Z | HASH_OK |
| UAP-EV-20261130173037-c3b7b155 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:30:37.471Z | HASH_OK |
| UAP-EV-20261130173101-05f61df7 | task_step | step:probe.step1 | 0 | 2026-11-30T17:31:01.380Z | HASH_OK |
| UAP-EV-20261130173102-562d0768 | task_step | step:probe.step1 | 0 | 2026-11-30T17:31:02.238Z | HASH_OK |
| UAP-EV-20261130173106-0c743e5f | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:31:06.161Z | HASH_OK |
| UAP-EV-20261130173334-79d68140 | cli_command | uap build | 0 | 2026-11-30T17:33:34.892Z | HASH_OK |
| UAP-EV-20261130173340-18f25fa3 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:33:40.262Z | HASH_OK |
| UAP-EV-20261130173340-4a06a2a2 | real_code_repair_result | — | 0 | 2026-11-30T17:33:40.285Z | HASH_OK |
| UAP-EV-20261130173340-7eca544a | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:33:40.238Z | HASH_OK |
| UAP-EV-20261130173340-81f26014 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T17:33:40.175Z | HASH_OK |
| UAP-EV-20261130173340-94c91555 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:33:40.226Z | HASH_OK |
| UAP-EV-20261130173340-e87e7c17 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:33:40.250Z | HASH_OK |
| UAP-EV-20261130173340-e8c59d44 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T17:33:40.274Z | HASH_OK |
| UAP-EV-20261130173443-200f2053 | task_step | step:probe.step1 | 0 | 2026-11-30T17:34:43.841Z | HASH_OK |
| UAP-EV-20261130173444-15ed2fca | task_step | step:probe.step1 | 0 | 2026-11-30T17:34:44.823Z | HASH_OK |
| UAP-EV-20261130173448-82ee07fe | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:34:48.978Z | HASH_OK |
| UAP-EV-20261130173454-1d209a04 | task_step | step:probe.step1 | 0 | 2026-11-30T17:34:54.624Z | HASH_OK |
| UAP-EV-20261130173455-8d4aea46 | task_step | step:probe.step1 | 0 | 2026-11-30T17:34:55.496Z | HASH_OK |
| UAP-EV-20261130173500-05003e6c | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:35:00.114Z | HASH_OK |
| UAP-EV-20261130173505-51dbbabd | task_step | step:probe.step1 | 0 | 2026-11-30T17:35:05.813Z | HASH_OK |
| UAP-EV-20261130173506-a4081d61 | task_step | step:probe.step1 | 0 | 2026-11-30T17:35:06.690Z | HASH_OK |
| UAP-EV-20261130173510-68f2db90 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:35:10.620Z | HASH_OK |
| UAP-EV-20261130173516-1837865e | task_step | step:probe.step1 | 0 | 2026-11-30T17:35:16.471Z | HASH_OK |
| UAP-EV-20261130173517-23182cbb | task_step | step:probe.step1 | 0 | 2026-11-30T17:35:17.349Z | HASH_OK |
| UAP-EV-20261130173521-8a8ca8a1 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:35:21.498Z | HASH_OK |
| UAP-EV-20261130173527-f7e74d46 | task_step | step:probe.step1 | 0 | 2026-11-30T17:35:27.173Z | HASH_OK |
| UAP-EV-20261130173528-8bcb3c77 | task_step | step:probe.step1 | 0 | 2026-11-30T17:35:28.173Z | HASH_OK |
| UAP-EV-20261130173532-15ed757f | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:35:32.060Z | HASH_OK |
| UAP-EV-20261130173533-74cfff59 | task_step | step:__health_step__ | 0 | 2026-11-30T17:35:33.539Z | HASH_OK |
| UAP-EV-20261130173534-ef4c60c4 | task_result | uap task run UAP-TASK-HEALTH-20261130173533-617f6262 | 0 | 2026-11-30T17:35:34.163Z | HASH_OK |
| UAP-EV-20261130173535-09c493f4 | task_step | step:probe.step1 | 0 | 2026-11-30T17:35:35.835Z | HASH_OK |
| UAP-EV-20261130173536-b2bb7187 | task_step | step:probe.step3 | 0 | 2026-11-30T17:35:36.903Z | HASH_OK |
| UAP-EV-20261130173536-dda1ce16 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130173535-481b3280 | 0 | 2026-11-30T17:35:36.332Z | HASH_OK |
| UAP-EV-20261130173536-f83d5679 | task_step | step:probe.step2 | 0 | 2026-11-30T17:35:36.695Z | HASH_OK |
| UAP-EV-20261130173537-06cbaaec | health_probe | evidence-engine.health() | 0 | 2026-11-30T17:35:37.892Z | HASH_OK |
| UAP-EV-20261130173537-1e6351e2 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130173535-481b3280 | 0 | 2026-11-30T17:35:37.876Z | HASH_OK |
| UAP-EV-20261130173537-419a308c | task_result | uap task run UAP-TASK-INTERRUPT-20261130173535-481b3280 | 0 | 2026-11-30T17:35:37.480Z | HASH_OK |
| UAP-EV-20261130173538-703d76af | task_step | step:probe.step1 | 0 | 2026-11-30T17:35:38.914Z | HASH_OK |
| UAP-EV-20261130173539-57690881 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130173538-4721e9b0 | 0 | 2026-11-30T17:35:39.384Z | HASH_OK |
| UAP-EV-20261130173539-b9add0c2 | task_step | step:probe.step3 | 0 | 2026-11-30T17:35:39.957Z | HASH_OK |
| UAP-EV-20261130173539-e427aa9a | task_step | step:probe.step2 | 0 | 2026-11-30T17:35:39.735Z | HASH_OK |
| UAP-EV-20261130173540-555d190c | task_result | uap task run UAP-TASK-INTERRUPT-20261130173538-4721e9b0 | 0 | 2026-11-30T17:35:40.532Z | HASH_OK |
| UAP-EV-20261130173540-691526b6 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130173538-4721e9b0 | 0 | 2026-11-30T17:35:40.884Z | HASH_OK |
| UAP-EV-20261130173541-f9818cf7 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T17:35:41.460Z | HASH_OK |
| UAP-EV-20261130173542-121e7609 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T17:35:42.845Z | HASH_OK |
| UAP-EV-20261130173542-5b935199 | task_result | uap task run UAP-TASK-TEST-20261130173540-858093ee | 0 | 2026-11-30T17:35:42.035Z | HASH_OK |
| UAP-EV-20261130173543-6da75e18 | task_result | uap task run UAP-TASK-TEST-20261130173542-2861e731 | 1 | 2026-11-30T17:35:43.447Z | HASH_OK |
| UAP-EV-20261130173543-adaccb8c | workflow_step | workflow:validate_environment | 0 | 2026-11-30T17:35:43.798Z | HASH_OK |
| UAP-EV-20261130173544-05a8acf0 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T17:35:44.695Z | HASH_OK |
| UAP-EV-20261130173544-373fd32e | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T17:35:44.485Z | HASH_OK |
| UAP-EV-20261130173544-6443bd56 | task_step | step:test_idempotency | 0 | 2026-11-30T17:35:44.896Z | HASH_OK |
| UAP-EV-20261130173544-6a3a7203 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T17:35:44.681Z | HASH_OK |
| UAP-EV-20261130173544-76eb4907 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T17:35:44.277Z | HASH_OK |
| UAP-EV-20261130173544-b3bf12e9 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T17:35:44.289Z | HASH_OK |
| UAP-EV-20261130173544-e2ccd774 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T17:35:44.885Z | HASH_OK |
| UAP-EV-20261130173544-e4d866f5 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T17:35:44.474Z | HASH_OK |
| UAP-EV-20261130173545-4ae79121 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T17:35:45.303Z | HASH_OK |
| UAP-EV-20261130173545-50b676c1 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T17:35:45.695Z | HASH_OK |
| UAP-EV-20261130173545-7227e8f1 | task_step | step:test_concurrency | 0 | 2026-11-30T17:35:45.106Z | HASH_OK |
| UAP-EV-20261130173545-77678d83 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T17:35:45.093Z | HASH_OK |
| UAP-EV-20261130173545-88a2510a | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T17:35:45.291Z | HASH_OK |
| UAP-EV-20261130173545-8ea5fe14 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T17:35:45.501Z | HASH_OK |
| UAP-EV-20261130173545-d14d4a1f | task_step | step:verify_reconciliation | 0 | 2026-11-30T17:35:45.707Z | HASH_OK |
| UAP-EV-20261130173545-f02d01d5 | task_step | step:test_failure_recovery | 0 | 2026-11-30T17:35:45.513Z | HASH_OK |
| UAP-EV-20261130173546-b6479cf1 | task_result | uap task run UAP-TASK-20261130173543-dd2d2dee | 0 | 2026-11-30T17:35:46.361Z | HASH_OK |
| UAP-EV-20261130173557-8b9051ca | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:35:57.002Z | HASH_OK |
| UAP-EV-20261130173557-93f557c1 | cli_command | uap test --all | 0 | 2026-11-30T17:35:57.056Z | HASH_OK |
| UAP-EV-20261130173624-299ba93b | task_step | step:probe.step1 | 0 | 2026-11-30T17:36:24.844Z | HASH_OK |
| UAP-EV-20261130173625-5477ab3a | task_step | step:probe.step1 | 0 | 2026-11-30T17:36:25.789Z | HASH_OK |
| UAP-EV-20261130173629-7ae86a96 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:36:29.862Z | HASH_OK |
| UAP-EV-20261130174045-b83767d4 | cli_command | uap build | 0 | 2026-11-30T17:40:45.469Z | HASH_OK |
| UAP-EV-20261130174053-33ecdfda | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T17:40:53.379Z | HASH_OK |
| UAP-EV-20261130174053-4441a06b | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T17:40:53.536Z | HASH_OK |
| UAP-EV-20261130174053-8bbb6fdb | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:40:53.459Z | HASH_OK |
| UAP-EV-20261130174053-b5504d17 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:40:53.517Z | HASH_OK |
| UAP-EV-20261130174053-bb340ae3 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T17:40:53.481Z | HASH_OK |
| UAP-EV-20261130174053-dc252503 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T17:40:53.499Z | HASH_OK |
| UAP-EV-20261130174053-eb307bb9 | real_code_repair_result | — | 0 | 2026-11-30T17:40:53.555Z | HASH_OK |
| UAP-EV-20261130174254-5674684f | task_step | step:probe.step1 | 0 | 2026-11-30T17:42:54.436Z | HASH_OK |
| UAP-EV-20261130174256-cec62d92 | task_step | step:probe.step1 | 0 | 2026-11-30T17:42:56.165Z | HASH_OK |
| UAP-EV-20261130174303-8361481b | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:43:03.053Z | HASH_OK |
| UAP-EV-20261130174313-1a7b9a77 | task_step | step:probe.step1 | 0 | 2026-11-30T17:43:13.098Z | HASH_OK |
| UAP-EV-20261130174314-2d8c70c1 | task_step | step:probe.step1 | 0 | 2026-11-30T17:43:14.666Z | HASH_OK |
| UAP-EV-20261130174322-c52d3315 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:43:22.982Z | HASH_OK |
| UAP-EV-20261130174338-f50efbf0 | task_step | step:probe.step1 | 0 | 2026-11-30T17:43:38.397Z | HASH_OK |
| UAP-EV-20261130174342-1fd3e0a3 | task_step | step:probe.step1 | 0 | 2026-11-30T17:43:42.294Z | HASH_OK |
| UAP-EV-20261130174351-e5c962fd | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:43:51.824Z | HASH_OK |
| UAP-EV-20261130174402-44a40c6d | task_step | step:probe.step1 | 0 | 2026-11-30T17:44:02.678Z | HASH_OK |
| UAP-EV-20261130174404-f8defc3b | task_step | step:probe.step1 | 0 | 2026-11-30T17:44:04.302Z | HASH_OK |
| UAP-EV-20261130174411-642ba602 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:44:11.060Z | HASH_OK |
| UAP-EV-20261130174421-3ecaaf45 | task_step | step:probe.step1 | 0 | 2026-11-30T17:44:21.035Z | HASH_OK |
| UAP-EV-20261130174423-8891e2c1 | task_step | step:probe.step1 | 0 | 2026-11-30T17:44:23.047Z | HASH_OK |
| UAP-EV-20261130174430-3958b5a7 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:44:30.920Z | HASH_OK |
| UAP-EV-20261130174433-5c93cc87 | task_step | step:__health_step__ | 0 | 2026-11-30T17:44:33.562Z | HASH_OK |
| UAP-EV-20261130174434-2d8b2a82 | task_result | uap task run UAP-TASK-HEALTH-20261130174432-466a5847 | 0 | 2026-11-30T17:44:34.628Z | HASH_OK |
| UAP-EV-20261130174437-2ed4fe63 | task_step | step:probe.step1 | 0 | 2026-11-30T17:44:37.348Z | HASH_OK |
| UAP-EV-20261130174438-ca5dd106 | task_step | step:probe.step2 | 0 | 2026-11-30T17:44:38.769Z | HASH_OK |
| UAP-EV-20261130174438-f9b13db1 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130174436-2df96da6 | 0 | 2026-11-30T17:44:38.085Z | HASH_OK |
| UAP-EV-20261130174439-fa642bfb | task_step | step:probe.step3 | 0 | 2026-11-30T17:44:39.091Z | HASH_OK |
| UAP-EV-20261130174440-4fd3e24c | task_result | uap task run UAP-TASK-INTERRUPT-20261130174436-2df96da6 | 0 | 2026-11-30T17:44:40.124Z | HASH_OK |
| UAP-EV-20261130174440-6ab81b42 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130174436-2df96da6 | 0 | 2026-11-30T17:44:40.821Z | HASH_OK |
| UAP-EV-20261130174440-7d5d504b | health_probe | evidence-engine.health() | 0 | 2026-11-30T17:44:40.849Z | HASH_OK |
| UAP-EV-20261130174442-89a6d676 | task_step | step:probe.step1 | 0 | 2026-11-30T17:44:42.740Z | HASH_OK |
| UAP-EV-20261130174443-eb76bc4e | recovery | uap task resume UAP-TASK-INTERRUPT-20261130174441-cda05d7f | 0 | 2026-11-30T17:44:43.505Z | HASH_OK |
| UAP-EV-20261130174444-38eb8467 | task_step | step:probe.step3 | 0 | 2026-11-30T17:44:44.545Z | HASH_OK |
| UAP-EV-20261130174444-d858fa35 | task_step | step:probe.step2 | 0 | 2026-11-30T17:44:44.168Z | HASH_OK |
| UAP-EV-20261130174445-74f7d77e | task_result | uap task run UAP-TASK-INTERRUPT-20261130174441-cda05d7f | 0 | 2026-11-30T17:44:45.761Z | HASH_OK |
| UAP-EV-20261130174446-62190182 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130174441-cda05d7f | 0 | 2026-11-30T17:44:46.565Z | HASH_OK |
| UAP-EV-20261130174447-cdc6d47d | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T17:44:47.511Z | HASH_OK |
| UAP-EV-20261130174448-28a57455 | task_result | uap task run UAP-TASK-TEST-20261130174446-79d64cb1 | 0 | 2026-11-30T17:44:48.474Z | HASH_OK |
| UAP-EV-20261130174449-272125f7 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T17:44:49.887Z | HASH_OK |
| UAP-EV-20261130174450-a3627035 | task_result | uap task run UAP-TASK-TEST-20261130174448-864a97f6 | 1 | 2026-11-30T17:44:50.857Z | HASH_OK |
| UAP-EV-20261130174451-25a1cac9 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T17:44:51.478Z | HASH_OK |
| UAP-EV-20261130174452-3fbca276 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T17:44:52.718Z | HASH_OK |
| UAP-EV-20261130174452-414aa329 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T17:44:52.344Z | HASH_OK |
| UAP-EV-20261130174452-4aba9765 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T17:44:52.697Z | HASH_OK |
| UAP-EV-20261130174452-a3339655 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T17:44:52.365Z | HASH_OK |
| UAP-EV-20261130174453-154c79bf | task_step | step:test_idempotency | 0 | 2026-11-30T17:44:53.483Z | HASH_OK |
| UAP-EV-20261130174453-51775c0f | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T17:44:53.064Z | HASH_OK |
| UAP-EV-20261130174453-7f4a2fb1 | task_step | step:test_concurrency | 0 | 2026-11-30T17:44:53.821Z | HASH_OK |
| UAP-EV-20261130174453-95dcb910 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T17:44:53.462Z | HASH_OK |
| UAP-EV-20261130174453-9baa5a63 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T17:44:53.802Z | HASH_OK |
| UAP-EV-20261130174453-9d9733d8 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T17:44:53.086Z | HASH_OK |
| UAP-EV-20261130174454-15a931bc | task_step | step:test_failure_recovery | 0 | 2026-11-30T17:44:54.538Z | HASH_OK |
| UAP-EV-20261130174454-34fcf2fd | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T17:44:54.209Z | HASH_OK |
| UAP-EV-20261130174454-6049c656 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T17:44:54.519Z | HASH_OK |
| UAP-EV-20261130174454-8febecf8 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T17:44:54.906Z | HASH_OK |
| UAP-EV-20261130174454-d8d9b6ec | task_step | step:verify_reconciliation | 0 | 2026-11-30T17:44:54.929Z | HASH_OK |
| UAP-EV-20261130174454-f014a24a | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T17:44:54.188Z | HASH_OK |
| UAP-EV-20261130174455-c6373d22 | task_result | uap task run UAP-TASK-20261130174451-a70db4df | 0 | 2026-11-30T17:44:55.932Z | HASH_OK |
| UAP-EV-20261130174516-30cc594f | cli_command | uap test --all | 0 | 2026-11-30T17:45:16.594Z | HASH_OK |
| UAP-EV-20261130174516-d1c4c080 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:45:16.491Z | HASH_OK |
| UAP-EV-20261130174602-0792b5ff | task_step | step:probe.step1 | 0 | 2026-11-30T17:46:02.649Z | HASH_OK |
| UAP-EV-20261130174604-6ab12de2 | task_step | step:probe.step1 | 0 | 2026-11-30T17:46:04.379Z | HASH_OK |
| UAP-EV-20261130174612-908506ee | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:46:12.043Z | HASH_OK |
| UAP-EV-20261130174735-9c35cc7e | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T17:47:35.757Z | HASH_OK |
| UAP-EV-20261130174736-10d60aa2 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T17:47:36.141Z | HASH_OK |
| UAP-EV-20261130174736-24529f02 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T17:47:36.641Z | HASH_OK |
| UAP-EV-20261130174736-360f9045 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T17:47:36.668Z | HASH_OK |
| UAP-EV-20261130174736-4854d27e | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T17:47:36.939Z | HASH_OK |
| UAP-EV-20261130174736-4af13d4e | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T17:47:36.531Z | HASH_OK |
| UAP-EV-20261130174736-4ebbc329 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T17:47:36.608Z | HASH_OK |
| UAP-EV-20261130174736-7c57f000 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T17:47:36.913Z | HASH_OK |
| UAP-EV-20261130174736-8eb12b6c | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T17:47:36.266Z | HASH_OK |
| UAP-EV-20261130174736-ad85ee0f | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T17:47:36.698Z | HASH_OK |
| UAP-EV-20261130174736-be731a6c | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T17:47:36.487Z | HASH_OK |
| UAP-EV-20261130174736-d83ba4e9 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T17:47:36.726Z | HASH_OK |
| UAP-EV-20261130174736-f76f203b | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T17:47:36.572Z | HASH_OK |
| UAP-EV-20261130174737-0a5e46ad | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T17:47:37.052Z | HASH_OK |
| UAP-EV-20261130174738-65c0490a | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T17:47:38.090Z | HASH_OK |
| UAP-EV-20261130174738-b531d37a | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T17:47:38.209Z | HASH_OK |
| UAP-EV-20261130174742-5ff7150c | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T17:47:42.963Z | HASH_OK |
| UAP-EV-20261130174743-14e1ee1f | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T17:47:43.238Z | HASH_OK |
| UAP-EV-20261130174743-3c67bf24 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T17:47:43.878Z | HASH_OK |
| UAP-EV-20261130174743-6862d4e6 | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T17:47:43.612Z | HASH_OK |
| UAP-EV-20261130174743-6aac510e | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T17:47:43.127Z | HASH_OK |
| UAP-EV-20261130174743-796e13c0 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T17:47:43.099Z | HASH_OK |
| UAP-EV-20261130174743-b8296b8f | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T17:47:43.378Z | HASH_OK |
| UAP-EV-20261130174743-d9ab365d | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T17:47:43.548Z | HASH_OK |
| UAP-EV-20261130174743-edbb6be2 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T17:47:43.574Z | HASH_OK |
| UAP-EV-20261130174743-f7734fca | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T17:47:43.904Z | HASH_OK |
| UAP-EV-20261130174744-96429696 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T17:47:44.745Z | HASH_OK |
| UAP-EV-20261130174744-f0d85d89 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T17:47:44.578Z | HASH_OK |
| UAP-EV-20261130174818-17f287a3 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T17:48:18.853Z | HASH_OK |
| UAP-EV-20261130174818-1dd45e1f | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T17:48:18.822Z | HASH_OK |
| UAP-EV-20261130174818-869461e9 | validator_result | uap validate cross_platform.h5_integrity | 1 | 2026-11-30T17:48:18.714Z | HASH_OK |
| UAP-EV-20261130174826-c46eb689 | validator_result | uap validate delivery.deployment_integrity | 1 | 2026-11-30T17:48:26.720Z | HASH_OK |
| UAP-EV-20261130174827-78651411 | cli_command | uap validate --all | 1 | 2026-11-30T17:48:27.734Z | HASH_OK |
| UAP-EV-20261130174827-9db3e0dc | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T17:48:27.689Z | HASH_OK |
| UAP-EV-20261130174827-d3c39cdb | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T17:48:27.579Z | HASH_OK |
| UAP-EV-20261130174827-f24cc4d0 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T17:48:27.535Z | HASH_OK |
| UAP-EV-20261130175036-0c4c701a | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T17:50:36.869Z | HASH_OK |
| UAP-EV-20261130175037-dae888e5 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T17:50:37.477Z | HASH_OK |
| UAP-EV-20261130175037-e22e9895 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T17:50:37.353Z | HASH_OK |
| UAP-EV-20261130175038-0b6437fd | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T17:50:38.655Z | HASH_OK |
| UAP-EV-20261130175038-2aa7b1e6 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T17:50:38.682Z | HASH_OK |
| UAP-EV-20261130175038-311e8600 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T17:50:38.212Z | HASH_OK |
| UAP-EV-20261130175038-4410f5cc | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T17:50:38.463Z | HASH_OK |
| UAP-EV-20261130175038-64a29b29 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T17:50:38.797Z | HASH_OK |
| UAP-EV-20261130175038-697bd247 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T17:50:38.433Z | HASH_OK |
| UAP-EV-20261130175038-7a7795f2 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T17:50:38.301Z | HASH_OK |
| UAP-EV-20261130175038-95fd52b7 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T17:50:38.338Z | HASH_OK |
| UAP-EV-20261130175038-b912a8f9 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T17:50:38.258Z | HASH_OK |
| UAP-EV-20261130175038-ca8ecdbe | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T17:50:38.372Z | HASH_OK |
| UAP-EV-20261130175038-d565a02a | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T17:50:38.400Z | HASH_OK |
| UAP-EV-20261130175039-279fc3e2 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T17:50:39.741Z | HASH_OK |
| UAP-EV-20261130175039-647bf3e8 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T17:50:39.639Z | HASH_OK |
| UAP-EV-20261130175044-1c1c462c | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T17:50:44.829Z | HASH_OK |
| UAP-EV-20261130175044-507fe0ad | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T17:50:44.854Z | HASH_OK |
| UAP-EV-20261130175044-911281f0 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T17:50:44.946Z | HASH_OK |
| UAP-EV-20261130175044-9994b7ed | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T17:50:44.699Z | HASH_OK |
| UAP-EV-20261130175045-24f255e8 | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T17:50:45.257Z | HASH_OK |
| UAP-EV-20261130175045-2ccdbd92 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T17:50:45.220Z | HASH_OK |
| UAP-EV-20261130175045-68a82066 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T17:50:45.511Z | HASH_OK |
| UAP-EV-20261130175045-91ed2aaf | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T17:50:45.197Z | HASH_OK |
| UAP-EV-20261130175045-a9b791d8 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T17:50:45.050Z | HASH_OK |
| UAP-EV-20261130175045-dfdcfc44 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T17:50:45.485Z | HASH_OK |
| UAP-EV-20261130175046-6c9049ff | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T17:50:46.101Z | HASH_OK |
| UAP-EV-20261130175046-bdef3ab1 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T17:50:46.247Z | HASH_OK |
| UAP-EV-20261130175205-54cc9305 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T17:52:05.168Z | HASH_OK |
| UAP-EV-20261130175205-7d7fb6a9 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T17:52:05.273Z | HASH_OK |
| UAP-EV-20261130175205-e16366d0 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T17:52:05.244Z | HASH_OK |
| UAP-EV-20261130175211-b32dc4a8 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T17:52:11.567Z | HASH_OK |
| UAP-EV-20261130175212-77d7a966 | cli_command | uap validate --all | 0 | 2026-11-30T17:52:12.415Z | HASH_OK |
| UAP-EV-20261130175212-b75aa37d | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T17:52:12.377Z | HASH_OK |
| UAP-EV-20261130175212-c92d9e75 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T17:52:12.251Z | HASH_OK |
| UAP-EV-20261130175212-d1d885c6 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T17:52:12.290Z | HASH_OK |
| UAP-EV-20261130175230-2f1a11c4 | cli_command | uap status | 0 | 2026-11-30T17:52:30.211Z | HASH_OK |
| UAP-EV-20261130175306-c2aa0661 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T17:53:06.755Z | HASH_OK |
| UAP-EV-20261130175307-2319ca87 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T17:53:07.391Z | HASH_OK |
| UAP-EV-20261130175307-2b2497c9 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T17:53:07.410Z | HASH_OK |
| UAP-EV-20261130175307-413e198c | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T17:53:07.012Z | HASH_OK |
| UAP-EV-20261130175307-7a9f75ad | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T17:53:07.652Z | HASH_OK |
| UAP-EV-20261130175307-8127d1c3 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T17:53:07.441Z | HASH_OK |
| UAP-EV-20261130175307-9da80f38 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T17:53:07.366Z | HASH_OK |
| UAP-EV-20261130175307-accfee77 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T17:53:07.425Z | HASH_OK |
| UAP-EV-20261130175307-adbaf403 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T17:53:07.747Z | HASH_OK |
| UAP-EV-20261130175307-b87bfe4c | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T17:53:07.112Z | HASH_OK |
| UAP-EV-20261130175307-e76859d5 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T17:53:07.315Z | HASH_OK |
| UAP-EV-20261130175307-ea66ec86 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T17:53:07.340Z | HASH_OK |
| UAP-EV-20261130175307-fd73a13a | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T17:53:07.638Z | HASH_OK |
| UAP-EV-20261130175307-fe66deba | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T17:53:07.455Z | HASH_OK |
| UAP-EV-20261130175308-6f225bd4 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T17:53:08.755Z | HASH_OK |
| UAP-EV-20261130175308-7ce81769 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T17:53:08.658Z | HASH_OK |
| UAP-EV-20261130175312-02fa8fd9 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T17:53:12.662Z | HASH_OK |
| UAP-EV-20261130175312-0de1035c | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T17:53:12.755Z | HASH_OK |
| UAP-EV-20261130175312-209d9e09 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T17:53:12.543Z | HASH_OK |
| UAP-EV-20261130175312-53a81b76 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T17:53:12.853Z | HASH_OK |
| UAP-EV-20261130175312-5a05e358 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T17:53:12.989Z | HASH_OK |
| UAP-EV-20261130175312-af612d69 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T17:53:12.650Z | HASH_OK |
| UAP-EV-20261130175313-35395a53 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T17:53:13.983Z | HASH_OK |
| UAP-EV-20261130175313-919aba8c | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T17:53:13.002Z | HASH_OK |
| UAP-EV-20261130175313-9794f186 | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T17:53:13.024Z | HASH_OK |
| UAP-EV-20261130175313-cdcd64b7 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T17:53:13.263Z | HASH_OK |
| UAP-EV-20261130175313-f30eb4a0 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T17:53:13.251Z | HASH_OK |
| UAP-EV-20261130175314-8fe5ba93 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T17:53:14.132Z | HASH_OK |
| UAP-EV-20261130175433-60d37b91 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T17:54:33.506Z | HASH_OK |
| UAP-EV-20261130175433-c358e2a7 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T17:54:33.488Z | HASH_OK |
| UAP-EV-20261130175433-e1448028 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T17:54:33.396Z | HASH_OK |
| UAP-EV-20261130175441-8dcd1699 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T17:54:41.706Z | HASH_OK |
| UAP-EV-20261130175442-0d63db36 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T17:54:42.665Z | HASH_OK |
| UAP-EV-20261130175442-18b8a214 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T17:54:42.531Z | HASH_OK |
| UAP-EV-20261130175442-3d284d5e | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T17:54:42.575Z | HASH_OK |
| UAP-EV-20261130175442-dfef86fd | cli_command | uap audit | 0 | 2026-11-30T17:54:42.753Z | HASH_OK |
| UAP-EV-20261130175455-6bb1d6cc | cli_command | uap status | 0 | 2026-11-30T17:54:55.167Z | HASH_OK |
| UAP-EV-20261130181531-80ce4b81 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T18:15:31.506Z | HASH_OK |
| UAP-EV-20261130181532-af44463a | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T18:15:32.996Z | HASH_OK |
| UAP-EV-20261130181533-9a27e354 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T18:15:33.356Z | HASH_OK |
| UAP-EV-20261130181534-bdb2d887 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T18:15:34.834Z | HASH_OK |
| UAP-EV-20261130181534-f8c05bfb | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T18:15:34.576Z | HASH_OK |
| UAP-EV-20261130181535-060cee58 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T18:15:35.597Z | HASH_OK |
| UAP-EV-20261130181535-22c0c4b7 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T18:15:35.841Z | HASH_OK |
| UAP-EV-20261130181535-55b25bad | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T18:15:35.091Z | HASH_OK |
| UAP-EV-20261130181535-f2df34ae | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T18:15:35.348Z | HASH_OK |
| UAP-EV-20261130181536-4a8dfede | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T18:15:36.407Z | HASH_OK |
| UAP-EV-20261130181536-97f5a6e4 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T18:15:36.821Z | HASH_OK |
| UAP-EV-20261130181536-be46f64b | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T18:15:36.164Z | HASH_OK |
| UAP-EV-20261130181537-9fb0aa09 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T18:15:37.985Z | HASH_OK |
| UAP-EV-20261130181537-a5fe4504 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T18:15:37.645Z | HASH_OK |
| UAP-EV-20261130181539-79154e43 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T18:15:39.125Z | HASH_OK |
| UAP-EV-20261130181539-ea63f651 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T18:15:39.446Z | HASH_OK |
| UAP-EV-20261130181545-397eaa68 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T18:15:45.615Z | HASH_OK |
| UAP-EV-20261130181545-75613fdb | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T18:15:45.376Z | HASH_OK |
| UAP-EV-20261130181545-ef353166 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T18:15:45.941Z | HASH_OK |
| UAP-EV-20261130181545-febaeb9b | validator_result | uap validate development.dependency_integrity | 1 | 2026-11-30T18:15:45.025Z | HASH_OK |
| UAP-EV-20261130181546-886383d8 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T18:15:46.719Z | HASH_OK |
| UAP-EV-20261130181546-9a8472ec | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T18:15:46.956Z | HASH_OK |
| UAP-EV-20261130181546-fef67792 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T18:15:46.262Z | HASH_OK |
| UAP-EV-20261130181547-afce2021 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T18:15:47.863Z | HASH_OK |
| UAP-EV-20261130181548-1cdea3b9 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T18:15:48.323Z | HASH_OK |
| UAP-EV-20261130181709-af0afe61 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T18:17:09.314Z | HASH_OK |
| UAP-EV-20261130181710-3cee9b96 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T18:17:10.326Z | HASH_OK |
| UAP-EV-20261130181710-a3f988d4 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T18:17:10.590Z | HASH_OK |
| UAP-EV-20261130181719-0ce80456 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T18:17:19.403Z | HASH_OK |
| UAP-EV-20261130181720-c8877d31 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T18:17:20.756Z | HASH_OK |
| UAP-EV-20261130181720-f6003e08 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T18:17:20.494Z | HASH_OK |
| UAP-EV-20261130181721-79f5dbee | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T18:17:21.450Z | HASH_OK |
| UAP-EV-20261130181721-7dda01b4 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T18:17:21.721Z | HASH_OK |
| UAP-EV-20261130181721-d08b8fd3 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T18:17:21.078Z | HASH_OK |
| UAP-EV-20261130181722-8c96b145 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T18:17:22.208Z | HASH_OK |
| UAP-EV-20261130181727-6ff9eafb | task_step | step:probe.step1 | 0 | 2026-11-30T18:17:27.538Z | HASH_OK |
| UAP-EV-20261130181728-4dbc69de | task_step | step:probe.step1 | 0 | 2026-11-30T18:17:28.793Z | HASH_OK |
| UAP-EV-20261130181733-391c7668 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T18:17:33.166Z | HASH_OK |
| UAP-EV-20261130181745-80a9d1cb | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T18:17:45.826Z | HASH_OK |
| UAP-EV-20261130181746-39690431 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T18:17:46.125Z | HASH_OK |
| UAP-EV-20261130181746-9d41e510 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T18:17:46.979Z | HASH_OK |
| UAP-EV-20261130181746-a2aed115 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T18:17:46.248Z | HASH_OK |
| UAP-EV-20261130181746-cb4ed1c9 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T18:17:46.937Z | HASH_OK |
| UAP-EV-20261130181747-1491daac | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T18:17:47.249Z | HASH_OK |
| UAP-EV-20261130181747-22b23c4b | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T18:17:47.569Z | HASH_OK |
| UAP-EV-20261130181747-365bcbdf | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T18:17:47.117Z | HASH_OK |
| UAP-EV-20261130181747-397a687b | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T18:17:47.461Z | HASH_OK |
| UAP-EV-20261130181747-77872b44 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T18:17:47.157Z | HASH_OK |
| UAP-EV-20261130181747-7c83d7d0 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T18:17:47.221Z | HASH_OK |
| UAP-EV-20261130181747-9bcacb14 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T18:17:47.020Z | HASH_OK |
| UAP-EV-20261130181747-9dbfd5ee | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T18:17:47.432Z | HASH_OK |
| UAP-EV-20261130181747-a4d90d93 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T18:17:47.188Z | HASH_OK |
| UAP-EV-20261130181748-25b53fe1 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T18:17:48.515Z | HASH_OK |
| UAP-EV-20261130181748-a110fcfe | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T18:17:48.703Z | HASH_OK |
| UAP-EV-20261130181753-29b435a8 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T18:17:53.955Z | HASH_OK |
| UAP-EV-20261130181753-8e95a79e | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T18:17:53.982Z | HASH_OK |
| UAP-EV-20261130181753-a2f0ccca | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T18:17:53.827Z | HASH_OK |
| UAP-EV-20261130181754-148ee9e6 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T18:17:54.095Z | HASH_OK |
| UAP-EV-20261130181754-6e271d21 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T18:17:54.477Z | HASH_OK |
| UAP-EV-20261130181754-9ebc7f2e | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T18:17:54.451Z | HASH_OK |
| UAP-EV-20261130181754-b2d9645c | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T18:17:54.209Z | HASH_OK |
| UAP-EV-20261130181755-1bd7de14 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T18:17:55.141Z | HASH_OK |
| UAP-EV-20261130181755-c2a4500e | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T18:17:55.299Z | HASH_OK |
| UAP-EV-20261130181914-f4bd684a | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T18:19:14.915Z | HASH_OK |
| UAP-EV-20261130181915-3ba2d80d | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T18:19:15.056Z | HASH_OK |
| UAP-EV-20261130181915-86e6227a | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T18:19:15.095Z | HASH_OK |
| UAP-EV-20261130181926-a9c9b4a3 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T18:19:26.610Z | HASH_OK |
| UAP-EV-20261130181927-01ffe90a | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T18:19:27.713Z | HASH_OK |
| UAP-EV-20261130181927-abbde505 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T18:19:27.772Z | HASH_OK |
| UAP-EV-20261130181927-b9d358a0 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T18:19:27.915Z | HASH_OK |
| UAP-EV-20261130181928-0d9410c5 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T18:19:28.221Z | HASH_OK |
| UAP-EV-20261130181928-6ff20770 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T18:19:28.307Z | HASH_OK |
| UAP-EV-20261130181928-9c0f4afa | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T18:19:28.256Z | HASH_OK |
| UAP-EV-20261130182102-9a1c7178 | cli_command | uap status | 0 | 2026-11-30T18:21:02.755Z | HASH_OK |
| UAP-EV-20261130182919-10693406 | cli_command | uap build | 0 | 2026-11-30T18:29:19.167Z | HASH_OK |
| UAP-EV-20261130182924-06f78eaf | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T18:29:24.656Z | HASH_OK |
| UAP-EV-20261130182924-4423a9ae | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T18:29:24.734Z | HASH_OK |
| UAP-EV-20261130182924-66547a4e | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T18:29:24.722Z | HASH_OK |
| UAP-EV-20261130182924-739fdf9c | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T18:29:24.710Z | HASH_OK |
| UAP-EV-20261130182924-a28c8a7e | real_code_repair_result | — | 0 | 2026-11-30T18:29:24.771Z | HASH_OK |
| UAP-EV-20261130182924-a32e1aa9 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T18:29:24.747Z | HASH_OK |
| UAP-EV-20261130182924-f6a7643d | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T18:29:24.759Z | HASH_OK |
| UAP-EV-20261130183026-4995b953 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T18:30:26.424Z | HASH_OK |
| UAP-EV-20261130183026-5ea952e8 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T18:30:26.734Z | HASH_OK |
| UAP-EV-20261130183026-d14985ca | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T18:30:26.859Z | HASH_OK |
| UAP-EV-20261130183027-3209c66e | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T18:30:27.771Z | HASH_OK |
| UAP-EV-20261130183027-6763a7a8 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T18:30:27.886Z | HASH_OK |
| UAP-EV-20261130183027-683c9d35 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T18:30:27.946Z | HASH_OK |
| UAP-EV-20261130183027-6c66ae24 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T18:30:27.974Z | HASH_OK |
| UAP-EV-20261130183027-80dba43a | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T18:30:27.730Z | HASH_OK |
| UAP-EV-20261130183027-82de1c7b | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T18:30:27.814Z | HASH_OK |
| UAP-EV-20261130183027-bd28fd2e | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T18:30:27.916Z | HASH_OK |
| UAP-EV-20261130183027-f2a16fbb | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T18:30:27.850Z | HASH_OK |
| UAP-EV-20261130183028-0a7ccf22 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T18:30:28.308Z | HASH_OK |
| UAP-EV-20261130183028-6da0ae96 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T18:30:28.196Z | HASH_OK |
| UAP-EV-20261130183028-f38aa3e0 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T18:30:28.169Z | HASH_OK |
| UAP-EV-20261130183029-3e510848 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T18:30:29.250Z | HASH_OK |
| UAP-EV-20261130183029-52f44414 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T18:30:29.363Z | HASH_OK |
| UAP-EV-20261130183034-2b29a3a8 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T18:30:34.901Z | HASH_OK |
| UAP-EV-20261130183034-3ce30bff | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T18:30:34.410Z | HASH_OK |
| UAP-EV-20261130183034-686de5e3 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T18:30:34.543Z | HASH_OK |
| UAP-EV-20261130183034-973dd04f | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T18:30:34.288Z | HASH_OK |
| UAP-EV-20261130183034-cef70468 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T18:30:34.655Z | HASH_OK |
| UAP-EV-20261130183034-d09c7ad9 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T18:30:34.927Z | HASH_OK |
| UAP-EV-20261130183034-ef70c382 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T18:30:34.436Z | HASH_OK |
| UAP-EV-20261130183035-0383a717 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T18:30:35.579Z | HASH_OK |
| UAP-EV-20261130183035-0b502429 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T18:30:35.742Z | HASH_OK |
| UAP-EV-20261130183155-09a48bb8 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T18:31:55.798Z | HASH_OK |
| UAP-EV-20261130183155-12fee32e | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T18:31:55.886Z | HASH_OK |
| UAP-EV-20261130183155-cc0bf3df | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T18:31:55.915Z | HASH_OK |
| UAP-EV-20261130183204-3f03e10a | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T18:32:04.915Z | HASH_OK |
| UAP-EV-20261130183204-5618a0a9 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T18:32:04.873Z | HASH_OK |
| UAP-EV-20261130183204-7200bd83 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T18:32:04.102Z | HASH_OK |
| UAP-EV-20261130183205-28938fc0 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T18:32:05.196Z | HASH_OK |
| UAP-EV-20261130183205-9bcba737 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T18:32:05.237Z | HASH_OK |
| UAP-EV-20261130183205-c257401e | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T18:32:05.019Z | HASH_OK |
| UAP-EV-20261130183205-c5d5c2ec | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T18:32:05.168Z | HASH_OK |
| UAP-EV-20261130183210-999fdfea | task_step | step:probe.step1 | 0 | 2026-11-30T18:32:10.711Z | HASH_OK |
| UAP-EV-20261130183211-49bc1acb | task_step | step:probe.step1 | 0 | 2026-11-30T18:32:11.670Z | HASH_OK |
| UAP-EV-20261130183215-1b0400f0 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T18:32:15.866Z | HASH_OK |
| UAP-EV-20261130183221-8c7a2ea7 | task_step | step:probe.step1 | 0 | 2026-11-30T18:32:21.925Z | HASH_OK |
| UAP-EV-20261130183222-92312ba8 | task_step | step:probe.step1 | 0 | 2026-11-30T18:32:22.928Z | HASH_OK |
| UAP-EV-20261130183227-58013056 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T18:32:27.116Z | HASH_OK |
| UAP-EV-20261130183233-618d5e0d | task_step | step:probe.step1 | 0 | 2026-11-30T18:32:33.072Z | HASH_OK |
| UAP-EV-20261130183234-e66ad546 | task_step | step:probe.step1 | 0 | 2026-11-30T18:32:34.015Z | HASH_OK |
| UAP-EV-20261130183238-79af84f4 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T18:32:38.513Z | HASH_OK |
| UAP-EV-20261130183244-369a8fa9 | task_step | step:probe.step1 | 0 | 2026-11-30T18:32:44.995Z | HASH_OK |
| UAP-EV-20261130183244-4ad9f93b | task_step | step:probe.step1 | 0 | 2026-11-30T18:32:44.102Z | HASH_OK |
| UAP-EV-20261130183248-48542c2f | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T18:32:48.924Z | HASH_OK |
| UAP-EV-20261130183254-3c5d8d5d | task_step | step:probe.step1 | 0 | 2026-11-30T18:32:54.459Z | HASH_OK |
| UAP-EV-20261130183255-b7a91a17 | task_step | step:probe.step1 | 0 | 2026-11-30T18:32:55.380Z | HASH_OK |
| UAP-EV-20261130183259-50e3143b | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T18:32:59.345Z | HASH_OK |
| UAP-EV-20261130183301-1ef5cfa2 | task_result | uap task run UAP-TASK-HEALTH-20261130183300-1efbc559 | 0 | 2026-11-30T18:33:01.673Z | HASH_OK |
| UAP-EV-20261130183301-ed8aef53 | task_step | step:__health_step__ | 0 | 2026-11-30T18:33:01.045Z | HASH_OK |
| UAP-EV-20261130183303-0b4aeeca | task_step | step:probe.step1 | 0 | 2026-11-30T18:33:03.237Z | HASH_OK |
| UAP-EV-20261130183303-95ad5955 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130183302-b0272dbf | 0 | 2026-11-30T18:33:03.687Z | HASH_OK |
| UAP-EV-20261130183304-76014a2e | task_step | step:probe.step3 | 0 | 2026-11-30T18:33:04.307Z | HASH_OK |
| UAP-EV-20261130183304-78d79f76 | task_step | step:probe.step2 | 0 | 2026-11-30T18:33:04.104Z | HASH_OK |
| UAP-EV-20261130183304-a1e6d8e1 | task_result | uap task run UAP-TASK-INTERRUPT-20261130183302-b0272dbf | 0 | 2026-11-30T18:33:04.900Z | HASH_OK |
| UAP-EV-20261130183305-d2d6b32c | health_probe | evidence-engine.health() | 0 | 2026-11-30T18:33:05.289Z | HASH_OK |
| UAP-EV-20261130183305-ff63e598 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130183302-b0272dbf | 0 | 2026-11-30T18:33:05.273Z | HASH_OK |
| UAP-EV-20261130183306-ace7f1ac | task_step | step:probe.step1 | 0 | 2026-11-30T18:33:06.499Z | HASH_OK |
| UAP-EV-20261130183307-24f7a951 | task_step | step:probe.step2 | 0 | 2026-11-30T18:33:07.473Z | HASH_OK |
| UAP-EV-20261130183307-abf90c90 | task_step | step:probe.step3 | 0 | 2026-11-30T18:33:07.686Z | HASH_OK |
| UAP-EV-20261130183307-f0718e1d | recovery | uap task resume UAP-TASK-INTERRUPT-20261130183305-ba8f744d | 0 | 2026-11-30T18:33:07.055Z | HASH_OK |
| UAP-EV-20261130183308-190c9676 | task_result | uap task run UAP-TASK-INTERRUPT-20261130183305-ba8f744d | 0 | 2026-11-30T18:33:08.281Z | HASH_OK |
| UAP-EV-20261130183308-b15f0b7a | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130183305-ba8f744d | 0 | 2026-11-30T18:33:08.694Z | HASH_OK |
| UAP-EV-20261130183309-260c63cb | task_result | uap task run UAP-TASK-TEST-20261130183308-9f3f1269 | 0 | 2026-11-30T18:33:09.788Z | HASH_OK |
| UAP-EV-20261130183309-f3aeb197 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T18:33:09.188Z | HASH_OK |
| UAP-EV-20261130183310-d45476b6 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T18:33:10.580Z | HASH_OK |
| UAP-EV-20261130183311-7b4b0081 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T18:33:11.616Z | HASH_OK |
| UAP-EV-20261130183311-ddb81d62 | task_result | uap task run UAP-TASK-TEST-20261130183310-2bfdacda | 1 | 2026-11-30T18:33:11.208Z | HASH_OK |
| UAP-EV-20261130183312-0ae21f0a | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T18:33:12.787Z | HASH_OK |
| UAP-EV-20261130183312-20325e62 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T18:33:12.997Z | HASH_OK |
| UAP-EV-20261130183312-2cca59b3 | task_step | step:test_idempotency | 0 | 2026-11-30T18:33:12.801Z | HASH_OK |
| UAP-EV-20261130183312-309e2f4c | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T18:33:12.352Z | HASH_OK |
| UAP-EV-20261130183312-532ea201 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T18:33:12.149Z | HASH_OK |
| UAP-EV-20261130183312-9db4f5e3 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T18:33:12.137Z | HASH_OK |
| UAP-EV-20261130183312-a98a15d5 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T18:33:12.575Z | HASH_OK |
| UAP-EV-20261130183312-ab83f0f5 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T18:33:12.366Z | HASH_OK |
| UAP-EV-20261130183312-b39e55f7 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T18:33:12.563Z | HASH_OK |
| UAP-EV-20261130183313-3e26fa4c | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T18:33:13.661Z | HASH_OK |
| UAP-EV-20261130183313-a46bef85 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T18:33:13.215Z | HASH_OK |
| UAP-EV-20261130183313-a4f55075 | task_step | step:verify_reconciliation | 0 | 2026-11-30T18:33:13.676Z | HASH_OK |
| UAP-EV-20261130183313-bc4948cf | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T18:33:13.229Z | HASH_OK |
| UAP-EV-20261130183313-c4f30887 | task_step | step:test_failure_recovery | 0 | 2026-11-30T18:33:13.440Z | HASH_OK |
| UAP-EV-20261130183313-cafddb4f | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T18:33:13.426Z | HASH_OK |
| UAP-EV-20261130183313-e8aa16e3 | task_step | step:test_concurrency | 0 | 2026-11-30T18:33:13.009Z | HASH_OK |
| UAP-EV-20261130183314-9eeb31b6 | task_result | uap task run UAP-TASK-20261130183311-f423e35c | 0 | 2026-11-30T18:33:14.293Z | HASH_OK |
| UAP-EV-20261130183325-8b162f92 | cli_command | uap test --all | 0 | 2026-11-30T18:33:25.358Z | HASH_OK |
| UAP-EV-20261130183325-c253b065 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T18:33:25.298Z | HASH_OK |
| UAP-EV-20261130183357-3881ffa0 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T18:33:57.858Z | HASH_OK |
| UAP-EV-20261130183357-908fef08 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T18:33:57.508Z | HASH_OK |
| UAP-EV-20261130183358-9626ffe5 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T18:33:58.001Z | HASH_OK |
| UAP-EV-20261130183359-01f14a20 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T18:33:59.299Z | HASH_OK |
| UAP-EV-20261130183359-07c1908b | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T18:33:59.192Z | HASH_OK |
| UAP-EV-20261130183359-0d6af6c2 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T18:33:59.527Z | HASH_OK |
| UAP-EV-20261130183359-22c693fb | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T18:33:59.702Z | HASH_OK |
| UAP-EV-20261130183359-55e23bf6 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T18:33:59.004Z | HASH_OK |
| UAP-EV-20261130183359-73b789a6 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T18:33:59.267Z | HASH_OK |
| UAP-EV-20261130183359-7ecea50c | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T18:33:59.563Z | HASH_OK |
| UAP-EV-20261130183359-8eefa387 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T18:33:59.229Z | HASH_OK |
| UAP-EV-20261130183359-96eb8b33 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T18:33:59.110Z | HASH_OK |
| UAP-EV-20261130183359-ab1de513 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T18:33:59.152Z | HASH_OK |
| UAP-EV-20261130183359-f308b467 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T18:33:59.061Z | HASH_OK |
| UAP-EV-20261130183400-89e236f4 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T18:34:00.900Z | HASH_OK |
| UAP-EV-20261130183401-8bc42a5c | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T18:34:01.030Z | HASH_OK |
| UAP-EV-20261130183405-8d11dacc | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T18:34:05.995Z | HASH_OK |
| UAP-EV-20261130183405-a11e8b52 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T18:34:05.819Z | HASH_OK |
| UAP-EV-20261130183405-c3b589ba | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T18:34:05.969Z | HASH_OK |
| UAP-EV-20261130183406-049c97b8 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T18:34:06.448Z | HASH_OK |
| UAP-EV-20261130183406-07fcc4e5 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T18:34:06.108Z | HASH_OK |
| UAP-EV-20261130183406-4223daf7 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T18:34:06.720Z | HASH_OK |
| UAP-EV-20261130183406-8d106c4c | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T18:34:06.693Z | HASH_OK |
| UAP-EV-20261130183406-8f8ca15a | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T18:34:06.382Z | HASH_OK |
| UAP-EV-20261130183406-9efc0689 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T18:34:06.410Z | HASH_OK |
| UAP-EV-20261130183406-fbf278c9 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T18:34:06.222Z | HASH_OK |
| UAP-EV-20261130183407-14bd6834 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T18:34:07.570Z | HASH_OK |
| UAP-EV-20261130183407-e3e47dc4 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T18:34:07.410Z | HASH_OK |
| UAP-EV-20261130183527-4323b3a2 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T18:35:27.771Z | HASH_OK |
| UAP-EV-20261130183527-8bbe4364 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T18:35:27.801Z | HASH_OK |
| UAP-EV-20261130183527-cc824377 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T18:35:27.681Z | HASH_OK |
| UAP-EV-20261130183536-38e6c48b | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T18:35:36.347Z | HASH_OK |
| UAP-EV-20261130183537-9f214165 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T18:35:37.132Z | HASH_OK |
| UAP-EV-20261130183537-a9c5b4fb | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T18:35:37.174Z | HASH_OK |
| UAP-EV-20261130183537-fe8f7683 | cli_command | uap validate --all | 1 | 2026-11-30T18:35:37.333Z | HASH_OK |
| UAP-EV-20261130183537-fe9b4994 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T18:35:37.289Z | HASH_OK |
| UAP-EV-20261130184021-2fc3e716 | cli_command | uap verify-visual | 1 | 2026-11-30T18:40:21.221Z | HASH_OK |
| UAP-EV-20261130184021-8c1c5799 | capability_card | uap verify-visual (npx playwright test --config e2e/visual/playwright.config.ts) | 1 | 2026-11-30T18:40:21.207Z | HASH_OK |
| UAP-EV-20261130184353-77966dd3 | cli_command | uap verify-e2e | 1 | 2026-11-30T18:43:53.602Z | HASH_OK |
| UAP-EV-20261130184353-c3213db9 | capability_card | uap verify-e2e (playwright axe + business) | 1 | 2026-11-30T18:43:53.589Z | HASH_OK |
| UAP-EV-20261130184408-7e2c48ed | capability_card | uap verify-database (go test ./model/ -run TestPhase2DB\|TestIsolatedDB\|TestPhase2FK\|TestSchemaMigration\|TestEnsureSQLite\|TestPhase2EvidenceMarkers\|TestPhase2BusinessFunctions -count=1 -json) | 0 | 2026-11-30T18:44:08.139Z | HASH_OK |
| UAP-EV-20261130184408-c1f8c1d0 | cli_command | uap verify-database | 0 | 2026-11-30T18:44:08.152Z | HASH_OK |
| UAP-EV-20261130184413-6fa1df70 | capability_card | uap verify-payment (go test ./service/paymentsandbox/ -run Test -count=1 -json) | 0 | 2026-11-30T18:44:13.094Z | HASH_OK |
| UAP-EV-20261130184413-dedbd20d | cli_command | uap verify-payment | 0 | 2026-11-30T18:44:13.107Z | HASH_OK |
| UAP-EV-20261130184453-ae72d143 | capability_card | uap verify-security (business negative tests + gitleaks) | 0 | 2026-11-30T18:44:53.993Z | HASH_OK |
| UAP-EV-20261130184454-8857a4f9 | cli_command | uap verify-security | 0 | 2026-11-30T18:44:54.016Z | HASH_OK |
| UAP-EV-20261130184515-4a9c4bcd | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T18:45:15.708Z | HASH_OK |
| UAP-EV-20261130184515-d616850a | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T18:45:15.833Z | HASH_OK |
| UAP-EV-20261130184515-ffac2b8a | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T18:45:15.403Z | HASH_OK |
| UAP-EV-20261130184516-0b55fc59 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T18:45:16.783Z | HASH_OK |
| UAP-EV-20261130184516-2e9b40f5 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T18:45:16.853Z | HASH_OK |
| UAP-EV-20261130184516-657a5f55 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T18:45:16.818Z | HASH_OK |
| UAP-EV-20261130184516-7def1639 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T18:45:16.695Z | HASH_OK |
| UAP-EV-20261130184516-8371663d | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T18:45:16.881Z | HASH_OK |
| UAP-EV-20261130184516-b07604c6 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T18:45:16.915Z | HASH_OK |
| UAP-EV-20261130184516-c01fe8af | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T18:45:16.740Z | HASH_OK |
| UAP-EV-20261130184516-f9a08bf7 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T18:45:16.942Z | HASH_OK |
| UAP-EV-20261130184517-1386bb4b | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T18:45:17.272Z | HASH_OK |
| UAP-EV-20261130184517-7a66cb72 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T18:45:17.163Z | HASH_OK |
| UAP-EV-20261130184517-e0885603 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T18:45:17.136Z | HASH_OK |
| UAP-EV-20261130184518-43007c5e | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T18:45:18.316Z | HASH_OK |
| UAP-EV-20261130184518-c5f9b5e0 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T18:45:18.205Z | HASH_OK |
| UAP-EV-20261130184523-10f6dfb5 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T18:45:23.990Z | HASH_OK |
| UAP-EV-20261130184523-6b779f20 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T18:45:23.703Z | HASH_OK |
| UAP-EV-20261130184523-6e517d32 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T18:45:23.869Z | HASH_OK |
| UAP-EV-20261130184523-f36d7e99 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T18:45:23.840Z | HASH_OK |
| UAP-EV-20261130184524-93bcdf37 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T18:45:24.680Z | HASH_OK |
| UAP-EV-20261130184524-a144c6ce | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T18:45:24.636Z | HASH_OK |
| UAP-EV-20261130184524-c8818bfd | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T18:45:24.119Z | HASH_OK |
| UAP-EV-20261130184525-25829d30 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T18:45:25.640Z | HASH_OK |
| UAP-EV-20261130184525-43988fef | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T18:45:25.844Z | HASH_OK |
| UAP-EV-20261130184646-1499310e | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T18:46:46.769Z | HASH_OK |
| UAP-EV-20261130184646-c55dc8d2 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T18:46:46.645Z | HASH_OK |
| UAP-EV-20261130184646-ca591531 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T18:46:46.802Z | HASH_OK |
| UAP-EV-20261130184655-bed73830 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T18:46:55.808Z | HASH_OK |
| UAP-EV-20261130184656-6c1023ff | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T18:46:56.981Z | HASH_OK |
| UAP-EV-20261130184656-944d3439 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T18:46:56.792Z | HASH_OK |
| UAP-EV-20261130184656-a1d5126c | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T18:46:56.637Z | HASH_OK |
| UAP-EV-20261130184656-cbb5926b | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T18:46:56.681Z | HASH_OK |
| UAP-EV-20261130184656-d33a9a20 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T18:46:56.950Z | HASH_OK |
| UAP-EV-20261130184657-71f5f3d4 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T18:46:57.021Z | HASH_OK |
| UAP-EV-20261130184702-99987fa8 | task_step | step:probe.step1 | 0 | 2026-11-30T18:47:02.361Z | HASH_OK |
| UAP-EV-20261130184703-edce1892 | task_step | step:probe.step1 | 0 | 2026-11-30T18:47:03.281Z | HASH_OK |
| UAP-EV-20261130184707-d1944a3b | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T18:47:07.477Z | HASH_OK |
| UAP-EV-20261130184708-3e13aa1a | requirement_behavior_verification | go test ./service/paymentsandbox/ -count=1 -v -run TestDuplicateNotificationIsIdempotent\|TestSignatureVerificationRejectsTampered\|TestOrderQueryFourState\|TestRefundStatusIdempotent\|TestAmountSnapshotMismatchRejected | 0 | 2026-11-30T18:47:08.276Z | HASH_OK |
| UAP-EV-20261130184708-515d53a7 | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-11-30T18:47:08.317Z | HASH_OK |
| UAP-EV-20261130184708-c9a93db4 | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-11-30T18:47:08.303Z | HASH_OK |
| UAP-EV-20261130184710-bbc20130 | cli_command | uap verify-requirements | 0 | 2026-11-30T18:47:10.520Z | HASH_OK |
| UAP-EV-20261130184712-f83b8ddc | uap_real_code_repair_e2e | node .uap/tools/real-repair-e2e.mjs && node .uap/tools/independent-regression-e2e.mjs /var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uap-rrepair-r4tfs3 60000 | 0 | 2026-11-30T18:47:12.079Z | HASH_OK |
| UAP-EV-20261130184715-81987165 | cli_command | uap report --final | 0 | 2026-11-30T18:47:15.232Z | HASH_OK |
| UAP-EV-20261130184722-d54e3391 | cli_command | uap accept | 1 | 2026-11-30T18:47:22.431Z | HASH_OK |
| UAP-EV-20261130184722-df0c9153 | cli_command | uap status --json | 0 | 2026-11-30T18:47:22.400Z | HASH_OK |
| UAP-EV-20261130185050-d18a83fd | cli_command | uap build | 1 | 2026-11-30T18:50:50.939Z | HASH_OK |
| UAP-EV-20261130185200-6a39b726 | cli_command | uap build | 1 | 2026-11-30T18:52:00.596Z | HASH_OK |
| UAP-EV-20261130185600-ae410735 | task_step | step:__health_step__ | 0 | 2026-11-30T18:56:00.709Z | HASH_OK |
| UAP-EV-20261130185601-fac4b168 | task_result | uap task run UAP-TASK-HEALTH-20261130185600-b1c09148 | 0 | 2026-11-30T18:56:01.358Z | HASH_OK |
| UAP-EV-20261130185602-8f8455c7 | task_step | step:probe.step1 | 0 | 2026-11-30T18:56:02.916Z | HASH_OK |
| UAP-EV-20261130185603-29d6354d | task_step | step:probe.step3 | 0 | 2026-11-30T18:56:03.980Z | HASH_OK |
| UAP-EV-20261130185603-acc2b7b9 | task_step | step:probe.step2 | 0 | 2026-11-30T18:56:03.778Z | HASH_OK |
| UAP-EV-20261130185603-bf513355 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130185602-a742105b | 0 | 2026-11-30T18:56:03.360Z | HASH_OK |
| UAP-EV-20261130185604-2c24a8f0 | task_result | uap task run UAP-TASK-INTERRUPT-20261130185602-a742105b | 0 | 2026-11-30T18:56:04.550Z | HASH_OK |
| UAP-EV-20261130185604-6432859c | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130185602-a742105b | 0 | 2026-11-30T18:56:04.922Z | HASH_OK |
| UAP-EV-20261130185604-edca0da7 | health_probe | evidence-engine.health() | 0 | 2026-11-30T18:56:04.938Z | HASH_OK |
| UAP-EV-20261130185605-46fb1a1a | task_step | step:probe.step1 | 0 | 2026-11-30T18:56:05.687Z | HASH_OK |
| UAP-EV-20261130185605-ec5fa956 | runtime_start | uap doctor | 0 | 2026-11-30T18:56:05.015Z | HASH_OK |
| UAP-EV-20261130185606-0dea0b01 | task_step | step:probe.step2 | 0 | 2026-11-30T18:56:06.682Z | HASH_OK |
| UAP-EV-20261130185606-1fb7a8c7 | task_step | step:probe.step3 | 0 | 2026-11-30T18:56:06.920Z | HASH_OK |
| UAP-EV-20261130185606-bb81ebb1 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130185605-124c8e1b | 0 | 2026-11-30T18:56:06.261Z | HASH_OK |
| UAP-EV-20261130185607-6000ff92 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130185605-124c8e1b | 0 | 2026-11-30T18:56:07.906Z | HASH_OK |
| UAP-EV-20261130185607-64af1897 | task_result | uap task run UAP-TASK-INTERRUPT-20261130185605-124c8e1b | 0 | 2026-11-30T18:56:07.526Z | HASH_OK |
| UAP-EV-20261130185607-e293bc2c | cli_command | uap doctor | 0 | 2026-11-30T18:56:07.931Z | HASH_OK |
| UAP-EV-20261130185728-871c7b8c | cli_command | uap build | 0 | 2026-11-30T18:57:28.955Z | HASH_OK |
| UAP-EV-20261130185734-0e5b319e | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T18:57:34.632Z | HASH_OK |
| UAP-EV-20261130185734-154bab8e | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T18:57:34.530Z | HASH_OK |
| UAP-EV-20261130185734-363f627e | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T18:57:34.620Z | HASH_OK |
| UAP-EV-20261130185734-5a2adf69 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T18:57:34.608Z | HASH_OK |
| UAP-EV-20261130185734-7400cb1c | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T18:57:34.596Z | HASH_OK |
| UAP-EV-20261130185734-c6197883 | real_code_repair_result | — | 0 | 2026-11-30T18:57:34.644Z | HASH_OK |
| UAP-EV-20261130185734-fc0ffa58 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T18:57:34.583Z | HASH_OK |
| UAP-EV-20261130185836-3a225caa | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T18:58:36.735Z | HASH_OK |
| UAP-EV-20261130185837-66dd61c5 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T18:58:37.037Z | HASH_OK |
| UAP-EV-20261130185837-cd690b6d | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T18:58:37.164Z | HASH_OK |
| UAP-EV-20261130185838-017b78fa | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T18:58:38.348Z | HASH_OK |
| UAP-EV-20261130185838-084b0507 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T18:58:38.382Z | HASH_OK |
| UAP-EV-20261130185838-644a5a30 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T18:58:38.250Z | HASH_OK |
| UAP-EV-20261130185838-6cf9b77e | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T18:58:38.585Z | HASH_OK |
| UAP-EV-20261130185838-8bd6f90f | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T18:58:38.288Z | HASH_OK |
| UAP-EV-20261130185838-930c5ac1 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T18:58:38.612Z | HASH_OK |
| UAP-EV-20261130185838-a706cfde | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T18:58:38.318Z | HASH_OK |
| UAP-EV-20261130185838-a8cb5037 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T18:58:38.406Z | HASH_OK |
| UAP-EV-20261130185838-b95ed50b | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T18:58:38.122Z | HASH_OK |
| UAP-EV-20261130185838-be71892e | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T18:58:38.211Z | HASH_OK |
| UAP-EV-20261130185838-ec1a3d6d | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T18:58:38.728Z | HASH_OK |
| UAP-EV-20261130185839-30f2507e | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T18:58:39.745Z | HASH_OK |
| UAP-EV-20261130185839-642964f9 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T18:58:39.857Z | HASH_OK |
| UAP-EV-20261130185844-2927755c | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T18:58:44.716Z | HASH_OK |
| UAP-EV-20261130185844-926c147c | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T18:58:44.910Z | HASH_OK |
| UAP-EV-20261130185844-fd0ec240 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T18:58:44.881Z | HASH_OK |
| UAP-EV-20261130185845-57c1344e | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T18:58:45.423Z | HASH_OK |
| UAP-EV-20261130185845-737368c0 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T18:58:45.018Z | HASH_OK |
| UAP-EV-20261130185845-988890c1 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T18:58:45.448Z | HASH_OK |
| UAP-EV-20261130185845-9e34fe37 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T18:58:45.143Z | HASH_OK |
| UAP-EV-20261130185846-237ec7b7 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T18:58:46.120Z | HASH_OK |
| UAP-EV-20261130185846-58fcf715 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T18:58:46.287Z | HASH_OK |
| UAP-EV-20261130190006-4506c5ee | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T19:00:06.687Z | HASH_OK |
| UAP-EV-20261130190006-48dc2c68 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T19:00:06.765Z | HASH_OK |
| UAP-EV-20261130190006-9faf2934 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T19:00:06.796Z | HASH_OK |
| UAP-EV-20261130190015-ec43fbf2 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T19:00:15.544Z | HASH_OK |
| UAP-EV-20261130190016-48731b94 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T19:00:16.397Z | HASH_OK |
| UAP-EV-20261130190016-4b69a1e1 | validator_result | uap validate quality.qe_traceability_integrity | 1 | 2026-11-30T19:00:16.674Z | HASH_OK |
| UAP-EV-20261130190016-5e25f959 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T19:00:16.702Z | HASH_OK |
| UAP-EV-20261130190016-a3546099 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T19:00:16.350Z | HASH_OK |
| UAP-EV-20261130190016-abf012f3 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T19:00:16.743Z | HASH_OK |
| UAP-EV-20261130190016-df40fbb5 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T19:00:16.504Z | HASH_OK |
| UAP-EV-20261130190022-f559104b | task_step | step:probe.step1 | 0 | 2026-11-30T19:00:22.296Z | HASH_OK |
| UAP-EV-20261130190023-0ec5ad67 | task_step | step:probe.step1 | 0 | 2026-11-30T19:00:23.289Z | HASH_OK |
| UAP-EV-20261130190027-021f118b | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:00:27.535Z | HASH_OK |
| UAP-EV-20261130190033-f7d87548 | task_step | step:probe.step1 | 0 | 2026-11-30T19:00:33.942Z | HASH_OK |
| UAP-EV-20261130190034-1f4b92aa | task_step | step:probe.step1 | 0 | 2026-11-30T19:00:34.872Z | HASH_OK |
| UAP-EV-20261130190039-e413b458 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:00:39.034Z | HASH_OK |
| UAP-EV-20261130190045-4e5ac37f | task_step | step:probe.step1 | 0 | 2026-11-30T19:00:45.533Z | HASH_OK |
| UAP-EV-20261130190046-41001cc1 | task_step | step:probe.step1 | 0 | 2026-11-30T19:00:46.452Z | HASH_OK |
| UAP-EV-20261130190050-f067bafd | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:00:50.693Z | HASH_OK |
| UAP-EV-20261130190057-832fa761 | task_step | step:probe.step1 | 0 | 2026-11-30T19:00:57.127Z | HASH_OK |
| UAP-EV-20261130190058-5b0d7be4 | task_step | step:probe.step1 | 0 | 2026-11-30T19:00:58.107Z | HASH_OK |
| UAP-EV-20261130190102-85e48310 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:01:02.535Z | HASH_OK |
| UAP-EV-20261130190108-25fbf394 | task_step | step:probe.step1 | 0 | 2026-11-30T19:01:08.836Z | HASH_OK |
| UAP-EV-20261130190109-e122d301 | task_step | step:probe.step1 | 0 | 2026-11-30T19:01:09.755Z | HASH_OK |
| UAP-EV-20261130190113-95739a32 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:01:13.966Z | HASH_OK |
| UAP-EV-20261130190115-5a04bc35 | task_step | step:__health_step__ | 0 | 2026-11-30T19:01:15.651Z | HASH_OK |
| UAP-EV-20261130190116-b147a469 | task_result | uap task run UAP-TASK-HEALTH-20261130190115-8b8a3574 | 0 | 2026-11-30T19:01:16.364Z | HASH_OK |
| UAP-EV-20261130190118-14a11b1a | task_step | step:probe.step2 | 0 | 2026-11-30T19:01:18.959Z | HASH_OK |
| UAP-EV-20261130190118-1d9f772e | recovery | uap task resume UAP-TASK-INTERRUPT-20261130190117-49dbca67 | 0 | 2026-11-30T19:01:18.540Z | HASH_OK |
| UAP-EV-20261130190118-f2fa8e7b | task_step | step:probe.step1 | 0 | 2026-11-30T19:01:18.089Z | HASH_OK |
| UAP-EV-20261130190119-0123b781 | task_step | step:probe.step3 | 0 | 2026-11-30T19:01:19.154Z | HASH_OK |
| UAP-EV-20261130190119-92027577 | task_result | uap task run UAP-TASK-INTERRUPT-20261130190117-49dbca67 | 0 | 2026-11-30T19:01:19.772Z | HASH_OK |
| UAP-EV-20261130190120-48557f1d | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130190117-49dbca67 | 0 | 2026-11-30T19:01:20.200Z | HASH_OK |
| UAP-EV-20261130190120-580d5b40 | health_probe | evidence-engine.health() | 0 | 2026-11-30T19:01:20.216Z | HASH_OK |
| UAP-EV-20261130190121-3c84dff1 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130190120-16b5d50b | 0 | 2026-11-30T19:01:21.745Z | HASH_OK |
| UAP-EV-20261130190121-4a5b77da | task_step | step:probe.step1 | 0 | 2026-11-30T19:01:21.296Z | HASH_OK |
| UAP-EV-20261130190122-57608554 | task_step | step:probe.step2 | 0 | 2026-11-30T19:01:22.165Z | HASH_OK |
| UAP-EV-20261130190122-c2fc1a95 | task_result | uap task run UAP-TASK-INTERRUPT-20261130190120-16b5d50b | 0 | 2026-11-30T19:01:22.965Z | HASH_OK |
| UAP-EV-20261130190122-eff79577 | task_step | step:probe.step3 | 0 | 2026-11-30T19:01:22.375Z | HASH_OK |
| UAP-EV-20261130190123-66003989 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T19:01:23.840Z | HASH_OK |
| UAP-EV-20261130190123-70e7c71e | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130190120-16b5d50b | 0 | 2026-11-30T19:01:23.343Z | HASH_OK |
| UAP-EV-20261130190124-fc60c618 | task_result | uap task run UAP-TASK-TEST-20261130190123-ac0fc907 | 0 | 2026-11-30T19:01:24.531Z | HASH_OK |
| UAP-EV-20261130190125-afa61528 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T19:01:25.431Z | HASH_OK |
| UAP-EV-20261130190126-c0b2058a | task_result | uap task run UAP-TASK-TEST-20261130190124-2842465e | 1 | 2026-11-30T19:01:26.055Z | HASH_OK |
| UAP-EV-20261130190126-c73afea8 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T19:01:26.520Z | HASH_OK |
| UAP-EV-20261130190127-2dafb4d4 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T19:01:27.775Z | HASH_OK |
| UAP-EV-20261130190127-808bdcd8 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T19:01:27.058Z | HASH_OK |
| UAP-EV-20261130190127-9d2607ff | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T19:01:27.563Z | HASH_OK |
| UAP-EV-20261130190127-b867362a | task_step | step:test_idempotency | 0 | 2026-11-30T19:01:27.787Z | HASH_OK |
| UAP-EV-20261130190127-d42d05b6 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T19:01:27.351Z | HASH_OK |
| UAP-EV-20261130190127-d7e57916 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T19:01:27.550Z | HASH_OK |
| UAP-EV-20261130190127-dff4c9dd | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T19:01:27.338Z | HASH_OK |
| UAP-EV-20261130190127-fe33fea7 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T19:01:27.070Z | HASH_OK |
| UAP-EV-20261130190128-16e738c4 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T19:01:28.053Z | HASH_OK |
| UAP-EV-20261130190128-2bee9cf8 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T19:01:28.820Z | HASH_OK |
| UAP-EV-20261130190128-72df03e6 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T19:01:28.310Z | HASH_OK |
| UAP-EV-20261130190128-9c6c97a5 | task_step | step:test_concurrency | 0 | 2026-11-30T19:01:28.064Z | HASH_OK |
| UAP-EV-20261130190128-a193510a | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T19:01:28.526Z | HASH_OK |
| UAP-EV-20261130190128-b7ef8745 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T19:01:28.294Z | HASH_OK |
| UAP-EV-20261130190128-bd990a8f | task_step | step:verify_reconciliation | 0 | 2026-11-30T19:01:28.832Z | HASH_OK |
| UAP-EV-20261130190128-cfea2f1a | task_step | step:test_failure_recovery | 0 | 2026-11-30T19:01:28.538Z | HASH_OK |
| UAP-EV-20261130190129-f39d8b30 | task_result | uap task run UAP-TASK-20261130190126-3877a8ee | 0 | 2026-11-30T19:01:29.449Z | HASH_OK |
| UAP-EV-20261130190141-19328a5b | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-11-30T19:01:41.289Z | HASH_OK |
| UAP-EV-20261130190141-df4e7988 | cli_command | uap test --all | 1 | 2026-11-30T19:01:41.345Z | HASH_OK |
| UAP-EV-20261130190308-05f50094 | cli_command | uap build | 0 | 2026-11-30T19:03:08.710Z | HASH_OK |
| UAP-EV-20261130190314-11d26d70 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T19:03:14.257Z | HASH_OK |
| UAP-EV-20261130190314-3ae592fc | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T19:03:14.306Z | HASH_OK |
| UAP-EV-20261130190314-7a47fd74 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:03:14.270Z | HASH_OK |
| UAP-EV-20261130190314-7d7aad02 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:03:14.294Z | HASH_OK |
| UAP-EV-20261130190314-cd35b1da | real_code_repair_result | — | 0 | 2026-11-30T19:03:14.318Z | HASH_OK |
| UAP-EV-20261130190314-d4b6bd46 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T19:03:14.203Z | HASH_OK |
| UAP-EV-20261130190314-f49b056b | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T19:03:14.282Z | HASH_OK |
| UAP-EV-20261130190416-58584024 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T19:04:16.942Z | HASH_OK |
| UAP-EV-20261130190416-5912c51b | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T19:04:16.818Z | HASH_OK |
| UAP-EV-20261130190416-78fbc8cd | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T19:04:16.518Z | HASH_OK |
| UAP-EV-20261130190417-0c7b3bc2 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T19:04:17.820Z | HASH_OK |
| UAP-EV-20261130190417-3980903c | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T19:04:17.951Z | HASH_OK |
| UAP-EV-20261130190417-60d6babb | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T19:04:17.911Z | HASH_OK |
| UAP-EV-20261130190417-7e7fadc3 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T19:04:17.869Z | HASH_OK |
| UAP-EV-20261130190418-13ab463f | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T19:04:18.328Z | HASH_OK |
| UAP-EV-20261130190418-24b109a4 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T19:04:18.295Z | HASH_OK |
| UAP-EV-20261130190418-391981f3 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T19:04:18.009Z | HASH_OK |
| UAP-EV-20261130190418-516d2552 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T19:04:18.072Z | HASH_OK |
| UAP-EV-20261130190418-83041e67 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T19:04:18.040Z | HASH_OK |
| UAP-EV-20261130190418-d309a116 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T19:04:18.501Z | HASH_OK |
| UAP-EV-20261130190418-e94ba69d | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T19:04:18.099Z | HASH_OK |
| UAP-EV-20261130190419-0d38cd18 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T19:04:19.428Z | HASH_OK |
| UAP-EV-20261130190419-4cf40611 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T19:04:19.540Z | HASH_OK |
| UAP-EV-20261130190423-15eaec23 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T19:04:23.862Z | HASH_OK |
| UAP-EV-20261130190423-42a63360 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T19:04:23.737Z | HASH_OK |
| UAP-EV-20261130190423-470cf1b7 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T19:04:23.889Z | HASH_OK |
| UAP-EV-20261130190423-76db208e | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T19:04:23.997Z | HASH_OK |
| UAP-EV-20261130190424-2d476796 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T19:04:24.380Z | HASH_OK |
| UAP-EV-20261130190424-384b0724 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T19:04:24.113Z | HASH_OK |
| UAP-EV-20261130190424-ef054dde | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T19:04:24.354Z | HASH_OK |
| UAP-EV-20261130190425-6c292c96 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T19:04:25.044Z | HASH_OK |
| UAP-EV-20261130190425-a67c023d | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T19:04:25.208Z | HASH_OK |
| UAP-EV-20261130190546-49284f20 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T19:05:46.505Z | HASH_OK |
| UAP-EV-20261130190546-a886ed48 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T19:05:46.536Z | HASH_OK |
| UAP-EV-20261130190546-f1720fb7 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T19:05:46.425Z | HASH_OK |
| UAP-EV-20261130190554-5f16bf5d | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T19:05:54.690Z | HASH_OK |
| UAP-EV-20261130190555-23e7a8f8 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T19:05:55.590Z | HASH_OK |
| UAP-EV-20261130190555-6c3f1535 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T19:05:55.546Z | HASH_OK |
| UAP-EV-20261130190555-7a23e182 | validator_result | uap validate quality.qe_traceability_integrity | 1 | 2026-11-30T19:05:55.932Z | HASH_OK |
| UAP-EV-20261130190555-7b5f9f2b | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T19:05:55.764Z | HASH_OK |
| UAP-EV-20261130190555-7dfdf6fb | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T19:05:55.958Z | HASH_OK |
| UAP-EV-20261130190556-c8bc393b | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T19:05:56.000Z | HASH_OK |
| UAP-EV-20261130190601-8725ccd9 | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:01.729Z | HASH_OK |
| UAP-EV-20261130190602-66f22e3d | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:02.848Z | HASH_OK |
| UAP-EV-20261130190607-18879d20 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:06:07.423Z | HASH_OK |
| UAP-EV-20261130190613-edddf9d6 | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:13.502Z | HASH_OK |
| UAP-EV-20261130190614-2d22a87d | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:14.444Z | HASH_OK |
| UAP-EV-20261130190618-da51d52f | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:06:18.670Z | HASH_OK |
| UAP-EV-20261130190624-9d5550d4 | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:24.748Z | HASH_OK |
| UAP-EV-20261130190625-3279ae20 | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:25.706Z | HASH_OK |
| UAP-EV-20261130190629-36f11764 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:06:29.885Z | HASH_OK |
| UAP-EV-20261130190636-3298c15f | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:36.402Z | HASH_OK |
| UAP-EV-20261130190637-2d48e762 | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:37.311Z | HASH_OK |
| UAP-EV-20261130190641-73ea467c | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:06:41.898Z | HASH_OK |
| UAP-EV-20261130190648-277a077f | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:48.294Z | HASH_OK |
| UAP-EV-20261130190649-70f5ecea | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:49.326Z | HASH_OK |
| UAP-EV-20261130190654-6c618c5a | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:06:54.238Z | HASH_OK |
| UAP-EV-20261130190656-06365172 | task_result | uap task run UAP-TASK-HEALTH-20261130190655-c448c9b1 | 0 | 2026-11-30T19:06:56.955Z | HASH_OK |
| UAP-EV-20261130190656-f930003d | task_step | step:__health_step__ | 0 | 2026-11-30T19:06:56.247Z | HASH_OK |
| UAP-EV-20261130190658-97b89187 | task_step | step:probe.step1 | 0 | 2026-11-30T19:06:58.691Z | HASH_OK |
| UAP-EV-20261130190659-1b32daab | task_step | step:probe.step3 | 0 | 2026-11-30T19:06:59.841Z | HASH_OK |
| UAP-EV-20261130190659-56b605a7 | task_step | step:probe.step2 | 0 | 2026-11-30T19:06:59.619Z | HASH_OK |
| UAP-EV-20261130190659-63543209 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130190658-e6d8fc5e | 0 | 2026-11-30T19:06:59.175Z | HASH_OK |
| UAP-EV-20261130190700-2740cde9 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130190658-e6d8fc5e | 0 | 2026-11-30T19:07:00.913Z | HASH_OK |
| UAP-EV-20261130190700-3aa9d98c | health_probe | evidence-engine.health() | 0 | 2026-11-30T19:07:00.929Z | HASH_OK |
| UAP-EV-20261130190700-be327373 | task_result | uap task run UAP-TASK-INTERRUPT-20261130190658-e6d8fc5e | 0 | 2026-11-30T19:07:00.506Z | HASH_OK |
| UAP-EV-20261130190702-8026759f | task_step | step:probe.step2 | 0 | 2026-11-30T19:07:02.984Z | HASH_OK |
| UAP-EV-20261130190702-a6d4bb9a | task_step | step:probe.step1 | 0 | 2026-11-30T19:07:02.086Z | HASH_OK |
| UAP-EV-20261130190702-ea3ffc59 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130190701-404e78cf | 0 | 2026-11-30T19:07:02.548Z | HASH_OK |
| UAP-EV-20261130190703-23a089ee | task_result | uap task run UAP-TASK-INTERRUPT-20261130190701-404e78cf | 0 | 2026-11-30T19:07:03.757Z | HASH_OK |
| UAP-EV-20261130190703-3b9de51f | task_step | step:probe.step3 | 0 | 2026-11-30T19:07:03.191Z | HASH_OK |
| UAP-EV-20261130190704-abb74934 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130190701-404e78cf | 0 | 2026-11-30T19:07:04.119Z | HASH_OK |
| UAP-EV-20261130190704-de381b18 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T19:07:04.675Z | HASH_OK |
| UAP-EV-20261130190705-a9f4786d | task_result | uap task run UAP-TASK-TEST-20261130190704-40a66f2b | 0 | 2026-11-30T19:07:05.273Z | HASH_OK |
| UAP-EV-20261130190706-c9ca5df4 | task_result | uap task run UAP-TASK-TEST-20261130190705-c58d4dca | 1 | 2026-11-30T19:07:06.659Z | HASH_OK |
| UAP-EV-20261130190706-df3e8acd | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T19:07:06.045Z | HASH_OK |
| UAP-EV-20261130190707-0d522313 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T19:07:07.913Z | HASH_OK |
| UAP-EV-20261130190707-1482e7f4 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T19:07:07.543Z | HASH_OK |
| UAP-EV-20261130190707-17dec3b1 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T19:07:07.043Z | HASH_OK |
| UAP-EV-20261130190707-23ae1700 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T19:07:07.914Z | HASH_OK |
| UAP-EV-20261130190707-99484afc | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T19:07:07.730Z | HASH_OK |
| UAP-EV-20261130190707-9ed4bede | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T19:07:07.730Z | HASH_OK |
| UAP-EV-20261130190707-f96fbc5d | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T19:07:07.544Z | HASH_OK |
| UAP-EV-20261130190708-119d773c | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T19:07:08.863Z | HASH_OK |
| UAP-EV-20261130190708-4be0aaf1 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T19:07:08.665Z | HASH_OK |
| UAP-EV-20261130190708-64eadf74 | task_step | step:test_failure_recovery | 0 | 2026-11-30T19:07:08.665Z | HASH_OK |
| UAP-EV-20261130190708-754e4c0f | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T19:07:08.276Z | HASH_OK |
| UAP-EV-20261130190708-7589c96a | task_step | step:test_concurrency | 0 | 2026-11-30T19:07:08.277Z | HASH_OK |
| UAP-EV-20261130190708-d0789669 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T19:07:08.100Z | HASH_OK |
| UAP-EV-20261130190708-de29a2a7 | task_step | step:verify_reconciliation | 0 | 2026-11-30T19:07:08.864Z | HASH_OK |
| UAP-EV-20261130190708-e6671fe3 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T19:07:08.473Z | HASH_OK |
| UAP-EV-20261130190708-e743a56c | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T19:07:08.472Z | HASH_OK |
| UAP-EV-20261130190708-ffc73cad | task_step | step:test_idempotency | 0 | 2026-11-30T19:07:08.100Z | HASH_OK |
| UAP-EV-20261130190709-010a9c60 | task_result | uap task run UAP-TASK-20261130190707-f21c7531 | 0 | 2026-11-30T19:07:09.466Z | HASH_OK |
| UAP-EV-20261130190720-8e1145f5 | cli_command | uap test --all | 1 | 2026-11-30T19:07:20.381Z | HASH_OK |
| UAP-EV-20261130190750-08e37e58 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T19:07:50.645Z | HASH_OK |
| UAP-EV-20261130190750-1084c0c9 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T19:07:50.145Z | HASH_OK |
| UAP-EV-20261130190750-691a2e2b | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T19:07:50.483Z | HASH_OK |
| UAP-EV-20261130190751-2106832d | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T19:07:51.859Z | HASH_OK |
| UAP-EV-20261130190751-61718a15 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T19:07:51.906Z | HASH_OK |
| UAP-EV-20261130190751-6c1fbd70 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T19:07:51.949Z | HASH_OK |
| UAP-EV-20261130190751-d722ca79 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T19:07:51.810Z | HASH_OK |
| UAP-EV-20261130190751-d91e402e | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T19:07:51.988Z | HASH_OK |
| UAP-EV-20261130190752-00d06387 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T19:07:52.049Z | HASH_OK |
| UAP-EV-20261130190752-1083c7fb | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T19:07:52.082Z | HASH_OK |
| UAP-EV-20261130190752-1953d0c9 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T19:07:52.378Z | HASH_OK |
| UAP-EV-20261130190752-3afea97a | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T19:07:52.358Z | HASH_OK |
| UAP-EV-20261130190752-60cc590a | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T19:07:52.558Z | HASH_OK |
| UAP-EV-20261130190752-acb6336c | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T19:07:52.017Z | HASH_OK |
| UAP-EV-20261130190753-0a922355 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T19:07:53.810Z | HASH_OK |
| UAP-EV-20261130190754-0afeaf43 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T19:07:54.015Z | HASH_OK |
| UAP-EV-20261130190759-0a386144 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T19:07:59.375Z | HASH_OK |
| UAP-EV-20261130190759-0bc4ec18 | validator_result | uap validate quality.qe_traceability_integrity | 1 | 2026-11-30T19:07:59.911Z | HASH_OK |
| UAP-EV-20261130190759-23abe184 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T19:07:59.524Z | HASH_OK |
| UAP-EV-20261130190759-30616753 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T19:07:59.506Z | HASH_OK |
| UAP-EV-20261130190759-57a30a65 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T19:07:59.930Z | HASH_OK |
| UAP-EV-20261130190759-9e2e9453 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T19:07:59.961Z | HASH_OK |
| UAP-EV-20261130190759-a380babc | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T19:07:59.637Z | HASH_OK |
| UAP-EV-20261130190759-f0f7765d | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T19:07:59.741Z | HASH_OK |
| UAP-EV-20261130190800-249d07ab | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T19:08:00.905Z | HASH_OK |
| UAP-EV-20261130190800-2ad81668 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T19:08:00.224Z | HASH_OK |
| UAP-EV-20261130190800-769fb281 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T19:08:00.208Z | HASH_OK |
| UAP-EV-20261130190801-57d7b74d | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T19:08:01.075Z | HASH_OK |
| UAP-EV-20261130190924-8236093a | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T19:09:24.671Z | HASH_OK |
| UAP-EV-20261130190924-84843b9d | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T19:09:24.700Z | HASH_OK |
| UAP-EV-20261130190924-c432318e | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T19:09:24.508Z | HASH_OK |
| UAP-EV-20261130190936-9a7473d0 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T19:09:36.460Z | HASH_OK |
| UAP-EV-20261130190937-6fba4c4f | cli_command | uap validate --all | 1 | 2026-11-30T19:09:37.888Z | HASH_OK |
| UAP-EV-20261130190937-96d97a54 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T19:09:37.733Z | HASH_OK |
| UAP-EV-20261130190937-b68c34f9 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T19:09:37.884Z | HASH_OK |
| UAP-EV-20261130190937-c7a3a8f6 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T19:09:37.678Z | HASH_OK |
| UAP-EV-20261130191437-d0c78d97 | cli_command | uap verify-visual | 1 | 2026-11-30T19:14:37.127Z | HASH_OK |
| UAP-EV-20261130191812-8770c53d | cli_command | uap verify-e2e | 1 | 2026-11-30T19:18:12.250Z | HASH_OK |
| UAP-EV-20261130191820-9453b92d | cli_command | uap verify-database | 1 | 2026-11-30T19:18:20.415Z | HASH_OK |
| UAP-EV-20261130191824-0b6ca9a3 | cli_command | uap verify-payment | 1 | 2026-11-30T19:18:24.507Z | HASH_OK |
| UAP-EV-20261130191903-877c5042 | cli_command | uap verify-security | 1 | 2026-11-30T19:19:03.113Z | HASH_OK |
| UAP-EV-20261130191903-8f066cdf | cli_command | uap verify-requirements | 1 | 2026-11-30T19:19:03.906Z | HASH_OK |
| UAP-EV-20261130191905-196e519b | uap_real_code_repair_e2e | node .uap/tools/real-repair-e2e.mjs && node .uap/tools/independent-regression-e2e.mjs /var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uap-rrepair-Xi2gKE 60000 | 0 | 2026-11-30T19:19:05.357Z | HASH_OK |
| UAP-EV-20261130191906-0950a126 | cli_command | uap report --final | 1 | 2026-11-30T19:19:06.058Z | HASH_OK |
| UAP-EV-20261130191906-79527db4 | cli_command | uap accept | 1 | 2026-11-30T19:19:06.411Z | HASH_OK |
| UAP-EV-20261130192027-6aba0d9f | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T19:20:27.145Z | HASH_OK |
| UAP-EV-20261130192028-413ea563 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:20:28.473Z | HASH_OK |
| UAP-EV-20261130192028-79ce766f | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T19:20:28.734Z | HASH_OK |
| UAP-EV-20261130192028-c6f71388 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T19:20:28.196Z | HASH_OK |
| UAP-EV-20261130192028-eb39af5e | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:20:28.984Z | HASH_OK |
| UAP-EV-20261130192029-29cb46e7 | real_code_repair_result | — | 0 | 2026-11-30T19:20:29.480Z | HASH_OK |
| UAP-EV-20261130192029-7e1f900d | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T19:20:29.232Z | HASH_OK |
| UAP-EV-20261130192149-b7c20ef8 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T19:21:49.178Z | HASH_OK |
| UAP-EV-20261130192150-07e7f12f | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T19:21:50.972Z | HASH_OK |
| UAP-EV-20261130192150-7ccc7dae | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T19:21:50.520Z | HASH_OK |
| UAP-EV-20261130192152-521cce09 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T19:21:52.481Z | HASH_OK |
| UAP-EV-20261130192152-8933994e | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T19:21:52.733Z | HASH_OK |
| UAP-EV-20261130192153-6abed712 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T19:21:53.682Z | HASH_OK |
| UAP-EV-20261130192153-aaaa7beb | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T19:21:53.181Z | HASH_OK |
| UAP-EV-20261130192154-08c8611f | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T19:21:54.869Z | HASH_OK |
| UAP-EV-20261130192154-39ea1c74 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T19:21:54.370Z | HASH_OK |
| UAP-EV-20261130192154-934cd20f | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T19:21:54.140Z | HASH_OK |
| UAP-EV-20261130192155-a0ee5596 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T19:21:55.458Z | HASH_OK |
| UAP-EV-20261130192156-8b3a1502 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T19:21:56.635Z | HASH_OK |
| UAP-EV-20261130192156-e36b777a | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T19:21:56.953Z | HASH_OK |
| UAP-EV-20261130192156-ebf5b2de | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T19:21:56.286Z | HASH_OK |
| UAP-EV-20261130192157-711e39d2 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T19:21:57.997Z | HASH_OK |
| UAP-EV-20261130192158-ba7aa0dd | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T19:21:58.309Z | HASH_OK |
| UAP-EV-20261130192203-b3a87f72 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T19:22:03.875Z | HASH_OK |
| UAP-EV-20261130192204-05931313 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T19:22:04.552Z | HASH_OK |
| UAP-EV-20261130192204-898926c5 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T19:22:04.901Z | HASH_OK |
| UAP-EV-20261130192204-c47c1e74 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T19:22:04.210Z | HASH_OK |
| UAP-EV-20261130192205-41ba775d | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T19:22:05.249Z | HASH_OK |
| UAP-EV-20261130192205-7a3f52eb | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T19:22:05.750Z | HASH_OK |
| UAP-EV-20261130192206-664306b6 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T19:22:06.007Z | HASH_OK |
| UAP-EV-20261130192207-cf7bef89 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T19:22:07.027Z | HASH_OK |
| UAP-EV-20261130192207-d782f467 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T19:22:07.425Z | HASH_OK |
| UAP-EV-20261130192327-d18051f0 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T19:23:27.957Z | HASH_OK |
| UAP-EV-20261130192328-7b573c93 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T19:23:28.433Z | HASH_OK |
| UAP-EV-20261130192328-d4e80678 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T19:23:28.703Z | HASH_OK |
| UAP-EV-20261130192337-20ad2a9b | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T19:23:37.177Z | HASH_OK |
| UAP-EV-20261130192338-3dcf6081 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T19:23:38.894Z | HASH_OK |
| UAP-EV-20261130192338-4e300475 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T19:23:38.557Z | HASH_OK |
| UAP-EV-20261130192338-e2f5d474 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T19:23:38.260Z | HASH_OK |
| UAP-EV-20261130192339-b0586a3c | validator_result | uap validate quality.qe_traceability_integrity | 1 | 2026-11-30T19:23:39.323Z | HASH_OK |
| UAP-EV-20261130192339-cabb86d5 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T19:23:39.578Z | HASH_OK |
| UAP-EV-20261130192340-0fd12e70 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T19:23:40.095Z | HASH_OK |
| UAP-EV-20261130192346-3c1311de | task_step | step:probe.step1 | 0 | 2026-11-30T19:23:46.078Z | HASH_OK |
| UAP-EV-20261130192347-b84afb56 | task_step | step:probe.step1 | 0 | 2026-11-30T19:23:47.480Z | HASH_OK |
| UAP-EV-20261130192352-11b7b555 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:23:52.316Z | HASH_OK |
| UAP-EV-20261130192358-e82c29ab | task_step | step:probe.step1 | 0 | 2026-11-30T19:23:58.918Z | HASH_OK |
| UAP-EV-20261130192401-12c30cf5 | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:01.043Z | HASH_OK |
| UAP-EV-20261130192406-319e2264 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:24:06.755Z | HASH_OK |
| UAP-EV-20261130192415-e187971f | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:15.748Z | HASH_OK |
| UAP-EV-20261130192417-422530ad | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:17.477Z | HASH_OK |
| UAP-EV-20261130192422-868475cc | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:24:22.219Z | HASH_OK |
| UAP-EV-20261130192429-a3f202db | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:29.156Z | HASH_OK |
| UAP-EV-20261130192430-2eb4db0e | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:30.401Z | HASH_OK |
| UAP-EV-20261130192435-f30ed236 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:24:35.193Z | HASH_OK |
| UAP-EV-20261130192441-c34ff20f | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:41.826Z | HASH_OK |
| UAP-EV-20261130192443-03ada1d7 | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:43.784Z | HASH_OK |
| UAP-EV-20261130192448-38545903 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:24:48.630Z | HASH_OK |
| UAP-EV-20261130192450-8b20dd99 | task_step | step:__health_step__ | 0 | 2026-11-30T19:24:50.726Z | HASH_OK |
| UAP-EV-20261130192451-c62c3442 | task_result | uap task run UAP-TASK-HEALTH-20261130192450-3c40f3b6 | 0 | 2026-11-30T19:24:51.674Z | HASH_OK |
| UAP-EV-20261130192453-1d5b58fe | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:53.606Z | HASH_OK |
| UAP-EV-20261130192454-0ca875fb | recovery | uap task resume UAP-TASK-INTERRUPT-20261130192453-bb55dbfd | 0 | 2026-11-30T19:24:54.450Z | HASH_OK |
| UAP-EV-20261130192455-bbf94c0f | task_step | step:probe.step3 | 0 | 2026-11-30T19:24:55.663Z | HASH_OK |
| UAP-EV-20261130192455-e500847a | task_step | step:probe.step2 | 0 | 2026-11-30T19:24:55.203Z | HASH_OK |
| UAP-EV-20261130192456-352f3539 | task_result | uap task run UAP-TASK-INTERRUPT-20261130192453-bb55dbfd | 0 | 2026-11-30T19:24:56.620Z | HASH_OK |
| UAP-EV-20261130192457-54b453ce | health_probe | evidence-engine.health() | 0 | 2026-11-30T19:24:57.783Z | HASH_OK |
| UAP-EV-20261130192457-83c9401e | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130192453-bb55dbfd | 0 | 2026-11-30T19:24:57.498Z | HASH_OK |
| UAP-EV-20261130192459-908cb77c | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:59.368Z | HASH_OK |
| UAP-EV-20261130192500-413d778c | task_step | step:probe.step2 | 0 | 2026-11-30T19:25:00.770Z | HASH_OK |
| UAP-EV-20261130192500-64ee52c7 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130192458-2ba29b9a | 0 | 2026-11-30T19:25:00.102Z | HASH_OK |
| UAP-EV-20261130192501-11bb8c8d | task_step | step:probe.step3 | 0 | 2026-11-30T19:25:01.235Z | HASH_OK |
| UAP-EV-20261130192502-c9e8866f | task_result | uap task run UAP-TASK-INTERRUPT-20261130192458-2ba29b9a | 0 | 2026-11-30T19:25:02.152Z | HASH_OK |
| UAP-EV-20261130192502-e97d0033 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130192458-2ba29b9a | 0 | 2026-11-30T19:25:02.880Z | HASH_OK |
| UAP-EV-20261130192503-2a5de527 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T19:25:03.759Z | HASH_OK |
| UAP-EV-20261130192504-9603b737 | task_result | uap task run UAP-TASK-TEST-20261130192503-8712f0b2 | 0 | 2026-11-30T19:25:04.738Z | HASH_OK |
| UAP-EV-20261130192505-eb49e24c | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T19:25:05.799Z | HASH_OK |
| UAP-EV-20261130192506-ba5682e3 | task_result | uap task run UAP-TASK-TEST-20261130192505-ad49d652 | 1 | 2026-11-30T19:25:06.718Z | HASH_OK |
| UAP-EV-20261130192507-a7c25312 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T19:25:07.848Z | HASH_OK |
| UAP-EV-20261130192508-720f93be | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T19:25:08.710Z | HASH_OK |
| UAP-EV-20261130192508-ff36f1fc | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T19:25:08.966Z | HASH_OK |
| UAP-EV-20261130192509-bb32e6c7 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T19:25:09.510Z | HASH_OK |
| UAP-EV-20261130192509-f1030ea2 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T19:25:09.747Z | HASH_OK |
| UAP-EV-20261130192510-9abbd01f | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T19:25:10.525Z | HASH_OK |
| UAP-EV-20261130192510-a1dc07bd | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T19:25:10.280Z | HASH_OK |
| UAP-EV-20261130192511-3493535d | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T19:25:11.799Z | HASH_OK |
| UAP-EV-20261130192511-38558ef7 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T19:25:11.023Z | HASH_OK |
| UAP-EV-20261130192511-87307960 | task_step | step:test_idempotency | 0 | 2026-11-30T19:25:11.338Z | HASH_OK |
| UAP-EV-20261130192512-a99cd01a | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T19:25:12.570Z | HASH_OK |
| UAP-EV-20261130192512-c97fe946 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T19:25:12.813Z | HASH_OK |
| UAP-EV-20261130192512-eee0b93c | task_step | step:test_concurrency | 0 | 2026-11-30T19:25:12.102Z | HASH_OK |
| UAP-EV-20261130192513-3f2c7e90 | task_step | step:test_failure_recovery | 0 | 2026-11-30T19:25:13.634Z | HASH_OK |
| UAP-EV-20261130192513-9d725280 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T19:25:13.396Z | HASH_OK |
| UAP-EV-20261130192514-5d9d0211 | task_step | step:verify_reconciliation | 0 | 2026-11-30T19:25:14.438Z | HASH_OK |
| UAP-EV-20261130192514-cc5f6ec5 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T19:25:14.137Z | HASH_OK |
| UAP-EV-20261130192515-8977d280 | task_result | uap task run UAP-TASK-20261130192508-31d04a11 | 0 | 2026-11-30T19:25:15.387Z | HASH_OK |
| UAP-EV-20261130192529-311645a9 | cli_command | uap test --all | 0 | 2026-11-30T19:25:29.567Z | HASH_OK |
| UAP-EV-20261130192529-dad5775c | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T19:25:29.288Z | HASH_OK |
| UAP-EV-20261130192641-7bf0bee7 | task_result | uap task run UAP-TASK-HEALTH-20261130192640-c79615c4 | 0 | 2026-11-30T19:26:41.904Z | HASH_OK |
| UAP-EV-20261130192641-b2f42985 | task_step | step:__health_step__ | 0 | 2026-11-30T19:26:41.267Z | HASH_OK |
| UAP-EV-20261130192643-677a5b68 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130192642-0c46e30c | 0 | 2026-11-30T19:26:43.975Z | HASH_OK |
| UAP-EV-20261130192643-c2adc4a3 | task_step | step:probe.step1 | 0 | 2026-11-30T19:26:43.496Z | HASH_OK |
| UAP-EV-20261130192644-73c53bf3 | task_step | step:probe.step2 | 0 | 2026-11-30T19:26:44.527Z | HASH_OK |
| UAP-EV-20261130192644-eeba4557 | task_step | step:probe.step3 | 0 | 2026-11-30T19:26:44.790Z | HASH_OK |
| UAP-EV-20261130192645-c2df551d | health_probe | evidence-engine.health() | 0 | 2026-11-30T19:26:45.966Z | HASH_OK |
| UAP-EV-20261130192645-cba74f30 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130192642-0c46e30c | 0 | 2026-11-30T19:26:45.950Z | HASH_OK |
| UAP-EV-20261130192645-d8c9d0ed | task_result | uap task run UAP-TASK-INTERRUPT-20261130192642-0c46e30c | 0 | 2026-11-30T19:26:45.546Z | HASH_OK |
| UAP-EV-20261130192646-88a185c3 | runtime_start | uap doctor | 0 | 2026-11-30T19:26:46.044Z | HASH_OK |
| UAP-EV-20261130192646-937e479c | task_step | step:probe.step1 | 0 | 2026-11-30T19:26:46.693Z | HASH_OK |
| UAP-EV-20261130192647-0574208e | task_step | step:probe.step3 | 0 | 2026-11-30T19:26:47.783Z | HASH_OK |
| UAP-EV-20261130192647-c8574436 | task_step | step:probe.step2 | 0 | 2026-11-30T19:26:47.588Z | HASH_OK |
| UAP-EV-20261130192647-f8cbe8c4 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130192646-a64ea8ac | 0 | 2026-11-30T19:26:47.192Z | HASH_OK |
| UAP-EV-20261130192648-29389133 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130192646-a64ea8ac | 0 | 2026-11-30T19:26:48.782Z | HASH_OK |
| UAP-EV-20261130192648-2e1527c8 | cli_command | uap doctor | 0 | 2026-11-30T19:26:48.807Z | HASH_OK |
| UAP-EV-20261130192648-ecf4dbd4 | task_result | uap task run UAP-TASK-INTERRUPT-20261130192646-a64ea8ac | 0 | 2026-11-30T19:26:48.401Z | HASH_OK |
| UAP-EV-20261130192810-42af877f | cli_command | uap build | 0 | 2026-11-30T19:28:10.745Z | HASH_OK |
| UAP-EV-20261130192816-21d64c45 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:28:16.404Z | HASH_OK |
| UAP-EV-20261130192816-27e29c21 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T19:28:16.416Z | HASH_OK |
| UAP-EV-20261130192816-4599f420 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:28:16.428Z | HASH_OK |
| UAP-EV-20261130192816-661b29b2 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T19:28:16.392Z | HASH_OK |
| UAP-EV-20261130192816-9b3c0790 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T19:28:16.440Z | HASH_OK |
| UAP-EV-20261130192816-e63afde6 | real_code_repair_result | — | 0 | 2026-11-30T19:28:16.452Z | HASH_OK |
| UAP-EV-20261130192816-fd2aac32 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T19:28:16.340Z | HASH_OK |
| UAP-EV-20261130192917-3f521773 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T19:29:17.699Z | HASH_OK |
| UAP-EV-20261130192918-dfc0449b | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T19:29:18.076Z | HASH_OK |
| UAP-EV-20261130192918-f62848cb | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T19:29:18.226Z | HASH_OK |
| UAP-EV-20261130192919-147f1a5e | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T19:29:19.633Z | HASH_OK |
| UAP-EV-20261130192919-46bb9528 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T19:29:19.297Z | HASH_OK |
| UAP-EV-20261130192919-7208797a | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T19:29:19.218Z | HASH_OK |
| UAP-EV-20261130192919-83982e62 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T19:29:19.603Z | HASH_OK |
| UAP-EV-20261130192919-8e2c2d26 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T19:29:19.738Z | HASH_OK |
| UAP-EV-20261130192919-9be7c416 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T19:29:19.329Z | HASH_OK |
| UAP-EV-20261130192919-9f451a43 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T19:29:19.357Z | HASH_OK |
| UAP-EV-20261130192919-b47efe43 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T19:29:19.261Z | HASH_OK |
| UAP-EV-20261130192919-e0060892 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T19:29:19.386Z | HASH_OK |
| UAP-EV-20261130192919-eb3888f3 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T19:29:19.424Z | HASH_OK |
| UAP-EV-20261130192919-f15969f2 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T19:29:19.174Z | HASH_OK |
| UAP-EV-20261130192920-4b147158 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T19:29:20.854Z | HASH_OK |
| UAP-EV-20261130192920-de269106 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T19:29:20.745Z | HASH_OK |
| UAP-EV-20261130192925-6e5d08b8 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T19:29:25.825Z | HASH_OK |
| UAP-EV-20261130192925-7a14fd12 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T19:29:25.557Z | HASH_OK |
| UAP-EV-20261130192925-90e09b61 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T19:29:25.940Z | HASH_OK |
| UAP-EV-20261130192925-a14b9a53 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T19:29:25.678Z | HASH_OK |
| UAP-EV-20261130192925-b0535343 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T19:29:25.706Z | HASH_OK |
| UAP-EV-20261130192926-1f74f47a | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T19:29:26.210Z | HASH_OK |
| UAP-EV-20261130192926-697605ab | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T19:29:26.183Z | HASH_OK |
| UAP-EV-20261130192926-a695fd2d | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T19:29:26.909Z | HASH_OK |
| UAP-EV-20261130192927-88254577 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T19:29:27.076Z | HASH_OK |
| UAP-EV-20261130193047-2fc76a42 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T19:30:47.353Z | HASH_OK |
| UAP-EV-20261130193047-44e0f49f | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T19:30:47.384Z | HASH_OK |
| UAP-EV-20261130193047-5fdb151a | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T19:30:47.273Z | HASH_OK |
| UAP-EV-20261130193054-38925fd2 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T19:30:54.481Z | HASH_OK |
| UAP-EV-20261130193055-11964db0 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T19:30:55.380Z | HASH_OK |
| UAP-EV-20261130193055-6734ca03 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T19:30:55.335Z | HASH_OK |
| UAP-EV-20261130193055-9478a8ac | validator_result | uap validate quality.qe_traceability_integrity | 1 | 2026-11-30T19:30:55.641Z | HASH_OK |
| UAP-EV-20261130193055-a88dff57 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T19:30:55.706Z | HASH_OK |
| UAP-EV-20261130193055-f39bf9c0 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T19:30:55.480Z | HASH_OK |
| UAP-EV-20261130193055-fb89ff29 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T19:30:55.670Z | HASH_OK |
| UAP-EV-20261130193100-f429bbe1 | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:00.998Z | HASH_OK |
| UAP-EV-20261130193101-a137b1eb | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:01.901Z | HASH_OK |
| UAP-EV-20261130193106-3da39d17 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:31:06.566Z | HASH_OK |
| UAP-EV-20261130193112-e54e4ae4 | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:12.837Z | HASH_OK |
| UAP-EV-20261130193113-5a081614 | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:13.755Z | HASH_OK |
| UAP-EV-20261130193117-035cb9a8 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:31:17.883Z | HASH_OK |
| UAP-EV-20261130193124-6b4dd2fe | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:24.188Z | HASH_OK |
| UAP-EV-20261130193125-b924b70f | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:25.134Z | HASH_OK |
| UAP-EV-20261130193129-3d3bb426 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:31:29.714Z | HASH_OK |
| UAP-EV-20261130193135-3e6bac78 | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:35.870Z | HASH_OK |
| UAP-EV-20261130193136-020d68ca | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:36.790Z | HASH_OK |
| UAP-EV-20261130193141-0e171cf7 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:31:41.724Z | HASH_OK |
| UAP-EV-20261130193148-78ab4364 | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:48.675Z | HASH_OK |
| UAP-EV-20261130193149-bcd3c980 | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:49.578Z | HASH_OK |
| UAP-EV-20261130193153-7ab67c64 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:31:53.903Z | HASH_OK |
| UAP-EV-20261130193155-9f5bdbe9 | task_step | step:__health_step__ | 0 | 2026-11-30T19:31:55.610Z | HASH_OK |
| UAP-EV-20261130193156-7065c1af | task_result | uap task run UAP-TASK-HEALTH-20261130193155-0b896884 | 0 | 2026-11-30T19:31:56.254Z | HASH_OK |
| UAP-EV-20261130193157-c006661a | task_step | step:probe.step1 | 0 | 2026-11-30T19:31:57.921Z | HASH_OK |
| UAP-EV-20261130193158-862832ef | task_step | step:probe.step2 | 0 | 2026-11-30T19:31:58.818Z | HASH_OK |
| UAP-EV-20261130193158-bc649716 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130193157-894eefbe | 0 | 2026-11-30T19:31:58.384Z | HASH_OK |
| UAP-EV-20261130193159-06698625 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130193157-894eefbe | 0 | 2026-11-30T19:31:59.981Z | HASH_OK |
| UAP-EV-20261130193159-069929c8 | task_step | step:probe.step3 | 0 | 2026-11-30T19:31:59.028Z | HASH_OK |
| UAP-EV-20261130193159-ab4c5c49 | task_result | uap task run UAP-TASK-INTERRUPT-20261130193157-894eefbe | 0 | 2026-11-30T19:31:59.604Z | HASH_OK |
| UAP-EV-20261130193159-fcb6a312 | health_probe | evidence-engine.health() | 0 | 2026-11-30T19:31:59.997Z | HASH_OK |
| UAP-EV-20261130193201-302528c8 | task_step | step:probe.step1 | 0 | 2026-11-30T19:32:01.088Z | HASH_OK |
| UAP-EV-20261130193201-33d80244 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130193200-7631981c | 0 | 2026-11-30T19:32:01.589Z | HASH_OK |
| UAP-EV-20261130193201-ab343767 | task_step | step:probe.step2 | 0 | 2026-11-30T19:32:01.984Z | HASH_OK |
| UAP-EV-20261130193202-55d1b490 | task_result | uap task run UAP-TASK-INTERRUPT-20261130193200-7631981c | 0 | 2026-11-30T19:32:02.792Z | HASH_OK |
| UAP-EV-20261130193202-9119db19 | task_step | step:probe.step3 | 0 | 2026-11-30T19:32:02.180Z | HASH_OK |
| UAP-EV-20261130193203-0846c1e9 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130193200-7631981c | 0 | 2026-11-30T19:32:03.300Z | HASH_OK |
| UAP-EV-20261130193203-f6239cc4 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T19:32:03.830Z | HASH_OK |
| UAP-EV-20261130193204-885ae328 | task_result | uap task run UAP-TASK-TEST-20261130193203-21adeb3c | 0 | 2026-11-30T19:32:04.418Z | HASH_OK |
| UAP-EV-20261130193205-889ad4a0 | task_result | uap task run UAP-TASK-TEST-20261130193204-465d9950 | 1 | 2026-11-30T19:32:05.826Z | HASH_OK |
| UAP-EV-20261130193205-dc8bcb73 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T19:32:05.198Z | HASH_OK |
| UAP-EV-20261130193206-04720d77 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T19:32:06.780Z | HASH_OK |
| UAP-EV-20261130193206-53b34034 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T19:32:06.993Z | HASH_OK |
| UAP-EV-20261130193206-bb4b9de7 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T19:32:06.792Z | HASH_OK |
| UAP-EV-20261130193206-de0fb12d | workflow_step | workflow:validate_environment | 0 | 2026-11-30T19:32:06.235Z | HASH_OK |
| UAP-EV-20261130193207-065b8846 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T19:32:07.661Z | HASH_OK |
| UAP-EV-20261130193207-4b1ee14f | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T19:32:07.441Z | HASH_OK |
| UAP-EV-20261130193207-4b242f1e | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T19:32:07.005Z | HASH_OK |
| UAP-EV-20261130193207-62628699 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T19:32:07.210Z | HASH_OK |
| UAP-EV-20261130193207-911862a6 | task_step | step:test_idempotency | 0 | 2026-11-30T19:32:07.453Z | HASH_OK |
| UAP-EV-20261130193207-914a33fa | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T19:32:07.222Z | HASH_OK |
| UAP-EV-20261130193207-9b969046 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T19:32:07.903Z | HASH_OK |
| UAP-EV-20261130193207-b045209f | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T19:32:07.891Z | HASH_OK |
| UAP-EV-20261130193207-d573c1d1 | task_step | step:test_concurrency | 0 | 2026-11-30T19:32:07.673Z | HASH_OK |
| UAP-EV-20261130193208-61a658a8 | task_step | step:test_failure_recovery | 0 | 2026-11-30T19:32:08.119Z | HASH_OK |
| UAP-EV-20261130193208-8a05db69 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T19:32:08.338Z | HASH_OK |
| UAP-EV-20261130193208-98c28213 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T19:32:08.106Z | HASH_OK |
| UAP-EV-20261130193208-ad34fdaa | task_step | step:verify_reconciliation | 0 | 2026-11-30T19:32:08.351Z | HASH_OK |
| UAP-EV-20261130193208-f857feab | task_result | uap task run UAP-TASK-20261130193206-135f75e6 | 0 | 2026-11-30T19:32:08.989Z | HASH_OK |
| UAP-EV-20261130193221-6ff7a38d | cli_command | uap test --all | 0 | 2026-11-30T19:32:21.444Z | HASH_OK |
| UAP-EV-20261130193221-a65362b0 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T19:32:21.379Z | HASH_OK |
| UAP-EV-20261130193343-eb497ab3 | cli_command | uap build | 0 | 2026-11-30T19:33:43.393Z | HASH_OK |
| UAP-EV-20261130193349-090b2ee3 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:33:49.069Z | HASH_OK |
| UAP-EV-20261130193349-141f4fb4 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T19:33:49.106Z | HASH_OK |
| UAP-EV-20261130193349-6376f6b1 | real_code_repair_result | — | 0 | 2026-11-30T19:33:49.118Z | HASH_OK |
| UAP-EV-20261130193349-7142b852 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T19:33:49.057Z | HASH_OK |
| UAP-EV-20261130193349-74f2ba2f | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T19:33:49.082Z | HASH_OK |
| UAP-EV-20261130193349-77c1d57c | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:33:49.094Z | HASH_OK |
| UAP-EV-20261130193349-9fdb4691 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T19:33:49.005Z | HASH_OK |
| UAP-EV-20261130193448-b969ecac | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T19:34:48.663Z | HASH_OK |
| UAP-EV-20261130193448-d48d8fc2 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T19:34:48.975Z | HASH_OK |
| UAP-EV-20261130193449-633ac0a7 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T19:34:49.110Z | HASH_OK |
| UAP-EV-20261130193450-0cc226a4 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T19:34:50.101Z | HASH_OK |
| UAP-EV-20261130193450-162687d2 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T19:34:50.484Z | HASH_OK |
| UAP-EV-20261130193450-2a22f102 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T19:34:50.455Z | HASH_OK |
| UAP-EV-20261130193450-2e6376d9 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T19:34:50.235Z | HASH_OK |
| UAP-EV-20261130193450-467349c1 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T19:34:50.176Z | HASH_OK |
| UAP-EV-20261130193450-50ec2dd5 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T19:34:50.595Z | HASH_OK |
| UAP-EV-20261130193450-7a5b6e54 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T19:34:50.204Z | HASH_OK |
| UAP-EV-20261130193450-b8e3c82a | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T19:34:50.264Z | HASH_OK |
| UAP-EV-20261130193450-cabd0745 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T19:34:50.058Z | HASH_OK |
| UAP-EV-20261130193450-e3a49ec4 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T19:34:50.013Z | HASH_OK |
| UAP-EV-20261130193450-f6567e5d | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T19:34:50.139Z | HASH_OK |
| UAP-EV-20261130193451-1c9d584e | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T19:34:51.658Z | HASH_OK |
| UAP-EV-20261130193451-aa4edfa6 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T19:34:51.542Z | HASH_OK |
| UAP-EV-20261130193456-1d816327 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T19:34:56.859Z | HASH_OK |
| UAP-EV-20261130193456-2a05f66d | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T19:34:56.337Z | HASH_OK |
| UAP-EV-20261130193456-37d0e555 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T19:34:56.471Z | HASH_OK |
| UAP-EV-20261130193456-57a38e29 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T19:34:56.211Z | HASH_OK |
| UAP-EV-20261130193456-b7069f1e | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T19:34:56.590Z | HASH_OK |
| UAP-EV-20261130193456-bfc101b1 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T19:34:56.364Z | HASH_OK |
| UAP-EV-20261130193456-d0f2e0a1 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T19:34:56.832Z | HASH_OK |
| UAP-EV-20261130193457-077c5628 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T19:34:57.564Z | HASH_OK |
| UAP-EV-20261130193457-78c42776 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T19:34:57.755Z | HASH_OK |
| UAP-EV-20261130193618-23480abb | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T19:36:18.497Z | HASH_OK |
| UAP-EV-20261130193618-325b9ad6 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T19:36:18.573Z | HASH_OK |
| UAP-EV-20261130193618-6afcd2d6 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T19:36:18.607Z | HASH_OK |
| UAP-EV-20261130193626-027213d5 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T19:36:26.625Z | HASH_OK |
| UAP-EV-20261130193627-5ab15f96 | validator_result | uap validate quality.qe_traceability_integrity | 1 | 2026-11-30T19:36:27.823Z | HASH_OK |
| UAP-EV-20261130193627-bf73bb83 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T19:36:27.636Z | HASH_OK |
| UAP-EV-20261130193627-bfb462e9 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T19:36:27.894Z | HASH_OK |
| UAP-EV-20261130193627-d1a30039 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T19:36:27.528Z | HASH_OK |
| UAP-EV-20261130193627-d8aee053 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T19:36:27.485Z | HASH_OK |
| UAP-EV-20261130193627-e02f841d | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T19:36:27.851Z | HASH_OK |
| UAP-EV-20261130193633-bbd62e7a | task_step | step:probe.step1 | 0 | 2026-11-30T19:36:33.929Z | HASH_OK |
| UAP-EV-20261130193634-1180a8b1 | task_step | step:probe.step1 | 0 | 2026-11-30T19:36:34.979Z | HASH_OK |
| UAP-EV-20261130193639-475e586d | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:36:39.485Z | HASH_OK |
| UAP-EV-20261130193646-0ca4fb1d | task_step | step:probe.step1 | 0 | 2026-11-30T19:36:46.357Z | HASH_OK |
| UAP-EV-20261130193647-e154fdad | task_step | step:probe.step1 | 0 | 2026-11-30T19:36:47.305Z | HASH_OK |
| UAP-EV-20261130193651-fe4f21f5 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:36:51.762Z | HASH_OK |
| UAP-EV-20261130193658-7deec900 | task_step | step:probe.step1 | 0 | 2026-11-30T19:36:58.272Z | HASH_OK |
| UAP-EV-20261130193659-7644d377 | task_step | step:probe.step1 | 0 | 2026-11-30T19:36:59.235Z | HASH_OK |
| UAP-EV-20261130193703-c4bae439 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:37:03.693Z | HASH_OK |
| UAP-EV-20261130193710-0e14ae33 | task_step | step:probe.step1 | 0 | 2026-11-30T19:37:10.075Z | HASH_OK |
| UAP-EV-20261130193711-a05b2077 | task_step | step:probe.step1 | 0 | 2026-11-30T19:37:11.069Z | HASH_OK |
| UAP-EV-20261130193715-f1f60da8 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:37:15.832Z | HASH_OK |
| UAP-EV-20261130193722-48ec7f9b | task_step | step:probe.step1 | 0 | 2026-11-30T19:37:22.368Z | HASH_OK |
| UAP-EV-20261130193723-10acd82c | task_step | step:probe.step1 | 0 | 2026-11-30T19:37:23.345Z | HASH_OK |
| UAP-EV-20261130193727-e088e826 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:37:27.843Z | HASH_OK |
| UAP-EV-20261130193729-c4046ace | task_step | step:__health_step__ | 0 | 2026-11-30T19:37:29.590Z | HASH_OK |
| UAP-EV-20261130193730-282d59ae | task_result | uap task run UAP-TASK-HEALTH-20261130193728-a21306f5 | 0 | 2026-11-30T19:37:30.362Z | HASH_OK |
| UAP-EV-20261130193732-9cb827ef | recovery | uap task resume UAP-TASK-INTERRUPT-20261130193731-3fb82b5e | 0 | 2026-11-30T19:37:32.754Z | HASH_OK |
| UAP-EV-20261130193732-dfa8f426 | task_step | step:probe.step1 | 0 | 2026-11-30T19:37:32.218Z | HASH_OK |
| UAP-EV-20261130193733-4ee347dc | task_step | step:probe.step2 | 0 | 2026-11-30T19:37:33.205Z | HASH_OK |
| UAP-EV-20261130193733-c0cd5380 | task_step | step:probe.step3 | 0 | 2026-11-30T19:37:33.430Z | HASH_OK |
| UAP-EV-20261130193734-51fe14a5 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130193731-3fb82b5e | 0 | 2026-11-30T19:37:34.551Z | HASH_OK |
| UAP-EV-20261130193734-5bf99306 | task_result | uap task run UAP-TASK-INTERRUPT-20261130193731-3fb82b5e | 0 | 2026-11-30T19:37:34.106Z | HASH_OK |
| UAP-EV-20261130193734-a0a8e8bd | health_probe | evidence-engine.health() | 0 | 2026-11-30T19:37:34.567Z | HASH_OK |
| UAP-EV-20261130193735-2c3c8ee2 | task_step | step:probe.step1 | 0 | 2026-11-30T19:37:35.696Z | HASH_OK |
| UAP-EV-20261130193736-72588d66 | task_step | step:probe.step2 | 0 | 2026-11-30T19:37:36.624Z | HASH_OK |
| UAP-EV-20261130193736-909144b7 | task_step | step:probe.step3 | 0 | 2026-11-30T19:37:36.842Z | HASH_OK |
| UAP-EV-20261130193736-d0305ccf | recovery | uap task resume UAP-TASK-INTERRUPT-20261130193735-e1170602 | 0 | 2026-11-30T19:37:36.182Z | HASH_OK |
| UAP-EV-20261130193737-7d74b853 | task_result | uap task run UAP-TASK-INTERRUPT-20261130193735-e1170602 | 0 | 2026-11-30T19:37:37.505Z | HASH_OK |
| UAP-EV-20261130193737-c7d92f2f | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130193735-e1170602 | 0 | 2026-11-30T19:37:37.915Z | HASH_OK |
| UAP-EV-20261130193738-8551a8bb | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T19:37:38.559Z | HASH_OK |
| UAP-EV-20261130193739-7a9ff4a5 | task_result | uap task run UAP-TASK-TEST-20261130193737-4711a663 | 0 | 2026-11-30T19:37:39.210Z | HASH_OK |
| UAP-EV-20261130193740-321a0e80 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T19:37:40.154Z | HASH_OK |
| UAP-EV-20261130193740-915d183a | task_result | uap task run UAP-TASK-TEST-20261130193739-cc0789eb | 1 | 2026-11-30T19:37:40.791Z | HASH_OK |
| UAP-EV-20261130193741-19d28a07 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T19:37:41.942Z | HASH_OK |
| UAP-EV-20261130193741-39714921 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T19:37:41.955Z | HASH_OK |
| UAP-EV-20261130193741-a02af628 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T19:37:41.173Z | HASH_OK |
| UAP-EV-20261130193741-a976d97b | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T19:37:41.738Z | HASH_OK |
| UAP-EV-20261130193741-d62141dd | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T19:37:41.727Z | HASH_OK |
| UAP-EV-20261130193742-1bfcb4cb | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T19:37:42.629Z | HASH_OK |
| UAP-EV-20261130193742-38754354 | task_step | step:test_concurrency | 0 | 2026-11-30T19:37:42.644Z | HASH_OK |
| UAP-EV-20261130193742-48249d6e | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T19:37:42.863Z | HASH_OK |
| UAP-EV-20261130193742-535ac5b9 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T19:37:42.196Z | HASH_OK |
| UAP-EV-20261130193742-691aa28c | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T19:37:42.851Z | HASH_OK |
| UAP-EV-20261130193742-8a165b63 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T19:37:42.182Z | HASH_OK |
| UAP-EV-20261130193742-a2efef32 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T19:37:42.401Z | HASH_OK |
| UAP-EV-20261130193742-bc3282f6 | task_step | step:test_idempotency | 0 | 2026-11-30T19:37:42.413Z | HASH_OK |
| UAP-EV-20261130193743-4a8a65f7 | task_step | step:test_failure_recovery | 0 | 2026-11-30T19:37:43.100Z | HASH_OK |
| UAP-EV-20261130193743-5ef3102b | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T19:37:43.086Z | HASH_OK |
| UAP-EV-20261130193743-9317db0a | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T19:37:43.312Z | HASH_OK |
| UAP-EV-20261130193743-c3a44c1b | task_step | step:verify_reconciliation | 0 | 2026-11-30T19:37:43.325Z | HASH_OK |
| UAP-EV-20261130193743-ef186b0b | task_result | uap task run UAP-TASK-20261130193741-3a38c4f9 | 0 | 2026-11-30T19:37:43.996Z | HASH_OK |
| UAP-EV-20261130193755-60b73786 | cli_command | uap test --all | 0 | 2026-11-30T19:37:55.859Z | HASH_OK |
| UAP-EV-20261130193755-cb783cc9 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T19:37:55.802Z | HASH_OK |
| UAP-EV-20261130193816-7dfc398e | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T19:38:16.640Z | HASH_OK |
| UAP-EV-20261130193816-b5f4ca74 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T19:38:16.952Z | HASH_OK |
| UAP-EV-20261130193817-093b026e | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T19:38:17.588Z | HASH_OK |
| UAP-EV-20261130193817-2958a45f | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T19:38:17.411Z | HASH_OK |
| UAP-EV-20261130193817-3ca3dde1 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T19:38:17.556Z | HASH_OK |
| UAP-EV-20261130193817-6c8ad6f0 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T19:38:17.453Z | HASH_OK |
| UAP-EV-20261130193817-87be9f91 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T19:38:17.812Z | HASH_OK |
| UAP-EV-20261130193817-bd2da605 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T19:38:17.526Z | HASH_OK |
| UAP-EV-20261130193817-c050cf23 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T19:38:17.839Z | HASH_OK |
| UAP-EV-20261130193817-c6f5782a | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T19:38:17.616Z | HASH_OK |
| UAP-EV-20261130193817-c76e2b12 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T19:38:17.490Z | HASH_OK |
| UAP-EV-20261130193817-e0a3f3f0 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T19:38:17.083Z | HASH_OK |
| UAP-EV-20261130193817-e4826103 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T19:38:17.371Z | HASH_OK |
| UAP-EV-20261130193817-fd02bb38 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T19:38:17.960Z | HASH_OK |
| UAP-EV-20261130193818-bff94ec4 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T19:38:18.919Z | HASH_OK |
| UAP-EV-20261130193819-8088c6c5 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T19:38:19.029Z | HASH_OK |
| UAP-EV-20261130193823-020b52d9 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T19:38:23.716Z | HASH_OK |
| UAP-EV-20261130193823-6831ad59 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T19:38:23.230Z | HASH_OK |
| UAP-EV-20261130193823-6cb02329 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T19:38:23.341Z | HASH_OK |
| UAP-EV-20261130193823-7c7e68f0 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T19:38:23.458Z | HASH_OK |
| UAP-EV-20261130193823-8a0c059d | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T19:38:23.744Z | HASH_OK |
| UAP-EV-20261130193823-b27c8c58 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T19:38:23.200Z | HASH_OK |
| UAP-EV-20261130193823-d88b0849 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T19:38:23.082Z | HASH_OK |
| UAP-EV-20261130193824-25fec015 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T19:38:24.603Z | HASH_OK |
| UAP-EV-20261130193824-74bc378d | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T19:38:24.443Z | HASH_OK |
| UAP-EV-20261130193943-43a2ffc8 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T19:39:43.582Z | HASH_OK |
| UAP-EV-20261130193943-632e7705 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T19:39:43.616Z | HASH_OK |
| UAP-EV-20261130193943-afd9a383 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T19:39:43.502Z | HASH_OK |
| UAP-EV-20261130193951-ec44b71a | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T19:39:51.446Z | HASH_OK |
| UAP-EV-20261130193952-06a7491f | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T19:39:52.674Z | HASH_OK |
| UAP-EV-20261130193952-0f7827f3 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T19:39:52.401Z | HASH_OK |
| UAP-EV-20261130193952-3d70bc7d | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T19:39:52.703Z | HASH_OK |
| UAP-EV-20261130193952-4d9b586d | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T19:39:52.509Z | HASH_OK |
| UAP-EV-20261130193952-b9e6d2f5 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T19:39:52.355Z | HASH_OK |
| UAP-EV-20261130193952-fa8506b1 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T19:39:52.742Z | HASH_OK |
| UAP-EV-20261130193958-94a42750 | task_step | step:probe.step1 | 0 | 2026-11-30T19:39:58.433Z | HASH_OK |
| UAP-EV-20261130193959-592000e8 | task_step | step:probe.step1 | 0 | 2026-11-30T19:39:59.373Z | HASH_OK |
| UAP-EV-20261130194003-4fdd4380 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:40:03.907Z | HASH_OK |
| UAP-EV-20261130194052-7a47a9dd | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T19:40:52.747Z | HASH_OK |
| UAP-EV-20261130194052-abe43167 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T19:40:52.297Z | HASH_OK |
| UAP-EV-20261130194052-e425051a | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T19:40:52.899Z | HASH_OK |
| UAP-EV-20261130194054-02a3a336 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T19:40:54.813Z | HASH_OK |
| UAP-EV-20261130194054-0f944079 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T19:40:54.366Z | HASH_OK |
| UAP-EV-20261130194054-3e6a28bf | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T19:40:54.143Z | HASH_OK |
| UAP-EV-20261130194054-4430d3b5 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T19:40:54.289Z | HASH_OK |
| UAP-EV-20261130194054-7dfbf861 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T19:40:54.436Z | HASH_OK |
| UAP-EV-20261130194054-8a041a84 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T19:40:54.334Z | HASH_OK |
| UAP-EV-20261130194054-d6b7d4cf | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T19:40:54.195Z | HASH_OK |
| UAP-EV-20261130194054-dfba59bf | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T19:40:54.242Z | HASH_OK |
| UAP-EV-20261130194054-e632148a | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T19:40:54.652Z | HASH_OK |
| UAP-EV-20261130194054-f136d0e8 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T19:40:54.406Z | HASH_OK |
| UAP-EV-20261130194054-f769b6ac | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T19:40:54.682Z | HASH_OK |
| UAP-EV-20261130194055-8207399a | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T19:40:55.794Z | HASH_OK |
| UAP-EV-20261130194055-f202cdfb | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T19:40:55.910Z | HASH_OK |
| UAP-EV-20261130194100-0fba9419 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T19:41:00.405Z | HASH_OK |
| UAP-EV-20261130194100-497a2a08 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T19:41:00.377Z | HASH_OK |
| UAP-EV-20261130194100-6b738b55 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T19:41:00.826Z | HASH_OK |
| UAP-EV-20261130194100-71a2990b | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T19:41:00.856Z | HASH_OK |
| UAP-EV-20261130194100-7a62dcaa | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T19:41:00.515Z | HASH_OK |
| UAP-EV-20261130194100-7ac0c9df | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T19:41:00.643Z | HASH_OK |
| UAP-EV-20261130194100-8cf5f9a7 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T19:41:00.931Z | HASH_OK |
| UAP-EV-20261130194100-cadb6e44 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T19:41:00.243Z | HASH_OK |
| UAP-EV-20261130194101-92fdf4dc | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T19:41:01.216Z | HASH_OK |
| UAP-EV-20261130194101-ae9a4879 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T19:41:01.984Z | HASH_OK |
| UAP-EV-20261130194101-ccf4144f | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T19:41:01.243Z | HASH_OK |
| UAP-EV-20261130194102-3d9b8424 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T19:41:02.155Z | HASH_OK |
| UAP-EV-20261130194221-a9f84be5 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T19:42:21.984Z | HASH_OK |
| UAP-EV-20261130194222-563e73b9 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T19:42:22.104Z | HASH_OK |
| UAP-EV-20261130194222-7dc794c1 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T19:42:22.069Z | HASH_OK |
| UAP-EV-20261130194222-ba9a4dd7 | validator_result | uap validate delivery.deployment_integrity | 1 | 2026-11-30T19:42:22.723Z | HASH_OK |
| UAP-EV-20261130194223-07679c8d | cli_command | uap validate --all | 1 | 2026-11-30T19:42:23.851Z | HASH_OK |
| UAP-EV-20261130194223-257a8a68 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T19:42:23.684Z | HASH_OK |
| UAP-EV-20261130194223-2fbeb4a2 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T19:42:23.636Z | HASH_OK |
| UAP-EV-20261130194223-55758530 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T19:42:23.794Z | HASH_OK |
| UAP-EV-20261130194702-a6d453b8 | cli_command | uap verify-visual | 1 | 2026-11-30T19:47:02.885Z | HASH_OK |
| UAP-EV-20261130194702-eb33684e | capability_card | uap verify-visual (npx playwright test --config e2e/visual/playwright.config.ts) | 1 | 2026-11-30T19:47:02.871Z | HASH_OK |
| UAP-EV-20261130195030-fc9af9ef | capability_card | uap verify-e2e (playwright axe + business) | 1 | 2026-11-30T19:50:30.861Z | HASH_OK |
| UAP-EV-20261130195030-fcdcc3d7 | cli_command | uap verify-e2e | 1 | 2026-11-30T19:50:30.874Z | HASH_OK |
| UAP-EV-20261130195041-35bdf094 | capability_card | uap verify-database (go test ./model/ -run TestPhase2DB\|TestIsolatedDB\|TestPhase2FK\|TestSchemaMigration\|TestEnsureSQLite\|TestPhase2EvidenceMarkers\|TestPhase2BusinessFunctions -count=1 -json) | 0 | 2026-11-30T19:50:41.822Z | HASH_OK |
| UAP-EV-20261130195041-654849d5 | cli_command | uap verify-database | 0 | 2026-11-30T19:50:41.835Z | HASH_OK |
| UAP-EV-20261130195046-693d4443 | capability_card | uap verify-payment (go test ./service/paymentsandbox/ -run Test -count=1 -json) | 0 | 2026-11-30T19:50:46.946Z | HASH_OK |
| UAP-EV-20261130195046-fc853be0 | cli_command | uap verify-payment | 0 | 2026-11-30T19:50:46.960Z | HASH_OK |
| UAP-EV-20261130195125-96c252df | capability_card | uap verify-security (business negative tests + gitleaks) | 1 | 2026-11-30T19:51:25.919Z | HASH_OK |
| UAP-EV-20261130195125-f3ffabdc | cli_command | uap verify-security | 1 | 2026-11-30T19:51:25.932Z | HASH_OK |
| UAP-EV-20261130195146-34bf0d75 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T19:51:46.899Z | HASH_OK |
| UAP-EV-20261130195146-c4e7e983 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T19:51:46.576Z | HASH_OK |
| UAP-EV-20261130195147-9d3ea268 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T19:51:47.034Z | HASH_OK |
| UAP-EV-20261130195148-1a845185 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T19:51:48.263Z | HASH_OK |
| UAP-EV-20261130195148-245b7f6c | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T19:51:48.187Z | HASH_OK |
| UAP-EV-20261130195148-312dceda | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T19:51:48.546Z | HASH_OK |
| UAP-EV-20261130195148-336b4743 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T19:51:48.575Z | HASH_OK |
| UAP-EV-20261130195148-39127603 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T19:51:48.702Z | HASH_OK |
| UAP-EV-20261130195148-502732d2 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T19:51:48.292Z | HASH_OK |
| UAP-EV-20261130195148-53c4c6d4 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T19:51:48.356Z | HASH_OK |
| UAP-EV-20261130195148-6113998e | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T19:51:48.225Z | HASH_OK |
| UAP-EV-20261130195148-8657baf1 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T19:51:48.328Z | HASH_OK |
| UAP-EV-20261130195148-a9610ef3 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T19:51:48.097Z | HASH_OK |
| UAP-EV-20261130195148-e35ea312 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T19:51:48.143Z | HASH_OK |
| UAP-EV-20261130195149-5f26036e | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T19:51:49.708Z | HASH_OK |
| UAP-EV-20261130195149-a1b11fe8 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T19:51:49.921Z | HASH_OK |
| UAP-EV-20261130195155-13e503b2 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T19:51:55.455Z | HASH_OK |
| UAP-EV-20261130195155-63405b44 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T19:51:55.307Z | HASH_OK |
| UAP-EV-20261130195155-785ea65d | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T19:51:55.758Z | HASH_OK |
| UAP-EV-20261130195155-a509ac0d | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T19:51:55.486Z | HASH_OK |
| UAP-EV-20261130195155-a55ce7b8 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T19:51:55.622Z | HASH_OK |
| UAP-EV-20261130195156-46e87385 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T19:51:56.965Z | HASH_OK |
| UAP-EV-20261130195156-66e46e80 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T19:51:56.078Z | HASH_OK |
| UAP-EV-20261130195156-abbd3571 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T19:51:56.795Z | HASH_OK |
| UAP-EV-20261130195156-ad4a7215 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T19:51:56.044Z | HASH_OK |
| UAP-EV-20261130195317-a2965cd7 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T19:53:17.349Z | HASH_OK |
| UAP-EV-20261130195317-c7d3bbdf | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T19:53:17.316Z | HASH_OK |
| UAP-EV-20261130195317-dfd0acc4 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T19:53:17.230Z | HASH_OK |
| UAP-EV-20261130195325-2737d149 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T19:53:25.749Z | HASH_OK |
| UAP-EV-20261130195326-5fb5f06a | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T19:53:26.893Z | HASH_OK |
| UAP-EV-20261130195326-8434bb44 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T19:53:26.922Z | HASH_OK |
| UAP-EV-20261130195326-8f665061 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T19:53:26.991Z | HASH_OK |
| UAP-EV-20261130195326-c8446c27 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T19:53:26.716Z | HASH_OK |
| UAP-EV-20261130195326-f82f09f3 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T19:53:26.612Z | HASH_OK |
| UAP-EV-20261130195326-fcd210b8 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T19:53:26.568Z | HASH_OK |
| UAP-EV-20261130195332-55ba29c2 | task_step | step:probe.step1 | 0 | 2026-11-30T19:53:32.748Z | HASH_OK |
| UAP-EV-20261130195333-e56623e4 | task_step | step:probe.step1 | 0 | 2026-11-30T19:53:33.799Z | HASH_OK |
| UAP-EV-20261130195338-b46cb846 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:53:38.215Z | HASH_OK |
| UAP-EV-20261130195339-c63e2a3d | requirement_behavior_verification | go test ./service/paymentsandbox/ -count=1 -v -run TestDuplicateNotificationIsIdempotent\|TestSignatureVerificationRejectsTampered\|TestOrderQueryFourState\|TestRefundStatusIdempotent\|TestAmountSnapshotMismatchRejected | 0 | 2026-11-30T19:53:39.010Z | HASH_OK |
| UAP-EV-20261130195339-cc963a08 | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-11-30T19:53:39.025Z | HASH_OK |
| UAP-EV-20261130195339-ee57c3a4 | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-11-30T19:53:39.039Z | HASH_OK |
| UAP-EV-20261130195341-b66d8b5e | cli_command | uap verify-requirements | 0 | 2026-11-30T19:53:41.251Z | HASH_OK |
| UAP-EV-20261130195342-9ce89281 | uap_real_code_repair_e2e | node .uap/tools/real-repair-e2e.mjs && node .uap/tools/independent-regression-e2e.mjs /var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uap-rrepair-DkArnr 60000 | 0 | 2026-11-30T19:53:42.827Z | HASH_OK |
| UAP-EV-20261130195346-b59a91dd | cli_command | uap report --final | 0 | 2026-11-30T19:53:46.481Z | HASH_OK |
| UAP-EV-20261130195354-1e068ddd | cli_command | uap status --json | 0 | 2026-11-30T19:53:54.042Z | HASH_OK |
| UAP-EV-20261130195354-5a46d7cc | cli_command | uap accept | 1 | 2026-11-30T19:53:54.071Z | HASH_OK |
| UAP-EV-20261130195407-adfbcaf8 | cli_command | uap status | 0 | 2026-11-30T19:54:07.793Z | HASH_OK |
| UAP-EV-20261130195708-51ace58e | cli_command | uap build | 0 | 2026-11-30T19:57:08.337Z | HASH_OK |
| UAP-EV-20261130195713-16a4a632 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T19:57:13.949Z | HASH_OK |
| UAP-EV-20261130195713-35223ca3 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T19:57:13.862Z | HASH_OK |
| UAP-EV-20261130195713-5b485638 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T19:57:13.919Z | HASH_OK |
| UAP-EV-20261130195713-73c1ecbb | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T19:57:13.976Z | HASH_OK |
| UAP-EV-20261130195713-8769d79a | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:57:13.934Z | HASH_OK |
| UAP-EV-20261130195713-8ccba740 | real_code_repair_result | — | 0 | 2026-11-30T19:57:13.989Z | HASH_OK |
| UAP-EV-20261130195713-a8ab471c | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:57:13.962Z | HASH_OK |
| UAP-EV-20261130195824-77d50324 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T19:58:24.566Z | HASH_OK |
| UAP-EV-20261130195824-97ee0bdf | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T19:58:24.098Z | HASH_OK |
| UAP-EV-20261130195824-b99bcae4 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T19:58:24.428Z | HASH_OK |
| UAP-EV-20261130195825-682cfcff | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T19:58:25.741Z | HASH_OK |
| UAP-EV-20261130195825-8726989d | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T19:58:25.613Z | HASH_OK |
| UAP-EV-20261130195825-a564b936 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T19:58:25.659Z | HASH_OK |
| UAP-EV-20261130195825-a7310d20 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T19:58:25.703Z | HASH_OK |
| UAP-EV-20261130195825-b020930d | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T19:58:25.847Z | HASH_OK |
| UAP-EV-20261130195825-d7b86d05 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T19:58:25.780Z | HASH_OK |
| UAP-EV-20261130195825-e123c416 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T19:58:25.812Z | HASH_OK |
| UAP-EV-20261130195825-f561d6b5 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T19:58:25.877Z | HASH_OK |
| UAP-EV-20261130195826-1553d9ed | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T19:58:26.097Z | HASH_OK |
| UAP-EV-20261130195826-3ef32895 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T19:58:26.068Z | HASH_OK |
| UAP-EV-20261130195826-7923591f | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T19:58:26.216Z | HASH_OK |
| UAP-EV-20261130195827-e0f01194 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T19:58:27.194Z | HASH_OK |
| UAP-EV-20261130195827-f76c3f2e | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T19:58:27.313Z | HASH_OK |
| UAP-EV-20261130195831-d8183cee | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T19:58:31.924Z | HASH_OK |
| UAP-EV-20261130195832-506c2ae7 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T19:58:32.619Z | HASH_OK |
| UAP-EV-20261130195832-6de8a546 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T19:58:32.590Z | HASH_OK |
| UAP-EV-20261130195832-85ea91dd | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T19:58:32.092Z | HASH_OK |
| UAP-EV-20261130195832-bca93dc8 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T19:58:32.332Z | HASH_OK |
| UAP-EV-20261130195832-c99381a4 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T19:58:32.063Z | HASH_OK |
| UAP-EV-20261130195832-e812318d | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T19:58:32.207Z | HASH_OK |
| UAP-EV-20261130195833-39bc0dd4 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T19:58:33.457Z | HASH_OK |
| UAP-EV-20261130195833-48621b42 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T19:58:33.633Z | HASH_OK |
| UAP-EV-20261130195944-9128b152 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T19:59:44.972Z | HASH_OK |
| UAP-EV-20261130195944-a65e10d9 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T19:59:44.828Z | HASH_OK |
| UAP-EV-20261130195945-9d4a6fdf | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T19:59:45.017Z | HASH_OK |
| UAP-EV-20261130195954-d083a4fd | validator_result | uap validate delivery.deployment_integrity | 1 | 2026-11-30T19:59:54.256Z | HASH_OK |
| UAP-EV-20261130195955-1872db03 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T19:59:55.564Z | HASH_OK |
| UAP-EV-20261130195955-2783f260 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T19:59:55.595Z | HASH_OK |
| UAP-EV-20261130195955-2ba7c5d6 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T19:59:55.274Z | HASH_OK |
| UAP-EV-20261130195955-46f68803 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T19:59:55.225Z | HASH_OK |
| UAP-EV-20261130195955-874c5349 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T19:59:55.383Z | HASH_OK |
| UAP-EV-20261130195955-dac9d4fc | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T19:59:55.757Z | HASH_OK |
| UAP-EV-20261130200002-edf71fb6 | task_step | step:probe.step1 | 0 | 2026-11-30T20:00:02.439Z | HASH_OK |
| UAP-EV-20261130200003-c2d1ff48 | task_step | step:probe.step1 | 0 | 2026-11-30T20:00:03.512Z | HASH_OK |
| UAP-EV-20261130200008-f4113ea2 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:00:08.349Z | HASH_OK |
| UAP-EV-20261130200015-a6bb6066 | task_step | step:probe.step1 | 0 | 2026-11-30T20:00:15.913Z | HASH_OK |
| UAP-EV-20261130200016-4d433bfe | task_step | step:probe.step1 | 0 | 2026-11-30T20:00:16.932Z | HASH_OK |
| UAP-EV-20261130200021-3032f4cf | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:00:21.671Z | HASH_OK |
| UAP-EV-20261130200030-3fc2bb66 | task_step | step:probe.step1 | 0 | 2026-11-30T20:00:30.473Z | HASH_OK |
| UAP-EV-20261130200032-7379dc37 | task_step | step:probe.step1 | 0 | 2026-11-30T20:00:32.051Z | HASH_OK |
| UAP-EV-20261130200036-b090714d | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:00:36.922Z | HASH_OK |
| UAP-EV-20261130200044-740cac82 | task_step | step:probe.step1 | 0 | 2026-11-30T20:00:44.036Z | HASH_OK |
| UAP-EV-20261130200045-fa025bd1 | task_step | step:probe.step1 | 0 | 2026-11-30T20:00:45.125Z | HASH_OK |
| UAP-EV-20261130200049-1e2690c8 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:00:49.660Z | HASH_OK |
| UAP-EV-20261130200057-c6756d61 | task_step | step:probe.step1 | 0 | 2026-11-30T20:00:57.210Z | HASH_OK |
| UAP-EV-20261130200058-d3ad7cbe | task_step | step:probe.step1 | 0 | 2026-11-30T20:00:58.413Z | HASH_OK |
| UAP-EV-20261130200104-ba969343 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:01:04.006Z | HASH_OK |
| UAP-EV-20261130200105-87c309d6 | task_step | step:__health_step__ | 0 | 2026-11-30T20:01:05.828Z | HASH_OK |
| UAP-EV-20261130200106-ffe5e9aa | task_result | uap task run UAP-TASK-HEALTH-20261130200105-1ac43612 | 0 | 2026-11-30T20:01:06.656Z | HASH_OK |
| UAP-EV-20261130200108-86a25fe3 | task_step | step:probe.step1 | 0 | 2026-11-30T20:01:08.486Z | HASH_OK |
| UAP-EV-20261130200109-712d08ee | task_step | step:probe.step3 | 0 | 2026-11-30T20:01:09.792Z | HASH_OK |
| UAP-EV-20261130200109-c0b8538b | task_step | step:probe.step2 | 0 | 2026-11-30T20:01:09.572Z | HASH_OK |
| UAP-EV-20261130200109-d7c8b7bf | recovery | uap task resume UAP-TASK-INTERRUPT-20261130200107-fd372c63 | 0 | 2026-11-30T20:01:09.028Z | HASH_OK |
| UAP-EV-20261130200110-16cf9bb6 | task_result | uap task run UAP-TASK-INTERRUPT-20261130200107-fd372c63 | 0 | 2026-11-30T20:01:10.499Z | HASH_OK |
| UAP-EV-20261130200111-b8ae0eca | health_probe | evidence-engine.health() | 0 | 2026-11-30T20:01:11.123Z | HASH_OK |
| UAP-EV-20261130200111-cf9273f1 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130200107-fd372c63 | 0 | 2026-11-30T20:01:11.107Z | HASH_OK |
| UAP-EV-20261130200112-0443ca53 | task_step | step:probe.step1 | 0 | 2026-11-30T20:01:12.437Z | HASH_OK |
| UAP-EV-20261130200112-68e0940a | recovery | uap task resume UAP-TASK-INTERRUPT-20261130200111-f77ef4bd | 0 | 2026-11-30T20:01:12.951Z | HASH_OK |
| UAP-EV-20261130200113-b5e91595 | task_step | step:probe.step2 | 0 | 2026-11-30T20:01:13.413Z | HASH_OK |
| UAP-EV-20261130200113-fe00b435 | task_step | step:probe.step3 | 0 | 2026-11-30T20:01:13.747Z | HASH_OK |
| UAP-EV-20261130200114-0c1b2ceb | task_result | uap task run UAP-TASK-INTERRUPT-20261130200111-f77ef4bd | 0 | 2026-11-30T20:01:14.401Z | HASH_OK |
| UAP-EV-20261130200114-b3b5e8ec | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130200111-f77ef4bd | 0 | 2026-11-30T20:01:14.859Z | HASH_OK |
| UAP-EV-20261130200115-bb508570 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T20:01:15.444Z | HASH_OK |
| UAP-EV-20261130200116-9ec6e133 | task_result | uap task run UAP-TASK-TEST-20261130200114-aa622c28 | 0 | 2026-11-30T20:01:16.104Z | HASH_OK |
| UAP-EV-20261130200117-08854a70 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T20:01:17.007Z | HASH_OK |
| UAP-EV-20261130200117-c7880d38 | task_result | uap task run UAP-TASK-TEST-20261130200116-9aa8e3d2 | 1 | 2026-11-30T20:01:17.820Z | HASH_OK |
| UAP-EV-20261130200118-0f0e046f | workflow_step | workflow:validate_environment | 0 | 2026-11-30T20:01:18.319Z | HASH_OK |
| UAP-EV-20261130200118-4f58c523 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T20:01:18.877Z | HASH_OK |
| UAP-EV-20261130200118-e76cacdc | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T20:01:18.891Z | HASH_OK |
| UAP-EV-20261130200119-07ed58c6 | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T20:01:19.376Z | HASH_OK |
| UAP-EV-20261130200119-2a99c578 | task_step | step:test_idempotency | 0 | 2026-11-30T20:01:19.609Z | HASH_OK |
| UAP-EV-20261130200119-30a4de50 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T20:01:19.133Z | HASH_OK |
| UAP-EV-20261130200119-3684cab9 | task_step | step:test_concurrency | 0 | 2026-11-30T20:01:19.857Z | HASH_OK |
| UAP-EV-20261130200119-386895a5 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T20:01:19.843Z | HASH_OK |
| UAP-EV-20261130200119-acb5d016 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T20:01:19.595Z | HASH_OK |
| UAP-EV-20261130200119-c3eadfd9 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T20:01:19.119Z | HASH_OK |
| UAP-EV-20261130200119-dbd9e864 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T20:01:19.362Z | HASH_OK |
| UAP-EV-20261130200120-14bc5f45 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T20:01:20.323Z | HASH_OK |
| UAP-EV-20261130200120-2b94f426 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T20:01:20.549Z | HASH_OK |
| UAP-EV-20261130200120-30dc56b9 | task_step | step:test_failure_recovery | 0 | 2026-11-30T20:01:20.337Z | HASH_OK |
| UAP-EV-20261130200120-71990993 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T20:01:20.072Z | HASH_OK |
| UAP-EV-20261130200120-c8c7f1c2 | task_step | step:verify_reconciliation | 0 | 2026-11-30T20:01:20.564Z | HASH_OK |
| UAP-EV-20261130200120-f764b00d | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T20:01:20.087Z | HASH_OK |
| UAP-EV-20261130200121-db485d19 | task_result | uap task run UAP-TASK-20261130200118-c683c7ea | 0 | 2026-11-30T20:01:21.264Z | HASH_OK |
| UAP-EV-20261130200135-3674fc85 | cli_command | uap test --all | 0 | 2026-11-30T20:01:35.676Z | HASH_OK |
| UAP-EV-20261130200135-e8002182 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T20:01:35.603Z | HASH_OK |
| UAP-EV-20261130200251-72b15f5d | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T20:02:51.794Z | HASH_OK |
| UAP-EV-20261130200251-8d319186 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T20:02:51.935Z | HASH_OK |
| UAP-EV-20261130200251-cda0ab67 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T20:02:51.467Z | HASH_OK |
| UAP-EV-20261130200252-880bdf7a | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T20:02:52.919Z | HASH_OK |
| UAP-EV-20261130200252-f093a7bd | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T20:02:52.965Z | HASH_OK |
| UAP-EV-20261130200253-2a7b78f3 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T20:02:53.414Z | HASH_OK |
| UAP-EV-20261130200253-429adf16 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T20:02:53.091Z | HASH_OK |
| UAP-EV-20261130200253-44c36d83 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T20:02:53.530Z | HASH_OK |
| UAP-EV-20261130200253-71cc3533 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T20:02:53.159Z | HASH_OK |
| UAP-EV-20261130200253-766ad559 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T20:02:53.009Z | HASH_OK |
| UAP-EV-20261130200253-96bb7261 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T20:02:53.385Z | HASH_OK |
| UAP-EV-20261130200253-a21d73f7 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T20:02:53.048Z | HASH_OK |
| UAP-EV-20261130200253-c1539937 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T20:02:53.123Z | HASH_OK |
| UAP-EV-20261130200253-d1dea23b | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T20:02:53.188Z | HASH_OK |
| UAP-EV-20261130200254-2ebcfa45 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T20:02:54.638Z | HASH_OK |
| UAP-EV-20261130200254-c7a0eae4 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T20:02:54.766Z | HASH_OK |
| UAP-EV-20261130200300-0ce051a5 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T20:03:00.825Z | HASH_OK |
| UAP-EV-20261130200300-96983729 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T20:03:00.665Z | HASH_OK |
| UAP-EV-20261130200300-e0f6fd63 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T20:03:00.981Z | HASH_OK |
| UAP-EV-20261130200300-ee210dce | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T20:03:00.856Z | HASH_OK |
| UAP-EV-20261130200301-186fcbed | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T20:03:01.394Z | HASH_OK |
| UAP-EV-20261130200301-7475b0eb | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T20:03:01.115Z | HASH_OK |
| UAP-EV-20261130200301-f4ecc33c | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T20:03:01.427Z | HASH_OK |
| UAP-EV-20261130200302-6e76b42a | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T20:03:02.463Z | HASH_OK |
| UAP-EV-20261130200302-9a302af4 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T20:03:02.283Z | HASH_OK |
| UAP-EV-20261130200423-26aa2e51 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T20:04:23.167Z | HASH_OK |
| UAP-EV-20261130200423-628b8da7 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T20:04:23.017Z | HASH_OK |
| UAP-EV-20261130200423-76b02b7a | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T20:04:23.133Z | HASH_OK |
| UAP-EV-20261130200432-8cb0a1ff | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T20:04:32.204Z | HASH_OK |
| UAP-EV-20261130200433-68fb498e | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:04:33.484Z | HASH_OK |
| UAP-EV-20261130200433-78f216e6 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T20:04:33.689Z | HASH_OK |
| UAP-EV-20261130200433-997b5415 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T20:04:33.759Z | HASH_OK |
| UAP-EV-20261130200433-a30067a7 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:04:33.376Z | HASH_OK |
| UAP-EV-20261130200433-c8eb0ec7 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T20:04:33.329Z | HASH_OK |
| UAP-EV-20261130200433-db7cf921 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T20:04:33.658Z | HASH_OK |
| UAP-EV-20261130200439-7dba5bbf | task_step | step:probe.step1 | 0 | 2026-11-30T20:04:39.836Z | HASH_OK |
| UAP-EV-20261130200440-c7080e1f | task_step | step:probe.step1 | 0 | 2026-11-30T20:04:40.895Z | HASH_OK |
| UAP-EV-20261130200445-a08426ac | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:04:45.598Z | HASH_OK |
| UAP-EV-20261130200516-60b4f6dc | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T20:05:16.885Z | HASH_OK |
| UAP-EV-20261130200516-b92ff59d | cli_command | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T20:05:16.978Z | HASH_OK |
| UAP-EV-20261130200523-33561bfe | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T20:05:23.953Z | HASH_OK |
| UAP-EV-20261130200524-92847370 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T20:05:24.417Z | HASH_OK |
| UAP-EV-20261130200524-d197ed14 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T20:05:24.277Z | HASH_OK |
| UAP-EV-20261130200525-2e5a5d3f | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T20:05:25.879Z | HASH_OK |
| UAP-EV-20261130200525-546369fb | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T20:05:25.702Z | HASH_OK |
| UAP-EV-20261130200525-745f533b | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T20:05:25.814Z | HASH_OK |
| UAP-EV-20261130200525-7debad75 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T20:05:25.609Z | HASH_OK |
| UAP-EV-20261130200525-b1327736 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T20:05:25.656Z | HASH_OK |
| UAP-EV-20261130200525-b9aebe40 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T20:05:25.849Z | HASH_OK |
| UAP-EV-20261130200525-e85d5fa1 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T20:05:25.744Z | HASH_OK |
| UAP-EV-20261130200525-fa569865 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T20:05:25.781Z | HASH_OK |
| UAP-EV-20261130200526-427005f9 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T20:05:26.085Z | HASH_OK |
| UAP-EV-20261130200526-9c93f6f1 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T20:05:26.123Z | HASH_OK |
| UAP-EV-20261130200526-9ccdc79b | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T20:05:26.241Z | HASH_OK |
| UAP-EV-20261130200527-4ec73431 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T20:05:27.390Z | HASH_OK |
| UAP-EV-20261130200527-62211064 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T20:05:27.261Z | HASH_OK |
| UAP-EV-20261130200532-48518bff | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T20:05:32.693Z | HASH_OK |
| UAP-EV-20261130200532-4f7d352e | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T20:05:32.833Z | HASH_OK |
| UAP-EV-20261130200532-5191947d | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T20:05:32.866Z | HASH_OK |
| UAP-EV-20261130200532-88dbe6d4 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T20:05:32.990Z | HASH_OK |
| UAP-EV-20261130200533-0f520492 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T20:05:33.386Z | HASH_OK |
| UAP-EV-20261130200533-964be151 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T20:05:33.120Z | HASH_OK |
| UAP-EV-20261130200533-d1240701 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T20:05:33.415Z | HASH_OK |
| UAP-EV-20261130200534-8f8f2a7d | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T20:05:34.429Z | HASH_OK |
| UAP-EV-20261130200534-c18759cc | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T20:05:34.158Z | HASH_OK |
| UAP-EV-20261130200655-04f1e706 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T20:06:55.357Z | HASH_OK |
| UAP-EV-20261130200655-5f66ef21 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T20:06:55.252Z | HASH_OK |
| UAP-EV-20261130200655-6c49a628 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T20:06:55.392Z | HASH_OK |
| UAP-EV-20261130200704-ac8ea7b8 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T20:07:04.824Z | HASH_OK |
| UAP-EV-20261130200705-f828de57 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T20:07:05.922Z | HASH_OK |
| UAP-EV-20261130200705-f94b81cc | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:07:05.970Z | HASH_OK |
| UAP-EV-20261130200706-87e99f77 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T20:07:06.266Z | HASH_OK |
| UAP-EV-20261130200706-8d84a738 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:07:06.079Z | HASH_OK |
| UAP-EV-20261130200706-96fd45c5 | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T20:07:06.373Z | HASH_OK |
| UAP-EV-20261130200706-a4c403a0 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T20:07:06.298Z | HASH_OK |
| UAP-EV-20261130200747-9ea752da | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T20:07:47.332Z | HASH_OK |
| UAP-EV-20261130200747-c6d9d23f | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T20:07:47.823Z | HASH_OK |
| UAP-EV-20261130200748-471c048e | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T20:07:48.060Z | HASH_OK |
| UAP-EV-20261130200749-10e658cd | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T20:07:49.691Z | HASH_OK |
| UAP-EV-20261130200749-6177f15a | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T20:07:49.623Z | HASH_OK |
| UAP-EV-20261130200749-676b142e | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T20:07:49.862Z | HASH_OK |
| UAP-EV-20261130200749-8bcd654c | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T20:07:49.486Z | HASH_OK |
| UAP-EV-20261130200749-9e20d84b | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T20:07:49.969Z | HASH_OK |
| UAP-EV-20261130200749-a9677432 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T20:07:49.555Z | HASH_OK |
| UAP-EV-20261130200749-e62eeea7 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T20:07:49.915Z | HASH_OK |
| UAP-EV-20261130200750-10585b4c | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T20:07:50.279Z | HASH_OK |
| UAP-EV-20261130200750-1e89bc16 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T20:07:50.010Z | HASH_OK |
| UAP-EV-20261130200750-5bcdfa3b | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T20:07:50.319Z | HASH_OK |
| UAP-EV-20261130200750-d27b3cbf | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T20:07:50.473Z | HASH_OK |
| UAP-EV-20261130200751-2ee7793f | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T20:07:51.686Z | HASH_OK |
| UAP-EV-20261130200751-3353041c | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T20:07:51.850Z | HASH_OK |
| UAP-EV-20261130200757-1f2cc057 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T20:07:57.503Z | HASH_OK |
| UAP-EV-20261130200757-3253ccb4 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T20:07:57.365Z | HASH_OK |
| UAP-EV-20261130200757-7f8c644c | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T20:07:57.652Z | HASH_OK |
| UAP-EV-20261130200757-d36a91fc | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T20:07:57.791Z | HASH_OK |
| UAP-EV-20261130200757-e6bb5d60 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T20:07:57.534Z | HASH_OK |
| UAP-EV-20261130200758-37c0701c | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T20:07:58.977Z | HASH_OK |
| UAP-EV-20261130200758-a53a0a5a | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T20:07:58.178Z | HASH_OK |
| UAP-EV-20261130200758-f153f6ef | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T20:07:58.213Z | HASH_OK |
| UAP-EV-20261130200759-4c0121c7 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T20:07:59.174Z | HASH_OK |
| UAP-EV-20261130200923-414930cd | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T20:09:23.969Z | HASH_OK |
| UAP-EV-20261130200923-9c7b5df0 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T20:09:23.919Z | HASH_OK |
| UAP-EV-20261130200923-be621e94 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T20:09:23.748Z | HASH_OK |
| UAP-EV-20261130200936-373de4e6 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T20:09:36.525Z | HASH_OK |
| UAP-EV-20261130200937-8e77a434 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:09:37.830Z | HASH_OK |
| UAP-EV-20261130200937-befc7ace | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T20:09:37.526Z | HASH_OK |
| UAP-EV-20261130200937-eb918989 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:09:37.576Z | HASH_OK |
| UAP-EV-20261130200938-4441242a | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T20:09:38.168Z | HASH_OK |
| UAP-EV-20261130200938-9750e50e | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T20:09:38.048Z | HASH_OK |
| UAP-EV-20261130200938-c7e70b6a | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T20:09:38.087Z | HASH_OK |
| UAP-EV-20261130200947-e79346d8 | task_step | step:probe.step1 | 0 | 2026-11-30T20:09:47.234Z | HASH_OK |
| UAP-EV-20261130200948-f6fc5867 | task_step | step:probe.step1 | 0 | 2026-11-30T20:09:48.585Z | HASH_OK |
| UAP-EV-20261130200954-9c558045 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:09:54.241Z | HASH_OK |
| UAP-EV-20261130201037-1a85d0df | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T20:10:37.546Z | HASH_OK |
| UAP-EV-20261130201037-9162bea9 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T20:10:37.692Z | HASH_OK |
| UAP-EV-20261130201037-e37f4296 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T20:10:37.219Z | HASH_OK |
| UAP-EV-20261130201039-072bc80c | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T20:10:39.532Z | HASH_OK |
| UAP-EV-20261130201039-1492a35a | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T20:10:39.793Z | HASH_OK |
| UAP-EV-20261130201039-16f9a6c8 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T20:10:39.497Z | HASH_OK |
| UAP-EV-20261130201039-3faf4ed2 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T20:10:39.756Z | HASH_OK |
| UAP-EV-20261130201039-79f894c3 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T20:10:39.424Z | HASH_OK |
| UAP-EV-20261130201039-81ca2ba4 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T20:10:39.459Z | HASH_OK |
| UAP-EV-20261130201039-874ba1b3 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T20:10:39.159Z | HASH_OK |
| UAP-EV-20261130201039-a5a7cf58 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T20:10:39.311Z | HASH_OK |
| UAP-EV-20261130201039-b04845dd | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T20:10:39.374Z | HASH_OK |
| UAP-EV-20261130201039-c89590e8 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T20:10:39.916Z | HASH_OK |
| UAP-EV-20261130201039-e8e1ef03 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T20:10:39.236Z | HASH_OK |
| UAP-EV-20261130201040-1291e228 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T20:10:40.931Z | HASH_OK |
| UAP-EV-20261130201041-60c05c21 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T20:10:41.055Z | HASH_OK |
| UAP-EV-20261130201046-1a6d4e85 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T20:10:46.406Z | HASH_OK |
| UAP-EV-20261130201046-2560504c | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T20:10:46.546Z | HASH_OK |
| UAP-EV-20261130201046-52ea0309 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T20:10:46.826Z | HASH_OK |
| UAP-EV-20261130201046-7722d835 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T20:10:46.575Z | HASH_OK |
| UAP-EV-20261130201046-bed07bf2 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T20:10:46.701Z | HASH_OK |
| UAP-EV-20261130201047-23d78663 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T20:10:47.961Z | HASH_OK |
| UAP-EV-20261130201047-9ca820a5 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T20:10:47.120Z | HASH_OK |
| UAP-EV-20261130201047-d9dea86f | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T20:10:47.090Z | HASH_OK |
| UAP-EV-20261130201048-3466316b | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T20:10:48.144Z | HASH_OK |
| UAP-EV-20261130201208-9c7a586c | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T20:12:08.216Z | HASH_OK |
| UAP-EV-20261130201208-c128dc7a | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T20:12:08.066Z | HASH_OK |
| UAP-EV-20261130201208-dbfaa778 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T20:12:08.180Z | HASH_OK |
| UAP-EV-20261130201216-59b9831c | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T20:12:16.777Z | HASH_OK |
| UAP-EV-20261130201217-2a0b383e | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T20:12:17.782Z | HASH_OK |
| UAP-EV-20261130201217-564f0e79 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:12:17.957Z | HASH_OK |
| UAP-EV-20261130201217-83ae3a01 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:12:17.831Z | HASH_OK |
| UAP-EV-20261130201218-22520559 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T20:12:18.165Z | HASH_OK |
| UAP-EV-20261130201218-3169c41f | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T20:12:18.236Z | HASH_OK |
| UAP-EV-20261130201218-a1e56a9a | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T20:12:18.136Z | HASH_OK |
| UAP-EV-20261130201224-7b6c2125 | task_step | step:probe.step1 | 0 | 2026-11-30T20:12:24.325Z | HASH_OK |
| UAP-EV-20261130201225-40cfd2be | task_step | step:probe.step1 | 0 | 2026-11-30T20:12:25.513Z | HASH_OK |
| UAP-EV-20261130201230-44186cc3 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:12:30.334Z | HASH_OK |
| UAP-EV-20261130201306-2d2d759b | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T20:13:06.564Z | HASH_OK |
| UAP-EV-20261130201306-ad36cdb3 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T20:13:06.977Z | HASH_OK |
| UAP-EV-20261130201307-165e29cb | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T20:13:07.944Z | HASH_OK |
| UAP-EV-20261130201307-230ef34b | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T20:13:07.596Z | HASH_OK |
| UAP-EV-20261130201307-37daccdd | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T20:13:07.740Z | HASH_OK |
| UAP-EV-20261130201307-65c906c8 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T20:13:07.555Z | HASH_OK |
| UAP-EV-20261130201307-7f7f8653 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T20:13:07.707Z | HASH_OK |
| UAP-EV-20261130201307-aea23350 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T20:13:07.671Z | HASH_OK |
| UAP-EV-20261130201307-b7e88c9d | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T20:13:07.637Z | HASH_OK |
| UAP-EV-20261130201307-c3fb37c9 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T20:13:07.974Z | HASH_OK |
| UAP-EV-20261130201307-cd01141a | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T20:13:07.513Z | HASH_OK |
| UAP-EV-20261130201307-dba66b20 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T20:13:07.112Z | HASH_OK |
| UAP-EV-20261130201307-f6ad24c4 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T20:13:07.469Z | HASH_OK |
| UAP-EV-20261130201308-f858fd08 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T20:13:08.096Z | HASH_OK |
| UAP-EV-20261130201309-55ebc603 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T20:13:09.308Z | HASH_OK |
| UAP-EV-20261130201309-c0a6c101 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T20:13:09.193Z | HASH_OK |
| UAP-EV-20261130201314-3d198ad6 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T20:13:14.941Z | HASH_OK |
| UAP-EV-20261130201314-4e8d32c0 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T20:13:14.308Z | HASH_OK |
| UAP-EV-20261130201314-68cc2e6d | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T20:13:14.036Z | HASH_OK |
| UAP-EV-20261130201314-8bc067bc | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T20:13:14.690Z | HASH_OK |
| UAP-EV-20261130201314-ac5d496f | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T20:13:14.624Z | HASH_OK |
| UAP-EV-20261130201314-b15e0bf2 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T20:13:14.168Z | HASH_OK |
| UAP-EV-20261130201314-b42bdecd | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T20:13:14.197Z | HASH_OK |
| UAP-EV-20261130201314-daa08425 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T20:13:14.421Z | HASH_OK |
| UAP-EV-20261130201314-f73541bf | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T20:13:14.970Z | HASH_OK |
| UAP-EV-20261130201314-fca6c50e | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T20:13:14.595Z | HASH_OK |
| UAP-EV-20261130201315-4fd6cda9 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T20:13:15.883Z | HASH_OK |
| UAP-EV-20261130201315-8ed03b78 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T20:13:15.718Z | HASH_OK |
| UAP-EV-20261130201437-0c0ca8a2 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T20:14:37.174Z | HASH_OK |
| UAP-EV-20261130201437-2a284e90 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T20:14:37.139Z | HASH_OK |
| UAP-EV-20261130201437-8dfbf2c7 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T20:14:37.018Z | HASH_OK |
| UAP-EV-20261130201445-b2fae60c | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T20:14:45.504Z | HASH_OK |
| UAP-EV-20261130201446-13964878 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:14:46.362Z | HASH_OK |
| UAP-EV-20261130201446-13d74b4d | cli_command | uap validate --all | 0 | 2026-11-30T20:14:46.510Z | HASH_OK |
| UAP-EV-20261130201446-a8256f78 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T20:14:46.315Z | HASH_OK |
| UAP-EV-20261130201446-b7cd7936 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:14:46.455Z | HASH_OK |
| UAP-EV-20261130201515-544c2b25 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T20:15:15.394Z | HASH_OK |
| UAP-EV-20261130201515-8614b77d | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T20:15:15.666Z | HASH_OK |
| UAP-EV-20261130201515-ac2beef9 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T20:15:15.795Z | HASH_OK |
| UAP-EV-20261130201516-0fc23ce8 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T20:15:16.835Z | HASH_OK |
| UAP-EV-20261130201516-1b5b4a54 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T20:15:16.875Z | HASH_OK |
| UAP-EV-20261130201516-4470e3b5 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T20:15:16.950Z | HASH_OK |
| UAP-EV-20261130201516-570f8392 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T20:15:16.794Z | HASH_OK |
| UAP-EV-20261130201516-a999c384 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T20:15:16.981Z | HASH_OK |
| UAP-EV-20261130201516-b5d2d417 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T20:15:16.912Z | HASH_OK |
| UAP-EV-20261130201517-66f4016d | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T20:15:17.403Z | HASH_OK |
| UAP-EV-20261130201517-68309650 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T20:15:17.013Z | HASH_OK |
| UAP-EV-20261130201517-776e4a08 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T20:15:17.257Z | HASH_OK |
| UAP-EV-20261130201517-d5b6da37 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T20:15:17.042Z | HASH_OK |
| UAP-EV-20261130201517-f9951a93 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T20:15:17.287Z | HASH_OK |
| UAP-EV-20261130201518-097a923b | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T20:15:18.314Z | HASH_OK |
| UAP-EV-20261130201518-3b0e5074 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T20:15:18.413Z | HASH_OK |
| UAP-EV-20261130201523-122c3d51 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T20:15:23.410Z | HASH_OK |
| UAP-EV-20261130201523-1a8d37e3 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T20:15:23.973Z | HASH_OK |
| UAP-EV-20261130201523-1f58931d | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T20:15:23.553Z | HASH_OK |
| UAP-EV-20261130201523-3432e2be | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T20:15:23.667Z | HASH_OK |
| UAP-EV-20261130201523-46b5a63a | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T20:15:23.287Z | HASH_OK |
| UAP-EV-20261130201523-52158569 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T20:15:23.913Z | HASH_OK |
| UAP-EV-20261130201523-619dd82d | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T20:15:23.440Z | HASH_OK |
| UAP-EV-20261130201524-0d4b0598 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T20:15:24.708Z | HASH_OK |
| UAP-EV-20261130201524-81271d6d | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-11-30T20:15:24.874Z | HASH_OK |
| UAP-EV-20261130201646-23da79d1 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T20:16:46.562Z | HASH_OK |
| UAP-EV-20261130201646-3736716b | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T20:16:46.741Z | HASH_OK |
| UAP-EV-20261130201646-ed5ed50e | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T20:16:46.703Z | HASH_OK |
| UAP-EV-20261130201657-012c061a | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T20:16:57.086Z | HASH_OK |
| UAP-EV-20261130201658-4bdca670 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T20:16:58.037Z | HASH_OK |
| UAP-EV-20261130201658-6ec2e589 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T20:16:58.407Z | HASH_OK |
| UAP-EV-20261130201658-bc62e108 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T20:16:58.445Z | HASH_OK |
| UAP-EV-20261130201658-d56e5acf | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:16:58.087Z | HASH_OK |
| UAP-EV-20261130201658-e026e935 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:16:58.206Z | HASH_OK |
| UAP-EV-20261130201658-e8eeac77 | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-11-30T20:16:58.531Z | HASH_OK |
| UAP-EV-20261130201706-cfa746f0 | task_step | step:probe.step1 | 0 | 2026-11-30T20:17:06.345Z | HASH_OK |
| UAP-EV-20261130201707-d918c4dd | task_step | step:probe.step1 | 0 | 2026-11-30T20:17:07.342Z | HASH_OK |
| UAP-EV-20261130201712-654ba467 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:17:12.491Z | HASH_OK |
| UAP-EV-20261130201713-1e0f4e0f | requirement_behavior_verification | go test ./service/paymentsandbox/ -count=1 -v -run TestDuplicateNotificationIsIdempotent\|TestSignatureVerificationRejectsTampered\|TestOrderQueryFourState\|TestRefundStatusIdempotent\|TestAmountSnapshotMismatchRejected | 0 | 2026-11-30T20:17:13.593Z | HASH_OK |
| UAP-EV-20261130201713-219f8f5e | cli_command | uap verify-requirements | 1 | 2026-11-30T20:17:13.916Z | HASH_OK |
| UAP-EV-20261130201713-c31c1f22 | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-11-30T20:17:13.622Z | HASH_OK |
| UAP-EV-20261130201713-ece3b0c9 | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-11-30T20:17:13.642Z | HASH_OK |
| UAP-EV-20261130201828-c8f714e9 | task_step | step:__health_step__ | 0 | 2026-11-30T20:18:28.569Z | HASH_OK |
| UAP-EV-20261130201829-2f8ffbac | task_result | uap task run UAP-TASK-HEALTH-20261130201827-d960209a | 0 | 2026-11-30T20:18:29.315Z | HASH_OK |
| UAP-EV-20261130201831-67bb969f | task_step | step:probe.step1 | 0 | 2026-11-30T20:18:31.524Z | HASH_OK |
| UAP-EV-20261130201832-852b802e | recovery | uap task resume UAP-TASK-INTERRUPT-20261130201830-518f5d45 | 0 | 2026-11-30T20:18:32.083Z | HASH_OK |
| UAP-EV-20261130201832-a83bc6d6 | task_step | step:probe.step2 | 0 | 2026-11-30T20:18:32.632Z | HASH_OK |
| UAP-EV-20261130201832-f38391d1 | task_step | step:probe.step3 | 0 | 2026-11-30T20:18:32.860Z | HASH_OK |
| UAP-EV-20261130201833-cba6cf7b | task_result | uap task run UAP-TASK-INTERRUPT-20261130201830-518f5d45 | 0 | 2026-11-30T20:18:33.576Z | HASH_OK |
| UAP-EV-20261130201834-046b3ca2 | health_probe | evidence-engine.health() | 0 | 2026-11-30T20:18:34.080Z | HASH_OK |
| UAP-EV-20261130201834-2df9339c | runtime_start | uap doctor | 0 | 2026-11-30T20:18:34.166Z | HASH_OK |
| UAP-EV-20261130201834-745840fb | task_step | step:probe.step1 | 0 | 2026-11-30T20:18:34.890Z | HASH_OK |
| UAP-EV-20261130201834-f647e84b | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130201830-518f5d45 | 0 | 2026-11-30T20:18:34.064Z | HASH_OK |
| UAP-EV-20261130201835-1598e391 | task_step | step:probe.step2 | 0 | 2026-11-30T20:18:35.941Z | HASH_OK |
| UAP-EV-20261130201835-6e99b34c | recovery | uap task resume UAP-TASK-INTERRUPT-20261130201834-7d836e62 | 0 | 2026-11-30T20:18:35.426Z | HASH_OK |
| UAP-EV-20261130201836-013e04f9 | task_result | uap task run UAP-TASK-INTERRUPT-20261130201834-7d836e62 | 0 | 2026-11-30T20:18:36.850Z | HASH_OK |
| UAP-EV-20261130201836-e9f7b728 | task_step | step:probe.step3 | 0 | 2026-11-30T20:18:36.161Z | HASH_OK |
| UAP-EV-20261130201837-d0414f15 | cli_command | uap doctor | 0 | 2026-11-30T20:18:37.353Z | HASH_OK |
| UAP-EV-20261130201837-f5ff7cbc | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130201834-7d836e62 | 0 | 2026-11-30T20:18:37.328Z | HASH_OK |
| UAP-EV-20261130202105-c146277c | cli_command | uap build | 0 | 2026-11-30T20:21:05.989Z | HASH_OK |
| UAP-EV-20261130202113-161c1f80 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T20:21:13.827Z | HASH_OK |
| UAP-EV-20261130202113-4941c5e5 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T20:21:13.697Z | HASH_OK |
| UAP-EV-20261130202113-56a35a96 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T20:21:13.793Z | HASH_OK |
| UAP-EV-20261130202113-7ca10a38 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T20:21:13.771Z | HASH_OK |
| UAP-EV-20261130202113-a33a9f79 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T20:21:13.843Z | HASH_OK |
| UAP-EV-20261130202113-b9a5c7ec | real_code_repair_result | — | 0 | 2026-11-30T20:21:13.858Z | HASH_OK |
| UAP-EV-20261130202113-f5d48b71 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T20:21:13.810Z | HASH_OK |
| UAP-EV-20261130202258-a8256394 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T20:22:58.439Z | HASH_OK |
| UAP-EV-20261130202258-da96fc45 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T20:22:58.868Z | HASH_OK |
| UAP-EV-20261130202259-a81ad9bb | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T20:22:59.092Z | HASH_OK |
| UAP-EV-20261130202300-001b774c | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T20:23:00.704Z | HASH_OK |
| UAP-EV-20261130202300-5ad23280 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T20:23:00.833Z | HASH_OK |
| UAP-EV-20261130202300-aeda2963 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T20:23:00.953Z | HASH_OK |
| UAP-EV-20261130202300-d25d5c1e | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T20:23:00.769Z | HASH_OK |
| UAP-EV-20261130202300-e2ad6285 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T20:23:00.996Z | HASH_OK |
| UAP-EV-20261130202300-f34889ed | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T20:23:00.894Z | HASH_OK |
| UAP-EV-20261130202301-48fe6a4b | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T20:23:01.394Z | HASH_OK |
| UAP-EV-20261130202301-751e1a9e | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T20:23:01.439Z | HASH_OK |
| UAP-EV-20261130202301-96555fc5 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T20:23:01.095Z | HASH_OK |
| UAP-EV-20261130202301-b867bf08 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T20:23:01.603Z | HASH_OK |
| UAP-EV-20261130202301-bf2602c0 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T20:23:01.048Z | HASH_OK |
| UAP-EV-20261130202302-363d7fe0 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T20:23:02.953Z | HASH_OK |
| UAP-EV-20261130202303-3d5dd9ba | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T20:23:03.120Z | HASH_OK |
| UAP-EV-20261130202309-58b2e008 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T20:23:09.962Z | HASH_OK |
| UAP-EV-20261130202309-c72c9400 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T20:23:09.790Z | HASH_OK |
| UAP-EV-20261130202310-23c855e2 | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T20:23:10.153Z | HASH_OK |
| UAP-EV-20261130202310-4d7e57da | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T20:23:10.639Z | HASH_OK |
| UAP-EV-20261130202310-83dd1127 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T20:23:10.683Z | HASH_OK |
| UAP-EV-20261130202310-94106057 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T20:23:10.000Z | HASH_OK |
| UAP-EV-20261130202310-954e4a9a | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T20:23:10.306Z | HASH_OK |
| UAP-EV-20261130202311-28bcf501 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T20:23:11.831Z | HASH_OK |
| UAP-EV-20261130202311-76112f59 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T20:23:11.620Z | HASH_OK |
| UAP-EV-20261130202439-2a3b7799 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T20:24:39.985Z | HASH_OK |
| UAP-EV-20261130202440-0dee7327 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T20:24:40.224Z | HASH_OK |
| UAP-EV-20261130202440-92ff5c03 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T20:24:40.305Z | HASH_OK |
| UAP-EV-20261130202441-18c5990b | validator_result | uap validate delivery.deployment_integrity | 1 | 2026-11-30T20:24:41.431Z | HASH_OK |
| UAP-EV-20261130202443-393d63b8 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T20:24:43.938Z | HASH_OK |
| UAP-EV-20261130202443-77a87efc | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:24:43.158Z | HASH_OK |
| UAP-EV-20261130202443-c636043d | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T20:24:43.071Z | HASH_OK |
| UAP-EV-20261130202443-c9519bc7 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T20:24:43.877Z | HASH_OK |
| UAP-EV-20261130202443-f1884d89 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:24:43.358Z | HASH_OK |
| UAP-EV-20261130202444-39751988 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T20:24:44.083Z | HASH_OK |
| UAP-EV-20261130202456-1431fb94 | task_step | step:probe.step1 | 0 | 2026-11-30T20:24:56.799Z | HASH_OK |
| UAP-EV-20261130202459-e036694d | task_step | step:probe.step1 | 0 | 2026-11-30T20:24:59.559Z | HASH_OK |
| UAP-EV-20261130202510-f87ecb8e | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:25:10.615Z | HASH_OK |
| UAP-EV-20261130202523-919e0642 | task_step | step:probe.step1 | 0 | 2026-11-30T20:25:23.346Z | HASH_OK |
| UAP-EV-20261130202524-df97ff4b | task_step | step:probe.step1 | 0 | 2026-11-30T20:25:24.567Z | HASH_OK |
| UAP-EV-20261130202530-780f360f | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:25:30.856Z | HASH_OK |
| UAP-EV-20261130202545-5ce3e267 | task_step | step:probe.step1 | 0 | 2026-11-30T20:25:45.364Z | HASH_OK |
| UAP-EV-20261130202546-df480818 | task_step | step:probe.step1 | 0 | 2026-11-30T20:25:46.996Z | HASH_OK |
| UAP-EV-20261130202554-f83f3c43 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:25:54.389Z | HASH_OK |
| UAP-EV-20261130202607-14ed4407 | task_step | step:probe.step1 | 0 | 2026-11-30T20:26:07.152Z | HASH_OK |
| UAP-EV-20261130202608-9a11ebb5 | task_step | step:probe.step1 | 0 | 2026-11-30T20:26:08.957Z | HASH_OK |
| UAP-EV-20261130202615-3e5d0409 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:26:15.928Z | HASH_OK |
| UAP-EV-20261130202625-c5eb722a | task_step | step:probe.step1 | 0 | 2026-11-30T20:26:25.993Z | HASH_OK |
| UAP-EV-20261130202627-cfb20af9 | task_step | step:probe.step1 | 0 | 2026-11-30T20:26:27.259Z | HASH_OK |
| UAP-EV-20261130202633-b1431100 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:26:33.321Z | HASH_OK |
| UAP-EV-20261130202636-55dc18a1 | task_step | step:__health_step__ | 0 | 2026-11-30T20:26:36.110Z | HASH_OK |
| UAP-EV-20261130202637-0690029f | task_result | uap task run UAP-TASK-HEALTH-20261130202635-89fd64ed | 0 | 2026-11-30T20:26:37.126Z | HASH_OK |
| UAP-EV-20261130202639-4916accc | task_step | step:probe.step1 | 0 | 2026-11-30T20:26:39.515Z | HASH_OK |
| UAP-EV-20261130202640-0d5c0d3f | task_step | step:probe.step2 | 0 | 2026-11-30T20:26:40.755Z | HASH_OK |
| UAP-EV-20261130202640-be7f19e0 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130202638-bc2f67f3 | 0 | 2026-11-30T20:26:40.196Z | HASH_OK |
| UAP-EV-20261130202641-2aeec2ab | task_result | uap task run UAP-TASK-INTERRUPT-20261130202638-bc2f67f3 | 0 | 2026-11-30T20:26:41.860Z | HASH_OK |
| UAP-EV-20261130202641-c56640cf | task_step | step:probe.step3 | 0 | 2026-11-30T20:26:41.028Z | HASH_OK |
| UAP-EV-20261130202642-a238790c | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130202638-bc2f67f3 | 0 | 2026-11-30T20:26:42.594Z | HASH_OK |
| UAP-EV-20261130202642-b1559bc9 | health_probe | evidence-engine.health() | 0 | 2026-11-30T20:26:42.619Z | HASH_OK |
| UAP-EV-20261130202644-e25f18a9 | task_step | step:probe.step1 | 0 | 2026-11-30T20:26:44.303Z | HASH_OK |
| UAP-EV-20261130202645-2b99d65b | task_step | step:probe.step2 | 0 | 2026-11-30T20:26:45.615Z | HASH_OK |
| UAP-EV-20261130202645-a52ef830 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130202643-888404c6 | 0 | 2026-11-30T20:26:45.006Z | HASH_OK |
| UAP-EV-20261130202645-dd7a4df2 | task_step | step:probe.step3 | 0 | 2026-11-30T20:26:45.906Z | HASH_OK |
| UAP-EV-20261130202646-970c0520 | task_result | uap task run UAP-TASK-INTERRUPT-20261130202643-888404c6 | 0 | 2026-11-30T20:26:46.716Z | HASH_OK |
| UAP-EV-20261130202647-48bc602c | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130202643-888404c6 | 0 | 2026-11-30T20:26:47.373Z | HASH_OK |
| UAP-EV-20261130202648-665da362 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T20:26:48.110Z | HASH_OK |
| UAP-EV-20261130202649-57392c5e | task_result | uap task run UAP-TASK-TEST-20261130202647-f8de2d23 | 0 | 2026-11-30T20:26:49.033Z | HASH_OK |
| UAP-EV-20261130202650-00e3f841 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T20:26:50.285Z | HASH_OK |
| UAP-EV-20261130202651-cd344577 | task_result | uap task run UAP-TASK-TEST-20261130202649-9039c8db | 1 | 2026-11-30T20:26:51.525Z | HASH_OK |
| UAP-EV-20261130202652-0b675006 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T20:26:52.243Z | HASH_OK |
| UAP-EV-20261130202653-3e48360a | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T20:26:53.956Z | HASH_OK |
| UAP-EV-20261130202653-6251871f | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T20:26:53.935Z | HASH_OK |
| UAP-EV-20261130202653-7437f251 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T20:26:53.268Z | HASH_OK |
| UAP-EV-20261130202653-8980b92c | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T20:26:53.616Z | HASH_OK |
| UAP-EV-20261130202653-df91b056 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T20:26:53.631Z | HASH_OK |
| UAP-EV-20261130202653-f5da2c3f | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T20:26:53.284Z | HASH_OK |
| UAP-EV-20261130202654-169c07d0 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T20:26:54.595Z | HASH_OK |
| UAP-EV-20261130202654-2487a567 | task_step | step:test_concurrency | 0 | 2026-11-30T20:26:54.611Z | HASH_OK |
| UAP-EV-20261130202654-870350ca | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T20:26:54.931Z | HASH_OK |
| UAP-EV-20261130202654-9f781460 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T20:26:54.951Z | HASH_OK |
| UAP-EV-20261130202654-bcfb6bf9 | task_step | step:test_idempotency | 0 | 2026-11-30T20:26:54.281Z | HASH_OK |
| UAP-EV-20261130202654-dc7c3050 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T20:26:54.264Z | HASH_OK |
| UAP-EV-20261130202655-3e0dfe56 | task_step | step:verify_reconciliation | 0 | 2026-11-30T20:26:55.614Z | HASH_OK |
| UAP-EV-20261130202655-4242ae81 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T20:26:55.277Z | HASH_OK |
| UAP-EV-20261130202655-c81321e8 | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T20:26:55.599Z | HASH_OK |
| UAP-EV-20261130202655-ca1d83e3 | task_step | step:test_failure_recovery | 0 | 2026-11-30T20:26:55.298Z | HASH_OK |
| UAP-EV-20261130202656-928f70e0 | task_result | uap task run UAP-TASK-20261130202652-b0d8c7d8 | 0 | 2026-11-30T20:26:56.481Z | HASH_OK |
| UAP-EV-20261130202714-024e75da | cli_command | uap test --all | 1 | 2026-11-30T20:27:14.621Z | HASH_OK |
| UAP-EV-20261130202714-7a99e84e | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-11-30T20:27:14.454Z | HASH_OK |
| UAP-EV-20261130203009-6d884da8 | cli_command | uap build | 0 | 2026-11-30T20:30:09.426Z | HASH_OK |
| UAP-EV-20261130203021-21754e0e | real_code_repair_result | — | 0 | 2026-11-30T20:30:21.301Z | HASH_OK |
| UAP-EV-20261130203021-4fe9ee9c | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T20:30:21.183Z | HASH_OK |
| UAP-EV-20261130203021-6c47de9e | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T20:30:21.258Z | HASH_OK |
| UAP-EV-20261130203021-76df6a3c | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T20:30:21.278Z | HASH_OK |
| UAP-EV-20261130203021-978f8c76 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T20:30:21.232Z | HASH_OK |
| UAP-EV-20261130203021-de061d8d | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T20:30:21.211Z | HASH_OK |
| UAP-EV-20261130203021-eb661b15 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-11-30T20:30:21.035Z | HASH_OK |
| UAP-EV-20261130203152-1a9152a0 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T20:31:52.883Z | HASH_OK |
| UAP-EV-20261130203152-6f525d7c | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T20:31:52.743Z | HASH_OK |
| UAP-EV-20261130203152-decc239f | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T20:31:52.397Z | HASH_OK |
| UAP-EV-20261130203154-13c47376 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T20:31:54.924Z | HASH_OK |
| UAP-EV-20261130203154-2309be4c | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T20:31:54.660Z | HASH_OK |
| UAP-EV-20261130203154-c44a0a7a | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T20:31:54.886Z | HASH_OK |
| UAP-EV-20261130203154-c8c5435c | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T20:31:54.532Z | HASH_OK |
| UAP-EV-20261130203154-cfc620c0 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T20:31:54.597Z | HASH_OK |
| UAP-EV-20261130203154-fc98069e | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T20:31:54.822Z | HASH_OK |
| UAP-EV-20261130203155-28ba0ff9 | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T20:31:55.366Z | HASH_OK |
| UAP-EV-20261130203155-2cc7923d | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T20:31:55.149Z | HASH_OK |
| UAP-EV-20261130203155-3bc89587 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T20:31:55.516Z | HASH_OK |
| UAP-EV-20261130203155-9a690584 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T20:31:55.398Z | HASH_OK |
| UAP-EV-20261130203155-bb7d0c36 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T20:31:55.107Z | HASH_OK |
| UAP-EV-20261130203156-2b20c940 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T20:31:56.632Z | HASH_OK |
| UAP-EV-20261130203156-c9f31a6c | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T20:31:56.504Z | HASH_OK |
| UAP-EV-20261130203202-25434979 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T20:32:02.909Z | HASH_OK |
| UAP-EV-20261130203202-2a3cfcdd | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T20:32:02.778Z | HASH_OK |
| UAP-EV-20261130203202-2d0b96e6 | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T20:32:02.633Z | HASH_OK |
| UAP-EV-20261130203202-2f8fa1da | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T20:32:02.454Z | HASH_OK |
| UAP-EV-20261130203202-7353cae5 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T20:32:02.593Z | HASH_OK |
| UAP-EV-20261130203203-4c3b16fc | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T20:32:03.196Z | HASH_OK |
| UAP-EV-20261130203203-6bd72c16 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T20:32:03.166Z | HASH_OK |
| UAP-EV-20261130203203-b327f2cd | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T20:32:03.983Z | HASH_OK |
| UAP-EV-20261130203204-621ca63f | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T20:32:04.175Z | HASH_OK |
| UAP-EV-20261130203325-022ea51c | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T20:33:25.590Z | HASH_OK |
| UAP-EV-20261130203325-25ae9ebe | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T20:33:25.716Z | HASH_OK |
| UAP-EV-20261130203325-f80790df | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T20:33:25.754Z | HASH_OK |
| UAP-EV-20261130203336-1729cbd7 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T20:33:36.113Z | HASH_OK |
| UAP-EV-20261130203337-24f676d0 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:33:37.267Z | HASH_OK |
| UAP-EV-20261130203337-334d7da1 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T20:33:37.439Z | HASH_OK |
| UAP-EV-20261130203337-8afc7d3e | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T20:33:37.471Z | HASH_OK |
| UAP-EV-20261130203337-b38a640c | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T20:33:37.545Z | HASH_OK |
| UAP-EV-20261130203337-d07e65e3 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:33:37.163Z | HASH_OK |
| UAP-EV-20261130203337-fe00815f | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T20:33:37.103Z | HASH_OK |
| UAP-EV-20261130203344-6d700407 | task_step | step:probe.step1 | 0 | 2026-11-30T20:33:44.222Z | HASH_OK |
| UAP-EV-20261130203345-4ac76b86 | task_step | step:probe.step1 | 0 | 2026-11-30T20:33:45.498Z | HASH_OK |
| UAP-EV-20261130203350-fb9e2c18 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:33:50.452Z | HASH_OK |
| UAP-EV-20261130203357-68dcee43 | task_step | step:probe.step1 | 0 | 2026-11-30T20:33:57.559Z | HASH_OK |
| UAP-EV-20261130203358-cc975988 | task_step | step:probe.step1 | 0 | 2026-11-30T20:33:58.649Z | HASH_OK |
| UAP-EV-20261130203403-6927077d | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:34:03.702Z | HASH_OK |
| UAP-EV-20261130203411-4ee244c2 | task_step | step:probe.step1 | 0 | 2026-11-30T20:34:11.190Z | HASH_OK |
| UAP-EV-20261130203412-93798177 | task_step | step:probe.step1 | 0 | 2026-11-30T20:34:12.609Z | HASH_OK |
| UAP-EV-20261130203418-88d8bf5e | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:34:18.228Z | HASH_OK |
| UAP-EV-20261130203425-bebf2be4 | task_step | step:probe.step1 | 0 | 2026-11-30T20:34:25.530Z | HASH_OK |
| UAP-EV-20261130203426-c0bdd98c | task_step | step:probe.step1 | 0 | 2026-11-30T20:34:26.560Z | HASH_OK |
| UAP-EV-20261130203431-7928db4e | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:34:31.549Z | HASH_OK |
| UAP-EV-20261130203439-33e1752d | task_step | step:probe.step1 | 0 | 2026-11-30T20:34:39.119Z | HASH_OK |
| UAP-EV-20261130203440-5aedcd7a | task_step | step:probe.step1 | 0 | 2026-11-30T20:34:40.278Z | HASH_OK |
| UAP-EV-20261130203445-f32796b9 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:34:45.359Z | HASH_OK |
| UAP-EV-20261130203449-d8fac571 | task_step | step:__health_step__ | 0 | 2026-11-30T20:34:49.179Z | HASH_OK |
| UAP-EV-20261130203450-65721f13 | task_result | uap task run UAP-TASK-HEALTH-20261130203447-2566bdbb | 0 | 2026-11-30T20:34:50.606Z | HASH_OK |
| UAP-EV-20261130203454-7a76c089 | task_step | step:probe.step1 | 0 | 2026-11-30T20:34:54.144Z | HASH_OK |
| UAP-EV-20261130203455-17c3fa75 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130203452-747d899e | 0 | 2026-11-30T20:34:55.599Z | HASH_OK |
| UAP-EV-20261130203456-985a44aa | task_step | step:probe.step2 | 0 | 2026-11-30T20:34:56.516Z | HASH_OK |
| UAP-EV-20261130203457-affaa4f1 | task_step | step:probe.step3 | 0 | 2026-11-30T20:34:57.012Z | HASH_OK |
| UAP-EV-20261130203458-59035b38 | task_result | uap task run UAP-TASK-INTERRUPT-20261130203452-747d899e | 0 | 2026-11-30T20:34:58.287Z | HASH_OK |
| UAP-EV-20261130203459-66399f28 | health_probe | evidence-engine.health() | 0 | 2026-11-30T20:34:59.291Z | HASH_OK |
| UAP-EV-20261130203459-dc327ad9 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130203452-747d899e | 0 | 2026-11-30T20:34:59.222Z | HASH_OK |
| UAP-EV-20261130203501-dfd23a96 | task_step | step:probe.step1 | 0 | 2026-11-30T20:35:01.478Z | HASH_OK |
| UAP-EV-20261130203502-7af3bf1f | task_step | step:probe.step2 | 0 | 2026-11-30T20:35:02.909Z | HASH_OK |
| UAP-EV-20261130203502-c917ada0 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130203500-471ffd15 | 0 | 2026-11-30T20:35:02.412Z | HASH_OK |
| UAP-EV-20261130203503-248d4dd3 | task_step | step:probe.step3 | 0 | 2026-11-30T20:35:03.204Z | HASH_OK |
| UAP-EV-20261130203504-35e69c0b | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130203500-471ffd15 | 0 | 2026-11-30T20:35:04.574Z | HASH_OK |
| UAP-EV-20261130203504-3891d5bb | task_result | uap task run UAP-TASK-INTERRUPT-20261130203500-471ffd15 | 0 | 2026-11-30T20:35:04.014Z | HASH_OK |
| UAP-EV-20261130203505-dfdf7d73 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T20:35:05.430Z | HASH_OK |
| UAP-EV-20261130203506-50bca0f6 | task_result | uap task run UAP-TASK-TEST-20261130203504-2be42aa5 | 0 | 2026-11-30T20:35:06.306Z | HASH_OK |
| UAP-EV-20261130203507-480a2330 | task_step | step:__uap_test_always_fail__ | 1 | 2026-11-30T20:35:07.382Z | HASH_OK |
| UAP-EV-20261130203508-29e811a5 | workflow_step | workflow:validate_environment | 0 | 2026-11-30T20:35:08.751Z | HASH_OK |
| UAP-EV-20261130203508-3af6b9f0 | task_result | uap task run UAP-TASK-TEST-20261130203506-c960f934 | 1 | 2026-11-30T20:35:08.211Z | HASH_OK |
| UAP-EV-20261130203509-2e4a5bee | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-11-30T20:35:09.993Z | HASH_OK |
| UAP-EV-20261130203509-41afbe25 | task_step | step:inspect_refund_state_machine | 0 | 2026-11-30T20:35:09.723Z | HASH_OK |
| UAP-EV-20261130203509-48064b79 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-11-30T20:35:09.709Z | HASH_OK |
| UAP-EV-20261130203509-8e63fee8 | task_step | step:inspect_payment_state_machine | 0 | 2026-11-30T20:35:09.417Z | HASH_OK |
| UAP-EV-20261130203509-e4bd9904 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-11-30T20:35:09.402Z | HASH_OK |
| UAP-EV-20261130203510-02ad9cd1 | workflow_step | workflow:test_concurrency | 0 | 2026-11-30T20:35:10.549Z | HASH_OK |
| UAP-EV-20261130203510-09afce73 | task_step | step:test_duplicate_notifications | 0 | 2026-11-30T20:35:10.851Z | HASH_OK |
| UAP-EV-20261130203510-3f1e66c0 | workflow_step | workflow:test_idempotency | 0 | 2026-11-30T20:35:10.280Z | HASH_OK |
| UAP-EV-20261130203510-54f696bf | task_step | step:inspect_balance_ledger | 0 | 2026-11-30T20:35:10.008Z | HASH_OK |
| UAP-EV-20261130203510-6cc9920c | task_step | step:test_concurrency | 0 | 2026-11-30T20:35:10.565Z | HASH_OK |
| UAP-EV-20261130203510-d2c190ea | task_step | step:test_idempotency | 0 | 2026-11-30T20:35:10.295Z | HASH_OK |
| UAP-EV-20261130203510-ec2288b3 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-11-30T20:35:10.837Z | HASH_OK |
| UAP-EV-20261130203511-228f567a | workflow_step | workflow:verify_reconciliation | 0 | 2026-11-30T20:35:11.405Z | HASH_OK |
| UAP-EV-20261130203511-c7b8c788 | workflow_step | workflow:test_failure_recovery | 0 | 2026-11-30T20:35:11.127Z | HASH_OK |
| UAP-EV-20261130203511-d11b5d88 | task_step | step:test_failure_recovery | 0 | 2026-11-30T20:35:11.141Z | HASH_OK |
| UAP-EV-20261130203511-e37a73bf | task_step | step:verify_reconciliation | 0 | 2026-11-30T20:35:11.420Z | HASH_OK |
| UAP-EV-20261130203512-2bf49217 | task_result | uap task run UAP-TASK-20261130203508-62ae05bd | 0 | 2026-11-30T20:35:12.227Z | HASH_OK |
| UAP-EV-20261130203522-020198b0 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-11-30T20:35:22.081Z | HASH_OK |
| UAP-EV-20261130203522-b5efd1bc | cli_command | uap test --all | 1 | 2026-11-30T20:35:22.172Z | HASH_OK |
| UAP-EV-20261130203606-5d375e30 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T20:36:06.637Z | HASH_OK |
| UAP-EV-20261130203607-8d49817a | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T20:36:07.463Z | HASH_OK |
| UAP-EV-20261130203607-eca69997 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T20:36:07.274Z | HASH_OK |
| UAP-EV-20261130203609-0e93d251 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T20:36:09.341Z | HASH_OK |
| UAP-EV-20261130203609-1279fbf0 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T20:36:09.158Z | HASH_OK |
| UAP-EV-20261130203609-3109d20d | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T20:36:09.902Z | HASH_OK |
| UAP-EV-20261130203609-4b8b73a2 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T20:36:09.468Z | HASH_OK |
| UAP-EV-20261130203609-5b512570 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T20:36:09.285Z | HASH_OK |
| UAP-EV-20261130203609-77506b64 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T20:36:09.751Z | HASH_OK |
| UAP-EV-20261130203609-bf964ec4 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T20:36:09.222Z | HASH_OK |
| UAP-EV-20261130203609-db940dc9 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T20:36:09.094Z | HASH_OK |
| UAP-EV-20261130203609-dde9b156 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T20:36:09.381Z | HASH_OK |
| UAP-EV-20261130203609-dff6870b | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T20:36:09.716Z | HASH_OK |
| UAP-EV-20261130203609-e6525bba | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T20:36:09.427Z | HASH_OK |
| UAP-EV-20261130203611-937b02c6 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T20:36:11.592Z | HASH_OK |
| UAP-EV-20261130203611-e53694f2 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T20:36:11.246Z | HASH_OK |
| UAP-EV-20261130203620-0dce4db0 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T20:36:20.904Z | HASH_OK |
| UAP-EV-20261130203620-17a59f7a | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T20:36:20.394Z | HASH_OK |
| UAP-EV-20261130203620-7bb5378b | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T20:36:20.534Z | HASH_OK |
| UAP-EV-20261130203620-87ce4119 | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T20:36:20.198Z | HASH_OK |
| UAP-EV-20261130203620-ab88b9a5 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T20:36:20.359Z | HASH_OK |
| UAP-EV-20261130203620-ab91fbe2 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T20:36:20.941Z | HASH_OK |
| UAP-EV-20261130203620-b0a0aaf1 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T20:36:20.698Z | HASH_OK |
| UAP-EV-20261130203621-61e173fb | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T20:36:21.341Z | HASH_OK |
| UAP-EV-20261130203621-85206152 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T20:36:21.031Z | HASH_OK |
| UAP-EV-20261130203621-e81b52c8 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T20:36:21.377Z | HASH_OK |
| UAP-EV-20261130203622-7b859d84 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T20:36:22.592Z | HASH_OK |
| UAP-EV-20261130203622-d3168510 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T20:36:22.393Z | HASH_OK |
| UAP-EV-20261130203743-2afd8696 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T20:37:43.660Z | HASH_OK |
| UAP-EV-20261130203743-a1fdf8ac | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T20:37:43.624Z | HASH_OK |
| UAP-EV-20261130203743-f7c85e69 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T20:37:43.477Z | HASH_OK |
| UAP-EV-20261130203751-4c935e01 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T20:37:51.605Z | HASH_OK |
| UAP-EV-20261130203752-159f9600 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:37:52.535Z | HASH_OK |
| UAP-EV-20261130203752-4446ef6f | cli_command | uap validate --all | 1 | 2026-11-30T20:37:52.706Z | HASH_OK |
| UAP-EV-20261130203752-82ce46e2 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T20:37:52.489Z | HASH_OK |
| UAP-EV-20261130203752-cb133a93 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:37:52.648Z | HASH_OK |
| UAP-EV-20261130203753-1c34714f | cli_command | uap verify-visual | 1 | 2026-11-30T20:37:53.499Z | HASH_OK |
| UAP-EV-20261130203754-18a2357f | cli_command | uap verify-e2e | 1 | 2026-11-30T20:37:54.250Z | HASH_OK |
| UAP-EV-20261130203809-548b7986 | capability_card | uap verify-database (go test ./model/ -run TestPhase2DB\|TestIsolatedDB\|TestPhase2FK\|TestSchemaMigration\|TestEnsureSQLite\|TestPhase2EvidenceMarkers\|TestPhase2BusinessFunctions -count=1 -json) | 0 | 2026-11-30T20:38:09.022Z | HASH_OK |
| UAP-EV-20261130203809-7685888c | cli_command | uap verify-database | 0 | 2026-11-30T20:38:09.035Z | HASH_OK |
| UAP-EV-20261130203814-03e2c68a | capability_card | uap verify-payment (go test ./service/paymentsandbox/ -run Test -count=1 -json) | 0 | 2026-11-30T20:38:14.435Z | HASH_OK |
| UAP-EV-20261130203814-34f65c8c | cli_command | uap verify-payment | 0 | 2026-11-30T20:38:14.448Z | HASH_OK |
| UAP-EV-20261130203853-35c098a7 | capability_card | uap verify-security (business negative tests + gitleaks) | 1 | 2026-11-30T20:38:53.920Z | HASH_OK |
| UAP-EV-20261130203853-e57d5d8d | cli_command | uap verify-security | 1 | 2026-11-30T20:38:53.932Z | HASH_OK |
| UAP-EV-20261130203915-f102f148 | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T20:39:15.730Z | HASH_OK |
| UAP-EV-20261130203916-44841dad | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T20:39:16.059Z | HASH_OK |
| UAP-EV-20261130203916-cfa3768c | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T20:39:16.217Z | HASH_OK |
| UAP-EV-20261130203917-0a25a07d | validator_result | uap validate agents.execution_integrity | 0 | 2026-11-30T20:39:17.962Z | HASH_OK |
| UAP-EV-20261130203917-1676a155 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T20:39:17.764Z | HASH_OK |
| UAP-EV-20261130203917-28c1c891 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T20:39:17.468Z | HASH_OK |
| UAP-EV-20261130203917-484fc6dc | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T20:39:17.520Z | HASH_OK |
| UAP-EV-20261130203917-6912872e | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T20:39:17.661Z | HASH_OK |
| UAP-EV-20261130203917-94fa3729 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T20:39:17.693Z | HASH_OK |
| UAP-EV-20261130203917-9f13df6c | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T20:39:17.568Z | HASH_OK |
| UAP-EV-20261130203917-a02aa443 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T20:39:17.616Z | HASH_OK |
| UAP-EV-20261130203917-e578ac21 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T20:39:17.995Z | HASH_OK |
| UAP-EV-20261130203917-e6ab201d | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T20:39:17.733Z | HASH_OK |
| UAP-EV-20261130203918-5b9d0f6e | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T20:39:18.134Z | HASH_OK |
| UAP-EV-20261130203919-82e60531 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T20:39:19.134Z | HASH_OK |
| UAP-EV-20261130203919-b5733720 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T20:39:19.253Z | HASH_OK |
| UAP-EV-20261130203925-21d098fb | validator_result | uap validate quality.test_integrity | 0 | 2026-11-30T20:39:25.595Z | HASH_OK |
| UAP-EV-20261130203925-4afd381f | validator_result | uap validate development.dependency_integrity | 0 | 2026-11-30T20:39:25.360Z | HASH_OK |
| UAP-EV-20261130203925-76b67800 | validator_result | uap validate quality.gate_integrity | 0 | 2026-11-30T20:39:25.895Z | HASH_OK |
| UAP-EV-20261130203925-8bcb298a | validator_result | uap validate quality.repair_integrity | 0 | 2026-11-30T20:39:25.761Z | HASH_OK |
| UAP-EV-20261130203925-dce6afd2 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-11-30T20:39:25.551Z | HASH_OK |
| UAP-EV-20261130203926-63d32568 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T20:39:26.178Z | HASH_OK |
| UAP-EV-20261130203926-cfc5650f | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T20:39:26.211Z | HASH_OK |
| UAP-EV-20261130203927-8302e2f1 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T20:39:27.202Z | HASH_OK |
| UAP-EV-20261130203927-f57ce697 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T20:39:27.025Z | HASH_OK |
| UAP-EV-20261130204047-b7f6c92b | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T20:40:47.954Z | HASH_OK |
| UAP-EV-20261130204047-b9a016b1 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T20:40:47.816Z | HASH_OK |
| UAP-EV-20261130204047-fd091fe2 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T20:40:48.000Z | HASH_OK |
| UAP-EV-20261130204056-022ab41d | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-11-30T20:40:56.928Z | HASH_OK |
| UAP-EV-20261130204058-57eefa69 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:40:58.401Z | HASH_OK |
| UAP-EV-20261130204058-64010745 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:40:58.507Z | HASH_OK |
| UAP-EV-20261130204058-8dae103e | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T20:40:58.681Z | HASH_OK |
| UAP-EV-20261130204058-94f232a4 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T20:40:58.789Z | HASH_OK |
| UAP-EV-20261130204058-a028bba7 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-11-30T20:40:58.347Z | HASH_OK |
| UAP-EV-20261130204058-b7f6928f | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T20:40:58.714Z | HASH_OK |
| UAP-EV-20261130204105-9457afc3 | task_step | step:probe.step1 | 0 | 2026-11-30T20:41:05.230Z | HASH_OK |
| UAP-EV-20261130204106-c7060f2a | task_step | step:probe.step1 | 0 | 2026-11-30T20:41:06.475Z | HASH_OK |
| UAP-EV-20261130204111-1242d318 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T20:41:11.442Z | HASH_OK |
| UAP-EV-20261130204112-6e8306a3 | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-11-30T20:41:12.461Z | HASH_OK |
| UAP-EV-20261130204112-7df58c34 | requirement_behavior_verification | go test ./service/paymentsandbox/ -count=1 -v -run TestDuplicateNotificationIsIdempotent\|TestSignatureVerificationRejectsTampered\|TestOrderQueryFourState\|TestRefundStatusIdempotent\|TestAmountSnapshotMismatchRejected | 0 | 2026-11-30T20:41:12.439Z | HASH_OK |
| UAP-EV-20261130204112-c26edcf3 | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-11-30T20:41:12.476Z | HASH_OK |
| UAP-EV-20261130204114-104e64e2 | cli_command | uap verify-requirements | 0 | 2026-11-30T20:41:14.842Z | HASH_OK |
| UAP-EV-20261130204116-d6567640 | uap_real_code_repair_e2e | node .uap/tools/real-repair-e2e.mjs && node .uap/tools/independent-regression-e2e.mjs /var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uap-rrepair-YiFGhF 60000 | 0 | 2026-11-30T20:41:16.719Z | HASH_OK |
| UAP-EV-TEST-20261112110157-67704179 | uap_tester_probe | uap test | 0 | 2026-11-12T11:01:57.069Z | HASH_OK |
| UAP-EV-TEST-20261112110221-fc0cdd84 | uap_tester_probe | uap test | 0 | 2026-11-12T11:02:21.760Z | HASH_OK |
| UAP-EV-TEST-20261112110235-cd846fe0 | uap_tester_probe | uap test | 0 | 2026-11-12T11:02:35.979Z | HASH_OK |
| UAP-EV-TEST-20261112121710-dddf1c9e | uap_tester_probe | uap test | 0 | 2026-11-12T12:17:10.320Z | HASH_OK |
| UAP-EV-TEST-20261112142321-e916bfe1 | uap_tester_probe | uap test | 0 | 2026-11-12T14:23:21.737Z | HASH_OK |
| UAP-EV-TEST-20261112143634-3f6b7760 | uap_tester_probe | uap test | 0 | 2026-11-12T14:36:34.183Z | HASH_OK |
| UAP-EV-TEST-20261112150836-b57ded96 | uap_tester_probe | uap test | 0 | 2026-11-12T15:08:36.999Z | HASH_OK |
| UAP-EV-TEST-20261112151503-eeda8f92 | uap_tester_probe | uap test | 0 | 2026-11-12T15:15:03.966Z | HASH_OK |
| UAP-EV-TEST-20261112151831-c250d178 | uap_tester_probe | uap test | 0 | 2026-11-12T15:18:31.666Z | HASH_OK |
| UAP-EV-TEST-20261112152055-d6c1fe0b | uap_tester_probe | uap test | 0 | 2026-11-12T15:20:55.308Z | HASH_OK |
| UAP-EV-TEST-20261112152110-30ad288a | uap_tester_probe | uap test | 0 | 2026-11-12T15:21:10.370Z | HASH_OK |
| UAP-EV-TEST-20261112152416-d9b3adb4 | uap_tester_probe | uap test | 0 | 2026-11-12T15:24:16.783Z | HASH_OK |
| UAP-EV-TEST-20261112152432-0456a7c7 | uap_tester_probe | uap test | 0 | 2026-11-12T15:24:32.386Z | HASH_OK |
| UAP-EV-TEST-20261112163954-3c4f841b | uap_tester_probe | uap test | 0 | 2026-11-12T16:39:54.562Z | HASH_OK |
| UAP-EV-TEST-20261112164004-302681bc | uap_tester_probe | uap test | 0 | 2026-11-12T16:40:04.867Z | HASH_OK |
| UAP-EV-TEST-20261113005633-3f27e156 | uap_tester_probe | uap test | 0 | 2026-11-13T00:56:33.839Z | HASH_OK |
| UAP-EV-TEST-20261113012436-f61fa855 | uap_tester_probe | uap test | 0 | 2026-11-13T01:24:36.261Z | HASH_OK |
| UAP-EV-TEST-20261113013021-63c5b5ee | uap_tester_probe | uap test | 0 | 2026-11-13T01:30:21.418Z | HASH_OK |
| UAP-EV-TEST-20261113013117-5335b75d | uap_tester_probe | uap test | 0 | 2026-11-13T01:31:17.483Z | HASH_OK |
| UAP-EV-TEST-20261113013533-66129739 | uap_tester_probe | uap test | 0 | 2026-11-13T01:35:33.733Z | HASH_OK |
| UAP-EV-TEST-20261113014645-dca8af75 | uap_tester_probe | uap test | 0 | 2026-11-13T01:46:45.156Z | HASH_OK |
| UAP-EV-TEST-20261113014706-3cb45f09 | uap_tester_probe | uap test | 0 | 2026-11-13T01:47:06.172Z | HASH_OK |
| UAP-EV-TEST-20261113014722-8c612e75 | uap_tester_probe | uap test | 0 | 2026-11-13T01:47:22.525Z | HASH_OK |
| UAP-EV-TEST-20261113022849-1b4041dd | uap_tester_probe | uap test | 0 | 2026-11-13T02:28:49.466Z | HASH_OK |
| UAP-EV-TEST-20261113024145-136ea865 | uap_tester_probe | uap test | 0 | 2026-11-13T02:41:45.569Z | HASH_OK |
| UAP-EV-TEST-20261113030455-42509378 | uap_tester_probe | uap test | 0 | 2026-11-13T03:04:55.511Z | HASH_OK |
| UAP-EV-TEST-20261113030916-3d2dc328 | uap_tester_probe | uap test | 0 | 2026-11-13T03:09:16.986Z | HASH_OK |
| UAP-EV-TEST-20261113032748-e41ee4ed | uap_tester_probe | uap test | 0 | 2026-11-13T03:27:48.519Z | HASH_OK |
| UAP-EV-TEST-20261113062927-8b84fa85 | uap_tester_probe | uap test | 0 | 2026-11-13T06:29:27.790Z | HASH_OK |
| UAP-EV-TEST-20261113071025-ab3f2be7 | uap_tester_probe | uap test | 0 | 2026-11-13T07:10:25.578Z | HASH_OK |
| UAP-EV-TEST-20261113071558-521f337c | uap_tester_probe | uap test | 0 | 2026-11-13T07:15:58.848Z | HASH_OK |
| UAP-EV-TEST-20261113071833-1c3d4631 | uap_tester_probe | uap test | 0 | 2026-11-13T07:18:33.330Z | HASH_OK |
| UAP-EV-TEST-20261113091712-494bf57e | uap_tester_probe | uap test | 0 | 2026-11-13T09:17:12.073Z | HASH_OK |
| UAP-EV-TEST-20261113091806-5b7115ab | uap_tester_probe | uap test | 0 | 2026-11-13T09:18:06.946Z | HASH_OK |
| UAP-EV-TEST-20261113103148-edcb2860 | uap_tester_probe | uap test | 0 | 2026-11-13T10:31:48.357Z | HASH_OK |
| UAP-EV-TEST-20261113103250-89dfea6a | uap_tester_probe | uap test | 0 | 2026-11-13T10:32:50.907Z | HASH_OK |
| UAP-EV-TEST-20261113104104-2604ad4d | uap_tester_probe | uap test | 0 | 2026-11-13T10:41:04.119Z | HASH_OK |
| UAP-EV-TEST-20261113104156-4f3d8a1f | uap_tester_probe | uap test | 0 | 2026-11-13T10:41:56.325Z | HASH_OK |
| UAP-EV-TEST-20261113104417-2a899cff | uap_tester_probe | uap test | 0 | 2026-11-13T10:44:17.595Z | HASH_OK |
| UAP-EV-TEST-20261113104434-e1601c14 | uap_tester_probe | uap test | 0 | 2026-11-13T10:44:34.250Z | HASH_OK |
| UAP-EV-TEST-20261113104508-67b77cb6 | uap_tester_probe | uap test | 0 | 2026-11-13T10:45:08.601Z | HASH_OK |
| UAP-EV-TEST-20261113104953-2a1faac3 | uap_tester_probe | uap test | 0 | 2026-11-13T10:49:53.093Z | HASH_OK |
| UAP-EV-TEST-20261113105011-b7bd79c1 | uap_tester_probe | uap test | 0 | 2026-11-13T10:50:11.755Z | HASH_OK |
| UAP-EV-TEST-20261113105031-ea99f36d | uap_tester_probe | uap test | 0 | 2026-11-13T10:50:31.560Z | HASH_OK |
| UAP-EV-TEST-20261113105040-c31fb49d | uap_tester_probe | uap test | 0 | 2026-11-13T10:50:40.398Z | HASH_OK |
| UAP-EV-TEST-20261113105054-fba5164a | uap_tester_probe | uap test | 0 | 2026-11-13T10:50:54.286Z | HASH_OK |
| UAP-EV-TEST-20261113105240-43d32b26 | uap_tester_probe | uap test | 0 | 2026-11-13T10:52:40.763Z | HASH_OK |
| UAP-EV-TEST-20261113105305-9fa45d2c | uap_tester_probe | uap test | 0 | 2026-11-13T10:53:05.008Z | HASH_OK |
| UAP-EV-TEST-20261113105329-0549ff82 | uap_tester_probe | uap test | 0 | 2026-11-13T10:53:29.068Z | HASH_OK |
| UAP-EV-TEST-20261113105336-7b4bd0f2 | uap_tester_probe | uap test | 0 | 2026-11-13T10:53:36.863Z | HASH_OK |
| UAP-EV-TEST-20261113105350-e26cfd35 | uap_tester_probe | uap test | 0 | 2026-11-13T10:53:50.722Z | HASH_OK |
| UAP-EV-TEST-20261113105648-dd3ceb3c | uap_tester_probe | uap test | 0 | 2026-11-13T10:56:48.885Z | HASH_OK |
| UAP-EV-TEST-20261113105703-3892cce2 | uap_tester_probe | uap test | 0 | 2026-11-13T10:57:03.486Z | HASH_OK |
| UAP-EV-TEST-20261113105717-74b8ede7 | uap_tester_probe | uap test | 0 | 2026-11-13T10:57:17.918Z | HASH_OK |
| UAP-EV-TEST-20261113105731-07dca027 | uap_tester_probe | uap test | 0 | 2026-11-13T10:57:31.720Z | HASH_OK |
| UAP-EV-TEST-20261113105802-b1d2f014 | uap_tester_probe | uap test | 0 | 2026-11-13T10:58:02.700Z | HASH_OK |
| UAP-EV-TEST-20261113110410-2c5737c6 | uap_tester_probe | uap test | 0 | 2026-11-13T11:04:10.354Z | HASH_OK |
| UAP-EV-TEST-20261113110854-59f679b6 | uap_tester_probe | uap test | 0 | 2026-11-13T11:08:54.035Z | HASH_OK |
| UAP-EV-TEST-20261113111039-2fb393a4 | uap_tester_probe | uap test | 0 | 2026-11-13T11:10:39.622Z | HASH_OK |
| UAP-EV-TEST-20261113111455-74c703ae | uap_tester_probe | uap test | 0 | 2026-11-13T11:14:55.093Z | HASH_OK |
| UAP-EV-TEST-20261113151548-b186f702 | uap_tester_probe | uap test | 0 | 2026-11-13T15:15:48.984Z | HASH_OK |
| UAP-EV-TEST-20261113152337-a85ba3e5 | uap_tester_probe | uap test | 0 | 2026-11-13T15:23:37.369Z | HASH_OK |
| UAP-EV-TEST-20261113152530-859f3d4d | uap_tester_probe | uap test | 0 | 2026-11-13T15:25:30.579Z | HASH_OK |
| UAP-EV-TEST-20261113153638-23f226e7 | uap_tester_probe | uap test | 0 | 2026-11-13T15:36:38.340Z | HASH_OK |
| UAP-EV-TEST-20261113153818-7d869372 | uap_tester_probe | uap test | 0 | 2026-11-13T15:38:18.969Z | HASH_OK |
| UAP-EV-TEST-20261113153951-7a45cf1d | uap_tester_probe | uap test | 0 | 2026-11-13T15:39:51.794Z | HASH_OK |
| UAP-EV-TEST-20261113154142-674e6d4f | uap_tester_probe | uap test | 0 | 2026-11-13T15:41:42.516Z | HASH_OK |
| UAP-EV-TEST-20261113154315-5d0545d6 | uap_tester_probe | uap test | 0 | 2026-11-13T15:43:15.402Z | HASH_OK |
| UAP-EV-TEST-20261113160324-4120f342 | uap_tester_probe | uap test | 0 | 2026-11-13T16:03:24.803Z | HASH_OK |
| UAP-EV-TEST-20261113160502-7db1ccd6 | uap_tester_probe | uap test | 0 | 2026-11-13T16:05:02.089Z | HASH_OK |
| UAP-EV-TEST-20261113160931-c90b648b | uap_tester_probe | uap test | 0 | 2026-11-13T16:09:31.646Z | HASH_OK |
| UAP-EV-TEST-20261113170541-d91817f4 | uap_tester_probe | uap test | 0 | 2026-11-13T17:05:41.926Z | HASH_OK |
| UAP-EV-TEST-20261113171358-35537b4c | uap_tester_probe | uap test | 0 | 2026-11-13T17:13:58.826Z | HASH_OK |
| UAP-EV-TEST-20261113171754-6143ee47 | uap_tester_probe | uap test | 0 | 2026-11-13T17:17:54.441Z | HASH_OK |
| UAP-EV-TEST-20261114021843-edc3b21c | uap_tester_probe | uap test | 0 | 2026-11-14T02:18:43.027Z | HASH_OK |
| UAP-EV-TEST-20261114021936-fffe685c | uap_tester_probe | uap test | 0 | 2026-11-14T02:19:36.064Z | HASH_OK |
| UAP-EV-TEST-20261114022038-6b39716b | uap_tester_probe | uap test | 0 | 2026-11-14T02:20:38.094Z | HASH_OK |
| UAP-EV-TEST-20261114025011-7c761edf | uap_tester_probe | uap test | 0 | 2026-11-14T02:50:11.927Z | HASH_OK |
| UAP-EV-TEST-20261114025611-06186356 | uap_tester_probe | uap test | 0 | 2026-11-14T02:56:11.269Z | HASH_OK |
| UAP-EV-TEST-20261114030051-e481d2e6 | uap_tester_probe | uap test | 0 | 2026-11-14T03:00:51.629Z | HASH_OK |
| UAP-EV-TEST-20261114151818-b829e939 | uap_tester_probe | uap test | 0 | 2026-11-14T15:18:18.880Z | HASH_OK |
| UAP-EV-TEST-20261114154245-46d395f2 | uap_tester_probe | uap test | 0 | 2026-11-14T15:42:45.302Z | HASH_OK |
| UAP-EV-TEST-20261114161713-d06c7846 | uap_tester_probe | uap test | 0 | 2026-11-14T16:17:13.705Z | HASH_OK |
| UAP-EV-TEST-20261114170302-14bd7731 | uap_tester_probe | uap test | 0 | 2026-11-14T17:03:02.783Z | HASH_OK |
| UAP-EV-TEST-20261114170834-60035dde | uap_tester_probe | uap test | 0 | 2026-11-14T17:08:34.080Z | HASH_OK |
| UAP-EV-TEST-20261114180323-36246dad | uap_tester_probe | uap test | 0 | 2026-11-14T18:03:23.162Z | HASH_OK |
| UAP-EV-TEST-20261114182310-6d97d034 | uap_tester_probe | uap test | 0 | 2026-11-14T18:23:10.624Z | HASH_OK |
| UAP-EV-TEST-20261114184139-22786174 | uap_tester_probe | uap test | 0 | 2026-11-14T18:41:39.994Z | HASH_OK |
| UAP-EV-TEST-20261114190034-820e68a7 | uap_tester_probe | uap test | 0 | 2026-11-14T19:00:34.708Z | HASH_OK |
| UAP-EV-TEST-20261115012019-94c46be0 | uap_tester_probe | uap test | 0 | 2026-11-15T01:20:19.352Z | HASH_OK |
| UAP-EV-TEST-20261115014103-c55ddd9c | uap_tester_probe | uap test | 0 | 2026-11-15T01:41:03.800Z | HASH_OK |
| UAP-EV-TEST-20261115014323-36a3c430 | uap_tester_probe | uap test | 0 | 2026-11-15T01:43:23.889Z | HASH_OK |
| UAP-EV-TEST-20261115014818-6db6eccc | uap_tester_probe | uap test | 0 | 2026-11-15T01:48:18.175Z | HASH_OK |
| UAP-EV-TEST-20261115015129-f4117508 | uap_tester_probe | uap test | 0 | 2026-11-15T01:51:29.391Z | HASH_OK |
| UAP-EV-TEST-20261115022030-819e320e | uap_tester_probe | uap test | 0 | 2026-11-15T02:20:30.340Z | HASH_OK |
| UAP-EV-TEST-20261115023556-18094836 | uap_tester_probe | uap test | 0 | 2026-11-15T02:35:56.855Z | HASH_OK |
| UAP-EV-TEST-20261115023915-a256962b | uap_tester_probe | uap test | 0 | 2026-11-15T02:39:15.820Z | HASH_OK |
| UAP-EV-TEST-20261115025033-c4dd6233 | uap_tester_probe | uap test | 0 | 2026-11-15T02:50:33.849Z | HASH_OK |
| UAP-EV-TEST-20261115032120-65173903 | uap_tester_probe | uap test | 0 | 2026-11-15T03:21:20.841Z | HASH_OK |
| UAP-EV-TEST-20261115034205-1324d610 | uap_tester_probe | uap test | 0 | 2026-11-15T03:42:05.781Z | HASH_OK |
| UAP-EV-TEST-20261115034555-6a11885b | uap_tester_probe | uap test | 0 | 2026-11-15T03:45:55.662Z | HASH_OK |
| UAP-EV-TEST-20261115035431-eef2bda0 | uap_tester_probe | uap test | 0 | 2026-11-15T03:54:31.604Z | HASH_OK |
| UAP-EV-TEST-20261115041830-301897a6 | uap_tester_probe | uap test | 0 | 2026-11-15T04:18:30.954Z | HASH_OK |
| UAP-EV-TEST-20261115042316-5fbe6e3e | uap_tester_probe | uap test | 0 | 2026-11-15T04:23:16.955Z | HASH_OK |
| UAP-EV-TEST-20261115042815-f6fe886f | uap_tester_probe | uap test | 0 | 2026-11-15T04:28:15.382Z | HASH_OK |
| UAP-EV-TEST-20261115052532-93e08156 | uap_tester_probe | uap test | 0 | 2026-11-15T05:25:32.278Z | HASH_OK |
| UAP-EV-TEST-20261115061902-8ba396a6 | uap_tester_probe | uap test | 0 | 2026-11-15T06:19:02.739Z | HASH_OK |
| UAP-EV-TEST-20261115062925-00784111 | uap_tester_probe | uap test | 0 | 2026-11-15T06:29:25.357Z | HASH_OK |
| UAP-EV-TEST-20261115075104-3d80ac71 | uap_tester_probe | uap test | 0 | 2026-11-15T07:51:04.948Z | HASH_OK |
| UAP-EV-TEST-20261115075148-8548c415 | uap_tester_probe | uap test | 0 | 2026-11-15T07:51:48.005Z | HASH_OK |
| UAP-EV-TEST-20261115075221-6d4b824d | uap_tester_probe | uap test | 0 | 2026-11-15T07:52:21.995Z | HASH_OK |
| UAP-EV-TEST-20261115080134-84e0cd70 | uap_tester_probe | uap test | 0 | 2026-11-15T08:01:34.170Z | HASH_OK |
| UAP-EV-TEST-20261115080848-6883aedb | uap_tester_probe | uap test | 0 | 2026-11-15T08:08:48.956Z | HASH_OK |
| UAP-EV-TEST-20261115081131-3211fbf5 | uap_tester_probe | uap test | 0 | 2026-11-15T08:11:31.644Z | HASH_OK |
| UAP-EV-TEST-20261115082440-010d320b | uap_tester_probe | uap test | 0 | 2026-11-15T08:24:40.789Z | HASH_OK |
| UAP-EV-TEST-20261115091855-1c6e7e20 | uap_tester_probe | uap test | 0 | 2026-11-15T09:18:55.014Z | HASH_OK |
| UAP-EV-TEST-20261115092607-261517b2 | uap_tester_probe | uap test | 0 | 2026-11-15T09:26:07.603Z | HASH_OK |
| UAP-EV-TEST-20261115092857-6496d0ba | uap_tester_probe | uap test | 0 | 2026-11-15T09:28:57.843Z | HASH_OK |
| UAP-EV-TEST-20261115094137-de2aed59 | uap_tester_probe | uap test | 0 | 2026-11-15T09:41:37.570Z | HASH_OK |
| UAP-EV-TEST-20261115102500-49ef4f0b | uap_tester_probe | uap test | 0 | 2026-11-15T10:25:00.381Z | HASH_OK |
| UAP-EV-TEST-20261115105809-a1bb0c3d | uap_tester_probe | uap test | 0 | 2026-11-15T10:58:09.622Z | HASH_OK |
| UAP-EV-TEST-20261115112144-37da9e2a | uap_tester_probe | uap test | 0 | 2026-11-15T11:21:44.189Z | HASH_OK |
| UAP-EV-TEST-20261115123916-e5fe4898 | uap_tester_probe | uap test | 0 | 2026-11-15T12:39:16.489Z | HASH_OK |
| UAP-EV-TEST-20261115131824-1fb84e1a | uap_tester_probe | uap test | 0 | 2026-11-15T13:18:24.349Z | HASH_OK |
| UAP-EV-TEST-20261115135309-b89dd05a | uap_tester_probe | uap test | 0 | 2026-11-15T13:53:09.003Z | HASH_OK |
| UAP-EV-TEST-20261116055828-f13fee1d | uap_tester_probe | uap test | 0 | 2026-11-16T05:58:28.869Z | HASH_OK |
| UAP-EV-TEST-20261116090032-5ee13287 | uap_tester_probe | uap test | 0 | 2026-11-16T09:00:32.190Z | HASH_OK |
| UAP-EV-TEST-20261116091221-6ee45f71 | uap_tester_probe | uap test | 0 | 2026-11-16T09:12:21.986Z | HASH_OK |
| UAP-EV-TEST-20261116100426-8c02698f | uap_tester_probe | uap test | 0 | 2026-11-16T10:04:26.019Z | HASH_OK |
| UAP-EV-TEST-20261116101411-d00d9b50 | uap_tester_probe | uap test | 0 | 2026-11-16T10:14:11.576Z | HASH_OK |
| UAP-EV-TEST-20261116102335-95bf153b | uap_tester_probe | uap test | 0 | 2026-11-16T10:23:35.290Z | HASH_OK |
| UAP-EV-TEST-20261116102629-24dd8d8e | uap_tester_probe | uap test | 0 | 2026-11-16T10:26:29.782Z | HASH_OK |
| UAP-EV-TEST-20261116102805-9b6f7d96 | uap_tester_probe | uap test | 0 | 2026-11-16T10:28:05.396Z | HASH_OK |
| UAP-EV-TEST-20261116103223-9430d808 | uap_tester_probe | uap test | 0 | 2026-11-16T10:32:23.613Z | HASH_OK |
| UAP-EV-TEST-20261116103728-de699a1e | uap_tester_probe | uap test | 0 | 2026-11-16T10:37:28.472Z | HASH_OK |
| UAP-EV-TEST-20261116104122-d20ecf8f | uap_tester_probe | uap test | 0 | 2026-11-16T10:41:22.966Z | HASH_OK |
| UAP-EV-TEST-20261116105006-2761dd84 | uap_tester_probe | uap test | 0 | 2026-11-16T10:50:06.183Z | HASH_OK |
| UAP-EV-TEST-20261116105523-0dbdc8ac | uap_tester_probe | uap test | 0 | 2026-11-16T10:55:23.073Z | HASH_OK |
| UAP-EV-TEST-20261116110404-161ba06a | uap_tester_probe | uap test | 0 | 2026-11-16T11:04:04.654Z | HASH_OK |
| UAP-EV-TEST-20261116111600-95a1f4be | uap_tester_probe | uap test | 0 | 2026-11-16T11:16:00.087Z | HASH_OK |
| UAP-EV-TEST-20261116113611-1328433c | uap_tester_probe | uap test | 0 | 2026-11-16T11:36:11.565Z | HASH_OK |
| UAP-EV-TEST-20261116113955-3c6dc29f | uap_tester_probe | uap test | 0 | 2026-11-16T11:39:55.982Z | HASH_OK |
| UAP-EV-TEST-20261116115137-7b5780ca | uap_tester_probe | uap test | 0 | 2026-11-16T11:51:37.778Z | HASH_OK |
| UAP-EV-TEST-20261116140817-88d3a2f1 | uap_tester_probe | uap test | 0 | 2026-11-16T14:08:17.140Z | HASH_OK |
| UAP-EV-TEST-20261118064039-35149341 | uap_tester_probe | uap test | 0 | 2026-11-18T06:40:39.699Z | HASH_OK |
| UAP-EV-TEST-20261124072758-d4fd74e6 | uap_tester_probe | uap test | 0 | 2026-11-24T07:27:58.855Z | HASH_OK |
| UAP-EV-TEST-20261125063953-0625938e | uap_tester_probe | uap test | 0 | 2026-11-25T06:39:53.982Z | HASH_OK |
| UAP-EV-TEST-20261125064612-8b077355 | uap_tester_probe | uap test | 0 | 2026-11-25T06:46:12.581Z | HASH_OK |
| UAP-EV-TEST-20261126111518-82fdbb0c | uap_tester_probe | uap test | 0 | 2026-11-26T11:15:18.837Z | HASH_OK |
| UAP-EV-TEST-20261126111914-3b7ffdaa | uap_tester_probe | uap test | 0 | 2026-11-26T11:19:14.768Z | HASH_OK |
| UAP-EV-TEST-20261126114845-e71feaf9 | uap_tester_probe | uap test | 0 | 2026-11-26T11:48:45.606Z | HASH_OK |
| UAP-EV-TEST-20261126120520-591f873a | uap_tester_probe | uap test | 0 | 2026-11-26T12:05:20.265Z | HASH_OK |
| UAP-EV-TEST-20261127110949-ce51e7e5 | uap_tester_probe | uap test | 0 | 2026-11-27T11:09:49.932Z | HASH_OK |
| UAP-EV-TEST-20261127160555-68c9b59c | uap_tester_probe | uap test | 0 | 2026-11-27T16:05:55.478Z | HASH_OK |
| UAP-EV-TEST-20261128171345-ca762789 | uap_tester_probe | uap test | 0 | 2026-11-28T17:13:45.757Z | HASH_OK |
| UAP-EV-TEST-20261128194653-05d3b6ce | uap_tester_probe | uap test | 0 | 2026-11-28T19:46:53.720Z | HASH_OK |
| UAP-EV-TEST-20261130065237-7f0b3d6a | uap_tester_probe | uap test | 0 | 2026-11-30T06:52:37.176Z | HASH_OK |
| UAP-EV-TEST-20261130083815-83388d25 | uap_tester_probe | uap test | 0 | 2026-11-30T08:38:15.213Z | HASH_OK |
| UAP-EV-TEST-20261130084848-e65e5fde | uap_tester_probe | uap test | 0 | 2026-11-30T08:48:48.045Z | HASH_OK |
| UAP-EV-TEST-20261130142137-b4e2306f | uap_tester_probe | uap test | 0 | 2026-11-30T14:21:37.553Z | HASH_OK |
| UAP-EV-TEST-20261130142615-f0f80bf7 | uap_tester_probe | uap test | 0 | 2026-11-30T14:26:15.093Z | HASH_OK |
| UAP-EV-TEST-20261130142748-09eb6fea | uap_tester_probe | uap test | 0 | 2026-11-30T14:27:48.531Z | HASH_OK |
| UAP-EV-TEST-20261130142821-a697ca7a | uap_tester_probe | uap test | 0 | 2026-11-30T14:28:21.029Z | HASH_OK |
| UAP-EV-TEST-20261130152508-82f3248c | uap_tester_probe | uap test | 0 | 2026-11-30T15:25:08.107Z | HASH_OK |
| UAP-EV-TEST-20261130165219-62c339cb | uap_tester_probe | uap test | 0 | 2026-11-30T16:52:19.310Z | HASH_OK |
| UAP-EV-TEST-20261130165918-2aac97e3 | uap_tester_probe | uap test | 0 | 2026-11-30T16:59:18.325Z | HASH_OK |
| UAP-EV-TEST-20261130170651-67f3c7ec | uap_tester_probe | uap test | 0 | 2026-11-30T17:06:51.784Z | HASH_OK |
| UAP-EV-TEST-20261130171231-31176550 | uap_tester_probe | uap test | 0 | 2026-11-30T17:12:31.821Z | HASH_OK |
| UAP-EV-TEST-20261130172105-e10498c6 | uap_tester_probe | uap test | 0 | 2026-11-30T17:21:05.983Z | HASH_OK |
| UAP-EV-TEST-20261130173024-9d177907 | uap_tester_probe | uap test | 0 | 2026-11-30T17:30:24.135Z | HASH_OK |
| UAP-EV-TEST-20261130173543-1717858f | uap_tester_probe | uap test | 0 | 2026-11-30T17:35:43.728Z | HASH_OK |
| UAP-EV-TEST-20261130174451-4800e935 | uap_tester_probe | uap test | 0 | 2026-11-30T17:44:51.347Z | HASH_OK |
| UAP-EV-TEST-20261130183311-eed14db3 | uap_tester_probe | uap test | 0 | 2026-11-30T18:33:11.547Z | HASH_OK |
| UAP-EV-TEST-20261130190126-e09d1261 | uap_tester_probe | uap test | 0 | 2026-11-30T19:01:26.449Z | HASH_OK |
| UAP-EV-TEST-20261130190706-5d80e27e | uap_tester_probe | uap test | 0 | 2026-11-30T19:07:06.992Z | HASH_OK |
| UAP-EV-TEST-20261130192507-6374f71d | uap_tester_probe | uap test | 0 | 2026-11-30T19:25:07.293Z | HASH_OK |
| UAP-EV-TEST-20261130193206-dc828749 | uap_tester_probe | uap test | 0 | 2026-11-30T19:32:06.164Z | HASH_OK |
| UAP-EV-TEST-20261130193741-87073399 | uap_tester_probe | uap test | 0 | 2026-11-30T19:37:41.102Z | HASH_OK |
| UAP-EV-TEST-20261130200118-7d8d1a59 | uap_tester_probe | uap test | 0 | 2026-11-30T20:01:18.243Z | HASH_OK |
| UAP-EV-TEST-20261130202652-7b671e93 | uap_tester_probe | uap test | 0 | 2026-11-30T20:26:52.103Z | HASH_OK |
| UAP-EV-TEST-20261130203508-e6859e43 | uap_tester_probe | uap test | 0 | 2026-11-30T20:35:08.658Z | HASH_OK |


## 证据契约

每条证据含 `evidence_id / kind / recorded_at / environment / command / exit_code / duration_ms / inputs(stdout,stderr 已脱敏) / findings / summary / content_hash`。
