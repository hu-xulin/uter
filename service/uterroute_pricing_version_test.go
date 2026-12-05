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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

func round2PassingVersionChecks() []PricingVersionCheck {
	checks := make([]PricingVersionCheck, 0)
	for _, name := range strings.Split(pricingVersionRequiredKeys, ",") {
		checks = append(checks, PricingVersionCheck{Name: name, Passed: true})
	}
	return checks
}

func round2VersionRecords(t *testing.T, channelID int, modelName, source string) []model.ChannelOfficialPricingRecord {
	t.Helper()
	return []model.ChannelOfficialPricingRecord{{
		ChannelId: channelID, Provider: "uterroute", ModelProvider: "uterroute",
		ModelName: modelName, Currency: "USD",
		NormalizedPricing: `{"currency":"USD","unit":"per_1m_token"}`,
		InternalPricing:   fmt.Sprintf(`{"mode":"per_1m_token","input_usd_per_million":1,"source":%q}`, source),
		Source:            source, FetchedAt: 1,
	}}
}

// R2-03a: a version that fails validation must never become active, and the
// previously active rows must remain billable.
func TestRound2PricingVersionRejectsInvalidCandidate(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
	channelID := 1
	_, err := model.UpsertChannelOfficialPricing(round2VersionRecords(t, channelID, "m-a", "uterroute"))
	require.NoError(t, err)
	before, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, before, 1)

	candidate := &PricingVersionCandidate{
		ChannelID: channelID,
		Version:   "v2-bad",
		Records:   round2VersionRecords(t, channelID, "m-a", "uterroute"),
		Checks:    []PricingVersionCheck{{Name: "billing_expr", Passed: false, Reason: "compile_failed"}},
	}

	err = ActivatePricingVersion(candidate)

	require.Error(t, err)
	after, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, after, 1)
	assert.Equal(t, before[0].InternalPricing, after[0].InternalPricing,
		"a failed candidate must not overwrite the active version")
	state := LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	assert.Equal(t, PricingVersionStateFailed, state.Status)
}

// R2-03b: a fully validated candidate activates atomically and records the
// active version. Re-activating the same version is idempotent.
func TestRound2PricingVersionActivatesAndIsIdempotent(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
	channelID := 2

	candidate := &PricingVersionCandidate{
		ChannelID: channelID,
		Version:   "v3",
		Records:   round2VersionRecords(t, channelID, "m-b", "uterroute"),
		Checks:    round2PassingVersionChecks(),
	}
	require.NoError(t, ActivatePricingVersion(candidate))
	require.NoError(t, ActivatePricingVersion(candidate))

	state := LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	assert.Equal(t, PricingVersionStateActive, state.Status)
	assert.Equal(t, "v3", state.ActiveVersion)
	rows, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.NotEmpty(t, rows[0].PricingVersion,
		"an activated price row must carry a generated version")
}

// R2-03c: an incomplete candidate (missing required check categories) is
// rejected before activation.
func TestRound2PricingVersionRequiresCompleteChecks(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })

	candidate := &PricingVersionCandidate{
		ChannelID: 3,
		Version:   "v4",
		Records:   round2VersionRecords(t, 3, "m-c", "uterroute"),
		Checks:    []PricingVersionCheck{{Name: "official_price", Passed: true}},
	}
	err := ActivatePricingVersion(candidate)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "incomplete")
}

// R2-03d: a candidate prepared against an older base version must be rejected
// when a newer version has since been activated. This is the stale-sync
// overwrite guard: an old task returning late cannot clobber a newer price
// version. CAS is opt-in via BaseVersion so legacy callers stay compatible.
func TestRound2PricingVersionRejectsStaleBaseVersion(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
	channelID := 7

	// First activation establishes v2 as active (base is empty = fresh channel).
	first := &PricingVersionCandidate{
		ChannelID: channelID,
		Version:   "v2",
		Records:   round2VersionRecords(t, channelID, "m-stale", "new"),
		Checks:    round2PassingVersionChecks(),
	}
	require.NoError(t, ActivatePricingVersion(first))

	// A stale candidate prepared when v1 was active returns late. Its base no
	// longer matches the current active version (v2), so it must be refused.
	stale := &PricingVersionCandidate{
		ChannelID:   channelID,
		Version:     "v3",
		BaseVersion: "v1",
		Records:     round2VersionRecords(t, channelID, "m-stale", "stale"),
		Checks:      round2PassingVersionChecks(),
	}
	err := ActivatePricingVersion(stale)
	require.Error(t, err)

	state := LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	assert.Equal(t, "v2", state.ActiveVersion, "stale task must not advance the active version")

	rows, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Contains(t, rows[0].InternalPricing, `"new"`,
		"stale task must not overwrite the newer price row")
}

