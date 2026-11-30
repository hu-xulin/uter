# 百炼第二轮修复 — 修复前审计证据

生成时间: 2026-11-30 12:14:34 +0800
HEAD: 7fa93336bf7005be066fcc12d76b2ced8fd4a535
分支: main

## git status --porcelain=v1 -uall
 M VERSION
 M controller/channel_model_pricing.go
 M controller/channel_upstream_update.go
 M controller/manual_model_selection_boundary_test.go
 M docs-dev/pricing-remediation/PHASE-03-PROVIDER-SYNC.md
 M docs/design-system/audit/syntax-validation.json
 M service/channel_batch_pricing.go
 M service/channel_pricing_schedule_default_test.go
 M web/src/features/channels/api.ts
 M web/src/features/channels/components/__tests__/channel-pricing-schedule-section.test.tsx
 M web/src/features/channels/components/__tests__/channel-wizard-uterapi.test.tsx
 M web/src/features/channels/components/channel-pricing-schedule-section.tsx
 M web/src/features/channels/lib/__tests__/uterapi-group-sorting.test.ts
 M web/src/features/channels/lib/channel-utils.ts
 M web/src/i18n/locales/en.json
 M web/src/i18n/locales/fr.json
 M web/src/i18n/locales/ja.json
 M web/src/i18n/locales/ru.json
 M web/src/i18n/locales/vi.json
 M web/src/i18n/locales/zh-TW.json
 M web/src/i18n/locales/zh.json
?? docs-dev/bailian-round2-audit/00-baseline-evidence.md
?? one-api.db.pre-bailian-fix-20261127-0455
?? one-api.db.pre-bailian-fix-20261127-0455-shm
?? one-api.db.pre-bailian-fix-20261127-0455-wal
?? one-api.db.pre-bailian-official-list-fix-20261129-170450
?? one-api.db.pre-bailian-rejudge-20261128-013925
?? one-api.db.pre-bailian-rejudge-20261128-013925-shm
?? one-api.db.pre-bailian-rejudge-20261128-013925-wal
?? one-api.db.pre-batch-config-restore-20261129-161201
?? one-api.db.pre-batch-config-restore-20261129-161201-shm
?? one-api.db.pre-batch-config-restore-20261129-161201-wal
?? one-api.db.pre-channel-model-fix-20261127-234047
?? one-api.db.pre-channel-model-fix-20261127-234047-shm
?? one-api.db.pre-channel-model-fix-20261127-234047-wal
?? one-api.db.pre-happyhorse-reseed-20261128-101454
?? one-api.db.pre-happyhorse-reseed-20261128-101454-shm
?? one-api.db.pre-happyhorse-reseed-20261128-101454-wal
?? one-api.db.pre-monitor-manual-20261128-095839
?? one-api.db.pre-monitor-manual-20261128-095839-shm
?? one-api.db.pre-monitor-manual-20261128-095839-wal
?? one-api.db.pre-official-dimensions-20261129-223026
?? one-api.db.pre-official-dimensions-20261129-223026-shm
?? one-api.db.pre-official-dimensions-20261129-223026-wal
?? one-api.db.pre-schedule-1262-fix-20261129-2320
?? one-api.db.pre-schedule-fix-20261129-101935
?? one-api.db.pre-schedule-fix-20261129-101935-shm
?? one-api.db.pre-schedule-fix-20261129-101935-wal
?? one-api.db.pre-task-plugin-pricing-20261128-102825
?? one-api.db.pre-task-plugin-pricing-20261128-102825-shm
?? one-api.db.pre-task-plugin-pricing-20261128-102825-wal
?? one-api.db.pre-uterroute-review-fix-20261128-133814
?? one-api.db.pre-uterroute-review-fix-20261128-133814-shm
?? one-api.db.pre-uterroute-review-fix-20261128-133814-wal

## git diff --stat
 VERSION                                            |  2 +-
 controller/channel_model_pricing.go                | 18 +++-
 controller/channel_upstream_update.go              | 30 ++++++-
 controller/manual_model_selection_boundary_test.go | 51 ++++++++++++
 .../pricing-remediation/PHASE-03-PROVIDER-SYNC.md  | 21 ++++-
 docs/design-system/audit/syntax-validation.json    |  2 +-
 service/channel_batch_pricing.go                   | 53 +++++++++++-
 service/channel_pricing_schedule_default_test.go   | 62 ++++++++++++++
 web/src/features/channels/api.ts                   |  2 +
 .../channel-pricing-schedule-section.test.tsx      | 95 ++++++++++++++++++++++
 .../__tests__/channel-wizard-uterapi.test.tsx      | 22 ++---
 .../channel-pricing-schedule-section.tsx           | 47 +++++++++++
 .../lib/__tests__/uterapi-group-sorting.test.ts    | 22 +++++
 web/src/features/channels/lib/channel-utils.ts     | 28 +++++--
 web/src/i18n/locales/en.json                       |  6 +-
 web/src/i18n/locales/fr.json                       |  6 +-
 web/src/i18n/locales/ja.json                       |  6 +-
 web/src/i18n/locales/ru.json                       |  6 +-
 web/src/i18n/locales/vi.json                       |  6 +-
 web/src/i18n/locales/zh-TW.json                    |  6 +-
 web/src/i18n/locales/zh.json                       |  6 +-
 21 files changed, 460 insertions(+), 37 deletions(-)

## 关键百炼文件 SHA256（修复前）
451966146ebf3d4dbeba90db72cf9e3cf1f5edbe9d86654b206e4a3daef4baf8  /Users/lincolnhu/uter/controller/bailian_catalog.go
d4ca32920317c157fea412bc712479c9272f1cde5294ee0a60f538b6a54abf85  /Users/lincolnhu/uter/service/bailian_catalog.go
190b0d2d41611495713390d263db02dd27410c3bb0563e48ad5b53bc2c2aa8ad  /Users/lincolnhu/uter/service/bailian_provider.go
cd055da09daefda8f142fd2e23fcf74807a8b0f49229433c2796ef81039f4dfa  /Users/lincolnhu/uter/controller/channel.go
a350648e22a718c96dfa09f2254fc940ec0e92acde0b67abe2b1007c12d85cd1  /Users/lincolnhu/uter/web/src/features/channels/components/bailian-channel-panel.tsx
MISSING web/src/features/channels/api.go
MISSING upstream_host.go
