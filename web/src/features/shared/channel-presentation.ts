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
// Channel-type presentation assets shared by the four channel/model pages.
// This is an independent copy owned by the shared layer: changing the Channel
// Settings or Model Settings feature can never change what the other renders.
export const CHANNEL_TYPE_TASK_PLUGIN = 61;
export const CHANNEL_TYPE_ADVANCED_CUSTOM = 58;

export const CHANNEL_TYPES = {
  1001: "Uter-API",
  1002: "Uter-Router",
  1003: "Uter-Claude",
  1004: "Uter-GPT",
  1005: "Uter-Bailian",
} as const;

const CHANNEL_TYPE_DISPLAY_ORDER: number[] = [1001, 1002, 1003, 1004, 1005];

export const CHANNEL_TYPE_OPTIONS: { value: number; label: string }[] =
  CHANNEL_TYPE_DISPLAY_ORDER.flatMap((id) => {
    const label = CHANNEL_TYPES[id as keyof typeof CHANNEL_TYPES];
    return label ? [{ value: id, label }] : [];
  });

export function getChannelTypeLabel(type: number): string {
  return CHANNEL_TYPES[type as keyof typeof CHANNEL_TYPES] || "Unknown";
}

export function getChannelTypeIcon(type: number): string {
  const TYPE_TO_ICON: Record<number, string> = {
    // OpenAI family
    1: "OpenAI", // OpenAI
    6: "OpenAI", // OpenAIMax
    7: "OpenAI", // OhMyGPT
    58: "Uter", // Advanced Custom
    59: "Sub2API", // Sub2API
    60: "Uter", // Uter.ai relay
    1001: "Uter", // Uter-API gateway
    1002: "Uter", // Uter-Router white-labelled gateway
    1003: "UterClaude", // Uter-Claude (Anthropic catalogue family)
    1004: "UterGPT", // Uter-GPT (OpenAI catalogue family)
    3: "Azure", // Azure

    // Anthropic
    14: "Claude", // Anthropic

    // Google family
    24: "Gemini", // Gemini
    11: "Google", // PaLM
    41: "Gemini", // Vertex AI

    // Cloud providers
    33: "Aws", // AWS
    39: "Cloudflare", // Cloudflare

    // Chinese providers
    15: "Baidu", // Baidu
    46: "Baidu", // Baidu V2
    16: "Zhipu", // Zhipu
    26: "Zhipu", // Zhipu V4
    17: "Qwen", // Ali
    1005: "UterBailian", // Uter-Bailian (Alibaba Bailian catalogue family)
    18: "Spark", // Xunfei
    23: "Hunyuan", // Tencent
    19: "Ai360", // 360
    25: "Moonshot", // Moonshot
    31: "Yi", // LingYiWanWu
    35: "Minimax", // MiniMax
    45: "Volcengine", // VolcEngine

    // Other AI providers
    4: "Ollama", // Ollama
    27: "Perplexity", // Perplexity
    34: "Cohere", // Cohere
    42: "Mistral", // Mistral
    43: "DeepSeek", // DeepSeek
    48: "XAI", // xAI
    49: "Coze", // Coze
    40: "SiliconCloud", // SiliconFlow
    44: "OpenAI", // MokaAI
    20: "OpenRouter", // OpenRouter

    // Image/Video generation
    2: "Midjourney", // MjProxy
    5: "Midjourney", // MjProxyPlus
    50: "Kling", // Kling
    51: "Jimeng", // Jimeng
    52: "Vidu", // Vidu
    36: "Suno", // SunoAPI
    55: "OpenAI", // Sora
    54: "Doubao", // DoubaoVideo
    56: "Replicate", // Replicate

    // Tools & Platforms
    37: "Dify", // Dify
    38: "Jina", // Jina
    22: "FastGPT", // FastGPT
    47: "Xinference", // Xinference
    53: "OpenAI", // Submodel

    // AI Proxy services
    10: "OpenAI", // AI Proxy
    21: "OpenAI", // AI Proxy Library
    12: "OpenAI", // API2GPT
    13: "OpenAI", // AIGC2D
    9: "OpenAI", // AILS
  };

  return TYPE_TO_ICON[type] || "OpenAI";
}

export function isAdvancedCustomLikeChannelType(type: number): boolean {
  return type === CHANNEL_TYPE_ADVANCED_CUSTOM;
}