// A stale in-memory pricing version must not become the CAS base after the
// service switches to a fresh database (as controller tests and recovery paths
// do). The durable active version is the only valid source of truth.
func TestCommitPricingVersionUsesDurableBaseNotOptionCache(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{
		pricingVersionStateKey(9): stateString(PricingVersionState{
			ChannelID:     9,
			Status:        PricingVersionStateActive,
			ActiveVersion: "hidden-v1",
			UpdatedAt:     1,
		}),
	}
	t.Cleanup(func() { common.OptionMap = previous })

	channelID := 9
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}))
	channel := &model.Channel{
		Id: channelID, Type: constant.ChannelTypeUterRoute,
		Key: "test-key", Models: "m-durable",
	}
	require.NoError(t, model.DB.Create(channel).Error)
	expectedIdentity := model.ChannelConfigFingerprint(channel)
	input := model.MoneyFromFloat(1)
	tier := model.ChannelPricingTier{
		RangeName:          "Default",
		Unit:               "per_1m_token",
		InputPerMillionUSD: &input,
	}
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency:           "USD",
		NormalizedCurrency: "USD",
		Unit:               "per_1m_token",
		Tiers:              []model.ChannelPricingTier{tier},
		ChannelPrice:       &tier,
		Source:             "uterroute",
	})
	require.NoError(t, err)
	output := model.MoneyFromFloat(2)
	internal, err := common.Marshal(model.ChannelInternalPricing{
		Mode:                model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  &input,
		OutputUSDPerMillion: &output,
		Source:              "uterroute",
	})
	require.NoError(t, err)
	records := round2VersionRecords(t, channelID, "m-durable", "uterroute")
	records[0].NormalizedPricing = string(normalized)
	records[0].InternalPricing = string(internal)
	snapshot := &UpstreamSnapshot{
		ProviderID:     "uterroute",
		PricingVersion: "flow-v1",
		SourceEndpoint: "http://127.0.0.1/api/pricing",
		Models: []UpstreamModelRecord{{
			ProviderID:      "uterroute",
			UpstreamModelID: "m-durable",
			ModelName:       "m-durable",
		}},
	}

	require.NoError(t, CommitUterRoutePricingVersionWithIdentity(
		channelID, snapshot, records, "", nil, expectedIdentity,
	))
	durable, err := durableActiveVersion(model.DB, channelID)
	require.NoError(t, err)
	assert.Equal(t, "flow-v1", durable, "fresh database must commit against an empty durable base")
}

// R2-02-root: an empty BaseVersion is NOT a wildcard that skips compare-and-swap.
// A late task that prepared with "no active version" (base="") must be rejected
// once a version has since been committed, otherwise it silently overwrites the
// active version and its price rows. This is the slow-task-overwrites-fast-task
// root cause regardless of which read path captured the base.
func TestRound2PricingVersionEmptyBaseStillCAS(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
	channelID := 21

	first := &PricingVersionCandidate{
		ChannelID: channelID,
		Version:   "v2",
		Records:   round2VersionRecords(t, channelID, "m-cas", "new"),
		Checks:    round2PassingVersionChecks(),
	}
	require.NoError(t, ActivatePricingVersion(first))

	// A late task that believed the channel had no version (base="") tries to
	// commit a different version. It must be refused by the same durable CAS.
	late := &PricingVersionCandidate{
		ChannelID:   channelID,
		Version:     "v3",
		BaseVersion: "",
		Records:     round2VersionRecords(t, channelID, "m-cas", "stale"),
		Checks:      round2PassingVersionChecks(),
	}
	err := ActivatePricingVersion(late)
	require.ErrorIs(t, err, ErrPricingVersionConflict,
		"an empty base must not bypass the CAS when a version already exists")

	state := LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	assert.Equal(t, "v2", state.ActiveVersion,
		"the late task must not advance the active version")
	rows, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Contains(t, rows[0].InternalPricing, `"new"`,
		"the late task must not overwrite the committed price row")
}

