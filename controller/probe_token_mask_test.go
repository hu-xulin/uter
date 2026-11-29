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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/service"
)

// 探针令牌掩码锁定：加密存储的密钥必须「先解密再掩码」，页面显示的
// 前 4 后 4 来自用户输入的明文，而不是密文信封的 "v2:" 前缀与 base64 尾部。
func TestMaskSecretOptionForDisplayProbeToken(t *testing.T) {
	withBailianCryptoSecret(t)
	const plain = "uter-probe-token-abcdefgh"

	encrypted, err := common.EncryptSecret(plain)
	require.NoError(t, err)
	require.True(t, common.IsSecretEnvelope(encrypted))

	mask := maskSecretOptionForDisplay(service.UterBillingProbeTokenOption, encrypted)

	// 掩码必须与「明文直接掩码」完全一致：前 4 = 明文前 4，后 4 = 明文后 4。
	assert.Equal(t, common.MaskSecretValue(plain), mask)
	assert.True(t, strings.HasPrefix(mask, "uter"), "mask prefix must come from plaintext")
	assert.True(t, strings.HasSuffix(mask, "efgh"), "mask suffix must come from plaintext")
	// 绝不能出现密文信封前缀，否则就是「密文的掩码」（本次 bug 的表现）。
	assert.False(t, strings.HasPrefix(mask, "v2:"), "ciphertext envelope must not leak into mask")
	assert.NotContains(t, mask, encrypted)
}

// 同类加密密钥（百炼 AccessKeySecret）同样先解密再掩码，保持与派生视图一致。
func TestMaskSecretOptionForDisplayBailianAccessKey(t *testing.T) {
	withBailianCryptoSecret(t)
	const plain = "UTERFAKESECRET0001"

	encrypted, err := common.EncryptSecret(plain)
	require.NoError(t, err)

	mask := maskSecretOptionForDisplay(service.ChannelProviderBailianAccessKeySecretOption, encrypted)
	assert.Equal(t, common.MaskSecretValue(plain), mask)
	assert.False(t, strings.HasPrefix(mask, "v2:"))
}

// 信封损坏 / 密钥轮换时 fail-closed：返回空，不泄露任何密文片段。
func TestMaskSecretOptionForDisplayFailsClosed(t *testing.T) {
	const corrupt = "v2:crypto:deadbeef:not-a-valid-payload"
	mask := maskSecretOptionForDisplay(service.UterBillingProbeTokenOption, corrupt)
	assert.Empty(t, mask)
}

// 历史明文（非信封）仍按普通规则掩码，不泄露原文。
func TestMaskSecretOptionForDisplayLegacyPlaintext(t *testing.T) {
	const plain = "sk-legacy-plaintext-key-1234"
	mask := maskSecretOptionForDisplay(service.UterBillingProbeTokenOption, plain)
	assert.Equal(t, common.MaskSecretValue(plain), mask)
	assert.NotContains(t, mask, plain)
}

// GetOptions 端到端：加密存储的探针令牌通过 GET /api/option/ 下发时，
// 返回的是明文掩码，管理员能核对前后各 4 位且与输入一致。
func TestGetOptionsProbeTokenMaskMatchesPlaintext(t *testing.T) {
	withBailianCryptoSecret(t)
	const plain = "uter-probe-token-abcdefgh"

	encrypted, err := common.EncryptSecret(plain)
	require.NoError(t, err)
	withOptionMap(t, map[string]string{
		service.UterBillingProbeTokenOption: encrypted,
	})

	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/option/", nil)
	GetOptions(context)

	require.Equal(t, http.StatusOK, response.Code)
	options := decodedOptions(t, response.Body.Bytes())
	value, ok := options[service.UterBillingProbeTokenOption]
	require.True(t, ok, "probe token option must still be returned")
	assert.Equal(t, common.MaskSecretValue(plain), value)
	assert.True(t, strings.HasPrefix(value, "uter"))
	assert.False(t, strings.HasPrefix(value, "v2:"))
}
