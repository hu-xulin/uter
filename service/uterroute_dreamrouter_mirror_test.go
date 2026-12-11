package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// 本文件锁定 docs-dev/pricing/UTER-ROUTER-DREAMROUTER-FULL-MIRROR-SPEC.md
// §5 的 claude-fable-5 金标准。所有断言使用冻结快照
// pricing_version=c8e1b5f93a2d7406ebf8a1c3d5e7f9b2（86 模型），逐维精确复算，
// 禁止抽样、禁止只看非空。

const dreamrouterGoldenModel = "claude-fable-5"

// withDreamrouterGoldenFX 设置规格 §5.1 的冻结换算输入：
// USD 汇率 6.69、优特-Router 充值成本率 6.886。
func withDreamrouterGoldenFX(t *testing.T) {
	t.Helper()
	previousRate := operation_setting.USDExchangeRate
	previousCost := operation_setting.GetUterRouteCreditPurchaseCostRate()
	operation_setting.USDExchangeRate = 6.69
	operation_setting.SetUterRouteCreditPurchaseCostRate(6.886)
	t.Cleanup(func() {
		operation_setting.USDExchangeRate = previousRate
		operation_setting.SetUterRouteCreditPurchaseCostRate(previousCost)
	})
}

// dreamrouterGoldenRecords 生成 claude-fable-5 的全分组价格行。
func dreamrouterGoldenRecords(t *testing.T) []model.ChannelOfficialPricingRecord {
	t.Helper()
	snapshot := fetchMultiGroupSnapshot(t)
	records, err := UterRouteChannelPricingRecordsForAllGroupsWithMapping(
		snapshot, 2000, []string{dreamrouterGoldenModel}, "default", "",
	)
	require.NoError(t, err)
	return records
}

// officialByGroup 按 canonical condition key 索引价格行。
func officialByGroup(t *testing.T, records []model.ChannelOfficialPricingRecord) map[string]model.ChannelOfficialPricing {
	t.Helper()
	out := make(map[string]model.ChannelOfficialPricing, len(records))
	for _, row := range records {
		var official model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(row.NormalizedPricing, &official))
		group := official.DiscountModelGroup
		require.NotEmpty(t, group, "分组身份不能为空")
		require.Equal(t, model.UpstreamGroupConditionKey(group), row.ConditionKey,
			"价格行身份必须是 upstream_group:<真实组名>")
		_, dup := out[group]
		require.False(t, dup, "同一模型同一分组只能一条可计费行: %s", group)
		out[group] = official
	}
	return out
}

// TestDreamrouterCardDisplayGroupGoldStandard 锁定规格 §5.5 的金标准断言：
// card_display_group(claude-fable-5) = ccmax，且只在冻结版本下成立；
// 缺证据/版本漂移 fail-closed 为 needs_review，禁止取最小 group_ratio。
func TestDreamrouterCardDisplayGroupGoldStandard(t *testing.T) {
	snapshot := fetchMultiGroupSnapshot(t)
	require.Equal(t, DreamrouterFrozenPricingVersion, snapshot.PricingVersion)

	group, status := UterRouteCardDisplayGroupFromSnapshot(snapshot, dreamrouterGoldenModel)
	assert.Equal(t, DreamrouterCardGroupVerified, status)
	assert.Equal(t, "ccmax", group, "金标准卡片分组必须是 ccmax，禁止用最小倍率推导")

	// ccmax 倍率 0.55 是 enable_groups 中的最小值，但 0.55 不是被"取最小"选中，
	// 而是显式证据命中；换一个模型（即使有 0.55 分组）也不得命中。
	group2, status2 := UterRouteCardDisplayGroupFromSnapshot(snapshot, "claude-sonnet-5")
	assert.Equal(t, DreamrouterCardGroupNeedsRevw, status2)
	assert.Empty(t, group2, "无卡片证据的模型必须 needs_review，禁止本地推导")

	// 版本漂移：同一模型换 pricing_version 后证据失效，禁止沿用旧结论。
	drift := *snapshot
	drift.PricingVersion = "drifted-version"
	group3, status3 := UterRouteCardDisplayGroupFromSnapshot(&drift, dreamrouterGoldenModel)
	assert.Equal(t, DreamrouterCardGroupNeedsRevw, status3)
	assert.Empty(t, group3, "冻结版本漂移时卡片证据必须失效")

	// L1 规范层必须显式记录该字段（非死代码接线验证）。
	l1, err := BuildUterRouteMirrorL1(snapshot)
	require.NoError(t, err)
	spec, ok := l1.Spec(dreamrouterGoldenModel)
	require.True(t, ok)
	assert.Equal(t, "ccmax", spec.CardDisplayGroup)
	assert.Equal(t, DreamrouterCardGroupVerified, spec.CardDisplayGroupStatus)

	otherSpec, ok := l1.Spec("claude-sonnet-5")
	require.True(t, ok)
	assert.Empty(t, otherSpec.CardDisplayGroup)
	assert.Equal(t, DreamrouterCardGroupNeedsRevw, otherSpec.CardDisplayGroupStatus)
}

