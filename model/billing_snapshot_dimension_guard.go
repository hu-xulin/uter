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
	"errors"
	"strings"

	"github.com/uter-ai/uter/common"
)

// BillingDimensionGuardResult is the fail-closed result of checking that the
// price conditions frozen at billing time match the conditions a monitor
// actually observed. It never produces a discount, markup or quota by itself.
type BillingDimensionGuardResult struct {
	Comparable bool
	Status     string
	Reason     string
	Comparison PricingDimensionComparison
}

// VerifyBillingDimensions compares the dimensions frozen in a billing snapshot
// with the dimensions a monitor observed for the same request. A missing
// frozen identity is not evidence of "standard": it fails closed. Region and
// deployment are part of the identity and must agree as well.
func VerifyBillingDimensions(
	snapshot BillingPriceSnapshot,
	observed ChannelPricingDimensions,
) BillingDimensionGuardResult {
	frozen := channelPricingRowDimensions(ChannelModelPricing{
		Region:           snapshot.Region,
		DeploymentId:     snapshot.DeploymentId,
		Currency:         snapshot.Currency,
		ServiceTier:      "",
		ConditionKey:     "",
		BatchState:       ChannelPricingStateUnknown,
		LongContextState: ChannelPricingStateUnknown,
		PricingUnit:      "",
		PriceDimension:   "",
	})
	if strings.TrimSpace(snapshot.PricingDimensions) != "" {
		var stored ChannelPricingDimensions
		if err := common.UnmarshalJsonStr(snapshot.PricingDimensions, &stored); err != nil {
			return BillingDimensionGuardResult{
				Status: PricingCompareEvidenceUnverified,
				Reason: "frozen pricing dimensions cannot be parsed",
			}
		}
		frozen = stored
	}

	comparison := ComparePricingDimensions(frozen, observed)
	if !comparison.Comparable {
		return BillingDimensionGuardResult{
			Status:     comparison.Status,
			Reason:     comparison.Reason,
			Comparison: comparison,
		}
	}
	if strings.TrimSpace(frozen.Unit) == "" || strings.TrimSpace(frozen.PriceDimension) == "" {
		return BillingDimensionGuardResult{
			Status:     PricingCompareEvidenceUnverified,
			Reason:     "frozen price unit or dimension is undeclared",
			Comparison: comparison,
		}
	}
	return BillingDimensionGuardResult{
		Comparable: true,
		Status:     PricingCompareVerified,
		Comparison: comparison,
	}
}

// ErrBillingDimensionIdentityMissing is returned by callers that must block a
// billed request whose price conditions cannot be identified.
var ErrBillingDimensionIdentityMissing = errors.New("billing price dimension identity is missing")
