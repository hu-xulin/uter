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
package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// testDimensions returns a fresh value each call: Batch and LongContext are
// pointers and must not be shared between mutated test cases.
func testDimensions() ChannelPricingDimensions {
	return ChannelPricingDimensions{
		Region:             "us-east-1",
		DeploymentID:       "deployment-a",
		ServiceTier:        "standard",
		ConditionKey:       "standard-v1",
		Batch:              boolPtrForDimensions(false),
		LongContext:        boolPtrForDimensions(false),
		Unit:               "per_1m_tokens",
		Currency:           "USD",
		NormalizedCurrency: "USD",
		PriceDimension:     "input",
	}
}

// A. Identity keys must separate every price condition.
func TestChannelPricingDimensionsKeySeparatesConditions(t *testing.T) {
	base := testDimensions()
	baseKey := ChannelPricingDimensionsKey(base)

	cases := []struct {
		name   string
		mutate func(*ChannelPricingDimensions)
	}{
		{"region", func(d *ChannelPricingDimensions) { d.Region = "eu-west-1" }},
		{"deployment", func(d *ChannelPricingDimensions) { d.DeploymentID = "deployment-b" }},
		{"service tier", func(d *ChannelPricingDimensions) { d.ServiceTier = "priority" }},
		{"condition", func(d *ChannelPricingDimensions) { d.ConditionKey = "batch-v1" }},
		{"batch", func(d *ChannelPricingDimensions) { d.Batch = boolPtrForDimensions(true) }},
		{"long context", func(d *ChannelPricingDimensions) { d.LongContext = boolPtrForDimensions(true) }},
		{"unit", func(d *ChannelPricingDimensions) { d.Unit = "per_second" }},
		{"currency", func(d *ChannelPricingDimensions) { d.Currency = "CNY" }},
		{"normalized currency", func(d *ChannelPricingDimensions) { d.NormalizedCurrency = "CNY" }},
		{"price dimension", func(d *ChannelPricingDimensions) { d.PriceDimension = "output" }},
		{"min tokens", func(d *ChannelPricingDimensions) { d.MinInputTokens = 1000 }},
		{"max tokens", func(d *ChannelPricingDimensions) { d.MaxInputTokens = 8192 }},
		{"time band", func(d *ChannelPricingDimensions) { d.TimeBand = "peak" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := testDimensions()
			tc.mutate(&changed)
			require.NotEqual(t, baseKey, ChannelPricingDimensionsKey(changed),
				"different pricing dimensions produced the same key: %s", tc.name)
		})
	}

	unknown := testDimensions()
	unknown.Batch = nil
	require.NotEqual(t, baseKey, ChannelPricingDimensionsKey(unknown),
		"UNKNOWN batch must not equal explicit false")

	// The key must be stable: no map iteration, no locale-dependent casing.
	require.Equal(t, baseKey, ChannelPricingDimensionsKey(testDimensions()))
	spaced := testDimensions()
	spaced.Region = "  US-EAST-1 "
	spaced.ServiceTier = " STANDARD "
	require.Equal(t, baseKey, ChannelPricingDimensionsKey(spaced))
}