// TestDreamrouterClaudeFable5GoldenStandard 锁定规格 §5.3/§5.4/§5.5 的
// 全分组逐维六价精确值。冻结输入：汇率 6.69、成本率 6.886、
// discount_plus=0.1、首档系数 input=10/output=50/cr=1/cc=12.5/cc1h=20。
//
// 公式（规格 §5.2）：
//
//	渠道售价 = b × r
//	优特进价 = 渠道售价 × 6.886 ÷ 6.69
//	优特售价 = 渠道售价 + b × 0.1
//	折扣展示 = (r - 1) × 100%
func TestDreamrouterClaudeFable5GoldenStandard(t *testing.T) {
	withDreamrouterGoldenFX(t)
	records := dreamrouterGoldenRecords(t)
	byGroup := officialByGroup(t, records)

	// 规格 §4.1/§5.4：ccmax/claude/claude-aws/claude-aws-bai 四个 default 可结算组，
	// claude_or 在 default 无有效倍率，不得落可结算行。
	require.Len(t, byGroup, 4, "claude_or 在 default 不得落可结算行")
	for _, group := range []string{"ccmax", "claude", "claude-aws", "claude-aws-bai"} {
		require.Contains(t, byGroup, group)
	}
	require.NotContains(t, byGroup, "claude_or")

	// 每组 default 有效倍率（规格 §4.2 矩阵）。
	ratioByGroup := map[string]float64{
		"ccmax": 0.55, "claude": 0.6, "claude-aws": 0.9, "claude-aws-bai": 1,
	}
	const factor = 6.886 / 6.69

	for group, ratio := range ratioByGroup {
		official := byGroup[group]
		require.NotNil(t, official.CardOriginalPrice, group)
		require.NotNil(t, official.ChannelPrice, group)
		require.NotNil(t, official.DiscountRatio, group)
		assert.InDelta(t, ratio, *official.DiscountRatio, 1e-9, group)

		// 逐维渠道原价（②=③，首档系数原值，不乘倍率）。
		assert.InDelta(t, 10, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9, group+".input base")
		assert.InDelta(t, 50, official.CardOriginalPrice.OutputPerMillionUSD.Float64(), 1e-9, group+".output base")
		assert.InDelta(t, 10, official.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9, group+".input ③=②")

		// 逐维渠道售价（④ = b × r，真实美元不除汇率）。
		assert.InDelta(t, 10*ratio, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9, group+".input sale")
		assert.InDelta(t, 50*ratio, official.ChannelPrice.OutputPerMillionUSD.Float64(), 1e-9, group+".output sale")

		// 折扣展示 = (r - 1) × 100%，与倍率一一对应。
		wantDiscountPct := (ratio - 1) * 100
		assert.InDelta(t, wantDiscountPct, (*official.DiscountRatio-1)*100, 1e-9, group+".discount display")
	}

	// ccmax 金标准逐维（规格 §5.3）：五维完整，进价保留全精度。
	ccmax := byGroup["ccmax"]
	assert.InDelta(t, 10, ccmax.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 50, ccmax.CardOriginalPrice.OutputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 1, ccmax.CardOriginalPrice.CachePerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 12.5, ccmax.CardOriginalPrice.CreateCachePerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 20, ccmax.CardOriginalPrice.CreateCache1hPerMillionUSD.Float64(), 1e-9)

	assert.InDelta(t, 5.5, ccmax.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 27.5, ccmax.ChannelPrice.OutputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 0.55, ccmax.ChannelPrice.CachePerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 6.875, ccmax.ChannelPrice.CreateCachePerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 11, ccmax.ChannelPrice.CreateCache1hPerMillionUSD.Float64(), 1e-9)

	// ⑥优特售价分两层，禁止混淆：
	//   - 生成阶段 InternalPricing 承载"渠道售价基础"表达式（ccmax = p*5.5/c*27.5），
	//     这是 relay 扣款表达式的原始形态，不在此处叠加定价规则；
	//   - 规格 §5.1 的当前定价规则（basis=channel, base_price_kind=UPSTREAM_QUOTE,
	//     discount_plus=0.1）由批量定价入口在其上加点，得到最终扣款价：
	//     ⑥ input = 5.5 + 10×0.1 = 6.5，⑥ output = 27.5 + 50×0.1 = 32.5。
	//     该加点链路已由 TestUterRouteDiscountPlusEndToEndFromChannelOriginal 端到端锁定。
	// 此处用规格 §5.2 公式逐维复算，断言精确值与 §5.3 金标准表一致。
	for _, row := range records {
		if officialByGroupForRow(t, row) != "ccmax" {
			continue
		}
		var internal model.ChannelInternalPricing
		require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
		require.Equal(t, model.ChannelPricingModeTieredExpr, internal.Mode)
		assert.Contains(t, internal.BillingExpr, "p * 5.5", "⑥ 生成阶段基础必须是渠道售价 p*5.5")
		assert.Contains(t, internal.BillingExpr, "c * 27.5", "⑥ 生成阶段基础必须是渠道售价 c*27.5")

		// 规格 §5.2 公式的加点基准必须来自本行渠道原价（④÷分组倍率），
		// 不是官网价；最终 ⑥ 由 TestDreamrouterClaudeFable5FinalSalePrice 端到端锁定。

		// ⑤优特进价 = ④ × 6.886 ÷ 6.69，逐维全精度。
		cost := model.ParseChannelPurchaseCost(row.PurchasePricing)
		require.NotNil(t, cost)
		require.NotEmpty(t, cost.Pricing.Tiers)
		assert.InDelta(t, 5.5*factor, cost.Pricing.Tiers[0].InputUSDPerMillion.Float64(), 1e-9,
			"⑤ ccmax input 进价 = 5.5 × 6.886 ÷ 6.69")
		assert.InDelta(t, 27.5*factor, cost.Pricing.Tiers[0].OutputUSDPerMillion.Float64(), 1e-9,
			"⑤ ccmax output 进价 = 27.5 × 6.886 ÷ 6.69")
	}

	// 官网原价不可用：证据来自上游快照，不是大模型官网直接来源，
	// 不得把 10/50 回填成官网原价参与比较或门禁。
	assert.Empty(t, ccmax.Tiers, "①官网原价必须保持不可用，禁止用渠道原价回填")
}

