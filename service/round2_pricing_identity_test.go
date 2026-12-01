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
*/
package service

import (
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func identityTestDB(t *testing.T) {
	t.Helper()
	model.WaitCacheSyncForTest()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Option{}, &model.ChannelModelPricing{}))
	previousDB := model.DB
	model.DB = db
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() {
		model.WaitCacheSyncForTest()
		model.DB = previousDB
		common.OptionMap = previousOptions
	})
}

// commitWithScope runs one CAS commit inside a transaction and returns the
// transaction error. The price-write callback only flips a flag; these tests
// exercise the version guard, not the row upsert itself.
func commitWithScope(start AuthorizationScope, endpoint string, keys []string, group string, digests []string, at int64, wrote *bool) error {
	commitRow := func(tx *gorm.DB) error { *wrote = true; return nil }
	return model.DB.Transaction(func(tx *gorm.DB) error {
		_, err := CommitPricingSyncWithIdentity(
			tx, start, endpoint, keys, group, []string{"m-a"}, digests, at, commitRow,
		)
		return err
	})
}

// P0-1a: key rotation, billing-group change and endpoint change each produce a
// distinct authorization version, while key order does not. This is the basis
// for detecting that a delayed task no longer matches its start snapshot.
func TestRound2AuthorizationVersionTracksIdentity(t *testing.T) {
	keys := []string{"sk-one", "sk-two"}
	base := BeginPricingSync(7, "uterapi", "https://api.example.com/v1", keys, "Group-A", 100)

	same := BeginPricingSync(7, "uterapi", "https://api.example.com/v1", []string{"sk-two", "sk-one"}, "Group-A", 100)
	assert.Equal(t, base.AuthorizationVersion, same.AuthorizationVersion,
		"key order must not change authorization identity")

	rotated := BeginPricingSync(7, "uterapi", "https://api.example.com/v1", []string{"sk-one", "sk-three"}, "Group-A", 100)
	assert.NotEqual(t, base.AuthorizationVersion, rotated.AuthorizationVersion, "key rotation must bump version")

	groupChanged := BeginPricingSync(7, "uterapi", "https://api.example.com/v1", keys, "Group-B", 100)
	assert.NotEqual(t, base.AuthorizationVersion, groupChanged.AuthorizationVersion, "group change must bump version")

	endpointChanged := BeginPricingSync(7, "uterapi", "https://other.example.com/v1", keys, "Group-A", 100)
	assert.NotEqual(t, base.AuthorizationVersion, endpointChanged.AuthorizationVersion, "endpoint change must bump version")

	providerChanged := BeginPricingSync(7, "other", "https://api.example.com/v1", keys, "Group-A", 100)
	assert.NotEqual(t, base.AuthorizationVersion, providerChanged.AuthorizationVersion, "provider change must bump version")
}

// P0-1b: changing any price row or the catalog produces a distinct pricing
// version, while the same inputs produce the same (idempotent) version.
func TestRound2PricingVersionTracksCatalogAndSnapshot(t *testing.T) {
	scope := BeginPricingSync(7, "uterapi", "https://api.example.com/v1", []string{"sk-one"}, "Group-A", 100)
	v1 := BuildPricingSyncIdentity(scope, []string{"m-a", "m-b"}, []string{"d-a", "d-b"}, 100)
	v1Again := BuildPricingSyncIdentity(scope, []string{"m-b", "m-a"}, []string{"d-b", "d-a"}, 101)
	assert.Equal(t, v1.PricingVersion, v1Again.PricingVersion,
		"catalog/price inputs are order-independent and time-independent")

	priceChanged := BuildPricingSyncIdentity(scope, []string{"m-a", "m-b"}, []string{"d-a", "d-b-new"}, 100)
	assert.NotEqual(t, v1.PricingVersion, priceChanged.PricingVersion, "price change must bump version")

	catalogChanged := BuildPricingSyncIdentity(scope, []string{"m-a", "m-b", "m-c"}, []string{"d-a", "d-b"}, 100)
	assert.NotEqual(t, v1.PricingVersion, catalogChanged.PricingVersion, "catalog change must bump version")
}

// P0-1c: a stale task whose authorization changed after start is rejected by
// the CAS and must not write price rows.
func TestRound2CommitRejectsStaleAuthorization(t *testing.T) {
	identityTestDB(t)

	start := BeginPricingSync(7, "uterapi", "https://api.example.com/v1", []string{"sk-one"}, "Group-A", 100)
	wrote := false
	// Key was rotated after the task started: live keys differ from the snapshot.
	err := commitWithScope(start, "https://api.example.com/v1", []string{"sk-rotated"}, "Group-A", []string{"d-a"}, 200, &wrote)
	assert.True(t, errors.Is(err, ErrPricingSyncIdentityStale), "expected stale, got %v", err)
	assert.False(t, wrote, "a stale task must not write price rows")
}