// B. Strict comparison rejects unknowns and every condition mismatch.
func TestComparePricingDimensionsRejectsUnknownAndMismatch(t *testing.T) {
	base := testDimensions()

	result := ComparePricingDimensions(base, testDimensions())
	require.True(t, result.Comparable, "identical dimensions must be comparable")
	require.Equal(t, PricingCompareVerified, result.Status)
	require.Empty(t, result.MismatchedDimensions)
	require.Equal(t, ChannelPricingDimensionsKey(base), result.LeftIdentity)

	mutations := []struct {
		name   string
		mutate func(*ChannelPricingDimensions)
	}{
		{"batch", func(d *ChannelPricingDimensions) { d.Batch = boolPtrForDimensions(true) }},
		{"unknown region", func(d *ChannelPricingDimensions) { d.Region = "" }},
		{"long context", func(d *ChannelPricingDimensions) { d.LongContext = boolPtrForDimensions(true) }},
		{"deployment", func(d *ChannelPricingDimensions) { d.DeploymentID = "deployment-b" }},
		{"service tier", func(d *ChannelPricingDimensions) { d.ServiceTier = "priority" }},
		{"condition key", func(d *ChannelPricingDimensions) { d.ConditionKey = "batch-v1" }},
		{"unit", func(d *ChannelPricingDimensions) { d.Unit = "per_second" }},
		{"price dimension", func(d *ChannelPricingDimensions) { d.PriceDimension = "output" }},
		{"token range", func(d *ChannelPricingDimensions) { d.MinInputTokens = 1 }},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			changed := testDimensions()
			tc.mutate(&changed)
			result := ComparePricingDimensions(base, changed)
			require.False(t, result.Comparable, "%s must not be comparable", tc.name)
			require.Equal(t, PricingCompareDimensionMismatch, result.Status)
			require.NotEmpty(t, result.MismatchedDimensions)
		})
	}

	// Two UNKNOWN values must not match each other: absence of evidence is not
	// evidence of an identical condition.
	unknownA, unknownB := testDimensions(), testDimensions()
	unknownA.Region, unknownB.Region = "", ""
	require.False(t, ComparePricingDimensions(unknownA, unknownB).Comparable)

	unknownBatch := testDimensions()
	unknownBatch.Batch = nil
	require.False(t, ComparePricingDimensions(base, unknownBatch).Comparable)
}

// C. Cache keys must isolate every condition for the same model and channel.
func TestChannelPricingCacheKeySeparatesConditions(t *testing.T) {
	base := ChannelPricingIdentity{
		ChannelId:    42,
		Provider:     "provider-a",
		Region:       "us-east-1",
		DeploymentId: "deployment-a",
		ModelName:    "example-model",
		Dimensions:   testDimensions(),
	}
	baseKey := channelPricingCacheKey(base)

	cases := []struct {
		name   string
		mutate func(*ChannelPricingIdentity)
	}{
		{"provider", func(i *ChannelPricingIdentity) { i.Provider = "provider-b" }},
		{"channel", func(i *ChannelPricingIdentity) { i.ChannelId = 43 }},
		{"region", func(i *ChannelPricingIdentity) { i.Dimensions.Region = "eu-west-1" }},
		{"deployment", func(i *ChannelPricingIdentity) { i.Dimensions.DeploymentID = "deployment-b" }},
		{"service tier", func(i *ChannelPricingIdentity) { i.Dimensions.ServiceTier = "priority" }},
		{"batch", func(i *ChannelPricingIdentity) { i.Dimensions.Batch = boolPtrForDimensions(true) }},
		{"long context", func(i *ChannelPricingIdentity) { i.Dimensions.LongContext = boolPtrForDimensions(true) }},
		{"condition key", func(i *ChannelPricingIdentity) { i.Dimensions.ConditionKey = "batch-v1" }},
		{"cache condition", func(i *ChannelPricingIdentity) { i.Dimensions.ConditionKey = "cache_1h" }},
		{"expression condition", func(i *ChannelPricingIdentity) { i.Dimensions.ConditionKey = "tiered_expr-v2" }},
		{"price version condition", func(i *ChannelPricingIdentity) { i.Dimensions.ConditionKey = "pv-2" }},
		{"price dimension", func(i *ChannelPricingIdentity) { i.Dimensions.PriceDimension = "output" }},
		{"unit", func(i *ChannelPricingIdentity) { i.Dimensions.Unit = "per_second" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := base
			changed.Dimensions = testDimensions()
			tc.mutate(&changed)
			require.NotEqual(t, baseKey, channelPricingCacheKey(changed),
				"different conditions shared a cache key: %s", tc.name)
		})
	}

	unknown := base
	unknown.Dimensions = testDimensions()
	unknown.Dimensions.Batch = nil
	require.NotEqual(t, baseKey, channelPricingCacheKey(unknown))
}

