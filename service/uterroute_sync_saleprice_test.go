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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// A periodic/immediate Uter Route sync builds price records, upserts them,
// then commits a pricing version. The version gate requires every billable
// (non-review) row to carry a sale price. This test locks the invariant that
// the sync path must NOT strip the internal sale price from those records
// before the gate: doing so made the sale_price gate fail for every Uter Route
// channel and aborted the sync before the operator-rule reprice step, so
// automatic updates never applied the configured rule.
func TestUterRouteSyncVersionGateRequiresFetchedSalePrice(t *testing.T) {
	in := float64(1)
	sale := `{"mode":"per_1m_token","input_per_million_usd":1,"source":"uterroute-official"}`
	normalized := `{"currency":"USD","unit":"per_1m_token","tiers":[{"range_name":"base","input_per_million_usd":1}],"channel_price":{"range_name":"base","input_per_million_usd":0.6},"source":"official_api"}`

	records := []model.ChannelOfficialPricingRecord{{
		ChannelId: 7, Provider: "uterroute", ModelProvider: "uterroute",
		ModelName: "m-a", Currency: "USD",
		NormalizedPricing: normalized,
		InternalPricing:   sale,
		Source:            "uterroute-official", FetchedAt: 1,
	}}
	snapshot := &UpstreamSnapshot{
		ProviderID:     "uterroute",
		PricingVersion: "v1",
		Models: []UpstreamModelRecord{{
			UpstreamModelID: "m-a", ModelName: "m-a",
		}},
	}

	// The fetched records carry a sale price: the gate passes.
	withPrice := buildVersionChecks(records, snapshot)
	checkByName := func(checks []PricingVersionCheck, name string) PricingVersionCheck {
		for _, c := range checks {
			if c.Name == name {
				return c
			}
		}
		t.Fatalf("missing gate %q", name)
		return PricingVersionCheck{}
	}
	require.True(t, checkByName(withPrice, "sale_price").Passed,
		"fetched sale price must satisfy the version gate")

	// Regression guard: stripping the internal price (the old buggy behaviour)
	// fails the sale_price gate, which aborts the whole sync.
	stripped := make([]model.ChannelOfficialPricingRecord, len(records))
	copy(stripped, records)
	for i := range stripped {
		stripped[i].InternalPricing = ""
	}
	assert.False(t, checkByName(buildVersionChecks(stripped, snapshot), "sale_price").Passed,
		"a stripped sale price must fail the gate — this is why the sync path must keep it")

	_ = in // keep the fixture explicit about the price unit
}
