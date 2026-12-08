# Evidence Index

> 由 `./uap report` 依据真实运行产物生成 · 2026-12-07T15:47:43.884Z · UAP 1.1.0
> 数据来源：`.uap/state/`、`.uap/reports/*.json`、`.uap/evidence/` 与实时文件系统探测。

## 汇总

证据总数 **3477**；SHA-256 校验通过 **3477**；失败 **0**。证据为 append-only，同 ID 覆盖写入会被拒绝。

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
| UAP-EV-20261130062744-0eaeb209 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T06:27:44.545Z | HASH_OK |
| UAP-EV-20261130062925-9074689e | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T06:29:25.745Z | HASH_OK |
| UAP-EV-20261130062933-96725930 | validator_result | uap validate cross_platform.consistency_integrity | 1 | 2026-11-30T06:29:33.407Z | HASH_OK |
| UAP-EV-20261130063027-b620b6ce | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T06:30:27.730Z | HASH_OK |
| UAP-EV-20261130063044-cdf6be6d | cli_command | uap audit | 0 | 2026-11-30T06:30:44.762Z | HASH_OK |
| UAP-EV-20261130063050-8a542cff | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T06:30:50.526Z | HASH_OK |
| UAP-EV-20261130063056-f83ffc23 | validator_result | uap validate core.execution_integrity | 0 | 2026-11-30T06:30:56.400Z | HASH_OK |
| UAP-EV-20261130063101-10301edf | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T06:31:01.719Z | HASH_OK |
| UAP-EV-20261130063120-f97e8b20 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T06:31:20.309Z | HASH_OK |
| UAP-EV-20261130063126-40d5b479 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T06:31:26.270Z | HASH_OK |
| UAP-EV-20261130063131-bca55958 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T06:31:31.674Z | HASH_OK |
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
| UAP-EV-20261130063633-88061849 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T06:36:33.328Z | HASH_OK |
| UAP-EV-20261130063639-490778cb | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T06:36:39.646Z | HASH_OK |
| UAP-EV-20261130063649-bd7e9e8e | cli_command | uap validate --all | 1 | 2026-11-30T06:36:49.064Z | HASH_OK |
| UAP-EV-20261130063801-8a04a9e2 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T06:38:01.910Z | HASH_OK |
| UAP-EV-20261130063809-662db161 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T06:38:09.130Z | HASH_OK |
| UAP-EV-20261130063815-9ae0fe46 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-11-30T06:38:15.202Z | HASH_OK |
| UAP-EV-20261130063821-4f1d2afd | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T06:38:21.665Z | HASH_OK |
| UAP-EV-20261130063832-1fdb8c8c | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T06:38:32.530Z | HASH_OK |
| UAP-EV-20261130063840-e6c7dae9 | real_code_repair_result | — | 0 | 2026-11-30T06:38:40.257Z | HASH_OK |
| UAP-EV-20261130064325-91b413c0 | task_step | step:probe.step1 | 0 | 2026-11-30T06:43:25.082Z | HASH_OK |
| UAP-EV-20261130064341-37ac6a01 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T06:43:41.415Z | HASH_OK |
| UAP-EV-20261130064407-33e3ca92 | task_step | step:probe.step1 | 0 | 2026-11-30T06:44:07.694Z | HASH_OK |
| UAP-EV-20261130064420-739f5ae8 | task_step | step:probe.step1 | 0 | 2026-11-30T06:44:20.664Z | HASH_OK |
| UAP-EV-20261130064852-7d447b81 | task_result | uap task run UAP-TASK-INTERRUPT-20261130064732-01c8ad9d | 0 | 2026-11-30T06:48:52.537Z | HASH_OK |
| UAP-EV-20261130064903-992908dd | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130064732-01c8ad9d | 0 | 2026-11-30T06:49:03.278Z | HASH_OK |
| UAP-EV-20261130064914-dcfecfb5 | health_probe | evidence-engine.health() | 0 | 2026-11-30T06:49:14.193Z | HASH_OK |
| UAP-EV-20261130065010-5da06a69 | task_step | step:probe.step2 | 0 | 2026-11-30T06:50:10.214Z | HASH_OK |
| UAP-EV-20261130065036-2718f53c | task_step | step:probe.step3 | 0 | 2026-11-30T06:50:36.640Z | HASH_OK |
| UAP-EV-20261130065052-5cb0deeb | task_result | uap task run UAP-TASK-INTERRUPT-20261130064939-23b167e5 | 0 | 2026-11-30T06:50:52.983Z | HASH_OK |
| UAP-EV-20261130065103-35e98ad6 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130064939-23b167e5 | 0 | 2026-11-30T06:51:03.150Z | HASH_OK |
| UAP-EV-20261130065130-0b81ec24 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-11-30T06:51:30.012Z | HASH_OK |
| UAP-EV-20261130065217-1fbaf038 | cli_command | uap build | 0 | 2026-11-30T06:52:17.714Z | HASH_OK |
| UAP-EV-20261130065233-de1ff8e8 | cli_command | uap release check | 1 | 2026-11-30T06:52:33.411Z | HASH_OK |
| UAP-EV-20261130065331-4ce0ddb4 | cli_command | uap report | 0 | 2026-11-30T06:53:31.825Z | HASH_OK |
| UAP-EV-20261130065600-f55ae4c3 | cli_command | uap verify-status | 1 | 2026-11-30T06:56:00.304Z | HASH_OK |
| UAP-EV-20261130070153-d079890b | cli_command | uap verify-requirements | 0 | 2026-11-30T07:01:53.191Z | HASH_OK |
| UAP-EV-20261130070207-99a228d2 | uap_real_code_repair_e2e | node .uap/tools/real-repair-e2e.mjs && node .uap/tools/independent-regression-e2e.mjs /var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uap-rrepair-5hJ68O 60000 | 0 | 2026-11-30T07:02:07.998Z | HASH_OK |
| UAP-EV-20261130070300-ab06b3fd | cli_command | uap verify-capabilities | 0 | 2026-11-30T07:03:00.389Z | HASH_OK |
| UAP-EV-20261130070403-be2c505e | cli_command | uap verify-database | 0 | 2026-11-30T07:04:03.008Z | HASH_OK |
| UAP-EV-20261130070439-99d26907 | cli_command | uap verify-payment | 0 | 2026-11-30T07:04:39.949Z | HASH_OK |
| UAP-EV-20261130070857-8439843f | capability_card | uap verify-e2e (playwright axe + business) | 2 | 2026-11-30T07:08:57.508Z | HASH_OK |
| UAP-EV-20261130070902-fbc604ba | cli_command | uap verify-e2e | 1 | 2026-11-30T07:09:02.322Z | HASH_OK |
| UAP-EV-20261130071257-c6f4dae5 | cli_command | uap verify-visual | 1 | 2026-11-30T07:12:57.829Z | HASH_OK |
| UAP-EV-20261130071346-4179fe89 | capability_card | uap verify-security (business negative tests + gitleaks) | 0 | 2026-11-30T07:13:46.211Z | HASH_OK |
| UAP-EV-20261130071349-780aa7da | cli_command | uap verify-security | 0 | 2026-11-30T07:13:49.349Z | HASH_OK |
| UAP-EV-20261130074656-587912e0 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T07:46:56.090Z | HASH_OK |
| UAP-EV-20261130074703-952d1119 | cli_command | uap validate cross_platform.web_integrity | 2 | 2026-11-30T07:47:03.250Z | HASH_OK |
| UAP-EV-20261130074711-5f62ac8e | cli_command | uap probe docs.baseline | 3 | 2026-11-30T07:47:11.884Z | HASH_OK |
| UAP-EV-20261130074858-68d8bdad | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T07:48:58.372Z | HASH_OK |
| UAP-EV-20261130074902-62cc36ef | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T07:49:02.635Z | HASH_OK |
| UAP-EV-20261130074908-8b145517 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T07:49:08.117Z | HASH_OK |
| UAP-EV-20261130074915-187ff055 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T07:49:15.992Z | HASH_OK |
| UAP-EV-20261130074924-d19e3d1c | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T07:49:24.974Z | HASH_OK |
| UAP-EV-20261130074937-62c52294 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T07:49:37.469Z | HASH_OK |
| UAP-EV-20261130074947-a2d66f28 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T07:49:47.608Z | HASH_OK |
| UAP-EV-20261130074957-19fe1f24 | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T07:49:57.188Z | HASH_OK |
| UAP-EV-20261130075018-c116a082 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-11-30T07:50:18.456Z | HASH_OK |
| UAP-EV-20261130075040-8a6de2d2 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T07:50:40.631Z | HASH_OK |
| UAP-EV-20261130075049-6830d632 | validator_result | uap validate development.review_integrity | 0 | 2026-11-30T07:50:49.425Z | HASH_OK |
| UAP-EV-20261130075419-de6bbaab | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T07:54:19.950Z | HASH_OK |
| UAP-EV-20261130075426-a182f4cf | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T07:54:26.463Z | HASH_OK |
| UAP-EV-20261130075440-2ea98d2a | cli_command | uap validate --all | 1 | 2026-11-30T07:54:40.469Z | HASH_OK |
| UAP-EV-20261130082034-5f3e5b87 | cli_command | uap status | 0 | 2026-11-30T08:20:34.050Z | HASH_OK |
| UAP-EV-20261130082132-4999ec24 | cli_command | uap status | 0 | 2026-11-30T08:21:32.958Z | HASH_OK |
| UAP-EV-20261130082158-84a405db | validator_result | uap validate core.architecture_integrity | 0 | 2026-11-30T08:21:58.551Z | HASH_OK |
| UAP-EV-20261130082233-c4e82066 | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T08:22:33.956Z | HASH_OK |
| UAP-EV-20261130082240-50e6f2a0 | validator_result | uap validate product.requirement_traceability | 0 | 2026-11-30T08:22:40.091Z | HASH_OK |
| UAP-EV-20261130082245-4c04bec1 | validator_result | uap validate product.prototype_consistency | 0 | 2026-11-30T08:22:45.780Z | HASH_OK |
| UAP-EV-20261130082251-dfacb6f9 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T08:22:51.764Z | HASH_OK |
| UAP-EV-20261130082258-cdd24d85 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T08:22:58.035Z | HASH_OK |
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
| UAP-EV-20261130082409-24e80f68 | validator_result | uap validate security.application_integrity | 0 | 2026-11-30T08:24:09.797Z | HASH_OK |
| UAP-EV-20261130082414-82d514c0 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T08:24:14.221Z | HASH_OK |
| UAP-EV-20261130082419-c28150fd | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T08:24:19.025Z | HASH_OK |
| UAP-EV-20261130082423-ea47ba55 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T08:24:23.142Z | HASH_OK |
| UAP-EV-20261130082442-38e24667 | validator_result | uap validate security.permission_boundary | 0 | 2026-11-30T08:24:42.432Z | HASH_OK |
| UAP-EV-20261130082454-d60b31cd | validator_result | uap validate core.evidence_integrity | 0 | 2026-11-30T08:24:54.046Z | HASH_OK |
| UAP-EV-20261130082500-cafd688d | cli_command | uap validate | 0 | 2026-11-30T08:25:00.899Z | HASH_OK |
| UAP-EV-20261130082629-d2fc6328 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T08:26:29.879Z | HASH_OK |
| UAP-EV-20261130082634-48418040 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T08:26:34.318Z | HASH_OK |
| UAP-EV-20261130082643-718a5597 | cli_command | uap validate --all | 1 | 2026-11-30T08:26:43.355Z | HASH_OK |
| UAP-EV-20261130082714-541c82ba | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130082654-621dc004 | 0 | 2026-11-30T08:27:14.114Z | HASH_OK |
| UAP-EV-20261130082717-d497481c | health_probe | evidence-engine.health() | 0 | 2026-11-30T08:27:17.418Z | HASH_OK |
| UAP-EV-20261130082723-ba37db83 | runtime_start | uap doctor | 0 | 2026-11-30T08:27:23.653Z | HASH_OK |
| UAP-EV-20261130082727-0171ff70 | task_step | step:probe.step1 | 0 | 2026-11-30T08:27:27.626Z | HASH_OK |
| UAP-EV-20261130082732-521214c6 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130082727-bcb185b5 | 0 | 2026-11-30T08:27:32.013Z | HASH_OK |
| UAP-EV-20261130082739-7d7f2615 | task_step | step:probe.step3 | 0 | 2026-11-30T08:27:39.935Z | HASH_OK |
| UAP-EV-20261130082743-77213baf | task_result | uap task run UAP-TASK-INTERRUPT-20261130082727-bcb185b5 | 0 | 2026-11-30T08:27:43.890Z | HASH_OK |
| UAP-EV-20261130082747-27d18143 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130082727-bcb185b5 | 0 | 2026-11-30T08:27:47.684Z | HASH_OK |
| UAP-EV-20261130082945-1d739c48 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T08:29:45.118Z | HASH_OK |
| UAP-EV-20261130082949-f5f89d15 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T08:29:49.092Z | HASH_OK |
| UAP-EV-20261130083120-357feb76 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-11-30T08:31:20.539Z | HASH_OK |
| UAP-EV-20261130083124-034b4ee8 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-11-30T08:31:24.460Z | HASH_OK |
| UAP-EV-20261130083128-13a8d57a | validator_result | uap validate delivery.ci_integrity | 0 | 2026-11-30T08:31:28.409Z | HASH_OK |
| UAP-EV-20261130083152-044a2e82 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T08:31:52.154Z | HASH_OK |
| UAP-EV-20261130083155-714e3f5a | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T08:31:55.878Z | HASH_OK |
| UAP-EV-20261130083206-dcc5fb8f | cli_command | uap validate --all | 1 | 2026-11-30T08:32:06.957Z | HASH_OK |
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
| UAP-EV-20261130083931-4913a66e | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-11-30T08:39:31.060Z | HASH_OK |
| UAP-EV-20261130083933-0339f36a | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T08:39:33.781Z | HASH_OK |
| UAP-EV-20261130083934-6089f0a2 | cli_command | uap test | 0 | 2026-11-30T08:39:34.439Z | HASH_OK |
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
| UAP-EV-20261130084230-80dd97fb | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T08:42:30.031Z | HASH_OK |
| UAP-EV-20261130084234-abb0e7c5 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T08:42:34.774Z | HASH_OK |
| UAP-EV-20261130084243-ba8b33d4 | cli_command | uap validate --all | 2 | 2026-11-30T08:42:43.520Z | HASH_OK |
| UAP-EV-20261130084409-90988580 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T08:44:09.414Z | HASH_OK |
| UAP-EV-20261130084413-2f027db1 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T08:44:13.248Z | HASH_OK |
| UAP-EV-20261130084416-9a5d920c | real_code_repair_result | — | 0 | 2026-11-30T08:44:16.946Z | HASH_OK |
| UAP-EV-20261130084550-65f43e99 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-11-30T08:45:50.994Z | HASH_OK |
| UAP-EV-20261130084554-23932675 | validator_result | uap validate architecture.consistency | 0 | 2026-11-30T08:45:54.186Z | HASH_OK |
| UAP-EV-20261130084554-38f69737 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T08:45:54.689Z | HASH_OK |
| UAP-EV-20261130084557-56e188bd | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T08:45:57.386Z | HASH_OK |
| UAP-EV-20261130084601-f3ab8c24 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T08:46:01.051Z | HASH_OK |
| UAP-EV-20261130084603-bdd11948 | task_step | step:probe.step1 | 0 | 2026-11-30T08:46:03.993Z | HASH_OK |
| UAP-EV-20261130084617-db67253f | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T08:46:17.782Z | HASH_OK |
| UAP-EV-20261130084617-dc268338 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-11-30T08:46:17.770Z | HASH_OK |
| UAP-EV-20261130084622-5924f591 | validator_result | uap validate development.coding_compliance | 0 | 2026-11-30T08:46:22.197Z | HASH_OK |
| UAP-EV-20261130085240-5851eafa | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T08:52:40.551Z | HASH_OK |
| UAP-EV-20261130085243-763c603f | cli_command | uap test --all | 0 | 2026-11-30T08:52:43.762Z | HASH_OK |
| UAP-EV-20261130090131-b440089c | cli_command | uap status | 0 | 2026-11-30T09:01:31.046Z | HASH_OK |
| UAP-EV-20261130101637-be655454 | cli_command | uap status | 0 | 2026-11-30T10:16:37.507Z | HASH_OK |
| UAP-EV-20261130102549-3252e6b1 | task_result | uap task run UAP-TASK-INTERRUPT-20261130102546-eea6d384 | 0 | 2026-11-30T10:25:49.201Z | HASH_OK |
| UAP-EV-20261130102549-c038b564 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261130102546-eea6d384 | 0 | 2026-11-30T10:25:49.837Z | HASH_OK |
| UAP-EV-20261130102550-a34ff673 | cli_command | uap doctor | 0 | 2026-11-30T10:25:50.326Z | HASH_OK |
| UAP-EV-20261130141806-53527cbd | cli_command | uap status | 0 | 2026-11-30T14:18:06.050Z | HASH_OK |
| UAP-EV-20261130142142-a6214354 | task_result | uap task run UAP-TASK-20261130142137-20987261 | 0 | 2026-11-30T14:21:42.665Z | HASH_OK |
| UAP-EV-20261130142143-b484aaeb | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 1 | 2026-11-30T14:21:43.671Z | HASH_OK |
| UAP-EV-20261130142144-32400f4b | cli_command | uap test | 1 | 2026-11-30T14:21:44.131Z | HASH_OK |
| UAP-EV-20261130142622-f3297079 | task_result | uap task run UAP-TASK-20261130142615-46a36417 | 0 | 2026-11-30T14:26:22.987Z | HASH_OK |
| UAP-EV-20261130142624-1be34db4 | cli_command | uap test | 1 | 2026-11-30T14:26:24.413Z | HASH_OK |
| UAP-EV-20261130142624-56f12634 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 1 | 2026-11-30T14:26:24.064Z | HASH_OK |
| UAP-EV-20261130142759-ef3144dd | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-11-30T14:27:59.064Z | HASH_OK |
| UAP-EV-20261130142831-7ccfc053 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-11-30T14:28:31.764Z | HASH_OK |
| UAP-EV-20261130143111-d2af4d70 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T14:31:11.634Z | HASH_OK |
| UAP-EV-20261130143112-77040d31 | cli_command | uap validate --all | 1 | 2026-11-30T14:31:12.730Z | HASH_OK |
| UAP-EV-20261130143112-f9a5cf49 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T14:31:12.104Z | HASH_OK |
| UAP-EV-20261130143257-e2b0c501 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T14:32:57.730Z | HASH_OK |
| UAP-EV-20261130143258-9f9900da | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T14:32:58.497Z | HASH_OK |
| UAP-EV-20261130143258-ff17562f | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T14:32:58.823Z | HASH_OK |
| UAP-EV-20261130143436-0f32fc71 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T14:34:36.207Z | HASH_OK |
| UAP-EV-20261130143436-24813455 | cli_command | uap validate --all | 1 | 2026-11-30T14:34:36.837Z | HASH_OK |
| UAP-EV-20261130143436-f4a514f6 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T14:34:36.470Z | HASH_OK |
| UAP-EV-20261130145136-8620bf86 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T14:51:36.405Z | HASH_OK |
| UAP-EV-20261130145137-bc68be21 | cli_command | uap validate --all | 2 | 2026-11-30T14:51:37.261Z | HASH_OK |
| UAP-EV-20261130145249-d2e9e9ef | cli_command | uap status | 0 | 2026-11-30T14:52:49.441Z | HASH_OK |
| UAP-EV-20261130152514-ce90d110 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-11-30T15:25:14.634Z | HASH_OK |
| UAP-EV-20261130152947-3fa56374 | cli_command | uap status --json | 0 | 2026-11-30T15:29:47.314Z | HASH_OK |
| UAP-EV-20261130152952-1aa1536a | cli_command | uap status | 0 | 2026-11-30T15:29:52.571Z | HASH_OK |
| UAP-EV-20261130154705-2f0d6e27 | cli_command | uap status --json | 0 | 2026-11-30T15:47:05.642Z | HASH_OK |
| UAP-EV-20261130165221-f7c33754 | task_result | uap task run UAP-TASK-20261130165219-72afae10 | 0 | 2026-11-30T16:52:21.853Z | HASH_OK |
| UAP-EV-20261130165232-2d47fa3c | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-11-30T16:52:32.939Z | HASH_OK |
| UAP-EV-20261130165233-7eb4ad12 | cli_command | uap test --all | 1 | 2026-11-30T16:52:33.006Z | HASH_OK |
| UAP-EV-20261130165635-52522e9d | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T16:56:35.415Z | HASH_OK |
| UAP-EV-20261130165635-5264f151 | real_code_repair_result | — | 0 | 2026-11-30T16:56:35.811Z | HASH_OK |
| UAP-EV-20261130165849-7808efb6 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:58:49.496Z | HASH_OK |
| UAP-EV-20261130165855-2df6d85a | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:55.164Z | HASH_OK |
| UAP-EV-20261130165856-04539a32 | task_step | step:probe.step1 | 0 | 2026-11-30T16:58:56.290Z | HASH_OK |
| UAP-EV-20261130165900-03a757fe | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T16:59:00.198Z | HASH_OK |
| UAP-EV-20261130165902-d7eda8ba | task_step | step:__health_step__ | 0 | 2026-11-30T16:59:02.356Z | HASH_OK |
| UAP-EV-20261130165903-bc106c85 | task_result | uap task run UAP-TASK-HEALTH-20261130165901-ba93292b | 0 | 2026-11-30T16:59:03.236Z | HASH_OK |
| UAP-EV-20261130165938-1bdf7575 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T16:59:38.337Z | HASH_OK |
| UAP-EV-20261130170000-26e769aa | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T17:00:00.530Z | HASH_OK |
| UAP-EV-20261130170001-6bd7ab4d | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T17:00:01.654Z | HASH_OK |
| UAP-EV-20261130170001-e51afbc1 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T17:00:01.310Z | HASH_OK |
| UAP-EV-20261130170137-4a1b3ec5 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T17:01:37.516Z | HASH_OK |
| UAP-EV-20261130170137-73f34e4b | cli_command | uap validate --all | 1 | 2026-11-30T17:01:37.926Z | HASH_OK |
| UAP-EV-20261130170137-a784c77b | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T17:01:37.232Z | HASH_OK |
| UAP-EV-20261130170704-3ebb07e5 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:07:04.323Z | HASH_OK |
| UAP-EV-20261130170729-00d9155d | task_step | step:probe.step1 | 0 | 2026-11-30T17:07:29.397Z | HASH_OK |
| UAP-EV-20261130170730-6a95f281 | task_step | step:probe.step1 | 0 | 2026-11-30T17:07:30.246Z | HASH_OK |
| UAP-EV-20261130170733-b7fdec45 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:07:33.935Z | HASH_OK |
| UAP-EV-20261130171244-1aa2bd85 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:12:44.686Z | HASH_OK |
| UAP-EV-20261130171309-633244d5 | task_step | step:probe.step1 | 0 | 2026-11-30T17:13:09.441Z | HASH_OK |
| UAP-EV-20261130171310-3b231a0c | task_step | step:probe.step1 | 0 | 2026-11-30T17:13:10.353Z | HASH_OK |
| UAP-EV-20261130171314-1460bf17 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:13:14.287Z | HASH_OK |
| UAP-EV-20261130172128-0b74f641 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:21:28.561Z | HASH_OK |
| UAP-EV-20261130172215-66af35a5 | task_step | step:probe.step1 | 0 | 2026-11-30T17:22:15.715Z | HASH_OK |
| UAP-EV-20261130172217-691ef6bc | task_step | step:probe.step1 | 0 | 2026-11-30T17:22:17.338Z | HASH_OK |
| UAP-EV-20261130172224-5f6d9ab8 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:22:24.467Z | HASH_OK |
| UAP-EV-20261130172619-89e56b12 | cli_command | uap build | 1 | 2026-11-30T17:26:19.194Z | HASH_OK |
| UAP-EV-20261130173037-c3b7b155 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:30:37.471Z | HASH_OK |
| UAP-EV-20261130173101-05f61df7 | task_step | step:probe.step1 | 0 | 2026-11-30T17:31:01.380Z | HASH_OK |
| UAP-EV-20261130173102-562d0768 | task_step | step:probe.step1 | 0 | 2026-11-30T17:31:02.238Z | HASH_OK |
| UAP-EV-20261130173106-0c743e5f | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:31:06.161Z | HASH_OK |
| UAP-EV-20261130173557-8b9051ca | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:35:57.002Z | HASH_OK |
| UAP-EV-20261130173624-299ba93b | task_step | step:probe.step1 | 0 | 2026-11-30T17:36:24.844Z | HASH_OK |
| UAP-EV-20261130173625-5477ab3a | task_step | step:probe.step1 | 0 | 2026-11-30T17:36:25.789Z | HASH_OK |
| UAP-EV-20261130173629-7ae86a96 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T17:36:29.862Z | HASH_OK |
| UAP-EV-20261130174516-d1c4c080 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T17:45:16.491Z | HASH_OK |
| UAP-EV-20261130175442-0d63db36 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T17:54:42.665Z | HASH_OK |
| UAP-EV-20261130175455-6bb1d6cc | cli_command | uap status | 0 | 2026-11-30T17:54:55.167Z | HASH_OK |
| UAP-EV-20261130181535-22c0c4b7 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-11-30T18:15:35.841Z | HASH_OK |
| UAP-EV-20261130181536-4a8dfede | validator_result | uap validate agents.registry_integrity | 0 | 2026-11-30T18:15:36.407Z | HASH_OK |
| UAP-EV-20261130181536-be46f64b | validator_result | uap validate architecture.adr_integrity | 0 | 2026-11-30T18:15:36.164Z | HASH_OK |
| UAP-EV-20261130181546-9a8472ec | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-11-30T18:15:46.956Z | HASH_OK |
| UAP-EV-20261130181547-afce2021 | validator_result | uap validate security.reliability_integrity | 0 | 2026-11-30T18:15:47.863Z | HASH_OK |
| UAP-EV-20261130181548-1cdea3b9 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-11-30T18:15:48.323Z | HASH_OK |
| UAP-EV-20261130181928-0d9410c5 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-11-30T18:19:28.221Z | HASH_OK |
| UAP-EV-20261130181928-6ff20770 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-11-30T18:19:28.307Z | HASH_OK |
| UAP-EV-20261130181928-9c0f4afa | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-11-30T18:19:28.256Z | HASH_OK |
| UAP-EV-20261130182102-9a1c7178 | cli_command | uap status | 0 | 2026-11-30T18:21:02.755Z | HASH_OK |
| UAP-EV-20261130183325-c253b065 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T18:33:25.298Z | HASH_OK |
| UAP-EV-20261130184715-81987165 | cli_command | uap report --final | 0 | 2026-11-30T18:47:15.232Z | HASH_OK |
| UAP-EV-20261130184722-d54e3391 | cli_command | uap accept | 1 | 2026-11-30T18:47:22.431Z | HASH_OK |
| UAP-EV-20261130184722-df0c9153 | cli_command | uap status --json | 0 | 2026-11-30T18:47:22.400Z | HASH_OK |
| UAP-EV-20261130185050-d18a83fd | cli_command | uap build | 1 | 2026-11-30T18:50:50.939Z | HASH_OK |
| UAP-EV-20261130185200-6a39b726 | cli_command | uap build | 1 | 2026-11-30T18:52:00.596Z | HASH_OK |
| UAP-EV-20261130190141-19328a5b | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-11-30T19:01:41.289Z | HASH_OK |
| UAP-EV-20261130190702-8026759f | task_step | step:probe.step2 | 0 | 2026-11-30T19:07:02.984Z | HASH_OK |
| UAP-EV-20261130190702-a6d4bb9a | task_step | step:probe.step1 | 0 | 2026-11-30T19:07:02.086Z | HASH_OK |
| UAP-EV-20261130190702-ea3ffc59 | recovery | uap task resume UAP-TASK-INTERRUPT-20261130190701-404e78cf | 0 | 2026-11-30T19:07:02.548Z | HASH_OK |
| UAP-EV-20261130192028-eb39af5e | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-11-30T19:20:28.984Z | HASH_OK |
| UAP-EV-20261130192029-29cb46e7 | real_code_repair_result | — | 0 | 2026-11-30T19:20:29.480Z | HASH_OK |
| UAP-EV-20261130192029-7e1f900d | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-11-30T19:20:29.232Z | HASH_OK |
| UAP-EV-20261130192346-3c1311de | task_step | step:probe.step1 | 0 | 2026-11-30T19:23:46.078Z | HASH_OK |
| UAP-EV-20261130192347-b84afb56 | task_step | step:probe.step1 | 0 | 2026-11-30T19:23:47.480Z | HASH_OK |
| UAP-EV-20261130192352-11b7b555 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:23:52.316Z | HASH_OK |
| UAP-EV-20261130192358-e82c29ab | task_step | step:probe.step1 | 0 | 2026-11-30T19:23:58.918Z | HASH_OK |
| UAP-EV-20261130192401-12c30cf5 | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:01.043Z | HASH_OK |
| UAP-EV-20261130192406-319e2264 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:24:06.755Z | HASH_OK |
| UAP-EV-20261130192415-e187971f | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:15.748Z | HASH_OK |
| UAP-EV-20261130192429-a3f202db | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:29.156Z | HASH_OK |
| UAP-EV-20261130192430-2eb4db0e | task_step | step:probe.step1 | 0 | 2026-11-30T19:24:30.401Z | HASH_OK |
| UAP-EV-20261130192435-f30ed236 | requirement_behavior_probe | behavior-suite | 0 | 2026-11-30T19:24:35.193Z | HASH_OK |
| UAP-EV-20261130192515-8977d280 | task_result | uap task run UAP-TASK-20261130192508-31d04a11 | 0 | 2026-11-30T19:25:15.387Z | HASH_OK |
| UAP-EV-20261130192529-dad5775c | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T19:25:29.288Z | HASH_OK |
| UAP-EV-20261130193221-a65362b0 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T19:32:21.379Z | HASH_OK |
| UAP-EV-20261130193755-cb783cc9 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T19:37:55.802Z | HASH_OK |
| UAP-EV-20261130195346-b59a91dd | cli_command | uap report --final | 0 | 2026-11-30T19:53:46.481Z | HASH_OK |
| UAP-EV-20261130195354-1e068ddd | cli_command | uap status --json | 0 | 2026-11-30T19:53:54.042Z | HASH_OK |
| UAP-EV-20261130195354-5a46d7cc | cli_command | uap accept | 1 | 2026-11-30T19:53:54.071Z | HASH_OK |
| UAP-EV-20261130195407-adfbcaf8 | cli_command | uap status | 0 | 2026-11-30T19:54:07.793Z | HASH_OK |
| UAP-EV-20261130200135-e8002182 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-11-30T20:01:35.603Z | HASH_OK |
| UAP-EV-20261130201446-13964878 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-11-30T20:14:46.362Z | HASH_OK |
| UAP-EV-20261130201446-13d74b4d | cli_command | uap validate --all | 0 | 2026-11-30T20:14:46.510Z | HASH_OK |
| UAP-EV-20261130201446-b7cd7936 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-11-30T20:14:46.455Z | HASH_OK |
| UAP-EV-20261130201713-219f8f5e | cli_command | uap verify-requirements | 1 | 2026-11-30T20:17:13.916Z | HASH_OK |
| UAP-EV-20261130201713-c31c1f22 | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-11-30T20:17:13.622Z | HASH_OK |
| UAP-EV-20261130201713-ece3b0c9 | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-11-30T20:17:13.642Z | HASH_OK |
| UAP-EV-20261130202714-7a99e84e | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-11-30T20:27:14.454Z | HASH_OK |
| UAP-EV-20261130203522-020198b0 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-11-30T20:35:22.081Z | HASH_OK |
| UAP-EV-20261130204116-d6567640 | uap_real_code_repair_e2e | node .uap/tools/real-repair-e2e.mjs && node .uap/tools/independent-regression-e2e.mjs /var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uap-rrepair-YiFGhF 60000 | 0 | 2026-11-30T20:41:16.719Z | HASH_OK |
| UAP-EV-20261130204121-ac15b317 | cli_command | uap report --final | 0 | 2026-11-30T20:41:21.232Z | HASH_OK |
| UAP-EV-20261130204131-32ce46ba | cli_command | uap accept | 1 | 2026-11-30T20:41:31.657Z | HASH_OK |
| UAP-EV-20261130204131-e8695d18 | cli_command | uap status --json | 0 | 2026-11-30T20:41:31.625Z | HASH_OK |
| UAP-EV-20261130204206-be16ba02 | cli_command | uap status | 0 | 2026-11-30T20:42:06.386Z | HASH_OK |
| UAP-EV-20261201050802-df5e97ac | task_result | uap task run UAP-TASK-INTERRUPT-20261201050757-17222434 | 0 | 2026-12-01T05:08:02.821Z | HASH_OK |
| UAP-EV-20261201050803-c102eef6 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261201050757-17222434 | 0 | 2026-12-01T05:08:03.896Z | HASH_OK |
| UAP-EV-20261201050804-acea141f | cli_command | uap doctor | 0 | 2026-12-01T05:08:04.649Z | HASH_OK |
| UAP-EV-20261201170734-8fe00eb5 | task_step | step:__health_step__ | 0 | 2026-12-01T17:07:34.221Z | HASH_OK |
| UAP-EV-20261201170738-05159471 | task_result | uap task run UAP-TASK-HEALTH-20261201170732-0a467fd4 | 0 | 2026-12-01T17:07:38.584Z | HASH_OK |
| UAP-EV-20261201170744-706e4d8c | task_step | step:probe.step1 | 0 | 2026-12-01T17:07:44.087Z | HASH_OK |
| UAP-EV-20261201170747-31ca9409 | task_step | step:probe.step2 | 0 | 2026-12-01T17:07:47.674Z | HASH_OK |
| UAP-EV-20261201170749-adc7403b | task_step | step:probe.step3 | 0 | 2026-12-01T17:07:49.011Z | HASH_OK |
| UAP-EV-20261201170751-e2f25a81 | task_result | uap task run UAP-TASK-INTERRUPT-20261201170741-b539ca48 | 0 | 2026-12-01T17:07:51.455Z | HASH_OK |
| UAP-EV-20261201170757-477a0e95 | task_step | step:probe.step1 | 0 | 2026-12-01T17:07:57.555Z | HASH_OK |
| UAP-EV-20261201170801-c1818c90 | task_step | step:probe.step2 | 0 | 2026-12-01T17:08:01.534Z | HASH_OK |
| UAP-EV-20261201170802-af1db7ec | task_step | step:probe.step3 | 0 | 2026-12-01T17:08:02.673Z | HASH_OK |
| UAP-EV-20261201170805-d7065bba | task_result | uap task run UAP-TASK-INTERRUPT-20261201170756-3988e9b5 | 0 | 2026-12-01T17:08:05.012Z | HASH_OK |
| UAP-EV-20261201171848-278a3322 | task_step | step:probe.step1 | 0 | 2026-12-01T17:18:48.834Z | HASH_OK |
| UAP-EV-20261201171852-6ea75648 | task_step | step:probe.step1 | 0 | 2026-12-01T17:18:52.940Z | HASH_OK |
| UAP-EV-20261201171919-2ee6cb73 | task_step | step:probe.step1 | 0 | 2026-12-01T17:19:19.566Z | HASH_OK |
| UAP-EV-20261201171923-c729e2eb | task_step | step:probe.step1 | 0 | 2026-12-01T17:19:23.295Z | HASH_OK |
| UAP-EV-20261201171953-a6694faa | task_step | step:probe.step1 | 0 | 2026-12-01T17:19:53.386Z | HASH_OK |
| UAP-EV-20261201171958-ee7d3a81 | task_step | step:probe.step1 | 0 | 2026-12-01T17:19:58.357Z | HASH_OK |
| UAP-EV-20261201172029-9c904c22 | task_step | step:probe.step1 | 0 | 2026-12-01T17:20:29.034Z | HASH_OK |
| UAP-EV-20261201172033-b36bd566 | task_step | step:probe.step1 | 0 | 2026-12-01T17:20:33.261Z | HASH_OK |
| UAP-EV-20261201172100-ffa56890 | task_step | step:probe.step1 | 0 | 2026-12-01T17:21:00.021Z | HASH_OK |
| UAP-EV-20261201172223-82857b92 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-01T17:22:23.419Z | HASH_OK |
| UAP-EV-20261201172224-c0b6b161 | task_step | step:verify_reconciliation | 0 | 2026-12-01T17:22:24.197Z | HASH_OK |
| UAP-EV-20261201172226-573d3e5c | task_result | uap task run UAP-TASK-20261201172205-fc1d7d5e | 0 | 2026-12-01T17:22:26.929Z | HASH_OK |
| UAP-EV-20261201235925-4a5962af | task_step | step:probe.step3 | 0 | 2026-12-01T23:59:25.742Z | HASH_OK |
| UAP-EV-20261201235925-82bc5837 | task_step | step:probe.step2 | 0 | 2026-12-01T23:59:25.159Z | HASH_OK |
| UAP-EV-20261201235926-b5e3c1bf | task_result | uap task run UAP-TASK-INTERRUPT-20261201235922-15f1cff0 | 0 | 2026-12-01T23:59:26.957Z | HASH_OK |
| UAP-EV-20261202050154-9fa28c7c | task_result | uap task run UAP-TASK-INTERRUPT-20261202050145-08140c9b | 0 | 2026-12-02T05:01:54.462Z | HASH_OK |
| UAP-EV-20261202050155-455b52a1 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202050145-08140c9b | 0 | 2026-12-02T05:01:55.618Z | HASH_OK |
| UAP-EV-20261202050156-fa72984c | cli_command | uap doctor | 0 | 2026-12-02T05:01:56.263Z | HASH_OK |
| UAP-EV-20261202051319-5659d411 | cli_command | uap status | 0 | 2026-12-02T05:13:19.045Z | HASH_OK |
| UAP-EV-20261202110557-78a5ed0c | task_result | uap task run UAP-TASK-20261202110550-9503357c | 0 | 2026-12-02T11:05:57.191Z | HASH_OK |
| UAP-EV-20261202110707-71e613fa | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-12-02T11:07:07.852Z | HASH_OK |
| UAP-EV-20261202110707-d086fb73 | cli_command | uap test --all | 1 | 2026-12-02T11:07:07.993Z | HASH_OK |
| UAP-EV-20261202110918-c07372f3 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-02T11:09:18.856Z | HASH_OK |
| UAP-EV-20261202110921-3a33c6f7 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-02T11:09:21.263Z | HASH_OK |
| UAP-EV-20261202110923-c6aee43d | real_code_repair_result | — | 0 | 2026-12-02T11:09:23.370Z | HASH_OK |
| UAP-EV-20261202113049-71e62fe1 | task_step | step:probe.step1 | 0 | 2026-12-02T11:30:49.831Z | HASH_OK |
| UAP-EV-20261202113117-c73f608b | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T11:31:17.703Z | HASH_OK |
| UAP-EV-20261202113131-a37b385c | task_step | step:__health_step__ | 0 | 2026-12-02T11:31:31.413Z | HASH_OK |
| UAP-EV-20261202113140-01c9dd81 | task_result | uap task run UAP-TASK-HEALTH-20261202113127-c84dd422 | 0 | 2026-12-02T11:31:40.807Z | HASH_OK |
| UAP-EV-20261202113203-aa36b724 | task_step | step:probe.step1 | 0 | 2026-12-02T11:32:03.846Z | HASH_OK |
| UAP-EV-20261202113214-00fd109c | recovery | uap task resume UAP-TASK-INTERRUPT-20261202113159-e9750e18 | 0 | 2026-12-02T11:32:14.649Z | HASH_OK |
| UAP-EV-20261202113224-42ca5c5d | task_step | step:probe.step2 | 0 | 2026-12-02T11:32:24.606Z | HASH_OK |
| UAP-EV-20261202114510-1e5adf34 | task_result | uap task run UAP-TASK-20261202114507-27dfa4af | 0 | 2026-12-02T11:45:10.529Z | HASH_OK |
| UAP-EV-20261202114541-97725198 | cli_command | uap test --all | 1 | 2026-12-02T11:45:41.745Z | HASH_OK |
| UAP-EV-20261202114541-abc47b6d | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-12-02T11:45:41.662Z | HASH_OK |
| UAP-EV-20261202115357-1841d28f | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-02T11:53:57.352Z | HASH_OK |
| UAP-EV-20261202120319-7fb27477 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-02T12:03:19.532Z | HASH_OK |
| UAP-EV-20261202121111-46d9484d | task_step | step:probe.step1 | 0 | 2026-12-02T12:11:11.852Z | HASH_OK |
| UAP-EV-20261202121112-350bf7b3 | task_step | step:probe.step1 | 0 | 2026-12-02T12:11:12.959Z | HASH_OK |
| UAP-EV-20261202121117-d07b87aa | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T12:11:17.996Z | HASH_OK |
| UAP-EV-20261202131611-75e9de2d | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-02T13:16:11.423Z | HASH_OK |
| UAP-EV-20261202131613-c790469e | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-02T13:16:13.764Z | HASH_OK |
| UAP-EV-20261202131616-08a58947 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-02T13:16:16.274Z | HASH_OK |
| UAP-EV-20261202131618-b6159c58 | validator_result | uap validate architecture.consistency | 0 | 2026-12-02T13:16:18.834Z | HASH_OK |
| UAP-EV-20261202131624-c066d637 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-02T13:16:24.286Z | HASH_OK |
| UAP-EV-20261202131750-50d181cc | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-02T13:17:50.899Z | HASH_OK |
| UAP-EV-20261202131753-8bfc21a2 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-02T13:17:53.400Z | HASH_OK |
| UAP-EV-20261202131929-e857cb52 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-02T13:19:29.364Z | HASH_OK |
| UAP-EV-20261202131930-6c73b423 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-02T13:19:30.975Z | HASH_OK |
| UAP-EV-20261202131934-604970b6 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-02T13:19:34.006Z | HASH_OK |
| UAP-EV-20261202132003-31ae07b0 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-02T13:20:03.176Z | HASH_OK |
| UAP-EV-20261202132004-f0e5ccb6 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-02T13:20:04.333Z | HASH_OK |
| UAP-EV-20261202132006-fa25b234 | cli_command | uap validate --all | 1 | 2026-12-02T13:20:06.418Z | HASH_OK |
| UAP-EV-20261202133308-1efc4cf3 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-02T13:33:08.008Z | HASH_OK |
| UAP-EV-20261202133310-3c4626a9 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-02T13:33:10.037Z | HASH_OK |
| UAP-EV-20261202133312-02554e29 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-02T13:33:12.499Z | HASH_OK |
| UAP-EV-20261202133813-9baa6ec0 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-02T13:38:13.486Z | HASH_OK |
| UAP-EV-20261202133817-fd24796e | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-02T13:38:17.324Z | HASH_OK |
| UAP-EV-20261202133825-3eef958c | cli_command | uap validate --all | 1 | 2026-12-02T13:38:25.475Z | HASH_OK |
| UAP-EV-20261202142818-b80251ed | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-02T14:28:18.228Z | HASH_OK |
| UAP-EV-20261202143016-97ac7176 | real_code_repair_result | — | 0 | 2026-12-02T14:30:16.609Z | HASH_OK |
| UAP-EV-20261202143504-771b884d | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-02T14:35:04.081Z | HASH_OK |
| UAP-EV-20261202143623-1f6d66f1 | capability_card | uap verify-payment (go test ./service/paymentsandbox/ -run Test -count=1 -json) | 0 | 2026-12-02T14:36:23.510Z | HASH_OK |
| UAP-EV-20261202143717-e8c772f3 | capability_card | uap verify-security (business negative tests + gitleaks) | 1 | 2026-12-02T14:37:17.506Z | HASH_OK |
| UAP-EV-20261202143812-7257384f | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-12-02T14:38:12.889Z | HASH_OK |
| UAP-EV-20261202143812-92290068 | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-12-02T14:38:12.903Z | HASH_OK |
| UAP-EV-20261202143817-f3aeeb7b | uap_real_code_repair_e2e | node .uap/tools/real-repair-e2e.mjs && node .uap/tools/independent-regression-e2e.mjs /var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uap-rrepair-AaG551 60000 | 0 | 2026-12-02T14:38:17.296Z | HASH_OK |
| UAP-EV-20261202143822-473c2ed1 | cli_command | uap report --final | 0 | 2026-12-02T14:38:22.144Z | HASH_OK |
| UAP-EV-20261202143833-94940a50 | cli_command | uap status --json | 0 | 2026-12-02T14:38:33.785Z | HASH_OK |
| UAP-EV-20261202144133-fc502ad9 | runtime_start | uap doctor | 0 | 2026-12-02T14:41:33.410Z | HASH_OK |
| UAP-EV-20261202144219-507a1f96 | real_code_repair_result | — | 0 | 2026-12-02T14:42:19.490Z | HASH_OK |
| UAP-EV-20261202144219-8f3d6c68 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-02T14:42:19.467Z | HASH_OK |
| UAP-EV-20261202144219-d507aba0 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-02T14:42:19.478Z | HASH_OK |
| UAP-EV-20261202144603-e73a3a38 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T14:46:03.393Z | HASH_OK |
| UAP-EV-20261202144639-080313ac | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-02T14:46:39.397Z | HASH_OK |
| UAP-EV-20261202144639-1c51a51c | cli_command | uap test --all | 0 | 2026-12-02T14:46:39.450Z | HASH_OK |
| UAP-EV-20261202144716-68d06d9a | cli_command | uap build | 1 | 2026-12-02T14:47:16.001Z | HASH_OK |
| UAP-EV-20261202145258-363b8588 | cli_command | uap build | 1 | 2026-12-02T14:52:58.265Z | HASH_OK |
| UAP-EV-20261202182443-1efec79a | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-02T18:24:43.884Z | HASH_OK |
| UAP-EV-20261202182445-a468ead5 | validator_result | uap validate development.coding_compliance | 1 | 2026-12-02T18:24:45.929Z | HASH_OK |
| UAP-EV-20261202182446-1a8944e1 | validator_result | uap validate development.review_integrity | 0 | 2026-12-02T18:24:46.654Z | HASH_OK |
| UAP-EV-20261202182457-8923b2ae | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-02T18:24:57.886Z | HASH_OK |
| UAP-EV-20261202182457-92db5fb3 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-02T18:24:57.317Z | HASH_OK |
| UAP-EV-20261202182458-121ae976 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-02T18:24:58.566Z | HASH_OK |
| UAP-EV-20261202182503-28be651c | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-02T18:25:03.049Z | HASH_OK |
| UAP-EV-20261202182504-776578a4 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-02T18:25:04.609Z | HASH_OK |
| UAP-EV-20261202182505-c4b3a802 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-02T18:25:05.179Z | HASH_OK |
| UAP-EV-20261202182632-3af300cd | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-02T18:26:32.253Z | HASH_OK |
| UAP-EV-20261202182633-0db86a07 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-02T18:26:33.693Z | HASH_OK |
| UAP-EV-20261202182634-cf69e85d | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-02T18:26:34.167Z | HASH_OK |
| UAP-EV-20261202182647-12de16b2 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-02T18:26:47.535Z | HASH_OK |
| UAP-EV-20261202182648-701caa9f | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-02T18:26:48.005Z | HASH_OK |
| UAP-EV-20261202182648-d7902eaa | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-02T18:26:48.515Z | HASH_OK |
| UAP-EV-20261202182700-6bfcfb39 | validator_result | uap validate security.git_submission_integrity | 1 | 2026-12-02T18:27:00.955Z | HASH_OK |
| UAP-EV-20261202182702-c76c21f0 | cli_command | uap validate --all | 1 | 2026-12-02T18:27:02.691Z | HASH_OK |
| UAP-EV-20261202182753-b14893ff | task_result | uap task run UAP-TASK-HEALTH-20261202182747-1d4e8778 | 0 | 2026-12-02T18:27:53.608Z | HASH_OK |
| UAP-EV-20261202182806-cd0e1211 | task_step | step:probe.step1 | 0 | 2026-12-02T18:28:06.675Z | HASH_OK |
| UAP-EV-20261202182811-ee7d09ef | recovery | uap task resume UAP-TASK-INTERRUPT-20261202182802-4549b034 | 0 | 2026-12-02T18:28:11.183Z | HASH_OK |
| UAP-EV-20261202182834-10672520 | health_probe | evidence-engine.health() | 0 | 2026-12-02T18:28:34.148Z | HASH_OK |
| UAP-EV-20261202182909-9db98105 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202182839-777f5ee0 | 0 | 2026-12-02T18:29:09.377Z | HASH_OK |
| UAP-EV-20261202182915-96da2a1d | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-02T18:29:15.857Z | HASH_OK |
| UAP-EV-20261202182923-617b8ac7 | task_result | uap task run UAP-TASK-TEST-20261202182911-97617800 | 0 | 2026-12-02T18:29:23.175Z | HASH_OK |
| UAP-EV-20261202183037-59f09164 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-02T18:30:37.254Z | HASH_OK |
| UAP-EV-20261202183038-749b1ef7 | task_step | step:test_failure_recovery | 0 | 2026-12-02T18:30:38.938Z | HASH_OK |
| UAP-EV-20261202183042-ff894fac | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-02T18:30:42.800Z | HASH_OK |
| UAP-EV-20261202183044-d8259cc6 | task_step | step:verify_reconciliation | 0 | 2026-12-02T18:30:44.450Z | HASH_OK |
| UAP-EV-20261202183104-0dfddc75 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-12-02T18:31:04.752Z | HASH_OK |
| UAP-EV-20261202183139-09bfd52c | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-02T18:31:39.307Z | HASH_OK |
| UAP-EV-20261202183140-f4de6cc3 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-02T18:31:40.617Z | HASH_OK |
| UAP-EV-20261202183142-82bafa73 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-02T18:31:42.298Z | HASH_OK |
| UAP-EV-20261202183212-0b7d1e14 | validator_result | uap validate security.git_submission_integrity | 1 | 2026-12-02T18:32:12.340Z | HASH_OK |
| UAP-EV-20261202183215-081277e2 | cli_command | uap validate --all | 1 | 2026-12-02T18:32:15.682Z | HASH_OK |
| UAP-EV-20261202183311-aac3ab02 | task_step | step:__health_step__ | 0 | 2026-12-02T18:33:11.033Z | HASH_OK |
| UAP-EV-20261202183314-ccc0d2a5 | task_result | uap task run UAP-TASK-HEALTH-20261202183310-e5c02cac | 0 | 2026-12-02T18:33:14.444Z | HASH_OK |
| UAP-EV-20261202183320-6ff4f7cc | recovery | uap task resume UAP-TASK-INTERRUPT-20261202183317-af1bd5cd | 0 | 2026-12-02T18:33:20.212Z | HASH_OK |
| UAP-EV-20261202183324-50091c9b | task_result | uap task run UAP-TASK-INTERRUPT-20261202183317-af1bd5cd | 0 | 2026-12-02T18:33:24.841Z | HASH_OK |
| UAP-EV-20261202183327-88094ca5 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202183317-af1bd5cd | 0 | 2026-12-02T18:33:27.158Z | HASH_OK |
| UAP-EV-20261202183327-f8a5fc63 | health_probe | evidence-engine.health() | 0 | 2026-12-02T18:33:27.834Z | HASH_OK |
| UAP-EV-20261202183329-66b64ea5 | runtime_start | uap doctor | 0 | 2026-12-02T18:33:29.413Z | HASH_OK |
| UAP-EV-20261202183333-bedb9f81 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202183330-9a5dc9c3 | 0 | 2026-12-02T18:33:33.480Z | HASH_OK |
| UAP-EV-20261202183334-75c67d55 | task_step | step:probe.step2 | 0 | 2026-12-02T18:33:34.979Z | HASH_OK |
| UAP-EV-20261202183335-f1c0b00d | task_step | step:probe.step3 | 0 | 2026-12-02T18:33:35.959Z | HASH_OK |
| UAP-EV-20261202183337-27ed9c55 | task_result | uap task run UAP-TASK-INTERRUPT-20261202183330-9a5dc9c3 | 0 | 2026-12-02T18:33:37.674Z | HASH_OK |
| UAP-EV-20261202183338-558512ab | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202183330-9a5dc9c3 | 0 | 2026-12-02T18:33:38.977Z | HASH_OK |
| UAP-EV-20261202183339-dc38087b | cli_command | uap doctor | 0 | 2026-12-02T18:33:39.968Z | HASH_OK |
| UAP-EV-20261202183432-0a3aec4e | task_step | step:__health_step__ | 0 | 2026-12-02T18:34:32.634Z | HASH_OK |
| UAP-EV-20261202183436-499e33bd | task_result | uap task run UAP-TASK-HEALTH-20261202183431-9d4403c9 | 0 | 2026-12-02T18:34:36.317Z | HASH_OK |
| UAP-EV-20261202183440-283dbe11 | task_step | step:probe.step1 | 0 | 2026-12-02T18:34:40.362Z | HASH_OK |
| UAP-EV-20261202183443-57a14d16 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202183439-427b2779 | 0 | 2026-12-02T18:34:43.359Z | HASH_OK |
| UAP-EV-20261202183445-2cba1ac1 | task_step | step:probe.step2 | 0 | 2026-12-02T18:34:45.496Z | HASH_OK |
| UAP-EV-20261202183447-b77fa125 | task_step | step:probe.step3 | 0 | 2026-12-02T18:34:47.306Z | HASH_OK |
| UAP-EV-20261202183450-d5b84213 | task_result | uap task run UAP-TASK-INTERRUPT-20261202183439-427b2779 | 0 | 2026-12-02T18:34:50.133Z | HASH_OK |
| UAP-EV-20261202183453-08597628 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202183439-427b2779 | 0 | 2026-12-02T18:34:53.028Z | HASH_OK |
| UAP-EV-20261202183454-8e24bfd3 | health_probe | evidence-engine.health() | 0 | 2026-12-02T18:34:54.511Z | HASH_OK |
| UAP-EV-20261202183459-b2c54c76 | task_step | step:probe.step1 | 0 | 2026-12-02T18:34:59.144Z | HASH_OK |
| UAP-EV-20261202183502-d36771bc | recovery | uap task resume UAP-TASK-INTERRUPT-20261202183457-9602024f | 0 | 2026-12-02T18:35:02.128Z | HASH_OK |
| UAP-EV-20261202183504-f41f51e5 | task_step | step:probe.step2 | 0 | 2026-12-02T18:35:04.390Z | HASH_OK |
| UAP-EV-20261202183507-e83c23b7 | task_step | step:probe.step3 | 0 | 2026-12-02T18:35:07.601Z | HASH_OK |
| UAP-EV-20261202183510-100a886c | task_result | uap task run UAP-TASK-INTERRUPT-20261202183457-9602024f | 0 | 2026-12-02T18:35:10.220Z | HASH_OK |
| UAP-EV-20261202183512-cbda23b7 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202183457-9602024f | 0 | 2026-12-02T18:35:12.465Z | HASH_OK |
| UAP-EV-20261202183514-d0579f14 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-02T18:35:14.890Z | HASH_OK |
| UAP-EV-20261202183517-0df2a224 | task_result | uap task run UAP-TASK-TEST-20261202183513-f7aa20c0 | 0 | 2026-12-02T18:35:17.856Z | HASH_OK |
| UAP-EV-20261202183521-335b5782 | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-02T18:35:21.799Z | HASH_OK |
| UAP-EV-20261202183524-8345e7eb | task_result | uap task run UAP-TASK-TEST-20261202183520-0ef0f5be | 1 | 2026-12-02T18:35:24.845Z | HASH_OK |
| UAP-EV-TEST-20261202183527-31678799 | uap_tester_probe | uap test | 0 | 2026-12-02T18:35:27.598Z | HASH_OK |
| UAP-EV-20261202183530-ee2ff878 | workflow_step | workflow:validate_environment | 0 | 2026-12-02T18:35:30.808Z | HASH_OK |
| UAP-EV-20261202183533-2d261f58 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-02T18:35:33.365Z | HASH_OK |
| UAP-EV-20261202183534-737e1adb | task_step | step:inspect_payment_state_machine | 0 | 2026-12-02T18:35:34.742Z | HASH_OK |
| UAP-EV-20261202183536-c1d4ef69 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-02T18:35:36.423Z | HASH_OK |
| UAP-EV-20261202183537-ca907c62 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-02T18:35:37.626Z | HASH_OK |
| UAP-EV-20261202183539-c636fd3c | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-02T18:35:39.247Z | HASH_OK |
| UAP-EV-20261202183540-a7974243 | task_step | step:inspect_balance_ledger | 0 | 2026-12-02T18:35:40.512Z | HASH_OK |
| UAP-EV-20261202183542-00ae7248 | workflow_step | workflow:test_idempotency | 0 | 2026-12-02T18:35:42.367Z | HASH_OK |
| UAP-EV-20261202183543-3fcfb682 | task_step | step:test_idempotency | 0 | 2026-12-02T18:35:43.571Z | HASH_OK |
| UAP-EV-20261202183545-6bc4a843 | workflow_step | workflow:test_concurrency | 0 | 2026-12-02T18:35:45.337Z | HASH_OK |
| UAP-EV-20261202183546-473db098 | task_step | step:test_concurrency | 0 | 2026-12-02T18:35:46.567Z | HASH_OK |
| UAP-EV-20261202183548-c7966733 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-02T18:35:48.110Z | HASH_OK |
| UAP-EV-20261202183549-86734888 | task_step | step:test_duplicate_notifications | 0 | 2026-12-02T18:35:49.293Z | HASH_OK |
| UAP-EV-20261202183551-de18bdde | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-02T18:35:51.711Z | HASH_OK |
| UAP-EV-20261202183552-81d317a4 | task_step | step:test_failure_recovery | 0 | 2026-12-02T18:35:52.907Z | HASH_OK |
| UAP-EV-20261202183554-b0b97156 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-02T18:35:54.470Z | HASH_OK |
| UAP-EV-20261202183556-e284627b | task_step | step:verify_reconciliation | 0 | 2026-12-02T18:35:56.549Z | HASH_OK |
| UAP-EV-20261202183559-6cf5cacd | task_result | uap task run UAP-TASK-20261202183532-ea991568 | 0 | 2026-12-02T18:35:59.005Z | HASH_OK |
| UAP-EV-20261202183609-de74aa6d | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-02T18:36:09.542Z | HASH_OK |
| UAP-EV-20261202183611-701b48fa | cli_command | uap validate security.git_submission_integrity | 0 | 2026-12-02T18:36:11.756Z | HASH_OK |
| UAP-EV-20261202183748-ef34da96 | cli_command | uap hygiene | 1 | 2026-12-02T18:37:48.322Z | HASH_OK |
| UAP-EV-20261202185131-2d6d47ab | task_step | step:__health_step__ | 0 | 2026-12-02T18:51:31.411Z | HASH_OK |
| UAP-EV-20261202185133-7bee9a53 | cli_command | uap parallel health --json | 0 | 2026-12-02T18:51:33.268Z | HASH_OK |
| UAP-EV-20261202185134-7fd3b93f | task_result | uap task run UAP-TASK-HEALTH-20261202185130-bf6eb972 | 0 | 2026-12-02T18:51:34.516Z | HASH_OK |
| UAP-EV-20261202185138-d173456a | task_step | step:probe.step1 | 0 | 2026-12-02T18:51:38.108Z | HASH_OK |
| UAP-EV-20261202185140-9c2e8e19 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202185137-79f073bd | 0 | 2026-12-02T18:51:40.964Z | HASH_OK |
| UAP-EV-20261202185142-9408345f | cli_command | uap parallel session create ai-test-alpha --client=test --window=w1 | 1 | 2026-12-02T18:51:42.720Z | HASH_OK |
| UAP-EV-20261202185143-d18c9434 | task_step | step:probe.step2 | 0 | 2026-12-02T18:51:43.051Z | HASH_OK |
| UAP-EV-20261202185144-d77d2a7e | task_step | step:probe.step3 | 0 | 2026-12-02T18:51:44.846Z | HASH_OK |
| UAP-EV-20261202185145-450b3923 | cli_command | uap parallel session create ai-test-beta --client=test --window=w2 | 1 | 2026-12-02T18:51:45.791Z | HASH_OK |
| UAP-EV-20261202185147-5809035f | task_result | uap task run UAP-TASK-INTERRUPT-20261202185137-79f073bd | 0 | 2026-12-02T18:51:47.299Z | HASH_OK |
| UAP-EV-20261202185149-28303b5d | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202185137-79f073bd | 0 | 2026-12-02T18:51:49.433Z | HASH_OK |
| UAP-EV-20261202185151-fcc8a3d9 | health_probe | evidence-engine.health() | 0 | 2026-12-02T18:51:51.569Z | HASH_OK |
| UAP-EV-20261202185153-6dd4e8df | runtime_start | uap doctor | 0 | 2026-12-02T18:51:53.726Z | HASH_OK |
| UAP-EV-20261202185155-bb24b9db | task_step | step:probe.step1 | 0 | 2026-12-02T18:51:55.822Z | HASH_OK |
| UAP-EV-20261202185157-2b533ba7 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202185155-c897d6c8 | 0 | 2026-12-02T18:51:57.804Z | HASH_OK |
| UAP-EV-20261202185200-ea50e7c6 | task_step | step:probe.step2 | 0 | 2026-12-02T18:52:00.446Z | HASH_OK |
| UAP-EV-20261202185201-54c2a825 | task_step | step:probe.step3 | 0 | 2026-12-02T18:52:01.907Z | HASH_OK |
| UAP-EV-20261202185204-a379614c | task_result | uap task run UAP-TASK-INTERRUPT-20261202185155-c897d6c8 | 0 | 2026-12-02T18:52:04.481Z | HASH_OK |
| UAP-EV-20261202185206-2abfdac3 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202185155-c897d6c8 | 0 | 2026-12-02T18:52:06.317Z | HASH_OK |
| UAP-EV-20261202185208-7a39051e | cli_command | uap doctor | 0 | 2026-12-02T18:52:08.203Z | HASH_OK |
| UAP-EV-20261202185211-bae21000 | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-02T18:52:11.607Z | HASH_OK |
| UAP-EV-20261202185213-12c71689 | cli_command | uap validate security.git_submission_integrity | 0 | 2026-12-02T18:52:13.640Z | HASH_OK |
| UAP-EV-20261202185214-d036fff4 | cli_command | uap parallel session create ai-test-alpha --client=test --window=w1 --json | 0 | 2026-12-02T18:52:14.735Z | HASH_OK |
| UAP-EV-20261202185222-ba515cc8 | cli_command | uap parallel session create ai-test-beta --client=test --window=w2 --json | 0 | 2026-12-02T18:52:22.319Z | HASH_OK |
| UAP-EV-20261202185345-f34581d2 | cli_command | uap status | 0 | 2026-12-02T18:53:45.188Z | HASH_OK |
| UAP-EV-20261202185353-25007507 | cli_command | uap hygiene | 0 | 2026-12-02T18:53:53.097Z | HASH_OK |
| UAP-EV-20261202185529-ac376a91 | cli_command | uap report | 0 | 2026-12-02T18:55:29.102Z | HASH_OK |
| UAP-EV-20261202185543-d2a3a05f | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-02T18:55:43.099Z | HASH_OK |
| UAP-EV-20261202185545-c2d5ad3d | validator_result | uap validate core.execution_integrity | 0 | 2026-12-02T18:55:45.145Z | HASH_OK |
| UAP-EV-20261202185546-e8f513fd | validator_result | uap validate security.permission_boundary | 0 | 2026-12-02T18:55:46.965Z | HASH_OK |
| UAP-EV-20261202185549-59945665 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-02T18:55:49.368Z | HASH_OK |
| UAP-EV-20261202185551-2fb4e5b2 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-02T18:55:51.157Z | HASH_OK |
| UAP-EV-20261202185553-bc31fdf9 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-02T18:55:53.121Z | HASH_OK |
| UAP-EV-20261202185554-f9bcbca1 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-02T18:55:54.901Z | HASH_OK |
| UAP-EV-20261202185556-ad274ff4 | validator_result | uap validate architecture.consistency | 0 | 2026-12-02T18:55:56.726Z | HASH_OK |
| UAP-EV-20261202185558-019ea2ca | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-02T18:55:58.406Z | HASH_OK |
| UAP-EV-20261202185600-31814851 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-02T18:56:00.107Z | HASH_OK |
| UAP-EV-20261202185601-b267c57d | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-02T18:56:01.673Z | HASH_OK |
| UAP-EV-20261202185603-fe0a8aa9 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-02T18:56:03.442Z | HASH_OK |
| UAP-EV-20261202185605-8a68c343 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-02T18:56:05.025Z | HASH_OK |
| UAP-EV-20261202185606-d4bc6d5b | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-02T18:56:06.827Z | HASH_OK |
| UAP-EV-20261202185610-65b8b91a | validator_result | uap validate development.coding_compliance | 0 | 2026-12-02T18:56:10.849Z | HASH_OK |
| UAP-EV-20261202185612-91f5aacb | validator_result | uap validate development.review_integrity | 0 | 2026-12-02T18:56:12.537Z | HASH_OK |
| UAP-EV-20261202185622-f18695a0 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-02T18:56:22.245Z | HASH_OK |
| UAP-EV-20261202185623-21d76e64 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-02T18:56:23.934Z | HASH_OK |
| UAP-EV-20261202185625-7c238eae | validator_result | uap validate quality.test_integrity | 0 | 2026-12-02T18:56:25.500Z | HASH_OK |
| UAP-EV-20261202185627-71d2d5e8 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-02T18:56:27.121Z | HASH_OK |
| UAP-EV-20261202185629-d9057e59 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-02T18:56:29.597Z | HASH_OK |
| UAP-EV-20261202185632-3acb6443 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-02T18:56:32.237Z | HASH_OK |
| UAP-EV-20261202185633-309f61a9 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-02T18:56:33.825Z | HASH_OK |
| UAP-EV-20261202185635-ec9c7dd7 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-02T18:56:35.972Z | HASH_OK |
| UAP-EV-20261202185637-1ab157e0 | validator_result | uap validate security.application_integrity | 0 | 2026-12-02T18:56:37.922Z | HASH_OK |
| UAP-EV-20261202185639-edad848d | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-02T18:56:39.598Z | HASH_OK |
| UAP-EV-20261202185641-874693e7 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-02T18:56:41.355Z | HASH_OK |
| UAP-EV-20261202185643-094babfd | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-02T18:56:43.403Z | HASH_OK |
| UAP-EV-20261202185644-6afec2d5 | cli_command | uap parallel session release ai-test-alpha --json | 0 | 2026-12-02T18:56:44.508Z | HASH_OK |
| UAP-EV-20261202185651-972a5e90 | cli_command | uap parallel session release ai-test-beta --json | 0 | 2026-12-02T18:56:51.238Z | HASH_OK |
| UAP-EV-20261202185659-cb078942 | cli_command | uap parallel resources --json | 0 | 2026-12-02T18:56:59.219Z | HASH_OK |
| UAP-EV-20261202185701-e5a0e6c3 | cli_command | uap parallel impact --json | 0 | 2026-12-02T18:57:01.428Z | HASH_OK |
| UAP-EV-20261202185741-e21c8986 | cli_command | uap parallel impact --json | 0 | 2026-12-02T18:57:41.623Z | HASH_OK |
| UAP-EV-20261202185748-168a069e | cli_command | uap parallel impact --json | 0 | 2026-12-02T18:57:48.462Z | HASH_OK |
| UAP-EV-20261202185808-9978a4fd | cli_command | uap parallel impact --json | 0 | 2026-12-02T18:58:08.929Z | HASH_OK |
| UAP-EV-20261202185808-02f6a3cd | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-02T18:58:08.941Z | HASH_OK |
| UAP-EV-20261202185810-71b60799 | cli_command | uap parallel health | 0 | 2026-12-02T18:58:10.919Z | HASH_OK |
| UAP-EV-20261202185811-658cbd77 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-02T18:58:11.211Z | HASH_OK |
| UAP-EV-20261202185812-7b932bdc | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-02T18:58:12.588Z | HASH_OK |
| UAP-EV-20261202185820-cea9b418 | cli_command | uap parallel impact --json | 0 | 2026-12-02T18:58:20.417Z | HASH_OK |
| UAP-EV-20261202185824-6682fcbc | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-02T18:58:24.103Z | HASH_OK |
| UAP-EV-20261202185825-f52fb9dc | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-02T18:58:25.759Z | HASH_OK |
| UAP-EV-20261202185827-b98e2e09 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-02T18:58:27.214Z | HASH_OK |
| UAP-EV-20261202185828-3115adf5 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-02T18:58:28.731Z | HASH_OK |
| UAP-EV-20261202185832-a20aed9b | validator_result | uap validate security.git_submission_integrity | 2 | 2026-12-02T18:58:32.605Z | HASH_OK |
| UAP-EV-20261202185834-fee0733c | cli_command | uap validate --all | 1 | 2026-12-02T18:58:34.505Z | HASH_OK |
| UAP-EV-20261202185846-15ae543f | validator_result | uap validate security.git_submission_integrity | 2 | 2026-12-02T18:58:46.196Z | HASH_OK |
| UAP-EV-20261202185848-d04001a4 | cli_command | uap validate security.git_submission_integrity | 1 | 2026-12-02T18:58:48.837Z | HASH_OK |
| UAP-EV-20261202185914-f79f2571 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-02T18:59:14.828Z | HASH_OK |
| UAP-EV-20261202185916-f524ea34 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-02T18:59:16.941Z | HASH_OK |
| UAP-EV-20261202185918-d0848dd9 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-02T18:59:18.282Z | HASH_OK |
| UAP-EV-20261202185920-0773e403 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-02T18:59:20.784Z | HASH_OK |
| UAP-EV-20261202185922-fe7f15ee | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-02T18:59:22.233Z | HASH_OK |
| UAP-EV-20261202185923-2ad14d8b | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-02T18:59:23.641Z | HASH_OK |
| UAP-EV-20261202185927-9a566642 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-02T18:59:27.378Z | HASH_OK |
| UAP-EV-20261202185929-31421941 | validator_result | uap validate architecture.consistency | 0 | 2026-12-02T18:59:29.484Z | HASH_OK |
| UAP-EV-20261202185931-8883b8d8 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-02T18:59:31.883Z | HASH_OK |
| UAP-EV-20261202185934-02df1e2c | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-02T18:59:34.383Z | HASH_OK |
| UAP-EV-20261202185936-e04fecd5 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-02T18:59:36.231Z | HASH_OK |
| UAP-EV-20261202185938-decf13b6 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-02T18:59:38.401Z | HASH_OK |
| UAP-EV-20261202185940-ce77bb12 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-02T18:59:40.420Z | HASH_OK |
| UAP-EV-20261202185942-fc353699 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-02T18:59:42.554Z | HASH_OK |
| UAP-EV-20261202185946-6e5abc35 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-02T18:59:46.073Z | HASH_OK |
| UAP-EV-20261202185947-35453696 | validator_result | uap validate development.review_integrity | 0 | 2026-12-02T18:59:47.955Z | HASH_OK |
| UAP-EV-20261202190002-c78350e2 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-02T19:00:02.239Z | HASH_OK |
| UAP-EV-20261202190005-778b5c93 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-02T19:00:05.881Z | HASH_OK |
| UAP-EV-20261202190007-9bec9e24 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-02T19:00:07.774Z | HASH_OK |
| UAP-EV-20261202190009-9426a436 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-02T19:00:09.768Z | HASH_OK |
| UAP-EV-20261202190012-4ec5a7fc | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-02T19:00:12.872Z | HASH_OK |
| UAP-EV-20261202190015-86eef97d | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-02T19:00:15.158Z | HASH_OK |
| UAP-EV-20261202190017-14e997c5 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-02T19:00:17.277Z | HASH_OK |
| UAP-EV-20261202190018-1c8d1821 | task_step | step:__health_step__ | 0 | 2026-12-02T19:00:18.391Z | HASH_OK |
| UAP-EV-20261202190020-df6e7d30 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-02T19:00:20.262Z | HASH_OK |
| UAP-EV-20261202190021-43453ee6 | task_result | uap task run UAP-TASK-HEALTH-20261202190018-777dafd6 | 0 | 2026-12-02T19:00:21.018Z | HASH_OK |
| UAP-EV-20261202190023-07e392df | validator_result | uap validate security.application_integrity | 0 | 2026-12-02T19:00:23.504Z | HASH_OK |
| UAP-EV-20261202190024-ea2ef21a | task_step | step:probe.step1 | 0 | 2026-12-02T19:00:24.340Z | HASH_OK |
| UAP-EV-20261202190027-f6ba1aa0 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202190024-e9d0c17a | 0 | 2026-12-02T19:00:27.652Z | HASH_OK |
| UAP-EV-20261202190026-b18c31e6 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-02T19:00:26.257Z | HASH_OK |
| UAP-EV-20261202190030-ed14e3d4 | task_step | step:probe.step2 | 0 | 2026-12-02T19:00:30.488Z | HASH_OK |
| UAP-EV-20261202190031-4706dcb0 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-02T19:00:31.063Z | HASH_OK |
| UAP-EV-20261202190033-54eb3e07 | task_step | step:probe.step3 | 0 | 2026-12-02T19:00:33.148Z | HASH_OK |
| UAP-EV-20261202190034-fe0c516f | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-02T19:00:34.057Z | HASH_OK |
| UAP-EV-20261202190035-10e8216f | task_result | uap task run UAP-TASK-INTERRUPT-20261202190024-e9d0c17a | 0 | 2026-12-02T19:00:35.827Z | HASH_OK |
| UAP-EV-20261202190038-7e459812 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202190024-e9d0c17a | 0 | 2026-12-02T19:00:38.324Z | HASH_OK |
| UAP-EV-20261202190040-5bdb9a26 | health_probe | evidence-engine.health() | 0 | 2026-12-02T19:00:40.810Z | HASH_OK |
| UAP-EV-20261202190046-7bac68ed | task_step | step:probe.step1 | 0 | 2026-12-02T19:00:46.909Z | HASH_OK |
| UAP-EV-20261202190049-db003b46 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202190046-93895839 | 0 | 2026-12-02T19:00:49.031Z | HASH_OK |
| UAP-EV-20261202190052-efa171a9 | task_step | step:probe.step2 | 0 | 2026-12-02T19:00:52.215Z | HASH_OK |
| UAP-EV-20261202190054-be426d4c | task_step | step:probe.step3 | 0 | 2026-12-02T19:00:54.782Z | HASH_OK |
| UAP-EV-20261202190057-53b48a89 | task_result | uap task run UAP-TASK-INTERRUPT-20261202190046-93895839 | 0 | 2026-12-02T19:00:57.058Z | HASH_OK |
| UAP-EV-20261202190100-7869cd39 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202190046-93895839 | 0 | 2026-12-02T19:01:00.702Z | HASH_OK |
| UAP-EV-20261202190102-b545190f | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-02T19:01:02.759Z | HASH_OK |
| UAP-EV-20261202190104-eb49f76b | task_result | uap task run UAP-TASK-TEST-20261202190102-90c4b4eb | 0 | 2026-12-02T19:01:04.707Z | HASH_OK |
| UAP-EV-20261202190105-09d07ff2 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-02T19:01:05.984Z | HASH_OK |
| UAP-EV-20261202190106-81dc19fc | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-02T19:01:06.802Z | HASH_OK |
| UAP-EV-20261202190108-415d3055 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-02T19:01:08.396Z | HASH_OK |
| UAP-EV-20261202190111-2d9021a1 | task_result | uap task run UAP-TASK-TEST-20261202190106-bbff0bcb | 1 | 2026-12-02T19:01:11.340Z | HASH_OK |
| UAP-EV-20261202190113-66537775 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-02T19:01:13.557Z | HASH_OK |
| UAP-EV-TEST-20261202190114-5d80a0e6 | uap_tester_probe | uap test | 0 | 2026-12-02T19:01:14.481Z | HASH_OK |
| UAP-EV-20261202190116-715efe6d | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-02T19:01:16.065Z | HASH_OK |
| UAP-EV-20261202190117-0894b3bc | workflow_step | workflow:validate_environment | 0 | 2026-12-02T19:01:17.783Z | HASH_OK |
| UAP-EV-20261202190118-ed410579 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-02T19:01:18.435Z | HASH_OK |
| UAP-EV-20261202190119-d5c0beac | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-02T19:01:19.881Z | HASH_OK |
| UAP-EV-20261202190120-e9473566 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-02T19:01:20.487Z | HASH_OK |
| UAP-EV-20261202190121-26f86103 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-02T19:01:21.828Z | HASH_OK |
| UAP-EV-20261202190122-50e63070 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-02T19:01:22.449Z | HASH_OK |
| UAP-EV-20261202190122-e86bffd7 | cli_command | uap build | 0 | 2026-12-02T19:01:22.699Z | HASH_OK |
| UAP-EV-20261202190123-90befcf4 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-02T19:01:23.795Z | HASH_OK |
| UAP-EV-20261202190124-3a055176 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-02T19:01:24.387Z | HASH_OK |
| UAP-EV-20261202190125-d832c244 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-02T19:01:25.783Z | HASH_OK |
| UAP-EV-20261202190126-373ecc2b | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-02T19:01:26.333Z | HASH_OK |
| UAP-EV-20261202190127-bbcb071b | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-02T19:01:27.735Z | HASH_OK |
| UAP-EV-20261202190128-bfb6abce | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-02T19:01:28.360Z | HASH_OK |
| UAP-EV-20261202190129-669a4f8b | task_step | step:inspect_balance_ledger | 0 | 2026-12-02T19:01:29.681Z | HASH_OK |
| UAP-EV-20261202190131-7d0531d3 | workflow_step | workflow:test_idempotency | 0 | 2026-12-02T19:01:31.615Z | HASH_OK |
| UAP-EV-TEST-DUP-20261202190131-8d8a4dc2 | uap_tester_probe | — | 0 | 2026-12-02T19:01:31.745Z | HASH_OK |
| UAP-EV-20261202190133-bf59d3ce | task_step | step:test_idempotency | 0 | 2026-12-02T19:01:33.630Z | HASH_OK |
| UAP-EV-20261202190135-27e93b31 | workflow_step | workflow:test_concurrency | 0 | 2026-12-02T19:01:35.715Z | HASH_OK |
| UAP-EV-20261202190137-994d0864 | task_step | step:test_concurrency | 0 | 2026-12-02T19:01:37.679Z | HASH_OK |
| UAP-EV-20261202190139-3c6edbfa | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-02T19:01:39.541Z | HASH_OK |
| UAP-EV-20261202190139-5ef467c8 | cli_command | uap status | 0 | 2026-12-02T19:01:39.680Z | HASH_OK |
| UAP-EV-20261202190141-99ea40e1 | task_step | step:test_duplicate_notifications | 0 | 2026-12-02T19:01:41.614Z | HASH_OK |
| UAP-EV-20261202190141-69173de3 | cli_command | uap status | 0 | 2026-12-02T19:01:41.707Z | HASH_OK |
| UAP-EV-20261202190143-16f3d673 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-02T19:01:43.801Z | HASH_OK |
| UAP-EV-20261202190143-979a4b4b | cli_command | uap status | 0 | 2026-12-02T19:01:43.853Z | HASH_OK |
| UAP-EV-20261202190146-caa87b25 | task_step | step:test_failure_recovery | 0 | 2026-12-02T19:01:46.023Z | HASH_OK |
| UAP-EV-20261202190147-a3cfdd35 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-02T19:01:47.981Z | HASH_OK |
| UAP-EV-20261202190150-eb895320 | task_step | step:verify_reconciliation | 0 | 2026-12-02T19:01:50.269Z | HASH_OK |
| UAP-EV-20261202190152-cfe3c4a0 | task_result | uap task run UAP-TASK-20261202190119-a1f11b27 | 0 | 2026-12-02T19:01:52.212Z | HASH_OK |
| UAP-EV-20261202190155-95bdd67e | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-12-02T19:01:55.140Z | HASH_OK |
| UAP-EV-20261202190158-af9aab63 | cli_command | uap test | 0 | 2026-12-02T19:01:58.190Z | HASH_OK |
| UAP-EV-20261202190200-4b639fd9 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-02T19:02:00.328Z | HASH_OK |
| UAP-EV-20261202190202-c95a15c3 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-02T19:02:02.344Z | HASH_OK |
| UAP-EV-20261202190204-279031af | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-02T19:02:04.136Z | HASH_OK |
| UAP-EV-20261202190204-5a384916 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-02T19:02:04.180Z | HASH_OK |
| UAP-EV-20261202190206-071da214 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-02T19:02:06.021Z | HASH_OK |
| UAP-EV-20261202190206-3e632503 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-02T19:02:06.076Z | HASH_OK |
| UAP-EV-20261202190207-e6881088 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-02T19:02:07.708Z | HASH_OK |
| UAP-EV-20261202190207-20a67a2e | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-02T19:02:07.766Z | HASH_OK |
| UAP-EV-20261202190209-73e6b654 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-02T19:02:09.310Z | HASH_OK |
| UAP-EV-20261202190210-92163e54 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-02T19:02:10.836Z | HASH_OK |
| UAP-EV-20261202190212-15f46ad4 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-02T19:02:12.423Z | HASH_OK |
| UAP-EV-20261202190213-fe2c1aca | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-02T19:02:13.986Z | HASH_OK |
| UAP-EV-20261202190215-9226751b | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-02T19:02:15.559Z | HASH_OK |
| UAP-EV-TEST-DUP-20261202190218-5e942cd4 | uap_tester_probe | — | 0 | 2026-12-02T19:02:18.262Z | HASH_OK |
| UAP-EV-20261202190219-9b0d0028 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-02T19:02:19.603Z | HASH_OK |
| UAP-EV-20261202190221-1a4d98e0 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-02T19:02:21.437Z | HASH_OK |
| UAP-EV-20261202190222-46b50fd5 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-02T19:02:22.998Z | HASH_OK |
| UAP-EV-20261202190224-66020cc6 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-02T19:02:24.673Z | HASH_OK |
| UAP-EV-20261202190225-cf1bf2a5 | cli_command | uap status | 0 | 2026-12-02T19:02:25.071Z | HASH_OK |
| UAP-EV-20261202190226-f5f76ae9 | cli_command | uap status | 0 | 2026-12-02T19:02:26.595Z | HASH_OK |
| UAP-EV-20261202190228-16e2a986 | cli_command | uap status | 0 | 2026-12-02T19:02:28.093Z | HASH_OK |
| UAP-EV-20261202190228-686767c5 | validator_result | uap validate security.git_submission_integrity | 2 | 2026-12-02T19:02:28.315Z | HASH_OK |
| UAP-EV-20261202190230-404875e1 | cli_command | uap validate --all | 1 | 2026-12-02T19:02:30.228Z | HASH_OK |
| UAP-EV-20261202190237-a68687b9 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-02T19:02:37.735Z | HASH_OK |
| UAP-EV-20261202190239-a94828ac | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-02T19:02:39.140Z | HASH_OK |
| UAP-EV-20261202190240-cb985117 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-02T19:02:40.489Z | HASH_OK |
| UAP-EV-20261202190241-ff42a62d | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-02T19:02:41.821Z | HASH_OK |
| UAP-EV-20261202190243-518c16eb | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-02T19:02:43.173Z | HASH_OK |
| UAP-EV-20261202190244-3a45b93d | validator_result | uap validate security.git_submission_integrity | 2 | 2026-12-02T19:02:44.279Z | HASH_OK |
| UAP-EV-20261202190244-c231b1cd | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-02T19:02:44.525Z | HASH_OK |
| UAP-EV-20261202190246-0c86479d | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-02T19:02:46.007Z | HASH_OK |
| UAP-EV-20261202190246-76fb3c14 | cli_command | uap validate security.git_submission_integrity --json | 1 | 2026-12-02T19:02:46.463Z | HASH_OK |
| UAP-EV-20261202190247-d1b16ef2 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-02T19:02:47.687Z | HASH_OK |
| UAP-EV-20261202190249-780a9380 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-02T19:02:49.030Z | HASH_OK |
| UAP-EV-20261202190250-c50f73d4 | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-02T19:02:50.332Z | HASH_OK |
| UAP-EV-TEST-DUP-20261202190252-62ac9368 | uap_tester_probe | — | 0 | 2026-12-02T19:02:52.665Z | HASH_OK |
| UAP-EV-20261202190258-515c7286 | cli_command | uap status | 0 | 2026-12-02T19:02:58.510Z | HASH_OK |
| UAP-EV-20261202190259-86668c3d | cli_command | uap status | 0 | 2026-12-02T19:02:59.854Z | HASH_OK |
| UAP-EV-20261202190301-b9e44ce4 | cli_command | uap status | 0 | 2026-12-02T19:03:01.199Z | HASH_OK |
| UAP-EV-20261202190308-b3d36af9 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-02T19:03:08.678Z | HASH_OK |
| UAP-EV-20261202190310-a4820bc9 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-02T19:03:10.107Z | HASH_OK |
| UAP-EV-20261202190311-e38a7acd | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-02T19:03:11.411Z | HASH_OK |
| UAP-EV-20261202190312-fd5db696 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-02T19:03:12.736Z | HASH_OK |
| UAP-EV-20261202190314-e6dd1381 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-02T19:03:14.050Z | HASH_OK |
| UAP-EV-20261202190315-04154c08 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-02T19:03:15.370Z | HASH_OK |
| UAP-EV-20261202190316-80cd1b90 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-02T19:03:16.709Z | HASH_OK |
| UAP-EV-20261202190318-2fb91036 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-02T19:03:18.016Z | HASH_OK |
| UAP-EV-20261202190319-82aa494d | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-02T19:03:19.358Z | HASH_OK |
| UAP-EV-20261202190320-57b32c3e | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-02T19:03:20.695Z | HASH_OK |
| UAP-EV-TEST-DUP-20261202190323-abcd2952 | uap_tester_probe | — | 0 | 2026-12-02T19:03:23.245Z | HASH_OK |
| UAP-EV-20261202190329-674e8891 | cli_command | uap status | 0 | 2026-12-02T19:03:29.168Z | HASH_OK |
| UAP-EV-20261202190330-b5b9a4cd | cli_command | uap status | 0 | 2026-12-02T19:03:30.494Z | HASH_OK |
| UAP-EV-20261202190332-29761344 | cli_command | uap status | 0 | 2026-12-02T19:03:32.299Z | HASH_OK |
| UAP-EV-20261202190332-b64d60a6 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-02T19:03:32.785Z | HASH_OK |
| UAP-EV-20261202190334-cf8f3a8e | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-02T19:03:34.332Z | HASH_OK |
| UAP-EV-20261202190335-a9b5f76f | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-02T19:03:35.743Z | HASH_OK |
| UAP-EV-20261202190337-fcbf9288 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-02T19:03:37.174Z | HASH_OK |
| UAP-EV-20261202190337-4ddea662 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-02T19:03:37.985Z | HASH_OK |
| UAP-EV-20261202190338-b11aff10 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-02T19:03:38.850Z | HASH_OK |
| UAP-EV-20261202190339-3e5a0396 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-02T19:03:39.834Z | HASH_OK |
| UAP-EV-20261202190340-bf6dbd2a | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-02T19:03:40.561Z | HASH_OK |
| UAP-EV-20261202190341-e95af236 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-02T19:03:41.505Z | HASH_OK |
| UAP-EV-20261202190342-1d164999 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-02T19:03:42.271Z | HASH_OK |
| UAP-EV-20261202190343-36c5a016 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-02T19:03:43.232Z | HASH_OK |
| UAP-EV-20261202190343-2c92d378 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-02T19:03:43.998Z | HASH_OK |
| UAP-EV-20261202190345-68fbce8f | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-02T19:03:45.228Z | HASH_OK |
| UAP-EV-20261202190345-b5245bc6 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-02T19:03:45.882Z | HASH_OK |
| UAP-EV-20261202190346-bcd3d1d7 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-02T19:03:46.803Z | HASH_OK |
| UAP-EV-20261202190347-88ee18eb | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-02T19:03:47.436Z | HASH_OK |
| UAP-EV-20261202190348-109e7e05 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-02T19:03:48.372Z | HASH_OK |
| UAP-EV-20261202190349-79e6c2f8 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-02T19:03:49.946Z | HASH_OK |
| UAP-EV-TEST-DUP-20261202190350-8380716a | uap_tester_probe | — | 0 | 2026-12-02T19:03:50.250Z | HASH_OK |
| UAP-EV-20261202190351-3e00005c | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-02T19:03:51.520Z | HASH_OK |
| UAP-EV-20261202190353-5241318a | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-02T19:03:53.090Z | HASH_OK |
| UAP-EV-TEST-DUP-20261202190355-dfb5cf51 | uap_tester_probe | — | 0 | 2026-12-02T19:03:55.753Z | HASH_OK |
| UAP-EV-20261202190357-704ec5ac | cli_command | uap status | 0 | 2026-12-02T19:03:57.239Z | HASH_OK |
| UAP-EV-20261202190358-8f939be2 | cli_command | uap status | 0 | 2026-12-02T19:03:58.830Z | HASH_OK |
| UAP-EV-20261202190400-b5b47b76 | cli_command | uap status | 0 | 2026-12-02T19:04:00.429Z | HASH_OK |
| UAP-EV-20261202190402-1d871741 | cli_command | uap status | 0 | 2026-12-02T19:04:02.739Z | HASH_OK |
| UAP-EV-20261202190404-9719641b | cli_command | uap status | 0 | 2026-12-02T19:04:04.690Z | HASH_OK |
| UAP-EV-20261202190406-baf5b592 | cli_command | uap status | 0 | 2026-12-02T19:04:06.243Z | HASH_OK |
| UAP-EV-20261202190448-86060b39 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-02T19:04:48.537Z | HASH_OK |
| UAP-EV-20261202190452-40f9d53c | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-02T19:04:52.394Z | HASH_OK |
| UAP-EV-20261202190454-c9712e32 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-02T19:04:54.511Z | HASH_OK |
| UAP-EV-20261202190456-3c3a4416 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-02T19:04:56.359Z | HASH_OK |
| UAP-EV-20261202190458-0f5a5909 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-02T19:04:58.199Z | HASH_OK |
| UAP-EV-20261202190500-43fdc5c6 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-02T19:05:00.050Z | HASH_OK |
| UAP-EV-20261202190501-bdfbba44 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-02T19:05:01.917Z | HASH_OK |
| UAP-EV-20261202190503-7ae9dc9f | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-02T19:05:03.791Z | HASH_OK |
| UAP-EV-20261202190505-d4341e42 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-02T19:05:05.627Z | HASH_OK |
| UAP-EV-20261202190507-b6e0920d | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-02T19:05:07.467Z | HASH_OK |
| UAP-EV-TEST-DUP-20261202190510-e6b11974 | uap_tester_probe | — | 0 | 2026-12-02T19:05:10.834Z | HASH_OK |
| UAP-EV-20261202190520-1c8ea19d | cli_command | uap status | 0 | 2026-12-02T19:05:20.804Z | HASH_OK |
| UAP-EV-20261202190522-83acadbe | cli_command | uap status | 0 | 2026-12-02T19:05:22.843Z | HASH_OK |
| UAP-EV-20261202190524-d523c678 | cli_command | uap status | 0 | 2026-12-02T19:05:24.642Z | HASH_OK |
| UAP-EV-20261202190536-86148e2e | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-02T19:05:36.584Z | HASH_OK |
| UAP-EV-20261202190538-d9b985c2 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-02T19:05:38.418Z | HASH_OK |
| UAP-EV-20261202190541-b6e0faaf | validator_result | uap validate security.permission_boundary | 0 | 2026-12-02T19:05:41.137Z | HASH_OK |
| UAP-EV-20261202190545-e8f6ec48 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-02T19:05:45.532Z | HASH_OK |
| UAP-EV-20261202190547-6ba49408 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-02T19:05:47.197Z | HASH_OK |
| UAP-EV-20261202190548-53126071 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-02T19:05:48.798Z | HASH_OK |
| UAP-EV-20261202190550-ad65fbc0 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-02T19:05:50.390Z | HASH_OK |
| UAP-EV-20261202190552-bbf385f6 | validator_result | uap validate architecture.consistency | 0 | 2026-12-02T19:05:52.005Z | HASH_OK |
| UAP-EV-20261202190553-906a44f8 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-02T19:05:53.645Z | HASH_OK |
| UAP-EV-20261202190555-d6a80705 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-02T19:05:55.202Z | HASH_OK |
| UAP-EV-20261202190556-6b2c5bc5 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-02T19:05:56.775Z | HASH_OK |
| UAP-EV-20261202190558-f509803e | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-02T19:05:58.580Z | HASH_OK |
| UAP-EV-20261202190600-7957633f | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-02T19:06:00.118Z | HASH_OK |
| UAP-EV-20261202190601-a5a4cf28 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-02T19:06:01.746Z | HASH_OK |
| UAP-EV-20261202190604-b376f1c3 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-02T19:06:04.546Z | HASH_OK |
| UAP-EV-20261202190606-c27c877a | validator_result | uap validate development.review_integrity | 0 | 2026-12-02T19:06:06.174Z | HASH_OK |
| UAP-EV-20261202190606-b679ed3e | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-02T19:06:06.578Z | HASH_OK |
| UAP-EV-20261202190608-5085d735 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-02T19:06:08.142Z | HASH_OK |
| UAP-EV-20261202190609-ea85e0b4 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-02T19:06:09.616Z | HASH_OK |
| UAP-EV-20261202190611-f116727f | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-02T19:06:11.087Z | HASH_OK |
| UAP-EV-20261202190612-a3c2658a | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-02T19:06:12.598Z | HASH_OK |
| UAP-EV-20261202190614-fc1477ab | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-02T19:06:14.081Z | HASH_OK |
| UAP-EV-20261202190614-4770605f | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-02T19:06:14.447Z | HASH_OK |
| UAP-EV-20261202190615-be8e1460 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-02T19:06:15.600Z | HASH_OK |
| UAP-EV-20261202190616-0a9bdef8 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-02T19:06:16.077Z | HASH_OK |
| UAP-EV-20261202190617-042d437f | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-02T19:06:17.101Z | HASH_OK |
| UAP-EV-20261202190617-45433bcd | validator_result | uap validate quality.test_integrity | 0 | 2026-12-02T19:06:17.590Z | HASH_OK |
| UAP-EV-20261202190618-4fcabf74 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-02T19:06:18.589Z | HASH_OK |
| UAP-EV-20261202190619-1adaa15e | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-02T19:06:19.220Z | HASH_OK |
| UAP-EV-20261202190620-ac0c215a | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-02T19:06:20.138Z | HASH_OK |
| UAP-EV-20261202190620-b04f341a | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-02T19:06:20.873Z | HASH_OK |
| UAP-EV-20261202190622-de31428b | validator_result | uap validate security.application_integrity | 0 | 2026-12-02T19:06:22.668Z | HASH_OK |
| UAP-EV-TEST-DUP-20261202190622-66f32c97 | uap_tester_probe | — | 0 | 2026-12-02T19:06:22.779Z | HASH_OK |
| UAP-EV-20261202190624-7ebf2a46 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-02T19:06:24.196Z | HASH_OK |
| UAP-EV-20261202190625-b73ccf3b | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-02T19:06:25.914Z | HASH_OK |
| UAP-EV-20261202190627-4e2375d6 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-02T19:06:27.652Z | HASH_OK |
| UAP-EV-20261202190629-2af27e67 | cli_command | uap status | 0 | 2026-12-02T19:06:29.941Z | HASH_OK |
| UAP-EV-20261202190631-79e1848d | cli_command | uap status | 0 | 2026-12-02T19:06:31.492Z | HASH_OK |
| UAP-EV-20261202190633-9e938547 | cli_command | uap status | 0 | 2026-12-02T19:06:33.048Z | HASH_OK |
| UAP-EV-20261202190751-ba79f2de | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-02T19:07:51.059Z | HASH_OK |
| UAP-EV-20261202190753-55300fea | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-02T19:07:53.720Z | HASH_OK |
| UAP-EV-20261202190755-80bb4d6d | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-02T19:07:55.223Z | HASH_OK |
| UAP-EV-20261202190807-46349cfb | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-02T19:08:07.137Z | HASH_OK |
| UAP-EV-20261202190807-0c2c99a0 | task_step | step:__health_step__ | 0 | 2026-12-02T19:08:07.456Z | HASH_OK |
| UAP-EV-20261202190809-06e7f5aa | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-02T19:08:09.004Z | HASH_OK |
| UAP-EV-20261202190809-47eb2a4a | task_result | uap task run UAP-TASK-HEALTH-20261202190807-1796eaf8 | 0 | 2026-12-02T19:08:09.316Z | HASH_OK |
| UAP-EV-20261202190810-92f0f6a7 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-02T19:08:10.612Z | HASH_OK |
| UAP-EV-20261202190811-7581e659 | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:11.189Z | HASH_OK |
| UAP-EV-20261202190812-378689ec | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-02T19:08:12.301Z | HASH_OK |
| UAP-EV-20261202190812-801d2e71 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202190811-8efa8e8f | 0 | 2026-12-02T19:08:12.900Z | HASH_OK |
| UAP-EV-20261202190814-4c16515c | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-02T19:08:14.134Z | HASH_OK |
| UAP-EV-20261202190814-47114473 | task_step | step:probe.step2 | 0 | 2026-12-02T19:08:14.465Z | HASH_OK |
| UAP-EV-20261202190815-8b37d61a | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-02T19:08:15.668Z | HASH_OK |
| UAP-EV-20261202190815-98d93142 | task_step | step:probe.step3 | 0 | 2026-12-02T19:08:15.997Z | HASH_OK |
| UAP-EV-20261202190817-0a15b166 | task_result | uap task run UAP-TASK-INTERRUPT-20261202190811-8efa8e8f | 0 | 2026-12-02T19:08:17.567Z | HASH_OK |
| UAP-EV-20261202190817-9be0fb80 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-02T19:08:17.804Z | HASH_OK |
| UAP-EV-20261202190819-e4f3bfd1 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202190811-8efa8e8f | 0 | 2026-12-02T19:08:19.087Z | HASH_OK |
| UAP-EV-20261202190820-e53d2d0f | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:20.458Z | HASH_OK |
| UAP-EV-20261202190820-512b752d | health_probe | evidence-engine.health() | 0 | 2026-12-02T19:08:20.658Z | HASH_OK |
| UAP-EV-20261202190822-978763cf | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:22.302Z | HASH_OK |
| UAP-EV-20261202190823-b94e9173 | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:23.031Z | HASH_OK |
| UAP-EV-20261202190824-430bb1b4 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T19:08:24.195Z | HASH_OK |
| UAP-EV-20261202190824-4c60bf78 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202190822-37b3e4ed | 0 | 2026-12-02T19:08:24.709Z | HASH_OK |
| UAP-EV-20261202190826-2c702f4e | task_step | step:probe.step2 | 0 | 2026-12-02T19:08:26.310Z | HASH_OK |
| UAP-EV-20261202190826-dfe3e909 | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:26.952Z | HASH_OK |
| UAP-EV-20261202190827-2d36cd0a | task_step | step:probe.step3 | 0 | 2026-12-02T19:08:27.945Z | HASH_OK |
| UAP-EV-20261202190828-2db6339d | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:28.876Z | HASH_OK |
| UAP-EV-20261202190829-8dddff84 | task_result | uap task run UAP-TASK-INTERRUPT-20261202190822-37b3e4ed | 0 | 2026-12-02T19:08:29.571Z | HASH_OK |
| UAP-EV-20261202190830-63c399fa | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T19:08:30.855Z | HASH_OK |
| UAP-EV-20261202190831-7e536b6a | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202190822-37b3e4ed | 0 | 2026-12-02T19:08:31.177Z | HASH_OK |
| UAP-EV-20261202190832-c65acee1 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-02T19:08:32.809Z | HASH_OK |
| UAP-EV-20261202190833-39d95eee | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:33.564Z | HASH_OK |
| UAP-EV-20261202190834-71fac4d6 | task_result | uap task run UAP-TASK-TEST-20261202190832-b2f5da9d | 0 | 2026-12-02T19:08:34.566Z | HASH_OK |
| UAP-EV-20261202190835-b4dea687 | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:35.538Z | HASH_OK |
| UAP-EV-20261202190836-ef88cb0b | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-02T19:08:36.167Z | HASH_OK |
| UAP-EV-20261202190837-7d20f17d | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T19:08:37.519Z | HASH_OK |
| UAP-EV-20261202190837-fbe3567c | task_result | uap task run UAP-TASK-TEST-20261202190836-4dc4f6e8 | 1 | 2026-12-02T19:08:37.799Z | HASH_OK |
| UAP-EV-TEST-20261202190839-436647d9 | uap_tester_probe | uap test | 0 | 2026-12-02T19:08:39.434Z | HASH_OK |
| UAP-EV-20261202190840-d4311510 | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:40.300Z | HASH_OK |
| UAP-EV-20261202190841-cdd2479c | workflow_step | workflow:validate_environment | 0 | 2026-12-02T19:08:41.720Z | HASH_OK |
| UAP-EV-20261202190842-346fb6d7 | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:42.340Z | HASH_OK |
| UAP-EV-20261202190843-dfcbb622 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-02T19:08:43.542Z | HASH_OK |
| UAP-EV-20261202190844-706fd46b | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T19:08:44.521Z | HASH_OK |
| UAP-EV-20261202190845-008ca6e8 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-02T19:08:45.357Z | HASH_OK |
| UAP-EV-20261202190848-9febcb2c | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-02T19:08:48.045Z | HASH_OK |
| UAP-EV-20261202190848-e1f0f7cb | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:48.471Z | HASH_OK |
| UAP-EV-20261202190849-9f49dce0 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-02T19:08:49.676Z | HASH_OK |
| UAP-EV-20261202190850-d1c68f97 | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:50.411Z | HASH_OK |
| UAP-EV-20261202190851-27ceece3 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-02T19:08:51.242Z | HASH_OK |
| UAP-EV-20261202190852-1008537f | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T19:08:52.362Z | HASH_OK |
| UAP-EV-20261202190852-e1903aea | task_step | step:inspect_balance_ledger | 0 | 2026-12-02T19:08:52.758Z | HASH_OK |
| UAP-EV-20261202190854-0d296b7b | workflow_step | workflow:test_idempotency | 0 | 2026-12-02T19:08:54.244Z | HASH_OK |
| UAP-EV-20261202190854-70afe1fb | task_step | step:__health_step__ | 0 | 2026-12-02T19:08:54.546Z | HASH_OK |
| UAP-EV-20261202190855-64b401bd | task_step | step:test_idempotency | 0 | 2026-12-02T19:08:55.695Z | HASH_OK |
| UAP-EV-20261202190856-4de921c5 | task_result | uap task run UAP-TASK-HEALTH-20261202190854-61c03994 | 0 | 2026-12-02T19:08:56.147Z | HASH_OK |
| UAP-EV-20261202190857-bbd76445 | workflow_step | workflow:test_concurrency | 0 | 2026-12-02T19:08:57.168Z | HASH_OK |
| UAP-EV-20261202190857-2d0454d2 | task_step | step:probe.step1 | 0 | 2026-12-02T19:08:57.904Z | HASH_OK |
| UAP-EV-20261202190858-c9fb29d3 | task_step | step:test_concurrency | 0 | 2026-12-02T19:08:58.623Z | HASH_OK |
| UAP-EV-20261202190859-8e00a721 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202190857-af5cd6e1 | 0 | 2026-12-02T19:08:59.452Z | HASH_OK |
| UAP-EV-20261202190900-ecc13357 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-02T19:09:00.023Z | HASH_OK |
| UAP-EV-20261202190901-a3f70cf3 | task_step | step:test_duplicate_notifications | 0 | 2026-12-02T19:09:01.463Z | HASH_OK |
| UAP-EV-20261202190900-c445d2e8 | task_step | step:probe.step2 | 0 | 2026-12-02T19:09:00.902Z | HASH_OK |
| UAP-EV-20261202190902-edee5cfe | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-02T19:09:02.939Z | HASH_OK |
| UAP-EV-20261202190903-555f93a8 | task_step | step:probe.step3 | 0 | 2026-12-02T19:09:03.196Z | HASH_OK |
| UAP-EV-20261202190904-47c57c51 | task_step | step:test_failure_recovery | 0 | 2026-12-02T19:09:04.355Z | HASH_OK |
| UAP-EV-20261202190904-4ba68ed4 | task_result | uap task run UAP-TASK-INTERRUPT-20261202190857-af5cd6e1 | 0 | 2026-12-02T19:09:04.690Z | HASH_OK |
| UAP-EV-20261202190905-43d18cbd | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-02T19:09:05.819Z | HASH_OK |
| UAP-EV-20261202190906-88a9d2c8 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202190857-af5cd6e1 | 0 | 2026-12-02T19:09:06.238Z | HASH_OK |
| UAP-EV-20261202190907-74efa3f1 | task_step | step:verify_reconciliation | 0 | 2026-12-02T19:09:07.402Z | HASH_OK |
| UAP-EV-20261202190907-d56be158 | health_probe | evidence-engine.health() | 0 | 2026-12-02T19:09:07.895Z | HASH_OK |
| UAP-EV-20261202190909-cf3ea7bb | task_result | uap task run UAP-TASK-20261202190843-0f31b434 | 0 | 2026-12-02T19:09:09.032Z | HASH_OK |
| UAP-EV-20261202190910-9d9f46bc | task_step | step:probe.step1 | 0 | 2026-12-02T19:09:10.292Z | HASH_OK |
| UAP-EV-20261202190911-444f7103 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-12-02T19:09:11.157Z | HASH_OK |
| UAP-EV-20261202190911-52fff060 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202190910-50bee181 | 0 | 2026-12-02T19:09:11.932Z | HASH_OK |
| UAP-EV-20261202190912-2bedfc9e | cli_command | uap test | 0 | 2026-12-02T19:09:12.817Z | HASH_OK |
| UAP-EV-20261202190913-40ff673e | task_step | step:probe.step2 | 0 | 2026-12-02T19:09:13.477Z | HASH_OK |
| UAP-EV-20261202190915-abc9a7d1 | task_step | step:probe.step3 | 0 | 2026-12-02T19:09:15.100Z | HASH_OK |
| UAP-EV-20261202190916-1d3c179d | task_result | uap task run UAP-TASK-INTERRUPT-20261202190910-50bee181 | 0 | 2026-12-02T19:09:16.635Z | HASH_OK |
| UAP-EV-20261202190918-c2b8158c | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202190910-50bee181 | 0 | 2026-12-02T19:09:18.317Z | HASH_OK |
| UAP-EV-20261202190920-2454215f | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-02T19:09:20.149Z | HASH_OK |
| UAP-EV-20261202190921-88e0d4f0 | task_result | uap task run UAP-TASK-TEST-20261202190920-62c59761 | 0 | 2026-12-02T19:09:21.741Z | HASH_OK |
| UAP-EV-20261202190923-68c1baa8 | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-02T19:09:23.355Z | HASH_OK |
| UAP-EV-20261202190925-a3c577ed | task_result | uap task run UAP-TASK-TEST-20261202190923-8f8330ba | 1 | 2026-12-02T19:09:25.419Z | HASH_OK |
| UAP-EV-20261202190926-53269bc6 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-02T19:09:26.450Z | HASH_OK |
| UAP-EV-TEST-20261202190927-a353f1df | uap_tester_probe | uap test | 0 | 2026-12-02T19:09:27.153Z | HASH_OK |
| UAP-EV-20261202190928-29fc32d1 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-02T19:09:28.275Z | HASH_OK |
| UAP-EV-20261202190929-c1e39b41 | workflow_step | workflow:validate_environment | 0 | 2026-12-02T19:09:29.444Z | HASH_OK |
| UAP-EV-20261202190929-32ff4fdc | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-02T19:09:29.945Z | HASH_OK |
| UAP-EV-20261202190931-9f18a0bc | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-02T19:09:31.127Z | HASH_OK |
| UAP-EV-20261202190931-1f95a9da | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-02T19:09:31.643Z | HASH_OK |
| UAP-EV-20261202190932-fc6b0371 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-02T19:09:32.742Z | HASH_OK |
| UAP-EV-20261202190933-6b1e3f62 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-02T19:09:33.321Z | HASH_OK |
| UAP-EV-20261202190934-07fbc7a7 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-02T19:09:34.508Z | HASH_OK |
| UAP-EV-20261202190935-04bce311 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-02T19:09:35.041Z | HASH_OK |
| UAP-EV-20261202190936-2471beec | task_step | step:inspect_refund_state_machine | 0 | 2026-12-02T19:09:36.141Z | HASH_OK |
| UAP-EV-20261202190936-839cfcf5 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-02T19:09:36.668Z | HASH_OK |
| UAP-EV-20261202190937-88dd4bd6 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-02T19:09:37.786Z | HASH_OK |
| UAP-EV-20261202190938-344572d2 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-02T19:09:38.305Z | HASH_OK |
| UAP-EV-20261202190939-aa73571a | task_step | step:inspect_balance_ledger | 0 | 2026-12-02T19:09:39.431Z | HASH_OK |
| UAP-EV-20261202190940-27bca067 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-02T19:09:40.004Z | HASH_OK |
| UAP-EV-20261202190941-0120ffbb | workflow_step | workflow:test_idempotency | 0 | 2026-12-02T19:09:41.142Z | HASH_OK |
| UAP-EV-20261202190941-28d1754b | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-02T19:09:41.693Z | HASH_OK |
| UAP-EV-20261202190942-4a99db39 | task_step | step:test_idempotency | 0 | 2026-12-02T19:09:42.808Z | HASH_OK |
| UAP-EV-20261202190944-c18f125c | workflow_step | workflow:test_concurrency | 0 | 2026-12-02T19:09:44.346Z | HASH_OK |
| UAP-EV-TEST-DUP-20261202190944-0eda5893 | uap_tester_probe | — | 0 | 2026-12-02T19:09:44.549Z | HASH_OK |
| UAP-EV-20261202190945-850a2b46 | task_step | step:test_concurrency | 0 | 2026-12-02T19:09:45.895Z | HASH_OK |
| UAP-EV-20261202190948-b0f743c9 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-02T19:09:48.397Z | HASH_OK |
| UAP-EV-20261202190950-67a57ef5 | task_step | step:test_duplicate_notifications | 0 | 2026-12-02T19:09:50.253Z | HASH_OK |
| UAP-EV-20261202190952-0852f7a2 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-02T19:09:52.419Z | HASH_OK |
| UAP-EV-20261202190954-758608cc | cli_command | uap status | 0 | 2026-12-02T19:09:54.133Z | HASH_OK |
| UAP-EV-20261202190954-d1363a0b | task_step | step:test_failure_recovery | 0 | 2026-12-02T19:09:54.504Z | HASH_OK |
| UAP-EV-20261202190955-d3fb728d | cli_command | uap status | 0 | 2026-12-02T19:09:55.871Z | HASH_OK |
| UAP-EV-20261202190956-a8c63e25 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-02T19:09:56.289Z | HASH_OK |
| UAP-EV-20261202190957-92b449ae | cli_command | uap status | 0 | 2026-12-02T19:09:57.587Z | HASH_OK |
| UAP-EV-20261202190959-1abbf744 | task_step | step:verify_reconciliation | 0 | 2026-12-02T19:09:59.050Z | HASH_OK |
| UAP-EV-20261202191000-31097696 | task_result | uap task run UAP-TASK-20261202190931-43b6ca06 | 0 | 2026-12-02T19:10:00.961Z | HASH_OK |
| UAP-EV-20261202191043-8b37b625 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-12-02T19:10:43.150Z | HASH_OK |
| UAP-EV-20261202191045-5a64b0d5 | cli_command | uap test --all | 1 | 2026-12-02T19:10:45.114Z | HASH_OK |
| UAP-EV-20261202191136-e63128a1 | cli_command | uap parallel session create ai-verify-clean --client=verify --window=clean --json | 0 | 2026-12-02T19:11:36.897Z | HASH_OK |
| UAP-EV-20261202191254-eb7023a0 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-02T19:12:54.848Z | HASH_OK |
| UAP-EV-20261202191301-973e5d4d | validator_result | uap validate core.execution_integrity | 0 | 2026-12-02T19:13:01.705Z | HASH_OK |
| UAP-EV-20261202191307-1deac9e5 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-02T19:13:07.922Z | HASH_OK |
| UAP-EV-20261202191325-1a3f71d3 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-02T19:13:25.870Z | HASH_OK |
| UAP-EV-20261202191331-ec6d2013 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-02T19:13:31.623Z | HASH_OK |
| UAP-EV-20261202191337-77ea67a2 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-02T19:13:37.472Z | HASH_OK |
| UAP-EV-20261202191343-e3bb9436 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-02T19:13:43.149Z | HASH_OK |
| UAP-EV-20261202191349-879939a0 | validator_result | uap validate architecture.consistency | 0 | 2026-12-02T19:13:49.133Z | HASH_OK |
| UAP-EV-20261202191355-b12f8e37 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-02T19:13:55.202Z | HASH_OK |
| UAP-EV-20261202191402-7d81a079 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-02T19:14:02.652Z | HASH_OK |
| UAP-EV-20261202191409-d54fd1d1 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-02T19:14:09.626Z | HASH_OK |
| UAP-EV-20261202191416-d6437f9d | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-02T19:14:16.713Z | HASH_OK |
| UAP-EV-20261202191421-24b53e33 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-02T19:14:21.841Z | HASH_OK |
| UAP-EV-20261202191427-85598f8c | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-02T19:14:27.523Z | HASH_OK |
| UAP-EV-20261202191436-0dc144ca | validator_result | uap validate development.coding_compliance | 0 | 2026-12-02T19:14:36.902Z | HASH_OK |
| UAP-EV-20261202191442-2337060b | validator_result | uap validate development.review_integrity | 0 | 2026-12-02T19:14:42.511Z | HASH_OK |
| UAP-EV-20261202191504-2d1d10f1 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-02T19:15:04.393Z | HASH_OK |
| UAP-EV-20261202191508-dc6bf66d | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-02T19:15:08.228Z | HASH_OK |
| UAP-EV-20261202191512-5964d809 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-02T19:15:12.599Z | HASH_OK |
| UAP-EV-20261202191517-3ea40a50 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-02T19:15:17.587Z | HASH_OK |
| UAP-EV-20261202191522-d3c8ac41 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-02T19:15:22.624Z | HASH_OK |
| UAP-EV-20261202191527-56cae136 | validator_result | uap validate security.application_integrity | 0 | 2026-12-02T19:15:27.385Z | HASH_OK |
| UAP-EV-20261202191531-fbd7d077 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-02T19:15:31.808Z | HASH_OK |
| UAP-EV-20261202191536-bbd4574b | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-02T19:15:36.265Z | HASH_OK |
| UAP-EV-20261202191540-1da01844 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-02T19:15:40.759Z | HASH_OK |
| UAP-EV-20261202191746-191c839d | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-02T19:17:46.645Z | HASH_OK |
| UAP-EV-20261202191752-df8910d3 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-02T19:17:52.150Z | HASH_OK |
| UAP-EV-20261202191757-ff783b7e | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-02T19:17:57.790Z | HASH_OK |
| UAP-EV-20261202191835-7447ea0b | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-02T19:18:35.300Z | HASH_OK |
| UAP-EV-20261202191840-de3b844e | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-02T19:18:40.212Z | HASH_OK |
| UAP-EV-20261202191844-1db24a09 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-02T19:18:44.206Z | HASH_OK |
| UAP-EV-20261202191848-5032ccdf | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-02T19:18:48.239Z | HASH_OK |
| UAP-EV-20261202191852-bea66bd1 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-02T19:18:52.405Z | HASH_OK |
| UAP-EV-20261202191856-62519050 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-02T19:18:56.844Z | HASH_OK |
| UAP-EV-20261202191902-4ac590e0 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-02T19:19:02.259Z | HASH_OK |
| UAP-EV-20261202191904-4dc6d794 | cli_command | uap parallel session status ai-verify-clean --json | 0 | 2026-12-02T19:19:04.250Z | HASH_OK |
| UAP-EV-20261202191909-220d0c51 | task_step | step:probe.step1 | 0 | 2026-12-02T19:19:09.896Z | HASH_OK |
| UAP-EV-20261202191912-b3441a44 | cli_command | uap parallel session release ai-verify-clean --json | 2 | 2026-12-02T19:19:12.047Z | HASH_OK |
| UAP-EV-20261202191914-70ef6532 | task_step | step:probe.step1 | 0 | 2026-12-02T19:19:14.806Z | HASH_OK |
| UAP-EV-20261202191919-e650742b | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T19:19:19.990Z | HASH_OK |
| UAP-EV-20261202191926-51d0dd43 | task_step | step:probe.step1 | 0 | 2026-12-02T19:19:26.512Z | HASH_OK |
| UAP-EV-20261202191930-95554a2c | task_step | step:probe.step1 | 0 | 2026-12-02T19:19:30.652Z | HASH_OK |
| UAP-EV-20261202191934-61e1f8ab | cli_command | uap parallel session release ai-verify-clean --force --json | 0 | 2026-12-02T19:19:34.054Z | HASH_OK |
| UAP-EV-20261202191935-2cdaba6e | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T19:19:35.119Z | HASH_OK |
| UAP-EV-20261202191940-64de2ded | task_step | step:probe.step1 | 0 | 2026-12-02T19:19:40.469Z | HASH_OK |
| UAP-EV-20261202191944-bff7a441 | task_step | step:probe.step1 | 0 | 2026-12-02T19:19:44.502Z | HASH_OK |
| UAP-EV-20261202191950-e9f7c427 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T19:19:50.628Z | HASH_OK |
| UAP-EV-20261202191956-3c450496 | task_step | step:probe.step1 | 0 | 2026-12-02T19:19:56.005Z | HASH_OK |
| UAP-EV-20261202191959-99d629ce | task_step | step:probe.step1 | 0 | 2026-12-02T19:19:59.914Z | HASH_OK |
| UAP-EV-20261202192004-e648827c | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T19:20:04.049Z | HASH_OK |
| UAP-EV-20261202192009-8b91a5ce | task_step | step:probe.step1 | 0 | 2026-12-02T19:20:09.698Z | HASH_OK |
| UAP-EV-20261202192013-eb841251 | task_step | step:probe.step1 | 0 | 2026-12-02T19:20:13.332Z | HASH_OK |
| UAP-EV-20261202192017-5bd7a9c6 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-02T19:20:17.571Z | HASH_OK |
| UAP-EV-20261202192022-5b933cbc | task_step | step:__health_step__ | 0 | 2026-12-02T19:20:22.320Z | HASH_OK |
| UAP-EV-20261202192025-1465b885 | task_result | uap task run UAP-TASK-HEALTH-20261202192022-246feac4 | 0 | 2026-12-02T19:20:25.790Z | HASH_OK |
| UAP-EV-20261202192029-93feeefb | task_step | step:probe.step1 | 0 | 2026-12-02T19:20:29.296Z | HASH_OK |
| UAP-EV-20261202192032-62be1ca8 | recovery | uap task resume UAP-TASK-INTERRUPT-20261202192029-61532cae | 0 | 2026-12-02T19:20:32.919Z | HASH_OK |
| UAP-EV-20261202192036-ddf71fdb | task_step | step:probe.step2 | 0 | 2026-12-02T19:20:36.259Z | HASH_OK |
| UAP-EV-20261202192039-62d58c02 | task_step | step:probe.step3 | 0 | 2026-12-02T19:20:39.335Z | HASH_OK |
| UAP-EV-20261202192042-2b18cdbd | task_result | uap task run UAP-TASK-INTERRUPT-20261202192029-61532cae | 0 | 2026-12-02T19:20:42.683Z | HASH_OK |
| UAP-EV-20261202192045-d1a1a2e2 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202192029-61532cae | 0 | 2026-12-02T19:20:45.510Z | HASH_OK |
| UAP-EV-20261202192048-052a3a58 | health_probe | evidence-engine.health() | 0 | 2026-12-02T19:20:48.328Z | HASH_OK |
| UAP-EV-20261202192053-ed69f631 | task_step | step:probe.step1 | 0 | 2026-12-02T19:20:53.192Z | HASH_OK |
| UAP-EV-20261202192057-d46b662e | recovery | uap task resume UAP-TASK-INTERRUPT-20261202192053-85eb23b2 | 0 | 2026-12-02T19:20:57.178Z | HASH_OK |
| UAP-EV-20261202192101-9a85307b | task_step | step:probe.step2 | 0 | 2026-12-02T19:21:01.656Z | HASH_OK |
| UAP-EV-20261202192104-5816b6b7 | task_step | step:probe.step3 | 0 | 2026-12-02T19:21:04.502Z | HASH_OK |
| UAP-EV-20261202192107-475068a3 | task_result | uap task run UAP-TASK-INTERRUPT-20261202192053-85eb23b2 | 0 | 2026-12-02T19:21:07.455Z | HASH_OK |
| UAP-EV-20261202192110-e11d957b | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261202192053-85eb23b2 | 0 | 2026-12-02T19:21:10.250Z | HASH_OK |
| UAP-EV-20261202192113-90db346e | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-02T19:21:13.134Z | HASH_OK |
| UAP-EV-20261202192115-87e26e00 | task_result | uap task run UAP-TASK-TEST-20261202192113-aaec8c1a | 0 | 2026-12-02T19:21:15.947Z | HASH_OK |
| UAP-EV-20261202192118-c7b73bfd | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-02T19:21:18.972Z | HASH_OK |
| UAP-EV-20261202192122-a3b486f2 | task_result | uap task run UAP-TASK-TEST-20261202192118-60c6432a | 1 | 2026-12-02T19:21:22.006Z | HASH_OK |
| UAP-EV-TEST-20261202192124-dba439dc | uap_tester_probe | uap test | 0 | 2026-12-02T19:21:24.815Z | HASH_OK |
| UAP-EV-20261202192130-ac81fa9e | workflow_step | workflow:validate_environment | 0 | 2026-12-02T19:21:30.540Z | HASH_OK |
| UAP-EV-20261202192133-e895f577 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-02T19:21:33.682Z | HASH_OK |
| UAP-EV-20261202192136-795c98ad | task_step | step:inspect_payment_state_machine | 0 | 2026-12-02T19:21:36.562Z | HASH_OK |
| UAP-EV-20261202192139-dc0529dd | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-02T19:21:39.598Z | HASH_OK |
| UAP-EV-20261202192142-dc8a8ffd | task_step | step:inspect_refund_state_machine | 0 | 2026-12-02T19:21:42.603Z | HASH_OK |
| UAP-EV-20261202192145-8de95f8a | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-02T19:21:45.899Z | HASH_OK |
| UAP-EV-20261202192149-589ef90c | task_step | step:inspect_balance_ledger | 0 | 2026-12-02T19:21:49.109Z | HASH_OK |
| UAP-EV-20261202192152-7ea431e3 | workflow_step | workflow:test_idempotency | 0 | 2026-12-02T19:21:52.033Z | HASH_OK |
| UAP-EV-20261202192155-07e9423e | task_step | step:test_idempotency | 0 | 2026-12-02T19:21:55.153Z | HASH_OK |
| UAP-EV-20261202192158-5e7c79ea | workflow_step | workflow:test_concurrency | 0 | 2026-12-02T19:21:58.120Z | HASH_OK |
| UAP-EV-20261202192201-6c143924 | task_step | step:test_concurrency | 0 | 2026-12-02T19:22:01.483Z | HASH_OK |
| UAP-EV-20261202192204-3450ab3b | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-02T19:22:04.850Z | HASH_OK |
| UAP-EV-20261202192208-cafd3c68 | task_step | step:test_duplicate_notifications | 0 | 2026-12-02T19:22:08.157Z | HASH_OK |
| UAP-EV-20261202192209-3f56ae1d | cli_command | uap parallel health | 0 | 2026-12-02T19:22:09.526Z | HASH_OK |
| UAP-EV-20261202192211-3a1fb0b8 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-02T19:22:11.495Z | HASH_OK |
| UAP-EV-20261202192214-4ea310e1 | task_step | step:test_failure_recovery | 0 | 2026-12-02T19:22:14.410Z | HASH_OK |
| UAP-EV-20261202192217-e4376386 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-02T19:22:17.602Z | HASH_OK |
| UAP-EV-20261202192220-b74a8d62 | task_step | step:verify_reconciliation | 0 | 2026-12-02T19:22:20.419Z | HASH_OK |
| UAP-EV-20261202192223-5443f13f | task_result | uap task run UAP-TASK-20261202192133-478cc862 | 0 | 2026-12-02T19:22:23.264Z | HASH_OK |
| UAP-EV-20261202192311-4e80f3ff | cli_command | uap parallel session list --json | 0 | 2026-12-02T19:23:11.231Z | HASH_OK |
| UAP-EV-20261202192315-3de95584 | cli_command | uap parallel ports --json | 0 | 2026-12-02T19:23:15.011Z | HASH_OK |
| UAP-EV-20261202192318-c7f191c2 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-12-02T19:23:18.089Z | HASH_OK |
| UAP-EV-20261202192321-f7f25f8d | cli_command | uap test --all | 1 | 2026-12-02T19:23:21.382Z | HASH_OK |
| UAP-EV-20261202192339-ca5ec435 | cli_command | uap parallel session list --json | 0 | 2026-12-02T19:23:39.106Z | HASH_OK |
| UAP-EV-20261202192344-f016f2f7 | cli_command | uap parallel session list --all --json | 0 | 2026-12-02T19:23:44.654Z | HASH_OK |
| UAP-EV-20261202192459-c630f4bc | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-02T19:24:59.293Z | HASH_OK |
| UAP-EV-20261202192504-af853ed3 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-02T19:25:04.808Z | HASH_OK |
| UAP-EV-20261202192507-e2fc38c8 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-02T19:25:07.992Z | HASH_OK |
| UAP-EV-20261202192511-f78ebd1a | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-02T19:25:11.008Z | HASH_OK |
| UAP-EV-20261202192513-2d0dfdfa | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-02T19:25:13.968Z | HASH_OK |
| UAP-EV-20261202192517-5ff659a5 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-02T19:25:17.131Z | HASH_OK |
| UAP-EV-20261202192519-6eca018a | cli_command | uap parallel session list --all --json | 0 | 2026-12-02T19:25:19.324Z | HASH_OK |
| UAP-EV-20261202192520-9a5971b4 | real_code_repair_result | — | 0 | 2026-12-02T19:25:20.161Z | HASH_OK |
| UAP-EV-20261202192523-14428d83 | cli_command | uap parallel session list --json | 0 | 2026-12-02T19:25:23.932Z | HASH_OK |
| UAP-EV-20261202192530-7ebc09a9 | cli_command | uap parallel health | 0 | 2026-12-02T19:25:30.036Z | HASH_OK |
| UAP-EV-20261202192640-8382eb1b | cli_command | uap parallel session list --all --json | 0 | 2026-12-02T19:26:40.850Z | HASH_OK |
| UAP-EV-20261202234638-886025e7 | cli_command | uap hygiene | 0 | 2026-12-02T23:46:38.275Z | HASH_OK |
| UAP-EV-20261202234726-2774af49 | validator_result | uap validate security.git_submission_integrity | 2 | 2026-12-02T23:47:26.498Z | HASH_OK |
| UAP-EV-20261202234727-3d168146 | cli_command | uap validate security.git_submission_integrity | 1 | 2026-12-02T23:47:27.923Z | HASH_OK |
| UAP-EV-20261202234801-1566416c | cli_command | uap hygiene | 0 | 2026-12-02T23:48:01.845Z | HASH_OK |
| UAP-EV-20261202234803-97d419e7 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-02T23:48:03.085Z | HASH_OK |
| UAP-EV-20261202234804-dffb5838 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-02T23:48:04.134Z | HASH_OK |
| UAP-EV-20261202234805-81c76df5 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-02T23:48:05.149Z | HASH_OK |
| UAP-EV-20261202234806-141b57ba | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-02T23:48:06.236Z | HASH_OK |
| UAP-EV-20261202234807-95a6926e | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-02T23:48:07.321Z | HASH_OK |
| UAP-EV-20261202234808-ae02bb80 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-02T23:48:08.435Z | HASH_OK |
| UAP-EV-20261202234809-a64bc8be | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-02T23:48:09.521Z | HASH_OK |
| UAP-EV-20261202234810-e5f89404 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-02T23:48:10.599Z | HASH_OK |
| UAP-EV-20261202234811-d680d632 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-02T23:48:11.717Z | HASH_OK |
| UAP-EV-20261202234812-7ad464e0 | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-02T23:48:12.744Z | HASH_OK |
| UAP-EV-TEST-DUP-20261202234814-5bc542fe | uap_tester_probe | — | 0 | 2026-12-02T23:48:14.598Z | HASH_OK |
| UAP-EV-20261202234819-7caa9405 | cli_command | uap status | 0 | 2026-12-02T23:48:19.528Z | HASH_OK |
| UAP-EV-20261202234820-32729476 | cli_command | uap status | 0 | 2026-12-02T23:48:20.537Z | HASH_OK |
| UAP-EV-20261202234821-993ddf2c | cli_command | uap status | 0 | 2026-12-02T23:48:21.506Z | HASH_OK |
| UAP-EV-20261202234858-463a3f5c | cli_command | uap status | 0 | 2026-12-02T23:48:58.434Z | HASH_OK |
| UAP-EV-20261203000309-bd55f14e | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-03T00:03:09.395Z | HASH_OK |
| UAP-EV-20261203000311-246bbf9b | cli_command | uap validate security.git_submission_integrity | 0 | 2026-12-03T00:03:11.972Z | HASH_OK |
| UAP-EV-20261203000703-ea4c18c7 | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-03T00:07:03.698Z | HASH_OK |
| UAP-EV-20261203000705-a4edc67e | cli_command | uap validate security.git_submission_integrity | 0 | 2026-12-03T00:07:05.624Z | HASH_OK |
| UAP-EV-20261203000707-5bb003af | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-03T00:07:07.154Z | HASH_OK |
| UAP-EV-20261203000708-673f3ced | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-03T00:07:08.445Z | HASH_OK |
| UAP-EV-20261203000709-23860bda | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-03T00:07:09.641Z | HASH_OK |
| UAP-EV-20261203000710-961fd4ac | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-03T00:07:10.841Z | HASH_OK |
| UAP-EV-20261203000712-c88e3280 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-03T00:07:12.019Z | HASH_OK |
| UAP-EV-20261203000713-aff7e086 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-03T00:07:13.191Z | HASH_OK |
| UAP-EV-20261203000714-329eafdd | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-03T00:07:14.349Z | HASH_OK |
| UAP-EV-20261203000715-44fbcdd3 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-03T00:07:15.500Z | HASH_OK |
| UAP-EV-20261203000716-544f959d | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-03T00:07:16.750Z | HASH_OK |
| UAP-EV-20261203000718-4e619aaa | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-03T00:07:18.510Z | HASH_OK |
| UAP-EV-TEST-DUP-20261203000721-7cd33074 | uap_tester_probe | — | 0 | 2026-12-03T00:07:21.406Z | HASH_OK |
| UAP-EV-20261203000728-647c4d42 | cli_command | uap status | 0 | 2026-12-03T00:07:28.587Z | HASH_OK |
| UAP-EV-20261203000730-d2f2eb6e | cli_command | uap status | 0 | 2026-12-03T00:07:30.685Z | HASH_OK |
| UAP-EV-20261203000732-376a6d68 | cli_command | uap status | 0 | 2026-12-03T00:07:32.769Z | HASH_OK |
| UAP-EV-20261203000759-071a7c86 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-03T00:07:59.130Z | HASH_OK |
| UAP-EV-20261203000803-8910904e | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-03T00:08:03.468Z | HASH_OK |
| UAP-EV-20261203000806-6ff72d93 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-03T00:08:06.354Z | HASH_OK |
| UAP-EV-20261203000809-32292502 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-03T00:08:09.477Z | HASH_OK |
| UAP-EV-20261203000812-3bdfb49b | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-03T00:08:12.069Z | HASH_OK |
| UAP-EV-20261203000814-c6a9224c | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-03T00:08:14.211Z | HASH_OK |
| UAP-EV-20261203000816-a664bbc3 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-03T00:08:16.275Z | HASH_OK |
| UAP-EV-20261203000818-8a26b23c | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-03T00:08:18.837Z | HASH_OK |
| UAP-EV-20261203000821-f812267a | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-03T00:08:21.611Z | HASH_OK |
| UAP-EV-20261203000823-57e533ed | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-03T00:08:23.988Z | HASH_OK |
| UAP-EV-TEST-DUP-20261203000827-b65906cf | uap_tester_probe | — | 0 | 2026-12-03T00:08:27.548Z | HASH_OK |
| UAP-EV-20261203000836-b05e2d5c | cli_command | uap status | 0 | 2026-12-03T00:08:36.209Z | HASH_OK |
| UAP-EV-20261203000837-ec49b759 | cli_command | uap status | 0 | 2026-12-03T00:08:37.873Z | HASH_OK |
| UAP-EV-20261203000839-94d03ed3 | cli_command | uap status | 0 | 2026-12-03T00:08:39.571Z | HASH_OK |
| UAP-EV-20261203000850-3d7e6710 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-03T00:08:50.368Z | HASH_OK |
| UAP-EV-20261203000853-3bc4e8c8 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-03T00:08:53.189Z | HASH_OK |
| UAP-EV-20261203000854-2a9ab0a6 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-03T00:08:54.900Z | HASH_OK |
| UAP-EV-20261203000856-3f8d5d7e | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-03T00:08:56.520Z | HASH_OK |
| UAP-EV-20261203000858-85ab416d | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-03T00:08:58.092Z | HASH_OK |
| UAP-EV-20261203000859-09d472bf | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-03T00:08:59.696Z | HASH_OK |
| UAP-EV-20261203000901-83b0514f | real_code_repair_result | — | 0 | 2026-12-03T00:09:01.297Z | HASH_OK |
| UAP-EV-20261203001139-ef74d7a5 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-03T00:11:39.928Z | HASH_OK |
| UAP-EV-20261203001141-aed7926d | validator_result | uap validate core.execution_integrity | 0 | 2026-12-03T00:11:41.850Z | HASH_OK |
| UAP-EV-20261203001143-dfbeb2f3 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-03T00:11:43.361Z | HASH_OK |
| UAP-EV-20261203001148-2dcb33bb | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-03T00:11:48.757Z | HASH_OK |
| UAP-EV-20261203001150-ec1b6cdc | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-03T00:11:50.210Z | HASH_OK |
| UAP-EV-20261203001151-248453a8 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-03T00:11:51.653Z | HASH_OK |
| UAP-EV-20261203001153-e8833610 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-03T00:11:53.052Z | HASH_OK |
| UAP-EV-20261203001154-0cd08458 | validator_result | uap validate architecture.consistency | 0 | 2026-12-03T00:11:54.476Z | HASH_OK |
| UAP-EV-20261203001155-70606477 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-03T00:11:55.916Z | HASH_OK |
| UAP-EV-20261203001157-2e3413c9 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-03T00:11:57.333Z | HASH_OK |
| UAP-EV-20261203001158-dd62deac | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-03T00:11:58.702Z | HASH_OK |
| UAP-EV-20261203001200-a4723d47 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-03T00:12:00.119Z | HASH_OK |
| UAP-EV-20261203001201-f5b7ac48 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-03T00:12:01.362Z | HASH_OK |
| UAP-EV-20261203001202-385b5cd1 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-03T00:12:02.681Z | HASH_OK |
| UAP-EV-20261203001205-c552ca27 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-03T00:12:05.071Z | HASH_OK |
| UAP-EV-20261203001206-df772745 | validator_result | uap validate development.review_integrity | 0 | 2026-12-03T00:12:06.381Z | HASH_OK |
| UAP-EV-20261203001213-7af247f2 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-03T00:12:13.878Z | HASH_OK |
| UAP-EV-20261203001215-37170b6d | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-03T00:12:15.220Z | HASH_OK |
| UAP-EV-20261203001216-9bbdb4e7 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-03T00:12:16.471Z | HASH_OK |
| UAP-EV-20261203001217-f37f6e7c | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-03T00:12:17.820Z | HASH_OK |
| UAP-EV-20261203001219-2bbb8f9e | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-03T00:12:19.237Z | HASH_OK |
| UAP-EV-20261203001220-eb50c2a1 | validator_result | uap validate security.application_integrity | 0 | 2026-12-03T00:12:20.844Z | HASH_OK |
| UAP-EV-20261203001222-4015bf0b | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-03T00:12:22.232Z | HASH_OK |
| UAP-EV-20261203001223-b4914671 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-03T00:12:23.676Z | HASH_OK |
| UAP-EV-20261203001225-472ae8ed | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-03T00:12:25.149Z | HASH_OK |
| UAP-EV-20261203001353-4cf5da60 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-03T00:13:53.379Z | HASH_OK |
| UAP-EV-20261203001356-e66d83b2 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-03T00:13:56.780Z | HASH_OK |
| UAP-EV-20261203001400-afdb26af | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-03T00:14:00.074Z | HASH_OK |
| UAP-EV-20261203001429-e0bdb0cd | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-03T00:14:29.402Z | HASH_OK |
| UAP-EV-20261203001432-f491eb0e | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-03T00:14:32.787Z | HASH_OK |
| UAP-EV-20261203001434-b660bde0 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-03T00:14:34.346Z | HASH_OK |
| UAP-EV-20261203001436-a53c9c43 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-03T00:14:36.637Z | HASH_OK |
| UAP-EV-20261203001439-1f862d10 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-03T00:14:39.291Z | HASH_OK |
| UAP-EV-20261203001442-80196416 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-03T00:14:42.161Z | HASH_OK |
| UAP-EV-20261203001445-b6a2a7d7 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-03T00:14:45.651Z | HASH_OK |
| UAP-EV-20261203001450-8e1b305b | task_step | step:probe.step1 | 0 | 2026-12-03T00:14:50.758Z | HASH_OK |
| UAP-EV-20261203001455-976c32e4 | task_step | step:probe.step1 | 0 | 2026-12-03T00:14:55.545Z | HASH_OK |
| UAP-EV-20261203001459-2496c228 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-03T00:14:59.444Z | HASH_OK |
| UAP-EV-20261203001505-1360d213 | task_step | step:probe.step1 | 0 | 2026-12-03T00:15:05.027Z | HASH_OK |
| UAP-EV-20261203001508-e249e809 | task_step | step:probe.step1 | 0 | 2026-12-03T00:15:08.043Z | HASH_OK |
| UAP-EV-20261203001511-cd7d99a4 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-03T00:15:11.022Z | HASH_OK |
| UAP-EV-20261203001514-04e5a250 | task_step | step:probe.step1 | 0 | 2026-12-03T00:15:14.472Z | HASH_OK |
| UAP-EV-20261203001516-048e1475 | task_step | step:probe.step1 | 0 | 2026-12-03T00:15:16.905Z | HASH_OK |
| UAP-EV-20261203001519-e0aa033f | requirement_behavior_probe | behavior-suite | 0 | 2026-12-03T00:15:19.251Z | HASH_OK |
| UAP-EV-20261203001522-37becb57 | task_step | step:probe.step1 | 0 | 2026-12-03T00:15:22.089Z | HASH_OK |
| UAP-EV-20261203001523-ee1e1bef | task_step | step:probe.step1 | 0 | 2026-12-03T00:15:23.895Z | HASH_OK |
| UAP-EV-20261203001525-95d8c3e0 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-03T00:15:25.922Z | HASH_OK |
| UAP-EV-20261203001528-7bfedfd4 | task_step | step:probe.step1 | 0 | 2026-12-03T00:15:28.398Z | HASH_OK |
| UAP-EV-20261203001530-e96f9e9b | task_step | step:probe.step1 | 0 | 2026-12-03T00:15:30.219Z | HASH_OK |
| UAP-EV-20261203001532-be395b6f | requirement_behavior_probe | behavior-suite | 0 | 2026-12-03T00:15:32.962Z | HASH_OK |
| UAP-EV-20261203001536-74cbe3be | task_step | step:__health_step__ | 0 | 2026-12-03T00:15:36.494Z | HASH_OK |
| UAP-EV-20261203001539-501a52bd | task_result | uap task run UAP-TASK-HEALTH-20261203001536-41a66581 | 0 | 2026-12-03T00:15:39.153Z | HASH_OK |
| UAP-EV-20261203001541-25e9c74f | task_step | step:probe.step1 | 0 | 2026-12-03T00:15:41.109Z | HASH_OK |
| UAP-EV-20261203001542-1b0a18e7 | recovery | uap task resume UAP-TASK-INTERRUPT-20261203001541-2520fee6 | 0 | 2026-12-03T00:15:42.865Z | HASH_OK |
| UAP-EV-20261203001544-c35974eb | task_step | step:probe.step2 | 0 | 2026-12-03T00:15:44.447Z | HASH_OK |
| UAP-EV-20261203001546-e982de01 | task_step | step:probe.step3 | 0 | 2026-12-03T00:15:46.122Z | HASH_OK |
| UAP-EV-20261203001547-0d512a56 | task_result | uap task run UAP-TASK-INTERRUPT-20261203001541-2520fee6 | 0 | 2026-12-03T00:15:47.614Z | HASH_OK |
| UAP-EV-20261203001548-31b9e858 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261203001541-2520fee6 | 0 | 2026-12-03T00:15:48.965Z | HASH_OK |
| UAP-EV-20261203001550-72faffcb | health_probe | evidence-engine.health() | 0 | 2026-12-03T00:15:50.265Z | HASH_OK |
| UAP-EV-20261203001552-b3f5221b | task_step | step:probe.step1 | 0 | 2026-12-03T00:15:52.365Z | HASH_OK |
| UAP-EV-20261203001554-d0ce8845 | recovery | uap task resume UAP-TASK-INTERRUPT-20261203001552-ab14092b | 0 | 2026-12-03T00:15:54.521Z | HASH_OK |
| UAP-EV-20261203001555-a9df0689 | task_step | step:probe.step2 | 0 | 2026-12-03T00:15:55.816Z | HASH_OK |
| UAP-EV-20261203001557-7d6c1140 | task_step | step:probe.step3 | 0 | 2026-12-03T00:15:57.214Z | HASH_OK |
| UAP-EV-20261203001558-116879e9 | task_result | uap task run UAP-TASK-INTERRUPT-20261203001552-ab14092b | 0 | 2026-12-03T00:15:58.867Z | HASH_OK |
| UAP-EV-20261203001600-4f1c0e2c | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261203001552-ab14092b | 0 | 2026-12-03T00:16:00.418Z | HASH_OK |
| UAP-EV-20261203001601-6b1ba587 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-03T00:16:01.917Z | HASH_OK |
| UAP-EV-20261203001603-f35ebf02 | task_result | uap task run UAP-TASK-TEST-20261203001601-0fe42c3e | 0 | 2026-12-03T00:16:03.400Z | HASH_OK |
| UAP-EV-20261203001604-757b4485 | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-03T00:16:04.893Z | HASH_OK |
| UAP-EV-20261203001606-1fe3e669 | task_result | uap task run UAP-TASK-TEST-20261203001604-6c32bb3c | 1 | 2026-12-03T00:16:06.418Z | HASH_OK |
| UAP-EV-TEST-20261203001607-764645ec | uap_tester_probe | uap test | 0 | 2026-12-03T00:16:07.980Z | HASH_OK |
| UAP-EV-20261203001610-1d244c21 | workflow_step | workflow:validate_environment | 0 | 2026-12-03T00:16:10.224Z | HASH_OK |
| UAP-EV-20261203001611-d1efe2a2 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-03T00:16:11.803Z | HASH_OK |
| UAP-EV-20261203001613-25168947 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-03T00:16:13.262Z | HASH_OK |
| UAP-EV-20261203001614-deab3920 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-03T00:16:14.747Z | HASH_OK |
| UAP-EV-20261203001616-f4bc4958 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-03T00:16:16.225Z | HASH_OK |
| UAP-EV-20261203001617-b94b2d97 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-03T00:16:17.698Z | HASH_OK |
| UAP-EV-20261203001619-d7cb82ec | task_step | step:inspect_balance_ledger | 0 | 2026-12-03T00:16:19.192Z | HASH_OK |
| UAP-EV-20261203001620-20ed5cdf | workflow_step | workflow:test_idempotency | 0 | 2026-12-03T00:16:20.677Z | HASH_OK |
| UAP-EV-20261203001622-610d19b3 | task_step | step:test_idempotency | 0 | 2026-12-03T00:16:22.140Z | HASH_OK |
| UAP-EV-20261203001623-b4ed2d5c | workflow_step | workflow:test_concurrency | 0 | 2026-12-03T00:16:23.610Z | HASH_OK |
| UAP-EV-20261203001625-475f2d1a | task_step | step:test_concurrency | 0 | 2026-12-03T00:16:25.087Z | HASH_OK |
| UAP-EV-20261203001626-f98a59b0 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-03T00:16:26.550Z | HASH_OK |
| UAP-EV-20261203001628-3ea3126b | task_step | step:test_duplicate_notifications | 0 | 2026-12-03T00:16:28.031Z | HASH_OK |
| UAP-EV-20261203001629-69868e90 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-03T00:16:29.514Z | HASH_OK |
| UAP-EV-20261203001630-21d0c286 | task_step | step:test_failure_recovery | 0 | 2026-12-03T00:16:30.957Z | HASH_OK |
| UAP-EV-20261203001632-6760341c | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-03T00:16:32.469Z | HASH_OK |
| UAP-EV-20261203001633-514babe8 | task_step | step:verify_reconciliation | 0 | 2026-12-03T00:16:33.896Z | HASH_OK |
| UAP-EV-20261203001635-3b58ce4d | task_result | uap task run UAP-TASK-20261203001611-cc53207f | 0 | 2026-12-03T00:16:35.389Z | HASH_OK |
| UAP-EV-20261203001708-b3b755c6 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-03T00:17:08.719Z | HASH_OK |
| UAP-EV-20261203001711-55ca13a5 | cli_command | uap test --all | 0 | 2026-12-03T00:17:11.148Z | HASH_OK |
| UAP-EV-20261203001723-5df9f632 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-03T00:17:23.709Z | HASH_OK |
| UAP-EV-20261203001727-58d47e83 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-03T00:17:27.697Z | HASH_OK |
| UAP-EV-20261203001730-b12be0b2 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-03T00:17:30.504Z | HASH_OK |
| UAP-EV-20261203001743-32f27abc | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-03T00:17:43.601Z | HASH_OK |
| UAP-EV-20261203001746-5e912868 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-03T00:17:46.502Z | HASH_OK |
| UAP-EV-20261203001749-dd047e6d | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-03T00:17:49.424Z | HASH_OK |
| UAP-EV-20261203001752-f670a877 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-03T00:17:52.874Z | HASH_OK |
| UAP-EV-20261203001756-e9115111 | validator_result | uap validate architecture.consistency | 0 | 2026-12-03T00:17:56.190Z | HASH_OK |
| UAP-EV-20261203001759-4cd45c71 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-03T00:17:59.368Z | HASH_OK |
| UAP-EV-20261203001803-df68d1c4 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-03T00:18:03.088Z | HASH_OK |
| UAP-EV-20261203001807-27e4e49c | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-03T00:18:07.178Z | HASH_OK |
| UAP-EV-20261203001811-779f9cd9 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-03T00:18:11.906Z | HASH_OK |
| UAP-EV-20261203001815-48377db5 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-03T00:18:15.450Z | HASH_OK |
| UAP-EV-20261203001819-af4d8bfd | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-03T00:18:19.774Z | HASH_OK |
| UAP-EV-20261203001825-19abd836 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-03T00:18:25.474Z | HASH_OK |
| UAP-EV-20261203001829-e84fcd6a | validator_result | uap validate development.review_integrity | 0 | 2026-12-03T00:18:29.289Z | HASH_OK |
| UAP-EV-20261203001847-8e362e00 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-03T00:18:47.237Z | HASH_OK |
| UAP-EV-20261203001852-dfcb1e24 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-03T00:18:52.641Z | HASH_OK |
| UAP-EV-20261203001856-2a23dc23 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-03T00:18:56.073Z | HASH_OK |
| UAP-EV-20261203001857-612afbba | cli_command | uap status | 0 | 2026-12-03T00:18:57.648Z | HASH_OK |
| UAP-EV-20261203001901-7732a486 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-03T00:19:01.497Z | HASH_OK |
| UAP-EV-20261203001908-7d2bb17b | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-03T00:19:08.725Z | HASH_OK |
| UAP-EV-20261203001913-f720ac0e | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-03T00:19:13.227Z | HASH_OK |
| UAP-EV-20261203001916-7ab2c05d | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-03T00:19:16.377Z | HASH_OK |
| UAP-EV-20261203001920-89f65c2a | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-03T00:19:20.700Z | HASH_OK |
| UAP-EV-20261203001924-123674da | validator_result | uap validate security.application_integrity | 0 | 2026-12-03T00:19:24.617Z | HASH_OK |
| UAP-EV-20261203001927-6c65fc04 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-03T00:19:27.709Z | HASH_OK |
| UAP-EV-20261203001931-83b9733c | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-03T00:19:31.422Z | HASH_OK |
| UAP-EV-20261203001934-e1346f3e | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-03T00:19:34.897Z | HASH_OK |
| UAP-EV-20261203002111-f37cd62e | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-03T00:21:11.335Z | HASH_OK |
| UAP-EV-20261203002113-d1d956ff | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-03T00:21:13.729Z | HASH_OK |
| UAP-EV-20261203002115-978a41b7 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-03T00:21:15.564Z | HASH_OK |
| UAP-EV-20261203002131-34cc429e | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-03T00:21:31.127Z | HASH_OK |
| UAP-EV-20261203002133-25299f67 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-03T00:21:33.395Z | HASH_OK |
| UAP-EV-20261203002135-f7d13831 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-03T00:21:35.288Z | HASH_OK |
| UAP-EV-20261203002137-ef46bdad | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-03T00:21:37.423Z | HASH_OK |
| UAP-EV-20261203002142-a372f96d | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-03T00:21:42.708Z | HASH_OK |
| UAP-EV-20261203002145-f8c367ce | cli_command | uap validate --all | 1 | 2026-12-03T00:21:45.501Z | HASH_OK |
| UAP-EV-20261203002248-77f8bf15 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-03T00:22:48.308Z | HASH_OK |
| UAP-EV-20261203002251-38b8d2ca | validator_result | uap validate core.execution_integrity | 0 | 2026-12-03T00:22:51.509Z | HASH_OK |
| UAP-EV-20261203002253-84759afb | validator_result | uap validate security.permission_boundary | 0 | 2026-12-03T00:22:53.647Z | HASH_OK |
| UAP-EV-20261203002305-a1b08a93 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-03T00:23:05.191Z | HASH_OK |
| UAP-EV-20261203002308-5a4f8a83 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-03T00:23:08.131Z | HASH_OK |
| UAP-EV-20261203002310-cd6bb63a | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-03T00:23:10.834Z | HASH_OK |
| UAP-EV-20261203002314-e4892d57 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-03T00:23:14.004Z | HASH_OK |
| UAP-EV-20261203002316-7bb3480b | validator_result | uap validate architecture.consistency | 0 | 2026-12-03T00:23:16.836Z | HASH_OK |
| UAP-EV-20261203002319-c0b6e359 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-03T00:23:19.825Z | HASH_OK |
| UAP-EV-20261203002322-d66e5cb0 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-03T00:23:22.608Z | HASH_OK |
| UAP-EV-20261203002325-4241abaf | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-03T00:23:25.225Z | HASH_OK |
| UAP-EV-20261203002328-c6c0202a | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-03T00:23:28.178Z | HASH_OK |
| UAP-EV-20261203002330-fcd62c08 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-03T00:23:30.815Z | HASH_OK |
| UAP-EV-20261203002333-1769701b | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-03T00:23:33.581Z | HASH_OK |
| UAP-EV-20261203002338-c1285fd7 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-03T00:23:38.386Z | HASH_OK |
| UAP-EV-20261203002341-65496699 | validator_result | uap validate development.review_integrity | 0 | 2026-12-03T00:23:41.444Z | HASH_OK |
| UAP-EV-20261203002356-c711d9a5 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-03T00:23:56.865Z | HASH_OK |
| UAP-EV-20261203002400-2e7a60d0 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-03T00:24:00.983Z | HASH_OK |
| UAP-EV-20261203002404-5bac3a52 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-03T00:24:04.251Z | HASH_OK |
| UAP-EV-20261203002407-8db523ff | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-03T00:24:07.647Z | HASH_OK |
| UAP-EV-20261203002410-df38f74a | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-03T00:24:10.834Z | HASH_OK |
| UAP-EV-20261203002413-6ce62b4b | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-03T00:24:13.939Z | HASH_OK |
| UAP-EV-20261203002416-57bb5a3d | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-03T00:24:16.602Z | HASH_OK |
| UAP-EV-20261203002420-3236a1a3 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-03T00:24:20.228Z | HASH_OK |
| UAP-EV-20261203002423-7259ccd4 | validator_result | uap validate security.application_integrity | 0 | 2026-12-03T00:24:23.492Z | HASH_OK |
| UAP-EV-20261203002426-6319703e | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-03T00:24:26.370Z | HASH_OK |
| UAP-EV-20261203002429-1c445449 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-03T00:24:29.389Z | HASH_OK |
| UAP-EV-20261203002432-7635f16b | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-03T00:24:32.392Z | HASH_OK |
| UAP-EV-20261203002605-a4162518 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-03T00:26:05.009Z | HASH_OK |
| UAP-EV-20261203002607-ef6d5360 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-03T00:26:07.131Z | HASH_OK |
| UAP-EV-20261203002608-aff0765b | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-03T00:26:08.820Z | HASH_OK |
| UAP-EV-20261203002622-05284c4b | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-03T00:26:22.649Z | HASH_OK |
| UAP-EV-20261203002624-cd651414 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-03T00:26:24.593Z | HASH_OK |
| UAP-EV-20261203002626-33561d24 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-03T00:26:26.197Z | HASH_OK |
| UAP-EV-20261203002627-597a67c5 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-03T00:26:27.868Z | HASH_OK |
| UAP-EV-20261203002631-a11e49d6 | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-03T00:26:31.888Z | HASH_OK |
| UAP-EV-20261203002633-340c8a1a | cli_command | uap validate --all | 1 | 2026-12-03T00:26:33.949Z | HASH_OK |
| UAP-EV-20261203002709-58f6cb4f | cli_command | uap  | 0 | 2026-12-03T00:27:09.623Z | HASH_OK |
| UAP-EV-20261203002821-ea81bedd | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-03T00:28:21.502Z | HASH_OK |
| UAP-EV-20261203002823-be320e5d | cli_command | uap validate security.git_submission_integrity | 0 | 2026-12-03T00:28:23.756Z | HASH_OK |
| UAP-EV-20261203022143-8ea9a616 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-03T02:21:43.019Z | HASH_OK |
| UAP-EV-20261203022144-b94836fe | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-03T02:21:44.712Z | HASH_OK |
| UAP-EV-20261203022146-2cb5b7ef | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-03T02:21:46.187Z | HASH_OK |
| UAP-EV-20261203022147-37e51060 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-03T02:21:47.693Z | HASH_OK |
| UAP-EV-20261203022149-854cb7ab | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-03T02:21:49.281Z | HASH_OK |
| UAP-EV-20261203022150-8c9ca969 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-03T02:21:50.811Z | HASH_OK |
| UAP-EV-20261203022152-32c7d3b0 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-03T02:21:52.282Z | HASH_OK |
| UAP-EV-20261203022153-69c42270 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-03T02:21:53.744Z | HASH_OK |
| UAP-EV-20261203022155-535f4143 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-03T02:21:55.273Z | HASH_OK |
| UAP-EV-20261203022156-7f372a4e | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-03T02:21:56.770Z | HASH_OK |
| UAP-EV-TEST-DUP-20261203022159-dbc383d4 | uap_tester_probe | — | 0 | 2026-12-03T02:21:59.704Z | HASH_OK |
| UAP-EV-20261203022205-03803aeb | cli_command | uap status | 0 | 2026-12-03T02:22:05.469Z | HASH_OK |
| UAP-EV-20261203022207-08474738 | cli_command | uap status | 0 | 2026-12-03T02:22:07.001Z | HASH_OK |
| UAP-EV-20261203022208-f79672d1 | cli_command | uap status | 0 | 2026-12-03T02:22:08.536Z | HASH_OK |
| UAP-EV-20261203022213-99c68b3a | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-03T02:22:13.768Z | HASH_OK |
| UAP-EV-20261203022215-4e634880 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-03T02:22:15.558Z | HASH_OK |
| UAP-EV-20261203022217-a935a977 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-03T02:22:17.173Z | HASH_OK |
| UAP-EV-20261203022218-9cb3d91a | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-03T02:22:18.881Z | HASH_OK |
| UAP-EV-20261203022220-2e95e718 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-03T02:22:20.485Z | HASH_OK |
| UAP-EV-20261203022222-b8ea79bd | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-03T02:22:22.238Z | HASH_OK |
| UAP-EV-20261203022224-dfa8965b | real_code_repair_result | — | 0 | 2026-12-03T02:22:24.889Z | HASH_OK |
| UAP-EV-20261203022407-b2060631 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-03T02:24:07.928Z | HASH_OK |
| UAP-EV-20261203022409-d845727e | validator_result | uap validate core.execution_integrity | 0 | 2026-12-03T02:24:09.783Z | HASH_OK |
| UAP-EV-20261203022411-5b2ef5c1 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-03T02:24:11.254Z | HASH_OK |
| UAP-EV-20261203022417-2d4b6794 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-03T02:24:17.314Z | HASH_OK |
| UAP-EV-20261203022418-794ef929 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-03T02:24:18.802Z | HASH_OK |
| UAP-EV-20261203022420-b66fbd77 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-03T02:24:20.292Z | HASH_OK |
| UAP-EV-20261203022421-56da5126 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-03T02:24:21.701Z | HASH_OK |
| UAP-EV-20261203022423-998d11d0 | validator_result | uap validate architecture.consistency | 0 | 2026-12-03T02:24:23.280Z | HASH_OK |
| UAP-EV-20261203022424-6251bb52 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-03T02:24:24.692Z | HASH_OK |
| UAP-EV-20261203022426-7f92ec93 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-03T02:24:26.137Z | HASH_OK |
| UAP-EV-20261203022427-8b3e20f4 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-03T02:24:27.528Z | HASH_OK |
| UAP-EV-20261203022429-c44c287a | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-03T02:24:29.067Z | HASH_OK |
| UAP-EV-20261203022430-1d1c12e1 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-03T02:24:30.479Z | HASH_OK |
| UAP-EV-20261203022432-675337c9 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-03T02:24:32.114Z | HASH_OK |
| UAP-EV-20261203022434-b6f68505 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-03T02:24:34.682Z | HASH_OK |
| UAP-EV-20261203022436-3bfdfe04 | validator_result | uap validate development.review_integrity | 0 | 2026-12-03T02:24:36.162Z | HASH_OK |
| UAP-EV-20261203022443-90f6447d | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-03T02:24:43.175Z | HASH_OK |
| UAP-EV-20261203022444-2de916d7 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-03T02:24:44.908Z | HASH_OK |
| UAP-EV-20261203022446-00074fb4 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-03T02:24:46.484Z | HASH_OK |
| UAP-EV-20261203022448-bdfcd2fa | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-03T02:24:48.000Z | HASH_OK |
| UAP-EV-20261203022449-ed3d737f | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-03T02:24:49.670Z | HASH_OK |
| UAP-EV-20261203022451-12f91557 | validator_result | uap validate security.application_integrity | 0 | 2026-12-03T02:24:51.456Z | HASH_OK |
| UAP-EV-20261203022453-05214994 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-03T02:24:53.028Z | HASH_OK |
| UAP-EV-20261203022454-212c48bd | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-03T02:24:54.598Z | HASH_OK |
| UAP-EV-20261203022456-03aa98c2 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-03T02:24:56.136Z | HASH_OK |
| UAP-EV-20261203022618-dfacf78d | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-03T02:26:18.855Z | HASH_OK |
| UAP-EV-20261203022620-51102d88 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-03T02:26:20.895Z | HASH_OK |
| UAP-EV-20261203022622-93e2f48d | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-03T02:26:22.721Z | HASH_OK |
| UAP-EV-20261203022634-2a7310e3 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-03T02:26:34.651Z | HASH_OK |
| UAP-EV-20261203022636-e7ca63b7 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-03T02:26:36.858Z | HASH_OK |
| UAP-EV-20261203022638-35cf61ac | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-03T02:26:38.809Z | HASH_OK |
| UAP-EV-20261203022640-a7afe5f4 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-03T02:26:40.756Z | HASH_OK |
| UAP-EV-20261203022642-fe41aebf | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-03T02:26:42.990Z | HASH_OK |
| UAP-EV-20261203022644-c49ba8e7 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-03T02:26:44.939Z | HASH_OK |
| UAP-EV-20261203022647-092ba84d | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-03T02:26:47.440Z | HASH_OK |
| UAP-EV-20261203022650-b941de15 | task_step | step:probe.step1 | 0 | 2026-12-03T02:26:50.488Z | HASH_OK |
| UAP-EV-20261203022652-555cc9f2 | task_step | step:probe.step1 | 0 | 2026-12-03T02:26:52.934Z | HASH_OK |
| UAP-EV-20261203022655-35e2d3b6 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-03T02:26:55.388Z | HASH_OK |
| UAP-EV-20261203022658-5ca35583 | task_step | step:probe.step1 | 0 | 2026-12-03T02:26:58.944Z | HASH_OK |
| UAP-EV-20261203022701-5faf8ea1 | task_step | step:probe.step1 | 0 | 2026-12-03T02:27:01.272Z | HASH_OK |
| UAP-EV-20261203022703-015a25f1 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-03T02:27:03.897Z | HASH_OK |
| UAP-EV-20261203022707-278e9afc | task_step | step:probe.step1 | 0 | 2026-12-03T02:27:07.277Z | HASH_OK |
| UAP-EV-20261203022709-67e3b2e9 | task_step | step:probe.step1 | 0 | 2026-12-03T02:27:09.716Z | HASH_OK |
| UAP-EV-20261203022712-a285326c | requirement_behavior_probe | behavior-suite | 0 | 2026-12-03T02:27:12.471Z | HASH_OK |
| UAP-EV-20261203022715-8cd143eb | task_step | step:probe.step1 | 0 | 2026-12-03T02:27:15.996Z | HASH_OK |
| UAP-EV-20261203022718-313e0978 | task_step | step:probe.step1 | 0 | 2026-12-03T02:27:18.361Z | HASH_OK |
| UAP-EV-20261203022721-31f295d0 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-03T02:27:21.169Z | HASH_OK |
| UAP-EV-20261203022724-586acf2f | task_step | step:probe.step1 | 0 | 2026-12-03T02:27:24.596Z | HASH_OK |
| UAP-EV-20261203022726-358303c4 | task_step | step:probe.step1 | 0 | 2026-12-03T02:27:26.426Z | HASH_OK |
| UAP-EV-20261203022728-e81af5bd | requirement_behavior_probe | behavior-suite | 0 | 2026-12-03T02:27:28.466Z | HASH_OK |
| UAP-EV-20261203022730-ffdf30cc | task_step | step:__health_step__ | 0 | 2026-12-03T02:27:30.890Z | HASH_OK |
| UAP-EV-20261203022732-6c5cc027 | task_result | uap task run UAP-TASK-HEALTH-20261203022730-22c7b451 | 0 | 2026-12-03T02:27:32.688Z | HASH_OK |
| UAP-EV-20261203022734-fd108a1b | task_step | step:probe.step1 | 0 | 2026-12-03T02:27:34.454Z | HASH_OK |
| UAP-EV-20261203022736-174402bc | recovery | uap task resume UAP-TASK-INTERRUPT-20261203022734-93b5b60e | 0 | 2026-12-03T02:27:36.256Z | HASH_OK |
| UAP-EV-20261203022738-98f182e5 | task_step | step:probe.step2 | 0 | 2026-12-03T02:27:38.148Z | HASH_OK |
| UAP-EV-20261203022739-77a3de93 | task_step | step:probe.step3 | 0 | 2026-12-03T02:27:39.896Z | HASH_OK |
| UAP-EV-20261203022741-6c7eaafb | task_result | uap task run UAP-TASK-INTERRUPT-20261203022734-93b5b60e | 0 | 2026-12-03T02:27:41.426Z | HASH_OK |
| UAP-EV-20261203022742-739c03e8 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261203022734-93b5b60e | 0 | 2026-12-03T02:27:42.927Z | HASH_OK |
| UAP-EV-20261203022744-7ad95097 | health_probe | evidence-engine.health() | 0 | 2026-12-03T02:27:44.360Z | HASH_OK |
| UAP-EV-20261203022746-f22dd682 | task_step | step:probe.step1 | 0 | 2026-12-03T02:27:46.641Z | HASH_OK |
| UAP-EV-20261203022748-d4e18219 | recovery | uap task resume UAP-TASK-INTERRUPT-20261203022746-2b4ef90d | 0 | 2026-12-03T02:27:48.332Z | HASH_OK |
| UAP-EV-20261203022749-abe7e175 | task_step | step:probe.step2 | 0 | 2026-12-03T02:27:49.881Z | HASH_OK |
| UAP-EV-20261203022751-9a132152 | task_step | step:probe.step3 | 0 | 2026-12-03T02:27:51.435Z | HASH_OK |
| UAP-EV-20261203022753-c7320b78 | task_result | uap task run UAP-TASK-INTERRUPT-20261203022746-2b4ef90d | 0 | 2026-12-03T02:27:53.163Z | HASH_OK |
| UAP-EV-20261203022754-76ded308 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261203022746-2b4ef90d | 0 | 2026-12-03T02:27:54.733Z | HASH_OK |
| UAP-EV-20261203022757-66afce0b | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-03T02:27:57.282Z | HASH_OK |
| UAP-EV-20261203022759-281d3d37 | task_result | uap task run UAP-TASK-TEST-20261203022757-2ad40c88 | 0 | 2026-12-03T02:27:59.800Z | HASH_OK |
| UAP-EV-20261203022802-5c78ec7b | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-03T02:28:02.361Z | HASH_OK |
| UAP-EV-20261203022804-5f7b554b | task_result | uap task run UAP-TASK-TEST-20261203022802-38c3a145 | 1 | 2026-12-03T02:28:04.441Z | HASH_OK |
| UAP-EV-TEST-20261203022806-4767849e | uap_tester_probe | uap test | 0 | 2026-12-03T02:28:06.014Z | HASH_OK |
| UAP-EV-20261203022808-e785387f | workflow_step | workflow:validate_environment | 0 | 2026-12-03T02:28:08.420Z | HASH_OK |
| UAP-EV-20261203022810-21c3cfe9 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-03T02:28:10.198Z | HASH_OK |
| UAP-EV-20261203022811-88dc6715 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-03T02:28:11.842Z | HASH_OK |
| UAP-EV-20261203022813-c7928717 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-03T02:28:13.680Z | HASH_OK |
| UAP-EV-20261203022815-bd4b8876 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-03T02:28:15.472Z | HASH_OK |
| UAP-EV-20261203022817-251437f6 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-03T02:28:17.422Z | HASH_OK |
| UAP-EV-20261203022819-42e54cf1 | task_step | step:inspect_balance_ledger | 0 | 2026-12-03T02:28:19.374Z | HASH_OK |
| UAP-EV-20261203022821-8aba0493 | workflow_step | workflow:test_idempotency | 0 | 2026-12-03T02:28:21.276Z | HASH_OK |
| UAP-EV-20261203022822-01c3d1f1 | task_step | step:test_idempotency | 0 | 2026-12-03T02:28:22.794Z | HASH_OK |
| UAP-EV-20261203022824-c01ab866 | workflow_step | workflow:test_concurrency | 0 | 2026-12-03T02:28:24.380Z | HASH_OK |
| UAP-EV-20261203022825-b562bf85 | task_step | step:test_concurrency | 0 | 2026-12-03T02:28:25.927Z | HASH_OK |
| UAP-EV-20261203022827-23952fe7 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-03T02:28:27.509Z | HASH_OK |
| UAP-EV-20261203022829-8bd10440 | task_step | step:test_duplicate_notifications | 0 | 2026-12-03T02:28:29.042Z | HASH_OK |
| UAP-EV-20261203022830-25e0276a | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-03T02:28:30.672Z | HASH_OK |
| UAP-EV-20261203022832-d1ca5288 | task_step | step:test_failure_recovery | 0 | 2026-12-03T02:28:32.153Z | HASH_OK |
| UAP-EV-20261203022833-22904d01 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-03T02:28:33.661Z | HASH_OK |
| UAP-EV-20261203022835-368b92a0 | task_step | step:verify_reconciliation | 0 | 2026-12-03T02:28:35.238Z | HASH_OK |
| UAP-EV-20261203022836-1d7d549f | task_result | uap task run UAP-TASK-20261203022810-250c213a | 0 | 2026-12-03T02:28:36.791Z | HASH_OK |
| UAP-EV-20261203022859-27666bd9 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-03T02:28:59.017Z | HASH_OK |
| UAP-EV-20261203022900-30bb0d8d | cli_command | uap test --all | 0 | 2026-12-03T02:29:00.532Z | HASH_OK |
| UAP-EV-20261203031614-da9413c1 | cli_command | uap --help | 0 | 2026-12-03T03:16:14.259Z | HASH_OK |
| UAP-EV-20261204113425-30a394e6 | cli_command | uap status | 0 | 2026-12-04T11:34:25.812Z | HASH_OK |
| UAP-EV-20261204113427-9d498f76 | task_step | step:__health_step__ | 0 | 2026-12-04T11:34:27.831Z | HASH_OK |
| UAP-EV-20261204113429-bfc169be | task_result | uap task run UAP-TASK-HEALTH-20261204113427-d1654cb1 | 0 | 2026-12-04T11:34:29.451Z | HASH_OK |
| UAP-EV-20261204113431-78c22046 | task_step | step:probe.step1 | 0 | 2026-12-04T11:34:31.113Z | HASH_OK |
| UAP-EV-20261204113432-59a8e502 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204113431-9bad2e0a | 0 | 2026-12-04T11:34:32.862Z | HASH_OK |
| UAP-EV-20261204113434-674c6c1f | task_step | step:probe.step2 | 0 | 2026-12-04T11:34:34.642Z | HASH_OK |
| UAP-EV-20261204113436-9288bd06 | task_step | step:probe.step3 | 0 | 2026-12-04T11:34:36.444Z | HASH_OK |
| UAP-EV-20261204113438-f822c764 | task_result | uap task run UAP-TASK-INTERRUPT-20261204113431-9bad2e0a | 0 | 2026-12-04T11:34:38.297Z | HASH_OK |
| UAP-EV-20261204113440-8d8fac68 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204113431-9bad2e0a | 0 | 2026-12-04T11:34:40.034Z | HASH_OK |
| UAP-EV-20261204113441-1f13323d | health_probe | evidence-engine.health() | 0 | 2026-12-04T11:34:41.818Z | HASH_OK |
| UAP-EV-20261204113444-03ac7cb2 | runtime_start | uap doctor | 0 | 2026-12-04T11:34:44.425Z | HASH_OK |
| UAP-EV-20261204113446-41df9648 | task_step | step:probe.step1 | 0 | 2026-12-04T11:34:46.603Z | HASH_OK |
| UAP-EV-20261204113448-558d5cc8 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204113446-2090481c | 0 | 2026-12-04T11:34:48.717Z | HASH_OK |
| UAP-EV-20261204113450-6a3f5a51 | task_step | step:probe.step2 | 0 | 2026-12-04T11:34:50.853Z | HASH_OK |
| UAP-EV-20261204113452-c67c145e | task_step | step:probe.step3 | 0 | 2026-12-04T11:34:52.933Z | HASH_OK |
| UAP-EV-20261204113455-309adeb7 | task_result | uap task run UAP-TASK-INTERRUPT-20261204113446-2090481c | 0 | 2026-12-04T11:34:55.072Z | HASH_OK |
| UAP-EV-20261204113457-08d31f3f | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204113446-2090481c | 0 | 2026-12-04T11:34:57.058Z | HASH_OK |
| UAP-EV-20261204113459-41139883 | cli_command | uap doctor | 0 | 2026-12-04T11:34:59.108Z | HASH_OK |
| UAP-EV-20261204124638-df4da332 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T12:46:38.970Z | HASH_OK |
| UAP-EV-20261204124640-2f519531 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T12:46:40.025Z | HASH_OK |
| UAP-EV-20261204124640-2bb329a2 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T12:46:40.545Z | HASH_OK |
| UAP-EV-20261204124647-b127b200 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T12:46:47.092Z | HASH_OK |
| UAP-EV-20261204124647-c979c9ef | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T12:46:47.626Z | HASH_OK |
| UAP-EV-20261204124648-367f393e | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T12:46:48.137Z | HASH_OK |
| UAP-EV-20261204124648-2d8c3a36 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T12:46:48.649Z | HASH_OK |
| UAP-EV-20261204124649-ed18c899 | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T12:46:49.202Z | HASH_OK |
| UAP-EV-20261204124649-e1360c8e | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T12:46:49.698Z | HASH_OK |
| UAP-EV-20261204124650-5bed20c7 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T12:46:50.201Z | HASH_OK |
| UAP-EV-20261204124650-dd32b760 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T12:46:50.739Z | HASH_OK |
| UAP-EV-20261204124651-163f569e | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T12:46:51.400Z | HASH_OK |
| UAP-EV-20261204124651-9c533773 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T12:46:51.891Z | HASH_OK |
| UAP-EV-20261204124652-65c049a5 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T12:46:52.477Z | HASH_OK |
| UAP-EV-20261204124654-60862d7f | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T12:46:54.006Z | HASH_OK |
| UAP-EV-20261204124654-6b027911 | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T12:46:54.614Z | HASH_OK |
| UAP-EV-20261204124701-4a28829d | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T12:47:01.089Z | HASH_OK |
| UAP-EV-20261204124701-d602a4a0 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T12:47:01.716Z | HASH_OK |
| UAP-EV-20261204124702-6e85023e | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T12:47:02.219Z | HASH_OK |
| UAP-EV-20261204124702-a80de77e | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T12:47:02.799Z | HASH_OK |
| UAP-EV-20261204124703-62be1ea3 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T12:47:03.385Z | HASH_OK |
| UAP-EV-20261204124704-4865584f | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T12:47:04.038Z | HASH_OK |
| UAP-EV-20261204124704-29d5d677 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T12:47:04.537Z | HASH_OK |
| UAP-EV-20261204124705-d09cf754 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-04T12:47:05.325Z | HASH_OK |
| UAP-EV-20261204124706-58ddbb44 | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T12:47:06.103Z | HASH_OK |
| UAP-EV-20261204124706-fc5410b1 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T12:47:06.603Z | HASH_OK |
| UAP-EV-20261204124707-d6d3ef13 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T12:47:07.254Z | HASH_OK |
| UAP-EV-20261204124707-b8389052 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-04T12:47:07.933Z | HASH_OK |
| UAP-EV-20261204124832-32cf9415 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T12:48:32.268Z | HASH_OK |
| UAP-EV-20261204124833-59d09c5f | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T12:48:33.206Z | HASH_OK |
| UAP-EV-20261204124833-b21fbeda | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T12:48:33.715Z | HASH_OK |
| UAP-EV-20261204124846-68dbbc2a | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T12:48:46.800Z | HASH_OK |
| UAP-EV-20261204124847-23d2cd5d | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T12:48:47.677Z | HASH_OK |
| UAP-EV-20261204124848-2ead6600 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T12:48:48.631Z | HASH_OK |
| UAP-EV-20261204124849-c22d1fb2 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T12:48:49.233Z | HASH_OK |
| UAP-EV-20261204124850-e1f123c2 | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-04T12:48:50.854Z | HASH_OK |
| UAP-EV-20261204124851-68a45d80 | cli_command | uap validate --all | 1 | 2026-12-04T12:48:51.604Z | HASH_OK |
| UAP-EV-20261204125119-d2c454b9 | validator_result | uap validate evolution.document_lifecycle_integrity | 1 | 2026-12-04T12:51:19.337Z | HASH_OK |
| UAP-EV-20261204125130-82de1c29 | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-04T12:51:30.254Z | HASH_OK |
| UAP-EV-20261204125240-98b0f20e | task_step | step:__health_step__ | 0 | 2026-12-04T12:52:40.960Z | HASH_OK |
| UAP-EV-20261204125241-584fcb2b | task_result | uap task run UAP-TASK-HEALTH-20261204125240-74d6d151 | 0 | 2026-12-04T12:52:41.870Z | HASH_OK |
| UAP-EV-20261204125242-9eb95d09 | task_step | step:probe.step1 | 0 | 2026-12-04T12:52:42.613Z | HASH_OK |
| UAP-EV-20261204125243-fdd8df53 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204125242-df6efd1c | 0 | 2026-12-04T12:52:43.396Z | HASH_OK |
| UAP-EV-20261204125243-4361fe30 | task_step | step:probe.step2 | 0 | 2026-12-04T12:52:43.969Z | HASH_OK |
| UAP-EV-20261204125244-4d6c1d82 | task_step | step:probe.step3 | 0 | 2026-12-04T12:52:44.624Z | HASH_OK |
| UAP-EV-20261204125245-7f89719a | task_result | uap task run UAP-TASK-INTERRUPT-20261204125242-df6efd1c | 0 | 2026-12-04T12:52:45.268Z | HASH_OK |
| UAP-EV-20261204125245-6648ff2f | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204125242-df6efd1c | 0 | 2026-12-04T12:52:45.829Z | HASH_OK |
| UAP-EV-20261204125246-f0d0717c | health_probe | evidence-engine.health() | 0 | 2026-12-04T12:52:46.472Z | HASH_OK |
| UAP-EV-20261204125247-8fde838b | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T12:52:47.587Z | HASH_OK |
| UAP-EV-20261204125247-67032f46 | task_step | step:probe.step1 | 0 | 2026-12-04T12:52:47.798Z | HASH_OK |
| UAP-EV-20261204125248-ae4041ac | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T12:52:48.688Z | HASH_OK |
| UAP-EV-20261204125248-779c2142 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204125247-6b4080bd | 0 | 2026-12-04T12:52:48.813Z | HASH_OK |
| UAP-EV-20261204125249-5221b2e4 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T12:52:49.603Z | HASH_OK |
| UAP-EV-20261204125249-91f42df0 | task_step | step:probe.step2 | 0 | 2026-12-04T12:52:49.707Z | HASH_OK |
| UAP-EV-20261204125250-55d592b9 | task_step | step:probe.step3 | 0 | 2026-12-04T12:52:50.383Z | HASH_OK |
| UAP-EV-20261204125251-5f833402 | task_result | uap task run UAP-TASK-INTERRUPT-20261204125247-6b4080bd | 0 | 2026-12-04T12:52:51.224Z | HASH_OK |
| UAP-EV-20261204125251-a6538313 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204125247-6b4080bd | 0 | 2026-12-04T12:52:51.944Z | HASH_OK |
| UAP-EV-20261204125252-37cfb463 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-04T12:52:52.613Z | HASH_OK |
| UAP-EV-20261204125253-c1591bdc | task_result | uap task run UAP-TASK-TEST-20261204125252-1f6e5647 | 0 | 2026-12-04T12:52:53.276Z | HASH_OK |
| UAP-EV-20261204125254-fc8266de | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-04T12:52:54.020Z | HASH_OK |
| UAP-EV-20261204125254-cd649e44 | task_result | uap task run UAP-TASK-TEST-20261204125253-2af44015 | 1 | 2026-12-04T12:52:54.763Z | HASH_OK |
| UAP-EV-TEST-20261204125255-6478235a | uap_tester_probe | uap test | 0 | 2026-12-04T12:52:55.453Z | HASH_OK |
| UAP-EV-20261204125256-a87ae848 | workflow_step | workflow:validate_environment | 0 | 2026-12-04T12:52:56.488Z | HASH_OK |
| UAP-EV-20261204125257-c27305f4 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-04T12:52:57.175Z | HASH_OK |
| UAP-EV-20261204125257-fa578089 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-04T12:52:57.798Z | HASH_OK |
| UAP-EV-20261204125258-3361e0a1 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-04T12:52:58.383Z | HASH_OK |
| UAP-EV-20261204125258-4b72320a | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T12:52:58.757Z | HASH_OK |
| UAP-EV-20261204125258-b8caed97 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-04T12:52:58.890Z | HASH_OK |
| UAP-EV-20261204125259-9117b011 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T12:52:59.302Z | HASH_OK |
| UAP-EV-20261204125259-70b2980d | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-04T12:52:59.426Z | HASH_OK |
| UAP-EV-20261204125259-909fd3c0 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T12:52:59.824Z | HASH_OK |
| UAP-EV-20261204125259-62385c55 | task_step | step:inspect_balance_ledger | 0 | 2026-12-04T12:52:59.924Z | HASH_OK |
| UAP-EV-20261204125300-a4650926 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T12:53:00.339Z | HASH_OK |
| UAP-EV-20261204125300-ddefe78b | workflow_step | workflow:test_idempotency | 0 | 2026-12-04T12:53:00.443Z | HASH_OK |
| UAP-EV-20261204125300-c4eda5c6 | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T12:53:00.845Z | HASH_OK |
| UAP-EV-20261204125300-a2fafc6c | task_step | step:test_idempotency | 0 | 2026-12-04T12:53:00.936Z | HASH_OK |
| UAP-EV-20261204125301-1c67042e | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T12:53:01.350Z | HASH_OK |
| UAP-EV-20261204125301-2a8f8ce5 | workflow_step | workflow:test_concurrency | 0 | 2026-12-04T12:53:01.452Z | HASH_OK |
| UAP-EV-20261204125301-0a0a9dee | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T12:53:01.860Z | HASH_OK |
| UAP-EV-20261204125301-ec37689c | task_step | step:test_concurrency | 0 | 2026-12-04T12:53:01.943Z | HASH_OK |
| UAP-EV-20261204125302-1f588b5b | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T12:53:02.359Z | HASH_OK |
| UAP-EV-20261204125302-b18e2cd3 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-04T12:53:02.461Z | HASH_OK |
| UAP-EV-20261204125303-c2ade7c6 | task_step | step:test_duplicate_notifications | 0 | 2026-12-04T12:53:03.113Z | HASH_OK |
| UAP-EV-20261204125303-f4a5ab3c | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T12:53:03.235Z | HASH_OK |
| UAP-EV-20261204125303-79e421c8 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-04T12:53:03.760Z | HASH_OK |
| UAP-EV-20261204125303-16ee7013 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T12:53:03.872Z | HASH_OK |
| UAP-EV-20261204125304-c64157e2 | task_step | step:test_failure_recovery | 0 | 2026-12-04T12:53:04.344Z | HASH_OK |
| UAP-EV-20261204125304-d4801a5a | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T12:53:04.514Z | HASH_OK |
| UAP-EV-20261204125304-15cb06a2 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-04T12:53:04.929Z | HASH_OK |
| UAP-EV-20261204125305-2a7b2a5a | task_step | step:verify_reconciliation | 0 | 2026-12-04T12:53:05.415Z | HASH_OK |
| UAP-EV-20261204125305-5b8ef4a0 | task_result | uap task run UAP-TASK-20261204125257-49d57a34 | 0 | 2026-12-04T12:53:05.973Z | HASH_OK |
| UAP-EV-20261204125306-803c0c68 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T12:53:06.253Z | HASH_OK |
| UAP-EV-20261204125307-6402336a | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T12:53:07.102Z | HASH_OK |
| UAP-EV-20261204125307-5cbd7e37 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/runtime.test.mjs | 0 | 2026-12-04T12:53:07.136Z | HASH_OK |
| UAP-EV-20261204125307-f558fd95 | cli_command | uap test | 0 | 2026-12-04T12:53:07.764Z | HASH_OK |
| UAP-EV-20261204125313-1db1a852 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T12:53:13.844Z | HASH_OK |
| UAP-EV-20261204125314-1822380a | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T12:53:14.444Z | HASH_OK |
| UAP-EV-20261204125314-d98c4f99 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T12:53:14.932Z | HASH_OK |
| UAP-EV-20261204125315-ec2efb26 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T12:53:15.469Z | HASH_OK |
| UAP-EV-20261204125316-bc83475b | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T12:53:16.024Z | HASH_OK |
| UAP-EV-20261204125316-c80dfee9 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T12:53:16.640Z | HASH_OK |
| UAP-EV-20261204125317-5c6225eb | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T12:53:17.109Z | HASH_OK |
| UAP-EV-20261204125317-5608d2da | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-04T12:53:17.784Z | HASH_OK |
| UAP-EV-20261204125318-830b91f5 | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T12:53:18.470Z | HASH_OK |
| UAP-EV-20261204125318-1e29b622 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T12:53:18.940Z | HASH_OK |
| UAP-EV-20261204125319-50e37ab9 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T12:53:19.557Z | HASH_OK |
| UAP-EV-20261204125320-96c489cc | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-04T12:53:20.159Z | HASH_OK |
| UAP-EV-20261204125446-62f239b6 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T12:54:46.169Z | HASH_OK |
| UAP-EV-20261204125446-80f4f1b1 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T12:54:46.831Z | HASH_OK |
| UAP-EV-20261204125447-cab3a5fd | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T12:54:47.337Z | HASH_OK |
| UAP-EV-20261204125456-8f394d87 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T12:54:56.149Z | HASH_OK |
| UAP-EV-20261204125456-d3e9989d | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T12:54:56.890Z | HASH_OK |
| UAP-EV-20261204125457-e7f13dcf | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T12:54:57.418Z | HASH_OK |
| UAP-EV-20261204125457-785ec1d7 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T12:54:57.999Z | HASH_OK |
| UAP-EV-20261204125459-b0d863c7 | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-04T12:54:59.463Z | HASH_OK |
| UAP-EV-20261204125500-414c3551 | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-04T12:55:00.169Z | HASH_OK |
| UAP-EV-20261204125500-4eb93661 | cli_command | uap validate --all | 1 | 2026-12-04T12:55:00.869Z | HASH_OK |
| UAP-EV-20261204125507-fbabbbb4 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T12:55:07.982Z | HASH_OK |
| UAP-EV-20261204125508-3c71cd33 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T12:55:08.925Z | HASH_OK |
| UAP-EV-20261204125509-b8e8f68c | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T12:55:09.684Z | HASH_OK |
| UAP-EV-20261204125517-592390ff | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T12:55:17.561Z | HASH_OK |
| UAP-EV-20261204125518-fb04f4b6 | cli_command | uap validate | 0 | 2026-12-04T12:55:18.367Z | HASH_OK |
| UAP-EV-20261204125524-5b7d248c | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T12:55:24.618Z | HASH_OK |
| UAP-EV-20261204125525-6c8e241a | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T12:55:25.260Z | HASH_OK |
| UAP-EV-20261204125525-c3f4e71f | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T12:55:25.788Z | HASH_OK |
| UAP-EV-20261204125534-29f3e248 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T12:55:34.647Z | HASH_OK |
| UAP-EV-20261204125535-909bce9d | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T12:55:35.829Z | HASH_OK |
| UAP-EV-20261204125536-9d5dd629 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T12:55:36.888Z | HASH_OK |
| UAP-EV-20261204125537-aeb3ce2e | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T12:55:37.743Z | HASH_OK |
| UAP-EV-20261204125538-c7f6ec09 | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T12:55:38.604Z | HASH_OK |
| UAP-EV-20261204125539-7e20e661 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T12:55:39.551Z | HASH_OK |
| UAP-EV-20261204125540-8f0de4b3 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T12:55:40.425Z | HASH_OK |
| UAP-EV-20261204125541-16712058 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T12:55:41.288Z | HASH_OK |
| UAP-EV-20261204125542-d5a5bfd6 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T12:55:42.275Z | HASH_OK |
| UAP-EV-20261204125543-6c839999 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T12:55:43.113Z | HASH_OK |
| UAP-EV-20261204125544-ad91d5f9 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T12:55:44.350Z | HASH_OK |
| UAP-EV-20261204125546-3207a588 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T12:55:46.946Z | HASH_OK |
| UAP-EV-20261204125547-27ebd7ab | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T12:55:47.770Z | HASH_OK |
| UAP-EV-20261204125555-e1339d77 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T12:55:55.453Z | HASH_OK |
| UAP-EV-20261204125556-3ebeba41 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T12:55:56.306Z | HASH_OK |
| UAP-EV-20261204125556-d2272cf7 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T12:55:56.928Z | HASH_OK |
| UAP-EV-20261204125557-22985f3b | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T12:55:57.709Z | HASH_OK |
| UAP-EV-20261204125558-2cd6df89 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T12:55:58.535Z | HASH_OK |
| UAP-EV-20261204125559-e18fbb51 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T12:55:59.391Z | HASH_OK |
| UAP-EV-20261204125559-cb9412fa | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T12:55:59.975Z | HASH_OK |
| UAP-EV-20261204125600-1f3aacd0 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-04T12:56:00.899Z | HASH_OK |
| UAP-EV-20261204125601-3385f5de | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T12:56:01.938Z | HASH_OK |
| UAP-EV-20261204125602-cad0b048 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T12:56:02.614Z | HASH_OK |
| UAP-EV-20261204125603-71cbfc5c | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T12:56:03.457Z | HASH_OK |
| UAP-EV-20261204125604-9d26b3ba | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-04T12:56:04.281Z | HASH_OK |
| UAP-EV-20261204125729-12f0389b | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T12:57:29.717Z | HASH_OK |
| UAP-EV-20261204125730-3ae94246 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T12:57:30.773Z | HASH_OK |
| UAP-EV-20261204125731-f9275e6e | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T12:57:31.492Z | HASH_OK |
| UAP-EV-20261204125743-41587562 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T12:57:43.456Z | HASH_OK |
| UAP-EV-20261204125744-d6b5b97c | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T12:57:44.429Z | HASH_OK |
| UAP-EV-20261204125745-ea68b737 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T12:57:45.101Z | HASH_OK |
| UAP-EV-20261204125745-61ca9c1e | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T12:57:45.840Z | HASH_OK |
| UAP-EV-20261204125747-d868ad5a | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-04T12:57:47.330Z | HASH_OK |
| UAP-EV-20261204125748-28f7dae5 | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-04T12:57:48.036Z | HASH_OK |
| UAP-EV-20261204125748-17a795a4 | cli_command | uap validate --all | 1 | 2026-12-04T12:57:48.930Z | HASH_OK |
| UAP-EV-20261204151937-ffac3dcb | cli_command | uap status | 0 | 2026-12-04T15:19:37.390Z | HASH_OK |
| UAP-EV-20261204161141-7f958a6b | cli_command | uap status | 0 | 2026-12-04T16:11:41.295Z | HASH_OK |
| UAP-EV-20261204174403-f4251707 | cli_command | uap status | 0 | 2026-12-04T17:44:03.472Z | HASH_OK |
| UAP-EV-20261204174454-70eff78d | cli_command | uap status | 0 | 2026-12-04T17:44:54.426Z | HASH_OK |
| UAP-EV-20261204180113-1aee1548 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T18:01:13.158Z | HASH_OK |
| UAP-EV-20261204180115-9299e47a | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T18:01:15.342Z | HASH_OK |
| UAP-EV-20261204180116-3aacb685 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T18:01:16.637Z | HASH_OK |
| UAP-EV-20261204180126-17243e86 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T18:01:26.265Z | HASH_OK |
| UAP-EV-20261204180127-5f1102c0 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T18:01:27.390Z | HASH_OK |
| UAP-EV-20261204180128-18930bd7 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T18:01:28.504Z | HASH_OK |
| UAP-EV-20261204180129-3f6ad558 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T18:01:29.596Z | HASH_OK |
| UAP-EV-20261204180130-892f71d8 | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T18:01:30.650Z | HASH_OK |
| UAP-EV-20261204180131-2a0a1061 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T18:01:31.737Z | HASH_OK |
| UAP-EV-20261204180132-fa5bb19d | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T18:01:32.760Z | HASH_OK |
| UAP-EV-20261204180133-db87c1ca | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T18:01:33.815Z | HASH_OK |
| UAP-EV-20261204180135-77761ee6 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T18:01:35.069Z | HASH_OK |
| UAP-EV-20261204180136-60450b63 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T18:01:36.137Z | HASH_OK |
| UAP-EV-20261204180137-c78ce82a | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T18:01:37.257Z | HASH_OK |
| UAP-EV-20261204180139-c35b95b4 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T18:01:39.394Z | HASH_OK |
| UAP-EV-20261204180140-762eddc3 | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T18:01:40.494Z | HASH_OK |
| UAP-EV-20261204180146-dcbc0d19 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T18:01:46.988Z | HASH_OK |
| UAP-EV-20261204180148-4b27e656 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T18:01:48.072Z | HASH_OK |
| UAP-EV-20261204180149-e30d76d1 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T18:01:49.027Z | HASH_OK |
| UAP-EV-20261204180150-e365e94a | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T18:01:50.117Z | HASH_OK |
| UAP-EV-20261204180151-831164f9 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T18:01:51.322Z | HASH_OK |
| UAP-EV-20261204180152-55a28e11 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T18:01:52.492Z | HASH_OK |
| UAP-EV-20261204180153-d8b85e67 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T18:01:53.502Z | HASH_OK |
| UAP-EV-20261204180154-0b0cbb62 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-04T18:01:54.860Z | HASH_OK |
| UAP-EV-20261204180156-40017b52 | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T18:01:56.120Z | HASH_OK |
| UAP-EV-20261204180157-4e2d0f81 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T18:01:57.118Z | HASH_OK |
| UAP-EV-20261204180158-769cb34a | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T18:01:58.295Z | HASH_OK |
| UAP-EV-20261204180159-e634d523 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-04T18:01:59.418Z | HASH_OK |
| UAP-EV-20261204180320-e805780c | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T18:03:20.595Z | HASH_OK |
| UAP-EV-20261204180322-1197575a | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T18:03:22.162Z | HASH_OK |
| UAP-EV-20261204180323-a322ce10 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T18:03:23.302Z | HASH_OK |
| UAP-EV-20261204180333-b9f5ecc1 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T18:03:33.344Z | HASH_OK |
| UAP-EV-20261204180334-5ab87792 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T18:03:34.702Z | HASH_OK |
| UAP-EV-20261204180335-5c2d0472 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T18:03:35.908Z | HASH_OK |
| UAP-EV-20261204180337-00af0b35 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T18:03:37.181Z | HASH_OK |
| UAP-EV-20261204180339-bb921ba5 | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-04T18:03:39.075Z | HASH_OK |
| UAP-EV-20261204180340-c390640a | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-04T18:03:40.372Z | HASH_OK |
| UAP-EV-20261204180342-5ddc59e2 | cli_command | uap validate --all | 1 | 2026-12-04T18:03:42.092Z | HASH_OK |
| UAP-EV-20261204182819-97d13362 | cli_command | uap --help | 0 | 2026-12-04T18:28:19.469Z | HASH_OK |
| UAP-EV-20261204183545-23826a5b | cli_command | uap build | 1 | 2026-12-04T18:35:45.024Z | HASH_OK |
| UAP-EV-20261204183817-8ebedc90 | cli_command | uap build | 0 | 2026-12-04T18:38:17.630Z | HASH_OK |
| UAP-EV-20261204183820-ba53d419 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-04T18:38:20.888Z | HASH_OK |
| UAP-EV-20261204183820-e3dfadb9 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-04T18:38:20.993Z | HASH_OK |
| UAP-EV-20261204183821-7a7262e4 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-04T18:38:21.048Z | HASH_OK |
| UAP-EV-20261204183821-14d1b604 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-04T18:38:21.105Z | HASH_OK |
| UAP-EV-20261204183821-f1fb5473 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-04T18:38:21.161Z | HASH_OK |
| UAP-EV-20261204183821-88995272 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-04T18:38:21.217Z | HASH_OK |
| UAP-EV-20261204183821-b6a123c3 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-04T18:38:21.274Z | HASH_OK |
| UAP-EV-20261204183821-8d938717 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-04T18:38:21.329Z | HASH_OK |
| UAP-EV-20261204183821-5392d3b5 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-04T18:38:21.384Z | HASH_OK |
| UAP-EV-20261204183821-0e308832 | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-04T18:38:21.438Z | HASH_OK |
| UAP-EV-TEST-DUP-20261204183822-f95a3093 | uap_tester_probe | — | 0 | 2026-12-04T18:38:22.026Z | HASH_OK |
| UAP-EV-20261204183822-c12a3e26 | cli_command | uap status | 0 | 2026-12-04T18:38:22.354Z | HASH_OK |
| UAP-EV-20261204183822-52f6427d | cli_command | uap status | 0 | 2026-12-04T18:38:22.411Z | HASH_OK |
| UAP-EV-20261204183822-8787aff1 | cli_command | uap status | 0 | 2026-12-04T18:38:22.466Z | HASH_OK |
| UAP-EV-20261204183825-9b06b486 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-04T18:38:25.522Z | HASH_OK |
| UAP-EV-20261204183825-e383a3bd | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-04T18:38:25.619Z | HASH_OK |
| UAP-EV-20261204183825-7b40fe87 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-04T18:38:25.671Z | HASH_OK |
| UAP-EV-20261204183825-383f3ae5 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-04T18:38:25.723Z | HASH_OK |
| UAP-EV-20261204183825-b6d91099 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-04T18:38:25.776Z | HASH_OK |
| UAP-EV-20261204183825-278592db | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-04T18:38:25.831Z | HASH_OK |
| UAP-EV-20261204183825-53c9f904 | real_code_repair_result | — | 0 | 2026-12-04T18:38:25.885Z | HASH_OK |
| UAP-EV-20261204183942-a9709498 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T18:39:42.480Z | HASH_OK |
| UAP-EV-20261204183942-fa427a51 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T18:39:42.710Z | HASH_OK |
| UAP-EV-20261204183942-5f7a6a8b | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T18:39:42.817Z | HASH_OK |
| UAP-EV-20261204183952-54b76393 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T18:39:52.677Z | HASH_OK |
| UAP-EV-20261204183952-69f3d617 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T18:39:52.759Z | HASH_OK |
| UAP-EV-20261204183952-3773f5fe | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T18:39:52.917Z | HASH_OK |
| UAP-EV-20261204183953-c52977c7 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T18:39:53.004Z | HASH_OK |
| UAP-EV-20261204183953-41aed368 | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T18:39:53.076Z | HASH_OK |
| UAP-EV-20261204183953-3847c36a | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T18:39:53.146Z | HASH_OK |
| UAP-EV-20261204183953-fda12db7 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T18:39:53.220Z | HASH_OK |
| UAP-EV-20261204183953-6df8fe65 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T18:39:53.291Z | HASH_OK |
| UAP-EV-20261204183953-3b54201f | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T18:39:53.538Z | HASH_OK |
| UAP-EV-20261204183953-060735cc | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T18:39:53.607Z | HASH_OK |
| UAP-EV-20261204183953-a076b858 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T18:39:53.769Z | HASH_OK |
| UAP-EV-20261204183955-1c7f5c50 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T18:39:55.005Z | HASH_OK |
| UAP-EV-20261204183955-ec5c4d0a | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T18:39:55.168Z | HASH_OK |
| UAP-EV-20261204184000-76089e95 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T18:40:00.304Z | HASH_OK |
| UAP-EV-20261204184000-00389302 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T18:40:00.491Z | HASH_OK |
| UAP-EV-20261204184000-bb986cc2 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T18:40:00.563Z | HASH_OK |
| UAP-EV-20261204184000-5afd9b05 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T18:40:00.734Z | HASH_OK |
| UAP-EV-20261204184000-c9dd10d2 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T18:40:00.904Z | HASH_OK |
| UAP-EV-20261204184001-9aee8673 | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T18:40:01.242Z | HASH_OK |
| UAP-EV-20261204184001-3fab2c4c | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T18:40:01.314Z | HASH_OK |
| UAP-EV-20261204184001-6997b844 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T18:40:01.554Z | HASH_OK |
| UAP-EV-20261204184001-ff7ee874 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-04T18:40:01.780Z | HASH_OK |
| UAP-EV-20261204184123-422a6704 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T18:41:23.927Z | HASH_OK |
| UAP-EV-20261204184124-71ae9d8d | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T18:41:24.109Z | HASH_OK |
| UAP-EV-20261204184124-d8384226 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T18:41:24.214Z | HASH_OK |
| UAP-EV-20261204184136-997f0251 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T18:41:36.474Z | HASH_OK |
| UAP-EV-20261204184136-53a6374b | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T18:41:36.944Z | HASH_OK |
| UAP-EV-20261204184137-b79a38ba | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T18:41:37.069Z | HASH_OK |
| UAP-EV-20261204184137-1d499c79 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T18:41:37.365Z | HASH_OK |
| UAP-EV-20261204184137-b50b57d6 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T18:41:37.723Z | HASH_OK |
| UAP-EV-20261204184137-b211e0c7 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T18:41:37.831Z | HASH_OK |
| UAP-EV-20261204184138-d7e2bf92 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-04T18:41:38.012Z | HASH_OK |
| UAP-EV-20261204184139-862df812 | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:39.932Z | HASH_OK |
| UAP-EV-20261204184140-3dba92af | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:40.392Z | HASH_OK |
| UAP-EV-20261204184141-ec4e89f1 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:41:41.127Z | HASH_OK |
| UAP-EV-20261204184142-c830d9ec | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:42.870Z | HASH_OK |
| UAP-EV-20261204184143-0056725d | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:43.289Z | HASH_OK |
| UAP-EV-20261204184144-f91ad76b | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:41:44.021Z | HASH_OK |
| UAP-EV-20261204184145-b373c85a | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:45.796Z | HASH_OK |
| UAP-EV-20261204184146-dd876e4d | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:46.174Z | HASH_OK |
| UAP-EV-20261204184146-807e2530 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:41:46.836Z | HASH_OK |
| UAP-EV-20261204184148-e223e988 | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:48.322Z | HASH_OK |
| UAP-EV-20261204184148-787caeed | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:48.667Z | HASH_OK |
| UAP-EV-20261204184149-2b2c54ba | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:41:49.283Z | HASH_OK |
| UAP-EV-20261204184150-9cec8ec5 | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:50.669Z | HASH_OK |
| UAP-EV-20261204184150-cf98eb74 | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:50.996Z | HASH_OK |
| UAP-EV-20261204184151-ea758311 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:41:51.583Z | HASH_OK |
| UAP-EV-20261204184152-f3260a2c | task_step | step:__health_step__ | 0 | 2026-12-04T18:41:52.330Z | HASH_OK |
| UAP-EV-20261204184152-299ecc12 | task_result | uap task run UAP-TASK-HEALTH-20261204184152-5fb3e59e | 0 | 2026-12-04T18:41:52.514Z | HASH_OK |
| UAP-EV-20261204184152-637f6377 | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:52.884Z | HASH_OK |
| UAP-EV-20261204184153-30466af2 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204184152-7f10dce0 | 0 | 2026-12-04T18:41:53.048Z | HASH_OK |
| UAP-EV-20261204184153-97cd210c | task_step | step:probe.step2 | 0 | 2026-12-04T18:41:53.153Z | HASH_OK |
| UAP-EV-20261204184153-fcd139ba | task_step | step:probe.step3 | 0 | 2026-12-04T18:41:53.235Z | HASH_OK |
| UAP-EV-20261204184153-73ae4b66 | task_result | uap task run UAP-TASK-INTERRUPT-20261204184152-7f10dce0 | 0 | 2026-12-04T18:41:53.358Z | HASH_OK |
| UAP-EV-20261204184153-6930a760 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204184152-7f10dce0 | 0 | 2026-12-04T18:41:53.460Z | HASH_OK |
| UAP-EV-20261204184153-e64ca2ca | health_probe | evidence-engine.health() | 0 | 2026-12-04T18:41:53.523Z | HASH_OK |
| UAP-EV-20261204184153-f90ad21d | task_step | step:probe.step1 | 0 | 2026-12-04T18:41:53.976Z | HASH_OK |
| UAP-EV-20261204184154-05572b06 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204184153-99ad7094 | 0 | 2026-12-04T18:41:54.136Z | HASH_OK |
| UAP-EV-20261204184154-8d9375b1 | task_step | step:probe.step2 | 0 | 2026-12-04T18:41:54.234Z | HASH_OK |
| UAP-EV-20261204184154-46a9dbea | task_step | step:probe.step3 | 0 | 2026-12-04T18:41:54.311Z | HASH_OK |
| UAP-EV-20261204184154-6d9333fe | task_result | uap task run UAP-TASK-INTERRUPT-20261204184153-99ad7094 | 0 | 2026-12-04T18:41:54.432Z | HASH_OK |
| UAP-EV-20261204184154-0d764b22 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204184153-99ad7094 | 0 | 2026-12-04T18:41:54.529Z | HASH_OK |
| UAP-EV-20261204184154-3df72d49 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-04T18:41:54.676Z | HASH_OK |
| UAP-EV-20261204184154-7b0279b9 | task_result | uap task run UAP-TASK-TEST-20261204184154-e01adf84 | 0 | 2026-12-04T18:41:54.796Z | HASH_OK |
| UAP-EV-20261204184154-964fb49e | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-04T18:41:54.939Z | HASH_OK |
| UAP-EV-20261204184155-412e4c9d | task_result | uap task run UAP-TASK-TEST-20261204184154-306b6535 | 1 | 2026-12-04T18:41:55.059Z | HASH_OK |
| UAP-EV-TEST-20261204184155-eff78990 | uap_tester_probe | uap test | 0 | 2026-12-04T18:41:55.148Z | HASH_OK |
| UAP-EV-20261204184155-8debda7f | workflow_step | workflow:validate_environment | 0 | 2026-12-04T18:41:55.340Z | HASH_OK |
| UAP-EV-20261204184155-3b9ab1fd | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-04T18:41:55.463Z | HASH_OK |
| UAP-EV-20261204184155-cbe0fb5c | task_step | step:inspect_payment_state_machine | 0 | 2026-12-04T18:41:55.518Z | HASH_OK |
| UAP-EV-20261204184155-7dae91df | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-04T18:41:55.658Z | HASH_OK |
| UAP-EV-20261204184155-e573056e | task_step | step:inspect_refund_state_machine | 0 | 2026-12-04T18:41:55.726Z | HASH_OK |
| UAP-EV-20261204184155-3567507e | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-04T18:41:55.806Z | HASH_OK |
| UAP-EV-20261204184155-6b842063 | task_step | step:inspect_balance_ledger | 0 | 2026-12-04T18:41:55.862Z | HASH_OK |
| UAP-EV-20261204184155-32f7e257 | workflow_step | workflow:test_idempotency | 0 | 2026-12-04T18:41:55.942Z | HASH_OK |
| UAP-EV-20261204184155-0d1b190d | task_step | step:test_idempotency | 0 | 2026-12-04T18:41:55.997Z | HASH_OK |
| UAP-EV-20261204184156-2490883d | workflow_step | workflow:test_concurrency | 0 | 2026-12-04T18:41:56.078Z | HASH_OK |
| UAP-EV-20261204184156-a40a61b3 | task_step | step:test_concurrency | 0 | 2026-12-04T18:41:56.133Z | HASH_OK |
| UAP-EV-20261204184156-a4e1d0de | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-04T18:41:56.213Z | HASH_OK |
| UAP-EV-20261204184156-50c98c71 | task_step | step:test_duplicate_notifications | 0 | 2026-12-04T18:41:56.267Z | HASH_OK |
| UAP-EV-20261204184156-d1445a04 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-04T18:41:56.348Z | HASH_OK |
| UAP-EV-20261204184156-0c3e913f | task_step | step:test_failure_recovery | 0 | 2026-12-04T18:41:56.403Z | HASH_OK |
| UAP-EV-20261204184156-e41b8800 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-04T18:41:56.482Z | HASH_OK |
| UAP-EV-20261204184156-27ee617b | task_step | step:verify_reconciliation | 0 | 2026-12-04T18:41:56.538Z | HASH_OK |
| UAP-EV-20261204184156-c08962ff | task_result | uap task run UAP-TASK-20261204184155-9e2aabfb | 0 | 2026-12-04T18:41:56.656Z | HASH_OK |
| UAP-EV-20261204184209-2a69fcd2 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-12-04T18:42:09.082Z | HASH_OK |
| UAP-EV-20261204184209-241bbc95 | cli_command | uap test --all | 1 | 2026-12-04T18:42:09.184Z | HASH_OK |
| UAP-EV-20261204184228-ed48c1fa | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-04T18:42:28.335Z | HASH_OK |
| UAP-EV-20261204184229-b174ba25 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-04T18:42:29.536Z | HASH_OK |
| UAP-EV-20261204184230-4600e8df | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-04T18:42:30.582Z | HASH_OK |
| UAP-EV-20261204184231-40b59e79 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-04T18:42:31.669Z | HASH_OK |
| UAP-EV-20261204184232-ae345eaf | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-04T18:42:32.697Z | HASH_OK |
| UAP-EV-20261204184233-992d906e | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-04T18:42:33.725Z | HASH_OK |
| UAP-EV-20261204184234-dd0d8550 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-04T18:42:34.754Z | HASH_OK |
| UAP-EV-20261204184235-bcf93527 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-04T18:42:35.928Z | HASH_OK |
| UAP-EV-20261204184236-6c7dd053 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-04T18:42:36.997Z | HASH_OK |
| UAP-EV-20261204184238-0eb21c95 | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-04T18:42:38.015Z | HASH_OK |
| UAP-EV-TEST-DUP-20261204184240-c751c489 | uap_tester_probe | — | 0 | 2026-12-04T18:42:40.218Z | HASH_OK |
| UAP-EV-20261204184244-fc38e977 | cli_command | uap status | 0 | 2026-12-04T18:42:44.409Z | HASH_OK |
| UAP-EV-20261204184245-11ce644e | cli_command | uap status | 0 | 2026-12-04T18:42:45.433Z | HASH_OK |
| UAP-EV-20261204184246-4a1f810b | cli_command | uap status | 0 | 2026-12-04T18:42:46.453Z | HASH_OK |
| UAP-EV-20261204184250-268d8476 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-04T18:42:50.860Z | HASH_OK |
| UAP-EV-20261204184252-09496d33 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-04T18:42:52.206Z | HASH_OK |
| UAP-EV-20261204184253-32c00f50 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-04T18:42:53.332Z | HASH_OK |
| UAP-EV-20261204184254-61007985 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-04T18:42:54.376Z | HASH_OK |
| UAP-EV-20261204184255-fc30ec1b | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-04T18:42:55.408Z | HASH_OK |
| UAP-EV-20261204184256-c7f83dc0 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-04T18:42:56.442Z | HASH_OK |
| UAP-EV-20261204184257-a6c6d4ae | real_code_repair_result | — | 0 | 2026-12-04T18:42:57.552Z | HASH_OK |
| UAP-EV-20261204184422-da3e9577 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T18:44:22.727Z | HASH_OK |
| UAP-EV-20261204184424-48895088 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T18:44:24.155Z | HASH_OK |
| UAP-EV-20261204184425-7d10d7ae | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T18:44:25.345Z | HASH_OK |
| UAP-EV-20261204184438-cf1e3238 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T18:44:38.070Z | HASH_OK |
| UAP-EV-20261204184439-54d5d26e | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T18:44:39.152Z | HASH_OK |
| UAP-EV-20261204184440-0a9c06cb | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T18:44:40.241Z | HASH_OK |
| UAP-EV-20261204184441-1fc239f5 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T18:44:41.314Z | HASH_OK |
| UAP-EV-20261204184442-55020068 | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T18:44:42.379Z | HASH_OK |
| UAP-EV-20261204184443-cb2873d0 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T18:44:43.456Z | HASH_OK |
| UAP-EV-20261204184444-0df72224 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T18:44:44.746Z | HASH_OK |
| UAP-EV-20261204184445-9074c1d8 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T18:44:45.817Z | HASH_OK |
| UAP-EV-20261204184447-5282da44 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T18:44:47.076Z | HASH_OK |
| UAP-EV-20261204184448-c7435ab3 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T18:44:48.207Z | HASH_OK |
| UAP-EV-20261204184449-9910e330 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T18:44:49.375Z | HASH_OK |
| UAP-EV-20261204184451-e0571402 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T18:44:51.684Z | HASH_OK |
| UAP-EV-20261204184452-24270446 | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T18:44:52.852Z | HASH_OK |
| UAP-EV-20261204184458-01eaef28 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T18:44:58.922Z | HASH_OK |
| UAP-EV-20261204184500-27be108c | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T18:45:00.095Z | HASH_OK |
| UAP-EV-20261204184501-2605d6a7 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T18:45:01.148Z | HASH_OK |
| UAP-EV-20261204184502-8113ffb9 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T18:45:02.403Z | HASH_OK |
| UAP-EV-20261204184503-3a19255c | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T18:45:03.538Z | HASH_OK |
| UAP-EV-20261204184504-8d99ad34 | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T18:45:04.817Z | HASH_OK |
| UAP-EV-20261204184505-5629e33b | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T18:45:05.876Z | HASH_OK |
| UAP-EV-20261204184507-171b43e0 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T18:45:07.099Z | HASH_OK |
| UAP-EV-20261204184508-f15df438 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-04T18:45:08.294Z | HASH_OK |
| UAP-EV-20261204184629-26fa455b | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T18:46:29.301Z | HASH_OK |
| UAP-EV-20261204184630-ab9d2c9c | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T18:46:30.429Z | HASH_OK |
| UAP-EV-20261204184631-5b98fecb | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T18:46:31.494Z | HASH_OK |
| UAP-EV-20261204184647-91eb848b | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T18:46:47.735Z | HASH_OK |
| UAP-EV-20261204184651-621c1902 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T18:46:51.027Z | HASH_OK |
| UAP-EV-20261204184653-9893a00a | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T18:46:53.090Z | HASH_OK |
| UAP-EV-20261204184654-616cf164 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T18:46:54.700Z | HASH_OK |
| UAP-EV-20261204184656-95df164c | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T18:46:56.467Z | HASH_OK |
| UAP-EV-20261204184657-3d4b3767 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T18:46:57.999Z | HASH_OK |
| UAP-EV-20261204184659-9851014f | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-04T18:46:59.965Z | HASH_OK |
| UAP-EV-20261204184702-dd2aa8ad | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:02.828Z | HASH_OK |
| UAP-EV-20261204184704-368df663 | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:04.473Z | HASH_OK |
| UAP-EV-20261204184706-ce2b3b6f | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:47:06.336Z | HASH_OK |
| UAP-EV-20261204184708-00f601de | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:08.922Z | HASH_OK |
| UAP-EV-20261204184710-8e24fb8b | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:10.406Z | HASH_OK |
| UAP-EV-20261204184712-0856271f | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:47:12.137Z | HASH_OK |
| UAP-EV-20261204184714-b7a27c52 | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:14.394Z | HASH_OK |
| UAP-EV-20261204184715-07b8d085 | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:15.784Z | HASH_OK |
| UAP-EV-20261204184717-f758c8f5 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:47:17.419Z | HASH_OK |
| UAP-EV-20261204184719-0708385f | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:19.714Z | HASH_OK |
| UAP-EV-20261204184721-a9337e52 | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:21.174Z | HASH_OK |
| UAP-EV-20261204184722-6347f030 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:47:22.770Z | HASH_OK |
| UAP-EV-20261204184724-dc3a9bce | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:24.970Z | HASH_OK |
| UAP-EV-20261204184726-338a89ad | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:26.337Z | HASH_OK |
| UAP-EV-20261204184727-e6a23729 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:47:27.892Z | HASH_OK |
| UAP-EV-20261204184729-ffed1086 | task_step | step:__health_step__ | 0 | 2026-12-04T18:47:29.579Z | HASH_OK |
| UAP-EV-20261204184730-daa98d9f | task_result | uap task run UAP-TASK-HEALTH-20261204184729-77957b61 | 0 | 2026-12-04T18:47:30.729Z | HASH_OK |
| UAP-EV-20261204184732-78f7f517 | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:32.104Z | HASH_OK |
| UAP-EV-20261204184733-002de36c | recovery | uap task resume UAP-TASK-INTERRUPT-20261204184732-e58bddb5 | 0 | 2026-12-04T18:47:33.341Z | HASH_OK |
| UAP-EV-20261204184734-467c2414 | task_step | step:probe.step2 | 0 | 2026-12-04T18:47:34.441Z | HASH_OK |
| UAP-EV-20261204184735-523e6f06 | task_step | step:probe.step3 | 0 | 2026-12-04T18:47:35.504Z | HASH_OK |
| UAP-EV-20261204184736-575cde1a | task_result | uap task run UAP-TASK-INTERRUPT-20261204184732-e58bddb5 | 0 | 2026-12-04T18:47:36.600Z | HASH_OK |
| UAP-EV-20261204184737-b36782d8 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204184732-e58bddb5 | 0 | 2026-12-04T18:47:37.676Z | HASH_OK |
| UAP-EV-20261204184738-847d5dcd | health_probe | evidence-engine.health() | 0 | 2026-12-04T18:47:38.721Z | HASH_OK |
| UAP-EV-20261204184740-69e28052 | task_step | step:probe.step1 | 0 | 2026-12-04T18:47:40.451Z | HASH_OK |
| UAP-EV-20261204184741-2ecaeaa3 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204184740-fbaace14 | 0 | 2026-12-04T18:47:41.629Z | HASH_OK |
| UAP-EV-20261204184742-a95f3ce1 | task_step | step:probe.step2 | 0 | 2026-12-04T18:47:42.730Z | HASH_OK |
| UAP-EV-20261204184743-06f32d8e | task_step | step:probe.step3 | 0 | 2026-12-04T18:47:43.883Z | HASH_OK |
| UAP-EV-20261204184745-f00efa36 | task_result | uap task run UAP-TASK-INTERRUPT-20261204184740-fbaace14 | 0 | 2026-12-04T18:47:45.037Z | HASH_OK |
| UAP-EV-20261204184746-69d338c9 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204184740-fbaace14 | 0 | 2026-12-04T18:47:46.121Z | HASH_OK |
| UAP-EV-20261204184747-051c9b47 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-04T18:47:47.258Z | HASH_OK |
| UAP-EV-20261204184748-9e5c90d1 | task_result | uap task run UAP-TASK-TEST-20261204184747-9dd937ea | 0 | 2026-12-04T18:47:48.365Z | HASH_OK |
| UAP-EV-20261204184749-4c741d49 | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-04T18:47:49.506Z | HASH_OK |
| UAP-EV-20261204184750-9eb38c8c | task_result | uap task run UAP-TASK-TEST-20261204184749-f4603c0d | 1 | 2026-12-04T18:47:50.630Z | HASH_OK |
| UAP-EV-TEST-20261204184751-8398db94 | uap_tester_probe | uap test | 0 | 2026-12-04T18:47:51.799Z | HASH_OK |
| UAP-EV-20261204184753-68924b0b | workflow_step | workflow:validate_environment | 0 | 2026-12-04T18:47:53.369Z | HASH_OK |
| UAP-EV-20261204184754-5d4c1ea7 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-04T18:47:54.486Z | HASH_OK |
| UAP-EV-20261204184755-11e2b471 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-04T18:47:55.531Z | HASH_OK |
| UAP-EV-20261204184756-080b109d | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-04T18:47:56.685Z | HASH_OK |
| UAP-EV-20261204184757-a4d0c86a | task_step | step:inspect_refund_state_machine | 0 | 2026-12-04T18:47:57.732Z | HASH_OK |
| UAP-EV-20261204184758-e95d74cb | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-04T18:47:58.831Z | HASH_OK |
| UAP-EV-20261204184759-7259399f | task_step | step:inspect_balance_ledger | 0 | 2026-12-04T18:47:59.930Z | HASH_OK |
| UAP-EV-20261204184800-139207aa | workflow_step | workflow:test_idempotency | 0 | 2026-12-04T18:48:00.960Z | HASH_OK |
| UAP-EV-20261204184801-35d72dc1 | task_step | step:test_idempotency | 0 | 2026-12-04T18:48:01.975Z | HASH_OK |
| UAP-EV-20261204184803-8c4c4a9d | workflow_step | workflow:test_concurrency | 0 | 2026-12-04T18:48:03.032Z | HASH_OK |
| UAP-EV-20261204184804-0ce49b3b | task_step | step:test_concurrency | 0 | 2026-12-04T18:48:04.072Z | HASH_OK |
| UAP-EV-20261204184805-0d6b5b30 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-04T18:48:05.115Z | HASH_OK |
| UAP-EV-20261204184806-eb41ce2e | task_step | step:test_duplicate_notifications | 0 | 2026-12-04T18:48:06.101Z | HASH_OK |
| UAP-EV-20261204184807-cce485c6 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-04T18:48:07.167Z | HASH_OK |
| UAP-EV-20261204184808-2dd82dc9 | task_step | step:test_failure_recovery | 0 | 2026-12-04T18:48:08.162Z | HASH_OK |
| UAP-EV-20261204184809-5294608a | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-04T18:48:09.171Z | HASH_OK |
| UAP-EV-20261204184810-d6afc74c | task_step | step:verify_reconciliation | 0 | 2026-12-04T18:48:10.151Z | HASH_OK |
| UAP-EV-20261204184811-d72af05d | task_result | uap task run UAP-TASK-20261204184754-602d9d15 | 0 | 2026-12-04T18:48:11.212Z | HASH_OK |
| UAP-EV-20261204184827-86b299b3 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-12-04T18:48:27.986Z | HASH_OK |
| UAP-EV-20261204184828-acce8b24 | cli_command | uap test --all | 1 | 2026-12-04T18:48:28.999Z | HASH_OK |
| UAP-EV-20261204185151-bc5d9a28 | cli_command | uap build | 0 | 2026-12-04T18:51:51.901Z | HASH_OK |
| UAP-EV-20261204185155-7d1d101c | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-04T18:51:55.534Z | HASH_OK |
| UAP-EV-20261204185155-4c8e9360 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-04T18:51:55.644Z | HASH_OK |
| UAP-EV-20261204185155-67bc1b9f | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-04T18:51:55.706Z | HASH_OK |
| UAP-EV-20261204185155-d5885644 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-04T18:51:55.765Z | HASH_OK |
| UAP-EV-20261204185155-01952763 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-04T18:51:55.823Z | HASH_OK |
| UAP-EV-20261204185155-70458b66 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-04T18:51:55.884Z | HASH_OK |
| UAP-EV-20261204185155-047ff5d8 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-04T18:51:55.941Z | HASH_OK |
| UAP-EV-20261204185156-46efbffa | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-04T18:51:56.000Z | HASH_OK |
| UAP-EV-20261204185156-2507ea65 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-04T18:51:56.058Z | HASH_OK |
| UAP-EV-20261204185156-f28bcd6d | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-04T18:51:56.118Z | HASH_OK |
| UAP-EV-TEST-DUP-20261204185156-4b8d2a62 | uap_tester_probe | — | 0 | 2026-12-04T18:51:56.837Z | HASH_OK |
| UAP-EV-20261204185157-944eedbc | cli_command | uap status | 0 | 2026-12-04T18:51:57.342Z | HASH_OK |
| UAP-EV-20261204185157-c2383b7b | cli_command | uap status | 0 | 2026-12-04T18:51:57.405Z | HASH_OK |
| UAP-EV-20261204185157-acbdf1ed | cli_command | uap status | 0 | 2026-12-04T18:51:57.465Z | HASH_OK |
| UAP-EV-20261204185200-c59fba4d | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-04T18:52:00.550Z | HASH_OK |
| UAP-EV-20261204185200-0f01cc11 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-04T18:52:00.656Z | HASH_OK |
| UAP-EV-20261204185200-5e39dce5 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-04T18:52:00.714Z | HASH_OK |
| UAP-EV-20261204185200-45e311ba | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-04T18:52:00.773Z | HASH_OK |
| UAP-EV-20261204185200-71466cdc | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-04T18:52:00.832Z | HASH_OK |
| UAP-EV-20261204185200-5a01a92d | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-04T18:52:00.891Z | HASH_OK |
| UAP-EV-20261204185200-9a5d54c0 | real_code_repair_result | — | 0 | 2026-12-04T18:52:00.950Z | HASH_OK |
| UAP-EV-20261204185317-23f76f6e | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T18:53:17.472Z | HASH_OK |
| UAP-EV-20261204185317-58f5b204 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T18:53:17.695Z | HASH_OK |
| UAP-EV-20261204185317-6a2a2707 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T18:53:17.797Z | HASH_OK |
| UAP-EV-20261204185331-02b14c46 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T18:53:31.584Z | HASH_OK |
| UAP-EV-20261204185331-127488fe | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T18:53:31.660Z | HASH_OK |
| UAP-EV-20261204185331-51d20ac6 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T18:53:31.738Z | HASH_OK |
| UAP-EV-20261204185331-4bcf4bed | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T18:53:31.812Z | HASH_OK |
| UAP-EV-20261204185331-467b5c85 | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T18:53:31.881Z | HASH_OK |
| UAP-EV-20261204185331-598850e9 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T18:53:31.949Z | HASH_OK |
| UAP-EV-20261204185332-15e6bae1 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T18:53:32.017Z | HASH_OK |
| UAP-EV-20261204185332-18987d7e | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T18:53:32.083Z | HASH_OK |
| UAP-EV-20261204185332-08dbfccd | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T18:53:32.308Z | HASH_OK |
| UAP-EV-20261204185332-9bac471b | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T18:53:32.373Z | HASH_OK |
| UAP-EV-20261204185332-e5a267f0 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T18:53:32.523Z | HASH_OK |
| UAP-EV-20261204185333-74311755 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T18:53:33.746Z | HASH_OK |
| UAP-EV-20261204185333-fa90cd65 | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T18:53:33.901Z | HASH_OK |
| UAP-EV-20261204185339-66949713 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T18:53:39.080Z | HASH_OK |
| UAP-EV-20261204185339-3427bd52 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T18:53:39.252Z | HASH_OK |
| UAP-EV-20261204185339-7ab084b3 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T18:53:39.323Z | HASH_OK |
| UAP-EV-20261204185339-fc8e114f | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T18:53:39.475Z | HASH_OK |
| UAP-EV-20261204185339-3272a95a | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T18:53:39.634Z | HASH_OK |
| UAP-EV-20261204185339-570c2041 | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T18:53:39.945Z | HASH_OK |
| UAP-EV-20261204185340-4ee164f3 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T18:53:40.014Z | HASH_OK |
| UAP-EV-20261204185340-1b887dd8 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T18:53:40.260Z | HASH_OK |
| UAP-EV-20261204185340-8cd24241 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-04T18:53:40.474Z | HASH_OK |
| UAP-EV-20261204185501-68905ba1 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T18:55:01.395Z | HASH_OK |
| UAP-EV-20261204185501-7eb33b7a | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T18:55:01.519Z | HASH_OK |
| UAP-EV-20261204185501-2d68470a | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T18:55:01.589Z | HASH_OK |
| UAP-EV-20261204185509-62145a25 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T18:55:09.037Z | HASH_OK |
| UAP-EV-20261204185509-56fa8b67 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T18:55:09.377Z | HASH_OK |
| UAP-EV-20261204185509-46a2af6e | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T18:55:09.458Z | HASH_OK |
| UAP-EV-20261204185509-aab5427c | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T18:55:09.601Z | HASH_OK |
| UAP-EV-20261204185509-8b710fb9 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T18:55:09.832Z | HASH_OK |
| UAP-EV-20261204185509-a25f48b1 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T18:55:09.900Z | HASH_OK |
| UAP-EV-20261204185510-fc6a5c05 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-04T18:55:10.012Z | HASH_OK |
| UAP-EV-20261204185511-36804f68 | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:11.231Z | HASH_OK |
| UAP-EV-20261204185511-4d8f236c | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:11.516Z | HASH_OK |
| UAP-EV-20261204185512-bada18ea | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:55:12.088Z | HASH_OK |
| UAP-EV-20261204185513-cf2e1121 | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:13.379Z | HASH_OK |
| UAP-EV-20261204185513-8f3d1ed3 | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:13.663Z | HASH_OK |
| UAP-EV-20261204185514-ea36f752 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:55:14.247Z | HASH_OK |
| UAP-EV-20261204185515-aa87405e | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:15.442Z | HASH_OK |
| UAP-EV-20261204185515-64d5f763 | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:15.822Z | HASH_OK |
| UAP-EV-20261204185516-c17edc21 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:55:16.408Z | HASH_OK |
| UAP-EV-20261204185517-973c78b4 | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:17.662Z | HASH_OK |
| UAP-EV-20261204185517-77ccddcf | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:17.947Z | HASH_OK |
| UAP-EV-20261204185518-205adde6 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:55:18.540Z | HASH_OK |
| UAP-EV-20261204185519-7461c011 | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:19.789Z | HASH_OK |
| UAP-EV-20261204185520-eb9bfc1e | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:20.080Z | HASH_OK |
| UAP-EV-20261204185520-dee037a9 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T18:55:20.684Z | HASH_OK |
| UAP-EV-20261204185521-e79a3862 | task_step | step:__health_step__ | 0 | 2026-12-04T18:55:21.361Z | HASH_OK |
| UAP-EV-20261204185521-732c5a91 | task_result | uap task run UAP-TASK-HEALTH-20261204185521-eb5402ff | 0 | 2026-12-04T18:55:21.541Z | HASH_OK |
| UAP-EV-20261204185521-f6186d95 | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:21.897Z | HASH_OK |
| UAP-EV-20261204185522-59bac425 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204185521-63e031c7 | 0 | 2026-12-04T18:55:22.050Z | HASH_OK |
| UAP-EV-20261204185522-b816678b | task_step | step:probe.step2 | 0 | 2026-12-04T18:55:22.157Z | HASH_OK |
| UAP-EV-20261204185522-7592b8ad | task_step | step:probe.step3 | 0 | 2026-12-04T18:55:22.240Z | HASH_OK |
| UAP-EV-20261204185522-4f77b236 | task_result | uap task run UAP-TASK-INTERRUPT-20261204185521-63e031c7 | 0 | 2026-12-04T18:55:22.386Z | HASH_OK |
| UAP-EV-20261204185522-ee254a19 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204185521-63e031c7 | 0 | 2026-12-04T18:55:22.489Z | HASH_OK |
| UAP-EV-20261204185522-aa7bb1f4 | health_probe | evidence-engine.health() | 0 | 2026-12-04T18:55:22.547Z | HASH_OK |
| UAP-EV-20261204185522-76908cc0 | task_step | step:probe.step1 | 0 | 2026-12-04T18:55:22.978Z | HASH_OK |
| UAP-EV-20261204185523-22e41070 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204185522-5c2ee9c1 | 0 | 2026-12-04T18:55:23.136Z | HASH_OK |
| UAP-EV-20261204185523-bf63c460 | task_step | step:probe.step2 | 0 | 2026-12-04T18:55:23.235Z | HASH_OK |
| UAP-EV-20261204185523-1cc53492 | task_step | step:probe.step3 | 0 | 2026-12-04T18:55:23.313Z | HASH_OK |
| UAP-EV-20261204185523-7d951f9b | task_result | uap task run UAP-TASK-INTERRUPT-20261204185522-5c2ee9c1 | 0 | 2026-12-04T18:55:23.439Z | HASH_OK |
| UAP-EV-20261204185523-5d630636 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204185522-5c2ee9c1 | 0 | 2026-12-04T18:55:23.540Z | HASH_OK |
| UAP-EV-20261204185523-0faa93d8 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-04T18:55:23.693Z | HASH_OK |
| UAP-EV-20261204185523-419e39fb | task_result | uap task run UAP-TASK-TEST-20261204185523-c9df22a7 | 0 | 2026-12-04T18:55:23.819Z | HASH_OK |
| UAP-EV-20261204185523-bd7ddee4 | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-04T18:55:23.970Z | HASH_OK |
| UAP-EV-20261204185524-3a400eeb | task_result | uap task run UAP-TASK-TEST-20261204185523-652f14d3 | 1 | 2026-12-04T18:55:24.096Z | HASH_OK |
| UAP-EV-TEST-20261204185524-ee14af2f | uap_tester_probe | uap test | 0 | 2026-12-04T18:55:24.188Z | HASH_OK |
| UAP-EV-20261204185524-4f5f73a2 | workflow_step | workflow:validate_environment | 0 | 2026-12-04T18:55:24.377Z | HASH_OK |
| UAP-EV-20261204185524-7631d4bc | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-04T18:55:24.500Z | HASH_OK |
| UAP-EV-20261204185524-9439baa3 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-04T18:55:24.556Z | HASH_OK |
| UAP-EV-20261204185524-08fef88e | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-04T18:55:24.635Z | HASH_OK |
| UAP-EV-20261204185524-b7ff781a | task_step | step:inspect_refund_state_machine | 0 | 2026-12-04T18:55:24.691Z | HASH_OK |
| UAP-EV-20261204185524-3aadbb67 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-04T18:55:24.772Z | HASH_OK |
| UAP-EV-20261204185524-780bb240 | task_step | step:inspect_balance_ledger | 0 | 2026-12-04T18:55:24.826Z | HASH_OK |
| UAP-EV-20261204185524-9fb672ad | workflow_step | workflow:test_idempotency | 0 | 2026-12-04T18:55:24.907Z | HASH_OK |
| UAP-EV-20261204185524-c6f734ac | task_step | step:test_idempotency | 0 | 2026-12-04T18:55:24.962Z | HASH_OK |
| UAP-EV-20261204185525-330b2ef0 | workflow_step | workflow:test_concurrency | 0 | 2026-12-04T18:55:25.043Z | HASH_OK |
| UAP-EV-20261204185525-d8282217 | task_step | step:test_concurrency | 0 | 2026-12-04T18:55:25.097Z | HASH_OK |
| UAP-EV-20261204185525-e658111a | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-04T18:55:25.183Z | HASH_OK |
| UAP-EV-20261204185525-8baff2c5 | task_step | step:test_duplicate_notifications | 0 | 2026-12-04T18:55:25.237Z | HASH_OK |
| UAP-EV-20261204185525-6a62f69a | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-04T18:55:25.318Z | HASH_OK |
| UAP-EV-20261204185525-6b808184 | task_step | step:test_failure_recovery | 0 | 2026-12-04T18:55:25.373Z | HASH_OK |
| UAP-EV-20261204185525-33171b98 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-04T18:55:25.530Z | HASH_OK |
| UAP-EV-20261204185525-c7852370 | task_step | step:verify_reconciliation | 0 | 2026-12-04T18:55:25.586Z | HASH_OK |
| UAP-EV-20261204185525-42ba4e93 | task_result | uap task run UAP-TASK-20261204185524-91279075 | 0 | 2026-12-04T18:55:25.710Z | HASH_OK |
| UAP-EV-20261204185537-9d035243 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-04T18:55:37.559Z | HASH_OK |
| UAP-EV-20261204185537-399c70df | cli_command | uap test --all | 0 | 2026-12-04T18:55:37.664Z | HASH_OK |
| UAP-EV-20261204185855-a7291de9 | cli_command | uap build | 0 | 2026-12-04T18:58:55.444Z | HASH_OK |
| UAP-EV-20261204185858-63f6201d | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-04T18:58:58.763Z | HASH_OK |
| UAP-EV-20261204185858-2df44b97 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-04T18:58:58.866Z | HASH_OK |
| UAP-EV-20261204185858-4f9c8635 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-04T18:58:58.921Z | HASH_OK |
| UAP-EV-20261204185858-b466dee9 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-04T18:58:58.981Z | HASH_OK |
| UAP-EV-20261204185859-e29bcd63 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-04T18:58:59.036Z | HASH_OK |
| UAP-EV-20261204185859-55201a92 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-04T18:58:59.092Z | HASH_OK |
| UAP-EV-20261204185859-cee3be01 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-04T18:58:59.151Z | HASH_OK |
| UAP-EV-20261204185859-8a983f73 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-04T18:58:59.207Z | HASH_OK |
| UAP-EV-20261204185859-f9c30f1d | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-04T18:58:59.261Z | HASH_OK |
| UAP-EV-20261204185859-a29cb4a5 | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-04T18:58:59.315Z | HASH_OK |
| UAP-EV-TEST-DUP-20261204185859-afea29b7 | uap_tester_probe | — | 0 | 2026-12-04T18:58:59.996Z | HASH_OK |
| UAP-EV-20261204185900-b995b7aa | cli_command | uap status | 0 | 2026-12-04T18:59:00.464Z | HASH_OK |
| UAP-EV-20261204185900-44b7786d | cli_command | uap status | 0 | 2026-12-04T18:59:00.519Z | HASH_OK |
| UAP-EV-20261204185900-c65c8bf7 | cli_command | uap status | 0 | 2026-12-04T18:59:00.575Z | HASH_OK |
| UAP-EV-20261204185903-911fcd86 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-04T18:59:03.537Z | HASH_OK |
| UAP-EV-20261204185903-fba47d67 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-04T18:59:03.638Z | HASH_OK |
| UAP-EV-20261204185903-d3a71109 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-04T18:59:03.694Z | HASH_OK |
| UAP-EV-20261204185903-8e9ddc00 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-04T18:59:03.752Z | HASH_OK |
| UAP-EV-20261204185903-fa2e9a45 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-04T18:59:03.812Z | HASH_OK |
| UAP-EV-20261204185903-fd7a5fc4 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-04T18:59:03.871Z | HASH_OK |
| UAP-EV-20261204185903-c092431d | real_code_repair_result | — | 0 | 2026-12-04T18:59:03.928Z | HASH_OK |
| UAP-EV-20261204190020-66618c62 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T19:00:20.984Z | HASH_OK |
| UAP-EV-20261204190021-8f0d0a7d | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T19:00:21.201Z | HASH_OK |
| UAP-EV-20261204190021-1432f705 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T19:00:21.305Z | HASH_OK |
| UAP-EV-20261204190038-989fb44e | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T19:00:38.084Z | HASH_OK |
| UAP-EV-20261204190038-ca340839 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T19:00:38.169Z | HASH_OK |
| UAP-EV-20261204190038-e4f1ef4c | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T19:00:38.257Z | HASH_OK |
| UAP-EV-20261204190038-9dd4b22f | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T19:00:38.340Z | HASH_OK |
| UAP-EV-20261204190038-19f73d49 | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T19:00:38.417Z | HASH_OK |
| UAP-EV-20261204190038-bdc29b48 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T19:00:38.496Z | HASH_OK |
| UAP-EV-20261204190038-ec55c39b | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T19:00:38.571Z | HASH_OK |
| UAP-EV-20261204190038-bb1fa288 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T19:00:38.644Z | HASH_OK |
| UAP-EV-20261204190038-c6346bf5 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T19:00:38.892Z | HASH_OK |
| UAP-EV-20261204190038-694788b9 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T19:00:38.966Z | HASH_OK |
| UAP-EV-20261204190039-eb39442f | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T19:00:39.121Z | HASH_OK |
| UAP-EV-20261204190040-0179da8f | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T19:00:40.336Z | HASH_OK |
| UAP-EV-20261204190040-aa435672 | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T19:00:40.500Z | HASH_OK |
| UAP-EV-20261204190045-7f6e3266 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T19:00:45.346Z | HASH_OK |
| UAP-EV-20261204190045-4139b399 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T19:00:45.510Z | HASH_OK |
| UAP-EV-20261204190045-50c42b23 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T19:00:45.576Z | HASH_OK |
| UAP-EV-20261204190045-2b09d73d | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T19:00:45.728Z | HASH_OK |
| UAP-EV-20261204190045-c98d3fd1 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T19:00:45.881Z | HASH_OK |
| UAP-EV-20261204190046-987cdf26 | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T19:00:46.182Z | HASH_OK |
| UAP-EV-20261204190046-ef9379e3 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T19:00:46.254Z | HASH_OK |
| UAP-EV-20261204190046-7dd14090 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T19:00:46.506Z | HASH_OK |
| UAP-EV-20261204190046-8d88387c | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-04T19:00:46.723Z | HASH_OK |
| UAP-EV-20261204190206-2402f90d | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T19:02:06.631Z | HASH_OK |
| UAP-EV-20261204190206-0d4edfea | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T19:02:06.755Z | HASH_OK |
| UAP-EV-20261204190206-6ef712f6 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T19:02:06.827Z | HASH_OK |
| UAP-EV-20261204190214-504e9b9a | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T19:02:14.336Z | HASH_OK |
| UAP-EV-20261204190214-014fe396 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T19:02:14.668Z | HASH_OK |
| UAP-EV-20261204190214-5d487938 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T19:02:14.752Z | HASH_OK |
| UAP-EV-20261204190214-1954703d | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T19:02:14.897Z | HASH_OK |
| UAP-EV-20261204190215-d8cadf08 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T19:02:15.104Z | HASH_OK |
| UAP-EV-20261204190215-3a482be9 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T19:02:15.172Z | HASH_OK |
| UAP-EV-20261204190215-7953b669 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-04T19:02:15.280Z | HASH_OK |
| UAP-EV-20261204190216-0be86478 | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:16.517Z | HASH_OK |
| UAP-EV-20261204190216-c1b41430 | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:16.815Z | HASH_OK |
| UAP-EV-20261204190217-c8fd19c1 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T19:02:17.422Z | HASH_OK |
| UAP-EV-20261204190218-edab1a52 | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:18.837Z | HASH_OK |
| UAP-EV-20261204190219-ee0f1fd8 | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:19.130Z | HASH_OK |
| UAP-EV-20261204190219-6bd36778 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T19:02:19.743Z | HASH_OK |
| UAP-EV-20261204190220-8266bb5c | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:20.994Z | HASH_OK |
| UAP-EV-20261204190221-f02fb16a | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:21.285Z | HASH_OK |
| UAP-EV-20261204190221-fe44d97b | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T19:02:21.915Z | HASH_OK |
| UAP-EV-20261204190223-5432c385 | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:23.229Z | HASH_OK |
| UAP-EV-20261204190223-44a3dcae | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:23.531Z | HASH_OK |
| UAP-EV-20261204190224-6c8ddf16 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T19:02:24.170Z | HASH_OK |
| UAP-EV-20261204190225-d2614086 | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:25.467Z | HASH_OK |
| UAP-EV-20261204190225-f6ba0cc2 | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:25.768Z | HASH_OK |
| UAP-EV-20261204190226-e7830afa | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T19:02:26.407Z | HASH_OK |
| UAP-EV-20261204190227-490c8d31 | task_step | step:__health_step__ | 0 | 2026-12-04T19:02:27.083Z | HASH_OK |
| UAP-EV-20261204190227-b22461d7 | task_result | uap task run UAP-TASK-HEALTH-20261204190227-e149488c | 0 | 2026-12-04T19:02:27.267Z | HASH_OK |
| UAP-EV-20261204190227-19686b58 | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:27.632Z | HASH_OK |
| UAP-EV-20261204190227-201899f5 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204190227-6af4b105 | 0 | 2026-12-04T19:02:27.792Z | HASH_OK |
| UAP-EV-20261204190227-64e8ac14 | task_step | step:probe.step2 | 0 | 2026-12-04T19:02:27.902Z | HASH_OK |
| UAP-EV-20261204190227-ff9a41ab | task_step | step:probe.step3 | 0 | 2026-12-04T19:02:27.983Z | HASH_OK |
| UAP-EV-20261204190228-4a162e80 | task_result | uap task run UAP-TASK-INTERRUPT-20261204190227-6af4b105 | 0 | 2026-12-04T19:02:28.116Z | HASH_OK |
| UAP-EV-20261204190228-9c500b7d | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204190227-6af4b105 | 0 | 2026-12-04T19:02:28.221Z | HASH_OK |
| UAP-EV-20261204190228-4b2e7c34 | health_probe | evidence-engine.health() | 0 | 2026-12-04T19:02:28.281Z | HASH_OK |
| UAP-EV-20261204190228-78b5bdea | task_step | step:probe.step1 | 0 | 2026-12-04T19:02:28.716Z | HASH_OK |
| UAP-EV-20261204190228-9f416670 | recovery | uap task resume UAP-TASK-INTERRUPT-20261204190228-04d31615 | 0 | 2026-12-04T19:02:28.875Z | HASH_OK |
| UAP-EV-20261204190228-0a3a4b2b | task_step | step:probe.step2 | 0 | 2026-12-04T19:02:28.980Z | HASH_OK |
| UAP-EV-20261204190229-28560882 | task_step | step:probe.step3 | 0 | 2026-12-04T19:02:29.060Z | HASH_OK |
| UAP-EV-20261204190229-52a53d39 | task_result | uap task run UAP-TASK-INTERRUPT-20261204190228-04d31615 | 0 | 2026-12-04T19:02:29.192Z | HASH_OK |
| UAP-EV-20261204190229-f8060240 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261204190228-04d31615 | 0 | 2026-12-04T19:02:29.380Z | HASH_OK |
| UAP-EV-20261204190229-bea35d3a | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-04T19:02:29.544Z | HASH_OK |
| UAP-EV-20261204190229-34c1ff64 | task_result | uap task run UAP-TASK-TEST-20261204190229-6c9e2acb | 0 | 2026-12-04T19:02:29.676Z | HASH_OK |
| UAP-EV-20261204190229-a77ca3bc | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-04T19:02:29.836Z | HASH_OK |
| UAP-EV-20261204190229-8a863528 | task_result | uap task run UAP-TASK-TEST-20261204190229-e1b0ba10 | 1 | 2026-12-04T19:02:29.971Z | HASH_OK |
| UAP-EV-TEST-20261204190230-768e0a38 | uap_tester_probe | uap test | 0 | 2026-12-04T19:02:30.069Z | HASH_OK |
| UAP-EV-20261204190230-5cb322db | workflow_step | workflow:validate_environment | 0 | 2026-12-04T19:02:30.285Z | HASH_OK |
| UAP-EV-20261204190230-01ca38f6 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-04T19:02:30.415Z | HASH_OK |
| UAP-EV-20261204190230-4b573f19 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-04T19:02:30.470Z | HASH_OK |
| UAP-EV-20261204190230-a5b5a706 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-04T19:02:30.554Z | HASH_OK |
| UAP-EV-20261204190230-c694d0f0 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-04T19:02:30.610Z | HASH_OK |
| UAP-EV-20261204190230-72e9eb61 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-04T19:02:30.695Z | HASH_OK |
| UAP-EV-20261204190230-481736e7 | task_step | step:inspect_balance_ledger | 0 | 2026-12-04T19:02:30.752Z | HASH_OK |
| UAP-EV-20261204190230-e80b19e8 | workflow_step | workflow:test_idempotency | 0 | 2026-12-04T19:02:30.837Z | HASH_OK |
| UAP-EV-20261204190230-5fb7d32a | task_step | step:test_idempotency | 0 | 2026-12-04T19:02:30.894Z | HASH_OK |
| UAP-EV-20261204190230-769603e9 | workflow_step | workflow:test_concurrency | 0 | 2026-12-04T19:02:30.978Z | HASH_OK |
| UAP-EV-20261204190231-de07a129 | task_step | step:test_concurrency | 0 | 2026-12-04T19:02:31.033Z | HASH_OK |
| UAP-EV-20261204190231-2df0d574 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-04T19:02:31.117Z | HASH_OK |
| UAP-EV-20261204190231-6076ae15 | task_step | step:test_duplicate_notifications | 0 | 2026-12-04T19:02:31.172Z | HASH_OK |
| UAP-EV-20261204190231-069cb223 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-04T19:02:31.256Z | HASH_OK |
| UAP-EV-20261204190231-2b92e4da | task_step | step:test_failure_recovery | 0 | 2026-12-04T19:02:31.313Z | HASH_OK |
| UAP-EV-20261204190231-d0a90601 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-04T19:02:31.399Z | HASH_OK |
| UAP-EV-20261204190231-538eeff5 | task_step | step:verify_reconciliation | 0 | 2026-12-04T19:02:31.455Z | HASH_OK |
| UAP-EV-20261204190231-1c73aa07 | task_result | uap task run UAP-TASK-20261204190230-942bb560 | 0 | 2026-12-04T19:02:31.589Z | HASH_OK |
| UAP-EV-20261204190245-cc41f311 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-04T19:02:45.354Z | HASH_OK |
| UAP-EV-20261204190245-f6bdddee | cli_command | uap test --all | 0 | 2026-12-04T19:02:45.459Z | HASH_OK |
| UAP-EV-20261204190444-ff76d0cd | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T19:04:44.802Z | HASH_OK |
| UAP-EV-20261204190445-445c9e7d | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T19:04:45.021Z | HASH_OK |
| UAP-EV-20261204190445-9cb62662 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T19:04:45.127Z | HASH_OK |
| UAP-EV-20261204190502-aa6cdb14 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T19:05:02.088Z | HASH_OK |
| UAP-EV-20261204190502-d08cde25 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T19:05:02.168Z | HASH_OK |
| UAP-EV-20261204190502-1a349a72 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T19:05:02.249Z | HASH_OK |
| UAP-EV-20261204190502-863ce118 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T19:05:02.326Z | HASH_OK |
| UAP-EV-20261204190502-7251f09d | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T19:05:02.397Z | HASH_OK |
| UAP-EV-20261204190502-34f67146 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T19:05:02.467Z | HASH_OK |
| UAP-EV-20261204190502-c1726e07 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T19:05:02.537Z | HASH_OK |
| UAP-EV-20261204190502-efd57e5a | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T19:05:02.605Z | HASH_OK |
| UAP-EV-20261204190502-a7bcbd07 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T19:05:02.836Z | HASH_OK |
| UAP-EV-20261204190502-20a26f48 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T19:05:02.903Z | HASH_OK |
| UAP-EV-20261204190503-e5926c10 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T19:05:03.055Z | HASH_OK |
| UAP-EV-20261204190504-c5d69f71 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T19:05:04.260Z | HASH_OK |
| UAP-EV-20261204190504-d2ce7aa6 | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T19:05:04.417Z | HASH_OK |
| UAP-EV-20261204190508-04013eb1 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T19:05:08.470Z | HASH_OK |
| UAP-EV-20261204190508-eade3d76 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T19:05:08.635Z | HASH_OK |
| UAP-EV-20261204190508-906b10b9 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T19:05:08.702Z | HASH_OK |
| UAP-EV-20261204190508-1fb02c52 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T19:05:08.852Z | HASH_OK |
| UAP-EV-20261204190509-88c38a65 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T19:05:09.007Z | HASH_OK |
| UAP-EV-20261204190509-507a3674 | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T19:05:09.301Z | HASH_OK |
| UAP-EV-20261204190509-22123877 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T19:05:09.367Z | HASH_OK |
| UAP-EV-20261204190509-04dd3440 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T19:05:09.605Z | HASH_OK |
| UAP-EV-20261204190509-8574f217 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-04T19:05:09.806Z | HASH_OK |
| UAP-EV-20261204190628-4c655968 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T19:06:28.979Z | HASH_OK |
| UAP-EV-20261204190629-b900cf80 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T19:06:29.104Z | HASH_OK |
| UAP-EV-20261204190629-d8e6d7de | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T19:06:29.176Z | HASH_OK |
| UAP-EV-20261204190636-f08414fe | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T19:06:36.600Z | HASH_OK |
| UAP-EV-20261204190636-8d6eeaf8 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T19:06:36.938Z | HASH_OK |
| UAP-EV-20261204190637-54f01ac0 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T19:06:37.026Z | HASH_OK |
| UAP-EV-20261204190637-12c57ec5 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T19:06:37.174Z | HASH_OK |
| UAP-EV-20261204190637-ee98e080 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T19:06:37.389Z | HASH_OK |
| UAP-EV-20261204190637-2d25dc09 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T19:06:37.458Z | HASH_OK |
| UAP-EV-20261204190637-914b6622 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-04T19:06:37.564Z | HASH_OK |
| UAP-EV-20261204190638-431be99b | task_step | step:probe.step1 | 0 | 2026-12-04T19:06:38.872Z | HASH_OK |
| UAP-EV-20261204190639-f53cf502 | task_step | step:probe.step1 | 0 | 2026-12-04T19:06:39.187Z | HASH_OK |
| UAP-EV-20261204190639-6d33c4cd | requirement_behavior_probe | behavior-suite | 0 | 2026-12-04T19:06:39.847Z | HASH_OK |
| UAP-EV-20261204190707-b6630fe3 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T19:07:07.857Z | HASH_OK |
| UAP-EV-20261204190709-b0943f04 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T19:07:09.309Z | HASH_OK |
| UAP-EV-20261204190710-700992fc | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T19:07:10.456Z | HASH_OK |
| UAP-EV-20261204190729-1cc33d7f | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T19:07:29.921Z | HASH_OK |
| UAP-EV-20261204190731-9fdc188a | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T19:07:31.230Z | HASH_OK |
| UAP-EV-20261204190732-4c337a26 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T19:07:32.440Z | HASH_OK |
| UAP-EV-20261204190733-73664b7a | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T19:07:33.565Z | HASH_OK |
| UAP-EV-20261204190734-c3f2b04d | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T19:07:34.679Z | HASH_OK |
| UAP-EV-20261204190735-9518c9b4 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T19:07:35.793Z | HASH_OK |
| UAP-EV-20261204190736-feca168c | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T19:07:36.927Z | HASH_OK |
| UAP-EV-20261204190738-d3bb9b3c | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T19:07:38.093Z | HASH_OK |
| UAP-EV-20261204190739-64c83a8f | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T19:07:39.387Z | HASH_OK |
| UAP-EV-20261204190740-1582f03b | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T19:07:40.501Z | HASH_OK |
| UAP-EV-20261204190741-88ec50d6 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T19:07:41.696Z | HASH_OK |
| UAP-EV-20261204190743-8a6da168 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T19:07:43.876Z | HASH_OK |
| UAP-EV-20261204190745-c6f2e600 | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T19:07:45.068Z | HASH_OK |
| UAP-EV-20261204190750-6cc6e3f3 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T19:07:50.271Z | HASH_OK |
| UAP-EV-20261204190751-42b78866 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T19:07:51.485Z | HASH_OK |
| UAP-EV-20261204190752-2ed77354 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T19:07:52.622Z | HASH_OK |
| UAP-EV-20261204190753-62446fb7 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T19:07:53.832Z | HASH_OK |
| UAP-EV-20261204190755-16e3b216 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T19:07:55.036Z | HASH_OK |
| UAP-EV-20261204190756-9dee2a02 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T19:07:56.362Z | HASH_OK |
| UAP-EV-20261204190757-d29f889d | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T19:07:57.481Z | HASH_OK |
| UAP-EV-20261204190759-3e2ab8f7 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-04T19:07:59.153Z | HASH_OK |
| UAP-EV-20261204190800-cf5455d9 | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T19:08:00.515Z | HASH_OK |
| UAP-EV-20261204190801-6824c256 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T19:08:01.625Z | HASH_OK |
| UAP-EV-20261204190802-b27daa2c | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T19:08:02.910Z | HASH_OK |
| UAP-EV-20261204190804-45e12fda | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-04T19:08:04.170Z | HASH_OK |
| UAP-EV-20261204190925-87440be3 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T19:09:25.161Z | HASH_OK |
| UAP-EV-20261204190926-afdc44d2 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T19:09:26.513Z | HASH_OK |
| UAP-EV-20261204190927-f71c8502 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T19:09:27.668Z | HASH_OK |
| UAP-EV-20261204190936-41ba06de | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T19:09:36.609Z | HASH_OK |
| UAP-EV-20261204190938-3c641507 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T19:09:38.023Z | HASH_OK |
| UAP-EV-20261204190939-55378c16 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T19:09:39.167Z | HASH_OK |
| UAP-EV-20261204190940-ed37db87 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T19:09:40.405Z | HASH_OK |
| UAP-EV-20261204190942-c3bbd1cb | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-04T19:09:42.224Z | HASH_OK |
| UAP-EV-20261204190943-7320328d | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-04T19:09:43.406Z | HASH_OK |
| UAP-EV-20261204190946-97a17726 | cli_command | uap validate --all | 1 | 2026-12-04T19:09:46.032Z | HASH_OK |
| UAP-EV-20261205023733-0b0efcd6 | cli_command | uap status | 0 | 2026-12-05T02:37:33.207Z | HASH_OK |
| UAP-EV-20261205024012-4bebb8e2 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T02:40:12.593Z | HASH_OK |
| UAP-EV-20261205024014-2938d80a | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T02:40:14.251Z | HASH_OK |
| UAP-EV-20261205024015-94da6e42 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T02:40:15.347Z | HASH_OK |
| UAP-EV-20261205024041-2a92e641 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T02:40:41.042Z | HASH_OK |
| UAP-EV-20261205024042-7589dcc6 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T02:40:42.435Z | HASH_OK |
| UAP-EV-20261205024043-2eb032db | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T02:40:43.582Z | HASH_OK |
| UAP-EV-20261205024045-68f2bb81 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T02:40:45.134Z | HASH_OK |
| UAP-EV-20261205024046-17a86de3 | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T02:40:46.365Z | HASH_OK |
| UAP-EV-20261205024047-ca4e4dfe | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T02:40:47.519Z | HASH_OK |
| UAP-EV-20261205024048-402902f8 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T02:40:48.815Z | HASH_OK |
| UAP-EV-20261205024050-6673ff10 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T02:40:50.021Z | HASH_OK |
| UAP-EV-20261205024051-210027c0 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T02:40:51.539Z | HASH_OK |
| UAP-EV-20261205024052-8f6295d4 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T02:40:52.680Z | HASH_OK |
| UAP-EV-20261205024054-5cfb2ca0 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T02:40:54.170Z | HASH_OK |
| UAP-EV-20261205024056-c5762a2f | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T02:40:56.489Z | HASH_OK |
| UAP-EV-20261205024057-d558fc5f | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T02:40:57.819Z | HASH_OK |
| UAP-EV-20261205024105-d7dca77b | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-05T02:41:05.706Z | HASH_OK |
| UAP-EV-20261205024107-1c148bbc | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T02:41:07.129Z | HASH_OK |
| UAP-EV-20261205024108-f349a9b9 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T02:41:08.175Z | HASH_OK |
| UAP-EV-20261205024109-7838058f | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T02:41:09.568Z | HASH_OK |
| UAP-EV-20261205024110-d78269d3 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T02:41:10.687Z | HASH_OK |
| UAP-EV-20261205024111-ac22c979 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T02:41:11.980Z | HASH_OK |
| UAP-EV-20261205024113-cb7bd853 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T02:41:13.149Z | HASH_OK |
| UAP-EV-20261205024114-fddefafc | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-05T02:41:14.600Z | HASH_OK |
| UAP-EV-20261205024116-5b2a72ff | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T02:41:16.031Z | HASH_OK |
| UAP-EV-20261205024117-720f063a | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T02:41:17.252Z | HASH_OK |
| UAP-EV-20261205024118-376a3426 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T02:41:18.663Z | HASH_OK |
| UAP-EV-20261205024119-6cdb512e | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-05T02:41:19.840Z | HASH_OK |
| UAP-EV-20261205024243-92a092e6 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-05T02:42:43.011Z | HASH_OK |
| UAP-EV-20261205024244-614f2b49 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T02:42:44.312Z | HASH_OK |
| UAP-EV-20261205024245-953fc7eb | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T02:42:45.509Z | HASH_OK |
| UAP-EV-20261205024257-3d1a2cf8 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-05T02:42:57.669Z | HASH_OK |
| UAP-EV-20261205024300-40ae2b49 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T02:43:00.750Z | HASH_OK |
| UAP-EV-20261205024302-939348bd | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T02:43:02.669Z | HASH_OK |
| UAP-EV-20261205024304-4160f2d8 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T02:43:04.476Z | HASH_OK |
| UAP-EV-20261205024306-b773b986 | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-05T02:43:06.737Z | HASH_OK |
| UAP-EV-20261205024308-b847a4e2 | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-05T02:43:08.495Z | HASH_OK |
| UAP-EV-20261205024310-4a398d3c | cli_command | uap validate --all | 1 | 2026-12-05T02:43:10.954Z | HASH_OK |
| UAP-EV-20261205092256-a54dd53d | cli_command | uap status | 0 | 2026-12-05T09:22:56.834Z | HASH_OK |
| UAP-EV-20261205092339-1b59f8be | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T09:23:39.777Z | HASH_OK |
| UAP-EV-20261205092342-40b0c01a | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T09:23:42.291Z | HASH_OK |
| UAP-EV-20261205092344-36604270 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T09:23:44.806Z | HASH_OK |
| UAP-EV-20261205092508-71411686 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T09:25:08.017Z | HASH_OK |
| UAP-EV-20261205092509-5c6541f7 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T09:25:09.730Z | HASH_OK |
| UAP-EV-20261205092511-2d565ebb | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T09:25:11.645Z | HASH_OK |
| UAP-EV-20261205092513-44719388 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T09:25:13.551Z | HASH_OK |
| UAP-EV-20261205092515-5f9cb175 | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T09:25:15.391Z | HASH_OK |
| UAP-EV-20261205092517-4ba7902a | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T09:25:17.047Z | HASH_OK |
| UAP-EV-20261205092518-0a029d05 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T09:25:18.703Z | HASH_OK |
| UAP-EV-20261205092520-4ff07590 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T09:25:20.524Z | HASH_OK |
| UAP-EV-20261205092522-181c3e7b | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T09:25:22.878Z | HASH_OK |
| UAP-EV-20261205092524-1d27012e | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T09:25:24.759Z | HASH_OK |
| UAP-EV-20261205092527-0468ea20 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T09:25:27.074Z | HASH_OK |
| UAP-EV-20261205092533-159a996a | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T09:25:33.146Z | HASH_OK |
| UAP-EV-20261205092535-86198126 | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T09:25:35.351Z | HASH_OK |
| UAP-EV-20261205092556-d94d1e4f | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-05T09:25:56.373Z | HASH_OK |
| UAP-EV-20261205092558-9236f220 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T09:25:58.267Z | HASH_OK |
| UAP-EV-20261205092600-c961e193 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T09:26:00.095Z | HASH_OK |
| UAP-EV-20261205092601-9e4a2a4b | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T09:26:01.966Z | HASH_OK |
| UAP-EV-20261205092603-5868c99d | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T09:26:03.346Z | HASH_OK |
| UAP-EV-20261205092604-874480d5 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T09:26:04.783Z | HASH_OK |
| UAP-EV-20261205092605-10601630 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T09:26:05.765Z | HASH_OK |
| UAP-EV-20261205092607-e9c7b75d | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-05T09:26:07.613Z | HASH_OK |
| UAP-EV-20261205092609-76fadf5a | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T09:26:09.946Z | HASH_OK |
| UAP-EV-20261205092611-d545ea90 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T09:26:11.241Z | HASH_OK |
| UAP-EV-20261205092612-e2716ea0 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T09:26:12.617Z | HASH_OK |
| UAP-EV-20261205092613-1175b687 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-05T09:26:13.771Z | HASH_OK |
| UAP-EV-20261205092747-6efe9702 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-05T09:27:47.423Z | HASH_OK |
| UAP-EV-20261205092749-477f027c | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T09:27:49.168Z | HASH_OK |
| UAP-EV-20261205092750-a49ec387 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T09:27:50.361Z | HASH_OK |
| UAP-EV-20261205092814-cc7f59d9 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-05T09:28:14.931Z | HASH_OK |
| UAP-EV-20261205092816-ab93e459 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T09:28:16.810Z | HASH_OK |
| UAP-EV-20261205092818-777326dd | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T09:28:18.154Z | HASH_OK |
| UAP-EV-20261205092819-333db105 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T09:28:19.527Z | HASH_OK |
| UAP-EV-20261205092822-9ee14ef8 | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-05T09:28:22.752Z | HASH_OK |
| UAP-EV-20261205092824-794d976c | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-05T09:28:24.034Z | HASH_OK |
| UAP-EV-20261205092825-5acdcbd6 | cli_command | uap validate --all | 1 | 2026-12-05T09:28:25.696Z | HASH_OK |
| UAP-EV-20261205105222-ad37ef6f | cli_command | uap status | 0 | 2026-12-05T10:52:22.456Z | HASH_OK |
| UAP-EV-20261205105223-050f336e | task_step | step:__health_step__ | 0 | 2026-12-05T10:52:23.638Z | HASH_OK |
| UAP-EV-20261205105224-c7ba7621 | task_result | uap task run UAP-TASK-HEALTH-20261205105223-84701b22 | 0 | 2026-12-05T10:52:24.465Z | HASH_OK |
| UAP-EV-20261205105225-27962e11 | task_step | step:probe.step1 | 0 | 2026-12-05T10:52:25.477Z | HASH_OK |
| UAP-EV-20261205105226-3917fe7f | recovery | uap task resume UAP-TASK-INTERRUPT-20261205105225-9ea8d32b | 0 | 2026-12-05T10:52:26.294Z | HASH_OK |
| UAP-EV-20261205105227-3cb2652c | task_step | step:probe.step2 | 0 | 2026-12-05T10:52:27.064Z | HASH_OK |
| UAP-EV-20261205105227-6c688f6e | task_step | step:probe.step3 | 0 | 2026-12-05T10:52:27.797Z | HASH_OK |
| UAP-EV-20261205105228-dfd729bd | task_result | uap task run UAP-TASK-INTERRUPT-20261205105225-9ea8d32b | 0 | 2026-12-05T10:52:28.580Z | HASH_OK |
| UAP-EV-20261205105229-bd295668 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261205105225-9ea8d32b | 0 | 2026-12-05T10:52:29.331Z | HASH_OK |
| UAP-EV-20261205105230-c04a1ae8 | health_probe | evidence-engine.health() | 0 | 2026-12-05T10:52:30.051Z | HASH_OK |
| UAP-EV-20261205105231-111dbe6b | runtime_start | uap doctor | 0 | 2026-12-05T10:52:31.175Z | HASH_OK |
| UAP-EV-20261205105232-651eca17 | task_step | step:probe.step1 | 0 | 2026-12-05T10:52:32.070Z | HASH_OK |
| UAP-EV-20261205105232-655597eb | recovery | uap task resume UAP-TASK-INTERRUPT-20261205105231-1fe78241 | 0 | 2026-12-05T10:52:32.868Z | HASH_OK |
| UAP-EV-20261205105233-1acc733c | task_step | step:probe.step2 | 0 | 2026-12-05T10:52:33.617Z | HASH_OK |
| UAP-EV-20261205105234-82a614c5 | task_step | step:probe.step3 | 0 | 2026-12-05T10:52:34.346Z | HASH_OK |
| UAP-EV-20261205105235-832fda49 | task_result | uap task run UAP-TASK-INTERRUPT-20261205105231-1fe78241 | 0 | 2026-12-05T10:52:35.119Z | HASH_OK |
| UAP-EV-20261205105235-d1330f4e | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261205105231-1fe78241 | 0 | 2026-12-05T10:52:35.850Z | HASH_OK |
| UAP-EV-20261205105236-7cd62fbf | cli_command | uap doctor | 0 | 2026-12-05T10:52:36.734Z | HASH_OK |
| UAP-EV-20261205105249-49bcb3a8 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T10:52:49.925Z | HASH_OK |
| UAP-EV-20261205105250-41d3e0f4 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T10:52:50.832Z | HASH_OK |
| UAP-EV-20261205105251-952abb45 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T10:52:51.528Z | HASH_OK |
| UAP-EV-20261205105311-1f556e9e | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T10:53:11.195Z | HASH_OK |
| UAP-EV-20261205105311-95d04259 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T10:53:11.875Z | HASH_OK |
| UAP-EV-20261205105312-d0d7531b | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T10:53:12.563Z | HASH_OK |
| UAP-EV-20261205105313-f94320f6 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T10:53:13.230Z | HASH_OK |
| UAP-EV-20261205105313-5433daf6 | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T10:53:13.942Z | HASH_OK |
| UAP-EV-20261205105314-94d0d399 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T10:53:14.703Z | HASH_OK |
| UAP-EV-20261205105315-dd62db20 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T10:53:15.483Z | HASH_OK |
| UAP-EV-20261205105316-3a22b70f | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T10:53:16.230Z | HASH_OK |
| UAP-EV-20261205105317-9a7a24f9 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T10:53:17.134Z | HASH_OK |
| UAP-EV-20261205105317-2f8db7c2 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T10:53:17.819Z | HASH_OK |
| UAP-EV-20261205105318-462192db | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T10:53:18.568Z | HASH_OK |
| UAP-EV-20261205105320-b1740aec | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T10:53:20.199Z | HASH_OK |
| UAP-EV-20261205105320-71b7db78 | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T10:53:20.923Z | HASH_OK |
| UAP-EV-20261205105326-e2f0f703 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-05T10:53:26.061Z | HASH_OK |
| UAP-EV-20261205105326-e382f555 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T10:53:26.823Z | HASH_OK |
| UAP-EV-20261205105327-8e934174 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T10:53:27.497Z | HASH_OK |
| UAP-EV-20261205105328-934f90ea | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T10:53:28.243Z | HASH_OK |
| UAP-EV-20261205105328-c89c9028 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T10:53:28.991Z | HASH_OK |
| UAP-EV-20261205105329-4f8df4c0 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T10:53:29.866Z | HASH_OK |
| UAP-EV-20261205105330-be38641c | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T10:53:30.534Z | HASH_OK |
| UAP-EV-20261205105331-417212ae | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-05T10:53:31.452Z | HASH_OK |
| UAP-EV-20261205105332-041f921e | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T10:53:32.329Z | HASH_OK |
| UAP-EV-20261205105333-24fcc4fa | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T10:53:33.025Z | HASH_OK |
| UAP-EV-20261205105334-57d6a921 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T10:53:34.256Z | HASH_OK |
| UAP-EV-20261205105335-820f5b8c | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-05T10:53:35.226Z | HASH_OK |
| UAP-EV-20261205105455-7b0731b5 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-05T10:54:55.882Z | HASH_OK |
| UAP-EV-20261205105456-aebcb01c | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T10:54:56.725Z | HASH_OK |
| UAP-EV-20261205105457-01d79c8d | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T10:54:57.364Z | HASH_OK |
| UAP-EV-20261205105504-f712c904 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-05T10:55:04.873Z | HASH_OK |
| UAP-EV-20261205105505-af200d19 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T10:55:05.865Z | HASH_OK |
| UAP-EV-20261205105506-665ef868 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T10:55:06.519Z | HASH_OK |
| UAP-EV-20261205105507-b91efbc3 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T10:55:07.231Z | HASH_OK |
| UAP-EV-20261205105508-a78e0c0f | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-05T10:55:08.681Z | HASH_OK |
| UAP-EV-20261205105509-3f816fd9 | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-05T10:55:09.416Z | HASH_OK |
| UAP-EV-20261205105510-20679068 | cli_command | uap validate --all | 1 | 2026-12-05T10:55:10.349Z | HASH_OK |
| UAP-EV-20261205105519-09bacac4 | cli_command | uap --help | 0 | 2026-12-05T10:55:19.437Z | HASH_OK |
| UAP-EV-20261205110435-0df20de8 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T11:04:35.254Z | HASH_OK |
| UAP-EV-20261205110436-eda24414 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T11:04:36.401Z | HASH_OK |
| UAP-EV-20261205110437-1d15d594 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T11:04:37.157Z | HASH_OK |
| UAP-EV-20261205110457-e4c42e3c | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T11:04:57.422Z | HASH_OK |
| UAP-EV-20261205110458-133860e8 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T11:04:58.079Z | HASH_OK |
| UAP-EV-20261205110458-b2327a9d | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T11:04:58.740Z | HASH_OK |
| UAP-EV-20261205110459-3f123c50 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T11:04:59.399Z | HASH_OK |
| UAP-EV-20261205110500-51da7467 | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T11:05:00.128Z | HASH_OK |
| UAP-EV-20261205110500-d9e6897f | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T11:05:00.782Z | HASH_OK |
| UAP-EV-20261205110501-2b97820c | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T11:05:01.427Z | HASH_OK |
| UAP-EV-20261205110502-805e7b57 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T11:05:02.069Z | HASH_OK |
| UAP-EV-20261205110502-2ee8300b | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T11:05:02.849Z | HASH_OK |
| UAP-EV-20261205110503-314e3207 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T11:05:03.501Z | HASH_OK |
| UAP-EV-20261205110504-86f1d260 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T11:05:04.219Z | HASH_OK |
| UAP-EV-20261205110505-3c7c177e | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T11:05:05.802Z | HASH_OK |
| UAP-EV-20261205110506-9684ad5a | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T11:05:06.519Z | HASH_OK |
| UAP-EV-20261205110510-724ec810 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-05T11:05:10.755Z | HASH_OK |
| UAP-EV-20261205110511-e4b428b8 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T11:05:11.483Z | HASH_OK |
| UAP-EV-20261205110512-86353f7e | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T11:05:12.151Z | HASH_OK |
| UAP-EV-20261205110512-cea83e50 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T11:05:12.908Z | HASH_OK |
| UAP-EV-20261205110513-26666edf | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T11:05:13.630Z | HASH_OK |
| UAP-EV-20261205110514-4a438a85 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T11:05:14.417Z | HASH_OK |
| UAP-EV-20261205110515-ab14665e | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T11:05:15.108Z | HASH_OK |
| UAP-EV-20261205110516-82c091c2 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-05T11:05:16.018Z | HASH_OK |
| UAP-EV-20261205110516-5af4dd9b | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T11:05:16.917Z | HASH_OK |
| UAP-EV-20261205110517-50bf761e | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T11:05:17.568Z | HASH_OK |
| UAP-EV-20261205110518-5286a22a | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T11:05:18.307Z | HASH_OK |
| UAP-EV-20261205110519-10fad090 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-05T11:05:19.072Z | HASH_OK |
| UAP-EV-20261205110641-39da2cb4 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-05T11:06:41.370Z | HASH_OK |
| UAP-EV-20261205110642-378c3a22 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T11:06:42.310Z | HASH_OK |
| UAP-EV-20261205110643-bf369d87 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T11:06:43.040Z | HASH_OK |
| UAP-EV-20261205110651-dde7f7e0 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-05T11:06:51.407Z | HASH_OK |
| UAP-EV-20261205110652-14bfe304 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T11:06:52.393Z | HASH_OK |
| UAP-EV-20261205110653-4b2ae30c | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T11:06:53.523Z | HASH_OK |
| UAP-EV-20261205110654-4bbad092 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T11:06:54.322Z | HASH_OK |
| UAP-EV-20261205110655-6e1fbfbd | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-05T11:06:55.751Z | HASH_OK |
| UAP-EV-20261205110656-746c88df | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-05T11:06:56.531Z | HASH_OK |
| UAP-EV-20261205110657-302fc1f5 | cli_command | uap validate --all | 1 | 2026-12-05T11:06:57.474Z | HASH_OK |
| UAP-EV-20261205110706-8fdf1b18 | cli_command | uap execution show | 0 | 2026-12-05T11:07:06.944Z | HASH_OK |
| UAP-EV-20261205143132-b6ab08f0 | cli_command | uap build | 1 | 2026-12-05T14:31:32.225Z | HASH_OK |
| UAP-EV-20261205143611-0817e35e | cli_command | uap build | 0 | 2026-12-05T14:36:11.701Z | HASH_OK |
| UAP-EV-20261205143614-974e86e8 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-05T14:36:14.983Z | HASH_OK |
| UAP-EV-20261205143615-b5f1676f | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-05T14:36:15.103Z | HASH_OK |
| UAP-EV-20261205143615-ca6a039e | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-05T14:36:15.167Z | HASH_OK |
| UAP-EV-20261205143615-1aa0dbca | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-05T14:36:15.233Z | HASH_OK |
| UAP-EV-20261205143615-3d32d24c | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-05T14:36:15.294Z | HASH_OK |
| UAP-EV-20261205143615-75fad8a1 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-05T14:36:15.358Z | HASH_OK |
| UAP-EV-20261205143615-fc45e58d | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-05T14:36:15.420Z | HASH_OK |
| UAP-EV-20261205143615-f6eae611 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-05T14:36:15.494Z | HASH_OK |
| UAP-EV-20261205143615-410c7d40 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-05T14:36:15.556Z | HASH_OK |
| UAP-EV-20261205143615-869a5dca | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-05T14:36:15.616Z | HASH_OK |
| UAP-EV-TEST-DUP-20261205143616-efe6b898 | uap_tester_probe | — | 0 | 2026-12-05T14:36:16.487Z | HASH_OK |
| UAP-EV-20261205143616-cef5a362 | cli_command | uap status | 0 | 2026-12-05T14:36:16.842Z | HASH_OK |
| UAP-EV-20261205143616-a1e92998 | cli_command | uap status | 0 | 2026-12-05T14:36:16.895Z | HASH_OK |
| UAP-EV-20261205143616-f1c1b90f | cli_command | uap status | 0 | 2026-12-05T14:36:16.951Z | HASH_OK |
| UAP-EV-20261205143619-cbbb4453 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-05T14:36:19.661Z | HASH_OK |
| UAP-EV-20261205143619-a66d6dc6 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-05T14:36:19.763Z | HASH_OK |
| UAP-EV-20261205143619-bca878d3 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-05T14:36:19.829Z | HASH_OK |
| UAP-EV-20261205143619-af019039 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-05T14:36:19.889Z | HASH_OK |
| UAP-EV-20261205143619-870760ef | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-05T14:36:19.956Z | HASH_OK |
| UAP-EV-20261205143620-ee651a41 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-05T14:36:20.016Z | HASH_OK |
| UAP-EV-20261205143620-a35e7128 | real_code_repair_result | — | 0 | 2026-12-05T14:36:20.076Z | HASH_OK |
| UAP-EV-20261205143754-415a9c13 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T14:37:54.385Z | HASH_OK |
| UAP-EV-20261205143754-a2e3c2ff | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T14:37:54.657Z | HASH_OK |
| UAP-EV-20261205143754-9fb55b1b | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T14:37:54.787Z | HASH_OK |
| UAP-EV-20261205143821-4e8f0276 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T14:38:21.532Z | HASH_OK |
| UAP-EV-20261205143821-2e119cb0 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T14:38:21.692Z | HASH_OK |
| UAP-EV-20261205143821-441a2b0a | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T14:38:21.812Z | HASH_OK |
| UAP-EV-20261205143821-70a643ab | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T14:38:21.953Z | HASH_OK |
| UAP-EV-20261205143822-9c0578b9 | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T14:38:22.039Z | HASH_OK |
| UAP-EV-20261205143822-134c9132 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T14:38:22.115Z | HASH_OK |
| UAP-EV-20261205143822-8d38a13c | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T14:38:22.191Z | HASH_OK |
| UAP-EV-20261205143822-ae877cbf | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T14:38:22.265Z | HASH_OK |
| UAP-EV-20261205143822-cd2185d2 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T14:38:22.546Z | HASH_OK |
| UAP-EV-20261205143822-ed0d0f52 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T14:38:22.655Z | HASH_OK |
| UAP-EV-20261205143822-3b1b8c81 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T14:38:22.837Z | HASH_OK |
| UAP-EV-20261205143824-3cd1375c | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T14:38:24.079Z | HASH_OK |
| UAP-EV-20261205143824-66c6a9e1 | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T14:38:24.218Z | HASH_OK |
| UAP-EV-20261205143829-009c3ba3 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-05T14:38:29.783Z | HASH_OK |
| UAP-EV-20261205143829-7e19ab65 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T14:38:29.961Z | HASH_OK |
| UAP-EV-20261205143830-166cbe58 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T14:38:30.027Z | HASH_OK |
| UAP-EV-20261205143830-f0eba44d | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T14:38:30.227Z | HASH_OK |
| UAP-EV-20261205143830-c012b6ee | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T14:38:30.447Z | HASH_OK |
| UAP-EV-20261205143830-de0d5379 | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T14:38:30.734Z | HASH_OK |
| UAP-EV-20261205143830-150829c3 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T14:38:30.805Z | HASH_OK |
| UAP-EV-20261205143830-52327c1d | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T14:38:30.999Z | HASH_OK |
| UAP-EV-20261205143831-ddac9e8d | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-05T14:38:31.357Z | HASH_OK |
| UAP-EV-20261205143954-6318af12 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-05T14:39:54.814Z | HASH_OK |
| UAP-EV-20261205143955-e8b8f93b | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T14:39:55.001Z | HASH_OK |
| UAP-EV-20261205143955-414d5993 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T14:39:55.072Z | HASH_OK |
| UAP-EV-20261205144003-16431605 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-05T14:40:03.107Z | HASH_OK |
| UAP-EV-20261205144003-a51c825f | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T14:40:03.366Z | HASH_OK |
| UAP-EV-20261205144003-9b7cc3a1 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T14:40:03.455Z | HASH_OK |
| UAP-EV-20261205144003-b5eb6cfe | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T14:40:03.612Z | HASH_OK |
| UAP-EV-20261205144003-ec6aa140 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T14:40:03.850Z | HASH_OK |
| UAP-EV-20261205144003-d71af0b2 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T14:40:03.928Z | HASH_OK |
| UAP-EV-20261205144004-af58dda3 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-05T14:40:04.036Z | HASH_OK |
| UAP-EV-20261205144005-a00950a6 | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:05.432Z | HASH_OK |
| UAP-EV-20261205144005-f4575fe0 | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:05.840Z | HASH_OK |
| UAP-EV-20261205144006-f252ca5b | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T14:40:06.420Z | HASH_OK |
| UAP-EV-20261205144007-1bc58d8c | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:07.937Z | HASH_OK |
| UAP-EV-20261205144008-7caef076 | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:08.260Z | HASH_OK |
| UAP-EV-20261205144008-aede3ca4 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T14:40:08.896Z | HASH_OK |
| UAP-EV-20261205144010-7ea0d3ba | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:10.230Z | HASH_OK |
| UAP-EV-20261205144010-c0432030 | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:10.543Z | HASH_OK |
| UAP-EV-20261205144011-f203c716 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T14:40:11.186Z | HASH_OK |
| UAP-EV-20261205144012-dbe732e8 | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:12.590Z | HASH_OK |
| UAP-EV-20261205144012-9065bbcd | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:12.910Z | HASH_OK |
| UAP-EV-20261205144013-b94f37e2 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T14:40:13.562Z | HASH_OK |
| UAP-EV-20261205144014-18814207 | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:14.988Z | HASH_OK |
| UAP-EV-20261205144015-a75b6da3 | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:15.309Z | HASH_OK |
| UAP-EV-20261205144015-2086a3d1 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T14:40:15.964Z | HASH_OK |
| UAP-EV-20261205144016-83829e2f | task_step | step:__health_step__ | 0 | 2026-12-05T14:40:16.681Z | HASH_OK |
| UAP-EV-20261205144016-092491ca | task_result | uap task run UAP-TASK-HEALTH-20261205144016-9e173e67 | 0 | 2026-12-05T14:40:16.882Z | HASH_OK |
| UAP-EV-20261205144017-ceb568af | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:17.208Z | HASH_OK |
| UAP-EV-20261205144017-42990ee0 | recovery | uap task resume UAP-TASK-INTERRUPT-20261205144017-f69ba6c1 | 0 | 2026-12-05T14:40:17.382Z | HASH_OK |
| UAP-EV-20261205144017-ada99dca | task_step | step:probe.step2 | 0 | 2026-12-05T14:40:17.503Z | HASH_OK |
| UAP-EV-20261205144017-1e1d4fac | task_step | step:probe.step3 | 0 | 2026-12-05T14:40:17.597Z | HASH_OK |
| UAP-EV-20261205144017-0a4201ec | task_result | uap task run UAP-TASK-INTERRUPT-20261205144017-f69ba6c1 | 0 | 2026-12-05T14:40:17.746Z | HASH_OK |
| UAP-EV-20261205144017-ba49a5a7 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261205144017-f69ba6c1 | 0 | 2026-12-05T14:40:17.865Z | HASH_OK |
| UAP-EV-20261205144017-6f73b4d8 | health_probe | evidence-engine.health() | 0 | 2026-12-05T14:40:17.930Z | HASH_OK |
| UAP-EV-20261205144018-ea38b4a2 | task_step | step:probe.step1 | 0 | 2026-12-05T14:40:18.426Z | HASH_OK |
| UAP-EV-20261205144018-4d2312ee | recovery | uap task resume UAP-TASK-INTERRUPT-20261205144018-ad7a2995 | 0 | 2026-12-05T14:40:18.600Z | HASH_OK |
| UAP-EV-20261205144018-3610442d | task_step | step:probe.step2 | 0 | 2026-12-05T14:40:18.717Z | HASH_OK |
| UAP-EV-20261205144018-efbfbcd1 | task_step | step:probe.step3 | 0 | 2026-12-05T14:40:18.807Z | HASH_OK |
| UAP-EV-20261205144018-8e6a0ad7 | task_result | uap task run UAP-TASK-INTERRUPT-20261205144018-ad7a2995 | 0 | 2026-12-05T14:40:18.954Z | HASH_OK |
| UAP-EV-20261205144019-a196426f | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261205144018-ad7a2995 | 0 | 2026-12-05T14:40:19.071Z | HASH_OK |
| UAP-EV-20261205144019-77df54a2 | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-05T14:40:19.261Z | HASH_OK |
| UAP-EV-20261205144019-14cf2d54 | task_result | uap task run UAP-TASK-TEST-20261205144019-59e09180 | 0 | 2026-12-05T14:40:19.407Z | HASH_OK |
| UAP-EV-20261205144019-2e34080e | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-05T14:40:19.585Z | HASH_OK |
| UAP-EV-20261205144019-22786f8f | task_result | uap task run UAP-TASK-TEST-20261205144019-85d5c468 | 1 | 2026-12-05T14:40:19.734Z | HASH_OK |
| UAP-EV-TEST-20261205144019-7f3046a2 | uap_tester_probe | uap test | 0 | 2026-12-05T14:40:19.839Z | HASH_OK |
| UAP-EV-20261205144020-a95f0f53 | workflow_step | workflow:validate_environment | 0 | 2026-12-05T14:40:20.055Z | HASH_OK |
| UAP-EV-20261205144020-3b258ccc | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-05T14:40:20.195Z | HASH_OK |
| UAP-EV-20261205144020-c42fbe19 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-05T14:40:20.254Z | HASH_OK |
| UAP-EV-20261205144020-5008841f | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-05T14:40:20.344Z | HASH_OK |
| UAP-EV-20261205144020-e39d6e27 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-05T14:40:20.405Z | HASH_OK |
| UAP-EV-20261205144020-fdcbc047 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-05T14:40:20.497Z | HASH_OK |
| UAP-EV-20261205144020-416a53d0 | task_step | step:inspect_balance_ledger | 0 | 2026-12-05T14:40:20.555Z | HASH_OK |
| UAP-EV-20261205144020-e65808c5 | workflow_step | workflow:test_idempotency | 0 | 2026-12-05T14:40:20.644Z | HASH_OK |
| UAP-EV-20261205144020-3ba1db53 | task_step | step:test_idempotency | 0 | 2026-12-05T14:40:20.704Z | HASH_OK |
| UAP-EV-20261205144020-93a95d03 | workflow_step | workflow:test_concurrency | 0 | 2026-12-05T14:40:20.795Z | HASH_OK |
| UAP-EV-20261205144020-d0c96e4f | task_step | step:test_concurrency | 0 | 2026-12-05T14:40:20.853Z | HASH_OK |
| UAP-EV-20261205144020-356f1ec4 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-05T14:40:20.944Z | HASH_OK |
| UAP-EV-20261205144021-543b8590 | task_step | step:test_duplicate_notifications | 0 | 2026-12-05T14:40:21.006Z | HASH_OK |
| UAP-EV-20261205144021-4b001024 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-05T14:40:21.097Z | HASH_OK |
| UAP-EV-20261205144021-10e961fe | task_step | step:test_failure_recovery | 0 | 2026-12-05T14:40:21.156Z | HASH_OK |
| UAP-EV-20261205144021-8bdda776 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-05T14:40:21.246Z | HASH_OK |
| UAP-EV-20261205144021-c0411ef7 | task_step | step:verify_reconciliation | 0 | 2026-12-05T14:40:21.307Z | HASH_OK |
| UAP-EV-20261205144021-3483575f | task_result | uap task run UAP-TASK-20261205144020-a495f41a | 0 | 2026-12-05T14:40:21.464Z | HASH_OK |
| UAP-EV-20261205144031-5c1f20e0 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 1 | 2026-12-05T14:40:31.179Z | HASH_OK |
| UAP-EV-20261205144031-84980725 | cli_command | uap test --all | 1 | 2026-12-05T14:40:31.291Z | HASH_OK |
| UAP-EV-20261205144115-c07e3d5b | task_step | step:__health_step__ | 0 | 2026-12-05T14:41:15.513Z | HASH_OK |
| UAP-EV-20261205144116-6343d113 | task_result | uap task run UAP-TASK-HEALTH-20261205144115-44f42704 | 0 | 2026-12-05T14:41:16.441Z | HASH_OK |
| UAP-EV-20261205144117-1789de1a | task_step | step:probe.step1 | 0 | 2026-12-05T14:41:17.489Z | HASH_OK |
| UAP-EV-20261205144118-6dbb2a35 | recovery | uap task resume UAP-TASK-INTERRUPT-20261205144117-f3c26076 | 0 | 2026-12-05T14:41:18.400Z | HASH_OK |
| UAP-EV-20261205144119-e57c0d87 | task_step | step:probe.step2 | 0 | 2026-12-05T14:41:19.282Z | HASH_OK |
| UAP-EV-20261205144120-6a5422a5 | task_step | step:probe.step3 | 0 | 2026-12-05T14:41:20.067Z | HASH_OK |
| UAP-EV-20261205144120-ee80e047 | task_result | uap task run UAP-TASK-INTERRUPT-20261205144117-f3c26076 | 0 | 2026-12-05T14:41:20.997Z | HASH_OK |
| UAP-EV-20261205144121-44b4385a | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261205144117-f3c26076 | 0 | 2026-12-05T14:41:21.805Z | HASH_OK |
| UAP-EV-20261205144122-6072ab23 | health_probe | evidence-engine.health() | 0 | 2026-12-05T14:41:22.562Z | HASH_OK |
| UAP-EV-20261205144123-b5a14f72 | task_step | step:probe.step1 | 0 | 2026-12-05T14:41:23.986Z | HASH_OK |
| UAP-EV-20261205144124-351efd0c | recovery | uap task resume UAP-TASK-INTERRUPT-20261205144123-f3909828 | 0 | 2026-12-05T14:41:24.860Z | HASH_OK |
| UAP-EV-20261205144125-49553bf6 | task_step | step:probe.step2 | 0 | 2026-12-05T14:41:25.678Z | HASH_OK |
| UAP-EV-20261205144126-da88b57f | task_step | step:probe.step3 | 0 | 2026-12-05T14:41:26.456Z | HASH_OK |
| UAP-EV-20261205144127-8b1969c4 | task_result | uap task run UAP-TASK-INTERRUPT-20261205144123-f3909828 | 0 | 2026-12-05T14:41:27.402Z | HASH_OK |
| UAP-EV-20261205144128-55be6b24 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261205144123-f3909828 | 0 | 2026-12-05T14:41:28.218Z | HASH_OK |
| UAP-EV-20261205144129-84576e8a | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-05T14:41:29.110Z | HASH_OK |
| UAP-EV-20261205144129-6addfb68 | task_result | uap task run UAP-TASK-TEST-20261205144129-e2f2b2a8 | 0 | 2026-12-05T14:41:29.992Z | HASH_OK |
| UAP-EV-20261205144130-0b50ee93 | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-05T14:41:30.863Z | HASH_OK |
| UAP-EV-20261205144131-97b28c3f | task_result | uap task run UAP-TASK-TEST-20261205144130-9ee886af | 1 | 2026-12-05T14:41:31.705Z | HASH_OK |
| UAP-EV-TEST-20261205144132-2b412738 | uap_tester_probe | uap test | 0 | 2026-12-05T14:41:32.510Z | HASH_OK |
| UAP-EV-20261205144133-08e9aece | workflow_step | workflow:validate_environment | 0 | 2026-12-05T14:41:33.675Z | HASH_OK |
| UAP-EV-20261205144134-c8090d9e | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-05T14:41:34.550Z | HASH_OK |
| UAP-EV-20261205144135-a954bc1f | task_step | step:inspect_payment_state_machine | 0 | 2026-12-05T14:41:35.374Z | HASH_OK |
| UAP-EV-20261205144136-ee11d055 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-05T14:41:36.229Z | HASH_OK |
| UAP-EV-20261205144137-cb6f9d45 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-05T14:41:37.057Z | HASH_OK |
| UAP-EV-20261205144137-06e82a0e | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-05T14:41:37.909Z | HASH_OK |
| UAP-EV-20261205144138-cc70dde8 | task_step | step:inspect_balance_ledger | 0 | 2026-12-05T14:41:38.719Z | HASH_OK |
| UAP-EV-20261205144139-bec5a05d | workflow_step | workflow:test_idempotency | 0 | 2026-12-05T14:41:39.502Z | HASH_OK |
| UAP-EV-20261205144140-f00a6d6a | task_step | step:test_idempotency | 0 | 2026-12-05T14:41:40.257Z | HASH_OK |
| UAP-EV-20261205144141-4d0409cd | workflow_step | workflow:test_concurrency | 0 | 2026-12-05T14:41:41.041Z | HASH_OK |
| UAP-EV-20261205144141-5fb76853 | task_step | step:test_concurrency | 0 | 2026-12-05T14:41:41.894Z | HASH_OK |
| UAP-EV-20261205144142-9b363d02 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-05T14:41:42.715Z | HASH_OK |
| UAP-EV-20261205144143-268d581e | task_step | step:test_duplicate_notifications | 0 | 2026-12-05T14:41:43.490Z | HASH_OK |
| UAP-EV-20261205144144-7770782b | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-05T14:41:44.394Z | HASH_OK |
| UAP-EV-20261205144145-83633139 | task_step | step:test_failure_recovery | 0 | 2026-12-05T14:41:45.123Z | HASH_OK |
| UAP-EV-20261205144145-6212db20 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-05T14:41:45.898Z | HASH_OK |
| UAP-EV-20261205144146-d77b4994 | task_step | step:verify_reconciliation | 0 | 2026-12-05T14:41:46.735Z | HASH_OK |
| UAP-EV-20261205144147-e12f7af4 | task_result | uap task run UAP-TASK-20261205144134-34148027 | 0 | 2026-12-05T14:41:47.578Z | HASH_OK |
| UAP-EV-20261205144416-2792be74 | cli_command | uap execution start 同步 UAP 要求基线 598→606 并重建追踪矩阵 | 0 | 2026-12-05T14:44:16.014Z | HASH_OK |
| UAP-EV-20261205144522-00b777bc | cli_command | uap execution start 冻结并发后源码：要求基线 606 与追踪矩阵同批绑定 | 0 | 2026-12-05T14:45:22.937Z | HASH_OK |
| UAP-EV-20261205144621-63c08b1b | cli_command | uap build | 1 | 2026-12-05T14:46:21.042Z | HASH_OK |
| UAP-EV-20261205145128-cc79064c | cli_command | uap execution start 并发停写后冻结：基线 606 + 追踪矩阵 + QE 批次 | 0 | 2026-12-05T14:51:28.552Z | HASH_OK |
| UAP-EV-20261205145446-4eeea156 | cli_command | uap execution start 最终稳定冻结：606 基线 + 矩阵 + QE 批次 | 0 | 2026-12-05T14:54:46.861Z | HASH_OK |
| UAP-EV-20261205145715-9a482cfc | cli_command | uap build | 0 | 2026-12-05T14:57:15.113Z | HASH_OK |
| UAP-EV-20261205145718-e2e42dab | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-05T14:57:18.947Z | HASH_OK |
| UAP-EV-20261205145719-f08104a2 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-05T14:57:19.073Z | HASH_OK |
| UAP-EV-20261205145719-9a439dbe | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-05T14:57:19.154Z | HASH_OK |
| UAP-EV-20261205145719-2848f5bb | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-05T14:57:19.234Z | HASH_OK |
| UAP-EV-20261205145719-8dd23ae9 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-05T14:57:19.310Z | HASH_OK |
| UAP-EV-20261205145719-a3d4ff39 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-05T14:57:19.383Z | HASH_OK |
| UAP-EV-20261205145719-1fbaa211 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-05T14:57:19.455Z | HASH_OK |
| UAP-EV-20261205145719-88121634 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-05T14:57:19.532Z | HASH_OK |
| UAP-EV-20261205145719-b838c4fe | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-05T14:57:19.622Z | HASH_OK |
| UAP-EV-20261205145719-d0e77be7 | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-05T14:57:19.691Z | HASH_OK |
| UAP-EV-TEST-DUP-20261205145720-eb52ac1f | uap_tester_probe | — | 0 | 2026-12-05T14:57:20.772Z | HASH_OK |
| UAP-EV-20261205145721-c86aaa86 | cli_command | uap status | 0 | 2026-12-05T14:57:21.370Z | HASH_OK |
| UAP-EV-20261205145721-bf8b4a43 | cli_command | uap status | 0 | 2026-12-05T14:57:21.448Z | HASH_OK |
| UAP-EV-20261205145721-85bf7b81 | cli_command | uap status | 0 | 2026-12-05T14:57:21.529Z | HASH_OK |
| UAP-EV-20261205145725-94064bd5 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-05T14:57:25.241Z | HASH_OK |
| UAP-EV-20261205145725-0be62ab5 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-05T14:57:25.375Z | HASH_OK |
| UAP-EV-20261205145725-e791b18c | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-05T14:57:25.465Z | HASH_OK |
| UAP-EV-20261205145725-c823c4e3 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-05T14:57:25.549Z | HASH_OK |
| UAP-EV-20261205145725-0ef8d29a | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-05T14:57:25.634Z | HASH_OK |
| UAP-EV-20261205145725-3239ca47 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-05T14:57:25.718Z | HASH_OK |
| UAP-EV-20261205145725-861913f8 | real_code_repair_result | — | 0 | 2026-12-05T14:57:25.808Z | HASH_OK |
| UAP-EV-20261205150046-bd0b3e8e | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T15:00:46.646Z | HASH_OK |
| UAP-EV-20261205150047-bbb55b15 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T15:00:47.563Z | HASH_OK |
| UAP-EV-20261205150047-c75a0ea0 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T15:00:47.922Z | HASH_OK |
| UAP-EV-20261205150223-3dfe2b6c | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T15:02:23.850Z | HASH_OK |
| UAP-EV-20261205150224-123d7e2f | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T15:02:24.163Z | HASH_OK |
| UAP-EV-20261205150224-efc97a01 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T15:02:24.438Z | HASH_OK |
| UAP-EV-20261205150224-f473d1ba | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T15:02:24.699Z | HASH_OK |
| UAP-EV-20261205150224-53e8e8f3 | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T15:02:24.928Z | HASH_OK |
| UAP-EV-20261205150225-0d7f61ec | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T15:02:25.160Z | HASH_OK |
| UAP-EV-20261205150225-c7011877 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T15:02:25.376Z | HASH_OK |
| UAP-EV-20261205150225-a6f1e7b3 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T15:02:25.590Z | HASH_OK |
| UAP-EV-20261205150226-6081c9b1 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T15:02:26.388Z | HASH_OK |
| UAP-EV-20261205150226-88ca01bd | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T15:02:26.638Z | HASH_OK |
| UAP-EV-20261205150227-4d2d56fa | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T15:02:27.131Z | HASH_OK |
| UAP-EV-20261205150230-9de9524c | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T15:02:30.756Z | HASH_OK |
| UAP-EV-20261205150231-5bb988ae | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T15:02:31.269Z | HASH_OK |
| UAP-EV-20261205150250-9a7c092f | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-05T15:02:50.136Z | HASH_OK |
| UAP-EV-20261205150250-c16ca4b6 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T15:02:50.902Z | HASH_OK |
| UAP-EV-20261205150251-343dfdeb | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T15:02:51.134Z | HASH_OK |
| UAP-EV-20261205150251-22c090e1 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T15:02:51.627Z | HASH_OK |
| UAP-EV-20261205150252-c081fd56 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T15:02:52.074Z | HASH_OK |
| UAP-EV-20261205150252-59d44291 | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T15:02:52.938Z | HASH_OK |
| UAP-EV-20261205150253-f6defa47 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T15:02:53.181Z | HASH_OK |
| UAP-EV-20261205150253-3d53b181 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T15:02:53.726Z | HASH_OK |
| UAP-EV-20261205150254-f7f9f0a9 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-05T15:02:54.493Z | HASH_OK |
| UAP-EV-20261205150431-35111d07 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-05T15:04:31.125Z | HASH_OK |
| UAP-EV-20261205150431-9cad5f8c | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T15:04:31.590Z | HASH_OK |
| UAP-EV-20261205150431-2169be8b | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T15:04:31.826Z | HASH_OK |
| UAP-EV-20261205150451-2f6b5308 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-05T15:04:51.423Z | HASH_OK |
| UAP-EV-20261205150452-29f64b7d | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T15:04:52.078Z | HASH_OK |
| UAP-EV-20261205150452-863126e6 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T15:04:52.297Z | HASH_OK |
| UAP-EV-20261205150452-38bf2d84 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T15:04:52.650Z | HASH_OK |
| UAP-EV-20261205150453-e059a92f | validator_result | uap validate quality.qe_traceability_integrity | 1 | 2026-12-05T15:04:53.163Z | HASH_OK |
| UAP-EV-20261205150453-d81956a0 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T15:04:53.348Z | HASH_OK |
| UAP-EV-20261205150453-80065e49 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-05T15:04:53.609Z | HASH_OK |
| UAP-EV-20261205150456-7f3fdde1 | task_step | step:probe.step1 | 0 | 2026-12-05T15:04:56.655Z | HASH_OK |
| UAP-EV-20261205150457-426954a2 | task_step | step:probe.step1 | 0 | 2026-12-05T15:04:57.493Z | HASH_OK |
| UAP-EV-20261205150459-b7294c83 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T15:04:59.088Z | HASH_OK |
| UAP-EV-20261205150502-e7f8bf2e | task_step | step:probe.step1 | 0 | 2026-12-05T15:05:02.144Z | HASH_OK |
| UAP-EV-20261205150502-5a5b9bf7 | task_step | step:probe.step1 | 0 | 2026-12-05T15:05:02.952Z | HASH_OK |
| UAP-EV-20261205150504-7997ce23 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T15:05:04.476Z | HASH_OK |
| UAP-EV-20261205150507-d4b80d80 | task_step | step:probe.step1 | 0 | 2026-12-05T15:05:07.481Z | HASH_OK |
| UAP-EV-20261205150508-67cc4445 | task_step | step:probe.step1 | 0 | 2026-12-05T15:05:08.361Z | HASH_OK |
| UAP-EV-20261205150510-632d8ebb | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T15:05:10.095Z | HASH_OK |
| UAP-EV-20261205150513-2f38c6a4 | task_step | step:probe.step1 | 0 | 2026-12-05T15:05:13.186Z | HASH_OK |
| UAP-EV-20261205150513-1a4f0404 | task_step | step:probe.step1 | 0 | 2026-12-05T15:05:13.948Z | HASH_OK |
| UAP-EV-20261205150515-e68f1309 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T15:05:15.533Z | HASH_OK |
| UAP-EV-20261205150518-480fe3b2 | task_step | step:probe.step1 | 0 | 2026-12-05T15:05:18.444Z | HASH_OK |
| UAP-EV-20261205150519-ec641478 | task_step | step:probe.step1 | 0 | 2026-12-05T15:05:19.152Z | HASH_OK |
| UAP-EV-20261205150520-ef907109 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T15:05:20.575Z | HASH_OK |
| UAP-EV-20261205150522-93d85025 | task_step | step:__health_step__ | 0 | 2026-12-05T15:05:22.642Z | HASH_OK |
| UAP-EV-20261205150523-3a64ad99 | task_result | uap task run UAP-TASK-HEALTH-20261205150522-1b900cbc | 0 | 2026-12-05T15:05:23.164Z | HASH_OK |
| UAP-EV-20261205150523-091eb159 | task_step | step:probe.step1 | 0 | 2026-12-05T15:05:23.951Z | HASH_OK |
| UAP-EV-20261205150524-79c11aa1 | recovery | uap task resume UAP-TASK-INTERRUPT-20261205150523-2756a827 | 0 | 2026-12-05T15:05:24.313Z | HASH_OK |
| UAP-EV-20261205150524-b78814ea | task_step | step:probe.step2 | 0 | 2026-12-05T15:05:24.604Z | HASH_OK |
| UAP-EV-20261205150524-421966d4 | task_step | step:probe.step3 | 0 | 2026-12-05T15:05:24.806Z | HASH_OK |
| UAP-EV-20261205150525-9b43206d | task_result | uap task run UAP-TASK-INTERRUPT-20261205150523-2756a827 | 0 | 2026-12-05T15:05:25.143Z | HASH_OK |
| UAP-EV-20261205150525-e57cbe0b | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261205150523-2756a827 | 0 | 2026-12-05T15:05:25.448Z | HASH_OK |
| UAP-EV-20261205150525-2ff0ed0f | health_probe | evidence-engine.health() | 0 | 2026-12-05T15:05:25.578Z | HASH_OK |
| UAP-EV-20261205150526-c6c9aafc | task_step | step:probe.step1 | 0 | 2026-12-05T15:05:26.579Z | HASH_OK |
| UAP-EV-20261205150527-c35e743b | recovery | uap task resume UAP-TASK-INTERRUPT-20261205150526-75e417d7 | 0 | 2026-12-05T15:05:27.178Z | HASH_OK |
| UAP-EV-20261205150527-ce30f69f | task_step | step:probe.step2 | 0 | 2026-12-05T15:05:27.446Z | HASH_OK |
| UAP-EV-20261205150527-a4853d6d | task_step | step:probe.step3 | 0 | 2026-12-05T15:05:27.649Z | HASH_OK |
| UAP-EV-20261205150528-2323adb4 | task_result | uap task run UAP-TASK-INTERRUPT-20261205150526-75e417d7 | 0 | 2026-12-05T15:05:28.021Z | HASH_OK |
| UAP-EV-20261205150528-d2ea62fd | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261205150526-75e417d7 | 0 | 2026-12-05T15:05:28.268Z | HASH_OK |
| UAP-EV-20261205150528-eaee7a3d | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-05T15:05:28.774Z | HASH_OK |
| UAP-EV-20261205150529-91a97311 | task_result | uap task run UAP-TASK-TEST-20261205150528-3eae8f2d | 0 | 2026-12-05T15:05:29.091Z | HASH_OK |
| UAP-EV-20261205150529-15cc99a1 | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-05T15:05:29.447Z | HASH_OK |
| UAP-EV-20261205150529-d05c0282 | task_result | uap task run UAP-TASK-TEST-20261205150529-c511de76 | 1 | 2026-12-05T15:05:29.742Z | HASH_OK |
| UAP-EV-TEST-20261205150529-023f2a68 | uap_tester_probe | uap test | 0 | 2026-12-05T15:05:29.936Z | HASH_OK |
| UAP-EV-20261205150530-3b82bca6 | workflow_step | workflow:validate_environment | 0 | 2026-12-05T15:05:30.395Z | HASH_OK |
| UAP-EV-20261205150530-0f73e184 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-05T15:05:30.698Z | HASH_OK |
| UAP-EV-20261205150530-f7248b14 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-05T15:05:30.807Z | HASH_OK |
| UAP-EV-20261205150530-9734c815 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-05T15:05:30.983Z | HASH_OK |
| UAP-EV-20261205150531-c784164a | task_step | step:inspect_refund_state_machine | 0 | 2026-12-05T15:05:31.101Z | HASH_OK |
| UAP-EV-20261205150531-82395059 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-05T15:05:31.266Z | HASH_OK |
| UAP-EV-20261205150531-95258fcc | task_step | step:inspect_balance_ledger | 0 | 2026-12-05T15:05:31.381Z | HASH_OK |
| UAP-EV-20261205150531-d4fe6239 | workflow_step | workflow:test_idempotency | 0 | 2026-12-05T15:05:31.560Z | HASH_OK |
| UAP-EV-20261205150531-6baaf8e9 | task_step | step:test_idempotency | 0 | 2026-12-05T15:05:31.671Z | HASH_OK |
| UAP-EV-20261205150531-cf68399c | workflow_step | workflow:test_concurrency | 0 | 2026-12-05T15:05:31.839Z | HASH_OK |
| UAP-EV-20261205150531-1b700894 | task_step | step:test_concurrency | 0 | 2026-12-05T15:05:31.948Z | HASH_OK |
| UAP-EV-20261205150532-908b4bc0 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-05T15:05:32.146Z | HASH_OK |
| UAP-EV-20261205150532-2c6c4e90 | task_step | step:test_duplicate_notifications | 0 | 2026-12-05T15:05:32.280Z | HASH_OK |
| UAP-EV-20261205150532-f8b0fc94 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-05T15:05:32.460Z | HASH_OK |
| UAP-EV-20261205150532-6e21898b | task_step | step:test_failure_recovery | 0 | 2026-12-05T15:05:32.585Z | HASH_OK |
| UAP-EV-20261205150532-f336b4a4 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-05T15:05:32.910Z | HASH_OK |
| UAP-EV-20261205150533-ecdbb518 | task_step | step:verify_reconciliation | 0 | 2026-12-05T15:05:33.034Z | HASH_OK |
| UAP-EV-20261205150533-ef5cbb8a | task_result | uap task run UAP-TASK-20261205150530-9b596c5a | 0 | 2026-12-05T15:05:33.312Z | HASH_OK |
| UAP-EV-20261205150553-4529bee4 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-05T15:05:53.362Z | HASH_OK |
| UAP-EV-20261205150553-27ca24c8 | cli_command | uap test --all | 0 | 2026-12-05T15:05:53.584Z | HASH_OK |
| UAP-EV-20261205150732-c569171b | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T15:07:32.226Z | HASH_OK |
| UAP-EV-20261205150732-1015def2 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T15:07:32.728Z | HASH_OK |
| UAP-EV-20261205150732-ca13a202 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T15:07:32.927Z | HASH_OK |
| UAP-EV-20261205150859-36b7e653 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T15:08:59.158Z | HASH_OK |
| UAP-EV-20261205150859-017da48b | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T15:08:59.648Z | HASH_OK |
| UAP-EV-20261205150859-7c22ef87 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T15:08:59.995Z | HASH_OK |
| UAP-EV-20261205150900-e2a32ee3 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T15:09:00.330Z | HASH_OK |
| UAP-EV-20261205150900-5d38885e | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T15:09:00.652Z | HASH_OK |
| UAP-EV-20261205150901-f818963b | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T15:09:01.094Z | HASH_OK |
| UAP-EV-20261205150901-a0af5da4 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T15:09:01.372Z | HASH_OK |
| UAP-EV-20261205150901-e095e1b2 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T15:09:01.643Z | HASH_OK |
| UAP-EV-20261205150902-6821978d | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T15:09:02.623Z | HASH_OK |
| UAP-EV-20261205150902-7bd07228 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T15:09:02.933Z | HASH_OK |
| UAP-EV-20261205150903-3e347f49 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T15:09:03.591Z | HASH_OK |
| UAP-EV-20261205150907-702cd69f | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T15:09:07.764Z | HASH_OK |
| UAP-EV-20261205150908-a9f51704 | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T15:09:08.332Z | HASH_OK |
| UAP-EV-20261205150928-11b79f15 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-05T15:09:28.016Z | HASH_OK |
| UAP-EV-20261205150928-76af04c8 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T15:09:28.401Z | HASH_OK |
| UAP-EV-20261205150928-9b4f5271 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T15:09:28.576Z | HASH_OK |
| UAP-EV-20261205150928-a591dd20 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T15:09:28.972Z | HASH_OK |
| UAP-EV-20261205150929-0a65055b | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T15:09:29.445Z | HASH_OK |
| UAP-EV-20261205150930-84db8170 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T15:09:30.096Z | HASH_OK |
| UAP-EV-20261205150930-9ea4321c | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T15:09:30.277Z | HASH_OK |
| UAP-EV-20261205150930-48947cc2 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-05T15:09:30.533Z | HASH_OK |
| UAP-EV-20261205150931-f91efcd7 | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T15:09:31.248Z | HASH_OK |
| UAP-EV-20261205150931-0b3454d5 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T15:09:31.403Z | HASH_OK |
| UAP-EV-20261205150931-2667836c | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T15:09:31.873Z | HASH_OK |
| UAP-EV-20261205150932-7e581c2d | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-05T15:09:32.360Z | HASH_OK |
| UAP-EV-20261205151122-d3b3349d | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-05T15:11:22.523Z | HASH_OK |
| UAP-EV-20261205151123-e9de3f87 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T15:11:23.149Z | HASH_OK |
| UAP-EV-20261205151123-b3a67972 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T15:11:23.505Z | HASH_OK |
| UAP-EV-20261205151202-badd8e81 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-05T15:12:02.748Z | HASH_OK |
| UAP-EV-20261205151203-ebe71415 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T15:12:03.964Z | HASH_OK |
| UAP-EV-20261205151204-b8fa609f | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T15:12:04.336Z | HASH_OK |
| UAP-EV-20261205151204-9cef71d4 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T15:12:04.931Z | HASH_OK |
| UAP-EV-20261205151208-0c0a7279 | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-05T15:12:08.480Z | HASH_OK |
| UAP-EV-20261205151208-9329021c | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-05T15:12:08.827Z | HASH_OK |
| UAP-EV-20261205151209-713580a3 | cli_command | uap validate --all | 1 | 2026-12-05T15:12:09.264Z | HASH_OK |
| UAP-EV-20261205151405-83a5e169 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T15:14:05.137Z | HASH_OK |
| UAP-EV-20261205151405-84d9aa42 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T15:14:05.776Z | HASH_OK |
| UAP-EV-20261205151406-d96244b1 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T15:14:06.055Z | HASH_OK |
| UAP-EV-20261205151536-6fa9352d | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T15:15:36.077Z | HASH_OK |
| UAP-EV-20261205151536-a4d9163e | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T15:15:36.296Z | HASH_OK |
| UAP-EV-20261205151536-55c80d41 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T15:15:36.534Z | HASH_OK |
| UAP-EV-20261205151536-e77aeed7 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T15:15:36.734Z | HASH_OK |
| UAP-EV-20261205151536-3e217cb9 | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T15:15:36.903Z | HASH_OK |
| UAP-EV-20261205151537-7491ddb1 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T15:15:37.064Z | HASH_OK |
| UAP-EV-20261205151537-5c90fc33 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T15:15:37.247Z | HASH_OK |
| UAP-EV-20261205151537-a10d1de4 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T15:15:37.418Z | HASH_OK |
| UAP-EV-20261205151537-6a0d04ab | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T15:15:37.972Z | HASH_OK |
| UAP-EV-20261205151538-87ba8505 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T15:15:38.144Z | HASH_OK |
| UAP-EV-20261205151538-16009f52 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T15:15:38.511Z | HASH_OK |
| UAP-EV-20261205151540-9aa19842 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T15:15:40.967Z | HASH_OK |
| UAP-EV-20261205151541-f6d76cc2 | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T15:15:41.328Z | HASH_OK |
| UAP-EV-20261205151553-f026cefd | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-05T15:15:53.088Z | HASH_OK |
| UAP-EV-20261205151553-b1a4239f | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T15:15:53.702Z | HASH_OK |
| UAP-EV-20261205151553-cfe0c7f0 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T15:15:53.867Z | HASH_OK |
| UAP-EV-20261205151554-4c39c925 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T15:15:54.314Z | HASH_OK |
| UAP-EV-20261205151554-19a6bc64 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T15:15:54.649Z | HASH_OK |
| UAP-EV-20261205151555-d766feb6 | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T15:15:55.245Z | HASH_OK |
| UAP-EV-20261205151555-069e32dd | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T15:15:55.403Z | HASH_OK |
| UAP-EV-20261205151555-63fb7fd0 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T15:15:55.847Z | HASH_OK |
| UAP-EV-20261205151556-fded4d37 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-05T15:15:56.322Z | HASH_OK |
| UAP-EV-20261205151636-1bb28b2d | validator_result | uap validate cross_platform.h5_integrity | 1 | 2026-12-05T15:16:36.001Z | HASH_OK |
| UAP-EV-20261205151636-5efc9bf5 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T15:16:36.245Z | HASH_OK |
| UAP-EV-20261205151636-979355db | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T15:16:36.363Z | HASH_OK |
| UAP-EV-20261205151644-9d2af91a | validator_result | uap validate delivery.deployment_integrity | 1 | 2026-12-05T15:16:44.564Z | HASH_OK |
| UAP-EV-20261205151644-c137f8fd | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T15:16:44.872Z | HASH_OK |
| UAP-EV-20261205151644-d6fc8146 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T15:16:44.974Z | HASH_OK |
| UAP-EV-20261205151645-f8d88751 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T15:16:45.136Z | HASH_OK |
| UAP-EV-20261205151645-eccd4814 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T15:16:45.367Z | HASH_OK |
| UAP-EV-20261205151645-08463f34 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T15:16:45.449Z | HASH_OK |
| UAP-EV-20261205151645-c121265f | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-05T15:16:45.586Z | HASH_OK |
| UAP-EV-20261205151647-bfab9521 | task_step | step:probe.step1 | 0 | 2026-12-05T15:16:47.074Z | HASH_OK |
| UAP-EV-20261205151647-1f3384d3 | task_step | step:probe.step1 | 0 | 2026-12-05T15:16:47.487Z | HASH_OK |
| UAP-EV-20261205151648-9de6bb7b | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T15:16:48.273Z | HASH_OK |
| UAP-EV-20261205151735-2d7a84e5 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T15:17:35.843Z | HASH_OK |
| UAP-EV-20261205151736-5b33124e | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T15:17:36.107Z | HASH_OK |
| UAP-EV-20261205151736-ce2d3a8f | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T15:17:36.215Z | HASH_OK |
| UAP-EV-20261205151809-0c9f5e55 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T15:18:09.662Z | HASH_OK |
| UAP-EV-20261205151809-7ec17d20 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T15:18:09.761Z | HASH_OK |
| UAP-EV-20261205151809-f7e0be93 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T15:18:09.842Z | HASH_OK |
| UAP-EV-20261205151809-400d8f40 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T15:18:09.925Z | HASH_OK |
| UAP-EV-20261205151809-9dabc342 | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T15:18:09.998Z | HASH_OK |
| UAP-EV-20261205151810-99673983 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T15:18:10.077Z | HASH_OK |
| UAP-EV-20261205151810-60dee19a | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T15:18:10.153Z | HASH_OK |
| UAP-EV-20261205151810-ffa64493 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T15:18:10.232Z | HASH_OK |
| UAP-EV-20261205151810-4972de93 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T15:18:10.492Z | HASH_OK |
| UAP-EV-20261205151810-f96c3a6d | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T15:18:10.569Z | HASH_OK |
| UAP-EV-20261205151810-7f728e82 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T15:18:10.718Z | HASH_OK |
| UAP-EV-20261205151811-2af78cf8 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T15:18:11.748Z | HASH_OK |
| UAP-EV-20261205151811-c274b20f | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T15:18:11.883Z | HASH_OK |
| UAP-EV-20261205151817-1a9016b7 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-05T15:18:17.183Z | HASH_OK |
| UAP-EV-20261205151817-dea0b260 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T15:18:17.366Z | HASH_OK |
| UAP-EV-20261205151817-304c7304 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T15:18:17.431Z | HASH_OK |
| UAP-EV-20261205151817-1e7f8e69 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T15:18:17.579Z | HASH_OK |
| UAP-EV-20261205151817-f4f358be | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T15:18:17.724Z | HASH_OK |
| UAP-EV-20261205151818-763dc86c | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T15:18:18.002Z | HASH_OK |
| UAP-EV-20261205151818-e25b84da | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T15:18:18.078Z | HASH_OK |
| UAP-EV-20261205151818-7fa15c46 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T15:18:18.253Z | HASH_OK |
| UAP-EV-20261205151818-7c43e2e2 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-05T15:18:18.494Z | HASH_OK |
| UAP-EV-20261205151941-07d1a0de | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-05T15:19:41.739Z | HASH_OK |
| UAP-EV-20261205151941-206a944e | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T15:19:41.869Z | HASH_OK |
| UAP-EV-20261205151941-4344f822 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T15:19:41.949Z | HASH_OK |
| UAP-EV-20261205151949-28b25b49 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-05T15:19:49.508Z | HASH_OK |
| UAP-EV-20261205151949-4cf676ed | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T15:19:49.820Z | HASH_OK |
| UAP-EV-20261205151949-907c68de | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T15:19:49.923Z | HASH_OK |
| UAP-EV-20261205151950-13a0c150 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T15:19:50.089Z | HASH_OK |
| UAP-EV-20261205151950-0cb7c331 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T15:19:50.322Z | HASH_OK |
| UAP-EV-20261205151950-c00af8a5 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T15:19:50.407Z | HASH_OK |
| UAP-EV-20261205151950-29f4079e | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-12-05T15:19:50.529Z | HASH_OK |
| UAP-EV-20261205151952-1a9371db | task_step | step:probe.step1 | 0 | 2026-12-05T15:19:52.000Z | HASH_OK |
| UAP-EV-20261205151952-13020eb7 | task_step | step:probe.step1 | 0 | 2026-12-05T15:19:52.366Z | HASH_OK |
| UAP-EV-20261205151953-10962e85 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T15:19:53.115Z | HASH_OK |
| UAP-EV-20261205152022-bc27f8e9 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T15:20:22.526Z | HASH_OK |
| UAP-EV-20261205152022-8af673fc | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T15:20:22.757Z | HASH_OK |
| UAP-EV-20261205152022-72028d3e | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T15:20:22.894Z | HASH_OK |
| UAP-EV-20261205152103-25af6667 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T15:21:03.431Z | HASH_OK |
| UAP-EV-20261205152103-ab2c3962 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T15:21:03.575Z | HASH_OK |
| UAP-EV-20261205152103-4a8dd546 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T15:21:03.682Z | HASH_OK |
| UAP-EV-20261205152103-a0ebe646 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T15:21:03.795Z | HASH_OK |
| UAP-EV-20261205152103-1e09face | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T15:21:03.927Z | HASH_OK |
| UAP-EV-20261205152104-d85a3d32 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T15:21:04.045Z | HASH_OK |
| UAP-EV-20261205152104-56461e94 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T15:21:04.138Z | HASH_OK |
| UAP-EV-20261205152104-fcbd7809 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T15:21:04.221Z | HASH_OK |
| UAP-EV-20261205152104-81607695 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T15:21:04.488Z | HASH_OK |
| UAP-EV-20261205152104-c31a5e2c | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T15:21:04.568Z | HASH_OK |
| UAP-EV-20261205152104-1e1c343b | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T15:21:04.737Z | HASH_OK |
| UAP-EV-20261205152106-ba303ac0 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T15:21:06.205Z | HASH_OK |
| UAP-EV-20261205152106-df065a61 | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T15:21:06.423Z | HASH_OK |
| UAP-EV-20261205152112-8530a057 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-05T15:21:12.456Z | HASH_OK |
| UAP-EV-20261205152112-80a20289 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T15:21:12.657Z | HASH_OK |
| UAP-EV-20261205152112-550aff28 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T15:21:12.730Z | HASH_OK |
| UAP-EV-20261205152112-940427de | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T15:21:12.892Z | HASH_OK |
| UAP-EV-20261205152113-690b24d1 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T15:21:13.063Z | HASH_OK |
| UAP-EV-20261205152113-ddf0acb3 | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T15:21:13.406Z | HASH_OK |
| UAP-EV-20261205152113-27116cd9 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T15:21:13.480Z | HASH_OK |
| UAP-EV-20261205152113-be2d99ee | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T15:21:13.682Z | HASH_OK |
| UAP-EV-20261205152113-05b0af55 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-05T15:21:13.885Z | HASH_OK |
| UAP-EV-20261205152127-fd001339 | validator_result | uap validate cross_platform.h5_integrity | 1 | 2026-12-05T15:21:27.834Z | HASH_OK |
| UAP-EV-20261205152127-3b696c7b | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T15:21:27.978Z | HASH_OK |
| UAP-EV-20261205152128-af21c67a | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T15:21:28.066Z | HASH_OK |
| UAP-EV-20261205152136-ec2881b0 | validator_result | uap validate delivery.deployment_integrity | 1 | 2026-12-05T15:21:36.181Z | HASH_OK |
| UAP-EV-20261205152136-4ad489b3 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T15:21:36.470Z | HASH_OK |
| UAP-EV-20261205152136-ce319957 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T15:21:36.576Z | HASH_OK |
| UAP-EV-20261205152136-62968475 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T15:21:36.731Z | HASH_OK |
| UAP-EV-20261205152136-18f8f34f | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T15:21:36.977Z | HASH_OK |
| UAP-EV-20261205152137-9c9f6964 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T15:21:37.056Z | HASH_OK |
| UAP-EV-20261205152137-2ea82e69 | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-12-05T15:21:37.174Z | HASH_OK |
| UAP-EV-20261205152138-6ff6aaef | task_step | step:probe.step1 | 0 | 2026-12-05T15:21:38.608Z | HASH_OK |
| UAP-EV-20261205152139-485a0a40 | task_step | step:probe.step1 | 0 | 2026-12-05T15:21:39.005Z | HASH_OK |
| UAP-EV-20261205152139-30efa335 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T15:21:39.790Z | HASH_OK |
| UAP-EV-20261205152252-c238cde9 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T15:22:52.052Z | HASH_OK |
| UAP-EV-20261205152252-6f5002d7 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T15:22:52.285Z | HASH_OK |
| UAP-EV-20261205152252-64f3ddb1 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T15:22:52.403Z | HASH_OK |
| UAP-EV-20261205152331-0294411c | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T15:23:31.916Z | HASH_OK |
| UAP-EV-20261205152332-b24a9bde | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T15:23:32.009Z | HASH_OK |
| UAP-EV-20261205152332-16b5bdb5 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T15:23:32.099Z | HASH_OK |
| UAP-EV-20261205152332-499355d0 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T15:23:32.186Z | HASH_OK |
| UAP-EV-20261205152332-f56132f7 | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T15:23:32.271Z | HASH_OK |
| UAP-EV-20261205152332-5026ab64 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T15:23:32.354Z | HASH_OK |
| UAP-EV-20261205152332-d4343321 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T15:23:32.438Z | HASH_OK |
| UAP-EV-20261205152332-35ac6b82 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T15:23:32.542Z | HASH_OK |
| UAP-EV-20261205152332-2a8faa54 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T15:23:32.803Z | HASH_OK |
| UAP-EV-20261205152332-61e6c04a | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T15:23:32.884Z | HASH_OK |
| UAP-EV-20261205152333-bfbbc8d6 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T15:23:33.048Z | HASH_OK |
| UAP-EV-20261205152334-b23292af | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T15:23:34.185Z | HASH_OK |
| UAP-EV-20261205152334-36905212 | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T15:23:34.348Z | HASH_OK |
| UAP-EV-20261205152339-2bc61296 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-05T15:23:39.917Z | HASH_OK |
| UAP-EV-20261205152340-c4d8eff5 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T15:23:40.111Z | HASH_OK |
| UAP-EV-20261205152340-d5bc06ac | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T15:23:40.193Z | HASH_OK |
| UAP-EV-20261205152340-da4249e4 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T15:23:40.366Z | HASH_OK |
| UAP-EV-20261205152340-3d385cee | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T15:23:40.543Z | HASH_OK |
| UAP-EV-20261205152340-60c35590 | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T15:23:40.863Z | HASH_OK |
| UAP-EV-20261205152340-89d9c5e5 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T15:23:40.940Z | HASH_OK |
| UAP-EV-20261205152341-71223465 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T15:23:41.145Z | HASH_OK |
| UAP-EV-20261205152341-795fdbc2 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-05T15:23:41.355Z | HASH_OK |
| UAP-EV-20261205152502-d3e9d110 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-05T15:25:02.441Z | HASH_OK |
| UAP-EV-20261205152502-e47bcb42 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T15:25:02.676Z | HASH_OK |
| UAP-EV-20261205152502-5265a403 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T15:25:02.762Z | HASH_OK |
| UAP-EV-20261205152510-a9a9eb07 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-05T15:25:10.951Z | HASH_OK |
| UAP-EV-20261205152511-45bc0b08 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T15:25:11.257Z | HASH_OK |
| UAP-EV-20261205152511-2109ff56 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T15:25:11.354Z | HASH_OK |
| UAP-EV-20261205152511-3ce93073 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T15:25:11.516Z | HASH_OK |
| UAP-EV-20261205152511-1c9a5952 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T15:25:11.743Z | HASH_OK |
| UAP-EV-20261205152511-5b8a89a1 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T15:25:11.836Z | HASH_OK |
| UAP-EV-20261205152511-8c7eaf8f | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-12-05T15:25:11.971Z | HASH_OK |
| UAP-EV-20261205152513-2d139fc9 | task_step | step:probe.step1 | 0 | 2026-12-05T15:25:13.388Z | HASH_OK |
| UAP-EV-20261205152513-dbe73b10 | task_step | step:probe.step1 | 0 | 2026-12-05T15:25:13.839Z | HASH_OK |
| UAP-EV-20261205152514-3dd712f5 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-05T15:25:14.604Z | HASH_OK |
| UAP-EV-20261205152555-80961040 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-05T15:25:55.534Z | HASH_OK |
| UAP-EV-20261205152555-0685d5f1 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-05T15:25:55.783Z | HASH_OK |
| UAP-EV-20261205152555-7c140305 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-05T15:25:55.925Z | HASH_OK |
| UAP-EV-20261205152636-1645abeb | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-05T15:26:36.005Z | HASH_OK |
| UAP-EV-20261205152636-81cca8cb | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-05T15:26:36.120Z | HASH_OK |
| UAP-EV-20261205152636-97093c9a | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-05T15:26:36.217Z | HASH_OK |
| UAP-EV-20261205152636-8c94e127 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-05T15:26:36.307Z | HASH_OK |
| UAP-EV-20261205152636-59db3e73 | validator_result | uap validate architecture.consistency | 0 | 2026-12-05T15:26:36.389Z | HASH_OK |
| UAP-EV-20261205152636-1dd51297 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-05T15:26:36.470Z | HASH_OK |
| UAP-EV-20261205152636-ddc1dbf8 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-05T15:26:36.559Z | HASH_OK |
| UAP-EV-20261205152636-47bb53bb | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-05T15:26:36.646Z | HASH_OK |
| UAP-EV-20261205152636-c20e5808 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-05T15:26:36.914Z | HASH_OK |
| UAP-EV-20261205152637-3d9482d3 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-05T15:26:37.001Z | HASH_OK |
| UAP-EV-20261205152637-fac0d32a | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-05T15:26:37.216Z | HASH_OK |
| UAP-EV-20261205152638-9fd66edf | validator_result | uap validate development.coding_compliance | 0 | 2026-12-05T15:26:38.795Z | HASH_OK |
| UAP-EV-20261205152638-98e99b2e | validator_result | uap validate development.review_integrity | 0 | 2026-12-05T15:26:38.995Z | HASH_OK |
| UAP-EV-20261205152644-22b6e387 | validator_result | uap validate development.dependency_integrity | 0 | 2026-12-05T15:26:44.449Z | HASH_OK |
| UAP-EV-20261205152644-1ca61d2d | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-05T15:26:44.633Z | HASH_OK |
| UAP-EV-20261205152644-7eff3c70 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-05T15:26:44.711Z | HASH_OK |
| UAP-EV-20261205152644-106eb983 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-05T15:26:44.873Z | HASH_OK |
| UAP-EV-20261205152645-15235b32 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-05T15:26:45.044Z | HASH_OK |
| UAP-EV-20261205152645-a545db6e | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-05T15:26:45.250Z | HASH_OK |
| UAP-EV-20261205152645-e2e19343 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-05T15:26:45.329Z | HASH_OK |
| UAP-EV-20261205152645-57ca6b0f | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-12-05T15:26:45.448Z | HASH_OK |
| UAP-EV-20261205152645-fa43c791 | validator_result | uap validate security.application_integrity | 0 | 2026-12-05T15:26:45.759Z | HASH_OK |
| UAP-EV-20261205152645-5a41dfa1 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-05T15:26:45.838Z | HASH_OK |
| UAP-EV-20261205152646-bad2ce98 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-05T15:26:46.046Z | HASH_OK |
| UAP-EV-20261205152646-477e345c | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-05T15:26:46.261Z | HASH_OK |
| UAP-EV-20261205152811-3fc46001 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-05T15:28:11.746Z | HASH_OK |
| UAP-EV-20261205152812-09c79cd5 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-05T15:28:12.198Z | HASH_OK |
| UAP-EV-20261205152812-8ee16d5d | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-05T15:28:12.393Z | HASH_OK |
| UAP-EV-20261205152834-8c378538 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-05T15:28:34.301Z | HASH_OK |
| UAP-EV-20261205152835-a455bed3 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-05T15:28:35.043Z | HASH_OK |
| UAP-EV-20261205152835-8ca4cdc9 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-05T15:28:35.268Z | HASH_OK |
| UAP-EV-20261205152835-cc9dab3c | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-05T15:28:35.580Z | HASH_OK |
| UAP-EV-20261205152837-4f07b855 | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-05T15:28:37.208Z | HASH_OK |
| UAP-EV-20261205152837-7250da5c | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-05T15:28:37.368Z | HASH_OK |
| UAP-EV-20261205152837-edc4d405 | cli_command | uap validate --all | 0 | 2026-12-05T15:28:37.542Z | HASH_OK |
| UAP-EV-20261205180720-f0ab6382 | cli_command | uap status | 0 | 2026-12-05T18:07:20.177Z | HASH_OK |
| UAP-EV-20261205183416-51ffbba8 | cli_command | uap status | 0 | 2026-12-05T18:34:16.641Z | HASH_OK |
| UAP-EV-20261205191526-c38eee9e | cli_command | uap status | 0 | 2026-12-05T19:15:26.586Z | HASH_OK |
| UAP-EV-20261206090028-ee08de42 | cli_command | uap status | 0 | 2026-12-06T09:00:28.912Z | HASH_OK |
| UAP-EV-20261206100450-88081c85 | cli_command | uap status | 0 | 2026-12-06T10:04:50.065Z | HASH_OK |
| UAP-EV-20261206112538-9fc581c8 | cli_command | uap status | 0 | 2026-12-06T11:25:38.896Z | HASH_OK |
| UAP-EV-20261206115715-4eb2bbfd | cli_command | uap status | 0 | 2026-12-06T11:57:15.436Z | HASH_OK |
| UAP-EV-20261206132817-e1432deb | cli_command | uap status | 0 | 2026-12-06T13:28:17.911Z | HASH_OK |
| UAP-EV-20261206145755-885e480f | cli_command | uap status | 0 | 2026-12-06T14:57:55.695Z | HASH_OK |
| UAP-EV-20261206162153-085252b1 | cli_command | uap status | 0 | 2026-12-06T16:21:53.125Z | HASH_OK |
| UAP-EV-20261206164441-ef9eb463 | cli_command | uap status | 0 | 2026-12-06T16:44:41.307Z | HASH_OK |
| UAP-EV-20261206201713-822f2caf | cli_command | uap status | 0 | 2026-12-06T20:17:13.506Z | HASH_OK |
| UAP-EV-20261207052600-6ee632d6 | cli_command | uap status | 0 | 2026-12-07T05:26:00.400Z | HASH_OK |
| UAP-EV-20261207062158-f4bbccd1 | cli_command | uap status | 0 | 2026-12-07T06:21:58.383Z | HASH_OK |
| UAP-EV-20261207062544-128fcca8 | cli_command | uap task --help | 3 | 2026-12-07T06:25:44.651Z | HASH_OK |
| UAP-EV-20261207062553-61bba89f | cli_command | uap task create | 3 | 2026-12-07T06:25:53.490Z | HASH_OK |
| UAP-EV-20261207062623-039d62ec | cli_command | uap task create --objective=实现 Uter-Claude(66)/Uter-GPT(67) 独立渠道与六价体系，成本率默认 1.0304 --spec=UAP-01-003,UAP-02-002,UAP-04-001,UAP-05-004,UAP-09-003 --agent=uap-development-agent --scope=local main workspace; preserve existing user changes; no production or database writes | 0 | 2026-12-07T06:26:23.289Z | HASH_OK |
| UAP-EV-20261207085227-93b180c5 | cli_command | uap status | 0 | 2026-12-07T08:52:27.599Z | HASH_OK |
| UAP-EV-20261207111936-cd9f3aec | cli_command | uap status | 0 | 2026-12-07T11:19:36.960Z | HASH_OK |
| UAP-EV-20261207112316-e7195137 | cli_command | uap status | 0 | 2026-12-07T11:23:16.187Z | HASH_OK |
| UAP-EV-20261207113641-248026a2 | cli_command | uap status | 0 | 2026-12-07T11:36:41.403Z | HASH_OK |
| UAP-EV-20261207120257-28e8074c | cli_command | uap status | 0 | 2026-12-07T12:02:57.736Z | HASH_OK |
| UAP-EV-20261207120342-1191612e | cli_command | uap status | 0 | 2026-12-07T12:03:42.862Z | HASH_OK |
| UAP-EV-20261207120353-3fb7adf1 | cli_command | uap --help | 0 | 2026-12-07T12:03:53.072Z | HASH_OK |
| UAP-EV-20261207120403-f44b0e68 | cli_command | uap task list --state=FAILED | 0 | 2026-12-07T12:04:03.494Z | HASH_OK |
| UAP-EV-20261207120405-10c236d5 | cli_command | uap task list --state=WAITING_RECOVERY | 0 | 2026-12-07T12:04:05.301Z | HASH_OK |
| UAP-EV-20261207120458-d4f9b185 | cli_command | uap status --json | 0 | 2026-12-07T12:04:58.731Z | HASH_OK |
| UAP-EV-20261207120545-a2a8a48e | cli_command | uap status | 0 | 2026-12-07T12:05:45.073Z | HASH_OK |
| UAP-EV-20261207120625-266e3f6a | cli_command | uap status | 0 | 2026-12-07T12:06:25.797Z | HASH_OK |
| UAP-EV-20261207134741-2c7a9256 | cli_command | uap --help | 0 | 2026-12-07T13:47:41.079Z | HASH_OK |
| UAP-EV-20261207140840-65fa2e58 | cli_command | uap build --full | 1 | 2026-12-07T14:08:40.985Z | HASH_OK |
| UAP-EV-20261207141130-cf4d757e | cli_command | uap status | 0 | 2026-12-07T14:11:30.672Z | HASH_OK |
| UAP-EV-20261207141519-89543d1d | cli_command | uap --help | 0 | 2026-12-07T14:15:19.715Z | HASH_OK |
| UAP-EV-20261207141606-6387190e | cli_command | uap execution show | 0 | 2026-12-07T14:16:06.375Z | HASH_OK |
| UAP-EV-20261207142124-21ed32b4 | cli_command | uap build | 0 | 2026-12-07T14:21:24.324Z | HASH_OK |
| UAP-EV-20261207142132-3bbc2085 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-07T14:21:32.760Z | HASH_OK |
| UAP-EV-20261207142133-8bafe3e8 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-07T14:21:33.021Z | HASH_OK |
| UAP-EV-20261207142133-069fade1 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-07T14:21:33.177Z | HASH_OK |
| UAP-EV-20261207142133-669b6306 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-07T14:21:33.374Z | HASH_OK |
| UAP-EV-20261207142133-70c1c48e | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-07T14:21:33.559Z | HASH_OK |
| UAP-EV-20261207142133-239220dd | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-07T14:21:33.719Z | HASH_OK |
| UAP-EV-20261207142133-28ad216a | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-07T14:21:33.914Z | HASH_OK |
| UAP-EV-20261207142134-3cabe984 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-07T14:21:34.142Z | HASH_OK |
| UAP-EV-20261207142134-205ff13a | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-07T14:21:34.342Z | HASH_OK |
| UAP-EV-20261207142134-980a8e65 | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-07T14:21:34.567Z | HASH_OK |
| UAP-EV-TEST-DUP-20261207142137-d981b416 | uap_tester_probe | — | 0 | 2026-12-07T14:21:37.609Z | HASH_OK |
| UAP-EV-20261207142138-86cb853e | cli_command | uap status | 0 | 2026-12-07T14:21:38.308Z | HASH_OK |
| UAP-EV-20261207142138-4fe802ba | cli_command | uap status | 0 | 2026-12-07T14:21:38.469Z | HASH_OK |
| UAP-EV-20261207142138-0d964b79 | cli_command | uap status | 0 | 2026-12-07T14:21:38.626Z | HASH_OK |
| UAP-EV-20261207142144-92d26d83 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-07T14:21:44.834Z | HASH_OK |
| UAP-EV-20261207142145-e3ca97de | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-07T14:21:45.087Z | HASH_OK |
| UAP-EV-20261207142145-acc15f09 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-07T14:21:45.281Z | HASH_OK |
| UAP-EV-20261207142145-629f8ef6 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-07T14:21:45.445Z | HASH_OK |
| UAP-EV-20261207142145-6dc0349b | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-07T14:21:45.592Z | HASH_OK |
| UAP-EV-20261207142145-1e55d014 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-07T14:21:45.756Z | HASH_OK |
| UAP-EV-20261207142145-a7626005 | real_code_repair_result | — | 0 | 2026-12-07T14:21:45.906Z | HASH_OK |
| UAP-EV-20261207142535-6bd4fd73 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-07T14:25:35.824Z | HASH_OK |
| UAP-EV-20261207142536-d8742ccd | validator_result | uap validate core.execution_integrity | 0 | 2026-12-07T14:25:36.637Z | HASH_OK |
| UAP-EV-20261207142536-5316fb6a | validator_result | uap validate security.permission_boundary | 0 | 2026-12-07T14:25:36.949Z | HASH_OK |
| UAP-EV-20261207142721-bc95d35c | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-07T14:27:21.318Z | HASH_OK |
| UAP-EV-20261207142721-f1de0b6c | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-07T14:27:21.721Z | HASH_OK |
| UAP-EV-20261207142722-3b696e09 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-07T14:27:22.150Z | HASH_OK |
| UAP-EV-20261207142722-2104ecdb | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-07T14:27:22.503Z | HASH_OK |
| UAP-EV-20261207142722-5a8933c7 | validator_result | uap validate architecture.consistency | 0 | 2026-12-07T14:27:22.874Z | HASH_OK |
| UAP-EV-20261207142723-09d081fd | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-07T14:27:23.121Z | HASH_OK |
| UAP-EV-20261207142723-c5f99420 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-07T14:27:23.371Z | HASH_OK |
| UAP-EV-20261207142723-ed5063ec | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-07T14:27:23.603Z | HASH_OK |
| UAP-EV-20261207142724-be33a912 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-07T14:27:24.729Z | HASH_OK |
| UAP-EV-20261207142725-b5e7622d | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-07T14:27:25.249Z | HASH_OK |
| UAP-EV-20261207142726-4c3a4d73 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-07T14:27:26.118Z | HASH_OK |
| UAP-EV-20261207143419-bcee8992 | cli_command | uap build | 0 | 2026-12-07T14:34:19.400Z | HASH_OK |
| UAP-EV-20261207143429-5578d26b | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-07T14:34:29.582Z | HASH_OK |
| UAP-EV-20261207143429-44d88ec2 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-07T14:34:29.864Z | HASH_OK |
| UAP-EV-20261207143430-1cf28aa0 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-07T14:34:30.038Z | HASH_OK |
| UAP-EV-20261207143430-745b058c | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-07T14:34:30.209Z | HASH_OK |
| UAP-EV-20261207143430-852d1646 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-07T14:34:30.382Z | HASH_OK |
| UAP-EV-20261207143430-e1701ec3 | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-07T14:34:30.540Z | HASH_OK |
| UAP-EV-20261207143430-19325426 | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-07T14:34:30.738Z | HASH_OK |
| UAP-EV-20261207143430-bdb450f5 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-07T14:34:30.920Z | HASH_OK |
| UAP-EV-20261207143431-6e900187 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-07T14:34:31.103Z | HASH_OK |
| UAP-EV-20261207143431-7e6013f9 | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-07T14:34:31.283Z | HASH_OK |
| UAP-EV-TEST-DUP-20261207143435-9274c3eb | uap_tester_probe | — | 0 | 2026-12-07T14:34:35.171Z | HASH_OK |
| UAP-EV-20261207143436-8132e2e5 | cli_command | uap status | 0 | 2026-12-07T14:34:36.072Z | HASH_OK |
| UAP-EV-20261207143436-54db997a | cli_command | uap status | 0 | 2026-12-07T14:34:36.236Z | HASH_OK |
| UAP-EV-20261207143436-3d5981d0 | cli_command | uap status | 0 | 2026-12-07T14:34:36.412Z | HASH_OK |
| UAP-EV-20261207143443-3e42a4f4 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-07T14:34:43.053Z | HASH_OK |
| UAP-EV-20261207143443-4efb17e8 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-07T14:34:43.349Z | HASH_OK |
| UAP-EV-20261207143443-658824bd | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-07T14:34:43.539Z | HASH_OK |
| UAP-EV-20261207143443-356b2bd7 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-07T14:34:43.814Z | HASH_OK |
| UAP-EV-20261207143444-f513e4bf | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-07T14:34:44.037Z | HASH_OK |
| UAP-EV-20261207143444-3ae6e642 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-07T14:34:44.219Z | HASH_OK |
| UAP-EV-20261207143444-cf0d374b | real_code_repair_result | — | 0 | 2026-12-07T14:34:44.401Z | HASH_OK |
| UAP-EV-20261207143746-0c8b8935 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-07T14:37:46.767Z | HASH_OK |
| UAP-EV-20261207143747-0ffb6c30 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-07T14:37:47.533Z | HASH_OK |
| UAP-EV-20261207143747-ff1c2a0c | validator_result | uap validate security.permission_boundary | 0 | 2026-12-07T14:37:47.818Z | HASH_OK |
| UAP-EV-20261207143925-2b82a9f2 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-07T14:39:25.838Z | HASH_OK |
| UAP-EV-20261207143926-dd448688 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-07T14:39:26.052Z | HASH_OK |
| UAP-EV-20261207143926-9379e703 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-07T14:39:26.289Z | HASH_OK |
| UAP-EV-20261207143926-60af37bc | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-07T14:39:26.522Z | HASH_OK |
| UAP-EV-20261207143926-f6c48d3e | validator_result | uap validate architecture.consistency | 0 | 2026-12-07T14:39:26.724Z | HASH_OK |
| UAP-EV-20261207143926-4fd615a0 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-07T14:39:26.896Z | HASH_OK |
| UAP-EV-20261207143927-5723f0c9 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-07T14:39:27.070Z | HASH_OK |
| UAP-EV-20261207143927-c05ce6fb | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-07T14:39:27.261Z | HASH_OK |
| UAP-EV-20261207143927-7fc91b31 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-07T14:39:27.862Z | HASH_OK |
| UAP-EV-20261207143928-7f728e4a | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-07T14:39:28.061Z | HASH_OK |
| UAP-EV-20261207143928-9e53e66f | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-07T14:39:28.484Z | HASH_OK |
| UAP-EV-20261207143931-2560a59f | validator_result | uap validate development.coding_compliance | 0 | 2026-12-07T14:39:31.148Z | HASH_OK |
| UAP-EV-20261207143931-8357bd6a | validator_result | uap validate development.review_integrity | 0 | 2026-12-07T14:39:31.554Z | HASH_OK |
| UAP-EV-20261207143941-e5945827 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-07T14:39:41.992Z | HASH_OK |
| UAP-EV-20261207143942-3cb0e1aa | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-07T14:39:42.429Z | HASH_OK |
| UAP-EV-20261207143942-6628423d | validator_result | uap validate quality.test_integrity | 0 | 2026-12-07T14:39:42.619Z | HASH_OK |
| UAP-EV-20261207143942-0ba9f779 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-07T14:39:42.962Z | HASH_OK |
| UAP-EV-20261207143943-d8fa2a8b | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-07T14:39:43.378Z | HASH_OK |
| UAP-EV-20261207143944-531e6dc1 | validator_result | uap validate security.application_integrity | 0 | 2026-12-07T14:39:44.058Z | HASH_OK |
| UAP-EV-20261207143944-0bf62c95 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-07T14:39:44.249Z | HASH_OK |
| UAP-EV-20261207143944-7a4d5d9a | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-07T14:39:44.723Z | HASH_OK |
| UAP-EV-20261207143945-ab1adc64 | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-07T14:39:45.233Z | HASH_OK |
| UAP-EV-20261207144118-951a5082 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-07T14:41:18.863Z | HASH_OK |
| UAP-EV-20261207144119-9b79a374 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-07T14:41:19.262Z | HASH_OK |
| UAP-EV-20261207144119-c4f6ae5b | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-07T14:41:19.518Z | HASH_OK |
| UAP-EV-20261207144142-c9c2127a | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-07T14:41:42.373Z | HASH_OK |
| UAP-EV-20261207144143-4e4ad295 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-07T14:41:43.178Z | HASH_OK |
| UAP-EV-20261207144143-a4eda99f | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-07T14:41:43.442Z | HASH_OK |
| UAP-EV-20261207144143-7b9b65aa | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-07T14:41:43.896Z | HASH_OK |
| UAP-EV-20261207144144-6dc1bb1e | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-07T14:41:44.578Z | HASH_OK |
| UAP-EV-20261207144144-3f918a45 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-07T14:41:44.810Z | HASH_OK |
| UAP-EV-20261207144145-b7961383 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-07T14:41:45.144Z | HASH_OK |
| UAP-EV-20261207144148-2c49789c | task_step | step:probe.step1 | 0 | 2026-12-07T14:41:48.920Z | HASH_OK |
| UAP-EV-20261207144149-4e5942f5 | task_step | step:probe.step1 | 0 | 2026-12-07T14:41:49.971Z | HASH_OK |
| UAP-EV-20261207144152-8c1b7d58 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T14:41:52.112Z | HASH_OK |
| UAP-EV-20261207144156-78d7aa89 | task_step | step:probe.step1 | 0 | 2026-12-07T14:41:56.334Z | HASH_OK |
| UAP-EV-20261207144157-bda282d0 | task_step | step:probe.step1 | 0 | 2026-12-07T14:41:57.505Z | HASH_OK |
| UAP-EV-20261207144159-91c706ed | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T14:41:59.634Z | HASH_OK |
| UAP-EV-20261207144203-4ee7ce9e | task_step | step:probe.step1 | 0 | 2026-12-07T14:42:03.418Z | HASH_OK |
| UAP-EV-20261207144204-098d2bf9 | task_step | step:probe.step1 | 0 | 2026-12-07T14:42:04.340Z | HASH_OK |
| UAP-EV-20261207144206-6d4b90b8 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T14:42:06.306Z | HASH_OK |
| UAP-EV-20261207144210-9d02abcc | task_step | step:probe.step1 | 0 | 2026-12-07T14:42:10.113Z | HASH_OK |
| UAP-EV-20261207144211-dcc1ff0b | task_step | step:probe.step1 | 0 | 2026-12-07T14:42:11.053Z | HASH_OK |
| UAP-EV-20261207144213-b01aabca | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T14:42:13.115Z | HASH_OK |
| UAP-EV-20261207144217-ebe932ab | task_step | step:probe.step1 | 0 | 2026-12-07T14:42:17.095Z | HASH_OK |
| UAP-EV-20261207144218-aff357e1 | task_step | step:probe.step1 | 0 | 2026-12-07T14:42:18.056Z | HASH_OK |
| UAP-EV-20261207144220-edeb3ab6 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T14:42:20.155Z | HASH_OK |
| UAP-EV-20261207144222-767e3a92 | task_step | step:__health_step__ | 0 | 2026-12-07T14:42:22.052Z | HASH_OK |
| UAP-EV-20261207144222-6b74b341 | task_result | uap task run UAP-TASK-HEALTH-20261207144221-4e05e312 | 0 | 2026-12-07T14:42:22.650Z | HASH_OK |
| UAP-EV-20261207144223-1d393f7f | task_step | step:probe.step1 | 0 | 2026-12-07T14:42:23.702Z | HASH_OK |
| UAP-EV-20261207144224-dfd91bda | recovery | uap task resume UAP-TASK-INTERRUPT-20261207144223-abf852ca | 0 | 2026-12-07T14:42:24.204Z | HASH_OK |
| UAP-EV-20261207144224-e1e371e7 | task_step | step:probe.step2 | 0 | 2026-12-07T14:42:24.581Z | HASH_OK |
| UAP-EV-20261207144224-b9ea82b4 | task_step | step:probe.step3 | 0 | 2026-12-07T14:42:24.863Z | HASH_OK |
| UAP-EV-20261207144225-7a24b29f | task_result | uap task run UAP-TASK-INTERRUPT-20261207144223-abf852ca | 0 | 2026-12-07T14:42:25.315Z | HASH_OK |
| UAP-EV-20261207144225-25e1352e | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261207144223-abf852ca | 0 | 2026-12-07T14:42:25.678Z | HASH_OK |
| UAP-EV-20261207144225-bfa36d94 | health_probe | evidence-engine.health() | 0 | 2026-12-07T14:42:25.871Z | HASH_OK |
| UAP-EV-20261207144227-d2d5b523 | task_step | step:probe.step1 | 0 | 2026-12-07T14:42:27.386Z | HASH_OK |
| UAP-EV-20261207144227-e097d03b | recovery | uap task resume UAP-TASK-INTERRUPT-20261207144227-5fec6af5 | 0 | 2026-12-07T14:42:27.856Z | HASH_OK |
| UAP-EV-20261207144228-b0753b44 | task_step | step:probe.step2 | 0 | 2026-12-07T14:42:28.262Z | HASH_OK |
| UAP-EV-20261207144228-cea4676b | task_step | step:probe.step3 | 0 | 2026-12-07T14:42:28.517Z | HASH_OK |
| UAP-EV-20261207144228-33ac7136 | task_result | uap task run UAP-TASK-INTERRUPT-20261207144227-5fec6af5 | 0 | 2026-12-07T14:42:28.938Z | HASH_OK |
| UAP-EV-20261207144229-06076502 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261207144227-5fec6af5 | 0 | 2026-12-07T14:42:29.257Z | HASH_OK |
| UAP-EV-20261207144229-6fdf071f | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-07T14:42:29.933Z | HASH_OK |
| UAP-EV-20261207144230-10dd17b9 | task_result | uap task run UAP-TASK-TEST-20261207144229-5952eca7 | 0 | 2026-12-07T14:42:30.401Z | HASH_OK |
| UAP-EV-20261207144230-ff8eccfd | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-07T14:42:30.914Z | HASH_OK |
| UAP-EV-20261207144231-dba29b7e | task_result | uap task run UAP-TASK-TEST-20261207144230-135c8ab0 | 1 | 2026-12-07T14:42:31.375Z | HASH_OK |
| UAP-EV-TEST-20261207144231-f535b227 | uap_tester_probe | uap test | 0 | 2026-12-07T14:42:31.687Z | HASH_OK |
| UAP-EV-20261207144232-d96c68ca | workflow_step | workflow:validate_environment | 0 | 2026-12-07T14:42:32.363Z | HASH_OK |
| UAP-EV-20261207144232-99e96c04 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-07T14:42:32.792Z | HASH_OK |
| UAP-EV-20261207144232-fddde4e1 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-07T14:42:32.960Z | HASH_OK |
| UAP-EV-20261207144233-4d578796 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-07T14:42:33.256Z | HASH_OK |
| UAP-EV-20261207144233-76926fc8 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-07T14:42:33.439Z | HASH_OK |
| UAP-EV-20261207144233-af25d454 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-07T14:42:33.709Z | HASH_OK |
| UAP-EV-20261207144233-aaf0b91d | task_step | step:inspect_balance_ledger | 0 | 2026-12-07T14:42:33.883Z | HASH_OK |
| UAP-EV-20261207144234-34d8f503 | workflow_step | workflow:test_idempotency | 0 | 2026-12-07T14:42:34.157Z | HASH_OK |
| UAP-EV-20261207144234-59fe2c61 | task_step | step:test_idempotency | 0 | 2026-12-07T14:42:34.341Z | HASH_OK |
| UAP-EV-20261207144234-b1c3cb76 | workflow_step | workflow:test_concurrency | 0 | 2026-12-07T14:42:34.634Z | HASH_OK |
| UAP-EV-20261207144234-ff0a81a6 | task_step | step:test_concurrency | 0 | 2026-12-07T14:42:34.808Z | HASH_OK |
| UAP-EV-20261207144235-2b0dca30 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-07T14:42:35.101Z | HASH_OK |
| UAP-EV-20261207144235-bd9bf793 | task_step | step:test_duplicate_notifications | 0 | 2026-12-07T14:42:35.284Z | HASH_OK |
| UAP-EV-20261207144235-63a93fc3 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-07T14:42:35.567Z | HASH_OK |
| UAP-EV-20261207144235-34cbc09b | task_step | step:test_failure_recovery | 0 | 2026-12-07T14:42:35.758Z | HASH_OK |
| UAP-EV-20261207144236-09bb24cf | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-07T14:42:36.054Z | HASH_OK |
| UAP-EV-20261207144236-50e45dc1 | task_step | step:verify_reconciliation | 0 | 2026-12-07T14:42:36.255Z | HASH_OK |
| UAP-EV-20261207144236-03902a83 | task_result | uap task run UAP-TASK-20261207144232-bae87b5f | 0 | 2026-12-07T14:42:36.753Z | HASH_OK |
| UAP-EV-20261207144330-b5d3e8b7 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-07T14:43:30.978Z | HASH_OK |
| UAP-EV-20261207144331-5dae89d7 | cli_command | uap test --all | 0 | 2026-12-07T14:43:31.514Z | HASH_OK |
| UAP-EV-20261207150423-f4be7d09 | cli_command | uap --help | 0 | 2026-12-07T15:04:23.958Z | HASH_OK |
| UAP-EV-20261207151410-b5d02d67 | task_step | step:__health_step__ | 0 | 2026-12-07T15:14:10.905Z | HASH_OK |
| UAP-EV-20261207151411-e25ec869 | task_result | uap task run UAP-TASK-HEALTH-20261207151410-f22ec913 | 0 | 2026-12-07T15:14:11.194Z | HASH_OK |
| UAP-EV-20261207151411-b00301f0 | task_step | step:probe.step1 | 0 | 2026-12-07T15:14:11.586Z | HASH_OK |
| UAP-EV-20261207151411-1c6a33ba | recovery | uap task resume UAP-TASK-INTERRUPT-20261207151411-be4cf7fb | 0 | 2026-12-07T15:14:11.790Z | HASH_OK |
| UAP-EV-20261207151411-cbb04239 | task_step | step:probe.step2 | 0 | 2026-12-07T15:14:11.928Z | HASH_OK |
| UAP-EV-20261207151412-29c477e5 | task_step | step:probe.step3 | 0 | 2026-12-07T15:14:12.035Z | HASH_OK |
| UAP-EV-20261207151412-c0e9095e | task_result | uap task run UAP-TASK-INTERRUPT-20261207151411-be4cf7fb | 0 | 2026-12-07T15:14:12.208Z | HASH_OK |
| UAP-EV-20261207151412-f8eced62 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261207151411-be4cf7fb | 0 | 2026-12-07T15:14:12.346Z | HASH_OK |
| UAP-EV-20261207151412-e567efb8 | health_probe | evidence-engine.health() | 0 | 2026-12-07T15:14:12.419Z | HASH_OK |
| UAP-EV-20261207151412-fc641558 | runtime_start | uap doctor | 0 | 2026-12-07T15:14:12.649Z | HASH_OK |
| UAP-EV-20261207151412-f22d6da4 | task_step | step:probe.step1 | 0 | 2026-12-07T15:14:12.885Z | HASH_OK |
| UAP-EV-20261207151413-fe7e7211 | recovery | uap task resume UAP-TASK-INTERRUPT-20261207151412-2446827e | 0 | 2026-12-07T15:14:13.075Z | HASH_OK |
| UAP-EV-20261207151413-d6a2663f | task_step | step:probe.step2 | 0 | 2026-12-07T15:14:13.214Z | HASH_OK |
| UAP-EV-20261207151413-5cc6a699 | task_step | step:probe.step3 | 0 | 2026-12-07T15:14:13.315Z | HASH_OK |
| UAP-EV-20261207151413-6a5d7774 | task_result | uap task run UAP-TASK-INTERRUPT-20261207151412-2446827e | 0 | 2026-12-07T15:14:13.497Z | HASH_OK |
| UAP-EV-20261207151413-821f6067 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261207151412-2446827e | 0 | 2026-12-07T15:14:13.649Z | HASH_OK |
| UAP-EV-20261207151413-2a207c03 | cli_command | uap doctor | 0 | 2026-12-07T15:14:13.729Z | HASH_OK |
| UAP-EV-20261207151537-36035742 | cli_command | uap build | 0 | 2026-12-07T15:15:37.949Z | HASH_OK |
| UAP-EV-20261207151541-f55b93ca | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-07T15:15:41.773Z | HASH_OK |
| UAP-EV-20261207151541-9fad313d | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-07T15:15:41.884Z | HASH_OK |
| UAP-EV-20261207151541-07a952a9 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-07T15:15:41.957Z | HASH_OK |
| UAP-EV-20261207151542-3a27b53d | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-07T15:15:42.027Z | HASH_OK |
| UAP-EV-20261207151542-7ec386a3 | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-07T15:15:42.096Z | HASH_OK |
| UAP-EV-20261207151542-0662f7de | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-07T15:15:42.166Z | HASH_OK |
| UAP-EV-20261207151542-13de208a | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-07T15:15:42.232Z | HASH_OK |
| UAP-EV-20261207151542-99c5385c | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-07T15:15:42.299Z | HASH_OK |
| UAP-EV-20261207151542-3b7ca693 | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-07T15:15:42.365Z | HASH_OK |
| UAP-EV-20261207151542-8737ba65 | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-07T15:15:42.431Z | HASH_OK |
| UAP-EV-TEST-DUP-20261207151543-0182f206 | uap_tester_probe | — | 0 | 2026-12-07T15:15:43.465Z | HASH_OK |
| UAP-EV-20261207151543-e2bcf53c | cli_command | uap status | 0 | 2026-12-07T15:15:43.752Z | HASH_OK |
| UAP-EV-20261207151543-dec2e421 | cli_command | uap status | 0 | 2026-12-07T15:15:43.820Z | HASH_OK |
| UAP-EV-20261207151543-50c5caf0 | cli_command | uap status | 0 | 2026-12-07T15:15:43.880Z | HASH_OK |
| UAP-EV-20261207151547-5e78d254 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-07T15:15:47.526Z | HASH_OK |
| UAP-EV-20261207151547-f07eacf8 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-07T15:15:47.703Z | HASH_OK |
| UAP-EV-20261207151547-8566ccff | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-07T15:15:47.774Z | HASH_OK |
| UAP-EV-20261207151547-57962f8a | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-07T15:15:47.921Z | HASH_OK |
| UAP-EV-20261207151548-82b1c378 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-07T15:15:48.078Z | HASH_OK |
| UAP-EV-20261207151548-de3f9807 | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-07T15:15:48.206Z | HASH_OK |
| UAP-EV-20261207151548-aea51ceb | real_code_repair_result | — | 0 | 2026-12-07T15:15:48.281Z | HASH_OK |
| UAP-EV-20261207151706-d5772c41 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-07T15:17:06.896Z | HASH_OK |
| UAP-EV-20261207151707-d31bd6f4 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-07T15:17:07.112Z | HASH_OK |
| UAP-EV-20261207151707-09584890 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-07T15:17:07.229Z | HASH_OK |
| UAP-EV-20261207151745-8d1a4e90 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-07T15:17:45.832Z | HASH_OK |
| UAP-EV-20261207151745-5b440caa | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-07T15:17:45.916Z | HASH_OK |
| UAP-EV-20261207151746-84090a0d | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-07T15:17:46.002Z | HASH_OK |
| UAP-EV-20261207151746-ebc3ddfb | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-07T15:17:46.083Z | HASH_OK |
| UAP-EV-20261207151746-2755d985 | validator_result | uap validate architecture.consistency | 0 | 2026-12-07T15:17:46.157Z | HASH_OK |
| UAP-EV-20261207151746-8791041c | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-07T15:17:46.231Z | HASH_OK |
| UAP-EV-20261207151746-e75463e8 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-07T15:17:46.304Z | HASH_OK |
| UAP-EV-20261207151746-1f3187f9 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-07T15:17:46.373Z | HASH_OK |
| UAP-EV-20261207151746-520c8c96 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-07T15:17:46.578Z | HASH_OK |
| UAP-EV-20261207151746-7bb42885 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-07T15:17:46.650Z | HASH_OK |
| UAP-EV-20261207151746-b3814acd | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-07T15:17:46.793Z | HASH_OK |
| UAP-EV-20261207151747-a79312d6 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-07T15:17:47.780Z | HASH_OK |
| UAP-EV-20261207151747-b942329f | validator_result | uap validate development.review_integrity | 0 | 2026-12-07T15:17:47.923Z | HASH_OK |
| UAP-EV-20261207151752-e93bb1ae | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-07T15:17:52.827Z | HASH_OK |
| UAP-EV-20261207151752-d48ca551 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-07T15:17:52.987Z | HASH_OK |
| UAP-EV-20261207151753-09dac352 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-07T15:17:53.057Z | HASH_OK |
| UAP-EV-20261207151753-d168579b | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-07T15:17:53.201Z | HASH_OK |
| UAP-EV-20261207151753-ce56644d | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-07T15:17:53.352Z | HASH_OK |
| UAP-EV-20261207151753-c604fcf6 | validator_result | uap validate security.application_integrity | 0 | 2026-12-07T15:17:53.623Z | HASH_OK |
| UAP-EV-20261207151753-7b8fbec7 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-07T15:17:53.696Z | HASH_OK |
| UAP-EV-20261207151753-63f1dcab | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-07T15:17:53.898Z | HASH_OK |
| UAP-EV-20261207151754-b9a30f9b | validator_result | uap validate cross_platform.web_integrity | 1 | 2026-12-07T15:17:54.089Z | HASH_OK |
| UAP-EV-20261207151915-daac018b | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-07T15:19:15.511Z | HASH_OK |
| UAP-EV-20261207151915-73b2d665 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-07T15:19:15.647Z | HASH_OK |
| UAP-EV-20261207151915-619e7343 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-07T15:19:15.731Z | HASH_OK |
| UAP-EV-20261207151922-7219cd1c | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-07T15:19:22.560Z | HASH_OK |
| UAP-EV-20261207151922-776b10ca | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-07T15:19:22.862Z | HASH_OK |
| UAP-EV-20261207151922-8186c19d | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-07T15:19:22.959Z | HASH_OK |
| UAP-EV-20261207151923-ee4c755d | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-07T15:19:23.113Z | HASH_OK |
| UAP-EV-20261207151923-73e9a9bf | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-07T15:19:23.324Z | HASH_OK |
| UAP-EV-20261207151923-93adea46 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-07T15:19:23.407Z | HASH_OK |
| UAP-EV-20261207151923-09cc0b48 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-07T15:19:23.522Z | HASH_OK |
| UAP-EV-20261207151924-174a4aa9 | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:24.964Z | HASH_OK |
| UAP-EV-20261207151925-b9bbfcb9 | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:25.321Z | HASH_OK |
| UAP-EV-20261207151926-059f8298 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:19:26.130Z | HASH_OK |
| UAP-EV-20261207151927-2a7c468e | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:27.726Z | HASH_OK |
| UAP-EV-20261207151928-3c1d5a1f | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:28.089Z | HASH_OK |
| UAP-EV-20261207151928-f8e90e3e | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:19:28.904Z | HASH_OK |
| UAP-EV-20261207151930-94bebed0 | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:30.498Z | HASH_OK |
| UAP-EV-20261207151930-8bdcbf59 | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:30.858Z | HASH_OK |
| UAP-EV-20261207151931-48f72980 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:19:31.688Z | HASH_OK |
| UAP-EV-20261207151933-9f39464f | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:33.257Z | HASH_OK |
| UAP-EV-20261207151933-c50ea02a | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:33.615Z | HASH_OK |
| UAP-EV-20261207151934-3032c2cd | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:19:34.451Z | HASH_OK |
| UAP-EV-20261207151936-0b524502 | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:36.107Z | HASH_OK |
| UAP-EV-20261207151936-5496fd9e | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:36.472Z | HASH_OK |
| UAP-EV-20261207151937-1995178a | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:19:37.314Z | HASH_OK |
| UAP-EV-20261207151938-c0b0f7bc | task_step | step:__health_step__ | 0 | 2026-12-07T15:19:38.085Z | HASH_OK |
| UAP-EV-20261207151938-0492500c | task_result | uap task run UAP-TASK-HEALTH-20261207151937-2ffbb7e8 | 0 | 2026-12-07T15:19:38.325Z | HASH_OK |
| UAP-EV-20261207151938-b026216a | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:38.734Z | HASH_OK |
| UAP-EV-20261207151938-119f7b0e | recovery | uap task resume UAP-TASK-INTERRUPT-20261207151938-77fe8466 | 0 | 2026-12-07T15:19:38.936Z | HASH_OK |
| UAP-EV-20261207151939-f2b78e8e | task_step | step:probe.step2 | 0 | 2026-12-07T15:19:39.082Z | HASH_OK |
| UAP-EV-20261207151939-0396f147 | task_step | step:probe.step3 | 0 | 2026-12-07T15:19:39.188Z | HASH_OK |
| UAP-EV-20261207151939-621c609f | task_result | uap task run UAP-TASK-INTERRUPT-20261207151938-77fe8466 | 0 | 2026-12-07T15:19:39.372Z | HASH_OK |
| UAP-EV-20261207151939-434fd654 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261207151938-77fe8466 | 0 | 2026-12-07T15:19:39.513Z | HASH_OK |
| UAP-EV-20261207151939-37a68082 | health_probe | evidence-engine.health() | 0 | 2026-12-07T15:19:39.586Z | HASH_OK |
| UAP-EV-20261207151940-12fa13cc | task_step | step:probe.step1 | 0 | 2026-12-07T15:19:40.157Z | HASH_OK |
| UAP-EV-20261207151940-02d6b964 | recovery | uap task resume UAP-TASK-INTERRUPT-20261207151940-56b5bc33 | 0 | 2026-12-07T15:19:40.361Z | HASH_OK |
| UAP-EV-20261207151940-e20c0c09 | task_step | step:probe.step2 | 0 | 2026-12-07T15:19:40.506Z | HASH_OK |
| UAP-EV-20261207151940-1d8d2d69 | task_step | step:probe.step3 | 0 | 2026-12-07T15:19:40.618Z | HASH_OK |
| UAP-EV-20261207151940-d9bfb3b8 | task_result | uap task run UAP-TASK-INTERRUPT-20261207151940-56b5bc33 | 0 | 2026-12-07T15:19:40.803Z | HASH_OK |
| UAP-EV-20261207151940-0163d15d | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261207151940-56b5bc33 | 0 | 2026-12-07T15:19:40.951Z | HASH_OK |
| UAP-EV-20261207151941-4d5290ce | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-07T15:19:41.180Z | HASH_OK |
| UAP-EV-20261207151941-47f6ad6b | task_result | uap task run UAP-TASK-TEST-20261207151941-29e335ff | 0 | 2026-12-07T15:19:41.364Z | HASH_OK |
| UAP-EV-20261207151941-74099665 | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-07T15:19:41.591Z | HASH_OK |
| UAP-EV-20261207151941-289a2eb9 | task_result | uap task run UAP-TASK-TEST-20261207151941-eae7d46b | 1 | 2026-12-07T15:19:41.776Z | HASH_OK |
| UAP-EV-TEST-20261207151941-671bc06a | uap_tester_probe | uap test | 0 | 2026-12-07T15:19:41.902Z | HASH_OK |
| UAP-EV-20261207151942-8b3c945a | workflow_step | workflow:validate_environment | 0 | 2026-12-07T15:19:42.168Z | HASH_OK |
| UAP-EV-20261207151942-4c98b81a | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-07T15:19:42.341Z | HASH_OK |
| UAP-EV-20261207151942-4dc25889 | task_step | step:inspect_payment_state_machine | 0 | 2026-12-07T15:19:42.410Z | HASH_OK |
| UAP-EV-20261207151942-47552728 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-07T15:19:42.519Z | HASH_OK |
| UAP-EV-20261207151942-65c93118 | task_step | step:inspect_refund_state_machine | 0 | 2026-12-07T15:19:42.588Z | HASH_OK |
| UAP-EV-20261207151942-0721de5f | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-07T15:19:42.699Z | HASH_OK |
| UAP-EV-20261207151942-9da42dcd | task_step | step:inspect_balance_ledger | 0 | 2026-12-07T15:19:42.768Z | HASH_OK |
| UAP-EV-20261207151942-f0bce81c | workflow_step | workflow:test_idempotency | 0 | 2026-12-07T15:19:42.876Z | HASH_OK |
| UAP-EV-20261207151942-3b90b2fc | task_step | step:test_idempotency | 0 | 2026-12-07T15:19:42.946Z | HASH_OK |
| UAP-EV-20261207151943-ad5d9166 | workflow_step | workflow:test_concurrency | 0 | 2026-12-07T15:19:43.053Z | HASH_OK |
| UAP-EV-20261207151943-b32bedcd | task_step | step:test_concurrency | 0 | 2026-12-07T15:19:43.123Z | HASH_OK |
| UAP-EV-20261207151943-e0faf088 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-07T15:19:43.232Z | HASH_OK |
| UAP-EV-20261207151943-4a43cd18 | task_step | step:test_duplicate_notifications | 0 | 2026-12-07T15:19:43.302Z | HASH_OK |
| UAP-EV-20261207151943-e8bbce01 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-07T15:19:43.411Z | HASH_OK |
| UAP-EV-20261207151943-1d2ece63 | task_step | step:test_failure_recovery | 0 | 2026-12-07T15:19:43.480Z | HASH_OK |
| UAP-EV-20261207151943-eb142117 | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-07T15:19:43.592Z | HASH_OK |
| UAP-EV-20261207151943-dd541cee | task_step | step:verify_reconciliation | 0 | 2026-12-07T15:19:43.662Z | HASH_OK |
| UAP-EV-20261207151943-c49b3a73 | task_result | uap task run UAP-TASK-20261207151942-7fc0ac18 | 0 | 2026-12-07T15:19:43.845Z | HASH_OK |
| UAP-EV-20261207152001-7167b4e5 | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-07T15:20:01.124Z | HASH_OK |
| UAP-EV-20261207152001-9bc11ed3 | cli_command | uap test --all | 0 | 2026-12-07T15:20:01.241Z | HASH_OK |
| UAP-EV-20261207152111-da24401f | cli_command | uap build | 0 | 2026-12-07T15:21:11.282Z | HASH_OK |
| UAP-EV-20261207152115-ba16ec43 | uap_tester_probe | hygiene probe 0 | 0 | 2026-12-07T15:21:15.025Z | HASH_OK |
| UAP-EV-20261207152115-06610e20 | uap_tester_probe | hygiene probe 1 | 0 | 2026-12-07T15:21:15.145Z | HASH_OK |
| UAP-EV-20261207152115-c5e9ef73 | uap_tester_probe | hygiene probe 2 | 0 | 2026-12-07T15:21:15.218Z | HASH_OK |
| UAP-EV-20261207152115-0fb20cf7 | uap_tester_probe | hygiene probe 3 | 0 | 2026-12-07T15:21:15.289Z | HASH_OK |
| UAP-EV-20261207152115-d163e6fa | uap_tester_probe | hygiene probe 4 | 0 | 2026-12-07T15:21:15.358Z | HASH_OK |
| UAP-EV-20261207152115-c1020f6c | uap_tester_probe | hygiene probe 5 | 0 | 2026-12-07T15:21:15.430Z | HASH_OK |
| UAP-EV-20261207152115-7907b51f | uap_tester_probe | hygiene probe 6 | 0 | 2026-12-07T15:21:15.502Z | HASH_OK |
| UAP-EV-20261207152115-1a98e137 | uap_tester_probe | hygiene probe 7 | 0 | 2026-12-07T15:21:15.572Z | HASH_OK |
| UAP-EV-20261207152115-2e4e3bcf | uap_tester_probe | hygiene probe 8 | 0 | 2026-12-07T15:21:15.642Z | HASH_OK |
| UAP-EV-20261207152115-c1cdfa1a | uap_tester_probe | hygiene probe 9 | 0 | 2026-12-07T15:21:15.711Z | HASH_OK |
| UAP-EV-TEST-DUP-20261207152116-f173f0f9 | uap_tester_probe | — | 0 | 2026-12-07T15:21:16.837Z | HASH_OK |
| UAP-EV-20261207152117-003040f6 | cli_command | uap status | 0 | 2026-12-07T15:21:17.140Z | HASH_OK |
| UAP-EV-20261207152117-db7b91d2 | cli_command | uap status | 0 | 2026-12-07T15:21:17.211Z | HASH_OK |
| UAP-EV-20261207152117-5a80939d | cli_command | uap status | 0 | 2026-12-07T15:21:17.279Z | HASH_OK |
| UAP-EV-20261207152119-e57dd128 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 1 | 2026-12-07T15:21:19.937Z | HASH_OK |
| UAP-EV-20261207152120-63fddf28 | real_code_repair_command | node .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-07T15:21:20.055Z | HASH_OK |
| UAP-EV-20261207152120-dded6fe4 | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-07T15:21:20.125Z | HASH_OK |
| UAP-EV-20261207152120-9a99cc5a | real_code_repair_command | node --check .uap/tests/fixtures/repair-canary.repro.mjs | 0 | 2026-12-07T15:21:20.195Z | HASH_OK |
| UAP-EV-20261207152120-5cfe7863 | real_code_repair_command | git diff --check -- .uap/tests/fixtures/repair-canary.mjs | 0 | 2026-12-07T15:21:20.267Z | HASH_OK |
| UAP-EV-20261207152120-033c8d5a | real_code_repair_command | node .uap/engines/auto-repair/independent-review.mjs | 0 | 2026-12-07T15:21:20.339Z | HASH_OK |
| UAP-EV-20261207152120-8ddca9e2 | real_code_repair_result | — | 0 | 2026-12-07T15:21:20.413Z | HASH_OK |
| UAP-EV-20261207152238-1c930ac1 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-07T15:22:38.964Z | HASH_OK |
| UAP-EV-20261207152239-8af23d31 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-07T15:22:39.189Z | HASH_OK |
| UAP-EV-20261207152239-629d5117 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-07T15:22:39.306Z | HASH_OK |
| UAP-EV-20261207152326-c39f2e4d | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-07T15:23:26.809Z | HASH_OK |
| UAP-EV-20261207152326-36c4a9c1 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-07T15:23:26.904Z | HASH_OK |
| UAP-EV-20261207152327-afee3834 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-07T15:23:27.000Z | HASH_OK |
| UAP-EV-20261207152327-6de85243 | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-07T15:23:27.090Z | HASH_OK |
| UAP-EV-20261207152327-82b5f27f | validator_result | uap validate architecture.consistency | 0 | 2026-12-07T15:23:27.172Z | HASH_OK |
| UAP-EV-20261207152327-b398625d | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-07T15:23:27.252Z | HASH_OK |
| UAP-EV-20261207152327-5ea3fcb0 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-07T15:23:27.330Z | HASH_OK |
| UAP-EV-20261207152327-4d75448d | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-07T15:23:27.409Z | HASH_OK |
| UAP-EV-20261207152327-c3c97191 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-07T15:23:27.623Z | HASH_OK |
| UAP-EV-20261207152327-52d0f756 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-07T15:23:27.698Z | HASH_OK |
| UAP-EV-20261207152327-556badfb | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-07T15:23:27.843Z | HASH_OK |
| UAP-EV-20261207152328-21dde6d0 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-07T15:23:28.966Z | HASH_OK |
| UAP-EV-20261207152329-609dcfa1 | validator_result | uap validate development.review_integrity | 0 | 2026-12-07T15:23:29.134Z | HASH_OK |
| UAP-EV-20261207152333-f84bddfb | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-07T15:23:33.923Z | HASH_OK |
| UAP-EV-20261207152334-59cf104c | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-07T15:23:34.116Z | HASH_OK |
| UAP-EV-20261207152334-0194c0c5 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-07T15:23:34.196Z | HASH_OK |
| UAP-EV-20261207152334-ec92c8c8 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-07T15:23:34.462Z | HASH_OK |
| UAP-EV-20261207152334-d7880127 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-07T15:23:34.626Z | HASH_OK |
| UAP-EV-20261207152334-7dc280cc | validator_result | uap validate security.application_integrity | 0 | 2026-12-07T15:23:34.919Z | HASH_OK |
| UAP-EV-20261207152334-b1d5501f | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-07T15:23:34.999Z | HASH_OK |
| UAP-EV-20261207152335-ca528fec | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-07T15:23:35.220Z | HASH_OK |
| UAP-EV-20261207152335-b43dcb66 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-07T15:23:35.434Z | HASH_OK |
| UAP-EV-20261207152457-5d22a241 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-07T15:24:57.140Z | HASH_OK |
| UAP-EV-20261207152457-5a77e6ba | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-07T15:24:57.277Z | HASH_OK |
| UAP-EV-20261207152457-d383faab | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-07T15:24:57.360Z | HASH_OK |
| UAP-EV-20261207152505-19c1806e | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-07T15:25:05.784Z | HASH_OK |
| UAP-EV-20261207152506-3f6773cd | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-07T15:25:06.147Z | HASH_OK |
| UAP-EV-20261207152506-fb133009 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-07T15:25:06.250Z | HASH_OK |
| UAP-EV-20261207152506-151b4d9f | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-07T15:25:06.406Z | HASH_OK |
| UAP-EV-20261207152506-6e28f64f | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-07T15:25:06.629Z | HASH_OK |
| UAP-EV-20261207152506-3b197ed7 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-07T15:25:06.709Z | HASH_OK |
| UAP-EV-20261207152506-6933401b | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-07T15:25:06.834Z | HASH_OK |
| UAP-EV-20261207152508-77faab0e | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:08.349Z | HASH_OK |
| UAP-EV-20261207152508-24908587 | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:08.721Z | HASH_OK |
| UAP-EV-20261207152509-9b9470dd | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:25:09.595Z | HASH_OK |
| UAP-EV-20261207152511-feca6ee1 | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:11.379Z | HASH_OK |
| UAP-EV-20261207152511-864905d3 | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:11.754Z | HASH_OK |
| UAP-EV-20261207152512-661c349e | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:25:12.631Z | HASH_OK |
| UAP-EV-20261207152514-87d553bb | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:14.213Z | HASH_OK |
| UAP-EV-20261207152514-2eb6b3db | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:14.590Z | HASH_OK |
| UAP-EV-20261207152515-97fd5f7f | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:25:15.484Z | HASH_OK |
| UAP-EV-20261207152517-d9c3b618 | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:17.111Z | HASH_OK |
| UAP-EV-20261207152517-69a2c3d9 | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:17.488Z | HASH_OK |
| UAP-EV-20261207152518-ecb7a07d | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:25:18.388Z | HASH_OK |
| UAP-EV-20261207152520-1d6f96ac | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:20.003Z | HASH_OK |
| UAP-EV-20261207152520-6fe9c72b | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:20.381Z | HASH_OK |
| UAP-EV-20261207152521-a02beb68 | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:25:21.280Z | HASH_OK |
| UAP-EV-20261207152522-15b70240 | task_step | step:__health_step__ | 0 | 2026-12-07T15:25:22.072Z | HASH_OK |
| UAP-EV-20261207152522-572ba1e4 | task_result | uap task run UAP-TASK-HEALTH-20261207152521-14d78524 | 0 | 2026-12-07T15:25:22.317Z | HASH_OK |
| UAP-EV-20261207152522-55393f31 | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:22.752Z | HASH_OK |
| UAP-EV-20261207152522-e851b4f0 | recovery | uap task resume UAP-TASK-INTERRUPT-20261207152522-d3304157 | 0 | 2026-12-07T15:25:22.967Z | HASH_OK |
| UAP-EV-20261207152523-75ca37e2 | task_step | step:probe.step2 | 0 | 2026-12-07T15:25:23.120Z | HASH_OK |
| UAP-EV-20261207152523-ee404666 | task_step | step:probe.step3 | 0 | 2026-12-07T15:25:23.238Z | HASH_OK |
| UAP-EV-20261207152523-6d2ed8c6 | task_result | uap task run UAP-TASK-INTERRUPT-20261207152522-d3304157 | 0 | 2026-12-07T15:25:23.521Z | HASH_OK |
| UAP-EV-20261207152523-61fc26cf | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261207152522-d3304157 | 0 | 2026-12-07T15:25:23.679Z | HASH_OK |
| UAP-EV-20261207152523-a72cc357 | health_probe | evidence-engine.health() | 0 | 2026-12-07T15:25:23.757Z | HASH_OK |
| UAP-EV-20261207152524-5793ec34 | task_step | step:probe.step1 | 0 | 2026-12-07T15:25:24.353Z | HASH_OK |
| UAP-EV-20261207152524-1b8c63a5 | recovery | uap task resume UAP-TASK-INTERRUPT-20261207152524-af41f8c4 | 0 | 2026-12-07T15:25:24.565Z | HASH_OK |
| UAP-EV-20261207152524-1c328782 | task_step | step:probe.step2 | 0 | 2026-12-07T15:25:24.718Z | HASH_OK |
| UAP-EV-20261207152524-1017d6bc | task_step | step:probe.step3 | 0 | 2026-12-07T15:25:24.832Z | HASH_OK |
| UAP-EV-20261207152525-04659ac6 | task_result | uap task run UAP-TASK-INTERRUPT-20261207152524-af41f8c4 | 0 | 2026-12-07T15:25:25.029Z | HASH_OK |
| UAP-EV-20261207152525-494c3f25 | recovery_result | uap task resume UAP-TASK-INTERRUPT-20261207152524-af41f8c4 | 0 | 2026-12-07T15:25:25.182Z | HASH_OK |
| UAP-EV-20261207152525-bb2cd73b | task_step | step:__uap_test_retry_then_ok__ | 0 | 2026-12-07T15:25:25.433Z | HASH_OK |
| UAP-EV-20261207152525-b5a1ab38 | task_result | uap task run UAP-TASK-TEST-20261207152525-a95db2f4 | 0 | 2026-12-07T15:25:25.642Z | HASH_OK |
| UAP-EV-20261207152525-07285e20 | task_step | step:__uap_test_always_fail__ | 1 | 2026-12-07T15:25:25.879Z | HASH_OK |
| UAP-EV-20261207152526-d47b4dca | task_result | uap task run UAP-TASK-TEST-20261207152525-60a6fae9 | 1 | 2026-12-07T15:25:26.076Z | HASH_OK |
| UAP-EV-TEST-20261207152526-4e334d9d | uap_tester_probe | uap test | 0 | 2026-12-07T15:25:26.211Z | HASH_OK |
| UAP-EV-20261207152526-311f8baa | workflow_step | workflow:validate_environment | 0 | 2026-12-07T15:25:26.491Z | HASH_OK |
| UAP-EV-20261207152526-70b7db83 | workflow_step | workflow:inspect_payment_state_machine | 0 | 2026-12-07T15:25:26.678Z | HASH_OK |
| UAP-EV-20261207152526-5466336d | task_step | step:inspect_payment_state_machine | 0 | 2026-12-07T15:25:26.750Z | HASH_OK |
| UAP-EV-20261207152526-ba5273a6 | workflow_step | workflow:inspect_refund_state_machine | 0 | 2026-12-07T15:25:26.866Z | HASH_OK |
| UAP-EV-20261207152526-543f8b7a | task_step | step:inspect_refund_state_machine | 0 | 2026-12-07T15:25:26.940Z | HASH_OK |
| UAP-EV-20261207152527-56b9ef66 | workflow_step | workflow:inspect_balance_ledger | 0 | 2026-12-07T15:25:27.056Z | HASH_OK |
| UAP-EV-20261207152527-7c7a69f9 | task_step | step:inspect_balance_ledger | 0 | 2026-12-07T15:25:27.129Z | HASH_OK |
| UAP-EV-20261207152527-901f19ff | workflow_step | workflow:test_idempotency | 0 | 2026-12-07T15:25:27.245Z | HASH_OK |
| UAP-EV-20261207152527-379a986e | task_step | step:test_idempotency | 0 | 2026-12-07T15:25:27.319Z | HASH_OK |
| UAP-EV-20261207152527-7052a45e | workflow_step | workflow:test_concurrency | 0 | 2026-12-07T15:25:27.434Z | HASH_OK |
| UAP-EV-20261207152527-81fede8d | task_step | step:test_concurrency | 0 | 2026-12-07T15:25:27.508Z | HASH_OK |
| UAP-EV-20261207152527-0cc711f7 | workflow_step | workflow:test_duplicate_notifications | 0 | 2026-12-07T15:25:27.624Z | HASH_OK |
| UAP-EV-20261207152527-87f78488 | task_step | step:test_duplicate_notifications | 0 | 2026-12-07T15:25:27.698Z | HASH_OK |
| UAP-EV-20261207152527-43f85364 | workflow_step | workflow:test_failure_recovery | 0 | 2026-12-07T15:25:27.814Z | HASH_OK |
| UAP-EV-20261207152527-3fa447c3 | task_step | step:test_failure_recovery | 0 | 2026-12-07T15:25:27.888Z | HASH_OK |
| UAP-EV-20261207152528-2c393bdc | workflow_step | workflow:verify_reconciliation | 0 | 2026-12-07T15:25:28.007Z | HASH_OK |
| UAP-EV-20261207152528-3ccc076e | task_step | step:verify_reconciliation | 0 | 2026-12-07T15:25:28.087Z | HASH_OK |
| UAP-EV-20261207152528-72a70f93 | task_result | uap task run UAP-TASK-20261207152526-f17b442d | 0 | 2026-12-07T15:25:28.305Z | HASH_OK |
| UAP-EV-20261207152546-e6b0919f | runtime_test_run | node --test --test-reporter=tap --test-concurrency=1 .uap/tests/architecture-adr-traceability.test.mjs .uap/tests/ci-workflow-evidence.test.mjs .uap/tests/deployment-drill-classification.test.mjs .uap/tests/execution-identity-race.test.mjs .uap/tests/execution-lifecycle.test.mjs .uap/tests/file-hygiene.test.mjs .uap/tests/final-acceptance-capabilities.test.mjs .uap/tests/final-acceptance-negative.test.mjs .uap/tests/final-remediation-regression.test.mjs .uap/tests/independent-repair-review.test.mjs .uap/tests/parallel-isolation.test.mjs .uap/tests/phase2-requirement-verification.test.mjs .uap/tests/phase2-security-negative.test.mjs .uap/tests/qe-blindspot-async-regression.test.mjs .uap/tests/real-code-repair-boundaries.test.mjs .uap/tests/real-repair-e2e.test.mjs .uap/tests/requirement-behavior-suite.test.mjs .uap/tests/requirement-honesty.test.mjs .uap/tests/requirement-matrix-stable-id.test.mjs .uap/tests/runtime.test.mjs .uap/tests/status-consistency.test.mjs .uap/tests/status-snapshot.test.mjs .uap/tests/test-collector.test.mjs .uap/tests/test-orchestrator.test.mjs .uap/tests/worktree-fingerprint-exclusions.test.mjs | 0 | 2026-12-07T15:25:46.486Z | HASH_OK |
| UAP-EV-20261207152546-c0c389d1 | cli_command | uap test --all | 0 | 2026-12-07T15:25:46.609Z | HASH_OK |
| UAP-EV-20261207152647-d97b81d2 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-07T15:26:47.906Z | HASH_OK |
| UAP-EV-20261207152648-937c868f | validator_result | uap validate core.execution_integrity | 0 | 2026-12-07T15:26:48.150Z | HASH_OK |
| UAP-EV-20261207152648-8e410f1c | validator_result | uap validate security.permission_boundary | 0 | 2026-12-07T15:26:48.279Z | HASH_OK |
| UAP-EV-20261207152742-1c8ec10c | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-07T15:27:42.019Z | HASH_OK |
| UAP-EV-20261207152742-23136a0d | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-07T15:27:42.114Z | HASH_OK |
| UAP-EV-20261207152742-560aaa9b | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-07T15:27:42.209Z | HASH_OK |
| UAP-EV-20261207152742-4326431f | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-07T15:27:42.299Z | HASH_OK |
| UAP-EV-20261207152742-8dda3208 | validator_result | uap validate architecture.consistency | 0 | 2026-12-07T15:27:42.383Z | HASH_OK |
| UAP-EV-20261207152742-657d2b36 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-07T15:27:42.465Z | HASH_OK |
| UAP-EV-20261207152742-98c25174 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-07T15:27:42.549Z | HASH_OK |
| UAP-EV-20261207152742-ce756245 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-07T15:27:42.629Z | HASH_OK |
| UAP-EV-20261207152742-9e4b54ab | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-07T15:27:42.875Z | HASH_OK |
| UAP-EV-20261207152742-d2e3dba9 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-07T15:27:42.959Z | HASH_OK |
| UAP-EV-20261207152743-945a4683 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-07T15:27:43.122Z | HASH_OK |
| UAP-EV-20261207152744-0679bf9b | validator_result | uap validate development.coding_compliance | 0 | 2026-12-07T15:27:44.240Z | HASH_OK |
| UAP-EV-20261207152744-f918497e | validator_result | uap validate development.review_integrity | 0 | 2026-12-07T15:27:44.407Z | HASH_OK |
| UAP-EV-20261207152748-db497095 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-07T15:27:48.923Z | HASH_OK |
| UAP-EV-20261207152749-5ba0bc30 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-07T15:27:49.099Z | HASH_OK |
| UAP-EV-20261207152749-ac40b726 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-07T15:27:49.180Z | HASH_OK |
| UAP-EV-20261207152749-776514ae | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-07T15:27:49.341Z | HASH_OK |
| UAP-EV-20261207152749-88ecd85e | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-07T15:27:49.506Z | HASH_OK |
| UAP-EV-20261207152749-4f9bbdfb | validator_result | uap validate security.application_integrity | 0 | 2026-12-07T15:27:49.803Z | HASH_OK |
| UAP-EV-20261207152749-940607de | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-07T15:27:49.882Z | HASH_OK |
| UAP-EV-20261207152750-d840e7b0 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-07T15:27:50.111Z | HASH_OK |
| UAP-EV-20261207152750-af976fdc | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-07T15:27:50.320Z | HASH_OK |
| UAP-EV-20261207152912-5ecb3dfc | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-07T15:29:12.565Z | HASH_OK |
| UAP-EV-20261207152912-c79cbef7 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-07T15:29:12.756Z | HASH_OK |
| UAP-EV-20261207152912-a66b2642 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-07T15:29:12.841Z | HASH_OK |
| UAP-EV-20261207152920-4b30c874 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-07T15:29:20.220Z | HASH_OK |
| UAP-EV-20261207152920-ea4fc487 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-07T15:29:20.550Z | HASH_OK |
| UAP-EV-20261207152920-2de8c82f | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-07T15:29:20.650Z | HASH_OK |
| UAP-EV-20261207152920-2367b160 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-07T15:29:20.799Z | HASH_OK |
| UAP-EV-20261207152921-9a99e2fc | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-07T15:29:21.008Z | HASH_OK |
| UAP-EV-20261207152921-5d87a375 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-07T15:29:21.092Z | HASH_OK |
| UAP-EV-20261207152921-6984be07 | validator_result | uap validate quality.qe_validation_integrity | 1 | 2026-12-07T15:29:21.210Z | HASH_OK |
| UAP-EV-20261207152922-ec93d472 | task_step | step:probe.step1 | 0 | 2026-12-07T15:29:22.733Z | HASH_OK |
| UAP-EV-20261207152923-0ed66e9e | task_step | step:probe.step1 | 0 | 2026-12-07T15:29:23.122Z | HASH_OK |
| UAP-EV-20261207152924-4113cb8a | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:29:24.003Z | HASH_OK |
| UAP-EV-20261207153008-c46bb5ee | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-07T15:30:08.168Z | HASH_OK |
| UAP-EV-20261207153008-d69db596 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-07T15:30:08.665Z | HASH_OK |
| UAP-EV-20261207153008-bc80d44d | validator_result | uap validate security.permission_boundary | 0 | 2026-12-07T15:30:08.802Z | HASH_OK |
| UAP-EV-20261207153105-ff25679a | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-07T15:31:05.147Z | HASH_OK |
| UAP-EV-20261207153105-0736137c | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-07T15:31:05.265Z | HASH_OK |
| UAP-EV-20261207153105-25234bc9 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-07T15:31:05.366Z | HASH_OK |
| UAP-EV-20261207153105-3143ab4c | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-07T15:31:05.461Z | HASH_OK |
| UAP-EV-20261207153105-ec2046e6 | validator_result | uap validate architecture.consistency | 0 | 2026-12-07T15:31:05.556Z | HASH_OK |
| UAP-EV-20261207153105-e1f708da | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-07T15:31:05.644Z | HASH_OK |
| UAP-EV-20261207153105-4f417144 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-07T15:31:05.736Z | HASH_OK |
| UAP-EV-20261207153105-0d974cd1 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-07T15:31:05.821Z | HASH_OK |
| UAP-EV-20261207153106-2737cd35 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-07T15:31:06.077Z | HASH_OK |
| UAP-EV-20261207153106-cad809d0 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-07T15:31:06.163Z | HASH_OK |
| UAP-EV-20261207153106-50da2dfc | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-07T15:31:06.335Z | HASH_OK |
| UAP-EV-20261207153107-e6de54eb | validator_result | uap validate development.coding_compliance | 0 | 2026-12-07T15:31:07.558Z | HASH_OK |
| UAP-EV-20261207153107-9e9fd7a7 | validator_result | uap validate development.review_integrity | 0 | 2026-12-07T15:31:07.741Z | HASH_OK |
| UAP-EV-20261207153113-0fedc640 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-07T15:31:13.439Z | HASH_OK |
| UAP-EV-20261207153113-7fe11437 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-07T15:31:13.644Z | HASH_OK |
| UAP-EV-20261207153113-4033c573 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-07T15:31:13.734Z | HASH_OK |
| UAP-EV-20261207153113-0a1d0bd7 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-07T15:31:13.912Z | HASH_OK |
| UAP-EV-20261207153114-ed97e8f1 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-07T15:31:14.086Z | HASH_OK |
| UAP-EV-20261207153114-55a19ff7 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-07T15:31:14.308Z | HASH_OK |
| UAP-EV-20261207153114-94050fea | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-07T15:31:14.394Z | HASH_OK |
| UAP-EV-20261207153114-e969e5e3 | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-12-07T15:31:14.523Z | HASH_OK |
| UAP-EV-20261207153114-da36c341 | validator_result | uap validate security.application_integrity | 0 | 2026-12-07T15:31:14.852Z | HASH_OK |
| UAP-EV-20261207153114-87307bb6 | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-07T15:31:14.937Z | HASH_OK |
| UAP-EV-20261207153115-15a662bf | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-07T15:31:15.186Z | HASH_OK |
| UAP-EV-20261207153115-2f240471 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-07T15:31:15.407Z | HASH_OK |
| UAP-EV-20261207153237-9feb8a39 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-07T15:32:37.135Z | HASH_OK |
| UAP-EV-20261207153237-1d1341ac | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-07T15:32:37.411Z | HASH_OK |
| UAP-EV-20261207153237-54f90afd | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-07T15:32:37.503Z | HASH_OK |
| UAP-EV-20261207153246-bee8ccd4 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-07T15:32:46.146Z | HASH_OK |
| UAP-EV-20261207153246-34a7f772 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-07T15:32:46.491Z | HASH_OK |
| UAP-EV-20261207153246-9d37f507 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-07T15:32:46.597Z | HASH_OK |
| UAP-EV-20261207153246-e71e5535 | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-07T15:32:46.760Z | HASH_OK |
| UAP-EV-20261207153247-78f71d1b | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-07T15:32:47.495Z | HASH_OK |
| UAP-EV-20261207153247-57ac73e5 | validator_result | uap validate evolution.document_lifecycle_integrity | 1 | 2026-12-07T15:32:47.586Z | HASH_OK |
| UAP-EV-20261207153247-c3214c90 | cli_command | uap validate --all | 1 | 2026-12-07T15:32:47.682Z | HASH_OK |
| UAP-EV-20261207153635-bae27bb2 | capability_card | uap verify-visual (npx playwright test --config e2e/visual/playwright.config.ts) | 1 | 2026-12-07T15:36:35.340Z | HASH_OK |
| UAP-EV-20261207153635-338c7009 | cli_command | uap verify-visual | 1 | 2026-12-07T15:36:35.495Z | HASH_OK |
| UAP-EV-20261207154018-4a9f91dd | capability_card | uap verify-e2e (playwright axe + business) | 1 | 2026-12-07T15:40:18.886Z | HASH_OK |
| UAP-EV-20261207154019-707ab0ce | cli_command | uap verify-e2e | 1 | 2026-12-07T15:40:19.165Z | HASH_OK |
| UAP-EV-20261207154038-9611086d | capability_card | uap verify-database (go test ./model/ -run TestPhase2DB\|TestIsolatedDB\|TestPhase2FK\|TestSchemaMigration\|TestEnsureSQLite\|TestPhase2EvidenceMarkers\|TestPhase2BusinessFunctions -count=1 -json) | 0 | 2026-12-07T15:40:38.902Z | HASH_OK |
| UAP-EV-20261207154039-ae7371f2 | cli_command | uap verify-database | 0 | 2026-12-07T15:40:39.027Z | HASH_OK |
| UAP-EV-20261207154046-f6df6fd6 | capability_card | uap verify-payment (go test ./service/paymentsandbox/ -run Test -count=1 -json) | 0 | 2026-12-07T15:40:46.852Z | HASH_OK |
| UAP-EV-20261207154046-47a2c13d | cli_command | uap verify-payment | 0 | 2026-12-07T15:40:46.983Z | HASH_OK |
| UAP-EV-20261207154146-a65029c1 | capability_card | uap verify-security (business negative tests + gitleaks) | 1 | 2026-12-07T15:41:46.103Z | HASH_OK |
| UAP-EV-20261207154146-6182872f | cli_command | uap verify-security | 1 | 2026-12-07T15:41:46.299Z | HASH_OK |
| UAP-EV-20261207154206-54ce3387 | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-07T15:42:06.172Z | HASH_OK |
| UAP-EV-20261207154206-54afeb5a | validator_result | uap validate core.execution_integrity | 0 | 2026-12-07T15:42:06.444Z | HASH_OK |
| UAP-EV-20261207154206-dda22a11 | validator_result | uap validate security.permission_boundary | 0 | 2026-12-07T15:42:06.605Z | HASH_OK |
| UAP-EV-20261207154305-f1579327 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-07T15:43:05.620Z | HASH_OK |
| UAP-EV-20261207154305-f37f9807 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-07T15:43:05.726Z | HASH_OK |
| UAP-EV-20261207154305-6eabc3dc | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-07T15:43:05.831Z | HASH_OK |
| UAP-EV-20261207154305-fe52150d | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-07T15:43:05.925Z | HASH_OK |
| UAP-EV-20261207154306-cd3aa846 | validator_result | uap validate architecture.consistency | 0 | 2026-12-07T15:43:06.015Z | HASH_OK |
| UAP-EV-20261207154306-e7bb2210 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-07T15:43:06.106Z | HASH_OK |
| UAP-EV-20261207154306-145fc9ea | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-07T15:43:06.199Z | HASH_OK |
| UAP-EV-20261207154306-c4d714ce | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-07T15:43:06.285Z | HASH_OK |
| UAP-EV-20261207154306-fa9b7b89 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-07T15:43:06.540Z | HASH_OK |
| UAP-EV-20261207154306-87277f38 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-07T15:43:06.627Z | HASH_OK |
| UAP-EV-20261207154306-cc5b5d6f | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-07T15:43:06.799Z | HASH_OK |
| UAP-EV-20261207154307-8010e1e8 | validator_result | uap validate development.coding_compliance | 0 | 2026-12-07T15:43:07.965Z | HASH_OK |
| UAP-EV-20261207154308-947af349 | validator_result | uap validate development.review_integrity | 0 | 2026-12-07T15:43:08.138Z | HASH_OK |
| UAP-EV-20261207154314-cb46aec4 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-07T15:43:14.005Z | HASH_OK |
| UAP-EV-20261207154314-940a732c | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-07T15:43:14.237Z | HASH_OK |
| UAP-EV-20261207154314-4ce2cfcd | validator_result | uap validate quality.test_integrity | 0 | 2026-12-07T15:43:14.326Z | HASH_OK |
| UAP-EV-20261207154314-4a111d09 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-07T15:43:14.497Z | HASH_OK |
| UAP-EV-20261207154314-b97ad66c | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-07T15:43:14.676Z | HASH_OK |
| UAP-EV-20261207154315-f3f70b0b | validator_result | uap validate security.application_integrity | 0 | 2026-12-07T15:43:15.001Z | HASH_OK |
| UAP-EV-20261207154315-9b68d88a | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-07T15:43:15.088Z | HASH_OK |
| UAP-EV-20261207154315-e845240a | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-07T15:43:15.339Z | HASH_OK |
| UAP-EV-20261207154315-8811cafe | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-07T15:43:15.563Z | HASH_OK |
| UAP-EV-20261207154438-7b2d3b2c | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-07T15:44:38.857Z | HASH_OK |
| UAP-EV-20261207154439-5182fc20 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-07T15:44:39.001Z | HASH_OK |
| UAP-EV-20261207154439-38471f74 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-07T15:44:39.089Z | HASH_OK |
| UAP-EV-20261207154447-ce9049e6 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-07T15:44:47.438Z | HASH_OK |
| UAP-EV-20261207154447-e91de013 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-07T15:44:47.771Z | HASH_OK |
| UAP-EV-20261207154447-5d27349c | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-07T15:44:47.880Z | HASH_OK |
| UAP-EV-20261207154448-72b52eaf | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-07T15:44:48.056Z | HASH_OK |
| UAP-EV-20261207154448-af50c756 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-07T15:44:48.270Z | HASH_OK |
| UAP-EV-20261207154448-44385ba6 | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-07T15:44:48.357Z | HASH_OK |
| UAP-EV-20261207154448-7f7737ad | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-12-07T15:44:48.483Z | HASH_OK |
| UAP-EV-20261207154450-9774729a | task_step | step:probe.step1 | 0 | 2026-12-07T15:44:50.074Z | HASH_OK |
| UAP-EV-20261207154450-69b1a45e | task_step | step:probe.step1 | 0 | 2026-12-07T15:44:50.470Z | HASH_OK |
| UAP-EV-20261207154451-1981cc3f | requirement_behavior_probe | behavior-suite | 0 | 2026-12-07T15:44:51.405Z | HASH_OK |
| UAP-EV-20261207154451-80595d98 | requirement_behavior_verification | go test ./service/paymentsandbox/ -count=1 -v -run TestDuplicateNotificationIsIdempotent\|TestSignatureVerificationRejectsTampered\|TestOrderQueryFourState\|TestRefundStatusIdempotent\|TestAmountSnapshotMismatchRejected | 0 | 2026-12-07T15:44:51.742Z | HASH_OK |
| UAP-EV-20261207154451-bf76be1b | requirement_behavior_verification | go test ./model/ -count=1 -v -run TestPhase2DBIntegration/db_09_foreign_key | 0 | 2026-12-07T15:44:51.905Z | HASH_OK |
| UAP-EV-20261207154452-5ec9dde0 | requirement_behavior_verification | node .uap/tools/requirement-behavior-suite.mjs | 0 | 2026-12-07T15:44:52.060Z | HASH_OK |
| UAP-EV-20261207154540-c462ad68 | cli_command | uap verify-requirements | 0 | 2026-12-07T15:45:40.401Z | HASH_OK |
| UAP-EV-20261207154542-a5d6d6c2 | uap_real_code_repair_e2e | node .uap/tools/real-repair-e2e.mjs && node .uap/tools/independent-regression-e2e.mjs /var/folders/9x/__ct7ypd0zlfyg6z46v8_7800000gn/T/uap-rrepair-HJ7NvD 60000 | 0 | 2026-12-07T15:45:42.949Z | HASH_OK |
| UAP-EV-20261204183128-586abd8e | cli_command | uap build | 1 | 2026-12-04T18:31:28.588Z | HASH_OK |
| UAP-EV-20261204190956-daf62dec | validator_result | uap validate core.architecture_integrity | 0 | 2026-12-04T19:09:56.410Z | HASH_OK |
| UAP-EV-20261204190956-97ebd647 | validator_result | uap validate core.execution_integrity | 0 | 2026-12-04T19:09:56.600Z | HASH_OK |
| UAP-EV-20261204190956-166d53dd | validator_result | uap validate security.permission_boundary | 0 | 2026-12-04T19:09:56.681Z | HASH_OK |
| UAP-EV-20261204191016-18eb75d6 | validator_result | uap validate core.evidence_integrity | 0 | 2026-12-04T19:10:16.541Z | HASH_OK |
| UAP-EV-20261204191016-10066b11 | validator_result | uap validate product.requirement_traceability | 0 | 2026-12-04T19:10:16.589Z | HASH_OK |
| UAP-EV-20261204191016-51419ef2 | validator_result | uap validate product.prototype_consistency | 0 | 2026-12-04T19:10:16.636Z | HASH_OK |
| UAP-EV-20261204191016-949fd63d | validator_result | uap validate product.business_rule_integrity | 0 | 2026-12-04T19:10:16.680Z | HASH_OK |
| UAP-EV-20261204191016-1c057b5b | validator_result | uap validate architecture.consistency | 0 | 2026-12-04T19:10:16.718Z | HASH_OK |
| UAP-EV-20261204191016-68014ad5 | validator_result | uap validate architecture.api_database_integrity | 0 | 2026-12-04T19:10:16.754Z | HASH_OK |
| UAP-EV-20261204191016-cbbec038 | validator_result | uap validate architecture.adr_integrity | 0 | 2026-12-04T19:10:16.793Z | HASH_OK |
| UAP-EV-20261204191016-26dae816 | validator_result | uap validate agents.registry_integrity | 0 | 2026-12-04T19:10:16.828Z | HASH_OK |
| UAP-EV-20261204191017-766aa0b5 | validator_result | uap validate agents.execution_integrity | 0 | 2026-12-04T19:10:17.029Z | HASH_OK |
| UAP-EV-20261204191017-6e193294 | validator_result | uap validate agents.collaboration_integrity | 0 | 2026-12-04T19:10:17.064Z | HASH_OK |
| UAP-EV-20261204191017-a5cb37c8 | validator_result | uap validate agents.recovery_integrity | 0 | 2026-12-04T19:10:17.190Z | HASH_OK |
| UAP-EV-20261204191018-35baa4ce | validator_result | uap validate development.coding_compliance | 0 | 2026-12-04T19:10:18.327Z | HASH_OK |
| UAP-EV-20261204191018-03eb0691 | validator_result | uap validate development.review_integrity | 0 | 2026-12-04T19:10:18.452Z | HASH_OK |
| UAP-EV-20261204191022-652cc8f7 | validator_result | uap validate development.dependency_integrity | 1 | 2026-12-04T19:10:22.619Z | HASH_OK |
| UAP-EV-20261204191022-d407f7e9 | validator_result | uap validate quality.engineering_integrity | 0 | 2026-12-04T19:10:22.753Z | HASH_OK |
| UAP-EV-20261204191022-0b69df99 | validator_result | uap validate quality.test_integrity | 0 | 2026-12-04T19:10:22.786Z | HASH_OK |
| UAP-EV-20261204191022-54661829 | validator_result | uap validate quality.repair_integrity | 0 | 2026-12-04T19:10:22.910Z | HASH_OK |
| UAP-EV-20261204191023-d1025193 | validator_result | uap validate quality.gate_integrity | 0 | 2026-12-04T19:10:23.033Z | HASH_OK |
| UAP-EV-20261204191023-1d603120 | validator_result | uap validate quality.qe_traceability_integrity | 0 | 2026-12-04T19:10:23.213Z | HASH_OK |
| UAP-EV-20261204191023-2c9d705b | validator_result | uap validate quality.qe_deep_test_integrity | 0 | 2026-12-04T19:10:23.251Z | HASH_OK |
| UAP-EV-20261204191023-6b6f8544 | validator_result | uap validate quality.qe_validation_integrity | 0 | 2026-12-04T19:10:23.323Z | HASH_OK |
| UAP-EV-20261204191023-4b770467 | validator_result | uap validate security.application_integrity | 0 | 2026-12-04T19:10:23.605Z | HASH_OK |
| UAP-EV-20261204191023-d6728bcd | validator_result | uap validate security.financial_integrity_validator | 0 | 2026-12-04T19:10:23.640Z | HASH_OK |
| UAP-EV-20261204191023-88a90ce4 | validator_result | uap validate security.reliability_integrity | 0 | 2026-12-04T19:10:23.869Z | HASH_OK |
| UAP-EV-20261204191024-a2f49897 | validator_result | uap validate cross_platform.web_integrity | 0 | 2026-12-04T19:10:24.050Z | HASH_OK |
| UAP-EV-20261204191147-5680f087 | validator_result | uap validate cross_platform.h5_integrity | 0 | 2026-12-04T19:11:47.060Z | HASH_OK |
| UAP-EV-20261204191147-49eb3cc6 | validator_result | uap validate cross_platform.consistency_integrity | 0 | 2026-12-04T19:11:47.170Z | HASH_OK |
| UAP-EV-20261204191147-3a0ba148 | validator_result | uap validate delivery.ci_integrity | 0 | 2026-12-04T19:11:47.213Z | HASH_OK |
| UAP-EV-20261204191156-033ff497 | validator_result | uap validate delivery.deployment_integrity | 0 | 2026-12-04T19:11:56.009Z | HASH_OK |
| UAP-EV-20261204191156-cbff46d7 | validator_result | uap validate delivery.observability_integrity | 0 | 2026-12-04T19:11:56.359Z | HASH_OK |
| UAP-EV-20261204191156-f1d72485 | validator_result | uap validate evolution.knowledge_integrity | 0 | 2026-12-04T19:11:56.417Z | HASH_OK |
| UAP-EV-20261204191156-01048caf | validator_result | uap validate evolution.evolution_integrity | 0 | 2026-12-04T19:11:56.555Z | HASH_OK |
| UAP-EV-20261204191157-d6243e7c | validator_result | uap validate security.git_submission_integrity | 0 | 2026-12-04T19:11:57.487Z | HASH_OK |
| UAP-EV-20261204191157-62d92bce | validator_result | uap validate evolution.document_lifecycle_integrity | 0 | 2026-12-04T19:11:57.528Z | HASH_OK |
| UAP-EV-20261204191157-d53e7c06 | cli_command | uap validate --all | 1 | 2026-12-04T19:11:57.553Z | HASH_OK |


## 证据契约

每条证据含 `evidence_id / kind / recorded_at / environment / command / exit_code / duration_ms / inputs(stdout,stderr 已脱敏) / findings / summary / content_hash`。
