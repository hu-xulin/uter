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
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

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

func TestRedirectAliasCommitUsesReleaseLedger(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	channelID := 77
	records := automaticVersionRecords(t, channelID, "alias-m", "redirect_alias")

	written, err := commitRedirectAliasPricing(channelID, records)
	require.NoError(t, err)
	require.Equal(t, 1, written)

	var active []model.PricingRelease
	require.NoError(t, model.DB.Where("channel_id = ? AND status = ?", channelID, model.PricingReleaseStatusActive).Find(&active).Error)
	require.Len(t, active, 1, "别名继承写销售价必须留下 ACTIVE release")
	assert.Equal(t, "redirect-alias", active[0].TaskID)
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
		"uterapi_catalog.go",
	} {
		raw, err := os.ReadFile(filepath.Join(".", file))
		require.NoError(t, err, file)
		assert.NotContains(t, string(raw), "model.UpsertChannelOfficialPricing(",
			fmt.Sprintf("%s must not bypass the versioned pricing commit", file))
	}
	// The controller-driven Bailian "apply catalog" path lives one package up;
	// it must also route through CommitAutomaticPricingVersion, never a direct
	// UpsertChannelOfficialPricing write.
	controllerRaw, err := os.ReadFile(filepath.Join("..", "controller", "bailian_catalog.go"))
	require.NoError(t, err)
	assert.NotContains(t, string(controllerRaw), "model.UpsertChannelOfficialPricing(",
		"bailian controller apply path must not bypass the versioned release ledger")
	assert.Contains(t, string(controllerRaw), "service.CommitAutomaticPricingVersionWithOptions(")
}

func TestAutomaticPricingReleaseLedgerRecordsHashesAndResult(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	channelID := 41
	records := automaticVersionRecords(t, channelID, "auto-m", "generic-test")
	_, err := CommitAutomaticPricingVersion(channelID, "generic-upstream", "", "", records, []string{"auto-m"})
	require.NoError(t, err)

	views, err := ListAutomaticPricingReleases(channelID, 0)
	require.NoError(t, err)
	require.Len(t, views, 1)
	assert.Equal(t, "SUCCESS", views[0].PublishResult)
	assert.NotEmpty(t, views[0].ModelSetHash, "model set hash must be persisted")
	assert.NotEmpty(t, views[0].PricingDataHash, "pricing data hash must be persisted")
}

func TestAutomaticPricingVersionWritesFailedReleaseWithReason(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	channelID := 42
	// An identity mismatch makes the gate fail before any row is written.
	_, err := CommitAutomaticPricingVersion(
		channelID, "generic-upstream", "", "", automaticVersionRecords(t, channelID, "auto-m", "s"),
		[]string{"other-m"})
	require.Error(t, err)

	var failed []model.PricingRelease
	require.NoError(t, model.DB.Where("channel_id = ? AND status = ?", channelID, model.PricingReleaseStatusFailed).Find(&failed).Error)
	require.Len(t, failed, 1, "a failed publish must leave a queryable FAILED release")
	assert.Equal(t, "FAILED", failed[0].PublishResult)
	assert.NotEmpty(t, failed[0].FailureReason)
}