// The full-identity key changed the key layout; model-wide invalidation must
// still find every entry, otherwise a sync leaves stale prices behind.
func TestInvalidateChannelPricingCacheKeepsModelWideScope(t *testing.T) {
	channelPricingCacheMu.Lock()
	channelPricingCache = map[string]channelPricingCacheEntry{}
	channelPricingCacheMu.Unlock()

	keys := []string{}
	for _, dims := range []ChannelPricingDimensions{
		testDimensions(),
		func() ChannelPricingDimensions {
			d := testDimensions()
			d.Batch = boolPtrForDimensions(true)
			return d
		}(),
		func() ChannelPricingDimensions {
			d := testDimensions()
			d.Region = "eu-west-1"
			return d
		}(),
	} {
		identity := ChannelPricingIdentity{
			ChannelId: 77, Provider: "p", Region: "us-east-1",
			DeploymentId: "d", ModelName: "victim-model", Dimensions: dims,
		}
		key := channelPricingCacheKey(identity)
		keys = append(keys, key)
		channelPricingCacheMu.Lock()
		channelPricingCache[key] = channelPricingCacheEntry{}
		channelPricingCacheMu.Unlock()
	}
	otherKey := channelPricingCacheKey(ChannelPricingIdentity{
		ChannelId: 77, Provider: "p", Region: "us-east-1",
		DeploymentId: "d", ModelName: "other-model", Dimensions: testDimensions(),
	})
	channelPricingCacheMu.Lock()
	channelPricingCache[otherKey] = channelPricingCacheEntry{}
	channelPricingCacheMu.Unlock()

	invalidateChannelPricingCache(77, "victim-model")

	channelPricingCacheMu.Lock()
	defer channelPricingCacheMu.Unlock()
	for _, key := range keys {
		require.NotContains(t, channelPricingCache, key, "all conditions of a model must be invalidated")
	}
	require.Contains(t, channelPricingCache, otherKey, "a different model must not be invalidated")
}

func TestValidateChannelPricingDimensions(t *testing.T) {
	require.NoError(t, ValidateChannelPricingDimensions(testDimensions()))

	missingUnit := testDimensions()
	missingUnit.Unit = "  "
	require.ErrorContains(t, ValidateChannelPricingDimensions(missingUnit), "unit is required")

	missingDimension := testDimensions()
	missingDimension.PriceDimension = ""
	require.ErrorContains(t, ValidateChannelPricingDimensions(missingDimension), "price dimension is required")

	negative := testDimensions()
	negative.MinInputTokens = -1
	require.ErrorContains(t, ValidateChannelPricingDimensions(negative), "cannot be negative")

	reversed := testDimensions()
	reversed.MinInputTokens, reversed.MaxInputTokens = 100, 10
	require.ErrorContains(t, ValidateChannelPricingDimensions(reversed), "invalid input token range")
}

func TestPricingTriStateNeverCoercesUnknownToFalse(t *testing.T) {
	require.Equal(t, ChannelPricingStateUnknown, pricingStateFromBool(nil))
	require.Equal(t, ChannelPricingStateFalse, pricingStateFromBool(boolPtrForDimensions(false)))
	require.Equal(t, ChannelPricingStateTrue, pricingStateFromBool(boolPtrForDimensions(true)))

	legacy := ChannelPricingIdentity{
		ChannelId: 1, Provider: "p", Region: "us-east-1", ModelName: "m",
	}
	require.NoError(t, validatePricingIdentityConsistency(legacy),
		"legacy callers that only fill the top-level fields stay valid")

	conflict := ChannelPricingIdentity{
		ChannelId: 1, Provider: "p", Region: "us-east-1", ModelName: "m",
		Dimensions: ChannelPricingDimensions{Region: "eu-west-1"},
	}
	require.ErrorContains(t, validatePricingIdentityConsistency(conflict), "identity_mismatch")
}
