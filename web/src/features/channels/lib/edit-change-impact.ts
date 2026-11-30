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
/**
 * Phase 5 §2.4 — edit-mode downstream impact derivation.
 *
 * The mapping is intentionally limited to fields that genuinely have a
 * downstream dependency in the current channel wizard. Unknown fields never
 * produce a warning: the review section must not show unconditional alerts.
 *
 * Field labels and target labels are existing i18n keys, so no new locale
 * entries are introduced by this module.
 */
export type ChangeImpactTarget = 'verify' | 'sync' | 'pricing' | 'models'

export type ChangeImpact = {
  field: string
  labelKey: string
  targets: ChangeImpactTarget[]
}

const FIELD_IMPACT_RULES: Readonly<
  Record<string, { labelKey: string; targets: ChangeImpactTarget[] }>
> = {
  // Connection / credentials: both the connection verification and the
  // upstream catalog must be re-fetched.
  base_url: { labelKey: 'Base URL', targets: ['verify', 'sync'] },
  key: { labelKey: 'Credentials', targets: ['verify', 'sync'] },
  openai_organization: { labelKey: 'Credentials', targets: ['verify', 'sync'] },
  console_login_url: { labelKey: 'Base URL', targets: ['verify', 'sync'] },
  console_username: { labelKey: 'Credentials', targets: ['verify', 'sync'] },
  console_password: { labelKey: 'Credentials', targets: ['verify', 'sync'] },
  // Provider-specific settings (region / workspace / project) live inside the
  // settings JSON blobs; they affect the catalog and price resolution.
  setting: { labelKey: 'Settings', targets: ['sync', 'pricing'] },
  settings: { labelKey: 'Settings', targets: ['sync', 'pricing'] },
  vertex_project_id: { labelKey: 'Settings', targets: ['sync', 'pricing'] },
  // Pricing engine selection changes which price source is used.
  pricing_engine: { labelKey: 'Pricing', targets: ['pricing'] },
  // Mapping changes re-key models, so linked model prices must be re-checked.
  model_mapping: { labelKey: 'Model Mapping', targets: ['pricing'] },
  // Manual model selection changes the published sales scope only.
  models: { labelKey: 'Models', targets: ['models'] },
}

const TARGET_LABEL_KEYS: Readonly<Record<ChangeImpactTarget, string>> = {
  verify: 'Verify',
  sync: 'Sync',
  pricing: 'Pricing',
  models: 'Models',
}

export function targetLabelKey(target: ChangeImpactTarget): string {
  return TARGET_LABEL_KEYS[target]
}

export function deriveChangeImpacts(
  dirtyFields?: Readonly<Record<string, unknown>>
): ChangeImpact[] {
  if (!dirtyFields) return []

  const impacts: ChangeImpact[] = []
  for (const [field, isDirty] of Object.entries(dirtyFields)) {
    if (!isDirty) continue
    const rule = FIELD_IMPACT_RULES[field]
    if (!rule) continue
    impacts.push({ field, labelKey: rule.labelKey, targets: rule.targets })
  }
  return impacts
}
