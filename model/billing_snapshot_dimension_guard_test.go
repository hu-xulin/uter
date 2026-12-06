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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func marshalDimensionsForTest(dims ChannelPricingDimensions) string {
	raw, err := json.Marshal(dims)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func frozenSnapshotWith(dims ChannelPricingDimensions) BillingPriceSnapshot {
	return BillingPriceSnapshot{
		Region:            dims.Region,
		DeploymentId:      dims.DeploymentID,
		Currency:          dims.Currency,
		PricingDimensions: marshalDimensionsForTest(dims),
	}
}

func TestVerifyBillingDimensionsMatchesAndRejectsMismatch(t *testing.T) {
	base := testDimensions()
	snapshot := frozenSnapshotWith(base)

	result := VerifyBillingDimensions(snapshot, testDimensions())
	require.True(t, result.Comparable, "identical frozen/observed conditions must pass")
	require.Equal(t, PricingCompareVerified, result.Status)

	batch := testDimensions()
	batch.Batch = boolPtrForDimensions(true)
	require.False(t, VerifyBillingDimensions(snapshot, batch).Comparable,
		"a batch request must not match a standard frozen price")

	long := testDimensions()
	long.LongContext = boolPtrForDimensions(true)
	require.False(t, VerifyBillingDimensions(snapshot, long).Comparable)

	region := testDimensions()
	region.Region = "eu-west-1"
	require.False(t, VerifyBillingDimensions(snapshot, region).Comparable)

	deployment := testDimensions()
	deployment.DeploymentID = "deployment-b"
	require.False(t, VerifyBillingDimensions(snapshot, deployment).Comparable)
}

func TestVerifyBillingDimensionsFailsClosedOnMissingIdentity(t *testing.T) {
	observed := testDimensions()
	legacy := BillingPriceSnapshot{Region: observed.Region, Currency: observed.Currency}

	result := VerifyBillingDimensions(legacy, observed)
	require.False(t, result.Comparable, "legacy snapshot without dimensions must fail closed")
	require.NotEmpty(t, result.Status)

	corrupt := legacy
	corrupt.PricingDimensions = "not-json"
	result = VerifyBillingDimensions(corrupt, observed)
	require.False(t, result.Comparable)
	require.Equal(t, PricingCompareEvidenceUnverified, result.Status)
}

// 冻结条件与探针声明即使"同样缺失"，也不能因为双方都没有声明就判通过。
func TestVerifyBillingDimensionsFailsClosedWhenBothSidesOmitUnitOrDimension(t *testing.T) {
	missingUnit := testDimensions()
	missingUnit.Unit = ""
	result := VerifyBillingDimensions(frozenSnapshotWith(missingUnit), missingUnit)
	require.False(t, result.Comparable)
	require.NotEmpty(t, result.Status)
	require.NotEmpty(t, result.Reason)

	missingDimension := testDimensions()
	missingDimension.PriceDimension = ""
	result = VerifyBillingDimensions(frozenSnapshotWith(missingDimension), missingDimension)
	require.False(t, result.Comparable)
	require.NotEmpty(t, result.Status)
	require.NotEmpty(t, result.Reason)
}