// P0-1d: a newer task that committed a different version after this one began
// causes the old task's CAS to fail even when authorization is unchanged.
func TestRound2CommitRejectsOlderVersion(t *testing.T) {
	identityTestDB(t)

	start := BeginPricingSync(7, "uterapi", "https://api.example.com/v1", []string{"sk-one"}, "Group-A", 100)
	require.Empty(t, start.BaseVersion, "no version active at task start")

	// Simulate a newer task committing a different version in the meantime.
	newer := BuildPricingSyncIdentity(start, []string{"m-a"}, []string{"d-v2"}, 150)
	require.NoError(t, model.UpdateOption(channelPricingIdentityKey(7), string(mustMarshalIdentity(newer))))

	wrote := false
	err := commitWithScope(start, "https://api.example.com/v1", []string{"sk-one"}, "Group-A", []string{"d-old"}, 200, &wrote)
	assert.True(t, errors.Is(err, ErrPricingSyncIdentityStale), "expected stale version, got %v", err)
	assert.False(t, wrote, "older task must not overwrite newer prices")
}

// P0-1f: the exported pre-write guard used by syncUterAPIChannelPricing rejects
// a task when the live key set or billing group changed after it started.
func TestRound2PreWriteGuardRejectsChangedAuth(t *testing.T) {
	identityTestDB(t)

	start := BeginPricingSync(7, "uterapi", "https://api.example.com/v1", []string{"sk-one"}, "Group-A", 100)

	unchanged := AssertPricingIdentityCurrent(7, "uterapi", "https://api.example.com/v1", []string{"sk-one"}, "Group-A", start)
	require.NoError(t, unchanged, "matching live auth must pass the guard")

	keyRotated := AssertPricingIdentityCurrent(7, "uterapi", "https://api.example.com/v1", []string{"sk-two"}, "Group-A", start)
	assert.True(t, errors.Is(keyRotated, ErrPricingSyncIdentityStale))

	groupChanged := AssertPricingIdentityCurrent(7, "uterapi", "https://api.example.com/v1", []string{"sk-one"}, "Group-B", start)
	assert.True(t, errors.Is(groupChanged, ErrPricingSyncIdentityStale))
}

// P0-1e: a current task commits its version and identity atomically.
func TestRound2CommitSuccessRecordsIdentity(t *testing.T) {
	identityTestDB(t)

	start := BeginPricingSync(7, "uterapi", "https://api.example.com/v1", []string{"sk-one"}, "Group-A", 100)
	wrote := false
	var committed PricingSyncIdentity
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		id, e := CommitPricingSyncWithIdentity(
			tx, start, "https://api.example.com/v1", []string{"sk-one"}, "Group-A",
			[]string{"m-a"}, []string{"d-a"}, 200,
			func(tx *gorm.DB) error { wrote = true; return nil },
		)
		committed = id
		return e
	})
	require.NoError(t, err)
	assert.True(t, wrote)
	assert.NotEmpty(t, committed.PricingVersion)

	stored := LoadChannelPricingIdentity(7)
	require.NotNil(t, stored)
	assert.Equal(t, committed.PricingVersion, stored.PricingVersion)
	assert.Equal(t, "Group-A", stored.BillingGroup)
	assert.Equal(t, int64(200), stored.VerifiedAt)
}

// P0-03/P0-04 root: the price rows, the identity version and the billing-group
// option are ONE atomic commit under the identity CAS. A stale task (key rotated
// after it started) must write none of them — otherwise the new credentials
// would be billed at the stale quote AND the group would flip without prices.
func TestCommitPricingSyncAtomicityWithGroupOption(t *testing.T) {
	identityTestDB(t)
	channelID := 4101
	keys := []string{"sk-one"}
	endpoint := "https://api.example.com/v1"
	group := "Group-A"

	start := BeginPricingSync(channelID, "uterapi", endpoint, keys, group, 100)
	groupOption := `{"4101":"Group-A"}`
	extra := map[string]string{GenericUpstreamBillingGroupKey: groupOption}
	wrote := false

	// First commit succeeds: price row callback runs, identity and group land.
	require.NoError(t, model.DB.Transaction(func(tx *gorm.DB) error {
		_, err := CommitPricingSyncWithIdentityAndOptions(
			tx, start, endpoint, keys, group, []string{"m-a"}, []string{"digest-a"}, 100, extra,
			func(tx *gorm.DB) error { wrote = true; return nil },
		)
		return err
	}))
	require.True(t, wrote)
	require.NotNil(t, LoadChannelPricingIdentity(channelID))
	assert.Equal(t, groupOption, readOptionInTx(model.DB, GenericUpstreamBillingGroupKey))

	// A NEW task starts on the committed base.
	start2 := BeginPricingSync(channelID, "uterapi", endpoint, keys, group, 200)
	assert.Equal(t, LoadChannelPricingIdentity(channelID).PricingVersion, start2.BaseVersion)

	// Its key rotates during the fetch. The commit sees live keys != scope ->
	// CAS rejects; the price callback must NOT run and the group must NOT flip.
	rotated := []string{"sk-rotated"}
	groupOptionB := `{"4101":"Group-B"}`
	wrote2 := false
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		_, e := CommitPricingSyncWithIdentityAndOptions(
			tx, start2, endpoint, rotated, group, []string{"m-b"}, []string{"digest-b"}, 200,
			map[string]string{GenericUpstreamBillingGroupKey: groupOptionB},
			func(tx *gorm.DB) error { wrote2 = true; return nil },
		)
		return e
	})
	require.ErrorIs(t, err, ErrPricingSyncIdentityStale)
	assert.False(t, wrote2, "a stale task must not write price rows")
	assert.Equal(t, groupOption, readOptionInTx(model.DB, GenericUpstreamBillingGroupKey),
		"a stale task must not flip the billing group")

	// Identity version unchanged after the rejected commit.
	assert.Equal(t, start2.BaseVersion, LoadChannelPricingIdentity(channelID).PricingVersion)
}

