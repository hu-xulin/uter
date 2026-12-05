package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
)

// TestActivatePricingVersionFreezesReleaseContextInPriceRows 证明发布账本先于
// 价格行生成，四个上下文字段在同事务内写入价格行；发布上下文不进入
// PricingDataHash，避免 release ID 造成自引用哈希。
func TestActivatePricingVersionFreezesReleaseContextInPriceRows(t *testing.T) {
	setupBatchPricingDB(t)
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	channelID := 91
	candidate := &PricingVersionCandidate{
		ChannelID:    channelID,
		Version:      "v-ctx-1",
		TaskID:       "run-ctx-1",
		SourceRunID:  "run-ctx-1",
		Records:      round2VersionRecords(t, channelID, "ctx-model", "uterroute"),
		Checks:       round2PassingVersionChecks(),
		FXVersion:    "fx-ctx-1",
		RuleVersions: map[string]string{"pricing_rule": "r2", "expression": "e2"},
	}
	require.NoError(t, ActivatePricingVersion(candidate))

	rows, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	row := rows[0]
	require.NotEmpty(t, row.ReleaseID, "versioned publish must bind the row to its release")
	assert.Equal(t, "run-ctx-1", row.SourceRunID)
	assert.Equal(t, "fx-ctx-1", row.FXVersion)
	assert.JSONEq(t, `["expression=e2","pricing_rule=r2"]`, row.BillingRuleVersion)

	var release model.PricingRelease
	require.NoError(t, model.DB.Where("release_id = ?", row.ReleaseID).First(&release).Error)
	assert.Equal(t, "run-ctx-1", release.TaskID)
	assert.Equal(t, "fx-ctx-1", release.FXVersion)
	assert.Equal(t, candidate.PricingDataHash, release.PricingDataHash)

	backRows, err := model.ListChannelModelPricingByRelease(row.ReleaseID)
	require.NoError(t, err)
	require.Len(t, backRows, 1)
	assert.Equal(t, row.Id, backRows[0].Id)

	// 发布身份不是价格内容：把上下文塞进记录副本也不得改变数据哈希。
	withContext := append([]model.ChannelOfficialPricingRecord(nil), candidate.Records...)
	withContext[0].ReleaseID = row.ReleaseID
	withContext[0].SourceRunID = "fake-run"
	withContext[0].FXVersion = "fake-fx"
	withContext[0].BillingRuleVersion = `["fake"]`
	_, hash, err := buildPricingFingerprints(PricingFingerprintInput{
		ChannelID:      channelID,
		ModelSet:       []string{"ctx-model"},
		Records:        withContext,
		SourceVersions: candidate.SourceVersions,
		RuleVersions:   candidate.RuleVersions,
		FXVersion:      candidate.FXVersion,
	})
	require.NoError(t, err)
	assert.Equal(t, candidate.PricingDataHash, hash,
		"release identity must not create a self-referential pricing hash")
}

// TestRecordBillingPriceSnapshotFreezesReleaseContext 锁定账单快照的写入与
// 不可覆盖语义：重试即使携带新的发布上下文，也不能改写原凭证。
func TestRecordBillingPriceSnapshotFreezesReleaseContext(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.BillingPriceSnapshot{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	info := &relaycommon.RelayInfo{
		RequestId:                        "req-release-1",
		OriginModelName:                  "gpt-a",
		ChannelPricingApplied:            true,
		ChannelPricingVersion:            "sale-v1",
		ChannelPricingReleaseID:          "release-1",
		ChannelPricingSourceRunID:        "run-1",
		ChannelPricingFXVersion:          "fx-1",
		ChannelPricingBillingRuleVersion: `["pricing_rule=r1"]`,
		ChannelPricingMode:               model.ChannelPricingModePerMillionTokens,
		ChannelPricingContractJSON:       `{"mode":"per_million_tokens","input_per_million_usd":1.2,"source":"operator"}`,
		FinalPreConsumedQuota:            1000,
	}
	RecordBillingPriceSnapshot(info, nil)

	rows, err := model.ListBillingPriceSnapshotsByRelease("release-1")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "req-release-1", rows[0].RequestId)
	assert.Equal(t, "sale-v1", rows[0].PricingVersion)
	assert.Equal(t, "run-1", rows[0].SourceRunID)
	assert.Equal(t, "fx-1", rows[0].FXVersion)
	assert.JSONEq(t, `["pricing_rule=r1"]`, rows[0].BillingRuleVersion)

	info.ChannelPricingReleaseID = "release-2"
	info.ChannelPricingSourceRunID = "run-2"
	RecordBillingPriceSnapshot(info, nil)
	rows, err = model.ListBillingPriceSnapshotsByRelease("release-1")
	require.NoError(t, err)
	require.Len(t, rows, 1, "a retry must not rewrite the immutable voucher")
	assert.Equal(t, "run-1", rows[0].SourceRunID)
	replacement, err := model.ListBillingPriceSnapshotsByRelease("release-2")
	require.NoError(t, err)
	assert.Empty(t, replacement)
}

// TestFrozenTaskContractRestoresReleaseContext 证明异步任务重试复用创建时
// 快照时，发布上下文与价格合同一起回灌，而不是按当前 release 猜一个。
func TestFrozenTaskContractRestoresReleaseContext(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.BillingPriceSnapshot{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	require.NoError(t, db.Create(&model.BillingPriceSnapshot{
		RequestId:          "req-task-1",
		TaskId:             "task-ctx",
		ModelName:          "gpt-a",
		ChannelId:          7,
		PricingVersion:     "sale-task-v1",
		ReleaseID:          "release-task-1",
		SourceRunID:        "run-task-1",
		FXVersion:          "fx-task-1",
		BillingRuleVersion: `["pricing_rule=rt1"]`,
		BillingMode:        model.ChannelPricingModePerMillionTokens,
		BillingExpression:  `tier("base", p * 2)`,
		PriceContract:      `{"mode":"per_million_tokens","input_per_million_usd":1}`,
		PreConsumedQuota:   100,
		CreatedAt:          1,
	}).Error)

	info := frozenTaskInfo("task-ctx", "req-task-2", 7, "gpt-a")
	frozen, ok := LoadFrozenTaskPriceContract(info)
	require.True(t, ok)
	assert.Equal(t, "release-task-1", frozen.ReleaseID)
	assert.Equal(t, "run-task-1", frozen.SourceRunID)
	assert.Equal(t, "fx-task-1", frozen.FXVersion)
	assert.JSONEq(t, `["pricing_rule=rt1"]`, frozen.BillingRuleVersion)

	RestoreFrozenTaskPrice(info, frozen)
	assert.Equal(t, "release-task-1", info.ChannelPricingReleaseID)
	assert.Equal(t, "run-task-1", info.ChannelPricingSourceRunID)
	assert.Equal(t, "fx-task-1", info.ChannelPricingFXVersion)
	assert.JSONEq(t, `["pricing_rule=rt1"]`, info.ChannelPricingBillingRuleVersion)
}
