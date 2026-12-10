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
import { resolveModelProvider } from '@/lib/model-provider'

/**
 * Legacy fallback for model families outside the official Alibaba Cloud
 * pricing-page hierarchy. Bailian catalog models use
 * `bailian-model-sections.ts`, which follows the upstream "本页导读" sections
 * (for example CosyVoice under 语音合成 rather than a generic Qwen bucket).
 */
const UPSTREAM_PROVIDER_CATEGORIES: Record<string, string> = {
  qwen: 'Qwen',
  qwendomainmodel: 'Qwen',
  wan: 'Wan',
  happyhorse: 'HappyHorse',
  happyoyster: 'HappyOyster',
  minimax: 'MiniMax',
  moonshotai: 'Moonshot',
  zhipuai: 'Zhipu',
}

function categoryFromUpstreamProvider(provider?: string): string | null {
  const normalized = (provider ?? '')
    .trim()
    .toLowerCase()
    .replaceAll(/[\s._-]+/g, '')
  if (!normalized) return null
  const mapped = UPSTREAM_PROVIDER_CATEGORIES[normalized]
  if (mapped) return mapped
  return resolveModelProvider(provider ?? '')?.name ?? null
}

function normalizeProviderMap(
  providerByModel?: Record<string, string>
): Record<string, string> {
  const normalized: Record<string, string> = {}
  if (!providerByModel) return normalized
  for (const [name, provider] of Object.entries(providerByModel)) {
    const key = name.trim().toLowerCase()
    if (key) normalized[key] = provider
  }
  return normalized
}

export function getModelCategory(modelName: string, provider?: string): string {
  return (
    categoryFromUpstreamProvider(provider) ??
    resolveModelProvider(modelName)?.name ??
    'Other'
  )
}

export function categorizeModels(
  models: readonly string[],
  providerByModel?: Record<string, string>
): Record<string, string[]> {
  const categories: Record<string, string[]> = {}
  const providers = normalizeProviderMap(providerByModel)

  for (const model of models) {
    const category = getModelCategory(
      model,
      providers[model.trim().toLowerCase()]
    )
    categories[category] ??= []
    categories[category].push(model)
  }

  return categories
}
