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
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"gorm.io/gorm"
)

func setupSyncTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.UpstreamMonitorTask{}, &model.UpstreamMonitorReport{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
	return db
}

func newSyncChannel(id int, name, group, baseURL, models, setting string) *model.Channel {
	return &model.Channel{
		Id: id, Name: name, Group: group, Type: constant.ChannelTypeOpenAI,
		Key: "sk-test-key", BaseURL: &baseURL, Models: models, OtherSettings: setting,
	}
}

func TestShouldAutoMonitorChannel(t *testing.T) {
	regular := newSyncChannel(1, "Claude", "default", "https://api.example.com", "claude-3,claude-3", "")
	assert.True(t, ShouldAutoMonitorChannel(regular))

	internal := newSyncChannel(2, "内部渠道", "internal", "https://internal.example.com", "m1", "")
	assert.False(t, ShouldAutoMonitorChannel(internal), "internal group must be excluded")

	commaInternal := newSyncChannel(3, "mixed", "default,internal", "https://x.example.com", "m1", "")
	assert.False(t, ShouldAutoMonitorChannel(commaInternal), "internal token in a group list must be excluded")

	draftSetting, err := common.Marshal(dto.ChannelOtherSettings{Draft: true})
	require.NoError(t, err)
	draft := newSyncChannel(4, "draft", "default", "https://d.example.com", "m1", string(draftSetting))
	draft.Status = 0
	assert.False(t, ShouldAutoMonitorChannel(draft), "unpublished draft must be excluded")

	// A published channel (status=1) whose older publish path left settings.draft
	// behind is live and must still be enrolled. This was the case for the
	// Bailian channel: enabled and serving traffic, yet missing from monitoring
	// because the stale draft flag was read as "unpublished".
	staleDraft := newSyncChannel(7, "published-with-stale-draft", "default", "https://d.example.com", "m1", string(draftSetting))
	staleDraft.Status = 1
	assert.True(t, ShouldAutoMonitorChannel(staleDraft), "enabled channel with stale draft flag must be monitored")

	noModels := newSyncChannel(5, "empty", "default", "https://e.example.com", "", "")
	assert.False(t, ShouldAutoMonitorChannel(noModels))

	noKey := newSyncChannel(6, "nokey", "default", "https://e.example.com", "m1", "")
	noKey.Key = ""
	assert.False(t, ShouldAutoMonitorChannel(noKey))
}

// TestShouldListProbeChannel guards the visibility rule shared by the billing
// probe token card and the monitor task form: drafts and internal channels are
// never shown, while a live channel with a stale draft flag stays visible.
func TestShouldListProbeChannel(t *testing.T) {
	draftSetting, err := common.Marshal(dto.ChannelOtherSettings{Draft: true})
	require.NoError(t, err)

	cases := []struct {
		name     string
		channel  *model.Channel
		wantList bool
	}{
		{
			name:     "published normal channel",
			channel:  newSyncChannel(1, "normal", "default", "https://x.example.com", "m1", ""),
			wantList: true,
		},
		{
			name: "unpublished draft hidden",
			channel: func() *model.Channel {
				c := newSyncChannel(2, "draft", "default", "https://x.example.com", "m1", string(draftSetting))
				c.Status = 0
				return c
			}(),
			wantList: false,
		},
		{
			name: "published with stale draft flag visible",
			channel: func() *model.Channel {
				c := newSyncChannel(3, "stale", "default", "https://x.example.com", "m1", string(draftSetting))
				c.Status = common.ChannelStatusEnabled
				return c
			}(),
			wantList: true,
		},
		{
			name:     "internal group hidden",
			channel:  newSyncChannel(4, "internal", "internal", "https://x.example.com", "m1", ""),
			wantList: false,
		},
		{
			name:     "internal token in group list hidden",
			channel:  newSyncChannel(5, "mixed", " default, INTERNAL ", "https://x.example.com", "m1", ""),
			wantList: false,
		},
		{
			name:     "nil channel hidden",
			channel:  nil,
			wantList: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantList, ShouldListProbeChannel(tc.channel))
		})
	}
}

