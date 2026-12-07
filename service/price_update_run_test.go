/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

func withPriceUpdateRunDB(t *testing.T, fn func()) {
	t.Helper()
	previousDB := model.DB
	db, err := openPriceUpdateTestDB()
	require.NoError(t, err)
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })
	fn()
}

func openPriceUpdateTestDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&model.PriceUpdateRun{}, &model.Channel{}); err != nil {
		return nil, err
	}
	return db, nil
}

func priceRunChannel(id int, models []string, keys []string) *model.Channel {
	channel := &model.Channel{Id: id, Type: 2}
	channel.Models = strings.Join(models, ",")
	channel.Key = strings.Join(keys, ",")
	channel.BaseURL = stringPtr("https://example.test")
	return channel
}

func commonMustMarshal(v any) string {
	raw, err := common.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func stringPtr(s string) *string { return &s }

func TestPriceUpdateSnapshotCollectsFromChannel(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(11, []string{"model-b", "model-a"}, []string{"key-1"})
		snapshot, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)
		require.Equal(t, 11, snapshot.ChannelID)
		require.Equal(t, modelPriceRunSelectionManual, snapshot.ModelSelectionMode)
		require.NotEmpty(t, snapshot.ConfigHash)
		require.Equal(t, snapshot.ConfigHash, model.ComputePriceUpdateConfigHash(snapshot))

		// 模型集合顺序不同但内容相同 → 摘要一致
		reordered := priceRunChannel(11, []string{"model-a", "model-b"}, []string{"key-1"})
		second, err := CollectPriceUpdateSnapshot(reordered)
		require.NoError(t, err)
		require.Equal(t, snapshot.ModelScopeVersion, second.ModelScopeVersion)

		// 账号变更 → 摘要变化；密钥明文不进入快照
		changedKey := priceRunChannel(11, []string{"model-a", "model-b"}, []string{"key-2"})
		third, err := CollectPriceUpdateSnapshot(changedKey)
		require.NoError(t, err)
		require.NotEqual(t, snapshot.ChannelAccountVersion, third.ChannelAccountVersion)
		raw, err := common.Marshal(snapshot)
		require.NoError(t, err)
		require.NotContains(t, string(raw), "key-1")
	})
}

func TestGuardActiveRunBeforePublishBlocksOnConfigDrift(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(12, []string{"model-a"}, []string{"key-1"})
		require.NoError(t, model.DB.Create(channel).Error)
		persisted, err := model.GetChannelById(12, true)
		require.NoError(t, err)
		snapshot, err := CollectPriceUpdateSnapshot(persisted)
		require.NoError(t, err)
		raw, err := common.Marshal(snapshot)
		require.NoError(t, err)
		run := model.PriceUpdateRun{
			RunID:         "run-guard-1",
			ChannelID:     12,
			Status:        model.RunChangeDetected,
			SnapshotJSON:  string(raw),
			ConfigHash:    snapshot.ConfigHash,
			TriggeredBy:   priceUpdateRunActor,
			TriggerReason: "test",
		}
		require.NoError(t, model.CreatePriceUpdateRun(model.DB, run))

		// 无漂移：放行
		require.NoError(t, GuardActiveRunBeforeAutomaticPublish(12))

		// 修改渠道已选模型集合 → 配置漂移，门禁阻断并把 run 置 INVALIDATED
		_ = channel
		require.NoError(t, model.DB.Model(&model.Channel{}).Where("id = ?", 12).Update("models", "model-a,model-new").Error)
		err = GuardActiveRunBeforeAutomaticPublish(12)
		require.ErrorIs(t, err, ErrPriceUpdateRunConfigDrift)

		updated, err := model.GetPriceUpdateRun(model.DB, run.RunID)
		require.NoError(t, err)
		require.Equal(t, model.RunInvalidated, updated.Status)
		require.Equal(t, model.PriceUpdateRunInvalidationReasonConfigChanged, updated.ErrorCode)
		require.Equal(t, "RECREATE_RUN", updated.RecoveryAction)
	})
}