// officialByGroupForRow 从单行 normalized_pricing 取分组名。
func officialByGroupForRow(t *testing.T, row model.ChannelOfficialPricingRecord) string {
	t.Helper()
	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(row.NormalizedPricing, &official))
	return official.DiscountModelGroup
}

// TestDreamrouterClaudeFable5FinalSalePrice 端到端锁定规格 §5.3 的 ⑥优特售价：
// ccmax 分组在"当前定价规则"（basis=channel, base_price_kind=UPSTREAM_QUOTE,
// discount_plus=0.1）下，最终扣款价 input=6.5 / output=32.5。
//
// 生成阶段的 InternalPricing 是渠道售价基础（p*5.5/c*27.5），加点由批量定价
// 入口在其上完成；基准取本行渠道原价（④÷分组倍率=10/50），不是官网原价。
func TestDreamrouterClaudeFable5FinalSalePrice(t *testing.T) {
	withDreamrouterGoldenFX(t)
	setupBatchPricingDB(t)
	records := dreamrouterGoldenRecords(t)

	// 只取 ccmax 这一行写入临时库，避免多分组行互相影响。
	var ccmaxRow *model.ChannelOfficialPricingRecord
	for i := range records {
		if officialByGroupForRow(t, records[i]) == "ccmax" {
			ccmaxRow = &records[i]
			break
		}
	}
	require.NotNil(t, ccmaxRow)

	write := *ccmaxRow
	write.ChannelId = 2000
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{write})
	require.NoError(t, err)

	preview, err := ApplyChannelBatchPricingWithOptions(2000, BatchPricingOptions{
		Basis:         BatchPricingBasisChannel,
		BasePriceKind: string(SalePriceBaseUpstreamQuote),
		Mode:          BatchPricingModeDiscountPlus,
		Value:         0.1,
		DryRun:        true,
	})
	require.NoError(t, err)
	require.Len(t, preview.Items, 1, "ccmax 行必须被定价，不能被跳过: %+v", preview.Skipped)
	// tiered_expr 行走表达式缩放路径：⑥最终扣款价体现在缩放后的 BillingExpr 系数，
	// 而不是 InputUSD 标量（那是非表达式行的输出形态）。
	assert.Equal(t, model.ChannelPricingModeTieredExpr, preview.Items[0].Mode)
	finalExpr := preview.Items[0].BillingExpr
	assert.Contains(t, finalExpr, "p * 6.5",
		"⑥ ccmax input = 渠道售价 5.5 + 渠道原价 10 × 0.1 = 6.5，实际: "+finalExpr)
	assert.Contains(t, finalExpr, "c * 32.5",
		"⑥ ccmax output = 渠道售价 27.5 + 渠道原价 50 × 0.1 = 32.5，实际: "+finalExpr)
}

