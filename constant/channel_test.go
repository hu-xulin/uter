package constant

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetChannelBaseURLIsBoundsSafe(t *testing.T) {
	assert.Empty(t, GetChannelBaseURL(ChannelTypeTaskPlugin))
	assert.Empty(t, GetChannelBaseURL(9999))
}

func TestChannelTypeNumbersAreUnique(t *testing.T) {
	all := []int{
		ChannelTypeUnknown,
		ChannelTypeOpenAI,
		ChannelTypeMidjourney,
		ChannelTypeAzure,
		ChannelTypeOllama,
		ChannelTypeMidjourneyPlus,
		ChannelTypeOpenAIMax,
		ChannelTypeOhMyGPT,
		ChannelTypeAILS,
		ChannelTypeAIProxy,
		ChannelTypePaLM,
		ChannelTypeAPI2GPT,
		ChannelTypeAIGC2D,
		ChannelTypeAnthropic,
		ChannelTypeBaidu,
		ChannelTypeZhipu,
		ChannelTypeAli,
		ChannelTypeXunfei,
		ChannelType360,
		ChannelTypeOpenRouter,
		ChannelTypeAIProxyLibrary,
		ChannelTypeFastGPT,
		ChannelTypeTencent,
		ChannelTypeGemini,
		ChannelTypeMoonshot,
		ChannelTypeZhipu_v4,
		ChannelTypePerplexity,
		ChannelTypeLingYiWanWu,
		ChannelTypeAws,
		ChannelTypeCohere,
		ChannelTypeMiniMax,
		ChannelTypeSunoAPI,
		ChannelTypeDify,
		ChannelTypeJina,
		ChannelCloudflare,
		ChannelTypeSiliconFlow,
		ChannelTypeVertexAi,
		ChannelTypeMistral,
		ChannelTypeDeepSeek,
		ChannelTypeMokaAI,
		ChannelTypeVolcEngine,
		ChannelTypeBaiduV2,
		ChannelTypeXinference,
		ChannelTypeXai,
		ChannelTypeCoze,
		ChannelTypeKling,
		ChannelTypeJimeng,
		ChannelTypeVidu,
		ChannelTypeSubmodel,
		ChannelTypeDoubaoVideo,
		ChannelTypeSora,
		ChannelTypeReplicate,
		ChannelTypeCodex,
		ChannelTypeAdvancedCustom,
		ChannelTypeSub2API,
		ChannelTypeUter,
		ChannelTypeTaskPlugin,
		ChannelTypeVLLM,
		ChannelTypeSGLang,
		ChannelTypeUterAPI,
		ChannelTypeUterRoute,
		ChannelTypeUterClaude,
		ChannelTypeUterGPT,
		ChannelTypeUterBailian,
	}

	seen := make(map[int]string, len(all))
	maxType := 0
	for _, channelType := range all {
		if channelType > maxType {
			maxType = channelType
		}
	}
	for _, channelType := range all {
		name := GetChannelTypeName(channelType)
		previous, duplicate := seen[channelType]
		require.False(t, duplicate, "channel types %q and %q share number %d", previous, name, channelType)
		seen[channelType] = name
	}
	assert.Equal(t, 60, ChannelTypeUter)
	assert.Equal(t, 1001, ChannelTypeUterAPI)
	assert.Equal(t, 1002, ChannelTypeUterRoute)
	assert.Equal(t, 1003, ChannelTypeUterClaude)
	assert.Equal(t, 1004, ChannelTypeUterGPT)
	assert.Equal(t, 1005, ChannelTypeUterBailian)
	assert.Equal(t, maxType, ChannelTypeDummy)
	// Branded channels are intentionally outside the built-in base-URL table;
	// their effective base URL comes from configuration, so only the lookup
	// helper (not the slice length) must be safe for the high-number block.
	assert.Empty(t, GetChannelBaseURL(maxType))
	assert.Equal(t, "Uter", GetChannelTypeName(ChannelTypeUter))
	assert.Equal(t, "Uter-API", GetChannelTypeName(ChannelTypeUterAPI))
}

