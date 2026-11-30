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
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

// FA-03 (P1): a malformed model_mapping must fail closed. A silent fallback
// to direct name matching turns an unconfirmed alias into a price identity.
func TestFinalAuditMalformedMappingFailsClosed(t *testing.T) {
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute", SourceEndpoint: "https://example.test",
		Models: []UpstreamModelRecord{{
			ModelName: "alias-a", UpstreamModelID: "real-a",
			BillingExpr: "p*1", EnableGroups: []string{"default"},
		}},
	}
	records, err := UterRouteChannelPricingRecordsWithMapping(
		snapshot, 7, []string{"alias-a"}, "default", `{not-json`,
	)
	require.Error(t, err, "a corrupt mapping must be rejected")
	require.Empty(t, records, "no price rows may be derived from a corrupt mapping")
}

// FA-03b (P1): a cyclic mapping must not mint a price row for the unresolved
// request name. The upstream-only model must remain unpriced for the channel.
func TestFinalAuditCyclicMappingFailsClosed(t *testing.T) {
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute", SourceEndpoint: "https://example.test",
		Models: []UpstreamModelRecord{{
			ModelName: "real-a", UpstreamModelID: "real-a",
			BillingExpr: "p*1", EnableGroups: []string{"default"},
		}},
	}
	records, err := UterRouteChannelPricingRecordsWithMapping(
		snapshot, 7, []string{"loop-a"}, "default", `{"loop-a":"loop-b","loop-b":"loop-a"}`,
	)
	require.NoError(t, err)
	require.Empty(t, records, "a cyclic mapping must not produce an auto-billable price row")
}

// FA-05 (P1): the SSRF boundary must be applied to every upstream URL that a
// catalogue fetch can actually request, including a redirect hop. The generic
// adapter validateUterRouteFetchURL currently only parses and cannot reject a
// private redirect target.
func TestFinalAuditFetchURLAdapterRejectsPrivateTarget(t *testing.T) {
	common.OptionMapRWMutex.Lock()
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	previous, existed := common.OptionMap[UterRouteUpstreamURLOption]
	common.OptionMap[UterRouteUpstreamURLOption] = "https://api.route.example.com"
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		if existed {
			common.OptionMap[UterRouteUpstreamURLOption] = previous
		} else {
			delete(common.OptionMap, UterRouteUpstreamURLOption)
		}
		common.OptionMapRWMutex.Unlock()
	})

	parsed, err := url.Parse("https://127.0.0.1:8443/api/pricing")
	require.NoError(t, err)
	err = validateUterRouteFetchURL(parsed)
	require.Error(t, err, "a redirect to a private address must not be accepted")
}