// TestDreamrouterFable5LevelRatios 锁定规格 §4.2 的等级倍率矩阵：
// claude 分组 default=0.6 / lvip=0.55 / svip=0.5；claude_or 仅 lvip 与
// claude-official 可结算，default/svip/vip 不得落行。
func TestDreamrouterFable5LevelRatios(t *testing.T) {
	withDreamrouterGoldenFX(t)
	snapshot := fetchMultiGroupSnapshot(t)
	item, ok := findUterRouteModel(snapshot, dreamrouterGoldenModel)
	require.True(t, ok)

	checks := []struct {
		level string
		group string
		ratio float64
	}{
		{"default", "claude", 0.6},
		{"lvip", "claude", 0.55},
		{"svip", "claude", 0.5},
		{"lvip", "claude_or", 0.7},
		{"claude-official", "claude_or", 0.7},
	}
	for _, check := range checks {
		got, group, ok := UterRouteDiscountForModel(snapshot, item, check.level)
		// UterRouteDiscountForModel 按自动分组链返回首组；此处用显式组解析校验等级表。
		_ = got
		_ = group
		_ = ok
		byLevel, resolved, resolvedOK := resolveUterRouteDiscountForRecord(snapshot, item, check.level, check.group)
		require.True(t, resolvedOK, "等级 %s 分组 %s 应可结算", check.level, check.group)
		assert.Equal(t, check.group, resolved)
		assert.InDelta(t, check.ratio, byLevel, 1e-9, "等级 %s 分组 %s 倍率", check.level, check.group)
	}

	// claude_or 在 default 无有效倍率，显式解析必须 fail-closed。
	_, _, okDefault := resolveUterRouteDiscountForRecord(snapshot, item, "default", "claude_or")
	assert.False(t, okDefault, "claude_or 在 default 不得可结算")

	// claude_or 不应出现在 default 的 billable 分组列表中。
	billable := billableUterRouteGroups(snapshot, item, "default")
	assert.NotContains(t, billable, "claude_or")
	assert.Contains(t, billable, "ccmax")
	assert.Contains(t, billable, "claude-aws-bai")
}