// R2-02-first: two tasks racing to commit the first version of a fresh channel
// (both with an empty base) must not both succeed. The durable CAS is the
// arbiter; the in-memory lock alone is not shared across instances.
func TestRound2PricingVersionFirstCommitCAS(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
	channelID := 22

	first := &PricingVersionCandidate{
		ChannelID: channelID,
		Version:   "boot-a",
		Records:   round2VersionRecords(t, channelID, "m-first", "a"),
		Checks:    round2PassingVersionChecks(),
	}
	require.NoError(t, ActivatePricingVersion(first))

	second := &PricingVersionCandidate{
		ChannelID:   channelID,
		Version:     "boot-b",
		BaseVersion: "",
		Records:     round2VersionRecords(t, channelID, "m-first", "b"),
		Checks:      round2PassingVersionChecks(),
	}
	err := ActivatePricingVersion(second)
	require.ErrorIs(t, err, ErrPricingVersionConflict,
		"a second first-commit must lose the CAS")

	state := LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	assert.Equal(t, "boot-a", state.ActiveVersion)
	rows, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Contains(t, rows[0].InternalPricing, `"a"`,
		"the losing first-commit must not overwrite the winner's price row")
}

// R2-01-root: the catalogue binding, the ACTIVE version state and the price
// rows are ONE atomic commit. A binding write failure must roll back the price
// rows and leave the previously active version untouched — otherwise the
// version claims a catalogue it never bound to and billing uses orphan rows.
func TestRound2PricingVersionBindingFailureRollsBackAll(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
	channelID := 31

	// Seed the old, active price row through a normal successful commit.
	seed := &PricingVersionCandidate{
		ChannelID: channelID,
		Version:   "v1",
		Records:   round2VersionRecords(t, channelID, "m-bind", "old"),
		Checks:    round2PassingVersionChecks(),
	}
	require.NoError(t, ActivatePricingVersion(seed))
	before, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, before, 1)

	// Inject a binding-write failure, then attempt a newer candidate with a
	// catalogue binding attached.
	failBinding := errors.New("injected catalogue binding write failure")
	pricingVersionBindingWriteHook = func() error { return failBinding }
	t.Cleanup(func() { pricingVersionBindingWriteHook = nil })

	newRecords := round2VersionRecords(t, channelID, "m-bind", "new")
	candidate := &PricingVersionCandidate{
		ChannelID:   channelID,
		Version:     "v2",
		BaseVersion: "v1",
		Records:     newRecords,
		Checks:      round2PassingVersionChecks(),
		CatalogBinding: &PricingVersionCatalogBinding{
			ChannelID:      channelID,
			Provider:       "uterroute",
			CatalogVersion: "v2-catalog",
			PricingVersion: candidateVersionID(newRecords),
			BoundAt:        1,
		},
	}
	err = ActivatePricingVersion(candidate)
	require.ErrorIs(t, err, failBinding)

	// The whole activation rolled back: old price row, old ACTIVE version and
	// no binding for the failed candidate.
	after, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, after, 1)
	assert.Equal(t, before[0].InternalPricing, after[0].InternalPricing,
		"binding failure must roll back the price row")
	state := LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	assert.Equal(t, "v1", state.ActiveVersion,
		"binding failure must keep the old ACTIVE version")
	binding := LoadPricingVersionCatalogBinding(channelID)
	if binding != nil {
		assert.NotEqual(t, "v2-catalog", binding.CatalogVersion,
			"failed candidate must not leave a binding")
	}
}