func TestGuardRunSnapshotBeforePublishLoadsChannelKey(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		// 快照以带 Key 的渠道为真相；门禁从库内回读时也必须带 Key，
		// 否则 Omit("key") 会让任何真实发布都被误判为 channel_account 漂移。
		channel := priceRunChannel(44, []string{"model-a"}, []string{"key-1"})
		require.NoError(t, model.DB.Create(channel).Error)
		run, err := BeginPriceUpdateRun(channel, "task-key-guard", "interval")
		require.NoError(t, err)
		require.NoError(t, GuardRunSnapshotBeforePublish(run.RunID, nil))

		updated, err := model.GetPriceUpdateRun(model.DB, run.RunID)
		require.NoError(t, err)
		require.Equal(t, model.RunRunning, updated.Status,
			"snapshot validation alone must not claim that source data was fetched")
	})
}

func TestGuardActiveRunBeforePublishRejectsWrongStage(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(13, []string{"model-a"}, []string{"key-1"})
		require.NoError(t, model.DB.Create(channel).Error)
		persisted, err := model.GetChannelById(13, true)
		require.NoError(t, err)
		snapshot, err := CollectPriceUpdateSnapshot(persisted)
		require.NoError(t, err)
		raw, err := common.Marshal(snapshot)
		require.NoError(t, err)
		run := model.PriceUpdateRun{
			RunID: "run-guard-2", ChannelID: 13, Status: model.RunFetched,
			SnapshotJSON: string(raw), ConfigHash: snapshot.ConfigHash,
		}
		require.NoError(t, model.CreatePriceUpdateRun(model.DB, run))
		err = GuardActiveRunBeforeAutomaticPublish(13)
		require.ErrorIs(t, err, ErrPriceUpdateRunAborted)
	})
}

func TestGuardActiveRunBeforePublishNoRunIsLegacyPath(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		// 无活跃 run 的旧调用路径不被伪造状态阻断
		require.NoError(t, GuardActiveRunBeforeAutomaticPublish(99))
	})
}

// Multiple sync triggers can arrive in the same second for the same channel/task.
// Run identity must not collapse them into one unique-index value.
func TestPriceUpdateRunIDsAreUniqueWithinSameSecond(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(45, []string{"model-a"}, []string{"key-1"})
		require.NoError(t, model.DB.Create(channel).Error)

		first, err := BeginPriceUpdateRun(channel, "same-task", "manual")
		require.NoError(t, err)
		second, err := BeginPriceUpdateRun(channel, "same-task", "manual")
		require.NoError(t, err)
		require.NotEmpty(t, first.RunID)
		require.NotEmpty(t, second.RunID)
		var firstSnapshot, secondSnapshot model.PriceUpdateSnapshot
		require.NoError(t, common.UnmarshalJsonStr(first.SnapshotJSON, &firstSnapshot))
		require.NoError(t, common.UnmarshalJsonStr(second.SnapshotJSON, &secondSnapshot))
		require.Equal(t, firstSnapshot.StartedAt, secondSnapshot.StartedAt,
			"the test must exercise the historical same-second collision window")
		require.NotEqual(t, first.RunID, second.RunID)

		var count int64
		require.NoError(t, model.DB.Model(&model.PriceUpdateRun{}).Where("channel_id = ?", channel.Id).Count(&count).Error)
		require.EqualValues(t, 2, count)

		for _, run := range []*model.PriceUpdateRun{first, second} {
			persisted, err := model.GetPriceUpdateRun(model.DB, run.RunID)
			require.NoError(t, err)
			snapshot, err := persisted.DecodeSnapshot()
			require.NoError(t, err)
			require.Equal(t, run.RunID, snapshot.RunID,
				"the frozen snapshot must carry the exact persisted run identity")
		}
	})
}