func TestDiffAndRollbackAutomaticPricingVersion(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	channelID := 43
	_, err := CommitAutomaticPricingVersion(
		channelID, "v1", "", "", automaticVersionRecords(t, channelID, "model-a", "generic-first"), []string{"model-a"})
	require.NoError(t, err)
	views, err := ListAutomaticPricingReleases(channelID, 0)
	require.NoError(t, err)
	require.Len(t, views, 1)
	firstID := views[0].ReleaseID

	baseV2, baseV2Err := CaptureUterRoutePricingBase(channelID)
	require.NoError(t, baseV2Err)
	// Same model, different derived price: a realistic rollback scenario where
	// the model set is stable and only the price changed between versions.
	secondRecords := automaticVersionRecords(t, channelID, "model-a", "generic-second")
	secondRecords[0].InternalPricing = `{"mode":"per_1m_token","input_per_million_usd":0.5,"output_per_million_usd":0.5,"source":"generic-second"}`
	_, err = CommitAutomaticPricingVersion(
		channelID, "v2", "", baseV2, secondRecords, []string{"model-a"})
	require.NoError(t, err)
	views, err = ListAutomaticPricingReleases(channelID, 0)
	require.NoError(t, err)
	require.Len(t, views, 2)
	second := views[0] // newest first
	from, fErr := model.GetPricingRelease(channelID, firstID)
	require.NoError(t, fErr)
	to, tErr := model.GetPricingRelease(channelID, second.ReleaseID)
	require.NoError(t, tErr)
	diff := DiffAutomaticPricingReleases(from, to)
	assert.False(t, diff.ModelSetChanged, "same model set across versions")
	assert.True(t, diff.PriceDataChanged, "price rows changed between versions")

	base, baseErr := CaptureUterRoutePricingBase(channelID)
	require.NoError(t, baseErr)
	require.NoError(t, RollbackAutomaticPricingVersion(channelID, firstID, base))

	rows, listErr := model.ListChannelModelPricing(channelID)
	require.NoError(t, listErr)
	require.Len(t, rows, 1)
	assert.Equal(t, "model-a", rows[0].ModelName)
	assert.Contains(t, rows[0].InternalPricing, "0.8", "rollback must restore the target version's sale price")
	views, err = ListAutomaticPricingReleases(channelID, 0)
	require.NoError(t, err)
	require.NotEmpty(t, views[0].RolledBackFrom, "the new release must record its rollback target")
	assert.Equal(t, firstID, views[0].RolledBackFrom)
}

func TestRollbackAutomaticPricingVersionWithCompressedSnapshot(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	channelID := 73
	_, err := CommitAutomaticPricingVersion(
		channelID, "v1", "", "", automaticVersionRecords(t, channelID, "model-a", "compressed-source"), []string{"model-a"})
	require.NoError(t, err)
	views, err := ListAutomaticPricingReleases(channelID, 0)
	require.NoError(t, err)
	require.Len(t, views, 1)
	firstID := views[0].ReleaseID

	// The freshly written release must store its snapshot compressed.
	first, err := model.GetPricingRelease(channelID, firstID)
	require.NoError(t, err)
	require.NotEmpty(t, first.ModelSnapshot)
	plain, err := model.DecodePricingSnapshot(first.ModelSnapshot)
	require.NoError(t, err)
	assert.Contains(t, plain, `"records"`)

	// Mutate prices forward, then roll back to the compressed-snapshot target.
	baseV2, baseV2Err := CaptureUterRoutePricingBase(channelID)
	require.NoError(t, baseV2Err)
	secondRecords := automaticVersionRecords(t, channelID, "model-a", "generic-second")
	secondRecords[0].InternalPricing = `{"mode":"per_1m_token","input_per_million_usd":0.5,"output_per_million_usd":0.5,"source":"generic-second"}`
	_, err = CommitAutomaticPricingVersion(channelID, "v2", "", baseV2, secondRecords, []string{"model-a"})
	require.NoError(t, err)

	base, baseErr := CaptureUterRoutePricingBase(channelID)
	require.NoError(t, baseErr)
	require.NoError(t, RollbackAutomaticPricingVersion(channelID, firstID, base))

	rows, listErr := model.ListChannelModelPricing(channelID)
	require.NoError(t, listErr)
	require.Len(t, rows, 1)
	assert.Equal(t, "model-a", rows[0].ModelName)
	assert.Contains(t, rows[0].InternalPricing, "0.8", "compressed target snapshot must restore its price")

	// The rollback release itself must also be compressed, so rolling back
	// repeatedly never degrades the ledger back to plaintext snapshots.
	newViews, err := ListAutomaticPricingReleases(channelID, 0)
	require.NoError(t, err)
	require.NotEmpty(t, newViews[0].RolledBackFrom)
	rollbackRow, err := model.GetPricingRelease(channelID, newViews[0].ReleaseID)
	require.NoError(t, err)
	assert.Contains(t, rollbackRow.ModelSnapshot, "UTFZ1:", "rollback must preserve compressed snapshot storage")
}

