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
package middleware

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Every new mirror config panel route must be declared in BOTH the router and
// the access-token scope table. These tests lock the scope half; adding a
// router route without a scope entry must fail here.
func TestMirrorConfigAccessTokenScopes(t *testing.T) {
	cases := []struct {
		key   string
		scope string
	}{
		{"POST /api/ratio_sync/bailian/v2/billing-source", "option:write"},
		{"POST /api/ratio_sync/bailian/v2/override", "option:write"},
		{"DELETE /api/ratio_sync/bailian/v2/override/:entry_id", "option:write"},
		{"GET /api/ratio_sync/uterroute/mirror-mode", "option:read"},
		{"POST /api/ratio_sync/uterroute/mirror-mode", "option:write"},
		{"GET /api/ratio_sync/uter/mirror-mode", "option:read"},
		{"POST /api/ratio_sync/uter/mirror-mode", "option:write"},
	}
	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			rule, ok := AccessTokenRouteRule(tc.key)
			require.True(t, ok, "missing access token scope for %s", tc.key)
			require.Equal(t, "scope", rule.Kind())
			require.Equal(t, tc.scope, rule.Scope())
		})
	}
}
