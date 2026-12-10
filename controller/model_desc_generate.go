package controller

import (
	"context"
	"fmt"
	"strings"

	"github.com/uter-ai/uter/common"
)

// LLM 只补「描述」这一种文本维度，且必须由管理员显式打开。
// 价格、规格数字、供应商归属、可见性一律不走这里。
const modelDescriptionGenerateEnabledOptionKey = "ModelDescriptionGenerateEnabled"

func descriptionGenerationEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(common.GetOption(modelDescriptionGenerateEnabledOptionKey)), "true")
}

// generatedDescriptionFromFacts 在前三层真值都没有描述时，用站内已配置的
// OpenAI 兼容模型写一句中文说明。没有任何事实时直接跳过，避免凭空编造。
func generatedDescriptionFromFacts(ctx context.Context, modelName, facts string) (string, bool) {
	if !descriptionGenerationEnabled() || strings.TrimSpace(facts) == "" {
		return "", false
	}
	base, key, chatModel, ok := translationEndpoint()
	if !ok {
		return "", false
	}
	prompt := fmt.Sprintf(
		"Write one concise Chinese sentence describing the AI model %s, using ONLY these verified facts: %s.\n"+
			"Do not invent prices, dates, capabilities, vendors or numbers. "+
			"Do not mention that these are the only available facts. Return the sentence only.",
		modelName, facts,
	)
	raw, err := callOpenAIChat(ctx, base, key, chatModel,
		"You write faithful catalog copy for an AI model directory. You never invent facts.",
		prompt, 256)
	if err != nil {
		common.SysLog(fmt.Sprintf("generate description for %s failed: %v", modelName, err))
		return "", false
	}
	text := cleanTranslation(raw)
	if text == "" {
		return "", false
	}
	// 模型偶尔会把免责声明一并输出；这种文本没有目录价值，宁可不写。
	lower := strings.ToLower(text)
	if strings.Contains(lower, "verified facts") || strings.Contains(lower, "only these facts") ||
		strings.Contains(text, "仅根据") || strings.Contains(text, "上述事实") {
		return "", false
	}
	return text, true
}
