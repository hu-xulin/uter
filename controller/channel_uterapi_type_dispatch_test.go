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
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestUterAPICreateAndReverifyDispatchByChannelType locks the fix that every
// Uter-API-family create/re-verify path dispatches to the channel's own
// compile-time price writer. Before the fix both paths called channel 64's
// SyncUterAPIChannelPricing / ReverifyUterAPIChannelPricing unconditionally, so
// a type 66 (Uter-Claude) channel wrote its price rows under provider
// "uterapi". isBrandedUterSixPriceProvider("uterapi") is false, so
// setBrandedCardOriginalPrice was skipped, normalized_pricing lost
// card_original_price, and the 优特官方价 batch basis then failed with
// RULE_BASE_PRICE_MISSING for every model (sale price never derived).
//
// The guard is intentionally source-level: it pins the dispatch shape so a
// future refactor cannot silently collapse the three identities back into one
// hard-coded channel-64 entry.
func TestUterAPICreateAndReverifyDispatchByChannelType(t *testing.T) {
	raw, err := os.ReadFile("channel_uterapi.go")
	require.NoError(t, err)
	src := string(raw)

	// Dedicated create + re-verify paths must branch on the channel type.
	for _, marker := range []string{
		"case constant.ChannelTypeUterClaude:",
		"SyncUterClaudeChannelPricing",
		"ReverifyUterClaudeChannelPricing",
		"case constant.ChannelTypeUterGPT:",
		"SyncUterGPTChannelPricing",
		"ReverifyUterGPTChannelPricing",
	} {
		require.Contains(t, src, marker,
			"channel_uterapi.go must dispatch by channel type and keep %q", marker)
	}

	// The old unconditional channel-64 call shapes must be gone. These exact
	// fragments only existed on the broken direct-call paths.
	for _, forbidden := range []string{
		"if count, ratio, resolvedGroup, syncErr := service.SyncUterAPIChannelPricing",
		"written, syncErr := service.ReverifyUterAPIChannelPricing",
		"written, _, _, syncErr := service.SyncUterAPIChannelPricing",
	} {
		require.False(t, strings.Contains(src, forbidden),
			"channel_uterapi.go must not call channel 64's writer unconditionally: %q", forbidden)
	}
}
