#!/usr/bin/env bash
# 付费测试前置门禁：官方价、渠道价、Uter 价三条链路必须先证明正确。
# 任何一项失败都必须停止付费探针，禁止用真实扣费去验证一个尚未证明的价格。
# 注意：本脚本只验证通用链路；付费前仍需按 UAP-06-002 逐渠道核对
# pricing_status / verification_status / freshness_state / price_update_runs.status。
set -euo pipefail

cd "$(dirname "$0")/.."

echo '== 1/3 service: UterRoute 真实快照价格链 + 付费前维度门禁 =='
GOWORK=off go test ./service -count=1 -run 'TestUterRouteLiveCatalogCompleteness|TestUterRouteLiveOfficialPricesAreComplete|TestUterRouteLiveChannelPricesResolveChain|TestUterRouteLiveChannel1249RecordsComplete|TestAuditP0MissingOutputDimensionIsNotFabricated|TestAuditP0IncompleteOfficialPriceBlocksPaidProbe|TestUterRouteChannelPricingRecordsDeriveChannelPriceFromDiscount|TestDiscountedPriceIsProportionalToOfficialPrice|TestSingleSourceRuleAcrossFullOfficialPriceChain'

echo '== 2/3 model: 官方价状态/换算与渠道价显示契约 =='
GOWORK=off go test ./model -count=1 -run 'TestOfficialPriceCurrentVerified|TestPriceConsistencyGuardMatrix|TestOfficialPriceConverterMatrix|TestChannelPricesStayIsolatedPerChannel|TestPricingTopLevelUsesDeterministicChannelPriceView|TestChannelPriceDisplayViewUsesStoredPerUnitFallback|TestApplyChannelPriceDisplayCarriesOfficialTiers|TestChannelPricePreferredCheapestExpressionRow|TestChannelPricePreferredRejectsIncomparableAmounts'

echo '== 3/3 controller: 官方价来源优先级与渠道价隔离 =='
GOWORK=off go test ./controller -count=1 -run 'TestResolveOfficialPricesPrefersVendorPagesOverAggregatesAndPresets|TestResolveOfficialPricesIsRepeatable|TestResolveOfficialPricesChannelFallsBackToCatalogue|TestMergeOfficialPriceSourcesCatalogueWins|TestOverlayChannelOfficialPricesKeepsOfficialPriority|TestOverlayChannelOfficialPricesNeverBuildsOfficialPrice|TestOverlayChannelOfficialPricesRejectsCacheFromDifferentBasis|TestChannelUpstreamQuoteUsesTrueChannelPriceForUterAPI|TestChannelUpstreamQuoteNeverFallsBackToOfficialPrice'

echo 'PASS: 通用官方价 / 渠道价 / Uter 价门禁通过；仍需逐渠道核对价格状态后才允许付费。'