func TestSyncChannelMonitorCreateAndUpdate(t *testing.T) {
	db := setupSyncTestDB(t)
	channel := newSyncChannel(10, "Claude", "default", "https://api.example.com/v1/", "claude-3, claude-3, sonnet", "")

	action, err := SyncChannelMonitor(channel)
	require.NoError(t, err)
	assert.Equal(t, "created", action)

	task, err := model.GetUpstreamMonitorTaskByChannelID(10)
	require.NoError(t, err)
	require.NotNil(t, task)
	assert.Equal(t, "Claude", task.Name)
	assert.Equal(t, "https://api.example.com/v1", task.BaseURL, "trailing slash must be trimmed like a manual task")
	assert.Equal(t, []string{"claude-3", "sonnet"}, task.MonitorModels(), "models mirrored from channel, de-duplicated")
	assert.Equal(t, "claude-3", task.Model)
	assert.Equal(t, UpstreamProtocolOpenAI, task.Protocol)
	assert.NotEmpty(t, task.APIKeyEncrypted)
	assert.NotContains(t, task.APIKeyEncrypted, "sk-test-key")
	assert.Equal(t, 12, len(task.APIKeyFingerprint))
	assert.False(t, task.Enabled, "auto-created monitor tasks must default to manual (opt-in)")

	// Operator tunes monitor-specific settings; a channel edit must preserve them.
	require.NoError(t, model.UpdateUpstreamMonitorTask(task, map[string]any{
		"check_interval_minute": 120, "probe_depth": UpstreamDepthFull, "enabled": false,
	}))

	channel.Name = "Claude Renamed"
	channel.Group = "premium"
	channel.Models = "sonnet,opus"
	channel.Type = constant.ChannelTypeAnthropic
	action, err = SyncChannelMonitor(channel)
	require.NoError(t, err)
	assert.Equal(t, "updated", action)

	updated, err := model.GetUpstreamMonitorTaskByChannelID(10)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "Claude Renamed", updated.Name)
	assert.Equal(t, "premium", updated.ChannelGroup)
	assert.Equal(t, []string{"sonnet", "opus"}, updated.MonitorModels())
	assert.Equal(t, UpstreamProtocolAnthropic, updated.Protocol)
	assert.Equal(t, 120, updated.CheckIntervalMinute, "operator setting preserved")
	assert.Equal(t, UpstreamDepthFull, updated.ProbeDepth, "operator setting preserved")
	assert.False(t, updated.Enabled, "operator setting preserved")

	// No duplicate task was created on update.
	var count int64
	require.NoError(t, db.Model(&model.UpstreamMonitorTask{}).Where("channel_id = 10").Count(&count).Error)
	assert.Equal(t, int64(1), count)
}

func TestSyncChannelMonitorPreservesManualModelSelection(t *testing.T) {
	setupSyncTestDB(t)
	channel := newSyncChannel(70, "manual-selection", "default", "https://api.example.com", "model-a,model-b", "")
	_, err := SyncChannelMonitor(channel)
	require.NoError(t, err)

	task, err := model.GetUpstreamMonitorTaskByChannelID(70)
	require.NoError(t, err)
	require.NotNil(t, task)
	require.True(t, task.FollowChannelModels, "new auto task initially follows all sold models")

	modelsJSON, err := common.Marshal([]string{"model-b"})
	require.NoError(t, err)
	require.NoError(t, model.UpdateUpstreamMonitorTask(task, map[string]any{
		"models": string(modelsJSON), "model": "model-b", "follow_channel_models": false, "follow_channel_models_set": true, "enabled": true,
	}))

	channel.Models = "model-a,model-b,model-c"
	action, err := SyncChannelMonitor(channel)
	require.NoError(t, err)
	require.Equal(t, "updated", action)

	updated, err := model.GetUpstreamMonitorTaskByChannelID(70)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, []string{"model-b"}, updated.MonitorModels(),
		"new channel models must not expand an operator's explicit monitor selection")
	assert.False(t, updated.FollowChannelModels)
	assert.True(t, updated.Enabled)
}