// P0-04: a price-row write failure inside the commit must also roll back the
// billing-group option, so a failed sync can never leave a new group against
// old prices.
func TestCommitPricingSyncRollsBackGroupOnPriceWriteFailure(t *testing.T) {
	identityTestDB(t)
	channelID := 4102
	keys := []string{"sk-one"}
	endpoint := "https://api.example.com/v1"
	group := "Group-A"
	start := BeginPricingSync(channelID, "uterapi", endpoint, keys, group, 100)

	require.NoError(t, model.DB.Transaction(func(tx *gorm.DB) error {
		_, err := CommitPricingSyncWithIdentityAndOptions(
			tx, start, endpoint, keys, group, []string{"m-a"}, []string{"d"}, 100,
			map[string]string{GenericUpstreamBillingGroupKey: `{"4102":"Group-A"}`}, nil,
		)
		return err
	}))
	assert.Equal(t, `{"4102":"Group-A"}`, readOptionInTx(model.DB, GenericUpstreamBillingGroupKey))

	start2 := BeginPricingSync(channelID, "uterapi", endpoint, keys, group, 200)
	writeFail := errors.New("injected price write failure")
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		_, e := CommitPricingSyncWithIdentityAndOptions(
			tx, start2, endpoint, keys, group, []string{"m-b"}, []string{"d2"}, 200,
			map[string]string{GenericUpstreamBillingGroupKey: `{"4102":"Group-B"}`},
			func(tx *gorm.DB) error { return writeFail },
		)
		return e
	})
	require.ErrorIs(t, err, writeFail)
	assert.Equal(t, `{"4102":"Group-A"}`, readOptionInTx(model.DB, GenericUpstreamBillingGroupKey),
		"price write failure must roll the group option back")
}

// P0-1g: the CAS base (captured by BeginPricingSync) and the CAS compare
// (performed inside CommitPricingSyncWithIdentityAndOptions) must read the
// SAME authoritative source. A stale in-memory option-map identity with no
// matching durable row — produced when a channel id is recycled across test
// databases, after a DB restore, or by another node publishing to a shared
// cache — must never be mistaken for the active base. Otherwise a fresh DB
// with no identity is rejected as "stale" and the channel stays disabled.
func TestRound2CASBaseUsesDurableRowNotStaleMemory(t *testing.T) {
	identityTestDB(t)
	channelID := 777

	// Only the in-memory map holds an identity; the database has no row.
	stale := PricingSyncIdentity{
		ChannelID:      channelID,
		PricingVersion: "stale-memory-version",
		VerifiedAt:     1,
	}
	common.OptionMap[channelPricingIdentityKey(channelID)] = string(mustMarshalIdentity(stale))
	require.Empty(t, readOptionInTx(model.DB, channelPricingIdentityKey(channelID)),
		"precondition: no durable identity row exists")

	start := BeginPricingSync(channelID, "uterapi", "https://api.example.com/v1", []string{"sk-one"}, "Group-A", 100)
	assert.Empty(t, start.BaseVersion,
		"CAS base must come from the durable DB row, not a stale in-memory entry")

	wrote := false
	err := commitWithScope(start, "https://api.example.com/v1", []string{"sk-one"}, "Group-A", []string{"d-a"}, 200, &wrote)
	require.NoError(t, err, "a fresh DB with no identity must accept the first commit")
	assert.True(t, wrote, "the first commit must write its price rows")
}
