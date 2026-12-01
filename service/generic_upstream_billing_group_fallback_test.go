package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// setSubscriptionCredentialSlotsForTest seeds the authoritative upstream
// billing-group source: System Settings -> Channels -> Uter.api slots.
func setSubscriptionCredentialSlotsForTest(t *testing.T, slots []map[string]string, keysBySlot map[string]string) {
	t.Helper()
	encoded, err := common.Marshal(slots)
	require.NoError(t, err)
	common.OptionMap[ChannelProviderCredentialSlotsOptionKey(ChannelProviderSubscriptionPrefix)] = string(encoded)
	for slotID, keys := range keysBySlot {
		optionKey, valid := ChannelProviderSlotAPIKeyOption(ChannelProviderSubscriptionPrefix, slotID)
		require.True(t, valid)
		common.OptionMap[optionKey] = keys
	}
}

// Regression: legacy type-64 channels were created before the create path
// started persisting GenericUpstreamBillingGroups. Their key still belongs to a
// saved credential slot, whose group is the authoritative upstream billing
// group. Reading must fall back to that slot so "run now", scheduled sync and
// model discovery do not fail closed on missing derived state.
func TestGetGenericUpstreamBillingGroupFallsBackToCredentialSlot(t *testing.T) {
	db := setupUterAPIFixDB(t)
	base := "https://xxapi.ai"
	channel := &model.Channel{
		Type: constant.ChannelTypeUterAPI, Name: "Claude-Pro", BaseURL: &base,
		Key: "sk-pro-key", Models: "claude-opus-5-5", Group: "default", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)

	setSubscriptionCredentialSlotsForTest(t,
		[]map[string]string{{"id": "slot-pro", "group": "Claude-福利", "mode": "single", "strategy": "random"}},
		map[string]string{"slot-pro": "sk-pro-key"},
	)

	assert.Empty(t, common.GetOption(GenericUpstreamBillingGroupKey), "test must start without derived option state")
	assert.Equal(t, "Claude-福利", GetGenericUpstreamBillingGroup(channel.Id))
}

// The explicitly persisted option remains authoritative when present.
func TestGetGenericUpstreamBillingGroupOptionTakesPrecedence(t *testing.T) {
	db := setupUterAPIFixDB(t)
	base := "https://xxapi.ai"
	channel := &model.Channel{
		Type: constant.ChannelTypeUterAPI, Name: "Claude-Basic", BaseURL: &base,
		Key: "sk-basic-key", Models: "claude-haiku-5-5", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)

	setSubscriptionCredentialSlotsForTest(t,
		[]map[string]string{{"id": "slot-basic", "group": "Claude-kiro", "mode": "single"}},
		map[string]string{"slot-basic": "sk-basic-key"},
	)
	require.NoError(t, SetGenericUpstreamBillingGroup(channel.Id, "Claude-稳定"))

	assert.Equal(t, "Claude-稳定", GetGenericUpstreamBillingGroup(channel.Id))
}

// No option and no matching slot must stay empty: discovery still fails closed.
func TestGetGenericUpstreamBillingGroupFailsClosedWithoutMatchingSlot(t *testing.T) {
	db := setupUterAPIFixDB(t)
	base := "https://xxapi.ai"
	channel := &model.Channel{
		Type: constant.ChannelTypeUterAPI, Name: "orphan", BaseURL: &base,
		Key: "sk-not-in-slots", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)

	setSubscriptionCredentialSlotsForTest(t,
		[]map[string]string{{"id": "slot-other", "group": "Claude-kiro", "mode": "single"}},
		map[string]string{"slot-other": "sk-other-key"},
	)

	assert.Empty(t, GetGenericUpstreamBillingGroup(channel.Id))
}

// Keys from two different groups on one channel are ambiguous: fail closed.
func TestGetGenericUpstreamBillingGroupFailsClosedOnCrossSlotConflict(t *testing.T) {
	db := setupUterAPIFixDB(t)
	base := "https://xxapi.ai"
	channel := &model.Channel{
		Type: constant.ChannelTypeUterAPI, Name: "conflict", BaseURL: &base,
		Key: "sk-a\nsk-b", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)

	setSubscriptionCredentialSlotsForTest(t,
		[]map[string]string{
			{"id": "slot-a", "group": "Claude-kiro", "mode": "single"},
			{"id": "slot-b", "group": "Claude-稳定", "mode": "single"},
		},
		map[string]string{"slot-a": "sk-a", "slot-b": "sk-b"},
	)

	assert.Empty(t, GetGenericUpstreamBillingGroup(channel.Id))
}

// Non-Uter.api channels must not inherit a Uter.api slot group by key overlap.
func TestGetGenericUpstreamBillingGroupIgnoresNonUterAPIChannel(t *testing.T) {
	db := setupUterAPIFixDB(t)
	base := "https://generic.example.com"
	channel := &model.Channel{
		Type: constant.ChannelTypeOpenAI, Name: "generic", BaseURL: &base,
		Key: "sk-a", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)

	setSubscriptionCredentialSlotsForTest(t,
		[]map[string]string{{"id": "slot-a", "group": "Claude-kiro", "mode": "single"}},
		map[string]string{"slot-a": "sk-a"},
	)

	assert.Empty(t, GetGenericUpstreamBillingGroup(channel.Id))
}