// Phase-10 F6-2: candidate.Version is the UPSTREAM catalogue version, so a
// derivation-code fix keeps the version while changing every row. Activation
// must compare the content fingerprint too — and a pre-upgrade state without a
// fingerprint must self-heal with exactly one rewrite.
func TestRound2PricingVersionSameVersionDifferentContentRewrites(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
	channelID := 11

	base := round2VersionRecords(t, channelID, "m-fix", "uterroute")
	require.NoError(t, ActivatePricingVersion(&PricingVersionCandidate{
		ChannelID: channelID, Version: "v-fix", Records: base,
		Checks: round2PassingVersionChecks(),
	}))
	state := LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	require.NotEmpty(t, state.ContentFingerprint,
		"an activated state must persist the row content fingerprint")

	// Same upstream version, corrected official tier (2 -> 4): must rewrite.
	fixed := round2VersionRecords(t, channelID, "m-fix", "uterroute")
	fixed[0].NormalizedPricing = `{"currency":"USD","unit":"per_1m_token","tiers":[{"range_name":"base","input_per_million_usd":4}]}`
	require.NoError(t, ActivatePricingVersion(&PricingVersionCandidate{
		ChannelID: channelID, Version: "v-fix", Records: fixed,
		BaseVersion: state.ActiveVersion,
		Checks:      round2PassingVersionChecks(),
	}))
	rows, err := model.ListChannelModelPricing(channelID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Contains(t, rows[0].NormalizedPricing, `"input_per_million_usd":4`,
		"same upstream version with changed derivation must refresh the stored rows")
	state = LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	assert.Equal(t, candidateVersionID(fixed), state.ContentFingerprint)

	// Re-activating identical content stays a no-op.
	require.NoError(t, ActivatePricingVersion(&PricingVersionCandidate{
		ChannelID: channelID, Version: "v-fix", Records: fixed,
		BaseVersion: state.ActiveVersion, Checks: round2PassingVersionChecks(),
	}))
	// Legacy pre-upgrade state: active version without a fingerprint forces one
	// rewrite instead of a silent permanent skip.
	require.NoError(t, model.UpdateOption(pricingVersionStateKey(channelID),
		`{"channel_id":11,"status":"ACTIVE","active_version":"v-fix","updated_at":1}`))
	require.NoError(t, ActivatePricingVersion(&PricingVersionCandidate{
		ChannelID: channelID, Version: "v-fix", Records: fixed,
		BaseVersion: "v-fix", Checks: round2PassingVersionChecks(),
	}))
	state = LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	assert.Equal(t, candidateVersionID(fixed), state.ContentFingerprint,
		"a legacy fingerprint-less state must be repaired on the next commit")
}

// P0-2：发布账本必须随真实版本提交一起落库，而不是只停留在契约层。
func TestPricingVersionActivationWritesActiveRelease(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
	channelID := 20

	candidate := &PricingVersionCandidate{
		ChannelID: channelID,
		Version:   "release-v1",
		TaskID:    "sync-task-20",
		Records:   round2VersionRecords(t, channelID, "m-release", "uterroute"),
		Checks:    round2PassingVersionChecks(),
		CatalogBinding: &PricingVersionCatalogBinding{
			ChannelID: channelID, Provider: "uterroute",
			CatalogVersion: "release-v1", PricingVersion: "row-fingerprint",
		},
	}
	require.NoError(t, ActivatePricingVersion(candidate))

	release, err := model.CurrentActivePricingRelease(channelID)
	require.NoError(t, err)
	require.NotNil(t, release)
	assert.Equal(t, model.PricingReleaseStatusActive, release.Status)
	assert.Equal(t, "sync-task-20", release.TaskID)
	assert.Equal(t, int64(1), release.Version)
	assert.NotEmpty(t, release.ModelScope, "发布必须记录模型范围")
	assert.NotEmpty(t, release.ModelSnapshot, "发布必须记录模型快照")
	assert.NotEmpty(t, release.SourceVersions, "发布必须记录来源版本")
	assert.NotEmpty(t, release.RuleVersions, "发布必须记录规则版本")
	assert.NotEmpty(t, release.FXVersion, "发布必须记录汇率版本")
	assert.NotEmpty(t, release.DiffJSON, "发布必须记录差异摘要")
	assert.NotEmpty(t, release.VerificationResult, "发布必须记录门禁结果")

	// 同一版本与同一内容重试必须幂等，不得重复产生发布记录。
	require.NoError(t, ActivatePricingVersion(candidate))
	again, err := model.CurrentActivePricingRelease(channelID)
	require.NoError(t, err)
	require.NotNil(t, again)
	assert.Equal(t, release.ReleaseID, again.ReleaseID)
	var count int64
	require.NoError(t, model.DB.Model(&model.PricingRelease{}).
		Where("channel_id = ?", channelID).Count(&count).Error)
	assert.Equal(t, int64(1), count)
}

// P0-2：CAS 冲突时价格行与发布账本必须一起回滚，旧发布保持 ACTIVE。
func TestPricingVersionCASConflictDoesNotPublishRelease(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
	channelID := 21

	first := &PricingVersionCandidate{
		ChannelID: channelID, Version: "v-conflict-1",
		Records: round2VersionRecords(t, channelID, "m-conflict", "uterroute"),
		Checks:  round2PassingVersionChecks(),
	}
	require.NoError(t, ActivatePricingVersion(first))
	active, err := model.CurrentActivePricingRelease(channelID)
	require.NoError(t, err)
	require.NotNil(t, active)

	stale := &PricingVersionCandidate{
		ChannelID: channelID, Version: "v-conflict-stale",
		Records: round2VersionRecords(t, channelID, "m-conflict", "uterroute"),
		Checks:  round2PassingVersionChecks(),
	}
	err = ActivatePricingVersion(stale)
	require.ErrorIs(t, err, ErrPricingVersionConflict)

	after, err := model.CurrentActivePricingRelease(channelID)
	require.NoError(t, err)
	require.NotNil(t, after)
	assert.Equal(t, active.ReleaseID, after.ReleaseID)
	var count int64
	require.NoError(t, model.DB.Model(&model.PricingRelease{}).
		Where("channel_id = ?", channelID).Count(&count).Error)
	assert.Equal(t, int64(1), count, "CAS 冲突不得留下新发布账本")
}

// P0-2：新发布产生新版本号后，陈旧版本的回滚必须被 numeric CAS 拒绝。
func TestPricingReleaseRollbackDetectsLaterVersion(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
	channelID := 22

	firstRecords := round2VersionRecords(t, channelID, "m-rollback", "uterroute")
	require.NoError(t, ActivatePricingVersion(&PricingVersionCandidate{
		ChannelID: channelID, Version: "v-rollback-1",
		Records: firstRecords, Checks: round2PassingVersionChecks(),
	}))
	first, err := model.CurrentActivePricingRelease(channelID)
	require.NoError(t, err)
	require.NotNil(t, first)

	state := LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	secondRecords := round2VersionRecords(t, channelID, "m-rollback", "uterroute")
	secondRecords[0].NormalizedPricing = `{"currency":"USD","unit":"per_1m_token","tiers":[{"range_name":"base","input_per_million_usd":9}]}`
	require.NoError(t, ActivatePricingVersion(&PricingVersionCandidate{
		ChannelID: channelID, Version: "v-rollback-2", BaseVersion: state.ActiveVersion,
		Records: secondRecords, Checks: round2PassingVersionChecks(),
	}))

	_, err = model.RollbackPricingRelease(model.DB, channelID, first.ReleaseID, 1)
	require.ErrorIs(t, err, model.ErrPricingReleaseVersionConflict,
		"后续新写入后，旧版本回滚必须失败")
	after, err := model.CurrentActivePricingRelease(channelID)
	require.NoError(t, err)
	require.NotNil(t, after)
	assert.Equal(t, int64(2), after.Version, "新发布必须仍是 ACTIVE")
}

// TestSuccessfulPricingReleaseInvalidatesCaches 锁定发布后处理：
// 事务提交成功后共享 epoch 与八维快照必须失效，发布账本记录真实指纹与
// 独立的缓存状态，禁止把缓存状态混进价格验证枚举。
func TestSuccessfulPricingReleaseInvalidatesCaches(t *testing.T) {
	setupBatchPricingDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.PricingCacheEpochRow{}))
	previousOptionMap := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptionMap })

	channelID := 777
	beforeEpoch := model.PricingCacheEpoch()
	beforeSnapshot := model.CurrentCacheInvalidationSnapshot()
	candidate := &PricingVersionCandidate{
		ChannelID:  channelID,
		Version:    "cache-v1",
		Records:    round2VersionRecords(t, channelID, "m-cache", "uterroute"),
		Checks:     round2PassingVersionChecks(),
		PreparedAt: 1,
	}
	require.NoError(t, ActivatePricingVersion(candidate))

	require.Greater(t, model.PricingCacheEpoch(), beforeEpoch,
		"successful release must bump pricing cache epoch")
	require.True(t, beforeSnapshot.IsStaleRelativeTo(model.CurrentCacheInvalidationSnapshot()),
		"successful release must invalidate the eight-dimension snapshot")
	release, err := model.CurrentActivePricingRelease(channelID)
	require.NoError(t, err)
	require.NotNil(t, release)
	assert.Equal(t, "INVALIDATED", release.CacheStatus)
	assert.NotEmpty(t, release.ModelSetHash)
	assert.NotEmpty(t, release.PricingDataHash)
	assert.NotEmpty(t, release.FXVersion)
}