func TestAdvancePriceUpdateRunSequence(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(14, []string{"model-a"}, []string{"key-1"})
		require.NoError(t, model.DB.Create(channel).Error)
		run, err := StartPriceUpdateRun(channel, "task-14", "interval")
		require.NoError(t, err)
		require.Equal(t, model.RunRunning, run.Status)
		require.NoError(t, AdvancePriceUpdateRun(run.RunID, model.RunRunning, model.RunFetched, nil))
		require.NoError(t, AdvancePriceUpdateRun(run.RunID, model.RunFetched, model.RunValidated, nil))
		require.NoError(t, AdvancePriceUpdateRun(run.RunID, model.RunValidated, model.RunChangeDetected, nil))
		require.NoError(t, AdvancePriceUpdateRun(run.RunID, model.RunChangeDetected, model.RunPublishing, nil))
		require.NoError(t, AdvancePriceUpdateRun(run.RunID, model.RunPublishing, model.RunPublished, nil))
		require.NoError(t, AdvancePriceUpdateRun(run.RunID, model.RunPublished, model.RunCompleted, nil))
		require.True(t, errors.Is(AdvancePriceUpdateRun(run.RunID, model.RunCompleted, model.RunRunning, nil), model.ErrPriceUpdateRunInvalidState))
	})
}

func TestBeginAndFinishPriceUpdateRunTracking(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(40, []string{"model-a"}, []string{"key-1"})
		require.NoError(t, model.DB.Create(channel).Error)
		run, err := BeginPriceUpdateRun(channel, "task-track", "interval")
		require.NoError(t, err)
		require.NotEmpty(t, run.RunID)

		current, err := model.GetPriceUpdateRun(model.DB, run.RunID)
		require.NoError(t, err)
		require.Equal(t, model.RunRunning, current.Status)
		require.NoError(t, GuardActiveRunBeforeAutomaticPublish(channel.Id))
		current, err = model.GetPriceUpdateRun(model.DB, run.RunID)
		require.NoError(t, err)
		require.Equal(t, model.RunChangeDetected, current.Status)

		require.NoError(t, MarkPriceUpdatePublished(run.RunID))
		current, err = model.GetPriceUpdateRun(model.DB, run.RunID)
		require.NoError(t, err)
		require.Equal(t, model.RunPublished, current.Status)

		// 幂等：重复标记发布不得制造非法跳转。
		require.NoError(t, MarkPriceUpdatePublished(run.RunID))
		require.NoError(t, CompletePriceUpdateRun(run.RunID))
		require.NoError(t, CompletePriceUpdateRun(run.RunID))
		current, err = model.GetPriceUpdateRun(model.DB, run.RunID)
		require.NoError(t, err)
		require.Equal(t, model.RunCompleted, current.Status)
	})
}

func TestMarkPriceUpdateRunFailureTracksStage(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(41, []string{"model-a"}, []string{"key-1"})
		require.NoError(t, model.DB.Create(channel).Error)
		run, err := BeginPriceUpdateRun(channel, "task-fail", "interval")
		require.NoError(t, err)
		require.NoError(t, MarkPriceUpdateRunFailure(run.RunID, "FETCH_SOURCE", errors.New("upstream timeout")))
		current, err := model.GetPriceUpdateRun(model.DB, run.RunID)
		require.NoError(t, err)
		require.Equal(t, model.RunFailed, current.Status)
		require.Equal(t, "FETCH_SOURCE", current.FailedStage)
		require.Equal(t, "TRANSIENT", current.ErrorCode)
	})

	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(42, []string{"model-a"}, []string{"key-1"})
		require.NoError(t, model.DB.Create(channel).Error)
		run, err := BeginPriceUpdateRun(channel, "task-partial", "interval")
		require.NoError(t, err)
		require.NoError(t, GuardActiveRunBeforeAutomaticPublish(channel.Id))
		require.NoError(t, MarkPriceUpdatePublished(run.RunID))
		require.NoError(t, MarkPriceUpdateRunFailure(run.RunID, "POST_PUBLISH_VERIFY", errors.New("verification failed")))
		current, err := model.GetPriceUpdateRun(model.DB, run.RunID)
		require.NoError(t, err)
		require.Equal(t, model.RunPartiallyCompleted, current.Status)
		require.Equal(t, "POST_PUBLISH_VERIFY", current.FailedStage)
	})
}