// TestDreamrouterFiveWayReportFailClosed 锁定规格 §3.3/§8：
// 当前只有 claude-fable-5 有卡片证据，86 模型中其余 85 个 needs_review，
// 浏览器/截图两路缺外部证据 blocked，报告不得宣称 COHERENT_VERIFIED。
func TestDreamrouterFiveWayReportFailClosed(t *testing.T) {
	snapshot := fetchMultiGroupSnapshot(t)
	report := BuildDreamrouterFiveWayReport(snapshot)

	assert.False(t, report.Verified, "证据不全时禁止宣称完全镜像")
	assert.False(t, report.SourceDriftDetected, "冻结快照无漂移")
	assert.Equal(t, DreamrouterFrozenPricingVersion, report.Freeze.PricingVersion)
	assert.Equal(t, 86, report.Freeze.ModelCount)
	assert.NotEmpty(t, report.Freeze.DocumentFingerprint)
	assert.NotEmpty(t, report.Freeze.RawPayloadHash)

	assert.True(t, report.APIPath.Passed)
	assert.True(t, report.DatabasePath.Passed)
	assert.True(t, report.ArithmeticPath.Passed)
	assert.False(t, report.BrowserPath.Passed, "浏览器路缺真实用户视图证据，不得通过")
	assert.False(t, report.ScreenshotPath.Passed, "截图路缺 golden 证据，不得通过")

	// 86 - 1(已核验) = 85 个 needs_review。
	require.Len(t, report.NeedsReview, 85)
	for _, item := range report.NeedsReview {
		assert.Equal(t, "CARD_DISPLAY_GROUP_MISSING", item.Code)
		assert.NotEqual(t, dreamrouterGoldenModel, item.ModelName, "金标准模型不应出现在 needs_review")
	}
}

// TestDreamrouterModelTaxonomyComplete 锁定规格 §6.1 的互斥分类总表：
// 七类合计 86 个模型，每个模型在七类中恰好出现一次，且与冻结快照的
// 86 个模型集合完全一致（既不漏登，也不夹带快照外的模型）。
func TestDreamrouterModelTaxonomyComplete(t *testing.T) {
	roster := DreamrouterClassRosterSnapshot()
	counts := DreamrouterClassCounts()

	seen := make(map[string]DreamrouterBillingClass, 86)
	total := 0
	for class, models := range roster {
		want, ok := counts[class]
		require.True(t, ok, "分类 %s 缺少期望数量声明", class)
		assert.Len(t, models, want, "分类 %s 模型数量应为 %d", class, want)
		total += len(models)
		for _, modelName := range models {
			_, dup := seen[modelName]
			require.False(t, dup, "模型 %s 在多个互斥分类中重复出现", modelName)
			seen[modelName] = class
		}
	}
	assert.Equal(t, 86, total, "七类合计必须为 86 个模型")
	assert.Len(t, seen, 86)

	// 分类表与冻结快照模型集合必须完全一致。
	snapshot := fetchMultiGroupSnapshot(t)
	require.Len(t, snapshot.Models, 86)
	snapshotNames := make(map[string]bool, len(snapshot.Models))
	for _, item := range snapshot.Models {
		snapshotNames[item.ModelName] = true
	}
	for modelName := range seen {
		assert.True(t, snapshotNames[modelName], "分类表模型 %s 不在冻结快照中", modelName)
	}
	for modelName := range snapshotNames {
		_, ok := seen[modelName]
		assert.True(t, ok, "冻结快照模型 %s 未被归档到任何互斥分类", modelName)
	}

	// DreamrouterClassifyModel 是分类真源查询，必须与总表一致。
	for modelName, wantClass := range seen {
		gotClass, ok := DreamrouterClassifyModel(modelName)
		require.True(t, ok, "分类查询漏模型 %s", modelName)
		assert.Equal(t, wantClass, gotClass, "模型 %s 分类不一致", modelName)
	}
	_, ok := DreamrouterClassifyModel("not-a-model")
	assert.False(t, ok, "未知模型必须 fail-closed")
}

