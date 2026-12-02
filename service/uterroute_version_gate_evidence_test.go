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

// The manual_price_protection gate must be backed by the REAL owner-aware
// overwrite rule, not a hardcoded true. A broken rule (one that lets an
// automatic sync replace an operator/batch/approved price) must make the
// probe fail, so the version cannot be activated on a false guarantee.
func TestVersionGateManualProtectionProbeCanFail(t *testing.T) {
	// The shipped rule must actually protect explicit owners and still allow
	// AUTO rows to be refreshed.
	require.True(t, model.ManualPriceProtectionIntact(),
		"the production owner rule must protect operator/batch/approved prices")

	// Probe the same contract with a deliberately broken replaceable rule.
	// If the gate were hardcoded true this could never be observed.
	assert.False(t, model.PricingOwnerProtectionIntact(
		func(owner, raw string) bool { return true },
	), "a rule that replaces every owner must fail the protection probe")
	assert.False(t, model.PricingOwnerProtectionIntact(
		func(owner, raw string) bool { return owner == model.ChannelPricingOwnerAuto },
	), "a rule that loses the manual-source guard must fail the probe")
}

// The auto_verify gate must reflect a wired verification implementation, not
// a constant. Detaching the implementation must flip the gate to false.
func TestVersionGateAutoVerifyDetectsDetachedVerification(t *testing.T) {
	records := []model.ChannelOfficialPricingRecord{{
		ChannelId: 7, Provider: "uterroute", ModelProvider: "uterroute",
		ModelName: "m-a", Currency: "USD",
		NormalizedPricing: `{"currency":"USD","unit":"per_1m_token","tiers":[{"range_name":"base"}]}`,
		InternalPricing:   `{"mode":"per_1m_token","input_per_million_usd":1,"source":"uterroute-official"}`,
		Source:            "uterroute-official", FetchedAt: 1,
	}}
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute", PricingVersion: "v1",
		Models: []UpstreamModelRecord{{UpstreamModelID: "m-a", ModelName: "m-a"}},
	}

	gate := func(name string) bool {
		for _, c := range buildVersionChecks(records, snapshot) {
			if c.Name == name {
				return c.Passed
			}
		}
		return false
	}
	require.True(t, gate("auto_verify"), "a wired verification implementation must pass the gate")
	require.True(t, gate("manual_price_protection"), "an intact owner rule must pass the gate")

	previous := autoVerifyRunner
	autoVerifyRunner = nil
	t.Cleanup(func() { autoVerifyRunner = previous })
	assert.False(t, gate("auto_verify"),
		"a detached auto-verify implementation must fail the version gate")
}
