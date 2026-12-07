package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

func TestInheritOmittedChannelFieldsValidatesPersistedProvider(t *testing.T) {
	baseURL := "https://dashscope.aliyuncs.com"
	origin := &model.Channel{
		Id: 101, Type: constant.ChannelTypeUterBailian, Name: "Bailian",
		BaseURL: &baseURL, Key: "sk-bailian", Models: "qwen-plus",
		Group: "default",
	}
	patch := PatchChannel{Channel: model.Channel{Id: 101}}
	inheritOmittedChannelFields(&patch, origin, map[string]any{"id": float64(101)})

	assert.Equal(t, constant.ChannelTypeUterBailian, patch.Type)
	assert.Equal(t, baseURL, patch.GetBaseURL())
	assert.Equal(t, "sk-bailian", patch.Key)
	assert.Equal(t, "qwen-plus", patch.Models)
	require.NoError(t, validateChannel(&patch.Channel, false),
		"partial edit must validate the effective Bailian endpoint, not zero-value Type=0")
}

func TestInheritOmittedChannelFieldsDoesNotMaskExplicitEmptyBaseURL(t *testing.T) {
	baseURL := "https://dashscope.aliyuncs.com"
	empty := ""
	origin := &model.Channel{
		Id: 102, Type: constant.ChannelTypeUterBailian, Name: "Bailian",
		BaseURL: &baseURL, Key: "sk-bailian", Models: "qwen-plus",
	}
	patch := PatchChannel{Channel: model.Channel{Id: 102, BaseURL: &empty}}
	inheritOmittedChannelFields(&patch, origin, map[string]any{"base_url": ""})

	require.NotNil(t, patch.BaseURL)
	assert.Empty(t, *patch.BaseURL)
	err := validateChannel(&patch.Channel, false)
	require.Error(t, err, "an explicitly cleared Bailian endpoint must fail validation")
	assert.Contains(t, err.Error(), "base URL cannot be empty")
}
