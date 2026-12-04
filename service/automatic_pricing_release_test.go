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
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func automaticVersionRecords(t *testing.T, channelID int, modelName, source string) []model.ChannelOfficialPricingRecord {
	t.Helper()
	tier := model.ChannelPricingTier{
		RangeName:          "base",
		Unit:               "per_1m_token",
		InputPerMillionUSD: model.MoneyFromFloatPtr(automaticFloatPtr(1)),
	}
	view := model.ChannelOfficialPricing{
		Currency:           "USD",
		NormalizedCurrency: "USD",
		Unit:               "per_1m_token",
		Tiers:              []model.ChannelPricingTier{tier},
		ChannelPrice:       &tier,
		ChannelPriceTiers:  []model.ChannelPricingTier{tier},
	}
	normalized, err := common.Marshal(view)
	require.NoError(t, err)
	internal, err := common.Marshal(model.ChannelInternalPricing{
		Mode:                "per_1m_token",
		InputUSDPerMillion:  model.MoneyFromFloatPtr(automaticFloatPtr(0.8)),
		OutputUSDPerMillion: model.MoneyFromFloatPtr(automaticFloatPtr(0.8)),
		Source:              source,
	})
	require.NoError(t, err)
	return []model.ChannelOfficialPricingRecord{{
		ChannelId:         channelID,
		Provider:          "generic",
		ModelProvider:     "generic",
		ModelName:         modelName,
		Currency:          "USD",
		NormalizedPricing: string(normalized),
		InternalPricing:   string(internal),
		Source:            source,
		FetchedAt:         1,
	}}
}

func automaticFloatPtr(v float64) *float64 { return &v }

func resetAutomaticVersionOptions(t *testing.T) {
	t.Helper()
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
}

func TestAutomaticPricingVersionActivatesWithReleaseLedger(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	channelID := 31
	records := automaticVersionRecords(t, channelID, "auto-m", "generic-test")

	written, err := CommitAutomaticPricingVersion(
		channelID, "generic-upstream", "", "", records, []string{"auto-m"})
	require.NoError(t, err)
	require.Equal(t, 1, written)

	state := LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	assert.Equal(t, PricingVersionStateActive, state.Status)
	var releases []model.PricingRelease
	require.NoError(t, model.DB.Where("channel_id = ? AND status = ?", channelID, model.PricingReleaseStatusActive).Find(&releases).Error)
	require.Len(t, releases, 1)
	assert.Equal(t, "generic-upstream", releases[0].TaskID)
	rows, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "auto-m", rows[0].ModelName)
}

func TestAutomaticPricingVersionRejectsUnverifiedIdentity(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	channelID := 32
	records := automaticVersionRecords(t, channelID, "auto-m", "generic-test")

	_, err := CommitAutomaticPricingVersion(
		channelID, "generic-upstream", "", "", records, []string{"other-m"})
	require.Error(t, err)
	rows, listErr := model.ListChannelModelPricing(channelID)
	require.NoError(t, listErr)
	assert.Empty(t, rows, "an unverified identity must not publish any price row")
}

func TestAutomaticPricingVersionRejectsStaleBaseWithoutOverwrite(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	channelID := 33
	_, err := CommitAutomaticPricingVersion(
		channelID, "generic-upstream", "", "", automaticVersionRecords(t, channelID, "model-a", "first"), []string{"model-a"})
	require.NoError(t, err)

	_, err = CommitAutomaticPricingVersion(
		channelID, "generic-upstream", "", "stale-base", automaticVersionRecords(t, channelID, "model-b", "second"), []string{"model-b"})
	require.ErrorIs(t, err, ErrPricingVersionConflict)

	rows, listErr := model.ListChannelModelPricing(channelID)
	require.NoError(t, listErr)
	require.Len(t, rows, 1)
	assert.Equal(t, "model-a", rows[0].ModelName, "a stale task must leave the active version untouched")
}

func TestAutomaticSyncWritersUseVersionedCommit(t *testing.T) {
	for _, file := range []string{
		"generic_upstream_pricing.go",
		"bailian_upstream_task.go",
	} {
		raw, err := os.ReadFile(filepath.Join(".", file))
		require.NoError(t, err, file)
		assert.NotContains(t, string(raw), "model.UpsertChannelOfficialPricing(",
			fmt.Sprintf("%s must not bypass the versioned pricing commit", file))
	}
}

