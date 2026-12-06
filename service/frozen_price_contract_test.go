package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"gorm.io/gorm"
)

func setupFrozenPriceDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.BillingPriceSnapshot{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
}

func frozenTaskInfo(taskID, requestID string, channelID int, modelName string) *relaycommon.RelayInfo {
	return &relaycommon.RelayInfo{
		RequestId:       requestID,
		OriginModelName: modelName,
		ChannelMeta:     &relaycommon.ChannelMeta{ChannelId: channelID},
		TaskRelayInfo:   &relaycommon.TaskRelayInfo{PublicTaskID: taskID},
	}
}

func seedFrozenSnapshot(t *testing.T, row model.BillingPriceSnapshot) {
	t.Helper()
	require.NoError(t, model.DB.Create(&row).Error)
}

func TestLoadFrozenTaskPriceContractMatrix(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*model.BillingPriceSnapshot)
		info    func() *relaycommon.RelayInfo
		wantOK  bool
		wantWhy string
	}{
		{
			name:   "同渠道同模型合法复用",
			mutate: func(*model.BillingPriceSnapshot) {},
			info:   func() *relaycommon.RelayInfo { return frozenTaskInfo("task_a", "req_a", 7, "gpt-a") },
			wantOK: true,
		},
		{
			name: "换渠道不得复用",
			mutate: func(row *model.BillingPriceSnapshot) {
				row.ChannelId = 8
			},
			info:    func() *relaycommon.RelayInfo { return frozenTaskInfo("task_a", "req_a", 7, "gpt-a") },
			wantOK:  false,
			wantWhy: "渠道变化必须重新定价",
		},
		{
			name: "换模型不得复用",
			mutate: func(row *model.BillingPriceSnapshot) {
				row.ModelName = "gpt-b"
			},
			info:    func() *relaycommon.RelayInfo { return frozenTaskInfo("task_a", "req_a", 7, "gpt-a") },
			wantOK:  false,
			wantWhy: "计费模型变化必须重新定价",
		},
		{
			name: "已结算凭证不得再参与定价",
			mutate: func(row *model.BillingPriceSnapshot) {
				row.SettleStatus = model.BillingSnapshotStatusSettled
			},
			info:    func() *relaycommon.RelayInfo { return frozenTaskInfo("task_a", "req_a", 7, "gpt-a") },
			wantOK:  false,
			wantWhy: "已收口的财务凭证不得复用",
		},
		{
			name: "结算失败重试必须复用冻结契约",
			mutate: func(row *model.BillingPriceSnapshot) {
				row.SettleStatus = model.BillingSnapshotStatusSettleFailed
			},
			info:    func() *relaycommon.RelayInfo { return frozenTaskInfo("task_a", "req_b", 7, "gpt-a") },
			wantOK:  true,
			wantWhy: "settle_failed 是失败重试的正常起点，不得重新定价",
		},
		{
			name: "契约与表达式都缺失",
			mutate: func(row *model.BillingPriceSnapshot) {
				row.PriceContract = ""
				row.BillingExpression = ""
			},
			info:    func() *relaycommon.RelayInfo { return frozenTaskInfo("task_a", "req_a", 7, "gpt-a") },
			wantOK:  false,
			wantWhy: "没有可执行契约不能冒充零价",
		},
		{
			name: "预扣额度为零",
			mutate: func(row *model.BillingPriceSnapshot) {
				row.PreConsumedQuota = 0
			},
			info:    func() *relaycommon.RelayInfo { return frozenTaskInfo("task_a", "req_a", 7, "gpt-a") },
			wantOK:  false,
			wantWhy: "零预扣说明没有冻结价格",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupFrozenPriceDB(t)
			row := model.BillingPriceSnapshot{
				RequestId:             "req_a",
				TaskId:                "task_a",
				ModelName:             "gpt-a",
				ChannelId:             7,
				BillingMode:           "tiered_expr",
				BillingExpression:     `tier("base", duration * 0.5)`,
				BillingExpressionHash: "hash",
				PriceContract:         `{"mode":"per_second"}`,
				PricingDimensions:     `{"unit":"per_second","price_dimension":"duration"}`,
				UsageSemantic:         model.UsageSemanticAnthropic,
				GroupRatio:            1.2,
				PreConsumedQuota:      100,
				SettleStatus:          model.BillingSnapshotStatusPending,
				PurchaseUSD:           model.MoneyFromFloatPtr(snapshotFloatPtr(0.42)),
				PurchaseVerified:      true,
				PurchaseSource:        "contract-2026",
				PurchaseVersion:       "cost-v3",
				UserPricingRatio:      0.9,
			}
			tc.mutate(&row)
			seedFrozenSnapshot(t, row)

			frozen, ok := LoadFrozenTaskPriceContract(tc.info())
			if !tc.wantOK {
				assert.False(t, ok, tc.wantWhy)
				return
			}
			require.True(t, ok)
			assert.Equal(t, 100, frozen.Quota)
			assert.Equal(t, 7, frozen.ChannelID)
			assert.Equal(t, `tier("base", duration * 0.5)`, frozen.BillingExpression)
			assert.Equal(t, `{"unit":"per_second","price_dimension":"duration"}`, frozen.PricingDimensionsJSON)
			assert.InDelta(t, 1.2, frozen.GroupRatio, 1e-9)
			assert.Equal(t, model.UsageSemanticAnthropic, frozen.UsageSemantic)
			require.NotNil(t, frozen.PurchaseUSD)
			assert.InDelta(t, 0.42, frozen.PurchaseUSD.Float64(), 1e-9)
			assert.True(t, frozen.PurchaseVerified)
			assert.Equal(t, "contract-2026", frozen.PurchaseSource)
			assert.Equal(t, "cost-v3", frozen.PurchaseVersion)
			assert.InDelta(t, 0.9, frozen.UserPricingRatio, 1e-9)
		})
	}
}

