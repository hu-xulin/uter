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
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

func withCredentialResolverCatalog(t *testing.T, url string) {
	t.Helper()
	previous := common.OptionMap
	common.OptionMap = map[string]string{UterAPIUpstreamURLOption: url}
	t.Cleanup(func() { common.OptionMap = previous })
}

func credentialResolverCatalogServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/pricing" {
			http.NotFound(writer, request)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":[{"model_name":"claude-a","quota_type":1,"model_ratio":1,"billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 1 + c * 1)","enable_groups":["Claude-kiro"]}],"group_ratio":{"Claude-kiro":0.9,"Claude-max":2.5},"group_display":{"Claude-kiro":{"name":"Claude Code · 经济（不稳定）"},"Claude-max":{"name":"Claude Code · 标准（稳定）"}}}`))
	}))
	t.Cleanup(server.Close)
	return server
}

func TestResolveUterClaudeSlotForGroupMapsDisplayNameToUpstreamKey(t *testing.T) {
	withCredentialResolverCatalog(t, credentialResolverCatalogServer(t).URL)
	credentials := ChannelProviderCredentials{Slots: []ChannelProviderCredentialSlot{{
		ID:    "slot-economy",
		Group: "Claude Code · 经济（不稳定）",
		Keys:  []string{"saved-key"},
		Mode:  "single",
	}}}

	// 创建向导提交的是上游计费 key，系统设置槽位保存的是运营显示名。
	slot, ok := ResolveUterClaudeSlotForGroup(
		context.Background(), credentials, "Claude-kiro")
	require.True(t, ok)
	require.Equal(t, "slot-economy", slot.ID)

	// 存量流程提交显示名时仍应命中同一槽位。
	slot, ok = ResolveUterClaudeSlotForGroup(
		context.Background(), credentials, "Claude Code · 经济（不稳定）")
	require.True(t, ok)
	require.Equal(t, "slot-economy", slot.ID)

	// 其他分组的密钥不得被当前分组借用。
	_, ok = ResolveUterClaudeSlotForGroup(
		context.Background(), credentials, "Claude-max")
	require.False(t, ok)
}

func TestSlotForGroupMatchesSavedLabel(t *testing.T) {
	credentials := ChannelProviderCredentials{Slots: []ChannelProviderCredentialSlot{{
		ID:    "slot-label",
		Group: "Claude-kiro",
		Label: "Claude Code · 经济（不稳定）",
		Mode:  "single",
	}}}
	slot, ok := credentials.SlotForGroup("Claude Code · 经济（不稳定）")
	require.True(t, ok)
	require.Equal(t, "slot-label", slot.ID)
}