func TestSyncChannelMonitorPrunesRemovedManualModelsAndDisablesEmptyTask(t *testing.T) {
	setupSyncTestDB(t)
	channel := newSyncChannel(71, "manual-prune", "default", "https://api.example.com", "model-a,model-b", "")
	_, err := SyncChannelMonitor(channel)
	require.NoError(t, err)

	task, err := model.GetUpstreamMonitorTaskByChannelID(71)
	require.NoError(t, err)
	require.NotNil(t, task)
	modelsJSON, err := common.Marshal([]string{"removed-model"})
	require.NoError(t, err)
	require.NoError(t, model.UpdateUpstreamMonitorTask(task, map[string]any{
		"models": string(modelsJSON), "model": "removed-model", "follow_channel_models": false, "follow_channel_models_set": true, "enabled": true,
	}))

	_, err = SyncChannelMonitor(channel)
	require.NoError(t, err)
	updated, err := model.GetUpstreamMonitorTaskByChannelID(71)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Empty(t, updated.MonitorModels(), "a model no longer sold must be pruned")
	assert.Empty(t, updated.Model)
	assert.False(t, updated.Enabled, "a task with no remaining selected models must be disabled")
}

func TestSyncChannelMonitorRespectsExplicitFixedAllModelSelection(t *testing.T) {
	setupSyncTestDB(t)
	channel := newSyncChannel(72, "fixed-all", "default", "https://api.example.com", "model-a,model-b", "")
	_, err := SyncChannelMonitor(channel)
	require.NoError(t, err)
	task, err := model.GetUpstreamMonitorTaskByChannelID(72)
	require.NoError(t, err)
	require.NotNil(t, task)
	modelsJSON, err := common.Marshal([]string{"model-a", "model-b"})
	require.NoError(t, err)
	require.NoError(t, model.UpdateUpstreamMonitorTask(task, map[string]any{
		"models": string(modelsJSON), "model": "model-a",
		"follow_channel_models": false, "follow_channel_models_set": true,
	}))
	channel.Models = "model-a,model-b,model-c"
	_, err = SyncChannelMonitor(channel)
	require.NoError(t, err)
	updated, err := model.GetUpstreamMonitorTaskByChannelID(72)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.False(t, updated.FollowChannelModels,
		"explicit false must not be mistaken for a legacy auto-created task")
	assert.Equal(t, []string{"model-a", "model-b"}, updated.MonitorModels())
}

func TestSyncChannelMonitorRemovesWhenChannelBecomesInternal(t *testing.T) {
	setupSyncTestDB(t)
	channel := newSyncChannel(11, "Claude", "default", "https://api.example.com", "m1", "")
	action, err := SyncChannelMonitor(channel)
	require.NoError(t, err)
	require.Equal(t, "created", action)

	channel.Group = "internal"
	action, err = SyncChannelMonitor(channel)
	require.NoError(t, err)
	assert.Equal(t, "removed", action)

	task, err := model.GetUpstreamMonitorTaskByChannelID(11)
	require.NoError(t, err)
	assert.Nil(t, task)
}

func TestRemoveChannelMonitorsKeepsManualTasks(t *testing.T) {
	db := setupSyncTestDB(t)
	channelTask := newSyncChannel(12, "GPT", "default", "https://gpt.example.com", "gpt-5", "")
	_, err := SyncChannelMonitor(channelTask)
	require.NoError(t, err)
	manual := &model.UpstreamMonitorTask{
		Name: "manual", ChannelId: 0, BaseURL: "https://manual.example.com",
		Model: "custom", Protocol: UpstreamProtocolOpenAI, Enabled: true,
	}
	require.NoError(t, model.CreateUpstreamMonitorTask(manual))

	require.NoError(t, RemoveChannelMonitors([]int{12}))

	task, err := model.GetUpstreamMonitorTaskByChannelID(12)
	require.NoError(t, err)
	assert.Nil(t, task)
	var count int64
	require.NoError(t, db.Model(&model.UpstreamMonitorTask{}).Count(&count).Error)
	assert.Equal(t, int64(1), count, "manual task must survive channel removal")
}

