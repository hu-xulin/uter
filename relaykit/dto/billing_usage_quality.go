/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package dto

import "strings"

// UsageQuality 是监测证据对一份 Usage 的可靠性分级。它是稳定对外契约，
// 前端与管理端只能精确匹配这些值，未知值一律按最低级别处理。
//
// 判定对象不是「某个 token 数是否为 0」，而是这份 Usage 能否作为计费核验
// 证据：来源是否真实、是否被规范化方言成功识别、是否存在非法负值、是否
// 明确标记为估算。零值本身不表示缺失——合法的纯输出/纯输入响应确实可能
// 某一维度为 0（施工单 §14.3.3 明确的约束）。
type UsageQuality string

const (
	UsageQualityVerified  UsageQuality = "VERIFIED"
	UsageQualityPartial   UsageQuality = "PARTIAL"
	UsageQualityMissing   UsageQuality = "MISSING"
	UsageQualityEstimated UsageQuality = "ESTIMATED"
	UsageQualityInvalid   UsageQuality = "INVALID"
)

// ClassifyUsageQuality 判定一份 BillingUsage 的证据质量。
//
// 判定优先级（fail-closed）：
//  1. nil / 无任何来源且无任何 token → MISSING
//  2. 任一维度出现负数 → INVALID（负值不可能是真实上游用量）
//  3. 显式 Estimated → ESTIMATED（估算不得冒充真实计费证据）
//  4. 有来源但方言结构无法规范化为 canonical usage → PARTIAL
//  5. 能规范化出真实 token → VERIFIED
//
// 该分类不读取任何账本、扣款或账单数据，只依据 Usage 自身，保证期望侧独立。
func ClassifyUsageQuality(usage *BillingUsage) UsageQuality {
	if usage == nil {
		return UsageQualityMissing
	}
	hasSource := strings.TrimSpace(usage.Source) != ""
	canonical, ok := usage.CanonicalUsage()
	hasTokens := hasCanonicalUsageTokens(canonical)

	if !hasSource && !hasTokens {
		return UsageQualityMissing
	}
	if billingUsageHasNegativeToken(usage) {
		return UsageQualityInvalid
	}
	if usage.Estimated {
		return UsageQualityEstimated
	}
	// 有来源声称存在，却无法规范化（未知方言/空结构）→ 只能部分采信。
	if hasSource && !ok {
		return UsageQualityPartial
	}
	if ok && hasTokens {
		return UsageQualityVerified
	}
	// 有来源但规范化后没有任何 token：不冒充 VERIFIED，降为 PARTIAL。
	return UsageQualityPartial
}

// hasCanonicalUsageTokens 判断规范化后的 usage 是否含任意正 token 维度。
// 只检查"正"值：0 是合法维度值，但全部为 0 不构成计费证据。
func hasCanonicalUsageTokens(usage *Usage) bool {
	if usage == nil {
		return false
	}
	for _, value := range []int{
		usage.PromptTokens, usage.CompletionTokens, usage.TotalTokens,
		usage.InputTokens, usage.OutputTokens, usage.PromptCacheHitTokens,
		usage.PromptTokensDetails.CachedTokens,
		usage.PromptTokensDetails.CachedCreationTokens,
		usage.PromptTokensDetails.CacheWriteTokens,
		usage.PromptTokensDetails.TextTokens,
		usage.PromptTokensDetails.ImageTokens,
		usage.PromptTokensDetails.AudioTokens,
		usage.CompletionTokenDetails.ReasoningTokens,
		usage.CompletionTokenDetails.TextTokens,
		usage.CompletionTokenDetails.ImageTokens,
		usage.CompletionTokenDetails.AudioTokens,
		usage.ClaudeCacheCreation5mTokens,
		usage.ClaudeCacheCreation1hTokens,
	} {
		if value > 0 {
			return true
		}
	}
	if usage.InputTokensDetails != nil {
		for _, value := range []int{
			usage.InputTokensDetails.CachedTokens,
			usage.InputTokensDetails.CachedCreationTokens,
			usage.InputTokensDetails.CacheWriteTokens,
			usage.InputTokensDetails.TextTokens,
			usage.InputTokensDetails.ImageTokens,
			usage.InputTokensDetails.AudioTokens,
		} {
			if value > 0 {
				return true
			}
		}
	}
	return false
}

