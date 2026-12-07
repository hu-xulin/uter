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
	"github.com/uter-ai/uter/common"
)

// TestUterBailianCredentialsAreIsolated locks the brand-channel isolation
// contract: type 68 reads only its own credential group and never falls back
// to the legacy bailian group, so two channels cannot share credentials.
func TestUterBailianCredentialsAreIsolated(t *testing.T) {
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })

	// 旧 bailian 凭据组在拆分后不再有导出常量；使用字面键名验证品牌 68
	// 在历史分组有值时仍只读自己的分组。
	common.OptionMap["channel_provider.bailian.api_key"] = "legacy-bailian-key"
	common.OptionMap["channel_provider.bailian.api_url"] = "https://legacy.example.com"
	common.OptionMap[ChannelProviderUterBailianAPIKeyOption] = "brand-68-key"
	common.OptionMap[ChannelProviderUterBailianAPIURLOption] = "https://brand68.example.com"

	brand := UterBailianChannelProviderCredentials()
	assert.Equal(t, "brand-68-key", brand.APIKey)
	assert.Equal(t, "https://brand68.example.com", brand.APIURL)

	// Clearing the brand group must NOT fall back to the legacy group.
	common.OptionMap[ChannelProviderUterBailianAPIKeyOption] = ""
	common.OptionMap[ChannelProviderUterBailianAPIURLOption] = ""
	brand = UterBailianChannelProviderCredentials()
	assert.Empty(t, brand.APIKey)
	assert.Empty(t, brand.APIURL)
}

// TestUterBailianSecretKeysRequireStepUp ensures all brand-68 secret option
// keys are classified as step-up-protected, matching the bailian group.
func TestUterBailianSecretKeysRequireStepUp(t *testing.T) {
	for _, k := range []string{
		ChannelProviderUterBailianPasswordOption,
		ChannelProviderUterBailianAPIKeyOption,
		ChannelProviderUterBailianAccessKeyIDOption,
		ChannelProviderUterBailianAccessKeySecretOption,
	} {
		assert.True(t, IsChannelProviderSecretOptionKey(k), "key %s must be step-up protected", k)
	}
}
