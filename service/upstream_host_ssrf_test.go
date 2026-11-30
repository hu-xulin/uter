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

	"github.com/uter-ai/uter/common"
)

func round2SetOption(t *testing.T, key, value string) {
	t.Helper()
	common.OptionMapRWMutex.Lock()
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	previous, existed := common.OptionMap[key]
	common.OptionMap[key] = value
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		if existed {
			common.OptionMap[key] = previous
		} else {
			delete(common.OptionMap, key)
		}
		common.OptionMapRWMutex.Unlock()
	})
}

// R2-04: a private endpoint is a self-hosted gateway and must never be
// accepted just because it was typed into a channel field.
func TestRound2SSRFRejectsUnauthorizedPrivateEndpoint(t *testing.T) {
	round2SetOption(t, UterRouteUpstreamURLOption, "http://127.0.0.1:8080")
	round2SetOption(t, UterRouteGatewayPolicyOption, "")

	err := ValidateUterRouteFetchEndpoint("http://127.0.0.1:8080")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not authorized")
}

// R2-04: an explicitly authorized self-hosted gateway keeps working, but only
// on its allowlisted address and port.
func TestRound2SSRFAuthorizedGatewayAllowlist(t *testing.T) {
	round2SetOption(t, UterRouteUpstreamURLOption, "http://127.0.0.1:8080")
	round2SetOption(t, UterRouteGatewayPolicyOption,
		`{"enabled":true,"allowed_cidrs":["127.0.0.1/32"],"allowed_ports":[8080]}`)

	require.NoError(t, ValidateUterRouteFetchEndpoint("http://127.0.0.1:8080"))
	assert.Error(t, ValidateUterRouteFetchEndpoint("http://127.0.0.1:8081"),
		"an unlisted port must stay blocked")
}

// R2-04: the configured endpoint is the only legal target; a caller-supplied
// URL cannot redirect the fetch to an arbitrary host.
func TestRound2SSRFRejectsUnconfiguredEndpoint(t *testing.T) {
	round2SetOption(t, UterRouteUpstreamURLOption, "https://api.uter.example.com")
	round2SetOption(t, UterRouteGatewayPolicyOption, "")

	err := ValidateUterRouteFetchEndpoint("http://127.0.0.1:8080")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "configured endpoint")
}

// R2-04: a localhost hostname that resolves into loopback must be treated as
// a self-hosted gateway, not as a public official endpoint.
func TestRound2SSRFRejectsLocalhostHostname(t *testing.T) {
	round2SetOption(t, UterRouteUpstreamURLOption, "https://localhost:8443")
	round2SetOption(t, UterRouteGatewayPolicyOption, "")

	err := ValidateUterRouteFetchEndpoint("https://localhost:8443")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not authorized")
}
