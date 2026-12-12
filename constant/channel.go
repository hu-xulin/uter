package constant

const (
	ChannelTypeUnknown        = 0
	ChannelTypeOpenAI         = 1
	ChannelTypeMidjourney     = 2
	ChannelTypeAzure          = 3
	ChannelTypeOllama         = 4
	ChannelTypeMidjourneyPlus = 5
	ChannelTypeOpenAIMax      = 6
	ChannelTypeOhMyGPT        = 7
	ChannelTypeAILS           = 9
	ChannelTypeAIProxy        = 10
	ChannelTypePaLM           = 11
	ChannelTypeAPI2GPT        = 12
	ChannelTypeAIGC2D         = 13
	ChannelTypeAnthropic      = 14
	ChannelTypeBaidu          = 15
	ChannelTypeZhipu          = 16
	ChannelTypeAli            = 17
	ChannelTypeXunfei         = 18
	ChannelType360            = 19
	ChannelTypeOpenRouter     = 20
	ChannelTypeAIProxyLibrary = 21
	ChannelTypeFastGPT        = 22
	ChannelTypeTencent        = 23
	ChannelTypeGemini         = 24
	ChannelTypeMoonshot       = 25
	ChannelTypeZhipu_v4       = 26
	ChannelTypePerplexity     = 27
	ChannelTypeLingYiWanWu    = 31
	ChannelTypeAws            = 33
	ChannelTypeCohere         = 34
	ChannelTypeMiniMax        = 35
	ChannelTypeSunoAPI        = 36
	ChannelTypeDify           = 37
	ChannelTypeJina           = 38
	ChannelCloudflare         = 39
	ChannelTypeSiliconFlow    = 40
	ChannelTypeVertexAi       = 41
	ChannelTypeMistral        = 42
	ChannelTypeDeepSeek       = 43
	ChannelTypeMokaAI         = 44
	ChannelTypeVolcEngine     = 45
	ChannelTypeBaiduV2        = 46
	ChannelTypeXinference     = 47
	ChannelTypeXai            = 48
	ChannelTypeCoze           = 49
	ChannelTypeKling          = 50
	ChannelTypeJimeng         = 51
	ChannelTypeVidu           = 52
	ChannelTypeSubmodel       = 53
	ChannelTypeDoubaoVideo    = 54
	ChannelTypeSora           = 55
	ChannelTypeReplicate      = 56
	ChannelTypeCodex          = 57
	ChannelTypeAdvancedCustom = 58
	ChannelTypeSub2API        = 59
	ChannelTypeUter           = 60              // 中继到 Uter.ai 实例；Uter 自有网关协议
	ChannelTypeNewAPI         = ChannelTypeUter // 兼容上游 rc.38+ 的同类中继渠道命名
	ChannelTypeTaskPlugin     = 61              // 上游同样定义为 61
	ChannelTypeVLLM           = 62              // 采用上游编号（rc.38+ 起上游为 62）
	ChannelTypeSGLang         = 63              // 采用上游编号（rc.38+ 起上游为 63）
	// Uter-owned branded channels use a dedicated high-number block (1001-1005)
	// instead of the legacy 64-68 range. The legacy numbers collided visually
	// with channel ids shown in the admin Channels page, so operators could not
	// tell "type 64" apart from "channel #64". Keep this block reserved for
	// Uter-managed wizards; upstream built-in types stop at 63.
	//
	// ChannelTypeUterAPI is the dedicated Uter-API gateway channel. Its pricing
	// catalogue has its own adapter and never shares an identifier with the
	// generic Uter relay channel (60).
	ChannelTypeUterAPI = 1001
	// ChannelTypeUterRoute is the dedicated Uter Route gateway channel with its
	// own pricing catalogue adapter.
	ChannelTypeUterRoute = 1002
	// ChannelTypeUterClaude and ChannelTypeUterGPT are independent branded
	// channels built on the Uter-API catalogue. They share the relay transport
	// and pricing kernel but keep isolated provider/cost-rate identities.
	ChannelTypeUterClaude = 1003
	ChannelTypeUterGPT    = 1004
	// ChannelTypeUterBailian is the independent branded channel built on the
	// Alibaba Bailian (Model Studio) catalogue. Like Uter-Claude / Uter-GPT it
	// owns a distinct type number, credential group and display identity while
	// reusing the Bailian sync/pricing kernel. It never inherits the generic
	// ChannelTypeAli semantics implicitly: every Bailian code path must opt in
	// through IsBailianFamilyChannelType.
	ChannelTypeUterBailian = 1005
	// ChannelTypeDummy is the upper bound used by the channel-type loops in
	// controller/model.go. It must cover every supported channel type.
	ChannelTypeDummy = ChannelTypeUterBailian
)