func automaticVersionCheckByName(checks []PricingVersionCheck, name string) PricingVersionCheck {
	for _, check := range checks {
		if check.Name == name {
			return check
		}
	}
	return PricingVersionCheck{Name: name, Passed: false}
}

// The release gate must accept every legitimate price-contract shape. An
// upstream expression is a channel quote and a ratio-only row is a reference;
// neither may be promoted into official Tiers just to satisfy a gate.
func TestAutomaticVersionChecksAcceptPriceContractForms(t *testing.T) {
	input, output := 1.0, 2.0
	tier := model.ChannelPricingTier{
		RangeName: "base", Unit: "per_1m_token",
		InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
	}
	flatInternal, err := common.Marshal(model.ChannelInternalPricing{
		Mode:                model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  model.MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: model.MoneyFromFloatPtr(&output),
		Source:              "test",
	})
	require.NoError(t, err)
	exprInternal, err := common.Marshal(model.ChannelInternalPricing{
		Mode:        model.ChannelPricingModeTieredExpr,
		BillingExpr: `tier("base", p * 1 + c * 2)`,
		Source:      "test",
	})
	require.NoError(t, err)

	cases := []struct {
		name       string
		view       model.ChannelOfficialPricing
		internal   string
		wantPassed bool
	}{
		{
			name: "官方绝对价",
			view: model.ChannelOfficialPricing{
				Currency: "USD", Unit: "per_1m_token",
				Tiers: []model.ChannelPricingTier{tier}, ChannelPrice: &tier,
			},
			internal:   string(flatInternal),
			wantPassed: true,
		},
		{
			name: "上游表达式报价",
			view: model.ChannelOfficialPricing{
				Currency: "USD", Unit: "expression",
				BillingExpr:      `tier("base", p * 1 + c * 2)`,
				ExpressionStatus: UpstreamExpressionExecutable,
				ChannelPrice:     &tier,
			},
			internal:   string(exprInternal),
			wantPassed: true,
		},
		{
			name: "倍率参考价待审核",
			view: model.ChannelOfficialPricing{
				Currency: "USD", Unit: "per_1m_token",
				RatioBasis: &model.ChannelRatioBasis{
					RawRatio: 1, BasisUSDPerMillion: model.MoneyFromFloat(2),
				},
				NeedsReview: true, ReviewReasons: []string{"DERIVED_FROM_RATIOS"},
			},
			wantPassed: true,
		},
		{
			name:       "无可解析价格合同",
			view:       model.ChannelOfficialPricing{Currency: "USD", Unit: "unknown"},
			wantPassed: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			normalized, err := common.Marshal(tc.view)
			require.NoError(t, err)
			records := []model.ChannelOfficialPricingRecord{{
				ChannelId: 90, Provider: "test", ModelProvider: "test", ModelName: "m-contract",
				Currency: "USD", NormalizedPricing: string(normalized),
				InternalPricing: tc.internal, Source: "test", FetchedAt: 1,
			}}
			checks := buildAutomaticVersionChecks(records, map[string]bool{"m-contract": true})
			for _, name := range []string{"official_price", "upstream_discount", "channel_price"} {
				assert.Equal(t, tc.wantPassed, automaticVersionCheckByName(checks, name).Passed, name)
			}
		})
	}
}

func TestAutomaticVersionValidatesPreparedPurchaseContract(t *testing.T) {
	records := automaticVersionRecords(t, 91, "m-cost", "test")
	valid, err := common.Marshal(model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode:        model.ChannelPricingModeTieredExpr,
			BillingExpr: `tier("base", p * 2)`,
			Source:      "newapi-compatible:/api/pricing#group=test",
		},
		Source: "newapi-compatible:/api/pricing#group=test",
	})
	require.NoError(t, err)
	records[0].PurchasePricing = string(valid)
	validChecks := buildAutomaticVersionChecks(records, map[string]bool{"m-cost": true})
	assert.True(t, automaticVersionCheckByName(validChecks, "billing_expr").Passed)

	invalid, err := common.Marshal(model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode:        model.ChannelPricingModeTieredExpr,
			BillingExpr: "not valid (",
			Source:      "newapi-compatible:/api/pricing#group=test",
		},
		Source: "newapi-compatible:/api/pricing#group=test",
	})
	require.NoError(t, err)
	records[0].PurchasePricing = string(invalid)
	invalidChecks := buildAutomaticVersionChecks(records, map[string]bool{"m-cost": true})
	assert.False(t, automaticVersionCheckByName(invalidChecks, "billing_expr").Passed)
}
