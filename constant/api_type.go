package constant

const (
	APITypeOpenAI = iota
	APITypeAnthropic
	APITypePaLM
	APITypeBaidu
	APITypeZhipu
	APITypeAli
	APITypeXunfei
	APITypeAIProxyLibrary
	APITypeTencent
	APITypeGemini
	APITypeZhipuV4
	APITypeOllama
	APITypePerplexity
	APITypeAws
	APITypeCohere
	APITypeDify
	APITypeJina
	APITypeCloudflare
	APITypeSiliconFlow
	APITypeVertexAi
	APITypeMistral
	APITypeDeepSeek
	APITypeMokaAI
	APITypeVolcEngine
	APITypeBaiduV2
	APITypeOpenRouter
	APITypeXinference
	APITypeXai
	APITypeCoze
	APITypeJimeng
	APITypeMoonshot
	APITypeSubmodel
	APITypeMiniMax
	APITypeReplicate
	APITypeCodex
	APITypeAdvancedCustom
	APITypeSub2API
	APITypeNewAPI
	// APITypeProviderPlugin serves a task plugin channel (type 61) whose
	// plugin has relay routes; ChannelType2APIType never returns it.
	APITypeProviderPlugin
	APITypeDummy // this one is only for count, do not add any channel after this
)

// APITypeUter 是 Uter 自有网关中继协议在 Uter 中的品牌名（与 ChannelTypeUter
// 对齐）。它与上游 APITypeNewAPI 共用 adaptor 编号，仅表示传输协议兼容，
// 不表示 Uter-API / Uter Route 使用通用 New API 目录或默认语义。
const APITypeUter = APITypeNewAPI

// APITypeUterAPI / APITypeUterRoute are the dedicated custom-channel names for
// the same Uter relay adaptor. They intentionally reuse the numeric adaptor id
// so transport behavior is unchanged, while callers can distinguish custom
// pricing channels from the generic New API channel in code.
const (
	APITypeUterAPI    = APITypeUter
	APITypeUterRoute  = APITypeUter
	APITypeUterClaude = APITypeUter
	APITypeUterGPT    = APITypeUter
)

// APITypeUterBailian reuses the Alibaba Bailian relay adaptor so transport
// behavior is unchanged, while the channel type keeps an independent identity,
// credential group and provider row for pricing.
const APITypeUterBailian = APITypeAli