func TestMarkPriceUpdateRunAwaitingApproval(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(43, []string{"model-a"}, []string{"key-1"})
		require.NoError(t, model.DB.Create(channel).Error)
		run, err := BeginPriceUpdateRun(channel, "task-review", "interval")
		require.NoError(t, err)
		require.NoError(t, MarkPriceUpdateRunAwaitingApproval(run.RunID))
		require.NoError(t, MarkPriceUpdateRunAwaitingApproval(run.RunID))
		current, err := model.GetPriceUpdateRun(model.DB, run.RunID)
		require.NoError(t, err)
		require.Equal(t, model.RunAwaitingApproval, current.Status)
		require.True(t, errors.Is(
			MarkPriceUpdatePublished(run.RunID), model.ErrPriceUpdateRunInvalidState,
		))
	})
}

// Exchange-rate changes must invalidate a frozen run even when the channel
// itself serves USD-normalized prices. The old implementation resolved a
// hard-coded USD currency and therefore always recorded identity:USD.
func TestPriceUpdateSnapshotTracksFXInvalidationEpoch(t *testing.T) {
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{
		"USDExchangeRate": "6.69",
		"Price":           "6.89",
	}
	t.Cleanup(func() { common.OptionMap = previousOptions })
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(12, []string{"model-a"}, []string{"key-1"})
		before, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)
		// A real FX sync bumps the FX dimension AND writes the persisted rate
		// values. The snapshot keys off the rate values so that an unrelated
		// full cache invalidation (price writes) cannot forge an FX change.
		model.InvalidateCacheDimension(model.CacheDimFX)
		common.OptionMap["USDExchangeRate"] = "7.05"
		common.OptionMap["Price"] = "7.25"
		after, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)
		require.NotEqual(t, before.ExchangeRateVersion, after.ExchangeRateVersion,
			"an FX source update must invalidate a run snapshot independently of channel currency")
		require.NotEqual(t, before.ConfigHash, after.ConfigHash,
			"the config drift gate must detect FX updates")
	})
}

// A pricing sync writes price rows, which invalidates the OFFICIAL/QUOTE/
// EXPRESSION dimensions and bumps the shared pricing epoch. The frozen run's
// exchange_rate identity must NOT follow that epoch: otherwise every automatic
// update invalidates its own run between freeze and publish (observed as
// "config drift: run invalidated: exchange_rate" on every "Update now").
// Only a real FX change may rotate the exchange_rate version.
func TestPriceUpdateSnapshotIgnoresUnrelatedPricingEpochBumps(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(12, []string{"model-a"}, []string{"key-1"})
		before, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)

		// The FX identity must be built from the persisted rate values only.
		// Any cache-dimension version (including FX) is bumped by the full
		// InvalidatePricingCache() that follows every price-row write, so
		// including it makes a sync invalidate its own frozen run at publish.
		require.NotContains(t, before.ExchangeRateVersion, "shared-pricing-epoch",
			"exchange_rate version must not depend on the global pricing epoch")
		require.NotContains(t, before.ExchangeRateVersion, "fx-dimension",
			"exchange_rate version must not depend on cache dimensions")

		// A full pricing-cache invalidation is exactly what a sync performs
		// between the freeze and the publish of one run. It must leave the FX
		// identity and config hash untouched.
		model.InvalidatePricingCache()
		after, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)
		require.Equal(t, before.ExchangeRateVersion, after.ExchangeRateVersion,
			"unrelated pricing writes must not rotate the exchange_rate version")
		require.Equal(t, before.ConfigHash, after.ConfigHash,
			"a run must not be invalidated by its own price writes")
	})
}

