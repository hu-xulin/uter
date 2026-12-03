# Evidence Index

> 由 `./uap report` 依据真实运行产物生成 · 2026-12-02T18:55:29.067Z · UAP 1.1.0
> 数据来源：`.uap/state/`、`.uap/reports/*.json`、`.uap/evidence/` 与实时文件系统探测。

## 汇总

证据总数 **749**；SHA-256 校验通过 **749**；失败 **0**。证据为 append-only，同 ID 覆盖写入会被拒绝。

## 逐条索引

| 证据 ID | 类型 | 命令 | 退出码 | 时间 | 完整性 |
| --- | --- | --- | --- | --- | --- |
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
| UAP-EV-TEST-20261113104417-2a899cff | uap_tester_probe | uap test | 0 | 2026-11-13T10:44:17.595Z | HASH_OK |
| UAP-EV-TEST-20261113104434-e1601c14 | uap_tester_probe | uap test | 0 | 2026-11-13T10:44:34.250Z | HASH_OK |
| UAP-EV-TEST-20261113105031-ea99f36d | uap_tester_probe | uap test | 0 | 2026-11-13T10:50:31.560Z | HASH_OK |
| UAP-EV-TEST-20261113105040-c31fb49d | uap_tester_probe | uap test | 0 | 2026-11-13T10:50:40.398Z | HASH_OK |
| UAP-EV-TEST-20261113105054-fba5164a | uap_tester_probe | uap test | 0 | 2026-11-13T10:50:54.286Z | HASH_OK |
| UAP-EV-TEST-20261113105731-07dca027 | uap_tester_probe | uap test | 0 | 2026-11-13T10:57:31.720Z | HASH_OK |
| UAP-EV-TEST-20261113105802-b1d2f014 | uap_tester_probe | uap test | 0 | 2026-11-13T10:58:02.700Z | HASH_OK |
| UAP-EV-TEST-20261113110410-2c5737c6 | uap_tester_probe | uap test | 0 | 2026-11-13T11:04:10.354Z | HASH_OK |
| UAP-EV-TEST-20261113110854-59f679b6 | uap_tester_probe | uap test | 0 | 2026-11-13T11:08:54.035Z | HASH_OK |
| UAP-EV-TEST-20261113111039-2fb393a4 | uap_tester_probe | uap test | 0 | 2026-11-13T11:10:39.622Z | HASH_OK |
| UAP-EV-TEST-20261113111455-74c703ae | uap_tester_probe | uap test | 0 | 2026-11-13T11:14:55.093Z | HASH_OK |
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
| UAP-EV-TEST-20261130083815-83388d25 | uap_tester_probe | uap test | 0 | 2026-11-30T08:38:15.213Z | HASH_OK |
| UAP-EV-TEST-20261202144618-aa2072e8 | uap_tester_probe | uap test | 0 | 2026-12-02T14:46:18.801Z | HASH_OK |
| UAP-EV-TEST-20261202182950-f18798fc | uap_tester_probe | uap test | 0 | 2026-12-02T18:29:50.411Z | HASH_OK |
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


## 证据契约

每条证据含 `evidence_id / kind / recorded_at / environment / command / exit_code / duration_ms / inputs(stdout,stderr 已脱敏) / findings / summary / content_hash`。
