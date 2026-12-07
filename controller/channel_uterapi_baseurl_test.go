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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

func TestGenericUterAPICreateNeverUsesDownstreamGroupAsUpstreamGroup(t *testing.T) {
	_, err := resolveGenericUterAPIUpstreamGroup(channelProviderCredentialFill{}, "default")
	require.Error(t, err, "a key without a configured upstream slot must fail closed")
}

func TestUterAPIBaseURLCannotBeOverridden(t *testing.T) {
	previous := common.OptionMap
	common.OptionMap = map[string]string{
		service.ChannelProviderSubscriptionAPIURLOption: "https://settings-uterapi.test",
	}
	t.Cleanup(func() { common.OptionMap = previous })

	formBase := "http://10.0.0.1"
	channel := &model.Channel{
		Type:    constant.ChannelTypeUterAPI,
		BaseURL: &formBase,
	}
	_, err := applyChannelProviderCredentialsDetailed(channel)
	require.NoError(t, err)
	require.NotNil(t, channel.BaseURL)
	assert.Equal(t, "https://settings-uterapi.test", *channel.BaseURL, "form values must not redirect Uter-API keys")
}
