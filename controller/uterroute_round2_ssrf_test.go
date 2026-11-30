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
package controller

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/service"
)

func round2SetOptionMap(t *testing.T, key, value string) {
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

// R2-04 integration: a private endpoint with no administrator authorization
// must be refused by the production sync entry, before any request is made.
func TestRound2SyncUterRouteRejectsUnauthorizedPrivateEndpoint(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	const endpoint = "http://127.0.0.1:9"
	round2SetOptionMap(t, service.UterRouteUpstreamURLOption, endpoint)
	round2SetOptionMap(t, service.UterRouteGatewayPolicyOption, "")
	ch := auditUpsertChannel(t, "ssrf private", constant.ChannelTypeUterRoute, endpoint, "billable-a")

	_, success, message := auditSyncResponse(t, fmt.Sprintf(`{"channel_id":%d}`, ch.Id))

	require.False(t, success, "an unauthorized private endpoint must not be fetched")
	assert.Contains(t, message, "not authorized", message)
}
