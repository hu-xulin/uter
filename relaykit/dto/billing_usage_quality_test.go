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

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClassifyUsageQualityMatrix(t *testing.T) {
	cases := []struct {
		name  string
		usage *BillingUsage
		want  UsageQuality
	}{
		{
			name:  "nil usage is missing",
			usage: nil,
			want:  UsageQualityMissing,
		},
		{
			name:  "empty billing usage without source is missing",
			usage: &BillingUsage{},
			want:  UsageQualityMissing,
		},
		{
			name: "standard openai chat with source is verified",
			usage: NewOpenAIChatBillingUsage(&Usage{
				PromptTokens: 100, CompletionTokens: 50,
			}),
			want: UsageQualityVerified,
		},
		{
			name: "zero output is still verified when input present",
			usage: NewOpenAIChatBillingUsage(&Usage{
				PromptTokens: 100, CompletionTokens: 0,
			}),
			want: UsageQualityVerified,
		},
		{
			name: "zero input with output present is verified",
			usage: NewOpenAIChatBillingUsage(&Usage{
				PromptTokens: 0, CompletionTokens: 50,
			}),
			want: UsageQualityVerified,
		},
		{
			name: "cache and reasoning dimensions are verified",
			usage: NewOpenAIChatBillingUsage(&Usage{
				PromptTokens: 100, CompletionTokens: 50,
				PromptTokensDetails: InputTokenDetails{
					CachedTokens: 30, CachedCreationTokens: 10,
				},
				CompletionTokenDetails: OutputTokenDetails{ReasoningTokens: 20},
			}),
			want: UsageQualityVerified,
		},
		{
			name: "claude usage with cache creation is verified",
			usage: NewClaudeMessagesBillingUsage(&ClaudeUsage{
				InputTokens: 10, OutputTokens: 5,
				CacheCreation: &ClaudeCacheCreationUsage{Ephemeral5mInputTokens: 2},
			}),
			want: UsageQualityVerified,
		},
		{
			name: "gemini usage with thoughts is verified",
			usage: NewGeminiChatBillingUsage(&GeminiUsageMetadata{
				PromptTokenCount: 10, CandidatesTokenCount: 5, ThoughtsTokenCount: 3,
			}),
			want: UsageQualityVerified,
		},
		{
			name: "negative prompt token is invalid",
			usage: NewOpenAIChatBillingUsage(&Usage{
				PromptTokens: -1, CompletionTokens: 50,
			}),
			want: UsageQualityInvalid,
		},
		{
			name: "negative cache token is invalid",
			usage: NewOpenAIChatBillingUsage(&Usage{
				PromptTokens:        100,
				PromptTokensDetails: InputTokenDetails{CachedTokens: -5},
			}),
			want: UsageQualityInvalid,
		},
		{
			name: "negative claude token is invalid",
			usage: NewClaudeMessagesBillingUsage(&ClaudeUsage{
				InputTokens: 10, CacheReadInputTokens: -2,
			}),
			want: UsageQualityInvalid,
		},
		{
			name: "negative gemini token is invalid",
			usage: NewGeminiChatBillingUsage(&GeminiUsageMetadata{
				PromptTokenCount: 10, ThoughtsTokenCount: -1,
			}),
			want: UsageQualityInvalid,
		},
		{
			name: "huge token count stays verified",
			usage: NewOpenAIChatBillingUsage(&Usage{
				PromptTokens: 70_887, CompletionTokens: 4_096,
			}),
			want: UsageQualityVerified,
		},
		{
			name: "estimated gemini usage is estimated",
			usage: NewEstimatedGeminiChatBillingUsage(&Usage{
				PromptTokens: 100, CompletionTokens: 0,
			}),
			want: UsageQualityEstimated,
		},
		{
			name: "explicit estimated flag wins over token presence",
			usage: &BillingUsage{
				Source:      BillingUsageSourceOAIChat,
				Semantic:    BillingUsageSemanticOpenAI,
				Estimated:   true,
				OpenAIUsage: &Usage{PromptTokens: 10, CompletionTokens: 5},
			},
			want: UsageQualityEstimated,
		},
		{
			name: "source without recognizable dialect is partial",
			usage: &BillingUsage{
				Source:   "unknown_provider_response",
				Semantic: "unknown",
			},
			want: UsageQualityPartial,
		},
		{
			name: "zero-token usage with source is partial not verified",
			usage: &BillingUsage{
				Source:      BillingUsageSourceOAIChat,
				Semantic:    BillingUsageSemanticOpenAI,
				OpenAIUsage: &Usage{},
			},
			want: UsageQualityPartial,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyUsageQuality(tc.usage)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestUsageQualityBlocksPass(t *testing.T) {
	assert.False(t, UsageQualityBlocksPass(UsageQualityVerified))
	for _, quality := range []UsageQuality{
		UsageQualityPartial, UsageQualityMissing,
		UsageQualityEstimated, UsageQualityInvalid,
	} {
		assert.True(t, UsageQualityBlocksPass(quality), "quality %s must block PASS", quality)
	}
}
