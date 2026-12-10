package controller

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/service"
)

// 五个托管品牌渠道在 System Settings → Channels 各有独立凭证分区。前端
// buildChannelProviderCredentialMasks 视图必须五分区齐全：渠道创建向导只消费
// 这份视图来回显「已存密钥掩码」，缺分区会让 Claude/GPT 的密钥框没有任何
// 掩码回显与提示（subscription 却正常）。此测试锁定五分区契约。
func TestBuildChannelProviderMaskViewIncludesAllFiveBrands(t *testing.T) {
	const plainKey = "dev-uter-plaintext-placeholder"

	// 给 Claude / GPT / subscription 三个分区各写一条顶层 api_key 和一个槽位，
	// 槽位元数据带 group，便于断言分组掩码逐行回显。
	slots := `[{"id":"slot-claude","group":"Claude-kiro","mode":"single"}]`
	withOptionMap(t, map[string]string{
		service.ChannelProviderSubscriptionAPIKeyOption:                                          plainKey,
		service.ChannelProviderUterClaudeAPIKeyOption:                                            plainKey,
		service.ChannelProviderUterGPTAPIKeyOption:                                               plainKey,
		service.ChannelProviderUterClaudePasswordOption:                                          "plain-password",
		service.ChannelProviderUterGPTPasswordOption:                                             "plain-password",
		service.ChannelProviderCredentialSlotsOptionKey(service.ChannelProviderUterClaudePrefix): slots,
		service.ChannelProviderCredentialSlotsOptionKey(service.ChannelProviderUterGPTPrefix):    slots,
		"channel_provider.uterclaude.slot_slot-claude_api_key":                                   plainKey,
		"channel_provider.utergpt.slot_slot-claude_api_key":                                      plainKey,
	})

	type maskGroup struct {
		Password string `json:"password"`
		APIKey   string `json:"api_key"`
		Slots    []struct {
			ID     string `json:"id"`
			APIKey string `json:"api_key"`
		} `json:"slots"`
	}
	var view map[string]maskGroup
	require.NoError(t, json.Unmarshal([]byte(buildChannelProviderMaskViewValue()), &view))

	for _, group := range []string{
		service.ChannelProviderFeaturedPrefix,
		service.ChannelProviderSubscriptionPrefix,
		service.ChannelProviderUterClaudePrefix,
		service.ChannelProviderUterGPTPrefix,
		service.ChannelProviderUterBailianPrefix,
	} {
		prefix := group[len("channel_provider."):]
		require.Contains(t, view, prefix, "掩码视图缺少分区 %s", prefix)
	}

	for _, prefix := range []string{"uterclaude", "utergpt"} {
		g := view[prefix]
		assert.NotEmpty(t, g.APIKey, "%s 分区必须回显 api_key 掩码", prefix)
		assert.NotContains(t, g.APIKey, plainKey, "%s api_key 掩码不得泄露明文", prefix)
		assert.NotEmpty(t, g.Password, "%s 分区必须回显 password 掩码", prefix)
		assert.NotContains(t, g.Password, "plain-password", "%s password 掩码不得泄露明文", prefix)
		require.Len(t, g.Slots, 1, "%s 分区必须回显槽位掩码", prefix)
		assert.Equal(t, "slot-claude", g.Slots[0].ID)
		assert.NotEmpty(t, g.Slots[0].APIKey)
		assert.NotContains(t, g.Slots[0].APIKey, plainKey)
	}
}
