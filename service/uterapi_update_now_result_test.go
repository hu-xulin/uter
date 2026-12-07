package service

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUterCatalogUpdateNowReportsRealRepricedCount 静态守卫「立即更新」的
// 结果回报：Uter 系列渠道必须走带计数的同步入口并把 applied 填进
// Repriced。历史实现固定回 repriced=0，即使规则已经应用到全部模型，运营
// 在界面上也只会看到 0，从而误判自动更新没有生效。
func TestUterCatalogUpdateNowReportsRealRepricedCount(t *testing.T) {
	source, err := os.ReadFile("channel_pricing_update_now.go")
	require.NoError(t, err)
	text := string(source)

	assert.Contains(t, text, "RunUterAPIUpstreamSyncForChannelWithResult(",
		"the Uter catalog branch must use the counting sync entry point")
	assert.Contains(t, text, "result.Repriced = applied",
		"the applied count must be reported back to the operator")
}