// IsBailianFamilyChannelType保留历史数据家族语义：17 是遗留 Ali 类型，1005 是
// 独立 Uter-Bailian 品牌。它只用于识别仍需按百炼家族解释的存量数据；UI 流程、
// 目录同步、定价分派和 host 兜底一律不得用它把 17 带入百炼路径，应改用
// IsBailianCustomWizardChannelType。
func IsBailianFamilyChannelType(channelType int) bool {
	return channelType == ChannelTypeAli || channelType == ChannelTypeUterBailian
}

// IsBailianCustomWizardChannelType reports whether a channel keeps the
// Uter-specific Bailian customization: dedicated six-step wizard, official
// catalog sync and draft auto-provision. Only the independent Uter-Bailian
// brand (1005) keeps it. Legacy Ali (17) was reverted to the upstream new-api
// four-step flow, so it is deliberately excluded even though it stays in the
// Bailian catalogue family for provider identity, credential group and
// base-URL normalization.
//
// Use this helper for UI/flow/catalog-sync gating. Keep IsBailianFamilyChannelType
// for data-identity paths that must still cover type 17.
func IsBailianCustomWizardChannelType(channelType int) bool {
	return channelType == ChannelTypeUterBailian
}

// IsNewAPICompatibleChannelType reports only the generic New API relay
// channel (type 60). Uter-API and Uter Route are dedicated custom channels:
// they share the Uter relay transport but must never be classified as New API
// channels for pricing, catalogue or plugin default semantics.
func IsNewAPICompatibleChannelType(channelType int) bool {
	return channelType == ChannelTypeNewAPI
}

// IsUterRelayProtocolChannelType reports whether a channel uses the Uter relay
// transport. The transport shape is shared with New API for compatibility, but
// Uter-API and Uter Route keep independent pricing catalogues and must not
// inherit generic New API defaults.
func IsUterRelayProtocolChannelType(channelType int) bool {
	return channelType == ChannelTypeNewAPI ||
		channelType == ChannelTypeUterAPI ||
		channelType == ChannelTypeUterRoute ||
		channelType == ChannelTypeUterClaude ||
		channelType == ChannelTypeUterGPT
}

// IsUterAPIChannelType identifies only the independent Uter-API channel (1001).
func IsUterAPIChannelType(channelType int) bool {
	return channelType == ChannelTypeUterAPI
}

// IsUterClaudeChannelType identifies only the independent Uter-Claude channel (1003).
func IsUterClaudeChannelType(channelType int) bool {
	return channelType == ChannelTypeUterClaude
}

// IsUterGPTChannelType identifies only the independent Uter-GPT channel (1004).
func IsUterGPTChannelType(channelType int) bool {
	return channelType == ChannelTypeUterGPT
}

// IsCustomPricingChannelType reports whether a channel has its own pricing
// adapter instead of the generic New API /api/pricing catalogue. This must stay
// independent of IsUterRelayProtocolChannelType so relay transport compatibility
// is never mistaken for pricing-catalogue ownership.
func IsCustomPricingChannelType(channelType int) bool {
	return channelType == ChannelTypeUterAPI ||
		channelType == ChannelTypeUterRoute ||
		channelType == ChannelTypeUterClaude ||
		channelType == ChannelTypeUterGPT
}

// IsAdvancedCustomChannelType reports whether the channel type behaves like an
// "Advanced Custom" channel (type 58) for routing, billing, pricing, model
// preview and constraint purposes.
func IsAdvancedCustomChannelType(channelType int) bool {
	return channelType == ChannelTypeAdvancedCustom ||
		channelType == ChannelTypeVLLM ||
		channelType == ChannelTypeSGLang
}

// IsAdvancedCustomChannel 是上游的等价入口（上游把 vLLM / SGLang 也归入高级自定义
// 的处理链路），二者实现一致。
func IsAdvancedCustomChannel(channelType int) bool {
	return IsAdvancedCustomChannelType(channelType)
}