func TestRestoreFrozenTaskPriceRebuildsSettlementSnapshot(t *testing.T) {
	info := &relaycommon.RelayInfo{RequestId: "req_a", OriginModelName: "gpt-a"}
	frozen := FrozenTaskPriceContract{
		Quota:                 120,
		PreConsumedQuota:      120,
		ChannelID:             7,
		ModelName:             "gpt-a",
		BillingMode:           "tiered_expr",
		BillingExpression:     `tier("base", duration * 0.5)`,
		ExpressionHash:        "hash",
		PriceContract:         `{"mode":"per_second"}`,
		PricingDimensionsJSON: `{"unit":"per_second","price_dimension":"duration"}`,
		UsageSemantic:         model.UsageSemanticAnthropic,
		GroupRatio:            1.2,
		Currency:              "USD",
		FXRate:                7,
		PricingVersion:        "v-1",
		PurchaseUSD:           model.MoneyFromFloatPtr(snapshotFloatPtr(0.42)),
		PurchaseVerified:      true,
		PurchaseSource:        "contract-2026",
		PurchaseVersion:       "cost-v3",
		UserPricingRatio:      0.9,
	}
	priceData := RestoreFrozenTaskPrice(info, frozen)

	assert.Equal(t, 120, priceData.Quota)
	assert.Equal(t, 120, priceData.QuotaToPreConsume)
	assert.True(t, info.ChannelPricingApplied)
	assert.Equal(t, `{"mode":"per_second"}`, info.ChannelPricingContractJSON)
	assert.Equal(t, `{"unit":"per_second","price_dimension":"duration"}`, info.ChannelPricingDimensionsJSON,
		"任务重试必须复用首次冻结的价格条件")
	assert.Equal(t, "v-1", info.ChannelPricingVersion)
	assert.Equal(t, "USD", info.ChannelPricingCurrency)
	assert.Equal(t, model.UsageSemanticAnthropic, info.BillingUsageSemantic)
	require.NotNil(t, info.ChannelPricingPurchaseUSD)
	assert.InDelta(t, 0.42, *info.ChannelPricingPurchaseUSD, 1e-9)
	assert.True(t, info.ChannelPricingPurchaseVerified)
	assert.Equal(t, "contract-2026", info.ChannelPricingPurchaseSource)
	assert.Equal(t, "cost-v3", info.ChannelPricingPurchaseVersion)
	assert.InDelta(t, 0.9, info.UserPricingRatio, 1e-9)
	require.NotNil(t, info.TieredBillingSnapshot)
	assert.Equal(t, `tier("base", duration * 0.5)`, info.TieredBillingSnapshot.ExprString)
	assert.Equal(t, "hash", info.TieredBillingSnapshot.ExprHash)
	assert.Equal(t, 120, info.TieredBillingSnapshot.EstimatedQuotaAfterGroup)
	assert.InDelta(t, 100, info.TieredBillingSnapshot.EstimatedQuotaBeforeGroup, 1e-9,
		"组前额度必须由冻结额度与冻结倍率反推，保证展示口径一致")
}

func TestLoadFrozenTaskPriceContractRequiresTaskID(t *testing.T) {
	setupFrozenPriceDB(t)
	info := frozenTaskInfo("", "req_a", 7, "gpt-a")
	_, ok := LoadFrozenTaskPriceContract(info)
	assert.False(t, ok, "没有持久化 task id 的同步请求不得读任务快照")
}

