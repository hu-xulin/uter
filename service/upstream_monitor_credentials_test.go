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
	"github.com/uter-ai/uter/setting/system_setting"
)

func setMonitorOptionForTest(t *testing.T, key, value string) {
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

func setChannelProbeTokenForTest(t *testing.T, channelID int, plain string) {
	t.Helper()
	encrypted, err := common.EncryptSecret(plain)
	require.NoError(t, err)
	setMonitorOptionForTest(t, BillingProbeChannelTokenOption(channelID), encrypted)
}

// 账单腿地址留空时保持生产默认 ServerAddress，绝不隐式替换成本机地址。
func TestBillingProbeBaseURLEmptyFallsBackToServerAddress(t *testing.T) {
	previous := system_setting.ServerAddress
	system_setting.ServerAddress = "https://uter.ai"
	t.Cleanup(func() { system_setting.ServerAddress = previous })
	setChannelProbeTokenForTest(t, 1391, "sk-probe")
	setMonitorOptionForTest(t, UterBillingProbeEnabledOption, "true")
	setMonitorOptionForTest(t, UterBillingProbeBaseURLOption, "   ")

	base, _ := UpstreamBillingProbeCredentialsForChannel(1391)
	assert.Equal(t, "https://uter.ai", base)
}

// 配置候选地址时原样返回（含逗号），由 throughUterChat 按顺序尝试。
func TestBillingProbeBaseURLMultipleCandidates(t *testing.T) {
	previous := system_setting.ServerAddress
	system_setting.ServerAddress = "https://uter.ai"
	t.Cleanup(func() { system_setting.ServerAddress = previous })
	setChannelProbeTokenForTest(t, 1391, "sk-probe")
	setMonitorOptionForTest(t, UterBillingProbeEnabledOption, "1")
	setMonitorOptionForTest(t, UterBillingProbeBaseURLOption,
		"https://uter.ai, http://localhost:3000/")

	base, _ := UpstreamBillingProbeCredentialsForChannel(1391)
	require.Equal(t, "https://uter.ai, http://localhost:3000/", base)
	assert.Equal(t,
		[]string{"https://uter.ai", "http://localhost:3000"},
		throughUterBases(base))
}

// 全局探针令牌已删除：即使历史 option 仍有残留值，渠道未配置令牌时也必须
// fail-closed，绝不能回退到全局令牌或对别的渠道发起扣费请求。
func TestGlobalProbeTokenNeverUsedAsFallback(t *testing.T) {
	previous := system_setting.ServerAddress
	system_setting.ServerAddress = "https://uter.ai"
	t.Cleanup(func() { system_setting.ServerAddress = previous })
	setMonitorOptionForTest(t, UterBillingProbeEnabledOption, "true")
	legacy, err := common.EncryptSecret("sk-legacy-global-token")
	require.NoError(t, err)
	setMonitorOptionForTest(t, UterBillingProbeTokenOption, legacy)

	base, token := UpstreamBillingProbeCredentialsForChannel(1391)
	assert.Equal(t, "https://uter.ai", base)
	assert.Empty(t, token, "channel without its own token must never use the deleted global token")
	assert.False(t, BillingProbeConfiguredForChannel(1391))
}

// 按渠道探针令牌的输入空间矩阵：一个渠道一个密钥，互不串用；未配置/非法 ID/
// 密文损坏一律 fail-closed，不存在任何跨渠道或全局回退。
func TestUpstreamBillingProbeCredentialsForChannelMatrix(t *testing.T) {
	previous := system_setting.ServerAddress
	system_setting.ServerAddress = "https://uter.ai"
	t.Cleanup(func() { system_setting.ServerAddress = previous })
	setMonitorOptionForTest(t, UterBillingProbeEnabledOption, "true")

	// 1392 与 1393 各配一个不同令牌，验证渠道之间互不串用。
	setChannelProbeTokenForTest(t, 1392, "sk-scoped-channel-token")
	setChannelProbeTokenForTest(t, 1393, "sk-other-channel-token")
	// 1394 显式清空、1395 密文损坏。
	setMonitorOptionForTest(t, BillingProbeChannelTokenOption(1394), "   ")
	setMonitorOptionForTest(t, BillingProbeChannelTokenOption(1395), "v2:crypto:deadbeef:not-a-valid-payload")

	cases := []struct {
		name      string
		channelID int
		wantToken string
	}{
		{"channel without token fails closed", 1391, ""},
		{"configured channel uses its own token", 1392, "sk-scoped-channel-token"},
		{"another channel keeps its own token", 1393, "sk-other-channel-token"},
		{"explicitly cleared channel token fails closed", 1394, ""},
		{"corrupt channel token fails closed", 1395, ""},
		{"invalid channel id fails closed", 0, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base, token := UpstreamBillingProbeCredentialsForChannel(tc.channelID)
			assert.Equal(t, tc.wantToken, token)
			assert.Equal(t, tc.wantToken != "", BillingProbeConfiguredForChannel(tc.channelID))
			if tc.channelID > 0 {
				assert.Equal(t, "https://uter.ai", base)
			}
		})
	}
}

// 关闭全链对账后，任何渠道都不得返回令牌或地址，日志退化为静态-only。
func TestBillingProbeDisabledFailsClosed(t *testing.T) {
	setChannelProbeTokenForTest(t, 1391, "sk-probe")
	setMonitorOptionForTest(t, UterBillingProbeEnabledOption, "false")

	base, token := UpstreamBillingProbeCredentialsForChannel(1391)
	assert.Empty(t, base)
	assert.Empty(t, token)
}

// 键名真源：只有正整数渠道 ID 才允许构造 option key。
func TestBillingProbeChannelTokenOptionKeyMatrix(t *testing.T) {
	assert.Equal(t,
		"monitor_setting.billing_probe_token.1391",
		BillingProbeChannelTokenOption(1391))
	assert.Empty(t, BillingProbeChannelTokenOption(0))
	assert.Empty(t, BillingProbeChannelTokenOption(-1))
}