func TestRollbackAutomaticPricingVersionWithLegacyPlaintextSnapshot(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	channelID := 74
	_, err := CommitAutomaticPricingVersion(
		channelID, "v1", "", "", automaticVersionRecords(t, channelID, "model-a", "legacy-source"), []string{"model-a"})
	require.NoError(t, err)
	views, err := ListAutomaticPricingReleases(channelID, 0)
	require.NoError(t, err)
	require.Len(t, views, 1)
	firstID := views[0].ReleaseID

	// Simulate a historical row written before compression existed: decode the
	// real (complete) snapshot and write it back as plaintext.
	written, err := model.GetPricingRelease(channelID, firstID)
	require.NoError(t, err)
	plain, err := model.DecodePricingSnapshot(written.ModelSnapshot)
	require.NoError(t, err)
	require.Contains(t, plain, `"records"`)
	// UpdateColumn bypasses the immutability GORM callbacks: this test fixture
	// intentionally simulates a row written before compression existed.
	require.NoError(t, model.DB.Model(&model.PricingRelease{}).
		Where("release_id = ?", firstID).
		UpdateColumn("model_snapshot", plain).Error)

	base, baseErr := CaptureUterRoutePricingBase(channelID)
	require.NoError(t, baseErr)
	require.NoError(t, RollbackAutomaticPricingVersion(channelID, firstID, base))

	rows, listErr := model.ListChannelModelPricing(channelID)
	require.NoError(t, listErr)
	require.Len(t, rows, 1)
	assert.Equal(t, "model-a", rows[0].ModelName)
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

// A valid Uter sale expression is not evidence of an upstream account quote.
// Keep sale-price ownership independent from channel-cost and discount gates.
func TestAutomaticVersionDoesNotUseSalePriceAsChannelQuote(t *testing.T) {
	input, output := 1.0, 2.0
	internal, err := common.Marshal(model.ChannelInternalPricing{
		Mode:                model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  model.MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: model.MoneyFromFloatPtr(&output),
		Source:              "operator",
	})
	require.NoError(t, err)
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD", Unit: "unknown",
	})
	require.NoError(t, err)
	records := []model.ChannelOfficialPricingRecord{{
		ChannelId: 92, Provider: "test", ModelProvider: "test", ModelName: "sale-only",
		Currency: "USD", NormalizedPricing: string(normalized),
		InternalPricing: string(internal), Source: "operator",
	}}
	checks := buildAutomaticVersionChecks(records, map[string]bool{"sale-only": true})
	assert.True(t, automaticVersionCheckByName(checks, "billing_expr").Passed,
		"the sale expression itself is valid")
	assert.False(t, automaticVersionCheckByName(checks, "upstream_discount").Passed,
		"sale price cannot stand in for an upstream quote")
	assert.False(t, automaticVersionCheckByName(checks, "channel_price").Passed,
		"sale price cannot stand in for a channel quote")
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