// TestFrozenContractReusedAcrossRetryRequestIDs 锁定 §9.2 的资金正确性：重试
// 会换新的 request id，冻结契约必须按 (task_id, channel, model) 命中创建时那
// 条快照，并复用它的 GroupRatio，而不是按当前请求重新取价。
func TestFrozenContractReusedAcrossRetryRequestIDs(t *testing.T) {
	setupFrozenPriceDB(t)
	// 创建时快照以 req_a 写入。
	seedFrozenSnapshot(t, model.BillingPriceSnapshot{
		RequestId:             "req_a",
		TaskId:                "task_retry",
		ModelName:             "gpt-retry",
		ChannelId:             7,
		BillingMode:           "tiered_expr",
		BillingExpression:     `tier("base", duration * 0.5)`,
		BillingExpressionHash: "hash",
		PriceContract:         `{"mode":"per_second"}`,
		GroupRatio:            1.2,
		PreConsumedQuota:      100,
		SettleStatus:          model.BillingSnapshotStatusPending,
	})
	// 重试携带全新的 req_b；若按 request id 查找必然 miss 并重新定价。
	retry := frozenTaskInfo("task_retry", "req_b", 7, "gpt-retry")
	frozen, ok := LoadFrozenTaskPriceContract(retry)
	require.True(t, ok, "跨 request id 重试必须命中创建时冻结契约")
	assert.Equal(t, 100, frozen.Quota)
	assert.InDelta(t, 1.2, frozen.GroupRatio, 1e-9)

	priceData := RestoreFrozenTaskPrice(retry, frozen)
	assert.InDelta(t, 1.2, priceData.GroupRatioInfo.GroupRatio, 1e-9,
		"恢复的 PriceData 必须携带冻结倍率，禁止调用方用当前分组倍率覆盖")
	assert.Equal(t, 100, priceData.Quota)
}

// TestFrozenContractPicksEarliestPendingSnapshot 保证同 task 若因重复尝试产生
// 多条快照，冻结价始终取创建时最早那条，而非被后续重定价覆盖。
func TestFrozenContractPicksEarliestPendingSnapshot(t *testing.T) {
	setupFrozenPriceDB(t)
	seedFrozenSnapshot(t, model.BillingPriceSnapshot{
		RequestId: "req_a", TaskId: "task_multi", ModelName: "gpt-m", ChannelId: 7,
		BillingExpression: `tier("base", duration * 0.5)`, PriceContract: `{}`,
		GroupRatio: 1.2, PreConsumedQuota: 100, SettleStatus: model.BillingSnapshotStatusPending,
	})
	seedFrozenSnapshot(t, model.BillingPriceSnapshot{
		RequestId: "req_b", TaskId: "task_multi", ModelName: "gpt-m", ChannelId: 7,
		BillingExpression: `tier("base", duration * 0.9)`, PriceContract: `{}`,
		GroupRatio: 2.4, PreConsumedQuota: 900, SettleStatus: model.BillingSnapshotStatusPending,
	})
	retry := frozenTaskInfo("task_multi", "req_c", 7, "gpt-m")
	frozen, ok := LoadFrozenTaskPriceContract(retry)
	require.True(t, ok)
	assert.Equal(t, 100, frozen.Quota, "必须取创建时最早快照的预扣，不是后续重定价")
	assert.InDelta(t, 1.2, frozen.GroupRatio, 1e-9)
}

// TestFrozenContractRejectsChannelAndModelChange 锁定换渠道/换模型不得复用，
// 即使 request id 变化也不行。
func TestFrozenContractRejectsChannelAndModelChange(t *testing.T) {
	setupFrozenPriceDB(t)
	seedFrozenSnapshot(t, model.BillingPriceSnapshot{
		RequestId: "req_a", TaskId: "task_guard", ModelName: "gpt-guard", ChannelId: 7,
		BillingExpression: `tier("base", duration * 0.5)`, PriceContract: `{}`,
		GroupRatio: 1.2, PreConsumedQuota: 100, SettleStatus: model.BillingSnapshotStatusPending,
	})
	_, ok := LoadFrozenTaskPriceContract(frozenTaskInfo("task_guard", "req_b", 8, "gpt-guard"))
	assert.False(t, ok, "换渠道必须重新定价")
	_, ok = LoadFrozenTaskPriceContract(frozenTaskInfo("task_guard", "req_b", 7, "gpt-other"))
	assert.False(t, ok, "换模型必须重新定价")
}

// A legacy/unbound task (channel_id=0) must not borrow a channel-backed
// snapshot. Treating zero as "no channel filter" can reuse another channel's
// price contract when task IDs collide or data is imported incorrectly.
func TestFrozenContractDoesNotCrossIntoUnboundChannel(t *testing.T) {
	setupFrozenPriceDB(t)
	seedFrozenSnapshot(t, model.BillingPriceSnapshot{
		RequestId: "req-a", TaskId: "task-channel-scope", ModelName: "gpt-a", ChannelId: 7,
		BillingExpression: `tier("base", duration * 0.5)`,
		PriceContract:     `{"mode":"per_second"}`,
		PreConsumedQuota:  100, SettleStatus: model.BillingSnapshotStatusPending,
	})
	_, ok := LoadFrozenTaskPriceContract(
		frozenTaskInfo("task-channel-scope", "req-b", 0, "gpt-a"),
	)
	require.False(t, ok, "channel_id=0 must not match a snapshot from channel 7")
}