func TestUpstreamProtocolForChannel(t *testing.T) {
	assert.Equal(t, UpstreamProtocolAnthropic, UpstreamProtocolForChannel(constant.ChannelTypeAnthropic))
	assert.Equal(t, UpstreamProtocolOpenAI, UpstreamProtocolForChannel(constant.ChannelTypeOpenAI))
	assert.Equal(t, UpstreamProtocolOpenAI, UpstreamProtocolForChannel(constant.ChannelTypeUterRoute))
}

// Reconcile is the backfill path for channels created before the linkage
// existed. It must enrol regular channels, skip internal ones, and purge
// channel-backed tasks whose channel is gone — while leaving manual tasks.
func TestReconcileChannelMonitors(t *testing.T) {
	db := setupSyncTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Channel{}))

	require.NoError(t, db.Create(&model.Channel{
		Id: 50, Name: "Legacy Claude", Type: constant.ChannelTypeOpenAI, Group: "default",
		Key: "sk-legacy", BaseURL: ptr("https://legacy.example.com"), Models: "claude-3",
	}).Error)
	require.NoError(t, db.Create(&model.Channel{
		Id: 51, Name: "内部渠道", Type: constant.ChannelTypeOpenAI, Group: "internal",
		Key: "sk-internal", BaseURL: ptr("https://internal.example.com"), Models: "m1",
	}).Error)
	// Orphan task: references channel 99 which no longer exists.
	require.NoError(t, db.Create(&model.UpstreamMonitorTask{
		Name: "orphan", ChannelId: 99, ChannelName: "gone",
		BaseURL: "https://gone.example.com", Model: "m1", Protocol: UpstreamProtocolOpenAI, Enabled: true,
	}).Error)
	// Manual task must survive reconcile.
	require.NoError(t, db.Create(&model.UpstreamMonitorTask{
		Name: "manual", ChannelId: 0, BaseURL: "https://manual.example.com",
		Model: "custom", Protocol: UpstreamProtocolOpenAI, Enabled: true,
	}).Error)

	require.NoError(t, ReconcileChannelMonitors())

	task, err := model.GetUpstreamMonitorTaskByChannelID(50)
	require.NoError(t, err)
	require.NotNil(t, task, "legacy channel must be auto-enrolled")
	assert.Equal(t, "Legacy Claude", task.Name)

	internalTask, err := model.GetUpstreamMonitorTaskByChannelID(51)
	require.NoError(t, err)
	assert.Nil(t, internalTask, "internal channel must stay excluded")

	orphan, err := model.GetUpstreamMonitorTaskByChannelID(99)
	require.NoError(t, err)
	assert.Nil(t, orphan, "orphaned channel-backed task must be purged")

	var count int64
	require.NoError(t, db.Model(&model.UpstreamMonitorTask{}).Count(&count).Error)
	assert.Equal(t, int64(2), count, "enrolled channel + manual task")
}

func ptr(s string) *string { return &s }

// A channel-backed task always uses the channel's LIVE base URL and key.
// Deletion or key removal must stop the probe instead of reviving the encrypted
// snapshot, which may contain a revoked credential.
func TestResolveUpstreamEndpoint_ChannelBacked(t *testing.T) {
	db := setupSyncTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Channel{}))

	liveURL := "https://live.example.com/v1"
	require.NoError(t, db.Create(&model.Channel{
		Id: 60, Name: "Claude", Type: constant.ChannelTypeOpenAI, Group: "default",
		Key: "sk-live-key", BaseURL: &liveURL, Models: "m1,m2",
	}).Error)

	snapshotKey, err := EncryptUpstreamAPIKey("sk-snapshot")
	require.NoError(t, err)
	task := &model.UpstreamMonitorTask{
		ChannelId: 60, ChannelKeyIndex: 0,
		BaseURL: "https://snapshot.example.com/v1", APIKeyEncrypted: snapshotKey,
		Models: `["old-model"]`,
	}

	endpoint, err := resolveUpstreamEndpoint(task)
	require.NoError(t, err)
	assert.True(t, endpoint.FromChannel)
	assert.Equal(t, liveURL, endpoint.BaseURL, "live channel base URL wins")
	assert.Equal(t, "sk-live-key", endpoint.APIKey, "live channel key wins")
	// Round-two correction: a saved selection that no longer belongs to the
	// channel's current selling set must not be probed (M10/M11). old-model is
	// not in the channel's m1,m2, so the intersection is empty.
	assert.Empty(t, endpoint.Models,
		"models removed from the channel must not be monitored as valid sales")

	// After deletion, the stale encrypted snapshot must never be used.
	require.NoError(t, db.Delete(&model.Channel{}, 60).Error)
	endpoint, err = resolveUpstreamEndpoint(task)
	require.ErrorContains(t, err, "channel-backed monitor task")
	assert.Nil(t, endpoint)
}


