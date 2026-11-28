package channel_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/relay/channel/baidu"
	"github.com/uter-ai/uter/relay/channel/cloudflare"
	"github.com/uter-ai/uter/relay/channel/cohere"
	"github.com/uter-ai/uter/relay/channel/dify"
	"github.com/uter-ai/uter/relay/channel/jina"
	"github.com/uter-ai/uter/relay/channel/mistral"
	"github.com/uter-ai/uter/relay/channel/mokaai"
	"github.com/uter-ai/uter/relay/channel/palm"
	"github.com/uter-ai/uter/relay/channel/tencent"
	"github.com/uter-ai/uter/relay/channel/xunfei"
	"github.com/uter-ai/uter/relay/channel/zhipu"
	"github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relaykit/dto"
)

// TestClaudeConvertContractNeverPanics guards a real crash path: a client
// sending a Claude-format /v1/messages request to a channel whose upstream
// cannot serve it must get a clean error, never a server panic. Eleven adaptors
// previously called panic("implement me") in ConvertClaudeRequest.
//
// cloudflare and mistral are OpenAI-compatible and must produce a converted
// request; the other nine use native upstream protocols and must fail closed
// with a descriptive error (no panic, no silently wrong request body).
func TestClaudeConvertContractNeverPanics(t *testing.T) {
	gin.SetMode(gin.TestMode)

	type adaptorCase struct {
		name             string
		convert          func(*gin.Context, *common.RelayInfo, *dto.ClaudeRequest) (any, error)
		expectConverted  bool
		expectErrContain string
	}

	claudeReq := &dto.ClaudeRequest{
		Model: "some-model",
		Messages: []dto.ClaudeMessage{
			{Role: "user", Content: "hello"},
		},
	}

	cases := []adaptorCase{
		// OpenAI-compatible: must convert, not error.
		{name: "cloudflare", convert: (&cloudflare.Adaptor{}).ConvertClaudeRequest, expectConverted: true},
		{name: "mistral", convert: (&mistral.Adaptor{}).ConvertClaudeRequest, expectConverted: true},
		// Native protocols: must fail closed with a descriptive message.
		{name: "cohere", convert: (&cohere.Adaptor{}).ConvertClaudeRequest, expectErrContain: "/v1/messages"},
		{name: "baidu", convert: (&baidu.Adaptor{}).ConvertClaudeRequest, expectErrContain: "/v1/messages"},
		{name: "mokaai", convert: (&mokaai.Adaptor{}).ConvertClaudeRequest, expectErrContain: "/v1/messages"},
		{name: "xunfei", convert: (&xunfei.Adaptor{}).ConvertClaudeRequest, expectErrContain: "/v1/messages"},
		{name: "tencent", convert: (&tencent.Adaptor{}).ConvertClaudeRequest, expectErrContain: "/v1/messages"},
		{name: "zhipu", convert: (&zhipu.Adaptor{}).ConvertClaudeRequest, expectErrContain: "/v1/messages"},
		{name: "jina", convert: (&jina.Adaptor{}).ConvertClaudeRequest, expectErrContain: "/v1/messages"},
		{name: "dify", convert: (&dify.Adaptor{}).ConvertClaudeRequest, expectErrContain: "/v1/messages"},
		{name: "palm", convert: (&palm.Adaptor{}).ConvertClaudeRequest, expectErrContain: "/v1/messages"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest("POST", "/v1/messages", nil)
			ctx.Set(constant.ContextKeyOriginalModel, "some-model")

			info := &common.RelayInfo{
				OriginModelName: "some-model",
				ChannelMeta: &common.ChannelMeta{
					UpstreamModelName: "some-model",
				},
			}

			var out any
			var err error
			require.NotPanics(t, func() {
				out, err = tc.convert(ctx, info, claudeReq)
			}, "%s ConvertClaudeRequest must never panic", tc.name)

			if tc.expectConverted {
				require.NoError(t, err, "%s should convert Claude request via OpenAI-compatible adapter", tc.name)
				require.NotNil(t, out, "%s should produce a request body", tc.name)
				return
			}
			require.Error(t, err, "%s native protocol must fail closed", tc.name)
			require.Contains(t, err.Error(), tc.expectErrContain,
				"%s error should name the unsupported endpoint", tc.name)
			require.Nil(t, out, "%s must not emit a request body when unsupported", tc.name)
		})
	}
}