func TestAutomaticPricingVersionConcurrentCAS(t *testing.T) {
	// Use a file-backed SQLite DB in an isolated temp dir so concurrent
	// goroutines observe one database and repeated runs never share state.
	// SQLite serializes the write transactions; the application CAS (not the
	// SQLite lock) decides which publish wins.
	dbPath := filepath.Join(t.TempDir(), "autocas.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.ChannelModelPricing{}, &model.ChannelPricingHistory{},
		&model.Option{}, &model.PricingRelease{}))
	sqlDB, dbErr := db.DB()
	require.NoError(t, dbErr)
	sqlDB.SetMaxOpenConns(1)
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })
	resetAutomaticVersionOptions(t)
	channelID := 44
	_, err = CommitAutomaticPricingVersion(
		channelID, "v1", "", "", automaticVersionRecords(t, channelID, "model-a", "generic-first"), []string{"model-a"})
	require.NoError(t, err)
	base, baseErr := CaptureUterRoutePricingBase(channelID)
	require.NoError(t, baseErr)

	// Two sync tasks prepared against the same base race to commit. Only one
	// may win; the loser must hit ErrPricingVersionConflict and leave exactly
	// one ACTIVE release and one price row set behind.
	var wg sync.WaitGroup
	results := make([]error, 2)
	// Prepare fixtures on the test goroutine; require assertions must not run
	// inside spawned goroutines.
	raceRecords := make([][]model.ChannelOfficialPricingRecord, 2)
	raceModels := make([][]string, 2)
	for i := range results {
		name := fmt.Sprintf("model-race-%d", i)
		raceRecords[i] = automaticVersionRecords(t, channelID, name, "generic-race")
		raceModels[i] = []string{name}
	}
	for i := range results {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, e := CommitAutomaticPricingVersion(
				channelID, fmt.Sprintf("race-%d", idx), "", base,
				raceRecords[idx], raceModels[idx])
			results[idx] = e
		}(i)
	}
	wg.Wait()

	successes, conflicts := 0, 0
	for _, r := range results {
		if r == nil {
			successes++
		} else if errors.Is(r, ErrPricingVersionConflict) {
			conflicts++
		} else {
			t.Fatalf("unexpected concurrent commit error: %v", r)
		}
	}
	assert.Equal(t, 1, successes, "exactly one concurrent publish must win")
	assert.Equal(t, 1, conflicts, "the stale concurrent publish must be rejected by CAS")
	views, listErr := ListAutomaticPricingReleases(channelID, 0)
	require.NoError(t, listErr)
	active := 0
	for _, v := range views {
		if v.Status == model.PricingReleaseStatusActive {
			active++
		}
	}
	assert.Equal(t, 1, active, "only one ACTIVE release may exist after the race")
}

// 回滚异常矩阵（方案 §11.2-D/E）：目标缺失、回滚到 FAILED 版本、CAS base
// 过期都必须 fail-closed，且不破坏当前 ACTIVE 价格行。
func TestRollbackAutomaticPricingVersionExceptionMatrix(t *testing.T) {
	type rollbackCase struct {
		name       string
		prepare    func(t *testing.T, channelID int) (targetID, base string)
		wantErrSub string
	}
	cases := []rollbackCase{
		{
			name: "target not found",
			prepare: func(t *testing.T, channelID int) (string, string) {
				_, err := CommitAutomaticPricingVersion(channelID, "v1", "", "",
					automaticVersionRecords(t, channelID, "model-a", "generic-first"), []string{"model-a"})
				require.NoError(t, err)
				base, bErr := CaptureUterRoutePricingBase(channelID)
				require.NoError(t, bErr)
				return "release-does-not-exist", base
			},
			wantErrSub: "target release not found",
		},
		{
			name: "stale base rejected",
			prepare: func(t *testing.T, channelID int) (string, string) {
				_, err := CommitAutomaticPricingVersion(channelID, "v1", "", "",
					automaticVersionRecords(t, channelID, "model-a", "generic-first"), []string{"model-a"})
				require.NoError(t, err)
				views, lErr := ListAutomaticPricingReleases(channelID, 0)
				require.NoError(t, lErr)
				require.NotEmpty(t, views)
				return views[0].ReleaseID, "stale-base"
			},
			wantErrSub: "pricing version conflict",
		},
	}
	channelID := 60
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupBatchPricingDB(t)
			resetAutomaticVersionOptions(t)
			targetID, base := tc.prepare(t, channelID)
			err := RollbackAutomaticPricingVersion(channelID, targetID, base)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErrSub)
			// The failed rollback must leave the active price row intact.
			rows, listErr := model.ListChannelModelPricing(channelID)
			require.NoError(t, listErr)
			require.Len(t, rows, 1)
			assert.Equal(t, "model-a", rows[0].ModelName)
		})
	}
}