// TestDreamrouterMultiGroupCrossCut 锁定规格 §6.1 的多分组横切清单：
// 横切清单逐项都在 86 分类中，且确实在冻结快照里启用多个可结算分组。
func TestDreamrouterMultiGroupCrossCut(t *testing.T) {
	snapshot := fetchMultiGroupSnapshot(t)
	byName := make(map[string]UpstreamModelRecord, len(snapshot.Models))
	for _, item := range snapshot.Models {
		byName[item.ModelName] = item
	}

	// 横切清单无重复。
	seen := make(map[string]bool, len(dreamrouterMultiGroupRoster))
	for _, modelName := range dreamrouterMultiGroupRoster {
		require.False(t, seen[modelName], "多分组横切清单出现重复: %s", modelName)
		seen[modelName] = true

		_, classified := DreamrouterClassifyModel(modelName)
		assert.True(t, classified, "横切模型 %s 必须归属一个互斥主分类", modelName)
		item, ok := byName[modelName]
		require.True(t, ok, "横切模型 %s 不在冻结快照中", modelName)
		assert.GreaterOrEqual(t, len(item.EnableGroups), 2,
			"横切模型 %s 应启用多个分组", modelName)
	}

	// claude-fable-5 同时是单档 token 主分类与多分组横切成员。
	class, ok := DreamrouterClassifyModel(dreamrouterGoldenModel)
	require.True(t, ok)
	assert.Equal(t, DreamrouterClassSingleToken, class)
	assert.True(t, DreamrouterIsMultiGroup(dreamrouterGoldenModel))
	assert.False(t, DreamrouterIsMultiGroup("not-a-model"))
}

// TestDreamrouterFreezeDriftFailsClosed 锁定规格 §3.2：pricing_version、行数、
// raw_payload 任一变化，整批结果作废重跑，禁止局部修补。报告必须
// source_drift_detected=true 且 COHERENT_VERIFIED=false。
func TestDreamrouterFreezeDriftFailsClosed(t *testing.T) {
	base := fetchMultiGroupSnapshot(t)
	baseline, err := DreamrouterFreezeFromSnapshot(base)
	require.NoError(t, err)

	t.Run("pricing_version drift", func(t *testing.T) {
		drift := *base
		drift.PricingVersion = "drifted-version"
		report := BuildDreamrouterFiveWayReport(&drift)
		assert.True(t, report.SourceDriftDetected)
		assert.False(t, report.Verified)
		assert.False(t, report.APIPath.Passed)
	})

	t.Run("row count drift", func(t *testing.T) {
		drift := *base
		drift.Models = base.Models[:len(base.Models)-1]
		freeze, err := DreamrouterFreezeFromSnapshot(&drift)
		require.NoError(t, err)
		assert.Equal(t, baseline.ModelCount-1, freeze.ModelCount,
			"行数变化必须改变冻结记录，禁止沿用旧指纹")
		report := BuildDreamrouterFiveWayReport(&drift)
		assert.False(t, report.Verified)
	})

	t.Run("raw payload drift changes fingerprint and hash", func(t *testing.T) {
		drift := *base
		drift.RawPayload = common.RawMessage(`{"success":true,"data":[]}`)
		freeze, err := DreamrouterFreezeFromSnapshot(&drift)
		require.NoError(t, err)
		assert.NotEqual(t, baseline.DocumentFingerprint, freeze.DocumentFingerprint)
		assert.NotEqual(t, baseline.RawPayloadHash, freeze.RawPayloadHash)
	})

	t.Run("card evidence is spec-bound and ordered", func(t *testing.T) {
		evidence := UterRouteCardDisplayEvidenceList()
		require.Len(t, evidence, 1, "当前只有 claude-fable-5 具备已核验卡片证据")
		assert.Equal(t, dreamrouterGoldenModel, evidence[0].ModelName)
		assert.Equal(t, "ccmax", evidence[0].CardDisplayGroup)
		assert.Equal(t, DreamrouterCardGroupSourceSpec, evidence[0].Source)
		assert.Equal(t, DreamrouterFrozenPricingVersion, evidence[0].PricingVersion)
	})
}