// A saved monitor key slot is not authorization to keep using a key after
// the channel administrator disables it. The monitor must fail closed instead
// of probing through a credential that live relay traffic would no longer use.
func TestChannelEndpointRejectsDisabledMultiKeySlot(t *testing.T) {
	db := setupSyncTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Channel{}))
	baseURL := "https://api.example.com/v1"
	require.NoError(t, db.Create(&model.Channel{
		Id: 62, Name: "disabled-monitor-key", Type: constant.ChannelTypeOpenAI,
		Key: "sk-enabled\nsk-disabled", BaseURL: &baseURL, Models: "model-a",
		ChannelInfo: model.ChannelInfo{
			IsMultiKey: true, MultiKeySize: 2,
			MultiKeyStatusList: map[int]int{1: 2},
		},
	}).Error)

	endpoint, err := ChannelEndpoint(62, 1)
	require.ErrorContains(t, err, "key 1 is disabled")
	assert.Nil(t, endpoint)

	endpoint, err = ChannelEndpoint(62, 0)
	require.NoError(t, err)
	require.NotNil(t, endpoint)
	assert.Equal(t, "sk-enabled", endpoint.APIKey)
}

// Channel reconciliation must preserve the operator-selected key slot instead
// of silently moving paid probes to key zero after any channel edit.
func TestSyncChannelMonitorPreservesSelectedMultiKeySlot(t *testing.T) {
	setupSyncTestDB(t)
	channel := newSyncChannel(90, "multi-key", "default", "https://api.example.com", "model-a", "")
	channel.Keys = []string{"sk-key-zero", "sk-key-one"}
	_, err := SyncChannelMonitor(channel)
	require.NoError(t, err)

	task, err := model.GetUpstreamMonitorTaskByChannelID(90)
	require.NoError(t, err)
	require.NotNil(t, task)
	require.NoError(t, model.UpdateUpstreamMonitorTask(task, map[string]any{"channel_key_index": 1}))

	channel.Name = "multi-key-renamed"
	_, err = SyncChannelMonitor(channel)
	require.NoError(t, err)

	updated, err := model.GetUpstreamMonitorTaskByChannelID(90)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, 1, updated.ChannelKeyIndex)
	assert.Equal(t, UpstreamAPIKeyFingerprint("sk-key-one"), updated.APIKeyFingerprint)
	key, err := DecryptUpstreamAPIKey(updated.APIKeyEncrypted)
	require.NoError(t, err)
	assert.Equal(t, "sk-key-one", key)
}

// If the operator-selected slot disappears, reconciliation must stop the
// monitor rather than silently substituting a different upstream account.
func TestSyncChannelMonitorDisablesWhenSelectedKeySlotDisappears(t *testing.T) {
	setupSyncTestDB(t)
	channel := newSyncChannel(91, "multi-key-removed", "default", "https://api.example.com", "model-a", "")
	channel.Keys = []string{"sk-key-zero", "sk-key-one"}
	_, err := SyncChannelMonitor(channel)
	require.NoError(t, err)

	task, err := model.GetUpstreamMonitorTaskByChannelID(91)
	require.NoError(t, err)
	require.NotNil(t, task)
	require.NoError(t, model.UpdateUpstreamMonitorTask(task, map[string]any{
		"channel_key_index": 1, "enabled": true,
	}))

	channel.Keys = []string{"sk-key-zero"}
	action, err := SyncChannelMonitor(channel)
	require.NoError(t, err)
	assert.Equal(t, "disabled", action)

	updated, err := model.GetUpstreamMonitorTaskByChannelID(91)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, 1, updated.ChannelKeyIndex, "do not silently rewrite the operator's selected slot")
	assert.False(t, updated.Enabled)
}
