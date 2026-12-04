package service

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findDimensionByKey(result *UpstreamMonitorResult, key string) *UpstreamDimension {
	for i := range result.Dimensions {
		if result.Dimensions[i].Key == key {
			return &result.Dimensions[i]
		}
	}
	return nil
}

func TestScoreGenerationFailureDimensionsKeepsVerifiedSignals(t *testing.T) {
	result := &UpstreamMonitorResult{
		Dimensions: []UpstreamDimension{},
		Metrics: UpstreamMetrics{
			ModelsEndpointOK: true,
			ModelAdvertised:  true,
			HTTPStatus:       200,
		},
	}
	chat := &upstreamChatResponse{HTTPStatus: 200, RequestID: "req-generation-timeout"}

	scoreGenerationFailureDimensions(result, chat, errors.New("context deadline exceeded"))

	connectivity := findDimensionByKey(result, DimensionConnectivity)
	require.NotNil(t, connectivity)
	assert.Equal(t, 100, connectivity.Score, "models endpoint + HTTP 200 chat handshake must stay visible")

	availability := findDimensionByKey(result, DimensionAvailability)
	require.NotNil(t, availability)
	assert.Equal(t, 100, availability.Score, "advertised model must stay visible")

	basicChat := findDimensionByKey(result, DimensionBasicChat)
	require.NotNil(t, basicChat)
	assert.Equal(t, 0, basicChat.Score)
	assert.False(t, basicChat.Skipped, "generation failure is a real failure, not an inapplicable probe")
	assert.Equal(t, "最小生成请求失败", basicChat.Summary)

	billing := findDimensionByKey(result, DimensionBilling)
	require.NotNil(t, billing)
	assert.True(t, billing.Skipped)
	assert.Contains(t, billing.Summary, "鉴权与模型列表仍已验证")
}

func TestScoreUnreachableDimensionsStillZeroesAllWhenModelsFail(t *testing.T) {
	result := &UpstreamMonitorResult{Dimensions: []UpstreamDimension{}}
	scoreUnreachableDimensions(result)

	connectivity := findDimensionByKey(result, DimensionConnectivity)
	require.NotNil(t, connectivity)
	assert.Equal(t, 0, connectivity.Score)
	assert.Equal(t, "上游不可达", connectivity.Summary)

	basicChat := findDimensionByKey(result, DimensionBasicChat)
	require.NotNil(t, basicChat)
	assert.True(t, basicChat.Skipped)
}
