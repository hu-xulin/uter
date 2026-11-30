package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func setupBailianStatusTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Option{}))
	previousDB := model.DB
	model.DB = db
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() {
		model.DB = previousDB
		common.OptionMap = previousOptions
	})
}

// TestDeriveBailianSyncStateStepCombinations covers every combination the
// console relies on: all success, key-step failure, price-only failure,
// partial success, running, pending and auth classification.
func TestDeriveBailianSyncStateStepCombinations(t *testing.T) {
	step := func(state, message string) BailianSyncStep {
		return BailianSyncStep{Status: state, Message: message}
	}
	cases := []struct {
		name       string
		steps      map[string]BailianSyncStep
		wantState  string
		wantFailed string
	}{
		{
			name:      "no steps is pending",
			steps:     map[string]BailianSyncStep{},
			wantState: BailianSyncStatePending,
		},
		{
			name: "all five steps success",
			steps: map[string]BailianSyncStep{
				"discover_models": step("ok", ""), "fetch_catalog": step("ok", ""),
				"apply_metadata": step("ok", ""), "apply_prices": step("ok", ""),
				"pricing_refresh": step("ok", ""),
			},
			wantState: BailianSyncStateSuccess,
		},
		{
			name: "fetch failed while discovery succeeded is hard failure",
			steps: map[string]BailianSyncStep{
				"discover_models": step("ok", ""), "fetch_catalog": step("failed", "HTTP 401 unauthorized"),
			},
			wantState: BailianSyncStateFailed, wantFailed: "fetch_catalog",
		},
		{
			name: "models succeeded but prices failed is partial success",
			steps: map[string]BailianSyncStep{
				"discover_models": step("ok", ""), "fetch_catalog": step("ok", ""),
				"apply_metadata": step("ok", ""), "apply_prices": step("failed", "price write failed"),
			},
			wantState: BailianSyncStatePartialSuccess, wantFailed: "apply_prices",
		},
		{
			name: "metadata succeeded but prices failed is partial success",
			steps: map[string]BailianSyncStep{
				"fetch_catalog":  step("ok", ""),
				"apply_metadata": step("ok", ""), "apply_prices": step("failed", "price write failed"),
			},
			wantState: BailianSyncStatePartialSuccess, wantFailed: "apply_prices",
		},
		{
			name: "all steps failed is failed",
			steps: map[string]BailianSyncStep{
				"fetch_catalog": step("failed", "down"), "apply_metadata": step("failed", "down"),
				"apply_prices": step("failed", "down"),
			},
			wantState: BailianSyncStateFailed, wantFailed: "fetch_catalog",
		},
		{
			name: "running step wins over failures",
			steps: map[string]BailianSyncStep{
				"fetch_catalog": step("ok", ""), "apply_prices": step("running", ""),
			},
			wantState: BailianSyncStateRunning,
		},
		{
			name:      "pricing refresh only success",
			steps:     map[string]BailianSyncStep{"pricing_refresh": step("ok", "")},
			wantState: BailianSyncStateSuccess,
		},
		{
			name:      "pricing refresh only failure",
			steps:     map[string]BailianSyncStep{"pricing_refresh": step("failed", "rule missing")},
			wantState: BailianSyncStateFailed, wantFailed: "pricing_refresh",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state, failed, reason := DeriveBailianSyncState(tc.steps)
			assert.Equal(t, tc.wantState, state)
			assert.Equal(t, tc.wantFailed, failed)
			if tc.wantFailed != "" {
				assert.NotEmpty(t, reason, "a failed step must carry a reason")
			}
		})
	}
}

func TestBailianSyncStatusIsChannelScoped(t *testing.T) {
	setupBailianStatusTestDB(t)

	require.NoError(t, UpdateBailianSyncStatus(11, func(status *BailianSyncStatus) {
		status.Steps["fetch_catalog"] = BailianSyncStep{Status: "failed", Message: "channel 11 failed"}
	}))
	require.NoError(t, UpdateBailianSyncStatus(22, func(status *BailianSyncStatus) {
		status.Steps["fetch_catalog"] = BailianSyncStep{Status: "ok"}
		status.Steps["apply_metadata"] = BailianSyncStep{Status: "ok"}
		status.Steps["apply_prices"] = BailianSyncStep{Status: "ok"}
	}))

	failed := LoadBailianSyncStatusForChannel(11)
	require.NotNil(t, failed)
	assert.Equal(t, BailianSyncStateFailed, failed.State)
	assert.Equal(t, "channel 11 failed", failed.FailureReason)

	succeeded := LoadBailianSyncStatusForChannel(22)
	require.NotNil(t, succeeded)
	assert.Equal(t, BailianSyncStateSuccess, succeeded.State)
	assert.Equal(t, 11, failed.ChannelID)
	assert.Equal(t, 22, succeeded.ChannelID)

	// A legacy global row from a different channel must never be used as a
	// fallback when the channel-scoped row exists.
	require.NoError(t, SaveBailianSyncStatus(&BailianSyncStatus{
		ChannelID: 33, State: BailianSyncStateSuccess,
		Steps: map[string]BailianSyncStep{"fetch_catalog": {Status: "ok"}},
	}))
	stillFailed := LoadBailianSyncStatusForChannel(11)
	require.NotNil(t, stillFailed)
	assert.Equal(t, BailianSyncStateFailed, stillFailed.State, "channel 33's global row must not overwrite channel 11")
	assert.Nil(t, LoadBailianSyncStatusForChannel(99), "a channel with no scoped row must not inherit another channel's state")
}

func TestBailianSyncAuthFailureClassification(t *testing.T) {
	for _, message := range []string{
		"HTTP 401 Unauthorized", "invalid api key", "InvalidApiKey",
		"no enabled API key", "Forbidden", "SignatureDoesNotMatch",
	} {
		assert.True(t, bailianSyncAuthFailure(message), message)
	}
	for _, message := range []string{"", "catalog incomplete", "timeout", "HTTP 500"} {
		assert.False(t, bailianSyncAuthFailure(message), message)
	}
}

func TestFinishedAtOnlyForTerminalState(t *testing.T) {
	setupBailianStatusTestDB(t)

	require.NoError(t, UpdateBailianSyncStatus(44, func(status *BailianSyncStatus) {
		status.Steps["fetch_catalog"] = BailianSyncStep{Status: "running"}
	}))
	running := LoadBailianSyncStatusForChannel(44)
	require.NotNil(t, running)
	assert.Equal(t, BailianSyncStateRunning, running.State)
	assert.True(t, running.FinishedAt.IsZero(), "a running sync must not report finished_at")

	require.NoError(t, UpdateBailianSyncStatus(44, func(status *BailianSyncStatus) {
		status.Steps["fetch_catalog"] = BailianSyncStep{Status: "ok"}
	}))
	done := LoadBailianSyncStatusForChannel(44)
	require.NotNil(t, done)
	assert.Equal(t, BailianSyncStateSuccess, done.State)
	assert.False(t, done.FinishedAt.IsZero())
}
