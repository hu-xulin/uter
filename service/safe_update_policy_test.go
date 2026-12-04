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
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestSafeUpdatePolicyDefaultIsConservative(t *testing.T) {
	policy := DefaultSafeUpdatePolicy()
	require.Equal(t, OfficialPriceStrategyStrict, policy.OfficialPriceStrategy)
	require.Equal(t, ChannelPriceStrategyAccount, policy.ChannelPriceStrategy)
	require.Equal(t, AutoUpdateStrategySafe, policy.AutoUpdateStrategy)
	require.Equal(t, "0", policy.MaxIncreaseRatio)
	require.Equal(t, "0", policy.MaxDecreaseRatio)
	require.True(t, policy.BlockIdentityMismatch)
	require.True(t, policy.BlockExpiredEvidence)
}

func TestSafeUpdatePolicySetValidation(t *testing.T) {
	previousDB, previousOptions := model.DB, common.OptionMap
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Option{}))
	model.DB = db
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { model.DB = previousDB; common.OptionMap = previousOptions })
	policy := DefaultSafeUpdatePolicy()
	require.NoError(t, SetSafeUpdatePolicy(policy))

	invalid := policy
	invalid.Version = ""
	require.Error(t, SetSafeUpdatePolicy(invalid))

	invalid = policy
	invalid.MaxIncreaseRatio = "not-a-number"
	require.Error(t, SetSafeUpdatePolicy(invalid))

	invalid = policy
	invalid.AutoUpdateStrategy = "aggressive"
	require.Error(t, SetSafeUpdatePolicy(invalid))

	valid := policy
	valid.Version = "safe-policy-v2"
	valid.MaxIncreaseRatio = "0.1"
	require.NoError(t, SetSafeUpdatePolicy(valid))
}

func TestEvaluateSafePublishMatrix(t *testing.T) {
	policy := DefaultSafeUpdatePolicy()
	policy.MaxIncreaseRatio = "0.5"
	policy.MaxDecreaseRatio = "0.5"

	cases := []struct {
		name        string
		changes     []model.PriceChange
		context     SafeGateContext
		wantAllowed bool
		wantCode    string
	}{
		{"no changes", nil, SafeGateContext{}, true, ""},
		{"identity mismatch", nil, SafeGateContext{IdentityMismatch: true}, false, SafeBlockIdentityMismatch},
		{"channel account mismatch", nil, SafeGateContext{ChannelAccountMismatch: true}, false, SafeBlockChannelAccount},
		{"config drift", nil, SafeGateContext{ConfigDrift: true}, false, SafeBlockConfigDrift},
		{"review required", nil, SafeGateContext{HasPendingReview: true}, false, SafeBlockReviewRequired},
		{"fx missing", nil, SafeGateContext{ExchangeRateMissing: true}, false, SafeBlockExchangeRateMissing},
		{"fx expired", nil, SafeGateContext{ExchangeRateExpired: true}, false, SafeBlockExchangeRateMissing},
		{"rule conflict", nil, SafeGateContext{PricingRuleConflict: true}, false, SafeBlockRuleConflict},
		{"dimension added", []model.PriceChange{{ChangeType: model.ChangeDimensionAdded}}, SafeGateContext{}, false, SafeBlockDimensionChange},
		{"currency changed", []model.PriceChange{{ChangeType: model.ChangeCurrencyChanged}}, SafeGateContext{}, false, SafeBlockCurrencyChange},
		{"source changed", []model.PriceChange{{ChangeType: model.ChangeSourceChanged}}, SafeGateContext{}, false, SafeBlockSourceChange},
		{"expired evidence", []model.PriceChange{{ChangeType: model.ChangeEvidenceExpired}}, SafeGateContext{}, false, SafeBlockExpiredEvidence},
		{"increase within threshold", []model.PriceChange{{ChangeType: model.ChangePriceIncreased, ChangeRatio: "0.2"}}, SafeGateContext{}, true, ""},
		{"increase above threshold", []model.PriceChange{{ChangeType: model.ChangePriceIncreased, ChangeRatio: "0.6"}}, SafeGateContext{}, false, SafeBlockChangeAboveThreshold},
		{"decrease above threshold", []model.PriceChange{{ChangeType: model.ChangePriceDecreased, ChangeRatio: "-0.6"}}, SafeGateContext{}, false, SafeBlockChangeAboveThreshold},
		{"missing ratio fail closed", []model.PriceChange{{ChangeType: model.ChangePriceIncreased}}, SafeGateContext{}, false, SafeBlockChangeAboveThreshold},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			decision := EvaluateSafePublish(policy, tt.changes, tt.context)
			require.Equal(t, tt.wantAllowed, decision.Allowed)
			if tt.wantCode != "" {
				require.Contains(t, decision.ReasonCodes, tt.wantCode)
			} else {
				require.Empty(t, decision.ReasonCodes)
			}
		})
	}
}

func TestEvaluateSafePublishNEEDSREVIEWNeverAutoAllowed(t *testing.T) {
	policy := DefaultSafeUpdatePolicy()
	// 即使阈值放到很大，NEEDS_REVIEW 也必须阻断。
	policy.MaxIncreaseRatio = "1000"
	decision := EvaluateSafePublish(policy, nil, SafeGateContext{HasPendingReview: true})
	require.False(t, decision.Allowed)
	require.Contains(t, decision.ReasonCodes, SafeBlockReviewRequired)
}

func TestSafePublishDecisionDeduplicatesReasonCodes(t *testing.T) {
	policy := DefaultSafeUpdatePolicy()
	changes := []model.PriceChange{
		{ChangeType: model.ChangeDimensionAdded},
		{ChangeType: model.ChangeDimensionRemoved},
		{ChangeType: model.ChangeUnitChanged},
	}
	decision := EvaluateSafePublish(policy, changes, SafeGateContext{})
	require.False(t, decision.Allowed)
	require.Len(t, decision.ReasonCodes, 1)
	require.Equal(t, SafeBlockDimensionChange, decision.ReasonCodes[0])
}
