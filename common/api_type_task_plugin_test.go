package common

import (
	"testing"

	"github.com/uter-ai/uter/constant"

	"github.com/stretchr/testify/assert"
)

func TestTaskPluginChannelHasNoOrdinaryAPIType(t *testing.T) {
	apiType, ok := ChannelType2APIType(constant.ChannelTypeTaskPlugin)
	assert.Equal(t, -1, apiType)
	assert.False(t, ok)
}

func TestDedicatedUterChannelsUseOwnAPITypeNames(t *testing.T) {
	tests := []struct {
		channelType int
		want        int
	}{
		{constant.ChannelTypeUterAPI, constant.APITypeUterAPI},
		{constant.ChannelTypeUterRoute, constant.APITypeUterRoute},
	}
	for _, test := range tests {
		apiType, ok := ChannelType2APIType(test.channelType)
		assert.True(t, ok)
		assert.Equal(t, test.want, apiType)
	}
}