// TestFailedPricingReleaseDoesNotPublishCacheVersion 锁定事务失败语义：
// 目录绑定写入失败时旧 ACTIVE 不变、新发布不生效，缓存状态不得被当成
// 成功发布刷新。
func TestFailedPricingReleaseDoesNotPublishCacheVersion(t *testing.T) {
	setupBatchPricingDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.PricingCacheEpochRow{}))
	previousOptionMap := common.OptionMap
	common.OptionMap = map[string]string{}
	previousHook := pricingVersionBindingWriteHook
	pricingVersionBindingWriteHook = func() error { return errors.New("injected binding failure") }
	t.Cleanup(func() {
		common.OptionMap = previousOptionMap
		pricingVersionBindingWriteHook = previousHook
	})

	channelID := 778
	require.NoError(t, ActivatePricingVersion(&PricingVersionCandidate{
		ChannelID: channelID, Version: "cache-v0",
		Records: round2VersionRecords(t, channelID, "m-fail", "uterroute"),
		Checks:  round2PassingVersionChecks(),
	}))
	first, err := model.CurrentActivePricingRelease(channelID)
	require.NoError(t, err)
	require.NotNil(t, first)

	state := LoadPricingVersionState(channelID)
	require.NotNil(t, state)
	failing := &PricingVersionCandidate{
		ChannelID:   channelID,
		Version:     "cache-v1",
		BaseVersion: state.ActiveVersion,
		Records:     round2VersionRecords(t, channelID, "m-fail", "uterroute"),
		Checks:      round2PassingVersionChecks(),
		CatalogBinding: &PricingVersionCatalogBinding{
			ChannelID: channelID, CatalogVersion: "c-v1", PricingVersion: "cache-v1",
		},
	}
	require.Error(t, ActivatePricingVersion(failing))

	after, err := model.CurrentActivePricingRelease(channelID)
	require.NoError(t, err)
	require.NotNil(t, after)
	assert.Equal(t, first.ReleaseID, after.ReleaseID,
		"failed release must not replace the active version")
	assert.Equal(t, "INVALIDATED", after.CacheStatus,
		"failed release must not publish a new cache status")
}

func TestUterRouteLegacyPricingCommitWrappersFailClosed(t *testing.T) {
	setupBatchPricingDB(t)
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute", PricingVersion: "legacy",
		Models: []UpstreamModelRecord{{ProviderID: "uterroute", UpstreamModelID: "m", ModelName: "m"}},
	}
	records := round2VersionRecords(t, 91, "m", "legacy")
	err := CommitUterRoutePricingVersion(91, snapshot, records, "")
	require.Error(t, err)
	require.Contains(t, err.Error(), "pre-fetch channel identity")

	err = CommitUterRoutePricingVersionWithOptions(91, snapshot, records, "", map[string]string{"group": "default"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "pre-fetch channel identity")
}