// A persisted exchange-rate update (A/B rate or its sync timestamp) must
// rotate the FX identity even without a local dimension bump — this is how a
// different instance's FX sync is observed before a stale run may publish.
func TestPriceUpdateSnapshotTracksPersistedExchangeRateOptions(t *testing.T) {
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{
		"USDExchangeRate":          "6.69",
		"Price":                    "6.89",
		"USDExchangeRateUpdatedAt": "1796539767",
	}
	t.Cleanup(func() { common.OptionMap = previousOptions })
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(12, []string{"model-a"}, []string{"key-1"})
		before, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)

		// A background tick that only refreshes the sync timestamp must NOT
		// invalidate a frozen run — the rate itself did not change.
		common.OptionMap["USDExchangeRateUpdatedAt"] = "1796549999"
		tick, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)
		require.Equal(t, before.ExchangeRateVersion, tick.ExchangeRateVersion,
			"a timestamp-only sync tick must not rotate the FX identity")

		common.OptionMap["USDExchangeRate"] = "7.10"
		common.OptionMap["Price"] = "7.30"
		after, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)
		require.NotEqual(t, before.ExchangeRateVersion, after.ExchangeRateVersion,
			"a real exchange-rate change must invalidate a frozen run")
		require.NotEqual(t, before.ConfigHash, after.ConfigHash)
	})
}

// Uter-API's selected upstream billing group and model mapping determine
// which quote is fetched. They must participate in the pre-publish config hash.
func TestPriceUpdateSnapshotTracksProviderGroupAndModelMapping(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		previousOptions := common.OptionMap
		common.OptionMap = map[string]string{
			GenericUpstreamBillingGroupKey: `{"13":"Group A"}`,
		}
		t.Cleanup(func() { common.OptionMap = previousOptions })

		channel := priceRunChannel(13, []string{"alias-a"}, []string{"key-1"})
		channel.Type = constant.ChannelTypeUterAPI
		mappingA := `{"alias-a":"model-a"}`
		channel.ModelMapping = &mappingA
		before, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)

		common.OptionMap[GenericUpstreamBillingGroupKey] = `{"13":"Group B"}`
		groupChanged, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)
		require.NotEqual(t, before.ChannelPricePolicyVersion, groupChanged.ChannelPricePolicyVersion)
		require.NotEqual(t, before.ConfigHash, groupChanged.ConfigHash,
			"changing the upstream billing group must invalidate an in-flight pricing run")

		mappingB := `{"alias-a":"model-b"}`
		channel.ModelMapping = &mappingB
		mappingChanged, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)
		require.NotEqual(t, groupChanged.ChannelPricePolicyVersion, mappingChanged.ChannelPricePolicyVersion)
		require.NotEqual(t, groupChanged.ConfigHash, mappingChanged.ConfigHash,
			"changing an alias target must invalidate an in-flight pricing run")
	})
}

// A multi-key channel can keep the same key strings while its enabled-key set
// changes. That is an account identity change and must invalidate a run.
func TestPriceUpdateSnapshotTracksMultiKeyAuthorizationChanges(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		channel := priceRunChannel(14, []string{"model-a"}, []string{"sk-a", "sk-b"})
		channel.Type = constant.ChannelTypeAli
		channel.ChannelInfo.IsMultiKey = true
		channel.ChannelInfo.MultiKeySize = 2
		channel.ChannelInfo.MultiKeyStatusList = map[int]int{1: 2}
		before, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)

		channel.ChannelInfo.MultiKeyStatusList = map[int]int{}
		after, err := CollectPriceUpdateSnapshot(channel)
		require.NoError(t, err)
		require.NotEqual(t, before.ChannelAccountVersion, after.ChannelAccountVersion)
		require.NotEqual(t, before.ConfigHash, after.ConfigHash,
			"enabling/disabling a credential must invalidate the in-flight pricing run")
	})
}
