package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelectChannelPricingRowRequiresExactUpstreamGroupOnceGroupRowsExist(t *testing.T) {
	legacy := ChannelModelPricing{
		ChannelId: 65, Provider: "uterroute", ModelName: "m", Region: "", DeploymentId: "",
		ConditionKey: "",
	}
	claude := legacy
	claude.ConditionKey = UpstreamGroupConditionKey("claude")
	aws := legacy
	aws.ConditionKey = UpstreamGroupConditionKey("claude-aws")

	identity := ChannelPricingIdentity{
		ChannelId: 65, Provider: "uterroute", ModelName: "m",
		Dimensions: ChannelPricingDimensions{ConditionKey: UpstreamGroupConditionKey("claude")},
	}

	// Backfill has not run: ungrouped legacy rows remain selectable, including
	// for a caller that already knows the group.
	row, reason := selectChannelPricingRow([]ChannelModelPricing{legacy}, identity)
	require.NotNil(t, row)
	assert.Empty(t, reason)
	assert.Empty(t, row.ConditionKey)

	// Once grouped rows exist, the legacy row is never a fallback.
	rows := []ChannelModelPricing{legacy, claude, aws}
	row, reason = selectChannelPricingRow(rows, identity)
	require.NotNil(t, row)
	assert.Empty(t, reason)
	assert.Equal(t, claude.ConditionKey, row.ConditionKey)

	// A missing group declaration, an unresolved group and an unknown group
	// must all fail closed rather than selecting the legacy row.
	for _, conditionKey := range []string{
		"",
		UpstreamGroupConditionUnresolved,
		UpstreamGroupConditionKey("not-published"),
	} {
		identity.Dimensions.ConditionKey = conditionKey
		row, reason = selectChannelPricingRow(rows, identity)
		assert.Nil(t, row, "condition %q must not select a fallback row", conditionKey)
		assert.Equal(t, ChannelPricingReasonIdentityMissing, reason)
	}
}

func TestSelectChannelPricingRowRejectsAmbiguousDuplicateGroup(t *testing.T) {
	base := ChannelModelPricing{
		ChannelId: 65, Provider: "uterroute", ModelName: "m",
		ConditionKey: UpstreamGroupConditionKey("claude"),
	}
	duplicate := base
	duplicate.InternalPricing = `{"mode":"ratio"}`

	identity := ChannelPricingIdentity{
		ChannelId: 65, Provider: "uterroute", ModelName: "m",
		Dimensions: ChannelPricingDimensions{ConditionKey: base.ConditionKey},
	}
	row, reason := selectChannelPricingRow([]ChannelModelPricing{base, duplicate}, identity)
	assert.Nil(t, row)
	assert.Equal(t, ChannelPricingReasonIdentityAmbiguous, reason)
}

func TestUpsertChannelOfficialPricingKeepsUpstreamGroupsIndependent(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	_ = db

	record := func(group string) ChannelOfficialPricingRecord {
		r := officialRecord(65, "m", "uterroute-official")
		r.Provider = "uterroute"
		r.Region = ""
		r.ConditionKey = UpstreamGroupConditionKey(group)
		r.NormalizedPricing += `{"group":"` + group + `"}`
		return r
	}

	written, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		record("claude"), record("claude-aws"),
	})
	require.NoError(t, err)
	assert.Equal(t, 2, written)

	var rows []ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", 65, "m").Order("id").Find(&rows).Error)
	require.Len(t, rows, 2)
	assert.Equal(t, UpstreamGroupConditionKey("claude"), rows[0].ConditionKey)
	assert.Equal(t, UpstreamGroupConditionKey("claude-aws"), rows[1].ConditionKey)
	assert.NotEqual(t, rows[0].PricingDimensionKey, rows[1].PricingDimensionKey)

	// An ungrouped writer must not adopt or overwrite either grouped row.
	ungrouped := officialRecord(65, "m", "uterroute-official")
	ungrouped.Provider = "uterroute"
	ungrouped.Region = ""
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{ungrouped})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "identity_ambiguous")

	// A grouped sync may only replace its own row.
	updated := record("claude")
	updated.InternalPricing = `{"mode":"ratio","model_ratio":1}`
	written, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{updated})
	require.NoError(t, err)
	assert.Equal(t, 1, written)

	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", 65, "m").Order("id").Find(&rows).Error)
	require.Len(t, rows, 2)
	assert.Equal(t, updated.InternalPricing, rows[0].InternalPricing)
	assert.NotEqual(t, updated.InternalPricing, rows[1].InternalPricing)
}

func TestCanonicalPricingIdentityKeyIncludesUpstreamGroup(t *testing.T) {
	base := ChannelOfficialPricingRecord{ChannelId: 65, Provider: "uterroute", ModelName: "m"}
	base.ConditionKey = UpstreamGroupConditionKey("claude")
	other := base
	other.ConditionKey = UpstreamGroupConditionKey("claude-aws")
	assert.NotEqual(t, CanonicalPricingIdentityKey(base), CanonicalPricingIdentityKey(other))
}