func TestNewAPICompatibleChannelTypes(t *testing.T) {
	assert.True(t, IsNewAPICompatibleChannelType(ChannelTypeUter))
	assert.True(t, IsNewAPICompatibleChannelType(ChannelTypeNewAPI))
	// Dedicated Uter custom channels share the relay transport, not the New API
	// channel classification.
	assert.False(t, IsNewAPICompatibleChannelType(ChannelTypeUterAPI))
	assert.False(t, IsNewAPICompatibleChannelType(ChannelTypeUterRoute))
	assert.False(t, IsNewAPICompatibleChannelType(ChannelTypeAdvancedCustom))
	assert.False(t, IsNewAPICompatibleChannelType(ChannelTypeTaskPlugin))
}

func TestUterRelayProtocolChannelTypes(t *testing.T) {
	assert.True(t, IsUterRelayProtocolChannelType(ChannelTypeNewAPI))
	assert.True(t, IsUterRelayProtocolChannelType(ChannelTypeUterAPI))
	assert.True(t, IsUterRelayProtocolChannelType(ChannelTypeUterRoute))
	assert.False(t, IsUterRelayProtocolChannelType(ChannelTypeAdvancedCustom))
	assert.False(t, IsUterRelayProtocolChannelType(ChannelTypeTaskPlugin))
	assert.False(t, IsUterRelayProtocolChannelType(ChannelTypeAli))
}

func TestCustomPricingChannelTypesAreIndependentOfRelayProtocol(t *testing.T) {
	assert.True(t, IsCustomPricingChannelType(ChannelTypeUterAPI))
	assert.True(t, IsCustomPricingChannelType(ChannelTypeUterRoute))
	// Protocol compatibility must not imply generic pricing-catalogue ownership.
	assert.False(t, IsCustomPricingChannelType(ChannelTypeUter))
	assert.False(t, IsCustomPricingChannelType(ChannelTypeNewAPI))
}

func TestBailianFamilyChannelTypes(t *testing.T) {
	// The independent Uter-Bailian brand (1005) shares the Bailian sync/pricing
	// kernel with the legacy Ali type (17), but must not be confused with the
	// Uter relay family or other custom channels.
	assert.True(t, IsBailianFamilyChannelType(ChannelTypeAli))
	assert.True(t, IsBailianFamilyChannelType(ChannelTypeUterBailian))
	assert.False(t, IsBailianFamilyChannelType(ChannelTypeUterAPI))
	assert.False(t, IsBailianFamilyChannelType(ChannelTypeUterRoute))
	assert.False(t, IsBailianFamilyChannelType(ChannelTypeUterClaude))
	assert.False(t, IsBailianFamilyChannelType(ChannelTypeUterGPT))
	assert.False(t, IsBailianFamilyChannelType(ChannelTypeAdvancedCustom))
	assert.False(t, IsBailianFamilyChannelType(ChannelTypeOpenAI))
	assert.False(t, IsUterRelayProtocolChannelType(ChannelTypeUterBailian))
	assert.False(t, IsUterAPIChannelType(ChannelTypeUterBailian))
	assert.False(t, IsUterClaudeChannelType(ChannelTypeUterBailian))
	assert.False(t, IsUterGPTChannelType(ChannelTypeUterBailian))
	assert.Equal(t, 1005, ChannelTypeUterBailian)
	assert.Equal(t, "Uter-Bailian", GetChannelTypeName(ChannelTypeUterBailian))
}

func TestBailianCustomWizardChannelTypeOnlyMatchesUterBailian(t *testing.T) {
	// Type 17 was reverted to upstream new-api: it stays in the Bailian
	// catalogue family for data compatibility but no longer uses any Uter
	// Bailian wizard/sync customisation.
	assert.False(t, IsBailianCustomWizardChannelType(ChannelTypeAli))
	assert.True(t, IsBailianCustomWizardChannelType(ChannelTypeUterBailian))
	assert.False(t, IsBailianCustomWizardChannelType(ChannelTypeUterAPI))
	assert.False(t, IsBailianCustomWizardChannelType(ChannelTypeUterRoute))
	assert.False(t, IsBailianCustomWizardChannelType(ChannelTypeOpenAI))
}