// ChannelBaseURLs 保存各渠道类型的内置默认 Base URL。
// 非空值会通过 /api/channel/default_base_urls 下发到前端，作为渠道表单的 API 地址占位提示。
var ChannelBaseURLs = []string{
	"",                                    // 0
	"https://api.openai.com",              // 1
	"https://oa.api2d.net",                // 2
	"",                                    // 3
	"http://localhost:11434",              // 4
	"https://api.openai-sb.com",           // 5
	"https://api.openaimax.com",           // 6
	"https://api.ohmygpt.com",             // 7
	"",                                    // 8
	"https://api.caipacity.com",           // 9
	"https://api.aiproxy.io",              // 10
	"",                                    // 11
	"https://api.api2gpt.com",             // 12
	"https://api.aigc2d.com",              // 13
	"https://api.anthropic.com",           // 14
	"https://aip.baidubce.com",            // 15
	"https://open.bigmodel.cn",            // 16
	"https://dashscope.aliyuncs.com",      // 17
	"",                                    // 18
	"https://api.360.cn",                  // 19
	"https://openrouter.ai/api",           // 20
	"https://api.aiproxy.io",              // 21
	"https://fastgpt.run/api/openapi",     // 22
	"https://hunyuan.tencentcloudapi.com", //23
	"https://generativelanguage.googleapis.com", //24
	"https://api.moonshot.cn",                   //25
	"https://open.bigmodel.cn",                  //26
	"https://api.perplexity.ai",                 //27
	"",                                          //28
	"",                                          //29
	"",                                          //30
	"https://api.lingyiwanwu.com",               //31
	"",                                          //32
	"",                                          //33
	"https://api.cohere.ai",                     //34
	"https://api.minimax.chat",                  //35
	"",                                          //36
	"https://api.dify.ai",                       //37
	"https://api.jina.ai",                       //38
	"https://api.cloudflare.com",                //39
	"https://api.siliconflow.cn",                //40
	"",                                          //41
	"https://api.mistral.ai",                    //42
	"https://api.deepseek.com",                  //43
	"https://api.moka.ai",                       //44
	"https://ark.cn-beijing.volces.com",         //45
	"https://qianfan.baidubce.com",              //46
	"",                                          //47
	"https://api.x.ai",                          //48
	"https://api.coze.cn",                       //49
	"https://api.klingai.com",                   //50
	"https://visual.volcengineapi.com",          //51
	"https://api.vidu.cn",                       //52
	"https://llm.submodel.ai",                   //53
	"https://ark.cn-beijing.volces.com",         //54
	"https://api.openai.com",                    //55
	"https://api.replicate.com",                 //56
	"https://chatgpt.com",                       //57
	"",                                          //58
	"",                                          //59
	"",                                          //60 NewAPI / Uter 中继（地址由用户填写）
	"",                                          //61 TaskPlugin
	// 62 vLLM / 63 SGLang 不给默认地址。这两类是自托管推理服务，默认指向
	// localhost 会让「渠道地址留空」变成一次静默的本地探测：管理员以为没配地址
	// 用不了，实际请求带着渠道密钥打到了 localhost:8000/30000，并把探到的版本、
	// 模型列表当成该渠道的真实状态展示。留空则由地址校验明确拒绝。
	"", //62 vLLM
	"", //63 SGLang
}

// Uter-owned branded channels live in a high-number block (1001-1005), far
// beyond the built-in base-URL table. They never use a hard-coded upstream
// endpoint: the address comes from system configuration or the channel form.
var channelBaseURLOverrides = map[int]string{
	ChannelTypeUterAPI:     "",
	ChannelTypeUterRoute:   "",
	ChannelTypeUterClaude:  "",
	ChannelTypeUterGPT:     "",
	ChannelTypeUterBailian: "",
}

func GetChannelBaseURL(channelType int) string {
	if url, ok := channelBaseURLOverrides[channelType]; ok {
		return url
	}
	if channelType < 0 || channelType >= len(ChannelBaseURLs) {
		return ""
	}
	return ChannelBaseURLs[channelType]
}

