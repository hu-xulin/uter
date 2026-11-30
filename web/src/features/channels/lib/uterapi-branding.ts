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
 * Built-in Uter.api channel logos. The paths are the exact allowlist accepted
 * by the backend `dto.ChannelBranding.Validate()` and are served from
 * `web/public/brand-logos/`; keep both sides in step when they change.
 */
export const UTERAPI_BRANDING_LOGOS = {
  claude: {
    light: '/brand-logos/claude-light.png',
    dark: '/brand-logos/claude-dark.png',
  },
  codex: {
    light: '/brand-logos/openai-light.png',
    dark: '/brand-logos/openai-dark.png',
  },
} as const

export type UterapiGroupBranding = {
  logo: string
  logoDark: string
}

/**
 * Resolve the initial branding for a Uter.api billing group. Matching is
 * intentionally narrow and mirrors the backend `uterapiBrandingForGroup`:
 * only an unambiguous Claude or Codex family gets a logo; anything else
 * (including an ambiguous label) stays on the generic channel icon.
 */
export function getUterapiGroupBranding(
  group: string
): UterapiGroupBranding | null {
  const normalized = group.trim().toLocaleLowerCase()
  if (!normalized) return null
  const isClaude = normalized.includes('claude')
  const isCodex = normalized.includes('codex')
  if (isClaude === isCodex) return null
  const pair = isClaude ? UTERAPI_BRANDING_LOGOS.claude : UTERAPI_BRANDING_LOGOS.codex
  return { logo: pair.light, logoDark: pair.dark }
}