// billingUsageHasNegativeToken 递归检查所有原生方言里是否出现负数 token。
// 只要任一维度为负就判 INVALID，防止负用量被当成合法抵扣。
func billingUsageHasNegativeToken(usage *BillingUsage) bool {
	if usage == nil {
		return false
	}
	if usage.OpenAIUsage != nil && openAIUsageHasNegativeToken(usage.OpenAIUsage) {
		return true
	}
	if usage.ClaudeUsage != nil && claudeUsageHasNegativeToken(usage.ClaudeUsage) {
		return true
	}
	if usage.GeminiUsageMetadata != nil && geminiUsageHasNegativeToken(usage.GeminiUsageMetadata) {
		return true
	}
	return false
}

func openAIUsageHasNegativeToken(usage *Usage) bool {
	for _, value := range []int{
		usage.PromptTokens, usage.CompletionTokens, usage.TotalTokens,
		usage.InputTokens, usage.OutputTokens, usage.PromptCacheHitTokens,
		usage.PromptTokensDetails.CachedTokens,
		usage.PromptTokensDetails.CachedCreationTokens,
		usage.PromptTokensDetails.CacheWriteTokens,
		usage.PromptTokensDetails.TextTokens,
		usage.PromptTokensDetails.ImageTokens,
		usage.PromptTokensDetails.AudioTokens,
		usage.CompletionTokenDetails.ReasoningTokens,
		usage.CompletionTokenDetails.TextTokens,
		usage.CompletionTokenDetails.ImageTokens,
		usage.CompletionTokenDetails.AudioTokens,
		usage.ClaudeCacheCreation5mTokens,
		usage.ClaudeCacheCreation1hTokens,
		usage.CacheReadInputTokens,
		usage.CacheCreationInputTokens,
	} {
		if value < 0 {
			return true
		}
	}
	if usage.InputTokensDetails != nil {
		for _, value := range []int{
			usage.InputTokensDetails.CachedTokens,
			usage.InputTokensDetails.CachedCreationTokens,
			usage.InputTokensDetails.CacheWriteTokens,
			usage.InputTokensDetails.TextTokens,
			usage.InputTokensDetails.ImageTokens,
			usage.InputTokensDetails.AudioTokens,
			usage.InputTokensDetails.CacheReadInputTokens,
			usage.InputTokensDetails.CacheCreationInputTokens,
		} {
			if value < 0 {
				return true
			}
		}
	}
	if details := usage.PromptTokensDetails.CachedTokensDetails; details != nil {
		for _, value := range []*int{details.TextTokens, details.ImageTokens, details.AudioTokens} {
			if value != nil && *value < 0 {
				return true
			}
		}
	}
	if details := usage.PromptTokensDetails.CacheWriteTokensDetails; details != nil {
		for _, value := range []int{details.TTL30mTokens, details.TTL12hTokens} {
			if value < 0 {
				return true
			}
		}
	}
	return false
}

func claudeUsageHasNegativeToken(usage *ClaudeUsage) bool {
	for _, value := range []int{
		usage.InputTokens, usage.OutputTokens,
		usage.CacheCreationInputTokens, usage.CacheReadInputTokens,
		usage.ClaudeCacheCreation5mTokens, usage.ClaudeCacheCreation1hTokens,
	} {
		if value < 0 {
			return true
		}
	}
	if usage.CacheCreation != nil {
		for _, value := range []int{
			usage.CacheCreation.Ephemeral5mInputTokens,
			usage.CacheCreation.Ephemeral1hInputTokens,
		} {
			if value < 0 {
				return true
			}
		}
	}
	return false
}

func geminiUsageHasNegativeToken(usage *GeminiUsageMetadata) bool {
	for _, value := range []int{
		usage.PromptTokenCount, usage.ToolUsePromptTokenCount,
		usage.CandidatesTokenCount, usage.TotalTokenCount,
		usage.ThoughtsTokenCount, usage.CachedContentTokenCount,
	} {
		if value < 0 {
			return true
		}
	}
	for _, detail := range usage.PromptTokensDetails {
		if detail.TokenCount < 0 {
			return true
		}
	}
	for _, detail := range usage.ToolUsePromptTokensDetails {
		if detail.TokenCount < 0 {
			return true
		}
	}
	for _, detail := range usage.CandidatesTokensDetails {
		if detail.TokenCount < 0 {
			return true
		}
	}
	return false
}

// UsageQualityBlocksPass 回答某质量级别是否必须阻断计费准确性 PASS。
// 只有 VERIFIED 允许进入完整核验；PARTIAL 只允许核验已确认维度。
func UsageQualityBlocksPass(quality UsageQuality) bool {
	return quality != UsageQualityVerified
}