var ChannelTypeNames = map[int]string{
	ChannelTypeUnknown:        "Unknown",
	ChannelTypeOpenAI:         "OpenAI",
	ChannelTypeMidjourney:     "Midjourney",
	ChannelTypeAzure:          "Azure",
	ChannelTypeOllama:         "Ollama",
	ChannelTypeMidjourneyPlus: "MidjourneyPlus",
	ChannelTypeOpenAIMax:      "OpenAIMax",
	ChannelTypeOhMyGPT:        "OhMyGPT",
	ChannelTypeAILS:           "AILS",
	ChannelTypeAIProxy:        "AIProxy",
	ChannelTypePaLM:           "PaLM",
	ChannelTypeAPI2GPT:        "API2GPT",
	ChannelTypeAIGC2D:         "AIGC2D",
	ChannelTypeAnthropic:      "Anthropic",
	ChannelTypeBaidu:          "Baidu",
	ChannelTypeZhipu:          "Zhipu",
	ChannelTypeAli:            "Ali",
	ChannelTypeXunfei:         "Xunfei",
	ChannelType360:            "360",
	ChannelTypeOpenRouter:     "OpenRouter",
	ChannelTypeAIProxyLibrary: "AIProxyLibrary",
	ChannelTypeFastGPT:        "FastGPT",
	ChannelTypeTencent:        "Tencent",
	ChannelTypeGemini:         "Gemini",
	ChannelTypeMoonshot:       "Moonshot",
	ChannelTypeZhipu_v4:       "ZhipuV4",
	ChannelTypePerplexity:     "Perplexity",
	ChannelTypeLingYiWanWu:    "LingYiWanWu",
	ChannelTypeAws:            "AWS",
	ChannelTypeCohere:         "Cohere",
	ChannelTypeMiniMax:        "MiniMax",
	ChannelTypeSunoAPI:        "SunoAPI",
	ChannelTypeDify:           "Dify",
	ChannelTypeJina:           "Jina",
	ChannelCloudflare:         "Cloudflare",
	ChannelTypeSiliconFlow:    "SiliconFlow",
	ChannelTypeVertexAi:       "VertexAI",
	ChannelTypeMistral:        "Mistral",
	ChannelTypeDeepSeek:       "DeepSeek",
	ChannelTypeMokaAI:         "MokaAI",
	ChannelTypeVolcEngine:     "VolcEngine",
	ChannelTypeBaiduV2:        "BaiduV2",
	ChannelTypeXinference:     "Xinference",
	ChannelTypeXai:            "xAI",
	ChannelTypeCoze:           "Coze",
	ChannelTypeKling:          "Kling",
	ChannelTypeJimeng:         "Jimeng",
	ChannelTypeVidu:           "Vidu",
	ChannelTypeSubmodel:       "Submodel",
	ChannelTypeDoubaoVideo:    "DoubaoVideo",
	ChannelTypeSora:           "Sora",
	ChannelTypeReplicate:      "Replicate",
	ChannelTypeCodex:          "ChatGPT Subscription (Codex)",
	ChannelTypeAdvancedCustom: "Advanced Custom",
	ChannelTypeSub2API:        "Sub2API",
	ChannelTypeUter:           "Uter",
	ChannelTypeTaskPlugin:     "Task Plugin",
	ChannelTypeVLLM:           "vLLM",
	ChannelTypeSGLang:         "SGLang",
	ChannelTypeUterAPI:        "Uter-API",
	ChannelTypeUterRoute:      "Uter-Router",
	ChannelTypeUterClaude:     "Uter-Claude",
	ChannelTypeUterGPT:        "Uter-GPT",
	ChannelTypeUterBailian:    "Uter-Bailian",
}

func GetChannelTypeName(channelType int) string {
	if name, ok := ChannelTypeNames[channelType]; ok {
		return name
	}
	return "Unknown"
}

type ChannelSpecialBase struct {
	ClaudeBaseURL string
	OpenAIBaseURL string
}

var ChannelSpecialBases = map[string]ChannelSpecialBase{
	"glm-coding-plan": {
		ClaudeBaseURL: "https://open.bigmodel.cn/api/anthropic",
		OpenAIBaseURL: "https://open.bigmodel.cn/api/coding/paas/v4",
	},
	"glm-coding-plan-international": {
		ClaudeBaseURL: "https://api.z.ai/api/anthropic",
		OpenAIBaseURL: "https://api.z.ai/api/coding/paas/v4",
	},
	"kimi-coding-plan": {
		ClaudeBaseURL: "https://api.kimi.com/coding",
		OpenAIBaseURL: "https://api.kimi.com/coding/v1",
	},
	"doubao-coding-plan": {
		ClaudeBaseURL: "https://ark.cn-beijing.volces.com/api/coding",
		OpenAIBaseURL: "https://ark.cn-beijing.volces.com/api/coding/v3",
	},
}
